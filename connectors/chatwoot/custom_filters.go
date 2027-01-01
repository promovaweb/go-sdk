package chatwoot

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// CustomFiltersService handles saved custom filter endpoints
// (/api/v1/accounts/{account_id}/custom_filters).
type CustomFiltersService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}

// CustomFilter represents a saved conversation or contact filter view.
type CustomFilter struct {
	// ID is the filter identifier.
	ID int64 `json:"id"`
	// Name is the display name of the filter.
	Name string `json:"name"`
	// FilterType is "conversation" or "contact".
	FilterType string `json:"filter_type,omitempty"`
	// Type is the filter type field returned by Chatwoot responses.
	Type string `json:"type,omitempty"`
	// Query holds the raw filter query definition.
	Query json.RawMessage `json:"query,omitempty"`
	// CreatedAt is when the filter was created.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// UpdatedAt is when the filter was last updated.
	UpdatedAt Timestamp `json:"updated_at,omitzero"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [CustomFilter] fields and preserves unknown JSON keys in Extra.
func (c *CustomFilter) UnmarshalJSON(data []byte) error {
	type alias CustomFilter
	return unmarshalWithExtra(data, (*alias)(c), &c.Extra)
}

// MarshalJSON encodes known [CustomFilter] fields merged with unknown fields preserved in Extra.
func (c CustomFilter) MarshalJSON() ([]byte, error) {
	type alias CustomFilter
	return marshalWithExtra(alias(c), c.Extra)
}

// CustomFilterCreate holds input fields for [CustomFiltersService.Create].
type CustomFilterCreate struct {
	// Name is the display name of the filter.
	Name string `json:"name"`
	// FilterType is "conversation" or "contact".
	FilterType string `json:"filter_type,omitempty"`
	// Type is the filter type field returned by Chatwoot responses.
	Type string `json:"type,omitempty"`
	// Query defines the filter conditions.
	Query map[string]any `json:"query"`
}

// CustomFilterUpdate holds partial update fields for [CustomFiltersService.Update].
type CustomFilterUpdate struct {
	// Name updates the filter display name.
	Name *string `json:"name,omitempty"`
	// FilterType updates the filter type.
	FilterType *string `json:"filter_type,omitempty"`
	// Type updates the filter type using the alias field accepted by Chatwoot.
	Type *string `json:"type,omitempty"`
	// Query replaces the filter query definition.
	Query map[string]any `json:"query,omitempty"`
}

// List lists saved custom filters in accountID, optionally filtered by
// filterType ("conversation" or "contact")
// (GET /api/v1/accounts/{account_id}/custom_filters).
func (s *CustomFiltersService) List(ctx context.Context, accountID int64, filterType string) ([]CustomFilter, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	q := url.Values{}
	if filterType != "" {
		q.Set("filter_type", filterType)
	}
	var out []CustomFilter
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "custom_filters"},
		query:        q,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// Create creates a saved custom filter
// (POST /api/v1/accounts/{account_id}/custom_filters).
// This write operation is never retried automatically on failure.
func (s *CustomFiltersService) Create(ctx context.Context, accountID int64, in CustomFilterCreate) (CustomFilter, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return CustomFilter{}, nil, err
	}
	var out CustomFilter
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "custom_filters"},
		body:         in,
	}, &out)
	if err != nil {
		return CustomFilter{}, resp, err
	}
	return out, resp, nil
}

// Get retrieves customFilterID
// (GET /api/v1/accounts/{account_id}/custom_filters/{custom_filter_id}).
func (s *CustomFiltersService) Get(ctx context.Context, accountID, customFilterID int64) (CustomFilter, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return CustomFilter{}, nil, err
	}
	idSeg, err := formatID("custom_filter_id", customFilterID)
	if err != nil {
		return CustomFilter{}, nil, err
	}
	var out CustomFilter
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "custom_filters", idSeg},
	}, &out)
	if err != nil {
		return CustomFilter{}, resp, err
	}
	return out, resp, nil
}

// Update modifies customFilterID
// (PATCH /api/v1/accounts/{account_id}/custom_filters/{custom_filter_id}).
// This write operation is never retried automatically on failure.
func (s *CustomFiltersService) Update(ctx context.Context, accountID, customFilterID int64, in CustomFilterUpdate) (CustomFilter, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return CustomFilter{}, nil, err
	}
	idSeg, err := formatID("custom_filter_id", customFilterID)
	if err != nil {
		return CustomFilter{}, nil, err
	}
	var out CustomFilter
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "custom_filters", idSeg},
		body:         in,
	}, &out)
	if err != nil {
		return CustomFilter{}, resp, err
	}
	return out, resp, nil
}

// Delete removes customFilterID
// (DELETE /api/v1/accounts/{account_id}/custom_filters/{custom_filter_id}).
// WARNING: This destructive operation deletes the custom filter and is never
// retried automatically on failure.
func (s *CustomFiltersService) Delete(ctx context.Context, accountID, customFilterID int64) (*Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, err
	}
	idSeg, err := formatID("custom_filter_id", customFilterID)
	if err != nil {
		return nil, err
	}
	return s.transport.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "custom_filters", idSeg},
	}, nil)
}
