package repositories

import "ecommerce/internal/domain/entities"

// UserRepository defines the interface for user data access operations
type UserRepository interface {
	Create(user *entities.User) (*entities.User, error)
	FindById(id string) (*entities.User, error)
	FindByEmail(email string) (*entities.User, error)
}
