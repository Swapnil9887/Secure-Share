// Package handler provides HTTP handlers for internal service endpoints.
package handler

import (
	"encoding/json"
	"net/http"
	"uploadService/internal/database"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// InternalHandler handles requests from internal services (e.g., user-service, auth-service).
type InternalHandler struct {
	Repo database.FileRepository
}

// NewInternalHandler creates a new InternalHandler with the given repository.
func NewInternalHandler(repo database.FileRepository) *InternalHandler {
	return &InternalHandler{Repo: repo}
}

// GetUserStorageUsage handles GET requests to fetch a user's total storage usage.
//
// URL pattern: /internal/users/{userID}/storage
// Response: JSON {"total_storage_used": <int64>}
func (h *InternalHandler) GetUserStorageUsage(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userIDStr, ok := vars["userID"]
	if !ok {
		http.Error(w, `{"error": "user ID is required"}`, http.StatusBadRequest)
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		http.Error(w, `{"error": "invalid user ID format"}`, http.StatusBadRequest)
		return
	}

	totalSize, err := h.Repo.GetUserStorageUsage(r.Context(), userID)
	if err != nil {
		http.Error(w, `{"error": "failed to calculate storage"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int64{
		"total_storage_used": totalSize,
	})
}
