package hubspot

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Property represents a HubSpot CRM property schema definition for an object
// type.
type Property struct {
	// Name is the internal property name used in API payloads.
	Name string `json:"name"`
	// Label is the human-readable property label shown in HubSpot.
	Label string `json:"label"`
	// Type is the data type ("string", "number", "date", "datetime",
	// "enumeration", "bool", "object_coordinates", "json").
	Type string `json:"type"`
	// FieldType controls how the property is rendered in HubSpot forms/UI.
	FieldType string `json:"fieldType"`
	// Description explains the purpose of the property.
	Description string `json:"description"`
	// GroupName is the property group internal name.
	GroupName string `json:"groupName"`
	// Options holds selectable values for enumeration properties.
	Options []PropertyOption `json:"options"`
	// DisplayOrder controls the property's position in its group.
	DisplayOrder int `json:"displayOrder,omitzero"`
	// Calculated reports whether HubSpot calculates this property automatically.
	Calculated bool `json:"calculated,omitzero"`
	// CalculationFormula holds the formula for calculated properties.
	CalculationFormula string `json:"calculationFormula,omitzero"`
	// ExternalOptions reports whether options are populated externally.
	ExternalOptions bool `json:"externalOptions,omitzero"`
	// HasUniqueValue reports whether values must be unique across records.
	HasUniqueValue bool `json:"hasUniqueValue,omitzero"`
	// Hidden reports whether the property is hidden in the HubSpot UI.
	Hidden bool `json:"hidden,omitzero"`
	// HubSpotDefined reports whether this is a built-in HubSpot property.
	HubSpotDefined bool `json:"hubspotDefined,omitzero"`
	// FormField reports whether the property can be used in forms.
	FormField bool `json:"formField,omitzero"`
	// ShowCurrencySymbol reports whether currency formatting is enabled.
	ShowCurrencySymbol bool `json:"showCurrencySymbol,omitzero"`
	// CurrencyPropertyName names the currency property paired with this field.
	CurrencyPropertyName string `json:"currencyPropertyName,omitzero"`
	// DataSensitivity indicates the HubSpot data sensitivity level.
	DataSensitivity string `json:"dataSensitivity,omitzero"`
	// SensitiveDataCategories lists sensitive data categories for this property.
	SensitiveDataCategories []string `json:"sensitiveDataCategories,omitzero"`
	// DateDisplayHint controls date display formatting.
	DateDisplayHint string `json:"dateDisplayHint,omitzero"`
	// NumberDisplayHint controls numeric display formatting.
	NumberDisplayHint string `json:"numberDisplayHint,omitzero"`
	// TextDisplayHint controls text display formatting.
	TextDisplayHint string `json:"textDisplayHint,omitzero"`
	// ReferencedObjectType identifies the target object type for reference
	// properties.
	ReferencedObjectType string `json:"referencedObjectType,omitzero"`
	// ModificationMetadata describes which parts of the property are read-only
	// or archivable.
	ModificationMetadata *PropertyModificationMetadata `json:"modificationMetadata,omitzero"`
	// CreatedUserID is the HubSpot user ID that created the property.
	CreatedUserID string `json:"createdUserId,omitzero"`
	// UpdatedUserID is the HubSpot user ID that last updated the property.
	UpdatedUserID string `json:"updatedUserId,omitzero"`
	// CreatedAt is when the property was created.
	CreatedAt *time.Time `json:"createdAt,omitzero"`
	// UpdatedAt is when the property was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitzero"`
	// Archived reports whether the property is archived.
	Archived bool `json:"archived,omitzero"`
	// ArchivedAt is when the property was archived, if applicable.
	ArchivedAt *time.Time `json:"archivedAt,omitzero"`
	// Extra preserves any additional top-level JSON fields returned by HubSpot.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a [Property] while preserving unknown fields in
// [Property.Extra].
func (p *Property) UnmarshalJSON(data []byte) error {
	type alias Property
	return unmarshalWithExtra(data, (*alias)(p), &p.Extra)
}

// MarshalJSON encodes a [Property] including any unknown fields in
// [Property.Extra].
func (p Property) MarshalJSON() ([]byte, error) {
	type alias Property
	return marshalWithExtra(alias(p), p.Extra)
}

// PropertyOption represents one selectable choice on an enumeration [Property].
type PropertyOption struct {
	// Label is the display label shown in HubSpot.
	Label string `json:"label"`
	// Value is the internal option value stored on CRM records.
	Value string `json:"value"`
	// Description optionally describes this option.
	Description string `json:"description,omitzero"`
	// DisplayOrder controls the option's position in dropdowns.
	DisplayOrder int `json:"displayOrder,omitzero"`
	// Hidden hides this option from new selections when true.
	Hidden bool `json:"hidden"`
}

// PropertyModificationMetadata describes mutability constraints on a
// [Property].
type PropertyModificationMetadata struct {
	// Archivable reports whether the property can be archived.
	Archivable bool `json:"archivable"`
	// ReadOnlyDefinition reports whether the property definition is read-only.
	ReadOnlyDefinition bool `json:"readOnlyDefinition"`
	// ReadOnlyOptions reports whether enumeration options are read-only.
	ReadOnlyOptions bool `json:"readOnlyOptions,omitzero"`
	// ReadOnlyValue reports whether record values for this property are
	// read-only.
	ReadOnlyValue bool `json:"readOnlyValue"`
}

// PropertyListParams configures query parameters for listing CRM properties.
type PropertyListParams struct {
	// Archived returns only archived properties when true.
	Archived bool
	// Properties optionally filters the returned property metadata fields.
	Properties string
	// DataSensitivity optionally filters by data sensitivity level.
	DataSensitivity string
	// Locale optionally selects the locale for translated labels.
	Locale string
}

// toQuery encodes p into URL query parameters.
func (p PropertyListParams) toQuery() url.Values {
	q := url.Values{}
	if p.Archived {
		q.Set("archived", "true")
	}
	if p.Properties != "" {
		q.Set("properties", p.Properties)
	}
	if p.DataSensitivity != "" {
		q.Set("dataSensitivity", p.DataSensitivity)
	}
	if p.Locale != "" {
		q.Set("locale", p.Locale)
	}
	return q
}

// PropertyGetParams configures query parameters for retrieving a single CRM
// property definition.
type PropertyGetParams struct {
	// Archived returns the property even if archived when true.
	Archived bool
	// Properties optionally filters the returned property metadata fields.
	Properties string
	// DataSensitivity optionally filters by data sensitivity level.
	DataSensitivity string
	// Locale optionally selects the locale for translated labels.
	Locale string
}

// toQuery encodes p into URL query parameters.
func (p PropertyGetParams) toQuery() url.Values {
	q := url.Values{}
	if p.Archived {
		q.Set("archived", "true")
	}
	if p.Properties != "" {
		q.Set("properties", p.Properties)
	}
	if p.DataSensitivity != "" {
		q.Set("dataSensitivity", p.DataSensitivity)
	}
	if p.Locale != "" {
		q.Set("locale", p.Locale)
	}
	return q
}

// CreatePropertyParams carries the payload for creating a new CRM property.
// Note that HubSpot treats a property's Type as immutable after creation.
type CreatePropertyParams struct {
	// Name is the internal property name (lowercase letters, digits, underscores).
	Name string `json:"name"`
	// Label is the human-readable label.
	Label string `json:"label"`
	// Type is the property data type (immutable after creation).
	Type string `json:"type"`
	// FieldType is the UI input widget type.
	FieldType string `json:"fieldType"`
	// GroupName is the target property group internal name.
	GroupName string `json:"groupName"`
	// Description optionally explains the property.
	Description string `json:"description,omitzero"`
	// DisplayOrder optionally sets the UI display order.
	DisplayOrder *int `json:"displayOrder,omitzero"`
	// Options lists allowed choices for enumeration properties.
	Options []PropertyOption `json:"options,omitzero"`
	// HasUniqueValue enforces unique values across records when true.
	HasUniqueValue *bool `json:"hasUniqueValue,omitzero"`
	// Hidden hides the property in the UI when true.
	Hidden *bool `json:"hidden,omitzero"`
	// FormField allows the property on forms when true.
	FormField *bool `json:"formField,omitzero"`
	// ExternalOptions marks options as externally managed when true.
	ExternalOptions *bool `json:"externalOptions,omitzero"`
	// CalculationFormula sets the formula for calculated properties.
	CalculationFormula string `json:"calculationFormula,omitzero"`
	// CurrencyPropertyName links a currency code property.
	CurrencyPropertyName string `json:"currencyPropertyName,omitzero"`
	// DataSensitivity sets the HubSpot data sensitivity classification.
	DataSensitivity string `json:"dataSensitivity,omitzero"`
	// NumberDisplayHint controls numeric display formatting.
	NumberDisplayHint string `json:"numberDisplayHint,omitzero"`
	// TextDisplayHint controls text display formatting.
	TextDisplayHint string `json:"textDisplayHint,omitzero"`
	// ReferencedObjectType identifies the referenced CRM object type.
	ReferencedObjectType string `json:"referencedObjectType,omitzero"`
	// ShowCurrencySymbol displays a currency symbol when true.
	ShowCurrencySymbol *bool `json:"showCurrencySymbol,omitzero"`
}

// UpdatePropertyParams carries the mutable fields for updating an existing CRM
// property.
type UpdatePropertyParams struct {
	// Label optionally updates the human-readable label.
	Label *string `json:"label,omitzero"`
	// Type optionally specifies the property type.
	Type *string `json:"type,omitzero"`
	// FieldType optionally updates the UI input widget type.
	FieldType *string `json:"fieldType,omitzero"`
	// GroupName optionally moves the property to another group.
	GroupName *string `json:"groupName,omitzero"`
	// Description optionally updates the property description.
	Description *string `json:"description,omitzero"`
	// DisplayOrder optionally changes the UI display order.
	DisplayOrder *int `json:"displayOrder,omitzero"`
	// Options optionally replaces the enumeration choices.
	Options []PropertyOption `json:"options,omitzero"`
	// Hidden optionally toggles UI visibility.
	Hidden *bool `json:"hidden,omitzero"`
	// FormField optionally toggles form availability.
	FormField *bool `json:"formField,omitzero"`
	// CalculationFormula optionally updates the calculation formula.
	CalculationFormula *string `json:"calculationFormula,omitzero"`
	// CurrencyPropertyName optionally updates the paired currency property.
	CurrencyPropertyName *string `json:"currencyPropertyName,omitzero"`
	// NumberDisplayHint optionally updates numeric display formatting.
	NumberDisplayHint *string `json:"numberDisplayHint,omitzero"`
	// TextDisplayHint optionally updates text display formatting.
	TextDisplayHint *string `json:"textDisplayHint,omitzero"`
	// ShowCurrencySymbol optionally toggles currency symbol display.
	ShowCurrencySymbol *bool `json:"showCurrencySymbol,omitzero"`
}

// propertiesListResult is the wire envelope returned by listing properties.
type propertiesListResult struct {
	// Results contains the property definitions returned by HubSpot.
	Results []Property `json:"results"`
}

// PropertiesService provides CRM Properties v3 operations.
type PropertiesService struct {
	// client is the parent HubSpot API client.
	client *Client
}

// List returns all property definitions for objectType.
func (s *PropertiesService) List(ctx context.Context, objectType string, params PropertyListParams) ([]Property, *Response, error) {
	var out propertiesListResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: crmPath(s.client.versions.Properties, "properties", objectType),
		query:        params.toQuery(),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out.Results, resp, nil
}

// Create creates a new CRM property on objectType. Create never retries
// automatically.
func (s *PropertiesService) Create(ctx context.Context, objectType string, params CreatePropertyParams) (Property, *Response, error) {
	var out Property
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: crmPath(s.client.versions.Properties, "properties", objectType),
		body:         params,
	}, &out)
	if err != nil {
		return Property{}, resp, err
	}
	return out, resp, nil
}

// Get retrieves a single CRM property definition by internal name.
func (s *PropertiesService) Get(ctx context.Context, objectType, propertyName string, params PropertyGetParams) (Property, *Response, error) {
	var out Property
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: crmPath(s.client.versions.Properties, "properties", objectType, propertyName),
		query:        params.toQuery(),
	}, &out)
	if err != nil {
		return Property{}, resp, err
	}
	return out, resp, nil
}

// Update updates mutable fields on an existing CRM property. Update never
// retries automatically.
func (s *PropertiesService) Update(ctx context.Context, objectType, propertyName string, params UpdatePropertyParams) (Property, *Response, error) {
	var out Property
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: crmPath(s.client.versions.Properties, "properties", objectType, propertyName),
		body:         params,
	}, &out)
	if err != nil {
		return Property{}, resp, err
	}
	return out, resp, nil
}

// Delete archives (deletes) a CRM property definition. Destructive operation:
// Delete never retries automatically.
func (s *PropertiesService) Delete(ctx context.Context, objectType, propertyName string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: crmPath(s.client.versions.Properties, "properties", objectType, propertyName),
	}, nil)
}

// joinCSV returns a comma-separated string of non-empty values.
func joinCSV(values []string) string {
	return strings.Join(values, ",")
}
