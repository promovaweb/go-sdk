package docsmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	docs "github.com/promovaweb/go-sdk/connectors/composio/google-docs"
)

// deleteTools builds the isolated "delete" group (disabled by default; enabled
// only via WithDelete). Every tool permanently removes document content or
// structure and requires delete permission plus explicit human confirmation.
func deleteTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolDeleteContentRange(reg),
		toolDeleteTab(reg),
		toolDeleteHeader(reg),
		toolDeleteFooter(reg),
	}
}

// toolDeleteContentRange permanently removes a UTF-16 index range from a
// Google Document, showing document title, owners, current text, and range.
func toolDeleteContentRange(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_content_range",
		Description:         "Permanently delete a UTF-16 content range from a Google Document (isolated 'delete' group; requires confirmation).",
		Group:               "delete",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Delete content range from Google Document", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":     map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"document_id": map[string]any{"type": "string", "description": "Google Document ID to delete content from."},
				"start_index": map[string]any{"type": "integer", "description": "Start UTF-16 index (>= 1, inclusive)."},
				"end_index":   map[string]any{"type": "integer", "description": "End UTF-16 index (> start_index, exclusive)."},
				"tab_id":      map[string]any{"type": "string", "description": "Optional target tab ID."},
				"segment_id":  map[string]any{"type": "string", "description": "Optional target header, footer, or footnote segment ID."},
			},
			"required":             []string{"document_id", "start_index", "end_index"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			docID, startIdx, endIdx, tabID, segmentID, err := parseDeleteContentRangeArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			docCtx, err := fetchDocumentContextForPreview(ctx, acc.Client.docs, docID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			tabLabel, err := resolveTabLabelForPreview(docCtx, tabID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			rp, err := extractRangePreview(docCtx, tabID, segmentID, startIdx, endIdx)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			selectedDisplay := rp.SelectedText
			if selectedDisplay == "" {
				selectedDisplay = "(no text)"
			}
			nonTextLine := formatNonTextSummary(rp.NonTextCounts)
			return sdkmcp.Preview{
				Summary: fmt.Sprintf("DELETE content range (start_index=%d, end_index=%d) from Google Document %s on account %s\n%s\n%s\n%s\n%s\n%s%s\n%s\n%s\n%s\n%s",
					startIdx, endIdx, sdkmcp.QuotePreviewLabel(docID), formatAccountDisplay(acc),
					sdkmcp.FormatPreviewField("Title", docCtx.Title),
					sdkmcp.FormatPreviewField("Owners", formatOwnersPreview(docCtx.Owners)),
					sdkmcp.FormatPreviewField("Target", rp.TargetKind),
					sdkmcp.FormatPreviewField("Tab", tabLabel),
					sdkmcp.FormatPreviewField("Segment ID", formatOptionalPreview(segmentID)),
					formatSharedWarning(docCtx.Shared),
					sdkmcp.FormatPreviewField("Context before", formatContextSnippet(rp.BeforeContext, "(start)")),
					sdkmcp.FormatPreviewBody("Text to delete", selectedDisplay),
					sdkmcp.FormatPreviewField("Context after", formatContextSnippet(rp.AfterContext, "(end)")),
					sdkmcp.FormatPreviewField("Non-text items in range", nonTextLine)),
				Details: map[string]any{
					"account":        acc.Alias,
					"account_label":  acc.Label,
					"document_id":    docID,
					"title":          docCtx.Title,
					"owners":         docCtx.Owners,
					"shared":         docCtx.Shared,
					"target_kind":    rp.TargetKind,
					"start_index":    startIdx,
					"end_index":      endIdx,
					"tab_id":         tabID,
					"segment_id":     segmentID,
					"before_context": rp.BeforeContext,
					"selected_text":  rp.SelectedText,
					"after_context":  rp.AfterContext,
					"non_text_items": rp.NonTextCounts,
					"warning":        "Deleting a content range permanently removes the selected content in that range.",
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			docID, startIdx, endIdx, tabID, segmentID, err := parseDeleteContentRangeArgs(call)
			if err != nil {
				return nil, err
			}
			rangeObj := map[string]any{
				"startIndex": startIdx,
				"endIndex":   endIdx,
			}
			if tabID != "" {
				rangeObj["tabId"] = tabID
			}
			if segmentID != "" {
				rangeObj["segmentId"] = segmentID
			}
			rawRange, _ := json.Marshal(rangeObj)
			res, _, err := acc.Client.docs.DeleteContentRange(ctx, docs.DeleteContentRangeParams{
				DocumentID: docID,
				Range:      rawRange,
			})
			if err != nil {
				return nil, mapWriteError(err, "gdocs_read_text")
			}
			if err := verifyWriteReturnedID(res.Data, docID, "gdocs_read_text"); err != nil {
				return nil, err
			}
			return map[string]any{
				"account":     acc.Alias,
				"document_id": docID,
				"start_index": startIdx,
				"end_index":   endIdx,
				"status":      "deleted",
			}, nil
		},
	}
}

// parseDeleteContentRangeArgs validates arguments for delete_content_range.
func parseDeleteContentRangeArgs(call sdkmcp.ToolCall) (string, int64, int64, string, string, error) {
	rawDocID, err := call.String("document_id")
	if err != nil {
		return "", 0, 0, "", "", err
	}
	docID, err := validateIdentifier("document_id", rawDocID)
	if err != nil {
		return "", 0, 0, "", "", err
	}
	startPtr, err := call.IntPtr("start_index")
	if err != nil {
		return "", 0, 0, "", "", err
	}
	endPtr, err := call.IntPtr("end_index")
	if err != nil {
		return "", 0, 0, "", "", err
	}
	rawTabID, err := call.String("tab_id")
	if err != nil {
		return "", 0, 0, "", "", err
	}
	tabID, err := validateOptionalIdentifier("tab_id", rawTabID)
	if err != nil {
		return "", 0, 0, "", "", err
	}
	rawSegID, err := call.String("segment_id")
	if err != nil {
		return "", 0, 0, "", "", err
	}
	segmentID, err := validateOptionalIdentifier("segment_id", rawSegID)
	if err != nil {
		return "", 0, 0, "", "", err
	}
	minStart := 1
	if segmentID != "" {
		minStart = 0
	}
	if startPtr == nil || *startPtr < minStart {
		return "", 0, 0, "", "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter \"start_index\" must be an integer >= %d.", minStart),
			fmt.Sprintf("Provide start_index >= %d.", minStart),
		)
	}
	if endPtr == nil || *endPtr <= *startPtr {
		return "", 0, 0, "", "", sdkmcp.NewToolError(
			"invalid_argument",
			"Parameter \"end_index\" must be strictly greater than start_index.",
			"Provide end_index > start_index.",
		)
	}
	return docID, int64(*startPtr), int64(*endPtr), tabID, segmentID, nil
}

// toolDeleteTab permanently deletes a tab from a Google Document, verifying
// the tab exists and showing its title, content, document title, and owners.
func toolDeleteTab(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_tab",
		Description:         "Permanently delete a tab from a Google Document (isolated 'delete' group; requires confirmation).",
		Group:               "delete",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Delete tab from Google Document", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":     map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"document_id": map[string]any{"type": "string", "description": "Google Document ID containing the tab."},
				"tab_id":      map[string]any{"type": "string", "description": "Tab ID to delete."},
			},
			"required":             []string{"document_id", "tab_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			docID, tabID, err := parseDeleteTabArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			docCtx, err := fetchDocumentContextForPreview(ctx, acc.Client.docs, docID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			tabInfo, found := findPreviewTab(docCtx.Tabs, tabID)
			if !found {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"not_found",
					fmt.Sprintf("Tab %q was not found in document %q.", tabID, docID),
					"Inspect available tabs with gdocs_get_document.",
				)
			}
			beforeText := tabInfo.BodyText
			if beforeText == "" {
				beforeText = "(empty)"
			}
			childLine := ""
			if len(tabInfo.ChildTabTitles) > 0 {
				quoted := make([]string, 0, len(tabInfo.ChildTabTitles))
				for _, ct := range tabInfo.ChildTabTitles {
					quoted = append(quoted, sdkmcp.QuotePreviewLabel(ct))
				}
				childLine = "\nChild tabs also deleted: " + strings.Join(quoted, ", ")
			}
			return sdkmcp.Preview{
				Summary: fmt.Sprintf("DELETE tab %s (%s) from Google Document %s on account %s\n%s\n%s%s%s\n%s",
					sdkmcp.QuotePreviewLabel(tabID), sdkmcp.QuotePreviewLabel(tabInfo.Title), sdkmcp.QuotePreviewLabel(docID), formatAccountDisplay(acc),
					sdkmcp.FormatPreviewField("Document title", docCtx.Title),
					sdkmcp.FormatPreviewField("Owners", formatOwnersPreview(docCtx.Owners)),
					childLine, formatSharedWarning(docCtx.Shared),
					sdkmcp.FormatPreviewBody("Tab content to be deleted", beforeText)),
				Details: map[string]any{
					"account":        acc.Alias,
					"account_label":  acc.Label,
					"document_id":    docID,
					"document_title": docCtx.Title,
					"owners":         docCtx.Owners,
					"shared":         docCtx.Shared,
					"tab_id":         tabID,
					"tab_title":      tabInfo.Title,
					"child_tabs":     tabInfo.ChildTabTitles,
					"before":         beforeText,
					"warning":        "Deleting a tab permanently removes the tab, its child tabs, and all its content.",
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			docID, tabID, err := parseDeleteTabArgs(call)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.docs.DeleteTab(ctx, docs.DeleteTabParams{
				DocumentID: docID,
				TabID:      tabID,
			})
			if err != nil {
				return nil, mapWriteError(err, "gdocs_get_document")
			}
			if err := verifyWriteReturnedID(res.Data, docID, "gdocs_get_document"); err != nil {
				return nil, err
			}
			return map[string]any{
				"account":     acc.Alias,
				"document_id": docID,
				"tab_id":      tabID,
				"status":      "deleted",
			}, nil
		},
	}
}

// parseDeleteTabArgs validates arguments for delete_tab.
func parseDeleteTabArgs(call sdkmcp.ToolCall) (string, string, error) {
	rawDocID, err := call.String("document_id")
	if err != nil {
		return "", "", err
	}
	docID, err := validateIdentifier("document_id", rawDocID)
	if err != nil {
		return "", "", err
	}
	rawTabID, err := call.String("tab_id")
	if err != nil {
		return "", "", err
	}
	tabID, err := validateIdentifier("tab_id", rawTabID)
	if err != nil {
		return "", "", err
	}
	return docID, tabID, nil
}

// findPreviewTab locates tabID in tabs.
func findPreviewTab(tabs []previewTabInfo, tabID string) (previewTabInfo, bool) {
	for _, tb := range tabs {
		if tb.TabID == tabID {
			return tb, true
		}
	}
	return previewTabInfo{}, false
}

// toolDeleteHeader permanently deletes a header from a Google Document.
func toolDeleteHeader(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_header",
		Description:         "Permanently delete a header from a Google Document (isolated 'delete' group; requires confirmation).",
		Group:               "delete",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Delete header from Google Document", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":     map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"document_id": map[string]any{"type": "string", "description": "Google Document ID containing the header."},
				"header_id":   map[string]any{"type": "string", "description": "Header segment ID to delete."},
				"tab_id":      map[string]any{"type": "string", "description": "Optional target tab ID."},
			},
			"required":             []string{"document_id", "header_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			docID, headerID, tabID, err := parseDeleteSegmentArgs(call, "header_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			docCtx, err := fetchDocumentContextForPreview(ctx, acc.Client.docs, docID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			tabLabel, err := resolveTabLabelForPreview(docCtx, tabID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			headers := docCtx.Headers
			if tabID != "" {
				if tb, ok := findPreviewTab(docCtx.Tabs, tabID); ok {
					headers = tb.Headers
				}
			}
			headerText, ok := headers[headerID]
			if !ok {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"not_found",
					fmt.Sprintf("Header %q was not found in document %q.", headerID, docID),
					"Inspect the document with gdocs_get_document.",
				)
			}
			if headerText == "" {
				headerText = "(empty)"
			}
			return sdkmcp.Preview{
				Summary: fmt.Sprintf("DELETE header %s from Google Document %s on account %s\n%s\n%s\n%s%s\n%s",
					sdkmcp.QuotePreviewLabel(headerID), sdkmcp.QuotePreviewLabel(docID), formatAccountDisplay(acc),
					sdkmcp.FormatPreviewField("Title", docCtx.Title),
					sdkmcp.FormatPreviewField("Owners", formatOwnersPreview(docCtx.Owners)),
					sdkmcp.FormatPreviewField("Tab", tabLabel),
					formatSharedWarning(docCtx.Shared),
					sdkmcp.FormatPreviewBody("Header content to be deleted", headerText)),
				Details: map[string]any{
					"account":       acc.Alias,
					"account_label": acc.Label,
					"document_id":   docID,
					"title":         docCtx.Title,
					"owners":        docCtx.Owners,
					"shared":        docCtx.Shared,
					"header_id":     headerID,
					"tab_id":        tabID,
					"before":        headerText,
					"warning":       "Deleting a header permanently removes its content.",
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			docID, headerID, tabID, err := parseDeleteSegmentArgs(call, "header_id")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.docs.DeleteHeader(ctx, docs.DeleteHeaderParams{
				DocumentID: docID,
				HeaderID:   headerID,
				TabID:      tabID,
			})
			if err != nil {
				return nil, mapWriteError(err, "gdocs_get_document")
			}
			if err := verifyWriteReturnedID(res.Data, docID, "gdocs_get_document"); err != nil {
				return nil, err
			}
			return map[string]any{
				"account":     acc.Alias,
				"document_id": docID,
				"header_id":   headerID,
				"status":      "deleted",
			}, nil
		},
	}
}

// toolDeleteFooter permanently deletes a footer from a Google Document.
func toolDeleteFooter(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_footer",
		Description:         "Permanently delete a footer from a Google Document (isolated 'delete' group; requires confirmation).",
		Group:               "delete",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Delete footer from Google Document", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":     map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"document_id": map[string]any{"type": "string", "description": "Google Document ID containing the footer."},
				"footer_id":   map[string]any{"type": "string", "description": "Footer segment ID to delete."},
				"tab_id":      map[string]any{"type": "string", "description": "Optional target tab ID."},
			},
			"required":             []string{"document_id", "footer_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			docID, footerID, tabID, err := parseDeleteSegmentArgs(call, "footer_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			docCtx, err := fetchDocumentContextForPreview(ctx, acc.Client.docs, docID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			tabLabel, err := resolveTabLabelForPreview(docCtx, tabID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			footers := docCtx.Footers
			if tabID != "" {
				if tb, ok := findPreviewTab(docCtx.Tabs, tabID); ok {
					footers = tb.Footers
				}
			}
			footerText, ok := footers[footerID]
			if !ok {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"not_found",
					fmt.Sprintf("Footer %q was not found in document %q.", footerID, docID),
					"Inspect the document with gdocs_get_document.",
				)
			}
			if footerText == "" {
				footerText = "(empty)"
			}
			return sdkmcp.Preview{
				Summary: fmt.Sprintf("DELETE footer %s from Google Document %s on account %s\n%s\n%s\n%s%s\n%s",
					sdkmcp.QuotePreviewLabel(footerID), sdkmcp.QuotePreviewLabel(docID), formatAccountDisplay(acc),
					sdkmcp.FormatPreviewField("Title", docCtx.Title),
					sdkmcp.FormatPreviewField("Owners", formatOwnersPreview(docCtx.Owners)),
					sdkmcp.FormatPreviewField("Tab", tabLabel),
					formatSharedWarning(docCtx.Shared),
					sdkmcp.FormatPreviewBody("Footer content to be deleted", footerText)),
				Details: map[string]any{
					"account":       acc.Alias,
					"account_label": acc.Label,
					"document_id":   docID,
					"title":         docCtx.Title,
					"owners":        docCtx.Owners,
					"shared":        docCtx.Shared,
					"footer_id":     footerID,
					"tab_id":        tabID,
					"before":        footerText,
					"warning":       "Deleting a footer permanently removes its content.",
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			docID, footerID, tabID, err := parseDeleteSegmentArgs(call, "footer_id")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.docs.DeleteFooter(ctx, docs.DeleteFooterParams{
				DocumentID: docID,
				FooterID:   footerID,
				TabID:      tabID,
			})
			if err != nil {
				return nil, mapWriteError(err, "gdocs_get_document")
			}
			if err := verifyWriteReturnedID(res.Data, docID, "gdocs_get_document"); err != nil {
				return nil, err
			}
			return map[string]any{
				"account":     acc.Alias,
				"document_id": docID,
				"footer_id":   footerID,
				"status":      "deleted",
			}, nil
		},
	}
}

// parseDeleteSegmentArgs validates arguments for delete_header and delete_footer.
func parseDeleteSegmentArgs(call sdkmcp.ToolCall, segmentField string) (string, string, string, error) {
	rawDocID, err := call.String("document_id")
	if err != nil {
		return "", "", "", err
	}
	docID, err := validateIdentifier("document_id", rawDocID)
	if err != nil {
		return "", "", "", err
	}
	rawSegID, err := call.String(segmentField)
	if err != nil {
		return "", "", "", err
	}
	segID, err := validateIdentifier(segmentField, rawSegID)
	if err != nil {
		return "", "", "", err
	}
	rawTabID, err := call.String("tab_id")
	if err != nil {
		return "", "", "", err
	}
	tabID, err := validateOptionalIdentifier("tab_id", rawTabID)
	if err != nil {
		return "", "", "", err
	}
	return docID, segID, tabID, nil
}
