package sheetsmcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	sheetsmcp "github.com/promovaweb/go-sdk/connectors/composio/google-sheets/mcp"
)

// newFullTestServer builds a *sdkmcp.Server with write and destructive groups
// enabled alongside a request recorder for testing previews and execution.
func newFullTestServer(t *testing.T, cfg *fakeSheetsConfig) (*sdkmcp.Server, *mcptest.RequestRecorder) {
	t.Helper()
	rec := &mcptest.RequestRecorder{}
	ts := newFakeSheetsServer(rec, cfg)
	t.Cleanup(ts.Close)

	reg := sheetsmcp.NewAccountRegistry(sheetsmcp.WithCustomHosts())
	if err := reg.Register("local", sheetsmcp.Account{
		Alias:              "principal",
		Label:              "Planilhas Teste",
		APIKey:             composio.NewSecret("cmp_test_key"),
		UserID:             "user-1",
		ConnectedAccountID: "ca-sheets-1",
		BaseURL:            ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	srv, err := sheetsmcp.NewServer(reg,
		[]sdkmcp.Option{
			sdkmcp.WithIncludeDefault(),
			sdkmcp.WithGroups("write", "destructive"),
			sdkmcp.AllowWrite(),
			sdkmcp.AllowDelete(),
		},
		sheetsmcp.WithDestructive(),
	)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	return srv, rec
}

// assertSlugNotCalled fails the test if rec recorded a POST to slug.
func assertSlugNotCalled(t *testing.T, rec *mcptest.RequestRecorder, slug string) {
	t.Helper()
	for _, r := range rec.Requests() {
		if r.Method == http.MethodPost && strings.HasSuffix(r.Path, "/"+slug) {
			t.Fatalf("unexpected write executed: %s %s", r.Method, r.Path)
		}
	}
}

// extractConfirmToken extracts confirm_token from a confirmation_required result.
func extractConfirmToken(t *testing.T, text string) string {
	t.Helper()
	var payload struct {
		Status       string `json:"status"`
		ConfirmToken string `json:"confirm_token"`
	}
	if err := json.Unmarshal([]byte(text), &payload); err != nil {
		t.Fatalf("unmarshal confirmation %q: %v", text, err)
	}
	if payload.Status != "confirmation_required" || payload.ConfirmToken == "" {
		t.Fatalf("expected confirmation_required, got: %s", text)
	}
	return payload.ConfirmToken
}

// TestPreviewCoversInputSchema verifies that every write and destructive tool
// renders every InputSchema property into Preview.Summary and updates when mutated.
func TestPreviewCoversInputSchema(t *testing.T) {
	t.Parallel()

	ts := newFakeSheetsServer(nil, nil)
	defer ts.Close()

	reg := sheetsmcp.NewAccountRegistry(sheetsmcp.WithCustomHosts())
	if err := reg.Register("local", sheetsmcp.Account{
		Alias:              "principal",
		APIKey:             composio.NewSecret("cmp_test_key"),
		UserID:             "user-1",
		ConnectedAccountID: "ca-sheets-1",
		BaseURL:            ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	mod := sheetsmcp.Module(reg, sheetsmcp.WithDestructive())
	mcptest.AssertPreviewCoversInputSchema(context.Background(), t, mod, mcptest.PreviewCoverageConfig{
		Variants: map[string][]mcptest.PreviewVariant{
			"create_spreadsheet": {
				{
					Name:    "with-folder-id",
					Account: "principal",
					Arguments: map[string]any{
						"title":              "Vendas 2027",
						"folder_id":          "fld-100",
						"headers":            []string{"Cliente", "Valor"},
						"rows":               [][]any{{"Maria", 150}},
						"value_input_option": "USER_ENTERED",
					},
					AlternateArguments: map[string]any{
						"title":              "Estoque 2027",
						"folder_id":          "fld-200",
						"headers":            []string{"SKU", "Qtd"},
						"rows":               [][]any{{"ItemB", 99}},
						"value_input_option": "RAW",
					},
					Expect: map[string]string{
						"title":              "Vendas 2027",
						"folder_id":          "folder_id=fld-100",
						"headers":            "Cliente, Valor",
						"rows":               `[["Maria",150]]`,
						"value_input_option": "USER_ENTERED",
					},
					SkipProperties: map[string]string{
						"folder_name": "folder_id takes precedence over folder_name; covered by with-folder-name variant",
					},
				},
				{
					Name:    "with-folder-name",
					Account: "principal",
					Arguments: map[string]any{
						"title":              "Relatorio Mensal",
						"folder_name":        "Financeiro",
						"headers":            []string{"Mes"},
						"rows":               [][]any{{"Janeiro"}},
						"value_input_option": "RAW",
					},
					AlternateArguments: map[string]any{
						"title":              "Annual Report",
						"folder_name":        "Diretoria",
						"headers":            []string{"Ano"},
						"rows":               [][]any{{"2027"}},
						"value_input_option": "USER_ENTERED",
					},
					Expect: map[string]string{
						"title":              "Relatorio Mensal",
						"folder_name":        "folder_name=Financeiro",
						"headers":            "Mes",
						"rows":               `[["Janeiro"]]`,
						"value_input_option": "RAW",
					},
					SkipProperties: map[string]string{
						"folder_id": "omitted in folder_name variant; covered by with-folder-id variant",
					},
				},
			},
			"add_sheet": {{
				Name:    "add-tab",
				Account: "principal",
				Arguments: map[string]any{
					"spreadsheet_id": "sheet-123",
					"title":          "Fevereiro",
					"force_unique":   true,
				},
				AlternateArguments: map[string]any{
					"spreadsheet_id": "sheet-456",
					"title":          "Marco",
					"force_unique":   false,
				},
				Expect: map[string]string{
					"spreadsheet_id": "sheet-123",
					"title":          "Fevereiro",
					"force_unique":   "force_unique=true",
				},
			}},
			"append_rows": {{
				Name:    "append-rows",
				Account: "principal",
				Arguments: map[string]any{
					"spreadsheet_id":     "sheet-123",
					"range":              "Resumo!A:C",
					"rows":               [][]any{{"Ana", "Pago"}},
					"value_input_option": "RAW",
				},
				AlternateArguments: map[string]any{
					"spreadsheet_id":     "sheet-456",
					"range":              "Notas!A:B",
					"rows":               [][]any{{"Carlos", "Pendente"}},
					"value_input_option": "USER_ENTERED",
				},
				Expect: map[string]string{
					"spreadsheet_id":     "sheet-123",
					"range":              "Resumo!A:C",
					"rows":               `[["Ana","Pago"]]`,
					"value_input_option": "RAW",
				},
			}},
			"update_range": {{
				Name:    "update-range",
				Account: "principal",
				Arguments: map[string]any{
					"spreadsheet_id":     "sheet-123",
					"range":              "Resumo!A2:B2",
					"values":             [][]any{{"Maria", "Aprovado"}},
					"value_input_option": "USER_ENTERED",
				},
				AlternateArguments: map[string]any{
					"spreadsheet_id":     "sheet-456",
					"range":              "Notas!C3:D3",
					"values":             [][]any{{"Joao", "Cancelado"}},
					"value_input_option": "RAW",
				},
				Expect: map[string]string{
					"spreadsheet_id":     "sheet-123",
					"range":              "Resumo!A2:B2",
					"values":             `[["Maria","Aprovado"]]`,
					"value_input_option": "USER_ENTERED",
				},
			}},
			"clear_values": {{
				Name:    "clear-range",
				Account: "principal",
				Arguments: map[string]any{
					"spreadsheet_id": "sheet-123",
					"range":          "Resumo!A2:C3",
				},
				AlternateArguments: map[string]any{
					"spreadsheet_id": "sheet-456",
					"range":          "Notas!B1:B5",
				},
				Expect: map[string]string{
					"spreadsheet_id": "sheet-123",
					"range":          "Resumo!A2:C3",
				},
			}},
			"delete_sheet": {{
				Name:    "delete-tab",
				Account: "principal",
				Arguments: map[string]any{
					"spreadsheet_id": "sheet-123",
					"sheet_id":       1,
				},
				AlternateArguments: map[string]any{
					"spreadsheet_id": "sheet-456",
					"sheet_id":       0,
				},
				Expect: map[string]string{
					"spreadsheet_id": "sheet-123",
					"sheet_id":       "sheet_id=1",
				},
			}},
			"delete_dimension": {{
				Name:    "delete-rows",
				Account: "principal",
				Arguments: map[string]any{
					"spreadsheet_id": "sheet-123",
					"sheet_id":       0,
					"dimension":      "ROWS",
					"start_index":    2,
					"end_index":      5,
				},
				AlternateArguments: map[string]any{
					"spreadsheet_id": "sheet-456",
					"sheet_id":       1,
					"dimension":      "COLUMNS",
					"start_index":    6,
					"end_index":      9,
				},
				Expect: map[string]string{
					"spreadsheet_id": "sheet-123",
					"sheet_id":       "sheet_id=0",
					"dimension":      "ROWS",
					"start_index":    "index 2",
					"end_index":      "to 5",
				},
			}},
		},
	})
}

// TestRejectsChangedPreviewInWriteAndDestructiveGroups proves that go-sdk-mcp
// v0.3.1 rejects stale confirmation tokens with preview_changed in both the
// write and destructive groups without executing the upstream write.
func TestRejectsChangedPreviewInWriteAndDestructiveGroups(t *testing.T) {
	t.Parallel()

	t.Run("write_update_range_before_values_change", func(t *testing.T) {
		t.Parallel()
		cfg := &fakeSheetsConfig{}
		srv, rec := newFullTestServer(t, cfg)
		mcptest.AssertRejectsChangedPreview(context.Background(), t, srv, mcptest.ChangedPreviewConfig{
			Tool: "sheets_update_range",
			Arguments: map[string]any{
				"account":        "principal",
				"spreadsheet_id": "sheet-123",
				"range":          "Resumo!A2:C2",
				"values":         [][]any{{"1", "Maria Atualizada", "OK"}},
			},
			Mutate: func() {
				cfg.mu.Lock()
				cfg.mutateCellValue = "Maria Alterada Externamente"
				cfg.mu.Unlock()
			},
			VerifyNotExecuted: func() {
				assertSlugNotCalled(t, rec, "GOOGLESHEETS_VALUES_UPDATE")
			},
		})
	})

	t.Run("destructive_clear_values_before_values_change", func(t *testing.T) {
		t.Parallel()
		cfg := &fakeSheetsConfig{}
		srv, rec := newFullTestServer(t, cfg)
		mcptest.AssertRejectsChangedPreview(context.Background(), t, srv, mcptest.ChangedPreviewConfig{
			Tool: "sheets_clear_values",
			Arguments: map[string]any{
				"account":        "principal",
				"spreadsheet_id": "sheet-123",
				"range":          "Resumo!A2:C3",
			},
			Mutate: func() {
				cfg.mu.Lock()
				cfg.mutateCellValue = "Novo Dado Critico"
				cfg.mu.Unlock()
			},
			VerifyNotExecuted: func() {
				assertSlugNotCalled(t, rec, "GOOGLESHEETS_CLEAR_VALUES")
			},
		})
	})

	t.Run("destructive_delete_sheet_title_changes", func(t *testing.T) {
		t.Parallel()
		cfg := &fakeSheetsConfig{}
		srv, rec := newFullTestServer(t, cfg)
		mcptest.AssertRejectsChangedPreview(context.Background(), t, srv, mcptest.ChangedPreviewConfig{
			Tool: "sheets_delete_sheet",
			Arguments: map[string]any{
				"account":        "principal",
				"spreadsheet_id": "sheet-123",
				"sheet_id":       1,
			},
			Mutate: func() {
				cfg.mu.Lock()
				cfg.mutateTitle = "Planilha Renomeada Antes da Confirmacao"
				cfg.mu.Unlock()
			},
			VerifyNotExecuted: func() {
				assertSlugNotCalled(t, rec, "GOOGLESHEETS_DELETE_SHEET")
			},
		})
	})
}

// TestElicitationShowsFullPreviewInWriteAndDestructiveGroups proves that
// go-sdk-mcp v0.3.1 displays the entire untruncated preview inside the
// Elicitation prompt for both write and destructive tools.
func TestElicitationShowsFullPreviewInWriteAndDestructiveGroups(t *testing.T) {
	t.Parallel()

	srv, rec := newFullTestServer(t, nil)
	ctx := context.Background()
	longTail := strings.Repeat("Z", 150)

	mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
		Tool: "sheets_append_rows",
		Arguments: map[string]any{
			"account":        "principal",
			"spreadsheet_id": "sheet-123",
			"range":          "Resumo!A:C",
			"rows":           [][]any{{"Maria", "linha1\n" + longTail}},
		},
		ExpectedSubstrings: []string{
			"sheet-123",
			"Resumo!A:C",
			`linha1\n` + longTail,
		},
		VerifyNotExecuted: func() {
			assertSlugNotCalled(t, rec, "GOOGLESHEETS_SPREADSHEETS_VALUES_APPEND")
		},
	})

	mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
		Tool: "sheets_update_range",
		Arguments: map[string]any{
			"account":        "principal",
			"spreadsheet_id": "sheet-123",
			"range":          "Resumo!A2:C2",
			"values":         [][]any{{"1", "Maria", "novo-" + longTail}},
		},
		ExpectedSubstrings: []string{
			"Before",
			"Maria",
			"After",
			"novo-" + longTail,
		},
		VerifyNotExecuted: func() {
			assertSlugNotCalled(t, rec, "GOOGLESHEETS_VALUES_UPDATE")
		},
	})

	mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
		Tool: "sheets_clear_values",
		Arguments: map[string]any{
			"account":        "principal",
			"spreadsheet_id": "sheet-123",
			"range":          "Resumo!A2:C3",
		},
		ExpectedSubstrings: []string{
			"sheet-123",
			"Resumo!A2:C3",
			"Maria",
			"cleared (empty)",
		},
		VerifyNotExecuted: func() {
			assertSlugNotCalled(t, rec, "GOOGLESHEETS_CLEAR_VALUES")
		},
	})

	mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
		Tool: "sheets_delete_sheet",
		Arguments: map[string]any{
			"account":        "principal",
			"spreadsheet_id": "sheet-123",
			"sheet_id":       1,
		},
		ExpectedSubstrings: []string{
			"Notas",
			"sheet_id=1",
			"100 rows x 26 columns",
			"Sample of A1:Z20 only",
			"Maria",
			"After remaining tabs: Resumo",
		},
		VerifyNotExecuted: func() {
			assertSlugNotCalled(t, rec, "GOOGLESHEETS_DELETE_SHEET")
		},
	})
}

// TestWriteAndDestructiveConfirmedExecutionAndErrorHandling verifies happy-path
// confirmed execution, successful:false rejection, 5xx -> uncertain_outcome,
// and missing response ID -> uncertain_outcome.
func TestWriteAndDestructiveConfirmedExecutionAndErrorHandling(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// Happy-path confirmed execution for all 7 mutating/destructive tools.
	srv, _ := newFullTestServer(t, nil)
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	confirmAndRun := func(tool string, args map[string]any) {
		t.Helper()
		prevRes := callTool(t, h, tool, args)
		tok := extractConfirmToken(t, resultText(prevRes))
		execArgs := make(map[string]any, len(args)+1)
		for k, v := range args {
			execArgs[k] = v
		}
		execArgs["confirm_token"] = tok
		execRes := callTool(t, h, tool, execArgs)
		text := resultText(execRes)
		if execRes.IsError {
			t.Fatalf("%s failed after confirm: %s", tool, text)
		}
	}

	confirmAndRun("sheets_create_spreadsheet", map[string]any{"account": "principal", "title": "Nova", "headers": []string{"A"}})
	confirmAndRun("sheets_add_sheet", map[string]any{"account": "principal", "spreadsheet_id": "sheet-123", "title": "NovaAba"})
	confirmAndRun("sheets_append_rows", map[string]any{"account": "principal", "spreadsheet_id": "sheet-123", "range": "Resumo!A:C", "rows": [][]any{{"1", "Ana", "ok"}}})
	confirmAndRun("sheets_update_range", map[string]any{"account": "principal", "spreadsheet_id": "sheet-123", "range": "Resumo!A2:C2", "values": [][]any{{"1", "Maria", "ok"}}})
	confirmAndRun("sheets_clear_values", map[string]any{"account": "principal", "spreadsheet_id": "sheet-123", "range": "Resumo!A2:C3"})
	confirmAndRun("sheets_delete_sheet", map[string]any{"account": "principal", "spreadsheet_id": "sheet-123", "sheet_id": 1})
	confirmAndRun("sheets_delete_dimension", map[string]any{"account": "principal", "spreadsheet_id": "sheet-123", "sheet_id": 0, "dimension": "ROWS", "start_index": 1, "end_index": 3})

	// successful:false on write returns tool error (never success).
	cfgFail := &fakeSheetsConfig{toolFailure: true, toolFailureSlug: "GOOGLESHEETS_ADD_SHEET"}
	srvFail, _ := newFullTestServer(t, cfgFail)
	hFail, err := mcptest.NewHarness(ctx, srvFail)
	if err != nil {
		t.Fatalf("NewHarness fail: %v", err)
	}
	defer func() { _ = hFail.Close() }()
	tokFail := extractConfirmToken(t, resultText(callTool(t, hFail, "sheets_add_sheet", map[string]any{
		"account": "principal", "spreadsheet_id": "sheet-123", "title": "TabX",
	})))
	assertToolError(t, callTool(t, hFail, "sheets_add_sheet", map[string]any{
		"account": "principal", "spreadsheet_id": "sheet-123", "title": "TabX", "confirm_token": tokFail,
	}), sdkmcp.CodeUpstreamRejected)

	// HTTP 500 on write returns uncertain_outcome.
	cfg500 := &fakeSheetsConfig{failStatus: http.StatusInternalServerError, failToolSlug: "GOOGLESHEETS_VALUES_UPDATE"}
	srv500, _ := newFullTestServer(t, cfg500)
	h500, err := mcptest.NewHarness(ctx, srv500)
	if err != nil {
		t.Fatalf("NewHarness 500: %v", err)
	}
	defer func() { _ = h500.Close() }()
	tok500 := extractConfirmToken(t, resultText(callTool(t, h500, "sheets_update_range", map[string]any{
		"account": "principal", "spreadsheet_id": "sheet-123", "range": "Resumo!A2:C2", "values": [][]any{{"x"}},
	})))
	assertToolError(t, callTool(t, h500, "sheets_update_range", map[string]any{
		"account": "principal", "spreadsheet_id": "sheet-123", "range": "Resumo!A2:C2", "values": [][]any{{"x"}}, "confirm_token": tok500,
	}), sdkmcp.CodeUncertainOutcome)

	// Empty response ID on write returns uncertain_outcome (never treated as success).
	cfgEmpty := &fakeSheetsConfig{emptyWriteResp: true}
	srvEmpty, _ := newFullTestServer(t, cfgEmpty)
	hEmpty, err := mcptest.NewHarness(ctx, srvEmpty)
	if err != nil {
		t.Fatalf("NewHarness empty: %v", err)
	}
	defer func() { _ = hEmpty.Close() }()
	tokEmpty := extractConfirmToken(t, resultText(callTool(t, hEmpty, "sheets_delete_sheet", map[string]any{
		"account": "principal", "spreadsheet_id": "sheet-123", "sheet_id": 1,
	})))
	assertToolError(t, callTool(t, hEmpty, "sheets_delete_sheet", map[string]any{
		"account": "principal", "spreadsheet_id": "sheet-123", "sheet_id": 1, "confirm_token": tokEmpty,
	}), sdkmcp.CodeUncertainOutcome)

	// Invalid arguments are refused in Preview before any confirmation token is issued.
	assertToolError(t, callTool(t, h, "sheets_append_rows", map[string]any{
		"account": "principal", "spreadsheet_id": "sheet-123", "range": "Resumo!A:C", "rows": [][]any{},
	}), sdkmcp.CodeInvalidArguments)
	assertToolError(t, callTool(t, h, "sheets_delete_dimension", map[string]any{
		"account": "principal", "spreadsheet_id": "sheet-123", "sheet_id": 0, "dimension": "ROWS", "start_index": 0, "end_index": 100,
	}), sdkmcp.CodeInvalidArguments)
	assertToolError(t, callTool(t, h, "sheets_delete_sheet", map[string]any{
		"account": "principal", "spreadsheet_id": "sheet-123", "sheet_id": 999,
	}), sdkmcp.CodeNotFound)
}
