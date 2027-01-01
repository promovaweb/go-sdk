package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/orkesio"
	"github.com/promovaweb/go-sdk/connectors/orkesio/orkesiotest"
)

// TestWebhookHandler verifies Standard Webhooks signature checking in the example handler.
func TestWebhookHandler(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	sec := orkesio.NewSecret("whsec_dGVzdHNlY3JldGtleTEyMzQ1Njc4OTAxMjM0NTY=")
	h := newWebhookHandler(sec, orkesio.WithWebhookClock(func() time.Time { return now }))

	payload := []byte(`{"id":"evt_1","type":"message.received","created_at":"2027-01-01T12:00:00Z","inbox":{"id":"inb_1"},"data":{}}`)
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/webhook", bytes.NewReader(payload))
	req.Header = orkesiotest.SignWebhook(payload, "evt_1", now, sec)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "message.received") {
		t.Fatalf("got %d %q", rec.Code, rec.Body.String())
	}

	// Unsigned request must return 401.
	badReq := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/webhook", bytes.NewReader(payload))
	badRec := httptest.NewRecorder()
	h.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusUnauthorized {
		t.Fatalf("unsigned status = %d, want 401", badRec.Code)
	}
}
