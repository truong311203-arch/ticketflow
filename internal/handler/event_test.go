package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ticketflow/ticketflow/internal/domain"
	"github.com/ticketflow/ticketflow/internal/middleware"
	"github.com/ticketflow/ticketflow/internal/usecase"
)

type stubEventRepo struct {
	events     map[int64]*domain.Event
	nextID     int64
	lastFilter usecase.EventListFilter
	createErr  error
	getErr     error
	listErr    error
	updateErr  error
}

func newStubEventRepo() *stubEventRepo {
	return &stubEventRepo{
		events: make(map[int64]*domain.Event),
		nextID: 1,
	}
}

func (r *stubEventRepo) Create(_ context.Context, event *domain.Event) error {
	if r.createErr != nil {
		return r.createErr
	}
	event.ID = r.nextID
	r.nextID++
	now := time.Now().UTC()
	event.CreatedAt = now
	event.UpdatedAt = now
	copied := *event
	r.events[event.ID] = &copied
	return nil
}

func (r *stubEventRepo) GetByID(_ context.Context, id int64) (*domain.Event, error) {
	if r.getErr != nil {
		return nil, r.getErr
	}
	e, exists := r.events[id]
	if !exists {
		return nil, domain.ErrEventNotFound
	}
	copied := *e
	return &copied, nil
}

func (r *stubEventRepo) List(_ context.Context, filter usecase.EventListFilter) ([]*domain.Event, int64, error) {
	r.lastFilter = filter
	if r.listErr != nil {
		return nil, 0, r.listErr
	}
	items := make([]*domain.Event, 0)
	for _, e := range r.events {
		if filter.Status != "" && e.Status != filter.Status {
			continue
		}
		copied := *e
		items = append(items, &copied)
	}
	return items, int64(len(items)), nil
}

func (r *stubEventRepo) Update(_ context.Context, event *domain.Event) error {
	if r.updateErr != nil {
		return r.updateErr
	}
	if _, exists := r.events[event.ID]; !exists {
		return domain.ErrEventNotFound
	}
	event.UpdatedAt = time.Now().UTC()
	copied := *event
	r.events[event.ID] = &copied
	return nil
}

func newTestEventRouter(repo *stubEventRepo, withAdminCtx bool) *gin.Engine {
	uc := usecase.NewEventUseCase(repo)
	h := NewEventHandler(uc)

	r := gin.New()
	if withAdminCtx {
		r.Use(func(c *gin.Context) {
			c.Set(middleware.ContextUserIDKey, int64(99))
			c.Set(middleware.ContextUserRoleKey, domain.RoleAdmin)
			c.Next()
		})
	}
	r.GET("/api/v1/events", h.List)
	r.GET("/api/v1/events/:id", h.GetByID)
	r.POST("/api/v1/events", h.Create)
	r.PATCH("/api/v1/events/:id", h.Update)
	return r
}

func TestEventHandler_Create(t *testing.T) {
	validPayload := `{
		"name": "TicketFlow Concert",
		"city": "TP.HCM",
		"venue": "Phu Tho",
		"price": 0,
		"total_quantity": 200,
		"start_time": "2026-12-20T19:00:00Z",
		"end_time": "2026-12-20T22:00:00Z"
	}`

	t.Run("creates free event with 201 and snake_case JSON", func(t *testing.T) {
		r := newTestEventRouter(newStubEventRepo(), true)
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/events", bytes.NewBufferString(validPayload))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		if w.Code != http.StatusCreated {
			t.Fatalf("expected 201 Created, got %d (%s)", w.Code, w.Body.String())
		}

		var res eventResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}
		if res.ID != 1 || res.CreatedBy != 99 || res.AvailableQuantity != 200 || res.Status != domain.EventStatusDraft {
			t.Errorf("unexpected response payload: %+v", res)
		}
	})

	t.Run("missing user_id in context returns 401", func(t *testing.T) {
		r := newTestEventRouter(newStubEventRepo(), false)
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/events", bytes.NewBufferString(validPayload))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		if w.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 Unauthorized, got %d", w.Code)
		}
	})

	t.Run("invalid time returns 400", func(t *testing.T) {
		badTimePayload := `{
			"name": "Concert",
			"city": "HCM",
			"venue": "Arena",
			"price": 100000,
			"total_quantity": 10,
			"start_time": "2026-12-20T22:00:00Z",
			"end_time": "2026-12-20T19:00:00Z"
		}`
		r := newTestEventRouter(newStubEventRepo(), true)
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/events", bytes.NewBufferString(badTimePayload))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 Bad Request, got %d", w.Code)
		}
	})

	t.Run("unexpected DB error returns 500", func(t *testing.T) {
		repo := newStubEventRepo()
		repo.createErr = errors.New("db down")
		r := newTestEventRouter(repo, true)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/events", bytes.NewBufferString(validPayload))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		if w.Code != http.StatusInternalServerError {
			t.Fatalf("expected 500 Internal Server Error, got %d", w.Code)
		}
	})
}

func TestEventHandler_ListAndGetByID(t *testing.T) {
	t.Run("List binds query tags and returns 200", func(t *testing.T) {
		repo := newStubEventRepo()
		start := time.Date(2026, 12, 20, 19, 0, 0, 0, time.UTC)
		_ = repo.Create(context.Background(), &domain.Event{
			Name:              "Live Concert",
			City:              "TP.HCM",
			Venue:             "Arena",
			Price:             500000,
			TotalQuantity:     100,
			AvailableQuantity: 100,
			Status:            domain.EventStatusPublished,
			StartTime:         start,
			EndTime:           start.Add(2 * time.Hour),
			CreatedBy:         1,
		})
		r := newTestEventRouter(repo, false)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/events?page=2&limit=5&city=HCM", nil)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d (%s)", w.Code, w.Body.String())
		}
		if repo.lastFilter.Page != 2 || repo.lastFilter.Limit != 5 || repo.lastFilter.City != "HCM" {
			t.Errorf("query params were not bound properly: %+v", repo.lastFilter)
		}

		var res listEventsResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Fatalf("failed to decode list response: %v", err)
		}
		if len(res.Events) != 1 || res.Total != 1 {
			t.Errorf("unexpected list response: %+v", res)
		}
	})

	t.Run("GetByID invalid id returns 400 and missing returns 404", func(t *testing.T) {
		r := newTestEventRouter(newStubEventRepo(), false)

		wBad := httptest.NewRecorder()
		reqBad, _ := http.NewRequest(http.MethodGet, "/api/v1/events/abc", nil)
		r.ServeHTTP(wBad, reqBad)
		if wBad.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for invalid id, got %d", wBad.Code)
		}

		wNotFound := httptest.NewRecorder()
		reqNF, _ := http.NewRequest(http.MethodGet, "/api/v1/events/999", nil)
		r.ServeHTTP(wNotFound, reqNF)
		if wNotFound.Code != http.StatusNotFound {
			t.Fatalf("expected 404 for missing event, got %d", wNotFound.Code)
		}
	})
}

func TestEventHandler_Update(t *testing.T) {
	t.Run("partial update publishes event and updates price", func(t *testing.T) {
		repo := newStubEventRepo()
		start := time.Date(2026, 12, 20, 19, 0, 0, 0, time.UTC)
		_ = repo.Create(context.Background(), &domain.Event{
			Name:              "Live Concert",
			City:              "TP.HCM",
			Venue:             "Arena",
			Price:             500000,
			TotalQuantity:     100,
			AvailableQuantity: 100,
			Status:            domain.EventStatusDraft,
			StartTime:         start,
			EndTime:           start.Add(2 * time.Hour),
			CreatedBy:         1,
		})
		r := newTestEventRouter(repo, true)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPatch, "/api/v1/events/1", bytes.NewBufferString(`{"status":"PUBLISHED","price":650000}`))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d (%s)", w.Code, w.Body.String())
		}

		var res eventResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Fatalf("failed to decode update response: %v", err)
		}
		if res.Status != domain.EventStatusPublished || res.Price != 650000 || res.Name != "Live Concert" {
			t.Errorf("unexpected updated event: %+v", res)
		}
	})

	t.Run("missing event returns 404", func(t *testing.T) {
		r := newTestEventRouter(newStubEventRepo(), true)
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPatch, "/api/v1/events/999", bytes.NewBufferString(`{"status":"PUBLISHED"}`))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		if w.Code != http.StatusNotFound {
			t.Fatalf("expected 404 Not Found, got %d", w.Code)
		}
	})
}
