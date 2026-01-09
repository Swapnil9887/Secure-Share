// Package utils provides helper functions for authentication, including JWT generation and verification.
package utils

import (
	"os"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/google/uuid"
)

// jwtSecret holds the secret key used to sign JWT tokens.
// It is loaded from the environment variable JWT_SECRET.
var jwtSecret = []byte(os.Getenv("JWT_SECRET"))

// GenerateToken creates a JWT token for a given user.
// The token contains the user's ID, email, role, and expires in 24 hours.
func GenerateToken(userID uuid.UUID, email string, role string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID.String(),
		"email":   email,
		"role":    role,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	}

	// Create a new JWT token with HS256 signing method
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

// VerifyToken parses and validates a JWT token string.
// Returns the claims (user_id, email, role, exp) if valid, otherwise an error.
func VerifyToken(tokenString string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return jwtSecret, nil
	})
	if err != nil {
		return nil, err
	}

	// Ensure token is valid and claims are of type MapClaims
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, err
}
