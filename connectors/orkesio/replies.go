package orkesio

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"time"
)

// RepliesService manages Orkesio quick replies (/replies).
type RepliesService struct {
	// client is the parent HTTP client.
	client *Client
}

// ReplyMessage holds the typed message payload of a [QuickReply].
type ReplyMessage struct {
	// Type is the message content type ("text", "image", "video", "audio",
	// "voice", "document", "location", "contacts", "poll", "buttons", "list",
	// or "payment").
	Type string `json:"type"`
	// Text is the message text, caption, or poll question.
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
	// URL is a public media URL.
	URL string `json:"url,omitempty"`
	// Base64 is a base64-encoded media payload.
	Base64 string `json:"base64,omitempty"`
	// MimeType specifies the media MIME type.
	MimeType string `json:"mime_type,omitempty"`
	// Filename specifies the filename for document replies.
	Filename string `json:"filename,omitempty"`
	// Thumbnail supplies a custom base64 thumbnail for media.
	Thumbnail string `json:"thumbnail,omitempty"`
	// ViewOnce sends image, video, or voice as view-once.
	ViewOnce *bool `json:"view_once,omitempty"`
	// HD sends image or video in high definition when true.
	HD *bool `json:"hd,omitempty"`
	// Animated sends video as an animated GIF when true.
	Animated *bool `json:"animated,omitempty"`
	// Latitude sets location latitude.
	Latitude *float64 `json:"latitude,omitempty"`
	// Longitude sets location longitude.
	Longitude *float64 `json:"longitude,omitempty"`
	// Name sets the location name.
	Name string `json:"name,omitempty"`
	// Address sets the location street address.
	Address string `json:"address,omitempty"`
	// Contacts holds contact card entries for "contacts" replies.
	Contacts []SendContactCard `json:"contacts,omitempty"`
	// Choices holds poll, button, or list choices.
	Choices []MessageChoice `json:"choices,omitempty"`
	// SelectableCount sets maximum selectable choices in a poll.
	SelectableCount *int `json:"selectable_count,omitempty"`
	// Footer sets the footer text for interactive replies.
	Footer string `json:"footer,omitempty"`
	// ButtonText sets the button label for list replies.
	ButtonText string `json:"button_text,omitempty"`
	// Legacy sends buttons/lists using legacy format when true.
	Legacy *bool `json:"legacy,omitempty"`
	// SendPayment holds flat billing fields when Type is "payment".
	*SendPayment
	// Items holds payment items when Type is "payment".
	Items []SendItem `json:"items,omitempty"`
}

// QuickReply represents a saved quick reply template.
type QuickReply struct {
	// ID is the quick reply identifier.
	ID string `json:"id"`
	// Shortcut is the trigger shortcut text.
	Shortcut string `json:"shortcut"`
	// OnWhatsApp reports whether the reply is synced with WhatsApp Business.
	OnWhatsApp bool `json:"on_whatsapp,omitempty"`
	// Message holds the reply message payload.
	Message *ReplyMessage `json:"message,omitempty"`
	// CreatedAt is the creation timestamp.
	CreatedAt *time.Time `json:"created_at,omitempty"`
	// UpdatedAt is the last update timestamp.
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [QuickReply] fields and preserves unknown JSON keys in Extra.
func (q *QuickReply) UnmarshalJSON(data []byte) error {
	type alias QuickReply
	return unmarshalWithExtra(data, (*alias)(q), &q.Extra)
}

// MarshalJSON encodes known [QuickReply] fields merged with unknown fields preserved in Extra.
func (q QuickReply) MarshalJSON() ([]byte, error) {
	type alias QuickReply
	return marshalWithExtra(alias(q), q.Extra)
}

// ReplyCreateParams configures [RepliesService.Create].
type ReplyCreateParams struct {
	// Shortcut is the trigger shortcut text.
	Shortcut string `json:"shortcut"`
	// OnWhatsApp syncs with WhatsApp Business when true.
	OnWhatsApp *bool `json:"on_whatsapp,omitempty"`
	// Message holds the reply message payload.
	Message *ReplyMessage `json:"message"`
}

// ReplyUpdateParams configures [RepliesService.Update] (PATCH /replies).
type ReplyUpdateParams struct {
	// ReplyID identifies the quick reply to update (sent in the JSON body).
	ReplyID string `json:"reply_id"`
	// Shortcut updates the trigger shortcut when non-nil.
	Shortcut *string `json:"shortcut,omitempty"`
	// Message updates the reply message payload when non-nil.
	Message *ReplyMessage `json:"message,omitempty"`
}

// repliesListResponse models GET /replies.
type repliesListResponse struct {
	// Replies holds the returned page of quick replies.
	Replies []QuickReply `json:"replies"`
	// NextCursor is the opaque cursor for the next page.
	NextCursor string `json:"next_cursor,omitempty"`
}

// List returns a cursor-paginated page of quick replies (GET /replies).
func (s *RepliesService) List(ctx context.Context, opts ListOptions) (Page[QuickReply], *Response, error) {
	var raw repliesListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"replies"},
		query:        opts.toQuery(),
		auth:         authInbox,
	}, &raw)
	return Page[QuickReply]{Items: raw.Replies, NextCursor: raw.NextCursor}, resp, err
}

// All returns an iterator over all quick replies (GET /replies).
func (s *RepliesService) All(ctx context.Context, opts ListOptions) iter.Seq2[QuickReply, error] {
	return paginate(ctx, opts, func(ctx context.Context, lo ListOptions) (Page[QuickReply], error) {
		page, _, err := s.List(ctx, lo)
		return page, err
	})
}

// Create creates a new quick reply (POST /replies).
// This operation is never retried automatically.
func (s *RepliesService) Create(ctx context.Context, params ReplyCreateParams) (QuickReply, *Response, error) {
	var out QuickReply
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"replies"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Update edits a quick reply (PATCH /replies). The reply_id is sent in the
// JSON body. This operation is never retried automatically.
func (s *RepliesService) Update(ctx context.Context, params ReplyUpdateParams) (QuickReply, *Response, error) {
	var out QuickReply
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"replies"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Get returns a single quick reply by ID (GET /replies/{reply_id}).
func (s *RepliesService) Get(ctx context.Context, replyID string) (QuickReply, *Response, error) {
	var out QuickReply
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"replies", replyID},
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Delete removes a quick reply (DELETE /replies/{reply_id}).
// Warning: deletes the quick reply and is never retried automatically.
func (s *RepliesService) Delete(ctx context.Context, replyID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"replies", replyID},
		auth:         authInbox,
	}, nil)
}
