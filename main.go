package main

import (
	"net/http"
	"tugasmandiri/routes"
)

func main() {
	routes.RegisterRoutes()

	println("Server jalan di http://localhost:8081")
	http.ListenAndServe(":8081", nil)
}
