package clickup

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// WorkspacesService provides operations for ClickUp Workspaces (called teams in the ClickUp v2 API).
type WorkspacesService struct {
	// client is the parent ClickUp API client.
	client *Client
}

// WorkspacesSeatsResponseMembers represents a ClickUp API Workspaces object.
type WorkspacesSeatsResponseMembers struct {
	// FilledMembersSeats is the filled_members_seats field.
	FilledMembersSeats FlexInt `json:"filled_members_seats,omitempty"`
	// TotalMemberSeats is the total_member_seats field.
	TotalMemberSeats FlexInt `json:"total_member_seats,omitempty"`
	// EmptyMemberSeats is the empty_member_seats field.
	EmptyMemberSeats FlexInt `json:"empty_member_seats,omitempty"`
}

// WorkspacesSeatsResponseGuests represents a ClickUp API Workspaces object.
type WorkspacesSeatsResponseGuests struct {
	// FilledGuestSeats is the filled_guest_seats field.
	FilledGuestSeats FlexInt `json:"filled_guest_seats,omitempty"`
	// TotalGuestSeats is the total_guest_seats field.
	TotalGuestSeats StringID `json:"total_guest_seats,omitempty"`
	// EmptyGuestSeats is the empty_guest_seats field.
	EmptyGuestSeats StringID `json:"empty_guest_seats,omitempty"`
}

// WorkspacesSeatsResponse represents a ClickUp API Workspaces object.
type WorkspacesSeatsResponse struct {
	// Members is the members field.
	Members WorkspacesSeatsResponseMembers `json:"members,omitzero"`
	// Guests is the guests field.
	Guests WorkspacesSeatsResponseGuests `json:"guests,omitzero"`
}

// WorkspacesPlanResponse represents a ClickUp API Workspaces object.
type WorkspacesPlanResponse struct {
	// PlanName is the plan_name field.
	PlanName string `json:"plan_name,omitempty"`
	// PlanID is the plan_id field.
	PlanID StringID `json:"plan_id,omitempty"`
}

// WorkspacesCustomTaskTypesResponseCustomItem represents a ClickUp API Workspaces object.
type WorkspacesCustomTaskTypesResponseCustomItem struct {
	// ID: Custom task type ID.
	ID StringID `json:"id,omitempty"`
	// Name: Custom task type name.
	Name string `json:"name,omitempty"`
	// NamePlural: Custom task type plural name.
	NamePlural string `json:"name_plural,omitempty"`
	// Description: Custom task type description.
	Description string `json:"description,omitempty"`
}

// WorkspacesCustomTaskTypesResponse represents a ClickUp API Workspaces object.
type WorkspacesCustomTaskTypesResponse struct {
	// CustomItems: Array of custom task types.
	CustomItems []WorkspacesCustomTaskTypesResponseCustomItem `json:"custom_items,omitempty"`
}

// List calls GET /v2/team (Get Authorized Workspaces).
func (s *WorkspacesService) List(ctx context.Context) (WorkspacesListResponse, *Response, error) {
	var out WorkspacesListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("team"),
	}, &out)
	return out, resp, err
}

// Seats calls GET /v2/team/{team_id}/seats (Get Workspace seats).
// ClickUp v2 refers to Workspaces as teams in the URL path.
func (s *WorkspacesService) Seats(ctx context.Context, workspaceID string) (WorkspacesSeatsResponse, *Response, error) {
	var out WorkspacesSeatsResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("team", workspaceID, "seats"),
	}, &out)
	return out, resp, err
}

// Plan calls GET /v2/team/{team_id}/plan (Get Workspace Plan).
// ClickUp v2 refers to Workspaces as teams in the URL path.
func (s *WorkspacesService) Plan(ctx context.Context, workspaceID string) (WorkspacesPlanResponse, *Response, error) {
	var out WorkspacesPlanResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("team", workspaceID, "plan"),
	}, &out)
	return out, resp, err
}

// SharedHierarchy calls GET /v2/team/{team_id}/shared (Shared Hierarchy).
// ClickUp v2 refers to Workspaces as teams in the URL path.
func (s *WorkspacesService) SharedHierarchy(ctx context.Context, workspaceID string) (SharedHierarchyResponse, *Response, error) {
	var out SharedHierarchyResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("team", workspaceID, "shared"),
	}, &out)
	return out, resp, err
}

// WorkspacesCustomRolesOptions holds optional query parameters for [WorkspacesService.CustomRoles].
type WorkspacesCustomRolesOptions struct {
	// IncludeMembers sets the include_members query parameter.
	IncludeMembers *bool
}

// toQuery encodes o into URL query values.
func (o *WorkspacesCustomRolesOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.IncludeMembers != nil {
		q.Set("include_members", strconv.FormatBool(*o.IncludeMembers))
	}
	return q
}

// CustomRoles calls GET /v2/team/{team_id}/customroles (Get Custom Roles).
// ClickUp v2 refers to Workspaces as teams in the URL path.
// Plan requirement: requires ClickUp Enterprise plan.
func (s *WorkspacesService) CustomRoles(ctx context.Context, workspaceID string, opts *WorkspacesCustomRolesOptions) (CustomRolesResponse, *Response, error) {
	q := opts.toQuery()
	var out CustomRolesResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("team", workspaceID, "customroles"),
		query:        q,
	}, &out)
	return out, resp, err
}

// CustomTaskTypes calls GET /v2/team/{team_id}/custom_item (Get Custom Task Types).
// ClickUp v2 refers to Workspaces as teams in the URL path.
func (s *WorkspacesService) CustomTaskTypes(ctx context.Context, workspaceID string) (WorkspacesCustomTaskTypesResponse, *Response, error) {
	var out WorkspacesCustomTaskTypesResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("team", workspaceID, "custom_item"),
	}, &out)
	return out, resp, err
}
