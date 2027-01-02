package docsmcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/accounts"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	docs "github.com/promovaweb/go-sdk/connectors/composio/google-docs"
)

// TestValidateComposioBaseURLAndBuildBoundClient covers all validation and
// constructor error paths in accounts.go.
func TestValidateComposioBaseURLAndBuildBoundClient(t *testing.T) {
	t.Parallel()

	badURLs := []struct {
		raw   string
		allow bool
	}{
		{raw: "://bad", allow: false},
		{raw: "https://user:pass@backend.composio.dev", allow: false},
		{raw: "ftp://backend.composio.dev", allow: false},
		{raw: "http://backend.composio.dev", allow: false},
		{raw: "http://example.com", allow: true},
	}
	for _, tc := range badURLs {
		if err := validateComposioBaseURL(tc.raw, tc.allow); err == nil {
			t.Errorf("validateComposioBaseURL(%q, %v) expected error", tc.raw, tc.allow)
		}
	}
	if err := validateComposioBaseURL("", false); err != nil {
		t.Errorf("empty URL should be allowed: %v", err)
	}
	if err := validateComposioBaseURL("http://127.0.0.1:8080", true); err != nil {
		t.Errorf("loopback http with allowCustom should be allowed: %v", err)
	}

	// Missing APIKey, UserID, ConnectedAccountID.
	if _, err := buildBoundClient(accounts.Entry[accountConfig]{}); err == nil {
		t.Error("expected missing APIKey error")
	}
	if _, err := buildBoundClient(accounts.Entry[accountConfig]{
		Config: accountConfig{APIKey: composio.NewSecret("k")},
	}); err == nil {
		t.Error("expected missing UserID error")
	}
	if _, err := buildBoundClient(accounts.Entry[accountConfig]{
		Config: accountConfig{APIKey: composio.NewSecret("k"), UserID: "u"},
	}); err == nil {
		t.Error("expected missing ConnectedAccountID error")
	}

	// Constructor failures and custom HTTPClient branch.
	validEntry := accounts.Entry[accountConfig]{
		Config: accountConfig{
			APIKey:             composio.NewSecret("k"),
			UserID:             "u",
			ConnectedAccountID: "ca",
			HTTPClient:         &http.Client{},
			ToolkitVersion:     "20261214_00",
		},
	}
	if _, err := buildBoundClientWith(validEntry, func(...composio.Option) (*composio.Client, error) {
		return nil, errors.New("composio boom")
	}, docs.NewClient); err == nil {
		t.Error("expected composio constructor error")
	}
	if _, err := buildBoundClientWith(validEntry, composio.NewClient, func(*composio.Client, ...docs.Option) (*docs.Client, error) {
		return nil, errors.New("docs boom")
	}); err == nil {
		t.Error("expected docs constructor error")
	}
}

// TestSecurityHelpersAndMapReadError covers every branch in security.go.
func TestSecurityHelpersAndMapReadError(t *testing.T) {
	t.Parallel()

	if maskSecrets("") != "" {
		t.Error("maskSecrets empty should be empty")
	}
	if sanitizeErrorText("") != "" {
		t.Error("sanitizeErrorText empty should be empty")
	}
	longErr := strings.Repeat("a", maxErrorTextLen+20)
	if got := sanitizeErrorText(longErr); !strings.HasSuffix(got, "...") {
		t.Errorf("expected truncated error, got len %d", len(got))
	}

	// validateIdentifier edge cases.
	if _, err := validateIdentifier("document_id", "   "); err == nil {
		t.Error("expected error on blank identifier")
	}
	if _, err := validateIdentifier("document_id", "bad\x01id"); err == nil {
		t.Error("expected error on control char identifier")
	}

	// resolveAccount invalid type.
	reg := NewAccountRegistry(WithCustomHosts())
	badCall := sdkmcp.ToolCall{
		Identity:  auth.Identity{Subject: "local"},
		Arguments: map[string]any{"account": 123},
	}
	if _, err := resolveAccount(reg, badCall); err == nil {
		t.Error("expected error on non-string account")
	}
	if _, err := resolveAccountAndVerify(context.Background(), reg, badCall); err == nil {
		t.Error("expected error from resolveAccountAndVerify on bad account")
	}
	if _, err := resolveBoundedLimit(sdkmcp.ToolCall{Arguments: map[string]any{"limit": "bad"}}); err == nil {
		t.Error("expected error on non-int limit")
	}

	// verifyConnectedAccountOwnership when ConnectedAccounts.List fails.
	errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"message":"unauthorized"}}`))
	}))
	defer errSrv.Close()
	cCli, err := composio.NewClient(composio.WithAPIKey(composio.NewSecret("k")), composio.WithBaseURL(errSrv.URL))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if err := verifyConnectedAccountOwnership(context.Background(), boundClient{
		composio:           cCli,
		userID:             "u",
		connectedAccountID: "ca",
	}); err == nil {
		t.Error("expected error when ConnectedAccounts.List returns 401")
	}

	// mapReadError all branches.
	if mapReadError(nil) != nil {
		t.Error("mapReadError(nil) must return nil")
	}
	existing := sdkmcp.NewToolError("custom", "m", "h")
	if !errors.Is(mapReadError(existing), existing) {
		t.Error("mapReadError should pass through *ToolError")
	}
	for _, errCase := range []error{
		&docs.ProviderError{Status: http.StatusNotFound, Message: "nf"},
		&docs.ProviderError{Status: http.StatusForbidden, Message: "fb"},
		&docs.ProviderError{Status: http.StatusTooManyRequests, Message: "rl"},
		&docs.ProviderError{Status: http.StatusBadGateway, Message: "bg"},
		&docs.ProviderError{Status: http.StatusBadRequest, Code: "BAD", Message: "bad"},
		&composio.ToolExecutionError{Message: "exec failed"},
		&composio.APIError{StatusCode: http.StatusUnauthorized, Message: "unauth"},
		&composio.APIError{StatusCode: http.StatusForbidden, Message: "forb"},
		&composio.APIError{StatusCode: http.StatusNotFound, Message: "nf"},
		&composio.APIError{StatusCode: http.StatusTooManyRequests, Message: "rl"},
		&composio.APIError{StatusCode: http.StatusInternalServerError, Message: "ise"},
		&composio.APIError{StatusCode: http.StatusBadRequest, Code: "BAD", Message: "bad"},
		errors.New("network failure"),
	} {
		if mapped := mapReadError(errCase); mapped == nil {
			t.Errorf("mapReadError(%T) returned nil", errCase)
		}
	}

	// mustSchema panic branch.
	func() {
		defer func() {
			if recover() == nil {
				t.Error("expected panic from mustSchema with unmarshalable value")
			}
		}()
		mustSchema(map[string]any{"bad": make(chan int)})
	}()

	// unwrapToolData, decodeJSONObject, responseObjects, firstJSON* edge cases.
	if unwrapToolData(nil) != nil {
		t.Error("unwrapToolData(nil) must be nil")
	}
	quotedObj := json.RawMessage(`"{\"a\":1}"`)
	if string(unwrapToolData(quotedObj)) != `{"a":1}` {
		t.Errorf("unexpected unwrapToolData(quoted): %s", string(unwrapToolData(quotedObj)))
	}
	if decodeJSONObject(json.RawMessage(`null`)) != nil {
		t.Error("decodeJSONObject(null) must be nil")
	}
	if decodeJSONObject(json.RawMessage(`[1,2]`)) != nil {
		t.Error("decodeJSONObject(array) must be nil")
	}
	if responseObjects(json.RawMessage(`null`)) != nil {
		t.Error("responseObjects(null) must be nil")
	}
	if objs := responseObjects(json.RawMessage(`{"data":{"id":"d1"}}`)); len(objs) != 2 {
		t.Errorf("expected 2 responseObjects, got %d", len(objs))
	}
	if p := firstJSONInt64Ptr([]map[string]json.RawMessage{{"n": json.RawMessage(`null`)}}, "n"); p != nil {
		t.Error("expected nil for null int64")
	}
	if _, ok := firstJSONArray([]map[string]json.RawMessage{{"a": json.RawMessage(`{}`)}}, "a"); ok {
		t.Error("expected false for non-array")
	}

	// extractDocumentBodyText edge cases.
	for _, raw := range []string{
		`null`,
		`{}`,
		`{"content":"bad"}`,
		`{"content":[null,{"paragraph":"bad"},{"paragraph":{"elements":[null,{"textRun":null}]}}]}`,
	} {
		_ = extractDocumentBodyText(json.RawMessage(raw))
	}

	// formatDriveUsers nil element branch.
	users, _ := formatDriveUsers([]json.RawMessage{json.RawMessage(`null`), json.RawMessage(`{}`)})
	if len(users) != 0 {
		t.Errorf("expected 0 users, got %d", len(users))
	}
	// formatSpreadsheetCell null/number.
	if formatSpreadsheetCell(json.RawMessage(`null`)) != "" {
		t.Error("expected empty string for null cell")
	}
}

// TestToolHandlerErrorBranches exercises argument type errors, upstream errors,
// and unrecognized payloads across every default tool handler.
func TestToolHandlerErrorBranches(t *testing.T) {
	t.Parallel()

	var respBody string
	var statusCode int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/api/v3.1/connected_accounts") {
			_, _ = w.Write([]byte(`{"items":[{"id":"ca1","user_id":"u1","status":"ACTIVE","toolkit":{"slug":"googledocs"}}]}`))
			return
		}
		if statusCode != 0 {
			w.WriteHeader(statusCode)
			_, _ = w.Write([]byte(`{"error":{"message":"fail"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":` + respBody + `}`))
	}))
	defer srv.Close()

	reg := NewAccountRegistry(WithCustomHosts())
	if err := reg.Register("local", Account{
		Alias:              "work",
		APIKey:             composio.NewSecret("k"),
		UserID:             "u1",
		ConnectedAccountID: "ca1",
		BaseURL:            srv.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	toolsByName := make(map[string]sdkmcp.Tool)
	for _, tl := range defaultTools(reg) {
		toolsByName[tl.Name] = tl
	}

	call := func(name string, args map[string]any) error {
		_, err := toolsByName[name].Handler(context.Background(), sdkmcp.ToolCall{
			Identity:  auth.Identity{Subject: "local"},
			Arguments: args,
		})
		return err
	}

	// Argument type errors for every tool.
	argErrorCases := []struct {
		tool string
		args map[string]any
	}{
		{"search_documents", map[string]any{"account": 1}},
		{"search_documents", map[string]any{"limit": "bad"}},
		{"search_documents", map[string]any{"query": 1}},
		{"search_documents", map[string]any{"order_by": 1}},
		{"search_documents", map[string]any{"starred_only": "bad"}},
		{"search_documents", map[string]any{"created_after": 1}},
		{"search_documents", map[string]any{"modified_after": 1}},
		{"search_documents", map[string]any{"shared_with_me": "bad"}},
		{"search_documents", map[string]any{"include_trashed": "bad"}},
		{"search_documents", map[string]any{"include_shared_drives": "bad"}},
		{"search_documents", map[string]any{"response_detail": 1}},
		{"search_documents", map[string]any{"page_token": 1}},

		{"get_document", map[string]any{"account": 1}},
		{"get_document", map[string]any{"document_id": 1}},
		{"get_document", map[string]any{"document_id": "d1", "include_tabs_content": "bad"}},

		{"read_text", map[string]any{"account": 1}},
		{"read_text", map[string]any{"document_id": 1}},
		{"read_text", map[string]any{"document_id": "../bad"}},
		{"read_text", map[string]any{"document_id": "d1", "include_tables": "bad"}},
		{"read_text", map[string]any{"document_id": "d1", "include_headers": "bad"}},
		{"read_text", map[string]any{"document_id": "d1", "include_footers": "bad"}},
		{"read_text", map[string]any{"document_id": "d1", "include_footnotes": "bad"}},
		{"read_text", map[string]any{"document_id": "d1", "include_tabs_content": "bad"}},
		{"read_text", map[string]any{"document_id": "d1", "tab_ids": "bad"}},
		{"read_text", map[string]any{"document_id": "d1", "tab_ids": []any{"../bad"}}},

		{"get_end_index", map[string]any{"account": 1}},
		{"get_end_index", map[string]any{"document_id": 1}},
		{"get_end_index", map[string]any{"document_id": "../bad"}},
		{"get_end_index", map[string]any{"document_id": "d1", "tab_id": 1}},
		{"get_end_index", map[string]any{"document_id": "d1", "tab_id": "../bad"}},
		{"get_end_index", map[string]any{"document_id": "d1", "segment_id": 1}},
		{"get_end_index", map[string]any{"document_id": "d1", "segment_id": "../bad"}},

		{"get_file_metadata", map[string]any{"account": 1}},
		{"get_file_metadata", map[string]any{"file_id": 1}},
		{"get_file_metadata", map[string]any{"file_id": "../bad"}},
		{"get_file_metadata", map[string]any{"file_id": "f1", "fields": 1}},
		{"get_file_metadata", map[string]any{"file_id": "f1", "supports_all_drives": "bad"}},
		{"get_file_metadata", map[string]any{"file_id": "f1", "include_labels": 1}},
		{"get_file_metadata", map[string]any{"file_id": "f1", "include_permissions_for_view": 1}},

		{"list_permissions", map[string]any{"account": 1}},
		{"list_permissions", map[string]any{"file_id": 1}},
		{"list_permissions", map[string]any{"file_id": "../bad"}},
		{"list_permissions", map[string]any{"file_id": "f1", "limit": "bad"}},
		{"list_permissions", map[string]any{"file_id": "f1", "page_token": 1}},
		{"list_permissions", map[string]any{"file_id": "f1", "supports_all_drives": "bad"}},
		{"list_permissions", map[string]any{"file_id": "f1", "use_domain_admin_access": "bad"}},
		{"list_permissions", map[string]any{"file_id": "f1", "include_permissions_for_view": 1}},

		{"get_spreadsheet_values", map[string]any{"account": 1}},
		{"get_spreadsheet_values", map[string]any{"spreadsheet_id": 1}},
		{"get_spreadsheet_values", map[string]any{"spreadsheet_id": "../bad"}},
		{"get_spreadsheet_values", map[string]any{"spreadsheet_id": "s1", "range": 1}},
		{"get_spreadsheet_values", map[string]any{"spreadsheet_id": "s1", "range": "  "}},
		{"get_spreadsheet_values", map[string]any{"spreadsheet_id": "s1", "range": "A1", "major_dimension": 1}},
		{"get_spreadsheet_values", map[string]any{"spreadsheet_id": "s1", "range": "A1", "value_render_option": 1}},
		{"get_spreadsheet_values", map[string]any{"spreadsheet_id": "s1", "range": "A1", "date_time_render_option": 1}},

		{"list_spreadsheet_charts", map[string]any{"account": 1}},
		{"list_spreadsheet_charts", map[string]any{"spreadsheet_id": 1}},
		{"list_spreadsheet_charts", map[string]any{"spreadsheet_id": "../bad"}},
	}
	for _, tc := range argErrorCases {
		if err := call(tc.tool, tc.args); err == nil {
			t.Errorf("%s(%v) expected error", tc.tool, tc.args)
		}
	}

	// Upstream HTTP error across all remote tools.
	statusCode = http.StatusInternalServerError
	remoteCalls := []struct {
		tool string
		args map[string]any
	}{
		{"search_documents", map[string]any{}},
		{"get_document", map[string]any{"document_id": "d1"}},
		{"read_text", map[string]any{"document_id": "d1"}},
		{"get_end_index", map[string]any{"document_id": "d1"}},
		{"get_file_metadata", map[string]any{"file_id": "f1"}},
		{"list_permissions", map[string]any{"file_id": "f1"}},
		{"get_spreadsheet_values", map[string]any{"spreadsheet_id": "s1", "range": "A1"}},
		{"list_spreadsheet_charts", map[string]any{"spreadsheet_id": "s1"}},
	}
	for _, tc := range remoteCalls {
		if err := call(tc.tool, tc.args); err == nil {
			t.Errorf("%s expected upstream 500 error", tc.tool)
		}
	}

	// Unrecognized (null) payload across all remote tools.
	statusCode = 0
	respBody = `null`
	for _, tc := range remoteCalls {
		if err := call(tc.tool, tc.args); err == nil {
			t.Errorf("%s expected unrecognized payload error", tc.tool)
		}
	}

	// Array element skips (null entries inside arrays) & list_permissions missing array.
	respBody = `{"documents":[null]}`
	if err := call("search_documents", map[string]any{}); err != nil {
		t.Errorf("search_documents null entry skip failed: %v", err)
	}
	respBody = `{"documentId":"d1","tabs":[null]}`
	if err := call("get_document", map[string]any{"document_id": "d1"}); err != nil {
		t.Errorf("get_document null tab skip failed: %v", err)
	}
	respBody = `{"fileId":"f1","permissions":[null],"total":1}`
	if err := call("list_permissions", map[string]any{"file_id": "f1"}); err != nil {
		t.Errorf("list_permissions null entry skip failed: %v", err)
	}
	respBody = `{"fileId":"f1"}`
	if err := call("list_permissions", map[string]any{"file_id": "f1"}); err == nil {
		t.Error("list_permissions missing permissions array should fail")
	}
	respBody = `{"spreadsheetId":"s1","values":["not_an_array"]}`
	if err := call("get_spreadsheet_values", map[string]any{"spreadsheet_id": "s1", "range": "A1"}); err != nil {
		t.Errorf("get_spreadsheet_values non-array row skip failed: %v", err)
	}
	respBody = `{"spreadsheetId":"s1","charts":[null]}`
	if err := call("list_spreadsheet_charts", map[string]any{"spreadsheet_id": "s1"}); err != nil {
		t.Errorf("list_spreadsheet_charts null entry skip failed: %v", err)
	}
}

// TestWriteOverwriteDeleteInternalCoverage covers all remaining preview,
// handler, argument parser, and write-error branches for 100% coverage.
func TestWriteOverwriteDeleteInternalCoverage(t *testing.T) {
	t.Parallel()

	// mapWriteError all branches.
	if mapWriteError(nil, "gdocs_get_document") != nil {
		t.Error("mapWriteError(nil) must return nil")
	}
	existing := sdkmcp.NewToolError("custom", "m", "h")
	if !errors.Is(mapWriteError(existing, "gdocs_get_document"), existing) {
		t.Error("mapWriteError must pass through *ToolError")
	}
	for _, errCase := range []error{
		composio.ErrWriteResponseUnreadable,
		&docs.ProviderError{Status: http.StatusInternalServerError, Message: "ise"},
		&docs.ProviderError{Status: 0, Message: "zero"},
		&docs.ProviderError{Status: http.StatusBadRequest, Code: "BAD", Message: "bad"},
		&composio.ToolExecutionError{Message: "exec failed"},
		&composio.APIError{StatusCode: http.StatusInternalServerError, Message: "ise"},
		&composio.APIError{StatusCode: http.StatusBadRequest, Code: "BAD", Message: "bad"},
		errors.New("network failure"),
	} {
		if mapWriteError(errCase, "gdocs_get_document") == nil {
			t.Errorf("mapWriteError(%T) returned nil", errCase)
		}
	}

	// Helper edge cases: formatAccountDisplay, formatSharedWarning, formatOwnersPreview,
	// extractSegmentMap, extractChildTabTitles, resolveTabLabelForPreview.
	if got := formatAccountDisplay(resolvedAccount{Alias: "work"}); got == "" {
		t.Error("formatAccountDisplay empty label failed")
	}
	if formatSharedWarning(sharingPrivate) != "" {
		t.Error("formatSharedWarning(sharingPrivate) must be empty")
	}
	if !strings.Contains(formatSharedWarning(sharingUnknown), "UNKNOWN") {
		t.Error("formatSharedWarning(sharingUnknown) must warn about unknown sharing status")
	}
	if !strings.Contains(formatSharedWarning(sharingShared), "shared with other people") {
		t.Error("formatSharedWarning(sharingShared) must warn about collaborators")
	}
	if extractRawContentArray(json.RawMessage(`{"other":1}`)) != nil {
		t.Error("extractRawContentArray without content must return nil")
	}
	if _, err := analyzeReplaceMatches(previewDocContext{DocumentID: "doc_1"}, "x", false, false, []string{"t.missing"}); err == nil {
		t.Error("analyzeReplaceMatches with missing tab_id must fail")
	}
	// fetchDocumentSharingBestEffort with shared=false must return sharingPrivate.
	privSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"l","data":{"id":"doc_priv","shared":false,"owners":[{"displayName":"Bob"}]}}`))
	}))
	defer privSrv.Close()
	regPriv := NewAccountRegistry(WithCustomHosts())
	_ = regPriv.Register("local", Account{
		Alias:              "p",
		APIKey:             composio.NewSecret("k"),
		UserID:             "u",
		ConnectedAccountID: "ca",
		BaseURL:            privSrv.URL,
	})
	privAcc, _ := regPriv.Resolve("local", "p")
	if owners, st := fetchDocumentSharingBestEffort(context.Background(), privAcc.Client.docs, "doc_priv"); st != sharingPrivate || len(owners) != 1 {
		t.Errorf("expected sharingPrivate with 1 owner, got st=%q owners=%v", st, owners)
	}
	// delete_header and delete_footer with empty header/footer text on a specific tab.
	emptySegSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/connected_accounts") {
			_, _ = w.Write([]byte(`{"items":[{"id":"ca_e","user_id":"u_e","toolkit":{"slug":"googledocs"}}]}`))
			return
		}
		if strings.HasSuffix(r.URL.Path, "GOOGLEDOCS_GET_DOCUMENT_BY_ID") {
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"l","data":{"documentId":"doc_e","title":"Empty Segs","tabs":[{"tabProperties":{"tabId":"t.0","title":"Tab 0"},"documentTab":{"headers":{"kix.h0":{"content":[]}},"footers":{"kix.f0":{"content":[]}}}}]}}`))
			return
		}
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"l","data":{"id":"doc_e","shared":false}}`))
	}))
	defer emptySegSrv.Close()
	regE := NewAccountRegistry(WithCustomHosts())
	_ = regE.Register("local", Account{Alias: "w", APIKey: composio.NewSecret("k"), UserID: "u_e", ConnectedAccountID: "ca_e", BaseURL: emptySegSrv.URL})
	for _, tc := range []struct {
		tl   sdkmcp.Tool
		args map[string]any
	}{
		{toolDeleteHeader(regE), map[string]any{"document_id": "doc_e", "header_id": "kix.h0", "tab_id": "t.0"}},
		{toolDeleteFooter(regE), map[string]any{"document_id": "doc_e", "footer_id": "kix.f0", "tab_id": "t.0"}},
	} {
		prev, err := tc.tl.Preview(context.Background(), sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Arguments: tc.args})
		if err != nil || !strings.Contains(prev.Summary, "(empty)") {
			t.Errorf("%s empty segment preview: err=%v summary=%s", tc.tl.Name, err, prev.Summary)
		}
	}
	if formatOwnersPreview(nil) != "(unknown)" {
		t.Error("formatOwnersPreview(nil) must return (unknown)")
	}
	_ = extractSegmentMap([]map[string]json.RawMessage{
		{"other": json.RawMessage(`{}`)},
		{"headers": json.RawMessage(`null`)},
		{"headers": json.RawMessage(`{"h1":null}`)},
	}, "headers")
	_ = extractChildTabTitles(map[string]json.RawMessage{
		"childTabs": json.RawMessage(`[null,{"tabProperties":{"tabId":"c1"}}]`),
	})
	if lbl, err := resolveTabLabelForPreview(previewDocContext{
		DocumentID: "d1",
		Tabs:       []previewTabInfo{{TabID: "t.notitle"}},
	}, "t.notitle"); err != nil || lbl == "" {
		t.Errorf("resolveTabLabelForPreview without title failed: lbl=%q err=%v", lbl, err)
	}

	// Configurable fake server for internal preview/handler branch coverage.
	var mode string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/api/v3.1/connected_accounts") {
			_, _ = w.Write([]byte(`{"items":[{"id":"ca1","user_id":"u1","status":"ACTIVE","toolkit":{"slug":"googledocs"}}]}`))
			return
		}
		slug := strings.TrimPrefix(r.URL.Path, "/api/v3.1/tools/execute/")
		switch mode {
		case "http500":
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":{"message":"fail"}}`))
			return
		case "null_data":
			_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":null}`))
			return
		case "wrong_id":
			_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":{"documentId":"other","id":"other"}}`))
			return
		case "end_idx_missing":
			if slug == "GOOGLEDOCS_GET_DOCUMENT_END_INDEX" {
				_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":{"documentId":"d1"}}`))
				return
			}
		case "end_idx_500":
			if slug == "GOOGLEDOCS_GET_DOCUMENT_END_INDEX" {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error":{"message":"fail"}}`))
				return
			}
		case "end_idx_null":
			if slug == "GOOGLEDOCS_GET_DOCUMENT_END_INDEX" {
				_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":null}`))
				return
			}
		case "end_idx_wrong_id":
			if slug == "GOOGLEDOCS_GET_DOCUMENT_END_INDEX" {
				_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":{"documentId":"wrong","end_index":5}}`))
				return
			}
		case "meta_500":
			if slug == "GOOGLEDOCS_GET_DOCS_DRIVE_FILE_METADATA" {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error":{"message":"fail"}}`))
				return
			}
		case "meta_null":
			if slug == "GOOGLEDOCS_GET_DOCS_DRIVE_FILE_METADATA" {
				_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":null}`))
				return
			}
		case "meta_wrong_id":
			if slug == "GOOGLEDOCS_GET_DOCS_DRIVE_FILE_METADATA" {
				_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":{"id":"wrong"}}`))
				return
			}
		case "meta_no_owners":
			if slug == "GOOGLEDOCS_GET_DOCS_DRIVE_FILE_METADATA" {
				_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":{"id":"d1"}}`))
				return
			}
		case "meta_varied_owners":
			if slug == "GOOGLEDOCS_GET_DOCS_DRIVE_FILE_METADATA" {
				_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":{"id":"d1","owners":[null,{"displayName":"Bob"},{"emailAddress":"carol@example.com"}]}}`))
				return
			}
		case "empty_doc":
			if slug == "GOOGLEDOCS_GET_DOCUMENT_BY_ID" {
				_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":{"documentId":"d1","title":"Empty","headers":{"h1":{}},"footers":{"f1":{}},"tabs":[null,{"tabProperties":{"tabId":"t.0","title":"T0"}}]}}`))
				return
			}
		}
		switch slug {
		case "GOOGLEDOCS_GET_DOCUMENT_BY_ID":
			_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":{"documentId":"d1","title":"Doc","headers":{"h1":{"content":[{"paragraph":{"elements":[{"textRun":{"content":"H"}}]}}]}},"footers":{"f1":{"content":[{"paragraph":{"elements":[{"textRun":{"content":"F"}}]}}]}},"tabs":[{"tabProperties":{"tabId":"t.0","title":"T0"}}]}}`))
		case "GOOGLEDOCS_GET_DOCS_DRIVE_FILE_METADATA":
			_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":{"id":"d1","shared":true,"owners":[{"displayName":"Alice","emailAddress":"alice@example.com"}]}}`))
		case "GOOGLEDOCS_GET_DOCUMENT_END_INDEX":
			_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":{"documentId":"d1","end_index":10}}`))
		default:
			_, _ = w.Write([]byte(`{"log_id":"l","successful":true,"data":{"documentId":"d1","tabId":"t.1"}}`))
		}
	}))
	defer srv.Close()

	reg := NewAccountRegistry(WithCustomHosts())
	if err := reg.Register("local", Account{
		Alias:              "work",
		APIKey:             composio.NewSecret("k"),
		UserID:             "u1",
		ConnectedAccountID: "ca1",
		BaseURL:            srv.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	toolsByName := make(map[string]sdkmcp.Tool)
	for _, tl := range writeTools(reg) {
		toolsByName[tl.Name] = tl
	}
	for _, tl := range overwriteTools(reg) {
		toolsByName[tl.Name] = tl
	}
	for _, tl := range deleteTools(reg) {
		toolsByName[tl.Name] = tl
	}

	callPreview := func(name string, args map[string]any) error {
		_, err := toolsByName[name].Preview(context.Background(), sdkmcp.ToolCall{
			Identity:  auth.Identity{Subject: "local"},
			Arguments: args,
		})
		return err
	}
	callHandler := func(name string, args map[string]any) error {
		_, err := toolsByName[name].Handler(context.Background(), sdkmcp.ToolCall{
			Identity:  auth.Identity{Subject: "local"},
			Arguments: args,
		})
		return err
	}

	// Exercise metadata and empty-doc preview branches.
	for _, m := range []string{"meta_500", "meta_null", "meta_wrong_id", "meta_no_owners", "meta_varied_owners", "empty_doc"} {
		mode = m
		_ = callPreview("copy_document", map[string]any{"document_id": "d1"})
		_ = callPreview("update_document_markdown", map[string]any{"document_id": "d1", "new_markdown_text": "# M"})
		_ = callPreview("delete_content_range", map[string]any{"document_id": "d1", "start_index": 1, "end_index": 2})
		_ = callPreview("delete_tab", map[string]any{"document_id": "d1", "tab_id": "t.0"})
		_ = callPreview("delete_header", map[string]any{"document_id": "d1", "header_id": "h1"})
		_ = callPreview("delete_footer", map[string]any{"document_id": "d1", "footer_id": "f1"})
		_ = callPreview("create_document", map[string]any{"title": "Empty Body"})
	}
	mode = "empty_doc"
	_ = callPreview("create_tab", map[string]any{"document_id": "d1", "title": "NewTab"})

	// Exercise end_index preview error branches on append_text and insert_text.
	for _, m := range []string{"end_idx_missing", "end_idx_500", "end_idx_null", "end_idx_wrong_id"} {
		mode = m
		if err := callPreview("append_text", map[string]any{"document_id": "d1", "text": "x"}); err == nil {
			t.Errorf("append_text preview expected error in mode %s", m)
		}
		if err := callPreview("insert_text", map[string]any{"document_id": "d1", "text": "x", "insertion_index": 1}); err == nil {
			t.Errorf("insert_text preview expected error in mode %s", m)
		}
	}

	// Exercise Preview & Handler argument errors across all 11 mutation tools.
	mode = ""
	badArgCases := []struct {
		tool string
		args map[string]any
	}{
		{"create_document", map[string]any{"account": 1}},
		{"create_document", map[string]any{"title": 1}},
		{"create_document", map[string]any{"title": "  "}},
		{"create_document", map[string]any{"title": "ok", "text": 1}},
		{"create_document", map[string]any{"title": "ok", "is_markdown": "bad"}},

		{"copy_document", map[string]any{"account": 1}},
		{"copy_document", map[string]any{"document_id": 1}},
		{"copy_document", map[string]any{"document_id": "../bad"}},
		{"copy_document", map[string]any{"document_id": "d1", "title": 1}},
		{"copy_document", map[string]any{"document_id": "d1", "title": "a\nb"}},
		{"copy_document", map[string]any{"document_id": "d1", "include_shared_drives": "bad"}},

		{"append_text", map[string]any{"account": 1}},
		{"append_text", map[string]any{"document_id": 1}},
		{"append_text", map[string]any{"document_id": "../bad"}},
		{"append_text", map[string]any{"document_id": "d1", "text": 1}},
		{"append_text", map[string]any{"document_id": "d1", "text": ""}},
		{"append_text", map[string]any{"document_id": "d1", "text": "x", "tab_id": 1}},
		{"append_text", map[string]any{"document_id": "d1", "text": "x", "tab_id": "../bad"}},
		{"append_text", map[string]any{"document_id": "d1", "text": "x", "tab_id": "t.missing"}},
		{"append_text", map[string]any{"document_id": "d1", "text": "x", "segment_id": 1}},
		{"append_text", map[string]any{"document_id": "d1", "text": "x", "segment_id": "../bad"}},

		{"insert_text", map[string]any{"account": 1}},
		{"insert_text", map[string]any{"document_id": "d1", "text": ""}},
		{"insert_text", map[string]any{"document_id": "d1", "text": "x", "insertion_index": "bad"}},
		{"insert_text", map[string]any{"document_id": "d1", "text": "x", "insertion_index": 0}},
		{"insert_text", map[string]any{"document_id": "d1", "text": "x", "insertion_index": 1, "tab_id": "t.missing"}},

		{"replace_all_text", map[string]any{"account": 1}},
		{"replace_all_text", map[string]any{"document_id": 1}},
		{"replace_all_text", map[string]any{"document_id": "../bad"}},
		{"replace_all_text", map[string]any{"document_id": "d1", "find_text": 1}},
		{"replace_all_text", map[string]any{"document_id": "d1", "find_text": " "}},
		{"replace_all_text", map[string]any{"document_id": "d1", "find_text": "a", "replace_text": 1}},
		{"replace_all_text", map[string]any{"document_id": "d1", "find_text": "a", "replace_text": " "}},
		{"replace_all_text", map[string]any{"document_id": "d1", "find_text": "a", "replace_text": "b", "match_case": "bad"}},
		{"replace_all_text", map[string]any{"document_id": "d1", "find_text": "a", "replace_text": "b", "search_by_regex": "bad"}},
		{"replace_all_text", map[string]any{"document_id": "d1", "find_text": "a", "replace_text": "b", "tab_ids": "bad"}},
		{"replace_all_text", map[string]any{"document_id": "d1", "find_text": "a", "replace_text": "b", "tab_ids": []any{"../bad"}}},
		{"replace_all_text", map[string]any{"document_id": "d1", "find_text": "a", "replace_text": "b", "tab_ids": []any{"t.missing"}}},

		{"create_tab", map[string]any{"account": 1}},
		{"create_tab", map[string]any{"document_id": 1}},
		{"create_tab", map[string]any{"document_id": "../bad"}},
		{"create_tab", map[string]any{"document_id": "d1", "title": 1}},
		{"create_tab", map[string]any{"document_id": "d1", "title": ""}},
		{"create_tab", map[string]any{"document_id": "d1", "title": "ok", "index": "bad"}},
		{"create_tab", map[string]any{"document_id": "d1", "title": "ok", "index": -1}},

		{"update_document_markdown", map[string]any{"account": 1}},
		{"update_document_markdown", map[string]any{"document_id": 1}},
		{"update_document_markdown", map[string]any{"document_id": "../bad"}},
		{"update_document_markdown", map[string]any{"document_id": "d1", "new_markdown_text": 1}},
		{"update_document_markdown", map[string]any{"document_id": "d1", "new_markdown_text": " "}},
		{"update_document_markdown", map[string]any{"document_id": "d1", "new_markdown_text": "# x", "tab_id": 1}},
		{"update_document_markdown", map[string]any{"document_id": "d1", "new_markdown_text": "# x", "tab_id": "../bad"}},
		{"update_document_markdown", map[string]any{"document_id": "d1", "new_markdown_text": "# x", "tab_id": "t.missing"}},

		{"delete_content_range", map[string]any{"account": 1}},
		{"delete_content_range", map[string]any{"document_id": 1}},
		{"delete_content_range", map[string]any{"document_id": "../bad"}},
		{"delete_content_range", map[string]any{"document_id": "d1", "start_index": "bad"}},
		{"delete_content_range", map[string]any{"document_id": "d1", "start_index": 1, "end_index": "bad"}},
		{"delete_content_range", map[string]any{"document_id": "d1", "start_index": 0, "end_index": 2}},
		{"delete_content_range", map[string]any{"document_id": "d1", "start_index": 2, "end_index": 2}},
		{"delete_content_range", map[string]any{"document_id": "d1", "start_index": 1, "end_index": 2, "tab_id": 1}},
		{"delete_content_range", map[string]any{"document_id": "d1", "start_index": 1, "end_index": 2, "tab_id": "../bad"}},
		{"delete_content_range", map[string]any{"document_id": "d1", "start_index": 1, "end_index": 2, "tab_id": "t.missing"}},
		{"delete_content_range", map[string]any{"document_id": "d1", "start_index": 1, "end_index": 2, "segment_id": 1}},
		{"delete_content_range", map[string]any{"document_id": "d1", "start_index": 1, "end_index": 2, "segment_id": "../bad"}},

		{"delete_tab", map[string]any{"account": 1}},
		{"delete_tab", map[string]any{"document_id": 1}},
		{"delete_tab", map[string]any{"document_id": "../bad"}},
		{"delete_tab", map[string]any{"document_id": "d1", "tab_id": 1}},
		{"delete_tab", map[string]any{"document_id": "d1", "tab_id": "../bad"}},

		{"delete_header", map[string]any{"account": 1}},
		{"delete_header", map[string]any{"document_id": 1}},
		{"delete_header", map[string]any{"document_id": "../bad"}},
		{"delete_header", map[string]any{"document_id": "d1", "header_id": 1}},
		{"delete_header", map[string]any{"document_id": "d1", "header_id": "../bad"}},
		{"delete_header", map[string]any{"document_id": "d1", "header_id": "h1", "tab_id": 1}},
		{"delete_header", map[string]any{"document_id": "d1", "header_id": "h1", "tab_id": "../bad"}},
		{"delete_header", map[string]any{"document_id": "d1", "header_id": "h1", "tab_id": "t.missing"}},

		{"delete_footer", map[string]any{"account": 1}},
		{"delete_footer", map[string]any{"document_id": "d1", "footer_id": "../bad"}},
		{"delete_footer", map[string]any{"document_id": "d1", "footer_id": "f1", "tab_id": "t.missing"}},
	}
	for _, tc := range badArgCases {
		if err := callPreview(tc.tool, tc.args); err == nil {
			t.Errorf("%s preview(%v) expected error", tc.tool, tc.args)
		}
		_ = callHandler(tc.tool, tc.args)
	}

	// Upstream 500, null_data, and wrong_id across all mutation tools (Preview & Handler).
	validCalls := []struct {
		tool string
		args map[string]any
	}{
		{"create_document", map[string]any{"title": "T"}},
		{"copy_document", map[string]any{"document_id": "d1"}},
		{"append_text", map[string]any{"document_id": "d1", "text": "x"}},
		{"insert_text", map[string]any{"document_id": "d1", "text": "x", "insertion_index": 1}},
		{"replace_all_text", map[string]any{"document_id": "d1", "find_text": "a", "replace_text": "b"}},
		{"create_tab", map[string]any{"document_id": "d1", "title": "T"}},
		{"update_document_markdown", map[string]any{"document_id": "d1", "new_markdown_text": "# M"}},
		{"delete_content_range", map[string]any{"document_id": "d1", "start_index": 1, "end_index": 2}},
		{"delete_tab", map[string]any{"document_id": "d1", "tab_id": "t.0"}},
		{"delete_header", map[string]any{"document_id": "d1", "header_id": "h1"}},
		{"delete_footer", map[string]any{"document_id": "d1", "footer_id": "f1"}},
	}
	for _, m := range []string{"http500", "null_data", "wrong_id"} {
		mode = m
		for _, tc := range validCalls {
			_ = callPreview(tc.tool, tc.args)
			allowWrongID := m == "wrong_id" && (tc.tool == "create_document" || tc.tool == "copy_document" || tc.tool == "create_tab")
			if err := callHandler(tc.tool, tc.args); err == nil && !allowWrongID {
				t.Errorf("%s handler expected error in mode %s", tc.tool, m)
			}
		}
	}
}

// TestInternalRangePreviewCoverage exercises edge and error branches in
// range_preview.go and insert_text's end-index fetch failure to maintain 100%
// statement coverage.
func TestInternalRangePreviewCoverage(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// extractRawContentArray with non-object.
	if got := extractRawContentArray(json.RawMessage(`"bad"`)); got != nil {
		t.Fatalf("expected nil, got %v", got)
	}
	// extractSegmentContents with non-object map value.
	segs := extractSegmentContents([]map[string]json.RawMessage{
		{"headers": json.RawMessage(`"not-a-map"`)},
	})
	if len(segs) != 0 {
		t.Fatalf("expected empty segments, got %v", segs)
	}
	// resolveTargetContent with missing tab_id.
	if _, _, err := resolveTargetContent(previewDocContext{DocumentID: "d1"}, "t.missing", ""); err == nil {
		t.Fatal("expected not_found for missing tab")
	}
	// recordBounds updating minIndex when elements arrive out of order.
	var ic indexedContent
	ic.recordBounds(10, 20)
	ic.recordBounds(2, 5)
	if ic.minIndex != 2 || ic.maxIndex != 20 {
		t.Fatalf("unexpected bounds: [%d, %d]", ic.minIndex, ic.maxIndex)
	}

	// parseStructuralElements, parseTableContent, and parseParagraphElements edge branches.
	malformed := []json.RawMessage{
		json.RawMessage(`"not-an-object"`),
		json.RawMessage(`{"paragraph":"not-an-object"}`),
		json.RawMessage(`{"paragraph":{}}`),
		json.RawMessage(`{"paragraph":{"elements":["not-an-object",{"startIndex":1,"endIndex":3,"textRun":"not-an-object"},{"startIndex":1,"endIndex":3,"textRun":{}}]}}`),
		json.RawMessage(`{"table":"not-an-object"}`),
		json.RawMessage(`{"table":{}}`),
		json.RawMessage(`{"table":{"tableRows":["not-an-object",{}]}}`),
	}
	var ic2 indexedContent
	if err := parseStructuralElements(malformed, &ic2); err != nil {
		t.Fatalf("unexpected error on ignored malformed entries: %v", err)
	}
	// Error propagation from nested table cell and tableOfContents.
	badTable := []json.RawMessage{
		json.RawMessage(`{"startIndex":1,"endIndex":10,"table":{"tableRows":[{"tableCells":[{"content":[{"startIndex":2,"endIndex":8,"paragraph":{"elements":[{"startIndex":2,"endIndex":8,"textRun":{"content":"x"}}]}}]}]}]}}`),
	}
	if err := parseStructuralElements(badTable, &indexedContent{}); err == nil {
		t.Fatal("expected error propagating from table cell")
	}
	badTOC := []json.RawMessage{
		json.RawMessage(`{"startIndex":1,"endIndex":10,"tableOfContents":{"content":[{"startIndex":2,"endIndex":8,"paragraph":{"elements":[{"startIndex":2,"endIndex":8,"textRun":{"content":"x"}}]}}]}}`),
	}
	if err := parseStructuralElements(badTOC, &indexedContent{}); err == nil {
		t.Fatal("expected error propagating from tableOfContents")
	}

	// hasCustomFormatting edge cases (malformed entries, bullet, textStyle without paragraphStyle).
	if hasCustomFormatting([]json.RawMessage{
		json.RawMessage(`"bad"`),
		json.RawMessage(`{"paragraph":"bad"}`),
		json.RawMessage(`{"paragraph":{"elements":["bad",{"textRun":{"content":"plain"}}]}}`),
	}) {
		t.Fatal("expected false for unformatted/malformed elements")
	}
	if !hasCustomFormatting([]json.RawMessage{json.RawMessage(`{"paragraph":{"bullet":{"listId":"l1"}}}`)}) {
		t.Fatal("expected true for bullet list")
	}
	if !hasCustomFormatting([]json.RawMessage{json.RawMessage(`{"paragraph":{"elements":[{"textRun":{"content":"bold","textStyle":{"bold":true}}}]}}`)}) {
		t.Fatal("expected true for textStyle")
	}

	// toolInsertText Preview when fetchEndIndexForPreview fails after valid extractInsertionPreview.
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte(`{"items":[{"id":"ca_1","user_id":"u_1","toolkit":{"slug":"googledocs"}}]}`))
			return
		}
		if r.URL.Path == "/api/v3.1/tools/execute/GOOGLEDOCS_GET_DOCUMENT_END_INDEX" {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":{"message":"end index failed"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"successful":true,"data":{"documentId":"d1","title":"Doc","body":{"content":[{"startIndex":1,"endIndex":6,"paragraph":{"elements":[{"startIndex":1,"endIndex":6,"textRun":{"content":"hello"}}]}}]}}}`))
	}))
	defer ts.Close()

	reg := NewAccountRegistry(WithCustomHosts())
	if err := reg.Register("local", Account{
		Alias:              "work",
		APIKey:             composio.NewSecret("ak"),
		UserID:             "u_1",
		ConnectedAccountID: "ca_1",
		BaseURL:            ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	mod := Module(reg)
	var insertTool sdkmcp.Tool
	for _, tl := range mod.Tools {
		if tl.Name == "insert_text" {
			insertTool = tl
			break
		}
	}
	args := map[string]any{"account": "work", "document_id": "d1", "text": "x", "insertion_index": 2}
	raw, _ := json.Marshal(args)
	if _, err := insertTool.Preview(ctx, sdkmcp.ToolCall{
		Tool:         "gdocs_insert_text",
		Module:       "gdocs",
		Account:      "work",
		RawArguments: raw,
		Arguments:    args,
		Identity:     auth.Identity{Subject: "local", Method: auth.MethodEnv},
	}); err == nil {
		t.Fatal("expected insert_text preview error when fetchEndIndexForPreview fails")
	}
}
