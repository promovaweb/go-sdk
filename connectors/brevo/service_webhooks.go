package brevo

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// WebhooksService provides operations for Brevo webhook registrations and event exports.
type WebhooksService struct {
	// client is the parent Brevo API client.
	client *Client
}

// WebhooksListOptions holds optional query parameters for [WebhooksService.List].
type WebhooksListOptions struct {
	// Type sets the "type" query parameter.
	Type string
	// Sort sets the "sort" query parameter.
	Sort string
}

// toQuery encodes o into URL query values.
func (o *WebhooksListOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.Type) != "" {
		q.Set("type", o.Type)
	}
	if strings.TrimSpace(o.Sort) != "" {
		q.Set("sort", o.Sort)
	}
	return q
}

// List executes GET /webhooks: Get all webhooks.
func (s *WebhooksService) List(ctx context.Context, opts *WebhooksListOptions) (WebhookList, *Response, error) {
	var zero WebhookList
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"webhooks"},
		query:        q,
	}
	var out WebhookList
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Create executes POST /webhooks: Create a webhook.
func (s *WebhooksService) Create(ctx context.Context, req CreateWebhookParams) (IDResult, *Response, error) {
	var zero IDResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"webhooks"},
		body:         req,
	}
	var out IDResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Export executes POST /webhooks/export: Export webhook event history as CSV file.
func (s *WebhooksService) Export(ctx context.Context, req WebhooksExportParams) (ProcessIDResult, *Response, error) {
	var zero ProcessIDResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"webhooks", "export"},
		body:         req,
	}
	var out ProcessIDResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Get executes GET /webhooks/{webhookId}: Get a webhook details.
func (s *WebhooksService) Get(ctx context.Context, webhookID int64) (Webhook, *Response, error) {
	var zero Webhook
	if webhookID <= 0 {
		return zero, nil, errors.New("brevo: webhookId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"webhooks", strconv.FormatInt(webhookID, 10)},
	}
	var out Webhook
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Update executes PUT /webhooks/{webhookId}: Update a webhook.
func (s *WebhooksService) Update(ctx context.Context, webhookID int64, req UpdateWebhookParams) (*Response, error) {
	if webhookID <= 0 {
		return nil, errors.New("brevo: webhookId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"webhooks", strconv.FormatInt(webhookID, 10)},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// Delete executes DELETE /webhooks/{webhookId}: Delete a webhook.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *WebhooksService) Delete(ctx context.Context, webhookID int64) (*Response, error) {
	if webhookID <= 0 {
		return nil, errors.New("brevo: webhookId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"webhooks", strconv.FormatInt(webhookID, 10)},
	}
	return s.client.do(ctx, ro, nil)
}
