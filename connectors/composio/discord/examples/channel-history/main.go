// Command channel-history reads recent messages from a Discord channel and
// prints them in ascending chronological order.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	discord "github.com/promovaweb/go-sdk/connectors/composio/discord"
)

// main runs the chronological channel history example.
func main() {
	channelID := os.Getenv("DISCORD_CHANNEL_ID")
	if channelID == "" {
		log.Fatal("defina DISCORD_CHANNEL_ID com o snowflake do canal")
	}

	bot, err := discord.NewBotClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	res, err := bot.ReadChannelHistory(context.Background(), discord.ChannelHistoryRequest{
		ChannelID:   channelID,
		PageSize:    50,
		MaxPages:    3,
		MaxMessages: 100,
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, m := range res.Messages {
		fmt.Printf("[%s] %s (%s): %s\n", m.Timestamp, m.AuthorUsername, m.ID, m.Content)
	}
}
