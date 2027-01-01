package orkesio

import (
	"context"
	"iter"
	"net/http"
)

// StatusPostsService lists and publishes WhatsApp Status posts.
type StatusPostsService struct {
	// client is the parent HTTP client.
	client *Client
}

// StatusPostCreateParams configures [StatusPostsService.Post].
type StatusPostCreateParams struct {
	// Type is the status post content type ("text", "image", "video", "audio").
	Type string `json:"type"`
	// Text is the status text or caption.
	Text string `json:"text,omitempty"`
	// URL is a public media URL for media status posts.
	URL string `json:"url,omitempty"`
	// Base64 is a base64 media payload for media status posts.
	Base64 string `json:"base64,omitempty"`
	// MimeType optionally specifies the media MIME type.
	MimeType string `json:"mime_type,omitempty"`
	// BackgroundColor sets the ARGB integer background color for text status posts.
	BackgroundColor *int `json:"background_color,omitempty"`
	// Font sets the font style index for text status posts.
	Font *int `json:"font,omitempty"`
	// Recipients limits visibility to specific phone numbers or JIDs.
	Recipients []string `json:"recipients,omitempty"`
	// MaxRecipients caps the recipient audience size when non-nil.
	MaxRecipients *int `json:"max_recipients,omitempty"`
	// GroupID restricts visibility to a group when set.
	GroupID string `json:"group_id,omitempty"`
}

// StatusPostDiscardedRecipient explains why a requested status recipient was
// excluded from the audience.
type StatusPostDiscardedRecipient struct {
	// Input is the recipient identifier as requested.
	Input string `json:"input,omitempty"`
	// Reason explains why the recipient was discarded.
	Reason string `json:"reason,omitempty"`
}

// StatusPostAudience describes the resolved audience of a published status post.
type StatusPostAudience struct {
	// Count is the number of contacts included in the status audience.
	Count int `json:"count,omitempty"`
	// Discarded lists requested recipients that could not be included.
	Discarded []StatusPostDiscardedRecipient `json:"discarded,omitempty"`
}

// StatusPostResult represents the response of POST /status-posts.
type StatusPostResult struct {
	// Message is the published status message.
	Message Message `json:"message"`
	// Audience holds audience metadata returned by the server.
	Audience *StatusPostAudience `json:"audience,omitempty"`
}

// statusPostsListResponse models GET /status-posts.
type statusPostsListResponse struct {
	// StatusPosts holds the returned page of status posts.
	StatusPosts []Message `json:"status_posts"`
	// NextCursor is the opaque cursor for the next page.
	NextCursor string `json:"next_cursor,omitempty"`
}

// List returns a cursor-paginated page of WhatsApp Status posts
// (GET /status-posts).
func (s *StatusPostsService) List(ctx context.Context, opts ListOptions) (Page[Message], *Response, error) {
	var raw statusPostsListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"status-posts"},
		query:        opts.toQuery(),
		auth:         authInbox,
	}, &raw)
	return Page[Message]{Items: raw.StatusPosts, NextCursor: raw.NextCursor}, resp, err
}

// All returns an iterator over all WhatsApp Status posts (GET /status-posts).
func (s *StatusPostsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Message, error] {
	return paginate(ctx, opts, func(ctx context.Context, lo ListOptions) (Page[Message], error) {
		page, _, err := s.List(ctx, lo)
		return page, err
	})
}

// Post publishes a new WhatsApp Status post (POST /status-posts).
//
// Warning: publishes content visible to real contacts on WhatsApp and is never
// retried automatically after a failure.
func (s *StatusPostsService) Post(ctx context.Context, params StatusPostCreateParams) (StatusPostResult, *Response, error) {
	var out StatusPostResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"status-posts"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}
