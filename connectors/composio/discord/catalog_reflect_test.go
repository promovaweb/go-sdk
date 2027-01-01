package discord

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
// the discordbot and discord JSON catalogs when env vars are set.
func TestCatalogReflection(t *testing.T) {
	t.Parallel()

	botCat := strings.TrimSpace(os.Getenv("COMPOSIO_DISCORDBOT_CATALOG"))
	userCat := strings.TrimSpace(os.Getenv("COMPOSIO_DISCORD_CATALOG"))
	if botCat == "" && userCat == "" {
		t.Skip("set COMPOSIO_DISCORDBOT_CATALOG / COMPOSIO_DISCORD_CATALOG to run catalog reflection checks")
	}

	if botCat != "" {
		t.Run("discordbot", func(t *testing.T) {
			t.Parallel()
			verifyCatalogClient(t, botCat, os.Getenv("COMPOSIO_DISCORDBOT_NAMES"), DefaultBotVersion, func(base *composio.Client) any {
				c, err := NewBotClient(base)
				if err != nil {
					t.Fatalf("NewBotClient: %v", err)
				}
				return c
			})
		})
	}
	if userCat != "" {
		t.Run("discord", func(t *testing.T) {
			t.Parallel()
			verifyCatalogClient(t, userCat, os.Getenv("COMPOSIO_DISCORD_NAMES"), DefaultUserVersion, func(base *composio.Client) any {
				c, err := NewUserClient(base)
				if err != nil {
					t.Fatalf("NewUserClient: %v", err)
				}
				return c
			})
		})
	}
}

// verifyCatalogClient checks every tool method on a client against its catalog.
func verifyCatalogClient(t *testing.T, catalogPath, namesPath, wantVersion string, buildClient func(*composio.Client) any) {
	t.Helper()

	rawCatalog, err := os.ReadFile(catalogPath)
	if err != nil {
		t.Fatalf("read catalog: %v", err)
	}
	var cat catalogFile
	if err = json.Unmarshal(rawCatalog, &cat); err != nil {
		t.Fatalf("parse catalog: %v", err)
	}
	if cat.VersaoToolkit != "" && wantVersion != cat.VersaoToolkit {
		t.Fatalf("version = %q, want %q", wantVersion, cat.VersaoToolkit)
	}

	slugToMethod := loadCatalogNameMap(t, namesPath)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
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
	client := buildClient(base)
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
		if mt.Out(0) != resType || mt.Out(1) != respType || mt.Out(2) != errType {
			continue
		}
		if !strings.HasSuffix(mt.In(2).Name(), "Params") {
			continue
		}
		methods[m.Name] = m
	}

	if len(methods) != len(cat.Ferramentas) {
		t.Fatalf("discovered %d tool methods, catalog has %d", len(methods), len(cat.Ferramentas))
	}

	for _, tool := range cat.Ferramentas {
		methodName, ok := slugToMethod[tool.Slug]
		if !ok {
			t.Fatalf("slug %q missing from names map", tool.Slug)
		}
		m, ok := methods[methodName]
		if !ok {
			t.Fatalf("method %q for slug %q not found", methodName, tool.Slug)
		}
		paramsType := m.Type.In(2)
		fieldsByJSON := make(map[string]reflect.StructField)
		for i := range paramsType.NumField() {
			f := paramsType.Field(i)
			tag := strings.Split(f.Tag.Get("json"), ",")[0]
			if tag != "" && tag != "-" {
				fieldsByJSON[tag] = f
			}
		}
		if len(fieldsByJSON) != len(tool.ParametrosEntrada) {
			t.Errorf("%s (%s): %d struct fields, catalog has %d", tool.Slug, paramsType.Name(), len(fieldsByJSON), len(tool.ParametrosEntrada))
		}
		for _, p := range tool.ParametrosEntrada {
			f, exists := fieldsByJSON[p.Nome]
			if !exists {
				t.Errorf("%s (%s): missing JSON field %q", tool.Slug, paramsType.Name(), p.Nome)
				continue
			}
			tag := f.Tag.Get("json")
			hasOmit := strings.Contains(tag, "omitempty") || strings.Contains(tag, "omitzero")
			if p.Obrigatorio && hasOmit {
				t.Errorf("%s.%s: required field must not omit", paramsType.Name(), f.Name)
			}
			if !p.Obrigatorio && !hasOmit {
				t.Errorf("%s.%s: optional field must have omitzero/omitempty", paramsType.Name(), f.Name)
			}
		}
		// Populated required params must never marshal any "null" field.
		filledVal := populateRequiredParams(paramsType).Interface()
		raw, err := json.Marshal(filledVal)
		if err != nil {
			t.Fatalf("%s: marshal filled: %v", paramsType.Name(), err)
		}
		var obj map[string]json.RawMessage
		if err := json.Unmarshal(raw, &obj); err != nil {
			t.Fatalf("%s: unmarshal filled: %v", paramsType.Name(), err)
		}
		for k, v := range obj {
			if strings.TrimSpace(string(v)) == "null" {
				t.Errorf("%s.%s marshaled as null", paramsType.Name(), k)
			}
		}
	}
}

// loadCatalogNameMap loads a slug-to-Go-method mapping JSON file.
func loadCatalogNameMap(t *testing.T, namesPath string) map[string]string {
	t.Helper()
	raw, err := os.ReadFile(namesPath)
	if err != nil {
		t.Fatalf("read names map %q: %v", namesPath, err)
	}
	var m map[string]struct {
		Nome string `json:"nome"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("parse names map: %v", err)
	}
	out := make(map[string]string, len(m))
	for slug, entry := range m {
		out[slug] = entry.Nome
	}
	return out
}
