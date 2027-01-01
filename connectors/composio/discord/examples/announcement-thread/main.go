// Command announcement-thread sends a formatted embed announcement to a Discord
// channel and opens a discussion thread attached to that message.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	discord "github.com/promovaweb/go-sdk/connectors/composio/discord"
)

// main runs the announcement and thread creation example.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		log.Fatal("defina COMPOSIO_CONFIRM_WRITE=yes para autorizar o envio no Discord")
	}
	channelID := os.Getenv("DISCORD_CHANNEL_ID")
	if channelID == "" {
		log.Fatal("defina DISCORD_CHANNEL_ID com o snowflake do canal")
	}

	bot, err := discord.NewBotClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	color := 0x5865F2
	msg, err := bot.SendMessage(ctx, discord.SendMessageRequest{
		ChannelID: channelID,
		Content:   "Nova versão publicada!",
		Embeds: []discord.Embed{{
			Title:       "Lançamento 0.1.0",
			Description: "Confira as novidades e envie dúvidas no tópico abaixo.",
			Color:       &color,
		}},
	})
	if err != nil {
		log.Fatal(err)
	}

	th, err := bot.OpenThread(ctx, discord.CreateThreadRequest{
		ChannelID:          channelID,
		MessageID:          msg.ID,
		Name:               "Dúvidas sobre o lançamento",
		AutoArchiveMinutes: 1440,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Mensagem %s publicada e tópico %s criado.\n", msg.ID, th.ID)
}
