package composio

import (
	"context"
	"errors"
	"iter"
	"net/http"
	"net/url"
	"strconv"
)

// ToolkitsService exposes Composio Platform API v3.1 endpoints for Toolkits.
type ToolkitsService struct {
	// client is the parent HTTP client.
	client *Client
}

// CreateCustom calls POST /api/v3.1/custom/toolkits.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ToolkitsService) CreateCustom(ctx context.Context, in CustomToolkitCreateRequest) (CustomToolkitCreateResponse, *Response, error) {
	var out CustomToolkitCreateResponse
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "custom", "toolkits"},
		auth:         authAPIOrUserKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// SyncCustom calls POST /api/v3.1/custom/toolkits/sync.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ToolkitsService) SyncCustom(ctx context.Context, in CustomToolkitSyncRequest) (CustomToolkitSyncResponse, *Response, error) {
	var out CustomToolkitSyncResponse
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "custom", "toolkits", "sync"},
		auth:         authAPIOrUserKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// UpsertCustom calls POST /api/v3.1/custom/toolkits/upsert.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
//
// Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.
func (s *ToolkitsService) UpsertCustom(ctx context.Context, in CustomToolkitUpsertRequest) (CustomToolkitUpsertResponse, *Response, error) {
	var out CustomToolkitUpsertResponse
	if in.ToolkitConfig != nil && in.ToolkitConfig.AuthSchemes == nil {
		return out, nil, errors.New("composio: toolkit_config.auth_schemes must be set for UpsertCustom (pass [] explicitly to clear auth schemes)")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "custom", "toolkits", "upsert"},
		auth:         authAPIOrUserKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// CustomToolkitDeleteOptions holds URL query filters for [ToolkitsService.DeleteCustom].
type CustomToolkitDeleteOptions struct {
	// RevokeOnDelete sets the "revoke_on_delete" query parameter.
	RevokeOnDelete *bool
}

// toQuery encodes o into URL query values.
func (o *CustomToolkitDeleteOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.RevokeOnDelete != nil {
		q.Set("revoke_on_delete", strconv.FormatBool(*o.RevokeOnDelete))
	}
	return q
}

// DeleteCustom calls DELETE /api/v3.1/custom/toolkits/{slug}.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ToolkitsService) DeleteCustom(ctx context.Context, slug string, opts *CustomToolkitDeleteOptions) (CustomToolkitDeleteResponse, *Response, error) {
	var out CustomToolkitDeleteResponse
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v3.1", "custom", "toolkits", slug},
		auth:         authAPIOrUserKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// UpdateCustom calls PATCH /api/v3.1/custom/toolkits/{slug}.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ToolkitsService) UpdateCustom(ctx context.Context, slug string, in CustomToolkitUpdateRequest) (SuccessResult, *Response, error) {
	var out SuccessResult
	ro := requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v3.1", "custom", "toolkits", slug},
		auth:         authAPIOrUserKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// ToolkitListOptions holds URL query filters for [ToolkitsService.List].
type ToolkitListOptions struct {
	// Category sets the "category" query parameter.
	Category string
	// ManagedBy sets the "managed_by" query parameter.
	ManagedBy string
	// Type sets the "type" query parameter.
	Type string
	// SortBy sets the "sort_by" query parameter.
	SortBy string
	// IncludeDeprecated sets the "include_deprecated" query parameter.
	IncludeDeprecated *bool
	// Search sets the "search" query parameter.
	Search string
	// UserID sets the "user_id" query parameter.
	UserID string
	// Limit sets the "limit" query parameter.
	Limit float64
	// Cursor sets the "cursor" query parameter.
	Cursor string
}

// toQuery encodes o into URL query values.
func (o *ToolkitListOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Category != "" {
		q.Set("category", o.Category)
	}
	if o.ManagedBy != "" {
		q.Set("managed_by", o.ManagedBy)
	}
	if o.Type != "" {
		q.Set("type", o.Type)
	}
	if o.SortBy != "" {
		q.Set("sort_by", o.SortBy)
	}
	if o.IncludeDeprecated != nil {
		q.Set("include_deprecated", strconv.FormatBool(*o.IncludeDeprecated))
	}
	if o.Search != "" {
		q.Set("search", o.Search)
	}
	if o.UserID != "" {
		q.Set("user_id", o.UserID)
	}
	if o.Limit != 0 {
		q.Set("limit", strconv.FormatFloat(o.Limit, 'f', -1, 64))
	}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	return q
}

// List calls GET /api/v3.1/toolkits.
func (s *ToolkitsService) List(ctx context.Context, opts *ToolkitListOptions) (Page[ToolkitSummary], *Response, error) {
	var out Page[ToolkitSummary]
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "toolkits"},
		auth:         authAPIOrUserKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// All iterates over all items from [ToolkitsService.List] across cursor pages.
func (s *ToolkitsService) All(ctx context.Context, opts *ToolkitListOptions) iter.Seq2[ToolkitSummary, error] {
	var base ToolkitListOptions
	if opts != nil {
		base = *opts
	}
	lo := ListOptions{Cursor: base.Cursor, Limit: int(base.Limit)}
	return paginate(ctx, lo, func(ctx context.Context, cur ListOptions) (Page[ToolkitSummary], error) {
		pageOpts := base
		pageOpts.Cursor = cur.Cursor
		pageOpts.Limit = float64(cur.Limit)
		page, _, err := s.List(ctx, &pageOpts)
		return page, err
	})
}

// Categories calls GET /api/v3.1/toolkits/categories.
func (s *ToolkitsService) Categories(ctx context.Context) (Page[ToolkitSummaryMetaCategoriesItem], *Response, error) {
	var out Page[ToolkitSummaryMetaCategoriesItem]
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "toolkits", "categories"},
		auth:         authAPIKey,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// ToolkitChangelogOptions holds URL query filters for [ToolkitsService.Changelog].
type ToolkitChangelogOptions struct {
	// UserID sets the "user_id" query parameter.
	UserID string
}

// toQuery encodes o into URL query values.
func (o *ToolkitChangelogOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.UserID != "" {
		q.Set("user_id", o.UserID)
	}
	return q
}

// Changelog calls GET /api/v3.1/toolkits/changelog.
func (s *ToolkitsService) Changelog(ctx context.Context, opts *ToolkitChangelogOptions) (ToolkitChangelogResponse, *Response, error) {
	var out ToolkitChangelogResponse
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "toolkits", "changelog"},
		auth:         authAPIKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// ListMulti calls POST /api/v3.1/toolkits/multi.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ToolkitsService) ListMulti(ctx context.Context, in ToolkitMultiRequest) (Page[ToolkitSummary], *Response, error) {
	var out Page[ToolkitSummary]
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "toolkits", "multi"},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// ToolkitOptions holds URL query filters for [ToolkitsService.Get].
type ToolkitOptions struct {
	// Version sets the "version" query parameter.
	Version string
}

// toQuery encodes o into URL query values.
func (o *ToolkitOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Version != "" {
		q.Set("version", o.Version)
	}
	return q
}

// Get calls GET /api/v3.1/toolkits/{slug}.
func (s *ToolkitsService) Get(ctx context.Context, slug string, opts *ToolkitOptions) (Toolkit, *Response, error) {
	var out Toolkit
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "toolkits", slug},
		auth:         authAPIOrUserKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// ToolkitScopesOptions holds URL query filters for [ToolkitsService.ListScopes].
type ToolkitScopesOptions struct {
	// AuthScheme sets the "auth_scheme" query parameter.
	AuthScheme string
	// ToolkitVersion sets the "toolkit_version" query parameter.
	ToolkitVersion string
}

// toQuery encodes o into URL query values.
func (o *ToolkitScopesOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.AuthScheme != "" {
		q.Set("auth_scheme", o.AuthScheme)
	}
	if o.ToolkitVersion != "" {
		q.Set("toolkit_version", o.ToolkitVersion)
	}
	return q
}

// ListScopes calls GET /api/v3.1/toolkits/{toolkit_slug}/scopes.
func (s *ToolkitsService) ListScopes(ctx context.Context, toolkitSlug string, opts *ToolkitScopesOptions) (ToolkitScopesResponse, *Response, error) {
	var out ToolkitScopesResponse
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "toolkits", toolkitSlug, "scopes"},
		auth:         authAPIOrUserKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// ScopeCoverage calls POST /api/v3.1/toolkits/{toolkit_slug}/scopes/coverage.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ToolkitsService) ScopeCoverage(ctx context.Context, toolkitSlug string, in ScopeCoverageRequest) (ScopeCoverageResponse, *Response, error) {
	var out ScopeCoverageResponse
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "toolkits", toolkitSlug, "scopes", "coverage"},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// ScopeGrantContextOptions holds URL query filters for [ToolkitsService.ScopeGrantContext].
type ScopeGrantContextOptions struct {
	// AuthScheme sets the "auth_scheme" query parameter.
	AuthScheme string
	// ToolkitVersion sets the "toolkit_version" query parameter.
	ToolkitVersion string
}

// toQuery encodes o into URL query values.
func (o *ScopeGrantContextOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.AuthScheme != "" {
		q.Set("auth_scheme", o.AuthScheme)
	}
	if o.ToolkitVersion != "" {
		q.Set("toolkit_version", o.ToolkitVersion)
	}
	return q
}

// ScopeGrantContext calls GET /api/v3.1/toolkits/{toolkit_slug}/scopes/grant_context.
func (s *ToolkitsService) ScopeGrantContext(ctx context.Context, toolkitSlug string, opts *ScopeGrantContextOptions) (ScopeGrantContextResponse, *Response, error) {
	var out ScopeGrantContextResponse
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "toolkits", toolkitSlug, "scopes", "grant_context"},
		auth:         authAPIKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// RecommendScopes calls POST /api/v3.1/toolkits/{toolkit_slug}/scopes/recommended.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ToolkitsService) RecommendScopes(ctx context.Context, toolkitSlug string, in RecommendScopesRequest) (RecommendScopesResponse, *Response, error) {
	var out RecommendScopesResponse
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "toolkits", toolkitSlug, "scopes", "recommended"},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}
