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

func (r *InventoryRepo) UpdateStock(productID int, stock int, minStockLevel int) error {
	query := `
	INSERT INTO inventory (product_id, stock, min_stock_level, updated_at)
	VALUES ($1, $2, $3, CURRENT_TIMESTAMP)
	ON CONFLICT (product_id)
	DO UPDATE SET stock = EXCLUDED.stock, min_stock_level = EXCLUDED.min_stock_level, updated_at = CURRENT_TIMESTAMP
	`
	_, err := r.DB.Exec(query, productID, stock, minStockLevel)
	return err
}

func (r *InventoryRepo) AdjustStock(productID int, amount int) error {
	query := `
	UPDATE inventory SET stock = stock + $1, updated_at = CURRENT_TIMESTAMP
	WHERE product_id = $2
	`
	_, err := r.DB.Exec(query, amount, productID)
	return err
}

func (r *InventoryRepo) GetStock(productID int) (*model.Inventory, error) {
	inventory := &model.Inventory{}
	query := `
	SELECT product_id, stock, min_stock_level, updated_at FROM inventory WHERE product_id=$1
	`
	err := r.DB.QueryRow(query, productID).Scan(&inventory.ProductID, &inventory.Stock, &inventory.MinStockLevel, &inventory.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return inventory, nil
}

func (r *InventoryRepo) ListInventory() ([]model.Inventory, error) {
	query := `
	SELECT product_id, name, COALESCE(category, ''), price, stock, min_stock_level, updated_at 
	FROM vw_product_inventory
	ORDER BY name ASC
	`
	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var inventory []model.Inventory
	for rows.Next() {
		var i model.Inventory
		if err := rows.Scan(
			&i.ProductID,
			&i.ProductName,
			&i.ProductCategory,
			&i.ProductPrice,
			&i.Stock,
			&i.MinStockLevel,
			&i.UpdatedAt,
		); err != nil {
			return nil, err
		}
		inventory = append(inventory, i)
	}
	return inventory, nil
}

func (r *InventoryRepo) GetLowStock() ([]model.Inventory, error) {
	query := `
	SELECT product_id, name, COALESCE(category, ''), price, stock, min_stock_level, updated_at 
	FROM vw_product_inventory
	WHERE stock <= min_stock_level
	`
	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var inventory []model.Inventory
	for rows.Next() {
		var i model.Inventory
		if err := rows.Scan(
			&i.ProductID,
			&i.ProductName,
			&i.ProductCategory,
			&i.ProductPrice,
			&i.Stock,
			&i.MinStockLevel,
			&i.UpdatedAt,
		); err != nil {
			return nil, err
		}
		inventory = append(inventory, i)
	}
	return inventory, nil
}
