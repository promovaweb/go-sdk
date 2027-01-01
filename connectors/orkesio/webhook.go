package orkesio

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Standard Webhooks header names delivered by Orkesio.
const (
	// WebhookIDHeader carries the unique event ID (same across retries).
	WebhookIDHeader = "Webhook-Id"
	// WebhookTimestampHeader carries the Unix timestamp in seconds when the
	// delivery was signed.
	WebhookTimestampHeader = "Webhook-Timestamp"
	// WebhookSignatureHeader carries one or more space-separated "v1,<base64>"
	// HMAC-SHA256 signatures.
	WebhookSignatureHeader = "Webhook-Signature"
)

// webhookSecretPrefix is the Standard Webhooks prefix stripped before base64
// decoding the HMAC key.
const webhookSecretPrefix = "whsec_"

// DefaultWebhookTolerance is the default maximum age or future skew allowed for
// webhook timestamps (5 minutes, per Standard Webhooks and Orkesio docs).
const DefaultWebhookTolerance = 5 * time.Minute

// ErrInvalidSignature is returned by [VerifyWebhook] and [ParseWebhook] when
// any required Standard Webhooks header is missing or malformed, the timestamp
// falls outside the allowed tolerance, or none of the v1 signatures match.
var ErrInvalidSignature = errors.New("orkesio: invalid webhook signature")

// EventType identifies an Orkesio webhook or SSE event type. Unknown values
// returned by future API versions are preserved without error.
type EventType string

// The 26 event types defined in the Orkesio API 3.1.8 specification.
const (
	// EventMessageReceived fires when a contact sends a message.
	EventMessageReceived EventType = "message.received"
	// EventMessageSent fires when an inbox message is sent (API, phone, web, campaign).
	EventMessageSent EventType = "message.sent"
	// EventMessageStatus fires when an outgoing message is delivered, read, played, or failed.
	EventMessageStatus EventType = "message.status"
	// EventMessageFailed fires when an outgoing message fails to send.
	EventMessageFailed EventType = "message.failed"
	// EventGroupReceipts fires in 60s batches for group delivery and read receipts.
	EventGroupReceipts EventType = "group.receipts"
	// EventMessageUpdated fires when a message is edited, deleted, pinned, transcribed, or has media ready.
	EventMessageUpdated EventType = "message.updated"
	// EventMessageReaction fires when someone reacts to or removes a reaction on a message.
	EventMessageReaction EventType = "message.reaction"
	// EventChatUpdated fires when chat metadata changes.
	EventChatUpdated EventType = "chat.updated"
	// EventChatDeleted fires when a chat is deleted on the device.
	EventChatDeleted EventType = "chat.deleted"
	// EventChatPresence fires when a contact's online/typing/recording state changes.
	EventChatPresence EventType = "chat.presence"
	// EventLeadUpdated fires when a CRM lead changes outside a message event.
	EventLeadUpdated EventType = "lead.updated"
	// EventContactUpdated fires when an address-book contact changes.
	EventContactUpdated EventType = "contact.updated"
	// EventLabelUpdated fires when a WhatsApp Business label is created, updated, or deleted.
	EventLabelUpdated EventType = "label.updated"
	// EventGroupUpdated fires when group metadata changes.
	EventGroupUpdated EventType = "group.updated"
	// EventGroupParticipants fires when group participants join, leave, or change role.
	EventGroupParticipants EventType = "group.participants"
	// EventGroupJoined fires when the inbox joins a group.
	EventGroupJoined EventType = "group.joined"
	// EventCallUpdated fires when a voice or video call changes state.
	EventCallUpdated EventType = "call.updated"
	// EventCallLog fires when a call log entry is recorded.
	EventCallLog EventType = "call.log"
	// EventInboxStatus fires when the inbox WhatsApp connection state changes.
	EventInboxStatus EventType = "inbox.status"
	// EventHistoryBatch fires with a batch of historical messages during initial sync.
	EventHistoryBatch EventType = "history.batch"
	// EventHistoryCompleted fires when initial history synchronization finishes.
	EventHistoryCompleted EventType = "history.completed"
	// EventStatusPostReceived fires when a contact publishes a WhatsApp Status (opt-in).
	EventStatusPostReceived EventType = "status_post.received"
	// EventNewsletterMessage fires when a newsletter post arrives (opt-in).
	EventNewsletterMessage EventType = "newsletter.message"
	// EventNewsletterUpdated fires when newsletter live view/reaction counts change (opt-in).
	EventNewsletterUpdated EventType = "newsletter.updated"
	// EventCampaignUpdated fires when a campaign status changes.
	EventCampaignUpdated EventType = "campaign.updated"
	// EventInboxGroup fires when inbox group membership changes.
	EventInboxGroup EventType = "inbox.group"
)

// EventInbox identifies the inbox that emitted an [Event].
type EventInbox struct {
	// ID is the opaque inbox identifier.
	ID string `json:"id"`
	// Name is the inbox display name.
	Name string `json:"name,omitempty"`
	// Phone is the connected phone number, when available.
	Phone string `json:"phone,omitempty"`
	// Channel is the channel type (for example, "whatsapp_web").
	Channel string `json:"channel,omitempty"`
}

// Event represents a verified webhook or SSE event envelope delivered by the
// Orkesio API. For unknown future event types, [Event.Data] preserves the raw
// JSON payload without failing to decode.
type Event struct {
	// ID is the unique event identifier (for example, "evt_01JAB3K9...").
	ID string `json:"id"`
	// Type is the event type name (for example, "message.received").
	Type EventType `json:"type"`
	// CreatedAt is the UTC timestamp when the event occurred.
	CreatedAt time.Time `json:"created_at"`
	// Inbox identifies the inbox that produced the event.
	Inbox EventInbox `json:"inbox"`
	// Data holds the raw JSON object associated with the event.
	Data json.RawMessage `json:"data"`
}

// DecodeData unmarshals [Event.Data] into dst.
func (e Event) DecodeData(dst any) error {
	if len(bytes.TrimSpace(e.Data)) == 0 {
		return errors.New("orkesio: event data is empty")
	}
	return decodeJSON(bytes.NewReader(e.Data), dst)
}

// MessageEventData is the payload for [EventMessageReceived],
// [EventMessageSent], and [EventMessageReaction].
type MessageEventData struct {
	// Message is the message object.
	Message Message `json:"message"`
	// Chat is the conversation summary.
	Chat *Chat `json:"chat,omitempty"`
	// Lead is the CRM lead for direct chats, when present.
	Lead *Lead `json:"lead,omitempty"`
}

// MessageStatusEventData is the payload for [EventMessageStatus].
type MessageStatusEventData struct {
	// Chat is the conversation reference.
	Chat *Chat `json:"chat,omitempty"`
	// Status is the new delivery status (for example, "delivered", "read", "played", "failed").
	Status string `json:"status"`
	// At is the UTC timestamp when the status changed.
	At *time.Time `json:"at,omitempty"`
	// Messages holds the affected message references.
	Messages []MessageRef `json:"messages,omitempty"`
	// Error describes the failure when Status is "failed".
	Error *MessageError `json:"error,omitempty"`
}

// MessageFailedEventData is the payload for [EventMessageFailed].
type MessageFailedEventData struct {
	// Message is the failed message including its Error field.
	Message Message `json:"message"`
	// Chat is the conversation summary.
	Chat *Chat `json:"chat,omitempty"`
}

// GroupReceiptsEventData is the payload for [EventGroupReceipts].
type GroupReceiptsEventData struct {
	// Chat is the group chat reference.
	Chat *Chat `json:"chat,omitempty"`
	// Message is the message reference.
	Message *MessageRef `json:"message,omitempty"`
	// Receipts lists per-participant delivery/read records.
	Receipts []GroupReceipt `json:"receipts,omitempty"`
}

// MessageUpdatedEventData is the payload for [EventMessageUpdated].
type MessageUpdatedEventData struct {
	// Change describes what changed (for example, "edited", "deleted", "media_ready").
	Change string `json:"change"`
	// Message is the updated message.
	Message Message `json:"message"`
	// Chat is the conversation summary.
	Chat *Chat `json:"chat,omitempty"`
}

// ChatUpdatedEventData is the payload for [EventChatUpdated].
type ChatUpdatedEventData struct {
	// Chat is the updated conversation state.
	Chat Chat `json:"chat"`
	// Changes lists the field names that changed.
	Changes []string `json:"changes,omitempty"`
}

// ChatDeletedEventData is the payload for [EventChatDeleted].
type ChatDeletedEventData struct {
	// Chat identifies the deleted conversation.
	Chat Chat `json:"chat"`
}

// ChatPresenceEventData is the payload for [EventChatPresence].
type ChatPresenceEventData struct {
	// Chat identifies the conversation.
	Chat *Chat `json:"chat,omitempty"`
	// State is the presence state (for example, "composing", "recording", "available", "unavailable").
	State string `json:"state"`
	// Participant identifies the group participant, when applicable.
	Participant string `json:"participant,omitempty"`
	// LastSeenAt is the last-seen timestamp when offline and visible.
	LastSeenAt *time.Time `json:"last_seen_at,omitempty"`
}

// LeadUpdatedEventData is the payload for [EventLeadUpdated].
type LeadUpdatedEventData struct {
	// Lead is the updated CRM lead.
	Lead Lead `json:"lead"`
}

// ContactUpdatedEventData is the payload for [EventContactUpdated].
type ContactUpdatedEventData struct {
	// Contact is the updated contact.
	Contact Contact `json:"contact"`
}

// LabelUpdatedEventData is the payload for [EventLabelUpdated].
type LabelUpdatedEventData struct {
	// Action is the label mutation ("created", "updated", "deleted").
	Action string `json:"action"`
	// ID is the label identifier.
	ID string `json:"id"`
	// Name is the label name, omitted on delete.
	Name string `json:"name,omitempty"`
	// Color is the WhatsApp Business palette color index, omitted on delete.
	Color *int `json:"color,omitempty"`
}

// GroupUpdatedEventData is the payload for [EventGroupUpdated].
type GroupUpdatedEventData struct {
	// Group is the updated group.
	Group Group `json:"group"`
	// Changes lists the changed fields, when provided.
	Changes []string `json:"changes,omitempty"`
}

// GroupParticipantsEventData is the payload for [EventGroupParticipants].
type GroupParticipantsEventData struct {
	// Group is the group reference.
	Group *Group `json:"group,omitempty"`
	// Action is the participant action (for example, "add", "remove", "promote", "demote").
	Action string `json:"action,omitempty"`
	// Participants lists the affected participants.
	Participants []Participant `json:"participants,omitempty"`
	// By identifies who performed the action, when known.
	By *Participant `json:"by,omitempty"`
	// At is the UTC timestamp when the participant change occurred.
	At *time.Time `json:"at,omitempty"`
}

// GroupJoinedEventData is the payload for [EventGroupJoined].
type GroupJoinedEventData struct {
	// Group is the joined group.
	Group Group `json:"group"`
	// Reason explains how the inbox joined the group.
	Reason string `json:"reason,omitempty"`
}

// CallEventData is the payload for [EventCallUpdated] and [EventCallLog].
type CallEventData struct {
	// ID is the call identifier.
	ID string `json:"id"`
	// Chat is the associated chat reference.
	Chat *Chat `json:"chat,omitempty"`
	// Author identifies the caller.
	Author *Author `json:"author,omitempty"`
	// Direction is "in" or "out".
	Direction string `json:"direction,omitempty"`
	// Status is the call status.
	Status string `json:"status,omitempty"`
	// Video reports whether it is a video call, when known.
	Video *bool `json:"video,omitempty"`
	// DurationSeconds is the call duration in seconds when ended.
	DurationSeconds *int `json:"duration_seconds,omitempty"`
	// At is the UTC timestamp of the call event.
	At *time.Time `json:"at,omitempty"`
}

// InboxStatusEventData is the payload for [EventInboxStatus].
type InboxStatusEventData struct {
	// Status is the connection state (for example, "connecting", "connected", "disconnected").
	Status string `json:"status"`
	// QRCode holds the QR code payload when waiting for scan.
	QRCode string `json:"qr_code,omitempty"`
	// PairCode holds the pairing code when connecting by phone number.
	PairCode string `json:"pair_code,omitempty"`
	// Reason explains a disconnect or logout.
	Reason string `json:"reason,omitempty"`
	// BannedUntil indicates a temporary ban end time, when reported.
	BannedUntil *time.Time `json:"banned_until,omitempty"`
}

// HistoryBatchEventData is the payload for [EventHistoryBatch].
type HistoryBatchEventData struct {
	// Messages holds the historical messages in this batch.
	Messages []Message `json:"messages,omitempty"`
	// Chats holds historical chats in this batch, when present.
	Chats []Chat `json:"chats,omitempty"`
	// Progress reports sync progress percentage, when present.
	Progress *int `json:"progress,omitempty"`
}

// HistoryCompletedEventData is the payload for [EventHistoryCompleted].
type HistoryCompletedEventData struct {
	// CompletedAt is the UTC timestamp when history sync finished.
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	// TotalMessages is the count of synced messages, when reported.
	TotalMessages *int `json:"total_messages,omitempty"`
}

// StatusPostReceivedEventData is the payload for [EventStatusPostReceived].
type StatusPostReceivedEventData struct {
	// Message is the Status post message.
	Message Message `json:"message"`
}

// NewsletterMessageEventData is the payload for [EventNewsletterMessage].
type NewsletterMessageEventData struct {
	// Message is the newsletter post message.
	Message Message `json:"message"`
	// NewsletterID is the newsletter identifier, when present.
	NewsletterID string `json:"newsletter_id,omitempty"`
}

// NewsletterUpdatedEventData is the payload for [EventNewsletterUpdated].
type NewsletterUpdatedEventData struct {
	// NewsletterID is the newsletter identifier.
	NewsletterID string `json:"newsletter_id"`
	// Posts holds updated post reaction/view counters.
	Posts []NewsletterPost `json:"posts,omitempty"`
}

// CampaignUpdatedEventData is the payload for [EventCampaignUpdated].
type CampaignUpdatedEventData struct {
	// Campaign is the updated campaign.
	Campaign Campaign `json:"campaign"`
}

// InboxGroupEventData is the payload for [EventInboxGroup].
type InboxGroupEventData struct {
	// Action is the group membership change.
	Action string `json:"action,omitempty"`
	// Group is the updated inbox group state.
	Group *InboxGroup `json:"group,omitempty"`
}

// webhookConfig holds optional settings for [VerifyWebhook] and [ParseWebhook].
type webhookConfig struct {
	// tolerance is the maximum allowed clock skew or replay window.
	tolerance time.Duration
	// now supplies the current time for timestamp validation.
	now func() time.Time
}

// WebhookOption configures [VerifyWebhook] and [ParseWebhook].
type WebhookOption func(*webhookConfig)

// WithWebhookTolerance overrides the default 5-minute replay tolerance. A
// non-positive duration keeps [DefaultWebhookTolerance], so an unset
// configuration value never disables replay protection.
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

// VerifyWebhook validates an Orkesio Standard Webhooks delivery using
// constant-time HMAC-SHA256 verification over
// "<Webhook-Id>.<Webhook-Timestamp>.<payload>" with the base64-decoded secret
// key (stripping any "whsec_" prefix) and enforces timestamp replay tolerance.
// Multiple space-separated "v1,<base64>" signatures in Webhook-Signature are
// accepted for key rotation. It returns [ErrInvalidSignature] on any failure.
func VerifyWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) error {
	if secret.IsZero() {
		return fmt.Errorf("%w: empty secret", ErrInvalidSignature)
	}
	if header == nil {
		return fmt.Errorf("%w: missing header", ErrInvalidSignature)
	}

	cfg := webhookConfig{
		tolerance: DefaultWebhookTolerance,
		now:       time.Now,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	webhookID := strings.TrimSpace(header.Get(WebhookIDHeader))
	if webhookID == "" {
		return fmt.Errorf("%w: missing %s header", ErrInvalidSignature, WebhookIDHeader)
	}

	rawTS := strings.TrimSpace(header.Get(WebhookTimestampHeader))
	if rawTS == "" {
		return fmt.Errorf("%w: missing %s header", ErrInvalidSignature, WebhookTimestampHeader)
	}
	sec, err := strconv.ParseInt(rawTS, 10, 64)
	if err != nil || sec < 0 {
		return fmt.Errorf("%w: invalid %s header", ErrInvalidSignature, WebhookTimestampHeader)
	}
	ts := time.Unix(sec, 0)
	if cfg.now().Sub(ts).Abs() > cfg.tolerance {
		return fmt.Errorf("%w: timestamp outside tolerance", ErrInvalidSignature)
	}

	rawSig := strings.TrimSpace(header.Get(WebhookSignatureHeader))
	if rawSig == "" {
		return fmt.Errorf("%w: missing %s header", ErrInvalidSignature, WebhookSignatureHeader)
	}

	key, err := decodeWebhookSecret(secret)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidSignature, err)
	}

	sigs := parseStandardWebhookSignatures(rawSig)
	if len(sigs) == 0 {
		return fmt.Errorf("%w: no valid v1 signatures", ErrInvalidSignature)
	}

	expected := computeStandardWebhookMAC(webhookID, rawTS, payload, key)
	for _, candidate := range sigs {
		if hmac.Equal(candidate, expected) {
			return nil
		}
	}
	return ErrInvalidSignature
}

// ParseWebhook verifies the Standard Webhooks signature using [VerifyWebhook]
// and decodes payload into an [Event]. Unknown event types are preserved with
// their raw JSON in [Event.Data].
func ParseWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) (Event, error) {
	if err := VerifyWebhook(payload, header, secret, opts...); err != nil {
		return Event{}, err
	}
	var ev Event
	if err := decodeJSON(bytes.NewReader(payload), &ev); err != nil {
		return Event{}, fmt.Errorf("orkesio: decode webhook event: %w", err)
	}
	return ev, nil
}

// decodeWebhookSecret strips the optional "whsec_" prefix and base64-decodes
// the raw HMAC key bytes.
func decodeWebhookSecret(secret Secret) ([]byte, error) {
	raw := strings.TrimPrefix(strings.TrimSpace(secret.Reveal()), webhookSecretPrefix)
	if raw == "" {
		return nil, errors.New("empty decoded secret")
	}
	key, err := base64.StdEncoding.DecodeString(raw)
	if err != nil || len(key) == 0 {
		return nil, errors.New("invalid base64 webhook secret")
	}
	return key, nil
}

// computeStandardWebhookMAC computes the raw HMAC-SHA256 digest of
// "<webhookID>.<timestamp>.<payload>".
func computeStandardWebhookMAC(webhookID, timestamp string, payload, key []byte) []byte {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(webhookID))
	_, _ = mac.Write([]byte("."))
	_, _ = mac.Write([]byte(timestamp))
	_, _ = mac.Write([]byte("."))
	_, _ = mac.Write(payload)
	return mac.Sum(nil)
}

// parseStandardWebhookSignatures parses space-separated "v1,<base64>" entries
// from a Standard Webhooks Webhook-Signature header. Non-v1 versions are
// ignored so future signature versions do not break verification.
func parseStandardWebhookSignatures(raw string) [][]byte {
	var sigs [][]byte
	for part := range strings.FieldsSeq(raw) {
		b64, ok := strings.CutPrefix(part, "v1,")
		if !ok || b64 == "" {
			continue
		}
		decoded, err := base64.StdEncoding.DecodeString(b64)
		if err != nil || len(decoded) != sha256.Size {
			continue
		}
		sigs = append(sigs, decoded)
	}
	return sigs
}
