package service

import (
	"errors"
	"inventory-management-app/internal/model"
	"inventory-management-app/internal/repository"
)

type ProductService struct {
	repo *repository.ProductRepo
}

func NewProductService(repo *repository.ProductRepo) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) CreateProduct(product *model.Product) error {
	if product.Name == "" {
		return errors.New("product name is required")
	}
	if product.Price <= 0 {
		return errors.New("price must be greater than zero")
	}
	// default availability

	return s.repo.Create(product)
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

func (s *ProductService) SearchProducts(name string) ([]model.Product, error) {
	return s.repo.Search(name)
}

func (s *ProductService) ListProducts() ([]model.Product, error) {
	return s.repo.ListAll()
}
