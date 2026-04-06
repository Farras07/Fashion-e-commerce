package services

import (
	"ecommerce/internal/application/dto"
	"ecommerce/internal/domain/entities"
	"ecommerce/internal/domain/repositories"
)

// StoreService handles store-related business logic
type StoreService struct {
	storeRepo repositories.StoreRepository
}

// NewStoreService creates a new StoreService instance
func NewStoreService(storeRepo repositories.StoreRepository) *StoreService {
	return &StoreService{
		storeRepo: storeRepo,
	}
}

// CreateStore creates a new store
func (s *StoreService) CreateStore(store *entities.Store) (*entities.Store, error) {
	return s.storeRepo.Create(store)
}

// GetStoreById retrieves a store by ID
func (s *StoreService) GetStoreById(storeId string) (*entities.Store, error) {
	return s.storeRepo.FindById(storeId)
}

// GetStoreByOwnerId retrieves a store by owner ID
func (s *StoreService) GetStoreByOwnerId(ownerId string) (*dto.SafeStore, error) {
	return s.storeRepo.FindByOwnerId(ownerId)
}
// GetStoreByStoreName retrieves a store by store name
func (s *StoreService) GetStoresByStoreName(storeName string) ([]*dto.SafeStore, error) {
	return s.storeRepo.FindByStoreName(storeName)
}
