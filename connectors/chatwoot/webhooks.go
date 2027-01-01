package chatwoot

import (
	"context"
	"encoding/json"
	"net/http"
)

// WebhooksService handles Application API webhook subscription endpoints
// (/api/v1/accounts/{account_id}/webhooks).
type WebhooksService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}

// Webhook represents a Chatwoot webhook subscription.
type Webhook struct {
	// ID is the webhook identifier.
	ID int64 `json:"id"`
	// AccountID is the owning account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// Name is the optional display name of the webhook.
	Name string `json:"name,omitempty"`
	// URL is the HTTPS endpoint receiving webhook deliveries.
	URL string `json:"url"`
	// Subscriptions lists subscribed [WebhookEventType] values.
	Subscriptions []WebhookEventType `json:"subscriptions,omitempty"`
	// Secret holds the signing secret when returned by the server.
	Secret Secret `json:"secret,omitzero"`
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

// WebhookCreate holds input fields for [WebhooksService.Create].
type WebhookCreate struct {
	// URL is the destination endpoint receiving webhook POST requests.
	URL string `json:"url"`
	// Name is an optional label for the webhook.
	Name *string `json:"name,omitempty"`
	// Subscriptions lists event types to subscribe to.
	Subscriptions []WebhookEventType `json:"subscriptions"`
}

// WebhookUpdate holds partial update fields for [WebhooksService.Update].
type WebhookUpdate struct {
	// URL updates the destination endpoint.
	URL *string `json:"url,omitempty"`
	// Name updates the webhook display name.
	Name *string `json:"name,omitempty"`
	// Subscriptions replaces the subscribed event list.
	Subscriptions []WebhookEventType `json:"subscriptions,omitempty"`
}

// List lists all webhooks in accountID (GET /api/v1/accounts/{account_id}/webhooks).
func (s *WebhooksService) List(ctx context.Context, accountID int64) ([]Webhook, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	var env struct {
		// Payload wraps the webhooks array.
		Payload struct {
			// Webhooks contains the account webhook subscriptions.
			Webhooks []Webhook `json:"webhooks"`
		} `json:"payload"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "webhooks"},
	}, &env)
	if err != nil {
		return nil, resp, err
	}
	return env.Payload.Webhooks, resp, nil
}

// Create registers a new webhook in accountID (POST /api/v1/accounts/{account_id}/webhooks).
// This write operation is never retried automatically on failure.
func (s *WebhooksService) Create(ctx context.Context, accountID int64, in WebhookCreate) (Webhook, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Webhook{}, nil, err
	}
	var env struct {
		// Payload wraps the created webhook.
		Payload struct {
			// Webhook is the created subscription.
			Webhook Webhook `json:"webhook"`
		} `json:"payload"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "webhooks"},
		body:         in,
	}, &env)
	if err != nil {
		return Webhook{}, resp, err
	}
	return env.Payload.Webhook, resp, nil
}

// Update modifies webhookID (PATCH /api/v1/accounts/{account_id}/webhooks/{webhook_id}).
// This write operation is never retried automatically on failure.
func (s *WebhooksService) Update(ctx context.Context, accountID, webhookID int64, in WebhookUpdate) (Webhook, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Webhook{}, nil, err
	}
	idSeg, err := formatID("webhook_id", webhookID)
	if err != nil {
		return Webhook{}, nil, err
	}
	var env struct {
		// Payload wraps the updated webhook.
		Payload struct {
			// Webhook is the updated subscription.
			Webhook Webhook `json:"webhook"`
		} `json:"payload"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "webhooks", idSeg},
		body:         in,
	}, &env)
	if err != nil {
		return Webhook{}, resp, err
	}
	return env.Payload.Webhook, resp, nil
}

// Delete permanently removes webhookID
// (DELETE /api/v1/accounts/{account_id}/webhooks/{webhook_id}).
// WARNING: This destructive operation deletes the webhook subscription and is
// never retried automatically on failure.
func (s *WebhooksService) Delete(ctx context.Context, accountID, webhookID int64) (*Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, err
	}
	idSeg, err := formatID("webhook_id", webhookID)
	if err != nil {
		return nil, err
	}
	return s.transport.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "webhooks", idSeg},
	}, nil)
}
