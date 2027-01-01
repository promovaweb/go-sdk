package brevo

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"reflect"
)

// secretType is the cached reflect.Type of [Secret].
var secretType = reflect.TypeFor[Secret]()

// redactedValue is the placeholder emitted whenever a [Secret] is formatted,
// logged, or marshaled.
const redactedValue = "[REDACTED]"

// Secret wraps a sensitive credential string so that formatting, logging, and
// text or JSON marshaling always emit a redacted placeholder instead of the
// underlying value. The zero value is an empty secret; struct fields holding
// optional secrets should use json:"...,omitzero" so zero values are omitted
// instead of marshaled as "[REDACTED]". Two secrets with the same content are
// not equal under ==; compare revealed values in constant time.
//
// When a request body containing exported [Secret] fields is passed to the
// client, the client clones only the parts containing secrets, enables an
// unexported wire flag on the copy, and delegates encoding to [json.Marshal]
// so struct tags, embedded structs, byte slices, and custom [json.Marshaler]
// implementations behave identically to the standard library. A [Secret] held
// exclusively inside an unexported field of a type with a custom
// [json.Marshaler] is not reachable by reflection and is not revealed.
type Secret struct {
	// value points to the raw credential. fmt cannot call methods on values held
	// in unexported fields, so it prints them by reflection; behind a pointer it
	// prints an address instead of the credential.
	value *string
	// wire enables MarshalJSON and MarshalText to emit the raw credential on
	// internal wire copies created by marshalRequestBody. String, GoString,
	// Format, and LogValue always redact regardless of wire.
	wire bool
}

// NewSecret returns a [Secret] containing value.
func NewSecret(value string) Secret {
	return Secret{value: &value}
}

// Reveal returns the raw underlying credential string. Callers must avoid
// logging or persisting the returned value.
func (s Secret) Reveal() string {
	if s.value == nil {
		return ""
	}
	return *s.value
}

// IsZero reports whether the secret holds an empty value.
func (s Secret) IsZero() bool {
	return s.Reveal() == ""
}

// String implements [fmt.Stringer] and always returns a redacted placeholder.
func (s Secret) String() string {
	return redactedValue
}

// GoString implements [fmt.GoStringer] and always returns a redacted
// representation.
func (s Secret) GoString() string {
	return "brevo.Secret(" + redactedValue + ")"
}

// Format implements [fmt.Formatter] so every formatting verb, including %v,
// %+v, %#v, %s, %q, and %x, emits a redacted value rather than the raw secret.
func (s Secret) Format(state fmt.State, verb rune) {
	switch verb {
	case 'q':
		_, _ = fmt.Fprintf(state, "%q", redactedValue)
	case 'v':
		if state.Flag('#') {
			_, _ = io.WriteString(state, s.GoString())
			return
		}
		_, _ = io.WriteString(state, redactedValue)
	default:
		_, _ = io.WriteString(state, redactedValue)
	}
}

// LogValue implements [slog.LogValuer] and always returns a redacted string
// attribute.
func (s Secret) LogValue() slog.Value {
	return slog.StringValue(redactedValue)
}

// MarshalText implements [encoding.TextMarshaler] and emits the redacted
// placeholder unless s is an internal wire copy created for HTTP transmission.
func (s Secret) MarshalText() ([]byte, error) {
	if s.wire {
		return []byte(s.Reveal()), nil
	}
	return []byte(redactedValue), nil
}

// MarshalJSON implements [json.Marshaler] and encodes the redacted placeholder
// unless s is an internal wire copy created for HTTP transmission.
func (s Secret) MarshalJSON() ([]byte, error) {
	if s.wire {
		return json.Marshal(s.Reveal())
	}
	return json.Marshal(redactedValue)
}

// UnmarshalJSON decodes a JSON string or null into s. Following the Go
// encoding/json convention, JSON null is a no-op that leaves s untouched. An
// empty JSON string "" decodes to the zero secret; any non-string token
// returns an error without exposing the raw input.
func (s *Secret) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	var raw string
	if err := json.Unmarshal(trimmed, &raw); err != nil {
		return errors.New("brevo: secret must be a JSON string or null")
	}
	if raw == "" {
		*s = Secret{}
		return nil
	}
	*s = NewSecret(raw)
	return nil
}

// visitKey identifies a visited pointer, map, or slice on the active recursion
// stack for cycle detection.
type visitKey struct {
	// ptr is the underlying memory address of the reference value.
	ptr uintptr
	// typ disambiguates values sharing an address (such as a struct and its
	// first field).
	typ reflect.Type
}

// cloneForWire returns a copy of rv with every reachable [Secret] replaced by
// a wire-enabled copy and records each non-empty secret value in *secrets.
// When no [Secret] is present in rv, it returns rv unchanged with changed=false
// without allocating. Cycles in pointers, maps, or slices return an error.
func cloneForWire(rv reflect.Value, active map[visitKey]bool, secrets *[]string) (reflect.Value, bool, error) {
	if rv.Type() == secretType {
		s := rv.Interface().(Secret)
		if !s.IsZero() {
			*secrets = append(*secrets, s.Reveal())
		}
		return reflect.ValueOf(Secret{value: s.value, wire: true}), true, nil
	}

	switch rv.Kind() {
	case reflect.Pointer:
		if rv.IsNil() {
			return rv, false, nil
		}
		key := visitKey{ptr: rv.Pointer(), typ: rv.Type()}
		if active[key] {
			return reflect.Value{}, false, errors.New("brevo: cyclic reference in request body")
		}
		active[key] = true
		defer delete(active, key)

		elem, changed, err := cloneForWire(rv.Elem(), active, secrets)
		if err != nil || !changed {
			return rv, false, err
		}
		p := reflect.New(rv.Type().Elem())
		p.Elem().Set(elem)
		return p, true, nil

	case reflect.Interface:
		if rv.IsNil() {
			return rv, false, nil
		}
		elem, changed, err := cloneForWire(rv.Elem(), active, secrets)
		if err != nil || !changed {
			return rv, false, err
		}
		return elem, true, nil

	case reflect.Slice:
		if rv.IsNil() || rv.Len() == 0 {
			return rv, false, nil
		}
		key := visitKey{ptr: rv.Pointer(), typ: rv.Type()}
		if active[key] {
			return reflect.Value{}, false, errors.New("brevo: cyclic reference in request body")
		}
		active[key] = true
		defer delete(active, key)

		var out reflect.Value
		changed := false
		for i := range rv.Len() {
			elem, elemChanged, err := cloneForWire(rv.Index(i), active, secrets)
			if err != nil {
				return reflect.Value{}, false, err
			}
			if elemChanged {
				if !changed {
					out = reflect.MakeSlice(rv.Type(), rv.Len(), rv.Len())
					reflect.Copy(out, rv)
					changed = true
				}
				out.Index(i).Set(elem)
			}
		}
		if !changed {
			return rv, false, nil
		}
		return out, true, nil

	case reflect.Array:
		var out reflect.Value
		changed := false
		for i := range rv.Len() {
			elem, elemChanged, err := cloneForWire(rv.Index(i), active, secrets)
			if err != nil {
				return reflect.Value{}, false, err
			}
			if elemChanged {
				if !changed {
					out = reflect.New(rv.Type()).Elem()
					out.Set(rv)
					changed = true
				}
				out.Index(i).Set(elem)
			}
		}
		if !changed {
			return rv, false, nil
		}
		return out, true, nil

	case reflect.Map:
		if rv.IsNil() || rv.Len() == 0 {
			return rv, false, nil
		}
		key := visitKey{ptr: rv.Pointer(), typ: rv.Type()}
		if active[key] {
			return reflect.Value{}, false, errors.New("brevo: cyclic reference in request body")
		}
		active[key] = true
		defer delete(active, key)

		type mapPair struct {
			k reflect.Value
			v reflect.Value
		}
		pairs := make([]mapPair, 0, rv.Len())
		changed := false
		iter := rv.MapRange()
		for iter.Next() {
			mk, kChanged, err := cloneForWire(iter.Key(), active, secrets)
			if err != nil {
				return reflect.Value{}, false, err
			}
			mv, vChanged, err := cloneForWire(iter.Value(), active, secrets)
			if err != nil {
				return reflect.Value{}, false, err
			}
			if kChanged || vChanged {
				changed = true
			}
			pairs = append(pairs, mapPair{k: mk, v: mv})
		}
		if !changed {
			return rv, false, nil
		}
		out := reflect.MakeMapWithSize(rv.Type(), len(pairs))
		for _, p := range pairs {
			out.SetMapIndex(p.k, p.v)
		}
		return out, true, nil

	case reflect.Struct:
		rt := rv.Type()
		var out reflect.Value
		changed := false
		ensureCopy := func() {
			if !changed {
				out = reflect.New(rt).Elem()
				out.Set(rv)
				changed = true
			}
		}
		for i := range rt.NumField() {
			sf := rt.Field(i)
			if sf.IsExported() {
				fv, fChanged, err := cloneForWire(rv.Field(i), active, secrets)
				if err != nil {
					return reflect.Value{}, false, err
				}
				if fChanged {
					ensureCopy()
					out.Field(i).Set(fv)
				}
				continue
			}
			if sf.Anonymous && sf.Type.Kind() == reflect.Struct {
				if err := cloneEmbeddedStruct(rv.Field(i), func() reflect.Value {
					ensureCopy()
					return out.Field(i)
				}, active, secrets); err != nil {
					return reflect.Value{}, false, err
				}
			}
		}
		if !changed {
			return rv, false, nil
		}
		return out, true, nil

	default:
		return rv, false, nil
	}
}

// cloneEmbeddedStruct updates exported fields promoted from an unexported
// embedded struct value inside a freshly allocated struct copy.
func cloneEmbeddedStruct(
	src reflect.Value,
	dstField func() reflect.Value,
	active map[visitKey]bool,
	secrets *[]string,
) error {
	rt := src.Type()
	for i := range rt.NumField() {
		sf := rt.Field(i)
		if sf.IsExported() {
			fv, fChanged, err := cloneForWire(src.Field(i), active, secrets)
			if err != nil {
				return err
			}
			if fChanged {
				dstField().Field(i).Set(fv)
			}
			continue
		}
		if sf.Anonymous && sf.Type.Kind() == reflect.Struct {
			if err := cloneEmbeddedStruct(src.Field(i), func() reflect.Value {
				return dstField().Field(i)
			}, active, secrets); err != nil {
				return err
			}
		}
	}
	return nil
}
