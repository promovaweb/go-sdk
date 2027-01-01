// Command table-report inserts and populates a summary table in a Google
// Document using CreateAndPopulateTable and appends a closing note.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	docs "github.com/promovaweb/go-sdk/connectors/composio/google-docs"
)

// main inserts a populated table and appends a closing note to a document.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		log.Fatal("set COMPOSIO_CONFIRM_WRITE=yes to confirm inserting a table in Google Docs")
	}

	docID := strings.TrimSpace(os.Getenv("GOOGLEDOCS_DOCUMENT_ID"))
	if docID == "" {
		log.Fatal("set GOOGLEDOCS_DOCUMENT_ID with the target document ID")
	}

	cli, err := docs.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	insertEnd := true
	res, _, err := cli.CreateAndPopulateTable(context.Background(), docs.CreateAndPopulateTableParams{
		DocumentID:           docID,
		Rows:                 3,
		Columns:              3,
		InsertAtEndOfSegment: &insertEnd,
		CellData: [][]any{
			{"Mês", "Leads", "Taxa"},
			{"Janeiro", "120", "14%"},
			{"Fevereiro", "145", "16%"},
		},
	})
	if err != nil {
		log.Fatalf("create and populate table: %v", err)
	}

	appendRes, _, err := cli.AppendText(context.Background(), docs.AppendTextInput{
		DocumentID: docID,
		Text:       "\nTabela atualizada automaticamente.\n",
	})
	if err != nil {
		log.Fatalf("append text: %v", err)
	}

	fmt.Printf("Tabela inserida (LogID=%s) e nota adicionada (LogID=%s).\n", res.LogID, appendRes.LogID)
}
