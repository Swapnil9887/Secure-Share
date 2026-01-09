package database

import (
	"database/sql"
	"encoding/json"
	"log"
	"strconv"
	"strings"
	"time"
	"userService/internal/models"

	"github.com/google/uuid"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create a new user profile with default storage stats and settings
func (r *UserRepository) CreateUserProfile(userID uuid.UUID, fullName string) error {
	query := `INSERT INTO user_profiles (user_id, full_name, storage_stats, settings) VALUES ($1, $2, $3, $4)`

	stats := models.StorageStats{}
	settings := models.UserSettings{Notifications: true, Theme: "light"}

	statsJSON, _ := json.Marshal(stats)
	settingsJSON, _ := json.Marshal(settings)

	_, err := r.db.Exec(query, userID, fullName, statsJSON, settingsJSON)
	return err
}

// Create default user quota (10MB)
func (r *UserRepository) CreateUserQuota(userID uuid.UUID) error {
	query := `INSERT INTO user_quotas (user_id, max_storage_bytes, used_storage_bytes) VALUES ($1, $2, $3)`
	_, err := r.db.Exec(query, userID, 10*1024*1024, 0)
	return err
}

// Fetch user profile
func (r *UserRepository) GetUserProfile(userID uuid.UUID) (*models.UserProfile, error) {
	query := `SELECT user_id, full_name, storage_stats, settings, created_at, updated_at FROM user_profiles WHERE user_id = $1`
	var profile models.UserProfile
	var statsJSON, settingsJSON []byte

	err := r.db.QueryRow(query, userID).Scan(
		&profile.UserID, &profile.FullName, &statsJSON, &settingsJSON,
		&profile.CreatedAt, &profile.UpdatedAt,
	)
	if err != nil {
		log.Printf("Failed to get user profile for %s: %v", userID, err)
		return nil, err
	}

	json.Unmarshal(statsJSON, &profile.StorageStats)
	json.Unmarshal(settingsJSON, &profile.Settings)
	return &profile, nil
}

// Fetch user quota
func (r *UserRepository) GetUserQuota(userID uuid.UUID) (*models.UserQuota, error) {
	query := `SELECT user_id, max_storage_bytes, used_storage_bytes, updated_at FROM user_quotas WHERE user_id = $1`
	var quota models.UserQuota
	err := r.db.QueryRow(query, userID).Scan(&quota.UserID, &quota.MaxStorageBytes, &quota.UsedStorageBytes, &quota.UpdatedAt)
	if err != nil {
		log.Printf("Failed to get quota for %s: %v", userID, err)
		return nil, err
	}
	return &quota, nil
}

// Update used storage
func (r *UserRepository) UpdateStorageUsage(userID uuid.UUID, bytesUsed int64) error {
	query := `UPDATE user_quotas SET used_storage_bytes = used_storage_bytes + $1, updated_at = $2 WHERE user_id = $3`
	_, err := r.db.Exec(query, bytesUsed, time.Now(), userID)
	return err
}

// Update profile fields
func (r *UserRepository) UpdateProfile(userID uuid.UUID, fullName string) error {
	query := `UPDATE user_profiles SET full_name = $1, updated_at = $2 WHERE user_id = $3`
	_, err := r.db.Exec(query, fullName, time.Now(), userID)
	return err
}

// Update user settings
func (r *UserRepository) UpdateSettings(userID uuid.UUID, settings models.UserSettings) error {
	query := `UPDATE user_profiles SET settings = $1, updated_at = $2 WHERE user_id = $3`
	settingsJSON, _ := json.Marshal(settings)
	_, err := r.db.Exec(query, settingsJSON, time.Now(), userID)
	return err
}

// Get storage stats
func (r *UserRepository) GetStorageStats(userID uuid.UUID) (*models.StorageStats, error) {
	query := `SELECT storage_stats FROM user_profiles WHERE user_id = $1`
	var statsJSON []byte
	err := r.db.QueryRow(query, userID).Scan(&statsJSON)
	if err != nil {
		return nil, err
	}
	var stats models.StorageStats
	json.Unmarshal(statsJSON, &stats)
	return &stats, nil
}

// Update storage stats
func (r *UserRepository) UpdateStorageStats(userID uuid.UUID, stats models.StorageStats) error {
	query := `UPDATE user_profiles SET storage_stats = $1, updated_at = $2 WHERE user_id = $3`
	statsJSON, _ := json.Marshal(stats)
	_, err := r.db.Exec(query, statsJSON, time.Now(), userID)
	return err
}

// Fetch multiple users by IDs
func (r *UserRepository) GetUsersByIDs(userIDs []uuid.UUID) ([]models.UserProfile, error) {
	var profiles []models.UserProfile
	if len(userIDs) == 0 {
		return profiles, nil
	}

	placeholders := make([]string, len(userIDs))
	args := make([]interface{}, len(userIDs))
	for i, id := range userIDs {
		placeholders[i] = "$" + strconv.Itoa(i+1)
		args[i] = id
	}

	query := `
		SELECT up.user_id, u.email, COALESCE(NULLIF(up.full_name, ''), u.name) AS full_name,
		       up.storage_stats, up.settings, up.created_at, up.updated_at
		FROM user_profiles up
		JOIN users u ON up.user_id = u.id
		WHERE up.user_id IN (` + strings.Join(placeholders, ",") + `)`

	rows, err := r.db.Query(query, args...)
	if err != nil {
		log.Printf("Database query failed: %v", err)
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var profile models.UserProfile
		var statsJSON, settingsJSON []byte
		if err := rows.Scan(&profile.UserID, &profile.Email, &profile.FullName, &statsJSON, &settingsJSON, &profile.CreatedAt, &profile.UpdatedAt); err != nil {
			return nil, err
		}
		json.Unmarshal(statsJSON, &profile.StorageStats)
		json.Unmarshal(settingsJSON, &profile.Settings)
		profiles = append(profiles, profile)
	}
	return profiles, nil
}
