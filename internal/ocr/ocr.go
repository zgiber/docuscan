package ocr

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"os/exec"
	"path/filepath"
	"strings"
)

// OCR represents the OCR processing service
type OCR struct {
	command string
	args    []string
}

// NewOCR creates a new OCR service instance
func NewOCR(command string, args []string) *OCR {
	if command == "" {
		command = "ocrmypdf"
	}
	return &OCR{
		command: command,
		args:    args,
	}
}

// Process runs OCR on the input PDF if needed
func (o *OCR) Process(ctx context.Context, inputPath string) (string, error) {
	// Check if PDF already has text
	hasText, err := o.hasText(ctx, inputPath)
	if err != nil {
		return "", fmt.Errorf("failed to check if PDF has text: %w", err)
	}

	if hasText {
		slog.Info("PDF already contains text, skipping OCR", "file", inputPath)
		return inputPath, nil
	}

	slog.Info("PDF needs OCR processing", "file", inputPath)

	// Create output path
	outputPath := o.getOutputPath(inputPath)

	// Build command
	args := append(o.args, inputPath, outputPath)
	cmd := exec.CommandContext(ctx, o.command, args...)

	// Run OCR command
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("OCR failed: %w (stderr: %s)", err, stderr.String())
	}

	slog.Info("OCR processing completed", "output", outputPath)
	return outputPath, nil
}

// ExtractText extracts text from a PDF file
func (o *OCR) ExtractText(ctx context.Context, pdfPath string) (string, error) {
	cmd := exec.CommandContext(ctx, "pdftotext", pdfPath, "-")

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("failed to extract text: %w (stderr: %s)", err, stderr.String())
	}

	return strings.TrimSpace(stdout.String()), nil
}

// hasText checks if a PDF contains extractable text
func (o *OCR) hasText(ctx context.Context, pdfPath string) (bool, error) {
	text, err := o.ExtractText(ctx, pdfPath)
	if err != nil {
		return false, err
	}

	// Consider PDF as having text if it contains more than just whitespace
	// and has at least some minimal content
	trimmed := strings.TrimSpace(text)
	return len(trimmed) > 50, nil // Arbitrary threshold
}

// getOutputPath generates output path for OCR'd file
func (o *OCR) getOutputPath(inputPath string) string {
	ext := filepath.Ext(inputPath)
	base := strings.TrimSuffix(inputPath, ext)
	return fmt.Sprintf("%s_ocr%s", base, ext)
}
