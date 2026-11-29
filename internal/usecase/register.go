package usecase

import (
	"context"
	"strings"

	"github.com/ticketflow/ticketflow/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

// Register creates a new customer account and returns an access token.
func (u *AuthUseCase) Register(ctx context.Context, input RegisterInput) (*AuthResult, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	if len(email) == 0 || len(input.Password) < 8 {
		if len(input.Password) < 8 {
			return nil, domain.ErrPasswordTooShort
		}
		return nil, domain.ErrInvalidInput
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user := &domain.User{
		Email:        email,
		PasswordHash: string(hash),
		Role:         domain.RoleCustomer,
	}
	err = u.userRepo.Create(ctx, user)
	if err != nil {
		return nil, err
	}
	token, err := u.tokenManager.GenerateToken(user)
	if err != nil {
		return nil, err
	}
	return &AuthResult{AccessToken: token, User: user}, nil
}
