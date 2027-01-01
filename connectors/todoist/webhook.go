package todoist

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Todoist webhook header and payload limit defaults.
//
// Important: Todoist requires webhook handlers to return HTTP 200 OK (other
// 2xx codes such as 201 or 204 may be treated as delivery failures). On
// failure, Todoist retries up to 3 times at 15-minute intervals while keeping
// the same X-Todoist-Delivery-ID header for deduplication.
const (
	// DefaultWebhookHeader is the HTTP header carrying the base64-encoded
	// HMAC-SHA256 signature computed with the app's client_secret.
	DefaultWebhookHeader = "X-Todoist-Hmac-SHA256"
	// WebhookDeliveryIDHeader is the HTTP header carrying a stable delivery
	// identifier preserved across webhook retries for deduplication.
	WebhookDeliveryIDHeader = "X-Todoist-Delivery-ID"
	// DefaultMaxWebhookBytes is the default maximum webhook request body size
	// (1 MiB) accepted by [ReadAndParseWebhook].
	DefaultMaxWebhookBytes int64 = 1 << 20
)

// Webhook verification and reading sentinel errors.
var (
	// ErrInvalidSignature is returned by [VerifyWebhook], [ParseWebhook], and
	// [ReadAndParseWebhook] when the signature header is missing, malformed, or
	// does not match the payload HMAC-SHA256.
	ErrInvalidSignature = errors.New("todoist: invalid webhook signature")
	// ErrWebhookPayloadTooLarge is returned by [ReadAndParseWebhook] when the
	// request body exceeds the configured byte limit.
	ErrWebhookPayloadTooLarge = errors.New("todoist: webhook payload too large")
)

// WebhookEventName identifies one of the 25 official Todoist webhook event
// types. Note that webhook event names use Todoist's Sync terminology
// ("item:*", "note:*") rather than REST terminology ("task", "comment").
type WebhookEventName string

// All 25 official Todoist webhook event names.
const (
	// WebhookEventItemAdded fires when a task is added.
	WebhookEventItemAdded WebhookEventName = "item:added"
	// WebhookEventItemUpdated fires when a task is updated.
	WebhookEventItemUpdated WebhookEventName = "item:updated"
	// WebhookEventItemDeleted fires when a task is deleted.
	WebhookEventItemDeleted WebhookEventName = "item:deleted"
	// WebhookEventItemCompleted fires when a task is completed.
	WebhookEventItemCompleted WebhookEventName = "item:completed"
	// WebhookEventItemUncompleted fires when a task is uncompleted.
	WebhookEventItemUncompleted WebhookEventName = "item:uncompleted"

	// WebhookEventNoteAdded fires when a comment is added.
	WebhookEventNoteAdded WebhookEventName = "note:added"
	// WebhookEventNoteUpdated fires when a comment is updated.
	WebhookEventNoteUpdated WebhookEventName = "note:updated"
	// WebhookEventNoteDeleted fires when a comment is deleted.
	WebhookEventNoteDeleted WebhookEventName = "note:deleted"

	// WebhookEventProjectAdded fires when a project is added.
	WebhookEventProjectAdded WebhookEventName = "project:added"
	// WebhookEventProjectUpdated fires when a project is updated.
	WebhookEventProjectUpdated WebhookEventName = "project:updated"
	// WebhookEventProjectDeleted fires when a project is deleted.
	WebhookEventProjectDeleted WebhookEventName = "project:deleted"
	// WebhookEventProjectArchived fires when a project is archived.
	WebhookEventProjectArchived WebhookEventName = "project:archived"
	// WebhookEventProjectUnarchived fires when a project is unarchived.
	WebhookEventProjectUnarchived WebhookEventName = "project:unarchived"

	// WebhookEventSectionAdded fires when a section is added.
	WebhookEventSectionAdded WebhookEventName = "section:added"
	// WebhookEventSectionUpdated fires when a section is updated.
	WebhookEventSectionUpdated WebhookEventName = "section:updated"
	// WebhookEventSectionDeleted fires when a section is deleted.
	WebhookEventSectionDeleted WebhookEventName = "section:deleted"
	// WebhookEventSectionArchived fires when a section is archived.
	WebhookEventSectionArchived WebhookEventName = "section:archived"
	// WebhookEventSectionUnarchived fires when a section is unarchived.
	WebhookEventSectionUnarchived WebhookEventName = "section:unarchived"

	// WebhookEventLabelAdded fires when a label is added.
	WebhookEventLabelAdded WebhookEventName = "label:added"
	// WebhookEventLabelUpdated fires when a label is updated.
	WebhookEventLabelUpdated WebhookEventName = "label:updated"
	// WebhookEventLabelDeleted fires when a label is deleted.
	WebhookEventLabelDeleted WebhookEventName = "label:deleted"

	// WebhookEventFilterAdded fires when a filter is added.
	WebhookEventFilterAdded WebhookEventName = "filter:added"
	// WebhookEventFilterUpdated fires when a filter is updated.
	WebhookEventFilterUpdated WebhookEventName = "filter:updated"
	// WebhookEventFilterDeleted fires when a filter is deleted.
	WebhookEventFilterDeleted WebhookEventName = "filter:deleted"

	// WebhookEventReminderFired fires when a reminder triggers.
	WebhookEventReminderFired WebhookEventName = "reminder:fired"
)

// WebhookInitiator describes the user who triggered a webhook event.
type WebhookInitiator struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Email is the initiator's email address.
	Email string `json:"email,omitempty"`
	// FullName is the initiator's display name.
	FullName string `json:"full_name,omitempty"`
	// ID is the initiator's user ID.
	ID string `json:"id,omitempty"`
	// ImageID is the initiator's avatar image identifier, if set.
	ImageID string `json:"image_id,omitempty"`
	// IsPremium reports whether the initiator has a paid plan.
	IsPremium bool `json:"is_premium,omitempty"`
}

// UnmarshalJSON decodes a [WebhookInitiator] while preserving unknown fields.
func (w *WebhookInitiator) UnmarshalJSON(data []byte) error {
	type alias WebhookInitiator
	return unmarshalWithUnknown(data, (*alias)(w), &w.ExtraFields)
}

// MarshalJSON encodes w while preserving any unknown JSON fields.
func (w WebhookInitiator) MarshalJSON() ([]byte, error) {
	type alias WebhookInitiator
	return marshalWithUnknown(alias(w), w.ExtraFields)
}

// WebhookEvent represents a verified webhook delivery from Todoist.
type WebhookEvent struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// DeliveryID is the value of the X-Todoist-Delivery-ID header, preserved
	// across retries so receivers can deduplicate deliveries.
	DeliveryID string `json:"-"`
	// EventName identifies which of the 25 Todoist webhook events occurred.
	EventName WebhookEventName `json:"event_name"`
	// UserID is the identifier of the Todoist user whose account triggered the
	// event.
	UserID string `json:"user_id"`
	// Version is the webhook payload schema version string.
	Version string `json:"version,omitempty"`
	// TriggeredAt is the RFC 3339 timestamp when the event was triggered.
	TriggeredAt string `json:"triggered_at,omitempty"`
	// Initiator describes the user who initiated the action, when present.
	Initiator *WebhookInitiator `json:"initiator,omitempty"`
	// EventData holds the raw JSON object of the affected resource (task,
	// comment, project, section, label, filter, or reminder).
	EventData json.RawMessage `json:"event_data"`
	// EventDataExtra holds optional extra event metadata (for example, old_item
	// or update_intent on item:updated).
	EventDataExtra json.RawMessage `json:"event_data_extra,omitempty"`
}

// UnmarshalJSON decodes a [WebhookEvent] while preserving unknown JSON fields.
func (w *WebhookEvent) UnmarshalJSON(data []byte) error {
	type alias WebhookEvent
	return unmarshalWithUnknown(data, (*alias)(w), &w.ExtraFields)
}

// MarshalJSON encodes w while preserving any unknown JSON fields.
func (w WebhookEvent) MarshalJSON() ([]byte, error) {
	type alias WebhookEvent
	return marshalWithUnknown(alias(w), w.ExtraFields)
}

// DecodeEventData decodes w.EventData into dst.
func (w WebhookEvent) DecodeEventData(dst any) error {
	if len(bytes.TrimSpace(w.EventData)) == 0 {
		return errors.New("todoist: webhook event_data is empty")
	}
	return json.Unmarshal(w.EventData, dst)
}

// webhookConfig holds optional settings for webhook verification and reading.
type webhookConfig struct {
	// headerName is the HTTP header carrying the HMAC-SHA256 signature.
	headerName string
	// maxBytes caps the body size read by [ReadAndParseWebhook].
	maxBytes int64
}

// WebhookOption configures [VerifyWebhook], [ParseWebhook], and
// [ReadAndParseWebhook].
type WebhookOption func(*webhookConfig)

// WithWebhookHeader overrides the HTTP header name inspected for the webhook
// signature (default [DefaultWebhookHeader]).
func WithWebhookHeader(name string) WebhookOption {
	return func(c *webhookConfig) {
		if strings.TrimSpace(name) != "" {
			c.headerName = name
		}
	}
}

// WithWebhookMaxBytes overrides the maximum webhook body size read by
// [ReadAndParseWebhook] (default [DefaultMaxWebhookBytes]). Non-positive values
// keep the default.
func WithWebhookMaxBytes(n int64) WebhookOption {
	return func(c *webhookConfig) {
		if n > 0 {
			c.maxBytes = n
		}
	}
}

// VerifyWebhook validates the Todoist webhook signature in header
// (X-Todoist-Hmac-SHA256 = base64(HMAC-SHA256(payload, clientSecret))) using
// constant-time comparison. It returns [ErrInvalidSignature] on any failure.
func VerifyWebhook(payload []byte, header http.Header, clientSecret Secret, opts ...WebhookOption) error {
	if clientSecret.IsZero() {
		return fmt.Errorf("%w: empty secret", ErrInvalidSignature)
	}
	if header == nil {
		return fmt.Errorf("%w: missing header", ErrInvalidSignature)
	}

	cfg := webhookConfig{
		headerName: DefaultWebhookHeader,
		maxBytes:   DefaultMaxWebhookBytes,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	rawSig := strings.TrimSpace(header.Get(cfg.headerName))
	if rawSig == "" {
		return fmt.Errorf("%w: missing signature header", ErrInvalidSignature)
	}
	provided, err := base64.StdEncoding.DecodeString(rawSig)
	if err != nil || len(provided) != sha256.Size {
		return fmt.Errorf("%w: malformed base64 signature", ErrInvalidSignature)
	}

	expected := computeWebhookMAC(payload, clientSecret)
	if !hmac.Equal(provided, expected) {
		return ErrInvalidSignature
	}
	return nil
}

// ParseWebhook verifies payload using [VerifyWebhook], decodes the JSON
// payload into a [WebhookEvent], and populates DeliveryID from
// X-Todoist-Delivery-ID.
func ParseWebhook(payload []byte, header http.Header, clientSecret Secret, opts ...WebhookOption) (WebhookEvent, error) {
	if err := VerifyWebhook(payload, header, clientSecret, opts...); err != nil {
		return WebhookEvent{}, err
	}
	var ev WebhookEvent
	if err := decodeJSON(bytes.NewReader(payload), &ev); err != nil {
		return WebhookEvent{}, fmt.Errorf("todoist: decode webhook event: %w", err)
	}
	ev.DeliveryID = strings.TrimSpace(header.Get(WebhookDeliveryIDHeader))
	return ev, nil
}

// ReadAndParseWebhook reads up to the configured byte limit (default 1 MiB)
// from r, verifies the Todoist HMAC-SHA256 signature, and returns the decoded
// [WebhookEvent] with DeliveryID populated. It returns
// [ErrWebhookPayloadTooLarge] if r exceeds the limit.
//
// Remember to respond with HTTP 200 OK in your HTTP handler so Todoist marks
// the delivery as successful.
func ReadAndParseWebhook(r io.Reader, header http.Header, clientSecret Secret, opts ...WebhookOption) (WebhookEvent, error) {
	if r == nil {
		return WebhookEvent{}, errors.New("todoist: webhook body reader must not be nil")
	}
	cfg := webhookConfig{
		headerName: DefaultWebhookHeader,
		maxBytes:   DefaultMaxWebhookBytes,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	payload, err := io.ReadAll(io.LimitReader(r, cfg.maxBytes+1))
	if err != nil {
		return WebhookEvent{}, fmt.Errorf("todoist: read webhook body: %w", err)
	}
	if int64(len(payload)) > cfg.maxBytes {
		return WebhookEvent{}, ErrWebhookPayloadTooLarge
	}
	return ParseWebhook(payload, header, clientSecret, opts...)
}

// computeWebhookMAC computes the raw HMAC-SHA256 digest of payload using
// clientSecret.
func computeWebhookMAC(payload []byte, clientSecret Secret) []byte {
	mac := hmac.New(sha256.New, []byte(clientSecret.Reveal()))
	_, _ = mac.Write(payload)
	return mac.Sum(nil)
}
