package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	eduzz "github.com/promovaweb/go-sdk/connectors/eduzz"
	"github.com/promovaweb/go-sdk/connectors/eduzz/eduzztest"
)

// TestRun verifies the OAuth 2.0 example against local fake token and API servers.
func TestRun(t *testing.T) {
	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"oauth_demo_token_123","expires_in":3600}`))
	}))
	defer tokenSrv.Close()

	apiSrv := eduzztest.NewServer(t, eduzztest.WithBearerToken(eduzz.NewSecret("oauth_demo_token_123")))
	t.Setenv("EDUZZ_CLIENT_ID", "demo_client")
	t.Setenv("EDUZZ_CLIENT_SECRET", "demo_secret_123456")
	t.Setenv("EDUZZ_TOKEN_URL", tokenSrv.URL)
	t.Setenv("EDUZZ_BASE_URL", apiSrv.URL())

	var buf bytes.Buffer
	if err := run(context.Background(), &buf); err != nil {
		t.Fatalf("run() error = %v", err)
	}
	if !strings.Contains(buf.String(), "producer@example.com") {
		t.Fatalf("output = %q", buf.String())
	}
}
