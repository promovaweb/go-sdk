package mautic

import (
	"context"
	"errors"
	"net/http"
	"strings"
)

// Authenticator applies authentication credentials to an outgoing HTTP request.
// Implementations must be safe for concurrent use if shared by a [Client].
// Credentials must always be attached via HTTP headers and never via URL query
// parameters.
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

// BearerAuth returns an [Authenticator] that sets the Authorization header to
// "Bearer <token>".
func BearerAuth(token Secret) Authenticator {
	return AuthenticatorFunc(func(_ context.Context, req *http.Request) error {
		if token.IsZero() {
			return errors.New("mautic: bearer token is empty")
		}
		req.Header.Set("Authorization", "Bearer "+token.Reveal())
		return nil
	})
}

// BasicAuth returns an [Authenticator] that sets HTTP Basic authentication
// credentials on the request.
func BasicAuth(user string, pass Secret) Authenticator {
	return AuthenticatorFunc(func(_ context.Context, req *http.Request) error {
		if user == "" && pass.IsZero() {
			return errors.New("mautic: basic auth credentials are empty")
		}
		req.SetBasicAuth(user, pass.Reveal())
		return nil
	})
}

// tokenInvalidator is optionally implemented by token-caching authenticators
// and token sources so [Client] can discard a cached access token after an
// HTTP 401 Unauthorized response only when it still matches the rejected token.
type tokenInvalidator interface {
	// invalidateToken discards the cached access token if it still matches tok.
	invalidateToken(tok Secret)
}

// bearerTokenFromRequest extracts the Bearer token sent on req, or returns the
// zero [Secret] when Authorization is not a Bearer header.
func bearerTokenFromRequest(req *http.Request) Secret {
	auth := req.Header.Get("Authorization")
	if !strings.HasPrefix(auth, "Bearer ") {
		return Secret{}
	}
	return NewSecret(strings.TrimPrefix(auth, "Bearer "))
}

// tokenAuth wraps a [TokenSource] as an [Authenticator] that also forwards
// cache invalidation on HTTP 401 responses.
type tokenAuth struct {
	// source supplies OAuth 2.0 bearer tokens.
	source TokenSource
}

// Authenticate fetches a bearer token from source and attaches it in the
// Authorization header.
func (a tokenAuth) Authenticate(ctx context.Context, req *http.Request) error {
	if a.source == nil {
		return errors.New("mautic: token source is nil")
	}
	tok, err := a.source.Token(ctx)
	if err != nil {
		return err
	}
	if tok.AccessToken.IsZero() {
		return errors.New("mautic: token source returned empty access token")
	}
	req.Header.Set("Authorization", "Bearer "+tok.AccessToken.Reveal())
	return nil
}

// invalidateToken forwards token invalidation to source when supported.
func (a tokenAuth) invalidateToken(tok Secret) {
	if inv, ok := a.source.(tokenInvalidator); ok {
		inv.invalidateToken(tok)
	}
}

// TokenAuth returns an [Authenticator] that fetches a bearer token from source
// on each request attempt and attaches it in the Authorization header. When
// the API responds with HTTP 401 Unauthorized, [Client] discards any cached
// access token held by source so the next request fetches a fresh token.
func TokenAuth(source TokenSource) Authenticator {
	return tokenAuth{source: source}
}
