package composio

import (
	"context"
	"iter"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// TriggersService exposes Composio Platform API v3.1 endpoints for Triggers.
type TriggersService struct {
	// client is the parent HTTP client.
	client *Client
}

// ActiveTriggerListOptions holds URL query filters for [TriggersService.ListActive].
type ActiveTriggerListOptions struct {
	// UserIDs sets the "user_ids" query parameter.
	UserIDs []string
	// ConnectedAccountIDs sets the "connected_account_ids" query parameter.
	ConnectedAccountIDs []string
	// AuthConfigIDs sets the "auth_config_ids" query parameter.
	AuthConfigIDs []string
	// TriggerIDs sets the "trigger_ids" query parameter.
	TriggerIDs []string
	// TriggerNames sets the "trigger_names" query parameter.
	TriggerNames []string
	// ConnectedAccountIDsAlt sets the "connectedAccountIds" query parameter.
	ConnectedAccountIDsAlt []string
	// AuthConfigIDsAlt sets the "authConfigIds" query parameter.
	AuthConfigIDsAlt []string
	// TriggerIDsAlt sets the "triggerIds" query parameter.
	TriggerIDsAlt []string
	// ShowDisabled sets the "show_disabled" query parameter.
	ShowDisabled *bool
	// TriggerNamesAlt sets the "triggerNames" query parameter.
	TriggerNamesAlt []string
	// ShowDisabledAlt sets the "showDisabled" query parameter.
	ShowDisabledAlt *bool
	// DeprecatedConnectedAccountUUIDs sets the "deprecatedConnectedAccountUuids" query parameter.
	DeprecatedConnectedAccountUUIDs []string
	// DeprecatedAuthConfigUUIDs sets the "deprecatedAuthConfigUuids" query parameter.
	DeprecatedAuthConfigUUIDs []string
	// Limit sets the "limit" query parameter.
	Limit float64
	// Cursor sets the "cursor" query parameter.
	Cursor string
}

// toQuery encodes o into URL query values.
func (o *ActiveTriggerListOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if len(o.UserIDs) > 0 {
		q.Set("user_ids", strings.Join(o.UserIDs, ","))
	}
	if len(o.ConnectedAccountIDs) > 0 {
		q.Set("connected_account_ids", strings.Join(o.ConnectedAccountIDs, ","))
	}
	if len(o.AuthConfigIDs) > 0 {
		q.Set("auth_config_ids", strings.Join(o.AuthConfigIDs, ","))
	}
	if len(o.TriggerIDs) > 0 {
		q.Set("trigger_ids", strings.Join(o.TriggerIDs, ","))
	}
	if len(o.TriggerNames) > 0 {
		q.Set("trigger_names", strings.Join(o.TriggerNames, ","))
	}
	if len(o.ConnectedAccountIDsAlt) > 0 {
		q.Set("connectedAccountIds", strings.Join(o.ConnectedAccountIDsAlt, ","))
	}
	if len(o.AuthConfigIDsAlt) > 0 {
		q.Set("authConfigIds", strings.Join(o.AuthConfigIDsAlt, ","))
	}
	if len(o.TriggerIDsAlt) > 0 {
		q.Set("triggerIds", strings.Join(o.TriggerIDsAlt, ","))
	}
	if o.ShowDisabled != nil {
		q.Set("show_disabled", strconv.FormatBool(*o.ShowDisabled))
	}
	if len(o.TriggerNamesAlt) > 0 {
		q.Set("triggerNames", strings.Join(o.TriggerNamesAlt, ","))
	}
	if o.ShowDisabledAlt != nil {
		q.Set("showDisabled", strconv.FormatBool(*o.ShowDisabledAlt))
	}
	if len(o.DeprecatedConnectedAccountUUIDs) > 0 {
		q.Set("deprecatedConnectedAccountUuids", strings.Join(o.DeprecatedConnectedAccountUUIDs, ","))
	}
	if len(o.DeprecatedAuthConfigUUIDs) > 0 {
		q.Set("deprecatedAuthConfigUuids", strings.Join(o.DeprecatedAuthConfigUUIDs, ","))
	}
	if o.Limit != 0 {
		q.Set("limit", strconv.FormatFloat(o.Limit, 'f', -1, 64))
	}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	return q
}

// ListActive calls GET /api/v3.1/trigger_instances/active.
func (s *TriggersService) ListActive(ctx context.Context, opts *ActiveTriggerListOptions) (Page[TriggerInstance], *Response, error) {
	var out Page[TriggerInstance]
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "trigger_instances", "active"},
		auth:         authAPIOrUserKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// AllActive iterates over all items from [TriggersService.ListActive] across cursor pages.
func (s *TriggersService) AllActive(ctx context.Context, opts *ActiveTriggerListOptions) iter.Seq2[TriggerInstance, error] {
	var base ActiveTriggerListOptions
	if opts != nil {
		base = *opts
	}
	lo := ListOptions{Cursor: base.Cursor, Limit: int(base.Limit)}
	return paginate(ctx, lo, func(ctx context.Context, cur ListOptions) (Page[TriggerInstance], error) {
		pageOpts := base
		pageOpts.Cursor = cur.Cursor
		pageOpts.Limit = float64(cur.Limit)
		page, _, err := s.ListActive(ctx, &pageOpts)
		return page, err
	})
}

// DeleteInstance calls DELETE /api/v3.1/trigger_instances/manage/{triggerId}.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *TriggersService) DeleteInstance(ctx context.Context, triggerID string) (TriggerDeleteResponse, *Response, error) {
	var out TriggerDeleteResponse
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v3.1", "trigger_instances", "manage", triggerID},
		auth:         authAPIOrUserKey,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// UpdateInstance calls PATCH /api/v3.1/trigger_instances/manage/{triggerId}.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *TriggersService) UpdateInstance(ctx context.Context, triggerID string, in TriggerUpdateRequest) (TriggerUpdateResponse, *Response, error) {
	var out TriggerUpdateResponse
	ro := requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v3.1", "trigger_instances", "manage", triggerID},
		auth:         authAPIOrUserKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// UpsertInstance calls POST /api/v3.1/trigger_instances/{slug}/upsert.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *TriggersService) UpsertInstance(ctx context.Context, slug string, in TriggerUpsertRequest) (TriggerUpsertResponse, *Response, error) {
	var out TriggerUpsertResponse
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "trigger_instances", slug, "upsert"},
		auth:         authAPIOrUserKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// TriggerTypeListOptions holds URL query filters for [TriggersService.ListTypes].
type TriggerTypeListOptions struct {
	// ToolkitSlugs sets the "toolkit_slugs" query parameter.
	ToolkitSlugs []string
	// ToolkitVersions sets the "toolkit_versions" query parameter.
	ToolkitVersions string
	// Limit sets the "limit" query parameter.
	Limit float64
	// Cursor sets the "cursor" query parameter.
	Cursor string
}

// toQuery encodes o into URL query values.
func (o *TriggerTypeListOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if len(o.ToolkitSlugs) > 0 {
		q.Set("toolkit_slugs", strings.Join(o.ToolkitSlugs, ","))
	}
	if o.ToolkitVersions != "" {
		q.Set("toolkit_versions", o.ToolkitVersions)
	}
	if o.Limit != 0 {
		q.Set("limit", strconv.FormatFloat(o.Limit, 'f', -1, 64))
	}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	return q
}

// ListTypes calls GET /api/v3.1/triggers_types.
func (s *TriggersService) ListTypes(ctx context.Context, opts *TriggerTypeListOptions) (Page[TriggerTypeSummary], *Response, error) {
	var out Page[TriggerTypeSummary]
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "triggers_types"},
		auth:         authAPIOrUserKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// AllTypes iterates over all items from [TriggersService.ListTypes] across cursor pages.
func (s *TriggersService) AllTypes(ctx context.Context, opts *TriggerTypeListOptions) iter.Seq2[TriggerTypeSummary, error] {
	var base TriggerTypeListOptions
	if opts != nil {
		base = *opts
	}
	lo := ListOptions{Cursor: base.Cursor, Limit: int(base.Limit)}
	return paginate(ctx, lo, func(ctx context.Context, cur ListOptions) (Page[TriggerTypeSummary], error) {
		pageOpts := base
		pageOpts.Cursor = cur.Cursor
		pageOpts.Limit = float64(cur.Limit)
		page, _, err := s.ListTypes(ctx, &pageOpts)
		return page, err
	})
}

// EnumTypes calls GET /api/v3.1/triggers_types/list/enum.
func (s *TriggersService) EnumTypes(ctx context.Context) ([]string, *Response, error) {
	var out []string
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "triggers_types", "list", "enum"},
		auth:         authAPIOrUserKey,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// TriggerTypeOptions holds URL query filters for [TriggersService.GetType].
type TriggerTypeOptions struct {
	// ToolkitVersions sets the "toolkit_versions" query parameter.
	ToolkitVersions string
}

// toQuery encodes o into URL query values.
func (o *TriggerTypeOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.ToolkitVersions != "" {
		q.Set("toolkit_versions", o.ToolkitVersions)
	}
	return q
}

// GetType calls GET /api/v3.1/triggers_types/{slug}.
func (s *TriggersService) GetType(ctx context.Context, slug string, opts *TriggerTypeOptions) (TriggerTypeSummary, *Response, error) {
	var out TriggerTypeSummary
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "triggers_types", slug},
		auth:         authAPIOrUserKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}
