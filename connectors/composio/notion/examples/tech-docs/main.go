// Command tech-docs creates a technical Notion page with code and table blocks.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	notion "github.com/promovaweb/go-sdk/connectors/composio/notion"
)

// main creates a technical documentation page when COMPOSIO_CONFIRM_WRITE=yes.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		log.Fatal("set COMPOSIO_CONFIRM_WRITE=yes to create technical docs in Notion")
	}
	parentID := os.Getenv("NOTION_PARENT_PAGE_ID")
	if parentID == "" {
		log.Fatal("set NOTION_PARENT_PAGE_ID with the destination parent page UUID")
	}

	client, err := notion.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	page, _, err := client.CreateMarkdownPage(ctx, notion.CreateMarkdownPageInput{
		ParentID: parentID,
		Title:    "API Reference",
		Icon:     "📘",
		Markdown: "# API Reference\n\nOverview of endpoints and status codes.\n",
	})
	if err != nil {
		log.Fatal(err)
	}

	codeBlock := json.RawMessage(`{"type":"code","language":"go","rich_text":[{"type":"text","text":{"content":"client, err := notion.NewClientFromEnv()"}}]}`)
	if _, _, codeErr := client.AppendCodeBlocks(ctx, notion.AppendCodeBlocksParams{
		BlockID:  page.PageID,
		Children: []json.RawMessage{codeBlock},
	}); codeErr != nil {
		log.Fatal(codeErr)
	}

	table := json.RawMessage(`{"table_width":2,"has_column_header":true,"rows":[["Code","Meaning"],["200","OK"],["429","Rate Limited"]]}`)
	res, _, err := client.AppendTableBlocks(ctx, notion.AppendTableBlocksParams{
		BlockID: page.PageID,
		Tables:  []json.RawMessage{table},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Technical page %s populated (log_id=%s)\n", page.PageID, res.LogID)
}
