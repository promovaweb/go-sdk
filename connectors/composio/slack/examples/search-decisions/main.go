// Command search-decisions searches Slack messages by keyword and prints the
// official Slack permalinks returned for each match.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	slack "github.com/promovaweb/go-sdk/connectors/composio/slack"
)

// main runs the search-decisions example.
func main() {
	query := os.Getenv("SLACK_SEARCH_QUERY")
	if strings.TrimSpace(query) == "" {
		query = "decisão"
	}

	client, err := slack.NewClientFromEnv()
	if err != nil {
		log.Fatalf("erro ao criar cliente Slack: %v", err)
	}

	res, err := client.FindMessages(context.Background(), slack.FindMessagesRequest{
		Query:    query,
		Sort:     "timestamp",
		SortDir:  "desc",
		Count:    20,
		MaxPages: 2,
	})
	if err != nil {
		log.Fatalf("erro na busca: %v", err)
	}

	fmt.Printf("Encontradas %d mensagem(ns) em %d página(s):\n", len(res.Matches), res.PagesRead)
	for i, m := range res.Matches {
		fmt.Printf("%d. [%s] %s — %s\n", i+1, m.ChannelID, m.TS, m.Permalink)
	}
}
