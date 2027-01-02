package drivemcp_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	drivemcp "github.com/promovaweb/go-sdk/connectors/composio/google-drive/mcp"
)

// fullWriteFakeOverrides returns fake Composio tool responses for every write,
// sharing, comment, spreadsheet, and delete tool so catalog and preview tests
// can verify round-trips cleanly.
func fullWriteFakeOverrides() map[string]func(map[string]any) (int, any) {
	return map[string]func(map[string]any) (int, any){
		"GOOGLEDRIVE_GET_FILE_METADATA": func(args map[string]any) (int, any) {
			id, _ := args["fileId"].(string)
			if id == "" {
				id = "file_1"
			}
			name := "Contrato Principal"
			mime := "application/vnd.google-apps.document"
			trashed := false
			if id == "folder_1" || id == "folder_2" {
				name = "Pasta " + id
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
					"description":  "Descrição original",
					"trashed":      trashed,
					"modifiedTime": "2027-01-01T12:00:00Z",
				},
			}
		},
		"GOOGLEDRIVE_GET_COMMENT": func(args map[string]any) (int, any) {
			id, _ := args["commentId"].(string)
			return http.StatusOK, map[string]any{
				"successful": true,
				"data": map[string]any{
					"id":      id,
					"author":  map[string]any{"displayName": "Bruno Costa"},
					"content": "Comentário original",
				},
			}
		},
		"GOOGLEDRIVE_GET_PERMISSION": func(args map[string]any) (int, any) {
			id, _ := args["permission_id"].(string)
			return http.StatusOK, map[string]any{
				"successful": true,
				"data": map[string]any{
					"id":           id,
					"type":         "user",
					"role":         "writer",
					"emailAddress": "colab@example.com",
					"displayName":  "Bruno Costa",
				},
			}
		},
		"GOOGLEDRIVE_CREATE_COMMENT": func(_ map[string]any) (int, any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data":       map[string]any{"id": "cmt_new", "content": "Revisado"},
			}
		},
		"GOOGLEDRIVE_UPDATE_FILE_METADATA_PATCH": func(args map[string]any) (int, any) {
			id, _ := args["fileId"].(string)
			return http.StatusOK, map[string]any{
				"successful": true,
				"data":       map[string]any{"id": id, "name": "Novo Nome"},
			}
		},
		"GOOGLEDRIVE_UPDATE_SPREADSHEET_VALUES": func(_ map[string]any) (int, any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data": map[string]any{
					"spreadsheetId": "sheet_1",
					"updatedRange":  "Resumo!A1:B1",
					"updatedCells":  2,
				},
			}
		},
		"GOOGLEDRIVE_CREATE_PERMISSION": func(_ map[string]any) (int, any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data":       map[string]any{"id": "perm_new", "role": "reader", "type": "user"},
			}
		},
		"GOOGLEDRIVE_DELETE_PERMISSION": func(_ map[string]any) (int, any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data":       map[string]any{"deleted": true},
			}
		},
		"GOOGLEDRIVE_GOOGLE_DRIVE_DELETE_FOLDER_OR_FILE_ACTION": func(_ map[string]any) (int, any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data":       map[string]any{"deleted": true},
			}
		},
		"GOOGLEDRIVE_FIND_FILE": func(args map[string]any) (int, any) {
			if driveID, _ := args["driveId"].(string); driveID != "" {
				corpora, _ := args["corpora"].(string)
				incAll, _ := args["includeItemsFromAllDrives"].(bool)
				supAll, _ := args["supportsAllDrives"].(bool)
				if corpora != "drive" || !incAll || !supAll {
					return http.StatusBadRequest, map[string]any{
						"error": map[string]any{"message": "driveId requires corpora=drive, includeItemsFromAllDrives=true, and supportsAllDrives=true"},
					}
				}
			}
			return http.StatusOK, map[string]any{
				"successful": true,
				"data": map[string]any{
					"files": []map[string]any{{
						"id":       "file_trashed",
						"name":     "Arquivo na Lixeira",
						"mimeType": "application/vnd.google-apps.document",
						"trashed":  true,
					}},
					"nextPageToken": "",
				},
			}
		},
		"GOOGLEDRIVE_READ_SPREADSHEET_VALUES": func(_ map[string]any) (int, any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data": map[string]any{
					"spreadsheetId": "sheet_1",
					"valueRanges": []map[string]any{{
						"range": "Resumo!A1:B1",
						"values": [][]any{
							{"Total", "=SUM(B2:B10)"},
						},
					}},
				},
			}
		},
		"GOOGLEDRIVE_UNTRASH_FILE": func(args map[string]any) (int, any) {
			id, _ := args["file_id"].(string)
			return http.StatusOK, map[string]any{
				"successful": true,
				"data":       map[string]any{"id": id, "name": "Arquivo na Lixeira"},
			}
		},
		"GOOGLEDRIVE_EMPTY_TRASH": func(_ map[string]any) (int, any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data":       map[string]any{"emptied": true},
			}
		},
	}
}

// TestAllWriteAndDeletePreviewsCoverInputSchema proves that every write,
// comment, spreadsheet, sharing, and permanent_delete tool surfaces every
// InputSchema property in its confirmation preview.
func TestAllWriteAndDeletePreviewsCoverInputSchema(t *testing.T) {
	t.Parallel()

	fake := newFakeDriveServer(t, fullWriteFakeOverrides())

	reg := drivemcp.NewAccountRegistry(drivemcp.WithCustomHosts())
	if err := reg.Register("local", drivemcp.Account{
		Alias:              "trabalho",
		Label:              "Drive Trabalho",
		APIKey:             composio.NewSecret("ak_local"),
		UserID:             "usr_ana",
		ConnectedAccountID: "ca_drive_1",
		BaseURL:            fake.server.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	mod := drivemcp.Module(
		reg,
		drivemcp.WithSharing(),
		drivemcp.WithPermanentDelete(),
	)

	mcptest.AssertPreviewCoversInputSchema(context.Background(), t, mod, mcptest.PreviewCoverageConfig{
		Variants: map[string][]mcptest.PreviewVariant{
			"create_folder": {{
				Account: "trabalho",
				Arguments: map[string]any{
					"name":             "Pasta Q1",
					"parent_folder_id": "folder_1",
				},
				AlternateArguments: map[string]any{"name": "Pasta Q2"},
				Expect: map[string]string{
					"name":             "Pasta Q1",
					"parent_folder_id": "folder_1",
				},
			}},
			"create_file_from_text": {{
				Account: "trabalho",
				Arguments: map[string]any{
					"file_name":        "resumo.txt",
					"text_content":     "Conteúdo completo do arquivo.",
					"mime_type":        "text/plain",
					"parent_folder_id": "folder_1",
				},
				AlternateArguments: map[string]any{"file_name": "outro.txt"},
				Expect: map[string]string{
					"file_name":        "resumo.txt",
					"text_content":     "Conteúdo completo do arquivo.",
					"mime_type":        "text/plain",
					"parent_folder_id": "folder_1",
				},
			}},
			"update_file_metadata": {{
				Account: "trabalho",
				Arguments: map[string]any{
					"file_id":     "file_1",
					"title":       "Relatório Final.pdf",
					"description": "Versão aprovada",
				},
				AlternateArguments: map[string]any{"title": "Outro Nome.pdf"},
				Expect: map[string]string{
					"file_id":     "file_1",
					"title":       "Relatório Final.pdf",
					"description": "Versão aprovada",
				},
			}},
			"move_file": {{
				Account: "trabalho",
				Arguments: map[string]any{
					"file_id":               "file_1",
					"destination_folder_id": "folder_2",
				},
				Expect: map[string]string{
					"file_id":               "file_1",
					"destination_folder_id": "folder_2",
				},
			}},
			"trash_file": {{
				Account:   "trabalho",
				Arguments: map[string]any{"file_id": "file_1"},
				Expect:    map[string]string{"file_id": "file_1"},
			}},
			"untrash_file": {{
				Account:   "trabalho",
				Arguments: map[string]any{"file_id": "file_trashed"},
				Expect:    map[string]string{"file_id": "file_trashed"},
			}},
			"create_comment": {{
				Account: "trabalho",
				Arguments: map[string]any{
					"file_id": "file_1",
					"content": "Aprovado para publicação.",
				},
				AlternateArguments: map[string]any{"content": "Outro comentário."},
				Expect: map[string]string{
					"file_id": "file_1",
					"content": "Aprovado para publicação.",
				},
			}},
			"create_reply": {{
				Account: "trabalho",
				Arguments: map[string]any{
					"file_id":    "file_1",
					"comment_id": "cmt_1",
					"content":    "Obrigado pelo retorno.",
					"action":     "resolve",
				},
				AlternateArguments: map[string]any{"content": "Outra resposta."},
				Expect: map[string]string{
					"file_id":    "file_1",
					"comment_id": "cmt_1",
					"content":    "Obrigado pelo retorno.",
					"action":     "resolve",
				},
			}},
			"update_spreadsheet_values": {{
				Account: "trabalho",
				Arguments: map[string]any{
					"spreadsheet_id":     "sheet_1",
					"range":              "Sheet1!A1:B1",
					"values":             []any{[]any{"Item", "100"}},
					"value_input_option": "RAW",
				},
				AlternateArguments: map[string]any{"range": "Sheet1!A2:B2"},
				Expect: map[string]string{
					"spreadsheet_id":     "sheet_1",
					"range":              "Sheet1!A1:B1",
					"values":             "Item",
					"value_input_option": "RAW",
				},
			}},
			"create_permission": {
				{
					Name:    "user",
					Account: "trabalho",
					Arguments: map[string]any{
						"file_id":                 "file_1",
						"type":                    "user",
						"role":                    "reader",
						"email_address":           "bob@example.com",
						"email_message":           "Segue acesso de leitura.",
						"send_notification_email": true,
					},
					AlternateArguments: map[string]any{"role": "commenter"},
					Expect: map[string]string{
						"file_id":                 "file_1",
						"type":                    "user",
						"role":                    "reader",
						"email_address":           "bob@example.com",
						"email_message":           "Segue acesso de leitura.",
						"send_notification_email": "true",
					},
					SkipProperties: map[string]string{
						"domain": "mutually exclusive with type=user",
					},
				},
				{
					Name:    "domain",
					Account: "trabalho",
					Arguments: map[string]any{
						"file_id": "file_1",
						"type":    "domain",
						"role":    "reader",
						"domain":  "promovaweb.com",
					},
					Expect: map[string]string{
						"file_id": "file_1",
						"type":    "domain",
						"role":    "reader",
						"domain":  "promovaweb.com",
					},
					SkipProperties: map[string]string{
						"email_address":           "mutually exclusive with type=domain",
						"email_message":           "not applicable to domain permissions",
						"send_notification_email": "not applicable to domain permissions",
					},
				},
			},
			"delete_permission": {{
				Account: "trabalho",
				Arguments: map[string]any{
					"file_id":       "file_1",
					"permission_id": "perm_1",
				},
				Expect: map[string]string{
					"file_id":       "file_1",
					"permission_id": "perm_1",
				},
			}},
			"delete_file_permanently": {{
				Account:   "trabalho",
				Arguments: map[string]any{"file_id": "file_1"},
				Expect:    map[string]string{"file_id": "file_1"},
			}},
			"empty_trash": {{
				Account:   "trabalho",
				Arguments: map[string]any{"drive_id": "drv_1"},
				Expect:    map[string]string{"drive_id": "drv_1"},
			}},
		},
	})
}
