package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/ticketflow/ticketflow/internal/domain"
	"github.com/ticketflow/ticketflow/internal/usecase"
)

var _ usecase.EventRepository = (*EventRepo)(nil)

// EventRepo implements usecase.EventRepository using PostgreSQL.
type EventRepo struct {
	db *DB
}

// NewEventRepo creates a new PostgreSQL EventRepo.
func NewEventRepo(db *DB) *EventRepo {
	return &EventRepo{db: db}
}

const eventSelectColumns = `
	id, name, description, city, venue, price, total_quantity, available_quantity,
	status, start_time, end_time, created_by, created_at, updated_at
`

func scanEvent(row pgx.Row) (*domain.Event, error) {
	var e domain.Event
	err := row.Scan(
		&e.ID,
		&e.Name,
		&e.Description,
		&e.City,
		&e.Venue,
		&e.Price,
		&e.TotalQuantity,
		&e.AvailableQuantity,
		&e.Status,
		&e.StartTime,
		&e.EndTime,
		&e.CreatedBy,
		&e.CreatedAt,
		&e.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func mapEventConstraintErr(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && (pgErr.Code == "23514" || pgErr.Code == "23503") {
		return fmt.Errorf("%w: %s", domain.ErrInvalidInput, pgErr.Message)
	}
	return nil
}

// Create inserts a new event and populates generated ID and timestamps.
func (r *EventRepo) Create(ctx context.Context, event *domain.Event) error {
	const query = `
		INSERT INTO core.events (name, description, city, venue, price, total_quantity, available_quantity, status, start_time, end_time, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(
		ctx,
		query,
		event.Name,
		event.Description,
		event.City,
		event.Venue,
		event.Price,
		event.TotalQuantity,
		event.AvailableQuantity,
		event.Status,
		event.StartTime,
		event.EndTime,
		event.CreatedBy,
	).Scan(&event.ID, &event.CreatedAt, &event.UpdatedAt)
	if err != nil {
		if mapped := mapEventConstraintErr(err); mapped != nil {
			return mapped
		}
		return fmt.Errorf("create event: %w", err)
	}
	return nil
}

// GetByID retrieves a single event by its ID.
func (r *EventRepo) GetByID(ctx context.Context, id int64) (*domain.Event, error) {
	query := `SELECT ` + eventSelectColumns + ` FROM core.events WHERE id = $1`
	event, err := scanEvent(r.db.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrEventNotFound
		}
		return nil, fmt.Errorf("get event: %w", err)
	}
	return event, nil
}

// List returns paginated events matching filter criteria and the total matching row count.
func (r *EventRepo) List(ctx context.Context, filter usecase.EventListFilter) ([]*domain.Event, int64, error) {
	page := filter.Page
	if page <= 0 {
		page = 1
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 10
	}
	offset := (page - 1) * limit

	status := string(filter.Status)
	city := strings.TrimSpace(filter.City)

	const countQuery = `
		SELECT COUNT(*)
		FROM core.events
		WHERE ($1 = '' OR status = $1)
		  AND ($2 = '' OR city ILIKE '%' || $2 || '%')
	`
	var total int64
	if err := r.db.QueryRow(ctx, countQuery, status, city).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count events: %w", err)
	}

	listQuery := `SELECT ` + eventSelectColumns + `
		FROM core.events
		WHERE ($1 = '' OR status = $1)
		  AND ($2 = '' OR city ILIKE '%' || $2 || '%')
		ORDER BY start_time ASC
		LIMIT $3 OFFSET $4
	`
	rows, err := r.db.Query(ctx, listQuery, status, city, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list events: %w", err)
	}
	defer rows.Close()

	events := make([]*domain.Event, 0)
	for rows.Next() {
		event, err := scanEvent(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan event: %w", err)
		}
		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate events: %w", err)
	}

	return events, total, nil
}

// Update updates mutable fields of an existing event.
func (r *EventRepo) Update(ctx context.Context, event *domain.Event) error {
	const query = `
		UPDATE core.events
		SET name = $1, description = $2, city = $3, venue = $4, price = $5,
		    total_quantity = $6, available_quantity = $7, status = $8,
		    start_time = $9, end_time = $10, updated_at = NOW()
		WHERE id = $11
		RETURNING updated_at
	`
	err := r.db.QueryRow(
		ctx,
		query,
		event.Name,
		event.Description,
		event.City,
		event.Venue,
		event.Price,
		event.TotalQuantity,
		event.AvailableQuantity,
		event.Status,
		event.StartTime,
		event.EndTime,
		event.ID,
	).Scan(&event.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrEventNotFound
		}
		if mapped := mapEventConstraintErr(err); mapped != nil {
			return mapped
		}
		return fmt.Errorf("update event: %w", err)
	}
	return nil
}
