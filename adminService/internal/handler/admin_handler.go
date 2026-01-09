// Package handler defines the HTTP request handlers for the admin service.
// It provides endpoints for system statistics, user management, file management,
// and quota management, all protected via admin authentication.
package handler

import (
	"adminService/internal/clients"
	"adminService/internal/database"
	"adminService/internal/models"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// AdminHandler groups dependencies and exposes methods
// to handle admin-related API endpoints.
type AdminHandler struct {
	repo         *database.AdminRepository
	uploadClient *clients.UploadServiceClient
}

// NewAdminHandler initializes a new AdminHandler with a given repository.
// It also sets up an UploadServiceClient for cross-service communication.
//
// @param repo *database.AdminRepository - repository for database operations.
// @return *AdminHandler - a configured handler instance.
func NewAdminHandler(repo *database.AdminRepository) *AdminHandler {
	return &AdminHandler{
		repo:         repo,
		uploadClient: clients.NewUploadServiceClient(),
	}
}

// -------------------------
// System Statistics
// -------------------------

// GetSystemStats returns aggregated system statistics such as user count,
// file stats, storage usage, and performance metrics.
//
// @route GET /api/admin/stats
// @response 200 {AdminResponse} success - System statistics
// @response 500 {AdminResponse} error - Failed to fetch stats
func (h *AdminHandler) GetSystemStats(c *gin.Context) {
	c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	c.Header("Pragma", "no-cache")
	c.Header("Expires", "0")

	stats, err := h.repo.GetSystemStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.AdminResponse{
			Success: false,
			Message: "Failed to get system statistics",
		})
		return
	}

	c.JSON(http.StatusOK, models.AdminResponse{
		Success: true,
		Message: "System statistics retrieved successfully",
		Data:    stats,
	})
}

// -------------------------
// User Management
// -------------------------

// GetAllUsers retrieves a paginated list of users from the system.
//
// Query Params:
//   - page (int): page number (default 1)
//   - page_size (int): number of items per page (default 20, max 100)
//
// @route GET /api/admin/users
// @response 200 {PaginatedResponse} success - List of users
// @response 500 {AdminResponse} error - Failed to fetch users
func (h *AdminHandler) GetAllUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	users, total, err := h.repo.GetAllUsers(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.AdminResponse{
			Success: false,
			Message: "Failed to get users",
		})
		return
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	c.JSON(http.StatusOK, models.AdminResponse{
		Success: true,
		Message: "Users retrieved successfully",
		Data: models.PaginatedResponse{
			Data:       users,
			Total:      total,
			Page:       page,
			PageSize:   pageSize,
			TotalPages: totalPages,
		},
	})
}

// GetUser retrieves details for a specific user by their UUID.
//
// @route GET /api/admin/users/:id
// @response 200 {User} success - User details
// @response 400 {AdminResponse} error - Invalid UUID
// @response 404 {AdminResponse} error - User not found
func (h *AdminHandler) GetUser(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.AdminResponse{
			Success: false,
			Message: "Invalid user ID",
		})
		return
	}

	user, err := h.repo.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, models.AdminResponse{
			Success: false,
			Message: "User not found",
		})
		return
	}

	c.JSON(http.StatusOK, models.AdminResponse{
		Success: true,
		Message: "User retrieved successfully",
		Data:    user,
	})
}

// CreateUser creates a new user based on the provided request payload.
//
// Request Body: CreateUserRequest (JSON)
//
// @route POST /api/admin/users
// @response 201 {User} success - Created user
// @response 400 {AdminResponse} error - Invalid request
// @response 500 {AdminResponse} error - Database error
func (h *AdminHandler) CreateUser(c *gin.Context) {
	var req models.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.AdminResponse{
			Success: false,
			Message: "Invalid request data: " + err.Error(),
		})
		return
	}

	user, err := h.repo.CreateUser(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.AdminResponse{
			Success: false,
			Message: "Failed to create user: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, models.AdminResponse{
		Success: true,
		Message: "User created successfully",
		Data:    user,
	})
}

// UpdateUser modifies an existing user's details by ID.
//
// Request Body: UpdateUserRequest (JSON)
//
// @route PUT /api/admin/users/:id
// @response 200 {AdminResponse} success - User updated
// @response 400 {AdminResponse} error - Invalid request or UUID
// @response 500 {AdminResponse} error - Database error
func (h *AdminHandler) UpdateUser(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.AdminResponse{
			Success: false,
			Message: "Invalid user ID",
		})
		return
	}

	var req models.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.AdminResponse{
			Success: false,
			Message: "Invalid request data: " + err.Error(),
		})
		return
	}

	err = h.repo.UpdateUser(userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.AdminResponse{
			Success: false,
			Message: "Failed to update user: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.AdminResponse{
		Success: true,
		Message: "User updated successfully",
	})
}

// DeleteUser removes a user from the system by ID.
//
// @route DELETE /api/admin/users/:id
// @response 200 {AdminResponse} success - User deleted
// @response 400 {AdminResponse} error - Invalid UUID
// @response 500 {AdminResponse} error - Database error
func (h *AdminHandler) DeleteUser(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.AdminResponse{
			Success: false,
			Message: "Invalid user ID",
		})
		return
	}

	err = h.repo.DeleteUser(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.AdminResponse{
			Success: false,
			Message: "Failed to delete user: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.AdminResponse{
		Success: true,
		Message: "User deleted successfully",
	})
}

// -------------------------
// File Management
// -------------------------

// GetAllFiles retrieves a paginated list of files stored in the system.
//
// Query Params:
//   - page (int): page number (default 1)
//   - page_size (int): number of items per page (default 20, max 100)
//
// @route GET /api/admin/files
// @response 200 {PaginatedResponse} success - List of files
// @response 500 {AdminResponse} error - Failed to fetch files
func (h *AdminHandler) GetAllFiles(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	files, total, err := h.repo.GetAllFiles(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.AdminResponse{
			Success: false,
			Message: "Failed to get files",
		})
		return
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	c.JSON(http.StatusOK, models.AdminResponse{
		Success: true,
		Message: "Files retrieved successfully",
		Data: models.PaginatedResponse{
			Data:       files,
			Total:      total,
			Page:       page,
			PageSize:   pageSize,
			TotalPages: totalPages,
		},
	})
}

// DeleteFile removes a file from the system by ID.
// A reason must be provided in the request body.
//
// Request Body: DeleteFileRequest (JSON)
//
// @route DELETE /api/admin/files/:id
// @response 200 {AdminResponse} success - File deleted
// @response 400 {AdminResponse} error - Invalid request or UUID
// @response 500 {AdminResponse} error - Database error
func (h *AdminHandler) DeleteFile(c *gin.Context) {
	fileIDStr := c.Param("id")
	fileID, err := uuid.Parse(fileIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.AdminResponse{
			Success: false,
			Message: "Invalid file ID",
		})
		return
	}

	var req models.DeleteFileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.AdminResponse{
			Success: false,
			Message: "Invalid request data: " + err.Error(),
		})
		return
	}

	err = h.repo.DeleteFile(fileID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.AdminResponse{
			Success: false,
			Message: "Failed to delete file: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.AdminResponse{
		Success: true,
		Message: "File deleted successfully",
	})
}

// -------------------------
// Quota Management
// -------------------------

// GetUserQuota returns the storage quota usage for a specific user.
// It queries the Upload Service for live usage and compares it with the quota in the database.
//
// @route GET /api/admin/users/:id/quota
// @response 200 {AdminResponse} success - Quota details
// @response 400 {AdminResponse} error - Invalid UUID
// @response 404 {AdminResponse} error - Quota not found
// @response 503 {AdminResponse} error - Upload service unavailable
func (h *AdminHandler) GetUserQuota(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.AdminResponse{
			Success: false,
			Message: "Invalid user ID",
		})
		return
	}

	usedBytes, err := h.uploadClient.GetUserStorage(c.Request.Context(), userID.String())
	if err != nil {
		log.Printf("ERROR: Failed to get storage from upload-service for user %s: %v", userID, err)
		c.JSON(http.StatusServiceUnavailable, models.AdminResponse{
			Success: false,
			Message: "Could not retrieve user storage data",
		})
		return
	}

	maxBytes, _, err := h.repo.GetUserQuota(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, models.AdminResponse{
			Success: false,
			Message: "Quota plan not found",
		})
		return
	}

	var usagePercentage float64
	if maxBytes > 0 {
		usagePercentage = (float64(usedBytes) / float64(maxBytes)) * 100
	}

	c.JSON(http.StatusOK, models.AdminResponse{
		Success: true,
		Message: "Quota retrieved successfully",
		Data: map[string]interface{}{
			"max_storage_bytes":  maxBytes,
			"used_storage_bytes": usedBytes,
			"available_bytes":    maxBytes - usedBytes,
			"usage_percentage":   usagePercentage,
		},
	})
}

// UpdateUserQuota updates a user's storage quota in the database.
// Ensures the new quota is not less than the user's current usage (validated via Upload Service).
//
// Request Body: UpdateQuotaRequest (JSON)
//
// @route PUT /api/admin/users/:id/quota
// @response 200 {AdminResponse} success - Quota updated
// @response 400 {AdminResponse} error - Invalid UUID, request data, or too-small quota
// @response 503 {AdminResponse} error - Upload service unavailable
// @response 500 {AdminResponse} error - Database error
func (h *AdminHandler) UpdateUserQuota(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.AdminResponse{
			Success: false,
			Message: "Invalid user ID",
		})
		return
	}

	var req models.UpdateQuotaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.AdminResponse{
			Success: false,
			Message: "Invalid request data: " + err.Error(),
		})
		return
	}

	usedBytes, err := h.uploadClient.GetUserStorage(c.Request.Context(), userID.String())
	if err != nil {
		log.Printf("ERROR: Failed to get storage from upload-service for user %s: %v", userID, err)
		c.JSON(http.StatusServiceUnavailable, models.AdminResponse{
			Success: false,
			Message: "Could not retrieve user storage data to validate quota",
		})
		return
	}

	if req.MaxStorageBytes < usedBytes {
		errorMessage := fmt.Sprintf("New quota limit cannot be less than the user's current storage usage")
		c.JSON(http.StatusBadRequest, models.AdminResponse{
			Success: false,
			Message: errorMessage,
		})
		return
	}

	err = h.repo.UpdateUserQuota(userID, req.MaxStorageBytes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.AdminResponse{
			Success: false,
			Message: "Failed to update quota: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.AdminResponse{
		Success: true,
		Message: "Quota updated successfully",
	})
}
