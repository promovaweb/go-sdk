package composio

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

// Composio API authentication header names.
const (
	// HeaderAPIKey is the HTTP header carrying the project API key.
	HeaderAPIKey = "x-api-key" //nolint:gosec // HTTP header name, not a credential
	// HeaderOrgAPIKey is the HTTP header carrying the organization API key.
	HeaderOrgAPIKey = "x-org-api-key" //nolint:gosec // HTTP header name, not a credential
	// HeaderUserAPIKey is the HTTP header carrying the user API key.
	HeaderUserAPIKey = "x-user-api-key" //nolint:gosec // HTTP header name, not a credential
)

// authScheme identifies which Composio API key header schemes an endpoint
// accepts according to the OpenAPI v3.1 specification.
type authScheme uint8

const (
	// authNone indicates the endpoint accepts no authentication header (for
	// example, api_key_revocation or presigned S3 upload URLs).
	authNone authScheme = 0
	// authAPIKey indicates the endpoint accepts x-api-key.
	authAPIKey authScheme = 1 << iota
	// authOrgAPIKey indicates the endpoint accepts x-org-api-key.
	authOrgAPIKey
	// authUserAPIKey indicates the endpoint accepts x-user-api-key.
	authUserAPIKey
	// authAPIOrUserKey indicates the endpoint accepts either x-api-key or
	// x-user-api-key.
	authAPIOrUserKey = authAPIKey | authUserAPIKey
)

// Authenticator applies custom authentication credentials to an outgoing HTTP
// request. Implementations must be safe for concurrent use if shared by a
// [Client].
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

// APIKeyHeader returns an [Authenticator] that sends key in the named HTTP
// request header.
func APIKeyHeader(name string, key Secret) Authenticator {
	return AuthenticatorFunc(func(_ context.Context, req *http.Request) error {
		if !isValidHeaderName(name) {
			return fmt.Errorf("composio: invalid api key header name %q", name)
		}
		if key.IsZero() {
			return errors.New("composio: api key is empty")
		}
		req.Header.Set(name, key.Reveal())
		return nil
	})
}

// applyAuth attaches only the API key header accepted by scheme to req and
// returns the raw secret values attached so they can be redacted from errors.
// It never attaches any key header when scheme is authNone.
func (c *Client) applyAuth(ctx context.Context, req *http.Request, scheme authScheme) ([]string, error) {
	if scheme == authNone {
		return nil, nil
	}

	if scheme&authAPIKey != 0 && !c.apiKey.IsZero() {
		raw := c.apiKey.Reveal()
		req.Header.Set(HeaderAPIKey, raw)
		return []string{raw}, nil
	}
	if scheme&authOrgAPIKey != 0 && !c.orgAPIKey.IsZero() {
		raw := c.orgAPIKey.Reveal()
		req.Header.Set(HeaderOrgAPIKey, raw)
		return []string{raw}, nil
	}
	if scheme&authUserAPIKey != 0 && !c.userAPIKey.IsZero() {
		raw := c.userAPIKey.Reveal()
		req.Header.Set(HeaderUserAPIKey, raw)
		return []string{raw}, nil
	}

	if c.auth != nil {
		beforeHeader := req.Header.Clone()
		beforeQuery := req.URL.Query()
		if err := c.auth.Authenticate(ctx, req); err != nil {
			return nil, &authError{err: err}
		}
		return extractAuthSecrets(req, beforeHeader, beforeQuery), nil
	}

	return nil, &authError{err: missingAuthError(scheme)}
}

// missingAuthError returns a descriptive error naming the missing key scheme
// without leaking any configured credential.
func missingAuthError(scheme authScheme) error {
	switch scheme {
	case authAPIKey:
		return fmt.Errorf("%w: route requires %s (configure WithAPIKey)", ErrMissingCredentials, HeaderAPIKey)
	case authOrgAPIKey:
		return fmt.Errorf("%w: route requires %s (configure WithOrgAPIKey)", ErrMissingCredentials, HeaderOrgAPIKey)
	case authUserAPIKey:
		return fmt.Errorf("%w: route requires %s (configure WithUserAPIKey)", ErrMissingCredentials, HeaderUserAPIKey)
	case authAPIOrUserKey:
		return fmt.Errorf("%w: route requires %s or %s (configure WithAPIKey or WithUserAPIKey)", ErrMissingCredentials, HeaderAPIKey, HeaderUserAPIKey)
	default:
		return ErrMissingCredentials
	}
}
