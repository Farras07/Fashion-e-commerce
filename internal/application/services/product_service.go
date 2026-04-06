package services

import (
	"ecommerce/internal/domain/entities"
	"ecommerce/internal/domain/repositories"
)

type ProductService struct {
	productRepo repositories.ProductRepository
}

func NewProductService(productRepo repositories.ProductRepository) *ProductService {
	return &ProductService{productRepo: productRepo}
}

func (p *ProductService) CreateProduct(product *entities.Product) (*entities.Product, error) {
	return p.productRepo.Create(product)
}