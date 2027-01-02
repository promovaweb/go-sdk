package notionmcp_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	notionmcp "github.com/promovaweb/go-sdk/connectors/composio/notion/mcp"
)

// extractText concatenates all text blocks in res.
func extractText(t *testing.T, res *mcp.CallToolResult) string {
	t.Helper()
	var b strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	return b.String()
}

// newLossTestServer creates a fake Notion server and a *sdkmcp.Server with
// write and archive groups enabled.
func newLossTestServer(t *testing.T) (*fakeNotionServer, *sdkmcp.Server) {
	t.Helper()
	fake := newFakeNotionServer()
	t.Cleanup(fake.Close)

	reg := notionmcp.NewAccountRegistry(notionmcp.WithCustomHosts())
	if err := reg.Register("local", notionmcp.Account{
		Alias:              "workspace",
		Label:              "Notion Equipe",
		APIKey:             composio.NewSecret("cmp_test_key"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_notion",
		BaseURL:            fake.URL(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	srv, err := notionmcp.NewServer(reg,
		[]sdkmcp.Option{
			sdkmcp.WithIncludeDefault(),
			sdkmcp.WithGroups("write", "archive"),
			sdkmcp.AllowWrite(),
			sdkmcp.AllowDelete(),
		},
		notionmcp.WithArchive(),
	)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	return fake, srv
}

// assertSlugNotExecuted fails if fake recorded slug in executedSlugs.
func assertSlugNotExecuted(t *testing.T, fake *fakeNotionServer, slug string) {
	t.Helper()
	fake.mu.Lock()
	defer fake.mu.Unlock()
	for _, s := range fake.executedSlugs {
		if s == slug {
			t.Fatalf("unexpected execution of %s", slug)
		}
	}
}

// TestLossPreventionPreviewsAndContentChangedRejection verifies R8:
//   - update_page_markdown shows full current and replacement Markdown, refuses
//     unreadable content or partial children, and refuses erasing subpages/databases;
//   - archive_page refuses already-archived pages, lists subpages/databases,
//     and reports partial/failed reads without reporting 0;
//   - restore_page refuses already-active pages in preview;
//   - delete_block refuses already-archived blocks and lists child blocks;
//   - AssertRejectsChangedPreview covers content changes (not only title changes).
func TestLossPreventionPreviewsAndContentChangedRejection(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("update_page_markdown_shows_current_and_new_and_blocks_nested", func(t *testing.T) {
		t.Parallel()
		fake, srv := newLossTestServer(t)
		h, err := mcptest.NewHarness(ctx, srv)
		if err != nil {
			t.Fatalf("NewHarness: %v", err)
		}
		defer func() { _ = h.Close() }()

		// Preview includes full current Markdown and replacement Markdown.
		res, err := h.CallTool(ctx, "notion_update_page_markdown", map[string]any{
			"account":  "workspace",
			"page_id":  "pg_1",
			"markdown": "# Novo Roadmap\n\n- Concluido",
		})
		if err != nil {
			t.Fatalf("CallTool: %v", err)
		}
		text := extractText(t, res)
		for _, want := range []string{"Current Markdown (will be replaced)", "Entregar piloto MCP", "Replacement Markdown", "Novo Roadmap"} {
			if !strings.Contains(text, want) {
				t.Fatalf("update_page_markdown preview missing %q:\n%s", want, text)
			}
		}

		// Refuses when current Markdown cannot be read (API error, non-object, missing field, invalid type).
		fake.mu.Lock()
		fake.failMarkdown = true
		fake.mu.Unlock()
		errRes, err := h.CallTool(ctx, "notion_update_page_markdown", map[string]any{
			"account": "workspace", "page_id": "pg_1", "markdown": "x",
		})
		if err != nil || !errRes.IsError {
			t.Fatalf("expected error when current markdown fails: %v %v", err, errRes)
		}

		for _, badData := range []string{`["not-object"]`, `{}`, `{"markdown":123}`} {
			fake.mu.Lock()
			fake.failMarkdown = false
			fake.rawMarkdownData = json.RawMessage(badData)
			fake.mu.Unlock()
			r, callErr := h.CallTool(ctx, "notion_update_page_markdown", map[string]any{
				"account": "workspace", "page_id": "pg_1", "markdown": "x",
			})
			if callErr != nil || !r.IsError {
				t.Fatalf("expected error for rawMarkdownData=%s", badData)
			}
		}

		// Refuses when child blocks are partial or unreadable.
		fake.mu.Lock()
		fake.rawMarkdownData = nil
		fake.blockChildrenHasMore = true
		fake.mu.Unlock()
		partRes, err := h.CallTool(ctx, "notion_update_page_markdown", map[string]any{
			"account": "workspace", "page_id": "pg_1", "markdown": "x",
		})
		if err != nil || !partRes.IsError {
			t.Fatalf("expected error when child blocks are incomplete: %v %v", err, partRes)
		}

		// Refuses with guidance when page contains a child_page or child_database.
		fake.mu.Lock()
		fake.blockChildrenHasMore = false
		fake.blockChildrenSet = true
		fake.blockChildrenOverride = []map[string]any{
			{"id": "sub_1", "type": "child_page", "child_page": map[string]any{"title": "Subpagina Critica"}},
			{"id": "cdb_1", "type": "child_database", "child_database": map[string]any{"title": "Base Interna"}},
		}
		fake.mu.Unlock()
		nestedRes, err := h.CallTool(ctx, "notion_update_page_markdown", map[string]any{
			"account": "workspace", "page_id": "pg_1", "markdown": "x",
		})
		if err != nil || !nestedRes.IsError {
			t.Fatalf("expected forbidden error when subpages/databases would be erased")
		}
		nestedText := extractText(t, nestedRes)
		for _, want := range []string{"Subpagina Critica", "Base Interna", "notion_move_page"} {
			if !strings.Contains(nestedText, want) {
				t.Fatalf("expected %q in nested refusal: %s", want, nestedText)
			}
		}
	})

	t.Run("archive_page_lists_subpages_handles_partial_and_rejects_archived", func(t *testing.T) {
		t.Parallel()
		fake, srv := newLossTestServer(t)
		h, err := mcptest.NewHarness(ctx, srv)
		if err != nil {
			t.Fatalf("NewHarness: %v", err)
		}
		defer func() { _ = h.Close() }()

		// Refuses already-archived page.
		archRes, err := h.CallTool(ctx, "notion_archive_page", map[string]any{
			"account": "workspace", "page_id": "pg_archived",
		})
		if err != nil || !archRes.IsError {
			t.Fatal("expected error archiving already-archived page")
		}

		// Refuses restoring active page.
		restRes, err := h.CallTool(ctx, "notion_restore_page", map[string]any{
			"account": "workspace", "page_id": "pg_1",
		})
		if err != nil || !restRes.IsError {
			t.Fatal("expected error restoring already-active page")
		}

		// Lists subpages + public warning.
		fake.mu.Lock()
		fake.publicURLByID["pg_1"] = "https://public.notion.site/pg_1"
		fake.blockChildrenSet = true
		fake.blockChildrenOverride = []map[string]any{
			{"id": "sub_1", "type": "child_page", "child_page": map[string]any{"title": "Especificacao Filha"}},
		}
		fake.mu.Unlock()
		okRes, err := h.CallTool(ctx, "notion_archive_page", map[string]any{
			"account": "workspace", "page_id": "pg_1",
		})
		if err != nil || okRes.IsError {
			t.Fatalf("archive_page preview failed: %v %v", err, okRes)
		}
		okText := extractText(t, okRes)
		if !strings.Contains(okText, "Especificacao Filha") || !strings.Contains(okText, "Public Notion") {
			t.Fatalf("expected subpage and public warning in archive_page preview:\n%s", okText)
		}

		// Partial read with items found vs partial read with no items found vs read failure.
		fake.mu.Lock()
		fake.blockChildrenHasMore = true
		fake.mu.Unlock()
		p1, _ := h.CallTool(ctx, "notion_archive_page", map[string]any{"account": "workspace", "page_id": "pg_1"})
		if !strings.Contains(extractText(t, p1), "could not read all children") {
			t.Fatalf("expected partial warning in archive_page: %s", extractText(t, p1))
		}

		fake.mu.Lock()
		fake.blockChildrenOverride = nil
		fake.mu.Unlock()
		p2, _ := h.CallTool(ctx, "notion_archive_page", map[string]any{"account": "workspace", "page_id": "pg_1"})
		if !strings.Contains(extractText(t, p2), "could not read all children") {
			t.Fatalf("expected partial warning (empty page) in archive_page: %s", extractText(t, p2))
		}

		fake.mu.Lock()
		fake.failBlockChildren = true
		fake.mu.Unlock()
		p3, _ := h.CallTool(ctx, "notion_archive_page", map[string]any{"account": "workspace", "page_id": "pg_1"})
		if !strings.Contains(extractText(t, p3), "could not read all children") {
			t.Fatalf("expected read-failed warning in archive_page: %s", extractText(t, p3))
		}
	})

	t.Run("delete_block_lists_children_and_rejects_archived", func(t *testing.T) {
		t.Parallel()
		fake, srv := newLossTestServer(t)
		h, err := mcptest.NewHarness(ctx, srv)
		if err != nil {
			t.Fatalf("NewHarness: %v", err)
		}
		defer func() { _ = h.Close() }()

		// Refuses already-archived block.
		archRes, err := h.CallTool(ctx, "notion_delete_block", map[string]any{
			"account": "workspace", "block_id": "blk_archived",
		})
		if err != nil || !archRes.IsError {
			t.Fatal("expected error deleting already-archived block")
		}

		// Lists child blocks (including child without text or ID).
		fake.mu.Lock()
		fake.blockChildrenSet = true
		fake.blockChildrenOverride = []map[string]any{
			{"id": "child_1", "type": "bulleted_list_item", "bulleted_list_item": map[string]any{"rich_text": []map[string]any{{"plain_text": "Item filho"}}}},
			{"type": "divider"},
		}
		fake.mu.Unlock()
		okRes, err := h.CallTool(ctx, "notion_delete_block", map[string]any{
			"account": "workspace", "block_id": "blk_1",
		})
		if err != nil || okRes.IsError {
			t.Fatalf("delete_block preview failed: %v", err)
		}
		if !strings.Contains(extractText(t, okRes), "Item filho") {
			t.Fatalf("expected child block text in delete_block preview:\n%s", extractText(t, okRes))
		}

		// Empty children, partial children (with and without items), and failed children read.
		fake.mu.Lock()
		fake.blockChildrenHasMore = true
		fake.mu.Unlock()
		d1, _ := h.CallTool(ctx, "notion_delete_block", map[string]any{"account": "workspace", "block_id": "blk_1"})
		if !strings.Contains(extractText(t, d1), "could not read all children") {
			t.Fatalf("expected partial warning in delete_block: %s", extractText(t, d1))
		}

		fake.mu.Lock()
		fake.blockChildrenOverride = nil
		fake.mu.Unlock()
		d2, _ := h.CallTool(ctx, "notion_delete_block", map[string]any{"account": "workspace", "block_id": "blk_1"})
		if !strings.Contains(extractText(t, d2), "could not read all children") {
			t.Fatalf("expected partial warning (empty) in delete_block: %s", extractText(t, d2))
		}

		fake.mu.Lock()
		fake.blockChildrenHasMore = false
		fake.mu.Unlock()
		dNone, _ := h.CallTool(ctx, "notion_delete_block", map[string]any{"account": "workspace", "block_id": "blk_1"})
		if !strings.Contains(extractText(t, dNone), "Child blocks deleted together: none") {
			t.Fatalf("expected none when complete and empty in delete_block: %s", extractText(t, dNone))
		}

		fake.mu.Lock()
		fake.failBlockChildren = true
		fake.mu.Unlock()
		d3, _ := h.CallTool(ctx, "notion_delete_block", map[string]any{"account": "workspace", "block_id": "blk_1"})
		if !strings.Contains(extractText(t, d3), "could not read all children") {
			t.Fatalf("expected read-failed warning in delete_block: %s", extractText(t, d3))
		}

		// Non-object payload and non-object result item in FetchBlockContents.
		fake.mu.Lock()
		fake.failBlockChildren = false
		fake.rawBlockChildrenData = json.RawMessage(`["not-object"]`)
		fake.mu.Unlock()
		d4, _ := h.CallTool(ctx, "notion_delete_block", map[string]any{"account": "workspace", "block_id": "blk_1"})
		if !strings.Contains(extractText(t, d4), "could not read all children") {
			t.Fatalf("expected warning on non-object children payload: %s", extractText(t, d4))
		}

		fake.mu.Lock()
		fake.rawBlockChildrenData = json.RawMessage(`{"results":["not-object"],"has_more":false}`)
		fake.mu.Unlock()
		d5, _ := h.CallTool(ctx, "notion_delete_block", map[string]any{"account": "workspace", "block_id": "blk_1"})
		if !strings.Contains(extractText(t, d5), "Child blocks deleted together: none") {
			t.Fatalf("expected none when only non-object items skipped: %s", extractText(t, d5))
		}
	})

	t.Run("rejects_changed_preview_when_markdown_content_changes", func(t *testing.T) {
		t.Parallel()
		fake, srv := newLossTestServer(t)
		mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
			Tool: "notion_update_page_markdown",
			Arguments: map[string]any{
				"account":  "workspace",
				"page_id":  "pg_1",
				"markdown": "# Novo Texto",
			},
			Mutate: func() {
				fake.mu.Lock()
				fake.markdownOverride = "# Roadmap Q1\n\n- Alguem editou este paragrafo antes da confirmacao"
				fake.mu.Unlock()
			},
			VerifyNotExecuted: func() {
				assertSlugNotExecuted(t, fake, "NOTION_UPDATE_PAGE_MARKDOWN")
			},
		})
	})

	t.Run("rejects_changed_preview_when_archive_subpages_change", func(t *testing.T) {
		t.Parallel()
		fake, srv := newLossTestServer(t)
		mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
			Tool: "notion_archive_page",
			Arguments: map[string]any{
				"account": "workspace",
				"page_id": "pg_1",
			},
			Mutate: func() {
				fake.mu.Lock()
				fake.blockChildrenSet = true
				fake.blockChildrenOverride = []map[string]any{
					{"id": "sub_new", "type": "child_page", "child_page": map[string]any{"title": "Nova Subpagina Adicionada"}},
				}
				fake.mu.Unlock()
			},
			VerifyNotExecuted: func() {
				assertSlugNotExecuted(t, fake, "NOTION_ARCHIVE_NOTION_PAGE")
			},
		})
	})

	t.Run("rejects_changed_preview_when_delete_block_children_change", func(t *testing.T) {
		t.Parallel()
		fake, srv := newLossTestServer(t)
		mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
			Tool: "notion_delete_block",
			Arguments: map[string]any{
				"account":  "workspace",
				"block_id": "blk_1",
			},
			Mutate: func() {
				fake.mu.Lock()
				fake.blockChildrenSet = true
				fake.blockChildrenOverride = []map[string]any{
					{"id": "blk_child_new", "type": "paragraph", "paragraph": map[string]any{"rich_text": []map[string]any{{"plain_text": "Filho adicionado depois da previa"}}}},
				}
				fake.mu.Unlock()
			},
			VerifyNotExecuted: func() {
				assertSlugNotExecuted(t, fake, "NOTION_DELETE_BLOCK")
			},
		})
	})
}

// TestWriteValidationResponseIDsAndPartialAppend verifies R9:
//   - create_database_item validates title_name against database schema (refusing
//     with the real title property name when mismatched, and refusing archived/no-title DBs);
//   - create_page verifies destination accepts the page (refusing archived parent
//     or database without a title property);
//   - write responses without ID or with mismatched ID return uncertain_outcome
//     (never created, moved, or duplicated);
//   - append_content failing partway reports how many blocks were already appended.
func TestWriteValidationResponseIDsAndPartialAppend(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	extractToken := func(t *testing.T, text string) string {
		t.Helper()
		var p struct {
			ConfirmToken string `json:"confirm_token"`
		}
		if err := json.Unmarshal([]byte(text), &p); err != nil || p.ConfirmToken == "" {
			t.Fatalf("expected confirm_token in %s", text)
		}
		return p.ConfirmToken
	}

	t.Run("create_database_item_validates_title_name_and_db_state", func(t *testing.T) {
		t.Parallel()
		_, srv := newLossTestServer(t)
		h, err := mcptest.NewHarness(ctx, srv)
		if err != nil {
			t.Fatalf("NewHarness: %v", err)
		}
		defer func() { _ = h.Close() }()

		// Wrong title_name (or non-title property "Status") refused with correct name "Nome".
		for _, badTitle := range []string{"Name", "Status"} {
			res, callErr := h.CallTool(ctx, "notion_create_database_item", map[string]any{
				"account": "workspace", "database_id": "db_1", "title_name": badTitle, "title_value": "Item",
			})
			if callErr != nil || !res.IsError {
				t.Fatalf("expected invalid_argument for title_name=%q", badTitle)
			}
			txt := extractText(t, res)
			if !strings.Contains(txt, "Nome") {
				t.Fatalf("expected error to suggest real title property 'Nome': %s", txt)
			}
		}

		// Archived database refused.
		archRes, _ := h.CallTool(ctx, "notion_create_database_item", map[string]any{
			"account": "workspace", "database_id": "db_archived", "title_name": "Nome", "title_value": "Item",
		})
		if !archRes.IsError {
			t.Fatal("expected error for archived database")
		}

		// Database with no title property refused.
		noTitleRes, _ := h.CallTool(ctx, "notion_create_database_item", map[string]any{
			"account": "workspace", "database_id": "db_no_title", "title_name": "Status", "title_value": "Item",
		})
		if !noTitleRes.IsError {
			t.Fatal("expected error for database without title property")
		}
	})

	t.Run("create_page_verifies_destination_accepts_page", func(t *testing.T) {
		t.Parallel()
		_, srv := newLossTestServer(t)
		h, err := mcptest.NewHarness(ctx, srv)
		if err != nil {
			t.Fatalf("NewHarness: %v", err)
		}
		defer func() { _ = h.Close() }()

		// Archived page destination refused.
		r1, _ := h.CallTool(ctx, "notion_create_page", map[string]any{
			"account": "workspace", "parent_id": "pg_archived", "title": "Nova",
		})
		if !r1.IsError {
			t.Fatal("expected error creating page under archived page")
		}

		// Archived database destination refused.
		r2, _ := h.CallTool(ctx, "notion_create_page", map[string]any{
			"account": "workspace", "parent_id": "db_archived", "title": "Nova",
		})
		if !r2.IsError {
			t.Fatal("expected error creating page under archived database")
		}

		// Database without title property refused.
		r3, _ := h.CallTool(ctx, "notion_create_page", map[string]any{
			"account": "workspace", "parent_id": "db_no_title", "title": "Nova",
		})
		if !r3.IsError {
			t.Fatal("expected error creating page under database without title property")
		}
	})

	t.Run("missing_or_mismatched_write_ids_return_uncertain_outcome", func(t *testing.T) {
		t.Parallel()
		fake, srv := newLossTestServer(t)
		h, err := mcptest.NewHarness(ctx, srv)
		if err != nil {
			t.Fatalf("NewHarness: %v", err)
		}
		defer func() { _ = h.Close() }()

		confirmExpectUncertain := func(tool string, args map[string]any) {
			t.Helper()
			prev, callErr := h.CallTool(ctx, tool, args)
			if callErr != nil || prev.IsError {
				t.Fatalf("%s preview failed: %v %s", tool, callErr, extractText(t, prev))
			}
			tok := extractToken(t, extractText(t, prev))
			execArgs := make(map[string]any, len(args)+1)
			for k, v := range args {
				execArgs[k] = v
			}
			execArgs["confirm_token"] = tok
			res, callErr := h.CallTool(ctx, tool, execArgs)
			if callErr != nil || !res.IsError {
				t.Fatalf("%s expected uncertain_outcome error, got success: %s", tool, extractText(t, res))
			}
			if !strings.Contains(extractText(t, res), "uncertain_outcome") {
				t.Fatalf("%s expected uncertain_outcome, got: %s", tool, extractText(t, res))
			}
		}

		// Empty write responses across create_page, create_database_item, create_comment, duplicate_page, move_page, append_content.
		fake.mu.Lock()
		fake.emptyWriteResp = true
		fake.mu.Unlock()
		confirmExpectUncertain("notion_create_page", map[string]any{"account": "workspace", "parent_id": "pg_root", "title": "X"})
		confirmExpectUncertain("notion_create_database_item", map[string]any{"account": "workspace", "database_id": "db_1", "title_name": "Nome", "title_value": "X"})
		confirmExpectUncertain("notion_create_comment", map[string]any{"account": "workspace", "parent_page_id": "pg_1", "text": "Hi"})
		confirmExpectUncertain("notion_duplicate_page", map[string]any{"account": "workspace", "page_id": "pg_1", "parent_id": "pg_dest"})
		confirmExpectUncertain("notion_move_page", map[string]any{"account": "workspace", "page_id": "pg_1", "parent": "pg_dest"})
		confirmExpectUncertain("notion_append_content", map[string]any{"account": "workspace", "parent_id": "pg_1", "text": "Ola"})

		// Mismatched write IDs on duplicate_page (returns source ID) and move_page (returns other ID).
		fake.mu.Lock()
		fake.emptyWriteResp = false
		fake.mismatchWriteID = "pg_1"
		fake.mu.Unlock()
		confirmExpectUncertain("notion_duplicate_page", map[string]any{"account": "workspace", "page_id": "pg_1", "parent_id": "pg_dest"})

		fake.mu.Lock()
		fake.mismatchWriteID = "pg_wrong_other"
		fake.mu.Unlock()
		confirmExpectUncertain("notion_move_page", map[string]any{"account": "workspace", "page_id": "pg_1", "parent": "pg_dest"})
	})

	t.Run("append_content_partial_failure_reports_appended_count", func(t *testing.T) {
		t.Parallel()
		fake := newFakeNotionServer()
		t.Cleanup(fake.Close)

		reg := notionmcp.NewAccountRegistry(notionmcp.WithCustomHosts())
		if err := reg.Register("local", notionmcp.Account{
			Alias:              "workspace",
			Label:              "Notion Equipe",
			APIKey:             composio.NewSecret("cmp_test_key"),
			UserID:             "user_alice",
			ConnectedAccountID: "ca_alice_notion",
			BaseURL:            fake.URL(),
		}); err != nil {
			t.Fatalf("Register: %v", err)
		}

		var appendTool sdkmcp.Tool
		for _, tool := range notionmcp.Module(reg).Tools {
			if tool.Name == "append_content" {
				appendTool = tool
				break
			}
		}
		if appendTool.Handler == nil {
			t.Fatal("append_content tool not found")
		}

		fake.mu.Lock()
		fake.failAppendOnCall = 2
		fake.mu.Unlock()

		// 101 chunks (each 2000 ASCII chars) triggers 2 batches (100 + 1); fail on batch 2.
		hugeText := strings.Repeat("a", 2000*101)
		args := map[string]any{
			"account": "workspace", "parent_id": "pg_1", "text": hugeText,
		}
		raw, _ := json.Marshal(args)
		_, err := appendTool.Handler(ctx, sdkmcp.ToolCall{
			Tool:         "notion_append_content",
			Module:       "notion",
			Account:      "workspace",
			RawArguments: raw,
			Arguments:    args,
			Identity:     auth.Identity{Subject: "local", Method: auth.MethodEnv},
		})
		if err == nil {
			t.Fatal("expected partial failure error, got nil")
		}
		if !strings.Contains(err.Error(), "100 block(s) were already appended") || !strings.Contains(err.Error(), "uncertain_outcome") {
			t.Fatalf("expected partial append count and uncertain_outcome in error: %v", err)
		}
	})
}
