// Command thread-summary reads a full Slack thread in chronological order and
// optionally posts a short summary reply in the same thread.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	slack "github.com/promovaweb/go-sdk/connectors/composio/slack"
)

// main runs the thread-summary example.
func main() {
	channel := strings.TrimSpace(os.Getenv("SLACK_CHANNEL_ID"))
	threadTS := strings.TrimSpace(os.Getenv("SLACK_THREAD_TS"))
	if channel == "" || threadTS == "" {
		log.Fatal("defina SLACK_CHANNEL_ID e SLACK_THREAD_TS")
	}

	client, err := slack.NewClientFromEnv()
	if err != nil {
		log.Fatalf("erro ao criar cliente Slack: %v", err)
	}

	ctx := context.Background()
	thread, err := client.ReadThread(ctx, slack.ReadThreadRequest{
		Channel:  channel,
		ThreadTS: threadTS,
	})
	if err != nil {
		log.Fatalf("erro ao ler thread: %v", err)
	}

	fmt.Printf("Thread %s no canal %s: %d mensagens lidas em %d página(s)\n",
		thread.ThreadTS, thread.Channel, len(thread.Messages), thread.PagesRead)

	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		fmt.Println("Defina COMPOSIO_CONFIRM_WRITE=yes para postar o resumo na thread.")
		return
	}

	summary := fmt.Sprintf("**Resumo da discussão:** %d mensagens analisadas nesta thread.", len(thread.Messages))
	reply, err := client.ReplyThread(ctx, slack.ReplyThreadRequest{
		Channel:  channel,
		ThreadTS: threadTS,
		Markdown: summary,
	})
	if err != nil {
		log.Fatalf("erro ao responder thread: %v", err)
	}
	fmt.Printf("Resumo publicado na thread (ts=%s, log_id=%s)\n", reply.TS, reply.LogID)
}
