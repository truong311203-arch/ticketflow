package middleware

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/ticketflow/ticketflow/internal/domain"
	"github.com/ticketflow/ticketflow/internal/usecase"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestStructuredLogger(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))

	r := gin.New()
	r.Use(StructuredLogger(logger))
	r.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/ping", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	logOutput := buf.String()
	if !bytes.Contains([]byte(logOutput), []byte("HTTP request")) {
		t.Errorf("expected log output to contain 'HTTP request', got: %s", logOutput)
	}
	if !bytes.Contains([]byte(logOutput), []byte("/ping")) {
		t.Errorf("expected log output to contain '/ping', got: %s", logOutput)
	}
}

func TestRecovery(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))

	r := gin.New()
	r.Use(Recovery(logger))
	r.GET("/panic", func(c *gin.Context) {
		panic("unexpected runtime error")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/panic", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500 on panic, got %d", w.Code)
	}

	logOutput := buf.String()
	if !bytes.Contains([]byte(logOutput), []byte("Panic recovered")) {
		t.Errorf("expected log output to contain 'Panic recovered', got: %s", logOutput)
	}
}

func TestCORS(t *testing.T) {
	allowedOrigins := []string{"http://localhost:5173"}

	t.Run("sets CORS headers for allowed origin", func(t *testing.T) {
		r := gin.New()
		r.Use(CORS(allowedOrigins))
		r.GET("/events", func(c *gin.Context) {
			c.Status(http.StatusOK)
		})

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/events", nil)
		req.Header.Set("Origin", "http://localhost:5173")
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", w.Code)
		}
		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
			t.Errorf("expected Allow-Origin 'http://localhost:5173', got %q", got)
		}
		if got := w.Header().Get("Vary"); got != "Origin" {
			t.Errorf("expected Vary 'Origin', got %q", got)
		}
	})

	t.Run("omits Allow-Origin for disallowed origin", func(t *testing.T) {
		r := gin.New()
		r.Use(CORS(allowedOrigins))
		r.GET("/events", func(c *gin.Context) {
			c.Status(http.StatusOK)
		})

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/events", nil)
		req.Header.Set("Origin", "https://evil.example.com")
		r.ServeHTTP(w, req)

		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Errorf("expected empty Allow-Origin for disallowed origin, got %q", got)
		}
	})

	t.Run("handles OPTIONS preflight with 204 and aborts chain", func(t *testing.T) {
		handlerCalled := false
		r := gin.New()
		r.Use(CORS(allowedOrigins))
		r.OPTIONS("/events", func(c *gin.Context) {
			handlerCalled = true
		})

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodOptions, "/events", nil)
		req.Header.Set("Origin", "http://localhost:5173")
		r.ServeHTTP(w, req)

		if w.Code != http.StatusNoContent {
			t.Fatalf("expected 204 No Content, got %d", w.Code)
		}
		if handlerCalled {
			t.Error("expected preflight request to abort before downstream handler")
		}
		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
			t.Errorf("expected Allow-Origin 'http://localhost:5173', got %q", got)
		}
	})
}

type stubTokenManager struct {
	claims *usecase.TokenClaims
	err    error
}

func (s *stubTokenManager) GenerateToken(_ *domain.User) (string, error) {
	return "", domain.ErrNotImplemented
}

func (s *stubTokenManager) VerifyToken(_ string) (*usecase.TokenClaims, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.claims, nil
}

func TestAuthenticate(t *testing.T) {
	tests := []struct {
		name       string
		authHeader string
		tm         *stubTokenManager
		wantStatus int
		wantNext   bool
	}{
		{
			name:       "missing authorization header returns 401",
			authHeader: "",
			tm:         &stubTokenManager{},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "invalid format without Bearer prefix returns 401",
			authHeader: "Basic abc123",
			tm:         &stubTokenManager{},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "empty Bearer token returns 401",
			authHeader: "Bearer   ",
			tm:         &stubTokenManager{},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "expired or invalid token returns 401",
			authHeader: "Bearer bad.token",
			tm:         &stubTokenManager{err: domain.ErrInvalidToken},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "valid token sets user context and calls next",
			authHeader: "Bearer valid.jwt.token",
			tm: &stubTokenManager{
				claims: &usecase.TokenClaims{UserID: 7, Role: domain.RoleCustomer},
			},
			wantStatus: http.StatusOK,
			wantNext:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			nextCalled := false
			var gotID any
			var gotRole any

			r := gin.New()
			r.GET("/protected", Authenticate(tc.tm), func(c *gin.Context) {
				nextCalled = true
				gotID, _ = c.Get(ContextUserIDKey)
				gotRole, _ = c.Get(ContextUserRoleKey)
				c.Status(http.StatusOK)
			})

			w := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodGet, "/protected", nil)
			if tc.authHeader != "" {
				req.Header.Set("Authorization", tc.authHeader)
			}
			r.ServeHTTP(w, req)

			if w.Code != tc.wantStatus {
				t.Fatalf("expected status %d, got %d (%s)", tc.wantStatus, w.Code, w.Body.String())
			}
			if nextCalled != tc.wantNext {
				t.Fatalf("expected nextCalled=%v, got %v", tc.wantNext, nextCalled)
			}
			if tc.wantNext {
				if gotID != int64(7) {
					t.Errorf("expected context %s=7, got %v", ContextUserIDKey, gotID)
				}
				if gotRole != domain.RoleCustomer {
					t.Errorf("expected context %s=%q, got %v", ContextUserRoleKey, domain.RoleCustomer, gotRole)
				}
			}
		})
	}
}

func TestRequireRole(t *testing.T) {
	tests := []struct {
		name       string
		setupCtx   func(c *gin.Context)
		allowed    []domain.Role
		wantStatus int
		wantNext   bool
	}{
		{
			name:       "missing role in context returns 401",
			setupCtx:   nil,
			allowed:    []domain.Role{domain.RoleAdmin},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name: "invalid role type in context returns 401",
			setupCtx: func(c *gin.Context) {
				c.Set(ContextUserRoleKey, "ADMIN")
			},
			allowed:    []domain.Role{domain.RoleAdmin},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name: "disallowed role returns 403",
			setupCtx: func(c *gin.Context) {
				c.Set(ContextUserRoleKey, domain.RoleCustomer)
			},
			allowed:    []domain.Role{domain.RoleAdmin},
			wantStatus: http.StatusForbidden,
		},
		{
			name: "allowed role calls next",
			setupCtx: func(c *gin.Context) {
				c.Set(ContextUserRoleKey, domain.RoleAdmin)
			},
			allowed:    []domain.Role{domain.RoleAdmin},
			wantStatus: http.StatusOK,
			wantNext:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			nextCalled := false
			r := gin.New()
			if tc.setupCtx != nil {
				r.Use(func(c *gin.Context) {
					tc.setupCtx(c)
					c.Next()
				})
			}
			r.GET("/admin", RequireRole(tc.allowed...), func(c *gin.Context) {
				nextCalled = true
				c.Status(http.StatusOK)
			})

			w := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodGet, "/admin", nil)
			r.ServeHTTP(w, req)

			if w.Code != tc.wantStatus {
				t.Fatalf("expected status %d, got %d (%s)", tc.wantStatus, w.Code, w.Body.String())
			}
			if nextCalled != tc.wantNext {
				t.Fatalf("expected nextCalled=%v, got %v", tc.wantNext, nextCalled)
			}
		})
	}
}
