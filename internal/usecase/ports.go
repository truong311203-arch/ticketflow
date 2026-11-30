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

// EventListFilter defines query criteria and pagination for listing events.
type EventListFilter struct {
	Status domain.EventStatus
	City   string
	Page   int
	Limit  int
}

// EventRepository defines the persistence port for event data.
// TODO (Step 2B): Kiểm tra lại chữ ký các method dưới đây xem có cần bổ sung filter/field nào không trước khi code Postgres Repo.
type EventRepository interface {
	Create(ctx context.Context, event *domain.Event) error
	GetByID(ctx context.Context, id int64) (*domain.Event, error)
	List(ctx context.Context, filter EventListFilter) ([]*domain.Event, int64, error)
	Update(ctx context.Context, event *domain.Event) error
}
