package clickup

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

// TestAuthModesAndAuthorizeURL verifies personal token (no Bearer), OAuth token
// (with Bearer), no mixing between modes, custom AuthenticatorFunc, and
// AuthorizeURL state validation.
func TestAuthModesAndAuthorizeURL(t *testing.T) {
	t.Parallel()

	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://api.clickup.com/api/v2/user", nil)
	if err := PersonalTokenAuth(NewSecret("pk_test_123456")).Authenticate(context.Background(), req); err != nil {
		t.Fatalf("PersonalTokenAuth: %v", err)
	}
	if got := req.Header.Get("Authorization"); got != "pk_test_123456" {
		t.Fatalf("PersonalTokenAuth Authorization = %q, want no Bearer prefix", got)
	}
	if err := PersonalTokenAuth(Secret{}).Authenticate(context.Background(), req); err == nil {
		t.Fatal("expected error for empty personal token")
	}
	if s := (personalTokenAuth{}).activeSecrets(); len(s) != 0 {
		t.Fatalf("expected empty activeSecrets for zero personal token, got %v", s)
	}

	req2, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://api.clickup.com/api/v2/user", nil)
	if err := OAuthTokenAuth(NewSecret("oauth_tok_123456")).Authenticate(context.Background(), req2); err != nil {
		t.Fatalf("OAuthTokenAuth: %v", err)
	}
	if got := req2.Header.Get("Authorization"); got != "Bearer oauth_tok_123456" {
		t.Fatalf("OAuthTokenAuth Authorization = %q, want Bearer prefix", got)
	}
	if err := OAuthTokenAuth(Secret{}).Authenticate(context.Background(), req2); err == nil {
		t.Fatal("expected error for empty oauth token")
	}
	if s := (oauthTokenAuth{}).activeSecrets(); len(s) != 0 {
		t.Fatalf("expected empty activeSecrets for zero oauth token, got %v", s)
	}

	// Custom AuthenticatorFunc.
	called := false
	fn := AuthenticatorFunc(func(_ context.Context, r *http.Request) error {
		called = true
		r.Header.Set("X-Custom", "1")
		return nil
	})
	if err := fn.Authenticate(context.Background(), req2); err != nil || !called {
		t.Fatalf("AuthenticatorFunc: called=%v err=%v", called, err)
	}

	// Mixing personal and oauth tokens is rejected in both orders.
	if _, err := NewClient(
		WithPersonalToken(NewSecret("pk_123456")),
		WithOAuthToken(NewSecret("oauth_123456")),
	); !errors.Is(err, ErrConflictingCredentials) {
		t.Fatalf("personal+oauth: got %v, want ErrConflictingCredentials", err)
	}
	if _, err := NewClient(
		WithOAuthToken(NewSecret("oauth_123456")),
		WithPersonalToken(NewSecret("pk_123456")),
	); !errors.Is(err, ErrConflictingCredentials) {
		t.Fatalf("oauth+personal: got %v, want ErrConflictingCredentials", err)
	}

	// AuthorizeURL requires client_id, redirect_uri, and state.
	if _, err := AuthorizeURL("", "https://example.com/cb", "st1"); err == nil {
		t.Fatal("expected error for empty client_id")
	}
	if _, err := AuthorizeURL("cid", "", "st1"); err == nil {
		t.Fatal("expected error for empty redirect_uri")
	}
	if _, err := AuthorizeURL("cid", "https://example.com/cb", ""); err == nil {
		t.Fatal("expected error for empty state")
	}
	uStr, err := AuthorizeURL("cid_1", "https://example.com/cb", "csrf_state_1")
	if err != nil {
		t.Fatalf("AuthorizeURL: %v", err)
	}
	parsed, err := url.Parse(uStr)
	if err != nil {
		t.Fatalf("parse AuthorizeURL: %v", err)
	}
	q := parsed.Query()
	if q.Get("client_id") != "cid_1" || q.Get("redirect_uri") != "https://example.com/cb" || q.Get("state") != "csrf_state_1" {
		t.Fatalf("unexpected AuthorizeURL query: %s", uStr)
	}
}

// TestOptionsValidation exercises every Client option and URL/header validator.
func TestOptionsValidation(t *testing.T) {
	t.Parallel()

	// Default client uses DefaultBaseURL.
	c, err := NewClient()
	if err != nil {
		t.Fatalf("NewClient default: %v", err)
	}
	if c.baseURL.String() != DefaultBaseURL {
		t.Fatalf("baseURL = %q, want %q", c.baseURL.String(), DefaultBaseURL)
	}

	// Valid options.
	var logBuf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	customHC := &http.Client{Timeout: 99 * time.Second}
	c2, err := NewClient(
		WithBaseURL("http://127.0.0.1:8080/prefix"),
		WithHTTPClient(customHC),
		WithAuth(PersonalTokenAuth(NewSecret("pk_opt_123456"))),
		WithTimeout(10*time.Second),
		WithUploadIdleTimeout(20*time.Second),
		WithUserAgent("my-app/1.0"),
		WithHeader("X-Trace", "abc\tdef"),
		WithRetry(NoRetry()),
		WithLogger(logger),
		WithMaxResponseBytes(4096),
	)
	if err != nil {
		t.Fatalf("NewClient valid options: %v", err)
	}
	if customHC.Timeout != 99*time.Second {
		t.Fatal("WithHTTPClient mutated caller's http.Client")
	}
	if c2.httpClient.Timeout != 0 {
		t.Fatal("cloned httpClient should clear Timeout")
	}
	if c2.uploadIdleTimeout != 20*time.Second {
		t.Fatalf("uploadIdleTimeout = %v", c2.uploadIdleTimeout)
	}

	// Also allow localhost and ::1 over HTTP.
	for _, raw := range []string{"http://localhost:9000", "http://[::1]:9000", "https://api.clickup.com"} {
		if _, err := parseAndValidateBaseURL(raw); err != nil {
			t.Fatalf("parseAndValidateBaseURL(%q): %v", raw, err)
		}
	}

	// Invalid options.
	invalidOpts := []Option{
		nil,
		WithBaseURL(""),
		WithBaseURL("://bad"),
		WithBaseURL("ftp://api.clickup.com"),
		WithBaseURL("https:///nohost"),
		WithBaseURL("http://api.clickup.com"),
		WithBaseURL("https://user:pass@api.clickup.com"),
		WithBaseURL("https://api.clickup.com?a=1"),
		WithBaseURL("https://api.clickup.com#frag"),
		WithHTTPClient(nil),
		WithPersonalToken(Secret{}),
		WithOAuthToken(Secret{}),
		WithAuth(nil),
		WithTimeout(0),
		WithUploadIdleTimeout(0),
		WithUserAgent(""),
		WithUserAgent("bad\nua"),
		WithHeader("", "v"),
		WithHeader("bad header", "v"),
		WithHeader("X-Bad", "val\r\n"),
		WithHeader("Authorization", "x"),
		WithHeader("Host", "x"),
		WithHeader("Content-Length", "10"),
		WithRetry(RetryPolicy{MaxAttempts: 0}),
		WithLogger(nil),
		WithMaxResponseBytes(0),
	}
	for i, opt := range invalidOpts {
		if _, err := NewClient(opt); err == nil {
			t.Errorf("invalidOpts[%d] unexpectedly succeeded", i)
		}
	}

	// Verify token char helpers directly for edge characters.
	if !isTokenChar('!') || isTokenChar(' ') {
		t.Fatal("isTokenChar check failed")
	}
	if !isValidHeaderValue("ok\tval") || isValidHeaderValue("bad\x7f") {
		t.Fatal("isValidHeaderValue check failed")
	}
}

// TestNewClientFromEnv verifies environment variable loading, precedence, and
// conflict/error handling.
func TestNewClientFromEnv(t *testing.T) {
	t.Run("missing_credentials", func(t *testing.T) {
		t.Setenv(envPersonalToken, "")
		t.Setenv(envOAuthToken, "")
		t.Setenv(envBaseURL, "")
		t.Setenv(envTimeout, "")
		if _, err := NewClientFromEnv(); !errors.Is(err, ErrMissingCredentials) {
			t.Fatalf("got %v, want ErrMissingCredentials", err)
		}
	})

	t.Run("conflicting_credentials", func(t *testing.T) {
		t.Setenv(envPersonalToken, "pk_123456")
		t.Setenv(envOAuthToken, "oauth_123456")
		if _, err := NewClientFromEnv(); !errors.Is(err, ErrConflictingCredentials) {
			t.Fatalf("got %v, want ErrConflictingCredentials", err)
		}
	})

	t.Run("personal_token_base_url_timeout", func(t *testing.T) {
		t.Setenv(envPersonalToken, "pk_env_123456")
		t.Setenv(envOAuthToken, "")
		t.Setenv(envBaseURL, "http://127.0.0.1:9999")
		t.Setenv(envTimeout, "15s")
		c, err := NewClientFromEnv()
		if err != nil {
			t.Fatalf("NewClientFromEnv: %v", err)
		}
		if c.baseURL.String() != "http://127.0.0.1:9999" || c.timeout != 15*time.Second {
			t.Fatalf("unexpected env config: url=%s timeout=%v", c.baseURL, c.timeout)
		}
	})

	t.Run("oauth_token", func(t *testing.T) {
		t.Setenv(envPersonalToken, "")
		t.Setenv(envOAuthToken, "oauth_env_123456")
		t.Setenv(envBaseURL, "")
		t.Setenv(envTimeout, "")
		c, err := NewClientFromEnv()
		if err != nil {
			t.Fatalf("NewClientFromEnv oauth: %v", err)
		}
		if c.auth == nil {
			t.Fatal("expected auth configured from CLICKUP_OAUTH_TOKEN")
		}
	})

	t.Run("invalid_timeout_no_value_leak", func(t *testing.T) {
		t.Setenv(envPersonalToken, "pk_env_123456")
		t.Setenv(envOAuthToken, "")
		t.Setenv(envTimeout, "super_secret_misplaced_token")
		_, err := NewClientFromEnv()
		if err == nil {
			t.Fatal("expected error for invalid CLICKUP_TIMEOUT")
		}
		if strings.Contains(err.Error(), "super_secret_misplaced_token") {
			t.Fatalf("error leaked CLICKUP_TIMEOUT value: %v", err)
		}
	})

	t.Run("invalid_base_url", func(t *testing.T) {
		t.Setenv(envPersonalToken, "pk_env_123456")
		t.Setenv(envOAuthToken, "")
		t.Setenv(envBaseURL, "http://insecure.example.com")
		t.Setenv(envTimeout, "")
		if _, err := NewClientFromEnv(); err == nil {
			t.Fatal("expected error for insecure CLICKUP_BASE_URL")
		}
	})
}
