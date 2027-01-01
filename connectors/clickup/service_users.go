package clickup

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// UsersService provides operations for ClickUp Users endpoints.
type UsersService struct {
	// client is the parent ClickUp API client.
	client *Client
}

// UsersInviteRequest represents a ClickUp API Users object.
type UsersInviteRequest struct {
	// Email is the email field.
	Email string `json:"email,omitempty"`
	// Admin is the admin field.
	Admin bool `json:"admin,omitempty"`
	// CustomRoleID is the custom_role_id field.
	CustomRoleID *int64 `json:"custom_role_id,omitempty"`
}

// UsersUpdateRequest represents a ClickUp API Users object.
type UsersUpdateRequest struct {
	// Username is the username field.
	Username string `json:"username,omitempty"`
	// Admin is the admin field.
	Admin bool `json:"admin,omitempty"`
	// CustomRoleID is the custom_role_id field.
	CustomRoleID int64 `json:"custom_role_id,omitempty"`
}

// Invite calls POST /v2/team/{team_id}/user (Invite User To Workspace).
// ClickUp v2 refers to Workspaces as teams in the URL path.
// Plan requirement: requires ClickUp Enterprise plan.
// Warning: sends an invitation to people; never retried automatically.
func (s *UsersService) Invite(ctx context.Context, workspaceID string, req UsersInviteRequest) (WorkspaceResponse, *Response, error) {
	var out WorkspaceResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("team", workspaceID, "user"),
		body:         req,
	}, &out)
	return out, resp, err
}

// UsersGetOptions holds optional query parameters for [UsersService.Get].
type UsersGetOptions struct {
	// IncludeShared sets the include_shared query parameter.
	IncludeShared *bool
}

// toQuery encodes o into URL query values.
func (o *UsersGetOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.IncludeShared != nil {
		q.Set("include_shared", strconv.FormatBool(*o.IncludeShared))
	}
	return q
}

// Get calls GET /v2/team/{team_id}/user/{user_id} (Get User).
// ClickUp v2 refers to Workspaces as teams in the URL path.
// Plan requirement: requires ClickUp Enterprise plan.
func (s *UsersService) Get(ctx context.Context, workspaceID string, userID string, opts *UsersGetOptions) (MemberResponse, *Response, error) {
	q := opts.toQuery()
	var out MemberResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("team", workspaceID, "user", userID),
		query:        q,
	}, &out)
	return out, resp, err
}

// Update calls PUT /v2/team/{team_id}/user/{user_id} (Edit User On Workspace).
// ClickUp v2 refers to Workspaces as teams in the URL path.
// Plan requirement: requires ClickUp Enterprise plan.
// Warning: modifies access permissions; never retried automatically.
func (s *UsersService) Update(ctx context.Context, workspaceID string, userID string, req UsersUpdateRequest) (MemberResponse, *Response, error) {
	var out MemberResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: v2Path("team", workspaceID, "user", userID),
		body:         req,
	}, &out)
	return out, resp, err
}

// Remove calls DELETE /v2/team/{team_id}/user/{user_id} (Remove User From Workspace).
// ClickUp v2 refers to Workspaces as teams in the URL path.
// Plan requirement: requires ClickUp Enterprise plan.
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *UsersService) Remove(ctx context.Context, workspaceID string, userID string) (WorkspaceResponse, *Response, error) {
	var out WorkspaceResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v2Path("team", workspaceID, "user", userID),
	}, &out)
	return out, resp, err
}
