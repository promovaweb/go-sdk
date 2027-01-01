package chatwoot

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

// APIAccessTokenHeader is the legacy HTTP header name accepted by Chatwoot
// versions prior to v4.19.0 (and still supported alongside Bearer tokens).
const APIAccessTokenHeader = "api_access_token" //nolint:gosec // HTTP header name, not a credential

// Authenticator applies authentication credentials to an outgoing HTTP request.
// Implementations must be safe for concurrent use if shared by a client.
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
// "Bearer <token>". This is the default authentication header supported by
// Chatwoot v4.19.0 and later.
func BearerAuth(token Secret) Authenticator {
	return AuthenticatorFunc(func(_ context.Context, req *http.Request) error {
		if token.IsZero() {
			return errors.New("chatwoot: bearer token is empty")
		}
		req.Header.Set("Authorization", "Bearer "+token.Reveal())
		return nil
	})
}

// APIKeyAuth returns an [Authenticator] that sends token in the legacy
// "api_access_token" header for self-hosted Chatwoot instances running versions
// prior to v4.19.0.
func APIKeyAuth(token Secret) Authenticator {
	return APIKeyHeader(APIAccessTokenHeader, token)
}

// APIKeyHeader returns an [Authenticator] that sends key in the named HTTP
// request header.
func APIKeyHeader(name string, key Secret) Authenticator {
	return AuthenticatorFunc(func(_ context.Context, req *http.Request) error {
		if !isValidHeaderName(name) {
			return fmt.Errorf("chatwoot: invalid api key header name %q", name)
		}
		if key.IsZero() {
			return errors.New("chatwoot: api key is empty")
		}
		req.Header.Set(name, key.Reveal())
		return nil
	})
}
