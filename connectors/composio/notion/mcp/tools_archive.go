package notionmcp

import (
	"context"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	notion "github.com/promovaweb/go-sdk/connectors/composio/notion"
)

// archiveTools builds the isolated "archive" group (enabled only via
// WithArchive). Archiving pages and deleting blocks require delete permission
// plus explicit human confirmation.
func archiveTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolArchivePage(reg),
		toolRestorePage(reg),
		toolDeleteBlock(reg),
	}
}

// toolArchivePage archives (moves to trash) a verified Notion page.
func toolArchivePage(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "archive_page",
		Group:               "archive",
		Description:         "Archive (move to trash) a Notion page (isolated 'archive' group; requires confirmation showing verified page title).",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Archive Notion page", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"page_id": map[string]any{"type": "string", "description": "Notion page UUID to archive."},
			},
			"required":             []string{"page_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pageID, err := call.RequiredString("page_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pg, err := fetchPageForPreview(ctx, acc.Client.notion, pageID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if pg.Archived {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"invalid_argument",
					fmt.Sprintf("Page %q (%s) is already archived.", pg.ID, pg.Title),
					"Use notion_restore_page if you want to restore this page from trash.",
				)
			}
			children := fetchBlockChildrenForPreview(ctx, acc.Client.notion, pg.ID)
			var nested []childBlockSummary
			nested = append(nested, children.Subpages...)
			nested = append(nested, children.Databases...)
			lines := []string{
				fmt.Sprintf("ARCHIVE (move to trash) Notion page %s on account %s", sdkmcp.QuotePreviewLabel(pg.ID), formatAccountDisplay(acc)),
				fmt.Sprintf("Title: %s", sdkmcp.QuotePreviewLabel(pg.Title)),
				fmt.Sprintf("Last edited: %s", sdkmcp.QuotePreviewLabel(pg.LastEditedTime)),
			}
			if warn := formatPublicWarning(pg.PublicURL); warn != "" {
				lines = append(lines, warn)
			}
			switch {
			case children.ReadFailed:
				lines = append(lines, "Subpages/databases archived together: WARNING - could not read all children (list unavailable; additional subpages or databases may be archived together)")
			case !children.Complete:
				if len(nested) > 0 {
					lines = append(lines, fmt.Sprintf("Subpages/databases archived together (partial list - could not read all children): %s", formatChildItemsLine(nested)))
				} else {
					lines = append(lines, "Subpages/databases archived together: WARNING - could not read all children (more blocks exist; additional subpages or databases may be archived together)")
				}
			case len(nested) > 0:
				lines = append(lines, fmt.Sprintf("Subpages/databases archived together (%d): %s", len(nested), formatChildItemsLine(nested)))
			default:
				lines = append(lines, "Subpages/databases archived together: none")
			}
			return sdkmcp.Preview{
				Summary: strings.Join(lines, "\n"),
				Details: map[string]any{
					"account":           acc.Alias,
					"page_id":           pg.ID,
					"title":             pg.Title,
					"last_edited_time":  pg.LastEditedTime,
					"children_complete": children.Complete,
					"nested_count":      len(nested),
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			pageID, err := call.RequiredString("page_id")
			if err != nil {
				return nil, err
			}
			if _, _, err := acc.Client.notion.ArchivePage(ctx, notion.ArchivePageParams{
				PageID:  pageID,
				Archive: boolPtr(true),
			}); err != nil {
				return nil, mapWriteError(err, "notion_get_page")
			}
			return map[string]any{
				"account": acc.Alias,
				"page_id": pageID,
				"status":  "archived",
			}, nil
		},
	}
}

// toolRestorePage restores an archived Notion page from trash.
func toolRestorePage(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "restore_page",
		Group:               "archive",
		Description:         "Restore an archived Notion page from trash (isolated 'archive' group; requires confirmation).",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Restore archived Notion page", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"page_id": map[string]any{"type": "string", "description": "Notion page UUID to restore."},
			},
			"required":             []string{"page_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pageID, err := call.RequiredString("page_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pg, err := fetchPageForPreview(ctx, acc.Client.notion, pageID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if !pg.Archived {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"invalid_argument",
					fmt.Sprintf("Page %q (%s) is already active (not archived).", pg.ID, pg.Title),
					"Only archived pages can be restored with notion_restore_page.",
				)
			}
			lines := []string{
				fmt.Sprintf("Restore Notion page %s from archive on account %s", sdkmcp.QuotePreviewLabel(pg.ID), formatAccountDisplay(acc)),
				fmt.Sprintf("Title: %s", sdkmcp.QuotePreviewLabel(pg.Title)),
			}
			return sdkmcp.Preview{
				Summary: strings.Join(lines, "\n"),
				Details: map[string]any{
					"account": acc.Alias,
					"page_id": pg.ID,
					"title":   pg.Title,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			pageID, err := call.RequiredString("page_id")
			if err != nil {
				return nil, err
			}
			if _, _, err := acc.Client.notion.ArchivePage(ctx, notion.ArchivePageParams{
				PageID:  pageID,
				Archive: boolPtr(false),
			}); err != nil {
				return nil, mapWriteError(err, "notion_get_page")
			}
			return map[string]any{
				"account": acc.Alias,
				"page_id": pageID,
				"status":  "restored",
			}, nil
		},
	}
}

// toolDeleteBlock deletes (archives) a verified Notion block.
func toolDeleteBlock(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_block",
		Group:               "archive",
		Description:         "Delete (archive) a Notion block by block_id (isolated 'archive' group; requires confirmation showing block type and text snippet).",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Delete Notion block", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":  map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"block_id": map[string]any{"type": "string", "description": "Notion block UUID to delete."},
			},
			"required":             []string{"block_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			blockID, err := call.RequiredString("block_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			blk, err := fetchBlockForPreview(ctx, acc.Client.notion, blockID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if blk.Archived {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"invalid_argument",
					fmt.Sprintf("Block %q is already archived.", blk.ID),
					"Inspect current blocks with notion_list_block_children before deleting.",
				)
			}
			children := fetchBlockChildrenForPreview(ctx, acc.Client.notion, blk.ID)
			lines := []string{
				fmt.Sprintf("DELETE (archive) Notion block %s on account %s", sdkmcp.QuotePreviewLabel(blk.ID), formatAccountDisplay(acc)),
				fmt.Sprintf("Type: %s", sdkmcp.QuotePreviewLabel(blk.Type)),
				fmt.Sprintf("Text: %s", sdkmcp.QuotePreviewLabel(blk.Text)),
			}
			switch {
			case children.ReadFailed:
				lines = append(lines, "Child blocks deleted together: WARNING - could not read all children (list unavailable; additional child blocks may be deleted together)")
			case !children.Complete:
				if len(children.Children) > 0 {
					lines = append(lines, fmt.Sprintf("Child blocks deleted together (partial list - could not read all children): %s", formatChildItemsLine(children.Children)))
				} else {
					lines = append(lines, "Child blocks deleted together: WARNING - could not read all children (more blocks exist; additional child blocks may be deleted together)")
				}
			case len(children.Children) > 0:
				lines = append(lines, fmt.Sprintf("Child blocks deleted together (%d): %s", len(children.Children), formatChildItemsLine(children.Children)))
			default:
				lines = append(lines, "Child blocks deleted together: none")
			}
			return sdkmcp.Preview{
				Summary: strings.Join(lines, "\n"),
				Details: map[string]any{
					"account":           acc.Alias,
					"block_id":          blk.ID,
					"type":              blk.Type,
					"text":              blk.Text,
					"children_complete": children.Complete,
					"children_count":    len(children.Children),
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			blockID, err := call.RequiredString("block_id")
			if err != nil {
				return nil, err
			}
			if _, _, err := acc.Client.notion.DeleteBlock(ctx, notion.DeleteBlockParams{BlockID: blockID}); err != nil {
				return nil, mapWriteError(err, "notion_list_block_children")
			}
			return map[string]any{
				"account":  acc.Alias,
				"block_id": blockID,
				"status":   "deleted",
			}, nil
		},
	}
}
