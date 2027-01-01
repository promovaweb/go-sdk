// Command task-webhook-sync searches Notion pages or retrieves a page by ID.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	notion "github.com/promovaweb/go-sdk/connectors/composio/notion"
)

// main retrieves NOTION_PAGE_ID or searches recent pages by NOTION_SEARCH_QUERY.
func main() {
	client, err := notion.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	pageID := os.Getenv("NOTION_PAGE_ID")
	if pageID != "" {
		res, _, retErr := client.RetrievePage(ctx, notion.RetrievePageParams{PageID: pageID})
		if retErr != nil {
			log.Fatal(retErr)
		}
		fmt.Printf("Retrieved updated page (log_id=%s, bytes=%d)\n", res.LogID, len(res.Data))
		return
	}

	query := os.Getenv("NOTION_SEARCH_QUERY")
	if query == "" {
		query = "Sprint"
	}
	pageSize := int64(5)
	res, _, err := client.Search(ctx, notion.SearchInput{
		Query:         query,
		ObjectType:    "page",
		SortDirection: "descending",
		PageSize:      &pageSize,
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, item := range res.Items {
		fmt.Printf("- %s (%s)\n", item.Title, item.ID)
	}
}
