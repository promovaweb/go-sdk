package composio

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
)

// ProjectsService exposes Composio Platform API v3.1 endpoints for Projects.
type ProjectsService struct {
	// client is the parent HTTP client.
	client *Client
}

// OwnedProjectListOptions holds URL query filters for [ProjectsService.ListOwned].
type OwnedProjectListOptions struct {
	// Limit sets the "limit" query parameter.
	Limit float64
	// Cursor sets the "cursor" query parameter.
	Cursor string
}

// toQuery encodes o into URL query values.
func (o *OwnedProjectListOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Limit != 0 {
		q.Set("limit", strconv.FormatFloat(o.Limit, 'f', -1, 64))
	}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	return q
}

// ListOwned calls GET /api/v3.1/org/owner/project/list.
func (s *ProjectsService) ListOwned(ctx context.Context, opts *OwnedProjectListOptions) (OwnedProjectListResponse, *Response, error) {
	var out OwnedProjectListResponse
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "org", "owner", "project", "list"},
		auth:         authOrgAPIKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// Create calls POST /api/v3.1/org/owner/project/new.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ProjectsService) Create(ctx context.Context, in ProjectCreateRequest) (ProjectCreateResponse, *Response, error) {
	var out ProjectCreateResponse
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "org", "owner", "project", "new"},
		auth:         authOrgAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// ProjectKeyListOptions holds URL query filters for [ProjectsService.ListAPIKeys].
type ProjectKeyListOptions struct {
	// Cursor sets the "cursor" query parameter.
	Cursor string
	// Limit sets the "limit" query parameter.
	Limit int
}

// toQuery encodes o into URL query values.
func (o *ProjectKeyListOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	if o.Limit != 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	return q
}

// ListAPIKeys calls GET /api/v3.1/org/owner/project/{id}/api_keys.
func (s *ProjectsService) ListAPIKeys(ctx context.Context, id string, opts *ProjectKeyListOptions) (ProjectKeyListResponse, *Response, error) {
	var out ProjectKeyListResponse
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "org", "owner", "project", id, "api_keys"},
		auth:         authOrgAPIKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// GetAPIKey calls GET /api/v3.1/org/owner/project/{id}/api_keys/{api_key_id}.
func (s *ProjectsService) GetAPIKey(ctx context.Context, id string, keyID string) (ProjectAPIKey, *Response, error) {
	var out ProjectAPIKey
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "org", "owner", "project", id, "api_keys", keyID},
		auth:         authOrgAPIKey,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// UpdateAPIKey calls PATCH /api/v3.1/org/owner/project/{id}/api_keys/{api_key_id}.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ProjectsService) UpdateAPIKey(ctx context.Context, id string, keyID string, in ProjectKeyUpdateRequest) (ProjectAPIKey, *Response, error) {
	var out ProjectAPIKey
	if in.Policy != nil && in.Policy.Mode == "scoped" && in.Policy.Permissions == nil {
		return out, nil, errors.New("composio: policy.permissions must be set when mode is scoped (pass [] to revoke all permissions)")
	}
	ro := requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v3.1", "org", "owner", "project", id, "api_keys", keyID},
		auth:         authOrgAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// ProjectDeleteOptions holds URL query filters for [ProjectsService.Delete].
type ProjectDeleteOptions struct {
	// RevokeOnDelete sets the "revoke_on_delete" query parameter.
	RevokeOnDelete *bool
}

// toQuery encodes o into URL query values.
func (o *ProjectDeleteOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.RevokeOnDelete != nil {
		q.Set("revoke_on_delete", strconv.FormatBool(*o.RevokeOnDelete))
	}
	return q
}

// Delete calls DELETE /api/v3.1/org/owner/project/{nano_id}.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ProjectsService) Delete(ctx context.Context, nanoID string, opts *ProjectDeleteOptions) (ProjectDeleteResponse, *Response, error) {
	var out ProjectDeleteResponse
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v3.1", "org", "owner", "project", nanoID},
		auth:         authOrgAPIKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// Get calls GET /api/v3.1/org/owner/project/{nano_id}.
func (s *ProjectsService) Get(ctx context.Context, nanoID string) (Project, *Response, error) {
	var out Project
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "org", "owner", "project", nanoID},
		auth:         authOrgAPIKey,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// Update calls PATCH /api/v3.1/org/owner/project/{nano_id}.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ProjectsService) Update(ctx context.Context, nanoID string, in ProjectUpdateRequest) (ProjectUpdateResponse, *Response, error) {
	var out ProjectUpdateResponse
	ro := requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v3.1", "org", "owner", "project", nanoID},
		auth:         authOrgAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// RegenerateAPIKey calls POST /api/v3.1/org/owner/project/{nano_id}/regenerate_api_key.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ProjectsService) RegenerateAPIKey(ctx context.Context, nanoID string) (ProjectKeyRegenResponse, *Response, error) {
	var out ProjectKeyRegenResponse
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "org", "owner", "project", nanoID, "regenerate_api_key"},
		auth:         authOrgAPIKey,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// ProjectListOptions holds URL query filters for [ProjectsService.List].
type ProjectListOptions struct {
	// ListAllOrgProjects sets the "list_all_org_projects" query parameter.
	ListAllOrgProjects *bool
	// Limit sets the "limit" query parameter.
	Limit int
	// Cursor sets the "cursor" query parameter.
	Cursor string
}

// toQuery encodes o into URL query values.
func (o *ProjectListOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.ListAllOrgProjects != nil {
		q.Set("list_all_org_projects", strconv.FormatBool(*o.ListAllOrgProjects))
	}
	if o.Limit != 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	return q
}

// List calls GET /api/v3.1/org/project/list.
func (s *ProjectsService) List(ctx context.Context, opts *ProjectListOptions) (ProjectListResponse, *Response, error) {
	var out ProjectListResponse
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "org", "project", "list"},
		auth:         authUserAPIKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// UsageSummary calls POST /api/v3.1/project/usage/summary.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ProjectsService) UsageSummary(ctx context.Context, in ProjectUsageSummaryRequest) (UsageSummary, *Response, error) {
	var out UsageSummary
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "project", "usage", "summary"},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// UsageByEntity calls POST /api/v3.1/project/usage/{entity_type}.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ProjectsService) UsageByEntity(ctx context.Context, entityType string, in ProjectUsageEntityRequest) (UsageByEntity, *Response, error) {
	var out UsageByEntity
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "project", "usage", entityType},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}
