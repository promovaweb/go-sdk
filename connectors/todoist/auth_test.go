package todoist

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

// TestAuthenticators exercises BearerAuth, AuthenticatorFunc, and TokenAuth.
func TestAuthenticators(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.todoist.com/api/v1/tasks", nil)

	// BearerAuth success & empty error.
	if err := BearerAuth(NewSecret("tok_abc_123456")).Authenticate(ctx, req); err != nil {
		t.Fatalf("BearerAuth() error = %v", err)
	}
	if req.Header.Get("Authorization") != "Bearer tok_abc_123456" {
		t.Fatalf("Authorization = %q", req.Header.Get("Authorization"))
	}
	if err := BearerAuth(Secret{}).Authenticate(ctx, req); err == nil {
		t.Fatal("expected error for empty bearer token")
	}

	// TokenAuth success, nil source, source error, empty token, and Invalidate forwarding.
	if err := TokenAuth(nil).Authenticate(ctx, req); err == nil {
		t.Fatal("expected error for nil token source")
	}
	badSrc := &stubTokenSource{err: errors.New("boom")}
	if err := TokenAuth(badSrc).Authenticate(ctx, req); err == nil {
		t.Fatal("expected error from failing token source")
	}
	emptySrc := &stubTokenSource{tok: Token{}}
	if err := TokenAuth(emptySrc).Authenticate(ctx, req); err == nil {
		t.Fatal("expected error for empty access token from source")
	}
	goodSrc := &stubTokenSource{tok: Token{AccessToken: NewSecret("oauth_tok_123456")}}
	auth := TokenAuth(goodSrc)
	if err := auth.Authenticate(ctx, req); err != nil {
		t.Fatalf("TokenAuth() error = %v", err)
	}
	if req.Header.Get("Authorization") != "Bearer oauth_tok_123456" {
		t.Fatalf("Authorization = %q", req.Header.Get("Authorization"))
	}
	auth.(tokenInvalidator).invalidateToken("oauth_tok_123456")
	if goodSrc.invalidated != "oauth_tok_123456" {
		t.Fatalf("invalidated = %q, want oauth_tok_123456", goodSrc.invalidated)
	}
}

// stubTokenSource is a test TokenSource implementing TokenInvalidator.
type stubTokenSource struct {
	// tok is returned when err is nil.
	tok Token
	// err is returned when non-nil.
	err error
	// invalidated records the last token passed to Invalidate.
	invalidated string
}

// Token returns s.tok and s.err.
func (s *stubTokenSource) Token(context.Context) (Token, error) {
	return s.tok, s.err
}

// Invalidate records failedToken.
func (s *stubTokenSource) Invalidate(failedToken string) {
	s.invalidated = failedToken
}
