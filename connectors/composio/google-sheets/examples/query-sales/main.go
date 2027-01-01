// Command query-sales runs a read-only SQL SELECT query directly against a
// Google Sheets tab using GOOGLESHEETS_QUERY_TABLE.
package main

import (
	"context"
	"fmt"
	"os"

	sheets "github.com/promovaweb/go-sdk/connectors/composio/google-sheets"
)

// main executes a read-only SQL SELECT query against the configured worksheet.
func main() {
	spreadsheetID := os.Getenv("GOOGLESHEETS_SPREADSHEET_ID")
	sheetName := os.Getenv("GOOGLESHEETS_SHEET_NAME")
	if spreadsheetID == "" || sheetName == "" {
		fmt.Fprintln(os.Stderr, "set GOOGLESHEETS_SPREADSHEET_ID and GOOGLESHEETS_SHEET_NAME")
		os.Exit(2)
	}

	client, err := sheets.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	sql := fmt.Sprintf(`SELECT * FROM "%s" ORDER BY 1 DESC LIMIT 10`, sheetName)
	res, _, err := client.QueryTable(context.Background(), sheets.QueryTableParams{
		SpreadsheetID: spreadsheetID,
		SQL:           sql,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("log_id=%s data=%s\n", res.LogID, string(res.Data))
}
