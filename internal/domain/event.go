package domain

import "time"

// EventStatus represents the lifecycle state of an event.
type EventStatus string

const (
	EventStatusDraft     EventStatus = "DRAFT"
	EventStatusPublished EventStatus = "PUBLISHED"
	EventStatusArchived  EventStatus = "ARCHIVED"
)

// IsValid reports whether s is a recognized EventStatus.
func (s EventStatus) IsValid() bool {
	// TODO (Step 2A): Kiểm tra s có thuộc 1 trong 3 giá trị DRAFT / PUBLISHED / ARCHIVED không.
	switch s {
	case EventStatusDraft, EventStatusPublished, EventStatusArchived:
		return true
	default:
		return false
	}
}

// Event represents a ticketed event in TicketFlow.
type Event struct {
	ID                int64
	Name              string
	Description       string
	City              string
	Venue             string
	Price             int64
	TotalQuantity     int
	AvailableQuantity int
	Status            EventStatus
	StartTime         time.Time
	EndTime           time.Time
	CreatedBy         int64
	CreatedAt         time.Time
	UpdatedAt         time.Time
}
