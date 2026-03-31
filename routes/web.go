package routes

import (
	"fmt"
	"net/http"
	"os"
	"tugasmandiri/handlers"
)

func RegisterRoutes() {
	// Register upload file endpoint
	http.HandleFunc("/uploadfile", handlers.UploadFile)

	// Health check endpoint
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok","message":"File Upload API is running"}`))
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	server := ":" + port
	fmt.Printf("Server running on http://localhost%s\n", server)
	fmt.Println("Upload endpoint: POST /uploadfile")

	if err := http.ListenAndServe(server, nil); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}
