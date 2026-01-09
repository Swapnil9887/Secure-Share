// userService/internal/utils/quota.go
package utils

import (
	"fmt"
	"errors"
	"userService/internal/models"
)

var (
	ErrQuotaExceeded = errors.New("storage quota exceeded")
	ErrInvalidQuota  = errors.New("invalid quota configuration")
)

// QuotaManager handles quota validation and calculations
type QuotaManager struct{}

// NewQuotaManager creates a new quota manager instance
func NewQuotaManager() *QuotaManager {
	return &QuotaManager{}
}

// CheckQuota validates if a user can upload a file of given size
func (qm *QuotaManager) CheckQuota(usedBytes, maxBytes, fileSize int64) error {
	if maxBytes <= 0 {
		return ErrInvalidQuota
	}

	if usedBytes+fileSize > maxBytes {
		return ErrQuotaExceeded
	}

	return nil
}

// CalculateUsagePercentage calculates the storage usage percentage
func (qm *QuotaManager) CalculateUsagePercentage(usedBytes, maxBytes int64) float64 {
	if maxBytes <= 0 {
		return 0
	}
	return float64(usedBytes) / float64(maxBytes) * 100
}

// CalculateAvailableBytes calculates available storage space
func (qm *QuotaManager) CalculateAvailableBytes(usedBytes, maxBytes int64) int64 {
	available := maxBytes - usedBytes
	if available < 0 {
		return 0
	}
	return available
}

// CalculateStorageSavings calculates deduplication savings
func (qm *QuotaManager) CalculateStorageSavings(originalSize, actualSize int64) (int64, float64) {
	if originalSize <= 0 {
		return 0, 0
	}
	
	savings := originalSize - actualSize
	savingsPercentage := float64(savings) / float64(originalSize) * 100
	
	return savings, savingsPercentage
}

// FormatBytes converts bytes to human-readable format
func (qm *QuotaManager) FormatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return formatBytes(float64(bytes), "B")
	}
	
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	
	units := []string{"KB", "MB", "GB", "TB"}
	if exp < len(units) {
		return formatBytes(float64(bytes)/float64(div), units[exp])
	}
	
	return formatBytes(float64(bytes)/float64(div), "PB")
}

func formatBytes(value float64, unit string) string {
	return formatFloat(value) + " " + unit
}

func formatFloat(value float64) string {
	if value < 10 {
		return formatPrecision(value, 2)
	} else if value < 100 {
		return formatPrecision(value, 1)
	}
	return formatPrecision(value, 0)
}

func formatPrecision(value float64, precision int) string {
	format := "%." + string(rune('0'+precision)) + "f"
	return fmt.Sprintf(format, value)
}

// ValidateQuotaUpdate validates quota modification requests
func (qm *QuotaManager) ValidateQuotaUpdate(currentQuota *models.UserQuota, newMaxBytes int64) error {
	if newMaxBytes <= 0 {
		return ErrInvalidQuota
	}

	// Ensure new quota is not less than currently used space
	if newMaxBytes < currentQuota.UsedStorageBytes {
		return errors.New("new quota cannot be less than currently used storage")
	}

	return nil
}

// GetQuotaResponse creates a quota response object
func (qm *QuotaManager) GetQuotaResponse(quota *models.UserQuota) models.QuotaResponse {
	return models.QuotaResponse{
		UsedStorageBytes: quota.UsedStorageBytes,
		MaxStorageBytes:  quota.MaxStorageBytes,
		AvailableBytes:   qm.CalculateAvailableBytes(quota.UsedStorageBytes, quota.MaxStorageBytes),
		UsagePercentage:  qm.CalculateUsagePercentage(quota.UsedStorageBytes, quota.MaxStorageBytes),
	}
}