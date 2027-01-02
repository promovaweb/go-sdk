package docsmcp

import (
	"context"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	docs "github.com/promovaweb/go-sdk/connectors/composio/google-docs"
)

// overwriteTools builds the isolated "overwrite" group (disabled by default;
// enabled only via WithOverwrite). Every tool replaces full document or tab
// content and requires write permission plus explicit human confirmation.
func overwriteTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolUpdateDocumentMarkdown(reg),
	}
}

// toolUpdateDocumentMarkdown replaces the entire body content of a Google
// Document (or target tab) with rendered Markdown, showing full before and
// after content and owners in the confirmation preview.
func toolUpdateDocumentMarkdown(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_document_markdown",
		Description:         "Replace the ENTIRE body of a Google Document (or tab) with Markdown (isolated 'overwrite' group; requires confirmation showing full before and after content).",
		Group:               "overwrite",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Overwrite Google Document with Markdown", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":           map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"document_id":       map[string]any{"type": "string", "description": "Google Document ID whose body will be replaced."},
				"new_markdown_text": map[string]any{"type": "string", "description": "Full Markdown content that will replace the existing document or tab body."},
				"tab_id":            map[string]any{"type": "string", "description": "Optional target tab ID to overwrite."},
			},
			"required":             []string{"document_id", "new_markdown_text"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			docID, markdown, tabID, err := parseUpdateDocumentMarkdownArgs(call)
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
			beforeText := docCtx.BodyText
			if tabID != "" {
				tb, _ := findPreviewTab(docCtx.Tabs, tabID)
				beforeText = tb.BodyText
			}
			if beforeText == "" {
				beforeText = "(empty)"
			}
			losses := analyzeOverwriteLosses(docCtx, tabID)
			return sdkmcp.Preview{
				Summary: fmt.Sprintf("OVERWRITE entire Google Document %s on account %s\n%s\n%s\n%s%s\n%s\n%s\n%s",
					sdkmcp.QuotePreviewLabel(docID), formatAccountDisplay(acc),
					sdkmcp.FormatPreviewField("Title", docCtx.Title),
					sdkmcp.FormatPreviewField("Owners", formatOwnersPreview(docCtx.Owners)),
					sdkmcp.FormatPreviewField("Tab", tabLabel),
					formatSharedWarning(docCtx.Shared),
					sdkmcp.FormatPreviewField("Potential losses beyond text", losses.Description),
					sdkmcp.FormatPreviewBody("Before", beforeText),
					sdkmcp.FormatPreviewBody("After (new_markdown_text)", markdown)),
				Details: map[string]any{
					"account":           acc.Alias,
					"account_label":     acc.Label,
					"document_id":       docID,
					"title":             docCtx.Title,
					"owners":            docCtx.Owners,
					"shared":            docCtx.Shared,
					"tab_id":            tabID,
					"before":            beforeText,
					"new_markdown_text": markdown,
					"losses_beyond_text": map[string]any{
						"inspected":      losses.Inspected,
						"non_text_items": losses.NonTextCounts,
						"has_formatting": losses.HasFormatting,
						"description":    losses.Description,
					},
					"warning": "This replaces the entire existing body content of the document or tab.",
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			docID, markdown, tabID, err := parseUpdateDocumentMarkdownArgs(call)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.docs.UpdateDocumentMarkdown(ctx, docs.UpdateDocumentMarkdownParams{
				ID:       docID,
				TabID:    tabID,
				Markdown: markdown,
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
				"tab_id":      tabID,
				"status":      "overwritten",
			}, nil
		},
	}
}

// parseUpdateDocumentMarkdownArgs validates arguments for update_document_markdown.
func parseUpdateDocumentMarkdownArgs(call sdkmcp.ToolCall) (string, string, string, error) {
	rawDocID, err := call.String("document_id")
	if err != nil {
		return "", "", "", err
	}
	docID, err := validateIdentifier("document_id", rawDocID)
	if err != nil {
		return "", "", "", err
	}
	markdown, err := call.String("new_markdown_text")
	if err != nil {
		return "", "", "", err
	}
	if strings.TrimSpace(markdown) == "" {
		return "", "", "", sdkmcp.NewToolError(
			"invalid_argument",
			"Parameter \"new_markdown_text\" is required.",
			"Provide non-empty Markdown content.",
		)
	}
	rawTabID, err := call.String("tab_id")
	if err != nil {
		return "", "", "", err
	}
	tabID, err := validateOptionalIdentifier("tab_id", rawTabID)
	if err != nil {
		return "", "", "", err
	}
	return docID, markdown, tabID, nil
}
