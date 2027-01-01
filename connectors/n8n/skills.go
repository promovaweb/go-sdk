package n8n

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
)

// SkillsService provides CRUD operations on n8n Skills. Available in n8n v3+.
type SkillsService struct {
	// client is the owning SDK client.
	client *Client
}

// SkillReference represents a reference file attached to a [Skill].
type SkillReference struct {
	// Path is the relative file path of the reference.
	Path string `json:"path"`
	// Content is the file content (plain text or base64 when IsBinary is true).
	Content string `json:"content"`
	// IsBinary indicates whether Content is binary data.
	IsBinary bool `json:"isBinary,omitempty"`
}

// Skill represents an n8n Skill (v3+).
type Skill struct {
	// ID is the unique skill identifier.
	ID string `json:"id,omitempty"`
	// Name is the skill display name.
	Name string `json:"name"`
	// Description explains what the skill does.
	Description string `json:"description"`
	// Instructions holds the skill instructions text.
	Instructions string `json:"instructions,omitempty"`
	// Scope is the visibility scope ("project" or "instance").
	Scope string `json:"scope,omitempty"`
	// ProjectID is the owning project identifier when Scope is "project".
	ProjectID Nullable[string] `json:"projectId,omitzero"`
	// Source indicates how the skill was created ("ui", "agent", "mcp", "assistant", "import", "github", "api").
	Source string `json:"source,omitempty"`
	// AvailableToAssistant exposes the skill to the n8n assistant when true.
	AvailableToAssistant bool `json:"availableToAssistant,omitempty"`
	// AvailableToMCP exposes the skill via MCP when true.
	AvailableToMCP bool `json:"availableToMCP,omitempty"`
	// LatestVersion is the latest sequential version number.
	LatestVersion int `json:"latestVersion,omitempty"`
	// SkillHash is the content hash of the skill.
	SkillHash string `json:"skillHash,omitempty"`
	// References holds optional reference files attached to the skill.
	References []SkillReference `json:"references,omitempty"`
	// CreatedAt is the creation timestamp string.
	CreatedAt string `json:"createdAt,omitempty"`
	// UpdatedAt is the last update timestamp string.
	UpdatedAt string `json:"updatedAt,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a [Skill] and preserves unknown fields in Extra.
func (s *Skill) UnmarshalJSON(data []byte) error {
	type alias Skill
	return unmarshalWithExtra(data, (*alias)(s), &s.Extra)
}

// MarshalJSON encodes a [Skill] including any unknown fields preserved in Extra.
func (s Skill) MarshalJSON() ([]byte, error) {
	type alias Skill
	return marshalWithExtra(alias(s), s.Extra)
}

// SkillListOptions configures [SkillsService.List] and [SkillsService.All].
type SkillListOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// ProjectID filters skills belonging to a specific project.
	ProjectID string
}

// toQuery converts SkillListOptions into URL query parameters.
func (o SkillListOptions) toQuery() url.Values {
	q := o.ListOptions.toQuery()
	if o.ProjectID != "" {
		q.Set("projectId", o.ProjectID)
	}
	return q
}

// List returns a single page of skills (n8n v3+).
func (s *SkillsService) List(ctx context.Context, opts SkillListOptions) (Page[Skill], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[Skill]{}, nil, err
	}
	var out Page[Skill]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"skills"}, opts.toQuery(), nil, &out)
	return out, resp, err
}

// All returns an iterator over all skills matching opts (n8n v3+).
func (s *SkillsService) All(ctx context.Context, opts SkillListOptions) iter.Seq2[Skill, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, lo ListOptions) (Page[Skill], error) {
		cur := opts
		cur.ListOptions = lo
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// skillCreatePayload holds only the writable fields accepted by POST /skills.
type skillCreatePayload struct {
	// Name is the skill display name.
	Name string `json:"name"`
	// Description explains what the skill does.
	Description string `json:"description"`
	// Instructions holds the skill instructions text.
	Instructions string `json:"instructions,omitempty"`
	// Scope is the visibility scope ("project" or "instance").
	Scope string `json:"scope,omitempty"`
	// ProjectID is the owning project identifier when Scope is "project".
	ProjectID Nullable[string] `json:"projectId,omitzero"`
	// AvailableToAssistant exposes the skill to the n8n assistant when true.
	AvailableToAssistant bool `json:"availableToAssistant,omitempty"`
	// AvailableToMCP exposes the skill via MCP when true.
	AvailableToMCP bool `json:"availableToMCP,omitempty"`
	// References holds optional reference files attached to the skill.
	References []SkillReference `json:"references,omitempty"`
}

// Create creates a new skill (n8n v3+). Read-only fields and Extra on in are omitted.
func (s *SkillsService) Create(ctx context.Context, in Skill, opts ...CallOption) (*Skill, *Response, error) {
	payload := skillCreatePayload{
		Name:                 in.Name,
		Description:          in.Description,
		Instructions:         in.Instructions,
		Scope:                in.Scope,
		ProjectID:            in.ProjectID,
		AvailableToAssistant: in.AvailableToAssistant,
		AvailableToMCP:       in.AvailableToMCP,
		References:           in.References,
	}
	var out Skill
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"skills"}, nil, payload, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Get retrieves a skill by ID (n8n v3+).
func (s *SkillsService) Get(ctx context.Context, skillID string) (*Skill, *Response, error) {
	var out Skill
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"skills", skillID}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Update replaces an existing skill by ID (n8n v3+). Root Extra fields on in
// are omitted because the OpenAPI write schema forbids additional properties.
func (s *SkillsService) Update(ctx context.Context, skillID string, in Skill, opts ...CallOption) (*Skill, *Response, error) {
	type skillWrite Skill
	var out Skill
	resp, err := s.client.doAPI(ctx, http.MethodPut, []string{"skills", skillID}, nil, skillWrite(in), &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Delete permanently deletes a skill by ID (n8n v3+). This operation deletes
// data and is never retried automatically unless [WithIdempotencyKey] is
// supplied.
func (s *SkillsService) Delete(ctx context.Context, skillID string, opts ...CallOption) (*Response, error) {
	return s.client.doAPI(ctx, http.MethodDelete, []string{"skills", skillID}, nil, nil, nil, opts...)
}
