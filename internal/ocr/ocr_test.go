package ocr

import (
	"context"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestNewOCR(t *testing.T) {
	ocr := NewOCR("ocrmypdf", []string{"--skip-text"})
	if ocr == nil {
		t.Fatal("NewOCR returned nil")
	}
	if ocr.command != "ocrmypdf" {
		t.Errorf("Expected command 'ocrmypdf', got '%s'", ocr.command)
	}
}

func TestGetOutputPath(t *testing.T) {
	ocr := NewOCR("", nil)
	tests := []struct {
		input    string
		expected string
	}{
		{"/path/to/file.pdf", "/path/to/file_ocr.pdf"},
		{"/path/to/document.PDF", "/path/to/document_ocr.PDF"},
		{"file.txt", "file_ocr.txt"},
	}

	for _, test := range tests {
		result := ocr.getOutputPath(test.input)
		if result != test.expected {
			t.Errorf("getOutputPath(%q) = %q, want %q", test.input, result, test.expected)
		}
	}
}

func TestHasText(t *testing.T) {
	// Create a test PDF with text
	testPDF := `test_text.pdf`
	if err := createTestPDFWithText(testPDF, "This is some test text content"); err != nil {
		t.Skip("pdftotext not available, skipping test")
	}
	defer os.Remove(testPDF)

	ocr := NewOCR("", nil)
	hasText, err := ocr.hasText(context.Background(), testPDF)
	if err != nil {
		t.Fatalf("hasText failed: %v", err)
	}
	if !hasText {
		t.Error("Expected PDF to have text")
	}
}

func createTestPDFWithText(filename, content string) error {
	// This is a simple test - in reality we'd need to create an actual PDF
	// For now, we'll just check if pdftotext is available
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "pdftotext", "--version")
	if err := cmd.Run(); err != nil {
		return err
	}

	// Create a minimal PDF file for testing
	// In a real test, we'd use a proper PDF generation library
	return os.WriteFile(filename, []byte("%PDF-1.4 test pdf"), 0644)
}
