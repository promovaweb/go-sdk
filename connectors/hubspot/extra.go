package hubspot

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
)

// unmarshalWithExtra decodes data into dst (an alias of a resource struct) and
// stores any unknown top-level JSON keys in *extra so they survive JSON
// round-trips. JSON null is treated as a no-op.
func unmarshalWithExtra[A any](data []byte, dst *A, extra *map[string]json.RawMessage) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var decoded A
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	_ = json.Unmarshal(data, &all)
	for _, name := range knownJSONFieldNames(reflect.TypeFor[A]()) {
		delete(all, name)
	}
	*dst = decoded
	if len(all) > 0 {
		*extra = all
	}
	return nil
}

// marshalWithExtra encodes v (an alias of a resource struct) merged with any
// unknown fields preserved in extra. Known struct fields take precedence over
// duplicate keys in extra.
func marshalWithExtra[A any](v A, extra map[string]json.RawMessage) ([]byte, error) {
	base, err := json.Marshal(v)
	if err != nil || len(extra) == 0 {
		return base, err
	}
	var merged map[string]json.RawMessage
	_ = json.Unmarshal(base, &merged)
	out := make(map[string]json.RawMessage, len(extra)+len(merged))
	for k, val := range extra {
		out[k] = val
	}
	for k, val := range merged {
		out[k] = val
	}
	return json.Marshal(out)
}

// nonNilSlice returns s if non-nil, or an empty non-nil slice so required
// OpenAPI array fields marshal as [] instead of null without mutating the
// caller's struct.
func nonNilSlice[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// knownJSONFieldNames returns the top-level JSON key names declared on struct
// type t.
func knownJSONFieldNames(t reflect.Type) []string {
	names := make([]string, 0, t.NumField())
	for i := range t.NumField() {
		tag := t.Field(i).Tag.Get("json")
		name, _, _ := strings.Cut(tag, ",")
		if name != "" && name != "-" {
			names = append(names, name)
		}
	}
	return names
}
