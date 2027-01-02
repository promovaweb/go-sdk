package notionmcp_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	notion "github.com/promovaweb/go-sdk/connectors/composio/notion"
	notionmcp "github.com/promovaweb/go-sdk/connectors/composio/notion/mcp"
)

// TestOperationCatalogExhaustiveAndContract verifies by reflection that every
// exported API and helper method on *notion.Client appears in
// OperationCatalog(), and runs mcptest.AssertCatalogContract.
func TestOperationCatalogExhaustiveAndContract(t *testing.T) {
	t.Parallel()

	ctxType := reflect.TypeOf((*context.Context)(nil)).Elem()
	clientType := reflect.TypeOf((*notion.Client)(nil))
	var discovered []string
	for m := range clientType.NumMethod() {
		method := clientType.Method(m)
		if !method.IsExported() {
			continue
		}
		if method.Type.NumIn() < 2 || !method.Type.In(1).Implements(ctxType) {
			continue
		}
		discovered = append(discovered, "Client."+method.Name)
	}
	if len(discovered) != 67 {
		t.Fatalf("expected 67 exported *notion.Client API/helper methods, discovered %d", len(discovered))
	}

	rawCat := notionmcp.OperationCatalog()
	entries := make([]mcptest.CatalogEntry, 0, len(rawCat))
	for _, e := range rawCat {
		if e.Status == notionmcp.StatusExcluded {
			entries = append(entries, mcptest.CatalogEntry{
				Operation:      e.SDKMethod,
				ExcludedReason: e.Reason,
			})
			continue
		}
		entries = append(entries, mcptest.CatalogEntry{
			Operation: e.SDKMethod,
			Group:     e.Group,
			Tool:      e.ToolName,
		})
	}

	rec := &mcptest.RequestRecorder{}
	inner := newFakeNotionServer()
	defer inner.Close()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec.Record(r.Method, r.URL.Path)
		inner.handle(w, r)
	}))
	defer ts.Close()

	reg := notionmcp.NewAccountRegistry(notionmcp.WithCustomHosts())
	if err := reg.Register("local", notionmcp.Account{
		Alias:              "workspace",
		Label:              "Notion Equipe",
		APIKey:             composio.NewSecret("ak_local_test"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_notion",
		BaseURL:            ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	srv, err := notionmcp.NewServer(
		reg,
		[]sdkmcp.Option{
			sdkmcp.AllowWrite(),
			sdkmcp.AllowDelete(),
			sdkmcp.WithAllGroups(),
			sdkmcp.WithGroups("archive"),
		},
		notionmcp.WithArchive(),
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
		"Client.WhoAmI":                  {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/NOTION_WHO_AM_I"},
		"Client.Search":                  {Arguments: map[string]any{"query": "Roadmap"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/NOTION_SEARCH_NOTION_PAGE"},
		"Client.SearchPages":             {Arguments: map[string]any{"query": "Roadmap"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/NOTION_SEARCH_NOTION_PAGE"},
		"Client.RetrievePage":            {Arguments: map[string]any{"page_id": "pg_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/NOTION_RETRIEVE_PAGE"},
		"Client.GetPageMarkdown":         {Arguments: map[string]any{"page_id": "pg_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/NOTION_GET_PAGE_MARKDOWN"},
		"Client.FetchBlockContents":      {Arguments: map[string]any{"block_id": "pg_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/NOTION_FETCH_BLOCK_CONTENTS"},
		"Client.FetchDatabase":           {Arguments: map[string]any{"database_id": "db_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/NOTION_FETCH_DATABASE"},
		"Client.QueryDatabaseSimple":     {Arguments: map[string]any{"database_id": "db_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/NOTION_QUERY_DATABASE"},
		"Client.QueryDatabase":           {Arguments: map[string]any{"database_id": "db_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/NOTION_QUERY_DATABASE"},
		"Client.QueryDatabaseWithFilter": {Arguments: map[string]any{"database_id": "db_1", "filter_property": "Status", "filter_property_type": "select", "filter_operator": "equals", "filter_value": "Ativo"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/NOTION_QUERY_DATABASE_WITH_FILTER"},
		"Client.FetchComments":           {Arguments: map[string]any{"page_id": "pg_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/NOTION_FETCH_COMMENTS"},
		"Client.ListUsers":               {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/NOTION_LIST_USERS"},
		"Client.CreateMarkdownPage":      {Arguments: map[string]any{"parent_id": "pg_1", "title": "Nova"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/NOTION_CREATE_NOTION_PAGE", Confirmed: true},
		"Client.CreatePage":              {Arguments: map[string]any{"parent_id": "pg_1", "title": "Nova"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/NOTION_CREATE_NOTION_PAGE", Confirmed: true},
		"Client.AppendContent":           {Arguments: map[string]any{"parent_id": "pg_1", "text": "Ola"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/NOTION_APPEND_TEXT_BLOCKS", Confirmed: true},
		"Client.AppendTextBlocks":        {Arguments: map[string]any{"parent_id": "pg_1", "text": "Ola"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/NOTION_APPEND_TEXT_BLOCKS", Confirmed: true},
		"Client.UpdatePageMarkdown":      {Arguments: map[string]any{"page_id": "pg_1", "markdown": "# Novo"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/NOTION_UPDATE_PAGE_MARKDOWN", Confirmed: true},
		"Client.CreateDatabaseItem":      {Arguments: map[string]any{"database_id": "db_1", "title_name": "Nome", "title_value": "Item"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/NOTION_INSERT_ROW_DATABASE", Confirmed: true},
		"Client.InsertRow":               {Arguments: map[string]any{"database_id": "db_1", "title_name": "Nome", "title_value": "Item"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/NOTION_INSERT_ROW_DATABASE", Confirmed: true},
		"Client.CreateComment":           {Arguments: map[string]any{"parent_page_id": "pg_1", "text": "Ok"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/NOTION_CREATE_COMMENT", Confirmed: true},
		"Client.DuplicatePage":           {Arguments: map[string]any{"page_id": "pg_1", "parent_id": "pg_root"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/NOTION_DUPLICATE_PAGE", Confirmed: true},
		"Client.MovePage":                {Arguments: map[string]any{"page_id": "pg_1", "parent": "pg_root"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/NOTION_MOVE_PAGE", Confirmed: true},
		"Client.ArchivePage":             {Arguments: map[string]any{"page_id": "pg_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/NOTION_ARCHIVE_NOTION_PAGE", Confirmed: true},
		"Client.DeleteBlock":             {Arguments: map[string]any{"block_id": "blk_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/NOTION_DELETE_BLOCK", Confirmed: true},
		"Client.FetchBlockMetadata":      {Arguments: map[string]any{"block_id": "blk_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/NOTION_FETCH_BLOCK_METADATA", Confirmed: true},
	}

	mcptest.AssertCatalogContract(ctx, t, h, mcptest.CatalogConfig{
		Discovered:       discovered,
		Catalog:          entries,
		Probes:           probes,
		ResetRequests:    rec.Reset,
		RecordedRequests: rec.Requests,
	})
}
