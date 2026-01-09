// Package utils provides utility functions and helpers used across the microservices.
// This file contains the AuthClient which is responsible for interacting with the Auth Service.
package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// User represents a minimal authenticated user returned by the Auth Service.
type User struct {
	ID    uuid.UUID `json:"id"`    // Unique identifier of the user
	Email string    `json:"email"` // Email address of the user
	Role  string    `json:"role"`  // Role of the user (e.g., "user", "admin")
}

// AuthClient is an HTTP client for interacting with the Auth Service.
// It handles validating JWT tokens and retrieving user details.
type AuthClient struct {
	baseURL string       // Base URL of the Auth Service
	client  *http.Client // HTTP client with timeout configuration
}

// NewAuthClient creates a new instance of AuthClient with the provided base URL.
// It sets a default timeout of 10 seconds for all requests.
func NewAuthClient(baseURL string) *AuthClient {
	return &AuthClient{
		baseURL: baseURL,
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

// ValidateToken sends the provided JWT token to the Auth Service for validation.
// If the token is valid, it returns the corresponding User object.
// Returns an error if the request fails or the token is invalid.
//
// Parameters:
// - token: JWT token string to be validated.
//
// Returns:
// - *User: Pointer to a User object if token is valid
// - error: Error object if validation fails
func (c *AuthClient) ValidateToken(token string) (*User, error) {
	// Create a GET request to the /api/auth/validate endpoint
	req, err := http.NewRequest("GET", c.baseURL+"/api/auth/validate", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set the Authorization header with the Bearer token
	req.Header.Set("Authorization", "Bearer "+token)

	// Perform the HTTP request
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to validate token: %w", err)
	}
	defer resp.Body.Close()

	// If the response status is not 200 OK, parse the error message
	if resp.StatusCode != http.StatusOK {
		var errorResponse map[string]string
		json.NewDecoder(resp.Body).Decode(&errorResponse)
		return nil, fmt.Errorf("token validation failed: %s", errorResponse["error"])
	}

	// Decode the response body into a User struct
	var user User
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, fmt.Errorf("failed to decode user response: %w", err)
	}

	return &user, nil
}
