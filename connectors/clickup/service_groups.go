package clickup

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// GroupsService provides operations for ClickUp Groups endpoints.
type GroupsService struct {
	// client is the parent ClickUp API client.
	client *Client
}

// GroupsCreateRequest represents a ClickUp API Groups object.
type GroupsCreateRequest struct {
	// Name is the name field.
	Name string `json:"name,omitempty"`
	// Handle is the handle field.
	Handle *string `json:"handle,omitempty"`
	// Members is the members field.
	Members []int64 `json:"members,omitempty"`
}

// GroupsUpdateRequest represents a ClickUp API Groups object.
type GroupsUpdateRequest struct {
	// Name is the name field.
	Name *string `json:"name,omitempty"`
	// Handle is the handle field.
	Handle *string `json:"handle,omitempty"`
	// Members is the members field.
	Members TasksUpdateRequestAssignees `json:"members,omitzero"`
}

// Create calls POST /v2/team/{team_id}/group (Create Group).
// ClickUp v2 refers to Workspaces as teams in the URL path.
func (s *GroupsService) Create(ctx context.Context, workspaceID string, req GroupsCreateRequest) (UserGroup, *Response, error) {
	var out UserGroup
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("team", workspaceID, "group"),
		body:         req,
	}, &out)
	return out, resp, err
}

// Update calls PUT /v2/group/{group_id} (Update Group).
func (s *GroupsService) Update(ctx context.Context, groupID string, req GroupsUpdateRequest) (UserGroup, *Response, error) {
	var out UserGroup
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: v2Path("group", groupID),
		body:         req,
	}, &out)
	return out, resp, err
}

// Delete calls DELETE /v2/group/{group_id} (Delete Group).
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *GroupsService) Delete(ctx context.Context, groupID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v2Path("group", groupID),
	}, nil)
}

// GroupsListOptions holds optional query parameters for [GroupsService.List].
type GroupsListOptions struct {
	// TeamID sets the team_id query parameter.
	TeamID *float64
	// GroupIDs sets the group_ids query parameter values.
	GroupIDs []string
}

// toQuery encodes o into URL query values.
func (o *GroupsListOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.TeamID != nil {
		q.Set("team_id", strconv.FormatFloat(*o.TeamID, 'f', -1, 64))
	}
	for _, v := range o.GroupIDs {
		q.Add("group_ids", v)
	}
	return q
}

// List calls GET /v2/group (Get Groups).
func (s *GroupsService) List(ctx context.Context, opts *GroupsListOptions) (UserGroupsListResponse, *Response, error) {
	q := opts.toQuery()
	var out UserGroupsListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("group"),
		query:        q,
	}, &out)
	return out, resp, err
}
