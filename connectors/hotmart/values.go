package hotmart

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Unambiguous Unix seconds detection bounds for millisecond timestamp filters.
const (
	// minAmbiguousSeconds is 1,000,000,000 (2001-09-09 in seconds, or 1970-01-12
	// in milliseconds). Positive filter timestamps in [minAmbiguousSeconds,
	// maxAmbiguousSeconds) are unambiguously Unix seconds passed by mistake.
	minAmbiguousSeconds int64 = 1_000_000_000
	// maxAmbiguousSeconds is 10,000,000,000 (2286-11-20 in seconds, or
	// 1970-04-26 in milliseconds).
	maxAmbiguousSeconds int64 = 10_000_000_000
)

// Decimal represents an exact decimal number serialized without float64
// rounding errors. It accepts JSON numbers, numeric strings, and null when
// unmarshaling, and emits a JSON number when marshaling.
type Decimal string

// NewDecimal validates and returns s as a [Decimal].
func NewDecimal(s string) (Decimal, error) {
	trimmed := strings.TrimSpace(s)
	if !isValidDecimal(trimmed) {
		return "", fmt.Errorf("hotmart: invalid decimal %q", s)
	}
	return Decimal(trimmed), nil
}

// DecimalFromCents converts an integer minor-unit amount (such as BRL or USD
// cents) into a [Decimal] with two fractional digits.
func DecimalFromCents(cents int64) Decimal {
	whole := cents / 100
	frac := cents % 100
	if cents < 0 {
		return Decimal(fmt.Sprintf("-%d.%02d", -whole, -frac))
	}
	return Decimal(fmt.Sprintf("%d.%02d", whole, frac))
}

// String returns the decimal representation as a string.
func (d Decimal) String() string {
	return string(d)
}

// IsZero reports whether d is empty.
func (d Decimal) IsZero() bool {
	return strings.TrimSpace(string(d)) == ""
}

// MarshalJSON encodes d as a JSON number, or null when empty.
func (d Decimal) MarshalJSON() ([]byte, error) {
	trimmed := strings.TrimSpace(string(d))
	if trimmed == "" {
		return []byte("null"), nil
	}
	if !isValidDecimal(trimmed) {
		return nil, fmt.Errorf("hotmart: invalid decimal %q", string(d))
	}
	return []byte(trimmed), nil
}

// UnmarshalJSON decodes a JSON number, numeric string, or null into d.
func (d *Decimal) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*d = ""
		return nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return fmt.Errorf("hotmart: invalid decimal string: %w", err)
		}
		s = strings.TrimSpace(s)
		if s == "" {
			*d = ""
			return nil
		}
		if !isValidDecimal(s) {
			return fmt.Errorf("hotmart: invalid decimal %q", s)
		}
		*d = Decimal(s)
		return nil
	}
	s := string(trimmed)
	if !isValidDecimal(s) {
		return fmt.Errorf("hotmart: invalid decimal %q", s)
	}
	*d = Decimal(s)
	return nil
}

// isValidDecimal reports whether s is a valid JSON number syntax without
// leading/trailing whitespace.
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
	if s[i] == '0' {
		i++
	} else if s[i] >= '1' && s[i] <= '9' {
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
	} else {
		return false
	}
	if i < len(s) && s[i] == '.' {
		i++
		start := i
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i == start {
			return false
		}
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
		start := i
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i == start {
			return false
		}
	}
	return i == len(s)
}

// Money represents a monetary amount with exact decimal precision (never
// float64) and an ISO 4217 currency code as used by the Hotmart REST API.
type Money struct {
	// Value is the exact decimal amount.
	Value Decimal `json:"value"`
	// CurrencyCode is the ISO 4217 currency code (for example, "BRL" or "USD").
	CurrencyCode string `json:"currency_code,omitempty"`
}

// EpochMillis represents a UTC timestamp serialized as Unix epoch milliseconds
// (int64), the standard date format across the Hotmart API.
type EpochMillis struct {
	// time stores the underlying UTC instant.
	time time.Time
}

// NewEpochMillis wraps t (normalized to UTC and millisecond precision) as an
// [EpochMillis]. A zero [time.Time] produces a zero [EpochMillis].
func NewEpochMillis(t time.Time) EpochMillis {
	if t.IsZero() {
		return EpochMillis{}
	}
	return EpochMillis{time: t.UTC().Truncate(time.Millisecond)}
}

// EpochMillisFromUnixMilli constructs an [EpochMillis] from a Unix timestamp
// in milliseconds.
func EpochMillisFromUnixMilli(ms int64) EpochMillis {
	return EpochMillis{time: time.UnixMilli(ms).UTC()}
}

// Time returns the underlying UTC [time.Time], or the zero value if e is zero.
func (e EpochMillis) Time() time.Time {
	return e.time
}

// UnixMilli returns the timestamp as Unix milliseconds, or 0 if e is zero.
func (e EpochMillis) UnixMilli() int64 {
	if e.time.IsZero() {
		return 0
	}
	return e.time.UnixMilli()
}

// IsZero reports whether e represents the zero instant.
func (e EpochMillis) IsZero() bool {
	return e.time.IsZero()
}

// String formats e in RFC 3339 format, or returns "" when zero.
func (e EpochMillis) String() string {
	if e.time.IsZero() {
		return ""
	}
	return e.time.UTC().Format(time.RFC3339Nano)
}

// MarshalJSON encodes e as an integer Unix millisecond timestamp, or null when
// zero.
func (e EpochMillis) MarshalJSON() ([]byte, error) {
	if e.time.IsZero() {
		return []byte("null"), nil
	}
	return strconv.AppendInt(nil, e.time.UnixMilli(), 10), nil
}

// UnmarshalJSON decodes a Unix millisecond integer, numeric string, RFC 3339
// string, or null into e.
func (e *EpochMillis) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*e = EpochMillis{}
		return nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return fmt.Errorf("hotmart: invalid timestamp string: %w", err)
		}
		s = strings.TrimSpace(s)
		if s == "" {
			*e = EpochMillis{}
			return nil
		}
		if ms, err := strconv.ParseInt(s, 10, 64); err == nil {
			*e = EpochMillisFromUnixMilli(ms)
			return nil
		}
		if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
			*e = NewEpochMillis(t)
			return nil
		}
		return fmt.Errorf("hotmart: invalid timestamp %q", s)
	}
	ms, err := strconv.ParseInt(string(trimmed), 10, 64)
	if err != nil {
		return fmt.Errorf("hotmart: invalid epoch millis %q", string(trimmed))
	}
	*e = EpochMillisFromUnixMilli(ms)
	return nil
}

// ErrSecondsTimestamp is returned when a millisecond filter receives a value
// that is unambiguously expressed in Unix seconds.
var ErrSecondsTimestamp = errors.New("hotmart: timestamp appears to be in Unix seconds")

// validateFilterMillis rejects timestamps that are unambiguously expressed in
// Unix seconds instead of milliseconds (values in [1e9, 1e10), representing
// 2001..2286 in seconds vs Jan-Apr 1970 in milliseconds).
func validateFilterMillis(param string, ts EpochMillis) error {
	if ts.IsZero() {
		return nil
	}
	ms := ts.UnixMilli()
	if ms >= minAmbiguousSeconds && ms < maxAmbiguousSeconds {
		return fmt.Errorf("%w: %s=%d (Hotmart expects Unix milliseconds)", ErrSecondsTimestamp, param, ms)
	}
	if ms < 0 {
		return fmt.Errorf("hotmart: %s must be a non-negative Unix millisecond timestamp", param)
	}
	return nil
}

// setFilterMillis validates ts and writes it to q under param when non-zero.
func setFilterMillis(q map[string][]string, param string, ts EpochMillis) error {
	if ts.IsZero() {
		return nil
	}
	if err := validateFilterMillis(param, ts); err != nil {
		return err
	}
	q[param] = []string{strconv.FormatInt(ts.UnixMilli(), 10)}
	return nil
}
