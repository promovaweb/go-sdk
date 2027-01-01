package chatwoot

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// CustomAttributesService handles custom attribute definition endpoints
// (/api/v1/accounts/{account_id}/custom_attribute_definitions).
type CustomAttributesService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}

// CustomAttribute represents a custom attribute schema definition in Chatwoot.
type CustomAttribute struct {
	// ID is the definition identifier.
	ID int64 `json:"id"`
	// AttributeDisplayName is the label shown in the UI.
	AttributeDisplayName string `json:"attribute_display_name"`
	// AttributeDisplayType is the value type (for example, "text", "number", "list").
	AttributeDisplayType string `json:"attribute_display_type"`
	// AttributeDescription explains the attribute purpose.
	AttributeDescription string `json:"attribute_description,omitempty"`
	// AttributeKey is the machine key stored in custom_attributes maps.
	AttributeKey string `json:"attribute_key"`
	// AttributeModel is the owning model ("conversation_attribute" or "contact_attribute").
	AttributeModel string `json:"attribute_model"`
	// DefaultValue holds the optional default value.
	DefaultValue any `json:"default_value,omitempty"`
	// AttributeValues holds allowed values for list-type attributes.
	AttributeValues []string `json:"attribute_values,omitempty"`
	// RegexPattern is an optional validation regex.
	RegexPattern string `json:"regex_pattern,omitempty"`
	// RegexCue is an optional validation hint shown to agents.
	RegexCue string `json:"regex_cue,omitempty"`
	// CreatedAt is when the definition was created.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// UpdatedAt is when the definition was last updated.
	UpdatedAt Timestamp `json:"updated_at,omitzero"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [CustomAttribute] fields and preserves unknown JSON keys in Extra.
func (c *CustomAttribute) UnmarshalJSON(data []byte) error {
	type alias CustomAttribute
	return unmarshalWithExtra(data, (*alias)(c), &c.Extra)
}

// MarshalJSON encodes known [CustomAttribute] fields merged with unknown fields preserved in Extra.
func (c CustomAttribute) MarshalJSON() ([]byte, error) {
	type alias CustomAttribute
	return marshalWithExtra(alias(c), c.Extra)
}

// CustomAttributeCreate holds input fields for [CustomAttributesService.Create].
type CustomAttributeCreate struct {
	// AttributeDisplayName is the human-readable name.
	AttributeDisplayName string `json:"attribute_display_name"`
	// AttributeDisplayType is the value type (for example, "text", "number", "list").
	AttributeDisplayType string `json:"attribute_display_type"`
	// AttributeDescription is an optional description.
	AttributeDescription *string `json:"attribute_description,omitempty"`
	// AttributeKey is the unique key name.
	AttributeKey string `json:"attribute_key"`
	// AttributeModel is "conversation_attribute" or "contact_attribute" (or 0/1).
	AttributeModel string `json:"attribute_model"`
	// AttributeValues lists options when AttributeDisplayType is "list".
	AttributeValues []string `json:"attribute_values,omitempty"`
	// RegexPattern sets an optional validation pattern.
	RegexPattern *string `json:"regex_pattern,omitempty"`
	// RegexCue sets an optional regex validation hint.
	RegexCue *string `json:"regex_cue,omitempty"`
}

// CustomAttributeUpdate holds partial update fields for [CustomAttributesService.Update].
type CustomAttributeUpdate struct {
	// AttributeDisplayName updates the human-readable name.
	AttributeDisplayName *string `json:"attribute_display_name,omitempty"`
	// AttributeDisplayType updates the attribute value type.
	AttributeDisplayType *string `json:"attribute_display_type,omitempty"`
	// AttributeDescription updates the description.
	AttributeDescription *string `json:"attribute_description,omitempty"`
	// AttributeKey updates the unique attribute key.
	AttributeKey *string `json:"attribute_key,omitempty"`
	// AttributeModel updates the target attribute model.
	AttributeModel *string `json:"attribute_model,omitempty"`
	// AttributeValues updates allowed list values.
	AttributeValues []string `json:"attribute_values,omitempty"`
	// RegexPattern updates the validation pattern.
	RegexPattern *string `json:"regex_pattern,omitempty"`
	// RegexCue updates the validation hint.
	RegexCue *string `json:"regex_cue,omitempty"`
}

// List lists custom attribute definitions in accountID, optionally filtered by
// attributeModel ("conversation_attribute" or "contact_attribute")
// (GET /api/v1/accounts/{account_id}/custom_attribute_definitions).
func (s *CustomAttributesService) List(ctx context.Context, accountID int64, attributeModel string) ([]CustomAttribute, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	q := url.Values{}
	if attributeModel != "" {
		q.Set("attribute_model", attributeModel)
	}
	var out []CustomAttribute
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "custom_attribute_definitions"},
		query:        q,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// Create creates a custom attribute definition
// (POST /api/v1/accounts/{account_id}/custom_attribute_definitions).
// This write operation is never retried automatically on failure.
func (s *CustomAttributesService) Create(ctx context.Context, accountID int64, in CustomAttributeCreate) (CustomAttribute, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return CustomAttribute{}, nil, err
	}
	var out CustomAttribute
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "custom_attribute_definitions"},
		body:         in,
	}, &out)
	if err != nil {
		return CustomAttribute{}, resp, err
	}
	return out, resp, nil
}

// Get retrieves attributeID
// (GET /api/v1/accounts/{account_id}/custom_attribute_definitions/{id}).
func (s *CustomAttributesService) Get(ctx context.Context, accountID, attributeID int64) (CustomAttribute, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return CustomAttribute{}, nil, err
	}
	idSeg, err := formatID("attribute_id", attributeID)
	if err != nil {
		return CustomAttribute{}, nil, err
	}
	var out CustomAttribute
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "custom_attribute_definitions", idSeg},
	}, &out)
	if err != nil {
		return CustomAttribute{}, resp, err
	}
	return out, resp, nil
}

// Update modifies attributeID
// (PATCH /api/v1/accounts/{account_id}/custom_attribute_definitions/{id}).
// This write operation is never retried automatically on failure.
func (s *CustomAttributesService) Update(ctx context.Context, accountID, attributeID int64, in CustomAttributeUpdate) (CustomAttribute, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return CustomAttribute{}, nil, err
	}
	idSeg, err := formatID("attribute_id", attributeID)
	if err != nil {
		return CustomAttribute{}, nil, err
	}
	var out CustomAttribute
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "custom_attribute_definitions", idSeg},
		body:         in,
	}, &out)
	if err != nil {
		return CustomAttribute{}, resp, err
	}
	return out, resp, nil
}

// Delete removes attributeID
// (DELETE /api/v1/accounts/{account_id}/custom_attribute_definitions/{id}).
// WARNING: This destructive operation permanently removes the attribute
// definition and is never retried automatically on failure.
func (s *CustomAttributesService) Delete(ctx context.Context, accountID, attributeID int64) (*Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, err
	}
	idSeg, err := formatID("attribute_id", attributeID)
	if err != nil {
		return nil, err
	}
	return s.transport.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "custom_attribute_definitions", idSeg},
	}, nil)
}
