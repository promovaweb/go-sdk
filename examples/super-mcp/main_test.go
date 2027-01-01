package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSuperMCPServerOffline(t *testing.T) {
	const (
		publicURL = "http://127.0.0.1:8080"
		mcpToken  = "offline-test-token"
		subject   = "user-offline"
	)

	srv, err := buildServer(publicURL, mcpToken, subject)
	if err != nil {
		t.Fatalf("buildServer() error = %v", err)
	}

	handler := srv.Handler()

	t.Run("GET /api/v1/tools lists Asaas and Hotmart tools", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/tools", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
		}

		body := rec.Body.String()
		if !strings.Contains(body, "asaas_") {
			t.Errorf("expected Asaas tools in /api/v1/tools response")
		}
		if !strings.Contains(body, "hotmart_") {
			t.Errorf("expected Hotmart tools in /api/v1/tools response")
		}
	})

	t.Run("GET /api/v1/openapi.json returns OpenAPI 3.1 document", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/openapi.json", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
		}

		var doc map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
			t.Fatalf("unmarshal openapi.json: %v", err)
		}
		if doc["openapi"] == "" {
			t.Errorf("expected openapi version field in document")
		}
		if _, ok := doc["paths"].(map[string]any); !ok {
			t.Errorf("expected paths object in openapi.json")
		}
	})

	t.Run("POST /mcp rejects unauthenticated requests", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, publicURL+"/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("POST /mcp initializes with valid Bearer token", func(t *testing.T) {
		payload := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"test-client","version":"1.0.0"}}}`
		req := httptest.NewRequest(http.MethodPost, publicURL+"/mcp", strings.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		req.Header.Set("Authorization", "Bearer "+mcpToken)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), "super-mcp-example") {
			t.Errorf("expected server name in initialize response, got: %s", rec.Body.String())
		}
	})
}
