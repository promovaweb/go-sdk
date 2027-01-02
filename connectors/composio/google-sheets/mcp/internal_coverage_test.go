package sheetsmcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/accounts"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	sheets "github.com/promovaweb/go-sdk/connectors/composio/google-sheets"
)

// findTool returns the named tool from mod or fails the test.
func findTool(t *testing.T, mod sdkmcp.Module, name string) sdkmcp.Tool {
	t.Helper()
	for _, tl := range mod.Tools {
		if tl.Name == name {
			return tl
		}
	}
	t.Fatalf("tool %q not found", name)
	return sdkmcp.Tool{}
}

// TestInternalAccountsAndOptions covers validateComposioBaseURL,
// buildBoundClientWith, ListAccounts, WithClock, Module, and NewServer errors.
func TestInternalAccountsAndOptions(t *testing.T) {
	t.Parallel()

	// validateComposioBaseURL branches.
	if err := validateComposioBaseURL("", false); err != nil {
		t.Fatalf("empty base URL: %v", err)
	}
	if err := validateComposioBaseURL("https://backend.composio.dev", false); err != nil {
		t.Fatalf("official base URL: %v", err)
	}
	for _, bad := range []struct {
		url    string
		custom bool
	}{
		{"://bad", false},
		{"https://user:pass@backend.composio.dev", false},
		{"ftp://backend.composio.dev", false},
		{"http://example.com", true},
		{"https://custom.example.com", false},
	} {
		if err := validateComposioBaseURL(bad.url, bad.custom); err == nil {
			t.Fatalf("expected error for validateComposioBaseURL(%q, %v)", bad.url, bad.custom)
		}
	}
	if err := validateComposioBaseURL("https://custom.example.com", true); err != nil {
		t.Fatalf("custom https with WithCustomHosts: %v", err)
	}
	if err := validateComposioBaseURL("http://127.0.0.1:8080", true); err != nil {
		t.Fatalf("loopback http with WithCustomHosts: %v", err)
	}

	// buildBoundClientWith error and option branches.
	if _, err := buildBoundClientWith(accounts.Entry[accountConfig]{}, composio.NewClient, sheets.NewClient); err == nil {
		t.Fatal("expected missing APIKey error")
	}
	if _, err := buildBoundClientWith(accounts.Entry[accountConfig]{Config: accountConfig{
		APIKey: composio.NewSecret("k"),
	}}, composio.NewClient, sheets.NewClient); err == nil {
		t.Fatal("expected missing UserID error")
	}
	if _, err := buildBoundClientWith(accounts.Entry[accountConfig]{Config: accountConfig{
		APIKey: composio.NewSecret("k"),
		UserID: "u1",
	}}, composio.NewClient, sheets.NewClient); err == nil {
		t.Fatal("expected missing ConnectedAccountID error")
	}
	if _, err := buildBoundClientWith(accounts.Entry[accountConfig]{Config: accountConfig{
		APIKey:             composio.NewSecret("k"),
		UserID:             "u1",
		ConnectedAccountID: "ca1",
		BaseURL:            "https://evil.example.com",
	}}, composio.NewClient, sheets.NewClient); err == nil {
		t.Fatal("expected custom base URL error")
	}
	if _, err := buildBoundClientWith(accounts.Entry[accountConfig]{Config: accountConfig{
		APIKey:             composio.NewSecret("k"),
		UserID:             "u1",
		ConnectedAccountID: "ca1",
		HTTPClient:         &http.Client{},
		ToolkitVersion:     "20260101_00",
	}}, func(...composio.Option) (*composio.Client, error) {
		return nil, errors.New("composio fail")
	}, sheets.NewClient); err == nil {
		t.Fatal("expected composio constructor error")
	}
	if _, err := buildBoundClientWith(accounts.Entry[accountConfig]{Config: accountConfig{
		APIKey:             composio.NewSecret("k"),
		UserID:             "u1",
		ConnectedAccountID: "ca1",
		ToolkitVersion:     "20260101_00",
	}}, composio.NewClient, func(*composio.Client, ...sheets.Option) (*sheets.Client, error) {
		return nil, errors.New("sheets fail")
	}); err == nil {
		t.Fatal("expected sheets constructor error")
	}

	// AccountRegistry.ListAccounts, WithClock, Module, NewServer(nil).
	reg := NewAccountRegistry(WithCustomHosts())
	if err := reg.Register("u1", Account{
		Alias:              "ws",
		Label:              "Work",
		APIKey:             composio.NewSecret("k"),
		UserID:             "u1",
		ConnectedAccountID: "ca1",
		HTTPClient:         &http.Client{},
		ToolkitVersion:     "20260101_00",
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	names, err := reg.ListAccounts(context.Background(), "u1")
	if err != nil || len(names) != 1 || names[0] != "ws" {
		t.Fatalf("ListAccounts = %v, %v", names, err)
	}
	fixed := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	mod := Module(reg, WithClock(func() time.Time { return fixed }), WithClock(nil), nil)
	if mod.Name != "sheets" {
		t.Fatalf("unexpected module name %q", mod.Name)
	}
	if _, err := NewServer(nil, nil); err == nil {
		t.Fatal("expected error for nil registry")
	}
}

// TestInternalSecurityAndErrorBranches covers decodeCallArgs, decodeToolData,
// resolveAccount, mapReadError, extractSlice, extractMatrix, and tool error paths.
func TestInternalSecurityAndErrorBranches(t *testing.T) {
	t.Parallel()

	// decodeCallArgs branches.
	var dst struct{ A string }
	if err := decodeCallArgs(sdkmcp.ToolCall{}, &dst); err != nil {
		t.Fatalf("empty call decode: %v", err)
	}
	if err := decodeCallArgs(sdkmcp.ToolCall{Arguments: map[string]any{"x": make(chan int)}}, &dst); err == nil {
		t.Fatal("expected marshal error")
	}
	if err := decodeCallArgs(sdkmcp.ToolCall{Arguments: map[string]any{"unknown": 1}}, &dst); err == nil {
		t.Fatal("expected unknown field error")
	}

	// decodeToolData branches.
	if m, err := decodeToolData(nil); err != nil || len(m) != 0 {
		t.Fatalf("nil decodeToolData = %v, %v", m, err)
	}
	if m, err := decodeToolData(json.RawMessage("null")); err != nil || len(m) != 0 {
		t.Fatalf("null decodeToolData = %v, %v", m, err)
	}
	if _, err := decodeToolData(json.RawMessage(`["not-an-object"]`)); err == nil {
		t.Fatal("expected non-object decodeToolData error")
	}

	// extractSlice and extractMatrix empty branches.
	if extractSlice(map[string]any{}, "missing") != nil {
		t.Fatal("expected nil slice")
	}
	if len(extractMatrix(map[string]any{}, "missing")) != 0 {
		t.Fatal("expected empty matrix")
	}

	// mapReadError branches.
	if mapReadError(nil) != nil {
		t.Fatal("expected nil for nil error")
	}
	for _, err := range []error{
		sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "already tool error", ""),
		context.DeadlineExceeded,
		&sheets.ProviderError{},
		errors.New("generic"),
	} {
		if mapReadError(err) == nil {
			t.Fatalf("expected mapped error for %v", err)
		}
	}

	// Tool error and edge branches using a tiny customizable fake server.
	var mode string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet {
			if mode == "owner_err" {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"message":"err"}`))
				return
			}
			_, _ = w.Write([]byte(`{"items":[{"id":"ca1","user_id":"u1","toolkit":{"slug":"googlesheets"}}]}`))
			return
		}
		switch mode {
		case "bad_json":
			_, _ = w.Write([]byte(`{"successful":true,"data":["not-object"],"log_id":"l"}`))
		case "upstream_err":
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"message":"boom"}`))
		case "alt_shapes":
			_, _ = w.Write([]byte(`{"successful":true,"data":{"spreadsheetId":"sheet-1","files":["skip-non-map"],"sheets":["skip-non-map",{"title":"DirectTab"}],"sheet_names":[{"title":"ObjTab"}]},"log_id":"l"}`))
		default:
			_, _ = w.Write([]byte(`{"successful":true,"data":{"spreadsheetId":"sheet-1","values":[]},"log_id":"l"}`))
		}
	}))
	defer ts.Close()

	reg := NewAccountRegistry(WithCustomHosts())
	if err := reg.Register("u1", Account{
		Alias:              "ws",
		APIKey:             composio.NewSecret("k"),
		UserID:             "u1",
		ConnectedAccountID: "ca1",
		BaseURL:            ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	mod := Module(reg)
	ctx := context.Background()
	id := auth.Identity{Subject: "u1", Method: auth.MethodEnv}

	// resolveAccount invalid account argument type.
	if _, err := resolveAccount(reg, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"account": 123}}); err == nil {
		t.Fatal("expected resolveAccount string error")
	}

	// verifyConnectedAccountOwnership upstream error.
	mode = "owner_err"
	if _, err := findTool(t, mod, "search_spreadsheets").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"account": "ws"}}); err == nil {
		t.Fatal("expected ownership upstream error")
	}

	// Non-object JSON data from upstream across all tools.
	mode = "bad_json"
	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{"search_spreadsheets", map[string]any{"account": "ws"}},
		{"get_spreadsheet_info", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1"}},
		{"list_sheets", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1"}},
		{"read_values", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "range": "A1:B2"}},
		{"lookup_row", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "query": "x"}},
		{"read_batch_values", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "ranges": []string{"A1:B2"}}},
	} {
		if _, err := findTool(t, mod, tc.name).Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: tc.args}); err == nil {
			t.Fatalf("expected bad_json error for %s", tc.name)
		}
	}
	// read_rows with bad_json data triggers ReadRows error (mapped via mapReadError).
	if _, err := findTool(t, mod, "read_rows").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "range": "A1:B2"}}); err == nil {
		t.Fatal("expected read_rows error for non-object data")
	}

	// Upstream 500 across all tools.
	mode = "upstream_err"
	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{"get_spreadsheet_info", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1"}},
		{"list_sheets", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1"}},
		{"read_values", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "range": "A1:B2"}},
		{"read_rows", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "range": "A1:B2"}},
		{"lookup_row", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "query": "x"}},
		{"read_batch_values", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "ranges": []string{"A1:B2"}}},
	} {
		if _, err := findTool(t, mod, tc.name).Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: tc.args}); err == nil {
			t.Fatalf("expected upstream error for %s", tc.name)
		}
	}

	// Alternate response shapes (non-map entries skipped, map sheet entries).
	mode = "alt_shapes"
	if _, err := findTool(t, mod, "search_spreadsheets").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"account": "ws"}}); err != nil {
		t.Fatalf("alt_shapes search: %v", err)
	}
	if _, err := findTool(t, mod, "get_spreadsheet_info").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"account": "ws", "spreadsheet_id": "sheet-1"}}); err != nil {
		t.Fatalf("alt_shapes info: %v", err)
	}
	if _, err := findTool(t, mod, "list_sheets").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"account": "ws", "spreadsheet_id": "sheet-1"}}); err != nil {
		t.Fatalf("alt_shapes list_sheets: %v", err)
	}

	// Validation error branches across tools.
	mode = ""
	badID := auth.Identity{Subject: "nobody", Method: auth.MethodEnv}
	for _, name := range []string{"get_spreadsheet_info", "list_sheets", "read_values", "read_rows", "lookup_row", "read_batch_values"} {
		tl := findTool(t, mod, name)
		if _, err := tl.Handler(ctx, sdkmcp.ToolCall{Identity: badID}); err == nil {
			t.Fatalf("expected resolve error for %s", name)
		}
		if _, err := tl.Handler(ctx, sdkmcp.ToolCall{Identity: id, RawArguments: []byte("{bad")}); err == nil {
			t.Fatalf("expected decode error for %s", name)
		}
		if _, err := tl.Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"account": "ws", "spreadsheet_id": "bad/id"}}); err == nil {
			t.Fatalf("expected invalid spreadsheet_id error for %s", name)
		}
	}
	if _, err := findTool(t, mod, "search_spreadsheets").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"account": "ws", "limit": 999}}); err == nil {
		t.Fatal("expected limit out of range error")
	}
	if _, err := findTool(t, mod, "search_spreadsheets").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"account": "ws", "search_type": "invalid"}}); err == nil {
		t.Fatal("expected invalid search_type error")
	}
	for _, badArgs := range []map[string]any{
		{"account": "ws", "spreadsheet_id": "sheet-1", "range": ""},
		{"account": "ws", "spreadsheet_id": "sheet-1", "range": "A1:B2", "start_row": 0},
		{"account": "ws", "spreadsheet_id": "sheet-1", "range": "A1:B2", "end_row": 0},
		{"account": "ws", "spreadsheet_id": "sheet-1", "range": "A1:B2", "start_row": 5, "end_row": 2},
	} {
		if _, err := findTool(t, mod, "read_values").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: badArgs}); err == nil {
			t.Fatalf("expected read_values validation error for %v", badArgs)
		}
	}
	if _, err := findTool(t, mod, "read_rows").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "range": ""}}); err == nil {
		t.Fatal("expected read_rows empty range error")
	}
	if _, err := findTool(t, mod, "lookup_row").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "query": ""}}); err == nil {
		t.Fatal("expected lookup_row empty query error")
	}
	if _, err := findTool(t, mod, "read_batch_values").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "ranges": []string{}}}); err == nil {
		t.Fatal("expected read_batch_values empty ranges error")
	}
	if _, err := findTool(t, mod, "read_batch_values").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "ranges": []string{""}}}); err == nil {
		t.Fatal("expected read_batch_values blank range error")
	}
}

// TestInternalWriteDestructiveAndSecurityCoverage covers remaining security,
// helper, write, and destructive error and boundary paths to maintain 100%
// statement coverage.
func TestInternalWriteDestructiveAndSecurityCoverage(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// mapWriteError: every status code and error class.
	if err := mapWriteError(nil, "sheets_read_values"); err != nil {
		t.Fatalf("mapWriteError(nil): %v", err)
	}
	existing := sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "bad", "fix")
	if err := mapWriteError(existing, "sheets_read_values"); !errors.Is(err, existing) {
		t.Fatalf("mapWriteError(ToolError): %v", err)
	}
	for _, errIn := range []error{
		context.Canceled,
		&composio.APIError{StatusCode: http.StatusUnauthorized},
		&composio.APIError{StatusCode: http.StatusForbidden},
		&composio.APIError{StatusCode: http.StatusNotFound},
		&composio.APIError{StatusCode: http.StatusTooManyRequests},
		&composio.APIError{StatusCode: http.StatusBadRequest},
		&composio.APIError{StatusCode: http.StatusBadGateway},
		&composio.ToolExecutionError{Message: "exec fail"},
		&sheets.ProviderError{Message: "provider fail"},
		errors.New("network reset"),
	} {
		if err := mapWriteError(errIn, "sheets_read_values"); err == nil {
			t.Fatalf("expected mapped write error for %T", errIn)
		}
	}

	// formatPreviewMatrix unmarshalable value & validateValueInputOption invalid value.
	if got := formatPreviewMatrix([][]any{{make(chan int)}}); got != "[]" {
		t.Fatalf("formatPreviewMatrix bad value: %q", got)
	}
	if _, err := validateValueInputOption("INVALID"); err == nil {
		t.Fatal("expected validateValueInputOption error")
	}

	// Controlled fake server for fetchVerifiedSpreadsheet, fetchVerifiedRangeValues,
	// defaultTools batch truncation, and write/destructive handler error paths.
	var (
		infoMode   string
		valuesMode string
		writeMode  string
	)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte(`{"items":[{"id":"ca-1","user_id":"user-1","toolkit":{"slug":"googlesheets"}}]}`))
			return
		}
		switch r.URL.Path {
		case "/api/v3.1/tools/execute/GOOGLESHEETS_GET_SPREADSHEET_INFO":
			switch infoMode {
			case "http500":
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error":"boom"}`))
			case "bad_data":
				_, _ = w.Write([]byte(`{"successful":true,"data":"not-an-object"}`))
			case "mismatch":
				_, _ = w.Write([]byte(`{"successful":true,"data":{"spreadsheetId":"other-sheet","clearedRange":"Aba1!A1"}}`))
			case "blank_id":
				_, _ = w.Write([]byte(`{"successful":true,"data":{"spreadsheetId":"   ","title":"Nova"}}`))
			case "mixed_sheets":
				_, _ = w.Write([]byte(`{"successful":true,"data":{"spreadsheetId":"sheet-1","properties":{"title":"Planilha"},"sheets":["not-a-map",{"sheetId":2,"title":"Direto"}]}}`))
			default:
				_, _ = w.Write([]byte(`{"successful":true,"data":{"spreadsheetId":"sheet-1","properties":{"title":"Planilha"},"sheets":[{"properties":{"sheetId":1,"title":"Aba1"}}]}}`))
			}
		case "/api/v3.1/tools/execute/GOOGLESHEETS_VALUES_GET":
			switch valuesMode {
			case "http500":
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error":"boom"}`))
			case "bad_data":
				_, _ = w.Write([]byte(`{"successful":true,"data":"not-an-object"}`))
			case "mismatch":
				_, _ = w.Write([]byte(`{"successful":true,"data":{"spreadsheetId":"other-sheet","values":[["a"]]}}`))
			case "many_rows":
				rows := make([][]any, maxReadRows+5)
				for i := range rows {
					rows[i] = []any{i}
				}
				b, _ := json.Marshal(map[string]any{"successful": true, "data": map[string]any{"spreadsheetId": "sheet-1", "values": rows}})
				_, _ = w.Write(b)
			default:
				_, _ = w.Write([]byte(`{"successful":true,"data":{"spreadsheetId":"sheet-1","values":[["h1"],["v1"]]}}`))
			}
		case "/api/v3.1/tools/execute/GOOGLESHEETS_BATCH_GET":
			rows := make([][]any, maxReadRows+5)
			for i := range rows {
				rows[i] = []any{i}
			}
			b, _ := json.Marshal(map[string]any{
				"successful": true,
				"data": map[string]any{
					"spreadsheetId": "sheet-1",
					"valueRanges":   []any{"not-a-map", map[string]any{"range": "Aba1!A:A", "values": rows}},
				},
			})
			_, _ = w.Write(b)
		default:
			switch writeMode {
			case "http500":
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error":"boom"}`))
			case "bad_data":
				_, _ = w.Write([]byte(`{"successful":true,"data":"not-an-object"}`))
			case "mismatch":
				_, _ = w.Write([]byte(`{"successful":true,"data":{"spreadsheetId":"other-sheet","clearedRange":"Aba1!A1"}}`))
			case "blank_id":
				_, _ = w.Write([]byte(`{"successful":true,"data":{"spreadsheetId":"   ","title":"Nova"}}`))
			default:
				_, _ = w.Write([]byte(`{"successful":true,"data":{"spreadsheetId":"sheet-1"}}`))
			}
		}
	}))
	defer ts.Close()

	reg := NewAccountRegistry(WithCustomHosts())
	if err := reg.Register("u1", Account{
		Alias:              "ws",
		APIKey:             composio.NewSecret("key"),
		UserID:             "user-1",
		ConnectedAccountID: "ca-1",
		BaseURL:            ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	id := auth.Identity{Subject: "u1", Method: auth.MethodEnv}
	badID := auth.Identity{Subject: "nobody", Method: auth.MethodEnv}
	mod := Module(reg, WithDestructive())

	// Cover read_batch_values non-map entry and maxReadRows truncation.
	if _, err := findTool(t, mod, "read_batch_values").Handler(ctx, sdkmcp.ToolCall{
		Identity:  id,
		Arguments: map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "ranges": []string{"Aba1!A:A"}},
	}); err != nil {
		t.Fatalf("read_batch_values truncation: %v", err)
	}

	// Cover search_spreadsheets bad JSON and valid explicit limit.
	if _, err := findTool(t, mod, "search_spreadsheets").Handler(ctx, sdkmcp.ToolCall{
		Identity:     id,
		RawArguments: []byte("{bad"),
	}); err == nil {
		t.Fatal("expected search_spreadsheets decode error")
	}
	if _, err := findTool(t, mod, "search_spreadsheets").Handler(ctx, sdkmcp.ToolCall{
		Identity:  id,
		Arguments: map[string]any{"account": "ws", "limit": 5},
	}); err != nil {
		t.Fatalf("search_spreadsheets valid limit: %v", err)
	}

	// Cover fetchVerifiedSpreadsheet branches.
	acc, err := resolveAccountAndVerify(ctx, reg, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"account": "ws"}})
	if err != nil {
		t.Fatalf("resolveAccountAndVerify: %v", err)
	}
	for _, m := range []string{"http500", "bad_data", "mismatch"} {
		infoMode = m
		if _, fErr := fetchVerifiedSpreadsheet(ctx, acc.Client, "sheet-1"); fErr == nil {
			t.Fatalf("expected fetchVerifiedSpreadsheet error for mode %s", m)
		}
	}
	infoMode = "mixed_sheets"
	sum, err := fetchVerifiedSpreadsheet(ctx, acc.Client, "sheet-1")
	if err != nil || len(sum.sheets) != 1 || sum.sheets[0].id != 2 {
		t.Fatalf("mixed_sheets unexpected result: sum=%+v err=%v", sum, err)
	}
	infoMode = ""

	// Cover fetchVerifiedRangeValues branches.
	for _, m := range []string{"http500", "bad_data", "mismatch"} {
		valuesMode = m
		if _, fErr := fetchVerifiedRangeValues(ctx, acc.Client, "sheet-1", "Aba1!A:A"); fErr == nil {
			t.Fatalf("expected fetchVerifiedRangeValues error for mode %s", m)
		}
	}
	valuesMode = "many_rows"
	gotRows, err := fetchVerifiedRangeValues(ctx, acc.Client, "sheet-1", "Aba1!A:A")
	if err != nil || len(gotRows) != maxReadRows {
		t.Fatalf("many_rows unexpected: len=%d err=%v", len(gotRows), err)
	}
	valuesMode = ""

	// Cover prepare* validation errors across all write and destructive tools.
	tooManyRows := make([][]any, maxWriteRows+1)
	for i := range tooManyRows {
		tooManyRows[i] = []any{"x"}
	}
	for _, name := range []string{"create_spreadsheet", "add_sheet", "append_rows", "update_range", "clear_values", "delete_sheet", "delete_dimension"} {
		tl := findTool(t, mod, name)
		if _, err := tl.Preview(ctx, sdkmcp.ToolCall{Identity: badID}); err == nil {
			t.Fatalf("expected Preview resolve error for %s", name)
		}
		if _, err := tl.Handler(ctx, sdkmcp.ToolCall{Identity: badID}); err == nil {
			t.Fatalf("expected Handler resolve error for %s", name)
		}
		if _, err := tl.Preview(ctx, sdkmcp.ToolCall{Identity: id, RawArguments: []byte("{bad")}); err == nil {
			t.Fatalf("expected decode error for %s", name)
		}
	}

	// Per-tool invalid argument branches.
	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"create_spreadsheet", map[string]any{"account": "ws", "title": ""}},
		{"create_spreadsheet", map[string]any{"account": "ws", "title": "Ok", "rows": tooManyRows}},
		{"create_spreadsheet", map[string]any{"account": "ws", "title": "Ok", "value_input_option": "BAD"}},
		{"add_sheet", map[string]any{"account": "ws", "spreadsheet_id": "bad/id", "title": "Aba"}},
		{"add_sheet", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "title": ""}},
		{"append_rows", map[string]any{"account": "ws", "spreadsheet_id": "bad/id", "range": "Aba1!A:A", "rows": [][]any{{"a"}}}},
		{"append_rows", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "range": "", "rows": [][]any{{"a"}}}},
		{"append_rows", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "range": "Aba1!A:A", "rows": [][]any{{"a"}}, "value_input_option": "BAD"}},
		{"update_range", map[string]any{"account": "ws", "spreadsheet_id": "bad/id", "range": "Aba1!A1", "values": [][]any{{"a"}}}},
		{"update_range", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "range": "", "values": [][]any{{"a"}}}},
		{"update_range", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "range": "Aba1!A1", "values": [][]any{}}},
		{"update_range", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "range": "Aba1!A1", "values": [][]any{{"a"}}, "value_input_option": "BAD"}},
		{"clear_values", map[string]any{"account": "ws", "spreadsheet_id": "bad/id", "range": "Aba1!A1"}},
		{"clear_values", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "range": ""}},
		{"delete_sheet", map[string]any{"account": "ws", "spreadsheet_id": "bad/id", "sheet_id": 1}},
		{"delete_sheet", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "sheet_id": -1}},
		{"delete_dimension", map[string]any{"account": "ws", "spreadsheet_id": "bad/id", "sheet_id": 1, "dimension": "ROWS", "start_index": 0, "end_index": 1}},
		{"delete_dimension", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "sheet_id": -1, "dimension": "ROWS", "start_index": 0, "end_index": 1}},
		{"delete_dimension", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "sheet_id": 1, "dimension": "CELLS", "start_index": 0, "end_index": 1}},
		{"delete_dimension", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "sheet_id": 999, "dimension": "ROWS", "start_index": 0, "end_index": 1}},
	} {
		if _, err := findTool(t, mod, tc.tool).Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: tc.args}); err == nil {
			t.Fatalf("expected validation error for %s with %v", tc.tool, tc.args)
		}
	}

	// Upstream info/values failures during prepare* of write & destructive tools.
	infoMode = "http500"
	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"add_sheet", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "title": "Nova"}},
		{"append_rows", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "range": "Aba1!A:A", "rows": [][]any{{"a"}}}},
		{"update_range", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "range": "Aba1!A1", "values": [][]any{{"a"}}}},
		{"clear_values", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "range": "Aba1!A1"}},
		{"delete_sheet", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "sheet_id": 1}},
		{"delete_dimension", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "sheet_id": 1, "dimension": "ROWS", "start_index": 0, "end_index": 1}},
	} {
		if _, err := findTool(t, mod, tc.tool).Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: tc.args}); err == nil {
			t.Fatalf("expected infoMode error for %s", tc.tool)
		}
	}
	infoMode = ""

	valuesMode = "http500"
	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"update_range", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "range": "Aba1!A1", "values": [][]any{{"a"}}}},
		{"clear_values", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "range": "Aba1!A1"}},
		{"delete_sheet", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "sheet_id": 1}},
	} {
		if _, err := findTool(t, mod, tc.tool).Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: tc.args}); err == nil {
			t.Fatalf("expected valuesMode error for %s", tc.tool)
		}
	}
	valuesMode = ""

	// Handler execution errors (http500, bad_data, mismatch, blank_id) across write & destructive tools.
	for _, wm := range []string{"http500", "bad_data", "mismatch", "blank_id"} {
		writeMode = wm
		for _, tc := range []struct {
			tool string
			args map[string]any
		}{
			{"create_spreadsheet", map[string]any{"account": "ws", "title": "Nova"}},
			{"add_sheet", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "title": "Nova"}},
			{"append_rows", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "range": "Aba1!A:A", "rows": [][]any{{"a"}}}},
			{"update_range", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "range": "Aba1!A1", "values": [][]any{{"a"}}}},
			{"clear_values", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "range": "Aba1!A1"}},
			{"delete_sheet", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "sheet_id": 1}},
			{"delete_dimension", map[string]any{"account": "ws", "spreadsheet_id": "sheet-1", "sheet_id": 1, "dimension": "ROWS", "start_index": 0, "end_index": 1}},
		} {
			_, _ = findTool(t, mod, tc.tool).Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: tc.args})
		}
	}
}
