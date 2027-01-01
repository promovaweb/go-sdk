package orkesio

import (
	"context"
	"encoding/json"
	"net/http"
)

// LabelsService manages WhatsApp Business labels on the inbox.
type LabelsService struct {
	// client is the parent HTTP client.
	client *Client
}

// Label represents a WhatsApp Business label.
type Label struct {
	// ID is the label identifier.
	ID string `json:"id"`
	// Name is the label display name.
	Name string `json:"name"`
	// Color is the WhatsApp color index.
	Color int `json:"color,omitempty"`
	// ColorHex is the hex color code.
	ColorHex string `json:"color_hex,omitempty"`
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

// LabelCreateParams configures [LabelsService.Create].
type LabelCreateParams struct {
	// Name is the label name.
	Name string `json:"name"`
	// Color is the WhatsApp label color index.
	Color *int `json:"color,omitempty"`
}

// LabelUpdateParams configures [LabelsService.Update] (PUT /labels).
type LabelUpdateParams struct {
	// LabelID identifies the label to edit (sent in the JSON body).
	LabelID string `json:"label_id"`
	// Name updates the label name.
	Name string `json:"name,omitempty"`
	// Color updates the color index when non-nil.
	Color *int `json:"color,omitempty"`
}

// LabelSyncParams configures [LabelsService.Sync].
type LabelSyncParams struct {
	// Full triggers a full resync when true.
	Full *bool `json:"full,omitempty"`
}

// LabelSyncResult represents the response of POST /labels/sync.
type LabelSyncResult struct {
	// Status is the sync confirmation status.
	Status string `json:"status,omitempty"`
	// Full reports whether a full sync was triggered.
	Full bool `json:"full,omitempty"`
}

// labelListResponse models GET /labels/list.
type labelListResponse struct {
	// Labels holds all WhatsApp Business labels on the inbox.
	Labels []Label `json:"labels"`
}

// Create creates a WhatsApp Business label (POST /labels).
// This operation is never retried automatically.
func (s *LabelsService) Create(ctx context.Context, params LabelCreateParams) (Label, *Response, error) {
	var out Label
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"labels"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// Update edits a WhatsApp Business label (PUT /labels). The label_id is sent in
// the JSON body. This operation is never retried automatically.
func (s *LabelsService) Update(ctx context.Context, params LabelUpdateParams) (Label, *Response, error) {
	var out Label
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"labels"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// List returns all WhatsApp Business labels (GET /labels/list).
func (s *LabelsService) List(ctx context.Context) ([]Label, *Response, error) {
	var out labelListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"labels", "list"},
		auth:         authInbox,
	}, &out)
	return out.Labels, resp, err
}

// Delete deletes a WhatsApp Business label (DELETE /labels/{label_id}).
// Warning: deletes the label and is never retried automatically.
func (s *LabelsService) Delete(ctx context.Context, labelID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"labels", labelID},
		auth:         authInbox,
	}, nil)
}

// Sync synchronizes labels with WhatsApp (POST /labels/sync).
// This operation is never retried automatically.
func (s *LabelsService) Sync(ctx context.Context, params LabelSyncParams) (LabelSyncResult, *Response, error) {
	var out LabelSyncResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"labels", "sync"},
		body:         params,
		auth:         authInbox,
	}, &out)
	return out, resp, err
}
