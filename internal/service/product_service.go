package service

import (
	"errors"
	"inventory-management-app/internal/model"
	"inventory-management-app/internal/repository"
)

type ProductService struct {
	repo          *repository.ProductRepo
	inventoryRepo *repository.InventoryRepo
}

func NewProductService(repo *repository.ProductRepo, inventoryRepo *repository.InventoryRepo) *ProductService {
	return &ProductService{
		repo:          repo,
		inventoryRepo: inventoryRepo,
	}
}

func (s *ProductService) CreateProduct(product *model.Product) error {
	if product.Name == "" {
		return errors.New("product name is required")
	}
	if product.Price <= 0 {
		return errors.New("price must be greater than zero")
	}
	if err := s.repo.Create(product); err != nil {
		return err
	}

	// Initialize inventory with 0 stock and default min stock level of 5
	return s.inventoryRepo.UpdateStock(product.ID, 0, 5)
}

func (s *ProductService) GetProduct(id int) (*model.Product, error) {
	return s.repo.FindById(id)
}

func (s *ProductService) UpdateProduct(product *model.Product) error {
	if product.ID <= 0 {
		return errors.New("invalid product ID")
	}
	if product.Name == "" {
		return errors.New("product name is required")
	}
	if product.Price <= 0 {
		return errors.New("price must be greater than zero")
	}
	return s.repo.Update(product)
}

func (s *ProductService) DeleteProduct(id int) error {
	if id <= 0 {
		return errors.New("invalid product ID")
	}
	return s.repo.Delete(id)
}

func (s *ProductService) SearchProducts(query string) ([]model.Product, error) {
	return s.repo.Search(query)
}

func (s *ProductService) ListProducts() ([]model.Product, error) {
	return s.repo.ListAll()
}
