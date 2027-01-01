package eduzz

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// HeyCampService provides access to HeyCamp community endpoints under
// /heycamp/v1.
type HeyCampService struct {
	// client is the owning Eduzz API client.
	client *Client
}

// HeyCampSpace represents a space inside a HeyCamp community.
type HeyCampSpace struct {
	// ID is the space identifier.
	ID int64 `json:"id"`
	// Name is the space name.
	Name string `json:"name"`
	// Private reports whether the space is private.
	Private bool `json:"private,omitempty"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListSpaces lists spaces in a community
// (GET /heycamp/v1/spaces/community/{communityId}).
func (s *HeyCampService) ListSpaces(ctx context.Context, communityID string, opts PageOptions) (Page[HeyCampSpace], *Response, error) {
	if err := validatePathSegment(communityID); err != nil {
		return Page[HeyCampSpace]{}, nil, err
	}
	q := url.Values{}
	opts.applyToQuery(q)
	var out Page[HeyCampSpace]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"heycamp", "v1", "spaces", "community", communityID},
		query:        q,
	}, &out)
	if err != nil {
		return Page[HeyCampSpace]{}, resp, err
	}
	return out, resp, nil
}

// CreateHeyCampInvitationInput is the request payload for
// POST /heycamp/v1/invitations.
type CreateHeyCampInvitationInput struct {
	// CommunityID is the target community identifier.
	CommunityID int64 `json:"communityId"`
	// SpaceID is the target space identifier.
	SpaceID int64 `json:"spaceId"`
	// Email is the invitee's email address.
	Email string `json:"email"`
}

// HeyCampInvitation represents a community invitation returned by
// CreateInvitation and ListInvitations.
type HeyCampInvitation struct {
	// ID is the invitation identifier.
	ID int64 `json:"id"`
	// Email is the invitee email (returned by ListInvitations).
	Email string `json:"email,omitempty"`
	// InvitedBy is the inviter member ID (returned by ListInvitations).
	InvitedBy int64 `json:"invitedBy,omitempty"`
	// CreatedAt is when the invitation was created (returned by ListInvitations).
	CreatedAt string `json:"createdAt,omitempty"`
	// RedeemedAt is when the invitation was redeemed (returned by ListInvitations).
	RedeemedAt string `json:"redeemedAt,omitempty"`
	// InvitationURL is the invitation link.
	InvitationURL string `json:"invitationUrl"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// CreateInvitation creates and sends a community invitation
// (POST /heycamp/v1/invitations).
//
// This operation sends an invitation to a person and is never retried
// automatically.
func (s *HeyCampService) CreateInvitation(ctx context.Context, in CreateHeyCampInvitationInput) (HeyCampInvitation, *Response, error) {
	var out HeyCampInvitation
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"heycamp", "v1", "invitations"},
		body:          in,
		sideEffecting: true,
	}, &out)
	if err != nil {
		return HeyCampInvitation{}, resp, err
	}
	return out, resp, nil
}

// ListHeyCampInvitationsOptions filters GET /heycamp/v1/invitations/{communityId}.
type ListHeyCampInvitationsOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// Status filters by invitation status ("accepted" or "pending").
	Status string
}

// toQuery encodes opts into URL query parameters.
func (o ListHeyCampInvitationsOptions) toQuery() url.Values {
	q := url.Values{}
	o.applyToQuery(q)
	if o.Status != "" {
		q.Set("status", o.Status)
	}
	return q
}

// ListInvitations lists invitations for a community
// (GET /heycamp/v1/invitations/{communityId}).
func (s *HeyCampService) ListInvitations(ctx context.Context, communityID string, opts ListHeyCampInvitationsOptions) (Page[HeyCampInvitation], *Response, error) {
	if err := validatePathSegment(communityID); err != nil {
		return Page[HeyCampInvitation]{}, nil, err
	}
	var out Page[HeyCampInvitation]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"heycamp", "v1", "invitations", communityID},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return Page[HeyCampInvitation]{}, resp, err
	}
	return out, resp, nil
}

// HeyCampSocialMedias holds social media profile links for a [HeyCampMember].
type HeyCampSocialMedias struct {
	// Instagram is the Instagram profile URL.
	Instagram string `json:"instagram"`
	// Facebook is the Facebook profile URL.
	Facebook string `json:"facebook"`
	// LinkedIn is the LinkedIn profile URL.
	LinkedIn string `json:"linkedin"`
	// X is the X (Twitter) profile URL.
	X string `json:"x"`
}

// HeyCampMember is the central HeyCamp member type returned by ListMembers,
// GetMember, and UpdateMember.
type HeyCampMember struct {
	// ID is the member identifier.
	ID int64 `json:"id"`
	// Email is the member's email address.
	Email string `json:"email"`
	// Name is the member's display name.
	Name string `json:"name"`
	// CreatedAt is when the member joined.
	CreatedAt string `json:"createdAt"`
	// DeletedAt is the optional deletion timestamp.
	DeletedAt string `json:"deletedAt,omitempty"`
	// Origin is the member acquisition origin.
	Origin string `json:"origin,omitempty"`
	// ReferrerURL is the member referrer URL.
	ReferrerURL string `json:"referrerUrl,omitempty"`
	// SocialMedias holds the member's social links.
	SocialMedias *HeyCampSocialMedias `json:"socialMedias,omitzero"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UpdateHeyCampMemberInput is the request payload for PUT /heycamp/v1/members/{memberId}.
type UpdateHeyCampMemberInput struct {
	// Email is the updated email address.
	Email string `json:"email"`
	// SocialMedias holds updated social media links.
	SocialMedias HeyCampSocialMedias `json:"socialMedias"`
}

// UpdateMember updates a HeyCamp member's profile
// (PUT /heycamp/v1/members/{memberId}).
//
// This operation mutates member profile data and is never retried automatically.
func (s *HeyCampService) UpdateMember(ctx context.Context, memberID string, in UpdateHeyCampMemberInput) (HeyCampMember, *Response, error) {
	if err := validatePathSegment(memberID); err != nil {
		return HeyCampMember{}, nil, err
	}
	var out HeyCampMember
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPut,
		pathSegments:  []string{"heycamp", "v1", "members", memberID},
		body:          in,
		sideEffecting: true,
	}, &out)
	if err != nil {
		return HeyCampMember{}, resp, err
	}
	return out, resp, nil
}

// GetMember returns details for a member in a community
// (GET /heycamp/v1/members/{memberId}/community/{communityId}).
func (s *HeyCampService) GetMember(ctx context.Context, memberID, communityID string) (HeyCampMember, *Response, error) {
	if err := validatePathSegment(memberID); err != nil {
		return HeyCampMember{}, nil, err
	}
	if err := validatePathSegment(communityID); err != nil {
		return HeyCampMember{}, nil, err
	}
	var out HeyCampMember
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"heycamp", "v1", "members", memberID, "community", communityID},
	}, &out)
	if err != nil {
		return HeyCampMember{}, resp, err
	}
	return out, resp, nil
}

// DeleteMember removes a member from a community
// (DELETE /heycamp/v1/members/{memberId}/community/{communityId}).
//
// This operation permanently deletes member access and is never retried
// automatically.
func (s *HeyCampService) DeleteMember(ctx context.Context, memberID, communityID string) (StatusMessage, *Response, error) {
	if err := validatePathSegment(memberID); err != nil {
		return StatusMessage{}, nil, err
	}
	if err := validatePathSegment(communityID); err != nil {
		return StatusMessage{}, nil, err
	}
	var out StatusMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodDelete,
		pathSegments:  []string{"heycamp", "v1", "members", memberID, "community", communityID},
		sideEffecting: true,
	}, &out)
	if err != nil {
		return StatusMessage{}, resp, err
	}
	return out, resp, nil
}

// BulkDeleteMembers initiates bulk deletion of members
// (DELETE /heycamp/v1/members/bulk).
//
// This operation permanently deletes member records and is never retried
// automatically.
func (s *HeyCampService) BulkDeleteMembers(ctx context.Context) (StatusMessage, *Response, error) {
	var out StatusMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodDelete,
		pathSegments:  []string{"heycamp", "v1", "members", "bulk"},
		sideEffecting: true,
	}, &out)
	if err != nil {
		return StatusMessage{}, resp, err
	}
	return out, resp, nil
}

// ListHeyCampMembersOptions filters GET /heycamp/v1/members/community/{communityId}.
type ListHeyCampMembersOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// StartDate filters from this UTC timestamp (formatted with Z suffix).
	StartDate time.Time
	// EndDate filters until this UTC timestamp (formatted with Z suffix).
	EndDate time.Time
	// Status filters by member status ("active" or "deleted").
	Status string
}

// toQuery encodes opts into URL query parameters.
func (o ListHeyCampMembersOptions) toQuery() url.Values {
	q := url.Values{}
	o.applyToQuery(q)
	if !o.StartDate.IsZero() {
		q.Set("startDate", FormatUTC(o.StartDate))
	}
	if !o.EndDate.IsZero() {
		q.Set("endDate", FormatUTC(o.EndDate))
	}
	if o.Status != "" {
		q.Set("status", o.Status)
	}
	return q
}

// ListMembers lists members of a community
// (GET /heycamp/v1/members/community/{communityId}).
func (s *HeyCampService) ListMembers(ctx context.Context, communityID string, opts ListHeyCampMembersOptions) (Page[HeyCampMember], *Response, error) {
	if err := validatePathSegment(communityID); err != nil {
		return Page[HeyCampMember]{}, nil, err
	}
	var out Page[HeyCampMember]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"heycamp", "v1", "members", "community", communityID},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return Page[HeyCampMember]{}, resp, err
	}
	return out, resp, nil
}

// HeyCampPostRef identifies a post in member engagement reports.
type HeyCampPostRef struct {
	// ID is the post identifier.
	ID int64 `json:"id"`
	// Title is the post title.
	Title string `json:"title"`
}

// HeyCampMemberEngagement represents a member's comment or like activity.
type HeyCampMemberEngagement struct {
	// ID is the member identifier.
	ID int64 `json:"id"`
	// Name is the member name.
	Name string `json:"name"`
	// Email is the member email.
	Email string `json:"email"`
	// Posts lists posts the member interacted with.
	Posts []HeyCampPostRef `json:"posts"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListHeyCampEngagementOptions filters member engagement endpoints.
type ListHeyCampEngagementOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// Days limits the lookback window in days.
	Days int
}

// toQuery encodes opts into URL query parameters.
func (o ListHeyCampEngagementOptions) toQuery() url.Values {
	q := url.Values{}
	o.applyToQuery(q)
	if o.Days > 0 {
		q.Set("days", strconv.Itoa(o.Days))
	}
	return q
}

// ListMemberComments lists member comment engagement in a community
// (GET /heycamp/v1/members/community/{communityId}/comments).
func (s *HeyCampService) ListMemberComments(ctx context.Context, communityID string, opts ListHeyCampEngagementOptions) (Page[HeyCampMemberEngagement], *Response, error) {
	if err := validatePathSegment(communityID); err != nil {
		return Page[HeyCampMemberEngagement]{}, nil, err
	}
	var out Page[HeyCampMemberEngagement]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"heycamp", "v1", "members", "community", communityID, "comments"},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return Page[HeyCampMemberEngagement]{}, resp, err
	}
	return out, resp, nil
}

// ListMemberLikes lists member like engagement in a community
// (GET /heycamp/v1/members/community/{communityId}/likes).
func (s *HeyCampService) ListMemberLikes(ctx context.Context, communityID string, opts ListHeyCampEngagementOptions) (Page[HeyCampMemberEngagement], *Response, error) {
	if err := validatePathSegment(communityID); err != nil {
		return Page[HeyCampMemberEngagement]{}, nil, err
	}
	var out Page[HeyCampMemberEngagement]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"heycamp", "v1", "members", "community", communityID, "likes"},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return Page[HeyCampMemberEngagement]{}, resp, err
	}
	return out, resp, nil
}

// HeyCampMemberRef identifies a member on a post or comment.
type HeyCampMemberRef struct {
	// ID is the member identifier.
	ID int64 `json:"id"`
	// Name is the member name (present on comments).
	Name string `json:"name,omitempty"`
	// Email is the member email (present on posts).
	Email string `json:"email,omitempty"`
}

// HeyCampPost is the central HeyCamp post type returned by ListPosts, GetPost,
// TopCommentedPosts, and TopLikedPosts.
type HeyCampPost struct {
	// ID is the post identifier.
	ID int64 `json:"id"`
	// Title is the post title.
	Title string `json:"title"`
	// Content is the full post body (returned by GetPost).
	Content string `json:"content,omitempty"`
	// CreatedAt is when the post was created.
	CreatedAt string `json:"createdAt"`
	// UpdatedAt is when the post was last updated.
	UpdatedAt string `json:"updatedAt"`
	// TotalComments is the comment count.
	TotalComments int `json:"totalComments"`
	// TotalLikes is the like count.
	TotalLikes int `json:"totalLikes"`
	// Member identifies the post author.
	Member HeyCampMemberRef `json:"member"`
	// Space identifies the community space.
	Space HeyCampSpace `json:"space"`
	// Tags lists post tags.
	Tags []string `json:"tags"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// GetPost returns a single community post
// (GET /heycamp/v1/posts/{postId}/community/{communityId}).
func (s *HeyCampService) GetPost(ctx context.Context, postID, communityID string) (HeyCampPost, *Response, error) {
	if err := validatePathSegment(postID); err != nil {
		return HeyCampPost{}, nil, err
	}
	if err := validatePathSegment(communityID); err != nil {
		return HeyCampPost{}, nil, err
	}
	var out HeyCampPost
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"heycamp", "v1", "posts", postID, "community", communityID},
	}, &out)
	if err != nil {
		return HeyCampPost{}, resp, err
	}
	return out, resp, nil
}

// ListPosts lists posts in a community
// (GET /heycamp/v1/posts/community/{communityId}).
func (s *HeyCampService) ListPosts(ctx context.Context, communityID string, opts PageOptions) (Page[HeyCampPost], *Response, error) {
	if err := validatePathSegment(communityID); err != nil {
		return Page[HeyCampPost]{}, nil, err
	}
	q := url.Values{}
	opts.applyToQuery(q)
	var out Page[HeyCampPost]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"heycamp", "v1", "posts", "community", communityID},
		query:        q,
	}, &out)
	if err != nil {
		return Page[HeyCampPost]{}, resp, err
	}
	return out, resp, nil
}

// HeyCampDaysOptions configures the days lookback query parameter.
type HeyCampDaysOptions struct {
	// Days limits the lookback window in days.
	Days int
}

// toQuery encodes opts into URL query parameters.
func (o HeyCampDaysOptions) toQuery() url.Values {
	q := url.Values{}
	if o.Days > 0 {
		q.Set("days", strconv.Itoa(o.Days))
	}
	return q
}

// TopCommentedPosts returns the most commented posts in a community
// (GET /heycamp/v1/posts/community/{communityId}/top/commented).
func (s *HeyCampService) TopCommentedPosts(ctx context.Context, communityID string, opts HeyCampDaysOptions) (ItemsEnvelope[HeyCampPost], *Response, error) {
	if err := validatePathSegment(communityID); err != nil {
		return ItemsEnvelope[HeyCampPost]{}, nil, err
	}
	var out ItemsEnvelope[HeyCampPost]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"heycamp", "v1", "posts", "community", communityID, "top", "commented"},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return ItemsEnvelope[HeyCampPost]{}, resp, err
	}
	return out, resp, nil
}

// TopLikedPosts returns the most liked posts in a community
// (GET /heycamp/v1/posts/community/{communityId}/top/liked).
func (s *HeyCampService) TopLikedPosts(ctx context.Context, communityID string, opts HeyCampDaysOptions) (ItemsEnvelope[HeyCampPost], *Response, error) {
	if err := validatePathSegment(communityID); err != nil {
		return ItemsEnvelope[HeyCampPost]{}, nil, err
	}
	var out ItemsEnvelope[HeyCampPost]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"heycamp", "v1", "posts", "community", communityID, "top", "liked"},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return ItemsEnvelope[HeyCampPost]{}, resp, err
	}
	return out, resp, nil
}

// HeyCampTotalComments represents the comment total returned by
// GET /heycamp/v1/posts/community/{communityId}/total/comments.
type HeyCampTotalComments struct {
	// TotalComments is the total number of comments in the period.
	TotalComments int `json:"totalComments"`
}

// TotalPostComments returns the total comment count in a community
// (GET /heycamp/v1/posts/community/{communityId}/total/comments).
func (s *HeyCampService) TotalPostComments(ctx context.Context, communityID string, opts HeyCampDaysOptions) (HeyCampTotalComments, *Response, error) {
	if err := validatePathSegment(communityID); err != nil {
		return HeyCampTotalComments{}, nil, err
	}
	var out HeyCampTotalComments
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"heycamp", "v1", "posts", "community", communityID, "total", "comments"},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return HeyCampTotalComments{}, resp, err
	}
	return out, resp, nil
}

// HeyCampCommentEntry represents a single comment or reply on a HeyCamp post.
type HeyCampCommentEntry struct {
	// ID is the comment or reply identifier.
	ID int64 `json:"id"`
	// Text is the comment or reply text.
	Text string `json:"text"`
	// CreatedAt is when the comment or reply was posted.
	CreatedAt string `json:"createdAt"`
	// Member identifies the author.
	Member HeyCampMemberRef `json:"member"`
}

// HeyCampPostComments represents a post along with its comments and replies
// returned by GET /heycamp/v1/comments/on-post/{postId}/community/{communityId}.
type HeyCampPostComments struct {
	// ID is the post identifier.
	ID int64 `json:"id"`
	// Title is the post title.
	Title string `json:"title"`
	// CreatedAt is when the post was created.
	CreatedAt string `json:"createdAt"`
	// Member identifies the post author.
	Member HeyCampMemberRef `json:"member"`
	// Comments lists top-level comments on the post.
	Comments []HeyCampCommentEntry `json:"comments"`
	// Replies lists replies to comments on the post.
	Replies []HeyCampCommentEntry `json:"replies"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListPostComments lists comments and replies on a community post
// (GET /heycamp/v1/comments/on-post/{postId}/community/{communityId}).
func (s *HeyCampService) ListPostComments(ctx context.Context, postID, communityID string) (HeyCampPostComments, *Response, error) {
	if err := validatePathSegment(postID); err != nil {
		return HeyCampPostComments{}, nil, err
	}
	if err := validatePathSegment(communityID); err != nil {
		return HeyCampPostComments{}, nil, err
	}
	var out HeyCampPostComments
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"heycamp", "v1", "comments", "on-post", postID, "community", communityID},
	}, &out)
	if err != nil {
		return HeyCampPostComments{}, resp, err
	}
	return out, resp, nil
}
