package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const (
	MaxUploadSize = 10 << 20 // 10 MB
)

// Response struct untuk JSON response
type UploadResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Filename string `json:"filename,omitempty"`
	Error   string `json:"error,omitempty"`
}

func UploadFile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Hanya accept POST request
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(UploadResponse{
			Success: false,
			Error:   "Method not allowed",
		})
		return
	}

	// Set max file size
	r.Body = http.MaxBytesReader(w, r.Body, MaxUploadSize)

	// Parse multipart form
	if err := r.ParseMultipartForm(MaxUploadSize); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(UploadResponse{
			Success: false,
			Error:   "File terlalu besar atau format invalid",
		})
		return
	}
	defer r.MultipartForm.RemoveAll()

	// Get file dari form
	file, fileHeader, err := r.FormFile("media")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(UploadResponse{
			Success: false,
			Error:   "File tidak ditemukan dalam request",
		})
		return
	}
	defer file.Close()

	// Validate filename
	filename := strings.TrimSpace(fileHeader.Filename)
	if filename == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(UploadResponse{
			Success: false,
			Error:   "Nama file tidak valid",
		})
		return
	}

	// Get storage path dari environment atau default
	storagePath := os.Getenv("UPLOAD_PATH")
	if storagePath == "" {
		storagePath = "./uploads" // Default path
	}

	// Create directory jika belum ada
	if err := os.MkdirAll(storagePath, os.ModePerm); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(UploadResponse{
			Success: false,
			Error:   "Gagal membuat direktori upload",
		})
		return
	}

	// Full path ke file
	fullPath := filepath.Join(storagePath, filename)

	// Create file
	destFile, err := os.Create(fullPath)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(UploadResponse{
			Success: false,
			Error:   "Gagal membuat file",
		})
		return
	}
	defer destFile.Close()

	// Copy file contents
	if _, err := io.Copy(destFile, file); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(UploadResponse{
			Success: false,
			Error:   "Gagal menyimpan file",
		})
		return
	}

	// Success response
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(UploadResponse{
		Success:  true,
		Message:  "File berhasil diupload",
		Filename: filename,
	})
}
