package usecase

import (
	"context"
	"math"
	"strings"
	"time"

	"github.com/ticketflow/ticketflow/internal/domain"
)

// CreateEventInput holds validated fields for creating a new event.
type CreateEventInput struct {
	Name          string
	Description   string
	City          string
	Venue         string
	Price         int64
	TotalQuantity int
	Status        domain.EventStatus
	StartTime     time.Time
	EndTime       time.Time
	CreatedBy     int64
}

// ListEventsInput holds pagination and filter options for listing events.
type ListEventsInput struct {
	City  string
	Page  int
	Limit int
}

// ListEventsResult wraps paginated events along with pagination metadata.
type ListEventsResult struct {
	Events     []*domain.Event
	Total      int64
	Page       int
	Limit      int
	TotalPages int
}

// UpdateEventInput holds optional fields for updating an existing event (nil = keep current value).
type UpdateEventInput struct {
	ID            int64
	Name          *string
	Description   *string
	City          *string
	Venue         *string
	Price         *int64
	TotalQuantity *int
	Status        *domain.EventStatus
	StartTime     *time.Time
	EndTime       *time.Time
}

// EventUseCase orchestrates event catalog management and public queries.
type EventUseCase struct {
	eventRepo EventRepository
}

// NewEventUseCase creates a new EventUseCase.
func NewEventUseCase(eventRepo EventRepository) *EventUseCase {
	return &EventUseCase{eventRepo: eventRepo}
}

func validateEvent(event *domain.Event) error {
	if event.Name == "" || event.City == "" || event.Venue == "" {
		return domain.ErrInvalidInput
	}
	if event.Price < 0 {
		return domain.ErrInvalidEventPrice
	}
	if event.TotalQuantity <= 0 || event.AvailableQuantity < 0 || event.AvailableQuantity > event.TotalQuantity {
		return domain.ErrInvalidEventQuantity
	}
	if event.StartTime.IsZero() || event.EndTime.IsZero() || !event.EndTime.After(event.StartTime) {
		return domain.ErrInvalidEventTime
	}
	if !event.Status.IsValid() {
		return domain.ErrInvalidEventStatus
	}
	return nil
}

// Create validates business rules and persists a new event.
func (u *EventUseCase) Create(ctx context.Context, input CreateEventInput) (*domain.Event, error) {
	if input.CreatedBy <= 0 {
		return nil, domain.ErrInvalidInput
	}

	status := input.Status
	if status == "" {
		status = domain.EventStatusDraft
	}

	event := &domain.Event{
		Name:              strings.TrimSpace(input.Name),
		Description:       strings.TrimSpace(input.Description),
		City:              strings.TrimSpace(input.City),
		Venue:             strings.TrimSpace(input.Venue),
		Price:             input.Price,
		TotalQuantity:     input.TotalQuantity,
		AvailableQuantity: input.TotalQuantity,
		Status:            status,
		StartTime:         input.StartTime,
		EndTime:           input.EndTime,
		CreatedBy:         input.CreatedBy,
	}

	if err := validateEvent(event); err != nil {
		return nil, err
	}

	if err := u.eventRepo.Create(ctx, event); err != nil {
		return nil, err
	}

	return event, nil
}

// GetByID retrieves a single event by ID.
func (u *EventUseCase) GetByID(ctx context.Context, id int64) (*domain.Event, error) {
	if id <= 0 {
		return nil, domain.ErrInvalidInput
	}
	return u.eventRepo.GetByID(ctx, id)
}

// List returns paginated published events.
func (u *EventUseCase) List(ctx context.Context, input ListEventsInput) (*ListEventsResult, error) {
	page := input.Page
	if page <= 0 {
		page = 1
	}

	limit := input.Limit
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	city := strings.TrimSpace(input.City)
	events, total, err := u.eventRepo.List(ctx, EventListFilter{
		Status: domain.EventStatusPublished,
		City:   city,
		Page:   page,
		Limit:  limit,
	})
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	return &ListEventsResult{
		Events:     events,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

// Update modifies an existing event's details or status.
func (u *EventUseCase) Update(ctx context.Context, input UpdateEventInput) (*domain.Event, error) {
	if input.ID <= 0 {
		return nil, domain.ErrInvalidInput
	}

	event, err := u.eventRepo.GetByID(ctx, input.ID)
	if err != nil {
		return nil, err
	}

	if input.Name != nil {
		event.Name = strings.TrimSpace(*input.Name)
	}
	if input.Description != nil {
		event.Description = strings.TrimSpace(*input.Description)
	}
	if input.City != nil {
		event.City = strings.TrimSpace(*input.City)
	}
	if input.Venue != nil {
		event.Venue = strings.TrimSpace(*input.Venue)
	}
	if input.Price != nil {
		event.Price = *input.Price
	}
	if input.TotalQuantity != nil {
		sold := event.TotalQuantity - event.AvailableQuantity
		if *input.TotalQuantity <= 0 || *input.TotalQuantity < sold {
			return nil, domain.ErrInvalidEventQuantity
		}
		event.TotalQuantity = *input.TotalQuantity
		event.AvailableQuantity = *input.TotalQuantity - sold
	}
	if input.Status != nil {
		event.Status = *input.Status
	}
	if input.StartTime != nil {
		event.StartTime = *input.StartTime
	}
	if input.EndTime != nil {
		event.EndTime = *input.EndTime
	}

	if err := validateEvent(event); err != nil {
		return nil, err
	}

	if err := u.eventRepo.Update(ctx, event); err != nil {
		return nil, err
	}

	return event, nil
}
