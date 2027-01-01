package clickup

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// PersonalPrioritiesService provides operations for ClickUp PersonalPriorities endpoints.
type PersonalPrioritiesService struct {
	// client is the parent ClickUp API client.
	client *Client
}

// PersonalPrioritiesListResponseDataItemLinks represents a ClickUp API PersonalPriorities object.
type PersonalPrioritiesListResponseDataItemLinks struct {
	// Task: A link to the task.
	Task string `json:"task,omitempty"`
}

// PersonalPrioritiesListResponseDataItem represents a ClickUp API PersonalPriorities object.
type PersonalPrioritiesListResponseDataItem struct {
	// TaskID: The ID of the task.
	TaskID StringID `json:"task_id,omitempty"`
	// Position: The position of the task in the Personal Priorities, starting at 0 for the top priority.
	Position FlexInt `json:"position,omitempty"`
	// Accessible: Whether the authenticated user can view the task. Tasks the user cannot view keep their position, but `added_at` and ...
	Accessible bool `json:"accessible,omitempty"`
	// AddedAt: When the task was added to the Personal Priorities, in milliseconds since epoch.
	AddedAt FlexInt `json:"added_at,omitempty"`
	// AddedBy: The ID of the user who added the task to the Personal Priorities.
	AddedBy string `json:"added_by,omitempty"`
	// Links: Links to related resources.
	Links PersonalPrioritiesListResponseDataItemLinks `json:"links,omitzero"`
}

// PersonalPrioritiesListResponse represents a ClickUp API PersonalPriorities object.
type PersonalPrioritiesListResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []PersonalPrioritiesListResponseDataItem `json:"data,omitempty"`
}

// PersonalPrioritiesPutRequest represents a ClickUp API PersonalPriorities object.
type PersonalPrioritiesPutRequest struct {
	// Position: Where to put the task, starting at 0 for the top. When the task is not in the Personal Priorities yet, omit it, or pa...
	Position *int64 `json:"position,omitempty"`
}

// PersonalPrioritiesMoveRequest represents a ClickUp API PersonalPriorities object.
type PersonalPrioritiesMoveRequest struct {
	// Position: The new position of the task, starting at 0 for the top. A position past the end moves the task to the bottom.
	Position int64 `json:"position,omitempty"`
}

// PersonalPrioritiesListOptions holds optional query parameters for [PersonalPrioritiesService.List].
type PersonalPrioritiesListOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}

// toQuery encodes o into URL query values.
func (o *PersonalPrioritiesListOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	return q
}

// List calls GET /api/v3/workspaces/{workspace_id}/users/{user_id}/personal_priorities (Retrieve Personal Priorities).
func (s *PersonalPrioritiesService) List(ctx context.Context, workspaceID string, userID string, opts *PersonalPrioritiesListOptions) (PersonalPrioritiesListResponse, *Response, error) {
	q := opts.toQuery()
	var out PersonalPrioritiesListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "users", userID, "personal_priorities"),
		query:        q,
	}, &out)
	return out, resp, err
}

// Put calls PUT /api/v3/workspaces/{workspace_id}/users/{user_id}/personal_priorities/{task_id} (Add task to Personal Priorities).
func (s *PersonalPrioritiesService) Put(ctx context.Context, workspaceID string, userID string, taskID string, req PersonalPrioritiesPutRequest) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: v3Path("workspaces", workspaceID, "users", userID, "personal_priorities", taskID),
		body:         req,
	}, nil)
}

// Move calls PATCH /api/v3/workspaces/{workspace_id}/users/{user_id}/personal_priorities/{task_id} (Move task in Personal Priorities).
func (s *PersonalPrioritiesService) Move(ctx context.Context, workspaceID string, userID string, taskID string, req PersonalPrioritiesMoveRequest) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: v3Path("workspaces", workspaceID, "users", userID, "personal_priorities", taskID),
		body:         req,
	}, nil)
}

// Remove calls DELETE /api/v3/workspaces/{workspace_id}/users/{user_id}/personal_priorities/{task_id} (Remove task from Personal Priorities).
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *PersonalPrioritiesService) Remove(ctx context.Context, workspaceID string, userID string, taskID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v3Path("workspaces", workspaceID, "users", userID, "personal_priorities", taskID),
	}, nil)
}
