package orkesio

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"strconv"
	"testing"
	"time"
)

// testWebhookSecret is a synthetic Standard Webhooks secret used only in tests.
const testWebhookSecret = "whsec_dGVzdHNlY3JldGtleTEyMzQ1Njc4OTAxMjM0NTY=" //nolint:gosec // synthetic test fixture secret

// signStandardForTest creates valid Standard Webhooks headers for unit tests.
func signStandardForTest(payload []byte, id string, ts time.Time) http.Header {
	rawTS := strconv.FormatInt(ts.Unix(), 10)
	key, _ := base64.StdEncoding.DecodeString(testWebhookSecret[len("whsec_"):])
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(id + "." + rawTS + "."))
	_, _ = mac.Write(payload)
	sig := "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil))
	h := make(http.Header)
	h.Set(WebhookIDHeader, id)
	h.Set(WebhookTimestampHeader, rawTS)
	h.Set(WebhookSignatureHeader, sig)
	return h
}

// TestVerifyAndParseWebhookStandardWebhooks verifies Standard Webhooks parsing, decoding, and rotation.
func TestVerifyAndParseWebhookStandardWebhooks(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	sec := NewSecret(testWebhookSecret)
	payload := []byte(`{"id":"evt_01","type":"message.received","created_at":"2027-01-01T12:00:00Z","inbox":{"id":"inb_1","channel":"whatsapp_web"},"data":{"message":{"id":"msg_1","type":"text","text":"oi"}}}`)

	h := signStandardForTest(payload, "evt_01", now)
	ev, err := ParseWebhook(payload, h, sec, WithWebhookClock(func() time.Time { return now }), WithWebhookTolerance(2*time.Minute))
	if err != nil {
		t.Fatalf("ParseWebhook: %v", err)
	}
	if ev.ID != "evt_01" || ev.Type != EventMessageReceived || ev.Inbox.ID != "inb_1" {
		t.Fatalf("unexpected event: %+v", ev)
	}
	var msgData MessageEventData
	if decErr := ev.DecodeData(&msgData); decErr != nil {
		t.Fatalf("DecodeData: %v", decErr)
	}
	if msgData.Message.ID != "msg_1" || msgData.Message.Text != "oi" {
		t.Fatalf("unexpected decoded data: %+v", msgData)
	}

	// Unknown event type preserves raw Data without error.
	unknownPayload := []byte(`{"id":"evt_02","type":"future.event","created_at":"2027-01-01T12:00:00Z","inbox":{"id":"inb_1"},"data":{"custom":true}}`)
	hUnknown := signStandardForTest(unknownPayload, "evt_02", now)
	evU, err := ParseWebhook(unknownPayload, hUnknown, sec, WithWebhookClock(func() time.Time { return now }))
	if err != nil || evU.Type != "future.event" || string(evU.Data) != `{"custom":true}` {
		t.Fatalf("unknown event = (%+v, %v)", evU, err)
	}

	// Empty data fails DecodeData.
	if decErr := (Event{}).DecodeData(&msgData); decErr == nil {
		t.Fatal("empty DecodeData succeeded, want error")
	}

	// Multiple signatures (rotation) + non-v1 prefix ignored.
	hRot := signStandardForTest(payload, "evt_01", now)
	hRot.Set(WebhookSignatureHeader, "v2,ignored v1,not-base64 v1,short "+hRot.Get(WebhookSignatureHeader))
	if err := VerifyWebhook(payload, hRot, sec, WithWebhookClock(func() time.Time { return now }), WithWebhookTolerance(0)); err != nil {
		t.Fatalf("VerifyWebhook rotation: %v", err)
	}
}

// TestVerifyWebhookErrors verifies rejection of malformed, expired, or tampered webhooks.
func TestVerifyWebhookErrors(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	sec := NewSecret(testWebhookSecret)
	payload := []byte(`{"id":"evt_1","type":"message.received","created_at":"2027-01-01T12:00:00Z","inbox":{"id":"inb_1"},"data":{}}`)

	if err := VerifyWebhook(payload, http.Header{}, Secret{}); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("empty secret = %v", err)
	}
	if err := VerifyWebhook(payload, nil, sec); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("nil header = %v", err)
	}
	if err := VerifyWebhook(payload, http.Header{}, sec); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("missing id = %v", err)
	}

	h := make(http.Header)
	h.Set(WebhookIDHeader, "evt_1")
	if err := VerifyWebhook(payload, h, sec); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("missing ts = %v", err)
	}

	h.Set(WebhookTimestampHeader, "not-a-number")
	if err := VerifyWebhook(payload, h, sec); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("bad ts = %v", err)
	}

	// Expired timestamp.
	hOld := signStandardForTest(payload, "evt_1", now.Add(-10*time.Minute))
	if err := VerifyWebhook(payload, hOld, sec, WithWebhookClock(func() time.Time { return now })); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("expired ts = %v", err)
	}

	// Missing signature header.
	hNoSig := make(http.Header)
	hNoSig.Set(WebhookIDHeader, "evt_1")
	hNoSig.Set(WebhookTimestampHeader, strconv.FormatInt(now.Unix(), 10))
	if err := VerifyWebhook(payload, hNoSig, sec, WithWebhookClock(func() time.Time { return now })); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("missing sig = %v", err)
	}

	// Invalid base64 secret / empty secret after whsec_.
	hValid := signStandardForTest(payload, "evt_1", now)
	if err := VerifyWebhook(payload, hValid, NewSecret("whsec_"), WithWebhookClock(func() time.Time { return now })); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("empty whsec_ = %v", err)
	}
	if err := VerifyWebhook(payload, hValid, NewSecret("whsec_!!!"), WithWebhookClock(func() time.Time { return now })); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("invalid base64 secret = %v", err)
	}

	// Tampered payload.
	if err := VerifyWebhook([]byte(`{"tampered":true}`), hValid, sec, WithWebhookClock(func() time.Time { return now })); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("tampered payload = %v", err)
	}

	// No valid v1 signature.
	hNoV1 := hValid.Clone()
	hNoV1.Set(WebhookSignatureHeader, "v2,abc")
	if err := VerifyWebhook(payload, hNoV1, sec, WithWebhookClock(func() time.Time { return now })); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("no v1 = %v", err)
	}

	// Valid signature over malformed JSON fails ParseWebhook.
	badJSON := []byte(`{invalid`)
	hBadJSON := signStandardForTest(badJSON, "evt_1", now)
	if _, err := ParseWebhook(badJSON, hBadJSON, sec, WithWebhookClock(func() time.Time { return now })); err == nil {
		t.Fatal("ParseWebhook bad JSON succeeded, want error")
	}
}

// FuzzParseStandardWebhookSignatures fuzzes Standard Webhooks signature header parsing.
func FuzzParseStandardWebhookSignatures(f *testing.F) {
	f.Add("v1,dGVzdA==")
	f.Add("v2,abc v1,notbase64")
	f.Add("")
	f.Fuzz(func(_ *testing.T, raw string) {
		_ = parseStandardWebhookSignatures(raw)
	})
}
