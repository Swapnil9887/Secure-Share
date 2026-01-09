// main.go
// Entry point for the Admin Service microservice.
// This service provides administrative APIs for user management, file management, quota management, 
// and system statistics. It connects to the database, sets up authentication with the Auth Service, 
// and starts the HTTP server using Gin.

package main

import (
	"adminService/internal/database"
	"adminService/internal/handler"
	"adminService/internal/middleware"
	"adminService/internal/utils"
	"log"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables from .env file if present
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Initialize database connection
	db, err := database.NewDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Set up Auth Service client
	authServiceURL := os.Getenv("AUTH_SERVICE_URL")
	if authServiceURL == "" {
		authServiceURL = "http://localhost:8081"
	}
	authClient := utils.NewAuthClient(authServiceURL)

	// Initialize repository and handlers
	adminRepo := database.NewAdminRepository(db)
	adminHandler := handler.NewAdminHandler(adminRepo)

	// Initialize Gin router
	r := gin.Default()

	// Configure CORS to allow frontend applications to access this service
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "Accept"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Health check endpoint (no authentication required)
	// GET /api/health
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":    "healthy",
			"service":   "admin-service",
			"timestamp": "2025-09-18T10:00:00Z",
		})
	})

	// Group all admin-related routes under /api/admin
	// These routes require admin authentication via middleware
	admin := r.Group("/api/admin")
	admin.Use(middleware.AdminAuthMiddleware(authClient))
	{
		// System statistics
		// GET /api/admin/stats
		admin.GET("/stats", adminHandler.GetSystemStats)

		// User management endpoints
		// GET /api/admin/users            -> Get list of all users
		// GET /api/admin/users/:id        -> Get user by ID
		// POST /api/admin/users           -> Create new user
		// PUT /api/admin/users/:id        -> Update existing user
		// DELETE /api/admin/users/:id     -> Delete user by ID
		admin.GET("/users", adminHandler.GetAllUsers)
		admin.GET("/users/:id", adminHandler.GetUser)
		admin.POST("/users", adminHandler.CreateUser)
		admin.PUT("/users/:id", adminHandler.UpdateUser)
		admin.DELETE("/users/:id", adminHandler.DeleteUser)

		// File management endpoints
		// GET /api/admin/files            -> List all files
		// DELETE /api/admin/files/:id     -> Delete file by ID
		admin.GET("/files", adminHandler.GetAllFiles)
		admin.DELETE("/files/:id", adminHandler.DeleteFile)

		// User quota management endpoints
		// GET /api/admin/users/:id/quota  -> Get user's storage quota
		// PUT /api/admin/users/:id/quota  -> Update user's storage quota
		admin.GET("/users/:id/quota", adminHandler.GetUserQuota)
		admin.PUT("/users/:id/quota", adminHandler.UpdateUserQuota)
	}

	// Determine the server port from environment variable, default to 8084
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8084"
	}

	// Start the Gin HTTP server
	log.Printf("Admin service running on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
