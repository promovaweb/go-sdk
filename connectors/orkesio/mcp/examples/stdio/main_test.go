package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
)

// TestStdioExampleBuildAndList verifies the STDIO example builds a valid
// read-only server by default and exposes send_message only when write is on.
func TestStdioExampleBuildAndList(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"chats":[]}`))
	}))
	defer ts.Close()

	if _, err := loadConfig(func(string) string { return "" }); err == nil {
		t.Fatalf("expected error for missing env")
	}

	env := map[string]string{
		"ORKESIO_BASE_URL": ts.URL,
		"ORKESIO_TOKEN":    "demo-token",
		"ORKESIO_INBOX_ID": "inb_demo",
	}
	cfg, err := loadConfig(func(k string) string { return env[k] })
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	srv, err := buildServer(cfg)
	if err != nil {
		t.Fatalf("buildServer: %v", err)
	}

	ctx := context.Background()
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	tools, err := h.ListTools(ctx)
	if err != nil || len(tools) != 10 {
		t.Fatalf("expected 10 read tools, got %d err=%v", len(tools), err)
	}

	cfg.allowWrite = true
	srvW, err := buildServer(cfg)
	if err != nil {
		t.Fatalf("buildServer write: %v", err)
	}
	hW, err := mcptest.NewHarness(ctx, srvW)
	if err != nil {
		t.Fatalf("NewHarness write: %v", err)
	}
	defer func() { _ = hW.Close() }()
	toolsW, err := hW.ListTools(ctx)
	if err != nil || len(toolsW) != 12 {
		t.Fatalf("expected 12 tools with write enabled, got %d err=%v", len(toolsW), err)
	}
}
