package utils

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
)

const (
	MaxFileSize    = 100 * 1024 * 1024 // 100MB
	MaxFileNameLen = 255
	MaxFormSize    = 110 * 1024 * 1024 // 110MB (file + form data)
)

var (
	AllowedMimeTypes = map[string]bool{
		"text/plain":         true,
		"application/pdf":    true,
		"image/jpeg":         true,
		"image/png":          true,
		"image/gif":          true,
		"application/msword": true,
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
		"application/vnd.ms-excel": true,
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet": true,
		"text/csv":         true,
		"application/json": true,
		"application/xml":  true,
		"text/xml":         true,
	}

	BlockedExtensions = map[string]bool{
		".exe": true,
		".bat": true,
		".cmd": true,
		".com": true,
		".pif": true,
		".scr": true,
		".vbs": true,
		".js":  true,
		".jar": true,
		".php": true,
		".asp": true,
		".jsp": true,
		".sh":  true,
		".ps1": true,
		".py":  true,
		".rb":  true,
		".pl":  true,
	}
)

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

func ValidateFileUpload(r *http.Request) (*multipart.FileHeader, error) {
	// Limit form size
	r.Body = http.MaxBytesReader(nil, r.Body, MaxFormSize)

	// Parse multipart form
	err := r.ParseMultipartForm(MaxFormSize)
	if err != nil {
		return nil, ValidationError{
			Field:   "form",
			Message: "Failed to parse multipart form: " + err.Error(),
		}
	}

	// Get file from form
	file, header, err := r.FormFile("file")
	if err != nil {
		return nil, ValidationError{
			Field:   "file",
			Message: "No file provided or file read error: " + err.Error(),
		}
	}
	defer file.Close()

	// Validate file size
	if header.Size > MaxFileSize {
		return nil, ValidationError{
			Field:   "file_size",
			Message: fmt.Sprintf("File size %d exceeds maximum allowed size %d bytes", header.Size, MaxFileSize),
		}
	}

	if header.Size == 0 {
		return nil, ValidationError{
			Field:   "file_size",
			Message: "File cannot be empty",
		}
	}

	// Validate filename
	if len(header.Filename) > MaxFileNameLen {
		return nil, ValidationError{
			Field:   "filename",
			Message: fmt.Sprintf("Filename length %d exceeds maximum allowed length %d", len(header.Filename), MaxFileNameLen),
		}
	}

	if header.Filename == "" {
		return nil, ValidationError{
			Field:   "filename",
			Message: "Filename cannot be empty",
		}
	}

	// Check for blocked extensions
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if BlockedExtensions[ext] {
		return nil, ValidationError{
			Field:   "file_type",
			Message: fmt.Sprintf("File extension %s is not allowed for security reasons", ext),
		}
	}

	// Validate MIME type
	mimeType := header.Header.Get("Content-Type")
	if mimeType == "" {
		return nil, ValidationError{
			Field:   "mime_type",
			Message: "Content-Type header is required",
		}
	}

	if !AllowedMimeTypes[mimeType] {
		return nil, ValidationError{
			Field:   "mime_type",
			Message: fmt.Sprintf("MIME type %s is not allowed", mimeType),
		}
	}

	// Validate file content (basic magic number check)
	if err := validateFileContent(file, mimeType); err != nil {
		return nil, ValidationError{
			Field:   "file_content",
			Message: err.Error(),
		}
	}

	return header, nil
}

func ValidateMultipleFileUpload(r *http.Request) ([]*multipart.FileHeader, error) {
	// Limit form size (allow for multiple files)
	maxFormSize := int64(MaxFormSize * 10) // Allow 10x the size for multiple files
	r.Body = http.MaxBytesReader(nil, r.Body, maxFormSize)

	// Parse multipart form
	err := r.ParseMultipartForm(maxFormSize)
	if err != nil {
		return nil, ValidationError{
			Field:   "form",
			Message: "Failed to parse multipart form: " + err.Error(),
		}
	}

	// Get all files from form
	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		return nil, ValidationError{
			Field:   "files",
			Message: "No files provided",
		}
	}

	// Limit number of files
	maxFiles := 10
	if len(files) > maxFiles {
		return nil, ValidationError{
			Field:   "files",
			Message: fmt.Sprintf("Too many files. Maximum allowed: %d, provided: %d", maxFiles, len(files)),
		}
	}

	var validatedFiles []*multipart.FileHeader
	var totalSize int64

	for i, fileHeader := range files {
		// Validate file size
		if fileHeader.Size > MaxFileSize {
			return nil, ValidationError{
				Field:   fmt.Sprintf("file_%d_size", i),
				Message: fmt.Sprintf("File %d size %d exceeds maximum allowed size %d bytes", i+1, fileHeader.Size, MaxFileSize),
			}
		}

		if fileHeader.Size == 0 {
			return nil, ValidationError{
				Field:   fmt.Sprintf("file_%d_size", i),
				Message: fmt.Sprintf("File %d cannot be empty", i+1),
			}
		}

		// Validate filename
		if len(fileHeader.Filename) > MaxFileNameLen {
			return nil, ValidationError{
				Field:   fmt.Sprintf("file_%d_name", i),
				Message: fmt.Sprintf("File %d name length %d exceeds maximum allowed length %d", i+1, len(fileHeader.Filename), MaxFileNameLen),
			}
		}

		if fileHeader.Filename == "" {
			return nil, ValidationError{
				Field:   fmt.Sprintf("file_%d_name", i),
				Message: fmt.Sprintf("File %d name cannot be empty", i+1),
			}
		}

		// Check for blocked extensions
		ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
		if BlockedExtensions[ext] {
			return nil, ValidationError{
				Field:   fmt.Sprintf("file_%d_type", i),
				Message: fmt.Sprintf("File %d extension %s is not allowed for security reasons", i+1, ext),
			}
		}

		// Validate MIME type
		mimeType := fileHeader.Header.Get("Content-Type")
		if mimeType == "" {
			return nil, ValidationError{
				Field:   fmt.Sprintf("file_%d_mime", i),
				Message: fmt.Sprintf("File %d Content-Type header is required", i+1),
			}
		}

		if !AllowedMimeTypes[mimeType] {
			return nil, ValidationError{
				Field:   fmt.Sprintf("file_%d_mime", i),
				Message: fmt.Sprintf("File %d MIME type %s is not allowed", i+1, mimeType),
			}
		}

		// Check total size
		totalSize += fileHeader.Size
		if totalSize > MaxFormSize {
			return nil, ValidationError{
				Field:   "total_size",
				Message: fmt.Sprintf("Total size of all files %d exceeds maximum allowed size %d bytes", totalSize, MaxFormSize),
			}
		}

		validatedFiles = append(validatedFiles, fileHeader)
	}

	return validatedFiles, nil
}

func validateFileContent(file multipart.File, mimeType string) error {
	// Read first 512 bytes for magic number validation
	buffer := make([]byte, 512)
	n, err := file.Read(buffer)
	if err != nil && err != io.EOF {
		return fmt.Errorf("failed to read file content: %w", err)
	}

	// Reset file position
	file.Seek(0, 0)

	// Basic magic number validation
	switch mimeType {
	case "image/jpeg":
		if n < 2 || buffer[0] != 0xFF || buffer[1] != 0xD8 {
			return fmt.Errorf("invalid JPEG file format")
		}
	case "image/png":
		if n < 8 || string(buffer[0:8]) != "\x89PNG\r\n\x1a\n" {
			return fmt.Errorf("invalid PNG file format")
		}
	case "application/pdf":
		if n < 4 || string(buffer[0:4]) != "%PDF" {
			return fmt.Errorf("invalid PDF file format")
		}
	case "text/plain":
		// Check if content is actually text (no null bytes)
		for i := 0; i < n; i++ {
			if buffer[i] == 0 {
				return fmt.Errorf("file contains binary data, not plain text")
			}
		}
	}

	return nil
}

func ValidateUserID(userID string) error {
	if userID == "" {
		return ValidationError{
			Field:   "user_id",
			Message: "User ID is required",
		}
	}

	// Basic UUID format validation
	if len(userID) != 36 {
		return ValidationError{
			Field:   "user_id",
			Message: "Invalid user ID format",
		}
	}

	return nil
}
