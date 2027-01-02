package sdkmcp

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// invalidArgError returns a standardized invalid_arguments ToolError.
func invalidArgError(msg, hint string) *ToolError {
	return NewToolError(CodeInvalidArguments, msg, hint)
}

// String reads an optional trimmed string argument from c.Arguments.
// It returns ("", nil) when key is absent or nil, and an invalid_arguments
// *ToolError when the value is not a string.
func (c ToolCall) String(key string) (string, error) {
	v, ok := c.Arguments[key]
	if !ok || v == nil {
		return "", nil
	}
	s, ok := v.(string)
	if !ok {
		return "", invalidArgError(
			fmt.Sprintf("Field %q must be a string.", key),
			fmt.Sprintf("Pass a string value for %q.", key),
		)
	}
	return strings.TrimSpace(s), nil
}

// RequiredString reads a required non-empty trimmed string argument.
func (c ToolCall) RequiredString(key string) (string, error) {
	s, err := c.String(key)
	if err != nil {
		return "", err
	}
	if s == "" {
		return "", invalidArgError(
			fmt.Sprintf("Missing required field %q.", key),
			fmt.Sprintf("Provide a non-empty string for %q.", key),
		)
	}
	return s, nil
}

// StringPtr reads an optional trimmed string pointer. It returns (nil, nil)
// when key is absent or nil, allowing callers to distinguish "not provided"
// from an explicit empty string.
func (c ToolCall) StringPtr(key string) (*string, error) {
	v, ok := c.Arguments[key]
	if !ok || v == nil {
		return nil, nil
	}
	s, ok := v.(string)
	if !ok {
		return nil, invalidArgError(
			fmt.Sprintf("Field %q must be a string.", key),
			fmt.Sprintf("Pass a string value for %q.", key),
		)
	}
	trimmed := strings.TrimSpace(s)
	return &trimmed, nil
}

// parseIntValue converts a JSON-decoded numeric value into an exact int.
func parseIntValue(key string, v any) (int, error) {
	switch n := v.(type) {
	case int:
		return n, nil
	case int64:
		return int(n), nil
	case json.Number:
		i, err := strconv.ParseInt(strings.TrimSpace(n.String()), 10, strconv.IntSize)
		if err != nil {
			return 0, invalidArgError(
				fmt.Sprintf("Field %q must be an integer.", key),
				fmt.Sprintf("Provide a whole integer for %q.", key),
			)
		}
		return int(i), nil
	case float64:
		if math.IsNaN(n) || math.IsInf(n, 0) || math.Trunc(n) != n || n < float64(math.MinInt) || n > float64(math.MaxInt) {
			return 0, invalidArgError(
				fmt.Sprintf("Field %q must be an integer.", key),
				fmt.Sprintf("Provide a whole integer for %q.", key),
			)
		}
		return int(n), nil
	default:
		return 0, invalidArgError(
			fmt.Sprintf("Field %q must be an integer.", key),
			fmt.Sprintf("Provide a whole integer for %q.", key),
		)
	}
}

// Int reads an optional integer argument, returning (0, nil) when absent or nil.
func (c ToolCall) Int(key string) (int, error) {
	v, ok := c.Arguments[key]
	if !ok || v == nil {
		return 0, nil
	}
	return parseIntValue(key, v)
}

// RequiredInt reads a required integer argument.
func (c ToolCall) RequiredInt(key string) (int, error) {
	v, ok := c.Arguments[key]
	if !ok || v == nil {
		return 0, invalidArgError(
			fmt.Sprintf("Missing required integer field %q.", key),
			fmt.Sprintf("Provide a whole integer for %q.", key),
		)
	}
	return parseIntValue(key, v)
}

// IntPtr reads an optional integer pointer, returning (nil, nil) when absent or nil.
func (c ToolCall) IntPtr(key string) (*int, error) {
	v, ok := c.Arguments[key]
	if !ok || v == nil {
		return nil, nil
	}
	n, err := parseIntValue(key, v)
	if err != nil {
		return nil, err
	}
	return &n, nil
}

// Bool reads an optional boolean argument, returning (false, nil) when absent or nil.
func (c ToolCall) Bool(key string) (bool, error) {
	v, ok := c.Arguments[key]
	if !ok || v == nil {
		return false, nil
	}
	b, ok := v.(bool)
	if !ok {
		return false, invalidArgError(
			fmt.Sprintf("Field %q must be a boolean.", key),
			fmt.Sprintf("Pass true or false for %q.", key),
		)
	}
	return b, nil
}

// RequiredBool reads a required boolean argument.
func (c ToolCall) RequiredBool(key string) (bool, error) {
	v, ok := c.Arguments[key]
	if !ok || v == nil {
		return false, invalidArgError(
			fmt.Sprintf("Missing required boolean field %q.", key),
			fmt.Sprintf("Pass true or false for %q.", key),
		)
	}
	b, ok := v.(bool)
	if !ok {
		return false, invalidArgError(
			fmt.Sprintf("Field %q must be a boolean.", key),
			fmt.Sprintf("Pass true or false for %q.", key),
		)
	}
	return b, nil
}

// BoolPtr reads an optional boolean pointer, returning (nil, nil) when absent or nil.
func (c ToolCall) BoolPtr(key string) (*bool, error) {
	v, ok := c.Arguments[key]
	if !ok || v == nil {
		return nil, nil
	}
	b, ok := v.(bool)
	if !ok {
		return nil, invalidArgError(
			fmt.Sprintf("Field %q must be a boolean.", key),
			fmt.Sprintf("Pass true or false for %q.", key),
		)
	}
	return &b, nil
}

// StringSlice reads an optional list of strings from c.Arguments. It accepts
// both []any (standard JSON decoding) and []string, trims each entry, and
// rejects non-array values or non-string items.
func (c ToolCall) StringSlice(key string) ([]string, error) {
	v, ok := c.Arguments[key]
	if !ok || v == nil {
		return nil, nil
	}
	switch items := v.(type) {
	case []string:
		out := make([]string, 0, len(items))
		for _, item := range items {
			if trimmed := strings.TrimSpace(item); trimmed != "" {
				out = append(out, trimmed)
			}
		}
		return out, nil
	case []any:
		out := make([]string, 0, len(items))
		for idx, raw := range items {
			s, ok := raw.(string)
			if !ok {
				return nil, invalidArgError(
					fmt.Sprintf("Element %d of %q must be a string.", idx, key),
					fmt.Sprintf("Provide an array of strings for %q.", key),
				)
			}
			if trimmed := strings.TrimSpace(s); trimmed != "" {
				out = append(out, trimmed)
			}
		}
		return out, nil
	default:
		return nil, invalidArgError(
			fmt.Sprintf("Field %q must be an array of strings.", key),
			fmt.Sprintf("Provide an array of strings for %q.", key),
		)
	}
}

// Date reads an optional calendar date in YYYY-MM-DD format. It returns
// (time.Time{}, false, nil) when key is absent, nil, or an empty string.
func (c ToolCall) Date(key string) (time.Time, bool, error) {
	s, err := c.String(key)
	if err != nil {
		return time.Time{}, false, err
	}
	if s == "" {
		return time.Time{}, false, nil
	}
	parsed, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return time.Time{}, false, invalidArgError(
			fmt.Sprintf("Field %q must be a valid date in YYYY-MM-DD format.", key),
			fmt.Sprintf("Pass a calendar date like \"2027-01-15\" for %q.", key),
		)
	}
	return parsed.UTC(), true, nil
}

// RequiredDate reads a required calendar date in YYYY-MM-DD format.
func (c ToolCall) RequiredDate(key string) (time.Time, error) {
	d, ok, err := c.Date(key)
	if err != nil {
		return time.Time{}, err
	}
	if !ok {
		return time.Time{}, invalidArgError(
			fmt.Sprintf("Missing required date field %q.", key),
			fmt.Sprintf("Provide a calendar date in YYYY-MM-DD format for %q.", key),
		)
	}
	return d, nil
}

// DatePtr reads an optional calendar date pointer in YYYY-MM-DD format. It
// returns (nil, nil) when key is absent, nil, or empty.
func (c ToolCall) DatePtr(key string) (*time.Time, error) {
	d, ok, err := c.Date(key)
	if err != nil || !ok {
		return nil, err
	}
	return &d, nil
}

// RejectUnusedArgs returns an invalid_arguments *ToolError if any key in
// forbidden is present in c.Arguments with a non-nil, non-empty value.
// Use this on multi-action tools so irrelevant parameters are never silently ignored.
func (c ToolCall) RejectUnusedArgs(action string, forbidden ...string) error {
	for _, key := range forbidden {
		v, ok := c.Arguments[key]
		if !ok || v == nil {
			continue
		}
		if s, isStr := v.(string); isStr && strings.TrimSpace(s) == "" {
			continue
		}
		return invalidArgError(
			fmt.Sprintf("Parameter %q is not used by action %q.", key, action),
			fmt.Sprintf("Remove %q or choose the matching action.", key),
		)
	}
	return nil
}
