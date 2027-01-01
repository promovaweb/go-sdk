# Ferramentas dos toolkits Discord (`discordbot` e `discord`)

Este pacote cobre os dois toolkits oficiais do Discord na Composio (`20261116_00`):

- **`*BotClient` (`discordbot`)**: **169 ferramentas** (12 obsoletas) para operar um bot instalado no servidor (mensagens, embeds, threads, DMs, histórico, canais, cargos, eventos, moderação e webhooks).
- **`*UserClient` (`discord`)**: **28 ferramentas** (5 obsoletas) + **1 gatilho** (`TriggerNewMessage = "DISCORD_NEW_MESSAGE_TRIGGER"`) para identidade OAuth2 do usuário, lista de servidores do usuário, conexões externas e permissões.

## Bot (`*BotClient` — toolkit `discordbot`)

Referência das 169 ferramentas do toolkit Discord Bot na Composio cobertas pelo pacote `discord`.

- **Fonte oficial**: <https://docs.composio.dev/toolkits/discordbot>
- **Versão fixada padrão (`DefaultVersion`)**: `20261116_00`
- **Data da conferência**: 01/01/2027

| Método Go | Slug Composio | Categoria | Observação |
| --- | --- | --- | --- |
| `AddGroupDMUser` | `DISCORDBOT_ADD_GROUP_DM_USER` | Mensagens Diretas | `Deprecated`; Escrita, sem retry |
| `AddGuildMember` | `DISCORDBOT_ADD_GUILD_MEMBER` | Membros e Cargos | Escrita, sem retry |
| `AddGuildMemberRole` | `DISCORDBOT_ADD_GUILD_MEMBER_ROLE` | Membros e Cargos | Escrita, sem retry |
| `AddMyMessageReaction` | `DISCORDBOT_ADD_MY_MESSAGE_REACTION` | Mensagens | Escrita, sem retry |
| `AddThreadMember` | `DISCORDBOT_ADD_THREAD_MEMBER` | Tópicos (Threads) | Escrita, sem retry |
| `BanUserFromGuild` | `DISCORDBOT_BAN_USER_FROM_GUILD` | Moderação e Auditoria | Exclusão definitiva, sem retry |
| `BulkBanUsersFromGuild` | `DISCORDBOT_BULK_BAN_USERS_FROM_GUILD` | Moderação e Auditoria | Exclusão definitiva, sem retry |
| `BulkDeleteMessages` | `DISCORDBOT_BULK_DELETE_MESSAGES` | Mensagens | Exclusão definitiva, sem retry |
| `CreateApplicationCommand` | `DISCORDBOT_CREATE_APPLICATION_COMMAND` | Comandos e Interações | `Deprecated`, prefira `CreateGuildApplicationCommand`; Escrita, sem retry |
| `CreateAutoModerationRule` | `DISCORDBOT_CREATE_AUTO_MODERATION_RULE` | Moderação e Auditoria | Escrita, sem retry |
| `CreateChannelInvite` | `DISCORDBOT_CREATE_CHANNEL_INVITE` | Canais | Escrita, sem retry |
| `CreateDM` | `DISCORDBOT_CREATE_DM` | Mensagens Diretas | Escrita, sem retry |
| `CreateGuild` | `DISCORDBOT_CREATE_GUILD` | Servidores (Guilds) | `Deprecated`, prefira `GetConnectedGuild`; Escrita, sem retry |
| `CreateGuildApplicationCommand` | `DISCORDBOT_CREATE_GUILD_APPLICATION_COMMAND` | Comandos e Interações | Escrita, sem retry |
| `CreateGuildChannel` | `DISCORDBOT_CREATE_GUILD_CHANNEL` | Canais | Escrita, sem retry |
| `CreateGuildEmoji` | `DISCORDBOT_CREATE_GUILD_EMOJI` | Emojis e Stickers | Escrita, sem retry |
| `CreateGuildFromTemplate` | `DISCORDBOT_CREATE_GUILD_FROM_TEMPLATE` | Servidores (Guilds) | `Deprecated`, prefira `GetConnectedGuild`; Escrita, sem retry |
| `CreateGuildRole` | `DISCORDBOT_CREATE_GUILD_ROLE` | Membros e Cargos | Escrita, sem retry |
| `CreateGuildScheduledEvent` | `DISCORDBOT_CREATE_GUILD_SCHEDULED_EVENT` | Eventos Agendados | Escrita, sem retry |
| `CreateGuildSticker` | `DISCORDBOT_CREATE_GUILD_STICKER` | Emojis e Stickers | Escrita, sem retry |
| `CreateGuildTemplate` | `DISCORDBOT_CREATE_GUILD_TEMPLATE` | Servidores (Guilds) | Escrita, sem retry |
| `CreateInteractionResponse` | `DISCORDBOT_CREATE_INTERACTION_RESPONSE` | Comandos e Interações | Escrita irreversível, sem retry |
| `CreateMessage` | `DISCORDBOT_CREATE_MESSAGE` | Mensagens | Escrita irreversível, sem retry |
| `CreateStageInstance` | `DISCORDBOT_CREATE_STAGE_INSTANCE` | Canais | Escrita, sem retry |
| `CreateThread` | `DISCORDBOT_CREATE_THREAD` | Tópicos (Threads) | Escrita, sem retry |
| `CreateThreadFromMessage` | `DISCORDBOT_CREATE_THREAD_FROM_MESSAGE` | Mensagens | Escrita, sem retry |
| `CreateWebhook` | `DISCORDBOT_CREATE_WEBHOOK` | Webhooks | Escrita, sem retry |
| `CrosspostMessage` | `DISCORDBOT_CROSSPOST_MESSAGE` | Mensagens | Escrita irreversível, sem retry |
| `DeleteAllMessageReactions` | `DISCORDBOT_DELETE_ALL_MESSAGE_REACTIONS` | Mensagens | Exclusão definitiva, sem retry |
| `DeleteAllMessageReactionsByEmoji` | `DISCORDBOT_DELETE_ALL_MESSAGE_REACTIONS_BY_EMOJI` | Mensagens | Exclusão definitiva, sem retry |
| `DeleteApplicationCommand` | `DISCORDBOT_DELETE_APPLICATION_COMMAND` | Comandos e Interações | `Deprecated`, prefira `DeleteGuildApplicationCommand`; Exclusão definitiva, sem retry |
| `DeleteAutoModerationRule` | `DISCORDBOT_DELETE_AUTO_MODERATION_RULE` | Moderação e Auditoria | Exclusão definitiva, sem retry |
| `DeleteChannel` | `DISCORDBOT_DELETE_CHANNEL` | Canais | Exclusão definitiva, sem retry |
| `DeleteChannelPermissionOverwrite` | `DISCORDBOT_DELETE_CHANNEL_PERMISSION_OVERWRITE` | Canais | Exclusão definitiva, sem retry |
| `DeleteGroupDMUser` | `DISCORDBOT_DELETE_GROUP_DM_USER` | Mensagens Diretas | `Deprecated`; Exclusão definitiva, sem retry |
| `DeleteGuild` | `DISCORDBOT_DELETE_GUILD` | Servidores (Guilds) | Exclusão definitiva, sem retry |
| `DeleteGuildApplicationCommand` | `DISCORDBOT_DELETE_GUILD_APPLICATION_COMMAND` | Comandos e Interações | Exclusão definitiva, sem retry |
| `DeleteGuildEmoji` | `DISCORDBOT_DELETE_GUILD_EMOJI` | Emojis e Stickers | Exclusão definitiva, sem retry |
| `DeleteGuildIntegration` | `DISCORDBOT_DELETE_GUILD_INTEGRATION` | Servidores (Guilds) | Exclusão definitiva, sem retry |
| `DeleteGuildMember` | `DISCORDBOT_DELETE_GUILD_MEMBER` | Membros e Cargos | Exclusão definitiva, sem retry |
| `DeleteGuildMemberRole` | `DISCORDBOT_DELETE_GUILD_MEMBER_ROLE` | Membros e Cargos | Exclusão, sem retry |
| `DeleteGuildRole` | `DISCORDBOT_DELETE_GUILD_ROLE` | Membros e Cargos | Exclusão definitiva, sem retry |
| `DeleteGuildScheduledEvent` | `DISCORDBOT_DELETE_GUILD_SCHEDULED_EVENT` | Eventos Agendados | Exclusão definitiva, sem retry |
| `DeleteGuildSticker` | `DISCORDBOT_DELETE_GUILD_STICKER` | Emojis e Stickers | Exclusão definitiva, sem retry |
| `DeleteGuildTemplate` | `DISCORDBOT_DELETE_GUILD_TEMPLATE` | Servidores (Guilds) | Exclusão definitiva, sem retry |
| `DeleteMessage` | `DISCORDBOT_DELETE_MESSAGE` | Mensagens | Exclusão definitiva, sem retry |
| `DeleteMyMessageReaction` | `DISCORDBOT_DELETE_MY_MESSAGE_REACTION` | Mensagens | Exclusão, sem retry |
| `DeleteOriginalWebhookMessage` | `DISCORDBOT_DELETE_ORIGINAL_WEBHOOK_MESSAGE` | Mensagens | Exclusão definitiva, sem retry |
| `DeleteStageInstance` | `DISCORDBOT_DELETE_STAGE_INSTANCE` | Canais | Exclusão definitiva, sem retry |
| `DeleteThreadMember` | `DISCORDBOT_DELETE_THREAD_MEMBER` | Tópicos (Threads) | Exclusão, sem retry |
| `DeleteUserMessageReaction` | `DISCORDBOT_DELETE_USER_MESSAGE_REACTION` | Mensagens | Exclusão definitiva, sem retry |
| `DeleteWebhook` | `DISCORDBOT_DELETE_WEBHOOK` | Webhooks | Exclusão definitiva, sem retry |
| `DeleteWebhookByToken` | `DISCORDBOT_DELETE_WEBHOOK_BY_TOKEN` | Webhooks | Exclusão definitiva, sem retry |
| `DeleteWebhookMessage` | `DISCORDBOT_DELETE_WEBHOOK_MESSAGE` | Mensagens | Exclusão definitiva, sem retry |
| `ExecuteGitHubCompatibleWebhook` | `DISCORDBOT_EXECUTE_GITHUB_COMPATIBLE_WEBHOOK` | Webhooks | Escrita irreversível, sem retry |
| `ExecuteSlackCompatibleWebhook` | `DISCORDBOT_EXECUTE_SLACK_COMPATIBLE_WEBHOOK` | Webhooks | Escrita irreversível, sem retry |
| `ExecuteWebhook` | `DISCORDBOT_EXECUTE_WEBHOOK` | Webhooks | Escrita irreversível, sem retry |
| `FollowChannel` | `DISCORDBOT_FOLLOW_CHANNEL` | Canais | Escrita, sem retry |
| `GetActiveGuildThreads` | `DISCORDBOT_GET_ACTIVE_GUILD_THREADS` | Tópicos (Threads) | Leitura |
| `GetApplication` | `DISCORDBOT_GET_APPLICATION` | Usuário e Autenticação | Leitura |
| `GetApplicationCommand` | `DISCORDBOT_GET_APPLICATION_COMMAND` | Comandos e Interações | Leitura |
| `GetApplicationRoleConnectionsMetadata` | `DISCORDBOT_GET_APPLICATION_ROLE_CONNECTIONS_METADATA` | Membros e Cargos | Leitura |
| `GetApplicationUserRoleConnection` | `DISCORDBOT_GET_APPLICATION_USER_ROLE_CONNECTION` | Membros e Cargos | Leitura |
| `GetAutoModerationRule` | `DISCORDBOT_GET_AUTO_MODERATION_RULE` | Moderação e Auditoria | Leitura |
| `GetBotGateway` | `DISCORDBOT_GET_BOT_GATEWAY` | Usuário e Autenticação | Leitura |
| `GetChannel` | `DISCORDBOT_GET_CHANNEL` | Canais | Leitura |
| `GetConnectedGuild` | `DISCORDBOT_GET_CONNECTED_GUILD` | Servidores (Guilds) | Leitura |
| `GetGateway` | `DISCORDBOT_GET_GATEWAY` | Usuário e Autenticação | Leitura |
| `GetGuild` | `DISCORDBOT_GET_GUILD` | Servidores (Guilds) | Leitura |
| `GetGuildApplicationCommand` | `DISCORDBOT_GET_GUILD_APPLICATION_COMMAND` | Comandos e Interações | Leitura |
| `GetGuildApplicationCommandPermissions` | `DISCORDBOT_GET_GUILD_APPLICATION_COMMAND_PERMISSIONS` | Comandos e Interações | Leitura |
| `GetGuildBan` | `DISCORDBOT_GET_GUILD_BAN` | Moderação e Auditoria | Leitura |
| `GetGuildEmoji` | `DISCORDBOT_GET_GUILD_EMOJI` | Emojis e Stickers | Leitura |
| `GetGuildMember` | `DISCORDBOT_GET_GUILD_MEMBER` | Membros e Cargos | Leitura |
| `GetGuildPreview` | `DISCORDBOT_GET_GUILD_PREVIEW` | Servidores (Guilds) | Leitura |
| `GetGuildScheduledEvent` | `DISCORDBOT_GET_GUILD_SCHEDULED_EVENT` | Eventos Agendados | Leitura |
| `GetGuildSticker` | `DISCORDBOT_GET_GUILD_STICKER` | Emojis e Stickers | Leitura |
| `GetGuildTemplate` | `DISCORDBOT_GET_GUILD_TEMPLATE` | Servidores (Guilds) | Leitura |
| `GetGuildVanityURL` | `DISCORDBOT_GET_GUILD_VANITY_URL` | Servidores (Guilds) | Leitura |
| `GetGuildWebhooks` | `DISCORDBOT_GET_GUILD_WEBHOOKS` | Webhooks | Leitura |
| `GetGuildWelcomeScreen` | `DISCORDBOT_GET_GUILD_WELCOME_SCREEN` | Servidores (Guilds) | Leitura |
| `GetGuildWidget` | `DISCORDBOT_GET_GUILD_WIDGET` | Servidores (Guilds) | Leitura |
| `GetGuildWidgetPNG` | `DISCORDBOT_GET_GUILD_WIDGET_PNG` | Servidores (Guilds) | Leitura |
| `GetGuildWidgetSettings` | `DISCORDBOT_GET_GUILD_WIDGET_SETTINGS` | Servidores (Guilds) | Leitura |
| `GetGuildsOnboarding` | `DISCORDBOT_GET_GUILDS_ONBOARDING` | Servidores (Guilds) | Leitura |
| `GetMessage` | `DISCORDBOT_GET_MESSAGE` | Mensagens | Leitura |
| `GetMyApplication` | `DISCORDBOT_GET_MY_APPLICATION` | Usuário e Autenticação | Leitura |
| `GetMyOAuth2Application` | `DISCORDBOT_GET_MY_OAUTH2_APPLICATION` | Usuário e Autenticação | Leitura |
| `GetOriginalWebhookMessage` | `DISCORDBOT_GET_ORIGINAL_WEBHOOK_MESSAGE` | Mensagens | Leitura |
| `GetPublicKeys` | `DISCORDBOT_GET_PUBLIC_KEYS` | Usuário e Autenticação | Leitura |
| `GetStageInstance` | `DISCORDBOT_GET_STAGE_INSTANCE` | Canais | Leitura |
| `GetSticker` | `DISCORDBOT_GET_STICKER` | Emojis e Stickers | Leitura |
| `GetThreadMember` | `DISCORDBOT_GET_THREAD_MEMBER` | Tópicos (Threads) | Leitura |
| `GetUser` | `DISCORDBOT_GET_USER` | Usuário e Autenticação | Leitura |
| `GetWebhook` | `DISCORDBOT_GET_WEBHOOK` | Webhooks | Leitura |
| `GetWebhookByToken` | `DISCORDBOT_GET_WEBHOOK_BY_TOKEN` | Webhooks | Leitura |
| `GetWebhookMessage` | `DISCORDBOT_GET_WEBHOOK_MESSAGE` | Mensagens | Leitura |
| `InviteResolve` | `DISCORDBOT_INVITE_RESOLVE` | Convites | Leitura |
| `InviteRevoke` | `DISCORDBOT_INVITE_REVOKE` | Convites | Exclusão definitiva, sem retry |
| `JoinThread` | `DISCORDBOT_JOIN_THREAD` | Tópicos (Threads) | Escrita, sem retry |
| `LeaveGuild` | `DISCORDBOT_LEAVE_GUILD` | Servidores (Guilds) | Exclusão definitiva, sem retry |
| `LeaveThread` | `DISCORDBOT_LEAVE_THREAD` | Tópicos (Threads) | Exclusão definitiva, sem retry |
| `ListApplicationCommands` | `DISCORDBOT_LIST_APPLICATION_COMMANDS` | Comandos e Interações | Leitura |
| `ListAutoModerationRules` | `DISCORDBOT_LIST_AUTO_MODERATION_RULES` | Moderação e Auditoria | Leitura |
| `ListChannelInvites` | `DISCORDBOT_LIST_CHANNEL_INVITES` | Canais | Leitura |
| `ListChannelWebhooks` | `DISCORDBOT_LIST_CHANNEL_WEBHOOKS` | Webhooks | Leitura |
| `ListGuildApplicationCommandPermissions` | `DISCORDBOT_LIST_GUILD_APPLICATION_COMMAND_PERMISSIONS` | Comandos e Interações | Leitura |
| `ListGuildApplicationCommands` | `DISCORDBOT_LIST_GUILD_APPLICATION_COMMANDS` | Comandos e Interações | Leitura |
| `ListGuildAuditLogEntries` | `DISCORDBOT_LIST_GUILD_AUDIT_LOG_ENTRIES` | Moderação e Auditoria | Leitura |
| `ListGuildBans` | `DISCORDBOT_LIST_GUILD_BANS` | Moderação e Auditoria | Leitura |
| `ListGuildChannels` | `DISCORDBOT_LIST_GUILD_CHANNELS` | Canais | Leitura |
| `ListGuildEmojis` | `DISCORDBOT_LIST_GUILD_EMOJIS` | Emojis e Stickers | Leitura |
| `ListGuildIntegrations` | `DISCORDBOT_LIST_GUILD_INTEGRATIONS` | Servidores (Guilds) | Leitura |
| `ListGuildInvites` | `DISCORDBOT_LIST_GUILD_INVITES` | Convites | Leitura |
| `ListGuildMembers` | `DISCORDBOT_LIST_GUILD_MEMBERS` | Membros e Cargos | Leitura |
| `ListGuildRoles` | `DISCORDBOT_LIST_GUILD_ROLES` | Membros e Cargos | Leitura |
| `ListGuildScheduledEventUsers` | `DISCORDBOT_LIST_GUILD_SCHEDULED_EVENT_USERS` | Eventos Agendados | Leitura |
| `ListGuildScheduledEvents` | `DISCORDBOT_LIST_GUILD_SCHEDULED_EVENTS` | Eventos Agendados | Leitura |
| `ListGuildStickers` | `DISCORDBOT_LIST_GUILD_STICKERS` | Emojis e Stickers | Leitura |
| `ListGuildTemplates` | `DISCORDBOT_LIST_GUILD_TEMPLATES` | Servidores (Guilds) | Leitura |
| `ListGuildVoiceRegions` | `DISCORDBOT_LIST_GUILD_VOICE_REGIONS` | Servidores (Guilds) | Leitura |
| `ListMessageReactionsByEmoji` | `DISCORDBOT_LIST_MESSAGE_REACTIONS_BY_EMOJI` | Mensagens | Leitura |
| `ListMessages` | `DISCORDBOT_LIST_MESSAGES` | Mensagens | Leitura |
| `ListMyGuilds` | `DISCORDBOT_LIST_MY_GUILDS` | Servidores (Guilds) | `Deprecated`, prefira `GetConnectedGuild`; Leitura |
| `ListMyPrivateArchivedThreads` | `DISCORDBOT_LIST_MY_PRIVATE_ARCHIVED_THREADS` | Tópicos (Threads) | Leitura |
| `ListPinnedMessages` | `DISCORDBOT_LIST_PINNED_MESSAGES` | Mensagens | Leitura |
| `ListPrivateArchivedThreads` | `DISCORDBOT_LIST_PRIVATE_ARCHIVED_THREADS` | Tópicos (Threads) | Leitura |
| `ListPublicArchivedThreads` | `DISCORDBOT_LIST_PUBLIC_ARCHIVED_THREADS` | Tópicos (Threads) | Leitura |
| `ListStickerPacks` | `DISCORDBOT_LIST_STICKER_PACKS` | Emojis e Stickers | Leitura |
| `ListThreadMembers` | `DISCORDBOT_LIST_THREAD_MEMBERS` | Tópicos (Threads) | Leitura |
| `ListVoiceRegions` | `DISCORDBOT_LIST_VOICE_REGIONS` | Servidores (Guilds) | Leitura |
| `PinMessage` | `DISCORDBOT_PIN_MESSAGE` | Mensagens | Escrita, sem retry |
| `PreviewPruneGuild` | `DISCORDBOT_PREVIEW_PRUNE_GUILD` | Moderação e Auditoria | Leitura |
| `PruneGuild` | `DISCORDBOT_PRUNE_GUILD` | Moderação e Auditoria | Exclusão definitiva, sem retry |
| `PutGuildsOnboarding` | `DISCORDBOT_PUT_GUILDS_ONBOARDING` | Servidores (Guilds) | Escrita, sem retry |
| `ReorderGuildRoles` | `DISCORDBOT_REORDER_GUILD_ROLES` | Membros e Cargos | Escrita, sem retry |
| `SearchGuildMembers` | `DISCORDBOT_SEARCH_GUILD_MEMBERS` | Membros e Cargos | Leitura |
| `SearchGuildMessages` | `DISCORDBOT_SEARCH_GUILD_MESSAGES` | Mensagens | Leitura |
| `SetChannelPermissionOverwrite` | `DISCORDBOT_SET_CHANNEL_PERMISSION_OVERWRITE` | Canais | Escrita, sem retry |
| `SyncGuildTemplate` | `DISCORDBOT_SYNC_GUILD_TEMPLATE` | Servidores (Guilds) | Escrita, sem retry |
| `TestAuth` | `DISCORDBOT_TEST_AUTH` | Usuário e Autenticação | Leitura |
| `TriggerTypingIndicator` | `DISCORDBOT_TRIGGER_TYPING_INDICATOR` | Mensagens | Escrita, sem retry |
| `UnbanUserFromGuild` | `DISCORDBOT_UNBAN_USER_FROM_GUILD` | Moderação e Auditoria | Exclusão, sem retry |
| `UnpinMessage` | `DISCORDBOT_UNPIN_MESSAGE` | Mensagens | Escrita, sem retry |
| `UpdateApplication` | `DISCORDBOT_UPDATE_APPLICATION` | Usuário e Autenticação | `Deprecated`; Escrita, sem retry |
| `UpdateApplicationCommand` | `DISCORDBOT_UPDATE_APPLICATION_COMMAND` | Comandos e Interações | `Deprecated`, prefira `UpdateGuildApplicationCommand`; Escrita, sem retry |
| `UpdateApplicationUserRoleConnection` | `DISCORDBOT_UPDATE_APPLICATION_USER_ROLE_CONNECTION` | Membros e Cargos | `Deprecated`; Escrita, sem retry |
| `UpdateAutoModerationRule` | `DISCORDBOT_UPDATE_AUTO_MODERATION_RULE` | Moderação e Auditoria | Escrita, sem retry |
| `UpdateChannel` | `DISCORDBOT_UPDATE_CHANNEL` | Canais | Escrita, sem retry |
| `UpdateGuild` | `DISCORDBOT_UPDATE_GUILD` | Servidores (Guilds) | Escrita, sem retry |
| `UpdateGuildApplicationCommand` | `DISCORDBOT_UPDATE_GUILD_APPLICATION_COMMAND` | Comandos e Interações | Escrita, sem retry |
| `UpdateGuildEmoji` | `DISCORDBOT_UPDATE_GUILD_EMOJI` | Emojis e Stickers | Escrita, sem retry |
| `UpdateGuildMember` | `DISCORDBOT_UPDATE_GUILD_MEMBER` | Membros e Cargos | Escrita, sem retry |
| `UpdateGuildRole` | `DISCORDBOT_UPDATE_GUILD_ROLE` | Membros e Cargos | Escrita, sem retry |
| `UpdateGuildScheduledEvent` | `DISCORDBOT_UPDATE_GUILD_SCHEDULED_EVENT` | Eventos Agendados | Escrita, sem retry |
| `UpdateGuildSticker` | `DISCORDBOT_UPDATE_GUILD_STICKER` | Emojis e Stickers | Escrita, sem retry |
| `UpdateGuildTemplate` | `DISCORDBOT_UPDATE_GUILD_TEMPLATE` | Servidores (Guilds) | Escrita, sem retry |
| `UpdateGuildWelcomeScreen` | `DISCORDBOT_UPDATE_GUILD_WELCOME_SCREEN` | Servidores (Guilds) | Escrita, sem retry |
| `UpdateGuildWidgetSettings` | `DISCORDBOT_UPDATE_GUILD_WIDGET_SETTINGS` | Servidores (Guilds) | Escrita, sem retry |
| `UpdateMessage` | `DISCORDBOT_UPDATE_MESSAGE` | Mensagens | Escrita, sem retry |
| `UpdateMyApplication` | `DISCORDBOT_UPDATE_MY_APPLICATION` | Usuário e Autenticação | `Deprecated`; Escrita, sem retry |
| `UpdateMyGuildMember` | `DISCORDBOT_UPDATE_MY_GUILD_MEMBER` | Membros e Cargos | Escrita, sem retry |
| `UpdateMyUser` | `DISCORDBOT_UPDATE_MY_USER` | Usuário e Autenticação | `Deprecated`; Escrita, sem retry |
| `UpdateOriginalWebhookMessage` | `DISCORDBOT_UPDATE_ORIGINAL_WEBHOOK_MESSAGE` | Mensagens | Escrita, sem retry |
| `UpdateSelfVoiceState` | `DISCORDBOT_UPDATE_SELF_VOICE_STATE` | Servidores (Guilds) | Escrita, sem retry |
| `UpdateVoiceState` | `DISCORDBOT_UPDATE_VOICE_STATE` | Servidores (Guilds) | Escrita, sem retry |
| `UpdateWebhook` | `DISCORDBOT_UPDATE_WEBHOOK` | Webhooks | Escrita, sem retry |
| `UpdateWebhookByToken` | `DISCORDBOT_UPDATE_WEBHOOK_BY_TOKEN` | Webhooks | Escrita, sem retry |
| `UpdateWebhookMessage` | `DISCORDBOT_UPDATE_WEBHOOK_MESSAGE` | Mensagens | Escrita, sem retry |


## Usuário OAuth2 (`*UserClient` — toolkit `discord`)

Constantes de slug usam o prefixo `SlugUser*` e structs de entrada usam `User*Params` para evitar colisão com `*BotClient`.

Referência das 28 ferramentas do toolkit Discord na Composio cobertas pelo pacote `discord`.

- **Fonte oficial**: <https://docs.composio.dev/toolkits/discord>
- **Versão fixada padrão (`DefaultVersion`)**: `20261116_00`
- **Data da conferência**: 01/01/2027

| Método Go | Slug Composio | Categoria | Observação |
| --- | --- | --- | --- |
| `ConsumeEntitlement` | `DISCORD_CONSUME_ENTITLEMENT` | Assinaturas e Entitlements | `Deprecated`; Escrita irreversível, sem retry |
| `DeleteTestEntitlement` | `DISCORD_DELETE_TEST_ENTITLEMENT` | Assinaturas e Entitlements | `Deprecated`; Exclusão definitiva, sem retry |
| `DeleteUserApplicationRoleConnection` | `DISCORD_DELETE_USER_APPLICATION_ROLE_CONNECTION` | Membros e Cargos | Exclusão definitiva, sem retry |
| `EditApplicationCommandPermissions` | `DISCORD_EDIT_APPLICATION_COMMAND_PERMISSIONS` | Comandos e Interações | Escrita, sem retry |
| `GetApplicationCommandPermissions` | `DISCORD_GET_APPLICATION_COMMAND_PERMISSIONS` | Comandos e Interações | Leitura |
| `GetBatchApplicationCommandPermissions` | `DISCORD_GET_BATCH_APPLICATION_COMMAND_PERMISSIONS` | Comandos e Interações | Leitura |
| `GetCurrentUserApplicationEntitlements` | `DISCORD_GET_CURRENT_USER_APPLICATION_ENTITLEMENTS` | Assinaturas e Entitlements | Leitura |
| `GetGateway` | `DISCORD_GET_GATEWAY` | Usuário e Autenticação | Leitura |
| `GetGuildTemplate` | `DISCORD_GET_GUILD_TEMPLATE` | Servidores (Guilds) | Leitura |
| `GetGuildWidget` | `DISCORD_GET_GUILD_WIDGET` | Servidores (Guilds) | Leitura |
| `GetGuildWidgetPNG` | `DISCORD_GET_GUILD_WIDGET_PNG` | Servidores (Guilds) | Leitura |
| `GetInvite` | `DISCORD_GET_INVITE` | Convites | `Deprecated`, prefira `ResolveInvite`; Leitura |
| `GetMyGuildMember` | `DISCORD_GET_MY_GUILD_MEMBER` | Membros e Cargos | Leitura |
| `GetMyOAuth2Authorization` | `DISCORD_GET_MY_OAUTH2_AUTHORIZATION` | Usuário e Autenticação | Leitura |
| `GetMyUser` | `DISCORD_GET_MY_USER` | Usuário e Autenticação | Leitura |
| `GetOpenIDConnectUserInfo` | `DISCORD_GET_OPENID_CONNECT_USERINFO` | Usuário e Autenticação | Leitura |
| `GetPublicKeys` | `DISCORD_GET_PUBLIC_KEYS` | Usuário e Autenticação | Leitura |
| `GetSKUSubscription` | `DISCORD_GET_SKU_SUBSCRIPTION` | Assinaturas e Entitlements | Leitura |
| `GetUser` | `DISCORD_GET_USER` | Usuário e Autenticação | Leitura |
| `GetUserApplicationRoleConnection` | `DISCORD_GET_USER_APPLICATION_ROLE_CONNECTION` | Membros e Cargos | Leitura |
| `InviteResolve` | `DISCORD_INVITE_RESOLVE` | Convites | Leitura |
| `LeaveGuild` | `DISCORD_LEAVE_GUILD` | Servidores (Guilds) | `Deprecated`, prefira `BotClient.LeaveGuild`; Exclusão definitiva, sem retry |
| `ListMyConnections` | `DISCORD_LIST_MY_CONNECTIONS` | Usuário e Autenticação | Leitura |
| `ListMyGuilds` | `DISCORD_LIST_MY_GUILDS` | Servidores (Guilds) | Leitura |
| `ListSKUSubscriptions` | `DISCORD_LIST_SKU_SUBSCRIPTIONS` | Assinaturas e Entitlements | Leitura |
| `ListStickerPacks` | `DISCORD_LIST_STICKER_PACKS` | Emojis e Stickers | Leitura |
| `ModifyCurrentUser` | `DISCORD_MODIFY_CURRENT_USER` | Usuário e Autenticação | `Deprecated`, prefira `BotClient.UpdateMyUser`; Escrita, sem retry |
| `UpdateUserApplicationRoleConnection` | `DISCORD_UPDATE_USER_APPLICATION_ROLE_CONNECTION` | Membros e Cargos | Escrita, sem retry |
