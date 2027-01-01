package n8n

import (
	"encoding/json"
	"reflect"
	"strings"
	"time"
)

// secretType is the [reflect.Type] of [Secret].
var secretType = reflect.TypeOf(Secret{})

// nullableSecretType is the [reflect.Type] of [Nullable] wrapping [Secret].
var nullableSecretType = reflect.TypeOf(Nullable[Secret]{})

// credentialDataType is the [reflect.Type] of [CredentialData].
var credentialDataType = reflect.TypeOf(CredentialData(nil))

// timeType is the [reflect.Type] of [time.Time].
var timeType = reflect.TypeOf(time.Time{})

// encodeRequestBody encodes v as JSON for transmission to the n8n server,
// revealing any [Secret] fields strictly for the wire payload while collecting
// all revealed secrets and personal data strings so error responses that echo
// them are redacted.
func encodeRequestBody(v any) ([]byte, []string, error) {
	if v == nil {
		return nil, nil, nil
	}
	var secrets []string
	wire := prepareWireValue(reflect.ValueOf(v), &secrets)
	b, err := json.Marshal(wire)
	if err != nil {
		return nil, nil, err
	}
	return b, secrets, nil
}

// prepareWireValue converts v into a JSON-marshalable representation where
// [Secret] values are revealed for the outgoing request body and appended to
// secrets along with any personal data fields (such as email or personal name
// fields).
func prepareWireValue(v reflect.Value, secrets *[]string) any {
	if !v.IsValid() {
		return nil
	}
	for v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return nil
		}
		v = v.Elem()
	}

	t := v.Type()
	if t == secretType {
		raw := v.Interface().(Secret).Reveal()
		if raw != "" {
			*secrets = append(*secrets, raw)
		}
		return raw
	}
	if t == nullableSecretType {
		ns := v.Interface().(Nullable[Secret])
		if !ns.Set || ns.IsNull {
			return nil
		}
		raw := ns.Val.Reveal()
		if raw != "" {
			*secrets = append(*secrets, raw)
		}
		return raw
	}
	if t == credentialDataType {
		if v.IsNil() {
			return nil
		}
		return prepareCredentialMap(v.Interface().(CredentialData), secrets)
	}

	// Fast path: if the type tree contains no Secret values, collect PII
	// strings for redaction and let encoding/json marshal the original value.
	if !typeContainsSecret(t) {
		collectPersonalData(v, secrets)
		return v.Interface()
	}

	switch v.Kind() {
	case reflect.Struct:
		return prepareWireStruct(v, secrets)
	case reflect.Map:
		if v.IsNil() {
			return nil
		}
		out := make(map[string]any, v.Len())
		iter := v.MapRange()
		for iter.Next() {
			k := iter.Key().String()
			if isPersonalFieldName(k) {
				appendStringIfPresent(iter.Value(), secrets)
			}
			out[k] = prepareWireValue(iter.Value(), secrets)
		}
		return out
	case reflect.Slice:
		if v.IsNil() {
			return nil
		}
		out := make([]any, v.Len())
		for i := range v.Len() {
			out[i] = prepareWireValue(v.Index(i), secrets)
		}
		return out
	default:
		return v.Interface()
	}
}

// prepareWireStruct converts a struct containing at least one [Secret] into a
// map honoring JSON field names, omitempty, and omitzero tags.
func prepareWireStruct(v reflect.Value, secrets *[]string) map[string]any {
	t := v.Type()
	out := make(map[string]any, t.NumField())
	for i := range t.NumField() {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		name, omitEmpty, omitZero, skip := parseJSONTag(f)
		if skip {
			continue
		}
		fv := v.Field(i)
		if omitZero && isZeroForJSON(fv) {
			continue
		}
		if omitEmpty && isEmptyForJSON(fv) {
			continue
		}
		if isPersonalFieldName(name) {
			appendStringIfPresent(fv, secrets)
		}
		out[name] = prepareWireValue(fv, secrets)
	}
	return out
}

// collectPersonalData walks v and appends non-empty string values of fields
// holding personal data (email, first/last name, phone, document) to secrets
// so server error responses echoing them are scrubbed.
func collectPersonalData(v reflect.Value, secrets *[]string) {
	if !v.IsValid() {
		return
	}
	for v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return
		}
		v = v.Elem()
	}
	switch v.Kind() {
	case reflect.Struct:
		t := v.Type()
		if t == timeType {
			return
		}
		for i := range t.NumField() {
			f := t.Field(i)
			if !f.IsExported() {
				continue
			}
			name, _, _, skip := parseJSONTag(f)
			if skip {
				continue
			}
			fv := v.Field(i)
			if isPersonalFieldName(name) {
				appendStringIfPresent(fv, secrets)
				continue
			}
			collectPersonalData(fv, secrets)
		}
	case reflect.Slice:
		for i := range v.Len() {
			collectPersonalData(v.Index(i), secrets)
		}
	case reflect.Map:
		iter := v.MapRange()
		for iter.Next() {
			if iter.Key().Kind() == reflect.String && isPersonalFieldName(iter.Key().String()) {
				appendStringIfPresent(iter.Value(), secrets)
				continue
			}
			collectPersonalData(iter.Value(), secrets)
		}
	}
}

// appendStringIfPresent appends a non-empty string value (directly or through a
// pointer) to secrets.
func appendStringIfPresent(v reflect.Value, secrets *[]string) {
	for v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return
		}
		v = v.Elem()
	}
	if v.Kind() == reflect.String && v.String() != "" {
		*secrets = append(*secrets, v.String())
	}
}

// isPersonalFieldName reports whether a JSON field name holds personal data
// that should be scrubbed if echoed back in an error payload.
func isPersonalFieldName(name string) bool {
	switch strings.ToLower(name) {
	case "email", "firstname", "lastname", "phone", "document", "authoremail", "authorname":
		return true
	default:
		return false
	}
}

// prepareCredentialMap converts a [CredentialData] map into a wire-ready map
// where [Secret] values are revealed and every non-empty string or [Secret]
// value (including inside nested maps and slices) is appended to secrets so
// server error responses echoing them are scrubbed.
func prepareCredentialMap(m map[string]any, secrets *[]string) map[string]any {
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = prepareCredentialValue(v, secrets)
	}
	return out
}

// prepareCredentialValue converts one value inside [CredentialData] for wire
// transmission, revealing [Secret] values and recording all non-empty string
// values in secrets while preserving numbers, booleans, slices, and objects.
func prepareCredentialValue(v any, secrets *[]string) any {
	switch tv := v.(type) {
	case Secret:
		raw := tv.Reveal()
		if raw != "" {
			*secrets = append(*secrets, raw)
		}
		return raw
	case *Secret:
		if tv == nil {
			return nil
		}
		raw := tv.Reveal()
		if raw != "" {
			*secrets = append(*secrets, raw)
		}
		return raw
	case string:
		if tv != "" {
			*secrets = append(*secrets, tv)
		}
		return tv
	case CredentialData:
		if tv == nil {
			return nil
		}
		return prepareCredentialMap(tv, secrets)
	case map[string]any:
		if tv == nil {
			return nil
		}
		return prepareCredentialMap(tv, secrets)
	case []any:
		if tv == nil {
			return nil
		}
		out := make([]any, len(tv))
		for i, item := range tv {
			out[i] = prepareCredentialValue(item, secrets)
		}
		return out
	default:
		return prepareWireValue(reflect.ValueOf(v), secrets)
	}
}

// typeContainsSecret reports whether t is or recursively contains [Secret].
func typeContainsSecret(t reflect.Type) bool {
	return typeContainsSecretSeen(t, make(map[reflect.Type]bool))
}

// typeContainsSecretSeen is the cycle-safe helper for typeContainsSecret.
func typeContainsSecretSeen(t reflect.Type, seen map[reflect.Type]bool) bool {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == secretType || t == nullableSecretType || t == credentialDataType {
		return true
	}
	if t.Kind() == reflect.Interface {
		return true
	}
	if seen[t] {
		return false
	}
	seen[t] = true
	switch t.Kind() {
	case reflect.Struct:
		for i := range t.NumField() {
			if t.Field(i).IsExported() && typeContainsSecretSeen(t.Field(i).Type, seen) {
				return true
			}
		}
	case reflect.Slice, reflect.Array, reflect.Map:
		return typeContainsSecretSeen(t.Elem(), seen)
	}
	return false
}

// parseJSONTag extracts the JSON field name and options from a struct field.
func parseJSONTag(f reflect.StructField) (name string, omitEmpty, omitZero, skip bool) {
	tag := f.Tag.Get("json")
	if tag == "-" {
		return "", false, false, true
	}
	parts := strings.Split(tag, ",")
	name = parts[0]
	if name == "" {
		name = f.Name
	}
	for _, opt := range parts[1:] {
		switch opt {
		case "omitempty":
			omitEmpty = true
		case "omitzero":
			omitZero = true
		}
	}
	return name, omitEmpty, omitZero, false
}

// isZeroForJSON reports whether v is zero for omitzero semantics, checking
// IsZero() when implemented.
func isZeroForJSON(v reflect.Value) bool {
	type zeroer interface{ IsZero() bool }
	if v.CanInterface() {
		if z, ok := v.Interface().(zeroer); ok {
			return z.IsZero()
		}
	}
	return v.IsZero()
}

// isEmptyForJSON reports whether v is empty for omitempty semantics.
func isEmptyForJSON(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Slice, reflect.Map, reflect.String:
		return v.Len() == 0
	case reflect.Bool:
		return !v.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	case reflect.Interface, reflect.Pointer:
		return v.IsNil()
	default:
		return false
	}
}
