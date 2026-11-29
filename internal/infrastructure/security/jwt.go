package security

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/ticketflow/ticketflow/internal/domain"
	"github.com/ticketflow/ticketflow/internal/usecase"
)

var _ usecase.TokenManager = (*JWTManager)(nil)

// JWTManager implements usecase.TokenManager using HMAC-SHA256 JWTs.
type JWTManager struct {
	secretKey []byte
	ttl       time.Duration
}

type customClaims struct {
	UserID int64       `json:"user_id"`
	Email  string      `json:"email"`
	Role   domain.Role `json:"role"`
	jwt.RegisteredClaims
}

// NewJWTManager creates a new JWTManager.
func NewJWTManager(secretKey string, ttl time.Duration) *JWTManager {
	return &JWTManager{
		secretKey: []byte(secretKey),
		ttl:       ttl,
	}
}

// GenerateToken signs and returns a JWT for the given user.
func (m *JWTManager) GenerateToken(user *domain.User) (string, error) {
	claims := customClaims{
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "ticketflow.api",
			Subject:   fmt.Sprintf("user:%d", user.ID),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(m.ttl)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(m.secretKey)
}

// VerifyToken validates a JWT string and extracts its claims.
func (m *JWTManager) VerifyToken(tokenString string) (*usecase.TokenClaims, error) {
	// TODO (Step 2C - JWT Verify):
	// 1. Parse token bằng jwt.ParseWithClaims(tokenString, &customClaims{}, keyFunc).
	// 2. CẢM BẪY BẢO MẬT: Trong keyFunc, BẮT BUỘC kiểm tra thuật toán ký phải là HMAC (*jwt.SigningMethodHMAC),
	//    nếu không kẻ xấu có thể đổi header sang "alg": "none" để vượt mặt!
	// 3. Kiểm tra token.Valid và ép kiểu claims:
	//    - Nếu lỗi hết hạn (errors.Is(err, jwt.ErrTokenExpired)) -> trả domain.ErrTokenExpired.
	//    - Các lỗi khác -> trả domain.ErrInvalidToken.
	// 4. Trả về &usecase.TokenClaims{UserID: ..., Email: ..., Role: ...}, nil.
	parsedToken, err := jwt.ParseWithClaims(tokenString, &customClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			// KHÔNG PHẢI HMAC → kẻ xấu sửa header "alg": "none" → vượt mặt kiểm tra token.Valid
			return nil, fmt.Errorf("invalid token signing method")
		}
		return m.secretKey, nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, domain.ErrTokenExpired
		}
		return nil, domain.ErrInvalidToken
	}

	if claims, ok := parsedToken.Claims.(*customClaims); ok && parsedToken.Valid {
		return &usecase.TokenClaims{
			UserID: claims.UserID,
			Email:  claims.Email,
			Role:   claims.Role,
		}, nil
	}

	return nil, domain.ErrInvalidToken
}
