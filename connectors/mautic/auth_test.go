package mautic

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"testing"
)

// stubTokenSource is a test TokenSource returning fixed values.
type stubTokenSource struct {
	// tok is the token returned by Token.
	tok Token
	// err is the error returned by Token.
	err error
}

// Token returns the configured token or error.
func (s stubTokenSource) Token(_ context.Context) (Token, error) {
	return s.tok, s.err
}

// TestAuthenticators verifies BearerAuth, BasicAuth, and TokenAuth.
func TestAuthenticators(t *testing.T) {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://mautic.example/api/users/self", nil)
	if err != nil {
		t.Fatal(err)
	}

	// BearerAuth
	if err := BearerAuth(NewSecret("tok-1")).Authenticate(context.Background(), req); err != nil {
		t.Fatalf("BearerAuth: %v", err)
	}
	if got := req.Header.Get("Authorization"); got != "Bearer tok-1" {
		t.Fatalf("Authorization = %q, want Bearer tok-1", got)
	}
	if err := BearerAuth(Secret{}).Authenticate(context.Background(), req); err == nil {
		t.Fatal("expected error for empty bearer token")
	}

	// BasicAuth
	if err := BasicAuth("alice", NewSecret("s3cr3t")).Authenticate(context.Background(), req); err != nil {
		t.Fatalf("BasicAuth: %v", err)
	}
	wantBasic := "Basic " + base64.StdEncoding.EncodeToString([]byte("alice:s3cr3t"))
	if got := req.Header.Get("Authorization"); got != wantBasic {
		t.Fatalf("Authorization = %q, want %q", got, wantBasic)
	}
	if err := BasicAuth("", Secret{}).Authenticate(context.Background(), req); err == nil {
		t.Fatal("expected error for empty basic auth")
	}

	// TokenAuth
	if err := TokenAuth(nil).Authenticate(context.Background(), req); err == nil {
		t.Fatal("expected error for nil token source")
	}
	if err := TokenAuth(stubTokenSource{err: errors.New("boom")}).Authenticate(context.Background(), req); err == nil {
		t.Fatal("expected error from failing token source")
	}
	if err := TokenAuth(stubTokenSource{tok: Token{}}).Authenticate(context.Background(), req); err == nil {
		t.Fatal("expected error for empty access token")
	}
	if err := TokenAuth(stubTokenSource{tok: Token{AccessToken: NewSecret("oauth-tok")}}).Authenticate(context.Background(), req); err != nil {
		t.Fatalf("TokenAuth: %v", err)
	}
	if got := req.Header.Get("Authorization"); got != "Bearer oauth-tok" {
		t.Fatalf("Authorization = %q, want Bearer oauth-tok", got)
	}
}
