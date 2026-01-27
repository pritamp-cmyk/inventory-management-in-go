package router

import (
	"inventory-management-app/internal/api"

	"github.com/gorilla/mux"
)

func RegisterRoutes(r *mux.Router,
	UserHandler *api.UserHandler,
	ProductHandler *api.ProductHandler,
	InventoryHandler *api.InventoryHandler,
) {

	// User APIs
	r.HandleFunc("/users/signup", UserHandler.CreateUser).Methods("POST")
	r.HandleFunc("/users/login", UserHandler.Login).Methods("POST")
	r.HandleFunc("/users/{id}", UserHandler.FindByID).Methods("GET")

	// Auth APIs
	r.HandleFunc("/auth/signup", UserHandler.CreateUser).Methods("POST")
	r.HandleFunc("/auth/login", UserHandler.Login).Methods("POST")

	// Product routes
	r.HandleFunc("/products", ProductHandler.CreateProduct).Methods("POST")
	r.HandleFunc("/products", ProductHandler.ListProducts).Methods("GET")
	r.HandleFunc("/products/search", ProductHandler.SearchProducts).Methods("GET")
	r.HandleFunc("/products/{id}", ProductHandler.GetProduct).Methods("GET")
	r.HandleFunc("/products/{id}", ProductHandler.UpdateProduct).Methods("PUT")
	r.HandleFunc("/products/{id}", ProductHandler.DeleteProduct).Methods("DELETE")

	// Inventory routes
	r.HandleFunc("/inventory", InventoryHandler.ListInventory).Methods("GET")
	r.HandleFunc("/inventory/low-stock", InventoryHandler.ListLowStock).Methods("GET")
	r.HandleFunc("/inventory/{product_id}", InventoryHandler.GetStock).Methods("GET")
	r.HandleFunc("/inventory/{product_id}", InventoryHandler.UpdateStock).Methods("PUT")
	r.HandleFunc("/inventory/{product_id}/adjust", InventoryHandler.AdjustStock).Methods("POST")
}
