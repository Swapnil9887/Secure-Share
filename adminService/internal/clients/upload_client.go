// adminService/internal/clients/upload_client.go
package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

// UploadServiceClient handles communication with the upload service.
type UploadServiceClient struct {
	BaseURL string
	Client  *http.Client
}

// NewUploadServiceClient creates a new UploadServiceClient with a default or env-based URL.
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

// GetUserStorage fetches real-time storage usage for a user from the upload service.
func (c *UploadServiceClient) GetUserStorage(ctx context.Context, userID string) (int64, error) {
	url := fmt.Sprintf("%s/internal/users/%s/storage", c.BaseURL, userID)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return 0, err
	}

	resp, err := c.Client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("upload service returned status: %d", resp.StatusCode)
	}

	var payload struct {
		TotalStorageUsed int64 `json:"total_storage_used"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return 0, err
	}

	return payload.TotalStorageUsed, nil
}
