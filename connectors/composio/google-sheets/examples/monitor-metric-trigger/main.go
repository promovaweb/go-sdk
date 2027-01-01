// Command monitor-metric-trigger computes a column aggregate using a shared
// composio.Client and shows how to pair it with
// GOOGLESHEETS_AGGREGATE_METRIC_CHANGED_TRIGGER.
package main

import (
	"context"
	"fmt"
	"os"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	sheets "github.com/promovaweb/go-sdk/connectors/composio/google-sheets"
)

// main computes a column sum via a shared composio.Client and prints the trigger slug.
func main() {
	spreadsheetID := os.Getenv("GOOGLESHEETS_SPREADSHEET_ID")
	sheetName := os.Getenv("GOOGLESHEETS_SHEET_NAME")
	if spreadsheetID == "" || sheetName == "" {
		fmt.Fprintln(os.Stderr, "set GOOGLESHEETS_SPREADSHEET_ID and GOOGLESHEETS_SHEET_NAME")
		os.Exit(2)
	}

	base, err := composio.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	var opts []sheets.Option
	if ca := os.Getenv("COMPOSIO_GOOGLESHEETS_CONNECTED_ACCOUNT_ID"); ca != "" {
		opts = append(opts, sheets.WithConnectedAccountID(ca))
	}

	client, err := sheets.NewClient(base, opts...)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	hasHeader := true
	res, _, err := client.AggregateColumnData(context.Background(), sheets.AggregateColumnDataParams{
		SpreadsheetID: spreadsheetID,
		SheetName:     sheetName,
		TargetColumn:  "Valor",
		Operation:     "sum",
		HasHeaderRow:  &hasHeader,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("soma atual (log_id=%s): %s\n", res.LogID, string(res.Data))
	fmt.Println("para alertas contínuos, crie o gatilho GOOGLESHEETS_AGGREGATE_METRIC_CHANGED_TRIGGER via base.Triggers")
}
