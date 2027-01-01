package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	n8n "github.com/promovaweb/go-sdk/connectors/n8n"
	"github.com/promovaweb/go-sdk/connectors/n8n/n8ntest"
)

// TestRun verifies the basic workflow example against a local fake n8n server.
func TestRun(t *testing.T) {
	srv := n8ntest.NewServer(t, n8ntest.WithAPIKey(n8n.NewSecret("n8n_example_key_123")))
	t.Setenv("N8N_BASE_URL", srv.URL())
	t.Setenv("N8N_API_KEY", "n8n_example_key_123")

	var buf bytes.Buffer
	if err := run(context.Background(), &buf); err != nil {
		t.Fatalf("run() error = %v", err)
	}
	out := buf.String()
	for _, want := range []string{"created wf_0001", "updated wf_0001 (Hourly Order Sync)", "deleted wf_0001"} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q:\n%s", want, out)
		}
	}
}
