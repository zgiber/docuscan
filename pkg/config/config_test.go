package config

import (
	"os"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	// Create a temporary config file
	tempConfig := `scanner:
  device: "test_device"
  source: "test_source"
  resolution: 600

ocr:
  command: "test_ocr"
  args: ["arg1", "arg2"]

mistral:
  api_key: "test_key"
  model: "test_model"
  endpoint: "https://test.com"

paperless:
  url: "http://test.com"
  api_token: "test_token"

storage:
  raw_scans_dir: "/test/scans"
  dropbox:
    remote: "test:remote"
    inbox: "test:inbox"

naming:
  format: "test_format"
  description_max_length: 50
`

	tempFile := "test_config.yaml"
	if err := os.WriteFile(tempFile, []byte(tempConfig), 0644); err != nil {
		t.Fatalf("Failed to create test config: %v", err)
	}
	defer os.Remove(tempFile)

	config, err := LoadConfig(tempFile)
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	// Test scanner config
	if config.Scanner.Device != "test_device" {
		t.Errorf("Expected device 'test_device', got '%s'", config.Scanner.Device)
	}
	if config.Scanner.Resolution != 600 {
		t.Errorf("Expected resolution 600, got %d", config.Scanner.Resolution)
	}

	// Test OCR config
	if config.OCR.Command != "test_ocr" {
		t.Errorf("Expected OCR command 'test_ocr', got '%s'", config.OCR.Command)
	}
	if len(config.OCR.Args) != 2 {
		t.Errorf("Expected 2 OCR args, got %d", len(config.OCR.Args))
	}

	// Test storage config
	if config.Storage.RawScansDir != "/test/scans" {
		t.Errorf("Expected raw scans dir '/test/scans', got '%s'", config.Storage.RawScansDir)
	}

	// Test naming config
	if config.Naming.Format != "test_format" {
		t.Errorf("Expected format 'test_format', got '%s'", config.Naming.Format)
	}
	if config.Naming.DescriptionMaxLen != 50 {
		t.Errorf("Expected max length 50, got %d", config.Naming.DescriptionMaxLen)
	}
}

func TestExpandHomeDir(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"/absolute/path", "/absolute/path"},
		{"~/home/path", os.Getenv("HOME") + "/home/path"},
		{"./relative", "./relative"},
	}

	for _, test := range tests {
		result := expandHomeDir(test.input)
		if result != test.expected {
			t.Errorf("expandHomeDir(%q) = %q, want %q", test.input, result, test.expected)
		}
	}
}
