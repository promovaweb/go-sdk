package todoist

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Priority represents a Todoist task priority level.
//
// Warning: Todoist API priority values are inverted relative to the Todoist
// user interface. [Priority1] (urgent, red flag in the app) is 4 in the API,
// while [Priority4] (normal/default in the app) is 1 in the API. Always use
// these named constants instead of raw integers.
type Priority int

// Todoist task priority constants matching the inverted API representation.
const (
	// Priority1 is the highest (urgent) priority, sent as 4 to the Todoist API.
	Priority1 Priority = 4
	// Priority2 is high priority, sent as 3 to the Todoist API.
	Priority2 Priority = 3
	// Priority3 is medium priority, sent as 2 to the Todoist API.
	Priority3 Priority = 2
	// Priority4 is the default (normal) priority, sent as 1 to the Todoist API.
	Priority4 Priority = 1
)

// DueDateFormat classifies which of the three Todoist due date formats a [Due]
// value represents without converting between them.
type DueDateFormat string

// Supported Todoist due date formats.
const (
	// DueDateFormatUnknown indicates an empty or unrecognized due date value.
	DueDateFormatUnknown DueDateFormat = ""
	// DueDateFormatDate represents a full-day date ("YYYY-MM-DD") with no time
	// or timezone.
	DueDateFormatDate DueDateFormat = "date"
	// DueDateFormatFloating represents a floating local date-time
	// ("YYYY-MM-DDTHH:MM:SS") without a timezone offset.
	DueDateFormatFloating DueDateFormat = "floating"
	// DueDateFormatFixedTimezone represents a fixed-timezone UTC date-time
	// ("YYYY-MM-DDTHH:MM:SSZ") paired with an IANA timezone name.
	DueDateFormatFixedTimezone DueDateFormat = "fixed_timezone"
)

// Due represents a task due date in any of the three Todoist formats:
// full-day ("YYYY-MM-DD"), floating date-time ("YYYY-MM-DDTHH:MM:SS"), or
// fixed-timezone date-time ("YYYY-MM-DDTHH:MM:SSZ" with Timezone set).
// The SDK preserves the exact string and timezone returned or supplied without
// silently converting between formats.
type Due struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Date is the due date or date-time string in one of Todoist's three formats.
	Date string `json:"date"`
	// Timezone is the IANA timezone name for fixed-timezone due dates, or empty
	// for full-day and floating due dates.
	Timezone string `json:"timezone,omitempty"`
	// String is the human-readable due date representation (for example,
	// "every day at 9am").
	String string `json:"string,omitempty"`
	// Lang is the two-letter language code used to parse String.
	Lang string `json:"lang,omitempty"`
	// IsRecurring reports whether the task recurs on completion.
	IsRecurring bool `json:"is_recurring"`
}

// Format returns the [DueDateFormat] of d.Date without altering its value.
func (d Due) Format() DueDateFormat {
	s := strings.TrimSpace(d.Date)
	if s == "" {
		return DueDateFormatUnknown
	}
	if !strings.Contains(s, "T") {
		return DueDateFormatDate
	}
	if strings.HasSuffix(s, "Z") || d.Timezone != "" {
		return DueDateFormatFixedTimezone
	}
	return DueDateFormatFloating
}

// UnmarshalJSON decodes a [Due] while preserving unknown JSON fields.
func (d *Due) UnmarshalJSON(data []byte) error {
	type alias Due
	return unmarshalWithUnknown(data, (*alias)(d), &d.ExtraFields)
}

// MarshalJSON encodes d while preserving any unknown JSON fields.
func (d Due) MarshalJSON() ([]byte, error) {
	type alias Due
	return marshalWithUnknown(alias(d), d.ExtraFields)
}

// Deadline represents a fixed target date ("YYYY-MM-DD") separate from [Due].
type Deadline struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Date is the deadline date in "YYYY-MM-DD" format.
	Date string `json:"date"`
	// Lang is the two-letter language code associated with the deadline.
	Lang string `json:"lang,omitempty"`
}

// UnmarshalJSON decodes a [Deadline] while preserving unknown JSON fields.
func (d *Deadline) UnmarshalJSON(data []byte) error {
	type alias Deadline
	return unmarshalWithUnknown(data, (*alias)(d), &d.ExtraFields)
}

// MarshalJSON encodes d while preserving any unknown JSON fields.
func (d Deadline) MarshalJSON() ([]byte, error) {
	type alias Deadline
	return marshalWithUnknown(alias(d), d.ExtraFields)
}

// DurationUnit represents the unit of a task [Duration].
type DurationUnit string

// Supported task duration units.
const (
	// DurationUnitMinute measures task duration in minutes.
	DurationUnitMinute DurationUnit = "minute"
	// DurationUnitDay measures task duration in days.
	DurationUnitDay DurationUnit = "day"
)

// Duration represents the estimated duration of a task.
type Duration struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Amount is the positive duration magnitude.
	Amount int `json:"amount"`
	// Unit is the duration unit ("minute" or "day").
	Unit DurationUnit `json:"unit"`
}

// UnmarshalJSON decodes a [Duration] while preserving unknown JSON fields.
func (d *Duration) UnmarshalJSON(data []byte) error {
	type alias Duration
	return unmarshalWithUnknown(data, (*alias)(d), &d.ExtraFields)
}

// MarshalJSON encodes d while preserving any unknown JSON fields.
func (d Duration) MarshalJSON() ([]byte, error) {
	type alias Duration
	return marshalWithUnknown(alias(d), d.ExtraFields)
}

// Decimal holds an exact decimal numeric value as text without using float64,
// suitable for monetary amounts such as plan prices.
type Decimal string

// UnmarshalJSON decodes a JSON number, JSON string, or null into d.
func (d *Decimal) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	if len(trimmed) > 0 && trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return err
		}
		*d = Decimal(s)
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	var num json.Number
	if err := dec.Decode(&num); err != nil {
		return errors.New("todoist: decimal must be a JSON number, string, or null")
	}
	*d = Decimal(num.String())
	return nil
}

// MarshalJSON encodes d as a JSON number when it is a valid number literal, or
// as a JSON string otherwise.
func (d Decimal) MarshalJSON() ([]byte, error) {
	s := strings.TrimSpace(string(d))
	if s == "" {
		return []byte("null"), nil
	}
	if _, err := strconv.ParseFloat(s, 64); err == nil {
		return []byte(s), nil
	}
	return json.Marshal(s)
}

// FlexString accepts either a JSON string, a JSON integer, or JSON null and
// stores its canonical string representation. It is used for Todoist API
// fields whose OpenAPI schema allows string or integer values (for example,
// color identifiers or legacy numeric IDs).
type FlexString string

// UnmarshalJSON decodes a JSON string, integer, or null into f.
func (f *FlexString) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	if len(trimmed) > 0 && trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return err
		}
		*f = FlexString(s)
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	var num json.Number
	if err := dec.Decode(&num); err != nil {
		return errors.New("todoist: flexible string must be a JSON string, number, or null")
	}
	*f = FlexString(num.String())
	return nil
}

// MarshalJSON encodes f as a JSON string.
func (f FlexString) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(f))
}

// randRead is the entropy source used by [NewUUID] and PKCE generation. Tests
// may override it to exercise error paths deterministically.
var randRead = rand.Read

// NewUUID generates a random RFC 4122 version 4 UUID string suitable for
// Todoist Sync command uuids and temp_ids.
func NewUUID() (string, error) {
	var b [16]byte
	if _, err := randRead(b[:]); err != nil {
		return "", fmt.Errorf("todoist: generate uuid: %w", err)
	}
	// Set version 4 and RFC 4122 variant bits.
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}
