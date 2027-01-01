package chatwoot

import (
	"bytes"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
)

// signForTest builds valid Chatwoot webhook signature headers for unit tests.
func signForTest(payload []byte, secret Secret, ts time.Time) http.Header {
	tsStr := strconv.FormatInt(ts.Unix(), 10)
	sig := "sha256=" + hex.EncodeToString(computeWebhookMAC(tsStr, payload, secret))
	h := make(http.Header)
	h.Set(DefaultWebhookSignatureHeader, sig)
	h.Set(DefaultWebhookTimestampHeader, tsStr)
	h.Set(DefaultWebhookDeliveryHeader, "deliv-123")
	return h
}

// TestWebhookVerifyAndParse verifies HMAC signature checking, replay windows, and body limits.
func TestWebhookVerifyAndParse(t *testing.T) {
	now := time.Unix(1735689600, 0).UTC()
	secret := NewSecret("whsec_chatwoot")
	payload := []byte(`{"event":"message_created","id":42,"content":"Hi","message_type":0,"private":false,"created_at":1735689600}`)
	h := signForTest(payload, secret, now)

	ev, err := ParseWebhook(payload, h, secret, WithWebhookClock(func() time.Time { return now }), WithWebhookTolerance(5*time.Minute))
	if err != nil {
		t.Fatalf("ParseWebhook: %v", err)
	}
	if ev.Event != WebhookEventMessageCreated || ev.ID != 42 || ev.MessageType != MessageTypeIncoming || ev.DeliveryID != "deliv-123" {
		t.Fatalf("unexpected event: %+v", ev)
	}

	// ReadAndParseWebhook enforces size limit.
	ev2, err := ReadAndParseWebhook(bytes.NewReader(payload), h, secret, WithWebhookClock(func() time.Time { return now }))
	if err != nil || ev2.Event != WebhookEventMessageCreated {
		t.Fatalf("ReadAndParseWebhook: %v", err)
	}
	if _, err := ReadAndParseWebhook(bytes.NewReader(bytes.Repeat([]byte("a"), 64)), h, secret, WithWebhookMaxBytes(32)); !errors.Is(err, ErrWebhookPayloadTooLarge) {
		t.Fatalf("want ErrWebhookPayloadTooLarge, got %v", err)
	}
	if _, err := ReadAndParseWebhook(nil, h, secret); err == nil {
		t.Fatal("expected error for nil reader")
	}

	// Tampered payload, wrong secret, expired timestamp, missing headers, malformed signature.
	if err := VerifyWebhook([]byte(`{"event":"tampered"}`), h, secret, WithWebhookClock(func() time.Time { return now })); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("want ErrInvalidSignature for tampered payload, got %v", err)
	}
	if err := VerifyWebhook(payload, h, NewSecret("wrong"), WithWebhookClock(func() time.Time { return now })); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("want ErrInvalidSignature for wrong secret, got %v", err)
	}
	if err := VerifyWebhook(payload, h, secret, WithWebhookClock(func() time.Time { return now.Add(10 * time.Minute) })); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("want ErrInvalidSignature for expired timestamp, got %v", err)
	}
	if err := VerifyWebhook(payload, nil, secret); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("want ErrInvalidSignature for nil header, got %v", err)
	}
	if err := VerifyWebhook(payload, h, Secret{}); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("want ErrInvalidSignature for empty secret, got %v", err)
	}
	if err := VerifyWebhook(bytes.Repeat([]byte("x"), 64), h, secret, WithWebhookMaxBytes(32)); !errors.Is(err, ErrWebhookPayloadTooLarge) {
		t.Fatalf("want ErrWebhookPayloadTooLarge in VerifyWebhook, got %v", err)
	}

	badH := h.Clone()
	badH.Set(DefaultWebhookSignatureHeader, "md5=1234")
	if err := VerifyWebhook(payload, badH, secret, WithWebhookClock(func() time.Time { return now })); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("want ErrInvalidSignature for wrong prefix, got %v", err)
	}
	badH.Set(DefaultWebhookSignatureHeader, "sha256=nothex")
	if err := VerifyWebhook(payload, badH, secret, WithWebhookClock(func() time.Time { return now })); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("want ErrInvalidSignature for bad hex, got %v", err)
	}
	badH = h.Clone()
	badH.Set(DefaultWebhookTimestampHeader, "not-an-int")
	if err := VerifyWebhook(payload, badH, secret, WithWebhookClock(func() time.Time { return now })); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("want ErrInvalidSignature for bad timestamp, got %v", err)
	}

	// Custom header names.
	customH := make(http.Header)
	customH.Set("X-Sig", h.Get(DefaultWebhookSignatureHeader))
	customH.Set("X-TS", h.Get(DefaultWebhookTimestampHeader))
	if err := VerifyWebhook(payload, customH, secret,
		WithWebhookHeaders("X-Sig", "X-TS"),
		WithWebhookClock(func() time.Time { return now }),
	); err != nil {
		t.Fatalf("custom headers failed: %v", err)
	}

	// Invalid JSON fails in ParseWebhook even with valid signature.
	badJSON := []byte("{not-json")
	badJSONH := signForTest(badJSON, secret, now)
	if _, err := ParseWebhook(badJSON, badJSONH, secret, WithWebhookClock(func() time.Time { return now })); err == nil || !strings.Contains(err.Error(), "decode webhook event") {
		t.Fatalf("expected decode error, got %v", err)
	}
}
