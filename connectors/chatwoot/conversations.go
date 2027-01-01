package chatwoot

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
	"strconv"
)

// ConversationsService handles Application API conversation endpoints
// (/api/v1/accounts/{account_id}/conversations).
type ConversationsService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}

// ConversationBrowser holds client browser and device metadata captured when a
// conversation starts.
type ConversationBrowser struct {
	// BrowserName is the browser name (for example, "Chrome").
	BrowserName string `json:"browser_name,omitempty"`
	// BrowserVersion is the browser version string.
	BrowserVersion string `json:"browser_version,omitempty"`
	// DeviceName is the client device name.
	DeviceName string `json:"device_name,omitempty"`
	// PlatformName is the operating system or platform name.
	PlatformName string `json:"platform_name,omitempty"`
	// PlatformVersion is the operating system or platform version string.
	PlatformVersion string `json:"platform_version,omitempty"`
}

// ConversationInitiatedAt holds the timestamp recorded when a conversation was
// initiated.
type ConversationInitiatedAt struct {
	// Timestamp is when the conversation was initiated.
	Timestamp Timestamp `json:"timestamp,omitzero"`
}

// ConversationAdditionalAttributes holds structured browser and locale metadata
// attached to a conversation.
type ConversationAdditionalAttributes struct {
	// Browser holds client browser and platform details.
	Browser *ConversationBrowser `json:"browser,omitempty"`
	// BrowserLanguage is the browser Accept-Language value.
	BrowserLanguage string `json:"browser_language,omitempty"`
	// ConversationLanguage is the detected conversation language code.
	ConversationLanguage string `json:"conversation_language,omitempty"`
	// InitiatedAt records when the conversation was initiated.
	InitiatedAt *ConversationInitiatedAt `json:"initiated_at,omitempty"`
	// Referer is the referring page URL.
	Referer string `json:"referer,omitempty"`
}

// ConversationMeta holds structured sender, assignee, and channel metadata
// returned on [Conversation] and [MessageListResult].
type ConversationMeta struct {
	// Sender is the contact who initiated the conversation.
	Sender *Contact `json:"sender,omitempty"`
	// Contact is the contact details returned on message-list metadata.
	Contact *Contact `json:"contact,omitempty"`
	// Assignee is the assigned agent profile when present.
	Assignee *Profile `json:"assignee,omitempty"`
	// Channel is the channel class name (for example, "Channel::WebWidget").
	Channel string `json:"channel,omitempty"`
	// HMACVerified reports whether the contact identity hash was verified.
	HMACVerified bool `json:"hmac_verified,omitempty"`
	// ParticipantIDs lists participating agent user IDs.
	ParticipantIDs []int64 `json:"participant_ids,omitempty"`
	// Labels lists conversation labels returned in message-list metadata.
	Labels []string `json:"labels,omitempty"`
	// AdditionalAttributes holds browser and locale metadata for the conversation.
	AdditionalAttributes *ConversationAdditionalAttributes `json:"additional_attributes,omitempty"`
	// AgentLastSeenAt is when an agent last viewed the conversation.
	AgentLastSeenAt Timestamp `json:"agent_last_seen_at,omitzero"`
	// AssigneeLastSeenAt is when the assignee last viewed the conversation.
	AssigneeLastSeenAt Timestamp `json:"assignee_last_seen_at,omitzero"`
}

// Conversation represents a Chatwoot conversation.
type Conversation struct {
	// ID is the conversation display ID used across REST paths.
	ID int64 `json:"id"`
	// UUID is the conversation UUID when returned by Chatwoot.
	UUID string `json:"uuid,omitempty"`
	// AccountID is the owning account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// InboxID is the inbox identifier.
	InboxID int64 `json:"inbox_id,omitempty"`
	// Status is the conversation lifecycle status.
	Status ConversationStatus `json:"status,omitempty"`
	// Priority is the conversation priority level.
	Priority ConversationPriority `json:"priority,omitempty"`
	// UnreadCount is the number of unread messages.
	UnreadCount int `json:"unread_count,omitempty"`
	// CanReply reports whether an agent can currently reply to this conversation.
	CanReply *bool `json:"can_reply,omitempty"`
	// Muted reports whether notifications for this conversation are muted.
	Muted bool `json:"muted,omitempty"`
	// Labels lists label titles attached to this conversation.
	Labels []string `json:"labels,omitempty"`
	// AdditionalAttributes holds channel-specific metadata.
	AdditionalAttributes map[string]any `json:"additional_attributes,omitempty"`
	// CustomAttributes holds user-defined custom attributes.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
	// Meta holds sender, assignee, and channel metadata returned by Chatwoot.
	Meta *ConversationMeta `json:"meta,omitempty"`
	// Messages holds recent messages when embedded in list/detail payloads.
	Messages []Message `json:"messages,omitempty"`
	// LastNonActivityMessage holds the latest non-activity message object when embedded.
	LastNonActivityMessage *Message `json:"last_non_activity_message,omitempty"`
	// AppliedSLA holds raw applied SLA details when present.
	AppliedSLA json.RawMessage `json:"applied_sla,omitempty"`
	// SLAPolicyID is the active SLA policy identifier when present.
	SLAPolicyID *int64 `json:"sla_policy_id,omitempty"`
	// SLAEvents holds raw SLA event entries when present.
	SLAEvents json.RawMessage `json:"sla_events,omitempty"`
	// SnoozedUntil is the timestamp until which the conversation is snoozed.
	SnoozedUntil Timestamp `json:"snoozed_until,omitzero"`
	// AgentLastSeenAt is when an agent last viewed the conversation.
	AgentLastSeenAt Timestamp `json:"agent_last_seen_at,omitzero"`
	// AssigneeLastSeenAt is when the assigned agent last viewed the conversation.
	AssigneeLastSeenAt Timestamp `json:"assignee_last_seen_at,omitzero"`
	// ContactLastSeenAt is when the contact last viewed the conversation.
	ContactLastSeenAt Timestamp `json:"contact_last_seen_at,omitzero"`
	// FirstReplyCreatedAt is when the first agent reply was sent.
	FirstReplyCreatedAt Timestamp `json:"first_reply_created_at,omitzero"`
	// LastMessageAt is when the most recent message was sent.
	LastMessageAt Timestamp `json:"last_message_at,omitzero"`
	// WaitingSince is when the contact started waiting for a reply.
	WaitingSince Timestamp `json:"waiting_since,omitzero"`
	// CreatedAt is when the conversation was created.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// UpdatedAt is when the conversation was last updated.
	UpdatedAt Timestamp `json:"updated_at,omitzero"`
	// LastActivityAt is when the conversation last had activity.
	LastActivityAt Timestamp `json:"last_activity_at,omitzero"`
	// Timestamp is the legacy activity timestamp field.
	Timestamp Timestamp `json:"timestamp,omitzero"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [Conversation] fields and preserves unknown JSON keys in Extra.
func (c *Conversation) UnmarshalJSON(data []byte) error {
	type alias Conversation
	return unmarshalWithExtra(data, (*alias)(c), &c.Extra)
}

// MarshalJSON encodes known [Conversation] fields merged with unknown fields preserved in Extra.
func (c Conversation) MarshalJSON() ([]byte, error) {
	type alias Conversation
	return marshalWithExtra(alias(c), c.Extra)
}

// ConversationCounts holds conversation counters returned by /conversations/meta.
type ConversationCounts struct {
	// MineCount is the count of conversations assigned to the authenticated agent.
	MineCount int `json:"mine_count"`
	// AssignedCount is the count of assigned conversations.
	AssignedCount int `json:"assigned_count"`
	// UnassignedCount is the count of unassigned conversations.
	UnassignedCount int `json:"unassigned_count"`
	// AllCount is the total count of matching conversations.
	AllCount int `json:"all_count"`
}

// ConversationListOptions configures [ConversationsService.List] and
// [ConversationsService.All].
type ConversationListOptions struct {
	// AssigneeType filters by assignment ("me", "unassigned", "all", "assigned").
	AssigneeType string
	// Status filters by conversation status ("open", "resolved", "pending", "snoozed", "all").
	Status ConversationStatus
	// Query filters conversations matching a search term.
	Query string
	// InboxID filters by inbox identifier.
	InboxID int64
	// TeamID filters by team identifier.
	TeamID int64
	// Labels filters by one or more label names.
	Labels []string
	// SortBy orders results (for example, "last_activity_at_desc", "created_at_asc").
	SortBy string
	// Page is the 1-based page number.
	Page int
}

// ConversationFilterOptions configures query parameters for
// [ConversationsService.Filter] and [ConversationsService.FilterAll].
type ConversationFilterOptions struct {
	// Page is the 1-based page number.
	Page int
	// SortBy orders filtered results.
	SortBy string
}

// ConversationCustomAttributesRequest configures [ConversationsService.SetCustomAttributes].
type ConversationCustomAttributesRequest struct {
	// CustomAttributes holds the attributes to set or merge.
	CustomAttributes map[string]any `json:"custom_attributes"`
	// Merge merges keys into existing attributes when true, or replaces all when false.
	Merge *bool `json:"merge,omitempty"`
}

// ConversationCreate holds input fields for [ConversationsService.Create].
type ConversationCreate struct {
	// SourceID is the contact inbox source identifier.
	SourceID string `json:"source_id,omitempty"`
	// InboxID is the target inbox identifier.
	InboxID int64 `json:"inbox_id,omitempty"`
	// ContactID is the existing contact identifier.
	ContactID int64 `json:"contact_id,omitempty"`
	// Status sets the initial conversation status.
	Status ConversationStatus `json:"status,omitempty"`
	// AssigneeID assigns the conversation to an agent.
	AssigneeID *int64 `json:"assignee_id,omitempty"`
	// TeamID assigns the conversation to a team.
	TeamID *int64 `json:"team_id,omitempty"`
	// SnoozedUntil sets the snooze end timestamp.
	SnoozedUntil *int64 `json:"snoozed_until,omitempty"`
	// AdditionalAttributes attaches channel metadata.
	AdditionalAttributes map[string]any `json:"additional_attributes,omitempty"`
	// CustomAttributes attaches custom attributes.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
	// Message optionally sends an initial message when creating the conversation.
	Message *ConversationInitialMessage `json:"message,omitempty"`
}

// ConversationInitialMessage is an optional initial message sent during
// [ConversationsService.Create].
type ConversationInitialMessage struct {
	// Content is the message text.
	Content string `json:"content"`
	// TemplateParams holds template parameters for template-based channels.
	TemplateParams *TemplateParams `json:"template_params,omitempty"`
}

// ConversationUpdate holds partial update fields for [ConversationsService.Update].
type ConversationUpdate struct {
	// Priority updates the conversation priority.
	Priority *ConversationPriority `json:"priority,omitempty"`
	// SLAPolicyID updates the SLA policy identifier.
	SLAPolicyID *int64 `json:"sla_policy_id,omitempty"`
}

// ConversationAssignment holds agent and/or team assignment parameters.
type ConversationAssignment struct {
	// AssigneeID sets the assigned agent ID (0 or nil unassigns depending on server).
	AssigneeID *int64 `json:"assignee_id,omitempty"`
	// TeamID sets the assigned team ID.
	TeamID *int64 `json:"team_id,omitempty"`
}

// ConversationToggleStatusRequest updates conversation status and optional snooze.
type ConversationToggleStatusRequest struct {
	// Status is the target conversation status.
	Status ConversationStatus `json:"status"`
	// SnoozedUntil is the Unix timestamp until which the conversation is snoozed.
	SnoozedUntil *int64 `json:"snoozed_until,omitempty"`
}

// ConversationToggleStatusResponse is returned by ToggleStatus.
type ConversationToggleStatusResponse struct {
	// Meta holds extra response metadata.
	Meta json.RawMessage `json:"meta,omitempty"`
	// Payload holds the updated status details.
	Payload struct {
		// Success reports whether the status transition succeeded.
		Success bool `json:"success"`
		// CurrentStatus is the new conversation status.
		CurrentStatus ConversationStatus `json:"current_status"`
		// ConversationID is the updated conversation identifier.
		ConversationID int64 `json:"conversation_id"`
		// AccountID is the owning account identifier.
		AccountID int64 `json:"account_id"`
	} `json:"payload"`
}

// ConversationToggleTypingRequest toggles the typing indicator state.
type ConversationToggleTypingRequest struct {
	// TypingStatus is "on" or "off".
	TypingStatus TypingStatus `json:"typing_status"`
	// IsPrivate indicates typing a private internal note.
	IsPrivate bool `json:"is_private,omitempty"`
}

// ReportingEvent represents a conversation or account reporting event.
type ReportingEvent struct {
	// ID is the reporting event identifier.
	ID int64 `json:"id"`
	// Name is the event name (for example, "first_response", "conversation_resolved").
	Name string `json:"name"`
	// Value is the measured numeric value (typically seconds).
	Value float64 `json:"value"`
	// ValueInBusinessHours is the measured value within business hours.
	ValueInBusinessHours float64 `json:"value_in_business_hours,omitempty"`
	// AccountID is the account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// InboxID is the inbox identifier.
	InboxID int64 `json:"inbox_id,omitempty"`
	// UserID is the agent identifier.
	UserID int64 `json:"user_id,omitempty"`
	// ConversationID is the conversation identifier.
	ConversationID int64 `json:"conversation_id,omitempty"`
	// EventStartTime is when the measured event started.
	EventStartTime Timestamp `json:"event_start_time,omitzero"`
	// EventEndTime is when the measured event ended.
	EventEndTime Timestamp `json:"event_end_time,omitzero"`
	// CreatedAt is when the event occurred.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// UpdatedAt is when the event was last updated.
	UpdatedAt Timestamp `json:"updated_at,omitzero"`
}

// conversationsListResponse unwraps GET /conversations (nested under data) and
// POST /conversations/filter (top-level payload/meta).
type conversationsListResponse struct {
	// Data holds meta and payload on GET /conversations.
	Data *struct {
		// Meta holds conversation counters.
		Meta ConversationCounts `json:"meta"`
		// Payload holds the page of conversations.
		Payload []Conversation `json:"payload"`
	} `json:"data,omitempty"`
	// Meta holds conversation counters on POST /conversations/filter.
	Meta *ConversationCounts `json:"meta,omitempty"`
	// Payload holds the page of conversations on POST /conversations/filter.
	Payload []Conversation `json:"payload,omitempty"`
}

// List returns a page of conversations in accountID
// (GET /api/v1/accounts/{account_id}/conversations).
func (s *ConversationsService) List(ctx context.Context, accountID int64, opts ConversationListOptions) (Page[Conversation], *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Page[Conversation]{}, nil, err
	}
	q := url.Values{}
	if opts.AssigneeType != "" {
		q.Set("assignee_type", opts.AssigneeType)
	}
	if opts.Status != "" {
		q.Set("status", string(opts.Status))
	}
	if opts.Query != "" {
		q.Set("q", opts.Query)
	}
	if opts.InboxID > 0 {
		q.Set("inbox_id", strconv.FormatInt(opts.InboxID, 10))
	}
	if opts.TeamID > 0 {
		q.Set("team_id", strconv.FormatInt(opts.TeamID, 10))
	}
	for _, lbl := range opts.Labels {
		q.Add("labels[]", lbl)
	}
	if opts.SortBy != "" {
		q.Set("sort_by", opts.SortBy)
	}
	applyPage(q, opts.Page)

	var env conversationsListResponse
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "conversations"},
		query:        q,
	}, &env)
	if err != nil {
		return Page[Conversation]{}, resp, err
	}
	return buildConversationPage(opts.Page, env), resp, nil
}

// All returns an iterator over all conversations matching opts across pages.
func (s *ConversationsService) All(ctx context.Context, accountID int64, opts ConversationListOptions) iter.Seq2[Conversation, error] {
	return paginatePages(ctx, opts.Page, func(ctx context.Context, pageNum int) (Page[Conversation], error) {
		cur := opts
		cur.Page = pageNum
		p, _, err := s.List(ctx, accountID, cur)
		return p, err
	})
}

// Create creates a new conversation (POST /api/v1/accounts/{account_id}/conversations).
// WARNING: When Message is set, this operation sends an external message to a
// contact. It is never retried automatically on failure.
func (s *ConversationsService) Create(ctx context.Context, accountID int64, in ConversationCreate) (Conversation, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Conversation{}, nil, err
	}
	var out Conversation
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "conversations"},
		body:         in,
	}, &out)
	if err != nil {
		return Conversation{}, resp, err
	}
	return out, resp, nil
}

// Get retrieves details of conversationID
// (GET /api/v1/accounts/{account_id}/conversations/{conversation_id}).
func (s *ConversationsService) Get(ctx context.Context, accountID, conversationID int64) (Conversation, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Conversation{}, nil, err
	}
	convSeg, err := formatID("conversation_id", conversationID)
	if err != nil {
		return Conversation{}, nil, err
	}
	var out Conversation
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "conversations", convSeg},
	}, &out)
	if err != nil {
		return Conversation{}, resp, err
	}
	return out, resp, nil
}

// Update modifies conversationID
// (PATCH /api/v1/accounts/{account_id}/conversations/{conversation_id}).
// This write operation is never retried automatically on failure.
func (s *ConversationsService) Update(ctx context.Context, accountID, conversationID int64, in ConversationUpdate) (Conversation, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Conversation{}, nil, err
	}
	convSeg, err := formatID("conversation_id", conversationID)
	if err != nil {
		return Conversation{}, nil, err
	}
	var out Conversation
	resp, err := s.transport.do(ctx, requestOptions{
		method:         http.MethodPatch,
		pathSegments:   []string{"api", "v1", "accounts", accSeg, "conversations", convSeg},
		body:           in,
		allowEmptyBody: true,
	}, &out)
	if err != nil {
		return Conversation{}, resp, err
	}
	return out, resp, nil
}

// Filter queries conversations using structured filter predicates
// (POST /api/v1/accounts/{account_id}/conversations/filter).
func (s *ConversationsService) Filter(ctx context.Context, accountID int64, req FilterRequest, opts ConversationFilterOptions) (Page[Conversation], *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Page[Conversation]{}, nil, err
	}
	q := url.Values{}
	applyPage(q, opts.Page)
	if opts.SortBy != "" {
		q.Set("sort_by", opts.SortBy)
	}
	var env conversationsListResponse
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "conversations", "filter"},
		query:        q,
		body:         req,
	}, &env)
	if err != nil {
		return Page[Conversation]{}, resp, err
	}
	return buildConversationPage(opts.Page, env), resp, nil
}

// FilterAll returns an iterator over all conversations matching req across pages.
func (s *ConversationsService) FilterAll(ctx context.Context, accountID int64, req FilterRequest, opts ConversationFilterOptions) iter.Seq2[Conversation, error] {
	return paginatePages(ctx, opts.Page, func(ctx context.Context, pageNum int) (Page[Conversation], error) {
		cur := opts
		cur.Page = pageNum
		p, _, err := s.Filter(ctx, accountID, req, cur)
		return p, err
	})
}

// Meta returns conversation counters matching opts
// (GET /api/v1/accounts/{account_id}/conversations/meta).
func (s *ConversationsService) Meta(ctx context.Context, accountID int64, opts ConversationListOptions) (ConversationCounts, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return ConversationCounts{}, nil, err
	}
	q := url.Values{}
	if opts.Status != "" {
		q.Set("status", string(opts.Status))
	}
	if opts.Query != "" {
		q.Set("q", opts.Query)
	}
	if opts.InboxID > 0 {
		q.Set("inbox_id", strconv.FormatInt(opts.InboxID, 10))
	}
	if opts.TeamID > 0 {
		q.Set("team_id", strconv.FormatInt(opts.TeamID, 10))
	}
	for _, lbl := range opts.Labels {
		q.Add("labels[]", lbl)
	}
	var env struct {
		// Meta holds the returned conversation counters.
		Meta ConversationCounts `json:"meta"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "conversations", "meta"},
		query:        q,
	}, &env)
	if err != nil {
		return ConversationCounts{}, resp, err
	}
	return env.Meta, resp, nil
}

// Assign assigns conversationID to an agent and/or team
// (POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/assignments).
// This write operation is never retried automatically on failure.
func (s *ConversationsService) Assign(ctx context.Context, accountID, conversationID int64, in ConversationAssignment) (json.RawMessage, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	convSeg, err := formatID("conversation_id", conversationID)
	if err != nil {
		return nil, nil, err
	}
	var out json.RawMessage
	resp, err := s.transport.do(ctx, requestOptions{
		method:         http.MethodPost,
		pathSegments:   []string{"api", "v1", "accounts", accSeg, "conversations", convSeg, "assignments"},
		body:           in,
		allowEmptyBody: true,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// ToggleStatus changes the status of conversationID
// (POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/toggle_status).
// This write operation is never retried automatically on failure.
func (s *ConversationsService) ToggleStatus(ctx context.Context, accountID, conversationID int64, in ConversationToggleStatusRequest) (ConversationToggleStatusResponse, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return ConversationToggleStatusResponse{}, nil, err
	}
	convSeg, err := formatID("conversation_id", conversationID)
	if err != nil {
		return ConversationToggleStatusResponse{}, nil, err
	}
	var out ConversationToggleStatusResponse
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "conversations", convSeg, "toggle_status"},
		body:         in,
	}, &out)
	if err != nil {
		return ConversationToggleStatusResponse{}, resp, err
	}
	return out, resp, nil
}

// TogglePriority sets the priority of conversationID
// (POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/toggle_priority).
// This write operation is never retried automatically on failure.
func (s *ConversationsService) TogglePriority(ctx context.Context, accountID, conversationID int64, priority ConversationPriority) (*Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, err
	}
	convSeg, err := formatID("conversation_id", conversationID)
	if err != nil {
		return nil, err
	}
	return s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "conversations", convSeg, "toggle_priority"},
		body:         map[string]ConversationPriority{"priority": priority},
	}, nil)
}

// ToggleTyping sets the typing indicator for conversationID
// (POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/toggle_typing_status).
// This write operation is never retried automatically on failure.
func (s *ConversationsService) ToggleTyping(ctx context.Context, accountID, conversationID int64, in ConversationToggleTypingRequest) (*Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, err
	}
	convSeg, err := formatID("conversation_id", conversationID)
	if err != nil {
		return nil, err
	}
	return s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "conversations", convSeg, "toggle_typing_status"},
		body:         in,
	}, nil)
}

// UpdateLastSeen marks conversationID as seen by the agent and returns the
// updated conversation when present
// (POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/update_last_seen).
// This write operation is never retried automatically on failure.
func (s *ConversationsService) UpdateLastSeen(ctx context.Context, accountID, conversationID int64) (Conversation, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Conversation{}, nil, err
	}
	convSeg, err := formatID("conversation_id", conversationID)
	if err != nil {
		return Conversation{}, nil, err
	}
	var out Conversation
	resp, err := s.transport.do(ctx, requestOptions{
		method:         http.MethodPost,
		pathSegments:   []string{"api", "v1", "accounts", accSeg, "conversations", convSeg, "update_last_seen"},
		allowEmptyBody: true,
	}, &out)
	if err != nil {
		return Conversation{}, resp, err
	}
	return out, resp, nil
}

// ListLabels lists labels attached to conversationID
// (GET /api/v1/accounts/{account_id}/conversations/{conversation_id}/labels).
func (s *ConversationsService) ListLabels(ctx context.Context, accountID, conversationID int64) ([]string, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	convSeg, err := formatID("conversation_id", conversationID)
	if err != nil {
		return nil, nil, err
	}
	var env struct {
		// Payload holds the label titles.
		Payload []string `json:"payload"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "conversations", convSeg, "labels"},
	}, &env)
	if err != nil {
		return nil, resp, err
	}
	return env.Payload, resp, nil
}

// SetLabels replaces the labels attached to conversationID
// (POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/labels).
// This write operation is never retried automatically on failure.
func (s *ConversationsService) SetLabels(ctx context.Context, accountID, conversationID int64, labels []string) ([]string, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	convSeg, err := formatID("conversation_id", conversationID)
	if err != nil {
		return nil, nil, err
	}
	if labels == nil {
		labels = []string{}
	}
	var env struct {
		// Payload holds the updated label titles.
		Payload []string `json:"payload"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "conversations", convSeg, "labels"},
		body:         map[string][]string{"labels": labels},
	}, &env)
	if err != nil {
		return nil, resp, err
	}
	return env.Payload, resp, nil
}

// SetCustomAttributes updates or merges custom attributes on conversationID
// (POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/custom_attributes).
// This write operation is never retried automatically on failure.
func (s *ConversationsService) SetCustomAttributes(ctx context.Context, accountID, conversationID int64, in ConversationCustomAttributesRequest) (map[string]any, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	convSeg, err := formatID("conversation_id", conversationID)
	if err != nil {
		return nil, nil, err
	}
	var env struct {
		// CustomAttributes holds the updated attributes map.
		CustomAttributes map[string]any `json:"custom_attributes"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "conversations", convSeg, "custom_attributes"},
		body:         in,
	}, &env)
	if err != nil {
		return nil, resp, err
	}
	return env.CustomAttributes, resp, nil
}

// DestroyCustomAttributes deletes the named custom attribute keys from conversationID
// (POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/destroy_custom_attributes).
// WARNING: This destructive operation removes stored attribute data and is
// never retried automatically on failure.
func (s *ConversationsService) DestroyCustomAttributes(ctx context.Context, accountID, conversationID int64, keys []string) (map[string]any, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	convSeg, err := formatID("conversation_id", conversationID)
	if err != nil {
		return nil, nil, err
	}
	var env struct {
		// CustomAttributes holds the remaining attributes map.
		CustomAttributes map[string]any `json:"custom_attributes"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:         http.MethodPost,
		pathSegments:   []string{"api", "v1", "accounts", accSeg, "conversations", convSeg, "destroy_custom_attributes"},
		body:           map[string][]string{"custom_attributes": keys},
		allowEmptyBody: true,
	}, &env)
	if err != nil {
		return nil, resp, err
	}
	return env.CustomAttributes, resp, nil
}

// ReportingEvents lists reporting events for conversationID
// (GET /api/v1/accounts/{account_id}/conversations/{conversation_id}/reporting_events).
func (s *ConversationsService) ReportingEvents(ctx context.Context, accountID, conversationID int64) ([]ReportingEvent, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	convSeg, err := formatID("conversation_id", conversationID)
	if err != nil {
		return nil, nil, err
	}
	var out []ReportingEvent
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "conversations", convSeg, "reporting_events"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// buildConversationPage normalizes list and filter envelopes into a [Page].
func buildConversationPage(requestedPage int, env conversationsListResponse) Page[Conversation] {
	page := requestedPage
	if page < 1 {
		page = 1
	}
	var items []Conversation
	var total int
	switch {
	case env.Data != nil:
		items = env.Data.Payload
		total = env.Data.Meta.AllCount
	default:
		items = env.Payload
		if env.Meta != nil {
			total = env.Meta.AllCount
		}
	}
	const defaultPageSize = 25
	hasMore := len(items) > 0 && total > page*defaultPageSize
	return Page[Conversation]{
		Items:      items,
		Page:       page,
		TotalCount: total,
		HasMore:    hasMore,
	}
}
