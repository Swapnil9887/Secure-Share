package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"searchService/internal/models"
)

// AuthClient provides methods to interact with the authentication service.
type AuthClient struct {
	AuthServiceURL string // Base URL of the authentication service
}

// NewAuthClient creates a new AuthClient instance.
// The provided URL is automatically trimmed to remove any trailing slash.
func NewAuthClient(authServiceURL string) *AuthClient {
	return &AuthClient{
		AuthServiceURL: strings.TrimSuffix(authServiceURL, "/"),
	}
}

// ValidateToken validates a JWT token by calling the external authentication service.
// Returns the corresponding User if the token is valid, or an error otherwise.
func (ac *AuthClient) ValidateToken(token string) (*models.User, error) {
	client := &http.Client{}

	// Build the request to auth service
	req, err := http.NewRequest("GET", ac.AuthServiceURL+"/api/auth/validate", nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	// Execute the HTTP request
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Check for non-200 status codes
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("authentication failed: status %d", resp.StatusCode)
	}

	// Read and parse the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var user models.User
	if err := json.Unmarshal(body, &user); err != nil {
		return nil, err
	}

	return &user, nil
}
