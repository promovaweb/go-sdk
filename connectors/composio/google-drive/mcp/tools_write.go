package drivemcp

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	drive "github.com/promovaweb/go-sdk/connectors/composio/google-drive"
)

// writeTools returns the optional write tools across files_write, comments_write,
// and workspace_write groups. All require PermissionWrite and human confirmation.
func writeTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolCreateFolder(reg),
		toolCreateFileFromText(reg),
		toolUpdateFileMetadata(reg),
		toolMoveFile(reg),
		toolTrashFile(reg),
		toolUntrashFile(reg),
		toolCreateComment(reg),
		toolCreateReply(reg),
		toolUpdateSpreadsheetValues(reg),
	}
}

// toolCreateFolder creates a new folder in Google Drive after human confirmation.
func toolCreateFolder(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_folder",
		Group:               "files_write",
		Description:         "Create a new Google Drive folder. Requires write permission and human confirmation.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Create Google Drive folder", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":          map[string]any{"type": "string", "description": "Registered account alias."},
				"name":             map[string]any{"type": "string", "description": "Folder name to create."},
				"parent_folder_id": map[string]any{"type": "string", "description": "Optional parent folder ID."},
			},
			"required":             []string{"name"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			name, err := call.RequiredString("name")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			parentID, err := call.String("parent_folder_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			parentLine := "Parent folder: My Drive root"
			if parentID != "" {
				if parentID, err = validateIdentifier("parent_folder_id", parentID); err != nil {
					return sdkmcp.Preview{}, err
				}
				meta, err := lookupFileForPreview(ctx, acc, parentID)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				parentLine = sdkmcp.FormatPreviewField("Parent folder", fmt.Sprintf("%s (id=%s)", meta.Name, meta.ID))
			}
			summary := strings.Join([]string{
				"Create Google Drive folder",
				sdkmcp.FormatPreviewField("Account", acc.Alias),
				sdkmcp.FormatPreviewField("Folder name", name),
				parentLine,
			}, "\n")
			return makeDrivePreview(acc, summary), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			name, err := call.RequiredString("name")
			if err != nil {
				return nil, err
			}
			parentID, err := call.String("parent_folder_id")
			if err != nil {
				return nil, err
			}
			if parentID != "" {
				if parentID, err = validateIdentifier("parent_folder_id", parentID); err != nil {
					return nil, err
				}
			}
			res, _, err := acc.Client.drive.CreateFolder(ctx, drive.CreateFolderParams{
				Name:     name,
				ParentID: parentID,
			})
			if err != nil {
				return nil, mapWriteError(err, "Call google_drive_find_folder to verify whether the folder was created.")
			}
			obj := decodeJSONObject(res.Data)
			if err := verifyWriteResponseID("folder", "", firstJSONString(obj, "id"), "Call google_drive_find_folder to verify whether the folder was created."); err != nil {
				return nil, err
			}
			return map[string]any{
				"account": acc.Alias,
				"folder":  formatFileSummary(obj),
			}, nil
		},
	}
}

// toolCreateFileFromText creates a new Google Drive file from plain text content.
func toolCreateFileFromText(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_file_from_text",
		Group:               "files_write",
		Description:         "Create a new Google Drive file from plain text content. Shows the full text in the confirmation preview.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Create Google Drive file from text", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":          map[string]any{"type": "string", "description": "Registered account alias."},
				"file_name":        map[string]any{"type": "string", "description": "Name for the new file."},
				"text_content":     map[string]any{"type": "string", "description": "Plain text content to write into the file."},
				"mime_type":        map[string]any{"type": "string", "description": "Optional MIME type (for example, \"text/plain\")."},
				"parent_folder_id": map[string]any{"type": "string", "description": "Optional parent folder ID."},
			},
			"required":             []string{"file_name", "text_content"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			fileName, err := call.RequiredString("file_name")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			content, err := call.RequiredString("text_content")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			mimeType, err := call.String("mime_type")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			parentID, err := call.String("parent_folder_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			parentLine := "Parent folder: My Drive root"
			if parentID != "" {
				if parentID, err = validateIdentifier("parent_folder_id", parentID); err != nil {
					return sdkmcp.Preview{}, err
				}
				meta, err := lookupFileForPreview(ctx, acc, parentID)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				parentLine = sdkmcp.FormatPreviewField("Parent folder", fmt.Sprintf("%s (id=%s)", meta.Name, meta.ID))
			}
			lines := []string{
				"Create Google Drive file from text",
				sdkmcp.FormatPreviewField("Account", acc.Alias),
				sdkmcp.FormatPreviewField("File name", fileName),
				parentLine,
			}
			if mimeType != "" {
				lines = append(lines, sdkmcp.FormatPreviewField("MIME type", mimeType))
			}
			lines = append(lines, sdkmcp.FormatPreviewBody("TEXT CONTENT", content))
			return makeDrivePreview(acc, strings.Join(lines, "\n")), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			fileName, err := call.RequiredString("file_name")
			if err != nil {
				return nil, err
			}
			content, err := call.RequiredString("text_content")
			if err != nil {
				return nil, err
			}
			mimeType, err := call.String("mime_type")
			if err != nil {
				return nil, err
			}
			parentID, err := call.String("parent_folder_id")
			if err != nil {
				return nil, err
			}
			if parentID != "" {
				if parentID, err = validateIdentifier("parent_folder_id", parentID); err != nil {
					return nil, err
				}
			}
			res, _, err := acc.Client.drive.CreateFileFromText(ctx, drive.CreateFileFromTextParams{
				FileName:    fileName,
				TextContent: content,
				MIMEType:    mimeType,
				ParentID:    parentID,
			})
			if err != nil {
				return nil, mapWriteError(err, "Call google_drive_find_file to verify whether the file was created.")
			}
			obj := decodeJSONObject(res.Data)
			if err := verifyWriteResponseID("file", "", firstJSONString(obj, "id"), "Call google_drive_find_file to verify whether the file was created."); err != nil {
				return nil, err
			}
			return map[string]any{
				"account": acc.Alias,
				"file":    formatFileSummary(obj),
			}, nil
		},
	}
}

// parseUpdateFileMetadataArgs parses and validates arguments for
// update_file_metadata consistently across Preview and Handler.
func parseUpdateFileMetadataArgs(call sdkmcp.ToolCall) (fileID string, titlePtr, descPtr *string, err error) {
	rawID, err := call.RequiredString("file_id")
	if err != nil {
		return "", nil, nil, err
	}
	fileID, err = validateIdentifier("file_id", rawID)
	if err != nil {
		return "", nil, nil, err
	}
	titlePtr, err = call.StringPtr("title")
	if err != nil {
		return "", nil, nil, err
	}
	descPtr, err = call.StringPtr("description")
	if err != nil {
		return "", nil, nil, err
	}
	if titlePtr == nil && descPtr == nil {
		return "", nil, nil, sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			"At least one of \"title\" or \"description\" must be provided.",
			"Pass a non-empty title and/or description to update.",
		)
	}
	if titlePtr != nil && strings.TrimSpace(*titlePtr) == "" {
		return "", nil, nil, sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			"Parameter \"title\" must not be empty.",
			"Provide a non-empty file title or omit \"title\".",
		)
	}
	if descPtr != nil && strings.TrimSpace(*descPtr) == "" {
		return "", nil, nil, sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			"Parameter \"description\" cannot be cleared via this tool because empty strings are omitted by the SDK.",
			"Provide a non-empty description or omit \"description\".",
		)
	}
	return fileID, titlePtr, descPtr, nil
}

// validateUpdateFileMetadataChanges ensures at least one requested field
// actually differs from the current file metadata.
func validateUpdateFileMetadataChanges(meta filePreviewMeta, titlePtr, descPtr *string) error {
	titleChanged := titlePtr != nil && *titlePtr != meta.Name
	descChanged := descPtr != nil && *descPtr != meta.Description
	if !titleChanged && !descChanged {
		return sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			"No metadata changes detected: the requested title and/or description already match the current file.",
			"Provide a different title or description value.",
		)
	}
	return nil
}

// toolUpdateFileMetadata updates a file's title and/or description showing
// before and after values in the confirmation preview.
func toolUpdateFileMetadata(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_file_metadata",
		Group:               "files_write",
		Description:         "Update the title and/or description of an existing Google Drive file. Shows before and after values in the preview.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Update Google Drive file metadata", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":     map[string]any{"type": "string", "description": "Registered account alias."},
				"file_id":     map[string]any{"type": "string", "description": "Google Drive file ID."},
				"title":       map[string]any{"type": "string", "description": "New non-empty file title."},
				"description": map[string]any{"type": "string", "description": "New non-empty file description (replaces existing description)."},
			},
			"required":             []string{"file_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			fileID, titlePtr, descPtr, err := parseUpdateFileMetadataArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			meta, err := lookupFileForPreview(ctx, acc, fileID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if err := validateUpdateFileMetadataChanges(meta, titlePtr, descPtr); err != nil {
				return sdkmcp.Preview{}, err
			}
			lines := []string{
				"Update Google Drive file metadata",
				sdkmcp.FormatPreviewField("Account", acc.Alias),
				sdkmcp.FormatPreviewField("File", fmt.Sprintf("%s (id=%s)", meta.Name, meta.ID)),
			}
			var changes []sdkmcp.PreviewChange
			if titlePtr != nil {
				changes = append(changes, sdkmcp.PreviewChange{Field: "Title", Before: meta.Name, After: *titlePtr})
			}
			if descPtr != nil {
				changes = append(changes, sdkmcp.PreviewChange{Field: "Description", Before: meta.Description, After: *descPtr})
			}
			changed, unchanged := sdkmcp.FormatPreviewChanges(changes)
			for _, ch := range changed {
				lines = append(lines, "Change: "+ch)
			}
			if len(unchanged) > 0 {
				lines = append(lines, "Unchanged: "+strings.Join(unchanged, ", "))
			}
			if descPtr != nil {
				if meta.Description != "" {
					lines = append(lines, "WARNING: The existing description will be replaced.")
				}
				lines = append(lines, sdkmcp.FormatPreviewBody("NEW DESCRIPTION", *descPtr))
			}
			return makeDrivePreview(acc, strings.Join(lines, "\n")), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			fileID, titlePtr, descPtr, err := parseUpdateFileMetadataArgs(call)
			if err != nil {
				return nil, err
			}
			meta, err := lookupFileForPreview(ctx, acc, fileID)
			if err != nil {
				return nil, err
			}
			if err = validateUpdateFileMetadataChanges(meta, titlePtr, descPtr); err != nil {
				return nil, err
			}
			var title, desc string
			if titlePtr != nil {
				title = *titlePtr
			}
			if descPtr != nil {
				desc = *descPtr
			}
			res, _, err := acc.Client.drive.UpdateFileMetadataPatch(ctx, drive.UpdateFileMetadataPatchParams{
				FileID:      fileID,
				Title:       title,
				Description: desc,
			})
			if err != nil {
				return nil, mapWriteError(err, "Call google_drive_get_file_metadata to verify the updated file.")
			}
			obj := decodeJSONObject(res.Data)
			if err := verifyWriteResponseID("file", fileID, firstJSONString(obj, "id"), "Call google_drive_get_file_metadata to verify the updated file."); err != nil {
				return nil, err
			}
			return map[string]any{
				"account": acc.Alias,
				"file":    formatFileSummary(obj),
			}, nil
		},
	}
}

// toolMoveFile moves a Google Drive file to a destination folder.
func toolMoveFile(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "move_file",
		Group:               "files_write",
		Description:         "Move a Google Drive file into a destination folder, showing current and destination folders in the confirmation preview.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Move Google Drive file", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":               map[string]any{"type": "string", "description": "Registered account alias."},
				"file_id":               map[string]any{"type": "string", "description": "Google Drive file ID to move."},
				"destination_folder_id": map[string]any{"type": "string", "description": "Destination folder ID."},
			},
			"required":             []string{"file_id", "destination_folder_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			rawFileID, err := call.RequiredString("file_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			fileID, err := validateIdentifier("file_id", rawFileID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			rawDestID, err := call.RequiredString("destination_folder_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			destID, err := validateIdentifier("destination_folder_id", rawDestID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			fileMeta, err := lookupFileForPreview(ctx, acc, fileID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			destMeta, err := lookupFileForPreview(ctx, acc, destID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if err := validateMoveFileTargets(fileMeta, destMeta); err != nil {
				return sdkmcp.Preview{}, err
			}
			currentParents := "none"
			if len(fileMeta.Parents) > 0 {
				parentLabels := make([]string, 0, len(fileMeta.Parents))
				for _, pid := range fileMeta.Parents {
					pMeta, pErr := lookupFileForPreview(ctx, acc, pid)
					if pErr != nil {
						return sdkmcp.Preview{}, pErr
					}
					parentLabels = append(parentLabels, fmt.Sprintf("%s (id=%s)", pMeta.Name, pMeta.ID))
				}
				currentParents = strings.Join(parentLabels, ", ")
			}
			destPerms := lookupPermissionsForPreview(ctx, acc, destID)
			destSharing, destSharingWarn := destPerms.formatSharingSummary(destMeta.Shared)
			lines := []string{
				"Move Google Drive file",
				sdkmcp.FormatPreviewField("Account", acc.Alias),
				sdkmcp.FormatPreviewField("File", fmt.Sprintf("%s (id=%s)", fileMeta.Name, fileMeta.ID)),
				sdkmcp.FormatPreviewField("From folder", currentParents),
				sdkmcp.FormatPreviewField("To folder", fmt.Sprintf("%s (id=%s)", destMeta.Name, destMeta.ID)),
				sdkmcp.FormatPreviewField("Destination shared", destSharing),
			}
			if destSharingWarn != "" {
				lines = append(lines, destSharingWarn)
			} else if strings.HasPrefix(destSharing, "yes") || strings.Contains(destSharing, "more people") {
				lines = append(lines, "WARNING: Moving into a shared folder may grant or change who has access to this file.")
			}
			return makeDrivePreview(acc, strings.Join(lines, "\n")), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawFileID, err := call.RequiredString("file_id")
			if err != nil {
				return nil, err
			}
			fileID, err := validateIdentifier("file_id", rawFileID)
			if err != nil {
				return nil, err
			}
			rawDestID, err := call.RequiredString("destination_folder_id")
			if err != nil {
				return nil, err
			}
			destID, err := validateIdentifier("destination_folder_id", rawDestID)
			if err != nil {
				return nil, err
			}
			fileMeta, err := lookupFileForPreview(ctx, acc, fileID)
			if err != nil {
				return nil, err
			}
			destMeta, err := lookupFileForPreview(ctx, acc, destID)
			if err != nil {
				return nil, err
			}
			if err = validateMoveFileTargets(fileMeta, destMeta); err != nil {
				return nil, err
			}
			supportsAll := true
			res, _, err := acc.Client.drive.MoveFile(ctx, drive.MoveFileParams{
				FileID:            fileID,
				AddParents:        destID,
				RemoveParents:     strings.Join(fileMeta.Parents, ","),
				SupportsAllDrives: &supportsAll,
			})
			if err != nil {
				return nil, mapWriteError(err, "Call google_drive_get_file_metadata to verify the file location.")
			}
			obj := decodeJSONObject(res.Data)
			if err := verifyWriteResponseID("file", fileID, firstJSONString(obj, "id"), "Call google_drive_get_file_metadata to verify the file location."); err != nil {
				return nil, err
			}
			return map[string]any{
				"account": acc.Alias,
				"file":    formatFileSummary(obj),
			}, nil
		},
	}
}

// toolTrashFile moves a Google Drive file to the trash (reversible).
func toolTrashFile(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "trash_file",
		Group:               "files_write",
		Description:         "Move a Google Drive file to trash (reversible via google_drive_untrash_file). Requires human confirmation.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Move Google Drive file to trash", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias."},
				"file_id": map[string]any{"type": "string", "description": "Google Drive file ID to move to trash."},
			},
			"required":             []string{"file_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			rawID, err := call.RequiredString("file_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			fileID, err := validateIdentifier("file_id", rawID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			meta, err := lookupFileForPreview(ctx, acc, fileID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if meta.Trashed != nil && *meta.Trashed {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					sdkmcp.CodeInvalidArguments,
					fmt.Sprintf("File %q (id=%s) is already in trash.", meta.Name, meta.ID),
					"No action needed; use google_drive_untrash_file to restore or google_drive_delete_file_permanently to permanently delete.",
				)
			}
			perms := lookupPermissionsForPreview(ctx, acc, fileID)
			sharingText, sharingWarn := perms.formatSharingSummary(meta.Shared)
			lines := []string{
				"Move Google Drive file to trash",
				sdkmcp.FormatPreviewField("Account", acc.Alias),
				sdkmcp.FormatPreviewField("File", fmt.Sprintf("%s (id=%s)", meta.Name, meta.ID)),
				sdkmcp.FormatPreviewField("MIME type", meta.MIMEType),
				sdkmcp.FormatPreviewField("Owner", formatFileOwners(meta)),
				sdkmcp.FormatPreviewField("Shared with others", sharingText),
			}
			if sharingWarn != "" {
				lines = append(lines, sharingWarn)
			}
			if meta.MIMEType == "application/vnd.google-apps.folder" {
				childSummary, cErr := lookupFolderChildrenSummary(ctx, acc, fileID)
				if cErr != nil {
					return sdkmcp.Preview{}, cErr
				}
				lines = append(lines, sdkmcp.FormatPreviewField("Folder contents", childSummary))
			}
			lines = append(lines, "Reversible: yes (can be restored with google_drive_untrash_file). WARNING: Google Drive automatically and permanently deletes items in trash after 30 days.")
			return makeDrivePreview(acc, strings.Join(lines, "\n")), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawID, err := call.RequiredString("file_id")
			if err != nil {
				return nil, err
			}
			fileID, err := validateIdentifier("file_id", rawID)
			if err != nil {
				return nil, err
			}
			meta, err := lookupFileForPreview(ctx, acc, fileID)
			if err != nil {
				return nil, err
			}
			if meta.Trashed != nil && *meta.Trashed {
				return nil, sdkmcp.NewToolError(
					sdkmcp.CodeInvalidArguments,
					fmt.Sprintf("File %q (id=%s) is already in trash.", meta.Name, meta.ID),
					"No action needed; use google_drive_untrash_file to restore.",
				)
			}
			supportsAll := true
			res, _, err := acc.Client.drive.TrashFile(ctx, drive.TrashFileParams{
				FileID:            fileID,
				SupportsAllDrives: &supportsAll,
			})
			if err != nil {
				return nil, mapWriteError(err, "Call google_drive_get_file_metadata to verify whether the file is trashed.")
			}
			obj := decodeJSONObject(res.Data)
			if err := verifyWriteResponseID("file", fileID, firstJSONString(obj, "id"), "Call google_drive_get_file_metadata to verify whether the file is trashed."); err != nil {
				return nil, err
			}
			return map[string]any{
				"account": acc.Alias,
				"file":    formatFileSummary(obj),
			}, nil
		},
	}
}

// toolUntrashFile restores a Google Drive file from trash.
func toolUntrashFile(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "untrash_file",
		Group:               "files_write",
		Description:         "Restore a Google Drive file from trash. Requires human confirmation.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Restore Google Drive file from trash", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias."},
				"file_id": map[string]any{"type": "string", "description": "Google Drive file ID to restore."},
			},
			"required":             []string{"file_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			rawID, err := call.RequiredString("file_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			fileID, err := validateIdentifier("file_id", rawID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			meta, err := lookupFileForPreview(ctx, acc, fileID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if meta.Trashed == nil || !*meta.Trashed {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					sdkmcp.CodeInvalidArguments,
					fmt.Sprintf("File %q (id=%s) is not currently in trash.", meta.Name, meta.ID),
					"Only trashed files can be restored with google_drive_untrash_file.",
				)
			}
			summary := strings.Join([]string{
				"Restore Google Drive file from trash",
				sdkmcp.FormatPreviewField("Account", acc.Alias),
				sdkmcp.FormatPreviewField("File", fmt.Sprintf("%s (id=%s)", meta.Name, meta.ID)),
				sdkmcp.FormatPreviewField("MIME type", meta.MIMEType),
			}, "\n")
			return makeDrivePreview(acc, summary), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawID, err := call.RequiredString("file_id")
			if err != nil {
				return nil, err
			}
			fileID, err := validateIdentifier("file_id", rawID)
			if err != nil {
				return nil, err
			}
			meta, err := lookupFileForPreview(ctx, acc, fileID)
			if err != nil {
				return nil, err
			}
			if meta.Trashed == nil || !*meta.Trashed {
				return nil, sdkmcp.NewToolError(
					sdkmcp.CodeInvalidArguments,
					fmt.Sprintf("File %q (id=%s) is not currently in trash.", meta.Name, meta.ID),
					"Only trashed files can be restored with google_drive_untrash_file.",
				)
			}
			supportsAll := true
			res, _, err := acc.Client.drive.UntrashFile(ctx, drive.UntrashFileParams{
				FileID:            fileID,
				SupportsAllDrives: &supportsAll,
			})
			if err != nil {
				return nil, mapWriteError(err, "Call google_drive_get_file_metadata to verify whether the file was restored.")
			}
			obj := decodeJSONObject(res.Data)
			if err := verifyWriteResponseID("file", fileID, firstJSONString(obj, "id"), "Call google_drive_get_file_metadata to verify whether the file was restored."); err != nil {
				return nil, err
			}
			return map[string]any{
				"account": acc.Alias,
				"file":    formatFileSummary(obj),
			}, nil
		},
	}
}

// toolCreateComment adds a comment to a Google Drive file.
func toolCreateComment(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_comment",
		Group:               "comments_write",
		Description:         "Create a comment on a Google Drive file. Shows the target file name and full comment text in the confirmation preview.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Create Google Drive comment", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias."},
				"file_id": map[string]any{"type": "string", "description": "Google Drive file ID."},
				"content": map[string]any{"type": "string", "description": "Plain text content of the comment."},
			},
			"required":             []string{"file_id", "content"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			rawID, err := call.RequiredString("file_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			fileID, err := validateIdentifier("file_id", rawID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			content, err := call.RequiredString("content")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			meta, err := lookupFileForPreview(ctx, acc, fileID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			perms := lookupPermissionsForPreview(ctx, acc, fileID)
			sharingText, sharingWarn := perms.formatSharingSummary(meta.Shared)
			lines := []string{
				"Create comment on Google Drive file",
				sdkmcp.FormatPreviewField("Account", acc.Alias),
				sdkmcp.FormatPreviewField("File", fmt.Sprintf("%s (id=%s)", meta.Name, meta.ID)),
				sdkmcp.FormatPreviewField("Shared with others", sharingText),
			}
			if sharingWarn != "" {
				lines = append(lines, sharingWarn)
			}
			lines = append(lines,
				"Collaborators with notification settings on this file may be notified by Google Drive.",
				sdkmcp.FormatPreviewBody("COMMENT", content),
			)
			return makeDrivePreview(acc, strings.Join(lines, "\n")), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawID, err := call.RequiredString("file_id")
			if err != nil {
				return nil, err
			}
			fileID, err := validateIdentifier("file_id", rawID)
			if err != nil {
				return nil, err
			}
			content, err := call.RequiredString("content")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.drive.CreateComment(ctx, drive.CreateCommentParams{
				FileID:  fileID,
				Content: content,
			})
			if err != nil {
				return nil, mapWriteError(err, "Call google_drive_list_comments to verify whether the comment was created.")
			}
			obj := decodeJSONObject(res.Data)
			if err := verifyWriteResponseID("comment", "", firstJSONString(obj, "id"), "Call google_drive_list_comments to verify whether the comment was created."); err != nil {
				return nil, err
			}
			return map[string]any{
				"account": acc.Alias,
				"file_id": fileID,
				"id":      firstJSONString(obj, "id"),
				"content": untrustedMasked("comment_content", firstJSONString(obj, "content")),
			}, nil
		},
	}
}

// toolCreateReply replies to an existing comment on a Google Drive file.
func toolCreateReply(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_reply",
		Group:               "comments_write",
		Description:         "Reply to an existing comment on a Google Drive file. Shows the file name, parent comment author/text, and full reply in the preview.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Reply to Google Drive comment", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias."},
				"file_id":    map[string]any{"type": "string", "description": "Google Drive file ID."},
				"comment_id": map[string]any{"type": "string", "description": "Parent comment ID."},
				"content":    map[string]any{"type": "string", "description": "Plain text reply content."},
			},
			"required":             []string{"file_id", "comment_id", "content"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			rawFileID, err := call.RequiredString("file_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			fileID, err := validateIdentifier("file_id", rawFileID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			rawCommentID, err := call.RequiredString("comment_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			commentID, err := validateIdentifier("comment_id", rawCommentID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			content, err := call.RequiredString("content")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			meta, err := lookupFileForPreview(ctx, acc, fileID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			cmtRes, _, err := acc.Client.drive.GetComment(ctx, drive.GetCommentParams{
				FileID:    fileID,
				CommentID: commentID,
			})
			if err != nil {
				return sdkmcp.Preview{}, mapReadError(err)
			}
			cmtObj := decodeJSONObject(cmtRes.Data)
			if err := verifyReturnedID("comment", commentID, firstJSONString(cmtObj, "id")); err != nil {
				return sdkmcp.Preview{}, err
			}
			authorObj, _ := cmtObj["author"].(map[string]any)
			authorName := firstJSONString(authorObj, "displayName")
			if authorName == "" {
				authorName = "unknown author"
			}
			parentContent := firstJSONString(cmtObj, "content")
			if parentContent == "" {
				parentContent = "(empty)"
			}
			perms := lookupPermissionsForPreview(ctx, acc, fileID)
			sharingText, sharingWarn := perms.formatSharingSummary(meta.Shared)
			lines := []string{
				"Reply to Google Drive comment",
				sdkmcp.FormatPreviewField("Account", acc.Alias),
				sdkmcp.FormatPreviewField("File", fmt.Sprintf("%s (id=%s)", meta.Name, meta.ID)),
				sdkmcp.FormatPreviewField("Shared with others", sharingText),
			}
			if sharingWarn != "" {
				lines = append(lines, sharingWarn)
			}
			lines = append(lines,
				sdkmcp.FormatPreviewField("Parent comment", fmt.Sprintf("id=%s by %s", commentID, authorName)),
				sdkmcp.FormatPreviewBody("PARENT COMMENT", parentContent),
				sdkmcp.FormatPreviewBody("REPLY", content),
			)
			return makeDrivePreview(acc, strings.Join(lines, "\n")), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawFileID, err := call.RequiredString("file_id")
			if err != nil {
				return nil, err
			}
			fileID, err := validateIdentifier("file_id", rawFileID)
			if err != nil {
				return nil, err
			}
			rawCommentID, err := call.RequiredString("comment_id")
			if err != nil {
				return nil, err
			}
			commentID, err := validateIdentifier("comment_id", rawCommentID)
			if err != nil {
				return nil, err
			}
			content, err := call.RequiredString("content")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.drive.CreateReply(ctx, drive.CreateReplyParams{
				FileID:    fileID,
				CommentID: commentID,
				Content:   content,
			})
			if err != nil {
				return nil, mapWriteError(err, "Call google_drive_list_comments to verify whether the reply was posted.")
			}
			obj := decodeJSONObject(res.Data)
			if err := verifyWriteResponseID("reply", "", firstJSONString(obj, "id"), "Call google_drive_list_comments to verify whether the reply was posted."); err != nil {
				return nil, err
			}
			return map[string]any{
				"account":    acc.Alias,
				"file_id":    fileID,
				"comment_id": commentID,
				"id":         firstJSONString(obj, "id"),
				"content":    untrustedMasked("reply_content", firstJSONString(obj, "content")),
			}, nil
		},
	}
}

// extractSpreadsheetRows converts the "values" argument into []json.RawMessage
// preserving exact json.Number values without passing through float64.
func extractSpreadsheetRows(args map[string]any) ([]json.RawMessage, string, error) {
	raw, ok := args["values"]
	if !ok || raw == nil {
		return nil, "", sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			"Parameter \"values\" is required.",
			"Pass a non-empty 2D array of rows, for example [[\"Item\", 100]].",
		)
	}
	outer, ok := raw.([]any)
	if !ok || len(outer) == 0 {
		return nil, "", sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			"Parameter \"values\" must be a non-empty array of rows.",
			"Pass at least one row array, for example [[\"A\", \"B\"]].",
		)
	}
	rows := make([]json.RawMessage, 0, len(outer))
	var previewLines []string
	for idx, item := range outer {
		if _, isArr := item.([]any); !isArr {
			return nil, "", sdkmcp.NewToolError(
				sdkmcp.CodeInvalidArguments,
				fmt.Sprintf("Row %d in \"values\" must be an array.", idx),
				"Each element of values must be an array of cell values.",
			)
		}
		encoded, err := json.Marshal(item)
		if err != nil {
			return nil, "", sdkmcp.NewToolError(
				sdkmcp.CodeInvalidArguments,
				"Failed to encode spreadsheet values.",
				"Provide valid JSON cell values.",
			)
		}
		rows = append(rows, json.RawMessage(encoded))
		previewLines = append(previewLines, fmt.Sprintf("Row %d: %s", idx+1, string(encoded)))
	}
	return rows, strings.Join(previewLines, "\n"), nil
}

// toolUpdateSpreadsheetValues writes rows to an A1 range in a Google Sheet,
// preserving exact numbers and displaying all rows in the confirmation preview.
func toolUpdateSpreadsheetValues(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_spreadsheet_values",
		Group:               "workspace_write",
		Description:         "Write cell values to an A1 range in a Google Sheets spreadsheet. Preserves exact numbers and shows all rows in the confirmation preview.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Update Google Sheets values", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":            map[string]any{"type": "string", "description": "Registered account alias."},
				"spreadsheet_id":     map[string]any{"type": "string", "description": "Google Sheets spreadsheet ID."},
				"range":              map[string]any{"type": "string", "description": "Target A1 range (for example, \"Sheet1!A1:B2\")."},
				"values":             map[string]any{"type": "array", "items": map[string]any{"type": "array"}, "description": "2D array of cell rows to write."},
				"value_input_option": map[string]any{"type": "string", "enum": []string{"RAW", "USER_ENTERED"}, "description": "How Sheets interprets values (default RAW)."},
			},
			"required":             []string{"spreadsheet_id", "range", "values"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			rawID, err := call.RequiredString("spreadsheet_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			sheetID, err := validateIdentifier("spreadsheet_id", rawID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			rng, err := call.RequiredString("range")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			inputOpt, err := call.String("value_input_option")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if inputOpt == "" {
				inputOpt = "RAW"
			}
			if inputOpt != "RAW" && inputOpt != "USER_ENTERED" {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					sdkmcp.CodeInvalidArguments,
					fmt.Sprintf("Invalid value_input_option %q.", inputOpt),
					"Use \"RAW\" or \"USER_ENTERED\".",
				)
			}
			rows, rowsPreview, err := extractSpreadsheetRows(call.Arguments)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			metaRes, _, err := acc.Client.drive.GetSpreadsheet(ctx, drive.GetSpreadsheetParams{
				SpreadsheetID: sheetID,
			})
			if err != nil {
				return sdkmcp.Preview{}, mapReadError(err)
			}
			metaObj := decodeJSONObject(metaRes.Data)
			if err = verifyReturnedID("spreadsheet", sheetID, firstJSONString(metaObj, "spreadsheetId", "spreadsheet_id", "id")); err != nil {
				return sdkmcp.Preview{}, err
			}
			props, _ := metaObj["properties"].(map[string]any)
			title := firstJSONString(props, "title")
			currentPreview, err := lookupCurrentSpreadsheetRangeForPreview(ctx, acc, sheetID, rng)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			summary := strings.Join([]string{
				"Update Google Sheets values",
				sdkmcp.FormatPreviewField("Account", acc.Alias),
				sdkmcp.FormatPreviewField("Spreadsheet", fmt.Sprintf("%s (id=%s)", title, sheetID)),
				sdkmcp.FormatPreviewField("Range", rng),
				sdkmcp.FormatPreviewField("Input option", inputOpt),
				fmt.Sprintf("Rows to write: %d", len(rows)),
				sdkmcp.FormatPreviewBody("CURRENT VALUES (formulas)", currentPreview),
				sdkmcp.FormatPreviewBody("NEW VALUES", rowsPreview),
			}, "\n")
			return makeDrivePreview(acc, summary), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawID, err := call.RequiredString("spreadsheet_id")
			if err != nil {
				return nil, err
			}
			sheetID, err := validateIdentifier("spreadsheet_id", rawID)
			if err != nil {
				return nil, err
			}
			rng, err := call.RequiredString("range")
			if err != nil {
				return nil, err
			}
			inputOpt, err := call.String("value_input_option")
			if err != nil {
				return nil, err
			}
			if inputOpt == "" {
				inputOpt = "RAW"
			}
			rows, _, err := extractSpreadsheetRows(call.Arguments)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.drive.UpdateSpreadsheetValues(ctx, drive.UpdateSpreadsheetValuesParams{
				SpreadsheetID:    sheetID,
				Range:            rng,
				Values:           rows,
				ValueInputOption: inputOpt,
			})
			if err != nil {
				return nil, mapWriteError(err, "Call google_drive_read_spreadsheet_values to verify the updated cells.")
			}
			obj := decodeJSONObject(res.Data)
			if err := verifyWriteResponseID("spreadsheet", sheetID, firstJSONString(obj, "spreadsheetId", "spreadsheet_id", "id"), "Call google_drive_read_spreadsheet_values to verify the updated cells."); err != nil {
				return nil, err
			}
			return map[string]any{
				"account":        acc.Alias,
				"spreadsheet_id": sheetID,
				"updated_range":  firstJSONString(obj, "updatedRange", "updated_range"),
				"updated_rows":   firstJSONInt64Ptr(obj, "updatedRows", "updated_rows"),
				"updated_cells":  firstJSONInt64Ptr(obj, "updatedCells", "updated_cells"),
			}, nil
		},
	}
}

// validateMoveFileTargets verifies that destMeta is a folder and that fileMeta
// is not already located in destMeta.
func validateMoveFileTargets(fileMeta, destMeta filePreviewMeta) error {
	if destMeta.MIMEType != "application/vnd.google-apps.folder" {
		return sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf("Destination %q (id=%s) is not a Google Drive folder (mimeType=%q).", destMeta.Name, destMeta.ID, destMeta.MIMEType),
			"Provide a valid destination folder ID.",
		)
	}
	if slices.Contains(fileMeta.Parents, destMeta.ID) {
		return sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf("File %q (id=%s) is already in folder %q (id=%s).", fileMeta.Name, fileMeta.ID, destMeta.Name, destMeta.ID),
			"Choose a different destination folder.",
		)
	}
	return nil
}

// lookupCurrentSpreadsheetRangeForPreview reads the current values (including
// raw formulas via ValueRenderOption="FORMULA") of rng in sheetID so the
// confirmation preview displays current values alongside new values.
func lookupCurrentSpreadsheetRangeForPreview(ctx context.Context, acc resolvedAccount, sheetID, rng string) (string, error) {
	res, _, err := acc.Client.drive.ReadSpreadsheetValues(ctx, drive.ReadSpreadsheetValuesParams{
		SpreadsheetID:     sheetID,
		Ranges:            []string{rng},
		ValueRenderOption: "FORMULA",
	})
	if err != nil {
		return "", mapReadError(err)
	}
	obj := decodeJSONObject(res.Data)
	if retID := firstJSONString(obj, "spreadsheetId", "spreadsheet_id"); retID != "" {
		if err := verifyReturnedID("spreadsheet", sheetID, retID); err != nil {
			return "", err
		}
	}
	var rawRows []any
	if vr := firstJSONSlice(obj, "valueRanges", "value_ranges"); len(vr) > 0 {
		if m, ok := vr[0].(map[string]any); ok {
			rawRows = firstJSONSlice(m, "values")
		}
	} else {
		rawRows = firstJSONSlice(obj, "values")
	}
	if len(rawRows) == 0 {
		return "(empty)", nil
	}
	lines := make([]string, 0, len(rawRows))
	for idx, row := range rawRows {
		encoded, _ := json.Marshal(row)
		lines = append(lines, fmt.Sprintf("Row %d: %s", idx+1, sdkmcp.MaskSensitiveText(string(encoded))))
	}
	return strings.Join(lines, "\n"), nil
}
