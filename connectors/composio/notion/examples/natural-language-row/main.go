// Command natural-language-row inserts a Notion database row from natural language.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	notion "github.com/promovaweb/go-sdk/connectors/composio/notion"
)

// main inserts a row from a plain-text prompt when COMPOSIO_CONFIRM_WRITE=yes.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		log.Fatal("set COMPOSIO_CONFIRM_WRITE=yes to insert a row in Notion")
	}
	databaseID := os.Getenv("NOTION_DATABASE_ID")
	if databaseID == "" {
		log.Fatal("set NOTION_DATABASE_ID with the destination database UUID")
	}

	client, err := notion.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	res, _, err := client.InsertRowFromNL(context.Background(), notion.InsertRowFromNLParams{
		DatabaseID: databaseID,
		NlQuery:    "Add task: Prepare release notes, priority High, status In Progress",
		Icon:       "🚀",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Row created from natural language (log_id=%s)\n", res.LogID)
}
