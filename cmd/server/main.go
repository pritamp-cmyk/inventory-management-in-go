package main

import (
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
	// Load .env ONLY for local development
	_ = godotenv.Load()

	// Initialize database
	if err := db.InitDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.CloseDB()

	r := mux.NewRouter()

	// Repositories
	userRepo := repository.NewUserRepo(db.GetDB())
	productRepo := repository.NewProductRepo(db.GetDB())
	inventoryRepo := repository.NewInventoryRepo(db.GetDB())

	// Services
	userService := service.NewUserService(userRepo)
	inventoryService := service.NewInventoryService(inventoryRepo)
	productService := service.NewProductService(productRepo, inventoryRepo)

	// Handlers
	userHandler := api.NewUserHandler(userService)
	productHandler := api.NewProductHandler(productService)
	inventoryHandler := api.NewInventoryHandler(inventoryService)

	// Routes
	router.RegisterRoutes(r, userHandler, productHandler, inventoryHandler)

	// Render provides PORT
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // local fallback
	}

	log.Println("Server running on port", port)
	log.Println("Database connected")

	// IMPORTANT: No host binding
	log.Fatal(http.ListenAndServe(":"+port, r))
}
