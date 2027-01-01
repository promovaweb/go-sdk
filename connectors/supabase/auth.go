package supabase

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
			return errors.New("supabase: bearer token is empty")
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
			return fmt.Errorf("supabase: invalid api key header name %q", name)
		}
		if key.IsZero() {
			return errors.New("supabase: api key is empty")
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
			return errors.New("supabase: api key query parameter name is empty")
		}
		if key.IsZero() {
			return errors.New("supabase: api key is empty")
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
			return errors.New("supabase: basic auth credentials are empty")
		}
		req.SetBasicAuth(user, pass.Reveal())
		return nil
	})
}

// tokenInvalidator is optionally implemented by authenticators and token
// sources that cache bearer tokens and should discard them after HTTP 401.
type tokenInvalidator interface {
	// invalidateToken clears the cached token only when it still matches
	// rejected, preventing a delayed 401 from evicting a newer token.
	invalidateToken(rejected string)
}

// tokenAuthenticator wraps a [TokenSource] as an [Authenticator] and forwards
// 401 token invalidation when supported by the source.
type tokenAuthenticator struct {
	// source supplies OAuth 2.0 bearer tokens.
	source TokenSource
}

// Authenticate fetches a bearer token from source and attaches it to req.
func (a tokenAuthenticator) Authenticate(ctx context.Context, req *http.Request) error {
	if a.source == nil {
		return errors.New("supabase: token source is nil")
	}
	tok, err := a.source.Token(ctx)
	if err != nil {
		return err
	}
	if tok.AccessToken.IsZero() {
		return errors.New("supabase: token source returned empty access token")
	}
	req.Header.Set("Authorization", "Bearer "+tok.AccessToken.Reveal())
	return nil
}

// invalidateToken clears the cached token in the underlying [TokenSource]
// when it still matches rejected.
func (a tokenAuthenticator) invalidateToken(rejected string) {
	if inv, ok := a.source.(tokenInvalidator); ok {
		inv.invalidateToken(rejected)
	}
}

// TokenAuth returns an [Authenticator] that fetches a bearer token from source
// on each request attempt. When the server responds with HTTP 401 and source
// caches tokens (such as [ClientCredentials]), the cached token is discarded;
// idempotent requests retry once with a freshly fetched token while write
// operations never retry automatically.
func TokenAuth(source TokenSource) Authenticator {
	return tokenAuthenticator{source: source}
}
