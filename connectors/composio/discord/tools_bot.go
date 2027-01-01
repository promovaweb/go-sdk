package discord

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// Tool slug constants for the Discord Bot toolkit.
const (
	// SlugAddGroupDMUser is the Composio tool slug for Add recipient to group channel.
	SlugAddGroupDMUser = "DISCORDBOT_ADD_GROUP_DM_USER"
	// SlugAddGuildMember is the Composio tool slug for Add guild member.
	SlugAddGuildMember = "DISCORDBOT_ADD_GUILD_MEMBER"
	// SlugAddGuildMemberRole is the Composio tool slug for Assign role to guild member.
	SlugAddGuildMemberRole = "DISCORDBOT_ADD_GUILD_MEMBER_ROLE"
	// SlugAddMyMessageReaction is the Composio tool slug for Add Reaction To Message.
	SlugAddMyMessageReaction = "DISCORDBOT_ADD_MY_MESSAGE_REACTION"
	// SlugAddThreadMember is the Composio tool slug for Add thread member.
	SlugAddThreadMember = "DISCORDBOT_ADD_THREAD_MEMBER"
	// SlugBanUserFromGuild is the Composio tool slug for Ban user from guild.
	SlugBanUserFromGuild = "DISCORDBOT_BAN_USER_FROM_GUILD"
	// SlugBulkBanUsersFromGuild is the Composio tool slug for Bulk ban users from guild.
	SlugBulkBanUsersFromGuild = "DISCORDBOT_BULK_BAN_USERS_FROM_GUILD"
	// SlugBulkDeleteMessages is the Composio tool slug for Bulk Delete Messages.
	SlugBulkDeleteMessages = "DISCORDBOT_BULK_DELETE_MESSAGES"
	// SlugCreateApplicationCommand is the Composio tool slug for Create global application command.
	SlugCreateApplicationCommand = "DISCORDBOT_CREATE_APPLICATION_COMMAND"
	// SlugCreateAutoModerationRule is the Composio tool slug for Create auto moderation rule.
	SlugCreateAutoModerationRule = "DISCORDBOT_CREATE_AUTO_MODERATION_RULE"
	// SlugCreateChannelInvite is the Composio tool slug for Create channel invite.
	SlugCreateChannelInvite = "DISCORDBOT_CREATE_CHANNEL_INVITE"
	// SlugCreateDM is the Composio tool slug for Initiate user channel with recipient.
	SlugCreateDM = "DISCORDBOT_CREATE_DM"
	// SlugCreateGuild is the Composio tool slug for Create new guild.
	SlugCreateGuild = "DISCORDBOT_CREATE_GUILD"
	// SlugCreateGuildApplicationCommand is the Composio tool slug for Create guild application command.
	SlugCreateGuildApplicationCommand = "DISCORDBOT_CREATE_GUILD_APPLICATION_COMMAND"
	// SlugCreateGuildChannel is the Composio tool slug for Create guild channel.
	SlugCreateGuildChannel = "DISCORDBOT_CREATE_GUILD_CHANNEL"
	// SlugCreateGuildEmoji is the Composio tool slug for Create guild emoji.
	SlugCreateGuildEmoji = "DISCORDBOT_CREATE_GUILD_EMOJI"
	// SlugCreateGuildFromTemplate is the Composio tool slug for Create guild from template.
	SlugCreateGuildFromTemplate = "DISCORDBOT_CREATE_GUILD_FROM_TEMPLATE"
	// SlugCreateGuildRole is the Composio tool slug for Create role with guild id.
	SlugCreateGuildRole = "DISCORDBOT_CREATE_GUILD_ROLE"
	// SlugCreateGuildScheduledEvent is the Composio tool slug for Create guild scheduled event.
	SlugCreateGuildScheduledEvent = "DISCORDBOT_CREATE_GUILD_SCHEDULED_EVENT"
	// SlugCreateGuildSticker is the Composio tool slug for Create guild sticker.
	SlugCreateGuildSticker = "DISCORDBOT_CREATE_GUILD_STICKER"
	// SlugCreateGuildTemplate is the Composio tool slug for Create guild template.
	SlugCreateGuildTemplate = "DISCORDBOT_CREATE_GUILD_TEMPLATE"
	// SlugCreateInteractionResponse is the Composio tool slug for Post interaction callback.
	SlugCreateInteractionResponse = "DISCORDBOT_CREATE_INTERACTION_RESPONSE"
	// SlugCreateMessage is the Composio tool slug for Send Message To Channel.
	SlugCreateMessage = "DISCORDBOT_CREATE_MESSAGE"
	// SlugCreateStageInstance is the Composio tool slug for Create stage instance.
	SlugCreateStageInstance = "DISCORDBOT_CREATE_STAGE_INSTANCE"
	// SlugCreateThread is the Composio tool slug for Create new thread in channel.
	SlugCreateThread = "DISCORDBOT_CREATE_THREAD"
	// SlugCreateThreadFromMessage is the Composio tool slug for Create thread from message.
	SlugCreateThreadFromMessage = "DISCORDBOT_CREATE_THREAD_FROM_MESSAGE"
	// SlugCreateWebhook is the Composio tool slug for Create channel webhook.
	SlugCreateWebhook = "DISCORDBOT_CREATE_WEBHOOK"
	// SlugCrosspostMessage is the Composio tool slug for Crosspost Message.
	SlugCrosspostMessage = "DISCORDBOT_CROSSPOST_MESSAGE"
	// SlugDeleteAllMessageReactions is the Composio tool slug for Delete All Reactions.
	SlugDeleteAllMessageReactions = "DISCORDBOT_DELETE_ALL_MESSAGE_REACTIONS"
	// SlugDeleteAllMessageReactionsByEmoji is the Composio tool slug for Delete All Reactions By Emoji.
	SlugDeleteAllMessageReactionsByEmoji = "DISCORDBOT_DELETE_ALL_MESSAGE_REACTIONS_BY_EMOJI"
	// SlugDeleteApplicationCommand is the Composio tool slug for Delete global application command.
	SlugDeleteApplicationCommand = "DISCORDBOT_DELETE_APPLICATION_COMMAND"
	// SlugDeleteAutoModerationRule is the Composio tool slug for Delete auto moderation rule.
	SlugDeleteAutoModerationRule = "DISCORDBOT_DELETE_AUTO_MODERATION_RULE"
	// SlugDeleteChannel is the Composio tool slug for Delete channel by id.
	SlugDeleteChannel = "DISCORDBOT_DELETE_CHANNEL"
	// SlugDeleteChannelPermissionOverwrite is the Composio tool slug for Delete channel permission override.
	SlugDeleteChannelPermissionOverwrite = "DISCORDBOT_DELETE_CHANNEL_PERMISSION_OVERWRITE"
	// SlugDeleteGroupDMUser is the Composio tool slug for Remove user from group DM.
	SlugDeleteGroupDMUser = "DISCORDBOT_DELETE_GROUP_DM_USER"
	// SlugDeleteGuild is the Composio tool slug for Delete guild by id.
	SlugDeleteGuild = "DISCORDBOT_DELETE_GUILD"
	// SlugDeleteGuildApplicationCommand is the Composio tool slug for Delete guild application command.
	SlugDeleteGuildApplicationCommand = "DISCORDBOT_DELETE_GUILD_APPLICATION_COMMAND"
	// SlugDeleteGuildEmoji is the Composio tool slug for Delete guild emoji by id.
	SlugDeleteGuildEmoji = "DISCORDBOT_DELETE_GUILD_EMOJI"
	// SlugDeleteGuildIntegration is the Composio tool slug for Delete guild integration.
	SlugDeleteGuildIntegration = "DISCORDBOT_DELETE_GUILD_INTEGRATION"
	// SlugDeleteGuildMember is the Composio tool slug for Delete guild member by id.
	SlugDeleteGuildMember = "DISCORDBOT_DELETE_GUILD_MEMBER"
	// SlugDeleteGuildMemberRole is the Composio tool slug for Delete guild member role.
	SlugDeleteGuildMemberRole = "DISCORDBOT_DELETE_GUILD_MEMBER_ROLE"
	// SlugDeleteGuildRole is the Composio tool slug for Delete role from guild.
	SlugDeleteGuildRole = "DISCORDBOT_DELETE_GUILD_ROLE"
	// SlugDeleteGuildScheduledEvent is the Composio tool slug for Delete guild scheduled event.
	SlugDeleteGuildScheduledEvent = "DISCORDBOT_DELETE_GUILD_SCHEDULED_EVENT"
	// SlugDeleteGuildSticker is the Composio tool slug for Delete guild sticker.
	SlugDeleteGuildSticker = "DISCORDBOT_DELETE_GUILD_STICKER"
	// SlugDeleteGuildTemplate is the Composio tool slug for Delete guild template by code.
	SlugDeleteGuildTemplate = "DISCORDBOT_DELETE_GUILD_TEMPLATE"
	// SlugDeleteMessage is the Composio tool slug for Delete Message.
	SlugDeleteMessage = "DISCORDBOT_DELETE_MESSAGE"
	// SlugDeleteMyMessageReaction is the Composio tool slug for Remove My Reaction.
	SlugDeleteMyMessageReaction = "DISCORDBOT_DELETE_MY_MESSAGE_REACTION"
	// SlugDeleteOriginalWebhookMessage is the Composio tool slug for Delete original webhook message.
	SlugDeleteOriginalWebhookMessage = "DISCORDBOT_DELETE_ORIGINAL_WEBHOOK_MESSAGE"
	// SlugDeleteStageInstance is the Composio tool slug for Delete stage instance.
	SlugDeleteStageInstance = "DISCORDBOT_DELETE_STAGE_INSTANCE"
	// SlugDeleteThreadMember is the Composio tool slug for Remove thread member.
	SlugDeleteThreadMember = "DISCORDBOT_DELETE_THREAD_MEMBER"
	// SlugDeleteUserMessageReaction is the Composio tool slug for Remove User Reaction.
	SlugDeleteUserMessageReaction = "DISCORDBOT_DELETE_USER_MESSAGE_REACTION"
	// SlugDeleteWebhook is the Composio tool slug for Delete webhook by id.
	SlugDeleteWebhook = "DISCORDBOT_DELETE_WEBHOOK"
	// SlugDeleteWebhookByToken is the Composio tool slug for Delete webhook by token.
	SlugDeleteWebhookByToken = "DISCORDBOT_DELETE_WEBHOOK_BY_TOKEN" //nolint:gosec // Composio tool slug constant, not a credential.
	// SlugDeleteWebhookMessage is the Composio tool slug for Delete webhook message.
	SlugDeleteWebhookMessage = "DISCORDBOT_DELETE_WEBHOOK_MESSAGE"
	// SlugExecuteGitHubCompatibleWebhook is the Composio tool slug for Execute GitHub-compatible webhook.
	SlugExecuteGitHubCompatibleWebhook = "DISCORDBOT_EXECUTE_GITHUB_COMPATIBLE_WEBHOOK"
	// SlugExecuteSlackCompatibleWebhook is the Composio tool slug for Execute Slack-compatible webhook.
	SlugExecuteSlackCompatibleWebhook = "DISCORDBOT_EXECUTE_SLACK_COMPATIBLE_WEBHOOK"
	// SlugExecuteWebhook is the Composio tool slug for Execute webhook.
	SlugExecuteWebhook = "DISCORDBOT_EXECUTE_WEBHOOK"
	// SlugFollowChannel is the Composio tool slug for Add follower to channel via webhook.
	SlugFollowChannel = "DISCORDBOT_FOLLOW_CHANNEL"
	// SlugGetActiveGuildThreads is the Composio tool slug for List active threads in guild.
	SlugGetActiveGuildThreads = "DISCORDBOT_GET_ACTIVE_GUILD_THREADS"
	// SlugGetApplication is the Composio tool slug for Get application details.
	SlugGetApplication = "DISCORDBOT_GET_APPLICATION"
	// SlugGetApplicationCommand is the Composio tool slug for Get global application command.
	SlugGetApplicationCommand = "DISCORDBOT_GET_APPLICATION_COMMAND"
	// SlugGetApplicationRoleConnectionsMetadata is the Composio tool slug for Get application role connections metadata.
	SlugGetApplicationRoleConnectionsMetadata = "DISCORDBOT_GET_APPLICATION_ROLE_CONNECTIONS_METADATA"
	// SlugGetApplicationUserRoleConnection is the Composio tool slug for Get user role connection.
	SlugGetApplicationUserRoleConnection = "DISCORDBOT_GET_APPLICATION_USER_ROLE_CONNECTION"
	// SlugGetAutoModerationRule is the Composio tool slug for Get auto moderation rule.
	SlugGetAutoModerationRule = "DISCORDBOT_GET_AUTO_MODERATION_RULE"
	// SlugGetBotGateway is the Composio tool slug for Get bot gateway.
	SlugGetBotGateway = "DISCORDBOT_GET_BOT_GATEWAY"
	// SlugGetChannel is the Composio tool slug for Retrieve channel details.
	SlugGetChannel = "DISCORDBOT_GET_CHANNEL"
	// SlugGetConnectedGuild is the Composio tool slug for Get connected guild.
	SlugGetConnectedGuild = "DISCORDBOT_GET_CONNECTED_GUILD"
	// SlugGetGateway is the Composio tool slug for Get gateway URL.
	SlugGetGateway = "DISCORDBOT_GET_GATEWAY"
	// SlugGetGuild is the Composio tool slug for Retrieve guild details.
	SlugGetGuild = "DISCORDBOT_GET_GUILD"
	// SlugGetGuildApplicationCommand is the Composio tool slug for Get guild application command.
	SlugGetGuildApplicationCommand = "DISCORDBOT_GET_GUILD_APPLICATION_COMMAND"
	// SlugGetGuildApplicationCommandPermissions is the Composio tool slug for Get guild command permissions.
	SlugGetGuildApplicationCommandPermissions = "DISCORDBOT_GET_GUILD_APPLICATION_COMMAND_PERMISSIONS"
	// SlugGetGuildBan is the Composio tool slug for Get guild ban.
	SlugGetGuildBan = "DISCORDBOT_GET_GUILD_BAN"
	// SlugGetGuildEmoji is the Composio tool slug for Fetch emoji by guild and id.
	SlugGetGuildEmoji = "DISCORDBOT_GET_GUILD_EMOJI"
	// SlugGetGuildMember is the Composio tool slug for Retrieve guild member by user id.
	SlugGetGuildMember = "DISCORDBOT_GET_GUILD_MEMBER"
	// SlugGetGuildPreview is the Composio tool slug for Preview guild by id.
	SlugGetGuildPreview = "DISCORDBOT_GET_GUILD_PREVIEW"
	// SlugGetGuildScheduledEvent is the Composio tool slug for Get guild scheduled event.
	SlugGetGuildScheduledEvent = "DISCORDBOT_GET_GUILD_SCHEDULED_EVENT"
	// SlugGetGuildSticker is the Composio tool slug for Retrieve sticker from guild.
	SlugGetGuildSticker = "DISCORDBOT_GET_GUILD_STICKER"
	// SlugGetGuildTemplate is the Composio tool slug for Retrieve guild template with code.
	SlugGetGuildTemplate = "DISCORDBOT_GET_GUILD_TEMPLATE"
	// SlugGetGuildVanityURL is the Composio tool slug for Retrieve guild vanity url.
	SlugGetGuildVanityURL = "DISCORDBOT_GET_GUILD_VANITY_URL"
	// SlugGetGuildWebhooks is the Composio tool slug for Retrieve guild webhooks.
	SlugGetGuildWebhooks = "DISCORDBOT_GET_GUILD_WEBHOOKS"
	// SlugGetGuildWelcomeScreen is the Composio tool slug for Retrieve guild welcome screen.
	SlugGetGuildWelcomeScreen = "DISCORDBOT_GET_GUILD_WELCOME_SCREEN"
	// SlugGetGuildWidget is the Composio tool slug for Retrieve guild widget json.
	SlugGetGuildWidget = "DISCORDBOT_GET_GUILD_WIDGET"
	// SlugGetGuildWidgetPNG is the Composio tool slug for Get Guild Widget PNG.
	SlugGetGuildWidgetPNG = "DISCORDBOT_GET_GUILD_WIDGET_PNG"
	// SlugGetGuildWidgetSettings is the Composio tool slug for Retrieve guild widget settings.
	SlugGetGuildWidgetSettings = "DISCORDBOT_GET_GUILD_WIDGET_SETTINGS"
	// SlugGetGuildsOnboarding is the Composio tool slug for Get guild onboarding.
	SlugGetGuildsOnboarding = "DISCORDBOT_GET_GUILDS_ONBOARDING"
	// SlugGetMessage is the Composio tool slug for Get Message.
	SlugGetMessage = "DISCORDBOT_GET_MESSAGE"
	// SlugGetMyApplication is the Composio tool slug for Get my application.
	SlugGetMyApplication = "DISCORDBOT_GET_MY_APPLICATION"
	// SlugGetMyOAuth2Application is the Composio tool slug for Get my OAuth2 application.
	SlugGetMyOAuth2Application = "DISCORDBOT_GET_MY_OAUTH2_APPLICATION"
	// SlugGetOriginalWebhookMessage is the Composio tool slug for Retrieve original webhook message.
	SlugGetOriginalWebhookMessage = "DISCORDBOT_GET_ORIGINAL_WEBHOOK_MESSAGE"
	// SlugGetPublicKeys is the Composio tool slug for Get OAuth2 public keys.
	SlugGetPublicKeys = "DISCORDBOT_GET_PUBLIC_KEYS"
	// SlugGetStageInstance is the Composio tool slug for Get stage instance.
	SlugGetStageInstance = "DISCORDBOT_GET_STAGE_INSTANCE"
	// SlugGetSticker is the Composio tool slug for Get sticker.
	SlugGetSticker = "DISCORDBOT_GET_STICKER"
	// SlugGetThreadMember is the Composio tool slug for Retrieve thread member by id.
	SlugGetThreadMember = "DISCORDBOT_GET_THREAD_MEMBER"
	// SlugGetUser is the Composio tool slug for Get user.
	SlugGetUser = "DISCORDBOT_GET_USER"
	// SlugGetWebhook is the Composio tool slug for Retrieve webhook by id.
	SlugGetWebhook = "DISCORDBOT_GET_WEBHOOK"
	// SlugGetWebhookByToken is the Composio tool slug for Retrieve webhook by token.
	SlugGetWebhookByToken = "DISCORDBOT_GET_WEBHOOK_BY_TOKEN" //nolint:gosec // Composio tool slug constant, not a credential.
	// SlugGetWebhookMessage is the Composio tool slug for Retrieve webhook message.
	SlugGetWebhookMessage = "DISCORDBOT_GET_WEBHOOK_MESSAGE"
	// SlugInviteResolve is the Composio tool slug for Resolve invite by code.
	SlugInviteResolve = "DISCORDBOT_INVITE_RESOLVE"
	// SlugInviteRevoke is the Composio tool slug for Revoke invite by code.
	SlugInviteRevoke = "DISCORDBOT_INVITE_REVOKE"
	// SlugJoinThread is the Composio tool slug for Join thread.
	SlugJoinThread = "DISCORDBOT_JOIN_THREAD"
	// SlugLeaveGuild is the Composio tool slug for Leave Guild.
	SlugLeaveGuild = "DISCORDBOT_LEAVE_GUILD"
	// SlugLeaveThread is the Composio tool slug for Leave thread.
	SlugLeaveThread = "DISCORDBOT_LEAVE_THREAD"
	// SlugListApplicationCommands is the Composio tool slug for List global application commands.
	SlugListApplicationCommands = "DISCORDBOT_LIST_APPLICATION_COMMANDS"
	// SlugListAutoModerationRules is the Composio tool slug for List auto moderation rules.
	SlugListAutoModerationRules = "DISCORDBOT_LIST_AUTO_MODERATION_RULES"
	// SlugListChannelInvites is the Composio tool slug for List channel invites.
	SlugListChannelInvites = "DISCORDBOT_LIST_CHANNEL_INVITES"
	// SlugListChannelWebhooks is the Composio tool slug for List Channel Webhooks.
	SlugListChannelWebhooks = "DISCORDBOT_LIST_CHANNEL_WEBHOOKS"
	// SlugListGuildApplicationCommandPermissions is the Composio tool slug for List guild command permissions.
	SlugListGuildApplicationCommandPermissions = "DISCORDBOT_LIST_GUILD_APPLICATION_COMMAND_PERMISSIONS"
	// SlugListGuildApplicationCommands is the Composio tool slug for List guild application commands.
	SlugListGuildApplicationCommands = "DISCORDBOT_LIST_GUILD_APPLICATION_COMMANDS"
	// SlugListGuildAuditLogEntries is the Composio tool slug for Get guild audit logs.
	SlugListGuildAuditLogEntries = "DISCORDBOT_LIST_GUILD_AUDIT_LOG_ENTRIES"
	// SlugListGuildBans is the Composio tool slug for List guild bans.
	SlugListGuildBans = "DISCORDBOT_LIST_GUILD_BANS"
	// SlugListGuildChannels is the Composio tool slug for Retrieve guild channels.
	SlugListGuildChannels = "DISCORDBOT_LIST_GUILD_CHANNELS"
	// SlugListGuildEmojis is the Composio tool slug for Retrieve guild emojis.
	SlugListGuildEmojis = "DISCORDBOT_LIST_GUILD_EMOJIS"
	// SlugListGuildIntegrations is the Composio tool slug for List guild integrations.
	SlugListGuildIntegrations = "DISCORDBOT_LIST_GUILD_INTEGRATIONS"
	// SlugListGuildInvites is the Composio tool slug for List guild invites.
	SlugListGuildInvites = "DISCORDBOT_LIST_GUILD_INVITES"
	// SlugListGuildMembers is the Composio tool slug for Get guild members.
	SlugListGuildMembers = "DISCORDBOT_LIST_GUILD_MEMBERS"
	// SlugListGuildRoles is the Composio tool slug for List guild roles.
	SlugListGuildRoles = "DISCORDBOT_LIST_GUILD_ROLES"
	// SlugListGuildScheduledEventUsers is the Composio tool slug for List scheduled event users.
	SlugListGuildScheduledEventUsers = "DISCORDBOT_LIST_GUILD_SCHEDULED_EVENT_USERS"
	// SlugListGuildScheduledEvents is the Composio tool slug for List guild scheduled events.
	SlugListGuildScheduledEvents = "DISCORDBOT_LIST_GUILD_SCHEDULED_EVENTS"
	// SlugListGuildStickers is the Composio tool slug for Retrieve guild stickers.
	SlugListGuildStickers = "DISCORDBOT_LIST_GUILD_STICKERS"
	// SlugListGuildTemplates is the Composio tool slug for Get guild templates by guild id.
	SlugListGuildTemplates = "DISCORDBOT_LIST_GUILD_TEMPLATES"
	// SlugListGuildVoiceRegions is the Composio tool slug for List guild voice regions.
	SlugListGuildVoiceRegions = "DISCORDBOT_LIST_GUILD_VOICE_REGIONS"
	// SlugListMessageReactionsByEmoji is the Composio tool slug for List Reactions By Emoji.
	SlugListMessageReactionsByEmoji = "DISCORDBOT_LIST_MESSAGE_REACTIONS_BY_EMOJI"
	// SlugListMessages is the Composio tool slug for Fetch Messages From Channel.
	SlugListMessages = "DISCORDBOT_LIST_MESSAGES"
	// SlugListMyGuilds is the Composio tool slug for List my guilds.
	SlugListMyGuilds = "DISCORDBOT_LIST_MY_GUILDS"
	// SlugListMyPrivateArchivedThreads is the Composio tool slug for List my private archived threads.
	SlugListMyPrivateArchivedThreads = "DISCORDBOT_LIST_MY_PRIVATE_ARCHIVED_THREADS"
	// SlugListPinnedMessages is the Composio tool slug for List Pinned Messages.
	SlugListPinnedMessages = "DISCORDBOT_LIST_PINNED_MESSAGES"
	// SlugListPrivateArchivedThreads is the Composio tool slug for List private archived threads.
	SlugListPrivateArchivedThreads = "DISCORDBOT_LIST_PRIVATE_ARCHIVED_THREADS"
	// SlugListPublicArchivedThreads is the Composio tool slug for List public archived threads.
	SlugListPublicArchivedThreads = "DISCORDBOT_LIST_PUBLIC_ARCHIVED_THREADS"
	// SlugListStickerPacks is the Composio tool slug for List sticker packs.
	SlugListStickerPacks = "DISCORDBOT_LIST_STICKER_PACKS"
	// SlugListThreadMembers is the Composio tool slug for List thread members.
	SlugListThreadMembers = "DISCORDBOT_LIST_THREAD_MEMBERS"
	// SlugListVoiceRegions is the Composio tool slug for List voice regions.
	SlugListVoiceRegions = "DISCORDBOT_LIST_VOICE_REGIONS"
	// SlugPinMessage is the Composio tool slug for Pin Message.
	SlugPinMessage = "DISCORDBOT_PIN_MESSAGE"
	// SlugPreviewPruneGuild is the Composio tool slug for Preview guild prune.
	SlugPreviewPruneGuild = "DISCORDBOT_PREVIEW_PRUNE_GUILD"
	// SlugPruneGuild is the Composio tool slug for Prune inactive guild members.
	SlugPruneGuild = "DISCORDBOT_PRUNE_GUILD"
	// SlugPutGuildsOnboarding is the Composio tool slug for Update guild onboarding configuration.
	SlugPutGuildsOnboarding = "DISCORDBOT_PUT_GUILDS_ONBOARDING"
	// SlugReorderGuildRoles is the Composio tool slug for Reorder guild roles.
	SlugReorderGuildRoles = "DISCORDBOT_REORDER_GUILD_ROLES"
	// SlugSearchGuildMembers is the Composio tool slug for Search guild members by username or nickname.
	SlugSearchGuildMembers = "DISCORDBOT_SEARCH_GUILD_MEMBERS"
	// SlugSearchGuildMessages is the Composio tool slug for Search guild messages.
	SlugSearchGuildMessages = "DISCORDBOT_SEARCH_GUILD_MESSAGES"
	// SlugSetChannelPermissionOverwrite is the Composio tool slug for Modify channel permissions.
	SlugSetChannelPermissionOverwrite = "DISCORDBOT_SET_CHANNEL_PERMISSION_OVERWRITE"
	// SlugSyncGuildTemplate is the Composio tool slug for Sync guild template.
	SlugSyncGuildTemplate = "DISCORDBOT_SYNC_GUILD_TEMPLATE"
	// SlugTestAuth is the Composio tool slug for Test bot token authentication.
	SlugTestAuth = "DISCORDBOT_TEST_AUTH"
	// SlugTriggerTypingIndicator is the Composio tool slug for Trigger typing indicator.
	SlugTriggerTypingIndicator = "DISCORDBOT_TRIGGER_TYPING_INDICATOR"
	// SlugUnbanUserFromGuild is the Composio tool slug for Unban user from guild.
	SlugUnbanUserFromGuild = "DISCORDBOT_UNBAN_USER_FROM_GUILD"
	// SlugUnpinMessage is the Composio tool slug for Unpin Message.
	SlugUnpinMessage = "DISCORDBOT_UNPIN_MESSAGE"
	// SlugUpdateApplication is the Composio tool slug for Update application.
	SlugUpdateApplication = "DISCORDBOT_UPDATE_APPLICATION"
	// SlugUpdateApplicationCommand is the Composio tool slug for Update global application command.
	SlugUpdateApplicationCommand = "DISCORDBOT_UPDATE_APPLICATION_COMMAND"
	// SlugUpdateApplicationUserRoleConnection is the Composio tool slug for Update user application role connection.
	SlugUpdateApplicationUserRoleConnection = "DISCORDBOT_UPDATE_APPLICATION_USER_ROLE_CONNECTION"
	// SlugUpdateAutoModerationRule is the Composio tool slug for Update auto moderation rule.
	SlugUpdateAutoModerationRule = "DISCORDBOT_UPDATE_AUTO_MODERATION_RULE"
	// SlugUpdateChannel is the Composio tool slug for Update channel settings.
	SlugUpdateChannel = "DISCORDBOT_UPDATE_CHANNEL"
	// SlugUpdateGuild is the Composio tool slug for Update guild settings.
	SlugUpdateGuild = "DISCORDBOT_UPDATE_GUILD"
	// SlugUpdateGuildApplicationCommand is the Composio tool slug for Update guild application command.
	SlugUpdateGuildApplicationCommand = "DISCORDBOT_UPDATE_GUILD_APPLICATION_COMMAND"
	// SlugUpdateGuildEmoji is the Composio tool slug for Update guild emoji.
	SlugUpdateGuildEmoji = "DISCORDBOT_UPDATE_GUILD_EMOJI"
	// SlugUpdateGuildMember is the Composio tool slug for Modify guild member details.
	SlugUpdateGuildMember = "DISCORDBOT_UPDATE_GUILD_MEMBER"
	// SlugUpdateGuildRole is the Composio tool slug for Modify guild role.
	SlugUpdateGuildRole = "DISCORDBOT_UPDATE_GUILD_ROLE"
	// SlugUpdateGuildScheduledEvent is the Composio tool slug for Update guild scheduled event.
	SlugUpdateGuildScheduledEvent = "DISCORDBOT_UPDATE_GUILD_SCHEDULED_EVENT"
	// SlugUpdateGuildSticker is the Composio tool slug for Update guild sticker info.
	SlugUpdateGuildSticker = "DISCORDBOT_UPDATE_GUILD_STICKER"
	// SlugUpdateGuildTemplate is the Composio tool slug for Update guild template.
	SlugUpdateGuildTemplate = "DISCORDBOT_UPDATE_GUILD_TEMPLATE"
	// SlugUpdateGuildWelcomeScreen is the Composio tool slug for Update guild welcome screen.
	SlugUpdateGuildWelcomeScreen = "DISCORDBOT_UPDATE_GUILD_WELCOME_SCREEN"
	// SlugUpdateGuildWidgetSettings is the Composio tool slug for Update guild widget settings.
	SlugUpdateGuildWidgetSettings = "DISCORDBOT_UPDATE_GUILD_WIDGET_SETTINGS"
	// SlugUpdateMessage is the Composio tool slug for Edit Message.
	SlugUpdateMessage = "DISCORDBOT_UPDATE_MESSAGE"
	// SlugUpdateMyApplication is the Composio tool slug for Update my application.
	SlugUpdateMyApplication = "DISCORDBOT_UPDATE_MY_APPLICATION"
	// SlugUpdateMyGuildMember is the Composio tool slug for Update bot's nickname in guild.
	SlugUpdateMyGuildMember = "DISCORDBOT_UPDATE_MY_GUILD_MEMBER"
	// SlugUpdateMyUser is the Composio tool slug for Update current bot user profile.
	SlugUpdateMyUser = "DISCORDBOT_UPDATE_MY_USER"
	// SlugUpdateOriginalWebhookMessage is the Composio tool slug for Update original webhook message.
	SlugUpdateOriginalWebhookMessage = "DISCORDBOT_UPDATE_ORIGINAL_WEBHOOK_MESSAGE"
	// SlugUpdateSelfVoiceState is the Composio tool slug for Update own voice state.
	SlugUpdateSelfVoiceState = "DISCORDBOT_UPDATE_SELF_VOICE_STATE"
	// SlugUpdateVoiceState is the Composio tool slug for Update user voice state.
	SlugUpdateVoiceState = "DISCORDBOT_UPDATE_VOICE_STATE"
	// SlugUpdateWebhook is the Composio tool slug for Update webhook details.
	SlugUpdateWebhook = "DISCORDBOT_UPDATE_WEBHOOK"
	// SlugUpdateWebhookByToken is the Composio tool slug for Update webhook by token.
	SlugUpdateWebhookByToken = "DISCORDBOT_UPDATE_WEBHOOK_BY_TOKEN" //nolint:gosec // Composio tool slug constant, not a credential.
	// SlugUpdateWebhookMessage is the Composio tool slug for Update webhook message.
	SlugUpdateWebhookMessage = "DISCORDBOT_UPDATE_WEBHOOK_MESSAGE"
)

// AddGroupDMUserParams holds input parameters for [BotClient.AddGroupDMUser] (DISCORDBOT_ADD_GROUP_DM_USER).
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

// AddGroupDMUser executes DISCORDBOT_ADD_GROUP_DM_USER (Add recipient to group channel).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Discord Bot toolkit documentation. Prefer the non-deprecated replacement action.
func (c *BotClient) AddGroupDMUser(ctx context.Context, in AddGroupDMUserParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("discord: user_id is required")
	}
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	return c.execute(ctx, SlugAddGroupDMUser, in)
}

// AddGuildMemberParams holds input parameters for [BotClient.AddGuildMember] (DISCORDBOT_ADD_GUILD_MEMBER).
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

// AddGuildMember executes DISCORDBOT_ADD_GUILD_MEMBER (Add guild member).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) AddGuildMember(ctx context.Context, in AddGuildMemberParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("discord: user_id is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	if strings.TrimSpace(in.AccessToken) == "" {
		return ToolResult{}, nil, errors.New("discord: access_token is required")
	}
	return c.execute(ctx, SlugAddGuildMember, in)
}

// AddGuildMemberRoleParams holds input parameters for [BotClient.AddGuildMemberRole] (DISCORDBOT_ADD_GUILD_MEMBER_ROLE).
type AddGuildMemberRoleParams struct {
	// RoleID: The unique identifier (snowflake ID) of the Discord role to be assigned to the member.
	RoleID string `json:"role_id"`
	// UserID: The unique identifier (snowflake ID) of the Discord user to whom the role will be added.
	UserID string `json:"user_id"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild where the member and role exist.
	GuildID string `json:"guild_id"`
}

// AddGuildMemberRole executes DISCORDBOT_ADD_GUILD_MEMBER_ROLE (Assign role to guild member).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) AddGuildMemberRole(ctx context.Context, in AddGuildMemberRoleParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.RoleID) == "" {
		return ToolResult{}, nil, errors.New("discord: role_id is required")
	}
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("discord: user_id is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugAddGuildMemberRole, in)
}

// AddMyMessageReactionParams holds input parameters for [BotClient.AddMyMessageReaction] (DISCORDBOT_ADD_MY_MESSAGE_REACTION).
type AddMyMessageReactionParams struct {
	// Emoji: Emoji to react with.
	Emoji string `json:"emoji"`
	// ChannelID: ID of the channel containing the message.
	ChannelID string `json:"channel_id"`
	// MessageID: ID of the message to react to.
	MessageID string `json:"message_id"`
}

// AddMyMessageReaction executes DISCORDBOT_ADD_MY_MESSAGE_REACTION (Add Reaction To Message).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) AddMyMessageReaction(ctx context.Context, in AddMyMessageReactionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Emoji) == "" {
		return ToolResult{}, nil, errors.New("discord: emoji is required")
	}
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	if strings.TrimSpace(in.MessageID) == "" {
		return ToolResult{}, nil, errors.New("discord: message_id is required")
	}
	return c.execute(ctx, SlugAddMyMessageReaction, in)
}

// AddThreadMemberParams holds input parameters for [BotClient.AddThreadMember] (DISCORDBOT_ADD_THREAD_MEMBER).
type AddThreadMemberParams struct {
	// UserID: The ID of the user to add to the thread.
	UserID string `json:"user_id"`
	// ChannelID: The ID of the thread to add the user to.
	ChannelID string `json:"channel_id"`
}

// AddThreadMember executes DISCORDBOT_ADD_THREAD_MEMBER (Add thread member).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) AddThreadMember(ctx context.Context, in AddThreadMemberParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("discord: user_id is required")
	}
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	return c.execute(ctx, SlugAddThreadMember, in)
}

// BanUserFromGuildParams holds input parameters for [BotClient.BanUserFromGuild] (DISCORDBOT_BAN_USER_FROM_GUILD).
type BanUserFromGuildParams struct {
	// UserID: The ID of the user to ban.
	UserID string `json:"user_id"`
	// GuildID: The ID of the guild to ban the user from.
	GuildID string `json:"guild_id"`
	// DeleteMessageSeconds: Number of seconds (0-604800) of the user's past messages to delete.
	DeleteMessageSeconds *int64 `json:"delete_message_seconds,omitzero"`
}

// BanUserFromGuild executes DISCORDBOT_BAN_USER_FROM_GUILD (Ban user from guild).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) BanUserFromGuild(ctx context.Context, in BanUserFromGuildParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("discord: user_id is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugBanUserFromGuild, in)
}

// BulkBanUsersFromGuildParams holds input parameters for [BotClient.BulkBanUsersFromGuild] (DISCORDBOT_BULK_BAN_USERS_FROM_GUILD).
type BulkBanUsersFromGuildParams struct {
	// GuildID: The ID of the guild to ban users from.
	GuildID string `json:"guild_id"`
	// UserIDs: Array of user IDs to ban (maximum 200).
	UserIDs []string `json:"user_ids"`
	// DeleteMessageSeconds: Number of seconds (0-604800) of messages to delete for banned users.
	DeleteMessageSeconds *int64 `json:"delete_message_seconds,omitzero"`
}

// BulkBanUsersFromGuild executes DISCORDBOT_BULK_BAN_USERS_FROM_GUILD (Bulk ban users from guild).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) BulkBanUsersFromGuild(ctx context.Context, in BulkBanUsersFromGuildParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	if len(in.UserIDs) == 0 {
		return ToolResult{}, nil, errors.New("discord: user_ids is required")
	}
	return c.execute(ctx, SlugBulkBanUsersFromGuild, in)
}

// BulkDeleteMessagesParams holds input parameters for [BotClient.BulkDeleteMessages] (DISCORDBOT_BULK_DELETE_MESSAGES).
type BulkDeleteMessagesParams struct {
	// Messages: List of message IDs to delete (2-100).
	Messages []string `json:"messages"`
	// ChannelID: ID of the channel from which to bulk delete messages.
	ChannelID string `json:"channel_id"`
}

// BulkDeleteMessages executes DISCORDBOT_BULK_DELETE_MESSAGES (Bulk Delete Messages).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) BulkDeleteMessages(ctx context.Context, in BulkDeleteMessagesParams) (ToolResult, *composio.Response, error) {
	if len(in.Messages) == 0 {
		return ToolResult{}, nil, errors.New("discord: messages is required")
	}
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	return c.execute(ctx, SlugBulkDeleteMessages, in)
}

// CreateApplicationCommandParams holds input parameters for [BotClient.CreateApplicationCommand] (DISCORDBOT_CREATE_APPLICATION_COMMAND).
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

// CreateApplicationCommand executes DISCORDBOT_CREATE_APPLICATION_COMMAND (Create global application command).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Discord Bot toolkit documentation. Prefer [BotClient.CreateGuildApplicationCommand].
func (c *BotClient) CreateApplicationCommand(ctx context.Context, in CreateApplicationCommandParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("discord: name is required")
	}
	if strings.TrimSpace(in.ApplicationID) == "" {
		return ToolResult{}, nil, errors.New("discord: application_id is required")
	}
	return c.execute(ctx, SlugCreateApplicationCommand, in)
}

// CreateAutoModerationRuleParams holds input parameters for [BotClient.CreateAutoModerationRule] (DISCORDBOT_CREATE_AUTO_MODERATION_RULE).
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

// CreateAutoModerationRule executes DISCORDBOT_CREATE_AUTO_MODERATION_RULE (Create auto moderation rule).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) CreateAutoModerationRule(ctx context.Context, in CreateAutoModerationRuleParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("discord: name is required")
	}
	if in.Actions == nil {
		return ToolResult{}, nil, errors.New("discord: actions is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugCreateAutoModerationRule, in)
}

// CreateChannelInviteParams holds input parameters for [BotClient.CreateChannelInvite] (DISCORDBOT_CREATE_CHANNEL_INVITE).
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

// CreateChannelInvite executes DISCORDBOT_CREATE_CHANNEL_INVITE (Create channel invite).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) CreateChannelInvite(ctx context.Context, in CreateChannelInviteParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	return c.execute(ctx, SlugCreateChannelInvite, in)
}

// CreateDMParams holds input parameters for [BotClient.CreateDM] (DISCORDBOT_CREATE_DM).
type CreateDMParams struct {
	// Nicks: Custom nicknames for users in a group DM.
	Nicks json.RawMessage `json:"nicks,omitzero"`
	// RecipientID: The User ID (snowflake) for a 1-on-1 DM.
	RecipientID string `json:"recipient_id,omitzero"`
	// AccessTokens: OAuth2 access tokens for users in a group DM (1 to 9 others).
	AccessTokens []string `json:"access_tokens,omitzero"`
}

// CreateDM executes DISCORDBOT_CREATE_DM (Initiate user channel with recipient).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) CreateDM(ctx context.Context, in CreateDMParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugCreateDM, in)
}

// CreateGuildParams holds input parameters for [BotClient.CreateGuild] (DISCORDBOT_CREATE_GUILD).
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

// CreateGuild executes DISCORDBOT_CREATE_GUILD (Create new guild).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Discord Bot toolkit documentation. Prefer [BotClient.GetConnectedGuild].
func (c *BotClient) CreateGuild(ctx context.Context, in CreateGuildParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("discord: name is required")
	}
	return c.execute(ctx, SlugCreateGuild, in)
}

// CreateGuildApplicationCommandParams holds input parameters for [BotClient.CreateGuildApplicationCommand] (DISCORDBOT_CREATE_GUILD_APPLICATION_COMMAND).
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

// CreateGuildApplicationCommand executes DISCORDBOT_CREATE_GUILD_APPLICATION_COMMAND (Create guild application command).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) CreateGuildApplicationCommand(ctx context.Context, in CreateGuildApplicationCommandParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("discord: name is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	if strings.TrimSpace(in.ApplicationID) == "" {
		return ToolResult{}, nil, errors.New("discord: application_id is required")
	}
	return c.execute(ctx, SlugCreateGuildApplicationCommand, in)
}

// CreateGuildChannelParams holds input parameters for [BotClient.CreateGuildChannel] (DISCORDBOT_CREATE_GUILD_CHANNEL).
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

// CreateGuildChannel executes DISCORDBOT_CREATE_GUILD_CHANNEL (Create guild channel).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) CreateGuildChannel(ctx context.Context, in CreateGuildChannelParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("discord: name is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugCreateGuildChannel, in)
}

// CreateGuildEmojiParams holds input parameters for [BotClient.CreateGuildEmoji] (DISCORDBOT_CREATE_GUILD_EMOJI).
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

// CreateGuildEmoji executes DISCORDBOT_CREATE_GUILD_EMOJI (Create guild emoji).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) CreateGuildEmoji(ctx context.Context, in CreateGuildEmojiParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("discord: name is required")
	}
	if strings.TrimSpace(in.Image) == "" {
		return ToolResult{}, nil, errors.New("discord: image is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugCreateGuildEmoji, in)
}

// CreateGuildFromTemplateParams holds input parameters for [BotClient.CreateGuildFromTemplate] (DISCORDBOT_CREATE_GUILD_FROM_TEMPLATE).
type CreateGuildFromTemplateParams struct {
	// Icon: Data URI scheme (e.g., 'data:image/png;base64,...') for the guild's 128x128 icon.
	Icon string `json:"icon,omitzero"`
	// Name: Name for the new guild (2-100 characters).
	Name string `json:"name"`
	// TemplateCode: The unique code of the guild template to use.
	TemplateCode string `json:"template_code"`
}

// CreateGuildFromTemplate executes DISCORDBOT_CREATE_GUILD_FROM_TEMPLATE (Create guild from template).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Discord Bot toolkit documentation. Prefer [BotClient.GetConnectedGuild].
func (c *BotClient) CreateGuildFromTemplate(ctx context.Context, in CreateGuildFromTemplateParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("discord: name is required")
	}
	if strings.TrimSpace(in.TemplateCode) == "" {
		return ToolResult{}, nil, errors.New("discord: template_code is required")
	}
	return c.execute(ctx, SlugCreateGuildFromTemplate, in)
}

// CreateGuildRoleParams holds input parameters for [BotClient.CreateGuildRole] (DISCORDBOT_CREATE_GUILD_ROLE).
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

// CreateGuildRole executes DISCORDBOT_CREATE_GUILD_ROLE (Create role with guild id).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) CreateGuildRole(ctx context.Context, in CreateGuildRoleParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugCreateGuildRole, in)
}

// CreateGuildScheduledEventParams holds input parameters for [BotClient.CreateGuildScheduledEvent] (DISCORDBOT_CREATE_GUILD_SCHEDULED_EVENT).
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

// CreateGuildScheduledEvent executes DISCORDBOT_CREATE_GUILD_SCHEDULED_EVENT (Create guild scheduled event).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) CreateGuildScheduledEvent(ctx context.Context, in CreateGuildScheduledEventParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("discord: name is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	if strings.TrimSpace(in.ScheduledStartTime) == "" {
		return ToolResult{}, nil, errors.New("discord: scheduled_start_time is required")
	}
	return c.execute(ctx, SlugCreateGuildScheduledEvent, in)
}

// CreateGuildStickerParams holds input parameters for [BotClient.CreateGuildSticker] (DISCORDBOT_CREATE_GUILD_STICKER).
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

// CreateGuildSticker executes DISCORDBOT_CREATE_GUILD_STICKER (Create guild sticker).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) CreateGuildSticker(ctx context.Context, in CreateGuildStickerParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.File); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("discord: file is required")
	}
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("discord: name is required")
	}
	if strings.TrimSpace(in.Tags) == "" {
		return ToolResult{}, nil, errors.New("discord: tags is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugCreateGuildSticker, in)
}

// CreateGuildTemplateParams holds input parameters for [BotClient.CreateGuildTemplate] (DISCORDBOT_CREATE_GUILD_TEMPLATE).
type CreateGuildTemplateParams struct {
	// Name: Name for the new guild template (1-100 characters).
	Name string `json:"name"`
	// GuildID: ID of the existing guild from which to create the template.
	GuildID string `json:"guild_id"`
	// Description: Optional description for the guild template (0-120 characters).
	Description string `json:"description,omitzero"`
}

// CreateGuildTemplate executes DISCORDBOT_CREATE_GUILD_TEMPLATE (Create guild template).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) CreateGuildTemplate(ctx context.Context, in CreateGuildTemplateParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("discord: name is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugCreateGuildTemplate, in)
}

// CreateInteractionResponseParams holds input parameters for [BotClient.CreateInteractionResponse] (DISCORDBOT_CREATE_INTERACTION_RESPONSE).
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

// CreateInteractionResponse executes DISCORDBOT_CREATE_INTERACTION_RESPONSE (Post interaction callback).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) CreateInteractionResponse(ctx context.Context, in CreateInteractionResponseParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.InteractionID) == "" {
		return ToolResult{}, nil, errors.New("discord: interaction_id is required")
	}
	if strings.TrimSpace(in.InteractionToken) == "" {
		return ToolResult{}, nil, errors.New("discord: interaction_token is required")
	}
	return c.execute(ctx, SlugCreateInteractionResponse, in)
}

// CreateMessageParams holds input parameters for [BotClient.CreateMessage] (DISCORDBOT_CREATE_MESSAGE).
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

// CreateMessage executes DISCORDBOT_CREATE_MESSAGE (Send Message To Channel).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) CreateMessage(ctx context.Context, in CreateMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	return c.execute(ctx, SlugCreateMessage, in)
}

// CreateStageInstanceParams holds input parameters for [BotClient.CreateStageInstance] (DISCORDBOT_CREATE_STAGE_INSTANCE).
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

// CreateStageInstance executes DISCORDBOT_CREATE_STAGE_INSTANCE (Create stage instance).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) CreateStageInstance(ctx context.Context, in CreateStageInstanceParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Topic) == "" {
		return ToolResult{}, nil, errors.New("discord: topic is required")
	}
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	return c.execute(ctx, SlugCreateStageInstance, in)
}

// CreateThreadParams holds input parameters for [BotClient.CreateThread] (DISCORDBOT_CREATE_THREAD).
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

// CreateThread executes DISCORDBOT_CREATE_THREAD (Create new thread in channel).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) CreateThread(ctx context.Context, in CreateThreadParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("discord: name is required")
	}
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	return c.execute(ctx, SlugCreateThread, in)
}

// CreateThreadFromMessageParams holds input parameters for [BotClient.CreateThreadFromMessage] (DISCORDBOT_CREATE_THREAD_FROM_MESSAGE).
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

// CreateThreadFromMessage executes DISCORDBOT_CREATE_THREAD_FROM_MESSAGE (Create thread from message).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) CreateThreadFromMessage(ctx context.Context, in CreateThreadFromMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("discord: name is required")
	}
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	if strings.TrimSpace(in.MessageID) == "" {
		return ToolResult{}, nil, errors.New("discord: message_id is required")
	}
	return c.execute(ctx, SlugCreateThreadFromMessage, in)
}

// CreateWebhookParams holds input parameters for [BotClient.CreateWebhook] (DISCORDBOT_CREATE_WEBHOOK).
type CreateWebhookParams struct {
	// Name: Name for the webhook (1-80 characters).
	Name string `json:"name"`
	// Avatar: Base64-encoded image data URI for the webhook avatar (e.g.
	Avatar string `json:"avatar,omitzero"`
	// ChannelID: The ID of the channel to create the webhook in.
	ChannelID string `json:"channel_id"`
}

// CreateWebhook executes DISCORDBOT_CREATE_WEBHOOK (Create channel webhook).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) CreateWebhook(ctx context.Context, in CreateWebhookParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("discord: name is required")
	}
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	return c.execute(ctx, SlugCreateWebhook, in)
}

// CrosspostMessageParams holds input parameters for [BotClient.CrosspostMessage] (DISCORDBOT_CROSSPOST_MESSAGE).
type CrosspostMessageParams struct {
	// ChannelID: ID of the announcement channel containing the message to crosspost.
	ChannelID string `json:"channel_id"`
	// MessageID: ID of the message to crosspost to all following channels.
	MessageID string `json:"message_id"`
}

// CrosspostMessage executes DISCORDBOT_CROSSPOST_MESSAGE (Crosspost Message).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) CrosspostMessage(ctx context.Context, in CrosspostMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	if strings.TrimSpace(in.MessageID) == "" {
		return ToolResult{}, nil, errors.New("discord: message_id is required")
	}
	return c.execute(ctx, SlugCrosspostMessage, in)
}

// DeleteAllMessageReactionsParams holds input parameters for [BotClient.DeleteAllMessageReactions] (DISCORDBOT_DELETE_ALL_MESSAGE_REACTIONS).
type DeleteAllMessageReactionsParams struct {
	// ChannelID: ID of the channel containing the message.
	ChannelID string `json:"channel_id"`
	// MessageID: ID of the message to remove all reactions from.
	MessageID string `json:"message_id"`
}

// DeleteAllMessageReactions executes DISCORDBOT_DELETE_ALL_MESSAGE_REACTIONS (Delete All Reactions).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) DeleteAllMessageReactions(ctx context.Context, in DeleteAllMessageReactionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	if strings.TrimSpace(in.MessageID) == "" {
		return ToolResult{}, nil, errors.New("discord: message_id is required")
	}
	return c.execute(ctx, SlugDeleteAllMessageReactions, in)
}

// DeleteAllMessageReactionsByEmojiParams holds input parameters for [BotClient.DeleteAllMessageReactionsByEmoji] (DISCORDBOT_DELETE_ALL_MESSAGE_REACTIONS_BY_EMOJI).
type DeleteAllMessageReactionsByEmojiParams struct {
	// Emoji: Emoji to remove all reactions for.
	Emoji string `json:"emoji"`
	// ChannelID: ID of the channel containing the message.
	ChannelID string `json:"channel_id"`
	// MessageID: ID of the message to remove reactions from.
	MessageID string `json:"message_id"`
}

// DeleteAllMessageReactionsByEmoji executes DISCORDBOT_DELETE_ALL_MESSAGE_REACTIONS_BY_EMOJI (Delete All Reactions By Emoji).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) DeleteAllMessageReactionsByEmoji(ctx context.Context, in DeleteAllMessageReactionsByEmojiParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Emoji) == "" {
		return ToolResult{}, nil, errors.New("discord: emoji is required")
	}
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	if strings.TrimSpace(in.MessageID) == "" {
		return ToolResult{}, nil, errors.New("discord: message_id is required")
	}
	return c.execute(ctx, SlugDeleteAllMessageReactionsByEmoji, in)
}

// DeleteApplicationCommandParams holds input parameters for [BotClient.DeleteApplicationCommand] (DISCORDBOT_DELETE_APPLICATION_COMMAND).
type DeleteApplicationCommandParams struct {
	// CommandID: The unique identifier (snowflake ID) of the command to permanently delete.
	CommandID string `json:"command_id"`
	// ApplicationID: The unique identifier (snowflake ID) of the Discord application that owns the command.
	ApplicationID string `json:"application_id"`
}

// DeleteApplicationCommand executes DISCORDBOT_DELETE_APPLICATION_COMMAND (Delete global application command).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
//
// Deprecated: Marked deprecated in the Composio Discord Bot toolkit documentation. Prefer [BotClient.DeleteGuildApplicationCommand].
func (c *BotClient) DeleteApplicationCommand(ctx context.Context, in DeleteApplicationCommandParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CommandID) == "" {
		return ToolResult{}, nil, errors.New("discord: command_id is required")
	}
	if strings.TrimSpace(in.ApplicationID) == "" {
		return ToolResult{}, nil, errors.New("discord: application_id is required")
	}
	return c.execute(ctx, SlugDeleteApplicationCommand, in)
}

// DeleteAutoModerationRuleParams holds input parameters for [BotClient.DeleteAutoModerationRule] (DISCORDBOT_DELETE_AUTO_MODERATION_RULE).
type DeleteAutoModerationRuleParams struct {
	// RuleID: The unique identifier (snowflake ID) of the auto moderation rule to delete.
	RuleID string `json:"rule_id"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild containing the rule.
	GuildID string `json:"guild_id"`
}

// DeleteAutoModerationRule executes DISCORDBOT_DELETE_AUTO_MODERATION_RULE (Delete auto moderation rule).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) DeleteAutoModerationRule(ctx context.Context, in DeleteAutoModerationRuleParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.RuleID) == "" {
		return ToolResult{}, nil, errors.New("discord: rule_id is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugDeleteAutoModerationRule, in)
}

// DeleteChannelParams holds input parameters for [BotClient.DeleteChannel] (DISCORDBOT_DELETE_CHANNEL).
type DeleteChannelParams struct {
	// ChannelID: The unique identifier of the Discord channel to be deleted.
	ChannelID string `json:"channel_id"`
}

// DeleteChannel executes DISCORDBOT_DELETE_CHANNEL (Delete channel by id).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) DeleteChannel(ctx context.Context, in DeleteChannelParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	return c.execute(ctx, SlugDeleteChannel, in)
}

// DeleteChannelPermissionOverwriteParams holds input parameters for [BotClient.DeleteChannelPermissionOverwrite] (DISCORDBOT_DELETE_CHANNEL_PERMISSION_OVERWRITE).
type DeleteChannelPermissionOverwriteParams struct {
	// ChannelID: ID of the Discord guild channel from which the permission overwrite will be removed.
	ChannelID string `json:"channel_id"`
	// OverwriteID: ID of the user or role whose permission overwrite will be deleted from the channel.
	OverwriteID string `json:"overwrite_id"`
}

// DeleteChannelPermissionOverwrite executes DISCORDBOT_DELETE_CHANNEL_PERMISSION_OVERWRITE (Delete channel permission override).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) DeleteChannelPermissionOverwrite(ctx context.Context, in DeleteChannelPermissionOverwriteParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	if strings.TrimSpace(in.OverwriteID) == "" {
		return ToolResult{}, nil, errors.New("discord: overwrite_id is required")
	}
	return c.execute(ctx, SlugDeleteChannelPermissionOverwrite, in)
}

// DeleteGroupDMUserParams holds input parameters for [BotClient.DeleteGroupDMUser] (DISCORDBOT_DELETE_GROUP_DM_USER).
type DeleteGroupDMUserParams struct {
	// UserID: The unique identifier of the user to be removed from the group DM channel.
	UserID string `json:"user_id"`
	// ChannelID: The unique identifier of the group DM channel from which the user will be removed.
	ChannelID string `json:"channel_id"`
}

// DeleteGroupDMUser executes DISCORDBOT_DELETE_GROUP_DM_USER (Remove user from group DM).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
//
// Deprecated: Marked deprecated in the Composio Discord Bot toolkit documentation. Prefer the non-deprecated replacement action.
func (c *BotClient) DeleteGroupDMUser(ctx context.Context, in DeleteGroupDMUserParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("discord: user_id is required")
	}
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	return c.execute(ctx, SlugDeleteGroupDMUser, in)
}

// DeleteGuildParams holds input parameters for [BotClient.DeleteGuild] (DISCORDBOT_DELETE_GUILD).
type DeleteGuildParams struct {
	// GuildID: The unique identifier of the Discord guild (server) to be deleted.
	GuildID string `json:"guild_id"`
}

// DeleteGuild executes DISCORDBOT_DELETE_GUILD (Delete guild by id).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) DeleteGuild(ctx context.Context, in DeleteGuildParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugDeleteGuild, in)
}

// DeleteGuildApplicationCommandParams holds input parameters for [BotClient.DeleteGuildApplicationCommand] (DISCORDBOT_DELETE_GUILD_APPLICATION_COMMAND).
type DeleteGuildApplicationCommandParams struct {
	// GuildID: The unique identifier (snowflake ID) of the guild.
	GuildID string `json:"guild_id"`
	// CommandID: The unique identifier (snowflake ID) of the command to permanently delete.
	CommandID string `json:"command_id"`
	// ApplicationID: The unique identifier (snowflake ID) of the Discord application.
	ApplicationID string `json:"application_id"`
}

// DeleteGuildApplicationCommand executes DISCORDBOT_DELETE_GUILD_APPLICATION_COMMAND (Delete guild application command).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) DeleteGuildApplicationCommand(ctx context.Context, in DeleteGuildApplicationCommandParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	if strings.TrimSpace(in.CommandID) == "" {
		return ToolResult{}, nil, errors.New("discord: command_id is required")
	}
	if strings.TrimSpace(in.ApplicationID) == "" {
		return ToolResult{}, nil, errors.New("discord: application_id is required")
	}
	return c.execute(ctx, SlugDeleteGuildApplicationCommand, in)
}

// DeleteGuildEmojiParams holds input parameters for [BotClient.DeleteGuildEmoji] (DISCORDBOT_DELETE_GUILD_EMOJI).
type DeleteGuildEmojiParams struct {
	// EmojiID: The unique identifier of the custom emoji to be deleted from the guild.
	EmojiID string `json:"emoji_id"`
	// GuildID: The unique identifier of the Discord guild (server) from which the emoji will be deleted.
	GuildID string `json:"guild_id"`
}

// DeleteGuildEmoji executes DISCORDBOT_DELETE_GUILD_EMOJI (Delete guild emoji by id).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) DeleteGuildEmoji(ctx context.Context, in DeleteGuildEmojiParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.EmojiID) == "" {
		return ToolResult{}, nil, errors.New("discord: emoji_id is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugDeleteGuildEmoji, in)
}

// DeleteGuildIntegrationParams holds input parameters for [BotClient.DeleteGuildIntegration] (DISCORDBOT_DELETE_GUILD_INTEGRATION).
type DeleteGuildIntegrationParams struct {
	// GuildID: The unique identifier of the Discord guild from which the integration will be deleted.
	GuildID string `json:"guild_id"`
	// IntegrationID: The unique identifier of the integration to be deleted from the guild.
	IntegrationID string `json:"integration_id"`
}

// DeleteGuildIntegration executes DISCORDBOT_DELETE_GUILD_INTEGRATION (Delete guild integration).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) DeleteGuildIntegration(ctx context.Context, in DeleteGuildIntegrationParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	if strings.TrimSpace(in.IntegrationID) == "" {
		return ToolResult{}, nil, errors.New("discord: integration_id is required")
	}
	return c.execute(ctx, SlugDeleteGuildIntegration, in)
}

// DeleteGuildMemberParams holds input parameters for [BotClient.DeleteGuildMember] (DISCORDBOT_DELETE_GUILD_MEMBER).
type DeleteGuildMemberParams struct {
	// UserID: The unique identifier (snowflake ID) of the user to be removed from the guild.
	UserID string `json:"user_id"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild from which the member will be removed.
	GuildID string `json:"guild_id"`
}

// DeleteGuildMember executes DISCORDBOT_DELETE_GUILD_MEMBER (Delete guild member by id).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) DeleteGuildMember(ctx context.Context, in DeleteGuildMemberParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("discord: user_id is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugDeleteGuildMember, in)
}

// DeleteGuildMemberRoleParams holds input parameters for [BotClient.DeleteGuildMemberRole] (DISCORDBOT_DELETE_GUILD_MEMBER_ROLE).
type DeleteGuildMemberRoleParams struct {
	// RoleID: The unique identifier (snowflake ID) of the role to be removed from the guild member.
	RoleID string `json:"role_id"`
	// UserID: The unique identifier (snowflake ID) of the user whose role is to be removed.
	UserID string `json:"user_id"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild from which the member's role will be removed.
	GuildID string `json:"guild_id"`
}

// DeleteGuildMemberRole executes DISCORDBOT_DELETE_GUILD_MEMBER_ROLE (Delete guild member role).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) DeleteGuildMemberRole(ctx context.Context, in DeleteGuildMemberRoleParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.RoleID) == "" {
		return ToolResult{}, nil, errors.New("discord: role_id is required")
	}
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("discord: user_id is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugDeleteGuildMemberRole, in)
}

// DeleteGuildRoleParams holds input parameters for [BotClient.DeleteGuildRole] (DISCORDBOT_DELETE_GUILD_ROLE).
type DeleteGuildRoleParams struct {
	// RoleID: The unique identifier (snowflake ID) of the role to be deleted.
	RoleID string `json:"role_id"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild from which the role will be deleted.
	GuildID string `json:"guild_id"`
}

// DeleteGuildRole executes DISCORDBOT_DELETE_GUILD_ROLE (Delete role from guild).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) DeleteGuildRole(ctx context.Context, in DeleteGuildRoleParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.RoleID) == "" {
		return ToolResult{}, nil, errors.New("discord: role_id is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugDeleteGuildRole, in)
}

// DeleteGuildScheduledEventParams holds input parameters for [BotClient.DeleteGuildScheduledEvent] (DISCORDBOT_DELETE_GUILD_SCHEDULED_EVENT).
type DeleteGuildScheduledEventParams struct {
	// EventID: The unique identifier (snowflake ID) of the scheduled event to delete.
	EventID string `json:"event_id"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild containing the event.
	GuildID string `json:"guild_id"`
}

// DeleteGuildScheduledEvent executes DISCORDBOT_DELETE_GUILD_SCHEDULED_EVENT (Delete guild scheduled event).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) DeleteGuildScheduledEvent(ctx context.Context, in DeleteGuildScheduledEventParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.EventID) == "" {
		return ToolResult{}, nil, errors.New("discord: event_id is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugDeleteGuildScheduledEvent, in)
}

// DeleteGuildStickerParams holds input parameters for [BotClient.DeleteGuildSticker] (DISCORDBOT_DELETE_GUILD_STICKER).
type DeleteGuildStickerParams struct {
	// GuildID: The unique identifier of the Discord guild from which the sticker will be deleted.
	GuildID string `json:"guild_id"`
	// StickerID: The unique identifier of the sticker to be deleted.
	StickerID string `json:"sticker_id"`
}

// DeleteGuildSticker executes DISCORDBOT_DELETE_GUILD_STICKER (Delete guild sticker).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) DeleteGuildSticker(ctx context.Context, in DeleteGuildStickerParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	if strings.TrimSpace(in.StickerID) == "" {
		return ToolResult{}, nil, errors.New("discord: sticker_id is required")
	}
	return c.execute(ctx, SlugDeleteGuildSticker, in)
}

// DeleteGuildTemplateParams holds input parameters for [BotClient.DeleteGuildTemplate] (DISCORDBOT_DELETE_GUILD_TEMPLATE).
type DeleteGuildTemplateParams struct {
	// GuildID: The ID of the guild from which the template will be deleted.
	GuildID string `json:"guild_id"`
	// TemplateCode: The unique code of the guild template to be deleted.
	TemplateCode string `json:"template_code"`
}

// DeleteGuildTemplate executes DISCORDBOT_DELETE_GUILD_TEMPLATE (Delete guild template by code).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) DeleteGuildTemplate(ctx context.Context, in DeleteGuildTemplateParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	if strings.TrimSpace(in.TemplateCode) == "" {
		return ToolResult{}, nil, errors.New("discord: template_code is required")
	}
	return c.execute(ctx, SlugDeleteGuildTemplate, in)
}

// DeleteMessageParams holds input parameters for [BotClient.DeleteMessage] (DISCORDBOT_DELETE_MESSAGE).
type DeleteMessageParams struct {
	// ChannelID: ID of the channel containing the message to delete.
	ChannelID string `json:"channel_id"`
	// MessageID: ID of the message to delete.
	MessageID string `json:"message_id"`
}

// DeleteMessage executes DISCORDBOT_DELETE_MESSAGE (Delete Message).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) DeleteMessage(ctx context.Context, in DeleteMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	if strings.TrimSpace(in.MessageID) == "" {
		return ToolResult{}, nil, errors.New("discord: message_id is required")
	}
	return c.execute(ctx, SlugDeleteMessage, in)
}

// DeleteMyMessageReactionParams holds input parameters for [BotClient.DeleteMyMessageReaction] (DISCORDBOT_DELETE_MY_MESSAGE_REACTION).
type DeleteMyMessageReactionParams struct {
	// Emoji: Emoji to remove. For Unicode emojis use the character directly (e.g., '👍'). For custom emojis use 'name:id' format (e.g.,...
	Emoji string `json:"emoji"`
	// ChannelID: ID of the channel containing the message.
	ChannelID string `json:"channel_id"`
	// MessageID: ID of the message to remove the reaction from.
	MessageID string `json:"message_id"`
}

// DeleteMyMessageReaction executes DISCORDBOT_DELETE_MY_MESSAGE_REACTION (Remove My Reaction).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) DeleteMyMessageReaction(ctx context.Context, in DeleteMyMessageReactionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Emoji) == "" {
		return ToolResult{}, nil, errors.New("discord: emoji is required")
	}
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	if strings.TrimSpace(in.MessageID) == "" {
		return ToolResult{}, nil, errors.New("discord: message_id is required")
	}
	return c.execute(ctx, SlugDeleteMyMessageReaction, in)
}

// DeleteOriginalWebhookMessageParams holds input parameters for [BotClient.DeleteOriginalWebhookMessage] (DISCORDBOT_DELETE_ORIGINAL_WEBHOOK_MESSAGE).
type DeleteOriginalWebhookMessageParams struct {
	// ThreadID: ID of the thread where the original message is located, if applicable.
	ThreadID string `json:"thread_id,omitzero"`
	// WebhookID: The webhook or application ID.
	WebhookID string `json:"webhook_id"`
	// WebhookToken: The webhook or interaction token.
	WebhookToken string `json:"webhook_token"`
}

// DeleteOriginalWebhookMessage executes DISCORDBOT_DELETE_ORIGINAL_WEBHOOK_MESSAGE (Delete original webhook message).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) DeleteOriginalWebhookMessage(ctx context.Context, in DeleteOriginalWebhookMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.WebhookID) == "" {
		return ToolResult{}, nil, errors.New("discord: webhook_id is required")
	}
	if strings.TrimSpace(in.WebhookToken) == "" {
		return ToolResult{}, nil, errors.New("discord: webhook_token is required")
	}
	return c.execute(ctx, SlugDeleteOriginalWebhookMessage, in)
}

// DeleteStageInstanceParams holds input parameters for [BotClient.DeleteStageInstance] (DISCORDBOT_DELETE_STAGE_INSTANCE).
type DeleteStageInstanceParams struct {
	// ChannelID: The unique identifier (snowflake ID) of the stage channel whose Stage instance is to be deleted.
	ChannelID string `json:"channel_id"`
}

// DeleteStageInstance executes DISCORDBOT_DELETE_STAGE_INSTANCE (Delete stage instance).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) DeleteStageInstance(ctx context.Context, in DeleteStageInstanceParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	return c.execute(ctx, SlugDeleteStageInstance, in)
}

// DeleteThreadMemberParams holds input parameters for [BotClient.DeleteThreadMember] (DISCORDBOT_DELETE_THREAD_MEMBER).
type DeleteThreadMemberParams struct {
	// UserID: The ID of the user to remove from the thread.
	UserID string `json:"user_id"`
	// ChannelID: The ID of the thread from which the user will be removed.
	ChannelID string `json:"channel_id"`
}

// DeleteThreadMember executes DISCORDBOT_DELETE_THREAD_MEMBER (Remove thread member).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) DeleteThreadMember(ctx context.Context, in DeleteThreadMemberParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("discord: user_id is required")
	}
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	return c.execute(ctx, SlugDeleteThreadMember, in)
}

// DeleteUserMessageReactionParams holds input parameters for [BotClient.DeleteUserMessageReaction] (DISCORDBOT_DELETE_USER_MESSAGE_REACTION).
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

// DeleteUserMessageReaction executes DISCORDBOT_DELETE_USER_MESSAGE_REACTION (Remove User Reaction).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) DeleteUserMessageReaction(ctx context.Context, in DeleteUserMessageReactionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Emoji) == "" {
		return ToolResult{}, nil, errors.New("discord: emoji is required")
	}
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("discord: user_id is required")
	}
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	if strings.TrimSpace(in.MessageID) == "" {
		return ToolResult{}, nil, errors.New("discord: message_id is required")
	}
	return c.execute(ctx, SlugDeleteUserMessageReaction, in)
}

// DeleteWebhookParams holds input parameters for [BotClient.DeleteWebhook] (DISCORDBOT_DELETE_WEBHOOK).
type DeleteWebhookParams struct {
	// WebhookID: The unique identifier of the webhook to delete.
	WebhookID string `json:"webhook_id"`
}

// DeleteWebhook executes DISCORDBOT_DELETE_WEBHOOK (Delete webhook by id).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) DeleteWebhook(ctx context.Context, in DeleteWebhookParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.WebhookID) == "" {
		return ToolResult{}, nil, errors.New("discord: webhook_id is required")
	}
	return c.execute(ctx, SlugDeleteWebhook, in)
}

// DeleteWebhookByTokenParams holds input parameters for [BotClient.DeleteWebhookByToken] (DISCORDBOT_DELETE_WEBHOOK_BY_TOKEN).
type DeleteWebhookByTokenParams struct {
	// WebhookID: The unique identifier of the webhook to delete.
	WebhookID string `json:"webhook_id"`
	// WebhookToken: The secret token of the webhook.
	WebhookToken string `json:"webhook_token"`
}

// DeleteWebhookByToken executes DISCORDBOT_DELETE_WEBHOOK_BY_TOKEN (Delete webhook by token).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) DeleteWebhookByToken(ctx context.Context, in DeleteWebhookByTokenParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.WebhookID) == "" {
		return ToolResult{}, nil, errors.New("discord: webhook_id is required")
	}
	if strings.TrimSpace(in.WebhookToken) == "" {
		return ToolResult{}, nil, errors.New("discord: webhook_token is required")
	}
	return c.execute(ctx, SlugDeleteWebhookByToken, in)
}

// DeleteWebhookMessageParams holds input parameters for [BotClient.DeleteWebhookMessage] (DISCORDBOT_DELETE_WEBHOOK_MESSAGE).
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

// DeleteWebhookMessage executes DISCORDBOT_DELETE_WEBHOOK_MESSAGE (Delete webhook message).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) DeleteWebhookMessage(ctx context.Context, in DeleteWebhookMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.MessageID) == "" {
		return ToolResult{}, nil, errors.New("discord: message_id is required")
	}
	if strings.TrimSpace(in.WebhookID) == "" {
		return ToolResult{}, nil, errors.New("discord: webhook_id is required")
	}
	if strings.TrimSpace(in.WebhookToken) == "" {
		return ToolResult{}, nil, errors.New("discord: webhook_token is required")
	}
	return c.execute(ctx, SlugDeleteWebhookMessage, in)
}

// ExecuteGitHubCompatibleWebhookParams holds input parameters for [BotClient.ExecuteGitHubCompatibleWebhook] (DISCORDBOT_EXECUTE_GITHUB_COMPATIBLE_WEBHOOK).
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

// ExecuteGitHubCompatibleWebhook executes DISCORDBOT_EXECUTE_GITHUB_COMPATIBLE_WEBHOOK (Execute GitHub-compatible webhook).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) ExecuteGitHubCompatibleWebhook(ctx context.Context, in ExecuteGitHubCompatibleWebhookParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.WebhookID) == "" {
		return ToolResult{}, nil, errors.New("discord: webhook_id is required")
	}
	if strings.TrimSpace(in.WebhookToken) == "" {
		return ToolResult{}, nil, errors.New("discord: webhook_token is required")
	}
	return c.execute(ctx, SlugExecuteGitHubCompatibleWebhook, in)
}

// ExecuteSlackCompatibleWebhookParams holds input parameters for [BotClient.ExecuteSlackCompatibleWebhook] (DISCORDBOT_EXECUTE_SLACK_COMPATIBLE_WEBHOOK).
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

// ExecuteSlackCompatibleWebhook executes DISCORDBOT_EXECUTE_SLACK_COMPATIBLE_WEBHOOK (Execute Slack-compatible webhook).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) ExecuteSlackCompatibleWebhook(ctx context.Context, in ExecuteSlackCompatibleWebhookParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.WebhookID) == "" {
		return ToolResult{}, nil, errors.New("discord: webhook_id is required")
	}
	if strings.TrimSpace(in.WebhookToken) == "" {
		return ToolResult{}, nil, errors.New("discord: webhook_token is required")
	}
	return c.execute(ctx, SlugExecuteSlackCompatibleWebhook, in)
}

// ExecuteWebhookParams holds input parameters for [BotClient.ExecuteWebhook] (DISCORDBOT_EXECUTE_WEBHOOK).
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

// ExecuteWebhook executes DISCORDBOT_EXECUTE_WEBHOOK (Execute webhook).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) ExecuteWebhook(ctx context.Context, in ExecuteWebhookParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.WebhookID) == "" {
		return ToolResult{}, nil, errors.New("discord: webhook_id is required")
	}
	if strings.TrimSpace(in.WebhookToken) == "" {
		return ToolResult{}, nil, errors.New("discord: webhook_token is required")
	}
	return c.execute(ctx, SlugExecuteWebhook, in)
}

// FollowChannelParams holds input parameters for [BotClient.FollowChannel] (DISCORDBOT_FOLLOW_CHANNEL).
type FollowChannelParams struct {
	// ChannelID: The ID of the Announcement Channel (type 5) to follow.
	ChannelID string `json:"channel_id"`
	// WebhookChannelID: The ID of the target channel where messages from the followed Announcement Channel will be posted.
	WebhookChannelID string `json:"webhook_channel_id"`
}

// FollowChannel executes DISCORDBOT_FOLLOW_CHANNEL (Add follower to channel via webhook).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) FollowChannel(ctx context.Context, in FollowChannelParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	if strings.TrimSpace(in.WebhookChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: webhook_channel_id is required")
	}
	return c.execute(ctx, SlugFollowChannel, in)
}

// GetActiveGuildThreadsParams holds input parameters for [BotClient.GetActiveGuildThreads] (DISCORDBOT_GET_ACTIVE_GUILD_THREADS).
type GetActiveGuildThreadsParams struct {
	// GuildID: The ID of the guild to retrieve active threads from.
	GuildID string `json:"guild_id"`
}

// GetActiveGuildThreads executes DISCORDBOT_GET_ACTIVE_GUILD_THREADS (List active threads in guild).
func (c *BotClient) GetActiveGuildThreads(ctx context.Context, in GetActiveGuildThreadsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugGetActiveGuildThreads, in)
}

// GetApplicationParams holds input parameters for [BotClient.GetApplication] (DISCORDBOT_GET_APPLICATION).
type GetApplicationParams struct {
	// ApplicationID: The unique identifier (snowflake ID) of the Discord application to retrieve.
	ApplicationID string `json:"application_id"`
}

// GetApplication executes DISCORDBOT_GET_APPLICATION (Get application details).
func (c *BotClient) GetApplication(ctx context.Context, in GetApplicationParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ApplicationID) == "" {
		return ToolResult{}, nil, errors.New("discord: application_id is required")
	}
	return c.execute(ctx, SlugGetApplication, in)
}

// GetApplicationCommandParams holds input parameters for [BotClient.GetApplicationCommand] (DISCORDBOT_GET_APPLICATION_COMMAND).
type GetApplicationCommandParams struct {
	// CommandID: The unique identifier (snowflake ID) of the command to retrieve.
	CommandID string `json:"command_id"`
	// ApplicationID: The unique identifier (snowflake ID) of the Discord application.
	ApplicationID string `json:"application_id"`
}

// GetApplicationCommand executes DISCORDBOT_GET_APPLICATION_COMMAND (Get global application command).
func (c *BotClient) GetApplicationCommand(ctx context.Context, in GetApplicationCommandParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CommandID) == "" {
		return ToolResult{}, nil, errors.New("discord: command_id is required")
	}
	if strings.TrimSpace(in.ApplicationID) == "" {
		return ToolResult{}, nil, errors.New("discord: application_id is required")
	}
	return c.execute(ctx, SlugGetApplicationCommand, in)
}

// GetApplicationRoleConnectionsMetadataParams holds input parameters for [BotClient.GetApplicationRoleConnectionsMetadata] (DISCORDBOT_GET_APPLICATION_ROLE_CONNECTIONS_METADATA).
type GetApplicationRoleConnectionsMetadataParams struct {
	// ApplicationID: The unique identifier (snowflake ID) of the Discord application.
	ApplicationID string `json:"application_id"`
}

// GetApplicationRoleConnectionsMetadata executes DISCORDBOT_GET_APPLICATION_ROLE_CONNECTIONS_METADATA (Get application role connections metadata).
func (c *BotClient) GetApplicationRoleConnectionsMetadata(ctx context.Context, in GetApplicationRoleConnectionsMetadataParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ApplicationID) == "" {
		return ToolResult{}, nil, errors.New("discord: application_id is required")
	}
	return c.execute(ctx, SlugGetApplicationRoleConnectionsMetadata, in)
}

// GetApplicationUserRoleConnectionParams holds input parameters for [BotClient.GetApplicationUserRoleConnection] (DISCORDBOT_GET_APPLICATION_USER_ROLE_CONNECTION).
type GetApplicationUserRoleConnectionParams struct {
	// ApplicationID: The unique ID of the Discord application for which the user's role connection information is being requested.
	ApplicationID string `json:"application_id"`
}

// GetApplicationUserRoleConnection executes DISCORDBOT_GET_APPLICATION_USER_ROLE_CONNECTION (Get user role connection).
func (c *BotClient) GetApplicationUserRoleConnection(ctx context.Context, in GetApplicationUserRoleConnectionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ApplicationID) == "" {
		return ToolResult{}, nil, errors.New("discord: application_id is required")
	}
	return c.execute(ctx, SlugGetApplicationUserRoleConnection, in)
}

// GetAutoModerationRuleParams holds input parameters for [BotClient.GetAutoModerationRule] (DISCORDBOT_GET_AUTO_MODERATION_RULE).
type GetAutoModerationRuleParams struct {
	// RuleID: The unique identifier (snowflake ID) of the auto moderation rule to retrieve.
	RuleID string `json:"rule_id"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild.
	GuildID string `json:"guild_id"`
}

// GetAutoModerationRule executes DISCORDBOT_GET_AUTO_MODERATION_RULE (Get auto moderation rule).
func (c *BotClient) GetAutoModerationRule(ctx context.Context, in GetAutoModerationRuleParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.RuleID) == "" {
		return ToolResult{}, nil, errors.New("discord: rule_id is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugGetAutoModerationRule, in)
}

// GetBotGatewayParams holds input parameters for [BotClient.GetBotGateway] (DISCORDBOT_GET_BOT_GATEWAY).
type GetBotGatewayParams struct {
}

// GetBotGateway executes DISCORDBOT_GET_BOT_GATEWAY (Get bot gateway).
func (c *BotClient) GetBotGateway(ctx context.Context, in GetBotGatewayParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetBotGateway, in)
}

// GetChannelParams holds input parameters for [BotClient.GetChannel] (DISCORDBOT_GET_CHANNEL).
type GetChannelParams struct {
	// ChannelID: The ID of the Discord channel to retrieve.
	ChannelID string `json:"channel_id"`
}

// GetChannel executes DISCORDBOT_GET_CHANNEL (Retrieve channel details).
func (c *BotClient) GetChannel(ctx context.Context, in GetChannelParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	return c.execute(ctx, SlugGetChannel, in)
}

// GetConnectedGuildParams holds input parameters for [BotClient.GetConnectedGuild] (DISCORDBOT_GET_CONNECTED_GUILD).
type GetConnectedGuildParams struct {
}

// GetConnectedGuild executes DISCORDBOT_GET_CONNECTED_GUILD (Get connected guild).
func (c *BotClient) GetConnectedGuild(ctx context.Context, in GetConnectedGuildParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetConnectedGuild, in)
}

// GetGatewayParams holds input parameters for [BotClient.GetGateway] (DISCORDBOT_GET_GATEWAY).
type GetGatewayParams struct {
}

// GetGateway executes DISCORDBOT_GET_GATEWAY (Get gateway URL).
func (c *BotClient) GetGateway(ctx context.Context, in GetGatewayParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetGateway, in)
}

// GetGuildParams holds input parameters for [BotClient.GetGuild] (DISCORDBOT_GET_GUILD).
type GetGuildParams struct {
	// GuildID: The unique identifier (snowflake ID) of the Discord guild (server) to retrieve.
	GuildID string `json:"guild_id"`
	// WithCounts: When true, includes approximate member and presence counts for the guild.
	WithCounts *bool `json:"with_counts,omitzero"`
}

// GetGuild executes DISCORDBOT_GET_GUILD (Retrieve guild details).
func (c *BotClient) GetGuild(ctx context.Context, in GetGuildParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugGetGuild, in)
}

// GetGuildApplicationCommandParams holds input parameters for [BotClient.GetGuildApplicationCommand] (DISCORDBOT_GET_GUILD_APPLICATION_COMMAND).
type GetGuildApplicationCommandParams struct {
	// GuildID: The unique identifier (snowflake ID) of the Discord guild.
	GuildID string `json:"guild_id"`
	// CommandID: The unique identifier (snowflake ID) of the command to retrieve.
	CommandID string `json:"command_id"`
	// ApplicationID: The unique identifier (snowflake ID) of the Discord application.
	ApplicationID string `json:"application_id"`
}

// GetGuildApplicationCommand executes DISCORDBOT_GET_GUILD_APPLICATION_COMMAND (Get guild application command).
func (c *BotClient) GetGuildApplicationCommand(ctx context.Context, in GetGuildApplicationCommandParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	if strings.TrimSpace(in.CommandID) == "" {
		return ToolResult{}, nil, errors.New("discord: command_id is required")
	}
	if strings.TrimSpace(in.ApplicationID) == "" {
		return ToolResult{}, nil, errors.New("discord: application_id is required")
	}
	return c.execute(ctx, SlugGetGuildApplicationCommand, in)
}

// GetGuildApplicationCommandPermissionsParams holds input parameters for [BotClient.GetGuildApplicationCommandPermissions] (DISCORDBOT_GET_GUILD_APPLICATION_COMMAND_PERMISSIONS).
type GetGuildApplicationCommandPermissionsParams struct {
	// GuildID: The unique identifier (snowflake ID) of the guild.
	GuildID string `json:"guild_id"`
	// CommandID: The unique identifier (snowflake ID) of the command.
	CommandID string `json:"command_id"`
	// ApplicationID: The unique identifier (snowflake ID) of the Discord application.
	ApplicationID string `json:"application_id"`
}

// GetGuildApplicationCommandPermissions executes DISCORDBOT_GET_GUILD_APPLICATION_COMMAND_PERMISSIONS (Get guild command permissions).
func (c *BotClient) GetGuildApplicationCommandPermissions(ctx context.Context, in GetGuildApplicationCommandPermissionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	if strings.TrimSpace(in.CommandID) == "" {
		return ToolResult{}, nil, errors.New("discord: command_id is required")
	}
	if strings.TrimSpace(in.ApplicationID) == "" {
		return ToolResult{}, nil, errors.New("discord: application_id is required")
	}
	return c.execute(ctx, SlugGetGuildApplicationCommandPermissions, in)
}

// GetGuildBanParams holds input parameters for [BotClient.GetGuildBan] (DISCORDBOT_GET_GUILD_BAN).
type GetGuildBanParams struct {
	// UserID: The ID of the user to retrieve ban details for.
	UserID string `json:"user_id"`
	// GuildID: The ID of the guild.
	GuildID string `json:"guild_id"`
}

// GetGuildBan executes DISCORDBOT_GET_GUILD_BAN (Get guild ban).
func (c *BotClient) GetGuildBan(ctx context.Context, in GetGuildBanParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("discord: user_id is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugGetGuildBan, in)
}

// GetGuildEmojiParams holds input parameters for [BotClient.GetGuildEmoji] (DISCORDBOT_GET_GUILD_EMOJI).
type GetGuildEmojiParams struct {
	// EmojiID: The unique identifier of the custom emoji to retrieve.
	EmojiID string `json:"emoji_id"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild (server) from which to fetch the emoji.
	GuildID string `json:"guild_id"`
}

// GetGuildEmoji executes DISCORDBOT_GET_GUILD_EMOJI (Fetch emoji by guild and id).
func (c *BotClient) GetGuildEmoji(ctx context.Context, in GetGuildEmojiParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.EmojiID) == "" {
		return ToolResult{}, nil, errors.New("discord: emoji_id is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugGetGuildEmoji, in)
}

// GetGuildMemberParams holds input parameters for [BotClient.GetGuildMember] (DISCORDBOT_GET_GUILD_MEMBER).
type GetGuildMemberParams struct {
	// UserID: The unique identifier (snowflake ID) of the Discord user whose guild member information is to be retrieved.
	UserID string `json:"user_id"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild (server) from which to fetch the member.
	GuildID string `json:"guild_id"`
}

// GetGuildMember executes DISCORDBOT_GET_GUILD_MEMBER (Retrieve guild member by user id).
func (c *BotClient) GetGuildMember(ctx context.Context, in GetGuildMemberParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("discord: user_id is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugGetGuildMember, in)
}

// GetGuildPreviewParams holds input parameters for [BotClient.GetGuildPreview] (DISCORDBOT_GET_GUILD_PREVIEW).
type GetGuildPreviewParams struct {
	// GuildID: The unique identifier of the Discord guild (server) to preview.
	GuildID string `json:"guild_id"`
}

// GetGuildPreview executes DISCORDBOT_GET_GUILD_PREVIEW (Preview guild by id).
func (c *BotClient) GetGuildPreview(ctx context.Context, in GetGuildPreviewParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugGetGuildPreview, in)
}

// GetGuildScheduledEventParams holds input parameters for [BotClient.GetGuildScheduledEvent] (DISCORDBOT_GET_GUILD_SCHEDULED_EVENT).
type GetGuildScheduledEventParams struct {
	// EventID: The unique identifier (snowflake ID) of the scheduled event to retrieve.
	EventID string `json:"event_id"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild containing the event.
	GuildID string `json:"guild_id"`
	// WithUserCount: When true, includes the count of users subscribed to the event in the response.
	WithUserCount *bool `json:"with_user_count,omitzero"`
}

// GetGuildScheduledEvent executes DISCORDBOT_GET_GUILD_SCHEDULED_EVENT (Get guild scheduled event).
func (c *BotClient) GetGuildScheduledEvent(ctx context.Context, in GetGuildScheduledEventParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.EventID) == "" {
		return ToolResult{}, nil, errors.New("discord: event_id is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugGetGuildScheduledEvent, in)
}

// GetGuildStickerParams holds input parameters for [BotClient.GetGuildSticker] (DISCORDBOT_GET_GUILD_STICKER).
type GetGuildStickerParams struct {
	// GuildID: The snowflake ID of the Discord guild (server) from which to retrieve the sticker.
	GuildID string `json:"guild_id"`
	// StickerID: The snowflake ID of the sticker to retrieve.
	StickerID string `json:"sticker_id"`
}

// GetGuildSticker executes DISCORDBOT_GET_GUILD_STICKER (Retrieve sticker from guild).
func (c *BotClient) GetGuildSticker(ctx context.Context, in GetGuildStickerParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	if strings.TrimSpace(in.StickerID) == "" {
		return ToolResult{}, nil, errors.New("discord: sticker_id is required")
	}
	return c.execute(ctx, SlugGetGuildSticker, in)
}

// GetGuildTemplateParams holds input parameters for [BotClient.GetGuildTemplate] (DISCORDBOT_GET_GUILD_TEMPLATE).
type GetGuildTemplateParams struct {
	// TemplateCode: The unique code of the guild template.
	TemplateCode string `json:"template_code"`
}

// GetGuildTemplate executes DISCORDBOT_GET_GUILD_TEMPLATE (Retrieve guild template with code).
func (c *BotClient) GetGuildTemplate(ctx context.Context, in GetGuildTemplateParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TemplateCode) == "" {
		return ToolResult{}, nil, errors.New("discord: template_code is required")
	}
	return c.execute(ctx, SlugGetGuildTemplate, in)
}

// GetGuildVanityURLParams holds input parameters for [BotClient.GetGuildVanityURL] (DISCORDBOT_GET_GUILD_VANITY_URL).
type GetGuildVanityURLParams struct {
	// GuildID: The unique identifier of the Discord guild for which to retrieve the vanity URL.
	GuildID string `json:"guild_id"`
}

// GetGuildVanityURL executes DISCORDBOT_GET_GUILD_VANITY_URL (Retrieve guild vanity url).
func (c *BotClient) GetGuildVanityURL(ctx context.Context, in GetGuildVanityURLParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugGetGuildVanityURL, in)
}

// GetGuildWebhooksParams holds input parameters for [BotClient.GetGuildWebhooks] (DISCORDBOT_GET_GUILD_WEBHOOKS).
type GetGuildWebhooksParams struct {
	// GuildID: The unique identifier (snowflake ID) of the Discord guild for which to retrieve webhooks.
	GuildID string `json:"guild_id"`
}

// GetGuildWebhooks executes DISCORDBOT_GET_GUILD_WEBHOOKS (Retrieve guild webhooks).
func (c *BotClient) GetGuildWebhooks(ctx context.Context, in GetGuildWebhooksParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugGetGuildWebhooks, in)
}

// GetGuildWelcomeScreenParams holds input parameters for [BotClient.GetGuildWelcomeScreen] (DISCORDBOT_GET_GUILD_WELCOME_SCREEN).
type GetGuildWelcomeScreenParams struct {
	// GuildID: The unique snowflake ID of the Discord guild to retrieve the welcome screen for.
	GuildID string `json:"guild_id"`
}

// GetGuildWelcomeScreen executes DISCORDBOT_GET_GUILD_WELCOME_SCREEN (Retrieve guild welcome screen).
func (c *BotClient) GetGuildWelcomeScreen(ctx context.Context, in GetGuildWelcomeScreenParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugGetGuildWelcomeScreen, in)
}

// GetGuildWidgetParams holds input parameters for [BotClient.GetGuildWidget] (DISCORDBOT_GET_GUILD_WIDGET).
type GetGuildWidgetParams struct {
	// GuildID: The unique identifier (snowflake ID) of the Discord guild for which to retrieve the widget JSON.
	GuildID string `json:"guild_id"`
}

// GetGuildWidget executes DISCORDBOT_GET_GUILD_WIDGET (Retrieve guild widget json).
func (c *BotClient) GetGuildWidget(ctx context.Context, in GetGuildWidgetParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugGetGuildWidget, in)
}

// GetGuildWidgetPNGParams holds input parameters for [BotClient.GetGuildWidgetPNG] (DISCORDBOT_GET_GUILD_WIDGET_PNG).
type GetGuildWidgetPNGParams struct {
	// Style: Customizes the visual appearance of the widget image.
	Style string `json:"style,omitzero"`
	// GuildID: The unique identifier of the guild (snowflake ID).
	GuildID string `json:"guild_id"`
}

// GetGuildWidgetPNG executes DISCORDBOT_GET_GUILD_WIDGET_PNG (Get Guild Widget PNG).
func (c *BotClient) GetGuildWidgetPNG(ctx context.Context, in GetGuildWidgetPNGParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugGetGuildWidgetPNG, in)
}

// GetGuildWidgetSettingsParams holds input parameters for [BotClient.GetGuildWidgetSettings] (DISCORDBOT_GET_GUILD_WIDGET_SETTINGS).
type GetGuildWidgetSettingsParams struct {
	// GuildID: The unique identifier (snowflake ID) of the Discord guild for which to retrieve widget settings.
	GuildID string `json:"guild_id"`
}

// GetGuildWidgetSettings executes DISCORDBOT_GET_GUILD_WIDGET_SETTINGS (Retrieve guild widget settings).
func (c *BotClient) GetGuildWidgetSettings(ctx context.Context, in GetGuildWidgetSettingsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugGetGuildWidgetSettings, in)
}

// GetGuildsOnboardingParams holds input parameters for [BotClient.GetGuildsOnboarding] (DISCORDBOT_GET_GUILDS_ONBOARDING).
type GetGuildsOnboardingParams struct {
	// GuildID: The unique identifier of the Discord guild for which to retrieve onboarding information.
	GuildID string `json:"guild_id"`
}

// GetGuildsOnboarding executes DISCORDBOT_GET_GUILDS_ONBOARDING (Get guild onboarding).
func (c *BotClient) GetGuildsOnboarding(ctx context.Context, in GetGuildsOnboardingParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugGetGuildsOnboarding, in)
}

// GetMessageParams holds input parameters for [BotClient.GetMessage] (DISCORDBOT_GET_MESSAGE).
type GetMessageParams struct {
	// ChannelID: The ID of the Discord channel containing the message.
	ChannelID string `json:"channel_id"`
	// MessageID: The ID of the message to retrieve.
	MessageID string `json:"message_id"`
}

// GetMessage executes DISCORDBOT_GET_MESSAGE (Get Message).
func (c *BotClient) GetMessage(ctx context.Context, in GetMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	if strings.TrimSpace(in.MessageID) == "" {
		return ToolResult{}, nil, errors.New("discord: message_id is required")
	}
	return c.execute(ctx, SlugGetMessage, in)
}

// GetMyApplicationParams holds input parameters for [BotClient.GetMyApplication] (DISCORDBOT_GET_MY_APPLICATION).
type GetMyApplicationParams struct {
}

// GetMyApplication executes DISCORDBOT_GET_MY_APPLICATION (Get my application).
func (c *BotClient) GetMyApplication(ctx context.Context, in GetMyApplicationParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetMyApplication, in)
}

// GetMyOAuth2ApplicationParams holds input parameters for [BotClient.GetMyOAuth2Application] (DISCORDBOT_GET_MY_OAUTH2_APPLICATION).
type GetMyOAuth2ApplicationParams struct {
}

// GetMyOAuth2Application executes DISCORDBOT_GET_MY_OAUTH2_APPLICATION (Get my OAuth2 application).
func (c *BotClient) GetMyOAuth2Application(ctx context.Context, in GetMyOAuth2ApplicationParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetMyOAuth2Application, in)
}

// GetOriginalWebhookMessageParams holds input parameters for [BotClient.GetOriginalWebhookMessage] (DISCORDBOT_GET_ORIGINAL_WEBHOOK_MESSAGE).
type GetOriginalWebhookMessageParams struct {
	// ThreadID: ID of the thread where the original message was posted, if applicable.
	ThreadID string `json:"thread_id,omitzero"`
	// WebhookID: The webhook or application ID.
	WebhookID string `json:"webhook_id"`
	// WebhookToken: The webhook or interaction token.
	WebhookToken string `json:"webhook_token"`
}

// GetOriginalWebhookMessage executes DISCORDBOT_GET_ORIGINAL_WEBHOOK_MESSAGE (Retrieve original webhook message).
func (c *BotClient) GetOriginalWebhookMessage(ctx context.Context, in GetOriginalWebhookMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.WebhookID) == "" {
		return ToolResult{}, nil, errors.New("discord: webhook_id is required")
	}
	if strings.TrimSpace(in.WebhookToken) == "" {
		return ToolResult{}, nil, errors.New("discord: webhook_token is required")
	}
	return c.execute(ctx, SlugGetOriginalWebhookMessage, in)
}

// GetPublicKeysParams holds input parameters for [BotClient.GetPublicKeys] (DISCORDBOT_GET_PUBLIC_KEYS).
type GetPublicKeysParams struct {
}

// GetPublicKeys executes DISCORDBOT_GET_PUBLIC_KEYS (Get OAuth2 public keys).
func (c *BotClient) GetPublicKeys(ctx context.Context, in GetPublicKeysParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetPublicKeys, in)
}

// GetStageInstanceParams holds input parameters for [BotClient.GetStageInstance] (DISCORDBOT_GET_STAGE_INSTANCE).
type GetStageInstanceParams struct {
	// ChannelID: The unique identifier (snowflake ID) of the stage channel whose active Stage instance is to be retrieved.
	ChannelID string `json:"channel_id"`
}

// GetStageInstance executes DISCORDBOT_GET_STAGE_INSTANCE (Get stage instance).
func (c *BotClient) GetStageInstance(ctx context.Context, in GetStageInstanceParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	return c.execute(ctx, SlugGetStageInstance, in)
}

// GetStickerParams holds input parameters for [BotClient.GetSticker] (DISCORDBOT_GET_STICKER).
type GetStickerParams struct {
	// StickerID: The unique identifier (snowflake ID) of the sticker to retrieve.
	StickerID string `json:"sticker_id"`
}

// GetSticker executes DISCORDBOT_GET_STICKER (Get sticker).
func (c *BotClient) GetSticker(ctx context.Context, in GetStickerParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.StickerID) == "" {
		return ToolResult{}, nil, errors.New("discord: sticker_id is required")
	}
	return c.execute(ctx, SlugGetSticker, in)
}

// GetThreadMemberParams holds input parameters for [BotClient.GetThreadMember] (DISCORDBOT_GET_THREAD_MEMBER).
type GetThreadMemberParams struct {
	// UserID: The ID of the user whose membership in the thread is being retrieved.
	UserID string `json:"user_id"`
	// ChannelID: The ID of the thread.
	ChannelID string `json:"channel_id"`
	// WithMember: If true, includes the full guild member object in the response.
	WithMember *bool `json:"with_member,omitzero"`
}

// GetThreadMember executes DISCORDBOT_GET_THREAD_MEMBER (Retrieve thread member by id).
func (c *BotClient) GetThreadMember(ctx context.Context, in GetThreadMemberParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("discord: user_id is required")
	}
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	return c.execute(ctx, SlugGetThreadMember, in)
}

// GetUserParams holds input parameters for [BotClient.GetUser] (DISCORDBOT_GET_USER).
type GetUserParams struct {
	// UserID: The unique identifier (snowflake ID) of the Discord user to retrieve.
	UserID string `json:"user_id"`
}

// GetUser executes DISCORDBOT_GET_USER (Get user).
func (c *BotClient) GetUser(ctx context.Context, in GetUserParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("discord: user_id is required")
	}
	return c.execute(ctx, SlugGetUser, in)
}

// GetWebhookParams holds input parameters for [BotClient.GetWebhook] (DISCORDBOT_GET_WEBHOOK).
type GetWebhookParams struct {
	// WebhookID: The unique identifier of the Discord webhook to retrieve.
	WebhookID string `json:"webhook_id"`
}

// GetWebhook executes DISCORDBOT_GET_WEBHOOK (Retrieve webhook by id).
func (c *BotClient) GetWebhook(ctx context.Context, in GetWebhookParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.WebhookID) == "" {
		return ToolResult{}, nil, errors.New("discord: webhook_id is required")
	}
	return c.execute(ctx, SlugGetWebhook, in)
}

// GetWebhookByTokenParams holds input parameters for [BotClient.GetWebhookByToken] (DISCORDBOT_GET_WEBHOOK_BY_TOKEN).
type GetWebhookByTokenParams struct {
	// WebhookID: The unique identifier of the Discord webhook.
	WebhookID string `json:"webhook_id"`
	// WebhookToken: The secret token for the Discord webhook.
	WebhookToken string `json:"webhook_token"`
}

// GetWebhookByToken executes DISCORDBOT_GET_WEBHOOK_BY_TOKEN (Retrieve webhook by token).
func (c *BotClient) GetWebhookByToken(ctx context.Context, in GetWebhookByTokenParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.WebhookID) == "" {
		return ToolResult{}, nil, errors.New("discord: webhook_id is required")
	}
	if strings.TrimSpace(in.WebhookToken) == "" {
		return ToolResult{}, nil, errors.New("discord: webhook_token is required")
	}
	return c.execute(ctx, SlugGetWebhookByToken, in)
}

// GetWebhookMessageParams holds input parameters for [BotClient.GetWebhookMessage] (DISCORDBOT_GET_WEBHOOK_MESSAGE).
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

// GetWebhookMessage executes DISCORDBOT_GET_WEBHOOK_MESSAGE (Retrieve webhook message).
func (c *BotClient) GetWebhookMessage(ctx context.Context, in GetWebhookMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.MessageID) == "" {
		return ToolResult{}, nil, errors.New("discord: message_id is required")
	}
	if strings.TrimSpace(in.WebhookID) == "" {
		return ToolResult{}, nil, errors.New("discord: webhook_id is required")
	}
	if strings.TrimSpace(in.WebhookToken) == "" {
		return ToolResult{}, nil, errors.New("discord: webhook_token is required")
	}
	return c.execute(ctx, SlugGetWebhookMessage, in)
}

// InviteResolveParams holds input parameters for [BotClient.InviteResolve] (DISCORDBOT_INVITE_RESOLVE).
type InviteResolveParams struct {
	// InviteCode: The unique invite code (e.g.
	InviteCode string `json:"invite_code"`
	// WithCounts: If true, include approximate member and presence counts.
	WithCounts *bool `json:"with_counts,omitzero"`
	// WithExpiration: If true, include the expiration date of the invite.
	WithExpiration *bool `json:"with_expiration,omitzero"`
}

// InviteResolve executes DISCORDBOT_INVITE_RESOLVE (Resolve invite by code).
func (c *BotClient) InviteResolve(ctx context.Context, in InviteResolveParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.InviteCode) == "" {
		return ToolResult{}, nil, errors.New("discord: invite_code is required")
	}
	return c.execute(ctx, SlugInviteResolve, in)
}

// InviteRevokeParams holds input parameters for [BotClient.InviteRevoke] (DISCORDBOT_INVITE_REVOKE).
type InviteRevokeParams struct {
	// InviteCode: The unique code of the Discord invite to revoke.
	InviteCode string `json:"invite_code"`
}

// InviteRevoke executes DISCORDBOT_INVITE_REVOKE (Revoke invite by code).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) InviteRevoke(ctx context.Context, in InviteRevokeParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.InviteCode) == "" {
		return ToolResult{}, nil, errors.New("discord: invite_code is required")
	}
	return c.execute(ctx, SlugInviteRevoke, in)
}

// JoinThreadParams holds input parameters for [BotClient.JoinThread] (DISCORDBOT_JOIN_THREAD).
type JoinThreadParams struct {
	// ChannelID: The ID of the thread to join.
	ChannelID string `json:"channel_id"`
}

// JoinThread executes DISCORDBOT_JOIN_THREAD (Join thread).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) JoinThread(ctx context.Context, in JoinThreadParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	return c.execute(ctx, SlugJoinThread, in)
}

// LeaveGuildParams holds input parameters for [BotClient.LeaveGuild] (DISCORDBOT_LEAVE_GUILD).
type LeaveGuildParams struct {
	// GuildID: The unique identifier of the Discord guild (server) the bot wishes to leave.
	GuildID string `json:"guild_id"`
}

// LeaveGuild executes DISCORDBOT_LEAVE_GUILD (Leave Guild).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) LeaveGuild(ctx context.Context, in LeaveGuildParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugLeaveGuild, in)
}

// LeaveThreadParams holds input parameters for [BotClient.LeaveThread] (DISCORDBOT_LEAVE_THREAD).
type LeaveThreadParams struct {
	// ChannelID: The ID of the thread to leave.
	ChannelID string `json:"channel_id"`
}

// LeaveThread executes DISCORDBOT_LEAVE_THREAD (Leave thread).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) LeaveThread(ctx context.Context, in LeaveThreadParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	return c.execute(ctx, SlugLeaveThread, in)
}

// ListApplicationCommandsParams holds input parameters for [BotClient.ListApplicationCommands] (DISCORDBOT_LIST_APPLICATION_COMMANDS).
type ListApplicationCommandsParams struct {
	// ApplicationID: The unique identifier (snowflake ID) of the Discord application.
	ApplicationID string `json:"application_id"`
	// WithLocalizations: Whether to include full localization dictionaries in the returned command objects.
	WithLocalizations *bool `json:"with_localizations,omitzero"`
}

// ListApplicationCommands executes DISCORDBOT_LIST_APPLICATION_COMMANDS (List global application commands).
func (c *BotClient) ListApplicationCommands(ctx context.Context, in ListApplicationCommandsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ApplicationID) == "" {
		return ToolResult{}, nil, errors.New("discord: application_id is required")
	}
	return c.execute(ctx, SlugListApplicationCommands, in)
}

// ListAutoModerationRulesParams holds input parameters for [BotClient.ListAutoModerationRules] (DISCORDBOT_LIST_AUTO_MODERATION_RULES).
type ListAutoModerationRulesParams struct {
	// GuildID: The unique identifier (snowflake ID) of the Discord guild whose auto moderation rules to list.
	GuildID string `json:"guild_id"`
}

// ListAutoModerationRules executes DISCORDBOT_LIST_AUTO_MODERATION_RULES (List auto moderation rules).
func (c *BotClient) ListAutoModerationRules(ctx context.Context, in ListAutoModerationRulesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugListAutoModerationRules, in)
}

// ListChannelInvitesParams holds input parameters for [BotClient.ListChannelInvites] (DISCORDBOT_LIST_CHANNEL_INVITES).
type ListChannelInvitesParams struct {
	// ChannelID: The ID of the channel to retrieve invites for.
	ChannelID string `json:"channel_id"`
}

// ListChannelInvites executes DISCORDBOT_LIST_CHANNEL_INVITES (List channel invites).
func (c *BotClient) ListChannelInvites(ctx context.Context, in ListChannelInvitesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	return c.execute(ctx, SlugListChannelInvites, in)
}

// ListChannelWebhooksParams holds input parameters for [BotClient.ListChannelWebhooks] (DISCORDBOT_LIST_CHANNEL_WEBHOOKS).
type ListChannelWebhooksParams struct {
	// ChannelID: The unique identifier of the Discord channel to list webhooks for.
	ChannelID string `json:"channel_id"`
}

// ListChannelWebhooks executes DISCORDBOT_LIST_CHANNEL_WEBHOOKS (List Channel Webhooks).
func (c *BotClient) ListChannelWebhooks(ctx context.Context, in ListChannelWebhooksParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	return c.execute(ctx, SlugListChannelWebhooks, in)
}

// ListGuildApplicationCommandPermissionsParams holds input parameters for [BotClient.ListGuildApplicationCommandPermissions] (DISCORDBOT_LIST_GUILD_APPLICATION_COMMAND_PERMISSIONS).
type ListGuildApplicationCommandPermissionsParams struct {
	// GuildID: The unique identifier (snowflake ID) of the guild.
	GuildID string `json:"guild_id"`
	// ApplicationID: The unique identifier (snowflake ID) of the Discord application.
	ApplicationID string `json:"application_id"`
}

// ListGuildApplicationCommandPermissions executes DISCORDBOT_LIST_GUILD_APPLICATION_COMMAND_PERMISSIONS (List guild command permissions).
func (c *BotClient) ListGuildApplicationCommandPermissions(ctx context.Context, in ListGuildApplicationCommandPermissionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	if strings.TrimSpace(in.ApplicationID) == "" {
		return ToolResult{}, nil, errors.New("discord: application_id is required")
	}
	return c.execute(ctx, SlugListGuildApplicationCommandPermissions, in)
}

// ListGuildApplicationCommandsParams holds input parameters for [BotClient.ListGuildApplicationCommands] (DISCORDBOT_LIST_GUILD_APPLICATION_COMMANDS).
type ListGuildApplicationCommandsParams struct {
	// GuildID: The unique identifier (snowflake ID) of the guild to list commands for.
	GuildID string `json:"guild_id"`
	// ApplicationID: The unique identifier (snowflake ID) of the Discord application.
	ApplicationID string `json:"application_id"`
	// WithLocalizations: Whether to include full localization dictionaries in the returned command objects.
	WithLocalizations *bool `json:"with_localizations,omitzero"`
}

// ListGuildApplicationCommands executes DISCORDBOT_LIST_GUILD_APPLICATION_COMMANDS (List guild application commands).
func (c *BotClient) ListGuildApplicationCommands(ctx context.Context, in ListGuildApplicationCommandsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	if strings.TrimSpace(in.ApplicationID) == "" {
		return ToolResult{}, nil, errors.New("discord: application_id is required")
	}
	return c.execute(ctx, SlugListGuildApplicationCommands, in)
}

// ListGuildAuditLogEntriesParams holds input parameters for [BotClient.ListGuildAuditLogEntries] (DISCORDBOT_LIST_GUILD_AUDIT_LOG_ENTRIES).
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

// ListGuildAuditLogEntries executes DISCORDBOT_LIST_GUILD_AUDIT_LOG_ENTRIES (Get guild audit logs).
func (c *BotClient) ListGuildAuditLogEntries(ctx context.Context, in ListGuildAuditLogEntriesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugListGuildAuditLogEntries, in)
}

// ListGuildBansParams holds input parameters for [BotClient.ListGuildBans] (DISCORDBOT_LIST_GUILD_BANS).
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

// ListGuildBans executes DISCORDBOT_LIST_GUILD_BANS (List guild bans).
func (c *BotClient) ListGuildBans(ctx context.Context, in ListGuildBansParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugListGuildBans, in)
}

// ListGuildChannelsParams holds input parameters for [BotClient.ListGuildChannels] (DISCORDBOT_LIST_GUILD_CHANNELS).
type ListGuildChannelsParams struct {
	// GuildID: Identifier of the Discord guild (server) whose channels to list.
	GuildID string `json:"guild_id"`
}

// ListGuildChannels executes DISCORDBOT_LIST_GUILD_CHANNELS (Retrieve guild channels).
func (c *BotClient) ListGuildChannels(ctx context.Context, in ListGuildChannelsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugListGuildChannels, in)
}

// ListGuildEmojisParams holds input parameters for [BotClient.ListGuildEmojis] (DISCORDBOT_LIST_GUILD_EMOJIS).
type ListGuildEmojisParams struct {
	// GuildID: The unique identifier (snowflake ID) of the Discord guild (server) for which to list emojis.
	GuildID string `json:"guild_id"`
}

// ListGuildEmojis executes DISCORDBOT_LIST_GUILD_EMOJIS (Retrieve guild emojis).
func (c *BotClient) ListGuildEmojis(ctx context.Context, in ListGuildEmojisParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugListGuildEmojis, in)
}

// ListGuildIntegrationsParams holds input parameters for [BotClient.ListGuildIntegrations] (DISCORDBOT_LIST_GUILD_INTEGRATIONS).
type ListGuildIntegrationsParams struct {
	// GuildID: The unique identifier of the Discord guild for which to list integrations.
	GuildID string `json:"guild_id"`
}

// ListGuildIntegrations executes DISCORDBOT_LIST_GUILD_INTEGRATIONS (List guild integrations).
func (c *BotClient) ListGuildIntegrations(ctx context.Context, in ListGuildIntegrationsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugListGuildIntegrations, in)
}

// ListGuildInvitesParams holds input parameters for [BotClient.ListGuildInvites] (DISCORDBOT_LIST_GUILD_INVITES).
type ListGuildInvitesParams struct {
	// GuildID: The ID of the guild to retrieve active invites from.
	GuildID string `json:"guild_id"`
}

// ListGuildInvites executes DISCORDBOT_LIST_GUILD_INVITES (List guild invites).
func (c *BotClient) ListGuildInvites(ctx context.Context, in ListGuildInvitesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugListGuildInvites, in)
}

// ListGuildMembersParams holds input parameters for [BotClient.ListGuildMembers] (DISCORDBOT_LIST_GUILD_MEMBERS).
type ListGuildMembersParams struct {
	// After: User ID for pagination offset; fetches members with IDs greater than this value.
	After string `json:"after,omitzero"`
	// Limit: Max number of members to return (1-1000).
	Limit *int64 `json:"limit,omitzero"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild (server) to retrieve members from.
	GuildID string `json:"guild_id"`
}

// ListGuildMembers executes DISCORDBOT_LIST_GUILD_MEMBERS (Get guild members).
func (c *BotClient) ListGuildMembers(ctx context.Context, in ListGuildMembersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugListGuildMembers, in)
}

// ListGuildRolesParams holds input parameters for [BotClient.ListGuildRoles] (DISCORDBOT_LIST_GUILD_ROLES).
type ListGuildRolesParams struct {
	// GuildID: The unique identifier (snowflake ID) of the Discord guild (server) to retrieve roles from.
	GuildID string `json:"guild_id"`
}

// ListGuildRoles executes DISCORDBOT_LIST_GUILD_ROLES (List guild roles).
func (c *BotClient) ListGuildRoles(ctx context.Context, in ListGuildRolesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugListGuildRoles, in)
}

// ListGuildScheduledEventUsersParams holds input parameters for [BotClient.ListGuildScheduledEventUsers] (DISCORDBOT_LIST_GUILD_SCHEDULED_EVENT_USERS).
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

// ListGuildScheduledEventUsers executes DISCORDBOT_LIST_GUILD_SCHEDULED_EVENT_USERS (List scheduled event users).
func (c *BotClient) ListGuildScheduledEventUsers(ctx context.Context, in ListGuildScheduledEventUsersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.EventID) == "" {
		return ToolResult{}, nil, errors.New("discord: event_id is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugListGuildScheduledEventUsers, in)
}

// ListGuildScheduledEventsParams holds input parameters for [BotClient.ListGuildScheduledEvents] (DISCORDBOT_LIST_GUILD_SCHEDULED_EVENTS).
type ListGuildScheduledEventsParams struct {
	// GuildID: The unique identifier (snowflake ID) of the Discord guild whose scheduled events to list.
	GuildID string `json:"guild_id"`
	// WithUserCount: When true, includes the count of users subscribed to each scheduled event.
	WithUserCount *bool `json:"with_user_count,omitzero"`
}

// ListGuildScheduledEvents executes DISCORDBOT_LIST_GUILD_SCHEDULED_EVENTS (List guild scheduled events).
func (c *BotClient) ListGuildScheduledEvents(ctx context.Context, in ListGuildScheduledEventsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugListGuildScheduledEvents, in)
}

// ListGuildStickersParams holds input parameters for [BotClient.ListGuildStickers] (DISCORDBOT_LIST_GUILD_STICKERS).
type ListGuildStickersParams struct {
	// GuildID: The unique identifier (snowflake ID) of the Discord guild (server) for which to list stickers.
	GuildID string `json:"guild_id"`
}

// ListGuildStickers executes DISCORDBOT_LIST_GUILD_STICKERS (Retrieve guild stickers).
func (c *BotClient) ListGuildStickers(ctx context.Context, in ListGuildStickersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugListGuildStickers, in)
}

// ListGuildTemplatesParams holds input parameters for [BotClient.ListGuildTemplates] (DISCORDBOT_LIST_GUILD_TEMPLATES).
type ListGuildTemplatesParams struct {
	// GuildID: The unique identifier of the Discord guild for which to retrieve templates.
	GuildID string `json:"guild_id"`
}

// ListGuildTemplates executes DISCORDBOT_LIST_GUILD_TEMPLATES (Get guild templates by guild id).
func (c *BotClient) ListGuildTemplates(ctx context.Context, in ListGuildTemplatesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugListGuildTemplates, in)
}

// ListGuildVoiceRegionsParams holds input parameters for [BotClient.ListGuildVoiceRegions] (DISCORDBOT_LIST_GUILD_VOICE_REGIONS).
type ListGuildVoiceRegionsParams struct {
	// GuildID: The unique identifier of the Discord guild (server).
	GuildID string `json:"guild_id"`
}

// ListGuildVoiceRegions executes DISCORDBOT_LIST_GUILD_VOICE_REGIONS (List guild voice regions).
func (c *BotClient) ListGuildVoiceRegions(ctx context.Context, in ListGuildVoiceRegionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugListGuildVoiceRegions, in)
}

// ListMessageReactionsByEmojiParams holds input parameters for [BotClient.ListMessageReactionsByEmoji] (DISCORDBOT_LIST_MESSAGE_REACTIONS_BY_EMOJI).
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

// ListMessageReactionsByEmoji executes DISCORDBOT_LIST_MESSAGE_REACTIONS_BY_EMOJI (List Reactions By Emoji).
func (c *BotClient) ListMessageReactionsByEmoji(ctx context.Context, in ListMessageReactionsByEmojiParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Emoji) == "" {
		return ToolResult{}, nil, errors.New("discord: emoji is required")
	}
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	if strings.TrimSpace(in.MessageID) == "" {
		return ToolResult{}, nil, errors.New("discord: message_id is required")
	}
	return c.execute(ctx, SlugListMessageReactionsByEmoji, in)
}

// ListMessagesParams holds input parameters for [BotClient.ListMessages] (DISCORDBOT_LIST_MESSAGES).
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

// ListMessages executes DISCORDBOT_LIST_MESSAGES (Fetch Messages From Channel).
func (c *BotClient) ListMessages(ctx context.Context, in ListMessagesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	return c.execute(ctx, SlugListMessages, in)
}

// ListMyGuildsParams holds input parameters for [BotClient.ListMyGuilds] (DISCORDBOT_LIST_MY_GUILDS).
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

// ListMyGuilds executes DISCORDBOT_LIST_MY_GUILDS (List my guilds).
//
// Deprecated: Marked deprecated in the Composio Discord Bot toolkit documentation. Prefer [BotClient.GetConnectedGuild].
func (c *BotClient) ListMyGuilds(ctx context.Context, in ListMyGuildsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListMyGuilds, in)
}

// ListMyPrivateArchivedThreadsParams holds input parameters for [BotClient.ListMyPrivateArchivedThreads] (DISCORDBOT_LIST_MY_PRIVATE_ARCHIVED_THREADS).
type ListMyPrivateArchivedThreadsParams struct {
	// Limit: Maximum number of threads to return (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Before: ISO8601 timestamp or thread ID.
	Before string `json:"before,omitzero"`
	// ChannelID: The ID of the channel to retrieve private archived threads from.
	ChannelID string `json:"channel_id"`
}

// ListMyPrivateArchivedThreads executes DISCORDBOT_LIST_MY_PRIVATE_ARCHIVED_THREADS (List my private archived threads).
func (c *BotClient) ListMyPrivateArchivedThreads(ctx context.Context, in ListMyPrivateArchivedThreadsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	return c.execute(ctx, SlugListMyPrivateArchivedThreads, in)
}

// ListPinnedMessagesParams holds input parameters for [BotClient.ListPinnedMessages] (DISCORDBOT_LIST_PINNED_MESSAGES).
type ListPinnedMessagesParams struct {
	// ChannelID: ID of the Discord channel to retrieve pinned messages from.
	ChannelID string `json:"channel_id"`
}

// ListPinnedMessages executes DISCORDBOT_LIST_PINNED_MESSAGES (List Pinned Messages).
func (c *BotClient) ListPinnedMessages(ctx context.Context, in ListPinnedMessagesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	return c.execute(ctx, SlugListPinnedMessages, in)
}

// ListPrivateArchivedThreadsParams holds input parameters for [BotClient.ListPrivateArchivedThreads] (DISCORDBOT_LIST_PRIVATE_ARCHIVED_THREADS).
type ListPrivateArchivedThreadsParams struct {
	// Limit: Maximum number of threads to return (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Before: ISO8601 timestamp or thread ID.
	Before string `json:"before,omitzero"`
	// ChannelID: The ID of the channel to retrieve private archived threads from.
	ChannelID string `json:"channel_id"`
}

// ListPrivateArchivedThreads executes DISCORDBOT_LIST_PRIVATE_ARCHIVED_THREADS (List private archived threads).
func (c *BotClient) ListPrivateArchivedThreads(ctx context.Context, in ListPrivateArchivedThreadsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	return c.execute(ctx, SlugListPrivateArchivedThreads, in)
}

// ListPublicArchivedThreadsParams holds input parameters for [BotClient.ListPublicArchivedThreads] (DISCORDBOT_LIST_PUBLIC_ARCHIVED_THREADS).
type ListPublicArchivedThreadsParams struct {
	// Limit: Maximum number of threads to return (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Before: ISO8601 timestamp or thread ID.
	Before string `json:"before,omitzero"`
	// ChannelID: The ID of the channel to retrieve public archived threads from.
	ChannelID string `json:"channel_id"`
}

// ListPublicArchivedThreads executes DISCORDBOT_LIST_PUBLIC_ARCHIVED_THREADS (List public archived threads).
func (c *BotClient) ListPublicArchivedThreads(ctx context.Context, in ListPublicArchivedThreadsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	return c.execute(ctx, SlugListPublicArchivedThreads, in)
}

// ListStickerPacksParams holds input parameters for [BotClient.ListStickerPacks] (DISCORDBOT_LIST_STICKER_PACKS).
type ListStickerPacksParams struct {
}

// ListStickerPacks executes DISCORDBOT_LIST_STICKER_PACKS (List sticker packs).
func (c *BotClient) ListStickerPacks(ctx context.Context, in ListStickerPacksParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListStickerPacks, in)
}

// ListThreadMembersParams holds input parameters for [BotClient.ListThreadMembers] (DISCORDBOT_LIST_THREAD_MEMBERS).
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

// ListThreadMembers executes DISCORDBOT_LIST_THREAD_MEMBERS (List thread members).
func (c *BotClient) ListThreadMembers(ctx context.Context, in ListThreadMembersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	return c.execute(ctx, SlugListThreadMembers, in)
}

// ListVoiceRegionsParams holds input parameters for [BotClient.ListVoiceRegions] (DISCORDBOT_LIST_VOICE_REGIONS).
type ListVoiceRegionsParams struct {
}

// ListVoiceRegions executes DISCORDBOT_LIST_VOICE_REGIONS (List voice regions).
func (c *BotClient) ListVoiceRegions(ctx context.Context, in ListVoiceRegionsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListVoiceRegions, in)
}

// PinMessageParams holds input parameters for [BotClient.PinMessage] (DISCORDBOT_PIN_MESSAGE).
type PinMessageParams struct {
	// ChannelID: ID of the channel containing the message to pin.
	ChannelID string `json:"channel_id"`
	// MessageID: ID of the message to pin.
	MessageID string `json:"message_id"`
}

// PinMessage executes DISCORDBOT_PIN_MESSAGE (Pin Message).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) PinMessage(ctx context.Context, in PinMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	if strings.TrimSpace(in.MessageID) == "" {
		return ToolResult{}, nil, errors.New("discord: message_id is required")
	}
	return c.execute(ctx, SlugPinMessage, in)
}

// PreviewPruneGuildParams holds input parameters for [BotClient.PreviewPruneGuild] (DISCORDBOT_PREVIEW_PRUNE_GUILD).
type PreviewPruneGuildParams struct {
	// Days: Number of days of inactivity (1-30).
	Days *int64 `json:"days,omitzero"`
	// GuildID: The unique identifier of the Discord guild for which to preview the prune operation.
	GuildID string `json:"guild_id"`
	// IncludeRoles: List of role IDs to include when calculating prune count.
	IncludeRoles []string `json:"include_roles,omitzero"`
}

// PreviewPruneGuild executes DISCORDBOT_PREVIEW_PRUNE_GUILD (Preview guild prune).
func (c *BotClient) PreviewPruneGuild(ctx context.Context, in PreviewPruneGuildParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugPreviewPruneGuild, in)
}

// PruneGuildParams holds input parameters for [BotClient.PruneGuild] (DISCORDBOT_PRUNE_GUILD).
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

// PruneGuild executes DISCORDBOT_PRUNE_GUILD (Prune inactive guild members).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *BotClient) PruneGuild(ctx context.Context, in PruneGuildParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugPruneGuild, in)
}

// PutGuildsOnboardingParams holds input parameters for [BotClient.PutGuildsOnboarding] (DISCORDBOT_PUT_GUILDS_ONBOARDING).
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

// PutGuildsOnboarding executes DISCORDBOT_PUT_GUILDS_ONBOARDING (Update guild onboarding configuration).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) PutGuildsOnboarding(ctx context.Context, in PutGuildsOnboardingParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugPutGuildsOnboarding, in)
}

// ReorderGuildRolesParams holds input parameters for [BotClient.ReorderGuildRoles] (DISCORDBOT_REORDER_GUILD_ROLES).
type ReorderGuildRolesParams struct {
	// GuildID: The unique identifier (snowflake ID) of the guild.
	GuildID string `json:"guild_id"`
	// RolePositions: Roles to reorder.
	RolePositions []json.RawMessage `json:"role_positions"`
	// AuditLogReason: Reason to record in the guild audit log (1-512 characters).
	AuditLogReason string `json:"audit_log_reason,omitzero"`
}

// ReorderGuildRoles executes DISCORDBOT_REORDER_GUILD_ROLES (Reorder guild roles).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) ReorderGuildRoles(ctx context.Context, in ReorderGuildRolesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	if in.RolePositions == nil {
		return ToolResult{}, nil, errors.New("discord: role_positions is required")
	}
	return c.execute(ctx, SlugReorderGuildRoles, in)
}

// SearchGuildMembersParams holds input parameters for [BotClient.SearchGuildMembers] (DISCORDBOT_SEARCH_GUILD_MEMBERS).
type SearchGuildMembersParams struct {
	// Limit: Maximum number of members to return (1-1000).
	Limit *int64 `json:"limit,omitzero"`
	// Query: The query string to match against usernames or nicknames.
	Query string `json:"query"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild (server) to search within.
	GuildID string `json:"guild_id"`
}

// SearchGuildMembers executes DISCORDBOT_SEARCH_GUILD_MEMBERS (Search guild members by username or nickname).
func (c *BotClient) SearchGuildMembers(ctx context.Context, in SearchGuildMembersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Query) == "" {
		return ToolResult{}, nil, errors.New("discord: query is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugSearchGuildMembers, in)
}

// SearchGuildMessagesParams holds input parameters for [BotClient.SearchGuildMessages] (DISCORDBOT_SEARCH_GUILD_MESSAGES).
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

// SearchGuildMessages executes DISCORDBOT_SEARCH_GUILD_MESSAGES (Search guild messages).
func (c *BotClient) SearchGuildMessages(ctx context.Context, in SearchGuildMessagesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugSearchGuildMessages, in)
}

// SetChannelPermissionOverwriteParams holds input parameters for [BotClient.SetChannelPermissionOverwrite] (DISCORDBOT_SET_CHANNEL_PERMISSION_OVERWRITE).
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

// SetChannelPermissionOverwrite executes DISCORDBOT_SET_CHANNEL_PERMISSION_OVERWRITE (Modify channel permissions).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) SetChannelPermissionOverwrite(ctx context.Context, in SetChannelPermissionOverwriteParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	if strings.TrimSpace(in.OverwriteID) == "" {
		return ToolResult{}, nil, errors.New("discord: overwrite_id is required")
	}
	return c.execute(ctx, SlugSetChannelPermissionOverwrite, in)
}

// SyncGuildTemplateParams holds input parameters for [BotClient.SyncGuildTemplate] (DISCORDBOT_SYNC_GUILD_TEMPLATE).
type SyncGuildTemplateParams struct {
	// GuildID: The unique identifier of the Discord guild that is the source of the template.
	GuildID string `json:"guild_id"`
	// TemplateCode: The unique code of the guild template to be synchronized.
	TemplateCode string `json:"template_code"`
}

// SyncGuildTemplate executes DISCORDBOT_SYNC_GUILD_TEMPLATE (Sync guild template).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) SyncGuildTemplate(ctx context.Context, in SyncGuildTemplateParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	if strings.TrimSpace(in.TemplateCode) == "" {
		return ToolResult{}, nil, errors.New("discord: template_code is required")
	}
	return c.execute(ctx, SlugSyncGuildTemplate, in)
}

// TestAuthParams holds input parameters for [BotClient.TestAuth] (DISCORDBOT_TEST_AUTH).
type TestAuthParams struct {
}

// TestAuth executes DISCORDBOT_TEST_AUTH (Test bot token authentication).
func (c *BotClient) TestAuth(ctx context.Context, in TestAuthParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugTestAuth, in)
}

// TriggerTypingIndicatorParams holds input parameters for [BotClient.TriggerTypingIndicator] (DISCORDBOT_TRIGGER_TYPING_INDICATOR).
type TriggerTypingIndicatorParams struct {
	// ChannelID: The unique identifier of the Discord channel where the typing indicator should be displayed.
	ChannelID string `json:"channel_id"`
}

// TriggerTypingIndicator executes DISCORDBOT_TRIGGER_TYPING_INDICATOR (Trigger typing indicator).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) TriggerTypingIndicator(ctx context.Context, in TriggerTypingIndicatorParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	return c.execute(ctx, SlugTriggerTypingIndicator, in)
}

// UnbanUserFromGuildParams holds input parameters for [BotClient.UnbanUserFromGuild] (DISCORDBOT_UNBAN_USER_FROM_GUILD).
type UnbanUserFromGuildParams struct {
	// UserID: The ID of the user to unban.
	UserID string `json:"user_id"`
	// GuildID: The ID of the guild to remove the ban from.
	GuildID string `json:"guild_id"`
}

// UnbanUserFromGuild executes DISCORDBOT_UNBAN_USER_FROM_GUILD (Unban user from guild).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) UnbanUserFromGuild(ctx context.Context, in UnbanUserFromGuildParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("discord: user_id is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugUnbanUserFromGuild, in)
}

// UnpinMessageParams holds input parameters for [BotClient.UnpinMessage] (DISCORDBOT_UNPIN_MESSAGE).
type UnpinMessageParams struct {
	// ChannelID: ID of the channel containing the pinned message.
	ChannelID string `json:"channel_id"`
	// MessageID: ID of the message to unpin.
	MessageID string `json:"message_id"`
}

// UnpinMessage executes DISCORDBOT_UNPIN_MESSAGE (Unpin Message).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) UnpinMessage(ctx context.Context, in UnpinMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	if strings.TrimSpace(in.MessageID) == "" {
		return ToolResult{}, nil, errors.New("discord: message_id is required")
	}
	return c.execute(ctx, SlugUnpinMessage, in)
}

// UpdateApplicationParams holds input parameters for [BotClient.UpdateApplication] (DISCORDBOT_UPDATE_APPLICATION).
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

// UpdateApplication executes DISCORDBOT_UPDATE_APPLICATION (Update application).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Discord Bot toolkit documentation. Prefer the non-deprecated replacement action.
func (c *BotClient) UpdateApplication(ctx context.Context, in UpdateApplicationParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ApplicationID) == "" {
		return ToolResult{}, nil, errors.New("discord: application_id is required")
	}
	return c.execute(ctx, SlugUpdateApplication, in)
}

// UpdateApplicationCommandParams holds input parameters for [BotClient.UpdateApplicationCommand] (DISCORDBOT_UPDATE_APPLICATION_COMMAND).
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

// UpdateApplicationCommand executes DISCORDBOT_UPDATE_APPLICATION_COMMAND (Update global application command).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Discord Bot toolkit documentation. Prefer [BotClient.UpdateGuildApplicationCommand].
func (c *BotClient) UpdateApplicationCommand(ctx context.Context, in UpdateApplicationCommandParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CommandID) == "" {
		return ToolResult{}, nil, errors.New("discord: command_id is required")
	}
	if strings.TrimSpace(in.ApplicationID) == "" {
		return ToolResult{}, nil, errors.New("discord: application_id is required")
	}
	return c.execute(ctx, SlugUpdateApplicationCommand, in)
}

// UpdateApplicationUserRoleConnectionParams holds input parameters for [BotClient.UpdateApplicationUserRoleConnection] (DISCORDBOT_UPDATE_APPLICATION_USER_ROLE_CONNECTION).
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

// UpdateApplicationUserRoleConnection executes DISCORDBOT_UPDATE_APPLICATION_USER_ROLE_CONNECTION (Update user application role connection).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Discord Bot toolkit documentation. Prefer the non-deprecated replacement action.
func (c *BotClient) UpdateApplicationUserRoleConnection(ctx context.Context, in UpdateApplicationUserRoleConnectionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ApplicationID) == "" {
		return ToolResult{}, nil, errors.New("discord: application_id is required")
	}
	return c.execute(ctx, SlugUpdateApplicationUserRoleConnection, in)
}

// UpdateAutoModerationRuleParams holds input parameters for [BotClient.UpdateAutoModerationRule] (DISCORDBOT_UPDATE_AUTO_MODERATION_RULE).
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

// UpdateAutoModerationRule executes DISCORDBOT_UPDATE_AUTO_MODERATION_RULE (Update auto moderation rule).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) UpdateAutoModerationRule(ctx context.Context, in UpdateAutoModerationRuleParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.RuleID) == "" {
		return ToolResult{}, nil, errors.New("discord: rule_id is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugUpdateAutoModerationRule, in)
}

// UpdateChannelParams holds input parameters for [BotClient.UpdateChannel] (DISCORDBOT_UPDATE_CHANNEL).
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

// UpdateChannel executes DISCORDBOT_UPDATE_CHANNEL (Update channel settings).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) UpdateChannel(ctx context.Context, in UpdateChannelParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	return c.execute(ctx, SlugUpdateChannel, in)
}

// UpdateGuildParams holds input parameters for [BotClient.UpdateGuild] (DISCORDBOT_UPDATE_GUILD).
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

// UpdateGuild executes DISCORDBOT_UPDATE_GUILD (Update guild settings).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) UpdateGuild(ctx context.Context, in UpdateGuildParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugUpdateGuild, in)
}

// UpdateGuildApplicationCommandParams holds input parameters for [BotClient.UpdateGuildApplicationCommand] (DISCORDBOT_UPDATE_GUILD_APPLICATION_COMMAND).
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

// UpdateGuildApplicationCommand executes DISCORDBOT_UPDATE_GUILD_APPLICATION_COMMAND (Update guild application command).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) UpdateGuildApplicationCommand(ctx context.Context, in UpdateGuildApplicationCommandParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	if strings.TrimSpace(in.CommandID) == "" {
		return ToolResult{}, nil, errors.New("discord: command_id is required")
	}
	if strings.TrimSpace(in.ApplicationID) == "" {
		return ToolResult{}, nil, errors.New("discord: application_id is required")
	}
	return c.execute(ctx, SlugUpdateGuildApplicationCommand, in)
}

// UpdateGuildEmojiParams holds input parameters for [BotClient.UpdateGuildEmoji] (DISCORDBOT_UPDATE_GUILD_EMOJI).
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

// UpdateGuildEmoji executes DISCORDBOT_UPDATE_GUILD_EMOJI (Update guild emoji).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) UpdateGuildEmoji(ctx context.Context, in UpdateGuildEmojiParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.EmojiID) == "" {
		return ToolResult{}, nil, errors.New("discord: emoji_id is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugUpdateGuildEmoji, in)
}

// UpdateGuildMemberParams holds input parameters for [BotClient.UpdateGuildMember] (DISCORDBOT_UPDATE_GUILD_MEMBER).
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

// UpdateGuildMember executes DISCORDBOT_UPDATE_GUILD_MEMBER (Modify guild member details).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) UpdateGuildMember(ctx context.Context, in UpdateGuildMemberParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("discord: user_id is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugUpdateGuildMember, in)
}

// UpdateGuildRoleParams holds input parameters for [BotClient.UpdateGuildRole] (DISCORDBOT_UPDATE_GUILD_ROLE).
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

// UpdateGuildRole executes DISCORDBOT_UPDATE_GUILD_ROLE (Modify guild role).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) UpdateGuildRole(ctx context.Context, in UpdateGuildRoleParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.RoleID) == "" {
		return ToolResult{}, nil, errors.New("discord: role_id is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugUpdateGuildRole, in)
}

// UpdateGuildScheduledEventParams holds input parameters for [BotClient.UpdateGuildScheduledEvent] (DISCORDBOT_UPDATE_GUILD_SCHEDULED_EVENT).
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

// UpdateGuildScheduledEvent executes DISCORDBOT_UPDATE_GUILD_SCHEDULED_EVENT (Update guild scheduled event).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) UpdateGuildScheduledEvent(ctx context.Context, in UpdateGuildScheduledEventParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.EventID) == "" {
		return ToolResult{}, nil, errors.New("discord: event_id is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugUpdateGuildScheduledEvent, in)
}

// UpdateGuildStickerParams holds input parameters for [BotClient.UpdateGuildSticker] (DISCORDBOT_UPDATE_GUILD_STICKER).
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

// UpdateGuildSticker executes DISCORDBOT_UPDATE_GUILD_STICKER (Update guild sticker info).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) UpdateGuildSticker(ctx context.Context, in UpdateGuildStickerParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	if strings.TrimSpace(in.StickerID) == "" {
		return ToolResult{}, nil, errors.New("discord: sticker_id is required")
	}
	return c.execute(ctx, SlugUpdateGuildSticker, in)
}

// UpdateGuildTemplateParams holds input parameters for [BotClient.UpdateGuildTemplate] (DISCORDBOT_UPDATE_GUILD_TEMPLATE).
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

// UpdateGuildTemplate executes DISCORDBOT_UPDATE_GUILD_TEMPLATE (Update guild template).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) UpdateGuildTemplate(ctx context.Context, in UpdateGuildTemplateParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	if strings.TrimSpace(in.TemplateCode) == "" {
		return ToolResult{}, nil, errors.New("discord: template_code is required")
	}
	return c.execute(ctx, SlugUpdateGuildTemplate, in)
}

// UpdateGuildWelcomeScreenParams holds input parameters for [BotClient.UpdateGuildWelcomeScreen] (DISCORDBOT_UPDATE_GUILD_WELCOME_SCREEN).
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

// UpdateGuildWelcomeScreen executes DISCORDBOT_UPDATE_GUILD_WELCOME_SCREEN (Update guild welcome screen).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) UpdateGuildWelcomeScreen(ctx context.Context, in UpdateGuildWelcomeScreenParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugUpdateGuildWelcomeScreen, in)
}

// UpdateGuildWidgetSettingsParams holds input parameters for [BotClient.UpdateGuildWidgetSettings] (DISCORDBOT_UPDATE_GUILD_WIDGET_SETTINGS).
type UpdateGuildWidgetSettingsParams struct {
	// Enabled: Enables (true) or disables (false) the guild widget.
	Enabled *bool `json:"enabled,omitzero"`
	// GuildID: Unique ID (snowflake) of the Discord guild whose widget settings are to be updated.
	GuildID string `json:"guild_id"`
	// ChannelID: The channel ID to set as the widget's invite channel, or null to clear it.
	ChannelID string `json:"channel_id,omitzero"`
}

// UpdateGuildWidgetSettings executes DISCORDBOT_UPDATE_GUILD_WIDGET_SETTINGS (Update guild widget settings).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) UpdateGuildWidgetSettings(ctx context.Context, in UpdateGuildWidgetSettingsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugUpdateGuildWidgetSettings, in)
}

// UpdateMessageParams holds input parameters for [BotClient.UpdateMessage] (DISCORDBOT_UPDATE_MESSAGE).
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

// UpdateMessage executes DISCORDBOT_UPDATE_MESSAGE (Edit Message).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) UpdateMessage(ctx context.Context, in UpdateMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("discord: channel_id is required")
	}
	if strings.TrimSpace(in.MessageID) == "" {
		return ToolResult{}, nil, errors.New("discord: message_id is required")
	}
	return c.execute(ctx, SlugUpdateMessage, in)
}

// UpdateMyApplicationParams holds input parameters for [BotClient.UpdateMyApplication] (DISCORDBOT_UPDATE_MY_APPLICATION).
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

// UpdateMyApplication executes DISCORDBOT_UPDATE_MY_APPLICATION (Update my application).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Discord Bot toolkit documentation. Prefer the non-deprecated replacement action.
func (c *BotClient) UpdateMyApplication(ctx context.Context, in UpdateMyApplicationParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugUpdateMyApplication, in)
}

// UpdateMyGuildMemberParams holds input parameters for [BotClient.UpdateMyGuildMember] (DISCORDBOT_UPDATE_MY_GUILD_MEMBER).
type UpdateMyGuildMemberParams struct {
	// Nick: The new nickname for the bot in the guild.
	Nick string `json:"nick,omitzero"`
	// GuildID: The unique identifier (snowflake ID) of the Discord guild where the bot's nickname will be updated.
	GuildID string `json:"guild_id"`
}

// UpdateMyGuildMember executes DISCORDBOT_UPDATE_MY_GUILD_MEMBER (Update bot's nickname in guild).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) UpdateMyGuildMember(ctx context.Context, in UpdateMyGuildMemberParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugUpdateMyGuildMember, in)
}

// UpdateMyUserParams holds input parameters for [BotClient.UpdateMyUser] (DISCORDBOT_UPDATE_MY_USER).
type UpdateMyUserParams struct {
	// Avatar: Base64 encoded image data for the new avatar (format: 'data:image/png;base64,...').
	Avatar string `json:"avatar,omitzero"`
	// Username: The new username for the bot user.
	Username string `json:"username,omitzero"`
}

// UpdateMyUser executes DISCORDBOT_UPDATE_MY_USER (Update current bot user profile).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Discord Bot toolkit documentation. Prefer the non-deprecated replacement action.
func (c *BotClient) UpdateMyUser(ctx context.Context, in UpdateMyUserParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugUpdateMyUser, in)
}

// UpdateOriginalWebhookMessageParams holds input parameters for [BotClient.UpdateOriginalWebhookMessage] (DISCORDBOT_UPDATE_ORIGINAL_WEBHOOK_MESSAGE).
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

// UpdateOriginalWebhookMessage executes DISCORDBOT_UPDATE_ORIGINAL_WEBHOOK_MESSAGE (Update original webhook message).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) UpdateOriginalWebhookMessage(ctx context.Context, in UpdateOriginalWebhookMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.WebhookID) == "" {
		return ToolResult{}, nil, errors.New("discord: webhook_id is required")
	}
	if strings.TrimSpace(in.WebhookToken) == "" {
		return ToolResult{}, nil, errors.New("discord: webhook_token is required")
	}
	return c.execute(ctx, SlugUpdateOriginalWebhookMessage, in)
}

// UpdateSelfVoiceStateParams holds input parameters for [BotClient.UpdateSelfVoiceState] (DISCORDBOT_UPDATE_SELF_VOICE_STATE).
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

// UpdateSelfVoiceState executes DISCORDBOT_UPDATE_SELF_VOICE_STATE (Update own voice state).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) UpdateSelfVoiceState(ctx context.Context, in UpdateSelfVoiceStateParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugUpdateSelfVoiceState, in)
}

// UpdateVoiceStateParams holds input parameters for [BotClient.UpdateVoiceState] (DISCORDBOT_UPDATE_VOICE_STATE).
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

// UpdateVoiceState executes DISCORDBOT_UPDATE_VOICE_STATE (Update user voice state).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) UpdateVoiceState(ctx context.Context, in UpdateVoiceStateParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("discord: user_id is required")
	}
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugUpdateVoiceState, in)
}

// UpdateWebhookParams holds input parameters for [BotClient.UpdateWebhook] (DISCORDBOT_UPDATE_WEBHOOK).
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

// UpdateWebhook executes DISCORDBOT_UPDATE_WEBHOOK (Update webhook details).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) UpdateWebhook(ctx context.Context, in UpdateWebhookParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.WebhookID) == "" {
		return ToolResult{}, nil, errors.New("discord: webhook_id is required")
	}
	return c.execute(ctx, SlugUpdateWebhook, in)
}

// UpdateWebhookByTokenParams holds input parameters for [BotClient.UpdateWebhookByToken] (DISCORDBOT_UPDATE_WEBHOOK_BY_TOKEN).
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

// UpdateWebhookByToken executes DISCORDBOT_UPDATE_WEBHOOK_BY_TOKEN (Update webhook by token).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) UpdateWebhookByToken(ctx context.Context, in UpdateWebhookByTokenParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.WebhookID) == "" {
		return ToolResult{}, nil, errors.New("discord: webhook_id is required")
	}
	if strings.TrimSpace(in.WebhookToken) == "" {
		return ToolResult{}, nil, errors.New("discord: webhook_token is required")
	}
	return c.execute(ctx, SlugUpdateWebhookByToken, in)
}

// UpdateWebhookMessageParams holds input parameters for [BotClient.UpdateWebhookMessage] (DISCORDBOT_UPDATE_WEBHOOK_MESSAGE).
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

// UpdateWebhookMessage executes DISCORDBOT_UPDATE_WEBHOOK_MESSAGE (Update webhook message).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *BotClient) UpdateWebhookMessage(ctx context.Context, in UpdateWebhookMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.MessageID) == "" {
		return ToolResult{}, nil, errors.New("discord: message_id is required")
	}
	if strings.TrimSpace(in.WebhookID) == "" {
		return ToolResult{}, nil, errors.New("discord: webhook_id is required")
	}
	if strings.TrimSpace(in.WebhookToken) == "" {
		return ToolResult{}, nil, errors.New("discord: webhook_token is required")
	}
	return c.execute(ctx, SlugUpdateWebhookMessage, in)
}
