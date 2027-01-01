package n8n

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"time"
)

// RolesService provides operations on custom roles and role mapping rules.
// Requires a paid n8n Enterprise license.
type RolesService struct {
	// client is the owning SDK client.
	client *Client
}

// Role represents a global or project role in n8n (Enterprise).
type Role struct {
	// Slug is the unique role slug identifier.
	Slug string `json:"slug,omitempty"`
	// DisplayName is the human-readable role name.
	DisplayName string `json:"displayName"`
	// Description is the optional role description.
	Description Nullable[string] `json:"description,omitzero"`
	// RoleType is "global" or "project".
	RoleType string `json:"roleType,omitempty"`
	// Scopes lists permission scopes granted by this role.
	Scopes []string `json:"scopes"`
	// SystemRole reports whether this is a built-in system role.
	SystemRole bool `json:"systemRole,omitempty"`
	// Licensed reports whether the role is enabled under the active license.
	Licensed bool `json:"licensed,omitempty"`
	// UsedByUsers is the count of users assigned to this role when withUsageCount is true.
	UsedByUsers int `json:"usedByUsers,omitempty"`
	// UsedByProjects is the count of projects using this role when withUsageCount is true.
	UsedByProjects int `json:"usedByProjects,omitempty"`
	// CreatedAt is the creation timestamp.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the last update timestamp.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a [Role] and preserves unknown fields in Extra.
func (r *Role) UnmarshalJSON(data []byte) error {
	type alias Role
	return unmarshalWithExtra(data, (*alias)(r), &r.Extra)
}

// MarshalJSON encodes a [Role] including any unknown fields preserved in Extra.
func (r Role) MarshalJSON() ([]byte, error) {
	type alias Role
	return marshalWithExtra(alias(r), r.Extra)
}

// RolesListResponse is returned by [RolesService.List].
type RolesListResponse struct {
	// Global lists global instance roles.
	Global []Role `json:"global"`
	// Project lists project-scoped roles.
	Project []Role `json:"project"`
}

// RoleUpdate holds parameters for [RolesService.Update].
type RoleUpdate struct {
	// DisplayName updates the role display name.
	DisplayName string `json:"displayName,omitempty"`
	// Description updates or clears the role description.
	Description Nullable[string] `json:"description,omitzero"`
	// Scopes replaces the permission scopes granted by the role.
	Scopes []string `json:"scopes,omitempty"`
}

// RoleMappingRule maps SSO/LDAP attributes to instance or project roles
// (Enterprise).
type RoleMappingRule struct {
	// ID is the unique rule identifier.
	ID string `json:"id,omitempty"`
	// Type is "instance" or "project".
	Type string `json:"type"`
	// Role is the target role slug assigned when Expression matches.
	Role string `json:"role"`
	// Expression is the matching expression evaluated against user claims.
	Expression string `json:"expression"`
	// Order is the evaluation priority index.
	Order int `json:"order,omitempty"`
	// ProjectIDs lists target project IDs when Type is "project".
	ProjectIDs []string `json:"projectIds,omitempty"`
	// CreatedAt is the creation timestamp.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the last update timestamp.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a [RoleMappingRule] and preserves unknown fields in Extra.
func (r *RoleMappingRule) UnmarshalJSON(data []byte) error {
	type alias RoleMappingRule
	return unmarshalWithExtra(data, (*alias)(r), &r.Extra)
}

// MarshalJSON encodes a [RoleMappingRule] including any unknown fields preserved in Extra.
func (r RoleMappingRule) MarshalJSON() ([]byte, error) {
	type alias RoleMappingRule
	return marshalWithExtra(alias(r), r.Extra)
}

// RoleMappingRuleListOptions configures [RolesService.ListMappingRules].
type RoleMappingRuleListOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Type filters rules by "instance" or "project".
	Type string
}

// toQuery converts RoleMappingRuleListOptions into URL query parameters.
func (o RoleMappingRuleListOptions) toQuery() url.Values {
	q := o.ListOptions.toQuery()
	if o.Type != "" {
		q.Set("type", o.Type)
	}
	return q
}

// RoleMappingRuleUpdate holds parameters for [RolesService.UpdateMappingRule].
type RoleMappingRuleUpdate struct {
	// Role updates the assigned role slug.
	Role string `json:"role,omitempty"`
	// Expression updates the claim matching expression.
	Expression string `json:"expression,omitempty"`
	// ProjectIDs updates the target project IDs.
	ProjectIDs []string `json:"projectIds,omitempty"`
}

// RoleMappingRuleMoveRequest holds parameters for [RolesService.MoveMappingRule].
type RoleMappingRuleMoveRequest struct {
	// TargetIndex is the zero-based target evaluation index.
	TargetIndex int `json:"targetIndex"`
}

// List returns all global and project roles (Enterprise).
func (s *RolesService) List(ctx context.Context, withUsageCount *bool) (*RolesListResponse, *Response, error) {
	var q url.Values
	if v, ok := formatQueryBool(withUsageCount); ok {
		q = url.Values{"withUsageCount": {v}}
	}
	var out RolesListResponse
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"roles"}, q, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// roleCreatePayload holds only the writable fields accepted by POST /roles.
type roleCreatePayload struct {
	// DisplayName is the human-readable role name.
	DisplayName string `json:"displayName"`
	// Description is the optional role description.
	Description Nullable[string] `json:"description,omitzero"`
	// RoleType is "global" or "project".
	RoleType string `json:"roleType,omitempty"`
	// Scopes lists permission scopes granted by this role.
	Scopes []string `json:"scopes"`
}

// Create creates a new custom role (Enterprise). Read-only fields and Extra on
// in are omitted.
func (s *RolesService) Create(ctx context.Context, in Role, opts ...CallOption) (*Role, *Response, error) {
	payload := roleCreatePayload{
		DisplayName: in.DisplayName,
		Description: in.Description,
		RoleType:    in.RoleType,
		Scopes:      in.Scopes,
	}
	var out Role
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"roles"}, nil, payload, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Get retrieves a role by slug (Enterprise).
func (s *RolesService) Get(ctx context.Context, roleSlug string, withUsageCount *bool) (*Role, *Response, error) {
	var q url.Values
	if v, ok := formatQueryBool(withUsageCount); ok {
		q = url.Values{"withUsageCount": {v}}
	}
	var out Role
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"roles", roleSlug}, q, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Update updates a custom role by slug (Enterprise).
func (s *RolesService) Update(ctx context.Context, roleSlug string, in RoleUpdate, opts ...CallOption) (*Role, *Response, error) {
	var out Role
	resp, err := s.client.doAPI(ctx, http.MethodPut, []string{"roles", roleSlug}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Delete permanently deletes a custom role by slug, optionally reassigning
// affected users to reassignRoleSlug (Enterprise). This operation deletes data
// and is never retried automatically unless [WithIdempotencyKey] is supplied.
func (s *RolesService) Delete(ctx context.Context, roleSlug, reassignRoleSlug string, opts ...CallOption) (*Role, *Response, error) {
	var q url.Values
	if reassignRoleSlug != "" {
		q = url.Values{"reassignRoleSlug": {reassignRoleSlug}}
	}
	var out Role
	resp, err := s.client.doAPI(ctx, http.MethodDelete, []string{"roles", roleSlug}, q, nil, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ListMappingRules returns a page of role mapping rules (Enterprise).
func (s *RolesService) ListMappingRules(ctx context.Context, opts RoleMappingRuleListOptions) (Page[RoleMappingRule], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[RoleMappingRule]{}, nil, err
	}
	var out Page[RoleMappingRule]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"role-mapping-rules"}, opts.toQuery(), nil, &out)
	return out, resp, err
}

// roleMappingRuleCreatePayload holds only the writable fields accepted by
// POST /role-mapping-rules.
type roleMappingRuleCreatePayload struct {
	// Type is "instance" or "project".
	Type string `json:"type"`
	// Role is the target role slug assigned when Expression matches.
	Role string `json:"role"`
	// Expression is the matching expression evaluated against user claims.
	Expression string `json:"expression"`
	// Order is the evaluation priority index.
	Order int `json:"order,omitempty"`
	// ProjectIDs lists target project IDs when Type is "project".
	ProjectIDs []string `json:"projectIds,omitempty"`
}

// CreateMappingRule creates a new role mapping rule (Enterprise). Read-only
// fields and Extra on in are omitted.
func (s *RolesService) CreateMappingRule(ctx context.Context, in RoleMappingRule, opts ...CallOption) (*RoleMappingRule, *Response, error) {
	payload := roleMappingRuleCreatePayload{
		Type:       in.Type,
		Role:       in.Role,
		Expression: in.Expression,
		Order:      in.Order,
		ProjectIDs: in.ProjectIDs,
	}
	var out RoleMappingRule
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"role-mapping-rules"}, nil, payload, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateMappingRule updates a role mapping rule by ID (Enterprise).
func (s *RolesService) UpdateMappingRule(ctx context.Context, ruleID string, in RoleMappingRuleUpdate, opts ...CallOption) (*RoleMappingRule, *Response, error) {
	var out RoleMappingRule
	resp, err := s.client.doAPI(ctx, http.MethodPatch, []string{"role-mapping-rules", ruleID}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// DeleteMappingRule permanently deletes a role mapping rule by ID (Enterprise).
// This operation deletes data and is never retried automatically unless
// [WithIdempotencyKey] is supplied.
func (s *RolesService) DeleteMappingRule(ctx context.Context, ruleID string, opts ...CallOption) (*RoleMappingRule, *Response, error) {
	var out RoleMappingRule
	resp, err := s.client.doAPI(ctx, http.MethodDelete, []string{"role-mapping-rules", ruleID}, nil, nil, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// MoveMappingRule reorders a role mapping rule to targetIndex (Enterprise).
func (s *RolesService) MoveMappingRule(ctx context.Context, ruleID string, in RoleMappingRuleMoveRequest, opts ...CallOption) (*RoleMappingRule, *Response, error) {
	var out RoleMappingRule
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"role-mapping-rules", ruleID, "move"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}
