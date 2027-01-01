// Command export-pdf-report exports a single worksheet tab as a landscape PDF
// fitted to page width using GOOGLESHEETS_EXPORT_SHEET_AS_PDF.
package main

import (
	"context"
	"fmt"
	"os"
	"strconv"

	sheets "github.com/promovaweb/go-sdk/connectors/composio/google-sheets"
)

// main exports the configured worksheet tab as a landscape PDF fitted to width.
func main() {
	spreadsheetID := os.Getenv("GOOGLESHEETS_SPREADSHEET_ID")
	sheetIDRaw := os.Getenv("GOOGLESHEETS_SHEET_ID")
	if spreadsheetID == "" || sheetIDRaw == "" {
		fmt.Fprintln(os.Stderr, "set GOOGLESHEETS_SPREADSHEET_ID and GOOGLESHEETS_SHEET_ID (numeric gid)")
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

	portrait := false
	fitToWidth := true
	showGridlines := false

	res, _, err := client.ExportSheetAsPDF(context.Background(), sheets.ExportSheetAsPDFParams{
		SpreadsheetID: spreadsheetID,
		SheetID:       sheetID,
		Portrait:      &portrait,
		FitToWidth:    &fitToWidth,
		ShowGridlines: &showGridlines,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("PDF exportado: log_id=%s data=%s\n", res.LogID, string(res.Data))
}
