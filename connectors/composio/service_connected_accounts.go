package composio

import (
	"context"
	"iter"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ConnectedAccountsService exposes Composio Platform API v3.1 endpoints for ConnectedAccounts.
type ConnectedAccountsService struct {
	// client is the parent HTTP client.
	client *Client
}

// ConnectedAccountListOptions holds URL query filters for [ConnectedAccountsService.List].
type ConnectedAccountListOptions struct {
	// ToolkitSlugs sets the "toolkit_slugs" query parameter.
	ToolkitSlugs []string
	// Statuses sets the "statuses" query parameter.
	Statuses []string
	// Cursor sets the "cursor" query parameter.
	Cursor string
	// Limit sets the "limit" query parameter.
	Limit float64
	// UserIDs sets the "user_ids" query parameter.
	UserIDs []string
	// AuthConfigIDs sets the "auth_config_ids" query parameter.
	AuthConfigIDs []string
	// ConnectedAccountIDs sets the "connected_account_ids" query parameter.
	ConnectedAccountIDs []string
	// OrderBy sets the "order_by" query parameter.
	OrderBy string
	// OrderDirection sets the "order_direction" query parameter.
	OrderDirection string
	// AccountType sets the "account_type" query parameter.
	AccountType string
}

// toQuery encodes o into URL query values.
func (o *ConnectedAccountListOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if len(o.ToolkitSlugs) > 0 {
		q.Set("toolkit_slugs", strings.Join(o.ToolkitSlugs, ","))
	}
	if len(o.Statuses) > 0 {
		q.Set("statuses", strings.Join(o.Statuses, ","))
	}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	if o.Limit != 0 {
		q.Set("limit", strconv.FormatFloat(o.Limit, 'f', -1, 64))
	}
	if len(o.UserIDs) > 0 {
		q.Set("user_ids", strings.Join(o.UserIDs, ","))
	}
	if len(o.AuthConfigIDs) > 0 {
		q.Set("auth_config_ids", strings.Join(o.AuthConfigIDs, ","))
	}
	if len(o.ConnectedAccountIDs) > 0 {
		q.Set("connected_account_ids", strings.Join(o.ConnectedAccountIDs, ","))
	}
	if o.OrderBy != "" {
		q.Set("order_by", o.OrderBy)
	}
	if o.OrderDirection != "" {
		q.Set("order_direction", o.OrderDirection)
	}
	if o.AccountType != "" {
		q.Set("account_type", o.AccountType)
	}
	return q
}

// List calls GET /api/v3.1/connected_accounts.
func (s *ConnectedAccountsService) List(ctx context.Context, opts *ConnectedAccountListOptions) (Page[ConnectedAccountSummary], *Response, error) {
	var out Page[ConnectedAccountSummary]
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "connected_accounts"},
		auth:         authAPIOrUserKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// All iterates over all items from [ConnectedAccountsService.List] across cursor pages.
func (s *ConnectedAccountsService) All(ctx context.Context, opts *ConnectedAccountListOptions) iter.Seq2[ConnectedAccountSummary, error] {
	var base ConnectedAccountListOptions
	if opts != nil {
		base = *opts
	}
	lo := ListOptions{Cursor: base.Cursor, Limit: int(base.Limit)}
	return paginate(ctx, lo, func(ctx context.Context, cur ListOptions) (Page[ConnectedAccountSummary], error) {
		pageOpts := base
		pageOpts.Cursor = cur.Cursor
		pageOpts.Limit = float64(cur.Limit)
		page, _, err := s.List(ctx, &pageOpts)
		return page, err
	})
}

// Create calls POST /api/v3.1/connected_accounts.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ConnectedAccountsService) Create(ctx context.Context, in ConnectedAccountCreateRequest) (ConnectedAccountCreateResponse, *Response, error) {
	var out ConnectedAccountCreateResponse
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "connected_accounts"},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// CompleteAuth calls POST /api/v3.1/connected_accounts/complete_auth.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ConnectedAccountsService) CompleteAuth(ctx context.Context, in CompleteAuthRequest) (CompleteAuthResponse, *Response, error) {
	var out CompleteAuthResponse
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "connected_accounts", "complete_auth"},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// Link calls POST /api/v3.1/connected_accounts/link.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ConnectedAccountsService) Link(ctx context.Context, in ConnectLinkRequest) (ConnectLinkResponse, *Response, error) {
	var out ConnectLinkResponse
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "connected_accounts", "link"},
		auth:         authAPIOrUserKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// UpdateStatus calls PATCH /api/v3.1/connected_accounts/{nanoId}/status.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
//
// Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.
func (s *ConnectedAccountsService) UpdateStatus(ctx context.Context, nanoID string, in AccountStatusRequest) (SuccessResult, *Response, error) {
	var out SuccessResult
	ro := requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v3.1", "connected_accounts", nanoID, "status"},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// ConnectedAccountDeleteOptions holds URL query filters for [ConnectedAccountsService.Delete].
type ConnectedAccountDeleteOptions struct {
	// RevokeOnDelete sets the "revoke_on_delete" query parameter.
	RevokeOnDelete *bool
}

// toQuery encodes o into URL query values.
func (o *ConnectedAccountDeleteOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.RevokeOnDelete != nil {
		q.Set("revoke_on_delete", strconv.FormatBool(*o.RevokeOnDelete))
	}
	return q
}

// Delete calls DELETE /api/v3.1/connected_accounts/{nanoid}.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ConnectedAccountsService) Delete(ctx context.Context, nanoID string, opts *ConnectedAccountDeleteOptions) (ConnectedAccountDeleteResponse, *Response, error) {
	var out ConnectedAccountDeleteResponse
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v3.1", "connected_accounts", nanoID},
		auth:         authAPIOrUserKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// Get calls GET /api/v3.1/connected_accounts/{nanoid}.
func (s *ConnectedAccountsService) Get(ctx context.Context, nanoID string) (ConnectedAccount, *Response, error) {
	var out ConnectedAccount
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "connected_accounts", nanoID},
		auth:         authAPIOrUserKey,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// Update calls PATCH /api/v3.1/connected_accounts/{nanoid}.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ConnectedAccountsService) Update(ctx context.Context, nanoID string, in ConnectedAccountUpdateRequest) (ConnectedAccountUpdateResponse, *Response, error) {
	var out ConnectedAccountUpdateResponse
	ro := requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v3.1", "connected_accounts", nanoID},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// AccountRefreshOptions holds URL query filters for [ConnectedAccountsService.Refresh].
type AccountRefreshOptions struct {
	// RedirectURL sets the "redirect_url" query parameter.
	RedirectURL string
}

// toQuery encodes o into URL query values.
func (o *AccountRefreshOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.RedirectURL != "" {
		q.Set("redirect_url", o.RedirectURL)
	}
	return q
}

// Refresh calls POST /api/v3.1/connected_accounts/{nanoid}/refresh.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
//
// Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.
func (s *ConnectedAccountsService) Refresh(ctx context.Context, nanoID string, in AccountRefreshRequest, opts *AccountRefreshOptions) (AccountRefreshResponse, *Response, error) {
	var out AccountRefreshResponse
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "connected_accounts", nanoID, "refresh"},
		auth:         authAPIKey,
		query:        opts.toQuery(),
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// Revoke calls POST /api/v3.1/connected_accounts/{nanoid}/revoke.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *ConnectedAccountsService) Revoke(ctx context.Context, nanoID string) (AccountRevokeResponse, *Response, error) {
	var out AccountRevokeResponse
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "connected_accounts", nanoID, "revoke"},
		auth:         authAPIKey,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}
