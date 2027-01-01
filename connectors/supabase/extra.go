package supabase

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
)

// secretType is the reflect.Type of [Secret].
var secretType = reflect.TypeFor[Secret]()

// rawMessageType is the reflect.Type of [json.RawMessage].
var rawMessageType = reflect.TypeFor[json.RawMessage]()

// visitKey identifies a visited pointer, map, or slice on the active recursion
// stack for cycle detection.
type visitKey struct {
	// ptr is the underlying memory address of the reference value.
	ptr uintptr
	// typ disambiguates values sharing an address.
	typ reflect.Type
}

// wireCloner is implemented by [Nullable] so marshalWireJSON can reveal a
// wrapped [Secret] without touching unexported struct fields.
type wireCloner interface {
	// cloneForWireValue clones any nested Secret with wire=true.
	cloneForWireValue(active map[visitKey]bool, secrets *[]string) (reflect.Value, bool, error)
}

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

// marshalWireJSON encodes v as JSON for transmission in an HTTP request body.
// Unlike [json.Marshal], it clones only the parts containing [Secret] with an
// internal wire flag and delegates encoding to [json.Marshal], preserving
// caller types, tags, byte slices, embedded structs, and custom MarshalJSON
// implementations while returning every non-empty [Secret] value for error
// redaction.
func marshalWireJSON(v any) ([]byte, []string, error) {
	if v == nil {
		return []byte("null"), nil, nil
	}
	var secrets []string
	active := make(map[visitKey]bool)
	cloned, changed, err := cloneForWire(reflect.ValueOf(v), active, &secrets)
	if err != nil {
		return nil, nil, err
	}
	if !changed {
		data, mErr := json.Marshal(v)
		return data, nil, mErr
	}
	data, mErr := json.Marshal(cloned.Interface())
	return data, secrets, mErr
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
	if rv.CanInterface() {
		if wc, ok := rv.Interface().(wireCloner); ok {
			return wc.cloneForWireValue(active, secrets)
		}
	}

	switch rv.Kind() {
	case reflect.Pointer:
		if rv.IsNil() {
			return rv, false, nil
		}
		key := visitKey{ptr: rv.Pointer(), typ: rv.Type()}
		if active[key] {
			return reflect.Value{}, false, errors.New("supabase: cyclic reference in request body")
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
		if rv.IsNil() || rv.Len() == 0 || rv.Type() == rawMessageType {
			return rv, false, nil
		}
		key := visitKey{ptr: rv.Pointer(), typ: rv.Type()}
		if active[key] {
			return reflect.Value{}, false, errors.New("supabase: cyclic reference in request body")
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
			return reflect.Value{}, false, errors.New("supabase: cyclic reference in request body")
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
