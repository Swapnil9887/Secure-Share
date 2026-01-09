package middleware

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type RateLimiter struct {
	requests map[string][]time.Time
	mutex    sync.RWMutex
	limit    int
	window   time.Duration
}

type RateLimitConfig struct {
	Limit  int           `json:"limit"`
	Window time.Duration `json:"window"`
}

var (
	// Default rate limits
	DefaultRateLimit = RateLimitConfig{
		Limit:  100, // requests per window
		Window: time.Minute,
	}
	
	// Upload-specific rate limits (more restrictive)
	UploadRateLimit = RateLimitConfig{
		Limit:  10, // uploads per window
		Window: time.Minute,
	}
)

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		requests: make(map[string][]time.Time),
		limit:    limit,
		window:   window,
	}
}

func (rl *RateLimiter) Allow(clientID string) bool {
	rl.mutex.Lock()
	defer rl.mutex.Unlock()

	now := time.Now()
	cutoff := now.Add(-rl.window)

	// Clean old requests
	if requests, exists := rl.requests[clientID]; exists {
		var validRequests []time.Time
		for _, reqTime := range requests {
			if reqTime.After(cutoff) {
				validRequests = append(validRequests, reqTime)
			}
		}
		rl.requests[clientID] = validRequests
	}

	// Check if under limit
	if len(rl.requests[clientID]) >= rl.limit {
		return false
	}

	// Add current request
	rl.requests[clientID] = append(rl.requests[clientID], now)
	return true
}

func (rl *RateLimiter) GetRemainingRequests(clientID string) int {
	rl.mutex.RLock()
	defer rl.mutex.RUnlock()

	requests := rl.requests[clientID]
	return rl.limit - len(requests)
}

func (rl *RateLimiter) GetResetTime(clientID string) time.Time {
	rl.mutex.RLock()
	defer rl.mutex.RUnlock()

	requests := rl.requests[clientID]
	if len(requests) == 0 {
		return time.Now()
	}

	// Return the time when the oldest request will expire
	oldestRequest := requests[0]
	return oldestRequest.Add(rl.window)
}

// Rate limiting middleware
func RateLimitMiddleware(rateLimitConfig RateLimitConfig) func(http.Handler) http.Handler {
	rateLimiter := NewRateLimiter(rateLimitConfig.Limit, rateLimitConfig.Window)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Skip rate limiting for health checks
			if r.URL.Path == "/api/health" {
				next.ServeHTTP(w, r)
				return
			}

			// Get client identifier (IP + User-Agent for better identification)
			clientIP := getClientIP(r)
			userAgent := r.Header.Get("User-Agent")
			clientID := fmt.Sprintf("%s:%s", clientIP, userAgent)

			if !rateLimiter.Allow(clientID) {
				remaining := rateLimiter.GetRemainingRequests(clientID)
				resetTime := rateLimiter.GetResetTime(clientID)

				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", rateLimitConfig.Limit))
				w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))
				w.Header().Set("X-RateLimit-Reset", fmt.Sprintf("%d", resetTime.Unix()))
				w.WriteHeader(http.StatusTooManyRequests)

				json.NewEncoder(w).Encode(map[string]interface{}{
					"error":   "Rate limit exceeded",
					"message": fmt.Sprintf("Too many requests. Limit: %d per %v", rateLimitConfig.Limit, rateLimitConfig.Window),
					"retry_after": int(time.Until(resetTime).Seconds()),
				})
				return
			}

			// Add rate limit headers
			remaining := rateLimiter.GetRemainingRequests(clientID)
			resetTime := rateLimiter.GetResetTime(clientID)
			w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", rateLimitConfig.Limit))
			w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))
			w.Header().Set("X-RateLimit-Reset", fmt.Sprintf("%d", resetTime.Unix()))

			next.ServeHTTP(w, r)
		})
	}
}

func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header first (for load balancers/proxies)
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return xff
	}

	// Check X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}

	// Fall back to RemoteAddr
	ip := r.RemoteAddr
	if ip == "" {
		return "unknown"
	}

	return ip
}
