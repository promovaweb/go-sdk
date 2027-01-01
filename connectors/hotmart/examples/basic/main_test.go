package main

import (
	"bytes"
	"net/http"
	"strings"
	"testing"

	hotmart "github.com/promovaweb/go-sdk/connectors/hotmart"
	"github.com/promovaweb/go-sdk/connectors/hotmart/hotmarttest"
)

// TestBasicExample verifies the basic example (run and main) against
// [hotmarttest.Server], including error paths.
func TestBasicExample(t *testing.T) {
	origOut, origErr, origExit := stdOut, errOut, exitFunc
	t.Cleanup(func() {
		stdOut, errOut, exitFunc = origOut, origErr, origExit
	})

	srv := hotmarttest.NewServer(t)
	t.Setenv("HOTMART_CLIENT_ID", hotmarttest.DefaultClientID)
	t.Setenv("HOTMART_CLIENT_SECRET", hotmarttest.DefaultClientSecret)
	t.Setenv("HOTMART_TOKEN_URL", srv.TokenURL())
	t.Setenv("HOTMART_BASE_URL", srv.URL())

	var outBuf, errBuf bytes.Buffer
	exitCode := 0
	stdOut = &outBuf
	errOut = &errBuf
	exitFunc = func(code int) { exitCode = code }

	main()
	if exitCode != 0 || !strings.Contains(outBuf.String(), "Ada Lovelace") || !strings.Contains(outBuf.String(), "Go Course") {
		t.Fatalf("main() exit=%d out=%q err=%q", exitCode, outBuf.String(), errBuf.String())
	}

	// Error on Products.All.
	srv.Handle(http.MethodGet, "/products/api/v1/products", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	if err := run(t.Context(), &outBuf, hotmart.WithRetry(hotmart.NoRetry())); err == nil {
		t.Fatal("expected error from Products.All")
	}

	// Error on User.Me.
	srv.Handle(http.MethodGet, "/user/api/v1/me", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	if err := run(t.Context(), &outBuf, hotmart.WithRetry(hotmart.NoRetry())); err == nil {
		t.Fatal("expected error from User.Me")
	}

	// Missing credentials triggers exitFunc(1) in main().
	t.Setenv("HOTMART_CLIENT_ID", "")
	t.Setenv("HOTMART_CLIENT_SECRET", "")
	t.Setenv("HOTMART_ACCESS_TOKEN", "")
	main()
	if exitCode != 1 {
		t.Fatalf("exitCode = %d, want 1", exitCode)
	}
}
