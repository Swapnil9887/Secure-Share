// userService/internal/middleware/auth_middleware.go
package middleware

import (
	"log"
	"net/http"
	"strings"
	"userService/internal/utils"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(authClient *utils.AuthClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Bearer token required"})
			c.Abort()
			return
		}

		// Call auth service to validate token
		user, err := authClient.ValidateToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token", "details": err.Error()})
			c.Abort()
			return
		}

		// Set user information in context
		c.Set("userID", user.ID.String())
		c.Set("userEmail", user.Email)
		c.Set("userRole", user.Role)
		log.Printf("User ID %s", user.ID.String())

		c.Next()
	}
}
