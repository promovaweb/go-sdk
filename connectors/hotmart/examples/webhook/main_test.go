package main

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	hotmart "github.com/promovaweb/go-sdk/connectors/hotmart"
	"github.com/promovaweb/go-sdk/connectors/hotmart/hotmarttest"
)

// TestWebhookExample verifies the webhook HTTP handler and main() with valid,
// invalid, and failing server paths.
func TestWebhookExample(t *testing.T) {
	origOut, origErr, origExit, origListen := stdOut, errOut, exitFunc, listenAndServe
	t.Cleanup(func() {
		stdOut, errOut, exitFunc, listenAndServe = origOut, origErr, origExit, origListen
	})

	hottok := hotmart.NewSecret("demo-hottok")
	var buf bytes.Buffer
	h := newHandler(hottok, &buf)

	payload := `{"id":"evt-1","creation_date":1700000000000,"event":"PURCHASE_APPROVED","version":"2.0.0","data":{}}`
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhook", strings.NewReader(payload))
	req.Header = hotmarttest.WebhookHeaders(hottok)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(buf.String(), "PURCHASE_APPROVED") {
		t.Fatalf("valid webhook: code=%d out=%q", rec.Code, buf.String())
	}

	badReq := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhook", strings.NewReader(payload))
	badRec := httptest.NewRecorder()
	h.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusUnauthorized {
		t.Fatalf("invalid webhook: code=%d, want 401", badRec.Code)
	}

	// main() with missing HOTMART_HOTTOK exits 1.
	var errBuf bytes.Buffer
	exitCode := 0
	stdOut = &buf
	errOut = &errBuf
	exitFunc = func(code int) { exitCode = code }
	t.Setenv("HOTMART_HOTTOK", "")
	main()
	if exitCode != 1 {
		t.Fatalf("exitCode = %d, want 1", exitCode)
	}

	// main() with HOTMART_HOTTOK succeeds when listenAndServe returns nil.
	exitCode = 0
	t.Setenv("HOTMART_HOTTOK", "demo-hottok")
	listenAndServe = func(string, http.Handler) error { return nil }
	main()
	if exitCode != 0 {
		t.Fatalf("exitCode = %d, want 0", exitCode)
	}

	// main() exits 1 when listenAndServe returns an error.
	listenAndServe = func(string, http.Handler) error { return errors.New("bind failed") }
	main()
	if exitCode != 1 {
		t.Fatalf("exitCode = %d, want 1", exitCode)
	}
}
