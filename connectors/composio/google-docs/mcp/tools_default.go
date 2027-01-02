package docsmcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	docs "github.com/promovaweb/go-sdk/connectors/composio/google-docs"
)

// defaultTools builds the strictly read-only default Google Docs profile.
func defaultTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolListAccounts(reg),
		toolSearchDocuments(reg),
		toolGetDocument(reg),
		toolReadText(reg),
		toolGetEndIndex(reg),
		toolGetFileMetadata(reg),
		toolListPermissions(reg),
		toolGetSpreadsheetValues(reg),
		toolListSpreadsheetCharts(reg),
	}
}

// toolListAccounts lists registered Google Docs accounts for the authenticated
// user (aliases and labels only; never secrets or Composio IDs).
func toolListAccounts(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_accounts",
		Group:       "accounts",
		Default:     true,
		Description: "List the Google Docs accounts registered for the authenticated user (aliases and labels only; no secrets).",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List registered Google Docs accounts"),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"properties":           map[string]any{},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			_ = ctx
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

// toolSearchDocuments searches Google Docs documents via GOOGLEDOCS_SEARCH_DOCUMENTS.
func toolSearchDocuments(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "search_documents",
		Group:       "documents",
		Default:     true,
		Description: "Search Google Docs documents by query, date filters, starred or shared status. Document titles and owner names are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Search Google Docs documents"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":               map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"query":                 map[string]any{"type": "string", "description": "Search query to filter documents by title or content."},
				"order_by":              map[string]any{"type": "string", "description": "Field used to order results (for example, modifiedTime desc)."},
				"starred_only":          map[string]any{"type": "boolean", "description": "When true, return only starred documents."},
				"created_after":         map[string]any{"type": "string", "description": "Filter documents created after this ISO-8601 timestamp or date."},
				"modified_after":        map[string]any{"type": "string", "description": "Filter documents modified after this ISO-8601 timestamp or date."},
				"shared_with_me":        map[string]any{"type": "boolean", "description": "When true, return only documents shared with the user."},
				"include_trashed":       map[string]any{"type": "boolean", "description": "When true, include documents in trash."},
				"include_shared_drives": map[string]any{"type": "boolean", "description": "When true, include documents from shared drives."},
				"response_detail":       map[string]any{"type": "string", "description": "Optional response detail level accepted by Composio."},
				"limit":                 map[string]any{"type": "integer", "description": "Maximum documents to return per page (1-50, default 20)."},
				"page_token":            map[string]any{"type": "string", "description": "Pagination token from a previous search response."},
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
			query, err := call.String("query")
			if err != nil {
				return nil, err
			}
			orderBy, err := call.String("order_by")
			if err != nil {
				return nil, err
			}
			starredOnly, err := call.BoolPtr("starred_only")
			if err != nil {
				return nil, err
			}
			createdAfter, err := call.String("created_after")
			if err != nil {
				return nil, err
			}
			modifiedAfter, err := call.String("modified_after")
			if err != nil {
				return nil, err
			}
			sharedWithMe, err := call.BoolPtr("shared_with_me")
			if err != nil {
				return nil, err
			}
			includeTrashed, err := call.BoolPtr("include_trashed")
			if err != nil {
				return nil, err
			}
			includeSharedDrives, err := call.BoolPtr("include_shared_drives")
			if err != nil {
				return nil, err
			}
			responseDetail, err := call.String("response_detail")
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}

			maxResults := int64(limit)
			res, _, err := acc.Client.docs.SearchDocuments(ctx, docs.SearchDocumentsParams{
				Query:               query,
				OrderBy:             orderBy,
				PageToken:           pageToken,
				MaxResults:          &maxResults,
				StarredOnly:         starredOnly,
				CreatedAfter:        createdAfter,
				ModifiedAfter:       modifiedAfter,
				SharedWithMe:        sharedWithMe,
				IncludeTrashed:      includeTrashed,
				ResponseDetail:      responseDetail,
				IncludeSharedDrives: includeSharedDrives,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			objs := responseObjects(res.Data)
			if len(objs) == 0 {
				return nil, sdkmcp.NewToolError(
					"upstream_error",
					"Google Docs returned an unrecognized search payload.",
					"Retry the search or narrow the query.",
				)
			}

			rawItems, _ := firstJSONArray(objs, "documents", "files", "items")
			items := make([]map[string]any, 0, len(rawItems))
			hiddenTotal := 0
			for _, rawItem := range rawItems {
				itemObj := decodeJSONObject(rawItem)
				if itemObj == nil {
					continue
				}
				entry, hidden := formatDocumentSummary(itemObj)
				hiddenTotal += hidden
				items = append(items, entry)
			}

			nextToken := firstJSONString(objs, "nextPageToken", "next_page_token")
			hasMore := firstJSONBoolPtr(objs, "hasMore", "has_more")
			incompleteSearch := firstJSONBoolPtr(objs, "incompleteSearch", "incomplete_search")
			total := firstJSONInt64Ptr(objs, "total", "total_count", "totalCount", "resultSizeEstimate")

			complete := computeListComplete(pageToken, nextToken, hasMore, incompleteSearch, total, len(items))
			warnings := make([]string, 0)
			if hiddenTotal > 0 {
				warnings = append(warnings, fmt.Sprintf("Removed %d invisible Unicode character(s) from search results.", hiddenTotal))
			}

			out := map[string]any{
				"account":           acc.Alias,
				"documents":         items,
				"count":             len(items),
				"next_page_token":   nextToken,
				"complete":          complete,
				"hidden_removed":    hiddenTotal,
				"security_warnings": warnings,
				"links_fetched":     false,
				"images_fetched":    false,
			}
			if total != nil {
				out["total"] = *total
			}
			return out, nil
		},
	}
}

// formatDocumentSummary extracts safe summary fields for one document entry in
// a search response, wrapping external text as Untrusted.
func formatDocumentSummary(obj map[string]json.RawMessage) (map[string]any, int) {
	objs := []map[string]json.RawMessage{obj}
	hiddenTotal := 0
	entry := map[string]any{
		"document_id":   firstJSONString(objs, "id", "documentId", "document_id"),
		"mime_type":     firstJSONString(objs, "mimeType", "mime_type"),
		"created_time":  firstJSONString(objs, "createdTime", "created_time"),
		"modified_time": firstJSONString(objs, "modifiedTime", "modified_time"),
	}
	if starred := firstJSONBoolPtr(objs, "starred"); starred != nil {
		entry["starred"] = *starred
	}
	if trashed := firstJSONBoolPtr(objs, "trashed"); trashed != nil {
		entry["trashed"] = *trashed
	}
	if u, h := untrustedField("gdocs_document_title", firstJSONString(objs, "name", "title")); u != nil {
		entry["title"] = u
		hiddenTotal += h
	}
	if u, h := untrustedField("gdocs_document_description", firstJSONString(objs, "description")); u != nil {
		entry["description"] = u
		hiddenTotal += h
	}
	if webLink := firstJSONString(objs, "webViewLink", "web_view_link", "url"); webLink != "" {
		entry["web_view_link"] = maskSecrets(webLink)
	}
	if ownersRaw, ok := firstJSONArray(objs, "owners"); ok {
		owners, h := formatDriveUsers(ownersRaw)
		hiddenTotal += h
		entry["owners"] = owners
	}
	return entry, hiddenTotal
}

// formatDriveUsers formats Google Drive user objects (owners or modifiers) with
// display names and email addresses wrapped as Untrusted.
func formatDriveUsers(rawUsers []json.RawMessage) ([]map[string]any, int) {
	users := make([]map[string]any, 0, len(rawUsers))
	hiddenTotal := 0
	for _, rawUser := range rawUsers {
		uObj := decodeJSONObject(rawUser)
		if uObj == nil {
			continue
		}
		uObjs := []map[string]json.RawMessage{uObj}
		userMap := map[string]any{}
		if u, h := untrustedField("gdocs_user_name", firstJSONString(uObjs, "displayName", "display_name", "name")); u != nil {
			userMap["display_name"] = u
			hiddenTotal += h
		}
		if u, h := untrustedField("gdocs_user_email", firstJSONString(uObjs, "emailAddress", "email_address", "email")); u != nil {
			userMap["email_address"] = u
			hiddenTotal += h
		}
		if me := firstJSONBoolPtr(uObjs, "me"); me != nil {
			userMap["me"] = *me
		}
		if len(userMap) > 0 {
			users = append(users, userMap)
		}
	}
	return users, hiddenTotal
}

// toolGetDocument retrieves structured metadata, tabs, and extracted text for a
// Google Document, verifying that the returned document ID matches the request.
func toolGetDocument(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_document",
		Group:       "documents",
		Default:     true,
		Description: "Get a Google Document's metadata, revision ID, tabs, and extracted text by document_id. External text is marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Google Document details"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":              map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"document_id":          map[string]any{"type": "string", "description": "Google Document ID to retrieve."},
				"include_tabs_content": map[string]any{"type": "boolean", "description": "When true, include tab summaries and text for all tabs."},
			},
			"required":             []string{"document_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawDocID, err := call.String("document_id")
			if err != nil {
				return nil, err
			}
			docID, err := validateIdentifier("document_id", rawDocID)
			if err != nil {
				return nil, err
			}
			includeTabs, err := call.BoolPtr("include_tabs_content")
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.docs.GetDocument(ctx, docs.GetDocumentParams{
				ID:                 docID,
				IncludeTabsContent: includeTabs,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			objs := responseObjects(res.Data)
			if len(objs) == 0 {
				return nil, sdkmcp.NewToolError(
					"not_found",
					fmt.Sprintf("Document %q returned an unrecognized payload.", docID),
					"Verify document_id using gdocs_search_documents.",
				)
			}
			returnedID := firstJSONString(objs, "documentId", "document_id", "id")
			if err := verifyReturnedID("document", docID, returnedID, "Verify document_id using gdocs_search_documents."); err != nil {
				return nil, err
			}

			hiddenTotal := 0
			out := map[string]any{
				"account":        acc.Alias,
				"document_id":    returnedID,
				"revision_id":    firstJSONString(objs, "revisionId", "revision_id"),
				"links_fetched":  false,
				"images_fetched": false,
			}

			if u, h := untrustedField("gdocs_document_title", firstJSONString(objs, "title", "name")); u != nil {
				out["title"] = u
				hiddenTotal += h
			}

			rawTabs, _ := firstJSONArray(objs, "tabs")
			tabs := make([]map[string]any, 0, len(rawTabs))
			for _, rawTab := range rawTabs {
				tabObj := decodeJSONObject(rawTab)
				if tabObj == nil {
					continue
				}
				tabEntry, h := formatDocumentTab(tabObj)
				hiddenTotal += h
				tabs = append(tabs, tabEntry)
			}

			var bodyText string
			if len(rawTabs) > 0 {
				if firstTab := decodeJSONObject(rawTabs[0]); firstTab != nil {
					if docTabRaw, ok := firstTab["documentTab"]; ok {
						if docTab := decodeJSONObject(docTabRaw); docTab != nil {
							if bodyRaw, ok := docTab["body"]; ok {
								bodyText = extractDocumentBodyText(bodyRaw)
							}
						}
					}
				}
			}
			if bodyText == "" {
				for _, obj := range objs {
					if bodyRaw, ok := obj["body"]; ok {
						bodyText = extractDocumentBodyText(bodyRaw)
						if bodyText != "" {
							break
						}
					}
				}
			}
			if u, h := untrustedField("gdocs_document_content", bodyText); u != nil {
				out["body_text"] = u
				hiddenTotal += h
			}
			out["tabs"] = tabs

			warnings := make([]string, 0)
			if hiddenTotal > 0 {
				warnings = append(warnings, fmt.Sprintf("Removed %d invisible Unicode character(s) from document content.", hiddenTotal))
			}
			out["hidden_removed"] = hiddenTotal
			out["security_warnings"] = warnings
			return out, nil
		},
	}
}

// formatDocumentTab extracts safe summary fields for one Google Docs tab,
// wrapping tab title and body text as Untrusted.
func formatDocumentTab(tabObj map[string]json.RawMessage) (map[string]any, int) {
	hiddenTotal := 0
	entry := map[string]any{}
	if propsRaw, ok := tabObj["tabProperties"]; ok {
		if props := decodeJSONObject(propsRaw); props != nil {
			pObjs := []map[string]json.RawMessage{props}
			entry["tab_id"] = firstJSONString(pObjs, "tabId", "tab_id")
			if idx := firstJSONInt64Ptr(pObjs, "index"); idx != nil {
				entry["index"] = *idx
			}
			if u, h := untrustedField("gdocs_tab_title", firstJSONString(pObjs, "title")); u != nil {
				entry["title"] = u
				hiddenTotal += h
			}
		}
	}
	if docTabRaw, ok := tabObj["documentTab"]; ok {
		if docTab := decodeJSONObject(docTabRaw); docTab != nil {
			if bodyRaw, ok := docTab["body"]; ok {
				if text := extractDocumentBodyText(bodyRaw); text != "" {
					if u, h := untrustedField("gdocs_document_content", text); u != nil {
						entry["body_text"] = u
						hiddenTotal += h
					}
				}
			}
		}
	}
	return entry, hiddenTotal
}

// toolReadText reads plain text from a Google Document via
// GOOGLEDOCS_GET_DOCUMENT_PLAINTEXT, verifying returned document ID and
// wrapping all external text as Untrusted with secrets masked.
func toolReadText(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "read_text",
		Group:       "documents",
		Default:     true,
		Description: "Read the plain text of a Google Document, optionally including tables, headers, footers, footnotes, and tabs. Content is marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Read Google Document plain text"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":              map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"document_id":          map[string]any{"type": "string", "description": "Google Document ID to read."},
				"include_tables":       map[string]any{"type": "boolean", "description": "Include table content in the plain text output."},
				"include_headers":      map[string]any{"type": "boolean", "description": "Include document header text."},
				"include_footers":      map[string]any{"type": "boolean", "description": "Include document footer text."},
				"include_footnotes":    map[string]any{"type": "boolean", "description": "Include footnote text."},
				"include_tabs_content": map[string]any{"type": "boolean", "description": "Include content from all tabs."},
				"tab_ids":              map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Optional tab IDs to include when include_tabs_content is true."},
			},
			"required":             []string{"document_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawDocID, err := call.String("document_id")
			if err != nil {
				return nil, err
			}
			docID, err := validateIdentifier("document_id", rawDocID)
			if err != nil {
				return nil, err
			}
			includeTables, err := call.BoolPtr("include_tables")
			if err != nil {
				return nil, err
			}
			includeHeaders, err := call.BoolPtr("include_headers")
			if err != nil {
				return nil, err
			}
			includeFooters, err := call.BoolPtr("include_footers")
			if err != nil {
				return nil, err
			}
			includeFootnotes, err := call.BoolPtr("include_footnotes")
			if err != nil {
				return nil, err
			}
			includeTabs, err := call.BoolPtr("include_tabs_content")
			if err != nil {
				return nil, err
			}
			rawTabIDs, err := call.StringSlice("tab_ids")
			if err != nil {
				return nil, err
			}
			tabIDs := make([]string, 0, len(rawTabIDs))
			for _, rawTabID := range rawTabIDs {
				tid, vErr := validateIdentifier("tab_ids", rawTabID)
				if vErr != nil {
					return nil, vErr
				}
				tabIDs = append(tabIDs, tid)
			}

			res, _, err := acc.Client.docs.GetDocumentPlaintext(ctx, docs.GetDocumentPlaintextParams{
				DocumentID:         docID,
				IncludeTables:      includeTables,
				IncludeHeaders:     includeHeaders,
				IncludeFooters:     includeFooters,
				IncludeFootnotes:   includeFootnotes,
				IncludeTabsContent: includeTabs,
				TabIDs:             tabIDs,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			objs := responseObjects(res.Data)
			if len(objs) == 0 {
				return nil, sdkmcp.NewToolError(
					"not_found",
					fmt.Sprintf("Document %q returned an unrecognized plaintext payload.", docID),
					"Verify document_id using gdocs_search_documents.",
				)
			}
			returnedID := firstJSONString(objs, "documentId", "document_id", "id")
			if err := verifyReturnedID("document", docID, returnedID, "Verify document_id using gdocs_search_documents."); err != nil {
				return nil, err
			}

			rawText, found := firstJSONRawString(objs, "text", "plain_text", "plaintext", "plainText", "content", "body")
			if !found {
				return nil, sdkmcp.NewToolError(
					"upstream_error",
					fmt.Sprintf("Document %q response omitted plain text content.", docID),
					"Retry or inspect the document with gdocs_get_document.",
				)
			}

			hiddenTotal := 0
			cleanText, hText := sanitizeExternalText(rawText)
			hiddenTotal += hText

			out := map[string]any{
				"account":        acc.Alias,
				"document_id":    returnedID,
				"text":           sdkmcp.Untrusted("gdocs_document_content", cleanText),
				"empty":          strings.TrimSpace(cleanText) == "",
				"links_fetched":  false,
				"images_fetched": false,
			}
			if u, hTitle := untrustedField("gdocs_document_title", firstJSONString(objs, "title", "name")); u != nil {
				out["title"] = u
				hiddenTotal += hTitle
			}

			warnings := make([]string, 0)
			if hiddenTotal > 0 {
				warnings = append(warnings, fmt.Sprintf("Removed %d invisible Unicode character(s) from document text.", hiddenTotal))
			}
			out["hidden_removed"] = hiddenTotal
			out["security_warnings"] = warnings
			return out, nil
		},
	}
}

// toolGetEndIndex returns the end index of a Google Document (or tab/segment),
// verifying the returned document ID.
func toolGetEndIndex(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_end_index",
		Group:       "documents",
		Default:     true,
		Description: "Get the end index of a Google Document body, tab, or segment.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Google Document end index"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":     map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"document_id": map[string]any{"type": "string", "description": "Google Document ID to inspect."},
				"tab_id":      map[string]any{"type": "string", "description": "Optional tab ID within the document."},
				"segment_id":  map[string]any{"type": "string", "description": "Optional header, footer, or footnote segment ID."},
			},
			"required":             []string{"document_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawDocID, err := call.String("document_id")
			if err != nil {
				return nil, err
			}
			docID, err := validateIdentifier("document_id", rawDocID)
			if err != nil {
				return nil, err
			}
			rawTabID, err := call.String("tab_id")
			if err != nil {
				return nil, err
			}
			tabID, err := validateOptionalIdentifier("tab_id", rawTabID)
			if err != nil {
				return nil, err
			}
			rawSegID, err := call.String("segment_id")
			if err != nil {
				return nil, err
			}
			segmentID, err := validateOptionalIdentifier("segment_id", rawSegID)
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.docs.GetDocumentEndIndex(ctx, docs.GetDocumentEndIndexParams{
				DocumentID: docID,
				TabID:      tabID,
				SegmentID:  segmentID,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			objs := responseObjects(res.Data)
			if len(objs) == 0 {
				return nil, sdkmcp.NewToolError(
					"not_found",
					fmt.Sprintf("Document %q returned an unrecognized end index payload.", docID),
					"Verify document_id using gdocs_search_documents.",
				)
			}
			returnedID := firstJSONString(objs, "documentId", "document_id", "id")
			if err := verifyReturnedID("document", docID, returnedID, "Verify document_id using gdocs_search_documents."); err != nil {
				return nil, err
			}
			endIndex := firstJSONInt64Ptr(objs, "end_index", "endIndex", "index")
			if endIndex == nil {
				return nil, sdkmcp.NewToolError(
					"upstream_error",
					fmt.Sprintf("Document %q response omitted end_index.", docID),
					"Retry or inspect the document with gdocs_get_document.",
				)
			}

			out := map[string]any{
				"account":     acc.Alias,
				"document_id": returnedID,
				"end_index":   *endIndex,
			}
			if tabID != "" {
				out["tab_id"] = tabID
			}
			if segmentID != "" {
				out["segment_id"] = segmentID
			}
			return out, nil
		},
	}
}

// toolGetFileMetadata retrieves Drive metadata for a Google Docs file,
// verifying the returned file ID and marking external text as Untrusted.
func toolGetFileMetadata(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_file_metadata",
		Group:       "drive",
		Default:     true,
		Description: "Get Google Drive file metadata (name, description, owners, timestamps, sharing flags) for a Google Document. External text is marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Google Drive file metadata"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":                      map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"file_id":                      map[string]any{"type": "string", "description": "Google Drive file ID of the document."},
				"fields":                       map[string]any{"type": "string", "description": "Optional Drive partial-response field selector."},
				"supports_all_drives":          map[string]any{"type": "boolean", "description": "Whether the request supports My Drive and shared drives."},
				"include_labels":               map[string]any{"type": "string", "description": "Optional comma-separated Drive label IDs."},
				"include_permissions_for_view": map[string]any{"type": "string", "description": "Optional view for which to include permissions."},
			},
			"required":             []string{"file_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawFileID, err := call.String("file_id")
			if err != nil {
				return nil, err
			}
			fileID, err := validateIdentifier("file_id", rawFileID)
			if err != nil {
				return nil, err
			}
			fields, err := call.String("fields")
			if err != nil {
				return nil, err
			}
			supportsAllDrives, err := call.BoolPtr("supports_all_drives")
			if err != nil {
				return nil, err
			}
			includeLabels, err := call.String("include_labels")
			if err != nil {
				return nil, err
			}
			includePermsView, err := call.String("include_permissions_for_view")
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.docs.GetDriveFileMetadata(ctx, docs.GetDriveFileMetadataParams{
				FileID:                    fileID,
				Fields:                    fields,
				SupportsAllDrives:         supportsAllDrives,
				IncludeLabels:             includeLabels,
				IncludePermissionsForView: includePermsView,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			objs := responseObjects(res.Data)
			if len(objs) == 0 {
				return nil, sdkmcp.NewToolError(
					"not_found",
					fmt.Sprintf("File %q returned an unrecognized metadata payload.", fileID),
					"Verify file_id using gdocs_search_documents.",
				)
			}
			returnedID := firstJSONString(objs, "id", "fileId", "file_id")
			if err := verifyReturnedID("file", fileID, returnedID, "Verify file_id using gdocs_search_documents."); err != nil {
				return nil, err
			}

			hiddenTotal := 0
			out := map[string]any{
				"account":        acc.Alias,
				"file_id":        returnedID,
				"mime_type":      firstJSONString(objs, "mimeType", "mime_type"),
				"created_time":   firstJSONString(objs, "createdTime", "created_time"),
				"modified_time":  firstJSONString(objs, "modifiedTime", "modified_time"),
				"links_fetched":  false,
				"images_fetched": false,
			}
			if u, h := untrustedField("gdocs_file_name", firstJSONString(objs, "name", "title")); u != nil {
				out["name"] = u
				hiddenTotal += h
			}
			if u, h := untrustedField("gdocs_file_description", firstJSONString(objs, "description")); u != nil {
				out["description"] = u
				hiddenTotal += h
			}
			if sizePtr := firstJSONInt64Ptr(objs, "size"); sizePtr != nil {
				out["size_bytes"] = *sizePtr
			}
			if shared := firstJSONBoolPtr(objs, "shared"); shared != nil {
				out["shared"] = *shared
			}
			if trashed := firstJSONBoolPtr(objs, "trashed"); trashed != nil {
				out["trashed"] = *trashed
			}
			if webLink := firstJSONString(objs, "webViewLink", "web_view_link"); webLink != "" {
				out["web_view_link"] = maskSecrets(webLink)
			}
			owners := make([]map[string]any, 0)
			if rawOwners, ok := firstJSONArray(objs, "owners"); ok {
				var h int
				owners, h = formatDriveUsers(rawOwners)
				hiddenTotal += h
			}
			out["owners"] = owners

			warnings := make([]string, 0)
			if hiddenTotal > 0 {
				warnings = append(warnings, fmt.Sprintf("Removed %d invisible Unicode character(s) from file metadata.", hiddenTotal))
			}
			out["hidden_removed"] = hiddenTotal
			out["security_warnings"] = warnings
			return out, nil
		},
	}
}

// toolListPermissions lists Drive sharing permissions on a document with
// verified file ID, pagination complete flag, and Untrusted user fields.
func toolListPermissions(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_permissions",
		Group:       "drive",
		Default:     true,
		Description: "List Google Drive sharing permissions for a document. User names, email addresses, and domains are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Google Drive permissions"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":                      map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"file_id":                      map[string]any{"type": "string", "description": "Google Drive file ID of the document."},
				"limit":                        map[string]any{"type": "integer", "description": "Maximum permissions to return per page (1-50, default 20)."},
				"page_token":                   map[string]any{"type": "string", "description": "Pagination token from a previous permissions response."},
				"supports_all_drives":          map[string]any{"type": "boolean", "description": "Whether the request supports My Drive and shared drives."},
				"use_domain_admin_access":      map[string]any{"type": "boolean", "description": "Use eligible Workspace domain administrator access for a shared drive."},
				"include_permissions_for_view": map[string]any{"type": "string", "description": "Optional view for which to include permissions."},
			},
			"required":             []string{"file_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawFileID, err := call.String("file_id")
			if err != nil {
				return nil, err
			}
			fileID, err := validateIdentifier("file_id", rawFileID)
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
			supportsAllDrives, err := call.BoolPtr("supports_all_drives")
			if err != nil {
				return nil, err
			}
			useDomainAdmin, err := call.BoolPtr("use_domain_admin_access")
			if err != nil {
				return nil, err
			}
			includePermsView, err := call.String("include_permissions_for_view")
			if err != nil {
				return nil, err
			}

			pageSize := int64(limit)
			res, _, err := acc.Client.docs.ListDrivePermissions(ctx, docs.ListDrivePermissionsParams{
				FileID:                    fileID,
				PageSize:                  &pageSize,
				PageToken:                 pageToken,
				SupportsAllDrives:         supportsAllDrives,
				UseDomainAdminAccess:      useDomainAdmin,
				IncludePermissionsForView: includePermsView,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			objs := responseObjects(res.Data)
			if len(objs) == 0 {
				return nil, sdkmcp.NewToolError(
					"not_found",
					fmt.Sprintf("File %q returned an unrecognized permissions payload.", fileID),
					"Verify file_id using gdocs_search_documents.",
				)
			}
			if returnedFileID, hasFileID := firstJSONRawString(objs, "fileId", "file_id"); hasFileID {
				if err := verifyReturnedID("file", fileID, strings.TrimSpace(returnedFileID), "Verify file_id using gdocs_search_documents."); err != nil {
					return nil, err
				}
			}

			rawPerms, ok := firstJSONArray(objs, "permissions", "items")
			if !ok {
				return nil, sdkmcp.NewToolError(
					"upstream_error",
					fmt.Sprintf("File %q response omitted permissions list.", fileID),
					"Verify file_id using gdocs_search_documents.",
				)
			}

			items := make([]map[string]any, 0, len(rawPerms))
			hiddenTotal := 0
			for _, rawPerm := range rawPerms {
				pObj := decodeJSONObject(rawPerm)
				if pObj == nil {
					continue
				}
				pObjs := []map[string]json.RawMessage{pObj}
				permID := firstJSONString(pObjs, "id")
				if permID == "" {
					return nil, sdkmcp.NewToolError(
						"upstream_error",
						"Google Drive returned a permission entry without an ID.",
						"Retry gdocs_list_permissions.",
					)
				}
				entry := map[string]any{
					"permission_id": permID,
					"type":          firstJSONString(pObjs, "type"),
					"role":          firstJSONString(pObjs, "role"),
				}
				if u, h := untrustedField("gdocs_permission_name", firstJSONString(pObjs, "displayName", "display_name")); u != nil {
					entry["display_name"] = u
					hiddenTotal += h
				}
				if u, h := untrustedField("gdocs_permission_email", firstJSONString(pObjs, "emailAddress", "email_address")); u != nil {
					entry["email_address"] = u
					hiddenTotal += h
				}
				if u, h := untrustedField("gdocs_permission_domain", firstJSONString(pObjs, "domain")); u != nil {
					entry["domain"] = u
					hiddenTotal += h
				}
				if deleted := firstJSONBoolPtr(pObjs, "deleted"); deleted != nil {
					entry["deleted"] = *deleted
				}
				items = append(items, entry)
			}

			nextToken := firstJSONString(objs, "nextPageToken", "next_page_token")
			hasMore := firstJSONBoolPtr(objs, "hasMore", "has_more")
			total := firstJSONInt64Ptr(objs, "total", "total_count", "totalCount")
			complete := computeListComplete(pageToken, nextToken, hasMore, nil, total, len(items))

			warnings := make([]string, 0)
			if hiddenTotal > 0 {
				warnings = append(warnings, fmt.Sprintf("Removed %d invisible Unicode character(s) from permission entries.", hiddenTotal))
			}

			out := map[string]any{
				"account":           acc.Alias,
				"file_id":           fileID,
				"permissions":       items,
				"count":             len(items),
				"next_page_token":   nextToken,
				"complete":          complete,
				"hidden_removed":    hiddenTotal,
				"security_warnings": warnings,
			}
			if total != nil {
				out["total"] = *total
			}
			return out, nil
		},
	}
}

// toolGetSpreadsheetValues reads cell values from a Google Sheets spreadsheet
// via GOOGLEDOCS_GET_DOCS_SPREADSHEET_VALUES, verifying spreadsheet_id when
// returned and marking all cell values as Untrusted with secrets masked.
func toolGetSpreadsheetValues(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_spreadsheet_values",
		Group:       "sheets",
		Default:     true,
		Description: "Read values from a Google Sheets range referenced by a Google Document. Cell values are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Google Sheets values"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":                 map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"spreadsheet_id":          map[string]any{"type": "string", "description": "Google Sheets spreadsheet ID."},
				"range":                   map[string]any{"type": "string", "description": "A1 or R1C1 range to read (for example, Sheet1!A1:D10)."},
				"major_dimension":         map[string]any{"type": "string", "description": "Major dimension (ROWS or COLUMNS)."},
				"value_render_option":     map[string]any{"type": "string", "description": "Value render option (FORMATTED_VALUE, UNFORMATTED_VALUE, or FORMULA)."},
				"date_time_render_option": map[string]any{"type": "string", "description": "Date/time render option (SERIAL_NUMBER or FORMATTED_STRING)."},
			},
			"required":             []string{"spreadsheet_id", "range"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawSheetID, err := call.String("spreadsheet_id")
			if err != nil {
				return nil, err
			}
			spreadsheetID, err := validateIdentifier("spreadsheet_id", rawSheetID)
			if err != nil {
				return nil, err
			}
			cellRange, err := call.String("range")
			if err != nil {
				return nil, err
			}
			cellRange = strings.TrimSpace(cellRange)
			if cellRange == "" {
				return nil, sdkmcp.NewToolError(
					"invalid_argument",
					"Parameter \"range\" is required.",
					"Provide an A1 or R1C1 range such as Sheet1!A1:D10.",
				)
			}
			majorDim, err := call.String("major_dimension")
			if err != nil {
				return nil, err
			}
			valueRender, err := call.String("value_render_option")
			if err != nil {
				return nil, err
			}
			dateTimeRender, err := call.String("date_time_render_option")
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.docs.GetSpreadsheetValues(ctx, docs.GetSpreadsheetValuesParams{
				SpreadsheetID:        spreadsheetID,
				Range:                cellRange,
				MajorDimension:       majorDim,
				ValueRenderOption:    valueRender,
				DateTimeRenderOption: dateTimeRender,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			objs := responseObjects(res.Data)
			if len(objs) == 0 {
				return nil, sdkmcp.NewToolError(
					"not_found",
					fmt.Sprintf("Spreadsheet %q returned an unrecognized values payload.", spreadsheetID),
					"Verify spreadsheet_id and range.",
				)
			}
			returnedID := firstJSONString(objs, "spreadsheetId", "spreadsheet_id", "id")
			if err := verifyReturnedID("spreadsheet", spreadsheetID, returnedID, "Verify spreadsheet_id."); err != nil {
				return nil, err
			}

			rawRows, _ := firstJSONArray(objs, "values")
			rows := make([][]sdkmcp.UntrustedText, 0, len(rawRows))
			hiddenTotal := 0
			for _, rawRow := range rawRows {
				var cells []json.RawMessage
				if json.Unmarshal(rawRow, &cells) != nil {
					continue
				}
				rowOut := make([]sdkmcp.UntrustedText, 0, len(cells))
				for _, cellRaw := range cells {
					cellStr := formatSpreadsheetCell(cellRaw)
					clean, h := sanitizeExternalText(cellStr)
					hiddenTotal += h
					rowOut = append(rowOut, sdkmcp.Untrusted("gdocs_spreadsheet_cell", clean))
				}
				rows = append(rows, rowOut)
			}

			warnings := make([]string, 0)
			if hiddenTotal > 0 {
				warnings = append(warnings, fmt.Sprintf("Removed %d invisible Unicode character(s) from spreadsheet cells.", hiddenTotal))
			}

			return map[string]any{
				"account":           acc.Alias,
				"spreadsheet_id":    returnedID,
				"range":             firstJSONString(objs, "range"),
				"major_dimension":   firstJSONString(objs, "majorDimension", "major_dimension"),
				"values":            rows,
				"row_count":         len(rows),
				"complete":          true,
				"hidden_removed":    hiddenTotal,
				"security_warnings": warnings,
			}, nil
		},
	}
}

// formatSpreadsheetCell converts a raw JSON spreadsheet cell scalar into a
// string representation.
func formatSpreadsheetCell(raw json.RawMessage) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return ""
	}
	var s string
	if json.Unmarshal(trimmed, &s) == nil {
		return s
	}
	return string(trimmed)
}

// toolListSpreadsheetCharts lists charts from a Google Sheets spreadsheet,
// verifying the returned spreadsheet ID and marking chart titles as Untrusted.
func toolListSpreadsheetCharts(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_spreadsheet_charts",
		Group:       "sheets",
		Default:     true,
		Description: "List embedded charts from a Google Sheets spreadsheet. Chart and sheet titles are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Google Sheets charts"),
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
			rawSheetID, err := call.String("spreadsheet_id")
			if err != nil {
				return nil, err
			}
			spreadsheetID, err := validateIdentifier("spreadsheet_id", rawSheetID)
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.docs.ListSpreadsheetCharts(ctx, docs.ListSpreadsheetChartsParams{
				SpreadsheetID: spreadsheetID,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			objs := responseObjects(res.Data)
			if len(objs) == 0 {
				return nil, sdkmcp.NewToolError(
					"not_found",
					fmt.Sprintf("Spreadsheet %q returned an unrecognized charts payload.", spreadsheetID),
					"Verify spreadsheet_id.",
				)
			}
			returnedID := firstJSONString(objs, "spreadsheetId", "spreadsheet_id", "id")
			if err := verifyReturnedID("spreadsheet", spreadsheetID, returnedID, "Verify spreadsheet_id."); err != nil {
				return nil, err
			}

			rawCharts, _ := firstJSONArray(objs, "charts", "items")
			charts := make([]map[string]any, 0, len(rawCharts))
			hiddenTotal := 0
			for _, rawChart := range rawCharts {
				cObj := decodeJSONObject(rawChart)
				if cObj == nil {
					continue
				}
				cObjs := []map[string]json.RawMessage{cObj}
				entry := map[string]any{}
				if chartID := firstJSONInt64Ptr(cObjs, "chartId", "chart_id", "id"); chartID != nil {
					entry["chart_id"] = *chartID
				} else if chartIDStr := firstJSONString(cObjs, "chartId", "chart_id", "id"); chartIDStr != "" {
					entry["chart_id"] = chartIDStr
				}
				if u, h := untrustedField("gdocs_chart_title", firstJSONString(cObjs, "title")); u != nil {
					entry["title"] = u
					hiddenTotal += h
				}
				if u, h := untrustedField("gdocs_sheet_title", firstJSONString(cObjs, "sheetTitle", "sheet_title", "sheetName", "sheet_name")); u != nil {
					entry["sheet_title"] = u
					hiddenTotal += h
				}
				charts = append(charts, entry)
			}

			nextToken := firstJSONString(objs, "nextPageToken", "next_page_token")
			hasMore := firstJSONBoolPtr(objs, "hasMore", "has_more")
			total := firstJSONInt64Ptr(objs, "total", "total_count", "totalCount")
			complete := computeListComplete("", nextToken, hasMore, nil, total, len(charts))

			warnings := make([]string, 0)
			if hiddenTotal > 0 {
				warnings = append(warnings, fmt.Sprintf("Removed %d invisible Unicode character(s) from chart metadata.", hiddenTotal))
			}

			out := map[string]any{
				"account":           acc.Alias,
				"spreadsheet_id":    returnedID,
				"charts":            charts,
				"count":             len(charts),
				"complete":          complete,
				"hidden_removed":    hiddenTotal,
				"security_warnings": warnings,
			}
			if total != nil {
				out["total"] = *total
			}
			return out, nil
		},
	}
}
