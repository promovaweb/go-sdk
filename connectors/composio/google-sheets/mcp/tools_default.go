package sheetsmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	sheets "github.com/promovaweb/go-sdk/connectors/composio/google-sheets"
)

// defaultTools returns the 8 read-only tools enabled in the default Google
// Sheets MCP profile.
func defaultTools(reg *AccountRegistry, _ *moduleConfig) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		{
			Name:        "list_accounts",
			Description: "List the Google Sheets accounts configured for the authenticated user without exposing API keys or internal IDs.",
			Group:       "accounts",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Google Sheets accounts"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {}
			}`),
			Handler: func(_ context.Context, call sdkmcp.ToolCall) (any, error) {
				list := reg.List(call.Identity.Subject)
				items := make([]map[string]any, 0, len(list))
				for _, s := range list {
					items = append(items, map[string]any{
						"alias": s.Alias,
						"label": s.Label,
					})
				}
				return map[string]any{
					"returned": len(items),
					"complete": true,
					"accounts": items,
				}, nil
			},
		},
		{
			Name:        "search_spreadsheets",
			Description: "Search Google Spreadsheets accessible to the connected account. Returns untrusted titles and pagination state; complete is true only when no next_page_token remains.",
			Group:       "spreadsheets",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Search Google Spreadsheets"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from sheets_list_accounts."
					},
					"query": {
						"type": "string",
						"description": "Optional search query to filter spreadsheets."
					},
					"search_type": {
						"type": "string",
						"enum": ["name", "content"],
						"description": "Optional search mode: name or content."
					},
					"limit": {
						"type": "integer",
						"description": "Maximum spreadsheets per page (1 to 50; default 20)."
					},
					"page_token": {
						"type": "string",
						"description": "Optional pagination token from a previous search."
					},
					"shared_with_me": {
						"type": "boolean",
						"description": "When true, filter to spreadsheets shared with this account."
					},
					"include_trashed": {
						"type": "boolean",
						"description": "When true, include trashed spreadsheets."
					}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := resolveAccountAndVerify(ctx, reg, call)
				if err != nil {
					return nil, err
				}
				var args struct {
					Account        string `json:"account"`
					Query          string `json:"query"`
					SearchType     string `json:"search_type"`
					Limit          *int64 `json:"limit"`
					PageToken      string `json:"page_token"`
					SharedWithMe   *bool  `json:"shared_with_me"`
					IncludeTrashed *bool  `json:"include_trashed"`
				}
				if err = decodeCallArgs(call, &args); err != nil {
					return nil, err
				}
				limit := int64(defaultSearchLimit)
				if args.Limit != nil {
					if *args.Limit < 1 || *args.Limit > maxSearchLimit {
						return nil, sdkmcp.NewToolError(
							sdkmcp.CodeInvalidArguments,
							fmt.Sprintf("Parameter \"limit\" must be between 1 and %d.", maxSearchLimit),
							fmt.Sprintf("Pass a limit between 1 and %d.", maxSearchLimit),
						)
					}
					limit = *args.Limit
				}
				if args.SearchType != "" && args.SearchType != "name" && args.SearchType != "content" {
					return nil, sdkmcp.NewToolError(
						sdkmcp.CodeInvalidArguments,
						fmt.Sprintf("Invalid \"search_type\" %q.", args.SearchType),
						"Pass \"name\" or \"content\".",
					)
				}
				res, _, err := acc.Client.sheets.SearchSpreadsheets(ctx, sheets.SearchSpreadsheetsParams{
					Query:          strings.TrimSpace(args.Query),
					SearchType:     args.SearchType,
					MaxResults:     &limit,
					PageToken:      strings.TrimSpace(args.PageToken),
					SharedWithMe:   args.SharedWithMe,
					IncludeTrashed: args.IncludeTrashed,
				})
				if err != nil {
					return nil, mapReadError(err)
				}
				data, err := decodeToolData(res.Data)
				if err != nil {
					return nil, err
				}
				nextPageToken := firstNonEmptyString(data, "nextPageToken", "next_page_token")
				rawFiles := extractSlice(data, "files", "spreadsheets", "items")
				items := make([]map[string]any, 0, len(rawFiles))
				for _, entry := range rawFiles {
					m, ok := entry.(map[string]any)
					if !ok {
						continue
					}
					id := firstNonEmptyString(m, "id", "spreadsheetId", "spreadsheet_id")
					name := firstNonEmptyString(m, "name", "title")
					item := map[string]any{
						"spreadsheet_id": id,
						"name":           untrustedText("spreadsheet_title", name),
					}
					if mod := firstNonEmptyString(m, "modifiedTime", "modified_time"); mod != "" {
						item["modified_time"] = mod
					}
					items = append(items, item)
				}
				truncated := false
				if int64(len(items)) > limit {
					items = items[:limit]
					truncated = true
				}
				complete := nextPageToken == "" && !truncated
				out := map[string]any{
					"account":      acc.Alias,
					"returned":     len(items),
					"complete":     complete,
					"spreadsheets": items,
				}
				if nextPageToken != "" {
					out["next_page_token"] = nextPageToken
				}
				return out, nil
			},
		},
		{
			Name:        "get_spreadsheet_info",
			Description: "Fetch metadata for one Google Spreadsheet (title, locale, time zone, and sheet tabs) after verifying that the returned spreadsheet ID matches the requested ID.",
			Group:       "spreadsheets",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Google Spreadsheet info"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from sheets_list_accounts."
					},
					"spreadsheet_id": {
						"type": "string",
						"description": "Bare Google Spreadsheet ID from sheets_search_spreadsheets."
					}
				},
				"required": ["spreadsheet_id"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := resolveAccountAndVerify(ctx, reg, call)
				if err != nil {
					return nil, err
				}
				var args struct {
					Account       string `json:"account"`
					SpreadsheetID string `json:"spreadsheet_id"`
				}
				if err = decodeCallArgs(call, &args); err != nil {
					return nil, err
				}
				sheetID, err := validateSpreadsheetID(args.SpreadsheetID)
				if err != nil {
					return nil, err
				}
				includeGrid := false
				res, _, err := acc.Client.sheets.GetSpreadsheetInfo(ctx, sheets.GetSpreadsheetInfoParams{
					SpreadsheetID:   sheetID,
					IncludeGridData: &includeGrid,
				})
				if err != nil {
					return nil, mapReadError(err)
				}
				data, err := decodeToolData(res.Data)
				if err != nil {
					return nil, err
				}
				returnedID := firstNonEmptyString(data, "spreadsheetId", "spreadsheet_id")
				if err := verifyReturnedSpreadsheetID(sheetID, returnedID); err != nil {
					return nil, err
				}

				title := ""
				locale := ""
				timeZone := ""
				if props, ok := data["properties"].(map[string]any); ok {
					title = firstNonEmptyString(props, "title")
					locale = firstNonEmptyString(props, "locale")
					timeZone = firstNonEmptyString(props, "timeZone")
				}

				rawSheets := extractSlice(data, "sheets")
				sheetList := make([]map[string]any, 0, len(rawSheets))
				for _, entry := range rawSheets {
					m, ok := entry.(map[string]any)
					if !ok {
						continue
					}
					props, _ := m["properties"].(map[string]any)
					if props == nil {
						props = m
					}
					tab := map[string]any{
						"title": untrustedText("sheet_title", firstNonEmptyString(props, "title", "name")),
					}
					if sid, ok := props["sheetId"]; ok {
						tab["sheet_id"] = sid
					}
					if idx, ok := props["index"]; ok {
						tab["index"] = idx
					}
					if hidden, ok := props["hidden"].(bool); ok {
						tab["hidden"] = hidden
					}
					sheetList = append(sheetList, tab)
				}

				return map[string]any{
					"account":        acc.Alias,
					"spreadsheet_id": sheetID,
					"title":          untrustedText("spreadsheet_title", title),
					"locale":         locale,
					"time_zone":      timeZone,
					"returned":       len(sheetList),
					"complete":       true,
					"sheets":         sheetList,
				}, nil
			},
		},
		{
			Name:        "list_sheets",
			Description: "List visible (or all) worksheet tab names in a Google Spreadsheet, verifying the spreadsheet ID when returned.",
			Group:       "spreadsheets",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List worksheet names"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from sheets_list_accounts."
					},
					"spreadsheet_id": {
						"type": "string",
						"description": "Bare Google Spreadsheet ID."
					},
					"exclude_hidden": {
						"type": "boolean",
						"description": "When true, omit hidden worksheets."
					}
				},
				"required": ["spreadsheet_id"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := resolveAccountAndVerify(ctx, reg, call)
				if err != nil {
					return nil, err
				}
				var args struct {
					Account       string `json:"account"`
					SpreadsheetID string `json:"spreadsheet_id"`
					ExcludeHidden *bool  `json:"exclude_hidden"`
				}
				if err = decodeCallArgs(call, &args); err != nil {
					return nil, err
				}
				sheetID, err := validateSpreadsheetID(args.SpreadsheetID)
				if err != nil {
					return nil, err
				}
				res, _, err := acc.Client.sheets.GetSheetNames(ctx, sheets.GetSheetNamesParams{
					SpreadsheetID: sheetID,
					ExcludeHidden: args.ExcludeHidden,
				})
				if err != nil {
					return nil, mapReadError(err)
				}
				data, err := decodeToolData(res.Data)
				if err != nil {
					return nil, err
				}
				if returnedID := firstNonEmptyString(data, "spreadsheetId", "spreadsheet_id"); returnedID != "" {
					if err := verifyReturnedSpreadsheetID(sheetID, returnedID); err != nil {
						return nil, err
					}
				}
				rawNames := extractSlice(data, "sheet_names", "sheetNames", "sheets")
				names := make([]any, 0, len(rawNames))
				for _, entry := range rawNames {
					switch v := entry.(type) {
					case string:
						names = append(names, untrustedText("sheet_title", v))
					case map[string]any:
						names = append(names, untrustedText("sheet_title", firstNonEmptyString(v, "title", "name")))
					}
				}
				return map[string]any{
					"account":        acc.Alias,
					"spreadsheet_id": sheetID,
					"returned":       len(names),
					"complete":       true,
					"sheets":         names,
				}, nil
			},
		},
		{
			Name:        "read_values",
			Description: "Read a bounded cell range (A1 notation) from a Google Spreadsheet. Cell text is masked on a best-effort basis and wrapped as untrusted content, capped at 50 rows per call.",
			Group:       "values",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Read spreadsheet range values"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from sheets_list_accounts."
					},
					"spreadsheet_id": {
						"type": "string",
						"description": "Bare Google Spreadsheet ID."
					},
					"range": {
						"type": "string",
						"description": "A1 notation range (for example, Sheet1!A1:D50)."
					},
					"start_row": {
						"type": "integer",
						"description": "Optional 1-based inclusive start row."
					},
					"end_row": {
						"type": "integer",
						"description": "Optional 1-based inclusive end row."
					},
					"next_page_token": {
						"type": "string",
						"description": "Optional continuation token from a previous bounded read."
					}
				},
				"required": ["spreadsheet_id", "range"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := resolveAccountAndVerify(ctx, reg, call)
				if err != nil {
					return nil, err
				}
				var args struct {
					Account       string `json:"account"`
					SpreadsheetID string `json:"spreadsheet_id"`
					Range         string `json:"range"`
					StartRow      *int64 `json:"start_row"`
					EndRow        *int64 `json:"end_row"`
					NextPageToken string `json:"next_page_token"`
				}
				if err = decodeCallArgs(call, &args); err != nil {
					return nil, err
				}
				sheetID, err := validateSpreadsheetID(args.SpreadsheetID)
				if err != nil {
					return nil, err
				}
				rng := strings.TrimSpace(args.Range)
				if rng == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, `Parameter "range" is required.`, "Pass an A1 notation range such as Sheet1!A1:D50.")
				}
				if args.StartRow != nil && *args.StartRow < 1 {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, `Parameter "start_row" must be >= 1.`, "Pass a 1-based row number.")
				}
				if args.EndRow != nil && *args.EndRow < 1 {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, `Parameter "end_row" must be >= 1.`, "Pass a 1-based row number.")
				}
				if args.StartRow != nil && args.EndRow != nil && *args.EndRow < *args.StartRow {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, `Parameter "end_row" must be >= "start_row".`, "Adjust start_row and end_row.")
				}
				res, _, err := acc.Client.sheets.GetValues(ctx, sheets.GetValuesParams{
					SpreadsheetID: sheetID,
					Range:         rng,
					StartRow:      args.StartRow,
					EndRow:        args.EndRow,
					NextPageToken: strings.TrimSpace(args.NextPageToken),
				})
				if err != nil {
					return nil, mapReadError(err)
				}
				data, err := decodeToolData(res.Data)
				if err != nil {
					return nil, err
				}
				if returnedID := firstNonEmptyString(data, "spreadsheetId", "spreadsheet_id"); returnedID != "" {
					if err := verifyReturnedSpreadsheetID(sheetID, returnedID); err != nil {
						return nil, err
					}
				}
				nextPageToken := firstNonEmptyString(data, "nextPageToken", "next_page_token")
				rawRows := extractMatrix(data, "values")
				truncated := false
				if len(rawRows) > maxReadRows {
					rawRows = rawRows[:maxReadRows]
					truncated = true
				}
				complete := nextPageToken == "" && !truncated
				out := map[string]any{
					"account":        acc.Alias,
					"spreadsheet_id": sheetID,
					"range":          firstNonEmptyString(data, "range"),
					"returned":       len(rawRows),
					"complete":       complete,
					"values":         untrustedMatrix(rawRows),
				}
				if nextPageToken != "" {
					out["next_page_token"] = nextPageToken
				}
				if truncated {
					out["notice"] = fmt.Sprintf("Output capped at %d rows; narrow the range to read more.", maxReadRows)
				}
				return out, nil
			},
		},
		{
			Name:        "read_rows",
			Description: "Read a spreadsheet range as header-mapped rows (using the first row as column headers), masking secrets and wrapping external values as untrusted content, capped at 50 data rows.",
			Group:       "values",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Read header-mapped rows"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from sheets_list_accounts."
					},
					"spreadsheet_id": {
						"type": "string",
						"description": "Bare Google Spreadsheet ID."
					},
					"range": {
						"type": "string",
						"description": "A1 notation range including the header row (for example, Sheet1!A1:E100)."
					}
				},
				"required": ["spreadsheet_id", "range"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := resolveAccountAndVerify(ctx, reg, call)
				if err != nil {
					return nil, err
				}
				var args struct {
					Account       string `json:"account"`
					SpreadsheetID string `json:"spreadsheet_id"`
					Range         string `json:"range"`
				}
				if err = decodeCallArgs(call, &args); err != nil {
					return nil, err
				}
				sheetID, err := validateSpreadsheetID(args.SpreadsheetID)
				if err != nil {
					return nil, err
				}
				rng := strings.TrimSpace(args.Range)
				if rng == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, `Parameter "range" is required.`, "Pass an A1 notation range such as Sheet1!A1:E100.")
				}
				res, err := acc.Client.sheets.ReadRows(ctx, sheets.ReadRowsRequest{
					SpreadsheetID: sheetID,
					Range:         rng,
				})
				if err != nil {
					return nil, mapReadError(err)
				}
				rawData, _ := decodeToolData(res.Raw)
				if returnedID := firstNonEmptyString(rawData, "spreadsheetId", "spreadsheet_id"); returnedID != "" {
					if err := verifyReturnedSpreadsheetID(sheetID, returnedID); err != nil {
						return nil, err
					}
				}
				nextPageToken := firstNonEmptyString(rawData, "nextPageToken", "next_page_token")
				headers := make([]any, 0, len(res.Headers))
				for _, h := range res.Headers {
					headers = append(headers, untrustedText("column_header", h))
				}
				rows := res.Rows
				truncated := false
				if len(rows) > maxReadRows {
					rows = rows[:maxReadRows]
					truncated = true
				}
				outRows := make([]map[string]any, 0, len(rows))
				for _, r := range rows {
					rowObj := make(map[string]any, len(r))
					for k, v := range r {
						rowObj[maskSecrets(k)] = untrustedText("cell_value", v)
					}
					outRows = append(outRows, rowObj)
				}
				complete := nextPageToken == "" && !truncated
				out := map[string]any{
					"account":        acc.Alias,
					"spreadsheet_id": sheetID,
					"range":          res.Range,
					"headers":        headers,
					"returned":       len(outRows),
					"complete":       complete,
					"rows":           outRows,
				}
				if nextPageToken != "" {
					out["next_page_token"] = nextPageToken
				}
				if truncated {
					out["notice"] = fmt.Sprintf("Output capped at %d rows; narrow the range to read more.", maxReadRows)
				}
				return out, nil
			},
		},
		{
			Name:        "lookup_row",
			Description: "Find a row matching an exact cell text value in a Google Spreadsheet. Matched cell values are masked on a best-effort basis and wrapped as untrusted content.",
			Group:       "values",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Lookup spreadsheet row"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from sheets_list_accounts."
					},
					"spreadsheet_id": {
						"type": "string",
						"description": "Bare Google Spreadsheet ID."
					},
					"query": {
						"type": "string",
						"description": "Exact cell text value to search for."
					},
					"range": {
						"type": "string",
						"description": "Optional A1 notation range to restrict the search."
					},
					"case_sensitive": {
						"type": "boolean",
						"description": "When true, match case sensitively."
					}
				},
				"required": ["spreadsheet_id", "query"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := resolveAccountAndVerify(ctx, reg, call)
				if err != nil {
					return nil, err
				}
				var args struct {
					Account       string `json:"account"`
					SpreadsheetID string `json:"spreadsheet_id"`
					Query         string `json:"query"`
					Range         string `json:"range"`
					CaseSensitive *bool  `json:"case_sensitive"`
				}
				if err = decodeCallArgs(call, &args); err != nil {
					return nil, err
				}
				sheetID, err := validateSpreadsheetID(args.SpreadsheetID)
				if err != nil {
					return nil, err
				}
				if strings.TrimSpace(args.Query) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, `Parameter "query" is required.`, "Pass the exact cell text to look up.")
				}
				res, _, err := acc.Client.sheets.LookupRow(ctx, sheets.LookupRowParams{
					SpreadsheetID: sheetID,
					Query:         args.Query,
					Range:         strings.TrimSpace(args.Range),
					CaseSensitive: args.CaseSensitive,
				})
				if err != nil {
					return nil, mapReadError(err)
				}
				data, err := decodeToolData(res.Data)
				if err != nil {
					return nil, err
				}
				if returnedID := firstNonEmptyString(data, "spreadsheetId", "spreadsheet_id"); returnedID != "" {
					if err := verifyReturnedSpreadsheetID(sheetID, returnedID); err != nil {
						return nil, err
					}
				}
				return map[string]any{
					"account":        acc.Alias,
					"spreadsheet_id": sheetID,
					"complete":       true,
					"match":          untrustedValue(data),
				}, nil
			},
		},
		{
			Name:        "read_batch_values",
			Description: "Read multiple A1 ranges (1 to 10 ranges) from a Google Spreadsheet in one call. Cell values are masked on a best-effort basis and wrapped as untrusted content, capped at 50 rows per range.",
			Group:       "values",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Batch read spreadsheet ranges"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from sheets_list_accounts."
					},
					"spreadsheet_id": {
						"type": "string",
						"description": "Bare Google Spreadsheet ID."
					},
					"ranges": {
						"type": "array",
						"items": {"type": "string"},
						"description": "Between 1 and 10 A1 notation ranges (for example, [\"Sheet1!A1:C20\", \"Sheet2!A1:B10\"])."
					}
				},
				"required": ["spreadsheet_id", "ranges"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := resolveAccountAndVerify(ctx, reg, call)
				if err != nil {
					return nil, err
				}
				var args struct {
					Account       string   `json:"account"`
					SpreadsheetID string   `json:"spreadsheet_id"`
					Ranges        []string `json:"ranges"`
				}
				if err = decodeCallArgs(call, &args); err != nil {
					return nil, err
				}
				sheetID, err := validateSpreadsheetID(args.SpreadsheetID)
				if err != nil {
					return nil, err
				}
				if len(args.Ranges) == 0 || len(args.Ranges) > 10 {
					return nil, sdkmcp.NewToolError(
						sdkmcp.CodeInvalidArguments,
						fmt.Sprintf(`Parameter "ranges" must contain between 1 and 10 entries (got %d).`, len(args.Ranges)),
						"Pass between 1 and 10 non-empty A1 ranges.",
					)
				}
				rawRanges := make([]json.RawMessage, 0, len(args.Ranges))
				for i, r := range args.Ranges {
					clean := strings.TrimSpace(r)
					if clean == "" {
						return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, fmt.Sprintf("ranges[%d] must not be empty.", i), "Remove empty range entries.")
					}
					b, _ := json.Marshal(clean)
					rawRanges = append(rawRanges, json.RawMessage(b))
				}
				res, _, err := acc.Client.sheets.BatchGet(ctx, sheets.BatchGetParams{
					SpreadsheetID: sheetID,
					Ranges:        rawRanges,
				})
				if err != nil {
					return nil, mapReadError(err)
				}
				data, err := decodeToolData(res.Data)
				if err != nil {
					return nil, err
				}
				if returnedID := firstNonEmptyString(data, "spreadsheetId", "spreadsheet_id"); returnedID != "" {
					if err := verifyReturnedSpreadsheetID(sheetID, returnedID); err != nil {
						return nil, err
					}
				}
				rawValueRanges := extractSlice(data, "valueRanges", "value_ranges")
				outRanges := make([]map[string]any, 0, len(rawValueRanges))
				truncatedAny := false
				for _, entry := range rawValueRanges {
					m, ok := entry.(map[string]any)
					if !ok {
						continue
					}
					rows := extractMatrix(m, "values")
					trunc := false
					if len(rows) > maxReadRows {
						rows = rows[:maxReadRows]
						trunc = true
						truncatedAny = true
					}
					outRanges = append(outRanges, map[string]any{
						"range":    firstNonEmptyString(m, "range"),
						"returned": len(rows),
						"complete": !trunc,
						"values":   untrustedMatrix(rows),
					})
				}
				return map[string]any{
					"account":        acc.Alias,
					"spreadsheet_id": sheetID,
					"returned":       len(outRanges),
					"complete":       !truncatedAny,
					"value_ranges":   outRanges,
				}, nil
			},
		},
	}
}

// extractSlice returns the first slice found in m under any of keys (or nil).
func extractSlice(m map[string]any, keys ...string) []any {
	for _, k := range keys {
		if s, ok := m[k].([]any); ok {
			return s
		}
	}
	return nil
}

// extractMatrix extracts a 2D cell matrix from m[key].
func extractMatrix(m map[string]any, key string) [][]any {
	raw, ok := m[key].([]any)
	if !ok {
		return [][]any{}
	}
	out := make([][]any, 0, len(raw))
	for _, row := range raw {
		if cols, ok := row.([]any); ok {
			out = append(out, cols)
		}
	}
	return out
}
