package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

type UploadServiceClient struct {
    BaseURL string
    Client  *http.Client
}

func NewUploadServiceClient() *UploadServiceClient {
    // This now reads the variable from docker-compose.yml
    baseURL := os.Getenv("UPLOAD_SERVICE_URL")
    
    // It will fall back to localhost only if the variable is not set.
    // This is useful for running outside of Docker for testing.
    if baseURL == "" {
        baseURL = "http://localhost:8080" 
    }

    return &UploadServiceClient{
        BaseURL: baseURL,
        Client:  &http.Client{Timeout: 5 * time.Second},
    }
}

// No changes are needed in the GetUserStorage function itself.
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
        return 0, fmt.Errorf("uploadService returned non-200 status: %d", resp.StatusCode)
    }

    var payload struct {
        TotalStorageUsed int64 `json:"total_storage_used"`
    }
    if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
        return 0, err
    }

    return payload.TotalStorageUsed, nil
}