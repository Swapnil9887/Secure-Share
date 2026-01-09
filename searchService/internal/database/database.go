package database

import (
    "log"
    "os"

    "github.com/joho/godotenv"
)

// This file is kept simple since we're using Elasticsearch directly
// through the repository pattern

func LoadConfig() {
    if err := godotenv.Load(); err != nil {
        log.Println("No .env file found, using system environment variables")
    }
}

func GetEnv(key, defaultValue string) string {
    value := os.Getenv(key)
    if value == "" {
        return defaultValue
    }
    return value
}