package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"inventory-management-app/internal/api"
	"inventory-management-app/internal/db"
	"inventory-management-app/internal/repository"
	"inventory-management-app/internal/router"
	"inventory-management-app/internal/service"

	"github.com/gorilla/mux"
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
	r := mux.NewRouter()

	// Initialize repositories
	userRepo := repository.NewUserRepo(db.GetDB())
	productRepo := repository.NewProductRepo(db.GetDB())
	inventoryRepo := repository.NewInventoryRepo(db.GetDB())

	// Initialize services
	userService := service.NewUserService(userRepo)
	inventoryService := service.NewInventoryService(inventoryRepo)
	productService := service.NewProductService(productRepo, inventoryRepo)

	// Initialize handlers
	userHandler := api.NewUserHandler(userService)
	productHandler := api.NewProductHandler(productService)
	inventoryHandler := api.NewInventoryHandler(inventoryService)

	// Register routes
	router.RegisterRoutes(r, userHandler, productHandler, inventoryHandler)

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
