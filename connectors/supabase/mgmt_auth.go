package supabase

import (
	"context"
	"net/http"
)

// AuthConfigService provides Auth operations on the Supabase Management API.
type AuthConfigService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}

// RemoveProjectSigningKey calls DELETE /v1/projects/{ref}/config/auth/signing-keys/{id}: Remove a signing key from a project. Only possible if the key has been in revoked status for a while..
func (s *AuthConfigService) RemoveProjectSigningKey(ctx context.Context, iD string, ref string) (*SigningKeyResponse, *Response, error) {
	var out SigningKeyResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"v1", "projects", ref, "config", "auth", "signing-keys", iD},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetProjectSigningKey calls GET /v1/projects/{ref}/config/auth/signing-keys/{id}: Get information about a signing key.
func (s *AuthConfigService) GetProjectSigningKey(ctx context.Context, iD string, ref string) (*SigningKeyResponse, *Response, error) {
	var out SigningKeyResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "config", "auth", "signing-keys", iD},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateProjectSigningKey calls PATCH /v1/projects/{ref}/config/auth/signing-keys/{id}: Update a signing key, mainly its status.
func (s *AuthConfigService) UpdateProjectSigningKey(ctx context.Context, iD string, ref string, body UpdateSigningKeyBody) (*SigningKeyResponse, *Response, error) {
	var out SigningKeyResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"v1", "projects", ref, "config", "auth", "signing-keys", iD},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetLegacySigningKey calls GET /v1/projects/{ref}/config/auth/signing-keys/legacy: Get the signing key information for the JWT secret imported as signing key for this project. This endpoint will be removed in the future, check for HTTP 404 Not Found..
func (s *AuthConfigService) GetLegacySigningKey(ctx context.Context, ref string) (*SigningKeyResponse, *Response, error) {
	var out SigningKeyResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "config", "auth", "signing-keys", "legacy"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// CreateLegacySigningKey calls POST /v1/projects/{ref}/config/auth/signing-keys/legacy: Set up the project's existing JWT secret as an in_use JWT signing key. This endpoint will be removed in the future always check for HTTP 404 Not Found..
func (s *AuthConfigService) CreateLegacySigningKey(ctx context.Context, ref string) (*SigningKeyResponse, *Response, error) {
	var out SigningKeyResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "config", "auth", "signing-keys", "legacy"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetProjectSigningKeys calls GET /v1/projects/{ref}/config/auth/signing-keys: List all signing keys for the project.
func (s *AuthConfigService) GetProjectSigningKeys(ctx context.Context, ref string) (*SigningKeysResponse, *Response, error) {
	var out SigningKeysResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "config", "auth", "signing-keys"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// CreateProjectSigningKey calls POST /v1/projects/{ref}/config/auth/signing-keys: Create a new signing key for the project in standby status.
func (s *AuthConfigService) CreateProjectSigningKey(ctx context.Context, ref string, body CreateSigningKeyBody) (*SigningKeyResponse, *Response, error) {
	var out SigningKeyResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "config", "auth", "signing-keys"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// DeleteSSOProvider calls DELETE /v1/projects/{ref}/config/auth/sso/providers/{provider_id}: Removes a SSO provider by its UUID.
func (s *AuthConfigService) DeleteSSOProvider(ctx context.Context, ref string, providerID string) (*DeleteProviderResponse, *Response, error) {
	var out DeleteProviderResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"v1", "projects", ref, "config", "auth", "sso", "providers", providerID},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetSSOProvider calls GET /v1/projects/{ref}/config/auth/sso/providers/{provider_id}: Gets a SSO provider by its UUID.
func (s *AuthConfigService) GetSSOProvider(ctx context.Context, ref string, providerID string) (*GetProviderResponse, *Response, error) {
	var out GetProviderResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "config", "auth", "sso", "providers", providerID},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateSSOProvider calls PUT /v1/projects/{ref}/config/auth/sso/providers/{provider_id}: Updates a SSO provider by its UUID.
func (s *AuthConfigService) UpdateSSOProvider(ctx context.Context, ref string, providerID string, body UpdateProviderBody) (*UpdateProviderResponse, *Response, error) {
	var out UpdateProviderResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"v1", "projects", ref, "config", "auth", "sso", "providers", providerID},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ListSSOProvider calls GET /v1/projects/{ref}/config/auth/sso/providers: Lists all SSO providers.
func (s *AuthConfigService) ListSSOProvider(ctx context.Context, ref string) (*ListProvidersResponse, *Response, error) {
	var out ListProvidersResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "config", "auth", "sso", "providers"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// CreateSSOProvider calls POST /v1/projects/{ref}/config/auth/sso/providers: Creates a new SSO provider.
func (s *AuthConfigService) CreateSSOProvider(ctx context.Context, ref string, body CreateProviderBody) (*CreateProviderResponse, *Response, error) {
	var out CreateProviderResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "config", "auth", "sso", "providers"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// DeleteProjectTPAIntegration calls DELETE /v1/projects/{ref}/config/auth/third-party-auth/{tpa_id}: Removes a third-party auth integration.
func (s *AuthConfigService) DeleteProjectTPAIntegration(ctx context.Context, ref string, tPAID string) (*ThirdPartyAuth, *Response, error) {
	var out ThirdPartyAuth
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"v1", "projects", ref, "config", "auth", "third-party-auth", tPAID},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetProjectTPAIntegration calls GET /v1/projects/{ref}/config/auth/third-party-auth/{tpa_id}: Get a third-party integration.
func (s *AuthConfigService) GetProjectTPAIntegration(ctx context.Context, ref string, tPAID string) (*ThirdPartyAuth, *Response, error) {
	var out ThirdPartyAuth
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "config", "auth", "third-party-auth", tPAID},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ListProjectTPAIntegrations calls GET /v1/projects/{ref}/config/auth/third-party-auth: Lists all third-party auth integrations.
func (s *AuthConfigService) ListProjectTPAIntegrations(ctx context.Context, ref string) ([]ThirdPartyAuth, *Response, error) {
	var out []ThirdPartyAuth
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "config", "auth", "third-party-auth"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// CreateProjectTPAIntegration calls POST /v1/projects/{ref}/config/auth/third-party-auth: Creates a new third-party auth integration.
func (s *AuthConfigService) CreateProjectTPAIntegration(ctx context.Context, ref string, body CreateThirdPartyAuthBody) (*ThirdPartyAuth, *Response, error) {
	var out ThirdPartyAuth
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "config", "auth", "third-party-auth"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetAuthServiceConfig calls GET /v1/projects/{ref}/config/auth: Gets project's auth config.
func (s *AuthConfigService) GetAuthServiceConfig(ctx context.Context, ref string) (*AuthConfigResponse, *Response, error) {
	var out AuthConfigResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "config", "auth"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateAuthServiceConfig calls PATCH /v1/projects/{ref}/config/auth: Updates a project's auth config.
func (s *AuthConfigService) UpdateAuthServiceConfig(ctx context.Context, ref string, body UpdateAuthConfigBody) (*AuthConfigResponse, *Response, error) {
	var out AuthConfigResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"v1", "projects", ref, "config", "auth"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}
