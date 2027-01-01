package orkesio

import (
	"context"
	"encoding/json"
	"net/http"
)

// ProfileService provides WhatsApp profile update operations.
type ProfileService struct {
	// client is the parent HTTP client.
	client *Client
}

// ProfilePicture supplies a new WhatsApp profile picture (via URL or Base64)
// or removes the current picture when Remove is true (encoded as JSON null).
type ProfilePicture struct {
	// URL is a public HTTP(S) image URL.
	URL string `json:"url,omitempty"`
	// Base64 is a base64-encoded image payload (data URI is also accepted).
	Base64 string `json:"base64,omitempty"`
	// Remove encodes this field as JSON null to remove the profile picture.
	Remove bool `json:"-"`
}

// MarshalJSON encodes p as JSON null when Remove is true, or as an object with
// url/base64 otherwise.
func (p ProfilePicture) MarshalJSON() ([]byte, error) {
	if p.Remove {
		return []byte("null"), nil
	}
	type alias ProfilePicture
	return json.Marshal(alias(p))
}

// InboxProfileUpdateParams configures [ProfileService.Update].
type InboxProfileUpdateParams struct {
	// Name updates the WhatsApp display name when non-nil.
	Name *string `json:"name,omitempty"`
	// Picture updates or removes the profile picture when non-nil (omitted when nil).
	Picture *ProfilePicture `json:"picture,omitempty"`
	// About updates the profile status/about text when non-nil.
	About *string `json:"about,omitempty"`
	// Username updates the WhatsApp @username when non-nil.
	Username *string `json:"username,omitempty"`
	// UsernameKey sets the username confirmation key when non-nil.
	UsernameKey *string `json:"username_key,omitempty"`
}

// Update updates the WhatsApp profile name, picture, about text, or @username
// (PATCH /inbox/profile). This operation is never retried automatically.
func (s *ProfileService) Update(ctx context.Context, params InboxProfileUpdateParams) (Inbox, *Response, error) {
	var out Inbox
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"inbox", "profile"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}
