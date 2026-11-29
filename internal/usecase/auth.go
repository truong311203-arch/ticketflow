package usecase

import "github.com/ticketflow/ticketflow/internal/domain"

// RegisterInput holds the data required to register a new user.
type RegisterInput struct {
	Email    string
	Password string
}

// LoginInput holds the credentials required to authenticate a user.
type LoginInput struct {
	Email    string
	Password string
}

// AuthResult represents the outcome of a successful registration or login.
type AuthResult struct {
	AccessToken string
	User        *domain.User
}

// AuthUseCase orchestrates user registration and authentication flows.
type AuthUseCase struct {
	userRepo     UserRepository
	tokenManager TokenManager
}

// NewAuthUseCase creates a new AuthUseCase.
func NewAuthUseCase(userRepo UserRepository, tokenManager TokenManager) *AuthUseCase {
	return &AuthUseCase{
		userRepo:     userRepo,
		tokenManager: tokenManager,
	}
}
