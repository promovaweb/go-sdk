package clickup

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// CommentsService provides operations for ClickUp Comments endpoints.
type CommentsService struct {
	// client is the parent ClickUp API client.
	client *Client
}

// CommentsCreateTaskCommentRequest represents a ClickUp API Comments object.
type CommentsCreateTaskCommentRequest struct {
	// CommentText: The plain-text content of the comment. Provide either `comment_text` or `comment_markdown`, not both.
	CommentText *string `json:"comment_text,omitempty"`
	// CommentMarkdown: The Markdown content of the comment, converted to rich text formatting (bold, italics, lists, links, code). Provide e...
	CommentMarkdown *string `json:"comment_markdown,omitempty"`
	// Assignee is the assignee field.
	Assignee *int64 `json:"assignee,omitempty"`
	// GroupAssignee is the group_assignee field.
	GroupAssignee *string `json:"group_assignee,omitempty"`
	// NotifyAll: If `notify_all` is true, the creator of the comment will also be notified. Other assignees and watchers on the task a...
	NotifyAll bool `json:"notify_all,omitempty"`
}

// CommentsCreateChatViewCommentRequest represents a ClickUp API Comments object.
type CommentsCreateChatViewCommentRequest struct {
	// CommentText is the comment_text field.
	CommentText string `json:"comment_text,omitempty"`
	// NotifyAll: If `notify_all` is true, the creator of the comment will also be notified. Other assignees and watchers on the view a...
	NotifyAll bool `json:"notify_all,omitempty"`
}

// CommentsCreateListCommentRequest represents a ClickUp API Comments object.
type CommentsCreateListCommentRequest struct {
	// CommentText is the comment_text field.
	CommentText string `json:"comment_text,omitempty"`
	// Assignee is the assignee field.
	Assignee int64 `json:"assignee,omitempty"`
	// NotifyAll: If `notify_all` is true, the creator of the comment will also be notified. Other assignees and watchers on the List a...
	NotifyAll bool `json:"notify_all,omitempty"`
}

// CommentsUpdateRequest represents a ClickUp API Comments object.
type CommentsUpdateRequest struct {
	// CommentText is the comment_text field.
	CommentText string `json:"comment_text,omitempty"`
	// Assignee is the assignee field.
	Assignee int64 `json:"assignee,omitempty"`
	// GroupAssignee is the group_assignee field.
	GroupAssignee *int64 `json:"group_assignee,omitempty"`
	// Resolved is the resolved field.
	Resolved bool `json:"resolved,omitempty"`
}

// CommentsListTaskCommentsOptions holds optional query parameters for [CommentsService.ListTaskComments].
type CommentsListTaskCommentsOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
	// Start sets the start query parameter.
	Start *int64
	// StartID sets the start_id query parameter.
	StartID string
}

// toQuery validates and encodes o into URL query values.
func (o *CommentsListTaskCommentsOptions) toQuery() (url.Values, error) {
	if o == nil {
		return nil, nil
	}
	q := url.Values{}
	if err := o.applyQuery(q); err != nil {
		return nil, err
	}
	if o.Start != nil {
		q.Set("start", strconv.FormatInt(*o.Start, 10))
	}
	if o.StartID != "" {
		q.Set("start_id", o.StartID)
	}
	return q, nil
}

// ListTaskComments calls GET /v2/task/{task_id}/comment (Get Task Comments).
func (s *CommentsService) ListTaskComments(ctx context.Context, taskID string, opts *CommentsListTaskCommentsOptions) (CommentsResponse, *Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		var zero CommentsResponse
		return zero, nil, err
	}
	var out CommentsResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("task", taskID, "comment"),
		query:        q,
	}, &out)
	return out, resp, err
}

// CommentsCreateTaskCommentOptions holds optional query parameters for [CommentsService.CreateTaskComment].
type CommentsCreateTaskCommentOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}

// toQuery validates and encodes o into URL query values.
func (o *CommentsCreateTaskCommentOptions) toQuery() (url.Values, error) {
	if o == nil {
		return nil, nil
	}
	q := url.Values{}
	if err := o.applyQuery(q); err != nil {
		return nil, err
	}
	return q, nil
}

// CreateTaskComment calls POST /v2/task/{task_id}/comment (Create Task Comment).
// Warning: sends a message or notification to people; never retried automatically.
func (s *CommentsService) CreateTaskComment(ctx context.Context, taskID string, req CommentsCreateTaskCommentRequest, opts *CommentsCreateTaskCommentOptions) (CreateCommentResponse, *Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		var zero CreateCommentResponse
		return zero, nil, err
	}
	var out CreateCommentResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("task", taskID, "comment"),
		query:        q,
		body:         req,
	}, &out)
	return out, resp, err
}

// CommentsListChatViewCommentsOptions holds optional query parameters for [CommentsService.ListChatViewComments].
type CommentsListChatViewCommentsOptions struct {
	// Start sets the start query parameter.
	Start *int64
	// StartID sets the start_id query parameter.
	StartID string
}

// toQuery encodes o into URL query values.
func (o *CommentsListChatViewCommentsOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Start != nil {
		q.Set("start", strconv.FormatInt(*o.Start, 10))
	}
	if o.StartID != "" {
		q.Set("start_id", o.StartID)
	}
	return q
}

// ListChatViewComments calls GET /v2/view/{view_id}/comment (Get Chat View Comments).
func (s *CommentsService) ListChatViewComments(ctx context.Context, viewID string, opts *CommentsListChatViewCommentsOptions) (CommentsResponse, *Response, error) {
	q := opts.toQuery()
	var out CommentsResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("view", viewID, "comment"),
		query:        q,
	}, &out)
	return out, resp, err
}

// CreateChatViewComment calls POST /v2/view/{view_id}/comment (Create Chat View Comment).
// Warning: sends a message or notification to people; never retried automatically.
func (s *CommentsService) CreateChatViewComment(ctx context.Context, viewID string, req CommentsCreateChatViewCommentRequest) (CreateCommentResponse, *Response, error) {
	var out CreateCommentResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("view", viewID, "comment"),
		body:         req,
	}, &out)
	return out, resp, err
}

// CommentsListListCommentsOptions holds optional query parameters for [CommentsService.ListListComments].
type CommentsListListCommentsOptions struct {
	// Start sets the start query parameter.
	Start *int64
	// StartID sets the start_id query parameter.
	StartID string
}

// toQuery encodes o into URL query values.
func (o *CommentsListListCommentsOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Start != nil {
		q.Set("start", strconv.FormatInt(*o.Start, 10))
	}
	if o.StartID != "" {
		q.Set("start_id", o.StartID)
	}
	return q
}

// ListListComments calls GET /v2/list/{list_id}/comment (Get List Comments).
func (s *CommentsService) ListListComments(ctx context.Context, listID string, opts *CommentsListListCommentsOptions) (CommentsResponse, *Response, error) {
	q := opts.toQuery()
	var out CommentsResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("list", listID, "comment"),
		query:        q,
	}, &out)
	return out, resp, err
}

// CreateListComment calls POST /v2/list/{list_id}/comment (Create List Comment).
// Warning: sends a message or notification to people; never retried automatically.
func (s *CommentsService) CreateListComment(ctx context.Context, listID string, req CommentsCreateListCommentRequest) (CreateCommentResponse, *Response, error) {
	var out CreateCommentResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("list", listID, "comment"),
		body:         req,
	}, &out)
	return out, resp, err
}

// Update calls PUT /v2/comment/{comment_id} (Update Comment).
func (s *CommentsService) Update(ctx context.Context, commentID string, req CommentsUpdateRequest) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: v2Path("comment", commentID),
		body:         req,
	}, nil)
}

// Delete calls DELETE /v2/comment/{comment_id} (Delete Comment).
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *CommentsService) Delete(ctx context.Context, commentID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v2Path("comment", commentID),
	}, nil)
}

// ListReplies calls GET /v2/comment/{comment_id}/reply (Get Threaded Comments).
func (s *CommentsService) ListReplies(ctx context.Context, commentID string) (CommentsResponse, *Response, error) {
	var out CommentsResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("comment", commentID, "reply"),
	}, &out)
	return out, resp, err
}

// CreateReply calls POST /v2/comment/{comment_id}/reply (Create Threaded Comment).
// Warning: sends a message or notification to people; never retried automatically.
func (s *CommentsService) CreateReply(ctx context.Context, commentID string, req CreateCommentRequest) (CreateCommentResponse, *Response, error) {
	var out CreateCommentResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("comment", commentID, "reply"),
		body:         req,
	}, &out)
	return out, resp, err
}
