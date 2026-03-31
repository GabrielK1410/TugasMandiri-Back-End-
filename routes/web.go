package routes

import (
	"net/http"
	"tugasmandiri/handlers"
)

func RegisterRoutes() {
	http.HandleFunc("/upload", handlers.UploadFile)
}
