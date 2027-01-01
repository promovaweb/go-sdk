// Command clean-and-sort runs find-and-replace normalization followed by range
// sorting in a single flow using GOOGLESHEETS_FIND_REPLACE and
// GOOGLESHEETS_SORT_RANGE.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	sheets "github.com/promovaweb/go-sdk/connectors/composio/google-sheets"
)

// main runs find-and-replace and range sorting when COMPOSIO_CONFIRM_WRITE=yes.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		fmt.Fprintln(os.Stderr, "set COMPOSIO_CONFIRM_WRITE=yes to execute write examples")
		os.Exit(2)
	}

	spreadsheetID := os.Getenv("GOOGLESHEETS_SPREADSHEET_ID")
	sheetName := os.Getenv("GOOGLESHEETS_SHEET_NAME")
	sheetIDRaw := os.Getenv("GOOGLESHEETS_SHEET_ID")
	if spreadsheetID == "" || sheetName == "" || sheetIDRaw == "" {
		fmt.Fprintln(os.Stderr, "set GOOGLESHEETS_SPREADSHEET_ID, GOOGLESHEETS_SHEET_NAME, and GOOGLESHEETS_SHEET_ID")
		os.Exit(2)
	}

	sheetID, err := strconv.ParseInt(sheetIDRaw, 10, 64)
	if err != nil {
		fmt.Fprintln(os.Stderr, "GOOGLESHEETS_SHEET_ID must be an integer:", err)
		os.Exit(2)
	}

	client, err := sheets.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	ctx := context.Background()
	frRes, _, err := client.FindReplace(ctx, sheets.FindReplaceParams{
		SpreadsheetID: spreadsheetID,
		SheetName:     sheetName,
		Find:          "pendente",
		Replace:       "Pendente",
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("find/replace concluído: log_id=%s\n", frRes.LogID)

	gridRange, _ := json.Marshal(map[string]any{
		"sheetId":       sheetID,
		"startRowIndex": 1,
	})
	sortRes, _, err := client.SortRange(ctx, sheets.SortRangeParams{
		SpreadsheetID: spreadsheetID,
		Range:         json.RawMessage(gridRange),
		SortSpecs: []json.RawMessage{
			json.RawMessage(`{"dimensionIndex":0,"sortOrder":"ASCENDING"}`),
		},
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("ordenação concluída: log_id=%s\n", sortRes.LogID)
}
