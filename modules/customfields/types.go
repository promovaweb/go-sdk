package customfields

import (
	"encoding/json"
	"errors"
	"time"
)

// Domain event topics published on runtime/events when WithEventBus is configured.
const (
	EventDefinitionCreated  = "customfields.definition.created"
	EventDefinitionUpdated  = "customfields.definition.updated"
	EventDefinitionArchived = "customfields.definition.archived"
	EventValuesUpdated      = "customfields.values.updated"
	EventValuesDeleted      = "customfields.values.deleted"
)

// Sentinel errors returned by Service and Store operations.
var (
	ErrNotFound        = errors.New("customfields: not found")
	ErrAlreadyExists   = errors.New("customfields: definition already exists")
	ErrValidation      = errors.New("customfields: validation failed")
	ErrUniqueViolation = errors.New("customfields: unique constraint violated")
	ErrReadOnly        = errors.New("customfields: field is read-only")
	ErrNilDB           = errors.New("customfields: nil database handle")
)

// FieldType enumerates supported custom field data types.
type FieldType string

const (
	FieldTypeText        FieldType = "text"
	FieldTypeTextarea    FieldType = "textarea"
	FieldTypeInteger     FieldType = "integer"
	FieldTypeNumber      FieldType = "number"
	FieldTypeMoneyCents  FieldType = "money_cents"
	FieldTypeBoolean     FieldType = "boolean"
	FieldTypeDate        FieldType = "date"
	FieldTypeDateTime    FieldType = "datetime"
	FieldTypeSelect      FieldType = "select"
	FieldTypeMultiSelect FieldType = "multi_select"
	FieldTypeEmail       FieldType = "email"
	FieldTypeURL         FieldType = "url"
	FieldTypePhone       FieldType = "phone"
	FieldTypeJSON        FieldType = "json"
	FieldTypeRelation    FieldType = "relation"
)

// Valid reports whether t is a recognized FieldType.
func (t FieldType) Valid() bool {
	switch t {
	case FieldTypeText,
		FieldTypeTextarea,
		FieldTypeInteger,
		FieldTypeNumber,
		FieldTypeMoneyCents,
		FieldTypeBoolean,
		FieldTypeDate,
		FieldTypeDateTime,
		FieldTypeSelect,
		FieldTypeMultiSelect,
		FieldTypeEmail,
		FieldTypeURL,
		FieldTypePhone,
		FieldTypeJSON,
		FieldTypeRelation:
		return true
	default:
		return false
	}
}

// SelectOption represents an allowed choice in select or multi_select fields.
type SelectOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
	Color string `json:"color,omitempty"`
}

// ValidationRules defines declarative constraints applied to a FieldDefinition.
type ValidationRules struct {
	Required           bool           `json:"required,omitempty"`
	Unique             bool           `json:"unique,omitempty"`
	Min                *float64       `json:"min,omitempty"`
	Max                *float64       `json:"max,omitempty"`
	MinLen             int            `json:"min_len,omitempty"`
	MaxLen             int            `json:"max_len,omitempty"`
	Regex              string         `json:"regex,omitempty"`
	Options            []SelectOption `json:"options,omitempty"`
	RelationEntityType string         `json:"relation_entity_type,omitempty"`
}

// FieldDefinition defines a typed custom field attached to an EntityType within a tenant.
type FieldDefinition struct {
	ID           string          `json:"id"`
	TenantID     string          `json:"tenant_id"`
	EntityType   string          `json:"entity_type"`
	Key          string          `json:"key"`
	Label        string          `json:"label"`
	Description  string          `json:"description,omitempty"`
	Group        string          `json:"group,omitempty"`
	Position     int             `json:"position"`
	Type         FieldType       `json:"type"`
	Validation   ValidationRules `json:"validation"`
	DefaultValue any             `json:"default_value,omitempty"`
	Searchable   bool            `json:"searchable"`
	ReadOnly     bool            `json:"read_only"`
	InternalOnly bool            `json:"internal_only"`
	Active       bool            `json:"active"`
	ArchivedAt   *time.Time      `json:"archived_at,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

// CreateDefinitionInput contains parameters to create a new FieldDefinition.
type CreateDefinitionInput struct {
	ID           string          `json:"id,omitempty"`
	EntityType   string          `json:"entity_type"`
	Key          string          `json:"key"`
	Label        string          `json:"label"`
	Description  string          `json:"description,omitempty"`
	Group        string          `json:"group,omitempty"`
	Position     int             `json:"position"`
	Type         FieldType       `json:"type"`
	Validation   ValidationRules `json:"validation"`
	DefaultValue any             `json:"default_value,omitempty"`
	Searchable   bool            `json:"searchable"`
	ReadOnly     bool            `json:"read_only"`
	InternalOnly bool            `json:"internal_only"`
	Active       *bool           `json:"active,omitempty"`
}

// UpdateDefinitionInput specifies mutable properties of an existing FieldDefinition.
type UpdateDefinitionInput struct {
	Label              *string          `json:"label,omitempty"`
	Description        *string          `json:"description,omitempty"`
	Group              *string          `json:"group,omitempty"`
	Position           *int             `json:"position,omitempty"`
	Validation         *ValidationRules `json:"validation,omitempty"`
	DefaultValue       any              `json:"default_value,omitempty"`
	UpdateDefaultValue bool             `json:"update_default_value,omitempty"`
	Searchable         *bool            `json:"searchable,omitempty"`
	ReadOnly           *bool            `json:"read_only,omitempty"`
	InternalOnly       *bool            `json:"internal_only,omitempty"`
	Active             *bool            `json:"active,omitempty"`
}

// ListDefinitionsFilter filters FieldDefinitions within a tenant.
type ListDefinitionsFilter struct {
	EntityType      string `json:"entity_type,omitempty"`
	Group           string `json:"group,omitempty"`
	IncludeInactive bool   `json:"include_inactive,omitempty"`
	IncludeArchived bool   `json:"include_archived,omitempty"`
	InternalOnly    *bool  `json:"internal_only,omitempty"`
}

// FieldValue represents a persisted custom field value for a specific entity instance.
type FieldValue struct {
	TenantID    string    `json:"tenant_id"`
	EntityType  string    `json:"entity_type"`
	EntityID    string    `json:"entity_id"`
	FieldKey    string    `json:"field_key"`
	FieldType   FieldType `json:"field_type"`
	Value       any       `json:"value"`
	ValueText   *string   `json:"value_text,omitempty"`
	ValueNumber *float64  `json:"value_number,omitempty"`
	ValueInt    *int64    `json:"value_int,omitempty"`
	ValueBool   *bool     `json:"value_bool,omitempty"`
	ValueJSON   string    `json:"value_json"`
	UpdatedBy   string    `json:"updated_by,omitempty"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// FilterOp enumerates comparison operators supported in QueryFilter clauses.
type FilterOp string

const (
	OpEq       FilterOp = "eq"
	OpNeq      FilterOp = "neq"
	OpGt       FilterOp = "gt"
	OpGte      FilterOp = "gte"
	OpLt       FilterOp = "lt"
	OpLte      FilterOp = "lte"
	OpContains FilterOp = "contains"
	OpIn       FilterOp = "in"
	OpIsNull   FilterOp = "is_null"
	OpNotNull  FilterOp = "not_null"
)

// Valid reports whether op is a supported FilterOp.
func (op FilterOp) Valid() bool {
	switch op {
	case OpEq, OpNeq, OpGt, OpGte, OpLt, OpLte, OpContains, OpIn, OpIsNull, OpNotNull:
		return true
	default:
		return false
	}
}

// FilterLogic defines how multiple FilterClauses are combined.
type FilterLogic string

const (
	LogicAnd FilterLogic = "AND"
	LogicOr  FilterLogic = "OR"
)

// FilterClause specifies a single predicate over a custom field key.
type FilterClause struct {
	FieldKey string   `json:"field_key"`
	Op       FilterOp `json:"op"`
	Value    any      `json:"value,omitempty"`
}

// QueryFilter combines multiple FilterClauses with AND/OR logic and pagination.
type QueryFilter struct {
	Logic   FilterLogic    `json:"logic,omitempty"`
	Clauses []FilterClause `json:"clauses"`
	Limit   int            `json:"limit,omitempty"`
	Offset  int            `json:"offset,omitempty"`
}

func cloneValidationRules(src ValidationRules) ValidationRules {
	dst := src
	if src.Min != nil {
		v := *src.Min
		dst.Min = &v
	}
	if src.Max != nil {
		v := *src.Max
		dst.Max = &v
	}
	if len(src.Options) > 0 {
		dst.Options = make([]SelectOption, len(src.Options))
		copy(dst.Options, src.Options)
	}
	return dst
}

func cloneValueAny(v any) any {
	if v == nil {
		return nil
	}
	switch typed := v.(type) {
	case []string:
		cp := make([]string, len(typed))
		copy(cp, typed)
		return cp
	case []any:
		raw, err := json.Marshal(typed)
		if err != nil {
			return typed
		}
		var out any
		if err := json.Unmarshal(raw, &out); err != nil {
			return typed
		}
		return out
	case map[string]any:
		raw, err := json.Marshal(typed)
		if err != nil {
			return typed
		}
		var out map[string]any
		if err := json.Unmarshal(raw, &out); err != nil {
			return typed
		}
		return out
	default:
		return typed
	}
}

func cloneDefinition(src FieldDefinition) FieldDefinition {
	dst := src
	dst.Validation = cloneValidationRules(src.Validation)
	dst.DefaultValue = cloneValueAny(src.DefaultValue)
	if src.ArchivedAt != nil {
		t := *src.ArchivedAt
		dst.ArchivedAt = &t
	}
	return dst
}

func cloneFieldValue(src FieldValue) FieldValue {
	dst := src
	dst.Value = cloneValueAny(src.Value)
	if src.ValueText != nil {
		s := *src.ValueText
		dst.ValueText = &s
	}
	if src.ValueNumber != nil {
		n := *src.ValueNumber
		dst.ValueNumber = &n
	}
	if src.ValueInt != nil {
		i := *src.ValueInt
		dst.ValueInt = &i
	}
	if src.ValueBool != nil {
		b := *src.ValueBool
		dst.ValueBool = &b
	}
	return dst
}
