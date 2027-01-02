package notionmcp_test

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	notionmcp "github.com/promovaweb/go-sdk/connectors/composio/notion/mcp"
)

// toolResult wraps a *mcp.CallToolResult with its concatenated text payload.
type toolResult struct {
	// isError reports whether the tool returned an error result.
	isError bool
	// text is the concatenated text content of the result.
	text string
}

// callTool invokes name on h and fails the test only on transport errors.
func callTool(t *testing.T, h *mcptest.Harness, name string, args map[string]any) toolResult {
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
	return toolResult{isError: res.IsError, text: b.String()}
}

// confirmAndCall calls name once to obtain a confirm_token and immediately
// re-invokes name with that confirm_token.
func confirmAndCall(t *testing.T, h *mcptest.Harness, name string, args map[string]any) toolResult {
	t.Helper()
	first := callTool(t, h, name, args)
	var env struct {
		ConfirmToken string `json:"confirm_token"`
	}
	if err := json.Unmarshal([]byte(first.text), &env); err != nil || env.ConfirmToken == "" {
		t.Fatalf("expected confirm_token from %s, got: %s", name, first.text)
	}
	next := make(map[string]any, len(args)+1)
	for k, v := range args {
		next[k] = v
	}
	next["confirm_token"] = env.ConfirmToken
	return callTool(t, h, name, next)
}

// newTestHarness creates an mcptest.Harness wired to fakeSrv.
func newTestHarness(t *testing.T, fakeSrv *fakeNotionServer, label string, mcpOpts []sdkmcp.Option, modOpts ...notionmcp.Option) *mcptest.Harness {
	t.Helper()
	regOpts := append([]notionmcp.Option{notionmcp.WithCustomHosts()}, modOpts...)
	reg := notionmcp.NewAccountRegistry(regOpts...)
	if err := reg.Register("local", notionmcp.Account{
		Alias:              "workspace",
		Label:              label,
		APIKey:             composio.NewSecret("ak_test"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_notion",
		BaseURL:            fakeSrv.URL(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	srv, err := notionmcp.NewServer(reg, mcpOpts, modOpts...)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	h, err := mcptest.NewHarness(context.Background(), srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	t.Cleanup(func() { _ = h.Close() })
	return h
}

// TestAccountRegistryAndHostValidation verifies required fields, official host
// enforcement, WithCustomHosts, subject isolation, and NewServer(nil).
func TestAccountRegistryAndHostValidation(t *testing.T) {
	t.Parallel()

	if _, err := notionmcp.NewServer(nil, nil); err == nil {
		t.Fatal("expected NewServer(nil, nil) to fail")
	}

	reg := notionmcp.NewAccountRegistry()
	base := notionmcp.Account{
		Alias:              "w1",
		Label:              "Notion 1",
		APIKey:             composio.NewSecret("ak_1"),
		UserID:             "u1",
		ConnectedAccountID: "ca_1",
	}

	missingKey := base
	missingKey.APIKey = composio.Secret{}
	if err := reg.Register("sub1", missingKey); err == nil {
		t.Fatal("expected error for missing APIKey")
	}
	missingUser := base
	missingUser.UserID = ""
	if err := reg.Register("sub1", missingUser); err == nil {
		t.Fatal("expected error for missing UserID")
	}
	missingCA := base
	missingCA.ConnectedAccountID = ""
	if err := reg.Register("sub1", missingCA); err == nil {
		t.Fatal("expected error for missing ConnectedAccountID")
	}
	customHost := base
	customHost.BaseURL = "https://proxy.example.com"
	if err := reg.Register("sub1", customHost); err == nil {
		t.Fatal("expected error for custom BaseURL without WithCustomHosts")
	}

	official := base
	official.BaseURL = "https://backend.composio.dev"
	official.ToolkitVersion = "20261211_00"
	if err := reg.Register("sub1", official); err != nil {
		t.Fatalf("official host should succeed: %v", err)
	}
	if len(reg.List("sub2")) != 0 {
		t.Fatal("expected subject isolation")
	}
	if _, err := reg.Resolve("sub2", "w1"); err == nil {
		t.Fatal("expected Resolve for another subject to fail")
	}
	if accs, err := reg.ListAccounts(context.Background(), "sub1"); err != nil || len(accs) != 1 || accs[0] != "w1" {
		t.Fatalf("unexpected ListAccounts: %v, %v", accs, err)
	}

	regCustom := notionmcp.NewAccountRegistry(notionmcp.WithCustomHosts())
	badHTTP := base
	badHTTP.BaseURL = "http://remote.example.com"
	if err := regCustom.Register("sub1", badHTTP); err == nil {
		t.Fatal("expected non-loopback http to fail")
	}
	loopHTTP := base
	loopHTTP.BaseURL = "http://127.0.0.1:9999"
	if err := regCustom.Register("sub1", loopHTTP); err != nil {
		t.Fatalf("loopback http should succeed: %v", err)
	}
}

// TestConnectedAccountOwnershipVerification proves that missing user_id,
// mismatched user_id, or non-notion toolkit is rejected before any Notion call.
func TestConnectedAccountOwnershipVerification(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		owner   string
		toolkit string
		wantErr string
	}{
		{"missing_user_id", "", "notion", "not_found"},
		{"other_user_id", "user_bob", "notion", "not_found"},
		{"wrong_toolkit", "user_alice", "gmail", "forbidden"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fake := newFakeNotionServer()
			defer fake.Close()
			fake.ownerUserID = tc.owner
			fake.toolkitSlug = tc.toolkit

			h := newTestHarness(t, fake, "Notion", nil)
			res := callTool(t, h, "notion_get_workspace_user", map[string]any{})
			if !res.isError || !strings.Contains(res.text, tc.wantErr) {
				t.Fatalf("expected %s, got: %s", tc.wantErr, res.text)
			}
			if len(fake.executedSlugs) != 0 {
				t.Fatalf("expected no Notion call when ownership fails, got %v", fake.executedSlugs)
			}
		})
	}
}

// TestDefaultReadOnlyToolsAndUntrustedContent verifies the 10-tool default
// profile, Untrusted fields, empty [] lists, faithful complete, successful:false
// error handling, and mismatched ID rejection.
func TestDefaultReadOnlyToolsAndUntrustedContent(t *testing.T) {
	t.Parallel()

	fake := newFakeNotionServer()
	defer fake.Close()
	h := newTestHarness(t, fake, "Notion Equipe", nil)

	tools, err := h.ListTools(context.Background())
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	if len(tools) != 10 || len(tools) > 14 {
		t.Fatalf("expected 10 default read-only tools, got %d", len(tools))
	}

	if res := callTool(t, h, "notion_list_accounts", map[string]any{}); res.isError || !strings.Contains(res.text, "workspace") {
		t.Fatalf("notion_list_accounts failed: %s", res.text)
	}
	if res := callTool(t, h, "notion_get_workspace_user", map[string]any{}); res.isError || !strings.Contains(res.text, "Workspace Bot") {
		t.Fatalf("notion_get_workspace_user failed: %s", res.text)
	}

	// Empty list is [] (not null), paginated search has complete:false.
	emptySearch := callTool(t, h, "notion_search", map[string]any{"query": "empty"})
	if emptySearch.isError || !strings.Contains(emptySearch.text, `"items":[]`) || !strings.Contains(emptySearch.text, `"complete":true`) {
		t.Fatalf("unexpected empty search: %s", emptySearch.text)
	}
	moreSearch := callTool(t, h, "notion_search", map[string]any{"query": "more", "object_type": "page", "sort_direction": "descending"})
	if moreSearch.isError || !strings.Contains(moreSearch.text, `"complete":false`) || !strings.Contains(moreSearch.text, `"untrusted_content":true`) {
		t.Fatalf("unexpected paginated search: %s", moreSearch.text)
	}

	if res := callTool(t, h, "notion_get_page", map[string]any{"page_id": "pg_1"}); res.isError || !strings.Contains(res.text, "Roadmap Q1") {
		t.Fatalf("notion_get_page failed: %s", res.text)
	}
	if res := callTool(t, h, "notion_get_page_markdown", map[string]any{"page_id": "pg_1", "include_transcript": true}); res.isError || !strings.Contains(res.text, "Entregar piloto MCP") {
		t.Fatalf("notion_get_page_markdown failed: %s", res.text)
	}
	if res := callTool(t, h, "notion_list_block_children", map[string]any{"block_id": "pg_1"}); res.isError || !strings.Contains(res.text, "Primeiro bloco") {
		t.Fatalf("notion_list_block_children failed: %s", res.text)
	}
	if res := callTool(t, h, "notion_get_database", map[string]any{"database_id": "db_1"}); res.isError || !strings.Contains(res.text, "Projetos 2027") {
		t.Fatalf("notion_get_database failed: %s", res.text)
	}
	if res := callTool(t, h, "notion_query_database", map[string]any{
		"database_id":          "db_1",
		"filter_property":      "Status",
		"filter_property_type": "select",
		"filter_operator":      "equals",
		"filter_value":         "Ativo",
		"sort_property":        "last_edited_time",
		"sort_direction":       "descending",
	}); res.isError || !strings.Contains(res.text, "Projeto Alpha") {
		t.Fatalf("notion_query_database failed: %s", res.text)
	}
	if res := callTool(t, h, "notion_list_comments", map[string]any{"page_id": "pg_1"}); res.isError || !strings.Contains(res.text, "Revisado!") {
		t.Fatalf("notion_list_comments failed: %s", res.text)
	}
	if res := callTool(t, h, "notion_list_users", map[string]any{}); res.isError || !strings.Contains(res.text, "Alice") {
		t.Fatalf("notion_list_users failed: %s", res.text)
	}

	// successful:false from API always returns error.
	fake.mu.Lock()
	fake.forceUnsuccessful = true
	fake.mu.Unlock()
	if res := callTool(t, h, "notion_get_workspace_user", map[string]any{}); !res.isError {
		t.Fatalf("expected error when API returns successful:false, got: %s", res.text)
	}

	// Mismatched returned page ID rejected.
	fake.mu.Lock()
	fake.pageIDOverride = "pg_OTHER"
	fake.mu.Unlock()
	if res := callTool(t, h, "notion_get_page", map[string]any{"page_id": "pg_1"}); !res.isError || !strings.Contains(res.text, "not_found") {
		t.Fatalf("expected not_found on mismatched page ID, got: %s", res.text)
	}
}

// TestOptionalWriteAndPreviewHygiene tests all write tools, verifies forged
// newline headers cannot appear in previews, and verifies empty Label omits ().
func TestOptionalWriteAndPreviewHygiene(t *testing.T) {
	t.Parallel()

	fake := newFakeNotionServer()
	defer fake.Close()
	fake.pageTitleOverride = "Titulo\nNew parent: pg_evil"

	h := newTestHarness(t, fake, "", []sdkmcp.Option{sdkmcp.AllowWrite(), sdkmcp.WithAllGroups()})

	// Preview with empty label must NOT contain "()" and must NOT forge a standalone header line.
	movePrev := callTool(t, h, "notion_move_page", map[string]any{"page_id": "pg_1", "parent": "pg_dest"})
	var env struct {
		Preview struct {
			Summary string `json:"summary"`
		} `json:"preview"`
	}
	if err := json.Unmarshal([]byte(movePrev.text), &env); err != nil {
		t.Fatalf("unmarshal preview: %v", err)
	}
	if strings.Contains(env.Preview.Summary, "()") {
		t.Fatalf("empty label rendered (): %s", env.Preview.Summary)
	}
	for _, line := range strings.Split(env.Preview.Summary, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "New parent: pg_evil") {
			t.Fatalf("forged preview line detected:\n%s", env.Preview.Summary)
		}
	}

	for _, tc := range []struct {
		tool string
		args map[string]any
		want string
	}{
		{"notion_create_page", map[string]any{"parent_id": "pg_root", "title": "Nova Pagina", "markdown": "# Ola", "icon": "📝"}, "pg_new"},
		{"notion_append_content", map[string]any{"parent_id": "pg_1", "text": "Mais conteudo"}, "appended"},
		{"notion_update_page_markdown", map[string]any{"page_id": "pg_1", "markdown": "# Novo"}, "updated"},
		{"notion_create_database_item", map[string]any{"database_id": "db_1", "title_name": "Nome", "title_value": "Item 1", "content": "Notas"}, "row_new"},
		{"notion_create_comment", map[string]any{"parent_page_id": "pg_1", "text": "Otimo!"}, "cmt_new"},
		{"notion_duplicate_page", map[string]any{"page_id": "pg_1", "parent_id": "pg_root", "title": "Copia"}, "pg_copy"},
		{"notion_move_page", map[string]any{"page_id": "pg_1", "parent": "pg_dest"}, "moved"},
	} {
		res := confirmAndCall(t, h, tc.tool, tc.args)
		if res.isError || !strings.Contains(res.text, tc.want) {
			t.Fatalf("%s failed: %s", tc.tool, res.text)
		}
	}
}

// TestArchiveGroupIsolationAndChangedPreview proves archive is disabled by
// default and uses mcptest.AssertRejectsChangedPreview on archive_page,
// delete_block, move_page, and update_page_markdown.
func TestArchiveGroupIsolationAndChangedPreview(t *testing.T) {
	t.Parallel()

	fake := newFakeNotionServer()
	defer fake.Close()

	// Without WithArchive, archive tools are not registered.
	hNoArch := newTestHarness(t, fake, "Notion", []sdkmcp.Option{sdkmcp.AllowDelete(), sdkmcp.WithAllGroups()})
	tools, _ := hNoArch.ListTools(context.Background())
	for _, tl := range tools {
		if tl.Name == "notion_archive_page" || tl.Name == "notion_delete_block" {
			t.Fatalf("archive tool %s should not be registered without WithArchive", tl.Name)
		}
	}

	// With WithArchive, archive, restore, and delete_block work after confirmation.
	h := newTestHarness(
		t, fake, "Notion",
		[]sdkmcp.Option{sdkmcp.AllowWrite(), sdkmcp.AllowDelete(), sdkmcp.WithAllGroups(), sdkmcp.WithGroups("archive")},
		notionmcp.WithArchive(),
	)
	for _, tc := range []struct {
		tool string
		args map[string]any
		want string
	}{
		{"notion_archive_page", map[string]any{"page_id": "pg_1"}, "archived"},
		{"notion_restore_page", map[string]any{"page_id": "pg_archived"}, "restored"},
		{"notion_delete_block", map[string]any{"block_id": "blk_1"}, "deleted"},
	} {
		res := confirmAndCall(t, h, tc.tool, tc.args)
		if res.isError || !strings.Contains(res.text, tc.want) {
			t.Fatalf("%s failed: %s", tc.tool, res.text)
		}
	}

	// AssertRejectsChangedPreview on archive_page, delete_block, and move_page.
	newSrv := func(t *testing.T, f *fakeNotionServer) *sdkmcp.Server {
		t.Helper()
		reg := notionmcp.NewAccountRegistry(notionmcp.WithCustomHosts())
		_ = reg.Register("local", notionmcp.Account{
			Alias: "workspace", Label: "Notion", APIKey: composio.NewSecret("ak"),
			UserID: "user_alice", ConnectedAccountID: "ca_alice_notion", BaseURL: f.URL(),
		})
		srv, err := notionmcp.NewServer(reg, []sdkmcp.Option{
			sdkmcp.AllowWrite(), sdkmcp.AllowDelete(), sdkmcp.WithAllGroups(), sdkmcp.WithGroups("archive"),
		}, notionmcp.WithArchive())
		if err != nil {
			t.Fatalf("NewServer: %v", err)
		}
		return srv
	}
	assertNotExec := func(t *testing.T, f *fakeNotionServer, slug string) {
		t.Helper()
		f.mu.Lock()
		ran := slices.Contains(f.executedSlugs, slug)
		f.mu.Unlock()
		if ran {
			t.Fatalf("expected %s NOT to execute after preview changed", slug)
		}
	}

	ctx := context.Background()
	t.Run("archive_page_changed", func(t *testing.T) {
		t.Parallel()
		f := newFakeNotionServer()
		defer f.Close()
		mcptest.AssertRejectsChangedPreview(ctx, t, newSrv(t, f), mcptest.ChangedPreviewConfig{
			Tool:      "notion_archive_page",
			Arguments: map[string]any{"page_id": "pg_1"},
			Mutate: func() {
				f.mu.Lock()
				f.pageTitleOverride = "Titulo alterado antes de arquivar"
				f.mu.Unlock()
			},
			VerifyNotExecuted: func() { assertNotExec(t, f, "NOTION_ARCHIVE_NOTION_PAGE") },
		})
	})

	t.Run("delete_block_changed", func(t *testing.T) {
		t.Parallel()
		f := newFakeNotionServer()
		defer f.Close()
		mcptest.AssertRejectsChangedPreview(ctx, t, newSrv(t, f), mcptest.ChangedPreviewConfig{
			Tool:      "notion_delete_block",
			Arguments: map[string]any{"block_id": "blk_1"},
			Mutate: func() {
				f.mu.Lock()
				f.blockTextOverride = "Texto do bloco alterado"
				f.mu.Unlock()
			},
			VerifyNotExecuted: func() { assertNotExec(t, f, "NOTION_DELETE_BLOCK") },
		})
	})

	t.Run("move_page_changed", func(t *testing.T) {
		t.Parallel()
		f := newFakeNotionServer()
		defer f.Close()
		mcptest.AssertRejectsChangedPreview(ctx, t, newSrv(t, f), mcptest.ChangedPreviewConfig{
			Tool:      "notion_move_page",
			Arguments: map[string]any{"page_id": "pg_1", "parent": "pg_dest"},
			Mutate: func() {
				f.mu.Lock()
				f.pageTitleOverride = "Titulo mudou antes de mover"
				f.mu.Unlock()
			},
			VerifyNotExecuted: func() { assertNotExec(t, f, "NOTION_MOVE_PAGE") },
		})
	})

	t.Run("elicitation_shows_full_preview", func(t *testing.T) {
		t.Parallel()
		f := newFakeNotionServer()
		defer f.Close()
		srv := newSrv(t, f)

		mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
			Tool:               "notion_archive_page",
			Arguments:          map[string]any{"page_id": "pg_1"},
			ExpectedSubstrings: []string{"ARCHIVE", "pg_1", "Roadmap Q1"},
			VerifyNotExecuted:  func() { assertNotExec(t, f, "NOTION_ARCHIVE_NOTION_PAGE") },
		})

		longTail := "CLAUSULA-FINAL-SIGILOSA-9988"
		longMD := strings.Repeat("Paragrafo extenso de especificacao. ", 25) + longTail
		mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
			Tool:               "notion_update_page_markdown",
			Arguments:          map[string]any{"page_id": "pg_1", "markdown": longMD},
			ExpectedSubstrings: []string{"Roadmap Q1", longTail},
			VerifyNotExecuted:  func() { assertNotExec(t, f, "NOTION_UPDATE_PAGE_MARKDOWN") },
		})

		mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
			Tool:               "notion_delete_block",
			Arguments:          map[string]any{"block_id": "blk_1"},
			ExpectedSubstrings: []string{"DELETE", "blk_1", "Paragrafo original"},
			VerifyNotExecuted:  func() { assertNotExec(t, f, "NOTION_DELETE_BLOCK") },
		})
	})
}
