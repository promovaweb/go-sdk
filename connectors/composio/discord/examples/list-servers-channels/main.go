// Command list-servers-channels lists the authenticated user's Discord guilds
// via UserClient and the channels of the bot's connected guild via BotClient.
package main

import (
	"context"
	"fmt"
	"log"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	discord "github.com/promovaweb/go-sdk/connectors/composio/discord"
)

// main runs the guilds and channels listing example.
func main() {
	base, err := composio.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	user, err := discord.NewUserClient(base)
	if err != nil {
		log.Fatal(err)
	}
	guilds, err := user.ListGuilds(ctx, discord.ListGuildsRequest{WithCounts: true, MaxPages: 3})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Servidores do usuário (%d):\n", len(guilds.Guilds))
	for _, g := range guilds.Guilds {
		fmt.Printf("- %s (%s)\n", g.Name, g.ID)
	}

	bot, err := discord.NewBotClient(base)
	if err != nil {
		log.Fatal(err)
	}
	chRes, err := bot.ListChannels(ctx, discord.ListChannelsRequest{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("\nCanais do servidor do bot %s (%d):\n", chRes.GuildID, len(chRes.Channels))
	for _, ch := range chRes.Channels {
		fmt.Printf("- #%s (%s)\n", ch.Name, ch.ID)
	}
}
