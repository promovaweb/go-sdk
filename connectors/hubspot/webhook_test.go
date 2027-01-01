package hubspot

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"testing"
	"time"
)

// makeV3Header builds HubSpot v3 signature headers for unit tests.
func makeV3Header(method, uri string, body []byte, secret Secret, ts time.Time) http.Header {
	tsStr := strconv.FormatInt(ts.UnixMilli(), 10)
	mac := hmac.New(sha256.New, []byte(secret.Reveal()))
	_, _ = mac.Write([]byte(method))
	_, _ = mac.Write([]byte(normalizeHubSpotWebhookURI(uri)))
	_, _ = mac.Write(body)
	_, _ = mac.Write([]byte(tsStr))
	h := make(http.Header)
	h.Set(WebhookSignatureV3Header, base64.StdEncoding.EncodeToString(mac.Sum(nil)))
	h.Set(WebhookTimestampHeader, tsStr)
	return h
}

// makeV2Header builds HubSpot v2 signature headers for unit tests.
func makeV2Header(method, uri string, body []byte, secret Secret) http.Header {
	sum := sha256.New()
	_, _ = sum.Write([]byte(secret.Reveal()))
	_, _ = sum.Write([]byte(method))
	_, _ = sum.Write([]byte(uri))
	_, _ = sum.Write(body)
	h := make(http.Header)
	h.Set(WebhookSignatureV2Header, hex.EncodeToString(sum.Sum(nil)))
	return h
}

// TestVerifyAndParseWebhookV3 proves HubSpot v3 signature verification, proxy
// URL override, 5-minute replay rejection, event array decoding, and Extra
// preservation.
func TestVerifyAndParseWebhookV3(t *testing.T) {
	t.Parallel()

	secret := NewSecret("client-secret-webhook-123")
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	publicURI := "https://hooks.example.test/hubspot?a=1%3A2"
	payload := []byte(`[{"eventId":100,"subscriptionId":200,"portalId":300,"occurredAt":1700000000000,"subscriptionType":"contact.propertyChange","attemptNumber":0,"objectId":501,"propertyName":"email","propertyValue":"ada@example.test","futureField":"kept"}]`)

	hdr := makeV3Header(http.MethodPost, publicURI, payload, secret, now)

	// Behind a proxy: incoming r.URL is internal, public URL comes via option.
	events, err := ParseWebhookEvents(
		http.MethodPost,
		"http://internal:8080/hubspot",
		payload,
		hdr,
		secret,
		WithWebhookRequestURL(publicURI),
		WithWebhookClock(func() time.Time { return now }),
		WithWebhookTolerance(5*time.Minute),
		nil,
	)
	if err != nil {
		t.Fatalf("ParseWebhookEvents() error = %v", err)
	}
	if len(events) != 1 || events[0].EventID != 100 || events[0].PropertyName != "email" {
		t.Fatalf("events = %+v", events)
	}
	if string(events[0].Extra["futureField"]) != `"kept"` {
		t.Fatalf("Extra[futureField] = %s, want \"kept\"", string(events[0].Extra["futureField"]))
	}
	roundTrip, err := json.Marshal(events[0])
	if err != nil {
		t.Fatalf("Marshal(WebhookEvent) error = %v", err)
	}
	var decoded WebhookEvent
	if err := json.Unmarshal(roundTrip, &decoded); err != nil || string(decoded.Extra["futureField"]) != `"kept"` {
		t.Fatalf("round-trip failed: %+v %v", decoded, err)
	}

	// Expired timestamp (> 5 minutes) rejected.
	oldHdr := makeV3Header(http.MethodPost, publicURI, payload, secret, now.Add(-6*time.Minute))
	if err := VerifyWebhookSignatureV3(http.MethodPost, publicURI, payload, oldHdr, secret, WithWebhookClock(func() time.Time { return now })); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("expired timestamp error = %v, want ErrInvalidSignature", err)
	}

	// Non-positive tolerance does NOT disable replay protection.
	if err := VerifyWebhookSignatureV3(http.MethodPost, publicURI, payload, oldHdr, secret, WithWebhookClock(func() time.Time { return now }), WithWebhookTolerance(0)); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("zero tolerance allowed expired webhook: %v", err)
	}

	// Tampered body rejected.
	if err := VerifyWebhookSignatureV3(http.MethodPost, publicURI, []byte(`[]`), hdr, secret, WithWebhookClock(func() time.Time { return now })); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("tampered body error = %v, want ErrInvalidSignature", err)
	}

	// Validation error branches.
	for _, err := range []error{
		VerifyWebhookSignatureV3(http.MethodPost, publicURI, payload, hdr, Secret{}),
		VerifyWebhookSignatureV3(http.MethodPost, publicURI, payload, nil, secret),
		VerifyWebhookSignatureV3("", publicURI, payload, hdr, secret),
		VerifyWebhookSignatureV3(http.MethodPost, publicURI, payload, http.Header{}, secret),
		VerifyWebhookSignatureV3(http.MethodPost, publicURI, payload, http.Header{WebhookSignatureV3Header: {"abc"}}, secret),
		VerifyWebhookSignatureV3(http.MethodPost, publicURI, payload, http.Header{WebhookSignatureV3Header: {"abc"}, WebhookTimestampHeader: {"not-a-num"}}, secret),
		VerifyWebhookSignatureV3(http.MethodPost, publicURI, payload, http.Header{WebhookSignatureV3Header: {"!!!"}, WebhookTimestampHeader: {strconv.FormatInt(now.UnixMilli(), 10)}}, secret, WithWebhookClock(func() time.Time { return now })),
	} {
		if !errors.Is(err, ErrInvalidSignature) {
			t.Fatalf("expected ErrInvalidSignature, got %v", err)
		}
	}

	// Invalid JSON body after valid signature returns decode error.
	badPayload := []byte(`{not-an-array`)
	badHdr := makeV3Header(http.MethodPost, publicURI, badPayload, secret, now)
	if _, err := ParseWebhookEvents(http.MethodPost, publicURI, badPayload, badHdr, secret, WithWebhookClock(func() time.Time { return now })); err == nil || errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("expected JSON decode error, got %v", err)
	}
}

// TestVerifyWebhookSignatureV2 proves optional legacy v2 verification.
func TestVerifyWebhookSignatureV2(t *testing.T) {
	t.Parallel()

	secret := NewSecret("client-secret-v2-123")
	uri := "https://hooks.example.test/hubspot"
	payload := []byte(`[{"eventId":1}]`)
	hdr := makeV2Header(http.MethodPost, uri, payload, secret)

	if err := VerifyWebhookSignatureV2(http.MethodPost, "http://internal/hubspot", payload, hdr, secret, WithWebhookRequestURL(uri), nil); err != nil {
		t.Fatalf("VerifyWebhookSignatureV2() error = %v", err)
	}
	if err := VerifyWebhookSignatureV2(http.MethodPost, uri, []byte(`[]`), hdr, secret); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("tampered v2 error = %v, want ErrInvalidSignature", err)
	}
	for _, err := range []error{
		VerifyWebhookSignatureV2(http.MethodPost, uri, payload, hdr, Secret{}),
		VerifyWebhookSignatureV2(http.MethodPost, uri, payload, nil, secret),
		VerifyWebhookSignatureV2("", uri, payload, hdr, secret),
		VerifyWebhookSignatureV2(http.MethodPost, uri, payload, http.Header{}, secret),
		VerifyWebhookSignatureV2(http.MethodPost, uri, payload, http.Header{WebhookSignatureV2Header: {"zz"}}, secret),
	} {
		if !errors.Is(err, ErrInvalidSignature) {
			t.Fatalf("expected ErrInvalidSignature, got %v", err)
		}
	}
}
