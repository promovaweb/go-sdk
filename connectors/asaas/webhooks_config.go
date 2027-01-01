package asaas

import (
	"context"
	"errors"
	"iter"
	"net/http"
	"strings"
)

// WebhookSendType identifies whether webhook deliveries are sequential or
// concurrent.
type WebhookSendType string

// Known [WebhookSendType] values accepted and returned by the Asaas API.
const (
	// WebhookSendTypeSequentially delivers events in order.
	WebhookSendTypeSequentially WebhookSendType = "SEQUENTIALLY"
	// WebhookSendTypeNonSequentially delivers events concurrently.
	WebhookSendTypeNonSequentially WebhookSendType = "NON_SEQUENTIALLY"
)

// WebhookConfig represents a configured Asaas webhook endpoint (/v3/webhooks).
type WebhookConfig struct {
	// ID is the unique webhook configuration identifier.
	ID string `json:"id"`
	// Name is the display name of the webhook.
	Name string `json:"name"`
	// URL is the destination HTTPS callback URL.
	URL string `json:"url"`
	// Email is the alert email notified on webhook failures.
	Email string `json:"email"`
	// Enabled reports whether the webhook is active.
	Enabled bool `json:"enabled"`
	// Interrupted reports whether the webhook delivery queue is paused.
	Interrupted bool `json:"interrupted"`
	// APIVersion is the Asaas API version for webhook payloads (e.g. 3).
	APIVersion int `json:"apiVersion"`
	// HasAuthToken reports whether an authentication token is configured.
	HasAuthToken bool `json:"hasAuthToken"`
	// SendType is SEQUENTIALLY or NON_SEQUENTIALLY.
	SendType WebhookSendType `json:"sendType"`
	// PenalizedRequestsCount is the number of penalized failed deliveries.
	PenalizedRequestsCount int `json:"penalizedRequestsCount"`
	// Events lists the subscribed webhook event types.
	Events []WebhookEventType `json:"events"`
}

// resourceID implements [hasResourceID].
func (w *WebhookConfig) resourceID() string { return w.ID }

// WebhookConfigCreate holds parameters for creating a webhook configuration
// (POST /v3/webhooks). AuthToken uses [Secret] so it is redacted in logs,
// formatting, and public JSON marshaling, while the API receives its raw value
// via [wireMarshaler].
type WebhookConfigCreate struct {
	// Name is the webhook display name (required).
	Name string `json:"name"`
	// URL is the HTTPS endpoint URL (required).
	URL string `json:"url"`
	// Email is the alert email on failures (required).
	Email string `json:"email"`
	// Enabled activates the webhook when true (required).
	Enabled bool `json:"enabled"`
	// Interrupted pauses delivery when true (required).
	Interrupted bool `json:"interrupted"`
	// APIVersion sets the payload API version (e.g. 3).
	APIVersion *int `json:"apiVersion,omitempty"`
	// AuthToken sets the asaas-access-token header sent on deliveries ([Secret]).
	AuthToken Secret `json:"authToken,omitempty"`
	// SendType selects SEQUENTIALLY or NON_SEQUENTIALLY (required).
	SendType WebhookSendType `json:"sendType"`
	// Events lists the subscribed event types (required).
	Events []WebhookEventType `json:"events"`
}

// validate checks required fields on [WebhookConfigCreate].
func (in WebhookConfigCreate) validate() error {
	if strings.TrimSpace(in.Name) == "" {
		return errors.New("asaas: webhook create requires name")
	}
	if strings.TrimSpace(in.URL) == "" {
		return errors.New("asaas: webhook create requires url")
	}
	if strings.TrimSpace(in.Email) == "" {
		return errors.New("asaas: webhook create requires email")
	}
	if len(in.Events) == 0 {
		return errors.New("asaas: webhook create requires at least one event")
	}
	return nil
}

// wirePayload serializes AuthToken's raw value only for the API HTTP body.
func (in WebhookConfigCreate) wirePayload() any {
	type wireWebhookCreate struct {
		// Name is the webhook name.
		Name string `json:"name"`
		// URL is the callback URL.
		URL string `json:"url"`
		// Email is the alert email.
		Email string `json:"email"`
		// Enabled is the active flag.
		Enabled bool `json:"enabled"`
		// Interrupted is the paused flag.
		Interrupted bool `json:"interrupted"`
		// APIVersion is the API version.
		APIVersion *int `json:"apiVersion,omitempty"`
		// AuthToken is the raw auth token string when set.
		AuthToken string `json:"authToken,omitempty"`
		// SendType is the delivery ordering mode.
		SendType WebhookSendType `json:"sendType"`
		// Events is the subscribed event list.
		Events []WebhookEventType `json:"events"`
	}
	return wireWebhookCreate{
		Name:        in.Name,
		URL:         in.URL,
		Email:       in.Email,
		Enabled:     in.Enabled,
		Interrupted: in.Interrupted,
		APIVersion:  in.APIVersion,
		AuthToken:   in.AuthToken.Reveal(),
		SendType:    in.SendType,
		Events:      in.Events,
	}
}

// WebhookConfigUpdate holds fields to modify on an existing webhook
// configuration (PUT /v3/webhooks/{id}). AuthToken uses [Secret].
type WebhookConfigUpdate struct {
	// Name replaces the webhook name when non-nil.
	Name *string `json:"name,omitempty"`
	// URL replaces the callback URL when non-nil.
	URL *string `json:"url,omitempty"`
	// Enabled toggles active status when non-nil.
	Enabled *bool `json:"enabled,omitempty"`
	// Interrupted toggles pause status when non-nil.
	Interrupted *bool `json:"interrupted,omitempty"`
	// AuthToken replaces the webhook auth token when non-zero ([Secret]).
	AuthToken Secret `json:"authToken,omitempty"`
	// SendType replaces the delivery mode when non-nil.
	SendType *WebhookSendType `json:"sendType,omitempty"`
	// Events replaces the subscribed events when non-nil.
	Events []WebhookEventType `json:"events,omitempty"`
}

// wirePayload serializes AuthToken's raw value only for the API HTTP body.
func (in WebhookConfigUpdate) wirePayload() any {
	type wireWebhookUpdate struct {
		// Name is the updated name.
		Name *string `json:"name,omitempty"`
		// URL is the updated URL.
		URL *string `json:"url,omitempty"`
		// Enabled is the updated active flag.
		Enabled *bool `json:"enabled,omitempty"`
		// Interrupted is the updated paused flag.
		Interrupted *bool `json:"interrupted,omitempty"`
		// AuthToken is the raw auth token string when set.
		AuthToken string `json:"authToken,omitempty"`
		// SendType is the updated delivery mode.
		SendType *WebhookSendType `json:"sendType,omitempty"`
		// Events is the updated event list.
		Events []WebhookEventType `json:"events,omitempty"`
	}
	return wireWebhookUpdate{
		Name:        in.Name,
		URL:         in.URL,
		Enabled:     in.Enabled,
		Interrupted: in.Interrupted,
		AuthToken:   in.AuthToken.Reveal(),
		SendType:    in.SendType,
		Events:      in.Events,
	}
}

// WebhookConfigDeleteResult holds confirmation returned by DELETE /v3/webhooks/{id}.
type WebhookConfigDeleteResult struct {
	// ID is the deleted webhook identifier.
	ID string `json:"id"`
	// Deleted reports whether the webhook was removed.
	Deleted bool `json:"deleted"`
}

// WebhooksService provides CRUD and backoff management for Asaas webhooks
// (/v3/webhooks). It is safe for concurrent use.
type WebhooksService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}

// Get retrieves a single [WebhookConfig] by id (GET /v3/webhooks/{id}).
func (s *WebhooksService) Get(ctx context.Context, id string) (WebhookConfig, *Response, error) {
	var out WebhookConfig
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"webhooks", id},
	}, &out)
	if err != nil {
		return WebhookConfig{}, resp, err
	}
	return out, resp, nil
}

// List retrieves a [Page] of [WebhookConfig] resources (GET /v3/webhooks).
func (s *WebhooksService) List(ctx context.Context, opts ListOptions) (Page[WebhookConfig], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[WebhookConfig]{}, nil, err
	}
	var out Page[WebhookConfig]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"webhooks"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[WebhookConfig]{}, resp, err
	}
	return out, resp, nil
}

// All returns a lazy [iter.Seq2] iterator over all [WebhookConfig] resources.
func (s *WebhooksService) All(ctx context.Context, opts ListOptions) iter.Seq2[WebhookConfig, error] {
	return paginate(ctx, opts, func(ctx context.Context, pageOpts ListOptions) (Page[WebhookConfig], error) {
		page, _, err := s.List(ctx, pageOpts)
		return page, err
	})
}

// Create registers a new webhook configuration (POST /v3/webhooks). It is
// never retried automatically.
func (s *WebhooksService) Create(ctx context.Context, in WebhookConfigCreate) (WebhookConfig, *Response, error) {
	if err := in.validate(); err != nil {
		return WebhookConfig{}, nil, err
	}
	var out WebhookConfig
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"webhooks"},
		body:         in,
		secrets:      []string{in.AuthToken.Reveal()},
	}, &out)
	if err != nil {
		return WebhookConfig{}, resp, err
	}
	return out, resp, nil
}

// Update modifies an existing webhook configuration (PUT /v3/webhooks/{id}).
// It is never retried automatically.
func (s *WebhooksService) Update(ctx context.Context, id string, in WebhookConfigUpdate) (WebhookConfig, *Response, error) {
	var out WebhookConfig
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"webhooks", id},
		body:         in,
		secrets:      []string{in.AuthToken.Reveal()},
	}, &out)
	if err != nil {
		return WebhookConfig{}, resp, err
	}
	return out, resp, nil
}

// Delete removes a webhook configuration (DELETE /v3/webhooks/{id}). It is
// never retried automatically.
func (s *WebhooksService) Delete(ctx context.Context, id string) (WebhookConfigDeleteResult, *Response, error) {
	var out WebhookConfigDeleteResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"webhooks", id},
	}, &out)
	if err != nil {
		return WebhookConfigDeleteResult{}, resp, err
	}
	return out, resp, nil
}

// RemoveBackoff clears delivery penalty backoff on webhook id
// (POST /v3/webhooks/{id}/removeBackoff). It is never retried automatically.
func (s *WebhooksService) RemoveBackoff(ctx context.Context, id string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"webhooks", id, "removeBackoff"},
		body:         struct{}{},
	}, nil)
}

// NotificationUpdate holds fields to modify on a single customer notification
// rule (PUT /v3/notifications/{id}).
type NotificationUpdate struct {
	// Enabled toggles the notification rule.
	Enabled *bool `json:"enabled,omitempty"`
	// EmailEnabledForProvider toggles provider email alerts.
	EmailEnabledForProvider *bool `json:"emailEnabledForProvider,omitempty"`
	// SMSEnabledForProvider toggles provider SMS alerts.
	SMSEnabledForProvider *bool `json:"smsEnabledForProvider,omitempty"`
	// EmailEnabledForCustomer toggles customer email alerts.
	EmailEnabledForCustomer *bool `json:"emailEnabledForCustomer,omitempty"`
	// SMSEnabledForCustomer toggles customer SMS alerts.
	SMSEnabledForCustomer *bool `json:"smsEnabledForCustomer,omitempty"`
	// PhoneCallEnabledForCustomer toggles customer phone call alerts.
	PhoneCallEnabledForCustomer *bool `json:"phoneCallEnabledForCustomer,omitempty"`
	// WhatsAppEnabledForCustomer toggles customer WhatsApp alerts.
	WhatsAppEnabledForCustomer *bool `json:"whatsappEnabledForCustomer,omitempty"`
	// ScheduleOffset sets the days offset relative to due date.
	ScheduleOffset *int `json:"scheduleOffset,omitempty"`
}

// NotificationBatchItem describes a single notification rule inside
// [NotificationBatchUpdate].
type NotificationBatchItem struct {
	// ID is the notification rule identifier (required).
	ID string `json:"id"`
	// Enabled toggles the notification rule.
	Enabled *bool `json:"enabled,omitempty"`
	// EmailEnabledForProvider toggles provider email alerts.
	EmailEnabledForProvider *bool `json:"emailEnabledForProvider,omitempty"`
	// SMSEnabledForProvider toggles provider SMS alerts.
	SMSEnabledForProvider *bool `json:"smsEnabledForProvider,omitempty"`
	// EmailEnabledForCustomer toggles customer email alerts.
	EmailEnabledForCustomer *bool `json:"emailEnabledForCustomer,omitempty"`
	// SMSEnabledForCustomer toggles customer SMS alerts.
	SMSEnabledForCustomer *bool `json:"smsEnabledForCustomer,omitempty"`
	// PhoneCallEnabledForCustomer toggles customer phone call alerts.
	PhoneCallEnabledForCustomer *bool `json:"phoneCallEnabledForCustomer,omitempty"`
	// WhatsAppEnabledForCustomer toggles customer WhatsApp alerts.
	WhatsAppEnabledForCustomer *bool `json:"whatsappEnabledForCustomer,omitempty"`
	// ScheduleOffset sets the days offset relative to due date.
	ScheduleOffset *int `json:"scheduleOffset,omitempty"`
}

// NotificationBatchUpdate holds parameters for updating multiple notification
// rules for a customer in one call (PUT /v3/notifications/batch).
type NotificationBatchUpdate struct {
	// Customer is the owning customer identifier (required).
	Customer string `json:"customer"`
	// Notifications lists the notification updates to apply.
	Notifications []NotificationBatchItem `json:"notifications"`
}

// NotificationBatchResult holds the updated notification rules returned by
// PUT /v3/notifications/batch.
type NotificationBatchResult struct {
	// Notifications is the list of updated notification rules.
	Notifications []CustomerNotification `json:"notifications"`
}

// NotificationsService provides operations for updating customer notification
// rules (/v3/notifications). It is safe for concurrent use.
type NotificationsService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}

// Update modifies a single customer notification rule
// (PUT /v3/notifications/{id}). It is never retried automatically.
func (s *NotificationsService) Update(ctx context.Context, id string, in NotificationUpdate) (CustomerNotification, *Response, error) {
	var out CustomerNotification
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"notifications", id},
		body:         in,
	}, &out)
	if err != nil {
		return CustomerNotification{}, resp, err
	}
	return out, resp, nil
}

// UpdateBatch modifies multiple notification rules for a customer
// (PUT /v3/notifications/batch). It is never retried automatically.
func (s *NotificationsService) UpdateBatch(ctx context.Context, in NotificationBatchUpdate) (NotificationBatchResult, *Response, error) {
	if strings.TrimSpace(in.Customer) == "" {
		return NotificationBatchResult{}, nil, errors.New("asaas: notification batch update requires customer")
	}
	var out NotificationBatchResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"notifications", "batch"},
		body:         in,
	}, &out)
	if err != nil {
		return NotificationBatchResult{}, resp, err
	}
	return out, resp, nil
}
