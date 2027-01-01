package composio

import (
	"context"
	"iter"
	"net/http"
	"net/url"
	"strconv"
)

// AuthConfigsService exposes Composio Platform API v3.1 endpoints for AuthConfigs.
type AuthConfigsService struct {
	// client is the parent HTTP client.
	client *Client
}

// AuthConfigListOptions holds URL query filters for [AuthConfigsService.List].
type AuthConfigListOptions struct {
	// IsComposioManaged sets the "is_composio_managed" query parameter.
	IsComposioManaged string
	// ToolkitSlug sets the "toolkit_slug" query parameter.
	ToolkitSlug string
	// DeprecatedAppID sets the "deprecated_app_id" query parameter.
	DeprecatedAppID string
	// DeprecatedStatus sets the "deprecated_status" query parameter.
	DeprecatedStatus string
	// ShowDisabled sets the "show_disabled" query parameter.
	ShowDisabled *bool
	// Search sets the "search" query parameter.
	Search string
	// Limit sets the "limit" query parameter.
	Limit float64
	// Cursor sets the "cursor" query parameter.
	Cursor string
}

// toQuery encodes o into URL query values.
func (o *AuthConfigListOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.IsComposioManaged != "" {
		q.Set("is_composio_managed", o.IsComposioManaged)
	}
	if o.ToolkitSlug != "" {
		q.Set("toolkit_slug", o.ToolkitSlug)
	}
	if o.DeprecatedAppID != "" {
		q.Set("deprecated_app_id", o.DeprecatedAppID)
	}
	if o.DeprecatedStatus != "" {
		q.Set("deprecated_status", o.DeprecatedStatus)
	}
	if o.ShowDisabled != nil {
		q.Set("show_disabled", strconv.FormatBool(*o.ShowDisabled))
	}
	if o.Search != "" {
		q.Set("search", o.Search)
	}
	if o.Limit != 0 {
		q.Set("limit", strconv.FormatFloat(o.Limit, 'f', -1, 64))
	}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	return q
}

// List calls GET /api/v3.1/auth_configs.
func (s *AuthConfigsService) List(ctx context.Context, opts *AuthConfigListOptions) (Page[AuthConfigSummary], *Response, error) {
	var out Page[AuthConfigSummary]
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "auth_configs"},
		auth:         authAPIOrUserKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// All iterates over all items from [AuthConfigsService.List] across cursor pages.
func (s *AuthConfigsService) All(ctx context.Context, opts *AuthConfigListOptions) iter.Seq2[AuthConfigSummary, error] {
	var base AuthConfigListOptions
	if opts != nil {
		base = *opts
	}
	lo := ListOptions{Cursor: base.Cursor, Limit: int(base.Limit)}
	return paginate(ctx, lo, func(ctx context.Context, cur ListOptions) (Page[AuthConfigSummary], error) {
		pageOpts := base
		pageOpts.Cursor = cur.Cursor
		pageOpts.Limit = float64(cur.Limit)
		page, _, err := s.List(ctx, &pageOpts)
		return page, err
	})
}

// Create calls POST /api/v3.1/auth_configs.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *AuthConfigsService) Create(ctx context.Context, in AuthConfigCreateRequest) (AuthConfigCreateResponse, *Response, error) {
	var out AuthConfigCreateResponse
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "auth_configs"},
		auth:         authAPIOrUserKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// AuthConfigDeleteOptions holds URL query filters for [AuthConfigsService.Delete].
type AuthConfigDeleteOptions struct {
	// RevokeOnDelete sets the "revoke_on_delete" query parameter.
	RevokeOnDelete *bool
}

// toQuery encodes o into URL query values.
func (o *AuthConfigDeleteOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.RevokeOnDelete != nil {
		q.Set("revoke_on_delete", strconv.FormatBool(*o.RevokeOnDelete))
	}
	return q
}

// Delete calls DELETE /api/v3.1/auth_configs/{nanoid}.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *AuthConfigsService) Delete(ctx context.Context, nanoID string, opts *AuthConfigDeleteOptions) (AuthConfigDeleteResponse, *Response, error) {
	var out AuthConfigDeleteResponse
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v3.1", "auth_configs", nanoID},
		auth:         authAPIOrUserKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// Get calls GET /api/v3.1/auth_configs/{nanoid}.
func (s *AuthConfigsService) Get(ctx context.Context, nanoID string) (AuthConfig, *Response, error) {
	var out AuthConfig
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "auth_configs", nanoID},
		auth:         authAPIOrUserKey,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// Update calls PATCH /api/v3.1/auth_configs/{nanoid}.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *AuthConfigsService) Update(ctx context.Context, nanoID string, in AuthConfigUpdateRequest) (AuthConfigUpdateResponse, *Response, error) {
	var out AuthConfigUpdateResponse
	ro := requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v3.1", "auth_configs", nanoID},
		auth:         authAPIOrUserKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// UpdateStatus calls PATCH /api/v3.1/auth_configs/{nanoid}/{status}.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
//
// Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.
func (s *AuthConfigsService) UpdateStatus(ctx context.Context, nanoID string, status string) (AuthConfigUpdateResponse, *Response, error) {
	var out AuthConfigUpdateResponse
	ro := requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v3.1", "auth_configs", nanoID, status},
		auth:         authAPIKey,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}
