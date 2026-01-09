// Package models defines core data structures for authentication and user management.
package models

import (
	"time"

	"github.com/google/uuid"
)

// User represents an application user stored in the database.
// PasswordHash is excluded from JSON responses for security.
type User struct {
	ID           uuid.UUID `json:"id" db:"id"`
	Email        string    `json:"email" db:"email"`
	Name         string    `json:"name" db:"name"`
	PasswordHash string    `json:"-" db:"password_hash"`
	Role         string    `json:"role" db:"role"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
	IsActive     bool      `json:"is_active" db:"is_active"`
}

// RegisterRequest holds the payload for user registration requests.
// Requires a valid email, password (min length 8), and name.
type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Name     string `json:"name" binding:"required"`
}

// LoginRequest holds the payload for user login requests.
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// AuthResponse is returned after successful authentication.
// Includes a JWT token and the authenticated user's info.
type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}
