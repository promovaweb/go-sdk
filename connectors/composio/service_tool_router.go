package composio

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ToolRouterService exposes Composio Platform API v3.1 endpoints for ToolRouter.
type ToolRouterService struct {
	// client is the parent HTTP client.
	client *Client
}

// SessionConfigListOptions holds URL query filters for [ToolRouterService.ListSessionConfigs].
type SessionConfigListOptions struct {
	// Cursor sets the "cursor" query parameter.
	Cursor string
	// Limit sets the "limit" query parameter.
	Limit int
	// Archived sets the "archived" query parameter.
	Archived *bool
	// IncludeArchived sets the "include_archived" query parameter.
	IncludeArchived *bool
	// IncludeSummary sets the "include_summary" query parameter.
	IncludeSummary *bool
}

// toQuery encodes o into URL query values.
func (o *SessionConfigListOptions) toQuery() url.Values {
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
	if o.Archived != nil {
		q.Set("archived", strconv.FormatBool(*o.Archived))
	}
	if o.IncludeArchived != nil {
		q.Set("include_archived", strconv.FormatBool(*o.IncludeArchived))
	}
	if o.IncludeSummary != nil {
		q.Set("include_summary", strconv.FormatBool(*o.IncludeSummary))
	}
	return q
}

// ListSessionConfigs calls GET /api/v3.1/session_configs.
func (s *ToolRouterService) ListSessionConfigs(ctx context.Context, opts *SessionConfigListOptions) (SessionConfigListResponse, *Response, error) {
	var out SessionConfigListResponse
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "session_configs"},
		auth:         authAPIKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// CreateSessionConfig calls POST /api/v3.1/session_configs.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ToolRouterService) CreateSessionConfig(ctx context.Context, in SessionConfigCreateRequest) (SessionConfig, *Response, error) {
	var out SessionConfig
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "session_configs"},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// GetSessionConfig calls GET /api/v3.1/session_configs/{session_config_id}.
func (s *ToolRouterService) GetSessionConfig(ctx context.Context, sessionConfigID string) (SessionConfig, *Response, error) {
	var out SessionConfig
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "session_configs", sessionConfigID},
		auth:         authAPIKey,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// UpdateSessionConfig calls PATCH /api/v3.1/session_configs/{session_config_id}.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ToolRouterService) UpdateSessionConfig(ctx context.Context, sessionConfigID string, in SessionConfigUpdateRequest) (SessionConfig, *Response, error) {
	var out SessionConfig
	ro := requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v3.1", "session_configs", sessionConfigID},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// CreateSession calls POST /api/v3.1/tool_router/session.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ToolRouterService) CreateSession(ctx context.Context, in RouterSessionCreateRequest) (RouterSession, *Response, error) {
	var out RouterSession
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "tool_router", "session"},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// DeleteSession calls DELETE /api/v3.1/tool_router/session/{session_id}.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ToolRouterService) DeleteSession(ctx context.Context, sessionID string) (RouterSessionDeleteResponse, *Response, error) {
	var out RouterSessionDeleteResponse
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v3.1", "tool_router", "session", sessionID},
		auth:         authAPIKey,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// GetSession calls GET /api/v3.1/tool_router/session/{session_id}.
func (s *ToolRouterService) GetSession(ctx context.Context, sessionID string) (RouterSession, *Response, error) {
	var out RouterSession
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "tool_router", "session", sessionID},
		auth:         authAPIKey,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// UpdateSession calls PATCH /api/v3.1/tool_router/session/{session_id}.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ToolRouterService) UpdateSession(ctx context.Context, sessionID string, in RouterSessionUpdateRequest) (RouterSession, *Response, error) {
	var out RouterSession
	ro := requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v3.1", "tool_router", "session", sessionID},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// AttachSession calls POST /api/v3.1/tool_router/session/{session_id}/attach.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ToolRouterService) AttachSession(ctx context.Context, sessionID string, in RouterAttachRequest) (RouterSession, *Response, error) {
	var out RouterSession
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "tool_router", "session", sessionID, "attach"},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// RouterHistoryOptions holds URL query filters for [ToolRouterService.ConfigHistory].
type RouterHistoryOptions struct {
	// Limit sets the "limit" query parameter.
	Limit int
	// Cursor sets the "cursor" query parameter.
	Cursor string
}

// toQuery encodes o into URL query values.
func (o *RouterHistoryOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Limit != 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	return q
}

// ConfigHistory calls GET /api/v3.1/tool_router/session/{session_id}/config_history.
func (s *ToolRouterService) ConfigHistory(ctx context.Context, sessionID string, opts *RouterHistoryOptions) (Page[RouterHistoryItem], *Response, error) {
	var out Page[RouterHistoryItem]
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "tool_router", "session", sessionID, "config_history"},
		auth:         authAPIKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// Execute calls POST /api/v3.1/tool_router/session/{session_id}/execute.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ToolRouterService) Execute(ctx context.Context, sessionID string, in RouterExecuteRequest) (RouterExecuteResponse, *Response, error) {
	var out RouterExecuteResponse
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "tool_router", "session", sessionID, "execute"},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	if out.Error != "" {
		return out, resp, newToolExecutionError(in.ToolSlug, out.LogID, out.Error, out.Data, s.client.collectCallSecrets(in, authAPIKey))
	}
	return out, resp, nil
}

// ExecuteMeta calls POST /api/v3.1/tool_router/session/{session_id}/execute_meta.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ToolRouterService) ExecuteMeta(ctx context.Context, sessionID string, in RouterExecuteMetaRequest) (RouterExecuteResponse, *Response, error) {
	var out RouterExecuteResponse
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "tool_router", "session", sessionID, "execute_meta"},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	if out.Error != "" {
		return out, resp, newToolExecutionError(in.Slug, out.LogID, out.Error, out.Data, s.client.collectCallSecrets(in, authAPIKey))
	}
	return out, resp, nil
}

// LinkAccount calls POST /api/v3.1/tool_router/session/{session_id}/link.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ToolRouterService) LinkAccount(ctx context.Context, sessionID string, in RouterLinkRequest) (RouterLinkResponse, *Response, error) {
	var out RouterLinkResponse
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "tool_router", "session", sessionID, "link"},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// DeleteMountItem calls POST /api/v3.1/tool_router/session/{session_id}/mounts/{mount_id}/delete.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ToolRouterService) DeleteMountItem(ctx context.Context, sessionID string, mountID string, in MountDeleteRequest) (MountDeleteResponse, *Response, error) {
	var out MountDeleteResponse
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "tool_router", "session", sessionID, "mounts", mountID, "delete"},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// MountDownloadURL calls POST /api/v3.1/tool_router/session/{session_id}/mounts/{mount_id}/download_url.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ToolRouterService) MountDownloadURL(ctx context.Context, sessionID string, mountID string, in MountDownloadRequest) (MountDownloadResponse, *Response, error) {
	var out MountDownloadResponse
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "tool_router", "session", sessionID, "mounts", mountID, "download_url"},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// MountItemListOptions holds URL query filters for [ToolRouterService.ListMountItems].
type MountItemListOptions struct {
	// Cursor sets the "cursor" query parameter.
	Cursor string
	// Limit sets the "limit" query parameter.
	Limit float64
	// MountRelativePrefix sets the "mount_relative_prefix" query parameter.
	MountRelativePrefix string
}

// toQuery encodes o into URL query values.
func (o *MountItemListOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	if o.Limit != 0 {
		q.Set("limit", strconv.FormatFloat(o.Limit, 'f', -1, 64))
	}
	if o.MountRelativePrefix != "" {
		q.Set("mount_relative_prefix", o.MountRelativePrefix)
	}
	return q
}

// ListMountItems calls GET /api/v3.1/tool_router/session/{session_id}/mounts/{mount_id}/items.
func (s *ToolRouterService) ListMountItems(ctx context.Context, sessionID string, mountID string, opts *MountItemListOptions) (MountItemListResponse, *Response, error) {
	var out MountItemListResponse
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "tool_router", "session", sessionID, "mounts", mountID, "items"},
		auth:         authAPIKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// MountUploadURL calls POST /api/v3.1/tool_router/session/{session_id}/mounts/{mount_id}/upload_url.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ToolRouterService) MountUploadURL(ctx context.Context, sessionID string, mountID string, in MountUploadRequest) (MountUploadResponse, *Response, error) {
	var out MountUploadResponse
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "tool_router", "session", sessionID, "mounts", mountID, "upload_url"},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// ProxyExecute calls POST /api/v3.1/tool_router/session/{session_id}/proxy_execute.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ToolRouterService) ProxyExecute(ctx context.Context, sessionID string, in RouterProxyRequest) (RouterProxyResponse, *Response, error) {
	var out RouterProxyResponse
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "tool_router", "session", sessionID, "proxy_execute"},
		auth:         authAPIOrUserKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// SearchTools calls POST /api/v3.1/tool_router/session/{session_id}/search.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ToolRouterService) SearchTools(ctx context.Context, sessionID string, in RouterSearchRequest) (RouterSearchResponse, *Response, error) {
	var out RouterSearchResponse
	if len(in.Queries) == 0 {
		return out, nil, errors.New("composio: queries batch must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "tool_router", "session", sessionID, "search"},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// RouterToolkitListOptions holds URL query filters for [ToolRouterService.ListToolkits].
type RouterToolkitListOptions struct {
	// Limit sets the "limit" query parameter.
	Limit int
	// Cursor sets the "cursor" query parameter.
	Cursor string
	// Toolkits sets the "toolkits" query parameter.
	Toolkits []string
	// IsConnected sets the "is_connected" query parameter.
	IsConnected *bool
	// Search sets the "search" query parameter.
	Search string
}

// toQuery encodes o into URL query values.
func (o *RouterToolkitListOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Limit != 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	if len(o.Toolkits) > 0 {
		q.Set("toolkits", strings.Join(o.Toolkits, ","))
	}
	if o.IsConnected != nil {
		q.Set("is_connected", strconv.FormatBool(*o.IsConnected))
	}
	if o.Search != "" {
		q.Set("search", o.Search)
	}
	return q
}

// ListToolkits calls GET /api/v3.1/tool_router/session/{session_id}/toolkits.
func (s *ToolRouterService) ListToolkits(ctx context.Context, sessionID string, opts *RouterToolkitListOptions) (Page[RouterToolkit], *Response, error) {
	var out Page[RouterToolkit]
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "tool_router", "session", sessionID, "toolkits"},
		auth:         authAPIKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// RouterToolListOptions holds URL query filters for [ToolRouterService.ListTools].
type RouterToolListOptions struct {
	// Limit sets the "limit" query parameter.
	Limit int
	// Cursor sets the "cursor" query parameter.
	Cursor string
}

// toQuery encodes o into URL query values.
func (o *RouterToolListOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Limit != 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	return q
}

// ListTools calls GET /api/v3.1/tool_router/session/{session_id}/tools.
func (s *ToolRouterService) ListTools(ctx context.Context, sessionID string, opts *RouterToolListOptions) (Page[RouterTool], *Response, error) {
	var out Page[RouterTool]
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "tool_router", "session", sessionID, "tools"},
		auth:         authAPIKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}
