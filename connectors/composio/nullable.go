package composio

import (
	"bytes"
	"encoding/json"
)

// Nullable represents an optional JSON field with three distinct states:
// omitted (Set is false), explicit JSON null (Set is true, Null is true), or
// a concrete value (Set is true, Null is false).
//
// Struct fields of type Nullable[T] should use the json:"...,omitzero" tag so
// unset values are omitted while explicit null values serialize as JSON null.
type Nullable[T any] struct {
	// Value holds the decoded or assigned value when Set is true and Null is false.
	Value T
	// Set reports whether the field was explicitly provided.
	Set bool
	// Null reports whether the field was explicitly set to JSON null.
	Null bool
}

// Some returns a [Nullable] holding value v.
func Some[T any](v T) Nullable[T] {
	return Nullable[T]{Value: v, Set: true}
}

// Null returns a [Nullable] representing an explicit JSON null.
func Null[T any]() Nullable[T] {
	return Nullable[T]{Set: true, Null: true}
}

// IsZero reports whether n is unset, enabling json:",omitzero" to omit unset
// fields while preserving explicit null values.
func (n Nullable[T]) IsZero() bool {
	return !n.Set
}

// MarshalJSON encodes n as JSON null when n.Null is true or n.Set is false,
// and otherwise marshals n.Value.
func (n Nullable[T]) MarshalJSON() ([]byte, error) {
	if !n.Set || n.Null {
		return []byte("null"), nil
	}
	return json.Marshal(n.Value)
}

// UnmarshalJSON decodes a JSON value or null into n, distinguishing explicit
// null from a concrete value.
func (n *Nullable[T]) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		var zero T
		n.Value = zero
		n.Set = true
		n.Null = true
		return nil
	}
	var v T
	if err := json.Unmarshal(trimmed, &v); err != nil {
		return err
	}
	n.Value = v
	n.Set = true
	n.Null = false
	return nil
}
