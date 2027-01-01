package chatwoot

import (
	"context"
	"encoding/json"
	"net/http"
)

// ProfileService handles Chatwoot user profile endpoints (/api/v1/profile).
type ProfileService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}

// ProfileAccount represents an account membership returned inside [Profile].
type ProfileAccount struct {
	// ID is the Chatwoot account identifier.
	ID int64 `json:"id"`
	// Name is the account display name.
	Name string `json:"name"`
	// Role is the user's role in this account.
	Role AgentRole `json:"role,omitempty"`
	// Availability is the user's availability status in this account.
	Availability AvailabilityStatus `json:"availability,omitempty"`
	// AvailabilityStatus is the current availability status field.
	AvailabilityStatus AvailabilityStatus `json:"availability_status,omitempty"`
	// AutoOffline reports whether auto-offline is enabled for this user.
	AutoOffline bool `json:"auto_offline,omitempty"`
	// Status is the account status (for example, "active").
	Status string `json:"status,omitempty"`
	// ActiveAt is when the user was last active in this account.
	ActiveAt Timestamp `json:"active_at,omitzero"`
	// CustomRoleID is the assigned custom role identifier when present.
	CustomRoleID *int64 `json:"custom_role_id,omitempty"`
	// CustomRole holds raw custom role details when present.
	CustomRole json.RawMessage `json:"custom_role,omitempty"`
	// Permissions lists granted permission keys for this account.
	Permissions []string `json:"permissions,omitempty"`
}

// Profile represents the authenticated Chatwoot user profile.
type Profile struct {
	// ID is the user identifier.
	ID int64 `json:"id"`
	// AccessToken is the user's API token when included by the server.
	AccessToken Secret `json:"access_token,omitzero"`
	// AccountID is the active account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// AvailableName is the public display name shown to contacts.
	AvailableName string `json:"available_name,omitempty"`
	// AvatarURL is the URL of the user's avatar image.
	AvatarURL string `json:"avatar_url,omitempty"`
	// Thumbnail is the user's thumbnail image URL when returned in conversation metadata.
	Thumbnail string `json:"thumbnail,omitempty"`
	// AutoOffline reports whether the agent automatically goes offline.
	AutoOffline bool `json:"auto_offline,omitempty"`
	// AvailabilityStatus is the agent's current availability status.
	AvailabilityStatus string `json:"availability_status,omitempty"`
	// CustomRoleID is the optional custom role identifier.
	CustomRoleID *int64 `json:"custom_role_id,omitempty"`
	// Confirmed reports whether the user's email address is confirmed.
	Confirmed bool `json:"confirmed,omitempty"`
	// DisplayName is the optional display name.
	DisplayName string `json:"display_name,omitempty"`
	// Email is the user's email address.
	Email string `json:"email,omitempty"`
	// MessageSignature is the optional signature appended to outgoing messages.
	MessageSignature string `json:"message_signature,omitempty"`
	// Name is the user's full name.
	Name string `json:"name,omitempty"`
	// Provider is the authentication provider (for example, "email").
	Provider string `json:"provider,omitempty"`
	// PubSubToken is the token used to subscribe to Action Cable real-time events.
	PubSubToken Secret `json:"pubsub_token,omitzero"`
	// HMACIdentifier is the user HMAC identifier returned by Chatwoot (protected as Secret).
	HMACIdentifier Secret `json:"hmac_identifier,omitzero"`
	// InviterID is the identifier of the user who invited this user, if any.
	InviterID *int64 `json:"inviter_id,omitempty"`
	// Type is the Chatwoot user class/type (for example, "User" or "SuperAdmin").
	Type string `json:"type,omitempty"`
	// Role is the user's role in the current account.
	Role AgentRole `json:"role,omitempty"`
	// UIFlags holds raw UI preference flags returned by the server.
	UIFlags json.RawMessage `json:"ui_settings,omitempty"`
	// CustomAttributes holds custom user attributes.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
	// UID is the unique user identifier (typically the email address).
	UID string `json:"uid,omitempty"`
	// Accounts lists all accounts accessible by this user.
	Accounts []ProfileAccount `json:"accounts,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [Profile] fields and preserves unknown JSON keys in Extra.
func (p *Profile) UnmarshalJSON(data []byte) error {
	type alias Profile
	return unmarshalWithExtra(data, (*alias)(p), &p.Extra)
}

// MarshalJSON encodes known [Profile] fields merged with unknown fields preserved in Extra.
func (p Profile) MarshalJSON() ([]byte, error) {
	type alias Profile
	return marshalWithExtra(alias(p), p.Extra)
}

// ProfileUpdate holds partial update fields for [ProfileService.Update].
type ProfileUpdate struct {
	// Name updates the user's full name.
	Name *string `json:"name,omitempty"`
	// DisplayName updates the public display name.
	DisplayName *string `json:"display_name,omitempty"`
	// Email updates the user's email address.
	Email *string `json:"email,omitempty"`
	// PhoneNumber updates the user's phone number.
	PhoneNumber *string `json:"phone_number,omitempty"`
	// MessageSignature updates the outgoing message signature.
	MessageSignature *string `json:"message_signature,omitempty"`
	// UISettings updates user interface preference flags.
	UISettings map[string]any `json:"ui_settings,omitempty"`
	// Password updates the user's password (wrapped in [Secret] so it is never
	// leaked in logs, fmt output, or local JSON marshaling).
	Password Secret `json:"password,omitzero"`
	// PasswordConfirmation confirms Password when changing passwords (wrapped in
	// [Secret] so it is never leaked in logs, fmt output, or local JSON marshaling).
	PasswordConfirmation Secret `json:"password_confirmation,omitzero"`
	// CurrentPassword is required when changing Password (wrapped in [Secret] so
	// it is never leaked in logs, fmt output, or local JSON marshaling).
	CurrentPassword Secret `json:"current_password,omitzero"`
	// Profile optionally wraps nested profile fields when required by Chatwoot.
	Profile *ProfileUpdate `json:"profile,omitempty"`
}

// profileUpdateWire reveals [Secret] password fields only when marshaling the
// outgoing PUT /api/v1/profile HTTP request body.
type profileUpdateWire struct {
	// ProfileUpdate embeds all non-secret profile update fields.
	ProfileUpdate
	// Password is the revealed new password.
	Password string `json:"password,omitempty"`
	// PasswordConfirmation is the revealed password confirmation.
	PasswordConfirmation string `json:"password_confirmation,omitempty"`
	// CurrentPassword is the revealed current password.
	CurrentPassword string `json:"current_password,omitempty"`
	// Profile is the recursively wire-encoded nested profile object.
	Profile *profileUpdateWire `json:"profile,omitempty"`
}

// toWireProfileUpdate converts in into an outgoing wire payload revealing
// [Secret] password fields for HTTP transmission only.
func toWireProfileUpdate(in ProfileUpdate) profileUpdateWire {
	w := profileUpdateWire{
		ProfileUpdate:        in,
		Password:             in.Password.Reveal(),
		PasswordConfirmation: in.PasswordConfirmation.Reveal(),
		CurrentPassword:      in.CurrentPassword.Reveal(),
	}
	if in.Profile != nil {
		nested := toWireProfileUpdate(*in.Profile)
		w.Profile = &nested
	}
	return w
}

// Get retrieves the authenticated user's profile (GET /api/v1/profile).
func (s *ProfileService) Get(ctx context.Context) (Profile, *Response, error) {
	var out Profile
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "profile"},
	}, &out)
	if err != nil {
		return Profile{}, resp, err
	}
	return out, resp, nil
}

// profileUpdateSecrets collects revealed [Secret] password values from in.
func profileUpdateSecrets(in ProfileUpdate) []string {
	out := []string{
		in.Password.Reveal(),
		in.PasswordConfirmation.Reveal(),
		in.CurrentPassword.Reveal(),
	}
	if in.Profile != nil {
		out = append(out, profileUpdateSecrets(*in.Profile)...)
	}
	return out
}

// Update modifies the authenticated user's profile (PUT /api/v1/profile).
// This write operation is never retried automatically on failure.
func (s *ProfileService) Update(ctx context.Context, in ProfileUpdate) (Profile, *Response, error) {
	var out Profile
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"api", "v1", "profile"},
		body:         toWireProfileUpdate(in),
		secrets:      profileUpdateSecrets(in),
	}, &out)
	if err != nil {
		return Profile{}, resp, err
	}
	return out, resp, nil
}

// UpdateAvatar streams a new avatar image for the authenticated user using
// multipart/form-data (PUT /api/v1/profile).
// This write operation is never retried automatically on failure.
func (s *ProfileService) UpdateAvatar(ctx context.Context, avatar Attachment, fields map[string]string) (Profile, *Response, error) {
	var formFields []multipartField
	for k, v := range fields {
		formFields = append(formFields, multipartField{name: k, value: v})
	}
	var out Profile
	resp, err := s.transport.doMultipart(
		ctx,
		http.MethodPut,
		[]string{"api", "v1", "profile"},
		formFields,
		[]multipartFile{{fieldName: "avatar", attachment: avatar}},
		&out,
	)
	if err != nil {
		return Profile{}, resp, err
	}
	return out, resp, nil
}
