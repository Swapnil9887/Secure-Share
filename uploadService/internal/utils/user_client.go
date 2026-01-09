package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

type UserServiceClient struct {
	BaseURL string
	Client  *http.Client
}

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

// This function now returns a map of the existing utils.User struct
func (c *UserServiceClient) GetUsersBatch(ctx context.Context, userIDs []string) (map[string]User, error) {
	if len(userIDs) == 0 {
		return make(map[string]User), nil
	}

	url := fmt.Sprintf("%s/internal/users/batch?ids=%s", c.BaseURL, strings.Join(userIDs, ","))
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Request", "true")

	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("userService returned non-200 status: %d", resp.StatusCode)
	}

	var users []User // This will now correctly use the User struct from this package
	if err := json.NewDecoder(resp.Body).Decode(&users); err != nil {
		return nil, err
	}

	userMap := make(map[string]User, len(users))
	for _, user := range users {
		userMap[user.ID.String()] = user
	}

	return userMap, nil
}