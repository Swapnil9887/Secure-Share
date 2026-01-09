// Package models defines the core data structures used by the upload service.
package models

import (
	"time"

	"github.com/google/uuid"
)

// FileContent represents the unique content of a file stored in the system.
// It tracks the SHA256 hash, size, creation time, and the number of references.
type FileContent struct {
	ID             uuid.UUID `json:"id" db:"id"`
	SHA256Hash     string    `json:"sha256_hash" db:"sha256_hash"`
	Size           int64     `json:"size" db:"size"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	ReferenceCount int       `json:"reference_count" db:"reference_count"`
}

// UserFile represents a user's file entry, linking to FileContent.
// It contains metadata, visibility info, download count, and optional embedded content.
type UserFile struct {
	ID            uuid.UUID    `json:"id" db:"id"`
	UserID        uuid.UUID    `json:"user_id" db:"user_id"`
	FileContentID uuid.UUID    `json:"file_content_id" db:"file_content_id"`
	OriginalName  string       `json:"original_name" db:"original_name"`
	MimeType      string       `json:"mime_type" db:"mime_type"`
	UploadedAt    time.Time    `json:"uploaded_at" db:"uploaded_at"`
	IsPublic      bool         `json:"is_public" db:"is_public"`
	DownloadCount int64        `json:"download_count" db:"download_count"`
	Content       *FileContent `json:"content,omitempty"` // Optional embedded content details
}

// UploadResponse is returned after a single file upload.
type UploadResponse struct {
	Message     string    `json:"message"`
	FileID      uuid.UUID `json:"file_id"`
	UserID      uuid.UUID `json:"user_id"`
	FileName    string    `json:"file_name"`
	Size        int64     `json:"size"`
	Sha256Hash  string    `json:"sha256_hash"`
	IsDuplicate bool      `json:"is_duplicate"` // True if the file already exists
}

// ErrorResponse standardizes error messages returned by APIs.
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

// StatsResponse provides storage usage stats for a user, including deduplication savings.
type StatsResponse struct {
	TotalStorageUsed    int64   `json:"total_storage_used"`    // Actual storage used considering deduplication
	OriginalStorage     int64   `json:"original_storage"`      // Total size of all files without deduplication
	StorageSaved        int64   `json:"storage_saved"`         // Storage saved due to deduplication
	StorageSavedPercent float64 `json:"storage_saved_percent"` // Deduplication percentage
}

// MultipleUploadResponse summarizes the result of multiple file uploads.
type MultipleUploadResponse struct {
	Message      string         `json:"message"`
	TotalFiles   int            `json:"total_files"`
	SuccessCount int            `json:"success_count"`
	FailureCount int            `json:"failure_count"`
	Results      []UploadResult `json:"results"` // Per-file upload result
	Summary      UploadSummary  `json:"summary"` // Aggregated summary of the batch
}

// UploadResult provides details for each file in a multiple upload operation.
type UploadResult struct {
	FileName    string     `json:"file_name"`
	FileID      *uuid.UUID `json:"file_id,omitempty"`
	Size        int64      `json:"size"`
	Sha256Hash  string     `json:"sha256_hash"`
	IsDuplicate bool       `json:"is_duplicate"` // True if file already existed
	Success     bool       `json:"success"`      // True if upload succeeded
	Error       string     `json:"error,omitempty"`
}

// UploadSummary aggregates statistics for a batch of uploaded files.
type UploadSummary struct {
	TotalSize         int64   `json:"total_size"`          // Sum of all file sizes
	TotalSaved        int64   `json:"total_saved"`         // Storage saved by deduplication
	DeduplicationRate float64 `json:"deduplication_rate"`  // Percentage of deduplication
	DuplicatesFound   int     `json:"duplicates_found"`    // Number of duplicate files detected
}
