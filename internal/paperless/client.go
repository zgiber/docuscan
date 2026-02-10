package paperless

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/zgiber/docuscan/internal/classifier"
)

// Client handles communication with Paperless-ngx API
type Client struct {
	baseURL    string
	apiToken   string
	httpClient *http.Client
}

// NewClient creates a new Paperless client
func NewClient(baseURL, apiToken string) *Client {
	if !strings.HasSuffix(baseURL, "/") {
		baseURL += "/"
	}

	return &Client{
		baseURL:  baseURL,
		apiToken: apiToken,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

// EnsureCorrespondent ensures a correspondent exists and returns its ID
func (c *Client) EnsureCorrespondent(ctx context.Context, name string) (int, error) {
	// First, try to find existing correspondent
	id, err := c.findCorrespondent(ctx, name)
	if err != nil {
		return 0, fmt.Errorf("failed to find correspondent: %w", err)
	}
	if id > 0 {
		return id, nil
	}

	// Create new correspondent
	return c.createCorrespondent(ctx, name)
}

// EnsureDocumentType ensures a document type exists and returns its ID
func (c *Client) EnsureDocumentType(ctx context.Context, name string) (int, error) {
	// First, try to find existing document type
	id, err := c.findDocumentType(ctx, name)
	if err != nil {
		return 0, fmt.Errorf("failed to find document type: %w", err)
	}
	if id > 0 {
		return id, nil
	}

	// Create new document type
	return c.createDocumentType(ctx, name)
}

// EnsureTag ensures a tag exists and returns its ID
func (c *Client) EnsureTag(ctx context.Context, name string) (int, error) {
	// First, try to find existing tag
	id, err := c.findTag(ctx, name)
	if err != nil {
		return 0, fmt.Errorf("failed to find tag: %w", err)
	}
	if id > 0 {
		return id, nil
	}

	// Create new tag
	return c.createTag(ctx, name)
}

// Upload uploads a document to Paperless with metadata
func (c *Client) Upload(ctx context.Context, pdfPath string, metadata *classifier.Metadata) error {
	// Ensure all required entities exist
	correspondentID, err := c.EnsureCorrespondent(ctx, metadata.Correspondent)
	if err != nil {
		return fmt.Errorf("failed to ensure correspondent: %w", err)
	}

	docTypeID, err := c.EnsureDocumentType(ctx, metadata.DocumentType)
	if err != nil {
		return fmt.Errorf("failed to ensure document type: %w", err)
	}

	// Ensure tags exist and get their IDs
	tagIDs := []int{}
	for _, tagName := range metadata.Tags {
		tagID, err := c.EnsureTag(ctx, tagName)
		if err != nil {
			return fmt.Errorf("failed to ensure tag %s: %w", tagName, err)
		}
		tagIDs = append(tagIDs, tagID)
	}

	// Prepare the upload request
	file, err := os.Open(pdfPath)
	if err != nil {
		return fmt.Errorf("failed to open PDF file: %w", err)
	}
	defer func() { _ = file.Close() }()

	// Create multipart form
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// Add the file
	part, err := writer.CreateFormFile("document", filepath.Base(pdfPath))
	if err != nil {
		return fmt.Errorf("failed to create form file: %w", err)
	}
	if _, err := io.Copy(part, file); err != nil {
		return fmt.Errorf("failed to copy file to form: %w", err)
	}

	// Add metadata fields
	if err := writer.WriteField("title", metadata.Description); err != nil {
		return fmt.Errorf("failed to write title field: %w", err)
	}
	if err := writer.WriteField("correspondent", fmt.Sprintf("%d", correspondentID)); err != nil {
		return fmt.Errorf("failed to write correspondent field: %w", err)
	}
	if err := writer.WriteField("document_type", fmt.Sprintf("%d", docTypeID)); err != nil {
		return fmt.Errorf("failed to write document_type field: %w", err)
	}

	// Add tags as multiple form fields (Paperless API expects array of PK values)
	for _, id := range tagIDs {
		if err := writer.WriteField("tags", fmt.Sprintf("%d", id)); err != nil {
			return fmt.Errorf("failed to write tags field: %w", err)
		}
	}

	// Add document date if available
	if metadata.DocumentDate != nil {
		if err := writer.WriteField("created", *metadata.DocumentDate); err != nil {
			return fmt.Errorf("failed to write created field: %w", err)
		}
	}

	// Close the multipart writer
	if err := writer.Close(); err != nil {
		return fmt.Errorf("failed to close multipart writer: %w", err)
	}

	// Create HTTP request
	uploadURL := c.baseURL + "api/documents/post_document/"
	req, err := http.NewRequestWithContext(ctx, "POST", uploadURL, body)
	if err != nil {
		return fmt.Errorf("failed to create upload request: %w", err)
	}

	// Set headers
	req.Header.Set("Authorization", "Token "+c.apiToken)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Send request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("upload request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	// Check response
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("upload failed with status %d: %s", resp.StatusCode, string(body))
	}

	slog.Info("Document uploaded successfully", "title", metadata.Description)
	return nil
}

// findCorrespondent searches for an existing correspondent by name
func (c *Client) findCorrespondent(ctx context.Context, name string) (int, error) {
	apiURL := c.baseURL + "api/correspondents/?name__iexact=" + url.QueryEscape(name)
	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Token "+c.apiToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return 0, nil
	}
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("API request failed with status %d", resp.StatusCode)
	}

	var result struct {
		Results []struct {
			ID int `json:"id"`
		} `json:"results"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(result.Results) > 0 {
		return result.Results[0].ID, nil
	}

	return 0, nil
}

// createCorrespondent creates a new correspondent
func (c *Client) createCorrespondent(ctx context.Context, name string) (int, error) {
	apiURL := c.baseURL + "api/correspondents/"
	payload := map[string]string{"name": name}
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return 0, fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", apiURL, bytes.NewBuffer(payloadBytes))
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Token "+c.apiToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return 0, fmt.Errorf("failed to create correspondent: status %d, body: %s", resp.StatusCode, string(body))
	}

	var result struct {
		ID int `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, fmt.Errorf("failed to decode response: %w", err)
	}

	slog.Info("Created new correspondent", "name", name, "id", result.ID)
	return result.ID, nil
}

// findDocumentType searches for an existing document type by name
func (c *Client) findDocumentType(ctx context.Context, name string) (int, error) {
	apiURL := c.baseURL + "api/document_types/?name__iexact=" + url.QueryEscape(name)
	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Token "+c.apiToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return 0, nil
	}
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("API request failed with status %d", resp.StatusCode)
	}

	var result struct {
		Results []struct {
			ID int `json:"id"`
		} `json:"results"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(result.Results) > 0 {
		return result.Results[0].ID, nil
	}

	return 0, nil
}

// createDocumentType creates a new document type
func (c *Client) createDocumentType(ctx context.Context, name string) (int, error) {
	apiURL := c.baseURL + "api/document_types/"
	payload := map[string]string{"name": name}
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return 0, fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", apiURL, bytes.NewBuffer(payloadBytes))
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Token "+c.apiToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return 0, fmt.Errorf("failed to create document type: status %d, body: %s", resp.StatusCode, string(body))
	}

	var result struct {
		ID int `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, fmt.Errorf("failed to decode response: %w", err)
	}

	slog.Info("Created new document type", "name", name, "id", result.ID)
	return result.ID, nil
}

// findTag searches for an existing tag by name
func (c *Client) findTag(ctx context.Context, name string) (int, error) {
	apiURL := c.baseURL + "api/tags/?name__iexact=" + url.QueryEscape(name)
	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Token "+c.apiToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return 0, nil
	}
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("API request failed with status %d", resp.StatusCode)
	}

	var result struct {
		Results []struct {
			ID int `json:"id"`
		} `json:"results"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(result.Results) > 0 {
		return result.Results[0].ID, nil
	}

	return 0, nil
}

// createTag creates a new tag
func (c *Client) createTag(ctx context.Context, name string) (int, error) {
	apiURL := c.baseURL + "api/tags/"
	payload := map[string]string{"name": name}
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return 0, fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", apiURL, bytes.NewBuffer(payloadBytes))
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Token "+c.apiToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return 0, fmt.Errorf("failed to create tag: status %d, body: %s", resp.StatusCode, string(body))
	}

	var result struct {
		ID int `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, fmt.Errorf("failed to decode response: %w", err)
	}

	slog.Info("Created new tag", "name", name, "id", result.ID)
	return result.ID, nil
}
