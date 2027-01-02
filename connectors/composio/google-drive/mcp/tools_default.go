package drivemcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	drive "github.com/promovaweb/go-sdk/connectors/composio/google-drive"
)

// defaultTools builds the read-only default Google Drive profile (13 tools).
func defaultTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolListAccounts(reg),
		toolGetAbout(reg),
		toolFindFile(reg),
		toolFindFolder(reg),
		toolGetFileMetadata(reg),
		toolListSharedDrives(reg),
		toolGetDrive(reg),
		toolListPermissions(reg),
		toolListComments(reg),
		toolListRevisions(reg),
		toolGetDocument(reg),
		toolGetSpreadsheet(reg),
		toolReadSpreadsheetValues(reg),
	}
}

// toolListAccounts lists registered Google Drive accounts for the caller.
func toolListAccounts(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_accounts",
		Group:       "accounts",
		Default:     true,
		Description: "List Google Drive accounts registered for the authenticated user (aliases and labels only; no secrets).",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List registered Google Drive accounts"),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"properties":           map[string]any{},
			"additionalProperties": false,
		}),
		Handler: func(_ context.Context, call sdkmcp.ToolCall) (any, error) {
			summaries := reg.List(call.Identity.Subject)
			items := make([]map[string]any, 0, len(summaries))
			for _, s := range summaries {
				items = append(items, map[string]any{
					"alias": s.Alias,
					"label": s.Label,
				})
			}
			return map[string]any{
				"accounts": items,
				"count":    len(items),
				"complete": true,
			}, nil
		},
	}
}

// toolGetAbout returns the authenticated Google Drive user profile and storage quota.
func toolGetAbout(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_about",
		Group:       "accounts",
		Default:     true,
		Description: "Get Google Drive user info and storage quota. Unknown quota fields are omitted rather than reported as zero.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Google Drive account and quota info"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.drive.GetAbout(ctx, drive.GetAboutParams{
				Fields: "user,storageQuota",
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := decodeJSONObject(res.Data)
			userObj, _ := obj["user"].(map[string]any)
			quotaObj, _ := obj["storageQuota"].(map[string]any)
			quota := map[string]any{}
			if v := firstJSONInt64Ptr(quotaObj, "limit"); v != nil {
				quota["limit_bytes"] = *v
			}
			if v := firstJSONInt64Ptr(quotaObj, "usage"); v != nil {
				quota["usage_bytes"] = *v
			}
			if v := firstJSONInt64Ptr(quotaObj, "usageInDrive"); v != nil {
				quota["usage_in_drive_bytes"] = *v
			}
			if v := firstJSONInt64Ptr(quotaObj, "usageInDriveTrash"); v != nil {
				quota["usage_in_trash_bytes"] = *v
			}
			return map[string]any{
				"account":       acc.Alias,
				"display_name":  untrustedMasked("drive_user_name", firstJSONString(userObj, "displayName")),
				"email_masked":  maskEmail(firstJSONString(userObj, "emailAddress")),
				"storage_quota": quota,
			}, nil
		},
	}
}

// formatFileSummary builds a safe summary map for a Drive file item.
func formatFileSummary(raw map[string]any) map[string]any {
	item := map[string]any{
		"id":            firstJSONString(raw, "id"),
		"name":          untrustedMasked("file_name", firstJSONString(raw, "name")),
		"mime_type":     firstJSONString(raw, "mimeType", "mime_type"),
		"modified_time": firstJSONString(raw, "modifiedTime", "modified_time"),
		"created_time":  firstJSONString(raw, "createdTime", "created_time"),
		"web_view_link": firstJSONString(raw, "webViewLink", "web_view_link"),
	}
	if desc := firstJSONString(raw, "description"); desc != "" {
		item["description"] = untrustedMasked("file_description", desc)
	}
	if sz := firstJSONInt64Ptr(raw, "size"); sz != nil {
		item["size_bytes"] = *sz
	}
	if trashed, ok := firstJSONBool(raw, "trashed"); ok {
		item["trashed"] = trashed
	}
	if shared, ok := firstJSONBool(raw, "shared"); ok {
		item["shared"] = shared
	}
	if parents := firstJSONSlice(raw, "parents"); len(parents) > 0 {
		pList := make([]string, 0, len(parents))
		for _, p := range parents {
			if s, ok := p.(string); ok && strings.TrimSpace(s) != "" {
				pList = append(pList, s)
			}
		}
		item["parents"] = pList
	}
	if owners := firstJSONSlice(raw, "owners"); len(owners) > 0 {
		oList := make([]map[string]any, 0, len(owners))
		for _, o := range owners {
			if om, ok := o.(map[string]any); ok {
				oList = append(oList, map[string]any{
					"display_name": untrustedMasked("owner_name", firstJSONString(om, "displayName")),
					"email_masked": maskEmail(firstJSONString(om, "emailAddress")),
				})
			}
		}
		item["owners"] = oList
	}
	return item
}

// buildFileListResponse formats a Drive file listing with strict completeness.
func buildFileListResponse(alias string, limit int64, raw json.RawMessage) map[string]any {
	obj := decodeJSONObject(raw)
	rawFiles := firstJSONSlice(obj, "files", "items")
	files := make([]map[string]any, 0, len(rawFiles))
	for _, entry := range rawFiles {
		if m, ok := entry.(map[string]any); ok {
			files = append(files, formatFileSummary(m))
		}
	}
	nextToken := firstJSONString(obj, "nextPageToken", "next_page_token")
	hasTokenKey := hasAnyKey(obj, "nextPageToken", "next_page_token")
	incompleteSearch, _ := firstJSONBool(obj, "incompleteSearch", "incomplete_search")
	totalPtr := firstJSONInt64Ptr(obj, "total", "totalCount", "total_count")
	complete, notices := listCompleteness(len(files), limit, nextToken, hasTokenKey, incompleteSearch, totalPtr)

	out := map[string]any{
		"account":         alias,
		"files":           files,
		"count":           len(files),
		"next_page_token": nextToken,
		"complete":        complete,
	}
	if totalPtr != nil {
		out["reported_total"] = *totalPtr
	}
	if len(notices) > 0 {
		out["notices"] = notices
	}
	return out
}

// toolFindFile searches for files in Google Drive by query or folder.
func toolFindFile(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "find_file",
		Group:       "files",
		Default:     true,
		Description: "Search Google Drive files using a Drive query expression (q) and optional folder_id or drive_id. Names and descriptions are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Search Google Drive files"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"q":          map[string]any{"type": "string", "description": "Google Drive search query (for example, \"name contains 'Report'\")."},
				"folder_id":  map[string]any{"type": "string", "description": "Optional folder ID to restrict search."},
				"drive_id":   map[string]any{"type": "string", "description": "Optional shared drive ID to restrict search."},
				"order_by":   map[string]any{"type": "string", "description": "Sort keys."},
				"limit":      map[string]any{"type": "integer", "description": "Maximum files to return (1-50, default 20)."},
				"page_token": map[string]any{"type": "string", "description": "Pagination token from a previous response."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			q, err := call.String("q")
			if err != nil {
				return nil, err
			}
			folderID, err := call.String("folder_id")
			if err != nil {
				return nil, err
			}
			if folderID != "" {
				if folderID, err = validateIdentifier("folder_id", folderID); err != nil {
					return nil, err
				}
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
			orderBy, err := call.String("order_by")
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.drive.FindFile(ctx, drive.FindFileParams{
				Q:         q,
				FolderID:  folderID,
				DriveID:   driveID,
				OrderBy:   orderBy,
				PageSize:  &limit,
				PageToken: pageToken,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			return buildFileListResponse(acc.Alias, limit, res.Data), nil
		},
	}
}

// toolFindFolder searches for folders in Google Drive by exact or partial name.
func toolFindFolder(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "find_folder",
		Group:       "files",
		Default:     true,
		Description: "Find Google Drive folders by exact name, substring, or parent folder ID. Folder names are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Find Google Drive folders"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":          map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"name_exact":       map[string]any{"type": "string", "description": "Exact folder name to match."},
				"name_contains":    map[string]any{"type": "string", "description": "Substring to match inside folder names."},
				"parent_folder_id": map[string]any{"type": "string", "description": "Parent folder ID to search inside."},
				"limit":            map[string]any{"type": "integer", "description": "Maximum folders to return (1-50, default 20)."},
				"page_token":       map[string]any{"type": "string", "description": "Pagination token from a previous response."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			nameExact, err := call.String("name_exact")
			if err != nil {
				return nil, err
			}
			nameContains, err := call.String("name_contains")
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
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.drive.FindFolder(ctx, drive.FindFolderParams{
				NameExact:      nameExact,
				NameContains:   nameContains,
				ParentFolderID: parentID,
				PageSize:       &limit,
				PageToken:      pageToken,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			return buildFileListResponse(acc.Alias, limit, res.Data), nil
		},
	}
}

// toolGetFileMetadata reads metadata for a single file and verifies the returned ID.
func toolGetFileMetadata(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_file_metadata",
		Group:       "files",
		Default:     true,
		Description: "Get metadata for a single Google Drive file by file_id. Refuses empty or mismatched IDs returned by the upstream API.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Google Drive file metadata"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"file_id": map[string]any{"type": "string", "description": "Google Drive file ID."},
			},
			"required":             []string{"file_id"},
			"additionalProperties": false,
		}),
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
			res, _, err := acc.Client.drive.GetFileMetadata(ctx, drive.GetFileMetadataParams{
				FileID:            fileID,
				SupportsAllDrives: &supportsAll,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := decodeJSONObject(res.Data)
			if err := verifyReturnedID("file", fileID, firstJSONString(obj, "id")); err != nil {
				return nil, err
			}
			return map[string]any{
				"account": acc.Alias,
				"file":    formatFileSummary(obj),
			}, nil
		},
	}
}

// toolListSharedDrives lists shared drives accessible to the account.
func toolListSharedDrives(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_shared_drives",
		Group:       "drives",
		Default:     true,
		Description: "List Google Shared Drives accessible to the registered account. Drive names are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Google Shared Drives"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"q":          map[string]any{"type": "string", "description": "Optional shared drive search query."},
				"limit":      map[string]any{"type": "integer", "description": "Maximum shared drives to return (1-50, default 20)."},
				"page_token": map[string]any{"type": "string", "description": "Pagination token from a previous response."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			q, err := call.String("q")
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.drive.ListSharedDrives(ctx, drive.ListSharedDrivesParams{
				Q:         q,
				PageSize:  &limit,
				PageToken: pageToken,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := decodeJSONObject(res.Data)
			rawDrives := firstJSONSlice(obj, "drives", "items")
			drives := make([]map[string]any, 0, len(rawDrives))
			for _, entry := range rawDrives {
				if m, ok := entry.(map[string]any); ok {
					d := map[string]any{
						"id":           firstJSONString(m, "id"),
						"name":         untrustedMasked("shared_drive_name", firstJSONString(m, "name")),
						"created_time": firstJSONString(m, "createdTime", "created_time"),
					}
					if hidden, ok := firstJSONBool(m, "hidden"); ok {
						d["hidden"] = hidden
					}
					drives = append(drives, d)
				}
			}
			nextToken := firstJSONString(obj, "nextPageToken", "next_page_token")
			hasTokenKey := hasAnyKey(obj, "nextPageToken", "next_page_token")
			totalPtr := firstJSONInt64Ptr(obj, "total", "totalCount", "total_count")
			complete, notices := listCompleteness(len(drives), limit, nextToken, hasTokenKey, false, totalPtr)
			out := map[string]any{
				"account":         acc.Alias,
				"drives":          drives,
				"count":           len(drives),
				"next_page_token": nextToken,
				"complete":        complete,
			}
			if len(notices) > 0 {
				out["notices"] = notices
			}
			return out, nil
		},
	}
}

// toolGetDrive reads metadata for a single shared drive and verifies the returned ID.
func toolGetDrive(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_drive",
		Group:       "drives",
		Default:     true,
		Description: "Get metadata for a single Google Shared Drive by drive_id. Refuses empty or mismatched IDs returned by the upstream API.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Google Shared Drive metadata"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":  map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"drive_id": map[string]any{"type": "string", "description": "Google Shared Drive ID."},
			},
			"required":             []string{"drive_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawID, err := call.RequiredString("drive_id")
			if err != nil {
				return nil, err
			}
			driveID, err := validateIdentifier("drive_id", rawID)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.drive.GetDrive(ctx, drive.GetDriveParams{DriveID: driveID})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := decodeJSONObject(res.Data)
			if err := verifyReturnedID("shared drive", driveID, firstJSONString(obj, "id")); err != nil {
				return nil, err
			}
			out := map[string]any{
				"account":      acc.Alias,
				"id":           firstJSONString(obj, "id"),
				"name":         untrustedMasked("shared_drive_name", firstJSONString(obj, "name")),
				"created_time": firstJSONString(obj, "createdTime", "created_time"),
			}
			if hidden, ok := firstJSONBool(obj, "hidden"); ok {
				out["hidden"] = hidden
			}
			return out, nil
		},
	}
}

// toolListPermissions lists sharing permissions on a file or shared drive.
func toolListPermissions(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_permissions",
		Group:       "sharing",
		Default:     true,
		Description: "List sharing permissions for a Google Drive file or shared drive. Emails are masked and display names are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Google Drive permissions"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"file_id":    map[string]any{"type": "string", "description": "Google Drive file or shared drive ID."},
				"limit":      map[string]any{"type": "integer", "description": "Maximum permissions to return (1-50, default 20)."},
				"page_token": map[string]any{"type": "string", "description": "Pagination token from a previous response."},
			},
			"required":             []string{"file_id"},
			"additionalProperties": false,
		}),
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
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}
			supportsAll := true
			res, _, err := acc.Client.drive.ListPermissions(ctx, drive.ListPermissionsParams{
				FileID:            fileID,
				PageSize:          &limit,
				PageToken:         pageToken,
				SupportsAllDrives: &supportsAll,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := decodeJSONObject(res.Data)
			rawPerms := firstJSONSlice(obj, "permissions", "items")
			perms := make([]map[string]any, 0, len(rawPerms))
			for _, entry := range rawPerms {
				if m, ok := entry.(map[string]any); ok {
					perms = append(perms, map[string]any{
						"id":           firstJSONString(m, "id"),
						"type":         firstJSONString(m, "type"),
						"role":         firstJSONString(m, "role"),
						"domain":       firstJSONString(m, "domain"),
						"email_masked": maskEmail(firstJSONString(m, "emailAddress", "email_address")),
						"display_name": untrustedMasked("permission_display_name", firstJSONString(m, "displayName", "display_name")),
					})
				}
			}
			nextToken := firstJSONString(obj, "nextPageToken", "next_page_token")
			hasTokenKey := hasAnyKey(obj, "nextPageToken", "next_page_token")
			totalPtr := firstJSONInt64Ptr(obj, "total", "totalCount", "total_count")
			complete, notices := listCompleteness(len(perms), limit, nextToken, hasTokenKey, false, totalPtr)
			out := map[string]any{
				"account":         acc.Alias,
				"file_id":         fileID,
				"permissions":     perms,
				"count":           len(perms),
				"next_page_token": nextToken,
				"complete":        complete,
			}
			if len(notices) > 0 {
				out["notices"] = notices
			}
			return out, nil
		},
	}
}

// toolListComments lists comments on a Google Drive file.
func toolListComments(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_comments",
		Group:       "comments",
		Default:     true,
		Description: "List comments on a Google Drive file. Comment content and author names are masked for secrets and marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Google Drive comments"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":         map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"file_id":         map[string]any{"type": "string", "description": "Google Drive file ID."},
				"include_deleted": map[string]any{"type": "boolean", "description": "Whether to include deleted comments."},
				"limit":           map[string]any{"type": "integer", "description": "Maximum comments to return (1-50, default 20)."},
				"page_token":      map[string]any{"type": "string", "description": "Pagination token from a previous response."},
			},
			"required":             []string{"file_id"},
			"additionalProperties": false,
		}),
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
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			incDel, err := call.BoolPtr("include_deleted")
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.drive.ListComments(ctx, drive.ListCommentsParams{
				FileID:         fileID,
				IncludeDeleted: incDel,
				PageSize:       &limit,
				PageToken:      pageToken,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := decodeJSONObject(res.Data)
			rawComments := firstJSONSlice(obj, "comments", "items")
			comments := make([]map[string]any, 0, len(rawComments))
			for _, entry := range rawComments {
				if m, ok := entry.(map[string]any); ok {
					authorObj, _ := m["author"].(map[string]any)
					c := map[string]any{
						"id":            firstJSONString(m, "id"),
						"author":        untrustedMasked("comment_author", firstJSONString(authorObj, "displayName")),
						"content":       untrustedMasked("comment_content", firstJSONString(m, "content")),
						"created_time":  firstJSONString(m, "createdTime", "created_time"),
						"modified_time": firstJSONString(m, "modifiedTime", "modified_time"),
					}
					if resolved, ok := firstJSONBool(m, "resolved"); ok {
						c["resolved"] = resolved
					}
					comments = append(comments, c)
				}
			}
			nextToken := firstJSONString(obj, "nextPageToken", "next_page_token")
			hasTokenKey := hasAnyKey(obj, "nextPageToken", "next_page_token")
			totalPtr := firstJSONInt64Ptr(obj, "total", "totalCount", "total_count")
			complete, notices := listCompleteness(len(comments), limit, nextToken, hasTokenKey, false, totalPtr)
			out := map[string]any{
				"account":         acc.Alias,
				"file_id":         fileID,
				"comments":        comments,
				"count":           len(comments),
				"next_page_token": nextToken,
				"complete":        complete,
			}
			if len(notices) > 0 {
				out["notices"] = notices
			}
			return out, nil
		},
	}
}

// toolListRevisions lists revision history for a Google Drive file.
func toolListRevisions(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_revisions",
		Group:       "files",
		Default:     true,
		Description: "List revision history for a Google Drive file.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Google Drive file revisions"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"file_id":    map[string]any{"type": "string", "description": "Google Drive file ID."},
				"limit":      map[string]any{"type": "integer", "description": "Maximum revisions to return (1-50, default 20)."},
				"page_token": map[string]any{"type": "string", "description": "Pagination token from a previous response."},
			},
			"required":             []string{"file_id"},
			"additionalProperties": false,
		}),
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
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}
			supportsAll := true
			res, _, err := acc.Client.drive.ListRevisions(ctx, drive.ListRevisionsParams{
				FileID:            fileID,
				PageSize:          &limit,
				PageToken:         pageToken,
				SupportsAllDrives: &supportsAll,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := decodeJSONObject(res.Data)
			rawRevs := firstJSONSlice(obj, "revisions", "items")
			revs := make([]map[string]any, 0, len(rawRevs))
			for _, entry := range rawRevs {
				if m, ok := entry.(map[string]any); ok {
					modUser, _ := m["lastModifyingUser"].(map[string]any)
					r := map[string]any{
						"id":                 firstJSONString(m, "id"),
						"mime_type":          firstJSONString(m, "mimeType", "mime_type"),
						"modified_time":      firstJSONString(m, "modifiedTime", "modified_time"),
						"last_modified_by":   untrustedMasked("revision_author", firstJSONString(modUser, "displayName")),
						"last_modified_mail": maskEmail(firstJSONString(modUser, "emailAddress")),
					}
					if sz := firstJSONInt64Ptr(m, "size"); sz != nil {
						r["size_bytes"] = *sz
					}
					revs = append(revs, r)
				}
			}
			nextToken := firstJSONString(obj, "nextPageToken", "next_page_token")
			hasTokenKey := hasAnyKey(obj, "nextPageToken", "next_page_token")
			totalPtr := firstJSONInt64Ptr(obj, "total", "totalCount", "total_count")
			complete, notices := listCompleteness(len(revs), limit, nextToken, hasTokenKey, false, totalPtr)
			out := map[string]any{
				"account":         acc.Alias,
				"file_id":         fileID,
				"revisions":       revs,
				"count":           len(revs),
				"next_page_token": nextToken,
				"complete":        complete,
			}
			if len(notices) > 0 {
				out["notices"] = notices
			}
			return out, nil
		},
	}
}

// extractGoogleDocText extracts plain text from a Google Docs JSON body object.
func extractGoogleDocText(obj map[string]any) string {
	body, ok := obj["body"].(map[string]any)
	if !ok {
		return firstJSONString(obj, "content", "text")
	}
	content := firstJSONSlice(body, "content")
	var b strings.Builder
	for _, elem := range content {
		em, ok := elem.(map[string]any)
		if !ok {
			continue
		}
		para, ok := em["paragraph"].(map[string]any)
		if !ok {
			continue
		}
		for _, pe := range firstJSONSlice(para, "elements") {
			pem, ok := pe.(map[string]any)
			if !ok {
				continue
			}
			if tr, ok := pem["textRun"].(map[string]any); ok {
				if txt, ok := tr["content"].(string); ok {
					b.WriteString(txt)
				}
			}
		}
	}
	return b.String()
}

// toolGetDocument reads a Google Docs document, verifies its documentId, and
// masks secrets in the extracted text.
func toolGetDocument(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_document",
		Group:       "workspace",
		Default:     true,
		Description: "Read a Google Docs document by document_id. Verifies the returned documentId, masks secrets, and marks title and body as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Read Google Docs document"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":     map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"document_id": map[string]any{"type": "string", "description": "Google Docs document ID."},
			},
			"required":             []string{"document_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawID, err := call.RequiredString("document_id")
			if err != nil {
				return nil, err
			}
			docID, err := validateIdentifier("document_id", rawID)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.drive.GetDocument(ctx, drive.GetDocumentParams{
				DocumentID: docID,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := decodeJSONObject(res.Data)
			if err := verifyReturnedID("document", docID, firstJSONString(obj, "documentId", "document_id", "id")); err != nil {
				return nil, err
			}
			return map[string]any{
				"account":     acc.Alias,
				"document_id": docID,
				"revision_id": firstJSONString(obj, "revisionId", "revision_id"),
				"title":       untrustedMasked("document_title", firstJSONString(obj, "title")),
				"text":        untrustedMasked("document_body", extractGoogleDocText(obj)),
			}, nil
		},
	}
}

// toolGetSpreadsheet reads Google Sheets metadata and sheet titles, verifying spreadsheetId.
func toolGetSpreadsheet(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_spreadsheet",
		Group:       "workspace",
		Default:     true,
		Description: "Get metadata and sheet tabs for a Google Sheets spreadsheet by spreadsheet_id. Verifies spreadsheetId and marks titles as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Google Sheets metadata"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":        map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"spreadsheet_id": map[string]any{"type": "string", "description": "Google Sheets spreadsheet ID."},
			},
			"required":             []string{"spreadsheet_id"},
			"additionalProperties": false,
		}),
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
			res, _, err := acc.Client.drive.GetSpreadsheet(ctx, drive.GetSpreadsheetParams{
				SpreadsheetID: sheetID,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := decodeJSONObject(res.Data)
			if err := verifyReturnedID("spreadsheet", sheetID, firstJSONString(obj, "spreadsheetId", "spreadsheet_id", "id")); err != nil {
				return nil, err
			}
			props, _ := obj["properties"].(map[string]any)
			rawSheets := firstJSONSlice(obj, "sheets")
			sheets := make([]map[string]any, 0, len(rawSheets))
			for _, s := range rawSheets {
				if sm, ok := s.(map[string]any); ok {
					sp, _ := sm["properties"].(map[string]any)
					entry := map[string]any{
						"title": untrustedMasked("sheet_title", firstJSONString(sp, "title")),
					}
					if sid := firstJSONInt64Ptr(sp, "sheetId"); sid != nil {
						entry["sheet_id"] = *sid
					}
					sheets = append(sheets, entry)
				}
			}
			return map[string]any{
				"account":        acc.Alias,
				"spreadsheet_id": sheetID,
				"title":          untrustedMasked("spreadsheet_title", firstJSONString(props, "title")),
				"sheets":         sheets,
				"count":          len(sheets),
			}, nil
		},
	}
}

// sanitizeSpreadsheetValues masks secrets in every cell string and wraps cells
// as Untrusted values while preserving exact numbers via json.Number.
func sanitizeSpreadsheetValues(rawRows []any) [][]any {
	rows := make([][]any, 0, len(rawRows))
	for _, r := range rawRows {
		rowSlice, ok := r.([]any)
		if !ok {
			continue
		}
		cleanRow := make([]any, 0, len(rowSlice))
		for _, cell := range rowSlice {
			switch v := cell.(type) {
			case string:
				cleanRow = append(cleanRow, untrustedMasked("spreadsheet_cell", v))
			case json.Number:
				cleanRow = append(cleanRow, v.String())
			default:
				cleanRow = append(cleanRow, untrustedMasked("spreadsheet_cell", fmt.Sprint(v)))
			}
		}
		rows = append(rows, cleanRow)
	}
	return rows
}

// toolReadSpreadsheetValues reads one or more A1 ranges from a Google Sheet.
func toolReadSpreadsheetValues(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "read_spreadsheet_values",
		Group:       "workspace",
		Default:     true,
		Description: "Read cell values from one or more A1 ranges of a Google Sheets spreadsheet. Cell values are masked for secrets and marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Read Google Sheets values"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":        map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"spreadsheet_id": map[string]any{"type": "string", "description": "Google Sheets spreadsheet ID."},
				"ranges":         map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "One or more A1 ranges (for example, [\"Sheet1!A1:D20\"])."},
			},
			"required":             []string{"spreadsheet_id", "ranges"},
			"additionalProperties": false,
		}),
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
			ranges, err := call.StringSlice("ranges")
			if err != nil {
				return nil, err
			}
			if len(ranges) == 0 {
				return nil, sdkmcp.NewToolError(
					sdkmcp.CodeInvalidArguments,
					"Parameter \"ranges\" must contain at least one A1 range.",
					"Provide at least one range such as [\"Sheet1!A1:D10\"].",
				)
			}
			res, _, err := acc.Client.drive.ReadSpreadsheetValues(ctx, drive.ReadSpreadsheetValuesParams{
				SpreadsheetID: sheetID,
				Ranges:        ranges,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := decodeJSONObject(res.Data)
			if retID := firstJSONString(obj, "spreadsheetId", "spreadsheet_id"); retID != "" {
				if err := verifyReturnedID("spreadsheet", sheetID, retID); err != nil {
					return nil, err
				}
			}
			rawRanges := firstJSONSlice(obj, "valueRanges", "value_ranges")
			outRanges := make([]map[string]any, 0, len(rawRanges))
			for _, vr := range rawRanges {
				if m, ok := vr.(map[string]any); ok {
					outRanges = append(outRanges, map[string]any{
						"range":  firstJSONString(m, "range"),
						"values": sanitizeSpreadsheetValues(firstJSONSlice(m, "values")),
					})
				}
			}
			if len(outRanges) == 0 {
				if direct := firstJSONSlice(obj, "values"); direct != nil {
					outRanges = append(outRanges, map[string]any{
						"range":  firstJSONString(obj, "range"),
						"values": sanitizeSpreadsheetValues(direct),
					})
				}
			}
			return map[string]any{
				"account":        acc.Alias,
				"spreadsheet_id": sheetID,
				"value_ranges":   outRanges,
				"count":          len(outRanges),
			}, nil
		},
	}
}
