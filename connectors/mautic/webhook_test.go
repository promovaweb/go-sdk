package mautic

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"strings"
	"testing"
)

// signMauticWebhook computes a base64 HMAC-SHA256 signature for webhook tests.
func signMauticWebhook(payload []byte, secret Secret) string {
	mac := hmac.New(sha256.New, []byte(secret.Reveal()))
	_, _ = mac.Write(payload)
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// TestWebhookVerifyAndParse verifies Mautic webhook signature verification and multi-event parsing.
func TestWebhookVerifyAndParse(t *testing.T) {
	sec := NewSecret("whsec-mautic-test")
	payload := []byte(`{
		"mautic.lead_post_save_new": [{"contact": {"id": 1}}, {"contact": {"id": 2}}],
		"mautic.email_on_open": [{"stat": {"id": 99}}],
		"timestamp": "2027-01-01T12:00:00+00:00"
	}`)

	hdr := http.Header{}
	hdr.Set(DefaultWebhookHeader, signMauticWebhook(payload, sec))

	// Valid VerifyWebhook + ParseWebhook + ReadWebhook.
	if err := VerifyWebhook(payload, hdr, sec); err != nil {
		t.Fatalf("VerifyWebhook: %v", err)
	}
	parsed, err := ParseWebhook(payload, hdr, sec)
	if err != nil {
		t.Fatalf("ParseWebhook: %v", err)
	}
	if parsed.Timestamp.IsZero() {
		t.Fatal("expected non-zero webhook timestamp")
	}
	all := parsed.AllEvents()
	if len(all) != 3 || all[0].Type != WebhookEventEmailOnOpen || all[1].Type != WebhookEventLeadPostSaveNew {
		t.Fatalf("unexpected AllEvents: %+v", all)
	}

	readParsed, err := ReadWebhook(strings.NewReader(string(payload)), hdr, sec, WithWebhookMaxBytes(1<<20))
	if err != nil || len(readParsed.AllEvents()) != 3 {
		t.Fatalf("ReadWebhook: (%+v, %v)", readParsed, err)
	}

	// Custom header option & nil/non-positive options.
	customHdr := http.Header{}
	customHdr.Set("X-Custom-Sig", signMauticWebhook(payload, sec))
	if err := VerifyWebhook(payload, customHdr, sec, nil, WithWebhookHeader("X-Custom-Sig"), WithWebhookMaxBytes(0)); err != nil {
		t.Fatalf("custom header VerifyWebhook: %v", err)
	}

	// Empty payload AllEvents returns nil.
	if got := (WebhookPayload{}).AllEvents(); got != nil {
		t.Fatalf("empty AllEvents = %v, want nil", got)
	}

	// Error cases.
	if err := VerifyWebhook(payload, hdr, sec, WithWebhookMaxBytes(10)); !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("maxBytes err = %v, want ErrResponseTooLarge", err)
	}
	if err := VerifyWebhook(payload, hdr, Secret{}); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("empty secret err = %v", err)
	}
	if err := VerifyWebhook(payload, nil, sec); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("nil header err = %v", err)
	}
	if err := VerifyWebhook(payload, http.Header{}, sec); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("missing header err = %v", err)
	}
	badSigHdr := http.Header{DefaultWebhookHeader: {"not-base64!!!"}}
	if err := VerifyWebhook(payload, badSigHdr, sec); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("malformed sig err = %v", err)
	}
	wrongSigHdr := http.Header{DefaultWebhookHeader: {signMauticWebhook([]byte("other"), sec)}}
	if err := VerifyWebhook(payload, wrongSigHdr, sec); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("wrong sig err = %v", err)
	}
	if _, err := ParseWebhook(payload, wrongSigHdr, sec); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("ParseWebhook wrong sig err = %v", err)
	}

	// Invalid JSON payload with valid signature.
	badJSON := []byte(`{invalid`)
	badJSONHdr := http.Header{DefaultWebhookHeader: {signMauticWebhook(badJSON, sec)}}
	if _, err := ParseWebhook(badJSON, badJSONHdr, sec); err == nil {
		t.Fatal("expected JSON decode error")
	}

	// Invalid timestamp with valid signature.
	badTS := []byte(`{"timestamp":"not-a-time"}`)
	badTSHdr := http.Header{DefaultWebhookHeader: {signMauticWebhook(badTS, sec)}}
	if _, err := ParseWebhook(badTS, badTSHdr, sec); err == nil {
		t.Fatal("expected timestamp decode error")
	}

	// Invalid event value (not list/object/null) with valid signature.
	badEv := []byte(`{"mautic.lead_post_save_new": 123}`)
	badEvHdr := http.Header{DefaultWebhookHeader: {signMauticWebhook(badEv, sec)}}
	if _, err := ParseWebhook(badEv, badEvHdr, sec); err == nil {
		t.Fatal("expected event list decode error")
	}

	// ReadWebhook nil reader & oversized body.
	if _, err := ReadWebhook(nil, hdr, sec); err == nil {
		t.Fatal("expected error for nil reader")
	}
	if _, err := ReadWebhook(strings.NewReader(string(payload)), hdr, sec, WithWebhookMaxBytes(5)); !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("ReadWebhook oversized err = %v, want ErrResponseTooLarge", err)
	}
}
