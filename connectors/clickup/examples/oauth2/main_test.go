package main

import (
	"bytes"
	"context"
	"net/http"
	"strings"
	"testing"

	clickup "github.com/promovaweb/go-sdk/connectors/clickup"
	"github.com/promovaweb/go-sdk/connectors/clickup/clickuptest"
)

// TestOAuth2Example verifies the OAuth 2.0 example against clickuptest.Server.
func TestOAuth2Example(t *testing.T) {
	srv := clickuptest.NewServer(t)
	srv.Handle(http.MethodPost, "/api/v2/oauth/token", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"oauth_tok_123456"}`))
	})

	var out, errBuf bytes.Buffer
	code := run(
		context.Background(),
		"cid_1",
		clickup.NewSecret("csec_123456"),
		"https://example.com/callback",
		"csrf_1",
		"code_1",
		&out,
		&errBuf,
		clickup.WithBaseURL(srv.URL()),
	)
	if code != 0 {
		t.Fatalf("run() = %d, stderr=%s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "token received: true") {
		t.Fatalf("unexpected output: %q", out.String())
	}
}
