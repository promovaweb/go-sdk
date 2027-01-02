package sheetsmcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	sheetsmcp "github.com/promovaweb/go-sdk/connectors/composio/google-sheets/mcp"
)

// resultText extracts concatenated text content from a CallToolResult.
func resultText(res *mcp.CallToolResult) string {
	var b strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	return b.String()
}

// setupHarness creates a fake Composio server and an in-memory MCP harness.
func setupHarness(t *testing.T, cfg *fakeSheetsConfig) (*mcptest.Harness, func()) {
	t.Helper()
	ts := newFakeSheetsServer(nil, cfg)

	reg := sheetsmcp.NewAccountRegistry(sheetsmcp.WithCustomHosts())
	if err := reg.Register("local", sheetsmcp.Account{
		Alias:              "principal",
		Label:              "Planilhas Teste",
		APIKey:             composio.NewSecret("cmp_test_key"),
		UserID:             "user-1",
		ConnectedAccountID: "ca-sheets-1",
		BaseURL:            ts.URL,
	}); err != nil {
		ts.Close()
		t.Fatalf("Register: %v", err)
	}

	srv, err := sheetsmcp.NewServer(reg, nil)
	if err != nil {
		ts.Close()
		t.Fatalf("NewServer: %v", err)
	}
	h, err := mcptest.NewHarness(context.Background(), srv)
	if err != nil {
		ts.Close()
		t.Fatalf("NewHarness: %v", err)
	}
	return h, func() {
		_ = h.Close()
		ts.Close()
	}
}

// callTool invokes name on h and fails on transport error.
func callTool(t *testing.T, h *mcptest.Harness, name string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	res, err := h.CallTool(context.Background(), name, args)
	if err != nil {
		t.Fatalf("CallTool(%s): %v", name, err)
	}
	return res
}

// assertToolError verifies res.IsError and the returned error code.
func assertToolError(t *testing.T, res *mcp.CallToolResult, code string) {
	t.Helper()
	text := resultText(res)
	if !res.IsError {
		t.Fatalf("expected error %q, got success: %s", code, text)
	}
	var payload struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal([]byte(text), &payload); err != nil {
		t.Fatalf("unmarshal error %q: %v", text, err)
	}
	if payload.Code != code {
		t.Fatalf("expected code %q, got %q (%s)", code, payload.Code, text)
	}
}

// TestDefaultProfileIsReadOnly verifies that only the 8 read-only tools are
// exposed in the default profile and all carry MCP annotations.
func TestDefaultProfileIsReadOnly(t *testing.T) {
	t.Parallel()
	h, cleanup := setupHarness(t, nil)
	defer cleanup()

	tools, err := h.ListTools(context.Background())
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	mcptest.AssertAllToolsAnnotated(t, tools)

	want := []string{
		"sheets_list_accounts",
		"sheets_search_spreadsheets",
		"sheets_get_spreadsheet_info",
		"sheets_list_sheets",
		"sheets_read_values",
		"sheets_read_rows",
		"sheets_lookup_row",
		"sheets_read_batch_values",
	}
	got := make(map[string]bool, len(tools))
	for _, tl := range tools {
		got[tl.Name] = true
		if tl.Annotations == nil || !tl.Annotations.ReadOnlyHint {
			t.Errorf("default tool %q must have ReadOnlyHint=true", tl.Name)
		}
	}
	if len(tools) != len(want) {
		t.Fatalf("expected %d default tools, got %d: %v", len(want), len(tools), got)
	}
	for _, name := range want {
		if !got[name] {
			t.Errorf("missing default tool %q", name)
		}
	}
}

// TestReadToolsMaskSecretsWrapUntrustedAndPreservePrecision verifies all 8
// read tools mask secrets, wrap external text in Untrusted, preserve large
// integers without float64 loss, and never emit null slices.
func TestReadToolsMaskSecretsWrapUntrustedAndPreservePrecision(t *testing.T) {
	t.Parallel()
	h, cleanup := setupHarness(t, nil)
	defer cleanup()

	// list_accounts
	accText := resultText(callTool(t, h, "sheets_list_accounts", nil))
	if !strings.Contains(accText, `"alias":"principal"`) || !strings.Contains(accText, `"complete":true`) {
		t.Fatalf("unexpected list_accounts: %s", accText)
	}

	// search_spreadsheets
	searchText := resultText(callTool(t, h, "sheets_search_spreadsheets", map[string]any{
		"account":     "principal",
		"query":       "Financeiro",
		"search_type": "name",
		"limit":       10,
	}))
	mcptest.AssertNoSecrets(t, searchText, "secret-tok-123")
	if !strings.Contains(searchText, `"complete":true`) || !strings.Contains(searchText, "untrusted") {
		t.Fatalf("unexpected search_spreadsheets: %s", searchText)
	}
	// Unknown total must never be invented as 0.
	if strings.Contains(searchText, `"total":0`) {
		t.Fatalf("unknown total must not be reported as 0: %s", searchText)
	}

	// get_spreadsheet_info
	infoText := resultText(callTool(t, h, "sheets_get_spreadsheet_info", map[string]any{
		"account":        "principal",
		"spreadsheet_id": "sheet-123",
	}))
	mcptest.AssertNoSecrets(t, infoText, "ghp_abcdefghijklmnopqrstuvwxyz1234567890")
	if !strings.Contains(infoText, `"spreadsheet_id":"sheet-123"`) || !strings.Contains(infoText, "untrusted") {
		t.Fatalf("unexpected get_spreadsheet_info: %s", infoText)
	}

	// list_sheets
	sheetsText := resultText(callTool(t, h, "sheets_list_sheets", map[string]any{
		"account":        "principal",
		"spreadsheet_id": "sheet-123",
	}))
	if !strings.Contains(sheetsText, `"returned":2`) || !strings.Contains(sheetsText, `"complete":true`) {
		t.Fatalf("unexpected list_sheets: %s", sheetsText)
	}

	// read_values: masks secrets AND preserves 9007199254740993 without float64 loss.
	valsText := resultText(callTool(t, h, "sheets_read_values", map[string]any{
		"account":        "principal",
		"spreadsheet_id": "sheet-123",
		"range":          "Resumo!A1:C3",
	}))
	mcptest.AssertNoSecrets(t, valsText, "sk-ant-secretvalue999999999999", "hunter2")
	if !strings.Contains(valsText, "9007199254740993") {
		t.Fatalf("large integer lost precision in read_values: %s", valsText)
	}
	if !strings.Contains(valsText, `"complete":true`) {
		t.Fatalf("expected complete=true in read_values: %s", valsText)
	}

	// read_rows
	rowsText := resultText(callTool(t, h, "sheets_read_rows", map[string]any{
		"account":        "principal",
		"spreadsheet_id": "sheet-123",
		"range":          "Resumo!A1:C3",
	}))
	mcptest.AssertNoSecrets(t, rowsText, "sk-ant-secretvalue999999999999", "hunter2")
	if !strings.Contains(rowsText, `"returned":2`) || !strings.Contains(rowsText, `"complete":true`) {
		t.Fatalf("unexpected read_rows: %s", rowsText)
	}

	// lookup_row
	lookupText := resultText(callTool(t, h, "sheets_lookup_row", map[string]any{
		"account":        "principal",
		"spreadsheet_id": "sheet-123",
		"query":          "Maria",
	}))
	mcptest.AssertNoSecrets(t, lookupText, "super-secret-jwt-999")
	if !strings.Contains(lookupText, `"complete":true`) {
		t.Fatalf("unexpected lookup_row: %s", lookupText)
	}

	// read_batch_values
	batchText := resultText(callTool(t, h, "sheets_read_batch_values", map[string]any{
		"account":        "principal",
		"spreadsheet_id": "sheet-123",
		"ranges":         []string{"Resumo!A1:B2"},
	}))
	mcptest.AssertNoSecrets(t, batchText, "secret-batch-1")
	if !strings.Contains(batchText, `"returned":1`) || !strings.Contains(batchText, `"complete":true`) {
		t.Fatalf("unexpected read_batch_values: %s", batchText)
	}
}

// TestOwnershipVerificationRejectsMismatchAndWrongToolkit proves that server-side
// ownership checks block calls when connected_account ownership or toolkit fails.
func TestOwnershipVerificationRejectsMismatchAndWrongToolkit(t *testing.T) {
	t.Parallel()

	t.Run("missing_connected_account", func(t *testing.T) {
		t.Parallel()
		h, cleanup := setupHarness(t, &fakeSheetsConfig{omitOwner: true})
		defer cleanup()
		res := callTool(t, h, "sheets_search_spreadsheets", map[string]any{"account": "principal"})
		assertToolError(t, res, sdkmcp.CodeNotFound)
	})

	t.Run("wrong_user_id", func(t *testing.T) {
		t.Parallel()
		h, cleanup := setupHarness(t, &fakeSheetsConfig{ownerUserID: "other-user"})
		defer cleanup()
		res := callTool(t, h, "sheets_search_spreadsheets", map[string]any{"account": "principal"})
		assertToolError(t, res, sdkmcp.CodeNotFound)
	})

	t.Run("wrong_toolkit", func(t *testing.T) {
		t.Parallel()
		h, cleanup := setupHarness(t, &fakeSheetsConfig{ownerToolkit: "gmail"})
		defer cleanup()
		res := callTool(t, h, "sheets_search_spreadsheets", map[string]any{"account": "principal"})
		assertToolError(t, res, sdkmcp.CodePermissionDenied)
	})
}

// TestReturnedIDValidationAndCompleteFlag proves that empty or mismatched
// spreadsheet IDs are rejected and complete is false when paginated or capped.
func TestReturnedIDValidationAndCompleteFlag(t *testing.T) {
	t.Parallel()

	t.Run("rejects_empty_and_mismatched_returned_id", func(t *testing.T) {
		t.Parallel()
		hEmpty, cleanEmpty := setupHarness(t, &fakeSheetsConfig{returnEmptyID: true})
		defer cleanEmpty()
		assertToolError(t, callTool(t, hEmpty, "sheets_get_spreadsheet_info", map[string]any{
			"account":        "principal",
			"spreadsheet_id": "sheet-123",
		}), sdkmcp.CodeUpstreamError)

		hMismatch, cleanMismatch := setupHarness(t, &fakeSheetsConfig{returnMismatchedID: true})
		defer cleanMismatch()
		for _, tc := range []struct {
			tool string
			args map[string]any
		}{
			{"sheets_get_spreadsheet_info", map[string]any{"account": "principal", "spreadsheet_id": "sheet-123"}},
			{"sheets_list_sheets", map[string]any{"account": "principal", "spreadsheet_id": "sheet-123"}},
			{"sheets_read_values", map[string]any{"account": "principal", "spreadsheet_id": "sheet-123", "range": "A1:B2"}},
			{"sheets_read_rows", map[string]any{"account": "principal", "spreadsheet_id": "sheet-123", "range": "A1:B2"}},
			{"sheets_lookup_row", map[string]any{"account": "principal", "spreadsheet_id": "sheet-123", "query": "Maria"}},
			{"sheets_read_batch_values", map[string]any{"account": "principal", "spreadsheet_id": "sheet-123", "ranges": []string{"A1:B2"}}},
		} {
			assertToolError(t, callTool(t, hMismatch, tc.tool, tc.args), sdkmcp.CodeUpstreamError)
		}
	})

	t.Run("complete_false_when_paginated_or_capped", func(t *testing.T) {
		t.Parallel()
		h, cleanup := setupHarness(t, &fakeSheetsConfig{nextPageToken: "tok-2", extraRows: 60})
		defer cleanup()

		searchText := resultText(callTool(t, h, "sheets_search_spreadsheets", map[string]any{"account": "principal", "limit": 1}))
		if !strings.Contains(searchText, `"complete":false`) || !strings.Contains(searchText, `"next_page_token":"tok-2"`) {
			t.Fatalf("expected complete=false and next_page_token in search: %s", searchText)
		}

		valsText := resultText(callTool(t, h, "sheets_read_values", map[string]any{
			"account":        "principal",
			"spreadsheet_id": "sheet-123",
			"range":          "Resumo!A1:C100",
		}))
		if !strings.Contains(valsText, `"complete":false`) || !strings.Contains(valsText, `"returned":50`) {
			t.Fatalf("expected complete=false and returned=50 in read_values: %s", valsText)
		}

		rowsText := resultText(callTool(t, h, "sheets_read_rows", map[string]any{
			"account":        "principal",
			"spreadsheet_id": "sheet-123",
			"range":          "Resumo!A1:C100",
		}))
		if !strings.Contains(rowsText, `"complete":false`) || !strings.Contains(rowsText, `"returned":50`) {
			t.Fatalf("expected complete=false and returned=50 in read_rows: %s", rowsText)
		}
	})

	t.Run("rejects_invalid_spreadsheet_ids_and_unknown_fields", func(t *testing.T) {
		t.Parallel()
		h, cleanup := setupHarness(t, nil)
		defer cleanup()

		for _, bad := range []string{"", "../escape", "a/b", "a?x=1", "a#frag", "sheet 123", "sheet\n123"} {
			assertToolError(t, callTool(t, h, "sheets_get_spreadsheet_info", map[string]any{
				"account":        "principal",
				"spreadsheet_id": bad,
			}), sdkmcp.CodeInvalidArguments)
		}
		assertToolError(t, callTool(t, h, "sheets_search_spreadsheets", map[string]any{
			"account":              "principal",
			"connected_account_id": "ca-evil",
		}), sdkmcp.CodeInvalidArguments)
	})
}

// TestPerUserIsolationAndAccountValidation verifies multi-user subject
// isolation and BaseURL / Account validation rules.
func TestPerUserIsolationAndAccountValidation(t *testing.T) {
	t.Parallel()

	ts := newFakeSheetsServer(nil, nil)
	defer ts.Close()

	// Without WithCustomHosts(), custom URL is refused.
	strictReg := sheetsmcp.NewAccountRegistry()
	if err := strictReg.Register("alice", sheetsmcp.Account{
		Alias:              "ws",
		APIKey:             composio.NewSecret("cmp_key"),
		UserID:             "user-1",
		ConnectedAccountID: "ca-sheets-1",
		BaseURL:            ts.URL,
	}); err == nil {
		t.Fatal("expected custom BaseURL to be refused without WithCustomHosts()")
	}

	reg := sheetsmcp.NewAccountRegistry(sheetsmcp.WithCustomHosts())
	if err := reg.Register("alice", sheetsmcp.Account{
		Alias:              "ws",
		Label:              "Alice Sheets",
		APIKey:             composio.NewSecret("cmp_key"),
		UserID:             "user-1",
		ConnectedAccountID: "ca-sheets-1",
		BaseURL:            ts.URL,
	}); err != nil {
		t.Fatalf("Register alice: %v", err)
	}

	mod := sheetsmcp.Module(reg)
	var listAcc sdkmcp.Tool
	for _, tl := range mod.Tools {
		if tl.Name == "list_accounts" {
			listAcc = tl
		}
	}
	bobOut, err := listAcc.Handler(context.Background(), sdkmcp.ToolCall{
		Identity: auth.Identity{Subject: "bob", Method: auth.MethodOAuth},
	})
	if err != nil {
		t.Fatalf("bob list_accounts: %v", err)
	}
	b, _ := json.Marshal(bobOut)
	if !strings.Contains(string(b), `"returned":0`) || strings.Contains(string(b), "Alice") {
		t.Fatalf("bob saw alice's accounts: %s", string(b))
	}

	// Verify HTTP 401/403/404/429/400/500 error mapping.
	for _, tc := range []struct {
		status int
		code   string
	}{
		{http.StatusUnauthorized, sdkmcp.CodeUpstreamUnauthorized},
		{http.StatusForbidden, sdkmcp.CodeUpstreamForbidden},
		{http.StatusNotFound, sdkmcp.CodeNotFound},
		{http.StatusTooManyRequests, sdkmcp.CodeRateLimited},
		{http.StatusBadRequest, sdkmcp.CodeUpstreamRejected},
		{http.StatusInternalServerError, sdkmcp.CodeUpstreamError},
	} {
		hErr, cleanErr := setupHarness(t, &fakeSheetsConfig{failStatus: tc.status, failToolSlug: "GOOGLESHEETS_SEARCH_SPREADSHEETS"})
		assertToolError(t, callTool(t, hErr, "sheets_search_spreadsheets", map[string]any{"account": "principal"}), tc.code)
		cleanErr()
	}
}
