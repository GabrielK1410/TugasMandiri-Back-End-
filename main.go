package main

import (
	"fmt"
	"log"
	"tugasmandiri/routes"

	"github.com/joho/godotenv"
)

// @title File Upload API
// @version 1.0
// @description Go REST API untuk upload file dengan multipart form
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using default configuration")
	}

	fmt.Println("=== File Upload API ===")
	fmt.Println("Starting server...")

	// Register routes dan start server
	routes.RegisterRoutes()
}
