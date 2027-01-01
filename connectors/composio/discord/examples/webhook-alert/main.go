// Command webhook-alert sends a formatted alert through an official Discord
// webhook URL wrapped in discord.Secret.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	discord "github.com/promovaweb/go-sdk/connectors/composio/discord"
)

// main runs the official Discord webhook alert example.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		log.Fatal("defina COMPOSIO_CONFIRM_WRITE=yes para autorizar o disparo do webhook")
	}
	whURL := os.Getenv("DISCORD_WEBHOOK_URL")
	if whURL == "" {
		log.Fatal("defina DISCORD_WEBHOOK_URL com a URL oficial https://discord.com/api/webhooks/...")
	}

	bot, err := discord.NewBotClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	res, err := bot.SendWebhook(context.Background(), discord.SendWebhookRequest{
		WebhookURL: discord.NewSecret(whURL),
		Username:   "Monitor",
		Content:    "Verificação concluída sem falhas.",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Webhook enviado com sucesso: %s\n", res.String())
}
