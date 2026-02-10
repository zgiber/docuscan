package classifier

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// Metadata represents the classified document metadata
type Metadata struct {
	Description   string   `json:"description"`
	DocumentDate  *string  `json:"document_date,omitempty"`
	Tags          []string `json:"tags"`
	Correspondent string   `json:"correspondent"`
	DocumentType  string   `json:"document_type"`
}

// MistralClassifier handles document classification using Mistral API
type MistralClassifier struct {
	apiKey     string
	model      string
	endpoint   string
	httpClient *http.Client
}

// NewMistralClassifier creates a new Mistral classifier instance
func NewMistralClassifier(apiKey, model, endpoint string) *MistralClassifier {
	if apiKey == "" {
		apiKey = "${MISTRAL_API_KEY}" // Will be replaced by actual env var
	}
	if model == "" {
		model = "mistral-small-latest"
	}
	if endpoint == "" {
		endpoint = "https://api.mistral.ai/v1/chat/completions"
	}

	return &MistralClassifier{
		apiKey:   apiKey,
		model:    model,
		endpoint: endpoint,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Classify sends document text to Mistral API for classification
func (c *MistralClassifier) Classify(ctx context.Context, text string) (*Metadata, error) {
	// Prepare the prompt
	prompt := c.buildPrompt(text)

	// Create the request payload
	request := map[string]interface{}{
		"model": c.model,
		"messages": []map[string]string{
			{
				"role":    "user",
				"content": prompt,
			},
		},
		"temperature": 0.1, // Low temperature for more deterministic results
	}

	// Marshal to JSON
	payload, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	req, err := http.NewRequestWithContext(ctx, "POST", c.endpoint, bytes.NewBuffer(payload))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Accept", "application/json")

	// Send request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d", resp.StatusCode)
	}

	// Parse response
	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(result.Choices) == 0 || result.Choices[0].Message.Content == "" {
		return nil, fmt.Errorf("no classification result received")
	}

	// Parse the JSON response from Mistral
	// Strip markdown code blocks if present
	content := result.Choices[0].Message.Content
	content = strings.TrimSpace(content)
	if strings.HasPrefix(content, "```json") && strings.HasSuffix(content, "```") {
		// Remove markdown code block formatting
		lines := strings.Split(content, "\n")
		content = strings.Join(lines[1:len(lines)-1], "\n")
		content = strings.TrimSpace(content)
	}

	var metadata Metadata
	if err := json.Unmarshal([]byte(content), &metadata); err != nil {
		// Log the raw content for debugging
		slog.Error("Failed to parse Mistral response", "content", result.Choices[0].Message.Content, "error", err)
		return nil, fmt.Errorf("failed to parse metadata: %w", err)
	}

	slog.Info("Document classified successfully",
		"description", metadata.Description,
		"document_type", metadata.DocumentType,
		"correspondent", metadata.Correspondent)

	return &metadata, nil
}

// buildPrompt constructs the classification prompt for Mistral
func (c *MistralClassifier) buildPrompt(text string) string {
	// Truncate text if too long to avoid token limits
	if len(text) > 8000 {
		text = text[:8000] + "..."
	}

	return fmt.Sprintf(`You are a document classifier for UK documents. Respond ONLY with valid JSON, no markdown.

UK dates: DD/MM/YYYY (e.g., 02/09/25 = 2nd September 2025)

FILENAME uses TODAY'S SCAN DATE, not document date.
Format: brief_description_max_40_chars (lowercase, hyphens, descriptive)

Full document text:
%s

JSON output:
- description: brief file description (max 40 chars, lowercase, hyphens)
- document_date: YYYY-MM-DD if found, otherwise null
- tags: [relevant, keywords]
- correspondent: sender organization name
- document_type: invoice|letter|receipt|bill|statement|form|certificate|other`, text)
}
