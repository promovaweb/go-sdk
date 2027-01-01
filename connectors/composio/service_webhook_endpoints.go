package composio

import (
	"context"
	"net/http"
	"net/url"
)

// WebhookEndpointsService exposes Composio Platform API v3.1 endpoints for WebhookEndpoints.
type WebhookEndpointsService struct {
	// client is the parent HTTP client.
	client *Client
}

// WebhookEndpointListOptions holds URL query filters for [WebhookEndpointsService.List].
type WebhookEndpointListOptions struct {
	// ToolkitSlug sets the "toolkit_slug" query parameter.
	ToolkitSlug string
}

// toQuery encodes o into URL query values.
func (o *WebhookEndpointListOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.ToolkitSlug != "" {
		q.Set("toolkit_slug", o.ToolkitSlug)
	}
	return q
}

// List calls GET /api/v3.1/webhook_endpoints.
func (s *WebhookEndpointsService) List(ctx context.Context, opts *WebhookEndpointListOptions) (WebhookEndpointListResponse, *Response, error) {
	var out WebhookEndpointListResponse
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "webhook_endpoints"},
		auth:         authAPIKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// Create calls POST /api/v3.1/webhook_endpoints.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *WebhookEndpointsService) Create(ctx context.Context, in WebhookEndpointCreateRequest) (WebhookEndpoint, *Response, error) {
	var out WebhookEndpoint
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "webhook_endpoints"},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// Get calls GET /api/v3.1/webhook_endpoints/{nano_id}.
func (s *WebhookEndpointsService) Get(ctx context.Context, nanoID string) (WebhookEndpoint, *Response, error) {
	var out WebhookEndpoint
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "webhook_endpoints", nanoID},
		auth:         authAPIKey,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// Update calls PATCH /api/v3.1/webhook_endpoints/{nano_id}.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *WebhookEndpointsService) Update(ctx context.Context, nanoID string, in WebhookEndpointUpdateRequest) (WebhookEndpoint, *Response, error) {
	var out WebhookEndpoint
	ro := requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v3.1", "webhook_endpoints", nanoID},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// Rotate calls POST /api/v3.1/webhook_endpoints/{nano_id}.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *WebhookEndpointsService) Rotate(ctx context.Context, nanoID string, in WebhookEndpointRotateRequest) (WebhookEndpoint, *Response, error) {
	var out WebhookEndpoint
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "webhook_endpoints", nanoID},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}
