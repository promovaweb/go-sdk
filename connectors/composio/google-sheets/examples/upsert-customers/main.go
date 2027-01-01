// Command upsert-customers upserts customer rows by email without creating
// duplicate entries using GOOGLESHEETS_UPSERT_ROWS.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	sheets "github.com/promovaweb/go-sdk/connectors/composio/google-sheets"
)

// main upserts customer rows by email when COMPOSIO_CONFIRM_WRITE=yes.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		fmt.Fprintln(os.Stderr, "set COMPOSIO_CONFIRM_WRITE=yes to execute write examples")
		os.Exit(2)
	}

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

	res, _, err := client.UpsertRows(context.Background(), sheets.UpsertRowsParams{
		SpreadsheetID: spreadsheetID,
		SheetName:     sheetName,
		KeyColumn:     "Email",
		Headers: []json.RawMessage{
			json.RawMessage(`"Email"`),
			json.RawMessage(`"Nome"`),
			json.RawMessage(`"Plano"`),
		},
		Rows: []json.RawMessage{
			json.RawMessage(`["ana@example.com","Ana Silva","Pro"]`),
			json.RawMessage(`["bruno@example.com","Bruno Costa","Starter"]`),
		},
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("upsert concluído: log_id=%s\n", res.LogID)
}
