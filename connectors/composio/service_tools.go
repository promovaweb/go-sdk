package composio

import (
	"context"
	"iter"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ToolsService exposes Composio Platform API v3.1 endpoints for Tools.
type ToolsService struct {
	// client is the parent HTTP client.
	client *Client
}

// ToolListOptions holds URL query filters for [ToolsService.List].
type ToolListOptions struct {
	// ToolkitSlug sets the "toolkit_slug" query parameter.
	ToolkitSlug string
	// ToolSlugs sets the "tool_slugs" query parameter.
	ToolSlugs string
	// AuthConfigIDs sets the "auth_config_ids" query parameter.
	AuthConfigIDs string
	// Important sets the "important" query parameter.
	Important string
	// Tags sets the "tags" query parameter.
	Tags []string
	// Scopes sets the "scopes" query parameter.
	Scopes []string
	// Query sets the "query" query parameter.
	Query string
	// Search sets the "search" query parameter.
	Search string
	// IncludeDeprecated sets the "include_deprecated" query parameter.
	IncludeDeprecated *bool
	// IncludePricing sets the "include_pricing" query parameter.
	IncludePricing *bool
	// ToolkitVersions sets the "toolkit_versions" query parameter.
	ToolkitVersions string
	// UserID sets the "user_id" query parameter.
	UserID string
	// Limit sets the "limit" query parameter.
	Limit float64
	// Cursor sets the "cursor" query parameter.
	Cursor string
}

// toQuery encodes o into URL query values.
func (o *ToolListOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.ToolkitSlug != "" {
		q.Set("toolkit_slug", o.ToolkitSlug)
	}
	if o.ToolSlugs != "" {
		q.Set("tool_slugs", o.ToolSlugs)
	}
	if o.AuthConfigIDs != "" {
		q.Set("auth_config_ids", o.AuthConfigIDs)
	}
	if o.Important != "" {
		q.Set("important", o.Important)
	}
	if len(o.Tags) > 0 {
		q.Set("tags", strings.Join(o.Tags, ","))
	}
	if len(o.Scopes) > 0 {
		q.Set("scopes", strings.Join(o.Scopes, ","))
	}
	if o.Query != "" {
		q.Set("query", o.Query)
	}
	if o.Search != "" {
		q.Set("search", o.Search)
	}
	if o.IncludeDeprecated != nil {
		q.Set("include_deprecated", strconv.FormatBool(*o.IncludeDeprecated))
	}
	if o.IncludePricing != nil {
		q.Set("include_pricing", strconv.FormatBool(*o.IncludePricing))
	}
	if o.ToolkitVersions != "" {
		q.Set("toolkit_versions", o.ToolkitVersions)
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

// List calls GET /api/v3.1/tools.
func (s *ToolsService) List(ctx context.Context, opts *ToolListOptions) (Page[ToolSummary], *Response, error) {
	var out Page[ToolSummary]
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "tools"},
		auth:         authAPIOrUserKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// All iterates over all items from [ToolsService.List] across cursor pages.
func (s *ToolsService) All(ctx context.Context, opts *ToolListOptions) iter.Seq2[ToolSummary, error] {
	var base ToolListOptions
	if opts != nil {
		base = *opts
	}
	lo := ListOptions{Cursor: base.Cursor, Limit: int(base.Limit)}
	return paginate(ctx, lo, func(ctx context.Context, cur ListOptions) (Page[ToolSummary], error) {
		pageOpts := base
		pageOpts.Cursor = cur.Cursor
		pageOpts.Limit = float64(cur.Limit)
		page, _, err := s.List(ctx, &pageOpts)
		return page, err
	})
}

// Enum calls GET /api/v3.1/tools/enum.
func (s *ToolsService) Enum(ctx context.Context) ([]string, *Response, error) {
	var out []string
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "tools", "enum"},
		auth:         authAPIOrUserKey,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// ProxyExecute calls POST /api/v3.1/tools/execute/proxy.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ToolsService) ProxyExecute(ctx context.Context, in ToolProxyRequest) (ToolProxyResponse, *Response, error) {
	var out ToolProxyResponse
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "tools", "execute", "proxy"},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// Execute calls POST /api/v3.1/tools/execute/{tool_slug}.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ToolsService) Execute(ctx context.Context, toolSlug string, in ToolExecuteRequest) (ToolExecuteResponse, *Response, error) {
	var out ToolExecuteResponse
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "tools", "execute", toolSlug},
		auth:         authAPIOrUserKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	if !out.Successful {
		return out, resp, newToolExecutionError(toolSlug, out.LogID, out.Error, out.Data, s.client.collectCallSecrets(in, authAPIOrUserKey))
	}
	return out, resp, nil
}

// GenerateInput calls POST /api/v3.1/tools/execute/{tool_slug}/input.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
//
// Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.
func (s *ToolsService) GenerateInput(ctx context.Context, toolSlug string, in ToolInputRequest) (ToolInputResponse, *Response, error) {
	var out ToolInputResponse
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "tools", "execute", toolSlug, "input"},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// RequiredScopes calls POST /api/v3.1/tools/scopes/required.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
//
// Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.
func (s *ToolsService) RequiredScopes(ctx context.Context, in ToolScopesRequest) (ToolScopesResponse, *Response, error) {
	var out ToolScopesResponse
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "tools", "scopes", "required"},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// ToolOptions holds URL query filters for [ToolsService.Get].
type ToolOptions struct {
	// IncludePricing sets the "include_pricing" query parameter.
	IncludePricing *bool
	// Version sets the "version" query parameter.
	Version string
	// ToolkitVersions sets the "toolkit_versions" query parameter.
	ToolkitVersions string
}

// toQuery encodes o into URL query values.
func (o *ToolOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.IncludePricing != nil {
		q.Set("include_pricing", strconv.FormatBool(*o.IncludePricing))
	}
	if o.Version != "" {
		q.Set("version", o.Version)
	}
	if o.ToolkitVersions != "" {
		q.Set("toolkit_versions", o.ToolkitVersions)
	}
	return q
}

// Get calls GET /api/v3.1/tools/{tool_slug}.
func (s *ToolsService) Get(ctx context.Context, toolSlug string, opts *ToolOptions) (ToolSummary, *Response, error) {
	var out ToolSummary
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "tools", toolSlug},
		auth:         authAPIOrUserKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}
