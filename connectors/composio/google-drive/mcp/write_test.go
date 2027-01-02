package drivemcp_test

import (
	"context"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	drivemcp "github.com/promovaweb/go-sdk/connectors/composio/google-drive/mcp"
)

// newWriteServer creates an *sdkmcp.Server with all write groups and isolated
// groups enabled for testing confirmation, previews, and error handling.
func newWriteServer(t *testing.T, f *fakeDriveServer) *sdkmcp.Server {
	t.Helper()
	reg := drivemcp.NewAccountRegistry(drivemcp.WithCustomHosts())
	if err := reg.Register("local", drivemcp.Account{
		Alias:              "principal",
		Label:              "Drive Ana",
		APIKey:             composio.NewSecret("cmp_test_key"),
		UserID:             "usr_ana",
		ConnectedAccountID: "ca_drive_1",
		BaseURL:            f.server.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	srv, err := drivemcp.NewServer(reg, []sdkmcp.Option{
		sdkmcp.WithPermissions(sdkmcp.Permissions{
			Read:            true,
			Write:           true,
			Delete:          true,
			BulkDestructive: true,
		}),
		sdkmcp.WithGroups("files_write", "comments_write", "workspace_write", "sharing_write", "permanent_delete"),
		sdkmcp.WithIncludeDefault(),
	}, drivemcp.WithSharing(), drivemcp.WithPermanentDelete())
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	return srv
}

// TestIsolatedGroupsDisabledByDefault proves that sharing_write and
// permanent_delete tools are never registered even with WithAllGroups() unless
// WithSharing() and WithPermanentDelete() are explicitly passed.
func TestIsolatedGroupsDisabledByDefault(t *testing.T) {
	t.Parallel()

	f := newFakeDriveServer(t, nil)
	reg := drivemcp.NewAccountRegistry(drivemcp.WithCustomHosts())
	if err := reg.Register("local", drivemcp.Account{
		Alias:              "principal",
		APIKey:             composio.NewSecret("cmp_test_key"),
		UserID:             "usr_ana",
		ConnectedAccountID: "ca_drive_1",
		BaseURL:            f.server.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	srv, err := drivemcp.NewServer(reg, []sdkmcp.Option{
		sdkmcp.WithPermissions(sdkmcp.Permissions{Read: true, Write: true, Delete: true, BulkDestructive: true}),
		sdkmcp.WithAllGroups(),
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	h, err := mcptest.NewHarness(context.Background(), srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	tools, err := h.ListTools(context.Background())
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	mcptest.AssertAllToolsAnnotated(t, tools)
	for _, tl := range tools {
		if strings.Contains(tl.Name, "permission") && tl.Name != "google_drive_list_permissions" {
			t.Fatalf("isolated sharing tool %q exposed without WithSharing()", tl.Name)
		}
		if strings.Contains(tl.Name, "delete_file_permanently") || strings.Contains(tl.Name, "empty_trash") {
			t.Fatalf("isolated delete tool %q exposed without WithPermanentDelete()", tl.Name)
		}
	}
}

// TestWriteGroupsRejectChangedPreviewAndShowFullElicitation proves both
// AssertRejectsChangedPreview (v0.3.0) and AssertElicitationShowsFullPreview
// (v0.3.1) across every write group: files_write, comments_write,
// workspace_write, sharing_write, and permanent_delete.
func TestWriteGroupsRejectChangedPreviewAndShowFullElicitation(t *testing.T) {
	t.Parallel()

	var fileName atomic.Value
	fileName.Store("Contrato v1")
	var sheetTitle atomic.Value
	sheetTitle.Store("Financeiro v1")
	var permRole atomic.Value
	permRole.Store("reader")
	var writeCalls atomic.Int32

	f := newFakeDriveServer(t, map[string]func(map[string]any) (int, any){
		"GOOGLEDRIVE_GET_FILE_METADATA": func(args map[string]any) (int, any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data": map[string]any{
					"id":          args["fileId"],
					"name":        fileName.Load().(string),
					"mimeType":    "application/vnd.google-apps.document",
					"description": "Descricao antiga",
					"size":        "2048",
					"trashed":     false,
					"parents":     []string{"folder_old"},
				},
			}
		},
		"GOOGLEDRIVE_GET_SPREADSHEET": func(args map[string]any) (int, any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data": map[string]any{
					"spreadsheetId": args["spreadsheet_id"],
					"properties":    map[string]any{"title": sheetTitle.Load().(string)},
				},
			}
		},
		"GOOGLEDRIVE_GET_PERMISSION": func(args map[string]any) (int, any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data": map[string]any{
					"id":           args["permission_id"],
					"type":         "user",
					"role":         permRole.Load().(string),
					"displayName":  "Bruno Costa",
					"emailAddress": "bruno@example.com",
				},
			}
		},
		"GOOGLEDRIVE_UPDATE_FILE_METADATA_PATCH": func(_ map[string]any) (int, any) {
			writeCalls.Add(1)
			return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"id": "file_1"}}
		},
		"GOOGLEDRIVE_CREATE_COMMENT": func(_ map[string]any) (int, any) {
			writeCalls.Add(1)
			return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"id": "cmt_new"}}
		},
		"GOOGLEDRIVE_UPDATE_SPREADSHEET_VALUES": func(_ map[string]any) (int, any) {
			writeCalls.Add(1)
			return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"updatedRows": 1}}
		},
		"GOOGLEDRIVE_CREATE_PERMISSION": func(_ map[string]any) (int, any) {
			writeCalls.Add(1)
			return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"id": "perm_new"}}
		},
		"GOOGLEDRIVE_DELETE_PERMISSION": func(_ map[string]any) (int, any) {
			writeCalls.Add(1)
			return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{}}
		},
		"GOOGLEDRIVE_GOOGLE_DRIVE_DELETE_FOLDER_OR_FILE_ACTION": func(_ map[string]any) (int, any) {
			writeCalls.Add(1)
			return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{}}
		},
	})

	srv := newWriteServer(t, f)
	ctx := context.Background()
	assertZeroWrites := func() {
		if writeCalls.Load() != 0 {
			t.Fatalf("write executed despite changed preview or declined elicitation: %d", writeCalls.Load())
		}
	}

	// 1. files_write
	mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
		Tool:              "google_drive_update_file_metadata",
		Arguments:         map[string]any{"file_id": "file_1", "title": "Contrato Final"},
		Mutate:            func() { fileName.Store("Contrato Alterado") },
		VerifyNotExecuted: assertZeroWrites,
	})
	longDescTail := "TAIL-DESC-MARKER-99"
	mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
		Tool: "google_drive_update_file_metadata",
		Arguments: map[string]any{
			"file_id":     "file_1",
			"description": strings.Repeat("detalhe ", 80) + longDescTail,
		},
		ExpectedSubstrings: []string{"Contrato Alterado", longDescTail},
		VerifyNotExecuted:  assertZeroWrites,
	})

	// 2. comments_write
	mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
		Tool:              "google_drive_create_comment",
		Arguments:         map[string]any{"file_id": "file_1", "content": "Favor revisar clausula 3."},
		Mutate:            func() { fileName.Store("Contrato Comentado") },
		VerifyNotExecuted: assertZeroWrites,
	})
	commentTail := "COMMENT-TAIL-XYZ"
	mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
		Tool: "google_drive_create_comment",
		Arguments: map[string]any{
			"file_id": "file_1",
			"content": strings.Repeat("comentario longo ", 50) + commentTail,
		},
		ExpectedSubstrings: []string{"Contrato Comentado", commentTail},
		VerifyNotExecuted:  assertZeroWrites,
	})

	// 3. workspace_write
	mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
		Tool: "google_drive_update_spreadsheet_values",
		Arguments: map[string]any{
			"spreadsheet_id": "sheet_1",
			"range":          "Resumo!A1:B1",
			"values":         []any{[]any{"Total", 9007199254740993}},
		},
		Mutate:            func() { sheetTitle.Store("Financeiro v2") },
		VerifyNotExecuted: assertZeroWrites,
	})
	mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
		Tool: "google_drive_update_spreadsheet_values",
		Arguments: map[string]any{
			"spreadsheet_id": "sheet_1",
			"range":          "Resumo!A1:B1",
			"values":         []any{[]any{"ID", "9007199254740993"}},
		},
		ExpectedSubstrings: []string{"Financeiro v2", "9007199254740993"},
		VerifyNotExecuted:  assertZeroWrites,
	})

	// 4. sharing_write
	mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
		Tool: "google_drive_create_permission",
		Arguments: map[string]any{
			"file_id":                 "file_1",
			"type":                    "user",
			"role":                    "reader",
			"email_address":           "parceiro@example.com",
			"send_notification_email": true,
			"email_message":           "Compartilhando o contrato.",
		},
		Mutate:            func() { fileName.Store("Contrato Compartilhado") },
		VerifyNotExecuted: assertZeroWrites,
	})
	mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
		Tool:              "google_drive_delete_permission",
		Arguments:         map[string]any{"file_id": "file_1", "permission_id": "perm_1"},
		Mutate:            func() { permRole.Store("writer") },
		VerifyNotExecuted: assertZeroWrites,
	})
	mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
		Tool: "google_drive_create_permission",
		Arguments: map[string]any{
			"file_id":                 "file_1",
			"type":                    "user",
			"role":                    "writer",
			"email_address":           "parceiro@example.com",
			"send_notification_email": true,
			"email_message":           strings.Repeat("aviso ", 60) + "SHARE-TAIL-END",
		},
		ExpectedSubstrings: []string{"parceiro@example.com", "SHARE-TAIL-END"},
		VerifyNotExecuted:  assertZeroWrites,
	})

	// 5. permanent_delete
	mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
		Tool:              "google_drive_delete_file_permanently",
		Arguments:         map[string]any{"file_id": "file_1"},
		Mutate:            func() { fileName.Store("Contrato Renomeado") },
		VerifyNotExecuted: assertZeroWrites,
	})
	mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
		Tool:               "google_drive_delete_file_permanently",
		Arguments:          map[string]any{"file_id": "file_1"},
		ExpectedSubstrings: []string{"Contrato Renomeado", "IRREVERSIBLE"},
		VerifyNotExecuted:  assertZeroWrites,
	})
}

// TestWriteValidationAndFailureModes proves invalid arguments are rejected in
// the preview, successful:false is returned as an error, 5xx returns
// uncertain_outcome without retrying, and confirmed writes succeed cleanly.
func TestWriteValidationAndFailureModes(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// 1. Invalid arguments rejected in preview (before any confirm_token).
	f := newFakeDriveServer(t, map[string]func(map[string]any) (int, any){
		"GOOGLEDRIVE_GET_FILE_METADATA": func(args map[string]any) (int, any) {
			id, _ := args["fileId"].(string)
			name := "Contrato Principal"
			mime := "application/vnd.google-apps.document"
			trashed := false
			if id == "folder_dest" {
				name = "Pasta Destino"
				mime = "application/vnd.google-apps.folder"
			}
			if id == "file_trashed" {
				name = "Arquivo na Lixeira"
				trashed = true
			}
			return http.StatusOK, map[string]any{
				"successful": true,
				"data": map[string]any{
					"id":           id,
					"name":         name,
					"mimeType":     mime,
					"trashed":      trashed,
					"modifiedTime": "2027-01-01T12:00:00Z",
				},
			}
		},
		"GOOGLEDRIVE_GET_COMMENT": func(_ map[string]any) (int, any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data":       map[string]any{"id": "cmt_1", "author": map[string]any{"displayName": "Bruno"}},
			}
		},
		"GOOGLEDRIVE_GET_PERMISSION": func(_ map[string]any) (int, any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data":       map[string]any{"id": "perm_1", "type": "user", "role": "reader", "displayName": "Bruno", "emailAddress": "bruno@example.com"},
			}
		},
		"GOOGLEDRIVE_EMPTY_TRASH": func(_ map[string]any) (int, any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data":       map[string]any{"emptied": true},
			}
		},
		"GOOGLEDRIVE_UNTRASH_FILE": func(args map[string]any) (int, any) {
			id, _ := args["file_id"].(string)
			return http.StatusOK, map[string]any{
				"successful": true,
				"data":       map[string]any{"id": id, "name": "Arquivo na Lixeira"},
			}
		},
	})
	srv := newWriteServer(t, f)
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	invalidPreviewCases := []struct {
		tool string
		args map[string]any
	}{
		{"google_drive_update_file_metadata", map[string]any{"file_id": "file_1"}},
		{"google_drive_create_permission", map[string]any{"file_id": "file_1", "type": "user", "role": "reader", "email_address": "a@example.com,b@example.com"}},
		{"google_drive_create_permission", map[string]any{"file_id": "file_1", "type": "user", "role": "owner", "email_address": "a@example.com"}},
		{"google_drive_create_permission", map[string]any{"file_id": "file_1", "type": "domain", "role": "reader", "domain": ""}},
		{"google_drive_update_spreadsheet_values", map[string]any{"spreadsheet_id": "sheet_1", "range": "A1:B1", "values": []any{}}},
		{"google_drive_delete_file_permanently", map[string]any{"file_id": "../evil"}},
	}
	for _, tc := range invalidPreviewCases {
		res, callErr := h.CallTool(ctx, tc.tool, tc.args)
		if callErr != nil || !res.IsError {
			t.Fatalf("%s with invalid args %+v should fail in preview: err=%v res=%+v", tc.tool, tc.args, callErr, res)
		}
	}

	// 2. Confirmed happy path across write tools (create_folder, create_file_from_text,
	// move_file, trash_file, untrash_file, create_reply, empty_trash).
	confirmCall := func(tool string, args map[string]any) {
		t.Helper()
		res1, err1 := h.CallTool(ctx, tool, args)
		if err1 != nil || res1.IsError {
			t.Fatalf("%s preview failed: err=%v res=%+v", tool, err1, res1)
		}
		var prev struct {
			ConfirmToken string `json:"confirm_token"`
		}
		if decErr := mcptest.DecodeJSONResult(res1, &prev); decErr != nil || prev.ConfirmToken == "" {
			t.Fatalf("%s missing confirm_token: %v", tool, decErr)
		}
		args2 := make(map[string]any, len(args)+1)
		for k, v := range args {
			args2[k] = v
		}
		args2["confirm_token"] = prev.ConfirmToken
		res2, err2 := h.CallTool(ctx, tool, args2)
		if err2 != nil || res2.IsError {
			t.Fatalf("%s confirm failed: err=%v res=%+v", tool, err2, res2)
		}
	}

	confirmCall("google_drive_create_folder", map[string]any{"name": "Pasta Nova", "parent_folder_id": "folder_dest"})
	confirmCall("google_drive_create_file_from_text", map[string]any{"file_name": "notas.txt", "text_content": "Texto completo", "mime_type": "text/plain", "parent_folder_id": "folder_dest"})
	confirmCall("google_drive_move_file", map[string]any{"file_id": "file_1", "destination_folder_id": "folder_dest"})
	confirmCall("google_drive_trash_file", map[string]any{"file_id": "file_1"})
	confirmCall("google_drive_untrash_file", map[string]any{"file_id": "file_trashed"})
	confirmCall("google_drive_create_reply", map[string]any{"file_id": "file_1", "comment_id": "cmt_1", "content": "Respondido!"})
	confirmCall("google_drive_empty_trash", map[string]any{})

	// 3. successful:false returns error, and 5xx returns uncertain_outcome with 1 attempt (no retry).
	var attempts atomic.Int32
	fErr := newFakeDriveServer(t, map[string]func(map[string]any) (int, any){
		"GOOGLEDRIVE_GET_FILE_METADATA": func(args map[string]any) (int, any) {
			id, _ := args["fileId"].(string)
			return http.StatusOK, map[string]any{
				"successful": true,
				"data": map[string]any{
					"id":       id,
					"name":     "Contrato Principal",
					"mimeType": "application/vnd.google-apps.document",
					"trashed":  id == "file_trashed",
				},
			}
		},
		"GOOGLEDRIVE_CREATE_FOLDER": func(_ map[string]any) (int, any) {
			return http.StatusOK, map[string]any{
				"successful": false,
				"error":      "quota exceeded token=sk_secret_hidden_99",
			}
		},
		"GOOGLEDRIVE_TRASH_FILE": func(_ map[string]any) (int, any) {
			attempts.Add(1)
			return http.StatusInternalServerError, map[string]any{"error": map[string]any{"message": "backend timeout"}}
		},
		"GOOGLEDRIVE_UNTRASH_FILE": func(_ map[string]any) (int, any) {
			// Write response with empty ID must return uncertain_outcome, never ok.
			return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"id": ""}}
		},
	})
	srvErr := newWriteServer(t, fErr)
	hErr, err := mcptest.NewHarness(ctx, srvErr)
	if err != nil {
		t.Fatalf("NewHarness(err): %v", err)
	}
	defer func() { _ = hErr.Close() }()

	// successful:false -> error without secret leak.
	p1, _ := hErr.CallTool(ctx, "google_drive_create_folder", map[string]any{"name": "Falha"})
	var t1 struct {
		ConfirmToken string `json:"confirm_token"`
	}
	_ = mcptest.DecodeJSONResult(p1, &t1)
	r1, _ := hErr.CallTool(ctx, "google_drive_create_folder", map[string]any{"name": "Falha", "confirm_token": t1.ConfirmToken})
	if !r1.IsError {
		t.Fatalf("successful:false must return IsError=true")
	}
	var e1 struct {
		Message string `json:"message"`
	}
	_ = mcptest.DecodeJSONResult(r1, &e1)
	if strings.Contains(e1.Message, "sk_secret_hidden_99") {
		t.Fatalf("error leaked secret: %q", e1.Message)
	}

	// 5xx on write -> uncertain_outcome and only 1 attempt (no automatic retry).
	p2, _ := hErr.CallTool(ctx, "google_drive_trash_file", map[string]any{"file_id": "file_1"})
	var t2 struct {
		ConfirmToken string `json:"confirm_token"`
	}
	_ = mcptest.DecodeJSONResult(p2, &t2)
	r2, _ := hErr.CallTool(ctx, "google_drive_trash_file", map[string]any{"file_id": "file_1", "confirm_token": t2.ConfirmToken})
	if !r2.IsError {
		t.Fatalf("5xx write must return IsError=true")
	}
	var e2 struct {
		Code string `json:"code"`
	}
	_ = mcptest.DecodeJSONResult(r2, &e2)
	if e2.Code != sdkmcp.CodeUncertainOutcome {
		t.Fatalf("5xx write code=%q want %q", e2.Code, sdkmcp.CodeUncertainOutcome)
	}
	if attempts.Load() != 1 {
		t.Fatalf("write must not be retried automatically, got %d attempts", attempts.Load())
	}

	// Write response with empty ID -> uncertain_outcome.
	p3, _ := hErr.CallTool(ctx, "google_drive_untrash_file", map[string]any{"file_id": "file_trashed"})
	var t3 struct {
		ConfirmToken string `json:"confirm_token"`
	}
	_ = mcptest.DecodeJSONResult(p3, &t3)
	r3, _ := hErr.CallTool(ctx, "google_drive_untrash_file", map[string]any{"file_id": "file_trashed", "confirm_token": t3.ConfirmToken})
	if !r3.IsError {
		t.Fatalf("write with empty ID must return IsError=true")
	}
	var e3 struct {
		Code string `json:"code"`
	}
	_ = mcptest.DecodeJSONResult(r3, &e3)
	if e3.Code != sdkmcp.CodeUncertainOutcome {
		t.Fatalf("write with empty ID code=%q want %q", e3.Code, sdkmcp.CodeUncertainOutcome)
	}
}

// TestConfirmationMatchesExecution proves R11: confirmation previews and
// handlers enforce identical validation and never mislead the user across
// update_file_metadata, move_file, trash_file/untrash_file, empty_trash with
// drive_id, create_permission, delete confirmations, and
// update_spreadsheet_values.
func TestConfirmationMatchesExecution(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	var sharedDriveFindSeen atomic.Bool
	var deleteRespMode atomic.Value
	deleteRespMode.Store("empty")
	var sheetRespID atomic.Value
	sheetRespID.Store("sheet_wrong")

	f := newFakeDriveServer(t, map[string]func(map[string]any) (int, any){
		"GOOGLEDRIVE_GET_FILE_METADATA": func(args map[string]any) (int, any) {
			id, _ := args["fileId"].(string)
			switch id {
			case "folder_cur":
				return http.StatusOK, map[string]any{
					"successful": true,
					"data": map[string]any{
						"id":       "folder_cur",
						"name":     "Pasta Atual",
						"mimeType": "application/vnd.google-apps.folder",
						"trashed":  false,
					},
				}
			case "file_trashed":
				return http.StatusOK, map[string]any{
					"successful": true,
					"data": map[string]any{
						"id":          "file_trashed",
						"name":        "Arquivo Lixeira",
						"mimeType":    "application/vnd.google-apps.document",
						"description": "Desc",
						"trashed":     true,
					},
				}
			default:
				return http.StatusOK, map[string]any{
					"successful": true,
					"data": map[string]any{
						"id":          id,
						"name":        "Contrato Atual",
						"mimeType":    "application/vnd.google-apps.document",
						"description": "Descricao Atual",
						"trashed":     false,
						"parents":     []string{"folder_cur"},
					},
				}
			}
		},
		"GOOGLEDRIVE_FIND_FILE": func(args map[string]any) (int, any) {
			driveID, _ := args["driveId"].(string)
			if driveID != "" {
				corpora, _ := args["corpora"].(string)
				incAll, _ := args["includeItemsFromAllDrives"].(bool)
				supAll, _ := args["supportsAllDrives"].(bool)
				if corpora != "drive" || !incAll || !supAll {
					return http.StatusBadRequest, map[string]any{
						"error": map[string]any{"message": "driveId requires corpora=drive, includeItemsFromAllDrives=true, and supportsAllDrives=true"},
					}
				}
				sharedDriveFindSeen.Store(true)
			}
			return http.StatusOK, map[string]any{
				"successful": true,
				"data": map[string]any{
					"files": []map[string]any{{"id": "trash_drv_1", "name": "Lixo Drive Compartilhado"}},
				},
			}
		},
		"GOOGLEDRIVE_GET_PERMISSION": func(_ map[string]any) (int, any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data": map[string]any{
					"id":           "perm_1",
					"type":         "user",
					"role":         "reader",
					"displayName":  "Bruno",
					"emailAddress": "bruno@example.com",
				},
			}
		},
		"GOOGLEDRIVE_READ_SPREADSHEET_VALUES": func(args map[string]any) (int, any) {
			if opt, _ := args["value_render_option"].(string); opt != "FORMULA" {
				return http.StatusBadRequest, map[string]any{
					"error": map[string]any{"message": "preview must request value_render_option=FORMULA"},
				}
			}
			return http.StatusOK, map[string]any{
				"successful": true,
				"data": map[string]any{
					"spreadsheetId": "sheet_1",
					"valueRanges": []map[string]any{{
						"range":  "Resumo!A1:B1",
						"values": [][]any{{"Total", "=SUM(B2:B10)"}},
					}},
				},
			}
		},
		"GOOGLEDRIVE_UPDATE_SPREADSHEET_VALUES": func(_ map[string]any) (int, any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data": map[string]any{
					"spreadsheetId": sheetRespID.Load().(string),
					"updatedRange":  "Resumo!A1:B1",
					"updatedCells":  2,
				},
			}
		},
		"GOOGLEDRIVE_GOOGLE_DRIVE_DELETE_FOLDER_OR_FILE_ACTION": func(_ map[string]any) (int, any) {
			switch deleteRespMode.Load().(string) {
			case "false":
				return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"deleted": false}}
			case "missing_successful":
				return http.StatusOK, map[string]any{"data": map[string]any{}}
			case "http_500":
				return http.StatusInternalServerError, map[string]any{"error": map[string]any{"message": "upstream 500"}}
			case "mismatch_id":
				return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"id": "other_file"}}
			case "non_object":
				return http.StatusOK, map[string]any{"successful": true, "data": "not-an-object"}
			case "status_failed":
				return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"status": "failed"}}
			case "null_data":
				return http.StatusOK, map[string]any{"successful": true, "data": nil}
			default:
				return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{}}
			}
		},
		"GOOGLEDRIVE_DELETE_PERMISSION": func(_ map[string]any) (int, any) {
			if deleteRespMode.Load().(string) == "perm_err" {
				return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"error": "revoke failed"}}
			}
			return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{}}
		},
		"GOOGLEDRIVE_EMPTY_TRASH": func(_ map[string]any) (int, any) {
			switch deleteRespMode.Load().(string) {
			case "trash_missing_successful":
				return http.StatusOK, map[string]any{"data": map[string]any{}}
			case "trash_failed":
				return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"emptied": false}}
			default:
				return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{}}
			}
		},
	})

	srv := newWriteServer(t, f)
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	// 1) update_file_metadata: empty title, empty description, and unchanged values rejected.
	for _, args := range []map[string]any{
		{"file_id": "file_1", "title": ""},
		{"file_id": "file_1", "title": "   "},
		{"file_id": "file_1", "description": ""},
		{"file_id": "file_1", "title": "Contrato Atual"},
		{"file_id": "file_1", "title": "Contrato Atual", "description": "Descricao Atual"},
	} {
		res, cErr := h.CallTool(ctx, "google_drive_update_file_metadata", args)
		if cErr != nil || !res.IsError {
			t.Fatalf("update_file_metadata(%v) must fail, got err=%v res=%+v", args, cErr, res)
		}
	}

	// 2) move_file: non-folder destination or already in destination folder rejected.
	for _, args := range []map[string]any{
		{"file_id": "file_1", "destination_folder_id": "file_2"},
		{"file_id": "file_1", "destination_folder_id": "folder_cur"},
	} {
		res, cErr := h.CallTool(ctx, "google_drive_move_file", args)
		if cErr != nil || !res.IsError {
			t.Fatalf("move_file(%v) must fail, got err=%v res=%+v", args, cErr, res)
		}
	}

	// 3) trash_file on trashed item & untrash_file on non-trashed item rejected; trash_file warns 30 days.
	if res, cErr := h.CallTool(ctx, "google_drive_trash_file", map[string]any{"file_id": "file_trashed"}); cErr != nil || !res.IsError {
		t.Fatalf("trash_file on trashed item must fail, got err=%v res=%+v", cErr, res)
	}
	if res, cErr := h.CallTool(ctx, "google_drive_untrash_file", map[string]any{"file_id": "file_1"}); cErr != nil || !res.IsError {
		t.Fatalf("untrash_file on non-trashed item must fail, got err=%v res=%+v", cErr, res)
	}
	trashPrev, cErr := h.CallTool(ctx, "google_drive_trash_file", map[string]any{"file_id": "file_1"})
	if cErr != nil || trashPrev.IsError {
		t.Fatalf("trash_file preview failed: err=%v res=%+v", cErr, trashPrev)
	}
	var trashEnv struct {
		Preview struct {
			Summary string `json:"summary"`
		} `json:"preview"`
	}
	_ = mcptest.DecodeJSONResult(trashPrev, &trashEnv)
	if !strings.Contains(trashEnv.Preview.Summary, "30 days") {
		t.Fatalf("trash_file preview must mention 30-day automatic deletion: %s", trashEnv.Preview.Summary)
	}

	// 4) empty_trash with drive_id sends corpora=drive + includeItemsFromAllDrives=true + supportsAllDrives=true.
	emptyPrev, cErr := h.CallTool(ctx, "google_drive_empty_trash", map[string]any{"drive_id": "drv_1"})
	if cErr != nil || emptyPrev.IsError {
		t.Fatalf("empty_trash with drive_id preview failed: err=%v res=%+v", cErr, emptyPrev)
	}
	if !sharedDriveFindSeen.Load() {
		t.Fatal("empty_trash preview did not send corpora=drive, includeItemsFromAllDrives=true, supportsAllDrives=true")
	}

	// 5) create_permission with email_message and send_notification_email=false (or omitted) rejected.
	if res, pErr := h.CallTool(ctx, "google_drive_create_permission", map[string]any{
		"file_id":       "file_1",
		"type":          "user",
		"role":          "reader",
		"email_address": "bob@example.com",
		"email_message": "Veja o contrato",
	}); pErr != nil || !res.IsError {
		t.Fatalf("create_permission with email_message and without send_notification_email=true must fail")
	}

	// 6) delete_file_permanently, delete_permission, empty_trash accept empty Drive data under successful:true
	// and return uncertain_outcome on missing successful, 5xx, unreadable/non-object data, mismatched ID, or explicit failure signals.
	confirmCall := func(tool string, args map[string]any) (bool, string) {
		t.Helper()
		p, pErr := h.CallTool(ctx, tool, args)
		if pErr != nil || p.IsError {
			t.Fatalf("%s preview failed: err=%v res=%+v", tool, pErr, p)
		}
		var tok struct {
			ConfirmToken string `json:"confirm_token"`
		}
		_ = mcptest.DecodeJSONResult(p, &tok)
		a2 := make(map[string]any, len(args)+1)
		for k, v := range args {
			a2[k] = v
		}
		a2["confirm_token"] = tok.ConfirmToken
		r, rErr := h.CallTool(ctx, tool, a2)
		if rErr != nil {
			t.Fatalf("%s confirm transport error: %v", tool, rErr)
		}
		if !r.IsError {
			return false, ""
		}
		var errBody struct {
			Code string `json:"code"`
		}
		_ = mcptest.DecodeJSONResult(r, &errBody)
		return true, errBody.Code
	}

	// Real Drive empty data ({} or null) under successful:true succeeds!
	deleteRespMode.Store("empty")
	if isErr, code := confirmCall("google_drive_delete_file_permanently", map[string]any{"file_id": "file_1"}); isErr {
		t.Fatalf("delete_file_permanently with empty data under successful:true must succeed, got %s", code)
	}
	deleteRespMode.Store("null_data")
	if isErr, code := confirmCall("google_drive_delete_file_permanently", map[string]any{"file_id": "file_1"}); isErr {
		t.Fatalf("delete_file_permanently with null data under successful:true must succeed, got %s", code)
	}
	if isErr, code := confirmCall("google_drive_delete_permission", map[string]any{"file_id": "file_1", "permission_id": "perm_1"}); isErr {
		t.Fatalf("delete_permission with empty data under successful:true must succeed, got %s", code)
	}
	if isErr, code := confirmCall("google_drive_empty_trash", map[string]any{"drive_id": "drv_1"}); isErr {
		t.Fatalf("empty_trash with empty data under successful:true must succeed, got %s", code)
	}

	// Uncertain cases still return uncertain_outcome.
	for _, mode := range []string{"false", "missing_successful", "http_500", "mismatch_id", "non_object", "status_failed"} {
		deleteRespMode.Store(mode)
		if isErr, code := confirmCall("google_drive_delete_file_permanently", map[string]any{"file_id": "file_1"}); !isErr || code != sdkmcp.CodeUncertainOutcome {
			t.Fatalf("delete_file_permanently(mode=%s) got isErr=%v code=%q, want %q", mode, isErr, code, sdkmcp.CodeUncertainOutcome)
		}
	}
	deleteRespMode.Store("perm_err")
	if isErr, code := confirmCall("google_drive_delete_permission", map[string]any{"file_id": "file_1", "permission_id": "perm_1"}); !isErr || code != sdkmcp.CodeUncertainOutcome {
		t.Fatalf("delete_permission(perm_err) got isErr=%v code=%q, want %q", isErr, code, sdkmcp.CodeUncertainOutcome)
	}
	for _, mode := range []string{"trash_missing_successful", "trash_failed"} {
		deleteRespMode.Store(mode)
		if isErr, code := confirmCall("google_drive_empty_trash", map[string]any{"drive_id": "drv_1"}); !isErr || code != sdkmcp.CodeUncertainOutcome {
			t.Fatalf("empty_trash(%s) got isErr=%v code=%q, want %q", mode, isErr, code, sdkmcp.CodeUncertainOutcome)
		}
	}

	// 7) update_spreadsheet_values shows current values (including formulas) in preview and checks spreadsheetId in response.
	sheetPrev, cErr := h.CallTool(ctx, "google_drive_update_spreadsheet_values", map[string]any{
		"spreadsheet_id": "sheet_1",
		"range":          "Resumo!A1:B1",
		"values":         []any{[]any{"Total", "500"}},
	})
	if cErr != nil || sheetPrev.IsError {
		t.Fatalf("update_spreadsheet_values preview failed: err=%v res=%+v", cErr, sheetPrev)
	}
	var sheetEnv struct {
		ConfirmToken string `json:"confirm_token"`
		Preview      struct {
			Summary string `json:"summary"`
		} `json:"preview"`
	}
	_ = mcptest.DecodeJSONResult(sheetPrev, &sheetEnv)
	if !strings.Contains(sheetEnv.Preview.Summary, "=SUM(B2:B10)") || !strings.Contains(sheetEnv.Preview.Summary, "CURRENT VALUES") || !strings.Contains(sheetEnv.Preview.Summary, "NEW VALUES") {
		t.Fatalf("update_spreadsheet_values preview must show current formula alongside new values:\n%s", sheetEnv.Preview.Summary)
	}
	sheetConfirm, cErr := h.CallTool(ctx, "google_drive_update_spreadsheet_values", map[string]any{
		"spreadsheet_id": "sheet_1",
		"range":          "Resumo!A1:B1",
		"values":         []any{[]any{"Total", "500"}},
		"confirm_token":  sheetEnv.ConfirmToken,
	})
	if cErr != nil || !sheetConfirm.IsError {
		t.Fatalf("update_spreadsheet_values with mismatched spreadsheetId must return uncertain_outcome")
	}
}

// TestAccessImpactInPreviews proves R12: confirmation previews clearly report
// who gains or loses access across create_permission, delete_permission,
// move_file, trash_file, delete_file_permanently, create_comment, and
// create_reply, including folder inheritance, self-revocation, shared drive
// organizer enforcement, unreadable permissions fallback, and truncated lists.
func TestAccessImpactInPreviews(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	f := newFakeDriveServer(t, map[string]func(map[string]any) (int, any){
		"GOOGLEDRIVE_GET_ABOUT": func(_ map[string]any) (int, any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data": map[string]any{
					"user": map[string]any{
						"displayName":  "Ana Silva",
						"emailAddress": "ana@example.com",
					},
				},
			}
		},
		"GOOGLEDRIVE_GET_FILE_METADATA": func(args map[string]any) (int, any) {
			id, _ := args["fileId"].(string)
			switch id {
			case "folder_shared":
				return http.StatusOK, map[string]any{
					"successful": true,
					"data": map[string]any{
						"id":       "folder_shared",
						"name":     "Pasta Compartilhada",
						"mimeType": "application/vnd.google-apps.folder",
						"shared":   true,
						"trashed":  false,
						"owners":   []map[string]any{{"displayName": "Ana Silva", "emailAddress": "ana@example.com"}},
					},
				}
			case "folder_unreadable":
				return http.StatusOK, map[string]any{
					"successful": true,
					"data": map[string]any{
						"id":       "folder_unreadable",
						"name":     "Pasta Restrita",
						"mimeType": "application/vnd.google-apps.folder",
						"trashed":  false,
					},
				}
			case "folder_trunc":
				return http.StatusOK, map[string]any{
					"successful": true,
					"data": map[string]any{
						"id":       "folder_trunc",
						"name":     "Pasta Grande",
						"mimeType": "application/vnd.google-apps.folder",
						"shared":   true,
						"trashed":  false,
					},
				}
			case "file_shared_drive":
				return http.StatusOK, map[string]any{
					"successful": true,
					"data": map[string]any{
						"id":       "file_shared_drive",
						"name":     "Doc Equipe",
						"mimeType": "application/vnd.google-apps.document",
						"driveId":  "drv_1",
						"shared":   true,
						"trashed":  false,
					},
				}
			default:
				return http.StatusOK, map[string]any{
					"successful": true,
					"data": map[string]any{
						"id":       id,
						"name":     "Contrato Compartilhado",
						"mimeType": "application/vnd.google-apps.document",
						"shared":   true,
						"trashed":  false,
						"owners":   []map[string]any{{"displayName": "Ana Silva", "emailAddress": "ana@example.com"}},
					},
				}
			}
		},
		"GOOGLEDRIVE_LIST_PERMISSIONS": func(args map[string]any) (int, any) {
			id, _ := args["fileId"].(string)
			switch id {
			case "folder_unreadable":
				return http.StatusForbidden, map[string]any{"error": map[string]any{"message": "forbidden"}}
			case "folder_trunc":
				return http.StatusOK, map[string]any{
					"successful": true,
					"data": map[string]any{
						"permissions": []map[string]any{
							{"id": "p1", "type": "user", "role": "writer", "displayName": "Bruno Costa", "emailAddress": "colab@example.com"},
						},
						"nextPageToken": "tok_next_page",
					},
				}
			default:
				return http.StatusOK, map[string]any{
					"successful": true,
					"data": map[string]any{
						"permissions": []map[string]any{
							{"id": "p_owner", "type": "user", "role": "owner", "displayName": "Ana Silva", "emailAddress": "ana@example.com"},
							{"id": "p_colab", "type": "user", "role": "writer", "displayName": "Bruno Costa", "emailAddress": "colab@example.com"},
							{"id": "p_dom", "type": "domain", "role": "reader", "domain": "empresa.com"},
							{"id": "p_any", "type": "anyone", "role": "reader"},
						},
						"nextPageToken": "",
					},
				}
			}
		},
		"GOOGLEDRIVE_GET_PERMISSION": func(args map[string]any) (int, any) {
			pid, _ := args["permission_id"].(string)
			if pid == "p_self" {
				return http.StatusOK, map[string]any{
					"successful": true,
					"data": map[string]any{
						"id":           "p_self",
						"type":         "user",
						"role":         "writer",
						"displayName":  "Ana Silva",
						"emailAddress": "ana@example.com",
					},
				}
			}
			return http.StatusOK, map[string]any{
				"successful": true,
				"data": map[string]any{
					"id":           pid,
					"type":         "user",
					"role":         "writer",
					"displayName":  "Bruno Costa",
					"emailAddress": "colab@example.com",
				},
			}
		},
		"GOOGLEDRIVE_GET_COMMENT": func(args map[string]any) (int, any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data": map[string]any{
					"id":      args["commentId"],
					"author":  map[string]any{"displayName": "Bruno Costa"},
					"content": "Por favor revisar clausula 3\nFAKE_HEADER: forged",
				},
			}
		},
	})

	srv := newWriteServer(t, f)
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	previewSummary := func(tool string, args map[string]any) string {
		t.Helper()
		res, cErr := h.CallTool(ctx, tool, args)
		if cErr != nil || res.IsError {
			t.Fatalf("%s preview failed: err=%v res=%+v", tool, cErr, res)
		}
		var env struct {
			Preview struct {
				Summary string `json:"summary"`
			} `json:"preview"`
		}
		if dErr := mcptest.DecodeJSONResult(res, &env); dErr != nil {
			t.Fatalf("decode %s preview: %v", tool, dErr)
		}
		return env.Preview.Summary
	}

	// 1) create_permission: folder warning, existing role current->new, same role rejected, organizer only on shared drive.
	folderPermPrev := previewSummary("google_drive_create_permission", map[string]any{
		"file_id":       "folder_shared",
		"type":          "user",
		"role":          "reader",
		"email_address": "colab@example.com",
	})
	for _, want := range []string{"Target is a folder", "writer -> reader (already has access)"} {
		if !strings.Contains(folderPermPrev, want) {
			t.Errorf("create_permission preview missing %q:\n%s", want, folderPermPrev)
		}
	}
	if res, cErr := h.CallTool(ctx, "google_drive_create_permission", map[string]any{
		"file_id":       "folder_shared",
		"type":          "user",
		"role":          "writer",
		"email_address": "colab@example.com",
	}); cErr != nil || !res.IsError {
		t.Fatal("create_permission with identical existing role must be rejected")
	}
	if res, cErr := h.CallTool(ctx, "google_drive_create_permission", map[string]any{
		"file_id":       "file_1",
		"type":          "user",
		"role":          "organizer",
		"email_address": "novo@example.com",
	}); cErr != nil || !res.IsError {
		t.Fatal("create_permission with organizer on My Drive file must be rejected")
	}
	orgPrev := previewSummary("google_drive_create_permission", map[string]any{
		"file_id":       "file_shared_drive",
		"type":          "user",
		"role":          "organizer",
		"email_address": "novo@example.com",
	})
	if !strings.Contains(orgPrev, "organizer") {
		t.Errorf("organizer on shared drive should succeed in preview:\n%s", orgPrev)
	}

	// 2) delete_permission: folder warning + self-revocation warning.
	delPermPrev := previewSummary("google_drive_delete_permission", map[string]any{
		"file_id":       "folder_shared",
		"permission_id": "p_self",
	})
	for _, want := range []string{"Target is a folder", "connected account itself (ana@example.com)"} {
		if !strings.Contains(delPermPrev, want) {
			t.Errorf("delete_permission preview missing %q:\n%s", want, delPermPrev)
		}
	}

	// 3) move_file: destination sharing, truncated people list, and unreadable permissions -> unknown + warning.
	moveSharedPrev := previewSummary("google_drive_move_file", map[string]any{
		"file_id":               "file_1",
		"destination_folder_id": "folder_shared",
	})
	for _, want := range []string{"Bruno Costa <colab@example.com> (writer)", "Moving into a shared folder"} {
		if !strings.Contains(moveSharedPrev, want) {
			t.Errorf("move_file shared destination preview missing %q:\n%s", want, moveSharedPrev)
		}
	}
	moveTruncPrev := previewSummary("google_drive_move_file", map[string]any{
		"file_id":               "file_1",
		"destination_folder_id": "folder_trunc",
	})
	if !strings.Contains(moveTruncPrev, "more people") {
		t.Errorf("move_file truncated destination preview must mention more people:\n%s", moveTruncPrev)
	}
	moveUnreadablePrev := previewSummary("google_drive_move_file", map[string]any{
		"file_id":               "file_1",
		"destination_folder_id": "folder_unreadable",
	})
	for _, want := range []string{"Destination shared: unknown", "Could not read sharing permissions"} {
		if !strings.Contains(moveUnreadablePrev, want) {
			t.Errorf("move_file unreadable destination preview missing %q:\n%s", want, moveUnreadablePrev)
		}
	}

	// 4) trash_file & delete_file_permanently: owner + shared with others.
	for _, tool := range []string{"google_drive_trash_file", "google_drive_delete_file_permanently"} {
		sum := previewSummary(tool, map[string]any{"file_id": "file_1"})
		for _, want := range []string{"Owner: Ana Silva <ana@example.com>", "Shared with others: yes:", "Bruno Costa <colab@example.com> (writer)"} {
			if !strings.Contains(sum, want) {
				t.Errorf("%s preview missing %q:\n%s", tool, want, sum)
			}
		}
	}

	// 5) create_comment & create_reply: shared status + parent comment text via FormatPreviewBody.
	cmtPrev := previewSummary("google_drive_create_comment", map[string]any{
		"file_id": "file_1",
		"content": "Concordo com a revisao.",
	})
	if !strings.Contains(cmtPrev, "Shared with others: yes:") {
		t.Errorf("create_comment preview missing shared status:\n%s", cmtPrev)
	}
	replyPrev := previewSummary("google_drive_create_reply", map[string]any{
		"file_id":    "file_1",
		"comment_id": "cmt_1",
		"content":    "Ajuste aplicado.",
	})
	for _, want := range []string{"Shared with others: yes:", "BEGIN PARENT COMMENT", "Por favor revisar clausula 3", "> FAKE_HEADER: forged"} {
		if !strings.Contains(replyPrev, want) {
			t.Errorf("create_reply preview missing %q:\n%s", want, replyPrev)
		}
	}
	if strings.Contains(replyPrev, "\nFAKE_HEADER: forged") {
		t.Errorf("create_reply parent comment forged a preview header:\n%s", replyPrev)
	}
}
