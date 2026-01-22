package model

import "time"

type Inventory struct {
	ProductID int       `json:"product_id"`
	Stock     int       `json:"stock"`
	UpdatedAt time.Time `json:"updated_at"`
}
