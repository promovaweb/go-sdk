package orkesio

import (
	"context"
	"encoding/json"
	"net/http"
)

// AccountService provides WhatsApp account privacy, linked devices, history
// sync status, and new-conversation limit operations.
type AccountService struct {
	// client is the parent HTTP client.
	client *Client
}

// InboxPrivacy represents WhatsApp account privacy settings
// (GET/PATCH /inbox/privacy).
type InboxPrivacy struct {
	// GroupAdd controls who can add the account to groups.
	GroupAdd string `json:"group_add,omitempty"`
	// LastSeen controls who can see last-seen timestamps.
	LastSeen string `json:"last_seen,omitempty"`
	// Status controls who can see status updates.
	Status string `json:"status,omitempty"`
	// ProfilePicture controls who can see the profile picture.
	ProfilePicture string `json:"profile_picture,omitempty"`
	// ReadReceipts controls read receipts ("all" or "none").
	ReadReceipts string `json:"read_receipts,omitempty"`
	// Online controls online visibility ("all" or "match_last_seen").
	Online string `json:"online,omitempty"`
	// CallAdd controls who can call the account.
	CallAdd string `json:"call_add,omitempty"`
	// DefaultEphemeralSeconds sets default disappearing messages duration.
	DefaultEphemeralSeconds *int `json:"default_ephemeral_seconds,omitempty"`
	// LinkPreviews controls whether link previews are enabled.
	LinkPreviews string `json:"link_previews,omitempty"`
	// Messages controls who can message the account.
	Messages string `json:"messages,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [InboxPrivacy] fields and preserves unknown JSON keys in Extra.
func (i *InboxPrivacy) UnmarshalJSON(data []byte) error {
	type alias InboxPrivacy
	return unmarshalWithExtra(data, (*alias)(i), &i.Extra)
}

// MarshalJSON encodes known [InboxPrivacy] fields merged with unknown fields preserved in Extra.
func (i InboxPrivacy) MarshalJSON() ([]byte, error) {
	type alias InboxPrivacy
	return marshalWithExtra(alias(i), i.Extra)
}

// InboxPrivacyUpdateParams configures [AccountService.UpdatePrivacy].
type InboxPrivacyUpdateParams struct {
	// GroupAdd updates who can add the account to groups when non-nil.
	GroupAdd *string `json:"group_add,omitempty"`
	// LastSeen updates last-seen visibility when non-nil.
	LastSeen *string `json:"last_seen,omitempty"`
	// Status updates status visibility when non-nil.
	Status *string `json:"status,omitempty"`
	// ProfilePicture updates profile picture visibility when non-nil.
	ProfilePicture *string `json:"profile_picture,omitempty"`
	// ReadReceipts updates read receipt visibility when non-nil.
	ReadReceipts *string `json:"read_receipts,omitempty"`
	// Online updates online visibility when non-nil.
	Online *string `json:"online,omitempty"`
	// CallAdd updates call privacy when non-nil.
	CallAdd *string `json:"call_add,omitempty"`
	// DefaultEphemeralSeconds updates default disappearing message timer when non-nil.
	DefaultEphemeralSeconds *int `json:"default_ephemeral_seconds,omitempty"`
	// LinkPreviews updates link preview privacy when non-nil.
	LinkPreviews *string `json:"link_previews,omitempty"`
	// Messages updates message privacy when non-nil.
	Messages *string `json:"messages,omitempty"`
}

// LinkedDevice describes a single WhatsApp linked device on [InboxDevices].
type LinkedDevice struct {
	// Device is the numeric WhatsApp device identifier.
	Device int `json:"device,omitempty"`
	// Primary reports whether this is the primary phone device.
	Primary bool `json:"primary,omitempty"`
	// Hosted reports whether this device is hosted by Orkesio.
	Hosted bool `json:"hosted,omitempty"`
}

// InboxDevices represents the response of GET /inbox/devices.
type InboxDevices struct {
	// AccountID is the WhatsApp account identifier.
	AccountID string `json:"account_id,omitempty"`
	// SelfDevice is the numeric device identifier of the current session.
	SelfDevice int `json:"self_device,omitempty"`
	// Devices lists all linked devices on the account.
	Devices []LinkedDevice `json:"devices,omitempty"`
}

// HistorySyncReceived holds counts of records received during initial history sync.
type HistorySyncReceived struct {
	// Contacts is the count of received contacts.
	Contacts int `json:"contacts,omitempty"`
	// InlineContacts is the count of contacts extracted inline from messages.
	InlineContacts int `json:"inline_contacts,omitempty"`
	// Labels is the count of received labels.
	Labels int `json:"labels,omitempty"`
	// Notifications is the count of received sync notifications.
	Notifications int `json:"notifications,omitempty"`
	// Chunks maps history sync chunk types to received counts.
	Chunks map[string]int `json:"chunks,omitempty"`
	// ChunksOK is the count of successfully processed history chunks.
	ChunksOK int `json:"chunks_ok,omitempty"`
	// ChunksAborted is the count of aborted history chunks.
	ChunksAborted int `json:"chunks_aborted,omitempty"`
	// Conversations is the count of received conversations.
	Conversations int `json:"conversations,omitempty"`
	// Messages is the count of received historical messages.
	Messages int `json:"messages,omitempty"`
	// Pushnames is the count of received pushnames.
	Pushnames int `json:"pushnames,omitempty"`
	// Calls is the count of received call records.
	Calls int `json:"calls,omitempty"`
	// SkippedFiltered is the count of records skipped by filters.
	SkippedFiltered int `json:"skipped_filtered,omitempty"`
	// SkippedMalformed is the count of malformed records skipped.
	SkippedMalformed int `json:"skipped_malformed,omitempty"`
}

// HistorySyncEmittedCount holds batch and item totals emitted per history event type.
type HistorySyncEmittedCount struct {
	// Batches is the number of batches emitted.
	Batches int `json:"batches,omitempty"`
	// Items is the total number of items emitted across all batches.
	Items int `json:"items,omitempty"`
}

// HistorySyncWebhookEventStats holds per-event delivery counters for a webhook.
type HistorySyncWebhookEventStats struct {
	// Pending is the count of deliveries still pending.
	Pending int `json:"pending,omitempty"`
	// Delivered is the count of successful deliveries.
	Delivered int `json:"delivered,omitempty"`
	// Failed is the count of failed deliveries.
	Failed int `json:"failed,omitempty"`
	// NotSubscribed is the count of events not subscribed by the webhook.
	NotSubscribed int `json:"not_subscribed,omitempty"`
	// QueueDropped is the count of deliveries dropped from the queue.
	QueueDropped int `json:"queue_dropped,omitempty"`
	// Skipped is the count of skipped deliveries.
	Skipped int `json:"skipped,omitempty"`
}

// HistorySyncWebhookSummary holds history sync delivery statistics for one webhook.
type HistorySyncWebhookSummary struct {
	// URL is the webhook destination URL.
	URL string `json:"url,omitempty"`
	// Pending is the total count of pending deliveries.
	Pending int `json:"pending,omitempty"`
	// Delivered is the total count of successful deliveries.
	Delivered int `json:"delivered,omitempty"`
	// Failed is the total count of failed deliveries.
	Failed int `json:"failed,omitempty"`
	// NotSubscribed is the total count of unsubscribed events.
	NotSubscribed int `json:"not_subscribed,omitempty"`
	// QueueDropped is the total count of queue-dropped deliveries.
	QueueDropped int `json:"queue_dropped,omitempty"`
	// Skipped is the total count of skipped deliveries.
	Skipped int `json:"skipped,omitempty"`
	// ByEvent breaks down delivery counters by event type.
	ByEvent map[string]HistorySyncWebhookEventStats `json:"by_event,omitempty"`
	// LastStatusCode is the last HTTP status returned by the destination.
	LastStatusCode int `json:"last_status_code,omitempty"`
	// LastError is the most recent delivery error message.
	LastError string `json:"last_error,omitempty"`
}

// HistorySyncEvent represents one diagnostic event in [HistorySyncStatus].
type HistorySyncEvent struct {
	// At is the UTC timestamp of the event.
	At string `json:"at,omitempty"`
	// Stage identifies the synchronization stage.
	Stage string `json:"stage,omitempty"`
	// Status is the stage outcome status.
	Status string `json:"status,omitempty"`
	// Detail provides human-readable diagnostic detail.
	Detail string `json:"detail,omitempty"`
}

// HistorySyncStatus represents the response of GET /inbox/history-sync.
type HistorySyncStatus struct {
	// RequestID identifies the active sync request, if any.
	RequestID string `json:"request_id,omitempty"`
	// Progress reports sync completion percentage.
	Progress int `json:"progress,omitempty"`
	// ProcessingStopped reports whether sync processing stopped.
	ProcessingStopped bool `json:"processing_stopped,omitempty"`
	// ProcessingComplete reports whether sync processing finished.
	ProcessingComplete bool `json:"processing_complete,omitempty"`
	// PendingEmissions is the count of queued history batches.
	PendingEmissions int `json:"pending_emissions,omitempty"`
	// TotalBatches is the total number of history batches.
	TotalBatches int `json:"total_batches,omitempty"`
	// DeliveryStatus reports the overall history delivery state.
	DeliveryStatus string `json:"delivery_status,omitempty"`
	// PairedAt is the UTC timestamp when the inbox was paired, if known.
	PairedAt *string `json:"paired_at,omitempty"`
	// Diagnosis holds diagnostic messages about sync progress.
	Diagnosis []string `json:"diagnosis,omitempty"`
	// NoWebhookConfigured reports whether no webhook is configured for history events.
	NoWebhookConfigured bool `json:"no_webhook_configured,omitempty"`
	// SerializationFailures is the count of history serialization errors.
	SerializationFailures int `json:"serialization_failures,omitempty"`
	// Received holds counts of received history records.
	Received *HistorySyncReceived `json:"received,omitempty"`
	// Emitted holds counts of emitted history events keyed by event type.
	Emitted map[string]HistorySyncEmittedCount `json:"emitted,omitempty"`
	// Webhooks holds webhook delivery status summaries for history sync.
	Webhooks []HistorySyncWebhookSummary `json:"webhooks,omitempty"`
	// Events holds recent sync event entries.
	Events []HistorySyncEvent `json:"events,omitempty"`
}

// MessageLimitRestriction describes an active WhatsApp restriction on starting
// new chats.
type MessageLimitRestriction struct {
	// Code identifies the restriction ("reachout_timelock" or "new_chat_limit").
	Code string `json:"code,omitempty"`
	// Message is a human-readable explanation of the restriction.
	Message string `json:"message,omitempty"`
	// Until is the UTC timestamp when the restriction expires, when known.
	Until string `json:"until,omitempty"`
}

// MessageLimitQuota describes the new-chat quota on [WhatsAppMessageLimits].
type MessageLimitQuota struct {
	// Used is the number of new chats started in the current window.
	Used int `json:"used,omitempty"`
	// Total is the maximum number of new chats allowed in the current window.
	Total int `json:"total,omitempty"`
	// ResetsAt is the UTC timestamp when the quota resets.
	ResetsAt string `json:"resets_at,omitempty"`
}

// WhatsAppMessageLimits represents the response of GET /inbox/limits.
type WhatsAppMessageLimits struct {
	// CanStartChats reports whether the account can initiate new conversations.
	CanStartChats bool `json:"can_start_chats,omitempty"`
	// Restriction holds active restriction details, when present.
	Restriction *MessageLimitRestriction `json:"restriction,omitempty"`
	// Quota holds quota usage details, when present.
	Quota *MessageLimitQuota `json:"quota,omitempty"`
}

// GetPrivacy returns the WhatsApp account privacy settings (GET /inbox/privacy).
func (s *AccountService) GetPrivacy(ctx context.Context) (InboxPrivacy, *Response, error) {
	var out InboxPrivacy
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"inbox", "privacy"},
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// UpdatePrivacy updates WhatsApp account privacy settings (PATCH /inbox/privacy).
// This operation is never retried automatically.
func (s *AccountService) UpdatePrivacy(ctx context.Context, params InboxPrivacyUpdateParams) (InboxPrivacy, *Response, error) {
	var out InboxPrivacy
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"inbox", "privacy"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// ListDevices lists all devices linked to the WhatsApp account
// (GET /inbox/devices).
func (s *AccountService) ListDevices(ctx context.Context) (InboxDevices, *Response, error) {
	var out InboxDevices
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"inbox", "devices"},
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// HistorySyncStatus returns the initial history synchronization status
// (GET /inbox/history-sync).
func (s *AccountService) HistorySyncStatus(ctx context.Context) (HistorySyncStatus, *Response, error) {
	var out HistorySyncStatus
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"inbox", "history-sync"},
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// MessageLimits returns the WhatsApp new-conversation limits for the inbox
// (GET /inbox/limits).
func (s *AccountService) MessageLimits(ctx context.Context) (WhatsAppMessageLimits, *Response, error) {
	var out WhatsAppMessageLimits
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"inbox", "limits"},
		auth:         authInbox,
	}, &out)
	return out, resp, err
}
