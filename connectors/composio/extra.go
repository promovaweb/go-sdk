package composio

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
	*dst = decoded
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err == nil {
		for _, name := range knownJSONFieldNames(reflect.TypeFor[A]()) {
			delete(all, name)
		}
		if len(all) > 0 {
			*extra = all
		}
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

// knownJSONFieldNames returns the top-level JSON key names declared on struct
// type t.
func knownJSONFieldNames(t reflect.Type) []string {
	names := make([]string, 0, t.NumField())
	for i := range t.NumField() {
		f := t.Field(i)
		tag := f.Tag.Get("json")
		name, _, _ := strings.Cut(tag, ",")
		if name != "" && name != "-" {
			names = append(names, name)
		}
	}
	return names
}
