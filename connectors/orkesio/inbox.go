package orkesio

import (
	"context"
	"encoding/json"
	"net/http"
)

// InboxService provides inbox status, connection, lifecycle, and inbox-group
// operations.
type InboxService struct {
	// client is the parent HTTP client.
	client *Client
}

// InboxUpdateParams configures [InboxService.Update].
type InboxUpdateParams struct {
	// Name updates the inbox display name when non-nil.
	Name *string `json:"name,omitempty"`
	// Presence updates the inbox presence ("available" or "unavailable") when non-nil.
	Presence *string `json:"presence,omitempty"`
}

// InboxDeleteResult represents the response of DELETE /inbox.
type InboxDeleteResult struct {
	// Status is the deletion confirmation status.
	Status string `json:"status,omitempty"`
}

// InboxConnectParams configures [InboxService.Connect].
type InboxConnectParams struct {
	// Phone requests a pairing code for this phone number instead of a QR code.
	Phone string `json:"phone,omitempty"`
	// Browser customizes the WhatsApp Web browser label.
	Browser string `json:"browser,omitempty"`
	// SystemName customizes the linked device name.
	SystemName string `json:"system_name,omitempty"`
	// Proxy selects an optional residential proxy region for this connection.
	Proxy *ProxyRegionParams `json:"proxy,omitempty"`
	// HistoryDays limits initial history sync days when supported.
	HistoryDays *int `json:"history_days,omitempty"`
}

// InboxResetResult represents the response of POST /inbox/reset.
type InboxResetResult struct {
	// Status is the reset confirmation status.
	Status string `json:"status,omitempty"`
	// RetryAfterSeconds advises how many seconds to wait before reconnecting.
	RetryAfterSeconds int `json:"retry_after_seconds,omitempty"`
}

// InboxGroupMember represents one member of an [InboxGroup] (preview).
type InboxGroupMember struct {
	// Account is the WhatsApp account identifier.
	Account string `json:"account,omitempty"`
	// InboxID is the member inbox identifier, or empty when no inbox holds the account.
	InboxID string `json:"inbox_id,omitempty"`
	// Channel is the member inbox channel (for example, "whatsapp_web").
	Channel string `json:"channel,omitempty"`
	// JoinedAt is the UTC timestamp when the account joined the group.
	JoinedAt string `json:"joined_at,omitempty"`
	// Name is the member inbox name.
	Name string `json:"name,omitempty"`
	// Phone is the member phone number.
	Phone string `json:"phone,omitempty"`
}

// InboxGroup represents a group of inboxes sharing CRM data (preview).
type InboxGroup struct {
	// ID is the inbox group identifier.
	ID string `json:"id,omitempty"`
	// Members lists the linked accounts/inboxes in the group.
	Members []InboxGroupMember `json:"members,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [InboxGroup] fields and preserves unknown JSON keys in Extra.
func (i *InboxGroup) UnmarshalJSON(data []byte) error {
	type alias InboxGroup
	return unmarshalWithExtra(data, (*alias)(i), &i.Extra)
}

// MarshalJSON encodes known [InboxGroup] fields merged with unknown fields preserved in Extra.
func (i InboxGroup) MarshalJSON() ([]byte, error) {
	type alias InboxGroup
	return marshalWithExtra(alias(i), i.Extra)
}

// InboxGroupJoinParams configures [InboxService.JoinGroup].
type InboxGroupJoinParams struct {
	// Token is the main token of the other inbox to link into the group.
	Token Secret `json:"token,omitzero"`
}

// inboxGroupJoinPayload is the wire JSON body for POST /inbox/group.
type inboxGroupJoinPayload struct {
	// Token is the revealed inbox main token.
	Token string `json:"token"`
}

// Status returns the current inbox state, QR code, and pairing code
// (GET /inbox/status).
func (s *InboxService) Status(ctx context.Context) (Inbox, *Response, error) {
	var out Inbox
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"inbox", "status"},
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Update updates the inbox name and/or presence (PATCH /inbox).
// This operation is never retried automatically.
func (s *InboxService) Update(ctx context.Context, params InboxUpdateParams) (Inbox, *Response, error) {
	var out Inbox
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"inbox"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Delete permanently deletes the target inbox (DELETE /inbox).
// Warning: this permanently removes inbox data and is never retried automatically.
func (s *InboxService) Delete(ctx context.Context) (InboxDeleteResult, *Response, error) {
	var out InboxDeleteResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"inbox"},
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Connect starts pairing the inbox with WhatsApp Web via QR code or pairing
// code (POST /inbox/connect). This operation is never retried automatically.
func (s *InboxService) Connect(ctx context.Context, params InboxConnectParams) (Inbox, *Response, error) {
	var out Inbox
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"inbox", "connect"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Disconnect logs the inbox out of WhatsApp Web (POST /inbox/disconnect).
// This operation is never retried automatically.
func (s *InboxService) Disconnect(ctx context.Context) (Inbox, *Response, error) {
	var out Inbox
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"inbox", "disconnect"},
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Reset restarts the inbox WhatsApp connection (POST /inbox/reset).
// This operation is never retried automatically.
func (s *InboxService) Reset(ctx context.Context) (InboxResetResult, *Response, error) {
	var out InboxResetResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"inbox", "reset"},
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Group returns the inbox group for the current token (GET /inbox/group).
//
// Preview: this endpoint is marked as preview (unstable) in Orkesio API 3.1.8
// and its contract may change. Requires token only (inboxid is not required).
func (s *InboxService) Group(ctx context.Context) (InboxGroup, *Response, error) {
	var out InboxGroup
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"inbox", "group"},
		auth:         authTokenOnly,
	}, &out)
	return out, resp, err
}

// JoinGroup links the current inbox with another inbox into a shared CRM group
// (POST /inbox/group).
//
// Preview: this endpoint is marked as preview (unstable) in Orkesio API 3.1.8
// and its contract may change. This operation is never retried automatically.
func (s *InboxService) JoinGroup(ctx context.Context, params InboxGroupJoinParams) (InboxGroup, *Response, error) {
	rawToken := params.Token.Reveal()
	var secrets []string
	if rawToken != "" {
		secrets = []string{rawToken}
	}
	var out InboxGroup
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"inbox", "group"},
		body:         inboxGroupJoinPayload{Token: rawToken},
		auth:         authInbox,
		secrets:      secrets,
	}, &out)
	return out, resp, err
}

// LeaveGroup removes the current inbox from its inbox group (DELETE /inbox/group).
//
// Preview: this endpoint is marked as preview (unstable) in Orkesio API 3.1.8
// and its contract may change. This operation is never retried automatically.
func (s *InboxService) LeaveGroup(ctx context.Context) (InboxGroup, *Response, error) {
	var out InboxGroup
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"inbox", "group"},
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// RemoveGroupMember removes an account from the inbox group
// (DELETE /inbox/group/members/{account}).
//
// Preview: this endpoint is marked as preview (unstable) in Orkesio API 3.1.8
// and its contract may change. Warning: removes group membership and is never
// retried automatically.
func (s *InboxService) RemoveGroupMember(ctx context.Context, account string) (InboxGroup, *Response, error) {
	var out InboxGroup
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"inbox", "group", "members", account},
		auth:         authInbox,
	}, &out)
	return out, resp, err
}
