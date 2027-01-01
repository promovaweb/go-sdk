package supabase

import (
	"context"
	"errors"
	"net/http"
	"net/url"
)

// SecretsService provides Secrets operations on the Supabase Management API.
type SecretsService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}

// SecretsDeleteProjectAPIKeyParams holds query parameters for [SecretsService.DeleteProjectAPIKey].
type SecretsDeleteProjectAPIKeyParams struct {
	// Reveal sets the "reveal" query parameter: Boolean string, true or false.
	Reveal string
	// WasCompromised sets the "was_compromised" query parameter: Boolean string, true or false.
	WasCompromised string
	// Reason sets the "reason" query parameter.
	Reason string
}

// toValues converts p into URL query values.
func (p *SecretsDeleteProjectAPIKeyParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.Reveal != "" {
		q.Set("reveal", p.Reveal)
	}
	if p.WasCompromised != "" {
		q.Set("was_compromised", p.WasCompromised)
	}
	if p.Reason != "" {
		q.Set("reason", p.Reason)
	}
	return q
}

// SecretsGetProjectAPIKeyParams holds query parameters for [SecretsService.GetProjectAPIKey].
type SecretsGetProjectAPIKeyParams struct {
	// Reveal sets the "reveal" query parameter: Boolean string. Truthy values: `true`, `1`, `yes`, `on`, `y`, `enabled` Falsy values: `false`, `0`, `no`, `off`, `n`, `disabled`.
	Reveal string
}

// toValues converts p into URL query values.
func (p *SecretsGetProjectAPIKeyParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.Reveal != "" {
		q.Set("reveal", p.Reveal)
	}
	return q
}

// SecretsUpdateProjectAPIKeyParams holds query parameters for [SecretsService.UpdateProjectAPIKey].
type SecretsUpdateProjectAPIKeyParams struct {
	// Reveal sets the "reveal" query parameter: Boolean string. Truthy values: `true`, `1`, `yes`, `on`, `y`, `enabled` Falsy values: `false`, `0`, `no`, `off`, `n`, `disabled`.
	Reveal string
}

// toValues converts p into URL query values.
func (p *SecretsUpdateProjectAPIKeyParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.Reveal != "" {
		q.Set("reveal", p.Reveal)
	}
	return q
}

// SecretsUpdateProjectLegacyAPIKeysParams holds query parameters for [SecretsService.UpdateProjectLegacyAPIKeys].
type SecretsUpdateProjectLegacyAPIKeysParams struct {
	// Enabled sets the "enabled" query parameter: Boolean string. Truthy values: `true`, `1`, `yes`, `on`, `y`, `enabled` Falsy values: `false`, `0`, `no`, `off`, `n`, `disabled`.
	Enabled string
}

// toValues converts p into URL query values.
func (p *SecretsUpdateProjectLegacyAPIKeysParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.Enabled != "" {
		q.Set("enabled", p.Enabled)
	}
	return q
}

// SecretsGetProjectAPIKeysParams holds query parameters for [SecretsService.GetProjectAPIKeys].
type SecretsGetProjectAPIKeysParams struct {
	// Reveal sets the "reveal" query parameter: Boolean string. Truthy values: `true`, `1`, `yes`, `on`, `y`, `enabled` Falsy values: `false`, `0`, `no`, `off`, `n`, `disabled`.
	Reveal string
}

// toValues converts p into URL query values.
func (p *SecretsGetProjectAPIKeysParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.Reveal != "" {
		q.Set("reveal", p.Reveal)
	}
	return q
}

// SecretsCreateProjectAPIKeyParams holds query parameters for [SecretsService.CreateProjectAPIKey].
type SecretsCreateProjectAPIKeyParams struct {
	// Reveal sets the "reveal" query parameter: Boolean string. Truthy values: `true`, `1`, `yes`, `on`, `y`, `enabled` Falsy values: `false`, `0`, `no`, `off`, `n`, `disabled`.
	Reveal string
}

// toValues converts p into URL query values.
func (p *SecretsCreateProjectAPIKeyParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.Reveal != "" {
		q.Set("reveal", p.Reveal)
	}
	return q
}

// DeleteProjectAPIKey calls DELETE /v1/projects/{ref}/api-keys/{id}: Deletes an API key for the project.
//
// Warning: this is a destructive or state-mutating operation and is never
// retried automatically after failure.
func (s *SecretsService) DeleteProjectAPIKey(ctx context.Context, ref string, iD string, params *SecretsDeleteProjectAPIKeyParams) (*APIKeyResponse, *Response, error) {
	var out APIKeyResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"v1", "projects", ref, "api-keys", iD},
		query:        params.toValues(),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetProjectAPIKey calls GET /v1/projects/{ref}/api-keys/{id}: Get API key.
func (s *SecretsService) GetProjectAPIKey(ctx context.Context, ref string, iD string, params *SecretsGetProjectAPIKeyParams) (*APIKeyResponse, *Response, error) {
	var out APIKeyResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "api-keys", iD},
		query:        params.toValues(),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateProjectAPIKey calls PATCH /v1/projects/{ref}/api-keys/{id}: Updates an API key for the project.
func (s *SecretsService) UpdateProjectAPIKey(ctx context.Context, ref string, iD string, body UpdateAPIKeyBody, params *SecretsUpdateProjectAPIKeyParams) (*APIKeyResponse, *Response, error) {
	var out APIKeyResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"v1", "projects", ref, "api-keys", iD},
		query:        params.toValues(),
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetProjectLegacyAPIKeys calls GET /v1/projects/{ref}/api-keys/legacy: Check whether JWT based legacy (anon, service_role) API keys are enabled. This API endpoint will be removed in the future, check for HTTP 404 Not Found..
func (s *SecretsService) GetProjectLegacyAPIKeys(ctx context.Context, ref string) (*LegacyAPIKeysResponse, *Response, error) {
	var out LegacyAPIKeysResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "api-keys", "legacy"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateProjectLegacyAPIKeys calls PUT /v1/projects/{ref}/api-keys/legacy: Disable or re-enable JWT based legacy (anon, service_role) API keys. This API endpoint will be removed in the future, check for HTTP 404 Not Found..
func (s *SecretsService) UpdateProjectLegacyAPIKeys(ctx context.Context, ref string, params *SecretsUpdateProjectLegacyAPIKeysParams) (*LegacyAPIKeysResponse, *Response, error) {
	var out LegacyAPIKeysResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"v1", "projects", ref, "api-keys", "legacy"},
		query:        params.toValues(),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetProjectAPIKeys calls GET /v1/projects/{ref}/api-keys: Get project api keys.
func (s *SecretsService) GetProjectAPIKeys(ctx context.Context, ref string, params *SecretsGetProjectAPIKeysParams) ([]APIKeyResponse, *Response, error) {
	var out []APIKeyResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "api-keys"},
		query:        params.toValues(),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// CreateProjectAPIKey calls POST /v1/projects/{ref}/api-keys: Creates a new API key for the project.
func (s *SecretsService) CreateProjectAPIKey(ctx context.Context, ref string, body CreateAPIKeyBody, params *SecretsCreateProjectAPIKeyParams) (*APIKeyResponse, *Response, error) {
	var out APIKeyResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "api-keys"},
		query:        params.toValues(),
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetPgsodiumConfig calls GET /v1/projects/{ref}/pgsodium: Gets project's pgsodium config.
func (s *SecretsService) GetPgsodiumConfig(ctx context.Context, ref string) (*PgsodiumConfigResponse, *Response, error) {
	var out PgsodiumConfigResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "pgsodium"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdatePgsodiumRootKey calls PUT /v1/projects/{ref}/pgsodium: Updates project's pgsodium config. Updating the root_key can cause all data encrypted with the older key to become inaccessible..
//
// Warning: this is a destructive or state-mutating operation and is never
// retried automatically after failure.
func (s *SecretsService) UpdatePgsodiumRootKey(ctx context.Context, ref string, body UpdatePgsodiumConfigBody) (*PgsodiumConfigResponse, *Response, error) {
	var out PgsodiumConfigResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"v1", "projects", ref, "pgsodium"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// BulkDeleteSecrets calls DELETE /v1/projects/{ref}/secrets: Bulk delete secrets.
//
// Warning: this is a destructive or state-mutating operation and is never
// retried automatically after failure.
func (s *SecretsService) BulkDeleteSecrets(ctx context.Context, ref string, body []string) (*Response, error) {
	if len(body) == 0 {
		return nil, errors.New("supabase: secrets batch to delete must not be empty")
	}
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"v1", "projects", ref, "secrets"},
		body:         body,
	}, nil)
}

// ListSecrets calls GET /v1/projects/{ref}/secrets: List all secrets.
func (s *SecretsService) ListSecrets(ctx context.Context, ref string) ([]SecretResponse, *Response, error) {
	var out []SecretResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "secrets"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// BulkCreateSecrets calls POST /v1/projects/{ref}/secrets: Bulk create secrets.
func (s *SecretsService) BulkCreateSecrets(ctx context.Context, ref string, body []SecretInput) (*Response, error) {
	if len(body) == 0 {
		return nil, errors.New("supabase: secrets batch to create must not be empty")
	}
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "secrets"},
		body:         body,
	}, nil)
}
