package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestHTTPExampleMetadataAndAuth verifies the HTTP example exposes OAuth 2.1
// discovery metadata and rejects unauthenticated requests to /mcp with 401.
func TestHTTPExampleMetadataAndAuth(t *testing.T) {
	t.Setenv("MCP_ADMIN_USER", "operator")
	t.Setenv("MCP_ADMIN_PASS", "test-password-123")

	orkesioTS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"chats":[]}`))
	}))
	defer orkesioTS.Close()

	if _, err := loadConfig(func(string) string { return "" }); err == nil {
		t.Fatalf("expected error for missing env")
	}

	env := map[string]string{
		"MCP_LISTEN_ADDR":  "127.0.0.1:8080",
		"MCP_PUBLIC_URL":   "http://127.0.0.1:8080",
		"ORKESIO_BASE_URL": orkesioTS.URL,
		"ORKESIO_TOKEN":    "demo-token",
		"ORKESIO_INBOX_ID": "inb_demo",
	}
	cfg, err := loadConfig(func(k string) string { return env[k] })
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	handler, err := buildHandler(context.Background(), cfg)
	if err != nil {
		t.Fatalf("buildHandler: %v", err)
	}

	metaReq := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "http://127.0.0.1:8080/.well-known/oauth-protected-resource", nil)
	metaRec := httptest.NewRecorder()
	handler.ServeHTTP(metaRec, metaReq)
	if metaRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on protected resource metadata, got %d", metaRec.Code)
	}

	mcpReq := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "http://127.0.0.1:8080/mcp", nil)
	mcpRec := httptest.NewRecorder()
	handler.ServeHTTP(mcpRec, mcpReq)
	if mcpRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on unauthenticated /mcp, got %d", mcpRec.Code)
	}
}
