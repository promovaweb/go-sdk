package orkesio

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"iter"
	"net/http"
	"strconv"
	"time"
)

// MessagesService provides message sending, listing, actions, media download,
// delivery receipts, and payment status updates.
type MessagesService struct {
	// client is the parent HTTP client.
	client *Client
}

// Author identifies the sender of a [Message].
type Author struct {
	// ID is the channel sender identifier (JID).
	ID string `json:"id,omitempty"`
	// Phone is the sender phone number, when available.
	Phone string `json:"phone,omitempty"`
	// LID is the WhatsApp linked identifier, when available.
	LID string `json:"lid,omitempty"`
	// Name is the sender display name.
	Name string `json:"name,omitempty"`
	// Username is the sender @username, when available.
	Username string `json:"username,omitempty"`
	// PictureURL is the sender profile picture URL, when available.
	PictureURL string `json:"picture_url,omitempty"`
}

// MessageError describes why an outgoing message failed.
type MessageError struct {
	// Error is the stable machine-readable error code (for example, "expired").
	Error string `json:"error,omitempty"`
	// Message is the human-readable error description.
	Message string `json:"message,omitempty"`
	// Field is the failing input field, when applicable.
	Field string `json:"field,omitempty"`
}

// QuotedMessage summarizes the message replied to by a [Message].
type QuotedMessage struct {
	// ID is the channel identifier of the quoted message.
	ID string `json:"id,omitempty"`
	// Author identifies who wrote the quoted message.
	Author *Author `json:"author,omitempty"`
	// Direction is "in" or "out".
	Direction string `json:"direction,omitempty"`
	// Type is the quoted message type.
	Type string `json:"type,omitempty"`
	// Preview is a short text summary of the quoted message.
	Preview string `json:"preview,omitempty"`
}

// MessageUser identifies the scoped access that sent a message.
type MessageUser struct {
	// ID is the access identifier.
	ID string `json:"id,omitempty"`
	// Name is the access display name.
	Name string `json:"name,omitempty"`
}

// MessageForwardedFrom identifies the original WhatsApp Channel when a
// message was forwarded from a newsletter.
type MessageForwardedFrom struct {
	// NewsletterID is the source newsletter identifier.
	NewsletterID string `json:"newsletter_id,omitempty"`
	// Name is the source newsletter display name.
	Name string `json:"name,omitempty"`
}

// MessageReactionSummary aggregates reactions for a single emoji on a [Message].
type MessageReactionSummary struct {
	// Emoji is the reaction emoji string.
	Emoji string `json:"emoji"`
	// Count is the number of participants who reacted with Emoji.
	Count int `json:"count"`
	// Mine reports whether the inbox account reacted with Emoji.
	Mine bool `json:"mine"`
}

// MessageReferral holds Click-to-WhatsApp ad or post referral metadata on a [Message].
type MessageReferral struct {
	// SourceType is "ad" or "post".
	SourceType string `json:"source_type,omitempty"`
	// SourceID is the Meta ad or post identifier.
	SourceID string `json:"source_id,omitempty"`
	// SourceURL is the ad or post URL.
	SourceURL string `json:"source_url,omitempty"`
	// Headline is the ad headline text.
	Headline string `json:"headline,omitempty"`
	// Body is the ad body text.
	Body string `json:"body,omitempty"`
	// MediaType is "image" or "video".
	MediaType string `json:"media_type,omitempty"`
	// MediaURL is the ad media URL.
	MediaURL string `json:"media_url,omitempty"`
	// ThumbnailURL is the ad thumbnail URL.
	ThumbnailURL string `json:"thumbnail_url,omitempty"`
	// CTWAClID is the Click-to-WhatsApp click identifier.
	CTWAClID string `json:"ctwa_clid,omitempty"`
	// WelcomeMessage is the prefilled welcome message configured on the ad.
	WelcomeMessage string `json:"welcome_message,omitempty"`
}

// MessageWarning holds a non-fatal delivery warning attached to a [Message].
type MessageWarning struct {
	// Error is the machine-readable warning code.
	Error string `json:"error,omitempty"`
	// Message is the human-readable warning explanation.
	Message string `json:"message,omitempty"`
}

// ContactPhone represents one phone entry in a [ContactCard] or [SendContactCard].
// When unmarshaling, it accepts either an object {"number": "...", "wa_id": "..."},
// a plain JSON phone string, or JSON null.
type ContactPhone struct {
	// Number is the phone number with country code.
	Number string `json:"number"`
	// WAID is the WhatsApp account identifier on received contact cards.
	WAID string `json:"wa_id,omitempty"`
}

// UnmarshalJSON decodes either a JSON object, a JSON string, or null into p.
func (p *ContactPhone) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return err
		}
		p.Number = s
		return nil
	}
	type alias ContactPhone
	var aux alias
	if err := json.Unmarshal(trimmed, &aux); err != nil {
		return err
	}
	*p = ContactPhone(aux)
	return nil
}

// ContactCard represents a received contact vCard entry on [Message.Contacts].
type ContactCard struct {
	// Name is the contact display name.
	Name string `json:"name"`
	// Phones lists the contact's phone numbers.
	Phones []ContactPhone `json:"phones,omitempty"`
	// VCard is the raw vCard string when provided by WhatsApp.
	VCard string `json:"vcard,omitempty"`
}

// SendContactCard represents a contact entry sent in "contacts" messages.
type SendContactCard struct {
	// Name is the contact display name.
	Name string `json:"name"`
	// Phones lists the contact's phone numbers.
	Phones []ContactPhone `json:"phones"`
	// Email is an optional contact email address.
	Email string `json:"email,omitempty"`
	// Organization is an optional company or organization name.
	Organization string `json:"organization,omitempty"`
	// URL is an optional contact website URL.
	URL string `json:"url,omitempty"`
}

// MessageChoice represents a choice entry on poll, poll_vote, buttons, list,
// carousel, or location_request messages. For polls, Orkesio encodes choices
// as plain JSON strings; for buttons/lists/carousels, it encodes structured
// objects. Use [NewPollChoice] when constructing poll choices to send.
type MessageChoice struct {
	// ID is the option identifier.
	ID string `json:"id,omitempty"`
	// Title is the displayed choice text (or the poll option string).
	Title string `json:"title,omitempty"`
	// Description is the optional secondary description line on list rows.
	Description string `json:"description,omitempty"`
	// Action is the button action ("reply", "url", "call", or "copy").
	Action string `json:"action,omitempty"`
	// Value is the URL, phone number, or copyable text for Action.
	Value string `json:"value,omitempty"`
	// Section is the list section heading when grouping list rows.
	Section string `json:"section,omitempty"`
	// isString reports whether this choice serializes as a bare JSON string.
	isString bool
}

// NewPollChoice constructs a [MessageChoice] that marshals as a plain JSON
// string, as required by "poll" and "poll_vote" messages.
func NewPollChoice(title string) MessageChoice {
	return MessageChoice{Title: title, isString: true}
}

// UnmarshalJSON decodes a JSON string, an option object, or null into c.
func (c *MessageChoice) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return err
		}
		*c = MessageChoice{Title: s, isString: true}
		return nil
	}
	type alias MessageChoice
	var aux alias
	if err := json.Unmarshal(trimmed, &aux); err != nil {
		return err
	}
	*c = MessageChoice(aux)
	c.isString = false
	return nil
}

// MarshalJSON encodes c as a bare JSON string when created via [NewPollChoice]
// (or decoded from a string), and as an option object otherwise.
func (c MessageChoice) MarshalJSON() ([]byte, error) {
	if c.isString {
		return json.Marshal(c.Title)
	}
	type alias MessageChoice
	return json.Marshal(alias(c))
}

// PollResultOption holds the vote count for one option in [PollResults].
type PollResultOption struct {
	// Name is the poll option text.
	Name string `json:"name"`
	// Count is the number of votes for this option.
	Count int `json:"count"`
}

// PollResults holds live poll vote tallies on [Message.Results].
type PollResults struct {
	// Options lists each poll option with its current vote count.
	Options []PollResultOption `json:"options,omitempty"`
	// MyVote lists the option names selected by the inbox account.
	MyVote []string `json:"my_vote,omitempty"`
}

// MessageRef is a compact reference to another message (poll, event, reaction
// target, pin target, or status update).
type MessageRef struct {
	// ID is the referenced message identifier.
	ID string `json:"id,omitempty"`
	// Author identifies who sent the referenced message, when known.
	Author *Participant `json:"author,omitempty"`
	// Direction is "in" or "out", when known.
	Direction string `json:"direction,omitempty"`
	// Type is the referenced message content type, when known.
	Type string `json:"type,omitempty"`
	// Preview is a short text summary of the referenced message, when known.
	Preview string `json:"preview,omitempty"`
}

// CarouselCard represents a received card in a "carousel" [Message].
type CarouselCard struct {
	// Type is the card header media type ("image", "video", or "document").
	Type string `json:"type,omitempty"`
	// MimeType is the card header media MIME type.
	MimeType string `json:"mime_type,omitempty"`
	// URL is the card header media URL.
	URL string `json:"url,omitempty"`
	// Filename is the document filename when Type is "document".
	Filename string `json:"filename,omitempty"`
	// Text is the card body text.
	Text string `json:"text,omitempty"`
	// Choices lists the action buttons on the card.
	Choices []MessageChoice `json:"choices,omitempty"`
}

// SendCarouselCard represents a card sent in a "carousel" message.
type SendCarouselCard struct {
	// Type is the card header media type ("image", "video", or "document").
	Type string `json:"type,omitempty"`
	// URL is the public media URL for the card header.
	URL string `json:"url,omitempty"`
	// Base64 is the base64-encoded media payload for the card header.
	Base64 string `json:"base64,omitempty"`
	// MimeType specifies the header media MIME type.
	MimeType string `json:"mime_type,omitempty"`
	// Filename specifies the filename when Type is "document".
	Filename string `json:"filename,omitempty"`
	// Thumbnail supplies a base64 thumbnail for the card header.
	Thumbnail string `json:"thumbnail,omitempty"`
	// ViewOnce sends card media as view-once when true.
	ViewOnce *bool `json:"view_once,omitempty"`
	// Text is the card body text.
	Text string `json:"text,omitempty"`
	// Choices lists the action buttons on the card.
	Choices []MessageChoice `json:"choices,omitempty"`
}

// FlowActionPayload holds the screen and free-form data payload of a WhatsApp
// Flow message.
type FlowActionPayload struct {
	// Screen is the initial WhatsApp Flow screen identifier.
	Screen string `json:"screen,omitempty"`
	// Data holds free-form screen parameters passed to the Flow.
	Data map[string]any `json:"data,omitempty"`
}

// MessagePaymentItem represents one line item on a received "payment" [Message].
type MessagePaymentItem struct {
	// Name is the line item label.
	Name string `json:"name"`
	// Quantity is the line item quantity.
	Quantity int `json:"quantity,omitempty"`
	// Amount is the line item amount as a decimal number without float64.
	Amount *DecimalAmount `json:"amount,omitempty"`
}

// SendPollRef identifies the target poll when sending a "poll_vote" message.
type SendPollRef struct {
	// ID is the message ID of the poll being voted on.
	ID string `json:"id"`
}

// SendStickerItem represents one sticker inside a "sticker_pack" message.
type SendStickerItem struct {
	// URL is the public sticker image URL.
	URL string `json:"url,omitempty"`
	// Base64 is the base64-encoded sticker image payload.
	Base64 string `json:"base64,omitempty"`
	// Emojis lists up to 3 representative emojis for the sticker.
	Emojis []string `json:"emojis,omitempty"`
}

// PaymentItems decodes [Message.Items] as payment line items (for messages of
// Type "payment"). Returns nil, nil when Items is empty or null.
func (m Message) PaymentItems() ([]MessagePaymentItem, error) {
	trimmed := bytes.TrimSpace(m.Items)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	var out []MessagePaymentItem
	if err := json.Unmarshal(trimmed, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// AlbumItems decodes [Message.Items] as child album messages (for messages of
// Type "album"). Returns nil, nil when Items is empty or null.
func (m Message) AlbumItems() ([]Message, error) {
	trimmed := bytes.TrimSpace(m.Items)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	var out []Message
	if err := json.Unmarshal(trimmed, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Message represents the unified Orkesio message object returned by sending,
// searching, and webhook/SSE events.
type Message struct {
	// ID is the channel message identifier, unique within an inbox.
	ID string `json:"id"`
	// ChatID is the conversation identifier.
	ChatID string `json:"chat_id,omitempty"`
	// Author identifies who wrote the message.
	Author *Author `json:"author,omitempty"`
	// Direction is "in" (from contact) or "out" (from inbox).
	Direction string `json:"direction,omitempty"`
	// SentBy identifies the sender source ("api", "automation", "campaign", "phone", "web").
	SentBy string `json:"sent_by,omitempty"`
	// User identifies the scoped access that sent the message, when applicable.
	User *MessageUser `json:"user,omitempty"`
	// SentAt is the UTC timestamp when the message was sent.
	SentAt *time.Time `json:"sent_at,omitempty"`
	// ScheduledAt is the scheduled UTC send time for scheduled messages.
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
	// Category is "conversation", "unsent", or "event".
	Category string `json:"category,omitempty"`
	// Type is the message content type ("text", "image", "video", "payment", etc.).
	Type string `json:"type,omitempty"`
	// Text is the main text or caption.
	Text string `json:"text,omitempty"`
	// DisplayText is the rendered single-text summary.
	DisplayText string `json:"display_text,omitempty"`
	// Status is the outgoing delivery state ("queued", "pending", "delivered", "read", "played", "failed", "scheduled").
	// Note: "queued" means accepted into the inbox send queue, NOT yet sent or delivered.
	Status string `json:"status,omitempty"`
	// Error describes a send failure when Status is "failed".
	Error *MessageError `json:"error,omitempty"`
	// ReplyTo is the ID of the replied message, when present.
	ReplyTo string `json:"reply_to,omitempty"`
	// Quoted summarizes the replied message, when present.
	Quoted *QuotedMessage `json:"quoted,omitempty"`
	// CampaignID identifies the campaign that sent this message, when applicable.
	CampaignID string `json:"campaign_id,omitempty"`
	// TrackSource is the caller-provided tracking source echoed back.
	TrackSource string `json:"track_source,omitempty"`
	// TrackID is the caller-provided tracking ID echoed back (not an idempotency key).
	TrackID string `json:"track_id,omitempty"`
	// URL is the media URL when present.
	URL string `json:"url,omitempty"`
	// MimeType is the media MIME type when present.
	MimeType string `json:"mime_type,omitempty"`
	// Filename is the document filename when present.
	Filename string `json:"filename,omitempty"`
	// Size is the media byte size when present.
	Size int64 `json:"size,omitempty"`
	// Width is the image/video width in pixels when present.
	Width int `json:"width,omitempty"`
	// Height is the image/video height in pixels when present.
	Height int `json:"height,omitempty"`
	// Edited is the original message ID when edited.
	Edited string `json:"edited,omitempty"`
	// Deleted reports whether the message was deleted for everyone.
	Deleted bool `json:"deleted,omitempty"`
	// Pinned reports whether the message is pinned.
	Pinned bool `json:"pinned,omitempty"`
	// PinnedUntil is the pin expiration time, when known.
	PinnedUntil *time.Time `json:"pinned_until,omitempty"`
	// Device identifies the sending device platform, when known.
	Device string `json:"device,omitempty"`
	// Forwarded reports whether the message was forwarded.
	Forwarded bool `json:"forwarded,omitempty"`
	// ForwardedFrom holds metadata about the original forwarded source.
	ForwardedFrom *MessageForwardedFrom `json:"forwarded_from,omitempty"`
	// AlbumID groups messages belonging to the same media album.
	AlbumID string `json:"album_id,omitempty"`
	// Reactions lists reactions attached to the message.
	Reactions []MessageReactionSummary `json:"reactions,omitempty"`
	// Mentions lists mentioned JIDs in the message.
	Mentions []string `json:"mentions,omitempty"`
	// Referral holds Click-to-WhatsApp ad referral metadata.
	Referral *MessageReferral `json:"referral,omitempty"`
	// SendRequest holds the original free-form send request metadata when available.
	SendRequest json.RawMessage `json:"send_request,omitempty"`
	// Warning holds non-fatal delivery warnings.
	Warning *MessageWarning `json:"warning,omitempty"`
	// Starred reports whether the message is starred.
	Starred bool `json:"starred,omitempty"`
	// Footer is the interactive message footer text.
	Footer string `json:"footer,omitempty"`
	// LinkPreview reports whether a link preview was generated.
	LinkPreview bool `json:"link_preview,omitempty"`
	// BackgroundARGB is the background color for text status posts.
	BackgroundARGB string `json:"background_argb,omitempty"`
	// TextARGB is the text color for text status posts.
	TextARGB string `json:"text_argb,omitempty"`
	// Font is the font style index.
	Font int `json:"font,omitempty"`
	// LinkPreviewURL is the previewed URL.
	LinkPreviewURL string `json:"link_preview_url,omitempty"`
	// LinkPreviewTitle is the link preview title.
	LinkPreviewTitle string `json:"link_preview_title,omitempty"`
	// LinkPreviewDescription is the link preview description.
	LinkPreviewDescription string `json:"link_preview_description,omitempty"`
	// LinkPreviewThumbnail is the base64 link preview thumbnail.
	LinkPreviewThumbnail string `json:"link_preview_thumbnail,omitempty"`
	// SHA256 is the media SHA-256 hash.
	SHA256 string `json:"sha256,omitempty"`
	// DurationSeconds is the audio/video/call duration in seconds.
	DurationSeconds int `json:"duration_seconds,omitempty"`
	// ViewOnce reports whether the media is view-once.
	ViewOnce bool `json:"view_once,omitempty"`
	// Animated reports whether the video/sticker is animated.
	Animated bool `json:"animated,omitempty"`
	// Thumbnail is the base64 media thumbnail.
	Thumbnail string `json:"thumbnail,omitempty"`
	// Transcription is the audio transcription text, when available.
	Transcription string `json:"transcription,omitempty"`
	// AudioURL is the audio URL for stickers with sound.
	AudioURL string `json:"audio_url,omitempty"`
	// AudioMimeType is the audio MIME type for stickers with sound.
	AudioMimeType string `json:"audio_mime_type,omitempty"`
	// AudioSize is the audio byte size for stickers with sound.
	AudioSize int64 `json:"audio_size,omitempty"`
	// AudioDurationSeconds is the audio duration for stickers with sound.
	AudioDurationSeconds int `json:"audio_duration_seconds,omitempty"`
	// Latitude is the location latitude.
	Latitude *float64 `json:"latitude,omitempty"`
	// Longitude is the location longitude.
	Longitude *float64 `json:"longitude,omitempty"`
	// Name is the location, contact, or sticker-pack name.
	Name string `json:"name,omitempty"`
	// Address is the location address.
	Address string `json:"address,omitempty"`
	// Contacts holds contact vCard entries.
	Contacts []ContactCard `json:"contacts,omitempty"`
	// Choices holds poll, button, or list choices.
	Choices []MessageChoice `json:"choices,omitempty"`
	// SelectableCount is the maximum selectable poll options.
	SelectableCount int `json:"selectable_count,omitempty"`
	// Results holds poll vote tally results.
	Results *PollResults `json:"results,omitempty"`
	// Poll holds poll reference metadata on vote messages.
	Poll *MessageRef `json:"poll,omitempty"`
	// ButtonText is the list button label.
	ButtonText string `json:"button_text,omitempty"`
	// Cards holds carousel cards.
	Cards []CarouselCard `json:"cards,omitempty"`
	// FlowID is the WhatsApp Flow identifier.
	FlowID string `json:"flow_id,omitempty"`
	// FlowName is the WhatsApp Flow name.
	FlowName string `json:"flow_name,omitempty"`
	// FlowToken is the WhatsApp Flow token.
	FlowToken Secret `json:"flow_token,omitzero"`
	// FlowAction is the WhatsApp Flow action.
	FlowAction string `json:"flow_action,omitempty"`
	// FlowActionPayload holds the WhatsApp Flow action payload.
	FlowActionPayload *FlowActionPayload `json:"flow_action_payload,omitempty"`
	// Mode is the interactive or flow mode.
	Mode string `json:"mode,omitempty"`
	// Kind is the interactive reply kind.
	Kind string `json:"kind,omitempty"`
	// OptionID is the selected option ID in an interactive reply.
	OptionID string `json:"option_id,omitempty"`
	// Description is the event, order, or product description.
	Description string `json:"description,omitempty"`
	// Response is the event RSVP or interactive response string.
	Response string `json:"response,omitempty"`
	// ItemCount is the number of items in an order message.
	ItemCount int `json:"item_count,omitempty"`
	// Total is the order total amount.
	Total *DecimalAmount `json:"total,omitempty"`
	// Currency is the ISO 4217 currency code.
	Currency string `json:"currency,omitempty"`
	// ProductID is the catalog product ID in product messages.
	ProductID string `json:"product_id,omitempty"`
	// Price is the product price in product messages.
	Price *DecimalAmount `json:"price,omitempty"`
	// SalePrice is the product sale price in product messages.
	SalePrice *DecimalAmount `json:"sale_price,omitempty"`
	// ImageURL is the preview image URL on order/product messages.
	ImageURL string `json:"image_url,omitempty"`
	// ImageMimeType is the preview image MIME type.
	ImageMimeType string `json:"image_mime_type,omitempty"`
	// ImageSize is the preview image byte size.
	ImageSize int64 `json:"image_size,omitempty"`
	// ImageSHA256 is the preview image SHA-256 hash.
	ImageSHA256 string `json:"image_sha256,omitempty"`
	// ImageWidth is the preview image width in pixels.
	ImageWidth int `json:"image_width,omitempty"`
	// ImageHeight is the preview image height in pixels.
	ImageHeight int `json:"image_height,omitempty"`
	// ImageThumbnail is the base64 preview image thumbnail.
	ImageThumbnail string `json:"image_thumbnail,omitempty"`
	// ReferenceID is the payment reference ID.
	ReferenceID string `json:"reference_id,omitempty"`
	// Amount is the payment amount.
	Amount *DecimalAmount `json:"amount,omitempty"`
	// Items holds raw JSON for polymorphic payment line items or album child
	// messages; decode with [Message.PaymentItems] or [Message.AlbumItems].
	Items json.RawMessage `json:"items,omitempty"`
	// Boleto is the boleto digitable line.
	Boleto string `json:"boleto,omitempty"`
	// Link is the payment link.
	Link string `json:"link,omitempty"`
	// Card reports whether card payment is enabled.
	Card bool `json:"card,omitempty"`
	// PaymentStatus is the payment status string.
	PaymentStatus string `json:"payment_status,omitempty"`
	// PixKey is the Pix key or copia-e-cola code.
	PixKey string `json:"pix_key,omitempty"`
	// PixKeyType is the Pix key type.
	PixKeyType string `json:"pix_key_type,omitempty"`
	// PixMerchantName is the Pix recipient name.
	PixMerchantName string `json:"pix_merchant_name,omitempty"`
	// GroupID is the invited group ID on group invite messages.
	GroupID string `json:"group_id,omitempty"`
	// Code is the group invite code.
	Code string `json:"code,omitempty"`
	// ExpiresAt is the invite expiration timestamp.
	ExpiresAt string `json:"expires_at,omitempty"`
	// NewsletterID is the newsletter ID on newsletter invite messages.
	NewsletterID string `json:"newsletter_id,omitempty"`
	// Role is the invited newsletter admin role.
	Role string `json:"role,omitempty"`
	// Event holds event metadata on event response messages.
	Event *MessageRef `json:"event,omitempty"`
	// Publisher is the sticker pack publisher.
	Publisher string `json:"publisher,omitempty"`
	// Count is the sticker count in a sticker pack.
	Count int `json:"count,omitempty"`
	// Accuracy is the live location accuracy in meters.
	Accuracy int `json:"accuracy,omitempty"`
	// Sequence is the live location update sequence number.
	Sequence int `json:"sequence,omitempty"`
	// StartAt is the event start timestamp.
	StartAt string `json:"start_at,omitempty"`
	// EndAt is the event end timestamp.
	EndAt string `json:"end_at,omitempty"`
	// Video reports whether a call log message was a video call.
	Video bool `json:"video,omitempty"`
	// Images is the image count in an album.
	Images int `json:"images,omitempty"`
	// Videos is the video count in an album.
	Videos int `json:"videos,omitempty"`
	// Title is the payment or event title.
	Title string `json:"title,omitempty"`
	// JoinLink is the event meeting join link.
	JoinLink string `json:"join_link,omitempty"`
	// Canceled reports whether an event was canceled.
	Canceled bool `json:"canceled,omitempty"`
	// LocationName is the event location name.
	LocationName string `json:"location_name,omitempty"`
	// LocationAddress is the event location address.
	LocationAddress string `json:"location_address,omitempty"`
	// Action is the system/group event action.
	Action string `json:"action,omitempty"`
	// Emoji is the reaction emoji.
	Emoji string `json:"emoji,omitempty"`
	// Target holds the target message reference for reactions/events.
	Target *MessageRef `json:"target,omitempty"`
	// Result is the call or event result string.
	Result string `json:"result,omitempty"`
	// Participants lists affected participants on group events.
	Participants []Participant `json:"participants,omitempty"`
	// By identifies who triggered a system/group event.
	By *Participant `json:"by,omitempty"`
	// Reason describes why a system/group event occurred.
	Reason string `json:"reason,omitempty"`
	// MediaType is the media type on media-related events.
	MediaType string `json:"media_type,omitempty"`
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

// SendOptions configures per-message sending options in [SendMessageParams].
type SendOptions struct {
	// DelayMS waits before sending while showing typing/recording presence.
	DelayMS *int `json:"delay_ms,omitempty"`
	// Async controls whether POST /messages returns immediately with "queued"
	// (default true) or waits for send completion (false). Even with false, a
	// paired but temporarily disconnected inbox returns "queued".
	Async *bool `json:"async,omitempty"`
	// ReadChat marks the chat as read after sending when true.
	ReadChat *bool `json:"read_chat,omitempty"`
	// ReadMessages marks incoming messages in the chat as read when true.
	ReadMessages *bool `json:"read_messages,omitempty"`
}

// SendItem represents a single entry in [SendMessageParams.Items] for
// "payment" messages (Name, Quantity) or "album" messages (Type, URL, Base64,
// MimeType, Text, HD).
type SendItem struct {
	// Name is the payment item label (for Type "payment").
	Name string `json:"name,omitempty"`
	// Quantity is the payment item quantity, integer >= 1 (for Type "payment").
	Quantity int `json:"quantity,omitempty"`
	// Type is the album media type: "image" or "video" (for Type "album").
	Type string `json:"type,omitempty"`
	// URL is the public media URL of an album item (for Type "album").
	URL string `json:"url,omitempty"`
	// Base64 is the base64-encoded media payload of an album item (for Type "album").
	Base64 string `json:"base64,omitempty"`
	// MimeType optionally specifies the MIME type of an album item (for Type "album").
	MimeType string `json:"mime_type,omitempty"`
	// Text is the caption of an album item (for Type "album").
	Text string `json:"text,omitempty"`
	// HD sends an album image in high definition when true (for Type "album", image only).
	HD *bool `json:"hd,omitempty"`
}

// SendPayment holds payment/Pix billing fields for messages with Type "payment".
// Amount uses [DecimalAmount] (JSON number without float64), separate from
// catalog [Millies].
type SendPayment struct {
	// Amount is the billing amount as a decimal number (omit for copy-key-only Pix button).
	Amount *DecimalAmount `json:"amount,omitempty"`
	// Currency is the ISO 4217 currency code (default "BRL").
	Currency string `json:"currency,omitempty"`
	// ReferenceID is the order or invoice reference number.
	ReferenceID string `json:"reference_id,omitempty"`
	// OrderID links this charge to a received WhatsApp order message ID.
	OrderID string `json:"order_id,omitempty"`
	// Title is the charge title.
	Title string `json:"title,omitempty"`
	// Text is the charge note.
	Text string `json:"text,omitempty"`
	// Footer is the charge footer text.
	Footer string `json:"footer,omitempty"`
	// Boleto is the boleto digitable line.
	Boleto string `json:"boleto,omitempty"`
	// Link is a WhatsApp-approved payment link.
	Link string `json:"link,omitempty"`
	// PixKey is the Pix key or copia-e-cola code.
	PixKey string `json:"pix_key,omitempty"`
	// PixKeyType is the Pix key type ("cpf", "cnpj", "phone", "email", "evp").
	PixKeyType string `json:"pix_key_type,omitempty"`
	// PixMerchantName is the Pix recipient name.
	PixMerchantName string `json:"pix_merchant_name,omitempty"`
	// InvoiceURL is a public PDF invoice URL.
	InvoiceURL string `json:"invoice_url,omitempty"`
	// InvoiceFilename is the filename for the invoice PDF.
	InvoiceFilename string `json:"invoice_filename,omitempty"`
}

// validate checks Orkesio's payment rules before sending:
//   - When Amount is set, it must be a valid non-zero positive DecimalAmount.
//   - When Amount is absent/empty and PixKey is set (copy-key-only Pix button),
//     Title, Text, Footer, Currency, and ReferenceID must be empty (the API
//     returns 400 otherwise).
func (p *SendPayment) validate() error {
	if p == nil {
		return nil
	}
	if p.Amount != nil && *p.Amount != "" {
		if _, err := ParseDecimalAmount(string(*p.Amount)); err != nil {
			return err
		}
		if p.Amount.IsZero() {
			return errors.New("orkesio: payment amount must be greater than zero")
		}
		return nil
	}
	if p.PixKey != "" {
		if p.Title != "" || p.Text != "" || p.Footer != "" || p.Currency != "" || p.ReferenceID != "" {
			return errors.New("orkesio: copy-key-only pix payment without amount must not set title, text, footer, currency, or reference_id")
		}
		return nil
	}
	return errors.New("orkesio: payment requires amount or pix_key")
}

// SendMessageParams configures [MessagesService.Send] (POST /messages).
//
// In Orkesio, type-specific fields are sent flat at the top level of the JSON
// body. [SendPayment] is embedded inline so payment fields serialize flat while
// remaining grouped in Go code.
type SendMessageParams struct {
	// To is the recipient phone number (digits with country code) or opaque chat_id.
	To string `json:"to"`
	// Type is the message type ("text", "image", "video", "document", "audio",
	// "voice", "sticker", "video_note", "location", "contacts", "poll",
	// "buttons", "list", "carousel", "location_request", "payment", "event",
	// "album", "sticker_pack", "poll_vote", "interactive_reply").
	Type string `json:"type"`
	// Text is the message text, caption, poll question, or event name.
	Text string `json:"text,omitempty"`
	// LinkPreview enables or disables automatic link previews on text messages.
	LinkPreview *bool `json:"link_preview,omitempty"`
	// LinkPreviewTitle sets a custom link preview title.
	LinkPreviewTitle string `json:"link_preview_title,omitempty"`
	// LinkPreviewDescription sets a custom link preview description.
	LinkPreviewDescription string `json:"link_preview_description,omitempty"`
	// LinkPreviewImageURL sets a custom link preview image URL.
	LinkPreviewImageURL string `json:"link_preview_image_url,omitempty"`
	// LinkPreviewLarge requests a large link preview card when true.
	LinkPreviewLarge *bool `json:"link_preview_large,omitempty"`
	// URL is a public media URL (up to 500 MB).
	URL string `json:"url,omitempty"`
	// Base64 is a base64-encoded media payload (total body up to 32 MB).
	Base64 string `json:"base64,omitempty"`
	// MimeType optionally specifies the media MIME type.
	MimeType string `json:"mime_type,omitempty"`
	// Filename specifies the filename for document messages.
	Filename string `json:"filename,omitempty"`
	// Thumbnail supplies a custom base64 thumbnail for media.
	Thumbnail string `json:"thumbnail,omitempty"`
	// ViewOnce sends image, video, or voice as view-once (WhatsApp Web only).
	ViewOnce *bool `json:"view_once,omitempty"`
	// HD sends image or video in high definition when true.
	HD *bool `json:"hd,omitempty"`
	// Animated sends video as an animated GIF (WhatsApp Web only).
	Animated *bool `json:"animated,omitempty"`
	// AudioURL supplies audio for stickers with sound.
	AudioURL string `json:"audio_url,omitempty"`
	// Name sets the location or sticker-pack name.
	Name string `json:"name,omitempty"`
	// Publisher sets the sticker-pack publisher.
	Publisher string `json:"publisher,omitempty"`
	// IconURL sets the sticker-pack icon URL.
	IconURL string `json:"icon_url,omitempty"`
	// IconBase64 sets the sticker-pack icon in base64.
	IconBase64 string `json:"icon_base64,omitempty"`
	// Stickers holds sticker entries for sticker_pack messages.
	Stickers []SendStickerItem `json:"stickers,omitempty"`
	// Footer sets the footer text for interactive messages.
	Footer string `json:"footer,omitempty"`
	// ButtonText sets the button label for list messages.
	ButtonText string `json:"button_text,omitempty"`
	// Legacy sends buttons/lists using legacy format when true.
	Legacy *bool `json:"legacy,omitempty"`
	// ReplyTo is the ID of the message being replied to.
	ReplyTo string `json:"reply_to,omitempty"`
	// Mentions lists phone numbers or JIDs to mention in a group.
	Mentions []string `json:"mentions,omitempty"`
	// MentionAll mentions all group participants when true.
	MentionAll *bool `json:"mention_all,omitempty"`
	// Forwarded marks the message as forwarded when true.
	Forwarded *bool `json:"forwarded,omitempty"`
	// TrackSource attaches a caller tracking source.
	TrackSource string `json:"track_source,omitempty"`
	// TrackID attaches a caller tracking ID (accepted with duplicates; not an idempotency key).
	TrackID string `json:"track_id,omitempty"`
	// ScheduledAt schedules the message for future delivery (RFC 3339 UTC).
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
	// Latitude sets location latitude (only for Type "location").
	Latitude *float64 `json:"latitude,omitempty"`
	// Longitude sets location longitude (only for Type "location").
	Longitude *float64 `json:"longitude,omitempty"`
	// Address sets the location street address.
	Address string `json:"address,omitempty"`
	// SelectableCount sets maximum selectable choices in a poll.
	SelectableCount *int `json:"selectable_count,omitempty"`
	// Poll references the target poll on poll_vote messages.
	Poll *SendPollRef `json:"poll,omitempty"`
	// OptionID identifies the chosen option on interactive_reply messages.
	OptionID string `json:"option_id,omitempty"`
	// Description sets an event description.
	Description string `json:"description,omitempty"`
	// StartAt sets an event start time (RFC 3339 UTC).
	StartAt string `json:"start_at,omitempty"`
	// EndAt sets an event end time (RFC 3339 UTC).
	EndAt string `json:"end_at,omitempty"`
	// JoinLink sets an event meeting link.
	JoinLink string `json:"join_link,omitempty"`
	// ExtraGuestsAllowed allows guests to invite others on event messages.
	ExtraGuestsAllowed *bool `json:"extra_guests_allowed,omitempty"`
	// ReminderMinutes sets event reminder lead time in minutes.
	ReminderMinutes *int `json:"reminder_minutes,omitempty"`
	// Canceled marks an event as canceled when true.
	Canceled *bool `json:"canceled,omitempty"`
	// LocationName sets an event venue name.
	LocationName string `json:"location_name,omitempty"`
	// LocationAddress sets an event venue address.
	LocationAddress string `json:"location_address,omitempty"`
	// SendPayment holds flat billing fields when Type is "payment".
	*SendPayment
	// Items holds payment items (at most 1) or album media items (2 to 30).
	Items []SendItem `json:"items,omitempty"`
	// Choices holds poll, button, or list choices.
	Choices []MessageChoice `json:"choices,omitempty"`
	// Cards holds carousel cards.
	Cards []SendCarouselCard `json:"cards,omitempty"`
	// Contacts holds contact card entries.
	Contacts []SendContactCard `json:"contacts,omitempty"`
	// Options controls async queueing, typing delay, and read receipts.
	Options *SendOptions `json:"options,omitempty"`
}

// MessageListParams configures [MessagesService.List] and [MessagesService.All].
type MessageListParams struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// ChatID filters messages by conversation identifier.
	ChatID string
	// Search filters messages by full-text search query.
	Search string
	// MessageID filters by a specific message ID.
	MessageID string
	// Category filters by message category ("conversation", "unsent", "event").
	Category string
	// Type filters by message content type.
	Type string
	// Direction filters by "in" or "out".
	Direction string
	// Referral filters by referral attribute.
	Referral string
	// ReferralSourceID filters by referral source ID.
	ReferralSourceID string
	// Starred filters starred messages when non-nil.
	Starred *bool
	// TrackSource filters by caller track_source.
	TrackSource string
	// TrackID filters by caller track_id.
	TrackID string
	// Status filters by outgoing delivery status.
	Status string
	// After filters messages sent after this UTC timestamp (RFC 3339).
	After string
	// Before filters messages sent before this UTC timestamp (RFC 3339).
	Before string
}

// MessageActivityBucket holds hourly message volume counters in [MessageActivity].
type MessageActivityBucket struct {
	// StartAt is the UTC start timestamp of the bucket.
	StartAt string `json:"start_at,omitempty"`
	// SentAPI is the count of direct messages sent via API.
	SentAPI int64 `json:"sent_api,omitempty"`
	// SentOther is the count of direct messages sent from phone or web.
	SentOther int64 `json:"sent_other,omitempty"`
	// Received is the count of direct messages received.
	Received int64 `json:"received,omitempty"`
	// GroupSentAPI is the count of group messages sent via API.
	GroupSentAPI int64 `json:"group_sent_api,omitempty"`
	// GroupSentOther is the count of group messages sent from phone or web.
	GroupSentOther int64 `json:"group_sent_other,omitempty"`
	// GroupReceived is the count of group messages received.
	GroupReceived int64 `json:"group_received,omitempty"`
}

// MessageActivityContacts holds contact outreach and reply totals in [MessageActivity].
type MessageActivityContacts struct {
	// Contacted is the count of distinct contacts messaged in the window.
	Contacted int `json:"contacted,omitempty"`
	// Returned is the count of contacted users who replied.
	Returned int `json:"returned,omitempty"`
	// WithoutReturn is the count of contacted users who did not reply.
	WithoutReturn int `json:"without_return,omitempty"`
	// AliasesResolved reports whether phone/LID aliases were deduplicated.
	AliasesResolved bool `json:"aliases_resolved,omitempty"`
}

// MessageActivityInventory holds inbox entity counts in [MessageActivity].
type MessageActivityInventory struct {
	// Chats is the total number of chats, or nil when unavailable.
	Chats *int64 `json:"chats,omitempty"`
	// AddressBookContacts is the total number of address-book contacts, or nil when unavailable.
	AddressBookContacts *int64 `json:"address_book_contacts,omitempty"`
	// Groups is the total number of groups, or nil when unavailable.
	Groups *int64 `json:"groups,omitempty"`
}

// MessageActivityWebhookError describes a recent webhook delivery failure in [MessageActivity].
type MessageActivityWebhookError struct {
	// CreatedAt is the UTC timestamp of the failed delivery.
	CreatedAt string `json:"created_at,omitempty"`
	// Event is the event type name that failed delivery.
	Event string `json:"event,omitempty"`
	// StatusCode is the HTTP status returned by the destination (0 if unreachable).
	StatusCode int `json:"status_code,omitempty"`
	// Attempts is the number of delivery attempts made.
	Attempts int `json:"attempts,omitempty"`
	// Kind categorizes the error ("http", "timeout", "connection", or "rejected").
	Kind string `json:"kind,omitempty"`
}

// MessageActivity represents the response of GET /messages/activity.
type MessageActivity struct {
	// GeneratedAt is when the summary was generated.
	GeneratedAt string `json:"generated_at,omitempty"`
	// Coverage describes the activity window coverage ("available_local_records").
	Coverage string `json:"coverage,omitempty"`
	// SentAPI is the count of direct messages sent via API.
	SentAPI int64 `json:"sent_api,omitempty"`
	// SentOther is the count of direct messages sent from phone/web.
	SentOther int64 `json:"sent_other,omitempty"`
	// Received is the count of direct messages received.
	Received int64 `json:"received,omitempty"`
	// GroupSentAPI is the count of group messages sent via API.
	GroupSentAPI int64 `json:"group_sent_api,omitempty"`
	// GroupSentOther is the count of group messages sent from phone/web.
	GroupSentOther int64 `json:"group_sent_other,omitempty"`
	// GroupReceived is the count of group messages received.
	GroupReceived int64 `json:"group_received,omitempty"`
	// Buckets holds hourly/interval activity buckets.
	Buckets []MessageActivityBucket `json:"buckets,omitempty"`
	// Contacts holds contact activity summary, or nil when unavailable.
	Contacts *MessageActivityContacts `json:"contacts,omitempty"`
	// ContactsUnavailable explains why contact metrics are unavailable, if applicable.
	ContactsUnavailable string `json:"contacts_unavailable,omitempty"`
	// Inventory holds inbox inventory counts.
	Inventory *MessageActivityInventory `json:"inventory,omitempty"`
	// SessionReady reports whether the session was ready.
	SessionReady bool `json:"session_ready,omitempty"`
	// WebhookCaptureStartedAt is when webhook error capture started.
	WebhookCaptureStartedAt string `json:"webhook_capture_started_at,omitempty"`
	// WebhookErrors lists recent webhook delivery errors.
	WebhookErrors []MessageActivityWebhookError `json:"webhook_errors,omitempty"`
	// WindowStartAt is the UTC start of the 24h window.
	WindowStartAt string `json:"window_start_at,omitempty"`
	// WindowEndAt is the UTC end of the 24h window.
	WindowEndAt string `json:"window_end_at,omitempty"`
}

// MessageEditParams configures [MessagesService.Edit] (PATCH /messages).
type MessageEditParams struct {
	// MessageID identifies the message to edit (sent in the JSON body).
	MessageID string `json:"message_id"`
	// Text is the replacement message text.
	Text string `json:"text,omitempty"`
	// ScheduledAt reschedules a scheduled message when non-nil.
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
}

// MessageReactParams configures [MessagesService.React].
type MessageReactParams struct {
	// MessageID identifies the target message.
	MessageID string `json:"message_id"`
	// Emoji is the reaction emoji, or empty string to remove the reaction.
	Emoji string `json:"emoji"`
}

// MessagePinParams configures [MessagesService.Pin].
type MessagePinParams struct {
	// MessageID identifies the target message.
	MessageID string `json:"message_id"`
	// Pin pins the message when true or unpins when false.
	Pin bool `json:"pin"`
	// DurationDays sets the pin duration in days when pinning.
	DurationDays *int `json:"duration_days,omitempty"`
}

// MessageReadParams configures [MessagesService.MarkRead].
type MessageReadParams struct {
	// MessageIDs lists the message identifiers to mark as read/played.
	MessageIDs []string `json:"message_ids"`
	// Played marks voice/audio messages as played when true.
	Played *bool `json:"played,omitempty"`
}

// MessageReadItemResult describes the outcome for one message in [MessageReadResult].
type MessageReadItemResult struct {
	// MessageID is the requested message identifier.
	MessageID string `json:"message_id"`
	// OK reports whether the message was marked as read/played.
	OK bool `json:"ok"`
	// Error describes why the operation failed when OK is false.
	Error string `json:"error,omitempty"`
}

// MessageReadResult represents the response of POST /messages/read.
type MessageReadResult struct {
	// Results holds per-message read results.
	Results []MessageReadItemResult `json:"results,omitempty"`
}

// DownloadMediaParams configures [MessagesService.DownloadMedia].
type DownloadMediaParams struct {
	// MessageID identifies the message whose media should be downloaded.
	MessageID string `json:"message_id"`
	// Item selects secondary media ("header", "cards.0", "audio").
	Item string `json:"item,omitempty"`
	// Base64 requests inline base64 data when true.
	Base64 *bool `json:"base64,omitempty"`
	// AudioFormat converts audio output format when supported.
	AudioFormat string `json:"audio_format,omitempty"`
	// Transcribe requests audio transcription when true.
	Transcribe *bool `json:"transcribe,omitempty"`
	// OpenAIAPIKey supplies an optional OpenAI key for transcription.
	OpenAIAPIKey *Secret `json:"-"`
	// Quoted downloads media from the quoted message when true.
	Quoted *bool `json:"quoted,omitempty"`
}

// downloadMediaPayload is the wire JSON body for POST /messages/media.
type downloadMediaPayload struct {
	// MessageID identifies the message.
	MessageID string `json:"message_id"`
	// Item selects secondary media.
	Item string `json:"item,omitempty"`
	// Base64 requests inline base64 data.
	Base64 *bool `json:"base64,omitempty"`
	// AudioFormat selects audio format.
	AudioFormat string `json:"audio_format,omitempty"`
	// Transcribe requests audio transcription.
	Transcribe *bool `json:"transcribe,omitempty"`
	// OpenAIAPIKey is revealed only at serialization time.
	OpenAIAPIKey string `json:"openai_api_key,omitempty"`
	// Quoted downloads quoted message media.
	Quoted *bool `json:"quoted,omitempty"`
}

// MediaDownload represents the response of POST /messages/media.
type MediaDownload struct {
	// URL is the temporary public download URL (valid for 48 hours, opens without token).
	URL string `json:"url,omitempty"`
	// MimeType is the media MIME type.
	MimeType string `json:"mime_type,omitempty"`
	// Base64 holds inline base64 content when requested.
	Base64 string `json:"base64,omitempty"`
	// Transcription holds audio transcription text when requested.
	Transcription string `json:"transcription,omitempty"`
}

// MessageReloadParams configures [MessagesService.Reload].
type MessageReloadParams struct {
	// MessageID identifies the message to request again from the phone.
	MessageID string `json:"message_id"`
}

// MessageReceiptsParams configures [MessagesService.Receipts].
type MessageReceiptsParams struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Status filters receipts by status ("delivered", "read", "played").
	Status string
}

// MessageReceiptSummary holds aggregate delivery and read counts on [MessageReceipts].
type MessageReceiptSummary struct {
	// Delivered is the number of participants who received the message.
	Delivered int `json:"delivered,omitempty"`
	// Read is the number of participants who read the message.
	Read int `json:"read,omitempty"`
}

// GroupReceipt represents one participant's delivery/read/played receipt for a
// group message.
type GroupReceipt struct {
	// Participant identifies the group member.
	Participant *Participant `json:"participant,omitempty"`
	// Status is "delivered", "read", or "played".
	Status string `json:"status,omitempty"`
	// At is the UTC timestamp of the receipt.
	At string `json:"at,omitempty"`
}

// MessageReceipts represents the response of GET /messages/{message_id}/receipts.
type MessageReceipts struct {
	// Summary holds aggregate receipt counts.
	Summary *MessageReceiptSummary `json:"summary,omitempty"`
	// Receipts lists per-participant receipt records.
	Receipts []GroupReceipt `json:"receipts,omitempty"`
	// Source identifies the receipt data source ("memory" or "phone").
	Source string `json:"source,omitempty"`
	// NextCursor is the opaque cursor for the next page, if any.
	NextCursor string `json:"next_cursor,omitempty"`
}

// PaymentStatusUpdateParams configures [MessagesService.UpdatePaymentStatus].
type PaymentStatusUpdateParams struct {
	// MessageID identifies the payment message (sent in the JSON body).
	MessageID string `json:"message_id"`
	// Status sets the updated payment status.
	Status string `json:"status,omitempty"`
	// Paid marks the charge as paid when non-nil.
	Paid *bool `json:"paid,omitempty"`
	// Note attaches an optional status note.
	Note string `json:"note,omitempty"`
}

// PaymentStatusUpdate represents the response of PATCH /messages/payment.
type PaymentStatusUpdate struct {
	// MessageID is the updated payment message ID.
	MessageID string `json:"message_id,omitempty"`
	// Status is the new payment status.
	Status string `json:"status,omitempty"`
	// Paid reports whether the charge is marked paid.
	Paid bool `json:"paid,omitempty"`
	// ReferenceID is the payment reference ID.
	ReferenceID string `json:"reference_id,omitempty"`
	// UpdateMessageID is the ID of the status update message sent to the chat.
	UpdateMessageID string `json:"update_message_id,omitempty"`
}

// messageListResponse models the wire response of GET /messages.
type messageListResponse struct {
	// Messages holds the returned page of messages.
	Messages []Message `json:"messages"`
	// NextCursor is the opaque cursor for the next page.
	NextCursor string `json:"next_cursor,omitempty"`
}

// List returns a single cursor-paginated page of messages (GET /messages).
func (s *MessagesService) List(ctx context.Context, params MessageListParams) (Page[Message], *Response, error) {
	q := params.toQuery()
	if params.ChatID != "" {
		q.Set("chat_id", params.ChatID)
	}
	if params.Search != "" {
		q.Set("search", params.Search)
	}
	if params.MessageID != "" {
		q.Set("message_id", params.MessageID)
	}
	if params.Category != "" {
		q.Set("category", params.Category)
	}
	if params.Type != "" {
		q.Set("type", params.Type)
	}
	if params.Direction != "" {
		q.Set("direction", params.Direction)
	}
	if params.Referral != "" {
		q.Set("referral", params.Referral)
	}
	if params.ReferralSourceID != "" {
		q.Set("referral_source_id", params.ReferralSourceID)
	}
	if params.Starred != nil {
		q.Set("starred", strconv.FormatBool(*params.Starred))
	}
	if params.TrackSource != "" {
		q.Set("track_source", params.TrackSource)
	}
	if params.TrackID != "" {
		q.Set("track_id", params.TrackID)
	}
	if params.Status != "" {
		q.Set("status", params.Status)
	}
	if params.After != "" {
		q.Set("after", params.After)
	}
	if params.Before != "" {
		q.Set("before", params.Before)
	}

	var raw messageListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"messages"},
		query:        q,
		auth:         authInbox,
	}, &raw)
	return Page[Message]{Items: raw.Messages, NextCursor: raw.NextCursor}, resp, err
}

// All returns an iterator over all messages matching params using cursor
// pagination (GET /messages).
func (s *MessagesService) All(ctx context.Context, params MessageListParams) iter.Seq2[Message, error] {
	return paginate(ctx, params.ListOptions, func(ctx context.Context, lo ListOptions) (Page[Message], error) {
		p := params
		p.ListOptions = lo
		page, _, err := s.List(ctx, p)
		return page, err
	})
}

// Send sends a message of any supported type (POST /messages).
//
// Warning: this delivers messages to real people on WhatsApp and is never
// retried automatically after a failure. By default the server queues the
// message and returns status "queued"; "queued" does NOT mean sent or
// delivered — watch message.sent / message.status events or query GET /messages
// to confirm delivery.
func (s *MessagesService) Send(ctx context.Context, params SendMessageParams) (Message, *Response, error) {
	if params.Type == "payment" && params.SendPayment != nil {
		if err := params.validate(); err != nil {
			return Message{}, nil, err
		}
	}
	var out Message
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"messages"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Activity returns message volume activity over the last 24 hours
// (GET /messages/activity).
func (s *MessagesService) Activity(ctx context.Context) (MessageActivity, *Response, error) {
	var out MessageActivity
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"messages", "activity"},
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Edit edits a previously sent or scheduled message (PATCH /messages). The
// message_id is sent in the JSON body.
//
// Warning: this alters a message visible to real people and is never retried
// automatically.
func (s *MessagesService) Edit(ctx context.Context, params MessageEditParams) (Message, *Response, error) {
	var out Message
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"messages"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Delete deletes a message for everyone (DELETE /messages/{message_id}).
//
// Warning: this permanently deletes a message for recipients and is never
// retried automatically.
func (s *MessagesService) Delete(ctx context.Context, messageID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"messages", messageID},
		auth:         authInbox,
	}, nil)
}

// React adds or removes an emoji reaction on a message
// (POST /messages/reactions). Warning: sends a reaction to real recipients and
// is never retried automatically.
func (s *MessagesService) React(ctx context.Context, params MessageReactParams) (Message, *Response, error) {
	var out Message
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"messages", "reactions"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Pin pins or unpins a message in a chat (POST /messages/pin). Warning: visible
// to real participants and never retried automatically.
func (s *MessagesService) Pin(ctx context.Context, params MessagePinParams) (Message, *Response, error) {
	var out Message
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"messages", "pin"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// MarkRead marks one or more messages as read or played (POST /messages/read).
// This operation is never retried automatically.
func (s *MessagesService) MarkRead(ctx context.Context, params MessageReadParams) (MessageReadResult, *Response, error) {
	var out MessageReadResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"messages", "read"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// DownloadMedia generates a temporary public URL (valid for 48 hours, opening
// without authentication) and optional transcription for a message's media
// (POST /messages/media). Use [Client.DownloadMediaURL] to fetch the returned
// URL without leaking credentials. This operation is never retried automatically.
func (s *MessagesService) DownloadMedia(ctx context.Context, params DownloadMediaParams) (MediaDownload, *Response, error) {
	payload := downloadMediaPayload{
		MessageID:   params.MessageID,
		Item:        params.Item,
		Base64:      params.Base64,
		AudioFormat: params.AudioFormat,
		Transcribe:  params.Transcribe,
		Quoted:      params.Quoted,
	}
	var secrets []string
	if params.OpenAIAPIKey != nil && !params.OpenAIAPIKey.IsZero() {
		payload.OpenAIAPIKey = params.OpenAIAPIKey.Reveal()
		secrets = []string{payload.OpenAIAPIKey}
	}
	var out MediaDownload
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"messages", "media"},
		body:         payload,
		auth:         authInbox,
		secrets:      secrets,
	}, &out)
	return out, resp, err
}

// Reload requests a message again from the linked phone (POST /messages/reload).
// This operation is never retried automatically.
func (s *MessagesService) Reload(ctx context.Context, params MessageReloadParams) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"messages", "reload"},
		body:         params,
		auth:         authInbox,
	}, nil)
}

// Receipts returns per-participant delivery and read receipts for a message
// (GET /messages/{message_id}/receipts).
func (s *MessagesService) Receipts(ctx context.Context, messageID string, params MessageReceiptsParams) (MessageReceipts, *Response, error) {
	q := params.toQuery()
	if params.Status != "" {
		q.Set("status", params.Status)
	}
	var out MessageReceipts
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"messages", messageID, "receipts"},
		query:        q,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// UpdatePaymentStatus updates the status of a sent payment charge message
// (PATCH /messages/payment). The message_id is sent in the JSON body.
//
// Warning: sends a payment status update to real recipients and is never
// retried automatically.
func (s *MessagesService) UpdatePaymentStatus(ctx context.Context, params PaymentStatusUpdateParams) (PaymentStatusUpdate, *Response, error) {
	var out PaymentStatusUpdate
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"messages", "payment"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}
