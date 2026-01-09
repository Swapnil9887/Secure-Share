// userService/internal/utils/auth_client.go
package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"userService/internal/models"
)

type AuthClient struct {
	AuthServiceURL string
}

func NewAuthClient(authServiceURL string) *AuthClient {
	return &AuthClient{
		AuthServiceURL: strings.TrimSuffix(authServiceURL, "/"),
	}
}

// ValidateToken calls the auth service to validate the JWT token
func (ac *AuthClient) ValidateToken(token string) (*models.User, error) {
	client := &http.Client{}
	req, err := http.NewRequest("GET", "http://auth-service:8081"+"/api/auth/validate", nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("authentication failed: status %d", resp.StatusCode)
	}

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

// GetUserProfile calls the auth service to get user profile
func (ac *AuthClient) GetUserProfile(token string) (*models.User, error) {
	client := &http.Client{}
	req, err := http.NewRequest("GET", ac.AuthServiceURL+"/api/auth/profile", nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get user profile: status %d", resp.StatusCode)
	}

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
