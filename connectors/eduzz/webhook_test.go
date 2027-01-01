package eduzz_test

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	eduzz "github.com/promovaweb/go-sdk/connectors/eduzz"
)

// signHex returns a valid Eduzz x-signature hex HMAC-SHA256 header value.
func signHex(payload []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

// TestWebhookVerificationAndParsing verifies x-signature HMAC-SHA256 hex
// validation, body size limits, ping decoding, MyEduzz originSecret Secret
// wrapping, and the 70 known event types.
func TestWebhookVerificationAndParsing(t *testing.T) {
	t.Parallel()

	secret := eduzz.NewSecret("whsec_eduzz_test_secret_123456")
	pingPayload := []byte(`{"id":"evt_ping_1","event":"ping","data":{"message":"ping"},"sentDate":"2027-01-01T00:00:00Z"}`)
	hdr := make(http.Header)
	hdr.Set(eduzz.DefaultWebhookHeader, signHex(pingPayload, secret.Reveal()))

	ev, err := eduzz.ParseWebhook(pingPayload, hdr, secret)
	if err != nil {
		t.Fatalf("ParseWebhook(ping) error = %v", err)
	}
	if ev.ID != "evt_ping_1" || ev.Event != eduzz.WebhookEventPing {
		t.Fatalf("ev = %+v", ev)
	}
	pingData, err := ev.DecodePing()
	if err != nil || pingData.Message != "ping" {
		t.Fatalf("DecodePing() = (%+v, %v)", pingData, err)
	}

	// MyEduzz invoice_paid payload with originSecret wrapped in Secret.
	myeduzzPayload := []byte(`{"id":"evt_inv_1","event":"myeduzz.invoice_paid","data":{"id":"inv_1","status":"paid","producer":{"id":"prod_1","name":"Prod","email":"prod@example.com","originSecret":"legacy_origin_secret_987654"}},"sentDate":"2027-01-01T00:00:00Z"}`)
	hdr2 := make(http.Header)
	hdr2.Set(eduzz.DefaultWebhookHeader, signHex(myeduzzPayload, secret.Reveal()))
	ev2, err := eduzz.ParseWebhook(myeduzzPayload, hdr2, secret)
	if err != nil {
		t.Fatalf("ParseWebhook(myeduzz) error = %v", err)
	}
	data, err := ev2.DecodeMyEduzz()
	if err != nil || data.Producer == nil || data.Producer.OriginSecret.Reveal() != "legacy_origin_secret_987654" {
		t.Fatalf("DecodeMyEduzz() = (%+v, %v)", data, err)
	}
	if strings.Contains(data.Producer.OriginSecret.String(), "legacy_origin_secret_987654") {
		t.Fatal("OriginSecret leaked via String()")
	}

	// Custom header option and ParseWebhookRequest.
	customHdr := make(http.Header)
	customHdr.Set("X-Custom-Sig", signHex(pingPayload, secret.Reveal()))
	req, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, "http://localhost/webhook", bytes.NewReader(pingPayload))
	req.Header = customHdr
	ev3, err := eduzz.ParseWebhookRequest(req, secret, eduzz.WithWebhookHeader("X-Custom-Sig"), eduzz.WithWebhookMaxBytes(4096), nil)
	if err != nil || ev3.ID != "evt_ping_1" {
		t.Fatalf("ParseWebhookRequest() = (%+v, %v)", ev3, err)
	}

	// All 70 known events.
	if got := len(eduzz.KnownWebhookEvents()); got != 70 {
		t.Fatalf("len(KnownWebhookEvents()) = %d, want 70", got)
	}
}

// failingReader always returns an error on Read.
type failingReader struct{}

// Read returns an unexpected EOF error.
func (failingReader) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

// TestWebhookRejectionCases verifies all invalid signature, size limit, and
// decoding failure paths.
func TestWebhookRejectionCases(t *testing.T) {
	t.Parallel()

	secret := eduzz.NewSecret("whsec_eduzz_test_secret_123456")
	payload := []byte(`{"id":"evt_1","event":"ping","data":{"message":"ping"},"sentDate":"2027-01-01T00:00:00Z"}`)

	if err := eduzz.VerifyWebhook(payload, make(http.Header), eduzz.Secret{}); !errors.Is(err, eduzz.ErrInvalidSignature) {
		t.Fatalf("empty secret error = %v, want ErrInvalidSignature", err)
	}
	if err := eduzz.VerifyWebhook(payload, nil, secret); !errors.Is(err, eduzz.ErrInvalidSignature) {
		t.Fatalf("nil header error = %v, want ErrInvalidSignature", err)
	}
	if err := eduzz.VerifyWebhook(payload, make(http.Header), secret); !errors.Is(err, eduzz.ErrInvalidSignature) {
		t.Fatalf("missing header error = %v, want ErrInvalidSignature", err)
	}

	badHex := make(http.Header)
	badHex.Set(eduzz.DefaultWebhookHeader, "not-hex")
	if err := eduzz.VerifyWebhook(payload, badHex, secret); !errors.Is(err, eduzz.ErrInvalidSignature) {
		t.Fatalf("bad hex error = %v, want ErrInvalidSignature", err)
	}

	wrongSig := make(http.Header)
	wrongSig.Set(eduzz.DefaultWebhookHeader, signHex([]byte("other"), secret.Reveal()))
	if err := eduzz.VerifyWebhook(payload, wrongSig, secret); !errors.Is(err, eduzz.ErrInvalidSignature) {
		t.Fatalf("wrong sig error = %v, want ErrInvalidSignature", err)
	}
	if _, err := eduzz.ParseWebhook(payload, wrongSig, secret); !errors.Is(err, eduzz.ErrInvalidSignature) {
		t.Fatalf("ParseWebhook wrong sig error = %v, want ErrInvalidSignature", err)
	}

	if err := eduzz.VerifyWebhook(payload, wrongSig, secret, eduzz.WithWebhookMaxBytes(4)); !errors.Is(err, eduzz.ErrWebhookPayloadTooLarge) {
		t.Fatalf("oversized VerifyWebhook error = %v, want ErrWebhookPayloadTooLarge", err)
	}

	// Bad JSON after valid signature.
	badJSON := []byte(`{bad`)
	badJSONHdr := make(http.Header)
	badJSONHdr.Set(eduzz.DefaultWebhookHeader, signHex(badJSON, secret.Reveal()))
	if _, err := eduzz.ParseWebhook(badJSON, badJSONHdr, secret); err == nil {
		t.Fatal("ParseWebhook(badJSON) succeeded, want error")
	}

	// Invalid event data decoding.
	badEv := eduzz.WebhookEvent{Data: []byte(`{bad`)}
	if _, err := badEv.DecodePing(); err == nil {
		t.Fatal("DecodePing(bad) succeeded, want error")
	}
	if _, err := badEv.DecodeMyEduzz(); err == nil {
		t.Fatal("DecodeMyEduzz(bad) succeeded, want error")
	}

	// ParseWebhookRequest edge cases.
	if _, err := eduzz.ParseWebhookRequest(nil, secret); !errors.Is(err, eduzz.ErrInvalidSignature) {
		t.Fatalf("ParseWebhookRequest(nil) error = %v", err)
	}
	reqOversize, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, "http://localhost/wh", bytes.NewReader(payload))
	if _, err := eduzz.ParseWebhookRequest(reqOversize, secret, eduzz.WithWebhookMaxBytes(4)); !errors.Is(err, eduzz.ErrWebhookPayloadTooLarge) {
		t.Fatalf("ParseWebhookRequest(oversize) error = %v", err)
	}
	reqFail, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, "http://localhost/wh", io.NopCloser(failingReader{}))
	if _, err := eduzz.ParseWebhookRequest(reqFail, secret); err == nil {
		t.Fatal("ParseWebhookRequest(failingReader) succeeded, want error")
	}
}
