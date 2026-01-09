// publicFileService/internal/handler/public_handler.go
package handler

import (
	"log"
	"net/http"
	"time"

	"publicFileService/internal/clients"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PublicHandler struct {
	uploadClient *clients.UploadServiceClient
	userClient   *clients.UserServiceClient
}

func NewPublicHandler() *PublicHandler {
	return &PublicHandler{
		uploadClient: clients.NewUploadServiceClient(),
		userClient:   clients.NewUserServiceClient(),
	}
}

// EnrichedFile is the final structure that will be sent to the frontend
type EnrichedFile struct {
	ID            uuid.UUID `json:"id"`
	OriginalName  string    `json:"original_name"`
	MimeType      string    `json:"mime_type"`
	DownloadCount int64     `json:"download_count"`
	UploadedAt    time.Time `json:"uploaded_at"`
	UploaderName  string    `json:"uploader_name"`
}

// ListAllPublicFiles gathers and enriches public file data
func (h *PublicHandler) ListAllPublicFiles(c *gin.Context) {
	// 1. Get all public files from uploadService
	files, err := h.uploadClient.GetPublicFiles(c.Request.Context())
	if err != nil {
		log.Printf("ERROR: Failed to retrieve files from uploadService: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve files"})
		return
	}

	if len(files) == 0 {
		c.JSON(http.StatusOK, []EnrichedFile{})
		return
	}

	// 2. Collect unique user IDs from the files
	userIDs := make([]string, 0, len(files))
	userIDSet := make(map[string]struct{})
	for _, file := range files {
		idStr := file.UserID.String()
		if _, exists := userIDSet[idStr]; !exists {
			userIDSet[idStr] = struct{}{}
			userIDs = append(userIDs, idStr)
		}
	}

	// 3. Get user profiles in one batch call from userService
	userMap, err := h.userClient.GetUsersBatch(c.Request.Context(), userIDs)
	if err != nil {
		log.Printf("WARN: Could not fetch user details from userService: %v. Uploader names will be anonymous.", err)
		userMap = make(map[string]clients.UserResponse) // Ensure userMap is not nil
	}

	// 4. Combine the data into the final response format
	enrichedFiles := make([]EnrichedFile, len(files))
	for i, file := range files {
		uploaderName := "Anonymous" // Default value
		
		// If user details were successfully fetched, use them
		if user, ok := userMap[file.UserID.String()]; ok {
			if user.FullName != "" {
				uploaderName = user.FullName
			} else if user.Email != "" {
				// Fallback to email if full name is missing
				uploaderName = user.Email
			}
		}

		enrichedFiles[i] = EnrichedFile{
			ID:            file.ID,
			OriginalName:  file.OriginalName,
			MimeType:      file.MimeType,
			DownloadCount: file.DownloadCount,
			UploadedAt:    file.UploadedAt,
			UploaderName:  uploaderName,
		}
	}

	c.JSON(http.StatusOK, enrichedFiles)
}