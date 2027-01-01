// Command direct-message opens a 1-on-1 DM channel and sends a message as the
// bot. Requires a custom Discord application configured in Composio.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	discord "github.com/promovaweb/go-sdk/connectors/composio/discord"
)

// main runs the direct message example.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		log.Fatal("defina COMPOSIO_CONFIRM_WRITE=yes para autorizar o envio de DM")
	}
	recipientID := os.Getenv("DISCORD_RECIPIENT_ID")
	if recipientID == "" {
		log.Fatal("defina DISCORD_RECIPIENT_ID com o snowflake do usuário")
	}

	bot, err := discord.NewBotClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	res, err := bot.SendDirectMessage(context.Background(), discord.DirectMessageRequest{
		RecipientID: recipientID,
		Content:     "Olá! Esta mensagem foi enviada pelo bot via Composio.",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("DM enviada no canal %s (mensagem %s).\n", res.DMChannelID, res.MessageID)
}
