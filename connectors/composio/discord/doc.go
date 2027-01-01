// Package discord provides typed Go clients for the Composio Discord toolkits
// built on top of [github.com/promovaweb/go-sdk/connectors/composio]:
//
//   - [*BotClient] covers the actions of the "discordbot" toolkit, operating
//     as a Discord Bot installed in a connected server (messages, embeds,
//     replies, threads, DMs, channel history, channels, roles, moderation, and
//     webhooks).
//   - [*UserClient] covers the actions and the [TriggerNewMessage] trigger of
//     the "discord" toolkit, operating via OAuth2 as the authenticated Discord
//     user (user profile, guilds list, external connections, and permissions).
//
// A Composio account, API key, and the respective connected Discord account(s)
// are required.
//
// # Quick Start
//
// Use [NewBotClientFromEnv] or [NewUserClientFromEnv] to build both the base
// Composio connection and the typed Discord client from environment variables,
// or share one [*composio.Client] between [NewBotClient] and [NewUserClient].
//
// # Pinned Toolkit Versions
//
// By default, [*BotClient] pins [DefaultBotVersion] ("20261116_00") and
// [*UserClient] pins [DefaultUserVersion] ("20261116_00"). Override with
// [WithBotVersion]/[WithUserVersion] or COMPOSIO_DISCORDBOT_VERSION /
// COMPOSIO_DISCORD_VERSION.
//
// # Errors and Safety
//
// Upstream Discord API failures returned through Composio are wrapped in
// [*ProviderError] (matching [ErrProviderAPI] and [composio.ErrProviderError]),
// while Composio platform failures remain [*composio.ToolExecutionError]
// (matching [composio.ErrToolExecution]). Message helpers default to safe
// allowed_mentions (no notifications, including user mentions) and destructive
// helpers require explicit confirmation. Write and destructive actions are
// never retried automatically.
package discord
