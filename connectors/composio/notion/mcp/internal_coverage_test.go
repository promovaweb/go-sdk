package notionmcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/accounts"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	notion "github.com/promovaweb/go-sdk/connectors/composio/notion"
)

// TestInternalAccountsAndSecurityCoverage covers account validation, error
// mapping, JSON/rich_text helpers, and ID verification branches.
func TestInternalAccountsAndSecurityCoverage(t *testing.T) {
	t.Parallel()

	for _, badURL := range []string{
		"://bad",
		"https://u:p@backend.composio.dev",
		"ftp://backend.composio.dev",
		"https://custom.example.com",
	} {
		if err := validateComposioBaseURL(badURL, false); err == nil {
			t.Fatalf("expected error for %q", badURL)
		}
	}
	if err := validateComposioBaseURL("https://custom.example.com", true); err != nil {
		t.Fatalf("custom https should succeed: %v", err)
	}
	if err := validateComposioBaseURL("", false); err != nil {
		t.Fatalf("empty URL should succeed: %v", err)
	}

	reg := NewAccountRegistry(WithCustomHosts(), nil)
	if err := reg.Register("s1", Account{
		Alias:              "a1",
		Label:              "L1",
		APIKey:             composio.NewSecret("ak"),
		UserID:             "u1",
		ConnectedAccountID: "ca1",
		HTTPClient:         &http.Client{Timeout: 5 * time.Second},
	}); err != nil {
		t.Fatalf("Register with HTTPClient: %v", err)
	}

	entry := accounts.Entry[accountConfig]{
		Alias: "a1", Environment: defaultAccountEnvironment,
		Config: accountConfig{APIKey: composio.NewSecret("ak"), UserID: "u1", ConnectedAccountID: "ca1"},
	}
	if _, err := buildBoundClientWith(entry, func(...composio.Option) (*composio.Client, error) {
		return nil, errors.New("composio fail")
	}, notion.NewClient); err == nil {
		t.Fatal("expected composio init error")
	}
	if _, err := buildBoundClientWith(entry, composio.NewClient, func(*composio.Client, ...notion.Option) (*notion.Client, error) {
		return nil, errors.New("notion fail")
	}); err == nil {
		t.Fatal("expected notion init error")
	}

	if mod := Module(reg, nil); mod.Name != "notion" {
		t.Fatalf("unexpected module: %+v", mod)
	}

	// sanitizeErrText, mapReadError, mapWriteError.
	if sanitizeErrText("") != "" {
		t.Fatal("expected empty")
	}
	if !strings.HasSuffix(sanitizeErrText(strings.Repeat("a", 400)), "...") {
		t.Fatal("expected truncated error text")
	}
	if mapReadError(nil) != nil || mapWriteError(nil, "notion_search") != nil {
		t.Fatal("expected nil")
	}
	te := sdkmcp.NewToolError("custom", "m", "h")
	if !errors.Is(mapReadError(te), te) || !errors.Is(mapWriteError(te, "notion_search"), te) {
		t.Fatal("expected ToolError passthrough")
	}
	for _, err := range []error{
		&notion.ProviderError{Status: http.StatusNotFound, Message: "nf"},
		&notion.ProviderError{Status: http.StatusForbidden, Message: "fb"},
		&notion.ProviderError{Status: http.StatusTooManyRequests, Message: "rl"},
		&notion.ProviderError{Status: http.StatusBadGateway, Message: "bg"},
		&notion.ProviderError{Status: http.StatusBadRequest, Code: "BAD", Message: "bad"},
		&composio.ToolExecutionError{ToolSlug: "NOTION_SEARCH_NOTION_PAGE", Message: "fail"},
		&composio.APIError{StatusCode: http.StatusUnauthorized, Message: "u"},
		&composio.APIError{StatusCode: http.StatusForbidden, Message: "f"},
		&composio.APIError{StatusCode: http.StatusNotFound, Message: "nf"},
		&composio.APIError{StatusCode: http.StatusTooManyRequests, Message: "rl"},
		&composio.APIError{StatusCode: http.StatusInternalServerError, Message: "ise"},
		&composio.APIError{StatusCode: http.StatusBadRequest, Code: "BAD", Message: "bad"},
		errors.New("net err"),
	} {
		if mapReadError(err) == nil {
			t.Fatalf("expected mapped read error for %v", err)
		}
	}
	for _, err := range []error{
		notion.ErrPageCreateUncertain,
		notion.ErrItemCreateUncertain,
		notion.ErrAppendCursorMissing,
		composio.ErrWriteResponseUnreadable,
		&notion.ProviderError{Status: http.StatusInternalServerError, Message: "ise"},
		&notion.ProviderError{Status: http.StatusBadRequest, Code: "BAD", Message: "bad"},
		&composio.ToolExecutionError{ToolSlug: "NOTION_CREATE_NOTION_PAGE", Message: "fail"},
		&composio.APIError{StatusCode: http.StatusInternalServerError, Message: "ise"},
		&composio.APIError{StatusCode: http.StatusBadRequest, Code: "BAD", Message: "bad"},
		errors.New("timeout"),
	} {
		if mapWriteError(err, "notion_search") == nil {
			t.Fatalf("expected mapped write error for %v", err)
		}
	}

	// JSON, title, block text helpers.
	if decodeJSONObject(json.RawMessage(`"{\"id\":\"1\"}"`)) == nil {
		t.Fatal("expected quoted JSON object decode")
	}
	if decodeJSONObject(json.RawMessage(`null`)) != nil || decodeJSONObject(json.RawMessage(`bad`)) != nil {
		t.Fatal("expected nil")
	}
	if extractRichTextPlain(json.RawMessage(`bad`)) != "" {
		t.Fatal("expected empty")
	}
	if extractRichTextPlain(json.RawMessage(`[{"text":{"content":"abc"}}]`)) != "abc" {
		t.Fatal("expected text.content extraction")
	}
	if extractNotionTitle(nil) != "" {
		t.Fatal("expected empty")
	}
	if extractNotionTitle(decodeJSONObject(json.RawMessage(`{"title":"Direct"}`))) != "Direct" {
		t.Fatal("expected direct string title")
	}
	if extractNotionTitle(decodeJSONObject(json.RawMessage(`{"properties":{"a":"bad","b":{"type":"number"}}}`))) != "" {
		t.Fatal("expected empty title when no title property")
	}
	if extractBlockText(nil, "paragraph") != "" {
		t.Fatal("expected empty")
	}
	if extractBlockText(decodeJSONObject(json.RawMessage(`{"child_page":{"title":"Sub"}}`)), "child_page") != "Sub" {
		t.Fatal("expected child_page title")
	}
	if extractBlockText(decodeJSONObject(json.RawMessage(`{"text":"Fallback"}`)), "unknown") != "Fallback" {
		t.Fatal("expected fallback text")
	}

	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected mustSchema panic")
		}
	}()
	mustSchema(map[string]any{"bad": make(chan int)})
}

// TestInternalToolsErrorBranches exercises every validation, ID-mismatch,
// account-resolution, and upstream error branch across all 20 Notion tools.
func TestInternalToolsErrorBranches(t *testing.T) {
	t.Parallel()

	mode := "fail_exec"
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/api/v3.1/connected_accounts") {
			if mode == "fail_ca" {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error":{"message":"down"}}`))
				return
			}
			_, _ = w.Write([]byte(`{"items":[{"id":"ca1","user_id":"u1","status":"ACTIVE","toolkit":{"slug":"notion"}}]}`))
			return
		}
		switch mode {
		case "bad_data":
			_, _ = w.Write([]byte(`{"successful":true,"data":"not-an-object"}`))
		case "wrong_id":
			_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"wrong_id"}}`))
		case "alt_lists":
			_, _ = w.Write([]byte(`{"successful":true,"data":{"block_child_data":["bad"],"comments":["bad",{"id":"c1","text":"hi"}],"users":["bad"]}}`))
		case "ok_get_fail_next":
			if strings.HasSuffix(r.URL.Path, "NOTION_RETRIEVE_PAGE") || strings.HasSuffix(r.URL.Path, "NOTION_FETCH_DATABASE") || strings.HasSuffix(r.URL.Path, "NOTION_FETCH_BLOCK_METADATA") {
				_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"id_1","title":"T","type":"paragraph"}}`))
				return
			}
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":{"message":"write failed"}}`))
		default:
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"message":"forced failure"}}`))
		}
	}))
	defer ts.Close()

	reg := NewAccountRegistry(WithCustomHosts())
	if err := reg.Register("local", Account{
		Alias: "a1", Label: "L1", APIKey: composio.NewSecret("ak"),
		UserID: "u1", ConnectedAccountID: "ca1", BaseURL: ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	mod := Module(reg, WithArchive())
	byName := make(map[string]sdkmcp.Tool, len(mod.Tools))
	for _, tl := range mod.Tools {
		byName[tl.Name] = tl
	}

	ctx := context.Background()
	call := func(args map[string]any) sdkmcp.ToolCall {
		return sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Arguments: args}
	}

	if _, err := resolveAccount(reg, call(map[string]any{"account": 123})); err == nil {
		t.Fatal("expected invalid account type")
	}
	if _, err := resolveAccountAndVerify(ctx, reg, call(map[string]any{"account": "missing"})); err == nil {
		t.Fatal("expected missing account error")
	}
	if untrustedField("src", "  ") != nil {
		t.Fatal("expected nil for blank untrusted field")
	}
	if got, err := resolveBoundedLimit(call(map[string]any{"limit": 5})); err != nil || got != 5 {
		t.Fatalf("expected valid limit 5, got %d, %v", got, err)
	}
	if _, err := resolveBoundedLimit(call(map[string]any{"limit": "bad"})); err == nil {
		t.Fatal("expected invalid limit")
	}
	if _, err := resolveBoundedLimit(call(map[string]any{"limit": 0})); err == nil {
		t.Fatal("expected out-of-range limit")
	}

	mode = "fail_ca"
	for _, tl := range mod.Tools {
		if tl.Name == "list_accounts" {
			continue
		}
		if tl.Preview != nil {
			_, _ = tl.Preview(ctx, call(map[string]any{}))
		}
		_, _ = tl.Handler(ctx, call(map[string]any{}))
	}

	mode = "fail_exec"
	cases := []struct {
		tool string
		args []map[string]any
	}{
		{"get_workspace_user", []map[string]any{{}}},
		{"search", []map[string]any{{"limit": 99}, {"query": 1}, {"object_type": 1}, {"sort_direction": 1}, {"start_cursor": 1}, {}}},
		{"get_page", []map[string]any{{}, {"page_id": "id_1"}}},
		{"get_page_markdown", []map[string]any{{}, {"page_id": "id_1", "include_transcript": "bad"}, {"page_id": "id_1"}}},
		{"list_block_children", []map[string]any{{}, {"block_id": "id_1", "limit": 99}, {"block_id": "id_1", "start_cursor": 1}, {"block_id": "id_1"}}},
		{"get_database", []map[string]any{{}, {"database_id": "id_1"}}},
		{"query_database", []map[string]any{
			{}, {"database_id": "id_1", "limit": 99}, {"database_id": "id_1", "filter_property": 1},
			{"database_id": "id_1", "filter_property_type": 1}, {"database_id": "id_1", "filter_operator": 1},
			{"database_id": "id_1", "filter_value": 1}, {"database_id": "id_1", "sort_property": 1},
			{"database_id": "id_1", "sort_direction": 1}, {"database_id": "id_1", "start_cursor": 1},
			{"database_id": "id_1", "filter_property": "Done"},
			{"database_id": "id_1", "filter_property": "Done", "filter_property_type": "checkbox", "filter_operator": "equals", "filter_value": "true"},
		}},
		{"list_comments", []map[string]any{{"page_id": 1}, {"block_id": 1}, {}, {"page_id": "id_1", "limit": 99}, {"page_id": "id_1", "start_cursor": 1}, {"page_id": "id_1"}}},
		{"list_users", []map[string]any{{"limit": 99}, {"start_cursor": 1}, {}}},
		{"create_page", []map[string]any{{}, {"parent_id": "p"}, {"parent_id": "p", "title": "T", "markdown": 1}, {"parent_id": "p", "title": "T", "icon": 1}, {"parent_id": "p", "title": "T"}}},
		{"append_content", []map[string]any{{}, {"parent_id": "id_1"}, {"parent_id": "id_1", "text": "hi"}}},
		{"update_page_markdown", []map[string]any{{}, {"page_id": "id_1"}, {"page_id": "id_1", "markdown": "hi"}}},
		{"create_database_item", []map[string]any{{}, {"database_id": "id_1"}, {"database_id": "id_1", "title_name": "N"}, {"database_id": "id_1", "title_name": "N", "title_value": "V", "content": 1}, {"database_id": "id_1", "title_name": "N", "title_value": "V"}}},
		{"create_comment", []map[string]any{{"parent_page_id": 1}, {"discussion_id": 1}, {}, {"parent_page_id": "id_1"}, {"parent_page_id": "id_1", "text": "hi"}}},
		{"duplicate_page", []map[string]any{{}, {"page_id": "id_1"}, {"page_id": "id_1", "parent_id": "p", "title": 1}, {"page_id": "id_1", "parent_id": "p"}}},
		{"move_page", []map[string]any{{}, {"page_id": "id_1"}, {"page_id": "id_1", "parent": "p"}}},
		{"archive_page", []map[string]any{{}, {"page_id": "id_1"}}},
		{"restore_page", []map[string]any{{}, {"page_id": "id_1"}}},
		{"delete_block", []map[string]any{{}, {"block_id": "id_1"}}},
	}
	for _, c := range cases {
		tl := byName[c.tool]
		for _, a := range c.args {
			if tl.Preview != nil {
				_, _ = tl.Preview(ctx, call(a))
			}
			_, _ = tl.Handler(ctx, call(a))
		}
	}

	// Bad data & wrong ID in fetch*ForPreview.
	mode = "bad_data"
	_, _ = byName["get_page"].Handler(ctx, call(map[string]any{"page_id": "id_1"}))
	_, _ = byName["get_database"].Handler(ctx, call(map[string]any{"database_id": "id_1"}))
	_, _ = byName["delete_block"].Preview(ctx, call(map[string]any{"block_id": "id_1"}))

	mode = "wrong_id"
	_, _ = byName["get_database"].Handler(ctx, call(map[string]any{"database_id": "id_1"}))
	_, _ = byName["delete_block"].Preview(ctx, call(map[string]any{"block_id": "id_1"}))

	mode = "alt_lists"
	_, _ = byName["list_block_children"].Handler(ctx, call(map[string]any{"block_id": "id_1"}))
	_, _ = byName["list_comments"].Handler(ctx, call(map[string]any{"page_id": "id_1"}))
	_, _ = byName["list_users"].Handler(ctx, call(map[string]any{}))

	mode = "ok_get_fail_next"
	_, _ = byName["get_page_markdown"].Handler(ctx, call(map[string]any{"page_id": "id_1"}))

	// Cover extractParentInfo(nil), formatPublicWarning with unsanitizable URL,
	// and fetchDiscussionPreview error/payload/text-fallback branches.
	if pt, pid := extractParentInfo(nil); pt != "" || pid != "" {
		t.Fatalf("expected empty parent info on nil, got %q %q", pt, pid)
	}
	if !strings.Contains(formatPublicWarning("javascript:alert(1)"), "visible on the internet") {
		t.Fatal("expected fallback public warning for sanitized-empty URL")
	}

	var discResp string
	var discStatus int
	discSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(discStatus)
		_, _ = w.Write([]byte(discResp))
	}))
	defer discSrv.Close()
	discBase, _ := composio.NewClient(composio.WithAPIKey(composio.NewSecret("ak")), composio.WithBaseURL(discSrv.URL))
	discCli, _ := notion.NewClient(discBase, notion.WithUserID("u1"), notion.WithConnectedAccountID("ca1"))

	discStatus = http.StatusInternalServerError
	discResp = `{}`
	if _, ok := fetchDiscussionPreview(ctx, discCli, "pg_1", "disc_1"); ok {
		t.Fatal("expected false on upstream error")
	}
	discStatus = http.StatusOK
	discResp = `{"successful":true,"data":"not-an-object"}`
	if _, ok := fetchDiscussionPreview(ctx, discCli, "pg_1", "disc_1"); ok {
		t.Fatal("expected false on non-object data")
	}
	discResp = `{"successful":true,"data":{"results":"not-array"}}`
	if _, ok := fetchDiscussionPreview(ctx, discCli, "pg_1", "disc_1"); ok {
		t.Fatal("expected false on non-array results")
	}
	discResp = `{"successful":true,"data":{"results":[123,{"discussion_id":"disc_1","text":"Texto direto"}]}}`
	if snippet, ok := fetchDiscussionPreview(ctx, discCli, "pg_1", "disc_1"); !ok || snippet != "Texto direto" {
		t.Fatalf("expected text fallback snippet, got ok=%v snippet=%q", ok, snippet)
	}
}
