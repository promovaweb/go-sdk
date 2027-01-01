package n8n

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestAuthenticators verifies APIKeyAuth, BearerAuth, APIKeyHeader,
// APIKeyQuery, BasicAuth, and error handling for empty or invalid inputs.
func TestAuthenticators(t *testing.T) {
	t.Run("APIKeyAuth", func(t *testing.T) {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "https://n8n.example.com/api/v1/workflows", nil)
		if err := APIKeyAuth(NewSecret("n8n_api_secret_12345")).Authenticate(context.Background(), req); err != nil {
			t.Fatalf("APIKeyAuth() error = %v", err)
		}
		if got := req.Header.Get("X-N8N-API-KEY"); got != "n8n_api_secret_12345" {
			t.Fatalf("X-N8N-API-KEY = %q", got)
		}
	})

	t.Run("BearerAuth", func(t *testing.T) {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "https://n8n.example.com/api/v1/workflows", nil)
		if err := BearerAuth(NewSecret("jwt_secret_12345")).Authenticate(context.Background(), req); err != nil {
			t.Fatalf("BearerAuth() error = %v", err)
		}
		if got := req.Header.Get("Authorization"); got != "Bearer jwt_secret_12345" {
			t.Fatalf("Authorization = %q", got)
		}
		if err := BearerAuth(Secret{}).Authenticate(context.Background(), req); err == nil {
			t.Fatal("expected error for empty bearer token")
		}
	})

	t.Run("APIKeyHeader", func(t *testing.T) {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "https://n8n.example.com/api/v1/workflows", nil)
		if err := APIKeyHeader("X-Custom-Key", NewSecret("val_12345")).Authenticate(context.Background(), req); err != nil {
			t.Fatalf("APIKeyHeader() error = %v", err)
		}
		if got := req.Header.Get("X-Custom-Key"); got != "val_12345" {
			t.Fatalf("X-Custom-Key = %q", got)
		}
		if err := APIKeyHeader("Bad Header", NewSecret("val")).Authenticate(context.Background(), req); err == nil {
			t.Fatal("expected error for invalid header name")
		}
		if err := APIKeyHeader("X-Custom-Key", Secret{}).Authenticate(context.Background(), req); err == nil {
			t.Fatal("expected error for empty api key")
		}
	})

	t.Run("APIKeyQuery", func(t *testing.T) {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "https://n8n.example.com/api/v1/workflows", nil)
		if err := APIKeyQuery("api_key", NewSecret("val_12345")).Authenticate(context.Background(), req); err != nil {
			t.Fatalf("APIKeyQuery() error = %v", err)
		}
		if got := req.URL.Query().Get("api_key"); got != "val_12345" {
			t.Fatalf("api_key = %q", got)
		}
		if err := APIKeyQuery("", NewSecret("val")).Authenticate(context.Background(), req); err == nil {
			t.Fatal("expected error for empty query name")
		}
		if err := APIKeyQuery("api_key", Secret{}).Authenticate(context.Background(), req); err == nil {
			t.Fatal("expected error for empty api key")
		}
	})

	t.Run("BasicAuth", func(t *testing.T) {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "https://n8n.example.com/api/v1/workflows", nil)
		if err := BasicAuth("admin", NewSecret("pass_12345")).Authenticate(context.Background(), req); err != nil {
			t.Fatalf("BasicAuth() error = %v", err)
		}
		u, p, ok := req.BasicAuth()
		if !ok || u != "admin" || p != "pass_12345" {
			t.Fatalf("BasicAuth = (%q, %q, %v)", u, p, ok)
		}
		if err := BasicAuth("", Secret{}).Authenticate(context.Background(), req); err == nil {
			t.Fatal("expected error for empty basic auth credentials")
		}
	})
}
