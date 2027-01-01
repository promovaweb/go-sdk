package eduzz

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// WebhooksService provides access to Eduzz webhook management endpoints under
// /webhook/v1.
type WebhooksService struct {
	// client is the owning Eduzz API client.
	client *Client
}

// WebhookEventRef identifies an event name in webhook subscription requests
// and create/update responses.
type WebhookEventRef struct {
	// Name is the Eduzz webhook event name (for example, "myeduzz.invoice_paid").
	Name WebhookEventType `json:"name"`
}

// WebhookFilter defines a metadata filter on a webhook subscription.
type WebhookFilter struct {
	// Metadata is the metadata field name to filter on.
	Metadata string `json:"metadata"`
	// Values lists the matching metadata values.
	Values []string `json:"values"`
}

// WebhookSubscriptionInput is the request payload for creating or updating a
// webhook subscription.
type WebhookSubscriptionInput struct {
	// Name is the human-readable name of the webhook configuration.
	Name string `json:"name"`
	// URL is the destination HTTPS endpoint that receives webhook POSTs.
	URL string `json:"url"`
	// Events lists the subscribed events.
	Events []WebhookEventRef `json:"events"`
	// Filters holds optional event metadata filters.
	Filters []WebhookFilter `json:"filters,omitempty"`
}

// WebhookSubscription represents a webhook subscription returned by
// POST /webhook/v1/subscription and PUT /webhook/v1/subscription/{subscriptionId}.
type WebhookSubscription struct {
	// ID is the subscription identifier.
	ID string `json:"id"`
	// Name is the webhook configuration name.
	Name string `json:"name"`
	// SecretID is the public identifier of the signing secret used by this subscription.
	SecretID string `json:"secretId"`
	// Events lists the subscribed event objects.
	Events []WebhookEventRef `json:"events"`
	// URL is the destination webhook URL.
	URL string `json:"url"`
	// Status is the current subscription status ("active", "inactive", etc.).
	Status string `json:"status"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// WebhookSubscriptionSummary represents a webhook subscription returned by
// GET /webhook/v1/subscription.
type WebhookSubscriptionSummary struct {
	// ID is the subscription identifier.
	ID string `json:"id"`
	// SecretID is the public identifier of the signing secret used by this subscription.
	SecretID string `json:"secretId"`
	// Name is the webhook configuration name.
	Name string `json:"name"`
	// Status is the current subscription status.
	Status string `json:"status"`
	// URL is the destination webhook URL.
	URL string `json:"url"`
	// Events lists the subscribed event names.
	Events []WebhookEventType `json:"events"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListWebhookSubscriptionsOptions filters GET /webhook/v1/subscription.
type ListWebhookSubscriptionsOptions struct {
	// ID filters by subscription identifier.
	ID string
	// Email filters by account email.
	Email string
}

// toQuery encodes opts into URL query parameters.
func (o ListWebhookSubscriptionsOptions) toQuery() url.Values {
	q := url.Values{}
	if o.ID != "" {
		q.Set("id", o.ID)
	}
	if o.Email != "" {
		q.Set("email", o.Email)
	}
	return q
}

// ListSubscriptions lists webhook subscriptions (GET /webhook/v1/subscription).
func (s *WebhooksService) ListSubscriptions(ctx context.Context, opts ListWebhookSubscriptionsOptions) ([]WebhookSubscriptionSummary, *Response, error) {
	var out []WebhookSubscriptionSummary
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"webhook", "v1", "subscription"},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// CreateSubscription creates a new webhook subscription
// (POST /webhook/v1/subscription).
//
// This operation creates a remote webhook registration and is never retried
// automatically.
func (s *WebhooksService) CreateSubscription(ctx context.Context, in WebhookSubscriptionInput) (WebhookSubscription, *Response, error) {
	var out WebhookSubscription
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"webhook", "v1", "subscription"},
		body:          in,
		sideEffecting: true,
	}, &out)
	if err != nil {
		return WebhookSubscription{}, resp, err
	}
	return out, resp, nil
}

// UpdateSubscription updates an existing webhook subscription
// (PUT /webhook/v1/subscription/{subscriptionId}).
//
// This operation mutates remote webhook configuration and is never retried
// automatically.
func (s *WebhooksService) UpdateSubscription(ctx context.Context, subscriptionID string, in WebhookSubscriptionInput) (WebhookSubscription, *Response, error) {
	if err := validatePathSegment(subscriptionID); err != nil {
		return WebhookSubscription{}, nil, err
	}
	var out WebhookSubscription
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPut,
		pathSegments:  []string{"webhook", "v1", "subscription", subscriptionID},
		body:          in,
		sideEffecting: true,
	}, &out)
	if err != nil {
		return WebhookSubscription{}, resp, err
	}
	return out, resp, nil
}

// DeleteSubscriptionByID removes a webhook subscription by ID
// (DELETE /webhook/v1/subscription/{id}).
//
// This operation permanently deletes data and is never retried automatically.
func (s *WebhooksService) DeleteSubscriptionByID(ctx context.Context, id string) (*Response, error) {
	if err := validatePathSegment(id); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:        http.MethodDelete,
		pathSegments:  []string{"webhook", "v1", "subscription", id},
		sideEffecting: true,
	}, nil)
}

// DeleteSubscriptionByURL removes a webhook subscription by URL
// (DELETE /webhook/v1/subscription).
//
// This operation permanently deletes data and is never retried automatically.
func (s *WebhooksService) DeleteSubscriptionByURL(ctx context.Context) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:        http.MethodDelete,
		pathSegments:  []string{"webhook", "v1", "subscription"},
		sideEffecting: true,
	}, nil)
}

// UpdateWebhookStatusInput is the request payload for
// POST /webhook/v1/subscription/{id}/status.
type UpdateWebhookStatusInput struct {
	// Status is the target subscription status (for example, "active" or "inactive").
	Status string `json:"status"`
}

// WebhookIDResult is the response returned by
// POST /webhook/v1/subscription/{id}/status.
type WebhookIDResult struct {
	// ID is the updated subscription identifier.
	ID string `json:"id"`
}

// UpdateSubscriptionStatus enables or disables a webhook subscription
// (POST /webhook/v1/subscription/{id}/status).
//
// This operation mutates webhook delivery state and is never retried
// automatically.
func (s *WebhooksService) UpdateSubscriptionStatus(ctx context.Context, id string, in UpdateWebhookStatusInput) (WebhookIDResult, *Response, error) {
	if err := validatePathSegment(id); err != nil {
		return WebhookIDResult{}, nil, err
	}
	var out WebhookIDResult
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"webhook", "v1", "subscription", id, "status"},
		body:          in,
		sideEffecting: true,
	}, &out)
	if err != nil {
		return WebhookIDResult{}, resp, err
	}
	return out, resp, nil
}

// SendWebhookSampleInput is the request payload for
// POST /webhook/v1/subscription/sample.
type SendWebhookSampleInput struct {
	// SubscriptionID is the target webhook subscription identifier.
	SubscriptionID string `json:"subscriptionId"`
	// Event is the event name to simulate.
	Event WebhookEventType `json:"event"`
}

// WebhookSampleResult is the delivery result returned by
// POST /webhook/v1/subscription/sample.
type WebhookSampleResult struct {
	// StatusCode is the HTTP status returned by the destination webhook URL.
	StatusCode int `json:"statusCode"`
	// Body is the response body returned by the destination webhook URL.
	Body string `json:"body"`
	// TimeTaken is the round-trip delivery duration in milliseconds.
	TimeTaken int64 `json:"timeTaken"`
}

// SendSample triggers a test webhook delivery to a subscription
// (POST /webhook/v1/subscription/sample).
//
// This operation triggers an external HTTP delivery and is never retried
// automatically.
func (s *WebhooksService) SendSample(ctx context.Context, in SendWebhookSampleInput) (WebhookSampleResult, *Response, error) {
	var out WebhookSampleResult
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"webhook", "v1", "subscription", "sample"},
		body:          in,
		sideEffecting: true,
	}, &out)
	if err != nil {
		return WebhookSampleResult{}, resp, err
	}
	return out, resp, nil
}

// WebhookOriginEvent describes an event exposed by a [WebhookOrigin].
type WebhookOriginEvent struct {
	// Name is the event identifier (for example, "nutror.lesson_watched").
	Name WebhookEventType `json:"name"`
	// Metadata lists available filter metadata keys for this event.
	Metadata []string `json:"metadata"`
	// Description describes when this event fires.
	Description string `json:"description"`
}

// WebhookOrigin describes a webhook event origin returned by
// GET /webhook/v1/origin.
type WebhookOrigin struct {
	// ID is the origin identifier.
	ID string `json:"id"`
	// Name is the human-readable origin name (for example, "Nutror").
	Name string `json:"name"`
	// Prefix is the event name prefix (for example, "nutror").
	Prefix string `json:"prefix"`
	// Events lists the events available for this origin.
	Events []WebhookOriginEvent `json:"events"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListOrigins lists available webhook origins and their events
// (GET /webhook/v1/origin).
func (s *WebhooksService) ListOrigins(ctx context.Context) ([]WebhookOrigin, *Response, error) {
	var out []WebhookOrigin
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"webhook", "v1", "origin"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// GetOriginSample returns an example webhook event payload for event
// (GET /webhook/v1/origin/sample/{event}).
func (s *WebhooksService) GetOriginSample(ctx context.Context, event WebhookEventType) (WebhookEvent, *Response, error) {
	if err := validatePathSegment(string(event)); err != nil {
		return WebhookEvent{}, nil, err
	}
	var out WebhookEvent
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"webhook", "v1", "origin", "sample", string(event)},
	}, &out)
	if err != nil {
		return WebhookEvent{}, resp, err
	}
	return out, resp, nil
}

// WebhookSecret represents the signing secret returned by
// GET /webhook/v1/secret. The Secret field is wrapped in [Secret] so it is
// never exposed in logs, fmt output, or marshaled JSON.
type WebhookSecret struct {
	// ID is the secret record identifier.
	ID string `json:"id"`
	// Name is the secret display name.
	Name string `json:"name"`
	// AppID is the owning Eduzz application identifier.
	AppID string `json:"appId"`
	// Secret is the HMAC-SHA256 signing secret wrapped in [Secret].
	Secret Secret `json:"secret,omitzero"`
	// Default reports whether this is the default signing secret for the app.
	Default bool `json:"default"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// GetSecret retrieves the application's webhook signing secret used to verify
// x-signature headers (GET /webhook/v1/secret).
func (s *WebhooksService) GetSecret(ctx context.Context) (WebhookSecret, *Response, error) {
	var out WebhookSecret
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"webhook", "v1", "secret"},
	}, &out)
	if err != nil {
		return WebhookSecret{}, resp, err
	}
	return out, resp, nil
}
