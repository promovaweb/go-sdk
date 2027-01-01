package clickup

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// GuestsService provides operations for ClickUp Guests endpoints.
type GuestsService struct {
	// client is the parent ClickUp API client.
	client *Client
}

// GuestsInviteRequest represents a ClickUp API Guests object.
type GuestsInviteRequest struct {
	// Email is the email field.
	Email string `json:"email,omitempty"`
	// CanEditTags is the can_edit_tags field.
	CanEditTags *bool `json:"can_edit_tags,omitempty"`
	// CanSeeTimeSpent is the can_see_time_spent field.
	CanSeeTimeSpent *bool `json:"can_see_time_spent,omitempty"`
	// CanSeeTimeEstimated is the can_see_time_estimated field.
	CanSeeTimeEstimated *bool `json:"can_see_time_estimated,omitempty"`
	// CanCreateViews is the can_create_views field.
	CanCreateViews *bool `json:"can_create_views,omitempty"`
	// CanSeePointsEstimated is the can_see_points_estimated field.
	CanSeePointsEstimated *bool `json:"can_see_points_estimated,omitempty"`
	// CustomRoleID is the custom_role_id field.
	CustomRoleID *int64 `json:"custom_role_id,omitempty"`
}

// GuestsUpdateRequest represents a ClickUp API Guests object.
type GuestsUpdateRequest struct {
	// CanSeePointsEstimated is the can_see_points_estimated field.
	CanSeePointsEstimated *bool `json:"can_see_points_estimated,omitempty"`
	// CanEditTags is the can_edit_tags field.
	CanEditTags *bool `json:"can_edit_tags,omitempty"`
	// CanSeeTimeSpent is the can_see_time_spent field.
	CanSeeTimeSpent *bool `json:"can_see_time_spent,omitempty"`
	// CanSeeTimeEstimated is the can_see_time_estimated field.
	CanSeeTimeEstimated *bool `json:"can_see_time_estimated,omitempty"`
	// CanCreateViews is the can_create_views field.
	CanCreateViews *bool `json:"can_create_views,omitempty"`
	// CustomRoleID is the custom_role_id field.
	CustomRoleID *int64 `json:"custom_role_id,omitempty"`
}

// GuestsAddToTaskRequest represents a ClickUp API Guests object.
type GuestsAddToTaskRequest struct {
	// PermissionLevel: Can be `read` (view only), `comment`, `edit`, or `create` (full).
	PermissionLevel string `json:"permission_level,omitempty"`
}

// Invite calls POST /v2/team/{team_id}/guest (Invite Guest To Workspace).
// ClickUp v2 refers to Workspaces as teams in the URL path.
// Plan requirement: requires ClickUp Enterprise plan.
// Warning: sends an invitation to people; never retried automatically.
func (s *GuestsService) Invite(ctx context.Context, workspaceID string, req GuestsInviteRequest) (WorkspaceResponse, *Response, error) {
	var out WorkspaceResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("team", workspaceID, "guest"),
		body:         req,
	}, &out)
	return out, resp, err
}

// Get calls GET /v2/team/{team_id}/guest/{guest_id} (Get Guest).
// ClickUp v2 refers to Workspaces as teams in the URL path.
// Plan requirement: requires ClickUp Enterprise plan.
func (s *GuestsService) Get(ctx context.Context, workspaceID string, guestID string) (GuestResponse, *Response, error) {
	var out GuestResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("team", workspaceID, "guest", guestID),
	}, &out)
	return out, resp, err
}

// Update calls PUT /v2/team/{team_id}/guest/{guest_id} (Edit Guest On Workspace).
// ClickUp v2 refers to Workspaces as teams in the URL path.
// Plan requirement: requires ClickUp Enterprise plan.
// Warning: modifies access permissions; never retried automatically.
func (s *GuestsService) Update(ctx context.Context, workspaceID string, guestID string, req GuestsUpdateRequest) (GuestResponse, *Response, error) {
	var out GuestResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: v2Path("team", workspaceID, "guest", guestID),
		body:         req,
	}, &out)
	return out, resp, err
}

// Remove calls DELETE /v2/team/{team_id}/guest/{guest_id} (Remove Guest From Workspace).
// ClickUp v2 refers to Workspaces as teams in the URL path.
// Plan requirement: requires ClickUp Enterprise plan.
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *GuestsService) Remove(ctx context.Context, workspaceID string, guestID string) (WorkspaceResponse, *Response, error) {
	var out WorkspaceResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v2Path("team", workspaceID, "guest", guestID),
	}, &out)
	return out, resp, err
}

// GuestsAddToTaskOptions holds optional query parameters for [GuestsService.AddToTask].
type GuestsAddToTaskOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
	// IncludeShared sets the include_shared query parameter.
	IncludeShared *bool
}

// toQuery validates and encodes o into URL query values.
func (o *GuestsAddToTaskOptions) toQuery() (url.Values, error) {
	if o == nil {
		return nil, nil
	}
	q := url.Values{}
	if err := o.applyQuery(q); err != nil {
		return nil, err
	}
	if o.IncludeShared != nil {
		q.Set("include_shared", strconv.FormatBool(*o.IncludeShared))
	}
	return q, nil
}

// AddToTask calls POST /v2/task/{task_id}/guest/{guest_id} (Add Guest To Task).
// Warning: modifies access permissions; never retried automatically.
func (s *GuestsService) AddToTask(ctx context.Context, taskID string, guestID string, req GuestsAddToTaskRequest, opts *GuestsAddToTaskOptions) (GuestResponse, *Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		var zero GuestResponse
		return zero, nil, err
	}
	var out GuestResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("task", taskID, "guest", guestID),
		query:        q,
		body:         req,
	}, &out)
	return out, resp, err
}

// GuestsRemoveFromTaskOptions holds optional query parameters for [GuestsService.RemoveFromTask].
type GuestsRemoveFromTaskOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
	// IncludeShared sets the include_shared query parameter.
	IncludeShared *bool
}

// toQuery validates and encodes o into URL query values.
func (o *GuestsRemoveFromTaskOptions) toQuery() (url.Values, error) {
	if o == nil {
		return nil, nil
	}
	q := url.Values{}
	if err := o.applyQuery(q); err != nil {
		return nil, err
	}
	if o.IncludeShared != nil {
		q.Set("include_shared", strconv.FormatBool(*o.IncludeShared))
	}
	return q, nil
}

// RemoveFromTask calls DELETE /v2/task/{task_id}/guest/{guest_id} (Remove Guest From Task).
// Warning: destructive operation that deletes or merges data; never retried automatically.
// Warning: modifies access permissions; never retried automatically.
func (s *GuestsService) RemoveFromTask(ctx context.Context, taskID string, guestID string, opts *GuestsRemoveFromTaskOptions) (GuestResponse, *Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		var zero GuestResponse
		return zero, nil, err
	}
	var out GuestResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v2Path("task", taskID, "guest", guestID),
		query:        q,
	}, &out)
	return out, resp, err
}

// GuestsAddToListOptions holds optional query parameters for [GuestsService.AddToList].
type GuestsAddToListOptions struct {
	// IncludeShared sets the include_shared query parameter.
	IncludeShared *bool
}

// toQuery encodes o into URL query values.
func (o *GuestsAddToListOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.IncludeShared != nil {
		q.Set("include_shared", strconv.FormatBool(*o.IncludeShared))
	}
	return q
}

// AddToList calls POST /v2/list/{list_id}/guest/{guest_id} (Add Guest To List).
// Warning: modifies access permissions; never retried automatically.
func (s *GuestsService) AddToList(ctx context.Context, listID string, guestID string, req GuestsAddToTaskRequest, opts *GuestsAddToListOptions) (GuestResponse, *Response, error) {
	q := opts.toQuery()
	var out GuestResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("list", listID, "guest", guestID),
		query:        q,
		body:         req,
	}, &out)
	return out, resp, err
}

// GuestsRemoveFromListOptions holds optional query parameters for [GuestsService.RemoveFromList].
type GuestsRemoveFromListOptions struct {
	// IncludeShared sets the include_shared query parameter.
	IncludeShared *bool
}

// toQuery encodes o into URL query values.
func (o *GuestsRemoveFromListOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.IncludeShared != nil {
		q.Set("include_shared", strconv.FormatBool(*o.IncludeShared))
	}
	return q
}

// RemoveFromList calls DELETE /v2/list/{list_id}/guest/{guest_id} (Remove Guest From List).
// Warning: destructive operation that deletes or merges data; never retried automatically.
// Warning: modifies access permissions; never retried automatically.
func (s *GuestsService) RemoveFromList(ctx context.Context, listID string, guestID string, opts *GuestsRemoveFromListOptions) (GuestResponse, *Response, error) {
	q := opts.toQuery()
	var out GuestResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v2Path("list", listID, "guest", guestID),
		query:        q,
	}, &out)
	return out, resp, err
}

// GuestsAddToFolderOptions holds optional query parameters for [GuestsService.AddToFolder].
type GuestsAddToFolderOptions struct {
	// IncludeShared sets the include_shared query parameter.
	IncludeShared *bool
}

// toQuery encodes o into URL query values.
func (o *GuestsAddToFolderOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.IncludeShared != nil {
		q.Set("include_shared", strconv.FormatBool(*o.IncludeShared))
	}
	return q
}

// AddToFolder calls POST /v2/folder/{folder_id}/guest/{guest_id} (Add Guest To Folder).
// Warning: modifies access permissions; never retried automatically.
func (s *GuestsService) AddToFolder(ctx context.Context, folderID string, guestID string, req GuestsAddToTaskRequest, opts *GuestsAddToFolderOptions) (GuestResponse, *Response, error) {
	q := opts.toQuery()
	var out GuestResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("folder", folderID, "guest", guestID),
		query:        q,
		body:         req,
	}, &out)
	return out, resp, err
}

// GuestsRemoveFromFolderOptions holds optional query parameters for [GuestsService.RemoveFromFolder].
type GuestsRemoveFromFolderOptions struct {
	// IncludeShared sets the include_shared query parameter.
	IncludeShared *bool
}

// toQuery encodes o into URL query values.
func (o *GuestsRemoveFromFolderOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.IncludeShared != nil {
		q.Set("include_shared", strconv.FormatBool(*o.IncludeShared))
	}
	return q
}

// RemoveFromFolder calls DELETE /v2/folder/{folder_id}/guest/{guest_id} (Remove Guest From Folder).
// Warning: destructive operation that deletes or merges data; never retried automatically.
// Warning: modifies access permissions; never retried automatically.
func (s *GuestsService) RemoveFromFolder(ctx context.Context, folderID string, guestID string, opts *GuestsRemoveFromFolderOptions) (GuestResponse, *Response, error) {
	q := opts.toQuery()
	var out GuestResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v2Path("folder", folderID, "guest", guestID),
		query:        q,
	}, &out)
	return out, resp, err
}
