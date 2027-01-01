package brevo

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// MasterAccountService provides operations for Brevo Master Account sub-accounts, groups, SSO tokens, and permissions.
type MasterAccountService struct {
	// client is the parent Brevo API client.
	client *Client
}

// CorporateListInvitedUsersOptions holds optional query parameters for [MasterAccountService.ListInvitedUsers].
type CorporateListInvitedUsersOptions struct {
	// Type sets the "type" query parameter.
	Type string
	// Offset sets the "offset" query parameter.
	Offset *int64
	// Limit sets the "limit" query parameter.
	Limit *int64
}

// toQuery encodes o into URL query values.
func (o *CorporateListInvitedUsersOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.Type) != "" {
		q.Set("type", o.Type)
	}
	if o.Offset != nil {
		q.Set("offset", strconv.FormatInt(*o.Offset, 10))
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	return q
}

// CorporateListSubAccountsOptions holds optional query parameters for [MasterAccountService.ListSubAccounts].
type CorporateListSubAccountsOptions struct {
	// Offset sets the "offset" query parameter.
	Offset *int64
	// Limit sets the "limit" query parameter.
	Limit *int64
}

// toQuery encodes o into URL query values.
func (o *CorporateListSubAccountsOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.Offset != nil {
		q.Set("offset", strconv.FormatInt(*o.Offset, 10))
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	return q
}

// CreateGroup executes POST /corporate/group: Create a new group of sub-accounts.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) CreateGroup(ctx context.Context, req CreateCorporateGroupParams) (StringIDResult, *Response, error) {
	var zero StringIDResult
	ro := requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"corporate", "group"},
		body:          req,
		usePartnerKey: true,
	}
	var out StringIDResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UnlinkGroupSubAccounts executes PUT /corporate/group/unlink/{groupId}/subAccounts: Delete sub-account from group.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) UnlinkGroupSubAccounts(ctx context.Context, groupID string, req CorporateUnlinkGroupSubAccountsParams) (*Response, error) {
	if groupID == "" {
		return nil, errors.New("brevo: groupId must not be empty")
	}
	if req.SubAccountIDs == nil {
		return nil, errors.New("brevo: subAccountIds must not be nil; pass an empty slice if intentional")
	}
	ro := requestOptions{
		method:        http.MethodPut,
		pathSegments:  []string{"corporate", "group", "unlink", groupID, "subAccounts"},
		body:          req,
		usePartnerKey: true,
	}
	return s.client.do(ctx, ro, nil)
}

// GetGroup executes GET /corporate/group/{id}: GET a group details.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) GetGroup(ctx context.Context, id string) (CorporateGetGroupResult, *Response, error) {
	var zero CorporateGetGroupResult
	if id == "" {
		return zero, nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:        http.MethodGet,
		pathSegments:  []string{"corporate", "group", id},
		usePartnerKey: true,
	}
	var out CorporateGetGroupResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UpdateGroup executes PUT /corporate/group/{id}: Update a group of sub-accounts.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) UpdateGroup(ctx context.Context, id string, req UpdateCorporateGroupParams) (*Response, error) {
	if id == "" {
		return nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:        http.MethodPut,
		pathSegments:  []string{"corporate", "group", id},
		body:          req,
		usePartnerKey: true,
	}
	return s.client.do(ctx, ro, nil)
}

// DeleteGroup executes DELETE /corporate/group/{id}: Delete a group.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) DeleteGroup(ctx context.Context, id string) (*Response, error) {
	if id == "" {
		return nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:        http.MethodDelete,
		pathSegments:  []string{"corporate", "group", id},
		usePartnerKey: true,
	}
	return s.client.do(ctx, ro, nil)
}

// ListGroups executes GET /corporate/groups: Get the list of groups.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) ListGroups(ctx context.Context) ([]CorporateListGroupsResultItem, *Response, error) {
	var zero []CorporateListGroupsResultItem
	ro := requestOptions{
		method:        http.MethodGet,
		pathSegments:  []string{"corporate", "groups"},
		usePartnerKey: true,
	}
	var out []CorporateListGroupsResultItem
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListInvitedUsers executes GET /corporate/invited/users: Get the list of all admin users.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) ListInvitedUsers(ctx context.Context, opts *CorporateListInvitedUsersOptions) (CorporateListInvitedUsersResult, *Response, error) {
	var zero CorporateListInvitedUsersResult
	q := opts.toQuery()
	ro := requestOptions{
		method:        http.MethodGet,
		pathSegments:  []string{"corporate", "invited", "users"},
		query:         q,
		usePartnerKey: true,
	}
	var out CorporateListInvitedUsersResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListIPs executes GET /corporate/ip: List of all IPs.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) ListIPs(ctx context.Context) ([]CorporateListIPsResultItem, *Response, error) {
	var zero []CorporateListIPsResultItem
	ro := requestOptions{
		method:        http.MethodGet,
		pathSegments:  []string{"corporate", "ip"},
		usePartnerKey: true,
	}
	var out []CorporateListIPsResultItem
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Get executes GET /corporate/masterAccount: Get the details of requested master account.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) Get(ctx context.Context) (CorporateGetResult, *Response, error) {
	var zero CorporateGetResult
	ro := requestOptions{
		method:        http.MethodGet,
		pathSegments:  []string{"corporate", "masterAccount"},
		usePartnerKey: true,
	}
	var out CorporateGetResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// CreateSSOToken executes POST /corporate/ssoToken: Generate SSO token to access admin account.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) CreateSSOToken(ctx context.Context, req CorporateCreateSSOTokenParams) (SSOToken, *Response, error) {
	var zero SSOToken
	ro := requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"corporate", "ssoToken"},
		body:          req,
		usePartnerKey: true,
	}
	var out SSOToken
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListSubAccounts executes GET /corporate/subAccount: Get the list of all the sub-accounts of the master account.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) ListSubAccounts(ctx context.Context, opts *CorporateListSubAccountsOptions) (CorporateListSubAccountsResult, *Response, error) {
	var zero CorporateListSubAccountsResult
	q := opts.toQuery()
	ro := requestOptions{
		method:        http.MethodGet,
		pathSegments:  []string{"corporate", "subAccount"},
		query:         q,
		usePartnerKey: true,
	}
	var out CorporateListSubAccountsResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// CreateSubAccount executes POST /corporate/subAccount: Create a new sub-account under a master account.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) CreateSubAccount(ctx context.Context, req CorporateCreateSubAccountParams) (IDResult, *Response, error) {
	var zero IDResult
	ro := requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"corporate", "subAccount"},
		body:          req,
		usePartnerKey: true,
	}
	var out IDResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// AssociateSubAccountIP executes POST /corporate/subAccount/ip/associate: Associate an IP to sub-accounts.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) AssociateSubAccountIP(ctx context.Context, req AssociateSubAccountIPParams) (map[string]any, *Response, error) {
	var zero map[string]any
	ro := requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"corporate", "subAccount", "ip", "associate"},
		body:          req,
		usePartnerKey: true,
	}
	var out map[string]any
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// DissociateSubAccountIP executes PUT /corporate/subAccount/ip/dissociate: Dissociate an IP to sub-accounts.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) DissociateSubAccountIP(ctx context.Context, req DissociateSubAccountIPParams) (*Response, error) {
	if req.IDs == nil {
		return nil, errors.New("brevo: ids must not be nil; pass an empty slice if intentional")
	}
	ro := requestOptions{
		method:        http.MethodPut,
		pathSegments:  []string{"corporate", "subAccount", "ip", "dissociate"},
		body:          req,
		usePartnerKey: true,
	}
	return s.client.do(ctx, ro, nil)
}

// CreateSubAccountKey executes POST /corporate/subAccount/key: Create an API key for a sub-account.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) CreateSubAccountKey(ctx context.Context, req CorporateCreateSubAccountKeyParams) (CorporateCreateSubAccountKeyResult, *Response, error) {
	var zero CorporateCreateSubAccountKeyResult
	ro := requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"corporate", "subAccount", "key"},
		body:          req,
		usePartnerKey: true,
	}
	var out CorporateCreateSubAccountKeyResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// CreateSubAccountSSOToken executes POST /corporate/subAccount/ssoToken: Generate SSO token to access sub-account.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) CreateSubAccountSSOToken(ctx context.Context, req CorporateCreateSubAccountSSOTokenParams) (SSOToken, *Response, error) {
	var zero SSOToken
	ro := requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"corporate", "subAccount", "ssoToken"},
		body:          req,
		usePartnerKey: true,
	}
	var out SSOToken
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// GetSubAccount executes GET /corporate/subAccount/{id}: Get sub-account details.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) GetSubAccount(ctx context.Context, id int64) (CorporateGetSubAccountResult, *Response, error) {
	var zero CorporateGetSubAccountResult
	if id <= 0 {
		return zero, nil, errors.New("brevo: id must be positive")
	}
	ro := requestOptions{
		method:        http.MethodGet,
		pathSegments:  []string{"corporate", "subAccount", strconv.FormatInt(id, 10)},
		usePartnerKey: true,
	}
	var out CorporateGetSubAccountResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// DeleteSubAccount executes DELETE /corporate/subAccount/{id}: Delete a sub-account.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) DeleteSubAccount(ctx context.Context, id int64) (*Response, error) {
	if id <= 0 {
		return nil, errors.New("brevo: id must be positive")
	}
	ro := requestOptions{
		method:        http.MethodDelete,
		pathSegments:  []string{"corporate", "subAccount", strconv.FormatInt(id, 10)},
		usePartnerKey: true,
	}
	return s.client.do(ctx, ro, nil)
}

// ToggleSubAccountApps executes PUT /corporate/subAccount/{id}/applications/toggle: Enable/disable sub-account application(s)
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) ToggleSubAccountApps(ctx context.Context, id int64, req CorporateToggleSubAccountAppsParams) (*Response, error) {
	if id <= 0 {
		return nil, errors.New("brevo: id must be positive")
	}
	ro := requestOptions{
		method:        http.MethodPut,
		pathSegments:  []string{"corporate", "subAccount", strconv.FormatInt(id, 10), "applications", "toggle"},
		body:          req,
		usePartnerKey: true,
	}
	return s.client.do(ctx, ro, nil)
}

// UpdateSubAccountPlan executes PUT /corporate/subAccount/{id}/plan: Update sub-account plan.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) UpdateSubAccountPlan(ctx context.Context, id int64, req CorporateUpdateSubAccountPlanParams) (*Response, error) {
	if id <= 0 {
		return nil, errors.New("brevo: id must be positive")
	}
	ro := requestOptions{
		method:        http.MethodPut,
		pathSegments:  []string{"corporate", "subAccount", strconv.FormatInt(id, 10), "plan"},
		body:          req,
		usePartnerKey: true,
	}
	return s.client.do(ctx, ro, nil)
}

// ListSubAccountKeys executes GET /corporate/subAccount/{subAccountId}/key: List sub-account API keys.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) ListSubAccountKeys(ctx context.Context, subAccountID int64) (CorporateSubAccountAPIKeyList, *Response, error) {
	var zero CorporateSubAccountAPIKeyList
	if subAccountID <= 0 {
		return zero, nil, errors.New("brevo: subAccountId must be positive")
	}
	ro := requestOptions{
		method:        http.MethodGet,
		pathSegments:  []string{"corporate", "subAccount", strconv.FormatInt(subAccountID, 10), "key"},
		usePartnerKey: true,
	}
	var out CorporateSubAccountAPIKeyList
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// CreateSubAccountAPIKey executes POST /corporate/subAccount/{subAccountId}/key: Create a sub-account API key.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) CreateSubAccountAPIKey(ctx context.Context, subAccountID int64, req CorporateCreateSubAccountAPIKeyParams) (CorporateSubAccountAPIKey, *Response, error) {
	var zero CorporateSubAccountAPIKey
	if subAccountID <= 0 {
		return zero, nil, errors.New("brevo: subAccountId must be positive")
	}
	ro := requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"corporate", "subAccount", strconv.FormatInt(subAccountID, 10), "key"},
		body:          req,
		usePartnerKey: true,
	}
	var out CorporateSubAccountAPIKey
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// GetSubAccountKey executes GET /corporate/subAccount/{subAccountId}/key/{keyId}: Get a sub-account API key.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) GetSubAccountKey(ctx context.Context, subAccountID int64, keyID string) (CorporateSubAccountAPIKey, *Response, error) {
	var zero CorporateSubAccountAPIKey
	if subAccountID <= 0 {
		return zero, nil, errors.New("brevo: subAccountId must be positive")
	}
	if keyID == "" {
		return zero, nil, errors.New("brevo: keyId must not be empty")
	}
	ro := requestOptions{
		method:        http.MethodGet,
		pathSegments:  []string{"corporate", "subAccount", strconv.FormatInt(subAccountID, 10), "key", keyID},
		usePartnerKey: true,
	}
	var out CorporateSubAccountAPIKey
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UpdateSubAccountKey executes PUT /corporate/subAccount/{subAccountId}/key/{keyId}: Update a sub-account API key.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) UpdateSubAccountKey(ctx context.Context, subAccountID int64, keyID string, req CorporateUpdateSubAccountKeyParams) (CorporateSubAccountAPIKey, *Response, error) {
	var zero CorporateSubAccountAPIKey
	if subAccountID <= 0 {
		return zero, nil, errors.New("brevo: subAccountId must be positive")
	}
	if keyID == "" {
		return zero, nil, errors.New("brevo: keyId must not be empty")
	}
	ro := requestOptions{
		method:        http.MethodPut,
		pathSegments:  []string{"corporate", "subAccount", strconv.FormatInt(subAccountID, 10), "key", keyID},
		body:          req,
		usePartnerKey: true,
	}
	var out CorporateSubAccountAPIKey
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// DeleteSubAccountKey executes DELETE /corporate/subAccount/{subAccountId}/key/{keyId}: Delete a sub-account API key.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) DeleteSubAccountKey(ctx context.Context, subAccountID int64, keyID string) (CorporateDeleteSubAccountKeyResult, *Response, error) {
	var zero CorporateDeleteSubAccountKeyResult
	if subAccountID <= 0 {
		return zero, nil, errors.New("brevo: subAccountId must be positive")
	}
	if keyID == "" {
		return zero, nil, errors.New("brevo: keyId must not be empty")
	}
	ro := requestOptions{
		method:        http.MethodDelete,
		pathSegments:  []string{"corporate", "subAccount", strconv.FormatInt(subAccountID, 10), "key", keyID},
		usePartnerKey: true,
	}
	var out CorporateDeleteSubAccountKeyResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UpdateSubAccountsPlan executes PUT /corporate/subAccounts/plan: Update sub-accounts plan.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) UpdateSubAccountsPlan(ctx context.Context, req CorporateUpdateSubAccountsPlanParams) (*Response, error) {
	ro := requestOptions{
		method:        http.MethodPut,
		pathSegments:  []string{"corporate", "subAccounts", "plan"},
		body:          req,
		usePartnerKey: true,
	}
	return s.client.do(ctx, ro, nil)
}

// InviteUser executes POST /corporate/user/invitation/send: Send invitation to an admin user.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) InviteUser(ctx context.Context, req CorporateInviteUserParams) (StringIDResult, *Response, error) {
	var zero StringIDResult
	ro := requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"corporate", "user", "invitation", "send"},
		body:          req,
		usePartnerKey: true,
	}
	var out StringIDResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ManageUserInvitation executes PUT /corporate/user/invitation/{action}/{email}: Resend / cancel admin user invitation.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) ManageUserInvitation(ctx context.Context, action string, email string) (MessageResult, *Response, error) {
	var zero MessageResult
	if action == "" {
		return zero, nil, errors.New("brevo: action must not be empty")
	}
	if email == "" {
		return zero, nil, errors.New("brevo: email must not be empty")
	}
	ro := requestOptions{
		method:        http.MethodPut,
		pathSegments:  []string{"corporate", "user", "invitation", action, email},
		usePartnerKey: true,
	}
	var out MessageResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// RevokeUser executes DELETE /corporate/user/revoke/{email}: Revoke an admin user.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) RevokeUser(ctx context.Context, email string) (*Response, error) {
	if email == "" {
		return nil, errors.New("brevo: email must not be empty")
	}
	ro := requestOptions{
		method:        http.MethodDelete,
		pathSegments:  []string{"corporate", "user", "revoke", email},
		usePartnerKey: true,
	}
	return s.client.do(ctx, ro, nil)
}

// GetUserPermissions executes GET /corporate/user/{email}/permissions: Check admin user permissions.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) GetUserPermissions(ctx context.Context, email string) (CorporateGetUserPermissionsResult, *Response, error) {
	var zero CorporateGetUserPermissionsResult
	if email == "" {
		return zero, nil, errors.New("brevo: email must not be empty")
	}
	ro := requestOptions{
		method:        http.MethodGet,
		pathSegments:  []string{"corporate", "user", email, "permissions"},
		usePartnerKey: true,
	}
	var out CorporateGetUserPermissionsResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UpdateUserPermissions executes PUT /corporate/user/{email}/permissions: Change admin user permissions.
//
// This Master Account endpoint sends the partner-key header when configured
// via [WithPartnerKey].
func (s *MasterAccountService) UpdateUserPermissions(ctx context.Context, email string, req CorporateUpdateUserPermissionsParams) (*Response, error) {
	if email == "" {
		return nil, errors.New("brevo: email must not be empty")
	}
	if req.Privileges == nil {
		return nil, errors.New("brevo: privileges must not be nil; pass an empty slice to clear permissions")
	}
	ro := requestOptions{
		method:        http.MethodPut,
		pathSegments:  []string{"corporate", "user", email, "permissions"},
		body:          req,
		usePartnerKey: true,
	}
	return s.client.do(ctx, ro, nil)
}
