package supabase

import (
	"context"
	"net/http"
	"net/url"
)

// OAuthService provides OAuth operations on the Supabase Management API.
type OAuthService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}

// OAuthAuthorizeProjectClaimParams holds query parameters for [OAuthService.AuthorizeProjectClaim].
type OAuthAuthorizeProjectClaimParams struct {
	// ProjectRef sets the "project_ref" query parameter: Project ref.
	ProjectRef string
	// ClientID sets the "client_id" query parameter.
	ClientID string
	// ResponseType sets the "response_type" query parameter.
	ResponseType string
	// RedirectURI sets the "redirect_uri" query parameter.
	RedirectURI string
	// State sets the "state" query parameter.
	State string
	// ResponseMode sets the "response_mode" query parameter.
	ResponseMode string
	// CodeChallenge sets the "code_challenge" query parameter.
	CodeChallenge string
	// CodeChallengeMethod sets the "code_challenge_method" query parameter.
	CodeChallengeMethod string
}

// toValues converts p into URL query values.
func (p *OAuthAuthorizeProjectClaimParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.ProjectRef != "" {
		q.Set("project_ref", p.ProjectRef)
	}
	if p.ClientID != "" {
		q.Set("client_id", p.ClientID)
	}
	if p.ResponseType != "" {
		q.Set("response_type", p.ResponseType)
	}
	if p.RedirectURI != "" {
		q.Set("redirect_uri", p.RedirectURI)
	}
	if p.State != "" {
		q.Set("state", p.State)
	}
	if p.ResponseMode != "" {
		q.Set("response_mode", p.ResponseMode)
	}
	if p.CodeChallenge != "" {
		q.Set("code_challenge", p.CodeChallenge)
	}
	if p.CodeChallengeMethod != "" {
		q.Set("code_challenge_method", p.CodeChallengeMethod)
	}
	return q
}

// OAuthAuthorizeParams holds query parameters for [OAuthService.Authorize].
type OAuthAuthorizeParams struct {
	// ClientID sets the "client_id" query parameter.
	ClientID string
	// ResponseType sets the "response_type" query parameter.
	ResponseType string
	// RedirectURI sets the "redirect_uri" query parameter.
	RedirectURI string
	// Scope sets the "scope" query parameter.
	Scope string
	// State sets the "state" query parameter.
	State string
	// ResponseMode sets the "response_mode" query parameter.
	ResponseMode string
	// CodeChallenge sets the "code_challenge" query parameter.
	CodeChallenge string
	// CodeChallengeMethod sets the "code_challenge_method" query parameter.
	CodeChallengeMethod string
	// OrganizationSlug sets the "organization_slug" query parameter: Organization slug.
	OrganizationSlug string
	// ProjectRef sets the "project_ref" query parameter: Project ref.
	ProjectRef string
	// TargetFlow sets the "target_flow" query parameter: Partner sign-in hint sent by ChatGPT.
	TargetFlow string
	// IdpHint sets the "idp_hint" query parameter: Partner sign-in hint sent by Claude.
	IdpHint string
	// Resource indicator for MCP (Model Context Protocol) clients.
	Resource string
}

// toValues converts p into URL query values.
func (p *OAuthAuthorizeParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.ClientID != "" {
		q.Set("client_id", p.ClientID)
	}
	if p.ResponseType != "" {
		q.Set("response_type", p.ResponseType)
	}
	if p.RedirectURI != "" {
		q.Set("redirect_uri", p.RedirectURI)
	}
	if p.Scope != "" {
		q.Set("scope", p.Scope)
	}
	if p.State != "" {
		q.Set("state", p.State)
	}
	if p.ResponseMode != "" {
		q.Set("response_mode", p.ResponseMode)
	}
	if p.CodeChallenge != "" {
		q.Set("code_challenge", p.CodeChallenge)
	}
	if p.CodeChallengeMethod != "" {
		q.Set("code_challenge_method", p.CodeChallengeMethod)
	}
	if p.OrganizationSlug != "" {
		q.Set("organization_slug", p.OrganizationSlug)
	}
	if p.ProjectRef != "" {
		q.Set("project_ref", p.ProjectRef)
	}
	if p.TargetFlow != "" {
		q.Set("target_flow", p.TargetFlow)
	}
	if p.IdpHint != "" {
		q.Set("idp_hint", p.IdpHint)
	}
	if p.Resource != "" {
		q.Set("resource", p.Resource)
	}
	return q
}

// AuthorizeProjectClaim calls GET /v1/oauth/authorize/project-claim: Authorize user through oauth and claim a project.
func (s *OAuthService) AuthorizeProjectClaim(ctx context.Context, params *OAuthAuthorizeProjectClaimParams) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "oauth", "authorize", "project-claim"},
		query:        params.toValues(),
	}, nil)
}

// Authorize calls GET /v1/oauth/authorize: Authorize user through oauth.
func (s *OAuthService) Authorize(ctx context.Context, params *OAuthAuthorizeParams) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "oauth", "authorize"},
		query:        params.toValues(),
	}, nil)
}

// RevokeToken calls POST /v1/oauth/revoke: Revoke oauth app authorization and it's corresponding tokens.
func (s *OAuthService) RevokeToken(ctx context.Context, body OAUTHRevokeTokenBody) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "oauth", "revoke"},
		body:         body,
	}, nil)
}

// ExchangeToken calls POST /v1/oauth/token: Exchange auth code for user's access and refresh token.
func (s *OAuthService) ExchangeToken(ctx context.Context, body OAUTHTokenBody) (*OAUTHTokenResponse, *Response, error) {
	form, secrets := encodeFormBody(body)
	var out OAUTHTokenResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "oauth", "token"},
		rawBody:      []byte(form.Encode()),
		contentType:  "application/x-www-form-urlencoded",
		secrets:      secrets,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ExchangeProjectToken calls POST /v1/projects/{ref}/oauth/token: Exchange a workload token for a short-lived project JWT.
func (s *OAuthService) ExchangeProjectToken(ctx context.Context, ref string, body ProjectOAUTHTokenBody) (*ProjectOAUTHTokenResponse, *Response, error) {
	form, secrets := encodeFormBody(body)
	var out ProjectOAUTHTokenResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "oauth", "token"},
		rawBody:      []byte(form.Encode()),
		contentType:  "application/x-www-form-urlencoded",
		secrets:      secrets,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}
