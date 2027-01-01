package clickup

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// DefaultOAuthAuthorizeURL is the ClickUp OAuth 2.0 browser authorization URL.
const DefaultOAuthAuthorizeURL = "https://app.clickup.com/api"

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

// secretRevealer is implemented by built-in authenticators so the client can
// redact echoed credentials from error responses without exposing raw secrets.
type secretRevealer interface {
	// activeSecrets returns the raw credential values attached by this
	// authenticator.
	activeSecrets() []string
}

// personalTokenAuth authenticates requests with a ClickUp Personal API Token
// ("Authorization: pk_...", without a Bearer prefix).
type personalTokenAuth struct {
	// token is the ClickUp Personal API Token wrapped in [Secret].
	token Secret
}

// Authenticate sets the Authorization header to the raw personal token without
// a Bearer prefix.
func (a personalTokenAuth) Authenticate(_ context.Context, req *http.Request) error {
	if a.token.IsZero() {
		return errors.New("clickup: personal token is empty")
	}
	req.Header.Set("Authorization", a.token.Reveal())
	return nil
}

// activeSecrets returns the personal token for error redaction.
func (a personalTokenAuth) activeSecrets() []string {
	if a.token.IsZero() {
		return nil
	}
	return []string{a.token.Reveal()}
}

// PersonalTokenAuth returns an [Authenticator] that sends a ClickUp Personal
// API Token in the Authorization header without a "Bearer " prefix, as
// documented by ClickUp. Personal tokens do not expire.
func PersonalTokenAuth(token Secret) Authenticator {
	return personalTokenAuth{token: token}
}

// oauthTokenAuth authenticates requests with a ClickUp OAuth 2.0 access token
// ("Authorization: Bearer <token>").
type oauthTokenAuth struct {
	// token is the ClickUp OAuth 2.0 access token wrapped in [Secret].
	token Secret
}

// Authenticate sets the Authorization header to "Bearer <token>".
func (a oauthTokenAuth) Authenticate(_ context.Context, req *http.Request) error {
	if a.token.IsZero() {
		return errors.New("clickup: oauth token is empty")
	}
	req.Header.Set("Authorization", "Bearer "+a.token.Reveal())
	return nil
}

// activeSecrets returns the OAuth access token for error redaction.
func (a oauthTokenAuth) activeSecrets() []string {
	if a.token.IsZero() {
		return nil
	}
	return []string{a.token.Reveal()}
}

// OAuthTokenAuth returns an [Authenticator] that sends a ClickUp OAuth 2.0
// access token in the Authorization header with the "Bearer " prefix. ClickUp
// OAuth tokens do not expire and have no refresh token.
func OAuthTokenAuth(token Secret) Authenticator {
	return oauthTokenAuth{token: token}
}

// AuthorizeURL builds the ClickUp OAuth 2.0 authorization URL for redirecting a
// user's browser to grant Workspace access. clientID, redirectURI, and state
// must all be non-empty; callers must verify state on callback to protect
// against CSRF.
func AuthorizeURL(clientID, redirectURI, state string) (string, error) {
	if strings.TrimSpace(clientID) == "" {
		return "", errors.New("clickup: oauth client_id must not be empty")
	}
	if strings.TrimSpace(redirectURI) == "" {
		return "", errors.New("clickup: oauth redirect_uri must not be empty")
	}
	if strings.TrimSpace(state) == "" {
		return "", errors.New("clickup: oauth state must not be empty")
	}
	u := &url.URL{
		Scheme: "https",
		Host:   "app.clickup.com",
		Path:   "/api",
	}
	q := u.Query()
	q.Set("client_id", clientID)
	q.Set("redirect_uri", redirectURI)
	q.Set("state", state)
	u.RawQuery = q.Encode()
	return u.String(), nil
}
