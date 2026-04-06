package repositories

import (
	"ecommerce/internal/application/dto"
	"ecommerce/internal/domain/entities"
)

// StoreRepository defines the interface for store data access operations
type StoreRepository interface {
	Create(store *entities.Store) (*entities.Store, error)
	FindById(storeId string) (*entities.Store, error)
	FindByOwnerId(ownerId string) (*dto.SafeStore, error)
	FindByStoreName(storeName string) ([]*dto.SafeStore, error)
}
