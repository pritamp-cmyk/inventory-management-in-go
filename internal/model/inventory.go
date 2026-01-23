package model

import "time"

type Inventory struct {
	ProductID       int       `json:"product_id"`
	ProductName     string    `json:"product_name,omitempty"`
	ProductCategory string    `json:"product_category,omitempty"`
	ProductPrice    float64   `json:"product_price,omitempty"`
	Stock           int       `json:"stock"`
	MinStockLevel   int       `json:"min_stock_level"`
	UpdatedAt       time.Time `json:"updated_at"`
}
