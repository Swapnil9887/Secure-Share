// Package middleware provides HTTP middlewares for authentication and logging.
package middleware

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"uploadService/internal/utils"
)

// AuthMiddleware validates JWT tokens from the auth service for protected routes.
// It skips authentication for public endpoints and health checks.
//
// Adds user info to request headers: X-User-ID, X-User-Email, X-User-Role.
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Skip auth for public routes and health check
		if strings.HasPrefix(r.URL.Path, "/public/") || r.URL.Path == "/api/health" {
			next.ServeHTTP(w, r)
			return
		}

		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			sendUnauthorized(w, "Authorization header required")
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			sendUnauthorized(w, "Bearer token required")
			return
		}

		// Validate token with auth service
		authServiceURL := os.Getenv("AUTH_SERVICE_URL")
		if authServiceURL == "" {
			authServiceURL = "http://localhost:8081" // Default for development
		}

		authClient := utils.NewAuthClient(authServiceURL)
		user, err := authClient.ValidateToken(tokenString)
		if err != nil {
			log.Printf("Token validation failed: %v", err)
			sendUnauthorized(w, "Invalid token: "+err.Error())
			return
		}

		// Add user info to request headers for downstream handlers
		r.Header.Set("X-User-ID", user.ID.String())
		r.Header.Set("X-User-Email", user.Email)
		r.Header.Set("X-User-Role", user.Role)

		next.ServeHTTP(w, r)
	})
}

// LoggingMiddleware logs basic request info: method, path, and duration.
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %v", r.Method, r.URL.Path, time.Since(start))
	})
}

// sendUnauthorized sends a 401 Unauthorized response with a JSON error message.
func sendUnauthorized(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.WriteHeader(http.StatusUnauthorized)
	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}
