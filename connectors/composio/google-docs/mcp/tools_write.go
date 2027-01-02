package docsmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	docs "github.com/promovaweb/go-sdk/connectors/composio/google-docs"
)

// writeTools builds the optional "write" group (disabled in the read-only
// default profile; requires write permission and explicit human confirmation).
func writeTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolCreateDocument(reg),
		toolCopyDocument(reg),
		toolAppendText(reg),
		toolInsertText(reg),
		toolReplaceAllText(reg),
		toolCreateTab(reg),
	}
}

// toolCreateDocument creates a new Google Document (plain text or Markdown)
// with human confirmation showing full title, format, and body text.
func toolCreateDocument(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_document",
		Description:         "Create a new Google Document with a title and optional plain text or Markdown content (requires confirmation).",
		Group:               "write",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Create Google Document", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":     map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"title":       map[string]any{"type": "string", "description": "Title for the new Google Document."},
				"text":        map[string]any{"type": "string", "description": "Optional initial body text or Markdown content."},
				"is_markdown": map[string]any{"type": "boolean", "description": "When true, render text as Markdown via GOOGLEDOCS_CREATE_DOCUMENT_MARKDOWN."},
			},
			"required":             []string{"title"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			title, text, isMarkdown, err := parseCreateDocumentArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			formatLabel := "plain_text"
			if isMarkdown {
				formatLabel = "markdown"
			}
			displayBody := text
			if displayBody == "" {
				displayBody = "(empty)"
			}
			return sdkmcp.Preview{
				Summary: fmt.Sprintf("Create Google Document on account %s\n%s\n%s\n%s",
					formatAccountDisplay(acc),
					sdkmcp.FormatPreviewField("Title", title),
					sdkmcp.FormatPreviewField("Format", formatLabel),
					sdkmcp.FormatPreviewBody("Initial content", displayBody)),
				Details: map[string]any{
					"account":       acc.Alias,
					"account_label": acc.Label,
					"title":         title,
					"is_markdown":   isMarkdown,
					"format":        formatLabel,
					"text":          text,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			title, text, isMarkdown, err := parseCreateDocumentArgs(call)
			if err != nil {
				return nil, err
			}
			var res docs.ToolResult
			if isMarkdown {
				res, _, err = acc.Client.docs.CreateDocumentMarkdown(ctx, docs.CreateDocumentMarkdownParams{
					Title:        title,
					MarkdownText: text,
				})
			} else {
				res, _, err = acc.Client.docs.CreateDocument(ctx, docs.CreateDocumentParams{
					Title: title,
					Text:  text,
				})
			}
			if err != nil {
				return nil, mapWriteError(err, "gdocs_search_documents")
			}
			objs := responseObjects(res.Data)
			docID := firstJSONString(objs, "documentId", "document_id", "id")
			if docID == "" {
				return nil, &sdkmcp.ToolError{
					Code:      "uncertain_outcome",
					Message:   "Google Docs did not return a document ID for the new document; it may already have been created.",
					Hint:      "Inspect existing documents with gdocs_search_documents before retrying.",
					Retryable: false,
				}
			}
			return map[string]any{
				"account":     acc.Alias,
				"document_id": docID,
				"title":       sdkmcp.Untrusted("gdocs_document_title", maskSecrets(title)),
				"is_markdown": isMarkdown,
				"status":      "created",
			}, nil
		},
	}
}

// parseCreateDocumentArgs validates arguments for create_document.
func parseCreateDocumentArgs(call sdkmcp.ToolCall) (string, string, bool, error) {
	rawTitle, err := call.String("title")
	if err != nil {
		return "", "", false, err
	}
	title := strings.TrimSpace(rawTitle)
	if title == "" {
		return "", "", false, sdkmcp.NewToolError(
			"invalid_argument",
			"Parameter \"title\" is required.",
			"Provide a non-empty document title.",
		)
	}
	if strings.ContainsAny(title, "\r\n") {
		return "", "", false, sdkmcp.NewToolError(
			"invalid_argument",
			"Parameter \"title\" must not contain line breaks.",
			"Provide a single-line document title.",
		)
	}
	text, err := call.String("text")
	if err != nil {
		return "", "", false, err
	}
	mdPtr, err := call.BoolPtr("is_markdown")
	if err != nil {
		return "", "", false, err
	}
	return title, text, mdPtr != nil && *mdPtr, nil
}

// toolCopyDocument copies an existing Google Document with human confirmation
// showing the source document title, owners, and destination copy title.
func toolCopyDocument(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "copy_document",
		Description:         "Copy an existing Google Document into a new document (requires confirmation).",
		Group:               "write",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Copy Google Document", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":               map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"document_id":           map[string]any{"type": "string", "description": "Source Google Document ID to copy."},
				"title":                 map[string]any{"type": "string", "description": "Optional title for the copied document."},
				"include_shared_drives": map[string]any{"type": "boolean", "description": "Whether to support copying documents from shared drives."},
			},
			"required":             []string{"document_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			docID, newTitle, includeShared, err := parseCopyDocumentArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			docCtx, err := fetchDocumentContextForPreview(ctx, acc.Client.docs, docID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			copyTitle := newTitle
			if copyTitle == "" {
				copyTitle = "(default copy title)"
			}
			sharedFlag := includeShared != nil && *includeShared
			return sdkmcp.Preview{
				Summary: fmt.Sprintf("Copy Google Document %s on account %s\n%s\n%s\n%s\nInclude shared drives: %t",
					sdkmcp.QuotePreviewLabel(docID), formatAccountDisplay(acc),
					sdkmcp.FormatPreviewField("Source title", docCtx.Title),
					sdkmcp.FormatPreviewField("Owners", formatOwnersPreview(docCtx.Owners)),
					sdkmcp.FormatPreviewField("New title", copyTitle),
					sharedFlag),
				Details: map[string]any{
					"account":               acc.Alias,
					"account_label":         acc.Label,
					"document_id":           docID,
					"source_title":          docCtx.Title,
					"owners":                docCtx.Owners,
					"title":                 newTitle,
					"include_shared_drives": sharedFlag,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			docID, newTitle, includeShared, err := parseCopyDocumentArgs(call)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.docs.CopyDocument(ctx, docs.CopyDocumentParams{
				DocumentID:          docID,
				Title:               newTitle,
				IncludeSharedDrives: includeShared,
			})
			if err != nil {
				return nil, mapWriteError(err, "gdocs_search_documents")
			}
			objs := responseObjects(res.Data)
			newDocID := firstJSONString(objs, "documentId", "document_id", "id")
			if newDocID == "" || newDocID == docID {
				return nil, &sdkmcp.ToolError{
					Code:      "uncertain_outcome",
					Message:   "Google Docs did not return a distinct copied document ID; the copy may already have been created.",
					Hint:      "Inspect documents with gdocs_search_documents before retrying.",
					Retryable: false,
				}
			}
			return map[string]any{
				"account":            acc.Alias,
				"source_document_id": docID,
				"document_id":        newDocID,
				"status":             "copied",
			}, nil
		},
	}
}

// parseCopyDocumentArgs validates arguments for copy_document.
func parseCopyDocumentArgs(call sdkmcp.ToolCall) (string, string, *bool, error) {
	rawDocID, err := call.String("document_id")
	if err != nil {
		return "", "", nil, err
	}
	docID, err := validateIdentifier("document_id", rawDocID)
	if err != nil {
		return "", "", nil, err
	}
	rawTitle, err := call.String("title")
	if err != nil {
		return "", "", nil, err
	}
	if strings.ContainsAny(rawTitle, "\r\n") {
		return "", "", nil, sdkmcp.NewToolError(
			"invalid_argument",
			"Parameter \"title\" must not contain line breaks.",
			"Provide a single-line title for the copied document.",
		)
	}
	includeShared, err := call.BoolPtr("include_shared_drives")
	if err != nil {
		return "", "", nil, err
	}
	return docID, strings.TrimSpace(rawTitle), includeShared, nil
}

// toolAppendText appends text to the end of a Google Document (or tab/segment)
// with human confirmation showing document title, owners, current end index,
// and full text to append.
func toolAppendText(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "append_text",
		Description:         "Append text to the end of a Google Document, tab, or segment (requires confirmation).",
		Group:               "write",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Append text to Google Document", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":     map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"document_id": map[string]any{"type": "string", "description": "Google Document ID to append text to."},
				"text":        map[string]any{"type": "string", "description": "Text to append at the end of the document."},
				"tab_id":      map[string]any{"type": "string", "description": "Optional target tab ID."},
				"segment_id":  map[string]any{"type": "string", "description": "Optional target header, footer, or footnote segment ID."},
			},
			"required":             []string{"document_id", "text"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			docID, text, tabID, segmentID, err := parseAppendTextArgs(call)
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
			endIdx, err := fetchEndIndexForPreview(ctx, acc.Client.docs, docID, tabID, segmentID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return sdkmcp.Preview{
				Summary: fmt.Sprintf("Append text to Google Document %s on account %s\n%s\n%s\nCurrent end index: %d\n%s\n%s%s\n%s",
					sdkmcp.QuotePreviewLabel(docID), formatAccountDisplay(acc),
					sdkmcp.FormatPreviewField("Title", docCtx.Title),
					sdkmcp.FormatPreviewField("Owners", formatOwnersPreview(docCtx.Owners)),
					endIdx,
					sdkmcp.FormatPreviewField("Tab", tabLabel),
					sdkmcp.FormatPreviewField("Segment ID", formatOptionalPreview(segmentID)),
					formatSharedWarning(docCtx.Shared),
					sdkmcp.FormatPreviewBody("Text to append", text)),
				Details: map[string]any{
					"account":           acc.Alias,
					"account_label":     acc.Label,
					"document_id":       docID,
					"title":             docCtx.Title,
					"owners":            docCtx.Owners,
					"shared":            docCtx.Shared,
					"current_end_index": endIdx,
					"tab_id":            tabID,
					"segment_id":        segmentID,
					"text":              text,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			docID, text, tabID, segmentID, err := parseAppendTextArgs(call)
			if err != nil {
				return nil, err
			}
			appendEnd := true
			res, _, err := acc.Client.docs.InsertText(ctx, docs.InsertTextParams{
				DocumentID:   docID,
				TextToInsert: text,
				AppendToEnd:  &appendEnd,
				TabID:        tabID,
				SegmentID:    segmentID,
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
				"status":      "appended",
			}, nil
		},
	}
}

// parseAppendTextArgs validates arguments for append_text.
func parseAppendTextArgs(call sdkmcp.ToolCall) (string, string, string, string, error) {
	rawDocID, err := call.String("document_id")
	if err != nil {
		return "", "", "", "", err
	}
	docID, err := validateIdentifier("document_id", rawDocID)
	if err != nil {
		return "", "", "", "", err
	}
	text, err := call.String("text")
	if err != nil {
		return "", "", "", "", err
	}
	if text == "" {
		return "", "", "", "", sdkmcp.NewToolError(
			"invalid_argument",
			"Parameter \"text\" is required.",
			"Provide non-empty text to append.",
		)
	}
	rawTabID, err := call.String("tab_id")
	if err != nil {
		return "", "", "", "", err
	}
	tabID, err := validateOptionalIdentifier("tab_id", rawTabID)
	if err != nil {
		return "", "", "", "", err
	}
	rawSegID, err := call.String("segment_id")
	if err != nil {
		return "", "", "", "", err
	}
	segmentID, err := validateOptionalIdentifier("segment_id", rawSegID)
	if err != nil {
		return "", "", "", "", err
	}
	return docID, text, tabID, segmentID, nil
}

// toolInsertText inserts text at an explicit index in a Google Document with
// human confirmation showing document title, owners, current end index, target
// index, and full text to insert.
func toolInsertText(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "insert_text",
		Description:         "Insert text at a specific UTF-16 index in a Google Document (requires confirmation).",
		Group:               "write",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Insert text into Google Document", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":         map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"document_id":     map[string]any{"type": "string", "description": "Google Document ID to insert text into."},
				"text":            map[string]any{"type": "string", "description": "Text to insert."},
				"insertion_index": map[string]any{"type": "integer", "description": "UTF-16 index (>= 1) where text will be inserted."},
				"tab_id":          map[string]any{"type": "string", "description": "Optional target tab ID."},
				"segment_id":      map[string]any{"type": "string", "description": "Optional target header, footer, or footnote segment ID."},
			},
			"required":             []string{"document_id", "text", "insertion_index"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			docID, text, idx, tabID, segmentID, err := parseInsertTextArgs(call)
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
			ip, err := extractInsertionPreview(docCtx, tabID, segmentID, idx)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			endIdx, err := fetchEndIndexForPreview(ctx, acc.Client.docs, docID, tabID, segmentID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return sdkmcp.Preview{
				Summary: fmt.Sprintf("Insert text into Google Document %s on account %s\n%s\n%s\n%s\nInsertion index: %d (current end index: %d)\n%s\n%s%s\n%s\n%s",
					sdkmcp.QuotePreviewLabel(docID), formatAccountDisplay(acc),
					sdkmcp.FormatPreviewField("Title", docCtx.Title),
					sdkmcp.FormatPreviewField("Owners", formatOwnersPreview(docCtx.Owners)),
					sdkmcp.FormatPreviewField("Target", ip.TargetKind),
					idx, endIdx,
					sdkmcp.FormatPreviewField("Tab", tabLabel),
					sdkmcp.FormatPreviewField("Segment ID", formatOptionalPreview(segmentID)),
					formatSharedWarning(docCtx.Shared),
					sdkmcp.FormatPreviewField("Insertion point context", fmt.Sprintf("%s [INSERT HERE] %s", formatContextSnippet(ip.BeforeContext, "(start)"), formatContextSnippet(ip.AfterContext, "(end)"))),
					sdkmcp.FormatPreviewBody("Text to insert", text)),
				Details: map[string]any{
					"account":           acc.Alias,
					"account_label":     acc.Label,
					"document_id":       docID,
					"title":             docCtx.Title,
					"owners":            docCtx.Owners,
					"shared":            docCtx.Shared,
					"target_kind":       ip.TargetKind,
					"insertion_index":   idx,
					"current_end_index": endIdx,
					"tab_id":            tabID,
					"segment_id":        segmentID,
					"before_context":    ip.BeforeContext,
					"after_context":     ip.AfterContext,
					"text":              text,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			docID, text, idx, tabID, segmentID, err := parseInsertTextArgs(call)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.docs.InsertText(ctx, docs.InsertTextParams{
				DocumentID:     docID,
				TextToInsert:   text,
				InsertionIndex: &idx,
				TabID:          tabID,
				SegmentID:      segmentID,
			})
			if err != nil {
				return nil, mapWriteError(err, "gdocs_read_text")
			}
			if err := verifyWriteReturnedID(res.Data, docID, "gdocs_read_text"); err != nil {
				return nil, err
			}
			return map[string]any{
				"account":         acc.Alias,
				"document_id":     docID,
				"insertion_index": idx,
				"status":          "inserted",
			}, nil
		},
	}
}

// parseInsertTextArgs validates arguments for insert_text.
func parseInsertTextArgs(call sdkmcp.ToolCall) (string, string, int64, string, string, error) {
	docID, text, tabID, segmentID, err := parseAppendTextArgs(call)
	if err != nil {
		return "", "", 0, "", "", err
	}
	idxPtr, err := call.IntPtr("insertion_index")
	if err != nil {
		return "", "", 0, "", "", err
	}
	minIdx := 1
	if segmentID != "" {
		minIdx = 0
	}
	if idxPtr == nil || *idxPtr < minIdx {
		return "", "", 0, "", "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter \"insertion_index\" must be an integer >= %d.", minIdx),
			fmt.Sprintf("Provide a valid insertion_index (>= %d); use gdocs_get_end_index to inspect the document bounds.", minIdx),
		)
	}
	return docID, text, int64(*idxPtr), tabID, segmentID, nil
}

// toolReplaceAllText replaces matching text across a Google Document with human
// confirmation showing document title, owners, before (find_text), after
// (replace_text), match options, and tab scope.
func toolReplaceAllText(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "replace_all_text",
		Description:         "Replace all occurrences of text in a Google Document (requires confirmation showing before and after text).",
		Group:               "write",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Replace text in Google Document", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":         map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"document_id":     map[string]any{"type": "string", "description": "Google Document ID to update."},
				"find_text":       map[string]any{"type": "string", "description": "Text or regex pattern to find."},
				"replace_text":    map[string]any{"type": "string", "description": "Replacement text."},
				"match_case":      map[string]any{"type": "boolean", "description": "Whether search is case-sensitive."},
				"search_by_regex": map[string]any{"type": "boolean", "description": "Whether find_text is treated as a regular expression."},
				"tab_ids":         map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Optional tab IDs to restrict replacement."},
			},
			"required":             []string{"document_id", "find_text", "replace_text"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			docID, findText, replaceText, matchCase, byRegex, tabIDs, err := parseReplaceAllTextArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			docCtx, err := fetchDocumentContextForPreview(ctx, acc.Client.docs, docID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			tabsLabel := "(all tabs)"
			if len(tabIDs) > 0 {
				tabLabels := make([]string, 0, len(tabIDs))
				for _, tid := range tabIDs {
					lbl, tErr := resolveTabLabelForPreview(docCtx, tid)
					if tErr != nil {
						return sdkmcp.Preview{}, tErr
					}
					tabLabels = append(tabLabels, lbl)
				}
				tabsLabel = strings.Join(tabLabels, ", ")
			}
			mc := matchCase != nil && *matchCase
			rx := byRegex != nil && *byRegex
			matches, err := analyzeReplaceMatches(docCtx, findText, mc, rx, tabIDs)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			examplesBlock := strings.Join(matches.Examples, "\n")
			return sdkmcp.Preview{
				Summary: fmt.Sprintf("Replace all text in Google Document %s on account %s\n%s\n%s\nMatch case: %t | Regex: %t | %s\nOccurrences to change: %d%s\n%s\n%s\n%s",
					sdkmcp.QuotePreviewLabel(docID), formatAccountDisplay(acc),
					sdkmcp.FormatPreviewField("Title", docCtx.Title),
					sdkmcp.FormatPreviewField("Owners", formatOwnersPreview(docCtx.Owners)),
					mc, rx,
					sdkmcp.FormatPreviewField("Tabs", tabsLabel),
					matches.Count,
					formatSharedWarning(docCtx.Shared),
					sdkmcp.FormatPreviewBody("Before (find_text)", findText),
					sdkmcp.FormatPreviewBody("After (replace_text)", replaceText),
					sdkmcp.FormatPreviewBody("Match examples", examplesBlock)),
				Details: map[string]any{
					"account":             acc.Alias,
					"account_label":       acc.Label,
					"document_id":         docID,
					"title":               docCtx.Title,
					"owners":              docCtx.Owners,
					"shared":              docCtx.Shared,
					"find_text":           findText,
					"replace_text":        replaceText,
					"match_case":          mc,
					"search_by_regex":     rx,
					"tab_ids":             tabIDs,
					"occurrences_matched": matches.Count,
					"match_examples":      matches.Examples,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			docID, findText, replaceText, matchCase, byRegex, tabIDs, err := parseReplaceAllTextArgs(call)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.docs.ReplaceAllText(ctx, docs.ReplaceAllTextParams{
				DocumentID:    docID,
				FindText:      findText,
				ReplaceText:   replaceText,
				MatchCase:     matchCase,
				SearchByRegex: byRegex,
				TabIDs:        tabIDs,
			})
			if err != nil {
				return nil, mapWriteError(err, "gdocs_read_text")
			}
			if err := verifyWriteReturnedID(res.Data, docID, "gdocs_read_text"); err != nil {
				return nil, err
			}
			objs := responseObjects(res.Data)
			out := map[string]any{
				"account":     acc.Alias,
				"document_id": docID,
				"status":      "replaced",
			}
			if occ := firstJSONInt64Ptr(objs, "occurrencesChanged", "occurrences_changed"); occ != nil {
				out["occurrences_changed"] = *occ
			}
			return out, nil
		},
	}
}

// parseReplaceAllTextArgs validates arguments for replace_all_text.
func parseReplaceAllTextArgs(call sdkmcp.ToolCall) (string, string, string, *bool, *bool, []string, error) {
	rawDocID, err := call.String("document_id")
	if err != nil {
		return "", "", "", nil, nil, nil, err
	}
	docID, err := validateIdentifier("document_id", rawDocID)
	if err != nil {
		return "", "", "", nil, nil, nil, err
	}
	findText, err := call.String("find_text")
	if err != nil {
		return "", "", "", nil, nil, nil, err
	}
	if strings.TrimSpace(findText) == "" {
		return "", "", "", nil, nil, nil, sdkmcp.NewToolError(
			"invalid_argument",
			"Parameter \"find_text\" is required.",
			"Provide non-empty text to search for.",
		)
	}
	replaceText, err := call.String("replace_text")
	if err != nil {
		return "", "", "", nil, nil, nil, err
	}
	if strings.TrimSpace(replaceText) == "" {
		return "", "", "", nil, nil, nil, sdkmcp.NewToolError(
			"invalid_argument",
			"Parameter \"replace_text\" is required.",
			"Provide non-empty replacement text.",
		)
	}
	matchCase, err := call.BoolPtr("match_case")
	if err != nil {
		return "", "", "", nil, nil, nil, err
	}
	byRegex, err := call.BoolPtr("search_by_regex")
	if err != nil {
		return "", "", "", nil, nil, nil, err
	}
	rawTabIDs, err := call.StringSlice("tab_ids")
	if err != nil {
		return "", "", "", nil, nil, nil, err
	}
	tabIDs := make([]string, 0, len(rawTabIDs))
	for _, rawTID := range rawTabIDs {
		tid, vErr := validateIdentifier("tab_ids", rawTID)
		if vErr != nil {
			return "", "", "", nil, nil, nil, vErr
		}
		tabIDs = append(tabIDs, tid)
	}
	return docID, findText, replaceText, matchCase, byRegex, tabIDs, nil
}

// toolCreateTab creates a new tab in a Google Document with human confirmation
// showing document title, owners, existing tabs, and the new tab title/index.
func toolCreateTab(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_tab",
		Description:         "Create a new tab in a Google Document (requires confirmation).",
		Group:               "write",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Create tab in Google Document", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":     map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"document_id": map[string]any{"type": "string", "description": "Google Document ID where the tab will be created."},
				"title":       map[string]any{"type": "string", "description": "Title of the new tab."},
				"index":       map[string]any{"type": "integer", "description": "Optional zero-based position index for the new tab."},
			},
			"required":             []string{"document_id", "title"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			docID, tabTitle, idxPtr, err := parseCreateTabArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			docCtx, err := fetchDocumentContextForPreview(ctx, acc.Client.docs, docID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			idxLabel := "(end)"
			if idxPtr != nil {
				idxLabel = fmt.Sprintf("%d", *idxPtr)
			}
			existingNames := make([]string, 0, len(docCtx.Tabs))
			for _, tb := range docCtx.Tabs {
				existingNames = append(existingNames, sdkmcp.QuotePreviewLabel(tb.Title))
			}
			existingStr := "(none)"
			if len(existingNames) > 0 {
				existingStr = strings.Join(existingNames, ", ")
			}
			return sdkmcp.Preview{
				Summary: fmt.Sprintf("Create tab in Google Document %s on account %s\n%s\n%s\n%s\n%s\n%s%s",
					sdkmcp.QuotePreviewLabel(docID), formatAccountDisplay(acc),
					sdkmcp.FormatPreviewField("Document title", docCtx.Title),
					sdkmcp.FormatPreviewField("Owners", formatOwnersPreview(docCtx.Owners)),
					sdkmcp.FormatPreviewField("Existing tabs", existingStr),
					sdkmcp.FormatPreviewField("New tab title", tabTitle),
					sdkmcp.FormatPreviewField("Tab index", idxLabel),
					formatSharedWarning(docCtx.Shared)),
				Details: map[string]any{
					"account":        acc.Alias,
					"account_label":  acc.Label,
					"document_id":    docID,
					"document_title": docCtx.Title,
					"owners":         docCtx.Owners,
					"shared":         docCtx.Shared,
					"title":          tabTitle,
					"index":          idxLabel,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			docID, tabTitle, idxPtr, err := parseCreateTabArgs(call)
			if err != nil {
				return nil, err
			}
			props := map[string]any{"title": tabTitle}
			if idxPtr != nil {
				props["index"] = *idxPtr
			}
			rawProps, _ := json.Marshal(props)
			res, _, err := acc.Client.docs.CreateTab(ctx, docs.CreateTabParams{
				DocumentID:    docID,
				TabProperties: rawProps,
			})
			if err != nil {
				return nil, mapWriteError(err, "gdocs_get_document")
			}
			objs := responseObjects(res.Data)
			tabID := firstJSONString(objs, "tabId", "tab_id", "id")
			if tabID == "" {
				return nil, &sdkmcp.ToolError{
					Code:      "uncertain_outcome",
					Message:   "Google Docs did not return a tab ID for the new tab; it may already have been created.",
					Hint:      "Inspect document tabs with gdocs_get_document before retrying.",
					Retryable: false,
				}
			}
			return map[string]any{
				"account":     acc.Alias,
				"document_id": docID,
				"tab_id":      tabID,
				"title":       sdkmcp.Untrusted("gdocs_tab_title", maskSecrets(tabTitle)),
				"status":      "created",
			}, nil
		},
	}
}

// parseCreateTabArgs validates arguments for create_tab.
func parseCreateTabArgs(call sdkmcp.ToolCall) (string, string, *int, error) {
	rawDocID, err := call.String("document_id")
	if err != nil {
		return "", "", nil, err
	}
	docID, err := validateIdentifier("document_id", rawDocID)
	if err != nil {
		return "", "", nil, err
	}
	rawTitle, err := call.String("title")
	if err != nil {
		return "", "", nil, err
	}
	title := strings.TrimSpace(rawTitle)
	if title == "" || strings.ContainsAny(title, "\r\n") {
		return "", "", nil, sdkmcp.NewToolError(
			"invalid_argument",
			"Parameter \"title\" must be a non-empty single-line tab title.",
			"Provide a single-line title for the new tab.",
		)
	}
	idxPtr, err := call.IntPtr("index")
	if err != nil {
		return "", "", nil, err
	}
	if idxPtr != nil && *idxPtr < 0 {
		return "", "", nil, sdkmcp.NewToolError(
			"invalid_argument",
			"Parameter \"index\" must be >= 0.",
			"Provide a non-negative zero-based tab index.",
		)
	}
	return docID, title, idxPtr, nil
}

// formatOptionalPreview formats an optional preview field as "(default)" when empty.
func formatOptionalPreview(v string) string {
	if strings.TrimSpace(v) == "" {
		return "(default)"
	}
	return sdkmcp.QuotePreviewLabel(v)
}
