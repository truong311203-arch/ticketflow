package handler

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ticketflow/ticketflow/internal/domain"
	"github.com/ticketflow/ticketflow/internal/middleware"
	"github.com/ticketflow/ticketflow/internal/usecase"
)

// EventHandler handles HTTP requests for event management and public browsing.
type EventHandler struct {
	eventUseCase *usecase.EventUseCase
}

// NewEventHandler creates a new EventHandler.
func NewEventHandler(eventUseCase *usecase.EventUseCase) *EventHandler {
	return &EventHandler{eventUseCase: eventUseCase}
}

type createEventRequest struct {
	Name          string             `json:"name" binding:"required"`
	Description   string             `json:"description"`
	City          string             `json:"city" binding:"required"`
	Venue         string             `json:"venue" binding:"required"`
	Price         int64              `json:"price" binding:"gte=0"`
	TotalQuantity int                `json:"total_quantity" binding:"gt=0"`
	Status        domain.EventStatus `json:"status"`
	StartTime     time.Time          `json:"start_time" binding:"required"`
	EndTime       time.Time          `json:"end_time" binding:"required"`
}

type listEventsQuery struct {
	City  string `form:"city"`
	Page  int    `form:"page"`
	Limit int    `form:"limit"`
}

type updateEventRequest struct {
	Name          *string             `json:"name"`
	Description   *string             `json:"description"`
	City          *string             `json:"city"`
	Venue         *string             `json:"venue"`
	Price         *int64              `json:"price"`
	TotalQuantity *int                `json:"total_quantity"`
	Status        *domain.EventStatus `json:"status"`
	StartTime     *time.Time          `json:"start_time"`
	EndTime       *time.Time          `json:"end_time"`
}

type eventResponse struct {
	ID                int64              `json:"id"`
	Name              string             `json:"name"`
	Description       string             `json:"description"`
	City              string             `json:"city"`
	Venue             string             `json:"venue"`
	Price             int64              `json:"price"`
	TotalQuantity     int                `json:"total_quantity"`
	AvailableQuantity int                `json:"available_quantity"`
	Status            domain.EventStatus `json:"status"`
	StartTime         time.Time          `json:"start_time"`
	EndTime           time.Time          `json:"end_time"`
	CreatedBy         int64              `json:"created_by"`
	CreatedAt         time.Time          `json:"created_at"`
	UpdatedAt         time.Time          `json:"updated_at"`
}

type listEventsResponse struct {
	Events     []eventResponse `json:"events"`
	Total      int64           `json:"total"`
	Page       int             `json:"page"`
	Limit      int             `json:"limit"`
	TotalPages int             `json:"total_pages"`
}

func toEventResponse(e *domain.Event) eventResponse {
	return eventResponse{
		ID:                e.ID,
		Name:              e.Name,
		Description:       e.Description,
		City:              e.City,
		Venue:             e.Venue,
		Price:             e.Price,
		TotalQuantity:     e.TotalQuantity,
		AvailableQuantity: e.AvailableQuantity,
		Status:            e.Status,
		StartTime:         e.StartTime,
		EndTime:           e.EndTime,
		CreatedBy:         e.CreatedBy,
		CreatedAt:         e.CreatedAt,
		UpdatedAt:         e.UpdatedAt,
	}
}

func parsePositiveIDParam(c *gin.Context, name string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid event id"})
		return 0, false
	}
	return id, true
}

func handleEventError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrEventNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrInvalidInput),
		errors.Is(err, domain.ErrInvalidEventTime),
		errors.Is(err, domain.ErrInvalidEventStatus),
		errors.Is(err, domain.ErrInvalidEventPrice),
		errors.Is(err, domain.ErrInvalidEventQuantity):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}

// Create handles POST /api/v1/events (Admin only).
func (h *EventHandler) Create(c *gin.Context) {
	var req createEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	val, exists := c.Get(middleware.ContextUserIDKey)
	userID, ok := val.(int64)
	if !exists || !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	event, err := h.eventUseCase.Create(c.Request.Context(), usecase.CreateEventInput{
		Name:          req.Name,
		Description:   req.Description,
		City:          req.City,
		Venue:         req.Venue,
		Price:         req.Price,
		TotalQuantity: req.TotalQuantity,
		Status:        req.Status,
		StartTime:     req.StartTime,
		EndTime:       req.EndTime,
		CreatedBy:     userID,
	})
	if err != nil {
		handleEventError(c, err)
		return
	}

	c.JSON(http.StatusCreated, toEventResponse(event))
}

// List handles GET /api/v1/events (Public).
func (h *EventHandler) List(c *gin.Context) {
	var query listEventsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.eventUseCase.List(c.Request.Context(), usecase.ListEventsInput{
		City:  query.City,
		Page:  query.Page,
		Limit: query.Limit,
	})
	if err != nil {
		handleEventError(c, err)
		return
	}

	items := make([]eventResponse, 0, len(res.Events))
	for _, e := range res.Events {
		items = append(items, toEventResponse(e))
	}

	c.JSON(http.StatusOK, listEventsResponse{
		Events:     items,
		Total:      res.Total,
		Page:       res.Page,
		Limit:      res.Limit,
		TotalPages: res.TotalPages,
	})
}

// GetByID handles GET /api/v1/events/:id (Public).
func (h *EventHandler) GetByID(c *gin.Context) {
	id, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}

	event, err := h.eventUseCase.GetByID(c.Request.Context(), id)
	if err != nil {
		handleEventError(c, err)
		return
	}

	c.JSON(http.StatusOK, toEventResponse(event))
}

// Update handles PATCH /api/v1/events/:id (Admin only).
func (h *EventHandler) Update(c *gin.Context) {
	id, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}

	var req updateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	event, err := h.eventUseCase.Update(c.Request.Context(), usecase.UpdateEventInput{
		ID:            id,
		Name:          req.Name,
		Description:   req.Description,
		City:          req.City,
		Venue:         req.Venue,
		Price:         req.Price,
		TotalQuantity: req.TotalQuantity,
		Status:        req.Status,
		StartTime:     req.StartTime,
		EndTime:       req.EndTime,
	})
	if err != nil {
		handleEventError(c, err)
		return
	}

	c.JSON(http.StatusOK, toEventResponse(event))
}
