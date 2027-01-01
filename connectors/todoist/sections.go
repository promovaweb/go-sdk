package todoist

import (
	"context"
	"errors"
	"iter"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// SectionsService provides access to all 9 Todoist API v1 section endpoints.
type SectionsService struct {
	// client is the parent Todoist API client.
	client *Client
}

// Section represents a project section returned by Todoist API v1 endpoints.
type Section struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the opaque base32 section identifier.
	ID string `json:"id"`
	// UserID is the identifier of the section owner.
	UserID string `json:"user_id"`
	// ProjectID is the identifier of the parent project.
	ProjectID string `json:"project_id"`
	// Name is the section title.
	Name string `json:"name"`
	// Description is the optional section description.
	Description string `json:"description,omitempty"`
	// SectionOrder is the integer section position returned by Sync/import views.
	SectionOrder int `json:"section_order,omitempty"`
	// OrderKey is the fractional indexing sort key.
	OrderKey string `json:"order_key,omitempty"`
	// IsArchived reports whether the section is archived.
	IsArchived bool `json:"is_archived"`
	// IsCollapsed reports whether the section is collapsed in the UI.
	IsCollapsed bool `json:"is_collapsed"`
	// IsDeleted reports whether the section is deleted.
	IsDeleted bool `json:"is_deleted"`
	// AddedAt is the RFC 3339 creation timestamp.
	AddedAt string `json:"added_at"`
	// UpdatedAt is the RFC 3339 last update timestamp.
	UpdatedAt string `json:"updated_at,omitempty"`
	// ArchivedAt is the RFC 3339 archive timestamp, if archived.
	ArchivedAt string `json:"archived_at,omitempty"`
}

// UnmarshalJSON decodes a [Section] while preserving unknown JSON fields.
func (s *Section) UnmarshalJSON(data []byte) error {
	type alias Section
	return unmarshalWithUnknown(data, (*alias)(s), &s.ExtraFields)
}

// MarshalJSON encodes s while preserving any unknown JSON fields.
func (s Section) MarshalJSON() ([]byte, error) {
	type alias Section
	return marshalWithUnknown(alias(s), s.ExtraFields)
}

// SectionListOptions configures [SectionsService.List] and
// [SectionsService.All].
type SectionListOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// ProjectID optionally filters sections by project ID.
	ProjectID string
	// WorkspaceID optionally filters sections by workspace ID.
	WorkspaceID *int64
	// PublicKey is an optional public project sharing key.
	PublicKey string
}

// toQuery encodes o into URL query parameters.
func (o SectionListOptions) toQuery() url.Values {
	q := url.Values{}
	o.applyQuery(q)
	if o.ProjectID != "" {
		q.Set("project_id", o.ProjectID)
	}
	if o.WorkspaceID != nil {
		q.Set("workspace_id", strconv.FormatInt(*o.WorkspaceID, 10))
	}
	if o.PublicKey != "" {
		q.Set("public_key", o.PublicKey)
	}
	return q
}

// SectionCreate is the request body for [SectionsService.Create].
type SectionCreate struct {
	// Name is the section name (required).
	Name string `json:"name"`
	// ProjectID is the parent project ID (required).
	ProjectID string `json:"project_id"`
	// Description is an optional section description.
	Description string `json:"description,omitempty"`
	// OrderKey is an optional fractional indexing sort key.
	OrderKey string `json:"order_key,omitempty"`
}

// SectionUpdate is the request body for [SectionsService.Update].
type SectionUpdate struct {
	// Name updates the section name.
	Name Optional[string] `json:"name,omitzero"`
	// Description updates or clears the section description.
	Description Optional[string] `json:"description,omitzero"`
	// IsCollapsed updates whether the section is collapsed.
	IsCollapsed Optional[bool] `json:"is_collapsed,omitzero"`
	// OrderKey updates the fractional indexing sort key.
	OrderKey Optional[string] `json:"order_key,omitzero"`
}

// SectionGetOptions configures optional query parameters for
// [SectionsService.Get].
type SectionGetOptions struct {
	// PublicKey is an optional public project sharing key.
	PublicKey string
}

// SectionSearchOptions configures [SectionsService.Search].
type SectionSearchOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// Query is the search text (required).
	Query string
	// ProjectID optionally restricts search to a project.
	ProjectID string
	// WorkspaceID optionally restricts search to a workspace.
	WorkspaceID *int64
}

// SectionArchivedOptions configures [SectionsService.ListArchived].
type SectionArchivedOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// ProjectID is the project ID whose archived sections are listed (required).
	ProjectID string
	// LastSeenID is an optional pagination marker from a previous call.
	LastSeenID string
}

// SectionCompletedInfo reports completed task counts for an archived section.
type SectionCompletedInfo struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// SectionID is the archived section ID.
	SectionID string `json:"section_id"`
	// CompletedItems is the number of completed tasks in the section.
	CompletedItems int `json:"completed_items"`
}

// UnmarshalJSON decodes [SectionCompletedInfo] while preserving unknown fields.
func (c *SectionCompletedInfo) UnmarshalJSON(data []byte) error {
	type alias SectionCompletedInfo
	return unmarshalWithUnknown(data, (*alias)(c), &c.ExtraFields)
}

// MarshalJSON encodes c while preserving any unknown JSON fields.
func (c SectionCompletedInfo) MarshalJSON() ([]byte, error) {
	type alias SectionCompletedInfo
	return marshalWithUnknown(alias(c), c.ExtraFields)
}

// SectionArchivedResponse is returned by [SectionsService.ListArchived].
type SectionArchivedResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Sections contains the archived sections in this page.
	Sections []Section `json:"sections"`
	// CompletedInfo reports completed task counts per archived section.
	CompletedInfo []SectionCompletedInfo `json:"completed_info,omitempty"`
	// HasMore reports whether more archived sections exist.
	HasMore bool `json:"has_more"`
	// NextCursor is the opaque pagination cursor for the next page.
	NextCursor string `json:"next_cursor,omitempty"`
	// Total is the total number of archived sections.
	Total int `json:"total"`
}

// UnmarshalJSON decodes a [SectionArchivedResponse] while preserving unknown fields.
func (r *SectionArchivedResponse) UnmarshalJSON(data []byte) error {
	type alias SectionArchivedResponse
	return unmarshalWithUnknown(data, (*alias)(r), &r.ExtraFields)
}

// MarshalJSON encodes r while preserving any unknown JSON fields.
func (r SectionArchivedResponse) MarshalJSON() ([]byte, error) {
	type alias SectionArchivedResponse
	return marshalWithUnknown(alias(r), r.ExtraFields)
}

// List returns a single page of active sections (GET /api/v1/sections).
func (s *SectionsService) List(ctx context.Context, opts SectionListOptions) (Page[Section], *Response, error) {
	var page Page[Section]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "sections"},
		query:        opts.toQuery(),
	}, &page)
	return page, resp, err
}

// All iterates over every active section matching opts across all pages.
func (s *SectionsService) All(ctx context.Context, opts SectionListOptions) iter.Seq2[Section, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, lo ListOptions) (Page[Section], error) {
		cur := opts
		cur.ListOptions = lo
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// Create creates a new section (POST /api/v1/sections). Never retries
// automatically.
func (s *SectionsService) Create(ctx context.Context, params SectionCreate) (Section, *Response, error) {
	if strings.TrimSpace(params.Name) == "" {
		return Section{}, nil, errors.New("todoist: section name is required")
	}
	if strings.TrimSpace(params.ProjectID) == "" {
		return Section{}, nil, errors.New("todoist: section project_id is required")
	}
	var out Section
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "sections"},
		body:         params,
	}, &out)
	return out, resp, err
}

// ListArchived returns archived sections for a project
// (GET /api/v1/sections/archived).
func (s *SectionsService) ListArchived(ctx context.Context, opts SectionArchivedOptions) (SectionArchivedResponse, *Response, error) {
	if strings.TrimSpace(opts.ProjectID) == "" {
		return SectionArchivedResponse{}, nil, errors.New("todoist: project_id is required")
	}
	q := url.Values{"project_id": []string{opts.ProjectID}}
	opts.applyQuery(q)
	if opts.LastSeenID != "" {
		q.Set("last_seen_id", opts.LastSeenID)
	}
	var out SectionArchivedResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "sections", "archived"},
		query:        q,
	}, &out)
	return out, resp, err
}

// Search searches sections by name (GET /api/v1/sections/search).
func (s *SectionsService) Search(ctx context.Context, opts SectionSearchOptions) (Page[Section], *Response, error) {
	if strings.TrimSpace(opts.Query) == "" {
		return Page[Section]{}, nil, errors.New("todoist: section search query is required")
	}
	q := url.Values{"query": []string{opts.Query}}
	opts.applyQuery(q)
	if opts.ProjectID != "" {
		q.Set("project_id", opts.ProjectID)
	}
	if opts.WorkspaceID != nil {
		q.Set("workspace_id", strconv.FormatInt(*opts.WorkspaceID, 10))
	}
	var page Page[Section]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "sections", "search"},
		query:        q,
	}, &page)
	return page, resp, err
}

// Get retrieves a section by ID (GET /api/v1/sections/{section_id}).
func (s *SectionsService) Get(ctx context.Context, sectionID string, opts ...SectionGetOptions) (Section, *Response, error) {
	if err := validatePathSegment(sectionID); err != nil {
		return Section{}, nil, err
	}
	var q url.Values
	if len(opts) > 0 && opts[0].PublicKey != "" {
		q = url.Values{"public_key": []string{opts[0].PublicKey}}
	}
	var out Section
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "sections", sectionID},
		query:        q,
	}, &out)
	return out, resp, err
}

// Update modifies a section (POST /api/v1/sections/{section_id}). Never
// retries automatically.
func (s *SectionsService) Update(ctx context.Context, sectionID string, params SectionUpdate) (Section, *Response, error) {
	if err := validatePathSegment(sectionID); err != nil {
		return Section{}, nil, err
	}
	var out Section
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "sections", sectionID},
		body:         params,
	}, &out)
	return out, resp, err
}

// Delete permanently deletes a section and its tasks
// (DELETE /api/v1/sections/{section_id}).
//
// Destructive operation: permanently deletes data and never retries
// automatically after failure.
func (s *SectionsService) Delete(ctx context.Context, sectionID string) (*Response, error) {
	if err := validatePathSegment(sectionID); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "sections", sectionID},
	}, nil)
}

// Archive archives a section (POST /api/v1/sections/{section_id}/archive).
// Never retries automatically.
func (s *SectionsService) Archive(ctx context.Context, sectionID string) (Section, *Response, error) {
	if err := validatePathSegment(sectionID); err != nil {
		return Section{}, nil, err
	}
	var out Section
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "sections", sectionID, "archive"},
	}, &out)
	return out, resp, err
}

// Unarchive restores an archived section
// (POST /api/v1/sections/{section_id}/unarchive). Never retries automatically.
func (s *SectionsService) Unarchive(ctx context.Context, sectionID string) (Section, *Response, error) {
	if err := validatePathSegment(sectionID); err != nil {
		return Section{}, nil, err
	}
	var out Section
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "sections", sectionID, "unarchive"},
	}, &out)
	return out, resp, err
}
