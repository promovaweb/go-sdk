package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/mautic"
	"github.com/promovaweb/go-sdk/connectors/mautic/mautictest"
)

// TestWebhookHandler verifies valid and invalid Mautic webhook deliveries.
func TestWebhookHandler(t *testing.T) {
	sec := mautic.NewSecret("whsec-example")
	h := newHandler(sec)

	body := []byte(`{"mautic.lead_post_save_new":[{"contact":{"id":1}}],"timestamp":"2027-01-01T12:00:00+00:00"}`)
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/webhook", bytes.NewReader(body))
	req.Header = mautictest.WebhookHeaders(body, sec, "https://mautic.example")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "events=1") {
		t.Fatalf("valid webhook: code=%d body=%q", rec.Code, rec.Body.String())
	}

	badReq := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/webhook", bytes.NewReader(body))
	badRec := httptest.NewRecorder()
	h.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusUnauthorized {
		t.Fatalf("invalid webhook: code=%d, want 401", badRec.Code)
	}

	origErr, origExit := errOut, exitFunc
	t.Cleanup(func() { errOut, exitFunc = origErr, origExit })

	var errBuf bytes.Buffer
	code := 0
	errOut = &errBuf
	exitFunc = func(c int) { code = c }

	t.Setenv("MAUTIC_WEBHOOK_SECRET", "")
	main()
	if code != 1 || errBuf.Len() == 0 {
		t.Fatalf("main missing secret: code=%d err=%q", code, errBuf.String())
	}

	code = 0
	t.Setenv("MAUTIC_WEBHOOK_SECRET", "whsec-ok")
	main()
	if code != 0 {
		t.Fatalf("main valid secret: code=%d", code)
	}
}
