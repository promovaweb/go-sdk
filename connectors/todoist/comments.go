package todoist

import (
	"context"
	"errors"
	"iter"
	"net/http"
	"net/url"
	"strings"
)

// CommentsService provides access to all 7 Todoist API v1 comment endpoints.
type CommentsService struct {
	// client is the parent Todoist API client.
	client *Client
}

// CommentAttachment describes a file or link attachment on a [Comment] or
// [CommentCreate] payload. Additional provider-specific metadata is preserved
// in [ExtraFields.Extra].
type CommentAttachment struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// FileName is the attached file name.
	FileName string `json:"file_name,omitempty"`
	// FileSize is the file size in bytes.
	FileSize *int64 `json:"file_size,omitempty"`
	// FileType is the MIME type of the attached file.
	FileType string `json:"file_type,omitempty"`
	// FileURL is the URL of the uploaded file.
	FileURL string `json:"file_url,omitempty"`
	// ResourceType is the attachment type (for example, "file", "image", or "website").
	ResourceType string `json:"resource_type,omitempty"`
	// UploadState is "pending" or "completed", when present.
	UploadState string `json:"upload_state,omitempty"`
	// Image is the preview image URL, if applicable.
	Image string `json:"image,omitempty"`
	// ImageWidth is the preview image width in pixels, if applicable.
	ImageWidth *int `json:"image_width,omitempty"`
	// ImageHeight is the preview image height in pixels, if applicable.
	ImageHeight *int `json:"image_height,omitempty"`
	// Title is the link title for website attachments, if applicable.
	Title string `json:"title,omitempty"`
	// URL is the target URL for website attachments, if applicable.
	URL string `json:"url,omitempty"`
	// SiteName is the site name for website attachments, if applicable.
	SiteName string `json:"site_name,omitempty"`
}

// UnmarshalJSON decodes a [CommentAttachment] while preserving unknown fields.
func (a *CommentAttachment) UnmarshalJSON(data []byte) error {
	type alias CommentAttachment
	return unmarshalWithUnknown(data, (*alias)(a), &a.ExtraFields)
}

// MarshalJSON encodes a while preserving any unknown JSON fields.
func (a CommentAttachment) MarshalJSON() ([]byte, error) {
	type alias CommentAttachment
	return marshalWithUnknown(alias(a), a.ExtraFields)
}

// Comment represents a task or project comment (NoteSyncView / ItemNoteSyncView
// / ProjectNoteSyncView).
type Comment struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the opaque base32 comment identifier.
	ID string `json:"id"`
	// ItemID is the associated task ID for task comments, if present.
	ItemID string `json:"item_id,omitempty"`
	// ProjectID is the associated project ID for project comments, if present.
	ProjectID string `json:"project_id,omitempty"`
	// Content is the Markdown comment text.
	Content string `json:"content,omitempty"`
	// PostedAt is the RFC 3339 creation timestamp.
	PostedAt string `json:"posted_at,omitempty"`
	// PostedUID is the user ID that posted the comment.
	PostedUID string `json:"posted_uid,omitempty"`
	// IsDeleted reports whether the comment has been deleted.
	IsDeleted bool `json:"is_deleted"`
	// FileAttachment holds attachment metadata when a file or link is attached.
	FileAttachment *CommentAttachment `json:"file_attachment,omitempty"`
	// Reactions maps emoji keys to slices of user IDs that reacted.
	Reactions map[string][]string `json:"reactions,omitempty"`
	// UIDsToNotify lists user IDs notified when the comment was posted.
	UIDsToNotify []string `json:"uids_to_notify,omitempty"`
	// Attribution maps event types to actor/principal attribution entries.
	Attribution map[string]AttributionEntry `json:"attribution,omitempty"`
}

// UnmarshalJSON decodes a [Comment] while preserving unknown JSON fields.
func (c *Comment) UnmarshalJSON(data []byte) error {
	type alias Comment
	return unmarshalWithUnknown(data, (*alias)(c), &c.ExtraFields)
}

// MarshalJSON encodes c while preserving any unknown JSON fields.
func (c Comment) MarshalJSON() ([]byte, error) {
	type alias Comment
	return marshalWithUnknown(alias(c), c.ExtraFields)
}

// CommentListOptions configures [CommentsService.List] and
// [CommentsService.All]. Set either ProjectID or TaskID.
type CommentListOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// ProjectID lists comments on a project.
	ProjectID string
	// TaskID lists comments on a task.
	TaskID string
	// PublicKey is an optional public sharing key.
	PublicKey string
}

// toQuery encodes o into URL query parameters.
func (o CommentListOptions) toQuery() url.Values {
	q := url.Values{}
	o.applyQuery(q)
	if o.ProjectID != "" {
		q.Set("project_id", o.ProjectID)
	}
	if o.TaskID != "" {
		q.Set("task_id", o.TaskID)
	}
	if o.PublicKey != "" {
		q.Set("public_key", o.PublicKey)
	}
	return q
}

// CommentCreate is the request body for [CommentsService.Create].
type CommentCreate struct {
	// Content is the comment text (required).
	Content string `json:"content"`
	// TaskID attaches the comment to a task.
	TaskID string `json:"task_id,omitempty"`
	// ProjectID attaches the comment to a project.
	ProjectID string `json:"project_id,omitempty"`
	// Attachment is an optional uploaded file or link attachment.
	Attachment *CommentAttachment `json:"attachment,omitempty"`
	// UIDsToNotify lists collaborator user IDs to notify about this comment.
	UIDsToNotify []int64 `json:"uids_to_notify,omitempty"`
}

// CommentUpdate is the request body for [CommentsService.Update].
type CommentUpdate struct {
	// Content is the updated comment text.
	Content Optional[string] `json:"content,omitzero"`
}

// CommentReaction is the request body for [CommentsService.AddReaction] and
// [CommentsService.RemoveReaction].
type CommentReaction struct {
	// Reaction is the emoji reaction string (required).
	Reaction string `json:"reaction"`
}

// List returns a single page of comments for a task or project
// (GET /api/v1/comments).
func (s *CommentsService) List(ctx context.Context, opts CommentListOptions) (Page[Comment], *Response, error) {
	var page Page[Comment]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "comments"},
		query:        opts.toQuery(),
	}, &page)
	return page, resp, err
}

// All iterates over every comment matching opts across all pages.
func (s *CommentsService) All(ctx context.Context, opts CommentListOptions) iter.Seq2[Comment, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, lo ListOptions) (Page[Comment], error) {
		cur := opts
		cur.ListOptions = lo
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// Create posts a new comment on a task or project (POST /api/v1/comments).
//
// Notification warning: creating a comment may notify collaborators on shared
// projects. This write operation never retries automatically after failure.
func (s *CommentsService) Create(ctx context.Context, params CommentCreate) (Comment, *Response, error) {
	if strings.TrimSpace(params.Content) == "" {
		return Comment{}, nil, errors.New("todoist: comment content is required")
	}
	var out Comment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "comments"},
		body:         params,
	}, &out)
	return out, resp, err
}

// Get retrieves a comment by ID (GET /api/v1/comments/{comment_id}).
func (s *CommentsService) Get(ctx context.Context, commentID string) (Comment, *Response, error) {
	if err := validatePathSegment(commentID); err != nil {
		return Comment{}, nil, err
	}
	var out Comment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "comments", commentID},
	}, &out)
	return out, resp, err
}

// Update modifies a comment (POST /api/v1/comments/{comment_id}). Todoist may
// return null if no update was needed; in that case the returned pointer is
// nil. Never retries automatically.
func (s *CommentsService) Update(ctx context.Context, commentID string, params CommentUpdate) (*Comment, *Response, error) {
	if err := validatePathSegment(commentID); err != nil {
		return nil, nil, err
	}
	var out *Comment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "comments", commentID},
		body:         params,
	}, &out)
	return out, resp, err
}

// Delete permanently deletes a comment (DELETE /api/v1/comments/{comment_id}).
//
// Destructive operation: permanently deletes data and never retries
// automatically after failure.
func (s *CommentsService) Delete(ctx context.Context, commentID string) (*Response, error) {
	if err := validatePathSegment(commentID); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "comments", commentID},
	}, nil)
}

// AddReaction adds an emoji reaction to a comment
// (POST /api/v1/comments/{comment_id}/reactions). Never retries automatically.
func (s *CommentsService) AddReaction(ctx context.Context, commentID string, params CommentReaction) (Comment, *Response, error) {
	if err := validatePathSegment(commentID); err != nil {
		return Comment{}, nil, err
	}
	if strings.TrimSpace(params.Reaction) == "" {
		return Comment{}, nil, errors.New("todoist: reaction is required")
	}
	var out Comment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "comments", commentID, "reactions"},
		body:         params,
	}, &out)
	return out, resp, err
}

// RemoveReaction removes an emoji reaction from a comment
// (POST /api/v1/comments/{comment_id}/reactions/remove). Never retries
// automatically.
func (s *CommentsService) RemoveReaction(ctx context.Context, commentID string, params CommentReaction) (*Response, error) {
	if err := validatePathSegment(commentID); err != nil {
		return nil, err
	}
	if strings.TrimSpace(params.Reaction) == "" {
		return nil, errors.New("todoist: reaction is required")
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "comments", commentID, "reactions", "remove"},
		body:         params,
	}, nil)
}
