package asaas

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// TestResponseTypesJSONRoundTrip uses reflection over every service attached to
// Client to collect all API response struct types and verifies that each one
// survives json.Marshal -> json.Unmarshal without losing or redacting any
// non-Secret exported field (and that Secret fields redact on Marshal).
func TestResponseTypesJSONRoundTrip(t *testing.T) {
	t.Parallel()

	responseTypes := collectClientResponseTypes()
	if len(responseTypes) == 0 {
		t.Fatal("expected to discover response types from Client services")
	}

	secretType := reflect.TypeFor[Secret]()
	moneyType := reflect.TypeFor[Money]()
	dateType := reflect.TypeFor[Date]()
	decimalType := reflect.TypeFor[Decimal]()

	for _, rt := range responseTypes {
		t.Run(rt.Name(), func(t *testing.T) {
			val := reflect.New(rt).Elem()
			populateSampleStruct(val, secretType, moneyType, dateType, decimalType, 0)

			raw, err := json.Marshal(val.Interface())
			if err != nil {
				t.Fatalf("json.Marshal(%s): %v", rt.Name(), err)
			}

			// Verify Secret fields redact in JSON, while non-Secret fields round-trip.
			if strings.Contains(string(raw), "SENSITIVE_SECRET_VALUE") {
				t.Fatalf("%s leaked Secret value in json.Marshal: %s", rt.Name(), raw)
			}

			decoded := reflect.New(rt)
			if err := json.Unmarshal(raw, decoded.Interface()); err != nil {
				t.Fatalf("json.Unmarshal(%s): %v (raw=%s)", rt.Name(), err, raw)
			}

			assertNonSecretFieldsEqual(t, rt.Name(), val, decoded.Elem(), secretType)
		})
	}
}

// TestWireMarshalerCompleteness discovers every wireMarshaler input type used
// by Client services (plus nested card types) and verifies via reflection that
// wirePayload() emits every exported JSON-tagged struct field with its exact
// JSON tag name. If a field is added to a wireMarshaler struct without updating
// wirePayload(), this test fails immediately.
func TestWireMarshalerCompleteness(t *testing.T) {
	t.Parallel()

	wireTypes := collectWireMarshalerTypes()
	if len(wireTypes) == 0 {
		t.Fatal("expected to discover wireMarshaler types")
	}

	secretType := reflect.TypeFor[Secret]()
	moneyType := reflect.TypeFor[Money]()
	dateType := reflect.TypeFor[Date]()
	decimalType := reflect.TypeFor[Decimal]()

	for _, rt := range wireTypes {
		t.Run(rt.Name(), func(t *testing.T) {
			val := reflect.New(rt).Elem()
			populateSampleStruct(val, secretType, moneyType, dateType, decimalType, 0)

			wm, ok := val.Interface().(wireMarshaler)
			if !ok {
				wm, ok = val.Addr().Interface().(wireMarshaler)
			}
			if !ok {
				t.Fatalf("%s does not implement wireMarshaler", rt.Name())
			}

			wireBytes, err := json.Marshal(wm.wirePayload())
			if err != nil {
				t.Fatalf("json.Marshal(%s.wirePayload()): %v", rt.Name(), err)
			}

			var wireMap map[string]json.RawMessage
			if err := json.Unmarshal(wireBytes, &wireMap); err != nil {
				t.Fatalf("unmarshal %s wirePayload as JSON object: %v", rt.Name(), err)
			}

			verifyWireStructTags(t, rt.Name(), rt, wireMap)
		})
	}
}

// verifyWireStructTags checks that wireMap contains every exported JSON-tagged
// field of rt (and recursively checks nested structs that implement
// json.Marshaler redaction, such as CreditCard and CreditCardHolderInfo).
func verifyWireStructTags(t *testing.T, path string, rt reflect.Type, wireMap map[string]json.RawMessage) {
	t.Helper()
	expectedTags := collectJSONTags(rt)
	for _, tag := range expectedTags {
		if _, present := wireMap[tag]; !present {
			t.Errorf("%s.wirePayload() is missing JSON field %q (present keys: %v)", path, tag, mapKeys(wireMap))
		}
	}
	if len(wireMap) != len(expectedTags) {
		t.Errorf("%s.wirePayload() emitted %d keys (%v), want %d (%v)", path, len(wireMap), mapKeys(wireMap), len(expectedTags), expectedTags)
	}
	for i := range rt.NumField() {
		f := rt.Field(i)
		if !f.IsExported() || f.Tag.Get("json") == "-" {
			continue
		}
		ft := f.Type
		if ft.Kind() == reflect.Pointer {
			ft = ft.Elem()
		}
		if ft.Kind() != reflect.Struct || ft == reflect.TypeFor[Secret]() || ft == reflect.TypeFor[Money]() || ft == reflect.TypeFor[Date]() || ft == reflect.TypeFor[Decimal]() {
			continue
		}
		if f.Anonymous && f.Tag.Get("json") == "" {
			continue
		}
		tag := strings.Split(f.Tag.Get("json"), ",")[0]
		if tag == "" {
			tag = f.Name
		}
		raw, ok := wireMap[tag]
		if !ok {
			continue
		}
		var nested map[string]json.RawMessage
		if err := json.Unmarshal(raw, &nested); err == nil {
			verifyWireStructTags(t, path+"."+f.Name, ft, nested)
		}
	}
}

// collectClientResponseTypes inspects every exported service field on Client
// and returns all distinct named struct types returned by service methods
// (unwrapping Page[T] and *T).
func collectClientResponseTypes() []reflect.Type {
	seen := make(map[reflect.Type]bool)
	var out []reflect.Type

	respType := reflect.TypeFor[*Response]()
	errType := reflect.TypeFor[error]()
	clientType := reflect.TypeFor[Client]()

	addType := func(t reflect.Type) {
		for t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice {
			t = t.Elem()
		}
		if t.Kind() != reflect.Struct || t.Name() == "" {
			return
		}
		// Unwrap Page[T] to its Data element type.
		if strings.HasPrefix(t.Name(), "Page[") {
			if dataField, ok := t.FieldByName("Data"); ok && dataField.Type.Kind() == reflect.Slice {
				elem := dataField.Type.Elem()
				for elem.Kind() == reflect.Pointer {
					elem = elem.Elem()
				}
				if elem.Kind() == reflect.Struct && elem.Name() != "" && !seen[elem] {
					seen[elem] = true
					out = append(out, elem)
				}
			}
			return
		}
		if t == reflect.TypeFor[Response]() || t == reflect.TypeFor[Money]() || t == reflect.TypeFor[Date]() || t == reflect.TypeFor[Decimal]() {
			return
		}
		if !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}

	for i := range clientType.NumField() {
		f := clientType.Field(i)
		if !f.IsExported() || f.Type.Kind() != reflect.Pointer {
			continue
		}
		svcType := f.Type
		for m := range svcType.NumMethod() {
			mt := svcType.Method(m).Type
			for r := range mt.NumOut() {
				rt := mt.Out(r)
				if rt == respType || rt == errType || rt.Kind() == reflect.Func {
					continue
				}
				addType(rt)
			}
		}
	}
	return out
}

// collectWireMarshalerTypes walks all input struct types accepted by Client
// service methods (recursing into nested structs) and returns every distinct
// struct type implementing wireMarshaler.
func collectWireMarshalerTypes() []reflect.Type {
	wmInterface := reflect.TypeFor[wireMarshaler]()
	seen := make(map[reflect.Type]bool)
	visited := make(map[reflect.Type]bool)
	var out []reflect.Type

	var walk func(t reflect.Type)
	walk = func(t reflect.Type) {
		for t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice || t.Kind() == reflect.Array {
			t = t.Elem()
		}
		if t.Kind() != reflect.Struct || t.Name() == "" || visited[t] {
			return
		}
		visited[t] = true
		if t != reflect.TypeFor[Secret]() {
			if t.Implements(wmInterface) || reflect.PointerTo(t).Implements(wmInterface) {
				if !seen[t] {
					seen[t] = true
					out = append(out, t)
				}
			}
		}
		for i := range t.NumField() {
			f := t.Field(i)
			if f.IsExported() {
				walk(f.Type)
			}
		}
	}

	clientType := reflect.TypeFor[Client]()
	for i := range clientType.NumField() {
		f := clientType.Field(i)
		if !f.IsExported() || f.Type.Kind() != reflect.Pointer {
			continue
		}
		svcType := f.Type
		for m := range svcType.NumMethod() {
			mt := svcType.Method(m).Type
			for p := 1; p < mt.NumIn(); p++ {
				walk(mt.In(p))
			}
		}
	}
	return out
}

// collectJSONTags returns the JSON object key name for every exported struct
// field of rt (flattening anonymous embedded structs, skipping json:"-").
func collectJSONTags(rt reflect.Type) []string {
	var tags []string
	for i := range rt.NumField() {
		f := rt.Field(i)
		if !f.IsExported() {
			continue
		}
		tag := f.Tag.Get("json")
		if tag == "-" {
			continue
		}
		if f.Anonymous && tag == "" {
			ft := f.Type
			if ft.Kind() == reflect.Pointer {
				ft = ft.Elem()
			}
			if ft.Kind() == reflect.Struct {
				tags = append(tags, collectJSONTags(ft)...)
				continue
			}
		}
		name := strings.Split(tag, ",")[0]
		if name == "" {
			name = f.Name
		}
		tags = append(tags, name)
	}
	return tags
}

// populateSampleStruct fills every exported field of v with a non-zero
// representative sample value so omitempty fields are also serialized.
func populateSampleStruct(v reflect.Value, secretType, moneyType, dateType, decimalType reflect.Type, depth int) {
	if depth > 8 || !v.CanSet() {
		return
	}
	t := v.Type()
	switch t {
	case secretType:
		v.Set(reflect.ValueOf(NewSecret("SENSITIVE_SECRET_VALUE")))
		return
	case moneyType:
		m, _ := NewMoney(12345, BRL)
		v.Set(reflect.ValueOf(m))
		return
	case dateType:
		d, _ := ParseDate("2026-06-15")
		v.Set(reflect.ValueOf(d))
		return
	case decimalType:
		dec, _ := ParseDecimal("2.50")
		v.Set(reflect.ValueOf(dec))
		return
	}

	switch t.Kind() {
	case reflect.String:
		v.SetString("sample_" + strings.ToLower(t.Name()))
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(7)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		v.SetUint(7)
	case reflect.Float32, reflect.Float64:
		v.SetFloat(1.5)
	case reflect.Pointer:
		elem := reflect.New(t.Elem())
		populateSampleStruct(elem.Elem(), secretType, moneyType, dateType, decimalType, depth+1)
		v.Set(elem)
	case reflect.Slice:
		if t.Elem().Kind() == reflect.Uint8 {
			v.SetBytes([]byte("abc"))
			return
		}
		s := reflect.MakeSlice(t, 1, 1)
		populateSampleStruct(s.Index(0), secretType, moneyType, dateType, decimalType, depth+1)
		v.Set(s)
	case reflect.Map:
		if t.Key().Kind() == reflect.String {
			m := reflect.MakeMap(t)
			mv := reflect.New(t.Elem()).Elem()
			populateSampleStruct(mv, secretType, moneyType, dateType, decimalType, depth+1)
			m.SetMapIndex(reflect.ValueOf("k"), mv)
			v.Set(m)
		}
	case reflect.Struct:
		for i := range t.NumField() {
			f := t.Field(i)
			if !f.IsExported() || f.Tag.Get("json") == "-" {
				continue
			}
			populateSampleStruct(v.Field(i), secretType, moneyType, dateType, decimalType, depth+1)
		}
	}
}

// assertNonSecretFieldsEqual compares want and got recursively, skipping Secret
// fields (which intentionally redact on json.Marshal) and json:"-" fields.
func assertNonSecretFieldsEqual(t *testing.T, path string, want, got reflect.Value, secretType reflect.Type) {
	t.Helper()
	if !want.IsValid() && !got.IsValid() {
		return
	}
	if want.Type() == secretType {
		return
	}
	if want.Type() == reflect.TypeFor[Money]() {
		wm := want.Interface().(Money)
		gm := got.Interface().(Money)
		if wm.Minor() != gm.Minor() {
			t.Errorf("%s: Money mismatch got %d, want %d", path, gm.Minor(), wm.Minor())
		}
		return
	}
	if want.Type() == reflect.TypeFor[Decimal]() {
		wd := want.Interface().(Decimal)
		gd := got.Interface().(Decimal)
		if wd.String() != gd.String() {
			t.Errorf("%s: Decimal mismatch got %q, want %q", path, gd.String(), wd.String())
		}
		return
	}

	switch want.Kind() {
	case reflect.Pointer:
		if want.IsNil() != got.IsNil() {
			t.Errorf("%s: pointer nil mismatch got %v, want %v", path, got.IsNil(), want.IsNil())
			return
		}
		if !want.IsNil() {
			assertNonSecretFieldsEqual(t, path, want.Elem(), got.Elem(), secretType)
		}
	case reflect.Slice:
		if want.Len() != got.Len() {
			t.Errorf("%s: slice len got %d, want %d", path, got.Len(), want.Len())
			return
		}
		for i := range want.Len() {
			assertNonSecretFieldsEqual(t, path+"[0]", want.Index(i), got.Index(i), secretType)
		}
	case reflect.Struct:
		rt := want.Type()
		for i := range rt.NumField() {
			f := rt.Field(i)
			if !f.IsExported() || f.Tag.Get("json") == "-" {
				continue
			}
			assertNonSecretFieldsEqual(t, path+"."+f.Name, want.Field(i), got.Field(i), secretType)
		}
	default:
		if !reflect.DeepEqual(want.Interface(), got.Interface()) {
			t.Errorf("%s: got %#v, want %#v", path, got.Interface(), want.Interface())
		}
	}
}

// mapKeys returns the keys of m as a slice for diagnostic output.
func mapKeys(m map[string]json.RawMessage) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
