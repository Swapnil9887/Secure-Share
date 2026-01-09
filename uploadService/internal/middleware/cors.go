// middleware/cors.go
package middleware

import (
	"log"
	"net/http"
)

// CORSMiddleware handles CORS for all requests
func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Log 
		log.Printf("CORS: %s %s (Origin: %s)", r.Method, r.URL.Path, r.Header.Get("Origin"))
		
		// Set CORS headers
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-User-ID, X-User-Email, X-User-Role")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Max-Age", "86400")

		// Handle preflight OPTIONS request
		if r.Method == "OPTIONS" {
			log.Printf("Handling OPTIONS preflight for: %s", r.URL.Path)
			w.WriteHeader(http.StatusOK)
			return
		}

		// Pass to next middleware
		next.ServeHTTP(w, r)
	})
}