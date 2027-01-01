package tasks

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ErrInvalidDate is returned when a calendar date cannot be parsed or does not
// exist in the Gregorian calendar.
var ErrInvalidDate = errors.New("tasks: invalid calendar date")

// Date represents a calendar date (YYYY-MM-DD) without time-of-day or timezone.
//
// Google Tasks stores only the date portion of a task due date and discards
// any time component. Using Date prevents timezone conversions from shifting
// a due date to the previous or next day, and guarantees no fabricated time is
// ever returned.
type Date struct {
	// Year is the 4-digit Gregorian calendar year (1..9999).
	Year int
	// Month is the calendar month (time.January..time.December).
	Month time.Month
	// Day is the 1-based day of the month.
	Day int
}

// NewDate constructs and validates a Gregorian calendar [Date].
func NewDate(year int, month time.Month, day int) (Date, error) {
	d := Date{Year: year, Month: month, Day: day}
	if !d.Valid() {
		return Date{}, ErrInvalidDate
	}
	return d, nil
}

// DateFromTime extracts the calendar [Date] of t in t's own location without
// converting to UTC, avoiding day shifts near midnight.
func DateFromTime(t time.Time) Date {
	y, m, d := t.Date()
	return Date{Year: y, Month: m, Day: d}
}

// ParseDate parses either a YYYY-MM-DD string or an RFC 3339 timestamp string
// (such as "2027-01-01T00:00:00.000Z" returned by Google Tasks) and extracts
// its calendar date without applying timezone shifts.
func ParseDate(raw string) (Date, error) {
	s := strings.TrimSpace(raw)
	if len(s) < 10 {
		return Date{}, ErrInvalidDate
	}
	if len(s) > 10 {
		if s[10] != 'T' {
			return Date{}, ErrInvalidDate
		}
		if _, err := time.Parse(time.RFC3339Nano, s); err != nil {
			return Date{}, ErrInvalidDate
		}
	}
	if s[4] != '-' || s[7] != '-' {
		return Date{}, ErrInvalidDate
	}
	year, err := strconv.Atoi(s[0:4])
	if err != nil {
		return Date{}, ErrInvalidDate
	}
	month, err := strconv.Atoi(s[5:7])
	if err != nil {
		return Date{}, ErrInvalidDate
	}
	day, err := strconv.Atoi(s[8:10])
	if err != nil {
		return Date{}, ErrInvalidDate
	}
	return NewDate(year, time.Month(month), day)
}

// IsZero reports whether d is the zero [Date].
func (d Date) IsZero() bool {
	return d.Year == 0 && d.Month == 0 && d.Day == 0
}

// Valid reports whether d represents a valid Gregorian calendar date between
// years 1 and 9999.
func (d Date) Valid() bool {
	if d.Year < 1 || d.Year > 9999 || d.Month < time.January || d.Month > time.December || d.Day < 1 || d.Day > 31 {
		return false
	}
	t := time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, time.UTC)
	return t.Year() == d.Year && t.Month() == d.Month && t.Day() == d.Day
}

// String formats d as YYYY-MM-DD, or returns an empty string when d is zero.
func (d Date) String() string {
	if d.IsZero() {
		return ""
	}
	return fmt.Sprintf("%04d-%02d-%02d", d.Year, int(d.Month), d.Day)
}

// RFC3339MidnightUTC formats d as "YYYY-MM-DDT00:00:00Z" for Google Tasks API
// due date parameters, or returns an empty string when d is zero.
func (d Date) RFC3339MidnightUTC() string {
	if d.IsZero() {
		return ""
	}
	return d.String() + "T00:00:00Z"
}

// Compare compares d and other chronologically, returning -1 if d is before
// other, 0 if they are equal, and +1 if d is after other.
func (d Date) Compare(other Date) int {
	if d.Year != other.Year {
		if d.Year < other.Year {
			return -1
		}
		return 1
	}
	if d.Month != other.Month {
		if d.Month < other.Month {
			return -1
		}
		return 1
	}
	if d.Day != other.Day {
		if d.Day < other.Day {
			return -1
		}
		return 1
	}
	return 0
}

// MarshalJSON encodes d as a JSON string in YYYY-MM-DD format (or null when
// zero).
func (d Date) MarshalJSON() ([]byte, error) {
	if d.IsZero() {
		return []byte("null"), nil
	}
	if !d.Valid() {
		return nil, ErrInvalidDate
	}
	return json.Marshal(d.String())
}

// UnmarshalJSON decodes a YYYY-MM-DD or RFC 3339 JSON string (or null) into d.
func (d *Date) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "null" {
		*d = Date{}
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return ErrInvalidDate
	}
	parsed, err := ParseDate(s)
	if err != nil {
		return err
	}
	*d = parsed
	return nil
}
