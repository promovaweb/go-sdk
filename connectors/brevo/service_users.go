package brevo

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// UsersService provides operations for Brevo organization users and invitations.
type UsersService struct {
	// client is the parent Brevo API client.
	client *Client
}

// UsersListCustomRolesOptions holds optional query parameters for [UsersService.ListCustomRoles].
type UsersListCustomRolesOptions struct {
	// Page sets the "page" query parameter.
	Page *int64
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Search sets the "search" query parameter.
	Search string
}

// toQuery encodes o into URL query values.
func (o *UsersListCustomRolesOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.Page != nil {
		q.Set("page", strconv.FormatInt(*o.Page, 10))
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if strings.TrimSpace(o.Search) != "" {
		q.Set("search", o.Search)
	}
	return q
}

// ListInvited executes GET /organization/invited/users: Get the list of all your users.
func (s *UsersService) ListInvited(ctx context.Context) (UsersListInvitedResult, *Response, error) {
	var zero UsersListInvitedResult
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"organization", "invited", "users"},
	}
	var out UsersListInvitedResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListCustomRoles executes GET /organization/roles: Get custom roles.
func (s *UsersService) ListCustomRoles(ctx context.Context, opts *UsersListCustomRolesOptions) (UsersListCustomRolesResult, *Response, error) {
	var zero UsersListCustomRolesResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"organization", "roles"},
		query:        q,
	}
	var out UsersListCustomRolesResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// CreateCustomRole executes POST /organization/roles: Create a custom role.
func (s *UsersService) CreateCustomRole(ctx context.Context, req CustomRoleParams) (StringIDResult, *Response, error) {
	var zero StringIDResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"organization", "roles"},
		body:         req,
	}
	var out StringIDResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// GetCustomRole executes GET /organization/roles/{roleId}: Get a custom role.
func (s *UsersService) GetCustomRole(ctx context.Context, roleID string) (UsersGetCustomRoleResult, *Response, error) {
	var zero UsersGetCustomRoleResult
	if roleID == "" {
		return zero, nil, errors.New("brevo: roleId must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"organization", "roles", roleID},
	}
	var out UsersGetCustomRoleResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UpdateCustomRole executes PUT /organization/roles/{roleId}: Update a custom role.
func (s *UsersService) UpdateCustomRole(ctx context.Context, roleID string, req CustomRoleParams) (*Response, error) {
	if roleID == "" {
		return nil, errors.New("brevo: roleId must not be empty")
	}
	for _, priv := range req.Privileges {
		if priv.Permissions == nil {
			return nil, errors.New("brevo: role privilege permissions must not be nil; pass an empty slice to clear feature permissions")
		}
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"organization", "roles", roleID},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// DeleteCustomRole executes DELETE /organization/roles/{roleId}: Delete a custom role.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *UsersService) DeleteCustomRole(ctx context.Context, roleID string) (*Response, error) {
	if roleID == "" {
		return nil, errors.New("brevo: roleId must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"organization", "roles", roleID},
	}
	return s.client.do(ctx, ro, nil)
}

// RevokePermission executes PUT /organization/user/invitation/revoke/{email}: Revoke user permission.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *UsersService) RevokePermission(ctx context.Context, email string) (UsersRevokePermissionResult, *Response, error) {
	var zero UsersRevokePermissionResult
	if email == "" {
		return zero, nil, errors.New("brevo: email must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"organization", "user", "invitation", "revoke", email},
	}
	var out UsersRevokePermissionResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// SendInvitation executes POST /organization/user/invitation/send: Send invitation to user.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *UsersService) SendInvitation(ctx context.Context, req InviteUserParams) (UsersSendInvitationResult, *Response, error) {
	var zero UsersSendInvitationResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"organization", "user", "invitation", "send"},
		body:         req,
	}
	var out UsersSendInvitationResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ResendOrCancelInvitation executes PUT /organization/user/invitation/{action}/{email}: Resend / Cancel invitation.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *UsersService) ResendOrCancelInvitation(ctx context.Context, action string, email string) (UsersRevokePermissionResult, *Response, error) {
	var zero UsersRevokePermissionResult
	if action == "" {
		return zero, nil, errors.New("brevo: action must not be empty")
	}
	if email == "" {
		return zero, nil, errors.New("brevo: email must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"organization", "user", "invitation", action, email},
	}
	var out UsersRevokePermissionResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UpdatePermission executes POST /organization/user/update/permissions: Update permission for a user.
func (s *UsersService) UpdatePermission(ctx context.Context, req InviteUserParams) (UsersUpdatePermissionResult, *Response, error) {
	var zero UsersUpdatePermissionResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"organization", "user", "update", "permissions"},
		body:         req,
	}
	var out UsersUpdatePermissionResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// GetPermissions executes GET /organization/user/{email}/permissions: Check user permission.
func (s *UsersService) GetPermissions(ctx context.Context, email string) (UsersGetPermissionsResult, *Response, error) {
	var zero UsersGetPermissionsResult
	if email == "" {
		return zero, nil, errors.New("brevo: email must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"organization", "user", email, "permissions"},
	}
	var out UsersGetPermissionsResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}
