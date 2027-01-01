package facebook

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// catalogFile mirrors the toolkit JSON catalog structure for reflection checks.
type catalogFile struct {
	// VersaoToolkit is the expected pinned toolkit version.
	VersaoToolkit string `json:"versao_toolkit"`
	// Ferramentas lists all toolkit actions in the catalog.
	Ferramentas []catalogTool `json:"ferramentas"`
}

// catalogTool describes a single action in the toolkit catalog.
type catalogTool struct {
	// Slug is the Composio tool slug.
	Slug string `json:"slug"`
	// ParametrosEntrada lists all documented input parameters.
	ParametrosEntrada []catalogParam `json:"parametros_entrada"` //nolint:misspell // Portuguese key in catalog JSON.
}

// catalogParam describes one input parameter in the toolkit catalog.
type catalogParam struct {
	// Nome is the JSON field name.
	Nome string `json:"nome"`
	// Tipo is the documented JSON Schema type.
	Tipo string `json:"tipo"`
	// Obrigatorio reports whether the parameter is required.
	Obrigatorio bool `json:"obrigatorio"`
}

// TestCatalogReflection verifies every Params struct and tool method against
// the toolkit JSON catalog when COMPOSIO_TOOLKIT_CATALOG is set.
func TestCatalogReflection(t *testing.T) {
	t.Parallel()

	catalogPath := strings.TrimSpace(os.Getenv("COMPOSIO_TOOLKIT_CATALOG"))
	if catalogPath == "" {
		t.Skip("set COMPOSIO_TOOLKIT_CATALOG to run catalog reflection checks")
	}

	rawCatalog, err := os.ReadFile(catalogPath)
	if err != nil {
		t.Fatalf("read catalog: %v", err)
	}
	var cat catalogFile
	if err = json.Unmarshal(rawCatalog, &cat); err != nil {
		t.Fatalf("parse catalog: %v", err)
	}
	if cat.VersaoToolkit != "" && DefaultVersion != cat.VersaoToolkit {
		t.Fatalf("DefaultVersion = %q, want %q", DefaultVersion, cat.VersaoToolkit)
	}

	slugToMethod := loadCatalogNameMap(t, os.Getenv("COMPOSIO_TOOLKIT_NAMES"))

	// Build a fake server that records the executed slug so we can discover
	// slug -> method mappings even without COMPOSIO_TOOLKIT_NAMES.
	var lastSlug string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if idx := strings.LastIndex(r.URL.Path, "/"); idx >= 0 {
			lastSlug = r.URL.Path[idx+1:]
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"data":{},"log_id":"log_reflect"}`))
	}))
	defer srv.Close()
	base, err := composio.NewClient(
		composio.WithAPIKey(composio.NewSecret("test-key")),
		composio.WithBaseURL(srv.URL),
	)
	if err != nil {
		t.Fatalf("new composio client: %v", err)
	}
	client, err := NewClient(base)
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	// Discover all tool methods on *Client: func(context.Context, <X>Params) (ToolResult, *composio.Response, error).
	clientType := reflect.TypeOf(client)
	ctxType := reflect.TypeOf((*context.Context)(nil)).Elem()
	resType := reflect.TypeOf(ToolResult{})
	respType := reflect.TypeOf((*composio.Response)(nil))
	errType := reflect.TypeOf((*error)(nil)).Elem()

	methods := make(map[string]reflect.Method)
	for i := range clientType.NumMethod() {
		m := clientType.Method(i)
		mt := m.Type
		if mt.NumIn() != 3 || mt.NumOut() != 3 {
			continue
		}
		if !mt.In(1).Implements(ctxType) || mt.In(2).Kind() != reflect.Struct {
			continue
		}
		if !strings.HasSuffix(mt.In(2).Name(), "Params") {
			continue
		}
		if mt.Out(0) != resType || mt.Out(1) != respType || !mt.Out(2).Implements(errType) {
			continue
		}
		methods[m.Name] = m
	}

	// If no explicit names file was provided, discover slug -> method by calling
	// each method once with valid dummy required fields.
	if len(slugToMethod) == 0 {
		for name, m := range methods {
			inVal := buildFilledParams(m.Type.In(2))
			lastSlug = ""
			out := m.Func.Call([]reflect.Value{
				reflect.ValueOf(client),
				reflect.ValueOf(context.Background()),
				inVal,
			})
			if !out[2].IsNil() {
				t.Fatalf("method %s failed with valid dummy params: %v", name, out[2].Interface())
			}
			if lastSlug != "" {
				slugToMethod[lastSlug] = name
			}
		}
	}

	// Server that must never be reached when required fields are missing.
	failSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected HTTP call to %s when required field was missing", r.URL.Path)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer failSrv.Close()
	failBase, err := composio.NewClient(
		composio.WithAPIKey(composio.NewSecret("test-key")),
		composio.WithBaseURL(failSrv.URL),
	)
	if err != nil {
		t.Fatalf("new fail composio client: %v", err)
	}
	failClient, err := NewClient(failBase)
	if err != nil {
		t.Fatalf("new fail client: %v", err)
	}

	if len(cat.Ferramentas) == 0 {
		t.Fatal("catalog has zero tools")
	}

	for _, tool := range cat.Ferramentas {
		methodName, ok := slugToMethod[tool.Slug]
		if !ok {
			t.Errorf("missing Client method for catalog slug %s", tool.Slug)
			continue
		}
		m, ok := methods[methodName]
		if !ok {
			t.Errorf("method %s for slug %s not found on *Client", methodName, tool.Slug)
			continue
		}
		paramsType := m.Type.In(2)

		// Map struct fields by JSON tag name.
		fieldsByJSON := make(map[string]reflect.StructField, paramsType.NumField())
		for i := range paramsType.NumField() {
			sf := paramsType.Field(i)
			tag := sf.Tag.Get("json")
			jsonName, _, _ := strings.Cut(tag, ",")
			if jsonName == "" || jsonName == "-" {
				t.Errorf("%s.%s missing json tag", paramsType.Name(), sf.Name)
				continue
			}
			fieldsByJSON[jsonName] = sf
		}

		if len(fieldsByJSON) != len(tool.ParametrosEntrada) {
			t.Errorf("%s has %d fields, catalog %s has %d parameters",
				paramsType.Name(), len(fieldsByJSON), tool.Slug, len(tool.ParametrosEntrada))
		}

		for _, p := range tool.ParametrosEntrada {
			sf, ok := fieldsByJSON[p.Nome]
			if !ok {
				t.Errorf("%s missing field for parameter %q (%s)", paramsType.Name(), p.Nome, tool.Slug)
				continue
			}

			// Verify json tag omitzero matches optionality.
			tag := sf.Tag.Get("json")
			hasOmit := strings.Contains(tag, ",omitzero") || strings.Contains(tag, ",omitempty")
			if p.Obrigatorio && hasOmit {
				t.Errorf("%s.%s (%s) is required but has omit tag %q", paramsType.Name(), sf.Name, tool.Slug, tag)
			}
			if !p.Obrigatorio && !hasOmit {
				t.Errorf("%s.%s (%s) is optional but lacks omitzero tag %q", paramsType.Name(), sf.Name, tool.Slug, tag)
			}

			// Verify Go type matches catalog type.
			checkReflectParamType(t, paramsType.Name(), sf, p)

			// Verify missing required string/object/array fails before HTTP call.
			if p.Obrigatorio && (p.Tipo == "string" || p.Tipo == "object" || p.Tipo == "array") {
				inVal := buildFilledParams(paramsType)
				inVal.FieldByIndex(sf.Index).Set(reflect.Zero(sf.Type))
				out := m.Func.Call([]reflect.Value{
					reflect.ValueOf(failClient),
					reflect.ValueOf(context.Background()),
					inVal,
				})
				if out[2].IsNil() {
					t.Errorf("%s(%s): expected validation error when required %q is zero",
						methodName, tool.Slug, p.Nome)
				}
			}
		}

		// Verify marshaling never emits JSON null for any field.
		checkNoNullJSON(t, paramsType, tool)
	}
}

// loadCatalogNameMap loads an optional slug-to-method mapping JSON file.
func loadCatalogNameMap(t *testing.T, path string) map[string]string {
	t.Helper()
	out := make(map[string]string)
	path = strings.TrimSpace(path)
	if path == "" {
		return out
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read names map: %v", err)
	}
	var generic map[string]json.RawMessage
	if err := json.Unmarshal(raw, &generic); err != nil {
		t.Fatalf("parse names map: %v", err)
	}
	for slug, val := range generic {
		var s string
		if err := json.Unmarshal(val, &s); err == nil && s != "" {
			out[slug] = s
			continue
		}
		var obj struct {
			Nome string `json:"nome"`
			Name string `json:"name"`
			Go   string `json:"go"`
		}
		if err := json.Unmarshal(val, &obj); err == nil {
			if obj.Nome != "" {
				out[slug] = obj.Nome
			} else if obj.Name != "" {
				out[slug] = obj.Name
			} else if obj.Go != "" {
				out[slug] = obj.Go
			}
		}
	}
	return out
}

// checkReflectParamType verifies sf.Type matches the catalog parameter type.
func checkReflectParamType(t *testing.T, structName string, sf reflect.StructField, p catalogParam) {
	t.Helper()
	rawMsgType := reflect.TypeOf(json.RawMessage(nil))
	ft := sf.Type
	switch p.Tipo {
	case "string":
		if ft.Kind() != reflect.String && ft != rawMsgType {
			t.Errorf("%s.%s: got %s, want string or json.RawMessage", structName, sf.Name, ft)
		}
	case "boolean":
		if p.Obrigatorio {
			if ft.Kind() != reflect.Bool {
				t.Errorf("%s.%s: got %s, want bool", structName, sf.Name, ft)
			}
		} else if ft.Kind() != reflect.Pointer || ft.Elem().Kind() != reflect.Bool {
			t.Errorf("%s.%s: optional boolean got %s, want *bool", structName, sf.Name, ft)
		}
	case "integer":
		if p.Obrigatorio {
			if ft.Kind() != reflect.Int64 && ft.Kind() != reflect.Int {
				t.Errorf("%s.%s: got %s, want int64", structName, sf.Name, ft)
			}
		} else if ft.Kind() != reflect.Pointer || (ft.Elem().Kind() != reflect.Int64 && ft.Elem().Kind() != reflect.Int) {
			t.Errorf("%s.%s: optional integer got %s, want *int64", structName, sf.Name, ft)
		}
	case "number":
		if p.Obrigatorio {
			if ft.Kind() != reflect.Float64 {
				t.Errorf("%s.%s: got %s, want float64", structName, sf.Name, ft)
			}
		} else if ft.Kind() != reflect.Pointer || ft.Elem().Kind() != reflect.Float64 {
			t.Errorf("%s.%s: optional number got %s, want *float64", structName, sf.Name, ft)
		}
	case "object":
		if ft != rawMsgType {
			t.Errorf("%s.%s: object got %s, want json.RawMessage", structName, sf.Name, ft)
		}
	case "array":
		if ft.Kind() != reflect.Slice || ft == rawMsgType {
			t.Errorf("%s.%s: array got %s, want slice", structName, sf.Name, ft)
		}
	}
}

// buildFilledParams returns a paramsType value with all required fields populated.
func buildFilledParams(paramsType reflect.Type) reflect.Value {
	rawMsgType := reflect.TypeOf(json.RawMessage(nil))
	v := reflect.New(paramsType).Elem()
	for i := range paramsType.NumField() {
		sf := paramsType.Field(i)
		tag := sf.Tag.Get("json")
		if strings.Contains(tag, ",omitzero") || strings.Contains(tag, ",omitempty") {
			continue
		}
		f := v.Field(i)
		switch {
		case sf.Type == rawMsgType:
			f.Set(reflect.ValueOf(json.RawMessage(`{"ok":true}`)))
		case sf.Type.Kind() == reflect.String:
			f.SetString("sample")
		case sf.Type.Kind() == reflect.Slice:
			slice := reflect.MakeSlice(sf.Type, 1, 1)
			elem := slice.Index(0)
			switch {
			case sf.Type.Elem() == rawMsgType:
				elem.Set(reflect.ValueOf(json.RawMessage(`"x"`)))
			case sf.Type.Elem().Kind() == reflect.String:
				elem.SetString("x")
			case sf.Type.Elem().Kind() == reflect.Int64:
				elem.SetInt(1)
			case sf.Type.Elem().Kind() == reflect.Float64:
				elem.SetFloat(1)
			case sf.Type.Elem().Kind() == reflect.Bool:
				elem.SetBool(true)
			}
			f.Set(slice)
		}
	}
	return v
}

// checkNoNullJSON marshals paramsType with empty non-nil required slices and
// optional fields unset, ensuring no field marshals as JSON null.
func checkNoNullJSON(t *testing.T, paramsType reflect.Type, tool catalogTool) {
	t.Helper()
	rawMsgType := reflect.TypeOf(json.RawMessage(nil))
	v := reflect.New(paramsType).Elem()
	for i := range paramsType.NumField() {
		sf := paramsType.Field(i)
		tag := sf.Tag.Get("json")
		if strings.Contains(tag, ",omitzero") || strings.Contains(tag, ",omitempty") {
			continue
		}
		f := v.Field(i)
		if sf.Type == rawMsgType {
			f.Set(reflect.ValueOf(json.RawMessage(`{}`)))
		} else if sf.Type.Kind() == reflect.Slice {
			f.Set(reflect.MakeSlice(sf.Type, 0, 0))
		}
	}
	raw, err := json.Marshal(v.Interface())
	if err != nil {
		t.Fatalf("%s (%s): marshal failed: %v", paramsType.Name(), tool.Slug, err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("%s (%s): unmarshal failed: %v", paramsType.Name(), tool.Slug, err)
	}
	for k, val := range decoded {
		if val == nil {
			t.Errorf("%s (%s): field %q marshaled as null in %s", paramsType.Name(), tool.Slug, k, string(raw))
		}
	}
}
