// Package utils provides helper clients for inter-service communication.
package utils

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

// UserServiceClient is a client for communicating with the user-service.
type UserServiceClient struct {
	BaseURL string       // Base URL of the user-service
	Client  *http.Client // HTTP client used for requests
}

// NewUserServiceClient initializes a new UserServiceClient.
// It reads USER_SERVICE_URL from environment, defaults to Docker URL if not set.
func NewUserServiceClient() *UserServiceClient {
	baseURL := os.Getenv("USER_SERVICE_URL")
	if baseURL == "" {
		baseURL = "http://user-service:8082" // Default URL for Docker setup
	}
	return &UserServiceClient{
		BaseURL: baseURL,
		Client:  &http.Client{},
	}
}

// CreateUserProfile triggers the creation of a user profile in the user-service.
// Sends a POST request with userID and fullName in JSON body.
// Returns an error if the request fails or the service responds with a non-201 status.
func (c *UserServiceClient) CreateUserProfile(ctx context.Context, userID, fullName string) error {
	url := c.BaseURL + "/internal/users/profile"

	// Marshal request body
	requestBody, err := json.Marshal(map[string]string{
		"user_id":   userID,
		"full_name": fullName,
	})
	if err != nil {
		return fmt.Errorf("failed to marshal request body: %w", err)
	}

	// Create HTTP request with context
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(requestBody))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Request", "true") // Internal header for service-to-service calls

	// Execute request
	resp, err := c.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Check for expected HTTP status
	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("userService returned status %d when creating profile", resp.StatusCode)
	}

	return nil
}
