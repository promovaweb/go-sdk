package chatwoot

import (
	"context"
	"encoding/json"
	"net/http"
)

// LabelsService handles Application API label endpoints
// (/api/v1/accounts/{account_id}/labels).
type LabelsService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}

// Label represents a Chatwoot account label.
type Label struct {
	// ID is the label identifier.
	ID int64 `json:"id"`
	// Title is the label name (slug-style identifier).
	Title string `json:"title"`
	// Description explains when to apply the label.
	Description string `json:"description,omitempty"`
	// Color is the hex color code (for example, "#1f93ff").
	Color string `json:"color,omitempty"`
	// ShowOnSidebar reports whether the label appears in the dashboard sidebar.
	ShowOnSidebar bool `json:"show_on_sidebar,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [Label] fields and preserves unknown JSON keys in Extra.
func (l *Label) UnmarshalJSON(data []byte) error {
	type alias Label
	return unmarshalWithExtra(data, (*alias)(l), &l.Extra)
}

// MarshalJSON encodes known [Label] fields merged with unknown fields preserved in Extra.
func (l Label) MarshalJSON() ([]byte, error) {
	type alias Label
	return marshalWithExtra(alias(l), l.Extra)
}

// LabelCreate holds input fields for [LabelsService.Create].
type LabelCreate struct {
	// Title is the label name.
	Title string `json:"title"`
	// Description is an optional label description.
	Description *string `json:"description,omitempty"`
	// Color is the hex color code.
	Color *string `json:"color,omitempty"`
	// ShowOnSidebar controls sidebar visibility.
	ShowOnSidebar *bool `json:"show_on_sidebar,omitempty"`
}

// LabelUpdate holds partial update fields for [LabelsService.Update].
type LabelUpdate struct {
	// Title updates the label name.
	Title *string `json:"title,omitempty"`
	// Description updates the label description.
	Description *string `json:"description,omitempty"`
	// Color updates the hex color code.
	Color *string `json:"color,omitempty"`
	// ShowOnSidebar updates sidebar visibility.
	ShowOnSidebar *bool `json:"show_on_sidebar,omitempty"`
}

// List lists all labels in accountID (GET /api/v1/accounts/{account_id}/labels).
func (s *LabelsService) List(ctx context.Context, accountID int64) ([]Label, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	var env struct {
		// Payload holds the account labels.
		Payload []Label `json:"payload"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "labels"},
	}, &env)
	if err != nil {
		return nil, resp, err
	}
	return env.Payload, resp, nil
}

// Create creates a new label in accountID (POST /api/v1/accounts/{account_id}/labels).
// This write operation is never retried automatically on failure.
func (s *LabelsService) Create(ctx context.Context, accountID int64, in LabelCreate) (Label, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Label{}, nil, err
	}
	var env struct {
		// Payload holds the created label.
		Payload Label `json:"payload"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "labels"},
		body:         in,
	}, &env)
	if err != nil {
		return Label{}, resp, err
	}
	return env.Payload, resp, nil
}

// Get retrieves labelID (GET /api/v1/accounts/{account_id}/labels/{id}).
func (s *LabelsService) Get(ctx context.Context, accountID, labelID int64) (Label, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Label{}, nil, err
	}
	idSeg, err := formatID("label_id", labelID)
	if err != nil {
		return Label{}, nil, err
	}
	var env struct {
		// Payload holds the requested label.
		Payload Label `json:"payload"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "labels", idSeg},
	}, &env)
	if err != nil {
		return Label{}, resp, err
	}
	return env.Payload, resp, nil
}

// Update modifies labelID (PATCH /api/v1/accounts/{account_id}/labels/{id}).
// This write operation is never retried automatically on failure.
func (s *LabelsService) Update(ctx context.Context, accountID, labelID int64, in LabelUpdate) (Label, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Label{}, nil, err
	}
	idSeg, err := formatID("label_id", labelID)
	if err != nil {
		return Label{}, nil, err
	}
	var env struct {
		// Payload holds the updated label.
		Payload Label `json:"payload"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "labels", idSeg},
		body:         in,
	}, &env)
	if err != nil {
		return Label{}, resp, err
	}
	return env.Payload, resp, nil
}

// Delete permanently removes labelID (DELETE /api/v1/accounts/{account_id}/labels/{id}).
// WARNING: This destructive operation deletes the label and is never retried
// automatically on failure.
func (s *LabelsService) Delete(ctx context.Context, accountID, labelID int64) (*Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, err
	}
	idSeg, err := formatID("label_id", labelID)
	if err != nil {
		return nil, err
	}
	return s.transport.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "labels", idSeg},
	}, nil)
}
