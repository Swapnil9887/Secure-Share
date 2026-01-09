// Package main initializes and starts the Upload Service REST API server.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"uploadService/internal/database"
	"uploadService/internal/handler"
	"uploadService/internal/middleware"
	"uploadService/internal/utils"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

func main() {
	// -------------------------
	// DATABASE INITIALIZATION
	// -------------------------
	err := database.InitDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.CloseDB()

	log.Println("✅ Database connected successfully")

	// Create repository and handlers for file operations
	db := database.GetDB()
	repo := database.NewPGFileRepository(db)
	fileHandler := handler.NewFileHandler(repo)
	internalHandler := handler.NewInternalHandler(repo)

	// -------------------------
	// ROUTER SETUP
	// -------------------------
	router := mux.NewRouter()

	// -------------------------
	// INTERNAL SERVICE-TO-SERVICE ROUTES
	// -------------------------
	// These endpoints are meant to be used internally by other services.
	internalRouter := router.PathPrefix("/internal").Subrouter()
	internalRouter.HandleFunc("/users/{userID}/storage", internalHandler.GetUserStorageUsage).Methods("GET")
	internalRouter.HandleFunc("/files/public", fileHandler.ListPublicFiles).Methods("GET")

	// -------------------------
	// PUBLIC ENDPOINTS (NO AUTH REQUIRED)
	// -------------------------
	// These endpoints are accessible without authentication.
	public := router.PathPrefix("/public").Subrouter()
	public.Use(middleware.CORSMiddleware, middleware.LoggingMiddleware)

	public.HandleFunc("/files/{id}", fileHandler.GetPublicFile).Methods("GET", "OPTIONS")
	public.HandleFunc("/download/{id}", fileHandler.DownloadPublicFile).Methods("GET")
	// Uncomment if you want public listing of all files
	// public.HandleFunc("/files", fileHandler.ListPublicFiles).Methods("GET", "OPTIONS")

	// -------------------------
	// PROTECTED API ENDPOINTS (AUTH REQUIRED)
	// -------------------------
	api := router.PathPrefix("/api").Subrouter()

	// Apply middleware to all protected routes in proper order:
	// 1. CORS for preflight OPTIONS requests
	// 2. Logging to capture request/response times
	// 3. Rate limiting to prevent abuse
	// 4. Authentication
	api.Use(middleware.CORSMiddleware)
	api.Use(middleware.LoggingMiddleware)
	api.Use(middleware.RateLimitMiddleware(middleware.UploadRateLimit))
	api.Use(middleware.AuthMiddleware)

	// Health check endpoint
	api.HandleFunc("/health", utils.HealthHandler).Methods("GET", "OPTIONS")

	// -------------------------
	// FILE OPERATIONS ENDPOINTS
	// -------------------------
	// All endpoints are protected and include "OPTIONS" for CORS preflight support.

	// List user's files
	api.HandleFunc("/files", fileHandler.ListFiles).Methods("GET", "OPTIONS")

	// Upload new files
	api.HandleFunc("/files", fileHandler.HandleUploads).Methods("POST", "OPTIONS")

	// Get file metadata
	api.HandleFunc("/files/{id}", fileHandler.GetFile).Methods("GET", "OPTIONS")

	// Download file
	api.HandleFunc("/files/{id}/download", fileHandler.DownloadFile).Methods("GET", "OPTIONS")

	// Delete file
	api.HandleFunc("/files/{id}", fileHandler.DeleteFile).Methods("DELETE", "OPTIONS")

	// Get storage statistics
	api.HandleFunc("/stats", fileHandler.GetStats).Methods("GET", "OPTIONS")

	// -------------------------
	// SHARE TOGGLE ENDPOINT
	// -------------------------
	// Allows a user to toggle the public/private status of their file.
	api.HandleFunc("/files/{id}/share", func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)

		// Parse file ID
		id, err := uuid.Parse(vars["id"])
		if err != nil {
			http.Error(w, `{"error":"invalid file id"}`, http.StatusBadRequest)
			return
		}

		// Parse user ID from authenticated request
		userIDStr := r.Header.Get("X-User-ID")
		if userIDStr == "" {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			http.Error(w, `{"error":"invalid user id"}`, http.StatusBadRequest)
			return
		}

		// Parse request body
		var body struct {
			IsPublic bool `json:"is_public"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, `{"error":"invalid body"}`, http.StatusBadRequest)
			return
		}

		// Update sharing status in the repository
		if err := repo.UpdateSharing(r.Context(), id, userID, body.IsPublic); err != nil {
			http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusForbidden)
			return
		}

		// Return success response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message":"updated"}`))
	}).Methods("PATCH", "OPTIONS")

	// -------------------------
	// START SERVER
	// -------------------------
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // Default port
	}

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("🚀 REST API server started at http://localhost:%s", port)
	log.Printf("📁 File storage path: %s", os.Getenv("STORAGE_PATH"))
	log.Fatal(server.ListenAndServe())
}
