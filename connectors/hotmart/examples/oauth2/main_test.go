package main

import (
	"bytes"
	"net/http"
	"strings"
	"testing"

	hotmart "github.com/promovaweb/go-sdk/connectors/hotmart"
	"github.com/promovaweb/go-sdk/connectors/hotmart/hotmarttest"
)

// TestOAuth2Example verifies the OAuth 2.0 example (run and main) against
// [hotmarttest.Server], including error paths.
func TestOAuth2Example(t *testing.T) {
	origOut, origErr, origExit := stdOut, errOut, exitFunc
	t.Cleanup(func() {
		stdOut, errOut, exitFunc = origOut, origErr, origExit
	})

	srv := hotmarttest.NewServer(t)
	t.Setenv("HOTMART_TOKEN_URL", srv.TokenURL())
	t.Setenv("HOTMART_BASE_URL", srv.URL())
	t.Setenv("HOTMART_CLIENT_ID", hotmarttest.DefaultClientID)
	t.Setenv("HOTMART_CLIENT_SECRET", hotmarttest.DefaultClientSecret)

	var outBuf, errBuf bytes.Buffer
	exitCode := 0
	stdOut = &outBuf
	errOut = &errBuf
	exitFunc = func(code int) { exitCode = code }

	main()
	if exitCode != 0 || !strings.Contains(outBuf.String(), "HP123") {
		t.Fatalf("main() exit=%d out=%q err=%q", exitCode, outBuf.String(), errBuf.String())
	}

	// Invalid base URL fails NewClient.
	if err := run(t.Context(), &outBuf, srv.TokenURL(), "http://remote.example", hotmarttest.DefaultClientID, hotmarttest.DefaultClientSecret); err == nil {
		t.Fatal("expected NewClient error for insecure base URL")
	}

	// Server error on Sales.AllHistory.
	srv.Handle(http.MethodGet, "/payments/api/v1/sales/history", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	if err := run(t.Context(), &outBuf, srv.TokenURL(), srv.URL(), hotmarttest.DefaultClientID, hotmarttest.DefaultClientSecret, hotmart.WithRetry(hotmart.NoRetry())); err == nil {
		t.Fatal("expected Sales.AllHistory error")
	}

	// Missing credentials triggers exitFunc(1) in main().
	t.Setenv("HOTMART_CLIENT_ID", "")
	t.Setenv("HOTMART_CLIENT_SECRET", "")
	main()
	if exitCode != 1 {
		t.Fatalf("exitCode = %d, want 1", exitCode)
	}
}
