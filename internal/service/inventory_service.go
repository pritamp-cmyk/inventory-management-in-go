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

func (s *InventoryService) UpdateStock(productID int, stock int) error {
	if productID <= 0 {
		return errors.New("invalid product ID")
	}
	if stock < 0 {
		return errors.New("stock cannot be negative")
	}
	return s.repo.UpdateStock(productID, stock)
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
