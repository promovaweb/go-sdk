package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	clickup "github.com/promovaweb/go-sdk/connectors/clickup"
	"github.com/promovaweb/go-sdk/connectors/clickup/clickuptest"
)

// TestWebhookExample verifies valid and invalid ClickUp webhook deliveries.
func TestWebhookExample(t *testing.T) {
	secret := clickup.NewSecret("whsec_example_123456")
	h := newWebhookHandler(secret)

	payload := []byte(`{"event":"taskCreated","task_id":"86abc"}`)
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "/webhook", bytes.NewReader(payload))
	req.Header = clickuptest.SignWebhook(payload, secret)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "taskCreated") {
		t.Fatalf("valid webhook: code=%d body=%q", rec.Code, rec.Body.String())
	}

	badReq, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "/webhook", bytes.NewReader(payload))
	badRec := httptest.NewRecorder()
	h.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusUnauthorized {
		t.Fatalf("invalid webhook: code=%d, want 401", badRec.Code)
	}
}
