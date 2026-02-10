package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/spf13/cobra"
	"github.com/zgiber/docuscan/internal/classifier"
	"github.com/zgiber/docuscan/internal/dedup"
	"github.com/zgiber/docuscan/internal/ocr"
	"github.com/zgiber/docuscan/internal/paperless"
	"github.com/zgiber/docuscan/internal/storage"
	"github.com/zgiber/docuscan/pkg/config"
)

var (
	configPath string
	rootCmd    = &cobra.Command{
		Use:   "scanner",
		Short: "Document scanning and processing tool",
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			// Initialize logging
			initLogging()
			return nil
		},
	}

	scanCmd = &cobra.Command{
		Use:   "scan",
		Short: "Scan from scanner, process, and upload",
		RunE:  runScan,
	}

	processCmd = &cobra.Command{
		Use:   "process [file]",
		Short: "Process existing PDF through pipeline",
		Args:  cobra.ExactArgs(1),
		RunE:  runProcess,
	}

	watchCmd = &cobra.Command{
		Use:   "watch",
		Short: "Watch Dropbox inbox for new PDFs",
		RunE:  runWatch,
	}
)

func init() {
	rootCmd.PersistentFlags().StringVar(&configPath, "config", "", "path to config file")
	rootCmd.AddCommand(scanCmd, processCmd, watchCmd)
}

func initLogging() {
	// Use default text handler for now
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	slog.SetDefault(logger)
}

func runScan(cmd *cobra.Command, args []string) error {
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	slog.Info("Starting scan process", "device", cfg.Scanner.Device)
	fmt.Println("Scan command executed")
	// TODO: Implement scan logic
	return nil
}

func runProcess(cmd *cobra.Command, args []string) error {
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	filePath := args[0]
	slog.Info("Starting process pipeline", "file", filePath)

	// Initialize dedup service
	dedupService, err := dedup.NewService(dedup.DefaultDBPath())
	if err != nil {
		slog.Warn("Failed to initialize dedup service, continuing without deduplication", "error", err)
		dedupService = nil
	} else {
		defer dedupService.Close()
	}

	// Calculate file hash for deduplication (do this early)
	fileHash, err := dedup.CalculateHash(filePath)
	if err != nil {
		slog.Warn("Failed to calculate file hash, continuing without deduplication", "error", err)
		fileHash = ""
	}

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	// Initialize components
	ocrService := ocr.NewOCR(cfg.OCR.Command, cfg.OCR.Args)
	mistralClassifier := classifier.NewMistralClassifier(
		os.Getenv("MISTRAL_API_KEY"),
		cfg.Mistral.Model,
		cfg.Mistral.Endpoint,
	)
	paperlessClient := paperless.NewClient(cfg.Paperless.URL, os.Getenv("PAPERLESS_TOKEN"))
	storageService := storage.NewStorage(
		cfg.Storage.RawScansDir,
		storage.DropboxConfig{
			Remote: cfg.Storage.Dropbox.Remote,
			Inbox:  cfg.Storage.Dropbox.Inbox,
		},
	)

	// Step 1: OCR Processing (always run - side-effect free)
	ocrPath, err := ocrService.Process(ctx, filePath)
	if err != nil {
		return fmt.Errorf("OCR processing failed: %w", err)
	}

	// Step 2: Extract Text (always run - side-effect free)
	text, err := ocrService.ExtractText(ctx, ocrPath)
	if err != nil {
		return fmt.Errorf("text extraction failed: %w", err)
	}

	// Step 3: Classify Document (always run - side-effect free)
	metadata, err := mistralClassifier.Classify(ctx, text)
	if err != nil {
		return fmt.Errorf("document classification failed: %w", err)
	}

	// Step 4: Generate Filename
	filename := generateFilename(cfg, metadata.Description)

	// Step 5: Save Raw File (idempotent - overwrites if exists)
	savedPath, err := storageService.SaveRaw(ctx, ocrPath, filename)
	if err != nil {
		return fmt.Errorf("failed to save raw file: %w", err)
	}

	// Step 6: Backup to Dropbox (check if already done)
	shouldBackup := true
	if dedupService != nil && fileHash != "" {
		completed, err := dedupService.IsStepCompleted(fileHash, dedup.StepDropbox)
		if err != nil {
			slog.Warn("Failed to check Dropbox completion status", "error", err)
		} else if completed {
			slog.Info("Dropbox backup already completed, skipping", "file", filePath)
			shouldBackup = false
		}
	}

	if shouldBackup {
		if err := storageService.BackupDropbox(ctx, savedPath, cfg.Storage.Dropbox.Remote+"/"+filename); err != nil {
			slog.Error("Dropbox backup failed", "error", err)
			// Continue even if backup fails - don't record as completed
		} else if dedupService != nil && fileHash != "" {
			// Only record if backup succeeded
			if err := dedupService.RecordStep(fileHash, filename, dedup.StepDropbox); err != nil {
				slog.Warn("Failed to record Dropbox completion", "error", err)
			}
		}
	}

	// Step 7: Upload to Paperless (check if already done)
	shouldUpload := true
	if dedupService != nil && fileHash != "" {
		completed, err := dedupService.IsStepCompleted(fileHash, dedup.StepPaperless)
		if err != nil {
			slog.Warn("Failed to check Paperless completion status", "error", err)
		} else if completed {
			slog.Info("Paperless upload already completed, skipping", "file", filePath)
			shouldUpload = false
		}
	}

	if shouldUpload {
		if err := paperlessClient.Upload(ctx, ocrPath, metadata); err != nil {
			return fmt.Errorf("paperless upload failed: %w", err)
		}
		if dedupService != nil && fileHash != "" {
			// Only record if upload succeeded
			if err := dedupService.RecordStep(fileHash, filename, dedup.StepPaperless); err != nil {
				slog.Warn("Failed to record Paperless completion", "error", err)
			}
		}
	}

	// Cleanup temp files
	if ocrPath != filePath {
		_ = os.Remove(ocrPath)
	}

	slog.Info("Process completed successfully", "filename", filename)
	fmt.Printf("✅ Process completed: %s\n", filename)
	return nil
}

// generateFilename creates a filename based on the naming format
func generateFilename(cfg *config.Config, description string) string {
	// Simple implementation for now - replace with proper date formatting
	// Format: YYYY-MM-DD_description
	today := time.Now().Format("2006-01-02")

	// Truncate description if too long
	if len(description) > cfg.Naming.DescriptionMaxLen {
		description = description[:cfg.Naming.DescriptionMaxLen]
	}

	return fmt.Sprintf("%s_%s.pdf", today, description)
}

func runWatch(cmd *cobra.Command, args []string) error {
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	slog.Info("Starting watch mode", "dropbox_inbox", cfg.Storage.Dropbox.Inbox)
	fmt.Println("Watch command executed")
	// TODO: Implement watch logic
	return nil
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		slog.Error("Command failed", "error", err)
		os.Exit(1)
	}
}
