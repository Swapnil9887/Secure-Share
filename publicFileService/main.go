package main

import (
	"log"
	"os"
	"time"

	"publicFileService/internal/handler"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	publicHandler := handler.NewPublicHandler()

	r := gin.Default()

	// Use CORS middleware to allow requests from your frontend
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Define the single public endpoint for the landing page
	r.GET("/public-files", publicHandler.ListAllPublicFiles)

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8085" // Default port for this service
	}

	log.Printf("Public File Service running on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}