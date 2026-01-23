package service

import (
	"errors"
	"inventory-management-app/internal/model"
	"inventory-management-app/internal/repository"
)

type InventoryService struct {
	repo *repository.InventoryRepo
}

func NewInventoryService(repo *repository.InventoryRepo) *InventoryService {
	return &InventoryService{repo: repo}
}

func (s *InventoryService) UpdateStock(productID int, stock int, minStockLevel int) error {
	if productID <= 0 {
		return errors.New("invalid product ID")
	}
	if stock < 0 {
		return errors.New("stock cannot be negative")
	}
	if minStockLevel < 0 {
		return errors.New("minimum stock level cannot be negative")
	}
	return s.repo.UpdateStock(productID, stock, minStockLevel)
}

func (s *InventoryService) AdjustStock(productID int, amount int) error {
	if productID <= 0 {
		return errors.New("invalid product ID")
	}
	// Check if this results in negative stock
	current, err := s.repo.GetStock(productID)
	if err != nil {
		return err
	}
	if current.Stock+amount < 0 {
		return errors.New("adjustment would result in negative stock")
	}
	return s.repo.AdjustStock(productID, amount)
}

func (s *InventoryService) GetStock(productID int) (*model.Inventory, error) {
	if productID <= 0 {
		return nil, errors.New("invalid product ID")
	}
	return s.repo.GetStock(productID)
}

func (s *InventoryService) ListInventory() ([]model.Inventory, error) {
	return s.repo.ListInventory()
}

func (s *InventoryService) GetLowStock() ([]model.Inventory, error) {
	return s.repo.GetLowStock()
}
