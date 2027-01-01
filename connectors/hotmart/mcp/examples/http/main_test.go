package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestBuildHTTPHandler verifies that the HTTP OAuth 2.1 example builds cleanly
// and serves RFC 9728 protected-resource metadata while rejecting unauthenticated MCP calls.
func TestBuildHTTPHandler(t *testing.T) {
	t.Parallel()

	env := map[string]string{
		"MCP_PUBLIC_URL":       "http://127.0.0.1:8080",
		"MCP_ADMIN_USER":       "admin",
		"MCP_ADMIN_PASS":       "super-secret-pass",
		"HOTMART_ENVIRONMENT":  "sandbox",
		"HOTMART_ACCESS_TOKEN": "tok-test",
	}
	h, err := buildHandler(context.Background(), func(k string) string { return env[k] })
	if err != nil {
		t.Fatalf("buildHandler: %v", err)
	}

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "http://127.0.0.1:8080/.well-known/oauth-protected-resource", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for protected-resource metadata, got %d", rec.Code)
	}

	reqMCP := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "http://127.0.0.1:8080/mcp", nil)
	recMCP := httptest.NewRecorder()
	h.ServeHTTP(recMCP, reqMCP)
	if recMCP.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated /mcp, got %d", recMCP.Code)
	}
}
