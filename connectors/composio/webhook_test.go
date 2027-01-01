package composio

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"testing"
	"time"
)

// signStandardWebhookHelper computes Standard Webhooks headers for unit tests.
func signStandardWebhookHelper(msgID string, ts int64, payload []byte, key []byte) http.Header {
	tsStr := strconv.FormatInt(ts, 10)
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(msgID + "." + tsStr + "."))
	_, _ = mac.Write(payload)
	h := make(http.Header)
	h.Set(WebhookHeaderID, msgID)
	h.Set(WebhookHeaderTimestamp, tsStr)
	h.Set(WebhookHeaderSignature, "v1,"+base64.StdEncoding.EncodeToString(mac.Sum(nil)))
	return h
}

// TestVerifyAndParseWebhook covers Standard Webhooks verification with whsec_
// base64 secrets, raw secrets, key rotation (multiple signatures), timestamp
// tolerance, and WebhookEvent Extra preservation.
func TestVerifyAndParseWebhook(t *testing.T) {
	t.Parallel()

	rawKey := []byte("super-secret-signing-key-32bytes")
	whsec := NewSecret("whsec_" + base64.StdEncoding.EncodeToString(rawKey))
	now := time.Unix(1700000000, 0)
	payload := []byte(`{"type":"composio.trigger.message","data":{"post":"1"},"custom_field":"kept"}`)

	hdr := signStandardWebhookHelper("msg_123", now.Unix(), payload, rawKey)
	ev, err := ParseWebhook(payload, hdr, whsec,
		nil,
		WithWebhookClock(func() time.Time { return now }),
		WithWebhookTolerance(2*time.Minute),
		WithWebhookTolerance(0), // ignored, keeps 2m
		WithWebhookClock(nil),   // ignored
	)
	if err != nil {
		t.Fatalf("ParseWebhook() error = %v", err)
	}
	if ev.ID != "msg_123" || ev.Type != "composio.trigger.message" {
		t.Fatalf("event = %+v, want msg_123/composio.trigger.message", ev)
	}
	if string(ev.Extra["custom_field"]) != `"kept"` {
		t.Fatalf("Extra = %v, want custom_field", ev.Extra)
	}
	// Round-trip marshal preserves Extra.
	reencoded, err := json.Marshal(ev)
	if err != nil {
		t.Fatalf("json.Marshal(ev) error = %v", err)
	}
	var roundTrip WebhookEvent
	if err := json.Unmarshal(reencoded, &roundTrip); err != nil {
		t.Fatalf("json.Unmarshal(roundTrip) error = %v", err)
	}
	if string(roundTrip.Extra["custom_field"]) != `"kept"` {
		t.Fatalf("roundTrip.Extra = %v", roundTrip.Extra)
	}

	// Multiple space-separated signatures (key rotation + unknown version v2).
	rotHdr := signStandardWebhookHelper("msg_123", now.Unix(), payload, rawKey)
	wrongSig := base64.StdEncoding.EncodeToString(make([]byte, sha256.Size))
	rotHdr.Set(WebhookHeaderSignature, "v2,ignored v1,"+wrongSig+" "+rotHdr.Get(WebhookHeaderSignature))
	if err := VerifyWebhook(payload, rotHdr, whsec, WithWebhookClock(func() time.Time { return now })); err != nil {
		t.Fatalf("key rotation VerifyWebhook() error = %v", err)
	}

	// Raw secret without whsec_ prefix.
	rawSecret := NewSecret("raw_webhook_secret_key")
	rawHdr := signStandardWebhookHelper("msg_raw", now.Unix(), payload, []byte("raw_webhook_secret_key"))
	if err := VerifyWebhook(payload, rawHdr, rawSecret, WithWebhookClock(func() time.Time { return now })); err != nil {
		t.Fatalf("raw secret VerifyWebhook() error = %v", err)
	}
}

// TestVerifyWebhookErrors exercises every failure branch of [VerifyWebhook]
// and [ParseWebhook].
func TestVerifyWebhookErrors(t *testing.T) {
	t.Parallel()

	rawKey := []byte("super-secret-signing-key-32bytes")
	whsec := NewSecret("whsec_" + base64.StdEncoding.EncodeToString(rawKey))
	now := time.Unix(1700000000, 0)
	payload := []byte(`{"id":"evt_1","type":"test"}`)

	cases := []struct {
		name    string
		payload []byte
		header  http.Header
		secret  Secret
	}{
		{"empty_secret", payload, make(http.Header), Secret{}},
		{"nil_header", payload, nil, whsec},
		{"missing_id", payload, make(http.Header), whsec},
		{"missing_ts", payload, http.Header{"Webhook-Id": {"m1"}}, whsec},
		{"bad_ts", payload, http.Header{"Webhook-Id": {"m1"}, "Webhook-Timestamp": {"abc"}}, whsec},
		{"negative_ts", payload, http.Header{"Webhook-Id": {"m1"}, "Webhook-Timestamp": {"-1"}}, whsec},
		{"expired_ts", payload, signStandardWebhookHelper("m1", now.Add(-10*time.Minute).Unix(), payload, rawKey), whsec},
		{"missing_sig", payload, http.Header{"Webhook-Id": {"m1"}, "Webhook-Timestamp": {strconv.FormatInt(now.Unix(), 10)}}, whsec},
		{"bad_whsec", payload, signStandardWebhookHelper("m1", now.Unix(), payload, rawKey), NewSecret("whsec_!!!not-base64!!!")},
		{"malformed_sig", payload, http.Header{"Webhook-Id": {"m1"}, "Webhook-Timestamp": {strconv.FormatInt(now.Unix(), 10)}, "Webhook-Signature": {"broken"}}, whsec},
		{"bad_v1_b64", payload, http.Header{"Webhook-Id": {"m1"}, "Webhook-Timestamp": {strconv.FormatInt(now.Unix(), 10)}, "Webhook-Signature": {"v1,!!!"}}, whsec},
		{"no_v1_sig", payload, http.Header{"Webhook-Id": {"m1"}, "Webhook-Timestamp": {strconv.FormatInt(now.Unix(), 10)}, "Webhook-Signature": {"v2,AAAA"}}, whsec},
		{"mismatch_sig", []byte(`{"tampered":true}`), signStandardWebhookHelper("m1", now.Unix(), payload, rawKey), whsec},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := VerifyWebhook(tc.payload, tc.header, tc.secret, WithWebhookClock(func() time.Time { return now }))
			if !errors.Is(err, ErrInvalidSignature) {
				t.Fatalf("VerifyWebhook(%s) = %v, want ErrInvalidSignature", tc.name, err)
			}
			_, err = ParseWebhook(tc.payload, tc.header, tc.secret, WithWebhookClock(func() time.Time { return now }))
			if !errors.Is(err, ErrInvalidSignature) {
				t.Fatalf("ParseWebhook(%s) = %v, want ErrInvalidSignature", tc.name, err)
			}
		})
	}

	// Valid signature with invalid JSON body fails decoding.
	badJSON := []byte("{not-json")
	hdr := signStandardWebhookHelper("m1", now.Unix(), badJSON, rawKey)
	if _, err := ParseWebhook(badJSON, hdr, whsec, WithWebhookClock(func() time.Time { return now })); err == nil || errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("ParseWebhook(badJSON) = %v, want decode error", err)
	}
}
