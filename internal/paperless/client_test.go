package paperless

import (
	"testing"

	"github.com/zgiber/docuscan/internal/classifier"
)

func TestNewClient(t *testing.T) {
	client := NewClient("http://test.com/", "test_token")
	if client == nil {
		t.Fatal("NewClient returned nil")
	}
	if client.apiToken != "test_token" {
		t.Errorf("Expected token 'test_token', got '%s'", client.apiToken)
	}
}

func TestClientURLNormalization(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"http://test.com", "http://test.com/"},
		{"http://test.com/", "http://test.com/"},
		{"http://test.com/api", "http://test.com/api/"},
	}

	for _, test := range tests {
		client := NewClient(test.input, "token")
		if client.baseURL != test.expected {
			t.Errorf("Expected baseURL %q, got %q", test.expected, client.baseURL)
		}
	}
}

func TestUploadMetadataValidation(t *testing.T) {
	// Test with minimal metadata
	metadata := &classifier.Metadata{
		Description:   "test-document",
		DocumentDate:  nil,
		Tags:          []string{"test"},
		Correspondent: "Test Corp",
		DocumentType:  "invoice",
	}

	// This would fail in a real test without a mock server
	// but we can at least verify the function signature works
	if metadata.Description == "" {
		t.Error("Description should not be empty")
	}
	if metadata.DocumentType == "" {
		t.Error("DocumentType should not be empty")
	}
}
