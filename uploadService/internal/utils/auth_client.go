// Package utils provides helper utilities for interacting with external services
// such as the authentication service.
package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// User represents a simplified authenticated user returned by the auth service.
type User struct {
	ID    uuid.UUID `json:"id"`    // Unique identifier for the user
	Email string    `json:"email"` // User's email address
	Role  string    `json:"role"`  // Role of the user (e.g., "user", "admin")
}

// AuthClient is a client for communicating with the authentication service.
// It is used to validate JWT tokens and fetch user info.
type AuthClient struct {
	baseURL string       // Base URL of the authentication service
	client  *http.Client // HTTP client used to make requests
}

// NewAuthClient initializes and returns a new AuthClient.
// `baseURL` should point to the auth service endpoint.
func NewAuthClient(baseURL string) *AuthClient {
	return &AuthClient{
		baseURL: baseURL,
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

// ValidateToken sends the JWT token to the auth service for validation.
// On success, it returns the associated User object.
// Returns an error if the token is invalid or if any network/decoding issues occur.
func (c *AuthClient) ValidateToken(token string) (*User, error) {
	req, err := http.NewRequest("GET", c.baseURL+"/api/auth/validate", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to validate token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errorResponse map[string]string
		json.NewDecoder(resp.Body).Decode(&errorResponse)
		return nil, fmt.Errorf("token validation failed: %s", errorResponse["error"])
	}

	var user User
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, fmt.Errorf("failed to decode user response: %w", err)
	}

	return &user, nil
}
