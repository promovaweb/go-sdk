package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	hubspot "github.com/promovaweb/go-sdk/connectors/hubspot"
	"github.com/promovaweb/go-sdk/connectors/hubspot/hubspottest"
)

// TestWebhookExampleHandler verifies the HubSpot v3 webhook handler example.
func TestWebhookExampleHandler(t *testing.T) {
	t.Parallel()

	secret := hubspot.NewSecret("client-secret-demo-123")
	publicURL := "https://example.test/webhooks/hubspot"
	payload := []byte(`[{"eventId":99,"subscriptionId":1,"portalId":123,"occurredAt":1700000000000,"subscriptionType":"contact.creation","attemptNumber":0,"objectId":501}]`)

	var out bytes.Buffer
	h := newWebhookHandler(secret, publicURL, &out)

	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/webhooks/hubspot", bytes.NewReader(payload))
	for k, vals := range hubspottest.SignWebhookV3(http.MethodPost, publicURL, payload, secret, time.Now()) {
		req.Header[k] = vals
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(out.String(), "event 99 contact.creation object=501") {
		t.Fatalf("unexpected output: %q", out.String())
	}
}
