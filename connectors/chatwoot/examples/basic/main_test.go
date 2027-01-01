package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/chatwoot/chatwoottest"
)

// TestRun verifies the basic example against the in-memory fake server.
func TestRun(t *testing.T) {
	srv := chatwoottest.NewServer(t)
	t.Setenv("CHATWOOT_BASE_URL", srv.URL())
	t.Setenv("CHATWOOT_API_TOKEN", chatwoottest.DefaultAPIToken)

	var out bytes.Buffer
	if err := run(context.Background(), &out); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(out.String(), "connected as Agent One") || !strings.Contains(out.String(), "sent message 500") {
		t.Fatalf("unexpected output: %q", out.String())
	}
}
