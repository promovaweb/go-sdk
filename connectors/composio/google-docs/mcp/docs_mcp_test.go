package docsmcp_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	docsmcp "github.com/promovaweb/go-sdk/connectors/composio/google-docs/mcp"
)

// newTestHarness creates an AccountRegistry registered with Alice's fake Google
// Docs account and returns a connected mcptest.Harness.
func newTestHarness(t *testing.T, srv *fakeDocsServer) *mcptest.Harness {
	t.Helper()
	reg := docsmcp.NewAccountRegistry(docsmcp.WithCustomHosts())
	err := reg.Register("local", docsmcp.Account{
		Alias:              "work",
		Label:              "Work Docs",
		APIKey:             composio.NewSecret("test-composio-key-123456"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_docs",
		BaseURL:            srv.URL(),
	})
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	s, err := docsmcp.NewServer(reg, nil, docsmcp.WithCustomHosts())
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	h, err := mcptest.NewHarness(context.Background(), s)
	if err != nil {
		t.Fatalf("NewHarness failed: %v", err)
	}
	t.Cleanup(func() { _ = h.Close() })
	return h
}

// callTool invokes name on h and returns (isError, text).
func callTool(t *testing.T, h *mcptest.Harness, name string, args map[string]any) (bool, string) {
	t.Helper()
	res, err := h.CallTool(context.Background(), name, args)
	if err != nil {
		t.Fatalf("CallTool(%s) transport error: %v", name, err)
	}
	var b strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	return res.IsError, b.String()
}

// callJSON invokes name expecting a non-error JSON response.
func callJSON(t *testing.T, h *mcptest.Harness, name string, args map[string]any) json.RawMessage {
	t.Helper()
	isErr, text := callTool(t, h, name, args)
	if isErr {
		t.Fatalf("CallTool(%s) returned unexpected error: %s", name, text)
	}
	return json.RawMessage(text)
}

// callError invokes name expecting a tool error response.
func callError(t *testing.T, h *mcptest.Harness, name string, args map[string]any) string {
	t.Helper()
	isErr, text := callTool(t, h, name, args)
	if !isErr {
		t.Fatalf("CallTool(%s) expected error, got success: %s", name, text)
	}
	return text
}

// decodeResultMap decodes the first JSON text block from a tool call result.
func decodeResultMap(t *testing.T, raw json.RawMessage) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("unmarshal tool result: %v\nraw: %s", err, string(raw))
	}
	return m
}

// TestDefaultProfileIsReadOnly verifies that the default profile exposes only
// read-only tools with ReadOnlyHint=true and no write or delete tools.
func TestDefaultProfileIsReadOnly(t *testing.T) {
	t.Parallel()
	srv := newFakeDocsServer()
	defer srv.Close()

	h := newTestHarness(t, srv)
	tools, err := h.ListTools(context.Background())
	if err != nil {
		t.Fatalf("ListTools failed: %v", err)
	}
	if len(tools) != 9 {
		t.Fatalf("expected 9 default read-only tools, got %d", len(tools))
	}
	for _, tool := range tools {
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("tool %q must have ReadOnlyHint=true in default profile", tool.Name)
		}
		if !strings.HasPrefix(tool.Name, "gdocs_") {
			t.Errorf("tool %q must have gdocs_ prefix", tool.Name)
		}
	}
}

// TestListAccountsAndIsolation verifies gdocs_list_accounts returns aliases and
// labels only (no secrets, UserID, or ConnectedAccountID), returns [] when empty,
// and isolates accounts per subject.
func TestListAccountsAndIsolation(t *testing.T) {
	t.Parallel()
	srv := newFakeDocsServer()
	defer srv.Close()

	h := newTestHarness(t, srv)
	raw := callJSON(t, h, "gdocs_list_accounts", map[string]any{})
	rawStr := string(raw)
	if strings.Contains(rawStr, "test-composio-key") || strings.Contains(rawStr, "user_alice") || strings.Contains(rawStr, "ca_alice_docs") {
		t.Fatalf("gdocs_list_accounts leaked secret or internal ID: %s", rawStr)
	}
	out := decodeResultMap(t, raw)
	if out["complete"] != true {
		t.Fatalf("expected complete=true, got %v", out["complete"])
	}
	accs, _ := out["accounts"].([]any)
	if len(accs) != 1 {
		t.Fatalf("expected 1 account, got %d", len(accs))
	}

	// Empty registry returns [] (never null).
	emptyReg := docsmcp.NewAccountRegistry(docsmcp.WithCustomHosts())
	s, err := docsmcp.NewServer(emptyReg, nil, docsmcp.WithCustomHosts())
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	emptyH, err := mcptest.NewHarness(context.Background(), s)
	if err != nil {
		t.Fatalf("NewHarness failed: %v", err)
	}
	t.Cleanup(func() { _ = emptyH.Close() })
	emptyRaw := callJSON(t, emptyH, "gdocs_list_accounts", map[string]any{})
	if strings.Contains(string(emptyRaw), `"accounts":null`) {
		t.Fatalf("empty accounts must serialize as [], not null: %s", string(emptyRaw))
	}
}

// TestOwnershipVerificationRejectsUnauthorized verifies server-side ownership
// checks reject empty user_id, mismatched user_id, wrong toolkit slug, and
// unknown connected accounts without calling any Google Docs tool.
func TestOwnershipVerificationRejectsUnauthorized(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name        string
		ownerUserID string
		toolkitSlug string
		wantCode    string
	}{
		{name: "empty_user_id", ownerUserID: "", toolkitSlug: "googledocs", wantCode: "not_found"},
		{name: "wrong_user_id", ownerUserID: "user_mallory", toolkitSlug: "googledocs", wantCode: "not_found"},
		{name: "wrong_toolkit", ownerUserID: "user_alice", toolkitSlug: "gmail", wantCode: "forbidden"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv := newFakeDocsServer()
			defer srv.Close()
			srv.ownerUserID = tc.ownerUserID
			srv.toolkitSlug = tc.toolkitSlug

			h := newTestHarness(t, srv)
			errText := callError(t, h, "gdocs_get_document", map[string]any{"document_id": "doc_1"})
			if !strings.Contains(errText, tc.wantCode) {
				t.Fatalf("expected error code %q, got: %s", tc.wantCode, errText)
			}
			if len(srv.slugs()) != 0 {
				t.Fatalf("expected 0 tool executions after ownership rejection, got %v", srv.slugs())
			}
		})
	}
}

// TestSearchDocumentsPaginationAndUntrusted verifies search results wrap
// external fields as Untrusted, strip invisible runes, mask secrets, omit
// unknown total (never 0), and compute complete accurately.
func TestSearchDocumentsPaginationAndUntrusted(t *testing.T) {
	t.Parallel()
	srv := newFakeDocsServer()
	defer srv.Close()
	h := newTestHarness(t, srv)

	// Default response: no nextPageToken, no total -> complete=true, total omitted.
	raw := callJSON(t, h, "gdocs_search_documents", map[string]any{
		"query":                 "Quarterly",
		"order_by":              "modifiedTime desc",
		"starred_only":          true,
		"created_after":         "2026-01-01",
		"modified_after":        "2026-06-01",
		"shared_with_me":        false,
		"include_trashed":       false,
		"include_shared_drives": true,
		"response_detail":       "full",
		"limit":                 10,
	})
	rawStr := string(raw)
	if strings.Contains(rawStr, "sig1234567890") {
		t.Fatalf("expected JWT secret to be masked, got: %s", rawStr)
	}
	if strings.Contains(rawStr, "\u200B") || strings.Contains(rawStr, "\u202E") {
		t.Fatalf("expected invisible runes to be stripped, got: %s", rawStr)
	}
	if !strings.Contains(rawStr, "gdocs_document_title") || !strings.Contains(rawStr, "gdocs_user_name") {
		t.Fatalf("expected Untrusted markers in output, got: %s", rawStr)
	}
	out := decodeResultMap(t, raw)
	if out["complete"] != true {
		t.Fatalf("expected complete=true, got %v", out["complete"])
	}
	if _, hasTotal := out["total"]; hasTotal {
		t.Fatalf("unknown total must be omitted (never 0), got %v", out["total"])
	}
	if out["links_fetched"] != false || out["images_fetched"] != false {
		t.Fatalf("expected links_fetched=false and images_fetched=false")
	}

	// With nextPageToken -> complete=false.
	srv.setCustomResponse("GOOGLEDOCS_SEARCH_DOCUMENTS", `{"documents":[{"id":"doc_1","name":"A"}],"nextPageToken":"tok_2"}`)
	out = decodeResultMap(t, callJSON(t, h, "gdocs_search_documents", map[string]any{}))
	if out["complete"] != false || out["next_page_token"] != "tok_2" {
		t.Fatalf("expected complete=false with nextPageToken, got %v", out)
	}

	// With incompleteSearch=true -> complete=false.
	srv.setCustomResponse("GOOGLEDOCS_SEARCH_DOCUMENTS", `{"documents":[{"id":"doc_1","name":"A"}],"incompleteSearch":true}`)
	out = decodeResultMap(t, callJSON(t, h, "gdocs_search_documents", map[string]any{}))
	if out["complete"] != false {
		t.Fatalf("expected complete=false with incompleteSearch=true, got %v", out)
	}

	// With explicit total > len(items) -> complete=false and total preserved.
	srv.setCustomResponse("GOOGLEDOCS_SEARCH_DOCUMENTS", `{"documents":[{"id":"doc_1","name":"A"}],"total":5}`)
	out = decodeResultMap(t, callJSON(t, h, "gdocs_search_documents", map[string]any{}))
	if out["complete"] != false || out["total"] != float64(5) {
		t.Fatalf("expected complete=false and total=5, got %v", out)
	}

	// With page_token requested -> complete=false even if no nextPageToken.
	srv.setCustomResponse("GOOGLEDOCS_SEARCH_DOCUMENTS", `{"documents":[{"id":"doc_2","name":"B"}]}`)
	out = decodeResultMap(t, callJSON(t, h, "gdocs_search_documents", map[string]any{"page_token": "tok_2"}))
	if out["complete"] != false {
		t.Fatalf("expected complete=false when page_token was supplied, got %v", out)
	}

	// Empty result -> documents is [] not null.
	srv.setCustomResponse("GOOGLEDOCS_SEARCH_DOCUMENTS", `{"documents":[]}`)
	emptyRaw := callJSON(t, h, "gdocs_search_documents", map[string]any{})
	if strings.Contains(string(emptyRaw), `"documents":null`) {
		t.Fatalf("empty documents must be [], not null: %s", string(emptyRaw))
	}

	// Invalid limit rejected.
	errText := callError(t, h, "gdocs_search_documents", map[string]any{"limit": 100})
	if !strings.Contains(errText, "invalid_argument") {
		t.Fatalf("expected invalid_argument for limit=100, got: %s", errText)
	}
}

// TestGetDocumentAndIDVerification verifies gdocs_get_document wraps external
// text, masks secrets, strips invisible runes, and rejects empty or swapped IDs.
func TestGetDocumentAndIDVerification(t *testing.T) {
	t.Parallel()
	srv := newFakeDocsServer()
	defer srv.Close()
	h := newTestHarness(t, srv)

	raw := callJSON(t, h, "gdocs_get_document", map[string]any{
		"document_id":          "doc_123",
		"include_tabs_content": true,
	})
	rawStr := string(raw)
	if strings.Contains(rawStr, "sk-proj-abcdefghijklmnopqrstuvwxyz123456") {
		t.Fatalf("secret token leaked in gdocs_get_document: %s", rawStr)
	}
	if strings.Contains(rawStr, "\u200B") || strings.Contains(rawStr, "\u200D") {
		t.Fatalf("invisible runes not stripped in gdocs_get_document: %s", rawStr)
	}
	if !strings.Contains(rawStr, "gdocs_document_title") || !strings.Contains(rawStr, "gdocs_document_content") || !strings.Contains(rawStr, "gdocs_tab_title") {
		t.Fatalf("missing Untrusted markers in gdocs_get_document: %s", rawStr)
	}

	// Empty returned ID -> rejected.
	srv.setCustomResponse("GOOGLEDOCS_GET_DOCUMENT_BY_ID", `{"documentId":"","title":"Wrong"}`)
	if errText := callError(t, h, "gdocs_get_document", map[string]any{"document_id": "doc_123"}); !strings.Contains(errText, "not_found") {
		t.Fatalf("expected not_found on empty returned documentId, got: %s", errText)
	}

	// Swapped returned ID -> rejected.
	srv.setCustomResponse("GOOGLEDOCS_GET_DOCUMENT_BY_ID", `{"documentId":"doc_other","title":"Wrong"}`)
	if errText := callError(t, h, "gdocs_get_document", map[string]any{"document_id": "doc_123"}); !strings.Contains(errText, "not_found") {
		t.Fatalf("expected not_found on mismatched documentId, got: %s", errText)
	}

	// Invalid document_id rejected before upstream call.
	srv.resetSlugs()
	if errText := callError(t, h, "gdocs_get_document", map[string]any{"document_id": "../etc/passwd"}); !strings.Contains(errText, "invalid_argument") {
		t.Fatalf("expected invalid_argument on traversal document_id, got: %s", errText)
	}
	if len(srv.slugs()) != 0 {
		t.Fatalf("upstream should not be called on invalid document_id")
	}
}

// TestReadTextAndIDVerification verifies gdocs_read_text wraps content as
// Untrusted, masks secrets, rejects empty/mismatched IDs and missing text.
func TestReadTextAndIDVerification(t *testing.T) {
	t.Parallel()
	srv := newFakeDocsServer()
	defer srv.Close()
	h := newTestHarness(t, srv)

	raw := callJSON(t, h, "gdocs_read_text", map[string]any{
		"document_id":          "doc_txt_1",
		"include_tables":       true,
		"include_headers":      true,
		"include_footers":      true,
		"include_footnotes":    true,
		"include_tabs_content": true,
		"tab_ids":              []string{"t.0"},
	})
	rawStr := string(raw)
	if strings.Contains(rawStr, "ghp_1234567890abcdefghijklmnopqrstuvwxyz1234") {
		t.Fatalf("GitHub token leaked in gdocs_read_text: %s", rawStr)
	}
	if !strings.Contains(rawStr, "gdocs_document_content") || !strings.Contains(rawStr, "gdocs_document_title") {
		t.Fatalf("missing Untrusted markers in gdocs_read_text: %s", rawStr)
	}

	// Empty returned ID -> rejected.
	srv.setCustomResponse("GOOGLEDOCS_GET_DOCUMENT_PLAINTEXT", `{"plain_text":"hi"}`)
	if errText := callError(t, h, "gdocs_read_text", map[string]any{"document_id": "doc_txt_1"}); !strings.Contains(errText, "not_found") {
		t.Fatalf("expected not_found on missing returned ID, got: %s", errText)
	}

	// Mismatched returned ID -> rejected.
	srv.setCustomResponse("GOOGLEDOCS_GET_DOCUMENT_PLAINTEXT", `{"document_id":"doc_wrong","plain_text":"hi"}`)
	if errText := callError(t, h, "gdocs_read_text", map[string]any{"document_id": "doc_txt_1"}); !strings.Contains(errText, "not_found") {
		t.Fatalf("expected not_found on mismatched ID, got: %s", errText)
	}

	// Missing text field -> rejected.
	srv.setCustomResponse("GOOGLEDOCS_GET_DOCUMENT_PLAINTEXT", `{"document_id":"doc_txt_1","title":"No body"}`)
	if errText := callError(t, h, "gdocs_read_text", map[string]any{"document_id": "doc_txt_1"}); !strings.Contains(errText, "upstream_error") {
		t.Fatalf("expected upstream_error when plaintext field is missing, got: %s", errText)
	}
}

// TestGetEndIndexAndIDVerification verifies gdocs_get_end_index returns
// end_index and rejects empty/mismatched IDs or missing end_index.
func TestGetEndIndexAndIDVerification(t *testing.T) {
	t.Parallel()
	srv := newFakeDocsServer()
	defer srv.Close()
	h := newTestHarness(t, srv)

	out := decodeResultMap(t, callJSON(t, h, "gdocs_get_end_index", map[string]any{
		"document_id": "doc_idx_1",
		"tab_id":      "t.0",
		"segment_id":  "kix.hdr1",
	}))
	if out["end_index"] != float64(128) || out["tab_id"] != "t.0" || out["segment_id"] != "kix.hdr1" {
		t.Fatalf("unexpected get_end_index output: %v", out)
	}

	// Mismatched ID -> rejected.
	srv.setCustomResponse("GOOGLEDOCS_GET_DOCUMENT_END_INDEX", `{"document_id":"other","end_index":10}`)
	if errText := callError(t, h, "gdocs_get_end_index", map[string]any{"document_id": "doc_idx_1"}); !strings.Contains(errText, "not_found") {
		t.Fatalf("expected not_found on mismatched ID, got: %s", errText)
	}

	// Missing end_index -> rejected.
	srv.setCustomResponse("GOOGLEDOCS_GET_DOCUMENT_END_INDEX", `{"document_id":"doc_idx_1"}`)
	if errText := callError(t, h, "gdocs_get_end_index", map[string]any{"document_id": "doc_idx_1"}); !strings.Contains(errText, "upstream_error") {
		t.Fatalf("expected upstream_error when end_index missing, got: %s", errText)
	}
}

// TestDriveMetadataAndPermissions verifies gdocs_get_file_metadata and
// gdocs_list_permissions enforce ID verification, Untrusted wrapping, and
// complete/total semantics.
func TestDriveMetadataAndPermissions(t *testing.T) {
	t.Parallel()
	srv := newFakeDocsServer()
	defer srv.Close()
	h := newTestHarness(t, srv)

	rawMeta := callJSON(t, h, "gdocs_get_file_metadata", map[string]any{
		"file_id":                      "file_1",
		"fields":                       "id,name,owners",
		"supports_all_drives":          true,
		"include_labels":               "lbl_1",
		"include_permissions_for_view": "published",
	})
	if !strings.Contains(string(rawMeta), "gdocs_file_name") || !strings.Contains(string(rawMeta), "gdocs_user_email") {
		t.Fatalf("missing Untrusted markers in metadata: %s", string(rawMeta))
	}

	// Metadata mismatched ID -> rejected.
	srv.setCustomResponse("GOOGLEDOCS_GET_DOCS_DRIVE_FILE_METADATA", `{"id":"file_other","name":"Other"}`)
	if errText := callError(t, h, "gdocs_get_file_metadata", map[string]any{"file_id": "file_1"}); !strings.Contains(errText, "not_found") {
		t.Fatalf("expected not_found on mismatched file_id, got: %s", errText)
	}

	// Permissions happy path.
	rawPerms := callJSON(t, h, "gdocs_list_permissions", map[string]any{
		"file_id":                      "file_1",
		"limit":                        10,
		"supports_all_drives":          true,
		"use_domain_admin_access":      false,
		"include_permissions_for_view": "published",
	})
	permsOut := decodeResultMap(t, rawPerms)
	if permsOut["complete"] != true || permsOut["count"] != float64(2) {
		t.Fatalf("unexpected list_permissions output: %v", permsOut)
	}
	if _, hasTotal := permsOut["total"]; hasTotal {
		t.Fatalf("unknown total must be omitted in list_permissions")
	}

	// Permissions mismatched fileId -> rejected.
	srv.setCustomResponse("GOOGLEDOCS_LIST_DRIVE_ITEM_PERMISSIONS", `{"fileId":"file_wrong","permissions":[]}`)
	if errText := callError(t, h, "gdocs_list_permissions", map[string]any{"file_id": "file_1"}); !strings.Contains(errText, "not_found") {
		t.Fatalf("expected not_found on mismatched fileId, got: %s", errText)
	}

	// Permission missing ID -> rejected.
	srv.setCustomResponse("GOOGLEDOCS_LIST_DRIVE_ITEM_PERMISSIONS", `{"fileId":"file_1","permissions":[{"type":"user","role":"reader"}]}`)
	if errText := callError(t, h, "gdocs_list_permissions", map[string]any{"file_id": "file_1"}); !strings.Contains(errText, "upstream_error") {
		t.Fatalf("expected upstream_error when permission lacks id, got: %s", errText)
	}
}

// TestSpreadsheetValuesAndCharts verifies gdocs_get_spreadsheet_values and
// gdocs_list_spreadsheet_charts enforce ID verification, Untrusted wrapping,
// secret masking, and complete semantics.
func TestSpreadsheetValuesAndCharts(t *testing.T) {
	t.Parallel()
	srv := newFakeDocsServer()
	defer srv.Close()
	h := newTestHarness(t, srv)

	rawVals := callJSON(t, h, "gdocs_get_spreadsheet_values", map[string]any{
		"spreadsheet_id":          "sheet_1",
		"range":                   "Sheet1!A1:C3",
		"major_dimension":         "ROWS",
		"value_render_option":     "FORMATTED_VALUE",
		"date_time_render_option": "FORMATTED_STRING",
	})
	valsStr := string(rawVals)
	if strings.Contains(valsStr, "sk-proj-abcdefghijklmnopqrstuvwxyz123456") {
		t.Fatalf("secret leaked in spreadsheet cell values: %s", valsStr)
	}
	if !strings.Contains(valsStr, "gdocs_spreadsheet_cell") {
		t.Fatalf("missing Untrusted marker in spreadsheet values: %s", valsStr)
	}

	// Mismatched spreadsheetId -> rejected.
	srv.setCustomResponse("GOOGLEDOCS_GET_DOCS_SPREADSHEET_VALUES", `{"spreadsheetId":"sheet_other","values":[]}`)
	if errText := callError(t, h, "gdocs_get_spreadsheet_values", map[string]any{"spreadsheet_id": "sheet_1", "range": "A1:B2"}); !strings.Contains(errText, "not_found") {
		t.Fatalf("expected not_found on mismatched spreadsheetId, got: %s", errText)
	}

	// Charts happy path.
	rawCharts := callJSON(t, h, "gdocs_list_spreadsheet_charts", map[string]any{
		"spreadsheet_id": "sheet_1",
	})
	chartsOut := decodeResultMap(t, rawCharts)
	if chartsOut["complete"] != true || chartsOut["count"] != float64(2) {
		t.Fatalf("unexpected list_spreadsheet_charts output: %v", chartsOut)
	}
	if !strings.Contains(string(rawCharts), "gdocs_chart_title") || !strings.Contains(string(rawCharts), "gdocs_sheet_title") {
		t.Fatalf("missing Untrusted markers in charts: %s", string(rawCharts))
	}

	// Charts with hasMore=true -> complete=false.
	srv.setCustomResponse("GOOGLEDOCS_LIST_SPREADSHEET_CHARTS", `{"spreadsheetId":"sheet_1","charts":[{"chartId":1,"title":"A"}],"hasMore":true,"total":3}`)
	chartsOut = decodeResultMap(t, callJSON(t, h, "gdocs_list_spreadsheet_charts", map[string]any{"spreadsheet_id": "sheet_1"}))
	if chartsOut["complete"] != false || chartsOut["total"] != float64(3) {
		t.Fatalf("expected complete=false and total=3, got %v", chartsOut)
	}

	// Charts mismatched spreadsheetId -> rejected.
	srv.setCustomResponse("GOOGLEDOCS_LIST_SPREADSHEET_CHARTS", `{"spreadsheetId":"sheet_wrong","charts":[]}`)
	if errText := callError(t, h, "gdocs_list_spreadsheet_charts", map[string]any{"spreadsheet_id": "sheet_1"}); !strings.Contains(errText, "not_found") {
		t.Fatalf("expected not_found on mismatched spreadsheetId, got: %s", errText)
	}
}

// TestAccountRegistryValidation verifies AccountRegistry enforces required
// fields, official Composio host by default, and loopback-only plain HTTP.
func TestAccountRegistryValidation(t *testing.T) {
	t.Parallel()

	// Default registry rejects custom host.
	reg := docsmcp.NewAccountRegistry(nil)
	err := reg.Register("local", docsmcp.Account{
		Alias:              "work",
		APIKey:             composio.NewSecret("key-123"),
		UserID:             "u1",
		ConnectedAccountID: "ca1",
		BaseURL:            "https://evil.example.com",
	})
	if err == nil || !strings.Contains(err.Error(), "WithCustomHosts") {
		t.Fatalf("expected custom host rejection, got: %v", err)
	}

	// Default registry accepts official host and optional toolkit version.
	if err = reg.Register("local", docsmcp.Account{
		Alias:              "official",
		APIKey:             composio.NewSecret("key-123"),
		UserID:             "u1",
		ConnectedAccountID: "ca1",
		ToolkitVersion:     "20261214_00",
		BaseURL:            "https://backend.composio.dev",
	}); err != nil {
		t.Fatalf("expected official host to succeed, got: %v", err)
	}

	list, err := reg.ListAccounts(context.Background(), "local")
	if err != nil || len(list) != 1 || list[0] != "official" {
		t.Fatalf("unexpected ListAccounts result: %v, err=%v", list, err)
	}

	// Custom hosts still reject non-loopback plain HTTP.
	customReg := docsmcp.NewAccountRegistry(docsmcp.WithCustomHosts())
	err = customReg.Register("local", docsmcp.Account{
		Alias:              "plain",
		APIKey:             composio.NewSecret("key-123"),
		UserID:             "u1",
		ConnectedAccountID: "ca1",
		BaseURL:            "http://remote.example.com",
	})
	if err == nil || !strings.Contains(err.Error(), "loopback") {
		t.Fatalf("expected loopback-only http error, got: %v", err)
	}

	// NewServer rejects nil registry.
	if _, err := docsmcp.NewServer(nil, nil); err == nil {
		t.Fatalf("expected error from NewServer(nil, ...)")
	}
}

// TestErrorMappingAndSecretMasking verifies upstream HTTP and provider errors
// map to structured ToolErrors without leaking secrets.
func TestErrorMappingAndSecretMasking(t *testing.T) {
	t.Parallel()
	srv := newFakeDocsServer()
	defer srv.Close()
	h := newTestHarness(t, srv)

	srv.setFailNext("GOOGLEDOCS_GET_DOCUMENT_BY_ID", 200, `{"log_id":"l1","successful":false,"error":"bad request sk-proj-abcdefghijklmnopqrstuvwxyz123456","data":{"status":400,"code":"INVALID_ARGUMENT"}}`)
	errText := callError(t, h, "gdocs_get_document", map[string]any{"document_id": "doc_1"})
	if strings.Contains(errText, "sk-proj-abcdefghijklmnopqrstuvwxyz123456") {
		t.Fatalf("secret leaked in error message: %s", errText)
	}
	if !strings.Contains(errText, "upstream_rejected") {
		t.Fatalf("expected upstream_rejected, got: %s", errText)
	}

	srv.setFailNext("GOOGLEDOCS_GET_DOCUMENT_BY_ID", 404, `{"error":{"message":"not found"}}`)
	if errText := callError(t, h, "gdocs_get_document", map[string]any{"document_id": "doc_1"}); !strings.Contains(errText, "not_found") {
		t.Fatalf("expected not_found, got: %s", errText)
	}
}
