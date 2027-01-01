package orkesio

import (
	"encoding/json"
	"testing"
)

// TestMillies verifies Millies parsing, formatting, and JSON digit-string round-trips.
func TestMillies(t *testing.T) {
	m, err := NewMillies(19990)
	if err != nil {
		t.Fatalf("NewMillies: %v", err)
	}
	if m.String() != "19990" {
		t.Fatalf("String() = %q, want 19990", m.String())
	}
	if _, negErr := NewMillies(-1); negErr == nil {
		t.Fatal("NewMillies(-1) succeeded, want error")
	}

	parsed, err := ParseMillies("19990")
	if err != nil || parsed != 19990 {
		t.Fatalf("ParseMillies = (%v, %v)", parsed, err)
	}
	for _, bad := range []string{"", "19.99", "-10", "abc", "1234567890123456789"} {
		if _, parseErr := ParseMillies(bad); parseErr == nil {
			t.Fatalf("ParseMillies(%q) succeeded, want error", bad)
		}
	}

	// JSON round-trip encodes as digit string.
	raw, err := json.Marshal(m)
	if err != nil || string(raw) != `"19990"` {
		t.Fatalf("MarshalJSON = (%s, %v), want \"19990\"", raw, err)
	}
	var neg Millies = -5
	if _, err := json.Marshal(neg); err == nil {
		t.Fatal("MarshalJSON negative succeeded, want error")
	}

	var decoded Millies
	if err := json.Unmarshal([]byte(`"25000"`), &decoded); err != nil || decoded != 25000 {
		t.Fatalf("Unmarshal string = (%v, %v)", decoded, err)
	}
	if err := json.Unmarshal([]byte(`30000`), &decoded); err != nil || decoded != 30000 {
		t.Fatalf("Unmarshal int = (%v, %v)", decoded, err)
	}
	// Per encoding/json convention, null leaves the existing value unchanged.
	if err := json.Unmarshal([]byte(`null`), &decoded); err != nil || decoded != 30000 {
		t.Fatalf("Unmarshal null = (%v, %v), want (30000, nil)", decoded, err)
	}
	for _, bad := range []string{`"bad"`, `12.34`, `"`, `{}`} {
		if err := decoded.UnmarshalJSON([]byte(bad)); err == nil {
			t.Fatalf("UnmarshalJSON(%s) succeeded, want error", bad)
		}
	}
}

// TestDecimalAmount verifies DecimalAmount validation and JSON number round-trips without float64.
func TestDecimalAmount(t *testing.T) {
	d, err := ParseDecimalAmount("49.90")
	if err != nil || d.String() != "49.90" {
		t.Fatalf("ParseDecimalAmount = (%q, %v)", d, err)
	}
	if _, intErr := ParseDecimalAmount("100"); intErr != nil {
		t.Fatalf("ParseDecimalAmount integer: %v", intErr)
	}
	for _, bad := range []string{"", "-10", "10.", ".5", "1.2.3", "12a"} {
		if _, parseErr := ParseDecimalAmount(bad); parseErr == nil {
			t.Fatalf("ParseDecimalAmount(%q) succeeded, want error", bad)
		}
	}

	// JSON round-trip encodes as JSON number (no quotes, no float64).
	raw, err := json.Marshal(d)
	if err != nil || string(raw) != `49.90` {
		t.Fatalf("MarshalJSON = (%s, %v), want 49.90", raw, err)
	}
	if _, err := json.Marshal(DecimalAmount("invalid")); err == nil {
		t.Fatal("MarshalJSON invalid succeeded, want error")
	}

	var decoded DecimalAmount
	if err := json.Unmarshal([]byte(`123.45`), &decoded); err != nil || decoded != "123.45" {
		t.Fatalf("Unmarshal number = (%q, %v)", decoded, err)
	}
	if err := json.Unmarshal([]byte(`"99.50"`), &decoded); err != nil || decoded != "99.50" {
		t.Fatalf("Unmarshal string = (%q, %v)", decoded, err)
	}
	// Per encoding/json convention, null leaves the existing value unchanged.
	if err := json.Unmarshal([]byte(`null`), &decoded); err != nil || decoded != "99.50" {
		t.Fatalf("Unmarshal null = (%q, %v), want (99.50, nil)", decoded, err)
	}
	for _, bad := range []string{`"bad"`, `"`, `true`} {
		if err := decoded.UnmarshalJSON([]byte(bad)); err == nil {
			t.Fatalf("UnmarshalJSON(%s) succeeded, want error", bad)
		}
	}
}
