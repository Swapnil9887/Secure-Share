// Package utils provides utility clients for interacting with other internal services.
package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// SearchClient is an HTTP client for interacting with the internal search service.
type SearchClient struct {
	baseURL    string       // Base URL of the search service
	httpClient *http.Client // HTTP client with timeout
}

// FileDocument represents a file's metadata and content for indexing in the search service.
type FileDocument struct {
	ID           string    `json:"id"`                      // Unique identifier of the file
	UserID       string    `json:"user_id"`                 // ID of the user who owns the file
	Filename     string    `json:"filename"`                // Stored filename
	OriginalName string    `json:"original_name"`           // Original filename uploaded by user
	MIMEType     string    `json:"mime_type"`               // File MIME type
	Size         int64     `json:"size"`                    // File size in bytes
	UploadedAt   time.Time `json:"uploaded_at"`             // Timestamp of upload
	IsPublic     bool      `json:"is_public"`               // Whether file is public
	UploaderName string    `json:"uploader_name,omitempty"` // Optional name of the uploader
	Tags         []string  `json:"tags,omitempty"`          // Optional tags for the file
	Content      string    `json:"content,omitempty"`       // Optional file content for search indexing
}

// NewSearchClient creates a new SearchClient.
// If baseURL is empty, it defaults to "http://localhost:8083".
func NewSearchClient(baseURL string) *SearchClient {
	if baseURL == "" {
		baseURL = "http://localhost:8083"
	}

	return &SearchClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// IndexFile sends a file document to the search service for indexing.
// Returns an error if the request fails or the service responds with a non-OK status.
func (c *SearchClient) IndexFile(file FileDocument) error {
	url := fmt.Sprintf("%s/internal/search/index", c.baseURL)

	data, err := json.Marshal(file)
	if err != nil {
		return fmt.Errorf("failed to marshal file data: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(data))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Request", "true") // Internal request flag

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("search service returned status %d", resp.StatusCode)
	}

	return nil
}

// DeleteFile deletes a file from the search service by its ID.
// Returns an error if the request fails or the service responds with an unexpected status code.
func (c *SearchClient) DeleteFile(fileID string) error {
	url := fmt.Sprintf("%s/api/search/internal/%s", c.baseURL, fileID)

	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create delete request: %w", err)
	}

	req.Header.Set("X-Internal-Request", "true") // Internal request flag

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send delete request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNotFound {
		return fmt.Errorf("search service delete returned status %d", resp.StatusCode)
	}

	return nil
}
