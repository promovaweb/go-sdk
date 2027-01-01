package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/chatwoot"
	"github.com/promovaweb/go-sdk/connectors/chatwoot/chatwoottest"
)

// TestWebhookHandler verifies webhook signature acceptance and rejection.
func TestWebhookHandler(t *testing.T) {
	secret := chatwoot.NewSecret("whsec_demo")
	now := time.Unix(1735689600, 0).UTC()
	var out bytes.Buffer
	h := newWebhookHandler(secret, &out, func() time.Time { return now })

	payload := []byte(`{"event":"message_created","id":99,"content":"Hi"}`)
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/webhooks/chatwoot", bytes.NewReader(payload))
	req.Header = chatwoottest.SignWebhook(payload, secret, now, "d-1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(out.String(), "event=message_created id=99") {
		t.Fatalf("code=%d out=%q", rec.Code, out.String())
	}

	// Invalid signature returns 401.
	badReq := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/webhooks/chatwoot", bytes.NewReader(payload))
	badReq.Header.Set(chatwoot.DefaultWebhookSignatureHeader, "sha256=deadbeef")
	badReq.Header.Set(chatwoot.DefaultWebhookTimestampHeader, "1735689600")
	badRec := httptest.NewRecorder()
	h.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", badRec.Code)
	}
}
