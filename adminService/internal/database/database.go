package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq" // PostgreSQL driver
)

// NewDB initializes and returns a new PostgreSQL database connection.
// 
// Behavior:
//   - Loads environment variables from `.env` file if available (using `godotenv`).
//   - Reads database connection details either from a `DATABASE_URL` or from individual
//     environment variables (`DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`).
//   - Attempts to open and ping the database to ensure connectivity.
//
// Returns:
//   - A pointer to `sql.DB` representing the active database connection.
//   - An error if connection initialization fails.
//
// Example usage:
//
//	db, err := database.NewDB()
//	if err != nil {
//	    log.Fatalf("Database connection failed: %v", err)
//	}
//	defer db.Close()
func NewDB() (*sql.DB, error) {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Try DATABASE_URL first
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		// Fall back to building connection string from individual components
		host := getEnv("DB_HOST", "localhost")
		port := getEnv("DB_PORT", "5432")
		user := getEnv("DB_USER", "postgres")
		password := os.Getenv("DB_PASSWORD")
		dbname := getEnv("DB_NAME", "file_service")

		databaseURL = "user=" + user + " dbname=" + dbname + " host=" + host + " port=" + port + " sslmode=disable"
		if password != "" {
			databaseURL = "user=" + user + " password=" + password +
				" dbname=" + dbname + " host=" + host + " port=" + port + " sslmode=disable"
		}
	}

	log.Printf("Connecting to database: %s", databaseURL)

	// Open connection
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Verify connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Println("✅ Successfully connected to PostgreSQL database")
	return db, nil
}

// getEnv retrieves the environment variable by key.
// If the variable is not set, it returns the provided defaultValue.
//
// Example:
//
//	port := getEnv("DB_PORT", "5432")
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
