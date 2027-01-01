package n8n

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ExecutionLimitsService provides operations on execution limits, policies,
// scopes, and usage quotas. Available in n8n v3+ and requires a paid n8n
// Enterprise license.
type ExecutionLimitsService struct {
	// client is the owning SDK client.
	client *Client
}

// InstanceExecutionLimit configures the global execution limit for the n8n
// instance (v3+, Enterprise).
type InstanceExecutionLimit struct {
	// MaxExecutions is the maximum executions allowed per period (null for unlimited).
	MaxExecutions Nullable[int] `json:"maxExecutions,omitzero"`
	// PeriodUnit is the quota period ("day", "week", or "month").
	PeriodUnit string `json:"periodUnit"`
}

// ExecutionLimitUsage reports execution quota usage for the instance or a
// project (v3+, Enterprise).
type ExecutionLimitUsage struct {
	// ProjectID is set on project usage entries and empty on instance usage.
	ProjectID string `json:"projectId,omitempty"`
	// Source is "none", "project", or "policy" on project usage entries.
	Source string `json:"source,omitempty"`
	// PolicyID is the assigned policy UUID when Source is "policy".
	PolicyID string `json:"policyId,omitempty"`
	// PolicyName is the assigned policy display name when Source is "policy".
	PolicyName string `json:"policyName,omitempty"`
	// MaxExecutions is the configured quota limit, if any.
	MaxExecutions *int `json:"maxExecutions,omitempty"`
	// WorkflowExecutions is the number of executions consumed in the period.
	WorkflowExecutions *int `json:"workflowExecutions,omitempty"`
	// Remaining is the remaining executions in the period, if limited.
	Remaining *int `json:"remaining,omitempty"`
	// PeriodUnit is the quota period ("day", "week", "month", or "").
	PeriodUnit string `json:"periodUnit,omitempty"`
	// PeriodStart is the period start date string (YYYY-MM-DD).
	PeriodStart string `json:"periodStart,omitempty"`
	// ResetsAt is the timestamp when the quota resets.
	ResetsAt *time.Time `json:"resetsAt,omitempty"`
}

// ExecutionLimitPolicy represents a reusable execution limit policy (v3+,
// Enterprise).
type ExecutionLimitPolicy struct {
	// ID is the unique policy UUID.
	ID string `json:"id,omitempty"`
	// Name is the policy display name.
	Name string `json:"name"`
	// MaxExecutions is the execution limit per period (null for unlimited).
	MaxExecutions Nullable[int] `json:"maxExecutions,omitzero"`
	// PeriodUnit is the quota period ("day", "week", or "month").
	PeriodUnit string `json:"periodUnit"`
	// ProjectCount is the number of projects currently assigned to this policy.
	ProjectCount int `json:"projectCount,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes an [ExecutionLimitPolicy] and preserves unknown fields in Extra.
func (p *ExecutionLimitPolicy) UnmarshalJSON(data []byte) error {
	type alias ExecutionLimitPolicy
	return unmarshalWithExtra(data, (*alias)(p), &p.Extra)
}

// MarshalJSON encodes an [ExecutionLimitPolicy] including any unknown fields preserved in Extra.
func (p ExecutionLimitPolicy) MarshalJSON() ([]byte, error) {
	type alias ExecutionLimitPolicy
	return marshalWithExtra(alias(p), p.Extra)
}

// ExecutionLimitPolicyDuplicateRequest holds parameters for
// [ExecutionLimitsService.DuplicatePolicy].
type ExecutionLimitPolicyDuplicateRequest struct {
	// Name is the display name for the duplicated policy.
	Name string `json:"name"`
}

// ExecutionLimitPolicyProject identifies a project assigned to an execution
// limit policy.
type ExecutionLimitPolicyProject struct {
	// ID is the project identifier.
	ID string `json:"id"`
	// Name is the project display name.
	Name string `json:"name"`
}

// ExecutionLimitPolicyProjectsRequest holds parameters for
// [ExecutionLimitsService.AssignPolicyProjects].
type ExecutionLimitPolicyProjectsRequest struct {
	// ProjectIDs lists the project IDs to assign to the policy.
	ProjectIDs []string `json:"projectIds"`
}

// ProjectExecutionLimit describes or configures the execution limit for a
// specific project (v3+, Enterprise). Set Source to "project" (with
// MaxExecutions and PeriodUnit) or "policy" (with PolicyID).
type ProjectExecutionLimit struct {
	// Source is "none", "project", or "policy".
	Source string `json:"source"`
	// PolicyID is the policy UUID when Source is "policy".
	PolicyID string `json:"policyId,omitempty"`
	// PolicyName is the policy display name when returned with Source "policy".
	PolicyName string `json:"policyName,omitempty"`
	// MaxExecutions is the per-project limit when Source is "project".
	MaxExecutions Nullable[int] `json:"maxExecutions,omitzero"`
	// PeriodUnit is the quota period ("day", "week", "month") when Source is "project".
	PeriodUnit string `json:"periodUnit,omitempty"`
}

// ExecutionLimitScopePolicy binds a default execution limit policy to a scope
// ("newProjects" or "personalProjects") (v3+, Enterprise).
type ExecutionLimitScopePolicy struct {
	// PolicyID is the assigned policy UUID (null to clear the default).
	PolicyID Nullable[string] `json:"policyId,omitzero"`
	// PolicyName is the assigned policy display name when returned.
	PolicyName string `json:"policyName,omitempty"`
}

// GetInstanceLimit retrieves the global instance execution limit (v3+, Enterprise).
func (s *ExecutionLimitsService) GetInstanceLimit(ctx context.Context) (*InstanceExecutionLimit, *Response, error) {
	var out InstanceExecutionLimit
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"execution-limits", "instance"}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// PutInstanceLimit updates the global instance execution limit (v3+, Enterprise).
func (s *ExecutionLimitsService) PutInstanceLimit(ctx context.Context, in InstanceExecutionLimit, opts ...CallOption) (*InstanceExecutionLimit, *Response, error) {
	var out InstanceExecutionLimit
	resp, err := s.client.doAPI(ctx, http.MethodPut, []string{"execution-limits", "instance"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetInstanceUsage retrieves current instance execution quota usage (v3+, Enterprise).
func (s *ExecutionLimitsService) GetInstanceUsage(ctx context.Context) (*ExecutionLimitUsage, *Response, error) {
	var out ExecutionLimitUsage
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"execution-limits", "instance", "usage"}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ListPolicies returns a single page of execution limit policies (v3+, Enterprise).
func (s *ExecutionLimitsService) ListPolicies(ctx context.Context, opts ListOptions) (Page[ExecutionLimitPolicy], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[ExecutionLimitPolicy]{}, nil, err
	}
	var out Page[ExecutionLimitPolicy]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"execution-limits", "policies"}, opts.toQuery(), nil, &out)
	return out, resp, err
}

// executionLimitPolicyWritePayload holds only the writable fields accepted by
// POST /execution-limits/policies and PATCH /execution-limits/policies/{policyId}.
type executionLimitPolicyWritePayload struct {
	// Name is the policy display name.
	Name string `json:"name"`
	// MaxExecutions is the execution limit per period (null for unlimited).
	MaxExecutions Nullable[int] `json:"maxExecutions,omitzero"`
	// PeriodUnit is the quota period ("day", "week", or "month").
	PeriodUnit string `json:"periodUnit"`
}

// CreatePolicy creates a new execution limit policy (v3+, Enterprise).
// Read-only fields and Extra on in are omitted.
func (s *ExecutionLimitsService) CreatePolicy(ctx context.Context, in ExecutionLimitPolicy, opts ...CallOption) (*ExecutionLimitPolicy, *Response, error) {
	payload := executionLimitPolicyWritePayload{
		Name:          in.Name,
		MaxExecutions: in.MaxExecutions,
		PeriodUnit:    in.PeriodUnit,
	}
	var out ExecutionLimitPolicy
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"execution-limits", "policies"}, nil, payload, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetPolicy retrieves an execution limit policy by UUID (v3+, Enterprise).
func (s *ExecutionLimitsService) GetPolicy(ctx context.Context, policyID string) (*ExecutionLimitPolicy, *Response, error) {
	var out ExecutionLimitPolicy
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"execution-limits", "policies", policyID}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdatePolicy updates an execution limit policy by UUID (v3+, Enterprise).
// Read-only fields and Extra on in are omitted.
func (s *ExecutionLimitsService) UpdatePolicy(ctx context.Context, policyID string, in ExecutionLimitPolicy, opts ...CallOption) (*ExecutionLimitPolicy, *Response, error) {
	payload := executionLimitPolicyWritePayload{
		Name:          in.Name,
		MaxExecutions: in.MaxExecutions,
		PeriodUnit:    in.PeriodUnit,
	}
	var out ExecutionLimitPolicy
	resp, err := s.client.doAPI(ctx, http.MethodPatch, []string{"execution-limits", "policies", policyID}, nil, payload, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// DeletePolicy permanently deletes an execution limit policy (v3+, Enterprise).
// This operation deletes data and is never retried automatically unless
// [WithIdempotencyKey] is supplied.
func (s *ExecutionLimitsService) DeletePolicy(ctx context.Context, policyID string, opts ...CallOption) (*Response, error) {
	return s.client.doAPI(ctx, http.MethodDelete, []string{"execution-limits", "policies", policyID}, nil, nil, nil, opts...)
}

// DuplicatePolicy creates a copy of an existing execution limit policy (v3+, Enterprise).
func (s *ExecutionLimitsService) DuplicatePolicy(ctx context.Context, policyID string, in ExecutionLimitPolicyDuplicateRequest, opts ...CallOption) (*ExecutionLimitPolicy, *Response, error) {
	var out ExecutionLimitPolicy
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"execution-limits", "policies", policyID, "duplicate"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ListPolicyProjects returns a page of projects assigned to a policy (v3+, Enterprise).
func (s *ExecutionLimitsService) ListPolicyProjects(ctx context.Context, policyID string, opts ListOptions) (Page[ExecutionLimitPolicyProject], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[ExecutionLimitPolicyProject]{}, nil, err
	}
	var out Page[ExecutionLimitPolicyProject]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"execution-limits", "policies", policyID, "projects"}, opts.toQuery(), nil, &out)
	return out, resp, err
}

// AssignPolicyProjects assigns projects to an execution limit policy (v3+, Enterprise).
func (s *ExecutionLimitsService) AssignPolicyProjects(ctx context.Context, policyID string, in ExecutionLimitPolicyProjectsRequest, opts ...CallOption) (*Response, error) {
	return s.client.doAPI(ctx, http.MethodPost, []string{"execution-limits", "policies", policyID, "projects"}, nil, in, nil, opts...)
}

// UnassignPolicyProjects removes projects from an execution limit policy (v3+, Enterprise).
// This operation modifies policy assignments and is never retried automatically
// unless [WithIdempotencyKey] is supplied.
func (s *ExecutionLimitsService) UnassignPolicyProjects(ctx context.Context, policyID string, projectIDs []string, opts ...CallOption) (*Response, error) {
	var q url.Values
	if len(projectIDs) > 0 {
		q = url.Values{"projectIds": {strings.Join(projectIDs, ",")}}
	}
	return s.client.doAPI(ctx, http.MethodDelete, []string{"execution-limits", "policies", policyID, "projects"}, q, nil, nil, opts...)
}

// ListProjectUsage returns a page of execution quota usage across projects (v3+, Enterprise).
func (s *ExecutionLimitsService) ListProjectUsage(ctx context.Context, opts ListOptions) (Page[ExecutionLimitUsage], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[ExecutionLimitUsage]{}, nil, err
	}
	var out Page[ExecutionLimitUsage]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"execution-limits", "projects", "usage"}, opts.toQuery(), nil, &out)
	return out, resp, err
}

// GetProjectLimit retrieves the execution limit configuration for a project (v3+, Enterprise).
func (s *ExecutionLimitsService) GetProjectLimit(ctx context.Context, projectID string) (*ProjectExecutionLimit, *Response, error) {
	var out ProjectExecutionLimit
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"execution-limits", "projects", projectID}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// projectExecutionLimitWritePayload holds only the writable fields accepted by
// PUT /execution-limits/projects/{projectId} (omitting read-only policyName).
type projectExecutionLimitWritePayload struct {
	// Source is "none", "project", or "policy".
	Source string `json:"source"`
	// PolicyID is the policy UUID when Source is "policy".
	PolicyID string `json:"policyId,omitempty"`
	// MaxExecutions is the per-project limit when Source is "project".
	MaxExecutions Nullable[int] `json:"maxExecutions,omitzero"`
	// PeriodUnit is the quota period when Source is "project".
	PeriodUnit string `json:"periodUnit,omitempty"`
}

// PutProjectLimit sets a project-specific execution limit or binds a policy (v3+, Enterprise).
func (s *ExecutionLimitsService) PutProjectLimit(ctx context.Context, projectID string, in ProjectExecutionLimit, opts ...CallOption) (*ProjectExecutionLimit, *Response, error) {
	payload := projectExecutionLimitWritePayload{
		Source:        in.Source,
		PolicyID:      in.PolicyID,
		MaxExecutions: in.MaxExecutions,
		PeriodUnit:    in.PeriodUnit,
	}
	var out ProjectExecutionLimit
	resp, err := s.client.doAPI(ctx, http.MethodPut, []string{"execution-limits", "projects", projectID}, nil, payload, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// DeleteProjectLimit removes a project's execution limit override (v3+, Enterprise).
// This operation deletes configuration and is never retried automatically
// unless [WithIdempotencyKey] is supplied.
func (s *ExecutionLimitsService) DeleteProjectLimit(ctx context.Context, projectID string, opts ...CallOption) (*Response, error) {
	return s.client.doAPI(ctx, http.MethodDelete, []string{"execution-limits", "projects", projectID}, nil, nil, nil, opts...)
}

// GetProjectUsage retrieves execution quota usage for a specific project (v3+, Enterprise).
func (s *ExecutionLimitsService) GetProjectUsage(ctx context.Context, projectID string) (*ExecutionLimitUsage, *Response, error) {
	var out ExecutionLimitUsage
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"execution-limits", "projects", projectID, "usage"}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetScopePolicy retrieves the default execution limit policy for scope
// ("newProjects" or "personalProjects") (v3+, Enterprise).
func (s *ExecutionLimitsService) GetScopePolicy(ctx context.Context, scope string) (*ExecutionLimitScopePolicy, *Response, error) {
	var out ExecutionLimitScopePolicy
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"execution-limits", "scopes", scope}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// executionLimitScopePolicyWritePayload holds only the writable PolicyID field
// accepted by PUT /execution-limits/scopes/{scope}.
type executionLimitScopePolicyWritePayload struct {
	// PolicyID is the assigned policy UUID (null to clear the default).
	PolicyID Nullable[string] `json:"policyId,omitzero"`
}

// PutScopePolicy sets or clears the default execution limit policy for scope
// ("newProjects" or "personalProjects") (v3+, Enterprise).
func (s *ExecutionLimitsService) PutScopePolicy(ctx context.Context, scope string, in ExecutionLimitScopePolicy, opts ...CallOption) (*ExecutionLimitScopePolicy, *Response, error) {
	payload := executionLimitScopePolicyWritePayload{PolicyID: in.PolicyID}
	var out ExecutionLimitScopePolicy
	resp, err := s.client.doAPI(ctx, http.MethodPut, []string{"execution-limits", "scopes", scope}, nil, payload, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}
