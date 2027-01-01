package composio

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
)

// secretType is the [reflect.Type] of [Secret] used during request marshaling
// and sensitive-value extraction.
var secretType = reflect.TypeFor[Secret]()

// rawMessageType is the [reflect.Type] of [json.RawMessage].
var rawMessageType = reflect.TypeFor[json.RawMessage]()

// visitKey identifies a visited pointer, map, or slice on the active recursion
// stack for cycle detection.
type visitKey struct {
	// ptr is the underlying memory address of the reference value.
	ptr uintptr
	// typ disambiguates values sharing an address (such as a struct and its
	// first field).
	typ reflect.Type
}

// marshalRequestBody marshals v as JSON for outgoing HTTP requests. Unlike
// standard [json.Marshal], it clones only the parts containing [Secret] with
// an internal wire flag and delegates encoding to [json.Marshal], preserving
// caller types, tags, byte slices, embedded structs, and custom MarshalJSON
// implementations while collecting every [Secret] and personal data value
// (email, phone, document, full name) for error redaction.
func marshalRequestBody(v any) ([]byte, []string, error) {
	if v == nil {
		return nil, nil, nil
	}
	var secrets []string
	rv := reflect.ValueOf(v)
	collectSensitiveValues(rv, "", &secrets)
	active := make(map[visitKey]bool)
	cloned, changed, err := cloneForWire(rv, active, &secrets)
	if err != nil {
		return nil, nil, err
	}
	if !changed {
		b, mErr := json.Marshal(v)
		return b, secrets, mErr
	}
	b, mErr := json.Marshal(cloned.Interface())
	return b, secrets, mErr
}

// collectCallSecrets gathers active credentials for scheme plus any [Secret] or
// PII values from body so logical tool errors can redact echoed values.
func (c *Client) collectCallSecrets(body any, scheme authScheme) []string {
	var out []string
	if scheme&authAPIKey != 0 && !c.apiKey.IsZero() {
		out = append(out, c.apiKey.Reveal())
	}
	if scheme&authOrgAPIKey != 0 && !c.orgAPIKey.IsZero() {
		out = append(out, c.orgAPIKey.Reveal())
	}
	if scheme&authUserAPIKey != 0 && !c.userAPIKey.IsZero() {
		out = append(out, c.userAPIKey.Reveal())
	}
	if body != nil {
		collectSensitiveValues(reflect.ValueOf(body), "", &out)
	}
	return out
}

// collectSensitiveValues walks v recursively, recording every non-empty
// [Secret] value and string fields that carry personal data (email, phone,
// document) into *out.
func collectSensitiveValues(v reflect.Value, fieldName string, out *[]string) {
	collectSensitiveValuesVisited(v, fieldName, out, make(map[visitKey]bool))
}

// collectSensitiveValuesVisited is the cycle-safe implementation of
// collectSensitiveValues.
func collectSensitiveValuesVisited(v reflect.Value, fieldName string, out *[]string, active map[visitKey]bool) {
	if !v.IsValid() {
		return
	}
	for v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return
		}
		if v.Kind() == reflect.Pointer {
			key := visitKey{ptr: v.Pointer(), typ: v.Type()}
			if active[key] {
				return
			}
			active[key] = true
			defer delete(active, key)
		}
		v = v.Elem()
	}

	if v.Type() == secretType {
		if s, ok := v.Interface().(Secret); ok && !s.IsZero() {
			*out = append(*out, s.Reveal())
		}
		return
	}

	switch v.Kind() {
	case reflect.String:
		if isPIIFieldName(fieldName) {
			if val := strings.TrimSpace(v.String()); len(val) >= minRedactedSecretLen {
				*out = append(*out, val)
			}
		}
	case reflect.Struct:
		t := v.Type()
		for i := range v.NumField() {
			f := t.Field(i)
			if !f.IsExported() {
				continue
			}
			collectSensitiveValuesVisited(v.Field(i), f.Name, out, active)
		}
	case reflect.Slice, reflect.Array:
		if v.Type() == rawMessageType {
			return
		}
		if v.Kind() == reflect.Slice && v.Len() > 0 {
			key := visitKey{ptr: v.Pointer(), typ: v.Type()}
			if active[key] {
				return
			}
			active[key] = true
			defer delete(active, key)
		}
		for i := range v.Len() {
			collectSensitiveValuesVisited(v.Index(i), fieldName, out, active)
		}
	case reflect.Map:
		if v.Len() == 0 {
			return
		}
		key := visitKey{ptr: v.Pointer(), typ: v.Type()}
		if active[key] {
			return
		}
		active[key] = true
		defer delete(active, key)
		iter := v.MapRange()
		for iter.Next() {
			keyName := fieldName
			if iter.Key().Kind() == reflect.String {
				keyName = iter.Key().String()
			}
			collectSensitiveValuesVisited(iter.Value(), keyName, out, active)
		}
	}
}

// isPIIFieldName reports whether a struct field or map key name represents
// personal data that should be redacted if echoed back in an error response.
func isPIIFieldName(name string) bool {
	if name == "" {
		return false
	}
	lower := strings.ToLower(name)
	switch lower {
	case "email", "user_email", "phone", "phone_number", "document", "cpf", "cnpj", "full_name":
		return true
	default:
		return strings.Contains(lower, "email") || strings.Contains(lower, "phone")
	}
}

// cloneForWire returns a copy of rv with every reachable [Secret] replaced by
// a wire-enabled copy and records each non-empty secret value in *secrets.
// When no [Secret] is present in rv, it returns rv unchanged with changed=false
// without allocating. Cycles return an error.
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
			return reflect.Value{}, false, errors.New("composio: cyclic reference in request body")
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
			return reflect.Value{}, false, errors.New("composio: cyclic reference in request body")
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
			return reflect.Value{}, false, errors.New("composio: cyclic reference in request body")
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
