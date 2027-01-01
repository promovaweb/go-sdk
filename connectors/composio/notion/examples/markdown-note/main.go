// Command markdown-note creates a Notion page from Markdown and reads it back.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	notion "github.com/promovaweb/go-sdk/connectors/composio/notion"
)

// main creates a Markdown page in Notion when COMPOSIO_CONFIRM_WRITE=yes.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		log.Fatal("set COMPOSIO_CONFIRM_WRITE=yes to create a page in Notion")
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
	created, _, err := client.CreateMarkdownPage(ctx, notion.CreateMarkdownPageInput{
		ParentID: parentID,
		Title:    "Weekly Notes",
		Icon:     "📝",
		Markdown: "# Weekly Notes\n\n- Review roadmap\n- Ship v0.1.0\n",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Created page %s (%s)\n", created.PageID, created.URL)

	md, _, err := client.GetPageMarkdown(ctx, notion.GetPageMarkdownParams{
		PageID: created.PageID,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Fetched Markdown (log_id=%s, bytes=%d)\n", md.LogID, len(md.Data))
}
