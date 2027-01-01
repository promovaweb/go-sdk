package eduzz

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Decimal represents an exact base-10 decimal number without floating-point
// rounding error. It accepts JSON numbers, JSON numeric strings, and JSON null
// when unmarshaling, and marshals as a JSON number.
type Decimal string

// NewDecimal validates and returns s as a [Decimal]. Valid values match an
// optional leading minus sign, one or more ASCII digits, and an optional
// fractional part separated by a single dot.
func NewDecimal(s string) (Decimal, error) {
	trimmed := strings.TrimSpace(s)
	if !isValidDecimal(trimmed) {
		return "", fmt.Errorf("eduzz: invalid decimal %q", s)
	}
	return Decimal(trimmed), nil
}

// String returns the canonical string representation of d.
func (d Decimal) String() string {
	return string(d)
}

// IsZero reports whether d is empty.
func (d Decimal) IsZero() bool {
	return d == ""
}

// MarshalJSON encodes d as a JSON number. An empty [Decimal] encodes as 0.
func (d Decimal) MarshalJSON() ([]byte, error) {
	if d == "" {
		return []byte("0"), nil
	}
	if !isValidDecimal(string(d)) {
		return nil, fmt.Errorf("eduzz: invalid decimal %q", string(d))
	}
	return []byte(d), nil
}

// UnmarshalJSON decodes a JSON number, numeric string, or null into d.
func (d *Decimal) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	if len(trimmed) == 0 {
		return errors.New("eduzz: empty decimal value")
	}
	if trimmed[0] == '"' {
		var raw string
		if err := json.Unmarshal(trimmed, &raw); err != nil {
			return fmt.Errorf("eduzz: decode decimal string: %w", err)
		}
		if raw == "" {
			*d = ""
			return nil
		}
		if !isValidDecimal(raw) {
			return fmt.Errorf("eduzz: invalid decimal string %q", raw)
		}
		*d = Decimal(raw)
		return nil
	}
	raw := string(trimmed)
	if !isValidDecimal(raw) {
		return fmt.Errorf("eduzz: invalid decimal number %q", raw)
	}
	*d = Decimal(raw)
	return nil
}

// isValidDecimal reports whether s is a finite JSON decimal number.
func isValidDecimal(s string) bool {
	if s == "" {
		return false
	}
	i := 0
	if s[i] == '-' {
		i++
		if i == len(s) {
			return false
		}
	}
	intStart := i
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == intStart {
		return false
	}
	if i < len(s) && s[i] == '.' {
		i++
		fracStart := i
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i == fracStart {
			return false
		}
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
		expStart := i
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i == expStart {
			return false
		}
	}
	return i == len(s)
}

// Money represents an exact monetary value and currency code as returned and
// accepted by the Eduzz API. It avoids float64 to prevent precision loss.
type Money struct {
	// Currency is the ISO 4217 currency code (for example, "BRL").
	Currency string `json:"currency"`
	// Value is the exact monetary amount.
	Value Decimal `json:"value"`
}

// FormatUTC formats t in UTC using RFC 3339 with the mandatory "Z" suffix
// required by Eduzz date filter parameters.
func FormatUTC(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

// ItemsEnvelope wraps endpoints that return a non-paginated list inside an
// {"items": [...]} JSON object.
type ItemsEnvelope[T any] struct {
	// Items contains the elements returned by the endpoint.
	Items []T `json:"items"`
}

// StatusMessage represents a simple message response returned by action
// endpoints such as reactivate, bulk-cancel, and recurring-date updates.
type StatusMessage struct {
	// Code is an optional numeric status code returned by some Nutror endpoints.
	Code int `json:"code,omitempty"`
	// Message is the human-readable status message returned by the API.
	Message string `json:"message"`
}
