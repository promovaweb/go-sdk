package n8n

import (
	"bytes"
	"encoding/json"
)

// Nullable represents an optional JSON field that distinguishes between three
// states: unset (omitted from JSON when tagged with omitzero), explicit null,
// and a concrete value of type T.
type Nullable[T any] struct {
	// Val holds the concrete value when Set is true and IsNull is false.
	Val T
	// Set reports whether the field was explicitly provided.
	Set bool
	// IsNull reports whether the field was explicitly set to JSON null.
	IsNull bool
}

// Value returns a [Nullable] holding v.
func Value[T any](v T) Nullable[T] {
	return Nullable[T]{Val: v, Set: true}
}

// Null returns a [Nullable] explicitly set to JSON null.
func Null[T any]() Nullable[T] {
	return Nullable[T]{Set: true, IsNull: true}
}

// IsZero reports whether n is unset, allowing encoding/json with the omitzero
// tag to omit unset fields while still encoding explicit null or zero values.
func (n Nullable[T]) IsZero() bool {
	return !n.Set
}

// MarshalJSON encodes n as JSON null when IsNull is true or unset, and
// otherwise marshals Val.
func (n Nullable[T]) MarshalJSON() ([]byte, error) {
	if !n.Set || n.IsNull {
		return []byte("null"), nil
	}
	return json.Marshal(n.Val)
}

// UnmarshalJSON decodes JSON null into an explicit null [Nullable], or decodes
// any other JSON value into Val.
func (n *Nullable[T]) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		var zero T
		n.Val = zero
		n.Set = true
		n.IsNull = true
		return nil
	}
	var v T
	if err := json.Unmarshal(trimmed, &v); err != nil {
		return err
	}
	n.Val = v
	n.Set = true
	n.IsNull = false
	return nil
}
