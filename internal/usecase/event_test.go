package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ticketflow/ticketflow/internal/domain"
)

type mockEventRepo struct {
	events     map[int64]*domain.Event
	nextID     int64
	lastFilter EventListFilter
	listTotal  *int64
	createErr  error
	getErr     error
	listErr    error
	updateErr  error
}

func newMockEventRepo() *mockEventRepo {
	return &mockEventRepo{
		events: make(map[int64]*domain.Event),
		nextID: 1,
	}
}

func (m *mockEventRepo) Create(_ context.Context, event *domain.Event) error {
	if m.createErr != nil {
		return m.createErr
	}
	event.ID = m.nextID
	m.nextID++
	copied := *event
	m.events[event.ID] = &copied
	return nil
}

func (m *mockEventRepo) GetByID(_ context.Context, id int64) (*domain.Event, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	event, exists := m.events[id]
	if !exists {
		return nil, domain.ErrEventNotFound
	}
	copied := *event
	return &copied, nil
}

func (m *mockEventRepo) List(_ context.Context, filter EventListFilter) ([]*domain.Event, int64, error) {
	m.lastFilter = filter
	if m.listErr != nil {
		return nil, 0, m.listErr
	}
	var matched []*domain.Event
	for _, e := range m.events {
		if filter.Status != "" && e.Status != filter.Status {
			continue
		}
		copied := *e
		matched = append(matched, &copied)
	}
	total := int64(len(matched))
	if m.listTotal != nil {
		total = *m.listTotal
	}
	return matched, total, nil
}

func (m *mockEventRepo) Update(_ context.Context, event *domain.Event) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	if _, exists := m.events[event.ID]; !exists {
		return domain.ErrEventNotFound
	}
	copied := *event
	m.events[event.ID] = &copied
	return nil
}

func validCreateEventInput() CreateEventInput {
	start := time.Date(2026, 12, 20, 19, 30, 0, 0, time.UTC)
	return CreateEventInput{
		Name:          "  TicketFlow Live Concert  ",
		Description:   "  Annual music night  ",
		City:          "  TP.HCM  ",
		Venue:         "  Phu Tho Stadium  ",
		Price:         500000,
		TotalQuantity: 100,
		StartTime:     start,
		EndTime:       start.Add(3 * time.Hour),
		CreatedBy:     7,
	}
}

func TestEventUseCase_Create(t *testing.T) {
	t.Run("success trims whitespace, preserves case, defaults status to DRAFT", func(t *testing.T) {
		repo := newMockEventRepo()
		uc := NewEventUseCase(repo)

		got, err := uc.Create(context.Background(), validCreateEventInput())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if got.ID != 1 {
			t.Errorf("expected ID 1, got %d", got.ID)
		}
		if got.Name != "TicketFlow Live Concert" {
			t.Errorf("expected preserved casing, got %q", got.Name)
		}
		if got.City != "TP.HCM" || got.Venue != "Phu Tho Stadium" {
			t.Errorf("unexpected trimmed location: city=%q venue=%q", got.City, got.Venue)
		}
		if got.Status != domain.EventStatusDraft {
			t.Errorf("expected default status DRAFT, got %q", got.Status)
		}
		if got.AvailableQuantity != 100 || got.TotalQuantity != 100 {
			t.Errorf("expected available=total=100, got %d/%d", got.AvailableQuantity, got.TotalQuantity)
		}
		if got.CreatedBy != 7 {
			t.Errorf("expected CreatedBy 7, got %d", got.CreatedBy)
		}
	})

	validationCases := []struct {
		name    string
		mutate  func(*CreateEventInput)
		wantErr error
	}{
		{
			name:    "missing CreatedBy",
			mutate:  func(in *CreateEventInput) { in.CreatedBy = 0 },
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:    "empty name",
			mutate:  func(in *CreateEventInput) { in.Name = "   " },
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:    "negative price",
			mutate:  func(in *CreateEventInput) { in.Price = -1 },
			wantErr: domain.ErrInvalidEventPrice,
		},
		{
			name:    "zero quantity",
			mutate:  func(in *CreateEventInput) { in.TotalQuantity = 0 },
			wantErr: domain.ErrInvalidEventQuantity,
		},
		{
			name:    "end time equals start time",
			mutate:  func(in *CreateEventInput) { in.EndTime = in.StartTime },
			wantErr: domain.ErrInvalidEventTime,
		},
		{
			name:    "invalid status",
			mutate:  func(in *CreateEventInput) { in.Status = domain.EventStatus("UNKNOWN") },
			wantErr: domain.ErrInvalidEventStatus,
		},
	}

	for _, tc := range validationCases {
		t.Run(tc.name, func(t *testing.T) {
			uc := NewEventUseCase(newMockEventRepo())
			in := validCreateEventInput()
			tc.mutate(&in)

			_, err := uc.Create(context.Background(), in)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected %v, got %v", tc.wantErr, err)
			}
		})
	}

	t.Run("propagates repository error", func(t *testing.T) {
		repo := newMockEventRepo()
		repo.createErr = errors.New("db insert failed")
		uc := NewEventUseCase(repo)

		_, err := uc.Create(context.Background(), validCreateEventInput())
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	})
}

func TestEventUseCase_GetByID(t *testing.T) {
	t.Run("rejects non-positive ID", func(t *testing.T) {
		uc := NewEventUseCase(newMockEventRepo())

		_, err := uc.GetByID(context.Background(), 0)
		if !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("expected ErrInvalidInput, got %v", err)
		}
	})

	t.Run("returns ErrEventNotFound when missing", func(t *testing.T) {
		uc := NewEventUseCase(newMockEventRepo())

		_, err := uc.GetByID(context.Background(), 99)
		if !errors.Is(err, domain.ErrEventNotFound) {
			t.Fatalf("expected ErrEventNotFound, got %v", err)
		}
	})

	t.Run("returns event when present", func(t *testing.T) {
		repo := newMockEventRepo()
		uc := NewEventUseCase(repo)
		created, err := uc.Create(context.Background(), validCreateEventInput())
		if err != nil {
			t.Fatalf("setup create failed: %v", err)
		}

		got, err := uc.GetByID(context.Background(), created.ID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.ID != created.ID || got.Name != created.Name {
			t.Errorf("unexpected event: %+v", got)
		}
	})
}

func TestEventUseCase_List(t *testing.T) {
	t.Run("normalizes defaults and computes TotalPages", func(t *testing.T) {
		repo := newMockEventRepo()
		total := int64(25)
		repo.listTotal = &total
		uc := NewEventUseCase(repo)

		res, err := uc.List(context.Background(), ListEventsInput{
			City:  "  Ha Noi  ",
			Page:  0,
			Limit: 0,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if repo.lastFilter.Status != domain.EventStatusPublished {
			t.Errorf("expected status filter PUBLISHED, got %q", repo.lastFilter.Status)
		}
		if repo.lastFilter.City != "Ha Noi" {
			t.Errorf("expected trimmed city 'Ha Noi', got %q", repo.lastFilter.City)
		}
		if res.Page != 1 || res.Limit != 10 {
			t.Errorf("expected normalized page=1 limit=10, got page=%d limit=%d", res.Page, res.Limit)
		}
		if res.TotalPages != 3 {
			t.Errorf("expected TotalPages=3 for 25/10, got %d", res.TotalPages)
		}
	})

	t.Run("caps limit at 100 and propagates repo error", func(t *testing.T) {
		repo := newMockEventRepo()
		repo.listErr = errors.New("query timeout")
		uc := NewEventUseCase(repo)

		_, err := uc.List(context.Background(), ListEventsInput{Page: 2, Limit: 500})
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if repo.lastFilter.Limit != 100 {
			t.Errorf("expected limit capped at 100, got %d", repo.lastFilter.Limit)
		}
	})
}

func TestEventUseCase_Update(t *testing.T) {
	seedEventWithSold := func(total, available int) (*mockEventRepo, *EventUseCase, *domain.Event) {
		repo := newMockEventRepo()
		start := time.Date(2026, 12, 20, 19, 30, 0, 0, time.UTC)
		seeded := &domain.Event{
			ID:                1,
			Name:              "Original Event",
			Description:       "Original Desc",
			City:              "TP.HCM",
			Venue:             "Arena",
			Price:             200000,
			TotalQuantity:     total,
			AvailableQuantity: available,
			Status:            domain.EventStatusDraft,
			StartTime:         start,
			EndTime:           start.Add(2 * time.Hour),
			CreatedBy:         1,
		}
		repo.events[1] = seeded
		repo.nextID = 2
		return repo, NewEventUseCase(repo), seeded
	}

	t.Run("partial update adjusts AvailableQuantity when TotalQuantity increases", func(t *testing.T) {
		_, uc, _ := seedEventWithSold(100, 70) // 30 tickets sold
		newTotal := 120
		newStatus := domain.EventStatusPublished
		newName := "  Updated Concert  "

		updated, err := uc.Update(context.Background(), UpdateEventInput{
			ID:            1,
			Name:          &newName,
			TotalQuantity: &newTotal,
			Status:        &newStatus,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if updated.Name != "Updated Concert" {
			t.Errorf("expected trimmed name 'Updated Concert', got %q", updated.Name)
		}
		if updated.TotalQuantity != 120 || updated.AvailableQuantity != 90 {
			t.Errorf("expected total=120 available=90 (30 sold), got %d/%d", updated.TotalQuantity, updated.AvailableQuantity)
		}
		if updated.Status != domain.EventStatusPublished {
			t.Errorf("expected status PUBLISHED, got %q", updated.Status)
		}
		if updated.Venue != "Arena" {
			t.Errorf("expected untouched venue 'Arena', got %q", updated.Venue)
		}
	})

	t.Run("rejects reducing TotalQuantity below sold tickets", func(t *testing.T) {
		_, uc, _ := seedEventWithSold(100, 70) // 30 tickets sold
		badTotal := 20

		_, err := uc.Update(context.Background(), UpdateEventInput{
			ID:            1,
			TotalQuantity: &badTotal,
		})
		if !errors.Is(err, domain.ErrInvalidEventQuantity) {
			t.Fatalf("expected ErrInvalidEventQuantity, got %v", err)
		}
	})

	t.Run("rejects invalid updates", func(t *testing.T) {
		badName := "   "
		badPrice := int64(-50)
		badStatus := domain.EventStatus("INVALID")

		cases := []struct {
			name    string
			in      UpdateEventInput
			wantErr error
		}{
			{
				name:    "non-positive ID",
				in:      UpdateEventInput{ID: 0},
				wantErr: domain.ErrInvalidInput,
			},
			{
				name:    "not found",
				in:      UpdateEventInput{ID: 999},
				wantErr: domain.ErrEventNotFound,
			},
			{
				name:    "blank name",
				in:      UpdateEventInput{ID: 1, Name: &badName},
				wantErr: domain.ErrInvalidInput,
			},
			{
				name:    "negative price",
				in:      UpdateEventInput{ID: 1, Price: &badPrice},
				wantErr: domain.ErrInvalidEventPrice,
			},
			{
				name:    "invalid status",
				in:      UpdateEventInput{ID: 1, Status: &badStatus},
				wantErr: domain.ErrInvalidEventStatus,
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				_, uc, _ := seedEventWithSold(100, 70)
				_, err := uc.Update(context.Background(), tc.in)
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected %v, got %v", tc.wantErr, err)
				}
			})
		}
	})
}
