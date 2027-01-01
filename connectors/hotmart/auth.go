package hotmart

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

// Authenticator applies authentication credentials to an outgoing HTTP request.
// Implementations must be safe for concurrent use if shared by a [Client].
type Authenticator interface {
	// Authenticate mutates req to attach authentication material.
	Authenticate(ctx context.Context, req *http.Request) error
}

// tokenInvalidator is an optional internal capability implemented by
// [TokenSource] and [Authenticator] types that cache access tokens so a 401
// Unauthorized response can discard a revoked token before its expiry.
type tokenInvalidator interface {
	// invalidateToken clears the cached token if it still matches tok.
	invalidateToken(tok Secret)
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
			return errors.New("hotmart: bearer token is empty")
		}
		req.Header.Set("Authorization", "Bearer "+token.Reveal())
		return nil
	})
}

// APIKeyHeader returns an [Authenticator] that sends key in the named HTTP
// request header.
func APIKeyHeader(name string, key Secret) Authenticator {
	return AuthenticatorFunc(func(_ context.Context, req *http.Request) error {
		if !isValidHeaderName(name) {
			return fmt.Errorf("hotmart: invalid api key header name %q", name)
		}
		if key.IsZero() {
			return errors.New("hotmart: api key is empty")
		}
		req.Header.Set(name, key.Reveal())
		return nil
	})
}

// APIKeyQuery returns an [Authenticator] that attaches key as the named query
// parameter on the request URL.
func APIKeyQuery(name string, key Secret) Authenticator {
	return AuthenticatorFunc(func(_ context.Context, req *http.Request) error {
		if name == "" {
			return errors.New("hotmart: api key query parameter name is empty")
		}
		if key.IsZero() {
			return errors.New("hotmart: api key is empty")
		}
		q := req.URL.Query()
		q.Set(name, key.Reveal())
		req.URL.RawQuery = q.Encode()
		return nil
	})
}

// BasicAuth returns an [Authenticator] that sets HTTP Basic authentication
// credentials on the request.
func BasicAuth(user string, pass Secret) Authenticator {
	return AuthenticatorFunc(func(_ context.Context, req *http.Request) error {
		if user == "" && pass.IsZero() {
			return errors.New("hotmart: basic auth credentials are empty")
		}
		req.SetBasicAuth(user, pass.Reveal())
		return nil
	})
}

// tokenAuth wraps a [TokenSource] as an [Authenticator] and forwards token
// invalidation on 401 responses when the underlying source supports it.
type tokenAuth struct {
	// source supplies OAuth 2.0 bearer tokens.
	source TokenSource
}

// Authenticate fetches a token from source and attaches it as a Bearer header.
func (a *tokenAuth) Authenticate(ctx context.Context, req *http.Request) error {
	if a.source == nil {
		return errors.New("hotmart: token source is nil")
	}
	tok, err := a.source.Token(ctx)
	if err != nil {
		return err
	}
	if tok.AccessToken.IsZero() {
		return errors.New("hotmart: token source returned empty access token")
	}
	req.Header.Set("Authorization", "Bearer "+tok.AccessToken.Reveal())
	return nil
}

// invalidateToken forwards token eviction to the underlying source if it
// implements tokenInvalidator.
func (a *tokenAuth) invalidateToken(tok Secret) {
	if inv, ok := a.source.(tokenInvalidator); ok {
		inv.invalidateToken(tok)
	}
}

// TokenAuth returns an [Authenticator] that fetches a bearer token from source
// on each request attempt and invalidates revoked tokens on 401 responses when
// supported by source.
func TokenAuth(source TokenSource) Authenticator {
	return &tokenAuth{source: source}
}
