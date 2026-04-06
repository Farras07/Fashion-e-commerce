package postgres

import (
	"ecommerce/internal/application/dto"
	"ecommerce/internal/domain/entities"
	"ecommerce/internal/domain/repositories"
	"ecommerce/internal/infrastructure/persistence"

	"gorm.io/gorm"
)

// storeRepository implements the StoreRepository interface
type storeRepository struct {
	db *gorm.DB
}

// NewStoreRepository creates a new store repository
func NewStoreRepository(db *gorm.DB) repositories.StoreRepository {
	return &storeRepository{db: db}
}

// Create creates a new store
func (r *storeRepository) Create(store *entities.Store) (*entities.Store, error) {
	result := r.db.Create(store)
	if result.Error != nil {
		return nil, result.Error
	}
	return store, nil
}

// FindById retrieves a store by ID
func (r *storeRepository) FindById(storeId string) (*entities.Store, error) {
	var store entities.Store
	result := r.db.First(&store, "id = ?", storeId)
	if result.Error != nil {
		return nil, result.Error
	}
	return &store, nil
}

// FindByOwnerId retrieves a store by owner ID
func (r *storeRepository) FindByOwnerId(ownerId string) (*dto.SafeStore, error) {
	var store entities.Store
	result := r.db.
		Preload("Owner").
		Select("id", "store_name", "description").
		First(&store, "owner_id = ?", ownerId)
	if result.Error == gorm.ErrRecordNotFound {
		return nil, nil // Not found is not an error
	}
	if result.Error != nil {
		return nil, result.Error
	}
	storeData := &dto.SafeStore{
		Id:          store.Id,
		StoreName:   store.StoreName,
		Description: store.Description,
	}
	return storeData, nil
}

func (r *storeRepository) FindByStoreName(storeName string) ([]*dto.SafeStore, error) {
	var stores []entities.Store
	result := r.db.
		Select("id", "store_name", "description").
		Where("store_name ILIKE ?", "%"+storeName+"%").
		Find(&stores).
		Limit(5)
	if result.Error != nil {
		return nil, result.Error
	}
	if len(stores) == 0 {
		return nil, nil // Not found is not an error
	}

	storePointers := make([]*dto.SafeStore, len(stores))
	for i := range stores {
		storePointers[i] = &dto.SafeStore{
			Id:          stores[i].Id,
			StoreName:   stores[i].StoreName,
			Description: stores[i].Description,
		}
	}
	return storePointers, nil
}

// NewStoreRepositoryFromDB creates a new store repository using the global DB instance
func NewStoreRepositoryFromDB() repositories.StoreRepository {
	return NewStoreRepository(persistence.GetDB())
}
