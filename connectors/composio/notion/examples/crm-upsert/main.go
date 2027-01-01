// Command crm-upsert upserts a lead row into a Notion database without duplicates.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	notion "github.com/promovaweb/go-sdk/connectors/composio/notion"
)

// main upserts a sample lead row when COMPOSIO_CONFIRM_WRITE=yes.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		log.Fatal("set COMPOSIO_CONFIRM_WRITE=yes to upsert rows in Notion")
	}
	databaseID := os.Getenv("NOTION_DATABASE_ID")
	if databaseID == "" {
		log.Fatal("set NOTION_DATABASE_ID with the CRM database UUID")
	}

	client, err := notion.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	item := json.RawMessage(`{"match":{"property":"Name","title":{"equals":"Acme Corp"}},"properties":[{"name":"Name","type":"title","value":"Acme Corp"},{"name":"Stage","type":"select","value":"Qualified"}]}`)
	res, _, err := client.UpsertRows(context.Background(), notion.UpsertRowsParams{
		DatabaseID: databaseID,
		Items:      []json.RawMessage{item},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Upsert completed (log_id=%s)\n", res.LogID)
}
