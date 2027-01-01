// Command schedule-reminder schedules a reminder message in a Slack channel
// using Client.SchedulePost.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	slack "github.com/promovaweb/go-sdk/connectors/composio/slack"
)

// main runs the schedule-reminder example.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		log.Fatal("defina COMPOSIO_CONFIRM_WRITE=yes para agendar uma mensagem real no Slack")
	}

	channel := strings.TrimSpace(os.Getenv("SLACK_CHANNEL_ID"))
	if channel == "" {
		log.Fatal("defina SLACK_CHANNEL_ID")
	}

	client, err := slack.NewClientFromEnv()
	if err != nil {
		log.Fatalf("erro ao criar cliente Slack: %v", err)
	}

	postAt := time.Now().UTC().Add(24 * time.Hour)
	res, err := client.SchedulePost(context.Background(), slack.SchedulePostRequest{
		Channel:  channel,
		PostAt:   postAt,
		Markdown: "**Lembrete semanal:** revise as pendências antes da reunião de alinhamento.",
	})
	if err != nil {
		log.Fatalf("erro ao agendar mensagem: %v", err)
	}

	fmt.Printf("Mensagem agendada (id=%s, canal=%s, envio=%s, log_id=%s)\n",
		res.ScheduledMessageID, res.Channel, res.PostAt.Format(time.RFC3339), res.LogID)
}
