package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"inventory-management-app/internal/db"

	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	_ = godotenv.Load()

	// Initialize database connection
	if err := db.InitDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.CloseDB()

	// Create router
	r := router.NewRouter()

	// Get server configuration
	host := os.Getenv("SERVER_HOST")
	if host == "" {
		host = "127.0.0.1"
	}

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	// Start the server
	addr := fmt.Sprintf("%s:%s", host, port)
	fmt.Printf("Server running on http://%s\n", addr)
	fmt.Println("CORS enabled for all origins")
	fmt.Println("Database connected")

	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
