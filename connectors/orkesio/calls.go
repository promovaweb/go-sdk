package orkesio

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// CallsService provides REST operations for WhatsApp voice/video calls.
// Note: the WebSocket call engine (GET /calls/agent, preview) is intentionally
// excluded from this zero-dependency SDK.
type CallsService struct {
	// client is the parent HTTP client.
	client *Client
}

// CallMakeParams configures [CallsService.Make].
type CallMakeParams struct {
	// To is the recipient phone number or JID.
	To string `json:"to"`
	// MaxSeconds optionally limits ring/call duration in seconds.
	MaxSeconds *int `json:"max_seconds,omitempty"`
	// URL supplies an optional audio URL to play.
	URL string `json:"url,omitempty"`
	// Base64 supplies an optional base64 audio payload to play.
	Base64 string `json:"base64,omitempty"`
}

// Call represents a WhatsApp voice or video call record in Orkesio.
type Call struct {
	// ID is the call identifier.
	ID string `json:"id"`
	// Chat is the conversation associated with the call.
	Chat *Chat `json:"chat,omitempty"`
	// Author identifies the caller/participant when known.
	Author *Participant `json:"author,omitempty"`
	// Direction is "in" or "out".
	Direction string `json:"direction,omitempty"`
	// SentByAPI reports whether the call was initiated through the API.
	SentByAPI bool `json:"sent_by_api,omitempty"`
	// Video reports whether the call is a video call.
	Video bool `json:"video,omitempty"`
	// Status is the call state ("offered", "accepted", "rejected", "ended", or "missed").
	Status string `json:"status,omitempty"`
	// DurationSeconds is the call duration in seconds, when completed.
	DurationSeconds int `json:"duration_seconds,omitempty"`
	// At is the UTC timestamp of the call event.
	At string `json:"at,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [Call] fields and preserves unknown JSON keys in Extra.
func (c *Call) UnmarshalJSON(data []byte) error {
	type alias Call
	return unmarshalWithExtra(data, (*alias)(c), &c.Extra)
}

// MarshalJSON encodes known [Call] fields merged with unknown fields preserved in Extra.
func (c Call) MarshalJSON() ([]byte, error) {
	type alias Call
	return marshalWithExtra(alias(c), c.Extra)
}

// CallAudioStatus describes whether optional call audio playback was queued.
type CallAudioStatus struct {
	// Queued reports whether the audio payload was queued for playback.
	Queued bool `json:"queued,omitempty"`
}

// CallMakeResult represents the response of POST /calls.
type CallMakeResult struct {
	// Call holds the initiated call record.
	Call *Call `json:"call,omitempty"`
	// Audio holds optional audio playback queue metadata.
	Audio *CallAudioStatus `json:"audio,omitempty"`
}

// CallRejectParams configures [CallsService.Reject].
type CallRejectParams struct {
	// CallID identifies the incoming call to reject.
	CallID string `json:"call_id"`
	// ChatID identifies the caller chat.
	ChatID string `json:"chat_id,omitempty"`
}

// CallTokenParams configures [CallsService.CreateToken] (preview).
type CallTokenParams struct {
	// TTLSeconds sets the lifetime of the ephemeral call token in seconds.
	TTLSeconds *int `json:"ttl_seconds,omitempty"`
}

// CallToken represents the response of POST /calls/token (preview).
type CallToken struct {
	// Token is the ephemeral token for the browser call WebSocket.
	Token Secret `json:"token,omitzero"`
	// ExpiresAt is when the token expires.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	// URL is the ready-to-connect WebSocket URL.
	URL string `json:"url,omitempty"`
}

// CallAgent represents a browser agent connected to the call engine (preview).
type CallAgent struct {
	// ID is the agent identifier.
	ID string `json:"id,omitempty"`
	// Name is the agent display name.
	Name string `json:"name,omitempty"`
	// Principal reports whether this connection uses the main inbox token.
	Principal bool `json:"principal,omitempty"`
	// InboxID is the inbox identifier the agent is connected to.
	InboxID string `json:"inbox_id,omitempty"`
	// Connections is the number of active browser connections for this agent.
	Connections int `json:"connections,omitempty"`
	// Servers is the number of server relays attached to this agent.
	Servers int `json:"servers,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [CallAgent] fields and preserves unknown JSON keys in Extra.
func (c *CallAgent) UnmarshalJSON(data []byte) error {
	type alias CallAgent
	return unmarshalWithExtra(data, (*alias)(c), &c.Extra)
}

// MarshalJSON encodes known [CallAgent] fields merged with unknown fields preserved in Extra.
func (c CallAgent) MarshalJSON() ([]byte, error) {
	type alias CallAgent
	return marshalWithExtra(alias(c), c.Extra)
}

// callAgentsListResponse models GET /calls/agents (preview).
type callAgentsListResponse struct {
	// Items lists currently connected call engine agents/tabs.
	Items []CallAgent `json:"items"`
}

// Make initiates a WhatsApp call to a contact (POST /calls).
//
// Warning: rings a real person's phone on WhatsApp and is never retried
// automatically after a failure.
func (s *CallsService) Make(ctx context.Context, params CallMakeParams) (CallMakeResult, *Response, error) {
	var out CallMakeResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"calls"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Reject rejects an incoming WhatsApp call (POST /calls/reject).
// This operation is never retried automatically.
func (s *CallsService) Reject(ctx context.Context, params CallRejectParams) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"calls", "reject"},
		body:         params,
		auth:         authInbox,
	}, nil)
}

// CreateToken creates an ephemeral call engine token (POST /calls/token).
//
// Preview: this endpoint is marked as preview (unstable) in Orkesio API 3.1.8
// and its contract may change. This operation is never retried automatically.
func (s *CallsService) CreateToken(ctx context.Context, params CallTokenParams) (CallToken, *Response, error) {
	var out CallToken
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"calls", "token"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// ListAgents returns the agents currently connected to the call engine
// (GET /calls/agents).
//
// Preview: this endpoint is marked as preview (unstable) in Orkesio API 3.1.8
// and its contract may change.
func (s *CallsService) ListAgents(ctx context.Context) ([]CallAgent, *Response, error) {
	var out callAgentsListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"calls", "agents"},
		auth:         authInbox,
	}, &out)
	return out.Items, resp, err
}
