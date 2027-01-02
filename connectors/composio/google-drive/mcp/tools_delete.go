package drivemcp

import (
	"context"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	drive "github.com/promovaweb/go-sdk/connectors/composio/google-drive"
)

// deleteTools returns the isolated "permanent_delete" tools (requires WithPermanentDelete()).
func deleteTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolDeleteFilePermanently(reg),
		toolEmptyTrash(reg),
	}
}

// toolDeleteFilePermanently permanently deletes a Google Drive file or folder.
func toolDeleteFilePermanently(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_file_permanently",
		Group:               "permanent_delete",
		Description:         "Permanently delete a Google Drive file or folder bypassing trash. Irreversible. Isolated in group permanent_delete; requires WithPermanentDelete(), delete permission, and human confirmation.",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Permanently delete Google Drive file", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias."},
				"file_id": map[string]any{"type": "string", "description": "Google Drive file or folder ID to permanently delete."},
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
			sizeText := "unknown"
			if meta.SizeBytes != nil {
				sizeText = fmt.Sprintf("%d bytes", *meta.SizeBytes)
			}
			trashedText := "unknown"
			if meta.Trashed != nil {
				trashedText = fmt.Sprintf("%t", *meta.Trashed)
			}
			perms := lookupPermissionsForPreview(ctx, acc, fileID)
			sharingText, sharingWarn := perms.formatSharingSummary(meta.Shared)
			lines := []string{
				"PERMANENTLY delete Google Drive file (IRREVERSIBLE)",
				sdkmcp.FormatPreviewField("Account", acc.Alias),
				sdkmcp.FormatPreviewField("File", fmt.Sprintf("%s (id=%s)", meta.Name, meta.ID)),
				sdkmcp.FormatPreviewField("MIME type", meta.MIMEType),
				sdkmcp.FormatPreviewField("Owner", formatFileOwners(meta)),
				sdkmcp.FormatPreviewField("Shared with others", sharingText),
				sdkmcp.FormatPreviewField("Size", sizeText),
				sdkmcp.FormatPreviewField("Currently in trash", trashedText),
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
			lines = append(lines, "WARNING: Permanent deletion bypasses trash and cannot be undone.")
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
			supportsAll := true
			res, _, err := acc.Client.drive.DeleteFileOrFolder(ctx, drive.DeleteFileOrFolderParams{
				FileID:            fileID,
				SupportsAllDrives: &supportsAll,
			})
			if err != nil {
				return nil, mapWriteError(err, "Call google_drive_get_file_metadata to verify whether the file still exists.")
			}
			if err := verifyDeleteConfirmed(res.Data, "file", fileID, "Call google_drive_get_file_metadata to verify whether the file still exists."); err != nil {
				return nil, err
			}
			return map[string]any{
				"account": acc.Alias,
				"file_id": fileID,
				"deleted": true,
			}, nil
		},
	}
}

// toolEmptyTrash permanently deletes all files in Google Drive trash.
func toolEmptyTrash(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "empty_trash",
		Group:               "permanent_delete",
		Description:         "Permanently delete all trashed files in Google Drive (or a shared drive). Irreversible bulk deletion. Isolated in group permanent_delete; requires WithPermanentDelete(), bulk_destructive permission, and human confirmation.",
		Permission:          sdkmcp.PermissionDelete,
		BulkDestructive:     true,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Empty Google Drive trash", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":  map[string]any{"type": "string", "description": "Registered account alias."},
				"drive_id": map[string]any{"type": "string", "description": "Optional shared drive ID whose trash will be emptied."},
			},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			driveID, err := call.String("drive_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			driveLabel := ""
			if driveID != "" {
				if driveID, err = validateIdentifier("drive_id", driveID); err != nil {
					return sdkmcp.Preview{}, err
				}
				dRes, _, dErr := acc.Client.drive.GetDrive(ctx, drive.GetDriveParams{DriveID: driveID})
				if dErr != nil {
					return sdkmcp.Preview{}, mapReadError(dErr)
				}
				dObj := decodeJSONObject(dRes.Data)
				if vErr := verifyReturnedID("shared drive", driveID, firstJSONString(dObj, "id")); vErr != nil {
					return sdkmcp.Preview{}, vErr
				}
				driveLabel = fmt.Sprintf("%s (id=%s)", firstJSONString(dObj, "name"), driveID)
			}
			pageSize := int64(20)
			findParams := drive.FindFileParams{
				Q:        "trashed = true",
				PageSize: &pageSize,
			}
			if driveID != "" {
				includeAll := true
				supportsAll := true
				findParams.DriveID = driveID
				findParams.Corpora = "drive"
				findParams.IncludeItemsFromAllDrives = &includeAll
				findParams.SupportsAllDrives = &supportsAll
			}
			res, _, err := acc.Client.drive.FindFile(ctx, findParams)
			if err != nil {
				return sdkmcp.Preview{}, mapReadError(err)
			}
			obj := decodeJSONObject(res.Data)
			rawFiles := firstJSONSlice(obj, "files", "items")
			nextToken := firstJSONString(obj, "nextPageToken", "next_page_token")
			hasTokenKey := hasAnyKey(obj, "nextPageToken", "next_page_token")
			incompleteSearch, _ := firstJSONBool(obj, "incompleteSearch", "incomplete_search")
			totalPtr := firstJSONInt64Ptr(obj, "total", "totalCount", "total_count")
			complete, _ := listCompleteness(len(rawFiles), pageSize, nextToken, hasTokenKey, incompleteSearch, totalPtr)

			countLine := fmt.Sprintf("Trashed items to delete: %d", len(rawFiles))
			if !complete {
				countLine = fmt.Sprintf("Trashed items to delete: at least %d (more pages exist)", len(rawFiles))
			}
			lines := []string{
				"EMPTY Google Drive trash (IRREVERSIBLE BULK DELETION)",
				sdkmcp.FormatPreviewField("Account", acc.Alias),
				countLine,
			}
			if driveLabel != "" {
				lines = append(lines, sdkmcp.FormatPreviewField("Shared drive", driveLabel))
			}
			for _, entry := range rawFiles {
				if m, ok := entry.(map[string]any); ok {
					lines = append(lines, sdkmcp.FormatPreviewField("Item", fmt.Sprintf("%s (id=%s)", firstJSONString(m, "name"), firstJSONString(m, "id"))))
				}
			}
			lines = append(lines, "WARNING: Emptying trash permanently destroys all trashed items and cannot be undone.")
			return makeDrivePreview(acc, strings.Join(lines, "\n")), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			driveID, err := call.String("drive_id")
			if err != nil {
				return nil, err
			}
			if driveID != "" {
				if driveID, err = validateIdentifier("drive_id", driveID); err != nil {
					return nil, err
				}
			}
			res, _, err := acc.Client.drive.EmptyTrash(ctx, drive.EmptyTrashParams{DriveID: driveID})
			if err != nil {
				return nil, mapWriteError(err, "Call google_drive_find_file with q=\"trashed = true\" to check remaining trashed files.")
			}
			if err := verifyDeleteConfirmed(res.Data, "trash", "", "Call google_drive_find_file with q=\"trashed = true\" to check remaining trashed files."); err != nil {
				return nil, err
			}
			return map[string]any{
				"account":       acc.Alias,
				"drive_id":      driveID,
				"trash_emptied": true,
			}, nil
		},
	}
}
