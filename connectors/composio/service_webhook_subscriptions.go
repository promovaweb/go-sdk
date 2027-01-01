package composio

import (
	"context"
	"iter"
	"net/http"
	"net/url"
	"strconv"
)

// WebhookSubscriptionsService exposes Composio Platform API v3.1 endpoints for WebhookSubscriptions.
type WebhookSubscriptionsService struct {
	// client is the parent HTTP client.
	client *Client
}

// WebhookSubListOptions holds URL query filters for [WebhookSubscriptionsService.List].
type WebhookSubListOptions struct {
	// Limit sets the "limit" query parameter.
	Limit float64
	// Cursor sets the "cursor" query parameter.
	Cursor string
}

// toQuery encodes o into URL query values.
func (o *WebhookSubListOptions) toQuery() url.Values {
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

// List calls GET /api/v3.1/webhook_subscriptions.
func (s *WebhookSubscriptionsService) List(ctx context.Context, opts *WebhookSubListOptions) (Page[WebhookSubscription], *Response, error) {
	var out Page[WebhookSubscription]
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "webhook_subscriptions"},
		auth:         authAPIKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// All iterates over all items from [WebhookSubscriptionsService.List] across cursor pages.
func (s *WebhookSubscriptionsService) All(ctx context.Context, opts *WebhookSubListOptions) iter.Seq2[WebhookSubscription, error] {
	var base WebhookSubListOptions
	if opts != nil {
		base = *opts
	}
	lo := ListOptions{Cursor: base.Cursor, Limit: int(base.Limit)}
	return paginate(ctx, lo, func(ctx context.Context, cur ListOptions) (Page[WebhookSubscription], error) {
		pageOpts := base
		pageOpts.Cursor = cur.Cursor
		pageOpts.Limit = float64(cur.Limit)
		page, _, err := s.List(ctx, &pageOpts)
		return page, err
	})
}

// Create calls POST /api/v3.1/webhook_subscriptions.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *WebhookSubscriptionsService) Create(ctx context.Context, in WebhookSubCreateRequest) (WebhookSubscription, *Response, error) {
	var out WebhookSubscription
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "webhook_subscriptions"},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// EventTypes calls GET /api/v3.1/webhook_subscriptions/event_types.
func (s *WebhookSubscriptionsService) EventTypes(ctx context.Context) (WebhookEventTypesResponse, *Response, error) {
	var out WebhookEventTypesResponse
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "webhook_subscriptions", "event_types"},
		auth:         authAPIKey,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// Delete calls DELETE /api/v3.1/webhook_subscriptions/{id}.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *WebhookSubscriptionsService) Delete(ctx context.Context, id string) (SuccessResult, *Response, error) {
	var out SuccessResult
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v3.1", "webhook_subscriptions", id},
		auth:         authAPIKey,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// Get calls GET /api/v3.1/webhook_subscriptions/{id}.
func (s *WebhookSubscriptionsService) Get(ctx context.Context, id string) (WebhookSubscription, *Response, error) {
	var out WebhookSubscription
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "webhook_subscriptions", id},
		auth:         authAPIKey,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// Update calls PATCH /api/v3.1/webhook_subscriptions/{id}.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *WebhookSubscriptionsService) Update(ctx context.Context, id string, in WebhookSubUpdateRequest) (WebhookSubscription, *Response, error) {
	var out WebhookSubscription
	ro := requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v3.1", "webhook_subscriptions", id},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// RotateSecret calls POST /api/v3.1/webhook_subscriptions/{id}/rotate_secret.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *WebhookSubscriptionsService) RotateSecret(ctx context.Context, id string) (WebhookRotateSecretResponse, *Response, error) {
	var out WebhookRotateSecretResponse
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "webhook_subscriptions", id, "rotate_secret"},
		auth:         authAPIKey,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}
