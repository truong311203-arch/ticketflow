package security

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/ticketflow/ticketflow/internal/domain"
)

const testJWTSecret = "test-secret-key-at-least-32-characters-long"

func TestJWTManager_GenerateAndVerify(t *testing.T) {
	mgr := NewJWTManager(testJWTSecret, time.Hour)
	user := &domain.User{
		ID:    42,
		Email: "alice@ticketflow.dev",
		Role:  domain.RoleCustomer,
	}

	tokenStr, err := mgr.GenerateToken(user)
	if err != nil {
		t.Fatalf("expected no error generating token, got %v", err)
	}
	if tokenStr == "" {
		t.Fatal("expected non-empty token string")
	}

	claims, err := mgr.VerifyToken(tokenStr)
	if err != nil {
		t.Fatalf("expected no error verifying token, got %v", err)
	}

	if claims.UserID != user.ID {
		t.Errorf("expected UserID=%d, got %d", user.ID, claims.UserID)
	}
	if claims.Email != user.Email {
		t.Errorf("expected Email=%q, got %q", user.Email, claims.Email)
	}
	if claims.Role != user.Role {
		t.Errorf("expected Role=%q, got %q", user.Role, claims.Role)
	}
}

func TestJWTManager_ExpiredToken(t *testing.T) {
	mgr := NewJWTManager(testJWTSecret, -1*time.Minute)
	user := &domain.User{
		ID:    1,
		Email: "expired@ticketflow.dev",
		Role:  domain.RoleCustomer,
	}

	tokenStr, err := mgr.GenerateToken(user)
	if err != nil {
		t.Fatalf("expected no error generating expired token, got %v", err)
	}

	_, err = mgr.VerifyToken(tokenStr)
	if !errors.Is(err, domain.ErrTokenExpired) {
		t.Errorf("expected domain.ErrTokenExpired, got %v", err)
	}
}

func TestJWTManager_WrongSecret(t *testing.T) {
	issuer := NewJWTManager(testJWTSecret, time.Hour)
	verifier := NewJWTManager("completely-different-secret-key-32-chars", time.Hour)

	tokenStr, err := issuer.GenerateToken(&domain.User{
		ID:    7,
		Email: "bob@ticketflow.dev",
		Role:  domain.RoleAdmin,
	})
	if err != nil {
		t.Fatalf("expected no error generating token, got %v", err)
	}

	_, err = verifier.VerifyToken(tokenStr)
	if !errors.Is(err, domain.ErrInvalidToken) {
		t.Errorf("expected domain.ErrInvalidToken for wrong secret, got %v", err)
	}
}

func TestJWTManager_MalformedToken(t *testing.T) {
	mgr := NewJWTManager(testJWTSecret, time.Hour)

	for _, tc := range []string{"", "not-a-jwt", "a.b"} {
		_, err := mgr.VerifyToken(tc)
		if !errors.Is(err, domain.ErrInvalidToken) {
			t.Errorf("token %q: expected domain.ErrInvalidToken, got %v", tc, err)
		}
	}
}

func TestJWTManager_AlgorithmNoneRejected(t *testing.T) {
	mgr := NewJWTManager(testJWTSecret, time.Hour)

	claims := customClaims{
		UserID: 99,
		Email:  "attacker@ticketflow.dev",
		Role:   domain.RoleAdmin,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	unsignedToken := jwt.NewWithClaims(jwt.SigningMethodNone, claims)
	tokenStr, err := unsignedToken.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("failed to create alg=none token for test: %v", err)
	}

	_, err = mgr.VerifyToken(tokenStr)
	if !errors.Is(err, domain.ErrInvalidToken) {
		t.Errorf("expected domain.ErrInvalidToken for alg=none attack, got %v", err)
	}
}

func TestJWTManager_TamperedPayloadRejected(t *testing.T) {
	mgr := NewJWTManager(testJWTSecret, time.Hour)

	tokenStr, err := mgr.GenerateToken(&domain.User{
		ID:    10,
		Email: "user@ticketflow.dev",
		Role:  domain.RoleCustomer,
	})
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	parts := strings.Split(tokenStr, ".")
	if len(parts) != 3 {
		t.Fatalf("expected 3 JWT parts, got %d", len(parts))
	}

	// Replace payload with escalated ADMIN role while keeping original signature.
	tamperedPayload := base64.RawURLEncoding.EncodeToString([]byte(
		`{"user_id":10,"email":"user@ticketflow.dev","role":"ADMIN"}`,
	))
	tamperedToken := parts[0] + "." + tamperedPayload + "." + parts[2]

	_, err = mgr.VerifyToken(tamperedToken)
	if !errors.Is(err, domain.ErrInvalidToken) {
		t.Errorf("expected domain.ErrInvalidToken for tampered payload, got %v", err)
	}
}
