# Lista de ferramentas do toolkit Slack (176 ações)

Referência das 176 ferramentas do toolkit Slack na Composio cobertas pelo pacote `slack`.

- **Fonte oficial**: <https://docs.composio.dev/toolkits/slack>
- **Versão fixada padrão (`DefaultVersion`)**: `20261211_01`
- **Data da conferência**: 01/01/2027

| Método Go | Slug Composio | Categoria | Observação |
| --- | --- | --- | --- |
| `APITest` | `SLACK_API_TEST` | Autenticação e Workspace | Leitura |
| `AddCallParticipants` | `SLACK_ADD_CALL_PARTICIPANTS` | Chamadas | Escrita, sem retry |
| `AddChannelBookmark` | `SLACK_ADD_CHANNEL_BOOKMARK` | Canais | Escrita, sem retry |
| `AddEmoji` | `SLACK_ADD_EMOJI` | Administração Enterprise | Escrita, sem retry |
| `AddEmojiAlias` | `SLACK_ADD_EMOJI_ALIAS` | Administração Enterprise | Escrita, sem retry |
| `AddEnterpriseUserToWorkspace` | `SLACK_ADD_ENTERPRISE_USER_TO_WORKSPACE` | Administração Enterprise | Escrita, sem retry |
| `AddReaction` | `SLACK_ADD_REACTION_TO_AN_ITEM` | Reações e Pins | Escrita, sem retry |
| `AddRemoteFile` | `SLACK_ADD_REMOTE_FILE` | Arquivos | Escrita, sem retry |
| `AddStar` | `SLACK_ADD_STAR` | Reações e Pins | Escrita, sem retry |
| `ArchiveConversation` | `SLACK_ARCHIVE_CONVERSATION` | Canais | Escrita, sem retry |
| `CloseDM` | `SLACK_CLOSE_DM` | Canais | Escrita, sem retry |
| `CompleteExternalFileUpload` | `SLACK_COMPLETE_EXTERNAL_FILE_UPLOAD` | Arquivos | Escrita irreversível, sem retry |
| `ConvertChannelToPrivate` | `SLACK_CONVERT_CHANNEL_TO_PRIVATE` | Administração Enterprise | Escrita irreversível, sem retry |
| `CreateCanvas` | `SLACK_CREATE_CANVAS` | Canvases | Escrita, sem retry |
| `CreateChannel` | `SLACK_CREATE_CHANNEL` | Canais | Escrita, sem retry |
| `CreateChannelCanvas` | `SLACK_CREATE_CHANNEL_CANVAS` | Canvases | Escrita, sem retry |
| `CreateEnterpriseChannel` | `SLACK_CREATE_CHANNEL_BASED_CONVERSATION` | Administração Enterprise | Escrita, sem retry |
| `CreateEnterpriseTeam` | `SLACK_CREATE_ENTERPRISE_TEAM` | Administração Enterprise | Escrita, sem retry |
| `CreateReminder` | `SLACK_CREATE_A_REMINDER` | Lembretes | Escrita, sem retry |
| `CreateSlackList` | `SLACK_CREATE_SLACK_LIST` | Listas | Escrita, sem retry |
| `CreateSlackListItem` | `SLACK_CREATE_SLACK_LIST_ITEM` | Listas | Escrita, sem retry |
| `CreateUserGroup` | `SLACK_CREATE_USER_GROUP` | Grupos de Usuários | Escrita, sem retry |
| `CustomizeURLUnfurl` | `SLACK_CUSTOMIZE_URL_UNFURL` | Mensagens | Escrita, sem retry |
| `DeleteCanvas` | `SLACK_DELETE_CANVAS` | Canvases | Exclusão definitiva, sem retry |
| `DeleteChannel` | `SLACK_DELETE_CHANNEL` | Administração Enterprise | Exclusão definitiva, sem retry |
| `DeleteFile` | `SLACK_DELETE_FILE` | Arquivos | Exclusão definitiva, sem retry |
| `DeleteFileComment` | `SLACK_DELETE_FILE_COMMENT` | Arquivos | Exclusão definitiva, sem retry |
| `DeleteMessage` | `SLACK_DELETES_A_MESSAGE_FROM_A_CHAT` | Mensagens | Exclusão definitiva, sem retry |
| `DeleteMultipleSlackListItems` | `SLACK_DELETE_MULTIPLE_SLACK_LIST_ITEMS` | Listas | Exclusão definitiva, sem retry |
| `DeleteReminder` | `SLACK_DELETE_REMINDER` | Lembretes | Exclusão definitiva, sem retry |
| `DeleteScheduledMessage` | `SLACK_DELETE_SCHEDULED_MESSAGE` | Mensagens | Exclusão definitiva, sem retry |
| `DeleteSlackListAccess` | `SLACK_DELETE_SLACK_LIST_ACCESS` | Listas | Exclusão, sem retry |
| `DeleteSlackListItem` | `SLACK_DELETE_SLACK_LIST_ITEM` | Listas | Exclusão definitiva, sem retry |
| `DeleteUserProfilePhoto` | `SLACK_DELETE_USER_PROFILE_PHOTO` | Usuários | Exclusão definitiva, sem retry |
| `DisableUserGroup` | `SLACK_DISABLE_USER_GROUP` | Grupos de Usuários | Escrita, sem retry |
| `DownloadFile` | `SLACK_DOWNLOAD_SLACK_FILE` | Arquivos | Escrita, sem retry |
| `EditCanvas` | `SLACK_EDIT_CANVAS` | Canvases | Escrita, sem retry |
| `EnableFilePublicSharing` | `SLACK_ENABLE_PUBLIC_SHARING_OF_A_FILE` | Arquivos | Escrita, sem retry |
| `EnableUserGroup` | `SLACK_ENABLE_USER_GROUP` | Grupos de Usuários | Escrita, sem retry |
| `EndCall` | `SLACK_END_CALL` | Chamadas | Escrita irreversível, sem retry |
| `EndDND` | `SLACK_END_DND` | Usuários | Escrita, sem retry |
| `EndSnooze` | `SLACK_END_SNOOZE` | Usuários | Escrita, sem retry |
| `FetchConversationHistory` | `SLACK_FETCH_CONVERSATION_HISTORY` | Mensagens | Leitura |
| `FetchItemReactions` | `SLACK_FETCH_ITEM_REACTIONS` | Reações e Pins | Leitura |
| `FetchTeamInfo` | `SLACK_FETCH_TEAM_INFO` | Autenticação e Workspace | Leitura |
| `FetchThreadReplies` | `SLACK_FETCH_MESSAGE_THREAD_FROM_A_CONVERSATION` | Mensagens | Leitura |
| `FindChannels` | `SLACK_FIND_CHANNELS` | Canais | Leitura |
| `FindUserByEmail` | `SLACK_FIND_USER_BY_EMAIL_ADDRESS` | Usuários | Leitura |
| `FindUsers` | `SLACK_FIND_USERS` | Usuários | Leitura |
| `GetAppPermissionScopes` | `SLACK_GET_APP_PERMISSION_SCOPES` | Autenticação e Workspace | `Deprecated`, prefira `TestAuth`; Leitura |
| `GetAuditActionTypes` | `SLACK_GET_AUDIT_ACTION_TYPES` | Administração Enterprise | Leitura |
| `GetAuditSchemas` | `SLACK_GET_AUDIT_SCHEMAS` | Administração Enterprise | Leitura |
| `GetBotUser` | `SLACK_GET_BOT_USER` | Usuários | Leitura |
| `GetCallInfo` | `SLACK_GET_CALL_INFO` | Chamadas | Leitura |
| `GetCanvasContent` | `SLACK_GET_CANVAS_CONTENT` | Canvases | Leitura |
| `GetCanvasLegacy` | `SLACK_GET_CANVAS` | Canvases | `Deprecated`, prefira `GetCanvasContent`; Leitura |
| `GetChannelPreferences` | `SLACK_GET_CHANNEL_CONVERSATION_PREFERENCES` | Administração Enterprise | Leitura |
| `GetChannelWorkspaceConnections` | `SLACK_GET_WORKSPACE_CONNECTIONS_FOR_CHANNEL` | Administração Enterprise | Leitura |
| `GetConversationInfo` | `SLACK_RETRIEVE_CONVERSATION_INFORMATION` | Canais | Leitura |
| `GetFileInfo` | `SLACK_RETRIEVE_DETAILED_INFORMATION_ABOUT_A_FILE` | Arquivos | Leitura |
| `GetMessagePermalink` | `SLACK_RETRIEVE_MESSAGE_PERMALINK_URL` | Mensagens | Leitura |
| `GetReminder` | `SLACK_GET_REMINDER` | Lembretes | Leitura |
| `GetRemoteFile` | `SLACK_GET_REMOTE_FILE` | Arquivos | Leitura |
| `GetSCIMConfig` | `SLACK_SCIM_GET_CONFIG` | Administração Enterprise | Leitura |
| `GetSearchCapabilities` | `SLACK_ASSISTANT_SEARCH_INFO` | Busca | Leitura |
| `GetSlackListItem` | `SLACK_GET_SLACK_LIST_ITEM` | Listas | Leitura |
| `GetTeamProfile` | `SLACK_GET_TEAM_PROFILE` | Autenticação e Workspace | Leitura |
| `GetUnreadMessagesFromUser` | `SLACK_GET_UNREAD_MESSAGES_FROM_USER` | Mensagens | Leitura |
| `GetUserDNDStatus` | `SLACK_RETRIEVE_CURRENT_USER_DND_STATUS` | Usuários | Leitura |
| `GetUserIdentity` | `SLACK_RETRIEVE_A_USER_S_IDENTITY_DETAILS` | Autenticação e Workspace | Leitura |
| `GetUserInfo` | `SLACK_RETRIEVE_DETAILED_USER_INFORMATION` | Usuários | Leitura |
| `GetUserPresence` | `SLACK_GET_USER_PRESENCE` | Usuários | Leitura |
| `GetUserProfile` | `SLACK_RETRIEVE_USER_PROFILE_INFORMATION` | Usuários | Leitura |
| `GetUsersDNDStatus` | `SLACK_GET_USER_DND_STATUS` | Usuários | Leitura |
| `GetWorkspaceSettings` | `SLACK_GET_WORKSPACE_SETTINGS` | Administração Enterprise | Leitura |
| `InviteUserToWorkspace` | `SLACK_INVITE_USER_TO_WORKSPACE` | Administração Enterprise | Escrita irreversível, sem retry |
| `InviteUsersToChannel` | `SLACK_INVITE_USERS_TO_A_SLACK_CHANNEL` | Canais | Escrita, sem retry |
| `InviteUsersToEnterpriseChannel` | `SLACK_INVITE_USER_TO_CHANNEL` | Administração Enterprise | Escrita, sem retry |
| `JoinConversation` | `SLACK_JOIN_AN_EXISTING_CONVERSATION` | Canais | Escrita, sem retry |
| `LeaveConversation` | `SLACK_LEAVE_CONVERSATION` | Canais | Escrita, sem retry |
| `LeaveConversationLegacy` | `SLACK_LEAVE_A_CONVERSATION` | Canais | Escrita, sem retry |
| `ListAdminAppRequests` | `SLACK_LIST_ADMIN_APPS_REQUESTS` | Administração Enterprise | Leitura |
| `ListAdminEmojis` | `SLACK_LIST_ADMIN_EMOJI` | Administração Enterprise | Leitura |
| `ListAllChannels` | `SLACK_LIST_ALL_CHANNELS` | Canais | Leitura |
| `ListAllUsers` | `SLACK_LIST_ALL_USERS` | Usuários | Leitura |
| `ListApprovedAdminApps` | `SLACK_LIST_ADMIN_APPS_APPROVED` | Administração Enterprise | Leitura |
| `ListApprovedInviteRequests` | `SLACK_LIST_APPROVED_WORKSPACE_INVITE_REQUESTS` | Administração Enterprise | Leitura |
| `ListAuthTeams` | `SLACK_LIST_AUTH_TEAMS` | Autenticação e Workspace | Leitura |
| `ListAvailableWorkspaces` | `SLACK_LIST_AVAILABLE_WORKSPACES` | Administração Enterprise | Leitura |
| `ListCanvasesLegacy` | `SLACK_LIST_CANVASES` | Canvases | `Deprecated`; Leitura |
| `ListChannelBookmarks` | `SLACK_LIST_CHANNEL_BOOKMARKS` | Canais | Leitura |
| `ListChannelIDPGroups` | `SLACK_LIST_IDP_GROUPS_LINKED_TO_CHANNEL` | Administração Enterprise | Leitura |
| `ListConversationMembers` | `SLACK_RETRIEVE_CONVERSATION_MEMBERS_LIST` | Canais | Leitura |
| `ListConversations` | `SLACK_LIST_CONVERSATIONS` | Canais | Leitura |
| `ListCustomEmojis` | `SLACK_LIST_CUSTOM_EMOJIS` | Autenticação e Workspace | Leitura |
| `ListDeniedInviteRequests` | `SLACK_LIST_DENIED_WORKSPACE_INVITE_REQUESTS` | Administração Enterprise | Leitura |
| `ListEnterpriseTeams` | `SLACK_LIST_ENTERPRISE_TEAMS` | Administração Enterprise | Leitura |
| `ListFiles` | `SLACK_LIST_FILES_WITH_FILTERS_IN_SLACK` | Arquivos | Leitura |
| `ListPendingInviteRequests` | `SLACK_LIST_PENDING_WORKSPACE_INVITE_REQUESTS` | Administração Enterprise | Leitura |
| `ListPinnedItems` | `SLACK_LIST_PINNED_ITEMS` | Reações e Pins | Leitura |
| `ListReminders` | `SLACK_LIST_REMINDERS` | Lembretes | Leitura |
| `ListRemoteFiles` | `SLACK_LIST_REMOTE_FILES` | Arquivos | Leitura |
| `ListRestrictedAdminApps` | `SLACK_LIST_RESTRICTED_APPS` | Administração Enterprise | Leitura |
| `ListScheduledMessages` | `SLACK_LIST_SCHEDULED_MESSAGES` | Mensagens | Leitura |
| `ListSlackListItems` | `SLACK_LIST_SLACK_LIST_ITEMS` | Listas | Leitura |
| `ListStarredItems` | `SLACK_LIST_STARRED_ITEMS` | Reações e Pins | Leitura |
| `ListUnreadChannelMessages` | `SLACK_LIST_UNREAD_CHANNEL_MESSAGES` | Mensagens | Leitura |
| `ListUserGroupMembers` | `SLACK_LIST_USER_GROUP_MEMBERS` | Grupos de Usuários | Leitura |
| `ListUserGroups` | `SLACK_LIST_USER_GROUPS` | Grupos de Usuários | Leitura |
| `ListUserReactions` | `SLACK_LIST_USER_REACTIONS` | Reações e Pins | Leitura |
| `ListWorkspaceAdmins` | `SLACK_LIST_WORKSPACE_ADMINS` | Administração Enterprise | Leitura |
| `ListWorkspaceOwners` | `SLACK_LIST_WORKSPACE_OWNERS` | Administração Enterprise | Leitura |
| `ListWorkspaceUsers` | `SLACK_LIST_WORKSPACE_USERS` | Administração Enterprise | Leitura |
| `LookupCanvasSections` | `SLACK_LOOKUP_CANVAS_SECTIONS` | Canvases | Leitura |
| `OpenDM` | `SLACK_OPEN_DM` | Canais | Escrita, sem retry |
| `PinItem` | `SLACK_PIN_ITEM` | Reações e Pins | Escrita, sem retry |
| `RTMConnect` | `SLACK_RTM_CONNECT` | Tempo Real | Leitura |
| `RTMStartLegacy` | `SLACK_RTM_START` | Tempo Real | `Deprecated`, prefira `RTMConnect`; Leitura |
| `ReadAuditLogs` | `SLACK_READ_AUDIT_LOGS` | Administração Enterprise | Leitura |
| `RemoveCallParticipants` | `SLACK_REMOVE_CALL_PARTICIPANTS` | Chamadas | Escrita, sem retry |
| `RemoveEmoji` | `SLACK_REMOVE_EMOJI` | Administração Enterprise | Exclusão definitiva, sem retry |
| `RemoveReaction` | `SLACK_REMOVE_REACTION_FROM_ITEM` | Reações e Pins | Exclusão, sem retry |
| `RemoveRemoteFile` | `SLACK_REMOVE_REMOTE_FILE` | Arquivos | Exclusão definitiva, sem retry |
| `RemoveStar` | `SLACK_REMOVE_STAR` | Reações e Pins | Exclusão, sem retry |
| `RemoveUserFromConversation` | `SLACK_REMOVE_USER_FROM_CONVERSATION` | Canais | Escrita, sem retry |
| `RemoveUserFromWorkspace` | `SLACK_REMOVE_USER_FROM_WORKSPACE` | Administração Enterprise | Exclusão definitiva, sem retry |
| `RenameConversation` | `SLACK_RENAME_CONVERSATION` | Canais | Escrita, sem retry |
| `RenameEmoji` | `SLACK_RENAME_EMOJI` | Administração Enterprise | Escrita, sem retry |
| `ReserveFileUpload` | `SLACK_RESERVE_FILE_UPLOAD` | Arquivos | Escrita, sem retry |
| `ResetUserSessions` | `SLACK_RESET_USER_SESSIONS` | Administração Enterprise | Escrita irreversível, sem retry |
| `RestrictAppInstallation` | `SLACK_RESTRICT_APP_INSTALLATION` | Administração Enterprise | Escrita, sem retry |
| `RevokeFilePublicSharing` | `SLACK_REVOKE_FILE_PUBLIC_SHARING` | Arquivos | Escrita, sem retry |
| `ScheduleMessage` | `SLACK_SCHEDULE_MESSAGE` | Mensagens | Escrita irreversível, sem retry |
| `SearchAll` | `SLACK_SEARCH_ALL` | Busca | Leitura |
| `SearchContext` | `SLACK_ASSISTANT_SEARCH_CONTEXT` | Busca | Leitura |
| `SearchEnterpriseChannels` | `SLACK_ADMIN_CONVERSATIONS_SEARCH` | Administração Enterprise | Leitura |
| `SearchFiles` | `SLACK_SEARCH_FILES` | Busca | Leitura |
| `SearchMessages` | `SLACK_SEARCH_MESSAGES` | Busca | Leitura |
| `SendEphemeralMessage` | `SLACK_SEND_EPHEMERAL_MESSAGE` | Mensagens | Escrita irreversível, sem retry |
| `SendMeMessage` | `SLACK_SEND_ME_MESSAGE` | Mensagens | Escrita irreversível, sem retry |
| `SendMessage` | `SLACK_SEND_MESSAGE` | Mensagens | Escrita irreversível, sem retry |
| `SendMessageLegacy` | `SLACK_CHAT_POST_MESSAGE` | Mensagens | `Deprecated`, prefira `SendMessage`; Escrita irreversível, sem retry |
| `SetAdminUser` | `SLACK_SET_ADMIN_USER` | Administração Enterprise | Escrita irreversível, sem retry |
| `SetCanvasAccess` | `SLACK_SET_CANVAS_ACCESS` | Canvases | Escrita, sem retry |
| `SetChannelWorkspaces` | `SLACK_SET_WORKSPACES_FOR_CHANNEL` | Administração Enterprise | Escrita, sem retry |
| `SetConversationPrefs` | `SLACK_SET_CONVERSATION_PREFS` | Administração Enterprise | Escrita, sem retry |
| `SetConversationPurpose` | `SLACK_SET_CONVERSATION_PURPOSE` | Canais | Escrita, sem retry |
| `SetConversationTopic` | `SLACK_SET_THE_TOPIC_OF_A_CONVERSATION` | Canais | Escrita, sem retry |
| `SetDNDDuration` | `SLACK_SET_DND_DURATION` | Usuários | Escrita, sem retry |
| `SetDefaultChannels` | `SLACK_SET_DEFAULT_CHANNELS` | Administração Enterprise | Escrita, sem retry |
| `SetProfilePhoto` | `SLACK_SET_PROFILE_PHOTO` | Usuários | Escrita, sem retry |
| `SetReadCursor` | `SLACK_SET_READ_CURSOR_IN_A_CONVERSATION` | Canais | Escrita, sem retry |
| `SetSlackListAccess` | `SLACK_SET_SLACK_LIST_ACCESS` | Listas | Escrita, sem retry |
| `SetStatusLegacy` | `SLACK_SET_STATUS` | Usuários | Escrita, sem retry |
| `SetUserActiveLegacy` | `SLACK_SET_USER_ACTIVE` | Usuários | `Deprecated`, prefira `SetUserPresence`; Escrita, sem retry |
| `SetUserPresence` | `SLACK_SET_USER_PRESENCE` | Usuários | Escrita, sem retry |
| `SetUserPresenceLegacy` | `SLACK_MANUALLY_SET_USER_PRESENCE` | Usuários | Escrita, sem retry |
| `SetUserProfile` | `SLACK_SET_USER_PROFILE` | Usuários | Escrita, sem retry |
| `SetWorkspaceDescription` | `SLACK_SET_WORKSPACE_DESCRIPTION` | Administração Enterprise | Escrita, sem retry |
| `SetWorkspaceIcon` | `SLACK_SET_WORKSPACE_ICON` | Administração Enterprise | Escrita, sem retry |
| `SetWorkspaceName` | `SLACK_SET_WORKSPACE_NAME` | Administração Enterprise | Escrita, sem retry |
| `SetWorkspaceOwner` | `SLACK_SET_WORKSPACE_OWNER` | Administração Enterprise | Escrita irreversível, sem retry |
| `ShareRemoteFile` | `SLACK_SHARE_REMOTE_FILE` | Arquivos | Escrita irreversível, sem retry |
| `StartCall` | `SLACK_START_CALL` | Chamadas | Escrita, sem retry |
| `TestAuth` | `SLACK_TEST_AUTH` | Autenticação e Workspace | Leitura |
| `UnarchiveChannel` | `SLACK_UNARCHIVE_CHANNEL` | Canais | Escrita, sem retry |
| `UnpinItem` | `SLACK_UNPIN_ITEM` | Reações e Pins | Exclusão, sem retry |
| `UpdateCallInfo` | `SLACK_UPDATE_CALL_INFO` | Chamadas | Escrita, sem retry |
| `UpdateMessage` | `SLACK_UPDATES_A_SLACK_MESSAGE` | Mensagens | Escrita, sem retry |
| `UpdateRemoteFile` | `SLACK_UPDATE_REMOTE_FILE` | Arquivos | Escrita, sem retry |
| `UpdateSlackList` | `SLACK_UPDATE_SLACK_LIST` | Listas | Escrita, sem retry |
| `UpdateSlackListItem` | `SLACK_UPDATE_SLACK_LIST_ITEM` | Listas | Escrita, sem retry |
| `UpdateUserGroup` | `SLACK_UPDATE_USER_GROUP` | Grupos de Usuários | Escrita, sem retry |
| `UpdateUserGroupMembers` | `SLACK_UPDATE_USER_GROUP_MEMBERS` | Grupos de Usuários | Escrita, sem retry |
| `UploadFile` | `SLACK_UPLOAD_OR_CREATE_A_FILE_IN_SLACK` | Arquivos | Escrita irreversível, sem retry |
| `WhoAmI` | `SLACK_WHO_AM_I` | Autenticação e Workspace | Leitura |
