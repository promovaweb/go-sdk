package clickup

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
)

// knownJSONFields returns the set of top-level JSON field names tagged on
// struct type t.
func knownJSONFields(t reflect.Type) map[string]struct{} {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	known := make(map[string]struct{}, t.NumField())
	for i := range t.NumField() {
		name, _, _ := strings.Cut(t.Field(i).Tag.Get("json"), ",")
		if name != "" && name != "-" {
			known[name] = struct{}{}
		}
	}
	return known
}

// unmarshalWithExtra decodes a JSON object into aliasDst (a pointer to a
// non-method alias of a domain struct) and captures any unknown keys into
// *extra so undocumented ClickUp fields are preserved across round-trips.
// JSON null is accepted as a no-op.
func unmarshalWithExtra(data []byte, aliasDst any, extra *map[string]json.RawMessage) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	if err := json.Unmarshal(trimmed, aliasDst); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	_ = json.Unmarshal(trimmed, &all)
	known := knownJSONFields(reflect.TypeOf(aliasDst))
	for k := range known {
		delete(all, k)
	}
	if len(all) > 0 {
		*extra = all
	} else {
		*extra = nil
	}
	return nil
}

// marshalWithExtra encodes aliasSrc (a non-method alias value of a domain
// struct) and merges any preserved unknown fields from extra back into the
// output JSON object without overwriting known fields.
func marshalWithExtra(aliasSrc any, extra map[string]json.RawMessage) ([]byte, error) {
	base, err := json.Marshal(aliasSrc)
	if err != nil {
		return nil, err
	}
	if len(extra) == 0 {
		return base, nil
	}
	var merged map[string]json.RawMessage
	_ = json.Unmarshal(base, &merged)
	for k, v := range extra {
		if _, exists := merged[k]; !exists {
			merged[k] = v
		}
	}
	return json.Marshal(merged)
}
