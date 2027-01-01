package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestRun verifies the outbound webhook example against a local test server.
func TestRun(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/webhook/orders/created" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Header.Get("X-Webhook-Token") != "hook_token_123" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Header.Get("X-N8N-API-KEY") != "" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"received":true}`))
	}))
	defer srv.Close()

	t.Setenv("N8N_BASE_URL", srv.URL)
	t.Setenv("N8N_WEBHOOK_TOKEN", "hook_token_123")

	var buf bytes.Buffer
	if err := run(context.Background(), &buf); err != nil {
		t.Fatalf("run() error = %v", err)
	}
	if !strings.Contains(buf.String(), `status=200 body={"received":true}`) {
		t.Fatalf("unexpected output: %s", buf.String())
	}
}
