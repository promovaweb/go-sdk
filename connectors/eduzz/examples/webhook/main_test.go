package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	eduzz "github.com/promovaweb/go-sdk/connectors/eduzz"
	"github.com/promovaweb/go-sdk/connectors/eduzz/eduzztest"
)

// TestWebhookHandler verifies valid and invalid Eduzz webhook requests.
func TestWebhookHandler(t *testing.T) {
	t.Parallel()

	secret := eduzz.NewSecret("whsec_demo_123456")
	payload := []byte(`{"id":"evt_1","event":"myeduzz.invoice_paid","data":{"id":"inv_1"},"sentDate":"2027-01-01T00:00:00Z"}`)

	var buf bytes.Buffer
	h := webhookHandler(secret, &buf)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhook", bytes.NewReader(payload))
	req.Header = eduzztest.SignWebhook(payload, secret)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(buf.String(), "myeduzz.invoice_paid") {
		t.Fatalf("valid webhook: status=%d out=%q", rec.Code, buf.String())
	}

	badReq := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhook", bytes.NewReader(payload))
	badRec := httptest.NewRecorder()
	h.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusUnauthorized {
		t.Fatalf("unsigned webhook status = %d, want 401", badRec.Code)
	}
}
