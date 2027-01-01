package tasks_test

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	tasks "github.com/promovaweb/go-sdk/connectors/composio/google-tasks"
)

// TestDateConstructorsAndValidation verifies NewDate, zero-value behavior, and Gregorian calendar validation.
func TestDateConstructorsAndValidation(t *testing.T) {
	t.Parallel()

	d, err := tasks.NewDate(2027, time.January, 1)
	if err != nil {
		t.Fatalf("NewDate returned unexpected error: %v", err)
	}
	if d.IsZero() || !d.Valid() {
		t.Fatalf("expected valid non-zero date, got %+v", d)
	}
	if got := d.String(); got != "2027-01-01" {
		t.Fatalf("String() = %q, want 2027-01-01", got)
	}
	if got := d.RFC3339MidnightUTC(); got != "2027-01-01T00:00:00Z" {
		t.Fatalf("RFC3339MidnightUTC() = %q, want 2027-01-01T00:00:00Z", got)
	}

	var zero tasks.Date
	if !zero.IsZero() || zero.Valid() {
		t.Fatalf("zero date should be IsZero and not Valid")
	}
	if zero.String() != "" || zero.RFC3339MidnightUTC() != "" {
		t.Fatalf("zero date formatting should be empty")
	}

	invalidCases := []struct {
		year  int
		month time.Month
		day   int
	}{
		{0, time.January, 1},
		{10000, time.January, 1},
		{2027, 0, 1},
		{2027, 13, 1},
		{2027, time.January, 0},
		{2027, time.January, 32},
		{2027, time.February, 29}, // 2027 is not a leap year
		{2027, time.April, 31},
	}
	for _, tc := range invalidCases {
		if _, err := tasks.NewDate(tc.year, tc.month, tc.day); !errors.Is(err, tasks.ErrInvalidDate) {
			t.Errorf("NewDate(%d, %d, %d) error = %v, want ErrInvalidDate", tc.year, tc.month, tc.day, err)
		}
	}

	// Leap year 2028-02-29 is valid.
	if _, err := tasks.NewDate(2028, time.February, 29); err != nil {
		t.Fatalf("NewDate leap day failed: %v", err)
	}
}

// TestDateFromTimePreservesLocalCalendarDay ensures DateFromTime never shifts calendar days via UTC conversion.
func TestDateFromTimePreservesLocalCalendarDay(t *testing.T) {
	t.Parallel()

	// Late night in Sao Paulo (UTC-3): UTC is already 2027-01-02, but calendar date must stay 2027-01-01.
	brt := time.FixedZone("BRT", -3*60*60)
	lateLocal := time.Date(2027, time.January, 1, 23, 45, 0, 0, brt)
	if got := tasks.DateFromTime(lateLocal).String(); got != "2027-01-01" {
		t.Fatalf("DateFromTime(BRT 23:45) = %q, want 2027-01-01", got)
	}

	// Early morning in UTC+14: UTC is still 2026-12-31, but calendar date must stay 2027-01-01.
	kiritimati := time.FixedZone("LINT", 14*60*60)
	earlyLocal := time.Date(2027, time.January, 1, 0, 15, 0, 0, kiritimati)
	if got := tasks.DateFromTime(earlyLocal).String(); got != "2027-01-01" {
		t.Fatalf("DateFromTime(LINT 00:15) = %q, want 2027-01-01", got)
	}
}

// TestParseDate checks YYYY-MM-DD and RFC 3339 date parsing and invalid inputs.
func TestParseDate(t *testing.T) {
	t.Parallel()

	valid := map[string]string{
		"2027-01-01":                    "2027-01-01",
		" 2027-01-01 ":                  "2027-01-01",
		"2027-01-01T00:00:00.000Z":      "2027-01-01",
		"2027-01-01T23:59:59-03:00":     "2027-01-01",
		"2027-01-01T00:00:00Z":          "2027-01-01",
		"2028-02-29T12:30:00.12345678Z": "2028-02-29",
	}
	for in, want := range valid {
		got, err := tasks.ParseDate(in)
		if err != nil {
			t.Errorf("ParseDate(%q) unexpected error: %v", in, err)
			continue
		}
		if got.String() != want {
			t.Errorf("ParseDate(%q) = %q, want %q", in, got.String(), want)
		}
	}

	invalid := []string{
		"",
		"2027-01",
		"2027/01/01",
		"2027-01-01 00:00:00",
		"2027-01-01Tnot-a-time",
		"abcd-01-01",
		"2027-ab-01",
		"2027-01-ab",
		"2027-02-30",
	}
	for _, in := range invalid {
		if _, err := tasks.ParseDate(in); !errors.Is(err, tasks.ErrInvalidDate) {
			t.Errorf("ParseDate(%q) error = %v, want ErrInvalidDate", in, err)
		}
	}
}

// TestDateCompareAndJSON verifies Date ordering and JSON marshaling/unmarshaling.
func TestDateCompareAndJSON(t *testing.T) {
	t.Parallel()

	d1 := tasks.Date{Year: 2026, Month: time.December, Day: 31}
	d2 := tasks.Date{Year: 2027, Month: time.January, Day: 1}
	d3 := tasks.Date{Year: 2027, Month: time.February, Day: 1}
	d4 := tasks.Date{Year: 2027, Month: time.February, Day: 2}

	if d1.Compare(d2) != -1 || d2.Compare(d1) != 1 {
		t.Fatalf("year comparison failed")
	}
	if d2.Compare(d3) != -1 || d3.Compare(d2) != 1 {
		t.Fatalf("month comparison failed")
	}
	if d3.Compare(d4) != -1 || d4.Compare(d3) != 1 {
		t.Fatalf("day comparison failed")
	}
	if d2.Compare(d2) != 0 {
		t.Fatalf("equal comparison failed")
	}

	b, err := json.Marshal(d2)
	if err != nil || string(b) != `"2027-01-01"` {
		t.Fatalf("MarshalJSON = %s, %v", string(b), err)
	}

	var zero tasks.Date
	b, err = json.Marshal(zero)
	if err != nil || string(b) != "null" {
		t.Fatalf("MarshalJSON zero = %s, %v", string(b), err)
	}

	bad := tasks.Date{Year: 2027, Month: time.February, Day: 30}
	if _, err := json.Marshal(bad); !errors.Is(err, tasks.ErrInvalidDate) {
		t.Fatalf("MarshalJSON invalid error = %v, want ErrInvalidDate", err)
	}

	var parsed tasks.Date
	if err := json.Unmarshal([]byte(`"2027-01-01T00:00:00Z"`), &parsed); err != nil {
		t.Fatalf("UnmarshalJSON failed: %v", err)
	}
	if parsed != d2 {
		t.Fatalf("UnmarshalJSON = %+v, want %+v", parsed, d2)
	}

	if err := json.Unmarshal([]byte(`null`), &parsed); err != nil || !parsed.IsZero() {
		t.Fatalf("UnmarshalJSON null = %+v, %v", parsed, err)
	}

	if err := json.Unmarshal([]byte(`123`), &parsed); !errors.Is(err, tasks.ErrInvalidDate) {
		t.Fatalf("UnmarshalJSON non-string = %v, want ErrInvalidDate", err)
	}

	if err := json.Unmarshal([]byte(`"2027-02-30"`), &parsed); !errors.Is(err, tasks.ErrInvalidDate) {
		t.Fatalf("UnmarshalJSON invalid date = %v, want ErrInvalidDate", err)
	}
}
