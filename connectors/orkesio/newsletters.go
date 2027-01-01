package orkesio

import (
	"context"
	"encoding/json"
	"fmt"
	"iter"
	"net/http"
	"time"
)

// NewslettersService manages WhatsApp Channels (newsletters) and their posts
// and administrators.
type NewslettersService struct {
	// client is the parent HTTP client.
	client *Client
}

// Newsletter represents a WhatsApp Channel (newsletter).
type Newsletter struct {
	// ID is the newsletter identifier (for example, "120363198765432109@newsletter").
	ID string `json:"id"`
	// Name is the channel name.
	Name string `json:"name,omitempty"`
	// Description is the channel description.
	Description string `json:"description,omitempty"`
	// PictureURL is the channel profile picture URL.
	PictureURL string `json:"picture_url,omitempty"`
	// PicturePreviewURL is the channel preview picture URL.
	PicturePreviewURL string `json:"picture_preview_url,omitempty"`
	// SubscriberCount is the subscriber count, when reported.
	SubscriberCount int `json:"subscriber_count,omitempty"`
	// Verified reports whether the channel is verified by WhatsApp.
	Verified bool `json:"verified,omitempty"`
	// InviteCode is the public invite key for the channel.
	InviteCode string `json:"invite_code,omitempty"`
	// ReactionMode is the configured reaction policy.
	ReactionMode string `json:"reaction_mode,omitempty"`
	// State is the channel lifecycle state.
	State string `json:"state,omitempty"`
	// CreatedAt is the channel creation timestamp.
	CreatedAt *time.Time `json:"created_at,omitempty"`
	// Role is the inbox's role in the channel ("owner", "admin", "subscriber").
	Role string `json:"role,omitempty"`
	// Muted reports whether notifications are muted for this channel.
	Muted bool `json:"muted,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [Newsletter] fields and preserves unknown JSON keys in Extra.
func (n *Newsletter) UnmarshalJSON(data []byte) error {
	type alias Newsletter
	return unmarshalWithExtra(data, (*alias)(n), &n.Extra)
}

// MarshalJSON encodes known [Newsletter] fields merged with unknown fields preserved in Extra.
func (n Newsletter) MarshalJSON() ([]byte, error) {
	type alias Newsletter
	return marshalWithExtra(alias(n), n.Extra)
}

// NewsletterPicture supplies a WhatsApp Channel profile picture via URL or base64.
type NewsletterPicture struct {
	// URL is a public image URL.
	URL string `json:"url,omitempty"`
	// Base64 is a base64-encoded image payload.
	Base64 string `json:"base64,omitempty"`
}

// NewsletterCreateParams configures [NewslettersService.Create].
type NewsletterCreateParams struct {
	// Name is the channel name.
	Name string `json:"name"`
	// Description is the optional channel description.
	Description string `json:"description,omitempty"`
	// Picture sets an optional channel picture via URL or base64.
	Picture *NewsletterPicture `json:"picture,omitempty"`
}

// NewsletterUpdateParams configures [NewslettersService.Update]
// (PATCH /newsletters).
//
// Orkesio enforces one_change_per_request on PATCH /newsletters: exactly ONE
// mutable field (Name, Description, Picture, ReactionMode, or Muted) may be
// set per call. Setting zero or multiple fields fails locally with
// [ErrOneChangePerRequest].
type NewsletterUpdateParams struct {
	// NewsletterID identifies the channel to update (sent in the JSON body).
	NewsletterID string `json:"newsletter_id"`
	// Name updates the channel name when non-nil.
	Name *string `json:"name,omitempty"`
	// Description updates the channel description when non-nil.
	Description *string `json:"description,omitempty"`
	// Picture updates the channel picture when non-nil.
	Picture *NewsletterPicture `json:"picture,omitempty"`
	// ReactionMode updates allowed reaction mode when non-nil.
	ReactionMode *string `json:"reaction_mode,omitempty"`
	// Muted mutes or unmutes channel notifications when non-nil.
	Muted *bool `json:"muted,omitempty"`
}

// validate enforces that exactly one mutable field is set in p.
func (p NewsletterUpdateParams) validate() error {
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
	if p.ReactionMode != nil {
		set++
	}
	if p.Muted != nil {
		set++
	}
	if set != 1 {
		return fmt.Errorf("%w: PATCH /newsletters got %d fields", ErrOneChangePerRequest, set)
	}
	return nil
}

// NewsletterSearchParams configures [NewslettersService.Search] and
// [NewslettersService.AllSearch].
type NewsletterSearchParams struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Search is the required directory search query.
	Search string
}

// NewsletterLiveUpdates represents the response of
// POST /newsletters/{newsletter_id}/live-updates.
type NewsletterLiveUpdates struct {
	// ExpiresIn is the subscription lifetime in seconds.
	ExpiresIn int `json:"expires_in,omitempty"`
}

// NewsletterIDParams carries a newsletter_id in the JSON body.
type NewsletterIDParams struct {
	// NewsletterID identifies the target channel.
	NewsletterID string `json:"newsletter_id"`
}

// NewsletterPost represents a post in a WhatsApp Channel.
type NewsletterPost struct {
	// ID is the post identifier.
	ID string `json:"id,omitempty"`
	// ServerID is the WhatsApp server post sequence ID.
	ServerID int `json:"server_id,omitempty"`
	// SentAt is the UTC timestamp when the post was published.
	SentAt *time.Time `json:"sent_at,omitempty"`
	// Views is the view count.
	Views int `json:"views,omitempty"`
	// Reactions holds reaction counts keyed by emoji.
	Reactions map[string]int `json:"reactions,omitempty"`
	// Message holds the underlying message object.
	Message *Message `json:"message,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [NewsletterPost] fields and preserves unknown JSON keys in Extra.
func (n *NewsletterPost) UnmarshalJSON(data []byte) error {
	type alias NewsletterPost
	return unmarshalWithExtra(data, (*alias)(n), &n.Extra)
}

// MarshalJSON encodes known [NewsletterPost] fields merged with unknown fields preserved in Extra.
func (n NewsletterPost) MarshalJSON() ([]byte, error) {
	type alias NewsletterPost
	return marshalWithExtra(alias(n), n.Extra)
}

// NewsletterMarkViewedParams configures [NewslettersService.MarkPostsViewed].
type NewsletterMarkViewedParams struct {
	// NewsletterID identifies the channel.
	NewsletterID string `json:"newsletter_id"`
	// ServerIDs lists post server IDs to mark as viewed.
	ServerIDs []int `json:"server_ids"`
}

// NewsletterEditPostParams configures [NewslettersService.EditPost]
// (PATCH /newsletters/messages).
type NewsletterEditPostParams struct {
	// NewsletterID identifies the channel (sent in the JSON body).
	NewsletterID string `json:"newsletter_id"`
	// MessageID identifies the post to edit (sent in the JSON body).
	MessageID string `json:"message_id"`
	// Text replaces text post content.
	Text string `json:"text,omitempty"`
	// Caption replaces media post caption.
	Caption string `json:"caption,omitempty"`
}

// NewsletterReactPostParams configures [NewslettersService.ReactToPost].
type NewsletterReactPostParams struct {
	// NewsletterID identifies the channel.
	NewsletterID string `json:"newsletter_id"`
	// MessageID identifies the post.
	MessageID string `json:"message_id"`
	// Emoji is the reaction emoji, or empty to remove reaction.
	Emoji string `json:"emoji"`
}

// NewsletterAdminParams configures [NewslettersService.InviteAdmin].
type NewsletterAdminParams struct {
	// NewsletterID identifies the channel.
	NewsletterID string `json:"newsletter_id"`
	// UserID identifies the user JID or phone number.
	UserID string `json:"user_id"`
}

// NewsletterTransferOwnerParams configures [NewslettersService.TransferOwner].
type NewsletterTransferOwnerParams struct {
	// NewsletterID identifies the channel.
	NewsletterID string `json:"newsletter_id"`
	// UserID identifies the new owner JID or phone number.
	UserID string `json:"user_id"`
	// StayAdmin keeps the previous owner as an admin when true.
	StayAdmin *bool `json:"stay_admin,omitempty"`
}

// newslettersListResponse models GET /newsletters and GET /newsletter-directory.
type newslettersListResponse struct {
	// Newsletters holds the returned channels.
	Newsletters []Newsletter `json:"newsletters"`
	// NextCursor is the opaque cursor for the next page (directory only).
	NextCursor string `json:"next_cursor,omitempty"`
}

// newsletterPostsResponse models GET /newsletters/{newsletter_id}/messages.
type newsletterPostsResponse struct {
	// Messages holds the returned page of channel posts.
	Messages []NewsletterPost `json:"messages"`
	// NextCursor is the opaque cursor for the next page.
	NextCursor string `json:"next_cursor,omitempty"`
}

// List returns all followed and owned newsletters (GET /newsletters).
func (s *NewslettersService) List(ctx context.Context) ([]Newsletter, *Response, error) {
	var out newslettersListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"newsletters"},
		auth:         authInbox,
	}, &out)
	return out.Newsletters, resp, err
}

// Create creates a new WhatsApp Channel (POST /newsletters).
// This operation is never retried automatically.
func (s *NewslettersService) Create(ctx context.Context, params NewsletterCreateParams) (Newsletter, *Response, error) {
	var out Newsletter
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"newsletters"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Update updates a single field of a newsletter (PATCH /newsletters). The
// newsletter_id is sent in the JSON body. Setting zero or more than one
// mutable field fails locally with [ErrOneChangePerRequest] before any HTTP
// call. This operation is never retried automatically.
func (s *NewslettersService) Update(ctx context.Context, params NewsletterUpdateParams) (Newsletter, *Response, error) {
	if err := params.validate(); err != nil {
		return Newsletter{}, nil, err
	}
	var out Newsletter
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"newsletters"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Search searches public WhatsApp Channels (GET /newsletter-directory).
func (s *NewslettersService) Search(ctx context.Context, params NewsletterSearchParams) (Page[Newsletter], *Response, error) {
	q := params.toQuery()
	if params.Search != "" {
		q.Set("search", params.Search)
	}
	var raw newslettersListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"newsletter-directory"},
		query:        q,
		auth:         authInbox,
	}, &raw)
	return Page[Newsletter]{Items: raw.Newsletters, NextCursor: raw.NextCursor}, resp, err
}

// AllSearch returns an iterator over all public newsletters matching params.
func (s *NewslettersService) AllSearch(ctx context.Context, params NewsletterSearchParams) iter.Seq2[Newsletter, error] {
	return paginate(ctx, params.ListOptions, func(ctx context.Context, lo ListOptions) (Page[Newsletter], error) {
		p := params
		p.ListOptions = lo
		page, _, err := s.Search(ctx, p)
		return page, err
	})
}

// GetInvite previews a newsletter from its invite key
// (GET /newsletter-invites/{key}).
func (s *NewslettersService) GetInvite(ctx context.Context, key string) (Newsletter, *Response, error) {
	var out Newsletter
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"newsletter-invites", key},
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Get returns details for a single newsletter (GET /newsletters/{newsletter_id}).
func (s *NewslettersService) Get(ctx context.Context, newsletterID string) (Newsletter, *Response, error) {
	var out Newsletter
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"newsletters", newsletterID},
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Delete permanently deletes an owned newsletter
// (DELETE /newsletters/{newsletter_id}). Warning: permanently deletes the
// channel and is never retried automatically.
func (s *NewslettersService) Delete(ctx context.Context, newsletterID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"newsletters", newsletterID},
		auth:         authInbox,
	}, nil)
}

// Unfollow stops following a newsletter
// (DELETE /newsletters/{newsletter_id}/follow). This operation is never retried
// automatically.
func (s *NewslettersService) Unfollow(ctx context.Context, newsletterID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"newsletters", newsletterID, "follow"},
		auth:         authInbox,
	}, nil)
}

// SubscribeLiveUpdates subscribes to live view/reaction count updates for a
// newsletter (POST /newsletters/{newsletter_id}/live-updates). Note: this is
// one of the three Orkesio POST/PATCH routes that place the ID in the URL path.
// This operation is never retried automatically.
func (s *NewslettersService) SubscribeLiveUpdates(ctx context.Context, newsletterID string) (NewsletterLiveUpdates, *Response, error) {
	var out NewsletterLiveUpdates
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"newsletters", newsletterID, "live-updates"},
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Follow follows a newsletter (POST /newsletters/follow).
// This operation is never retried automatically.
func (s *NewslettersService) Follow(ctx context.Context, newsletterID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"newsletters", "follow"},
		body:         NewsletterIDParams{NewsletterID: newsletterID},
		auth:         authInbox,
	}, nil)
}

// ListPosts returns a cursor-paginated page of posts in a newsletter
// (GET /newsletters/{newsletter_id}/messages).
func (s *NewslettersService) ListPosts(ctx context.Context, newsletterID string, opts ListOptions) (Page[NewsletterPost], *Response, error) {
	var raw newsletterPostsResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"newsletters", newsletterID, "messages"},
		query:        opts.toQuery(),
		auth:         authInbox,
	}, &raw)
	return Page[NewsletterPost]{Items: raw.Messages, NextCursor: raw.NextCursor}, resp, err
}

// AllPosts returns an iterator over all posts in a newsletter.
func (s *NewslettersService) AllPosts(ctx context.Context, newsletterID string, opts ListOptions) iter.Seq2[NewsletterPost, error] {
	return paginate(ctx, opts, func(ctx context.Context, lo ListOptions) (Page[NewsletterPost], error) {
		page, _, err := s.ListPosts(ctx, newsletterID, lo)
		return page, err
	})
}

// MarkPostsViewed marks newsletter posts as viewed
// (POST /newsletters/messages/viewed). This operation is never retried
// automatically.
func (s *NewslettersService) MarkPostsViewed(ctx context.Context, params NewsletterMarkViewedParams) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"newsletters", "messages", "viewed"},
		body:         params,
		auth:         authInbox,
	}, nil)
}

// DeletePost permanently deletes a newsletter post
// (DELETE /newsletters/{newsletter_id}/messages/{message_id}). Warning:
// deletes the post for all subscribers and is never retried automatically.
func (s *NewslettersService) DeletePost(ctx context.Context, newsletterID, messageID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"newsletters", newsletterID, "messages", messageID},
		auth:         authInbox,
	}, nil)
}

// EditPost edits a published newsletter post (PATCH /newsletters/messages).
// Both newsletter_id and message_id are sent in the JSON body. Warning: updates
// content visible to real subscribers and is never retried automatically.
func (s *NewslettersService) EditPost(ctx context.Context, params NewsletterEditPostParams) (NewsletterPost, *Response, error) {
	var out NewsletterPost
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"newsletters", "messages"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// ReactToPost adds or removes a reaction on a newsletter post
// (POST /newsletters/messages/reactions). This operation is never retried
// automatically.
func (s *NewslettersService) ReactToPost(ctx context.Context, params NewsletterReactPostParams) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"newsletters", "messages", "reactions"},
		body:         params,
		auth:         authInbox,
	}, nil)
}

// InviteAdmin invites a user to administer a newsletter
// (POST /newsletters/admins). This operation is never retried automatically.
func (s *NewslettersService) InviteAdmin(ctx context.Context, params NewsletterAdminParams) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"newsletters", "admins"},
		body:         params,
		auth:         authInbox,
	}, nil)
}

// AcceptAdmin accepts a newsletter administrator invitation
// (POST /newsletters/admins/accept). This operation is never retried
// automatically.
func (s *NewslettersService) AcceptAdmin(ctx context.Context, newsletterID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"newsletters", "admins", "accept"},
		body:         NewsletterIDParams{NewsletterID: newsletterID},
		auth:         authInbox,
	}, nil)
}

// RemoveAdmin removes an administrator from a newsletter
// (DELETE /newsletters/{newsletter_id}/admins/{user_id}). This operation is
// never retried automatically.
func (s *NewslettersService) RemoveAdmin(ctx context.Context, newsletterID, userID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"newsletters", newsletterID, "admins", userID},
		auth:         authInbox,
	}, nil)
}

// RevokeAdminInvite cancels a pending administrator invitation
// (DELETE /newsletters/{newsletter_id}/admin-invites/{user_id}). This operation
// is never retried automatically.
func (s *NewslettersService) RevokeAdminInvite(ctx context.Context, newsletterID, userID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"newsletters", newsletterID, "admin-invites", userID},
		auth:         authInbox,
	}, nil)
}

// TransferOwner transfers newsletter ownership to another user
// (POST /newsletters/owner). Warning: transfers channel ownership and is never
// retried automatically.
func (s *NewslettersService) TransferOwner(ctx context.Context, params NewsletterTransferOwnerParams) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"newsletters", "owner"},
		body:         params,
		auth:         authInbox,
	}, nil)
}
