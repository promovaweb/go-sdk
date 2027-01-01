package composio

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// OrgService exposes Composio Platform API v3.1 endpoints for Org.
type OrgService struct {
	// client is the parent HTTP client.
	client *Client
}

// OrgListOptions holds URL query filters for [OrgService.List].
type OrgListOptions struct {
	// Limit sets the "limit" query parameter.
	Limit int
	// Cursor sets the "cursor" query parameter.
	Cursor string
}

// toQuery encodes o into URL query values.
func (o *OrgListOptions) toQuery() url.Values {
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

// List calls GET /api/v3.1/org/list.
func (s *OrgService) List(ctx context.Context, opts *OrgListOptions) (OrgListResponse, *Response, error) {
	var out OrgListResponse
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "org", "list"},
		auth:         authUserAPIKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// UsageSummary calls POST /api/v3.1/org/usage/summary.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *OrgService) UsageSummary(ctx context.Context, in OrgUsageSummaryRequest) (UsageSummary, *Response, error) {
	var out UsageSummary
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "org", "usage", "summary"},
		auth:         authOrgAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// UsageByEntity calls POST /api/v3.1/org/usage/{entity_type}.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *OrgService) UsageByEntity(ctx context.Context, entityType string, in OrgUsageEntityRequest) (UsageByEntity, *Response, error) {
	var out UsageByEntity
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "org", "usage", entityType},
		auth:         authOrgAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}
