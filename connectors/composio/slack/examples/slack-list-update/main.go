// Command slack-list-update lists items in a Slack List and optionally creates
// a new item when COMPOSIO_CONFIRM_WRITE=yes is set.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	slack "github.com/promovaweb/go-sdk/connectors/composio/slack"
)

// main runs the slack-list-update example.
func main() {
	listID := strings.TrimSpace(os.Getenv("SLACK_LIST_ID"))
	if listID == "" {
		log.Fatal("defina SLACK_LIST_ID")
	}

	client, err := slack.NewClientFromEnv()
	if err != nil {
		log.Fatalf("erro ao criar cliente Slack: %v", err)
	}

	ctx := context.Background()
	listed, _, err := client.ListSlackListItems(ctx, slack.ListSlackListItemsParams{
		ListID: listID,
	})
	if err != nil {
		log.Fatalf("erro ao listar itens da Slack List: %v", err)
	}
	fmt.Printf("Itens consultados (log_id=%s, bytes=%d)\n", listed.LogID, len(listed.Data))

	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		fmt.Println("Defina COMPOSIO_CONFIRM_WRITE=yes para criar um novo item na lista.")
		return
	}

	colID := strings.TrimSpace(os.Getenv("SLACK_LIST_COLUMN_ID"))
	if colID == "" {
		log.Fatal("defina SLACK_LIST_COLUMN_ID para criar o item")
	}

	cell, _ := json.Marshal(map[string]any{
		"column_id": colID,
		"rich_text": []map[string]any{
			{
				"type": "rich_text",
				"elements": []map[string]any{
					{
						"type":     "rich_text_section",
						"elements": []map[string]any{{"type": "text", "text": "Revisar entrega da semana"}},
					},
				},
			},
		},
	})

	created, _, err := client.CreateSlackListItem(ctx, slack.CreateSlackListItemParams{
		ListID:        listID,
		InitialFields: []json.RawMessage{cell},
	})
	if err != nil {
		log.Fatalf("erro ao criar item na Slack List: %v", err)
	}
	fmt.Printf("Item criado na Slack List (log_id=%s)\n", created.LogID)
}
