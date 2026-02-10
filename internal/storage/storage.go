package storage

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Storage handles local and remote storage operations
type Storage struct {
	rawScansDir string
	dropbox     DropboxConfig
}

// DropboxConfig contains Dropbox-specific configuration
type DropboxConfig struct {
	Remote string
	Inbox  string
}

// NewStorage creates a new storage instance
func NewStorage(rawScansDir string, dropbox DropboxConfig) *Storage {
	return &Storage{
		rawScansDir: rawScansDir,
		dropbox:     dropbox,
	}
}

// SaveRaw saves a PDF file to the raw scans directory
func (s *Storage) SaveRaw(ctx context.Context, pdfPath, filename string) (string, error) {
	// Ensure raw scans directory exists
	if err := os.MkdirAll(s.rawScansDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create raw scans directory: %w", err)
	}

	// Generate full destination path
	destPath := filepath.Join(s.rawScansDir, filename)

	// Copy the file
	if err := s.copyFile(pdfPath, destPath); err != nil {
		return "", fmt.Errorf("failed to copy file: %w", err)
	}

	slog.Info("Saved raw scan", "path", destPath)
	return destPath, nil
}

// BackupDropbox uploads a file to Dropbox using rclone
func (s *Storage) BackupDropbox(ctx context.Context, localPath, remotePath string) error {
	// remotePath is like "Dropbox:scans/raw/filename.pdf"
	// Extract the directory part for rclone (it expects a directory destination)
	lastSlash := strings.LastIndex(remotePath, "/")
	if lastSlash == -1 {
		return fmt.Errorf("invalid remote path: %s", remotePath)
	}
	remoteDir := remotePath[:lastSlash]

	// Build rclone command
	cmd := exec.CommandContext(ctx, "rclone", "copy", localPath, remoteDir)

	// Capture stderr for debugging
	var stderr strings.Builder
	cmd.Stderr = &stderr

	// Run the command
	if err := cmd.Run(); err != nil {
		stderrStr := stderr.String()
		if strings.Contains(stderrStr, "didn't find section in config file") {
			return fmt.Errorf("rclone remote '%s' not found. Run 'rclone listremotes' to verify configured remotes", remoteDir)
		}
		return fmt.Errorf("rclone backup failed: %w (stderr: %s)", err, stderrStr)
	}

	slog.Info("Backed up to Dropbox", "local", localPath, "remote", remotePath)
	return nil
}

// WatchDropboxInbox monitors Dropbox inbox for new PDFs and processes them
func (s *Storage) WatchDropboxInbox(ctx context.Context, handler func(string) error) error {
	slog.Info("Starting Dropbox inbox watcher", "inbox", s.dropbox.Inbox)

	for {
		select {
		case <-ctx.Done():
			slog.Info("Stopping Dropbox inbox watcher")
			return nil
		case <-time.After(5 * time.Minute):
			// List files in Dropbox inbox
			files, err := s.listDropboxFiles(ctx, s.dropbox.Inbox)
			if err != nil {
				slog.Error("Failed to list Dropbox files", "error", err)
				continue
			}

			// Process each PDF file
			for _, file := range files {
				if strings.ToLower(filepath.Ext(file)) != ".pdf" {
					continue
				}

				slog.Info("Processing Dropbox file", "file", file)

				// Download file to temp location
				tempPath, err := s.downloadDropboxFile(ctx, s.dropbox.Inbox, file)
				if err != nil {
					slog.Error("Failed to download file", "file", file, "error", err)
					continue
				}

				// Process the file
				if err := handler(tempPath); err != nil {
					slog.Error("Failed to process file", "file", file, "error", err)
					// Clean up temp directory
					os.RemoveAll(filepath.Dir(tempPath))
					continue
				}

				// Delete from Dropbox inbox
				if err := s.deleteDropboxFile(ctx, s.dropbox.Inbox, file); err != nil {
					slog.Error("Failed to delete file from Dropbox", "file", file, "error", err)
				}

				// Clean up temp directory
				os.RemoveAll(filepath.Dir(tempPath))
			}
		}
	}
}

// listDropboxFiles lists files in a Dropbox directory using rclone
func (s *Storage) listDropboxFiles(ctx context.Context, path string) ([]string, error) {
	cmd := exec.CommandContext(ctx, "rclone", "lsf", path, "--files-only")

	// Capture stderr for debugging
	var stderr strings.Builder
	cmd.Stderr = &stderr

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list Dropbox files: %w (stderr: %s)", err, stderr.String())
	}

	// Parse output (rclone lsf returns one file per line)
	content := strings.TrimSpace(string(output))
	if content == "" {
		return []string{}, nil
	}
	files := strings.Split(content, "\n")
	return files, nil
}

// downloadDropboxFile downloads a file from Dropbox using rclone
func (s *Storage) downloadDropboxFile(ctx context.Context, remotePath, remoteFile string) (string, error) {
	// Create temp directory
	tempDir, err := os.MkdirTemp("", "dropbox_")
	if err != nil {
		return "", fmt.Errorf("failed to create temp directory: %w", err)
	}

	// Build rclone command
	source := filepath.Join(remotePath, remoteFile)
	cmd := exec.CommandContext(ctx, "rclone", "copy", source, tempDir)

	// Capture stderr for debugging
	var stderr strings.Builder
	cmd.Stderr = &stderr

	// Run the command
	if err := cmd.Run(); err != nil {
		os.RemoveAll(tempDir)
		return "", fmt.Errorf("failed to download file: %w (stderr: %s)", err, stderr.String())
	}

	// Return path to downloaded file
	tempPath := filepath.Join(tempDir, remoteFile)
	return tempPath, nil
}

// deleteDropboxFile deletes a file from Dropbox using rclone
func (s *Storage) deleteDropboxFile(ctx context.Context, remotePath, remoteFile string) error {
	source := filepath.Join(remotePath, remoteFile)
	cmd := exec.CommandContext(ctx, "rclone", "delete", source)

	// Capture stderr for debugging
	var stderr strings.Builder
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to delete file: %w (stderr: %s)", err, stderr.String())
	}
	return nil
}

// copyFile copies a file from src to dst
func (s *Storage) copyFile(src, dst string) error {
	// Open source file
	source, err := os.Open(src)
	if err != nil {
		return err
	}
	defer source.Close()

	// Create destination file
	destination, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destination.Close()

	// Copy contents
	if _, err := destination.ReadFrom(source); err != nil {
		return err
	}

	return nil
}
