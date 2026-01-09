package models

import (
	"time"
	"github.com/google/uuid"
)

// User represents a system user with basic identity and status information.
type User struct {
	ID        uuid.UUID `json:"id"`        // Unique user ID
	Email     string    `json:"email"`     // User email
	Role      string    `json:"role"`      // User role (e.g., admin, user)
	CreatedAt time.Time `json:"created_at"`// Creation timestamp
	UpdatedAt time.Time `json:"updated_at"`// Last update timestamp
	IsActive  bool      `json:"is_active"` // Active status
}

// UserProfile represents detailed user information including preferences and storage stats.
type UserProfile struct {
	UserID      uuid.UUID    `json:"user_id" db:"user_id"`         // Link to User ID
	Email       string       `json:"email" db:"email"`             // User email
	FullName    string       `json:"full_name" db:"full_name"`     // Full name
	StorageStats StorageStats `json:"storage_stats" db:"storage_stats"` // Storage statistics
	Settings    UserSettings `json:"settings" db:"settings"`       // User preferences
	CreatedAt   time.Time    `json:"created_at" db:"created_at"`   // Profile creation timestamp
	UpdatedAt   time.Time    `json:"updated_at" db:"updated_at"`   // Last update timestamp
}

// UserQuota tracks storage limits and usage for a user.
type UserQuota struct {
	UserID           uuid.UUID `json:"user_id" db:"user_id"`               // Link to User ID
	MaxStorageBytes  int64     `json:"max_storage_bytes" db:"max_storage_bytes"` // Maximum allowed storage
	UsedStorageBytes int64     `json:"used_storage_bytes" db:"used_storage_bytes"` // Currently used storage
	UpdatedAt        time.Time `json:"updated_at" db:"updated_at"`         // Last update timestamp
}

// StorageStats holds storage usage and compression savings info.
type StorageStats struct {
	TotalUsed         int64   `json:"total_used"`          // Total bytes used
	OriginalSize      int64   `json:"original_size"`       // Original size before compression
	Savings           int64   `json:"savings"`             // Bytes saved via compression
	SavingsPercentage float64 `json:"savings_percentage"`  // Percentage of storage saved
}

// UserSettings represents configurable preferences for a user.
type UserSettings struct {
	Notifications bool   `json:"notifications"` // Enable/disable notifications
	Theme         string `json:"theme"`         // UI theme: light or dark
}

// QuotaResponse is used to return storage quota info to the frontend.
type QuotaResponse struct {
	UsedStorageBytes       int64   `json:"used_storage_bytes"`        // Used bytes
	MaxStorageBytes        int64   `json:"max_storage_bytes"`         // Maximum allowed bytes
	AvailableBytes         int64   `json:"available_bytes"`           // Remaining bytes
	UsagePercentage        float64 `json:"usage_percentage"`          // Percentage used
	UsedHumanReadable      string  `json:"used_human_readable"`       // Human-readable used size
	MaxHumanReadable       string  `json:"max_human_readable"`        // Human-readable max size
	AvailableHumanReadable string  `json:"available_human_readable"`  // Human-readable available size
}

// UpdateProfileRequest represents the payload to update user profile info.
type UpdateProfileRequest struct {
	FullName string `json:"full_name" binding:"omitempty"` // New full name (optional)
}

// UpdateSettingsRequest represents the payload to update user settings/preferences.
type UpdateSettingsRequest struct {
	Notifications bool   `json:"notifications"`                        // Enable/disable notifications
	Theme         string `json:"theme" binding:"omitempty,oneof=light dark"` // UI theme
}
