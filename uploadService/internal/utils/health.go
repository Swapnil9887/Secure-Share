// Package utils provides utility functions and types for service health monitoring.
package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// HealthStatus represents the health state of a service component.
type HealthStatus string

const (
	Healthy   HealthStatus = "healthy"   // Service/component is operating normally
	Unhealthy HealthStatus = "unhealthy" // Service/component is down or unavailable
	Degraded  HealthStatus = "degraded"  // Service/component is partially degraded
)

// HealthCheck represents the overall health status of a service and its dependencies.
type HealthCheck struct {
	Service     string                 `json:"service"`     // Name of the service
	Status      HealthStatus           `json:"status"`      // Overall status
	Timestamp   time.Time              `json:"timestamp"`   // Time of the health check
	Version     string                 `json:"version"`     // Service version
	Uptime      string                 `json:"uptime"`      // Service uptime
	Checks      map[string]CheckResult `json:"checks"`      // Detailed checks for dependencies
	Environment string                 `json:"environment"` // Current environment (e.g., dev, prod)
}

// CheckResult represents the health check result of a single dependency or component.
type CheckResult struct {
	Status    HealthStatus `json:"status"`              // Component status
	Message   string       `json:"message,omitempty"`   // Optional description of the check
	Duration  string       `json:"duration,omitempty"`  // Time taken for the check
	Timestamp time.Time    `json:"timestamp"`           // Time when check was performed
}

// HealthChecker performs health checks for the service and its dependencies.
type HealthChecker struct {
	service   string        // Name of the service
	version   string        // Service version
	startTime time.Time     // Time when the service started
	db        *pgxpool.Pool // Database connection pool
	searchURL string        // URL of the search service
	authURL   string        // URL of the authentication service
}

var healthChecker *HealthChecker

// InitHealthChecker initializes the global health checker with service info and dependencies.
func InitHealthChecker(service, version string, db *pgxpool.Pool, searchURL, authURL string) {
	healthChecker = &HealthChecker{
		service:   service,
		version:   version,
		startTime: time.Now(),
		db:        db,
		searchURL: searchURL,
		authURL:   authURL,
	}
}

// GetHealthStatus returns the current health check of the service and its dependencies.
func GetHealthStatus() *HealthCheck {
	if healthChecker == nil {
		return &HealthCheck{
			Service:     "upload-service",
			Status:      Unhealthy,
			Timestamp:   time.Now(),
			Version:     "unknown",
			Uptime:      "0s",
			Checks:      map[string]CheckResult{},
			Environment: "unknown",
		}
	}

	checks := make(map[string]CheckResult)
	overallStatus := Healthy

	// Perform individual checks
	dbCheck := checkDatabase()
	checks["database"] = dbCheck
	if dbCheck.Status != Healthy {
		overallStatus = Unhealthy
	}

	searchCheck := checkSearchService()
	checks["search_service"] = searchCheck
	if searchCheck.Status != Healthy && overallStatus == Healthy {
		overallStatus = Degraded
	}

	authCheck := checkAuthService()
	checks["auth_service"] = authCheck
	if authCheck.Status != Healthy && overallStatus == Healthy {
		overallStatus = Degraded
	}

	storageCheck := checkStorage()
	checks["storage"] = storageCheck
	if storageCheck.Status != Healthy {
		overallStatus = Unhealthy
	}

	return &HealthCheck{
		Service:     healthChecker.service,
		Status:      overallStatus,
		Timestamp:   time.Now(),
		Version:     healthChecker.version,
		Uptime:      time.Since(healthChecker.startTime).String(),
		Checks:      checks,
		Environment: getEnvironment(),
	}
}

// checkDatabase verifies the database connection and returns the result.
func checkDatabase() CheckResult {
	start := time.Now()
	if healthChecker.db == nil {
		return CheckResult{
			Status:    Unhealthy,
			Message:   "Database connection not initialized",
			Timestamp: time.Now(),
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := healthChecker.db.Ping(ctx)
	duration := time.Since(start)

	if err != nil {
		return CheckResult{
			Status:    Unhealthy,
			Message:   fmt.Sprintf("Database ping failed: %v", err),
			Duration:  duration.String(),
			Timestamp: time.Now(),
		}
	}

	return CheckResult{
		Status:    Healthy,
		Message:   "Database connection healthy",
		Duration:  duration.String(),
		Timestamp: time.Now(),
	}
}

// checkSearchService verifies the search service is reachable and healthy.
func checkSearchService() CheckResult {
	start := time.Now()
	if healthChecker.searchURL == "" {
		return CheckResult{
			Status:    Unhealthy,
			Message:   "Search service URL not configured",
			Timestamp: time.Now(),
		}
	}

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(healthChecker.searchURL + "/api/health")
	duration := time.Since(start)
	if err != nil {
		return CheckResult{
			Status:    Unhealthy,
			Message:   fmt.Sprintf("Search service unreachable: %v", err),
			Duration:  duration.String(),
			Timestamp: time.Now(),
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return CheckResult{
			Status:    Unhealthy,
			Message:   fmt.Sprintf("Search service returned status %d", resp.StatusCode),
			Duration:  duration.String(),
			Timestamp: time.Now(),
		}
	}

	return CheckResult{
		Status:    Healthy,
		Message:   "Search service healthy",
		Duration:  duration.String(),
		Timestamp: time.Now(),
	}
}

// checkAuthService verifies the authentication service is reachable and healthy.
func checkAuthService() CheckResult {
	start := time.Now()
	if healthChecker.authURL == "" {
		return CheckResult{
			Status:    Unhealthy,
			Message:   "Auth service URL not configured",
			Timestamp: time.Now(),
		}
	}

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(healthChecker.authURL + "/api/health")
	duration := time.Since(start)
	if err != nil {
		return CheckResult{
			Status:    Unhealthy,
			Message:   fmt.Sprintf("Auth service unreachable: %v", err),
			Duration:  duration.String(),
			Timestamp: time.Now(),
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return CheckResult{
			Status:    Unhealthy,
			Message:   fmt.Sprintf("Auth service returned status %d", resp.StatusCode),
			Duration:  duration.String(),
			Timestamp: time.Now(),
		}
	}

	return CheckResult{
		Status:    Healthy,
		Message:   "Auth service healthy",
		Duration:  duration.String(),
		Timestamp: time.Now(),
	}
}

// checkStorage verifies that the local storage directory exists and is writable.
func checkStorage() CheckResult {
	start := time.Now()
	storagePath := os.Getenv("STORAGE_PATH")
	if storagePath == "" {
		storagePath = "./uploads"
	}

	err := os.MkdirAll(storagePath, 0755)
	duration := time.Since(start)
	if err != nil {
		return CheckResult{
			Status:    Unhealthy,
			Message:   fmt.Sprintf("Storage directory not accessible: %v", err),
			Duration:  duration.String(),
			Timestamp: time.Now(),
		}
	}

	testFile := fmt.Sprintf("%s/.health_check_%d", storagePath, time.Now().Unix())
	err = os.WriteFile(testFile, []byte("health check"), 0644)
	if err != nil {
		return CheckResult{
			Status:    Unhealthy,
			Message:   fmt.Sprintf("Storage directory not writable: %v", err),
			Duration:  duration.String(),
			Timestamp: time.Now(),
		}
	}
	os.Remove(testFile)

	return CheckResult{
		Status:    Healthy,
		Message:   "Storage directory healthy",
		Duration:  duration.String(),
		Timestamp: time.Now(),
	}
}

// getEnvironment returns the current environment or defaults to "development".
func getEnvironment() string {
	env := os.Getenv("ENVIRONMENT")
	if env == "" {
		env = "development"
	}
	return env
}

// HealthHandler is an HTTP handler that returns the service's current health check as JSON.
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	health := GetHealthStatus()

	w.Header().Set("Content-Type", "application/json")
	statusCode := http.StatusOK
	if health.Status == Unhealthy {
		statusCode = http.StatusServiceUnavailable
	}

	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(health)
}
