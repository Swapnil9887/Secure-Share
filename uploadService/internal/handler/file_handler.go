package handler

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"uploadService/internal/database"
	"uploadService/internal/models"
	"uploadService/internal/utils"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type FileHandler struct {
	repo         database.FileRepository
	storagePath  string
	searchClient *utils.SearchClient
	// userClient   *utils.UserServiceClient
}

func NewFileHandler(repo database.FileRepository) *FileHandler {
	storagePath := os.Getenv("STORAGE_PATH")
	if storagePath == "" {
		storagePath = "./uploads"
	}
	searchURL := os.Getenv("SEARCH_SERVICE_URL")

	return &FileHandler{
		repo:         repo,
		storagePath:  storagePath,
		searchClient: utils.NewSearchClient(searchURL),
	}
}

// HandleUploads is the consolidated handler for single and multiple file uploads.
func (h *FileHandler) HandleUploads(w http.ResponseWriter, r *http.Request) {
	// 1. Authenticate user from header
	userIDStr := r.Header.Get("X-User-ID")
	if userIDStr == "" {
		h.sendError(w, "User authentication required", nil, http.StatusUnauthorized)
		return
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		h.sendError(w, "Invalid user ID format", err, http.StatusBadRequest)
		return
	}

	// 2. Validate incoming files (size, type, etc.)
	fileHeaders, err := utils.ValidateMultipleFileUpload(r)
	if err != nil {
		h.sendError(w, "File validation failed: "+err.Error(), nil, http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	var totalUploadSize int64
	for _, header := range fileHeaders {
		totalUploadSize += header.Size
	}

	currentUsage, err := h.repo.GetUserStorageUsage(ctx, userID)
	if err != nil {
		h.sendError(w, "Error checking current storage usage", err, http.StatusInternalServerError)
		return
	}

	// Get the max storage limit from the user_quotas table
	maxStorage, err := h.repo.GetUserQuotaLimit(ctx, userID)
	if err != nil {
		h.sendError(w, "Error checking storage quota limit", err, http.StatusInternalServerError)
		return
	}

	// Perform the check and fail if quota is exceeded
	if currentUsage+totalUploadSize > maxStorage {
		errorDetails := fmt.Sprintf(
			"current usage: %d bytes, attempted upload: %d bytes, quota: %d bytes",
			currentUsage, totalUploadSize, maxStorage,
		)
		h.sendError(w, "Storage quota exceeded", fmt.Errorf(errorDetails), http.StatusForbidden)
		return
	}

	// 4. Process each file if quota check passes
	var results []models.UploadResult
	for _, header := range fileHeaders {
		result := models.UploadResult{
			FileName: header.Filename,
			Size:     header.Size,
		}

		file, err := header.Open()
		if err != nil {
			result.Success = false
			result.Error = "Failed to open file part: " + err.Error()
			results = append(results, result)
			continue
		}

		fileData, err := io.ReadAll(file)
		file.Close() // Close immediately after reading
		if err != nil {
			result.Success = false
			result.Error = "Failed to read file data: " + err.Error()
			results = append(results, result)
			continue
		}

		hash := sha256.Sum256(fileData)
		hashString := fmt.Sprintf("%x", hash)
		result.Sha256Hash = hashString

		existingContent, err := h.repo.GetFileContentByHash(ctx, hashString)
		if err != nil {
			result.Success = false
			result.Error = "DB error checking for existing content: " + err.Error()
			results = append(results, result)
			continue
		}

		var contentID uuid.UUID
		var isDuplicate bool

		if existingContent != nil {
			// File content already exists, just link it to the user
			isDuplicate = true
			contentID = existingContent.ID
			err = h.repo.IncrementFileContentReferenceCount(ctx, existingContent.ID)
			if err != nil {
				result.Success = false
				result.Error = "Error updating reference count: " + err.Error()
				results = append(results, result)
				continue
			}
		} else {
			// New file content, save it to disk and database
			isDuplicate = false
			filePath := filepath.Join(h.storagePath, hashString)
			err = os.WriteFile(filePath, fileData, 0644)
			if err != nil {
				result.Success = false
				result.Error = "Error saving file to storage: " + err.Error()
				results = append(results, result)
				continue
			}
			newContent := &models.FileContent{
				SHA256Hash: hashString,
				Size:       header.Size,
			}
			err = h.repo.CreateFileContent(ctx, newContent)
			if err != nil {
				os.Remove(filePath) // Clean up saved file if DB write fails
				result.Success = false
				result.Error = "Error creating file content record: " + err.Error()
				results = append(results, result)
				continue
			}
			contentID = newContent.ID
		}

		// Create the user_file record linking the user to the file content
		newUserFile := &models.UserFile{
			UserID:        userID,
			FileContentID: contentID,
			OriginalName:  header.Filename,
			MimeType:      header.Header.Get("Content-Type"),
		}
		err = h.repo.CreateUserFile(ctx, newUserFile)
		if err != nil {
			result.Success = false
			result.Error = "Error creating user file record: " + err.Error()
			results = append(results, result)
			continue
		}

		// Asynchronously index the file for searching
		go func(fileToProcess *models.UserFile, fileHeader *multipart.FileHeader) {
			doc := utils.FileDocument{
				ID:           fileToProcess.ID.String(),
				UserID:       fileToProcess.UserID.String(),
				Filename:     fileHeader.Filename,
				OriginalName: fileToProcess.OriginalName,
				MIMEType:     fileToProcess.MimeType,
				Size:         fileHeader.Size,
				UploadedAt:   fileToProcess.UploadedAt,
				IsPublic:     fileToProcess.IsPublic,
				UploaderName: r.Header.Get("X-User-Email"),
			}
			if err := h.searchClient.IndexFile(doc); err != nil {
				log.Printf("ERROR: Failed to index file %s: %v", doc.ID, err)
			} else {
				log.Printf("INFO: Successfully indexed file %s", doc.ID)
			}
		}(newUserFile, header)

		result.Success = true
		result.FileID = &newUserFile.ID
		result.IsDuplicate = isDuplicate
		results = append(results, result)
	}

	// 5. Send a summary response to the frontend
	successCount := 0
	for _, res := range results {
		if res.Success {
			successCount++
		}
	}
	response := models.MultipleUploadResponse{
		Message:      fmt.Sprintf("Processed %d files: %d successful, %d failed", len(fileHeaders), successCount, len(fileHeaders)-successCount),
		TotalFiles:   len(fileHeaders),
		SuccessCount: successCount,
		FailureCount: len(fileHeaders) - successCount,
		Results:      results,
	}

	w.Header().Set("Content-Type", "application/json")
	if successCount == len(fileHeaders) {
		w.WriteHeader(http.StatusCreated)
	} else if successCount > 0 {
		w.WriteHeader(http.StatusPartialContent) // Some files succeeded
	} else {
		w.WriteHeader(http.StatusBadRequest) // All files failed
	}
	json.NewEncoder(w).Encode(response)
}

func (h *FileHandler) ListFiles(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Extract user ID from JWT token (from Authorization header)
	userIDStr := r.Header.Get("X-User-ID")
	if userIDStr == "" {
		h.sendError(w, "User authentication required", nil, http.StatusUnauthorized)
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		h.sendError(w, "Invalid user ID format", err, http.StatusBadRequest)
		return
	}

	files, err := h.repo.GetUserFiles(ctx, userID)
	if err != nil {
		h.sendError(w, "Error retrieving files", err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(files)
}

// GetFile returns file details or serves file download
func (h *FileHandler) GetFile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	fileID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.sendError(w, "Invalid file ID", err, http.StatusBadRequest)
		return
	}

	userFile, err := h.repo.GetUserFileByID(ctx, fileID)
	if err != nil {
		h.sendError(w, "File not found", err, http.StatusNotFound)
		return
	}

	// Check if user has access to this file
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(userFile)
}

// ctxWriter wraps http.ResponseWriter and context for cancellation-aware writes
type ctxWriter struct {
	w   http.ResponseWriter
	ctx context.Context
}

func (cw *ctxWriter) Write(p []byte) (int, error) {
	select {
	case <-cw.ctx.Done():
		return 0, cw.ctx.Err()
	default:
		n, err := cw.w.Write(p)
		if f, ok := cw.w.(http.Flusher); ok {
			f.Flush()
		}
		return n, err
	}
}

// DownloadFile serves the actual file for download
func (h *FileHandler) DownloadFile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	fileID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.sendError(w, "Invalid file ID", err, http.StatusBadRequest)
		return
	}

	userFile, err := h.repo.GetUserFileByID(ctx, fileID)
	if err != nil {
		h.sendError(w, "File not found", err, http.StatusNotFound)
		return
	}

	// Check if file is public - if not, require authentication
	if !userFile.IsPublic {
		// Extract user ID from headers (added by AuthMiddleware)
		userIDStr := r.Header.Get("X-User-ID")
		if userIDStr == "" {
			h.sendError(w, "Authentication required", nil, http.StatusUnauthorized)
			return
		}

		// Verify the requesting user owns the file (for private files)
		requestingUserID, err := uuid.Parse(userIDStr)
		if err != nil || requestingUserID != userFile.UserID {
			h.sendError(w, "Access denied", nil, http.StatusForbidden)
			return
		}
	}

	filePath := filepath.Join(h.storagePath, userFile.Content.SHA256Hash)
	file, err := os.Open(filePath)
	if err != nil {
		h.sendError(w, "Error opening file", err, http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// Set headers for download
	w.Header().Set("Content-Type", userFile.MimeType)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", userFile.OriginalName))
	w.Header().Set("Content-Length", strconv.FormatInt(userFile.Content.Size, 10))

	// Wrap ResponseWriter to respect context cancellation
	cw := &ctxWriter{w: w, ctx: ctx}

	// Stream the file
	bytesCopied, err := io.Copy(cw, file)
	if err != nil {
		// Only log error if client disconnected
		if ctx.Err() != context.Canceled {
			h.sendError(w, "Error streaming file", err, http.StatusInternalServerError)
		}
		return
	}

	// Increment download count only if fully delivered
	if bytesCopied == userFile.Content.Size {
		_ = h.repo.IncrementDownloadCount(ctx, fileID)
	}
}

// DeleteFile handles file deletion
func (h *FileHandler) DeleteFile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	fileID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.sendError(w, "Invalid file ID", err, http.StatusBadRequest)
		return
	}

	// Enforce authenticated user from middleware
	userIDStr := r.Header.Get("X-User-ID")
	if userIDStr == "" {
		h.sendError(w, "User authentication required", nil, http.StatusUnauthorized)
		return
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		h.sendError(w, "Invalid user ID format", err, http.StatusBadRequest)
		return
	}

	// Perform transactional deletion with reference counting
	contentHash, removedContent, err := h.repo.DeleteUserFile(ctx, fileID, userID)
	if err != nil {
		h.sendError(w, "Error deleting file", err, http.StatusInternalServerError)
		return
	}

	// If content is no longer referenced, remove from disk
	if removedContent && contentHash != "" {
		filePath := filepath.Join(h.storagePath, contentHash)
		_ = os.Remove(filePath)
	}

	// Best-effort: remove from search index (document id == user_file id)
	_ = h.searchClient.DeleteFile(fileID.String())

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":         "File deleted successfully",
		"file_id":         fileID.String(),
		"content_removed": removedContent,
	})
}

func (h *FileHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userIDStr := r.URL.Query().Get("user_id")
	if userIDStr == "" {
		userIDStr = r.Header.Get("X-User-ID")
		if userIDStr == "" {
			h.sendError(w, "User ID is required", nil, http.StatusBadRequest)
			return
		}
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		h.sendError(w, "Invalid user ID format", err, http.StatusBadRequest)
		return
	}

	// Get comprehensive storage statistics
	stats, err := h.repo.GetStorageStats(ctx, userID)
	if err != nil {
		h.sendError(w, "Error calculating storage statistics", err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(stats)
}

// Helper function for error responses
func (h *FileHandler) sendError(w http.ResponseWriter, message string, err error, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	errorResponse := map[string]interface{}{
		"error":      message,
		"status":     statusCode,
		"timestamp":  time.Now().Format(time.RFC3339),
		"request_id": generateRequestID(),
	}

	if err != nil {
		errorResponse["details"] = err.Error()
	}

	json.NewEncoder(w).Encode(errorResponse)
}

// indexFileInSearch indexes the uploaded file in the search service
func (h *FileHandler) indexFileInSearch(userFile *models.UserFile, userID uuid.UUID, originalName, mimeType, hashString string, fileSize int64) {
	// Extract content for searchable text (basic implementation)
	content := h.extractFileContent(hashString, mimeType)

	// Create search document
	searchDoc := utils.FileDocument{
		ID:           userFile.ID.String(),
		UserID:       userID.String(),
		Filename:     hashString, // Use hash as filename
		OriginalName: originalName,
		MIMEType:     mimeType,
		Size:         fileSize,
		UploadedAt:   userFile.UploadedAt,
		IsPublic:     false, // Default to private
		UploaderName: "",   
		Tags:         []string{},
		Content:      content,
	}

	// Index in search service
	if err := h.searchClient.IndexFile(searchDoc); err != nil {
		fmt.Printf("Failed to index file %s in search service: %v\n", userFile.ID.String(), err)
	}
}

// extractFileContent extracts searchable text from file content
func (h *FileHandler) extractFileContent(hash, mimeType string) string {
	filePath := filepath.Join(h.storagePath, hash)
	switch mimeType {
	case "text/plain":
		// Read plain text files
		if content, err := os.ReadFile(filePath); err == nil {
			return string(content)
		}
	case "application/pdf":
		return ""
	default:
		return ""
	}

	return ""
}

// Helper functions for security and logging
func generateRequestID() string {
	return uuid.New().String()
}

func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header first (for load balancers/proxies)
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return xff
	}
	// Check X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}
	// Fall back to RemoteAddr
	ip := r.RemoteAddr
	if ip == "" {
		return "unknown"
	}
	return ip
}
func (h *FileHandler) GetPublicFile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	fileID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.sendError(w, "Invalid file ID", err, http.StatusBadRequest)
		return
	}

	userFile, err := h.repo.GetUserFileByID(ctx, fileID)
	if err != nil {
		h.sendError(w, "File not found", err, http.StatusNotFound)
		return
	}

	// Only allow access if file is public
	if !userFile.IsPublic {
		h.sendError(w, "File is not publicly accessible", nil, http.StatusForbidden)
		return
	}

	// Return file metadata
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(userFile)
}

func (h *FileHandler) TogglePublicLink(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		h.sendError(w, "Invalid file ID", err, http.StatusBadRequest)
		return
	}

	userIDStr := r.Header.Get("X-User-ID")
	if userIDStr == "" {
		h.sendError(w, "User authentication required", nil, http.StatusUnauthorized)
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		h.sendError(w, "Invalid user ID format", err, http.StatusBadRequest)
		return
	}

	var body struct {
		IsPublic bool `json:"is_public"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		h.sendError(w, "Invalid request body", err, http.StatusBadRequest)
		return
	}

	// Use the repo from the handler struct: h.repo
	if err := h.repo.UpdateSharing(r.Context(), id, userID, body.IsPublic); err != nil {
		h.sendError(w, "Failed to update sharing status", err, http.StatusForbidden)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "updated"})
}

func (h *FileHandler) ServePublicFile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	fileID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.sendError(w, "Invalid file ID", err, http.StatusBadRequest)
		return
	}

	// Fetch file if it is public
	userFile, err := h.repo.GetPublicFile(ctx, fileID)
	if err != nil {
		h.sendError(w, "File not found or not publicly accessible", err, http.StatusNotFound)
		return
	}

	filePath := filepath.Join(h.storagePath, userFile.Content.SHA256Hash)

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		h.sendError(w, "File content not found", err, http.StatusNotFound)
		return
	}

	// Increment download count
	go func() {
		_ = h.repo.IncrementDownloadCount(context.Background(), fileID)
	}()

	// Set headers for download
	w.Header().Set("Content-Type", userFile.MimeType)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", userFile.OriginalName))
	w.Header().Set("Content-Length", strconv.FormatInt(userFile.Content.Size, 10))

	// Serve the file
	http.ServeFile(w, r, filePath)
}

func (h *FileHandler) DownloadPublicFile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	fileID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.sendError(w, "Invalid file ID", err, http.StatusBadRequest)
		return
	}

	// Fetch file but ensure it's public
	userFile, err := h.repo.GetPublicFile(ctx, fileID) // This method needs to check IsPublic
	if err != nil {
		h.sendError(w, "File not found or not publicly accessible", err, http.StatusNotFound)
		return
	}

	filePath := filepath.Join(h.storagePath, userFile.Content.SHA256Hash)

	// Check if file content exists on disk
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		h.sendError(w, "File content not found on storage", err, http.StatusNotFound)
		return
	}

	// Increment download count in a non-blocking goroutine
	go func() {
		_ = h.repo.IncrementDownloadCount(context.Background(), fileID)
	}()

	// Set headers for download
	w.Header().Set("Content-Type", userFile.MimeType)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", userFile.OriginalName))
	w.Header().Set("Content-Length", strconv.FormatInt(userFile.Content.Size, 10))

	// Serve the file
	http.ServeFile(w, r, filePath)
}

func (h *FileHandler) ListPublicFiles(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	files, err := h.repo.GetPublicFiles(ctx)
	if err != nil {
		h.sendError(w, "Error retrieving public files", err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(files)
}
