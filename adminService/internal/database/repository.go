package database

import (
	"adminService/internal/models"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// AdminRepository provides methods to interact with the database
// for administrative operations such as managing users, files,
// quotas, and system statistics.
type AdminRepository struct {
	db *sql.DB
}

// NewAdminRepository creates a new instance of AdminRepository
// with the provided database connection.
//
// Parameters:
//   - db: the sql.DB connection pool
//
// Returns:
//   - pointer to AdminRepository
func NewAdminRepository(db *sql.DB) *AdminRepository {
	return &AdminRepository{db: db}
}

// ========================
// User Management
// ========================

// GetAllUsers retrieves a paginated list of users from the database.
//
// Parameters:
//   - page: the current page number
//   - pageSize: number of users per page
//
// Returns:
//   - slice of models.User
//   - total user count
//   - error if query fails
func (r *AdminRepository) GetAllUsers(page, pageSize int) ([]models.User, int64, error) {
	offset := (page - 1) * pageSize

	var total int64
	countQuery := `SELECT COUNT(*) FROM users`
	err := r.db.QueryRow(countQuery).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `SELECT id, email, name, role, created_at, updated_at, is_active 
			  FROM users 
			  ORDER BY created_at DESC 
			  LIMIT $1 OFFSET $2`

	rows, err := r.db.Query(query, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		err := rows.Scan(&user.ID, &user.Email, &user.Name, &user.Role,
			&user.CreatedAt, &user.UpdatedAt, &user.IsActive)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, user)
	}

	return users, total, nil
}

// GetUserByID retrieves a single user by their UUID.
//
// Parameters:
//   - userID: the UUID of the user
//
// Returns:
//   - pointer to models.User
//   - error if not found or query fails
func (r *AdminRepository) GetUserByID(userID uuid.UUID) (*models.User, error) {
	query := `SELECT id, email, name, role, created_at, updated_at, is_active 
			  FROM users WHERE id = $1`

	var user models.User
	err := r.db.QueryRow(query, userID).Scan(&user.ID, &user.Email, &user.Name,
		&user.Role, &user.CreatedAt, &user.UpdatedAt, &user.IsActive)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// CreateUser inserts a new user into the database with a hashed password.
// It also initializes the user's profile and quota.
//
// Parameters:
//   - req: models.CreateUserRequest containing user details
//
// Returns:
//   - pointer to created models.User
//   - error if insertion fails
func (r *AdminRepository) CreateUser(req models.CreateUserRequest) (*models.User, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	userID := uuid.New()
	now := time.Now()

	query := `INSERT INTO users (id, email, name, password_hash, role, created_at, updated_at, is_active) 
			  VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	_, err = r.db.Exec(query, userID, req.Email, req.Name, string(hashedPassword),
		req.Role, now, now, true)
	if err != nil {
		return nil, err
	}

	// Initialize user profile and quota records
	r.createUserProfile(userID)
	r.createUserQuota(userID)

	return &models.User{
		ID:        userID,
		Email:     req.Email,
		Name:      req.Name,
		Role:      req.Role,
		CreatedAt: now,
		UpdatedAt: now,
		IsActive:  true,
	}, nil
}

// UpdateUser modifies the specified fields of a user by ID.
//
// Parameters:
//   - userID: UUID of the user
//   - req: models.UpdateUserRequest with optional fields to update
//
// Returns:
//   - error if update fails
func (r *AdminRepository) UpdateUser(userID uuid.UUID, req models.UpdateUserRequest) error {
	query := `UPDATE users SET updated_at = $1`
	args := []interface{}{time.Now()}
	argIndex := 2

	if req.Name != nil {
		query += fmt.Sprintf(", name = $%d", argIndex)
		args = append(args, *req.Name)
		argIndex++
	}
	if req.Role != nil {
		query += fmt.Sprintf(", role = $%d", argIndex)
		args = append(args, *req.Role)
		argIndex++
	}
	if req.IsActive != nil {
		query += fmt.Sprintf(", is_active = $%d", argIndex)
		args = append(args, *req.IsActive)
		argIndex++
	}

	query += fmt.Sprintf(" WHERE id = $%d", argIndex)
	args = append(args, userID)

	_, err := r.db.Exec(query, args...)
	return err
}

// DeleteUser removes a user by ID.
//
// Parameters:
//   - userID: UUID of the user
//
// Returns:
//   - error if deletion fails
func (r *AdminRepository) DeleteUser(userID uuid.UUID) error {
	query := `DELETE FROM users WHERE id = $1`
	_, err := r.db.Exec(query, userID)
	return err
}

// ========================
// File Management
// ========================

// GetAllFiles retrieves a paginated list of uploaded files with user info.
//
// Parameters:
//   - page: current page number
//   - pageSize: number of files per page
//
// Returns:
//   - slice of models.FileInfo
//   - total file count
//   - error if query fails
func (r *AdminRepository) GetAllFiles(page, pageSize int) ([]models.FileInfo, int64, error) {
	offset := (page - 1) * pageSize

	var total int64
	countQuery := `SELECT COUNT(*) FROM user_files`
	err := r.db.QueryRow(countQuery).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `SELECT uf.id, uf.user_id, u.email, uf.original_name, uf.mime_type, 
			  fc.size, uf.uploaded_at, uf.is_public, fc.reference_count
			  FROM user_files uf
			  JOIN users u ON uf.user_id = u.id
			  JOIN file_contents fc ON uf.file_content_id = fc.id
			  ORDER BY uf.uploaded_at DESC
			  LIMIT $1 OFFSET $2`

	rows, err := r.db.Query(query, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var files []models.FileInfo
	for rows.Next() {
		var file models.FileInfo
		err := rows.Scan(&file.ID, &file.UserID, &file.UserEmail, &file.OriginalName,
			&file.MimeType, &file.Size, &file.UploadedAt, &file.IsPublic, &file.ReferenceCount)
		if err != nil {
			return nil, 0, err
		}
		file.Filename = file.OriginalName
		files = append(files, file)
	}

	return files, total, nil
}

// DeleteFile removes a file record by ID.
//
// Parameters:
//   - fileID: UUID of the file
//
// Returns:
//   - error if deletion fails
func (r *AdminRepository) DeleteFile(fileID uuid.UUID) error {
	query := `DELETE FROM user_files WHERE id = $1`
	_, err := r.db.Exec(query, fileID)
	return err
}

// ========================
// Statistics
// ========================

// GetUserStats returns aggregated statistics about users.
//
// Returns:
//   - pointer to models.UserStats
//   - error if query fails
func (r *AdminRepository) GetUserStats() (*models.UserStats, error) {
	query := `SELECT 
		COUNT(*) as total_users,
		COUNT(CASE WHEN is_active = true THEN 1 END) as active_users,
		COUNT(CASE WHEN is_active = false THEN 1 END) as inactive_users,
		COUNT(CASE WHEN role = 'admin' THEN 1 END) as admin_users,
		COUNT(CASE WHEN role = 'user' THEN 1 END) as regular_users
		FROM users`

	var stats models.UserStats
	err := r.db.QueryRow(query).Scan(&stats.TotalUsers, &stats.ActiveUsers,
		&stats.InactiveUsers, &stats.AdminUsers, &stats.RegularUsers)
	if err != nil {
		return nil, err
	}

	return &stats, nil
}

// GetFileStats returns aggregated statistics about files and storage savings.
//
// Returns:
//   - pointer to models.FileStats
//   - error if query fails
func (r *AdminRepository) GetFileStats() (*models.FileStats, error) {
	query := `SELECT 
        COUNT(DISTINCT uf.id) as total_files,
        COALESCE(SUM(fc.size), 0) as total_actual_storage,
        COUNT(DISTINCT fc.id) as unique_files,
        COALESCE(SUM(fc.size * (fc.reference_count - 1)), 0) as storage_saved
        FROM user_files uf
        JOIN file_contents fc ON uf.file_content_id = fc.id`

	var stats models.FileStats
	var totalActualStorage, storageSaved int64

	err := r.db.QueryRow(query).Scan(&stats.TotalFiles, &totalActualStorage,
		&stats.UniqueFiles, &storageSaved)
	if err != nil {
		return nil, err
	}

	stats.TotalSize = totalActualStorage + storageSaved
	stats.StorageSaved = storageSaved

	if stats.TotalSize > 0 {
		stats.DeduplicationRate = float64(storageSaved) / float64(stats.TotalSize) * 100
		stats.StorageSavedPercent = stats.DeduplicationRate
	}

	return &stats, nil
}

// GetSystemStats returns combined statistics about users, files, and storage.
//
// Returns:
//   - pointer to models.SystemStats
//   - error if query fails
func (r *AdminRepository) GetSystemStats() (*models.SystemStats, error) {
	var stats models.SystemStats
	stats.LastUpdated = time.Now()

	// User statistics
	userQuery := `
        SELECT 
            COUNT(*) AS total_users,
            COUNT(*) FILTER (WHERE is_active = true) AS active_users,
            COUNT(*) FILTER (WHERE role = 'admin') AS admin_users
        FROM users`
	err := r.db.QueryRow(userQuery).Scan(&stats.Users.TotalUsers, &stats.Users.ActiveUsers, &stats.Users.AdminUsers)
	if err != nil {
		return nil, err
	}
	stats.Users.InactiveUsers = stats.Users.TotalUsers - stats.Users.ActiveUsers
	stats.Users.RegularUsers = stats.Users.TotalUsers - stats.Users.AdminUsers

	// File statistics
	fileQuery := `
        SELECT 
            COUNT(uf.id) as total_files, 
            COUNT(DISTINCT uf.file_content_id) as unique_files,
            COALESCE(SUM(fc.size), 0) as total_actual_storage,
            COALESCE(SUM(fc.size * (fc.reference_count - 1)), 0) as storage_saved,
            COALESCE(AVG(fc.size), 0) as average_file_size
        FROM user_files uf
        JOIN file_contents fc ON uf.file_content_id = fc.id`

	var totalActualStorage, storageSaved sql.NullInt64
	var averageFileSize sql.NullFloat64

	err = r.db.QueryRow(fileQuery).Scan(
		&stats.Files.TotalFiles,
		&stats.Files.UniqueFiles,
		&totalActualStorage,
		&storageSaved,
		&averageFileSize,
	)
	if err != nil {
		return nil, err
	}

	if totalActualStorage.Valid {
		stats.Storage.TotalStorageUsed = totalActualStorage.Int64
	}
	if storageSaved.Valid {
		stats.Storage.TotalStorageSaved = storageSaved.Int64
	}
	if averageFileSize.Valid {
		stats.Storage.AverageFileSize = averageFileSize.Float64
	}

	totalHypotheticalSize := stats.Storage.TotalStorageUsed + stats.Storage.TotalStorageSaved
	stats.Files.TotalSize = totalHypotheticalSize

	if totalHypotheticalSize > 0 {
		deduplicationRate := (float64(stats.Storage.TotalStorageSaved) / float64(totalHypotheticalSize)) * 100
		stats.Files.StorageSavedPercent = deduplicationRate
		stats.Storage.DeduplicationRate = deduplicationRate
	}

	return &stats, nil
}

// ========================
// Quota Management
// ========================

// UpdateUserQuota updates the maximum storage quota for a user.
//
// Parameters:
//   - userID: UUID of the user
//   - maxBytes: new maximum storage in bytes
//
// Returns:
//   - error if update fails
func (r *AdminRepository) UpdateUserQuota(userID uuid.UUID, maxBytes int64) error {
	query := `UPDATE user_quotas SET max_storage_bytes = $1, updated_at = $2 WHERE user_id = $3`
	_, err := r.db.Exec(query, maxBytes, time.Now(), userID)
	return err
}

// GetUserQuota retrieves the quota limits for a user.
//
// Parameters:
//   - userID: UUID of the user
//
// Returns:
//   - max storage bytes
//   - used storage bytes
//   - error if query fails
func (r *AdminRepository) GetUserQuota(userID uuid.UUID) (int64, int64, error) {
	query := `SELECT max_storage_bytes, used_storage_bytes FROM user_quotas WHERE user_id = $1`
	var maxBytes, usedBytes int64
	err := r.db.QueryRow(query, userID).Scan(&maxBytes, &usedBytes)
	return maxBytes, usedBytes, err
}

// ========================
// Helpers
// ========================

// createUserProfile initializes a profile record for the new user.
func (r *AdminRepository) createUserProfile(userID uuid.UUID) error {
	query := `INSERT INTO user_profiles (user_id, full_name, storage_stats, settings) 
			  VALUES ($1, $2, $3, $4)`
	_, err := r.db.Exec(query, userID, "",
		`{"total_used": 0, "original_size": 0, "savings": 0, "savings_percentage": 0}`,
		`{"notifications": true, "theme": "light"}`)
	return err
}

// createUserQuota initializes a default quota record for the new user
// with 100 MB of storage.
//
// Parameters:
//   - userID: UUID of the new user
//
// Returns:
//   - error if insertion fails
func (r *AdminRepository) createUserQuota(userID uuid.UUID) error {
	query := `INSERT INTO user_quotas (user_id, max_storage_bytes, used_storage_bytes) 
			  VALUES ($1, $2, $3)`
	_, err := r.db.Exec(query, userID, 100*1024*1024, 0)
	return err
}
