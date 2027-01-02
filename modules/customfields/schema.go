package customfields

import (
	"fmt"
	"sort"
)

const jsonSchemaDraft202012 = "https://json-schema.org/draft/2020-12/schema"

// buildJSONSchema builds a JSON Schema Draft 2020-12 document from active definitions.
// When publicOnly is true, InternalOnly definitions are omitted.
func buildJSONSchema(entityType string, defs []FieldDefinition, publicOnly bool) map[string]any {
	ordered := make([]FieldDefinition, 0, len(defs))
	for _, d := range defs {
		if !d.Active || d.ArchivedAt != nil {
			continue
		}
		if publicOnly && d.InternalOnly {
			continue
		}
		ordered = append(ordered, d)
	}

	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].Position != ordered[j].Position {
			return ordered[i].Position < ordered[j].Position
		}
		return ordered[i].Key < ordered[j].Key
	})

	properties := make(map[string]any, len(ordered))
	required := make([]string, 0)

	for _, def := range ordered {
		properties[def.Key] = fieldDefinitionToJSONSchema(def)
		if def.Validation.Required {
			required = append(required, def.Key)
		}
	}

	schema := map[string]any{
		"$schema":              jsonSchemaDraft202012,
		"title":                fmt.Sprintf("%s Custom Fields", entityType),
		"type":                 "object",
		"x-entity-type":        entityType,
		"properties":           properties,
		"additionalProperties": false,
	}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func fieldDefinitionToJSONSchema(def FieldDefinition) map[string]any {
	prop := map[string]any{
		"title":        def.Label,
		"x-field-type": string(def.Type),
		"x-position":   def.Position,
	}
	if def.Description != "" {
		prop["description"] = def.Description
	}
	if def.Group != "" {
		prop["x-group"] = def.Group
	}
	if def.ReadOnly {
		prop["readOnly"] = true
	}
	if def.InternalOnly {
		prop["x-internal-only"] = true
	}
	if def.Searchable {
		prop["x-searchable"] = true
	}
	if def.Validation.Unique {
		prop["x-unique"] = true
	}
	if def.DefaultValue != nil {
		prop["default"] = cloneValueAny(def.DefaultValue)
	}

	switch def.Type {
	case FieldTypeText, FieldTypeTextarea:
		prop["type"] = "string"
		applyStringSchemaConstraints(prop, def.Validation)

	case FieldTypeEmail:
		prop["type"] = "string"
		prop["format"] = "email"
		applyStringSchemaConstraints(prop, def.Validation)

	case FieldTypeURL:
		prop["type"] = "string"
		prop["format"] = "uri"
		applyStringSchemaConstraints(prop, def.Validation)

	case FieldTypePhone:
		prop["type"] = "string"
		applyStringSchemaConstraints(prop, def.Validation)
		if _, hasPattern := prop["pattern"]; !hasPattern {
			prop["pattern"] = phonePattern.String()
		}

	case FieldTypeDate:
		prop["type"] = "string"
		prop["format"] = "date"
		applyStringSchemaConstraints(prop, def.Validation)

	case FieldTypeDateTime:
		prop["type"] = "string"
		prop["format"] = "date-time"
		applyStringSchemaConstraints(prop, def.Validation)

	case FieldTypeInteger:
		prop["type"] = "integer"
		applyNumericSchemaConstraints(prop, def.Validation)

	case FieldTypeMoneyCents:
		prop["type"] = "integer"
		prop["x-unit"] = "cents"
		applyNumericSchemaConstraints(prop, def.Validation)

	case FieldTypeNumber:
		prop["type"] = "number"
		applyNumericSchemaConstraints(prop, def.Validation)

	case FieldTypeBoolean:
		prop["type"] = "boolean"

	case FieldTypeSelect:
		prop["type"] = "string"
		enumVals := make([]string, 0, len(def.Validation.Options))
		metaOpts := make([]map[string]string, 0, len(def.Validation.Options))
		for _, opt := range def.Validation.Options {
			enumVals = append(enumVals, opt.Value)
			m := map[string]string{"value": opt.Value, "label": opt.Label}
			if opt.Color != "" {
				m["color"] = opt.Color
			}
			metaOpts = append(metaOpts, m)
		}
		prop["enum"] = enumVals
		prop["x-options"] = metaOpts

	case FieldTypeMultiSelect:
		prop["type"] = "array"
		prop["uniqueItems"] = true
		enumVals := make([]string, 0, len(def.Validation.Options))
		metaOpts := make([]map[string]string, 0, len(def.Validation.Options))
		for _, opt := range def.Validation.Options {
			enumVals = append(enumVals, opt.Value)
			m := map[string]string{"value": opt.Value, "label": opt.Label}
			if opt.Color != "" {
				m["color"] = opt.Color
			}
			metaOpts = append(metaOpts, m)
		}
		prop["items"] = map[string]any{
			"type": "string",
			"enum": enumVals,
		}
		prop["x-options"] = metaOpts
		if def.Validation.MinLen > 0 {
			prop["minItems"] = def.Validation.MinLen
		}
		if def.Validation.MaxLen > 0 {
			prop["maxItems"] = def.Validation.MaxLen
		}

	case FieldTypeRelation:
		prop["type"] = "string"
		if def.Validation.RelationEntityType != "" {
			prop["x-relation-entity-type"] = def.Validation.RelationEntityType
		}
		applyStringSchemaConstraints(prop, def.Validation)

	case FieldTypeJSON:
		prop["type"] = []string{"object", "array", "string", "number", "boolean", "null"}
	}

	return prop
}

func applyStringSchemaConstraints(prop map[string]any, rules ValidationRules) {
	if rules.MinLen > 0 {
		prop["minLength"] = rules.MinLen
	}
	if rules.MaxLen > 0 {
		prop["maxLength"] = rules.MaxLen
	}
	if rules.Regex != "" {
		prop["pattern"] = rules.Regex
	}
}

func applyNumericSchemaConstraints(prop map[string]any, rules ValidationRules) {
	if rules.Min != nil {
		prop["minimum"] = *rules.Min
	}
	if rules.Max != nil {
		prop["maximum"] = *rules.Max
	}
}
