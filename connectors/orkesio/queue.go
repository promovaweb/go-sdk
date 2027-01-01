package orkesio

import (
	"context"
	"encoding/json"
	"net/http"
)

// QueueService inspects, clears, and configures the per-inbox outgoing message
// send queue.
type QueueService struct {
	// client is the parent HTTP client.
	client *Client
}

// SendQueue represents the response of GET /messages/queue.
type SendQueue struct {
	// Status is the current queue state.
	Status string `json:"status,omitempty"`
	// Pending is the count of queued messages waiting to be sent.
	Pending int `json:"pending,omitempty"`
	// Processing is the count of messages currently being sent.
	Processing int `json:"processing,omitempty"`
	// Accepting reports whether the queue is accepting new messages.
	Accepting bool `json:"accepting,omitempty"`
	// SessionReady reports whether the WhatsApp session is ready.
	SessionReady bool `json:"session_ready,omitempty"`
	// HistoryReady reports whether initial history sync is ready.
	HistoryReady bool `json:"history_ready,omitempty"`
	// WarmupRemainingMS is the remaining connection warmup wait in milliseconds.
	WarmupRemainingMS int `json:"warmup_remaining_ms,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [SendQueue] fields and preserves unknown JSON keys in Extra.
func (s *SendQueue) UnmarshalJSON(data []byte) error {
	type alias SendQueue
	return unmarshalWithExtra(data, (*alias)(s), &s.Extra)
}

// MarshalJSON encodes known [SendQueue] fields merged with unknown fields preserved in Extra.
func (s SendQueue) MarshalJSON() ([]byte, error) {
	type alias SendQueue
	return marshalWithExtra(alias(s), s.Extra)
}

// QueueClearResult represents the response of DELETE /messages/queue.
type QueueClearResult struct {
	// Canceled is the number of queued messages canceled.
	Canceled int `json:"canceled,omitempty"`
}

// QueueSettings represents the send delay interval settings
// (GET/PATCH /messages/queue/settings).
type QueueSettings struct {
	// DelayMinSeconds is the minimum wait between consecutive messages.
	DelayMinSeconds *int `json:"delay_min_seconds,omitempty"`
	// DelayMaxSeconds is the maximum wait between consecutive messages.
	DelayMaxSeconds *int `json:"delay_max_seconds,omitempty"`
}

// Get returns the current state of the inbox send queue (GET /messages/queue).
func (s *QueueService) Get(ctx context.Context) (SendQueue, *Response, error) {
	var out SendQueue
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"messages", "queue"},
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Clear cancels all pending messages in the inbox send queue
// (DELETE /messages/queue). Warning: discards queued messages and is never
// retried automatically.
func (s *QueueService) Clear(ctx context.Context) (QueueClearResult, *Response, error) {
	var out QueueClearResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"messages", "queue"},
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Settings returns the send queue delay interval settings
// (GET /messages/queue/settings).
func (s *QueueService) Settings(ctx context.Context) (QueueSettings, *Response, error) {
	var out QueueSettings
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"messages", "queue", "settings"},
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// UpdateSettings updates the send queue delay interval settings
// (PATCH /messages/queue/settings). This operation is never retried automatically.
func (s *QueueService) UpdateSettings(ctx context.Context, params QueueSettings) (QueueSettings, *Response, error) {
	var out QueueSettings
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"messages", "queue", "settings"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}
