package todoist

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// AuthorizationService provides access to all 3 Todoist API v1 REST token
// management endpoints (POST /api/v1/revoke, DELETE /api/v1/access_tokens, and
// POST /api/v1/access_tokens/migrate_personal_token).
type AuthorizationService struct {
	// client is the parent Todoist API client.
	client *Client
}

// RevokeTokenRequest is the request body for [AuthorizationService.Revoke]
// (POST /api/v1/revoke, RFC 7009).
type RevokeTokenRequest struct {
	// Token is the access or refresh token to revoke, wrapped in [Secret] (required).
	Token Secret `json:"token"`
	// TokenTypeHint optionally hints "access_token" or "refresh_token".
	TokenTypeHint string `json:"token_type_hint,omitempty"`
}

// revokeTokenWire is the internal JSON payload for POST /api/v1/revoke so
// [RevokeTokenRequest.Token] stays wrapped in [Secret] on the public struct.
type revokeTokenWire struct {
	// Token is the revealed token string sent over HTTPS.
	Token string `json:"token"`
	// TokenTypeHint is the optional token type hint.
	TokenTypeHint string `json:"token_type_hint,omitempty"`
}

// RevokeAccessTokenParams configures [AuthorizationService.RevokeAccessToken]
// (DELETE /api/v1/access_tokens).
type RevokeAccessTokenParams struct {
	// ClientID is the OAuth 2.0 client identifier (required).
	ClientID string
	// ClientSecret is the OAuth 2.0 client secret wrapped in [Secret] (required).
	ClientSecret Secret
	// AccessToken is the OAuth 2.0 access token to revoke wrapped in [Secret] (required).
	AccessToken Secret
}

// MigratePersonalTokenRequest is the request body for
// [AuthorizationService.MigratePersonalToken]
// (POST /api/v1/access_tokens/migrate_personal_token).
type MigratePersonalTokenRequest struct {
	// ClientID is the OAuth 2.0 client identifier (required).
	ClientID string `json:"client_id"`
	// ClientSecret is the OAuth 2.0 client secret wrapped in [Secret] (required).
	ClientSecret Secret `json:"client_secret"`
	// PersonalToken is the user's Personal API Token wrapped in [Secret] (required).
	PersonalToken Secret `json:"personal_token"`
	// Scope is the requested OAuth 2.0 scope string (required).
	Scope string `json:"scope"`
}

// migratePersonalTokenWire is the internal JSON payload for migrating a
// personal token.
type migratePersonalTokenWire struct {
	// ClientID is the OAuth 2.0 client identifier.
	ClientID string `json:"client_id"`
	// ClientSecret is the revealed client secret.
	ClientSecret string `json:"client_secret"`
	// PersonalToken is the revealed personal API token.
	PersonalToken string `json:"personal_token"`
	// Scope is the requested scope string.
	Scope string `json:"scope"`
}

// MigratePersonalTokenResponse is returned by
// [AuthorizationService.MigratePersonalToken]. AccessToken is wrapped in [Secret].
type MigratePersonalTokenResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// AccessToken is the newly issued OAuth 2.0 access token wrapped in [Secret].
	AccessToken Secret `json:"access_token"`
	// TokenType is "Bearer".
	TokenType string `json:"token_type"`
	// ExpiresIn is the token lifetime in seconds.
	ExpiresIn int64 `json:"expires_in"`
}

// UnmarshalJSON decodes a [MigratePersonalTokenResponse] while preserving unknown fields.
func (r *MigratePersonalTokenResponse) UnmarshalJSON(data []byte) error {
	type alias MigratePersonalTokenResponse
	return unmarshalWithUnknown(data, (*alias)(r), &r.ExtraFields)
}

// MarshalJSON encodes r while preserving any unknown JSON fields.
func (r MigratePersonalTokenResponse) MarshalJSON() ([]byte, error) {
	type alias MigratePersonalTokenResponse
	return marshalWithUnknown(alias(r), r.ExtraFields)
}

// Revoke revokes an OAuth 2.0 access or refresh token per RFC 7009
// (POST /api/v1/revoke).
//
// Destructive operation: revokes credentials and never retries automatically
// after failure.
func (s *AuthorizationService) Revoke(ctx context.Context, params RevokeTokenRequest) (json.RawMessage, *Response, error) {
	if params.Token.IsZero() {
		return nil, nil, errors.New("todoist: token is required")
	}
	wire := revokeTokenWire{
		Token:         params.Token.Reveal(),
		TokenTypeHint: params.TokenTypeHint,
	}
	var out json.RawMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "revoke"},
		body:         wire,
		secrets:      []Secret{params.Token},
	}, &out)
	return out, resp, err
}

// RevokeAccessToken revokes an OAuth 2.0 access token using client credentials
// (DELETE /api/v1/access_tokens).
//
// Destructive operation: revokes credentials and never retries automatically
// after failure.
func (s *AuthorizationService) RevokeAccessToken(ctx context.Context, params RevokeAccessTokenParams) (*Response, error) {
	if strings.TrimSpace(params.ClientID) == "" {
		return nil, errors.New("todoist: client_id is required")
	}
	if params.ClientSecret.IsZero() {
		return nil, errors.New("todoist: client_secret is required")
	}
	if params.AccessToken.IsZero() {
		return nil, errors.New("todoist: access_token is required")
	}
	q := url.Values{
		"client_id":     []string{params.ClientID},
		"client_secret": []string{params.ClientSecret.Reveal()},
		"access_token":  []string{params.AccessToken.Reveal()},
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "access_tokens"},
		query:        q,
		skipAuth:     true,
		secrets:      []Secret{params.ClientSecret, params.AccessToken},
	}, nil)
}

// MigratePersonalToken exchanges a user's Personal API Token for an OAuth 2.0
// access token (POST /api/v1/access_tokens/migrate_personal_token). Never
// retries automatically.
func (s *AuthorizationService) MigratePersonalToken(ctx context.Context, params MigratePersonalTokenRequest) (MigratePersonalTokenResponse, *Response, error) {
	if strings.TrimSpace(params.ClientID) == "" {
		return MigratePersonalTokenResponse{}, nil, errors.New("todoist: client_id is required")
	}
	if params.ClientSecret.IsZero() {
		return MigratePersonalTokenResponse{}, nil, errors.New("todoist: client_secret is required")
	}
	if params.PersonalToken.IsZero() {
		return MigratePersonalTokenResponse{}, nil, errors.New("todoist: personal_token is required")
	}
	if strings.TrimSpace(params.Scope) == "" {
		return MigratePersonalTokenResponse{}, nil, errors.New("todoist: scope is required")
	}
	wire := migratePersonalTokenWire{
		ClientID:      params.ClientID,
		ClientSecret:  params.ClientSecret.Reveal(),
		PersonalToken: params.PersonalToken.Reveal(),
		Scope:         params.Scope,
	}
	var out MigratePersonalTokenResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "access_tokens", "migrate_personal_token"},
		body:         wire,
		skipAuth:     true,
		secrets:      []Secret{params.ClientSecret, params.PersonalToken},
	}, &out)
	return out, resp, err
}
