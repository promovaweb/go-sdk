package sheetsmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	sheets "github.com/promovaweb/go-sdk/connectors/composio/google-sheets"
)

// clearValuesInput holds validated arguments and current values for
// sheets_clear_values.
type clearValuesInput struct {
	// acc is the verified Google Sheets account.
	acc resolvedAccount
	// sheetID is the validated Google Spreadsheet ID.
	sheetID string
	// rng is the worksheet-qualified target A1 range to clear.
	rng string
	// sheetName is the resolved worksheet tab name.
	sheetName string
	// summary is the verified current spreadsheet metadata.
	summary spreadsheetSummary
	// currentValues holds the cell values currently in rng before clearing.
	currentValues [][]any
	// currentFormulas lists any formulas currently in rng that will be lost.
	currentFormulas []string
	// formulasUnavailable reports that formulas could not be read for rng.
	formulasUnavailable bool
}

// prepareClearValues validates ownership, arguments, spreadsheet metadata, and
// current cell values and formulas for sheets_clear_values.
func prepareClearValues(ctx context.Context, reg *AccountRegistry, call sdkmcp.ToolCall) (clearValuesInput, error) {
	acc, err := resolveAccountAndVerify(ctx, reg, call)
	if err != nil {
		return clearValuesInput{}, err
	}
	var args struct {
		Account       string `json:"account"`
		SpreadsheetID string `json:"spreadsheet_id"`
		Range         string `json:"range"`
	}
	if err = decodeCallArgs(call, &args); err != nil {
		return clearValuesInput{}, err
	}
	sheetID, err := validateSpreadsheetID(args.SpreadsheetID)
	if err != nil {
		return clearValuesInput{}, err
	}
	rng := strings.TrimSpace(args.Range)
	if rng == "" {
		return clearValuesInput{}, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, `Parameter "range" is required.`, "Pass an A1 range to clear such as Sheet1!A2:D10.")
	}
	summary, err := fetchVerifiedSpreadsheet(ctx, acc.Client, sheetID)
	if err != nil {
		return clearValuesInput{}, err
	}
	qualifiedRange, sheetName, err := resolveRangeWithSheetName(rng, summary)
	if err != nil {
		return clearValuesInput{}, err
	}
	currentValues, err := fetchVerifiedRangeValues(ctx, acc.Client, sheetID, qualifiedRange)
	if err != nil {
		return clearValuesInput{}, err
	}
	formulas, formulasUnavail := fetchVerifiedRangeFormulas(ctx, acc.Client, sheetID, qualifiedRange)
	return clearValuesInput{
		acc:                 acc,
		sheetID:             sheetID,
		rng:                 qualifiedRange,
		sheetName:           sheetName,
		summary:             summary,
		currentValues:       currentValues,
		currentFormulas:     formulas,
		formulasUnavailable: formulasUnavail,
	}, nil
}

// deleteSheetInput holds validated arguments and target worksheet tab metadata
// for sheets_delete_sheet.
type deleteSheetInput struct {
	// acc is the verified Google Sheets account.
	acc resolvedAccount
	// sheetID is the validated Google Spreadsheet ID.
	sheetID string
	// tab is the verified worksheet tab to delete.
	tab sheetTabInfo
	// summary is the verified current spreadsheet metadata.
	summary spreadsheetSummary
	// sampleRows holds the leading rows currently inside the tab that will be lost.
	sampleRows [][]any
}

// prepareDeleteSheet validates ownership, arguments, and verifies that sheet_id
// exists in the target spreadsheet before Preview and Handler.
func prepareDeleteSheet(ctx context.Context, reg *AccountRegistry, call sdkmcp.ToolCall) (deleteSheetInput, error) {
	acc, err := resolveAccountAndVerify(ctx, reg, call)
	if err != nil {
		return deleteSheetInput{}, err
	}
	var args struct {
		Account       string `json:"account"`
		SpreadsheetID string `json:"spreadsheet_id"`
		SheetID       *int64 `json:"sheet_id"`
	}
	if err = decodeCallArgs(call, &args); err != nil {
		return deleteSheetInput{}, err
	}
	sheetID, err := validateSpreadsheetID(args.SpreadsheetID)
	if err != nil {
		return deleteSheetInput{}, err
	}
	if args.SheetID == nil || *args.SheetID < 0 {
		return deleteSheetInput{}, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, `Parameter "sheet_id" must be a non-negative integer.`, "Pass the numeric sheet_id from sheets_get_spreadsheet_info.")
	}
	summary, err := fetchVerifiedSpreadsheet(ctx, acc.Client, sheetID)
	if err != nil {
		return deleteSheetInput{}, err
	}
	for _, tab := range summary.sheets {
		if tab.id == *args.SheetID {
			if len(summary.sheets) <= 1 {
				return deleteSheetInput{}, sdkmcp.NewToolError(
					sdkmcp.CodeInvalidArguments,
					fmt.Sprintf("Cannot delete worksheet %q (sheet_id=%d): it is the only worksheet in the spreadsheet.", formatPreviewSingleLine(tab.title), tab.id),
					"Add another worksheet tab first; Google Sheets requires at least one tab.",
				)
			}
			escapedTitle := strings.ReplaceAll(tab.title, "'", "''")
			sampleRows, rErr := fetchVerifiedRangeValues(ctx, acc.Client, sheetID, fmt.Sprintf("'%s'!A1:Z20", escapedTitle))
			if rErr != nil {
				return deleteSheetInput{}, rErr
			}
			return deleteSheetInput{
				acc:        acc,
				sheetID:    sheetID,
				tab:        tab,
				summary:    summary,
				sampleRows: sampleRows,
			}, nil
		}
	}
	return deleteSheetInput{}, sdkmcp.NewToolError(
		sdkmcp.CodeNotFound,
		fmt.Sprintf("Worksheet with sheet_id %d was not found in spreadsheet %q.", *args.SheetID, sheetID),
		"Inspect available worksheet IDs with sheets_get_spreadsheet_info.",
	)
}

// deleteDimensionInput holds validated arguments, target worksheet metadata,
// and the actual cell content of the rows or columns to be deleted.
type deleteDimensionInput struct {
	// acc is the verified Google Sheets account.
	acc resolvedAccount
	// sheetID is the validated Google Spreadsheet ID.
	sheetID string
	// tab is the verified worksheet tab.
	tab sheetTabInfo
	// dimension is ROWS or COLUMNS.
	dimension string
	// startIndex is the 0-based inclusive start index.
	startIndex int64
	// endIndex is the 0-based exclusive end index.
	endIndex int64
	// humanRange describes the 1-based rows or column letters (for example, "rows 2..4" or "columns B..C").
	humanRange string
	// contentRange is the A1 range inspected to show the cells being deleted.
	contentRange string
	// targetValues holds the current cell values in contentRange.
	targetValues [][]any
	// currentFormulas holds formulas found in contentRange via FORMULA render option.
	currentFormulas []string
	// formulasUnavailable reports when reading formulas failed or was not supported.
	formulasUnavailable bool
	// sampleWarning warns when the worksheet extends beyond contentRange or its size was omitted.
	sampleWarning string
	// summary is the verified current spreadsheet metadata.
	summary spreadsheetSummary
}

// prepareDeleteDimension validates ownership, arguments, span bounds,
// worksheet existence, grid bounds, and reads the content that will be deleted
// for sheets_delete_dimension.
func prepareDeleteDimension(ctx context.Context, reg *AccountRegistry, call sdkmcp.ToolCall) (deleteDimensionInput, error) {
	acc, err := resolveAccountAndVerify(ctx, reg, call)
	if err != nil {
		return deleteDimensionInput{}, err
	}
	var args struct {
		Account       string `json:"account"`
		SpreadsheetID string `json:"spreadsheet_id"`
		SheetID       *int64 `json:"sheet_id"`
		Dimension     string `json:"dimension"`
		StartIndex    *int64 `json:"start_index"`
		EndIndex      *int64 `json:"end_index"`
	}
	if err = decodeCallArgs(call, &args); err != nil {
		return deleteDimensionInput{}, err
	}
	sheetID, err := validateSpreadsheetID(args.SpreadsheetID)
	if err != nil {
		return deleteDimensionInput{}, err
	}
	if args.SheetID == nil || *args.SheetID < 0 {
		return deleteDimensionInput{}, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, `Parameter "sheet_id" must be a non-negative integer.`, "Pass the numeric sheet_id from sheets_get_spreadsheet_info.")
	}
	dim := strings.TrimSpace(args.Dimension)
	if dim != "ROWS" && dim != "COLUMNS" {
		return deleteDimensionInput{}, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, fmt.Sprintf(`Invalid "dimension" %q.`, formatPreviewSingleLine(dim)), `Pass "ROWS" or "COLUMNS".`)
	}
	if args.StartIndex == nil || args.EndIndex == nil || *args.StartIndex < 0 || *args.EndIndex <= *args.StartIndex {
		return deleteDimensionInput{}, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, `Parameters "start_index" (>= 0) and "end_index" (> start_index) are required.`, "Pass valid 0-based start_index and exclusive end_index.")
	}
	if *args.EndIndex-*args.StartIndex > maxDeleteSpan {
		return deleteDimensionInput{}, sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf("Cannot delete more than %d %s per call (requested %d).", maxDeleteSpan, dim, *args.EndIndex-*args.StartIndex),
			fmt.Sprintf("Delete at most %d %s per call.", maxDeleteSpan, dim),
		)
	}
	summary, err := fetchVerifiedSpreadsheet(ctx, acc.Client, sheetID)
	if err != nil {
		return deleteDimensionInput{}, err
	}
	for _, tab := range summary.sheets {
		if tab.id != *args.SheetID {
			continue
		}
		escapedTitle := strings.ReplaceAll(tab.title, "'", "''")
		var humanRange, contentRange, sampleWarning string
		if dim == "ROWS" {
			if tab.rowCount > 0 && *args.EndIndex > tab.rowCount {
				return deleteDimensionInput{}, sdkmcp.NewToolError(
					sdkmcp.CodeInvalidArguments,
					fmt.Sprintf("Row range %d..%d (1-based) exceeds worksheet %q size (%d rows).", *args.StartIndex+1, *args.EndIndex, formatPreviewSingleLine(tab.title), tab.rowCount),
					fmt.Sprintf("Pass end_index <= %d.", tab.rowCount),
				)
			}
			lastColIdx := int64(25)
			if tab.columnCount > 0 && tab.columnCount-1 < lastColIdx {
				lastColIdx = tab.columnCount - 1
			}
			humanRange = fmt.Sprintf("rows %d..%d", *args.StartIndex+1, *args.EndIndex)
			contentRange = fmt.Sprintf("'%s'!A%d:%s%d", escapedTitle, *args.StartIndex+1, columnIndexToLetters(lastColIdx), *args.EndIndex)
			switch {
			case tab.columnCount <= 0:
				sampleWarning = "Warning: worksheet column count was not reported; data beyond column Z in these rows may exist and will also be permanently deleted."
			case tab.columnCount > 26:
				sampleWarning = fmt.Sprintf("Warning: preview shows only columns A..Z out of %d columns (tab size: %d rows x %d columns); remaining columns beyond Z in these rows will also be permanently deleted.", tab.columnCount, tab.rowCount, tab.columnCount)
			}
		} else {
			if tab.columnCount > 0 && *args.EndIndex > tab.columnCount {
				return deleteDimensionInput{}, sdkmcp.NewToolError(
					sdkmcp.CodeInvalidArguments,
					fmt.Sprintf("Column range %s..%s exceeds worksheet %q size (%d columns).", columnIndexToLetters(*args.StartIndex), columnIndexToLetters(*args.EndIndex-1), formatPreviewSingleLine(tab.title), tab.columnCount),
					fmt.Sprintf("Pass end_index <= %d.", tab.columnCount),
				)
			}
			lastRow := int64(50)
			if tab.rowCount > 0 && tab.rowCount < lastRow {
				lastRow = tab.rowCount
			}
			startCol := columnIndexToLetters(*args.StartIndex)
			endCol := columnIndexToLetters(*args.EndIndex - 1)
			humanRange = fmt.Sprintf("columns %s..%s", startCol, endCol)
			contentRange = fmt.Sprintf("'%s'!%s1:%s%d", escapedTitle, startCol, endCol, lastRow)
			switch {
			case tab.rowCount <= 0:
				sampleWarning = "Warning: worksheet row count was not reported; data beyond row 50 in these columns may exist and will also be permanently deleted."
			case tab.rowCount > 50:
				sampleWarning = fmt.Sprintf("Warning: preview shows only rows 1..50 out of %d rows (tab size: %d rows x %d columns); remaining rows beyond row 50 in these columns will also be permanently deleted.", tab.rowCount, tab.rowCount, tab.columnCount)
			}
		}
		targetValues, rErr := fetchVerifiedRangeValues(ctx, acc.Client, sheetID, contentRange)
		if rErr != nil {
			return deleteDimensionInput{}, rErr
		}
		formulas, formulasUnavail := fetchVerifiedRangeFormulas(ctx, acc.Client, sheetID, contentRange)
		return deleteDimensionInput{
			acc:                 acc,
			sheetID:             sheetID,
			tab:                 tab,
			dimension:           dim,
			startIndex:          *args.StartIndex,
			endIndex:            *args.EndIndex,
			humanRange:          humanRange,
			contentRange:        contentRange,
			targetValues:        targetValues,
			currentFormulas:     formulas,
			formulasUnavailable: formulasUnavail,
			sampleWarning:       sampleWarning,
			summary:             summary,
		}, nil
	}
	return deleteDimensionInput{}, sdkmcp.NewToolError(
		sdkmcp.CodeNotFound,
		fmt.Sprintf("Worksheet with sheet_id %d was not found in spreadsheet %q.", *args.SheetID, sheetID),
		"Inspect available worksheet IDs with sheets_get_spreadsheet_info.",
	)
}

// destructiveTools returns the isolated "destructive" tool group (registered
// only when WithDestructive() is passed, off by default, requires
// sdkmcp.WithGroups("destructive") + sdkmcp.AllowDelete() and human confirmation).
func destructiveTools(reg *AccountRegistry, _ *moduleConfig) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		{
			Name:                "clear_values",
			Description:         "Permanently clear cell values in a Google Spreadsheet A1 range. Requires human confirmation showing current values (before) that will be erased.",
			Group:               "destructive",
			Permission:          sdkmcp.PermissionDelete,
			RequireConfirmation: true,
			Annotations:         sdkmcp.DestructiveAnnotations("Clear spreadsheet range values", true),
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
						"description": "A1 range whose values will be cleared."
					}
				},
				"required": ["spreadsheet_id", "range"]
			}`),
			Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
				in, err := prepareClearValues(ctx, reg, call)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				beforeStr := formatPreviewMatrix(in.currentValues)
				formulaNote := "Formulas in range: none"
				if len(in.currentFormulas) > 0 {
					formulaNote = "Formulas that will be lost: " + formatPreviewStrings(in.currentFormulas)
				} else if in.formulasUnavailable {
					formulaNote = "Warning: could not read formulas for this range; formulas may be present and will be lost."
				}
				return sdkmcp.Preview{
					Summary: fmt.Sprintf(
						"Clear values in spreadsheet %s (%q), worksheet %q, range %s on account %s.\nBefore (%d row(s), full): %s\n%s\nAfter: all values and formulas in %s cleared (empty).",
						in.sheetID, formatPreviewSingleLine(in.summary.title), formatPreviewSingleLine(in.sheetName), formatPreviewSingleLine(in.rng), formatPreviewSingleLine(in.acc.Alias),
						len(in.currentValues), beforeStr, formulaNote, formatPreviewSingleLine(in.rng),
					),
					Details: map[string]any{
						"account":        in.acc.Alias,
						"spreadsheet_id": in.sheetID,
						"spreadsheet":    formatPreviewSingleLine(in.summary.title),
						"sheet_name":     formatPreviewSingleLine(in.sheetName),
						"range":          formatPreviewSingleLine(in.rng),
						"before":         beforeStr,
						"formulas":       formulaNote,
						"after":          "cleared (empty)",
					},
				}, nil
			},
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				in, err := prepareClearValues(ctx, reg, call)
				if err != nil {
					return nil, err
				}
				res, _, err := in.acc.Client.sheets.ClearValues(ctx, sheets.ClearValuesParams{
					SpreadsheetID: in.sheetID,
					Range:         in.rng,
				})
				if err != nil {
					return nil, mapWriteError(err, "sheets_read_values")
				}
				data, err := decodeToolData(res.Data)
				if err != nil {
					return nil, sdkmcp.UncertainOutcomeError(err, 502, "Inspect the range with sheets_read_values before retrying.")
				}
				clearedRange := firstNonEmptyString(data, "clearedRange", "cleared_range")
				if clearedRange == "" {
					return nil, sdkmcp.UncertainOutcomeError(
						fmt.Errorf("sheetsmcp: clear_values returned empty cleared_range"),
						502,
						"Inspect the range with sheets_read_values before retrying.",
					)
				}
				if retID := firstNonEmptyString(data, "spreadsheetId", "spreadsheet_id"); retID != "" {
					if err := verifyReturnedSpreadsheetID(in.sheetID, retID); err != nil {
						return nil, sdkmcp.UncertainOutcomeError(err, 502, "Inspect the range with sheets_read_values before retrying.")
					}
				}
				return map[string]any{
					"account":        in.acc.Alias,
					"spreadsheet_id": in.sheetID,
					"cleared_range":  clearedRange,
					"cleared":        true,
				}, nil
			},
		},
		{
			Name:                "delete_sheet",
			Description:         "Permanently delete a worksheet tab from a Google Spreadsheet. Requires human confirmation showing the spreadsheet and exact worksheet name/ID.",
			Group:               "destructive",
			Permission:          sdkmcp.PermissionDelete,
			RequireConfirmation: true,
			Annotations:         sdkmcp.DestructiveAnnotations("Delete worksheet tab", false),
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
					"sheet_id": {
						"type": "integer",
						"description": "Numeric sheet_id of the worksheet tab to delete permanently."
					}
				},
				"required": ["spreadsheet_id", "sheet_id"]
			}`),
			Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
				in, err := prepareDeleteSheet(ctx, reg, call)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				remaining := make([]string, 0, len(in.summary.sheets))
				for _, tab := range in.summary.sheets {
					if tab.id != in.tab.id {
						remaining = append(remaining, tab.title)
					}
				}
				sampleStr := formatPreviewMatrix(in.sampleRows)
				tabSize := "dimensions not reported"
				if in.tab.rowCount > 0 && in.tab.columnCount > 0 {
					tabSize = fmt.Sprintf("%d rows x %d columns", in.tab.rowCount, in.tab.columnCount)
				}
				sampleNote := fmt.Sprintf("Sample of A1:Z20 only (tab size: %s); additional cells outside A1:Z20 will also be permanently deleted.", tabSize)
				return sdkmcp.Preview{
					Summary: fmt.Sprintf(
						"Permanently delete worksheet tab %q (sheet_id=%d, %s) from spreadsheet %s (%q) on account %s. This cannot be undone.\n%s\nSample data in tab (%d row(s)): %s\nAfter remaining tabs: %s",
						formatPreviewSingleLine(in.tab.title), in.tab.id, tabSize, in.sheetID, formatPreviewSingleLine(in.summary.title), formatPreviewSingleLine(in.acc.Alias), sampleNote, len(in.sampleRows), sampleStr, formatPreviewStrings(remaining),
					),
					Details: map[string]any{
						"account":        in.acc.Alias,
						"spreadsheet_id": in.sheetID,
						"spreadsheet":    formatPreviewSingleLine(in.summary.title),
						"sheet_id":       in.tab.id,
						"tab_title":      formatPreviewSingleLine(in.tab.title),
						"tab_size":       tabSize,
						"sample_note":    sampleNote,
						"before_data":    sampleStr,
						"remaining_tabs": formatPreviewStrings(remaining),
					},
				}, nil
			},
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				in, err := prepareDeleteSheet(ctx, reg, call)
				if err != nil {
					return nil, err
				}
				res, _, err := in.acc.Client.sheets.DeleteSheet(ctx, sheets.DeleteSheetParams{
					SpreadsheetID: in.sheetID,
					SheetID:       in.tab.id,
				})
				if err != nil {
					return nil, mapWriteError(err, "sheets_get_spreadsheet_info")
				}
				data, err := decodeToolData(res.Data)
				if err != nil {
					return nil, sdkmcp.UncertainOutcomeError(err, 502, "Inspect the spreadsheet with sheets_get_spreadsheet_info before retrying.")
				}
				if err := verifyReturnedSpreadsheetID(in.sheetID, firstNonEmptyString(data, "spreadsheetId", "spreadsheet_id")); err != nil {
					return nil, sdkmcp.UncertainOutcomeError(err, 502, "Inspect the spreadsheet with sheets_get_spreadsheet_info before retrying.")
				}
				return map[string]any{
					"account":        in.acc.Alias,
					"spreadsheet_id": in.sheetID,
					"sheet_id":       in.tab.id,
					"deleted":        true,
				}, nil
			},
		},
		{
			Name:                "delete_dimension",
			Description:         "Permanently delete up to 50 rows or columns (0-based [start_index, end_index)) from a worksheet tab. Requires human confirmation.",
			Group:               "destructive",
			Permission:          sdkmcp.PermissionDelete,
			RequireConfirmation: true,
			Annotations:         sdkmcp.DestructiveAnnotations("Delete worksheet rows or columns", false),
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
					"sheet_id": {
						"type": "integer",
						"description": "Numeric sheet_id of the worksheet tab."
					},
					"dimension": {
						"type": "string",
						"enum": ["ROWS", "COLUMNS"],
						"description": "Dimension to delete: ROWS or COLUMNS."
					},
					"start_index": {
						"type": "integer",
						"description": "0-based inclusive start index."
					},
					"end_index": {
						"type": "integer",
						"description": "0-based exclusive end index (at most 50 entries per call)."
					}
				},
				"required": ["spreadsheet_id", "sheet_id", "dimension", "start_index", "end_index"]
			}`),
			Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
				in, err := prepareDeleteDimension(ctx, reg, call)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				count := in.endIndex - in.startIndex
				contentStr := formatPreviewMatrix(in.targetValues)
				formulaNote := "Formulas in range: none"
				if len(in.currentFormulas) > 0 {
					formulaNote = "Formulas that will be lost: " + formatPreviewStrings(in.currentFormulas)
				} else if in.formulasUnavailable {
					formulaNote = "Warning: could not read formulas for this range; formulas may be present and will be lost."
				}
				sampleWarnLine := ""
				if in.sampleWarning != "" {
					sampleWarnLine = "\n" + in.sampleWarning
				}
				details := map[string]any{
					"account":           in.acc.Alias,
					"spreadsheet_id":    in.sheetID,
					"spreadsheet":       formatPreviewSingleLine(in.summary.title),
					"sheet_id":          in.tab.id,
					"tab_title":         formatPreviewSingleLine(in.tab.title),
					"dimension":         in.dimension,
					"human_range":       in.humanRange,
					"content_range":     formatPreviewSingleLine(in.contentRange),
					"content_to_delete": contentStr,
					"formulas":          formulaNote,
					"start_index":       in.startIndex,
					"end_index":         in.endIndex,
					"count":             count,
				}
				if in.sampleWarning != "" {
					details["sample_warning"] = in.sampleWarning
				}
				return sdkmcp.Preview{
					Summary: fmt.Sprintf(
						"Permanently delete %d %s (%s; 0-based index %d to %d exclusive) from worksheet %q (sheet_id=%d) in spreadsheet %s (%q) on account %s. This cannot be undone.%s\nContent in %s (%d row(s)): %s\n%s",
						count, in.dimension, in.humanRange, in.startIndex, in.endIndex, formatPreviewSingleLine(in.tab.title), in.tab.id, in.sheetID, formatPreviewSingleLine(in.summary.title), formatPreviewSingleLine(in.acc.Alias),
						sampleWarnLine,
						formatPreviewSingleLine(in.contentRange), len(in.targetValues), contentStr, formulaNote,
					),
					Details: details,
				}, nil
			},
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				in, err := prepareDeleteDimension(ctx, reg, call)
				if err != nil {
					return nil, err
				}
				sid := in.tab.id
				start := in.startIndex
				end := in.endIndex
				res, _, err := in.acc.Client.sheets.DeleteDimension(ctx, sheets.DeleteDimensionParams{
					SpreadsheetID: in.sheetID,
					SheetID:       &sid,
					Dimension:     in.dimension,
					StartIndex:    &start,
					EndIndex:      &end,
				})
				if err != nil {
					return nil, mapWriteError(err, "sheets_get_spreadsheet_info")
				}
				data, err := decodeToolData(res.Data)
				if err != nil {
					return nil, sdkmcp.UncertainOutcomeError(err, 502, "Inspect the spreadsheet with sheets_get_spreadsheet_info before retrying.")
				}
				if err := verifyReturnedSpreadsheetID(in.sheetID, firstNonEmptyString(data, "spreadsheetId", "spreadsheet_id")); err != nil {
					return nil, sdkmcp.UncertainOutcomeError(err, 502, "Inspect the spreadsheet with sheets_get_spreadsheet_info before retrying.")
				}
				return map[string]any{
					"account":        in.acc.Alias,
					"spreadsheet_id": in.sheetID,
					"sheet_id":       in.tab.id,
					"dimension":      in.dimension,
					"deleted_count":  in.endIndex - in.startIndex,
					"deleted":        true,
				}, nil
			},
		},
	}
}
