package docsmcp_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	docs "github.com/promovaweb/go-sdk/connectors/composio/google-docs"
	docsmcp "github.com/promovaweb/go-sdk/connectors/composio/google-docs/mcp"
)

// TestOperationCatalogExhaustiveAndContract verifies by reflection that every
// exported API and helper method on *docs.Client appears in OperationCatalog()
// and passes mcptest.AssertCatalogContract.
func TestOperationCatalogExhaustiveAndContract(t *testing.T) {
	t.Parallel()

	ctxType := reflect.TypeOf((*context.Context)(nil)).Elem()
	clientType := reflect.TypeOf((*docs.Client)(nil))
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
	if len(discovered) != 54 {
		t.Fatalf("expected 54 exported *docs.Client API/helper methods, discovered %d", len(discovered))
	}

	rawCat := docsmcp.OperationCatalog()
	entries := make([]mcptest.CatalogEntry, 0, len(rawCat))
	for _, e := range rawCat {
		if e.Status == docsmcp.StatusExcluded {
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
	inner := newFakeDocsServer()
	defer inner.Close()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec.Record(r.Method, r.URL.Path)
		inner.handle(w, r)
	}))
	defer ts.Close()

	reg := docsmcp.NewAccountRegistry(docsmcp.WithCustomHosts())
	if err := reg.Register("local", docsmcp.Account{
		Alias:              "work",
		Label:              "Work Docs",
		APIKey:             composio.NewSecret("ak_local_test"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_docs",
		BaseURL:            ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	srv, err := docsmcp.NewServer(
		reg,
		[]sdkmcp.Option{
			sdkmcp.AllowWrite(),
			sdkmcp.AllowDelete(),
			sdkmcp.WithAllGroups(),
			sdkmcp.WithGroups("overwrite", "delete"),
		},
		docsmcp.WithOverwrite(),
		docsmcp.WithDelete(),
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
		"Client.SearchDocuments":        {Arguments: map[string]any{"query": "Proposta"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDOCS_SEARCH_DOCUMENTS"},
		"Client.GetDocument":            {Arguments: map[string]any{"document_id": "doc_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDOCS_GET_DOCUMENT_BY_ID"},
		"Client.GetDocumentPlaintext":   {Arguments: map[string]any{"document_id": "doc_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDOCS_GET_DOCUMENT_PLAINTEXT"},
		"Client.GetDocumentEndIndex":    {Arguments: map[string]any{"document_id": "doc_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDOCS_GET_DOCUMENT_END_INDEX"},
		"Client.GetDriveFileMetadata":   {Arguments: map[string]any{"file_id": "doc_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDOCS_GET_DOCS_DRIVE_FILE_METADATA"},
		"Client.ListDrivePermissions":   {Arguments: map[string]any{"file_id": "doc_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDOCS_LIST_DRIVE_ITEM_PERMISSIONS"},
		"Client.GetSpreadsheetValues":   {Arguments: map[string]any{"spreadsheet_id": "sheet_1", "range": "A1:B2"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDOCS_GET_DOCS_SPREADSHEET_VALUES"},
		"Client.ListSpreadsheetCharts":  {Arguments: map[string]any{"spreadsheet_id": "sheet_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDOCS_LIST_SPREADSHEET_CHARTS"},
		"Client.CreateDocument":         {Arguments: map[string]any{"title": "Novo Doc"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDOCS_CREATE_DOCUMENT", Confirmed: true},
		"Client.CreateDocumentMarkdown": {Arguments: map[string]any{"title": "Novo Doc MD", "text": "# Titulo", "is_markdown": true}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDOCS_CREATE_DOCUMENT_MARKDOWN", Confirmed: true},
		"Client.CopyDocument":           {Arguments: map[string]any{"document_id": "doc_1", "title": "Copia"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDOCS_COPY_DOCUMENT", Confirmed: true},
		"Client.InsertText":             {Arguments: map[string]any{"document_id": "doc_1", "insertion_index": 1, "text": "Ola"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDOCS_INSERT_TEXT_ACTION", Confirmed: true},
		"Client.ReplaceAllText":         {Arguments: map[string]any{"document_id": "doc_1", "find_text": "Hello", "replace_text": "Olá"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDOCS_REPLACE_ALL_TEXT", Confirmed: true},
		"Client.CreateTab":              {Arguments: map[string]any{"document_id": "doc_1", "title": "Nova Aba"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDOCS_CREATE_TAB", Confirmed: true},
		"Client.UpdateDocumentMarkdown": {Arguments: map[string]any{"document_id": "doc_1", "new_markdown_text": "# Novo"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDOCS_UPDATE_DOCUMENT_MARKDOWN", Confirmed: true},
		"Client.DeleteContentRange":     {Arguments: map[string]any{"document_id": "doc_1", "start_index": 1, "end_index": 5}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDOCS_DELETE_CONTENT_RANGE", Confirmed: true},
		"Client.DeleteTab":              {Arguments: map[string]any{"document_id": "doc_1", "tab_id": "t.0"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDOCS_DELETE_TAB", Confirmed: true},
		"Client.DeleteHeader":           {Arguments: map[string]any{"document_id": "doc_1", "header_id": "kix.hdr1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDOCS_DELETE_HEADER", Confirmed: true},
		"Client.DeleteFooter":           {Arguments: map[string]any{"document_id": "doc_1", "footer_id": "kix.ftr1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDOCS_DELETE_FOOTER", Confirmed: true},
	}

	mcptest.AssertCatalogContract(ctx, t, h, mcptest.CatalogConfig{
		Discovered:       discovered,
		Catalog:          entries,
		Probes:           probes,
		ResetRequests:    rec.Reset,
		RecordedRequests: rec.Requests,
	})
}
