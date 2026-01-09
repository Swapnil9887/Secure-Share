// Package database provides helpers for connecting to PostgreSQL.
package database

import (
	"database/sql"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

// NewDB initializes and returns a PostgreSQL DB connection using env vars.
func NewDB() (*sql.DB, error) {
	// Load .env if present
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Use DATABASE_URL if set, else build from components
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		host := getEnv("DB_HOST", "localhost")
		port := getEnv("DB_PORT", "5432")
		user := getEnv("DB_USER", "postgres")
		password := os.Getenv("DB_PASSWORD")
		dbname := getEnv("DB_NAME", "file_service")

		databaseURL = "user=" + user + " dbname=" + dbname + " host=" + host + " port=" + port + " sslmode=disable"
		if password != "" {
			databaseURL = "user=" + user + " password=" + password + " dbname=" + dbname + " host=" + host + " port=" + port + " sslmode=disable"
		}
	}

	log.Printf("Connecting to database: %s", databaseURL)

	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	log.Println("Connected to database successfully")
	return db, nil
}

// getEnv returns the env var value or a default if not set.
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
