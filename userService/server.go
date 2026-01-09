package main

import (
	"log"
	"os"
	"time"
	"userService/internal/database"
	"userService/internal/handler"
	"userService/internal/middleware"
	"userService/internal/utils"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	_ = godotenv.Load()

	// Initialize database
	db, err := database.NewDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Auth client
	authURL := os.Getenv("AUTH_SERVICE_URL")
	if authURL == "" {
		authURL = "http://localhost:8081"
	}
	authClient := utils.NewAuthClient(authURL)

	// Repositories and handlers
	userRepo := database.NewUserRepository(db)
	userHandler := handler.NewUserHandler(userRepo)

	// Initialize Gin router with CORS
	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// INTERNAL routes (service-to-service)
	internal := r.Group("/internal/users")
	internal.POST("/profile", userHandler.CreateUserProfileInternal)
	internal.GET("/batch", userHandler.GetUsersBatch)

	// API routes (frontend-facing, auth required)
	api := r.Group("/api/users")
	api.Use(middleware.AuthMiddleware(authClient))
	api.GET("/profile", userHandler.GetProfile)
	api.PUT("/profile", userHandler.UpdateProfile)
	api.GET("/quota", userHandler.GetQuota)
	api.GET("/quota/validate", userHandler.ValidateQuota)
	api.GET("/stats", userHandler.GetStorageStats)
	api.PUT("/settings", userHandler.UpdateSettings)

	// Start server
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8082"
	}
	log.Printf("User service running on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
