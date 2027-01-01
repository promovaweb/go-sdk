package main

import (
	"bytes"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
)

// TestWebhookHandler verifies Standard Webhooks verification in the webhook
// example handler.
func TestWebhookHandler(t *testing.T) {
	t.Parallel()

	secret := composio.NewSecret("whsec_" + base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef")))
	h := newWebhookHandler(secret, io.Discard)

	payload := []byte(`{"id":"evt_1","type":"composio.trigger.message","data":{"ok":true}}`)
	hdr := composiotest.SignWebhook("msg_1", payload, secret, time.Now())

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhook", bytes.NewReader(payload))
	for k, vals := range hdr {
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("valid webhook status = %d, want 200", rec.Code)
	}

	// Tampered signature must return 401.
	badReq := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhook", bytes.NewReader(payload))
	badReq.Header.Set(composio.WebhookHeaderID, "msg_1")
	badReq.Header.Set(composio.WebhookHeaderTimestamp, hdr.Get(composio.WebhookHeaderTimestamp))
	badReq.Header.Set(composio.WebhookHeaderSignature, "v1,AAAA")
	badRec := httptest.NewRecorder()
	h.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusUnauthorized {
		t.Fatalf("invalid webhook status = %d, want 401", badRec.Code)
	}
}
