package supabase_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// TestOpenAPIFieldsReflection proves that every body, query, and 2xx response
// field declared in openapi/openapi.json (including nested objects) is present
// as a typed Go struct field on the operation's request/response types, and
// that raw JSON types (json.RawMessage, map[string]any, any) are rejected
// whenever the OpenAPI schema defines properties.
func TestOpenAPIFieldsReflection(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile(filepath.Join("openapi", "openapi.json"))
	if err != nil {
		t.Fatalf("read openapi/openapi.json: %v", err)
	}
	var root map[string]any
	if err := json.Unmarshal(data, &root); err != nil {
		t.Fatalf("parse openapi/openapi.json: %v", err)
	}

	bindings := allManagementOperationBindings()

	pathsObj, _ := root["paths"].(map[string]any)
	for _, b := range bindings {
		item, ok := pathsObj[b.path].(map[string]any)
		if !ok {
			t.Fatalf("path %s missing from openapi/openapi.json", b.path)
		}
		op, ok := item[b.method].(map[string]any)
		if !ok {
			t.Fatalf("operation %s %s missing from openapi/openapi.json", strings.ToUpper(b.method), b.path)
		}
		label := strings.ToUpper(b.method) + " " + b.path

		// Verify query parameters.
		querySet := make(map[string]bool, len(b.queryNames))
		for _, q := range b.queryNames {
			querySet[q] = true
		}
		if params, ok := op["parameters"].([]any); ok {
			for _, rawParam := range params {
				p := resolveSchemaRef(root, rawParam, 0)
				if p["in"] == "query" {
					name, _ := p["name"].(string)
					if !querySet[name] {
						t.Errorf("%s: query parameter %q not covered by Go operation", label, name)
					}
				}
			}
		}

		// Verify request body schema recursively against the typed Go struct.
		if rb := resolveSchemaRef(root, op["requestBody"], 0); rb != nil {
			for _, problem := range validateMediaAgainstType(root, rb["content"], b.bodyType, label+" body") {
				t.Error(problem)
			}
		}

		// Verify 2xx response schemas recursively against the typed Go struct.
		responses, _ := op["responses"].(map[string]any)
		for code, rawResp := range responses {
			if len(code) != 3 || code[0] != '2' {
				continue
			}
			resp := resolveSchemaRef(root, rawResp, 0)
			for _, problem := range validateMediaAgainstType(root, resp["content"], b.respType, label+" ("+code+") response") {
				t.Error(problem)
			}
		}
	}

	// Inversion check: prove that raw JSON types are rejected when a schema
	// defines properties, and that optional/nullable wrapper structs are
	// unwrapped before checking nested fields.
	t.Run("rejects_raw_json_for_typed_object", func(t *testing.T) {
		t.Parallel()
		objSchema := map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id": map[string]any{"type": "string"},
			},
		}
		for _, rawType := range []reflect.Type{
			reflect.TypeFor[json.RawMessage](),
			reflect.TypeFor[map[string]any](),
			reflect.TypeFor[any](),
		} {
			problems := validateSchemaAgainstType(map[string]any{}, objSchema, rawType, "test", 0)
			if len(problems) == 0 {
				t.Fatalf("expected raw type %v to be rejected for schema with properties", rawType)
			}
		}
	})

	t.Run("unwraps_optional_wrapper", func(t *testing.T) {
		t.Parallel()
		type optional[T any] struct {
			set   bool
			value T
		}
		type nested struct {
			ID string `json:"id"`
		}
		objSchema := map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id": map[string]any{"type": "string"},
			},
		}
		if problems := validateSchemaAgainstType(map[string]any{}, objSchema, reflect.TypeFor[optional[nested]](), "test", 0); len(problems) != 0 {
			t.Fatalf("optional[nested] unexpectedly failed: %v", problems)
		}
		if problems := validateSchemaAgainstType(map[string]any{}, objSchema, reflect.TypeFor[optional[json.RawMessage]](), "test", 0); len(problems) == 0 {
			t.Fatal("expected optional[json.RawMessage] to be rejected for schema with properties")
		}
	})
}

// TestResponseTypesAcceptAllNullFields proves that every public API response
// struct decodes cleanly when all of its JSON fields arrive as null.
func TestResponseTypesAcceptAllNullFields(t *testing.T) {
	t.Parallel()

	responseTypes := allResponseTypes()
	for _, rt := range responseTypes {
		fields := collectTopLevelJSONFields(rt)
		nullObj := make(map[string]any, len(fields))
		for _, f := range fields {
			nullObj[f] = nil
		}
		payload, err := json.Marshal(nullObj)
		if err != nil {
			t.Fatalf("Marshal all-null %s: %v", rt.Name(), err)
		}
		dst := reflect.New(rt).Interface()
		if err = json.Unmarshal(payload, dst); err != nil {
			t.Errorf("%s rejected all-null JSON %s: %v", rt.Name(), string(payload), err)
		}

		// Also verify JSON null top-level is accepted, invalid JSON fails, and
		// unknown fields round-trip via Extra.
		if err = json.Unmarshal([]byte(`null`), reflect.New(rt).Interface()); err != nil {
			t.Errorf("%s rejected top-level null: %v", rt.Name(), err)
		}
		if err = json.Unmarshal([]byte(`"not-an-object"`), reflect.New(rt).Interface()); err == nil {
			t.Errorf("%s accepted non-object JSON", rt.Name())
		}
		extraDst := reflect.New(rt).Interface()
		if err = json.Unmarshal([]byte(`{"__future_extra_field__":"kept"}`), extraDst); err != nil {
			t.Errorf("%s rejected extra field: %v", rt.Name(), err)
		}
		outBytes, mErr := json.Marshal(extraDst)
		if mErr != nil {
			t.Errorf("%s Marshal after extra failed: %v", rt.Name(), mErr)
		}
		if !strings.Contains(string(outBytes), `"__future_extra_field__":"kept"`) {
			t.Errorf("%s lost Extra field on Marshal: %s", rt.Name(), string(outBytes))
		}
	}
}

// validateMediaAgainstType checks every media schema in rawContent against goType.
func validateMediaAgainstType(root map[string]any, rawContent any, goType reflect.Type, path string) []string {
	content, ok := rawContent.(map[string]any)
	if !ok {
		return nil
	}
	var problems []string
	for _, rawMedia := range content {
		media, ok := rawMedia.(map[string]any)
		if !ok {
			continue
		}
		problems = append(problems, validateSchemaAgainstType(root, media["schema"], goType, path, 0)...)
	}
	return problems
}

// validateSchemaAgainstType recursively checks that every OpenAPI property in
// raw (including nested objects and array items) is represented by a typed Go
// struct field rather than json.RawMessage, map[string]any, or any.
func validateSchemaAgainstType(root map[string]any, raw any, goType reflect.Type, path string, depth int) []string {
	if depth > 8 {
		return nil
	}
	schema := resolveSchemaRef(root, raw, 0)
	if schema == nil {
		return nil
	}
	var problems []string
	for _, comb := range []string{"allOf", "oneOf", "anyOf"} {
		if list, ok := schema[comb].([]any); ok {
			for _, sub := range list {
				problems = append(problems, validateSchemaAgainstType(root, sub, goType, path, depth+1)...)
			}
		}
	}
	if items, ok := schema["items"]; ok {
		elemType := unwrapPointer(goType)
		if elemType != nil && (elemType.Kind() == reflect.Slice || elemType.Kind() == reflect.Array) && elemType != reflect.TypeFor[json.RawMessage]() {
			elemType = elemType.Elem()
		}
		problems = append(problems, validateSchemaAgainstType(root, items, elemType, path+"[]", depth+1)...)
	}
	props, ok := schema["properties"].(map[string]any)
	if !ok || len(props) == 0 {
		return problems
	}
	rt := unwrapPointer(goType)
	if rt == nil || isRawJSONType(rt) || rt.Kind() != reflect.Struct {
		return append(problems, fmt.Sprintf("%s: schema defines properties but Go type is %v (use a typed struct, not raw JSON)", path, goType))
	}
	fields := structJSONFieldTypes(rt)
	for name, propSchema := range props {
		ft, exists := fields[name]
		if !exists {
			problems = append(problems, fmt.Sprintf("%s.%s: missing from %v", path, name, rt))
			continue
		}
		problems = append(problems, validateSchemaAgainstType(root, propSchema, ft, path+"."+name, depth+1)...)
	}
	return problems
}

// isRawJSONType reports whether t is json.RawMessage, an interface/any, or a
// map (which must not stand in for an OpenAPI object with explicit properties).
func isRawJSONType(t reflect.Type) bool {
	if t == reflect.TypeFor[json.RawMessage]() {
		return true
	}
	return t.Kind() == reflect.Interface || t.Kind() == reflect.Map
}

// unwrapPointer strips leading pointer indirections and unwraps optional or
// nullable wrapper structs (generic types with no JSON fields that carry an
// inner value via Get() (T, bool) or a value/Value field).
func unwrapPointer(t reflect.Type) reflect.Type {
	for t != nil {
		if t.Kind() == reflect.Pointer {
			t = t.Elem()
			continue
		}
		if t.Kind() == reflect.Struct && len(structJSONFieldTypes(t)) == 0 {
			if m, ok := t.MethodByName("Get"); ok && m.Type.NumIn() == 1 && m.Type.NumOut() == 2 && m.Type.Out(1).Kind() == reflect.Bool {
				t = m.Type.Out(0)
				continue
			}
			if f, ok := t.FieldByName("value"); ok && f.Type != t {
				t = f.Type
				continue
			}
			if f, ok := t.FieldByName("Value"); ok && f.Type != t {
				t = f.Type
				continue
			}
		}
		break
	}
	return t
}

// structJSONFieldTypes maps exported JSON field names of struct t to their
// Go reflect.Type, including anonymous embedded structs.
func structJSONFieldTypes(t reflect.Type) map[string]reflect.Type {
	out := make(map[string]reflect.Type)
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
			if embedded := unwrapPointer(f.Type); embedded != nil && embedded.Kind() == reflect.Struct {
				for k, v := range structJSONFieldTypes(embedded) {
					out[k] = v
				}
			}
			continue
		}
		if name != "" {
			out[name] = f.Type
		}
	}
	return out
}

// resolveSchemaRef resolves local JSON pointer $ref links inside root.
func resolveSchemaRef(root map[string]any, raw any, depth int) map[string]any {
	if depth > 8 {
		return nil
	}
	obj, ok := raw.(map[string]any)
	if !ok {
		return nil
	}
	ref, _ := obj["$ref"].(string)
	if !strings.HasPrefix(ref, "#/") {
		return obj
	}
	var cur any = root
	for _, part := range strings.Split(ref[2:], "/") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = m[part]
	}
	return resolveSchemaRef(root, cur, depth+1)
}

// collectTopLevelJSONFields returns the top-level json tag names of struct t.
func collectTopLevelJSONFields(t reflect.Type) []string {
	var fields []string
	for i := range t.NumField() {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name != "" && name != "-" {
			fields = append(fields, name)
		}
	}
	return fields
}
