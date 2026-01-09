package utils

import (
	"net/http"
	"os"
	"path/filepath"
)

// GetFilePath returns the full path to a stored file given its SHA256 hash
func GetFilePath(hash string) string {
	storagePath := os.Getenv("STORAGE_PATH")
	if storagePath == "" {
		storagePath = "./storage" // fallback default
	}
	// Assuming files are stored as: <STORAGE_PATH>/<hash>
	return filepath.Join(storagePath, hash)
}
func ServeFile(w http.ResponseWriter, r *http.Request, filePath, originalName, mimeType string) {
	file, err := os.Open(filePath)
	if err != nil {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}
	defer file.Close()

	w.Header().Set("Content-Disposition", "attachment; filename=\""+originalName+"\"")
	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("Content-Length", string(fileStat(file).Size()))
	http.ServeFile(w, r, filePath)
}

// Helper to safely get file size
func fileStat(f *os.File) os.FileInfo {
	info, err := f.Stat()
	if err != nil {
		return nil
	}
	return info
}
