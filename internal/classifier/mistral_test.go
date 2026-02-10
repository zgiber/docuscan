package classifier

import (
	"testing"
)

func TestNewMistralClassifier(t *testing.T) {
	classifier := NewMistralClassifier("test_key", "test_model", "https://test.com")
	if classifier == nil {
		t.Fatal("NewMistralClassifier returned nil")
	}
	if classifier.apiKey != "test_key" {
		t.Errorf("Expected API key 'test_key', got '%s'", classifier.apiKey)
	}
}

func TestBuildPrompt(t *testing.T) {
	classifier := NewMistralClassifier("", "", "")

	testText := "This is some test document text"
	prompt := classifier.buildPrompt(testText)

	// Check that prompt contains expected elements
	if !contains(prompt, "UK documents") {
		t.Error("Prompt should contain UK documents reference")
	}
	if !contains(prompt, testText) {
		t.Error("Prompt should contain the document text")
	}
	if !contains(prompt, "JSON output") {
		t.Error("Prompt should contain JSON output instructions")
	}
}

func TestBuildPromptTruncation(t *testing.T) {
	classifier := NewMistralClassifier("", "", "")

	// Create very long text
	longText := "x"
	for i := 0; i < 10000; i++ {
		longText += "x"
	}

	prompt := classifier.buildPrompt(longText)

	// Prompt should be truncated
	if len(prompt) > 12000 {
		t.Error("Prompt should be truncated to avoid excessive length")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) &&
		(s[:len(substr)] == substr || s[len(s)-len(substr):] == substr ||
			containsHelper(s, substr)))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
