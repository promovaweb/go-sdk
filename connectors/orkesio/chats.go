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

// ChatsService provides conversation listing, updates, counts, presence,
// pictures, notes, and history sync operations.
type ChatsService struct {
	// client is the parent HTTP client.
	client *Client
}

// Participant identifies a WhatsApp participant (author, owner, or actor).
type Participant struct {
	// ID is the participant identifier (phone JID or LID).
	ID string `json:"id,omitempty"`
	// Phone is the participant phone number, when available.
	Phone string `json:"phone,omitempty"`
	// Username is the participant @username, when available.
	Username string `json:"username,omitempty"`
	// LID is the WhatsApp linked identifier, when available.
	LID string `json:"lid,omitempty"`
	// Name is the participant display name.
	Name string `json:"name,omitempty"`
	// PictureURL is the participant profile picture URL, when available.
	PictureURL string `json:"picture_url,omitempty"`
}

// AssignedUser describes the agent assigned to a [Chat].
type AssignedUser struct {
	// ID is the assigned user identifier.
	ID string `json:"id,omitempty"`
	// Name is the assigned user display name.
	Name string `json:"name,omitempty"`
}

// CommunitySummary summarizes a parent WhatsApp Community.
type CommunitySummary struct {
	// ID is the community identifier ("<id>@g.us").
	ID string `json:"id,omitempty"`
	// Name is the community name, when known.
	Name string `json:"name,omitempty"`
	// PictureURL is the full community picture URL, when known.
	PictureURL string `json:"picture_url,omitempty"`
	// PicturePreviewURL is the thumbnail community picture URL, when known.
	PicturePreviewURL string `json:"picture_preview_url,omitempty"`
	// DefaultSubgroupID is the announcement subgroup identifier, when known.
	DefaultSubgroupID string `json:"default_subgroup_id,omitempty"`
}

// ChatGroupInfo holds compact group metadata embedded on [Chat].
type ChatGroupInfo struct {
	// IsAdmin reports whether the inbox is a group administrator.
	IsAdmin bool `json:"is_admin,omitempty"`
	// IsMember reports whether the inbox is currently a group member.
	IsMember bool `json:"is_member,omitempty"`
	// Announce reports whether only admins can send messages.
	Announce bool `json:"announce,omitempty"`
	// Community reports whether this group is a WhatsApp Community.
	Community bool `json:"community,omitempty"`
	// ParentCommunity summarizes the parent community if this is a subgroup.
	ParentCommunity *CommunitySummary `json:"parent_community,omitempty"`
}

// ChatCommonGroup summarizes a group shared with a direct contact on [Chat].
type ChatCommonGroup struct {
	// ID is the shared group identifier.
	ID string `json:"id,omitempty"`
	// Name is the shared group subject.
	Name string `json:"name,omitempty"`
	// Community reports whether the shared group is a WhatsApp Community.
	Community bool `json:"community,omitempty"`
	// ParentCommunity summarizes the parent community if this is a subgroup.
	ParentCommunity *CommunitySummary `json:"parent_community,omitempty"`
}

// ChatAdReferral holds Click-to-WhatsApp ad referral metadata on [Chat].
type ChatAdReferral struct {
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
	// ClickedAt is the UTC timestamp when the user clicked the ad.
	ClickedAt string `json:"clicked_at,omitempty"`
}

// Chat represents a WhatsApp conversation in Orkesio.
type Chat struct {
	// ID is the opaque conversation identifier (e.g., "5511999999999@s.whatsapp.net" or "...@g.us").
	ID string `json:"id"`
	// LID is the WhatsApp linked identifier, when available.
	LID string `json:"lid,omitempty"`
	// Type is the conversation type ("direct", "group", "newsletter", "broadcast", "status", "channel").
	Type string `json:"type,omitempty"`
	// Name is the conversation display name.
	Name string `json:"name,omitempty"`
	// ContactName is the address-book contact name (WhatsApp only).
	ContactName string `json:"contact_name,omitempty"`
	// PushName is the contact's WhatsApp push name.
	PushName string `json:"push_name,omitempty"`
	// Username is the contact's WhatsApp @username, when available.
	Username string `json:"username,omitempty"`
	// Phone is the contact's phone number, when available.
	Phone string `json:"phone,omitempty"`
	// LeadID is the opaque CRM lead identifier for direct conversations.
	LeadID string `json:"lead_id,omitempty"`
	// Lead holds the embedded CRM lead when returned alongside the chat.
	Lead *Lead `json:"lead,omitempty"`
	// AssignedTo is the assigned agent identifier.
	AssignedTo string `json:"assigned_to,omitempty"`
	// AssignedUser holds details of the assigned user, when present.
	AssignedUser *AssignedUser `json:"assigned_user,omitempty"`
	// TicketOpen reports whether the support ticket is open.
	TicketOpen bool `json:"ticket_open,omitempty"`
	// AwaitingReply reports whether the conversation is awaiting a reply.
	AwaitingReply bool `json:"awaiting_reply,omitempty"`
	// ReplyWindowUntil is the reply window expiration timestamp, when applicable.
	ReplyWindowUntil string `json:"reply_window_until,omitempty"`
	// Archived reports whether the chat is archived.
	Archived bool `json:"archived,omitempty"`
	// Pinned reports whether the chat is pinned.
	Pinned bool `json:"pinned,omitempty"`
	// MutedUntil is the mute expiration timestamp, when muted.
	MutedUntil string `json:"muted_until,omitempty"`
	// UnreadCount is the number of unread messages.
	UnreadCount int `json:"unread_count,omitempty"`
	// Blocked reports whether the contact is blocked.
	Blocked bool `json:"blocked,omitempty"`
	// EphemeralSeconds is the disappearing messages duration in seconds.
	EphemeralSeconds int `json:"ephemeral_seconds,omitempty"`
	// Labels lists WhatsApp Business label IDs (WhatsApp only).
	Labels []string `json:"labels,omitempty"`
	// PictureURL is the chat profile picture URL.
	PictureURL string `json:"picture_url,omitempty"`
	// PicturePreviewURL is the chat preview picture URL.
	PicturePreviewURL string `json:"picture_preview_url,omitempty"`
	// LastMessageAt is the UTC timestamp of the latest message.
	LastMessageAt *time.Time `json:"last_message_at,omitempty"`
	// LastMessageID is the ID of the latest message.
	LastMessageID string `json:"last_message_id,omitempty"`
	// LastMessagePreview is the preview text of the latest message.
	LastMessagePreview string `json:"last_message_preview,omitempty"`
	// LastMessageType is the content type of the latest message.
	LastMessageType string `json:"last_message_type,omitempty"`
	// LastMessageDirection is "in" or "out" for the latest message.
	LastMessageDirection string `json:"last_message_direction,omitempty"`
	// LastMessageAuthor identifies the author of the latest message.
	LastMessageAuthor *Participant `json:"last_message_author,omitempty"`
	// Group holds embedded group metadata for group conversations.
	Group *ChatGroupInfo `json:"group,omitempty"`
	// IsBusiness reports whether the contact is a WhatsApp Business account.
	IsBusiness bool `json:"is_business,omitempty"`
	// BusinessName is the contact's verified business name, when present.
	BusinessName string `json:"business_name,omitempty"`
	// CommonGroups lists groups shared with this contact.
	CommonGroups []ChatCommonGroup `json:"common_groups,omitempty"`
	// Notes holds WhatsApp Business notes for the conversation.
	Notes string `json:"notes,omitempty"`
	// Ad holds Click-to-WhatsApp ad referral metadata, when present.
	Ad *ChatAdReferral `json:"ad,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [Chat] fields and preserves unknown JSON keys in Extra.
func (c *Chat) UnmarshalJSON(data []byte) error {
	type alias Chat
	return unmarshalWithExtra(data, (*alias)(c), &c.Extra)
}

// MarshalJSON encodes known [Chat] fields merged with unknown fields preserved in Extra.
func (c Chat) MarshalJSON() ([]byte, error) {
	type alias Chat
	return marshalWithExtra(alias(c), c.Extra)
}

// ChatListParams configures [ChatsService.List] and [ChatsService.All].
type ChatListParams struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Search filters chats by text query.
	Search string
	// Type filters by chat type ("direct", "group", etc.).
	Type string
	// Archived filters archived chats when non-nil.
	Archived *bool
	// Pinned filters pinned chats when non-nil.
	Pinned *bool
	// Unread filters unread chats when non-nil.
	Unread *bool
	// Blocked filters blocked chats when non-nil.
	Blocked *bool
	// LabelID filters by WhatsApp Business label ID.
	LabelID string
	// AwaitingReply filters chats awaiting reply when non-nil.
	AwaitingReply *bool
	// LeadStatus filters by CRM lead status.
	LeadStatus string
	// AssignedTo filters by assigned agent.
	AssignedTo string
	// TicketOpen filters by open ticket state when non-nil.
	TicketOpen *bool
	// Tag filters by CRM lead tag.
	Tag string
	// Sort sets the sort order.
	Sort string
	// Filter sets an advanced filter expression.
	Filter string
	// Match sets the filter match mode.
	Match string
	// Total requests total count calculation when true.
	Total *bool
}

// ChatUpdateParams configures [ChatsService.Update] (PATCH /chats). Multiple
// fields may be updated in one request.
type ChatUpdateParams struct {
	// ChatID identifies the conversation to update (sent in the JSON body).
	ChatID string `json:"chat_id"`
	// AssignedTo updates the assigned agent when non-nil.
	AssignedTo *string `json:"assigned_to,omitempty"`
	// TicketOpen opens or closes the ticket when non-nil.
	TicketOpen *bool `json:"ticket_open,omitempty"`
	// Archived archives or unarchives the chat when non-nil.
	Archived *bool `json:"archived,omitempty"`
	// Pinned pins or unpins the chat when non-nil.
	Pinned *bool `json:"pinned,omitempty"`
	// MutedUntil sets or clears mute expiration when non-nil.
	MutedUntil *string `json:"muted_until,omitempty"`
	// Unread marks the chat unread or read when non-nil.
	Unread *bool `json:"unread,omitempty"`
	// EphemeralSeconds configures disappearing messages duration when non-nil.
	EphemeralSeconds *int `json:"ephemeral_seconds,omitempty"`
	// Labels replaces WhatsApp Business label IDs when non-nil.
	Labels []string `json:"labels,omitempty"`
	// AddLabels appends WhatsApp Business label IDs without replacing existing ones.
	AddLabels []string `json:"add_labels,omitempty"`
	// RemoveLabels removes specific WhatsApp Business label IDs.
	RemoveLabels []string `json:"remove_labels,omitempty"`
	// Notes updates WhatsApp Business chat notes when non-nil.
	Notes *string `json:"notes,omitempty"`
}

// ChatCountBucket holds total and unread conversation counts for a category.
type ChatCountBucket struct {
	// Total is the total number of conversations in the bucket.
	Total int64 `json:"total,omitempty"`
	// Unread is the number of unread conversations in the bucket.
	Unread int64 `json:"unread,omitempty"`
}

// ChatNamedCount holds total and unread counts for a named label or attendant.
type ChatNamedCount struct {
	// ID is the label or attendant identifier.
	ID string `json:"id,omitempty"`
	// Name is the label or attendant display name.
	Name string `json:"name,omitempty"`
	// Total is the total number of matching conversations.
	Total int64 `json:"total,omitempty"`
	// Unread is the number of unread matching conversations.
	Unread int64 `json:"unread,omitempty"`
}

// ChatTagCount holds total and unread counts for a CRM tag.
type ChatTagCount struct {
	// Name is the CRM tag name.
	Name string `json:"name,omitempty"`
	// Total is the total number of matching conversations.
	Total int64 `json:"total,omitempty"`
	// Unread is the number of unread matching conversations.
	Unread int64 `json:"unread,omitempty"`
}

// ChatCount represents the response of GET /chats/count.
type ChatCount struct {
	// TotalChats holds total conversation count breakdown.
	TotalChats *ChatCountBucket `json:"total_chats,omitempty"`
	// OpenChats holds open conversation count breakdown.
	OpenChats *ChatCountBucket `json:"open_chats,omitempty"`
	// ArchivedChats holds archived conversation count breakdown.
	ArchivedChats *ChatCountBucket `json:"archived_chats,omitempty"`
	// GroupChats holds group conversation count breakdown.
	GroupChats *ChatCountBucket `json:"group_chats,omitempty"`
	// BlockedChats holds blocked conversation count breakdown.
	BlockedChats *ChatCountBucket `json:"blocked_chats,omitempty"`
	// LabelCounts holds per-label chat counts.
	LabelCounts []ChatNamedCount `json:"label_counts,omitempty"`
	// AttendantCounts holds per-attendant chat counts.
	AttendantCounts []ChatNamedCount `json:"attendant_counts,omitempty"`
	// TagCounts holds per-CRM-tag chat counts.
	TagCounts []ChatTagCount `json:"tag_counts,omitempty"`
}

// ChatResolveItem identifies one conversation to mark as resolved in
// [ChatResolveParams].
type ChatResolveItem struct {
	// ChatID is the conversation identifier.
	ChatID string `json:"chat_id"`
	// LastMessageAt optionally scopes resolution to messages up to this UTC timestamp.
	LastMessageAt string `json:"last_message_at,omitempty"`
}

// ChatResolveParams configures [ChatsService.Resolve].
type ChatResolveParams struct {
	// Chats lists the conversations to mark as resolved.
	Chats []ChatResolveItem `json:"chats"`
}

// ChatResolveResult represents the response of POST /chats/resolve.
type ChatResolveResult struct {
	// Resolved is the number of resolved conversations.
	Resolved int `json:"resolved,omitempty"`
}

// ChatDeleteParams configures [ChatsService.Delete].
type ChatDeleteParams struct {
	// WhatsApp deletes the conversation on WhatsApp when non-nil.
	WhatsApp *bool
	// Local deletes the conversation from Orkesio storage when non-nil.
	Local *bool
}

// ChatPictureParams configures [ChatsService.Picture].
type ChatPictureParams struct {
	// Size selects picture size ("preview" or "full").
	Size string
	// Force bypasses cached picture when true.
	Force *bool
}

// ChatPicture represents the response of GET /chats/{chat_id}/picture.
type ChatPicture struct {
	// URL is the profile picture URL.
	URL string `json:"url,omitempty"`
}

// ChatRefreshNotesParams configures [ChatsService.RefreshNotes].
type ChatRefreshNotesParams struct {
	// ChatID identifies the chat whose WhatsApp Business notes should be refreshed.
	ChatID string `json:"chat_id"`
	// Force forces a fresh fetch from WhatsApp when true.
	Force *bool `json:"force,omitempty"`
}

// ChatNotes represents the response of POST /chats/notes/refresh.
type ChatNotes struct {
	// Notes holds the refreshed WhatsApp Business notes text.
	Notes string `json:"notes,omitempty"`
	// Source identifies the source of the notes (for example, "whatsapp").
	Source string `json:"source,omitempty"`
}

// ChatPresenceParams configures [ChatsService.SendPresence].
type ChatPresenceParams struct {
	// ChatID identifies the target conversation.
	ChatID string `json:"chat_id"`
	// State is the presence indicator ("composing", "recording", "paused").
	State string `json:"state"`
	// DurationMS optionally specifies how long to display presence in milliseconds.
	DurationMS *int `json:"duration_ms,omitempty"`
}

// ChatHistorySyncParams configures [ChatsService.RequestHistory].
type ChatHistorySyncParams struct {
	// ChatID identifies the conversation to fetch older messages for.
	ChatID string `json:"chat_id"`
	// Count is the requested number of older messages.
	Count *int `json:"count,omitempty"`
	// BeforeID requests messages older than this message ID.
	BeforeID string `json:"before_id,omitempty"`
	// BeforeAt requests messages older than this UTC timestamp.
	BeforeAt string `json:"before_at,omitempty"`
	// BeforeDirection specifies the direction of the anchor message ("in" or "out").
	BeforeDirection string `json:"before_direction,omitempty"`
	// RequestID continues an existing history sync request.
	RequestID string `json:"request_id,omitempty"`
	// Mode selects the sync mode.
	Mode string `json:"mode,omitempty"`
	// Wait waits for messages in the response when true.
	Wait *bool `json:"wait,omitempty"`
	// TimeoutMS caps how long to wait when Wait is true.
	TimeoutMS *int `json:"timeout_ms,omitempty"`
}

// ChatHistorySyncResult represents the response of POST /chats/history-sync.
type ChatHistorySyncResult struct {
	// RequestID identifies the history sync request.
	RequestID string `json:"request_id,omitempty"`
	// Status is the sync status.
	Status string `json:"status,omitempty"`
	// HasMore reports whether older messages remain.
	HasMore *bool `json:"has_more,omitempty"`
	// HistoryAccess reports history access state.
	HistoryAccess string `json:"history_access,omitempty"`
	// ReceivedMessages is the number of messages received.
	ReceivedMessages int `json:"received_messages,omitempty"`
	// Messages holds returned messages when Wait is true.
	Messages []Message `json:"messages,omitempty"`
	// NextRequest holds parameters to request the next history batch.
	NextRequest json.RawMessage `json:"next_request,omitempty"`
	// Error holds an error message if history sync failed.
	Error string `json:"error,omitempty"`
}

// chatListResponse models the wire response of GET /chats.
type chatListResponse struct {
	// Chats holds the returned page of conversations.
	Chats []Chat `json:"chats"`
	// NextCursor is the opaque cursor for the next page.
	NextCursor string `json:"next_cursor,omitempty"`
	// Total is the total count when requested via total=true.
	Total *int `json:"total,omitempty"`
	// TotalCapped reports whether Total was capped.
	TotalCapped bool `json:"total_capped,omitempty"`
}

// List returns a cursor-paginated page of conversations (GET /chats).
func (s *ChatsService) List(ctx context.Context, params ChatListParams) (Page[Chat], *Response, error) {
	q := params.toQuery()
	if params.Search != "" {
		q.Set("search", params.Search)
	}
	if params.Type != "" {
		q.Set("type", params.Type)
	}
	if params.Archived != nil {
		q.Set("archived", strconv.FormatBool(*params.Archived))
	}
	if params.Pinned != nil {
		q.Set("pinned", strconv.FormatBool(*params.Pinned))
	}
	if params.Unread != nil {
		q.Set("unread", strconv.FormatBool(*params.Unread))
	}
	if params.Blocked != nil {
		q.Set("blocked", strconv.FormatBool(*params.Blocked))
	}
	if params.LabelID != "" {
		q.Set("label_id", params.LabelID)
	}
	if params.AwaitingReply != nil {
		q.Set("awaiting_reply", strconv.FormatBool(*params.AwaitingReply))
	}
	if params.LeadStatus != "" {
		q.Set("lead_status", params.LeadStatus)
	}
	if params.AssignedTo != "" {
		q.Set("assigned_to", params.AssignedTo)
	}
	if params.TicketOpen != nil {
		q.Set("ticket_open", strconv.FormatBool(*params.TicketOpen))
	}
	if params.Tag != "" {
		q.Set("tag", params.Tag)
	}
	if params.Sort != "" {
		q.Set("sort", params.Sort)
	}
	if params.Filter != "" {
		q.Set("filter", params.Filter)
	}
	if params.Match != "" {
		q.Set("match", params.Match)
	}
	if params.Total != nil {
		q.Set("total", strconv.FormatBool(*params.Total))
	}

	var raw chatListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"chats"},
		query:        q,
		auth:         authInbox,
	}, &raw)
	return Page[Chat]{Items: raw.Chats, NextCursor: raw.NextCursor, Total: raw.Total, TotalCapped: raw.TotalCapped}, resp, err
}

// All returns an iterator over all conversations matching params (GET /chats).
func (s *ChatsService) All(ctx context.Context, params ChatListParams) iter.Seq2[Chat, error] {
	return paginate(ctx, params.ListOptions, func(ctx context.Context, lo ListOptions) (Page[Chat], error) {
		p := params
		p.ListOptions = lo
		page, _, err := s.List(ctx, p)
		return page, err
	})
}

// Update updates conversation metadata and assignment (PATCH /chats). The
// chat_id is sent in the JSON body. This operation is never retried automatically.
func (s *ChatsService) Update(ctx context.Context, params ChatUpdateParams) (Chat, *Response, error) {
	var out Chat
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"chats"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Count returns aggregate conversation counts (GET /chats/count).
func (s *ChatsService) Count(ctx context.Context) (ChatCount, *Response, error) {
	var out ChatCount
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"chats", "count"},
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Resolve marks conversations awaiting reply as resolved (POST /chats/resolve).
// This operation is never retried automatically.
func (s *ChatsService) Resolve(ctx context.Context, params ChatResolveParams) (ChatResolveResult, *Response, error) {
	var out ChatResolveResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"chats", "resolve"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Get returns details for a single conversation (GET /chats/{chat_id}).
func (s *ChatsService) Get(ctx context.Context, chatID string, includePicture bool) (Chat, *Response, error) {
	q := url.Values{}
	if includePicture {
		q.Set("picture", "true")
	}
	var out Chat
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"chats", chatID},
		query:        q,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Delete deletes a conversation and its messages (DELETE /chats/{chat_id}).
// Warning: permanently deletes chat history and is never retried automatically.
func (s *ChatsService) Delete(ctx context.Context, chatID string, params ChatDeleteParams) (*Response, error) {
	q := url.Values{}
	if params.WhatsApp != nil {
		q.Set("whatsapp", strconv.FormatBool(*params.WhatsApp))
	}
	if params.Local != nil {
		q.Set("local", strconv.FormatBool(*params.Local))
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"chats", chatID},
		query:        q,
		auth:         authInbox,
	}, nil)
}

// Picture returns the profile picture URL of a conversation
// (GET /chats/{chat_id}/picture).
func (s *ChatsService) Picture(ctx context.Context, chatID string, params ChatPictureParams) (ChatPicture, *Response, error) {
	q := url.Values{}
	if params.Size != "" {
		q.Set("size", params.Size)
	}
	if params.Force != nil {
		q.Set("force", strconv.FormatBool(*params.Force))
	}
	var out ChatPicture
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"chats", chatID, "picture"},
		query:        q,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// RefreshNotes reloads WhatsApp Business notes for a conversation
// (POST /chats/notes/refresh). This operation is never retried automatically.
func (s *ChatsService) RefreshNotes(ctx context.Context, params ChatRefreshNotesParams) (ChatNotes, *Response, error) {
	var out ChatNotes
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"chats", "notes", "refresh"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// SendPresence sends a typing or recording presence indicator to a chat
// (POST /chats/presence). Warning: visible to real recipients and never retried
// automatically.
func (s *ChatsService) SendPresence(ctx context.Context, params ChatPresenceParams) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"chats", "presence"},
		body:         params,
		auth:         authInbox,
	}, nil)
}

// RequestHistory requests older messages for a conversation from the linked
// phone (POST /chats/history-sync). This operation is never retried automatically.
func (s *ChatsService) RequestHistory(ctx context.Context, params ChatHistorySyncParams) (ChatHistorySyncResult, *Response, error) {
	var out ChatHistorySyncResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"chats", "history-sync"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}
