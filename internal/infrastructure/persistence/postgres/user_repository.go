package postgres

import (
	"ecommerce/internal/domain/entities"
	"ecommerce/internal/domain/repositories"
	"ecommerce/internal/infrastructure/persistence"

	"gorm.io/gorm"
)

// userRepository implements the UserRepository interface
type userRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *gorm.DB) repositories.UserRepository {
	return &userRepository{db: db}
}

// Create creates a new user
func (r *userRepository) Create(user *entities.User) (*entities.User, error) {
	result := r.db.Create(user)
	if result.Error != nil {
		return nil, result.Error
	}
	return user, nil
}

// FindById retrieves a user by ID
func (r *userRepository) FindById(id string) (*entities.User, error) {
	var user entities.User
	result := r.db.First(&user, "id = ?", id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

// FindByEmail retrieves a user by email
func (r *userRepository) FindByEmail(email string) (*entities.User, error) {
	var user entities.User
	result := r.db.First(&user, "email = ?", email)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

// NewUserRepositoryFromDB creates a new user repository using the global DB instance
func NewUserRepositoryFromDB() repositories.UserRepository {
	return NewUserRepository(persistence.GetDB())
}
