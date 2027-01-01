package chatwoot

import (
	"context"
	"net/http"
	"testing"
)

// TestBearerAndAPIKeyAuth verifies Bearer and legacy api_access_token authenticators.
func TestBearerAndAPIKeyAuth(t *testing.T) {
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://chat.example.com/api/v1/profile", nil)
	if err := BearerAuth(NewSecret("tok123")).Authenticate(context.Background(), req); err != nil {
		t.Fatalf("BearerAuth: %v", err)
	}
	if got := req.Header.Get("Authorization"); got != "Bearer tok123" {
		t.Fatalf("want Bearer tok123, got %q", got)
	}

	req2, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://chat.example.com/api/v1/profile", nil)
	if err := APIKeyAuth(NewSecret("legacy123")).Authenticate(context.Background(), req2); err != nil {
		t.Fatalf("APIKeyAuth: %v", err)
	}
	if got := req2.Header.Get(APIAccessTokenHeader); got != "legacy123" {
		t.Fatalf("want legacy123, got %q", got)
	}

	// Empty tokens and invalid header names must fail.
	if err := BearerAuth(Secret{}).Authenticate(context.Background(), req); err == nil {
		t.Fatal("expected error for empty bearer token")
	}
	if err := APIKeyAuth(Secret{}).Authenticate(context.Background(), req); err == nil {
		t.Fatal("expected error for empty api key")
	}
	if err := APIKeyHeader("bad header", NewSecret("x")).Authenticate(context.Background(), req); err == nil {
		t.Fatal("expected error for invalid header name")
	}
}
