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

// LabelsService provides access to all 9 Todoist API v1 label endpoints.
type LabelsService struct {
	// client is the parent Todoist API client.
	client *Client
}

// Label represents a personal Todoist label returned by API v1 endpoints.
type Label struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the label identifier.
	ID string `json:"id"`
	// Name is the label name.
	Name string `json:"name"`
	// Color is the label color identifier.
	Color string `json:"color"`
	// OrderKey is the fractional indexing sort key.
	OrderKey string `json:"order_key,omitempty"`
	// ItemOrder is the integer label order returned by Sync and template views.
	ItemOrder int `json:"item_order,omitempty"`
	// IsFavorite reports whether the label is marked as a favorite.
	IsFavorite bool `json:"is_favorite"`
	// IsDeleted reports whether the label has been deleted (Sync/template views).
	IsDeleted bool `json:"is_deleted,omitempty"`
}

// UnmarshalJSON decodes a [Label] while preserving unknown JSON fields.
func (l *Label) UnmarshalJSON(data []byte) error {
	type alias Label
	return unmarshalWithUnknown(data, (*alias)(l), &l.ExtraFields)
}

// MarshalJSON encodes l while preserving any unknown JSON fields.
func (l Label) MarshalJSON() ([]byte, error) {
	type alias Label
	return marshalWithUnknown(alias(l), l.ExtraFields)
}

// LabelCreate is the request body for [LabelsService.Create].
type LabelCreate struct {
	// Name is the label name (required).
	Name string `json:"name"`
	// Color is the optional color name or numeric color ID.
	Color FlexString `json:"color,omitempty"`
	// OrderKey is the optional fractional indexing sort key.
	OrderKey string `json:"order_key,omitempty"`
	// IsFavorite marks the label as a favorite when true.
	IsFavorite *bool `json:"is_favorite,omitempty"`
}

// LabelUpdate is the request body for [LabelsService.Update].
type LabelUpdate struct {
	// Name updates the label name.
	Name Optional[string] `json:"name,omitzero"`
	// Color updates the label color.
	Color Optional[FlexString] `json:"color,omitzero"`
	// OrderKey updates the fractional indexing sort key.
	OrderKey Optional[string] `json:"order_key,omitzero"`
	// IsFavorite updates whether the label is a favorite.
	IsFavorite Optional[bool] `json:"is_favorite,omitzero"`
}

// LabelSearchOptions configures [LabelsService.Search].
type LabelSearchOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// Query is the search query string (required).
	Query string
}

// SharedLabelListOptions configures [LabelsService.ListShared].
type SharedLabelListOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// OmitPersonal excludes personal labels from the shared label list when true.
	OmitPersonal *bool
}

// SharedLabelRename is the request body for [LabelsService.RenameShared].
type SharedLabelRename struct {
	// Name is the current shared label name (required).
	Name string `json:"name"`
	// NewName is the replacement shared label name (required).
	NewName string `json:"new_name"`
}

// SharedLabelRemove is the request body for [LabelsService.RemoveShared].
type SharedLabelRemove struct {
	// Name is the shared label name to remove from all active tasks (required).
	Name string `json:"name"`
}

// List returns a single page of personal labels (GET /api/v1/labels).
func (s *LabelsService) List(ctx context.Context, opts ListOptions) (Page[Label], *Response, error) {
	q := url.Values{}
	opts.applyQuery(q)
	var page Page[Label]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "labels"},
		query:        q,
	}, &page)
	return page, resp, err
}

// All iterates over every personal label across all pages.
func (s *LabelsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Label, error] {
	return paginate(ctx, opts, func(ctx context.Context, lo ListOptions) (Page[Label], error) {
		page, _, err := s.List(ctx, lo)
		return page, err
	})
}

// Create creates a new personal label (POST /api/v1/labels). Never retries
// automatically.
func (s *LabelsService) Create(ctx context.Context, params LabelCreate) (Label, *Response, error) {
	if strings.TrimSpace(params.Name) == "" {
		return Label{}, nil, errors.New("todoist: label name is required")
	}
	var out Label
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "labels"},
		body:         params,
	}, &out)
	return out, resp, err
}

// Search searches personal labels by name (GET /api/v1/labels/search).
func (s *LabelsService) Search(ctx context.Context, opts LabelSearchOptions) (Page[Label], *Response, error) {
	if strings.TrimSpace(opts.Query) == "" {
		return Page[Label]{}, nil, errors.New("todoist: label search query is required")
	}
	q := url.Values{"query": []string{opts.Query}}
	opts.applyQuery(q)
	var page Page[Label]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "labels", "search"},
		query:        q,
	}, &page)
	return page, resp, err
}

// ListShared returns a page of shared label names (GET /api/v1/labels/shared).
func (s *LabelsService) ListShared(ctx context.Context, opts SharedLabelListOptions) (Page[string], *Response, error) {
	q := url.Values{}
	opts.applyQuery(q)
	if opts.OmitPersonal != nil {
		q.Set("omit_personal", strconv.FormatBool(*opts.OmitPersonal))
	}
	var page Page[string]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "labels", "shared"},
		query:        q,
	}, &page)
	return page, resp, err
}

// RenameShared renames all occurrences of a shared label
// (POST /api/v1/labels/shared/rename). Never retries automatically.
func (s *LabelsService) RenameShared(ctx context.Context, params SharedLabelRename) (*Response, error) {
	if strings.TrimSpace(params.Name) == "" || strings.TrimSpace(params.NewName) == "" {
		return nil, errors.New("todoist: shared label name and new_name are required")
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "labels", "shared", "rename"},
		body:         params,
	}, nil)
}

// RemoveShared removes a shared label from all active tasks
// (POST /api/v1/labels/shared/remove).
//
// Destructive operation: removes the label across tasks and never retries
// automatically after failure.
func (s *LabelsService) RemoveShared(ctx context.Context, params SharedLabelRemove) (*Response, error) {
	if strings.TrimSpace(params.Name) == "" {
		return nil, errors.New("todoist: shared label name is required")
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "labels", "shared", "remove"},
		body:         params,
	}, nil)
}

// Get retrieves a personal label by ID (GET /api/v1/labels/{label_id}).
func (s *LabelsService) Get(ctx context.Context, labelID string) (Label, *Response, error) {
	if err := validatePathSegment(labelID); err != nil {
		return Label{}, nil, err
	}
	var out Label
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "labels", labelID},
	}, &out)
	return out, resp, err
}

// Update modifies a personal label (POST /api/v1/labels/{label_id}). Never
// retries automatically.
func (s *LabelsService) Update(ctx context.Context, labelID string, params LabelUpdate) (Label, *Response, error) {
	if err := validatePathSegment(labelID); err != nil {
		return Label{}, nil, err
	}
	var out Label
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "labels", labelID},
		body:         params,
	}, &out)
	return out, resp, err
}

// Delete permanently deletes a personal label
// (DELETE /api/v1/labels/{label_id}).
//
// Destructive operation: permanently deletes data and never retries
// automatically after failure.
func (s *LabelsService) Delete(ctx context.Context, labelID string) (*Response, error) {
	if err := validatePathSegment(labelID); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "labels", labelID},
	}, nil)
}
