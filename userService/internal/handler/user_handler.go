package handler

import (
	"userService/internal/database"
	"userService/internal/models"
	"userService/internal/utils"
	"userService/internal/clients"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"log"
)

type UserHandler struct {
	repo    *database.UserRepository
	quotaMgr *utils.QuotaManager
	uploadClient *clients.UploadServiceClient
}

func NewUserHandler(repo *database.UserRepository) *UserHandler {
    return &UserHandler{
        repo:         repo,
        quotaMgr:     utils.NewQuotaManager(),
        uploadClient: clients.NewUploadServiceClient(),
    }
}

func (h *UserHandler) GetProfile(c *gin.Context) {
	userID, err := uuid.Parse(c.MustGet("userID").(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	profile, err := h.repo.GetUserProfile(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Profile not found"})
		return
	}

	c.JSON(http.StatusOK, profile)
}

func (h *UserHandler) GetQuota(c *gin.Context) {
    // 1. Get user ID from the JWT token
    userIDStr := c.MustGet("userID").(string)
    userID, err := uuid.Parse(userIDStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID in token"})
        return
    }

    // 2. Fetch the REAL-TIME used storage from the uploadService
    usedStorage, err := h.uploadClient.GetUserStorage(c.Request.Context(), userID.String())
    if err != nil {
        log.Printf("ERROR: Failed to fetch storage from uploadService for user %s: %v", userID, err)
        c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Could not retrieve storage statistics"})
        return
    }

    // 3. Get the user's plan limits (max storage) from the local database
    quotaPlan, err := h.repo.GetUserQuota(userID)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Quota plan not found for user"})
        return
    }
    maxStorage := quotaPlan.MaxStorageBytes

    // 4. Calculate the final response with the fresh data
    availableBytes := maxStorage - usedStorage
    if availableBytes < 0 {
        availableBytes = 0
    }

    var usagePercentage float64
    if maxStorage > 0 {
        usagePercentage = (float64(usedStorage) / float64(maxStorage)) * 100
    }

    // 5. Build and send the final, accurate response
    response := models.QuotaResponse{
        UsedStorageBytes:       usedStorage,
        MaxStorageBytes:        maxStorage,
        AvailableBytes:         availableBytes,
        UsagePercentage:        usagePercentage,
        UsedHumanReadable:      h.quotaMgr.FormatBytes(usedStorage),
        MaxHumanReadable:       h.quotaMgr.FormatBytes(maxStorage),
        AvailableHumanReadable: h.quotaMgr.FormatBytes(availableBytes),
    }

    c.JSON(http.StatusOK, response)
}

func (h *UserHandler) ValidateQuota(c *gin.Context) {
	userID, err := uuid.Parse(c.MustGet("userID").(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	fileSizeStr := c.Query("file_size")
	fileSize, err := strconv.ParseInt(fileSizeStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid file size"})
		return
	}

	quota, err := h.repo.GetUserQuota(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Quota not found"})
		return
	}

	if err := h.quotaMgr.CheckQuota(quota.UsedStorageBytes, quota.MaxStorageBytes, fileSize); err != nil {
		c.JSON(http.StatusForbidden, gin.H{
			"error":   "Quota exceeded",
			"details": err.Error(),
			"quota":   h.quotaMgr.GetQuotaResponse(quota),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"valid": true,
		"quota": h.quotaMgr.GetQuotaResponse(quota),
	})
}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID, err := uuid.Parse(c.MustGet("userID").(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var req models.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.repo.UpdateProfile(userID, req.FullName); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update profile"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Profile updated successfully"})
}

func (h *UserHandler) UpdateSettings(c *gin.Context) {
	userID, err := uuid.Parse(c.MustGet("userID").(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var req models.UpdateSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	settings := models.UserSettings{
		Notifications: req.Notifications,
		Theme:         req.Theme,
	}

	if err := h.repo.UpdateSettings(userID, settings); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update settings"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Settings updated successfully"})
}

func (h *UserHandler) GetStorageStats(c *gin.Context) {
	userID, err := uuid.Parse(c.MustGet("userID").(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	stats, err := h.repo.GetStorageStats(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Storage stats not found"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

func (h *UserHandler) CreateUserProfileInternal(c *gin.Context) {
    if c.GetHeader("X-Internal-Request") != "true" {
        c.JSON(http.StatusForbidden, gin.H{"error": "Forbidden: Internal endpoint only"})
        return
    }

    // Define a struct to bind the incoming JSON body
    var req struct {
        UserID   string `json:"user_id"`
        FullName string `json:"full_name"`
    }

    // Bind the JSON from the request body to the struct
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: " + err.Error()})
        return
    }

    userID, err := uuid.Parse(req.UserID)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID format in request body"})
        return
    }
    
    if err := h.repo.CreateUserProfile(userID, req.FullName); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user profile"})
        return
    }
    
    // Also create the user's quota record
    if err := h.repo.CreateUserQuota(userID); err != nil {
        // This could be made more robust (e.g., transactional), but for now, we'll log it
        log.Printf("WARN: User profile was created for %s, but quota creation failed: %v", userID, err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user quota"})
        return
    }
    
    c.JSON(http.StatusCreated, gin.H{"message": "User profile and quota created successfully"})
}


func (h *UserHandler) GetUsersBatch(c *gin.Context) {
    // Check for an internal request header for security
    if c.GetHeader("X-Internal-Request") != "true" {
        c.JSON(http.StatusForbidden, gin.H{"error": "Forbidden: Internal endpoint only"})
        c.Abort()
        return
    }

    // Get IDs from the query parameter (e.g., "?ids=id1,id2,id3")
    idsQuery := c.Query("ids")
    if idsQuery == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User IDs are required"})
        return
    }

    log.Printf("DEBUG: Received batch request for IDs: %s", idsQuery)
    
    userIDStrings := strings.Split(idsQuery, ",")
    var userIDs []uuid.UUID
    for _, idStr := range userIDStrings {
        id, err := uuid.Parse(idStr)
        if err == nil {
            userIDs = append(userIDs, id)
        } else {
            log.Printf("WARN: Failed to parse user ID: %s", idStr)
        }
    }

    log.Printf("DEBUG: Parsed %d valid UUIDs from request", len(userIDs))
    
    if len(userIDs) == 0 {
        c.JSON(http.StatusOK, []interface{}{}) // Return empty list if no valid IDs
        return
    }

    // Fetch user profiles from the database
    profiles, err := h.repo.GetUsersByIDs(userIDs)
    if err != nil {
        log.Printf("ERROR: Failed to retrieve user profiles: %v", err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve user profiles"})
        return
    }

    log.Printf("DEBUG: Found %d user profiles in database", len(profiles))
    for i, profile := range profiles {
        log.Printf("DEBUG: Profile %d: ID=%s, FullName='%s'", i, profile.UserID, profile.FullName)
    }

    c.JSON(http.StatusOK, profiles)
}