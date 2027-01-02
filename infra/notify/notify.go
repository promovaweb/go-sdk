// Package notify provides decoupled multi-channel notification routing
// built exclusively with the Go standard library.
package notify

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

var (
	// ErrInvalidNotification is returned when a Notification fails validation.
	ErrInvalidNotification = errors.New("notify: invalid notification")

	// ErrInvalidChannel is returned when a Channel is nil or has an empty name.
	ErrInvalidChannel = errors.New("notify: invalid channel")

	// ErrDuplicateChannel is returned when registering a channel name that already exists.
	ErrDuplicateChannel = errors.New("notify: duplicate channel")

	// ErrUnknownChannel is returned when a requested channel is not registered in the router.
	ErrUnknownChannel = errors.New("notify: unknown channel")

	// ErrNoChannels is returned when Dispatch is called with no target channels available.
	ErrNoChannels = errors.New("notify: no channels available")

	// ErrNotFound is returned when a notification record is not found in the store.
	ErrNotFound = errors.New("notify: notification not found")

	// ErrStoreNotConfigured is returned when an in-app store method is called on a Router without a Store.
	ErrStoreNotConfigured = errors.New("notify: store not configured")
)

// Severity represents the severity level of a notification record.
type Severity string

const (
	// SeverityInfo indicates an informational notification.
	SeverityInfo Severity = "info"

	// SeveritySuccess indicates a successful operation or milestone.
	SeveritySuccess Severity = "success"

	// SeverityWarning indicates a non-critical warning that may require attention.
	SeverityWarning Severity = "warning"

	// SeverityError indicates a failure or critical alert.
	SeverityError Severity = "error"
)

// Valid reports whether s is one of the recognized notification severities.
func (s Severity) Valid() bool {
	switch s {
	case SeverityInfo, SeveritySuccess, SeverityWarning, SeverityError:
		return true
	default:
		return false
	}
}

// Level represents the severity or intent of a notification.
type Level string

const (
	// LevelInfo indicates an informational notification.
	LevelInfo Level = "info"

	// LevelSuccess indicates a successful operation or milestone.
	LevelSuccess Level = "success"

	// LevelWarning indicates a non-critical warning that may require attention.
	LevelWarning Level = "warning"

	// LevelError indicates a failure or critical alert.
	LevelError Level = "error"
)

// Valid reports whether l is one of the recognized notification levels.
func (l Level) Valid() bool {
	switch l {
	case LevelInfo, LevelSuccess, LevelWarning, LevelError:
		return true
	default:
		return false
	}
}

// Recipient identifies the target of a notification across one or more channels.
type Recipient struct {
	ID       string            `json:"id,omitempty"`
	TenantID string            `json:"tenant_id,omitempty"`
	Name     string            `json:"name,omitempty"`
	Email    string            `json:"email,omitempty"`
	Phone    string            `json:"phone,omitempty"`
	Address  map[string]string `json:"address,omitempty"`
}

// Clone returns a deep copy of the Recipient, isolating its Address map.
func (r Recipient) Clone() Recipient {
	r.Address = maps.Clone(r.Address)
	return r
}

// Notification represents a message to be dispatched through one or more channels.
type Notification struct {
	ID        string            `json:"id,omitempty"`
	TenantID  string            `json:"tenant_id,omitempty"`
	Category  string            `json:"category,omitempty"`
	Subject   string            `json:"subject,omitempty"`
	Body      string            `json:"body"`
	Level     Level             `json:"level,omitempty"`
	Severity  Severity          `json:"severity,omitempty"`
	Channels  []string          `json:"channels,omitempty"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	CreatedAt time.Time         `json:"created_at,omitempty"`
}

// Validate checks whether the Notification has the minimum required fields and valid values.
func (n Notification) Validate() error {
	if strings.TrimSpace(n.Subject) == "" && strings.TrimSpace(n.Body) == "" {
		return fmt.Errorf("%w: subject or body is required", ErrInvalidNotification)
	}
	if n.Level != "" && !n.Level.Valid() {
		return fmt.Errorf("%w: unsupported level %q", ErrInvalidNotification, n.Level)
	}
	if n.Severity != "" && !n.Severity.Valid() {
		return fmt.Errorf("%w: unsupported severity %q", ErrInvalidNotification, n.Severity)
	}
	for _, ch := range n.Channels {
		if strings.TrimSpace(ch) == "" {
			return fmt.Errorf("%w: channel name cannot be empty", ErrInvalidNotification)
		}
	}
	return nil
}

// Clone returns a deep copy of the Notification, isolating its Channels slice and Metadata map.
func (n Notification) Clone() Notification {
	n.Channels = slices.Clone(n.Channels)
	n.Metadata = maps.Clone(n.Metadata)
	return n
}

// Channel defines a delivery transport capable of sending notifications to a recipient.
type Channel interface {
	// Name returns the unique identifier of the channel (for example, "email", "whatsapp", "webhook").
	Name() string

	// Send delivers the notification to the recipient using the channel transport.
	Send(ctx context.Context, recipient Recipient, n Notification) error
}
