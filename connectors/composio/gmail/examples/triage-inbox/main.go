// Command triage-inbox searches unread emails from the last 7 days and
// optionally applies a Gmail label in batch when COMPOSIO_CONFIRM_WRITE=yes.
package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	gmail "github.com/promovaweb/go-sdk/connectors/composio/gmail"
)

// main searches unread messages and optionally labels them in batch.
func main() {
	cli, err := gmail.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	ctx := context.Background()
	res, _, err := cli.SearchMessages(ctx, gmail.SearchMessagesInput{
		Query:      "is:unread newer_than:7d",
		MaxResults: 20,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("found %d unread messages (log_id=%s)\n", len(res.Messages), res.LogID)
	ids := make([]string, 0, len(res.Messages))
	for _, m := range res.Messages {
		if m.ID != "" {
			ids = append(ids, m.ID)
		}
		fmt.Printf("- id=%s thread=%s\n", m.ID, m.ThreadID)
	}

	labelID := strings.TrimSpace(os.Getenv("GMAIL_LABEL_ID"))
	if len(ids) == 0 || labelID == "" {
		return
	}
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		fmt.Println("dry-run: set COMPOSIO_CONFIRM_WRITE=yes to apply label in batch")
		return
	}

	modRes, _, err := cli.BatchModifyMessages(ctx, gmail.BatchModifyMessagesParams{
		MessageIDs:  ids,
		AddLabelIDs: []string{labelID},
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("labeled %d messages (log_id=%s)\n", len(ids), modRes.LogID)
}
