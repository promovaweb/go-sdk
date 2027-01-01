package clickup

import (
	"context"
	"encoding/json"
	"net/http"
)

// AuthService provides operations for ClickUp Auth endpoints.
type AuthService struct {
	// client is the parent ClickUp API client.
	client *Client
}

// AuthExchangeOAuthCodeRequest represents a ClickUp API Auth object.
type AuthExchangeOAuthCodeRequest struct {
	// ClientID: OAuth app client id
	ClientID StringID `json:"client_id,omitempty"`
	// ClientSecret: OAuth app client secret
	ClientSecret Secret `json:"client_secret,omitzero"`
	// Code: Code given in redirect url
	Code string `json:"code,omitempty"`
}

// MarshalJSON encodes AuthExchangeOAuthCodeRequest for the ClickUp API wire format, serializing
// Secret fields using their revealed credential values.
func (r AuthExchangeOAuthCodeRequest) MarshalJSON() ([]byte, error) {
	type wire struct {
		ClientID     StringID `json:"client_id,omitempty"`
		ClientSecret string   `json:"client_secret,omitempty"`
		Code         string   `json:"code,omitempty"`
	}
	return json.Marshal(wire{
		ClientID:     r.ClientID,
		ClientSecret: r.ClientSecret.Reveal(),
		Code:         r.Code,
	})
}

// AuthExchangeOAuthCodeResponse represents a ClickUp API Auth object.
type AuthExchangeOAuthCodeResponse struct {
	// AccessToken is the access_token field.
	AccessToken Secret `json:"access_token,omitzero"`
}

// AuthGetOIDCUserInfoResponse represents a ClickUp API Auth object.
type AuthGetOIDCUserInfoResponse struct {
	// Sub: The ClickUp user id, as a string.
	Sub string `json:"sub,omitempty"`
	// Name: Display name. Requires the profile scope.
	Name string `json:"name,omitempty"`
	// GivenName: Given name. Requires the profile scope.
	GivenName string `json:"given_name,omitempty"`
	// FamilyName: Family name, empty when unknown. Requires the profile scope.
	FamilyName string `json:"family_name,omitempty"`
	// Picture: Avatar URL, absent when the user has none. Requires the profile scope.
	Picture string `json:"picture,omitempty"`
	// Email: Email address. Requires the email scope.
	Email string `json:"email,omitempty"`
	// EmailVerified: Whether the email address was verified. Requires the email scope.
	EmailVerified bool `json:"email_verified,omitempty"`
}

// AuthGetOIDCJWKSResponseKey represents a ClickUp API Auth object.
type AuthGetOIDCJWKSResponseKey struct {
	// KTY is the kty field.
	KTY string `json:"kty,omitempty"`
	// KID: Key id, matched against the id_token header.
	KID string `json:"kid,omitempty"`
	// Alg is the alg field.
	Alg string `json:"alg,omitempty"`
	// Use is the use field.
	Use string `json:"use,omitempty"`
	// N: RSA modulus, base64url.
	N string `json:"n,omitempty"`
	// E: RSA public exponent, base64url.
	E string `json:"e,omitempty"`
}

// AuthGetOIDCJWKSResponse represents a ClickUp API Auth object.
type AuthGetOIDCJWKSResponse struct {
	// Keys is the keys field.
	Keys []AuthGetOIDCJWKSResponseKey `json:"keys,omitempty"`
}

// ExchangeOAuthCode calls POST /v2/oauth/token (Get Access Token).
func (s *AuthService) ExchangeOAuthCode(ctx context.Context, req AuthExchangeOAuthCodeRequest) (AuthExchangeOAuthCodeResponse, *Response, error) {
	var out AuthExchangeOAuthCodeResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("oauth", "token"),
		body:         req,
		skipAuth:     true,
	}, &out)
	return out, resp, err
}

// GetAuthorizedUser calls GET /v2/user (Get Authorized User).
func (s *AuthService) GetAuthorizedUser(ctx context.Context) (AuthorizedUserResponse, *Response, error) {
	var out AuthorizedUserResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("user"),
	}, &out)
	return out, resp, err
}

// GetOIDCUserInfo calls GET /api/v3/users/userinfo (OpenID Connect userinfo).
func (s *AuthService) GetOIDCUserInfo(ctx context.Context) (AuthGetOIDCUserInfoResponse, *Response, error) {
	var out AuthGetOIDCUserInfoResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("users", "userinfo"),
	}, &out)
	return out, resp, err
}

// PostOIDCUserInfo calls POST /api/v3/users/userinfo (OpenID Connect userinfo).
func (s *AuthService) PostOIDCUserInfo(ctx context.Context) (AuthGetOIDCUserInfoResponse, *Response, error) {
	var out AuthGetOIDCUserInfoResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v3Path("users", "userinfo"),
	}, &out)
	return out, resp, err
}

// GetOIDCJWKS calls GET /api/v3/utils/oidc/jwks (OpenID Connect JSON Web Key Set).
func (s *AuthService) GetOIDCJWKS(ctx context.Context) (AuthGetOIDCJWKSResponse, *Response, error) {
	var out AuthGetOIDCJWKSResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("utils", "oidc", "jwks"),
		skipAuth:     true,
	}, &out)
	return out, resp, err
}
