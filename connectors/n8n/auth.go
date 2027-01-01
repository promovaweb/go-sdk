package n8n

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

// apiKeyHeaderName is the HTTP header used by the n8n Public API for API key
// authentication.
const apiKeyHeaderName = "X-N8N-API-KEY" //nolint:gosec // HTTP header name, not a credential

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

// APIKeyAuth returns an [Authenticator] that sends key in the X-N8N-API-KEY
// header required by the n8n Public API.
func APIKeyAuth(key Secret) Authenticator {
	return APIKeyHeader(apiKeyHeaderName, key)
}

// BearerAuth returns an [Authenticator] that sets the Authorization header to
// "Bearer <token>".
func BearerAuth(token Secret) Authenticator {
	return AuthenticatorFunc(func(_ context.Context, req *http.Request) error {
		if token.IsZero() {
			return errors.New("n8n: bearer token is empty")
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
			return fmt.Errorf("n8n: invalid api key header name %q", name)
		}
		if key.IsZero() {
			return errors.New("n8n: api key is empty")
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
			return errors.New("n8n: api key query parameter name is empty")
		}
		if key.IsZero() {
			return errors.New("n8n: api key is empty")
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
			return errors.New("n8n: basic auth credentials are empty")
		}
		req.SetBasicAuth(user, pass.Reveal())
		return nil
	})
}
