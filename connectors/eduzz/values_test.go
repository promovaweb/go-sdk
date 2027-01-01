package eduzz

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

// TestDecimalAndMoney verifies exact decimal parsing, marshaling, null
// handling, and invalid value rejection without float64.
func TestDecimalAndMoney(t *testing.T) {
	t.Parallel()

	d, err := NewDecimal(" 199.90 ")
	if err != nil || d.String() != "199.90" || d.IsZero() {
		t.Fatalf("NewDecimal(199.90) = (%q, %v)", d, err)
	}
	if _, err := NewDecimal("-10.5e+2"); err != nil {
		t.Fatalf("NewDecimal(-10.5e+2) error = %v", err)
	}
	if !Decimal("").IsZero() {
		t.Fatal("empty Decimal should be zero")
	}

	for _, bad := range []string{"", "-", "abc", "12.", ".5", "1e", "1e+", "1.2.3"} {
		if _, err := NewDecimal(bad); err == nil {
			t.Errorf("NewDecimal(%q) succeeded, want error", bad)
		}
	}

	// Marshal empty -> 0, valid -> raw JSON number, invalid -> error.
	if b, err := Decimal("").MarshalJSON(); err != nil || string(b) != "0" {
		t.Fatalf("MarshalJSON(empty) = (%s, %v)", string(b), err)
	}
	if b, err := Decimal("42.50").MarshalJSON(); err != nil || string(b) != "42.50" {
		t.Fatalf("MarshalJSON(42.50) = (%s, %v)", string(b), err)
	}
	if _, err := Decimal("bad").MarshalJSON(); err == nil {
		t.Fatal("MarshalJSON(bad) succeeded, want error")
	}

	// Unmarshal number, numeric string, empty string, null, and invalid inputs.
	var got Decimal
	if err := json.Unmarshal([]byte(`123.45`), &got); err != nil || got != "123.45" {
		t.Fatalf("Unmarshal number = (%q, %v)", got, err)
	}
	if err := json.Unmarshal([]byte(`"67.89"`), &got); err != nil || got != "67.89" {
		t.Fatalf("Unmarshal string = (%q, %v)", got, err)
	}
	if err := json.Unmarshal([]byte(`null`), &got); err != nil || got != "67.89" {
		t.Fatalf("Unmarshal null = (%q, %v)", got, err)
	}
	if err := json.Unmarshal([]byte(`""`), &got); err != nil || got != "" {
		t.Fatalf("Unmarshal empty string = (%q, %v)", got, err)
	}
	if err := (&got).UnmarshalJSON([]byte("   ")); err == nil {
		t.Fatal("UnmarshalJSON(blank) succeeded, want error")
	}
	if err := (&got).UnmarshalJSON([]byte(`"unterminated`)); err == nil {
		t.Fatal("UnmarshalJSON(unterminated string) succeeded, want error")
	}
	if err := json.Unmarshal([]byte(`"not-a-num"`), &got); err == nil {
		t.Fatal("Unmarshal invalid numeric string succeeded, want error")
	}
	if err := json.Unmarshal([]byte(`true`), &got); err == nil {
		t.Fatal("Unmarshal bool into Decimal succeeded, want error")
	}
}

// TestFormatUTC verifies that non-UTC timestamps are always formatted in UTC
// with the mandatory "Z" suffix required by Eduzz date filters.
func TestFormatUTC(t *testing.T) {
	t.Parallel()

	brt := time.FixedZone("BRT", -3*3600)
	ts := time.Date(2027, 1, 1, 10, 30, 0, 0, brt)
	got := FormatUTC(ts)
	want := "2027-01-01T13:30:00Z"
	if got != want {
		t.Fatalf("FormatUTC() = %q, want %q", got, want)
	}
}

// TestEduzzErrorFormatAndRedaction verifies HTTP 422 ErrUnprocessableEntity,
// APIError.Link, ErrorItem.Data, and secret redaction across Link and Data.
func TestEduzzErrorFormatAndRedaction(t *testing.T) {
	t.Parallel()

	secret := "eduzz_secret_token_987654"
	body := []byte(`{
		"message": "Saldo insuficiente para ` + secret + `",
		"code": "TRF_001",
		"link": "https://developers.eduzz.com/error?t=` + secret + `",
		"errors": [
			{"field": "amount", "message": "saldo insuficiente", "data": {"token": "` + secret + `", "requested": 120}}
		]
	}`)
	apiErr := parseAPIError(http.StatusUnprocessableEntity, make(http.Header), body, "req_1", time.Now(), secret)
	if !errors.Is(apiErr, ErrUnprocessableEntity) {
		t.Fatalf("expected ErrUnprocessableEntity, got %v", apiErr)
	}
	if strings.Contains(apiErr.Message, secret) ||
		strings.Contains(apiErr.Link, secret) ||
		strings.Contains(string(apiErr.Body), secret) ||
		len(apiErr.Errors) != 1 ||
		strings.Contains(string(apiErr.Errors[0].Data), secret) {
		t.Fatalf("secret leaked in parsed Eduzz APIError: %+v", apiErr)
	}
	if isRetryableError(t.Context(), ErrWriteResponseUnreadable) {
		t.Fatal("ErrWriteResponseUnreadable must never be retryable")
	}
}
