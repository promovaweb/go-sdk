package asaas

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

var (
	// ErrInvalidDate is returned when text or components are not a real
	// calendar date in strict YYYY-MM-DD form.
	ErrInvalidDate = errors.New("asaas: invalid date")
	// ErrEmptyDate is returned by [ParseDate] for empty text, so callers can
	// tell "no date informed" apart from a malformed date.
	ErrEmptyDate = errors.New("asaas: empty date")
	// ErrNilLocation is returned when a conversion needs a location and gets nil.
	ErrNilLocation = errors.New("asaas: date conversion requires a non-nil location")
)

// Date is a calendar date with no time and no time zone, encoded as
// "YYYY-MM-DD". The zero value is not a valid date; it represents "no date"
// and is distinct from any real date in JSON (null), in text (empty), and in
// query values (empty).
type Date struct {
	// year is the four-digit calendar year, from 1 to 9999.
	year int
	// month is the calendar month.
	month time.Month
	// day is the day of the month, validated against the calendar.
	day int
}

// NewDate returns the date for the given components, validating the calendar
// so that February 30 and month 13 are errors instead of rolling over.
func NewDate(year int, month time.Month, day int) (Date, error) {
	if !validDate(year, month, day) {
		return Date{}, fmt.Errorf("%w: %04d-%02d-%02d", ErrInvalidDate, year, int(month), day)
	}
	return Date{year: year, month: month, day: day}, nil
}

// ParseDate parses strict YYYY-MM-DD text. Empty text returns [ErrEmptyDate];
// any other malformed or impossible date returns [ErrInvalidDate].
func ParseDate(text string) (Date, error) {
	if text == "" {
		return Date{}, ErrEmptyDate
	}
	if len(text) != 10 || text[4] != '-' || text[7] != '-' {
		return Date{}, fmt.Errorf("%w: %q, want YYYY-MM-DD", ErrInvalidDate, text)
	}
	year, errYear := parseDigits(text[0:4])
	month, errMonth := parseDigits(text[5:7])
	day, errDay := parseDigits(text[8:10])
	if errYear != nil || errMonth != nil || errDay != nil {
		return Date{}, fmt.Errorf("%w: %q, want YYYY-MM-DD", ErrInvalidDate, text)
	}
	return NewDate(year, time.Month(month), day)
}

// parseDigits converts a run of ASCII digits to an int.
func parseDigits(s string) (int, error) {
	value := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, strconv.ErrSyntax
		}
		value = value*10 + int(s[i]-'0')
	}
	return value, nil
}

// DateFromTime returns the calendar date shown by t in its own location.
func DateFromTime(t time.Time) Date {
	year, month, day := t.Date()
	return Date{year: year, month: month, day: day}
}

// Today returns the calendar date of now in loc. A nil loc uses UTC rather
// than silently using the host zone.
func Today(loc *time.Location) Date {
	if loc == nil {
		loc = time.UTC
	}
	return DateFromTime(time.Now().In(loc))
}

// validDate reports whether the components form a real calendar date.
func validDate(year int, month time.Month, day int) bool {
	if year < 1 || year > 9999 || month < time.January || month > time.December {
		return false
	}
	return day >= 1 && day <= daysInMonth(year, month)
}

// daysInMonth returns the number of days in the given month and year.
func daysInMonth(year int, month time.Month) int {
	switch month {
	case time.February:
		if isLeapYear(year) {
			return 29
		}
		return 28
	case time.April, time.June, time.September, time.November:
		return 30
	default:
		return 31
	}
}

// isLeapYear reports whether year is a leap year in the Gregorian calendar.
func isLeapYear(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}

// IsValid reports whether d is a real calendar date (not the zero value).
func (d Date) IsValid() bool { return validDate(d.year, d.month, d.day) }

// Year returns the calendar year of d, or 0 for the zero value.
func (d Date) Year() int { return d.year }

// Month returns the calendar month of d, or 0 for the zero value.
func (d Date) Month() time.Month { return d.month }

// Day returns the day of the month of d, or 0 for the zero value.
func (d Date) Day() int { return d.day }

// String returns d as YYYY-MM-DD, or "" for the zero value.
func (d Date) String() string {
	if !d.IsValid() {
		return ""
	}
	return fmt.Sprintf("%04d-%02d-%02d", d.year, int(d.month), d.day)
}

// In returns midnight at the start of d in loc, so the caller always chooses
// the time zone explicitly. The zero value or a nil loc returns an error.
func (d Date) In(loc *time.Location) (time.Time, error) {
	if !d.IsValid() {
		return time.Time{}, fmt.Errorf("%w: zero date has no time", ErrInvalidDate)
	}
	if loc == nil {
		return time.Time{}, ErrNilLocation
	}
	return time.Date(d.year, d.month, d.day, 0, 0, 0, 0, loc), nil
}

// Weekday returns the day of the week of d, or Sunday for the zero value.
// Use [Date.IsValid] first when the distinction matters.
func (d Date) Weekday() time.Weekday {
	if !d.IsValid() {
		return time.Sunday
	}
	return time.Date(d.year, d.month, d.day, 0, 0, 0, 0, time.UTC).Weekday()
}

// Compare returns -1, 0, or 1 as d is before, equal to, or after other.
// The zero value sorts before every valid date.
func (d Date) Compare(other Date) int {
	switch {
	case d.year != other.year:
		return compareInt(d.year, other.year)
	case d.month != other.month:
		return compareInt(int(d.month), int(other.month))
	default:
		return compareInt(d.day, other.day)
	}
}

// compareInt returns -1, 0, or 1 as a compares to b.
func compareInt(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

// Equal reports whether d and other are the same calendar date.
func (d Date) Equal(other Date) bool { return d.Compare(other) == 0 }

// Before reports whether d is before other.
func (d Date) Before(other Date) bool { return d.Compare(other) < 0 }

// After reports whether d is after other.
func (d Date) After(other Date) bool { return d.Compare(other) > 0 }

// AddDays returns d shifted by n days (negative moves back), crossing month
// and year boundaries by the calendar. The zero value stays zero, and a
// result outside years 1 to 9999 returns the zero value.
func (d Date) AddDays(n int) Date {
	if !d.IsValid() {
		return Date{}
	}
	shifted := fromDays(daysFromCivil(d.year, d.month, d.day) + int64(n))
	if !shifted.IsValid() {
		return Date{}
	}
	return shifted
}

// AddMonths returns d shifted by n months (negative moves back). When the
// target month is shorter, the day clamps to its last day: January 31 plus
// one month is February 28 (or 29 in a leap year), and March 31 minus one
// month is also the last day of February. The result never rolls into the
// following month. The zero value stays zero, and a result outside years 1
// to 9999 returns the zero value.
func (d Date) AddMonths(n int) Date {
	if !d.IsValid() {
		return Date{}
	}
	total := (d.year*12 + int(d.month) - 1) + n
	year := total / 12
	monthIndex := total % 12
	if monthIndex < 0 {
		monthIndex += 12
		year--
	}
	month := time.Month(monthIndex + 1)
	day := d.day
	if last := daysInMonth(year, month); day > last {
		day = last
	}
	shifted := Date{year: year, month: month, day: day}
	if !shifted.IsValid() {
		return Date{}
	}
	return shifted
}

// daysFromCivil converts a calendar date to a day count since 1970-01-01,
// using the civil calendar algorithm so no time zone is involved.
func daysFromCivil(year int, month time.Month, day int) int64 {
	y := int64(year)
	m := int64(month)
	if m <= 2 {
		y--
	}
	era := floorDiv(y, 400)
	yoe := y - era*400
	mp := m - 3
	if m <= 2 {
		mp = m + 9
	}
	doy := (153*mp+2)/5 + int64(day) - 1
	doe := yoe*365 + yoe/4 - yoe/100 + doy
	return era*146097 + doe - 719468
}

// fromDays converts a day count since 1970-01-01 back to a calendar date.
func fromDays(days int64) Date {
	z := days + 719468
	era := floorDiv(z, 146097)
	doe := z - era*146097
	yoe := (doe - doe/1460 + doe/36524 - doe/146096) / 365
	year := yoe + era*400
	doy := doe - (365*yoe + yoe/4 - yoe/100)
	mp := (5*doy + 2) / 153
	day := doy - (153*mp+2)/5 + 1
	month := mp + 3
	if mp >= 10 {
		month = mp - 9
	}
	if month <= 2 {
		year++
	}
	return Date{year: int(year), month: time.Month(month), day: int(day)}
}

// floorDiv divides a by b rounding toward negative infinity.
func floorDiv(a, b int64) int64 {
	quotient := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		quotient--
	}
	return quotient
}

// MarshalJSON encodes d as a JSON string, such as "2026-12-31". The zero
// value encodes as null, keeping "no date" distinct from a valid date.
func (d Date) MarshalJSON() ([]byte, error) {
	if !d.IsValid() {
		return []byte("null"), nil
	}
	return json.Marshal(d.String())
}

// UnmarshalJSON decodes a JSON string in YYYY-MM-DD form into d. Following
// standard encoding/json convention, JSON null is a no-op (leaves d unchanged
// and returns nil; on a fresh value field, d remains the invalid zero date).
// The empty string decodes to the zero value ("no date"); any other malformed
// value returns [ErrInvalidDate].
func (d *Date) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	var text string
	if err := json.Unmarshal(trimmed, &text); err != nil {
		return fmt.Errorf("%w: %s", ErrInvalidDate, strings.TrimSpace(string(trimmed)))
	}
	if text == "" {
		*d = Date{}
		return nil
	}
	parsed, err := ParseDate(text)
	if err != nil {
		return err
	}
	*d = parsed
	return nil
}

// MarshalText encodes d as YYYY-MM-DD, or "" for the zero value.
func (d Date) MarshalText() ([]byte, error) { return []byte(d.String()), nil }

// UnmarshalText decodes YYYY-MM-DD text into d. Empty text decodes to the
// zero value; other malformed text returns [ErrInvalidDate].
func (d *Date) UnmarshalText(text []byte) error {
	if len(text) == 0 {
		*d = Date{}
		return nil
	}
	parsed, err := ParseDate(string(text))
	if err != nil {
		return err
	}
	*d = parsed
	return nil
}

// QueryValue returns d for a URL query value: YYYY-MM-DD, or "" for the zero
// value so callers can omit the parameter when it is empty.
func (d Date) QueryValue() string { return d.String() }

// ParseDateQuery parses a URL query value. Empty text returns the zero value
// with no error ("parameter absent"); other text must be strict YYYY-MM-DD.
func ParseDateQuery(text string) (Date, error) {
	if text == "" {
		return Date{}, nil
	}
	return ParseDate(text)
}
