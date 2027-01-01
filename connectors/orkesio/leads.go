package orkesio

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"strconv"
	"time"
)

// LeadsService manages Orkesio CRM leads, custom lead fields, and lead tags.
type LeadsService struct {
	// client is the parent HTTP client.
	client *Client
}

// LeadIdentity links a [Lead] to a channel-specific contact identifier.
type LeadIdentity struct {
	// Channel identifies the messaging channel (for example, "whatsapp").
	Channel string `json:"channel,omitempty"`
	// ID is the channel-specific contact identifier.
	ID string `json:"id,omitempty"`
	// Username is the channel username, when available.
	Username string `json:"username,omitempty"`
}

// LeadFieldDefinition describes a custom CRM lead field (field01..field20).
type LeadFieldDefinition struct {
	// Key is the fixed slot key ("field01" through "field20").
	Key string `json:"key"`
	// Name is the human-readable display name assigned to the slot.
	Name string `json:"name,omitempty"`
}

// Lead represents a CRM lead in Orkesio.
type Lead struct {
	// ID is the opaque CRM lead identifier.
	ID string `json:"id"`
	// Phone is the lead phone number.
	Phone string `json:"phone,omitempty"`
	// LID is the WhatsApp linked identifier, when available.
	LID string `json:"lid,omitempty"`
	// Name is the short display name.
	Name string `json:"name,omitempty"`
	// FullName is the full name.
	FullName string `json:"full_name,omitempty"`
	// Email is the email address.
	Email string `json:"email,omitempty"`
	// Document is the tax/identity document string.
	Document string `json:"document,omitempty"`
	// Status is the CRM funnel stage.
	Status string `json:"status,omitempty"`
	// Tags lists CRM tag names or IDs.
	Tags []string `json:"tags,omitempty"`
	// Notes holds Orkesio CRM notes.
	Notes string `json:"notes,omitempty"`
	// Fields holds custom CRM field values keyed by field key.
	Fields map[string]string `json:"fields,omitempty"`
	// KanbanOrder is the lead's ordering position inside its kanban column.
	KanbanOrder int `json:"kanban_order,omitempty"`
	// Identities lists linked contact identities across channels/inboxes.
	Identities []LeadIdentity `json:"identities,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [Lead] fields and preserves unknown JSON keys in Extra.
func (l *Lead) UnmarshalJSON(data []byte) error {
	type alias Lead
	return unmarshalWithExtra(data, (*alias)(l), &l.Extra)
}

// MarshalJSON encodes known [Lead] fields merged with unknown fields preserved in Extra.
func (l Lead) MarshalJSON() ([]byte, error) {
	type alias Lead
	return marshalWithExtra(alias(l), l.Extra)
}

// LeadTag represents a CRM tag or kanban column.
type LeadTag struct {
	// ID is the tag identifier.
	ID string `json:"id"`
	// Name is the tag display name.
	Name string `json:"name"`
	// Kanban reports whether the tag is a kanban column.
	Kanban bool `json:"kanban,omitempty"`
	// KanbanOrder is the column display order.
	KanbanOrder int `json:"kanban_order,omitempty"`
	// Board is the kanban board name.
	Board string `json:"board,omitempty"`
	// CreatedAt is the creation timestamp.
	CreatedAt *time.Time `json:"created_at,omitempty"`
	// UpdatedAt is the last-update timestamp.
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [LeadTag] fields and preserves unknown JSON keys in Extra.
func (l *LeadTag) UnmarshalJSON(data []byte) error {
	type alias LeadTag
	return unmarshalWithExtra(data, (*alias)(l), &l.Extra)
}

// MarshalJSON encodes known [LeadTag] fields merged with unknown fields preserved in Extra.
func (l LeadTag) MarshalJSON() ([]byte, error) {
	type alias LeadTag
	return marshalWithExtra(alias(l), l.Extra)
}

// LeadTagCreateParams configures [LeadsService.CreateTag].
type LeadTagCreateParams struct {
	// Name is the tag display name.
	Name string `json:"name"`
	// Kanban marks the tag as a kanban column when non-nil.
	Kanban *bool `json:"kanban,omitempty"`
	// KanbanOrder sets the column order when non-nil.
	KanbanOrder *int `json:"kanban_order,omitempty"`
	// Board sets the kanban board name.
	Board string `json:"board,omitempty"`
}

// LeadTagUpdateParams configures [LeadsService.UpdateTag] (PATCH /leads/tags).
type LeadTagUpdateParams struct {
	// TagID identifies the tag to update (sent in the JSON body).
	TagID string `json:"tag_id"`
	// Name updates the tag display name when non-nil.
	Name *string `json:"name,omitempty"`
	// Kanban updates kanban visibility when non-nil.
	Kanban *bool `json:"kanban,omitempty"`
	// KanbanOrder updates the column order when non-nil.
	KanbanOrder *int `json:"kanban_order,omitempty"`
	// Board updates the board name when non-nil.
	Board *string `json:"board,omitempty"`
}

// LeadListParams configures [LeadsService.List] and [LeadsService.All].
type LeadListParams struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Search filters leads by text query.
	Search string
	// Status filters by funnel status.
	Status string
	// Tag filters by tag.
	Tag string
	// Board filters by kanban board.
	Board string
	// Sort sets sort order.
	Sort string
	// Filter sets an advanced filter expression.
	Filter string
	// Match sets the filter match mode.
	Match string
	// Total requests total count calculation when true.
	Total *bool
}

// LeadUpdateParams configures [LeadsService.Update] (PATCH /leads).
type LeadUpdateParams struct {
	// LeadID identifies the lead to update (sent in the JSON body).
	LeadID string `json:"lead_id,omitempty"`
	// ChatID alternatively identifies the lead by direct chat_id.
	ChatID string `json:"chat_id,omitempty"`
	// Name updates the short name when non-nil.
	Name *string `json:"name,omitempty"`
	// FullName updates the full name when non-nil.
	FullName *string `json:"full_name,omitempty"`
	// Email updates the email address when non-nil.
	Email *string `json:"email,omitempty"`
	// Document updates the document string when non-nil.
	Document *string `json:"document,omitempty"`
	// Status updates the funnel stage when non-nil.
	Status *string `json:"status,omitempty"`
	// Tags replaces CRM tags when non-nil.
	Tags []string `json:"tags,omitempty"`
	// Notes updates CRM notes when non-nil.
	Notes *string `json:"notes,omitempty"`
	// Fields updates custom CRM field values keyed by field key (field01..field20).
	Fields map[string]string `json:"fields,omitempty"`
	// KanbanOrder updates the lead's ordering position when non-nil.
	KanbanOrder *int `json:"kanban_order,omitempty"`
}

// leadFieldsResponse models GET/PATCH /leads/fields.
type leadFieldsResponse struct {
	// Fields holds the custom lead field definitions.
	Fields []LeadFieldDefinition `json:"fields"`
}

// leadTagsListResponse models GET /leads/tags.
type leadTagsListResponse struct {
	// Tags holds the list of CRM tags.
	Tags []LeadTag `json:"tags"`
}

// leadListResponse models GET /leads.
type leadListResponse struct {
	// Leads holds the returned page of CRM leads.
	Leads []Lead `json:"leads"`
	// NextCursor is the opaque cursor for the next page.
	NextCursor string `json:"next_cursor,omitempty"`
	// Total is the total count when requested via total=true.
	Total *int `json:"total,omitempty"`
	// TotalCapped reports whether Total was capped.
	TotalCapped bool `json:"total_capped,omitempty"`
}

// GetFields returns custom CRM lead field names (GET /leads/fields).
func (s *LeadsService) GetFields(ctx context.Context) ([]LeadFieldDefinition, *Response, error) {
	var out leadFieldsResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"leads", "fields"},
		auth:         authInbox,
	}, &out)
	return out.Fields, resp, err
}

// UpdateFields updates custom CRM lead field names (PATCH /leads/fields).
// This operation is never retried automatically.
func (s *LeadsService) UpdateFields(ctx context.Context, fields map[string]string) ([]LeadFieldDefinition, *Response, error) {
	var out leadFieldsResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"leads", "fields"},
		body:         map[string]any{"fields": fields},
		auth:         authInbox,
	}, &out)
	return out.Fields, resp, err
}

// ListTags returns all CRM lead tags (GET /leads/tags).
func (s *LeadsService) ListTags(ctx context.Context) ([]LeadTag, *Response, error) {
	var out leadTagsListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"leads", "tags"},
		auth:         authInbox,
	}, &out)
	return out.Tags, resp, err
}

// CreateTag creates a new CRM lead tag (POST /leads/tags).
// This operation is never retried automatically.
func (s *LeadsService) CreateTag(ctx context.Context, params LeadTagCreateParams) (LeadTag, *Response, error) {
	var out LeadTag
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"leads", "tags"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// UpdateTag updates a CRM lead tag (PATCH /leads/tags). The tag_id is sent in
// the JSON body. This operation is never retried automatically.
func (s *LeadsService) UpdateTag(ctx context.Context, params LeadTagUpdateParams) (LeadTag, *Response, error) {
	var out LeadTag
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"leads", "tags"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// DeleteTag deletes a CRM lead tag (DELETE /leads/tags/{tag_id}).
// Warning: deletes the tag and is never retried automatically.
func (s *LeadsService) DeleteTag(ctx context.Context, tagID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"leads", "tags", tagID},
		auth:         authInbox,
	}, nil)
}

// Get returns a single CRM lead by ID (GET /leads/{lead_id}).
func (s *LeadsService) Get(ctx context.Context, leadID string) (Lead, *Response, error) {
	var out Lead
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"leads", leadID},
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// List returns a cursor-paginated page of CRM leads (GET /leads).
func (s *LeadsService) List(ctx context.Context, params LeadListParams) (Page[Lead], *Response, error) {
	q := params.toQuery()
	if params.Search != "" {
		q.Set("search", params.Search)
	}
	if params.Status != "" {
		q.Set("status", params.Status)
	}
	if params.Tag != "" {
		q.Set("tag", params.Tag)
	}
	if params.Board != "" {
		q.Set("board", params.Board)
	}
	if params.Sort != "" {
		q.Set("sort", params.Sort)
	}
	if params.Filter != "" {
		q.Set("filter", params.Filter)
	}
	if params.Match != "" {
		q.Set("match", params.Match)
	}
	if params.Total != nil {
		q.Set("total", strconv.FormatBool(*params.Total))
	}
	var raw leadListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"leads"},
		query:        q,
		auth:         authInbox,
	}, &raw)
	return Page[Lead]{Items: raw.Leads, NextCursor: raw.NextCursor, Total: raw.Total, TotalCapped: raw.TotalCapped}, resp, err
}

// All returns an iterator over all CRM leads matching params (GET /leads).
func (s *LeadsService) All(ctx context.Context, params LeadListParams) iter.Seq2[Lead, error] {
	return paginate(ctx, params.ListOptions, func(ctx context.Context, lo ListOptions) (Page[Lead], error) {
		p := params
		p.ListOptions = lo
		page, _, err := s.List(ctx, p)
		return page, err
	})
}

// Update updates a CRM lead (PATCH /leads). The lead_id or chat_id is sent in
// the JSON body. This operation is never retried automatically.
func (s *LeadsService) Update(ctx context.Context, params LeadUpdateParams) (Lead, *Response, error) {
	var out Lead
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"leads"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}
