package sheetsmcp_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	sheets "github.com/promovaweb/go-sdk/connectors/composio/google-sheets"
	sheetsmcp "github.com/promovaweb/go-sdk/connectors/composio/google-sheets/mcp"
)

// TestOperationCatalogContract verifies by reflection that every exported
// context-taking method on *sheets.Client is classified in OperationCatalog(),
// confirms dangerous or administrative endpoints are excluded with objective
// reasons, and runs mcptest.AssertCatalogContract.
func TestOperationCatalogContract(t *testing.T) {
	t.Parallel()

	ctxType := reflect.TypeOf((*context.Context)(nil)).Elem()
	typ := reflect.TypeOf((*sheets.Client)(nil))
	var discovered []string
	for m := range typ.NumMethod() {
		method := typ.Method(m)
		if !method.IsExported() {
			continue
		}
		if method.Type.NumIn() < 2 || !method.Type.In(1).Implements(ctxType) {
			continue
		}
		discovered = append(discovered, "Client."+method.Name)
	}

	rawCat := sheetsmcp.OperationCatalog()
	excludedByMethod := make(map[string]string)
	entries := make([]mcptest.CatalogEntry, 0, len(rawCat))
	for _, e := range rawCat {
		if e.ExcludedReason != "" {
			excludedByMethod[e.Method] = e.ExcludedReason
			entries = append(entries, mcptest.CatalogEntry{
				Operation:      e.Method,
				ExcludedReason: e.ExcludedReason,
			})
			continue
		}
		entries = append(entries, mcptest.CatalogEntry{
			Operation: e.Method,
			Group:     e.Group,
			Tool:      e.Tool,
		})
	}

	for _, mustExclude := range []string{
		"Client.ExecuteSQL",
		"Client.BatchUpdate",
		"Client.BatchClearValues",
		"Client.ExportDriveFile",
		"Client.ExportSheetAsPDF",
		"Client.MoveSpreadsheetToFolder",
		"Client.ListDriveChanges",
		"Client.FindReplace",
	} {
		if reason := excludedByMethod[mustExclude]; reason == "" {
			t.Fatalf("expected %s to be excluded with an objective reason", mustExclude)
		}
	}

	rec := &mcptest.RequestRecorder{}
	ts := newFakeSheetsServer(rec, nil)
	defer ts.Close()

	reg := sheetsmcp.NewAccountRegistry(sheetsmcp.WithCustomHosts())
	if err := reg.Register("local", sheetsmcp.Account{
		Alias:              "principal",
		Label:              "Planilhas Principal",
		APIKey:             composio.NewSecret("ak_local"),
		UserID:             "user-1",
		ConnectedAccountID: "ca-sheets-1",
		BaseURL:            ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	srv, err := sheetsmcp.NewServer(
		reg,
		[]sdkmcp.Option{
			sdkmcp.AllowWrite(),
			sdkmcp.AllowDelete(),
			sdkmcp.WithAllGroups(),
			sdkmcp.WithGroups("write", "destructive"),
		},
		sheetsmcp.WithDestructive(),
	)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	ctx := context.Background()
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	probes := map[string]mcptest.RouteProbe{
		"Client.SearchSpreadsheets": {Arguments: map[string]any{"query": "vendas"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLESHEETS_SEARCH_SPREADSHEETS"},
		"Client.GetSpreadsheetInfo": {Arguments: map[string]any{"spreadsheet_id": "sheet-123"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLESHEETS_GET_SPREADSHEET_INFO"},
		"Client.GetSheetNames":      {Arguments: map[string]any{"spreadsheet_id": "sheet-123"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLESHEETS_GET_SHEET_NAMES"},
		"Client.GetValues":          {Arguments: map[string]any{"spreadsheet_id": "sheet-123", "range": "Vendas!A1:C5"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLESHEETS_VALUES_GET"},
		"Client.ReadRows":           {Arguments: map[string]any{"spreadsheet_id": "sheet-123", "range": "Vendas!A1:C5"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLESHEETS_VALUES_GET"},
		"Client.LookupRow":          {Arguments: map[string]any{"spreadsheet_id": "sheet-123", "range": "Vendas!A1:C10", "query": "Alice"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLESHEETS_LOOKUP_SPREADSHEET_ROW"},
		"Client.BatchGet":           {Arguments: map[string]any{"spreadsheet_id": "sheet-123", "ranges": []any{"Vendas!A1:B2"}}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLESHEETS_BATCH_GET"},
		"Client.Create":             {Arguments: map[string]any{"title": "Nova Planilha"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLESHEETS_CREATE_GOOGLE_SHEET1", Confirmed: true},
		"Client.AddSheet":           {Arguments: map[string]any{"spreadsheet_id": "sheet-123", "title": "Relatorio"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLESHEETS_ADD_SHEET", Confirmed: true},
		"Client.AppendRows":         {Arguments: map[string]any{"spreadsheet_id": "sheet-123", "range": "Vendas!A:B", "rows": []any{[]any{"1", "Alice"}}}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLESHEETS_SPREADSHEETS_VALUES_APPEND", Confirmed: true},
		"Client.UpdateRange":        {Arguments: map[string]any{"spreadsheet_id": "sheet-123", "range": "Vendas!A2:B2", "values": []any{[]any{"1", "Alice"}}}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLESHEETS_VALUES_UPDATE", Confirmed: true},
		"Client.ClearValues":        {Arguments: map[string]any{"spreadsheet_id": "sheet-123", "range": "Vendas!A2:B2"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLESHEETS_CLEAR_VALUES", Confirmed: true},
		"Client.DeleteSheet":        {Arguments: map[string]any{"spreadsheet_id": "sheet-123", "sheet_id": 1}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLESHEETS_DELETE_SHEET", Confirmed: true},
		"Client.DeleteDimension":    {Arguments: map[string]any{"spreadsheet_id": "sheet-123", "sheet_id": 1, "dimension": "ROWS", "start_index": 1, "end_index": 2}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLESHEETS_DELETE_DIMENSION", Confirmed: true},
	}

	mcptest.AssertCatalogContract(ctx, t, h, mcptest.CatalogConfig{
		Discovered:       discovered,
		Catalog:          entries,
		Probes:           probes,
		ResetRequests:    rec.Reset,
		RecordedRequests: rec.Requests,
	})
}
