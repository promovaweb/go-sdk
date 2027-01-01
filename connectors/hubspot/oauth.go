package hubspot

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// ExchangeTokenParams carries the parameters for exchanging an OAuth 2.0
// authorization code for access and refresh tokens via POST /oauth/v1/token.
type ExchangeTokenParams struct {
	// ClientID is the HubSpot OAuth app client identifier.
	ClientID string
	// ClientSecret is the HubSpot OAuth app client secret wrapped in [Secret].
	ClientSecret Secret
	// RedirectURI is the redirect URI registered on the HubSpot app.
	RedirectURI string
	// Code is the single-use authorization code returned by HubSpot.
	Code Secret
	// CodeVerifier is the optional PKCE code verifier.
	CodeVerifier Secret
	// Scope optionally restricts requested scopes.
	Scope string
}

// RefreshTokenParams carries the parameters for refreshing an OAuth 2.0 access
// token via POST /oauth/v1/token.
type RefreshTokenParams struct {
	// ClientID is the HubSpot OAuth app client identifier.
	ClientID string
	// ClientSecret is the HubSpot OAuth app client secret wrapped in [Secret].
	ClientSecret Secret
	// RefreshToken is the refresh token wrapped in [Secret].
	RefreshToken Secret
	// Scope optionally restricts requested scopes.
	Scope string
}

// OAuthTokenResult represents the token payload returned by POST
// /oauth/v1/token. Sensitive token values are wrapped in [Secret].
type OAuthTokenResult struct {
	// AccessToken is the issued OAuth 2.0 access token wrapped in [Secret].
	AccessToken Secret `json:"access_token"`
	// RefreshToken is the refresh token wrapped in [Secret].
	RefreshToken Secret `json:"refresh_token"`
	// IDToken is the optional OpenID Connect ID token wrapped in [Secret].
	IDToken Secret `json:"id_token,omitzero"`
	// TokenType is the token type (typically "bearer").
	TokenType string `json:"token_type"`
	// TokenUse describes the token usage classification.
	TokenUse string `json:"token_use,omitzero"`
	// ExpiresIn is the access token lifetime in seconds (typically 1800).
	ExpiresIn int64 `json:"expires_in"`
	// HubID is the HubSpot portal ID, if included.
	HubID int64 `json:"hub_id,omitzero"`
	// UserID is the authorizing HubSpot user ID, if included.
	UserID int64 `json:"user_id,omitzero"`
	// Scopes lists the granted OAuth scopes, if included.
	Scopes []string `json:"scopes,omitzero"`
}

// SignedAccessToken represents the signed access token metadata embedded in
// [AccessTokenInfo].
type SignedAccessToken struct {
	// AppID is the HubSpot app ID.
	AppID int64 `json:"appId"`
	// AppInstallID is the unique app installation identifier.
	AppInstallID string `json:"appInstallId"`
	// Audience is the token audience.
	Audience string `json:"audience"`
	// ExpiresAt is the Unix millisecond expiration timestamp.
	ExpiresAt int64 `json:"expiresAt"`
	// HubID is the HubSpot portal ID.
	HubID int64 `json:"hubId"`
	// Hublet identifies the HubSpot regional hublet.
	Hublet string `json:"hublet"`
	// InstallingUserID is the user ID that installed the app.
	InstallingUserID int64 `json:"installingUserId"`
	// IsPrivateDistribution reports whether the app is privately distributed.
	IsPrivateDistribution bool `json:"isPrivateDistribution"`
	// IsServiceAccount reports whether the token belongs to a service account.
	IsServiceAccount bool `json:"isServiceAccount"`
	// IsUserLevel reports whether the token is user-level.
	IsUserLevel bool `json:"isUserLevel"`
	// NewSignature is the rotated token signature wrapped in [Secret].
	NewSignature Secret `json:"newSignature"`
	// Signature is the token signature wrapped in [Secret].
	Signature Secret `json:"signature"`
	// Scopes is the comma-separated scope string.
	Scopes string `json:"scopes"`
	// ScopeToScopeGroupPks maps scope group primary keys.
	ScopeToScopeGroupPks string `json:"scopeToScopeGroupPks"`
	// TrialScopes lists trial scopes.
	TrialScopes string `json:"trialScopes"`
	// TrialScopeToScopeGroupPks maps trial scope group primary keys.
	TrialScopeToScopeGroupPks string `json:"trialScopeToScopeGroupPks"`
	// UserID is the HubSpot user ID.
	UserID int64 `json:"userId"`
}

// AccessTokenInfo represents the metadata returned by GET
// /oauth/v1/access-tokens/{token}.
type AccessTokenInfo struct {
	// Token is the inspected access token wrapped in [Secret].
	Token Secret `json:"token"`
	// TokenType is the token type (typically "access").
	TokenType string `json:"token_type"`
	// User is the authorizing user's email address, if present.
	User string `json:"user,omitzero"`
	// UserID is the authorizing HubSpot user ID.
	UserID int64 `json:"user_id"`
	// HubDomain is the HubSpot account domain.
	HubDomain string `json:"hub_domain,omitzero"`
	// HubID is the HubSpot portal ID.
	HubID int64 `json:"hub_id"`
	// AppID is the HubSpot OAuth app ID.
	AppID int64 `json:"app_id"`
	// ExpiresIn is the remaining lifetime in seconds.
	ExpiresIn int64 `json:"expires_in"`
	// Scopes lists the granted OAuth scopes.
	Scopes []string `json:"scopes"`
	// IsPrivateDistribution reports whether the app is privately distributed.
	IsPrivateDistribution bool `json:"is_private_distribution,omitzero"`
	// SignedAccessToken holds optional signed token metadata.
	SignedAccessToken *SignedAccessToken `json:"signed_access_token,omitzero"`
}

// RefreshTokenInfo represents the metadata returned by GET
// /oauth/v1/refresh-tokens/{token}.
type RefreshTokenInfo struct {
	// Token is the inspected refresh token wrapped in [Secret].
	Token Secret `json:"token"`
	// TokenType is the token type (typically "refresh").
	TokenType string `json:"token_type"`
	// ClientID is the OAuth app client ID.
	ClientID string `json:"client_id"`
	// User is the authorizing user's email address, if present.
	User string `json:"user,omitzero"`
	// UserID is the authorizing HubSpot user ID.
	UserID int64 `json:"user_id"`
	// HubDomain is the HubSpot account domain.
	HubDomain string `json:"hub_domain,omitzero"`
	// HubID is the HubSpot portal ID.
	HubID int64 `json:"hub_id"`
	// Scopes lists the granted OAuth scopes.
	Scopes []string `json:"scopes"`
}

// OAuthService provides HubSpot OAuth v1 token exchange, refresh, inspection,
// and revocation operations.
type OAuthService struct {
	// client is the parent HubSpot API client.
	client *Client
}

// ExchangeToken exchanges an OAuth 2.0 authorization code for access and
// refresh tokens. ExchangeToken never retries automatically and scrubs
// credentials from any error response.
func (s *OAuthService) ExchangeToken(ctx context.Context, params ExchangeTokenParams) (OAuthTokenResult, *Response, error) {
	if strings.TrimSpace(params.ClientID) == "" || params.ClientSecret.IsZero() || params.Code.IsZero() {
		return OAuthTokenResult{}, nil, errors.New("hubspot: clientId, clientSecret, and code are required")
	}
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("client_id", params.ClientID)
	form.Set("client_secret", params.ClientSecret.Reveal())
	form.Set("code", params.Code.Reveal())
	if params.RedirectURI != "" {
		form.Set("redirect_uri", params.RedirectURI)
	}
	if !params.CodeVerifier.IsZero() {
		form.Set("code_verifier", params.CodeVerifier.Reveal())
	}
	if params.Scope != "" {
		form.Set("scope", params.Scope)
	}
	secrets := []string{params.ClientSecret.Reveal(), params.Code.Reveal(), params.CodeVerifier.Reveal()}
	var out OAuthTokenResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: oauthPath(s.client.versions.OAuth, "token"),
		formBody:     form,
		skipAuth:     true,
		secrets:      secrets,
	}, &out)
	if err != nil {
		return OAuthTokenResult{}, resp, err
	}
	return out, resp, nil
}

// RefreshToken requests a new access token using a refresh token. RefreshToken
// never retries automatically and scrubs credentials from any error response.
func (s *OAuthService) RefreshToken(ctx context.Context, params RefreshTokenParams) (OAuthTokenResult, *Response, error) {
	if strings.TrimSpace(params.ClientID) == "" || params.ClientSecret.IsZero() || params.RefreshToken.IsZero() {
		return OAuthTokenResult{}, nil, errors.New("hubspot: clientId, clientSecret, and refreshToken are required")
	}
	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("client_id", params.ClientID)
	form.Set("client_secret", params.ClientSecret.Reveal())
	form.Set("refresh_token", params.RefreshToken.Reveal())
	if params.Scope != "" {
		form.Set("scope", params.Scope)
	}
	secrets := []string{params.ClientSecret.Reveal(), params.RefreshToken.Reveal()}
	var out OAuthTokenResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: oauthPath(s.client.versions.OAuth, "token"),
		formBody:     form,
		skipAuth:     true,
		secrets:      secrets,
	}, &out)
	if err != nil {
		return OAuthTokenResult{}, resp, err
	}
	return out, resp, nil
}

// GetAccessTokenInfo retrieves metadata for an OAuth access token via GET
// /oauth/v1/access-tokens/{token}. The token is redacted from debug logs and
// error messages even though HubSpot passes it in the URL path.
func (s *OAuthService) GetAccessTokenInfo(ctx context.Context, token Secret) (AccessTokenInfo, *Response, error) {
	raw := token.Reveal()
	if err := validatePathSegment(raw); err != nil {
		return AccessTokenInfo{}, nil, errors.New("hubspot: access token must not be empty or a path traversal segment")
	}
	var out AccessTokenInfo
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: oauthPath(s.client.versions.OAuth, "access-tokens", raw),
		skipAuth:     true,
		logPath:      "/oauth/" + s.client.versions.OAuth + "/access-tokens/" + redactedValue,
		secrets:      []string{raw},
	}, &out)
	if err != nil {
		return AccessTokenInfo{}, resp, err
	}
	return out, resp, nil
}

// GetRefreshTokenInfo retrieves metadata for an OAuth refresh token via GET
// /oauth/v1/refresh-tokens/{token}. The token is redacted from debug logs and
// error messages even though HubSpot passes it in the URL path.
func (s *OAuthService) GetRefreshTokenInfo(ctx context.Context, token Secret) (RefreshTokenInfo, *Response, error) {
	raw := token.Reveal()
	if err := validatePathSegment(raw); err != nil {
		return RefreshTokenInfo{}, nil, errors.New("hubspot: refresh token must not be empty or a path traversal segment")
	}
	var out RefreshTokenInfo
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: oauthPath(s.client.versions.OAuth, "refresh-tokens", raw),
		skipAuth:     true,
		logPath:      "/oauth/" + s.client.versions.OAuth + "/refresh-tokens/" + redactedValue,
		secrets:      []string{raw},
	}, &out)
	if err != nil {
		return RefreshTokenInfo{}, resp, err
	}
	return out, resp, nil
}

// DeleteRefreshToken revokes an OAuth refresh token via DELETE
// /oauth/v1/refresh-tokens/{token}. Destructive operation: DeleteRefreshToken
// never retries automatically and redacts the token from logs and errors.
func (s *OAuthService) DeleteRefreshToken(ctx context.Context, token Secret) (*Response, error) {
	raw := token.Reveal()
	if err := validatePathSegment(raw); err != nil {
		return nil, errors.New("hubspot: refresh token must not be empty or a path traversal segment")
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: oauthPath(s.client.versions.OAuth, "refresh-tokens", raw),
		skipAuth:     true,
		logPath:      "/oauth/" + s.client.versions.OAuth + "/refresh-tokens/" + redactedValue,
		secrets:      []string{raw},
	}, nil)
}
