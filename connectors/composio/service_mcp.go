package composio

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// MCPService exposes Composio Platform API v3.1 endpoints for MCP.
type MCPService struct {
	// client is the parent HTTP client.
	client *Client
}

// MCPAppListOptions holds URL query filters for [MCPService.ListByApp].
type MCPAppListOptions struct {
	// Name sets the "name" query parameter.
	Name string
	// Toolkits sets the "toolkits" query parameter.
	Toolkits string
	// AuthConfigIDs sets the "auth_config_ids" query parameter.
	AuthConfigIDs string
	// OrderBy sets the "order_by" query parameter.
	OrderBy string
	// OrderDirection sets the "order_direction" query parameter.
	OrderDirection string
	// PageNo sets the "page_no" query parameter.
	PageNo int
	// Limit sets the "limit" query parameter.
	Limit int
}

// toQuery encodes o into URL query values.
func (o *MCPAppListOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Name != "" {
		q.Set("name", o.Name)
	}
	if o.Toolkits != "" {
		q.Set("toolkits", o.Toolkits)
	}
	if o.AuthConfigIDs != "" {
		q.Set("auth_config_ids", o.AuthConfigIDs)
	}
	if o.OrderBy != "" {
		q.Set("order_by", o.OrderBy)
	}
	if o.OrderDirection != "" {
		q.Set("order_direction", o.OrderDirection)
	}
	if o.PageNo != 0 {
		q.Set("page_no", strconv.Itoa(o.PageNo))
	}
	if o.Limit != 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	return q
}

// ListByApp calls GET /api/v3.1/mcp/app/{appKey}.
//
// Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.
func (s *MCPService) ListByApp(ctx context.Context, appKey string, opts *MCPAppListOptions) (MCPAppListResponse, *Response, error) {
	var out MCPAppListResponse
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "mcp", "app", appKey},
		auth:         authAPIKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// MCPServerListOptions holds URL query filters for [MCPService.List].
type MCPServerListOptions struct {
	// Name sets the "name" query parameter.
	Name string
	// Toolkits sets the "toolkits" query parameter.
	Toolkits string
	// AuthConfigIDs sets the "auth_config_ids" query parameter.
	AuthConfigIDs string
	// OrderBy sets the "order_by" query parameter.
	OrderBy string
	// OrderDirection sets the "order_direction" query parameter.
	OrderDirection string
	// PageNo sets the "page_no" query parameter.
	PageNo int
	// Limit sets the "limit" query parameter.
	Limit int
}

// toQuery encodes o into URL query values.
func (o *MCPServerListOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Name != "" {
		q.Set("name", o.Name)
	}
	if o.Toolkits != "" {
		q.Set("toolkits", o.Toolkits)
	}
	if o.AuthConfigIDs != "" {
		q.Set("auth_config_ids", o.AuthConfigIDs)
	}
	if o.OrderBy != "" {
		q.Set("order_by", o.OrderBy)
	}
	if o.OrderDirection != "" {
		q.Set("order_direction", o.OrderDirection)
	}
	if o.PageNo != 0 {
		q.Set("page_no", strconv.Itoa(o.PageNo))
	}
	if o.Limit != 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	return q
}

// List calls GET /api/v3.1/mcp/servers.
//
// Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.
func (s *MCPService) List(ctx context.Context, opts *MCPServerListOptions) (MCPServerListResponse, *Response, error) {
	var out MCPServerListResponse
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "mcp", "servers"},
		auth:         authAPIKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// Create calls POST /api/v3.1/mcp/servers.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
//
// Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.
func (s *MCPService) Create(ctx context.Context, in MCPServerCreateRequest) (MCPServer, *Response, error) {
	var out MCPServer
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "mcp", "servers"},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// CreateCustom calls POST /api/v3.1/mcp/servers/custom.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
//
// Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.
func (s *MCPService) CreateCustom(ctx context.Context, in MCPCustomCreateRequest) (MCPCustomCreateResponse, *Response, error) {
	var out MCPCustomCreateResponse
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "mcp", "servers", "custom"},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// Generate calls POST /api/v3.1/mcp/servers/generate.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
//
// Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.
func (s *MCPService) Generate(ctx context.Context, in MCPGenerateRequest) (MCPGenerateResponse, *Response, error) {
	var out MCPGenerateResponse
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "mcp", "servers", "generate"},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// MCPInstanceListOptions holds URL query filters for [MCPService.ListInstances].
type MCPInstanceListOptions struct {
	// PageNo sets the "page_no" query parameter.
	PageNo float64
	// Limit sets the "limit" query parameter.
	Limit float64
	// Search sets the "search" query parameter.
	Search string
	// OrderBy sets the "order_by" query parameter.
	OrderBy string
	// OrderDirection sets the "order_direction" query parameter.
	OrderDirection string
}

// toQuery encodes o into URL query values.
func (o *MCPInstanceListOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.PageNo != 0 {
		q.Set("page_no", strconv.FormatFloat(o.PageNo, 'f', -1, 64))
	}
	if o.Limit != 0 {
		q.Set("limit", strconv.FormatFloat(o.Limit, 'f', -1, 64))
	}
	if o.Search != "" {
		q.Set("search", o.Search)
	}
	if o.OrderBy != "" {
		q.Set("order_by", o.OrderBy)
	}
	if o.OrderDirection != "" {
		q.Set("order_direction", o.OrderDirection)
	}
	return q
}

// ListInstances calls GET /api/v3.1/mcp/servers/{serverId}/instances.
//
// Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.
func (s *MCPService) ListInstances(ctx context.Context, serverID string, opts *MCPInstanceListOptions) (MCPInstanceListResponse, *Response, error) {
	var out MCPInstanceListResponse
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "mcp", "servers", serverID, "instances"},
		auth:         authAPIKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// CreateInstance calls POST /api/v3.1/mcp/servers/{serverId}/instances.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
//
// Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.
func (s *MCPService) CreateInstance(ctx context.Context, serverID string, in MCPInstanceCreateRequest) (MCPInstance, *Response, error) {
	var out MCPInstance
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "mcp", "servers", serverID, "instances"},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// DeleteInstance calls DELETE /api/v3.1/mcp/servers/{serverId}/instances/{instanceId}.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
//
// Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.
func (s *MCPService) DeleteInstance(ctx context.Context, serverID string, instanceID string) (MCPInstanceDeleteResponse, *Response, error) {
	var out MCPInstanceDeleteResponse
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v3.1", "mcp", "servers", serverID, "instances", instanceID},
		auth:         authAPIKey,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// Delete calls DELETE /api/v3.1/mcp/{id}.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
//
// Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.
func (s *MCPService) Delete(ctx context.Context, id string) (MCPServerDeleteResponse, *Response, error) {
	var out MCPServerDeleteResponse
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v3.1", "mcp", id},
		auth:         authAPIKey,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// Get calls GET /api/v3.1/mcp/{id}.
//
// Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.
func (s *MCPService) Get(ctx context.Context, id string) (MCPServer, *Response, error) {
	var out MCPServer
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "mcp", id},
		auth:         authAPIKey,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// Update calls PATCH /api/v3.1/mcp/{id}.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
//
// Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.
func (s *MCPService) Update(ctx context.Context, id string, in MCPServerUpdateRequest) (MCPServer, *Response, error) {
	var out MCPServer
	ro := requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v3.1", "mcp", id},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}
