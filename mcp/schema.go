package sdkmcp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
)

// compiledSchema holds a validated JSON Schema object and its resolved validator.
type compiledSchema struct {
	// schema is the parsed root JSON Schema.
	schema *jsonschema.Schema
	// resolved is the compiled jsonschema-go validator.
	resolved *jsonschema.Resolved
	// rejectUnknown is true when additionalProperties is omitted and no patternProperties exist.
	rejectUnknown bool
}

// unmarshalObjectUseNumber decodes a JSON object into a map while preserving
// exact numeric representations as json.Number instead of float64.
func unmarshalObjectUseNumber(raw []byte) (map[string]any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var obj map[string]any
	if err := dec.Decode(&obj); err != nil {
		return nil, err
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		return nil, fmt.Errorf("unexpected trailing JSON data")
	}
	return obj, nil
}

// compileInputSchema parses and resolves a tool's InputSchema, rejecting invalid
// JSON, non-object root schemas, and unresolvable JSON Schema definitions.
func compileInputSchema(toolName string, raw json.RawMessage) (*compiledSchema, error) {
	if len(raw) == 0 {
		raw = defaultInputSchema
	}
	var s jsonschema.Schema
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, fmt.Errorf("sdkmcp: tool %q has invalid InputSchema: %w", toolName, err)
	}
	if s.Type != "object" {
		return nil, fmt.Errorf("sdkmcp: tool %q InputSchema must have type \"object\"", toolName)
	}
	resolved, err := s.Resolve(nil)
	if err != nil {
		return nil, fmt.Errorf("sdkmcp: tool %q InputSchema failed to resolve: %w", toolName, err)
	}
	return &compiledSchema{
		schema:        &s,
		resolved:      resolved,
		rejectUnknown: s.AdditionalProperties == nil && len(s.PatternProperties) == 0,
	}, nil
}

// validateOutputSchema verifies that an optional OutputSchema is a valid,
// resolvable JSON Schema.
func validateOutputSchema(toolName string, raw json.RawMessage) error {
	if len(raw) == 0 {
		return nil
	}
	var s jsonschema.Schema
	if err := json.Unmarshal(raw, &s); err != nil {
		return fmt.Errorf("sdkmcp: tool %q has invalid OutputSchema: %w", toolName, err)
	}
	if _, err := s.Resolve(nil); err != nil {
		return fmt.Errorf("sdkmcp: tool %q OutputSchema failed to resolve: %w", toolName, err)
	}
	return nil
}

// validate checks args against the compiled input schema and returns an
// actionable *ToolError citing the offending field without echoing received values.
func (cs *compiledSchema) validate(args map[string]any) *ToolError {
	for _, reqField := range cs.schema.Required {
		if _, ok := args[reqField]; !ok {
			return NewToolError(
				CodeInvalidArguments,
				fmt.Sprintf("Missing required field %q.", reqField),
				fmt.Sprintf("Provide a valid value for %q matching the tool input schema.", reqField),
			)
		}
	}

	if cs.rejectUnknown {
		keys := make([]string, 0, len(args))
		for k := range args {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if _, ok := cs.schema.Properties[k]; !ok {
				return NewToolError(
					CodeInvalidArguments,
					fmt.Sprintf("Unknown field %q.", k),
					fmt.Sprintf("Remove %q and pass only fields declared in the tool input schema.", k),
				)
			}
		}
	}

	if err := cs.resolved.Validate(normalizeNumbersForSchema(args)); err != nil {
		field := extractSchemaErrorField(err, cs.schema)
		if field != "" {
			return NewToolError(
				CodeInvalidArguments,
				fmt.Sprintf("Invalid value for field %q.", field),
				fmt.Sprintf("Provide a value for %q that matches the tool input schema.", field),
			)
		}
		return NewToolError(
			CodeInvalidArguments,
			"Tool arguments do not match the input schema.",
			"Check required fields, types, and constraints in the tool input schema and retry.",
		)
	}
	return nil
}

// normalizeNumbersForSchema recursively converts json.Number values into exact
// int64 (or float64 for decimals) on a copy so jsonschema-go validates numeric
// and integer types accurately without mutating the original argument map.
func normalizeNumbersForSchema(v any) any {
	switch val := v.(type) {
	case json.Number:
		if i, err := val.Int64(); err == nil {
			return i
		}
		if f, err := val.Float64(); err == nil {
			return f
		}
		return val
	case map[string]any:
		out := make(map[string]any, len(val))
		for k, item := range val {
			out[k] = normalizeNumbersForSchema(item)
		}
		return out
	case []any:
		out := make([]any, len(val))
		for i, item := range val {
			out[i] = normalizeNumbersForSchema(item)
		}
		return out
	default:
		return v
	}
}

// extractSchemaErrorField extracts a declared property name referenced in a
// jsonschema validation error without exposing any received argument values.
func extractSchemaErrorField(err error, schema *jsonschema.Schema) string {
	msg := err.Error()
	props := make([]string, 0, len(schema.Properties))
	for name := range schema.Properties {
		props = append(props, name)
	}
	sort.Strings(props)
	for _, name := range props {
		if strings.Contains(msg, "/"+name) || strings.Contains(msg, `"`+name+`"`) {
			return name
		}
	}
	return ""
}
