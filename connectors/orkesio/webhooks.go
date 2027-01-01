package orkesio

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
)

// WebhooksService manages inbox webhooks (/webhooks) and the global server
// webhook (/server/webhook, requiring admintoken).
type WebhooksService struct {
	// client is the parent HTTP client.
	client *Client
}

// WebhookHealth represents delivery latency, failure counts, and auto-disable
// status for a [Webhook].
type WebhookHealth struct {
	// Status is the computed health state ("unknown", "ok", "slow", "very_slow", "failing", or "disabled").
	Status string `json:"status,omitempty"`
	// AvgMS is the average delivery latency in milliseconds.
	AvgMS int `json:"avg_ms,omitempty"`
	// P95MS is the 95th percentile delivery latency in milliseconds.
	P95MS int `json:"p95_ms,omitempty"`
	// AvgQueueWaitMS is the average queue wait time before delivery in milliseconds.
	AvgQueueWaitMS int `json:"avg_queue_wait_ms,omitempty"`
	// Timeouts is the count of timed-out deliveries in the sample window.
	Timeouts int `json:"timeouts,omitempty"`
	// LastSuccessAt is the UTC timestamp of the last successful delivery.
	LastSuccessAt string `json:"last_success_at,omitempty"`
	// FailCount is the count of consecutive delivery failures.
	FailCount int `json:"fail_count,omitempty"`
	// FailingSince is the UTC timestamp when consecutive failures began.
	FailingSince string `json:"failing_since,omitempty"`
	// LastError is the most recent delivery error message.
	LastError string `json:"last_error,omitempty"`
	// DisabledAt is the UTC timestamp when the webhook was auto-disabled.
	DisabledAt string `json:"disabled_at,omitempty"`
	// Sample is the number of deliveries in the latency sample window.
	Sample int `json:"sample,omitempty"`
	// StatsSince is the UTC timestamp when statistics collection started.
	StatsSince string `json:"stats_since,omitempty"`
}

// Webhook represents an Orkesio inbox or global webhook configuration.
type Webhook struct {
	// ID is the webhook identifier.
	ID string `json:"id"`
	// Format is the webhook payload format ("v2" for Orkesio, "v1" for legacy).
	Format string `json:"format,omitempty"`
	// Name is the human-readable webhook label.
	Name string `json:"name,omitempty"`
	// URL is the public delivery destination URL.
	URL string `json:"url"`
	// Events lists subscribed Orkesio event types.
	Events []EventType `json:"events,omitempty"`
	// V1Events lists legacy event names for read-only visibility.
	V1Events []string `json:"v1_events,omitempty"`
	// Exclude lists excluded event categories (prefer "sent_by_api" over "out").
	Exclude []string `json:"exclude,omitempty"`
	// URLAppend reports whether the event type is appended to URL.
	URLAppend bool `json:"url_append,omitempty"`
	// Enabled reports whether deliveries are active.
	Enabled bool `json:"enabled"`
	// Retries is the configured delivery retry count.
	Retries int `json:"retries,omitempty"`
	// Secret is the Standard Webhooks signing secret ("whsec_..."), returned
	// unmasked only on creation (201) and rotation (rotate_secret: true).
	Secret Secret `json:"secret,omitzero"`
	// Headers holds custom headers (values returned masked as "***").
	Headers map[string]string `json:"headers,omitempty"`
	// Health holds delivery latency, failure counts, and auto-disable metadata.
	Health *WebhookHealth `json:"health,omitempty"`
	// CreatedAt is the webhook creation timestamp.
	CreatedAt string `json:"created_at,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [Webhook] fields and preserves unknown JSON keys in Extra.
func (w *Webhook) UnmarshalJSON(data []byte) error {
	type alias Webhook
	return unmarshalWithExtra(data, (*alias)(w), &w.Extra)
}

// MarshalJSON encodes known [Webhook] fields merged with unknown fields preserved in Extra.
func (w Webhook) MarshalJSON() ([]byte, error) {
	type alias Webhook
	return marshalWithExtra(alias(w), w.Extra)
}

// WebhookCreateParams configures [WebhooksService.Create].
type WebhookCreateParams struct {
	// Name is the human-readable label.
	Name string `json:"name,omitempty"`
	// URL is the public HTTPS (recommended) or HTTP destination URL.
	URL string `json:"url"`
	// Events lists subscribed Orkesio event types.
	Events []EventType `json:"events,omitempty"`
	// Exclude lists excluded event categories.
	Exclude []string `json:"exclude,omitempty"`
	// URLAppend appends event type to URL when true.
	URLAppend *bool `json:"url_append,omitempty"`
	// Enabled activates or pauses the webhook (default true).
	Enabled *bool `json:"enabled,omitempty"`
	// Retries sets the number of delivery retry attempts.
	Retries *int `json:"retries,omitempty"`
	// Headers sets up to 5 custom headers sent on every delivery.
	Headers map[string]string `json:"headers,omitempty"`
}

// WebhookUpdateParams configures [WebhooksService.Update] (PATCH /webhooks).
type WebhookUpdateParams struct {
	// WebhookID identifies the webhook to update (sent in the JSON body).
	WebhookID string `json:"webhook_id"`
	// Name updates the label when non-nil.
	Name *string `json:"name,omitempty"`
	// URL updates the destination URL when non-nil.
	URL *string `json:"url,omitempty"`
	// Events replaces the subscribed events list when non-nil.
	Events []EventType `json:"events,omitempty"`
	// Exclude replaces the excluded categories list when non-nil.
	Exclude []string `json:"exclude,omitempty"`
	// URLAppend toggles URL suffixing when non-nil.
	URLAppend *bool `json:"url_append,omitempty"`
	// Enabled enables or disables (and re-enables auto-disabled) webhooks.
	Enabled *bool `json:"enabled,omitempty"`
	// Retries updates the retry count when non-nil.
	Retries *int `json:"retries,omitempty"`
	// Headers replaces custom delivery headers when non-nil.
	Headers map[string]string `json:"headers,omitempty"`
	// RotateSecret rotates the Standard Webhooks secret when true.
	RotateSecret *bool `json:"rotate_secret,omitempty"`
}

// ServerWebhookSetParams configures [WebhooksService.SetServer]
// (PATCH /server/webhook).
type ServerWebhookSetParams struct {
	// Name sets the global webhook label when non-nil.
	Name *string `json:"name,omitempty"`
	// URL sets the destination URL when non-nil.
	URL *string `json:"url,omitempty"`
	// Events sets subscribed event types.
	Events []EventType `json:"events,omitempty"`
	// Exclude sets excluded event categories.
	Exclude []string `json:"exclude,omitempty"`
	// URLAppend toggles URL suffixing when non-nil.
	URLAppend *bool `json:"url_append,omitempty"`
	// Enabled enables or disables the global webhook.
	Enabled *bool `json:"enabled,omitempty"`
	// Retries sets delivery retry count.
	Retries *int `json:"retries,omitempty"`
	// Headers sets custom delivery headers.
	Headers map[string]string `json:"headers,omitempty"`
	// RotateSecret rotates the signing secret when true.
	RotateSecret *bool `json:"rotate_secret,omitempty"`
}

// WebhookFailure represents a stored failed webhook delivery (retained for 24h).
type WebhookFailure struct {
	// ID is the failure or event identifier.
	ID string `json:"id,omitempty"`
	// EventType is the failed event type.
	EventType EventType `json:"event_type,omitempty"`
	// MessageID is the Orkesio message identifier associated with the event, when applicable.
	MessageID string `json:"message_id,omitempty"`
	// InboxID identifies the source inbox (present on global webhook failures).
	InboxID string `json:"inbox_id,omitempty"`
	// StatusCode is the HTTP status returned by the destination, if any (0 when unreachable).
	StatusCode int `json:"status_code,omitempty"`
	// Attempts is the total delivery attempts made (initial plus retries).
	Attempts int `json:"attempts,omitempty"`
	// Error describes the delivery failure.
	Error string `json:"error,omitempty"`
	// Stage identifies where the delivery failed ("http", "request", "config", etc.).
	Stage string `json:"stage,omitempty"`
	// FailedAt is the failure timestamp string.
	FailedAt string `json:"failed_at,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [WebhookFailure] fields and preserves unknown JSON keys in Extra.
func (w *WebhookFailure) UnmarshalJSON(data []byte) error {
	type alias WebhookFailure
	return unmarshalWithExtra(data, (*alias)(w), &w.Extra)
}

// MarshalJSON encodes known [WebhookFailure] fields merged with unknown fields preserved in Extra.
func (w WebhookFailure) MarshalJSON() ([]byte, error) {
	type alias WebhookFailure
	return marshalWithExtra(alias(w), w.Extra)
}

// WebhookResendParams configures [WebhooksService.ResendFailures].
type WebhookResendParams struct {
	// WebhookID identifies the webhook whose failed deliveries should be resent.
	WebhookID string `json:"webhook_id"`
}

// WebhookResendResult represents the response of POST /webhooks/resends and
// POST /server/webhook/resends.
type WebhookResendResult struct {
	// Pending is the number of failed deliveries queued for resend.
	Pending int `json:"pending,omitempty"`
}

// webhookListResponse models the wire response of GET /webhooks.
type webhookListResponse struct {
	// Webhooks holds the inbox webhooks.
	Webhooks []Webhook `json:"webhooks"`
}

// webhookFailuresResponse models the wire response of failures list routes.
type webhookFailuresResponse struct {
	// Failures holds the page of stored failed deliveries.
	Failures []WebhookFailure `json:"failures"`
	// NextCursor is the opaque cursor for the next page.
	NextCursor string `json:"next_cursor,omitempty"`
}

// List returns all webhooks configured on the inbox (GET /webhooks).
func (s *WebhooksService) List(ctx context.Context) ([]Webhook, *Response, error) {
	var out webhookListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"webhooks"},
		auth:         authInbox,
	}, &out)
	return out.Webhooks, resp, err
}

// Create creates a new inbox webhook (POST /webhooks) or updates an existing
// webhook with the same URL. On HTTP 201, the returned [Webhook.Secret] is
// unmasked and must be stored by the caller. This operation is never retried
// automatically.
func (s *WebhooksService) Create(ctx context.Context, params WebhookCreateParams) (Webhook, *Response, error) {
	var out Webhook
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"webhooks"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Update updates an existing inbox webhook (PATCH /webhooks). The webhook_id
// is sent in the JSON body. This operation is never retried automatically.
func (s *WebhooksService) Update(ctx context.Context, params WebhookUpdateParams) (Webhook, *Response, error) {
	var out Webhook
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"webhooks"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Get returns a single inbox webhook by ID (GET /webhooks/{webhook_id}).
func (s *WebhooksService) Get(ctx context.Context, webhookID string) (Webhook, *Response, error) {
	var out Webhook
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"webhooks", webhookID},
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Delete removes an inbox webhook (DELETE /webhooks/{webhook_id}).
// Warning: deletes the webhook configuration and is never retried automatically.
func (s *WebhooksService) Delete(ctx context.Context, webhookID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"webhooks", webhookID},
		auth:         authInbox,
	}, nil)
}

// ListFailures returns a cursor-paginated page of failed deliveries for a
// webhook (GET /webhooks/{webhook_id}/failures).
func (s *WebhooksService) ListFailures(ctx context.Context, webhookID string, opts ListOptions) (Page[WebhookFailure], *Response, error) {
	var raw webhookFailuresResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"webhooks", webhookID, "failures"},
		query:        opts.toQuery(),
		auth:         authInbox,
	}, &raw)
	return Page[WebhookFailure]{Items: raw.Failures, NextCursor: raw.NextCursor}, resp, err
}

// AllFailures returns an iterator over all stored failures for a webhook.
func (s *WebhooksService) AllFailures(ctx context.Context, webhookID string, opts ListOptions) iter.Seq2[WebhookFailure, error] {
	return paginate(ctx, opts, func(ctx context.Context, lo ListOptions) (Page[WebhookFailure], error) {
		page, _, err := s.ListFailures(ctx, webhookID, lo)
		return page, err
	})
}

// ResendFailures queues failed message webhook deliveries for redelivery
// (POST /webhooks/resends). This operation is never retried automatically.
func (s *WebhooksService) ResendFailures(ctx context.Context, params WebhookResendParams) (WebhookResendResult, *Response, error) {
	var out WebhookResendResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"webhooks", "resends"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// GetServer returns the global server webhook configuration
// (GET /server/webhook). Requires admintoken.
func (s *WebhooksService) GetServer(ctx context.Context) (Webhook, *Response, error) {
	var out Webhook
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"server", "webhook"},
		auth:         authAdmin,
	}, &out)
	return out, resp, err
}

// SetServer creates or updates the global server webhook configuration
// (PATCH /server/webhook). Requires admintoken. This operation is never retried
// automatically.
func (s *WebhooksService) SetServer(ctx context.Context, params ServerWebhookSetParams) (Webhook, *Response, error) {
	var out Webhook
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"server", "webhook"},
		body:         params,
		auth:         authAdmin,
	}, &out)
	return out, resp, err
}

// DeleteServer removes the global server webhook (DELETE /server/webhook).
// Requires admintoken. Warning: removes the global webhook and is never retried
// automatically.
func (s *WebhooksService) DeleteServer(ctx context.Context) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"server", "webhook"},
		auth:         authAdmin,
	}, nil)
}

// ListServerFailures returns a cursor-paginated page of failed deliveries for
// the global server webhook (GET /server/webhook/failures). Requires admintoken.
func (s *WebhooksService) ListServerFailures(ctx context.Context, opts ListOptions) (Page[WebhookFailure], *Response, error) {
	var raw webhookFailuresResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"server", "webhook", "failures"},
		query:        opts.toQuery(),
		auth:         authAdmin,
	}, &raw)
	return Page[WebhookFailure]{Items: raw.Failures, NextCursor: raw.NextCursor}, resp, err
}

// AllServerFailures returns an iterator over all stored failures for the global
// server webhook. Requires admintoken.
func (s *WebhooksService) AllServerFailures(ctx context.Context, opts ListOptions) iter.Seq2[WebhookFailure, error] {
	return paginate(ctx, opts, func(ctx context.Context, lo ListOptions) (Page[WebhookFailure], error) {
		page, _, err := s.ListServerFailures(ctx, lo)
		return page, err
	})
}

// ResendServerFailures queues failed deliveries for the global server webhook
// (POST /server/webhook/resends). Requires admintoken. This operation is never
// retried automatically.
func (s *WebhooksService) ResendServerFailures(ctx context.Context) (WebhookResendResult, *Response, error) {
	var out WebhookResendResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"server", "webhook", "resends"},
		auth:         authAdmin,
	}, &out)
	return out, resp, err
}
