package mautic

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
	"sort"
	"strings"
)

// DefaultWebhookHeader is the HTTP header carrying the Mautic webhook
// HMAC-SHA256 signature encoded in standard base64 (without any prefix).
const DefaultWebhookHeader = "Webhook-Signature"

// DefaultMaxWebhookBytes is the default maximum webhook body size (1 MiB)
// enforced by [VerifyWebhook], [ParseWebhook], and [ReadWebhook].
const DefaultMaxWebhookBytes int64 = 1 << 20

// ErrInvalidSignature is returned by [VerifyWebhook], [ParseWebhook], and
// [ReadWebhook] when the signature header is missing, malformed, or does not
// match the payload HMAC.
var ErrInvalidSignature = errors.New("mautic: invalid webhook signature")

// WebhookEventType identifies a Mautic webhook event key in a delivered payload.
type WebhookEventType string

// Documented Mautic webhook event types. Unknown event types from plugins or
// newer Mautic versions are preserved verbatim in [WebhookPayload.Events].
const (
	// WebhookEventLeadPostSaveNew fires when a new contact is created.
	WebhookEventLeadPostSaveNew WebhookEventType = "mautic.lead_post_save_new"
	// WebhookEventLeadPostSaveUpdate fires when an existing contact is updated.
	WebhookEventLeadPostSaveUpdate WebhookEventType = "mautic.lead_post_save_update"
	// WebhookEventLeadPointsChange fires when a contact's points change.
	WebhookEventLeadPointsChange WebhookEventType = "mautic.lead_points_change"
	// WebhookEventLeadPostDelete fires when a contact is deleted.
	WebhookEventLeadPostDelete WebhookEventType = "mautic.lead_post_delete"
	// WebhookEventLeadChannelSubscriptionChanged fires when a contact's DNC/channel subscription changes.
	WebhookEventLeadChannelSubscriptionChanged WebhookEventType = "mautic.lead_channel_subscription_changed"
	// WebhookEventLeadCompanyChange fires when a contact's company association changes.
	WebhookEventLeadCompanyChange WebhookEventType = "mautic.lead_company_change"
	// WebhookEventCompanyPostSave fires when a company is created or updated.
	WebhookEventCompanyPostSave WebhookEventType = "mautic.company_post_save"
	// WebhookEventCompanySoftDelete fires when a company is soft-deleted.
	WebhookEventCompanySoftDelete WebhookEventType = "mautic.company_soft_delete"
	// WebhookEventCompanyPostDelete fires when a company is permanently deleted.
	WebhookEventCompanyPostDelete WebhookEventType = "mautic.company_post_delete"
	// WebhookEventEmailOnSend fires when an email is sent to a contact.
	WebhookEventEmailOnSend WebhookEventType = "mautic.email_on_send"
	// WebhookEventEmailOnOpen fires when an email is opened by a contact.
	WebhookEventEmailOnOpen WebhookEventType = "mautic.email_on_open"
	// WebhookEventFormOnSubmit fires when a form is submitted.
	WebhookEventFormOnSubmit WebhookEventType = "mautic.form_on_submit"
	// WebhookEventPageOnHit fires when a landing page receives a hit.
	WebhookEventPageOnHit WebhookEventType = "mautic.page_on_hit"
	// WebhookEventSMSOnSend fires when an SMS is sent to a contact.
	WebhookEventSMSOnSend WebhookEventType = "mautic.sms_on_send"
)

// WebhookEvent represents a single event occurrence extracted from a Mautic
// webhook delivery.
type WebhookEvent struct {
	// Type is the Mautic event type key (for example, "mautic.lead_post_save_new").
	Type WebhookEventType
	// Payload is the raw JSON object for this event occurrence.
	Payload json.RawMessage
}

// WebhookPayload models a verified Mautic webhook delivery, which may contain
// multiple event types and multiple occurrences per event type (especially in
// queued delivery mode).
//
// Security note: Mautic signs only the raw HTTP body in Webhook-Signature and
// does not sign a separate timestamp header. Replay protection (such as
// deduplicating delivered event payloads or enforcing timestamp freshness) must
// be implemented by the receiver.
type WebhookPayload struct {
	// Timestamp is the top-level ISO 8601 timestamp included by Mautic, if present.
	Timestamp Timestamp
	// Events maps each Mautic event type key to its list of raw event payloads.
	Events map[WebhookEventType][]json.RawMessage
}

// AllEvents flattens [WebhookPayload.Events] into a deterministic slice sorted
// by event type name, preserving the original array order within each type.
func (p WebhookPayload) AllEvents() []WebhookEvent {
	if len(p.Events) == 0 {
		return nil
	}
	keys := make([]string, 0, len(p.Events))
	for k := range p.Events {
		keys = append(keys, string(k))
	}
	sort.Strings(keys)
	var out []WebhookEvent
	for _, k := range keys {
		et := WebhookEventType(k)
		for _, raw := range p.Events[et] {
			out = append(out, WebhookEvent{Type: et, Payload: raw})
		}
	}
	return out
}

// webhookConfig holds optional settings for [VerifyWebhook], [ParseWebhook],
// and [ReadWebhook].
type webhookConfig struct {
	// headerName is the HTTP header containing the base64 HMAC-SHA256 signature.
	headerName string
	// maxBytes limits the maximum accepted payload size.
	maxBytes int64
}

// WebhookOption configures [VerifyWebhook], [ParseWebhook], and [ReadWebhook].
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

// WithWebhookMaxBytes overrides the maximum accepted webhook body size
// (default [DefaultMaxWebhookBytes]). Non-positive values keep the default.
func WithWebhookMaxBytes(n int64) WebhookOption {
	return func(c *webhookConfig) {
		if n > 0 {
			c.maxBytes = n
		}
	}
}

// applyWebhookOptions builds a webhookConfig with defaults applied.
func applyWebhookOptions(opts []WebhookOption) webhookConfig {
	cfg := webhookConfig{
		headerName: DefaultWebhookHeader,
		maxBytes:   DefaultMaxWebhookBytes,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return cfg
}

// VerifyWebhook validates the Mautic base64-encoded HMAC-SHA256 signature in
// Webhook-Signature using constant-time comparison and enforces the configured
// payload byte limit.
//
// Because Mautic does not include a signed timestamp header, VerifyWebhook
// cannot reject replayed deliveries on its own; receivers should implement
// replay protection at the application layer.
func VerifyWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) error {
	cfg := applyWebhookOptions(opts)
	if int64(len(payload)) > cfg.maxBytes {
		return ErrResponseTooLarge
	}
	if secret.IsZero() {
		return fmt.Errorf("%w: empty secret", ErrInvalidSignature)
	}
	if header == nil {
		return fmt.Errorf("%w: missing header", ErrInvalidSignature)
	}

	rawSig := strings.TrimSpace(header.Get(cfg.headerName))
	if rawSig == "" {
		return fmt.Errorf("%w: missing signature header", ErrInvalidSignature)
	}
	decodedSig, err := base64.StdEncoding.DecodeString(rawSig)
	if err != nil || len(decodedSig) != sha256.Size {
		return fmt.Errorf("%w: malformed base64 signature", ErrInvalidSignature)
	}

	mac := hmac.New(sha256.New, []byte(secret.Reveal()))
	_, _ = mac.Write(payload)
	expected := mac.Sum(nil)

	if !hmac.Equal(decodedSig, expected) {
		return ErrInvalidSignature
	}
	return nil
}

// ParseWebhook verifies the webhook signature with [VerifyWebhook] and decodes
// payload into a multi-event [WebhookPayload].
func ParseWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) (WebhookPayload, error) {
	if err := VerifyWebhook(payload, header, secret, opts...); err != nil {
		return WebhookPayload{}, err
	}
	var raw map[string]json.RawMessage
	if err := decodeJSON(bytes.NewReader(payload), &raw); err != nil {
		return WebhookPayload{}, fmt.Errorf("mautic: decode webhook payload: %w", err)
	}

	var out WebhookPayload
	for k, v := range raw {
		if k == "timestamp" {
			if err := json.Unmarshal(v, &out.Timestamp); err != nil {
				return WebhookPayload{}, fmt.Errorf("mautic: decode webhook timestamp: %w", err)
			}
			continue
		}
		var list ListMap[json.RawMessage]
		if err := json.Unmarshal(v, &list); err != nil {
			return WebhookPayload{}, fmt.Errorf("mautic: decode webhook events for %q: %w", k, err)
		}
		if out.Events == nil {
			out.Events = make(map[WebhookEventType][]json.RawMessage)
		}
		out.Events[WebhookEventType(k)] = []json.RawMessage(list)
	}
	return out, nil
}

// ReadWebhook reads the webhook body from r up to the configured byte limit,
// verifies its signature, and decodes it into a [WebhookPayload].
func ReadWebhook(r io.Reader, header http.Header, secret Secret, opts ...WebhookOption) (WebhookPayload, error) {
	if r == nil {
		return WebhookPayload{}, errors.New("mautic: webhook body reader must not be nil")
	}
	cfg := applyWebhookOptions(opts)
	payload, err := readLimitedBody(r, cfg.maxBytes)
	if err != nil {
		return WebhookPayload{}, err
	}
	return ParseWebhook(payload, header, secret, opts...)
}
