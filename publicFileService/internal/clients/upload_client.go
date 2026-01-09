// publicFileService/internal/clients/upload_client.go
package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/google/uuid"
)

// PublicFile defines the structure of a file from the uploadService
type PublicFile struct {
	ID            uuid.UUID `json:"id"`
	UserID        uuid.UUID `json:"user_id"`
	OriginalName  string    `json:"original_name"`
	MimeType      string    `json:"mime_type"`
	DownloadCount int64     `json:"download_count"`
	UploadedAt    time.Time `json:"uploaded_at"`
}

type UploadServiceClient struct {
	BaseURL string
	Client  *http.Client
}

func NewUploadServiceClient() *UploadServiceClient {
	baseURL := os.Getenv("UPLOAD_SERVICE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}
	return &UploadServiceClient{
		BaseURL: baseURL,
		Client:  &http.Client{Timeout: 5 * time.Second},
	}
}

// GetPublicFiles calls the uploadService's internal endpoint
func (c *UploadServiceClient) GetPublicFiles(ctx context.Context) ([]PublicFile, error) {
	url := fmt.Sprintf("%s/internal/files/public", c.BaseURL)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("uploadService returned non-200 status: %d", resp.StatusCode)
	}

	var files []PublicFile
	if err := json.NewDecoder(resp.Body).Decode(&files); err != nil {
		return nil, err
	}

	return files, nil
}