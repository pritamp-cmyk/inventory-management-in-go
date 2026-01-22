package repository

import (
	"database/sql"
	"inventory-management-app/internal/model"
)

type InventoryRepo struct {
	DB *sql.DB
}

func NewInventoryRepo(db *sql.DB) *InventoryRepo {
	return &InventoryRepo{DB: db}
}

func (r *InventoryRepo) UpdateStock(productID int, stock int) error {
	query := `
	INSERT INTO inventory (product_id, stock, updated_at)
	VALUES ($1, $2, CURRENT_TIMESTAMP)
	ON CONFLICT (product_id)
	DO UPDATE SET stock = EXCLUDED.stock, updated_at = CURRENT_TIMESTAMP
	`
	_, err := r.DB.Exec(query, productID, stock)
	return err
}

func (r *InventoryRepo) GetStock(productID int) (*model.Inventory, error) {
	inventory := &model.Inventory{}
	query := `
	SELECT product_id, stock, updated_at FROM inventory WHERE product_id=$1
	`
	err := r.DB.QueryRow(query, productID).Scan(&inventory.ProductID, &inventory.Stock, &inventory.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return inventory, nil
}

func (r *InventoryRepo) ListInventory() ([]model.Inventory, error) {
	query := `
	SELECT product_id, stock, updated_at FROM inventory
	`
	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var inventory []model.Inventory
	for rows.Next() {
		var i model.Inventory
		if err := rows.Scan(&i.ProductID, &i.Stock, &i.UpdatedAt); err != nil {
			return nil, err
		}
		inventory = append(inventory, i)
	}
	return inventory, nil
}
