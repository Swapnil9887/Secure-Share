// Package middleware defines reusable Gin middleware functions for request handling.
// This package ensures proper authentication and authorization checks for incoming requests.
package middleware

import (
	"adminService/internal/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// AdminAuthMiddleware ensures that a request is authenticated with a valid token
// and authorized with admin privileges.
//
// Workflow:
//   1. Checks for the presence of an "Authorization" header.
//   2. Validates the token with the external Auth Service.
//   3. Verifies that the authenticated user has the "admin" role.
//   4. If valid, injects user details (ID, Email, Role) into the request context.
//
// Responses:
//   - 401 Unauthorized: Missing/invalid token or malformed header.
//   - 403 Forbidden: Authenticated user is not an admin.
//   - Proceeds with request if validation succeeds.
//
// Example usage:
//
//	r := gin.Default()
//	authClient := utils.NewAuthClient("http://auth-service")
//	r.Use(middleware.AdminAuthMiddleware(authClient))
//
// @param authClient *utils.AuthClient - client used to validate tokens with the Auth Service.
// @return gin.HandlerFunc - the middleware function.
func AdminAuthMiddleware(authClient *utils.AuthClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extract Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		// Extract Bearer token
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Bearer token required"})
			c.Abort()
			return
		}

		// Validate token with Auth Service
		user, err := authClient.ValidateToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token", "details": err.Error()})
			c.Abort()
			return
		}

		// Ensure user has admin role
		if user.Role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Admin access required"})
			c.Abort()
			return
		}

		// Store user details in request context for downstream handlers
		c.Set("userID", user.ID.String())
		c.Set("userEmail", user.Email)
		c.Set("userRole", user.Role)

		// Continue to the next handler
		c.Next()
	}
}
