package supabase

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

// staticTokenSource is a test [TokenSource] returning a fixed token or error.
type staticTokenSource struct {
	// tok is returned when err is nil.
	tok Token
	// err is returned when non-nil.
	err error
}

// Token implements [TokenSource].
func (s staticTokenSource) Token(_ context.Context) (Token, error) {
	if s.err != nil {
		return Token{}, s.err
	}
	return s.tok, nil
}

// TestAuthenticators proves that all built-in Authenticator constructors attach
// credentials properly and reject empty or invalid inputs.
func TestAuthenticators(t *testing.T) {
	t.Parallel()

	t.Run("bearer_valid_and_empty", func(t *testing.T) {
		t.Parallel()
		req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://api.supabase.example/v1/customers", nil)
		if err := BearerAuth(NewSecret("tok_123")).Authenticate(t.Context(), req); err != nil {
			t.Fatalf("BearerAuth() error = %v", err)
		}
		if got := req.Header.Get("Authorization"); got != "Bearer tok_123" {
			t.Fatalf("Authorization = %q, want Bearer tok_123", got)
		}
		if err := BearerAuth(Secret{}).Authenticate(t.Context(), req); err == nil {
			t.Fatal("BearerAuth(empty) error = nil, want error")
		}
	})

	t.Run("api_key_header", func(t *testing.T) {
		t.Parallel()
		req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://api.supabase.example/v1/customers", nil)
		if err := APIKeyHeader("X-API-Key", NewSecret("k_1")).Authenticate(t.Context(), req); err != nil {
			t.Fatalf("APIKeyHeader() error = %v", err)
		}
		if got := req.Header.Get("X-API-Key"); got != "k_1" {
			t.Fatalf("X-API-Key = %q, want k_1", got)
		}
		if err := APIKeyHeader("Bad Name", NewSecret("k_1")).Authenticate(t.Context(), req); err == nil {
			t.Fatal("APIKeyHeader(invalid name) error = nil, want error")
		}
		if err := APIKeyHeader("X-API-Key", Secret{}).Authenticate(t.Context(), req); err == nil {
			t.Fatal("APIKeyHeader(empty key) error = nil, want error")
		}
	})

	t.Run("api_key_query", func(t *testing.T) {
		t.Parallel()
		req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://api.supabase.example/v1/customers?limit=10", nil)
		if err := APIKeyQuery("api_key", NewSecret("q_1")).Authenticate(t.Context(), req); err != nil {
			t.Fatalf("APIKeyQuery() error = %v", err)
		}
		if got := req.URL.Query().Get("api_key"); got != "q_1" {
			t.Fatalf("query api_key = %q, want q_1", got)
		}
		if got := req.URL.Query().Get("limit"); got != "10" {
			t.Fatalf("query limit = %q, want 10", got)
		}
		if err := APIKeyQuery("", NewSecret("q_1")).Authenticate(t.Context(), req); err == nil {
			t.Fatal("APIKeyQuery(empty name) error = nil, want error")
		}
		if err := APIKeyQuery("api_key", Secret{}).Authenticate(t.Context(), req); err == nil {
			t.Fatal("APIKeyQuery(empty key) error = nil, want error")
		}
	})

	t.Run("basic_auth", func(t *testing.T) {
		t.Parallel()
		req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://api.supabase.example/v1/customers", nil)
		if err := BasicAuth("alice", NewSecret("pw")).Authenticate(t.Context(), req); err != nil {
			t.Fatalf("BasicAuth() error = %v", err)
		}
		u, p, ok := req.BasicAuth()
		if !ok || u != "alice" || p != "pw" {
			t.Fatalf("BasicAuth() = (%q, %q, %v), want (alice, pw, true)", u, p, ok)
		}
		if err := BasicAuth("", Secret{}).Authenticate(t.Context(), req); err == nil {
			t.Fatal("BasicAuth(empty) error = nil, want error")
		}
	})

	t.Run("token_auth", func(t *testing.T) {
		t.Parallel()
		req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://api.supabase.example/v1/customers", nil)
		if err := TokenAuth(staticTokenSource{tok: Token{AccessToken: NewSecret("oauth_tok")}}).Authenticate(t.Context(), req); err != nil {
			t.Fatalf("TokenAuth() error = %v", err)
		}
		if got := req.Header.Get("Authorization"); got != "Bearer oauth_tok" {
			t.Fatalf("Authorization = %q, want Bearer oauth_tok", got)
		}
		if err := TokenAuth(nil).Authenticate(t.Context(), req); err == nil {
			t.Fatal("TokenAuth(nil) error = nil, want error")
		}
		if err := TokenAuth(staticTokenSource{err: errors.New("boom")}).Authenticate(t.Context(), req); err == nil {
			t.Fatal("TokenAuth(error) error = nil, want error")
		}
		if err := TokenAuth(staticTokenSource{}).Authenticate(t.Context(), req); err == nil {
			t.Fatal("TokenAuth(empty token) error = nil, want error")
		}
	})
}
