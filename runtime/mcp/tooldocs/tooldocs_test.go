package tooldocs_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/tooldocs"
)

// spyTB records Errorf calls without failing the outer test.
type spyTB struct {
	// TB embeds testing.TB to satisfy the interface.
	testing.TB
	// errs collects formatted failure messages.
	errs []string
}

// Helper is a no-op stub for testing.TB.
func (*spyTB) Helper() {}

// Errorf appends one formatted message.
func (s *spyTB) Errorf(format string, args ...any) {
	s.errs = append(s.errs, fmt.Sprintf(format, args...))
}

// sampleModule builds a representative Module with read, write, bulk_write,
// bulk_delete, conditional confirmation, isolated group, enums, and nested objects.
func sampleModule() sdkmcp.Module {
	noop := func(_ context.Context, _ sdkmcp.ToolCall) (any, error) { return map[string]any{"ok": true}, nil }
	return sdkmcp.Module{
		Name:           "demo",
		IsolatedGroups: []string{"money_out"},
		Tools: []sdkmcp.Tool{
			{
				Name:        "list_items",
				Description: "List items.",
				Group:       "core",
				Default:     true,
				Permission:  sdkmcp.PermissionRead,
				Annotations: sdkmcp.ReadOnlyAnnotations("List Items"),
				InputSchema: json.RawMessage(`{
					"type":"object",
					"properties":{
						"account":{"type":"string"},
						"confirm_token":{"type":"string"},
						"status":{"type":"string","enum":["open","closed"],"default":"open"},
						"limit":{"type":"integer","minimum":1,"maximum":100,"default":20},
						"filter":{"type":"object","properties":{"since":{"type":"string","format":"date"}},"required":["since"]}
					},
					"required":["status"]
				}`),
				Handler: noop,
			},
			{
				Name:        "send_note",
				Description: "Send note.",
				Group:       "core",
				Permission:  sdkmcp.PermissionWrite,
				Annotations: sdkmcp.WriteAnnotations("Send Note", false),
				ShouldConfirm: func(_ context.Context, _ sdkmcp.ToolCall) (bool, error) {
					return true, nil
				},
				Handler: noop,
			},
			{
				Name:        "transfer",
				Description: "Transfer money.",
				Group:       "money_out",
				Permission:  sdkmcp.PermissionWrite,
				BulkWrite:   true,
				Annotations: sdkmcp.WriteAnnotations("Transfer", false),
				InputSchema: json.RawMessage(`{"type":"object","properties":{"amount":{"type":"string"}},"required":["amount"]}`),
				Handler:     noop,
			},
			{
				Name:            "purge",
				Description:     "Purge all records.",
				Permission:      sdkmcp.PermissionDelete,
				BulkDestructive: true,
				Annotations:     sdkmcp.DestructiveAnnotations("Purge", false),
				Handler:         noop,
			},
		},
	}
}

// validCatalog returns a complete, valid Portuguese Catalog for sampleModule.
func validCatalog() tooldocs.Catalog {
	return tooldocs.Catalog{
		Description: "Servidor MCP de demonstração para consultar itens e operar transferências.",
		CommonParams: map[string]tooldocs.ParamDoc{
			"account": {Description: "Apelido da conta configurada para esta chamada."},
		},
		Groups: map[string]tooldocs.GroupDoc{
			"core": {
				Description: "Consultas e anotações do dia a dia.",
				Enable:      `sdkmcp.WithGroups("core")`,
			},
			"money_out": {
				Description: "Saídas financeiras que exigem ativação explícita pelo nome.",
				Enable:      `sdkmcp.WithGroups("money_out")`,
			},
		},
		Tools: map[string]tooldocs.ToolDoc{
			"demo_list_items": {
				Description:   "Lista os itens filtrados por status e data inicial.",
				ExamplePrompt: "quais itens estão abertos desde janeiro?",
				Methods:       []string{"Items.List"},
				Params: map[string]tooldocs.ParamDoc{
					"status": {
						Description: "Situação dos itens retornados na busca.",
						Example:     "open",
						EnumDescriptions: map[string]string{
							"open":   "Itens em aberto aguardando ação",
							"closed": "Itens já encerrados",
						},
					},
					"limit": {
						Description: "Quantidade máxima de itens por página.",
						Example:     "20",
					},
					"filter": {
						Description: "Critérios adicionais de recorte por data.",
						Fields: map[string]tooldocs.ParamDoc{
							"since": {
								Description: "Data inicial no formato AAAA-MM-DD.",
								Example:     "2027-01-01",
							},
						},
					},
				},
				Returns: tooldocs.ReturnDoc{
					Description: "Lista paginada com os itens encontrados.",
					Fields: []tooldocs.FieldDoc{
						{Name: "items", Type: "array", Description: "Registros encontrados nesta página."},
					},
				},
				Errors: []tooldocs.ErrorDoc{
					{Code: "invalid_arguments", Description: "Quando o status ou a data estiverem fora do formato esperado."},
				},
			},
			"demo_send_note": {
				Description:         "Envia uma anotação interna com confirmação conforme a chamada.",
				ExamplePrompt:       "envie uma nota para o time financeiro",
				ConfirmationExample: "Enviar nota para o time financeiro.",
				Returns: tooldocs.ReturnDoc{
					Description: "Confirmação de envio da anotação.",
				},
			},
			"demo_transfer": {
				Description:         "Executa transferência em lote no grupo isolado.",
				ExamplePrompt:       "faça a transferência de 100 reais",
				ConfirmationExample: "Transferência de R$ 100,00 na conta principal.\n",
				Methods:             []string{"Transfers.Create"},
				Params: map[string]tooldocs.ParamDoc{
					"amount": {Description: "Valor em reais a transferir.", Example: "100.00"},
				},
				Returns: tooldocs.ReturnDoc{
					Description: "Identificador da transferência criada.",
				},
			},
			"demo_purge": {
				Description:         "Remove todos os registros selecionados em massa.",
				ExamplePrompt:       "apague os rascunhos antigos",
				ConfirmationExample: "Exclusão definitiva de rascunhos antigos.",
				Returns: tooldocs.ReturnDoc{
					Description: "Resumo dos registros removidos.",
				},
			},
		},
	}
}

// TestToolDocsGenerateAndCheck verifies Build, RenderMarkdown, RenderJSON,
// Skeleton, WriteFiles, CheckFiles, AssertUpToDate, and every validation failure.
func TestToolDocsGenerateAndCheck(t *testing.T) {
	t.Parallel()

	mod := sampleModule()
	cat := validCatalog()
	cfg := tooldocs.Config{
		Version: "0.2.0",
	}

	doc, err := tooldocs.Build(mod, cfg, cat)
	if err != nil {
		t.Fatalf("Build valid: %v", err)
	}
	if doc.SchemaVersion != tooldocs.SchemaVersion || doc.Module != "demo" || len(doc.Groups) != 2 || len(doc.Tools) != 4 {
		t.Fatalf("unexpected Document summary: %+v", doc)
	}

	md := tooldocs.RenderMarkdown(doc)
	for _, want := range []string{
		"# Ferramentas MCP (demo)",
		"## Grupos",
		"| `money_out` | Sim | Não |",
		"### `demo_list_items`",
		"`filter.since`",
		"#### Exemplo de prévia de confirmação",
		"#### Erros comuns",
		"Esta ferramenta não recebe parâmetros.",
		"Conforme a chamada",
		"Sim (obrigatória)",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("rendered Markdown missing %q:\n%s", want, md)
		}
	}

	rawJSON := tooldocs.RenderJSON(doc)
	if !strings.Contains(string(rawJSON), `"schema_version": "1.0.0"`) {
		t.Fatalf("RenderJSON missing schema_version: %s", string(rawJSON))
	}

	// WriteFiles, CheckFiles, and AssertUpToDate round-trip on temp files.
	dir := t.TempDir()
	ptPath := filepath.Join(dir, "tools.pt.json")
	mdPath := filepath.Join(dir, "tools.md")
	jsonPath := filepath.Join(dir, "tools.json")

	catBytes, _ := json.MarshalIndent(cat, "", "  ")
	if err := os.WriteFile(ptPath, catBytes, 0o600); err != nil {
		t.Fatalf("write pt.json: %v", err)
	}
	if err := tooldocs.WriteFiles(mod, cfg, ptPath, mdPath, jsonPath); err != nil {
		t.Fatalf("WriteFiles: %v", err)
	}
	if err := tooldocs.CheckFiles(mod, cfg, ptPath, mdPath, jsonPath); err != nil {
		t.Fatalf("CheckFiles: %v", err)
	}
	tooldocs.AssertUpToDate(t, mod, cfg, ptPath, mdPath, jsonPath)

	// Drift detection for Markdown and JSON.
	if err := os.WriteFile(mdPath, []byte("stale\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	spy := &spyTB{TB: t}
	tooldocs.AssertUpToDate(spy, mod, cfg, ptPath, mdPath, jsonPath)
	if len(spy.errs) != 1 {
		t.Fatalf("expected 1 drift error for stale md, got %v", spy.errs)
	}
	if err := tooldocs.WriteFiles(mod, cfg, ptPath, mdPath, jsonPath); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(jsonPath, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := tooldocs.CheckFiles(mod, cfg, ptPath, mdPath, jsonPath); err == nil {
		t.Fatal("expected error for stale json")
	}

	// Missing files and invalid JSON catalog errors.
	if _, err := tooldocs.LoadCatalog(filepath.Join(dir, "missing.json")); err == nil {
		t.Fatal("expected error for missing catalog")
	}
	badJSONPath := filepath.Join(dir, "bad.json")
	_ = os.WriteFile(badJSONPath, []byte("{bad"), 0o600)
	if _, err := tooldocs.LoadCatalog(badJSONPath); err == nil {
		t.Fatal("expected error for malformed catalog")
	}
	if err := tooldocs.WriteFiles(mod, cfg, badJSONPath, mdPath, jsonPath); err == nil {
		t.Fatal("expected WriteFiles error on bad catalog")
	}
	if err := tooldocs.CheckFiles(mod, cfg, badJSONPath, mdPath, jsonPath); err == nil {
		t.Fatal("expected CheckFiles error on bad catalog")
	}
	if err := tooldocs.CheckFiles(mod, cfg, ptPath, filepath.Join(dir, "no.md"), jsonPath); err == nil {
		t.Fatal("expected CheckFiles error on missing md")
	}
	if err := tooldocs.CheckFiles(mod, cfg, ptPath, mdPath, filepath.Join(dir, "no.json")); err == nil {
		t.Fatal("expected CheckFiles error on missing json")
	}
	if err := tooldocs.WriteFiles(mod, cfg, ptPath, filepath.Join(dir, "nodir", "a.md"), jsonPath); err == nil {
		t.Fatal("expected WriteFiles error on unwritable md path")
	}
	if err := tooldocs.WriteFiles(mod, cfg, ptPath, mdPath, filepath.Join(dir, "nodir", "a.json")); err == nil {
		t.Fatal("expected WriteFiles error on unwritable json path")
	}

	// Skeleton generates TODO entries that Build rejects, while preserving existing entries.
	skel := tooldocs.Skeleton(mod, cfg, nil)
	if skel.Description != "TODO" || skel.Groups["core"].Description != "TODO" || skel.Tools["demo_list_items"].Params["status"].EnumDescriptions["open"] != "TODO" {
		t.Fatalf("unexpected Skeleton: %+v", skel)
	}
	if _, err := tooldocs.Build(mod, cfg, skel); err == nil {
		t.Fatal("Build must reject TODO placeholders from Skeleton")
	}
	// Skeleton with existing preserves existing descriptions and common params.
	skel2 := tooldocs.Skeleton(mod, cfg, &cat)
	if skel2.Tools["demo_list_items"].Description != cat.Tools["demo_list_items"].Description {
		t.Fatal("Skeleton overwrote existing tool description")
	}
	if _, hasCommon := skel2.Tools["demo_list_items"].Params["account"]; hasCommon {
		t.Fatal("Skeleton should not duplicate common_params without override")
	}
	// PrefixTools=false path.
	noPrefix := false
	skelNoPrefix := tooldocs.Skeleton(mod, tooldocs.Config{PrefixTools: &noPrefix}, nil)
	if _, ok := skelNoPrefix.Tools["list_items"]; !ok {
		t.Fatal("expected unprefixed tool key in Skeleton")
	}

	// Validation rejection matrix.
	checkErr := func(name string, m sdkmcp.Module, c tooldocs.Catalog) {
		t.Helper()
		if _, err := tooldocs.Build(m, cfg, c); err == nil {
			t.Errorf("case %q: expected Build error, got nil", name)
		}
	}

	checkErr("empty module name", sdkmcp.Module{}, cat)

	cBadDesc := validCatalog()
	cBadDesc.Description = "demo" // repeats module name
	checkErr("desc repeats identifier", mod, cBadDesc)

	cEmptyDesc := validCatalog()
	cEmptyDesc.Description = ""
	checkErr("empty desc", mod, cEmptyDesc)

	cExtraGroup := validCatalog()
	cExtraGroup.Groups["ghost"] = tooldocs.GroupDoc{Description: "x", Enable: "y"}
	checkErr("extra group", mod, cExtraGroup)

	cMissingGroup := validCatalog()
	delete(cMissingGroup.Groups, "core")
	checkErr("missing group", mod, cMissingGroup)

	cBadGroupDesc := validCatalog()
	cBadGroupDesc.Groups["core"] = tooldocs.GroupDoc{Description: "TODO: fill", Enable: "ok"}
	checkErr("bad group desc", mod, cBadGroupDesc)

	cBadGroupEnable := validCatalog()
	cBadGroupEnable.Groups["core"] = tooldocs.GroupDoc{Description: "ok", Enable: ""}
	checkErr("bad group enable", mod, cBadGroupEnable)

	cExtraTool := validCatalog()
	cExtraTool.Tools["demo_ghost"] = tooldocs.ToolDoc{}
	checkErr("extra tool", mod, cExtraTool)

	cMissingTool := validCatalog()
	delete(cMissingTool.Tools, "demo_purge")
	checkErr("missing tool", mod, cMissingTool)

	cBadToolDesc := validCatalog()
	td := cBadToolDesc.Tools["demo_purge"]
	td.Description = ""
	cBadToolDesc.Tools["demo_purge"] = td
	checkErr("bad tool desc", mod, cBadToolDesc)

	cBadPrompt := validCatalog()
	td = cBadPrompt.Tools["demo_purge"]
	td.ExamplePrompt = ""
	cBadPrompt.Tools["demo_purge"] = td
	checkErr("bad example prompt", mod, cBadPrompt)

	cBadReturn := validCatalog()
	td = cBadReturn.Tools["demo_purge"]
	td.Returns.Description = ""
	cBadReturn.Tools["demo_purge"] = td
	checkErr("bad return desc", mod, cBadReturn)

	cEmptyFieldName := validCatalog()
	td = cEmptyFieldName.Tools["demo_list_items"]
	td.Returns.Fields = []tooldocs.FieldDoc{{Name: "", Type: "string", Description: "desc"}}
	cEmptyFieldName.Tools["demo_list_items"] = td
	checkErr("empty return field name", mod, cEmptyFieldName)

	cBadFieldDesc := validCatalog()
	td = cBadFieldDesc.Tools["demo_list_items"]
	td.Returns.Fields = []tooldocs.FieldDoc{{Name: "items", Type: "array", Description: "items"}}
	cBadFieldDesc.Tools["demo_list_items"] = td
	checkErr("return field repeats name", mod, cBadFieldDesc)

	cEmptyErrCode := validCatalog()
	td = cEmptyErrCode.Tools["demo_list_items"]
	td.Errors = []tooldocs.ErrorDoc{{Code: "", Description: "desc"}}
	cEmptyErrCode.Tools["demo_list_items"] = td
	checkErr("empty error code", mod, cEmptyErrCode)

	cBadErrDesc := validCatalog()
	td = cBadErrDesc.Tools["demo_list_items"]
	td.Errors = []tooldocs.ErrorDoc{{Code: "not_found", Description: ""}}
	cBadErrDesc.Tools["demo_list_items"] = td
	checkErr("empty error desc", mod, cBadErrDesc)

	cMissingConfirm := validCatalog()
	td = cMissingConfirm.Tools["demo_purge"]
	td.ConfirmationExample = ""
	cMissingConfirm.Tools["demo_purge"] = td
	checkErr("missing confirmation example", mod, cMissingConfirm)

	cMissingParam := validCatalog()
	td = cMissingParam.Tools["demo_list_items"]
	delete(td.Params, "limit")
	cMissingParam.Tools["demo_list_items"] = td
	checkErr("missing param", mod, cMissingParam)

	cExtraParam := validCatalog()
	td = cExtraParam.Tools["demo_list_items"]
	td.Params["ghost"] = tooldocs.ParamDoc{Description: "extra"}
	cExtraParam.Tools["demo_list_items"] = td
	checkErr("extra param", mod, cExtraParam)

	cBadParamDesc := validCatalog()
	td = cBadParamDesc.Tools["demo_list_items"]
	td.Params["limit"] = tooldocs.ParamDoc{Description: "limit"}
	cBadParamDesc.Tools["demo_list_items"] = td
	checkErr("param repeats name", mod, cBadParamDesc)

	cMissingEnum := validCatalog()
	td = cMissingEnum.Tools["demo_list_items"]
	st := td.Params["status"]
	st.EnumDescriptions = map[string]string{"open": "aberto"}
	td.Params["status"] = st
	cMissingEnum.Tools["demo_list_items"] = td
	checkErr("missing enum desc", mod, cMissingEnum)

	cBadEnumDesc := validCatalog()
	td = cBadEnumDesc.Tools["demo_list_items"]
	st = td.Params["status"]
	st.EnumDescriptions = map[string]string{"open": "open", "closed": "fechado"}
	td.Params["status"] = st
	cBadEnumDesc.Tools["demo_list_items"] = td
	checkErr("enum desc repeats value", mod, cBadEnumDesc)

	cExtraEnum := validCatalog()
	td = cExtraEnum.Tools["demo_list_items"]
	st = td.Params["status"]
	st.EnumDescriptions = map[string]string{"open": "aberto", "closed": "fechado", "extra": "sobrando"}
	td.Params["status"] = st
	cExtraEnum.Tools["demo_list_items"] = td
	checkErr("extra enum desc", mod, cExtraEnum)

	cEnumOnNonEnum := validCatalog()
	td = cEnumOnNonEnum.Tools["demo_list_items"]
	lim := td.Params["limit"]
	lim.EnumDescriptions = map[string]string{"1": "um"}
	td.Params["limit"] = lim
	cEnumOnNonEnum.Tools["demo_list_items"] = td
	checkErr("enum desc on non-enum", mod, cEnumOnNonEnum)

	cFieldsOnNonObj := validCatalog()
	td = cFieldsOnNonObj.Tools["demo_list_items"]
	lim = td.Params["limit"]
	lim.Fields = map[string]tooldocs.ParamDoc{"x": {Description: "x desc"}}
	td.Params["limit"] = lim
	cFieldsOnNonObj.Tools["demo_list_items"] = td
	checkErr("fields on non-object", mod, cFieldsOnNonObj)

	cBadNested := validCatalog()
	td = cBadNested.Tools["demo_list_items"]
	flt := td.Params["filter"]
	flt.Fields = map[string]tooldocs.ParamDoc{}
	td.Params["filter"] = flt
	cBadNested.Tools["demo_list_items"] = td
	checkErr("missing nested field", mod, cBadNested)

	// Invalid InputSchema JSON and null/typeless property schema branches.
	badSchemaMod := sampleModule()
	badSchemaMod.Tools[0].InputSchema = json.RawMessage(`{bad`)
	checkErr("invalid input schema json", badSchemaMod, cat)

	nullSchemaMod := sampleModule()
	nullSchemaMod.Tools[3].InputSchema = json.RawMessage(`null`)
	if _, err := tooldocs.Build(nullSchemaMod, cfg, cat); err != nil {
		t.Fatalf("null schema should parse as empty object: %v", err)
	}

	// DestructiveHint on write tool + untyped property in schema + WriteFiles build error.
	destMod := sdkmcp.Module{
		Name: "x",
		Tools: []sdkmcp.Tool{{
			Name:        "act",
			Description: "Act.",
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.DestructiveAnnotations("Act", false),
			InputSchema: json.RawMessage(`{"type":"object","properties":{"raw":{}}}`),
			Handler:     func(_ context.Context, _ sdkmcp.ToolCall) (any, error) { return nil, nil },
		}},
	}
	destCat := tooldocs.Catalog{
		Description: "Módulo auxiliar de teste.",
		Tools: map[string]tooldocs.ToolDoc{
			"x_act": {
				Description:         "Executa ação destrutiva.",
				ExamplePrompt:       "execute a ação",
				ConfirmationExample: "Confirmar ação.",
				Params:              map[string]tooldocs.ParamDoc{"raw": {Description: "Valor bruto de entrada."}},
				Returns:             tooldocs.ReturnDoc{Description: "Resultado da ação."},
			},
		},
	}
	if _, err := tooldocs.Build(destMod, tooldocs.Config{PrefixTools: &noPrefix}, destCat); err == nil {
		t.Fatal("expected mismatch when PrefixTools=false and catalog uses prefixed key")
	}
	if _, err := tooldocs.Build(destMod, cfg, destCat); err != nil {
		t.Fatalf("Build with DestructiveHint and untyped prop: %v", err)
	}
	badCatPath := filepath.Join(dir, "empty_cat.json")
	_ = os.WriteFile(badCatPath, []byte(`{}`), 0o600)
	if err := tooldocs.WriteFiles(mod, cfg, badCatPath, mdPath, jsonPath); err == nil {
		t.Fatal("expected WriteFiles Build error")
	}
	if err := tooldocs.CheckFiles(mod, cfg, badCatPath, mdPath, jsonPath); err == nil {
		t.Fatal("expected CheckFiles Build error")
	}
}
