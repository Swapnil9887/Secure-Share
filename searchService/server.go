package main

import (
	"log"
	"os"
	"time"

	"searchService/internal/database"
	"searchService/internal/handler"
	"searchService/internal/middleware"
	"searchService/internal/utils"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// main initializes and runs the Search Service.
// It sets up Elasticsearch, repositories, handlers, routes, and middleware.
// The service exposes both public (authenticated) and internal (service-to-service) endpoints.
func main() {
	// Load environment configuration
	database.LoadConfig()

	// Initialize Elasticsearch client
	esClient, err := utils.NewElasticsearchClient()
	if err != nil {
		log.Fatal("Failed to connect to Elasticsearch:", err)
	}

	// Create repository and handler
	searchRepo := database.NewSearchRepository(esClient)
	searchHandler := handler.NewSearchHandler(searchRepo)

	// Initialize Gin router
	r := gin.Default()

	// Configure CORS for frontend
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"}, // Frontend URL
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Initialize Auth client for JWT validation
	authServiceURL := os.Getenv("AUTH_SERVICE_URL")
	if authServiceURL == "" {
		authServiceURL = "http://localhost:8081"
	}
	authClient := utils.NewAuthClient(authServiceURL)

	// Public health check endpoint
	r.GET("/health", searchHandler.HealthCheck)

	// Group for PUBLIC-FACING, authenticated routes
	api := r.Group("/api")
	{
		searchGroup := api.Group("/search")
		searchGroup.Use(middleware.AuthMiddleware(authClient)) // JWT auth middleware
		searchGroup.GET("", searchHandler.SearchFiles)          // Search files endpoint
		searchGroup.GET("/filters", searchHandler.GetFilterOptions) // Get search filters
	}

	// Group for INTERNAL, service-to-service routes
	internal := r.Group("/internal")
	{
		searchGroup := internal.Group("/search")
		searchGroup.POST("/index", searchHandler.IndexFile) // Index a file in Elasticsearch
		searchGroup.DELETE("/:id", searchHandler.DeleteFile) // Delete a file from index
	}

	// Start the server
	port := database.GetEnv("SERVER_PORT", "8083")
	log.Printf("Search service running on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
