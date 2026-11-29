package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/ticketflow/ticketflow/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

type mockUserRepo struct {
	users     map[string]*domain.User
	createErr error
	getErr    error
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{
		users: make(map[string]*domain.User),
	}
}

func (m *mockUserRepo) Create(_ context.Context, user *domain.User) error {
	if m.createErr != nil {
		return m.createErr
	}
	if _, exists := m.users[user.Email]; exists {
		return domain.ErrUserAlreadyExists
	}
	user.ID = int64(len(m.users) + 1)
	copied := *user
	m.users[user.Email] = &copied
	return nil
}

func (m *mockUserRepo) GetByEmail(_ context.Context, email string) (*domain.User, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	user, exists := m.users[email]
	if !exists {
		return nil, domain.ErrUserNotFound
	}
	copied := *user
	return &copied, nil
}

type mockTokenManager struct {
	token string
	err   error
}

func (m *mockTokenManager) GenerateToken(_ *domain.User) (string, error) {
	if m.err != nil {
		return "", m.err
	}
	return m.token, nil
}

func (m *mockTokenManager) VerifyToken(_ string) (*TokenClaims, error) {
	return nil, domain.ErrNotImplemented
}

func TestAuthUseCase_Register_Success(t *testing.T) {
	repo := newMockUserRepo()
	tokens := &mockTokenManager{token: "signed-jwt-token"}
	uc := NewAuthUseCase(repo, tokens)

	res, err := uc.Register(context.Background(), RegisterInput{
		Email:    "  Alice@TicketFlow.dev ",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if res.AccessToken != "signed-jwt-token" {
		t.Errorf("expected AccessToken='signed-jwt-token', got %q", res.AccessToken)
	}
	if res.User.Email != "alice@ticketflow.dev" {
		t.Errorf("expected normalized email 'alice@ticketflow.dev', got %q", res.User.Email)
	}
	if res.User.Role != domain.RoleCustomer {
		t.Errorf("expected default role CUSTOMER, got %q", res.User.Role)
	}
	if res.User.PasswordHash == "password123" || res.User.PasswordHash == "" {
		t.Fatal("expected PasswordHash to be hashed, not plaintext or empty")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(res.User.PasswordHash), []byte("password123")); err != nil {
		t.Errorf("stored PasswordHash does not match original password: %v", err)
	}
}

func TestAuthUseCase_Register_Validation(t *testing.T) {
	uc := NewAuthUseCase(newMockUserRepo(), &mockTokenManager{token: "tok"})

	t.Run("password too short", func(t *testing.T) {
		_, err := uc.Register(context.Background(), RegisterInput{
			Email:    "alice@ticketflow.dev",
			Password: "short",
		})
		if !errors.Is(err, domain.ErrPasswordTooShort) {
			t.Errorf("expected ErrPasswordTooShort, got %v", err)
		}
	})

	t.Run("empty email with valid password", func(t *testing.T) {
		_, err := uc.Register(context.Background(), RegisterInput{
			Email:    "   ",
			Password: "password123",
		})
		if !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("expected ErrInvalidInput, got %v", err)
		}
	})
}

func TestAuthUseCase_Register_DuplicateEmail(t *testing.T) {
	repo := newMockUserRepo()
	uc := NewAuthUseCase(repo, &mockTokenManager{token: "tok"})

	_, err := uc.Register(context.Background(), RegisterInput{
		Email:    "alice@ticketflow.dev",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("first register failed: %v", err)
	}

	_, err = uc.Register(context.Background(), RegisterInput{
		Email:    "ALICE@ticketflow.dev",
		Password: "password456",
	})
	if !errors.Is(err, domain.ErrUserAlreadyExists) {
		t.Errorf("expected ErrUserAlreadyExists, got %v", err)
	}
}

func TestAuthUseCase_Login_Success(t *testing.T) {
	repo := newMockUserRepo()
	tokens := &mockTokenManager{token: "login-jwt-token"}
	uc := NewAuthUseCase(repo, tokens)

	if _, err := uc.Register(context.Background(), RegisterInput{
		Email:    "bob@ticketflow.dev",
		Password: "mySecretPassword",
	}); err != nil {
		t.Fatalf("setup register failed: %v", err)
	}

	res, err := uc.Login(context.Background(), LoginInput{
		Email:    "  BOB@TicketFlow.dev ",
		Password: "mySecretPassword",
	})
	if err != nil {
		t.Fatalf("expected login success, got %v", err)
	}
	if res.AccessToken != "login-jwt-token" {
		t.Errorf("expected AccessToken='login-jwt-token', got %q", res.AccessToken)
	}
	if res.User.Email != "bob@ticketflow.dev" {
		t.Errorf("expected User.Email='bob@ticketflow.dev', got %q", res.User.Email)
	}
}

func TestAuthUseCase_Login_Failures(t *testing.T) {
	repo := newMockUserRepo()
	uc := NewAuthUseCase(repo, &mockTokenManager{token: "tok"})

	if _, err := uc.Register(context.Background(), RegisterInput{
		Email:    "bob@ticketflow.dev",
		Password: "correctPassword",
	}); err != nil {
		t.Fatalf("setup register failed: %v", err)
	}

	t.Run("wrong password returns ErrInvalidCredentials", func(t *testing.T) {
		_, err := uc.Login(context.Background(), LoginInput{
			Email:    "bob@ticketflow.dev",
			Password: "wrongPassword",
		})
		if !errors.Is(err, domain.ErrInvalidCredentials) {
			t.Errorf("expected ErrInvalidCredentials, got %v", err)
		}
	})

	t.Run("unknown email returns ErrInvalidCredentials", func(t *testing.T) {
		_, err := uc.Login(context.Background(), LoginInput{
			Email:    "nobody@ticketflow.dev",
			Password: "correctPassword",
		})
		if !errors.Is(err, domain.ErrInvalidCredentials) {
			t.Errorf("expected ErrInvalidCredentials, got %v", err)
		}
	})
}
