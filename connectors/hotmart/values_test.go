package hotmart

import (
	"encoding/json"
	"errors"
	"testing"
	"time"
)

// TestDecimalAndMoney verifies exact decimal parsing, formatting, JSON
// marshaling/unmarshaling (including null and scientific notation), and
// validation without float64.
func TestDecimalAndMoney(t *testing.T) {
	t.Parallel()

	d, err := NewDecimal(" 235.76 ")
	if err != nil || d.String() != "235.76" || d.IsZero() {
		t.Fatalf("NewDecimal = %q, %v", d, err)
	}
	if d2, err := NewDecimal("-0.5e+2"); err != nil || d2 != "-0.5e+2" {
		t.Fatalf("NewDecimal scientific = %q, %v", d2, err)
	}
	if d3, err := NewDecimal("1E-3"); err != nil || d3 != "1E-3" {
		t.Fatalf("NewDecimal E- = %q, %v", d3, err)
	}
	for _, bad := range []string{"", "-", "abc", "1.", "1e", "1e+", "01", ".5"} {
		if _, err := NewDecimal(bad); err == nil {
			t.Errorf("NewDecimal(%q) succeeded, want error", bad)
		}
	}

	if got := DecimalFromCents(23576); got != "235.76" {
		t.Fatalf("DecimalFromCents(23576) = %q", got)
	}
	if got := DecimalFromCents(-5); got != "-0.05" {
		t.Fatalf("DecimalFromCents(-5) = %q", got)
	}

	// MarshalJSON: empty -> null, valid -> JSON number, invalid -> error.
	if b, err := Decimal("").MarshalJSON(); err != nil || string(b) != "null" {
		t.Fatalf("MarshalJSON empty = %s, %v", b, err)
	}
	if b, err := Decimal("19.90").MarshalJSON(); err != nil || string(b) != "19.90" {
		t.Fatalf("MarshalJSON 19.90 = %s, %v", b, err)
	}
	if _, err := Decimal("bad").MarshalJSON(); err == nil {
		t.Fatal("expected error marshaling invalid Decimal")
	}

	// UnmarshalJSON: null, number, string, empty string, invalid string, invalid token.
	var dec Decimal
	if err := json.Unmarshal([]byte(`null`), &dec); err != nil || dec != "" {
		t.Fatalf("Unmarshal null = %q, %v", dec, err)
	}
	if err := json.Unmarshal([]byte(`123.45`), &dec); err != nil || dec != "123.45" {
		t.Fatalf("Unmarshal number = %q, %v", dec, err)
	}
	if err := json.Unmarshal([]byte(`"99.95"`), &dec); err != nil || dec != "99.95" {
		t.Fatalf("Unmarshal string = %q, %v", dec, err)
	}
	if err := json.Unmarshal([]byte(`""`), &dec); err != nil || dec != "" {
		t.Fatalf("Unmarshal empty string = %q, %v", dec, err)
	}
	if err := json.Unmarshal([]byte(`"bad"`), &dec); err == nil {
		t.Fatal("expected error unmarshaling invalid decimal string")
	}
	if err := dec.UnmarshalJSON([]byte(`"unterminated`)); err == nil {
		t.Fatal("expected error unmarshaling broken JSON string")
	}
	if err := dec.UnmarshalJSON([]byte(`true`)); err == nil {
		t.Fatal("expected error unmarshaling bool")
	}
	if err := dec.UnmarshalJSON(nil); err != nil || dec != "" {
		t.Fatalf("UnmarshalJSON(nil) = %q, %v", dec, err)
	}
}

// TestEpochMillisAndFilterValidation covers EpochMillis construction, JSON
// encoding/decoding (including null, int64, numeric string, RFC3339), and
// unambiguous Unix seconds rejection in filter validation.
func TestEpochMillisAndFilterValidation(t *testing.T) {
	t.Parallel()

	zero := NewEpochMillis(time.Time{})
	if !zero.IsZero() || zero.UnixMilli() != 0 || zero.String() != "" || !zero.Time().IsZero() {
		t.Fatalf("zero EpochMillis = %+v", zero)
	}
	if b, err := zero.MarshalJSON(); err != nil || string(b) != "null" {
		t.Fatalf("zero MarshalJSON = %s, %v", b, err)
	}

	ts := time.Date(2027, 1, 1, 12, 30, 0, 123_456_789, time.UTC)
	em := NewEpochMillis(ts)
	if em.IsZero() || em.UnixMilli() != ts.UnixMilli() || em.String() == "" || em.Time().Nanosecond() != 123_000_000 {
		t.Fatalf("NewEpochMillis = %+v", em)
	}
	b, err := json.Marshal(em)
	if err != nil {
		t.Fatalf("Marshal EpochMillis: %v", err)
	}

	var decoded EpochMillis
	if err := json.Unmarshal(b, &decoded); err != nil || decoded.UnixMilli() != em.UnixMilli() {
		t.Fatalf("Unmarshal int = %+v, %v", decoded, err)
	}
	if err := json.Unmarshal([]byte(`null`), &decoded); err != nil || !decoded.IsZero() {
		t.Fatalf("Unmarshal null = %+v, %v", decoded, err)
	}
	if err := decoded.UnmarshalJSON(nil); err != nil || !decoded.IsZero() {
		t.Fatalf("UnmarshalJSON(nil) = %+v, %v", decoded, err)
	}
	if err := json.Unmarshal([]byte(`""`), &decoded); err != nil || !decoded.IsZero() {
		t.Fatalf("Unmarshal empty string = %+v, %v", decoded, err)
	}
	if err := json.Unmarshal([]byte(`"1700000000000"`), &decoded); err != nil || decoded.UnixMilli() != 1700000000000 {
		t.Fatalf("Unmarshal numeric string = %+v, %v", decoded, err)
	}
	if err := json.Unmarshal([]byte(`"2027-01-01T12:00:00Z"`), &decoded); err != nil || decoded.Time().Year() != 2027 {
		t.Fatalf("Unmarshal RFC3339 = %+v, %v", decoded, err)
	}
	if err := json.Unmarshal([]byte(`"not-a-date"`), &decoded); err == nil {
		t.Fatal("expected error for invalid timestamp string")
	}
	if err := decoded.UnmarshalJSON([]byte(`"unterminated`)); err == nil {
		t.Fatal("expected error for broken JSON string")
	}
	if err := decoded.UnmarshalJSON([]byte(`{}`)); err == nil {
		t.Fatal("expected error for object")
	}

	// Filter validation: rejects unambiguous Unix seconds (1e9..1e10) and negatives.
	if err := validateFilterMillis("start_date", EpochMillis{}); err != nil {
		t.Fatalf("zero filter failed: %v", err)
	}
	if err := validateFilterMillis("start_date", EpochMillisFromUnixMilli(1700000000000)); err != nil {
		t.Fatalf("valid ms filter failed: %v", err)
	}
	if err := validateFilterMillis("start_date", EpochMillisFromUnixMilli(1656633600)); !errors.Is(err, ErrSecondsTimestamp) {
		t.Fatalf("seconds filter err = %v, want ErrSecondsTimestamp", err)
	}
	if err := validateFilterMillis("start_date", EpochMillisFromUnixMilli(-100)); err == nil {
		t.Fatal("expected error for negative timestamp")
	}
}
