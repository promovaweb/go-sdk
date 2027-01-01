package n8n

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// PoliciesService provides operations on node type and credential type
// governance policies. Requires a paid n8n Enterprise license.
type PoliciesService struct {
	// client is the owning SDK client.
	client *Client
}

// PolicySelector matches a node type or credential type by name, package, or
// base credential extension.
type PolicySelector struct {
	// Kind is the selector kind ("name", "package", or "extends").
	Kind string `json:"kind"`
	// Value is the node type, package name, or extended credential type.
	Value string `json:"value"`
}

// PolicyRule defines one allow, deny, or delegate rule inside a governance
// policy.
type PolicyRule struct {
	// ID is the unique rule identifier.
	ID string `json:"id"`
	// Action is "allow", "deny", or "delegate".
	Action string `json:"action"`
	// Selector identifies which node or credential types this rule matches.
	Selector PolicySelector `json:"selector"`
}

// PolicyWarning represents a validation warning returned when saving or
// evaluating a governance policy ("shadowed", "notLoaded", or
// "blockedByInstance").
type PolicyWarning struct {
	// Kind is "shadowed", "notLoaded", or "blockedByInstance".
	Kind string `json:"kind"`
	// RuleID is the identifier of the affected rule.
	RuleID string `json:"ruleId"`
	// ShadowedByRuleID is set when Kind is "shadowed".
	ShadowedByRuleID string `json:"shadowedByRuleId,omitempty"`
}

// PolicyEffective represents the effective governance policy for the instance
// or a project.
type PolicyEffective struct {
	// DefaultAction is "allow", "deny", or "delegate".
	DefaultAction string `json:"defaultAction"`
	// Rules lists the ordered policy rules.
	Rules []PolicyRule `json:"rules"`
	// ScopeID is the scope identifier, when returned.
	ScopeID string `json:"scopeId,omitempty"`
	// Version is the optimistic concurrency version number.
	Version int `json:"version"`
	// Warnings lists any non-fatal warnings detected on the policy.
	Warnings []PolicyWarning `json:"warnings,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a [PolicyEffective] and preserves unknown fields in Extra.
func (p *PolicyEffective) UnmarshalJSON(data []byte) error {
	type alias PolicyEffective
	return unmarshalWithExtra(data, (*alias)(p), &p.Extra)
}

// MarshalJSON encodes a [PolicyEffective] including any unknown fields preserved in Extra.
func (p PolicyEffective) MarshalJSON() ([]byte, error) {
	type alias PolicyEffective
	return marshalWithExtra(alias(p), p.Extra)
}

// PolicyDocument represents a reusable node-type or credential-type policy
// document.
type PolicyDocument struct {
	// ID is the unique policy document identifier.
	ID string `json:"id,omitempty"`
	// Kind identifies the policy document kind.
	Kind string `json:"kind,omitempty"`
	// Rules lists the ordered policy rules.
	Rules []PolicyRule `json:"rules"`
	// Version is the optimistic concurrency version number.
	Version int `json:"version,omitempty"`
	// UpdatedBy is the identifier of the user who last updated the document.
	UpdatedBy string `json:"updatedBy,omitempty"`
	// CreatedAt is the creation timestamp.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the last update timestamp.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a [PolicyDocument] and preserves unknown fields in Extra.
func (p *PolicyDocument) UnmarshalJSON(data []byte) error {
	type alias PolicyDocument
	return unmarshalWithExtra(data, (*alias)(p), &p.Extra)
}

// MarshalJSON encodes a [PolicyDocument] including any unknown fields preserved in Extra.
func (p PolicyDocument) MarshalJSON() ([]byte, error) {
	type alias PolicyDocument
	return marshalWithExtra(alias(p), p.Extra)
}

// PolicyDocumentWriteResult is returned when creating or updating a policy
// document.
type PolicyDocumentWriteResult struct {
	// Policy is the created or updated policy document.
	Policy PolicyDocument `json:"policy"`
	// Warnings lists any non-fatal rule warnings.
	Warnings []PolicyWarning `json:"warnings,omitempty"`
}

// PolicyAttachment binds a policy document to a scope with a priority.
type PolicyAttachment struct {
	// PolicyID is the attached policy document identifier.
	PolicyID string `json:"policyId"`
	// Priority controls evaluation precedence.
	Priority int `json:"priority"`
	// IsFloor marks the attachment as a non-overridable floor policy.
	IsFloor bool `json:"isFloor"`
	// Rules holds the resolved rules of the attached policy when returned.
	Rules []PolicyRule `json:"rules,omitempty"`
}

// PolicyAttachments represents the set of policy attachments on a scope.
type PolicyAttachments struct {
	// Attachments lists the attached policies in priority order.
	Attachments []PolicyAttachment `json:"attachments"`
	// Version is the optimistic concurrency version number.
	Version int `json:"version"`
}

// policyEffectiveWritePayload holds only the writable fields accepted by
// instance and project policy PUT endpoints.
type policyEffectiveWritePayload struct {
	// DefaultAction is "allow", "deny", or "delegate".
	DefaultAction string `json:"defaultAction"`
	// Rules lists the ordered policy rules.
	Rules []PolicyRule `json:"rules"`
	// Version is the optimistic concurrency version number.
	Version int `json:"version"`
}

// policyDocumentCreatePayload holds only the writable fields accepted by
// policy document POST endpoints.
type policyDocumentCreatePayload struct {
	// Rules lists the ordered policy rules.
	Rules []PolicyRule `json:"rules"`
}

// policyDocumentUpdatePayload holds only the writable fields accepted by
// policy document PUT endpoints.
type policyDocumentUpdatePayload struct {
	// Rules lists the ordered policy rules.
	Rules []PolicyRule `json:"rules"`
	// Version is the optimistic concurrency version number.
	Version int `json:"version"`
}

// policyAttachmentWritePayload holds only the writable fields of a
// [PolicyAttachment] (omitting read-only resolved Rules).
type policyAttachmentWritePayload struct {
	// PolicyID is the attached policy document identifier.
	PolicyID string `json:"policyId"`
	// Priority controls evaluation precedence.
	Priority int `json:"priority"`
	// IsFloor marks the attachment as a non-overridable floor policy.
	IsFloor bool `json:"isFloor"`
}

// policyAttachmentsWritePayload holds only the writable fields accepted by
// scope attachment PUT endpoints.
type policyAttachmentsWritePayload struct {
	// Attachments lists the attached policies in priority order.
	Attachments []policyAttachmentWritePayload `json:"attachments"`
	// Version is the optimistic concurrency version number.
	Version int `json:"version"`
}

// buildPolicyAttachmentsWritePayload strips read-only Rules from each attachment.
func buildPolicyAttachmentsWritePayload(in PolicyAttachments) policyAttachmentsWritePayload {
	items := make([]policyAttachmentWritePayload, len(in.Attachments))
	for i, a := range in.Attachments {
		items[i] = policyAttachmentWritePayload{
			PolicyID: a.PolicyID,
			Priority: a.Priority,
			IsFloor:  a.IsFloor,
		}
	}
	return policyAttachmentsWritePayload{
		Attachments: items,
		Version:     in.Version,
	}
}

// --- Node Type Policies (11 operations) ---

// GetNodeTypeInstancePolicy retrieves the instance-level node type policy (Enterprise).
func (s *PoliciesService) GetNodeTypeInstancePolicy(ctx context.Context) (*PolicyEffective, *Response, error) {
	var out PolicyEffective
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"node-type-policies", "instance"}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// PutNodeTypeInstancePolicy updates the instance-level node type policy (Enterprise).
func (s *PoliciesService) PutNodeTypeInstancePolicy(ctx context.Context, in PolicyEffective, opts ...CallOption) (*PolicyEffective, *Response, error) {
	payload := policyEffectiveWritePayload{DefaultAction: in.DefaultAction, Rules: in.Rules, Version: in.Version}
	var out PolicyEffective
	resp, err := s.client.doAPI(ctx, http.MethodPut, []string{"node-type-policies", "instance"}, nil, payload, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ListNodeTypePolicyDocuments returns a page of node type policy documents (Enterprise).
func (s *PoliciesService) ListNodeTypePolicyDocuments(ctx context.Context, opts ListOptions) (Page[PolicyDocument], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[PolicyDocument]{}, nil, err
	}
	var out Page[PolicyDocument]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"node-type-policies", "policies"}, opts.toQuery(), nil, &out)
	return out, resp, err
}

// CreateNodeTypePolicyDocument creates a new node type policy document (Enterprise).
func (s *PoliciesService) CreateNodeTypePolicyDocument(ctx context.Context, in PolicyDocument, opts ...CallOption) (*PolicyDocumentWriteResult, *Response, error) {
	payload := policyDocumentCreatePayload{Rules: in.Rules}
	var out PolicyDocumentWriteResult
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"node-type-policies", "policies"}, nil, payload, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetNodeTypePolicyDocument retrieves a node type policy document by ID (Enterprise).
func (s *PoliciesService) GetNodeTypePolicyDocument(ctx context.Context, policyID string) (*PolicyDocument, *Response, error) {
	var out PolicyDocument
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"node-type-policies", "policies", policyID}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateNodeTypePolicyDocument updates a node type policy document by ID (Enterprise).
func (s *PoliciesService) UpdateNodeTypePolicyDocument(ctx context.Context, policyID string, in PolicyDocument, opts ...CallOption) (*PolicyDocumentWriteResult, *Response, error) {
	payload := policyDocumentUpdatePayload{Rules: in.Rules, Version: in.Version}
	var out PolicyDocumentWriteResult
	resp, err := s.client.doAPI(ctx, http.MethodPut, []string{"node-type-policies", "policies", policyID}, nil, payload, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// DeleteNodeTypePolicyDocument permanently deletes a node type policy document (Enterprise).
// This operation deletes policy data and is never retried automatically unless
// [WithIdempotencyKey] is supplied.
func (s *PoliciesService) DeleteNodeTypePolicyDocument(ctx context.Context, policyID string, opts ...CallOption) (*Response, error) {
	return s.client.doAPI(ctx, http.MethodDelete, []string{"node-type-policies", "policies", policyID}, nil, nil, nil, opts...)
}

// GetNodeTypeProjectPolicy retrieves the effective node type policy for a project (Enterprise).
func (s *PoliciesService) GetNodeTypeProjectPolicy(ctx context.Context, projectID string) (*PolicyEffective, *Response, error) {
	var out PolicyEffective
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"node-type-policies", "projects", projectID}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// PutNodeTypeProjectPolicy updates the node type policy for a project (Enterprise).
func (s *PoliciesService) PutNodeTypeProjectPolicy(ctx context.Context, projectID string, in PolicyEffective, opts ...CallOption) (*PolicyEffective, *Response, error) {
	payload := policyEffectiveWritePayload{DefaultAction: in.DefaultAction, Rules: in.Rules, Version: in.Version}
	var out PolicyEffective
	resp, err := s.client.doAPI(ctx, http.MethodPut, []string{"node-type-policies", "projects", projectID}, nil, payload, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetNodeTypePolicyAttachments retrieves node type policy attachments for a scope (Enterprise).
func (s *PoliciesService) GetNodeTypePolicyAttachments(ctx context.Context, scopeID string) (*PolicyAttachments, *Response, error) {
	var out PolicyAttachments
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"node-type-policies", "scopes", scopeID, "attachments"}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ReplaceNodeTypePolicyAttachments replaces node type policy attachments for a scope (Enterprise).
func (s *PoliciesService) ReplaceNodeTypePolicyAttachments(ctx context.Context, scopeID string, in PolicyAttachments, opts ...CallOption) (*PolicyAttachments, *Response, error) {
	payload := buildPolicyAttachmentsWritePayload(in)
	var out PolicyAttachments
	resp, err := s.client.doAPI(ctx, http.MethodPut, []string{"node-type-policies", "scopes", scopeID, "attachments"}, nil, payload, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// --- Credential Type Policies (11 operations) ---

// GetCredentialTypeInstancePolicy retrieves the instance-level credential type policy (Enterprise).
func (s *PoliciesService) GetCredentialTypeInstancePolicy(ctx context.Context) (*PolicyEffective, *Response, error) {
	var out PolicyEffective
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"credential-type-policies", "instance"}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// PutCredentialTypeInstancePolicy updates the instance-level credential type policy (Enterprise).
func (s *PoliciesService) PutCredentialTypeInstancePolicy(ctx context.Context, in PolicyEffective, opts ...CallOption) (*PolicyEffective, *Response, error) {
	payload := policyEffectiveWritePayload{DefaultAction: in.DefaultAction, Rules: in.Rules, Version: in.Version}
	var out PolicyEffective
	resp, err := s.client.doAPI(ctx, http.MethodPut, []string{"credential-type-policies", "instance"}, nil, payload, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ListCredentialTypePolicyDocuments returns a page of credential type policy documents (Enterprise).
func (s *PoliciesService) ListCredentialTypePolicyDocuments(ctx context.Context, opts ListOptions) (Page[PolicyDocument], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[PolicyDocument]{}, nil, err
	}
	var out Page[PolicyDocument]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"credential-type-policies", "policies"}, opts.toQuery(), nil, &out)
	return out, resp, err
}

// CreateCredentialTypePolicyDocument creates a new credential type policy document (Enterprise).
func (s *PoliciesService) CreateCredentialTypePolicyDocument(ctx context.Context, in PolicyDocument, opts ...CallOption) (*PolicyDocumentWriteResult, *Response, error) {
	payload := policyDocumentCreatePayload{Rules: in.Rules}
	var out PolicyDocumentWriteResult
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"credential-type-policies", "policies"}, nil, payload, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetCredentialTypePolicyDocument retrieves a credential type policy document by ID (Enterprise).
func (s *PoliciesService) GetCredentialTypePolicyDocument(ctx context.Context, policyID string) (*PolicyDocument, *Response, error) {
	var out PolicyDocument
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"credential-type-policies", "policies", policyID}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateCredentialTypePolicyDocument updates a credential type policy document by ID (Enterprise).
func (s *PoliciesService) UpdateCredentialTypePolicyDocument(ctx context.Context, policyID string, in PolicyDocument, opts ...CallOption) (*PolicyDocumentWriteResult, *Response, error) {
	payload := policyDocumentUpdatePayload{Rules: in.Rules, Version: in.Version}
	var out PolicyDocumentWriteResult
	resp, err := s.client.doAPI(ctx, http.MethodPut, []string{"credential-type-policies", "policies", policyID}, nil, payload, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// DeleteCredentialTypePolicyDocument permanently deletes a credential type policy document (Enterprise).
// This operation deletes policy data and is never retried automatically unless
// [WithIdempotencyKey] is supplied.
func (s *PoliciesService) DeleteCredentialTypePolicyDocument(ctx context.Context, policyID string, opts ...CallOption) (*Response, error) {
	return s.client.doAPI(ctx, http.MethodDelete, []string{"credential-type-policies", "policies", policyID}, nil, nil, nil, opts...)
}

// GetCredentialTypeProjectPolicy retrieves the effective credential type policy for a project (Enterprise).
func (s *PoliciesService) GetCredentialTypeProjectPolicy(ctx context.Context, projectID string) (*PolicyEffective, *Response, error) {
	var out PolicyEffective
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"credential-type-policies", "projects", projectID}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// PutCredentialTypeProjectPolicy updates the credential type policy for a project (Enterprise).
func (s *PoliciesService) PutCredentialTypeProjectPolicy(ctx context.Context, projectID string, in PolicyEffective, opts ...CallOption) (*PolicyEffective, *Response, error) {
	payload := policyEffectiveWritePayload{DefaultAction: in.DefaultAction, Rules: in.Rules, Version: in.Version}
	var out PolicyEffective
	resp, err := s.client.doAPI(ctx, http.MethodPut, []string{"credential-type-policies", "projects", projectID}, nil, payload, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetCredentialTypePolicyAttachments retrieves credential type policy attachments for a scope (Enterprise).
func (s *PoliciesService) GetCredentialTypePolicyAttachments(ctx context.Context, scopeID string) (*PolicyAttachments, *Response, error) {
	var out PolicyAttachments
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"credential-type-policies", "scopes", scopeID, "attachments"}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ReplaceCredentialTypePolicyAttachments replaces credential type policy attachments for a scope (Enterprise).
func (s *PoliciesService) ReplaceCredentialTypePolicyAttachments(ctx context.Context, scopeID string, in PolicyAttachments, opts ...CallOption) (*PolicyAttachments, *Response, error) {
	payload := buildPolicyAttachmentsWritePayload(in)
	var out PolicyAttachments
	resp, err := s.client.doAPI(ctx, http.MethodPut, []string{"credential-type-policies", "scopes", scopeID, "attachments"}, nil, payload, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}
