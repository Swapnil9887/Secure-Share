// Package clients provides a client to communicate with the user service.
package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
)

// UserProfile represents the user profile data retrieved from the user service.
type UserProfile struct {
	UserID   uuid.UUID `json:"user_id"`
	Email    string    `json:"email"`
	FullName string    `json:"full_name"`
}

// UserResponse represents the JSON response from the user service.
type UserResponse struct {
	ID       string `json:"user_id"`
	Email    string `json:"email"`
	FullName string `json:"full_name"`
}

// UserServiceClient is a client for calling the user service internal endpoints.
type UserServiceClient struct {
	BaseURL string
	Client  *http.Client
}

// NewUserServiceClient creates a new UserServiceClient using environment variables.
// Defaults to "http://localhost:8082" if USER_SERVICE_URL is not set.
func NewUserServiceClient() *UserServiceClient {
	baseURL := os.Getenv("USER_SERVICE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8082"
	}
	return &UserServiceClient{
		BaseURL: baseURL,
		Client:  &http.Client{Timeout: 5 * time.Second},
	}
}

// GetUsersBatch fetches a batch of user profiles from the internal user service endpoint.
// Accepts a slice of user IDs and returns a map keyed by user ID for fast lookup.
func (c *UserServiceClient) GetUsersBatch(ctx context.Context, userIDs []string) (map[string]UserResponse, error) {
	url := fmt.Sprintf("%s/internal/users/batch", c.BaseURL)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Mark request as internal for the user service
	req.Header.Set("X-Internal-Request", "true")

	// Add user IDs as query parameter
	q := req.URL.Query()
	q.Add("ids", strings.Join(userIDs, ","))
	req.URL.RawQuery = q.Encode()

	log.Printf("DEBUG: Sending request to user service: %s", req.URL.String())

	resp, err := c.Client.Do(req)
	if err != nil {
		log.Printf("ERROR: Failed to call user service: %v", err)
		return nil, fmt.Errorf("failed to call user service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Printf("ERROR: User service returned status %d: %s", resp.StatusCode, string(body))
		return nil, fmt.Errorf("user service returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("ERROR: Failed to read user service response: %v", err)
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	log.Printf("DEBUG: Raw response: %s", string(body))

	var users []UserResponse
	if err := json.Unmarshal(body, &users); err != nil {
		log.Printf("ERROR: Failed to parse user service response: %v", err)
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	log.Printf("DEBUG: Retrieved %d users from user service", len(users))

	// Convert slice to map keyed by user ID
	userMap := make(map[string]UserResponse, len(users))
	for _, user := range users {
		userMap[user.ID] = user
	}

	log.Printf("DEBUG: Processed %d users into map", len(userMap))
	return userMap, nil
}
