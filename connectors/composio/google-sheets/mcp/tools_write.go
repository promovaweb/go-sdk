package sheetsmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	sheets "github.com/promovaweb/go-sdk/connectors/composio/google-sheets"
)

// createSpreadsheetInput holds validated arguments for sheets_create_spreadsheet.
type createSpreadsheetInput struct {
	// acc is the verified Google Sheets account.
	acc resolvedAccount
	// title is the new spreadsheet title.
	title string
	// folderID is the optional Google Drive folder ID.
	folderID string
	// folderName is the optional Google Drive folder name.
	folderName string
	// resolvedFolderLabel describes the verified destination folder or lookup limitation.
	resolvedFolderLabel string
	// headers holds optional first-row column headers.
	headers []string
	// rows holds optional initial data rows (up to maxWriteRows).
	rows [][]any
	// valueInputOption is RAW or USER_ENTERED.
	valueInputOption string
}

// prepareCreateSpreadsheet validates ownership and all arguments for
// sheets_create_spreadsheet before both Preview and Handler.
func prepareCreateSpreadsheet(ctx context.Context, reg *AccountRegistry, call sdkmcp.ToolCall) (createSpreadsheetInput, error) {
	acc, err := resolveAccountAndVerify(ctx, reg, call)
	if err != nil {
		return createSpreadsheetInput{}, err
	}
	var args struct {
		Account          string   `json:"account"`
		Title            string   `json:"title"`
		FolderID         string   `json:"folder_id"`
		FolderName       string   `json:"folder_name"`
		Headers          []string `json:"headers"`
		Rows             [][]any  `json:"rows"`
		ValueInputOption string   `json:"value_input_option"`
	}
	if err = decodeCallArgs(call, &args); err != nil {
		return createSpreadsheetInput{}, err
	}
	title := strings.TrimSpace(args.Title)
	if title == "" {
		return createSpreadsheetInput{}, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, `Parameter "title" is required.`, "Pass a non-empty spreadsheet title.")
	}
	if len(args.Rows) > maxWriteRows {
		return createSpreadsheetInput{}, sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf(`Parameter "rows" exceeds the maximum of %d rows per call (got %d).`, maxWriteRows, len(args.Rows)),
			fmt.Sprintf("Send at most %d rows per call.", maxWriteRows),
		)
	}
	vio, err := validateValueInputOption(args.ValueInputOption)
	if err != nil {
		return createSpreadsheetInput{}, err
	}
	folderID := strings.TrimSpace(args.FolderID)
	folderName := strings.TrimSpace(args.FolderName)
	resolvedFolder := "(root)"
	if folderID != "" {
		if name, ok := lookupDriveFolderName(ctx, acc.Client, folderID); ok {
			resolvedFolder = fmt.Sprintf("folder_id=%s (verified folder name: %q)", formatPreviewSingleLine(folderID), formatPreviewSingleLine(name))
		} else {
			resolvedFolder = fmt.Sprintf("folder_id=%s (warning: folder name could not be verified via Drive metadata)", formatPreviewSingleLine(folderID))
		}
	} else if folderName != "" {
		resolvedFolder = fmt.Sprintf("folder_name=%s (warning: Google Sheets SDK cannot search folders by name to verify uniqueness; pass folder_id if multiple folders share this name)", formatPreviewSingleLine(folderName))
	}
	return createSpreadsheetInput{
		acc:                 acc,
		title:               title,
		folderID:            folderID,
		folderName:          folderName,
		resolvedFolderLabel: resolvedFolder,
		headers:             args.Headers,
		rows:                args.Rows,
		valueInputOption:    vio,
	}, nil
}

// addSheetInput holds validated arguments and current spreadsheet state for
// sheets_add_sheet.
type addSheetInput struct {
	// acc is the verified Google Sheets account.
	acc resolvedAccount
	// sheetID is the validated Google Spreadsheet ID.
	sheetID string
	// title is the requested worksheet tab title.
	title string
	// finalTitle is the resolved worksheet tab title (suffixed when force_unique renames a duplicate).
	finalTitle string
	// renamed reports whether finalTitle was suffixed because title already existed.
	renamed bool
	// forceUnique requests automatic unique suffixing when true.
	forceUnique *bool
	// summary is the verified current spreadsheet metadata.
	summary spreadsheetSummary
}

// prepareAddSheet validates ownership, arguments, and current spreadsheet
// metadata for sheets_add_sheet.
func prepareAddSheet(ctx context.Context, reg *AccountRegistry, call sdkmcp.ToolCall) (addSheetInput, error) {
	acc, err := resolveAccountAndVerify(ctx, reg, call)
	if err != nil {
		return addSheetInput{}, err
	}
	var args struct {
		Account       string `json:"account"`
		SpreadsheetID string `json:"spreadsheet_id"`
		Title         string `json:"title"`
		ForceUnique   *bool  `json:"force_unique"`
	}
	if err = decodeCallArgs(call, &args); err != nil {
		return addSheetInput{}, err
	}
	sheetID, err := validateSpreadsheetID(args.SpreadsheetID)
	if err != nil {
		return addSheetInput{}, err
	}
	title := strings.TrimSpace(args.Title)
	if title == "" {
		return addSheetInput{}, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, `Parameter "title" is required.`, "Pass a non-empty worksheet tab title.")
	}
	summary, err := fetchVerifiedSpreadsheet(ctx, acc.Client, sheetID)
	if err != nil {
		return addSheetInput{}, err
	}
	forceUnique := args.ForceUnique != nil && *args.ForceUnique
	finalTitle, renamed, err := resolveUniqueTabTitle(title, summary.sheets, forceUnique)
	if err != nil {
		return addSheetInput{}, err
	}
	return addSheetInput{
		acc:         acc,
		sheetID:     sheetID,
		title:       title,
		finalTitle:  finalTitle,
		renamed:     renamed,
		forceUnique: args.ForceUnique,
		summary:     summary,
	}, nil
}

// appendRowsInput holds validated arguments and current spreadsheet metadata
// for sheets_append_rows.
type appendRowsInput struct {
	// acc is the verified Google Sheets account.
	acc resolvedAccount
	// sheetID is the validated Google Spreadsheet ID.
	sheetID string
	// rng is the worksheet-qualified target A1 range.
	rng string
	// sheetName is the resolved worksheet tab name.
	sheetName string
	// rows holds 1..maxWriteRows rows to append.
	rows [][]any
	// valueInputOption is RAW or USER_ENTERED.
	valueInputOption string
	// summary is the verified current spreadsheet metadata.
	summary spreadsheetSummary
}

// prepareAppendRows validates ownership, arguments, and spreadsheet metadata
// for sheets_append_rows.
func prepareAppendRows(ctx context.Context, reg *AccountRegistry, call sdkmcp.ToolCall) (appendRowsInput, error) {
	acc, err := resolveAccountAndVerify(ctx, reg, call)
	if err != nil {
		return appendRowsInput{}, err
	}
	var args struct {
		Account          string  `json:"account"`
		SpreadsheetID    string  `json:"spreadsheet_id"`
		Range            string  `json:"range"`
		Rows             [][]any `json:"rows"`
		ValueInputOption string  `json:"value_input_option"`
	}
	if err = decodeCallArgs(call, &args); err != nil {
		return appendRowsInput{}, err
	}
	sheetID, err := validateSpreadsheetID(args.SpreadsheetID)
	if err != nil {
		return appendRowsInput{}, err
	}
	rng := strings.TrimSpace(args.Range)
	if rng == "" {
		return appendRowsInput{}, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, `Parameter "range" is required.`, "Pass a sheet-qualified A1 range such as Sheet1!A:D.")
	}
	if len(args.Rows) == 0 || len(args.Rows) > maxWriteRows {
		return appendRowsInput{}, sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf(`Parameter "rows" must contain between 1 and %d rows (got %d).`, maxWriteRows, len(args.Rows)),
			fmt.Sprintf("Pass between 1 and %d rows.", maxWriteRows),
		)
	}
	vio, err := validateValueInputOption(args.ValueInputOption)
	if err != nil {
		return appendRowsInput{}, err
	}
	summary, err := fetchVerifiedSpreadsheet(ctx, acc.Client, sheetID)
	if err != nil {
		return appendRowsInput{}, err
	}
	qualifiedRange, sheetName, err := resolveRangeWithSheetName(rng, summary)
	if err != nil {
		return appendRowsInput{}, err
	}
	return appendRowsInput{
		acc:              acc,
		sheetID:          sheetID,
		rng:              qualifiedRange,
		sheetName:        sheetName,
		rows:             args.Rows,
		valueInputOption: vio,
		summary:          summary,
	}, nil
}

// updateRangeInput holds validated arguments and before-state values for
// sheets_update_range.
type updateRangeInput struct {
	// acc is the verified Google Sheets account.
	acc resolvedAccount
	// sheetID is the validated Google Spreadsheet ID.
	sheetID string
	// rng is the worksheet-qualified target A1 range.
	rng string
	// sheetName is the resolved worksheet tab name.
	sheetName string
	// values holds 1..maxWriteRows rows to write.
	values [][]any
	// valueInputOption is RAW or USER_ENTERED.
	valueInputOption string
	// summary is the verified current spreadsheet metadata.
	summary spreadsheetSummary
	// currentValues holds the existing cell values in rng before update.
	currentValues [][]any
	// currentFormulas lists any formulas currently in rng that will be overwritten.
	currentFormulas []string
	// formulasUnavailable reports that formulas could not be read for rng.
	formulasUnavailable bool
}

// prepareUpdateRange validates ownership, arguments, range bounds, spreadsheet
// metadata, and current cell values and formulas for sheets_update_range.
func prepareUpdateRange(ctx context.Context, reg *AccountRegistry, call sdkmcp.ToolCall) (updateRangeInput, error) {
	acc, err := resolveAccountAndVerify(ctx, reg, call)
	if err != nil {
		return updateRangeInput{}, err
	}
	var args struct {
		Account          string  `json:"account"`
		SpreadsheetID    string  `json:"spreadsheet_id"`
		Range            string  `json:"range"`
		Values           [][]any `json:"values"`
		ValueInputOption string  `json:"value_input_option"`
	}
	if err = decodeCallArgs(call, &args); err != nil {
		return updateRangeInput{}, err
	}
	sheetID, err := validateSpreadsheetID(args.SpreadsheetID)
	if err != nil {
		return updateRangeInput{}, err
	}
	rng := strings.TrimSpace(args.Range)
	if rng == "" {
		return updateRangeInput{}, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, `Parameter "range" is required.`, "Pass an A1 range such as Sheet1!B2:C3.")
	}
	if len(args.Values) == 0 || len(args.Values) > maxWriteRows {
		return updateRangeInput{}, sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf(`Parameter "values" must contain between 1 and %d rows (got %d).`, maxWriteRows, len(args.Values)),
			fmt.Sprintf("Pass between 1 and %d rows.", maxWriteRows),
		)
	}
	if fitErr := validateValuesFitA1Range(rng, args.Values); fitErr != nil {
		return updateRangeInput{}, fitErr
	}
	vio, err := validateValueInputOption(args.ValueInputOption)
	if err != nil {
		return updateRangeInput{}, err
	}
	summary, err := fetchVerifiedSpreadsheet(ctx, acc.Client, sheetID)
	if err != nil {
		return updateRangeInput{}, err
	}
	qualifiedRange, sheetName, err := resolveRangeWithSheetName(rng, summary)
	if err != nil {
		return updateRangeInput{}, err
	}
	currentValues, err := fetchVerifiedRangeValues(ctx, acc.Client, sheetID, qualifiedRange)
	if err != nil {
		return updateRangeInput{}, err
	}
	formulas, formulasUnavail := fetchVerifiedRangeFormulas(ctx, acc.Client, sheetID, qualifiedRange)
	return updateRangeInput{
		acc:                 acc,
		sheetID:             sheetID,
		rng:                 qualifiedRange,
		sheetName:           sheetName,
		values:              args.Values,
		valueInputOption:    vio,
		summary:             summary,
		currentValues:       currentValues,
		currentFormulas:     formulas,
		formulasUnavailable: formulasUnavail,
	}, nil
}

// writeTools returns the optional "write" tool group (off by default, requires
// sdkmcp.WithGroups("write") + sdkmcp.AllowWrite() and human confirmation).
func writeTools(reg *AccountRegistry, _ *moduleConfig) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		{
			Name:                "create_spreadsheet",
			Description:         "Create a new Google Spreadsheet with optional folder, headers, and initial rows. Requires human confirmation showing all values to be created.",
			Group:               "write",
			Permission:          sdkmcp.PermissionWrite,
			RequireConfirmation: true,
			Annotations:         sdkmcp.WriteAnnotations("Create Google Spreadsheet", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from sheets_list_accounts."
					},
					"title": {
						"type": "string",
						"description": "Title of the new Google Spreadsheet."
					},
					"folder_id": {
						"type": "string",
						"description": "Optional Google Drive folder ID."
					},
					"folder_name": {
						"type": "string",
						"description": "Optional Google Drive folder name (used when folder_id is empty)."
					},
					"headers": {
						"type": "array",
						"items": {"type": "string"},
						"description": "Optional first-row column headers."
					},
					"rows": {
						"type": "array",
						"items": {"type": "array"},
						"description": "Optional initial data rows (up to 50 rows)."
					},
					"value_input_option": {
						"type": "string",
						"enum": ["RAW", "USER_ENTERED"],
						"description": "How initial values are interpreted (default RAW)."
					}
				},
				"required": ["title"]
			}`),
			Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
				in, err := prepareCreateSpreadsheet(ctx, reg, call)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				headersStr := formatPreviewStrings(in.headers)
				rowsStr := formatPreviewMatrix(in.rows)
				formulaWarn := formatUserEnteredFormulaWarning(in.valueInputOption, in.rows)
				summaryText := fmt.Sprintf(
					"Create Google Spreadsheet %q on account %s.\nFolder: %s\nHeaders: %s\nInitial rows (%d, full): %s\nValue input option: %s",
					formatPreviewSingleLine(in.title), formatPreviewSingleLine(in.acc.Alias), in.resolvedFolderLabel, headersStr, len(in.rows), rowsStr, in.valueInputOption,
				)
				details := map[string]any{
					"account":            in.acc.Alias,
					"title":              formatPreviewSingleLine(in.title),
					"folder":             in.resolvedFolderLabel,
					"headers":            headersStr,
					"rows":               rowsStr,
					"value_input_option": in.valueInputOption,
				}
				if formulaWarn != "" {
					summaryText += "\n" + formulaWarn
					details["formula_warning"] = formulaWarn
				}
				return sdkmcp.Preview{
					Summary: summaryText,
					Details: details,
				}, nil
			},
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				in, err := prepareCreateSpreadsheet(ctx, reg, call)
				if err != nil {
					return nil, err
				}
				res, err := in.acc.Client.sheets.Create(ctx, sheets.CreateRequest{
					Title:            in.title,
					FolderID:         in.folderID,
					FolderName:       in.folderName,
					Headers:          in.headers,
					Rows:             in.rows,
					ValueInputOption: in.valueInputOption,
				})
				if err != nil {
					return nil, mapWriteError(err, "sheets_search_spreadsheets")
				}
				return map[string]any{
					"account":        in.acc.Alias,
					"spreadsheet_id": res.SpreadsheetID,
					"title":          untrustedText("spreadsheet_title", res.Title),
					"sheet_name":     untrustedText("sheet_title", res.SheetName),
					"created":        true,
				}, nil
			},
		},
		{
			Name:                "add_sheet",
			Description:         "Add a new worksheet tab to an existing Google Spreadsheet. Requires human confirmation showing current tabs (before) and the new tab (after).",
			Group:               "write",
			Permission:          sdkmcp.PermissionWrite,
			RequireConfirmation: true,
			Annotations:         sdkmcp.WriteAnnotations("Add worksheet tab", false),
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
					"title": {
						"type": "string",
						"description": "Title of the new worksheet tab."
					},
					"force_unique": {
						"type": "boolean",
						"description": "When true, append a numeric suffix if a tab with the same name already exists."
					}
				},
				"required": ["spreadsheet_id", "title"]
			}`),
			Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
				in, err := prepareAddSheet(ctx, reg, call)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				beforeTabs := make([]string, 0, len(in.summary.sheets))
				for _, tab := range in.summary.sheets {
					beforeTabs = append(beforeTabs, tab.title)
				}
				forceUnique := false
				if in.forceUnique != nil {
					forceUnique = *in.forceUnique
				}
				afterNote := fmt.Sprintf("adds tab %q (force_unique=%t)", formatPreviewSingleLine(in.finalTitle), forceUnique)
				if in.renamed {
					afterNote = fmt.Sprintf("adds tab %q (final unique name for existing %q with force_unique=true)", formatPreviewSingleLine(in.finalTitle), formatPreviewSingleLine(in.title))
				}
				return sdkmcp.Preview{
					Summary: fmt.Sprintf(
						"Add worksheet tab %q to spreadsheet %s (%q) on account %s.\nBefore tabs: %s\nAfter: %s",
						formatPreviewSingleLine(in.finalTitle), in.sheetID, formatPreviewSingleLine(in.summary.title), formatPreviewSingleLine(in.acc.Alias),
						formatPreviewStrings(beforeTabs), afterNote,
					),
					Details: map[string]any{
						"account":        in.acc.Alias,
						"spreadsheet_id": in.sheetID,
						"spreadsheet":    formatPreviewSingleLine(in.summary.title),
						"before_tabs":    formatPreviewStrings(beforeTabs),
						"title":          formatPreviewSingleLine(in.title),
						"final_title":    formatPreviewSingleLine(in.finalTitle),
						"force_unique":   forceUnique,
					},
				}, nil
			},
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				in, err := prepareAddSheet(ctx, reg, call)
				if err != nil {
					return nil, err
				}
				res, _, err := in.acc.Client.sheets.AddSheet(ctx, sheets.AddSheetParams{
					SpreadsheetID: in.sheetID,
					Title:         in.title,
					ForceUnique:   in.forceUnique,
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
					"title":          untrustedText("sheet_title", in.title),
					"added":          true,
					"result":         untrustedValue(data),
				}, nil
			},
		},
		{
			Name:                "append_rows",
			Description:         "Append 1 to 50 rows to a Google Spreadsheet range. Requires human confirmation showing the spreadsheet, range, all rows verbatim, and value_input_option.",
			Group:               "write",
			Permission:          sdkmcp.PermissionWrite,
			RequireConfirmation: true,
			Annotations:         sdkmcp.WriteAnnotations("Append rows to spreadsheet", false),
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
						"description": "Sheet-qualified A1 range (for example, Sheet1!A:D)."
					},
					"rows": {
						"type": "array",
						"items": {"type": "array"},
						"description": "1 to 50 rows to append."
					},
					"value_input_option": {
						"type": "string",
						"enum": ["RAW", "USER_ENTERED"],
						"description": "How values are interpreted (default RAW)."
					}
				},
				"required": ["spreadsheet_id", "range", "rows"]
			}`),
			Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
				in, err := prepareAppendRows(ctx, reg, call)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				rowsStr := formatPreviewMatrix(in.rows)
				formulaWarn := formatUserEnteredFormulaWarning(in.valueInputOption, in.rows)
				summaryText := fmt.Sprintf(
					"Append %d row(s) to spreadsheet %s (%q), worksheet %q, range %s on account %s.\nRows to append (full): %s\nValue input option: %s",
					len(in.rows), in.sheetID, formatPreviewSingleLine(in.summary.title), formatPreviewSingleLine(in.sheetName), formatPreviewSingleLine(in.rng), formatPreviewSingleLine(in.acc.Alias), rowsStr, in.valueInputOption,
				)
				details := map[string]any{
					"account":            in.acc.Alias,
					"spreadsheet_id":     in.sheetID,
					"spreadsheet":        formatPreviewSingleLine(in.summary.title),
					"sheet_name":         formatPreviewSingleLine(in.sheetName),
					"range":              formatPreviewSingleLine(in.rng),
					"rows":               rowsStr,
					"value_input_option": in.valueInputOption,
				}
				if formulaWarn != "" {
					summaryText += "\n" + formulaWarn
					details["formula_warning"] = formulaWarn
				}
				return sdkmcp.Preview{
					Summary: summaryText,
					Details: details,
				}, nil
			},
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				in, err := prepareAppendRows(ctx, reg, call)
				if err != nil {
					return nil, err
				}
				res, err := in.acc.Client.sheets.AppendRows(ctx, sheets.AppendRowsRequest{
					SpreadsheetID:    in.sheetID,
					Range:            in.rng,
					Rows:             in.rows,
					ValueInputOption: in.valueInputOption,
				})
				if err != nil {
					return nil, mapWriteError(err, "sheets_read_values")
				}
				if strings.TrimSpace(res.UpdatedRange) == "" {
					return nil, sdkmcp.UncertainOutcomeError(
						fmt.Errorf("sheetsmcp: append_rows returned empty updated_range"),
						502,
						"Inspect the range with sheets_read_values before retrying.",
					)
				}
				return map[string]any{
					"account":        in.acc.Alias,
					"spreadsheet_id": in.sheetID,
					"updated_range":  res.UpdatedRange,
					"updated_rows":   res.UpdatedRows,
					"appended":       true,
				}, nil
			},
		},
		{
			Name:                "update_range",
			Description:         "Overwrite a Google Spreadsheet A1 range with new cell values (1 to 50 rows). Requires human confirmation showing current values (before) and full new values (after).",
			Group:               "write",
			Permission:          sdkmcp.PermissionWrite,
			RequireConfirmation: true,
			Annotations:         sdkmcp.WriteAnnotations("Update spreadsheet range", true),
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
						"description": "Target A1 range to overwrite (for example, Sheet1!B2:C3)."
					},
					"values": {
						"type": "array",
						"items": {"type": "array"},
						"description": "1 to 50 rows of new cell values."
					},
					"value_input_option": {
						"type": "string",
						"enum": ["RAW", "USER_ENTERED"],
						"description": "How values are interpreted (default RAW)."
					}
				},
				"required": ["spreadsheet_id", "range", "values"]
			}`),
			Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
				in, err := prepareUpdateRange(ctx, reg, call)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				beforeStr := formatPreviewMatrix(in.currentValues)
				afterStr := formatPreviewMatrix(in.values)
				formulaNote := "Formulas in range: none"
				if len(in.currentFormulas) > 0 {
					formulaNote = "Formulas that will be overwritten: " + formatPreviewStrings(in.currentFormulas)
				} else if in.formulasUnavailable {
					formulaNote = "Warning: could not read formulas for this range; formulas may be present and will be lost."
				}
				userFormulaWarn := formatUserEnteredFormulaWarning(in.valueInputOption, in.values)
				summaryText := fmt.Sprintf(
					"Update spreadsheet %s (%q), worksheet %q, range %s on account %s.\nBefore (%d row(s)): %s\n%s\nAfter (%d row(s), full): %s\nValue input option: %s",
					in.sheetID, formatPreviewSingleLine(in.summary.title), formatPreviewSingleLine(in.sheetName), formatPreviewSingleLine(in.rng), formatPreviewSingleLine(in.acc.Alias),
					len(in.currentValues), beforeStr, formulaNote, len(in.values), afterStr, in.valueInputOption,
				)
				details := map[string]any{
					"account":            in.acc.Alias,
					"spreadsheet_id":     in.sheetID,
					"spreadsheet":        formatPreviewSingleLine(in.summary.title),
					"sheet_name":         formatPreviewSingleLine(in.sheetName),
					"range":              formatPreviewSingleLine(in.rng),
					"before":             beforeStr,
					"formulas":           formulaNote,
					"values":             afterStr,
					"value_input_option": in.valueInputOption,
				}
				if userFormulaWarn != "" {
					summaryText += "\n" + userFormulaWarn
					details["formula_warning"] = userFormulaWarn
				}
				return sdkmcp.Preview{
					Summary: summaryText,
					Details: details,
				}, nil
			},
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				in, err := prepareUpdateRange(ctx, reg, call)
				if err != nil {
					return nil, err
				}
				res, err := in.acc.Client.sheets.UpdateRange(ctx, sheets.UpdateRangeRequest{
					SpreadsheetID:    in.sheetID,
					Range:            in.rng,
					Values:           in.values,
					ValueInputOption: in.valueInputOption,
				})
				if err != nil {
					return nil, mapWriteError(err, "sheets_read_values")
				}
				if strings.TrimSpace(res.UpdatedRange) == "" {
					return nil, sdkmcp.UncertainOutcomeError(
						fmt.Errorf("sheetsmcp: update_range returned empty updated_range"),
						502,
						"Inspect the range with sheets_read_values before retrying.",
					)
				}
				return map[string]any{
					"account":        in.acc.Alias,
					"spreadsheet_id": in.sheetID,
					"updated_range":  res.UpdatedRange,
					"updated_cells":  res.UpdatedCells,
					"updated":        true,
				}, nil
			},
		},
	}
}
