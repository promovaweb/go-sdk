// Package google provides bidirectional synchronization between modules/calendar
// and Google Calendar via connectors/composio/google-calendar.
package google

import (
	"context"
	"errors"
	"time"

	"github.com/promovaweb/go-sdk/modules/calendar"
)

// ExternalSource is the canonical ExternalSource identifier stored on local
// calendar.Event records synchronized with Google Calendar.
const ExternalSource = "google"

// DefaultRemoteCalendarID is the default Google Calendar identifier used when
// none is explicitly provided.
const DefaultRemoteCalendarID = "primary"

var (
	// ErrInvalidSyncer is returned when Syncer is missing required dependencies.
	ErrInvalidSyncer = errors.New("google sync: calendar service and remote client are required")
	// ErrInvalidCalendarID is returned when a local calendar ID is empty.
	ErrInvalidCalendarID = errors.New("google sync: calendar id is required")
	// ErrInvalidEventID is returned when a local event ID is empty.
	ErrInvalidEventID = errors.New("google sync: event id is required")
	// ErrInvalidTimeRange is returned when a sync time range is invalid (e.g. to <= from).
	ErrInvalidTimeRange = errors.New("google sync: invalid time range")
	// ErrInvalidClient is returned when a nil Google Calendar connector client is passed.
	ErrInvalidClient = errors.New("google sync: google calendar client is required")
)

// RemoteEvent is the normalized representation of a Google Calendar event
// exchanged between Syncer and RemoteClient.
type RemoteEvent struct {
	ID           string                 `json:"id,omitempty"`
	Title        string                 `json:"title"`
	Description  string                 `json:"description,omitempty"`
	Location     string                 `json:"location,omitempty"`
	MeetingURL   string                 `json:"meeting_url,omitempty"`
	StartsAt     time.Time              `json:"starts_at"`
	EndsAt       time.Time              `json:"ends_at"`
	AllDay       bool                   `json:"all_day,omitempty"`
	Attendees    []string               `json:"attendees,omitempty"`
	Participants []calendar.Participant `json:"participants,omitempty"`
	Status       calendar.EventStatus   `json:"status,omitempty"`
	Busy         bool                   `json:"busy"`
}

// RemoteClient abstracts Google Calendar event operations so Syncer can work
// with ComposioAdapter in production or offline fakes in tests.
type RemoteClient interface {
	CreateEvent(ctx context.Context, remoteCalendarID string, ev RemoteEvent) (RemoteEvent, error)
	UpdateEvent(ctx context.Context, remoteCalendarID string, ev RemoteEvent) (RemoteEvent, error)
	DeleteEvent(ctx context.Context, remoteCalendarID, remoteEventID string) error
	ListEvents(ctx context.Context, remoteCalendarID string, from, to time.Time) ([]RemoteEvent, error)
}
