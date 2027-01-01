package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	todoist "github.com/promovaweb/go-sdk/connectors/todoist"
	"github.com/promovaweb/go-sdk/connectors/todoist/todoisttest"
)

// TestWebhookHandler verifies valid and invalid Todoist webhook deliveries.
func TestWebhookHandler(t *testing.T) {
	t.Parallel()

	secret := todoist.NewSecret("wh_example_secret_123456")
	var buf bytes.Buffer
	h := newWebhookHandler(secret, &buf)

	payload := []byte(`{"event_name":"item:completed","user_id":"1","event_data":{"id":"6task0001"}}`)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhook", bytes.NewReader(payload))
	req.Header = todoisttest.SignWebhook(payload, secret, "deliv_1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(buf.String(), "item:completed") {
		t.Fatalf("unexpected output: %q", buf.String())
	}

	// Wrong signature returns 401.
	badReq := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhook", bytes.NewReader(payload))
	badRec := httptest.NewRecorder()
	h.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusUnauthorized {
		t.Fatalf("bad sig status = %d, want 401", badRec.Code)
	}
}
