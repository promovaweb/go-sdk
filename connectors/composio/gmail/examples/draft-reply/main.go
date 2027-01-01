// Command draft-reply fetches a Gmail thread and creates a reply draft ready
// for human review when COMPOSIO_CONFIRM_WRITE=yes.
package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	gmail "github.com/promovaweb/go-sdk/connectors/composio/gmail"
)

// main reads a thread and creates a reply draft when confirmed.
func main() {
	threadID := strings.TrimSpace(os.Getenv("GMAIL_THREAD_ID"))
	recipient := strings.TrimSpace(os.Getenv("GMAIL_RECIPIENT_EMAIL"))
	if threadID == "" || recipient == "" {
		fmt.Fprintln(os.Stderr, "set GMAIL_THREAD_ID and GMAIL_RECIPIENT_EMAIL")
		os.Exit(1)
	}

	cli, err := gmail.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	ctx := context.Background()
	threadRes, _, err := cli.GetThread(ctx, gmail.GetThreadParams{
		ThreadID: threadID,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("fetched thread %s (log_id=%s)\n", threadID, threadRes.LogID)

	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		fmt.Println("dry-run: set COMPOSIO_CONFIRM_WRITE=yes to create the reply draft")
		return
	}

	draft, _, err := cli.ComposeDraft(ctx, gmail.ComposeDraftInput{
		ThreadID: threadID,
		To:       recipient,
		Subject:  "Re: Follow-up",
		Body:     "Thanks for your message. We are reviewing your request and will reply shortly.",
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("created draft id=%s thread=%s (log_id=%s)\n", draft.DraftID, draft.ThreadID, draft.LogID)
}
