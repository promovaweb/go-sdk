package orkesio

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// CampaignsService manages bulk messaging campaigns (/campaigns).
type CampaignsService struct {
	// client is the parent HTTP client.
	client *Client
}

// Campaign represents an Orkesio bulk messaging campaign.
type Campaign struct {
	// ID is the campaign identifier.
	ID string `json:"id"`
	// Name is the campaign display name.
	Name string `json:"name,omitempty"`
	// Status is the current campaign state (for example, "scheduled", "running", "paused", "completed").
	Status string `json:"status,omitempty"`
	// ScheduledAt is the scheduled UTC start time.
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
	// DelayMinSeconds is the minimum delay between messages in seconds.
	DelayMinSeconds int `json:"delay_min_seconds,omitempty"`
	// DelayMaxSeconds is the maximum delay between messages in seconds.
	DelayMaxSeconds int `json:"delay_max_seconds,omitempty"`
	// Total is the total number of campaign messages.
	Total int `json:"total,omitempty"`
	// Sent is the number of sent messages.
	Sent int `json:"sent,omitempty"`
	// Delivered is the number of delivered messages.
	Delivered int `json:"delivered,omitempty"`
	// Read is the number of read messages.
	Read int `json:"read,omitempty"`
	// Played is the number of played audio messages.
	Played int `json:"played,omitempty"`
	// Failed is the number of failed messages.
	Failed int `json:"failed,omitempty"`
	// CreatedAt is the campaign creation timestamp.
	CreatedAt *time.Time `json:"created_at,omitempty"`
	// UpdatedAt is the campaign last-update timestamp.
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [Campaign] fields and preserves unknown JSON keys in Extra.
func (c *Campaign) UnmarshalJSON(data []byte) error {
	type alias Campaign
	return unmarshalWithExtra(data, (*alias)(c), &c.Extra)
}

// MarshalJSON encodes known [Campaign] fields merged with unknown fields preserved in Extra.
func (c Campaign) MarshalJSON() ([]byte, error) {
	type alias Campaign
	return marshalWithExtra(alias(c), c.Extra)
}

// CampaignListParams configures [CampaignsService.List] and [CampaignsService.All].
type CampaignListParams struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Status filters campaigns by status.
	Status string
}

// CampaignMessage holds the typed message or text-status payload for a
// [CampaignCreateParams] or [CampaignRecipientMessage].
type CampaignMessage struct {
	// Type is the message content type (for example, "text", "image", "buttons", "payment").
	Type string `json:"type"`
	// Mentions lists phone numbers or JIDs to mention in a group.
	Mentions []string `json:"mentions,omitempty"`
	// MentionAll mentions all group participants when true.
	MentionAll *bool `json:"mention_all,omitempty"`
	// Forwarded marks the message as forwarded when true.
	Forwarded *bool `json:"forwarded,omitempty"`
	// Text is the message text, caption, poll question, or event name.
	Text string `json:"text,omitempty"`
	// BackgroundColor sets the ARGB integer background color for text status posts.
	BackgroundColor *int `json:"background_color,omitempty"`
	// Font sets the font style index for text status posts.
	Font *int `json:"font,omitempty"`
	// LinkPreview toggles automatic link previews on text messages.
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
	// Filename specifies the filename for document messages.
	Filename string `json:"filename,omitempty"`
	// Thumbnail supplies a custom base64 thumbnail for media.
	Thumbnail string `json:"thumbnail,omitempty"`
	// ViewOnce sends image, video, or voice as view-once.
	ViewOnce *bool `json:"view_once,omitempty"`
	// HD sends image or video in high definition when true.
	HD *bool `json:"hd,omitempty"`
	// Animated sends video as an animated GIF when true.
	Animated *bool `json:"animated,omitempty"`
	// AudioURL supplies audio for stickers with sound.
	AudioURL string `json:"audio_url,omitempty"`
	// Latitude sets location latitude.
	Latitude *float64 `json:"latitude,omitempty"`
	// Longitude sets location longitude.
	Longitude *float64 `json:"longitude,omitempty"`
	// Name sets the location name.
	Name string `json:"name,omitempty"`
	// Address sets the location street address.
	Address string `json:"address,omitempty"`
	// Contacts holds contact card entries for "contacts" messages.
	Contacts []SendContactCard `json:"contacts,omitempty"`
	// Choices holds poll, button, or list choices.
	Choices []MessageChoice `json:"choices,omitempty"`
	// SelectableCount sets maximum selectable choices in a poll.
	SelectableCount *int `json:"selectable_count,omitempty"`
	// Footer sets the footer text for interactive messages.
	Footer string `json:"footer,omitempty"`
	// ButtonText sets the button label for list messages.
	ButtonText string `json:"button_text,omitempty"`
	// Legacy sends buttons/lists using legacy format when true.
	Legacy *bool `json:"legacy,omitempty"`
	// Cards holds carousel cards for "carousel" messages.
	Cards []SendCarouselCard `json:"cards,omitempty"`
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
	// Items holds payment items when Type is "payment".
	Items []SendItem `json:"items,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [CampaignMessage] fields and preserves unknown JSON keys in Extra.
func (c *CampaignMessage) UnmarshalJSON(data []byte) error {
	type alias CampaignMessage
	return unmarshalWithExtra(data, (*alias)(c), &c.Extra)
}

// MarshalJSON encodes known [CampaignMessage] fields merged with unknown fields preserved in Extra.
func (c CampaignMessage) MarshalJSON() ([]byte, error) {
	type alias CampaignMessage
	return marshalWithExtra(alias(c), c.Extra)
}

// CampaignRecipientMessage represents one per-recipient entry in
// [CampaignCreateParams.Messages].
type CampaignRecipientMessage struct {
	// To is the recipient phone number or chat identifier.
	To string `json:"to"`
	// Message is the message payload for this recipient.
	Message *CampaignMessage `json:"message"`
	// StatusPost publishes this entry as a WhatsApp Status post when true.
	StatusPost *bool `json:"status_post,omitempty"`
}

// CampaignCreateParams configures [CampaignsService.Create].
type CampaignCreateParams struct {
	// Name is the campaign name.
	Name string `json:"name,omitempty"`
	// ScheduledAt sets when the campaign should start (UTC RFC 3339).
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
	// DelayMinSeconds sets the minimum delay between messages in seconds.
	DelayMinSeconds *int `json:"delay_min_seconds,omitempty"`
	// DelayMaxSeconds sets the maximum delay between messages in seconds.
	DelayMaxSeconds *int `json:"delay_max_seconds,omitempty"`
	// Recipients lists target recipients for single-template campaigns.
	Recipients []string `json:"recipients,omitempty"`
	// Message holds the shared message template for simple campaigns.
	Message *CampaignMessage `json:"message,omitempty"`
	// StatusPost publishes the shared message as a WhatsApp Status post when true.
	StatusPost *bool `json:"status_post,omitempty"`
	// Messages holds per-recipient message entries for advanced campaigns.
	Messages []CampaignRecipientMessage `json:"messages,omitempty"`
}

// CampaignUpdateParams configures [CampaignsService.Update] (PATCH /campaigns).
type CampaignUpdateParams struct {
	// CampaignID identifies the campaign to update (sent in the JSON body).
	CampaignID string `json:"campaign_id"`
	// Status pauses or resumes the campaign when non-nil.
	Status *string `json:"status,omitempty"`
	// ScheduledAt reschedules the campaign when non-nil.
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
}

// CampaignDeleteManyParams configures [CampaignsService.DeleteMany].
type CampaignDeleteManyParams struct {
	// Status filters which campaign status to delete.
	Status string
	// OlderThanHours deletes campaigns older than this many hours when non-nil.
	OlderThanHours *int
	// All deletes all matching campaigns when true.
	All *bool
}

// CampaignDeleteManyResult represents the response of DELETE /campaigns.
type CampaignDeleteManyResult struct {
	// DeletedMessages is the count of deleted campaign messages.
	DeletedMessages int `json:"deleted_messages,omitempty"`
	// DeletedCampaigns is the count of deleted campaigns.
	DeletedCampaigns int `json:"deleted_campaigns,omitempty"`
}

// CampaignStats represents the response of GET /campaigns/stats.
type CampaignStats struct {
	// Status is the campaign processor state.
	Status string `json:"status,omitempty"`
	// CurrentCampaignID is the currently executing campaign ID, if any.
	CurrentCampaignID string `json:"current_campaign_id,omitempty"`
	// DelayMinSeconds is the current minimum delay in seconds.
	DelayMinSeconds int `json:"delay_min_seconds,omitempty"`
	// DelayMaxSeconds is the current maximum delay in seconds.
	DelayMaxSeconds int `json:"delay_max_seconds,omitempty"`
	// MessagesProcessed is the total processed message count.
	MessagesProcessed int `json:"messages_processed,omitempty"`
	// AvgProcessingMS is the average processing time in milliseconds.
	AvgProcessingMS int `json:"avg_processing_ms,omitempty"`
	// MessagesPerMinute is the current throughput rate.
	MessagesPerMinute float64 `json:"messages_per_minute,omitempty"`
	// NextSendAt is the UTC timestamp of the next scheduled send.
	NextSendAt *time.Time `json:"next_send_at,omitempty"`
}

// CampaignMessagesParams configures [CampaignsService.ListMessages] and
// [CampaignsService.AllMessages].
type CampaignMessagesParams struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Status filters campaign messages by status.
	Status string
	// To filters campaign messages by recipient.
	To string
}

// campaignsListResponse models GET /campaigns.
type campaignsListResponse struct {
	// Campaigns holds the returned page of campaigns.
	Campaigns []Campaign `json:"campaigns"`
	// NextCursor is the opaque cursor for the next page.
	NextCursor string `json:"next_cursor,omitempty"`
}

// campaignMessagesResponse models GET /campaigns/{campaign_id}/messages.
type campaignMessagesResponse struct {
	// Messages holds the returned page of campaign messages.
	Messages []Message `json:"messages"`
	// NextCursor is the opaque cursor for the next page.
	NextCursor string `json:"next_cursor,omitempty"`
}

// List returns a cursor-paginated page of campaigns (GET /campaigns).
func (s *CampaignsService) List(ctx context.Context, params CampaignListParams) (Page[Campaign], *Response, error) {
	q := params.toQuery()
	if params.Status != "" {
		q.Set("status", params.Status)
	}
	var raw campaignsListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"campaigns"},
		query:        q,
		auth:         authInbox,
	}, &raw)
	return Page[Campaign]{Items: raw.Campaigns, NextCursor: raw.NextCursor}, resp, err
}

// All returns an iterator over all campaigns matching params (GET /campaigns).
func (s *CampaignsService) All(ctx context.Context, params CampaignListParams) iter.Seq2[Campaign, error] {
	return paginate(ctx, params.ListOptions, func(ctx context.Context, lo ListOptions) (Page[Campaign], error) {
		p := params
		p.ListOptions = lo
		page, _, err := s.List(ctx, p)
		return page, err
	})
}

// Create creates and schedules a bulk messaging campaign (POST /campaigns).
//
// Warning: schedules messages to real people on WhatsApp and is never retried
// automatically after a failure.
func (s *CampaignsService) Create(ctx context.Context, params CampaignCreateParams) (Campaign, *Response, error) {
	var out Campaign
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"campaigns"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Update pauses, resumes, or reschedules a campaign (PATCH /campaigns). The
// campaign_id is sent in the JSON body. This operation is never retried
// automatically.
func (s *CampaignsService) Update(ctx context.Context, params CampaignUpdateParams) (Campaign, *Response, error) {
	var out Campaign
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"campaigns"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// DeleteMany clears multiple campaigns matching params (DELETE /campaigns).
// Warning: permanently deletes campaign records and is never retried
// automatically.
func (s *CampaignsService) DeleteMany(ctx context.Context, params CampaignDeleteManyParams) (CampaignDeleteManyResult, *Response, error) {
	q := url.Values{}
	if params.Status != "" {
		q.Set("status", params.Status)
	}
	if params.OlderThanHours != nil {
		q.Set("older_than_hours", strconv.Itoa(*params.OlderThanHours))
	}
	if params.All != nil {
		q.Set("all", strconv.FormatBool(*params.All))
	}
	var out CampaignDeleteManyResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"campaigns"},
		query:        q,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Stats returns statistics for the inbox campaign processor
// (GET /campaigns/stats).
func (s *CampaignsService) Stats(ctx context.Context) (CampaignStats, *Response, error) {
	var out CampaignStats
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"campaigns", "stats"},
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Get returns details for a single campaign (GET /campaigns/{campaign_id}).
func (s *CampaignsService) Get(ctx context.Context, campaignID string) (Campaign, *Response, error) {
	var out Campaign
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"campaigns", campaignID},
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Delete removes a single campaign (DELETE /campaigns/{campaign_id}).
// Warning: permanently deletes the campaign and is never retried automatically.
func (s *CampaignsService) Delete(ctx context.Context, campaignID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"campaigns", campaignID},
		auth:         authInbox,
	}, nil)
}

// ListMessages returns a cursor-paginated page of messages belonging to a
// campaign (GET /campaigns/{campaign_id}/messages).
func (s *CampaignsService) ListMessages(ctx context.Context, campaignID string, params CampaignMessagesParams) (Page[Message], *Response, error) {
	q := params.toQuery()
	if params.Status != "" {
		q.Set("status", params.Status)
	}
	if params.To != "" {
		q.Set("to", params.To)
	}
	var raw campaignMessagesResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"campaigns", campaignID, "messages"},
		query:        q,
		auth:         authInbox,
	}, &raw)
	return Page[Message]{Items: raw.Messages, NextCursor: raw.NextCursor}, resp, err
}

// AllMessages returns an iterator over all messages of a campaign.
func (s *CampaignsService) AllMessages(ctx context.Context, campaignID string, params CampaignMessagesParams) iter.Seq2[Message, error] {
	return paginate(ctx, params.ListOptions, func(ctx context.Context, lo ListOptions) (Page[Message], error) {
		p := params
		p.ListOptions = lo
		page, _, err := s.ListMessages(ctx, campaignID, p)
		return page, err
	})
}
