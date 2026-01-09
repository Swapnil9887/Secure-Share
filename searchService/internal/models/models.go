package models

import (
	"time"

	"github.com/google/uuid"
)

// FileDocument represents a file stored by a user.
// It includes metadata, content for search, and access information.
type FileDocument struct {
	ID           uuid.UUID `json:"id"`                       // Unique identifier for the file
	UserID       uuid.UUID `json:"user_id"`                  // Owner's user ID
	Filename     string    `json:"filename"`                 // Current stored filename
	OriginalName string    `json:"original_name"`            // Original uploaded filename
	MIMEType     string    `json:"mime_type"`                // File MIME type
	Size         int64     `json:"size"`                     // File size in bytes
	UploadedAt   time.Time `json:"uploaded_at"`              // Upload timestamp
	IsPublic     bool      `json:"is_public"`                // Whether file is publicly accessible
	UploaderName string    `json:"uploader_name,omitempty"`  // Optional uploader display name
	Tags         []string  `json:"tags,omitempty"`           // Optional file tags
	Content      string    `json:"content,omitempty"`        // Optional textual content for full-text search
}

// SearchRequest represents query parameters for searching files.
type SearchRequest struct {
	Query     string    `json:"query" form:"q"`              // Search query text
	MIMEType  string    `json:"mime_type" form:"type"`       // Optional MIME type filter
	MinSize   int64     `json:"min_size" form:"min_size"`    // Minimum file size in bytes
	MaxSize   int64     `json:"max_size" form:"max_size"`    // Maximum file size in bytes
	StartDate time.Time `json:"start_date" form:"start_date"`// Optional start of upload date range
	EndDate   time.Time `json:"end_date" form:"end_date"`    // Optional end of upload date range
	Uploader  string    `json:"uploader" form:"uploader"`   // Optional uploader filter
	Page      int       `json:"page" form:"page" default:"1"`       // Page number for pagination
	PageSize  int       `json:"page_size" form:"page_size" default:"20"` // Items per page
	Tags      []string  `json:"tags" form:"tags[]"`          // Optional tags filter
}

// SearchResponse represents the result of a file search query.
type SearchResponse struct {
	Results    []FileDocument `json:"results"`       // List of matching files
	Total      int64          `json:"total"`         // Total number of matches
	Page       int            `json:"page"`          // Current page
	PageSize   int            `json:"page_size"`     // Items per page
	TotalPages int            `json:"total_pages"`   // Total pages based on PageSize
	Took       int64          `json:"took_ms"`       // Time taken by search in milliseconds
}

// FilterOptions represents available options for filtering files.
type FilterOptions struct {
	MIMETypes  []string `json:"mime_types"`   // Available MIME types
	Uploaders  []string `json:"uploaders"`    // Available uploader names
	SizeRanges []string `json:"size_ranges"`  // Available size ranges (e.g., "1MB+", "5MB+")
}

// User represents a system user.
type User struct {
	ID        uuid.UUID `json:"id"`          // Unique identifier
	Email     string    `json:"email"`       // Email address
	Role      string    `json:"role"`        // User role (e.g., admin, user)
	CreatedAt time.Time `json:"created_at"`  // Account creation timestamp
	UpdatedAt time.Time `json:"updated_at"`  // Last account update timestamp
	IsActive  bool      `json:"is_active"`   // Whether the account is active
}
