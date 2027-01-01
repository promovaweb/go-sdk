package chatwoot

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// PublicInboxesService handles Client API inbox endpoints
// (/public/api/v1/inboxes/{inbox_identifier}).
type PublicInboxesService struct {
	// transport executes unauthenticated Client API HTTP requests.
	transport *transport
}

// PublicInbox represents public inbox metadata returned by the Client API.
type PublicInbox struct {
	// Identifier is the public inbox identifier.
	Identifier string `json:"identifier,omitempty"`
	// Name is the inbox display name.
	Name string `json:"name,omitempty"`
	// Timezone is the configured inbox timezone.
	Timezone string `json:"timezone,omitempty"`
	// WorkingHours holds the structured working hours schedule entries.
	WorkingHours []WorkingHour `json:"working_hours,omitempty"`
	// WorkingHoursEnabled reports whether working hours are enabled.
	WorkingHoursEnabled bool `json:"working_hours_enabled,omitempty"`
	// CSATSurveyEnabled reports whether CSAT surveys are enabled.
	CSATSurveyEnabled bool `json:"csat_survey_enabled,omitempty"`
	// GreetingEnabled reports whether a greeting message is active.
	GreetingEnabled bool `json:"greeting_enabled,omitempty"`
	// IdentityValidationEnabled reports whether HMAC identity validation is required.
	IdentityValidationEnabled bool `json:"identity_validation_enabled,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [PublicInbox] fields and preserves unknown JSON keys in Extra.
func (p *PublicInbox) UnmarshalJSON(data []byte) error {
	type alias PublicInbox
	return unmarshalWithExtra(data, (*alias)(p), &p.Extra)
}

// MarshalJSON encodes known [PublicInbox] fields merged with unknown fields preserved in Extra.
func (p PublicInbox) MarshalJSON() ([]byte, error) {
	type alias PublicInbox
	return marshalWithExtra(alias(p), p.Extra)
}

// Get retrieves public inbox details
// (GET /public/api/v1/inboxes/{inbox_identifier}).
func (s *PublicInboxesService) Get(ctx context.Context, inboxIdentifier string) (PublicInbox, *Response, error) {
	if err := requireNonEmpty("inbox_identifier", inboxIdentifier); err != nil {
		return PublicInbox{}, nil, err
	}
	var out PublicInbox
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"public", "api", "v1", "inboxes", inboxIdentifier},
	}, &out)
	if err != nil {
		return PublicInbox{}, resp, err
	}
	return out, resp, nil
}

// PublicContactsService handles Client API contact endpoints
// (/public/api/v1/inboxes/{inbox_identifier}/contacts).
type PublicContactsService struct {
	// transport executes unauthenticated Client API HTTP requests.
	transport *transport
}

// PublicCallOptions holds optional query parameters accepted by Client API
// endpoints, such as the HMAC identifier_hash when identity validation is
// enabled on the inbox.
type PublicCallOptions struct {
	// IdentifierHash is the HMAC-SHA256 digest computed via [ComputeIdentifierHash].
	IdentifierHash string
}

// applyPublicOptions encodes optional Client API query parameters into q.
func applyPublicOptions(q url.Values, opts []PublicCallOptions) url.Values {
	for _, o := range opts {
		if o.IdentifierHash != "" {
			if q == nil {
				q = url.Values{}
			}
			q.Set("identifier_hash", o.IdentifierHash)
		}
	}
	return q
}

// PublicContact represents a contact in the Chatwoot Client API.
type PublicContact struct {
	// ID is the numeric contact identifier.
	ID int64 `json:"id,omitempty"`
	// AccountID is the owning account identifier when returned.
	AccountID int64 `json:"account_id,omitempty"`
	// SourceID is the contact_identifier used in subsequent Client API paths.
	SourceID string `json:"source_id,omitempty"`
	// Identifier is the external unique identifier for the contact.
	Identifier string `json:"identifier,omitempty"`
	// Name is the contact's name.
	Name string `json:"name,omitempty"`
	// MiddleName is the contact's middle name.
	MiddleName string `json:"middle_name,omitempty"`
	// LastName is the contact's last name.
	LastName string `json:"last_name,omitempty"`
	// Email is the contact's email address.
	Email string `json:"email,omitempty"`
	// PhoneNumber is the contact's phone number.
	PhoneNumber string `json:"phone_number,omitempty"`
	// Blocked reports whether the contact is blocked.
	Blocked bool `json:"blocked,omitempty"`
	// ContactType identifies the contact category (for example, "visitor", "lead", "customer").
	ContactType string `json:"contact_type,omitempty"`
	// CompanyID is the associated company identifier when present.
	CompanyID *int64 `json:"company_id,omitempty"`
	// CountryCode is the ISO country code for the contact.
	CountryCode string `json:"country_code,omitempty"`
	// Location is the contact's geographic location string.
	Location string `json:"location,omitempty"`
	// LabelList lists label titles attached to the contact.
	LabelList []string `json:"label_list,omitempty"`
	// PubSubToken is the Action Cable token for this contact's live events.
	PubSubToken Secret `json:"pubsub_token,omitzero"`
	// AdditionalAttributes holds extra channel metadata.
	AdditionalAttributes map[string]any `json:"additional_attributes,omitempty"`
	// CustomAttributes holds custom attribute values.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
	// CreatedAt is when the contact was created.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// UpdatedAt is when the contact was last updated.
	UpdatedAt Timestamp `json:"updated_at,omitzero"`
	// LastActivityAt is when the contact was last active.
	LastActivityAt Timestamp `json:"last_activity_at,omitzero"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [PublicContact] fields and preserves unknown JSON keys in Extra.
func (p *PublicContact) UnmarshalJSON(data []byte) error {
	type alias PublicContact
	return unmarshalWithExtra(data, (*alias)(p), &p.Extra)
}

// MarshalJSON encodes known [PublicContact] fields merged with unknown fields preserved in Extra.
func (p PublicContact) MarshalJSON() ([]byte, error) {
	type alias PublicContact
	return marshalWithExtra(alias(p), p.Extra)
}

// PublicContactCreate holds input fields for [PublicContactsService.Create].
type PublicContactCreate struct {
	// Identifier is an optional external identifier for the contact.
	Identifier *string `json:"identifier,omitempty"`
	// IdentifierHash is the HMAC hash when identity validation is enabled on the inbox.
	IdentifierHash *string `json:"identifier_hash,omitempty"`
	// Email is the contact's email address.
	Email *string `json:"email,omitempty"`
	// Name is the contact's display name.
	Name *string `json:"name,omitempty"`
	// Avatar sets an optional avatar payload or URL.
	Avatar *string `json:"avatar,omitempty"`
	// PhoneNumber is the contact's phone number.
	PhoneNumber *string `json:"phone_number,omitempty"`
	// AvatarURL sets an avatar image URL.
	AvatarURL *string `json:"avatar_url,omitempty"`
	// CustomAttributes attaches custom attributes to the contact.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
}

// PublicContactUpdate holds partial update fields for [PublicContactsService.Update].
type PublicContactUpdate struct {
	// Identifier updates the external identifier.
	Identifier *string `json:"identifier,omitempty"`
	// IdentifierHash provides the HMAC hash for identity validation.
	IdentifierHash *string `json:"identifier_hash,omitempty"`
	// Email updates the contact's email address.
	Email *string `json:"email,omitempty"`
	// Name updates the contact's display name.
	Name *string `json:"name,omitempty"`
	// PhoneNumber updates the contact's phone number.
	PhoneNumber *string `json:"phone_number,omitempty"`
	// Avatar sets an avatar payload or URL on contact update.
	Avatar *string `json:"avatar,omitempty"`
	// AvatarURL updates the avatar image URL.
	AvatarURL *string `json:"avatar_url,omitempty"`
	// CustomAttributes updates custom attributes.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
}

// Create creates a new Client API contact in inboxIdentifier
// (POST /public/api/v1/inboxes/{inbox_identifier}/contacts).
// This write operation is never retried automatically on failure.
func (s *PublicContactsService) Create(ctx context.Context, inboxIdentifier string, in PublicContactCreate) (PublicContact, *Response, error) {
	if err := requireNonEmpty("inbox_identifier", inboxIdentifier); err != nil {
		return PublicContact{}, nil, err
	}
	var out PublicContact
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"public", "api", "v1", "inboxes", inboxIdentifier, "contacts"},
		body:         in,
	}, &out)
	if err != nil {
		return PublicContact{}, resp, err
	}
	return out, resp, nil
}

// Get retrieves contactIdentifier in inboxIdentifier
// (GET /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}).
func (s *PublicContactsService) Get(ctx context.Context, inboxIdentifier, contactIdentifier string) (PublicContact, *Response, error) {
	if err := requireNonEmpty("inbox_identifier", inboxIdentifier); err != nil {
		return PublicContact{}, nil, err
	}
	if err := requireNonEmpty("contact_identifier", contactIdentifier); err != nil {
		return PublicContact{}, nil, err
	}
	var out PublicContact
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"public", "api", "v1", "inboxes", inboxIdentifier, "contacts", contactIdentifier},
	}, &out)
	if err != nil {
		return PublicContact{}, resp, err
	}
	return out, resp, nil
}

// Update modifies contactIdentifier in inboxIdentifier
// (PATCH /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}).
// This write operation is never retried automatically on failure.
func (s *PublicContactsService) Update(ctx context.Context, inboxIdentifier, contactIdentifier string, in PublicContactUpdate) (PublicContact, *Response, error) {
	if err := requireNonEmpty("inbox_identifier", inboxIdentifier); err != nil {
		return PublicContact{}, nil, err
	}
	if err := requireNonEmpty("contact_identifier", contactIdentifier); err != nil {
		return PublicContact{}, nil, err
	}
	var out PublicContact
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"public", "api", "v1", "inboxes", inboxIdentifier, "contacts", contactIdentifier},
		body:         in,
	}, &out)
	if err != nil {
		return PublicContact{}, resp, err
	}
	return out, resp, nil
}

// PublicConversationsService handles Client API conversation endpoints
// (/public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations).
type PublicConversationsService struct {
	// transport executes unauthenticated Client API HTTP requests.
	transport *transport
}

// PublicConversation represents a conversation returned by the Client API.
type PublicConversation struct {
	// ID is the conversation identifier.
	ID int64 `json:"id"`
	// UUID is the conversation UUID.
	UUID string `json:"uuid,omitempty"`
	// InboxID is the owning inbox identifier.
	InboxID int64 `json:"inbox_id,omitempty"`
	// Status is the conversation status.
	Status ConversationStatus `json:"status,omitempty"`
	// Messages lists messages embedded in the conversation payload.
	Messages []Message `json:"messages,omitempty"`
	// Contact holds the contact details returned by the Client API.
	Contact *PublicContact `json:"contact,omitempty"`
	// CustomAttributes holds custom attributes attached to the conversation.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
	// AgentLastSeenAt is when an agent last viewed the conversation.
	AgentLastSeenAt Timestamp `json:"agent_last_seen_at,omitzero"`
	// ContactLastSeenAt is when the contact last viewed the conversation.
	ContactLastSeenAt Timestamp `json:"contact_last_seen_at,omitzero"`
	// CreatedAt is when the conversation was created.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [PublicConversation] fields and preserves unknown JSON keys in Extra.
func (p *PublicConversation) UnmarshalJSON(data []byte) error {
	type alias PublicConversation
	return unmarshalWithExtra(data, (*alias)(p), &p.Extra)
}

// MarshalJSON encodes known [PublicConversation] fields merged with unknown fields preserved in Extra.
func (p PublicConversation) MarshalJSON() ([]byte, error) {
	type alias PublicConversation
	return marshalWithExtra(alias(p), p.Extra)
}

// PublicConversationCreate holds optional fields for [PublicConversationsService.Create].
type PublicConversationCreate struct {
	// CustomAttributes attaches custom attributes to the new conversation.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
}

// List lists all conversations for contactIdentifier
// (GET /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations).
func (s *PublicConversationsService) List(ctx context.Context, inboxIdentifier, contactIdentifier string, opts ...PublicCallOptions) ([]PublicConversation, *Response, error) {
	if err := requireNonEmpty("inbox_identifier", inboxIdentifier); err != nil {
		return nil, nil, err
	}
	if err := requireNonEmpty("contact_identifier", contactIdentifier); err != nil {
		return nil, nil, err
	}
	var out []PublicConversation
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"public", "api", "v1", "inboxes", inboxIdentifier, "contacts", contactIdentifier, "conversations"},
		query:        applyPublicOptions(nil, opts),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// Create creates a new conversation for contactIdentifier
// (POST /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations).
// WARNING: Starting a conversation notifies agents and triggers automations.
// This operation is never retried automatically on failure.
func (s *PublicConversationsService) Create(ctx context.Context, inboxIdentifier, contactIdentifier string, in PublicConversationCreate, opts ...PublicCallOptions) (PublicConversation, *Response, error) {
	if err := requireNonEmpty("inbox_identifier", inboxIdentifier); err != nil {
		return PublicConversation{}, nil, err
	}
	if err := requireNonEmpty("contact_identifier", contactIdentifier); err != nil {
		return PublicConversation{}, nil, err
	}
	var out PublicConversation
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"public", "api", "v1", "inboxes", inboxIdentifier, "contacts", contactIdentifier, "conversations"},
		query:        applyPublicOptions(nil, opts),
		body:         in,
	}, &out)
	if err != nil {
		return PublicConversation{}, resp, err
	}
	return out, resp, nil
}

// Get retrieves a single conversation for contactIdentifier
// (GET /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}).
func (s *PublicConversationsService) Get(ctx context.Context, inboxIdentifier, contactIdentifier string, conversationID int64, opts ...PublicCallOptions) (PublicConversation, *Response, error) {
	if err := requireNonEmpty("inbox_identifier", inboxIdentifier); err != nil {
		return PublicConversation{}, nil, err
	}
	if err := requireNonEmpty("contact_identifier", contactIdentifier); err != nil {
		return PublicConversation{}, nil, err
	}
	convSeg, err := formatID("conversation_id", conversationID)
	if err != nil {
		return PublicConversation{}, nil, err
	}
	var out PublicConversation
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"public", "api", "v1", "inboxes", inboxIdentifier, "contacts", contactIdentifier, "conversations", convSeg},
		query:        applyPublicOptions(nil, opts),
	}, &out)
	if err != nil {
		return PublicConversation{}, resp, err
	}
	return out, resp, nil
}

// ToggleStatus resolves or toggles the status of conversationID
// (POST /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}/toggle_status).
// This write operation is never retried automatically on failure.
func (s *PublicConversationsService) ToggleStatus(ctx context.Context, inboxIdentifier, contactIdentifier string, conversationID int64, opts ...PublicCallOptions) (PublicConversation, *Response, error) {
	if err := requireNonEmpty("inbox_identifier", inboxIdentifier); err != nil {
		return PublicConversation{}, nil, err
	}
	if err := requireNonEmpty("contact_identifier", contactIdentifier); err != nil {
		return PublicConversation{}, nil, err
	}
	convSeg, err := formatID("conversation_id", conversationID)
	if err != nil {
		return PublicConversation{}, nil, err
	}
	var out PublicConversation
	resp, err := s.transport.do(ctx, requestOptions{
		method:         http.MethodPost,
		pathSegments:   []string{"public", "api", "v1", "inboxes", inboxIdentifier, "contacts", contactIdentifier, "conversations", convSeg, "toggle_status"},
		query:          applyPublicOptions(nil, opts),
		allowEmptyBody: true,
	}, &out)
	if err != nil {
		return PublicConversation{}, resp, err
	}
	return out, resp, nil
}

// ToggleTyping sets the typing indicator for conversationID
// (POST /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}/toggle_typing).
// This write operation is never retried automatically on failure.
func (s *PublicConversationsService) ToggleTyping(ctx context.Context, inboxIdentifier, contactIdentifier string, conversationID int64, status TypingStatus, opts ...PublicCallOptions) (*Response, error) {
	if err := requireNonEmpty("inbox_identifier", inboxIdentifier); err != nil {
		return nil, err
	}
	if err := requireNonEmpty("contact_identifier", contactIdentifier); err != nil {
		return nil, err
	}
	convSeg, err := formatID("conversation_id", conversationID)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	if status != "" {
		q.Set("typing_status", string(status))
	}
	q = applyPublicOptions(q, opts)
	return s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"public", "api", "v1", "inboxes", inboxIdentifier, "contacts", contactIdentifier, "conversations", convSeg, "toggle_typing"},
		query:        q,
		body:         map[string]TypingStatus{"typing_status": status},
	}, nil)
}

// UpdateLastSeen marks messages in conversationID as read by the contact
// (POST /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}/update_last_seen).
// This write operation is never retried automatically on failure.
func (s *PublicConversationsService) UpdateLastSeen(ctx context.Context, inboxIdentifier, contactIdentifier string, conversationID int64, opts ...PublicCallOptions) (*Response, error) {
	if err := requireNonEmpty("inbox_identifier", inboxIdentifier); err != nil {
		return nil, err
	}
	if err := requireNonEmpty("contact_identifier", contactIdentifier); err != nil {
		return nil, err
	}
	convSeg, err := formatID("conversation_id", conversationID)
	if err != nil {
		return nil, err
	}
	return s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"public", "api", "v1", "inboxes", inboxIdentifier, "contacts", contactIdentifier, "conversations", convSeg, "update_last_seen"},
		query:        applyPublicOptions(nil, opts),
	}, nil)
}

// PublicMessagesService handles Client API message endpoints
// (/public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}/messages).
type PublicMessagesService struct {
	// transport executes unauthenticated Client API HTTP requests.
	transport *transport
}

// PublicMessageCreate holds input fields for [PublicMessagesService.Create].
type PublicMessageCreate struct {
	// Content is the message text sent by the contact.
	Content string `json:"content"`
	// EchoID is an optional client correlation identifier.
	EchoID string `json:"echo_id,omitempty"`
}

// PublicCSATSurveyResponse holds a contact's CSAT rating and feedback submitted
// via [PublicMessagesService.Update].
type PublicCSATSurveyResponse struct {
	// Rating is the numeric CSAT rating (typically 1-5).
	Rating int `json:"rating"`
	// FeedbackMessage is the optional free-text feedback from the contact.
	FeedbackMessage string `json:"feedback_message,omitempty"`
}

// PublicSubmittedValues holds interactive card or CSAT survey replies submitted
// via [PublicMessagesService.Update].
type PublicSubmittedValues struct {
	// Name is the submitted field name.
	Name string `json:"name,omitempty"`
	// Title is the submitted option title.
	Title string `json:"title,omitempty"`
	// Value is the submitted option value.
	Value string `json:"value,omitempty"`
	// CSATSurveyResponse holds CSAT rating and feedback when answering a CSAT card.
	CSATSurveyResponse *PublicCSATSurveyResponse `json:"csat_survey_response,omitempty"`
}

// PublicMessageUpdate holds input fields for [PublicMessagesService.Update].
type PublicMessageUpdate struct {
	// SubmittedValues stores responses submitted for interactive message cards or CSAT surveys.
	SubmittedValues *PublicSubmittedValues `json:"submitted_values,omitempty"`
}

// List lists all messages in conversationID
// (GET /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}/messages).
func (s *PublicMessagesService) List(ctx context.Context, inboxIdentifier, contactIdentifier string, conversationID int64, opts ...PublicCallOptions) ([]Message, *Response, error) {
	if err := requireNonEmpty("inbox_identifier", inboxIdentifier); err != nil {
		return nil, nil, err
	}
	if err := requireNonEmpty("contact_identifier", contactIdentifier); err != nil {
		return nil, nil, err
	}
	convSeg, err := formatID("conversation_id", conversationID)
	if err != nil {
		return nil, nil, err
	}
	var out []Message
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"public", "api", "v1", "inboxes", inboxIdentifier, "contacts", contactIdentifier, "conversations", convSeg, "messages"},
		query:        applyPublicOptions(nil, opts),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// Create sends a message from contactIdentifier into conversationID
// (POST /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}/messages).
// WARNING: This operation delivers a message into the live conversation and is
// never retried automatically on failure.
func (s *PublicMessagesService) Create(ctx context.Context, inboxIdentifier, contactIdentifier string, conversationID int64, in PublicMessageCreate, opts ...PublicCallOptions) (Message, *Response, error) {
	if err := requireNonEmpty("inbox_identifier", inboxIdentifier); err != nil {
		return Message{}, nil, err
	}
	if err := requireNonEmpty("contact_identifier", contactIdentifier); err != nil {
		return Message{}, nil, err
	}
	convSeg, err := formatID("conversation_id", conversationID)
	if err != nil {
		return Message{}, nil, err
	}
	var out Message
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"public", "api", "v1", "inboxes", inboxIdentifier, "contacts", contactIdentifier, "conversations", convSeg, "messages"},
		query:        applyPublicOptions(nil, opts),
		body:         in,
	}, &out)
	if err != nil {
		return Message{}, resp, err
	}
	return out, resp, nil
}

// Update updates a message (for example, submitting interactive form values)
// (PATCH /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}/messages/{message_id}).
// This write operation is never retried automatically on failure.
func (s *PublicMessagesService) Update(ctx context.Context, inboxIdentifier, contactIdentifier string, conversationID, messageID int64, in PublicMessageUpdate, opts ...PublicCallOptions) (Message, *Response, error) {
	if err := requireNonEmpty("inbox_identifier", inboxIdentifier); err != nil {
		return Message{}, nil, err
	}
	if err := requireNonEmpty("contact_identifier", contactIdentifier); err != nil {
		return Message{}, nil, err
	}
	convSeg, err := formatID("conversation_id", conversationID)
	if err != nil {
		return Message{}, nil, err
	}
	msgSeg, err := formatID("message_id", messageID)
	if err != nil {
		return Message{}, nil, err
	}
	var out Message
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"public", "api", "v1", "inboxes", inboxIdentifier, "contacts", contactIdentifier, "conversations", convSeg, "messages", msgSeg},
		query:        applyPublicOptions(nil, opts),
		body:         in,
	}, &out)
	if err != nil {
		return Message{}, resp, err
	}
	return out, resp, nil
}
