package notionmcp_test

import (
	"strings"
	"testing"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// TestDestinationByNameBeforeAfterAndPublicWarnings verifies destination name
// resolution (page and database), before/after parent display in move_page,
// rejection of mismatched or unreadable destinations, prominent public_url
// warnings across all write tools, and create_comment discussion previews.
func TestDestinationByNameBeforeAfterAndPublicWarnings(t *testing.T) {
	t.Parallel()

	fake := newFakeNotionServer()
	defer fake.Close()

	h := newTestHarness(
		t, fake, "Notion Equipe",
		[]sdkmcp.Option{sdkmcp.AllowWrite(), sdkmcp.WithAllGroups()},
	)

	// 1. create_page resolves page destination and database destination by name.
	res := callTool(t, h, "notion_create_page", map[string]any{
		"parent_id": "pg_root",
		"title":     "Nova Pagina",
	})
	if res.isError || !strings.Contains(res.text, "Hub Principal") {
		t.Fatalf("expected destination page title in create_page preview, isError=%v got: %s", res.isError, res.text)
	}

	res = callTool(t, h, "notion_create_page", map[string]any{
		"parent_id": "db_1",
		"title":     "Nova Linha",
	})
	if res.isError || !strings.Contains(res.text, "Projetos 2027") {
		t.Fatalf("expected destination database title in create_page preview, isError=%v got: %s", res.isError, res.text)
	}

	// 2. duplicate_page shows source name and destination name.
	res = callTool(t, h, "notion_duplicate_page", map[string]any{
		"page_id":   "pg_1",
		"parent_id": "pg_dest",
	})
	if res.isError || !strings.Contains(res.text, "Arquivo 2027") {
		t.Fatalf("expected destination title in duplicate_page preview, isError=%v got: %s", res.isError, res.text)
	}

	// 3. move_page shows current location (before) and new destination (after).
	res = callTool(t, h, "notion_move_page", map[string]any{
		"page_id": "pg_1",
		"parent":  "pg_dest",
	})
	if res.isError || !strings.Contains(res.text, "Hub Principal") || !strings.Contains(res.text, "Arquivo 2027") {
		t.Fatalf("expected before (Hub Principal) and after (Arquivo 2027) in move_page preview, isError=%v got: %s", res.isError, res.text)
	}

	// move_page when current parent is workspace.
	fake.mu.Lock()
	fake.parentByPageID["pg_1"] = map[string]any{"type": "workspace", "workspace": true}
	fake.mu.Unlock()
	res = callTool(t, h, "notion_move_page", map[string]any{
		"page_id": "pg_1",
		"parent":  "pg_dest",
	})
	if res.isError || !strings.Contains(res.text, "Current parent: workspace") {
		t.Fatalf("expected workspace current parent in move_page preview, isError=%v out=%s", res.isError, res.text)
	}

	// move_page when current parent is unreadable still shows fallback with ID.
	fake.mu.Lock()
	fake.parentByPageID["pg_1"] = map[string]any{"type": "page_id", "page_id": "pg_hidden"}
	fake.unreadableIDs["pg_hidden"] = true
	fake.mu.Unlock()
	res = callTool(t, h, "notion_move_page", map[string]any{
		"page_id": "pg_1",
		"parent":  "pg_dest",
	})
	if res.isError || !strings.Contains(res.text, "name unavailable") {
		t.Fatalf("expected name unavailable fallback for unreadable current parent, isError=%v out=%s", res.isError, res.text)
	}

	// Restore pg_1 parent.
	fake.mu.Lock()
	fake.parentByPageID["pg_1"] = map[string]any{"type": "page_id", "page_id": "pg_root"}
	fake.mu.Unlock()

	// 4. Destination ID mismatch refused in create_page, duplicate_page, move_page.
	fake.mu.Lock()
	fake.mismatchIDByReq["pg_dest"] = "pg_other_999"
	fake.mu.Unlock()
	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"notion_create_page", map[string]any{"parent_id": "pg_dest", "title": "X"}},
		{"notion_duplicate_page", map[string]any{"page_id": "pg_1", "parent_id": "pg_dest"}},
		{"notion_move_page", map[string]any{"page_id": "pg_1", "parent": "pg_dest"}},
	} {
		r := callTool(t, h, tc.tool, tc.args)
		if !r.isError || !strings.Contains(r.text, "instead of requested") {
			t.Fatalf("%s: expected destination ID mismatch rejection, isError=%v out=%s", tc.tool, r.isError, r.text)
		}
	}
	fake.mu.Lock()
	delete(fake.mismatchIDByReq, "pg_dest")
	fake.mu.Unlock()

	// 5. Unreadable destination refused in create_page, duplicate_page, move_page.
	fake.mu.Lock()
	fake.unreadableIDs["pg_missing"] = true
	fake.mu.Unlock()
	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"notion_create_page", map[string]any{"parent_id": "pg_missing", "title": "X"}},
		{"notion_duplicate_page", map[string]any{"page_id": "pg_1", "parent_id": "pg_missing"}},
		{"notion_move_page", map[string]any{"page_id": "pg_1", "parent": "pg_missing"}},
	} {
		r := callTool(t, h, tc.tool, tc.args)
		if !r.isError {
			t.Fatalf("%s: expected unreadable destination rejection, isError=%v out=%s", tc.tool, r.isError, r.text)
		}
	}

	// 6. Public URL warnings across create_page, append_content, update_page_markdown,
	// create_database_item, duplicate_page, move_page, and create_comment.
	fake.mu.Lock()
	fake.publicURLByID["pg_root"] = "https://acme.notion.site/hub-publico"
	fake.publicURLByID["pg_1"] = "https://acme.notion.site/roadmap-q1"
	fake.publicURLByID["db_1"] = "https://acme.notion.site/projetos-2027"
	fake.mu.Unlock()

	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"notion_create_page", map[string]any{"parent_id": "pg_root", "title": "Publico"}},
		{"notion_append_content", map[string]any{"parent_id": "pg_1", "text": "Nota publica"}},
		{"notion_update_page_markdown", map[string]any{"page_id": "pg_1", "markdown": "# Publico"}},
		{"notion_create_database_item", map[string]any{"database_id": "db_1", "title_name": "Nome", "title_value": "Item Publico"}},
		{"notion_duplicate_page", map[string]any{"page_id": "pg_1", "parent_id": "pg_root"}},
		{"notion_duplicate_page", map[string]any{"page_id": "pg_1", "parent_id": "pg_dest"}},
		{"notion_move_page", map[string]any{"page_id": "pg_1", "parent": "pg_root"}},
		{"notion_move_page", map[string]any{"page_id": "pg_1", "parent": "pg_dest"}},
		{"notion_create_comment", map[string]any{"parent_page_id": "pg_1", "text": "Comentario publico"}},
	} {
		r := callTool(t, h, tc.tool, tc.args)
		if r.isError || !strings.Contains(r.text, "visible on the internet") {
			t.Fatalf("%s: expected prominent public_url warning, isError=%v got: %s", tc.tool, r.isError, r.text)
		}
	}

	// 7. create_comment by discussion_id: with parent_page_id shows thread snippet;
	// unknown discussion_id on page emits warning; discussion_id alone emits prominent warning.
	res = callTool(t, h, "notion_create_comment", map[string]any{
		"parent_page_id": "pg_1",
		"discussion_id":  "disc_1",
		"text":           "Concordo!",
	})
	if res.isError || !strings.Contains(res.text, "Revisado!") {
		t.Fatalf("expected discussion thread snippet in create_comment preview, isError=%v out=%s", res.isError, res.text)
	}

	res = callTool(t, h, "notion_create_comment", map[string]any{
		"parent_page_id": "pg_1",
		"discussion_id":  "disc_unknown",
		"text":           "Oi",
	})
	if res.isError || !strings.Contains(res.text, "Could not verify discussion") {
		t.Fatalf("expected warning for unverified discussion on page, isError=%v out=%s", res.isError, res.text)
	}

	res = callTool(t, h, "notion_create_comment", map[string]any{
		"discussion_id": "disc_1",
		"text":          "Resposta sem parent_page_id",
	})
	if res.isError || !strings.Contains(res.text, "does not allow reading a discussion by discussion_id alone") {
		t.Fatalf("expected prominent warning when commenting by discussion_id alone, isError=%v out=%s", res.isError, res.text)
	}
}
