// Package calendar provides multi-tenant calendar event management with
// simple recurrence expansion and conflict detection.
package calendar

import (
	"errors"
	"maps"
	"slices"
	"time"
)

// Frequency defines how often a recurring event repeats.
type Frequency string

const (
	// FreqNone indicates a non-recurring event.
	FreqNone Frequency = "none"
	// FreqDaily repeats an event every N days.
	FreqDaily Frequency = "daily"
	// FreqWeekly repeats an event every N weeks.
	FreqWeekly Frequency = "weekly"
	// FreqMonthly repeats an event every N months.
	FreqMonthly Frequency = "monthly"
)

// IsValid reports whether f is a supported recurrence frequency.
func (f Frequency) IsValid() bool {
	switch f {
	case "", FreqNone, FreqDaily, FreqWeekly, FreqMonthly:
		return true
	default:
		return false
	}
}

var (
	// ErrNotFound is returned when an event does not exist in the tenant scope.
	ErrNotFound = errors.New("calendar: event not found")
	// ErrAlreadyExists is returned when creating an event with an existing ID.
	ErrAlreadyExists = errors.New("calendar: event already exists")
	// ErrInvalidEvent is returned when required event fields are missing or invalid.
	ErrInvalidEvent = errors.New("calendar: invalid event")
	// ErrInvalidTimeRange is returned when a time interval is invalid (e.g., end <= start).
	ErrInvalidTimeRange = errors.New("calendar: invalid time range")
	// ErrInvalidRecurrence is returned when recurrence settings are invalid.
	ErrInvalidRecurrence = errors.New("calendar: invalid recurrence")
)

// Recurrence describes a simple repetition rule for an Event.
type Recurrence struct {
	Frequency Frequency  `json:"frequency"`
	Interval  int        `json:"interval,omitempty"`
	Until     *time.Time `json:"until,omitempty"`
	Count     int        `json:"count,omitempty"`
}

// Clone returns a deep copy of the Recurrence.
func (r *Recurrence) Clone() *Recurrence {
	if r == nil {
		return nil
	}
	cp := *r
	if r.Until != nil {
		u := *r.Until
		cp.Until = &u
	}
	return &cp
}

// Validate checks that the recurrence configuration is valid.
func (r *Recurrence) Validate() error {
	if r == nil {
		return nil
	}
	if !r.Frequency.IsValid() {
		return ErrInvalidRecurrence
	}
	if r.Interval < 0 || r.Count < 0 {
		return ErrInvalidRecurrence
	}
	return nil
}

// Event represents a scheduled item inside a tenant calendar.
type Event struct {
	ID          string            `json:"id"`
	TenantID    string            `json:"tenant_id"`
	CalendarID  string            `json:"calendar_id"`
	Title       string            `json:"title"`
	Description string            `json:"description,omitempty"`
	Location    string            `json:"location,omitempty"`
	StartsAt    time.Time         `json:"starts_at"`
	EndsAt      time.Time         `json:"ends_at"`
	AllDay      bool              `json:"all_day,omitempty"`
	Recurrence  *Recurrence       `json:"recurrence,omitempty"`
	Attendees   []string          `json:"attendees,omitempty"`
	CreatedBy   string            `json:"created_by,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// Clone returns a deep copy of the Event.
func (e Event) Clone() Event {
	e.Recurrence = e.Recurrence.Clone()
	e.Attendees = slices.Clone(e.Attendees)
	e.Metadata = maps.Clone(e.Metadata)
	return e
}

// Occurrence represents a concrete instance of an Event within a time range.
type Occurrence struct {
	EventID    string    `json:"event_id"`
	CalendarID string    `json:"calendar_id"`
	Title      string    `json:"title"`
	StartsAt   time.Time `json:"starts_at"`
	EndsAt     time.Time `json:"ends_at"`
}
