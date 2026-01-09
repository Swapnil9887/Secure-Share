// Package database provides PostgreSQL connection pooling using pgx.
package database

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

// DB is the global PostgreSQL connection pool.
var DB *pgxpool.Pool

// InitDB initializes the PostgreSQL connection pool with configuration from environment variables.
// It tries DATABASE_URL first, then falls back to individual DB components.
// Configures max connections, idle time, and connection lifetime.
func InitDB() error {
	// Load .env file if exists
	godotenv.Load()

	// Construct connection string
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = fmt.Sprintf(
			"user=%s password=%s host=%s port=%s dbname=%s sslmode=disable",
			getEnv("DB_USER", "postgres"),
			getEnv("DB_PASSWORD", "password"),
			getEnv("DB_HOST", "localhost"),
			getEnv("DB_PORT", "5432"),
			getEnv("DB_NAME", "file_service"),
		)
	}

	// Parse pool configuration
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return fmt.Errorf("unable to parse connection string: %w", err)
	}

	// Set pool parameters
	config.MaxConns = 25
	config.MinConns = 5
	config.MaxConnLifetime = time.Hour
	config.MaxConnIdleTime = 30 * time.Minute

	// Create pool with context timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return fmt.Errorf("unable to create connection pool: %w", err)
	}

	// Ping to verify connection
	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("unable to ping database: %w", err)
	}

	DB = pool
	log.Println("✅ Successfully connected to PostgreSQL database")
	return nil
}

// GetDB returns the global PostgreSQL connection pool.
func GetDB() *pgxpool.Pool {
	return DB
}

// CloseDB closes the global PostgreSQL connection pool.
func CloseDB() {
	if DB != nil {
		DB.Close()
		log.Println("✅ Database connection closed")
	}
}

// getEnv reads an environment variable or returns a default value.
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
