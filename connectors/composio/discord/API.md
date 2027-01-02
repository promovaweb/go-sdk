# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/discord`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 6 pacote(s), 239 tipo(s), 11 função(ões), 247 método(s), 219 constante(s), 8 variável(is)

## Pacote `discord`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/discord"
```

Package discord provides typed Go clients for the Composio Discord toolkits
built on top of [github.com/promovaweb/go-sdk/connectors/composio]:

  - [*BotClient] covers the actions of the "discordbot" toolkit, operating
    as a Discord Bot installed in a connected server (messages, embeds,
    replies, threads, DMs, channel history, channels, roles, moderation, and
    webhooks).
  - [*UserClient] covers the actions and the [TriggerNewMessage] trigger of
    the "discord" toolkit, operating via OAuth2 as the authenticated Discord
    user (user profile, guilds list, external connections, and permissions).

A Composio account, API key, and the respective connected Discord account(s)
are required.

# Quick Start

Use [NewBotClientFromEnv] or [NewUserClientFromEnv] to build both the base
Composio connection and the typed Discord client from environment variables,
or share one [*composio.Client] between [NewBotClient] and [NewUserClient].

# Pinned Toolkit Versions

By default, [*BotClient] pins [DefaultBotVersion] ("20261116_00") and
[*UserClient] pins [DefaultUserVersion] ("20261116_00"). Override with
[WithBotVersion]/[WithUserVersion] or COMPOSIO_DISCORDBOT_VERSION /
COMPOSIO_DISCORD_VERSION.

# Errors and Safety

Upstream Discord API failures returned through Composio are wrapped in
[*ProviderError] (matching [ErrProviderAPI] and [composio.ErrProviderError]),
while Composio platform failures remain [*composio.ToolExecutionError]
(matching [composio.ErrToolExecution]). Message helpers default to safe
allowed_mentions (no notifications, including user mentions) and destructive
helpers require explicit confirmation. Write and destructive actions are
never retried automatically.

### Constantes

- `DefaultBotVersion` = `"20261116_00"`: DefaultBotVersion is the pinned Composio Discord Bot ("discordbot") toolkit
- `DefaultUserVersion` = `"20261116_00"`: DefaultUserVersion is the pinned Composio Discord user OAuth2 ("discord")
- `MaxAllowedMentionIDs` = `100`: MaxAllowedMentionIDs is the maximum IDs in allowed_mentions.users or roles.
- `MaxBulkBanUsers` = `200`: MaxBulkBanUsers is the maximum users in a single bulk ban call.
- `MaxBulkDeleteMessages` = `100`: MaxBulkDeleteMessages is the maximum message IDs in bulk delete.
- `MaxContentLength` = `2000`: MaxContentLength is the maximum Unicode code points in message content.
- `MaxDeleteMessageSeconds` = `604800`: MaxDeleteMessageSeconds is the maximum message history window (7 days) on ban.
- `MaxEmbedAuthorNameLength` = `256`: MaxEmbedAuthorNameLength is the maximum Unicode code points in an embed author name.
- `MaxEmbedDescriptionLength` = `4096`: MaxEmbedDescriptionLength is the maximum Unicode code points in an embed description.
- `MaxEmbedFieldNameLength` = `256`: MaxEmbedFieldNameLength is the maximum Unicode code points in an embed field name.
- `MaxEmbedFieldValueLength` = `1024`: MaxEmbedFieldValueLength is the maximum Unicode code points in an embed field value.
- `MaxEmbedFields` = `25`: MaxEmbedFields is the maximum number of fields in a single embed.
- `MaxEmbedFooterTextLength` = `2048`: MaxEmbedFooterTextLength is the maximum Unicode code points in an embed footer text.
- `MaxEmbedTitleLength` = `256`: MaxEmbedTitleLength is the maximum Unicode code points in an embed title.
- `MaxEmbedTotalLength` = `6000`: MaxEmbedTotalLength is the maximum combined Unicode code points across all embeds in a message.
- `MaxEmbeds` = `10`: MaxEmbeds is the maximum number of embeds per message.
- `MaxSlowmodeSeconds` = `21600`: MaxSlowmodeSeconds is the maximum rate_limit_per_user value (6 hours).
- `MaxThreadNameLength` = `100`: MaxThreadNameLength is the maximum Unicode code points in a thread name.
- `MaxWebhookUsernameLength` = `80`: MaxWebhookUsernameLength is the maximum Unicode code points in a webhook username.
- `MinBulkDeleteMessages` = `2`: MinBulkDeleteMessages is the minimum message IDs in bulk delete.
- `SlugAddGroupDMUser` = `"DISCORDBOT_ADD_GROUP_DM_USER"`: SlugAddGroupDMUser is the Composio tool slug for Add recipient to group channel.
- `SlugAddGuildMember` = `"DISCORDBOT_ADD_GUILD_MEMBER"`: SlugAddGuildMember is the Composio tool slug for Add guild member.
- `SlugAddGuildMemberRole` = `"DISCORDBOT_ADD_GUILD_MEMBER_ROLE"`: SlugAddGuildMemberRole is the Composio tool slug for Assign role to guild member.
- `SlugAddMyMessageReaction` = `"DISCORDBOT_ADD_MY_MESSAGE_REACTION"`: SlugAddMyMessageReaction is the Composio tool slug for Add Reaction To Message.
- `SlugAddThreadMember` = `"DISCORDBOT_ADD_THREAD_MEMBER"`: SlugAddThreadMember is the Composio tool slug for Add thread member.
- `SlugBanUserFromGuild` = `"DISCORDBOT_BAN_USER_FROM_GUILD"`: SlugBanUserFromGuild is the Composio tool slug for Ban user from guild.
- `SlugBulkBanUsersFromGuild` = `"DISCORDBOT_BULK_BAN_USERS_FROM_GUILD"`: SlugBulkBanUsersFromGuild is the Composio tool slug for Bulk ban users from guild.
- `SlugBulkDeleteMessages` = `"DISCORDBOT_BULK_DELETE_MESSAGES"`: SlugBulkDeleteMessages is the Composio tool slug for Bulk Delete Messages.
- `SlugCreateApplicationCommand` = `"DISCORDBOT_CREATE_APPLICATION_COMMAND"`: SlugCreateApplicationCommand is the Composio tool slug for Create global application command.
- `SlugCreateAutoModerationRule` = `"DISCORDBOT_CREATE_AUTO_MODERATION_RULE"`: SlugCreateAutoModerationRule is the Composio tool slug for Create auto moderation rule.
- `SlugCreateChannelInvite` = `"DISCORDBOT_CREATE_CHANNEL_INVITE"`: SlugCreateChannelInvite is the Composio tool slug for Create channel invite.
- `SlugCreateDM` = `"DISCORDBOT_CREATE_DM"`: SlugCreateDM is the Composio tool slug for Initiate user channel with recipient.
- `SlugCreateGuild` = `"DISCORDBOT_CREATE_GUILD"`: SlugCreateGuild is the Composio tool slug for Create new guild.
- `SlugCreateGuildApplicationCommand` = `"DISCORDBOT_CREATE_GUILD_APPLICATION_COMMAND"`: SlugCreateGuildApplicationCommand is the Composio tool slug for Create guild application command.
- `SlugCreateGuildChannel` = `"DISCORDBOT_CREATE_GUILD_CHANNEL"`: SlugCreateGuildChannel is the Composio tool slug for Create guild channel.
- `SlugCreateGuildEmoji` = `"DISCORDBOT_CREATE_GUILD_EMOJI"`: SlugCreateGuildEmoji is the Composio tool slug for Create guild emoji.
- `SlugCreateGuildFromTemplate` = `"DISCORDBOT_CREATE_GUILD_FROM_TEMPLATE"`: SlugCreateGuildFromTemplate is the Composio tool slug for Create guild from template.
- `SlugCreateGuildRole` = `"DISCORDBOT_CREATE_GUILD_ROLE"`: SlugCreateGuildRole is the Composio tool slug for Create role with guild id.
- `SlugCreateGuildScheduledEvent` = `"DISCORDBOT_CREATE_GUILD_SCHEDULED_EVENT"`: SlugCreateGuildScheduledEvent is the Composio tool slug for Create guild scheduled event.
- `SlugCreateGuildSticker` = `"DISCORDBOT_CREATE_GUILD_STICKER"`: SlugCreateGuildSticker is the Composio tool slug for Create guild sticker.
- `SlugCreateGuildTemplate` = `"DISCORDBOT_CREATE_GUILD_TEMPLATE"`: SlugCreateGuildTemplate is the Composio tool slug for Create guild template.
- `SlugCreateInteractionResponse` = `"DISCORDBOT_CREATE_INTERACTION_RESPONSE"`: SlugCreateInteractionResponse is the Composio tool slug for Post interaction callback.
- `SlugCreateMessage` = `"DISCORDBOT_CREATE_MESSAGE"`: SlugCreateMessage is the Composio tool slug for Send Message To Channel.
- `SlugCreateStageInstance` = `"DISCORDBOT_CREATE_STAGE_INSTANCE"`: SlugCreateStageInstance is the Composio tool slug for Create stage instance.
- `SlugCreateThread` = `"DISCORDBOT_CREATE_THREAD"`: SlugCreateThread is the Composio tool slug for Create new thread in channel.
- `SlugCreateThreadFromMessage` = `"DISCORDBOT_CREATE_THREAD_FROM_MESSAGE"`: SlugCreateThreadFromMessage is the Composio tool slug for Create thread from message.
- `SlugCreateWebhook` = `"DISCORDBOT_CREATE_WEBHOOK"`: SlugCreateWebhook is the Composio tool slug for Create channel webhook.
- `SlugCrosspostMessage` = `"DISCORDBOT_CROSSPOST_MESSAGE"`: SlugCrosspostMessage is the Composio tool slug for Crosspost Message.
- `SlugDeleteAllMessageReactions` = `"DISCORDBOT_DELETE_ALL_MESSAGE_REACTIONS"`: SlugDeleteAllMessageReactions is the Composio tool slug for Delete All Reactions.
- `SlugDeleteAllMessageReactionsByEmoji` = `"DISCORDBOT_DELETE_ALL_MESSAGE_REACTIONS_BY_EMOJI"`: SlugDeleteAllMessageReactionsByEmoji is the Composio tool slug for Delete All Reactions By Emoji.
- `SlugDeleteApplicationCommand` = `"DISCORDBOT_DELETE_APPLICATION_COMMAND"`: SlugDeleteApplicationCommand is the Composio tool slug for Delete global application command.
- `SlugDeleteAutoModerationRule` = `"DISCORDBOT_DELETE_AUTO_MODERATION_RULE"`: SlugDeleteAutoModerationRule is the Composio tool slug for Delete auto moderation rule.
- `SlugDeleteChannel` = `"DISCORDBOT_DELETE_CHANNEL"`: SlugDeleteChannel is the Composio tool slug for Delete channel by id.
- `SlugDeleteChannelPermissionOverwrite` = `"DISCORDBOT_DELETE_CHANNEL_PERMISSION_OVERWRITE"`: SlugDeleteChannelPermissionOverwrite is the Composio tool slug for Delete channel permission override.
- `SlugDeleteGroupDMUser` = `"DISCORDBOT_DELETE_GROUP_DM_USER"`: SlugDeleteGroupDMUser is the Composio tool slug for Remove user from group DM.
- `SlugDeleteGuild` = `"DISCORDBOT_DELETE_GUILD"`: SlugDeleteGuild is the Composio tool slug for Delete guild by id.
- `SlugDeleteGuildApplicationCommand` = `"DISCORDBOT_DELETE_GUILD_APPLICATION_COMMAND"`: SlugDeleteGuildApplicationCommand is the Composio tool slug for Delete guild application command.
- `SlugDeleteGuildEmoji` = `"DISCORDBOT_DELETE_GUILD_EMOJI"`: SlugDeleteGuildEmoji is the Composio tool slug for Delete guild emoji by id.
- `SlugDeleteGuildIntegration` = `"DISCORDBOT_DELETE_GUILD_INTEGRATION"`: SlugDeleteGuildIntegration is the Composio tool slug for Delete guild integration.
- `SlugDeleteGuildMember` = `"DISCORDBOT_DELETE_GUILD_MEMBER"`: SlugDeleteGuildMember is the Composio tool slug for Delete guild member by id.
- `SlugDeleteGuildMemberRole` = `"DISCORDBOT_DELETE_GUILD_MEMBER_ROLE"`: SlugDeleteGuildMemberRole is the Composio tool slug for Delete guild member role.
- `SlugDeleteGuildRole` = `"DISCORDBOT_DELETE_GUILD_ROLE"`: SlugDeleteGuildRole is the Composio tool slug for Delete role from guild.
- `SlugDeleteGuildScheduledEvent` = `"DISCORDBOT_DELETE_GUILD_SCHEDULED_EVENT"`: SlugDeleteGuildScheduledEvent is the Composio tool slug for Delete guild scheduled event.
- `SlugDeleteGuildSticker` = `"DISCORDBOT_DELETE_GUILD_STICKER"`: SlugDeleteGuildSticker is the Composio tool slug for Delete guild sticker.
- `SlugDeleteGuildTemplate` = `"DISCORDBOT_DELETE_GUILD_TEMPLATE"`: SlugDeleteGuildTemplate is the Composio tool slug for Delete guild template by code.
- `SlugDeleteMessage` = `"DISCORDBOT_DELETE_MESSAGE"`: SlugDeleteMessage is the Composio tool slug for Delete Message.
- `SlugDeleteMyMessageReaction` = `"DISCORDBOT_DELETE_MY_MESSAGE_REACTION"`: SlugDeleteMyMessageReaction is the Composio tool slug for Remove My Reaction.
- `SlugDeleteOriginalWebhookMessage` = `"DISCORDBOT_DELETE_ORIGINAL_WEBHOOK_MESSAGE"`: SlugDeleteOriginalWebhookMessage is the Composio tool slug for Delete original webhook message.
- `SlugDeleteStageInstance` = `"DISCORDBOT_DELETE_STAGE_INSTANCE"`: SlugDeleteStageInstance is the Composio tool slug for Delete stage instance.
- `SlugDeleteThreadMember` = `"DISCORDBOT_DELETE_THREAD_MEMBER"`: SlugDeleteThreadMember is the Composio tool slug for Remove thread member.
- `SlugDeleteUserMessageReaction` = `"DISCORDBOT_DELETE_USER_MESSAGE_REACTION"`: SlugDeleteUserMessageReaction is the Composio tool slug for Remove User Reaction.
- `SlugDeleteWebhook` = `"DISCORDBOT_DELETE_WEBHOOK"`: SlugDeleteWebhook is the Composio tool slug for Delete webhook by id.
- `SlugDeleteWebhookByToken` = `"DISCORDBOT_DELETE_WEBHOOK_BY_TOKEN"`: SlugDeleteWebhookByToken is the Composio tool slug for Delete webhook by token.
- `SlugDeleteWebhookMessage` = `"DISCORDBOT_DELETE_WEBHOOK_MESSAGE"`: SlugDeleteWebhookMessage is the Composio tool slug for Delete webhook message.
- `SlugExecuteGitHubCompatibleWebhook` = `"DISCORDBOT_EXECUTE_GITHUB_COMPATIBLE_WEBHOOK"`: SlugExecuteGitHubCompatibleWebhook is the Composio tool slug for Execute GitHub-compatible webhook.
- `SlugExecuteSlackCompatibleWebhook` = `"DISCORDBOT_EXECUTE_SLACK_COMPATIBLE_WEBHOOK"`: SlugExecuteSlackCompatibleWebhook is the Composio tool slug for Execute Slack-compatible webhook.
- `SlugExecuteWebhook` = `"DISCORDBOT_EXECUTE_WEBHOOK"`: SlugExecuteWebhook is the Composio tool slug for Execute webhook.
- `SlugFollowChannel` = `"DISCORDBOT_FOLLOW_CHANNEL"`: SlugFollowChannel is the Composio tool slug for Add follower to channel via webhook.
- `SlugGetActiveGuildThreads` = `"DISCORDBOT_GET_ACTIVE_GUILD_THREADS"`: SlugGetActiveGuildThreads is the Composio tool slug for List active threads in guild.
- `SlugGetApplication` = `"DISCORDBOT_GET_APPLICATION"`: SlugGetApplication is the Composio tool slug for Get application details.
- `SlugGetApplicationCommand` = `"DISCORDBOT_GET_APPLICATION_COMMAND"`: SlugGetApplicationCommand is the Composio tool slug for Get global application command.
- `SlugGetApplicationRoleConnectionsMetadata` = `"DISCORDBOT_GET_APPLICATION_ROLE_CONNECTIONS_METADATA"`: SlugGetApplicationRoleConnectionsMetadata is the Composio tool slug for Get application role connections metadata.
- `SlugGetApplicationUserRoleConnection` = `"DISCORDBOT_GET_APPLICATION_USER_ROLE_CONNECTION"`: SlugGetApplicationUserRoleConnection is the Composio tool slug for Get user role connection.
- `SlugGetAutoModerationRule` = `"DISCORDBOT_GET_AUTO_MODERATION_RULE"`: SlugGetAutoModerationRule is the Composio tool slug for Get auto moderation rule.
- `SlugGetBotGateway` = `"DISCORDBOT_GET_BOT_GATEWAY"`: SlugGetBotGateway is the Composio tool slug for Get bot gateway.
- `SlugGetChannel` = `"DISCORDBOT_GET_CHANNEL"`: SlugGetChannel is the Composio tool slug for Retrieve channel details.
- `SlugGetConnectedGuild` = `"DISCORDBOT_GET_CONNECTED_GUILD"`: SlugGetConnectedGuild is the Composio tool slug for Get connected guild.
- `SlugGetGateway` = `"DISCORDBOT_GET_GATEWAY"`: SlugGetGateway is the Composio tool slug for Get gateway URL.
- `SlugGetGuild` = `"DISCORDBOT_GET_GUILD"`: SlugGetGuild is the Composio tool slug for Retrieve guild details.
- `SlugGetGuildApplicationCommand` = `"DISCORDBOT_GET_GUILD_APPLICATION_COMMAND"`: SlugGetGuildApplicationCommand is the Composio tool slug for Get guild application command.
- `SlugGetGuildApplicationCommandPermissions` = `"DISCORDBOT_GET_GUILD_APPLICATION_COMMAND_PERMISSIONS"`: SlugGetGuildApplicationCommandPermissions is the Composio tool slug for Get guild command permissions.
- `SlugGetGuildBan` = `"DISCORDBOT_GET_GUILD_BAN"`: SlugGetGuildBan is the Composio tool slug for Get guild ban.
- `SlugGetGuildEmoji` = `"DISCORDBOT_GET_GUILD_EMOJI"`: SlugGetGuildEmoji is the Composio tool slug for Fetch emoji by guild and id.
- `SlugGetGuildMember` = `"DISCORDBOT_GET_GUILD_MEMBER"`: SlugGetGuildMember is the Composio tool slug for Retrieve guild member by user id.
- `SlugGetGuildPreview` = `"DISCORDBOT_GET_GUILD_PREVIEW"`: SlugGetGuildPreview is the Composio tool slug for Preview guild by id.
- `SlugGetGuildScheduledEvent` = `"DISCORDBOT_GET_GUILD_SCHEDULED_EVENT"`: SlugGetGuildScheduledEvent is the Composio tool slug for Get guild scheduled event.
- `SlugGetGuildSticker` = `"DISCORDBOT_GET_GUILD_STICKER"`: SlugGetGuildSticker is the Composio tool slug for Retrieve sticker from guild.
- `SlugGetGuildTemplate` = `"DISCORDBOT_GET_GUILD_TEMPLATE"`: SlugGetGuildTemplate is the Composio tool slug for Retrieve guild template with code.
- `SlugGetGuildVanityURL` = `"DISCORDBOT_GET_GUILD_VANITY_URL"`: SlugGetGuildVanityURL is the Composio tool slug for Retrieve guild vanity url.
- `SlugGetGuildWebhooks` = `"DISCORDBOT_GET_GUILD_WEBHOOKS"`: SlugGetGuildWebhooks is the Composio tool slug for Retrieve guild webhooks.
- `SlugGetGuildWelcomeScreen` = `"DISCORDBOT_GET_GUILD_WELCOME_SCREEN"`: SlugGetGuildWelcomeScreen is the Composio tool slug for Retrieve guild welcome screen.
- `SlugGetGuildWidget` = `"DISCORDBOT_GET_GUILD_WIDGET"`: SlugGetGuildWidget is the Composio tool slug for Retrieve guild widget json.
- `SlugGetGuildWidgetPNG` = `"DISCORDBOT_GET_GUILD_WIDGET_PNG"`: SlugGetGuildWidgetPNG is the Composio tool slug for Get Guild Widget PNG.
- `SlugGetGuildWidgetSettings` = `"DISCORDBOT_GET_GUILD_WIDGET_SETTINGS"`: SlugGetGuildWidgetSettings is the Composio tool slug for Retrieve guild widget settings.
- `SlugGetGuildsOnboarding` = `"DISCORDBOT_GET_GUILDS_ONBOARDING"`: SlugGetGuildsOnboarding is the Composio tool slug for Get guild onboarding.
- `SlugGetMessage` = `"DISCORDBOT_GET_MESSAGE"`: SlugGetMessage is the Composio tool slug for Get Message.
- `SlugGetMyApplication` = `"DISCORDBOT_GET_MY_APPLICATION"`: SlugGetMyApplication is the Composio tool slug for Get my application.
- `SlugGetMyOAuth2Application` = `"DISCORDBOT_GET_MY_OAUTH2_APPLICATION"`: SlugGetMyOAuth2Application is the Composio tool slug for Get my OAuth2 application.
- `SlugGetOriginalWebhookMessage` = `"DISCORDBOT_GET_ORIGINAL_WEBHOOK_MESSAGE"`: SlugGetOriginalWebhookMessage is the Composio tool slug for Retrieve original webhook message.
- `SlugGetPublicKeys` = `"DISCORDBOT_GET_PUBLIC_KEYS"`: SlugGetPublicKeys is the Composio tool slug for Get OAuth2 public keys.
- `SlugGetStageInstance` = `"DISCORDBOT_GET_STAGE_INSTANCE"`: SlugGetStageInstance is the Composio tool slug for Get stage instance.
- `SlugGetSticker` = `"DISCORDBOT_GET_STICKER"`: SlugGetSticker is the Composio tool slug for Get sticker.
- `SlugGetThreadMember` = `"DISCORDBOT_GET_THREAD_MEMBER"`: SlugGetThreadMember is the Composio tool slug for Retrieve thread member by id.
- `SlugGetUser` = `"DISCORDBOT_GET_USER"`: SlugGetUser is the Composio tool slug for Get user.
- `SlugGetWebhook` = `"DISCORDBOT_GET_WEBHOOK"`: SlugGetWebhook is the Composio tool slug for Retrieve webhook by id.
- `SlugGetWebhookByToken` = `"DISCORDBOT_GET_WEBHOOK_BY_TOKEN"`: SlugGetWebhookByToken is the Composio tool slug for Retrieve webhook by token.
- `SlugGetWebhookMessage` = `"DISCORDBOT_GET_WEBHOOK_MESSAGE"`: SlugGetWebhookMessage is the Composio tool slug for Retrieve webhook message.
- `SlugInviteResolve` = `"DISCORDBOT_INVITE_RESOLVE"`: SlugInviteResolve is the Composio tool slug for Resolve invite by code.
- `SlugInviteRevoke` = `"DISCORDBOT_INVITE_REVOKE"`: SlugInviteRevoke is the Composio tool slug for Revoke invite by code.
- `SlugJoinThread` = `"DISCORDBOT_JOIN_THREAD"`: SlugJoinThread is the Composio tool slug for Join thread.
- `SlugLeaveGuild` = `"DISCORDBOT_LEAVE_GUILD"`: SlugLeaveGuild is the Composio tool slug for Leave Guild.
- `SlugLeaveThread` = `"DISCORDBOT_LEAVE_THREAD"`: SlugLeaveThread is the Composio tool slug for Leave thread.
- `SlugListApplicationCommands` = `"DISCORDBOT_LIST_APPLICATION_COMMANDS"`: SlugListApplicationCommands is the Composio tool slug for List global application commands.
- `SlugListAutoModerationRules` = `"DISCORDBOT_LIST_AUTO_MODERATION_RULES"`: SlugListAutoModerationRules is the Composio tool slug for List auto moderation rules.
- `SlugListChannelInvites` = `"DISCORDBOT_LIST_CHANNEL_INVITES"`: SlugListChannelInvites is the Composio tool slug for List channel invites.
- `SlugListChannelWebhooks` = `"DISCORDBOT_LIST_CHANNEL_WEBHOOKS"`: SlugListChannelWebhooks is the Composio tool slug for List Channel Webhooks.
- `SlugListGuildApplicationCommandPermissions` = `"DISCORDBOT_LIST_GUILD_APPLICATION_COMMAND_PERMISSIONS"`: SlugListGuildApplicationCommandPermissions is the Composio tool slug for List guild command permissions.
- `SlugListGuildApplicationCommands` = `"DISCORDBOT_LIST_GUILD_APPLICATION_COMMANDS"`: SlugListGuildApplicationCommands is the Composio tool slug for List guild application commands.
- `SlugListGuildAuditLogEntries` = `"DISCORDBOT_LIST_GUILD_AUDIT_LOG_ENTRIES"`: SlugListGuildAuditLogEntries is the Composio tool slug for Get guild audit logs.
- `SlugListGuildBans` = `"DISCORDBOT_LIST_GUILD_BANS"`: SlugListGuildBans is the Composio tool slug for List guild bans.
- `SlugListGuildChannels` = `"DISCORDBOT_LIST_GUILD_CHANNELS"`: SlugListGuildChannels is the Composio tool slug for Retrieve guild channels.
- `SlugListGuildEmojis` = `"DISCORDBOT_LIST_GUILD_EMOJIS"`: SlugListGuildEmojis is the Composio tool slug for Retrieve guild emojis.
- `SlugListGuildIntegrations` = `"DISCORDBOT_LIST_GUILD_INTEGRATIONS"`: SlugListGuildIntegrations is the Composio tool slug for List guild integrations.
- `SlugListGuildInvites` = `"DISCORDBOT_LIST_GUILD_INVITES"`: SlugListGuildInvites is the Composio tool slug for List guild invites.
- `SlugListGuildMembers` = `"DISCORDBOT_LIST_GUILD_MEMBERS"`: SlugListGuildMembers is the Composio tool slug for Get guild members.
- `SlugListGuildRoles` = `"DISCORDBOT_LIST_GUILD_ROLES"`: SlugListGuildRoles is the Composio tool slug for List guild roles.
- `SlugListGuildScheduledEventUsers` = `"DISCORDBOT_LIST_GUILD_SCHEDULED_EVENT_USERS"`: SlugListGuildScheduledEventUsers is the Composio tool slug for List scheduled event users.
- `SlugListGuildScheduledEvents` = `"DISCORDBOT_LIST_GUILD_SCHEDULED_EVENTS"`: SlugListGuildScheduledEvents is the Composio tool slug for List guild scheduled events.
- `SlugListGuildStickers` = `"DISCORDBOT_LIST_GUILD_STICKERS"`: SlugListGuildStickers is the Composio tool slug for Retrieve guild stickers.
- `SlugListGuildTemplates` = `"DISCORDBOT_LIST_GUILD_TEMPLATES"`: SlugListGuildTemplates is the Composio tool slug for Get guild templates by guild id.
- `SlugListGuildVoiceRegions` = `"DISCORDBOT_LIST_GUILD_VOICE_REGIONS"`: SlugListGuildVoiceRegions is the Composio tool slug for List guild voice regions.
- `SlugListMessageReactionsByEmoji` = `"DISCORDBOT_LIST_MESSAGE_REACTIONS_BY_EMOJI"`: SlugListMessageReactionsByEmoji is the Composio tool slug for List Reactions By Emoji.
- `SlugListMessages` = `"DISCORDBOT_LIST_MESSAGES"`: SlugListMessages is the Composio tool slug for Fetch Messages From Channel.
- `SlugListMyGuilds` = `"DISCORDBOT_LIST_MY_GUILDS"`: SlugListMyGuilds is the Composio tool slug for List my guilds.
- `SlugListMyPrivateArchivedThreads` = `"DISCORDBOT_LIST_MY_PRIVATE_ARCHIVED_THREADS"`: SlugListMyPrivateArchivedThreads is the Composio tool slug for List my private archived threads.
- `SlugListPinnedMessages` = `"DISCORDBOT_LIST_PINNED_MESSAGES"`: SlugListPinnedMessages is the Composio tool slug for List Pinned Messages.
- `SlugListPrivateArchivedThreads` = `"DISCORDBOT_LIST_PRIVATE_ARCHIVED_THREADS"`: SlugListPrivateArchivedThreads is the Composio tool slug for List private archived threads.
- `SlugListPublicArchivedThreads` = `"DISCORDBOT_LIST_PUBLIC_ARCHIVED_THREADS"`: SlugListPublicArchivedThreads is the Composio tool slug for List public archived threads.
- `SlugListStickerPacks` = `"DISCORDBOT_LIST_STICKER_PACKS"`: SlugListStickerPacks is the Composio tool slug for List sticker packs.
- `SlugListThreadMembers` = `"DISCORDBOT_LIST_THREAD_MEMBERS"`: SlugListThreadMembers is the Composio tool slug for List thread members.
- `SlugListVoiceRegions` = `"DISCORDBOT_LIST_VOICE_REGIONS"`: SlugListVoiceRegions is the Composio tool slug for List voice regions.
- `SlugPinMessage` = `"DISCORDBOT_PIN_MESSAGE"`: SlugPinMessage is the Composio tool slug for Pin Message.
- `SlugPreviewPruneGuild` = `"DISCORDBOT_PREVIEW_PRUNE_GUILD"`: SlugPreviewPruneGuild is the Composio tool slug for Preview guild prune.
- `SlugPruneGuild` = `"DISCORDBOT_PRUNE_GUILD"`: SlugPruneGuild is the Composio tool slug for Prune inactive guild members.
- `SlugPutGuildsOnboarding` = `"DISCORDBOT_PUT_GUILDS_ONBOARDING"`: SlugPutGuildsOnboarding is the Composio tool slug for Update guild onboarding configuration.
- `SlugReorderGuildRoles` = `"DISCORDBOT_REORDER_GUILD_ROLES"`: SlugReorderGuildRoles is the Composio tool slug for Reorder guild roles.
- `SlugSearchGuildMembers` = `"DISCORDBOT_SEARCH_GUILD_MEMBERS"`: SlugSearchGuildMembers is the Composio tool slug for Search guild members by username or nickname.
- `SlugSearchGuildMessages` = `"DISCORDBOT_SEARCH_GUILD_MESSAGES"`: SlugSearchGuildMessages is the Composio tool slug for Search guild messages.
- `SlugSetChannelPermissionOverwrite` = `"DISCORDBOT_SET_CHANNEL_PERMISSION_OVERWRITE"`: SlugSetChannelPermissionOverwrite is the Composio tool slug for Modify channel permissions.
- `SlugSyncGuildTemplate` = `"DISCORDBOT_SYNC_GUILD_TEMPLATE"`: SlugSyncGuildTemplate is the Composio tool slug for Sync guild template.
- `SlugTestAuth` = `"DISCORDBOT_TEST_AUTH"`: SlugTestAuth is the Composio tool slug for Test bot token authentication.
- `SlugTriggerTypingIndicator` = `"DISCORDBOT_TRIGGER_TYPING_INDICATOR"`: SlugTriggerTypingIndicator is the Composio tool slug for Trigger typing indicator.
- `SlugUnbanUserFromGuild` = `"DISCORDBOT_UNBAN_USER_FROM_GUILD"`: SlugUnbanUserFromGuild is the Composio tool slug for Unban user from guild.
- `SlugUnpinMessage` = `"DISCORDBOT_UNPIN_MESSAGE"`: SlugUnpinMessage is the Composio tool slug for Unpin Message.
- `SlugUpdateApplication` = `"DISCORDBOT_UPDATE_APPLICATION"`: SlugUpdateApplication is the Composio tool slug for Update application.
- `SlugUpdateApplicationCommand` = `"DISCORDBOT_UPDATE_APPLICATION_COMMAND"`: SlugUpdateApplicationCommand is the Composio tool slug for Update global application command.
- `SlugUpdateApplicationUserRoleConnection` = `"DISCORDBOT_UPDATE_APPLICATION_USER_ROLE_CONNECTION"`: SlugUpdateApplicationUserRoleConnection is the Composio tool slug for Update user application role connection.
- `SlugUpdateAutoModerationRule` = `"DISCORDBOT_UPDATE_AUTO_MODERATION_RULE"`: SlugUpdateAutoModerationRule is the Composio tool slug for Update auto moderation rule.
- `SlugUpdateChannel` = `"DISCORDBOT_UPDATE_CHANNEL"`: SlugUpdateChannel is the Composio tool slug for Update channel settings.
- `SlugUpdateGuild` = `"DISCORDBOT_UPDATE_GUILD"`: SlugUpdateGuild is the Composio tool slug for Update guild settings.
- `SlugUpdateGuildApplicationCommand` = `"DISCORDBOT_UPDATE_GUILD_APPLICATION_COMMAND"`: SlugUpdateGuildApplicationCommand is the Composio tool slug for Update guild application command.
- `SlugUpdateGuildEmoji` = `"DISCORDBOT_UPDATE_GUILD_EMOJI"`: SlugUpdateGuildEmoji is the Composio tool slug for Update guild emoji.
- `SlugUpdateGuildMember` = `"DISCORDBOT_UPDATE_GUILD_MEMBER"`: SlugUpdateGuildMember is the Composio tool slug for Modify guild member details.
- `SlugUpdateGuildRole` = `"DISCORDBOT_UPDATE_GUILD_ROLE"`: SlugUpdateGuildRole is the Composio tool slug for Modify guild role.
- `SlugUpdateGuildScheduledEvent` = `"DISCORDBOT_UPDATE_GUILD_SCHEDULED_EVENT"`: SlugUpdateGuildScheduledEvent is the Composio tool slug for Update guild scheduled event.
- `SlugUpdateGuildSticker` = `"DISCORDBOT_UPDATE_GUILD_STICKER"`: SlugUpdateGuildSticker is the Composio tool slug for Update guild sticker info.
- `SlugUpdateGuildTemplate` = `"DISCORDBOT_UPDATE_GUILD_TEMPLATE"`: SlugUpdateGuildTemplate is the Composio tool slug for Update guild template.
- `SlugUpdateGuildWelcomeScreen` = `"DISCORDBOT_UPDATE_GUILD_WELCOME_SCREEN"`: SlugUpdateGuildWelcomeScreen is the Composio tool slug for Update guild welcome screen.
- `SlugUpdateGuildWidgetSettings` = `"DISCORDBOT_UPDATE_GUILD_WIDGET_SETTINGS"`: SlugUpdateGuildWidgetSettings is the Composio tool slug for Update guild widget settings.
- `SlugUpdateMessage` = `"DISCORDBOT_UPDATE_MESSAGE"`: SlugUpdateMessage is the Composio tool slug for Edit Message.
- `SlugUpdateMyApplication` = `"DISCORDBOT_UPDATE_MY_APPLICATION"`: SlugUpdateMyApplication is the Composio tool slug for Update my application.
- `SlugUpdateMyGuildMember` = `"DISCORDBOT_UPDATE_MY_GUILD_MEMBER"`: SlugUpdateMyGuildMember is the Composio tool slug for Update bot's nickname in guild.
- `SlugUpdateMyUser` = `"DISCORDBOT_UPDATE_MY_USER"`: SlugUpdateMyUser is the Composio tool slug for Update current bot user profile.
- `SlugUpdateOriginalWebhookMessage` = `"DISCORDBOT_UPDATE_ORIGINAL_WEBHOOK_MESSAGE"`: SlugUpdateOriginalWebhookMessage is the Composio tool slug for Update original webhook message.
- `SlugUpdateSelfVoiceState` = `"DISCORDBOT_UPDATE_SELF_VOICE_STATE"`: SlugUpdateSelfVoiceState is the Composio tool slug for Update own voice state.
- `SlugUpdateVoiceState` = `"DISCORDBOT_UPDATE_VOICE_STATE"`: SlugUpdateVoiceState is the Composio tool slug for Update user voice state.
- `SlugUpdateWebhook` = `"DISCORDBOT_UPDATE_WEBHOOK"`: SlugUpdateWebhook is the Composio tool slug for Update webhook details.
- `SlugUpdateWebhookByToken` = `"DISCORDBOT_UPDATE_WEBHOOK_BY_TOKEN"`: SlugUpdateWebhookByToken is the Composio tool slug for Update webhook by token.
- `SlugUpdateWebhookMessage` = `"DISCORDBOT_UPDATE_WEBHOOK_MESSAGE"`: SlugUpdateWebhookMessage is the Composio tool slug for Update webhook message.
- `SlugUserConsumeEntitlement` = `"DISCORD_CONSUME_ENTITLEMENT"`: SlugUserConsumeEntitlement is the Composio tool slug for Consume Entitlement (Deprecated).
- `SlugUserDeleteTestEntitlement` = `"DISCORD_DELETE_TEST_ENTITLEMENT"`: SlugUserDeleteTestEntitlement is the Composio tool slug for Delete Test Entitlement (Deprecated).
- `SlugUserDeleteUserApplicationRoleConnection` = `"DISCORD_DELETE_USER_APPLICATION_ROLE_CONNECTION"`: SlugUserDeleteUserApplicationRoleConnection is the Composio tool slug for Delete User Application Role Connection.
- `SlugUserEditApplicationCommandPermissions` = `"DISCORD_EDIT_APPLICATION_COMMAND_PERMISSIONS"`: SlugUserEditApplicationCommandPermissions is the Composio tool slug for Edit Application Command Permissions.
- `SlugUserGetApplicationCommandPermissions` = `"DISCORD_GET_APPLICATION_COMMAND_PERMISSIONS"`: SlugUserGetApplicationCommandPermissions is the Composio tool slug for Get Application Command Permissions.
- `SlugUserGetBatchApplicationCommandPermissions` = `"DISCORD_GET_BATCH_APPLICATION_COMMAND_PERMISSIONS"`: SlugUserGetBatchApplicationCommandPermissions is the Composio tool slug for Get Batch Application Command Permissions.
- `SlugUserGetCurrentUserApplicationEntitlements` = `"DISCORD_GET_CURRENT_USER_APPLICATION_ENTITLEMENTS"`: SlugUserGetCurrentUserApplicationEntitlements is the Composio tool slug for Get Current User Application Entitlements.
- `SlugUserGetGateway` = `"DISCORD_GET_GATEWAY"`: SlugUserGetGateway is the Composio tool slug for Get Gateway.
- `SlugUserGetGuildTemplate` = `"DISCORD_GET_GUILD_TEMPLATE"`: SlugUserGetGuildTemplate is the Composio tool slug for Get Guild Template.
- `SlugUserGetGuildWidget` = `"DISCORD_GET_GUILD_WIDGET"`: SlugUserGetGuildWidget is the Composio tool slug for Get Guild Widget.
- `SlugUserGetGuildWidgetPNG` = `"DISCORD_GET_GUILD_WIDGET_PNG"`: SlugUserGetGuildWidgetPNG is the Composio tool slug for Get Guild Widget PNG.
- `SlugUserGetInvite` = `"DISCORD_GET_INVITE"`: SlugUserGetInvite is the Composio tool slug for Get Invite (Deprecated).
- `SlugUserGetMyGuildMember` = `"DISCORD_GET_MY_GUILD_MEMBER"`: SlugUserGetMyGuildMember is the Composio tool slug for Get my guild member.
- `SlugUserGetMyOAuth2Authorization` = `"DISCORD_GET_MY_OAUTH2_AUTHORIZATION"`: SlugUserGetMyOAuth2Authorization is the Composio tool slug for Get my OAuth2 authorization.
- `SlugUserGetMyUser` = `"DISCORD_GET_MY_USER"`: SlugUserGetMyUser is the Composio tool slug for Get My User.
- `SlugUserGetOpenIDConnectUserInfo` = `"DISCORD_GET_OPENID_CONNECT_USERINFO"`: SlugUserGetOpenIDConnectUserInfo is the Composio tool slug for Get OpenID Connect userinfo.
- `SlugUserGetPublicKeys` = `"DISCORD_GET_PUBLIC_KEYS"`: SlugUserGetPublicKeys is the Composio tool slug for Get Public Keys.
- `SlugUserGetSKUSubscription` = `"DISCORD_GET_SKU_SUBSCRIPTION"`: SlugUserGetSKUSubscription is the Composio tool slug for Get SKU Subscription.
- `SlugUserGetUser` = `"DISCORD_GET_USER"`: SlugUserGetUser is the Composio tool slug for Get User.
- `SlugUserGetUserApplicationRoleConnection` = `"DISCORD_GET_USER_APPLICATION_ROLE_CONNECTION"`: SlugUserGetUserApplicationRoleConnection is the Composio tool slug for Get User Application Role Connection.
- `SlugUserInviteResolve` = `"DISCORD_INVITE_RESOLVE"`: SlugUserInviteResolve is the Composio tool slug for Resolve Invite.
- `SlugUserLeaveGuild` = `"DISCORD_LEAVE_GUILD"`: SlugUserLeaveGuild is the Composio tool slug for Leave Guild (Deprecated).
- `SlugUserListMyConnections` = `"DISCORD_LIST_MY_CONNECTIONS"`: SlugUserListMyConnections is the Composio tool slug for List My Connections.
- `SlugUserListMyGuilds` = `"DISCORD_LIST_MY_GUILDS"`: SlugUserListMyGuilds is the Composio tool slug for List My Guilds.
- `SlugUserListSKUSubscriptions` = `"DISCORD_LIST_SKU_SUBSCRIPTIONS"`: SlugUserListSKUSubscriptions is the Composio tool slug for List SKU Subscriptions.
- `SlugUserListStickerPacks` = `"DISCORD_LIST_STICKER_PACKS"`: SlugUserListStickerPacks is the Composio tool slug for List Sticker Packs.
- `SlugUserModifyCurrentUser` = `"DISCORD_MODIFY_CURRENT_USER"`: SlugUserModifyCurrentUser is the Composio tool slug for Modify Current User (Deprecated).
- `SlugUserUpdateUserApplicationRoleConnection` = `"DISCORD_UPDATE_USER_APPLICATION_ROLE_CONNECTION"`: SlugUserUpdateUserApplicationRoleConnection is the Composio tool slug for Update User Application Role Connection.
- `TriggerNewMessage` = `"DISCORD_NEW_MESSAGE_TRIGGER"`: TriggerNewMessage is the Composio poll trigger slug for new Discord messages.
- `Version` = `"0.2.0"`: Version is the semantic version of the discord-composio-sdk-go module.

### Variáveis e Erros

- `ErrActionResultUncertain`: ErrActionResultUncertain is returned when a write action (such as thread or
- `ErrBulkBanPartial`: ErrBulkBanPartial is returned by [BotClient.BulkBanMembers] when Discord
- `ErrConfirmationRequired`: ErrConfirmationRequired is returned by destructive moderation and deletion
- `ErrMentionNotAllowed`: ErrMentionNotAllowed is returned when message content or MentionPolicy
- `ErrMessageResultUncertain`: ErrMessageResultUncertain is returned when a message or webhook send tool
- `ErrProviderAPI`: ErrProviderAPI matches any [*ProviderError] returned when a Discord or
- `ErrRepeatedCursor`: ErrRepeatedCursor is returned by paginated helpers when Discord returns a
- `ErrUnrecognizedResponse`: ErrUnrecognizedResponse is returned by high-level helpers when a tool

### Tipos

#### `type ActionResult` (struct)

```go
type ActionResult struct {
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the unmodified JSON response payload.
	Raw json.RawMessage
}
```

ActionResult holds the outcome of a guarded destructive or moderation helper.

**Campos:**

- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw holds the unmodified JSON response payload.

**Métodos:**

```go
func (r ActionResult) GoString() string
```

- **Retornos:** `string`

GoString implements [fmt.GoStringer] omitting Raw payload bytes.

```go
func (r ActionResult) String() string
```

- **Retornos:** `string`

String implements [fmt.Stringer] omitting Raw payload bytes.

#### `type AddGroupDMUserParams` (struct)

```go
type AddGroupDMUserParams struct {
	// Nick: Nickname for the user in the group DM.
	Nick string `json:"nick,omitzero"`
	// UserID: ID of the user to add to the group DM channel.
	UserID string `json:"user_id"`
	// ChannelID: ID of the group DM channel to add the user to.
	ChannelID string `json:"channel_id"`
	// AccessToken: Access token of the user being added; must have the gdm.join OAuth2 scope.
	AccessToken string `json:"access_token,omitzero"`
}
```

AddGroupDMUserParams holds input parameters for [BotClient.AddGroupDMUser] (DISCORDBOT_ADD_GROUP_DM_USER).

**Campos:**

- `Nick` (`string`) — tag ``json:"nick,omitzero"``: Nick: Nickname for the user in the group DM.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID: ID of the user to add to the group DM channel.
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: ID of the group DM channel to add the user to.
- `AccessToken` (`string`) — tag ``json:"access_token,omitzero"``: AccessToken: Access token of the user being added; must have the gdm.join OAuth2 scope.

#### `type AddGuildMemberParams` (struct)

```go
type AddGuildMemberParams struct {
	// Deaf: Whether the user should be server deafened in voice channels.
	Deaf *bool `json:"deaf,omitzero"`
	// Mute: Whether the user should be server muted in voice channels.
	Mute *bool `json:"mute,omitzero"`
	// Nick: Nickname to set for the user in this guild.
	Nick string `json:"nick,omitzero"`
	// Roles: List of role IDs to assign to the user upon joining.
	Roles []string `json:"roles,omitzero"`
	// UserID: The unique identifier (snowflake ID) of the user to add.
	UserID string `json:"user_id"`
	// GuildID: The unique identifier (snowflake ID) of the guild to add the user to.
	GuildID string `json:"guild_id"`
	// AccessToken: OAuth2 access token for the user, with guilds.join scope, to authorize adding them to the guild.
	AccessToken string `json:"access_token"`
}
```

AddGuildMemberParams holds input parameters for [BotClient.AddGuildMember] (DISCORDBOT_ADD_GUILD_MEMBER).

**Campos:**

- `Deaf` (`*bool`) — tag ``json:"deaf,omitzero"``: Deaf: Whether the user should be server deafened in voice channels.
- `Mute` (`*bool`) — tag ``json:"mute,omitzero"``: Mute: Whether the user should be server muted in voice channels.
- `Nick` (`string`) — tag ``json:"nick,omitzero"``: Nick: Nickname to set for the user in this guild.
- `Roles` (`[]string`) — tag ``json:"roles,omitzero"``: Roles: List of role IDs to assign to the user upon joining.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The unique identifier (snowflake ID) of the user to add.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the guild to add the user to.
- `AccessToken` (`string`) — tag ``json:"access_token"``: AccessToken: OAuth2 access token for the user, with guilds.join scope, to authorize adding them to the guild.

#### `type AddGuildMemberRoleParams` (struct)

```go
type AddGuildMemberRoleParams struct {
	// RoleID: The unique identifier (snowflake ID) of the Discord role to be assigned to the member.
	RoleID string `json:"role_id"`
	// UserID: The unique identifier (snowflake ID) of the Discord user to whom the role will be added.
	UserID string `json:"user_id"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild where the member and role exist.
	GuildID string `json:"guild_id"`
}
```

AddGuildMemberRoleParams holds input parameters for [BotClient.AddGuildMemberRole] (DISCORDBOT_ADD_GUILD_MEMBER_ROLE).

**Campos:**

- `RoleID` (`string`) — tag ``json:"role_id"``: RoleID: The unique identifier (snowflake ID) of the Discord role to be assigned to the member.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The unique identifier (snowflake ID) of the Discord user to whom the role will be added.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild where the member and role exist.

#### `type AddMyMessageReactionParams` (struct)

```go
type AddMyMessageReactionParams struct {
	// Emoji: Emoji to react with.
	Emoji string `json:"emoji"`
	// ChannelID: ID of the channel containing the message.
	ChannelID string `json:"channel_id"`
	// MessageID: ID of the message to react to.
	MessageID string `json:"message_id"`
}
```

AddMyMessageReactionParams holds input parameters for [BotClient.AddMyMessageReaction] (DISCORDBOT_ADD_MY_MESSAGE_REACTION).

**Campos:**

- `Emoji` (`string`) — tag ``json:"emoji"``: Emoji: Emoji to react with.
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: ID of the channel containing the message.
- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID: ID of the message to react to.

#### `type AddThreadMemberParams` (struct)

```go
type AddThreadMemberParams struct {
	// UserID: The ID of the user to add to the thread.
	UserID string `json:"user_id"`
	// ChannelID: The ID of the thread to add the user to.
	ChannelID string `json:"channel_id"`
}
```

AddThreadMemberParams holds input parameters for [BotClient.AddThreadMember] (DISCORDBOT_ADD_THREAD_MEMBER).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The ID of the user to add to the thread.
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The ID of the thread to add the user to.

#### `type BanMemberRequest` (struct)

```go
type BanMemberRequest struct {
	// GuildID is the server snowflake (required).
	GuildID string
	// UserID is the target user snowflake (required).
	UserID string
	// DeleteMessageSeconds deletes the user's recent messages (0 to 604800).
	DeleteMessageSeconds *int64
	// Confirm must be true to execute this irreversible ban.
	Confirm bool
}
```

BanMemberRequest configures [BotClient.BanMember].

**Campos:**

- `GuildID` (`string`): GuildID is the server snowflake (required).
- `UserID` (`string`): UserID is the target user snowflake (required).
- `DeleteMessageSeconds` (`*int64`): DeleteMessageSeconds deletes the user's recent messages (0 to 604800).
- `Confirm` (`bool`): Confirm must be true to execute this irreversible ban.

#### `type BanUserFromGuildParams` (struct)

```go
type BanUserFromGuildParams struct {
	// UserID: The ID of the user to ban.
	UserID string `json:"user_id"`
	// GuildID: The ID of the guild to ban the user from.
	GuildID string `json:"guild_id"`
	// DeleteMessageSeconds: Number of seconds (0-604800) of the user's past messages to delete.
	DeleteMessageSeconds *int64 `json:"delete_message_seconds,omitzero"`
}
```

BanUserFromGuildParams holds input parameters for [BotClient.BanUserFromGuild] (DISCORDBOT_BAN_USER_FROM_GUILD).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The ID of the user to ban.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The ID of the guild to ban the user from.
- `DeleteMessageSeconds` (`*int64`) — tag ``json:"delete_message_seconds,omitzero"``: DeleteMessageSeconds: Number of seconds (0-604800) of the user's past messages to delete.

#### `type BotClient` (struct)

```go
type BotClient struct {
	// composio is the underlying Platform API v3.1 client.
	composio *composio.Client
	// version is the pinned "discordbot" toolkit version.
	version string
	// connectedAccountID is the optional default connected account ID for the bot.
	connectedAccountID string
	// userID is the optional default Composio user ID for the bot connection.
	userID string
	// now returns the current UTC time; overridable in tests.
	now func() time.Time
}
```

BotClient executes typed actions from the Composio "discordbot" toolkit
(169 tools, operating as a Bot installed in a Discord server) through a
parent [*composio.Client]. It is safe for concurrent use.

**Construtores:**

```go
func NewBotClient(base *composio.Client, opts ...BotOption) (*BotClient, error)
```

- **Parâmetros:** `base *composio.Client`, `opts ...BotOption`
- **Retornos:** `*BotClient`, `error`

NewBotClient constructs a typed Discord Bot [*BotClient] backed by base.

```go
func NewBotClientFromEnv(opts ...BotOption) (*BotClient, error)
```

- **Parâmetros:** `opts ...BotOption`
- **Retornos:** `*BotClient`, `error`

NewBotClientFromEnv creates a Composio connection via
[composio.NewClientFromEnv] and returns a configured Discord [*BotClient].

It reads optional defaults from COMPOSIO_DISCORDBOT_CONNECTED_ACCOUNT_ID,
COMPOSIO_DISCORDBOT_USER_ID, and COMPOSIO_DISCORDBOT_VERSION. Explicit
[BotOption] values passed in opts take precedence over environment variables.

**Métodos:**

```go
func (c *BotClient) AddGroupDMUser(ctx context.Context, in AddGroupDMUserParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AddGroupDMUserParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AddGroupDMUser executes DISCORDBOT_ADD_GROUP_DM_USER (Add recipient to group channel).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Discord Bot toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *BotClient) AddGuildMember(ctx context.Context, in AddGuildMemberParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AddGuildMemberParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AddGuildMember executes DISCORDBOT_ADD_GUILD_MEMBER (Add guild member).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) AddGuildMemberRole(ctx context.Context, in AddGuildMemberRoleParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AddGuildMemberRoleParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AddGuildMemberRole executes DISCORDBOT_ADD_GUILD_MEMBER_ROLE (Assign role to guild member).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) AddMyMessageReaction(ctx context.Context, in AddMyMessageReactionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AddMyMessageReactionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AddMyMessageReaction executes DISCORDBOT_ADD_MY_MESSAGE_REACTION (Add Reaction To Message).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) AddThreadMember(ctx context.Context, in AddThreadMemberParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AddThreadMemberParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AddThreadMember executes DISCORDBOT_ADD_THREAD_MEMBER (Add thread member).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) BanMember(ctx context.Context, req BanMemberRequest) (ActionResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req BanMemberRequest`
- **Retornos:** `ActionResult`, `error`

BanMember permanently bans a user from a Discord server. Requires
Confirm: true and never retries automatically.

```go
func (c *BotClient) BanUserFromGuild(ctx context.Context, in BanUserFromGuildParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in BanUserFromGuildParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

BanUserFromGuild executes DISCORDBOT_BAN_USER_FROM_GUILD (Ban user from guild).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) BulkBanMembers(ctx context.Context, req BulkBanMembersRequest) (BulkBanResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req BulkBanMembersRequest`
- **Retornos:** `BulkBanResult`, `error`

BulkBanMembers permanently bans up to 200 unique users from a Discord server.
Duplicate IDs are removed before checking limits and sending. When Discord
reports any entry in failed_users, the populated [BulkBanResult] is returned
alongside [ErrBulkBanPartial]. Requires Confirm: true and never retries
automatically.

```go
func (c *BotClient) BulkBanUsersFromGuild(ctx context.Context, in BulkBanUsersFromGuildParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in BulkBanUsersFromGuildParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

BulkBanUsersFromGuild executes DISCORDBOT_BULK_BAN_USERS_FROM_GUILD (Bulk ban users from guild).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) BulkDeleteMessages(ctx context.Context, in BulkDeleteMessagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in BulkDeleteMessagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

BulkDeleteMessages executes DISCORDBOT_BULK_DELETE_MESSAGES (Bulk Delete Messages).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) ConnectedGuild(ctx context.Context, req ConnectedGuildRequest) (GuildResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req ConnectedGuildRequest`
- **Retornos:** `GuildResult`, `error`

ConnectedGuild returns the server where the Discord Bot is installed using
DISCORDBOT_GET_CONNECTED_GUILD, optionally enriching with counts via
DISCORDBOT_GET_GUILD.

```go
func (c *BotClient) CreateApplicationCommand(ctx context.Context, in CreateApplicationCommandParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateApplicationCommandParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateApplicationCommand executes DISCORDBOT_CREATE_APPLICATION_COMMAND (Create global application command).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Discord Bot toolkit documentation. Prefer [BotClient.CreateGuildApplicationCommand].

```go
func (c *BotClient) CreateAutoModerationRule(ctx context.Context, in CreateAutoModerationRuleParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAutoModerationRuleParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAutoModerationRule executes DISCORDBOT_CREATE_AUTO_MODERATION_RULE (Create auto moderation rule).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) CreateChannelInvite(ctx context.Context, in CreateChannelInviteParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateChannelInviteParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateChannelInvite executes DISCORDBOT_CREATE_CHANNEL_INVITE (Create channel invite).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) CreateDM(ctx context.Context, in CreateDMParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateDMParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateDM executes DISCORDBOT_CREATE_DM (Initiate user channel with recipient).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) CreateGuild(ctx context.Context, in CreateGuildParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateGuildParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateGuild executes DISCORDBOT_CREATE_GUILD (Create new guild).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Discord Bot toolkit documentation. Prefer [BotClient.GetConnectedGuild].

```go
func (c *BotClient) CreateGuildApplicationCommand(ctx context.Context, in CreateGuildApplicationCommandParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateGuildApplicationCommandParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateGuildApplicationCommand executes DISCORDBOT_CREATE_GUILD_APPLICATION_COMMAND (Create guild application command).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) CreateGuildChannel(ctx context.Context, in CreateGuildChannelParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateGuildChannelParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateGuildChannel executes DISCORDBOT_CREATE_GUILD_CHANNEL (Create guild channel).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) CreateGuildEmoji(ctx context.Context, in CreateGuildEmojiParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateGuildEmojiParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateGuildEmoji executes DISCORDBOT_CREATE_GUILD_EMOJI (Create guild emoji).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) CreateGuildFromTemplate(ctx context.Context, in CreateGuildFromTemplateParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateGuildFromTemplateParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateGuildFromTemplate executes DISCORDBOT_CREATE_GUILD_FROM_TEMPLATE (Create guild from template).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Discord Bot toolkit documentation. Prefer [BotClient.GetConnectedGuild].

```go
func (c *BotClient) CreateGuildRole(ctx context.Context, in CreateGuildRoleParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateGuildRoleParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateGuildRole executes DISCORDBOT_CREATE_GUILD_ROLE (Create role with guild id).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) CreateGuildScheduledEvent(ctx context.Context, in CreateGuildScheduledEventParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateGuildScheduledEventParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateGuildScheduledEvent executes DISCORDBOT_CREATE_GUILD_SCHEDULED_EVENT (Create guild scheduled event).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) CreateGuildSticker(ctx context.Context, in CreateGuildStickerParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateGuildStickerParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateGuildSticker executes DISCORDBOT_CREATE_GUILD_STICKER (Create guild sticker).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) CreateGuildTemplate(ctx context.Context, in CreateGuildTemplateParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateGuildTemplateParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateGuildTemplate executes DISCORDBOT_CREATE_GUILD_TEMPLATE (Create guild template).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) CreateInteractionResponse(ctx context.Context, in CreateInteractionResponseParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateInteractionResponseParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateInteractionResponse executes DISCORDBOT_CREATE_INTERACTION_RESPONSE (Post interaction callback).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) CreateMessage(ctx context.Context, in CreateMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateMessage executes DISCORDBOT_CREATE_MESSAGE (Send Message To Channel).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) CreateStageInstance(ctx context.Context, in CreateStageInstanceParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateStageInstanceParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateStageInstance executes DISCORDBOT_CREATE_STAGE_INSTANCE (Create stage instance).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) CreateThread(ctx context.Context, in CreateThreadParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateThreadParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateThread executes DISCORDBOT_CREATE_THREAD (Create new thread in channel).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) CreateThreadFromMessage(ctx context.Context, in CreateThreadFromMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateThreadFromMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateThreadFromMessage executes DISCORDBOT_CREATE_THREAD_FROM_MESSAGE (Create thread from message).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) CreateWebhook(ctx context.Context, in CreateWebhookParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateWebhookParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateWebhook executes DISCORDBOT_CREATE_WEBHOOK (Create channel webhook).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) CrosspostMessage(ctx context.Context, in CrosspostMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CrosspostMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CrosspostMessage executes DISCORDBOT_CROSSPOST_MESSAGE (Crosspost Message).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) DeleteAllMessageReactions(ctx context.Context, in DeleteAllMessageReactionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteAllMessageReactionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteAllMessageReactions executes DISCORDBOT_DELETE_ALL_MESSAGE_REACTIONS (Delete All Reactions).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) DeleteAllMessageReactionsByEmoji(ctx context.Context, in DeleteAllMessageReactionsByEmojiParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteAllMessageReactionsByEmojiParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteAllMessageReactionsByEmoji executes DISCORDBOT_DELETE_ALL_MESSAGE_REACTIONS_BY_EMOJI (Delete All Reactions By Emoji).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) DeleteApplicationCommand(ctx context.Context, in DeleteApplicationCommandParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteApplicationCommandParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteApplicationCommand executes DISCORDBOT_DELETE_APPLICATION_COMMAND (Delete global application command).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

Deprecated: Marked deprecated in the Composio Discord Bot toolkit documentation. Prefer [BotClient.DeleteGuildApplicationCommand].

```go
func (c *BotClient) DeleteAutoModerationRule(ctx context.Context, in DeleteAutoModerationRuleParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteAutoModerationRuleParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteAutoModerationRule executes DISCORDBOT_DELETE_AUTO_MODERATION_RULE (Delete auto moderation rule).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) DeleteChannel(ctx context.Context, in DeleteChannelParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteChannelParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteChannel executes DISCORDBOT_DELETE_CHANNEL (Delete channel by id).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) DeleteChannelPermissionOverwrite(ctx context.Context, in DeleteChannelPermissionOverwriteParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteChannelPermissionOverwriteParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteChannelPermissionOverwrite executes DISCORDBOT_DELETE_CHANNEL_PERMISSION_OVERWRITE (Delete channel permission override).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) DeleteGroupDMUser(ctx context.Context, in DeleteGroupDMUserParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteGroupDMUserParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteGroupDMUser executes DISCORDBOT_DELETE_GROUP_DM_USER (Remove user from group DM).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

Deprecated: Marked deprecated in the Composio Discord Bot toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *BotClient) DeleteGuild(ctx context.Context, in DeleteGuildParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteGuildParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteGuild executes DISCORDBOT_DELETE_GUILD (Delete guild by id).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) DeleteGuildApplicationCommand(ctx context.Context, in DeleteGuildApplicationCommandParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteGuildApplicationCommandParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteGuildApplicationCommand executes DISCORDBOT_DELETE_GUILD_APPLICATION_COMMAND (Delete guild application command).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) DeleteGuildEmoji(ctx context.Context, in DeleteGuildEmojiParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteGuildEmojiParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteGuildEmoji executes DISCORDBOT_DELETE_GUILD_EMOJI (Delete guild emoji by id).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) DeleteGuildIntegration(ctx context.Context, in DeleteGuildIntegrationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteGuildIntegrationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteGuildIntegration executes DISCORDBOT_DELETE_GUILD_INTEGRATION (Delete guild integration).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) DeleteGuildMember(ctx context.Context, in DeleteGuildMemberParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteGuildMemberParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteGuildMember executes DISCORDBOT_DELETE_GUILD_MEMBER (Delete guild member by id).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) DeleteGuildMemberRole(ctx context.Context, in DeleteGuildMemberRoleParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteGuildMemberRoleParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteGuildMemberRole executes DISCORDBOT_DELETE_GUILD_MEMBER_ROLE (Delete guild member role).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) DeleteGuildRole(ctx context.Context, in DeleteGuildRoleParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteGuildRoleParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteGuildRole executes DISCORDBOT_DELETE_GUILD_ROLE (Delete role from guild).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) DeleteGuildScheduledEvent(ctx context.Context, in DeleteGuildScheduledEventParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteGuildScheduledEventParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteGuildScheduledEvent executes DISCORDBOT_DELETE_GUILD_SCHEDULED_EVENT (Delete guild scheduled event).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) DeleteGuildSticker(ctx context.Context, in DeleteGuildStickerParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteGuildStickerParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteGuildSticker executes DISCORDBOT_DELETE_GUILD_STICKER (Delete guild sticker).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) DeleteGuildTemplate(ctx context.Context, in DeleteGuildTemplateParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteGuildTemplateParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteGuildTemplate executes DISCORDBOT_DELETE_GUILD_TEMPLATE (Delete guild template by code).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) DeleteMessage(ctx context.Context, in DeleteMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteMessage executes DISCORDBOT_DELETE_MESSAGE (Delete Message).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) DeleteMyMessageReaction(ctx context.Context, in DeleteMyMessageReactionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteMyMessageReactionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteMyMessageReaction executes DISCORDBOT_DELETE_MY_MESSAGE_REACTION (Remove My Reaction).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) DeleteOriginalWebhookMessage(ctx context.Context, in DeleteOriginalWebhookMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteOriginalWebhookMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteOriginalWebhookMessage executes DISCORDBOT_DELETE_ORIGINAL_WEBHOOK_MESSAGE (Delete original webhook message).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) DeleteStageInstance(ctx context.Context, in DeleteStageInstanceParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteStageInstanceParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteStageInstance executes DISCORDBOT_DELETE_STAGE_INSTANCE (Delete stage instance).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) DeleteThreadMember(ctx context.Context, in DeleteThreadMemberParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteThreadMemberParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteThreadMember executes DISCORDBOT_DELETE_THREAD_MEMBER (Remove thread member).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) DeleteUserMessageReaction(ctx context.Context, in DeleteUserMessageReactionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteUserMessageReactionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteUserMessageReaction executes DISCORDBOT_DELETE_USER_MESSAGE_REACTION (Remove User Reaction).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) DeleteWebhook(ctx context.Context, in DeleteWebhookParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteWebhookParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteWebhook executes DISCORDBOT_DELETE_WEBHOOK (Delete webhook by id).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) DeleteWebhookByToken(ctx context.Context, in DeleteWebhookByTokenParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteWebhookByTokenParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteWebhookByToken executes DISCORDBOT_DELETE_WEBHOOK_BY_TOKEN (Delete webhook by token).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) DeleteWebhookMessage(ctx context.Context, in DeleteWebhookMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteWebhookMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteWebhookMessage executes DISCORDBOT_DELETE_WEBHOOK_MESSAGE (Delete webhook message).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) ExecuteGitHubCompatibleWebhook(ctx context.Context, in ExecuteGitHubCompatibleWebhookParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ExecuteGitHubCompatibleWebhookParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ExecuteGitHubCompatibleWebhook executes DISCORDBOT_EXECUTE_GITHUB_COMPATIBLE_WEBHOOK (Execute GitHub-compatible webhook).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) ExecuteSlackCompatibleWebhook(ctx context.Context, in ExecuteSlackCompatibleWebhookParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ExecuteSlackCompatibleWebhookParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ExecuteSlackCompatibleWebhook executes DISCORDBOT_EXECUTE_SLACK_COMPATIBLE_WEBHOOK (Execute Slack-compatible webhook).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) ExecuteWebhook(ctx context.Context, in ExecuteWebhookParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ExecuteWebhookParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ExecuteWebhook executes DISCORDBOT_EXECUTE_WEBHOOK (Execute webhook).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) FollowChannel(ctx context.Context, in FollowChannelParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FollowChannelParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

FollowChannel executes DISCORDBOT_FOLLOW_CHANNEL (Add follower to channel via webhook).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) GetActiveGuildThreads(ctx context.Context, in GetActiveGuildThreadsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetActiveGuildThreadsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetActiveGuildThreads executes DISCORDBOT_GET_ACTIVE_GUILD_THREADS (List active threads in guild).

```go
func (c *BotClient) GetApplication(ctx context.Context, in GetApplicationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetApplicationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetApplication executes DISCORDBOT_GET_APPLICATION (Get application details).

```go
func (c *BotClient) GetApplicationCommand(ctx context.Context, in GetApplicationCommandParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetApplicationCommandParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetApplicationCommand executes DISCORDBOT_GET_APPLICATION_COMMAND (Get global application command).

```go
func (c *BotClient) GetApplicationRoleConnectionsMetadata(ctx context.Context, in GetApplicationRoleConnectionsMetadataParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetApplicationRoleConnectionsMetadataParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetApplicationRoleConnectionsMetadata executes DISCORDBOT_GET_APPLICATION_ROLE_CONNECTIONS_METADATA (Get application role connections metadata).

```go
func (c *BotClient) GetApplicationUserRoleConnection(ctx context.Context, in GetApplicationUserRoleConnectionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetApplicationUserRoleConnectionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetApplicationUserRoleConnection executes DISCORDBOT_GET_APPLICATION_USER_ROLE_CONNECTION (Get user role connection).

```go
func (c *BotClient) GetAutoModerationRule(ctx context.Context, in GetAutoModerationRuleParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAutoModerationRuleParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAutoModerationRule executes DISCORDBOT_GET_AUTO_MODERATION_RULE (Get auto moderation rule).

```go
func (c *BotClient) GetBotGateway(ctx context.Context, in GetBotGatewayParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetBotGatewayParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetBotGateway executes DISCORDBOT_GET_BOT_GATEWAY (Get bot gateway).

```go
func (c *BotClient) GetChannel(ctx context.Context, in GetChannelParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetChannelParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetChannel executes DISCORDBOT_GET_CHANNEL (Retrieve channel details).

```go
func (c *BotClient) GetConnectedGuild(ctx context.Context, in GetConnectedGuildParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetConnectedGuildParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetConnectedGuild executes DISCORDBOT_GET_CONNECTED_GUILD (Get connected guild).

```go
func (c *BotClient) GetGateway(ctx context.Context, in GetGatewayParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetGatewayParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetGateway executes DISCORDBOT_GET_GATEWAY (Get gateway URL).

```go
func (c *BotClient) GetGuild(ctx context.Context, in GetGuildParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetGuildParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetGuild executes DISCORDBOT_GET_GUILD (Retrieve guild details).

```go
func (c *BotClient) GetGuildApplicationCommand(ctx context.Context, in GetGuildApplicationCommandParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetGuildApplicationCommandParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetGuildApplicationCommand executes DISCORDBOT_GET_GUILD_APPLICATION_COMMAND (Get guild application command).

```go
func (c *BotClient) GetGuildApplicationCommandPermissions(ctx context.Context, in GetGuildApplicationCommandPermissionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetGuildApplicationCommandPermissionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetGuildApplicationCommandPermissions executes DISCORDBOT_GET_GUILD_APPLICATION_COMMAND_PERMISSIONS (Get guild command permissions).

```go
func (c *BotClient) GetGuildBan(ctx context.Context, in GetGuildBanParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetGuildBanParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetGuildBan executes DISCORDBOT_GET_GUILD_BAN (Get guild ban).

```go
func (c *BotClient) GetGuildEmoji(ctx context.Context, in GetGuildEmojiParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetGuildEmojiParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetGuildEmoji executes DISCORDBOT_GET_GUILD_EMOJI (Fetch emoji by guild and id).

```go
func (c *BotClient) GetGuildMember(ctx context.Context, in GetGuildMemberParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetGuildMemberParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetGuildMember executes DISCORDBOT_GET_GUILD_MEMBER (Retrieve guild member by user id).

```go
func (c *BotClient) GetGuildPreview(ctx context.Context, in GetGuildPreviewParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetGuildPreviewParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetGuildPreview executes DISCORDBOT_GET_GUILD_PREVIEW (Preview guild by id).

```go
func (c *BotClient) GetGuildScheduledEvent(ctx context.Context, in GetGuildScheduledEventParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetGuildScheduledEventParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetGuildScheduledEvent executes DISCORDBOT_GET_GUILD_SCHEDULED_EVENT (Get guild scheduled event).

```go
func (c *BotClient) GetGuildSticker(ctx context.Context, in GetGuildStickerParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetGuildStickerParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetGuildSticker executes DISCORDBOT_GET_GUILD_STICKER (Retrieve sticker from guild).

```go
func (c *BotClient) GetGuildTemplate(ctx context.Context, in GetGuildTemplateParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetGuildTemplateParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetGuildTemplate executes DISCORDBOT_GET_GUILD_TEMPLATE (Retrieve guild template with code).

```go
func (c *BotClient) GetGuildVanityURL(ctx context.Context, in GetGuildVanityURLParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetGuildVanityURLParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetGuildVanityURL executes DISCORDBOT_GET_GUILD_VANITY_URL (Retrieve guild vanity url).

```go
func (c *BotClient) GetGuildWebhooks(ctx context.Context, in GetGuildWebhooksParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetGuildWebhooksParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetGuildWebhooks executes DISCORDBOT_GET_GUILD_WEBHOOKS (Retrieve guild webhooks).

```go
func (c *BotClient) GetGuildWelcomeScreen(ctx context.Context, in GetGuildWelcomeScreenParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetGuildWelcomeScreenParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetGuildWelcomeScreen executes DISCORDBOT_GET_GUILD_WELCOME_SCREEN (Retrieve guild welcome screen).

```go
func (c *BotClient) GetGuildWidget(ctx context.Context, in GetGuildWidgetParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetGuildWidgetParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetGuildWidget executes DISCORDBOT_GET_GUILD_WIDGET (Retrieve guild widget json).

```go
func (c *BotClient) GetGuildWidgetPNG(ctx context.Context, in GetGuildWidgetPNGParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetGuildWidgetPNGParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetGuildWidgetPNG executes DISCORDBOT_GET_GUILD_WIDGET_PNG (Get Guild Widget PNG).

```go
func (c *BotClient) GetGuildWidgetSettings(ctx context.Context, in GetGuildWidgetSettingsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetGuildWidgetSettingsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetGuildWidgetSettings executes DISCORDBOT_GET_GUILD_WIDGET_SETTINGS (Retrieve guild widget settings).

```go
func (c *BotClient) GetGuildsOnboarding(ctx context.Context, in GetGuildsOnboardingParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetGuildsOnboardingParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetGuildsOnboarding executes DISCORDBOT_GET_GUILDS_ONBOARDING (Get guild onboarding).

```go
func (c *BotClient) GetMessage(ctx context.Context, in GetMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetMessage executes DISCORDBOT_GET_MESSAGE (Get Message).

```go
func (c *BotClient) GetMyApplication(ctx context.Context, in GetMyApplicationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetMyApplicationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetMyApplication executes DISCORDBOT_GET_MY_APPLICATION (Get my application).

```go
func (c *BotClient) GetMyOAuth2Application(ctx context.Context, in GetMyOAuth2ApplicationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetMyOAuth2ApplicationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetMyOAuth2Application executes DISCORDBOT_GET_MY_OAUTH2_APPLICATION (Get my OAuth2 application).

```go
func (c *BotClient) GetOriginalWebhookMessage(ctx context.Context, in GetOriginalWebhookMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetOriginalWebhookMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetOriginalWebhookMessage executes DISCORDBOT_GET_ORIGINAL_WEBHOOK_MESSAGE (Retrieve original webhook message).

```go
func (c *BotClient) GetPublicKeys(ctx context.Context, in GetPublicKeysParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPublicKeysParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPublicKeys executes DISCORDBOT_GET_PUBLIC_KEYS (Get OAuth2 public keys).

```go
func (c *BotClient) GetStageInstance(ctx context.Context, in GetStageInstanceParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetStageInstanceParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetStageInstance executes DISCORDBOT_GET_STAGE_INSTANCE (Get stage instance).

```go
func (c *BotClient) GetSticker(ctx context.Context, in GetStickerParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetStickerParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetSticker executes DISCORDBOT_GET_STICKER (Get sticker).

```go
func (c *BotClient) GetThreadMember(ctx context.Context, in GetThreadMemberParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetThreadMemberParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetThreadMember executes DISCORDBOT_GET_THREAD_MEMBER (Retrieve thread member by id).

```go
func (c *BotClient) GetUser(ctx context.Context, in GetUserParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetUserParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetUser executes DISCORDBOT_GET_USER (Get user).

```go
func (c *BotClient) GetWebhook(ctx context.Context, in GetWebhookParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetWebhookParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetWebhook executes DISCORDBOT_GET_WEBHOOK (Retrieve webhook by id).

```go
func (c *BotClient) GetWebhookByToken(ctx context.Context, in GetWebhookByTokenParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetWebhookByTokenParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetWebhookByToken executes DISCORDBOT_GET_WEBHOOK_BY_TOKEN (Retrieve webhook by token).

```go
func (c *BotClient) GetWebhookMessage(ctx context.Context, in GetWebhookMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetWebhookMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetWebhookMessage executes DISCORDBOT_GET_WEBHOOK_MESSAGE (Retrieve webhook message).

```go
func (c *BotClient) InviteResolve(ctx context.Context, in InviteResolveParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in InviteResolveParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

InviteResolve executes DISCORDBOT_INVITE_RESOLVE (Resolve invite by code).

```go
func (c *BotClient) InviteRevoke(ctx context.Context, in InviteRevokeParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in InviteRevokeParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

InviteRevoke executes DISCORDBOT_INVITE_REVOKE (Revoke invite by code).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) JoinThread(ctx context.Context, in JoinThreadParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in JoinThreadParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

JoinThread executes DISCORDBOT_JOIN_THREAD (Join thread).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) KickMember(ctx context.Context, req KickMemberRequest) (ActionResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req KickMemberRequest`
- **Retornos:** `ActionResult`, `error`

KickMember removes (kicks) a member from a Discord server. Requires
Confirm: true and never retries automatically.

```go
func (c *BotClient) LeaveGuild(ctx context.Context, in LeaveGuildParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in LeaveGuildParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

LeaveGuild executes DISCORDBOT_LEAVE_GUILD (Leave Guild).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) LeaveThread(ctx context.Context, in LeaveThreadParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in LeaveThreadParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

LeaveThread executes DISCORDBOT_LEAVE_THREAD (Leave thread).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) ListApplicationCommands(ctx context.Context, in ListApplicationCommandsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListApplicationCommandsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListApplicationCommands executes DISCORDBOT_LIST_APPLICATION_COMMANDS (List global application commands).

```go
func (c *BotClient) ListAutoModerationRules(ctx context.Context, in ListAutoModerationRulesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAutoModerationRulesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAutoModerationRules executes DISCORDBOT_LIST_AUTO_MODERATION_RULES (List auto moderation rules).

```go
func (c *BotClient) ListChannelInvites(ctx context.Context, in ListChannelInvitesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListChannelInvitesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListChannelInvites executes DISCORDBOT_LIST_CHANNEL_INVITES (List channel invites).

```go
func (c *BotClient) ListChannelWebhooks(ctx context.Context, in ListChannelWebhooksParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListChannelWebhooksParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListChannelWebhooks executes DISCORDBOT_LIST_CHANNEL_WEBHOOKS (List Channel Webhooks).

```go
func (c *BotClient) ListChannels(ctx context.Context, req ListChannelsRequest) (ChannelListResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req ListChannelsRequest`
- **Retornos:** `ChannelListResult`, `error`

ListChannels lists all channels in a Discord server. When GuildID is empty,
it resolves the connected server via DISCORDBOT_GET_CONNECTED_GUILD first.

```go
func (c *BotClient) ListGuildApplicationCommandPermissions(ctx context.Context, in ListGuildApplicationCommandPermissionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListGuildApplicationCommandPermissionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListGuildApplicationCommandPermissions executes DISCORDBOT_LIST_GUILD_APPLICATION_COMMAND_PERMISSIONS (List guild command permissions).

```go
func (c *BotClient) ListGuildApplicationCommands(ctx context.Context, in ListGuildApplicationCommandsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListGuildApplicationCommandsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListGuildApplicationCommands executes DISCORDBOT_LIST_GUILD_APPLICATION_COMMANDS (List guild application commands).

```go
func (c *BotClient) ListGuildAuditLogEntries(ctx context.Context, in ListGuildAuditLogEntriesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListGuildAuditLogEntriesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListGuildAuditLogEntries executes DISCORDBOT_LIST_GUILD_AUDIT_LOG_ENTRIES (Get guild audit logs).

```go
func (c *BotClient) ListGuildBans(ctx context.Context, in ListGuildBansParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListGuildBansParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListGuildBans executes DISCORDBOT_LIST_GUILD_BANS (List guild bans).

```go
func (c *BotClient) ListGuildChannels(ctx context.Context, in ListGuildChannelsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListGuildChannelsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListGuildChannels executes DISCORDBOT_LIST_GUILD_CHANNELS (Retrieve guild channels).

```go
func (c *BotClient) ListGuildEmojis(ctx context.Context, in ListGuildEmojisParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListGuildEmojisParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListGuildEmojis executes DISCORDBOT_LIST_GUILD_EMOJIS (Retrieve guild emojis).

```go
func (c *BotClient) ListGuildIntegrations(ctx context.Context, in ListGuildIntegrationsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListGuildIntegrationsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListGuildIntegrations executes DISCORDBOT_LIST_GUILD_INTEGRATIONS (List guild integrations).

```go
func (c *BotClient) ListGuildInvites(ctx context.Context, in ListGuildInvitesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListGuildInvitesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListGuildInvites executes DISCORDBOT_LIST_GUILD_INVITES (List guild invites).

```go
func (c *BotClient) ListGuildMembers(ctx context.Context, in ListGuildMembersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListGuildMembersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListGuildMembers executes DISCORDBOT_LIST_GUILD_MEMBERS (Get guild members).

```go
func (c *BotClient) ListGuildRoles(ctx context.Context, in ListGuildRolesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListGuildRolesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListGuildRoles executes DISCORDBOT_LIST_GUILD_ROLES (List guild roles).

```go
func (c *BotClient) ListGuildScheduledEventUsers(ctx context.Context, in ListGuildScheduledEventUsersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListGuildScheduledEventUsersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListGuildScheduledEventUsers executes DISCORDBOT_LIST_GUILD_SCHEDULED_EVENT_USERS (List scheduled event users).

```go
func (c *BotClient) ListGuildScheduledEvents(ctx context.Context, in ListGuildScheduledEventsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListGuildScheduledEventsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListGuildScheduledEvents executes DISCORDBOT_LIST_GUILD_SCHEDULED_EVENTS (List guild scheduled events).

```go
func (c *BotClient) ListGuildStickers(ctx context.Context, in ListGuildStickersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListGuildStickersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListGuildStickers executes DISCORDBOT_LIST_GUILD_STICKERS (Retrieve guild stickers).

```go
func (c *BotClient) ListGuildTemplates(ctx context.Context, in ListGuildTemplatesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListGuildTemplatesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListGuildTemplates executes DISCORDBOT_LIST_GUILD_TEMPLATES (Get guild templates by guild id).

```go
func (c *BotClient) ListGuildVoiceRegions(ctx context.Context, in ListGuildVoiceRegionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListGuildVoiceRegionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListGuildVoiceRegions executes DISCORDBOT_LIST_GUILD_VOICE_REGIONS (List guild voice regions).

```go
func (c *BotClient) ListMessageReactionsByEmoji(ctx context.Context, in ListMessageReactionsByEmojiParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListMessageReactionsByEmojiParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListMessageReactionsByEmoji executes DISCORDBOT_LIST_MESSAGE_REACTIONS_BY_EMOJI (List Reactions By Emoji).

```go
func (c *BotClient) ListMessages(ctx context.Context, in ListMessagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListMessagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListMessages executes DISCORDBOT_LIST_MESSAGES (Fetch Messages From Channel).

```go
func (c *BotClient) ListMyGuilds(ctx context.Context, in ListMyGuildsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListMyGuildsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListMyGuilds executes DISCORDBOT_LIST_MY_GUILDS (List my guilds).

Deprecated: Marked deprecated in the Composio Discord Bot toolkit documentation. Prefer [BotClient.GetConnectedGuild].

```go
func (c *BotClient) ListMyPrivateArchivedThreads(ctx context.Context, in ListMyPrivateArchivedThreadsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListMyPrivateArchivedThreadsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListMyPrivateArchivedThreads executes DISCORDBOT_LIST_MY_PRIVATE_ARCHIVED_THREADS (List my private archived threads).

```go
func (c *BotClient) ListPinnedMessages(ctx context.Context, in ListPinnedMessagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPinnedMessagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPinnedMessages executes DISCORDBOT_LIST_PINNED_MESSAGES (List Pinned Messages).

```go
func (c *BotClient) ListPrivateArchivedThreads(ctx context.Context, in ListPrivateArchivedThreadsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPrivateArchivedThreadsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPrivateArchivedThreads executes DISCORDBOT_LIST_PRIVATE_ARCHIVED_THREADS (List private archived threads).

```go
func (c *BotClient) ListPublicArchivedThreads(ctx context.Context, in ListPublicArchivedThreadsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPublicArchivedThreadsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPublicArchivedThreads executes DISCORDBOT_LIST_PUBLIC_ARCHIVED_THREADS (List public archived threads).

```go
func (c *BotClient) ListStickerPacks(ctx context.Context, in ListStickerPacksParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListStickerPacksParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListStickerPacks executes DISCORDBOT_LIST_STICKER_PACKS (List sticker packs).

```go
func (c *BotClient) ListThreadMembers(ctx context.Context, in ListThreadMembersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListThreadMembersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListThreadMembers executes DISCORDBOT_LIST_THREAD_MEMBERS (List thread members).

```go
func (c *BotClient) ListVoiceRegions(ctx context.Context, in ListVoiceRegionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListVoiceRegionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListVoiceRegions executes DISCORDBOT_LIST_VOICE_REGIONS (List voice regions).

```go
func (c *BotClient) OpenThread(ctx context.Context, req CreateThreadRequest) (ThreadResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req CreateThreadRequest`
- **Retornos:** `ThreadResult`, `error`

OpenThread creates a Discord thread in a channel or attached to an existing
message. Options not supported by the selected Discord action are rejected
before sending. Never retried automatically.

```go
func (c *BotClient) PinMessage(ctx context.Context, in PinMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PinMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

PinMessage executes DISCORDBOT_PIN_MESSAGE (Pin Message).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) PreviewPruneGuild(ctx context.Context, in PreviewPruneGuildParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PreviewPruneGuildParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

PreviewPruneGuild executes DISCORDBOT_PREVIEW_PRUNE_GUILD (Preview guild prune).

```go
func (c *BotClient) PruneGuild(ctx context.Context, in PruneGuildParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PruneGuildParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

PruneGuild executes DISCORDBOT_PRUNE_GUILD (Prune inactive guild members).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *BotClient) PurgeMessages(ctx context.Context, req BulkDeleteMessagesRequest) (ActionResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req BulkDeleteMessagesRequest`
- **Retornos:** `ActionResult`, `error`

PurgeMessages permanently deletes 2 to 100 unique messages younger than 14
days from a Discord channel via DISCORDBOT_BULK_DELETE_MESSAGES. Duplicate
IDs are removed before checking the minimum of 2 messages. Requires
Confirm: true and never retries automatically.

```go
func (c *BotClient) PutGuildsOnboarding(ctx context.Context, in PutGuildsOnboardingParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PutGuildsOnboardingParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

PutGuildsOnboarding executes DISCORDBOT_PUT_GUILDS_ONBOARDING (Update guild onboarding configuration).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) ReadChannelHistory(ctx context.Context, req ChannelHistoryRequest) (ChannelHistoryResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req ChannelHistoryRequest`
- **Retornos:** `ChannelHistoryResult`, `error`

ReadChannelHistory paginates DISCORDBOT_LIST_MESSAGES and returns messages in
ascending chronological order (oldest first, sorted by uint64 snowflake).

Note: If the bot lacks the MESSAGE_CONTENT privileged intent (or
READ_MESSAGE_HISTORY permission), Discord may return messages with empty
Content fields even when the call succeeds.

```go
func (c *BotClient) RemoveChannel(ctx context.Context, req DeleteChannelRequest) (ActionResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req DeleteChannelRequest`
- **Retornos:** `ActionResult`, `error`

RemoveChannel permanently deletes a Discord channel via
DISCORDBOT_DELETE_CHANNEL. Requires Confirm: true and never retries
automatically.

```go
func (c *BotClient) RemoveGuild(ctx context.Context, req DeleteGuildRequest) (ActionResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req DeleteGuildRequest`
- **Retornos:** `ActionResult`, `error`

RemoveGuild permanently deletes a Discord server via DISCORDBOT_DELETE_GUILD.
Requires Confirm: true and ConfirmGuildID == GuildID, and never retries
automatically.

```go
func (c *BotClient) ReorderGuildRoles(ctx context.Context, in ReorderGuildRolesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ReorderGuildRolesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ReorderGuildRoles executes DISCORDBOT_REORDER_GUILD_ROLES (Reorder guild roles).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) ReplyMessage(ctx context.Context, req ReplyMessageRequest) (MessageResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req ReplyMessageRequest`
- **Retornos:** `MessageResult`, `error`

ReplyMessage sends a reply to an existing message in a Discord channel as the
bot. By default, neither broadcast/role/user mentions nor the replied user
are notified unless explicitly enabled. Never retried automatically.

```go
func (c *BotClient) SearchGuildMembers(ctx context.Context, in SearchGuildMembersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SearchGuildMembersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SearchGuildMembers executes DISCORDBOT_SEARCH_GUILD_MEMBERS (Search guild members by username or nickname).

```go
func (c *BotClient) SearchGuildMessages(ctx context.Context, in SearchGuildMessagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SearchGuildMessagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SearchGuildMessages executes DISCORDBOT_SEARCH_GUILD_MESSAGES (Search guild messages).

```go
func (c *BotClient) SendDirectMessage(ctx context.Context, req DirectMessageRequest) (DirectMessageResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req DirectMessageRequest`
- **Retornos:** `DirectMessageResult`, `error`

SendDirectMessage opens (or retrieves) a 1-on-1 DM channel with RecipientID
via DISCORDBOT_CREATE_DM and sends the message via DISCORDBOT_CREATE_MESSAGE.
Note: Discord DMs require a custom Discord application; they are unavailable
on the Composio-managed bot. If message sending fails, DMChannelID and both
LogIDs/Raws are returned alongside the error.

```go
func (c *BotClient) SendMessage(ctx context.Context, req SendMessageRequest) (MessageResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req SendMessageRequest`
- **Retornos:** `MessageResult`, `error`

SendMessage sends a message (and/or embeds) to a Discord channel as the bot.
It always sends a safe allowed_mentions payload (no notifications by default,
including <@id> user mentions) and validates text and embed limits before
calling DISCORDBOT_CREATE_MESSAGE once without automatic retries.

```go
func (c *BotClient) SendWebhook(ctx context.Context, req SendWebhookRequest) (WebhookMessageResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req SendWebhookRequest`
- **Retornos:** `WebhookMessageResult`, `error`

SendWebhook executes a Discord webhook via DISCORDBOT_EXECUTE_WEBHOOK with
official host validation, safe allowed_mentions, and strict secret redaction.
Never retried automatically.

```go
func (c *BotClient) SetChannelPermissionOverwrite(ctx context.Context, in SetChannelPermissionOverwriteParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetChannelPermissionOverwriteParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetChannelPermissionOverwrite executes DISCORDBOT_SET_CHANNEL_PERMISSION_OVERWRITE (Modify channel permissions).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) SyncGuildTemplate(ctx context.Context, in SyncGuildTemplateParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SyncGuildTemplateParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SyncGuildTemplate executes DISCORDBOT_SYNC_GUILD_TEMPLATE (Sync guild template).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) TestAuth(ctx context.Context, in TestAuthParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in TestAuthParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

TestAuth executes DISCORDBOT_TEST_AUTH (Test bot token authentication).

```go
func (c *BotClient) TriggerTypingIndicator(ctx context.Context, in TriggerTypingIndicatorParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in TriggerTypingIndicatorParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

TriggerTypingIndicator executes DISCORDBOT_TRIGGER_TYPING_INDICATOR (Trigger typing indicator).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) UnbanUserFromGuild(ctx context.Context, in UnbanUserFromGuildParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UnbanUserFromGuildParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UnbanUserFromGuild executes DISCORDBOT_UNBAN_USER_FROM_GUILD (Unban user from guild).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) UnpinMessage(ctx context.Context, in UnpinMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UnpinMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UnpinMessage executes DISCORDBOT_UNPIN_MESSAGE (Unpin Message).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) UpdateApplication(ctx context.Context, in UpdateApplicationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateApplicationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateApplication executes DISCORDBOT_UPDATE_APPLICATION (Update application).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Discord Bot toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *BotClient) UpdateApplicationCommand(ctx context.Context, in UpdateApplicationCommandParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateApplicationCommandParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateApplicationCommand executes DISCORDBOT_UPDATE_APPLICATION_COMMAND (Update global application command).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Discord Bot toolkit documentation. Prefer [BotClient.UpdateGuildApplicationCommand].

```go
func (c *BotClient) UpdateApplicationUserRoleConnection(ctx context.Context, in UpdateApplicationUserRoleConnectionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateApplicationUserRoleConnectionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateApplicationUserRoleConnection executes DISCORDBOT_UPDATE_APPLICATION_USER_ROLE_CONNECTION (Update user application role connection).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Discord Bot toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *BotClient) UpdateAutoModerationRule(ctx context.Context, in UpdateAutoModerationRuleParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateAutoModerationRuleParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateAutoModerationRule executes DISCORDBOT_UPDATE_AUTO_MODERATION_RULE (Update auto moderation rule).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) UpdateChannel(ctx context.Context, in UpdateChannelParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateChannelParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateChannel executes DISCORDBOT_UPDATE_CHANNEL (Update channel settings).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) UpdateGuild(ctx context.Context, in UpdateGuildParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateGuildParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateGuild executes DISCORDBOT_UPDATE_GUILD (Update guild settings).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) UpdateGuildApplicationCommand(ctx context.Context, in UpdateGuildApplicationCommandParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateGuildApplicationCommandParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateGuildApplicationCommand executes DISCORDBOT_UPDATE_GUILD_APPLICATION_COMMAND (Update guild application command).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) UpdateGuildEmoji(ctx context.Context, in UpdateGuildEmojiParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateGuildEmojiParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateGuildEmoji executes DISCORDBOT_UPDATE_GUILD_EMOJI (Update guild emoji).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) UpdateGuildMember(ctx context.Context, in UpdateGuildMemberParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateGuildMemberParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateGuildMember executes DISCORDBOT_UPDATE_GUILD_MEMBER (Modify guild member details).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) UpdateGuildRole(ctx context.Context, in UpdateGuildRoleParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateGuildRoleParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateGuildRole executes DISCORDBOT_UPDATE_GUILD_ROLE (Modify guild role).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) UpdateGuildScheduledEvent(ctx context.Context, in UpdateGuildScheduledEventParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateGuildScheduledEventParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateGuildScheduledEvent executes DISCORDBOT_UPDATE_GUILD_SCHEDULED_EVENT (Update guild scheduled event).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) UpdateGuildSticker(ctx context.Context, in UpdateGuildStickerParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateGuildStickerParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateGuildSticker executes DISCORDBOT_UPDATE_GUILD_STICKER (Update guild sticker info).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) UpdateGuildTemplate(ctx context.Context, in UpdateGuildTemplateParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateGuildTemplateParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateGuildTemplate executes DISCORDBOT_UPDATE_GUILD_TEMPLATE (Update guild template).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) UpdateGuildWelcomeScreen(ctx context.Context, in UpdateGuildWelcomeScreenParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateGuildWelcomeScreenParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateGuildWelcomeScreen executes DISCORDBOT_UPDATE_GUILD_WELCOME_SCREEN (Update guild welcome screen).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) UpdateGuildWidgetSettings(ctx context.Context, in UpdateGuildWidgetSettingsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateGuildWidgetSettingsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateGuildWidgetSettings executes DISCORDBOT_UPDATE_GUILD_WIDGET_SETTINGS (Update guild widget settings).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) UpdateMessage(ctx context.Context, in UpdateMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateMessage executes DISCORDBOT_UPDATE_MESSAGE (Edit Message).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) UpdateMyApplication(ctx context.Context, in UpdateMyApplicationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateMyApplicationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateMyApplication executes DISCORDBOT_UPDATE_MY_APPLICATION (Update my application).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Discord Bot toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *BotClient) UpdateMyGuildMember(ctx context.Context, in UpdateMyGuildMemberParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateMyGuildMemberParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateMyGuildMember executes DISCORDBOT_UPDATE_MY_GUILD_MEMBER (Update bot's nickname in guild).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) UpdateMyUser(ctx context.Context, in UpdateMyUserParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateMyUserParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateMyUser executes DISCORDBOT_UPDATE_MY_USER (Update current bot user profile).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Discord Bot toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *BotClient) UpdateOriginalWebhookMessage(ctx context.Context, in UpdateOriginalWebhookMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateOriginalWebhookMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateOriginalWebhookMessage executes DISCORDBOT_UPDATE_ORIGINAL_WEBHOOK_MESSAGE (Update original webhook message).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) UpdateSelfVoiceState(ctx context.Context, in UpdateSelfVoiceStateParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateSelfVoiceStateParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateSelfVoiceState executes DISCORDBOT_UPDATE_SELF_VOICE_STATE (Update own voice state).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) UpdateVoiceState(ctx context.Context, in UpdateVoiceStateParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateVoiceStateParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateVoiceState executes DISCORDBOT_UPDATE_VOICE_STATE (Update user voice state).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) UpdateWebhook(ctx context.Context, in UpdateWebhookParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateWebhookParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateWebhook executes DISCORDBOT_UPDATE_WEBHOOK (Update webhook details).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) UpdateWebhookByToken(ctx context.Context, in UpdateWebhookByTokenParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateWebhookByTokenParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateWebhookByToken executes DISCORDBOT_UPDATE_WEBHOOK_BY_TOKEN (Update webhook by token).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) UpdateWebhookMessage(ctx context.Context, in UpdateWebhookMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateWebhookMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateWebhookMessage executes DISCORDBOT_UPDATE_WEBHOOK_MESSAGE (Update webhook message).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *BotClient) Version() string
```

- **Retornos:** `string`

Version returns the active pinned "discordbot" toolkit version.

#### `type BotOption` (named)

```go
type BotOption func(*BotClient) error
```

BotOption configures a [*BotClient] created by [NewBotClient].

**Construtores:**

```go
func WithBotConnectedAccountID(id string) BotOption
```

- **Parâmetros:** `id string`
- **Retornos:** `BotOption`

WithBotConnectedAccountID sets the default Composio connected account ID
(for example, "ca_...") sent with every "discordbot" tool execution.

```go
func WithBotUserID(id string) BotOption
```

- **Parâmetros:** `id string`
- **Retornos:** `BotOption`

WithBotUserID sets the default Composio end-user ID sent with every
"discordbot" tool execution.

```go
func WithBotVersion(version string) BotOption
```

- **Parâmetros:** `version string`
- **Retornos:** `BotOption`

WithBotVersion overrides the pinned Composio "discordbot" toolkit version
(default [DefaultBotVersion]).

#### `type BulkBanMembersRequest` (struct)

```go
type BulkBanMembersRequest struct {
	// GuildID is the server snowflake (required).
	GuildID string
	// UserIDs lists 1 to 200 user snowflakes to ban.
	UserIDs []string
	// DeleteMessageSeconds deletes recent messages (0 to 604800).
	DeleteMessageSeconds *int64
	// Confirm must be true to execute this irreversible bulk ban.
	Confirm bool
}
```

BulkBanMembersRequest configures [BotClient.BulkBanMembers].

**Campos:**

- `GuildID` (`string`): GuildID is the server snowflake (required).
- `UserIDs` (`[]string`): UserIDs lists 1 to 200 user snowflakes to ban.
- `DeleteMessageSeconds` (`*int64`): DeleteMessageSeconds deletes recent messages (0 to 604800).
- `Confirm` (`bool`): Confirm must be true to execute this irreversible bulk ban.

#### `type BulkBanResult` (struct)

```go
type BulkBanResult struct {
	// BannedUsers lists user snowflakes successfully banned by Discord.
	BannedUsers []string
	// FailedUsers lists user snowflakes Discord could not ban.
	FailedUsers []string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the unmodified JSON response payload.
	Raw json.RawMessage
}
```

BulkBanResult holds the per-user outcome of [BotClient.BulkBanMembers].

**Campos:**

- `BannedUsers` (`[]string`): BannedUsers lists user snowflakes successfully banned by Discord.
- `FailedUsers` (`[]string`): FailedUsers lists user snowflakes Discord could not ban.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw holds the unmodified JSON response payload.

**Métodos:**

```go
func (r BulkBanResult) GoString() string
```

- **Retornos:** `string`

GoString implements [fmt.GoStringer] omitting Raw payload bytes.

```go
func (r BulkBanResult) String() string
```

- **Retornos:** `string`

String implements [fmt.Stringer] omitting Raw payload bytes.

#### `type BulkBanUsersFromGuildParams` (struct)

```go
type BulkBanUsersFromGuildParams struct {
	// GuildID: The ID of the guild to ban users from.
	GuildID string `json:"guild_id"`
	// UserIDs: Array of user IDs to ban (maximum 200).
	UserIDs []string `json:"user_ids"`
	// DeleteMessageSeconds: Number of seconds (0-604800) of messages to delete for banned users.
	DeleteMessageSeconds *int64 `json:"delete_message_seconds,omitzero"`
}
```

BulkBanUsersFromGuildParams holds input parameters for [BotClient.BulkBanUsersFromGuild] (DISCORDBOT_BULK_BAN_USERS_FROM_GUILD).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The ID of the guild to ban users from.
- `UserIDs` (`[]string`) — tag ``json:"user_ids"``: UserIDs: Array of user IDs to ban (maximum 200).
- `DeleteMessageSeconds` (`*int64`) — tag ``json:"delete_message_seconds,omitzero"``: DeleteMessageSeconds: Number of seconds (0-604800) of messages to delete for banned users.

#### `type BulkDeleteMessagesParams` (struct)

```go
type BulkDeleteMessagesParams struct {
	// Messages: List of message IDs to delete (2-100).
	Messages []string `json:"messages"`
	// ChannelID: ID of the channel from which to bulk delete messages.
	ChannelID string `json:"channel_id"`
}
```

BulkDeleteMessagesParams holds input parameters for [BotClient.BulkDeleteMessages] (DISCORDBOT_BULK_DELETE_MESSAGES).

**Campos:**

- `Messages` (`[]string`) — tag ``json:"messages"``: Messages: List of message IDs to delete (2-100).
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: ID of the channel from which to bulk delete messages.

#### `type BulkDeleteMessagesRequest` (struct)

```go
type BulkDeleteMessagesRequest struct {
	// ChannelID is the channel snowflake (required).
	ChannelID string
	// MessageIDs lists 2 to 100 message snowflakes, all less than 14 days old.
	MessageIDs []string
	// Confirm must be true to execute this irreversible bulk deletion.
	Confirm bool
}
```

BulkDeleteMessagesRequest configures [BotClient.PurgeMessages].

**Campos:**

- `ChannelID` (`string`): ChannelID is the channel snowflake (required).
- `MessageIDs` (`[]string`): MessageIDs lists 2 to 100 message snowflakes, all less than 14 days old.
- `Confirm` (`bool`): Confirm must be true to execute this irreversible bulk deletion.

#### `type Channel` (struct)

```go
type Channel struct {
	// ID is the channel snowflake string.
	ID string
	// GuildID is the server snowflake string when present.
	GuildID string
	// ParentID is the category or parent channel snowflake when present.
	ParentID string
	// Name is the channel name.
	Name string
	// Type is the Discord channel type integer when present.
	Type *int
	// Position is the channel sort position when present.
	Position *int
}
```

Channel represents a Discord channel with snowflake IDs kept as strings.

**Campos:**

- `ID` (`string`): ID is the channel snowflake string.
- `GuildID` (`string`): GuildID is the server snowflake string when present.
- `ParentID` (`string`): ParentID is the category or parent channel snowflake when present.
- `Name` (`string`): Name is the channel name.
- `Type` (`*int`): Type is the Discord channel type integer when present.
- `Position` (`*int`): Position is the channel sort position when present.

#### `type ChannelHistoryRequest` (struct)

```go
type ChannelHistoryRequest struct {
	// ChannelID is the target channel or thread snowflake (required).
	ChannelID string
	// Before fetches messages older than this message snowflake. Mutually
	// exclusive with After and Around.
	Before string
	// After fetches messages newer than this message snowflake. Mutually
	// exclusive with Before and Around.
	After string
	// Around fetches a single page of messages around this message snowflake.
	// Mutually exclusive with Before and After; MaxPages must be 0 or 1.
	Around string
	// PageSize is the number of messages per page (1 to 100, default 50).
	PageSize int
	// MaxPages bounds the number of API calls (default 10; must be >= 0).
	MaxPages int
	// MaxMessages bounds the total messages returned (0 means unlimited).
	MaxMessages int
}
```

ChannelHistoryRequest configures [BotClient.ReadChannelHistory].

**Campos:**

- `ChannelID` (`string`): ChannelID is the target channel or thread snowflake (required).
- `Before` (`string`): Before fetches messages older than this message snowflake. Mutually
- `After` (`string`): After fetches messages newer than this message snowflake. Mutually
- `Around` (`string`): Around fetches a single page of messages around this message snowflake.
- `PageSize` (`int`): PageSize is the number of messages per page (1 to 100, default 50).
- `MaxPages` (`int`): MaxPages bounds the number of API calls (default 10; must be >= 0).
- `MaxMessages` (`int`): MaxMessages bounds the total messages returned (0 means unlimited).

#### `type ChannelHistoryResult` (struct)

```go
type ChannelHistoryResult struct {
	// ChannelID is the channel snowflake.
	ChannelID string
	// Messages holds the retrieved messages sorted oldest-to-newest by
	// snowflake uint64 value (never float64).
	Messages []Message
	// OldestID is the oldest message snowflake in Messages, if any.
	OldestID string
	// NewestID is the newest message snowflake in Messages, if any.
	NewestID string
	// PagesRead is the number of pages fetched.
	PagesRead int
	// Truncated is true when more pages may exist or MaxMessages cut a page.
	Truncated bool
	// LogIDs lists the Composio execution log IDs for every page.
	LogIDs []string
	// Raws lists the raw JSON payloads for every page.
	Raws []json.RawMessage
}
```

ChannelHistoryResult holds messages read by [BotClient.ReadChannelHistory]
sorted in ascending chronological order (oldest first).

**Campos:**

- `ChannelID` (`string`): ChannelID is the channel snowflake.
- `Messages` (`[]Message`): Messages holds the retrieved messages sorted oldest-to-newest by
- `OldestID` (`string`): OldestID is the oldest message snowflake in Messages, if any.
- `NewestID` (`string`): NewestID is the newest message snowflake in Messages, if any.
- `PagesRead` (`int`): PagesRead is the number of pages fetched.
- `Truncated` (`bool`): Truncated is true when more pages may exist or MaxMessages cut a page.
- `LogIDs` (`[]string`): LogIDs lists the Composio execution log IDs for every page.
- `Raws` (`[]json.RawMessage`): Raws lists the raw JSON payloads for every page.

**Métodos:**

```go
func (r ChannelHistoryResult) GoString() string
```

- **Retornos:** `string`

GoString implements [fmt.GoStringer] omitting message text and Raw payloads.

```go
func (r ChannelHistoryResult) String() string
```

- **Retornos:** `string`

String implements [fmt.Stringer] omitting message text and Raw payloads.

#### `type ChannelListResult` (struct)

```go
type ChannelListResult struct {
	// GuildID is the server snowflake whose channels were listed.
	GuildID string
	// Channels holds all channels returned by DISCORDBOT_LIST_GUILD_CHANNELS.
	Channels []Channel
	// LogIDs lists the Composio execution log IDs in call order.
	LogIDs []string
	// Raws lists the raw JSON payloads in call order.
	Raws []json.RawMessage
}
```

ChannelListResult holds channels returned by [BotClient.ListChannels].

**Campos:**

- `GuildID` (`string`): GuildID is the server snowflake whose channels were listed.
- `Channels` (`[]Channel`): Channels holds all channels returned by DISCORDBOT_LIST_GUILD_CHANNELS.
- `LogIDs` (`[]string`): LogIDs lists the Composio execution log IDs in call order.
- `Raws` (`[]json.RawMessage`): Raws lists the raw JSON payloads in call order.

**Métodos:**

```go
func (r ChannelListResult) GoString() string
```

- **Retornos:** `string`

GoString implements [fmt.GoStringer] omitting Raw payloads.

```go
func (r ChannelListResult) String() string
```

- **Retornos:** `string`

String implements [fmt.Stringer] omitting Raw payloads.

#### `type ConnectedGuildRequest` (struct)

```go
type ConnectedGuildRequest struct {
	// WithCounts fetches approximate member and presence counts via
	// DISCORDBOT_GET_GUILD after resolving the connected guild.
	WithCounts bool
}
```

ConnectedGuildRequest configures [BotClient.ConnectedGuild].

**Campos:**

- `WithCounts` (`bool`): WithCounts fetches approximate member and presence counts via

#### `type CreateApplicationCommandParams` (struct)

```go
type CreateApplicationCommandParams struct {
	// Name: 1-32 character command name.
	Name string `json:"name"`
	// Type: Command type: 1 (CHAT_INPUT, default), 2 (USER), 3 (MESSAGE).
	Type *int64 `json:"type,omitzero"`
	// Options: Array of command option objects (max 25).
	Options []json.RawMessage `json:"options,omitzero"`
	// Description: 1-100 character description for CHAT_INPUT commands.
	Description string `json:"description,omitzero"`
	// DmPermission: Whether the command is available in DMs (global commands only).
	DmPermission *bool `json:"dm_permission,omitzero"`
	// ApplicationID: The unique identifier (snowflake ID) of the Discord application.
	ApplicationID string `json:"application_id"`
	// NameLocalizations: Localization dictionary mapping locale codes to localized names (1-32 chars each).
	NameLocalizations json.RawMessage `json:"name_localizations,omitzero"`
	// DescriptionLocalizations: Localization dictionary mapping locale codes to localized descriptions (1-100 chars each).
	DescriptionLocalizations json.RawMessage `json:"description_localizations,omitzero"`
	// DefaultMemberPermissions: Bitwise permission flags string a member needs.
	DefaultMemberPermissions string `json:"default_member_permissions,omitzero"`
}
```

CreateApplicationCommandParams holds input parameters for [BotClient.CreateApplicationCommand] (DISCORDBOT_CREATE_APPLICATION_COMMAND).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: 1-32 character command name.
- `Type` (`*int64`) — tag ``json:"type,omitzero"``: Type: Command type: 1 (CHAT_INPUT, default), 2 (USER), 3 (MESSAGE).
- `Options` (`[]json.RawMessage`) — tag ``json:"options,omitzero"``: Options: Array of command option objects (max 25).
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: 1-100 character description for CHAT_INPUT commands.
- `DmPermission` (`*bool`) — tag ``json:"dm_permission,omitzero"``: DmPermission: Whether the command is available in DMs (global commands only).
- `ApplicationID` (`string`) — tag ``json:"application_id"``: ApplicationID: The unique identifier (snowflake ID) of the Discord application.
- `NameLocalizations` (`json.RawMessage`) — tag ``json:"name_localizations,omitzero"``: NameLocalizations: Localization dictionary mapping locale codes to localized names (1-32 chars each).
- `DescriptionLocalizations` (`json.RawMessage`) — tag ``json:"description_localizations,omitzero"``: DescriptionLocalizations: Localization dictionary mapping locale codes to localized descriptions (1-100 chars each).
- `DefaultMemberPermissions` (`string`) — tag ``json:"default_member_permissions,omitzero"``: DefaultMemberPermissions: Bitwise permission flags string a member needs.

#### `type CreateAutoModerationRuleParams` (struct)

```go
type CreateAutoModerationRuleParams struct {
	// Name: The name of the rule (1-100 characters).
	Name string `json:"name"`
	// Actions: The actions to execute when the rule is triggered (max 5).
	Actions []json.RawMessage `json:"actions"`
	// Enabled: Whether the rule is enabled.
	Enabled *bool `json:"enabled,omitzero"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild where the rule will be created.
	GuildID string `json:"guild_id"`
	// EventType: The event type: 1=MESSAGE_SEND, 2=MEMBER_UPDATE.
	EventType int64 `json:"event_type"`
	// ExemptRoles: Role IDs not affected by the rule (max 20).
	ExemptRoles []string `json:"exempt_roles,omitzero"`
	// TriggerType: The trigger type: 1=KEYWORD (max 6/guild), 3=SPAM (max 1/guild), 4=KEYWORD_PRESET (max 1/guild), 5=MENTION_SPAM (max 1/guild),...
	TriggerType int64 `json:"trigger_type"`
	// ExemptChannels: Channel IDs not affected by the rule (max 50).
	ExemptChannels []string `json:"exempt_channels,omitzero"`
	// TriggerMetadata: Additional metadata associated with the rule's trigger type.
	TriggerMetadata json.RawMessage `json:"trigger_metadata,omitzero"`
}
```

CreateAutoModerationRuleParams holds input parameters for [BotClient.CreateAutoModerationRule] (DISCORDBOT_CREATE_AUTO_MODERATION_RULE).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: The name of the rule (1-100 characters).
- `Actions` (`[]json.RawMessage`) — tag ``json:"actions"``: Actions: The actions to execute when the rule is triggered (max 5).
- `Enabled` (`*bool`) — tag ``json:"enabled,omitzero"``: Enabled: Whether the rule is enabled.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild where the rule will be created.
- `EventType` (`int64`) — tag ``json:"event_type"``: EventType: The event type: 1=MESSAGE_SEND, 2=MEMBER_UPDATE.
- `ExemptRoles` (`[]string`) — tag ``json:"exempt_roles,omitzero"``: ExemptRoles: Role IDs not affected by the rule (max 20).
- `TriggerType` (`int64`) — tag ``json:"trigger_type"``: TriggerType: The trigger type: 1=KEYWORD (max 6/guild), 3=SPAM (max 1/guild), 4=KEYWORD_PRESET (max 1/guild), 5=MENTION_SPAM (max 1/guild),...
- `ExemptChannels` (`[]string`) — tag ``json:"exempt_channels,omitzero"``: ExemptChannels: Channel IDs not affected by the rule (max 50).
- `TriggerMetadata` (`json.RawMessage`) — tag ``json:"trigger_metadata,omitzero"``: TriggerMetadata: Additional metadata associated with the rule's trigger type.

#### `type CreateChannelInviteParams` (struct)

```go
type CreateChannelInviteParams struct {
	// Unique: If true, do not reuse a similar invite.
	Unique *bool `json:"unique,omitzero"`
	// MaxAge: Duration of invite in seconds before expiry, or 0 for never.
	MaxAge *int64 `json:"max_age,omitzero"`
	// MaxUses: Maximum number of times this invite can be used, or 0 for unlimited.
	MaxUses *int64 `json:"max_uses,omitzero"`
	// Temporary: Whether this invite only grants temporary membership.
	Temporary *bool `json:"temporary,omitzero"`
	// ChannelID: The ID of the channel to create an invite for.
	ChannelID string `json:"channel_id"`
	// TargetType: The type of target for this voice channel invite.
	TargetType *int64 `json:"target_type,omitzero"`
	// TargetUserID: The ID of the user whose stream to display.
	TargetUserID string `json:"target_user_id,omitzero"`
	// TargetApplicationID: The ID of the embedded application to open.
	TargetApplicationID string `json:"target_application_id,omitzero"`
}
```

CreateChannelInviteParams holds input parameters for [BotClient.CreateChannelInvite] (DISCORDBOT_CREATE_CHANNEL_INVITE).

**Campos:**

- `Unique` (`*bool`) — tag ``json:"unique,omitzero"``: Unique: If true, do not reuse a similar invite.
- `MaxAge` (`*int64`) — tag ``json:"max_age,omitzero"``: MaxAge: Duration of invite in seconds before expiry, or 0 for never.
- `MaxUses` (`*int64`) — tag ``json:"max_uses,omitzero"``: MaxUses: Maximum number of times this invite can be used, or 0 for unlimited.
- `Temporary` (`*bool`) — tag ``json:"temporary,omitzero"``: Temporary: Whether this invite only grants temporary membership.
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The ID of the channel to create an invite for.
- `TargetType` (`*int64`) — tag ``json:"target_type,omitzero"``: TargetType: The type of target for this voice channel invite.
- `TargetUserID` (`string`) — tag ``json:"target_user_id,omitzero"``: TargetUserID: The ID of the user whose stream to display.
- `TargetApplicationID` (`string`) — tag ``json:"target_application_id,omitzero"``: TargetApplicationID: The ID of the embedded application to open.

#### `type CreateDMParams` (struct)

```go
type CreateDMParams struct {
	// Nicks: Custom nicknames for users in a group DM.
	Nicks json.RawMessage `json:"nicks,omitzero"`
	// RecipientID: The User ID (snowflake) for a 1-on-1 DM.
	RecipientID string `json:"recipient_id,omitzero"`
	// AccessTokens: OAuth2 access tokens for users in a group DM (1 to 9 others).
	AccessTokens []string `json:"access_tokens,omitzero"`
}
```

CreateDMParams holds input parameters for [BotClient.CreateDM] (DISCORDBOT_CREATE_DM).

**Campos:**

- `Nicks` (`json.RawMessage`) — tag ``json:"nicks,omitzero"``: Nicks: Custom nicknames for users in a group DM.
- `RecipientID` (`string`) — tag ``json:"recipient_id,omitzero"``: RecipientID: The User ID (snowflake) for a 1-on-1 DM.
- `AccessTokens` (`[]string`) — tag ``json:"access_tokens,omitzero"``: AccessTokens: OAuth2 access tokens for users in a group DM (1 to 9 others).

#### `type CreateGuildApplicationCommandParams` (struct)

```go
type CreateGuildApplicationCommandParams struct {
	// Name: 1-32 character command name.
	Name string `json:"name"`
	// Type: Command type: 1 (CHAT_INPUT, default), 2 (USER), 3 (MESSAGE).
	Type *int64 `json:"type,omitzero"`
	// Options: Array of command option objects (max 25).
	Options []json.RawMessage `json:"options,omitzero"`
	// GuildID: The unique identifier (snowflake ID) of the guild.
	GuildID string `json:"guild_id"`
	// Description: 1-100 character description for CHAT_INPUT commands.
	Description string `json:"description,omitzero"`
	// DmPermission: Whether the command is available in DMs.
	DmPermission *bool `json:"dm_permission,omitzero"`
	// ApplicationID: The unique identifier (snowflake ID) of the Discord application.
	ApplicationID string `json:"application_id"`
	// NameLocalizations: Localization dictionary mapping locale codes to localized names.
	NameLocalizations json.RawMessage `json:"name_localizations,omitzero"`
	// DescriptionLocalizations: Localization dictionary mapping locale codes to localized descriptions.
	DescriptionLocalizations json.RawMessage `json:"description_localizations,omitzero"`
	// DefaultMemberPermissions: Bitwise permission flags string.
	DefaultMemberPermissions string `json:"default_member_permissions,omitzero"`
}
```

CreateGuildApplicationCommandParams holds input parameters for [BotClient.CreateGuildApplicationCommand] (DISCORDBOT_CREATE_GUILD_APPLICATION_COMMAND).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: 1-32 character command name.
- `Type` (`*int64`) — tag ``json:"type,omitzero"``: Type: Command type: 1 (CHAT_INPUT, default), 2 (USER), 3 (MESSAGE).
- `Options` (`[]json.RawMessage`) — tag ``json:"options,omitzero"``: Options: Array of command option objects (max 25).
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the guild.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: 1-100 character description for CHAT_INPUT commands.
- `DmPermission` (`*bool`) — tag ``json:"dm_permission,omitzero"``: DmPermission: Whether the command is available in DMs.
- `ApplicationID` (`string`) — tag ``json:"application_id"``: ApplicationID: The unique identifier (snowflake ID) of the Discord application.
- `NameLocalizations` (`json.RawMessage`) — tag ``json:"name_localizations,omitzero"``: NameLocalizations: Localization dictionary mapping locale codes to localized names.
- `DescriptionLocalizations` (`json.RawMessage`) — tag ``json:"description_localizations,omitzero"``: DescriptionLocalizations: Localization dictionary mapping locale codes to localized descriptions.
- `DefaultMemberPermissions` (`string`) — tag ``json:"default_member_permissions,omitzero"``: DefaultMemberPermissions: Bitwise permission flags string.

#### `type CreateGuildChannelParams` (struct)

```go
type CreateGuildChannelParams struct {
	// Name: Channel name (1-100 characters).
	Name string `json:"name"`
	// Nsfw: Whether the channel is age-restricted.
	Nsfw *bool `json:"nsfw,omitzero"`
	// Type: Type of channel (0: GUILD_TEXT, 2: GUILD_VOICE, 4: GUILD_CATEGORY, 5: GUILD_ANNOUNCEMENT, 13: GUILD_STAGE_VOICE, 15: GUILD_FORUM).
	Type *int64 `json:"type,omitzero"`
	// Topic: Channel topic (0-1024 characters for text; 0-4096 for forum/media channels).
	Topic string `json:"topic,omitzero"`
	// Bitrate: Bitrate (in bits) for voice channels (8000-96000; up to 128000 for VIP servers).
	Bitrate *int64 `json:"bitrate,omitzero"`
	// GuildID: ID of the guild (server) to create the channel in.
	GuildID string `json:"guild_id"`
	// Position: Sorting position of the channel.
	Position *int64 `json:"position,omitzero"`
	// ParentID: ID of the parent category for this channel.
	ParentID string `json:"parent_id,omitzero"`
	// RtcRegion: Voice region ID for voice channels (auto if not set).
	RtcRegion string `json:"rtc_region,omitzero"`
	// UserLimit: Maximum users in a voice channel (0 for no limit, 1-99).
	UserLimit *int64 `json:"user_limit,omitzero"`
	// AvailableTags: List of tag objects for forum/media channels (max 20).
	AvailableTags []json.RawMessage `json:"available_tags,omitzero"`
	// DefaultSortOrder: Default sort order for forum posts: 0 for Latest Activity, 1 for Creation Date.
	DefaultSortOrder *int64 `json:"default_sort_order,omitzero"`
	// VideoQualityMode: Camera video quality for voice channels: 1 for auto, 2 for 720p.
	VideoQualityMode *int64 `json:"video_quality_mode,omitzero"`
	// RateLimitPerUser: Slowmode: seconds a user must wait before sending another message (0-21600).
	RateLimitPerUser *int64 `json:"rate_limit_per_user,omitzero"`
	// DefaultForumLayout: Default forum layout: 0 for Not Set, 1 for List View, 2 for Gallery View.
	DefaultForumLayout *int64 `json:"default_forum_layout,omitzero"`
	// PermissionOverwrites: Permission overwrite objects for the channel.
	PermissionOverwrites []json.RawMessage `json:"permission_overwrites,omitzero"`
	// DefaultReactionEmoji: Default reaction emoji for forum/media channels.
	DefaultReactionEmoji json.RawMessage `json:"default_reaction_emoji,omitzero"`
	// DefaultAutoArchiveDuration: Default duration (minutes) for new threads to auto-archive (60, 1440, 4320, 10080).
	DefaultAutoArchiveDuration *int64 `json:"default_auto_archive_duration,omitzero"`
	// DefaultThreadRateLimitPerUser: Initial rate_limit_per_user for new threads in text channels.
	DefaultThreadRateLimitPerUser *int64 `json:"default_thread_rate_limit_per_user,omitzero"`
}
```

CreateGuildChannelParams holds input parameters for [BotClient.CreateGuildChannel] (DISCORDBOT_CREATE_GUILD_CHANNEL).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Channel name (1-100 characters).
- `Nsfw` (`*bool`) — tag ``json:"nsfw,omitzero"``: Nsfw: Whether the channel is age-restricted.
- `Type` (`*int64`) — tag ``json:"type,omitzero"``: Type: Type of channel (0: GUILD_TEXT, 2: GUILD_VOICE, 4: GUILD_CATEGORY, 5: GUILD_ANNOUNCEMENT, 13: GUILD_STAGE_VOICE, 15: GUILD_FORUM).
- `Topic` (`string`) — tag ``json:"topic,omitzero"``: Topic: Channel topic (0-1024 characters for text; 0-4096 for forum/media channels).
- `Bitrate` (`*int64`) — tag ``json:"bitrate,omitzero"``: Bitrate: Bitrate (in bits) for voice channels (8000-96000; up to 128000 for VIP servers).
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: ID of the guild (server) to create the channel in.
- `Position` (`*int64`) — tag ``json:"position,omitzero"``: Position: Sorting position of the channel.
- `ParentID` (`string`) — tag ``json:"parent_id,omitzero"``: ParentID: ID of the parent category for this channel.
- `RtcRegion` (`string`) — tag ``json:"rtc_region,omitzero"``: RtcRegion: Voice region ID for voice channels (auto if not set).
- `UserLimit` (`*int64`) — tag ``json:"user_limit,omitzero"``: UserLimit: Maximum users in a voice channel (0 for no limit, 1-99).
- `AvailableTags` (`[]json.RawMessage`) — tag ``json:"available_tags,omitzero"``: AvailableTags: List of tag objects for forum/media channels (max 20).
- `DefaultSortOrder` (`*int64`) — tag ``json:"default_sort_order,omitzero"``: DefaultSortOrder: Default sort order for forum posts: 0 for Latest Activity, 1 for Creation Date.
- `VideoQualityMode` (`*int64`) — tag ``json:"video_quality_mode,omitzero"``: VideoQualityMode: Camera video quality for voice channels: 1 for auto, 2 for 720p.
- `RateLimitPerUser` (`*int64`) — tag ``json:"rate_limit_per_user,omitzero"``: RateLimitPerUser: Slowmode: seconds a user must wait before sending another message (0-21600).
- `DefaultForumLayout` (`*int64`) — tag ``json:"default_forum_layout,omitzero"``: DefaultForumLayout: Default forum layout: 0 for Not Set, 1 for List View, 2 for Gallery View.
- `PermissionOverwrites` (`[]json.RawMessage`) — tag ``json:"permission_overwrites,omitzero"``: PermissionOverwrites: Permission overwrite objects for the channel.
- `DefaultReactionEmoji` (`json.RawMessage`) — tag ``json:"default_reaction_emoji,omitzero"``: DefaultReactionEmoji: Default reaction emoji for forum/media channels.
- `DefaultAutoArchiveDuration` (`*int64`) — tag ``json:"default_auto_archive_duration,omitzero"``: DefaultAutoArchiveDuration: Default duration (minutes) for new threads to auto-archive (60, 1440, 4320, 10080).
- `DefaultThreadRateLimitPerUser` (`*int64`) — tag ``json:"default_thread_rate_limit_per_user,omitzero"``: DefaultThreadRateLimitPerUser: Initial rate_limit_per_user for new threads in text channels.

#### `type CreateGuildEmojiParams` (struct)

```go
type CreateGuildEmojiParams struct {
	// Name: The name for the new emoji.
	Name string `json:"name"`
	// Image: The base64 encoded image data for the emoji.
	Image string `json:"image"`
	// Roles: An array of role IDs to which this emoji will be restricted.
	Roles []string `json:"roles,omitzero"`
	// GuildID: The ID of the Discord guild (server) where the emoji will be created.
	GuildID string `json:"guild_id"`
}
```

CreateGuildEmojiParams holds input parameters for [BotClient.CreateGuildEmoji] (DISCORDBOT_CREATE_GUILD_EMOJI).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: The name for the new emoji.
- `Image` (`string`) — tag ``json:"image"``: Image: The base64 encoded image data for the emoji.
- `Roles` (`[]string`) — tag ``json:"roles,omitzero"``: Roles: An array of role IDs to which this emoji will be restricted.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The ID of the Discord guild (server) where the emoji will be created.

#### `type CreateGuildFromTemplateParams` (struct)

```go
type CreateGuildFromTemplateParams struct {
	// Icon: Data URI scheme (e.g., 'data:image/png;base64,...') for the guild's 128x128 icon.
	Icon string `json:"icon,omitzero"`
	// Name: Name for the new guild (2-100 characters).
	Name string `json:"name"`
	// TemplateCode: The unique code of the guild template to use.
	TemplateCode string `json:"template_code"`
}
```

CreateGuildFromTemplateParams holds input parameters for [BotClient.CreateGuildFromTemplate] (DISCORDBOT_CREATE_GUILD_FROM_TEMPLATE).

**Campos:**

- `Icon` (`string`) — tag ``json:"icon,omitzero"``: Icon: Data URI scheme (e.g., 'data:image/png;base64,...') for the guild's 128x128 icon.
- `Name` (`string`) — tag ``json:"name"``: Name: Name for the new guild (2-100 characters).
- `TemplateCode` (`string`) — tag ``json:"template_code"``: TemplateCode: The unique code of the guild template to use.

#### `type CreateGuildParams` (struct)

```go
type CreateGuildParams struct {
	// Icon: Base64 encoded 128x128 image (JPEG, PNG, or GIF) for the guild icon.
	Icon string `json:"icon,omitzero"`
	// Name: The name of the guild (2-100 characters).
	Name string `json:"name"`
	// Roles: Array of role objects for the new guild.
	Roles []json.RawMessage `json:"roles,omitzero"`
	// Region: Voice region ID (deprecated; handled automatically by Discord).
	Region string `json:"region,omitzero"`
	// Channels: Array of channel objects for the new guild.
	Channels []json.RawMessage `json:"channels,omitzero"`
	// AfkTimeout: AFK timeout in seconds (60, 300, 900, 1800, 3600).
	AfkTimeout *int64 `json:"afk_timeout,omitzero"`
	// Description: The description for the guild.
	Description string `json:"description,omitzero"`
	// AfkChannelID: The ID of the channel to which AFK users are moved.
	AfkChannelID string `json:"afk_channel_id,omitzero"`
	// PreferredLocale: The preferred locale for a Community guild.
	PreferredLocale string `json:"preferred_locale,omitzero"`
	// SystemChannelID: The ID of the channel where guild system messages are posted.
	SystemChannelID string `json:"system_channel_id,omitzero"`
	// VerificationLevel: Verification level (0: None, 1: Low, 2: Medium, 3: High, 4: Highest).
	VerificationLevel *int64 `json:"verification_level,omitzero"`
	// SystemChannelFlags: Bitwise value of system channel flags that control which system messages are sent.
	SystemChannelFlags *int64 `json:"system_channel_flags,omitzero"`
	// ExplicitContentFilter: Explicit content filter level (0: Disabled, 1: Members without roles, 2: All members).
	ExplicitContentFilter *int64 `json:"explicit_content_filter,omitzero"`
	// DefaultMessageNotifications: Default message notification level (0: All Messages, 1: Only @mentions).
	DefaultMessageNotifications *int64 `json:"default_message_notifications,omitzero"`
}
```

CreateGuildParams holds input parameters for [BotClient.CreateGuild] (DISCORDBOT_CREATE_GUILD).

**Campos:**

- `Icon` (`string`) — tag ``json:"icon,omitzero"``: Icon: Base64 encoded 128x128 image (JPEG, PNG, or GIF) for the guild icon.
- `Name` (`string`) — tag ``json:"name"``: Name: The name of the guild (2-100 characters).
- `Roles` (`[]json.RawMessage`) — tag ``json:"roles,omitzero"``: Roles: Array of role objects for the new guild.
- `Region` (`string`) — tag ``json:"region,omitzero"``: Region: Voice region ID (deprecated; handled automatically by Discord).
- `Channels` (`[]json.RawMessage`) — tag ``json:"channels,omitzero"``: Channels: Array of channel objects for the new guild.
- `AfkTimeout` (`*int64`) — tag ``json:"afk_timeout,omitzero"``: AfkTimeout: AFK timeout in seconds (60, 300, 900, 1800, 3600).
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: The description for the guild.
- `AfkChannelID` (`string`) — tag ``json:"afk_channel_id,omitzero"``: AfkChannelID: The ID of the channel to which AFK users are moved.
- `PreferredLocale` (`string`) — tag ``json:"preferred_locale,omitzero"``: PreferredLocale: The preferred locale for a Community guild.
- `SystemChannelID` (`string`) — tag ``json:"system_channel_id,omitzero"``: SystemChannelID: The ID of the channel where guild system messages are posted.
- `VerificationLevel` (`*int64`) — tag ``json:"verification_level,omitzero"``: VerificationLevel: Verification level (0: None, 1: Low, 2: Medium, 3: High, 4: Highest).
- `SystemChannelFlags` (`*int64`) — tag ``json:"system_channel_flags,omitzero"``: SystemChannelFlags: Bitwise value of system channel flags that control which system messages are sent.
- `ExplicitContentFilter` (`*int64`) — tag ``json:"explicit_content_filter,omitzero"``: ExplicitContentFilter: Explicit content filter level (0: Disabled, 1: Members without roles, 2: All members).
- `DefaultMessageNotifications` (`*int64`) — tag ``json:"default_message_notifications,omitzero"``: DefaultMessageNotifications: Default message notification level (0: All Messages, 1: Only @mentions).

#### `type CreateGuildRoleParams` (struct)

```go
type CreateGuildRoleParams struct {
	// Icon: Hash of a custom image for the role's icon.
	Icon string `json:"icon,omitzero"`
	// Name: Name for the new role.
	Name string `json:"name,omitzero"`
	// Color: RGB color value for the role as an integer (e.g., red is 16711680).
	Color *int64 `json:"color,omitzero"`
	// Hoist: If true, displays the role separately in the member list.
	Hoist *bool `json:"hoist,omitzero"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild where the role will be created.
	GuildID string `json:"guild_id"`
	// Mentionable: If true, this role can be mentioned by others.
	Mentionable *bool `json:"mentionable,omitzero"`
	// Permissions: Bitwise integer for role permissions combined from Discord permission flags.
	Permissions string `json:"permissions,omitzero"`
	// UnicodeEmoji: Standard Unicode emoji for the role's icon.
	UnicodeEmoji string `json:"unicode_emoji,omitzero"`
}
```

CreateGuildRoleParams holds input parameters for [BotClient.CreateGuildRole] (DISCORDBOT_CREATE_GUILD_ROLE).

**Campos:**

- `Icon` (`string`) — tag ``json:"icon,omitzero"``: Icon: Hash of a custom image for the role's icon.
- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: Name for the new role.
- `Color` (`*int64`) — tag ``json:"color,omitzero"``: Color: RGB color value for the role as an integer (e.g., red is 16711680).
- `Hoist` (`*bool`) — tag ``json:"hoist,omitzero"``: Hoist: If true, displays the role separately in the member list.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild where the role will be created.
- `Mentionable` (`*bool`) — tag ``json:"mentionable,omitzero"``: Mentionable: If true, this role can be mentioned by others.
- `Permissions` (`string`) — tag ``json:"permissions,omitzero"``: Permissions: Bitwise integer for role permissions combined from Discord permission flags.
- `UnicodeEmoji` (`string`) — tag ``json:"unicode_emoji,omitzero"``: UnicodeEmoji: Standard Unicode emoji for the role's icon.

#### `type CreateGuildScheduledEventParams` (struct)

```go
type CreateGuildScheduledEventParams struct {
	// Name: The name of the scheduled event (1-100 characters).
	Name string `json:"name"`
	// Image: The cover image as a base64 data URI (e.g., 'data:image/png;base64,...').
	Image string `json:"image,omitzero"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild where the event will be created.
	GuildID string `json:"guild_id"`
	// ChannelID: The channel ID where the event will be hosted.
	ChannelID string `json:"channel_id,omitzero"`
	// Description: The description of the scheduled event (1-1000 characters).
	Description string `json:"description,omitzero"`
	// EntityType: The entity type: 1=STAGE_INSTANCE, 2=VOICE, 3=EXTERNAL.
	EntityType int64 `json:"entity_type"`
	// PrivacyLevel: The privacy level of the event.
	PrivacyLevel *int64 `json:"privacy_level,omitzero"`
	// EntityMetadata: Additional metadata for the guild scheduled event.
	EntityMetadata json.RawMessage `json:"entity_metadata,omitzero"`
	// ScheduledEndTime: The time the event will end (ISO8601 timestamp).
	ScheduledEndTime string `json:"scheduled_end_time,omitzero"`
	// ScheduledStartTime: The time the event will start (ISO8601 timestamp, e.g., '2024-12-31T20:00:00').
	ScheduledStartTime string `json:"scheduled_start_time"`
}
```

CreateGuildScheduledEventParams holds input parameters for [BotClient.CreateGuildScheduledEvent] (DISCORDBOT_CREATE_GUILD_SCHEDULED_EVENT).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: The name of the scheduled event (1-100 characters).
- `Image` (`string`) — tag ``json:"image,omitzero"``: Image: The cover image as a base64 data URI (e.g., 'data:image/png;base64,...').
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild where the event will be created.
- `ChannelID` (`string`) — tag ``json:"channel_id,omitzero"``: ChannelID: The channel ID where the event will be hosted.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: The description of the scheduled event (1-1000 characters).
- `EntityType` (`int64`) — tag ``json:"entity_type"``: EntityType: The entity type: 1=STAGE_INSTANCE, 2=VOICE, 3=EXTERNAL.
- `PrivacyLevel` (`*int64`) — tag ``json:"privacy_level,omitzero"``: PrivacyLevel: The privacy level of the event.
- `EntityMetadata` (`json.RawMessage`) — tag ``json:"entity_metadata,omitzero"``: EntityMetadata: Additional metadata for the guild scheduled event.
- `ScheduledEndTime` (`string`) — tag ``json:"scheduled_end_time,omitzero"``: ScheduledEndTime: The time the event will end (ISO8601 timestamp).
- `ScheduledStartTime` (`string`) — tag ``json:"scheduled_start_time"``: ScheduledStartTime: The time the event will start (ISO8601 timestamp, e.g., '2024-12-31T20:00:00').

#### `type CreateGuildStickerParams` (struct)

```go
type CreateGuildStickerParams struct {
	// File: Sticker file to upload (PNG, APNG, GIF, or Lottie JSON, max 512KB).
	File json.RawMessage `json:"file"`
	// Name: Name of the sticker (2-30 characters).
	Name string `json:"name"`
	// Tags: Autocomplete suggestion tags (comma-separated, max 200 characters) for the sticker; corresponds to the Discord emoji name.
	Tags string `json:"tags"`
	// GuildID: ID of the guild to create the sticker for.
	GuildID string `json:"guild_id"`
	// Description: Description for the sticker (empty or 2-100 characters).
	Description string `json:"description,omitzero"`
}
```

CreateGuildStickerParams holds input parameters for [BotClient.CreateGuildSticker] (DISCORDBOT_CREATE_GUILD_STICKER).

**Campos:**

- `File` (`json.RawMessage`) — tag ``json:"file"``: File: Sticker file to upload (PNG, APNG, GIF, or Lottie JSON, max 512KB).
- `Name` (`string`) — tag ``json:"name"``: Name: Name of the sticker (2-30 characters).
- `Tags` (`string`) — tag ``json:"tags"``: Tags: Autocomplete suggestion tags (comma-separated, max 200 characters) for the sticker; corresponds to the Discord emoji name.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: ID of the guild to create the sticker for.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Description for the sticker (empty or 2-100 characters).

#### `type CreateGuildTemplateParams` (struct)

```go
type CreateGuildTemplateParams struct {
	// Name: Name for the new guild template (1-100 characters).
	Name string `json:"name"`
	// GuildID: ID of the existing guild from which to create the template.
	GuildID string `json:"guild_id"`
	// Description: Optional description for the guild template (0-120 characters).
	Description string `json:"description,omitzero"`
}
```

CreateGuildTemplateParams holds input parameters for [BotClient.CreateGuildTemplate] (DISCORDBOT_CREATE_GUILD_TEMPLATE).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name for the new guild template (1-100 characters).
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: ID of the existing guild from which to create the template.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Optional description for the guild template (0-120 characters).

#### `type CreateInteractionResponseParams` (struct)

```go
type CreateInteractionResponseParams struct {
	// Data: Data payload for an interaction callback response.
	Data json.RawMessage `json:"data,omitzero"`
	// Type: Type of response: 1 (Pong), 4 (ChannelMessageWithSource), 5 (DeferredChannelMessageWithSource), 6 (DeferredMessageUpdate), 7...
	Type int64 `json:"type"`
	// InteractionID: ID of the originating user interaction (e.g., slash command, button).
	InteractionID string `json:"interaction_id"`
	// InteractionToken: Temporary token for responding to the interaction, valid for 15 minutes.
	InteractionToken string `json:"interaction_token"`
}
```

CreateInteractionResponseParams holds input parameters for [BotClient.CreateInteractionResponse] (DISCORDBOT_CREATE_INTERACTION_RESPONSE).

**Campos:**

- `Data` (`json.RawMessage`) — tag ``json:"data,omitzero"``: Data: Data payload for an interaction callback response.
- `Type` (`int64`) — tag ``json:"type"``: Type: Type of response: 1 (Pong), 4 (ChannelMessageWithSource), 5 (DeferredChannelMessageWithSource), 6 (DeferredMessageUpdate), 7...
- `InteractionID` (`string`) — tag ``json:"interaction_id"``: InteractionID: ID of the originating user interaction (e.g., slash command, button).
- `InteractionToken` (`string`) — tag ``json:"interaction_token"``: InteractionToken: Temporary token for responding to the interaction, valid for 15 minutes.

#### `type CreateMessageParams` (struct)

```go
type CreateMessageParams struct {
	// Tts: Whether this is a text-to-speech message.
	Tts *bool `json:"tts,omitzero"`
	// Flags: Message flags (e.g., 4 for SUPPRESS_EMBEDS, 64 for EPHEMERAL).
	Flags *int64 `json:"flags,omitzero"`
	// Embeds: Up to 10 embed objects.
	Embeds []json.RawMessage `json:"embeds,omitzero"`
	// Content: Message text content (max 2000 characters).
	Content string `json:"content,omitzero"`
	// ChannelID: ID of the channel to send the message to.
	ChannelID string `json:"channel_id"`
	// Components: Up to 5 action rows of interactive components (buttons, select menus).
	Components []json.RawMessage `json:"components,omitzero"`
	// StickerIDs: Up to 3 sticker IDs accessible to the bot.
	StickerIDs []string `json:"sticker_ids,omitzero"`
	// AllowedMentions: Controls which mentions in content trigger notifications.
	AllowedMentions json.RawMessage `json:"allowed_mentions,omitzero"`
	// MessageReference: Reference for replying to a message.
	MessageReference json.RawMessage `json:"message_reference,omitzero"`
}
```

CreateMessageParams holds input parameters for [BotClient.CreateMessage] (DISCORDBOT_CREATE_MESSAGE).

**Campos:**

- `Tts` (`*bool`) — tag ``json:"tts,omitzero"``: Tts: Whether this is a text-to-speech message.
- `Flags` (`*int64`) — tag ``json:"flags,omitzero"``: Flags: Message flags (e.g., 4 for SUPPRESS_EMBEDS, 64 for EPHEMERAL).
- `Embeds` (`[]json.RawMessage`) — tag ``json:"embeds,omitzero"``: Embeds: Up to 10 embed objects.
- `Content` (`string`) — tag ``json:"content,omitzero"``: Content: Message text content (max 2000 characters).
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: ID of the channel to send the message to.
- `Components` (`[]json.RawMessage`) — tag ``json:"components,omitzero"``: Components: Up to 5 action rows of interactive components (buttons, select menus).
- `StickerIDs` (`[]string`) — tag ``json:"sticker_ids,omitzero"``: StickerIDs: Up to 3 sticker IDs accessible to the bot.
- `AllowedMentions` (`json.RawMessage`) — tag ``json:"allowed_mentions,omitzero"``: AllowedMentions: Controls which mentions in content trigger notifications.
- `MessageReference` (`json.RawMessage`) — tag ``json:"message_reference,omitzero"``: MessageReference: Reference for replying to a message.

#### `type CreateStageInstanceParams` (struct)

```go
type CreateStageInstanceParams struct {
	// Topic: The topic/title of the Stage instance (1-120 characters).
	Topic string `json:"topic"`
	// ChannelID: The ID of the Stage channel (type 13) where the Stage instance will be created.
	ChannelID string `json:"channel_id"`
	// PrivacyLevel: The privacy level: 2 for GUILD_ONLY.
	PrivacyLevel *int64 `json:"privacy_level,omitzero"`
	// SendStartNotification: Whether to send a notification to @everyone when the Stage starts.
	SendStartNotification *bool `json:"send_start_notification,omitzero"`
}
```

CreateStageInstanceParams holds input parameters for [BotClient.CreateStageInstance] (DISCORDBOT_CREATE_STAGE_INSTANCE).

**Campos:**

- `Topic` (`string`) — tag ``json:"topic"``: Topic: The topic/title of the Stage instance (1-120 characters).
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The ID of the Stage channel (type 13) where the Stage instance will be created.
- `PrivacyLevel` (`*int64`) — tag ``json:"privacy_level,omitzero"``: PrivacyLevel: The privacy level: 2 for GUILD_ONLY.
- `SendStartNotification` (`*bool`) — tag ``json:"send_start_notification,omitzero"``: SendStartNotification: Whether to send a notification to @everyone when the Stage starts.

#### `type CreateThreadFromMessageParams` (struct)

```go
type CreateThreadFromMessageParams struct {
	// Name: The name for the new thread (1-100 characters).
	Name string `json:"name"`
	// ChannelID: The ID of the channel containing the message to create a thread from.
	ChannelID string `json:"channel_id"`
	// MessageID: The ID of the message to create the thread from.
	MessageID string `json:"message_id"`
	// RateLimitPerUser: Seconds a user must wait before sending another message in the thread (0-21600).
	RateLimitPerUser *int64 `json:"rate_limit_per_user,omitzero"`
	// AutoArchiveDuration: Duration in minutes to automatically archive the thread after inactivity.
	AutoArchiveDuration *int64 `json:"auto_archive_duration,omitzero"`
}
```

CreateThreadFromMessageParams holds input parameters for [BotClient.CreateThreadFromMessage] (DISCORDBOT_CREATE_THREAD_FROM_MESSAGE).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: The name for the new thread (1-100 characters).
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The ID of the channel containing the message to create a thread from.
- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID: The ID of the message to create the thread from.
- `RateLimitPerUser` (`*int64`) — tag ``json:"rate_limit_per_user,omitzero"``: RateLimitPerUser: Seconds a user must wait before sending another message in the thread (0-21600).
- `AutoArchiveDuration` (`*int64`) — tag ``json:"auto_archive_duration,omitzero"``: AutoArchiveDuration: Duration in minutes to automatically archive the thread after inactivity.

#### `type CreateThreadParams` (struct)

```go
type CreateThreadParams struct {
	// Name: The name of the thread (1-100 characters).
	Name string `json:"name"`
	// Type: The type of thread to create.
	Type *int64 `json:"type,omitzero"`
	// Message: The initial message to send in the thread.
	Message json.RawMessage `json:"message,omitzero"`
	// Invitable: Whether non-moderators can add other non-moderators to the thread.
	Invitable *bool `json:"invitable,omitzero"`
	// ChannelID: The ID of the channel in which the new thread will be created.
	ChannelID string `json:"channel_id"`
	// AppliedTags: Array of tag IDs to apply to the thread.
	AppliedTags []string `json:"applied_tags,omitzero"`
	// RateLimitPerUser: Seconds a user must wait before sending another message (0-21600).
	RateLimitPerUser *int64 `json:"rate_limit_per_user,omitzero"`
	// AutoArchiveDuration: Duration in minutes to automatically archive the thread after inactivity.
	AutoArchiveDuration *int64 `json:"auto_archive_duration,omitzero"`
}
```

CreateThreadParams holds input parameters for [BotClient.CreateThread] (DISCORDBOT_CREATE_THREAD).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: The name of the thread (1-100 characters).
- `Type` (`*int64`) — tag ``json:"type,omitzero"``: Type: The type of thread to create.
- `Message` (`json.RawMessage`) — tag ``json:"message,omitzero"``: Message: The initial message to send in the thread.
- `Invitable` (`*bool`) — tag ``json:"invitable,omitzero"``: Invitable: Whether non-moderators can add other non-moderators to the thread.
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The ID of the channel in which the new thread will be created.
- `AppliedTags` (`[]string`) — tag ``json:"applied_tags,omitzero"``: AppliedTags: Array of tag IDs to apply to the thread.
- `RateLimitPerUser` (`*int64`) — tag ``json:"rate_limit_per_user,omitzero"``: RateLimitPerUser: Seconds a user must wait before sending another message (0-21600).
- `AutoArchiveDuration` (`*int64`) — tag ``json:"auto_archive_duration,omitzero"``: AutoArchiveDuration: Duration in minutes to automatically archive the thread after inactivity.

#### `type CreateThreadRequest` (struct)

```go
type CreateThreadRequest struct {
	// ChannelID is the parent channel snowflake (required).
	ChannelID string
	// Name is the thread title (required, 1 to 100 Unicode code points).
	Name string
	// MessageID creates the thread from an existing message using
	// DISCORDBOT_CREATE_THREAD_FROM_MESSAGE when non-empty. Mutually exclusive
	// with Type, Invitable, AppliedTags, and InitialMessage.
	MessageID string
	// Type selects the thread channel type when MessageID is empty:
	// 10 (announcement), 11 (public), or 12 (private).
	Type int
	// AutoArchiveMinutes sets inactivity auto-archive duration: 60, 1440, 4320,
	// or 10080. Zero leaves the channel default.
	AutoArchiveMinutes int
	// SlowmodeSeconds sets rate_limit_per_user (0 to 21600). Nil omits the field.
	SlowmodeSeconds *int64
	// Invitable allows non-moderators to add others. Only valid for private
	// threads (Type == 12).
	Invitable *bool
	// AppliedTags attaches forum/media tag snowflakes. Only valid when
	// MessageID is empty.
	AppliedTags []string
	// InitialMessage sends the opening post in forum/media channels. Only valid
	// when MessageID is empty.
	InitialMessage *ThreadInitialMessage
}
```

CreateThreadRequest configures [BotClient.OpenThread].

**Campos:**

- `ChannelID` (`string`): ChannelID is the parent channel snowflake (required).
- `Name` (`string`): Name is the thread title (required, 1 to 100 Unicode code points).
- `MessageID` (`string`): MessageID creates the thread from an existing message using
- `Type` (`int`): Type selects the thread channel type when MessageID is empty:
- `AutoArchiveMinutes` (`int`): AutoArchiveMinutes sets inactivity auto-archive duration: 60, 1440, 4320,
- `SlowmodeSeconds` (`*int64`): SlowmodeSeconds sets rate_limit_per_user (0 to 21600). Nil omits the field.
- `Invitable` (`*bool`): Invitable allows non-moderators to add others. Only valid for private
- `AppliedTags` (`[]string`): AppliedTags attaches forum/media tag snowflakes. Only valid when
- `InitialMessage` (`*ThreadInitialMessage`): InitialMessage sends the opening post in forum/media channels. Only valid

#### `type CreateWebhookParams` (struct)

```go
type CreateWebhookParams struct {
	// Name: Name for the webhook (1-80 characters).
	Name string `json:"name"`
	// Avatar: Base64-encoded image data URI for the webhook avatar (e.g.
	Avatar string `json:"avatar,omitzero"`
	// ChannelID: The ID of the channel to create the webhook in.
	ChannelID string `json:"channel_id"`
}
```

CreateWebhookParams holds input parameters for [BotClient.CreateWebhook] (DISCORDBOT_CREATE_WEBHOOK).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name for the webhook (1-80 characters).
- `Avatar` (`string`) — tag ``json:"avatar,omitzero"``: Avatar: Base64-encoded image data URI for the webhook avatar (e.g.
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The ID of the channel to create the webhook in.

#### `type CrosspostMessageParams` (struct)

```go
type CrosspostMessageParams struct {
	// ChannelID: ID of the announcement channel containing the message to crosspost.
	ChannelID string `json:"channel_id"`
	// MessageID: ID of the message to crosspost to all following channels.
	MessageID string `json:"message_id"`
}
```

CrosspostMessageParams holds input parameters for [BotClient.CrosspostMessage] (DISCORDBOT_CROSSPOST_MESSAGE).

**Campos:**

- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: ID of the announcement channel containing the message to crosspost.
- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID: ID of the message to crosspost to all following channels.

#### `type DeleteAllMessageReactionsByEmojiParams` (struct)

```go
type DeleteAllMessageReactionsByEmojiParams struct {
	// Emoji: Emoji to remove all reactions for.
	Emoji string `json:"emoji"`
	// ChannelID: ID of the channel containing the message.
	ChannelID string `json:"channel_id"`
	// MessageID: ID of the message to remove reactions from.
	MessageID string `json:"message_id"`
}
```

DeleteAllMessageReactionsByEmojiParams holds input parameters for [BotClient.DeleteAllMessageReactionsByEmoji] (DISCORDBOT_DELETE_ALL_MESSAGE_REACTIONS_BY_EMOJI).

**Campos:**

- `Emoji` (`string`) — tag ``json:"emoji"``: Emoji: Emoji to remove all reactions for.
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: ID of the channel containing the message.
- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID: ID of the message to remove reactions from.

#### `type DeleteAllMessageReactionsParams` (struct)

```go
type DeleteAllMessageReactionsParams struct {
	// ChannelID: ID of the channel containing the message.
	ChannelID string `json:"channel_id"`
	// MessageID: ID of the message to remove all reactions from.
	MessageID string `json:"message_id"`
}
```

DeleteAllMessageReactionsParams holds input parameters for [BotClient.DeleteAllMessageReactions] (DISCORDBOT_DELETE_ALL_MESSAGE_REACTIONS).

**Campos:**

- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: ID of the channel containing the message.
- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID: ID of the message to remove all reactions from.

#### `type DeleteApplicationCommandParams` (struct)

```go
type DeleteApplicationCommandParams struct {
	// CommandID: The unique identifier (snowflake ID) of the command to permanently delete.
	CommandID string `json:"command_id"`
	// ApplicationID: The unique identifier (snowflake ID) of the Discord application that owns the command.
	ApplicationID string `json:"application_id"`
}
```

DeleteApplicationCommandParams holds input parameters for [BotClient.DeleteApplicationCommand] (DISCORDBOT_DELETE_APPLICATION_COMMAND).

**Campos:**

- `CommandID` (`string`) — tag ``json:"command_id"``: CommandID: The unique identifier (snowflake ID) of the command to permanently delete.
- `ApplicationID` (`string`) — tag ``json:"application_id"``: ApplicationID: The unique identifier (snowflake ID) of the Discord application that owns the command.

#### `type DeleteAutoModerationRuleParams` (struct)

```go
type DeleteAutoModerationRuleParams struct {
	// RuleID: The unique identifier (snowflake ID) of the auto moderation rule to delete.
	RuleID string `json:"rule_id"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild containing the rule.
	GuildID string `json:"guild_id"`
}
```

DeleteAutoModerationRuleParams holds input parameters for [BotClient.DeleteAutoModerationRule] (DISCORDBOT_DELETE_AUTO_MODERATION_RULE).

**Campos:**

- `RuleID` (`string`) — tag ``json:"rule_id"``: RuleID: The unique identifier (snowflake ID) of the auto moderation rule to delete.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild containing the rule.

#### `type DeleteChannelParams` (struct)

```go
type DeleteChannelParams struct {
	// ChannelID: The unique identifier of the Discord channel to be deleted.
	ChannelID string `json:"channel_id"`
}
```

DeleteChannelParams holds input parameters for [BotClient.DeleteChannel] (DISCORDBOT_DELETE_CHANNEL).

**Campos:**

- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The unique identifier of the Discord channel to be deleted.

#### `type DeleteChannelPermissionOverwriteParams` (struct)

```go
type DeleteChannelPermissionOverwriteParams struct {
	// ChannelID: ID of the Discord guild channel from which the permission overwrite will be removed.
	ChannelID string `json:"channel_id"`
	// OverwriteID: ID of the user or role whose permission overwrite will be deleted from the channel.
	OverwriteID string `json:"overwrite_id"`
}
```

DeleteChannelPermissionOverwriteParams holds input parameters for [BotClient.DeleteChannelPermissionOverwrite] (DISCORDBOT_DELETE_CHANNEL_PERMISSION_OVERWRITE).

**Campos:**

- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: ID of the Discord guild channel from which the permission overwrite will be removed.
- `OverwriteID` (`string`) — tag ``json:"overwrite_id"``: OverwriteID: ID of the user or role whose permission overwrite will be deleted from the channel.

#### `type DeleteChannelRequest` (struct)

```go
type DeleteChannelRequest struct {
	// ChannelID is the channel snowflake to permanently delete (required).
	ChannelID string
	// Confirm must be true to execute this irreversible deletion.
	Confirm bool
}
```

DeleteChannelRequest configures [BotClient.RemoveChannel].

**Campos:**

- `ChannelID` (`string`): ChannelID is the channel snowflake to permanently delete (required).
- `Confirm` (`bool`): Confirm must be true to execute this irreversible deletion.

#### `type DeleteGroupDMUserParams` (struct)

```go
type DeleteGroupDMUserParams struct {
	// UserID: The unique identifier of the user to be removed from the group DM channel.
	UserID string `json:"user_id"`
	// ChannelID: The unique identifier of the group DM channel from which the user will be removed.
	ChannelID string `json:"channel_id"`
}
```

DeleteGroupDMUserParams holds input parameters for [BotClient.DeleteGroupDMUser] (DISCORDBOT_DELETE_GROUP_DM_USER).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The unique identifier of the user to be removed from the group DM channel.
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The unique identifier of the group DM channel from which the user will be removed.

#### `type DeleteGuildApplicationCommandParams` (struct)

```go
type DeleteGuildApplicationCommandParams struct {
	// GuildID: The unique identifier (snowflake ID) of the guild.
	GuildID string `json:"guild_id"`
	// CommandID: The unique identifier (snowflake ID) of the command to permanently delete.
	CommandID string `json:"command_id"`
	// ApplicationID: The unique identifier (snowflake ID) of the Discord application.
	ApplicationID string `json:"application_id"`
}
```

DeleteGuildApplicationCommandParams holds input parameters for [BotClient.DeleteGuildApplicationCommand] (DISCORDBOT_DELETE_GUILD_APPLICATION_COMMAND).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the guild.
- `CommandID` (`string`) — tag ``json:"command_id"``: CommandID: The unique identifier (snowflake ID) of the command to permanently delete.
- `ApplicationID` (`string`) — tag ``json:"application_id"``: ApplicationID: The unique identifier (snowflake ID) of the Discord application.

#### `type DeleteGuildEmojiParams` (struct)

```go
type DeleteGuildEmojiParams struct {
	// EmojiID: The unique identifier of the custom emoji to be deleted from the guild.
	EmojiID string `json:"emoji_id"`
	// GuildID: The unique identifier of the Discord guild (server) from which the emoji will be deleted.
	GuildID string `json:"guild_id"`
}
```

DeleteGuildEmojiParams holds input parameters for [BotClient.DeleteGuildEmoji] (DISCORDBOT_DELETE_GUILD_EMOJI).

**Campos:**

- `EmojiID` (`string`) — tag ``json:"emoji_id"``: EmojiID: The unique identifier of the custom emoji to be deleted from the guild.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier of the Discord guild (server) from which the emoji will be deleted.

#### `type DeleteGuildIntegrationParams` (struct)

```go
type DeleteGuildIntegrationParams struct {
	// GuildID: The unique identifier of the Discord guild from which the integration will be deleted.
	GuildID string `json:"guild_id"`
	// IntegrationID: The unique identifier of the integration to be deleted from the guild.
	IntegrationID string `json:"integration_id"`
}
```

DeleteGuildIntegrationParams holds input parameters for [BotClient.DeleteGuildIntegration] (DISCORDBOT_DELETE_GUILD_INTEGRATION).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier of the Discord guild from which the integration will be deleted.
- `IntegrationID` (`string`) — tag ``json:"integration_id"``: IntegrationID: The unique identifier of the integration to be deleted from the guild.

#### `type DeleteGuildMemberParams` (struct)

```go
type DeleteGuildMemberParams struct {
	// UserID: The unique identifier (snowflake ID) of the user to be removed from the guild.
	UserID string `json:"user_id"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild from which the member will be removed.
	GuildID string `json:"guild_id"`
}
```

DeleteGuildMemberParams holds input parameters for [BotClient.DeleteGuildMember] (DISCORDBOT_DELETE_GUILD_MEMBER).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The unique identifier (snowflake ID) of the user to be removed from the guild.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild from which the member will be removed.

#### `type DeleteGuildMemberRoleParams` (struct)

```go
type DeleteGuildMemberRoleParams struct {
	// RoleID: The unique identifier (snowflake ID) of the role to be removed from the guild member.
	RoleID string `json:"role_id"`
	// UserID: The unique identifier (snowflake ID) of the user whose role is to be removed.
	UserID string `json:"user_id"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild from which the member's role will be removed.
	GuildID string `json:"guild_id"`
}
```

DeleteGuildMemberRoleParams holds input parameters for [BotClient.DeleteGuildMemberRole] (DISCORDBOT_DELETE_GUILD_MEMBER_ROLE).

**Campos:**

- `RoleID` (`string`) — tag ``json:"role_id"``: RoleID: The unique identifier (snowflake ID) of the role to be removed from the guild member.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The unique identifier (snowflake ID) of the user whose role is to be removed.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild from which the member's role will be removed.

#### `type DeleteGuildParams` (struct)

```go
type DeleteGuildParams struct {
	// GuildID: The unique identifier of the Discord guild (server) to be deleted.
	GuildID string `json:"guild_id"`
}
```

DeleteGuildParams holds input parameters for [BotClient.DeleteGuild] (DISCORDBOT_DELETE_GUILD).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier of the Discord guild (server) to be deleted.

#### `type DeleteGuildRequest` (struct)

```go
type DeleteGuildRequest struct {
	// GuildID is the server snowflake to permanently delete (required).
	GuildID string
	// ConfirmGuildID must exactly match GuildID to prevent accidental server deletion.
	ConfirmGuildID string
	// Confirm must be true to execute this irreversible server deletion.
	Confirm bool
}
```

DeleteGuildRequest configures [BotClient.RemoveGuild].

**Campos:**

- `GuildID` (`string`): GuildID is the server snowflake to permanently delete (required).
- `ConfirmGuildID` (`string`): ConfirmGuildID must exactly match GuildID to prevent accidental server deletion.
- `Confirm` (`bool`): Confirm must be true to execute this irreversible server deletion.

#### `type DeleteGuildRoleParams` (struct)

```go
type DeleteGuildRoleParams struct {
	// RoleID: The unique identifier (snowflake ID) of the role to be deleted.
	RoleID string `json:"role_id"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild from which the role will be deleted.
	GuildID string `json:"guild_id"`
}
```

DeleteGuildRoleParams holds input parameters for [BotClient.DeleteGuildRole] (DISCORDBOT_DELETE_GUILD_ROLE).

**Campos:**

- `RoleID` (`string`) — tag ``json:"role_id"``: RoleID: The unique identifier (snowflake ID) of the role to be deleted.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild from which the role will be deleted.

#### `type DeleteGuildScheduledEventParams` (struct)

```go
type DeleteGuildScheduledEventParams struct {
	// EventID: The unique identifier (snowflake ID) of the scheduled event to delete.
	EventID string `json:"event_id"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild containing the event.
	GuildID string `json:"guild_id"`
}
```

DeleteGuildScheduledEventParams holds input parameters for [BotClient.DeleteGuildScheduledEvent] (DISCORDBOT_DELETE_GUILD_SCHEDULED_EVENT).

**Campos:**

- `EventID` (`string`) — tag ``json:"event_id"``: EventID: The unique identifier (snowflake ID) of the scheduled event to delete.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild containing the event.

#### `type DeleteGuildStickerParams` (struct)

```go
type DeleteGuildStickerParams struct {
	// GuildID: The unique identifier of the Discord guild from which the sticker will be deleted.
	GuildID string `json:"guild_id"`
	// StickerID: The unique identifier of the sticker to be deleted.
	StickerID string `json:"sticker_id"`
}
```

DeleteGuildStickerParams holds input parameters for [BotClient.DeleteGuildSticker] (DISCORDBOT_DELETE_GUILD_STICKER).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier of the Discord guild from which the sticker will be deleted.
- `StickerID` (`string`) — tag ``json:"sticker_id"``: StickerID: The unique identifier of the sticker to be deleted.

#### `type DeleteGuildTemplateParams` (struct)

```go
type DeleteGuildTemplateParams struct {
	// GuildID: The ID of the guild from which the template will be deleted.
	GuildID string `json:"guild_id"`
	// TemplateCode: The unique code of the guild template to be deleted.
	TemplateCode string `json:"template_code"`
}
```

DeleteGuildTemplateParams holds input parameters for [BotClient.DeleteGuildTemplate] (DISCORDBOT_DELETE_GUILD_TEMPLATE).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The ID of the guild from which the template will be deleted.
- `TemplateCode` (`string`) — tag ``json:"template_code"``: TemplateCode: The unique code of the guild template to be deleted.

#### `type DeleteMessageParams` (struct)

```go
type DeleteMessageParams struct {
	// ChannelID: ID of the channel containing the message to delete.
	ChannelID string `json:"channel_id"`
	// MessageID: ID of the message to delete.
	MessageID string `json:"message_id"`
}
```

DeleteMessageParams holds input parameters for [BotClient.DeleteMessage] (DISCORDBOT_DELETE_MESSAGE).

**Campos:**

- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: ID of the channel containing the message to delete.
- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID: ID of the message to delete.

#### `type DeleteMyMessageReactionParams` (struct)

```go
type DeleteMyMessageReactionParams struct {
	// Emoji: Emoji to remove. For Unicode emojis use the character directly (e.g., '👍'). For custom emojis use 'name:id' format (e.g.,...
	Emoji string `json:"emoji"`
	// ChannelID: ID of the channel containing the message.
	ChannelID string `json:"channel_id"`
	// MessageID: ID of the message to remove the reaction from.
	MessageID string `json:"message_id"`
}
```

DeleteMyMessageReactionParams holds input parameters for [BotClient.DeleteMyMessageReaction] (DISCORDBOT_DELETE_MY_MESSAGE_REACTION).

**Campos:**

- `Emoji` (`string`) — tag ``json:"emoji"``: Emoji: Emoji to remove. For Unicode emojis use the character directly (e.g., '👍'). For custom emojis use 'name:id' format (e.g.,...
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: ID of the channel containing the message.
- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID: ID of the message to remove the reaction from.

#### `type DeleteOriginalWebhookMessageParams` (struct)

```go
type DeleteOriginalWebhookMessageParams struct {
	// ThreadID: ID of the thread where the original message is located, if applicable.
	ThreadID string `json:"thread_id,omitzero"`
	// WebhookID: The webhook or application ID.
	WebhookID string `json:"webhook_id"`
	// WebhookToken: The webhook or interaction token.
	WebhookToken string `json:"webhook_token"`
}
```

DeleteOriginalWebhookMessageParams holds input parameters for [BotClient.DeleteOriginalWebhookMessage] (DISCORDBOT_DELETE_ORIGINAL_WEBHOOK_MESSAGE).

**Campos:**

- `ThreadID` (`string`) — tag ``json:"thread_id,omitzero"``: ThreadID: ID of the thread where the original message is located, if applicable.
- `WebhookID` (`string`) — tag ``json:"webhook_id"``: WebhookID: The webhook or application ID.
- `WebhookToken` (`string`) — tag ``json:"webhook_token"``: WebhookToken: The webhook or interaction token.

#### `type DeleteStageInstanceParams` (struct)

```go
type DeleteStageInstanceParams struct {
	// ChannelID: The unique identifier (snowflake ID) of the stage channel whose Stage instance is to be deleted.
	ChannelID string `json:"channel_id"`
}
```

DeleteStageInstanceParams holds input parameters for [BotClient.DeleteStageInstance] (DISCORDBOT_DELETE_STAGE_INSTANCE).

**Campos:**

- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The unique identifier (snowflake ID) of the stage channel whose Stage instance is to be deleted.

#### `type DeleteThreadMemberParams` (struct)

```go
type DeleteThreadMemberParams struct {
	// UserID: The ID of the user to remove from the thread.
	UserID string `json:"user_id"`
	// ChannelID: The ID of the thread from which the user will be removed.
	ChannelID string `json:"channel_id"`
}
```

DeleteThreadMemberParams holds input parameters for [BotClient.DeleteThreadMember] (DISCORDBOT_DELETE_THREAD_MEMBER).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The ID of the user to remove from the thread.
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The ID of the thread from which the user will be removed.

#### `type DeleteUserMessageReactionParams` (struct)

```go
type DeleteUserMessageReactionParams struct {
	// Emoji: Emoji to remove. For Unicode emojis use the character directly (e.g., '👍'). For custom emojis use 'name:id' format.
	Emoji string `json:"emoji"`
	// UserID: ID of the user whose reaction to remove.
	UserID string `json:"user_id"`
	// ChannelID: ID of the channel containing the message.
	ChannelID string `json:"channel_id"`
	// MessageID: ID of the message to remove the reaction from.
	MessageID string `json:"message_id"`
}
```

DeleteUserMessageReactionParams holds input parameters for [BotClient.DeleteUserMessageReaction] (DISCORDBOT_DELETE_USER_MESSAGE_REACTION).

**Campos:**

- `Emoji` (`string`) — tag ``json:"emoji"``: Emoji: Emoji to remove. For Unicode emojis use the character directly (e.g., '👍'). For custom emojis use 'name:id' format.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID: ID of the user whose reaction to remove.
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: ID of the channel containing the message.
- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID: ID of the message to remove the reaction from.

#### `type DeleteWebhookByTokenParams` (struct)

```go
type DeleteWebhookByTokenParams struct {
	// WebhookID: The unique identifier of the webhook to delete.
	WebhookID string `json:"webhook_id"`
	// WebhookToken: The secret token of the webhook.
	WebhookToken string `json:"webhook_token"`
}
```

DeleteWebhookByTokenParams holds input parameters for [BotClient.DeleteWebhookByToken] (DISCORDBOT_DELETE_WEBHOOK_BY_TOKEN).

**Campos:**

- `WebhookID` (`string`) — tag ``json:"webhook_id"``: WebhookID: The unique identifier of the webhook to delete.
- `WebhookToken` (`string`) — tag ``json:"webhook_token"``: WebhookToken: The secret token of the webhook.

#### `type DeleteWebhookMessageParams` (struct)

```go
type DeleteWebhookMessageParams struct {
	// ThreadID: ID of the thread the message is in, if applicable.
	ThreadID string `json:"thread_id,omitzero"`
	// MessageID: The ID of the message to delete.
	MessageID string `json:"message_id"`
	// WebhookID: The unique ID of the webhook.
	WebhookID string `json:"webhook_id"`
	// WebhookToken: The secret token for the webhook.
	WebhookToken string `json:"webhook_token"`
}
```

DeleteWebhookMessageParams holds input parameters for [BotClient.DeleteWebhookMessage] (DISCORDBOT_DELETE_WEBHOOK_MESSAGE).

**Campos:**

- `ThreadID` (`string`) — tag ``json:"thread_id,omitzero"``: ThreadID: ID of the thread the message is in, if applicable.
- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID: The ID of the message to delete.
- `WebhookID` (`string`) — tag ``json:"webhook_id"``: WebhookID: The unique ID of the webhook.
- `WebhookToken` (`string`) — tag ``json:"webhook_token"``: WebhookToken: The secret token for the webhook.

#### `type DeleteWebhookParams` (struct)

```go
type DeleteWebhookParams struct {
	// WebhookID: The unique identifier of the webhook to delete.
	WebhookID string `json:"webhook_id"`
}
```

DeleteWebhookParams holds input parameters for [BotClient.DeleteWebhook] (DISCORDBOT_DELETE_WEBHOOK).

**Campos:**

- `WebhookID` (`string`) — tag ``json:"webhook_id"``: WebhookID: The unique identifier of the webhook to delete.

#### `type DirectMessageRequest` (struct)

```go
type DirectMessageRequest struct {
	// RecipientID is the target user snowflake (required).
	RecipientID string
	// Content is the DM text preserved verbatim without TrimSpace
	// (max 2000 Unicode code points). Required if Embeds is empty.
	Content string
	// Embeds holds up to 10 rich embeds.
	Embeds []Embed
	// Mentions controls allowed_mentions (safe default suppresses all pings).
	Mentions MentionPolicy
}
```

DirectMessageRequest configures [BotClient.SendDirectMessage].

**Campos:**

- `RecipientID` (`string`): RecipientID is the target user snowflake (required).
- `Content` (`string`): Content is the DM text preserved verbatim without TrimSpace
- `Embeds` (`[]Embed`): Embeds holds up to 10 rich embeds.
- `Mentions` (`MentionPolicy`): Mentions controls allowed_mentions (safe default suppresses all pings).

#### `type DirectMessageResult` (struct)

```go
type DirectMessageResult struct {
	// DMChannelID is the 1-on-1 DM channel snowflake opened by DISCORDBOT_CREATE_DM.
	DMChannelID string
	// MessageID is the sent message snowflake.
	MessageID string
	// Timestamp is the ISO-8601 message timestamp when returned.
	Timestamp string
	// LogIDs lists the Composio execution log IDs in call order.
	LogIDs []string
	// Raws lists the raw JSON payloads in call order.
	Raws []json.RawMessage
}
```

DirectMessageResult holds the outcome of [BotClient.SendDirectMessage],
recording LogIDs and Raws from both DM channel opening and message sending.

**Campos:**

- `DMChannelID` (`string`): DMChannelID is the 1-on-1 DM channel snowflake opened by DISCORDBOT_CREATE_DM.
- `MessageID` (`string`): MessageID is the sent message snowflake.
- `Timestamp` (`string`): Timestamp is the ISO-8601 message timestamp when returned.
- `LogIDs` (`[]string`): LogIDs lists the Composio execution log IDs in call order.
- `Raws` (`[]json.RawMessage`): Raws lists the raw JSON payloads in call order.

**Métodos:**

```go
func (r DirectMessageResult) GoString() string
```

- **Retornos:** `string`

GoString implements [fmt.GoStringer] omitting Raws payload bytes.

```go
func (r DirectMessageResult) String() string
```

- **Retornos:** `string`

String implements [fmt.Stringer] omitting Raws payload bytes.

#### `type Embed` (struct)

```go
type Embed struct {
	// Title is the embed title (max 256 Unicode code points).
	Title string `json:"title,omitempty"`
	// Description is the embed description (max 4096 Unicode code points).
	Description string `json:"description,omitempty"`
	// URL is the clickable URL for the embed title.
	URL string `json:"url,omitempty"`
	// Timestamp is an optional ISO-8601 timestamp displayed in the footer.
	Timestamp string `json:"timestamp,omitempty"`
	// Color is the 24-bit RGB color code (0 to 0xFFFFFF).
	Color *int `json:"color,omitempty"`
	// Footer is the optional embed footer.
	Footer *EmbedFooter `json:"footer,omitempty"`
	// Image is the optional embed image.
	Image *EmbedMedia `json:"image,omitempty"`
	// Thumbnail is the optional embed thumbnail.
	Thumbnail *EmbedMedia `json:"thumbnail,omitempty"`
	// Author is the optional embed author header.
	Author *EmbedAuthor `json:"author,omitempty"`
	// Fields holds up to 25 structured key/value fields.
	Fields []EmbedField `json:"fields,omitempty"`
}
```

Embed represents a Discord rich embed object with validated field limits.

**Campos:**

- `Title` (`string`) — tag ``json:"title,omitempty"``: Title is the embed title (max 256 Unicode code points).
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the embed description (max 4096 Unicode code points).
- `URL` (`string`) — tag ``json:"url,omitempty"``: URL is the clickable URL for the embed title.
- `Timestamp` (`string`) — tag ``json:"timestamp,omitempty"``: Timestamp is an optional ISO-8601 timestamp displayed in the footer.
- `Color` (`*int`) — tag ``json:"color,omitempty"``: Color is the 24-bit RGB color code (0 to 0xFFFFFF).
- `Footer` (`*EmbedFooter`) — tag ``json:"footer,omitempty"``: Footer is the optional embed footer.
- `Image` (`*EmbedMedia`) — tag ``json:"image,omitempty"``: Image is the optional embed image.
- `Thumbnail` (`*EmbedMedia`) — tag ``json:"thumbnail,omitempty"``: Thumbnail is the optional embed thumbnail.
- `Author` (`*EmbedAuthor`) — tag ``json:"author,omitempty"``: Author is the optional embed author header.
- `Fields` (`[]EmbedField`) — tag ``json:"fields,omitempty"``: Fields holds up to 25 structured key/value fields.

#### `type EmbedAuthor` (struct)

```go
type EmbedAuthor struct {
	// Name is the author display name (max 256 Unicode code points).
	Name string `json:"name"`
	// URL is an optional clickable author link.
	URL string `json:"url,omitempty"`
	// IconURL is an optional author avatar URL.
	IconURL string `json:"icon_url,omitempty"`
}
```

EmbedAuthor represents the author section of an [Embed].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the author display name (max 256 Unicode code points).
- `URL` (`string`) — tag ``json:"url,omitempty"``: URL is an optional clickable author link.
- `IconURL` (`string`) — tag ``json:"icon_url,omitempty"``: IconURL is an optional author avatar URL.

#### `type EmbedField` (struct)

```go
type EmbedField struct {
	// Name is the field heading (required, max 256 Unicode code points).
	Name string `json:"name"`
	// Value is the field body (required, max 1024 Unicode code points).
	Value string `json:"value"`
	// Inline displays the field side-by-side when true.
	Inline bool `json:"inline,omitempty"`
}
```

EmbedField represents one field inside [Embed.Fields].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the field heading (required, max 256 Unicode code points).
- `Value` (`string`) — tag ``json:"value"``: Value is the field body (required, max 1024 Unicode code points).
- `Inline` (`bool`) — tag ``json:"inline,omitempty"``: Inline displays the field side-by-side when true.

#### `type EmbedFooter` (struct)

```go
type EmbedFooter struct {
	// Text is the footer text (max 2048 Unicode code points).
	Text string `json:"text"`
	// IconURL is an optional icon URL for the footer.
	IconURL string `json:"icon_url,omitempty"`
}
```

EmbedFooter represents the footer section of an [Embed].

**Campos:**

- `Text` (`string`) — tag ``json:"text"``: Text is the footer text (max 2048 Unicode code points).
- `IconURL` (`string`) — tag ``json:"icon_url,omitempty"``: IconURL is an optional icon URL for the footer.

#### `type EmbedMedia` (struct)

```go
type EmbedMedia struct {
	// URL is the media URL.
	URL string `json:"url"`
}
```

EmbedMedia represents an image or thumbnail URL in an [Embed].

**Campos:**

- `URL` (`string`) — tag ``json:"url"``: URL is the media URL.

#### `type ExecuteGitHubCompatibleWebhookParams` (struct)

```go
type ExecuteGitHubCompatibleWebhookParams struct {
	// Ref: Git reference involved in the event (e.g.
	Ref string `json:"ref,omitzero"`
	// Wait: If true, waits for message confirmation before responding.
	Wait *bool `json:"wait,omitzero"`
	// Issue: GitHub issue object for issue-related events.
	Issue json.RawMessage `json:"issue,omitzero"`
	// Action: Type of action that triggered the GitHub event (e.g.
	Action string `json:"action,omitzero"`
	// Answer: Answer object for GitHub Discussions answer events.
	Answer json.RawMessage `json:"answer,omitzero"`
	// Forced: Whether the push was a force push.
	Forced *bool `json:"forced,omitzero"`
	// Forkee: New repository object created in fork events.
	Forkee json.RawMessage `json:"forkee,omitzero"`
	// Member: GitHub member/user object for member-related events.
	Member json.RawMessage `json:"member,omitzero"`
	// Review: GitHub pull request review object for review events.
	Review json.RawMessage `json:"review,omitzero"`
	// Sender: GitHub user/application that triggered the event.
	Sender json.RawMessage `json:"sender,omitzero"`
	// Comment: GitHub comment object for comment-related events.
	Comment json.RawMessage `json:"comment,omitzero"`
	// Commits: List of commit details for push events.
	Commits []json.RawMessage `json:"commits,omitzero"`
	// Compare: URL to view the comparison of changes.
	Compare string `json:"compare,omitzero"`
	// Release: GitHub release object for release events.
	Release json.RawMessage `json:"release,omitzero"`
	// RefType: Type of the Git reference (e.g.
	RefType string `json:"ref_type,omitzero"`
	// CheckRun: GitHub Check Run object for CI/CD events.
	CheckRun json.RawMessage `json:"check_run,omitzero"`
	// ThreadID: ID of a target Discord thread for the message.
	ThreadID string `json:"thread_id,omitzero"`
	// Discussion: GitHub Discussion object for discussion events.
	Discussion json.RawMessage `json:"discussion,omitzero"`
	// Repository: GitHub repository object containing repo metadata.
	Repository json.RawMessage `json:"repository,omitzero"`
	// WebhookID: The unique identifier of the Discord webhook.
	WebhookID string `json:"webhook_id"`
	// CheckSuite: GitHub Check Suite object for grouped check runs.
	CheckSuite json.RawMessage `json:"check_suite,omitzero"`
	// HeadCommit: Most recent commit object in push events.
	HeadCommit json.RawMessage `json:"head_commit,omitzero"`
	// PullRequest: GitHub pull request object for PR-related events.
	PullRequest json.RawMessage `json:"pull_request,omitzero"`
	// WebhookToken: The secret token for the Discord webhook.
	WebhookToken string `json:"webhook_token"`
}
```

ExecuteGitHubCompatibleWebhookParams holds input parameters for [BotClient.ExecuteGitHubCompatibleWebhook] (DISCORDBOT_EXECUTE_GITHUB_COMPATIBLE_WEBHOOK).

**Campos:**

- `Ref` (`string`) — tag ``json:"ref,omitzero"``: Ref: Git reference involved in the event (e.g.
- `Wait` (`*bool`) — tag ``json:"wait,omitzero"``: Wait: If true, waits for message confirmation before responding.
- `Issue` (`json.RawMessage`) — tag ``json:"issue,omitzero"``: Issue: GitHub issue object for issue-related events.
- `Action` (`string`) — tag ``json:"action,omitzero"``: Action: Type of action that triggered the GitHub event (e.g.
- `Answer` (`json.RawMessage`) — tag ``json:"answer,omitzero"``: Answer: Answer object for GitHub Discussions answer events.
- `Forced` (`*bool`) — tag ``json:"forced,omitzero"``: Forced: Whether the push was a force push.
- `Forkee` (`json.RawMessage`) — tag ``json:"forkee,omitzero"``: Forkee: New repository object created in fork events.
- `Member` (`json.RawMessage`) — tag ``json:"member,omitzero"``: Member: GitHub member/user object for member-related events.
- `Review` (`json.RawMessage`) — tag ``json:"review,omitzero"``: Review: GitHub pull request review object for review events.
- `Sender` (`json.RawMessage`) — tag ``json:"sender,omitzero"``: Sender: GitHub user/application that triggered the event.
- `Comment` (`json.RawMessage`) — tag ``json:"comment,omitzero"``: Comment: GitHub comment object for comment-related events.
- `Commits` (`[]json.RawMessage`) — tag ``json:"commits,omitzero"``: Commits: List of commit details for push events.
- `Compare` (`string`) — tag ``json:"compare,omitzero"``: Compare: URL to view the comparison of changes.
- `Release` (`json.RawMessage`) — tag ``json:"release,omitzero"``: Release: GitHub release object for release events.
- `RefType` (`string`) — tag ``json:"ref_type,omitzero"``: RefType: Type of the Git reference (e.g.
- `CheckRun` (`json.RawMessage`) — tag ``json:"check_run,omitzero"``: CheckRun: GitHub Check Run object for CI/CD events.
- `ThreadID` (`string`) — tag ``json:"thread_id,omitzero"``: ThreadID: ID of a target Discord thread for the message.
- `Discussion` (`json.RawMessage`) — tag ``json:"discussion,omitzero"``: Discussion: GitHub Discussion object for discussion events.
- `Repository` (`json.RawMessage`) — tag ``json:"repository,omitzero"``: Repository: GitHub repository object containing repo metadata.
- `WebhookID` (`string`) — tag ``json:"webhook_id"``: WebhookID: The unique identifier of the Discord webhook.
- `CheckSuite` (`json.RawMessage`) — tag ``json:"check_suite,omitzero"``: CheckSuite: GitHub Check Suite object for grouped check runs.
- `HeadCommit` (`json.RawMessage`) — tag ``json:"head_commit,omitzero"``: HeadCommit: Most recent commit object in push events.
- `PullRequest` (`json.RawMessage`) — tag ``json:"pull_request,omitzero"``: PullRequest: GitHub pull request object for PR-related events.
- `WebhookToken` (`string`) — tag ``json:"webhook_token"``: WebhookToken: The secret token for the Discord webhook.

#### `type ExecuteSlackCompatibleWebhookParams` (struct)

```go
type ExecuteSlackCompatibleWebhookParams struct {
	// Text: The main message content (max 2000 characters).
	Text string `json:"text,omitzero"`
	// Wait: If true, waits for server confirmation before responding.
	Wait *bool `json:"wait,omitzero"`
	// IconURL: URL for the avatar icon, overriding the default webhook icon.
	IconURL string `json:"icon_url,omitzero"`
	// Username: Override the default webhook username (max 80 characters).
	Username string `json:"username,omitzero"`
	// ThreadID: ID of a target thread within the channel to send the message to.
	ThreadID string `json:"thread_id,omitzero"`
	// WebhookID: The unique identifier of the Discord webhook.
	WebhookID string `json:"webhook_id"`
	// Attachments: Up to 10 Slack-style attachment objects for rich formatting.
	Attachments []json.RawMessage `json:"attachments,omitzero"`
	// WebhookToken: The secret token for the Discord webhook.
	WebhookToken string `json:"webhook_token"`
}
```

ExecuteSlackCompatibleWebhookParams holds input parameters for [BotClient.ExecuteSlackCompatibleWebhook] (DISCORDBOT_EXECUTE_SLACK_COMPATIBLE_WEBHOOK).

**Campos:**

- `Text` (`string`) — tag ``json:"text,omitzero"``: Text: The main message content (max 2000 characters).
- `Wait` (`*bool`) — tag ``json:"wait,omitzero"``: Wait: If true, waits for server confirmation before responding.
- `IconURL` (`string`) — tag ``json:"icon_url,omitzero"``: IconURL: URL for the avatar icon, overriding the default webhook icon.
- `Username` (`string`) — tag ``json:"username,omitzero"``: Username: Override the default webhook username (max 80 characters).
- `ThreadID` (`string`) — tag ``json:"thread_id,omitzero"``: ThreadID: ID of a target thread within the channel to send the message to.
- `WebhookID` (`string`) — tag ``json:"webhook_id"``: WebhookID: The unique identifier of the Discord webhook.
- `Attachments` (`[]json.RawMessage`) — tag ``json:"attachments,omitzero"``: Attachments: Up to 10 Slack-style attachment objects for rich formatting.
- `WebhookToken` (`string`) — tag ``json:"webhook_token"``: WebhookToken: The secret token for the Discord webhook.

#### `type ExecuteWebhookParams` (struct)

```go
type ExecuteWebhookParams struct {
	// Tts: Send as a text-to-speech message.
	Tts *bool `json:"tts,omitzero"`
	// Poll: A poll object to attach to the message.
	Poll json.RawMessage `json:"poll,omitzero"`
	// Wait: If true, waits for server confirmation and returns a message object.
	Wait *bool `json:"wait,omitzero"`
	// Flags: Message flags bitfield (e.g.
	Flags *int64 `json:"flags,omitzero"`
	// Embeds: Up to 10 embed objects for rich content.
	Embeds []json.RawMessage `json:"embeds,omitzero"`
	// Content: Message text content (max 2000 characters).
	Content string `json:"content,omitzero"`
	// Username: Override the default username of the webhook (max 80 characters).
	Username string `json:"username,omitzero"`
	// ThreadID: ID of a thread in the webhook's channel to send the message to.
	ThreadID string `json:"thread_id,omitzero"`
	// AvatarURL: Override the default avatar of the webhook with a URL to an image.
	AvatarURL string `json:"avatar_url,omitzero"`
	// Components: Message components (buttons, select menus), up to 5 action rows.
	Components []json.RawMessage `json:"components,omitzero"`
	// WebhookID: The unique ID of the Discord webhook.
	WebhookID string `json:"webhook_id"`
	// ThreadName: Name of a thread to create when executing on a forum channel (max 100 characters).
	ThreadName string `json:"thread_name,omitzero"`
	// AppliedTags: Array of tag IDs to apply to a forum thread (only works with thread_name).
	AppliedTags []string `json:"applied_tags,omitzero"`
	// WebhookToken: The secret token for the Discord webhook.
	WebhookToken string `json:"webhook_token"`
	// AllowedMentions: Controls which mentions in content actually ping recipients.
	AllowedMentions json.RawMessage `json:"allowed_mentions,omitzero"`
}
```

ExecuteWebhookParams holds input parameters for [BotClient.ExecuteWebhook] (DISCORDBOT_EXECUTE_WEBHOOK).

**Campos:**

- `Tts` (`*bool`) — tag ``json:"tts,omitzero"``: Tts: Send as a text-to-speech message.
- `Poll` (`json.RawMessage`) — tag ``json:"poll,omitzero"``: Poll: A poll object to attach to the message.
- `Wait` (`*bool`) — tag ``json:"wait,omitzero"``: Wait: If true, waits for server confirmation and returns a message object.
- `Flags` (`*int64`) — tag ``json:"flags,omitzero"``: Flags: Message flags bitfield (e.g.
- `Embeds` (`[]json.RawMessage`) — tag ``json:"embeds,omitzero"``: Embeds: Up to 10 embed objects for rich content.
- `Content` (`string`) — tag ``json:"content,omitzero"``: Content: Message text content (max 2000 characters).
- `Username` (`string`) — tag ``json:"username,omitzero"``: Username: Override the default username of the webhook (max 80 characters).
- `ThreadID` (`string`) — tag ``json:"thread_id,omitzero"``: ThreadID: ID of a thread in the webhook's channel to send the message to.
- `AvatarURL` (`string`) — tag ``json:"avatar_url,omitzero"``: AvatarURL: Override the default avatar of the webhook with a URL to an image.
- `Components` (`[]json.RawMessage`) — tag ``json:"components,omitzero"``: Components: Message components (buttons, select menus), up to 5 action rows.
- `WebhookID` (`string`) — tag ``json:"webhook_id"``: WebhookID: The unique ID of the Discord webhook.
- `ThreadName` (`string`) — tag ``json:"thread_name,omitzero"``: ThreadName: Name of a thread to create when executing on a forum channel (max 100 characters).
- `AppliedTags` (`[]string`) — tag ``json:"applied_tags,omitzero"``: AppliedTags: Array of tag IDs to apply to a forum thread (only works with thread_name).
- `WebhookToken` (`string`) — tag ``json:"webhook_token"``: WebhookToken: The secret token for the Discord webhook.
- `AllowedMentions` (`json.RawMessage`) — tag ``json:"allowed_mentions,omitzero"``: AllowedMentions: Controls which mentions in content actually ping recipients.

#### `type FollowChannelParams` (struct)

```go
type FollowChannelParams struct {
	// ChannelID: The ID of the Announcement Channel (type 5) to follow.
	ChannelID string `json:"channel_id"`
	// WebhookChannelID: The ID of the target channel where messages from the followed Announcement Channel will be posted.
	WebhookChannelID string `json:"webhook_channel_id"`
}
```

FollowChannelParams holds input parameters for [BotClient.FollowChannel] (DISCORDBOT_FOLLOW_CHANNEL).

**Campos:**

- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The ID of the Announcement Channel (type 5) to follow.
- `WebhookChannelID` (`string`) — tag ``json:"webhook_channel_id"``: WebhookChannelID: The ID of the target channel where messages from the followed Announcement Channel will be posted.

#### `type GetActiveGuildThreadsParams` (struct)

```go
type GetActiveGuildThreadsParams struct {
	// GuildID: The ID of the guild to retrieve active threads from.
	GuildID string `json:"guild_id"`
}
```

GetActiveGuildThreadsParams holds input parameters for [BotClient.GetActiveGuildThreads] (DISCORDBOT_GET_ACTIVE_GUILD_THREADS).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The ID of the guild to retrieve active threads from.

#### `type GetApplicationCommandParams` (struct)

```go
type GetApplicationCommandParams struct {
	// CommandID: The unique identifier (snowflake ID) of the command to retrieve.
	CommandID string `json:"command_id"`
	// ApplicationID: The unique identifier (snowflake ID) of the Discord application.
	ApplicationID string `json:"application_id"`
}
```

GetApplicationCommandParams holds input parameters for [BotClient.GetApplicationCommand] (DISCORDBOT_GET_APPLICATION_COMMAND).

**Campos:**

- `CommandID` (`string`) — tag ``json:"command_id"``: CommandID: The unique identifier (snowflake ID) of the command to retrieve.
- `ApplicationID` (`string`) — tag ``json:"application_id"``: ApplicationID: The unique identifier (snowflake ID) of the Discord application.

#### `type GetApplicationParams` (struct)

```go
type GetApplicationParams struct {
	// ApplicationID: The unique identifier (snowflake ID) of the Discord application to retrieve.
	ApplicationID string `json:"application_id"`
}
```

GetApplicationParams holds input parameters for [BotClient.GetApplication] (DISCORDBOT_GET_APPLICATION).

**Campos:**

- `ApplicationID` (`string`) — tag ``json:"application_id"``: ApplicationID: The unique identifier (snowflake ID) of the Discord application to retrieve.

#### `type GetApplicationRoleConnectionsMetadataParams` (struct)

```go
type GetApplicationRoleConnectionsMetadataParams struct {
	// ApplicationID: The unique identifier (snowflake ID) of the Discord application.
	ApplicationID string `json:"application_id"`
}
```

GetApplicationRoleConnectionsMetadataParams holds input parameters for [BotClient.GetApplicationRoleConnectionsMetadata] (DISCORDBOT_GET_APPLICATION_ROLE_CONNECTIONS_METADATA).

**Campos:**

- `ApplicationID` (`string`) — tag ``json:"application_id"``: ApplicationID: The unique identifier (snowflake ID) of the Discord application.

#### `type GetApplicationUserRoleConnectionParams` (struct)

```go
type GetApplicationUserRoleConnectionParams struct {
	// ApplicationID: The unique ID of the Discord application for which the user's role connection information is being requested.
	ApplicationID string `json:"application_id"`
}
```

GetApplicationUserRoleConnectionParams holds input parameters for [BotClient.GetApplicationUserRoleConnection] (DISCORDBOT_GET_APPLICATION_USER_ROLE_CONNECTION).

**Campos:**

- `ApplicationID` (`string`) — tag ``json:"application_id"``: ApplicationID: The unique ID of the Discord application for which the user's role connection information is being requested.

#### `type GetAutoModerationRuleParams` (struct)

```go
type GetAutoModerationRuleParams struct {
	// RuleID: The unique identifier (snowflake ID) of the auto moderation rule to retrieve.
	RuleID string `json:"rule_id"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild.
	GuildID string `json:"guild_id"`
}
```

GetAutoModerationRuleParams holds input parameters for [BotClient.GetAutoModerationRule] (DISCORDBOT_GET_AUTO_MODERATION_RULE).

**Campos:**

- `RuleID` (`string`) — tag ``json:"rule_id"``: RuleID: The unique identifier (snowflake ID) of the auto moderation rule to retrieve.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild.

#### `type GetBotGatewayParams` (struct)

```go
type GetBotGatewayParams struct {
}
```

GetBotGatewayParams holds input parameters for [BotClient.GetBotGateway] (DISCORDBOT_GET_BOT_GATEWAY).

#### `type GetChannelParams` (struct)

```go
type GetChannelParams struct {
	// ChannelID: The ID of the Discord channel to retrieve.
	ChannelID string `json:"channel_id"`
}
```

GetChannelParams holds input parameters for [BotClient.GetChannel] (DISCORDBOT_GET_CHANNEL).

**Campos:**

- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The ID of the Discord channel to retrieve.

#### `type GetConnectedGuildParams` (struct)

```go
type GetConnectedGuildParams struct {
}
```

GetConnectedGuildParams holds input parameters for [BotClient.GetConnectedGuild] (DISCORDBOT_GET_CONNECTED_GUILD).

#### `type GetGatewayParams` (struct)

```go
type GetGatewayParams struct {
}
```

GetGatewayParams holds input parameters for [BotClient.GetGateway] (DISCORDBOT_GET_GATEWAY).

#### `type GetGuildApplicationCommandParams` (struct)

```go
type GetGuildApplicationCommandParams struct {
	// GuildID: The unique identifier (snowflake ID) of the Discord guild.
	GuildID string `json:"guild_id"`
	// CommandID: The unique identifier (snowflake ID) of the command to retrieve.
	CommandID string `json:"command_id"`
	// ApplicationID: The unique identifier (snowflake ID) of the Discord application.
	ApplicationID string `json:"application_id"`
}
```

GetGuildApplicationCommandParams holds input parameters for [BotClient.GetGuildApplicationCommand] (DISCORDBOT_GET_GUILD_APPLICATION_COMMAND).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild.
- `CommandID` (`string`) — tag ``json:"command_id"``: CommandID: The unique identifier (snowflake ID) of the command to retrieve.
- `ApplicationID` (`string`) — tag ``json:"application_id"``: ApplicationID: The unique identifier (snowflake ID) of the Discord application.

#### `type GetGuildApplicationCommandPermissionsParams` (struct)

```go
type GetGuildApplicationCommandPermissionsParams struct {
	// GuildID: The unique identifier (snowflake ID) of the guild.
	GuildID string `json:"guild_id"`
	// CommandID: The unique identifier (snowflake ID) of the command.
	CommandID string `json:"command_id"`
	// ApplicationID: The unique identifier (snowflake ID) of the Discord application.
	ApplicationID string `json:"application_id"`
}
```

GetGuildApplicationCommandPermissionsParams holds input parameters for [BotClient.GetGuildApplicationCommandPermissions] (DISCORDBOT_GET_GUILD_APPLICATION_COMMAND_PERMISSIONS).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the guild.
- `CommandID` (`string`) — tag ``json:"command_id"``: CommandID: The unique identifier (snowflake ID) of the command.
- `ApplicationID` (`string`) — tag ``json:"application_id"``: ApplicationID: The unique identifier (snowflake ID) of the Discord application.

#### `type GetGuildBanParams` (struct)

```go
type GetGuildBanParams struct {
	// UserID: The ID of the user to retrieve ban details for.
	UserID string `json:"user_id"`
	// GuildID: The ID of the guild.
	GuildID string `json:"guild_id"`
}
```

GetGuildBanParams holds input parameters for [BotClient.GetGuildBan] (DISCORDBOT_GET_GUILD_BAN).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The ID of the user to retrieve ban details for.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The ID of the guild.

#### `type GetGuildEmojiParams` (struct)

```go
type GetGuildEmojiParams struct {
	// EmojiID: The unique identifier of the custom emoji to retrieve.
	EmojiID string `json:"emoji_id"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild (server) from which to fetch the emoji.
	GuildID string `json:"guild_id"`
}
```

GetGuildEmojiParams holds input parameters for [BotClient.GetGuildEmoji] (DISCORDBOT_GET_GUILD_EMOJI).

**Campos:**

- `EmojiID` (`string`) — tag ``json:"emoji_id"``: EmojiID: The unique identifier of the custom emoji to retrieve.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild (server) from which to fetch the emoji.

#### `type GetGuildMemberParams` (struct)

```go
type GetGuildMemberParams struct {
	// UserID: The unique identifier (snowflake ID) of the Discord user whose guild member information is to be retrieved.
	UserID string `json:"user_id"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild (server) from which to fetch the member.
	GuildID string `json:"guild_id"`
}
```

GetGuildMemberParams holds input parameters for [BotClient.GetGuildMember] (DISCORDBOT_GET_GUILD_MEMBER).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The unique identifier (snowflake ID) of the Discord user whose guild member information is to be retrieved.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild (server) from which to fetch the member.

#### `type GetGuildParams` (struct)

```go
type GetGuildParams struct {
	// GuildID: The unique identifier (snowflake ID) of the Discord guild (server) to retrieve.
	GuildID string `json:"guild_id"`
	// WithCounts: When true, includes approximate member and presence counts for the guild.
	WithCounts *bool `json:"with_counts,omitzero"`
}
```

GetGuildParams holds input parameters for [BotClient.GetGuild] (DISCORDBOT_GET_GUILD).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild (server) to retrieve.
- `WithCounts` (`*bool`) — tag ``json:"with_counts,omitzero"``: WithCounts: When true, includes approximate member and presence counts for the guild.

#### `type GetGuildPreviewParams` (struct)

```go
type GetGuildPreviewParams struct {
	// GuildID: The unique identifier of the Discord guild (server) to preview.
	GuildID string `json:"guild_id"`
}
```

GetGuildPreviewParams holds input parameters for [BotClient.GetGuildPreview] (DISCORDBOT_GET_GUILD_PREVIEW).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier of the Discord guild (server) to preview.

#### `type GetGuildScheduledEventParams` (struct)

```go
type GetGuildScheduledEventParams struct {
	// EventID: The unique identifier (snowflake ID) of the scheduled event to retrieve.
	EventID string `json:"event_id"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild containing the event.
	GuildID string `json:"guild_id"`
	// WithUserCount: When true, includes the count of users subscribed to the event in the response.
	WithUserCount *bool `json:"with_user_count,omitzero"`
}
```

GetGuildScheduledEventParams holds input parameters for [BotClient.GetGuildScheduledEvent] (DISCORDBOT_GET_GUILD_SCHEDULED_EVENT).

**Campos:**

- `EventID` (`string`) — tag ``json:"event_id"``: EventID: The unique identifier (snowflake ID) of the scheduled event to retrieve.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild containing the event.
- `WithUserCount` (`*bool`) — tag ``json:"with_user_count,omitzero"``: WithUserCount: When true, includes the count of users subscribed to the event in the response.

#### `type GetGuildStickerParams` (struct)

```go
type GetGuildStickerParams struct {
	// GuildID: The snowflake ID of the Discord guild (server) from which to retrieve the sticker.
	GuildID string `json:"guild_id"`
	// StickerID: The snowflake ID of the sticker to retrieve.
	StickerID string `json:"sticker_id"`
}
```

GetGuildStickerParams holds input parameters for [BotClient.GetGuildSticker] (DISCORDBOT_GET_GUILD_STICKER).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The snowflake ID of the Discord guild (server) from which to retrieve the sticker.
- `StickerID` (`string`) — tag ``json:"sticker_id"``: StickerID: The snowflake ID of the sticker to retrieve.

#### `type GetGuildTemplateParams` (struct)

```go
type GetGuildTemplateParams struct {
	// TemplateCode: The unique code of the guild template.
	TemplateCode string `json:"template_code"`
}
```

GetGuildTemplateParams holds input parameters for [BotClient.GetGuildTemplate] (DISCORDBOT_GET_GUILD_TEMPLATE).

**Campos:**

- `TemplateCode` (`string`) — tag ``json:"template_code"``: TemplateCode: The unique code of the guild template.

#### `type GetGuildVanityURLParams` (struct)

```go
type GetGuildVanityURLParams struct {
	// GuildID: The unique identifier of the Discord guild for which to retrieve the vanity URL.
	GuildID string `json:"guild_id"`
}
```

GetGuildVanityURLParams holds input parameters for [BotClient.GetGuildVanityURL] (DISCORDBOT_GET_GUILD_VANITY_URL).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier of the Discord guild for which to retrieve the vanity URL.

#### `type GetGuildWebhooksParams` (struct)

```go
type GetGuildWebhooksParams struct {
	// GuildID: The unique identifier (snowflake ID) of the Discord guild for which to retrieve webhooks.
	GuildID string `json:"guild_id"`
}
```

GetGuildWebhooksParams holds input parameters for [BotClient.GetGuildWebhooks] (DISCORDBOT_GET_GUILD_WEBHOOKS).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild for which to retrieve webhooks.

#### `type GetGuildWelcomeScreenParams` (struct)

```go
type GetGuildWelcomeScreenParams struct {
	// GuildID: The unique snowflake ID of the Discord guild to retrieve the welcome screen for.
	GuildID string `json:"guild_id"`
}
```

GetGuildWelcomeScreenParams holds input parameters for [BotClient.GetGuildWelcomeScreen] (DISCORDBOT_GET_GUILD_WELCOME_SCREEN).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique snowflake ID of the Discord guild to retrieve the welcome screen for.

#### `type GetGuildWidgetPNGParams` (struct)

```go
type GetGuildWidgetPNGParams struct {
	// Style: Customizes the visual appearance of the widget image.
	Style string `json:"style,omitzero"`
	// GuildID: The unique identifier of the guild (snowflake ID).
	GuildID string `json:"guild_id"`
}
```

GetGuildWidgetPNGParams holds input parameters for [BotClient.GetGuildWidgetPNG] (DISCORDBOT_GET_GUILD_WIDGET_PNG).

**Campos:**

- `Style` (`string`) — tag ``json:"style,omitzero"``: Style: Customizes the visual appearance of the widget image.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier of the guild (snowflake ID).

#### `type GetGuildWidgetParams` (struct)

```go
type GetGuildWidgetParams struct {
	// GuildID: The unique identifier (snowflake ID) of the Discord guild for which to retrieve the widget JSON.
	GuildID string `json:"guild_id"`
}
```

GetGuildWidgetParams holds input parameters for [BotClient.GetGuildWidget] (DISCORDBOT_GET_GUILD_WIDGET).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild for which to retrieve the widget JSON.

#### `type GetGuildWidgetSettingsParams` (struct)

```go
type GetGuildWidgetSettingsParams struct {
	// GuildID: The unique identifier (snowflake ID) of the Discord guild for which to retrieve widget settings.
	GuildID string `json:"guild_id"`
}
```

GetGuildWidgetSettingsParams holds input parameters for [BotClient.GetGuildWidgetSettings] (DISCORDBOT_GET_GUILD_WIDGET_SETTINGS).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild for which to retrieve widget settings.

#### `type GetGuildsOnboardingParams` (struct)

```go
type GetGuildsOnboardingParams struct {
	// GuildID: The unique identifier of the Discord guild for which to retrieve onboarding information.
	GuildID string `json:"guild_id"`
}
```

GetGuildsOnboardingParams holds input parameters for [BotClient.GetGuildsOnboarding] (DISCORDBOT_GET_GUILDS_ONBOARDING).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier of the Discord guild for which to retrieve onboarding information.

#### `type GetMessageParams` (struct)

```go
type GetMessageParams struct {
	// ChannelID: The ID of the Discord channel containing the message.
	ChannelID string `json:"channel_id"`
	// MessageID: The ID of the message to retrieve.
	MessageID string `json:"message_id"`
}
```

GetMessageParams holds input parameters for [BotClient.GetMessage] (DISCORDBOT_GET_MESSAGE).

**Campos:**

- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The ID of the Discord channel containing the message.
- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID: The ID of the message to retrieve.

#### `type GetMyApplicationParams` (struct)

```go
type GetMyApplicationParams struct {
}
```

GetMyApplicationParams holds input parameters for [BotClient.GetMyApplication] (DISCORDBOT_GET_MY_APPLICATION).

#### `type GetMyOAuth2ApplicationParams` (struct)

```go
type GetMyOAuth2ApplicationParams struct {
}
```

GetMyOAuth2ApplicationParams holds input parameters for [BotClient.GetMyOAuth2Application] (DISCORDBOT_GET_MY_OAUTH2_APPLICATION).

#### `type GetOriginalWebhookMessageParams` (struct)

```go
type GetOriginalWebhookMessageParams struct {
	// ThreadID: ID of the thread where the original message was posted, if applicable.
	ThreadID string `json:"thread_id,omitzero"`
	// WebhookID: The webhook or application ID.
	WebhookID string `json:"webhook_id"`
	// WebhookToken: The webhook or interaction token.
	WebhookToken string `json:"webhook_token"`
}
```

GetOriginalWebhookMessageParams holds input parameters for [BotClient.GetOriginalWebhookMessage] (DISCORDBOT_GET_ORIGINAL_WEBHOOK_MESSAGE).

**Campos:**

- `ThreadID` (`string`) — tag ``json:"thread_id,omitzero"``: ThreadID: ID of the thread where the original message was posted, if applicable.
- `WebhookID` (`string`) — tag ``json:"webhook_id"``: WebhookID: The webhook or application ID.
- `WebhookToken` (`string`) — tag ``json:"webhook_token"``: WebhookToken: The webhook or interaction token.

#### `type GetPublicKeysParams` (struct)

```go
type GetPublicKeysParams struct {
}
```

GetPublicKeysParams holds input parameters for [BotClient.GetPublicKeys] (DISCORDBOT_GET_PUBLIC_KEYS).

#### `type GetStageInstanceParams` (struct)

```go
type GetStageInstanceParams struct {
	// ChannelID: The unique identifier (snowflake ID) of the stage channel whose active Stage instance is to be retrieved.
	ChannelID string `json:"channel_id"`
}
```

GetStageInstanceParams holds input parameters for [BotClient.GetStageInstance] (DISCORDBOT_GET_STAGE_INSTANCE).

**Campos:**

- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The unique identifier (snowflake ID) of the stage channel whose active Stage instance is to be retrieved.

#### `type GetStickerParams` (struct)

```go
type GetStickerParams struct {
	// StickerID: The unique identifier (snowflake ID) of the sticker to retrieve.
	StickerID string `json:"sticker_id"`
}
```

GetStickerParams holds input parameters for [BotClient.GetSticker] (DISCORDBOT_GET_STICKER).

**Campos:**

- `StickerID` (`string`) — tag ``json:"sticker_id"``: StickerID: The unique identifier (snowflake ID) of the sticker to retrieve.

#### `type GetThreadMemberParams` (struct)

```go
type GetThreadMemberParams struct {
	// UserID: The ID of the user whose membership in the thread is being retrieved.
	UserID string `json:"user_id"`
	// ChannelID: The ID of the thread.
	ChannelID string `json:"channel_id"`
	// WithMember: If true, includes the full guild member object in the response.
	WithMember *bool `json:"with_member,omitzero"`
}
```

GetThreadMemberParams holds input parameters for [BotClient.GetThreadMember] (DISCORDBOT_GET_THREAD_MEMBER).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The ID of the user whose membership in the thread is being retrieved.
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The ID of the thread.
- `WithMember` (`*bool`) — tag ``json:"with_member,omitzero"``: WithMember: If true, includes the full guild member object in the response.

#### `type GetUserParams` (struct)

```go
type GetUserParams struct {
	// UserID: The unique identifier (snowflake ID) of the Discord user to retrieve.
	UserID string `json:"user_id"`
}
```

GetUserParams holds input parameters for [BotClient.GetUser] (DISCORDBOT_GET_USER).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The unique identifier (snowflake ID) of the Discord user to retrieve.

#### `type GetWebhookByTokenParams` (struct)

```go
type GetWebhookByTokenParams struct {
	// WebhookID: The unique identifier of the Discord webhook.
	WebhookID string `json:"webhook_id"`
	// WebhookToken: The secret token for the Discord webhook.
	WebhookToken string `json:"webhook_token"`
}
```

GetWebhookByTokenParams holds input parameters for [BotClient.GetWebhookByToken] (DISCORDBOT_GET_WEBHOOK_BY_TOKEN).

**Campos:**

- `WebhookID` (`string`) — tag ``json:"webhook_id"``: WebhookID: The unique identifier of the Discord webhook.
- `WebhookToken` (`string`) — tag ``json:"webhook_token"``: WebhookToken: The secret token for the Discord webhook.

#### `type GetWebhookMessageParams` (struct)

```go
type GetWebhookMessageParams struct {
	// ThreadID: ID of the thread if the message is part of one.
	ThreadID string `json:"thread_id,omitzero"`
	// MessageID: The unique ID of the message to retrieve.
	MessageID string `json:"message_id"`
	// WebhookID: The unique ID of the webhook that sent the message.
	WebhookID string `json:"webhook_id"`
	// WebhookToken: The secret token for the webhook.
	WebhookToken string `json:"webhook_token"`
}
```

GetWebhookMessageParams holds input parameters for [BotClient.GetWebhookMessage] (DISCORDBOT_GET_WEBHOOK_MESSAGE).

**Campos:**

- `ThreadID` (`string`) — tag ``json:"thread_id,omitzero"``: ThreadID: ID of the thread if the message is part of one.
- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID: The unique ID of the message to retrieve.
- `WebhookID` (`string`) — tag ``json:"webhook_id"``: WebhookID: The unique ID of the webhook that sent the message.
- `WebhookToken` (`string`) — tag ``json:"webhook_token"``: WebhookToken: The secret token for the webhook.

#### `type GetWebhookParams` (struct)

```go
type GetWebhookParams struct {
	// WebhookID: The unique identifier of the Discord webhook to retrieve.
	WebhookID string `json:"webhook_id"`
}
```

GetWebhookParams holds input parameters for [BotClient.GetWebhook] (DISCORDBOT_GET_WEBHOOK).

**Campos:**

- `WebhookID` (`string`) — tag ``json:"webhook_id"``: WebhookID: The unique identifier of the Discord webhook to retrieve.

#### `type Guild` (struct)

```go
type Guild struct {
	// ID is the guild snowflake string.
	ID string
	// Name is the guild name.
	Name string
	// Owner is non-nil when reported by Discord.
	Owner *bool
	// ApproximateMemberCount is non-nil when with_counts=true was returned.
	ApproximateMemberCount *int64
	// ApproximatePresenceCount is non-nil when with_counts=true was returned.
	ApproximatePresenceCount *int64
}
```

Guild represents a Discord server (guild) with snowflake ID kept as string.

**Campos:**

- `ID` (`string`): ID is the guild snowflake string.
- `Name` (`string`): Name is the guild name.
- `Owner` (`*bool`): Owner is non-nil when reported by Discord.
- `ApproximateMemberCount` (`*int64`): ApproximateMemberCount is non-nil when with_counts=true was returned.
- `ApproximatePresenceCount` (`*int64`): ApproximatePresenceCount is non-nil when with_counts=true was returned.

#### `type GuildListResult` (struct)

```go
type GuildListResult struct {
	// Guilds holds the retrieved Discord servers.
	Guilds []Guild
	// PagesRead is the number of pages fetched.
	PagesRead int
	// Truncated is true when more pages may exist or MaxGuilds cut a page.
	Truncated bool
	// LogIDs lists the Composio execution log IDs for every page.
	LogIDs []string
	// Raws lists the raw JSON payloads for every page.
	Raws []json.RawMessage
}
```

GuildListResult holds the guilds returned by [UserClient.ListGuilds].

**Campos:**

- `Guilds` (`[]Guild`): Guilds holds the retrieved Discord servers.
- `PagesRead` (`int`): PagesRead is the number of pages fetched.
- `Truncated` (`bool`): Truncated is true when more pages may exist or MaxGuilds cut a page.
- `LogIDs` (`[]string`): LogIDs lists the Composio execution log IDs for every page.
- `Raws` (`[]json.RawMessage`): Raws lists the raw JSON payloads for every page.

**Métodos:**

```go
func (r GuildListResult) GoString() string
```

- **Retornos:** `string`

GoString implements [fmt.GoStringer] omitting Raw payloads.

```go
func (r GuildListResult) String() string
```

- **Retornos:** `string`

String implements [fmt.Stringer] omitting Raw payloads.

#### `type GuildResult` (struct)

```go
type GuildResult struct {
	// Guild holds the connected server metadata.
	Guild Guild
	// LogIDs lists the Composio execution log IDs in call order.
	LogIDs []string
	// Raws lists the raw JSON payloads in call order.
	Raws []json.RawMessage
}
```

GuildResult holds the connected server returned by [BotClient.ConnectedGuild].

**Campos:**

- `Guild` (`Guild`): Guild holds the connected server metadata.
- `LogIDs` (`[]string`): LogIDs lists the Composio execution log IDs in call order.
- `Raws` (`[]json.RawMessage`): Raws lists the raw JSON payloads in call order.

**Métodos:**

```go
func (r GuildResult) GoString() string
```

- **Retornos:** `string`

GoString implements [fmt.GoStringer] omitting Raw payloads.

```go
func (r GuildResult) String() string
```

- **Retornos:** `string`

String implements [fmt.Stringer] omitting Raw payloads.

#### `type InviteResolveParams` (struct)

```go
type InviteResolveParams struct {
	// InviteCode: The unique invite code (e.g.
	InviteCode string `json:"invite_code"`
	// WithCounts: If true, include approximate member and presence counts.
	WithCounts *bool `json:"with_counts,omitzero"`
	// WithExpiration: If true, include the expiration date of the invite.
	WithExpiration *bool `json:"with_expiration,omitzero"`
}
```

InviteResolveParams holds input parameters for [BotClient.InviteResolve] (DISCORDBOT_INVITE_RESOLVE).

**Campos:**

- `InviteCode` (`string`) — tag ``json:"invite_code"``: InviteCode: The unique invite code (e.g.
- `WithCounts` (`*bool`) — tag ``json:"with_counts,omitzero"``: WithCounts: If true, include approximate member and presence counts.
- `WithExpiration` (`*bool`) — tag ``json:"with_expiration,omitzero"``: WithExpiration: If true, include the expiration date of the invite.

#### `type InviteRevokeParams` (struct)

```go
type InviteRevokeParams struct {
	// InviteCode: The unique code of the Discord invite to revoke.
	InviteCode string `json:"invite_code"`
}
```

InviteRevokeParams holds input parameters for [BotClient.InviteRevoke] (DISCORDBOT_INVITE_REVOKE).

**Campos:**

- `InviteCode` (`string`) — tag ``json:"invite_code"``: InviteCode: The unique code of the Discord invite to revoke.

#### `type JoinThreadParams` (struct)

```go
type JoinThreadParams struct {
	// ChannelID: The ID of the thread to join.
	ChannelID string `json:"channel_id"`
}
```

JoinThreadParams holds input parameters for [BotClient.JoinThread] (DISCORDBOT_JOIN_THREAD).

**Campos:**

- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The ID of the thread to join.

#### `type KickMemberRequest` (struct)

```go
type KickMemberRequest struct {
	// GuildID is the server snowflake (required).
	GuildID string
	// UserID is the target user snowflake (required).
	UserID string
	// Confirm must be true to execute this kick.
	Confirm bool
}
```

KickMemberRequest configures [BotClient.KickMember].

**Campos:**

- `GuildID` (`string`): GuildID is the server snowflake (required).
- `UserID` (`string`): UserID is the target user snowflake (required).
- `Confirm` (`bool`): Confirm must be true to execute this kick.

#### `type LeaveGuildParams` (struct)

```go
type LeaveGuildParams struct {
	// GuildID: The unique identifier of the Discord guild (server) the bot wishes to leave.
	GuildID string `json:"guild_id"`
}
```

LeaveGuildParams holds input parameters for [BotClient.LeaveGuild] (DISCORDBOT_LEAVE_GUILD).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier of the Discord guild (server) the bot wishes to leave.

#### `type LeaveThreadParams` (struct)

```go
type LeaveThreadParams struct {
	// ChannelID: The ID of the thread to leave.
	ChannelID string `json:"channel_id"`
}
```

LeaveThreadParams holds input parameters for [BotClient.LeaveThread] (DISCORDBOT_LEAVE_THREAD).

**Campos:**

- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The ID of the thread to leave.

#### `type ListApplicationCommandsParams` (struct)

```go
type ListApplicationCommandsParams struct {
	// ApplicationID: The unique identifier (snowflake ID) of the Discord application.
	ApplicationID string `json:"application_id"`
	// WithLocalizations: Whether to include full localization dictionaries in the returned command objects.
	WithLocalizations *bool `json:"with_localizations,omitzero"`
}
```

ListApplicationCommandsParams holds input parameters for [BotClient.ListApplicationCommands] (DISCORDBOT_LIST_APPLICATION_COMMANDS).

**Campos:**

- `ApplicationID` (`string`) — tag ``json:"application_id"``: ApplicationID: The unique identifier (snowflake ID) of the Discord application.
- `WithLocalizations` (`*bool`) — tag ``json:"with_localizations,omitzero"``: WithLocalizations: Whether to include full localization dictionaries in the returned command objects.

#### `type ListAutoModerationRulesParams` (struct)

```go
type ListAutoModerationRulesParams struct {
	// GuildID: The unique identifier (snowflake ID) of the Discord guild whose auto moderation rules to list.
	GuildID string `json:"guild_id"`
}
```

ListAutoModerationRulesParams holds input parameters for [BotClient.ListAutoModerationRules] (DISCORDBOT_LIST_AUTO_MODERATION_RULES).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild whose auto moderation rules to list.

#### `type ListChannelInvitesParams` (struct)

```go
type ListChannelInvitesParams struct {
	// ChannelID: The ID of the channel to retrieve invites for.
	ChannelID string `json:"channel_id"`
}
```

ListChannelInvitesParams holds input parameters for [BotClient.ListChannelInvites] (DISCORDBOT_LIST_CHANNEL_INVITES).

**Campos:**

- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The ID of the channel to retrieve invites for.

#### `type ListChannelWebhooksParams` (struct)

```go
type ListChannelWebhooksParams struct {
	// ChannelID: The unique identifier of the Discord channel to list webhooks for.
	ChannelID string `json:"channel_id"`
}
```

ListChannelWebhooksParams holds input parameters for [BotClient.ListChannelWebhooks] (DISCORDBOT_LIST_CHANNEL_WEBHOOKS).

**Campos:**

- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The unique identifier of the Discord channel to list webhooks for.

#### `type ListChannelsRequest` (struct)

```go
type ListChannelsRequest struct {
	// GuildID is the server snowflake. When empty, the helper resolves the
	// bot's connected server via DISCORDBOT_GET_CONNECTED_GUILD first.
	GuildID string
}
```

ListChannelsRequest configures [BotClient.ListChannels].

**Campos:**

- `GuildID` (`string`): GuildID is the server snowflake. When empty, the helper resolves the

#### `type ListGuildApplicationCommandPermissionsParams` (struct)

```go
type ListGuildApplicationCommandPermissionsParams struct {
	// GuildID: The unique identifier (snowflake ID) of the guild.
	GuildID string `json:"guild_id"`
	// ApplicationID: The unique identifier (snowflake ID) of the Discord application.
	ApplicationID string `json:"application_id"`
}
```

ListGuildApplicationCommandPermissionsParams holds input parameters for [BotClient.ListGuildApplicationCommandPermissions] (DISCORDBOT_LIST_GUILD_APPLICATION_COMMAND_PERMISSIONS).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the guild.
- `ApplicationID` (`string`) — tag ``json:"application_id"``: ApplicationID: The unique identifier (snowflake ID) of the Discord application.

#### `type ListGuildApplicationCommandsParams` (struct)

```go
type ListGuildApplicationCommandsParams struct {
	// GuildID: The unique identifier (snowflake ID) of the guild to list commands for.
	GuildID string `json:"guild_id"`
	// ApplicationID: The unique identifier (snowflake ID) of the Discord application.
	ApplicationID string `json:"application_id"`
	// WithLocalizations: Whether to include full localization dictionaries in the returned command objects.
	WithLocalizations *bool `json:"with_localizations,omitzero"`
}
```

ListGuildApplicationCommandsParams holds input parameters for [BotClient.ListGuildApplicationCommands] (DISCORDBOT_LIST_GUILD_APPLICATION_COMMANDS).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the guild to list commands for.
- `ApplicationID` (`string`) — tag ``json:"application_id"``: ApplicationID: The unique identifier (snowflake ID) of the Discord application.
- `WithLocalizations` (`*bool`) — tag ``json:"with_localizations,omitzero"``: WithLocalizations: Whether to include full localization dictionaries in the returned command objects.

#### `type ListGuildAuditLogEntriesParams` (struct)

```go
type ListGuildAuditLogEntriesParams struct {
	// After: Retrieve audit log entries after this entry ID for pagination.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of audit log entries to return (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Retrieve audit log entries before this entry ID for pagination.
	Before string `json:"before,omitzero"`
	// UserID: Filter logs by the ID of the user who performed the action.
	UserID string `json:"user_id,omitzero"`
	// GuildID: ID of the Discord guild for which to retrieve audit logs.
	GuildID string `json:"guild_id"`
	// ActionType: Filter logs by a specific audit log event type.
	ActionType *int64 `json:"action_type,omitzero"`
}
```

ListGuildAuditLogEntriesParams holds input parameters for [BotClient.ListGuildAuditLogEntries] (DISCORDBOT_LIST_GUILD_AUDIT_LOG_ENTRIES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Retrieve audit log entries after this entry ID for pagination.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of audit log entries to return (1-100).
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Retrieve audit log entries before this entry ID for pagination.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: Filter logs by the ID of the user who performed the action.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: ID of the Discord guild for which to retrieve audit logs.
- `ActionType` (`*int64`) — tag ``json:"action_type,omitzero"``: ActionType: Filter logs by a specific audit log event type.

#### `type ListGuildBansParams` (struct)

```go
type ListGuildBansParams struct {
	// After: Fetch bans for users with IDs after this user ID.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of bans to return (1-1000).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Fetch bans for users with IDs before this user ID.
	Before string `json:"before,omitzero"`
	// GuildID: The ID of the guild to retrieve bans from.
	GuildID string `json:"guild_id"`
}
```

ListGuildBansParams holds input parameters for [BotClient.ListGuildBans] (DISCORDBOT_LIST_GUILD_BANS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Fetch bans for users with IDs after this user ID.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of bans to return (1-1000).
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Fetch bans for users with IDs before this user ID.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The ID of the guild to retrieve bans from.

#### `type ListGuildChannelsParams` (struct)

```go
type ListGuildChannelsParams struct {
	// GuildID: Identifier of the Discord guild (server) whose channels to list.
	GuildID string `json:"guild_id"`
}
```

ListGuildChannelsParams holds input parameters for [BotClient.ListGuildChannels] (DISCORDBOT_LIST_GUILD_CHANNELS).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: Identifier of the Discord guild (server) whose channels to list.

#### `type ListGuildEmojisParams` (struct)

```go
type ListGuildEmojisParams struct {
	// GuildID: The unique identifier (snowflake ID) of the Discord guild (server) for which to list emojis.
	GuildID string `json:"guild_id"`
}
```

ListGuildEmojisParams holds input parameters for [BotClient.ListGuildEmojis] (DISCORDBOT_LIST_GUILD_EMOJIS).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild (server) for which to list emojis.

#### `type ListGuildIntegrationsParams` (struct)

```go
type ListGuildIntegrationsParams struct {
	// GuildID: The unique identifier of the Discord guild for which to list integrations.
	GuildID string `json:"guild_id"`
}
```

ListGuildIntegrationsParams holds input parameters for [BotClient.ListGuildIntegrations] (DISCORDBOT_LIST_GUILD_INTEGRATIONS).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier of the Discord guild for which to list integrations.

#### `type ListGuildInvitesParams` (struct)

```go
type ListGuildInvitesParams struct {
	// GuildID: The ID of the guild to retrieve active invites from.
	GuildID string `json:"guild_id"`
}
```

ListGuildInvitesParams holds input parameters for [BotClient.ListGuildInvites] (DISCORDBOT_LIST_GUILD_INVITES).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The ID of the guild to retrieve active invites from.

#### `type ListGuildMembersParams` (struct)

```go
type ListGuildMembersParams struct {
	// After: User ID for pagination offset; fetches members with IDs greater than this value.
	After string `json:"after,omitzero"`
	// Limit: Max number of members to return (1-1000).
	Limit *int64 `json:"limit,omitzero"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild (server) to retrieve members from.
	GuildID string `json:"guild_id"`
}
```

ListGuildMembersParams holds input parameters for [BotClient.ListGuildMembers] (DISCORDBOT_LIST_GUILD_MEMBERS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: User ID for pagination offset; fetches members with IDs greater than this value.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Max number of members to return (1-1000).
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild (server) to retrieve members from.

#### `type ListGuildRolesParams` (struct)

```go
type ListGuildRolesParams struct {
	// GuildID: The unique identifier (snowflake ID) of the Discord guild (server) to retrieve roles from.
	GuildID string `json:"guild_id"`
}
```

ListGuildRolesParams holds input parameters for [BotClient.ListGuildRoles] (DISCORDBOT_LIST_GUILD_ROLES).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild (server) to retrieve roles from.

#### `type ListGuildScheduledEventUsersParams` (struct)

```go
type ListGuildScheduledEventUsersParams struct {
	// After: Return users after this user ID for pagination.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of users to return (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Return users before this user ID for pagination.
	Before string `json:"before,omitzero"`
	// EventID: The unique identifier (snowflake ID) of the scheduled event.
	EventID string `json:"event_id"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild.
	GuildID string `json:"guild_id"`
	// WithMember: When true, includes the guild member object for each user in the response.
	WithMember *bool `json:"with_member,omitzero"`
}
```

ListGuildScheduledEventUsersParams holds input parameters for [BotClient.ListGuildScheduledEventUsers] (DISCORDBOT_LIST_GUILD_SCHEDULED_EVENT_USERS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Return users after this user ID for pagination.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of users to return (1-100).
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Return users before this user ID for pagination.
- `EventID` (`string`) — tag ``json:"event_id"``: EventID: The unique identifier (snowflake ID) of the scheduled event.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild.
- `WithMember` (`*bool`) — tag ``json:"with_member,omitzero"``: WithMember: When true, includes the guild member object for each user in the response.

#### `type ListGuildScheduledEventsParams` (struct)

```go
type ListGuildScheduledEventsParams struct {
	// GuildID: The unique identifier (snowflake ID) of the Discord guild whose scheduled events to list.
	GuildID string `json:"guild_id"`
	// WithUserCount: When true, includes the count of users subscribed to each scheduled event.
	WithUserCount *bool `json:"with_user_count,omitzero"`
}
```

ListGuildScheduledEventsParams holds input parameters for [BotClient.ListGuildScheduledEvents] (DISCORDBOT_LIST_GUILD_SCHEDULED_EVENTS).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild whose scheduled events to list.
- `WithUserCount` (`*bool`) — tag ``json:"with_user_count,omitzero"``: WithUserCount: When true, includes the count of users subscribed to each scheduled event.

#### `type ListGuildStickersParams` (struct)

```go
type ListGuildStickersParams struct {
	// GuildID: The unique identifier (snowflake ID) of the Discord guild (server) for which to list stickers.
	GuildID string `json:"guild_id"`
}
```

ListGuildStickersParams holds input parameters for [BotClient.ListGuildStickers] (DISCORDBOT_LIST_GUILD_STICKERS).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild (server) for which to list stickers.

#### `type ListGuildTemplatesParams` (struct)

```go
type ListGuildTemplatesParams struct {
	// GuildID: The unique identifier of the Discord guild for which to retrieve templates.
	GuildID string `json:"guild_id"`
}
```

ListGuildTemplatesParams holds input parameters for [BotClient.ListGuildTemplates] (DISCORDBOT_LIST_GUILD_TEMPLATES).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier of the Discord guild for which to retrieve templates.

#### `type ListGuildVoiceRegionsParams` (struct)

```go
type ListGuildVoiceRegionsParams struct {
	// GuildID: The unique identifier of the Discord guild (server).
	GuildID string `json:"guild_id"`
}
```

ListGuildVoiceRegionsParams holds input parameters for [BotClient.ListGuildVoiceRegions] (DISCORDBOT_LIST_GUILD_VOICE_REGIONS).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier of the Discord guild (server).

#### `type ListGuildsRequest` (struct)

```go
type ListGuildsRequest struct {
	// Before fetches guilds with IDs smaller than this snowflake. Mutually
	// exclusive with After.
	Before string
	// After fetches guilds with IDs larger than this snowflake. Mutually
	// exclusive with Before.
	After string
	// PageSize is the number of guilds per page (1 to 200, default 200).
	PageSize int
	// WithCounts requests approximate member and presence counts.
	WithCounts bool
	// MaxPages bounds the number of API calls (default 10; must be >= 0).
	MaxPages int
	// MaxGuilds bounds total guilds returned (0 means unlimited).
	MaxGuilds int
}
```

ListGuildsRequest configures [UserClient.ListGuilds].

**Campos:**

- `Before` (`string`): Before fetches guilds with IDs smaller than this snowflake. Mutually
- `After` (`string`): After fetches guilds with IDs larger than this snowflake. Mutually
- `PageSize` (`int`): PageSize is the number of guilds per page (1 to 200, default 200).
- `WithCounts` (`bool`): WithCounts requests approximate member and presence counts.
- `MaxPages` (`int`): MaxPages bounds the number of API calls (default 10; must be >= 0).
- `MaxGuilds` (`int`): MaxGuilds bounds total guilds returned (0 means unlimited).

#### `type ListMessageReactionsByEmojiParams` (struct)

```go
type ListMessageReactionsByEmojiParams struct {
	// After: Get users after this user ID, for pagination.
	After string `json:"after,omitzero"`
	// Emoji: Emoji to get reactions for.
	Emoji string `json:"emoji"`
	// Limit: Max number of users to return (1-100, defaults to 25).
	Limit *int64 `json:"limit,omitzero"`
	// ChannelID: ID of the channel containing the message.
	ChannelID string `json:"channel_id"`
	// MessageID: ID of the message to retrieve reactions from.
	MessageID string `json:"message_id"`
}
```

ListMessageReactionsByEmojiParams holds input parameters for [BotClient.ListMessageReactionsByEmoji] (DISCORDBOT_LIST_MESSAGE_REACTIONS_BY_EMOJI).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Get users after this user ID, for pagination.
- `Emoji` (`string`) — tag ``json:"emoji"``: Emoji: Emoji to get reactions for.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Max number of users to return (1-100, defaults to 25).
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: ID of the channel containing the message.
- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID: ID of the message to retrieve reactions from.

#### `type ListMessagesParams` (struct)

```go
type ListMessagesParams struct {
	// After: Get messages after this message ID for forward pagination.
	After string `json:"after,omitzero"`
	// Limit: Max number of messages to return (1-100, defaults to 50).
	Limit *int64 `json:"limit,omitzero"`
	// Around: Get messages around this message ID.
	Around string `json:"around,omitzero"`
	// Before: Get messages before this message ID for backward pagination.
	Before string `json:"before,omitzero"`
	// ChannelID: ID of the Discord channel to fetch messages from.
	ChannelID string `json:"channel_id"`
}
```

ListMessagesParams holds input parameters for [BotClient.ListMessages] (DISCORDBOT_LIST_MESSAGES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Get messages after this message ID for forward pagination.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Max number of messages to return (1-100, defaults to 50).
- `Around` (`string`) — tag ``json:"around,omitzero"``: Around: Get messages around this message ID.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Get messages before this message ID for backward pagination.
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: ID of the Discord channel to fetch messages from.

#### `type ListMyGuildsParams` (struct)

```go
type ListMyGuildsParams struct {
	// After: Return guilds after this guild snowflake for forward pagination.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of guilds to return (1-200).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Return guilds before this guild snowflake for backward pagination.
	Before string `json:"before,omitzero"`
	// WithCounts: Whether to include approximate member and online-presence counts.
	WithCounts *bool `json:"with_counts,omitzero"`
}
```

ListMyGuildsParams holds input parameters for [BotClient.ListMyGuilds] (DISCORDBOT_LIST_MY_GUILDS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Return guilds after this guild snowflake for forward pagination.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of guilds to return (1-200).
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Return guilds before this guild snowflake for backward pagination.
- `WithCounts` (`*bool`) — tag ``json:"with_counts,omitzero"``: WithCounts: Whether to include approximate member and online-presence counts.

#### `type ListMyPrivateArchivedThreadsParams` (struct)

```go
type ListMyPrivateArchivedThreadsParams struct {
	// Limit: Maximum number of threads to return (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Before: ISO8601 timestamp or thread ID.
	Before string `json:"before,omitzero"`
	// ChannelID: The ID of the channel to retrieve private archived threads from.
	ChannelID string `json:"channel_id"`
}
```

ListMyPrivateArchivedThreadsParams holds input parameters for [BotClient.ListMyPrivateArchivedThreads] (DISCORDBOT_LIST_MY_PRIVATE_ARCHIVED_THREADS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of threads to return (1-100).
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: ISO8601 timestamp or thread ID.
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The ID of the channel to retrieve private archived threads from.

#### `type ListPinnedMessagesParams` (struct)

```go
type ListPinnedMessagesParams struct {
	// ChannelID: ID of the Discord channel to retrieve pinned messages from.
	ChannelID string `json:"channel_id"`
}
```

ListPinnedMessagesParams holds input parameters for [BotClient.ListPinnedMessages] (DISCORDBOT_LIST_PINNED_MESSAGES).

**Campos:**

- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: ID of the Discord channel to retrieve pinned messages from.

#### `type ListPrivateArchivedThreadsParams` (struct)

```go
type ListPrivateArchivedThreadsParams struct {
	// Limit: Maximum number of threads to return (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Before: ISO8601 timestamp or thread ID.
	Before string `json:"before,omitzero"`
	// ChannelID: The ID of the channel to retrieve private archived threads from.
	ChannelID string `json:"channel_id"`
}
```

ListPrivateArchivedThreadsParams holds input parameters for [BotClient.ListPrivateArchivedThreads] (DISCORDBOT_LIST_PRIVATE_ARCHIVED_THREADS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of threads to return (1-100).
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: ISO8601 timestamp or thread ID.
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The ID of the channel to retrieve private archived threads from.

#### `type ListPublicArchivedThreadsParams` (struct)

```go
type ListPublicArchivedThreadsParams struct {
	// Limit: Maximum number of threads to return (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Before: ISO8601 timestamp or thread ID.
	Before string `json:"before,omitzero"`
	// ChannelID: The ID of the channel to retrieve public archived threads from.
	ChannelID string `json:"channel_id"`
}
```

ListPublicArchivedThreadsParams holds input parameters for [BotClient.ListPublicArchivedThreads] (DISCORDBOT_LIST_PUBLIC_ARCHIVED_THREADS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of threads to return (1-100).
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: ISO8601 timestamp or thread ID.
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The ID of the channel to retrieve public archived threads from.

#### `type ListStickerPacksParams` (struct)

```go
type ListStickerPacksParams struct {
}
```

ListStickerPacksParams holds input parameters for [BotClient.ListStickerPacks] (DISCORDBOT_LIST_STICKER_PACKS).

#### `type ListThreadMembersParams` (struct)

```go
type ListThreadMembersParams struct {
	// After: User ID to paginate from, returning members after this ID.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of thread members to return (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// ChannelID: The ID of the thread to retrieve members from.
	ChannelID string `json:"channel_id"`
	// WithMember: If true, includes the full guild member object for each thread member.
	WithMember *bool `json:"with_member,omitzero"`
}
```

ListThreadMembersParams holds input parameters for [BotClient.ListThreadMembers] (DISCORDBOT_LIST_THREAD_MEMBERS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: User ID to paginate from, returning members after this ID.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of thread members to return (1-100).
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The ID of the thread to retrieve members from.
- `WithMember` (`*bool`) — tag ``json:"with_member,omitzero"``: WithMember: If true, includes the full guild member object for each thread member.

#### `type ListVoiceRegionsParams` (struct)

```go
type ListVoiceRegionsParams struct {
}
```

ListVoiceRegionsParams holds input parameters for [BotClient.ListVoiceRegions] (DISCORDBOT_LIST_VOICE_REGIONS).

#### `type MentionPolicy` (struct)

```go
type MentionPolicy struct {
	// AllowEveryone permits @everyone and @here notifications.
	AllowEveryone bool
	// AllowRoles permits role mention notifications (<@&role_id>). When RoleIDs
	// is empty, all role mentions in content are allowed; when RoleIDs is set,
	// only those roles are notified.
	AllowRoles bool
	// RoleIDs restricts role notifications to the listed role snowflakes
	// (up to 100). Requires AllowRoles: true.
	RoleIDs []string
	// AllowUsers permits notifying any user mentioned with <@user_id> in the
	// message content. Mutually exclusive with UserIDs.
	AllowUsers bool
	// UserIDs restricts user notifications to the listed user snowflakes
	// (up to 100), leaving all other <@id> mentions silent. Mutually exclusive
	// with AllowUsers.
	UserIDs []string
	// RepliedUser notifies the author of the message being replied to
	// (used by [BotClient.ReplyMessage]; defaults to false).
	RepliedUser bool
}
```

MentionPolicy controls which mentions in message content trigger Discord
notifications (allowed_mentions).

Safe default: zero value sends {"parse":[]}, which suppresses ALL
notifications — including @everyone, @here, roles, and individual user
mentions (<@user_id>). To notify specific users, pass their snowflake IDs
in UserIDs (recommended) or set AllowUsers: true to allow all user mentions
in the text. To allow @everyone/@here, set AllowEveryone: true. To allow
role mentions, set AllowRoles: true (and optionally restrict to RoleIDs).

**Campos:**

- `AllowEveryone` (`bool`): AllowEveryone permits @everyone and @here notifications.
- `AllowRoles` (`bool`): AllowRoles permits role mention notifications (<@&role_id>). When RoleIDs
- `RoleIDs` (`[]string`): RoleIDs restricts role notifications to the listed role snowflakes
- `AllowUsers` (`bool`): AllowUsers permits notifying any user mentioned with <@user_id> in the
- `UserIDs` (`[]string`): UserIDs restricts user notifications to the listed user snowflakes
- `RepliedUser` (`bool`): RepliedUser notifies the author of the message being replied to

#### `type Message` (struct)

```go
type Message struct {
	// ID is the message snowflake string.
	ID string
	// ChannelID is the channel snowflake string.
	ChannelID string
	// GuildID is the server snowflake string when present.
	GuildID string
	// AuthorID is the author user snowflake string.
	AuthorID string
	// AuthorUsername is the author username when present.
	AuthorUsername string
	// Content is the message text. May be empty if the bot lacks the
	// MESSAGE_CONTENT privileged intent or READ_MESSAGE_HISTORY permission.
	Content string
	// Timestamp is the ISO-8601 creation timestamp.
	Timestamp string
	// EditedTimestamp is non-nil only when the message was edited.
	EditedTimestamp *string
	// Pinned is non-nil when reported by Discord.
	Pinned *bool
}
```

Message represents a decoded Discord channel message with snowflake IDs kept
as strings.

**Campos:**

- `ID` (`string`): ID is the message snowflake string.
- `ChannelID` (`string`): ChannelID is the channel snowflake string.
- `GuildID` (`string`): GuildID is the server snowflake string when present.
- `AuthorID` (`string`): AuthorID is the author user snowflake string.
- `AuthorUsername` (`string`): AuthorUsername is the author username when present.
- `Content` (`string`): Content is the message text. May be empty if the bot lacks the
- `Timestamp` (`string`): Timestamp is the ISO-8601 creation timestamp.
- `EditedTimestamp` (`*string`): EditedTimestamp is non-nil only when the message was edited.
- `Pinned` (`*bool`): Pinned is non-nil when reported by Discord.

#### `type MessageResult` (struct)

```go
type MessageResult struct {
	// ID is the created message snowflake.
	ID string
	// ChannelID is the destination channel snowflake.
	ChannelID string
	// GuildID is the server snowflake when returned by Discord.
	GuildID string
	// Timestamp is the ISO-8601 creation timestamp when returned.
	Timestamp string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the unmodified JSON response payload.
	Raw json.RawMessage
}
```

MessageResult holds the structured output of [BotClient.SendMessage] and
[BotClient.ReplyMessage].

**Campos:**

- `ID` (`string`): ID is the created message snowflake.
- `ChannelID` (`string`): ChannelID is the destination channel snowflake.
- `GuildID` (`string`): GuildID is the server snowflake when returned by Discord.
- `Timestamp` (`string`): Timestamp is the ISO-8601 creation timestamp when returned.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw holds the unmodified JSON response payload.

**Métodos:**

```go
func (r MessageResult) GoString() string
```

- **Retornos:** `string`

GoString implements [fmt.GoStringer] omitting Raw payload bytes.

```go
func (r MessageResult) String() string
```

- **Retornos:** `string`

String implements [fmt.Stringer] omitting Raw payload bytes.

#### `type PinMessageParams` (struct)

```go
type PinMessageParams struct {
	// ChannelID: ID of the channel containing the message to pin.
	ChannelID string `json:"channel_id"`
	// MessageID: ID of the message to pin.
	MessageID string `json:"message_id"`
}
```

PinMessageParams holds input parameters for [BotClient.PinMessage] (DISCORDBOT_PIN_MESSAGE).

**Campos:**

- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: ID of the channel containing the message to pin.
- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID: ID of the message to pin.

#### `type PreviewPruneGuildParams` (struct)

```go
type PreviewPruneGuildParams struct {
	// Days: Number of days of inactivity (1-30).
	Days *int64 `json:"days,omitzero"`
	// GuildID: The unique identifier of the Discord guild for which to preview the prune operation.
	GuildID string `json:"guild_id"`
	// IncludeRoles: List of role IDs to include when calculating prune count.
	IncludeRoles []string `json:"include_roles,omitzero"`
}
```

PreviewPruneGuildParams holds input parameters for [BotClient.PreviewPruneGuild] (DISCORDBOT_PREVIEW_PRUNE_GUILD).

**Campos:**

- `Days` (`*int64`) — tag ``json:"days,omitzero"``: Days: Number of days of inactivity (1-30).
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier of the Discord guild for which to preview the prune operation.
- `IncludeRoles` (`[]string`) — tag ``json:"include_roles,omitzero"``: IncludeRoles: List of role IDs to include when calculating prune count.

#### `type ProviderError` (struct)

```go
type ProviderError struct {
	// ToolSlug is the executed Discord or Discord Bot tool slug.
	ToolSlug string
	// LogID is the Composio execution log identifier for debugging.
	LogID string
	// Message is the sanitized error message reported by the execution.
	Message string
	// Code is the upstream error code or reason extracted from the provider
	// payload when available.
	Code string
	// Status is the upstream HTTP status code when reported.
	Status int
	// Data holds the raw JSON data payload returned alongside the failure.
	Data json.RawMessage
	// Err is the underlying [*composio.ToolExecutionError].
	Err *composio.ToolExecutionError
}
```

ProviderError represents a failure that originated in the Discord API
while executing a Composio Discord or Discord Bot tool. It wraps the
underlying [*composio.ToolExecutionError] and adds upstream provider fields
such as Code and Status.

**Campos:**

- `ToolSlug` (`string`): ToolSlug is the executed Discord or Discord Bot tool slug.
- `LogID` (`string`): LogID is the Composio execution log identifier for debugging.
- `Message` (`string`): Message is the sanitized error message reported by the execution.
- `Code` (`string`): Code is the upstream error code or reason extracted from the provider
- `Status` (`int`): Status is the upstream HTTP status code when reported.
- `Data` (`json.RawMessage`): Data holds the raw JSON data payload returned alongside the failure.
- `Err` (`*composio.ToolExecutionError`): Err is the underlying [*composio.ToolExecutionError].

**Métodos:**

```go
func (e *ProviderError) Error() string
```

- **Retornos:** `string`

Error implements the error interface with bounded length and sanitized text.

```go
func (e *ProviderError) Is(target error) bool
```

- **Parâmetros:** `target error`
- **Retornos:** `bool`

Is reports whether target matches [ErrProviderAPI] or
[composio.ErrProviderError].

```go
func (e *ProviderError) Unwrap() error
```

- **Retornos:** `error`

Unwrap returns the underlying [*composio.ToolExecutionError] so callers can
inspect it with [errors.Is] and [errors.As].

#### `type PruneGuildParams` (struct)

```go
type PruneGuildParams struct {
	// Days: Number of days a member must be inactive (1-30, default 7) to be eligible for pruning.
	Days *int64 `json:"days,omitzero"`
	// GuildID: ID of the Discord guild for member pruning.
	GuildID string `json:"guild_id"`
	// IncludeRoles: List of role IDs.
	IncludeRoles []string `json:"include_roles,omitzero"`
	// ComputePruneCount: If true (default), returns the actual count of pruned members.
	ComputePruneCount *bool `json:"compute_prune_count,omitzero"`
}
```

PruneGuildParams holds input parameters for [BotClient.PruneGuild] (DISCORDBOT_PRUNE_GUILD).

**Campos:**

- `Days` (`*int64`) — tag ``json:"days,omitzero"``: Days: Number of days a member must be inactive (1-30, default 7) to be eligible for pruning.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: ID of the Discord guild for member pruning.
- `IncludeRoles` (`[]string`) — tag ``json:"include_roles,omitzero"``: IncludeRoles: List of role IDs.
- `ComputePruneCount` (`*bool`) — tag ``json:"compute_prune_count,omitzero"``: ComputePruneCount: If true (default), returns the actual count of pruned members.

#### `type PutGuildsOnboardingParams` (struct)

```go
type PutGuildsOnboardingParams struct {
	// Mode: Onboarding mode (0 = ONBOARDING_DEFAULT, 1 = ONBOARDING_ADVANCED).
	Mode *int64 `json:"mode,omitzero"`
	// Enabled: If true, the guild's onboarding flow is active.
	Enabled *bool `json:"enabled,omitzero"`
	// Prompts: Up to 5 onboarding prompts for the guild.
	Prompts []json.RawMessage `json:"prompts,omitzero"`
	// GuildID: Guild's unique ID (snowflake) for which onboarding settings are being updated.
	GuildID string `json:"guild_id"`
	// DefaultChannelIDs: Up to 7 channel IDs new members join post-onboarding.
	DefaultChannelIDs []string `json:"default_channel_ids,omitzero"`
}
```

PutGuildsOnboardingParams holds input parameters for [BotClient.PutGuildsOnboarding] (DISCORDBOT_PUT_GUILDS_ONBOARDING).

**Campos:**

- `Mode` (`*int64`) — tag ``json:"mode,omitzero"``: Mode: Onboarding mode (0 = ONBOARDING_DEFAULT, 1 = ONBOARDING_ADVANCED).
- `Enabled` (`*bool`) — tag ``json:"enabled,omitzero"``: Enabled: If true, the guild's onboarding flow is active.
- `Prompts` (`[]json.RawMessage`) — tag ``json:"prompts,omitzero"``: Prompts: Up to 5 onboarding prompts for the guild.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: Guild's unique ID (snowflake) for which onboarding settings are being updated.
- `DefaultChannelIDs` (`[]string`) — tag ``json:"default_channel_ids,omitzero"``: DefaultChannelIDs: Up to 7 channel IDs new members join post-onboarding.

#### `type ReorderGuildRolesParams` (struct)

```go
type ReorderGuildRolesParams struct {
	// GuildID: The unique identifier (snowflake ID) of the guild.
	GuildID string `json:"guild_id"`
	// RolePositions: Roles to reorder.
	RolePositions []json.RawMessage `json:"role_positions"`
	// AuditLogReason: Reason to record in the guild audit log (1-512 characters).
	AuditLogReason string `json:"audit_log_reason,omitzero"`
}
```

ReorderGuildRolesParams holds input parameters for [BotClient.ReorderGuildRoles] (DISCORDBOT_REORDER_GUILD_ROLES).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the guild.
- `RolePositions` (`[]json.RawMessage`) — tag ``json:"role_positions"``: RolePositions: Roles to reorder.
- `AuditLogReason` (`string`) — tag ``json:"audit_log_reason,omitzero"``: AuditLogReason: Reason to record in the guild audit log (1-512 characters).

#### `type ReplyMessageRequest` (struct)

```go
type ReplyMessageRequest struct {
	// ChannelID is the channel snowflake containing MessageID (required).
	ChannelID string
	// MessageID is the target message snowflake to reply to (required).
	MessageID string
	// Content is the reply text preserved verbatim without TrimSpace
	// (max 2000 Unicode code points). Required if Embeds is empty.
	Content string
	// Embeds holds up to 10 rich embeds.
	Embeds []Embed
	// FailIfNotExists controls Discord's message_reference.fail_if_not_exists.
	// Discord defaults to true; pass a pointer to false to send false explicitly.
	FailIfNotExists *bool
	// PingRepliedUser notifies the replied message's author when true.
	// Defaults to false for safety.
	PingRepliedUser bool
	// TTS sends a text-to-speech message when true.
	TTS bool
	// SuppressEmbeds sets the SUPPRESS_EMBEDS message flag when true.
	SuppressEmbeds bool
	// SuppressNotifications sets the SUPPRESS_NOTIFICATIONS flag when true.
	SuppressNotifications bool
	// Mentions controls allowed_mentions. Zero value suppresses all pings,
	// including individual user mentions (<@id>).
	Mentions MentionPolicy
}
```

ReplyMessageRequest configures [BotClient.ReplyMessage].

**Campos:**

- `ChannelID` (`string`): ChannelID is the channel snowflake containing MessageID (required).
- `MessageID` (`string`): MessageID is the target message snowflake to reply to (required).
- `Content` (`string`): Content is the reply text preserved verbatim without TrimSpace
- `Embeds` (`[]Embed`): Embeds holds up to 10 rich embeds.
- `FailIfNotExists` (`*bool`): FailIfNotExists controls Discord's message_reference.fail_if_not_exists.
- `PingRepliedUser` (`bool`): PingRepliedUser notifies the replied message's author when true.
- `TTS` (`bool`): TTS sends a text-to-speech message when true.
- `SuppressEmbeds` (`bool`): SuppressEmbeds sets the SUPPRESS_EMBEDS message flag when true.
- `SuppressNotifications` (`bool`): SuppressNotifications sets the SUPPRESS_NOTIFICATIONS flag when true.
- `Mentions` (`MentionPolicy`): Mentions controls allowed_mentions. Zero value suppresses all pings,

#### `type SearchGuildMembersParams` (struct)

```go
type SearchGuildMembersParams struct {
	// Limit: Maximum number of members to return (1-1000).
	Limit *int64 `json:"limit,omitzero"`
	// Query: The query string to match against usernames or nicknames.
	Query string `json:"query"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild (server) to search within.
	GuildID string `json:"guild_id"`
}
```

SearchGuildMembersParams holds input parameters for [BotClient.SearchGuildMembers] (DISCORDBOT_SEARCH_GUILD_MEMBERS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of members to return (1-1000).
- `Query` (`string`) — tag ``json:"query"``: Query: The query string to match against usernames or nicknames.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild (server) to search within.

#### `type SearchGuildMessagesParams` (struct)

```go
type SearchGuildMessagesParams struct {
	// Limit: Maximum number of result groups to return, from 1 through 25.
	Limit *int64 `json:"limit,omitzero"`
	// MaxID: Newest message snowflake boundary to include.
	MaxID string `json:"max_id,omitzero"`
	// MinID: Oldest message snowflake boundary to include.
	MinID string `json:"min_id,omitzero"`
	// Offset: Result offset from 0 through 9975.
	Offset *int64 `json:"offset,omitzero"`
	// Content: Message text to search for, up to 1024 characters.
	Content string `json:"content,omitzero"`
	// SortBy: Rank results by relevance or message timestamp.
	SortBy string `json:"sort_by,omitzero"`
	// GuildID: Guild snowflake to search.
	GuildID string `json:"guild_id"`
	// AuthorID: One to 100 unique author snowflakes to include.
	AuthorID []string `json:"author_id,omitzero"`
	// ChannelID: One to 500 unique channel snowflakes to search within.
	ChannelID []string `json:"channel_id,omitzero"`
	// SortOrder: Return results in ascending or descending order.
	SortOrder string `json:"sort_order,omitzero"`
}
```

SearchGuildMessagesParams holds input parameters for [BotClient.SearchGuildMessages] (DISCORDBOT_SEARCH_GUILD_MESSAGES).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of result groups to return, from 1 through 25.
- `MaxID` (`string`) — tag ``json:"max_id,omitzero"``: MaxID: Newest message snowflake boundary to include.
- `MinID` (`string`) — tag ``json:"min_id,omitzero"``: MinID: Oldest message snowflake boundary to include.
- `Offset` (`*int64`) — tag ``json:"offset,omitzero"``: Offset: Result offset from 0 through 9975.
- `Content` (`string`) — tag ``json:"content,omitzero"``: Content: Message text to search for, up to 1024 characters.
- `SortBy` (`string`) — tag ``json:"sort_by,omitzero"``: SortBy: Rank results by relevance or message timestamp.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: Guild snowflake to search.
- `AuthorID` (`[]string`) — tag ``json:"author_id,omitzero"``: AuthorID: One to 100 unique author snowflakes to include.
- `ChannelID` (`[]string`) — tag ``json:"channel_id,omitzero"``: ChannelID: One to 500 unique channel snowflakes to search within.
- `SortOrder` (`string`) — tag ``json:"sort_order,omitzero"``: SortOrder: Return results in ascending or descending order.

#### `type Secret` (struct)

```go
type Secret struct {
	// value holds the unexported sensitive string.
	value string
}
```

Secret wraps a sensitive credential such as a Discord webhook token or full
webhook URL so it cannot leak through fmt formatting, logs, or JSON/text
marshaling. Call [Secret.Expose] only at the boundary that needs the raw
value.

**Construtores:**

```go
func NewSecret(v string) Secret
```

- **Parâmetros:** `v string`
- **Retornos:** `Secret`

NewSecret wraps v in a [Secret]. Leading and trailing whitespace is trimmed.

**Métodos:**

```go
func (s Secret) Expose() string
```

- **Retornos:** `string`

Expose returns the raw underlying secret value.

```go
func (s Secret) Format(f fmt.State, verb rune)
```

- **Parâmetros:** `f fmt.State`, `verb rune`

Format implements [fmt.Formatter], ensuring every verb (%v, %+v, %#v, %s, %q)
prints only the redacted placeholder.

```go
func (s Secret) GoString() string
```

- **Retornos:** `string`

GoString implements [fmt.GoStringer], always returning a redacted form so
%#v and %+v never reveal the secret.

```go
func (s Secret) IsEmpty() bool
```

- **Retornos:** `bool`

IsEmpty reports whether the secret holds no non-whitespace characters.

```go
func (s Secret) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implements [encoding/json.Marshaler] by redacting the value.

```go
func (s Secret) MarshalText() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalText implements [encoding.TextMarshaler] by redacting the value.

```go
func (s Secret) String() string
```

- **Retornos:** `string`

String implements [fmt.Stringer], always returning [redactedPlaceholder].

#### `type SendMessageRequest` (struct)

```go
type SendMessageRequest struct {
	// ChannelID is the target channel or thread snowflake (required).
	ChannelID string
	// Content is the message text preserved verbatim without TrimSpace
	// (max 2000 Unicode code points). Required if Embeds is empty.
	Content string
	// Embeds holds up to 10 rich embeds.
	Embeds []Embed
	// TTS sends a text-to-speech message when true.
	TTS bool
	// SuppressEmbeds sets the SUPPRESS_EMBEDS message flag when true.
	SuppressEmbeds bool
	// SuppressNotifications sets the SUPPRESS_NOTIFICATIONS flag when true.
	SuppressNotifications bool
	// Mentions controls allowed_mentions. Zero value suppresses all pings,
	// including individual user mentions (<@id>).
	Mentions MentionPolicy
}
```

SendMessageRequest configures [BotClient.SendMessage].

**Campos:**

- `ChannelID` (`string`): ChannelID is the target channel or thread snowflake (required).
- `Content` (`string`): Content is the message text preserved verbatim without TrimSpace
- `Embeds` (`[]Embed`): Embeds holds up to 10 rich embeds.
- `TTS` (`bool`): TTS sends a text-to-speech message when true.
- `SuppressEmbeds` (`bool`): SuppressEmbeds sets the SUPPRESS_EMBEDS message flag when true.
- `SuppressNotifications` (`bool`): SuppressNotifications sets the SUPPRESS_NOTIFICATIONS flag when true.
- `Mentions` (`MentionPolicy`): Mentions controls allowed_mentions. Zero value suppresses all pings,

#### `type SendWebhookRequest` (struct)

```go
type SendWebhookRequest struct {
	// WebhookID is the webhook snowflake. Mutually exclusive with WebhookURL.
	WebhookID string
	// WebhookToken is the secret webhook token wrapped in [Secret]. Mutually
	// exclusive with WebhookURL.
	WebhookToken Secret
	// WebhookURL is the full official Discord webhook URL wrapped in [Secret]
	// (https://discord.com/api/webhooks/<id>/<token> or official ptb/canary/
	// discordapp.com hosts). Mutually exclusive with WebhookID/WebhookToken.
	WebhookURL Secret
	// Content is the message text preserved verbatim without TrimSpace
	// (max 2000 Unicode code points).
	Content string
	// Embeds holds up to 10 rich embeds.
	Embeds []Embed
	// Poll is an optional Discord poll JSON object.
	Poll json.RawMessage
	// Username overrides the webhook display name (max 80 Unicode code points).
	Username string
	// AvatarURL overrides the webhook avatar URL (must be https).
	AvatarURL string
	// ThreadID posts into an existing thread snowflake. Mutually exclusive with
	// ThreadName.
	ThreadID string
	// ThreadName creates a new forum thread (max 100 Unicode code points).
	// Mutually exclusive with ThreadID.
	ThreadName string
	// AppliedTags applies forum tag snowflakes. Only valid with ThreadName.
	AppliedTags []string
	// Wait controls DISCORDBOT_EXECUTE_WEBHOOK's wait flag. Discord/Composio
	// defaults to true; pass a pointer to false to send false explicitly.
	Wait *bool
	// TTS sends a text-to-speech message when true.
	TTS bool
	// SuppressEmbeds sets the SUPPRESS_EMBEDS flag when true.
	SuppressEmbeds bool
	// SuppressNotifications sets the SUPPRESS_NOTIFICATIONS flag when true.
	SuppressNotifications bool
	// Mentions controls allowed_mentions. Zero value suppresses all pings,
	// including individual user mentions (<@id>).
	Mentions MentionPolicy
}
```

SendWebhookRequest configures [BotClient.SendWebhook]. Provide either
WebhookID + WebhookToken or WebhookURL (mutually exclusive).

**Campos:**

- `WebhookID` (`string`): WebhookID is the webhook snowflake. Mutually exclusive with WebhookURL.
- `WebhookToken` (`Secret`): WebhookToken is the secret webhook token wrapped in [Secret]. Mutually
- `WebhookURL` (`Secret`): WebhookURL is the full official Discord webhook URL wrapped in [Secret]
- `Content` (`string`): Content is the message text preserved verbatim without TrimSpace
- `Embeds` (`[]Embed`): Embeds holds up to 10 rich embeds.
- `Poll` (`json.RawMessage`): Poll is an optional Discord poll JSON object.
- `Username` (`string`): Username overrides the webhook display name (max 80 Unicode code points).
- `AvatarURL` (`string`): AvatarURL overrides the webhook avatar URL (must be https).
- `ThreadID` (`string`): ThreadID posts into an existing thread snowflake. Mutually exclusive with
- `ThreadName` (`string`): ThreadName creates a new forum thread (max 100 Unicode code points).
- `AppliedTags` (`[]string`): AppliedTags applies forum tag snowflakes. Only valid with ThreadName.
- `Wait` (`*bool`): Wait controls DISCORDBOT_EXECUTE_WEBHOOK's wait flag. Discord/Composio
- `TTS` (`bool`): TTS sends a text-to-speech message when true.
- `SuppressEmbeds` (`bool`): SuppressEmbeds sets the SUPPRESS_EMBEDS flag when true.
- `SuppressNotifications` (`bool`): SuppressNotifications sets the SUPPRESS_NOTIFICATIONS flag when true.
- `Mentions` (`MentionPolicy`): Mentions controls allowed_mentions. Zero value suppresses all pings,

#### `type SetChannelPermissionOverwriteParams` (struct)

```go
type SetChannelPermissionOverwriteParams struct {
	// Deny: Bitwise value of Discord permission flags to deny as a string.
	Deny string `json:"deny,omitzero"`
	// Type: Type of entity overwrite_id refers to: 0 for a role or 1 for a member (user).
	Type int64 `json:"type"`
	// Allow: Bitwise value of Discord permission flags to grant as a string.
	Allow string `json:"allow,omitzero"`
	// ChannelID: The unique identifier of the Discord channel where the permission overwrite will be applied.
	ChannelID string `json:"channel_id"`
	// OverwriteID: The unique identifier of the role or member (user) to whom the permission overwrite applies.
	OverwriteID string `json:"overwrite_id"`
}
```

SetChannelPermissionOverwriteParams holds input parameters for [BotClient.SetChannelPermissionOverwrite] (DISCORDBOT_SET_CHANNEL_PERMISSION_OVERWRITE).

**Campos:**

- `Deny` (`string`) — tag ``json:"deny,omitzero"``: Deny: Bitwise value of Discord permission flags to deny as a string.
- `Type` (`int64`) — tag ``json:"type"``: Type: Type of entity overwrite_id refers to: 0 for a role or 1 for a member (user).
- `Allow` (`string`) — tag ``json:"allow,omitzero"``: Allow: Bitwise value of Discord permission flags to grant as a string.
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The unique identifier of the Discord channel where the permission overwrite will be applied.
- `OverwriteID` (`string`) — tag ``json:"overwrite_id"``: OverwriteID: The unique identifier of the role or member (user) to whom the permission overwrite applies.

#### `type SyncGuildTemplateParams` (struct)

```go
type SyncGuildTemplateParams struct {
	// GuildID: The unique identifier of the Discord guild that is the source of the template.
	GuildID string `json:"guild_id"`
	// TemplateCode: The unique code of the guild template to be synchronized.
	TemplateCode string `json:"template_code"`
}
```

SyncGuildTemplateParams holds input parameters for [BotClient.SyncGuildTemplate] (DISCORDBOT_SYNC_GUILD_TEMPLATE).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier of the Discord guild that is the source of the template.
- `TemplateCode` (`string`) — tag ``json:"template_code"``: TemplateCode: The unique code of the guild template to be synchronized.

#### `type TestAuthParams` (struct)

```go
type TestAuthParams struct {
}
```

TestAuthParams holds input parameters for [BotClient.TestAuth] (DISCORDBOT_TEST_AUTH).

#### `type ThreadInitialMessage` (struct)

```go
type ThreadInitialMessage struct {
	// Content is the initial message text preserved verbatim without TrimSpace.
	Content string
	// Embeds holds up to 10 embeds for the initial message.
	Embeds []Embed
	// Mentions controls allowed_mentions (safe default suppresses all pings).
	Mentions MentionPolicy
}
```

ThreadInitialMessage defines the first message when creating a forum or media
thread via [BotClient.OpenThread].

**Campos:**

- `Content` (`string`): Content is the initial message text preserved verbatim without TrimSpace.
- `Embeds` (`[]Embed`): Embeds holds up to 10 embeds for the initial message.
- `Mentions` (`MentionPolicy`): Mentions controls allowed_mentions (safe default suppresses all pings).

#### `type ThreadResult` (struct)

```go
type ThreadResult struct {
	// ID is the created thread channel snowflake.
	ID string
	// ParentID is the parent channel snowflake.
	ParentID string
	// Name is the thread name.
	Name string
	// Type is the Discord thread channel type when returned.
	Type *int
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the unmodified JSON response payload.
	Raw json.RawMessage
}
```

ThreadResult holds the created thread returned by [BotClient.OpenThread].

**Campos:**

- `ID` (`string`): ID is the created thread channel snowflake.
- `ParentID` (`string`): ParentID is the parent channel snowflake.
- `Name` (`string`): Name is the thread name.
- `Type` (`*int`): Type is the Discord thread channel type when returned.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw holds the unmodified JSON response payload.

**Métodos:**

```go
func (r ThreadResult) GoString() string
```

- **Retornos:** `string`

GoString implements [fmt.GoStringer] omitting Raw payload bytes.

```go
func (r ThreadResult) String() string
```

- **Retornos:** `string`

String implements [fmt.Stringer] omitting Raw payload bytes.

#### `type ToolResult` (struct)

```go
type ToolResult struct {
	// LogID is the Composio execution log identifier.
	LogID string
	// Data holds the raw JSON data returned by the tool.
	Data json.RawMessage
	// SessionInfo holds any session metadata returned alongside the execution.
	SessionInfo json.RawMessage
}
```

ToolResult holds the structured output returned by a Composio Discord or
Discord Bot tool execution. Its [ToolResult.String] and [ToolResult.GoString]
methods omit raw payloads so secrets (such as webhook tokens) returned in
Data are never printed accidentally.

**Campos:**

- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Data` (`json.RawMessage`): Data holds the raw JSON data returned by the tool.
- `SessionInfo` (`json.RawMessage`): SessionInfo holds any session metadata returned alongside the execution.

**Métodos:**

```go
func (r ToolResult) Decode(dst any) error
```

- **Parâmetros:** `dst any`
- **Retornos:** `error`

Decode unmarshals r.Data (handling both JSON objects/arrays and JSON-encoded
strings) into dst.

```go
func (r ToolResult) GoString() string
```

- **Retornos:** `string`

GoString implements [fmt.GoStringer] without printing raw payload bytes.

```go
func (r ToolResult) String() string
```

- **Retornos:** `string`

String implements [fmt.Stringer] without printing raw payload bytes.

#### `type TriggerTypingIndicatorParams` (struct)

```go
type TriggerTypingIndicatorParams struct {
	// ChannelID: The unique identifier of the Discord channel where the typing indicator should be displayed.
	ChannelID string `json:"channel_id"`
}
```

TriggerTypingIndicatorParams holds input parameters for [BotClient.TriggerTypingIndicator] (DISCORDBOT_TRIGGER_TYPING_INDICATOR).

**Campos:**

- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The unique identifier of the Discord channel where the typing indicator should be displayed.

#### `type UnbanUserFromGuildParams` (struct)

```go
type UnbanUserFromGuildParams struct {
	// UserID: The ID of the user to unban.
	UserID string `json:"user_id"`
	// GuildID: The ID of the guild to remove the ban from.
	GuildID string `json:"guild_id"`
}
```

UnbanUserFromGuildParams holds input parameters for [BotClient.UnbanUserFromGuild] (DISCORDBOT_UNBAN_USER_FROM_GUILD).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The ID of the user to unban.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The ID of the guild to remove the ban from.

#### `type UnpinMessageParams` (struct)

```go
type UnpinMessageParams struct {
	// ChannelID: ID of the channel containing the pinned message.
	ChannelID string `json:"channel_id"`
	// MessageID: ID of the message to unpin.
	MessageID string `json:"message_id"`
}
```

UnpinMessageParams holds input parameters for [BotClient.UnpinMessage] (DISCORDBOT_UNPIN_MESSAGE).

**Campos:**

- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: ID of the channel containing the pinned message.
- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID: ID of the message to unpin.

#### `type UpdateApplicationCommandParams` (struct)

```go
type UpdateApplicationCommandParams struct {
	// Name: New name for the command (1-32 characters).
	Name string `json:"name,omitzero"`
	// Options: New list of command option objects.
	Options []json.RawMessage `json:"options,omitzero"`
	// CommandID: The unique identifier (snowflake ID) of the command to update.
	CommandID string `json:"command_id"`
	// Description: New description for the command (1-100 characters).
	Description string `json:"description,omitzero"`
	// DmPermission: Whether the command is available in DMs with the app.
	DmPermission *bool `json:"dm_permission,omitzero"`
	// ApplicationID: The unique identifier (snowflake ID) of the Discord application.
	ApplicationID string `json:"application_id"`
	// NameLocalizations: Localization dictionary mapping locale codes to localized names.
	NameLocalizations json.RawMessage `json:"name_localizations,omitzero"`
	// DescriptionLocalizations: Localization dictionary mapping locale codes to localized descriptions.
	DescriptionLocalizations json.RawMessage `json:"description_localizations,omitzero"`
	// DefaultMemberPermissions: Bitwise permission flags string.
	DefaultMemberPermissions string `json:"default_member_permissions,omitzero"`
}
```

UpdateApplicationCommandParams holds input parameters for [BotClient.UpdateApplicationCommand] (DISCORDBOT_UPDATE_APPLICATION_COMMAND).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: New name for the command (1-32 characters).
- `Options` (`[]json.RawMessage`) — tag ``json:"options,omitzero"``: Options: New list of command option objects.
- `CommandID` (`string`) — tag ``json:"command_id"``: CommandID: The unique identifier (snowflake ID) of the command to update.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: New description for the command (1-100 characters).
- `DmPermission` (`*bool`) — tag ``json:"dm_permission,omitzero"``: DmPermission: Whether the command is available in DMs with the app.
- `ApplicationID` (`string`) — tag ``json:"application_id"``: ApplicationID: The unique identifier (snowflake ID) of the Discord application.
- `NameLocalizations` (`json.RawMessage`) — tag ``json:"name_localizations,omitzero"``: NameLocalizations: Localization dictionary mapping locale codes to localized names.
- `DescriptionLocalizations` (`json.RawMessage`) — tag ``json:"description_localizations,omitzero"``: DescriptionLocalizations: Localization dictionary mapping locale codes to localized descriptions.
- `DefaultMemberPermissions` (`string`) — tag ``json:"default_member_permissions,omitzero"``: DefaultMemberPermissions: Bitwise permission flags string.

#### `type UpdateApplicationParams` (struct)

```go
type UpdateApplicationParams struct {
	// Icon: Base64 encoded application icon (PNG, JPEG, or GIF).
	Icon string `json:"icon,omitzero"`
	// Tags: Up to 5 tags describing the application (max 20 chars each).
	Tags []string `json:"tags,omitzero"`
	// Flags: Bitwise application flags value.
	Flags *int64 `json:"flags,omitzero"`
	// CoverImage: Base64 encoded cover image (PNG, JPEG, or GIF).
	CoverImage string `json:"cover_image,omitzero"`
	// Description: New description for the application.
	Description string `json:"description,omitzero"`
	// ApplicationID: The unique identifier (snowflake ID) of the Discord application to update.
	ApplicationID string `json:"application_id"`
	// MaxParticipants: Max participants for an embedded activity.
	MaxParticipants *int64 `json:"max_participants,omitzero"`
	// CustomInstallURL: Custom URL for post-authorization redirection.
	CustomInstallURL string `json:"custom_install_url,omitzero"`
	// InteractionsEndpointURL: HTTPS URL for Discord to send interaction events.
	InteractionsEndpointURL string `json:"interactions_endpoint_url,omitzero"`
	// RoleConnectionsVerificationURL: URL for role connection verification.
	RoleConnectionsVerificationURL string `json:"role_connections_verification_url,omitzero"`
}
```

UpdateApplicationParams holds input parameters for [BotClient.UpdateApplication] (DISCORDBOT_UPDATE_APPLICATION).

**Campos:**

- `Icon` (`string`) — tag ``json:"icon,omitzero"``: Icon: Base64 encoded application icon (PNG, JPEG, or GIF).
- `Tags` (`[]string`) — tag ``json:"tags,omitzero"``: Tags: Up to 5 tags describing the application (max 20 chars each).
- `Flags` (`*int64`) — tag ``json:"flags,omitzero"``: Flags: Bitwise application flags value.
- `CoverImage` (`string`) — tag ``json:"cover_image,omitzero"``: CoverImage: Base64 encoded cover image (PNG, JPEG, or GIF).
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: New description for the application.
- `ApplicationID` (`string`) — tag ``json:"application_id"``: ApplicationID: The unique identifier (snowflake ID) of the Discord application to update.
- `MaxParticipants` (`*int64`) — tag ``json:"max_participants,omitzero"``: MaxParticipants: Max participants for an embedded activity.
- `CustomInstallURL` (`string`) — tag ``json:"custom_install_url,omitzero"``: CustomInstallURL: Custom URL for post-authorization redirection.
- `InteractionsEndpointURL` (`string`) — tag ``json:"interactions_endpoint_url,omitzero"``: InteractionsEndpointURL: HTTPS URL for Discord to send interaction events.
- `RoleConnectionsVerificationURL` (`string`) — tag ``json:"role_connections_verification_url,omitzero"``: RoleConnectionsVerificationURL: URL for role connection verification.

#### `type UpdateApplicationUserRoleConnectionParams` (struct)

```go
type UpdateApplicationUserRoleConnectionParams struct {
	// Metadata: A dictionary of custom metadata key-value pairs.
	Metadata json.RawMessage `json:"metadata,omitzero"`
	// PlatformName: The vanity name of the platform to display in Discord's user profile (max 50 characters).
	PlatformName string `json:"platform_name,omitzero"`
	// ApplicationID: The unique Discord application ID (snowflake).
	ApplicationID string `json:"application_id"`
	// PlatformUsername: The user's username on the external platform (max 100 characters).
	PlatformUsername string `json:"platform_username,omitzero"`
}
```

UpdateApplicationUserRoleConnectionParams holds input parameters for [BotClient.UpdateApplicationUserRoleConnection] (DISCORDBOT_UPDATE_APPLICATION_USER_ROLE_CONNECTION).

**Campos:**

- `Metadata` (`json.RawMessage`) — tag ``json:"metadata,omitzero"``: Metadata: A dictionary of custom metadata key-value pairs.
- `PlatformName` (`string`) — tag ``json:"platform_name,omitzero"``: PlatformName: The vanity name of the platform to display in Discord's user profile (max 50 characters).
- `ApplicationID` (`string`) — tag ``json:"application_id"``: ApplicationID: The unique Discord application ID (snowflake).
- `PlatformUsername` (`string`) — tag ``json:"platform_username,omitzero"``: PlatformUsername: The user's username on the external platform (max 100 characters).

#### `type UpdateAutoModerationRuleParams` (struct)

```go
type UpdateAutoModerationRuleParams struct {
	// Name: The name of the rule (1-100 characters).
	Name string `json:"name,omitzero"`
	// Actions: The actions to execute when the rule is triggered (max 5).
	Actions []json.RawMessage `json:"actions,omitzero"`
	// Enabled: Whether the rule is enabled.
	Enabled *bool `json:"enabled,omitzero"`
	// RuleID: The unique identifier (snowflake ID) of the auto moderation rule to update.
	RuleID string `json:"rule_id"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild containing the rule.
	GuildID string `json:"guild_id"`
	// EventType: The event type: 1=MESSAGE_SEND, 2=MEMBER_UPDATE.
	EventType *int64 `json:"event_type,omitzero"`
	// ExemptRoles: Role IDs not affected by the rule (max 20).
	ExemptRoles []string `json:"exempt_roles,omitzero"`
	// ExemptChannels: Channel IDs not affected by the rule (max 50).
	ExemptChannels []string `json:"exempt_channels,omitzero"`
	// TriggerMetadata: Additional metadata associated with the rule's trigger type.
	TriggerMetadata json.RawMessage `json:"trigger_metadata,omitzero"`
}
```

UpdateAutoModerationRuleParams holds input parameters for [BotClient.UpdateAutoModerationRule] (DISCORDBOT_UPDATE_AUTO_MODERATION_RULE).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: The name of the rule (1-100 characters).
- `Actions` (`[]json.RawMessage`) — tag ``json:"actions,omitzero"``: Actions: The actions to execute when the rule is triggered (max 5).
- `Enabled` (`*bool`) — tag ``json:"enabled,omitzero"``: Enabled: Whether the rule is enabled.
- `RuleID` (`string`) — tag ``json:"rule_id"``: RuleID: The unique identifier (snowflake ID) of the auto moderation rule to update.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild containing the rule.
- `EventType` (`*int64`) — tag ``json:"event_type,omitzero"``: EventType: The event type: 1=MESSAGE_SEND, 2=MEMBER_UPDATE.
- `ExemptRoles` (`[]string`) — tag ``json:"exempt_roles,omitzero"``: ExemptRoles: Role IDs not affected by the rule (max 20).
- `ExemptChannels` (`[]string`) — tag ``json:"exempt_channels,omitzero"``: ExemptChannels: Channel IDs not affected by the rule (max 50).
- `TriggerMetadata` (`json.RawMessage`) — tag ``json:"trigger_metadata,omitzero"``: TriggerMetadata: Additional metadata associated with the rule's trigger type.

#### `type UpdateChannelParams` (struct)

```go
type UpdateChannelParams struct {
	// Name: New channel name (1-100 characters).
	Name string `json:"name,omitzero"`
	// Nsfw: Whether the channel is age-restricted (NSFW).
	Nsfw *bool `json:"nsfw,omitzero"`
	// Type: Channel type. Only conversion between text (0) and announcement (5) is supported.
	Type *int64 `json:"type,omitzero"`
	// Flags: Channel flags bitfield.
	Flags *int64 `json:"flags,omitzero"`
	// Topic: Channel topic (0-1024 chars for text/announcement, 0-4096 for forum/media).
	Topic string `json:"topic,omitzero"`
	// Bitrate: Bitrate in bits per second for voice/stage channels (8000-384000).
	Bitrate *int64 `json:"bitrate,omitzero"`
	// Position: Sorting position of the channel in the guild.
	Position *int64 `json:"position,omitzero"`
	// ParentID: ID of the parent category channel (null to remove from category).
	ParentID string `json:"parent_id,omitzero"`
	// ChannelID: The unique identifier of the Discord channel to modify.
	ChannelID string `json:"channel_id"`
	// RtcRegion: Voice region ID (null for automatic selection).
	RtcRegion string `json:"rtc_region,omitzero"`
	// UserLimit: Maximum users in a voice channel (0=unlimited, 1-99).
	UserLimit *int64 `json:"user_limit,omitzero"`
	// AvailableTags: Tags available in a forum/media channel (max 20).
	AvailableTags []json.RawMessage `json:"available_tags,omitzero"`
	// DefaultSortOrder: Default sort order for forum posts (0=latest activity, 1=creation date).
	DefaultSortOrder *int64 `json:"default_sort_order,omitzero"`
	// VideoQualityMode: Camera video quality mode (1=auto, 2=720p).
	VideoQualityMode *int64 `json:"video_quality_mode,omitzero"`
	// RateLimitPerUser: Slowmode rate limit in seconds per user (0-21600).
	RateLimitPerUser *int64 `json:"rate_limit_per_user,omitzero"`
	// DefaultForumLayout: Default forum layout (0=not set, 1=list view, 2=gallery view).
	DefaultForumLayout *int64 `json:"default_forum_layout,omitzero"`
	// PermissionOverwrites: Channel-specific permission overwrites for roles and members.
	PermissionOverwrites []json.RawMessage `json:"permission_overwrites,omitzero"`
	// DefaultReactionEmoji: Default reaction emoji for forum posts.
	DefaultReactionEmoji json.RawMessage `json:"default_reaction_emoji,omitzero"`
	// DefaultAutoArchiveDuration: Default thread auto-archive duration in minutes (60, 1440, 4320, 10080).
	DefaultAutoArchiveDuration *int64 `json:"default_auto_archive_duration,omitzero"`
	// DefaultThreadRateLimitPerUser: Initial rate_limit_per_user for new threads (0-21600 seconds).
	DefaultThreadRateLimitPerUser *int64 `json:"default_thread_rate_limit_per_user,omitzero"`
}
```

UpdateChannelParams holds input parameters for [BotClient.UpdateChannel] (DISCORDBOT_UPDATE_CHANNEL).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: New channel name (1-100 characters).
- `Nsfw` (`*bool`) — tag ``json:"nsfw,omitzero"``: Nsfw: Whether the channel is age-restricted (NSFW).
- `Type` (`*int64`) — tag ``json:"type,omitzero"``: Type: Channel type. Only conversion between text (0) and announcement (5) is supported.
- `Flags` (`*int64`) — tag ``json:"flags,omitzero"``: Flags: Channel flags bitfield.
- `Topic` (`string`) — tag ``json:"topic,omitzero"``: Topic: Channel topic (0-1024 chars for text/announcement, 0-4096 for forum/media).
- `Bitrate` (`*int64`) — tag ``json:"bitrate,omitzero"``: Bitrate: Bitrate in bits per second for voice/stage channels (8000-384000).
- `Position` (`*int64`) — tag ``json:"position,omitzero"``: Position: Sorting position of the channel in the guild.
- `ParentID` (`string`) — tag ``json:"parent_id,omitzero"``: ParentID: ID of the parent category channel (null to remove from category).
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The unique identifier of the Discord channel to modify.
- `RtcRegion` (`string`) — tag ``json:"rtc_region,omitzero"``: RtcRegion: Voice region ID (null for automatic selection).
- `UserLimit` (`*int64`) — tag ``json:"user_limit,omitzero"``: UserLimit: Maximum users in a voice channel (0=unlimited, 1-99).
- `AvailableTags` (`[]json.RawMessage`) — tag ``json:"available_tags,omitzero"``: AvailableTags: Tags available in a forum/media channel (max 20).
- `DefaultSortOrder` (`*int64`) — tag ``json:"default_sort_order,omitzero"``: DefaultSortOrder: Default sort order for forum posts (0=latest activity, 1=creation date).
- `VideoQualityMode` (`*int64`) — tag ``json:"video_quality_mode,omitzero"``: VideoQualityMode: Camera video quality mode (1=auto, 2=720p).
- `RateLimitPerUser` (`*int64`) — tag ``json:"rate_limit_per_user,omitzero"``: RateLimitPerUser: Slowmode rate limit in seconds per user (0-21600).
- `DefaultForumLayout` (`*int64`) — tag ``json:"default_forum_layout,omitzero"``: DefaultForumLayout: Default forum layout (0=not set, 1=list view, 2=gallery view).
- `PermissionOverwrites` (`[]json.RawMessage`) — tag ``json:"permission_overwrites,omitzero"``: PermissionOverwrites: Channel-specific permission overwrites for roles and members.
- `DefaultReactionEmoji` (`json.RawMessage`) — tag ``json:"default_reaction_emoji,omitzero"``: DefaultReactionEmoji: Default reaction emoji for forum posts.
- `DefaultAutoArchiveDuration` (`*int64`) — tag ``json:"default_auto_archive_duration,omitzero"``: DefaultAutoArchiveDuration: Default thread auto-archive duration in minutes (60, 1440, 4320, 10080).
- `DefaultThreadRateLimitPerUser` (`*int64`) — tag ``json:"default_thread_rate_limit_per_user,omitzero"``: DefaultThreadRateLimitPerUser: Initial rate_limit_per_user for new threads (0-21600 seconds).

#### `type UpdateGuildApplicationCommandParams` (struct)

```go
type UpdateGuildApplicationCommandParams struct {
	// Name: New name for the command (1-32 characters).
	Name string `json:"name,omitzero"`
	// Options: New list of command option objects.
	Options []json.RawMessage `json:"options,omitzero"`
	// GuildID: The unique identifier (snowflake ID) of the guild.
	GuildID string `json:"guild_id"`
	// CommandID: The unique identifier (snowflake ID) of the command to update.
	CommandID string `json:"command_id"`
	// Description: New description for the command (1-100 characters).
	Description string `json:"description,omitzero"`
	// DmPermission: Whether available in DMs.
	DmPermission *bool `json:"dm_permission,omitzero"`
	// ApplicationID: The unique identifier (snowflake ID) of the Discord application.
	ApplicationID string `json:"application_id"`
	// NameLocalizations: Localization dictionary mapping locale codes to localized names.
	NameLocalizations json.RawMessage `json:"name_localizations,omitzero"`
	// DescriptionLocalizations: Localization dictionary mapping locale codes to localized descriptions.
	DescriptionLocalizations json.RawMessage `json:"description_localizations,omitzero"`
	// DefaultMemberPermissions: Bitwise permission flags string.
	DefaultMemberPermissions string `json:"default_member_permissions,omitzero"`
}
```

UpdateGuildApplicationCommandParams holds input parameters for [BotClient.UpdateGuildApplicationCommand] (DISCORDBOT_UPDATE_GUILD_APPLICATION_COMMAND).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: New name for the command (1-32 characters).
- `Options` (`[]json.RawMessage`) — tag ``json:"options,omitzero"``: Options: New list of command option objects.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the guild.
- `CommandID` (`string`) — tag ``json:"command_id"``: CommandID: The unique identifier (snowflake ID) of the command to update.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: New description for the command (1-100 characters).
- `DmPermission` (`*bool`) — tag ``json:"dm_permission,omitzero"``: DmPermission: Whether available in DMs.
- `ApplicationID` (`string`) — tag ``json:"application_id"``: ApplicationID: The unique identifier (snowflake ID) of the Discord application.
- `NameLocalizations` (`json.RawMessage`) — tag ``json:"name_localizations,omitzero"``: NameLocalizations: Localization dictionary mapping locale codes to localized names.
- `DescriptionLocalizations` (`json.RawMessage`) — tag ``json:"description_localizations,omitzero"``: DescriptionLocalizations: Localization dictionary mapping locale codes to localized descriptions.
- `DefaultMemberPermissions` (`string`) — tag ``json:"default_member_permissions,omitzero"``: DefaultMemberPermissions: Bitwise permission flags string.

#### `type UpdateGuildEmojiParams` (struct)

```go
type UpdateGuildEmojiParams struct {
	// Name: The new name for the emoji (2-32 characters).
	Name string `json:"name,omitzero"`
	// Roles: A list of role IDs that are allowed to use this emoji.
	Roles []string `json:"roles,omitzero"`
	// EmojiID: The unique identifier of the custom emoji to be updated.
	EmojiID string `json:"emoji_id"`
	// GuildID: The unique identifier of the Discord guild (server) where the emoji resides.
	GuildID string `json:"guild_id"`
}
```

UpdateGuildEmojiParams holds input parameters for [BotClient.UpdateGuildEmoji] (DISCORDBOT_UPDATE_GUILD_EMOJI).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: The new name for the emoji (2-32 characters).
- `Roles` (`[]string`) — tag ``json:"roles,omitzero"``: Roles: A list of role IDs that are allowed to use this emoji.
- `EmojiID` (`string`) — tag ``json:"emoji_id"``: EmojiID: The unique identifier of the custom emoji to be updated.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier of the Discord guild (server) where the emoji resides.

#### `type UpdateGuildMemberParams` (struct)

```go
type UpdateGuildMemberParams struct {
	// Deaf: Whether to server-deafen the member in voice channels.
	Deaf *bool `json:"deaf,omitzero"`
	// Mute: Whether to server-mute the member in voice channels.
	Mute *bool `json:"mute,omitzero"`
	// Nick: New nickname for the guild member.
	Nick string `json:"nick,omitzero"`
	// Flags: Guild member flags represented as a bit set integer.
	Flags *int64 `json:"flags,omitzero"`
	// Roles: Array of role IDs to assign to the member.
	Roles []string `json:"roles,omitzero"`
	// UserID: The unique identifier (snowflake ID) of the Discord user whose guild member attributes are being updated.
	UserID string `json:"user_id"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild where the member belongs.
	GuildID string `json:"guild_id"`
	// ChannelID: Voice channel ID to move the member to.
	ChannelID string `json:"channel_id,omitzero"`
	// CommunicationDisabledUntil: ISO8601 timestamp when the user's timeout expires.
	CommunicationDisabledUntil string `json:"communication_disabled_until,omitzero"`
}
```

UpdateGuildMemberParams holds input parameters for [BotClient.UpdateGuildMember] (DISCORDBOT_UPDATE_GUILD_MEMBER).

**Campos:**

- `Deaf` (`*bool`) — tag ``json:"deaf,omitzero"``: Deaf: Whether to server-deafen the member in voice channels.
- `Mute` (`*bool`) — tag ``json:"mute,omitzero"``: Mute: Whether to server-mute the member in voice channels.
- `Nick` (`string`) — tag ``json:"nick,omitzero"``: Nick: New nickname for the guild member.
- `Flags` (`*int64`) — tag ``json:"flags,omitzero"``: Flags: Guild member flags represented as a bit set integer.
- `Roles` (`[]string`) — tag ``json:"roles,omitzero"``: Roles: Array of role IDs to assign to the member.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The unique identifier (snowflake ID) of the Discord user whose guild member attributes are being updated.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild where the member belongs.
- `ChannelID` (`string`) — tag ``json:"channel_id,omitzero"``: ChannelID: Voice channel ID to move the member to.
- `CommunicationDisabledUntil` (`string`) — tag ``json:"communication_disabled_until,omitzero"``: CommunicationDisabledUntil: ISO8601 timestamp when the user's timeout expires.

#### `type UpdateGuildParams` (struct)

```go
type UpdateGuildParams struct {
	// Icon: Base64 encoded 128x128 image data URL for the guild icon.
	Icon string `json:"icon,omitzero"`
	// Name: New name for the guild (2-100 characters).
	Name string `json:"name,omitzero"`
	// Banner: Base64 encoded 16:9 image for guild banner (requires BANNER feature).
	Banner string `json:"banner,omitzero"`
	// Region: Voice region ID for the guild (deprecated).
	Region string `json:"region,omitzero"`
	// Splash: Base64 encoded 16:9 image for guild invite splash (requires INVITE_SPLASH feature).
	Splash string `json:"splash,omitzero"`
	// Features: List of guild feature strings to enable (e.g.
	Features []string `json:"features,omitzero"`
	// GuildID: The ID of the guild (server) to update (snowflake).
	GuildID string `json:"guild_id"`
	// OwnerID: User ID to transfer guild ownership to.
	OwnerID string `json:"owner_id,omitzero"`
	// AfkTimeout: AFK timeout in seconds (60, 300, 900, 1800, 3600).
	AfkTimeout *int64 `json:"afk_timeout,omitzero"`
	// Description: New description for the guild.
	Description string `json:"description,omitzero"`
	// HomeHeader: Base64 encoded image for guild home header (requires COMMUNITY feature).
	HomeHeader string `json:"home_header,omitzero"`
	// AfkChannelID: ID of the AFK channel; null to disable.
	AfkChannelID string `json:"afk_channel_id,omitzero"`
	// DiscoverySplash: Base64 encoded image for guild discovery splash (requires DISCOVERABLE feature).
	DiscoverySplash string `json:"discovery_splash,omitzero"`
	// PreferredLocale: Preferred locale for server discovery and Discord notices (e.g.
	PreferredLocale string `json:"preferred_locale,omitzero"`
	// RulesChannelID: ID of the channel for server rules (requires COMMUNITY feature); null to disable.
	RulesChannelID string `json:"rules_channel_id,omitzero"`
	// SystemChannelID: ID of the channel for guild notices; null to disable.
	SystemChannelID string `json:"system_channel_id,omitzero"`
	// VerificationLevel: Verification level (0: None, 1: Low, 2: Medium, 3: High, 4: Very High).
	VerificationLevel *int64 `json:"verification_level,omitzero"`
	// SystemChannelFlags: System channel flags as an integer bitfield.
	SystemChannelFlags *int64 `json:"system_channel_flags,omitzero"`
	// ExplicitContentFilter: Explicit content filter level (0: Disabled, 1: Members without roles, 2: All members).
	ExplicitContentFilter *int64 `json:"explicit_content_filter,omitzero"`
	// SafetyAlertsChannelID: ID of the channel for Discord safety alerts; null to disable.
	SafetyAlertsChannelID string `json:"safety_alerts_channel_id,omitzero"`
	// PublicUpdatesChannelID: ID of the channel for Discord notices to admins; null to disable.
	PublicUpdatesChannelID string `json:"public_updates_channel_id,omitzero"`
	// PremiumProgressBarEnabled: Whether to display the server boost progress bar.
	PremiumProgressBarEnabled *bool `json:"premium_progress_bar_enabled,omitzero"`
	// DefaultMessageNotifications: Default message notification level (0: All Messages, 1: Only @mentions).
	DefaultMessageNotifications *int64 `json:"default_message_notifications,omitzero"`
}
```

UpdateGuildParams holds input parameters for [BotClient.UpdateGuild] (DISCORDBOT_UPDATE_GUILD).

**Campos:**

- `Icon` (`string`) — tag ``json:"icon,omitzero"``: Icon: Base64 encoded 128x128 image data URL for the guild icon.
- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: New name for the guild (2-100 characters).
- `Banner` (`string`) — tag ``json:"banner,omitzero"``: Banner: Base64 encoded 16:9 image for guild banner (requires BANNER feature).
- `Region` (`string`) — tag ``json:"region,omitzero"``: Region: Voice region ID for the guild (deprecated).
- `Splash` (`string`) — tag ``json:"splash,omitzero"``: Splash: Base64 encoded 16:9 image for guild invite splash (requires INVITE_SPLASH feature).
- `Features` (`[]string`) — tag ``json:"features,omitzero"``: Features: List of guild feature strings to enable (e.g.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The ID of the guild (server) to update (snowflake).
- `OwnerID` (`string`) — tag ``json:"owner_id,omitzero"``: OwnerID: User ID to transfer guild ownership to.
- `AfkTimeout` (`*int64`) — tag ``json:"afk_timeout,omitzero"``: AfkTimeout: AFK timeout in seconds (60, 300, 900, 1800, 3600).
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: New description for the guild.
- `HomeHeader` (`string`) — tag ``json:"home_header,omitzero"``: HomeHeader: Base64 encoded image for guild home header (requires COMMUNITY feature).
- `AfkChannelID` (`string`) — tag ``json:"afk_channel_id,omitzero"``: AfkChannelID: ID of the AFK channel; null to disable.
- `DiscoverySplash` (`string`) — tag ``json:"discovery_splash,omitzero"``: DiscoverySplash: Base64 encoded image for guild discovery splash (requires DISCOVERABLE feature).
- `PreferredLocale` (`string`) — tag ``json:"preferred_locale,omitzero"``: PreferredLocale: Preferred locale for server discovery and Discord notices (e.g.
- `RulesChannelID` (`string`) — tag ``json:"rules_channel_id,omitzero"``: RulesChannelID: ID of the channel for server rules (requires COMMUNITY feature); null to disable.
- `SystemChannelID` (`string`) — tag ``json:"system_channel_id,omitzero"``: SystemChannelID: ID of the channel for guild notices; null to disable.
- `VerificationLevel` (`*int64`) — tag ``json:"verification_level,omitzero"``: VerificationLevel: Verification level (0: None, 1: Low, 2: Medium, 3: High, 4: Very High).
- `SystemChannelFlags` (`*int64`) — tag ``json:"system_channel_flags,omitzero"``: SystemChannelFlags: System channel flags as an integer bitfield.
- `ExplicitContentFilter` (`*int64`) — tag ``json:"explicit_content_filter,omitzero"``: ExplicitContentFilter: Explicit content filter level (0: Disabled, 1: Members without roles, 2: All members).
- `SafetyAlertsChannelID` (`string`) — tag ``json:"safety_alerts_channel_id,omitzero"``: SafetyAlertsChannelID: ID of the channel for Discord safety alerts; null to disable.
- `PublicUpdatesChannelID` (`string`) — tag ``json:"public_updates_channel_id,omitzero"``: PublicUpdatesChannelID: ID of the channel for Discord notices to admins; null to disable.
- `PremiumProgressBarEnabled` (`*bool`) — tag ``json:"premium_progress_bar_enabled,omitzero"``: PremiumProgressBarEnabled: Whether to display the server boost progress bar.
- `DefaultMessageNotifications` (`*int64`) — tag ``json:"default_message_notifications,omitzero"``: DefaultMessageNotifications: Default message notification level (0: All Messages, 1: Only @mentions).

#### `type UpdateGuildRoleParams` (struct)

```go
type UpdateGuildRoleParams struct {
	// Icon: New role icon as base64 encoded image data.
	Icon string `json:"icon,omitzero"`
	// Name: New name for the role (max 100 characters).
	Name string `json:"name,omitzero"`
	// Color: New color as an integer representation of a hex code (0 for no color).
	Color *int64 `json:"color,omitzero"`
	// Hoist: Whether to display the role separately in the member list.
	Hoist *bool `json:"hoist,omitzero"`
	// RoleID: The unique identifier (snowflake ID) of the role to be updated.
	RoleID string `json:"role_id"`
	// GuildID: The unique identifier (snowflake ID) of the guild containing the role.
	GuildID string `json:"guild_id"`
	// Mentionable: Whether to allow anyone to mention this role.
	Mentionable *bool `json:"mentionable,omitzero"`
	// Permissions: Bitwise value for new role permissions.
	Permissions string `json:"permissions,omitzero"`
	// UnicodeEmoji: New unicode emoji for the role's icon.
	UnicodeEmoji string `json:"unicode_emoji,omitzero"`
}
```

UpdateGuildRoleParams holds input parameters for [BotClient.UpdateGuildRole] (DISCORDBOT_UPDATE_GUILD_ROLE).

**Campos:**

- `Icon` (`string`) — tag ``json:"icon,omitzero"``: Icon: New role icon as base64 encoded image data.
- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: New name for the role (max 100 characters).
- `Color` (`*int64`) — tag ``json:"color,omitzero"``: Color: New color as an integer representation of a hex code (0 for no color).
- `Hoist` (`*bool`) — tag ``json:"hoist,omitzero"``: Hoist: Whether to display the role separately in the member list.
- `RoleID` (`string`) — tag ``json:"role_id"``: RoleID: The unique identifier (snowflake ID) of the role to be updated.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the guild containing the role.
- `Mentionable` (`*bool`) — tag ``json:"mentionable,omitzero"``: Mentionable: Whether to allow anyone to mention this role.
- `Permissions` (`string`) — tag ``json:"permissions,omitzero"``: Permissions: Bitwise value for new role permissions.
- `UnicodeEmoji` (`string`) — tag ``json:"unicode_emoji,omitzero"``: UnicodeEmoji: New unicode emoji for the role's icon.

#### `type UpdateGuildScheduledEventParams` (struct)

```go
type UpdateGuildScheduledEventParams struct {
	// Name: The name of the scheduled event (1-100 characters).
	Name string `json:"name,omitzero"`
	// Image: The cover image as a base64 data URI.
	Image string `json:"image,omitzero"`
	// Status: The event status: 1=SCHEDULED, 2=ACTIVE, 3=COMPLETED, 4=CANCELED.
	Status *int64 `json:"status,omitzero"`
	// EventID: The unique identifier (snowflake ID) of the scheduled event to update.
	EventID string `json:"event_id"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild containing the event.
	GuildID string `json:"guild_id"`
	// ChannelID: The channel ID where the event will be hosted.
	ChannelID string `json:"channel_id,omitzero"`
	// Description: The description of the scheduled event (1-1000 characters).
	Description string `json:"description,omitzero"`
	// EntityType: The entity type: 1=STAGE_INSTANCE, 2=VOICE, 3=EXTERNAL.
	EntityType *int64 `json:"entity_type,omitzero"`
	// PrivacyLevel: The privacy level of the event.
	PrivacyLevel *int64 `json:"privacy_level,omitzero"`
	// EntityMetadata: Additional metadata for the guild scheduled event.
	EntityMetadata json.RawMessage `json:"entity_metadata,omitzero"`
	// ScheduledEndTime: The time the event will end (ISO8601 timestamp).
	ScheduledEndTime string `json:"scheduled_end_time,omitzero"`
	// ScheduledStartTime: The time the event will start (ISO8601 timestamp).
	ScheduledStartTime string `json:"scheduled_start_time,omitzero"`
}
```

UpdateGuildScheduledEventParams holds input parameters for [BotClient.UpdateGuildScheduledEvent] (DISCORDBOT_UPDATE_GUILD_SCHEDULED_EVENT).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: The name of the scheduled event (1-100 characters).
- `Image` (`string`) — tag ``json:"image,omitzero"``: Image: The cover image as a base64 data URI.
- `Status` (`*int64`) — tag ``json:"status,omitzero"``: Status: The event status: 1=SCHEDULED, 2=ACTIVE, 3=COMPLETED, 4=CANCELED.
- `EventID` (`string`) — tag ``json:"event_id"``: EventID: The unique identifier (snowflake ID) of the scheduled event to update.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild containing the event.
- `ChannelID` (`string`) — tag ``json:"channel_id,omitzero"``: ChannelID: The channel ID where the event will be hosted.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: The description of the scheduled event (1-1000 characters).
- `EntityType` (`*int64`) — tag ``json:"entity_type,omitzero"``: EntityType: The entity type: 1=STAGE_INSTANCE, 2=VOICE, 3=EXTERNAL.
- `PrivacyLevel` (`*int64`) — tag ``json:"privacy_level,omitzero"``: PrivacyLevel: The privacy level of the event.
- `EntityMetadata` (`json.RawMessage`) — tag ``json:"entity_metadata,omitzero"``: EntityMetadata: Additional metadata for the guild scheduled event.
- `ScheduledEndTime` (`string`) — tag ``json:"scheduled_end_time,omitzero"``: ScheduledEndTime: The time the event will end (ISO8601 timestamp).
- `ScheduledStartTime` (`string`) — tag ``json:"scheduled_start_time,omitzero"``: ScheduledStartTime: The time the event will start (ISO8601 timestamp).

#### `type UpdateGuildStickerParams` (struct)

```go
type UpdateGuildStickerParams struct {
	// Name: New name for the sticker (2-30 characters).
	Name string `json:"name,omitzero"`
	// Tags: The Discord name of a unicode emoji representing the sticker's expression (2-200 characters).
	Tags string `json:"tags,omitzero"`
	// GuildID: ID of the guild where the sticker is located.
	GuildID string `json:"guild_id"`
	// StickerID: ID of the sticker to be updated.
	StickerID string `json:"sticker_id"`
	// Description: New description for the sticker (2-100 characters).
	Description string `json:"description,omitzero"`
}
```

UpdateGuildStickerParams holds input parameters for [BotClient.UpdateGuildSticker] (DISCORDBOT_UPDATE_GUILD_STICKER).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: New name for the sticker (2-30 characters).
- `Tags` (`string`) — tag ``json:"tags,omitzero"``: Tags: The Discord name of a unicode emoji representing the sticker's expression (2-200 characters).
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: ID of the guild where the sticker is located.
- `StickerID` (`string`) — tag ``json:"sticker_id"``: StickerID: ID of the sticker to be updated.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: New description for the sticker (2-100 characters).

#### `type UpdateGuildTemplateParams` (struct)

```go
type UpdateGuildTemplateParams struct {
	// Name: New name for the guild template; if omitted, the current name is retained.
	Name string `json:"name,omitzero"`
	// GuildID: Unique identifier of the Discord guild where the template resides.
	GuildID string `json:"guild_id"`
	// Description: New description for the guild template; if omitted, the current description is retained.
	Description string `json:"description,omitzero"`
	// TemplateCode: Unique code of the guild template to be updated.
	TemplateCode string `json:"template_code"`
}
```

UpdateGuildTemplateParams holds input parameters for [BotClient.UpdateGuildTemplate] (DISCORDBOT_UPDATE_GUILD_TEMPLATE).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: New name for the guild template; if omitted, the current name is retained.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: Unique identifier of the Discord guild where the template resides.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: New description for the guild template; if omitted, the current description is retained.
- `TemplateCode` (`string`) — tag ``json:"template_code"``: TemplateCode: Unique code of the guild template to be updated.

#### `type UpdateGuildWelcomeScreenParams` (struct)

```go
type UpdateGuildWelcomeScreenParams struct {
	// Enabled: Whether the welcome screen is enabled.
	Enabled *bool `json:"enabled,omitzero"`
	// GuildID: The unique ID (snowflake) of the guild whose welcome screen is to be updated.
	GuildID string `json:"guild_id"`
	// Description: The server description to show in the welcome screen.
	Description string `json:"description,omitzero"`
	// WelcomeChannels: An array of welcome channel objects (max 5).
	WelcomeChannels []json.RawMessage `json:"welcome_channels,omitzero"`
}
```

UpdateGuildWelcomeScreenParams holds input parameters for [BotClient.UpdateGuildWelcomeScreen] (DISCORDBOT_UPDATE_GUILD_WELCOME_SCREEN).

**Campos:**

- `Enabled` (`*bool`) — tag ``json:"enabled,omitzero"``: Enabled: Whether the welcome screen is enabled.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique ID (snowflake) of the guild whose welcome screen is to be updated.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: The server description to show in the welcome screen.
- `WelcomeChannels` (`[]json.RawMessage`) — tag ``json:"welcome_channels,omitzero"``: WelcomeChannels: An array of welcome channel objects (max 5).

#### `type UpdateGuildWidgetSettingsParams` (struct)

```go
type UpdateGuildWidgetSettingsParams struct {
	// Enabled: Enables (true) or disables (false) the guild widget.
	Enabled *bool `json:"enabled,omitzero"`
	// GuildID: Unique ID (snowflake) of the Discord guild whose widget settings are to be updated.
	GuildID string `json:"guild_id"`
	// ChannelID: The channel ID to set as the widget's invite channel, or null to clear it.
	ChannelID string `json:"channel_id,omitzero"`
}
```

UpdateGuildWidgetSettingsParams holds input parameters for [BotClient.UpdateGuildWidgetSettings] (DISCORDBOT_UPDATE_GUILD_WIDGET_SETTINGS).

**Campos:**

- `Enabled` (`*bool`) — tag ``json:"enabled,omitzero"``: Enabled: Enables (true) or disables (false) the guild widget.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: Unique ID (snowflake) of the Discord guild whose widget settings are to be updated.
- `ChannelID` (`string`) — tag ``json:"channel_id,omitzero"``: ChannelID: The channel ID to set as the widget's invite channel, or null to clear it.

#### `type UpdateMessageParams` (struct)

```go
type UpdateMessageParams struct {
	// Flags: Message flags to set (e.g., 4 for SUPPRESS_EMBEDS).
	Flags *int64 `json:"flags,omitzero"`
	// Embeds: Up to 10 embed objects.
	Embeds []json.RawMessage `json:"embeds,omitzero"`
	// Content: New message content (max 2000 characters).
	Content string `json:"content,omitzero"`
	// ChannelID: ID of the channel containing the message to edit.
	ChannelID string `json:"channel_id"`
	// Components: Message components (buttons, select menus).
	Components []json.RawMessage `json:"components,omitzero"`
	// MessageID: ID of the message to edit.
	MessageID string `json:"message_id"`
	// Attachments: Attachments to keep or update metadata for.
	Attachments []json.RawMessage `json:"attachments,omitzero"`
	// AllowedMentions: Controls which mentions trigger notifications.
	AllowedMentions json.RawMessage `json:"allowed_mentions,omitzero"`
}
```

UpdateMessageParams holds input parameters for [BotClient.UpdateMessage] (DISCORDBOT_UPDATE_MESSAGE).

**Campos:**

- `Flags` (`*int64`) — tag ``json:"flags,omitzero"``: Flags: Message flags to set (e.g., 4 for SUPPRESS_EMBEDS).
- `Embeds` (`[]json.RawMessage`) — tag ``json:"embeds,omitzero"``: Embeds: Up to 10 embed objects.
- `Content` (`string`) — tag ``json:"content,omitzero"``: Content: New message content (max 2000 characters).
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: ID of the channel containing the message to edit.
- `Components` (`[]json.RawMessage`) — tag ``json:"components,omitzero"``: Components: Message components (buttons, select menus).
- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID: ID of the message to edit.
- `Attachments` (`[]json.RawMessage`) — tag ``json:"attachments,omitzero"``: Attachments: Attachments to keep or update metadata for.
- `AllowedMentions` (`json.RawMessage`) — tag ``json:"allowed_mentions,omitzero"``: AllowedMentions: Controls which mentions trigger notifications.

#### `type UpdateMyApplicationParams` (struct)

```go
type UpdateMyApplicationParams struct {
	// Icon: Base64 encoded application icon (PNG, JPEG, or GIF).
	Icon string `json:"icon,omitzero"`
	// Tags: Up to 5 tags describing the application (max 20 chars each).
	Tags []string `json:"tags,omitzero"`
	// Flags: Bitwise application flags value.
	Flags *int64 `json:"flags,omitzero"`
	// CoverImage: Base64 encoded cover image (PNG, JPEG, or GIF).
	CoverImage string `json:"cover_image,omitzero"`
	// Description: New description for the application.
	Description string `json:"description,omitzero"`
	// MaxParticipants: Max participants for an embedded activity.
	MaxParticipants *int64 `json:"max_participants,omitzero"`
	// CustomInstallURL: Custom URL for post-authorization redirection.
	CustomInstallURL string `json:"custom_install_url,omitzero"`
	// InteractionsEndpointURL: HTTPS URL for Discord to send interaction events.
	InteractionsEndpointURL string `json:"interactions_endpoint_url,omitzero"`
	// RoleConnectionsVerificationURL: URL for role connection verification.
	RoleConnectionsVerificationURL string `json:"role_connections_verification_url,omitzero"`
}
```

UpdateMyApplicationParams holds input parameters for [BotClient.UpdateMyApplication] (DISCORDBOT_UPDATE_MY_APPLICATION).

**Campos:**

- `Icon` (`string`) — tag ``json:"icon,omitzero"``: Icon: Base64 encoded application icon (PNG, JPEG, or GIF).
- `Tags` (`[]string`) — tag ``json:"tags,omitzero"``: Tags: Up to 5 tags describing the application (max 20 chars each).
- `Flags` (`*int64`) — tag ``json:"flags,omitzero"``: Flags: Bitwise application flags value.
- `CoverImage` (`string`) — tag ``json:"cover_image,omitzero"``: CoverImage: Base64 encoded cover image (PNG, JPEG, or GIF).
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: New description for the application.
- `MaxParticipants` (`*int64`) — tag ``json:"max_participants,omitzero"``: MaxParticipants: Max participants for an embedded activity.
- `CustomInstallURL` (`string`) — tag ``json:"custom_install_url,omitzero"``: CustomInstallURL: Custom URL for post-authorization redirection.
- `InteractionsEndpointURL` (`string`) — tag ``json:"interactions_endpoint_url,omitzero"``: InteractionsEndpointURL: HTTPS URL for Discord to send interaction events.
- `RoleConnectionsVerificationURL` (`string`) — tag ``json:"role_connections_verification_url,omitzero"``: RoleConnectionsVerificationURL: URL for role connection verification.

#### `type UpdateMyGuildMemberParams` (struct)

```go
type UpdateMyGuildMemberParams struct {
	// Nick: The new nickname for the bot in the guild.
	Nick string `json:"nick,omitzero"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild where the bot's nickname will be updated.
	GuildID string `json:"guild_id"`
}
```

UpdateMyGuildMemberParams holds input parameters for [BotClient.UpdateMyGuildMember] (DISCORDBOT_UPDATE_MY_GUILD_MEMBER).

**Campos:**

- `Nick` (`string`) — tag ``json:"nick,omitzero"``: Nick: The new nickname for the bot in the guild.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild where the bot's nickname will be updated.

#### `type UpdateMyUserParams` (struct)

```go
type UpdateMyUserParams struct {
	// Avatar: Base64 encoded image data for the new avatar (format: 'data:image/png;base64,...').
	Avatar string `json:"avatar,omitzero"`
	// Username: The new username for the bot user.
	Username string `json:"username,omitzero"`
}
```

UpdateMyUserParams holds input parameters for [BotClient.UpdateMyUser] (DISCORDBOT_UPDATE_MY_USER).

**Campos:**

- `Avatar` (`string`) — tag ``json:"avatar,omitzero"``: Avatar: Base64 encoded image data for the new avatar (format: 'data:image/png;base64,...').
- `Username` (`string`) — tag ``json:"username,omitzero"``: Username: The new username for the bot user.

#### `type UpdateOriginalWebhookMessageParams` (struct)

```go
type UpdateOriginalWebhookMessageParams struct {
	// Flags: Message flags bitfield (e.g.
	Flags *int64 `json:"flags,omitzero"`
	// Embeds: Up to 10 embed objects; replaces existing embeds.
	Embeds []json.RawMessage `json:"embeds,omitzero"`
	// Content: New message content (max 2000 characters).
	Content string `json:"content,omitzero"`
	// ThreadID: ID of the thread the message is in, if applicable.
	ThreadID string `json:"thread_id,omitzero"`
	// Components: Message components (buttons, select menus); replaces existing.
	Components []json.RawMessage `json:"components,omitzero"`
	// WebhookID: The webhook or application ID.
	WebhookID string `json:"webhook_id"`
	// Attachments: Attachments to keep/update.
	Attachments []json.RawMessage `json:"attachments,omitzero"`
	// WebhookToken: The webhook or interaction token.
	WebhookToken string `json:"webhook_token"`
	// AllowedMentions: Controls which mentions in the message content trigger pings.
	AllowedMentions json.RawMessage `json:"allowed_mentions,omitzero"`
}
```

UpdateOriginalWebhookMessageParams holds input parameters for [BotClient.UpdateOriginalWebhookMessage] (DISCORDBOT_UPDATE_ORIGINAL_WEBHOOK_MESSAGE).

**Campos:**

- `Flags` (`*int64`) — tag ``json:"flags,omitzero"``: Flags: Message flags bitfield (e.g.
- `Embeds` (`[]json.RawMessage`) — tag ``json:"embeds,omitzero"``: Embeds: Up to 10 embed objects; replaces existing embeds.
- `Content` (`string`) — tag ``json:"content,omitzero"``: Content: New message content (max 2000 characters).
- `ThreadID` (`string`) — tag ``json:"thread_id,omitzero"``: ThreadID: ID of the thread the message is in, if applicable.
- `Components` (`[]json.RawMessage`) — tag ``json:"components,omitzero"``: Components: Message components (buttons, select menus); replaces existing.
- `WebhookID` (`string`) — tag ``json:"webhook_id"``: WebhookID: The webhook or application ID.
- `Attachments` (`[]json.RawMessage`) — tag ``json:"attachments,omitzero"``: Attachments: Attachments to keep/update.
- `WebhookToken` (`string`) — tag ``json:"webhook_token"``: WebhookToken: The webhook or interaction token.
- `AllowedMentions` (`json.RawMessage`) — tag ``json:"allowed_mentions,omitzero"``: AllowedMentions: Controls which mentions in the message content trigger pings.

#### `type UpdateSelfVoiceStateParams` (struct)

```go
type UpdateSelfVoiceStateParams struct {
	// GuildID: The unique identifier (snowflake ID) of the Discord guild.
	GuildID string `json:"guild_id"`
	// Suppress: Whether to suppress (mute) the bot in the stage channel.
	Suppress *bool `json:"suppress,omitzero"`
	// ChannelID: The ID of the stage channel.
	ChannelID string `json:"channel_id,omitzero"`
	// RequestToSpeakTimestamp: ISO8601 timestamp for requesting to speak.
	RequestToSpeakTimestamp string `json:"request_to_speak_timestamp,omitzero"`
}
```

UpdateSelfVoiceStateParams holds input parameters for [BotClient.UpdateSelfVoiceState] (DISCORDBOT_UPDATE_SELF_VOICE_STATE).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild.
- `Suppress` (`*bool`) — tag ``json:"suppress,omitzero"``: Suppress: Whether to suppress (mute) the bot in the stage channel.
- `ChannelID` (`string`) — tag ``json:"channel_id,omitzero"``: ChannelID: The ID of the stage channel.
- `RequestToSpeakTimestamp` (`string`) — tag ``json:"request_to_speak_timestamp,omitzero"``: RequestToSpeakTimestamp: ISO8601 timestamp for requesting to speak.

#### `type UpdateVoiceStateParams` (struct)

```go
type UpdateVoiceStateParams struct {
	// UserID: The unique identifier (snowflake ID) of the user whose voice state to update.
	UserID string `json:"user_id"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild.
	GuildID string `json:"guild_id"`
	// Suppress: Whether to suppress (mute) the user in the stage channel.
	Suppress *bool `json:"suppress,omitzero"`
	// ChannelID: The ID of the stage channel where the user is participating.
	ChannelID string `json:"channel_id,omitzero"`
}
```

UpdateVoiceStateParams holds input parameters for [BotClient.UpdateVoiceState] (DISCORDBOT_UPDATE_VOICE_STATE).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The unique identifier (snowflake ID) of the user whose voice state to update.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild.
- `Suppress` (`*bool`) — tag ``json:"suppress,omitzero"``: Suppress: Whether to suppress (mute) the user in the stage channel.
- `ChannelID` (`string`) — tag ``json:"channel_id,omitzero"``: ChannelID: The ID of the stage channel where the user is participating.

#### `type UpdateWebhookByTokenParams` (struct)

```go
type UpdateWebhookByTokenParams struct {
	// Name: New default name for the webhook (1-80 characters).
	Name string `json:"name,omitzero"`
	// Avatar: Data URI for the new webhook avatar image.
	Avatar string `json:"avatar,omitzero"`
	// WebhookID: The unique identifier of the webhook to update.
	WebhookID string `json:"webhook_id"`
	// WebhookToken: The secure token of the webhook.
	WebhookToken string `json:"webhook_token"`
}
```

UpdateWebhookByTokenParams holds input parameters for [BotClient.UpdateWebhookByToken] (DISCORDBOT_UPDATE_WEBHOOK_BY_TOKEN).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: New default name for the webhook (1-80 characters).
- `Avatar` (`string`) — tag ``json:"avatar,omitzero"``: Avatar: Data URI for the new webhook avatar image.
- `WebhookID` (`string`) — tag ``json:"webhook_id"``: WebhookID: The unique identifier of the webhook to update.
- `WebhookToken` (`string`) — tag ``json:"webhook_token"``: WebhookToken: The secure token of the webhook.

#### `type UpdateWebhookMessageParams` (struct)

```go
type UpdateWebhookMessageParams struct {
	// Flags: Message flags bitfield (e.g.
	Flags *int64 `json:"flags,omitzero"`
	// Embeds: Up to 10 embed objects; replaces existing embeds.
	Embeds []json.RawMessage `json:"embeds,omitzero"`
	// Content: New message text (max 2000 characters).
	Content string `json:"content,omitzero"`
	// ThreadID: ID of the thread the message is in, if applicable.
	ThreadID string `json:"thread_id,omitzero"`
	// Components: Message components (buttons, select menus); replaces existing.
	Components []json.RawMessage `json:"components,omitzero"`
	// MessageID: The ID of the message to update.
	MessageID string `json:"message_id"`
	// WebhookID: The unique ID of the webhook.
	WebhookID string `json:"webhook_id"`
	// Attachments: Attachments to keep/update.
	Attachments []json.RawMessage `json:"attachments,omitzero"`
	// WebhookToken: The secret token for the webhook.
	WebhookToken string `json:"webhook_token"`
	// AllowedMentions: Controls which mentions in the message content trigger pings.
	AllowedMentions json.RawMessage `json:"allowed_mentions,omitzero"`
}
```

UpdateWebhookMessageParams holds input parameters for [BotClient.UpdateWebhookMessage] (DISCORDBOT_UPDATE_WEBHOOK_MESSAGE).

**Campos:**

- `Flags` (`*int64`) — tag ``json:"flags,omitzero"``: Flags: Message flags bitfield (e.g.
- `Embeds` (`[]json.RawMessage`) — tag ``json:"embeds,omitzero"``: Embeds: Up to 10 embed objects; replaces existing embeds.
- `Content` (`string`) — tag ``json:"content,omitzero"``: Content: New message text (max 2000 characters).
- `ThreadID` (`string`) — tag ``json:"thread_id,omitzero"``: ThreadID: ID of the thread the message is in, if applicable.
- `Components` (`[]json.RawMessage`) — tag ``json:"components,omitzero"``: Components: Message components (buttons, select menus); replaces existing.
- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID: The ID of the message to update.
- `WebhookID` (`string`) — tag ``json:"webhook_id"``: WebhookID: The unique ID of the webhook.
- `Attachments` (`[]json.RawMessage`) — tag ``json:"attachments,omitzero"``: Attachments: Attachments to keep/update.
- `WebhookToken` (`string`) — tag ``json:"webhook_token"``: WebhookToken: The secret token for the webhook.
- `AllowedMentions` (`json.RawMessage`) — tag ``json:"allowed_mentions,omitzero"``: AllowedMentions: Controls which mentions in the message content trigger pings.

#### `type UpdateWebhookParams` (struct)

```go
type UpdateWebhookParams struct {
	// Name: New default name for the webhook.
	Name string `json:"name,omitzero"`
	// Avatar: Data URI for the new webhook avatar image.
	Avatar string `json:"avatar,omitzero"`
	// ChannelID: ID of the new channel to move the webhook to.
	ChannelID string `json:"channel_id,omitzero"`
	// WebhookID: The unique identifier of the webhook to update.
	WebhookID string `json:"webhook_id"`
}
```

UpdateWebhookParams holds input parameters for [BotClient.UpdateWebhook] (DISCORDBOT_UPDATE_WEBHOOK).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: New default name for the webhook.
- `Avatar` (`string`) — tag ``json:"avatar,omitzero"``: Avatar: Data URI for the new webhook avatar image.
- `ChannelID` (`string`) — tag ``json:"channel_id,omitzero"``: ChannelID: ID of the new channel to move the webhook to.
- `WebhookID` (`string`) — tag ``json:"webhook_id"``: WebhookID: The unique identifier of the webhook to update.

#### `type UserClient` (struct)

```go
type UserClient struct {
	// composio is the underlying Platform API v3.1 client.
	composio *composio.Client
	// version is the pinned "discord" toolkit version.
	version string
	// connectedAccountID is the optional default connected account ID for the user.
	connectedAccountID string
	// userID is the optional default Composio user ID for the user connection.
	userID string
}
```

UserClient executes typed actions from the Composio "discord" toolkit
(28 tools, operating as the authenticated Discord user via OAuth2) through a
parent [*composio.Client]. It is safe for concurrent use.

**Construtores:**

```go
func NewUserClient(base *composio.Client, opts ...UserOption) (*UserClient, error)
```

- **Parâmetros:** `base *composio.Client`, `opts ...UserOption`
- **Retornos:** `*UserClient`, `error`

NewUserClient constructs a typed Discord OAuth2 [*UserClient] backed by base.

```go
func NewUserClientFromEnv(opts ...UserOption) (*UserClient, error)
```

- **Parâmetros:** `opts ...UserOption`
- **Retornos:** `*UserClient`, `error`

NewUserClientFromEnv creates a Composio connection via
[composio.NewClientFromEnv] and returns a configured Discord [*UserClient].

It reads optional defaults from COMPOSIO_DISCORD_CONNECTED_ACCOUNT_ID,
COMPOSIO_DISCORD_USER_ID, and COMPOSIO_DISCORD_VERSION. Explicit
[UserOption] values passed in opts take precedence over environment variables.

**Métodos:**

```go
func (c *UserClient) ConsumeEntitlement(ctx context.Context, in UserConsumeEntitlementParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UserConsumeEntitlementParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ConsumeEntitlement executes DISCORD_CONSUME_ENTITLEMENT (Consume Entitlement (Deprecated)).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

Deprecated: Marked deprecated in the Composio Discord toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *UserClient) DeleteTestEntitlement(ctx context.Context, in UserDeleteTestEntitlementParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UserDeleteTestEntitlementParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteTestEntitlement executes DISCORD_DELETE_TEST_ENTITLEMENT (Delete Test Entitlement (Deprecated)).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

Deprecated: Marked deprecated in the Composio Discord toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *UserClient) DeleteUserApplicationRoleConnection(ctx context.Context, in UserDeleteUserApplicationRoleConnectionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UserDeleteUserApplicationRoleConnectionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteUserApplicationRoleConnection executes DISCORD_DELETE_USER_APPLICATION_ROLE_CONNECTION (Delete User Application Role Connection).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *UserClient) EditApplicationCommandPermissions(ctx context.Context, in UserEditApplicationCommandPermissionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UserEditApplicationCommandPermissionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

EditApplicationCommandPermissions executes DISCORD_EDIT_APPLICATION_COMMAND_PERMISSIONS (Edit Application Command Permissions).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *UserClient) GetApplicationCommandPermissions(ctx context.Context, in UserGetApplicationCommandPermissionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UserGetApplicationCommandPermissionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetApplicationCommandPermissions executes DISCORD_GET_APPLICATION_COMMAND_PERMISSIONS (Get Application Command Permissions).

```go
func (c *UserClient) GetBatchApplicationCommandPermissions(ctx context.Context, in UserGetBatchApplicationCommandPermissionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UserGetBatchApplicationCommandPermissionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetBatchApplicationCommandPermissions executes DISCORD_GET_BATCH_APPLICATION_COMMAND_PERMISSIONS (Get Batch Application Command Permissions).

```go
func (c *UserClient) GetCurrentUserApplicationEntitlements(ctx context.Context, in UserGetCurrentUserApplicationEntitlementsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UserGetCurrentUserApplicationEntitlementsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetCurrentUserApplicationEntitlements executes DISCORD_GET_CURRENT_USER_APPLICATION_ENTITLEMENTS (Get Current User Application Entitlements).

```go
func (c *UserClient) GetGateway(ctx context.Context, in UserGetGatewayParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UserGetGatewayParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetGateway executes DISCORD_GET_GATEWAY (Get Gateway).

```go
func (c *UserClient) GetGuildTemplate(ctx context.Context, in UserGetGuildTemplateParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UserGetGuildTemplateParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetGuildTemplate executes DISCORD_GET_GUILD_TEMPLATE (Get Guild Template).

```go
func (c *UserClient) GetGuildWidget(ctx context.Context, in UserGetGuildWidgetParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UserGetGuildWidgetParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetGuildWidget executes DISCORD_GET_GUILD_WIDGET (Get Guild Widget).

```go
func (c *UserClient) GetGuildWidgetPNG(ctx context.Context, in UserGetGuildWidgetPNGParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UserGetGuildWidgetPNGParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetGuildWidgetPNG executes DISCORD_GET_GUILD_WIDGET_PNG (Get Guild Widget PNG).

```go
func (c *UserClient) GetInvite(ctx context.Context, in UserGetInviteParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UserGetInviteParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetInvite executes DISCORD_GET_INVITE (Get Invite (Deprecated)).

Deprecated: Marked deprecated in the Composio Discord toolkit documentation. Prefer [UserClient.ResolveInvite].

```go
func (c *UserClient) GetMyGuildMember(ctx context.Context, in UserGetMyGuildMemberParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UserGetMyGuildMemberParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetMyGuildMember executes DISCORD_GET_MY_GUILD_MEMBER (Get my guild member).

```go
func (c *UserClient) GetMyOAuth2Authorization(ctx context.Context, in UserGetMyOAuth2AuthorizationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UserGetMyOAuth2AuthorizationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetMyOAuth2Authorization executes DISCORD_GET_MY_OAUTH2_AUTHORIZATION (Get my OAuth2 authorization).

```go
func (c *UserClient) GetMyUser(ctx context.Context, in UserGetMyUserParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UserGetMyUserParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetMyUser executes DISCORD_GET_MY_USER (Get My User).

```go
func (c *UserClient) GetOpenIDConnectUserInfo(ctx context.Context, in UserGetOpenIDConnectUserInfoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UserGetOpenIDConnectUserInfoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetOpenIDConnectUserInfo executes DISCORD_GET_OPENID_CONNECT_USERINFO (Get OpenID Connect userinfo).

```go
func (c *UserClient) GetPublicKeys(ctx context.Context, in UserGetPublicKeysParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UserGetPublicKeysParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPublicKeys executes DISCORD_GET_PUBLIC_KEYS (Get Public Keys).

```go
func (c *UserClient) GetSKUSubscription(ctx context.Context, in UserGetSKUSubscriptionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UserGetSKUSubscriptionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetSKUSubscription executes DISCORD_GET_SKU_SUBSCRIPTION (Get SKU Subscription).

```go
func (c *UserClient) GetUser(ctx context.Context, in UserGetUserParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UserGetUserParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetUser executes DISCORD_GET_USER (Get User).

```go
func (c *UserClient) GetUserApplicationRoleConnection(ctx context.Context, in UserGetUserApplicationRoleConnectionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UserGetUserApplicationRoleConnectionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetUserApplicationRoleConnection executes DISCORD_GET_USER_APPLICATION_ROLE_CONNECTION (Get User Application Role Connection).

```go
func (c *UserClient) InviteResolve(ctx context.Context, in UserInviteResolveParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UserInviteResolveParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

InviteResolve executes DISCORD_INVITE_RESOLVE (Resolve Invite).

```go
func (c *UserClient) LeaveGuild(ctx context.Context, in UserLeaveGuildParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UserLeaveGuildParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

LeaveGuild executes DISCORD_LEAVE_GUILD (Leave Guild (Deprecated)).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

Deprecated: Marked deprecated in the Composio Discord toolkit documentation. Prefer [UserClient.BotClient.LeaveGuild].

```go
func (c *UserClient) ListGuilds(ctx context.Context, req ListGuildsRequest) (GuildListResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req ListGuildsRequest`
- **Retornos:** `GuildListResult`, `error`

ListGuilds paginates DISCORD_LIST_MY_GUILDS as the authenticated OAuth2 user.

```go
func (c *UserClient) ListMyConnections(ctx context.Context, in UserListMyConnectionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UserListMyConnectionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListMyConnections executes DISCORD_LIST_MY_CONNECTIONS (List My Connections).

```go
func (c *UserClient) ListMyGuilds(ctx context.Context, in UserListMyGuildsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UserListMyGuildsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListMyGuilds executes DISCORD_LIST_MY_GUILDS (List My Guilds).

```go
func (c *UserClient) ListSKUSubscriptions(ctx context.Context, in UserListSKUSubscriptionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UserListSKUSubscriptionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListSKUSubscriptions executes DISCORD_LIST_SKU_SUBSCRIPTIONS (List SKU Subscriptions).

```go
func (c *UserClient) ListStickerPacks(ctx context.Context, in UserListStickerPacksParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UserListStickerPacksParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListStickerPacks executes DISCORD_LIST_STICKER_PACKS (List Sticker Packs).

```go
func (c *UserClient) ModifyCurrentUser(ctx context.Context, in UserModifyCurrentUserParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UserModifyCurrentUserParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ModifyCurrentUser executes DISCORD_MODIFY_CURRENT_USER (Modify Current User (Deprecated)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Discord toolkit documentation. Prefer [UserClient.BotClient.UpdateMyUser].

```go
func (c *UserClient) UpdateUserApplicationRoleConnection(ctx context.Context, in UserUpdateUserApplicationRoleConnectionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UserUpdateUserApplicationRoleConnectionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateUserApplicationRoleConnection executes DISCORD_UPDATE_USER_APPLICATION_ROLE_CONNECTION (Update User Application Role Connection).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *UserClient) Version() string
```

- **Retornos:** `string`

Version returns the active pinned "discord" toolkit version.

#### `type UserConsumeEntitlementParams` (struct)

```go
type UserConsumeEntitlementParams struct {
	// ApplicationID: The ID of the application that owns the entitlement.
	ApplicationID string `json:"application_id"`
	// EntitlementID: The ID of the entitlement to mark as consumed.
	EntitlementID string `json:"entitlement_id"`
}
```

UserConsumeEntitlementParams holds input parameters for [UserClient.ConsumeEntitlement] (DISCORD_CONSUME_ENTITLEMENT).

**Campos:**

- `ApplicationID` (`string`) — tag ``json:"application_id"``: ApplicationID: The ID of the application that owns the entitlement.
- `EntitlementID` (`string`) — tag ``json:"entitlement_id"``: EntitlementID: The ID of the entitlement to mark as consumed.

#### `type UserDeleteTestEntitlementParams` (struct)

```go
type UserDeleteTestEntitlementParams struct {
	// ApplicationID: The ID of the application that owns the test entitlement.
	ApplicationID string `json:"application_id"`
	// EntitlementID: The ID of the test entitlement to delete.
	EntitlementID string `json:"entitlement_id"`
}
```

UserDeleteTestEntitlementParams holds input parameters for [UserClient.DeleteTestEntitlement] (DISCORD_DELETE_TEST_ENTITLEMENT).

**Campos:**

- `ApplicationID` (`string`) — tag ``json:"application_id"``: ApplicationID: The ID of the application that owns the test entitlement.
- `EntitlementID` (`string`) — tag ``json:"entitlement_id"``: EntitlementID: The ID of the test entitlement to delete.

#### `type UserDeleteUserApplicationRoleConnectionParams` (struct)

```go
type UserDeleteUserApplicationRoleConnectionParams struct {
	// ApplicationID: The ID of the application to delete the role connection for.
	ApplicationID string `json:"application_id"`
}
```

UserDeleteUserApplicationRoleConnectionParams holds input parameters for [UserClient.DeleteUserApplicationRoleConnection] (DISCORD_DELETE_USER_APPLICATION_ROLE_CONNECTION).

**Campos:**

- `ApplicationID` (`string`) — tag ``json:"application_id"``: ApplicationID: The ID of the application to delete the role connection for.

#### `type UserEditApplicationCommandPermissionsParams` (struct)

```go
type UserEditApplicationCommandPermissionsParams struct {
	// GuildID: The unique identifier (snowflake ID) of the guild.
	GuildID string `json:"guild_id"`
	// CommandID: The unique identifier (snowflake ID) of the application command.
	CommandID string `json:"command_id"`
	// Permissions: List of permission overrides to set for the command in the guild.
	Permissions []json.RawMessage `json:"permissions"`
	// ApplicationID: The unique identifier (snowflake ID) of the application.
	ApplicationID string `json:"application_id"`
}
```

UserEditApplicationCommandPermissionsParams holds input parameters for [UserClient.EditApplicationCommandPermissions] (DISCORD_EDIT_APPLICATION_COMMAND_PERMISSIONS).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the guild.
- `CommandID` (`string`) — tag ``json:"command_id"``: CommandID: The unique identifier (snowflake ID) of the application command.
- `Permissions` (`[]json.RawMessage`) — tag ``json:"permissions"``: Permissions: List of permission overrides to set for the command in the guild.
- `ApplicationID` (`string`) — tag ``json:"application_id"``: ApplicationID: The unique identifier (snowflake ID) of the application.

#### `type UserGetApplicationCommandPermissionsParams` (struct)

```go
type UserGetApplicationCommandPermissionsParams struct {
	// GuildID: The unique identifier (snowflake ID) of the guild.
	GuildID string `json:"guild_id"`
	// CommandID: The unique identifier (snowflake ID) of the application command.
	CommandID string `json:"command_id"`
	// ApplicationID: The unique identifier (snowflake ID) of the application.
	ApplicationID string `json:"application_id"`
}
```

UserGetApplicationCommandPermissionsParams holds input parameters for [UserClient.GetApplicationCommandPermissions] (DISCORD_GET_APPLICATION_COMMAND_PERMISSIONS).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the guild.
- `CommandID` (`string`) — tag ``json:"command_id"``: CommandID: The unique identifier (snowflake ID) of the application command.
- `ApplicationID` (`string`) — tag ``json:"application_id"``: ApplicationID: The unique identifier (snowflake ID) of the application.

#### `type UserGetBatchApplicationCommandPermissionsParams` (struct)

```go
type UserGetBatchApplicationCommandPermissionsParams struct {
	// GuildID: The ID of the guild.
	GuildID string `json:"guild_id"`
	// ApplicationID: The ID of the application.
	ApplicationID string `json:"application_id"`
}
```

UserGetBatchApplicationCommandPermissionsParams holds input parameters for [UserClient.GetBatchApplicationCommandPermissions] (DISCORD_GET_BATCH_APPLICATION_COMMAND_PERMISSIONS).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The ID of the guild.
- `ApplicationID` (`string`) — tag ``json:"application_id"``: ApplicationID: The ID of the application.

#### `type UserGetCurrentUserApplicationEntitlementsParams` (struct)

```go
type UserGetCurrentUserApplicationEntitlementsParams struct {
	// After: Retrieve entitlements after this entitlement ID (snowflake).
	After string `json:"after,omitzero"`
	// Limit: Maximum number of entitlements to return (1-100, default 100).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Retrieve entitlements before this entitlement ID (snowflake).
	Before string `json:"before,omitzero"`
	// SkuIDs: Optional list of SKU IDs to filter entitlements by.
	SkuIDs []string `json:"sku_ids,omitzero"`
	// GuildID: Optional guild ID to filter entitlements by; only returns entitlements granted for that guild.
	GuildID string `json:"guild_id,omitzero"`
	// ExcludeEnded: Whether ended entitlements should be omitted.
	ExcludeEnded *bool `json:"exclude_ended,omitzero"`
	// ApplicationID: The ID of the application to retrieve entitlements for.
	ApplicationID string `json:"application_id"`
	// ExcludeDeleted: Whether deleted entitlements should be omitted.
	ExcludeDeleted *bool `json:"exclude_deleted,omitzero"`
}
```

UserGetCurrentUserApplicationEntitlementsParams holds input parameters for [UserClient.GetCurrentUserApplicationEntitlements] (DISCORD_GET_CURRENT_USER_APPLICATION_ENTITLEMENTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Retrieve entitlements after this entitlement ID (snowflake).
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of entitlements to return (1-100, default 100).
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Retrieve entitlements before this entitlement ID (snowflake).
- `SkuIDs` (`[]string`) — tag ``json:"sku_ids,omitzero"``: SkuIDs: Optional list of SKU IDs to filter entitlements by.
- `GuildID` (`string`) — tag ``json:"guild_id,omitzero"``: GuildID: Optional guild ID to filter entitlements by; only returns entitlements granted for that guild.
- `ExcludeEnded` (`*bool`) — tag ``json:"exclude_ended,omitzero"``: ExcludeEnded: Whether ended entitlements should be omitted.
- `ApplicationID` (`string`) — tag ``json:"application_id"``: ApplicationID: The ID of the application to retrieve entitlements for.
- `ExcludeDeleted` (`*bool`) — tag ``json:"exclude_deleted,omitzero"``: ExcludeDeleted: Whether deleted entitlements should be omitted.

#### `type UserGetGatewayParams` (struct)

```go
type UserGetGatewayParams struct {
}
```

UserGetGatewayParams holds input parameters for [UserClient.GetGateway] (DISCORD_GET_GATEWAY).

#### `type UserGetGuildTemplateParams` (struct)

```go
type UserGetGuildTemplateParams struct {
	// Code: The unique template code identifier for the guild template to retrieve.
	Code string `json:"code"`
}
```

UserGetGuildTemplateParams holds input parameters for [UserClient.GetGuildTemplate] (DISCORD_GET_GUILD_TEMPLATE).

**Campos:**

- `Code` (`string`) — tag ``json:"code"``: Code: The unique template code identifier for the guild template to retrieve.

#### `type UserGetGuildWidgetPNGParams` (struct)

```go
type UserGetGuildWidgetPNGParams struct {
	// Style: Customizes the visual appearance of the widget image.
	Style string `json:"style,omitzero"`
	// GuildID: The unique identifier of the guild (snowflake ID).
	GuildID string `json:"guild_id"`
}
```

UserGetGuildWidgetPNGParams holds input parameters for [UserClient.GetGuildWidgetPNG] (DISCORD_GET_GUILD_WIDGET_PNG).

**Campos:**

- `Style` (`string`) — tag ``json:"style,omitzero"``: Style: Customizes the visual appearance of the widget image.
- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier of the guild (snowflake ID).

#### `type UserGetGuildWidgetParams` (struct)

```go
type UserGetGuildWidgetParams struct {
	// GuildID: The unique identifier of the guild (snowflake ID).
	GuildID string `json:"guild_id"`
}
```

UserGetGuildWidgetParams holds input parameters for [UserClient.GetGuildWidget] (DISCORD_GET_GUILD_WIDGET).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier of the guild (snowflake ID).

#### `type UserGetInviteParams` (struct)

```go
type UserGetInviteParams struct {
	// InviteCode: A single Discord invite code (e.g., "0vCdhLbwjZZTWZLD").
	InviteCode string `json:"invite_code"`
	// WithCounts: Whether to include approximate member and presence counts in the response (approximate_member_count and approximate_presence_count fields).
	WithCounts *bool `json:"with_counts,omitzero"`
	// WithExpiration: Whether to include the expiration date (expires_at field) in the response.
	WithExpiration *bool `json:"with_expiration,omitzero"`
	// GuildScheduledEventID: The ID of a guild scheduled event to include with the invite.
	GuildScheduledEventID string `json:"guild_scheduled_event_id,omitzero"`
}
```

UserGetInviteParams holds input parameters for [UserClient.GetInvite] (DISCORD_GET_INVITE).

**Campos:**

- `InviteCode` (`string`) — tag ``json:"invite_code"``: InviteCode: A single Discord invite code (e.g., "0vCdhLbwjZZTWZLD").
- `WithCounts` (`*bool`) — tag ``json:"with_counts,omitzero"``: WithCounts: Whether to include approximate member and presence counts in the response (approximate_member_count and approximate_presence_count fields).
- `WithExpiration` (`*bool`) — tag ``json:"with_expiration,omitzero"``: WithExpiration: Whether to include the expiration date (expires_at field) in the response.
- `GuildScheduledEventID` (`string`) — tag ``json:"guild_scheduled_event_id,omitzero"``: GuildScheduledEventID: The ID of a guild scheduled event to include with the invite.

#### `type UserGetMyGuildMemberParams` (struct)

```go
type UserGetMyGuildMemberParams struct {
	// GuildID: The unique identifier (snowflake ID) of the Discord guild (server) from which to fetch the member object.
	GuildID string `json:"guild_id"`
}
```

UserGetMyGuildMemberParams holds input parameters for [UserClient.GetMyGuildMember] (DISCORD_GET_MY_GUILD_MEMBER).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the Discord guild (server) from which to fetch the member object.

#### `type UserGetMyOAuth2AuthorizationParams` (struct)

```go
type UserGetMyOAuth2AuthorizationParams struct {
}
```

UserGetMyOAuth2AuthorizationParams holds input parameters for [UserClient.GetMyOAuth2Authorization] (DISCORD_GET_MY_OAUTH2_AUTHORIZATION).

#### `type UserGetMyUserParams` (struct)

```go
type UserGetMyUserParams struct {
}
```

UserGetMyUserParams holds input parameters for [UserClient.GetMyUser] (DISCORD_GET_MY_USER).

#### `type UserGetOpenIDConnectUserInfoParams` (struct)

```go
type UserGetOpenIDConnectUserInfoParams struct {
}
```

UserGetOpenIDConnectUserInfoParams holds input parameters for [UserClient.GetOpenIDConnectUserInfo] (DISCORD_GET_OPENID_CONNECT_USERINFO).

#### `type UserGetPublicKeysParams` (struct)

```go
type UserGetPublicKeysParams struct {
}
```

UserGetPublicKeysParams holds input parameters for [UserClient.GetPublicKeys] (DISCORD_GET_PUBLIC_KEYS).

#### `type UserGetSKUSubscriptionParams` (struct)

```go
type UserGetSKUSubscriptionParams struct {
	// SkuID: The ID of the SKU the subscription belongs to.
	SkuID string `json:"sku_id"`
	// SubscriptionID: The ID of the subscription to retrieve.
	SubscriptionID string `json:"subscription_id"`
}
```

UserGetSKUSubscriptionParams holds input parameters for [UserClient.GetSKUSubscription] (DISCORD_GET_SKU_SUBSCRIPTION).

**Campos:**

- `SkuID` (`string`) — tag ``json:"sku_id"``: SkuID: The ID of the SKU the subscription belongs to.
- `SubscriptionID` (`string`) — tag ``json:"subscription_id"``: SubscriptionID: The ID of the subscription to retrieve.

#### `type UserGetUserApplicationRoleConnectionParams` (struct)

```go
type UserGetUserApplicationRoleConnectionParams struct {
	// ApplicationID: The unique identifier (snowflake ID) of the application to get the role connection for.
	ApplicationID string `json:"application_id"`
}
```

UserGetUserApplicationRoleConnectionParams holds input parameters for [UserClient.GetUserApplicationRoleConnection] (DISCORD_GET_USER_APPLICATION_ROLE_CONNECTION).

**Campos:**

- `ApplicationID` (`string`) — tag ``json:"application_id"``: ApplicationID: The unique identifier (snowflake ID) of the application to get the role connection for.

#### `type UserGetUserParams` (struct)

```go
type UserGetUserParams struct {
	// UserID: The ID of the user to retrieve.
	UserID string `json:"user_id"`
}
```

UserGetUserParams holds input parameters for [UserClient.GetUser] (DISCORD_GET_USER).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The ID of the user to retrieve.

#### `type UserInviteResolveParams` (struct)

```go
type UserInviteResolveParams struct {
	// Code: The invite code to resolve (e.g., "discord-api" for vanity URLs, "abc123xyz" for regular invite codes, or a full URL like...
	Code string `json:"code"`
	// WithCounts: Whether to include approximate member counts (approximate_member_count and approximate_presence_count) in the response.
	WithCounts *bool `json:"with_counts,omitzero"`
	// WithExpiration: Whether to include the expiration date (expires_at) in the response.
	WithExpiration *bool `json:"with_expiration,omitzero"`
	// GuildScheduledEventID: The guild scheduled event ID to include with the invite.
	GuildScheduledEventID string `json:"guild_scheduled_event_id,omitzero"`
}
```

UserInviteResolveParams holds input parameters for [UserClient.InviteResolve] (DISCORD_INVITE_RESOLVE).

**Campos:**

- `Code` (`string`) — tag ``json:"code"``: Code: The invite code to resolve (e.g., "discord-api" for vanity URLs, "abc123xyz" for regular invite codes, or a full URL like...
- `WithCounts` (`*bool`) — tag ``json:"with_counts,omitzero"``: WithCounts: Whether to include approximate member counts (approximate_member_count and approximate_presence_count) in the response.
- `WithExpiration` (`*bool`) — tag ``json:"with_expiration,omitzero"``: WithExpiration: Whether to include the expiration date (expires_at) in the response.
- `GuildScheduledEventID` (`string`) — tag ``json:"guild_scheduled_event_id,omitzero"``: GuildScheduledEventID: The guild scheduled event ID to include with the invite.

#### `type UserLeaveGuildParams` (struct)

```go
type UserLeaveGuildParams struct {
	// GuildID: The unique identifier (snowflake ID) of the guild to leave.
	GuildID string `json:"guild_id"`
}
```

UserLeaveGuildParams holds input parameters for [UserClient.LeaveGuild] (DISCORD_LEAVE_GUILD).

**Campos:**

- `GuildID` (`string`) — tag ``json:"guild_id"``: GuildID: The unique identifier (snowflake ID) of the guild to leave.

#### `type UserListMyConnectionsParams` (struct)

```go
type UserListMyConnectionsParams struct {
}
```

UserListMyConnectionsParams holds input parameters for [UserClient.ListMyConnections] (DISCORD_LIST_MY_CONNECTIONS).

#### `type UserListMyGuildsParams` (struct)

```go
type UserListMyGuildsParams struct {
	// After: Get guilds after this guild ID.
	After string `json:"after,omitzero"`
	// Limit: Max number of guilds to return (1-200, default 200).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Get guilds before this guild ID.
	Before string `json:"before,omitzero"`
	// WithCounts: Include approximate member and presence counts for each guild.
	WithCounts *bool `json:"with_counts,omitzero"`
}
```

UserListMyGuildsParams holds input parameters for [UserClient.ListMyGuilds] (DISCORD_LIST_MY_GUILDS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Get guilds after this guild ID.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Max number of guilds to return (1-200, default 200).
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Get guilds before this guild ID.
- `WithCounts` (`*bool`) — tag ``json:"with_counts,omitzero"``: WithCounts: Include approximate member and presence counts for each guild.

#### `type UserListSKUSubscriptionsParams` (struct)

```go
type UserListSKUSubscriptionsParams struct {
	// After: Retrieve subscriptions after this subscription ID for forward pagination.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of subscriptions to return (1-100, default 100).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Retrieve subscriptions before this subscription ID for backward pagination.
	Before string `json:"before,omitzero"`
	// SkuID: The ID of the SKU to list subscriptions for.
	SkuID string `json:"sku_id"`
	// UserID: The user ID to filter subscriptions for.
	UserID string `json:"user_id,omitzero"`
}
```

UserListSKUSubscriptionsParams holds input parameters for [UserClient.ListSKUSubscriptions] (DISCORD_LIST_SKU_SUBSCRIPTIONS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Retrieve subscriptions after this subscription ID for forward pagination.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of subscriptions to return (1-100, default 100).
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Retrieve subscriptions before this subscription ID for backward pagination.
- `SkuID` (`string`) — tag ``json:"sku_id"``: SkuID: The ID of the SKU to list subscriptions for.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user ID to filter subscriptions for.

#### `type UserListStickerPacksParams` (struct)

```go
type UserListStickerPacksParams struct {
}
```

UserListStickerPacksParams holds input parameters for [UserClient.ListStickerPacks] (DISCORD_LIST_STICKER_PACKS).

#### `type UserModifyCurrentUserParams` (struct)

```go
type UserModifyCurrentUserParams struct {
	// Avatar: New avatar as a base64-encoded image data URI (e.g., 'data:image/png;base64,...').
	Avatar string `json:"avatar,omitzero"`
	// Username: New username for the user.
	Username string `json:"username,omitzero"`
	// RemoveAvatar: Set to true to remove the user's avatar (sends null to Discord API).
	RemoveAvatar *bool `json:"remove_avatar,omitzero"`
}
```

UserModifyCurrentUserParams holds input parameters for [UserClient.ModifyCurrentUser] (DISCORD_MODIFY_CURRENT_USER).

**Campos:**

- `Avatar` (`string`) — tag ``json:"avatar,omitzero"``: Avatar: New avatar as a base64-encoded image data URI (e.g., 'data:image/png;base64,...').
- `Username` (`string`) — tag ``json:"username,omitzero"``: Username: New username for the user.
- `RemoveAvatar` (`*bool`) — tag ``json:"remove_avatar,omitzero"``: RemoveAvatar: Set to true to remove the user's avatar (sends null to Discord API).

#### `type UserOption` (named)

```go
type UserOption func(*UserClient) error
```

UserOption configures a [*UserClient] created by [NewUserClient].

**Construtores:**

```go
func WithUserConnectedAccountID(id string) UserOption
```

- **Parâmetros:** `id string`
- **Retornos:** `UserOption`

WithUserConnectedAccountID sets the default Composio connected account ID
(for example, "ca_...") sent with every "discord" user OAuth2 tool execution.

```go
func WithUserUserID(id string) UserOption
```

- **Parâmetros:** `id string`
- **Retornos:** `UserOption`

WithUserUserID sets the default Composio end-user ID sent with every
"discord" user OAuth2 tool execution.

```go
func WithUserVersion(version string) UserOption
```

- **Parâmetros:** `version string`
- **Retornos:** `UserOption`

WithUserVersion overrides the pinned Composio "discord" user OAuth2 toolkit
version (default [DefaultUserVersion]).

#### `type UserUpdateUserApplicationRoleConnectionParams` (struct)

```go
type UserUpdateUserApplicationRoleConnectionParams struct {
	// Metadata: Object mapping application role connection metadata keys to their string-ified values.
	Metadata json.RawMessage `json:"metadata,omitzero"`
	// PlatformName: The vanity name of the platform a bot has connected (max 50 characters).
	PlatformName string `json:"platform_name,omitzero"`
	// ApplicationID: The unique identifier (snowflake ID) of the application to update the role connection for.
	ApplicationID string `json:"application_id"`
	// PlatformUsername: The username on the platform a bot has connected (max 100 characters).
	PlatformUsername string `json:"platform_username,omitzero"`
}
```

UserUpdateUserApplicationRoleConnectionParams holds input parameters for [UserClient.UpdateUserApplicationRoleConnection] (DISCORD_UPDATE_USER_APPLICATION_ROLE_CONNECTION).

**Campos:**

- `Metadata` (`json.RawMessage`) — tag ``json:"metadata,omitzero"``: Metadata: Object mapping application role connection metadata keys to their string-ified values.
- `PlatformName` (`string`) — tag ``json:"platform_name,omitzero"``: PlatformName: The vanity name of the platform a bot has connected (max 50 characters).
- `ApplicationID` (`string`) — tag ``json:"application_id"``: ApplicationID: The unique identifier (snowflake ID) of the application to update the role connection for.
- `PlatformUsername` (`string`) — tag ``json:"platform_username,omitzero"``: PlatformUsername: The username on the platform a bot has connected (max 100 characters).

#### `type WebhookMessageResult` (struct)

```go
type WebhookMessageResult struct {
	// MessageID is the created message snowflake (empty when Wait is false).
	MessageID string
	// ChannelID is the destination channel snowflake when returned.
	ChannelID string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the unmodified JSON response payload. Never printed by String
	// or GoString.
	Raw json.RawMessage
}
```

WebhookMessageResult holds the output of [BotClient.SendWebhook]. Its String
and GoString methods never print Raw so webhook tokens cannot leak into logs.

**Campos:**

- `MessageID` (`string`): MessageID is the created message snowflake (empty when Wait is false).
- `ChannelID` (`string`): ChannelID is the destination channel snowflake when returned.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw holds the unmodified JSON response payload. Never printed by String

**Métodos:**

```go
func (r WebhookMessageResult) GoString() string
```

- **Retornos:** `string`

GoString implements [fmt.GoStringer] without printing Raw payload bytes.

```go
func (r WebhookMessageResult) String() string
```

- **Retornos:** `string`

String implements [fmt.Stringer] without printing Raw payload bytes.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/discord/examples/announcement-thread"
```

Command announcement-thread sends a formatted embed announcement to a Discord
channel and opens a discussion thread attached to that message.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/discord/examples/channel-history"
```

Command channel-history reads recent messages from a Discord channel and
prints them in ascending chronological order.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/discord/examples/direct-message"
```

Command direct-message opens a 1-on-1 DM channel and sends a message as the
bot. Requires a custom Discord application configured in Composio.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/discord/examples/list-servers-channels"
```

Command list-servers-channels lists the authenticated user's Discord guilds
via UserClient and the channels of the bot's connected guild via BotClient.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/discord/examples/webhook-alert"
```

Command webhook-alert sends a formatted alert through an official Discord
webhook URL wrapped in discord.Secret.

