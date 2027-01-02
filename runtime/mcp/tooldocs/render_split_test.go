package tooldocs

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// TestRenderV021FormattingAndSplit verifies the v0.2.1 Markdown rendering rules:
// no em-dashes, dynamic omission of all-empty columns, plain-prose enable text
// with only code tokens in backticks, isolated group explanation, grouped TOC
// with default profile first, per-group split above MaxPageBytes, and
// ExpectedPreviews verification.
func TestRenderV021FormattingAndSplit(t *testing.T) {
	t.Parallel()

	mod := sdkmcp.Module{
		Name:           "acme",
		IsolatedGroups: []string{"money"},
		Tools: []sdkmcp.Tool{
			{
				Name:        "ping",
				Description: "Ping",
				Group:       "core",
				Default:     true,
				Permission:  sdkmcp.PermissionRead,
				InputSchema: json.RawMessage(`{"type":"object","properties":{"q":{"type":"string"}}}`),
			},
			{
				Name:        "z_ping",
				Description: "Second ping",
				Group:       "core",
				Default:     true,
				Permission:  sdkmcp.PermissionRead,
				InputSchema: json.RawMessage(`{"type":"object"}`),
			},
			{
				Name:        "a_extra",
				Description: "Extra in core",
				Group:       "core",
				Permission:  sdkmcp.PermissionRead,
				InputSchema: json.RawMessage(`{"type":"object"}`),
			},
			{
				Name:        "billing_info",
				Description: "Billing info",
				Group:       "billing",
				Permission:  sdkmcp.PermissionRead,
				InputSchema: json.RawMessage(`{"type":"object"}`),
			},
			{
				Name:        "alerts_info",
				Description: "Alerts info",
				Group:       "alerts",
				Permission:  sdkmcp.PermissionRead,
				InputSchema: json.RawMessage(`{"type":"object"}`),
			},
			{
				Name:                "send_money",
				Description:         "Send money",
				Group:               "money",
				Permission:          sdkmcp.PermissionWrite,
				RequireConfirmation: true,
				InputSchema:         json.RawMessage(`{"type":"object","required":["amount"],"properties":{"amount":{"type":"string","default":"10.00"}}}`),
			},
			{
				Name:        "ungrouped_info",
				Description: "Ungrouped info",
				Permission:  sdkmcp.PermissionRead,
				InputSchema: json.RawMessage(`{"type":"object"}`),
			},
		},
	}

	cat := Catalog{
		Description: "Servidor MCP de exemplo para testes de renderização.",
		Groups: map[string]GroupDoc{
			"alerts": {
				Description: "Alertas opcionais do sistema.",
				Enable:      "sdkmcp.WithGroups(\"alerts\")",
			},
			"billing": {
				Description: "Consultas opcionais de cobrança.",
				Enable:      "sdkmcp.WithGroups(\"billing\")",
			},
			"core": {
				Description: "Operações básicas ligadas no perfil padrão.",
				Enable:      "Ligado no perfil padrão.",
			},
			"money": {
				Description: "Operações sensíveis de saída de dinheiro.",
				Enable:      "Exige sdkmcp.WithGroups(\"money\") e sdkmcp.AllowWrite().",
			},
		},
		Tools: map[string]ToolDoc{
			"acme_a_extra": {
				Description:   "Ferramenta extra opcional no grupo core.",
				ExamplePrompt: "Execute a consulta extra.",
				Returns:       ReturnDoc{Description: "Resultado extra."},
			},
			"acme_alerts_info": {
				Description:   "Lista alertas ativos.",
				ExamplePrompt: "Quais alertas estão ativos?",
				Returns:       ReturnDoc{Description: "Lista de alertas."},
			},
			"acme_billing_info": {
				Description:   "Consulta resumo de cobrança.",
				ExamplePrompt: "Mostre o resumo de cobrança.",
				Returns:       ReturnDoc{Description: "Resumo de cobrança."},
			},
			"acme_ping": {
				Description:   "Verifica conectividade com o servidor. Segunda frase omitida no sumário.",
				ExamplePrompt: "O servidor está ativo?",
				Params: map[string]ParamDoc{
					"q": {Description: "Texto opcional de teste."},
				},
				Returns: ReturnDoc{Description: "Confirmação de resposta."},
			},
			"acme_z_ping": {
				Description:   "Segunda verificação de conectividade.",
				ExamplePrompt: "Rode a segunda verificação.",
				Returns:       ReturnDoc{Description: "Confirmação da segunda verificação."},
			},
			"acme_send_money": {
				Description:         "Envia valor para o destino informado.",
				ExamplePrompt:       "Envie R$ 10,00 para teste.",
				ConfirmationExample: "Enviar R$ 10,00 para destino de teste.",
				Params: map[string]ParamDoc{
					"amount": {Description: "Valor em reais."},
				},
				Returns: ReturnDoc{Description: "Recibo da transferência."},
			},
			"acme_ungrouped_info": {
				Description:   "Retorna metadados gerais sem grupo.",
				ExamplePrompt: "Mostre os metadados gerais.",
				Returns:       ReturnDoc{Description: "Objeto de metadados."},
			},
		},
	}

	cfg := Config{
		Version: "0.2.1",
		Title:   "Ferramentas Acme",
		ExpectedPreviews: map[string]string{
			"acme_send_money": "Enviar R$ 10,00 para destino de teste.",
		},
	}

	doc, err := Build(mod, cfg, cat)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	md := RenderMarkdown(doc)
	if strings.Contains(md, "—") {
		t.Fatalf("rendered markdown must not contain em-dash:\n%s", md)
	}
	if !strings.Contains(md, "Grupos isolados nunca entram no perfil padrão") {
		t.Fatalf("missing isolated group explanation:\n%s", md)
	}
	if !strings.Contains(md, "Exige `sdkmcp.WithGroups(\"money\")` e `sdkmcp.AllowWrite()`.") {
		t.Fatalf("expected prose enable text with code tokens in backticks:\n%s", md)
	}
	if strings.Contains(md, "`Ligado no perfil padrão.`") {
		t.Fatalf("plain Portuguese enable text must not be wrapped in backticks:\n%s", md)
	}
	// acme_ping has no enum/default -> parameter table omits Valores aceitos and Padrão columns.
	if !strings.Contains(md, "| Parâmetro | Tipo | Obrigatório | Descrição |") {
		t.Fatalf("expected compact param table without empty columns:\n%s", md)
	}
	// Default group "core" must appear before isolated group "money" in summary.
	idxCore := strings.Index(md, "### `core` (perfil padrão)")
	idxMoney := strings.Index(md, "### `money` (isolado)")
	if idxCore < 0 || idxMoney < 0 || idxCore > idxMoney {
		t.Fatalf("expected default group before isolated group in summary: core=%d money=%d", idxCore, idxMoney)
	}

	// ExpectedPreviews mismatch and missing tool must fail Build.
	badCfg := cfg
	badCfg.ExpectedPreviews = map[string]string{"acme_send_money": "Outra prévia"}
	if _, buildErr := Build(mod, badCfg, cat); buildErr == nil || !strings.Contains(buildErr.Error(), "differs from live preview") {
		t.Fatalf("expected preview mismatch error, got %v", buildErr)
	}
	missingCfg := cfg
	missingCfg.ExpectedPreviews = map[string]string{"other": "x"}
	if _, buildErr := Build(mod, missingCfg, cat); buildErr == nil || !strings.Contains(buildErr.Error(), "missing from Config.ExpectedPreviews") {
		t.Fatalf("expected missing preview error, got %v", buildErr)
	}

	// Local name lookup in ExpectedPreviews also works.
	localCfg := cfg
	localCfg.ExpectedPreviews = map[string]string{"send_money": "Enviar R$ 10,00 para destino de teste."}
	if _, buildErr := Build(mod, localCfg, cat); buildErr != nil {
		t.Fatalf("Build with local ExpectedPreviews key: %v", buildErr)
	}

	// Split mode when MaxPageBytes is smaller than full page.
	dir := t.TempDir()
	ptPath := filepath.Join(dir, "tools.pt.json")
	mdPath := filepath.Join(dir, "tools.md")
	jsonPath := filepath.Join(dir, "tools.json")
	rawPT, _ := json.MarshalIndent(cat, "", "  ")
	if err = os.WriteFile(ptPath, rawPT, 0o600); err != nil {
		t.Fatalf("write pt: %v", err)
	}

	splitCfg := cfg
	splitCfg.MaxPageBytes = 200
	if err = WriteFiles(mod, splitCfg, ptPath, mdPath, jsonPath); err != nil {
		t.Fatalf("WriteFiles(split): %v", err)
	}
	if _, err = os.Stat(filepath.Join(dir, "tools", "core.md")); err != nil {
		t.Fatalf("expected split file tools/core.md: %v", err)
	}
	if _, err = os.Stat(filepath.Join(dir, "tools", "money.md")); err != nil {
		t.Fatalf("expected split file tools/money.md: %v", err)
	}
	if err = CheckFiles(mod, splitCfg, ptPath, mdPath, jsonPath); err != nil {
		t.Fatalf("CheckFiles(split): %v", err)
	}
	AssertUpToDate(t, mod, splitCfg, ptPath, mdPath, jsonPath)

	// Non-isolated module omits the Isolado column in Groups table.
	noIsoMod := mod
	noIsoMod.IsolatedGroups = nil
	noIsoDoc, err := Build(noIsoMod, cfg, cat)
	if err != nil {
		t.Fatalf("Build(noIso): %v", err)
	}
	noIsoMD := RenderMarkdown(noIsoDoc)
	if strings.Contains(noIsoMD, "| Grupo | Isolado |") {
		t.Fatalf("expected Isolado column omitted when no group is isolated:\n%s", noIsoMD)
	}

	// formatEnableText helper edge cases & RenderMarkdownFiles with "." path & MkdirAll error.
	if formatEnableText("") != "-" {
		t.Fatal("expected '-' for empty enable text")
	}
	if formatEnableText("Já com `codigo`") != "Já com `codigo`" {
		t.Fatal("expected existing backticks preserved")
	}
	if files := RenderMarkdownFiles(doc, 10, "."); len(files) < 2 {
		t.Fatal("expected split files even for '.' path")
	}
	blockDir := t.TempDir()
	_ = os.WriteFile(filepath.Join(blockDir, "tools"), []byte("blocker"), 0o600)
	if err = WriteFiles(mod, splitCfg, ptPath, filepath.Join(blockDir, "tools.md"), filepath.Join(blockDir, "tools.json")); err == nil {
		t.Fatal("expected MkdirAll error when split directory path is an existing file")
	}
}
