package chatwoot

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Default Chatwoot webhook header names and safety limits.
const (
	// DefaultWebhookSignatureHeader carries the HMAC-SHA256 signature in the
	// format "sha256=<hex>".
	DefaultWebhookSignatureHeader = "X-Chatwoot-Signature"
	// DefaultWebhookTimestampHeader carries the Unix timestamp in seconds when
	// Chatwoot signed the delivery.
	DefaultWebhookTimestampHeader = "X-Chatwoot-Timestamp"
	// DefaultWebhookDeliveryHeader carries the unique delivery identifier when
	// present.
	DefaultWebhookDeliveryHeader = "X-Chatwoot-Delivery"
	// DefaultWebhookTolerance is the default maximum age or future skew allowed
	// for webhook timestamps.
	DefaultWebhookTolerance = 5 * time.Minute
	// DefaultMaxWebhookBytes is the default maximum webhook payload size (1 MiB).
	DefaultMaxWebhookBytes int64 = 1 << 20
)

// Webhook verification sentinel errors.
var (
	// ErrInvalidSignature is returned when a webhook signature or timestamp is
	// missing, malformed, outside the replay window, or does not match the HMAC.
	ErrInvalidSignature = errors.New("chatwoot: invalid webhook signature")
	// ErrWebhookPayloadTooLarge is returned when a webhook payload exceeds the
	// configured byte limit.
	ErrWebhookPayloadTooLarge = errors.New("chatwoot: webhook payload too large")
)

// WebhookEventType identifies one of the webhook event types emitted by
// Chatwoot. Unknown event types from newer Chatwoot versions are preserved.
type WebhookEventType string

// Official Chatwoot webhook event types (Webhook::ALLOWED_WEBHOOK_EVENTS).
const (
	// WebhookEventConversationCreated is emitted when a conversation is created.
	WebhookEventConversationCreated WebhookEventType = "conversation_created"
	// WebhookEventConversationStatusChanged is emitted when conversation status changes.
	WebhookEventConversationStatusChanged WebhookEventType = "conversation_status_changed"
	// WebhookEventConversationUpdated is emitted when a conversation is updated.
	WebhookEventConversationUpdated WebhookEventType = "conversation_updated"
	// WebhookEventConversationTypingOn is emitted when typing starts.
	WebhookEventConversationTypingOn WebhookEventType = "conversation_typing_on"
	// WebhookEventConversationTypingOff is emitted when typing stops.
	WebhookEventConversationTypingOff WebhookEventType = "conversation_typing_off"
	// WebhookEventContactCreated is emitted when a contact is created.
	WebhookEventContactCreated WebhookEventType = "contact_created"
	// WebhookEventContactUpdated is emitted when a contact is updated.
	WebhookEventContactUpdated WebhookEventType = "contact_updated"
	// WebhookEventMessageCreated is emitted when a message is created.
	WebhookEventMessageCreated WebhookEventType = "message_created"
	// WebhookEventMessageUpdated is emitted when a message is updated.
	WebhookEventMessageUpdated WebhookEventType = "message_updated"
	// WebhookEventWebwidgetTriggered is emitted when a web widget is opened.
	WebhookEventWebwidgetTriggered WebhookEventType = "webwidget_triggered"
	// WebhookEventInboxCreated is emitted when an inbox is created.
	WebhookEventInboxCreated WebhookEventType = "inbox_created"
	// WebhookEventInboxUpdated is emitted when an inbox is updated.
	WebhookEventInboxUpdated WebhookEventType = "inbox_updated"
	// WebhookEventArticleCreated is emitted when a help center article is created.
	WebhookEventArticleCreated WebhookEventType = "article_created"
	// WebhookEventArticleUpdated is emitted when a help center article is updated.
	WebhookEventArticleUpdated WebhookEventType = "article_updated"
	// WebhookEventArticleDeleted is emitted when a help center article is deleted.
	WebhookEventArticleDeleted WebhookEventType = "article_deleted"
)

// WebhookEvent represents a verified Chatwoot webhook delivery. Common top-level
// fields are decoded alongside the original Raw JSON payload so event-specific
// attributes remain accessible.
type WebhookEvent struct {
	// Event is the Chatwoot webhook event name (for example, "message_created").
	Event WebhookEventType `json:"event"`
	// DeliveryID is extracted from the X-Chatwoot-Delivery header when present.
	DeliveryID string `json:"-"`
	// ID is the top-level resource identifier when present (for example, message ID).
	ID int64 `json:"id,omitempty"`
	// Content is the message text for message_* events.
	Content string `json:"content,omitempty"`
	// MessageType is the message direction for message_* events (tolerates int or string).
	MessageType MessageType `json:"message_type,omitempty"`
	// Private reports whether a message is a private internal note.
	Private bool `json:"private,omitempty"`
	// CreatedAt is the event or resource creation time when present.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// Account holds the raw account object included in the event payload.
	Account json.RawMessage `json:"account,omitempty"`
	// Conversation holds the raw conversation object included in the event payload.
	Conversation json.RawMessage `json:"conversation,omitempty"`
	// Inbox holds the raw inbox object included in the event payload.
	Inbox json.RawMessage `json:"inbox,omitempty"`
	// Sender holds the raw sender object included in the event payload.
	Sender json.RawMessage `json:"sender,omitempty"`
	// Raw holds a copy of the full verified JSON payload.
	Raw json.RawMessage `json:"-"`
}

// webhookConfig holds optional settings for webhook verification and parsing.
type webhookConfig struct {
	// tolerance is the maximum allowed clock skew or replay window.
	tolerance time.Duration
	// now supplies the current time for timestamp validation.
	now func() time.Time
	// signatureHeader is the HTTP header carrying the HMAC signature.
	signatureHeader string
	// timestampHeader is the HTTP header carrying the Unix timestamp.
	timestampHeader string
	// deliveryHeader is the HTTP header carrying the delivery identifier.
	deliveryHeader string
	// maxBytes caps the maximum accepted webhook payload size.
	maxBytes int64
}

// WebhookOption configures [VerifyWebhook], [ParseWebhook], and
// [ReadAndParseWebhook].
type WebhookOption func(*webhookConfig)

// WithWebhookTolerance overrides the default 5-minute replay tolerance. A
// non-positive duration keeps [DefaultWebhookTolerance].
func WithWebhookTolerance(d time.Duration) WebhookOption {
	return func(c *webhookConfig) {
		if d > 0 {
			c.tolerance = d
		}
	}
}

// WithWebhookClock injects a clock function used to validate webhook
// timestamps.
func WithWebhookClock(now func() time.Time) WebhookOption {
	return func(c *webhookConfig) {
		if now != nil {
			c.now = now
		}
	}
}

// WithWebhookMaxBytes overrides the maximum webhook body size in bytes. A
// non-positive value keeps [DefaultMaxWebhookBytes].
func WithWebhookMaxBytes(n int64) WebhookOption {
	return func(c *webhookConfig) {
		if n > 0 {
			c.maxBytes = n
		}
	}
}

// WithWebhookHeaders overrides the signature and timestamp header names
// inspected during verification. Empty names keep their defaults.
func WithWebhookHeaders(signatureHeader, timestampHeader string) WebhookOption {
	return func(c *webhookConfig) {
		if strings.TrimSpace(signatureHeader) != "" {
			c.signatureHeader = signatureHeader
		}
		if strings.TrimSpace(timestampHeader) != "" {
			c.timestampHeader = timestampHeader
		}
	}
}

// defaultWebhookConfig builds a [webhookConfig] with defaults and applies opts.
func defaultWebhookConfig(opts []WebhookOption) webhookConfig {
	cfg := webhookConfig{
		tolerance:       DefaultWebhookTolerance,
		now:             time.Now,
		signatureHeader: DefaultWebhookSignatureHeader,
		timestampHeader: DefaultWebhookTimestampHeader,
		deliveryHeader:  DefaultWebhookDeliveryHeader,
		maxBytes:        DefaultMaxWebhookBytes,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return cfg
}

// VerifyWebhook validates the Chatwoot HMAC-SHA256 signature over
// "<timestamp>.<raw_body>" using constant-time comparison, enforces timestamp
// replay tolerance, and rejects payloads larger than the configured byte limit.
func VerifyWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) error {
	cfg := defaultWebhookConfig(opts)
	if int64(len(payload)) > cfg.maxBytes {
		return ErrWebhookPayloadTooLarge
	}
	if secret.IsZero() {
		return fmt.Errorf("%w: empty secret", ErrInvalidSignature)
	}
	if header == nil {
		return fmt.Errorf("%w: missing header", ErrInvalidSignature)
	}

	rawSig := strings.TrimSpace(header.Get(cfg.signatureHeader))
	if rawSig == "" {
		return fmt.Errorf("%w: missing signature header", ErrInvalidSignature)
	}
	rawTS := strings.TrimSpace(header.Get(cfg.timestampHeader))
	if rawTS == "" {
		return fmt.Errorf("%w: missing timestamp header", ErrInvalidSignature)
	}

	sec, err := strconv.ParseInt(rawTS, 10, 64)
	if err != nil || sec < 0 {
		return fmt.Errorf("%w: invalid timestamp", ErrInvalidSignature)
	}
	ts := time.Unix(sec, 0)
	if cfg.now().Sub(ts).Abs() > cfg.tolerance {
		return fmt.Errorf("%w: timestamp outside tolerance", ErrInvalidSignature)
	}

	sigHex, ok := strings.CutPrefix(rawSig, "sha256=")
	if !ok || sigHex == "" {
		return fmt.Errorf("%w: signature must start with sha256=", ErrInvalidSignature)
	}
	receivedMAC, err := hex.DecodeString(sigHex)
	if err != nil || len(receivedMAC) != sha256.Size {
		return fmt.Errorf("%w: malformed hex signature", ErrInvalidSignature)
	}

	expectedMAC := computeWebhookMAC(rawTS, payload, secret)
	if !hmac.Equal(receivedMAC, expectedMAC) {
		return ErrInvalidSignature
	}
	return nil
}

// ParseWebhook verifies payload with [VerifyWebhook] and decodes the verified
// JSON body into a [WebhookEvent].
func ParseWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) (WebhookEvent, error) {
	if err := VerifyWebhook(payload, header, secret, opts...); err != nil {
		return WebhookEvent{}, err
	}
	cfg := defaultWebhookConfig(opts)
	var ev WebhookEvent
	if err := decodeJSON(bytes.NewReader(payload), &ev); err != nil {
		return WebhookEvent{}, fmt.Errorf("chatwoot: decode webhook event: %w", err)
	}
	ev.DeliveryID = strings.TrimSpace(header.Get(cfg.deliveryHeader))
	ev.Raw = append(json.RawMessage(nil), payload...)
	return ev, nil
}

// ReadAndParseWebhook reads up to the configured maximum webhook body size
// from r, verifies the signature, and decodes the event. It returns
// [ErrWebhookPayloadTooLarge] if r contains more bytes than allowed.
func ReadAndParseWebhook(r io.Reader, header http.Header, secret Secret, opts ...WebhookOption) (WebhookEvent, error) {
	if r == nil {
		return WebhookEvent{}, errors.New("chatwoot: webhook reader must not be nil")
	}
	cfg := defaultWebhookConfig(opts)
	data, err := io.ReadAll(io.LimitReader(r, cfg.maxBytes+1))
	if err != nil {
		return WebhookEvent{}, fmt.Errorf("chatwoot: read webhook body: %w", err)
	}
	if int64(len(data)) > cfg.maxBytes {
		return WebhookEvent{}, ErrWebhookPayloadTooLarge
	}
	return ParseWebhook(data, header, secret, opts...)
}

// computeWebhookMAC computes the raw HMAC-SHA256 digest of "<timestamp>.<payload>".
func computeWebhookMAC(timestamp string, payload []byte, secret Secret) []byte {
	mac := hmac.New(sha256.New, []byte(secret.Reveal()))
	_, _ = mac.Write([]byte(timestamp))
	_, _ = mac.Write([]byte("."))
	_, _ = mac.Write(payload)
	return mac.Sum(nil)
}
