package n8n

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
)

// AIPreferencesService provides CRUD operations on n8n AI preferences.
type AIPreferencesService struct {
	// client is the owning SDK client.
	client *Client
}

// AIPreference represents an AI preference rule scoped to a user, project, or
// instance.
type AIPreference struct {
	// ID is the unique preference UUID.
	ID string `json:"id,omitempty"`
	// Scope is the preference scope ("user", "project", or "instance").
	Scope string `json:"scope"`
	// Content is the preference instruction text.
	Content string `json:"content"`
	// ProjectID is the owning project ID when Scope is "project".
	ProjectID Nullable[string] `json:"projectId,omitzero"`
	// UserID is the owning user UUID when Scope is "user".
	UserID Nullable[string] `json:"userId,omitzero"`
	// Source indicates how the preference was created ("ui", "aia", "mcp", "api", "import").
	Source string `json:"source,omitempty"`
	// CreatedAt is the creation timestamp string.
	CreatedAt string `json:"createdAt,omitempty"`
	// UpdatedAt is the last update timestamp string.
	UpdatedAt string `json:"updatedAt,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes an [AIPreference] and preserves unknown fields in Extra.
func (p *AIPreference) UnmarshalJSON(data []byte) error {
	type alias AIPreference
	return unmarshalWithExtra(data, (*alias)(p), &p.Extra)
}

// MarshalJSON encodes an [AIPreference] including any unknown fields preserved in Extra.
func (p AIPreference) MarshalJSON() ([]byte, error) {
	type alias AIPreference
	return marshalWithExtra(alias(p), p.Extra)
}

// AIPreferenceListOptions configures [AIPreferencesService.List] and
// [AIPreferencesService.All].
type AIPreferenceListOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Scope filters preferences by scope ("user", "project", or "instance").
	Scope string
	// ProjectID filters preferences belonging to a specific project.
	ProjectID string
}

// toQuery converts AIPreferenceListOptions into URL query parameters.
func (o AIPreferenceListOptions) toQuery() url.Values {
	q := o.ListOptions.toQuery()
	if o.Scope != "" {
		q.Set("scope", o.Scope)
	}
	if o.ProjectID != "" {
		q.Set("projectId", o.ProjectID)
	}
	return q
}

// List returns a single page of AI preferences.
func (s *AIPreferencesService) List(ctx context.Context, opts AIPreferenceListOptions) (Page[AIPreference], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[AIPreference]{}, nil, err
	}
	var out Page[AIPreference]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"ai-preferences"}, opts.toQuery(), nil, &out)
	return out, resp, err
}

// All returns an iterator over all AI preferences matching opts.
func (s *AIPreferencesService) All(ctx context.Context, opts AIPreferenceListOptions) iter.Seq2[AIPreference, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, lo ListOptions) (Page[AIPreference], error) {
		cur := opts
		cur.ListOptions = lo
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// aiPreferenceWritePayload holds only the writable fields accepted by
// POST /ai-preferences and PUT /ai-preferences/{aiPreferenceId}.
type aiPreferenceWritePayload struct {
	// Scope is the preference scope ("user", "project", or "instance").
	Scope string `json:"scope"`
	// Content is the preference instruction text.
	Content string `json:"content"`
	// ProjectID is the owning project ID when Scope is "project".
	ProjectID Nullable[string] `json:"projectId,omitzero"`
	// UserID is the owning user UUID when Scope is "user".
	UserID Nullable[string] `json:"userId,omitzero"`
}

// Create creates a new AI preference. Read-only fields and Extra on in are omitted.
func (s *AIPreferencesService) Create(ctx context.Context, in AIPreference, opts ...CallOption) (*AIPreference, *Response, error) {
	payload := aiPreferenceWritePayload{
		Scope:     in.Scope,
		Content:   in.Content,
		ProjectID: in.ProjectID,
		UserID:    in.UserID,
	}
	var out AIPreference
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"ai-preferences"}, nil, payload, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Get retrieves an AI preference by UUID.
func (s *AIPreferencesService) Get(ctx context.Context, aiPreferenceID string) (*AIPreference, *Response, error) {
	var out AIPreference
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"ai-preferences", aiPreferenceID}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Update replaces an existing AI preference by UUID. Read-only fields and
// Extra on in are omitted.
func (s *AIPreferencesService) Update(ctx context.Context, aiPreferenceID string, in AIPreference, opts ...CallOption) (*AIPreference, *Response, error) {
	payload := aiPreferenceWritePayload{
		Scope:     in.Scope,
		Content:   in.Content,
		ProjectID: in.ProjectID,
		UserID:    in.UserID,
	}
	var out AIPreference
	resp, err := s.client.doAPI(ctx, http.MethodPut, []string{"ai-preferences", aiPreferenceID}, nil, payload, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Delete permanently deletes an AI preference by UUID. This operation deletes
// data and is never retried automatically unless [WithIdempotencyKey] is
// supplied.
func (s *AIPreferencesService) Delete(ctx context.Context, aiPreferenceID string, opts ...CallOption) (*Response, error) {
	return s.client.doAPI(ctx, http.MethodDelete, []string{"ai-preferences", aiPreferenceID}, nil, nil, nil, opts...)
}
