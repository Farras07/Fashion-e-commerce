package services

import (
	"ecommerce/internal/domain/entities"
	"ecommerce/internal/domain/repositories"
)

// UserService handles user-related business logic
type UserService struct {
	userRepo repositories.UserRepository
}

// NewUserService creates a new UserService instance
func NewUserService(userRepo repositories.UserRepository) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}

// CreateUser creates a new user
func (s *UserService) CreateUser(user *entities.User) (*entities.User, error) {
	return s.userRepo.Create(user)
}

// GetUserById retrieves a user by ID
func (s *UserService) GetUserById(id string) (*entities.User, error) {
	return s.userRepo.FindById(id)
}

// GetUserByEmail retrieves a user by email
func (s *UserService) GetUserByEmail(email string) (*entities.User, error) {
	return s.userRepo.FindByEmail(email)
}
