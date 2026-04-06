package repositories

import "ecommerce/internal/domain/entities"

// ProductRepository defines the interface for product data access operations
type ProductRepository interface {
	Create(product *entities.Product) (*entities.Product, error)
	FindById(id string) (*entities.Product, error)
}
