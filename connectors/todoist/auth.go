package todoist

import (
	"context"
	"errors"
	"net/http"
)

// Authenticator applies authentication credentials to an outgoing HTTP request.
// Implementations must be safe for concurrent use if shared by a [Client].
type Authenticator interface {
	// Authenticate mutates req to attach authentication material.
	Authenticate(ctx context.Context, req *http.Request) error
}

// AuthenticatorFunc adapts a plain function to the [Authenticator] interface.
type AuthenticatorFunc func(ctx context.Context, req *http.Request) error

// Authenticate calls f(ctx, req).
func (f AuthenticatorFunc) Authenticate(ctx context.Context, req *http.Request) error {
	return f(ctx, req)
}

// tokenInvalidator is an optional internal interface implemented by
// authenticators backed by a refreshable [TokenSource]. When the API responds
// with HTTP 401, the client calls invalidateToken so the next call fetches a
// fresh token.
type tokenInvalidator interface {
	// invalidateToken discards the cached access token if it still matches
	// failedToken.
	invalidateToken(failedToken string)
}

// BearerAuth returns an [Authenticator] that sets the Authorization header to
// "Bearer <token>".
func BearerAuth(token Secret) Authenticator {
	return AuthenticatorFunc(func(_ context.Context, req *http.Request) error {
		if token.IsZero() {
			return errors.New("todoist: bearer token is empty")
		}
		req.Header.Set("Authorization", "Bearer "+token.Reveal())
		return nil
	})
}

// tokenSourceAuth adapts a [TokenSource] to [Authenticator] and forwards
// 401 invalidation signals when supported by the underlying source.
type tokenSourceAuth struct {
	// source supplies OAuth 2.0 access tokens.
	source TokenSource
}

// Authenticate fetches a token from s.source and sets the Authorization header.
func (s *tokenSourceAuth) Authenticate(ctx context.Context, req *http.Request) error {
	if s.source == nil {
		return errors.New("todoist: token source is nil")
	}
	tok, err := s.source.Token(ctx)
	if err != nil {
		return err
	}
	if tok.AccessToken.IsZero() {
		return errors.New("todoist: token source returned empty access token")
	}
	req.Header.Set("Authorization", "Bearer "+tok.AccessToken.Reveal())
	return nil
}

// invalidateToken forwards token invalidation to s.source when it implements
// [TokenInvalidator].
func (s *tokenSourceAuth) invalidateToken(failedToken string) {
	if inv, ok := s.source.(TokenInvalidator); ok {
		inv.Invalidate(failedToken)
	}
}

// TokenInvalidator is an optional interface that a [TokenSource] may implement
// to discard a cached access token after the server rejects it with HTTP 401.
type TokenInvalidator interface {
	// Invalidate discards the cached access token when it matches failedToken.
	Invalidate(failedToken string)
}

// TokenAuth returns an [Authenticator] that fetches a bearer token from source
// on each request attempt.
func TokenAuth(source TokenSource) Authenticator {
	return &tokenSourceAuth{source: source}
}
