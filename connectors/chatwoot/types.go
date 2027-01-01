package chatwoot

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"
)

// Timestamp wraps [time.Time] and tolerantly unmarshals both Unix epoch
// timestamps (seconds as integer, float, or numeric string) and RFC 3339
// strings returned across different Chatwoot API endpoints.
type Timestamp struct {
	// Time is the parsed UTC timestamp value.
	Time time.Time
}

// NewTimestamp returns a [Timestamp] wrapping t in UTC.
func NewTimestamp(t time.Time) Timestamp {
	return Timestamp{Time: t.UTC()}
}

// IsZero reports whether t represents the zero time instant.
func (t Timestamp) IsZero() bool {
	return t.Time.IsZero()
}

// MarshalJSON encodes t as an RFC 3339 string, or null when zero.
func (t Timestamp) MarshalJSON() ([]byte, error) {
	if t.Time.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(t.Time.UTC().Format(time.RFC3339Nano))
}

// UnmarshalJSON parses a JSON number (Unix seconds), numeric string, or
// RFC 3339 timestamp string into t. Null and empty strings yield the zero
// value.
func (t *Timestamp) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		t.Time = time.Time{}
		return nil
	}

	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return fmt.Errorf("chatwoot: decode timestamp string: %w", err)
		}
		s = strings.TrimSpace(s)
		if s == "" {
			t.Time = time.Time{}
			return nil
		}
		if parsed, ok := parseTimestampString(s); ok {
			t.Time = parsed
			return nil
		}
		return fmt.Errorf("chatwoot: unsupported timestamp format %q", s)
	}

	var f float64
	if err := json.Unmarshal(trimmed, &f); err != nil {
		return fmt.Errorf("chatwoot: decode timestamp number: %w", err)
	}
	sec, frac := math.Modf(f)
	nsec := int64(math.Round(frac * 1e9))
	t.Time = time.Unix(int64(sec), nsec).UTC()
	return nil
}

// parseTimestampString parses RFC 3339 strings or numeric Unix strings into UTC
// time values.
func parseTimestampString(s string) (time.Time, bool) {
	if ts, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return ts.UTC(), true
	}
	if sec, err := strconv.ParseInt(s, 10, 64); err == nil {
		return time.Unix(sec, 0).UTC(), true
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) {
		sec, frac := math.Modf(f)
		return time.Unix(int64(sec), int64(math.Round(frac*1e9))).UTC(), true
	}
	return time.Time{}, false
}

// MessageType identifies the direction or category of a Chatwoot message.
// It tolerantly unmarshals both textual values ("incoming", "outgoing",
// "activity", "template") and numeric enum values (0, 1, 2, 3) used by
// different Chatwoot endpoints and webhook payloads.
type MessageType string

// Known Chatwoot message types.
const (
	// MessageTypeIncoming is a message received from a contact (numeric 0).
	MessageTypeIncoming MessageType = "incoming"
	// MessageTypeOutgoing is a message sent by an agent or bot (numeric 1).
	MessageTypeOutgoing MessageType = "outgoing"
	// MessageTypeActivity is a system activity entry (numeric 2).
	MessageTypeActivity MessageType = "activity"
	// MessageTypeTemplate is a template message (numeric 3).
	MessageTypeTemplate MessageType = "template"
)

// UnmarshalJSON decodes a Chatwoot message_type encoded as either a JSON string
// or a JSON integer (0=incoming, 1=outgoing, 2=activity, 3=template). Unknown
// string or numeric values are preserved as strings without error.
func (m *MessageType) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*m = ""
		return nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return fmt.Errorf("chatwoot: decode message_type string: %w", err)
		}
		*m = normalizeMessageTypeString(s)
		return nil
	}
	var n int
	if err := json.Unmarshal(trimmed, &n); err != nil {
		return fmt.Errorf("chatwoot: decode message_type number: %w", err)
	}
	*m = messageTypeFromInt(n)
	return nil
}

// normalizeMessageTypeString maps numeric strings to canonical names while
// preserving textual and unknown values.
func normalizeMessageTypeString(s string) MessageType {
	switch strings.TrimSpace(s) {
	case "0":
		return MessageTypeIncoming
	case "1":
		return MessageTypeOutgoing
	case "2":
		return MessageTypeActivity
	case "3":
		return MessageTypeTemplate
	default:
		return MessageType(s)
	}
}

// messageTypeFromInt maps Chatwoot integer message_type values to canonical
// string names, preserving unknown integers as decimal strings.
func messageTypeFromInt(n int) MessageType {
	switch n {
	case 0:
		return MessageTypeIncoming
	case 1:
		return MessageTypeOutgoing
	case 2:
		return MessageTypeActivity
	case 3:
		return MessageTypeTemplate
	default:
		return MessageType(strconv.Itoa(n))
	}
}

// ConversationStatus identifies the lifecycle state of a conversation.
type ConversationStatus string

// Known Chatwoot conversation statuses.
const (
	// ConversationStatusOpen indicates an active open conversation.
	ConversationStatusOpen ConversationStatus = "open"
	// ConversationStatusResolved indicates a resolved conversation.
	ConversationStatusResolved ConversationStatus = "resolved"
	// ConversationStatusPending indicates a bot-handled pending conversation.
	ConversationStatusPending ConversationStatus = "pending"
	// ConversationStatusSnoozed indicates a snoozed conversation.
	ConversationStatusSnoozed ConversationStatus = "snoozed"
	// ConversationStatusAll matches conversations in any status during listing.
	ConversationStatusAll ConversationStatus = "all"
)

// ConversationPriority identifies the urgency level of a conversation.
type ConversationPriority string

// Known Chatwoot conversation priority levels.
const (
	// PriorityNone clears or represents no priority.
	PriorityNone ConversationPriority = "none"
	// PriorityLow represents low priority.
	PriorityLow ConversationPriority = "low"
	// PriorityMedium represents medium priority.
	PriorityMedium ConversationPriority = "medium"
	// PriorityHigh represents high priority.
	PriorityHigh ConversationPriority = "high"
	// PriorityUrgent represents urgent priority.
	PriorityUrgent ConversationPriority = "urgent"
)

// AvailabilityStatus identifies an agent's availability state.
type AvailabilityStatus string

// Known Chatwoot agent availability statuses.
const (
	// AvailabilityOnline indicates the agent is online.
	AvailabilityOnline AvailabilityStatus = "online"
	// AvailabilityBusy indicates the agent is busy.
	AvailabilityBusy AvailabilityStatus = "busy"
	// AvailabilityOffline indicates the agent is offline.
	AvailabilityOffline AvailabilityStatus = "offline"
)

// AgentRole identifies the role assigned to a user in a Chatwoot account.
type AgentRole string

// Known Chatwoot account agent roles.
const (
	// AgentRoleAgent grants standard agent permissions.
	AgentRoleAgent AgentRole = "agent"
	// AgentRoleAdministrator grants account administrator permissions.
	AgentRoleAdministrator AgentRole = "administrator"
)

// TypingStatus identifies the typing indicator state for a conversation.
type TypingStatus string

// Known Chatwoot typing indicator values.
const (
	// TypingStatusOn enables the typing indicator.
	TypingStatusOn TypingStatus = "on"
	// TypingStatusOff disables the typing indicator.
	TypingStatusOff TypingStatus = "off"
)

// Attachment describes a file streamed in a multipart/form-data upload without
// buffering the entire file in memory.
//
// The SDK never closes Reader, even when it implements [io.Closer]; the caller
// owns Reader's lifecycle. If the request context is canceled or times out
// while streaming, callers must not reuse Reader afterwards.
type Attachment struct {
	// Filename is the name reported in the multipart Content-Disposition header.
	// It must be non-empty and must not contain ASCII control characters.
	Filename string
	// ContentType is the optional MIME media type for the part (validated with
	// [mime.ParseMediaType]); defaults to application/octet-stream when empty.
	ContentType string
	// Reader streams the raw attachment bytes.
	Reader io.Reader
}

// formatID converts a positive numeric identifier to its decimal path segment.
func formatID(name string, id int64) (string, error) {
	if id <= 0 {
		return "", fmt.Errorf("chatwoot: %s must be positive", name)
	}
	return strconv.FormatInt(id, 10), nil
}

// requireNonEmpty validates that a required string parameter is non-empty.
func requireNonEmpty(name, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("chatwoot: %s must not be empty", name)
	}
	return nil
}
