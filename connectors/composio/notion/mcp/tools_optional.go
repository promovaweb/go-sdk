package notionmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	notion "github.com/promovaweb/go-sdk/connectors/composio/notion"
)

// optionalTools builds the optional "write" group (OFF by default; requires
// AllowWrite + WithGroups("write")). None of these tools can archive or delete
// pages/blocks or publish pages to the web.
func optionalTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolCreatePage(reg),
		toolAppendContent(reg),
		toolUpdatePageMarkdown(reg),
		toolCreateDatabaseItem(reg),
		toolCreateComment(reg),
		toolDuplicatePage(reg),
		toolMovePage(reg),
	}
}

// toolCreatePage creates a new Notion page with optional Markdown content.
func toolCreatePage(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_page",
		Group:               "write",
		Description:         "Create a new Notion page under a parent page or database (requires confirmation showing title and full Markdown).",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Create Notion page", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":   map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"parent_id": map[string]any{"type": "string", "description": "Parent Notion page or database UUID."},
				"title":     map[string]any{"type": "string", "description": "New page title."},
				"markdown":  map[string]any{"type": "string", "description": "Optional Notion-flavored Markdown content."},
				"icon":      map[string]any{"type": "string", "description": "Optional single emoji icon."},
			},
			"required":             []string{"parent_id", "title"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			parentID, err := call.RequiredString("parent_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			title, err := call.RequiredString("title")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			md, err := call.String("markdown")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			icon, err := call.String("icon")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			dst, err := fetchParentForPreview(ctx, acc.Client.notion, parentID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if dst.Archived {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"invalid_argument",
					fmt.Sprintf("Destination %s %q (%s) is archived and cannot accept a new page.", dst.Kind, dst.ID, dst.Title),
					"Choose an active parent page or database.",
				)
			}
			if dst.Kind == "database" && dst.TitleProperty == "" {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"invalid_argument",
					fmt.Sprintf("Destination database %q (%s) has no title property in its schema and cannot accept a page via create_page.", dst.ID, dst.Title),
					"Inspect the database schema with notion_get_database or use notion_create_database_item.",
				)
			}
			lines := []string{
				fmt.Sprintf("Create Notion page on account %s", formatAccountDisplay(acc)),
				fmt.Sprintf("Parent (%s): %s (%s)", dst.Kind, sdkmcp.QuotePreviewLabel(dst.ID), sdkmcp.QuotePreviewLabel(dst.Title)),
				fmt.Sprintf("Title: %s", sdkmcp.QuotePreviewLabel(title)),
			}
			if warn := formatPublicWarning(dst.PublicURL); warn != "" {
				lines = append(lines, warn)
			}
			if icon != "" {
				lines = append(lines, fmt.Sprintf("Icon: %s", sdkmcp.QuotePreviewLabel(icon)))
			}
			if md != "" {
				lines = append(lines, sdkmcp.FormatPreviewBody("Markdown", md))
			}
			return sdkmcp.Preview{
				Summary: strings.Join(lines, "\n"),
				Details: map[string]any{
					"account":       acc.Alias,
					"parent_id":     dst.ID,
					"parent_kind":   dst.Kind,
					"parent_title":  dst.Title,
					"parent_public": dst.PublicURL != "",
					"title":         title,
					"icon":          icon,
					"markdown":      md,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			parentID, err := call.RequiredString("parent_id")
			if err != nil {
				return nil, err
			}
			title, err := call.RequiredString("title")
			if err != nil {
				return nil, err
			}
			md, err := call.String("markdown")
			if err != nil {
				return nil, err
			}
			icon, err := call.String("icon")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.notion.CreateMarkdownPage(ctx, notion.CreateMarkdownPageInput{
				ParentID: parentID,
				Title:    title,
				Markdown: md,
				Icon:     icon,
			})
			if err != nil {
				return nil, mapWriteError(err, "notion_search")
			}
			return map[string]any{
				"account": acc.Alias,
				"page_id": res.PageID,
				"url":     sdkmcp.SanitizeURLForOutput(res.URL),
				"status":  "created",
			}, nil
		},
	}
}

// toolAppendContent appends plain text paragraphs to a verified Notion page.
func toolAppendContent(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "append_content",
		Group:               "write",
		Description:         "Append plain text paragraphs to a Notion page (requires confirmation showing page title and full text).",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Append content to Notion page", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":   map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"parent_id": map[string]any{"type": "string", "description": "Target Notion page UUID."},
				"text":      map[string]any{"type": "string", "description": "Text to append (automatically split if > 2000 UTF-16 units)."},
			},
			"required":             []string{"parent_id", "text"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			parentID, err := call.RequiredString("parent_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			text, err := call.RequiredString("text")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pg, err := fetchPageForPreview(ctx, acc.Client.notion, parentID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			lines := []string{
				fmt.Sprintf("Append content to Notion page %s (%s) on account %s", sdkmcp.QuotePreviewLabel(pg.ID), sdkmcp.QuotePreviewLabel(pg.Title), formatAccountDisplay(acc)),
			}
			if warn := formatPublicWarning(pg.PublicURL); warn != "" {
				lines = append(lines, warn)
			}
			lines = append(lines, sdkmcp.FormatPreviewBody("Content to append", text))
			return sdkmcp.Preview{
				Summary: strings.Join(lines, "\n"),
				Details: map[string]any{
					"account":     acc.Alias,
					"parent_id":   pg.ID,
					"page_title":  pg.Title,
					"page_public": pg.PublicURL != "",
					"text":        text,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			parentID, err := call.RequiredString("parent_id")
			if err != nil {
				return nil, err
			}
			text, err := call.RequiredString("text")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.notion.AppendContent(ctx, notion.AppendContentInput{
				ParentID: parentID,
				Text:     text,
			})
			if err != nil {
				if res.Chunks > 0 {
					return nil, sdkmcp.NewToolError(
						"uncertain_outcome",
						fmt.Sprintf("Append failed partway after %d block(s) were already appended (next_index=%d, last_block_id=%q).", res.Chunks, res.NextIndex, res.LastBlockID),
						"Inspect the page with notion_list_block_children before resuming to avoid duplicating content.",
					)
				}
				return nil, mapWriteError(err, "notion_list_block_children")
			}
			if res.Chunks > 0 && strings.TrimSpace(res.LastBlockID) == "" {
				return nil, sdkmcp.NewToolError(
					"uncertain_outcome",
					"Append returned no block ID for the appended content; outcome is uncertain.",
					"Inspect the page with notion_list_block_children before retrying.",
				)
			}
			return map[string]any{
				"account":       acc.Alias,
				"parent_id":     res.ParentID,
				"chunks":        res.Chunks,
				"last_block_id": res.LastBlockID,
				"status":        "appended",
			}, nil
		},
	}
}

// toolUpdatePageMarkdown replaces a verified page's Markdown content after
// showing current title and full replacement Markdown in confirmation.
func toolUpdatePageMarkdown(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_page_markdown",
		Group:               "write",
		Description:         "Replace a Notion page's Markdown content (requires confirmation showing current page title, last edited time, and full replacement Markdown).",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Replace Notion page Markdown", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":  map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"page_id":  map[string]any{"type": "string", "description": "Notion page UUID."},
				"markdown": map[string]any{"type": "string", "description": "Full replacement Markdown content."},
			},
			"required":             []string{"page_id", "markdown"},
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
			md, err := call.RequiredString("markdown")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pg, err := fetchPageForPreview(ctx, acc.Client.notion, pageID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			currentMD, err := fetchPageMarkdownForPreview(ctx, acc.Client.notion, pg.ID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			children := fetchBlockChildrenForPreview(ctx, acc.Client.notion, pg.ID)
			if children.ReadFailed || !children.Complete {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"upstream_unavailable",
					fmt.Sprintf("Could not read all child blocks of page %q to verify whether subpages or databases would be erased.", pg.ID),
					"Inspect child blocks with notion_list_block_children before replacing all page Markdown.",
				)
			}
			var nested []childBlockSummary
			nested = append(nested, children.Subpages...)
			nested = append(nested, children.Databases...)
			if len(nested) > 0 {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"forbidden",
					fmt.Sprintf("Refusing to replace all Markdown of page %q because it contains subpages or child databases that would be erased: %s.", pg.ID, formatChildItemsLine(nested)),
					"Move those subpages/databases out of this page first with notion_move_page, or append content with notion_append_text_blocks instead of replacing the entire page.",
				)
			}
			lines := []string{
				fmt.Sprintf("Replace Markdown of Notion page %s (%s) on account %s - existing page body will be overwritten", sdkmcp.QuotePreviewLabel(pg.ID), sdkmcp.QuotePreviewLabel(pg.Title), formatAccountDisplay(acc)),
				fmt.Sprintf("Last edited: %s", sdkmcp.QuotePreviewLabel(pg.LastEditedTime)),
				"Nested subpages/databases that would be erased: none",
			}
			if warn := formatPublicWarning(pg.PublicURL); warn != "" {
				lines = append(lines, warn)
			}
			lines = append(lines,
				sdkmcp.FormatPreviewBody("Current Markdown (will be replaced)", currentMD),
				sdkmcp.FormatPreviewBody("Replacement Markdown", md),
			)
			return sdkmcp.Preview{
				Summary: strings.Join(lines, "\n"),
				Details: map[string]any{
					"account":           acc.Alias,
					"page_id":           pg.ID,
					"page_title":        pg.Title,
					"page_public":       pg.PublicURL != "",
					"last_edited_time":  pg.LastEditedTime,
					"replaces_existing": true,
					"current_markdown":  currentMD,
					"markdown":          md,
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
			md, err := call.RequiredString("markdown")
			if err != nil {
				return nil, err
			}
			rawCmd, _ := json.Marshal(map[string]any{"new_str": md})
			if _, _, err := acc.Client.notion.UpdatePageMarkdown(ctx, notion.UpdatePageMarkdownParams{
				PageID:         pageID,
				Type:           "replace_content",
				ReplaceContent: rawCmd,
			}); err != nil {
				return nil, mapWriteError(err, "notion_get_page_markdown")
			}
			return map[string]any{
				"account": acc.Alias,
				"page_id": pageID,
				"status":  "updated",
			}, nil
		},
	}
}

// toolCreateDatabaseItem inserts a new row into a verified Notion database.
func toolCreateDatabaseItem(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_database_item",
		Group:               "write",
		Description:         "Create a new item (row) in a Notion database (requires confirmation showing database title, all property values, and optional body).",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Create Notion database item", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":     map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"database_id": map[string]any{"type": "string", "description": "Target Notion database UUID."},
				"title_name":  map[string]any{"type": "string", "description": "Name of the database title property (for example, 'Name' or 'Nome')."},
				"title_value": map[string]any{"type": "string", "description": "Title value for the new row."},
				"content":     map[string]any{"type": "string", "description": "Optional plain text body for the new row page."},
			},
			"required":             []string{"database_id", "title_name", "title_value"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			dbID, err := call.RequiredString("database_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			titleName, err := call.RequiredString("title_name")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			titleVal, err := call.RequiredString("title_value")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			content, err := call.String("content")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			db, err := fetchDatabaseForPreview(ctx, acc.Client.notion, dbID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if db.Archived {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"invalid_argument",
					fmt.Sprintf("Database %q (%s) is archived and cannot accept new items.", db.ID, db.Title),
					"Choose an active database.",
				)
			}
			actualTitleProp := findDatabaseTitleProperty(db.Properties)
			if db.Properties[titleName] != "title" {
				if actualTitleProp != "" {
					return sdkmcp.Preview{}, sdkmcp.NewToolError(
						"invalid_argument",
						fmt.Sprintf("Property %q is not the title property of database %q (%s); the title property is %q.", titleName, db.ID, db.Title, actualTitleProp),
						fmt.Sprintf("Pass title_name=%q.", actualTitleProp),
					)
				}
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"invalid_argument",
					fmt.Sprintf("Database %q (%s) has no verifiable title property matching %q.", db.ID, db.Title, titleName),
					"Inspect the database schema with notion_get_database.",
				)
			}
			lines := []string{
				fmt.Sprintf("Create item in Notion database %s (%s) on account %s", sdkmcp.QuotePreviewLabel(db.ID), sdkmcp.QuotePreviewLabel(db.Title), formatAccountDisplay(acc)),
				fmt.Sprintf("Property %s (title): %s", sdkmcp.QuotePreviewLabel(titleName), sdkmcp.QuotePreviewLabel(titleVal)),
			}
			if warn := formatPublicWarning(db.PublicURL); warn != "" {
				lines = append(lines, warn)
			}
			if content != "" {
				lines = append(lines, sdkmcp.FormatPreviewBody("Content", content))
			}
			return sdkmcp.Preview{
				Summary: strings.Join(lines, "\n"),
				Details: map[string]any{
					"account":         acc.Alias,
					"database_id":     db.ID,
					"database_title":  db.Title,
					"database_public": db.PublicURL != "",
					"title_name":      titleName,
					"title_value":     titleVal,
					"content":         content,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			dbID, err := call.RequiredString("database_id")
			if err != nil {
				return nil, err
			}
			titleName, err := call.RequiredString("title_name")
			if err != nil {
				return nil, err
			}
			titleVal, err := call.RequiredString("title_value")
			if err != nil {
				return nil, err
			}
			content, err := call.String("content")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.notion.CreateDatabaseItem(ctx, notion.CreateDatabaseItemInput{
				DatabaseID: dbID,
				Properties: []notion.PropertyValue{
					{Name: titleName, Type: "title", Value: titleVal},
				},
				Content: content,
			})
			if err != nil {
				return nil, mapWriteError(err, "notion_query_database")
			}
			return map[string]any{
				"account":     acc.Alias,
				"database_id": dbID,
				"item_id":     res.ItemID,
				"url":         sdkmcp.SanitizeURLForOutput(res.URL),
				"status":      "created",
			}, nil
		},
	}
}

// toolCreateComment adds a comment to a verified Notion page or discussion.
func toolCreateComment(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_comment",
		Group:               "write",
		Description:         "Add a comment to a Notion page or discussion thread (requires confirmation showing target and full comment text).",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Create Notion comment", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":        map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"parent_page_id": map[string]any{"type": "string", "description": "Notion page UUID (provide parent_page_id or discussion_id)."},
				"discussion_id":  map[string]any{"type": "string", "description": "Existing Notion discussion UUID (provide parent_page_id or discussion_id)."},
				"text":           map[string]any{"type": "string", "description": "Comment text."},
			},
			"required":             []string{"text"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pageID, err := call.String("parent_page_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			discID, err := call.String("discussion_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if pageID == "" && discID == "" {
				return sdkmcp.Preview{}, sdkmcp.NewToolError("invalid_argument", "Either parent_page_id or discussion_id is required.", "Provide parent_page_id or discussion_id.")
			}
			text, err := call.RequiredString("text")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			lines := []string{
				fmt.Sprintf("Create Notion comment on account %s", formatAccountDisplay(acc)),
			}
			var pageTitle string
			var pagePublic bool
			if pageID != "" {
				pg, err := fetchPageForPreview(ctx, acc.Client.notion, pageID)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				pageTitle = pg.Title
				pagePublic = pg.PublicURL != ""
				lines = append(lines, fmt.Sprintf("Page: %s (%s)", sdkmcp.QuotePreviewLabel(pg.ID), sdkmcp.QuotePreviewLabel(pg.Title)))
				if warn := formatPublicWarning(pg.PublicURL); warn != "" {
					lines = append(lines, warn)
				}
				if discID != "" {
					lines = append(lines, fmt.Sprintf("Discussion ID: %s", sdkmcp.QuotePreviewLabel(discID)))
					if snippet, found := fetchDiscussionPreview(ctx, acc.Client.notion, pg.ID, discID); found {
						if snippet != "" {
							lines = append(lines, fmt.Sprintf("Discussion thread: %s", sdkmcp.QuotePreviewLabel(snippet)))
						}
					} else {
						lines = append(lines, fmt.Sprintf("WARNING: Could not verify discussion %s on page %s before commenting.", sdkmcp.QuotePreviewLabel(discID), sdkmcp.QuotePreviewLabel(pg.ID)))
					}
				}
			} else if discID != "" {
				lines = append(lines,
					fmt.Sprintf("Discussion ID: %s", sdkmcp.QuotePreviewLabel(discID)),
					"WARNING: Notion API does not allow reading a discussion by discussion_id alone; page title and public visibility could not be verified before commenting.",
				)
			}
			lines = append(lines, sdkmcp.FormatPreviewBody("Comment", text))
			return sdkmcp.Preview{
				Summary: strings.Join(lines, "\n"),
				Details: map[string]any{
					"account":        acc.Alias,
					"parent_page_id": pageID,
					"page_title":     pageTitle,
					"page_public":    pagePublic,
					"discussion_id":  discID,
					"text":           text,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			pageID, err := call.String("parent_page_id")
			if err != nil {
				return nil, err
			}
			discID, err := call.String("discussion_id")
			if err != nil {
				return nil, err
			}
			if pageID == "" && discID == "" {
				return nil, sdkmcp.NewToolError("invalid_argument", "Either parent_page_id or discussion_id is required.", "Provide parent_page_id or discussion_id.")
			}
			text, err := call.RequiredString("text")
			if err != nil {
				return nil, err
			}
			rawComment, _ := json.Marshal(map[string]any{"content": text})
			res, _, err := acc.Client.notion.CreateComment(ctx, notion.CreateCommentParams{
				ParentPageID: pageID,
				DiscussionID: discID,
				Comment:      rawComment,
			})
			if err != nil {
				return nil, mapWriteError(err, "notion_list_comments")
			}
			obj := decodeJSONObject(res.Data)
			commentID := firstJSONString(obj, "id")
			if commentID == "" {
				return nil, sdkmcp.NewToolError(
					"uncertain_outcome",
					"Notion did not return a comment ID after creating the comment; outcome is uncertain.",
					"Inspect existing comments with notion_list_comments before retrying.",
				)
			}
			return map[string]any{
				"account":    acc.Alias,
				"comment_id": commentID,
				"status":     "created",
			}, nil
		},
	}
}

// toolDuplicatePage duplicates a verified Notion page under a destination parent.
func toolDuplicatePage(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "duplicate_page",
		Group:               "write",
		Description:         "Duplicate a Notion page under a destination parent page or database (requires confirmation).",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Duplicate Notion page", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":   map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"page_id":   map[string]any{"type": "string", "description": "Source Notion page UUID to duplicate."},
				"parent_id": map[string]any{"type": "string", "description": "Destination parent page or database UUID."},
				"title":     map[string]any{"type": "string", "description": "Optional title for the duplicated page."},
			},
			"required":             []string{"page_id", "parent_id"},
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
			parentID, err := call.RequiredString("parent_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			title, err := call.String("title")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pg, err := fetchPageForPreview(ctx, acc.Client.notion, pageID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			dst, err := fetchParentForPreview(ctx, acc.Client.notion, parentID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			lines := []string{
				fmt.Sprintf("Duplicate Notion page %s (%s) on account %s", sdkmcp.QuotePreviewLabel(pg.ID), sdkmcp.QuotePreviewLabel(pg.Title), formatAccountDisplay(acc)),
				fmt.Sprintf("Destination (%s): %s (%s)", dst.Kind, sdkmcp.QuotePreviewLabel(dst.ID), sdkmcp.QuotePreviewLabel(dst.Title)),
			}
			if warn := formatPublicWarning(dst.PublicURL); warn != "" {
				lines = append(lines, warn)
			} else if warn := formatPublicWarning(pg.PublicURL); warn != "" {
				lines = append(lines, warn)
			}
			if title != "" {
				lines = append(lines, fmt.Sprintf("New title: %s", sdkmcp.QuotePreviewLabel(title)))
			}
			return sdkmcp.Preview{
				Summary: strings.Join(lines, "\n"),
				Details: map[string]any{
					"account":            acc.Alias,
					"page_id":            pg.ID,
					"source_title":       pg.Title,
					"parent_id":          dst.ID,
					"destination_kind":   dst.Kind,
					"destination_title":  dst.Title,
					"destination_public": dst.PublicURL != "",
					"title":              title,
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
			parentID, err := call.RequiredString("parent_id")
			if err != nil {
				return nil, err
			}
			title, err := call.String("title")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.notion.DuplicatePage(ctx, notion.DuplicatePageParams{
				PageID:   pageID,
				ParentID: parentID,
				Title:    title,
			})
			if err != nil {
				return nil, mapWriteError(err, "notion_search")
			}
			obj := decodeJSONObject(res.Data)
			newPageID := firstJSONString(obj, "id", "page_id")
			if newPageID == "" || notionIDsMatch(pageID, newPageID) {
				return nil, sdkmcp.NewToolError(
					"uncertain_outcome",
					"Notion did not return a distinct new page ID after duplicating the page; outcome is uncertain.",
					"Inspect existing pages with notion_search before retrying.",
				)
			}
			return map[string]any{
				"account":     acc.Alias,
				"new_page_id": newPageID,
				"status":      "duplicated",
			}, nil
		},
	}
}

// toolMovePage moves a verified Notion page to a new parent page or database.
func toolMovePage(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "move_page",
		Group:               "write",
		Description:         "Move a Notion page to a different parent page or database (requires confirmation showing page title and destination).",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Move Notion page", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"page_id": map[string]any{"type": "string", "description": "Notion page UUID to move."},
				"parent":  map[string]any{"type": "string", "description": "Destination parent UUID."},
			},
			"required":             []string{"page_id", "parent"},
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
			parent, err := call.RequiredString("parent")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pg, err := fetchPageForPreview(ctx, acc.Client.notion, pageID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			dst, err := fetchParentForPreview(ctx, acc.Client.notion, parent)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			currentParentLine := "Current parent: unknown"
			switch {
			case pg.ParentType == "workspace":
				currentParentLine = "Current parent: workspace"
			case pg.ParentID != "":
				if cur, curErr := fetchParentForPreview(ctx, acc.Client.notion, pg.ParentID); curErr == nil {
					currentParentLine = fmt.Sprintf("Current parent (%s): %s (%s)", cur.Kind, sdkmcp.QuotePreviewLabel(cur.ID), sdkmcp.QuotePreviewLabel(cur.Title))
				} else {
					currentParentLine = fmt.Sprintf("Current parent (%s): %s (name unavailable)", pg.ParentType, sdkmcp.QuotePreviewLabel(pg.ParentID))
				}
			}
			lines := []string{
				fmt.Sprintf("Move Notion page %s (%s) on account %s", sdkmcp.QuotePreviewLabel(pg.ID), sdkmcp.QuotePreviewLabel(pg.Title), formatAccountDisplay(acc)),
				fmt.Sprintf("Last edited: %s", sdkmcp.QuotePreviewLabel(pg.LastEditedTime)),
				currentParentLine,
				fmt.Sprintf("New parent (%s): %s (%s)", dst.Kind, sdkmcp.QuotePreviewLabel(dst.ID), sdkmcp.QuotePreviewLabel(dst.Title)),
			}
			if warn := formatPublicWarning(dst.PublicURL); warn != "" {
				lines = append(lines, warn)
			} else if warn := formatPublicWarning(pg.PublicURL); warn != "" {
				lines = append(lines, warn)
			}
			return sdkmcp.Preview{
				Summary: strings.Join(lines, "\n"),
				Details: map[string]any{
					"account":            acc.Alias,
					"page_id":            pg.ID,
					"page_title":         pg.Title,
					"last_edited_time":   pg.LastEditedTime,
					"current_parent_id":  pg.ParentID,
					"parent":             dst.ID,
					"destination_kind":   dst.Kind,
					"destination_title":  dst.Title,
					"destination_public": dst.PublicURL != "",
					"page_public":        pg.PublicURL != "",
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
			parent, err := call.RequiredString("parent")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.notion.MovePage(ctx, notion.MovePageParams{
				PageID: pageID,
				Parent: parent,
			})
			if err != nil {
				return nil, mapWriteError(err, "notion_get_page")
			}
			obj := decodeJSONObject(res.Data)
			movedID := firstJSONString(obj, "id", "page_id")
			if movedID == "" || !notionIDsMatch(pageID, movedID) {
				return nil, sdkmcp.NewToolError(
					"uncertain_outcome",
					fmt.Sprintf("Notion returned unexpected page ID %q after moving %q; outcome is uncertain.", movedID, pageID),
					"Inspect the page parent with notion_get_page before retrying.",
				)
			}
			return map[string]any{
				"account": acc.Alias,
				"page_id": movedID,
				"parent":  parent,
				"status":  "moved",
			}, nil
		},
	}
}
