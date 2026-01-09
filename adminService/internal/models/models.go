// Package models defines the data structures used across the Admin Service.
// This includes user management, file management, system analytics, and admin actions.
package models

import (
	"time"

	"github.com/google/uuid"
)

// -----------------------
// User Management Models
// -----------------------

// User represents a registered user in the system.
type User struct {
	ID        uuid.UUID `json:"id"`         // Unique identifier of the user
	Email     string    `json:"email"`      // Email address of the user
	Name      string    `json:"name"`       // Full name of the user
	Role      string    `json:"role"`       // Role of the user (e.g., "user" or "admin")
	CreatedAt time.Time `json:"created_at"` // Timestamp of user creation
	UpdatedAt time.Time `json:"updated_at"` // Timestamp of last update
	IsActive  bool      `json:"is_active"`  // Indicates if the user is active
}

// UserStats provides aggregated statistics about users in the system.
type UserStats struct {
	TotalUsers    int64 `json:"total_users"`    // Total number of users
	ActiveUsers   int64 `json:"active_users"`   // Number of active users
	InactiveUsers int64 `json:"inactive_users"` // Number of inactive users
	AdminUsers    int64 `json:"admin_users"`    // Number of users with admin role
	RegularUsers  int64 `json:"regular_users"`  // Number of users with regular role
}

// -----------------------
// File Management Models
// -----------------------

// FileStats provides aggregated statistics about files in the system.
type FileStats struct {
	TotalFiles         int64   `json:"total_files"`           // Total number of files
	TotalSize          int64   `json:"total_size"`            // Total storage used by all files in bytes
	UniqueFiles        int64   `json:"unique_files"`          // Number of unique files
	DeduplicationRate  float64 `json:"deduplication_rate"`    // Percentage of storage saved via deduplication
	StorageSaved       int64   `json:"storage_saved"`         // Total bytes saved due to deduplication
	StorageSavedPercent float64 `json:"storage_saved_percent"` // Percentage of storage saved
}

// FileInfo represents detailed information about a single file.
type FileInfo struct {
	ID            uuid.UUID `json:"id"`             // Unique identifier for the file
	UserID        uuid.UUID `json:"user_id"`        // ID of the user who uploaded the file
	UserEmail     string    `json:"user_email"`     // Email of the uploader
	Filename      string    `json:"filename"`       // System-generated file name
	OriginalName  string    `json:"original_name"`  // Original file name uploaded by the user
	MimeType      string    `json:"mime_type"`      // MIME type of the file
	Size          int64     `json:"size"`           // File size in bytes
	UploadedAt    time.Time `json:"uploaded_at"`    // Timestamp when the file was uploaded
	IsPublic      bool      `json:"is_public"`      // Indicates if file is shared publicly
	ReferenceCount int      `json:"reference_count"`// Number of references to the file content
}

// -----------------------
// System Analytics Models
// -----------------------

// SystemStats aggregates the overall system metrics.
type SystemStats struct {
	Users       UserStats       `json:"users"`       // User statistics
	Files       FileStats       `json:"files"`       // File statistics
	Storage     StorageStats    `json:"storage"`     // Storage usage statistics
	Performance PerformanceStats `json:"performance"`// System performance metrics
	LastUpdated time.Time       `json:"last_updated"`// Timestamp of last update
}

// StorageStats provides detailed information about storage usage.
type StorageStats struct {
	TotalStorageUsed  int64   `json:"total_storage_used"`  // Total storage currently used
	TotalStorageSaved int64   `json:"total_storage_saved"` // Total storage saved via deduplication
	DeduplicationRate float64 `json:"deduplication_rate"`  // Deduplication percentage
	AverageFileSize   float64 `json:"average_file_size"`   // Average file size
	LargestFile       int64   `json:"largest_file"`        // Size of the largest file
}

// PerformanceStats provides metrics on system performance.
type PerformanceStats struct {
	TotalUploads        int64   `json:"total_uploads"`         // Total number of uploads
	TotalDownloads      int64   `json:"total_downloads"`       // Total number of downloads
	TotalSearches       int64   `json:"total_searches"`        // Total number of search queries
	AverageResponseTime float64 `json:"average_response_time"` // Average API response time in seconds
	ErrorRate           float64 `json:"error_rate"`            // Percentage of failed requests
}

// -----------------------
// Admin Actions Models
// -----------------------

// CreateUserRequest defines the payload for creating a new user via admin.
type CreateUserRequest struct {
	Email    string `json:"email" binding:"required,email"`             // User email (must be valid)
	Password string `json:"password" binding:"required,min=8"`         // User password (minimum 8 chars)
	Name     string `json:"name" binding:"required"`                   // Full name
	Role     string `json:"role" binding:"required,oneof=user admin"` // Role: "user" or "admin"
}

// UpdateUserRequest defines the payload for updating a user's details.
type UpdateUserRequest struct {
	Name     *string `json:"name,omitempty"`                           // Optional new name
	Role     *string `json:"role,omitempty" binding:"omitempty,oneof=user admin"` // Optional role update
	IsActive *bool   `json:"is_active,omitempty"`                      // Optional active/inactive status
}

// UpdateQuotaRequest defines the payload to update a user's storage quota.
type UpdateQuotaRequest struct {
	MaxStorageBytes int64 `json:"max_storage_bytes" binding:"required,min=1048576"` // Minimum 1MB
}

// DeleteFileRequest defines the payload for deleting a file.
type DeleteFileRequest struct {
	Reason string `json:"reason" binding:"required"` // Reason for file deletion
}

// -----------------------
// Response Models
// -----------------------

// AdminResponse defines a generic response structure for admin endpoints.
type AdminResponse struct {
	Success bool        `json:"success"`           // Indicates if the operation succeeded
	Message string      `json:"message"`           // Descriptive message
	Data    interface{} `json:"data,omitempty"`    // Optional response data
}

// PaginatedResponse defines a standard structure for paginated endpoints.
type PaginatedResponse struct {
	Data       interface{} `json:"data"`        // List of items for the current page
	Total      int64       `json:"total"`       // Total number of items across all pages
	Page       int         `json:"page"`        // Current page number
	PageSize   int         `json:"page_size"`   // Number of items per page
	TotalPages int         `json:"total_pages"` // Total number of pages
}
