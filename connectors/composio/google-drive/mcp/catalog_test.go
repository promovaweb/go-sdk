package drivemcp_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	drive "github.com/promovaweb/go-sdk/connectors/composio/google-drive"
	drivemcp "github.com/promovaweb/go-sdk/connectors/composio/google-drive/mcp"
)

// TestOperationCatalogExhaustiveAndContract verifies by reflection that every
// exported context-taking method on *drive.Client is classified in
// OperationCatalog(), confirms ownership/sharing batch, webhook watch, and
// binary upload/download endpoints are excluded with objective reasons, and
// runs mcptest.AssertCatalogContract.
func TestOperationCatalogExhaustiveAndContract(t *testing.T) {
	t.Parallel()

	ctxType := reflect.TypeOf((*context.Context)(nil)).Elem()
	clientType := reflect.TypeOf((*drive.Client)(nil))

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
	if len(discovered) == 0 {
		t.Fatal("no exported context-taking methods discovered on *drive.Client")
	}

	rawCat := drivemcp.OperationCatalog()
	excludedByMethod := make(map[string]string)
	entries := make([]mcptest.CatalogEntry, 0, len(rawCat))
	for _, e := range rawCat {
		if e.ExcludedReason != "" {
			excludedByMethod[e.Method] = e.ExcludedReason
			entries = append(entries, mcptest.CatalogEntry{
				Operation:      e.Method,
				ExcludedReason: e.ExcludedReason,
			})
			continue
		}
		entries = append(entries, mcptest.CatalogEntry{
			Operation: e.Method,
			Group:     e.Group,
			Tool:      e.Tool,
		})
	}

	for _, mustExclude := range []string{
		"Client.CreatePermissionsBatch",
		"Client.WatchFile",
		"Client.WatchChanges",
		"Client.DeleteDrive",
		"Client.UploadFromURL",
	} {
		if reason := excludedByMethod[mustExclude]; reason == "" {
			t.Fatalf("expected %s to be excluded with an objective reason", mustExclude)
		}
	}

	rec := &mcptest.RequestRecorder{}
	inner := newFakeDriveServer(t, fullWriteFakeOverrides())
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec.Record(r.Method, r.URL.Path)
		inner.server.Config.Handler.ServeHTTP(w, r)
	}))
	defer ts.Close()

	reg := drivemcp.NewAccountRegistry(drivemcp.WithCustomHosts())
	if err := reg.Register("local", drivemcp.Account{
		Alias:              "trabalho",
		Label:              "Drive Trabalho",
		APIKey:             composio.NewSecret("ak_local"),
		UserID:             "usr_ana",
		ConnectedAccountID: "ca_drive_1",
		BaseURL:            ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	srv, err := drivemcp.NewServer(
		reg,
		[]sdkmcp.Option{
			sdkmcp.AllowWrite(),
			sdkmcp.AllowDelete(),
			sdkmcp.AllowBulkDestructive(),
			sdkmcp.WithAllGroups(),
			sdkmcp.WithGroups("files_write", "comments_write", "workspace_write", "sharing_write", "permanent_delete"),
		},
		drivemcp.WithSharing(),
		drivemcp.WithPermanentDelete(),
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
		"Client.GetAbout":                {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDRIVE_GET_ABOUT"},
		"Client.FindFile":                {Arguments: map[string]any{"q": "name contains 'Proposta'"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDRIVE_FIND_FILE"},
		"Client.FindFolder":              {Arguments: map[string]any{"name_contains": "Projetos"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDRIVE_FIND_FOLDER"},
		"Client.GetFileMetadata":         {Arguments: map[string]any{"file_id": "file_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDRIVE_GET_FILE_METADATA"},
		"Client.ListSharedDrives":        {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDRIVE_LIST_SHARED_DRIVES"},
		"Client.GetDrive":                {Arguments: map[string]any{"drive_id": "drv_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDRIVE_GET_DRIVE"},
		"Client.ListPermissions":         {Arguments: map[string]any{"file_id": "file_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDRIVE_LIST_PERMISSIONS"},
		"Client.ListComments":            {Arguments: map[string]any{"file_id": "file_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDRIVE_LIST_COMMENTS"},
		"Client.ListRevisions":           {Arguments: map[string]any{"file_id": "file_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDRIVE_LIST_REVISIONS"},
		"Client.GetDocument":             {Arguments: map[string]any{"document_id": "doc_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDRIVE_GET_DOCUMENT"},
		"Client.GetSpreadsheet":          {Arguments: map[string]any{"spreadsheet_id": "sheet_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDRIVE_GET_SPREADSHEET"},
		"Client.ReadSpreadsheetValues":   {Arguments: map[string]any{"spreadsheet_id": "sheet_1", "ranges": []any{"Resumo!A1:B2"}}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDRIVE_READ_SPREADSHEET_VALUES"},
		"Client.CreateFolder":            {Arguments: map[string]any{"name": "Nova Pasta"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDRIVE_CREATE_FOLDER", Confirmed: true},
		"Client.CreateFileFromText":      {Arguments: map[string]any{"file_name": "notas.txt", "text_content": "Texto"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDRIVE_CREATE_FILE_FROM_TEXT", Confirmed: true},
		"Client.UpdateFileMetadataPatch": {Arguments: map[string]any{"file_id": "file_1", "title": "Novo Nome"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDRIVE_UPDATE_FILE_METADATA_PATCH", Confirmed: true},
		"Client.MoveFile":                {Arguments: map[string]any{"file_id": "file_1", "destination_folder_id": "folder_2"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDRIVE_MOVE_FILE", Confirmed: true},
		"Client.TrashFile":               {Arguments: map[string]any{"file_id": "file_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDRIVE_TRASH_FILE", Confirmed: true},
		"Client.UntrashFile":             {Arguments: map[string]any{"file_id": "file_trashed"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDRIVE_UNTRASH_FILE", Confirmed: true},
		"Client.CreateComment":           {Arguments: map[string]any{"file_id": "file_1", "content": "Revisado"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDRIVE_CREATE_COMMENT", Confirmed: true},
		"Client.GetComment":              {Arguments: map[string]any{"file_id": "file_1", "comment_id": "cmt_1", "content": "Ok"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDRIVE_GET_COMMENT", Confirmed: true},
		"Client.CreateReply":             {Arguments: map[string]any{"file_id": "file_1", "comment_id": "cmt_1", "content": "Ok"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDRIVE_CREATE_REPLY", Confirmed: true},
		"Client.UpdateSpreadsheetValues": {Arguments: map[string]any{"spreadsheet_id": "sheet_1", "range": "A1:B1", "values": []any{[]any{"a", "b"}}}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDRIVE_UPDATE_SPREADSHEET_VALUES", Confirmed: true},
		"Client.CreatePermission":        {Arguments: map[string]any{"file_id": "file_1", "type": "user", "role": "reader", "email_address": "bob@example.com"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDRIVE_CREATE_PERMISSION", Confirmed: true},
		"Client.GetPermission":           {Arguments: map[string]any{"file_id": "file_1", "permission_id": "perm_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDRIVE_GET_PERMISSION", Confirmed: true},
		"Client.DeletePermission":        {Arguments: map[string]any{"file_id": "file_1", "permission_id": "perm_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDRIVE_DELETE_PERMISSION", Confirmed: true},
		"Client.DeleteFileOrFolder":      {Arguments: map[string]any{"file_id": "file_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDRIVE_GOOGLE_DRIVE_DELETE_FOLDER_OR_FILE_ACTION", Confirmed: true},
		"Client.EmptyTrash":              {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GOOGLEDRIVE_EMPTY_TRASH", Confirmed: true},
	}

	mcptest.AssertCatalogContract(ctx, t, h, mcptest.CatalogConfig{
		Discovered:       discovered,
		Catalog:          entries,
		Probes:           probes,
		ResetRequests:    rec.Reset,
		RecordedRequests: rec.Requests,
	})
}
