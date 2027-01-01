package supabase

import (
	"net/url"
	"reflect"
	"strings"
)

// encodeFormBody encodes a struct with json tags into application/x-www-form-urlencoded
// values, revealing any [Secret] fields and returning them for error redaction.
func encodeFormBody(v any) (url.Values, []string) {
	vals := make(url.Values)
	var secrets []string
	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return vals, nil
		}
		rv = rv.Elem()
	}
	rt := rv.Type()
	for i := range rt.NumField() {
		sf := rt.Field(i)
		if !sf.IsExported() {
			continue
		}
		tag := sf.Tag.Get("json")
		if tag == "-" {
			continue
		}
		name, _, _ := strings.Cut(tag, ",")
		if name == "" {
			name = sf.Name
		}
		fv := rv.Field(i)
		if fv.Type() == secretType {
			raw := fv.Interface().(Secret).Reveal()
			if raw != "" {
				vals.Set(name, raw)
				secrets = append(secrets, raw)
			}
			continue
		}
		if fv.Kind() == reflect.Pointer {
			if fv.IsNil() {
				continue
			}
			fv = fv.Elem()
		}
		if fv.Kind() == reflect.String {
			if s := fv.String(); s != "" {
				vals.Set(name, s)
			}
		}
	}
	return vals, secrets
}
