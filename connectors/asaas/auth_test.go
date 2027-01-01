package asaas

import (
	"context"
	"net/http"
	"testing"
)

// TestAPIKeyAuth verifies that APIKeyAuth sets the Asaas access_token header
// and rejects an empty secret.
func TestAPIKeyAuth(t *testing.T) {
	t.Parallel()

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://api-sandbox.asaas.com/v3/customers", nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}

	auth := APIKeyAuth(NewSecret("test_sandbox_key"))
	if err := auth.Authenticate(context.Background(), req); err != nil {
		t.Fatalf("Authenticate: %v", err)
	}
	if got := req.Header.Get(AccessTokenHeader); got != "test_sandbox_key" {
		t.Fatalf("access_token = %q, want test_sandbox_key", got)
	}

	emptyAuth := APIKeyAuth(Secret{})
	if err := emptyAuth.Authenticate(context.Background(), req); err == nil {
		t.Fatal("expected error for empty API key")
	}
}

// TestAuthenticatorFunc verifies that AuthenticatorFunc delegates to the
// wrapped function.
func TestAuthenticatorFunc(t *testing.T) {
	t.Parallel()

	called := false
	auth := AuthenticatorFunc(func(_ context.Context, req *http.Request) error {
		called = true
		req.Header.Set("X-Custom", "ok")
		return nil
	})
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://api-sandbox.asaas.com/v3/customers", nil)
	if err := auth.Authenticate(context.Background(), req); err != nil {
		t.Fatalf("Authenticate: %v", err)
	}
	if !called || req.Header.Get("X-Custom") != "ok" {
		t.Fatal("AuthenticatorFunc did not execute")
	}
}
