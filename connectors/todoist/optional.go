package todoist

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
)

// Optional represents a three-state JSON field that distinguishes between an
// omitted field, an explicit JSON null (used to clear a field on update), and
// a present value of type T.
type Optional[T any] struct {
	// set reports whether the field was explicitly configured (either to a value
	// or to null).
	set bool
	// null reports whether the field was explicitly set to JSON null.
	null bool
	// value holds the underlying value when set is true and null is false.
	value T
}

// Some returns an [Optional] set to v.
func Some[T any](v T) Optional[T] {
	return Optional[T]{set: true, value: v}
}

// Null returns an [Optional] explicitly set to JSON null, which instructs the
// Todoist API to clear the field when supported.
func Null[T any]() Optional[T] {
	return Optional[T]{set: true, null: true}
}

// IsSet reports whether o was explicitly assigned a value or null.
func (o Optional[T]) IsSet() bool {
	return o.set
}

// IsNull reports whether o was explicitly set to JSON null.
func (o Optional[T]) IsNull() bool {
	return o.set && o.null
}

// IsZero reports whether o is unset so encoding/json omits it when tagged with
// omitzero.
func (o Optional[T]) IsZero() bool {
	return !o.set
}

// Value returns the stored value and true when o holds a non-null value, or
// the zero value of T and false otherwise.
func (o Optional[T]) Value() (T, bool) {
	if !o.set || o.null {
		var zero T
		return zero, false
	}
	return o.value, true
}

// MarshalJSON encodes o as JSON null when unset or explicitly null, or encodes
// the underlying value otherwise. Pair with the omitzero struct tag to omit
// unset fields from request payloads.
func (o Optional[T]) MarshalJSON() ([]byte, error) {
	if !o.set || o.null {
		return []byte("null"), nil
	}
	return json.Marshal(o.value)
}

// UnmarshalJSON decodes a JSON value or explicit null into o.
func (o *Optional[T]) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		*o = Null[T]()
		return nil
	}
	var v T
	if err := json.Unmarshal(trimmed, &v); err != nil {
		return err
	}
	*o = Some(v)
	return nil
}

// ExtraFields stores unrecognized JSON object keys decoded from an API
// response in [ExtraFields.Extra] so that reading an object and marshaling it
// back preserves unknown fields without data loss.
type ExtraFields struct {
	// Extra holds unrecognized JSON object keys preserved on read and written
	// back when marshaling to JSON.
	Extra map[string]json.RawMessage `json:"-"`
}

// unmarshalWithUnknown decodes a JSON object into dst (a pointer to a struct
// alias without custom UnmarshalJSON) and records any unrecognized top-level
// keys in extra.Extra. A JSON null value is treated as a no-op.
func unmarshalWithUnknown(data []byte, dst any, extra *ExtraFields) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	if err := json.Unmarshal(trimmed, dst); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &all); err != nil {
		return err
	}
	known := knownJSONKeys(reflect.TypeOf(dst).Elem())
	var unknown map[string]json.RawMessage
	for k, v := range all {
		if _, ok := known[k]; ok {
			continue
		}
		if unknown == nil {
			unknown = make(map[string]json.RawMessage)
		}
		raw := make(json.RawMessage, len(v))
		copy(raw, v)
		unknown[k] = raw
	}
	extra.Extra = unknown
	return nil
}

// marshalWithUnknown encodes src (a struct alias without custom MarshalJSON)
// and merges any preserved unknown keys from extra.Extra without overwriting
// known keys.
func marshalWithUnknown(src any, extra ExtraFields) ([]byte, error) {
	base, err := json.Marshal(src)
	if err != nil {
		return nil, err
	}
	if len(extra.Extra) == 0 {
		return base, nil
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(base, &obj); err != nil {
		return nil, errors.New("todoist: cannot merge unknown fields into non-object JSON")
	}
	for k, v := range extra.Extra {
		if _, exists := obj[k]; !exists {
			obj[k] = v
		}
	}
	return json.Marshal(obj)
}

// knownJSONKeys collects the top-level JSON field names declared on struct
// type t, recursing into anonymous embedded structs.
func knownJSONKeys(t reflect.Type) map[string]struct{} {
	keys := make(map[string]struct{})
	collectKnownJSONKeys(t, keys)
	return keys
}

// collectKnownJSONKeys populates dst with the JSON tag names of struct type t.
func collectKnownJSONKeys(t reflect.Type, dst map[string]struct{}) {
	for i := range t.NumField() {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		tag := f.Tag.Get("json")
		name, _, _ := strings.Cut(tag, ",")
		if name == "-" {
			continue
		}
		if f.Anonymous && name == "" {
			ft := f.Type
			for ft.Kind() == reflect.Pointer {
				ft = ft.Elem()
			}
			if ft.Kind() == reflect.Struct {
				collectKnownJSONKeys(ft, dst)
			}
			continue
		}
		if name == "" {
			name = f.Name
		}
		dst[name] = struct{}{}
	}
}
