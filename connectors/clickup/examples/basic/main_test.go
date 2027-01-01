package main

import (
	"bytes"
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/clickup/clickuptest"
)

// TestBasicExample verifies the basic example against clickuptest.Server.
func TestBasicExample(t *testing.T) {
	srv := clickuptest.NewServer(t)
	srv.Handle(http.MethodGet, "/api/v2/task/86abc123", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"86abc123","name":"Publicar SDK","status":{"status":"in progress"},"list":{"id":"901","name":"Sprint 1"}}`))
	})

	t.Setenv("CLICKUP_PERSONAL_TOKEN", clickuptest.DefaultPersonalToken)
	t.Setenv("CLICKUP_BASE_URL", srv.URL())

	var out, errBuf bytes.Buffer
	if code := run(context.Background(), "86abc123", &out, &errBuf); code != 0 {
		t.Fatalf("run() = %d, stderr=%s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "Publicar SDK in progress Sprint 1") {
		t.Fatalf("unexpected output: %q", out.String())
	}
}
