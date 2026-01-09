// Package database provides a PostgreSQL repository for managing files and storage.
package database

import (
	"context"
	"fmt"
	"uploadService/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// FileRepository defines all methods for interacting with file storage.
type FileRepository interface {
	GetFileContentByHash(ctx context.Context, hash string) (*models.FileContent, error)
	IncrementFileContentReferenceCount(ctx context.Context, id uuid.UUID) error
	CreateFileContent(ctx context.Context, content *models.FileContent) error
	CreateUserFile(ctx context.Context, userFile *models.UserFile) error
	GetUserFileByID(ctx context.Context, id uuid.UUID) (*models.UserFile, error)
	GetUserFiles(ctx context.Context, userID uuid.UUID) ([]*models.UserFile, error)
	DeleteUserFile(ctx context.Context, id uuid.UUID, userID uuid.UUID) (contentHash string, removedContent bool, err error)
	IncrementDownloadCount(ctx context.Context, id uuid.UUID) error
	UpdateSharing(ctx context.Context, id uuid.UUID, userID uuid.UUID, isPublic bool) error
	GetPublicFiles(ctx context.Context) ([]*models.UserFile, error)
	GetPublicFile(ctx context.Context, fileID uuid.UUID) (*models.UserFile, error)
	GetUserStorageUsage(ctx context.Context, userID uuid.UUID) (int64, error)
	GetStorageStats(ctx context.Context, userID uuid.UUID) (*models.StatsResponse, error)
	GetUserQuotaLimit(ctx context.Context, userID uuid.UUID) (int64, error)
}

// PGFileRepository implements FileRepository using PostgreSQL and pgxpool.
type PGFileRepository struct {
	db *pgxpool.Pool
}

// NewPGFileRepository creates a new PostgreSQL-backed file repository.
func NewPGFileRepository(db *pgxpool.Pool) *PGFileRepository {
	return &PGFileRepository{db: db}
}

// GetFileContentByHash fetches a file content record by its SHA256 hash.
func (r *PGFileRepository) GetFileContentByHash(ctx context.Context, hash string) (*models.FileContent, error) {
	query := `SELECT id, sha256_hash, size, created_at, reference_count 
	          FROM file_contents WHERE sha256_hash = $1`

	var content models.FileContent
	err := r.db.QueryRow(ctx, query, hash).Scan(
		&content.ID, &content.SHA256Hash, &content.Size,
		&content.CreatedAt, &content.ReferenceCount,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &content, nil
}

// IncrementFileContentReferenceCount increases the reference count of a file content.
func (r *PGFileRepository) IncrementFileContentReferenceCount(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE file_contents SET reference_count = reference_count + 1 WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

// CreateFileContent inserts a new file content record.
func (r *PGFileRepository) CreateFileContent(ctx context.Context, content *models.FileContent) error {
	query := `INSERT INTO file_contents (sha256_hash, size) 
	          VALUES ($1, $2) 
	          RETURNING id, created_at, reference_count`

	return r.db.QueryRow(ctx, query, content.SHA256Hash, content.Size).Scan(
		&content.ID, &content.CreatedAt, &content.ReferenceCount,
	)
}

// CreateUserFile links a user to a file content and stores metadata.
func (r *PGFileRepository) CreateUserFile(ctx context.Context, userFile *models.UserFile) error {
	query := `INSERT INTO user_files (user_id, file_content_id, original_name, mime_type) 
	          VALUES ($1, $2, $3, $4) 
	          RETURNING id, uploaded_at`

	return r.db.QueryRow(ctx, query,
		userFile.UserID, userFile.FileContentID,
		userFile.OriginalName, userFile.MimeType,
	).Scan(&userFile.ID, &userFile.UploadedAt)
}

// GetUserStorageUsage calculates total storage used by a user.
func (r *PGFileRepository) GetUserStorageUsage(ctx context.Context, userID uuid.UUID) (int64, error) {
	query := `
		SELECT COALESCE(SUM(fc.size), 0)
		FROM user_files uf
		JOIN file_contents fc ON uf.file_content_id = fc.id
		WHERE uf.user_id = $1`

	var totalSize int64
	if err := r.db.QueryRow(ctx, query, userID).Scan(&totalSize); err != nil {
		return 0, fmt.Errorf("failed to get user storage usage: %w", err)
	}
	return totalSize, nil
}

// GetStorageStats returns detailed storage stats for a user including deduplication.
func (r *PGFileRepository) GetStorageStats(ctx context.Context, userID uuid.UUID) (*models.StatsResponse, error) {
	var originalStorage int64
	var actualUsed float64

	// Original storage: sum of all file sizes
	origQuery := `
		SELECT COALESCE(SUM(fc.size), 0)
		FROM user_files uf
		JOIN file_contents fc ON uf.file_content_id = fc.id
		WHERE uf.user_id = $1`
	if err := r.db.QueryRow(ctx, origQuery, userID).Scan(&originalStorage); err != nil {
		return nil, fmt.Errorf("failed to calculate original storage: %w", err)
	}

	// Actual used storage: deduplicated
	actualQuery := `
		SELECT COALESCE(SUM(fc.size::decimal / fc.reference_count), 0)
		FROM user_files uf
		JOIN file_contents fc ON uf.file_content_id = fc.id
		WHERE uf.user_id = $1`
	if err := r.db.QueryRow(ctx, actualQuery, userID).Scan(&actualUsed); err != nil {
		return nil, fmt.Errorf("failed to calculate actual storage: %w", err)
	}

	actualUsedInt := int64(actualUsed)
	storageSaved := originalStorage - actualUsedInt
	var storageSavedPercent float64
	if originalStorage > 0 {
		storageSavedPercent = (float64(storageSaved) / float64(originalStorage)) * 100
	}

	return &models.StatsResponse{
		TotalStorageUsed:    actualUsedInt,
		OriginalStorage:     originalStorage,
		StorageSaved:        storageSaved,
		StorageSavedPercent: storageSavedPercent,
	}, nil
}

// GetUserFileByID retrieves a single user file including its content info.
func (r *PGFileRepository) GetUserFileByID(ctx context.Context, id uuid.UUID) (*models.UserFile, error) {
	query := `SELECT uf.id, uf.user_id, uf.file_content_id, uf.original_name, 
					 uf.mime_type, uf.uploaded_at, uf.is_public, uf.download_count,
					 fc.sha256_hash, fc.size
			  FROM user_files uf
			  JOIN file_contents fc ON uf.file_content_id = fc.id
			  WHERE uf.id = $1`

	var userFile models.UserFile
	var content models.FileContent

	err := r.db.QueryRow(ctx, query, id).Scan(
		&userFile.ID, &userFile.UserID, &userFile.FileContentID,
		&userFile.OriginalName, &userFile.MimeType, &userFile.UploadedAt,
		&userFile.IsPublic, &userFile.DownloadCount,
		&content.SHA256Hash, &content.Size,
	)
	if err != nil {
		return nil, err
	}

	userFile.Content = &content
	return &userFile, nil
}

// GetUserFiles fetches all files for a user ordered by upload date descending.
func (r *PGFileRepository) GetUserFiles(ctx context.Context, userID uuid.UUID) ([]*models.UserFile, error) {
	query := `SELECT uf.id, uf.user_id, uf.file_content_id, uf.original_name, 
					 uf.mime_type, uf.uploaded_at, uf.is_public, uf.download_count,
					 fc.id as content_id, fc.sha256_hash, fc.size, fc.created_at as content_created_at, fc.reference_count
			  FROM user_files uf
			  JOIN file_contents fc ON uf.file_content_id = fc.id
			  WHERE uf.user_id = $1
			  ORDER BY uf.uploaded_at DESC`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []*models.UserFile
	for rows.Next() {
		var uf models.UserFile
		var fc models.FileContent
		if err := rows.Scan(&uf.ID, &uf.UserID, &uf.FileContentID,
			&uf.OriginalName, &uf.MimeType, &uf.UploadedAt,
			&uf.IsPublic, &uf.DownloadCount,
			&fc.ID, &fc.SHA256Hash, &fc.Size, &fc.CreatedAt, &fc.ReferenceCount); err != nil {
			return nil, err
		}
		uf.Content = &fc
		files = append(files, &uf)
	}

	return files, nil
}

// DeleteUserFile deletes a user file and decrements reference count.
// If reference count reaches zero, the file content is removed as well.
func (r *PGFileRepository) DeleteUserFile(ctx context.Context, fileID, userID uuid.UUID) (string, bool, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", false, fmt.Errorf("could not begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var fileContentID, ownerID uuid.UUID
	err = tx.QueryRow(ctx, "SELECT user_id, file_content_id FROM user_files WHERE id = $1", fileID).Scan(&ownerID, &fileContentID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return "", false, fmt.Errorf("file not found")
		}
		return "", false, err
	}

	if ownerID != userID {
		return "", false, fmt.Errorf("access denied")
	}

	_, err = tx.Exec(ctx, "DELETE FROM user_files WHERE id = $1", fileID)
	if err != nil {
		return "", false, err
	}

	var newRefCount int
	var contentHash string
	updateQuery := `UPDATE file_contents SET reference_count = reference_count - 1 WHERE id = $1 RETURNING reference_count, sha256_hash`
	if err := tx.QueryRow(ctx, updateQuery, fileContentID).Scan(&newRefCount, &contentHash); err != nil {
		return "", false, err
	}

	contentRemoved := false
	if newRefCount <= 0 {
		_, err = tx.Exec(ctx, "DELETE FROM file_contents WHERE id = $1", fileContentID)
		if err != nil {
			return "", false, err
		}
		contentRemoved = true
	}

	if err := tx.Commit(ctx); err != nil {
		return "", false, err
	}

	return contentHash, contentRemoved, nil
}

// IncrementDownloadCount increments the download count of a file.
func (r *PGFileRepository) IncrementDownloadCount(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx, `UPDATE user_files SET download_count = download_count + 1 WHERE id = $1`, id)
	return err
}

// UpdateSharing sets the visibility (public/private) of a user file.
func (r *PGFileRepository) UpdateSharing(ctx context.Context, fileID, userID uuid.UUID, isPublic bool) error {
	result, err := r.db.Exec(ctx, `UPDATE user_files SET is_public = $1 WHERE id = $2 AND user_id = $3`, isPublic, fileID, userID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("file not found or user not authorized")
	}
	return nil
}

// GetPublicFiles fetches all publicly shared files ordered by upload date.
func (r *PGFileRepository) GetPublicFiles(ctx context.Context) ([]*models.UserFile, error) {
	query := `SELECT uf.id, uf.user_id, uf.file_content_id, uf.original_name,
	                 uf.mime_type, uf.uploaded_at, uf.is_public, uf.download_count,
	                 fc.sha256_hash, fc.size
			  FROM user_files uf
			  JOIN file_contents fc ON uf.file_content_id = fc.id
			  WHERE uf.is_public = true
			  ORDER BY uf.uploaded_at DESC`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []*models.UserFile
	for rows.Next() {
		var uf models.UserFile
		var fc models.FileContent
		if err := rows.Scan(&uf.ID, &uf.UserID, &uf.FileContentID, &uf.OriginalName, &uf.MimeType, &uf.UploadedAt, &uf.IsPublic, &uf.DownloadCount, &fc.SHA256Hash, &fc.Size); err != nil {
			return nil, err
		}
		uf.Content = &fc
		files = append(files, &uf)
	}

	return files, nil
}

// GetPublicFile fetches a single public file by ID.
func (r *PGFileRepository) GetPublicFile(ctx context.Context, fileID uuid.UUID) (*models.UserFile, error) {
	query := `SELECT uf.id, uf.user_id, uf.file_content_id, uf.original_name,
	                 uf.mime_type, uf.uploaded_at, uf.is_public, uf.download_count,
	                 fc.sha256_hash, fc.size
			  FROM user_files uf
			  JOIN file_contents fc ON uf.file_content_id = fc.id
			  WHERE uf.id = $1 AND uf.is_public = true`

	var uf models.UserFile
	var fc models.FileContent
	if err := r.db.QueryRow(ctx, query, fileID).Scan(&uf.ID, &uf.UserID, &uf.FileContentID, &uf.OriginalName, &uf.MimeType, &uf.UploadedAt, &uf.IsPublic, &uf.DownloadCount, &fc.SHA256Hash, &fc.Size); err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("public file not found")
		}
		return nil, err
	}

	uf.Content = &fc
	return &uf, nil
}

// GetUserQuotaLimit fetches the maximum storage quota for a user.
func (r *PGFileRepository) GetUserQuotaLimit(ctx context.Context, userID uuid.UUID) (int64, error) {
	query := `SELECT max_storage_bytes FROM user_quotas WHERE user_id = $1`
	var maxStorage int64
	err := r.db.QueryRow(ctx, query, userID).Scan(&maxStorage)
	if err != nil {
		if err == pgx.ErrNoRows {
			return 0, fmt.Errorf("quota not found for user %s", userID)
		}
		return 0, err
	}
	return maxStorage, nil
}
