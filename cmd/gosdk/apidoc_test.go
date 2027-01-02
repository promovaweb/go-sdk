package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupAPIDocFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	modDir := filepath.Join(root, "core", "sample")
	if err := os.MkdirAll(filepath.Join(modDir, "internal", "secret"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(modDir, "submod"), 0o755); err != nil {
		t.Fatal(err)
	}

	write := func(rel, content string) {
		t.Helper()
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	write("core/sample/go.mod", "module github.com/promovaweb/go-sdk/core/sample\n\ngo 1.27\n")
	write("core/sample/README.md", "# sample\n\nMódulo de exemplo para testes de AST.\n")
	write("core/sample/sample.go", `// Package sample fornece tipos e funções de exemplo.
package sample

import "errors"

// DefaultTimeout define o timeout padrão.
const DefaultTimeout = 30

// ErrNotFound indica registro ausente.
var ErrNotFound = errors.New("not found")

// ID representa um identificador tipado.
type ID string

// IDAlias é um alias para ID.
type IDAlias = ID

// Base contém metadados comuns.
type Base struct {
	TenantID string `+"`json:\"tenant_id\"`"+`
}

// Item representa uma entidade de domínio.
type Item struct {
	Base
	Name   string `+"`json:\"name\"`"+`
	hidden int
}

// Store define o contrato de persistência.
type Store interface {
	Get(id ID) (*Item, error)
}

// NewItem cria um novo Item.
func NewItem(name string) *Item {
	return &Item{Name: name}
}

// Validate verifica se o item é válido.
func (i *Item) Validate() error {
	return nil
}

// Label retorna o rótulo formatado.
func (i Item) Label() string {
	return i.Name
}

// FormatPair formata chave e valor.
func FormatPair(key, value string) (string, bool) {
	return key + "=" + value, true
}

func helper() {}
`)
	write("core/sample/sample_test.go", "package sample\nfunc TestIgnored() {}\n")
	write("core/sample/internal/secret/secret.go", "package secret\nfunc Hidden() {}\n")
	write("core/sample/submod/go.mod", "module github.com/promovaweb/go-sdk/core/sample/submod\n\ngo 1.27\n")
	write("core/sample/submod/sub.go", "package submod\nfunc SubFunc() {}\n")
	write("core/sample/submod/README.md", "# submod\n\nSubmódulo independente.\n")

	return root
}

func TestExtractModuleAPI(t *testing.T) {
	root := setupAPIDocFixture(t)
	modDir := filepath.Join(root, "core", "sample")

	mod, err := extractModuleAPI(root, modDir, "github.com/promovaweb/go-sdk/core/sample")
	if err != nil {
		t.Fatalf("extractModuleAPI failed: %v", err)
	}
	if mod.PackageCount != 1 {
		t.Fatalf("expected 1 package (excluding internal and submod), got %d", mod.PackageCount)
	}
	pkg := mod.Packages[0]
	if pkg.Name != "sample" {
		t.Fatalf("expected package name 'sample', got %q", pkg.Name)
	}
	if len(pkg.Consts) != 1 || pkg.Consts[0].Names[0] != "DefaultTimeout" {
		t.Fatalf("unexpected consts: %+v", pkg.Consts)
	}
	if len(pkg.Vars) != 1 || pkg.Vars[0].Names[0] != "ErrNotFound" {
		t.Fatalf("unexpected vars: %+v", pkg.Vars)
	}
	if len(pkg.Funcs) != 1 || pkg.Funcs[0].Name != "FormatPair" {
		t.Fatalf("unexpected funcs: %+v", pkg.Funcs)
	}
	if len(pkg.Funcs[0].Params) != 2 || len(pkg.Funcs[0].Results) != 2 {
		t.Fatalf("unexpected FormatPair params/results: %+v", pkg.Funcs[0])
	}

	typesByName := make(map[string]TypeAPIDoc)
	for _, typ := range pkg.Types {
		typesByName[typ.Name] = typ
	}
	if typesByName["ID"].Kind != "named" {
		t.Errorf("expected ID kind=named, got %q", typesByName["ID"].Kind)
	}
	if typesByName["IDAlias"].Kind != "alias" {
		t.Errorf("expected IDAlias kind=alias, got %q", typesByName["IDAlias"].Kind)
	}
	item := typesByName["Item"]
	if item.Kind != "struct" {
		t.Errorf("expected Item kind=struct, got %q", item.Kind)
	}
	if len(item.Fields) != 2 {
		t.Errorf("expected 2 exported fields (Base + Name), got %+v", item.Fields)
	}
	if len(item.Constructors) != 1 || item.Constructors[0].Name != "NewItem" {
		t.Errorf("expected constructor NewItem, got %+v", item.Constructors)
	}
	if len(item.Methods) != 2 {
		t.Errorf("expected 2 methods (Label + Validate), got %+v", item.Methods)
	}
	store := typesByName["Store"]
	if store.Kind != "interface" || len(store.Fields) != 1 || store.Fields[0].Name != "Get" {
		t.Errorf("unexpected Store interface: %+v", store)
	}
}

func TestAPIDocWriteCatalogLLMsAndCheck(t *testing.T) {
	root := setupAPIDocFixture(t)

	var stdout, stderr bytes.Buffer
	if code := run([]string{"apidoc", "--root", root, "--write"}, &stdout, &stderr); code != 0 {
		t.Fatalf("apidoc --write failed (code %d): %s", code, stderr.String())
	}

	apiMDPath := filepath.Join(root, "core", "sample", "API.md")
	rawMD, err := os.ReadFile(apiMDPath)
	if err != nil {
		t.Fatalf("expected API.md to exist: %v", err)
	}
	md := string(rawMD)
	for _, want := range []string{
		"Referência Completa de API",
		"Gerado automaticamente via AST",
		"DefaultTimeout",
		"ErrNotFound",
		"FormatPair",
		"NewItem",
		"Validate",
		"Label",
		"TenantID",
		"Store",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("API.md missing %q", want)
		}
	}

	apiCatalogPath := filepath.Join(root, "api-catalog.json")
	rawCat, err := os.ReadFile(apiCatalogPath)
	if err != nil {
		t.Fatalf("expected api-catalog.json to exist: %v", err)
	}
	var cat APICatalogReport
	if err := json.Unmarshal(rawCat, &cat); err != nil {
		t.Fatalf("invalid api-catalog.json: %v", err)
	}
	if cat.ModuleCount != 2 {
		t.Fatalf("expected 2 modules in api-catalog.json, got %d", cat.ModuleCount)
	}

	// Enrich catalog.json and check llms.txt output.
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"catalog", "--root", root, "--write"}, &stdout, &stderr); code != 0 {
		t.Fatalf("catalog --write failed (code %d): %s", code, stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"llms", "--root", root, "--write"}, &stdout, &stderr); code != 0 {
		t.Fatalf("llms --write failed (code %d): %s", code, stderr.String())
	}
	rawLLMs, err := os.ReadFile(filepath.Join(root, "llms.txt"))
	if err != nil {
		t.Fatal(err)
	}
	llms := string(rawLLMs)
	if !strings.Contains(llms, "api-catalog.json") || !strings.Contains(llms, "core/sample/API.md") {
		t.Errorf("llms.txt missing api-catalog.json or API.md link")
	}

	// check must pass when everything is present.
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"check", "--root", root}, &stdout, &stderr); code != 0 {
		t.Fatalf("expected check to pass, got code %d: %s", code, stderr.String())
	}

	// check must fail when API.md is removed.
	if err := os.Remove(apiMDPath); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"check", "--root", root}, &stdout, &stderr); code == 0 {
		t.Fatalf("expected check to fail when API.md is missing")
	}
	if !strings.Contains(stderr.String(), "API.md") {
		t.Errorf("expected API.md violation in stderr, got: %s", stderr.String())
	}

	// Restore API.md and test missing module in api-catalog.json.
	if err := os.WriteFile(apiMDPath, rawMD, 0o644); err != nil {
		t.Fatal(err)
	}
	emptyCat := `{"version":"v0.6.0","module_count":0,"modules":[]}`
	if err := os.WriteFile(apiCatalogPath, []byte(emptyCat), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"check", "--root", root}, &stdout, &stderr); code == 0 {
		t.Fatalf("expected check to fail when api-catalog.json misses modules")
	}
	if !strings.Contains(stderr.String(), "api-catalog.json") {
		t.Errorf("expected api-catalog.json violation in stderr, got: %s", stderr.String())
	}
}
