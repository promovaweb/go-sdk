package asaas

import (
	"encoding/json"
	"errors"
	"testing"
	"time"
)

// TestDateParseAndValidation verifies strict YYYY-MM-DD calendar validation
// including leap years and impossible dates such as February 30.
func TestDateParseAndValidation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    string
		wantErr error
	}{
		{name: "standard", input: "2026-12-31", want: "2026-12-31"},
		{name: "leap day", input: "2024-02-29", want: "2024-02-29"},
		{name: "non-leap feb 29", input: "2025-02-29", wantErr: ErrInvalidDate},
		{name: "feb 30", input: "2026-02-30", wantErr: ErrInvalidDate},
		{name: "month 13", input: "2026-13-01", wantErr: ErrInvalidDate},
		{name: "empty", input: "", wantErr: ErrEmptyDate},
		{name: "timestamp rejected", input: "2026-12-31T00:00:00Z", wantErr: ErrInvalidDate},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			d, err := ParseDate(tc.input)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("ParseDate(%q) err = %v, want %v", tc.input, err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseDate(%q) unexpected err: %v", tc.input, err)
			}
			if d.String() != tc.want {
				t.Fatalf("String() = %q, want %q", d.String(), tc.want)
			}
		})
	}
}

// TestDateArithmeticAndTime verifies AddDays, AddMonths clamping, In(loc), and
// comparisons.
func TestDateArithmeticAndTime(t *testing.T) {
	t.Parallel()

	d, err := NewDate(2026, time.January, 31)
	if err != nil {
		t.Fatalf("NewDate: %v", err)
	}
	if got := d.AddMonths(1).String(); got != "2026-02-28" {
		t.Fatalf("Jan 31 + 1 month = %q, want 2026-02-28", got)
	}
	if got := d.AddDays(1).String(); got != "2026-02-01" {
		t.Fatalf("Jan 31 + 1 day = %q, want 2026-02-01", got)
	}
	if !d.Before(d.AddDays(1)) || !d.AddDays(1).After(d) || !d.Equal(d) {
		t.Fatal("comparison helpers returned unexpected result")
	}

	if _, inErr := d.In(nil); !errors.Is(inErr, ErrNilLocation) {
		t.Fatalf("In(nil) err = %v, want ErrNilLocation", inErr)
	}
	ts, err := d.In(time.UTC)
	if err != nil || ts.Year() != 2026 || ts.Month() != time.January || ts.Day() != 31 {
		t.Fatalf("In(UTC) = (%v, %v)", ts, err)
	}

	var zero Date
	if zero.IsValid() || zero.String() != "" {
		t.Fatalf("zero date should be invalid and empty")
	}
	if _, zeroErr := zero.In(time.UTC); !errors.Is(zeroErr, ErrInvalidDate) {
		t.Fatalf("zero.In(UTC) err = %v, want ErrInvalidDate", zeroErr)
	}
}

// TestDateJSONAndQuery verifies JSON encoding/decoding of valid dates, null,
// empty strings, and query helpers.
func TestDateJSONAndQuery(t *testing.T) {
	t.Parallel()

	type payload struct {
		DueDate Date `json:"dueDate"`
	}
	var p payload
	if err := json.Unmarshal([]byte(`{"dueDate":"2026-12-31"}`), &p); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if p.DueDate.String() != "2026-12-31" {
		t.Fatalf("DueDate = %q, want 2026-12-31", p.DueDate.String())
	}

	// JSON null is a no-op: preserves an existing value and leaves a fresh
	// field invalid.
	if err := json.Unmarshal([]byte(`{"dueDate":null}`), &p); err != nil || p.DueDate.String() != "2026-12-31" {
		t.Fatalf("null unmarshal into existing = (%v, %v), want 2026-12-31", p.DueDate, err)
	}
	var fresh payload
	if err := json.Unmarshal([]byte(`{"dueDate":null}`), &fresh); err != nil || fresh.DueDate.IsValid() {
		t.Fatalf("null unmarshal into fresh = (%v, %v), want zero date", fresh.DueDate, err)
	}
	if err := json.Unmarshal([]byte(`{"dueDate":""}`), &p); err != nil || p.DueDate.IsValid() {
		t.Fatalf("empty unmarshal = (%v, %v), want zero date", p.DueDate, err)
	}

	raw, err := json.Marshal(payload{})
	if err != nil || string(raw) != `{"dueDate":null}` {
		t.Fatalf("Marshal zero = (%s, %v), want {\"dueDate\":null}", raw, err)
	}

	qDate, err := ParseDateQuery("")
	if err != nil || qDate.IsValid() {
		t.Fatalf("ParseDateQuery(\"\") = (%v, %v), want zero", qDate, err)
	}
	qDate, err = ParseDateQuery("2026-12-31")
	if err != nil || qDate.QueryValue() != "2026-12-31" {
		t.Fatalf("ParseDateQuery valid = (%v, %v)", qDate, err)
	}
}
