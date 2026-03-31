package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

type ResponseData struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Data    map[string]interface{} `json:"data,omitempty"`
}

func UploadFile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	if r.Method != "POST" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(ResponseData{
			Status:  false,
			Message: "Metode request harus POST",
		})
		return
	}

	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		fmt.Println("ERROR:", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ResponseData{
			Status:  false,
			Message: "Gagal parsing form data",
		})
		return
	}

	dokumen, infoFile, err := r.FormFile("dokumen")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ResponseData{
			Status:  false,
			Message: "Dokumen tidak ditemukan dalam request",
		})
		return
	}
	defer dokumen.Close()

	// Validasi ukuran file (maksimal 10MB)
	if infoFile.Size > 10<<20 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ResponseData{
			Status:  false,
			Message: "Ukuran file terlalu besar, maksimal 10MB",
		})
		return
	}

	// buat folder uploads jika belum ada
	os.MkdirAll("uploads", os.ModePerm)

	pathPenyimpanan := filepath.Join("uploads", infoFile.Filename)

	fileOutput, err := os.Create(pathPenyimpanan)
	if err != nil {
		fmt.Println("ERROR:", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ResponseData{
			Status:  false,
			Message: "Gagal menyimpan dokumen ke server",
		})
		return
	}
	defer fileOutput.Close()

	_, err = io.Copy(fileOutput, dokumen)
	if err != nil {
		fmt.Println("ERROR:", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ResponseData{
			Status:  false,
			Message: "Gagal menulis data dokumen",
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ResponseData{
		Status:  true,
		Message: "Dokumen berhasil diterima dan disimpan",
		Data: map[string]interface{}{
			"nama_file": infoFile.Filename,
			"ukuran":    infoFile.Size,
			"lokasi":    pathPenyimpanan,
		},
	})
}

func HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ResponseData{
		Status:  true,
		Message: "Server aktif dan siap menerima dokumen",
	})
}
