package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	hubspot "github.com/promovaweb/go-sdk/connectors/hubspot"
	"github.com/promovaweb/go-sdk/connectors/hubspot/hubspottest"
)

// TestBasicExample verifies the basic CRM contacts example against hubspottest.
func TestBasicExample(t *testing.T) {
	srv := hubspottest.NewServer(t, hubspottest.WithAccessToken(hubspot.NewSecret("pat-na1-example-token")))
	t.Setenv("HUBSPOT_ACCESS_TOKEN", "pat-na1-example-token")
	t.Setenv("HUBSPOT_BASE_URL", srv.URL())

	var buf bytes.Buffer
	if err := run(context.Background(), &buf); err != nil {
		t.Fatalf("run() error = %v", err)
	}
	if !strings.Contains(buf.String(), "ada@example.test") {
		t.Fatalf("unexpected output: %q", buf.String())
	}
}
