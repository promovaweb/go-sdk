package composio

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestAPIKeyHeader verifies [APIKeyHeader] validation and header assignment.
func TestAPIKeyHeader(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "https://backend.composio.dev/api/v3.1/tools", nil)
	if err := APIKeyHeader(HeaderAPIKey, NewSecret("ak_test_123456")).Authenticate(t.Context(), req); err != nil {
		t.Fatalf("Authenticate() error = %v", err)
	}
	if got := req.Header.Get(HeaderAPIKey); got != "ak_test_123456" {
		t.Fatalf("header = %q, want ak_test_123456", got)
	}

	if err := APIKeyHeader("bad header", NewSecret("ak_test_123456")).Authenticate(t.Context(), req); err == nil {
		t.Fatal("expected error for invalid header name")
	}
	if err := APIKeyHeader(HeaderAPIKey, Secret{}).Authenticate(t.Context(), req); err == nil {
		t.Fatal("expected error for empty api key")
	}
}

// TestRouteScopedAPIKeys proves that each of the three Composio API keys
// (x-api-key, x-org-api-key, x-user-api-key) is sent ONLY on routes that accept
// that scheme, and no key is sent on authNone routes.
func TestRouteScopedAPIKeys(t *testing.T) {
	t.Parallel()

	c, err := NewClient(
		WithAPIKey(NewSecret("ak_project_secret_123456")),
		WithOrgAPIKey(NewSecret("ok_org_secret_123456")),
		WithUserAPIKey(NewSecret("uk_user_secret_123456")),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	tests := []struct {
		name        string
		scheme      authScheme
		wantHeader  string
		wantValue   string
		forbidHdrs  []string
		wantSecrets int
	}{
		{
			name:        "none",
			scheme:      authNone,
			forbidHdrs:  []string{HeaderAPIKey, HeaderOrgAPIKey, HeaderUserAPIKey},
			wantSecrets: 0,
		},
		{
			name:        "api_key",
			scheme:      authAPIKey,
			wantHeader:  HeaderAPIKey,
			wantValue:   "ak_project_secret_123456",
			forbidHdrs:  []string{HeaderOrgAPIKey, HeaderUserAPIKey},
			wantSecrets: 1,
		},
		{
			name:        "org_key",
			scheme:      authOrgAPIKey,
			wantHeader:  HeaderOrgAPIKey,
			wantValue:   "ok_org_secret_123456",
			forbidHdrs:  []string{HeaderAPIKey, HeaderUserAPIKey},
			wantSecrets: 1,
		},
		{
			name:        "user_key",
			scheme:      authUserAPIKey,
			wantHeader:  HeaderUserAPIKey,
			wantValue:   "uk_user_secret_123456",
			forbidHdrs:  []string{HeaderAPIKey, HeaderOrgAPIKey},
			wantSecrets: 1,
		},
		{
			name:        "api_or_user_prefers_api",
			scheme:      authAPIOrUserKey,
			wantHeader:  HeaderAPIKey,
			wantValue:   "ak_project_secret_123456",
			forbidHdrs:  []string{HeaderOrgAPIKey, HeaderUserAPIKey},
			wantSecrets: 1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "https://backend.composio.dev/api/v3.1/tools", nil)
			secrets, err := c.applyAuth(t.Context(), req, tc.scheme)
			if err != nil {
				t.Fatalf("applyAuth() error = %v", err)
			}
			if len(secrets) != tc.wantSecrets {
				t.Fatalf("len(secrets) = %d, want %d", len(secrets), tc.wantSecrets)
			}
			if tc.wantHeader != "" && req.Header.Get(tc.wantHeader) != tc.wantValue {
				t.Fatalf("%s = %q, want %q", tc.wantHeader, req.Header.Get(tc.wantHeader), tc.wantValue)
			}
			for _, h := range tc.forbidHdrs {
				if got := req.Header.Get(h); got != "" {
					t.Fatalf("forbidden header %s was set to %q", h, got)
				}
			}
		})
	}
}

// TestApplyAuthMissingAndFallback covers missing key errors for each scheme
// and fallback custom [Authenticator] execution.
func TestApplyAuthMissingAndFallback(t *testing.T) {
	t.Parallel()

	bare, err := NewClient()
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	for _, scheme := range []authScheme{authAPIKey, authOrgAPIKey, authUserAPIKey, authAPIOrUserKey, authScheme(99)} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "https://backend.composio.dev/api/v3.1/tools", nil)
		if _, authErr := bare.applyAuth(t.Context(), req, scheme); !errors.Is(authErr, ErrMissingCredentials) {
			t.Fatalf("scheme %d error = %v, want ErrMissingCredentials", scheme, authErr)
		}
	}

	// Custom fallback authenticator succeeds and extracts secret.
	custom, err := NewClient(WithAuth(AuthenticatorFunc(func(_ context.Context, req *http.Request) error {
		req.Header.Set("X-Custom-Token", "tok_custom_123456")
		return nil
	})))
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "https://backend.composio.dev/api/v3.1/tools", nil)
	secrets, err := custom.applyAuth(t.Context(), req, authAPIKey)
	if err != nil || len(secrets) != 1 || secrets[0] != "tok_custom_123456" {
		t.Fatalf("custom applyAuth = %v, %v", secrets, err)
	}

	// Custom fallback authenticator error is wrapped in authError.
	failing, err := NewClient(WithAuth(AuthenticatorFunc(func(context.Context, *http.Request) error {
		return errors.New("composio: vault offline")
	})))
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	_, err = failing.applyAuth(t.Context(), req, authAPIKey)
	if err == nil || !strings.Contains(err.Error(), "vault offline") {
		t.Fatalf("failing applyAuth error = %v, want vault offline", err)
	}
}
