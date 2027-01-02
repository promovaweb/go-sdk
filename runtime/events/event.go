// Package events provides a thread-safe, fail-closed multi-tenant event bus
// with wildcard subscriptions, per-tenant replay buffers, and a native
// Server-Sent Events (SSE) HTTP handler using only the Go standard library.
package events

import (
	"encoding/json"
	"errors"
	"maps"
	"strings"
	"time"
)

var (
	// ErrEmptyTopic indicates that a publish call received an empty or invalid topic.
	ErrEmptyTopic = errors.New("events: topic must not be empty")
	// ErrInvalidPattern indicates that a subscribe call received an empty or invalid pattern.
	ErrInvalidPattern = errors.New("events: pattern must not be empty")
	// ErrBusClosed indicates that an operation was attempted on a closed bus.
	ErrBusClosed = errors.New("events: bus is closed")
)

// Event represents a tenant-scoped domain event transported by the Bus.
type Event struct {
	ID        string            `json:"id"`
	TenantID  string            `json:"tenant_id"`
	Topic     string            `json:"topic"`
	Type      string            `json:"type,omitempty"`
	Payload   json.RawMessage   `json:"payload,omitempty"`
	Timestamp time.Time         `json:"timestamp"`
	Metadata  map[string]string `json:"metadata,omitempty"`
}

// clone returns a defensive copy of the event so subscribers cannot mutate
// shared slices or maps.
func (e Event) clone() Event {
	cp := e
	if e.Payload != nil {
		cp.Payload = make(json.RawMessage, len(e.Payload))
		copy(cp.Payload, e.Payload)
	}
	if e.Metadata != nil {
		cp.Metadata = maps.Clone(e.Metadata)
	}
	return cp
}

// MatchPattern reports whether topic matches pattern.
//
// Supported wildcards:
//   - "*" matches any non-empty topic.
//   - A trailing ".*" (e.g. "chat.*", "chat.message.*") matches one or more
//     dot-separated segments after the prefix.
//   - An intermediate "*" segment (e.g. "chat.*.created") matches any single
//     non-empty segment at that position.
func MatchPattern(pattern, topic string) bool {
	if pattern == "" || topic == "" {
		return false
	}
	if pattern == "*" {
		return true
	}
	if pattern == topic {
		return true
	}

	pParts := strings.Split(pattern, ".")
	tParts := strings.Split(topic, ".")

	for i := 0; i < len(pParts); i++ {
		p := pParts[i]
		if p == "*" && i == len(pParts)-1 {
			// Trailing wildcard matches one or more remaining non-empty segments.
			return i < len(tParts) && tParts[i] != ""
		}
		if i >= len(tParts) {
			return false
		}
		if p == "*" {
			if tParts[i] == "" {
				return false
			}
			continue
		}
		if p != tParts[i] {
			return false
		}
	}

	return len(pParts) == len(tParts)
}

func validateTopic(topic string) error {
	if strings.TrimSpace(topic) == "" {
		return ErrEmptyTopic
	}
	if strings.Contains(topic, "*") {
		return ErrEmptyTopic
	}
	return nil
}

func validatePattern(pattern string) error {
	if strings.TrimSpace(pattern) == "" {
		return ErrInvalidPattern
	}
	return nil
}
