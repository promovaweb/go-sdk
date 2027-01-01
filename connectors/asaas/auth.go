package asaas

import (
	"context"
	"errors"
	"net/http"
)

// AccessTokenHeader is the HTTP request header used by the Asaas API to carry
// the account API key.
const AccessTokenHeader = "access_token" //nolint:gosec // HTTP header name, not a credential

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

// APIKeyAuth returns an [Authenticator] that sends key in the Asaas
// access_token request header.
func APIKeyAuth(key Secret) Authenticator {
	return apiKeyAuth{key: key}
}

// apiKeyAuth is the [Authenticator] returned by [APIKeyAuth]. It keeps the key
// accessible inside the package so [NewClient] can validate the key prefix
// against the selected environment without exposing it in errors.
type apiKeyAuth struct {
	// key is the API key sent in the access_token header.
	key Secret
}

// Authenticate sets the access_token header from the stored key.
func (a apiKeyAuth) Authenticate(_ context.Context, req *http.Request) error {
	if a.key.IsZero() {
		return errors.New("asaas: api key is empty")
	}
	req.Header.Set(AccessTokenHeader, a.key.Reveal())
	return nil
}
