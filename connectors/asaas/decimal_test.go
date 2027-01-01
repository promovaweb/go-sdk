package asaas

import (
	"encoding/json"
	"errors"
	"testing"
)

// TestDecimalParseAndPreservation verifies ParseDecimal, String, IsZero,
// Equal, Compare, and invalid literal rejection without using float64.
func TestDecimalParseAndPreservation(t *testing.T) {
	t.Parallel()

	d1, err := ParseDecimal("2.500")
	if err != nil {
		t.Fatalf("ParseDecimal(2.500): %v", err)
	}
	if d1.String() != "2.500" {
		t.Fatalf("String() = %q, want 2.500", d1.String())
	}
	if d1.IsZero() {
		t.Fatal("expected 2.500 not to be zero")
	}

	d2, err := ParseDecimal("2.5")
	if err != nil {
		t.Fatalf("ParseDecimal(2.5): %v", err)
	}
	if !d1.Equal(d2) || d1.Compare(d2) != 0 {
		t.Fatalf("expected 2.500 == 2.5")
	}

	d3, err := ParseDecimal("10.555")
	if err != nil {
		t.Fatalf("ParseDecimal(10.555): %v", err)
	}
	if d1.Compare(d3) >= 0 || d3.Compare(d1) <= 0 {
		t.Fatalf("expected 2.500 < 10.555")
	}

	zero, err := ParseDecimal("0.000")
	if err != nil {
		t.Fatalf("ParseDecimal(0.000): %v", err)
	}
	if !zero.IsZero() || zero.String() != "0.000" {
		t.Fatalf("zero = %q (IsZero=%v)", zero.String(), zero.IsZero())
	}

	var empty Decimal
	if !empty.IsZero() || empty.String() != "" {
		t.Fatalf("empty = %q (IsZero=%v)", empty.String(), empty.IsZero())
	}
	if empty.Compare(empty) != 0 || empty.Compare(zero) >= 0 || zero.Compare(empty) <= 0 {
		t.Fatal("empty Decimal comparison failed")
	}
	if !empty.Equal(Decimal{}) || empty.Equal(zero) {
		t.Fatal("empty Decimal equality failed")
	}

	for _, bad := range []string{"", " ", "abc", "1/2", "1_000", "0x10", "1.2.3", "1e", "1e+", ".", "+"} {
		if _, parseErr := ParseDecimal(bad); !errors.Is(parseErr, ErrInvalidDecimal) {
			t.Fatalf("ParseDecimal(%q) err = %v, want ErrInvalidDecimal", bad, parseErr)
		}
	}
}

// TestDecimalJSONAndText verifies JSON and text round-trips, exact text
// preservation, canonical JSON number output, and null rejection.
func TestDecimalJSONAndText(t *testing.T) {
	t.Parallel()

	type rate struct {
		// Percent is an exact decimal percentage.
		Percent Decimal `json:"percent"`
		// Optional is an optional decimal pointer.
		Optional *Decimal `json:"optional,omitempty"`
	}

	var got rate
	if err := json.Unmarshal([]byte(`{"percent":1.995,"optional":"0.3333"}`), &got); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if got.Percent.String() != "1.995" {
		t.Fatalf("Percent = %q, want 1.995", got.Percent.String())
	}
	if got.Optional == nil || got.Optional.String() != "0.3333" {
		t.Fatalf("Optional = %v, want 0.3333", got.Optional)
	}

	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(raw) != `{"percent":1.995,"optional":0.3333}` {
		t.Fatalf("Marshal = %s", raw)
	}

	// Leading '+' and '.5' and '007' must marshal as valid RFC 8259 JSON numbers.
	for _, tc := range []struct {
		in   string
		want string
	}{
		{"+2.5", "2.5"},
		{".5", "0.5"},
		{"-.5", "-0.5"},
		{"007.25", "7.25"},
		{"000", "0"},
		{"1e-3", "1e-3"},
	} {
		d, parseErr := ParseDecimal(tc.in)
		if parseErr != nil {
			t.Fatalf("ParseDecimal(%q): %v", tc.in, parseErr)
		}
		b, marshalErr := json.Marshal(d)
		if marshalErr != nil {
			t.Fatalf("Marshal(%q): %v", tc.in, marshalErr)
		}
		if string(b) != tc.want {
			t.Fatalf("Marshal(%q) = %s, want %s", tc.in, b, tc.want)
		}
	}

	// Zero value marshals as null.
	zeroBytes, err := json.Marshal(Decimal{})
	if err != nil || string(zeroBytes) != "null" {
		t.Fatalf("zero Marshal = (%s, %v), want null", zeroBytes, err)
	}

	// JSON null is a no-op on Decimal (leaves fresh field empty and preserves
	// pre-populated values), and sets *Decimal to nil.
	var emptyDec rate
	if unmarshalErr := json.Unmarshal([]byte(`{"percent":null}`), &emptyDec); unmarshalErr != nil {
		t.Fatalf("null into fresh Decimal err = %v, want nil", unmarshalErr)
	}
	if !emptyDec.Percent.IsZero() {
		t.Fatalf("null into fresh Decimal = %q, want empty", emptyDec.Percent.String())
	}
	d325, _ := ParseDecimal("3.25")
	existingDec := rate{Percent: d325}
	if unmarshalErr := json.Unmarshal([]byte(`{"percent":null}`), &existingDec); unmarshalErr != nil {
		t.Fatalf("null into existing Decimal err = %v, want nil", unmarshalErr)
	}
	if existingDec.Percent.String() != "3.25" {
		t.Fatalf("null altered existing Decimal: got %q, want 3.25", existingDec.Percent.String())
	}
	var nullOpt rate
	if unmarshalErr := json.Unmarshal([]byte(`{"percent":1.5,"optional":null}`), &nullOpt); unmarshalErr != nil {
		t.Fatalf("null into *Decimal err = %v", unmarshalErr)
	}
	if nullOpt.Optional != nil {
		t.Fatalf("expected nil Optional, got %v", nullOpt.Optional)
	}

	// Text round-trip.
	txt, err := got.Percent.MarshalText()
	if err != nil || string(txt) != "1.995" {
		t.Fatalf("MarshalText = (%q, %v)", txt, err)
	}
	var fromText Decimal
	if err := fromText.UnmarshalText(txt); err != nil || fromText.String() != "1.995" {
		t.Fatalf("UnmarshalText = (%q, %v)", fromText.String(), err)
	}
	if err := fromText.UnmarshalText(nil); err != nil || !fromText.IsZero() {
		t.Fatalf("UnmarshalText(nil) = (%q, %v)", fromText.String(), err)
	}
}
