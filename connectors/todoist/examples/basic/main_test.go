package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	todoist "github.com/promovaweb/go-sdk/connectors/todoist"
	"github.com/promovaweb/go-sdk/connectors/todoist/todoisttest"
)

// TestRun exercises the basic example against an in-memory fake server.
func TestRun(t *testing.T) {
	srv := todoisttest.NewServer(t, todoisttest.WithToken(todoist.NewSecret("tok_example_123456")))
	t.Setenv("TODOIST_API_TOKEN", "tok_example_123456")
	t.Setenv("TODOIST_BASE_URL", srv.URL())

	var buf bytes.Buffer
	if err := run(context.Background(), &buf); err != nil {
		t.Fatalf("run() error = %v", err)
	}
	if !strings.Contains(buf.String(), "deleted:") {
		t.Fatalf("unexpected output:\n%s", buf.String())
	}
}
