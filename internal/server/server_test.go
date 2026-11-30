package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ticketflow/ticketflow/internal/config"
	"github.com/ticketflow/ticketflow/internal/domain"
	"github.com/ticketflow/ticketflow/internal/handler"
	"github.com/ticketflow/ticketflow/internal/infrastructure/security"
	"github.com/ticketflow/ticketflow/internal/usecase"
)

type mockPinger struct {
	err error
}

func (m *mockPinger) Ping(_ context.Context) error {
	return m.err
}

func TestNewServerRoutes(t *testing.T) {
	cfg := &config.Config{
		AppEnv:          "test",
		Port:            "8080",
		ReadTimeout:     5 * time.Second,
		WriteTimeout:    5 * time.Second,
		IdleTimeout:     10 * time.Second,
		ShutdownTimeout: 5 * time.Second,
	}

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))

	srv := NewServer(cfg, logger, &Dependencies{DB: &mockPinger{}})
	if srv == nil {
		t.Fatal("expected server instance, got nil")
	}

	testCases := []struct {
		name       string
		path       string
		method     string
		expectCode int
	}{
		{"Root Healthz", "/healthz", http.MethodGet, http.StatusOK},
		{"Root Livez", "/livez", http.MethodGet, http.StatusOK},
		{"API v1 Health", "/api/v1/health", http.MethodGet, http.StatusOK},
		{"Not Found", "/non-existing-route", http.MethodGet, http.StatusNotFound},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(tc.method, tc.path, nil)
			srv.Engine().ServeHTTP(w, req)

			if w.Code != tc.expectCode {
				t.Errorf("path %s: expected %d, got %d", tc.path, tc.expectCode, w.Code)
			}
		})
	}
}

func TestNewServerRoutes_DBDown(t *testing.T) {
	cfg := &config.Config{
		AppEnv:          "test",
		Port:            "8080",
		ReadTimeout:     5 * time.Second,
		WriteTimeout:    5 * time.Second,
		IdleTimeout:     10 * time.Second,
		ShutdownTimeout: 5 * time.Second,
	}

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	srv := NewServer(cfg, logger, &Dependencies{DB: &mockPinger{err: errors.New("db down")}})

	testCases := []struct {
		name       string
		path       string
		expectCode int
	}{
		{"Healthz returns 503", "/healthz", http.StatusServiceUnavailable},
		{"API v1 Health returns 503", "/api/v1/health", http.StatusServiceUnavailable},
		{"Livez remains 200", "/livez", http.StatusOK},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodGet, tc.path, nil)
			srv.Engine().ServeHTTP(w, req)

			if w.Code != tc.expectCode {
				t.Errorf("path %s: expected %d, got %d", tc.path, tc.expectCode, w.Code)
			}
		})
	}
}

func TestServerGracefulShutdown(t *testing.T) {
	cfg := &config.Config{
		AppEnv:          "test",
		Port:            "0", // random available test port
		ReadTimeout:     2 * time.Second,
		WriteTimeout:    2 * time.Second,
		IdleTimeout:     5 * time.Second,
		ShutdownTimeout: 2 * time.Second,
	}

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	srv := NewServer(cfg, logger, &Dependencies{DB: &mockPinger{}})

	ctx, cancel := context.WithCancel(context.Background())

	errChan := make(chan error, 1)
	go func() {
		errChan <- srv.Run(ctx)
	}()

	// Allow server goroutine to boot
	time.Sleep(100 * time.Millisecond)

	// Trigger shutdown
	cancel()

	select {
	case err := <-errChan:
		if err != nil {
			t.Fatalf("expected clean shutdown, got error: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for graceful shutdown")
	}
}

type stubServerUserRepo struct {
	users map[string]*domain.User
}

func newStubServerUserRepo() *stubServerUserRepo {
	return &stubServerUserRepo{users: make(map[string]*domain.User)}
}

func (r *stubServerUserRepo) Create(_ context.Context, user *domain.User) error {
	if _, exists := r.users[user.Email]; exists {
		return domain.ErrUserAlreadyExists
	}
	user.ID = int64(len(r.users) + 1)
	copied := *user
	r.users[user.Email] = &copied
	return nil
}

func (r *stubServerUserRepo) GetByEmail(_ context.Context, email string) (*domain.User, error) {
	u, exists := r.users[email]
	if !exists {
		return nil, domain.ErrUserNotFound
	}
	copied := *u
	return &copied, nil
}

func TestNewServerNilDepsDoesNotPanic(t *testing.T) {
	cfg := &config.Config{
		AppEnv:          "test",
		Port:            "8080",
		ReadTimeout:     5 * time.Second,
		WriteTimeout:    5 * time.Second,
		IdleTimeout:     10 * time.Second,
		ShutdownTimeout: 5 * time.Second,
	}

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))

	srv := NewServer(cfg, logger, nil)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/livez", nil)
	srv.Engine().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on /livez with nil deps, got %d", w.Code)
	}
}

func TestNewServerAuthAndCORSRoutes(t *testing.T) {
	cfg := &config.Config{
		AppEnv:             "test",
		Port:               "8080",
		CORSAllowedOrigins: []string{"http://localhost:5173"},
		ReadTimeout:        5 * time.Second,
		WriteTimeout:       5 * time.Second,
		IdleTimeout:        10 * time.Second,
		ShutdownTimeout:    5 * time.Second,
	}

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))

	tm := security.NewJWTManager("test-secret-key-at-least-32-chars", time.Hour)
	uc := usecase.NewAuthUseCase(newStubServerUserRepo(), tm)
	authHdl := handler.NewAuthHandler(uc)

	srv := NewServer(cfg, logger, &Dependencies{
		DB:           &mockPinger{},
		TokenManager: tm,
		AuthHandler:  authHdl,
	})

	t.Run("CORS preflight on auth login returns 204", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodOptions, "/api/v1/auth/login", nil)
		req.Header.Set("Origin", "http://localhost:5173")
		srv.Engine().ServeHTTP(w, req)

		if w.Code != http.StatusNoContent {
			t.Fatalf("expected 204 No Content, got %d", w.Code)
		}
		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
			t.Errorf("expected Allow-Origin header, got %q", got)
		}
	})

	var accessToken string

	t.Run("register creates user with 201", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(`{"email":"e2e@ticketflow.dev","password":"password123"}`))
		req.Header.Set("Content-Type", "application/json")
		srv.Engine().ServeHTTP(w, req)

		if w.Code != http.StatusCreated {
			t.Fatalf("expected 201 Created, got %d (%s)", w.Code, w.Body.String())
		}
	})

	t.Run("login returns 200 and JWT", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"email":"e2e@ticketflow.dev","password":"password123"}`))
		req.Header.Set("Content-Type", "application/json")
		srv.Engine().ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d (%s)", w.Code, w.Body.String())
		}

		var body struct {
			AccessToken string `json:"access_token"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatalf("failed to decode login response: %v", err)
		}
		if body.AccessToken == "" {
			t.Fatal("expected non-empty access_token")
		}
		accessToken = body.AccessToken
	})

	t.Run("me rejects unauthenticated request with 401", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
		srv.Engine().ServeHTTP(w, req)

		if w.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 Unauthorized, got %d", w.Code)
		}
	})

	t.Run("me accepts JWT from login and returns 200", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
		req.Header.Set("Authorization", "Bearer "+accessToken)
		srv.Engine().ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d (%s)", w.Code, w.Body.String())
		}

		var me struct {
			UserID int64       `json:"user_id"`
			Role   domain.Role `json:"role"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &me); err != nil {
			t.Fatalf("failed to decode /me response: %v", err)
		}
		if me.UserID != 1 || me.Role != domain.RoleCustomer {
			t.Errorf("unexpected /me payload: %+v", me)
		}
	})
}

type stubServerEventRepo struct {
	events map[int64]*domain.Event
	nextID int64
}

func newStubServerEventRepo() *stubServerEventRepo {
	return &stubServerEventRepo{
		events: make(map[int64]*domain.Event),
		nextID: 1,
	}
}

func (r *stubServerEventRepo) Create(_ context.Context, event *domain.Event) error {
	event.ID = r.nextID
	r.nextID++
	copied := *event
	r.events[event.ID] = &copied
	return nil
}

func (r *stubServerEventRepo) GetByID(_ context.Context, id int64) (*domain.Event, error) {
	e, ok := r.events[id]
	if !ok {
		return nil, domain.ErrEventNotFound
	}
	copied := *e
	return &copied, nil
}

func (r *stubServerEventRepo) List(_ context.Context, filter usecase.EventListFilter) ([]*domain.Event, int64, error) {
	out := make([]*domain.Event, 0)
	for _, e := range r.events {
		if filter.Status != "" && e.Status != filter.Status {
			continue
		}
		copied := *e
		out = append(out, &copied)
	}
	return out, int64(len(out)), nil
}

func (r *stubServerEventRepo) Update(_ context.Context, event *domain.Event) error {
	if _, ok := r.events[event.ID]; !ok {
		return domain.ErrEventNotFound
	}
	copied := *event
	r.events[event.ID] = &copied
	return nil
}

func TestNewServerEventRoutesRBAC(t *testing.T) {
	cfg := &config.Config{
		AppEnv:          "test",
		Port:            "8080",
		ReadTimeout:     5 * time.Second,
		WriteTimeout:    5 * time.Second,
		IdleTimeout:     10 * time.Second,
		ShutdownTimeout: 5 * time.Second,
	}

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))

	tm := security.NewJWTManager("test-secret-key-at-least-32-chars", time.Hour)
	eventHdl := handler.NewEventHandler(usecase.NewEventUseCase(newStubServerEventRepo()))

	srv := NewServer(cfg, logger, &Dependencies{
		DB:           &mockPinger{},
		TokenManager: tm,
		EventHandler: eventHdl,
	})

	customerToken, err := tm.GenerateToken(&domain.User{ID: 10, Email: "cust@ticketflow.dev", Role: domain.RoleCustomer})
	if err != nil {
		t.Fatalf("failed to generate customer token: %v", err)
	}
	adminToken, err := tm.GenerateToken(&domain.User{ID: 1, Email: "admin@ticketflow.dev", Role: domain.RoleAdmin})
	if err != nil {
		t.Fatalf("failed to generate admin token: %v", err)
	}

	createBody := `{
		"name": "TicketFlow Summit",
		"city": "TP.HCM",
		"venue": "GEM Center",
		"price": 300000,
		"total_quantity": 50,
		"status": "PUBLISHED",
		"start_time": "2026-12-20T19:00:00Z",
		"end_time": "2026-12-20T22:00:00Z"
	}`

	t.Run("public GET /api/v1/events returns 200 without token", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/events", nil)
		srv.Engine().ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", w.Code)
		}
	})

	t.Run("POST /api/v1/events rejects missing token with 401", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/events", bytes.NewBufferString(createBody))
		req.Header.Set("Content-Type", "application/json")
		srv.Engine().ServeHTTP(w, req)

		if w.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 Unauthorized, got %d", w.Code)
		}
	})

	t.Run("POST /api/v1/events rejects CUSTOMER role with 403", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/events", bytes.NewBufferString(createBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+customerToken)
		srv.Engine().ServeHTTP(w, req)

		if w.Code != http.StatusForbidden {
			t.Fatalf("expected 403 Forbidden, got %d (%s)", w.Code, w.Body.String())
		}
	})

	t.Run("POST /api/v1/events allows ADMIN role and returns 201", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/events", bytes.NewBufferString(createBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+adminToken)
		srv.Engine().ServeHTTP(w, req)

		if w.Code != http.StatusCreated {
			t.Fatalf("expected 201 Created, got %d (%s)", w.Code, w.Body.String())
		}
	})

	t.Run("PATCH /api/v1/events/1 rejects CUSTOMER with 403 and allows ADMIN with 200", func(t *testing.T) {
		wCust := httptest.NewRecorder()
		reqCust, _ := http.NewRequest(http.MethodPatch, "/api/v1/events/1", bytes.NewBufferString(`{"price":350000}`))
		reqCust.Header.Set("Content-Type", "application/json")
		reqCust.Header.Set("Authorization", "Bearer "+customerToken)
		srv.Engine().ServeHTTP(wCust, reqCust)
		if wCust.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for CUSTOMER, got %d", wCust.Code)
		}

		wAdmin := httptest.NewRecorder()
		reqAdmin, _ := http.NewRequest(http.MethodPatch, "/api/v1/events/1", bytes.NewBufferString(`{"price":350000}`))
		reqAdmin.Header.Set("Content-Type", "application/json")
		reqAdmin.Header.Set("Authorization", "Bearer "+adminToken)
		srv.Engine().ServeHTTP(wAdmin, reqAdmin)
		if wAdmin.Code != http.StatusOK {
			t.Fatalf("expected 200 for ADMIN, got %d (%s)", wAdmin.Code, wAdmin.Body.String())
		}
	})
}
