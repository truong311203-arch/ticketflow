package usecase

import (
	"context"
	"errors"
	"strings"

	"github.com/ticketflow/ticketflow/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

// Login verifies user credentials and returns an access token.
func (u *AuthUseCase) Login(ctx context.Context, input LoginInput) (*AuthResult, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	if email == "" || input.Password == "" {
		return nil, domain.ErrInvalidCredentials
	}

	user, err := u.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return nil, domain.ErrInvalidCredentials
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
		return nil, domain.ErrInvalidCredentials
	}

	token, err := u.tokenManager.GenerateToken(user)
	if err != nil {
		return nil, err
	}

	return &AuthResult{AccessToken: token, User: user}, nil
}
