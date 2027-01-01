package orkesio

import (
	"context"
	"encoding/json"
	"net/http"
)

// NumbersService verifies phone numbers on WhatsApp.
type NumbersService struct {
	// client is the parent HTTP client.
	client *Client
}

// NumbersCheckParams configures [NumbersService.Check].
type NumbersCheckParams struct {
	// Numbers lists the phone numbers to verify.
	Numbers []string `json:"numbers"`
	// Include requests additional profile details when supported.
	Include []string `json:"include,omitempty"`
}

// NumberCheckResult represents one verified number entry from POST /numbers/check.
type NumberCheckResult struct {
	// Query is the original queried phone number.
	Query string `json:"query,omitempty"`
	// ID is the resolved WhatsApp JID or group ID to use when sending.
	ID string `json:"id,omitempty"`
	// JID is an alias for the resolved WhatsApp JID when returned by older responses.
	JID string `json:"jid,omitempty"`
	// LID is the contact WhatsApp linked identifier, when known.
	LID string `json:"lid,omitempty"`
	// OnWhatsApp reports whether the number is registered on WhatsApp or the group exists.
	OnWhatsApp bool `json:"on_whatsapp"`
	// Exists reports whether the number is registered on WhatsApp (compatibility field).
	Exists bool `json:"exists,omitempty"`
	// VerifiedName is the verified WhatsApp Business name, when present.
	VerifiedName string `json:"verified_name,omitempty"`
	// GroupName is the group name for queried group IDs.
	GroupName string `json:"group_name,omitempty"`
	// Username is the WhatsApp @username, when available.
	Username string `json:"username,omitempty"`
	// About is the contact profile status text (only when include=["about"]).
	About string `json:"about,omitempty"`
	// Error explains why the number is not on WhatsApp or could not be checked.
	Error string `json:"error,omitempty"`
	// Raw preserves any extra fields returned for this number.
	Raw json.RawMessage `json:"-"`
}

// numbersCheckResponse models the wire response of POST /numbers/check.
type numbersCheckResponse struct {
	// Results holds per-number check results.
	Results []NumberCheckResult `json:"results"`
}

// Check verifies whether the supplied phone numbers are registered on WhatsApp
// (POST /numbers/check). This operation is never retried automatically.
func (s *NumbersService) Check(ctx context.Context, params NumbersCheckParams) ([]NumberCheckResult, *Response, error) {
	var out numbersCheckResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"numbers", "check"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out.Results, resp, err
}
