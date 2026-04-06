package services

import (
	"ecommerce/internal/domain/repositories"
	"ecommerce/pkg/utils/hashing"
	"ecommerce/pkg/utils/jwt"
)

// AuthService handles authentication-related business logic
type AuthService struct {
	userRepo repositories.UserRepository
}

// NewAuthService creates a new AuthService instance
func NewAuthService(userRepo repositories.UserRepository) *AuthService {
	return &AuthService{
		userRepo: userRepo,
	}
}

// SignIn authenticates a user and returns a JWT token
func (s *AuthService) SignIn(email, password string) (string, error) {
	// Find user by email
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return "", err
	}

	// Verify password
	if err := hashing.CheckPasswordHash(password, user.Password); err != nil {
		return "", err
	}

	// Generate JWT token
	token, err := jwt.GenerateToken(user.Id, user.Email)
	if err != nil {
		return "", err
	}

	return token, nil
}
