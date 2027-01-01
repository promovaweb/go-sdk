package orkesio

import (
	"context"
	"encoding/json"
	"net/http"
)

// InboxesService provides server-level inbox administration operations. All
// methods require admintoken and never send token or inboxid headers.
type InboxesService struct {
	// client is the parent HTTP client.
	client *Client
}

// Inbox represents an Orkesio inbox (connected WhatsApp number).
type Inbox struct {
	// ID is the opaque inbox identifier used in the "inboxid" header.
	ID string `json:"id"`
	// Name is the inbox display name.
	Name string `json:"name,omitempty"`
	// Token is the inbox main token (present on creation and admin listing).
	Token Secret `json:"token,omitzero"`
	// Status is the current connection state (for example, "connected", "connecting", "disconnected").
	Status string `json:"status,omitempty"`
	// Channel is the channel type (for example, "whatsapp_web").
	Channel string `json:"channel,omitempty"`
	// Phone is the connected phone number, when paired.
	Phone string `json:"phone,omitempty"`
	// AccountID is the WhatsApp account identifier, when paired.
	AccountID string `json:"account_id,omitempty"`
	// ProfileName is the WhatsApp profile display name.
	ProfileName string `json:"profile_name,omitempty"`
	// ProfilePictureURL is the WhatsApp profile picture URL.
	ProfilePictureURL string `json:"profile_picture_url,omitempty"`
	// IsBusiness reports whether the paired account is WhatsApp Business.
	IsBusiness bool `json:"is_business,omitempty"`
	// Platform reports the paired device platform.
	Platform string `json:"platform,omitempty"`
	// SystemName is the configured system/device label.
	SystemName string `json:"system_name,omitempty"`
	// AdminField01 is an optional administrator-managed custom field.
	AdminField01 string `json:"admin_field_01,omitempty"`
	// AdminField02 is an optional administrator-managed custom field.
	AdminField02 string `json:"admin_field_02,omitempty"`
	// LastDisconnectAt is the UTC timestamp of the last disconnect.
	LastDisconnectAt string `json:"last_disconnect_at,omitempty"`
	// LastDisconnectReason explains the last disconnect.
	LastDisconnectReason string `json:"last_disconnect_reason,omitempty"`
	// CreatedAt is the inbox creation timestamp.
	CreatedAt string `json:"created_at,omitempty"`
	// UpdatedAt is the inbox last-update timestamp.
	UpdatedAt string `json:"updated_at,omitempty"`
	// Presence is the configured inbox presence ("available" or "unavailable").
	Presence string `json:"presence,omitempty"`
	// Reason describes the current connection/disconnect reason.
	Reason string `json:"reason,omitempty"`
	// BannedUntil holds a temporary ban expiration timestamp, when present.
	BannedUntil string `json:"banned_until,omitempty"`
	// QRCode is the current QR code string when waiting for scan.
	QRCode string `json:"qr_code,omitempty"`
	// PairCode is the current pairing code when connecting by phone number.
	PairCode string `json:"pair_code,omitempty"`
	// HistoryRequestID identifies the latest initial history sync request.
	HistoryRequestID string `json:"history_request_id,omitempty"`
	// WebhookURL is the configured webhook URL when exposed by the server.
	WebhookURL string `json:"webhook_url,omitempty"`
	// VerifyToken is the webhook verification token when exposed by the server.
	VerifyToken Secret `json:"verify_token,omitzero"`
	// Resetting reports whether a connection reset is currently in progress.
	Resetting bool `json:"resetting,omitempty"`
	// Queue holds the embedded send queue delay settings, when returned.
	Queue *QueueSettings `json:"queue,omitempty"`
	// LeadFields holds custom CRM lead field definitions, when returned.
	LeadFields []LeadFieldDefinition `json:"lead_fields,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [Inbox] fields and preserves unknown JSON keys in Extra.
func (i *Inbox) UnmarshalJSON(data []byte) error {
	type alias Inbox
	return unmarshalWithExtra(data, (*alias)(i), &i.Extra)
}

// MarshalJSON encodes known [Inbox] fields merged with unknown fields preserved in Extra.
func (i Inbox) MarshalJSON() ([]byte, error) {
	type alias Inbox
	return marshalWithExtra(alias(i), i.Extra)
}

// InboxCreateParams configures [InboxesService.Create].
type InboxCreateParams struct {
	// Name is the display name for the new inbox.
	Name string `json:"name"`
	// SystemName is an optional system/device identifier.
	SystemName string `json:"system_name,omitempty"`
	// AdminField01 is an optional administrator-managed metadata field.
	AdminField01 string `json:"admin_field_01,omitempty"`
	// AdminField02 is an optional administrator-managed metadata field.
	AdminField02 string `json:"admin_field_02,omitempty"`
	// Proxy selects an optional residential proxy region for the new inbox.
	Proxy *ProxyRegionParams `json:"proxy,omitempty"`
}

// InboxAdminFieldsParams configures [InboxesService.UpdateAdminFields].
type InboxAdminFieldsParams struct {
	// InboxID identifies the inbox to update (sent in the JSON body).
	InboxID string `json:"inbox_id"`
	// AdminField01 updates the first administrator metadata field when non-nil.
	AdminField01 *string `json:"admin_field_01,omitempty"`
	// AdminField02 updates the second administrator metadata field when non-nil.
	AdminField02 *string `json:"admin_field_02,omitempty"`
}

// InboxTokenRotateParams configures [InboxesService.RotateToken].
type InboxTokenRotateParams struct {
	// InboxID identifies the inbox whose main token will be rotated.
	InboxID string `json:"inbox_id"`
	// ConfirmImpacts confirms rotation when active integrations will be affected.
	ConfirmImpacts *bool `json:"confirm_impacts,omitempty"`
}

// InboxTokenRotateImpacts describes side effects triggered by rotating an
// inbox main token.
type InboxTokenRotateImpacts struct {
	// ChatwootReconfigureRequested reports whether Chatwoot must be reconfigured.
	ChatwootReconfigureRequested bool `json:"chatwoot_reconfigure_requested,omitempty"`
	// ProxyRelayReconnectRequired reports whether a phone proxy relay must reconnect.
	ProxyRelayReconnectRequired bool `json:"proxy_relay_reconnect_required,omitempty"`
	// LongLivedClientsClosed reports whether active SSE or long-lived clients were closed.
	LongLivedClientsClosed bool `json:"long_lived_clients_closed,omitempty"`
}

// InboxTokenRotation represents the response of POST /inbox/token/rotate.
type InboxTokenRotation struct {
	// Token is the newly issued inbox main token.
	Token Secret `json:"token,omitzero"`
	// RotatedAt is the rotation timestamp string.
	RotatedAt string `json:"rotated_at,omitempty"`
	// Impacts describes integrations affected by the rotation.
	Impacts *InboxTokenRotateImpacts `json:"impacts,omitempty"`
	// Warnings lists non-blocking warnings from the server.
	Warnings []string `json:"warnings,omitempty"`
}

// inboxListResponse models the wire response of GET /inbox/all.
type inboxListResponse struct {
	// Inboxes is the full list of inboxes on the server.
	Inboxes []Inbox `json:"inboxes"`
}

// List returns all inboxes on the server (GET /inbox/all). Requires admintoken.
func (s *InboxesService) List(ctx context.Context) ([]Inbox, *Response, error) {
	var out inboxListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"inbox", "all"},
		auth:         authAdmin,
	}, &out)
	return out.Inboxes, resp, err
}

// Create provisions a new inbox on the server (POST /inbox/create).
// Requires admintoken. This operation is never retried automatically.
func (s *InboxesService) Create(ctx context.Context, params InboxCreateParams) (Inbox, *Response, error) {
	var out Inbox
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"inbox", "create"},
		body:         params,
		auth:         authAdmin,
	}, &out)
	return out, resp, err
}

// UpdateAdminFields updates administrator metadata fields on an inbox
// (PATCH /inbox/admin-fields). The inbox_id is sent in the JSON body.
// Requires admintoken. This operation is never retried automatically.
func (s *InboxesService) UpdateAdminFields(ctx context.Context, params InboxAdminFieldsParams) (Inbox, *Response, error) {
	var out Inbox
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"inbox", "admin-fields"},
		body:         params,
		auth:         authAdmin,
	}, &out)
	return out, resp, err
}

// RotateToken rotates the main token of an inbox (POST /inbox/token/rotate).
// The previous token is invalidated immediately. Requires admintoken. This
// operation is never retried automatically.
func (s *InboxesService) RotateToken(ctx context.Context, params InboxTokenRotateParams) (InboxTokenRotation, *Response, error) {
	var out InboxTokenRotation
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"inbox", "token", "rotate"},
		body:         params,
		auth:         authAdmin,
	}, &out)
	return out, resp, err
}
