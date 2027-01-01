package orkesio

import (
	"context"
	"encoding/json"
	"net/http"
)

// AccessesService manages scoped access tokens for an inbox or inbox group.
//
// Preview: all endpoints in this service are marked as preview (unstable) in
// Orkesio API 3.1.8 and their contract may change. None of these routes
// require the "inboxid" header; only the "token" header is sent.
type AccessesService struct {
	// client is the parent HTTP client.
	client *Client
}

// AccessLevel is the hierarchical permission level of an [InboxAccess].
type AccessLevel string

// AccessLevel values defined by Orkesio API 3.1.8.
const (
	// AccessLevelRead allows read-only endpoints and GET /events.
	AccessLevelRead AccessLevel = "read"
	// AccessLevelSend includes read plus sending messages and editing chats/CRM.
	AccessLevelSend AccessLevel = "send"
	// AccessLevelManage includes send plus campaigns, queue, and automations.
	AccessLevelManage AccessLevel = "manage"
	// AccessLevelAdmin includes manage plus inbox configuration and accesses.
	AccessLevelAdmin AccessLevel = "admin"
	// AccessLevelOwner represents the inbox main token.
	AccessLevelOwner AccessLevel = "owner"
)

// InboxAccess represents a scoped access token (preview).
type InboxAccess struct {
	// ID is the access identifier.
	ID string `json:"id"`
	// Name is the human-readable access name.
	Name string `json:"name,omitempty"`
	// Level is the hierarchical permission level.
	Level AccessLevel `json:"level,omitempty"`
	// Token is the raw secret token, returned only on creation and rotation.
	Token Secret `json:"token,omitzero"`
	// TokenLast4 holds the last four characters of the token.
	TokenLast4 string `json:"token_last4,omitempty"`
	// InboxID is the inbox where this access was created.
	InboxID string `json:"inbox_id,omitempty"`
	// LastUsedAt is the UTC timestamp when this access token was last used.
	LastUsedAt string `json:"last_used_at,omitempty"`
	// CreatedAt is the access creation timestamp.
	CreatedAt string `json:"created_at,omitempty"`
	// Principal reports whether this entry represents the inbox main token.
	Principal bool `json:"principal,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [InboxAccess] fields and preserves unknown JSON keys in Extra.
func (i *InboxAccess) UnmarshalJSON(data []byte) error {
	type alias InboxAccess
	return unmarshalWithExtra(data, (*alias)(i), &i.Extra)
}

// MarshalJSON encodes known [InboxAccess] fields merged with unknown fields preserved in Extra.
func (i InboxAccess) MarshalJSON() ([]byte, error) {
	type alias InboxAccess
	return marshalWithExtra(alias(i), i.Extra)
}

// AccessInbox describes an inbox accessible by the current token (preview).
type AccessInbox struct {
	// ID is the inbox identifier.
	ID string `json:"id,omitempty"`
	// InboxID is the inbox identifier used in the "inboxid" header.
	InboxID string `json:"inbox_id,omitempty"`
	// Account is the connected WhatsApp number or channel account identifier.
	Account string `json:"account,omitempty"`
	// Name is the inbox display name.
	Name string `json:"name,omitempty"`
	// Phone is the connected phone number, when available.
	Phone string `json:"phone,omitempty"`
	// Channel is the channel name (for example, "whatsapp_web").
	Channel string `json:"channel,omitempty"`
}

// AccessMe represents the response of GET /access/me (preview).
type AccessMe struct {
	// ID is the access identifier (empty for the main token).
	ID string `json:"id,omitempty"`
	// Name is the access name.
	Name string `json:"name,omitempty"`
	// Level is the effective permission level.
	Level AccessLevel `json:"level,omitempty"`
	// InboxID is the originating inbox identifier.
	InboxID string `json:"inbox_id,omitempty"`
	// Inboxes lists all inboxes the token can operate on.
	Inboxes []AccessInbox `json:"inboxes,omitempty"`
	// Principal reports whether this is the inbox main token.
	Principal bool `json:"principal,omitempty"`
}

// AccessCreateParams configures [AccessesService.Create] (preview).
type AccessCreateParams struct {
	// Name is the human-readable label for the new access.
	Name string `json:"name"`
	// Level is the permission level granted to the new access.
	Level AccessLevel `json:"level"`
}

// AccessUpdateParams configures [AccessesService.Update] (preview).
type AccessUpdateParams struct {
	// Name updates the access label when non-nil.
	Name *string `json:"name,omitempty"`
	// Level updates the permission level when non-nil.
	Level *AccessLevel `json:"level,omitempty"`
}

// accessListResponse models the wire response of GET /inbox/access.
type accessListResponse struct {
	// Items holds the list of scoped accesses.
	Items []InboxAccess `json:"items"`
}

// List returns all scoped accesses visible to the token (GET /inbox/access).
//
// Preview: unstable in Orkesio API 3.1.8. Requires token only.
func (s *AccessesService) List(ctx context.Context) ([]InboxAccess, *Response, error) {
	var out accessListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"inbox", "access"},
		auth:         authTokenOnly,
	}, &out)
	return out.Items, resp, err
}

// Create creates a new scoped access token (POST /inbox/access).
//
// Preview: unstable in Orkesio API 3.1.8. Requires token only. This operation
// is never retried automatically.
func (s *AccessesService) Create(ctx context.Context, params AccessCreateParams) (InboxAccess, *Response, error) {
	var out InboxAccess
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"inbox", "access"},
		body:         params,
		auth:         authTokenOnly,
	}, &out)
	return out, resp, err
}

// Update modifies an existing scoped access (PATCH /inbox/access/{access_id}).
// Note: this is one of the three Orkesio PATCH/POST routes that place the ID in
// the URL path rather than the body.
//
// Preview: unstable in Orkesio API 3.1.8. Requires token only. This operation
// is never retried automatically.
func (s *AccessesService) Update(ctx context.Context, accessID string, params AccessUpdateParams) (InboxAccess, *Response, error) {
	var out InboxAccess
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"inbox", "access", accessID},
		body:         params,
		auth:         authTokenOnly,
	}, &out)
	return out, resp, err
}

// Delete revokes and deletes a scoped access (DELETE /inbox/access/{access_id}).
//
// Preview: unstable in Orkesio API 3.1.8. Warning: revokes access permanently
// and is never retried automatically.
func (s *AccessesService) Delete(ctx context.Context, accessID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"inbox", "access", accessID},
		auth:         authTokenOnly,
	}, nil)
}

// RotateToken rotates the secret token of a scoped access
// (POST /inbox/access/{access_id}/token/rotate). The previous access token is
// invalidated immediately.
//
// Preview: unstable in Orkesio API 3.1.8. Requires token only. This operation
// is never retried automatically.
func (s *AccessesService) RotateToken(ctx context.Context, accessID string) (InboxAccess, *Response, error) {
	var out InboxAccess
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"inbox", "access", accessID, "token", "rotate"},
		auth:         authTokenOnly,
	}, &out)
	return out, resp, err
}

// Me returns the identity, permission level, and accessible inboxes for the
// current token (GET /access/me).
//
// Preview: unstable in Orkesio API 3.1.8. Requires token only.
func (s *AccessesService) Me(ctx context.Context) (AccessMe, *Response, error) {
	var out AccessMe
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"access", "me"},
		auth:         authTokenOnly,
	}, &out)
	return out, resp, err
}
