package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	eduzz "github.com/promovaweb/go-sdk/connectors/eduzz"
	"github.com/promovaweb/go-sdk/connectors/eduzz/eduzztest"
)

// TestRun verifies the basic example against an in-memory fake Eduzz server.
func TestRun(t *testing.T) {
	srv := eduzztest.NewServer(t,
		eduzztest.WithBearerToken(eduzz.NewSecret("demo_token_123456")),
		eduzztest.WithProducts(eduzz.Product{ID: "p1", Name: "Curso Go"}),
	)
	t.Setenv("EDUZZ_ACCESS_TOKEN", "demo_token_123456")
	t.Setenv("EDUZZ_BASE_URL", srv.URL())

	var buf bytes.Buffer
	if err := run(context.Background(), &buf); err != nil {
		t.Fatalf("run() error = %v", err)
	}
	if !strings.Contains(buf.String(), "Curso Go") {
		t.Fatalf("output = %q, want Curso Go", buf.String())
	}
}
