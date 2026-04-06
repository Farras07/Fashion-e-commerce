package postgres

import (
	"ecommerce/internal/domain/entities"
	"ecommerce/internal/domain/repositories"
	"ecommerce/internal/infrastructure/persistence"
	"gorm.io/gorm"
)

type productRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) repositories.ProductRepository {
	return &productRepository{db: db}
}

func (r *productRepository) Create(product *entities.Product) (*entities.Product, error) {
	result := r.db.Create(product)
	if result.Error != nil {
		return nil, result.Error
	}
	return product, nil
}

func (r *productRepository) FindById(id string) (*entities.Product, error) {
	var product entities.Product
	result := r.db.First(&product, "id = ?", id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &product, nil
}

func NewProductRepositoryFromDB() repositories.ProductRepository {
	return NewProductRepository(persistence.GetDB())
}