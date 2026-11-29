package usecase

import (
	"context"

	"github.com/ticketflow/ticketflow/internal/domain"
)

// UserRepository defines the persistence port for user data.
type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
}

// TokenClaims represents the authenticated user information extracted from a JWT.
type TokenClaims struct {
	UserID int64
	Email  string
	Role   domain.Role
}

// TokenManager defines the port for issuing and verifying authentication tokens.
type TokenManager interface {
	GenerateToken(user *domain.User) (string, error)
	VerifyToken(tokenString string) (*TokenClaims, error)
}
