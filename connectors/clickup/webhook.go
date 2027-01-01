package clickup

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// DefaultWebhookHeader is the HTTP header carrying ClickUp's HMAC-SHA256
// webhook signature encoded as lowercase hexadecimal (without any prefix).
const DefaultWebhookHeader = "X-Signature"

// DefaultMaxWebhookBytes is the default maximum webhook request body size
// accepted by [VerifyWebhook], [ParseWebhook], and [ParseWebhookRequest] (1 MiB).
const DefaultMaxWebhookBytes int64 = 1 << 20

// ErrInvalidSignature is returned by [VerifyWebhook], [ParseWebhook], and
// [ParseWebhookRequest] when the signature header is missing, malformed, or
// does not match the payload HMAC.
var ErrInvalidSignature = errors.New("clickup: invalid webhook signature")

// WebhookEventType identifies a ClickUp webhook event type. Unknown event
// types sent by ClickUp are preserved verbatim.
type WebhookEventType string

// Documented ClickUp webhook event types.
const (
	WebhookEventTaskCreated             WebhookEventType = "taskCreated"
	WebhookEventTaskUpdated             WebhookEventType = "taskUpdated"
	WebhookEventTaskDeleted             WebhookEventType = "taskDeleted"
	WebhookEventTaskPriorityUpdated     WebhookEventType = "taskPriorityUpdated"
	WebhookEventTaskStatusUpdated       WebhookEventType = "taskStatusUpdated"
	WebhookEventTaskAssigneeUpdated     WebhookEventType = "taskAssigneeUpdated"
	WebhookEventTaskDueDateUpdated      WebhookEventType = "taskDueDateUpdated"
	WebhookEventTaskTagUpdated          WebhookEventType = "taskTagUpdated"
	WebhookEventTaskMoved               WebhookEventType = "taskMoved"
	WebhookEventTaskCommentPosted       WebhookEventType = "taskCommentPosted"
	WebhookEventTaskCommentUpdated      WebhookEventType = "taskCommentUpdated"
	WebhookEventTaskTimeEstimateUpdated WebhookEventType = "taskTimeEstimateUpdated"
	WebhookEventTaskTimeTrackedUpdated  WebhookEventType = "taskTimeTrackedUpdated"
	WebhookEventListCreated             WebhookEventType = "listCreated"
	WebhookEventListUpdated             WebhookEventType = "listUpdated"
	WebhookEventListDeleted             WebhookEventType = "listDeleted"
	WebhookEventFolderCreated           WebhookEventType = "folderCreated"
	WebhookEventFolderUpdated           WebhookEventType = "folderUpdated"
	WebhookEventFolderDeleted           WebhookEventType = "folderDeleted"
	WebhookEventSpaceCreated            WebhookEventType = "spaceCreated"
	WebhookEventSpaceUpdated            WebhookEventType = "spaceUpdated"
	WebhookEventSpaceDeleted            WebhookEventType = "spaceDeleted"
	WebhookEventGoalCreated             WebhookEventType = "goalCreated"
	WebhookEventGoalUpdated             WebhookEventType = "goalUpdated"
	WebhookEventGoalDeleted             WebhookEventType = "goalDeleted"
	WebhookEventKeyResultCreated        WebhookEventType = "keyResultCreated"
	WebhookEventKeyResultUpdated        WebhookEventType = "keyResultUpdated"
	WebhookEventKeyResultDeleted        WebhookEventType = "keyResultDeleted"
)

// WebhookHistoryItem represents one change entry in a ClickUp webhook payload.
type WebhookHistoryItem struct {
	// ID is the unique identifier of the history item.
	ID StringID `json:"id,omitempty"`
	// Type is the numeric history item type code.
	Type FlexInt `json:"type,omitempty"`
	// Date is the Unix epoch millisecond timestamp of the change.
	Date EpochMillis `json:"date,omitempty"`
	// Field is the name of the modified field.
	Field string `json:"field,omitempty"`
	// ParentID is the identifier of the parent object, if any.
	ParentID StringID `json:"parent_id,omitempty"`
	// Data holds additional event-specific metadata (free-form per webhook event
	// type; see https://developer.clickup.com/docs/webhooks).
	Data json.RawMessage `json:"data,omitempty"`
	// Source identifies the origin of the change, if provided.
	Source string `json:"source,omitempty"`
	// User is the user who triggered the change, if provided.
	User *User `json:"user,omitempty"`
	// Before holds the previous field value in raw JSON form (free-form per
	// modified field; see https://developer.clickup.com/docs/webhooks).
	Before json.RawMessage `json:"before,omitempty"`
	// After holds the new field value in raw JSON form (free-form per modified
	// field; see https://developer.clickup.com/docs/webhooks).
	After json.RawMessage `json:"after,omitempty"`
}

// WebhookEvent represents a verified webhook event delivered by ClickUp.
// Unknown event types are preserved in Event, and the full original JSON body
// is preserved in RawPayload.
type WebhookEvent struct {
	// Event is the ClickUp webhook event name (for example, "taskUpdated").
	Event WebhookEventType `json:"event"`
	// WebhookID is the identifier of the webhook subscription that delivered
	// this event.
	WebhookID StringID `json:"webhook_id,omitempty"`
	// TaskID is the affected task identifier for task events, if present.
	TaskID StringID `json:"task_id,omitempty"`
	// ListID is the affected list identifier for list events, if present.
	ListID StringID `json:"list_id,omitempty"`
	// FolderID is the affected folder identifier for folder events, if present.
	FolderID StringID `json:"folder_id,omitempty"`
	// SpaceID is the affected space identifier for space events, if present.
	SpaceID StringID `json:"space_id,omitempty"`
	// GoalID is the affected goal identifier for goal events, if present.
	GoalID StringID `json:"goal_id,omitempty"`
	// KeyResultID is the affected key result identifier for key result events.
	KeyResultID StringID `json:"key_result_id,omitempty"`
	// HistoryItems lists the individual field changes included in the event.
	HistoryItems []WebhookHistoryItem `json:"history_items,omitempty"`
	// RawPayload preserves the exact verified JSON bytes delivered by ClickUp,
	// including fields from undocumented or future event types.
	RawPayload json.RawMessage `json:"-"`
}

// webhookConfig holds optional settings for [VerifyWebhook], [ParseWebhook],
// and [ParseWebhookRequest].
type webhookConfig struct {
	// headerName is the HTTP header containing the hex HMAC-SHA256 signature.
	headerName string
	// maxBytes is the maximum allowed webhook payload size in bytes.
	maxBytes int64
}

// WebhookOption configures [VerifyWebhook], [ParseWebhook], and
// [ParseWebhookRequest].
type WebhookOption func(*webhookConfig)

// WithWebhookHeader overrides the HTTP header name inspected for the webhook
// signature (default [DefaultWebhookHeader], "X-Signature").
func WithWebhookHeader(name string) WebhookOption {
	return func(c *webhookConfig) {
		if strings.TrimSpace(name) != "" {
			c.headerName = name
		}
	}
}

// WithMaxWebhookBytes overrides the maximum webhook body size accepted during
// verification and parsing (default [DefaultMaxWebhookBytes], 1 MiB). A
// non-positive value keeps the default limit.
func WithMaxWebhookBytes(n int64) WebhookOption {
	return func(c *webhookConfig) {
		if n > 0 {
			c.maxBytes = n
		}
	}
}

// defaultWebhookConfig builds the effective webhookConfig from opts.
func defaultWebhookConfig(opts []WebhookOption) webhookConfig {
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

// VerifyWebhook validates ClickUp's HMAC-SHA256 signature in the X-Signature
// header (plain hexadecimal digest over the raw payload bytes) using
// constant-time comparison.
//
// Note: ClickUp does not include a signed timestamp in X-Signature. Callers
// that need replay protection should deduplicate processed deliveries using
// [WebhookEvent.WebhookID] and [WebhookEvent.HistoryItems] IDs.
func VerifyWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) error {
	if secret.IsZero() {
		return fmt.Errorf("%w: empty secret", ErrInvalidSignature)
	}
	if header == nil {
		return fmt.Errorf("%w: missing header", ErrInvalidSignature)
	}
	cfg := defaultWebhookConfig(opts)
	if int64(len(payload)) > cfg.maxBytes {
		return ErrResponseTooLarge
	}

	rawSig := strings.TrimSpace(header.Get(cfg.headerName))
	if rawSig == "" {
		return fmt.Errorf("%w: missing signature header", ErrInvalidSignature)
	}
	provided, err := hex.DecodeString(rawSig)
	if err != nil || len(provided) != sha256.Size {
		return fmt.Errorf("%w: malformed hex signature", ErrInvalidSignature)
	}

	expected := computeWebhookMAC(payload, secret)
	if !hmac.Equal(provided, expected) {
		return ErrInvalidSignature
	}
	return nil
}

// ParseWebhook verifies the webhook signature using [VerifyWebhook] and decodes
// payload into a [WebhookEvent], preserving unknown event types and the raw
// payload bytes.
func ParseWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) (WebhookEvent, error) {
	if err := VerifyWebhook(payload, header, secret, opts...); err != nil {
		return WebhookEvent{}, err
	}
	var ev WebhookEvent
	if err := decodeJSON(bytes.NewReader(payload), &ev); err != nil {
		return WebhookEvent{}, fmt.Errorf("clickup: decode webhook event: %w", err)
	}
	ev.RawPayload = append(json.RawMessage(nil), payload...)
	return ev, nil
}

// ParseWebhookRequest reads the bounded HTTP request body from r (up to
// [DefaultMaxWebhookBytes] or [WithMaxWebhookBytes]), verifies X-Signature
// against secret, and decodes the [WebhookEvent].
func ParseWebhookRequest(r *http.Request, secret Secret, opts ...WebhookOption) (WebhookEvent, error) {
	if r == nil || r.Body == nil {
		return WebhookEvent{}, fmt.Errorf("%w: missing request body", ErrInvalidSignature)
	}
	cfg := defaultWebhookConfig(opts)
	payload, err := readLimitedBody(r.Body, cfg.maxBytes)
	if err != nil {
		return WebhookEvent{}, err
	}
	return ParseWebhook(payload, r.Header, secret, opts...)
}

// computeWebhookMAC computes the raw HMAC-SHA256 digest of payload using secret.
func computeWebhookMAC(payload []byte, secret Secret) []byte {
	mac := hmac.New(sha256.New, []byte(secret.Reveal()))
	_, _ = mac.Write(payload)
	return mac.Sum(nil)
}
