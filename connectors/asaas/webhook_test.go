package asaas

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestWebhookVerifierTokenAndRotation verifies constant-time asaas-access-token
// verification, identical error messages for missing/empty/wrong headers, and
// zero-downtime token rotation via WithPreviousWebhookToken.
func TestWebhookVerifierTokenAndRotation(t *testing.T) {
	t.Parallel()

	current := NewSecret("whsec_current_token_example_1234567890")
	previous := NewSecret("whsec_previous_token_example_0987654321")

	v, err := NewWebhookVerifier(current, WithPreviousWebhookToken(previous))
	if err != nil {
		t.Fatalf("NewWebhookVerifier: %v", err)
	}

	payload := []byte(`{"id":"evt_001","event":"PAYMENT_RECEIVED","dateCreated":"2026-12-31 10:00:00","payment":{"id":"pay_001","value":129.90}}`)

	hCurrent := make(http.Header)
	hCurrent.Set(WebhookTokenHeader, current.Reveal())
	ev, err := v.Parse(payload, hCurrent)
	if err != nil {
		t.Fatalf("Parse current token: %v", err)
	}
	if ev.ID != "evt_001" || ev.Event != "PAYMENT_RECEIVED" || ev.DateCreated != "2026-12-31 10:00:00" {
		t.Fatalf("unexpected event: %+v", ev)
	}

	// Resource-specific object is preserved in Raw.
	var body struct {
		Payment struct {
			ID    string `json:"id"`
			Value Money  `json:"value"`
		} `json:"payment"`
	}
	if err := json.Unmarshal(ev.Raw, &body); err != nil {
		t.Fatalf("unmarshal Raw: %v", err)
	}
	if body.Payment.ID != "pay_001" || body.Payment.Value.Minor() != 12990 {
		t.Fatalf("unexpected payment in Raw: %+v", body.Payment)
	}

	// Previous token must also be accepted during rotation.
	hPrev := make(http.Header)
	hPrev.Set(WebhookTokenHeader, previous.Reveal())
	if _, err := v.Parse(payload, hPrev); err != nil {
		t.Fatalf("Parse previous token: %v", err)
	}

	// Missing, empty, and wrong headers must return identical ErrInvalidWebhookToken.
	hEmpty := make(http.Header)
	hEmpty.Set(WebhookTokenHeader, "")
	hWrong := make(http.Header)
	hWrong.Set(WebhookTokenHeader, "wrong_token")
	badHeaders := []http.Header{
		nil,
		{},
		hEmpty,
		hWrong,
	}
	var firstMsg string
	for i, h := range badHeaders {
		_, err := v.Parse(payload, h)
		if !errors.Is(err, ErrInvalidWebhookToken) {
			t.Fatalf("case %d: err = %v, want ErrInvalidWebhookToken", i, err)
		}
		if i == 0 {
			firstMsg = err.Error()
		} else if err.Error() != firstMsg {
			t.Fatalf("case %d: error message %q differs from %q", i, err.Error(), firstMsg)
		}
	}
}

// TestWebhookVerifierParseRequestAndLimits verifies HTTP request parsing,
// body size enforcement, and rejection of trailing JSON tokens.
func TestWebhookVerifierParseRequestAndLimits(t *testing.T) {
	t.Parallel()

	token := NewSecret("whsec_request_token_example_1234567890")
	v, err := NewWebhookVerifier(token, WithWebhookMaxBodyBytes(128))
	if err != nil {
		t.Fatalf("NewWebhookVerifier: %v", err)
	}

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhooks/asaas", strings.NewReader(`{"id":"evt_2","event":"UNKNOWN_FUTURE_EVENT"}`))
	req.Header.Set(WebhookTokenHeader, token.Reveal())

	ev, raw, err := v.ParseRequest(req)
	if err != nil {
		t.Fatalf("ParseRequest: %v", err)
	}
	if ev.Event != "UNKNOWN_FUTURE_EVENT" || len(raw) == 0 {
		t.Fatalf("unexpected ParseRequest output: %+v", ev)
	}

	// Oversized body must fail with ErrWebhookBodyTooLarge.
	big := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhooks/asaas", bytes.NewReader(bytes.Repeat([]byte("a"), 200)))
	big.Header.Set(WebhookTokenHeader, token.Reveal())
	if _, _, err := v.ParseRequest(big); !errors.Is(err, ErrWebhookBodyTooLarge) {
		t.Fatalf("oversized body err = %v, want ErrWebhookBodyTooLarge", err)
	}

	// Trailing data after valid JSON must be rejected.
	trailing := []byte(`{"id":"evt_3","event":"PAYMENT_CREATED"} trailing`)
	hValid := make(http.Header)
	hValid.Set(WebhookTokenHeader, token.Reveal())
	if _, err := v.Parse(trailing, hValid); err == nil {
		t.Fatal("expected error for trailing data after JSON")
	}
}

// FuzzWebhookParse exercises webhook event decoding against arbitrary payloads
// to ensure it never panics.
func FuzzWebhookParse(f *testing.F) {
	f.Add([]byte(`{"id":"evt_1","event":"PAYMENT_RECEIVED","dateCreated":"2026-12-31 10:00:00"}`))
	f.Add([]byte(`{}`))
	f.Add([]byte(`not json`))

	token := NewSecret("whsec_fuzz_token_example_1234567890")
	v, err := NewWebhookVerifier(token)
	if err != nil {
		f.Fatalf("NewWebhookVerifier: %v", err)
	}
	h := make(http.Header)
	h.Set(WebhookTokenHeader, token.Reveal())

	f.Fuzz(func(_ *testing.T, data []byte) {
		_, _ = v.Parse(data, h)
	})
}

// TestWebhookRejectsNullAndNonObject proves that WebhookVerifier rejects JSON
// null and non-object payloads instead of returning an empty event.
func TestWebhookRejectsNullAndNonObject(t *testing.T) {
	t.Parallel()

	v, err := NewWebhookVerifier(NewSecret("whsec_test"))
	if err != nil {
		t.Fatalf("NewWebhookVerifier: %v", err)
	}
	hdr := http.Header{}
	hdr.Set(WebhookTokenHeader, "whsec_test")

	for _, payload := range []string{"null", "  null  ", "[]", `"hello"`, "123"} {
		if _, err := v.Parse([]byte(payload), hdr); err == nil {
			t.Errorf("Parse(%s) succeeded, want error", payload)
		}
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "http://localhost/webhook", bytes.NewBufferString(payload))
		req.Header = hdr.Clone()
		if _, _, err := v.ParseRequest(req); err == nil {
			t.Errorf("ParseRequest(%s) succeeded, want error", payload)
		}
	}
}
