package n8n

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
)

// VariablesService provides CRUD operations on n8n instance and project
// variables. Requires a paid n8n Enterprise license.
type VariablesService struct {
	// client is the owning SDK client.
	client *Client
}

// Variable represents an n8n custom variable.
type Variable struct {
	// ID is the unique variable identifier.
	ID string `json:"id,omitempty"`
	// Key is the variable name referenced in expressions ($vars.<key>).
	Key string `json:"key"`
	// Value is the variable value.
	Value string `json:"value"`
	// Type is the variable type (typically "string").
	Type string `json:"type,omitempty"`
	// ProjectID optionally scopes the variable to a specific project.
	ProjectID Nullable[string] `json:"projectId,omitzero"`
	// Project holds embedded project metadata when returned by list endpoints.
	Project *Project `json:"project,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a [Variable] and preserves unknown fields in Extra.
func (v *Variable) UnmarshalJSON(data []byte) error {
	type alias Variable
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes a [Variable] including any unknown fields preserved in Extra.
func (v Variable) MarshalJSON() ([]byte, error) {
	type alias Variable
	return marshalWithExtra(alias(v), v.Extra)
}

// VariableListOptions configures [VariablesService.List] and
// [VariablesService.All].
type VariableListOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// ProjectID filters variables belonging to a specific project.
	ProjectID string
	// State filters variables by state (for example, "empty").
	State string
}

// toQuery converts VariableListOptions into URL query parameters.
func (o VariableListOptions) toQuery() url.Values {
	q := o.ListOptions.toQuery()
	if o.ProjectID != "" {
		q.Set("projectId", o.ProjectID)
	}
	if o.State != "" {
		q.Set("state", o.State)
	}
	return q
}

// List returns a single page of variables. Requires a paid n8n Enterprise
// license.
func (s *VariablesService) List(ctx context.Context, opts VariableListOptions) (Page[Variable], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[Variable]{}, nil, err
	}
	var out Page[Variable]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"variables"}, opts.toQuery(), nil, &out)
	return out, resp, err
}

// All returns an iterator over all variables matching opts. Requires a paid n8n
// Enterprise license.
func (s *VariablesService) All(ctx context.Context, opts VariableListOptions) iter.Seq2[Variable, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, lo ListOptions) (Page[Variable], error) {
		cur := opts
		cur.ListOptions = lo
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// variableWritePayload holds only the writable fields accepted by
// POST /variables and PUT /variables/{id} (excluding readOnly id, type, project,
// and Extra).
type variableWritePayload struct {
	// Key is the variable name referenced in expressions ($vars.<key>).
	Key string `json:"key"`
	// Value is the variable value.
	Value string `json:"value"`
	// ProjectID optionally scopes the variable to a specific project.
	ProjectID Nullable[string] `json:"projectId,omitzero"`
}

// Create creates a new variable. Requires a paid n8n Enterprise license.
// Read-only fields and Extra on in are omitted.
func (s *VariablesService) Create(ctx context.Context, in Variable, opts ...CallOption) (*Response, error) {
	payload := variableWritePayload{Key: in.Key, Value: in.Value, ProjectID: in.ProjectID}
	return s.client.doAPI(ctx, http.MethodPost, []string{"variables"}, nil, payload, nil, opts...)
}

// Update updates an existing variable by ID. Requires a paid n8n Enterprise
// license. Read-only fields and Extra on in are omitted.
func (s *VariablesService) Update(ctx context.Context, id string, in Variable, opts ...CallOption) (*Response, error) {
	payload := variableWritePayload{Key: in.Key, Value: in.Value, ProjectID: in.ProjectID}
	return s.client.doAPI(ctx, http.MethodPut, []string{"variables", id}, nil, payload, nil, opts...)
}

// Delete permanently deletes a variable by ID. Requires a paid n8n Enterprise
// license. This operation deletes data and is never retried automatically
// unless [WithIdempotencyKey] is supplied.
func (s *VariablesService) Delete(ctx context.Context, id string, opts ...CallOption) (*Response, error) {
	return s.client.doAPI(ctx, http.MethodDelete, []string{"variables", id}, nil, nil, nil, opts...)
}
