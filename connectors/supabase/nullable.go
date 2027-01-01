package supabase

import (
	"bytes"
	"encoding/json"
	"reflect"
)

// Nullable represents an optional JSON field with three distinct states:
// unset (omitted from JSON when tagged with omitzero), explicitly null, or
// holding a value of type T.
type Nullable[T any] struct {
	// set reports whether the field was explicitly assigned (value or null).
	set bool
	// null reports whether the field was explicitly set to JSON null.
	null bool
	// value holds the underlying value when set is true and null is false.
	value T
}

// Some returns a [Nullable] holding v.
func Some[T any](v T) Nullable[T] {
	return Nullable[T]{set: true, value: v}
}

// Null returns a [Nullable] explicitly set to JSON null.
func Null[T any]() Nullable[T] {
	return Nullable[T]{set: true, null: true}
}

// IsZero reports whether n is unset. Struct fields of type [Nullable] should
// use json:"...,omitzero" so unset fields are omitted.
func (n Nullable[T]) IsZero() bool {
	return !n.set
}

// IsSet reports whether n was explicitly assigned a value or null.
func (n Nullable[T]) IsSet() bool {
	return n.set
}

// IsNull reports whether n was explicitly assigned JSON null.
func (n Nullable[T]) IsNull() bool {
	return n.set && n.null
}

// Value returns the underlying value and true when n holds a non-null value.
func (n Nullable[T]) Value() (T, bool) {
	if !n.set || n.null {
		var zero T
		return zero, false
	}
	return n.value, true
}

// cloneForWireValue enables marshalWireJSON to reveal any [Secret] wrapped in
// a [Nullable] while preserving its three-state JSON encoding.
func (n Nullable[T]) cloneForWireValue(active map[visitKey]bool, secrets *[]string) (reflect.Value, bool, error) {
	if !n.set || n.null {
		return reflect.ValueOf(n), false, nil
	}
	cloned, changed, err := cloneForWire(reflect.ValueOf(n.value), active, secrets)
	if err != nil || !changed {
		return reflect.ValueOf(n), false, err
	}
	return reflect.ValueOf(Some(cloned.Interface().(T))), true, nil
}

// MarshalJSON encodes n as JSON null when null or unset, or marshals the
// underlying value otherwise.
func (n Nullable[T]) MarshalJSON() ([]byte, error) {
	if !n.set || n.null {
		return []byte("null"), nil
	}
	return json.Marshal(n.value)
}

// UnmarshalJSON decodes a JSON value or null into n.
func (n *Nullable[T]) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		*n = Null[T]()
		return nil
	}
	var v T
	if err := json.Unmarshal(trimmed, &v); err != nil {
		return err
	}
	*n = Some(v)
	return nil
}
