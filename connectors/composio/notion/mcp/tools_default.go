package notionmcp

import (
	"context"
	"encoding/json"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	notion "github.com/promovaweb/go-sdk/connectors/composio/notion"
)

// defaultTools builds the read-only default Notion profile (10 tools, <= 14).
func defaultTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolListAccounts(reg),
		toolGetWorkspaceUser(reg),
		toolSearch(reg),
		toolGetPage(reg),
		toolGetPageMarkdown(reg),
		toolListBlockChildren(reg),
		toolGetDatabase(reg),
		toolQueryDatabase(reg),
		toolListComments(reg),
		toolListUsers(reg),
	}
}

// toolListAccounts lists registered Notion accounts for the authenticated user.
func toolListAccounts(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_accounts",
		Group:       "accounts",
		Default:     true,
		Description: "List the Notion accounts registered for the authenticated user (aliases and labels only; no secrets).",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List registered Notion accounts"),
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

// toolGetWorkspaceUser returns the connected Notion bot/integration identity.
func toolGetWorkspaceUser(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_workspace_user",
		Group:       "accounts",
		Default:     true,
		Description: "Get the connected Notion integration/user identity for the registered account.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Notion workspace user"),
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
			res, _, err := acc.Client.notion.WhoAmI(ctx, notion.WhoAmIParams{})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := decodeJSONObject(res.Data)
			out := map[string]any{
				"account": acc.Alias,
				"user_id": firstJSONString(obj, "id"),
				"type":    firstJSONString(obj, "type"),
			}
			if u := untrustedField("notion_user_name", firstJSONString(obj, "name")); u != nil {
				out["name"] = u
			}
			return out, nil
		},
	}
}

// toolSearch searches Notion pages and databases by title.
func toolSearch(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "search",
		Group:       "search",
		Default:     true,
		Description: "Search Notion pages and databases by title. Titles are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Search Notion pages and databases"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":        map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"query":          map[string]any{"type": "string", "description": "Optional title search text."},
				"object_type":    map[string]any{"type": "string", "enum": []string{"page", "database"}, "description": "Restrict results to 'page' or 'database'."},
				"sort_direction": map[string]any{"type": "string", "enum": []string{"ascending", "descending"}, "description": "Sort by last_edited_time."},
				"limit":          map[string]any{"type": "integer", "description": "Maximum results to return (1-50, default 20)."},
				"start_cursor":   map[string]any{"type": "string", "description": "Pagination cursor from a previous response."},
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
			objType, err := call.String("object_type")
			if err != nil {
				return nil, err
			}
			sortDir, err := call.String("sort_direction")
			if err != nil {
				return nil, err
			}
			cursor, err := call.String("start_cursor")
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.notion.Search(ctx, notion.SearchInput{
				Query:         query,
				ObjectType:    objType,
				SortDirection: sortDir,
				PageSize:      int64Ptr(int64(limit)),
				StartCursor:   cursor,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			items := make([]map[string]any, 0, len(res.Items))
			for _, it := range res.Items {
				rawObj := decodeJSONObject(it.Raw)
				entry := map[string]any{
					"id":               it.ID,
					"object":           it.Object,
					"url":              sdkmcp.SanitizeURLForOutput(it.URL),
					"archived":         firstJSONBool(rawObj, "archived", "in_trash"),
					"last_edited_time": firstJSONString(rawObj, "last_edited_time"),
				}
				if u := untrustedField("notion_title", it.Title); u != nil {
					entry["title"] = u
				}
				items = append(items, entry)
			}
			return map[string]any{
				"account":     acc.Alias,
				"items":       items,
				"count":       len(items),
				"next_cursor": res.NextCursor,
				"complete":    !res.HasMore && res.NextCursor == "",
			}, nil
		},
	}
}

// toolGetPage retrieves verified page metadata and properties by page_id.
func toolGetPage(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_page",
		Group:       "pages",
		Default:     true,
		Description: "Read a Notion page's metadata and title by page_id (verifies returned ID; marks title as Untrusted).",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Notion page metadata"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"page_id": map[string]any{"type": "string", "description": "Notion page UUID."},
			},
			"required":             []string{"page_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			pageID, err := call.RequiredString("page_id")
			if err != nil {
				return nil, err
			}
			pg, err := fetchPageForPreview(ctx, acc.Client.notion, pageID)
			if err != nil {
				return nil, err
			}
			out := map[string]any{
				"account":          acc.Alias,
				"page_id":          pg.ID,
				"url":              sdkmcp.SanitizeURLForOutput(pg.URL),
				"archived":         pg.Archived,
				"created_time":     pg.CreatedTime,
				"last_edited_time": pg.LastEditedTime,
			}
			if u := untrustedField("notion_page_title", pg.Title); u != nil {
				out["title"] = u
			}
			return out, nil
		},
	}
}

// toolGetPageMarkdown reads a Notion page's Markdown content after verifying
// the page ID.
func toolGetPageMarkdown(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_page_markdown",
		Group:       "pages",
		Default:     true,
		Description: "Read the full Markdown content of a Notion page by page_id. Title and Markdown are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Read Notion page as Markdown"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":            map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"page_id":            map[string]any{"type": "string", "description": "Notion page UUID."},
				"include_transcript": map[string]any{"type": "boolean", "description": "Include meeting transcripts when present."},
			},
			"required":             []string{"page_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			pageID, err := call.RequiredString("page_id")
			if err != nil {
				return nil, err
			}
			incTranscript, err := call.BoolPtr("include_transcript")
			if err != nil {
				return nil, err
			}
			pg, err := fetchPageForPreview(ctx, acc.Client.notion, pageID)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.notion.GetPageMarkdown(ctx, notion.GetPageMarkdownParams{
				PageID:            pageID,
				IncludeTranscript: incTranscript,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := decodeJSONObject(res.Data)
			md := firstJSONString(obj, "markdown", "content", "text")
			out := map[string]any{
				"account":  acc.Alias,
				"page_id":  pg.ID,
				"archived": pg.Archived,
			}
			if u := untrustedField("notion_page_title", pg.Title); u != nil {
				out["title"] = u
			}
			if u := untrustedField("notion_page_markdown", md); u != nil {
				out["markdown"] = u
			}
			return out, nil
		},
	}
}

// toolListBlockChildren lists child blocks of a page or block with pagination.
func toolListBlockChildren(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_block_children",
		Group:       "pages",
		Default:     true,
		Description: "List child blocks of a Notion page or block by block_id. Block text is marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Notion block children"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":      map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"block_id":     map[string]any{"type": "string", "description": "Parent Notion page or block UUID."},
				"limit":        map[string]any{"type": "integer", "description": "Maximum blocks to return (1-50, default 20)."},
				"start_cursor": map[string]any{"type": "string", "description": "Pagination cursor from a previous response."},
			},
			"required":             []string{"block_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			blockID, err := call.RequiredString("block_id")
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			cursor, err := call.String("start_cursor")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.notion.FetchBlockContents(ctx, notion.FetchBlockContentsParams{
				BlockID:     blockID,
				PageSize:    int64Ptr(int64(limit)),
				StartCursor: cursor,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := decodeJSONObject(res.Data)
			hasMore := firstJSONBool(obj, "has_more")
			nextCursor := firstJSONString(obj, "next_cursor")
			var rawBlocks []json.RawMessage
			if rRaw, ok := obj["results"]; ok {
				_ = json.Unmarshal(rRaw, &rawBlocks)
			} else if rRaw, ok := obj["block_child_data"]; ok {
				_ = json.Unmarshal(rRaw, &rawBlocks)
			}
			items := make([]map[string]any, 0, len(rawBlocks))
			for _, rb := range rawBlocks {
				bObj := decodeJSONObject(rb)
				if bObj == nil {
					continue
				}
				bType := firstJSONString(bObj, "type")
				entry := map[string]any{
					"block_id":     firstJSONString(bObj, "id"),
					"type":         bType,
					"has_children": firstJSONBool(bObj, "has_children"),
					"archived":     firstJSONBool(bObj, "archived", "in_trash"),
				}
				if u := untrustedField("notion_block_text", extractBlockText(bObj, bType)); u != nil {
					entry["text"] = u
				}
				items = append(items, entry)
			}
			return map[string]any{
				"account":     acc.Alias,
				"block_id":    blockID,
				"blocks":      items,
				"count":       len(items),
				"next_cursor": nextCursor,
				"complete":    !hasMore && nextCursor == "",
			}, nil
		},
	}
}

// toolGetDatabase retrieves verified database metadata and property schema.
func toolGetDatabase(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_database",
		Group:       "databases",
		Default:     true,
		Description: "Read a Notion database's title, description, and property schema by database_id (verifies returned ID).",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Notion database schema"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":     map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"database_id": map[string]any{"type": "string", "description": "Notion database UUID."},
			},
			"required":             []string{"database_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			databaseID, err := call.RequiredString("database_id")
			if err != nil {
				return nil, err
			}
			db, err := fetchDatabaseForPreview(ctx, acc.Client.notion, databaseID)
			if err != nil {
				return nil, err
			}
			out := map[string]any{
				"account":     acc.Alias,
				"database_id": db.ID,
				"url":         sdkmcp.SanitizeURLForOutput(db.URL),
				"archived":    db.Archived,
				"properties":  db.Properties,
			}
			if u := untrustedField("notion_database_title", db.Title); u != nil {
				out["title"] = u
			}
			if u := untrustedField("notion_database_description", db.Description); u != nil {
				out["description"] = u
			}
			return out, nil
		},
	}
}

// toolQueryDatabase queries rows of a verified Notion database with optional
// single-property filter and sort.
func toolQueryDatabase(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "query_database",
		Group:       "databases",
		Default:     true,
		Description: "Query rows in a Notion database by database_id with optional filter, sort, and pagination. Row titles are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Query Notion database rows"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":              map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"database_id":          map[string]any{"type": "string", "description": "Notion database UUID."},
				"filter_property":      map[string]any{"type": "string", "description": "Optional exact property name to filter on."},
				"filter_property_type": map[string]any{"type": "string", "description": "Filter property type (for example, 'select', 'status', 'rich_text', 'checkbox')."},
				"filter_operator":      map[string]any{"type": "string", "description": "Filter operator (for example, 'equals', 'contains', 'is_not_empty')."},
				"filter_value":         map[string]any{"type": "string", "description": "Optional filter comparison value."},
				"sort_property":        map[string]any{"type": "string", "description": "Optional property name or 'created_time'/'last_edited_time' to sort by."},
				"sort_direction":       map[string]any{"type": "string", "enum": []string{"ascending", "descending"}, "description": "Sort direction."},
				"limit":                map[string]any{"type": "integer", "description": "Maximum rows to return (1-50, default 20)."},
				"start_cursor":         map[string]any{"type": "string", "description": "Pagination cursor from a previous response."},
			},
			"required":             []string{"database_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			databaseID, err := call.RequiredString("database_id")
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			filterProp, err := call.String("filter_property")
			if err != nil {
				return nil, err
			}
			filterType, err := call.String("filter_property_type")
			if err != nil {
				return nil, err
			}
			filterOp, err := call.String("filter_operator")
			if err != nil {
				return nil, err
			}
			filterVal, err := call.String("filter_value")
			if err != nil {
				return nil, err
			}
			sortProp, err := call.String("sort_property")
			if err != nil {
				return nil, err
			}
			sortDir, err := call.String("sort_direction")
			if err != nil {
				return nil, err
			}
			cursor, err := call.String("start_cursor")
			if err != nil {
				return nil, err
			}

			var filter *notion.DatabaseFilter
			if filterProp != "" || filterType != "" || filterOp != "" {
				if filterProp == "" || filterType == "" || filterOp == "" {
					return nil, sdkmcp.NewToolError(
						"invalid_argument",
						"filter_property, filter_property_type, and filter_operator must all be provided together.",
						"Provide all three filter fields or omit them.",
					)
				}
				var val any = filterVal
				if filterType == "checkbox" {
					val = strings.EqualFold(filterVal, "true")
				}
				filter = &notion.DatabaseFilter{
					Property:     filterProp,
					PropertyType: filterType,
					Operator:     filterOp,
					Value:        val,
				}
			}

			res, _, err := acc.Client.notion.QueryDatabaseSimple(ctx, notion.QueryDatabaseSimpleInput{
				DatabaseID:    databaseID,
				Filter:        filter,
				SortProperty:  sortProp,
				SortDirection: sortDir,
				PageSize:      int64Ptr(int64(limit)),
				StartCursor:   cursor,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			rows := make([]map[string]any, 0, len(res.Items))
			for _, it := range res.Items {
				rawObj := decodeJSONObject(it.Raw)
				entry := map[string]any{
					"row_id":           it.ID,
					"url":              sdkmcp.SanitizeURLForOutput(it.URL),
					"archived":         firstJSONBool(rawObj, "archived", "in_trash"),
					"last_edited_time": firstJSONString(rawObj, "last_edited_time"),
				}
				if u := untrustedField("notion_row_title", it.Title); u != nil {
					entry["title"] = u
				}
				rows = append(rows, entry)
			}
			return map[string]any{
				"account":     acc.Alias,
				"database_id": databaseID,
				"rows":        rows,
				"count":       len(rows),
				"next_cursor": res.NextCursor,
				"complete":    !res.HasMore && res.NextCursor == "",
			}, nil
		},
	}
}

// toolListComments lists comments on a Notion page or block.
func toolListComments(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_comments",
		Group:       "comments",
		Default:     true,
		Description: "List comments on a Notion page or block. Comment text is marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Notion comments"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":      map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"page_id":      map[string]any{"type": "string", "description": "Notion page UUID (provide page_id or block_id)."},
				"block_id":     map[string]any{"type": "string", "description": "Notion block UUID (provide page_id or block_id)."},
				"limit":        map[string]any{"type": "integer", "description": "Maximum comments to return (1-50, default 20)."},
				"start_cursor": map[string]any{"type": "string", "description": "Pagination cursor from a previous response."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			pageID, err := call.String("page_id")
			if err != nil {
				return nil, err
			}
			blockID, err := call.String("block_id")
			if err != nil {
				return nil, err
			}
			if pageID == "" && blockID == "" {
				return nil, sdkmcp.NewToolError("invalid_argument", "Either page_id or block_id is required.", "Provide page_id or block_id.")
			}
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			cursor, err := call.String("start_cursor")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.notion.FetchComments(ctx, notion.FetchCommentsParams{
				PageID:      pageID,
				BlockID:     blockID,
				PageSize:    int64Ptr(int64(limit)),
				StartCursor: cursor,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := decodeJSONObject(res.Data)
			hasMore := firstJSONBool(obj, "has_more")
			nextCursor := firstJSONString(obj, "next_cursor")
			var rawComments []json.RawMessage
			if rRaw, ok := obj["results"]; ok {
				_ = json.Unmarshal(rRaw, &rawComments)
			} else if rRaw, ok := obj["comments"]; ok {
				_ = json.Unmarshal(rRaw, &rawComments)
			}
			items := make([]map[string]any, 0, len(rawComments))
			for _, rc := range rawComments {
				cObj := decodeJSONObject(rc)
				if cObj == nil {
					continue
				}
				text := extractRichTextPlain(cObj["rich_text"])
				if text == "" {
					text = firstJSONString(cObj, "text", "content")
				}
				entry := map[string]any{
					"comment_id":    firstJSONString(cObj, "id"),
					"discussion_id": firstJSONString(cObj, "discussion_id"),
					"created_time":  firstJSONString(cObj, "created_time"),
				}
				if u := untrustedField("notion_comment", text); u != nil {
					entry["text"] = u
				}
				items = append(items, entry)
			}
			return map[string]any{
				"account":     acc.Alias,
				"comments":    items,
				"count":       len(items),
				"next_cursor": nextCursor,
				"complete":    !hasMore && nextCursor == "",
			}, nil
		},
	}
}

// toolListUsers lists workspace users (IDs, types, Untrusted names).
func toolListUsers(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_users",
		Group:       "accounts",
		Default:     true,
		Description: "List users in the connected Notion workspace (IDs, types, and Untrusted names).",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Notion workspace users"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":      map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"limit":        map[string]any{"type": "integer", "description": "Maximum users to return (1-50, default 20)."},
				"start_cursor": map[string]any{"type": "string", "description": "Pagination cursor from a previous response."},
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
			cursor, err := call.String("start_cursor")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.notion.ListUsers(ctx, notion.ListUsersParams{
				PageSize:    int64Ptr(int64(limit)),
				StartCursor: cursor,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := decodeJSONObject(res.Data)
			hasMore := firstJSONBool(obj, "has_more")
			nextCursor := firstJSONString(obj, "next_cursor")
			var rawUsers []json.RawMessage
			if rRaw, ok := obj["results"]; ok {
				_ = json.Unmarshal(rRaw, &rawUsers)
			} else if rRaw, ok := obj["users"]; ok {
				_ = json.Unmarshal(rRaw, &rawUsers)
			}
			items := make([]map[string]any, 0, len(rawUsers))
			for _, ru := range rawUsers {
				uObj := decodeJSONObject(ru)
				if uObj == nil {
					continue
				}
				entry := map[string]any{
					"user_id": firstJSONString(uObj, "id"),
					"type":    firstJSONString(uObj, "type"),
				}
				if u := untrustedField("notion_user_name", firstJSONString(uObj, "name")); u != nil {
					entry["name"] = u
				}
				items = append(items, entry)
			}
			return map[string]any{
				"account":     acc.Alias,
				"users":       items,
				"count":       len(items),
				"next_cursor": nextCursor,
				"complete":    !hasMore && nextCursor == "",
			}, nil
		},
	}
}
