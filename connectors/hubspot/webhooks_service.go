package hubspot

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// WebhookThrottling configures the maximum concurrent webhook deliveries for a
// HubSpot app.
type WebhookThrottling struct {
	// MaxConcurrentRequests caps concurrent webhook HTTP requests sent by
	// HubSpot to the target URL.
	MaxConcurrentRequests int `json:"maxConcurrentRequests"`
}

// WebhookSettings represents the global webhook delivery settings for a
// HubSpot app.
type WebhookSettings struct {
	// TargetURL is the HTTPS endpoint that receives HubSpot webhook deliveries.
	TargetURL string `json:"targetUrl"`
	// Throttling holds concurrency limits for webhook deliveries.
	Throttling WebhookThrottling `json:"throttling"`
	// CreatedAt is when the webhook settings were created.
	CreatedAt time.Time `json:"createdAt,omitzero"`
	// UpdatedAt is when the webhook settings were last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitzero"`
	// Extra preserves any additional top-level JSON fields returned by HubSpot.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes [WebhookSettings] while preserving unknown fields in
// [WebhookSettings.Extra].
func (w *WebhookSettings) UnmarshalJSON(data []byte) error {
	type alias WebhookSettings
	return unmarshalWithExtra(data, (*alias)(w), &w.Extra)
}

// MarshalJSON encodes [WebhookSettings] including any unknown fields in
// [WebhookSettings.Extra].
func (w WebhookSettings) MarshalJSON() ([]byte, error) {
	type alias WebhookSettings
	return marshalWithExtra(alias(w), w.Extra)
}

// UpdateWebhookSettingsParams carries the payload for configuring a HubSpot
// app's webhook target URL and throttling limits.
type UpdateWebhookSettingsParams struct {
	// TargetURL is the public HTTPS endpoint that receives webhook events.
	TargetURL string `json:"targetUrl"`
	// Throttling configures the maximum concurrent requests.
	Throttling WebhookThrottling `json:"throttling"`
}

// WebhookSubscription represents an individual event subscription configured
// on a HubSpot app.
type WebhookSubscription struct {
	// ID is the numeric string subscription identifier.
	ID string `json:"id"`
	// EventType is the subscribed HubSpot event type (for example,
	// "contact.propertyChange").
	EventType string `json:"eventType"`
	// EventTypeName is the optional custom event type name.
	EventTypeName string `json:"eventTypeName,omitzero"`
	// ObjectTypeID identifies the CRM object type for custom object events.
	ObjectTypeID string `json:"objectTypeId,omitzero"`
	// PropertyName is the watched property name for propertyChange events.
	PropertyName string `json:"propertyName,omitzero"`
	// Active reports whether the subscription is currently enabled.
	Active bool `json:"active"`
	// CreatedAt is when the subscription was created.
	CreatedAt time.Time `json:"createdAt,omitzero"`
	// UpdatedAt is when the subscription was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitzero"`
	// Extra preserves any additional top-level JSON fields returned by HubSpot.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a [WebhookSubscription] while preserving unknown
// fields in [WebhookSubscription.Extra].
func (w *WebhookSubscription) UnmarshalJSON(data []byte) error {
	type alias WebhookSubscription
	return unmarshalWithExtra(data, (*alias)(w), &w.Extra)
}

// MarshalJSON encodes a [WebhookSubscription] including any unknown fields in
// [WebhookSubscription.Extra].
func (w WebhookSubscription) MarshalJSON() ([]byte, error) {
	type alias WebhookSubscription
	return marshalWithExtra(alias(w), w.Extra)
}

// CreateWebhookSubscriptionParams carries the payload for creating a webhook
// subscription on a HubSpot app.
type CreateWebhookSubscriptionParams struct {
	// EventType is the HubSpot event type to subscribe to.
	EventType string `json:"eventType"`
	// EventTypeName is the optional custom event type name.
	EventTypeName string `json:"eventTypeName,omitzero"`
	// ObjectTypeID optionally specifies the CRM object type ID.
	ObjectTypeID string `json:"objectTypeId,omitzero"`
	// PropertyName optionally specifies the watched property for propertyChange
	// subscriptions.
	PropertyName string `json:"propertyName,omitzero"`
	// Active enables or pauses the subscription immediately on creation.
	Active *bool `json:"active,omitzero"`
}

// UpdateWebhookSubscriptionParams carries the fields for enabling or pausing a
// webhook subscription.
type UpdateWebhookSubscriptionParams struct {
	// Active enables or pauses the subscription.
	Active *bool `json:"active,omitzero"`
	// Enabled is HubSpot's alias for toggling subscription state.
	Enabled *bool `json:"enabled,omitzero"`
}

// webhookSubscriptionsListResult is the wire envelope returned by listing
// webhook subscriptions.
type webhookSubscriptionsListResult struct {
	// Results contains the app's webhook subscriptions.
	Results []WebhookSubscription `json:"results"`
}

// WebhooksService provides HubSpot Webhooks v3 settings and subscription
// management operations.
type WebhooksService struct {
	// client is the parent HubSpot API client.
	client *Client
}

// GetSettings retrieves the webhook target URL and throttling settings for
// appID.
func (s *WebhooksService) GetSettings(ctx context.Context, appID string) (WebhookSettings, *Response, error) {
	var out WebhookSettings
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: webhooksPath(s.client.versions.Webhooks, appID, "settings"),
	}, &out)
	if err != nil {
		return WebhookSettings{}, resp, err
	}
	return out, resp, nil
}

// UpdateSettings updates the webhook target URL and throttling settings for
// appID. UpdateSettings never retries automatically.
func (s *WebhooksService) UpdateSettings(ctx context.Context, appID string, params UpdateWebhookSettingsParams) (WebhookSettings, *Response, error) {
	var out WebhookSettings
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: webhooksPath(s.client.versions.Webhooks, appID, "settings"),
		body:         params,
	}, &out)
	if err != nil {
		return WebhookSettings{}, resp, err
	}
	return out, resp, nil
}

// ListSubscriptions returns all webhook subscriptions configured on appID.
func (s *WebhooksService) ListSubscriptions(ctx context.Context, appID string) ([]WebhookSubscription, *Response, error) {
	var out webhookSubscriptionsListResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: webhooksPath(s.client.versions.Webhooks, appID, "subscriptions"),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out.Results, resp, nil
}

// CreateSubscription creates a new webhook subscription on appID.
// CreateSubscription never retries automatically.
func (s *WebhooksService) CreateSubscription(ctx context.Context, appID string, params CreateWebhookSubscriptionParams) (WebhookSubscription, *Response, error) {
	var out WebhookSubscription
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: webhooksPath(s.client.versions.Webhooks, appID, "subscriptions"),
		body:         params,
	}, &out)
	if err != nil {
		return WebhookSubscription{}, resp, err
	}
	return out, resp, nil
}

// UpdateSubscription enables or pauses a webhook subscription on appID.
// UpdateSubscription never retries automatically.
func (s *WebhooksService) UpdateSubscription(ctx context.Context, appID, subscriptionID string, params UpdateWebhookSubscriptionParams) (WebhookSubscription, *Response, error) {
	var out WebhookSubscription
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: webhooksPath(s.client.versions.Webhooks, appID, "subscriptions", subscriptionID),
		body:         params,
	}, &out)
	if err != nil {
		return WebhookSubscription{}, resp, err
	}
	return out, resp, nil
}

// DeleteSubscription permanently deletes a webhook subscription on appID.
// Destructive operation: DeleteSubscription never retries automatically.
func (s *WebhooksService) DeleteSubscription(ctx context.Context, appID, subscriptionID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: webhooksPath(s.client.versions.Webhooks, appID, "subscriptions", subscriptionID),
	}, nil)
}
