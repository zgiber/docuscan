package storage

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestNewStorage(t *testing.T) {
	dropbox := DropboxConfig{
		Remote: "test:remote",
		Inbox:  "test:inbox",
	}
	storage := NewStorage("/test/scans", dropbox)
	if storage == nil {
		t.Fatal("NewStorage returned nil")
	}
	if storage.rawScansDir != "/test/scans" {
		t.Errorf("Expected rawScansDir '/test/scans', got '%s'", storage.rawScansDir)
	}
}

func TestSaveRaw(t *testing.T) {
	// Create temp directory for testing
	tempDir, err := os.MkdirTemp("", "storage_test_")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create a test PDF file
	testPDF := filepath.Join(tempDir, "test.pdf")
	if err := os.WriteFile(testPDF, []byte("%PDF-1.4 test"), 0644); err != nil {
		t.Fatalf("Failed to create test PDF: %v", err)
	}

	storage := NewStorage(tempDir, DropboxConfig{})

	// Test saving the file
	destPath, err := storage.SaveRaw(context.Background(), testPDF, "saved_test.pdf")
	if err != nil {
		t.Fatalf("SaveRaw failed: %v", err)
	}

	// Verify file was created
	if _, err := os.Stat(destPath); err != nil {
		t.Errorf("Destination file was not created: %v", err)
	}

	// Verify content
	content, err := os.ReadFile(destPath)
	if err != nil {
		t.Errorf("Failed to read destination file: %v", err)
	}
	if string(content) != "%PDF-1.4 test" {
		t.Errorf("File content mismatch")
	}
}

func TestCopyFile(t *testing.T) {
	// Create temp directory
	tempDir, err := os.MkdirTemp("", "copy_test_")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create source file
	srcPath := filepath.Join(tempDir, "source.txt")
	srcContent := "test content"
	if err := os.WriteFile(srcPath, []byte(srcContent), 0644); err != nil {
		t.Fatalf("Failed to create source file: %v", err)
	}

	// Destination path
	dstPath := filepath.Join(tempDir, "dest.txt")

	storage := NewStorage("", DropboxConfig{})

	// Test copy
	if err := storage.copyFile(srcPath, dstPath); err != nil {
		t.Fatalf("copyFile failed: %v", err)
	}

	// Verify destination
	destContent, err := os.ReadFile(dstPath)
	if err != nil {
		t.Fatalf("Failed to read destination file: %v", err)
	}
	if string(destContent) != srcContent {
		t.Errorf("Content mismatch: got %q, want %q", string(destContent), srcContent)
	}
}

func TestWatchDropboxInboxContextCancel(t *testing.T) {
	storage := NewStorage("", DropboxConfig{Inbox: "test:inbox"})

	// Create a context that will be canceled immediately
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	// This should return immediately without error
	err := storage.WatchDropboxInbox(ctx, func(file string) error {
		t.Fatal("Handler should not be called when context is canceled")
		return nil
	})

	if err != nil {
		t.Errorf("Expected no error when context is canceled, got: %v", err)
	}
}
