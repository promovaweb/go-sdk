package orkesio

import (
	"context"
	"encoding/json"
	"fmt"
	"iter"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// GroupsService manages WhatsApp groups and communities.
type GroupsService struct {
	// client is the parent HTTP client.
	client *Client
}

// GroupParticipant represents a member of a WhatsApp [Group].
type GroupParticipant struct {
	// ID is the participant identifier.
	ID string `json:"id,omitempty"`
	// Phone is the participant phone number, when available.
	Phone string `json:"phone,omitempty"`
	// LID is the WhatsApp linked identifier, when available.
	LID string `json:"lid,omitempty"`
	// Username is the participant @username, when available.
	Username string `json:"username,omitempty"`
	// Name is the participant name.
	Name string `json:"name,omitempty"`
	// DisplayName is the participant display name.
	DisplayName string `json:"display_name,omitempty"`
	// ContactName is the address-book contact name, when available.
	ContactName string `json:"contact_name,omitempty"`
	// PictureURL is the full profile picture URL.
	PictureURL string `json:"picture_url,omitempty"`
	// PicturePreviewURL is the thumbnail profile picture URL.
	PicturePreviewURL string `json:"picture_preview_url,omitempty"`
	// Role is "member", "admin", or "superadmin".
	Role string `json:"role,omitempty"`
}

// GroupPendingRequest represents a pending join approval request on a [Group].
type GroupPendingRequest struct {
	// ID is the requester identifier.
	ID string `json:"id,omitempty"`
	// Phone is the requester phone number, when available.
	Phone string `json:"phone,omitempty"`
	// LID is the requester WhatsApp linked identifier, when available.
	LID string `json:"lid,omitempty"`
	// RequestedAt is the UTC timestamp when the join request was made.
	RequestedAt string `json:"requested_at,omitempty"`
}

// Group represents a WhatsApp group or community.
type Group struct {
	// ID is the group identifier (for example, "120363028782550019@g.us").
	ID string `json:"id"`
	// Name is the group subject.
	Name string `json:"name,omitempty"`
	// NameSetAt is when the group name was last changed.
	NameSetAt *time.Time `json:"name_set_at,omitempty"`
	// NameSetBy identifies who last changed the group name.
	NameSetBy *Participant `json:"name_set_by,omitempty"`
	// IsAdmin reports whether the inbox is a group administrator.
	IsAdmin bool `json:"is_admin,omitempty"`
	// IsMember reports whether the inbox is currently a member.
	IsMember bool `json:"is_member,omitempty"`
	// CanSend reports whether the inbox is allowed to send messages in the group.
	CanSend bool `json:"can_send,omitempty"`
	// Description is the group description.
	Description string `json:"description,omitempty"`
	// DescriptionSetAt is when the group description was last changed.
	DescriptionSetAt *time.Time `json:"description_set_at,omitempty"`
	// DescriptionSetBy identifies who last changed the group description.
	DescriptionSetBy *Participant `json:"description_set_by,omitempty"`
	// Announce reports whether only admins can send messages.
	Announce bool `json:"announce,omitempty"`
	// Locked reports whether only admins can edit group info.
	Locked bool `json:"locked,omitempty"`
	// Community reports whether this group is a WhatsApp Community.
	Community bool `json:"community,omitempty"`
	// PictureURL is the group profile picture URL.
	PictureURL string `json:"picture_url,omitempty"`
	// PicturePreviewURL is the group preview picture URL.
	PicturePreviewURL string `json:"picture_preview_url,omitempty"`
	// Owner identifies the group creator/owner.
	Owner *Participant `json:"owner,omitempty"`
	// CreatedAt is the group creation timestamp.
	CreatedAt *time.Time `json:"created_at,omitempty"`
	// JoinApproval reports whether admin approval is required to join.
	JoinApproval bool `json:"join_approval,omitempty"`
	// MemberAddMode controls who can add new participants.
	MemberAddMode string `json:"member_add_mode,omitempty"`
	// EphemeralSeconds is the disappearing messages duration in seconds.
	EphemeralSeconds int `json:"ephemeral_seconds,omitempty"`
	// ParentCommunity identifies the parent community if this is a subgroup.
	ParentCommunity *CommunitySummary `json:"parent_community,omitempty"`
	// DefaultSubgroup reports whether this is a community's default announcement group.
	DefaultSubgroup bool `json:"default_subgroup,omitempty"`
	// DefaultSubgroupID is the default subgroup ID when this is a community.
	DefaultSubgroupID string `json:"default_subgroup_id,omitempty"`
	// ParticipantCount is the total number of group participants.
	ParticipantCount int `json:"participant_count,omitempty"`
	// Participants holds participant entries when requested.
	Participants []GroupParticipant `json:"participants,omitempty"`
	// InviteLink is the active group invite URL, when included.
	InviteLink string `json:"invite_link,omitempty"`
	// PendingRequests holds pending join approval requests, when included.
	PendingRequests []GroupPendingRequest `json:"pending_requests,omitempty"`
	// NeedsRefresh advises refreshing group metadata when true.
	NeedsRefresh bool `json:"needs_refresh,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [Group] fields and preserves unknown JSON keys in Extra.
func (g *Group) UnmarshalJSON(data []byte) error {
	type alias Group
	return unmarshalWithExtra(data, (*alias)(g), &g.Extra)
}

// MarshalJSON encodes known [Group] fields merged with unknown fields preserved in Extra.
func (g Group) MarshalJSON() ([]byte, error) {
	type alias Group
	return marshalWithExtra(alias(g), g.Extra)
}

// GroupListParams configures [GroupsService.List] and [GroupsService.All].
type GroupListParams struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Search filters groups by name.
	Search string
	// Participants includes participant lists when true.
	Participants *bool
	// Refresh refreshes group metadata from WhatsApp when true.
	Refresh *bool
}

// GroupCreateParams configures [GroupsService.Create].
type GroupCreateParams struct {
	// Name is the group or community name.
	Name string `json:"name"`
	// Participants lists initial participant phone numbers or JIDs.
	Participants []string `json:"participants,omitempty"`
	// Community creates a WhatsApp Community when true.
	Community *bool `json:"community,omitempty"`
}

// GroupParticipantFailure describes a participant that failed to be added
// during [GroupsService.Create].
type GroupParticipantFailure struct {
	// Participant is the phone number or JID as requested.
	Participant string `json:"participant,omitempty"`
	// Error describes why adding the participant failed.
	Error string `json:"error,omitempty"`
}

// GroupCreateResult represents the response of POST /groups.
type GroupCreateResult struct {
	// Group is the newly created group.
	Group Group `json:"group"`
	// Failed lists participants that could not be added.
	Failed []GroupParticipantFailure `json:"failed,omitempty"`
}

// GroupUpdateParams configures [GroupsService.Update] (PATCH /groups).
//
// Orkesio enforces one_change_per_request on PATCH /groups: exactly ONE
// mutable field (Name, Description, Picture, Announce, Locked, JoinApproval,
// MemberAddMode, or EphemeralSeconds) may be set per call. Setting zero or
// multiple fields is rejected locally with [ErrOneChangePerRequest].
type GroupUpdateParams struct {
	// GroupID identifies the group to update (sent in the JSON body).
	GroupID string `json:"group_id"`
	// Name updates the group name when non-nil.
	Name *string `json:"name,omitempty"`
	// Description updates the group description when non-nil.
	Description *string `json:"description,omitempty"`
	// Picture updates the group picture (URL, base64, or "remove") when non-nil.
	Picture *string `json:"picture,omitempty"`
	// Announce restricts sending messages to admins when non-nil.
	Announce *bool `json:"announce,omitempty"`
	// Locked restricts editing group info to admins when non-nil.
	Locked *bool `json:"locked,omitempty"`
	// JoinApproval requires admin approval to join when non-nil.
	JoinApproval *bool `json:"join_approval,omitempty"`
	// MemberAddMode controls who can add members when non-nil.
	MemberAddMode *string `json:"member_add_mode,omitempty"`
	// EphemeralSeconds configures disappearing messages duration when non-nil.
	EphemeralSeconds *int `json:"ephemeral_seconds,omitempty"`
}

// validate enforces that exactly one mutable field is set in p.
func (p GroupUpdateParams) validate() error {
	set := 0
	if p.Name != nil {
		set++
	}
	if p.Description != nil {
		set++
	}
	if p.Picture != nil {
		set++
	}
	if p.Announce != nil {
		set++
	}
	if p.Locked != nil {
		set++
	}
	if p.JoinApproval != nil {
		set++
	}
	if p.MemberAddMode != nil {
		set++
	}
	if p.EphemeralSeconds != nil {
		set++
	}
	if set != 1 {
		return fmt.Errorf("%w: PATCH /groups got %d fields", ErrOneChangePerRequest, set)
	}
	return nil
}

// GroupGetParams configures [GroupsService.Get].
type GroupGetParams struct {
	// Participants includes participants when true.
	Participants *bool
	// Include requests additional fields.
	Include string
	// Refresh refreshes metadata from WhatsApp when true.
	Refresh *bool
}

// GroupParticipantsParams configures [GroupsService.UpdateParticipants].
type GroupParticipantsParams struct {
	// GroupID identifies the target group (sent in the JSON body).
	GroupID string `json:"group_id"`
	// Action is "add", "remove", "promote", or "demote".
	Action string `json:"action"`
	// Participants lists the target participant numbers or JIDs.
	Participants []string `json:"participants"`
	// ShareHistory shares recent chat history when adding participants.
	ShareHistory *bool `json:"share_history,omitempty"`
}

// GroupParticipantAddRequest holds an individual invite generated when a
// participant's privacy settings prevent direct addition to a group.
type GroupParticipantAddRequest struct {
	// Code is the individual invitation code.
	Code string `json:"code,omitempty"`
	// ExpiresAt is the UTC timestamp when the invitation expires.
	ExpiresAt string `json:"expires_at,omitempty"`
}

// GroupParticipantResult describes the outcome for one participant in
// [GroupParticipantsResult].
type GroupParticipantResult struct {
	// Participant is the participant as requested.
	Participant string `json:"participant,omitempty"`
	// OK reports whether the action succeeded for this participant.
	OK bool `json:"ok,omitempty"`
	// Error describes the failure reason when OK is false.
	Error string `json:"error,omitempty"`
	// AddRequest holds an individual invite when privacy blocked direct add.
	AddRequest *GroupParticipantAddRequest `json:"add_request,omitempty"`
}

// GroupHistoryShareResult describes the outcome of sharing recent group history
// with newly added participants.
type GroupHistoryShareResult struct {
	// Sent reports whether history was sent.
	Sent bool `json:"sent,omitempty"`
	// MessageCount is the number of historical messages shared.
	MessageCount int `json:"message_count,omitempty"`
	// Error describes why history sharing failed, when applicable.
	Error string `json:"error,omitempty"`
	// Message provides human-readable detail about the history share outcome.
	Message string `json:"message,omitempty"`
}

// GroupParticipantsResult represents the response of POST /groups/participants.
type GroupParticipantsResult struct {
	// Results holds per-participant operation results.
	Results []GroupParticipantResult `json:"results,omitempty"`
	// Group holds updated group metadata, when returned.
	Group *Group `json:"group,omitempty"`
	// NeedsRefresh advises refreshing group metadata when true.
	NeedsRefresh bool `json:"needs_refresh,omitempty"`
	// History holds history sharing results, when applicable.
	History *GroupHistoryShareResult `json:"history,omitempty"`
}

// GroupIDParams carries a group_id in the JSON body.
type GroupIDParams struct {
	// GroupID identifies the target group.
	GroupID string `json:"group_id"`
}

// GroupInviteLink represents the response of POST /groups/invite-link/reset.
type GroupInviteLink struct {
	// InviteLink is the new group invitation URL.
	InviteLink string `json:"invite_link,omitempty"`
}

// CommunitySubgroupsParams configures [GroupsService.UpdateSubgroups].
type CommunitySubgroupsParams struct {
	// GroupID identifies the community group (sent in the JSON body).
	GroupID string `json:"group_id"`
	// Action is "add" or "remove".
	Action string `json:"action"`
	// GroupIDs lists subgroup IDs to link or unlink.
	GroupIDs []string `json:"group_ids"`
}

// CommunitySubgroupResult describes the outcome for one subgroup in
// [CommunitySubgroupsResult].
type CommunitySubgroupResult struct {
	// GroupID is the requested subgroup identifier.
	GroupID string `json:"group_id,omitempty"`
	// OK reports whether linking or unlinking succeeded.
	OK bool `json:"ok,omitempty"`
	// Error describes the failure reason when OK is false.
	Error string `json:"error,omitempty"`
}

// CommunitySubgroupsResult represents the response of POST /groups/subgroups.
type CommunitySubgroupsResult struct {
	// Results holds per-subgroup operation results.
	Results []CommunitySubgroupResult `json:"results,omitempty"`
}

// GroupAcceptInviteParams configures [GroupsService.AcceptInvite].
type GroupAcceptInviteParams struct {
	// Code is the group invitation code or full invite URL.
	Code string `json:"code"`
}

// groupListResponse models GET /groups.
type groupListResponse struct {
	// Groups holds the returned page of groups.
	Groups []Group `json:"groups"`
	// Total is the total number of groups.
	Total *int `json:"total,omitempty"`
	// NextCursor is the opaque cursor for the next page.
	NextCursor string `json:"next_cursor,omitempty"`
}

// List returns a cursor-paginated page of groups (GET /groups).
func (s *GroupsService) List(ctx context.Context, params GroupListParams) (Page[Group], *Response, error) {
	q := params.toQuery()
	if params.Search != "" {
		q.Set("search", params.Search)
	}
	if params.Participants != nil {
		q.Set("participants", strconv.FormatBool(*params.Participants))
	}
	if params.Refresh != nil {
		q.Set("refresh", strconv.FormatBool(*params.Refresh))
	}
	var raw groupListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"groups"},
		query:        q,
		auth:         authInbox,
	}, &raw)
	return Page[Group]{Items: raw.Groups, NextCursor: raw.NextCursor, Total: raw.Total}, resp, err
}

// All returns an iterator over all groups matching params (GET /groups).
func (s *GroupsService) All(ctx context.Context, params GroupListParams) iter.Seq2[Group, error] {
	return paginate(ctx, params.ListOptions, func(ctx context.Context, lo ListOptions) (Page[Group], error) {
		p := params
		p.ListOptions = lo
		page, _, err := s.List(ctx, p)
		return page, err
	})
}

// Create creates a WhatsApp group or community (POST /groups).
// Warning: notifies added real participants and is never retried automatically.
func (s *GroupsService) Create(ctx context.Context, params GroupCreateParams) (GroupCreateResult, *Response, error) {
	var out GroupCreateResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"groups"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Update updates a single field of a WhatsApp group (PATCH /groups). The
// group_id is sent in the JSON body. Setting zero or more than one mutable
// field fails locally with [ErrOneChangePerRequest] before any HTTP call.
// This operation is never retried automatically.
func (s *GroupsService) Update(ctx context.Context, params GroupUpdateParams) (Group, *Response, error) {
	if err := params.validate(); err != nil {
		return Group{}, nil, err
	}
	var out Group
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"groups"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Get returns details for a single group (GET /groups/{group_id}).
func (s *GroupsService) Get(ctx context.Context, groupID string, params GroupGetParams) (Group, *Response, error) {
	q := url.Values{}
	if params.Participants != nil {
		q.Set("participants", strconv.FormatBool(*params.Participants))
	}
	if params.Include != "" {
		q.Set("include", params.Include)
	}
	if params.Refresh != nil {
		q.Set("refresh", strconv.FormatBool(*params.Refresh))
	}
	var out Group
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"groups", groupID},
		query:        q,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// UpdateParticipants adds, removes, promotes, or demotes group participants
// (POST /groups/participants). Warning: affects real participants and is never
// retried automatically.
func (s *GroupsService) UpdateParticipants(ctx context.Context, params GroupParticipantsParams) (GroupParticipantsResult, *Response, error) {
	var out GroupParticipantsResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"groups", "participants"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// ResetInviteLink resets and returns a new invite link for a group
// (POST /groups/invite-link/reset). This operation is never retried automatically.
func (s *GroupsService) ResetInviteLink(ctx context.Context, groupID string) (GroupInviteLink, *Response, error) {
	var out GroupInviteLink
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"groups", "invite-link", "reset"},
		body:         GroupIDParams{GroupID: groupID},
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// UpdateSubgroups adds or removes subgroups of a WhatsApp Community
// (POST /groups/subgroups). This operation is never retried automatically.
func (s *GroupsService) UpdateSubgroups(ctx context.Context, params CommunitySubgroupsParams) (CommunitySubgroupsResult, *Response, error) {
	var out CommunitySubgroupsResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"groups", "subgroups"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// GetInvite previews group information from an invitation code
// (GET /group-invites/{code}).
func (s *GroupsService) GetInvite(ctx context.Context, code string) (Group, *Response, error) {
	var out Group
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"group-invites", code},
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// AcceptInvite joins a group using an invitation code
// (POST /group-invites/accept). This operation is never retried automatically.
func (s *GroupsService) AcceptInvite(ctx context.Context, code string) (Group, *Response, error) {
	var out Group
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"group-invites", "accept"},
		body:         GroupAcceptInviteParams{Code: code},
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Leave leaves a WhatsApp group (POST /groups/leave).
// Warning: removes the inbox from the group and is never retried automatically.
func (s *GroupsService) Leave(ctx context.Context, groupID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"groups", "leave"},
		body:         GroupIDParams{GroupID: groupID},
		auth:         authInbox,
	}, nil)
}
