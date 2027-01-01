package chatwoot

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
)

// MessagesService handles Application API message endpoints
// (/api/v1/accounts/{account_id}/conversations/{conversation_id}/messages).
type MessagesService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}

// MessageAttachment represents a media attachment returned on a [Message].
type MessageAttachment struct {
	// ID is the attachment identifier.
	ID int64 `json:"id"`
	// AccountID is the owning account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// MessageID is the owning message identifier.
	MessageID int64 `json:"message_id,omitempty"`
	// FileType is the media category (for example, "image", "file", "audio").
	FileType string `json:"file_type,omitempty"`
	// DataURL is the downloadable URL for the attachment.
	DataURL string `json:"data_url,omitempty"`
	// ThumbURL is an optional thumbnail URL.
	ThumbURL string `json:"thumb_url,omitempty"`
	// Extension is the file extension when provided.
	Extension string `json:"extension,omitempty"`
	// FallbackTitle is the fallback title for link/location attachments.
	FallbackTitle string `json:"fallback_title,omitempty"`
	// FileSize is the file size in bytes.
	FileSize int64 `json:"file_size,omitempty"`
	// Width is the image/video width in pixels when applicable.
	Width *int `json:"width,omitempty"`
	// Height is the image/video height in pixels when applicable.
	Height *int `json:"height,omitempty"`
	// CoordinatesLat is the latitude for location attachments.
	CoordinatesLat *float64 `json:"coordinates_lat,omitempty"`
	// CoordinatesLong is the longitude for location attachments.
	CoordinatesLong *float64 `json:"coordinates_long,omitempty"`
	// TranscribedText holds audio transcription text when available.
	TranscribedText string `json:"transcribed_text,omitempty"`
	// Meta holds raw attachment metadata.
	Meta json.RawMessage `json:"meta,omitempty"`
}

// MessageContentAttributes holds structured attributes on a [Message] such as
// reply correlation.
type MessageContentAttributes struct {
	// InReplyTo is the replied-to message identifier when present.
	InReplyTo *string `json:"in_reply_to,omitempty"`
	// InReplyToExternalID is the external provider message ID being replied to.
	InReplyToExternalID *string `json:"in_reply_to_external_id,omitempty"`
	// Deleted reports whether the message was soft-deleted.
	Deleted bool `json:"deleted,omitempty"`
}

// TemplateHeaderParams describes media header parameters for a WhatsApp
// template message.
type TemplateHeaderParams struct {
	// MediaType is the media category ("image", "video", or "document").
	MediaType string `json:"media_type,omitempty"`
	// MediaURL is the publicly accessible media URL.
	MediaURL string `json:"media_url,omitempty"`
}

// TemplateButtonParam describes one interactive button parameter in a WhatsApp
// template message.
type TemplateButtonParam struct {
	// Type is the button parameter type (for example, "url" or "copy_code").
	Type string `json:"type,omitempty"`
	// Parameter is the dynamic parameter value for the button.
	Parameter string `json:"parameter,omitempty"`
}

// TemplateProcessedParams holds component variable values for a WhatsApp
// template message or campaign.
type TemplateProcessedParams struct {
	// Body maps placeholder keys (for example, "1", "2") to string values.
	Body map[string]string `json:"body,omitempty"`
	// Header holds optional media header parameters.
	Header *TemplateHeaderParams `json:"header,omitempty"`
	// Buttons holds optional interactive button parameters.
	Buttons []TemplateButtonParam `json:"buttons,omitempty"`
	// Footer maps optional footer placeholder keys to string values.
	Footer map[string]string `json:"footer,omitempty"`
}

// TemplateParams configures a WhatsApp template on [MessageCreate],
// [ConversationInitialMessage], [CampaignCreate], and [CampaignUpdate].
type TemplateParams struct {
	// Name is the approved WhatsApp template name.
	Name string `json:"name"`
	// Category is the template category (for example, "UTILITY", "MARKETING").
	Category string `json:"category,omitempty"`
	// Language is the template BCP-47 language code (for example, "pt_BR").
	Language string `json:"language"`
	// Namespace is the optional WhatsApp template namespace.
	Namespace string `json:"namespace,omitempty"`
	// ContentMode optionally selects the template content rendering mode.
	ContentMode *string `json:"content_mode,omitempty"`
	// ProcessedParams holds variable values organized by template component.
	ProcessedParams *TemplateProcessedParams `json:"processed_params,omitempty"`
}

// Message represents a single Chatwoot message.
type Message struct {
	// ID is the message identifier.
	ID int64 `json:"id"`
	// Content is the textual body of the message.
	Content string `json:"content,omitempty"`
	// AccountID is the owning account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// InboxID is the owning inbox identifier.
	InboxID int64 `json:"inbox_id,omitempty"`
	// ConversationID is the owning conversation identifier.
	ConversationID int64 `json:"conversation_id,omitempty"`
	// MessageType is the direction/type (tolerates both integer and string encodings).
	MessageType MessageType `json:"message_type,omitempty"`
	// ContentType is the message rendering type (for example, "text", "input_select").
	ContentType string `json:"content_type,omitempty"`
	// ContentAttributes holds structured message attributes such as reply links.
	ContentAttributes *MessageContentAttributes `json:"content_attributes,omitempty"`
	// Private reports whether this message is an internal note invisible to contacts.
	Private bool `json:"private,omitempty"`
	// Status is the delivery status (for example, "sent", "delivered", "read", "failed").
	Status string `json:"status,omitempty"`
	// SourceID is the channel-specific external message identifier.
	SourceID string `json:"source_id,omitempty"`
	// EchoID is the client correlation identifier echoed back in real-time events.
	EchoID string `json:"echo_id,omitempty"`
	// ProcessedMessageContent holds the processed/rendered message content.
	ProcessedMessageContent string `json:"processed_message_content,omitempty"`
	// SenderType identifies the sender class (for example, "User", "Contact", "AgentBot").
	SenderType string `json:"sender_type,omitempty"`
	// SenderID is the numeric identifier of the sender when present.
	SenderID *int64 `json:"sender_id,omitempty"`
	// AdditionalAttributes holds additional message metadata.
	AdditionalAttributes map[string]any `json:"additional_attributes,omitempty"`
	// Conversation holds raw conversation summary when embedded on message responses.
	Conversation json.RawMessage `json:"conversation,omitempty"`
	// ExternalSourceIDs holds raw external provider message identifiers.
	ExternalSourceIDs json.RawMessage `json:"external_source_ids,omitempty"`
	// Sentiment holds raw message sentiment analysis metadata.
	Sentiment json.RawMessage `json:"sentiment,omitempty"`
	// Attachment holds a single attachment object when returned by certain endpoints.
	Attachment json.RawMessage `json:"attachment,omitempty"`
	// Sender holds raw polymorphic sender metadata (contact, agent, or bot).
	// Use [Message.DecodeSenderContact], [Message.DecodeSenderAgent], or
	// [Message.DecodeSenderBot] to decode the concrete sender variant.
	Sender json.RawMessage `json:"sender,omitempty"`
	// Attachments lists media attachments associated with this message.
	Attachments []MessageAttachment `json:"attachments,omitempty"`
	// CreatedAt is when the message was created.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// UpdatedAt is when the message was last updated.
	UpdatedAt Timestamp `json:"updated_at,omitzero"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [Message] fields and preserves unknown JSON keys in Extra.
func (m *Message) UnmarshalJSON(data []byte) error {
	type alias Message
	return unmarshalWithExtra(data, (*alias)(m), &m.Extra)
}

// MarshalJSON encodes known [Message] fields merged with unknown fields preserved in Extra.
func (m Message) MarshalJSON() ([]byte, error) {
	type alias Message
	return marshalWithExtra(alias(m), m.Extra)
}

// DecodeSenderContact decodes the polymorphic [Message.Sender] payload as a
// [Contact].
func (m Message) DecodeSenderContact() (Contact, error) {
	var out Contact
	if len(m.Sender) == 0 {
		return out, nil
	}
	err := json.Unmarshal(m.Sender, &out)
	return out, err
}

// DecodeSenderAgent decodes the polymorphic [Message.Sender] payload as an
// [Agent].
func (m Message) DecodeSenderAgent() (Agent, error) {
	var out Agent
	if len(m.Sender) == 0 {
		return out, nil
	}
	err := json.Unmarshal(m.Sender, &out)
	return out, err
}

// DecodeSenderBot decodes the polymorphic [Message.Sender] payload as an
// [AgentBot].
func (m Message) DecodeSenderBot() (AgentBot, error) {
	var out AgentBot
	if len(m.Sender) == 0 {
		return out, nil
	}
	err := json.Unmarshal(m.Sender, &out)
	return out, err
}

// MessageListOptions configures cursor pagination for [MessagesService.List].
type MessageListOptions struct {
	// Before returns messages older than this message ID.
	Before int64
	// After returns messages newer than this message ID.
	After int64
}

// MessageListResult holds the messages and metadata returned by [MessagesService.List].
type MessageListResult struct {
	// Meta holds conversation, contact, and assignee metadata returned alongside messages.
	Meta *ConversationMeta `json:"meta,omitempty"`
	// Payload contains the returned messages.
	Payload []Message `json:"payload"`
}

// MessageCreate holds JSON parameters for [MessagesService.Create].
type MessageCreate struct {
	// Content is the message text.
	Content string `json:"content"`
	// MessageType is typically [MessageTypeOutgoing] or [MessageTypeIncoming].
	MessageType MessageType `json:"message_type,omitempty"`
	// Private marks the message as an internal note when true.
	Private bool `json:"private,omitempty"`
	// ContentType specifies the message content type (for example, "text").
	ContentType string `json:"content_type,omitempty"`
	// ContentMode optionally selects the rendering mode for the message content.
	ContentMode *string `json:"content_mode,omitempty"`
	// ContentAttributes holds interactive or template attributes.
	ContentAttributes map[string]any `json:"content_attributes,omitempty"`
	// TemplateParams holds WhatsApp/channel template parameters.
	TemplateParams *TemplateParams `json:"template_params,omitempty"`
	// SenderType optionally specifies the sender type (for example, "User" or "AgentBot").
	SenderType string `json:"sender_type,omitempty"`
	// SenderID optionally overrides the sender user ID when permitted.
	SenderID *int64 `json:"sender_id,omitempty"`
	// CampaignID optionally links the message to a campaign.
	CampaignID *int64 `json:"campaign_id,omitempty"`
	// SourceID optionally sets an external channel source identifier.
	SourceID string `json:"source_id,omitempty"`
	// EchoID is an optional client correlation ID.
	EchoID string `json:"echo_id,omitempty"`
}

// MessageUpdate holds parameters for [MessagesService.Update].
type MessageUpdate struct {
	// Status updates the message delivery status (for example, "failed" or "delivered").
	Status string `json:"status,omitempty"`
	// ExternalError records an optional delivery failure reason.
	ExternalError string `json:"external_error,omitempty"`
}

// List retrieves messages in conversationID using optional before/after cursors
// (GET /api/v1/accounts/{account_id}/conversations/{conversation_id}/messages).
func (s *MessagesService) List(ctx context.Context, accountID, conversationID int64, opts MessageListOptions) (MessageListResult, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return MessageListResult{}, nil, err
	}
	convSeg, err := formatID("conversation_id", conversationID)
	if err != nil {
		return MessageListResult{}, nil, err
	}
	q := url.Values{}
	if opts.Before > 0 {
		q.Set("before", strconv.FormatInt(opts.Before, 10))
	}
	if opts.After > 0 {
		q.Set("after", strconv.FormatInt(opts.After, 10))
	}
	var out MessageListResult
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "conversations", convSeg, "messages"},
		query:        q,
	}, &out)
	if err != nil {
		return MessageListResult{}, resp, err
	}
	return out, resp, nil
}

// Create sends a new JSON message in conversationID
// (POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/messages).
// WARNING: When Private is false, this operation sends a message to external
// contacts. It is never retried automatically on failure.
func (s *MessagesService) Create(ctx context.Context, accountID, conversationID int64, in MessageCreate) (Message, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Message{}, nil, err
	}
	convSeg, err := formatID("conversation_id", conversationID)
	if err != nil {
		return Message{}, nil, err
	}
	var out Message
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "conversations", convSeg, "messages"},
		body:         in,
	}, &out)
	if err != nil {
		return Message{}, resp, err
	}
	return out, resp, nil
}

// CreateWithAttachments streams a message with one or more file attachments
// using multipart/form-data
// (POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/messages).
// WARNING: When Private is false, this operation sends a message and files to
// external contacts. It is never retried automatically on failure.
func (s *MessagesService) CreateWithAttachments(ctx context.Context, accountID, conversationID int64, in MessageCreate, attachments []Attachment) (Message, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Message{}, nil, err
	}
	convSeg, err := formatID("conversation_id", conversationID)
	if err != nil {
		return Message{}, nil, err
	}
	var fields []multipartField
	if in.Content != "" {
		fields = append(fields, multipartField{name: "content", value: in.Content})
	}
	if in.MessageType != "" {
		fields = append(fields, multipartField{name: "message_type", value: string(in.MessageType)})
	}
	if in.Private {
		fields = append(fields, multipartField{name: "private", value: "true"})
	}
	if in.ContentType != "" {
		fields = append(fields, multipartField{name: "content_type", value: in.ContentType})
	}
	if in.EchoID != "" {
		fields = append(fields, multipartField{name: "echo_id", value: in.EchoID})
	}
	files := make([]multipartFile, 0, len(attachments))
	for _, a := range attachments {
		files = append(files, multipartFile{fieldName: "attachments[]", attachment: a})
	}
	var out Message
	resp, err := s.transport.doMultipart(
		ctx,
		http.MethodPost,
		[]string{"api", "v1", "accounts", accSeg, "conversations", convSeg, "messages"},
		fields,
		files,
		&out,
	)
	if err != nil {
		return Message{}, resp, err
	}
	return out, resp, nil
}

// Update updates a message's status
// (PATCH /api/v1/accounts/{account_id}/conversations/{conversation_id}/messages/{message_id}).
// This write operation is never retried automatically on failure.
func (s *MessagesService) Update(ctx context.Context, accountID, conversationID, messageID int64, in MessageUpdate) (Message, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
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
		pathSegments: []string{"api", "v1", "accounts", accSeg, "conversations", convSeg, "messages", msgSeg},
		body:         in,
	}, &out)
	if err != nil {
		return Message{}, resp, err
	}
	return out, resp, nil
}

// Delete removes messageID from conversationID
// (DELETE /api/v1/accounts/{account_id}/conversations/{conversation_id}/messages/{message_id}).
// WARNING: This destructive operation deletes message content and is never
// retried automatically on failure.
func (s *MessagesService) Delete(ctx context.Context, accountID, conversationID, messageID int64) (*Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, err
	}
	convSeg, err := formatID("conversation_id", conversationID)
	if err != nil {
		return nil, err
	}
	msgSeg, err := formatID("message_id", messageID)
	if err != nil {
		return nil, err
	}
	return s.transport.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "conversations", convSeg, "messages", msgSeg},
	}, nil)
}
