package database

import (
    "authService/internal/models"
    "database/sql"
    "time"

    "github.com/google/uuid"
    "golang.org/x/crypto/bcrypt"
)

// AuthRepository handles user-related DB operations.
type AuthRepository struct {
    db *sql.DB
}

// NewAuthRepository creates a new AuthRepository instance.
func NewAuthRepository(db *sql.DB) *AuthRepository {
    return &AuthRepository{db: db}
}

// CreateUser inserts a new user into the database with a hashed password.
func (r *AuthRepository) CreateUser(user *models.User, password string) error {
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    if err != nil {
        return err
    }

    query := `INSERT INTO users (id, email, name, password_hash, role, created_at, updated_at, is_active) 
              VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

    user.ID = uuid.New()
    user.PasswordHash = string(hashedPassword)
    user.CreatedAt = time.Now()
    user.UpdatedAt = time.Now()
    user.IsActive = true

    if user.Role == "" {
        user.Role = "user"
    }

    _, err = r.db.Exec(query, user.ID, user.Email, user.Name, user.PasswordHash, user.Role,
        user.CreatedAt, user.UpdatedAt, user.IsActive)
    return err
}

// GetUserByEmail fetches a user by email if active.
func (r *AuthRepository) GetUserByEmail(email string) (*models.User, error) {
    query := `SELECT id, email, name, password_hash, role, created_at, updated_at, is_active 
              FROM users WHERE email = $1 AND is_active = true`

    var user models.User
    err := r.db.QueryRow(query, email).Scan(
        &user.ID, &user.Email, &user.Name, &user.PasswordHash, &user.Role,
        &user.CreatedAt, &user.UpdatedAt, &user.IsActive,
    )

    if err != nil {
        return nil, err
    }
    return &user, nil
}

// GetUserByID fetches a user by ID if active.
func (r *AuthRepository) GetUserByID(id uuid.UUID) (*models.User, error) {
    query := `SELECT id, email, name, password_hash, role, created_at, updated_at, is_active 
              FROM users WHERE id = $1 AND is_active = true`

    var user models.User
    err := r.db.QueryRow(query, id).Scan(
        &user.ID, &user.Email, &user.Name, &user.PasswordHash, &user.Role,
        &user.CreatedAt, &user.UpdatedAt, &user.IsActive,
    )

    if err != nil {
        return nil, err
    }
    return &user, nil
}
