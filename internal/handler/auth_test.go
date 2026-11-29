package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/ticketflow/ticketflow/internal/domain"
	"github.com/ticketflow/ticketflow/internal/middleware"
	"github.com/ticketflow/ticketflow/internal/usecase"
)

type stubUserRepo struct {
	users     map[string]*domain.User
	createErr error
	getErr    error
}

func newStubUserRepo() *stubUserRepo {
	return &stubUserRepo{users: make(map[string]*domain.User)}
}

func (r *stubUserRepo) Create(_ context.Context, user *domain.User) error {
	if r.createErr != nil {
		return r.createErr
	}
	if _, exists := r.users[user.Email]; exists {
		return domain.ErrUserAlreadyExists
	}
	user.ID = int64(len(r.users) + 1)
	copied := *user
	r.users[user.Email] = &copied
	return nil
}

func (r *stubUserRepo) GetByEmail(_ context.Context, email string) (*domain.User, error) {
	if r.getErr != nil {
		return nil, r.getErr
	}
	u, exists := r.users[email]
	if !exists {
		return nil, domain.ErrUserNotFound
	}
	copied := *u
	return &copied, nil
}

type stubTokenManager struct{}

func (t *stubTokenManager) GenerateToken(_ *domain.User) (string, error) {
	return "jwt.mock.token", nil
}

func (t *stubTokenManager) VerifyToken(token string) (*usecase.TokenClaims, error) {
	if token == "jwt.mock.token" {
		return &usecase.TokenClaims{
			UserID: 42,
			Role:   domain.RoleCustomer,
		}, nil
	}
	return nil, domain.ErrInvalidToken
}

func newTestAuthRouter(repo *stubUserRepo) *gin.Engine {
	tm := &stubTokenManager{}
	uc := usecase.NewAuthUseCase(repo, tm)
	h := NewAuthHandler(uc)

	r := gin.New()
	r.POST("/api/v1/auth/register", h.Register)
	r.POST("/api/v1/auth/login", h.Login)
	r.GET("/api/v1/auth/me", middleware.Authenticate(tm), h.Me)
	return r
}

func TestAuthHandler_Register(t *testing.T) {
	t.Run("success returns 201 without password hash", func(t *testing.T) {
		r := newTestAuthRouter(newStubUserRepo())
		body := `{"email":"alice@ticketflow.dev","password":"password123"}`

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		if w.Code != http.StatusCreated {
			t.Fatalf("expected 201 Created, got %d (%s)", w.Code, w.Body.String())
		}

		rawBody := w.Body.String()
		if strings.Contains(rawBody, "password_hash") || strings.Contains(rawBody, "PasswordHash") {
			t.Fatalf("response must never expose password hash: %s", rawBody)
		}

		var res authResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}
		if res.AccessToken != "jwt.mock.token" {
			t.Errorf("expected access_token 'jwt.mock.token', got %q", res.AccessToken)
		}
		if res.User.Email != "alice@ticketflow.dev" || res.User.Role != domain.RoleCustomer {
			t.Errorf("unexpected user payload: %+v", res.User)
		}
	})

	t.Run("invalid payload returns 400", func(t *testing.T) {
		r := newTestAuthRouter(newStubUserRepo())
		body := `{"email":"not-an-email","password":"123"}`

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 Bad Request, got %d", w.Code)
		}
	})

	t.Run("duplicate email returns 409", func(t *testing.T) {
		repo := newStubUserRepo()
		r := newTestAuthRouter(repo)
		body := `{"email":"alice@ticketflow.dev","password":"password123"}`

		for i := 0; i < 2; i++ {
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(body))
			req.Header.Set("Content-Type", "application/json")
			r.ServeHTTP(w, req)

			if i == 1 && w.Code != http.StatusConflict {
				t.Fatalf("expected 409 Conflict on duplicate email, got %d", w.Code)
			}
		}
	})

	t.Run("unexpected DB error returns 500", func(t *testing.T) {
		repo := newStubUserRepo()
		repo.createErr = errors.New("connection lost")
		r := newTestAuthRouter(repo)
		body := `{"email":"alice@ticketflow.dev","password":"password123"}`

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		if w.Code != http.StatusInternalServerError {
			t.Fatalf("expected 500 Internal Server Error, got %d", w.Code)
		}
	})
}

func TestAuthHandler_Login(t *testing.T) {
	setupRegisteredRouter := func() (*stubUserRepo, *gin.Engine) {
		repo := newStubUserRepo()
		r := newTestAuthRouter(repo)

		regBody := `{"email":"bob@ticketflow.dev","password":"secretPassword"}`
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(regBody))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		return repo, r
	}

	t.Run("success returns 200 and token", func(t *testing.T) {
		_, r := setupRegisteredRouter()
		body := `{"email":"bob@ticketflow.dev","password":"secretPassword"}`

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d (%s)", w.Code, w.Body.String())
		}

		var res authResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}
		if res.AccessToken != "jwt.mock.token" {
			t.Errorf("expected access_token 'jwt.mock.token', got %q", res.AccessToken)
		}
		if res.User.Email != "bob@ticketflow.dev" {
			t.Errorf("expected email 'bob@ticketflow.dev', got %q", res.User.Email)
		}
	})

	t.Run("wrong password returns 401", func(t *testing.T) {
		_, r := setupRegisteredRouter()
		body := `{"email":"bob@ticketflow.dev","password":"wrongPassword"}`

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		if w.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 Unauthorized, got %d", w.Code)
		}
	})

	t.Run("unexpected DB error returns 500", func(t *testing.T) {
		repo, r := setupRegisteredRouter()
		repo.getErr = errors.New("db timeout")
		body := `{"email":"bob@ticketflow.dev","password":"secretPassword"}`

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		if w.Code != http.StatusInternalServerError {
			t.Fatalf("expected 500 Internal Server Error, got %d", w.Code)
		}
	})
}

func TestAuthHandler_Me(t *testing.T) {
	t.Run("missing token returns 401", func(t *testing.T) {
		r := newTestAuthRouter(newStubUserRepo())

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 Unauthorized, got %d", w.Code)
		}
	})

	t.Run("missing context keys in handler returns 401", func(t *testing.T) {
		h := NewAuthHandler(usecase.NewAuthUseCase(newStubUserRepo(), &stubTokenManager{}))
		r := gin.New()
		r.GET("/api/v1/auth/me", h.Me)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 Unauthorized, got %d", w.Code)
		}
	})

	t.Run("valid token returns 200 with user_id and role", func(t *testing.T) {
		r := newTestAuthRouter(newStubUserRepo())

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
		req.Header.Set("Authorization", "Bearer jwt.mock.token")
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d (%s)", w.Code, w.Body.String())
		}

		var res meResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}
		if res.UserID != 42 || res.Role != domain.RoleCustomer {
			t.Errorf("unexpected /me response: %+v", res)
		}
	})
}
