# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/slack`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 6 pacote(s), 195 tipo(s), 5 função(ões), 204 método(s), 179 constante(s), 8 variável(is)

## Pacote `slack`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/slack"
```

Package slack provides a typed Go client for the Composio Slack
toolkit actions built on top of [github.com/promovaweb/go-sdk/connectors/composio].

A Composio account, API key, and a connected Slack account are required.

# Quick Start

Use [NewClientFromEnv] to create both the Composio base connection and the
Slack client from environment variables, or pass an existing
[*composio.Client] to [NewClient] when sharing one Composio connection
across multiple toolkits.

# Pinned Toolkit Version

By default, every call pins [DefaultVersion] ("20261211_01"). Use
[WithVersion] or COMPOSIO_SLACK_VERSION to override the toolkit version.

# Errors and Safety

Upstream Slack API failures returned through Composio are wrapped in
[*ProviderError] (matching [ErrProviderAPI] and [composio.ErrProviderError]),
while Composio platform failures remain [*composio.ToolExecutionError]
(matching [composio.ErrToolExecution]). Write and destructive actions are
never retried automatically.

### Constantes

- `DefaultDownloadIdleTimeout` = `30 * time.Second`: DefaultDownloadIdleTimeout is the default inactivity timeout applied by
- `DefaultVersion` = `"20261211_01"`: DefaultVersion is the pinned Composio Slack toolkit version used by
- `SlugAPITest` = `"SLACK_API_TEST"`: SlugAPITest is the Composio tool slug for Test Slack API connection.
- `SlugAddCallParticipants` = `"SLACK_ADD_CALL_PARTICIPANTS"`: SlugAddCallParticipants is the Composio tool slug for Add call participants.
- `SlugAddChannelBookmark` = `"SLACK_ADD_CHANNEL_BOOKMARK"`: SlugAddChannelBookmark is the Composio tool slug for Add channel bookmark.
- `SlugAddEmoji` = `"SLACK_ADD_EMOJI"`: SlugAddEmoji is the Composio tool slug for Add emoji.
- `SlugAddEmojiAlias` = `"SLACK_ADD_EMOJI_ALIAS"`: SlugAddEmojiAlias is the Composio tool slug for Add an emoji alias.
- `SlugAddEnterpriseUserToWorkspace` = `"SLACK_ADD_ENTERPRISE_USER_TO_WORKSPACE"`: SlugAddEnterpriseUserToWorkspace is the Composio tool slug for Add Enterprise user to workspace.
- `SlugAddReaction` = `"SLACK_ADD_REACTION_TO_AN_ITEM"`: SlugAddReaction is the Composio tool slug for Add reaction to message.
- `SlugAddRemoteFile` = `"SLACK_ADD_REMOTE_FILE"`: SlugAddRemoteFile is the Composio tool slug for Add a remote file.
- `SlugAddStar` = `"SLACK_ADD_STAR"`: SlugAddStar is the Composio tool slug for Add a star to an item.
- `SlugArchiveConversation` = `"SLACK_ARCHIVE_CONVERSATION"`: SlugArchiveConversation is the Composio tool slug for Archive a Slack conversation.
- `SlugCloseDM` = `"SLACK_CLOSE_DM"`: SlugCloseDM is the Composio tool slug for Close conversation channel.
- `SlugCompleteExternalFileUpload` = `"SLACK_COMPLETE_EXTERNAL_FILE_UPLOAD"`: SlugCompleteExternalFileUpload is the Composio tool slug for Complete external file upload.
- `SlugConvertChannelToPrivate` = `"SLACK_CONVERT_CHANNEL_TO_PRIVATE"`: SlugConvertChannelToPrivate is the Composio tool slug for Convert public channel to private.
- `SlugCreateCanvas` = `"SLACK_CREATE_CANVAS"`: SlugCreateCanvas is the Composio tool slug for Create Slack Canvas.
- `SlugCreateChannel` = `"SLACK_CREATE_CHANNEL"`: SlugCreateChannel is the Composio tool slug for Create channel.
- `SlugCreateChannelCanvas` = `"SLACK_CREATE_CHANNEL_CANVAS"`: SlugCreateChannelCanvas is the Composio tool slug for Create Slack Channel Canvas.
- `SlugCreateEnterpriseChannel` = `"SLACK_CREATE_CHANNEL_BASED_CONVERSATION"`: SlugCreateEnterpriseChannel is the Composio tool slug for Create a channel-based conversation.
- `SlugCreateEnterpriseTeam` = `"SLACK_CREATE_ENTERPRISE_TEAM"`: SlugCreateEnterpriseTeam is the Composio tool slug for Create Enterprise team.
- `SlugCreateReminder` = `"SLACK_CREATE_A_REMINDER"`: SlugCreateReminder is the Composio tool slug for Create a reminder.
- `SlugCreateSlackList` = `"SLACK_CREATE_SLACK_LIST"`: SlugCreateSlackList is the Composio tool slug for Create Slack List.
- `SlugCreateSlackListItem` = `"SLACK_CREATE_SLACK_LIST_ITEM"`: SlugCreateSlackListItem is the Composio tool slug for Create Slack List item.
- `SlugCreateUserGroup` = `"SLACK_CREATE_USER_GROUP"`: SlugCreateUserGroup is the Composio tool slug for Create a Slack user group.
- `SlugCustomizeURLUnfurl` = `"SLACK_CUSTOMIZE_URL_UNFURL"`: SlugCustomizeURLUnfurl is the Composio tool slug for Customize URL unfurl.
- `SlugDeleteCanvas` = `"SLACK_DELETE_CANVAS"`: SlugDeleteCanvas is the Composio tool slug for Delete Slack Canvas.
- `SlugDeleteChannel` = `"SLACK_DELETE_CHANNEL"`: SlugDeleteChannel is the Composio tool slug for Delete a public or private channel.
- `SlugDeleteFile` = `"SLACK_DELETE_FILE"`: SlugDeleteFile is the Composio tool slug for Delete a file by ID.
- `SlugDeleteFileComment` = `"SLACK_DELETE_FILE_COMMENT"`: SlugDeleteFileComment is the Composio tool slug for Delete file comment.
- `SlugDeleteMessage` = `"SLACK_DELETES_A_MESSAGE_FROM_A_CHAT"`: SlugDeleteMessage is the Composio tool slug for Delete a message from a chat.
- `SlugDeleteMultipleSlackListItems` = `"SLACK_DELETE_MULTIPLE_SLACK_LIST_ITEMS"`: SlugDeleteMultipleSlackListItems is the Composio tool slug for Delete multiple Slack List items.
- `SlugDeleteReminder` = `"SLACK_DELETE_REMINDER"`: SlugDeleteReminder is the Composio tool slug for Delete a Slack reminder.
- `SlugDeleteScheduledMessage` = `"SLACK_DELETE_SCHEDULED_MESSAGE"`: SlugDeleteScheduledMessage is the Composio tool slug for Delete scheduled chat message.
- `SlugDeleteSlackListAccess` = `"SLACK_DELETE_SLACK_LIST_ACCESS"`: SlugDeleteSlackListAccess is the Composio tool slug for Delete Slack List access.
- `SlugDeleteSlackListItem` = `"SLACK_DELETE_SLACK_LIST_ITEM"`: SlugDeleteSlackListItem is the Composio tool slug for Delete Slack List item.
- `SlugDeleteUserProfilePhoto` = `"SLACK_DELETE_USER_PROFILE_PHOTO"`: SlugDeleteUserProfilePhoto is the Composio tool slug for Delete user profile photo.
- `SlugDisableUserGroup` = `"SLACK_DISABLE_USER_GROUP"`: SlugDisableUserGroup is the Composio tool slug for Disable a Slack user group.
- `SlugDownloadFile` = `"SLACK_DOWNLOAD_SLACK_FILE"`: SlugDownloadFile is the Composio tool slug for Download Slack file.
- `SlugEditCanvas` = `"SLACK_EDIT_CANVAS"`: SlugEditCanvas is the Composio tool slug for Edit Slack Canvas.
- `SlugEnableFilePublicSharing` = `"SLACK_ENABLE_PUBLIC_SHARING_OF_A_FILE"`: SlugEnableFilePublicSharing is the Composio tool slug for Share file public url.
- `SlugEnableUserGroup` = `"SLACK_ENABLE_USER_GROUP"`: SlugEnableUserGroup is the Composio tool slug for Enable a user group.
- `SlugEndCall` = `"SLACK_END_CALL"`: SlugEndCall is the Composio tool slug for End a call.
- `SlugEndDND` = `"SLACK_END_DND"`: SlugEndDND is the Composio tool slug for End DND session.
- `SlugEndSnooze` = `"SLACK_END_SNOOZE"`: SlugEndSnooze is the Composio tool slug for End snooze.
- `SlugFetchConversationHistory` = `"SLACK_FETCH_CONVERSATION_HISTORY"`: SlugFetchConversationHistory is the Composio tool slug for Fetch conversation history.
- `SlugFetchItemReactions` = `"SLACK_FETCH_ITEM_REACTIONS"`: SlugFetchItemReactions is the Composio tool slug for Fetch item reactions.
- `SlugFetchTeamInfo` = `"SLACK_FETCH_TEAM_INFO"`: SlugFetchTeamInfo is the Composio tool slug for Fetch team info.
- `SlugFetchThreadReplies` = `"SLACK_FETCH_MESSAGE_THREAD_FROM_A_CONVERSATION"`: SlugFetchThreadReplies is the Composio tool slug for Retrieve conversation replies.
- `SlugFindChannels` = `"SLACK_FIND_CHANNELS"`: SlugFindChannels is the Composio tool slug for Find channels.
- `SlugFindUserByEmail` = `"SLACK_FIND_USER_BY_EMAIL_ADDRESS"`: SlugFindUserByEmail is the Composio tool slug for Lookup users by email.
- `SlugFindUsers` = `"SLACK_FIND_USERS"`: SlugFindUsers is the Composio tool slug for Find users.
- `SlugGetAppPermissionScopes` = `"SLACK_GET_APP_PERMISSION_SCOPES"`: SlugGetAppPermissionScopes is the Composio tool slug for Get app permission scopes.
- `SlugGetAuditActionTypes` = `"SLACK_GET_AUDIT_ACTION_TYPES"`: SlugGetAuditActionTypes is the Composio tool slug for Get Audit Action Types.
- `SlugGetAuditSchemas` = `"SLACK_GET_AUDIT_SCHEMAS"`: SlugGetAuditSchemas is the Composio tool slug for Get Audit Schemas.
- `SlugGetBotUser` = `"SLACK_GET_BOT_USER"`: SlugGetBotUser is the Composio tool slug for Fetch bot user information.
- `SlugGetCallInfo` = `"SLACK_GET_CALL_INFO"`: SlugGetCallInfo is the Composio tool slug for Retrieve call information.
- `SlugGetCanvasContent` = `"SLACK_GET_CANVAS_CONTENT"`: SlugGetCanvasContent is the Composio tool slug for Get Slack Canvas Content.
- `SlugGetCanvasLegacy` = `"SLACK_GET_CANVAS"`: SlugGetCanvasLegacy is the Composio tool slug for Get Slack Canvas (Deprecated).
- `SlugGetChannelPreferences` = `"SLACK_GET_CHANNEL_CONVERSATION_PREFERENCES"`: SlugGetChannelPreferences is the Composio tool slug for Get channel conversation preferences.
- `SlugGetChannelWorkspaceConnections` = `"SLACK_GET_WORKSPACE_CONNECTIONS_FOR_CHANNEL"`: SlugGetChannelWorkspaceConnections is the Composio tool slug for Get workspace connections for channel.
- `SlugGetConversationInfo` = `"SLACK_RETRIEVE_CONVERSATION_INFORMATION"`: SlugGetConversationInfo is the Composio tool slug for Retrieve conversation information.
- `SlugGetFileInfo` = `"SLACK_RETRIEVE_DETAILED_INFORMATION_ABOUT_A_FILE"`: SlugGetFileInfo is the Composio tool slug for Retrieve detailed file information.
- `SlugGetMessagePermalink` = `"SLACK_RETRIEVE_MESSAGE_PERMALINK_URL"`: SlugGetMessagePermalink is the Composio tool slug for Retrieve message permalink.
- `SlugGetReminder` = `"SLACK_GET_REMINDER"`: SlugGetReminder is the Composio tool slug for Get reminder information.
- `SlugGetRemoteFile` = `"SLACK_GET_REMOTE_FILE"`: SlugGetRemoteFile is the Composio tool slug for Get remote file.
- `SlugGetSCIMConfig` = `"SLACK_SCIM_GET_CONFIG"`: SlugGetSCIMConfig is the Composio tool slug for Get SCIM service provider configuration.
- `SlugGetSearchCapabilities` = `"SLACK_ASSISTANT_SEARCH_INFO"`: SlugGetSearchCapabilities is the Composio tool slug for Check search capabilities.
- `SlugGetSlackListItem` = `"SLACK_GET_SLACK_LIST_ITEM"`: SlugGetSlackListItem is the Composio tool slug for Get Slack List item.
- `SlugGetTeamProfile` = `"SLACK_GET_TEAM_PROFILE"`: SlugGetTeamProfile is the Composio tool slug for Retrieve team profile details.
- `SlugGetUnreadMessagesFromUser` = `"SLACK_GET_UNREAD_MESSAGES_FROM_USER"`: SlugGetUnreadMessagesFromUser is the Composio tool slug for Get unread messages from user.
- `SlugGetUserDNDStatus` = `"SLACK_RETRIEVE_CURRENT_USER_DND_STATUS"`: SlugGetUserDNDStatus is the Composio tool slug for Retrieve user DND status.
- `SlugGetUserIdentity` = `"SLACK_RETRIEVE_A_USER_S_IDENTITY_DETAILS"`: SlugGetUserIdentity is the Composio tool slug for Retrieve a user's identity details.
- `SlugGetUserInfo` = `"SLACK_RETRIEVE_DETAILED_USER_INFORMATION"`: SlugGetUserInfo is the Composio tool slug for Retrieve detailed user information.
- `SlugGetUserPresence` = `"SLACK_GET_USER_PRESENCE"`: SlugGetUserPresence is the Composio tool slug for Retrieve user presence.
- `SlugGetUserProfile` = `"SLACK_RETRIEVE_USER_PROFILE_INFORMATION"`: SlugGetUserProfile is the Composio tool slug for Retrieve user profile information.
- `SlugGetUsersDNDStatus` = `"SLACK_GET_USER_DND_STATUS"`: SlugGetUsersDNDStatus is the Composio tool slug for Get team DND status.
- `SlugGetWorkspaceSettings` = `"SLACK_GET_WORKSPACE_SETTINGS"`: SlugGetWorkspaceSettings is the Composio tool slug for Fetch workspace settings information.
- `SlugInviteUserToWorkspace` = `"SLACK_INVITE_USER_TO_WORKSPACE"`: SlugInviteUserToWorkspace is the Composio tool slug for Invite user to workspace.
- `SlugInviteUsersToChannel` = `"SLACK_INVITE_USERS_TO_A_SLACK_CHANNEL"`: SlugInviteUsersToChannel is the Composio tool slug for Invite users to a Slack channel.
- `SlugInviteUsersToEnterpriseChannel` = `"SLACK_INVITE_USER_TO_CHANNEL"`: SlugInviteUsersToEnterpriseChannel is the Composio tool slug for Invite users to channel.
- `SlugJoinConversation` = `"SLACK_JOIN_AN_EXISTING_CONVERSATION"`: SlugJoinConversation is the Composio tool slug for Join conversation by channel id.
- `SlugLeaveConversation` = `"SLACK_LEAVE_CONVERSATION"`: SlugLeaveConversation is the Composio tool slug for Leave conversation channel.
- `SlugLeaveConversationLegacy` = `"SLACK_LEAVE_A_CONVERSATION"`: SlugLeaveConversationLegacy is the Composio tool slug for Leave conversation channel.
- `SlugListAdminAppRequests` = `"SLACK_LIST_ADMIN_APPS_REQUESTS"`: SlugListAdminAppRequests is the Composio tool slug for List app requests.
- `SlugListAdminEmojis` = `"SLACK_LIST_ADMIN_EMOJI"`: SlugListAdminEmojis is the Composio tool slug for List admin emoji.
- `SlugListAllChannels` = `"SLACK_LIST_ALL_CHANNELS"`: SlugListAllChannels is the Composio tool slug for List all channels.
- `SlugListAllUsers` = `"SLACK_LIST_ALL_USERS"`: SlugListAllUsers is the Composio tool slug for List all users.
- `SlugListApprovedAdminApps` = `"SLACK_LIST_ADMIN_APPS_APPROVED"`: SlugListApprovedAdminApps is the Composio tool slug for List approved apps.
- `SlugListApprovedInviteRequests` = `"SLACK_LIST_APPROVED_WORKSPACE_INVITE_REQUESTS"`: SlugListApprovedInviteRequests is the Composio tool slug for List approved workspace invite requests.
- `SlugListAuthTeams` = `"SLACK_LIST_AUTH_TEAMS"`: SlugListAuthTeams is the Composio tool slug for List authorized teams.
- `SlugListAvailableWorkspaces` = `"SLACK_LIST_AVAILABLE_WORKSPACES"`: SlugListAvailableWorkspaces is the Composio tool slug for List available workspaces.
- `SlugListCanvasesLegacy` = `"SLACK_LIST_CANVASES"`: SlugListCanvasesLegacy is the Composio tool slug for List Slack Canvases (Deprecated).
- `SlugListChannelBookmarks` = `"SLACK_LIST_CHANNEL_BOOKMARKS"`: SlugListChannelBookmarks is the Composio tool slug for List channel bookmarks.
- `SlugListChannelIDPGroups` = `"SLACK_LIST_IDP_GROUPS_LINKED_TO_CHANNEL"`: SlugListChannelIDPGroups is the Composio tool slug for List IDP groups linked to channel.
- `SlugListConversationMembers` = `"SLACK_RETRIEVE_CONVERSATION_MEMBERS_LIST"`: SlugListConversationMembers is the Composio tool slug for Get conversation members.
- `SlugListConversations` = `"SLACK_LIST_CONVERSATIONS"`: SlugListConversations is the Composio tool slug for List conversations.
- `SlugListCustomEmojis` = `"SLACK_LIST_CUSTOM_EMOJIS"`: SlugListCustomEmojis is the Composio tool slug for List team custom emojis.
- `SlugListDeniedInviteRequests` = `"SLACK_LIST_DENIED_WORKSPACE_INVITE_REQUESTS"`: SlugListDeniedInviteRequests is the Composio tool slug for List denied workspace invite requests.
- `SlugListEnterpriseTeams` = `"SLACK_LIST_ENTERPRISE_TEAMS"`: SlugListEnterpriseTeams is the Composio tool slug for List Enterprise teams.
- `SlugListFiles` = `"SLACK_LIST_FILES_WITH_FILTERS_IN_SLACK"`: SlugListFiles is the Composio tool slug for List Slack files.
- `SlugListPendingInviteRequests` = `"SLACK_LIST_PENDING_WORKSPACE_INVITE_REQUESTS"`: SlugListPendingInviteRequests is the Composio tool slug for List pending workspace invite requests.
- `SlugListPinnedItems` = `"SLACK_LIST_PINNED_ITEMS"`: SlugListPinnedItems is the Composio tool slug for List pinned items in a channel.
- `SlugListReminders` = `"SLACK_LIST_REMINDERS"`: SlugListReminders is the Composio tool slug for List reminders.
- `SlugListRemoteFiles` = `"SLACK_LIST_REMOTE_FILES"`: SlugListRemoteFiles is the Composio tool slug for List remote files.
- `SlugListRestrictedAdminApps` = `"SLACK_LIST_RESTRICTED_APPS"`: SlugListRestrictedAdminApps is the Composio tool slug for List Restricted Apps.
- `SlugListScheduledMessages` = `"SLACK_LIST_SCHEDULED_MESSAGES"`: SlugListScheduledMessages is the Composio tool slug for List scheduled messages.
- `SlugListSlackListItems` = `"SLACK_LIST_SLACK_LIST_ITEMS"`: SlugListSlackListItems is the Composio tool slug for List Slack List items.
- `SlugListStarredItems` = `"SLACK_LIST_STARRED_ITEMS"`: SlugListStarredItems is the Composio tool slug for List starred items.
- `SlugListUnreadChannelMessages` = `"SLACK_LIST_UNREAD_CHANNEL_MESSAGES"`: SlugListUnreadChannelMessages is the Composio tool slug for List unread channel messages.
- `SlugListUserGroupMembers` = `"SLACK_LIST_USER_GROUP_MEMBERS"`: SlugListUserGroupMembers is the Composio tool slug for List all users in a user group.
- `SlugListUserGroups` = `"SLACK_LIST_USER_GROUPS"`: SlugListUserGroups is the Composio tool slug for List user groups.
- `SlugListUserReactions` = `"SLACK_LIST_USER_REACTIONS"`: SlugListUserReactions is the Composio tool slug for List user reactions.
- `SlugListWorkspaceAdmins` = `"SLACK_LIST_WORKSPACE_ADMINS"`: SlugListWorkspaceAdmins is the Composio tool slug for List workspace admins.
- `SlugListWorkspaceOwners` = `"SLACK_LIST_WORKSPACE_OWNERS"`: SlugListWorkspaceOwners is the Composio tool slug for List workspace owners.
- `SlugListWorkspaceUsers` = `"SLACK_LIST_WORKSPACE_USERS"`: SlugListWorkspaceUsers is the Composio tool slug for List admin users.
- `SlugLookupCanvasSections` = `"SLACK_LOOKUP_CANVAS_SECTIONS"`: SlugLookupCanvasSections is the Composio tool slug for Lookup Canvas Sections.
- `SlugOpenDM` = `"SLACK_OPEN_DM"`: SlugOpenDM is the Composio tool slug for Open DM.
- `SlugPinItem` = `"SLACK_PIN_ITEM"`: SlugPinItem is the Composio tool slug for Pin an item to a channel.
- `SlugRTMConnect` = `"SLACK_RTM_CONNECT"`: SlugRTMConnect is the Composio tool slug for Start RTM session.
- `SlugRTMStartLegacy` = `"SLACK_RTM_START"`: SlugRTMStartLegacy is the Composio tool slug for Start RTM session.
- `SlugReadAuditLogs` = `"SLACK_READ_AUDIT_LOGS"`: SlugReadAuditLogs is the Composio tool slug for Read Audit Logs.
- `SlugRemoveCallParticipants` = `"SLACK_REMOVE_CALL_PARTICIPANTS"`: SlugRemoveCallParticipants is the Composio tool slug for Remove call participants.
- `SlugRemoveEmoji` = `"SLACK_REMOVE_EMOJI"`: SlugRemoveEmoji is the Composio tool slug for Remove emoji.
- `SlugRemoveReaction` = `"SLACK_REMOVE_REACTION_FROM_ITEM"`: SlugRemoveReaction is the Composio tool slug for Remove reaction from item.
- `SlugRemoveRemoteFile` = `"SLACK_REMOVE_REMOTE_FILE"`: SlugRemoveRemoteFile is the Composio tool slug for Remove remote file.
- `SlugRemoveStar` = `"SLACK_REMOVE_STAR"`: SlugRemoveStar is the Composio tool slug for Remove a star from an item.
- `SlugRemoveUserFromConversation` = `"SLACK_REMOVE_USER_FROM_CONVERSATION"`: SlugRemoveUserFromConversation is the Composio tool slug for Remove user from conversation.
- `SlugRemoveUserFromWorkspace` = `"SLACK_REMOVE_USER_FROM_WORKSPACE"`: SlugRemoveUserFromWorkspace is the Composio tool slug for Remove user from workspace.
- `SlugRenameConversation` = `"SLACK_RENAME_CONVERSATION"`: SlugRenameConversation is the Composio tool slug for Rename a conversation.
- `SlugRenameEmoji` = `"SLACK_RENAME_EMOJI"`: SlugRenameEmoji is the Composio tool slug for Rename an emoji.
- `SlugReserveFileUpload` = `"SLACK_RESERVE_FILE_UPLOAD"`: SlugReserveFileUpload is the Composio tool slug for Reserve Slack file upload.
- `SlugResetUserSessions` = `"SLACK_RESET_USER_SESSIONS"`: SlugResetUserSessions is the Composio tool slug for Reset user sessions.
- `SlugRestrictAppInstallation` = `"SLACK_RESTRICT_APP_INSTALLATION"`: SlugRestrictAppInstallation is the Composio tool slug for Restrict app installation.
- `SlugRevokeFilePublicSharing` = `"SLACK_REVOKE_FILE_PUBLIC_SHARING"`: SlugRevokeFilePublicSharing is the Composio tool slug for Revoke a file's public url.
- `SlugScheduleMessage` = `"SLACK_SCHEDULE_MESSAGE"`: SlugScheduleMessage is the Composio tool slug for Schedule message.
- `SlugSearchAll` = `"SLACK_SEARCH_ALL"`: SlugSearchAll is the Composio tool slug for Search all content.
- `SlugSearchContext` = `"SLACK_ASSISTANT_SEARCH_CONTEXT"`: SlugSearchContext is the Composio tool slug for Real-time search.
- `SlugSearchEnterpriseChannels` = `"SLACK_ADMIN_CONVERSATIONS_SEARCH"`: SlugSearchEnterpriseChannels is the Composio tool slug for Search for channels in Enterprise organization.
- `SlugSearchFiles` = `"SLACK_SEARCH_FILES"`: SlugSearchFiles is the Composio tool slug for Search Slack files.
- `SlugSearchMessages` = `"SLACK_SEARCH_MESSAGES"`: SlugSearchMessages is the Composio tool slug for Search messages.
- `SlugSendEphemeralMessage` = `"SLACK_SEND_EPHEMERAL_MESSAGE"`: SlugSendEphemeralMessage is the Composio tool slug for Send ephemeral message.
- `SlugSendMeMessage` = `"SLACK_SEND_ME_MESSAGE"`: SlugSendMeMessage is the Composio tool slug for Share a me message in a channel.
- `SlugSendMessage` = `"SLACK_SEND_MESSAGE"`: SlugSendMessage is the Composio tool slug for Send message.
- `SlugSendMessageLegacy` = `"SLACK_CHAT_POST_MESSAGE"`: SlugSendMessageLegacy is the Composio tool slug for Send message.
- `SlugSetAdminUser` = `"SLACK_SET_ADMIN_USER"`: SlugSetAdminUser is the Composio tool slug for Set admin user.
- `SlugSetCanvasAccess` = `"SLACK_SET_CANVAS_ACCESS"`: SlugSetCanvasAccess is the Composio tool slug for Set canvas access.
- `SlugSetChannelWorkspaces` = `"SLACK_SET_WORKSPACES_FOR_CHANNEL"`: SlugSetChannelWorkspaces is the Composio tool slug for Set workspaces for channel.
- `SlugSetConversationPrefs` = `"SLACK_SET_CONVERSATION_PREFS"`: SlugSetConversationPrefs is the Composio tool slug for Set conversation preferences.
- `SlugSetConversationPurpose` = `"SLACK_SET_CONVERSATION_PURPOSE"`: SlugSetConversationPurpose is the Composio tool slug for Set a conversation's purpose.
- `SlugSetConversationTopic` = `"SLACK_SET_THE_TOPIC_OF_A_CONVERSATION"`: SlugSetConversationTopic is the Composio tool slug for Set conversation topic.
- `SlugSetDNDDuration` = `"SLACK_SET_DND_DURATION"`: SlugSetDNDDuration is the Composio tool slug for Set DND duration.
- `SlugSetDefaultChannels` = `"SLACK_SET_DEFAULT_CHANNELS"`: SlugSetDefaultChannels is the Composio tool slug for Set default channels.
- `SlugSetProfilePhoto` = `"SLACK_SET_PROFILE_PHOTO"`: SlugSetProfilePhoto is the Composio tool slug for Set profile photo.
- `SlugSetReadCursor` = `"SLACK_SET_READ_CURSOR_IN_A_CONVERSATION"`: SlugSetReadCursor is the Composio tool slug for Set conversation read cursor.
- `SlugSetSlackListAccess` = `"SLACK_SET_SLACK_LIST_ACCESS"`: SlugSetSlackListAccess is the Composio tool slug for Set Slack List access.
- `SlugSetStatusLegacy` = `"SLACK_SET_STATUS"`: SlugSetStatusLegacy is the Composio tool slug for Set Slack user profile information.
- `SlugSetUserActiveLegacy` = `"SLACK_SET_USER_ACTIVE"`: SlugSetUserActiveLegacy is the Composio tool slug for Mark user as active.
- `SlugSetUserPresence` = `"SLACK_SET_USER_PRESENCE"`: SlugSetUserPresence is the Composio tool slug for Set user presence.
- `SlugSetUserPresenceLegacy` = `"SLACK_MANUALLY_SET_USER_PRESENCE"`: SlugSetUserPresenceLegacy is the Composio tool slug for Set user presence.
- `SlugSetUserProfile` = `"SLACK_SET_USER_PROFILE"`: SlugSetUserProfile is the Composio tool slug for Set Slack user profile information.
- `SlugSetWorkspaceDescription` = `"SLACK_SET_WORKSPACE_DESCRIPTION"`: SlugSetWorkspaceDescription is the Composio tool slug for Set workspace description.
- `SlugSetWorkspaceIcon` = `"SLACK_SET_WORKSPACE_ICON"`: SlugSetWorkspaceIcon is the Composio tool slug for Set workspace icon.
- `SlugSetWorkspaceName` = `"SLACK_SET_WORKSPACE_NAME"`: SlugSetWorkspaceName is the Composio tool slug for Set workspace name.
- `SlugSetWorkspaceOwner` = `"SLACK_SET_WORKSPACE_OWNER"`: SlugSetWorkspaceOwner is the Composio tool slug for Set workspace owner.
- `SlugShareRemoteFile` = `"SLACK_SHARE_REMOTE_FILE"`: SlugShareRemoteFile is the Composio tool slug for Share a remote file in channels.
- `SlugStartCall` = `"SLACK_START_CALL"`: SlugStartCall is the Composio tool slug for Start call.
- `SlugTestAuth` = `"SLACK_TEST_AUTH"`: SlugTestAuth is the Composio tool slug for Test authentication.
- `SlugUnarchiveChannel` = `"SLACK_UNARCHIVE_CHANNEL"`: SlugUnarchiveChannel is the Composio tool slug for Unarchive channel.
- `SlugUnpinItem` = `"SLACK_UNPIN_ITEM"`: SlugUnpinItem is the Composio tool slug for Unpin message from channel.
- `SlugUpdateCallInfo` = `"SLACK_UPDATE_CALL_INFO"`: SlugUpdateCallInfo is the Composio tool slug for Update call information.
- `SlugUpdateMessage` = `"SLACK_UPDATES_A_SLACK_MESSAGE"`: SlugUpdateMessage is the Composio tool slug for Update a Slack message.
- `SlugUpdateRemoteFile` = `"SLACK_UPDATE_REMOTE_FILE"`: SlugUpdateRemoteFile is the Composio tool slug for Update an existing remote file.
- `SlugUpdateSlackList` = `"SLACK_UPDATE_SLACK_LIST"`: SlugUpdateSlackList is the Composio tool slug for Update Slack List.
- `SlugUpdateSlackListItem` = `"SLACK_UPDATE_SLACK_LIST_ITEM"`: SlugUpdateSlackListItem is the Composio tool slug for Update Slack List item.
- `SlugUpdateUserGroup` = `"SLACK_UPDATE_USER_GROUP"`: SlugUpdateUserGroup is the Composio tool slug for Update Slack user group.
- `SlugUpdateUserGroupMembers` = `"SLACK_UPDATE_USER_GROUP_MEMBERS"`: SlugUpdateUserGroupMembers is the Composio tool slug for Update user group members.
- `SlugUploadFile` = `"SLACK_UPLOAD_OR_CREATE_A_FILE_IN_SLACK"`: SlugUploadFile is the Composio tool slug for Upload or create a file in Slack.
- `SlugWhoAmI` = `"SLACK_WHO_AM_I"`: SlugWhoAmI is the Composio tool slug for Who Am I.
- `Version` = `"0.2.1"`: Version is the semantic version of the slack-composio-sdk-go module.

### Variáveis e Erros

- `ErrBroadcastMentionNotAllowed`: ErrBroadcastMentionNotAllowed is returned when a message or file comment
- `ErrIncompleteDownload`: ErrIncompleteDownload is returned by [Client.DownloadTo] when the upstream
- `ErrMessageResultUncertain`: ErrMessageResultUncertain is returned when a message send or schedule tool
- `ErrProviderAPI`: ErrProviderAPI matches any [*ProviderError] returned when a Slack tool
- `ErrPublicExposureRequired`: ErrPublicExposureRequired is returned by [Client.DownloadTo] when
- `ErrRepeatedCursor`: ErrRepeatedCursor is returned by paginated helpers when Slack returns a
- `ErrUnrecognizedResponse`: ErrUnrecognizedResponse is returned by high-level helpers when a tool
- `ErrUploadResultUncertain`: ErrUploadResultUncertain is returned when [Client.UploadStream] completed

### Tipos

#### `type APITestParams` (struct)

```go
type APITestParams struct {
	// Foo: Example property to return in the response.
	Foo string `json:"foo,omitzero"`
	// Error: Error response to return.
	Error string `json:"error,omitzero"`
}
```

APITestParams holds input parameters for [Client.APITest] (SLACK_API_TEST).

**Campos:**

- `Foo` (`string`) — tag ``json:"foo,omitzero"``: Foo: Example property to return in the response.
- `Error` (`string`) — tag ``json:"error,omitzero"``: Error: Error response to return.

#### `type AddCallParticipantsParams` (struct)

```go
type AddCallParticipantsParams struct {
	// ID: ID of the call returned by the add method.
	ID string `json:"id"`
	// Users: The list of users to add as participants in the call.
	Users string `json:"users"`
}
```

AddCallParticipantsParams holds input parameters for [Client.AddCallParticipants] (SLACK_ADD_CALL_PARTICIPANTS).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: ID of the call returned by the add method.
- `Users` (`string`) — tag ``json:"users"``: Users: The list of users to add as participants in the call.

#### `type AddChannelBookmarkParams` (struct)

```go
type AddChannelBookmarkParams struct {
	// Link: HTTP or HTTPS URL to bookmark.
	Link string `json:"link"`
	// Emoji: Optional Slack emoji name including surrounding colons.
	Emoji string `json:"emoji,omitzero"`
	// Title: Title shown for the bookmark.
	Title string `json:"title"`
	// ParentID: Optional ID of the bookmark that should be this bookmark's parent.
	ParentID string `json:"parent_id,omitzero"`
	// ChannelID: Slack channel ID where the bookmark should be added.
	ChannelID string `json:"channel_id"`
}
```

AddChannelBookmarkParams holds input parameters for [Client.AddChannelBookmark] (SLACK_ADD_CHANNEL_BOOKMARK).

**Campos:**

- `Link` (`string`) — tag ``json:"link"``: Link: HTTP or HTTPS URL to bookmark.
- `Emoji` (`string`) — tag ``json:"emoji,omitzero"``: Emoji: Optional Slack emoji name including surrounding colons.
- `Title` (`string`) — tag ``json:"title"``: Title: Title shown for the bookmark.
- `ParentID` (`string`) — tag ``json:"parent_id,omitzero"``: ParentID: Optional ID of the bookmark that should be this bookmark's parent.
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: Slack channel ID where the bookmark should be added.

#### `type AddEmojiAliasParams` (struct)

```go
type AddEmojiAliasParams struct {
	// Name: The new alias to be created for the emoji specified in `alias_for` (e.g., `new_emoji_alias`).
	Name string `json:"name"`
	// AliasFor: The canonical name of the existing custom emoji (e.g., `original_emoji`).
	AliasFor string `json:"alias_for"`
}
```

AddEmojiAliasParams holds input parameters for [Client.AddEmojiAlias] (SLACK_ADD_EMOJI_ALIAS).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: The new alias to be created for the emoji specified in `alias_for` (e.g., `new_emoji_alias`).
- `AliasFor` (`string`) — tag ``json:"alias_for"``: AliasFor: The canonical name of the existing custom emoji (e.g., `original_emoji`).

#### `type AddEmojiParams` (struct)

```go
type AddEmojiParams struct {
	// URL: The URL of the image file to be used as the custom emoji.
	URL string `json:"url"`
	// Name: The desired name for the new custom emoji.
	Name string `json:"name"`
}
```

AddEmojiParams holds input parameters for [Client.AddEmoji] (SLACK_ADD_EMOJI).

**Campos:**

- `URL` (`string`) — tag ``json:"url"``: URL: The URL of the image file to be used as the custom emoji.
- `Name` (`string`) — tag ``json:"name"``: Name: The desired name for the new custom emoji.

#### `type AddEnterpriseUserToWorkspaceParams` (struct)

```go
type AddEnterpriseUserToWorkspaceParams struct {
	// TeamID: The ID of the workspace (e.g., T1234567890) where the user will be added.
	TeamID string `json:"team_id"`
	// UserID: The ID of the user to add to the workspace.
	UserID string `json:"user_id"`
	// ChannelIDs: Comma separated values of channel IDs to add user in the new workspace.
	ChannelIDs string `json:"channel_ids,omitzero"`
	// IsRestricted: True if user should be added to the workspace as a guest.
	IsRestricted *bool `json:"is_restricted,omitzero"`
	// IsUltraRestricted: True if user should be added to the workspace as a single-channel guest.
	IsUltraRestricted *bool `json:"is_ultra_restricted,omitzero"`
}
```

AddEnterpriseUserToWorkspaceParams holds input parameters for [Client.AddEnterpriseUserToWorkspace] (SLACK_ADD_ENTERPRISE_USER_TO_WORKSPACE).

**Campos:**

- `TeamID` (`string`) — tag ``json:"team_id"``: TeamID: The ID of the workspace (e.g., T1234567890) where the user will be added.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The ID of the user to add to the workspace.
- `ChannelIDs` (`string`) — tag ``json:"channel_ids,omitzero"``: ChannelIDs: Comma separated values of channel IDs to add user in the new workspace.
- `IsRestricted` (`*bool`) — tag ``json:"is_restricted,omitzero"``: IsRestricted: True if user should be added to the workspace as a guest.
- `IsUltraRestricted` (`*bool`) — tag ``json:"is_ultra_restricted,omitzero"``: IsUltraRestricted: True if user should be added to the workspace as a single-channel guest.

#### `type AddReactionParams` (struct)

```go
type AddReactionParams struct {
	// Name: Name of the emoji to add as a reaction (e.g., 'thumbsup').
	Name string `json:"name"`
	// Channel: ID of the channel where the message to add the reaction to was posted.
	Channel string `json:"channel"`
	// Timestamp: Timestamp of the message to which the reaction will be added.
	Timestamp string `json:"timestamp"`
}
```

AddReactionParams holds input parameters for [Client.AddReaction] (SLACK_ADD_REACTION_TO_AN_ITEM).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name of the emoji to add as a reaction (e.g., 'thumbsup').
- `Channel` (`string`) — tag ``json:"channel"``: Channel: ID of the channel where the message to add the reaction to was posted.
- `Timestamp` (`string`) — tag ``json:"timestamp"``: Timestamp: Timestamp of the message to which the reaction will be added.

#### `type AddRemoteFileParams` (struct)

```go
type AddRemoteFileParams struct {
	// Title: Title of the remote file to be displayed in Slack.
	Title string `json:"title"`
	// Filetype: File type (e.g., 'pdf', 'docx', 'png') to help Slack display appropriate icons or previews.
	Filetype string `json:"filetype,omitzero"`
	// ExternalID: Unique identifier for the file, defined by the calling application, used for future API references (e.g., updating, deleting).
	ExternalID string `json:"external_id"`
	// ExternalURL: Publicly accessible or permissioned URL of the remote file, used by Slack to access its content or metadata.
	ExternalURL string `json:"external_url"`
	// PreviewImage: Base64-encoded image (e.g., PNG, JPEG) used as the file's preview in Slack.
	PreviewImage string `json:"preview_image,omitzero"`
	// IndexableFileContents: Plain text content of the file, indexed by Slack for search.
	IndexableFileContents string `json:"indexable_file_contents,omitzero"`
}
```

AddRemoteFileParams holds input parameters for [Client.AddRemoteFile] (SLACK_ADD_REMOTE_FILE).

**Campos:**

- `Title` (`string`) — tag ``json:"title"``: Title: Title of the remote file to be displayed in Slack.
- `Filetype` (`string`) — tag ``json:"filetype,omitzero"``: Filetype: File type (e.g., 'pdf', 'docx', 'png') to help Slack display appropriate icons or previews.
- `ExternalID` (`string`) — tag ``json:"external_id"``: ExternalID: Unique identifier for the file, defined by the calling application, used for future API references (e.g., updating, deleting).
- `ExternalURL` (`string`) — tag ``json:"external_url"``: ExternalURL: Publicly accessible or permissioned URL of the remote file, used by Slack to access its content or metadata.
- `PreviewImage` (`string`) — tag ``json:"preview_image,omitzero"``: PreviewImage: Base64-encoded image (e.g., PNG, JPEG) used as the file's preview in Slack.
- `IndexableFileContents` (`string`) — tag ``json:"indexable_file_contents,omitzero"``: IndexableFileContents: Plain text content of the file, indexed by Slack for search.

#### `type AddStarParams` (struct)

```go
type AddStarParams struct {
	// File: ID of the file to add a star to.
	File string `json:"file,omitzero"`
	// Channel: ID of the channel to star.
	Channel string `json:"channel,omitzero"`
	// Timestamp: Timestamp of the message to add a star to.
	Timestamp string `json:"timestamp,omitzero"`
	// FileComment: ID of the file comment to add a star to.
	FileComment string `json:"file_comment,omitzero"`
}
```

AddStarParams holds input parameters for [Client.AddStar] (SLACK_ADD_STAR).

**Campos:**

- `File` (`string`) — tag ``json:"file,omitzero"``: File: ID of the file to add a star to.
- `Channel` (`string`) — tag ``json:"channel,omitzero"``: Channel: ID of the channel to star.
- `Timestamp` (`string`) — tag ``json:"timestamp,omitzero"``: Timestamp: Timestamp of the message to add a star to.
- `FileComment` (`string`) — tag ``json:"file_comment,omitzero"``: FileComment: ID of the file comment to add a star to.

#### `type ArchiveConversationParams` (struct)

```go
type ArchiveConversationParams struct {
	// Channel: ID of the Slack conversation to archive.
	Channel string `json:"channel,omitzero"`
}
```

ArchiveConversationParams holds input parameters for [Client.ArchiveConversation] (SLACK_ARCHIVE_CONVERSATION).

**Campos:**

- `Channel` (`string`) — tag ``json:"channel,omitzero"``: Channel: ID of the Slack conversation to archive.

#### `type Client` (struct)

```go
type Client struct {
	// composio is the underlying Platform API v3.1 client.
	composio *composio.Client
	// version is the pinned Slack toolkit version.
	version string
	// connectedAccountID is the optional default connected account ID.
	connectedAccountID string
	// userID is the optional default Composio user ID.
	userID string
	// now returns the current UTC time; overridable in tests.
	now func() time.Time
	// transferClient executes direct file upload/download transfers; overridable in tests.
	transferClient *http.Client
	// downloadIdleTimeout bounds inactivity during [Client.DownloadTo].
	downloadIdleTimeout time.Duration
}
```

Client executes typed Slack toolkit actions through a parent
[*composio.Client]. It is safe for concurrent use.

**Construtores:**

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

- **Parâmetros:** `base *composio.Client`, `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClient constructs a typed Slack [Client] backed by base.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClientFromEnv creates a Composio connection via
[composio.NewClientFromEnv] (reading COMPOSIO_API_KEY and related Composio
environment variables) and returns a configured Slack [Client].

It also reads optional Slack defaults from
COMPOSIO_SLACK_CONNECTED_ACCOUNT_ID, COMPOSIO_SLACK_USER_ID, and
COMPOSIO_SLACK_VERSION. Explicit [Option] values passed in opts take
precedence over environment variables.

**Métodos:**

```go
func (c *Client) APITest(ctx context.Context, in APITestParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in APITestParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

APITest executes SLACK_API_TEST (Test Slack API connection).

```go
func (c *Client) AddCallParticipants(ctx context.Context, in AddCallParticipantsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AddCallParticipantsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AddCallParticipants executes SLACK_ADD_CALL_PARTICIPANTS (Add call participants).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) AddChannelBookmark(ctx context.Context, in AddChannelBookmarkParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AddChannelBookmarkParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AddChannelBookmark executes SLACK_ADD_CHANNEL_BOOKMARK (Add channel bookmark).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) AddEmoji(ctx context.Context, in AddEmojiParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AddEmojiParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AddEmoji executes SLACK_ADD_EMOJI (Add emoji).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) AddEmojiAlias(ctx context.Context, in AddEmojiAliasParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AddEmojiAliasParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AddEmojiAlias executes SLACK_ADD_EMOJI_ALIAS (Add an emoji alias).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) AddEnterpriseUserToWorkspace(ctx context.Context, in AddEnterpriseUserToWorkspaceParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AddEnterpriseUserToWorkspaceParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AddEnterpriseUserToWorkspace executes SLACK_ADD_ENTERPRISE_USER_TO_WORKSPACE (Add Enterprise user to workspace).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) AddReaction(ctx context.Context, in AddReactionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AddReactionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AddReaction executes SLACK_ADD_REACTION_TO_AN_ITEM (Add reaction to message).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) AddRemoteFile(ctx context.Context, in AddRemoteFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AddRemoteFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AddRemoteFile executes SLACK_ADD_REMOTE_FILE (Add a remote file).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) AddStar(ctx context.Context, in AddStarParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AddStarParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AddStar executes SLACK_ADD_STAR (Add a star to an item).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ArchiveConversation(ctx context.Context, in ArchiveConversationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ArchiveConversationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ArchiveConversation executes SLACK_ARCHIVE_CONVERSATION (Archive a Slack conversation).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CloseDM(ctx context.Context, in CloseDMParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CloseDMParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CloseDM executes SLACK_CLOSE_DM (Close conversation channel).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CompleteExternalFileUpload(ctx context.Context, in CompleteExternalFileUploadParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CompleteExternalFileUploadParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CompleteExternalFileUpload executes SLACK_COMPLETE_EXTERNAL_FILE_UPLOAD (Complete external file upload).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) ConvertChannelToPrivate(ctx context.Context, in ConvertChannelToPrivateParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ConvertChannelToPrivateParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ConvertChannelToPrivate executes SLACK_CONVERT_CHANNEL_TO_PRIVATE (Convert public channel to private).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CreateCanvas(ctx context.Context, in CreateCanvasParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateCanvasParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateCanvas executes SLACK_CREATE_CANVAS (Create Slack Canvas).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateChannel(ctx context.Context, in CreateChannelParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateChannelParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateChannel executes SLACK_CREATE_CHANNEL (Create channel).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateChannelCanvas(ctx context.Context, in CreateChannelCanvasParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateChannelCanvasParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateChannelCanvas executes SLACK_CREATE_CHANNEL_CANVAS (Create Slack Channel Canvas).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateEnterpriseChannel(ctx context.Context, in CreateEnterpriseChannelParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateEnterpriseChannelParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateEnterpriseChannel executes SLACK_CREATE_CHANNEL_BASED_CONVERSATION (Create a channel-based conversation).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateEnterpriseTeam(ctx context.Context, in CreateEnterpriseTeamParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateEnterpriseTeamParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateEnterpriseTeam executes SLACK_CREATE_ENTERPRISE_TEAM (Create Enterprise team).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateReminder(ctx context.Context, in CreateReminderParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateReminderParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateReminder executes SLACK_CREATE_A_REMINDER (Create a reminder).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateSlackList(ctx context.Context, in CreateSlackListParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateSlackListParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateSlackList executes SLACK_CREATE_SLACK_LIST (Create Slack List).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateSlackListItem(ctx context.Context, in CreateSlackListItemParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateSlackListItemParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateSlackListItem executes SLACK_CREATE_SLACK_LIST_ITEM (Create Slack List item).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateUserGroup(ctx context.Context, in CreateUserGroupParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateUserGroupParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateUserGroup executes SLACK_CREATE_USER_GROUP (Create a Slack user group).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CustomizeURLUnfurl(ctx context.Context, in CustomizeURLUnfurlParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CustomizeURLUnfurlParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CustomizeURLUnfurl executes SLACK_CUSTOMIZE_URL_UNFURL (Customize URL unfurl).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) DeleteCanvas(ctx context.Context, in DeleteCanvasParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteCanvasParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteCanvas executes SLACK_DELETE_CANVAS (Delete Slack Canvas).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteChannel(ctx context.Context, in DeleteChannelParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteChannelParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteChannel executes SLACK_DELETE_CHANNEL (Delete a public or private channel).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteFile(ctx context.Context, in DeleteFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteFile executes SLACK_DELETE_FILE (Delete a file by ID).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteFileComment(ctx context.Context, in DeleteFileCommentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteFileCommentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteFileComment executes SLACK_DELETE_FILE_COMMENT (Delete file comment).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteMessage(ctx context.Context, in DeleteMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteMessage executes SLACK_DELETES_A_MESSAGE_FROM_A_CHAT (Delete a message from a chat).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteMultipleSlackListItems(ctx context.Context, in DeleteMultipleSlackListItemsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteMultipleSlackListItemsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteMultipleSlackListItems executes SLACK_DELETE_MULTIPLE_SLACK_LIST_ITEMS (Delete multiple Slack List items).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteReminder(ctx context.Context, in DeleteReminderParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteReminderParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteReminder executes SLACK_DELETE_REMINDER (Delete a Slack reminder).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteScheduledMessage(ctx context.Context, in DeleteScheduledMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteScheduledMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteScheduledMessage executes SLACK_DELETE_SCHEDULED_MESSAGE (Delete scheduled chat message).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteSlackListAccess(ctx context.Context, in DeleteSlackListAccessParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteSlackListAccessParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteSlackListAccess executes SLACK_DELETE_SLACK_LIST_ACCESS (Delete Slack List access).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) DeleteSlackListItem(ctx context.Context, in DeleteSlackListItemParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteSlackListItemParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteSlackListItem executes SLACK_DELETE_SLACK_LIST_ITEM (Delete Slack List item).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteUserProfilePhoto(ctx context.Context, in DeleteUserProfilePhotoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteUserProfilePhotoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteUserProfilePhoto executes SLACK_DELETE_USER_PROFILE_PHOTO (Delete user profile photo).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DisableUserGroup(ctx context.Context, in DisableUserGroupParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DisableUserGroupParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DisableUserGroup executes SLACK_DISABLE_USER_GROUP (Disable a Slack user group).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) DownloadFile(ctx context.Context, in DownloadFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DownloadFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DownloadFile executes SLACK_DOWNLOAD_SLACK_FILE (Download Slack file).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) DownloadTo(ctx context.Context, req DownloadFileRequest, dst io.Writer) (DownloadFileResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req DownloadFileRequest`, `dst io.Writer`
- **Retornos:** `DownloadFileResult`, `error`

DownloadTo downloads a Slack file via SLACK_DOWNLOAD_SLACK_FILE and streams
its bytes into dst.

Because SLACK_DOWNLOAD_SLACK_FILE exposes the file through a publicly
accessible URL, AllowPublicURL must be explicitly set to true; otherwise
DownloadTo fails with [ErrPublicExposureRequired] before calling Slack.
Call [Client.RevokeFilePublicSharing] afterwards to revoke public access.

```go
func (c *Client) EditCanvas(ctx context.Context, in EditCanvasParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in EditCanvasParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

EditCanvas executes SLACK_EDIT_CANVAS (Edit Slack Canvas).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) EnableFilePublicSharing(ctx context.Context, in EnableFilePublicSharingParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in EnableFilePublicSharingParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

EnableFilePublicSharing executes SLACK_ENABLE_PUBLIC_SHARING_OF_A_FILE (Share file public url).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) EnableUserGroup(ctx context.Context, in EnableUserGroupParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in EnableUserGroupParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

EnableUserGroup executes SLACK_ENABLE_USER_GROUP (Enable a user group).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) EndCall(ctx context.Context, in EndCallParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in EndCallParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

EndCall executes SLACK_END_CALL (End a call).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) EndDND(ctx context.Context, in EndDNDParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in EndDNDParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

EndDND executes SLACK_END_DND (End DND session).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) EndSnooze(ctx context.Context, in EndSnoozeParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in EndSnoozeParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

EndSnooze executes SLACK_END_SNOOZE (End snooze).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) FetchConversationHistory(ctx context.Context, in FetchConversationHistoryParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FetchConversationHistoryParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

FetchConversationHistory executes SLACK_FETCH_CONVERSATION_HISTORY (Fetch conversation history).

```go
func (c *Client) FetchItemReactions(ctx context.Context, in FetchItemReactionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FetchItemReactionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

FetchItemReactions executes SLACK_FETCH_ITEM_REACTIONS (Fetch item reactions).

```go
func (c *Client) FetchTeamInfo(ctx context.Context, in FetchTeamInfoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FetchTeamInfoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

FetchTeamInfo executes SLACK_FETCH_TEAM_INFO (Fetch team info).

```go
func (c *Client) FetchThreadReplies(ctx context.Context, in FetchThreadRepliesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FetchThreadRepliesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

FetchThreadReplies executes SLACK_FETCH_MESSAGE_THREAD_FROM_A_CONVERSATION (Retrieve conversation replies).

```go
func (c *Client) FindChannels(ctx context.Context, in FindChannelsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FindChannelsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

FindChannels executes SLACK_FIND_CHANNELS (Find channels).

```go
func (c *Client) FindMessages(ctx context.Context, req FindMessagesRequest) (SearchMessagesResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req FindMessagesRequest`
- **Retornos:** `SearchMessagesResult`, `error`

FindMessages searches workspace messages via SLACK_SEARCH_MESSAGES using
cursor-based pagination.

```go
func (c *Client) FindUserByEmail(ctx context.Context, in FindUserByEmailParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FindUserByEmailParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

FindUserByEmail executes SLACK_FIND_USER_BY_EMAIL_ADDRESS (Lookup users by email).

```go
func (c *Client) FindUsers(ctx context.Context, in FindUsersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FindUsersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

FindUsers executes SLACK_FIND_USERS (Find users).

```go
func (c *Client) GetAppPermissionScopes(ctx context.Context, in GetAppPermissionScopesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAppPermissionScopesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAppPermissionScopes executes SLACK_GET_APP_PERMISSION_SCOPES (Get app permission scopes).

Deprecated: Marked deprecated in the Composio Slack toolkit documentation. Prefer [Client.TestAuth].

```go
func (c *Client) GetAuditActionTypes(ctx context.Context, in GetAuditActionTypesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAuditActionTypesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAuditActionTypes executes SLACK_GET_AUDIT_ACTION_TYPES (Get Audit Action Types).

```go
func (c *Client) GetAuditSchemas(ctx context.Context, in GetAuditSchemasParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAuditSchemasParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAuditSchemas executes SLACK_GET_AUDIT_SCHEMAS (Get Audit Schemas).

```go
func (c *Client) GetBotUser(ctx context.Context, in GetBotUserParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetBotUserParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetBotUser executes SLACK_GET_BOT_USER (Fetch bot user information).

```go
func (c *Client) GetCallInfo(ctx context.Context, in GetCallInfoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetCallInfoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetCallInfo executes SLACK_GET_CALL_INFO (Retrieve call information).

```go
func (c *Client) GetCanvasContent(ctx context.Context, in GetCanvasContentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetCanvasContentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetCanvasContent executes SLACK_GET_CANVAS_CONTENT (Get Slack Canvas Content).

```go
func (c *Client) GetCanvasLegacy(ctx context.Context, in GetCanvasLegacyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetCanvasLegacyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetCanvasLegacy executes SLACK_GET_CANVAS (Get Slack Canvas (Deprecated)).

Deprecated: Marked deprecated in the Composio Slack toolkit documentation. Prefer [Client.GetCanvasContent].

```go
func (c *Client) GetChannelPreferences(ctx context.Context, in GetChannelPreferencesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetChannelPreferencesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetChannelPreferences executes SLACK_GET_CHANNEL_CONVERSATION_PREFERENCES (Get channel conversation preferences).

```go
func (c *Client) GetChannelWorkspaceConnections(ctx context.Context, in GetChannelWorkspaceConnectionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetChannelWorkspaceConnectionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetChannelWorkspaceConnections executes SLACK_GET_WORKSPACE_CONNECTIONS_FOR_CHANNEL (Get workspace connections for channel).

```go
func (c *Client) GetConversationInfo(ctx context.Context, in GetConversationInfoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetConversationInfoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetConversationInfo executes SLACK_RETRIEVE_CONVERSATION_INFORMATION (Retrieve conversation information).

```go
func (c *Client) GetFileInfo(ctx context.Context, in GetFileInfoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetFileInfoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetFileInfo executes SLACK_RETRIEVE_DETAILED_INFORMATION_ABOUT_A_FILE (Retrieve detailed file information).

```go
func (c *Client) GetMessagePermalink(ctx context.Context, in GetMessagePermalinkParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetMessagePermalinkParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetMessagePermalink executes SLACK_RETRIEVE_MESSAGE_PERMALINK_URL (Retrieve message permalink).

```go
func (c *Client) GetReminder(ctx context.Context, in GetReminderParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetReminderParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetReminder executes SLACK_GET_REMINDER (Get reminder information).

```go
func (c *Client) GetRemoteFile(ctx context.Context, in GetRemoteFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetRemoteFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetRemoteFile executes SLACK_GET_REMOTE_FILE (Get remote file).

```go
func (c *Client) GetSCIMConfig(ctx context.Context, in GetSCIMConfigParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetSCIMConfigParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetSCIMConfig executes SLACK_SCIM_GET_CONFIG (Get SCIM service provider configuration).

```go
func (c *Client) GetSearchCapabilities(ctx context.Context, in GetSearchCapabilitiesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetSearchCapabilitiesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetSearchCapabilities executes SLACK_ASSISTANT_SEARCH_INFO (Check search capabilities).

```go
func (c *Client) GetSlackListItem(ctx context.Context, in GetSlackListItemParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetSlackListItemParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetSlackListItem executes SLACK_GET_SLACK_LIST_ITEM (Get Slack List item).

```go
func (c *Client) GetTeamProfile(ctx context.Context, in GetTeamProfileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetTeamProfileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetTeamProfile executes SLACK_GET_TEAM_PROFILE (Retrieve team profile details).

```go
func (c *Client) GetUnreadMessagesFromUser(ctx context.Context, in GetUnreadMessagesFromUserParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetUnreadMessagesFromUserParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetUnreadMessagesFromUser executes SLACK_GET_UNREAD_MESSAGES_FROM_USER (Get unread messages from user).

```go
func (c *Client) GetUserDNDStatus(ctx context.Context, in GetUserDNDStatusParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetUserDNDStatusParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetUserDNDStatus executes SLACK_RETRIEVE_CURRENT_USER_DND_STATUS (Retrieve user DND status).

```go
func (c *Client) GetUserIdentity(ctx context.Context, in GetUserIdentityParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetUserIdentityParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetUserIdentity executes SLACK_RETRIEVE_A_USER_S_IDENTITY_DETAILS (Retrieve a user's identity details).

```go
func (c *Client) GetUserInfo(ctx context.Context, in GetUserInfoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetUserInfoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetUserInfo executes SLACK_RETRIEVE_DETAILED_USER_INFORMATION (Retrieve detailed user information).

```go
func (c *Client) GetUserPresence(ctx context.Context, in GetUserPresenceParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetUserPresenceParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetUserPresence executes SLACK_GET_USER_PRESENCE (Retrieve user presence).

```go
func (c *Client) GetUserProfile(ctx context.Context, in GetUserProfileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetUserProfileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetUserProfile executes SLACK_RETRIEVE_USER_PROFILE_INFORMATION (Retrieve user profile information).

```go
func (c *Client) GetUsersDNDStatus(ctx context.Context, in GetUsersDNDStatusParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetUsersDNDStatusParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetUsersDNDStatus executes SLACK_GET_USER_DND_STATUS (Get team DND status).

```go
func (c *Client) GetWorkspaceSettings(ctx context.Context, in GetWorkspaceSettingsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetWorkspaceSettingsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetWorkspaceSettings executes SLACK_GET_WORKSPACE_SETTINGS (Fetch workspace settings information).

```go
func (c *Client) InviteUserToWorkspace(ctx context.Context, in InviteUserToWorkspaceParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in InviteUserToWorkspaceParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

InviteUserToWorkspace executes SLACK_INVITE_USER_TO_WORKSPACE (Invite user to workspace).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) InviteUsersToChannel(ctx context.Context, in InviteUsersToChannelParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in InviteUsersToChannelParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

InviteUsersToChannel executes SLACK_INVITE_USERS_TO_A_SLACK_CHANNEL (Invite users to a Slack channel).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) InviteUsersToEnterpriseChannel(ctx context.Context, in InviteUsersToEnterpriseChannelParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in InviteUsersToEnterpriseChannelParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

InviteUsersToEnterpriseChannel executes SLACK_INVITE_USER_TO_CHANNEL (Invite users to channel).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) JoinConversation(ctx context.Context, in JoinConversationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in JoinConversationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

JoinConversation executes SLACK_JOIN_AN_EXISTING_CONVERSATION (Join conversation by channel id).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) LeaveConversation(ctx context.Context, in LeaveConversationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in LeaveConversationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

LeaveConversation executes SLACK_LEAVE_CONVERSATION (Leave conversation channel).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) LeaveConversationLegacy(ctx context.Context, in LeaveConversationLegacyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in LeaveConversationLegacyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

LeaveConversationLegacy executes SLACK_LEAVE_A_CONVERSATION (Leave conversation channel).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ListAdminAppRequests(ctx context.Context, in ListAdminAppRequestsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdminAppRequestsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdminAppRequests executes SLACK_LIST_ADMIN_APPS_REQUESTS (List app requests).

```go
func (c *Client) ListAdminEmojis(ctx context.Context, in ListAdminEmojisParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdminEmojisParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdminEmojis executes SLACK_LIST_ADMIN_EMOJI (List admin emoji).

```go
func (c *Client) ListAllChannels(ctx context.Context, in ListAllChannelsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAllChannelsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAllChannels executes SLACK_LIST_ALL_CHANNELS (List all channels).

```go
func (c *Client) ListAllUsers(ctx context.Context, in ListAllUsersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAllUsersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAllUsers executes SLACK_LIST_ALL_USERS (List all users).

```go
func (c *Client) ListApprovedAdminApps(ctx context.Context, in ListApprovedAdminAppsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListApprovedAdminAppsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListApprovedAdminApps executes SLACK_LIST_ADMIN_APPS_APPROVED (List approved apps).

```go
func (c *Client) ListApprovedInviteRequests(ctx context.Context, in ListApprovedInviteRequestsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListApprovedInviteRequestsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListApprovedInviteRequests executes SLACK_LIST_APPROVED_WORKSPACE_INVITE_REQUESTS (List approved workspace invite requests).

```go
func (c *Client) ListAuthTeams(ctx context.Context, in ListAuthTeamsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAuthTeamsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAuthTeams executes SLACK_LIST_AUTH_TEAMS (List authorized teams).

```go
func (c *Client) ListAvailableWorkspaces(ctx context.Context, in ListAvailableWorkspacesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAvailableWorkspacesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAvailableWorkspaces executes SLACK_LIST_AVAILABLE_WORKSPACES (List available workspaces).

```go
func (c *Client) ListCanvasesLegacy(ctx context.Context, in ListCanvasesLegacyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListCanvasesLegacyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListCanvasesLegacy executes SLACK_LIST_CANVASES (List Slack Canvases (Deprecated)).

Deprecated: Marked deprecated in the Composio Slack toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) ListChannelBookmarks(ctx context.Context, in ListChannelBookmarksParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListChannelBookmarksParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListChannelBookmarks executes SLACK_LIST_CHANNEL_BOOKMARKS (List channel bookmarks).

```go
func (c *Client) ListChannelIDPGroups(ctx context.Context, in ListChannelIDPGroupsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListChannelIDPGroupsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListChannelIDPGroups executes SLACK_LIST_IDP_GROUPS_LINKED_TO_CHANNEL (List IDP groups linked to channel).

```go
func (c *Client) ListConversationMembers(ctx context.Context, in ListConversationMembersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListConversationMembersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListConversationMembers executes SLACK_RETRIEVE_CONVERSATION_MEMBERS_LIST (Get conversation members).

```go
func (c *Client) ListConversations(ctx context.Context, in ListConversationsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListConversationsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListConversations executes SLACK_LIST_CONVERSATIONS (List conversations).

```go
func (c *Client) ListCustomEmojis(ctx context.Context, in ListCustomEmojisParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListCustomEmojisParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListCustomEmojis executes SLACK_LIST_CUSTOM_EMOJIS (List team custom emojis).

```go
func (c *Client) ListDeniedInviteRequests(ctx context.Context, in ListDeniedInviteRequestsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListDeniedInviteRequestsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListDeniedInviteRequests executes SLACK_LIST_DENIED_WORKSPACE_INVITE_REQUESTS (List denied workspace invite requests).

```go
func (c *Client) ListEnterpriseTeams(ctx context.Context, in ListEnterpriseTeamsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListEnterpriseTeamsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListEnterpriseTeams executes SLACK_LIST_ENTERPRISE_TEAMS (List Enterprise teams).

```go
func (c *Client) ListFiles(ctx context.Context, in ListFilesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListFilesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListFiles executes SLACK_LIST_FILES_WITH_FILTERS_IN_SLACK (List Slack files).

```go
func (c *Client) ListPendingInviteRequests(ctx context.Context, in ListPendingInviteRequestsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPendingInviteRequestsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPendingInviteRequests executes SLACK_LIST_PENDING_WORKSPACE_INVITE_REQUESTS (List pending workspace invite requests).

```go
func (c *Client) ListPinnedItems(ctx context.Context, in ListPinnedItemsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPinnedItemsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPinnedItems executes SLACK_LIST_PINNED_ITEMS (List pinned items in a channel).

```go
func (c *Client) ListReminders(ctx context.Context, in ListRemindersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListRemindersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListReminders executes SLACK_LIST_REMINDERS (List reminders).

```go
func (c *Client) ListRemoteFiles(ctx context.Context, in ListRemoteFilesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListRemoteFilesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListRemoteFiles executes SLACK_LIST_REMOTE_FILES (List remote files).

```go
func (c *Client) ListRestrictedAdminApps(ctx context.Context, in ListRestrictedAdminAppsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListRestrictedAdminAppsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListRestrictedAdminApps executes SLACK_LIST_RESTRICTED_APPS (List Restricted Apps).

```go
func (c *Client) ListScheduledMessages(ctx context.Context, in ListScheduledMessagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListScheduledMessagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListScheduledMessages executes SLACK_LIST_SCHEDULED_MESSAGES (List scheduled messages).

```go
func (c *Client) ListSlackListItems(ctx context.Context, in ListSlackListItemsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListSlackListItemsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListSlackListItems executes SLACK_LIST_SLACK_LIST_ITEMS (List Slack List items).

```go
func (c *Client) ListStarredItems(ctx context.Context, in ListStarredItemsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListStarredItemsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListStarredItems executes SLACK_LIST_STARRED_ITEMS (List starred items).

```go
func (c *Client) ListUnreadChannelMessages(ctx context.Context, in ListUnreadChannelMessagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListUnreadChannelMessagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListUnreadChannelMessages executes SLACK_LIST_UNREAD_CHANNEL_MESSAGES (List unread channel messages).

```go
func (c *Client) ListUserGroupMembers(ctx context.Context, in ListUserGroupMembersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListUserGroupMembersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListUserGroupMembers executes SLACK_LIST_USER_GROUP_MEMBERS (List all users in a user group).

```go
func (c *Client) ListUserGroups(ctx context.Context, in ListUserGroupsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListUserGroupsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListUserGroups executes SLACK_LIST_USER_GROUPS (List user groups).

```go
func (c *Client) ListUserReactions(ctx context.Context, in ListUserReactionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListUserReactionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListUserReactions executes SLACK_LIST_USER_REACTIONS (List user reactions).

```go
func (c *Client) ListWorkspaceAdmins(ctx context.Context, in ListWorkspaceAdminsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListWorkspaceAdminsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListWorkspaceAdmins executes SLACK_LIST_WORKSPACE_ADMINS (List workspace admins).

```go
func (c *Client) ListWorkspaceOwners(ctx context.Context, in ListWorkspaceOwnersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListWorkspaceOwnersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListWorkspaceOwners executes SLACK_LIST_WORKSPACE_OWNERS (List workspace owners).

```go
func (c *Client) ListWorkspaceUsers(ctx context.Context, in ListWorkspaceUsersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListWorkspaceUsersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListWorkspaceUsers executes SLACK_LIST_WORKSPACE_USERS (List admin users).

```go
func (c *Client) LookupCanvasSections(ctx context.Context, in LookupCanvasSectionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in LookupCanvasSectionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

LookupCanvasSections executes SLACK_LOOKUP_CANVAS_SECTIONS (Lookup Canvas Sections).

```go
func (c *Client) OpenDM(ctx context.Context, in OpenDMParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in OpenDMParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

OpenDM executes SLACK_OPEN_DM (Open DM).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) PinItem(ctx context.Context, in PinItemParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PinItemParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

PinItem executes SLACK_PIN_ITEM (Pin an item to a channel).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) RTMConnect(ctx context.Context, in RTMConnectParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RTMConnectParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RTMConnect executes SLACK_RTM_CONNECT (Start RTM session).

```go
func (c *Client) RTMStartLegacy(ctx context.Context, in RTMStartLegacyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RTMStartLegacyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RTMStartLegacy executes SLACK_RTM_START (Start RTM session).

Deprecated: Marked deprecated in the Composio Slack toolkit documentation. Prefer [Client.RTMConnect].

```go
func (c *Client) ReadAuditLogs(ctx context.Context, in ReadAuditLogsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ReadAuditLogsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ReadAuditLogs executes SLACK_READ_AUDIT_LOGS (Read Audit Logs).

```go
func (c *Client) ReadThread(ctx context.Context, req ReadThreadRequest) (ThreadResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req ReadThreadRequest`
- **Retornos:** `ThreadResult`, `error`

ReadThread fetches a complete Slack thread in chronological order via
SLACK_FETCH_MESSAGE_THREAD_FROM_A_CONVERSATION.

Pagination stops cleanly when Slack returns no further cursor, when MaxPages
or MaxMessages is reached, or with [ErrRepeatedCursor] (returning messages
already read) if Slack repeats a cursor.

```go
func (c *Client) RemoveCallParticipants(ctx context.Context, in RemoveCallParticipantsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RemoveCallParticipantsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RemoveCallParticipants executes SLACK_REMOVE_CALL_PARTICIPANTS (Remove call participants).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) RemoveEmoji(ctx context.Context, in RemoveEmojiParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RemoveEmojiParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RemoveEmoji executes SLACK_REMOVE_EMOJI (Remove emoji).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) RemoveReaction(ctx context.Context, in RemoveReactionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RemoveReactionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RemoveReaction executes SLACK_REMOVE_REACTION_FROM_ITEM (Remove reaction from item).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) RemoveRemoteFile(ctx context.Context, in RemoveRemoteFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RemoveRemoteFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RemoveRemoteFile executes SLACK_REMOVE_REMOTE_FILE (Remove remote file).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) RemoveStar(ctx context.Context, in RemoveStarParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RemoveStarParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RemoveStar executes SLACK_REMOVE_STAR (Remove a star from an item).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) RemoveUserFromConversation(ctx context.Context, in RemoveUserFromConversationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RemoveUserFromConversationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RemoveUserFromConversation executes SLACK_REMOVE_USER_FROM_CONVERSATION (Remove user from conversation).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) RemoveUserFromWorkspace(ctx context.Context, in RemoveUserFromWorkspaceParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RemoveUserFromWorkspaceParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RemoveUserFromWorkspace executes SLACK_REMOVE_USER_FROM_WORKSPACE (Remove user from workspace).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) RenameConversation(ctx context.Context, in RenameConversationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RenameConversationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RenameConversation executes SLACK_RENAME_CONVERSATION (Rename a conversation).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) RenameEmoji(ctx context.Context, in RenameEmojiParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RenameEmojiParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RenameEmoji executes SLACK_RENAME_EMOJI (Rename an emoji).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ReplyThread(ctx context.Context, req ReplyThreadRequest) (WriteMessageResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req ReplyThreadRequest`
- **Retornos:** `WriteMessageResult`, `error`

ReplyThread posts a Markdown reply to an existing Slack thread via
SLACK_SEND_MESSAGE (opening the DM first via SLACK_OPEN_DM when UserIDs is
supplied).

Broadcast and user-group mentions are refused with
[ErrBroadcastMentionNotAllowed] unless AllowBroadcastMentions is true. This
write operation is never retried automatically.

```go
func (c *Client) ReserveFileUpload(ctx context.Context, in ReserveFileUploadParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ReserveFileUploadParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ReserveFileUpload executes SLACK_RESERVE_FILE_UPLOAD (Reserve Slack file upload).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ResetUserSessions(ctx context.Context, in ResetUserSessionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ResetUserSessionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ResetUserSessions executes SLACK_RESET_USER_SESSIONS (Reset user sessions).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) RestrictAppInstallation(ctx context.Context, in RestrictAppInstallationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RestrictAppInstallationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RestrictAppInstallation executes SLACK_RESTRICT_APP_INSTALLATION (Restrict app installation).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) RevokeFilePublicSharing(ctx context.Context, in RevokeFilePublicSharingParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RevokeFilePublicSharingParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RevokeFilePublicSharing executes SLACK_REVOKE_FILE_PUBLIC_SHARING (Revoke a file's public url).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ScheduleMessage(ctx context.Context, in ScheduleMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ScheduleMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ScheduleMessage executes SLACK_SCHEDULE_MESSAGE (Schedule message).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) SchedulePost(ctx context.Context, req SchedulePostRequest) (SchedulePostResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req SchedulePostRequest`
- **Retornos:** `SchedulePostResult`, `error`

SchedulePost schedules a Markdown message for future delivery via
SLACK_SCHEDULE_MESSAGE (up to 120 days in advance).

Broadcast and user-group mentions are refused with
[ErrBroadcastMentionNotAllowed] unless AllowBroadcastMentions is true. This
write operation is never retried automatically.

```go
func (c *Client) SearchAll(ctx context.Context, in SearchAllParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SearchAllParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SearchAll executes SLACK_SEARCH_ALL (Search all content).

```go
func (c *Client) SearchContext(ctx context.Context, in SearchContextParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SearchContextParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SearchContext executes SLACK_ASSISTANT_SEARCH_CONTEXT (Real-time search).

```go
func (c *Client) SearchEnterpriseChannels(ctx context.Context, in SearchEnterpriseChannelsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SearchEnterpriseChannelsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SearchEnterpriseChannels executes SLACK_ADMIN_CONVERSATIONS_SEARCH (Search for channels in Enterprise organization).

```go
func (c *Client) SearchFiles(ctx context.Context, in SearchFilesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SearchFilesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SearchFiles executes SLACK_SEARCH_FILES (Search Slack files).

```go
func (c *Client) SearchMessages(ctx context.Context, in SearchMessagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SearchMessagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SearchMessages executes SLACK_SEARCH_MESSAGES (Search messages).

```go
func (c *Client) SendEphemeralMessage(ctx context.Context, in SendEphemeralMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SendEphemeralMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SendEphemeralMessage executes SLACK_SEND_EPHEMERAL_MESSAGE (Send ephemeral message).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) SendMeMessage(ctx context.Context, in SendMeMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SendMeMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SendMeMessage executes SLACK_SEND_ME_MESSAGE (Share a me message in a channel).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) SendMessage(ctx context.Context, in SendMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SendMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SendMessage executes SLACK_SEND_MESSAGE (Send message).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) SendMessageLegacy(ctx context.Context, in SendMessageLegacyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SendMessageLegacyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SendMessageLegacy executes SLACK_CHAT_POST_MESSAGE (Send message).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

Deprecated: Marked deprecated in the Composio Slack toolkit documentation. Prefer [Client.SendMessage].

```go
func (c *Client) SetAdminUser(ctx context.Context, in SetAdminUserParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetAdminUserParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetAdminUser executes SLACK_SET_ADMIN_USER (Set admin user).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) SetCanvasAccess(ctx context.Context, in SetCanvasAccessParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetCanvasAccessParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetCanvasAccess executes SLACK_SET_CANVAS_ACCESS (Set canvas access).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SetChannelWorkspaces(ctx context.Context, in SetChannelWorkspacesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetChannelWorkspacesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetChannelWorkspaces executes SLACK_SET_WORKSPACES_FOR_CHANNEL (Set workspaces for channel).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SetConversationPrefs(ctx context.Context, in SetConversationPrefsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetConversationPrefsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetConversationPrefs executes SLACK_SET_CONVERSATION_PREFS (Set conversation preferences).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SetConversationPurpose(ctx context.Context, in SetConversationPurposeParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetConversationPurposeParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetConversationPurpose executes SLACK_SET_CONVERSATION_PURPOSE (Set a conversation's purpose).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SetConversationTopic(ctx context.Context, in SetConversationTopicParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetConversationTopicParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetConversationTopic executes SLACK_SET_THE_TOPIC_OF_A_CONVERSATION (Set conversation topic).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SetDNDDuration(ctx context.Context, in SetDNDDurationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetDNDDurationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetDNDDuration executes SLACK_SET_DND_DURATION (Set DND duration).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SetDefaultChannels(ctx context.Context, in SetDefaultChannelsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetDefaultChannelsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetDefaultChannels executes SLACK_SET_DEFAULT_CHANNELS (Set default channels).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SetProfilePhoto(ctx context.Context, in SetProfilePhotoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetProfilePhotoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetProfilePhoto executes SLACK_SET_PROFILE_PHOTO (Set profile photo).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SetReadCursor(ctx context.Context, in SetReadCursorParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetReadCursorParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetReadCursor executes SLACK_SET_READ_CURSOR_IN_A_CONVERSATION (Set conversation read cursor).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SetSlackListAccess(ctx context.Context, in SetSlackListAccessParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetSlackListAccessParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetSlackListAccess executes SLACK_SET_SLACK_LIST_ACCESS (Set Slack List access).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SetStatusLegacy(ctx context.Context, in SetStatusLegacyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetStatusLegacyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetStatusLegacy executes SLACK_SET_STATUS (Set Slack user profile information).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SetUserActiveLegacy(ctx context.Context, in SetUserActiveLegacyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetUserActiveLegacyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetUserActiveLegacy executes SLACK_SET_USER_ACTIVE (Mark user as active).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Slack toolkit documentation. Prefer [Client.SetUserPresence].

```go
func (c *Client) SetUserPresence(ctx context.Context, in SetUserPresenceParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetUserPresenceParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetUserPresence executes SLACK_SET_USER_PRESENCE (Set user presence).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SetUserPresenceLegacy(ctx context.Context, in SetUserPresenceLegacyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetUserPresenceLegacyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetUserPresenceLegacy executes SLACK_MANUALLY_SET_USER_PRESENCE (Set user presence).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SetUserProfile(ctx context.Context, in SetUserProfileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetUserProfileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetUserProfile executes SLACK_SET_USER_PROFILE (Set Slack user profile information).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SetWorkspaceDescription(ctx context.Context, in SetWorkspaceDescriptionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetWorkspaceDescriptionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetWorkspaceDescription executes SLACK_SET_WORKSPACE_DESCRIPTION (Set workspace description).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SetWorkspaceIcon(ctx context.Context, in SetWorkspaceIconParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetWorkspaceIconParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetWorkspaceIcon executes SLACK_SET_WORKSPACE_ICON (Set workspace icon).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SetWorkspaceName(ctx context.Context, in SetWorkspaceNameParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetWorkspaceNameParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetWorkspaceName executes SLACK_SET_WORKSPACE_NAME (Set workspace name).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SetWorkspaceOwner(ctx context.Context, in SetWorkspaceOwnerParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetWorkspaceOwnerParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetWorkspaceOwner executes SLACK_SET_WORKSPACE_OWNER (Set workspace owner).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) ShareRemoteFile(ctx context.Context, in ShareRemoteFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ShareRemoteFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ShareRemoteFile executes SLACK_SHARE_REMOTE_FILE (Share a remote file in channels).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) StartCall(ctx context.Context, in StartCallParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in StartCallParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

StartCall executes SLACK_START_CALL (Start call).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) TestAuth(ctx context.Context, in TestAuthParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in TestAuthParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

TestAuth executes SLACK_TEST_AUTH (Test authentication).

```go
func (c *Client) UnarchiveChannel(ctx context.Context, in UnarchiveChannelParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UnarchiveChannelParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UnarchiveChannel executes SLACK_UNARCHIVE_CHANNEL (Unarchive channel).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UnpinItem(ctx context.Context, in UnpinItemParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UnpinItemParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UnpinItem executes SLACK_UNPIN_ITEM (Unpin message from channel).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateCallInfo(ctx context.Context, in UpdateCallInfoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateCallInfoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateCallInfo executes SLACK_UPDATE_CALL_INFO (Update call information).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateMessage(ctx context.Context, in UpdateMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateMessage executes SLACK_UPDATES_A_SLACK_MESSAGE (Update a Slack message).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateRemoteFile(ctx context.Context, in UpdateRemoteFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateRemoteFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateRemoteFile executes SLACK_UPDATE_REMOTE_FILE (Update an existing remote file).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateSlackList(ctx context.Context, in UpdateSlackListParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateSlackListParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateSlackList executes SLACK_UPDATE_SLACK_LIST (Update Slack List).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateSlackListItem(ctx context.Context, in UpdateSlackListItemParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateSlackListItemParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateSlackListItem executes SLACK_UPDATE_SLACK_LIST_ITEM (Update Slack List item).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateUserGroup(ctx context.Context, in UpdateUserGroupParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateUserGroupParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateUserGroup executes SLACK_UPDATE_USER_GROUP (Update Slack user group).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateUserGroupMembers(ctx context.Context, in UpdateUserGroupMembersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateUserGroupMembersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateUserGroupMembers executes SLACK_UPDATE_USER_GROUP_MEMBERS (Update user group members).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UploadFile(ctx context.Context, in UploadFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UploadFile executes SLACK_UPLOAD_OR_CREATE_A_FILE_IN_SLACK (Upload or create a file in Slack).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) UploadStream(ctx context.Context, req UploadStreamRequest) (UploadStreamResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req UploadStreamRequest`
- **Retornos:** `UploadStreamResult`, `error`

UploadStream uploads a file in streaming fashion using Slack's two-step
external upload flow: SLACK_RESERVE_FILE_UPLOAD -> direct HTTP POST ->
SLACK_COMPLETE_EXTERNAL_FILE_UPLOAD.

The temporary upload URL returned by Slack is treated as a secret and never
appears in returned errors, String(), or GoString(). Broadcast and user-group
mentions in InitialComment are refused with [ErrBroadcastMentionNotAllowed]
unless AllowBroadcastMentions is true. Write steps are never retried
automatically.

```go
func (c *Client) Version() string
```

- **Retornos:** `string`

Version returns the active pinned Slack toolkit version.

```go
func (c *Client) WhoAmI(ctx context.Context, in WhoAmIParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in WhoAmIParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

WhoAmI executes SLACK_WHO_AM_I (Who Am I).

```go
func (c *Client) WriteMessage(ctx context.Context, req WriteMessageRequest) (WriteMessageResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req WriteMessageRequest`
- **Retornos:** `WriteMessageResult`, `error`

WriteMessage posts a Markdown message to a Slack channel, private group, or
direct message conversation via SLACK_SEND_MESSAGE (opening the DM first via
SLACK_OPEN_DM when UserIDs is supplied).

Broadcast and user-group mentions (<!channel>, <!here>, <!everyone>,
<!subteam^ID>) are refused with [ErrBroadcastMentionNotAllowed] unless
AllowBroadcastMentions is true. This write operation is never retried
automatically.

#### `type CloseDMParams` (struct)

```go
type CloseDMParams struct {
	// Channel: The ID of the direct message or multi-person direct message channel to close.
	Channel string `json:"channel"`
}
```

CloseDMParams holds input parameters for [Client.CloseDM] (SLACK_CLOSE_DM).

**Campos:**

- `Channel` (`string`) — tag ``json:"channel"``: Channel: The ID of the direct message or multi-person direct message channel to close.

#### `type CompleteExternalFileUploadParams` (struct)

```go
type CompleteExternalFileUploadParams struct {
	// Files: One or more reserved Slack file IDs with optional titles.
	Files []json.RawMessage `json:"files"`
	// Blocks: Block Kit blocks for the file-share message; serialized for Slack, which ignores them when initial_comment is set.
	Blocks []json.RawMessage `json:"blocks,omitzero"`
	// Channels: Comma-separated channel or user IDs where the files will be shared, up to 100 destinations.
	Channels string `json:"channels,omitzero"`
	// ThreadTs: Parent message timestamp when sharing the files as a thread reply.
	ThreadTs string `json:"thread_ts,omitzero"`
	// ChannelID: Channel where the completed files will be shared; omit to keep them private.
	ChannelID string `json:"channel_id,omitzero"`
	// InitialComment: Comment introducing the shared files.
	InitialComment string `json:"initial_comment,omitzero"`
}
```

CompleteExternalFileUploadParams holds input parameters for [Client.CompleteExternalFileUpload] (SLACK_COMPLETE_EXTERNAL_FILE_UPLOAD).

**Campos:**

- `Files` (`[]json.RawMessage`) — tag ``json:"files"``: Files: One or more reserved Slack file IDs with optional titles.
- `Blocks` (`[]json.RawMessage`) — tag ``json:"blocks,omitzero"``: Blocks: Block Kit blocks for the file-share message; serialized for Slack, which ignores them when initial_comment is set.
- `Channels` (`string`) — tag ``json:"channels,omitzero"``: Channels: Comma-separated channel or user IDs where the files will be shared, up to 100 destinations.
- `ThreadTs` (`string`) — tag ``json:"thread_ts,omitzero"``: ThreadTs: Parent message timestamp when sharing the files as a thread reply.
- `ChannelID` (`string`) — tag ``json:"channel_id,omitzero"``: ChannelID: Channel where the completed files will be shared; omit to keep them private.
- `InitialComment` (`string`) — tag ``json:"initial_comment,omitzero"``: InitialComment: Comment introducing the shared files.

#### `type ConvertChannelToPrivateParams` (struct)

```go
type ConvertChannelToPrivateParams struct {
	// Name: Optional name parameter.
	Name string `json:"name,omitzero"`
	// ChannelID: The ID of the public channel to convert to private.
	ChannelID string `json:"channel_id"`
}
```

ConvertChannelToPrivateParams holds input parameters for [Client.ConvertChannelToPrivate] (SLACK_CONVERT_CHANNEL_TO_PRIVATE).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: Optional name parameter.
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The ID of the public channel to convert to private.

#### `type CreateCanvasParams` (struct)

```go
type CreateCanvasParams struct {
	// Title: The title of the canvas to create.
	Title string `json:"title,omitzero"`
	// ChannelID: Optional channel ID (e.g., 'C1234567890').
	ChannelID string `json:"channel_id,omitzero"`
	// DocumentContent: Optional canvas content in Slack's document format.
	DocumentContent json.RawMessage `json:"document_content,omitzero"`
}
```

CreateCanvasParams holds input parameters for [Client.CreateCanvas] (SLACK_CREATE_CANVAS).

**Campos:**

- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: The title of the canvas to create.
- `ChannelID` (`string`) — tag ``json:"channel_id,omitzero"``: ChannelID: Optional channel ID (e.g., 'C1234567890').
- `DocumentContent` (`json.RawMessage`) — tag ``json:"document_content,omitzero"``: DocumentContent: Optional canvas content in Slack's document format.

#### `type CreateChannelCanvasParams` (struct)

```go
type CreateChannelCanvasParams struct {
	// Title: Title for the newly created channel canvas.
	Title string `json:"title,omitzero"`
	// ChannelID: ID of the Slack channel that will own and display the canvas.
	ChannelID string `json:"channel_id"`
	// DocumentContent: Initial markdown content for a Slack channel canvas.
	DocumentContent json.RawMessage `json:"document_content,omitzero"`
}
```

CreateChannelCanvasParams holds input parameters for [Client.CreateChannelCanvas] (SLACK_CREATE_CHANNEL_CANVAS).

**Campos:**

- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: Title for the newly created channel canvas.
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: ID of the Slack channel that will own and display the canvas.
- `DocumentContent` (`json.RawMessage`) — tag ``json:"document_content,omitzero"``: DocumentContent: Initial markdown content for a Slack channel canvas.

#### `type CreateChannelParams` (struct)

```go
type CreateChannelParams struct {
	// Name: Name of the public or private channel to create Must be lowercase, unique, and contain no spaces or periods; max 80 characters.
	Name string `json:"name"`
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
	// IsPrivate: Create a private channel instead of a public one.
	IsPrivate *bool `json:"is_private,omitzero"`
}
```

CreateChannelParams holds input parameters for [Client.CreateChannel] (SLACK_CREATE_CHANNEL).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name of the public or private channel to create Must be lowercase, unique, and contain no spaces or periods; max 80 characters.
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID of the Slack workspace (team) to operate on, e.g.
- `IsPrivate` (`*bool`) — tag ``json:"is_private,omitzero"``: IsPrivate: Create a private channel instead of a public one.

#### `type CreateEnterpriseChannelParams` (struct)

```go
type CreateEnterpriseChannelParams struct {
	// Name: Name for the new channel.
	Name string `json:"name"`
	// TeamID: Workspace (team) ID for channel creation (e.g., T123ABCDEFG).
	TeamID string `json:"team_id,omitzero"`
	// OrgWide: Set to `true` to make the channel available org-wide.
	OrgWide *bool `json:"org_wide,omitzero"`
	// IsPrivate: Set to `true` to make the channel private, or `false` for public.
	IsPrivate bool `json:"is_private"`
	// Description: Optional description for the channel (e.g., 'Discussion about Q4 marketing strategies').
	Description string `json:"description,omitzero"`
}
```

CreateEnterpriseChannelParams holds input parameters for [Client.CreateEnterpriseChannel] (SLACK_CREATE_CHANNEL_BASED_CONVERSATION).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name for the new channel.
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: Workspace (team) ID for channel creation (e.g., T123ABCDEFG).
- `OrgWide` (`*bool`) — tag ``json:"org_wide,omitzero"``: OrgWide: Set to `true` to make the channel available org-wide.
- `IsPrivate` (`bool`) — tag ``json:"is_private"``: IsPrivate: Set to `true` to make the channel private, or `false` for public.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Optional description for the channel (e.g., 'Discussion about Q4 marketing strategies').

#### `type CreateEnterpriseTeamParams` (struct)

```go
type CreateEnterpriseTeamParams struct {
	// TeamName: Team name (for example, Slack Softball Team).
	TeamName string `json:"team_name"`
	// TeamDomain: Team domain (for example, slacksoftballteam).
	TeamDomain string `json:"team_domain"`
	// TeamDescription: Description for the team.
	TeamDescription string `json:"team_description,omitzero"`
	// TeamDiscoverability: Enum for team discoverability options.
	TeamDiscoverability string `json:"team_discoverability,omitzero"`
}
```

CreateEnterpriseTeamParams holds input parameters for [Client.CreateEnterpriseTeam] (SLACK_CREATE_ENTERPRISE_TEAM).

**Campos:**

- `TeamName` (`string`) — tag ``json:"team_name"``: TeamName: Team name (for example, Slack Softball Team).
- `TeamDomain` (`string`) — tag ``json:"team_domain"``: TeamDomain: Team domain (for example, slacksoftballteam).
- `TeamDescription` (`string`) — tag ``json:"team_description,omitzero"``: TeamDescription: Description for the team.
- `TeamDiscoverability` (`string`) — tag ``json:"team_discoverability,omitzero"``: TeamDiscoverability: Enum for team discoverability options.

#### `type CreateReminderParams` (struct)

```go
type CreateReminderParams struct {
	// Text: The textual content of the reminder message.
	Text string `json:"text"`
	// Time: Specifies when the reminder should occur.
	Time string `json:"time"`
	// User: The ID of the user who will receive the reminder (e.g., 'U012AB3CD4E').
	User string `json:"user,omitzero"`
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
}
```

CreateReminderParams holds input parameters for [Client.CreateReminder] (SLACK_CREATE_A_REMINDER).

**Campos:**

- `Text` (`string`) — tag ``json:"text"``: Text: The textual content of the reminder message.
- `Time` (`string`) — tag ``json:"time"``: Time: Specifies when the reminder should occur.
- `User` (`string`) — tag ``json:"user,omitzero"``: User: The ID of the user who will receive the reminder (e.g., 'U012AB3CD4E').
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID of the Slack workspace (team) to operate on, e.g.

#### `type CreateSlackListItemParams` (struct)

```go
type CreateSlackListItemParams struct {
	// ListID: ID of the Slack List to add the item (row) to, e.g.
	ListID string `json:"list_id"`
	// InitialFields: Initial cell values for the new row.
	InitialFields []json.RawMessage `json:"initial_fields,omitzero"`
	// ParentItemID: ID of an existing item (row) to attach the new row to as a subtask.
	ParentItemID string `json:"parent_item_id,omitzero"`
	// DuplicatedItemID: ID of an existing item (row) in this List to copy.
	DuplicatedItemID string `json:"duplicated_item_id,omitzero"`
}
```

CreateSlackListItemParams holds input parameters for [Client.CreateSlackListItem] (SLACK_CREATE_SLACK_LIST_ITEM).

**Campos:**

- `ListID` (`string`) — tag ``json:"list_id"``: ListID: ID of the Slack List to add the item (row) to, e.g.
- `InitialFields` (`[]json.RawMessage`) — tag ``json:"initial_fields,omitzero"``: InitialFields: Initial cell values for the new row.
- `ParentItemID` (`string`) — tag ``json:"parent_item_id,omitzero"``: ParentItemID: ID of an existing item (row) to attach the new row to as a subtask.
- `DuplicatedItemID` (`string`) — tag ``json:"duplicated_item_id,omitzero"``: DuplicatedItemID: ID of an existing item (row) in this List to copy.

#### `type CreateSlackListParams` (struct)

```go
type CreateSlackListParams struct {
	// Name: The name (title) of the Slack List to create, e.g.
	Name string `json:"name"`
	// Schema: Column definitions for the List.
	Schema []json.RawMessage `json:"schema,omitzero"`
	// TodoMode: Set to true to create the List in to-do mode, which adds Slack's built-in task-tracking columns (such as assignee, due date, and...
	TodoMode *bool `json:"todo_mode,omitzero"`
	// CopyFromListID: ID of an existing Slack List to copy the structure from, e.g.
	CopyFromListID string `json:"copy_from_list_id,omitzero"`
	// DescriptionBlocks: Rich text describing the List, shown beneath the title.
	DescriptionBlocks json.RawMessage `json:"description_blocks,omitzero"`
	// IncludeCopiedListRecords: When copying from another List via `copy_from_list_id`, set to true to also copy that List's existing items (rows) into the new List.
	IncludeCopiedListRecords *bool `json:"include_copied_list_records,omitzero"`
}
```

CreateSlackListParams holds input parameters for [Client.CreateSlackList] (SLACK_CREATE_SLACK_LIST).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: The name (title) of the Slack List to create, e.g.
- `Schema` (`[]json.RawMessage`) — tag ``json:"schema,omitzero"``: Schema: Column definitions for the List.
- `TodoMode` (`*bool`) — tag ``json:"todo_mode,omitzero"``: TodoMode: Set to true to create the List in to-do mode, which adds Slack's built-in task-tracking columns (such as assignee, due date, and...
- `CopyFromListID` (`string`) — tag ``json:"copy_from_list_id,omitzero"``: CopyFromListID: ID of an existing Slack List to copy the structure from, e.g.
- `DescriptionBlocks` (`json.RawMessage`) — tag ``json:"description_blocks,omitzero"``: DescriptionBlocks: Rich text describing the List, shown beneath the title.
- `IncludeCopiedListRecords` (`*bool`) — tag ``json:"include_copied_list_records,omitzero"``: IncludeCopiedListRecords: When copying from another List via `copy_from_list_id`, set to true to also copy that List's existing items (rows) into the new List.

#### `type CreateUserGroupParams` (struct)

```go
type CreateUserGroupParams struct {
	// Name: Unique name for the User Group.
	Name string `json:"name"`
	// Handle: Unique mention handle.
	Handle string `json:"handle,omitzero"`
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
	// Channels: Comma-separated encoded channel IDs for default channels, suggested when mentioning or inviting the group.
	Channels string `json:"channels,omitzero"`
	// Description: Short description for the User Group.
	Description string `json:"description,omitzero"`
	// IncludeCount: Include the User Group's user count in the response.
	IncludeCount *bool `json:"include_count,omitzero"`
	// EnableSection: Configure this user group to show as a sidebar section for all group members.
	EnableSection *bool `json:"enable_section,omitzero"`
	// AdditionalChannels: Comma-separated encoded channel IDs for which the User Group can custom add usergroup members to.
	AdditionalChannels string `json:"additional_channels,omitzero"`
}
```

CreateUserGroupParams holds input parameters for [Client.CreateUserGroup] (SLACK_CREATE_USER_GROUP).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Unique name for the User Group.
- `Handle` (`string`) — tag ``json:"handle,omitzero"``: Handle: Unique mention handle.
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID of the Slack workspace (team) to operate on, e.g.
- `Channels` (`string`) — tag ``json:"channels,omitzero"``: Channels: Comma-separated encoded channel IDs for default channels, suggested when mentioning or inviting the group.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Short description for the User Group.
- `IncludeCount` (`*bool`) — tag ``json:"include_count,omitzero"``: IncludeCount: Include the User Group's user count in the response.
- `EnableSection` (`*bool`) — tag ``json:"enable_section,omitzero"``: EnableSection: Configure this user group to show as a sidebar section for all group members.
- `AdditionalChannels` (`string`) — tag ``json:"additional_channels,omitzero"``: AdditionalChannels: Comma-separated encoded channel IDs for which the User Group can custom add usergroup members to.

#### `type CustomizeURLUnfurlParams` (struct)

```go
type CustomizeURLUnfurlParams struct {
	// Ts: Timestamp of the message to customize URL unfurling for.
	Ts string `json:"ts,omitzero"`
	// Source: Link source: either 'composer' or 'conversations_history'.
	Source string `json:"source,omitzero"`
	// Channel: Channel, private group, or DM channel to send message to.
	Channel string `json:"channel,omitzero"`
	// Unfurls: JSON string mapping URLs to custom unfurl content (Slack attachment format or blocks).
	Unfurls string `json:"unfurls,omitzero"`
	// Metadata: JSON object with 'entities' field providing Work Object array.
	Metadata string `json:"metadata,omitzero"`
	// UnfurlID: Link ID to unfurl.
	UnfurlID string `json:"unfurl_id,omitzero"`
	// UserAuthURL: URL-encoded custom URL for user authentication with your app to enable unfurling.
	UserAuthURL string `json:"user_auth_url,omitzero"`
	// UserAuthBlocks: JSON array of structured blocks (URL-encoded) sent as ephemeral authentication invitation.
	UserAuthBlocks string `json:"user_auth_blocks,omitzero"`
	// UserAuthMessage: Ephemeral message text prompting user authentication with your app for domain-specific unfurling.
	UserAuthMessage string `json:"user_auth_message,omitzero"`
	// UserAuthRequired: Set to `true` if user authentication is required to unfurl links for a domain, enabling an authentication flow using `user_auth_url` and...
	UserAuthRequired *bool `json:"user_auth_required,omitzero"`
}
```

CustomizeURLUnfurlParams holds input parameters for [Client.CustomizeURLUnfurl] (SLACK_CUSTOMIZE_URL_UNFURL).

**Campos:**

- `Ts` (`string`) — tag ``json:"ts,omitzero"``: Ts: Timestamp of the message to customize URL unfurling for.
- `Source` (`string`) — tag ``json:"source,omitzero"``: Source: Link source: either 'composer' or 'conversations_history'.
- `Channel` (`string`) — tag ``json:"channel,omitzero"``: Channel: Channel, private group, or DM channel to send message to.
- `Unfurls` (`string`) — tag ``json:"unfurls,omitzero"``: Unfurls: JSON string mapping URLs to custom unfurl content (Slack attachment format or blocks).
- `Metadata` (`string`) — tag ``json:"metadata,omitzero"``: Metadata: JSON object with 'entities' field providing Work Object array.
- `UnfurlID` (`string`) — tag ``json:"unfurl_id,omitzero"``: UnfurlID: Link ID to unfurl.
- `UserAuthURL` (`string`) — tag ``json:"user_auth_url,omitzero"``: UserAuthURL: URL-encoded custom URL for user authentication with your app to enable unfurling.
- `UserAuthBlocks` (`string`) — tag ``json:"user_auth_blocks,omitzero"``: UserAuthBlocks: JSON array of structured blocks (URL-encoded) sent as ephemeral authentication invitation.
- `UserAuthMessage` (`string`) — tag ``json:"user_auth_message,omitzero"``: UserAuthMessage: Ephemeral message text prompting user authentication with your app for domain-specific unfurling.
- `UserAuthRequired` (`*bool`) — tag ``json:"user_auth_required,omitzero"``: UserAuthRequired: Set to `true` if user authentication is required to unfurl links for a domain, enabling an authentication flow using `user_auth_url` and...

#### `type DeleteCanvasParams` (struct)

```go
type DeleteCanvasParams struct {
	// CanvasID: The unique identifier of the canvas to delete.
	CanvasID string `json:"canvas_id"`
}
```

DeleteCanvasParams holds input parameters for [Client.DeleteCanvas] (SLACK_DELETE_CANVAS).

**Campos:**

- `CanvasID` (`string`) — tag ``json:"canvas_id"``: CanvasID: The unique identifier of the canvas to delete.

#### `type DeleteChannelParams` (struct)

```go
type DeleteChannelParams struct {
	// ChannelID: ID of the channel to be permanently deleted.
	ChannelID string `json:"channel_id"`
}
```

DeleteChannelParams holds input parameters for [Client.DeleteChannel] (SLACK_DELETE_CHANNEL).

**Campos:**

- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: ID of the channel to be permanently deleted.

#### `type DeleteFileCommentParams` (struct)

```go
type DeleteFileCommentParams struct {
	// ID: ID of the comment to delete.
	ID string `json:"id"`
	// File: ID of the file to delete a comment from.
	File string `json:"file"`
}
```

DeleteFileCommentParams holds input parameters for [Client.DeleteFileComment] (SLACK_DELETE_FILE_COMMENT).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: ID of the comment to delete.
- `File` (`string`) — tag ``json:"file"``: File: ID of the file to delete a comment from.

#### `type DeleteFileParams` (struct)

```go
type DeleteFileParams struct {
	// File: ID of the file to delete.
	File string `json:"file"`
}
```

DeleteFileParams holds input parameters for [Client.DeleteFile] (SLACK_DELETE_FILE).

**Campos:**

- `File` (`string`) — tag ``json:"file"``: File: ID of the file to delete.

#### `type DeleteMessageParams` (struct)

```go
type DeleteMessageParams struct {
	// Ts: Timestamp of the message to be deleted.
	Ts string `json:"ts,omitzero"`
	// AsUser: Legacy parameter for classic Slack apps.
	AsUser *bool `json:"as_user,omitzero"`
	// Channel: The ID of the channel, private group, or direct message conversation containing the message to be deleted.
	Channel string `json:"channel,omitzero"`
}
```

DeleteMessageParams holds input parameters for [Client.DeleteMessage] (SLACK_DELETES_A_MESSAGE_FROM_A_CHAT).

**Campos:**

- `Ts` (`string`) — tag ``json:"ts,omitzero"``: Ts: Timestamp of the message to be deleted.
- `AsUser` (`*bool`) — tag ``json:"as_user,omitzero"``: AsUser: Legacy parameter for classic Slack apps.
- `Channel` (`string`) — tag ``json:"channel,omitzero"``: Channel: The ID of the channel, private group, or direct message conversation containing the message to be deleted.

#### `type DeleteMultipleSlackListItemsParams` (struct)

```go
type DeleteMultipleSlackListItemsParams struct {
	// IDs: Array of item (row) IDs to delete from the List in a single call, e.g.
	IDs []string `json:"ids"`
	// ListID: ID of the Slack List to delete items (rows) from, e.g.
	ListID string `json:"list_id"`
}
```

DeleteMultipleSlackListItemsParams holds input parameters for [Client.DeleteMultipleSlackListItems] (SLACK_DELETE_MULTIPLE_SLACK_LIST_ITEMS).

**Campos:**

- `IDs` (`[]string`) — tag ``json:"ids"``: IDs: Array of item (row) IDs to delete from the List in a single call, e.g.
- `ListID` (`string`) — tag ``json:"list_id"``: ListID: ID of the Slack List to delete items (rows) from, e.g.

#### `type DeleteReminderParams` (struct)

```go
type DeleteReminderParams struct {
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
	// Reminder: The unique identifier of the reminder to be deleted.
	Reminder string `json:"reminder"`
}
```

DeleteReminderParams holds input parameters for [Client.DeleteReminder] (SLACK_DELETE_REMINDER).

**Campos:**

- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID of the Slack workspace (team) to operate on, e.g.
- `Reminder` (`string`) — tag ``json:"reminder"``: Reminder: The unique identifier of the reminder to be deleted.

#### `type DeleteScheduledMessageParams` (struct)

```go
type DeleteScheduledMessageParams struct {
	// AsUser: Pass true to delete the message as the authed user with chat:write:user scope.
	AsUser *bool `json:"as_user,omitzero"`
	// Channel: ID of the channel, private group, or DM conversation where the message is scheduled.
	Channel string `json:"channel"`
	// ScheduledMessageID: Unique ID (`scheduled_message_id`) of the message to be deleted; obtained from `chat.scheduleMessage` response.
	ScheduledMessageID string `json:"scheduled_message_id"`
}
```

DeleteScheduledMessageParams holds input parameters for [Client.DeleteScheduledMessage] (SLACK_DELETE_SCHEDULED_MESSAGE).

**Campos:**

- `AsUser` (`*bool`) — tag ``json:"as_user,omitzero"``: AsUser: Pass true to delete the message as the authed user with chat:write:user scope.
- `Channel` (`string`) — tag ``json:"channel"``: Channel: ID of the channel, private group, or DM conversation where the message is scheduled.
- `ScheduledMessageID` (`string`) — tag ``json:"scheduled_message_id"``: ScheduledMessageID: Unique ID (`scheduled_message_id`) of the message to be deleted; obtained from `chat.scheduleMessage` response.

#### `type DeleteSlackListAccessParams` (struct)

```go
type DeleteSlackListAccessParams struct {
	// ListID: ID of the Slack List to revoke sharing access on, e.g.
	ListID string `json:"list_id"`
	// UserIDs: IDs of the users to revoke access from, e.g.
	UserIDs []string `json:"user_ids,omitzero"`
	// ChannelIDs: IDs of the channels to revoke access from, e.g.
	ChannelIDs []string `json:"channel_ids,omitzero"`
}
```

DeleteSlackListAccessParams holds input parameters for [Client.DeleteSlackListAccess] (SLACK_DELETE_SLACK_LIST_ACCESS).

**Campos:**

- `ListID` (`string`) — tag ``json:"list_id"``: ListID: ID of the Slack List to revoke sharing access on, e.g.
- `UserIDs` (`[]string`) — tag ``json:"user_ids,omitzero"``: UserIDs: IDs of the users to revoke access from, e.g.
- `ChannelIDs` (`[]string`) — tag ``json:"channel_ids,omitzero"``: ChannelIDs: IDs of the channels to revoke access from, e.g.

#### `type DeleteSlackListItemParams` (struct)

```go
type DeleteSlackListItemParams struct {
	// ID: ID of the item (row) to delete from the List, e.g.
	ID string `json:"id"`
	// ListID: ID of the Slack List that contains the item (row) to delete, e.g.
	ListID string `json:"list_id"`
}
```

DeleteSlackListItemParams holds input parameters for [Client.DeleteSlackListItem] (SLACK_DELETE_SLACK_LIST_ITEM).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: ID of the item (row) to delete from the List, e.g.
- `ListID` (`string`) — tag ``json:"list_id"``: ListID: ID of the Slack List that contains the item (row) to delete, e.g.

#### `type DeleteUserProfilePhotoParams` (struct)

```go
type DeleteUserProfilePhotoParams struct {
}
```

DeleteUserProfilePhotoParams holds input parameters for [Client.DeleteUserProfilePhoto] (SLACK_DELETE_USER_PROFILE_PHOTO).

#### `type DisableUserGroupParams` (struct)

```go
type DisableUserGroupParams struct {
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
	// Usergroup: Unique encoded ID of the User Group to disable.
	Usergroup string `json:"usergroup"`
	// IncludeCount: If true, include the number of users in the User Group in the response.
	IncludeCount *bool `json:"include_count,omitzero"`
}
```

DisableUserGroupParams holds input parameters for [Client.DisableUserGroup] (SLACK_DISABLE_USER_GROUP).

**Campos:**

- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID of the Slack workspace (team) to operate on, e.g.
- `Usergroup` (`string`) — tag ``json:"usergroup"``: Usergroup: Unique encoded ID of the User Group to disable.
- `IncludeCount` (`*bool`) — tag ``json:"include_count,omitzero"``: IncludeCount: If true, include the number of users in the User Group in the response.

#### `type DownloadFileParams` (struct)

```go
type DownloadFileParams struct {
	// File: ID of the file to download.
	File string `json:"file"`
	// Page: Page number of comment results to retrieve.
	Page *int64 `json:"page,omitzero"`
	// Count: Number of comments to retrieve per page.
	Count *int64 `json:"count,omitzero"`
	// Limit: The maximum number of comments to retrieve.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Pagination cursor for retrieving comments.
	Cursor string `json:"cursor,omitzero"`
}
```

DownloadFileParams holds input parameters for [Client.DownloadFile] (SLACK_DOWNLOAD_SLACK_FILE).

**Campos:**

- `File` (`string`) — tag ``json:"file"``: File: ID of the file to download.
- `Page` (`*int64`) — tag ``json:"page,omitzero"``: Page: Page number of comment results to retrieve.
- `Count` (`*int64`) — tag ``json:"count,omitzero"``: Count: Number of comments to retrieve per page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: The maximum number of comments to retrieve.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Pagination cursor for retrieving comments.

#### `type DownloadFileRequest` (struct)

```go
type DownloadFileRequest struct {
	// FileID is the Slack file ID to download (required, e.g. "F123ABCDEF0").
	FileID string
	// AllowPublicURL must be explicitly set to true, acknowledging that
	// SLACK_DOWNLOAD_SLACK_FILE converts the file to a publicly accessible URL.
	// Call [Client.RevokeFilePublicSharing] afterwards to revoke public access.
	AllowPublicURL bool
}
```

DownloadFileRequest configures [Client.DownloadTo].

**Campos:**

- `FileID` (`string`): FileID is the Slack file ID to download (required, e.g. "F123ABCDEF0").
- `AllowPublicURL` (`bool`): AllowPublicURL must be explicitly set to true, acknowledging that

#### `type DownloadFileResult` (struct)

```go
type DownloadFileResult struct {
	// FileID is the downloaded Slack file ID.
	FileID string
	// Filename is the file name reported by Slack when present.
	Filename string
	// Mimetype is the file MIME type reported by Slack when present.
	Mimetype string
	// BytesWritten is the exact number of bytes written to dst.
	BytesWritten int64
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw preserves the raw JSON payload returned by SLACK_DOWNLOAD_SLACK_FILE.
	Raw json.RawMessage
}
```

DownloadFileResult reports the downloaded file metadata from
[Client.DownloadTo]. Public URLs are omitted from String() and GoString().

**Campos:**

- `FileID` (`string`): FileID is the downloaded Slack file ID.
- `Filename` (`string`): Filename is the file name reported by Slack when present.
- `Mimetype` (`string`): Mimetype is the file MIME type reported by Slack when present.
- `BytesWritten` (`int64`): BytesWritten is the exact number of bytes written to dst.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw preserves the raw JSON payload returned by SLACK_DOWNLOAD_SLACK_FILE.

**Métodos:**

```go
func (r DownloadFileResult) GoString() string
```

- **Retornos:** `string`

GoString formats r safely for %#v without exposing public URLs.

```go
func (r DownloadFileResult) String() string
```

- **Retornos:** `string`

String formats r without exposing public URLs or raw payloads.

#### `type EditCanvasParams` (struct)

```go
type EditCanvasParams struct {
	// CanvasID: The unique identifier of the canvas to edit.
	CanvasID string `json:"canvas_id"`
	// Operation: Type of edit operation: 'replace' (replaces entire canvas or specific section if section_id provided), 'insert_after' (inserts content...
	Operation string `json:"operation,omitzero"`
	// SectionID: Section ID for targeted operations.
	SectionID string `json:"section_id,omitzero"`
	// TitleContent: The new title for the canvas in markdown format.
	TitleContent json.RawMessage `json:"title_content,omitzero"`
	// DocumentContent: The content to add/replace in Slack's document format.
	DocumentContent json.RawMessage `json:"document_content,omitzero"`
}
```

EditCanvasParams holds input parameters for [Client.EditCanvas] (SLACK_EDIT_CANVAS).

**Campos:**

- `CanvasID` (`string`) — tag ``json:"canvas_id"``: CanvasID: The unique identifier of the canvas to edit.
- `Operation` (`string`) — tag ``json:"operation,omitzero"``: Operation: Type of edit operation: 'replace' (replaces entire canvas or specific section if section_id provided), 'insert_after' (inserts content...
- `SectionID` (`string`) — tag ``json:"section_id,omitzero"``: SectionID: Section ID for targeted operations.
- `TitleContent` (`json.RawMessage`) — tag ``json:"title_content,omitzero"``: TitleContent: The new title for the canvas in markdown format.
- `DocumentContent` (`json.RawMessage`) — tag ``json:"document_content,omitzero"``: DocumentContent: The content to add/replace in Slack's document format.

#### `type EnableFilePublicSharingParams` (struct)

```go
type EnableFilePublicSharingParams struct {
	// File: The ID of the file to be shared publicly.
	File string `json:"file"`
}
```

EnableFilePublicSharingParams holds input parameters for [Client.EnableFilePublicSharing] (SLACK_ENABLE_PUBLIC_SHARING_OF_A_FILE).

**Campos:**

- `File` (`string`) — tag ``json:"file"``: File: The ID of the file to be shared publicly.

#### `type EnableUserGroupParams` (struct)

```go
type EnableUserGroupParams struct {
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
	// Usergroup: The unique encoded ID of the User Group to enable.
	Usergroup string `json:"usergroup"`
	// IncludeCount: If true, includes the count of users in the User Group in the response.
	IncludeCount *bool `json:"include_count,omitzero"`
}
```

EnableUserGroupParams holds input parameters for [Client.EnableUserGroup] (SLACK_ENABLE_USER_GROUP).

**Campos:**

- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID of the Slack workspace (team) to operate on, e.g.
- `Usergroup` (`string`) — tag ``json:"usergroup"``: Usergroup: The unique encoded ID of the User Group to enable.
- `IncludeCount` (`*bool`) — tag ``json:"include_count,omitzero"``: IncludeCount: If true, includes the count of users in the User Group in the response.

#### `type EndCallParams` (struct)

```go
type EndCallParams struct {
	// ID: Unique identifier of the call to be ended, obtained from the `calls.add` method.
	ID string `json:"id"`
	// Duration: Duration of the call in seconds.
	Duration *int64 `json:"duration,omitzero"`
}
```

EndCallParams holds input parameters for [Client.EndCall] (SLACK_END_CALL).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: Unique identifier of the call to be ended, obtained from the `calls.add` method.
- `Duration` (`*int64`) — tag ``json:"duration,omitzero"``: Duration: Duration of the call in seconds.

#### `type EndDNDParams` (struct)

```go
type EndDNDParams struct {
}
```

EndDNDParams holds input parameters for [Client.EndDND] (SLACK_END_DND).

#### `type EndSnoozeParams` (struct)

```go
type EndSnoozeParams struct {
}
```

EndSnoozeParams holds input parameters for [Client.EndSnooze] (SLACK_END_SNOOZE).

#### `type FetchConversationHistoryParams` (struct)

```go
type FetchConversationHistoryParams struct {
	// Limit: Maximum number of messages to request in this single Slack API call (1-1000).
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Pagination cursor from `response_metadata.next_cursor` of a previous response.
	Cursor string `json:"cursor,omitzero"`
	// Latest: End of the time range of messages to include in results.
	Latest string `json:"latest,omitzero"`
	// Oldest: Start of the time range of messages to include in results.
	Oldest string `json:"oldest,omitzero"`
	// Channel: The ID of the public channel, private channel, direct message, or multi-person direct message to fetch history from.
	Channel string `json:"channel"`
	// Inclusive: When true, includes messages at the exact 'oldest' or 'latest' boundary timestamps in results.
	Inclusive *bool `json:"inclusive,omitzero"`
	// IncludeAllMetadata: Return all metadata associated with messages in the conversation history.
	IncludeAllMetadata *bool `json:"include_all_metadata,omitzero"`
}
```

FetchConversationHistoryParams holds input parameters for [Client.FetchConversationHistory] (SLACK_FETCH_CONVERSATION_HISTORY).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of messages to request in this single Slack API call (1-1000).
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Pagination cursor from `response_metadata.next_cursor` of a previous response.
- `Latest` (`string`) — tag ``json:"latest,omitzero"``: Latest: End of the time range of messages to include in results.
- `Oldest` (`string`) — tag ``json:"oldest,omitzero"``: Oldest: Start of the time range of messages to include in results.
- `Channel` (`string`) — tag ``json:"channel"``: Channel: The ID of the public channel, private channel, direct message, or multi-person direct message to fetch history from.
- `Inclusive` (`*bool`) — tag ``json:"inclusive,omitzero"``: Inclusive: When true, includes messages at the exact 'oldest' or 'latest' boundary timestamps in results.
- `IncludeAllMetadata` (`*bool`) — tag ``json:"include_all_metadata,omitzero"``: IncludeAllMetadata: Return all metadata associated with messages in the conversation history.

#### `type FetchItemReactionsParams` (struct)

```go
type FetchItemReactionsParams struct {
	// File: File ID. Use instead of channel/timestamp or file comment ID.
	File string `json:"file,omitzero"`
	// Full: If true, returns the complete list of users for each reaction.
	Full *bool `json:"full,omitzero"`
	// Channel: Channel ID. Required if `timestamp` is provided and no file or file comment ID is given.
	Channel string `json:"channel,omitzero"`
	// Timestamp: Message timestamp (e.g., '1234567890.123456').
	Timestamp string `json:"timestamp,omitzero"`
	// FileComment: File comment ID. Use instead of channel/timestamp or file ID.
	FileComment string `json:"file_comment,omitzero"`
}
```

FetchItemReactionsParams holds input parameters for [Client.FetchItemReactions] (SLACK_FETCH_ITEM_REACTIONS).

**Campos:**

- `File` (`string`) — tag ``json:"file,omitzero"``: File: File ID. Use instead of channel/timestamp or file comment ID.
- `Full` (`*bool`) — tag ``json:"full,omitzero"``: Full: If true, returns the complete list of users for each reaction.
- `Channel` (`string`) — tag ``json:"channel,omitzero"``: Channel: Channel ID. Required if `timestamp` is provided and no file or file comment ID is given.
- `Timestamp` (`string`) — tag ``json:"timestamp,omitzero"``: Timestamp: Message timestamp (e.g., '1234567890.123456').
- `FileComment` (`string`) — tag ``json:"file_comment,omitzero"``: FileComment: File comment ID. Use instead of channel/timestamp or file ID.

#### `type FetchTeamInfoParams` (struct)

```go
type FetchTeamInfoParams struct {
	// Team: The ID of the team to retrieve information for.
	Team string `json:"team,omitzero"`
	// Domain: Query by domain instead of team (only when team is null).
	Domain string `json:"domain,omitzero"`
}
```

FetchTeamInfoParams holds input parameters for [Client.FetchTeamInfo] (SLACK_FETCH_TEAM_INFO).

**Campos:**

- `Team` (`string`) — tag ``json:"team,omitzero"``: Team: The ID of the team to retrieve information for.
- `Domain` (`string`) — tag ``json:"domain,omitzero"``: Domain: Query by domain instead of team (only when team is null).

#### `type FetchThreadRepliesParams` (struct)

```go
type FetchThreadRepliesParams struct {
	// Ts: Timestamp of the parent message in the thread.
	Ts string `json:"ts"`
	// Limit: Maximum number of messages to return.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Pagination cursor from `response_metadata.next_cursor` of a previous response to get subsequent pages.
	Cursor string `json:"cursor,omitzero"`
	// Latest: Latest message timestamp in the time range to include results.
	Latest string `json:"latest,omitzero"`
	// Oldest: Oldest message timestamp in the time range to include results.
	Oldest string `json:"oldest,omitzero"`
	// Channel: ID of the conversation (channel, direct message, etc.) to fetch the thread from.
	Channel string `json:"channel"`
	// Inclusive: Whether to include messages with `latest` or `oldest` timestamps in results.
	Inclusive *bool `json:"inclusive,omitzero"`
	// IncludeAllMetadata: Return all metadata associated with messages in the thread.
	IncludeAllMetadata *bool `json:"include_all_metadata,omitzero"`
}
```

FetchThreadRepliesParams holds input parameters for [Client.FetchThreadReplies] (SLACK_FETCH_MESSAGE_THREAD_FROM_A_CONVERSATION).

**Campos:**

- `Ts` (`string`) — tag ``json:"ts"``: Ts: Timestamp of the parent message in the thread.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of messages to return.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Pagination cursor from `response_metadata.next_cursor` of a previous response to get subsequent pages.
- `Latest` (`string`) — tag ``json:"latest,omitzero"``: Latest: Latest message timestamp in the time range to include results.
- `Oldest` (`string`) — tag ``json:"oldest,omitzero"``: Oldest: Oldest message timestamp in the time range to include results.
- `Channel` (`string`) — tag ``json:"channel"``: Channel: ID of the conversation (channel, direct message, etc.) to fetch the thread from.
- `Inclusive` (`*bool`) — tag ``json:"inclusive,omitzero"``: Inclusive: Whether to include messages with `latest` or `oldest` timestamps in results.
- `IncludeAllMetadata` (`*bool`) — tag ``json:"include_all_metadata,omitzero"``: IncludeAllMetadata: Return all metadata associated with messages in the thread.

#### `type FindChannelsParams` (struct)

```go
type FindChannelsParams struct {
	// Limit: Maximum number of conversations to request from Slack in this single API page before local search filtering (1 to 999).
	Limit *int64 `json:"limit,omitzero"`
	// Query: Search query to find channels.
	Query string `json:"query"`
	// Types: Comma-separated list of channel types to include: `public_channel`, `private_channel`, `mpim` (multi-person direct message), `im`...
	Types string `json:"types,omitzero"`
	// Cursor: Pagination cursor from response_metadata.next_cursor of a previous response.
	Cursor string `json:"cursor,omitzero"`
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
	// ExactMatch: When true, only return channels whose name exactly matches the query (case-insensitive).
	ExactMatch *bool `json:"exact_match,omitzero"`
	// MemberOnly: Only return channels the user is a member of.
	MemberOnly *bool `json:"member_only,omitzero"`
	// ExcludeArchived: Exclude archived channels from search results.
	ExcludeArchived *bool `json:"exclude_archived,omitzero"`
}
```

FindChannelsParams holds input parameters for [Client.FindChannels] (SLACK_FIND_CHANNELS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of conversations to request from Slack in this single API page before local search filtering (1 to 999).
- `Query` (`string`) — tag ``json:"query"``: Query: Search query to find channels.
- `Types` (`string`) — tag ``json:"types,omitzero"``: Types: Comma-separated list of channel types to include: `public_channel`, `private_channel`, `mpim` (multi-person direct message), `im`...
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Pagination cursor from response_metadata.next_cursor of a previous response.
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID of the Slack workspace (team) to operate on, e.g.
- `ExactMatch` (`*bool`) — tag ``json:"exact_match,omitzero"``: ExactMatch: When true, only return channels whose name exactly matches the query (case-insensitive).
- `MemberOnly` (`*bool`) — tag ``json:"member_only,omitzero"``: MemberOnly: Only return channels the user is a member of.
- `ExcludeArchived` (`*bool`) — tag ``json:"exclude_archived,omitzero"``: ExcludeArchived: Exclude archived channels from search results.

#### `type FindMessagesRequest` (struct)

```go
type FindMessagesRequest struct {
	// Query is the Slack search query with optional modifiers (such as
	// "in:#general from:@user"), preserved verbatim without TrimSpace (required).
	Query string
	// Sort orders matches by "score" or "timestamp" (optional).
	Sort string
	// SortDir is "asc" or "desc" (optional).
	SortDir string
	// Count is the number of matches per page (1-100; default 20).
	Count int64
	// Cursor is the pagination cursor to start from (use "*" for the first page
	// or leave empty).
	Cursor string
	// MaxPages bounds the number of pages fetched (default 1; must be >= 0).
	MaxPages int
	// Highlight enables search term highlighting when non-nil.
	Highlight *bool
	// TeamID optionally selects a workspace for org-wide Enterprise Grid tokens.
	TeamID string
}
```

FindMessagesRequest configures [Client.FindMessages].

**Campos:**

- `Query` (`string`): Query is the Slack search query with optional modifiers (such as
- `Sort` (`string`): Sort orders matches by "score" or "timestamp" (optional).
- `SortDir` (`string`): SortDir is "asc" or "desc" (optional).
- `Count` (`int64`): Count is the number of matches per page (1-100; default 20).
- `Cursor` (`string`): Cursor is the pagination cursor to start from (use "*" for the first page
- `MaxPages` (`int`): MaxPages bounds the number of pages fetched (default 1; must be >= 0).
- `Highlight` (`*bool`): Highlight enables search term highlighting when non-nil.
- `TeamID` (`string`): TeamID optionally selects a workspace for org-wide Enterprise Grid tokens.

#### `type FindUserByEmailParams` (struct)

```go
type FindUserByEmailParams struct {
	// Email: The email address of the user to look up.
	Email string `json:"email"`
}
```

FindUserByEmailParams holds input parameters for [Client.FindUserByEmail] (SLACK_FIND_USER_BY_EMAIL_ADDRESS).

**Campos:**

- `Email` (`string`) — tag ``json:"email"``: Email: The email address of the user to look up.

#### `type FindUsersParams` (struct)

```go
type FindUsersParams struct {
	// Email: Email address to search for.
	Email string `json:"email,omitzero"`
	// Limit: Maximum number of users to request from Slack in this single API page before local search filtering (1 to 1000).
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Pagination cursor from response_metadata.next_cursor of a previous users.list response.
	Cursor string `json:"cursor,omitzero"`
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
	// ExactMatch: When true, only returns users with exact matches on name, display name, real name, first name, last name, or email fields...
	ExactMatch *bool `json:"exact_match,omitzero"`
	// IncludeBots: Include bot users in search results.
	IncludeBots *bool `json:"include_bots,omitzero"`
	// SearchQuery: Search query to find users.
	SearchQuery string `json:"search_query,omitzero"`
	// IncludeLocale: Include the `locale` field for each user.
	IncludeLocale *bool `json:"include_locale,omitzero"`
	// IncludeDeleted: Include deleted/deactivated users in search results.
	IncludeDeleted *bool `json:"include_deleted,omitzero"`
	// IncludeRestricted: Include restricted (guest) users in search results.
	IncludeRestricted *bool `json:"include_restricted,omitzero"`
}
```

FindUsersParams holds input parameters for [Client.FindUsers] (SLACK_FIND_USERS).

**Campos:**

- `Email` (`string`) — tag ``json:"email,omitzero"``: Email: Email address to search for.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of users to request from Slack in this single API page before local search filtering (1 to 1000).
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Pagination cursor from response_metadata.next_cursor of a previous users.list response.
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID of the Slack workspace (team) to operate on, e.g.
- `ExactMatch` (`*bool`) — tag ``json:"exact_match,omitzero"``: ExactMatch: When true, only returns users with exact matches on name, display name, real name, first name, last name, or email fields...
- `IncludeBots` (`*bool`) — tag ``json:"include_bots,omitzero"``: IncludeBots: Include bot users in search results.
- `SearchQuery` (`string`) — tag ``json:"search_query,omitzero"``: SearchQuery: Search query to find users.
- `IncludeLocale` (`*bool`) — tag ``json:"include_locale,omitzero"``: IncludeLocale: Include the `locale` field for each user.
- `IncludeDeleted` (`*bool`) — tag ``json:"include_deleted,omitzero"``: IncludeDeleted: Include deleted/deactivated users in search results.
- `IncludeRestricted` (`*bool`) — tag ``json:"include_restricted,omitzero"``: IncludeRestricted: Include restricted (guest) users in search results.

#### `type GetAppPermissionScopesParams` (struct)

```go
type GetAppPermissionScopesParams struct {
	// RequiredScopes: Optional list of OAuth scopes to check against the token's granted scopes.
	RequiredScopes []string `json:"required_scopes,omitzero"`
}
```

GetAppPermissionScopesParams holds input parameters for [Client.GetAppPermissionScopes] (SLACK_GET_APP_PERMISSION_SCOPES).

**Campos:**

- `RequiredScopes` (`[]string`) — tag ``json:"required_scopes,omitzero"``: RequiredScopes: Optional list of OAuth scopes to check against the token's granted scopes.

#### `type GetAuditActionTypesParams` (struct)

```go
type GetAuditActionTypesParams struct {
}
```

GetAuditActionTypesParams holds input parameters for [Client.GetAuditActionTypes] (SLACK_GET_AUDIT_ACTION_TYPES).

#### `type GetAuditSchemasParams` (struct)

```go
type GetAuditSchemasParams struct {
}
```

GetAuditSchemasParams holds input parameters for [Client.GetAuditSchemas] (SLACK_GET_AUDIT_SCHEMAS).

#### `type GetBotUserParams` (struct)

```go
type GetBotUserParams struct {
	// Bot: The ID of the bot user to retrieve information for.
	Bot string `json:"bot,omitzero"`
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
}
```

GetBotUserParams holds input parameters for [Client.GetBotUser] (SLACK_GET_BOT_USER).

**Campos:**

- `Bot` (`string`) — tag ``json:"bot,omitzero"``: Bot: The ID of the bot user to retrieve information for.
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID of the Slack workspace (team) to operate on, e.g.

#### `type GetCallInfoParams` (struct)

```go
type GetCallInfoParams struct {
	// ID: Unique identifier of the Slack call for which to retrieve information.
	ID string `json:"id"`
}
```

GetCallInfoParams holds input parameters for [Client.GetCallInfo] (SLACK_GET_CALL_INFO).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: Unique identifier of the Slack call for which to retrieve information.

#### `type GetCanvasContentParams` (struct)

```go
type GetCanvasContentParams struct {
	// CanvasID: Encoded Slack Canvas ID.
	CanvasID string `json:"canvas_id"`
	// ContentType: Format of the returned canvas content.
	ContentType string `json:"content_type,omitzero"`
}
```

GetCanvasContentParams holds input parameters for [Client.GetCanvasContent] (SLACK_GET_CANVAS_CONTENT).

**Campos:**

- `CanvasID` (`string`) — tag ``json:"canvas_id"``: CanvasID: Encoded Slack Canvas ID.
- `ContentType` (`string`) — tag ``json:"content_type,omitzero"``: ContentType: Format of the returned canvas content.

#### `type GetCanvasLegacyParams` (struct)

```go
type GetCanvasLegacyParams struct {
	// Page: Page number for comment pagination (1-based, max 100).
	Page *int64 `json:"page,omitzero"`
	// Count: Maximum number of comments to return per page (1-1000).
	Count *int64 `json:"count,omitzero"`
	// Limit: Maximum number of comments to return (alternative to count parameter).
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Cursor for pagination of comments.
	Cursor string `json:"cursor,omitzero"`
	// CanvasID: The unique identifier of the canvas to retrieve The app must have access to the canvas; private or restricted canvases are not...
	CanvasID string `json:"canvas_id"`
}
```

GetCanvasLegacyParams holds input parameters for [Client.GetCanvasLegacy] (SLACK_GET_CANVAS).

**Campos:**

- `Page` (`*int64`) — tag ``json:"page,omitzero"``: Page: Page number for comment pagination (1-based, max 100).
- `Count` (`*int64`) — tag ``json:"count,omitzero"``: Count: Maximum number of comments to return per page (1-1000).
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of comments to return (alternative to count parameter).
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Cursor for pagination of comments.
- `CanvasID` (`string`) — tag ``json:"canvas_id"``: CanvasID: The unique identifier of the canvas to retrieve The app must have access to the canvas; private or restricted canvases are not...

#### `type GetChannelPreferencesParams` (struct)

```go
type GetChannelPreferencesParams struct {
	// ChannelID: Identifier of the channel for which to retrieve conversation preferences.
	ChannelID string `json:"channel_id"`
}
```

GetChannelPreferencesParams holds input parameters for [Client.GetChannelPreferences] (SLACK_GET_CHANNEL_CONVERSATION_PREFERENCES).

**Campos:**

- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: Identifier of the channel for which to retrieve conversation preferences.

#### `type GetChannelWorkspaceConnectionsParams` (struct)

```go
type GetChannelWorkspaceConnectionsParams struct {
	// Limit: Maximum number of items to return per page.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Pagination cursor from `next_cursor` in the previous response.
	Cursor string `json:"cursor,omitzero"`
	// ChannelID: The channel ID to determine connected workspaces within the organization for.
	ChannelID string `json:"channel_id"`
}
```

GetChannelWorkspaceConnectionsParams holds input parameters for [Client.GetChannelWorkspaceConnections] (SLACK_GET_WORKSPACE_CONNECTIONS_FOR_CHANNEL).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of items to return per page.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Pagination cursor from `next_cursor` in the previous response.
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The channel ID to determine connected workspaces within the organization for.

#### `type GetConversationInfoParams` (struct)

```go
type GetConversationInfoParams struct {
	// Channel: The ID of the conversation (channel, direct message, or multi-person direct message) to retrieve information for.
	Channel string `json:"channel,omitzero"`
	// IncludeLocale: If true, the response will include the locale setting for the conversation.
	IncludeLocale *bool `json:"include_locale,omitzero"`
	// IncludeNumMembers: If true, the response will include the number of members in the conversation.
	IncludeNumMembers *bool `json:"include_num_members,omitzero"`
}
```

GetConversationInfoParams holds input parameters for [Client.GetConversationInfo] (SLACK_RETRIEVE_CONVERSATION_INFORMATION).

**Campos:**

- `Channel` (`string`) — tag ``json:"channel,omitzero"``: Channel: The ID of the conversation (channel, direct message, or multi-person direct message) to retrieve information for.
- `IncludeLocale` (`*bool`) — tag ``json:"include_locale,omitzero"``: IncludeLocale: If true, the response will include the locale setting for the conversation.
- `IncludeNumMembers` (`*bool`) — tag ``json:"include_num_members,omitzero"``: IncludeNumMembers: If true, the response will include the number of members in the conversation.

#### `type GetFileInfoParams` (struct)

```go
type GetFileInfoParams struct {
	// File: ID of the file to retrieve information for.
	File string `json:"file"`
	// Page: Page number of comment results to retrieve.
	Page *int64 `json:"page,omitzero"`
	// Count: Number of comments to retrieve per page.
	Count *int64 `json:"count,omitzero"`
	// Limit: The maximum number of comments to retrieve.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Pagination cursor for retrieving comments.
	Cursor string `json:"cursor,omitzero"`
}
```

GetFileInfoParams holds input parameters for [Client.GetFileInfo] (SLACK_RETRIEVE_DETAILED_INFORMATION_ABOUT_A_FILE).

**Campos:**

- `File` (`string`) — tag ``json:"file"``: File: ID of the file to retrieve information for.
- `Page` (`*int64`) — tag ``json:"page,omitzero"``: Page: Page number of comment results to retrieve.
- `Count` (`*int64`) — tag ``json:"count,omitzero"``: Count: Number of comments to retrieve per page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: The maximum number of comments to retrieve.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Pagination cursor for retrieving comments.

#### `type GetMessagePermalinkParams` (struct)

```go
type GetMessagePermalinkParams struct {
	// Channel: The ID of the conversation or channel containing the message.
	Channel string `json:"channel"`
	// MessageTs: A message's `ts` value (timestamp), uniquely identifying it within a channel.
	MessageTs string `json:"message_ts"`
}
```

GetMessagePermalinkParams holds input parameters for [Client.GetMessagePermalink] (SLACK_RETRIEVE_MESSAGE_PERMALINK_URL).

**Campos:**

- `Channel` (`string`) — tag ``json:"channel"``: Channel: The ID of the conversation or channel containing the message.
- `MessageTs` (`string`) — tag ``json:"message_ts"``: MessageTs: A message's `ts` value (timestamp), uniquely identifying it within a channel.

#### `type GetReminderParams` (struct)

```go
type GetReminderParams struct {
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
	// Reminder: The unique identifier of the reminder to retrieve information for.
	Reminder string `json:"reminder"`
}
```

GetReminderParams holds input parameters for [Client.GetReminder] (SLACK_GET_REMINDER).

**Campos:**

- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID of the Slack workspace (team) to operate on, e.g.
- `Reminder` (`string`) — tag ``json:"reminder"``: Reminder: The unique identifier of the reminder to retrieve information for.

#### `type GetRemoteFileParams` (struct)

```go
type GetRemoteFileParams struct {
	// File: Specify a file by providing its ID.
	File string `json:"file,omitzero"`
	// ExternalID: Creator defined GUID for the file.
	ExternalID string `json:"external_id,omitzero"`
}
```

GetRemoteFileParams holds input parameters for [Client.GetRemoteFile] (SLACK_GET_REMOTE_FILE).

**Campos:**

- `File` (`string`) — tag ``json:"file,omitzero"``: File: Specify a file by providing its ID.
- `ExternalID` (`string`) — tag ``json:"external_id,omitzero"``: ExternalID: Creator defined GUID for the file.

#### `type GetSCIMConfigParams` (struct)

```go
type GetSCIMConfigParams struct {
}
```

GetSCIMConfigParams holds input parameters for [Client.GetSCIMConfig] (SLACK_SCIM_GET_CONFIG).

#### `type GetSearchCapabilitiesParams` (struct)

```go
type GetSearchCapabilitiesParams struct {
}
```

GetSearchCapabilitiesParams holds input parameters for [Client.GetSearchCapabilities] (SLACK_ASSISTANT_SEARCH_INFO).

#### `type GetSlackListItemParams` (struct)

```go
type GetSlackListItemParams struct {
	// ID: ID of the item (row) to fetch from the List, e.g.
	ID string `json:"id"`
	// ListID: ID of the Slack List that contains the item (row) to fetch, e.g.
	ListID string `json:"list_id"`
	// IncludeIsSubscribed: When true, the returned row's `record` includes an `is_subscribed` flag indicating whether the calling user is subscribed to that item.
	IncludeIsSubscribed *bool `json:"include_is_subscribed,omitzero"`
}
```

GetSlackListItemParams holds input parameters for [Client.GetSlackListItem] (SLACK_GET_SLACK_LIST_ITEM).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: ID of the item (row) to fetch from the List, e.g.
- `ListID` (`string`) — tag ``json:"list_id"``: ListID: ID of the Slack List that contains the item (row) to fetch, e.g.
- `IncludeIsSubscribed` (`*bool`) — tag ``json:"include_is_subscribed,omitzero"``: IncludeIsSubscribed: When true, the returned row's `record` includes an `is_subscribed` flag indicating whether the calling user is subscribed to that item.

#### `type GetTeamProfileParams` (struct)

```go
type GetTeamProfileParams struct {
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
	// Visibility: Enum for visibility filter values.
	Visibility string `json:"visibility,omitzero"`
}
```

GetTeamProfileParams holds input parameters for [Client.GetTeamProfile] (SLACK_GET_TEAM_PROFILE).

**Campos:**

- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID of the Slack workspace (team) to operate on, e.g.
- `Visibility` (`string`) — tag ``json:"visibility,omitzero"``: Visibility: Enum for visibility filter values.

#### `type GetUnreadMessagesFromUserParams` (struct)

```go
type GetUnreadMessagesFromUserParams struct {
	// Limit: Maximum number of unread messages to retrieve.
	Limit *int64 `json:"limit,omitzero"`
	// UserID: The ID of the user to retrieve unread direct messages from.
	UserID string `json:"user_id"`
}
```

GetUnreadMessagesFromUserParams holds input parameters for [Client.GetUnreadMessagesFromUser] (SLACK_GET_UNREAD_MESSAGES_FROM_USER).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of unread messages to retrieve.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The ID of the user to retrieve unread direct messages from.

#### `type GetUserDNDStatusParams` (struct)

```go
type GetUserDNDStatusParams struct {
	// User: User ID to fetch DND status for.
	User string `json:"user,omitzero"`
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
}
```

GetUserDNDStatusParams holds input parameters for [Client.GetUserDNDStatus] (SLACK_RETRIEVE_CURRENT_USER_DND_STATUS).

**Campos:**

- `User` (`string`) — tag ``json:"user,omitzero"``: User: User ID to fetch DND status for.
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID of the Slack workspace (team) to operate on, e.g.

#### `type GetUserIdentityParams` (struct)

```go
type GetUserIdentityParams struct {
}
```

GetUserIdentityParams holds input parameters for [Client.GetUserIdentity] (SLACK_RETRIEVE_A_USER_S_IDENTITY_DETAILS).

#### `type GetUserInfoParams` (struct)

```go
type GetUserInfoParams struct {
	// User: The ID of the user to retrieve information for.
	User string `json:"user,omitzero"`
	// IncludeLocale: Set to `true` to include the user's locale (e.g., `en-US`) in the response.
	IncludeLocale *bool `json:"include_locale,omitzero"`
}
```

GetUserInfoParams holds input parameters for [Client.GetUserInfo] (SLACK_RETRIEVE_DETAILED_USER_INFORMATION).

**Campos:**

- `User` (`string`) — tag ``json:"user,omitzero"``: User: The ID of the user to retrieve information for.
- `IncludeLocale` (`*bool`) — tag ``json:"include_locale,omitzero"``: IncludeLocale: Set to `true` to include the user's locale (e.g., `en-US`) in the response.

#### `type GetUserPresenceParams` (struct)

```go
type GetUserPresenceParams struct {
	// User: The ID of the user to query for presence information.
	User string `json:"user,omitzero"`
}
```

GetUserPresenceParams holds input parameters for [Client.GetUserPresence] (SLACK_GET_USER_PRESENCE).

**Campos:**

- `User` (`string`) — tag ``json:"user,omitzero"``: User: The ID of the user to query for presence information.

#### `type GetUserProfileParams` (struct)

```go
type GetUserProfileParams struct {
	// User: User ID to retrieve profile information for; defaults to the authenticated user.
	User string `json:"user,omitzero"`
	// IncludeLabels: Include human-readable labels for custom profile fields.
	IncludeLabels *bool `json:"include_labels,omitzero"`
}
```

GetUserProfileParams holds input parameters for [Client.GetUserProfile] (SLACK_RETRIEVE_USER_PROFILE_INFORMATION).

**Campos:**

- `User` (`string`) — tag ``json:"user,omitzero"``: User: User ID to retrieve profile information for; defaults to the authenticated user.
- `IncludeLabels` (`*bool`) — tag ``json:"include_labels,omitzero"``: IncludeLabels: Include human-readable labels for custom profile fields.

#### `type GetUsersDNDStatusParams` (struct)

```go
type GetUsersDNDStatusParams struct {
	// Users: Comma-separated list of users to fetch Do Not Disturb status for.
	Users string `json:"users"`
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
}
```

GetUsersDNDStatusParams holds input parameters for [Client.GetUsersDNDStatus] (SLACK_GET_USER_DND_STATUS).

**Campos:**

- `Users` (`string`) — tag ``json:"users"``: Users: Comma-separated list of users to fetch Do Not Disturb status for.
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID of the Slack workspace (team) to operate on, e.g.

#### `type GetWorkspaceSettingsParams` (struct)

```go
type GetWorkspaceSettingsParams struct {
	// TeamID: The unique identifier of the Slack team (workspace) for which to fetch settings.
	TeamID string `json:"team_id"`
}
```

GetWorkspaceSettingsParams holds input parameters for [Client.GetWorkspaceSettings] (SLACK_GET_WORKSPACE_SETTINGS).

**Campos:**

- `TeamID` (`string`) — tag ``json:"team_id"``: TeamID: The unique identifier of the Slack team (workspace) for which to fetch settings.

#### `type InviteUserToWorkspaceParams` (struct)

```go
type InviteUserToWorkspaceParams struct {
	// Email: The email address of the person to be invited to the workspace.
	Email string `json:"email"`
	// Resend: If true, allows this invitation to be resent if the user hasn't signed up.
	Resend *bool `json:"resend,omitzero"`
	// TeamID: The ID of the Slack workspace (e.g., T123ABCDEFG) where the user will be invited.
	TeamID string `json:"team_id"`
	// RealName: The full name of the user being invited.
	RealName string `json:"real_name,omitzero"`
	// ChannelIDs: A comma-separated list of channel IDs (e.g., C1234567890,C0987654321) for the user to join.
	ChannelIDs string `json:"channel_ids"`
	// IsRestricted: Specifies if the invited user should be a multi-channel guest.
	IsRestricted *bool `json:"is_restricted,omitzero"`
	// CustomMessage: Custom message to include in the invitation email.
	CustomMessage string `json:"custom_message,omitzero"`
	// GuestExpirationTs: Unix timestamp for guest account expiration in the format 'XXXXXXXXXX.XXXXXX' (10-digit seconds followed by 6-digit microseconds, e.g.,...
	GuestExpirationTs string `json:"guest_expiration_ts,omitzero"`
	// IsUltraRestricted: Specifies if the invited user should be a single-channel guest (also known as an ultra-restricted guest).
	IsUltraRestricted *bool `json:"is_ultra_restricted,omitzero"`
	// EmailPasswordPolicyEnabled: Allow invited user to sign in via email and password.
	EmailPasswordPolicyEnabled *bool `json:"email_password_policy_enabled,omitzero"`
}
```

InviteUserToWorkspaceParams holds input parameters for [Client.InviteUserToWorkspace] (SLACK_INVITE_USER_TO_WORKSPACE).

**Campos:**

- `Email` (`string`) — tag ``json:"email"``: Email: The email address of the person to be invited to the workspace.
- `Resend` (`*bool`) — tag ``json:"resend,omitzero"``: Resend: If true, allows this invitation to be resent if the user hasn't signed up.
- `TeamID` (`string`) — tag ``json:"team_id"``: TeamID: The ID of the Slack workspace (e.g., T123ABCDEFG) where the user will be invited.
- `RealName` (`string`) — tag ``json:"real_name,omitzero"``: RealName: The full name of the user being invited.
- `ChannelIDs` (`string`) — tag ``json:"channel_ids"``: ChannelIDs: A comma-separated list of channel IDs (e.g., C1234567890,C0987654321) for the user to join.
- `IsRestricted` (`*bool`) — tag ``json:"is_restricted,omitzero"``: IsRestricted: Specifies if the invited user should be a multi-channel guest.
- `CustomMessage` (`string`) — tag ``json:"custom_message,omitzero"``: CustomMessage: Custom message to include in the invitation email.
- `GuestExpirationTs` (`string`) — tag ``json:"guest_expiration_ts,omitzero"``: GuestExpirationTs: Unix timestamp for guest account expiration in the format 'XXXXXXXXXX.XXXXXX' (10-digit seconds followed by 6-digit microseconds, e.g.,...
- `IsUltraRestricted` (`*bool`) — tag ``json:"is_ultra_restricted,omitzero"``: IsUltraRestricted: Specifies if the invited user should be a single-channel guest (also known as an ultra-restricted guest).
- `EmailPasswordPolicyEnabled` (`*bool`) — tag ``json:"email_password_policy_enabled,omitzero"``: EmailPasswordPolicyEnabled: Allow invited user to sign in via email and password.

#### `type InviteUsersToChannelParams` (struct)

```go
type InviteUsersToChannelParams struct {
	// Force: When set to true and multiple user IDs are provided, continue inviting the valid ones while disregarding invalid IDs.
	Force *bool `json:"force,omitzero"`
	// Users: Comma-separated string of valid Slack User IDs to invite.
	Users string `json:"users,omitzero"`
	// Channel: ID of the public or private Slack channel to invite users to; must be an existing channel.
	Channel string `json:"channel,omitzero"`
}
```

InviteUsersToChannelParams holds input parameters for [Client.InviteUsersToChannel] (SLACK_INVITE_USERS_TO_A_SLACK_CHANNEL).

**Campos:**

- `Force` (`*bool`) — tag ``json:"force,omitzero"``: Force: When set to true and multiple user IDs are provided, continue inviting the valid ones while disregarding invalid IDs.
- `Users` (`string`) — tag ``json:"users,omitzero"``: Users: Comma-separated string of valid Slack User IDs to invite.
- `Channel` (`string`) — tag ``json:"channel,omitzero"``: Channel: ID of the public or private Slack channel to invite users to; must be an existing channel.

#### `type InviteUsersToEnterpriseChannelParams` (struct)

```go
type InviteUsersToEnterpriseChannelParams struct {
	// UserIDs: A comma-separated string of Slack User IDs to invite to the channel.
	UserIDs string `json:"user_ids"`
	// ChannelID: The ID of the public or private Slack channel to which users will be invited.
	ChannelID string `json:"channel_id"`
}
```

InviteUsersToEnterpriseChannelParams holds input parameters for [Client.InviteUsersToEnterpriseChannel] (SLACK_INVITE_USER_TO_CHANNEL).

**Campos:**

- `UserIDs` (`string`) — tag ``json:"user_ids"``: UserIDs: A comma-separated string of Slack User IDs to invite to the channel.
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The ID of the public or private Slack channel to which users will be invited.

#### `type JoinConversationParams` (struct)

```go
type JoinConversationParams struct {
	// Channel: ID of the Slack conversation (public channel, private channel, or multi-person direct message) to join.
	Channel string `json:"channel"`
}
```

JoinConversationParams holds input parameters for [Client.JoinConversation] (SLACK_JOIN_AN_EXISTING_CONVERSATION).

**Campos:**

- `Channel` (`string`) — tag ``json:"channel"``: Channel: ID of the Slack conversation (public channel, private channel, or multi-person direct message) to join.

#### `type LeaveConversationLegacyParams` (struct)

```go
type LeaveConversationLegacyParams struct {
	// Channel: ID of the conversation to leave (e.g., C1234567890).
	Channel string `json:"channel"`
}
```

LeaveConversationLegacyParams holds input parameters for [Client.LeaveConversationLegacy] (SLACK_LEAVE_A_CONVERSATION).

**Campos:**

- `Channel` (`string`) — tag ``json:"channel"``: Channel: ID of the conversation to leave (e.g., C1234567890).

#### `type LeaveConversationParams` (struct)

```go
type LeaveConversationParams struct {
	// Channel: ID of the conversation to leave (e.g., C1234567890).
	Channel string `json:"channel"`
}
```

LeaveConversationParams holds input parameters for [Client.LeaveConversation] (SLACK_LEAVE_CONVERSATION).

**Campos:**

- `Channel` (`string`) — tag ``json:"channel"``: Channel: ID of the conversation to leave (e.g., C1234567890).

#### `type ListAdminAppRequestsParams` (struct)

```go
type ListAdminAppRequestsParams struct {
	// Limit: The maximum number of items to return.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Pagination cursor for fetching subsequent pages.
	Cursor string `json:"cursor,omitzero"`
	// TeamID: The workspace/team ID to list app requests for.
	TeamID string `json:"team_id,omitzero"`
	// Certified: Filter results to certified apps only.
	Certified *bool `json:"certified,omitzero"`
	// EnterpriseID: The Enterprise Grid organization ID to list app requests for.
	EnterpriseID string `json:"enterprise_id,omitzero"`
}
```

ListAdminAppRequestsParams holds input parameters for [Client.ListAdminAppRequests] (SLACK_LIST_ADMIN_APPS_REQUESTS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: The maximum number of items to return.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Pagination cursor for fetching subsequent pages.
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: The workspace/team ID to list app requests for.
- `Certified` (`*bool`) — tag ``json:"certified,omitzero"``: Certified: Filter results to certified apps only.
- `EnterpriseID` (`string`) — tag ``json:"enterprise_id,omitzero"``: EnterpriseID: The Enterprise Grid organization ID to list app requests for.

#### `type ListAdminEmojisParams` (struct)

```go
type ListAdminEmojisParams struct {
	// Limit: Maximum number of items to return.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Pagination cursor from response_metadata.next_cursor of a previous response.
	Cursor string `json:"cursor,omitzero"`
}
```

ListAdminEmojisParams holds input parameters for [Client.ListAdminEmojis] (SLACK_LIST_ADMIN_EMOJI).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of items to return.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Pagination cursor from response_metadata.next_cursor of a previous response.

#### `type ListAllChannelsParams` (struct)

```go
type ListAllChannelsParams struct {
	// Limit: Maximum number of channels to return per page (1 to 1000).
	Limit *int64 `json:"limit,omitzero"`
	// Types: Comma-separated list of conversation types to include: `public_channel` (regular #channels everyone can join), `private_channel`...
	Types string `json:"types,omitzero"`
	// Cursor: Pagination cursor (from a previous response's `next_cursor`) for the next page of results.
	Cursor string `json:"cursor,omitzero"`
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
	// ExcludeArchived: Excludes archived channels if true.
	ExcludeArchived *bool `json:"exclude_archived,omitzero"`
}
```

ListAllChannelsParams holds input parameters for [Client.ListAllChannels] (SLACK_LIST_ALL_CHANNELS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of channels to return per page (1 to 1000).
- `Types` (`string`) — tag ``json:"types,omitzero"``: Types: Comma-separated list of conversation types to include: `public_channel` (regular #channels everyone can join), `private_channel`...
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Pagination cursor (from a previous response's `next_cursor`) for the next page of results.
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID of the Slack workspace (team) to operate on, e.g.
- `ExcludeArchived` (`*bool`) — tag ``json:"exclude_archived,omitzero"``: ExcludeArchived: Excludes archived channels if true.

#### `type ListAllUsersParams` (struct)

```go
type ListAllUsersParams struct {
	// Limit: Maximum number of items to return per page; fewer may be returned if the end of the list is reached.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Pagination cursor for fetching subsequent pages.
	Cursor string `json:"cursor,omitzero"`
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
	// IncludeLocale: Include the `locale` field for each user.
	IncludeLocale *bool `json:"include_locale,omitzero"`
}
```

ListAllUsersParams holds input parameters for [Client.ListAllUsers] (SLACK_LIST_ALL_USERS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of items to return per page; fewer may be returned if the end of the list is reached.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Pagination cursor for fetching subsequent pages.
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID of the Slack workspace (team) to operate on, e.g.
- `IncludeLocale` (`*bool`) — tag ``json:"include_locale,omitzero"``: IncludeLocale: Include the `locale` field for each user.

#### `type ListApprovedAdminAppsParams` (struct)

```go
type ListApprovedAdminAppsParams struct {
	// Limit: The maximum number of items to return.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Pagination cursor for retrieving the next page.
	Cursor string `json:"cursor,omitzero"`
	// TeamID: The workspace/team ID to list approved apps for.
	TeamID string `json:"team_id,omitzero"`
	// Certified: Filter results to certified apps only.
	Certified *bool `json:"certified,omitzero"`
	// EnterpriseID: The Enterprise Grid organization ID to list approved apps for.
	EnterpriseID string `json:"enterprise_id,omitzero"`
}
```

ListApprovedAdminAppsParams holds input parameters for [Client.ListApprovedAdminApps] (SLACK_LIST_ADMIN_APPS_APPROVED).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: The maximum number of items to return.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Pagination cursor for retrieving the next page.
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: The workspace/team ID to list approved apps for.
- `Certified` (`*bool`) — tag ``json:"certified,omitzero"``: Certified: Filter results to certified apps only.
- `EnterpriseID` (`string`) — tag ``json:"enterprise_id,omitzero"``: EnterpriseID: The Enterprise Grid organization ID to list approved apps for.

#### `type ListApprovedInviteRequestsParams` (struct)

```go
type ListApprovedInviteRequestsParams struct {
	// Limit: The number of results that will be returned by the API on each invocation.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Value of the `next_cursor` field sent as part of the previous API response.
	Cursor string `json:"cursor,omitzero"`
	// TeamID: ID for the workspace where the invite requests were made.
	TeamID string `json:"team_id,omitzero"`
}
```

ListApprovedInviteRequestsParams holds input parameters for [Client.ListApprovedInviteRequests] (SLACK_LIST_APPROVED_WORKSPACE_INVITE_REQUESTS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: The number of results that will be returned by the API on each invocation.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Value of the `next_cursor` field sent as part of the previous API response.
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID for the workspace where the invite requests were made.

#### `type ListAuthTeamsParams` (struct)

```go
type ListAuthTeamsParams struct {
	// Limit: The maximum number of items to return.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Paginate through collections of data by setting the cursor parameter to a next_cursor attribute returned by a previous request's...
	Cursor string `json:"cursor,omitzero"`
	// IncludeIcon: When true, the response returns URIs to the avatar images that represent each workspace.
	IncludeIcon *bool `json:"include_icon,omitzero"`
}
```

ListAuthTeamsParams holds input parameters for [Client.ListAuthTeams] (SLACK_LIST_AUTH_TEAMS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: The maximum number of items to return.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Paginate through collections of data by setting the cursor parameter to a next_cursor attribute returned by a previous request's...
- `IncludeIcon` (`*bool`) — tag ``json:"include_icon,omitzero"``: IncludeIcon: When true, the response returns URIs to the avatar images that represent each workspace.

#### `type ListAvailableWorkspacesParams` (struct)

```go
type ListAvailableWorkspacesParams struct {
	// User: Slack user ID whose Enterprise Grid workspace memberships should be matched against the bot-authorized workspaces, such as U0123456789...
	User string `json:"user"`
	// Cursor: Pagination cursor from response_metadata.next_cursor of a previous response.
	Cursor string `json:"cursor,omitzero"`
}
```

ListAvailableWorkspacesParams holds input parameters for [Client.ListAvailableWorkspaces] (SLACK_LIST_AVAILABLE_WORKSPACES).

**Campos:**

- `User` (`string`) — tag ``json:"user"``: User: Slack user ID whose Enterprise Grid workspace memberships should be matched against the bot-authorized workspaces, such as U0123456789...
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Pagination cursor from response_metadata.next_cursor of a previous response.

#### `type ListCanvasesLegacyParams` (struct)

```go
type ListCanvasesLegacyParams struct {
	// Page: Page number for pagination (1-based).
	Page *int64 `json:"page,omitzero"`
	// User: Optional user ID to filter canvases created by a specific user.
	User string `json:"user,omitzero"`
	// Count: Maximum number of canvases to return per page (1-1000).
	Count *int64 `json:"count,omitzero"`
	// TsTo: Filter canvases created before this Unix timestamp (inclusive).
	TsTo *int64 `json:"ts_to,omitzero"`
	// Channel: Optional channel ID (e.g., 'C1234567890') to filter canvases.
	Channel string `json:"channel,omitzero"`
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
	// TsFrom: Filter canvases created after this Unix timestamp (inclusive).
	TsFrom *int64 `json:"ts_from,omitzero"`
	// ShowFilesHiddenByLimit: Display truncated file metadata for older files when workspace has exceeded file limits.
	ShowFilesHiddenByLimit *bool `json:"show_files_hidden_by_limit,omitzero"`
}
```

ListCanvasesLegacyParams holds input parameters for [Client.ListCanvasesLegacy] (SLACK_LIST_CANVASES).

**Campos:**

- `Page` (`*int64`) — tag ``json:"page,omitzero"``: Page: Page number for pagination (1-based).
- `User` (`string`) — tag ``json:"user,omitzero"``: User: Optional user ID to filter canvases created by a specific user.
- `Count` (`*int64`) — tag ``json:"count,omitzero"``: Count: Maximum number of canvases to return per page (1-1000).
- `TsTo` (`*int64`) — tag ``json:"ts_to,omitzero"``: TsTo: Filter canvases created before this Unix timestamp (inclusive).
- `Channel` (`string`) — tag ``json:"channel,omitzero"``: Channel: Optional channel ID (e.g., 'C1234567890') to filter canvases.
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID of the Slack workspace (team) to operate on, e.g.
- `TsFrom` (`*int64`) — tag ``json:"ts_from,omitzero"``: TsFrom: Filter canvases created after this Unix timestamp (inclusive).
- `ShowFilesHiddenByLimit` (`*bool`) — tag ``json:"show_files_hidden_by_limit,omitzero"``: ShowFilesHiddenByLimit: Display truncated file metadata for older files when workspace has exceeded file limits.

#### `type ListChannelBookmarksParams` (struct)

```go
type ListChannelBookmarksParams struct {
	// ChannelID: Slack channel ID whose bookmarks should be listed.
	ChannelID string `json:"channel_id"`
}
```

ListChannelBookmarksParams holds input parameters for [Client.ListChannelBookmarks] (SLACK_LIST_CHANNEL_BOOKMARKS).

**Campos:**

- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: Slack channel ID whose bookmarks should be listed.

#### `type ListChannelIDPGroupsParams` (struct)

```go
type ListChannelIDPGroupsParams struct {
	// TeamID: The workspace where the channel exists.
	TeamID string `json:"team_id,omitzero"`
	// ChannelID: The channel ID to list IDP groups for.
	ChannelID string `json:"channel_id"`
}
```

ListChannelIDPGroupsParams holds input parameters for [Client.ListChannelIDPGroups] (SLACK_LIST_IDP_GROUPS_LINKED_TO_CHANNEL).

**Campos:**

- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: The workspace where the channel exists.
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The channel ID to list IDP groups for.

#### `type ListConversationMembersParams` (struct)

```go
type ListConversationMembersParams struct {
	// Limit: The maximum number of members to return per page.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Pagination cursor value for fetching specific pages of results.
	Cursor string `json:"cursor,omitzero"`
	// Channel: ID of the conversation (public channel, private channel, direct message, or multi-person direct message) for which to retrieve the...
	Channel string `json:"channel,omitzero"`
}
```

ListConversationMembersParams holds input parameters for [Client.ListConversationMembers] (SLACK_RETRIEVE_CONVERSATION_MEMBERS_LIST).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: The maximum number of members to return per page.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Pagination cursor value for fetching specific pages of results.
- `Channel` (`string`) — tag ``json:"channel,omitzero"``: Channel: ID of the conversation (public channel, private channel, direct message, or multi-person direct message) for which to retrieve the...

#### `type ListConversationsParams` (struct)

```go
type ListConversationsParams struct {
	// User: The ID of the user whose conversations will be listed.
	User string `json:"user,omitzero"`
	// Limit: The maximum number of items to return per page.
	Limit *int64 `json:"limit,omitzero"`
	// Types: Comma-separated list of conversation types to include: `public_channel` (regular #channels everyone can join), `private_channel`...
	Types string `json:"types,omitzero"`
	// Cursor: Pagination cursor for retrieving the next set of results.
	Cursor string `json:"cursor,omitzero"`
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
	// ExcludeArchived: Set to `true` to exclude archived channels from the list.
	ExcludeArchived *bool `json:"exclude_archived,omitzero"`
}
```

ListConversationsParams holds input parameters for [Client.ListConversations] (SLACK_LIST_CONVERSATIONS).

**Campos:**

- `User` (`string`) — tag ``json:"user,omitzero"``: User: The ID of the user whose conversations will be listed.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: The maximum number of items to return per page.
- `Types` (`string`) — tag ``json:"types,omitzero"``: Types: Comma-separated list of conversation types to include: `public_channel` (regular #channels everyone can join), `private_channel`...
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Pagination cursor for retrieving the next set of results.
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID of the Slack workspace (team) to operate on, e.g.
- `ExcludeArchived` (`*bool`) — tag ``json:"exclude_archived,omitzero"``: ExcludeArchived: Set to `true` to exclude archived channels from the list.

#### `type ListCustomEmojisParams` (struct)

```go
type ListCustomEmojisParams struct {
	// IncludeCategories: Include a list of categories for Unicode emoji and the emoji in each category.
	IncludeCategories *bool `json:"include_categories,omitzero"`
}
```

ListCustomEmojisParams holds input parameters for [Client.ListCustomEmojis] (SLACK_LIST_CUSTOM_EMOJIS).

**Campos:**

- `IncludeCategories` (`*bool`) — tag ``json:"include_categories,omitzero"``: IncludeCategories: Include a list of categories for Unicode emoji and the emoji in each category.

#### `type ListDeniedInviteRequestsParams` (struct)

```go
type ListDeniedInviteRequestsParams struct {
	// Limit: The number of results that will be returned by the API on each invocation.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Value of the next_cursor field sent as part of the previous API response for pagination.
	Cursor string `json:"cursor,omitzero"`
	// TeamID: ID for the workspace where the invite requests were made.
	TeamID string `json:"team_id,omitzero"`
}
```

ListDeniedInviteRequestsParams holds input parameters for [Client.ListDeniedInviteRequests] (SLACK_LIST_DENIED_WORKSPACE_INVITE_REQUESTS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: The number of results that will be returned by the API on each invocation.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Value of the next_cursor field sent as part of the previous API response for pagination.
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID for the workspace where the invite requests were made.

#### `type ListEnterpriseTeamsParams` (struct)

```go
type ListEnterpriseTeamsParams struct {
	// Limit: The maximum number of items to return per page.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Set cursor to next_cursor returned by the previous call to list items in the next page.
	Cursor string `json:"cursor,omitzero"`
}
```

ListEnterpriseTeamsParams holds input parameters for [Client.ListEnterpriseTeams] (SLACK_LIST_ENTERPRISE_TEAMS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: The maximum number of items to return per page.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Set cursor to next_cursor returned by the previous call to list items in the next page.

#### `type ListFilesParams` (struct)

```go
type ListFilesParams struct {
	// Page: Specifies the page number of the results to retrieve when paginating.
	Page string `json:"page,omitzero"`
	// User: Filter files created by a single user.
	User string `json:"user,omitzero"`
	// Count: Specifies the number of files to return per page.
	Count string `json:"count,omitzero"`
	// TsTo: Filter files created before this Unix timestamp (inclusive).
	TsTo *int64 `json:"ts_to,omitzero"`
	// Types: Filter by file type (comma-separated).
	Types string `json:"types,omitzero"`
	// Channel: Filter files appearing in a specific channel, indicated by its Slack Channel ID.
	Channel string `json:"channel,omitzero"`
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
	// TsFrom: Filter files created after this Unix timestamp (inclusive).
	TsFrom *int64 `json:"ts_from,omitzero"`
	// ShowFilesHiddenByLimit: Show truncated file info for files hidden due to being too old or if the team owning the file is over the storage limit.
	ShowFilesHiddenByLimit *bool `json:"show_files_hidden_by_limit,omitzero"`
}
```

ListFilesParams holds input parameters for [Client.ListFiles] (SLACK_LIST_FILES_WITH_FILTERS_IN_SLACK).

**Campos:**

- `Page` (`string`) — tag ``json:"page,omitzero"``: Page: Specifies the page number of the results to retrieve when paginating.
- `User` (`string`) — tag ``json:"user,omitzero"``: User: Filter files created by a single user.
- `Count` (`string`) — tag ``json:"count,omitzero"``: Count: Specifies the number of files to return per page.
- `TsTo` (`*int64`) — tag ``json:"ts_to,omitzero"``: TsTo: Filter files created before this Unix timestamp (inclusive).
- `Types` (`string`) — tag ``json:"types,omitzero"``: Types: Filter by file type (comma-separated).
- `Channel` (`string`) — tag ``json:"channel,omitzero"``: Channel: Filter files appearing in a specific channel, indicated by its Slack Channel ID.
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID of the Slack workspace (team) to operate on, e.g.
- `TsFrom` (`*int64`) — tag ``json:"ts_from,omitzero"``: TsFrom: Filter files created after this Unix timestamp (inclusive).
- `ShowFilesHiddenByLimit` (`*bool`) — tag ``json:"show_files_hidden_by_limit,omitzero"``: ShowFilesHiddenByLimit: Show truncated file info for files hidden due to being too old or if the team owning the file is over the storage limit.

#### `type ListPendingInviteRequestsParams` (struct)

```go
type ListPendingInviteRequestsParams struct {
	// Limit: The number of results that will be returned by the API on each invocation.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Value of the `next_cursor` field sent as part of the previous API response.
	Cursor string `json:"cursor,omitzero"`
	// TeamID: ID for the workspace where the invite requests were made.
	TeamID string `json:"team_id,omitzero"`
}
```

ListPendingInviteRequestsParams holds input parameters for [Client.ListPendingInviteRequests] (SLACK_LIST_PENDING_WORKSPACE_INVITE_REQUESTS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: The number of results that will be returned by the API on each invocation.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Value of the `next_cursor` field sent as part of the previous API response.
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID for the workspace where the invite requests were made.

#### `type ListPinnedItemsParams` (struct)

```go
type ListPinnedItemsParams struct {
	// Channel: The ID of the channel to retrieve pinned items from.
	Channel string `json:"channel"`
}
```

ListPinnedItemsParams holds input parameters for [Client.ListPinnedItems] (SLACK_LIST_PINNED_ITEMS).

**Campos:**

- `Channel` (`string`) — tag ``json:"channel"``: Channel: The ID of the channel to retrieve pinned items from.

#### `type ListRemindersParams` (struct)

```go
type ListRemindersParams struct {
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
}
```

ListRemindersParams holds input parameters for [Client.ListReminders] (SLACK_LIST_REMINDERS).

**Campos:**

- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID of the Slack workspace (team) to operate on, e.g.

#### `type ListRemoteFilesParams` (struct)

```go
type ListRemoteFilesParams struct {
	// Limit: The maximum number of items to return.
	Limit *int64 `json:"limit,omitzero"`
	// TsTo: Filter files created before this timestamp (inclusive).
	TsTo *float64 `json:"ts_to,omitzero"`
	// Cursor: Paginate through collections of data by setting the cursor parameter to a next_cursor attribute returned by a previous request's...
	Cursor string `json:"cursor,omitzero"`
	// Channel: Filter files appearing in a specific channel, indicated by its ID.
	Channel string `json:"channel,omitzero"`
	// TsFrom: Filter files created after this timestamp (inclusive).
	TsFrom *float64 `json:"ts_from,omitzero"`
}
```

ListRemoteFilesParams holds input parameters for [Client.ListRemoteFiles] (SLACK_LIST_REMOTE_FILES).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: The maximum number of items to return.
- `TsTo` (`*float64`) — tag ``json:"ts_to,omitzero"``: TsTo: Filter files created before this timestamp (inclusive).
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Paginate through collections of data by setting the cursor parameter to a next_cursor attribute returned by a previous request's...
- `Channel` (`string`) — tag ``json:"channel,omitzero"``: Channel: Filter files appearing in a specific channel, indicated by its ID.
- `TsFrom` (`*float64`) — tag ``json:"ts_from,omitzero"``: TsFrom: Filter files created after this timestamp (inclusive).

#### `type ListRestrictedAdminAppsParams` (struct)

```go
type ListRestrictedAdminAppsParams struct {
	// Limit: The maximum number of items to return.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Pagination cursor from response_metadata.next_cursor of a previous response.
	Cursor string `json:"cursor,omitzero"`
	// TeamID: The workspace/team ID to list restricted apps from.
	TeamID string `json:"team_id,omitzero"`
	// Certified: Filter results to certified apps only.
	Certified *bool `json:"certified,omitzero"`
	// EnterpriseID: The Enterprise Grid organization ID to list restricted apps from.
	EnterpriseID string `json:"enterprise_id,omitzero"`
}
```

ListRestrictedAdminAppsParams holds input parameters for [Client.ListRestrictedAdminApps] (SLACK_LIST_RESTRICTED_APPS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: The maximum number of items to return.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Pagination cursor from response_metadata.next_cursor of a previous response.
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: The workspace/team ID to list restricted apps from.
- `Certified` (`*bool`) — tag ``json:"certified,omitzero"``: Certified: Filter results to certified apps only.
- `EnterpriseID` (`string`) — tag ``json:"enterprise_id,omitzero"``: EnterpriseID: The Enterprise Grid organization ID to list restricted apps from.

#### `type ListScheduledMessagesParams` (struct)

```go
type ListScheduledMessagesParams struct {
	// Limit: Maximum messages per page (1-1000).
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Pagination cursor from `response_metadata.next_cursor` of a previous response.
	Cursor string `json:"cursor,omitzero"`
	// Latest: Latest UNIX timestamp (exclusive) for messages.
	Latest string `json:"latest,omitzero"`
	// Oldest: Earliest UNIX timestamp (inclusive) for messages.
	Oldest string `json:"oldest,omitzero"`
	// Channel: ID or name of the channel (public, private, or DM) to list messages for.
	Channel string `json:"channel,omitzero"`
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
}
```

ListScheduledMessagesParams holds input parameters for [Client.ListScheduledMessages] (SLACK_LIST_SCHEDULED_MESSAGES).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum messages per page (1-1000).
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Pagination cursor from `response_metadata.next_cursor` of a previous response.
- `Latest` (`string`) — tag ``json:"latest,omitzero"``: Latest: Latest UNIX timestamp (exclusive) for messages.
- `Oldest` (`string`) — tag ``json:"oldest,omitzero"``: Oldest: Earliest UNIX timestamp (inclusive) for messages.
- `Channel` (`string`) — tag ``json:"channel,omitzero"``: Channel: ID or name of the channel (public, private, or DM) to list messages for.
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID of the Slack workspace (team) to operate on, e.g.

#### `type ListSlackListItemsParams` (struct)

```go
type ListSlackListItemsParams struct {
	// Limit: Maximum number of rows (items) to return per page; fewer may be returned if the end of the List is reached.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Pagination cursor for fetching subsequent pages.
	Cursor string `json:"cursor,omitzero"`
	// ListID: ID of the Slack List whose rows (items) to fetch, e.g.
	ListID string `json:"list_id"`
	// Archived: When true, return ARCHIVED rows instead of the active (non-archived) rows.
	Archived *bool `json:"archived,omitzero"`
}
```

ListSlackListItemsParams holds input parameters for [Client.ListSlackListItems] (SLACK_LIST_SLACK_LIST_ITEMS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of rows (items) to return per page; fewer may be returned if the end of the List is reached.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Pagination cursor for fetching subsequent pages.
- `ListID` (`string`) — tag ``json:"list_id"``: ListID: ID of the Slack List whose rows (items) to fetch, e.g.
- `Archived` (`*bool`) — tag ``json:"archived,omitzero"``: Archived: When true, return ARCHIVED rows instead of the active (non-archived) rows.

#### `type ListStarredItemsParams` (struct)

```go
type ListStarredItemsParams struct {
	// Page: Page number of results to return.
	Page *int64 `json:"page,omitzero"`
	// Count: Number of items to return per page.
	Count *int64 `json:"count,omitzero"`
	// Limit: The maximum number of items to return.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Parameter for pagination.
	Cursor string `json:"cursor,omitzero"`
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
}
```

ListStarredItemsParams holds input parameters for [Client.ListStarredItems] (SLACK_LIST_STARRED_ITEMS).

**Campos:**

- `Page` (`*int64`) — tag ``json:"page,omitzero"``: Page: Page number of results to return.
- `Count` (`*int64`) — tag ``json:"count,omitzero"``: Count: Number of items to return per page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: The maximum number of items to return.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Parameter for pagination.
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID of the Slack workspace (team) to operate on, e.g.

#### `type ListUnreadChannelMessagesParams` (struct)

```go
type ListUnreadChannelMessagesParams struct {
	// Limit: Maximum number of unread messages to return (1-1000).
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Pagination cursor from response_metadata.next_cursor of a previous response.
	Cursor string `json:"cursor,omitzero"`
	// Channel: The ID of the channel to fetch unread messages from.
	Channel string `json:"channel"`
	// IncludeAllMetadata: Return all metadata associated with messages.
	IncludeAllMetadata *bool `json:"include_all_metadata,omitzero"`
}
```

ListUnreadChannelMessagesParams holds input parameters for [Client.ListUnreadChannelMessages] (SLACK_LIST_UNREAD_CHANNEL_MESSAGES).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of unread messages to return (1-1000).
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Pagination cursor from response_metadata.next_cursor of a previous response.
- `Channel` (`string`) — tag ``json:"channel"``: Channel: The ID of the channel to fetch unread messages from.
- `IncludeAllMetadata` (`*bool`) — tag ``json:"include_all_metadata,omitzero"``: IncludeAllMetadata: Return all metadata associated with messages.

#### `type ListUserGroupMembersParams` (struct)

```go
type ListUserGroupMembersParams struct {
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
	// Usergroup: The encoded ID of the User Group to list users from.
	Usergroup string `json:"usergroup"`
	// IncludeDisabled: Set to `true` to include users from disabled user groups.
	IncludeDisabled *bool `json:"include_disabled,omitzero"`
}
```

ListUserGroupMembersParams holds input parameters for [Client.ListUserGroupMembers] (SLACK_LIST_USER_GROUP_MEMBERS).

**Campos:**

- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID of the Slack workspace (team) to operate on, e.g.
- `Usergroup` (`string`) — tag ``json:"usergroup"``: Usergroup: The encoded ID of the User Group to list users from.
- `IncludeDisabled` (`*bool`) — tag ``json:"include_disabled,omitzero"``: IncludeDisabled: Set to `true` to include users from disabled user groups.

#### `type ListUserGroupsParams` (struct)

```go
type ListUserGroupsParams struct {
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
	// IncludeCount: Include the number of users in each user group.
	IncludeCount *bool `json:"include_count,omitzero"`
	// IncludeUsers: Include the list of user IDs for each user group.
	IncludeUsers *bool `json:"include_users,omitzero"`
	// IncludeDisabled: Include disabled user groups in the results.
	IncludeDisabled *bool `json:"include_disabled,omitzero"`
}
```

ListUserGroupsParams holds input parameters for [Client.ListUserGroups] (SLACK_LIST_USER_GROUPS).

**Campos:**

- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID of the Slack workspace (team) to operate on, e.g.
- `IncludeCount` (`*bool`) — tag ``json:"include_count,omitzero"``: IncludeCount: Include the number of users in each user group.
- `IncludeUsers` (`*bool`) — tag ``json:"include_users,omitzero"``: IncludeUsers: Include the list of user IDs for each user group.
- `IncludeDisabled` (`*bool`) — tag ``json:"include_disabled,omitzero"``: IncludeDisabled: Include disabled user groups in the results.

#### `type ListUserReactionsParams` (struct)

```go
type ListUserReactionsParams struct {
	// Full: If true, return the complete reaction list, which may include reactions to deleted items.
	Full *bool `json:"full,omitzero"`
	// Page: Page number of results to return.
	Page *int64 `json:"page,omitzero"`
	// User: Reactions made by this user.
	User string `json:"user,omitzero"`
	// Count: Number of items to return per page.
	Count *int64 `json:"count,omitzero"`
	// Limit: Maximum number of items to return; fewer items may be returned.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Pagination cursor.
	Cursor string `json:"cursor,omitzero"`
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
}
```

ListUserReactionsParams holds input parameters for [Client.ListUserReactions] (SLACK_LIST_USER_REACTIONS).

**Campos:**

- `Full` (`*bool`) — tag ``json:"full,omitzero"``: Full: If true, return the complete reaction list, which may include reactions to deleted items.
- `Page` (`*int64`) — tag ``json:"page,omitzero"``: Page: Page number of results to return.
- `User` (`string`) — tag ``json:"user,omitzero"``: User: Reactions made by this user.
- `Count` (`*int64`) — tag ``json:"count,omitzero"``: Count: Number of items to return per page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of items to return; fewer items may be returned.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Pagination cursor.
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID of the Slack workspace (team) to operate on, e.g.

#### `type ListWorkspaceAdminsParams` (struct)

```go
type ListWorkspaceAdminsParams struct {
	// Limit: The maximum number of items to return per page.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Pagination cursor for fetching subsequent pages.
	Cursor string `json:"cursor,omitzero"`
	// TeamID: The ID of the workspace to list admins for.
	TeamID string `json:"team_id"`
}
```

ListWorkspaceAdminsParams holds input parameters for [Client.ListWorkspaceAdmins] (SLACK_LIST_WORKSPACE_ADMINS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: The maximum number of items to return per page.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Pagination cursor for fetching subsequent pages.
- `TeamID` (`string`) — tag ``json:"team_id"``: TeamID: The ID of the workspace to list admins for.

#### `type ListWorkspaceOwnersParams` (struct)

```go
type ListWorkspaceOwnersParams struct {
	// Limit: The maximum number of items to return.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Set cursor to next_cursor returned by the previous call to list items in the next page.
	Cursor string `json:"cursor,omitzero"`
	// TeamID: The workspace ID to list owners for.
	TeamID string `json:"team_id"`
}
```

ListWorkspaceOwnersParams holds input parameters for [Client.ListWorkspaceOwners] (SLACK_LIST_WORKSPACE_OWNERS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: The maximum number of items to return.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Set cursor to next_cursor returned by the previous call to list items in the next page.
- `TeamID` (`string`) — tag ``json:"team_id"``: TeamID: The workspace ID to list owners for.

#### `type ListWorkspaceUsersParams` (struct)

```go
type ListWorkspaceUsersParams struct {
	// Limit: The maximum number of admin users to retrieve per page.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Pagination cursor for retrieving the next page of results.
	Cursor string `json:"cursor,omitzero"`
	// TeamID: The ID of the Slack workspace (e.g., `T123456789`) from which to list admin users.
	TeamID string `json:"team_id,omitzero"`
	// IsActive: Filter users by their activity status.
	IsActive *bool `json:"is_active,omitzero"`
	// OnlyGuests: When true, returns only guest accounts and their expiration dates for the specified team.
	OnlyGuests *bool `json:"only_guests,omitzero"`
	// IncludeDeactivatedUserWorkspaces: Only applicable with org-level tokens.
	IncludeDeactivatedUserWorkspaces *bool `json:"include_deactivated_user_workspaces,omitzero"`
}
```

ListWorkspaceUsersParams holds input parameters for [Client.ListWorkspaceUsers] (SLACK_LIST_WORKSPACE_USERS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: The maximum number of admin users to retrieve per page.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Pagination cursor for retrieving the next page of results.
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: The ID of the Slack workspace (e.g., `T123456789`) from which to list admin users.
- `IsActive` (`*bool`) — tag ``json:"is_active,omitzero"``: IsActive: Filter users by their activity status.
- `OnlyGuests` (`*bool`) — tag ``json:"only_guests,omitzero"``: OnlyGuests: When true, returns only guest accounts and their expiration dates for the specified team.
- `IncludeDeactivatedUserWorkspaces` (`*bool`) — tag ``json:"include_deactivated_user_workspaces,omitzero"``: IncludeDeactivatedUserWorkspaces: Only applicable with org-level tokens.

#### `type LookupCanvasSectionsParams` (struct)

```go
type LookupCanvasSectionsParams struct {
	// Criteria: Search criteria to find sections.
	Criteria json.RawMessage `json:"criteria"`
	// CanvasID: The unique identifier of the canvas to lookup sections in.
	CanvasID string `json:"canvas_id"`
}
```

LookupCanvasSectionsParams holds input parameters for [Client.LookupCanvasSections] (SLACK_LOOKUP_CANVAS_SECTIONS).

**Campos:**

- `Criteria` (`json.RawMessage`) — tag ``json:"criteria"``: Criteria: Search criteria to find sections.
- `CanvasID` (`string`) — tag ``json:"canvas_id"``: CanvasID: The unique identifier of the canvas to lookup sections in.

#### `type OpenDMParams` (struct)

```go
type OpenDMParams struct {
	// Users: Comma-separated string of user IDs (1 for a DM, or 2-8 for an MPIM) to open/resume a conversation.
	Users string `json:"users,omitzero"`
	// Channel: ID or name of an existing DM or MPIM channel to open/resume.
	Channel string `json:"channel,omitzero"`
	// ReturnIm: If `true`, returns the full DM channel object.
	ReturnIm *bool `json:"return_im,omitzero"`
	// PreventCreation: Do not create a direct message or multi-person direct message.
	PreventCreation *bool `json:"prevent_creation,omitzero"`
}
```

OpenDMParams holds input parameters for [Client.OpenDM] (SLACK_OPEN_DM).

**Campos:**

- `Users` (`string`) — tag ``json:"users,omitzero"``: Users: Comma-separated string of user IDs (1 for a DM, or 2-8 for an MPIM) to open/resume a conversation.
- `Channel` (`string`) — tag ``json:"channel,omitzero"``: Channel: ID or name of an existing DM or MPIM channel to open/resume.
- `ReturnIm` (`*bool`) — tag ``json:"return_im,omitzero"``: ReturnIm: If `true`, returns the full DM channel object.
- `PreventCreation` (`*bool`) — tag ``json:"prevent_creation,omitzero"``: PreventCreation: Do not create a direct message or multi-person direct message.

#### `type Option` (named)

```go
type Option func(*Client) error
```

Option configures a Slack [Client] created by [NewClient].

**Construtores:**

```go
func WithConnectedAccountID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithConnectedAccountID sets the default Composio connected account ID
(for example, "ca_...") sent with every Slack tool execution.

```go
func WithUserID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithUserID sets the default Composio end-user ID sent with every Slack
tool execution.

```go
func WithVersion(version string) Option
```

- **Parâmetros:** `version string`
- **Retornos:** `Option`

WithVersion overrides the pinned Composio Slack toolkit version
(default [DefaultVersion]).

#### `type PinItemParams` (struct)

```go
type PinItemParams struct {
	// Channel: The ID of the channel where the message will be pinned.
	Channel string `json:"channel"`
	// Timestamp: Timestamp of the message to pin, in ‘epoch_time.microseconds’ format (e.g., ‘1624464000.000200’).
	Timestamp string `json:"timestamp"`
}
```

PinItemParams holds input parameters for [Client.PinItem] (SLACK_PIN_ITEM).

**Campos:**

- `Channel` (`string`) — tag ``json:"channel"``: Channel: The ID of the channel where the message will be pinned.
- `Timestamp` (`string`) — tag ``json:"timestamp"``: Timestamp: Timestamp of the message to pin, in ‘epoch_time.microseconds’ format (e.g., ‘1624464000.000200’).

#### `type ProviderError` (struct)

```go
type ProviderError struct {
	// ToolSlug is the executed Slack tool slug.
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
	// Data holds the raw JSON data payload returned alongside the failure,
	// already redacted of request secrets by the Composio base client.
	Data json.RawMessage
	// Err is the underlying [*composio.ToolExecutionError].
	Err *composio.ToolExecutionError
}
```

ProviderError represents a failure that originated in the Slack API
while executing a Composio Slack tool. It wraps the underlying
[*composio.ToolExecutionError] (which already redacts request secrets and
personal data) and adds upstream provider fields such as Code and Status.

**Campos:**

- `ToolSlug` (`string`): ToolSlug is the executed Slack tool slug.
- `LogID` (`string`): LogID is the Composio execution log identifier for debugging.
- `Message` (`string`): Message is the sanitized error message reported by the execution.
- `Code` (`string`): Code is the upstream error code or reason extracted from the provider
- `Status` (`int`): Status is the upstream HTTP status code when reported.
- `Data` (`json.RawMessage`): Data holds the raw JSON data payload returned alongside the failure,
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

#### `type RTMConnectParams` (struct)

```go
type RTMConnectParams struct {
	// PresenceSub: Only deliver presence events when requested by subscription.
	PresenceSub *bool `json:"presence_sub,omitzero"`
	// BatchPresenceAware: Batch presence deliveries via subscription.
	BatchPresenceAware *bool `json:"batch_presence_aware,omitzero"`
}
```

RTMConnectParams holds input parameters for [Client.RTMConnect] (SLACK_RTM_CONNECT).

**Campos:**

- `PresenceSub` (`*bool`) — tag ``json:"presence_sub,omitzero"``: PresenceSub: Only deliver presence events when requested by subscription.
- `BatchPresenceAware` (`*bool`) — tag ``json:"batch_presence_aware,omitzero"``: BatchPresenceAware: Batch presence deliveries via subscription.

#### `type RTMStartLegacyParams` (struct)

```go
type RTMStartLegacyParams struct {
	// NoLatest: Exclude latest timestamps for channels, groups, and direct messages.
	NoLatest *bool `json:"no_latest,omitzero"`
	// MpimAware: Returns MPIMs (multiparty instant messages / group DMs) in the API response when set to true.
	MpimAware *bool `json:"mpim_aware,omitzero"`
	// NoUnreads: Skip unread counts for each channel.
	NoUnreads *bool `json:"no_unreads,omitzero"`
	// PresenceSub: Only deliver presence events when requested by subscription.
	PresenceSub *bool `json:"presence_sub,omitzero"`
	// SimpleLatest: Return timestamp only for latest message in each channel.
	SimpleLatest *bool `json:"simple_latest,omitzero"`
	// IncludeLocale: Set to true to receive locale for users and channels.
	IncludeLocale *bool `json:"include_locale,omitzero"`
	// BatchPresenceAware: Batch presence deliveries via subscription.
	BatchPresenceAware *bool `json:"batch_presence_aware,omitzero"`
}
```

RTMStartLegacyParams holds input parameters for [Client.RTMStartLegacy] (SLACK_RTM_START).

**Campos:**

- `NoLatest` (`*bool`) — tag ``json:"no_latest,omitzero"``: NoLatest: Exclude latest timestamps for channels, groups, and direct messages.
- `MpimAware` (`*bool`) — tag ``json:"mpim_aware,omitzero"``: MpimAware: Returns MPIMs (multiparty instant messages / group DMs) in the API response when set to true.
- `NoUnreads` (`*bool`) — tag ``json:"no_unreads,omitzero"``: NoUnreads: Skip unread counts for each channel.
- `PresenceSub` (`*bool`) — tag ``json:"presence_sub,omitzero"``: PresenceSub: Only deliver presence events when requested by subscription.
- `SimpleLatest` (`*bool`) — tag ``json:"simple_latest,omitzero"``: SimpleLatest: Return timestamp only for latest message in each channel.
- `IncludeLocale` (`*bool`) — tag ``json:"include_locale,omitzero"``: IncludeLocale: Set to true to receive locale for users and channels.
- `BatchPresenceAware` (`*bool`) — tag ``json:"batch_presence_aware,omitzero"``: BatchPresenceAware: Batch presence deliveries via subscription.

#### `type ReadAuditLogsParams` (struct)

```go
type ReadAuditLogsParams struct {
	// Actor: User ID of the actor who performed the actions.
	Actor string `json:"actor,omitzero"`
	// Limit: Maximum number of audit log entries to return (max 9999).
	Limit *int64 `json:"limit,omitzero"`
	// Action: Comma-separated list of action types to filter by (max 30).
	Action string `json:"action,omitzero"`
	// Cursor: Pagination cursor from response_metadata.next_cursor of a previous response.
	Cursor string `json:"cursor,omitzero"`
	// Entity: Entity ID that was affected by the actions.
	Entity string `json:"entity,omitzero"`
	// Latest: Unix timestamp (inclusive) of the latest audit log entry to include.
	Latest *int64 `json:"latest,omitzero"`
	// Oldest: Unix timestamp (inclusive) of the oldest audit log entry to include.
	Oldest *int64 `json:"oldest,omitzero"`
}
```

ReadAuditLogsParams holds input parameters for [Client.ReadAuditLogs] (SLACK_READ_AUDIT_LOGS).

**Campos:**

- `Actor` (`string`) — tag ``json:"actor,omitzero"``: Actor: User ID of the actor who performed the actions.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of audit log entries to return (max 9999).
- `Action` (`string`) — tag ``json:"action,omitzero"``: Action: Comma-separated list of action types to filter by (max 30).
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Pagination cursor from response_metadata.next_cursor of a previous response.
- `Entity` (`string`) — tag ``json:"entity,omitzero"``: Entity: Entity ID that was affected by the actions.
- `Latest` (`*int64`) — tag ``json:"latest,omitzero"``: Latest: Unix timestamp (inclusive) of the latest audit log entry to include.
- `Oldest` (`*int64`) — tag ``json:"oldest,omitzero"``: Oldest: Unix timestamp (inclusive) of the oldest audit log entry to include.

#### `type ReadThreadRequest` (struct)

```go
type ReadThreadRequest struct {
	// Channel is the Slack channel or DM ID containing the thread (required).
	Channel string
	// ThreadTS is the parent message timestamp in Slack format (required).
	ThreadTS string
	// PageSize optionally overrides the Slack per-page limit (> 0).
	PageSize int64
	// MaxPages bounds the number of pages fetched (default 50; must be >= 0).
	MaxPages int
	// MaxMessages optionally caps the total number of messages returned (> 0).
	MaxMessages int
	// Oldest optionally restricts messages to timestamps at or after Oldest.
	Oldest string
	// Latest optionally restricts messages to timestamps at or before Latest.
	Latest string
	// Inclusive includes boundary messages when Oldest or Latest is specified.
	// Providing Inclusive without Oldest or Latest is rejected before sending.
	Inclusive *bool
	// IncludeAllMetadata requests full Slack message metadata when true.
	IncludeAllMetadata bool
}
```

ReadThreadRequest configures [Client.ReadThread].

**Campos:**

- `Channel` (`string`): Channel is the Slack channel or DM ID containing the thread (required).
- `ThreadTS` (`string`): ThreadTS is the parent message timestamp in Slack format (required).
- `PageSize` (`int64`): PageSize optionally overrides the Slack per-page limit (> 0).
- `MaxPages` (`int`): MaxPages bounds the number of pages fetched (default 50; must be >= 0).
- `MaxMessages` (`int`): MaxMessages optionally caps the total number of messages returned (> 0).
- `Oldest` (`string`): Oldest optionally restricts messages to timestamps at or after Oldest.
- `Latest` (`string`): Latest optionally restricts messages to timestamps at or before Latest.
- `Inclusive` (`*bool`): Inclusive includes boundary messages when Oldest or Latest is specified.
- `IncludeAllMetadata` (`bool`): IncludeAllMetadata requests full Slack message metadata when true.

#### `type RemoveCallParticipantsParams` (struct)

```go
type RemoveCallParticipantsParams struct {
	// ID: ID of the call returned by the add method.
	ID string `json:"id"`
	// Users: The list of users to remove as participants in the call.
	Users string `json:"users"`
}
```

RemoveCallParticipantsParams holds input parameters for [Client.RemoveCallParticipants] (SLACK_REMOVE_CALL_PARTICIPANTS).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: ID of the call returned by the add method.
- `Users` (`string`) — tag ``json:"users"``: Users: The list of users to remove as participants in the call.

#### `type RemoveEmojiParams` (struct)

```go
type RemoveEmojiParams struct {
	// Name: The name of the emoji to be removed.
	Name string `json:"name"`
}
```

RemoveEmojiParams holds input parameters for [Client.RemoveEmoji] (SLACK_REMOVE_EMOJI).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: The name of the emoji to be removed.

#### `type RemoveReactionParams` (struct)

```go
type RemoveReactionParams struct {
	// File: ID of the file to remove the reaction from.
	File string `json:"file,omitzero"`
	// Name: Name of the emoji reaction to remove (e.g., 'thumbsup'), without colons.
	Name string `json:"name"`
	// Channel: Channel ID of the message.
	Channel string `json:"channel,omitzero"`
	// Timestamp: Timestamp of the message.
	Timestamp string `json:"timestamp,omitzero"`
	// FileComment: ID of the file comment to remove the reaction from.
	FileComment string `json:"file_comment,omitzero"`
}
```

RemoveReactionParams holds input parameters for [Client.RemoveReaction] (SLACK_REMOVE_REACTION_FROM_ITEM).

**Campos:**

- `File` (`string`) — tag ``json:"file,omitzero"``: File: ID of the file to remove the reaction from.
- `Name` (`string`) — tag ``json:"name"``: Name: Name of the emoji reaction to remove (e.g., 'thumbsup'), without colons.
- `Channel` (`string`) — tag ``json:"channel,omitzero"``: Channel: Channel ID of the message.
- `Timestamp` (`string`) — tag ``json:"timestamp,omitzero"``: Timestamp: Timestamp of the message.
- `FileComment` (`string`) — tag ``json:"file_comment,omitzero"``: FileComment: ID of the file comment to remove the reaction from.

#### `type RemoveRemoteFileParams` (struct)

```go
type RemoveRemoteFileParams struct {
	// File: Slack-specific file ID.
	File string `json:"file,omitzero"`
	// Token: Authentication token.
	Token string `json:"token,omitzero"`
	// ExternalID: Creator-defined, globally unique ID (GUID) for the file.
	ExternalID string `json:"external_id,omitzero"`
}
```

RemoveRemoteFileParams holds input parameters for [Client.RemoveRemoteFile] (SLACK_REMOVE_REMOTE_FILE).

**Campos:**

- `File` (`string`) — tag ``json:"file,omitzero"``: File: Slack-specific file ID.
- `Token` (`string`) — tag ``json:"token,omitzero"``: Token: Authentication token.
- `ExternalID` (`string`) — tag ``json:"external_id,omitzero"``: ExternalID: Creator-defined, globally unique ID (GUID) for the file.

#### `type RemoveStarParams` (struct)

```go
type RemoveStarParams struct {
	// File: ID of the file to unstar.
	File string `json:"file,omitzero"`
	// Channel: ID of the item (channel, private group, DM) or the message's channel (if `timestamp` is also provided).
	Channel string `json:"channel,omitzero"`
	// Timestamp: Timestamp of the message to unstar; requires `channel`.
	Timestamp string `json:"timestamp,omitzero"`
	// FileComment: ID of the file comment to unstar.
	FileComment string `json:"file_comment,omitzero"`
}
```

RemoveStarParams holds input parameters for [Client.RemoveStar] (SLACK_REMOVE_STAR).

**Campos:**

- `File` (`string`) — tag ``json:"file,omitzero"``: File: ID of the file to unstar.
- `Channel` (`string`) — tag ``json:"channel,omitzero"``: Channel: ID of the item (channel, private group, DM) or the message's channel (if `timestamp` is also provided).
- `Timestamp` (`string`) — tag ``json:"timestamp,omitzero"``: Timestamp: Timestamp of the message to unstar; requires `channel`.
- `FileComment` (`string`) — tag ``json:"file_comment,omitzero"``: FileComment: ID of the file comment to unstar.

#### `type RemoveUserFromConversationParams` (struct)

```go
type RemoveUserFromConversationParams struct {
	// User: The ID of the user to be removed from the conversation.
	User string `json:"user,omitzero"`
	// Channel: ID of the conversation (channel) to remove the user from.
	Channel string `json:"channel,omitzero"`
}
```

RemoveUserFromConversationParams holds input parameters for [Client.RemoveUserFromConversation] (SLACK_REMOVE_USER_FROM_CONVERSATION).

**Campos:**

- `User` (`string`) — tag ``json:"user,omitzero"``: User: The ID of the user to be removed from the conversation.
- `Channel` (`string`) — tag ``json:"channel,omitzero"``: Channel: ID of the conversation (channel) to remove the user from.

#### `type RemoveUserFromWorkspaceParams` (struct)

```go
type RemoveUserFromWorkspaceParams struct {
	// TeamID: The ID of the workspace (e.g., T1234567890) from which to remove the user.
	TeamID string `json:"team_id"`
	// UserID: The ID of the user to remove from the workspace.
	UserID string `json:"user_id"`
}
```

RemoveUserFromWorkspaceParams holds input parameters for [Client.RemoveUserFromWorkspace] (SLACK_REMOVE_USER_FROM_WORKSPACE).

**Campos:**

- `TeamID` (`string`) — tag ``json:"team_id"``: TeamID: The ID of the workspace (e.g., T1234567890) from which to remove the user.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The ID of the user to remove from the workspace.

#### `type RenameConversationParams` (struct)

```go
type RenameConversationParams struct {
	// Name: New name for the conversation.
	Name string `json:"name,omitzero"`
	// Channel: ID of the conversation (channel) to rename.
	Channel string `json:"channel,omitzero"`
}
```

RenameConversationParams holds input parameters for [Client.RenameConversation] (SLACK_RENAME_CONVERSATION).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: New name for the conversation.
- `Channel` (`string`) — tag ``json:"channel,omitzero"``: Channel: ID of the conversation (channel) to rename.

#### `type RenameEmojiParams` (struct)

```go
type RenameEmojiParams struct {
	// Name: Current name of the custom emoji to be renamed.
	Name string `json:"name"`
	// NewName: Desired new name for the custom emoji.
	NewName string `json:"new_name"`
}
```

RenameEmojiParams holds input parameters for [Client.RenameEmoji] (SLACK_RENAME_EMOJI).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Current name of the custom emoji to be renamed.
- `NewName` (`string`) — tag ``json:"new_name"``: NewName: Desired new name for the custom emoji.

#### `type ReplyThreadRequest` (struct)

```go
type ReplyThreadRequest struct {
	// Channel is the destination channel ID or name (mutually exclusive with UserIDs).
	Channel string
	// UserIDs opens or resumes a DM/MPIM before replying (mutually exclusive with Channel).
	UserIDs []string
	// ThreadTS is the parent message timestamp in Slack format (required).
	ThreadTS string
	// Markdown is the reply content sent via markdown_text, preserved verbatim
	// without TrimSpace (required).
	Markdown string
	// BroadcastToChannel also posts the threaded reply to the main channel.
	BroadcastToChannel bool
	// UnfurlLinks controls URL preview unfurling when non-nil.
	UnfurlLinks *bool
	// UnfurlMedia controls media preview unfurling when non-nil.
	UnfurlMedia *bool
	// AllowBroadcastMentions must be true to send <!channel>, <!here>,
	// <!everyone>, or <!subteam^ID> mentions.
	AllowBroadcastMentions bool
}
```

ReplyThreadRequest configures [Client.ReplyThread].

**Campos:**

- `Channel` (`string`): Channel is the destination channel ID or name (mutually exclusive with UserIDs).
- `UserIDs` (`[]string`): UserIDs opens or resumes a DM/MPIM before replying (mutually exclusive with Channel).
- `ThreadTS` (`string`): ThreadTS is the parent message timestamp in Slack format (required).
- `Markdown` (`string`): Markdown is the reply content sent via markdown_text, preserved verbatim
- `BroadcastToChannel` (`bool`): BroadcastToChannel also posts the threaded reply to the main channel.
- `UnfurlLinks` (`*bool`): UnfurlLinks controls URL preview unfurling when non-nil.
- `UnfurlMedia` (`*bool`): UnfurlMedia controls media preview unfurling when non-nil.
- `AllowBroadcastMentions` (`bool`): AllowBroadcastMentions must be true to send <!channel>, <!here>,

#### `type ReserveFileUploadParams` (struct)

```go
type ReserveFileUploadParams struct {
	// Length: Exact file size in bytes; must be greater than zero.
	Length int64 `json:"length"`
	// AltTxt: Optional image description for screen readers, at most 1000 characters.
	AltTxt string `json:"alt_txt,omitzero"`
	// Filename: Name of the file that will be uploaded.
	Filename string `json:"filename"`
	// SnippetType: Optional Slack syntax type for a text snippet.
	SnippetType string `json:"snippet_type,omitzero"`
}
```

ReserveFileUploadParams holds input parameters for [Client.ReserveFileUpload] (SLACK_RESERVE_FILE_UPLOAD).

**Campos:**

- `Length` (`int64`) — tag ``json:"length"``: Length: Exact file size in bytes; must be greater than zero.
- `AltTxt` (`string`) — tag ``json:"alt_txt,omitzero"``: AltTxt: Optional image description for screen readers, at most 1000 characters.
- `Filename` (`string`) — tag ``json:"filename"``: Filename: Name of the file that will be uploaded.
- `SnippetType` (`string`) — tag ``json:"snippet_type,omitzero"``: SnippetType: Optional Slack syntax type for a text snippet.

#### `type ResetUserSessionsParams` (struct)

```go
type ResetUserSessionsParams struct {
	// UserID: The ID of the user to wipe sessions for (e.g., U1234567890).
	UserID string `json:"user_id"`
	// WebOnly: Only expire web sessions.
	WebOnly *bool `json:"web_only,omitzero"`
	// MobileOnly: Only expire mobile sessions.
	MobileOnly *bool `json:"mobile_only,omitzero"`
}
```

ResetUserSessionsParams holds input parameters for [Client.ResetUserSessions] (SLACK_RESET_USER_SESSIONS).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The ID of the user to wipe sessions for (e.g., U1234567890).
- `WebOnly` (`*bool`) — tag ``json:"web_only,omitzero"``: WebOnly: Only expire web sessions.
- `MobileOnly` (`*bool`) — tag ``json:"mobile_only,omitzero"``: MobileOnly: Only expire mobile sessions.

#### `type RestrictAppInstallationParams` (struct)

```go
type RestrictAppInstallationParams struct {
	// AppID: The ID of the app to restrict (e.g., A08U8HZHY0Y).
	AppID string `json:"app_id,omitzero"`
	// TeamID: The workspace ID to restrict the app installation for (e.g., T1234567890).
	TeamID string `json:"team_id,omitzero"`
	// RequestID: The ID of the app installation request to restrict.
	RequestID string `json:"request_id,omitzero"`
	// EnterpriseID: The enterprise organization ID to restrict the app installation for (e.g., E0984HGHPJ6).
	EnterpriseID string `json:"enterprise_id,omitzero"`
}
```

RestrictAppInstallationParams holds input parameters for [Client.RestrictAppInstallation] (SLACK_RESTRICT_APP_INSTALLATION).

**Campos:**

- `AppID` (`string`) — tag ``json:"app_id,omitzero"``: AppID: The ID of the app to restrict (e.g., A08U8HZHY0Y).
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: The workspace ID to restrict the app installation for (e.g., T1234567890).
- `RequestID` (`string`) — tag ``json:"request_id,omitzero"``: RequestID: The ID of the app installation request to restrict.
- `EnterpriseID` (`string`) — tag ``json:"enterprise_id,omitzero"``: EnterpriseID: The enterprise organization ID to restrict the app installation for (e.g., E0984HGHPJ6).

#### `type RevokeFilePublicSharingParams` (struct)

```go
type RevokeFilePublicSharingParams struct {
	// File: The ID of the file for which to revoke the public URL.
	File string `json:"file"`
}
```

RevokeFilePublicSharingParams holds input parameters for [Client.RevokeFilePublicSharing] (SLACK_REVOKE_FILE_PUBLIC_SHARING).

**Campos:**

- `File` (`string`) — tag ``json:"file"``: File: The ID of the file for which to revoke the public URL.

#### `type ScheduleMessageParams` (struct)

```go
type ScheduleMessageParams struct {
	// Text: This sends raw text only, use markdown_text field for formatting.
	Text string `json:"text,omitzero"`
	// Parse: Message text treatment: `full` for special formatting, `none` otherwise (default).
	Parse string `json:"parse,omitzero"`
	// Blocks: **DEPRECATED**: Use `markdown_text` field instead.
	Blocks string `json:"blocks,omitzero"`
	// Channel: Channel, private group, or DM channel ID (e.g., C1234567890) or name (e.g., #general) to send the message to.
	Channel string `json:"channel,omitzero"`
	// PostAt: Unix EPOCH timestamp (integer seconds since 1970-01-01 00:00:00 UTC) for the future message send time.
	PostAt string `json:"post_at,omitzero"`
	// ThreadTs: Timestamp of the parent message for the scheduled message to be a thread reply.
	ThreadTs string `json:"thread_ts,omitzero"`
	// LinkNames: Pass true to automatically link channel names (e.g., #general) and usernames (e.g., @user).
	LinkNames *bool `json:"link_names,omitzero"`
	// Attachments: This is Slack's legacy 'secondary attachments' field for adding rich formatting elements like colored sidebars, structured fields, and...
	Attachments string `json:"attachments,omitzero"`
	// UnfurlLinks: Pass false to disable automatic link unfurling.
	UnfurlLinks *bool `json:"unfurl_links,omitzero"`
	// UnfurlMedia: Pass false to disable automatic media unfurling.
	UnfurlMedia *bool `json:"unfurl_media,omitzero"`
	// MarkdownText: **PREFERRED**: Write your scheduled message in markdown for nicely formatted display.
	MarkdownText string `json:"markdown_text,omitzero"`
	// ReplyBroadcast: With `thread_ts`, makes reply visible to all in channel, not just thread members.
	ReplyBroadcast *bool `json:"reply_broadcast,omitzero"`
}
```

ScheduleMessageParams holds input parameters for [Client.ScheduleMessage] (SLACK_SCHEDULE_MESSAGE).

**Campos:**

- `Text` (`string`) — tag ``json:"text,omitzero"``: Text: This sends raw text only, use markdown_text field for formatting.
- `Parse` (`string`) — tag ``json:"parse,omitzero"``: Parse: Message text treatment: `full` for special formatting, `none` otherwise (default).
- `Blocks` (`string`) — tag ``json:"blocks,omitzero"``: Blocks: **DEPRECATED**: Use `markdown_text` field instead.
- `Channel` (`string`) — tag ``json:"channel,omitzero"``: Channel: Channel, private group, or DM channel ID (e.g., C1234567890) or name (e.g., #general) to send the message to.
- `PostAt` (`string`) — tag ``json:"post_at,omitzero"``: PostAt: Unix EPOCH timestamp (integer seconds since 1970-01-01 00:00:00 UTC) for the future message send time.
- `ThreadTs` (`string`) — tag ``json:"thread_ts,omitzero"``: ThreadTs: Timestamp of the parent message for the scheduled message to be a thread reply.
- `LinkNames` (`*bool`) — tag ``json:"link_names,omitzero"``: LinkNames: Pass true to automatically link channel names (e.g., #general) and usernames (e.g., @user).
- `Attachments` (`string`) — tag ``json:"attachments,omitzero"``: Attachments: This is Slack's legacy 'secondary attachments' field for adding rich formatting elements like colored sidebars, structured fields, and...
- `UnfurlLinks` (`*bool`) — tag ``json:"unfurl_links,omitzero"``: UnfurlLinks: Pass false to disable automatic link unfurling.
- `UnfurlMedia` (`*bool`) — tag ``json:"unfurl_media,omitzero"``: UnfurlMedia: Pass false to disable automatic media unfurling.
- `MarkdownText` (`string`) — tag ``json:"markdown_text,omitzero"``: MarkdownText: **PREFERRED**: Write your scheduled message in markdown for nicely formatted display.
- `ReplyBroadcast` (`*bool`) — tag ``json:"reply_broadcast,omitzero"``: ReplyBroadcast: With `thread_ts`, makes reply visible to all in channel, not just thread members.

#### `type SchedulePostRequest` (struct)

```go
type SchedulePostRequest struct {
	// Channel is the destination channel ID or name (mutually exclusive with UserIDs).
	Channel string
	// UserIDs opens or resumes a DM/MPIM before scheduling (mutually exclusive with Channel).
	UserIDs []string
	// PostAt is the future send time, strictly after now and at most 120 days
	// ahead (required). Slack evaluates timestamps in UTC.
	PostAt time.Time
	// Markdown is the scheduled message content, preserved verbatim without
	// TrimSpace (required).
	Markdown string
	// ThreadTS optionally schedules the message as a reply to a parent thread.
	ThreadTS string
	// BroadcastToChannel also posts a scheduled thread reply to the main
	// channel; requires ThreadTS.
	BroadcastToChannel bool
	// UnfurlLinks controls URL preview unfurling when non-nil. Note: Slack's
	// chat.scheduleMessage has a known limitation where this flag may not be
	// honored on scheduled messages.
	UnfurlLinks *bool
	// UnfurlMedia controls media preview unfurling when non-nil. Note: Slack's
	// chat.scheduleMessage has a known limitation where this flag may not be
	// honored on scheduled messages.
	UnfurlMedia *bool
	// AllowBroadcastMentions must be true to schedule <!channel>, <!here>,
	// <!everyone>, or <!subteam^ID> mentions.
	AllowBroadcastMentions bool
}
```

SchedulePostRequest configures [Client.SchedulePost].

**Campos:**

- `Channel` (`string`): Channel is the destination channel ID or name (mutually exclusive with UserIDs).
- `UserIDs` (`[]string`): UserIDs opens or resumes a DM/MPIM before scheduling (mutually exclusive with Channel).
- `PostAt` (`time.Time`): PostAt is the future send time, strictly after now and at most 120 days
- `Markdown` (`string`): Markdown is the scheduled message content, preserved verbatim without
- `ThreadTS` (`string`): ThreadTS optionally schedules the message as a reply to a parent thread.
- `BroadcastToChannel` (`bool`): BroadcastToChannel also posts a scheduled thread reply to the main
- `UnfurlLinks` (`*bool`): UnfurlLinks controls URL preview unfurling when non-nil. Note: Slack's
- `UnfurlMedia` (`*bool`): UnfurlMedia controls media preview unfurling when non-nil. Note: Slack's
- `AllowBroadcastMentions` (`bool`): AllowBroadcastMentions must be true to schedule <!channel>, <!here>,

#### `type SchedulePostResult` (struct)

```go
type SchedulePostResult struct {
	// ScheduledMessageID is the Slack scheduled_message_id used to cancel the
	// pending message with [Client.DeleteScheduledMessage].
	ScheduledMessageID string
	// Channel is the destination channel ID (including the channel opened via
	// UserIDs even when the subsequent schedule call fails).
	Channel string
	// PostAt is the scheduled UTC send time.
	PostAt time.Time
	// LogID is the Composio execution log identifier of the last tool call.
	LogID string
	// LogIDs records the Composio log identifier of every tool call executed.
	LogIDs []string
	// Raw preserves the raw JSON payload of the last tool call.
	Raw json.RawMessage
	// Raws preserves the raw JSON payload of every tool call executed.
	Raws []json.RawMessage
}
```

SchedulePostResult reports the outcome of [Client.SchedulePost].

**Campos:**

- `ScheduledMessageID` (`string`): ScheduledMessageID is the Slack scheduled_message_id used to cancel the
- `Channel` (`string`): Channel is the destination channel ID (including the channel opened via
- `PostAt` (`time.Time`): PostAt is the scheduled UTC send time.
- `LogID` (`string`): LogID is the Composio execution log identifier of the last tool call.
- `LogIDs` (`[]string`): LogIDs records the Composio log identifier of every tool call executed.
- `Raw` (`json.RawMessage`): Raw preserves the raw JSON payload of the last tool call.
- `Raws` (`[]json.RawMessage`): Raws preserves the raw JSON payload of every tool call executed.

**Métodos:**

```go
func (r SchedulePostResult) GoString() string
```

- **Retornos:** `string`

GoString formats r safely for %#v without exposing raw payloads.

```go
func (r SchedulePostResult) String() string
```

- **Retornos:** `string`

String formats r without exposing raw payloads or message content.

#### `type SearchAllParams` (struct)

```go
type SearchAllParams struct {
	// Page: Page number of results to return; default is 1.
	Page *int64 `json:"page,omitzero"`
	// Sort: Sort by `score` (relevance) or `timestamp` (chronological).
	Sort string `json:"sort,omitzero"`
	// Count: Number of results per page; default is 20; max is 100.
	Count *int64 `json:"count,omitzero"`
	// Query: Search query supporting Slack search modifiers/booleans.
	Query string `json:"query"`
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
	// SortDir: Sort direction: `asc` or `desc`.
	SortDir string `json:"sort_dir,omitzero"`
	// Highlight: If true, search terms are wrapped with markers for client-side highlighting.
	Highlight *bool `json:"highlight,omitzero"`
}
```

SearchAllParams holds input parameters for [Client.SearchAll] (SLACK_SEARCH_ALL).

**Campos:**

- `Page` (`*int64`) — tag ``json:"page,omitzero"``: Page: Page number of results to return; default is 1.
- `Sort` (`string`) — tag ``json:"sort,omitzero"``: Sort: Sort by `score` (relevance) or `timestamp` (chronological).
- `Count` (`*int64`) — tag ``json:"count,omitzero"``: Count: Number of results per page; default is 20; max is 100.
- `Query` (`string`) — tag ``json:"query"``: Query: Search query supporting Slack search modifiers/booleans.
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID of the Slack workspace (team) to operate on, e.g.
- `SortDir` (`string`) — tag ``json:"sort_dir,omitzero"``: SortDir: Sort direction: `asc` or `desc`.
- `Highlight` (`*bool`) — tag ``json:"highlight,omitzero"``: Highlight: If true, search terms are wrapped with markers for client-side highlighting.

#### `type SearchContextParams` (struct)

```go
type SearchContextParams struct {
	// Sort: Sort results by 'score' (relevance) or 'timestamp' (chronological).
	Sort string `json:"sort,omitzero"`
	// After: Unix timestamp. Only return results from after this date.
	After *int64 `json:"after,omitzero"`
	// Limit: Maximum number of results per page.
	Limit *int64 `json:"limit,omitzero"`
	// Query: Search query. Supports both keyword search and natural language questions. Natural language queries (starting with what/where/how or...
	Query string `json:"query"`
	// Before: Unix timestamp. Only return results from before this date.
	Before *int64 `json:"before,omitzero"`
	// Cursor: Pagination cursor from a previous response's next_cursor field.
	Cursor string `json:"cursor,omitzero"`
	// SortDir: Sort direction: 'asc' (ascending) or 'desc' (descending).
	SortDir string `json:"sort_dir,omitzero"`
	// Highlight: Highlight matching search terms in the results.
	Highlight *bool `json:"highlight,omitzero"`
	// Modifiers: Additional search modifiers in 'modifier:value' format.
	Modifiers string `json:"modifiers,omitzero"`
	// ActionToken: Action token from a Slack event payload.
	ActionToken string `json:"action_token,omitzero"`
	// IncludeBots: Include bot messages in search results.
	IncludeBots *bool `json:"include_bots,omitzero"`
	// TermClauses: List of search term clauses for conjunctive matching.
	TermClauses []string `json:"term_clauses,omitzero"`
	// ChannelTypes: Comma-separated channel types to include: public_channel, private_channel, mpim, im.
	ChannelTypes string `json:"channel_types,omitzero"`
	// ContentTypes: Comma-separated content types to search: messages, files, channels, users.
	ContentTypes string `json:"content_types,omitzero"`
	// ContextChannelID: Provide channel context for the search.
	ContextChannelID string `json:"context_channel_id,omitzero"`
	// IncludeDeletedUsers: Include deleted users in search results.
	IncludeDeletedUsers *bool `json:"include_deleted_users,omitzero"`
	// IncludeMessageBlocks: Return message blocks in the response.
	IncludeMessageBlocks *bool `json:"include_message_blocks,omitzero"`
	// DisableSemanticSearch: When true, forces keyword-only search even if the workspace has AI/semantic search available.
	DisableSemanticSearch *bool `json:"disable_semantic_search,omitzero"`
	// IncludeContextMessages: Include surrounding messages before and after each result for conversational context.
	IncludeContextMessages *bool `json:"include_context_messages,omitzero"`
	// IncludeArchivedChannels: Include results from archived channels.
	IncludeArchivedChannels *bool `json:"include_archived_channels,omitzero"`
}
```

SearchContextParams holds input parameters for [Client.SearchContext] (SLACK_ASSISTANT_SEARCH_CONTEXT).

**Campos:**

- `Sort` (`string`) — tag ``json:"sort,omitzero"``: Sort: Sort results by 'score' (relevance) or 'timestamp' (chronological).
- `After` (`*int64`) — tag ``json:"after,omitzero"``: After: Unix timestamp. Only return results from after this date.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of results per page.
- `Query` (`string`) — tag ``json:"query"``: Query: Search query. Supports both keyword search and natural language questions. Natural language queries (starting with what/where/how or...
- `Before` (`*int64`) — tag ``json:"before,omitzero"``: Before: Unix timestamp. Only return results from before this date.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Pagination cursor from a previous response's next_cursor field.
- `SortDir` (`string`) — tag ``json:"sort_dir,omitzero"``: SortDir: Sort direction: 'asc' (ascending) or 'desc' (descending).
- `Highlight` (`*bool`) — tag ``json:"highlight,omitzero"``: Highlight: Highlight matching search terms in the results.
- `Modifiers` (`string`) — tag ``json:"modifiers,omitzero"``: Modifiers: Additional search modifiers in 'modifier:value' format.
- `ActionToken` (`string`) — tag ``json:"action_token,omitzero"``: ActionToken: Action token from a Slack event payload.
- `IncludeBots` (`*bool`) — tag ``json:"include_bots,omitzero"``: IncludeBots: Include bot messages in search results.
- `TermClauses` (`[]string`) — tag ``json:"term_clauses,omitzero"``: TermClauses: List of search term clauses for conjunctive matching.
- `ChannelTypes` (`string`) — tag ``json:"channel_types,omitzero"``: ChannelTypes: Comma-separated channel types to include: public_channel, private_channel, mpim, im.
- `ContentTypes` (`string`) — tag ``json:"content_types,omitzero"``: ContentTypes: Comma-separated content types to search: messages, files, channels, users.
- `ContextChannelID` (`string`) — tag ``json:"context_channel_id,omitzero"``: ContextChannelID: Provide channel context for the search.
- `IncludeDeletedUsers` (`*bool`) — tag ``json:"include_deleted_users,omitzero"``: IncludeDeletedUsers: Include deleted users in search results.
- `IncludeMessageBlocks` (`*bool`) — tag ``json:"include_message_blocks,omitzero"``: IncludeMessageBlocks: Return message blocks in the response.
- `DisableSemanticSearch` (`*bool`) — tag ``json:"disable_semantic_search,omitzero"``: DisableSemanticSearch: When true, forces keyword-only search even if the workspace has AI/semantic search available.
- `IncludeContextMessages` (`*bool`) — tag ``json:"include_context_messages,omitzero"``: IncludeContextMessages: Include surrounding messages before and after each result for conversational context.
- `IncludeArchivedChannels` (`*bool`) — tag ``json:"include_archived_channels,omitzero"``: IncludeArchivedChannels: Include results from archived channels.

#### `type SearchEnterpriseChannelsParams` (struct)

```go
type SearchEnterpriseChannelsParams struct {
	// Sort: Sort method for channel search results.
	Sort string `json:"sort,omitzero"`
	// Limit: Maximum number of items to be returned.
	Limit *int64 `json:"limit,omitzero"`
	// Query: Name of the channel to query by.
	Query string `json:"query,omitzero"`
	// Cursor: Set cursor to next_cursor returned by the previous call to list items in the next page.
	Cursor string `json:"cursor,omitzero"`
	// SortDir: Sort direction for channel search results.
	SortDir string `json:"sort_dir,omitzero"`
	// TeamIDs: Comma separated string of team IDs, signifying the workspaces to search through.
	TeamIDs string `json:"team_ids,omitzero"`
	// TotalCountOnly: Only return the total_count of channels.
	TotalCountOnly *bool `json:"total_count_only,omitzero"`
	// ConnectedTeamIDs: Comma separated string of encoded team IDs, signifying the external organizations to search through.
	ConnectedTeamIDs string `json:"connected_team_ids,omitzero"`
	// SearchChannelTypes: The type of channel to include or exclude in the search.
	SearchChannelTypes string `json:"search_channel_types,omitzero"`
}
```

SearchEnterpriseChannelsParams holds input parameters for [Client.SearchEnterpriseChannels] (SLACK_ADMIN_CONVERSATIONS_SEARCH).

**Campos:**

- `Sort` (`string`) — tag ``json:"sort,omitzero"``: Sort: Sort method for channel search results.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of items to be returned.
- `Query` (`string`) — tag ``json:"query,omitzero"``: Query: Name of the channel to query by.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Set cursor to next_cursor returned by the previous call to list items in the next page.
- `SortDir` (`string`) — tag ``json:"sort_dir,omitzero"``: SortDir: Sort direction for channel search results.
- `TeamIDs` (`string`) — tag ``json:"team_ids,omitzero"``: TeamIDs: Comma separated string of team IDs, signifying the workspaces to search through.
- `TotalCountOnly` (`*bool`) — tag ``json:"total_count_only,omitzero"``: TotalCountOnly: Only return the total_count of channels.
- `ConnectedTeamIDs` (`string`) — tag ``json:"connected_team_ids,omitzero"``: ConnectedTeamIDs: Comma separated string of encoded team IDs, signifying the external organizations to search through.
- `SearchChannelTypes` (`string`) — tag ``json:"search_channel_types,omitzero"``: SearchChannelTypes: The type of channel to include or exclude in the search.

#### `type SearchFilesParams` (struct)

```go
type SearchFilesParams struct {
	// Page: Page number to return, from 1 to 100.
	Page *int64 `json:"page,omitzero"`
	// Sort: Sort matches by relevance score or timestamp.
	Sort string `json:"sort,omitzero"`
	// Count: Number of file matches to return per page, from 1 to 100.
	Count *int64 `json:"count,omitzero"`
	// Query: Slack file search query, including supported search modifiers.
	Query string `json:"query"`
	// TeamID: Workspace ID required for org-level Enterprise Grid tokens; omit for workspace tokens.
	TeamID string `json:"team_id,omitzero"`
	// SortDir: Sort matches in ascending or descending order.
	SortDir string `json:"sort_dir,omitzero"`
	// Highlight: Wrap matching terms in Slack highlight markers.
	Highlight *bool `json:"highlight,omitzero"`
}
```

SearchFilesParams holds input parameters for [Client.SearchFiles] (SLACK_SEARCH_FILES).

**Campos:**

- `Page` (`*int64`) — tag ``json:"page,omitzero"``: Page: Page number to return, from 1 to 100.
- `Sort` (`string`) — tag ``json:"sort,omitzero"``: Sort: Sort matches by relevance score or timestamp.
- `Count` (`*int64`) — tag ``json:"count,omitzero"``: Count: Number of file matches to return per page, from 1 to 100.
- `Query` (`string`) — tag ``json:"query"``: Query: Slack file search query, including supported search modifiers.
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: Workspace ID required for org-level Enterprise Grid tokens; omit for workspace tokens.
- `SortDir` (`string`) — tag ``json:"sort_dir,omitzero"``: SortDir: Sort matches in ascending or descending order.
- `Highlight` (`*bool`) — tag ``json:"highlight,omitzero"``: Highlight: Wrap matching terms in Slack highlight markers.

#### `type SearchMatch` (struct)

```go
type SearchMatch struct {
	// ChannelID is the channel ID where the message was posted.
	ChannelID string
	// ChannelName is the channel name when reported.
	ChannelName string
	// TS is the message timestamp.
	TS string
	// User is the author user ID.
	User string
	// Username is the author username when reported.
	Username string
	// Text is the matched message text.
	Text string
	// Permalink is the official Slack permalink URL for the message.
	Permalink string
	// Raw preserves the original JSON object for this match.
	Raw json.RawMessage
}
```

SearchMatch represents one matched Slack message returned by
[Client.FindMessages].

**Campos:**

- `ChannelID` (`string`): ChannelID is the channel ID where the message was posted.
- `ChannelName` (`string`): ChannelName is the channel name when reported.
- `TS` (`string`): TS is the message timestamp.
- `User` (`string`): User is the author user ID.
- `Username` (`string`): Username is the author username when reported.
- `Text` (`string`): Text is the matched message text.
- `Permalink` (`string`): Permalink is the official Slack permalink URL for the message.
- `Raw` (`json.RawMessage`): Raw preserves the original JSON object for this match.

**Métodos:**

```go
func (m SearchMatch) GoString() string
```

- **Retornos:** `string`

GoString formats m safely for %#v without exposing message text.

```go
func (m SearchMatch) String() string
```

- **Retornos:** `string`

String formats m without exposing message text, usernames, or raw data.

#### `type SearchMessagesParams` (struct)

```go
type SearchMessagesParams struct {
	// Page: Page number for manual pagination control.
	Page *int64 `json:"page,omitzero"`
	// Sort: Sort results by `score` (relevance) or `timestamp` (chronological).
	Sort string `json:"sort,omitzero"`
	// Count: Without auto_paginate: Number of messages per page (default 20, max 100).
	Count *int64 `json:"count,omitzero"`
	// Query: Search query supporting various modifiers for precise filtering: **Location Modifiers:** - `in:#channel-name` - Messages in specific...
	Query string `json:"query"`
	// Cursor: Cursor for cursor-mark pagination.
	Cursor string `json:"cursor,omitzero"`
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
	// SortDir: Sort direction: `asc` (ascending) or `desc` (descending).
	SortDir string `json:"sort_dir,omitzero"`
	// Highlight: Enable highlighting of search terms in results.
	Highlight *bool `json:"highlight,omitzero"`
	// AutoPaginate: When enabled, 'count' becomes the total messages desired instead of per-page limit.
	AutoPaginate *bool `json:"auto_paginate,omitzero"`
}
```

SearchMessagesParams holds input parameters for [Client.SearchMessages] (SLACK_SEARCH_MESSAGES).

**Campos:**

- `Page` (`*int64`) — tag ``json:"page,omitzero"``: Page: Page number for manual pagination control.
- `Sort` (`string`) — tag ``json:"sort,omitzero"``: Sort: Sort results by `score` (relevance) or `timestamp` (chronological).
- `Count` (`*int64`) — tag ``json:"count,omitzero"``: Count: Without auto_paginate: Number of messages per page (default 20, max 100).
- `Query` (`string`) — tag ``json:"query"``: Query: Search query supporting various modifiers for precise filtering: **Location Modifiers:** - `in:#channel-name` - Messages in specific...
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Cursor for cursor-mark pagination.
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID of the Slack workspace (team) to operate on, e.g.
- `SortDir` (`string`) — tag ``json:"sort_dir,omitzero"``: SortDir: Sort direction: `asc` (ascending) or `desc` (descending).
- `Highlight` (`*bool`) — tag ``json:"highlight,omitzero"``: Highlight: Enable highlighting of search terms in results.
- `AutoPaginate` (`*bool`) — tag ``json:"auto_paginate,omitzero"``: AutoPaginate: When enabled, 'count' becomes the total messages desired instead of per-page limit.

#### `type SearchMessagesResult` (struct)

```go
type SearchMessagesResult struct {
	// Query is the search query that was executed.
	Query string
	// Total is the total number of matches reported by Slack, or nil when absent.
	Total *int64
	// Matches holds all decoded message matches across fetched pages.
	Matches []SearchMatch
	// PagesRead is the number of pages fetched.
	PagesRead int
	// NextCursor holds the cursor for the next page when more results exist.
	NextCursor string
	// Truncated is true when more pages remained after MaxPages.
	Truncated bool
	// LogIDs records every Composio log identifier from the paginated calls.
	LogIDs []string
	// Raw preserves the raw JSON payload of the last page fetched.
	Raw json.RawMessage
	// Raws preserves the raw JSON payload of every page fetched.
	Raws []json.RawMessage
}
```

SearchMessagesResult holds the matches returned by [Client.FindMessages].

**Campos:**

- `Query` (`string`): Query is the search query that was executed.
- `Total` (`*int64`): Total is the total number of matches reported by Slack, or nil when absent.
- `Matches` (`[]SearchMatch`): Matches holds all decoded message matches across fetched pages.
- `PagesRead` (`int`): PagesRead is the number of pages fetched.
- `NextCursor` (`string`): NextCursor holds the cursor for the next page when more results exist.
- `Truncated` (`bool`): Truncated is true when more pages remained after MaxPages.
- `LogIDs` (`[]string`): LogIDs records every Composio log identifier from the paginated calls.
- `Raw` (`json.RawMessage`): Raw preserves the raw JSON payload of the last page fetched.
- `Raws` (`[]json.RawMessage`): Raws preserves the raw JSON payload of every page fetched.

**Métodos:**

```go
func (r SearchMessagesResult) GoString() string
```

- **Retornos:** `string`

GoString formats r safely for %#v without exposing message text.

```go
func (r SearchMessagesResult) String() string
```

- **Retornos:** `string`

String formats r without exposing query content, message text, or raw payloads.

#### `type SendEphemeralMessageParams` (struct)

```go
type SendEphemeralMessageParams struct {
	// Text: The message text to display.
	Text string `json:"text,omitzero"`
	// User: User ID of the user to send the ephemeral message to.
	User string `json:"user"`
	// Parse: Controls text parsing behavior.
	Parse string `json:"parse,omitzero"`
	// Blocks: A JSON-based array of structured blocks, presented as a URL-encoded string.
	Blocks string `json:"blocks,omitzero"`
	// AsUser: Legacy parameter for authenticated user authorship.
	AsUser *bool `json:"as_user,omitzero"`
	// Channel: Channel, private group, or DM channel to send message to.
	Channel string `json:"channel"`
	// IconURL: URL to an image to use as the icon for this message.
	IconURL string `json:"icon_url,omitzero"`
	// Username: Set your bot's user name.
	Username string `json:"username,omitzero"`
	// ThreadTs: Provide another message's ts value to make this message a reply.
	ThreadTs string `json:"thread_ts,omitzero"`
	// IconEmoji: Emoji to use as the icon for this message.
	IconEmoji string `json:"icon_emoji,omitzero"`
	// LinkNames: Find and link channel names and usernames.
	LinkNames *bool `json:"link_names,omitzero"`
	// Attachments: This is Slack's legacy 'secondary attachments' field for adding rich formatting elements like colored sidebars, structured fields, and...
	Attachments string `json:"attachments,omitzero"`
	// MarkdownText: PREFERRED: Write your ephemeral message in markdown for nicely formatted display.
	MarkdownText string `json:"markdown_text,omitzero"`
}
```

SendEphemeralMessageParams holds input parameters for [Client.SendEphemeralMessage] (SLACK_SEND_EPHEMERAL_MESSAGE).

**Campos:**

- `Text` (`string`) — tag ``json:"text,omitzero"``: Text: The message text to display.
- `User` (`string`) — tag ``json:"user"``: User: User ID of the user to send the ephemeral message to.
- `Parse` (`string`) — tag ``json:"parse,omitzero"``: Parse: Controls text parsing behavior.
- `Blocks` (`string`) — tag ``json:"blocks,omitzero"``: Blocks: A JSON-based array of structured blocks, presented as a URL-encoded string.
- `AsUser` (`*bool`) — tag ``json:"as_user,omitzero"``: AsUser: Legacy parameter for authenticated user authorship.
- `Channel` (`string`) — tag ``json:"channel"``: Channel: Channel, private group, or DM channel to send message to.
- `IconURL` (`string`) — tag ``json:"icon_url,omitzero"``: IconURL: URL to an image to use as the icon for this message.
- `Username` (`string`) — tag ``json:"username,omitzero"``: Username: Set your bot's user name.
- `ThreadTs` (`string`) — tag ``json:"thread_ts,omitzero"``: ThreadTs: Provide another message's ts value to make this message a reply.
- `IconEmoji` (`string`) — tag ``json:"icon_emoji,omitzero"``: IconEmoji: Emoji to use as the icon for this message.
- `LinkNames` (`*bool`) — tag ``json:"link_names,omitzero"``: LinkNames: Find and link channel names and usernames.
- `Attachments` (`string`) — tag ``json:"attachments,omitzero"``: Attachments: This is Slack's legacy 'secondary attachments' field for adding rich formatting elements like colored sidebars, structured fields, and...
- `MarkdownText` (`string`) — tag ``json:"markdown_text,omitzero"``: MarkdownText: PREFERRED: Write your ephemeral message in markdown for nicely formatted display.

#### `type SendMeMessageParams` (struct)

```go
type SendMeMessageParams struct {
	// Text: Content of the 'me message', displayed as an action performed by the user (e.g., if text is 'is feeling happy', it appears as '*User is...
	Text string `json:"text,omitzero"`
	// Channel: Specifies the target channel by its public ID (e.g., 'C1234567890'), private group ID, IM channel ID, or name (e.g., '#general',...
	Channel string `json:"channel,omitzero"`
}
```

SendMeMessageParams holds input parameters for [Client.SendMeMessage] (SLACK_SEND_ME_MESSAGE).

**Campos:**

- `Text` (`string`) — tag ``json:"text,omitzero"``: Text: Content of the 'me message', displayed as an action performed by the user (e.g., if text is 'is feeling happy', it appears as '*User is...
- `Channel` (`string`) — tag ``json:"channel,omitzero"``: Channel: Specifies the target channel by its public ID (e.g., 'C1234567890'), private group ID, IM channel ID, or name (e.g., '#general',...

#### `type SendMessageLegacyParams` (struct)

```go
type SendMessageLegacyParams struct {
	// Text: DEPRECATED: This sends raw text only, use markdown_text field.
	Text string `json:"text,omitzero"`
	// Parse: Message text parsing behavior.
	Parse string `json:"parse,omitzero"`
	// Blocks: DEPRECATED: Use `markdown_text` field instead.
	Blocks json.RawMessage `json:"blocks,omitzero"`
	// Mrkdwn: Controls Slack mrkdwn formatting for the top-level `text` field ONLY.
	Mrkdwn *bool `json:"mrkdwn,omitzero"`
	// Channel: ID or name of the channel, private group, or IM channel to send the message to.
	Channel string `json:"channel"`
	// ThreadTs: Timestamp (`ts`) of an existing message to make this a threaded reply.
	ThreadTs string `json:"thread_ts,omitzero"`
	// LinkNames: Automatically hyperlink channel names (e.g., #channel) and usernames (e.g., @user) in message text.
	LinkNames *bool `json:"link_names,omitzero"`
	// Attachments: This is Slack's legacy 'secondary attachments' field for adding rich formatting elements like colored sidebars, structured fields, and...
	Attachments string `json:"attachments,omitzero"`
	// UnfurlLinks: Enable unfurling of text-based URLs.
	UnfurlLinks *bool `json:"unfurl_links,omitzero"`
	// UnfurlMedia: Enable media previews (images, videos) from URLs.
	UnfurlMedia *bool `json:"unfurl_media,omitzero"`
	// MarkdownText: PREFERRED: Write your message in markdown for nicely formatted display.
	MarkdownText string `json:"markdown_text,omitzero"`
	// ReplyBroadcast: If `true` for a threaded reply, also posts to main channel.
	ReplyBroadcast *bool `json:"reply_broadcast,omitzero"`
}
```

SendMessageLegacyParams holds input parameters for [Client.SendMessageLegacy] (SLACK_CHAT_POST_MESSAGE).

**Campos:**

- `Text` (`string`) — tag ``json:"text,omitzero"``: Text: DEPRECATED: This sends raw text only, use markdown_text field.
- `Parse` (`string`) — tag ``json:"parse,omitzero"``: Parse: Message text parsing behavior.
- `Blocks` (`json.RawMessage`) — tag ``json:"blocks,omitzero"``: Blocks: DEPRECATED: Use `markdown_text` field instead.
- `Mrkdwn` (`*bool`) — tag ``json:"mrkdwn,omitzero"``: Mrkdwn: Controls Slack mrkdwn formatting for the top-level `text` field ONLY.
- `Channel` (`string`) — tag ``json:"channel"``: Channel: ID or name of the channel, private group, or IM channel to send the message to.
- `ThreadTs` (`string`) — tag ``json:"thread_ts,omitzero"``: ThreadTs: Timestamp (`ts`) of an existing message to make this a threaded reply.
- `LinkNames` (`*bool`) — tag ``json:"link_names,omitzero"``: LinkNames: Automatically hyperlink channel names (e.g., #channel) and usernames (e.g., @user) in message text.
- `Attachments` (`string`) — tag ``json:"attachments,omitzero"``: Attachments: This is Slack's legacy 'secondary attachments' field for adding rich formatting elements like colored sidebars, structured fields, and...
- `UnfurlLinks` (`*bool`) — tag ``json:"unfurl_links,omitzero"``: UnfurlLinks: Enable unfurling of text-based URLs.
- `UnfurlMedia` (`*bool`) — tag ``json:"unfurl_media,omitzero"``: UnfurlMedia: Enable media previews (images, videos) from URLs.
- `MarkdownText` (`string`) — tag ``json:"markdown_text,omitzero"``: MarkdownText: PREFERRED: Write your message in markdown for nicely formatted display.
- `ReplyBroadcast` (`*bool`) — tag ``json:"reply_broadcast,omitzero"``: ReplyBroadcast: If `true` for a threaded reply, also posts to main channel.

#### `type SendMessageParams` (struct)

```go
type SendMessageParams struct {
	// Blocks: Use this instead of `markdown_text` only when you need Slack Block Kit capabilities that Markdown cannot express: buttons,...
	Blocks []json.RawMessage `json:"blocks,omitzero"`
	// Channel: ID or name of the channel, private group, or IM channel to send the message to.
	Channel string `json:"channel"`
	// ThreadTs: Timestamp (`ts`) of an existing message to make this a threaded reply.
	ThreadTs string `json:"thread_ts,omitzero"`
	// UnfurlLinks: Enable unfurling of text-based URLs.
	UnfurlLinks *bool `json:"unfurl_links,omitzero"`
	// UnfurlMedia: Enable media previews (images, videos) from URLs.
	UnfurlMedia *bool `json:"unfurl_media,omitzero"`
	// FallbackText: Optional only when using `blocks`.
	FallbackText string `json:"fallback_text,omitzero"`
	// MarkdownText: Use this for normal LLM-written message content.
	MarkdownText string `json:"markdown_text,omitzero"`
	// ReplyBroadcast: If `true` for a threaded reply, also posts to main channel.
	ReplyBroadcast *bool `json:"reply_broadcast,omitzero"`
}
```

SendMessageParams holds input parameters for [Client.SendMessage] (SLACK_SEND_MESSAGE).

**Campos:**

- `Blocks` (`[]json.RawMessage`) — tag ``json:"blocks,omitzero"``: Blocks: Use this instead of `markdown_text` only when you need Slack Block Kit capabilities that Markdown cannot express: buttons,...
- `Channel` (`string`) — tag ``json:"channel"``: Channel: ID or name of the channel, private group, or IM channel to send the message to.
- `ThreadTs` (`string`) — tag ``json:"thread_ts,omitzero"``: ThreadTs: Timestamp (`ts`) of an existing message to make this a threaded reply.
- `UnfurlLinks` (`*bool`) — tag ``json:"unfurl_links,omitzero"``: UnfurlLinks: Enable unfurling of text-based URLs.
- `UnfurlMedia` (`*bool`) — tag ``json:"unfurl_media,omitzero"``: UnfurlMedia: Enable media previews (images, videos) from URLs.
- `FallbackText` (`string`) — tag ``json:"fallback_text,omitzero"``: FallbackText: Optional only when using `blocks`.
- `MarkdownText` (`string`) — tag ``json:"markdown_text,omitzero"``: MarkdownText: Use this for normal LLM-written message content.
- `ReplyBroadcast` (`*bool`) — tag ``json:"reply_broadcast,omitzero"``: ReplyBroadcast: If `true` for a threaded reply, also posts to main channel.

#### `type SetAdminUserParams` (struct)

```go
type SetAdminUserParams struct {
	// TeamID: The ID of the workspace (e.g., T1234567890) where the user will be set as admin.
	TeamID string `json:"team_id"`
	// UserID: The ID of the user (e.g., U1234567890) to designate as an admin.
	UserID string `json:"user_id"`
}
```

SetAdminUserParams holds input parameters for [Client.SetAdminUser] (SLACK_SET_ADMIN_USER).

**Campos:**

- `TeamID` (`string`) — tag ``json:"team_id"``: TeamID: The ID of the workspace (e.g., T1234567890) where the user will be set as admin.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The ID of the user (e.g., U1234567890) to designate as an admin.

#### `type SetCanvasAccessParams` (struct)

```go
type SetCanvasAccessParams struct {
	// UserIDs: One to 20 user IDs to grant access to.
	UserIDs []string `json:"user_ids,omitzero"`
	// CanvasID: Encoded ID of the Slack canvas whose access should be set.
	CanvasID string `json:"canvas_id"`
	// ChannelIDs: One to 20 regular channel IDs to grant access to.
	ChannelIDs []string `json:"channel_ids,omitzero"`
	// AccessLevel: Access level to grant.
	AccessLevel string `json:"access_level"`
}
```

SetCanvasAccessParams holds input parameters for [Client.SetCanvasAccess] (SLACK_SET_CANVAS_ACCESS).

**Campos:**

- `UserIDs` (`[]string`) — tag ``json:"user_ids,omitzero"``: UserIDs: One to 20 user IDs to grant access to.
- `CanvasID` (`string`) — tag ``json:"canvas_id"``: CanvasID: Encoded ID of the Slack canvas whose access should be set.
- `ChannelIDs` (`[]string`) — tag ``json:"channel_ids,omitzero"``: ChannelIDs: One to 20 regular channel IDs to grant access to.
- `AccessLevel` (`string`) — tag ``json:"access_level"``: AccessLevel: Access level to grant.

#### `type SetChannelWorkspacesParams` (struct)

```go
type SetChannelWorkspacesParams struct {
	// TeamID: The workspace to which the channel belongs.
	TeamID string `json:"team_id,omitzero"`
	// ChannelID: The encoded channel ID to add or remove to workspaces.
	ChannelID string `json:"channel_id"`
	// OrgChannel: True if channel has to be converted to an org channel.
	OrgChannel *bool `json:"org_channel,omitzero"`
	// TargetTeamIDs: A comma-separated list of workspaces to which the channel should be shared.
	TargetTeamIDs string `json:"target_team_ids,omitzero"`
}
```

SetChannelWorkspacesParams holds input parameters for [Client.SetChannelWorkspaces] (SLACK_SET_WORKSPACES_FOR_CHANNEL).

**Campos:**

- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: The workspace to which the channel belongs.
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The encoded channel ID to add or remove to workspaces.
- `OrgChannel` (`*bool`) — tag ``json:"org_channel,omitzero"``: OrgChannel: True if channel has to be converted to an org channel.
- `TargetTeamIDs` (`string`) — tag ``json:"target_team_ids,omitzero"``: TargetTeamIDs: A comma-separated list of workspaces to which the channel should be shared.

#### `type SetConversationPrefsParams` (struct)

```go
type SetConversationPrefsParams struct {
	// Prefs: The prefs for this channel in a stringified JSON format.
	Prefs string `json:"prefs"`
	// ChannelID: The channel to set the prefs for.
	ChannelID string `json:"channel_id"`
}
```

SetConversationPrefsParams holds input parameters for [Client.SetConversationPrefs] (SLACK_SET_CONVERSATION_PREFS).

**Campos:**

- `Prefs` (`string`) — tag ``json:"prefs"``: Prefs: The prefs for this channel in a stringified JSON format.
- `ChannelID` (`string`) — tag ``json:"channel_id"``: ChannelID: The channel to set the prefs for.

#### `type SetConversationPurposeParams` (struct)

```go
type SetConversationPurposeParams struct {
	// Channel: The ID of the conversation (channel, direct message, or group message) to set the purpose for.
	Channel string `json:"channel,omitzero"`
	// Purpose: The new purpose for the conversation.
	Purpose string `json:"purpose,omitzero"`
}
```

SetConversationPurposeParams holds input parameters for [Client.SetConversationPurpose] (SLACK_SET_CONVERSATION_PURPOSE).

**Campos:**

- `Channel` (`string`) — tag ``json:"channel,omitzero"``: Channel: The ID of the conversation (channel, direct message, or group message) to set the purpose for.
- `Purpose` (`string`) — tag ``json:"purpose,omitzero"``: Purpose: The new purpose for the conversation.

#### `type SetConversationTopicParams` (struct)

```go
type SetConversationTopicParams struct {
	// Topic: The new topic for the conversation.
	Topic string `json:"topic,omitzero"`
	// Channel: The ID of the public channel, private channel, direct message, or multi-person direct message conversation for which the topic will be set.
	Channel string `json:"channel,omitzero"`
}
```

SetConversationTopicParams holds input parameters for [Client.SetConversationTopic] (SLACK_SET_THE_TOPIC_OF_A_CONVERSATION).

**Campos:**

- `Topic` (`string`) — tag ``json:"topic,omitzero"``: Topic: The new topic for the conversation.
- `Channel` (`string`) — tag ``json:"channel,omitzero"``: Channel: The ID of the public channel, private channel, direct message, or multi-person direct message conversation for which the topic will be set.

#### `type SetDNDDurationParams` (struct)

```go
type SetDNDDurationParams struct {
	// NumMinutes: Number of minutes, from now, to snooze until.
	NumMinutes string `json:"num_minutes"`
}
```

SetDNDDurationParams holds input parameters for [Client.SetDNDDuration] (SLACK_SET_DND_DURATION).

**Campos:**

- `NumMinutes` (`string`) — tag ``json:"num_minutes"``: NumMinutes: Number of minutes, from now, to snooze until.

#### `type SetDefaultChannelsParams` (struct)

```go
type SetDefaultChannelsParams struct {
	// TeamID: ID for the workspace to set the default channel for.
	TeamID string `json:"team_id"`
	// ChannelIDs: A list of channel IDs to set as default channels.
	ChannelIDs json.RawMessage `json:"channel_ids"`
}
```

SetDefaultChannelsParams holds input parameters for [Client.SetDefaultChannels] (SLACK_SET_DEFAULT_CHANNELS).

**Campos:**

- `TeamID` (`string`) — tag ``json:"team_id"``: TeamID: ID for the workspace to set the default channel for.
- `ChannelIDs` (`json.RawMessage`) — tag ``json:"channel_ids"``: ChannelIDs: A list of channel IDs to set as default channels.

#### `type SetProfilePhotoParams` (struct)

```go
type SetProfilePhotoParams struct {
	// Image: Profile image file to upload.
	Image json.RawMessage `json:"image"`
	// CropW: Width/height of crop box (always square).
	CropW *int64 `json:"crop_w,omitzero"`
	// CropX: X coordinate of top-left corner of crop box.
	CropX *int64 `json:"crop_x,omitzero"`
	// CropY: Y coordinate of top-left corner of crop box.
	CropY *int64 `json:"crop_y,omitzero"`
}
```

SetProfilePhotoParams holds input parameters for [Client.SetProfilePhoto] (SLACK_SET_PROFILE_PHOTO).

**Campos:**

- `Image` (`json.RawMessage`) — tag ``json:"image"``: Image: Profile image file to upload.
- `CropW` (`*int64`) — tag ``json:"crop_w,omitzero"``: CropW: Width/height of crop box (always square).
- `CropX` (`*int64`) — tag ``json:"crop_x,omitzero"``: CropX: X coordinate of top-left corner of crop box.
- `CropY` (`*int64`) — tag ``json:"crop_y,omitzero"``: CropY: Y coordinate of top-left corner of crop box.

#### `type SetReadCursorParams` (struct)

```go
type SetReadCursorParams struct {
	// Ts: The timestamp of the message to mark as the most recently read.
	Ts string `json:"ts,omitzero"`
	// Channel: The ID of the public channel, private channel, or direct message to set the read cursor for.
	Channel string `json:"channel,omitzero"`
}
```

SetReadCursorParams holds input parameters for [Client.SetReadCursor] (SLACK_SET_READ_CURSOR_IN_A_CONVERSATION).

**Campos:**

- `Ts` (`string`) — tag ``json:"ts,omitzero"``: Ts: The timestamp of the message to mark as the most recently read.
- `Channel` (`string`) — tag ``json:"channel,omitzero"``: Channel: The ID of the public channel, private channel, or direct message to set the read cursor for.

#### `type SetSlackListAccessParams` (struct)

```go
type SetSlackListAccessParams struct {
	// ListID: ID of the Slack List to set sharing access on, e.g.
	ListID string `json:"list_id"`
	// UserIDs: IDs of the users to grant access to.
	UserIDs []string `json:"user_ids,omitzero"`
	// ChannelIDs: IDs of the channels to grant access to.
	ChannelIDs []string `json:"channel_ids,omitzero"`
	// AccessLevel: The access level to grant on the List.
	AccessLevel string `json:"access_level"`
}
```

SetSlackListAccessParams holds input parameters for [Client.SetSlackListAccess] (SLACK_SET_SLACK_LIST_ACCESS).

**Campos:**

- `ListID` (`string`) — tag ``json:"list_id"``: ListID: ID of the Slack List to set sharing access on, e.g.
- `UserIDs` (`[]string`) — tag ``json:"user_ids,omitzero"``: UserIDs: IDs of the users to grant access to.
- `ChannelIDs` (`[]string`) — tag ``json:"channel_ids,omitzero"``: ChannelIDs: IDs of the channels to grant access to.
- `AccessLevel` (`string`) — tag ``json:"access_level"``: AccessLevel: The access level to grant on the List.

#### `type SetStatusLegacyParams` (struct)

```go
type SetStatusLegacyParams struct {
	// Name: Name of a single profile field to set.
	Name string `json:"name,omitzero"`
	// User: ID of the user whose profile will be updated; defaults to authenticated user.
	User string `json:"user,omitzero"`
	// Value: Value for the single profile field specified by `name`.
	Value string `json:"value,omitzero"`
	// Profile: JSON string of key-value pairs for profile fields to update (max 50 fields, 255 chars per field name).
	Profile string `json:"profile,omitzero"`
}
```

SetStatusLegacyParams holds input parameters for [Client.SetStatusLegacy] (SLACK_SET_STATUS).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: Name of a single profile field to set.
- `User` (`string`) — tag ``json:"user,omitzero"``: User: ID of the user whose profile will be updated; defaults to authenticated user.
- `Value` (`string`) — tag ``json:"value,omitzero"``: Value: Value for the single profile field specified by `name`.
- `Profile` (`string`) — tag ``json:"profile,omitzero"``: Profile: JSON string of key-value pairs for profile fields to update (max 50 fields, 255 chars per field name).

#### `type SetUserActiveLegacyParams` (struct)

```go
type SetUserActiveLegacyParams struct {
}
```

SetUserActiveLegacyParams holds input parameters for [Client.SetUserActiveLegacy] (SLACK_SET_USER_ACTIVE).

#### `type SetUserPresenceLegacyParams` (struct)

```go
type SetUserPresenceLegacyParams struct {
	// Presence: The presence state to set for the user.
	Presence string `json:"presence"`
}
```

SetUserPresenceLegacyParams holds input parameters for [Client.SetUserPresenceLegacy] (SLACK_MANUALLY_SET_USER_PRESENCE).

**Campos:**

- `Presence` (`string`) — tag ``json:"presence"``: Presence: The presence state to set for the user.

#### `type SetUserPresenceParams` (struct)

```go
type SetUserPresenceParams struct {
	// Presence: The presence state to set for the user.
	Presence string `json:"presence"`
}
```

SetUserPresenceParams holds input parameters for [Client.SetUserPresence] (SLACK_SET_USER_PRESENCE).

**Campos:**

- `Presence` (`string`) — tag ``json:"presence"``: Presence: The presence state to set for the user.

#### `type SetUserProfileParams` (struct)

```go
type SetUserProfileParams struct {
	// Name: Name of a single profile field to set.
	Name string `json:"name,omitzero"`
	// User: ID of the user whose profile will be updated; defaults to authenticated user.
	User string `json:"user,omitzero"`
	// Value: Value for the single profile field specified by `name`.
	Value string `json:"value,omitzero"`
	// Profile: JSON string of key-value pairs for profile fields to update (max 50 fields, 255 chars per field name).
	Profile string `json:"profile,omitzero"`
}
```

SetUserProfileParams holds input parameters for [Client.SetUserProfile] (SLACK_SET_USER_PROFILE).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: Name of a single profile field to set.
- `User` (`string`) — tag ``json:"user,omitzero"``: User: ID of the user whose profile will be updated; defaults to authenticated user.
- `Value` (`string`) — tag ``json:"value,omitzero"``: Value: Value for the single profile field specified by `name`.
- `Profile` (`string`) — tag ``json:"profile,omitzero"``: Profile: JSON string of key-value pairs for profile fields to update (max 50 fields, 255 chars per field name).

#### `type SetWorkspaceDescriptionParams` (struct)

```go
type SetWorkspaceDescriptionParams struct {
	// TeamID: ID for the workspace to set the description for.
	TeamID string `json:"team_id"`
	// Description: The new description for the workspace.
	Description string `json:"description"`
}
```

SetWorkspaceDescriptionParams holds input parameters for [Client.SetWorkspaceDescription] (SLACK_SET_WORKSPACE_DESCRIPTION).

**Campos:**

- `TeamID` (`string`) — tag ``json:"team_id"``: TeamID: ID for the workspace to set the description for.
- `Description` (`string`) — tag ``json:"description"``: Description: The new description for the workspace.

#### `type SetWorkspaceIconParams` (struct)

```go
type SetWorkspaceIconParams struct {
	// TeamID: ID of the workspace to set the icon for.
	TeamID string `json:"team_id"`
	// ImageURL: Publicly accessible URL of the image to set as the workspace icon.
	ImageURL string `json:"image_url"`
}
```

SetWorkspaceIconParams holds input parameters for [Client.SetWorkspaceIcon] (SLACK_SET_WORKSPACE_ICON).

**Campos:**

- `TeamID` (`string`) — tag ``json:"team_id"``: TeamID: ID of the workspace to set the icon for.
- `ImageURL` (`string`) — tag ``json:"image_url"``: ImageURL: Publicly accessible URL of the image to set as the workspace icon.

#### `type SetWorkspaceNameParams` (struct)

```go
type SetWorkspaceNameParams struct {
	// Name: The new name of the workspace.
	Name string `json:"name"`
	// TeamID: ID for the workspace to set the name for.
	TeamID string `json:"team_id"`
}
```

SetWorkspaceNameParams holds input parameters for [Client.SetWorkspaceName] (SLACK_SET_WORKSPACE_NAME).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: The new name of the workspace.
- `TeamID` (`string`) — tag ``json:"team_id"``: TeamID: ID for the workspace to set the name for.

#### `type SetWorkspaceOwnerParams` (struct)

```go
type SetWorkspaceOwnerParams struct {
	// TeamID: The ID of the workspace or organization (e.g., T1234567890).
	TeamID string `json:"team_id"`
	// UserID: The ID of the user to promote to workspace owner (e.g., U1234567890).
	UserID string `json:"user_id"`
}
```

SetWorkspaceOwnerParams holds input parameters for [Client.SetWorkspaceOwner] (SLACK_SET_WORKSPACE_OWNER).

**Campos:**

- `TeamID` (`string`) — tag ``json:"team_id"``: TeamID: The ID of the workspace or organization (e.g., T1234567890).
- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The ID of the user to promote to workspace owner (e.g., U1234567890).

#### `type ShareRemoteFileParams` (struct)

```go
type ShareRemoteFileParams struct {
	// File: The unique ID of the remote file registered with Slack.
	File string `json:"file,omitzero"`
	// Channels: A comma-separated list of channel IDs where the remote file will be shared.
	Channels string `json:"channels"`
	// ExternalID: The globally unique identifier (GUID) for the remote file, as provided by the app that registered it with Slack.
	ExternalID string `json:"external_id,omitzero"`
}
```

ShareRemoteFileParams holds input parameters for [Client.ShareRemoteFile] (SLACK_SHARE_REMOTE_FILE).

**Campos:**

- `File` (`string`) — tag ``json:"file,omitzero"``: File: The unique ID of the remote file registered with Slack.
- `Channels` (`string`) — tag ``json:"channels"``: Channels: A comma-separated list of channel IDs where the remote file will be shared.
- `ExternalID` (`string`) — tag ``json:"external_id,omitzero"``: ExternalID: The globally unique identifier (GUID) for the remote file, as provided by the app that registered it with Slack.

#### `type StartCallParams` (struct)

```go
type StartCallParams struct {
	// Title: The name or title for the call.
	Title string `json:"title,omitzero"`
	// Users: A JSON string representing an array of user objects to be registered as participants in the call.
	Users string `json:"users,omitzero"`
	// JoinURL: The URL required for a client to join the call (e.g., a web join link).
	JoinURL string `json:"join_url"`
	// CreatedBy: Slack user ID of the creator; optional (defaults to authenticated user) if using a user token, otherwise required.
	CreatedBy string `json:"created_by,omitzero"`
	// DateStart: The start time of the call, specified as a UTC UNIX timestamp in seconds.
	DateStart *int64 `json:"date_start,omitzero"`
	// ExternalUniqueID: A unique identifier for the call, supplied by the third-party call provider.
	ExternalUniqueID string `json:"external_unique_id"`
	// ExternalDisplayID: An optional, human-readable identifier for the call, supplied by the third-party call provider.
	ExternalDisplayID string `json:"external_display_id,omitzero"`
	// DesktopAppJoinURL: An optional URL that, when provided, allows Slack clients to attempt to directly launch the third-party call application.
	DesktopAppJoinURL string `json:"desktop_app_join_url,omitzero"`
}
```

StartCallParams holds input parameters for [Client.StartCall] (SLACK_START_CALL).

**Campos:**

- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: The name or title for the call.
- `Users` (`string`) — tag ``json:"users,omitzero"``: Users: A JSON string representing an array of user objects to be registered as participants in the call.
- `JoinURL` (`string`) — tag ``json:"join_url"``: JoinURL: The URL required for a client to join the call (e.g., a web join link).
- `CreatedBy` (`string`) — tag ``json:"created_by,omitzero"``: CreatedBy: Slack user ID of the creator; optional (defaults to authenticated user) if using a user token, otherwise required.
- `DateStart` (`*int64`) — tag ``json:"date_start,omitzero"``: DateStart: The start time of the call, specified as a UTC UNIX timestamp in seconds.
- `ExternalUniqueID` (`string`) — tag ``json:"external_unique_id"``: ExternalUniqueID: A unique identifier for the call, supplied by the third-party call provider.
- `ExternalDisplayID` (`string`) — tag ``json:"external_display_id,omitzero"``: ExternalDisplayID: An optional, human-readable identifier for the call, supplied by the third-party call provider.
- `DesktopAppJoinURL` (`string`) — tag ``json:"desktop_app_join_url,omitzero"``: DesktopAppJoinURL: An optional URL that, when provided, allows Slack clients to attempt to directly launch the third-party call application.

#### `type TestAuthParams` (struct)

```go
type TestAuthParams struct {
}
```

TestAuthParams holds input parameters for [Client.TestAuth] (SLACK_TEST_AUTH).

#### `type ThreadMessage` (struct)

```go
type ThreadMessage struct {
	// TS is the message timestamp.
	TS string
	// ThreadTS is the parent thread timestamp when reported by Slack.
	ThreadTS string
	// User is the author Slack user ID.
	User string
	// BotID is the bot ID when posted by a bot/app.
	BotID string
	// Text is the message text.
	Text string
	// Subtype is the optional Slack message subtype.
	Subtype string
	// ReplyCount is the expected number of replies on the parent message,
	// or nil when not reported.
	ReplyCount *int64
	// LatestReply is the timestamp of the latest reply on the parent message.
	LatestReply string
	// Raw preserves the original JSON object for this message.
	Raw json.RawMessage
}
```

ThreadMessage represents one message in a Slack thread.

**Campos:**

- `TS` (`string`): TS is the message timestamp.
- `ThreadTS` (`string`): ThreadTS is the parent thread timestamp when reported by Slack.
- `User` (`string`): User is the author Slack user ID.
- `BotID` (`string`): BotID is the bot ID when posted by a bot/app.
- `Text` (`string`): Text is the message text.
- `Subtype` (`string`): Subtype is the optional Slack message subtype.
- `ReplyCount` (`*int64`): ReplyCount is the expected number of replies on the parent message,
- `LatestReply` (`string`): LatestReply is the timestamp of the latest reply on the parent message.
- `Raw` (`json.RawMessage`): Raw preserves the original JSON object for this message.

**Métodos:**

```go
func (m ThreadMessage) GoString() string
```

- **Retornos:** `string`

GoString formats m safely for %#v without exposing message text.

```go
func (m ThreadMessage) String() string
```

- **Retornos:** `string`

String formats m without exposing message text or raw personal data.

#### `type ThreadResult` (struct)

```go
type ThreadResult struct {
	// Channel is the Slack channel ID.
	Channel string
	// ThreadTS is the parent message timestamp.
	ThreadTS string
	// Parent points to the root message of the thread when present.
	Parent *ThreadMessage
	// Messages holds every read message sorted chronologically by TS.
	Messages []ThreadMessage
	// ExpectedReplyCount is the parent message's reply_count when reported.
	ExpectedReplyCount *int64
	// PagesRead is the number of API pages fetched.
	PagesRead int
	// NextCursor holds the cursor to continue reading when stopped by MaxPages;
	// omitted when cut mid-page by MaxMessages so callers never skip items.
	NextCursor string
	// Truncated is true when more messages remained after MaxPages or MaxMessages.
	Truncated bool
	// LogIDs records every Composio log identifier from the paginated calls.
	LogIDs []string
	// Raw holds the raw JSON payload of the last page fetched.
	Raw json.RawMessage
	// Raws holds the raw JSON payload of every page fetched.
	Raws []json.RawMessage
}
```

ThreadResult holds all messages read by [Client.ReadThread] in chronological
order.

**Campos:**

- `Channel` (`string`): Channel is the Slack channel ID.
- `ThreadTS` (`string`): ThreadTS is the parent message timestamp.
- `Parent` (`*ThreadMessage`): Parent points to the root message of the thread when present.
- `Messages` (`[]ThreadMessage`): Messages holds every read message sorted chronologically by TS.
- `ExpectedReplyCount` (`*int64`): ExpectedReplyCount is the parent message's reply_count when reported.
- `PagesRead` (`int`): PagesRead is the number of API pages fetched.
- `NextCursor` (`string`): NextCursor holds the cursor to continue reading when stopped by MaxPages;
- `Truncated` (`bool`): Truncated is true when more messages remained after MaxPages or MaxMessages.
- `LogIDs` (`[]string`): LogIDs records every Composio log identifier from the paginated calls.
- `Raw` (`json.RawMessage`): Raw holds the raw JSON payload of the last page fetched.
- `Raws` (`[]json.RawMessage`): Raws holds the raw JSON payload of every page fetched.

**Métodos:**

```go
func (r ThreadResult) GoString() string
```

- **Retornos:** `string`

GoString formats r safely for %#v without exposing message text.

```go
func (r ThreadResult) String() string
```

- **Retornos:** `string`

String formats r without exposing message text or raw payloads.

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

ToolResult holds the structured output returned by a Composio Slack
tool execution.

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

Decode unmarshals r.Data (handling both JSON objects and JSON-encoded
strings) into dst.

#### `type UnarchiveChannelParams` (struct)

```go
type UnarchiveChannelParams struct {
	// Channel: ID of conversation to unarchive.
	Channel string `json:"channel"`
}
```

UnarchiveChannelParams holds input parameters for [Client.UnarchiveChannel] (SLACK_UNARCHIVE_CHANNEL).

**Campos:**

- `Channel` (`string`) — tag ``json:"channel"``: Channel: ID of conversation to unarchive.

#### `type UnpinItemParams` (struct)

```go
type UnpinItemParams struct {
	// Channel: The ID of the channel where the message is pinned (e.g., a public channel, private channel, or direct message).
	Channel string `json:"channel"`
	// Timestamp: Timestamp of the message to unpin.
	Timestamp string `json:"timestamp"`
}
```

UnpinItemParams holds input parameters for [Client.UnpinItem] (SLACK_UNPIN_ITEM).

**Campos:**

- `Channel` (`string`) — tag ``json:"channel"``: Channel: The ID of the channel where the message is pinned (e.g., a public channel, private channel, or direct message).
- `Timestamp` (`string`) — tag ``json:"timestamp"``: Timestamp: Timestamp of the message to unpin.

#### `type UpdateCallInfoParams` (struct)

```go
type UpdateCallInfoParams struct {
	// ID: Unique identifier of the call to update, obtained when a call is created (e.g., via `calls.add` Slack API method).
	ID string `json:"id"`
	// Title: New title for the call.
	Title string `json:"title,omitzero"`
	// JoinURL: New URL for clients to join the call.
	JoinURL string `json:"join_url,omitzero"`
	// DesktopAppJoinURL: URL to directly launch the third-party call application from Slack clients.
	DesktopAppJoinURL string `json:"desktop_app_join_url,omitzero"`
}
```

UpdateCallInfoParams holds input parameters for [Client.UpdateCallInfo] (SLACK_UPDATE_CALL_INFO).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: Unique identifier of the call to update, obtained when a call is created (e.g., via `calls.add` Slack API method).
- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: New title for the call.
- `JoinURL` (`string`) — tag ``json:"join_url,omitzero"``: JoinURL: New URL for clients to join the call.
- `DesktopAppJoinURL` (`string`) — tag ``json:"desktop_app_join_url,omitzero"``: DesktopAppJoinURL: URL to directly launch the third-party call application from Slack clients.

#### `type UpdateMessageParams` (struct)

```go
type UpdateMessageParams struct {
	// Ts: Timestamp of the message to update (string, Unix time with microseconds, e.g., `'1234567890.123456'`).
	Ts string `json:"ts"`
	// Blocks: Use this instead of `markdown_text` only when updating to Slack Block Kit capabilities that Markdown cannot express: buttons,...
	Blocks []json.RawMessage `json:"blocks,omitzero"`
	// AsUser: Pass `true` to update the message as the authenticated user; applicable to bot users as well.
	AsUser *bool `json:"as_user,omitzero"`
	// Channel: ID or name of the channel, private group, or IM channel containing the message to update.
	Channel string `json:"channel"`
	// FileIDs: Array of file IDs to attach to the updated message.
	FileIDs []string `json:"file_ids,omitzero"`
	// Metadata: JSON object containing `event_type` (string) and `event_payload` (dict) fields for adding custom metadata to the message.
	Metadata json.RawMessage `json:"metadata,omitzero"`
	// FallbackText: Optional only when using `blocks`.
	FallbackText string `json:"fallback_text,omitzero"`
	// MarkdownText: Use this for normal LLM-written updated message content.
	MarkdownText string `json:"markdown_text,omitzero"`
	// ReplyBroadcast: If `true` and the message is a thread reply, broadcast the updated message to the channel.
	ReplyBroadcast *bool `json:"reply_broadcast,omitzero"`
}
```

UpdateMessageParams holds input parameters for [Client.UpdateMessage] (SLACK_UPDATES_A_SLACK_MESSAGE).

**Campos:**

- `Ts` (`string`) — tag ``json:"ts"``: Ts: Timestamp of the message to update (string, Unix time with microseconds, e.g., `'1234567890.123456'`).
- `Blocks` (`[]json.RawMessage`) — tag ``json:"blocks,omitzero"``: Blocks: Use this instead of `markdown_text` only when updating to Slack Block Kit capabilities that Markdown cannot express: buttons,...
- `AsUser` (`*bool`) — tag ``json:"as_user,omitzero"``: AsUser: Pass `true` to update the message as the authenticated user; applicable to bot users as well.
- `Channel` (`string`) — tag ``json:"channel"``: Channel: ID or name of the channel, private group, or IM channel containing the message to update.
- `FileIDs` (`[]string`) — tag ``json:"file_ids,omitzero"``: FileIDs: Array of file IDs to attach to the updated message.
- `Metadata` (`json.RawMessage`) — tag ``json:"metadata,omitzero"``: Metadata: JSON object containing `event_type` (string) and `event_payload` (dict) fields for adding custom metadata to the message.
- `FallbackText` (`string`) — tag ``json:"fallback_text,omitzero"``: FallbackText: Optional only when using `blocks`.
- `MarkdownText` (`string`) — tag ``json:"markdown_text,omitzero"``: MarkdownText: Use this for normal LLM-written updated message content.
- `ReplyBroadcast` (`*bool`) — tag ``json:"reply_broadcast,omitzero"``: ReplyBroadcast: If `true` and the message is a thread reply, broadcast the updated message to the channel.

#### `type UpdateRemoteFileParams` (struct)

```go
type UpdateRemoteFileParams struct {
	// File: Slack's unique identifier for the remote file (e.g., `F12345678`).
	File string `json:"file,omitzero"`
	// Title: New title for the remote file.
	Title string `json:"title,omitzero"`
	// Token: Authentication token for authorizing the API request to Slack.
	Token string `json:"token,omitzero"`
	// Filetype: New filetype for the remote file.
	Filetype string `json:"filetype,omitzero"`
	// ExternalID: Creator-defined Globally Unique Identifier (GUID) for the remote file.
	ExternalID string `json:"external_id,omitzero"`
	// ExternalURL: New publicly accessible URL for the remote file.
	ExternalURL string `json:"external_url,omitzero"`
	// PreviewImage: A string that references the new preview image for the document.
	PreviewImage string `json:"preview_image,omitzero"`
	// IndexableFileContents: Plain text content extracted from the remote file, used by Slack to improve searchability.
	IndexableFileContents string `json:"indexable_file_contents,omitzero"`
}
```

UpdateRemoteFileParams holds input parameters for [Client.UpdateRemoteFile] (SLACK_UPDATE_REMOTE_FILE).

**Campos:**

- `File` (`string`) — tag ``json:"file,omitzero"``: File: Slack's unique identifier for the remote file (e.g., `F12345678`).
- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: New title for the remote file.
- `Token` (`string`) — tag ``json:"token,omitzero"``: Token: Authentication token for authorizing the API request to Slack.
- `Filetype` (`string`) — tag ``json:"filetype,omitzero"``: Filetype: New filetype for the remote file.
- `ExternalID` (`string`) — tag ``json:"external_id,omitzero"``: ExternalID: Creator-defined Globally Unique Identifier (GUID) for the remote file.
- `ExternalURL` (`string`) — tag ``json:"external_url,omitzero"``: ExternalURL: New publicly accessible URL for the remote file.
- `PreviewImage` (`string`) — tag ``json:"preview_image,omitzero"``: PreviewImage: A string that references the new preview image for the document.
- `IndexableFileContents` (`string`) — tag ``json:"indexable_file_contents,omitzero"``: IndexableFileContents: Plain text content extracted from the remote file, used by Slack to improve searchability.

#### `type UpdateSlackListItemParams` (struct)

```go
type UpdateSlackListItemParams struct {
	// Cells: The cells to write.
	Cells []json.RawMessage `json:"cells"`
	// ListID: ID of the Slack List that contains the row(s) to update, e.g.
	ListID string `json:"list_id"`
}
```

UpdateSlackListItemParams holds input parameters for [Client.UpdateSlackListItem] (SLACK_UPDATE_SLACK_LIST_ITEM).

**Campos:**

- `Cells` (`[]json.RawMessage`) — tag ``json:"cells"``: Cells: The cells to write.
- `ListID` (`string`) — tag ``json:"list_id"``: ListID: ID of the Slack List that contains the row(s) to update, e.g.

#### `type UpdateSlackListParams` (struct)

```go
type UpdateSlackListParams struct {
	// ID: ID of the Slack List to update, e.g.
	ID string `json:"id"`
	// Name: New name (title) for the List.
	Name string `json:"name,omitzero"`
	// TodoMode: Whether the List is in to-do mode (rows behave like checkable tasks).
	TodoMode *bool `json:"todo_mode,omitzero"`
	// DescriptionBlocks: New description for the List.
	DescriptionBlocks json.RawMessage `json:"description_blocks,omitzero"`
}
```

UpdateSlackListParams holds input parameters for [Client.UpdateSlackList] (SLACK_UPDATE_SLACK_LIST).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: ID of the Slack List to update, e.g.
- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: New name (title) for the List.
- `TodoMode` (`*bool`) — tag ``json:"todo_mode,omitzero"``: TodoMode: Whether the List is in to-do mode (rows behave like checkable tasks).
- `DescriptionBlocks` (`json.RawMessage`) — tag ``json:"description_blocks,omitzero"``: DescriptionBlocks: New description for the List.

#### `type UpdateUserGroupMembersParams` (struct)

```go
type UpdateUserGroupMembersParams struct {
	// Users: Comma-separated string of encoded user IDs for the new, complete member list, replacing all existing members.
	Users string `json:"users"`
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
	// Usergroup: The encoded ID of the User Group whose members are to be updated.
	Usergroup string `json:"usergroup"`
	// IncludeCount: If true, the response `usergroup` object includes `user_count` and potentially `channel_count` fields, reflecting counts after the update.
	IncludeCount *bool `json:"include_count,omitzero"`
}
```

UpdateUserGroupMembersParams holds input parameters for [Client.UpdateUserGroupMembers] (SLACK_UPDATE_USER_GROUP_MEMBERS).

**Campos:**

- `Users` (`string`) — tag ``json:"users"``: Users: Comma-separated string of encoded user IDs for the new, complete member list, replacing all existing members.
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID of the Slack workspace (team) to operate on, e.g.
- `Usergroup` (`string`) — tag ``json:"usergroup"``: Usergroup: The encoded ID of the User Group whose members are to be updated.
- `IncludeCount` (`*bool`) — tag ``json:"include_count,omitzero"``: IncludeCount: If true, the response `usergroup` object includes `user_count` and potentially `channel_count` fields, reflecting counts after the update.

#### `type UpdateUserGroupParams` (struct)

```go
type UpdateUserGroupParams struct {
	// Name: New name for the User Group.
	Name string `json:"name,omitzero"`
	// Handle: New mention handle.
	Handle string `json:"handle,omitzero"`
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
	// Channels: Comma-separated encoded channel IDs to set as default channels.
	Channels string `json:"channels,omitzero"`
	// Usergroup: Encoded ID of the existing User Group to update.
	Usergroup string `json:"usergroup"`
	// Description: New short description for the User Group.
	Description string `json:"description,omitzero"`
	// IncludeCount: If true, include the number of users in the User Group in the response.
	IncludeCount *bool `json:"include_count,omitzero"`
	// EnableSection: Configure this user group to show as a sidebar section for all group members.
	EnableSection *bool `json:"enable_section,omitzero"`
	// AdditionalChannels: Comma-separated encoded channel IDs for which the User Group can custom add usergroup members to.
	AdditionalChannels string `json:"additional_channels,omitzero"`
}
```

UpdateUserGroupParams holds input parameters for [Client.UpdateUserGroup] (SLACK_UPDATE_USER_GROUP).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: New name for the User Group.
- `Handle` (`string`) — tag ``json:"handle,omitzero"``: Handle: New mention handle.
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: ID of the Slack workspace (team) to operate on, e.g.
- `Channels` (`string`) — tag ``json:"channels,omitzero"``: Channels: Comma-separated encoded channel IDs to set as default channels.
- `Usergroup` (`string`) — tag ``json:"usergroup"``: Usergroup: Encoded ID of the existing User Group to update.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: New short description for the User Group.
- `IncludeCount` (`*bool`) — tag ``json:"include_count,omitzero"``: IncludeCount: If true, include the number of users in the User Group in the response.
- `EnableSection` (`*bool`) — tag ``json:"enable_section,omitzero"``: EnableSection: Configure this user group to show as a sidebar section for all group members.
- `AdditionalChannels` (`string`) — tag ``json:"additional_channels,omitzero"``: AdditionalChannels: Comma-separated encoded channel IDs for which the User Group can custom add usergroup members to.

#### `type UploadFileParams` (struct)

```go
type UploadFileParams struct {
	// File: File(s) to upload.
	File json.RawMessage `json:"file,omitzero"`
	// Title: Title of the file, displayed in Slack.
	Title string `json:"title,omitzero"`
	// Token: Authentication token; requires 'files:write' scope.
	Token string `json:"token,omitzero"`
	// Blocks: Slack Block Kit blocks for the message that shares the file.
	Blocks []json.RawMessage `json:"blocks,omitzero"`
	// Content: Text content of the file; use for text-based files.
	Content string `json:"content,omitzero"`
	// Channels: Channel ID where the file will be shared; if omitted, file is private to the uploader.
	Channels string `json:"channels,omitzero"`
	// Filename: Filename to be displayed in Slack.
	Filename string `json:"filename,omitzero"`
	// Filetype: Deprecated: File type detection is now automatic.
	Filetype string `json:"filetype,omitzero"`
	// ThreadTs: Timestamp of a parent message to upload this file as a reply; use the original message's 'ts' value (e.g., '1234567890.123456').
	ThreadTs string `json:"thread_ts,omitzero"`
	// InitialComment: Optional message to introduce the file in specified 'channels'.
	InitialComment string `json:"initial_comment,omitzero"`
}
```

UploadFileParams holds input parameters for [Client.UploadFile] (SLACK_UPLOAD_OR_CREATE_A_FILE_IN_SLACK).

**Campos:**

- `File` (`json.RawMessage`) — tag ``json:"file,omitzero"``: File: File(s) to upload.
- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: Title of the file, displayed in Slack.
- `Token` (`string`) — tag ``json:"token,omitzero"``: Token: Authentication token; requires 'files:write' scope.
- `Blocks` (`[]json.RawMessage`) — tag ``json:"blocks,omitzero"``: Blocks: Slack Block Kit blocks for the message that shares the file.
- `Content` (`string`) — tag ``json:"content,omitzero"``: Content: Text content of the file; use for text-based files.
- `Channels` (`string`) — tag ``json:"channels,omitzero"``: Channels: Channel ID where the file will be shared; if omitted, file is private to the uploader.
- `Filename` (`string`) — tag ``json:"filename,omitzero"``: Filename: Filename to be displayed in Slack.
- `Filetype` (`string`) — tag ``json:"filetype,omitzero"``: Filetype: Deprecated: File type detection is now automatic.
- `ThreadTs` (`string`) — tag ``json:"thread_ts,omitzero"``: ThreadTs: Timestamp of a parent message to upload this file as a reply; use the original message's 'ts' value (e.g., '1234567890.123456').
- `InitialComment` (`string`) — tag ``json:"initial_comment,omitzero"``: InitialComment: Optional message to introduce the file in specified 'channels'.

#### `type UploadStreamRequest` (struct)

```go
type UploadStreamRequest struct {
	// Filename is the file name displayed in Slack (required).
	Filename string
	// Body supplies the file bytes to upload in a stream (required).
	Body io.Reader
	// ContentLength is the optional byte length of Body. When positive and the
	// actual stream size differs, UploadStream fails before calling Slack.
	ContentLength int64
	// Title is the optional display title of the file in Slack.
	Title string
	// SnippetType is the optional Slack syntax type for a text snippet.
	SnippetType string
	// AltText is an optional screen-reader image description (at most 1000 runes).
	AltText string
	// Channels lists up to 100 destination channel or user IDs. When empty, the
	// uploaded file remains private to the authenticated user.
	Channels []string
	// ThreadTS optionally shares the uploaded file as a reply in a thread;
	// requires at least one entry in Channels.
	ThreadTS string
	// InitialComment is an optional message introducing the shared file,
	// preserved verbatim without TrimSpace.
	InitialComment string
	// AllowBroadcastMentions must be true when InitialComment contains
	// <!channel>, <!here>, <!everyone>, or <!subteam^ID>.
	AllowBroadcastMentions bool
}
```

UploadStreamRequest configures [Client.UploadStream].

**Campos:**

- `Filename` (`string`): Filename is the file name displayed in Slack (required).
- `Body` (`io.Reader`): Body supplies the file bytes to upload in a stream (required).
- `ContentLength` (`int64`): ContentLength is the optional byte length of Body. When positive and the
- `Title` (`string`): Title is the optional display title of the file in Slack.
- `SnippetType` (`string`): SnippetType is the optional Slack syntax type for a text snippet.
- `AltText` (`string`): AltText is an optional screen-reader image description (at most 1000 runes).
- `Channels` (`[]string`): Channels lists up to 100 destination channel or user IDs. When empty, the
- `ThreadTS` (`string`): ThreadTS optionally shares the uploaded file as a reply in a thread;
- `InitialComment` (`string`): InitialComment is an optional message introducing the shared file,
- `AllowBroadcastMentions` (`bool`): AllowBroadcastMentions must be true when InitialComment contains

#### `type UploadStreamResult` (struct)

```go
type UploadStreamResult struct {
	// FileID is the Slack file ID assigned to the upload.
	FileID string
	// Title is the display title of the uploaded file.
	Title string
	// Channels lists the destination channels requested for sharing.
	Channels []string
	// LogIDs records the Composio log identifier of every tool call executed.
	LogIDs []string
	// Raw preserves the raw JSON payload of the last tool call.
	Raw json.RawMessage
	// Raws preserves the raw JSON payload of every tool call executed.
	Raws []json.RawMessage
}
```

UploadStreamResult reports the uploaded file metadata from
[Client.UploadStream]. Temporary upload URLs are never stored or formatted.

**Campos:**

- `FileID` (`string`): FileID is the Slack file ID assigned to the upload.
- `Title` (`string`): Title is the display title of the uploaded file.
- `Channels` (`[]string`): Channels lists the destination channels requested for sharing.
- `LogIDs` (`[]string`): LogIDs records the Composio log identifier of every tool call executed.
- `Raw` (`json.RawMessage`): Raw preserves the raw JSON payload of the last tool call.
- `Raws` (`[]json.RawMessage`): Raws preserves the raw JSON payload of every tool call executed.

**Métodos:**

```go
func (r UploadStreamResult) GoString() string
```

- **Retornos:** `string`

GoString formats r safely for %#v without exposing raw payloads.

```go
func (r UploadStreamResult) String() string
```

- **Retornos:** `string`

String formats r without exposing raw payloads or temporary upload URLs.

#### `type WhoAmIParams` (struct)

```go
type WhoAmIParams struct {
}
```

WhoAmIParams holds input parameters for [Client.WhoAmI] (SLACK_WHO_AM_I).

#### `type WriteMessageRequest` (struct)

```go
type WriteMessageRequest struct {
	// Channel is the destination channel ID or name (mutually exclusive with UserIDs).
	Channel string
	// UserIDs opens or resumes a DM (1 user) or MPIM (2-8 users) via SLACK_OPEN_DM
	// before posting (mutually exclusive with Channel).
	UserIDs []string
	// Markdown is the message content sent via Slack's native markdown_text
	// argument, preserved verbatim without TrimSpace (required).
	Markdown string
	// UnfurlLinks controls URL preview unfurling when non-nil.
	UnfurlLinks *bool
	// UnfurlMedia controls media preview unfurling when non-nil. Slack defaults
	// this to true, so pass a pointer to false to disable previews explicitly.
	UnfurlMedia *bool
	// AllowBroadcastMentions must be true to send <!channel>, <!here>,
	// <!everyone>, or <!subteam^ID> mentions.
	AllowBroadcastMentions bool
}
```

WriteMessageRequest configures [Client.WriteMessage].

**Campos:**

- `Channel` (`string`): Channel is the destination channel ID or name (mutually exclusive with UserIDs).
- `UserIDs` (`[]string`): UserIDs opens or resumes a DM (1 user) or MPIM (2-8 users) via SLACK_OPEN_DM
- `Markdown` (`string`): Markdown is the message content sent via Slack's native markdown_text
- `UnfurlLinks` (`*bool`): UnfurlLinks controls URL preview unfurling when non-nil.
- `UnfurlMedia` (`*bool`): UnfurlMedia controls media preview unfurling when non-nil. Slack defaults
- `AllowBroadcastMentions` (`bool`): AllowBroadcastMentions must be true to send <!channel>, <!here>,

#### `type WriteMessageResult` (struct)

```go
type WriteMessageResult struct {
	// Channel is the destination channel ID (including the channel opened via
	// UserIDs even when the subsequent send fails).
	Channel string
	// TS is the posted message timestamp.
	TS string
	// ThreadTS is the parent thread timestamp when replying in a thread.
	ThreadTS string
	// LogID is the Composio execution log identifier of the last tool call.
	LogID string
	// LogIDs records the Composio log identifier of every tool call executed.
	LogIDs []string
	// Raw preserves the raw JSON payload of the last tool call.
	Raw json.RawMessage
	// Raws preserves the raw JSON payload of every tool call executed.
	Raws []json.RawMessage
}
```

WriteMessageResult reports the outcome of [Client.WriteMessage] or
[Client.ReplyThread].

**Campos:**

- `Channel` (`string`): Channel is the destination channel ID (including the channel opened via
- `TS` (`string`): TS is the posted message timestamp.
- `ThreadTS` (`string`): ThreadTS is the parent thread timestamp when replying in a thread.
- `LogID` (`string`): LogID is the Composio execution log identifier of the last tool call.
- `LogIDs` (`[]string`): LogIDs records the Composio log identifier of every tool call executed.
- `Raw` (`json.RawMessage`): Raw preserves the raw JSON payload of the last tool call.
- `Raws` (`[]json.RawMessage`): Raws preserves the raw JSON payload of every tool call executed.

**Métodos:**

```go
func (r WriteMessageResult) GoString() string
```

- **Retornos:** `string`

GoString formats r safely for %#v without exposing raw payloads.

```go
func (r WriteMessageResult) String() string
```

- **Retornos:** `string`

String formats r without exposing raw payloads or message content.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/slack/examples/schedule-reminder"
```

Command schedule-reminder schedules a reminder message in a Slack channel
using Client.SchedulePost.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/slack/examples/search-decisions"
```

Command search-decisions searches Slack messages by keyword and prints the
official Slack permalinks returned for each match.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/slack/examples/slack-list-update"
```

Command slack-list-update lists items in a Slack List and optionally creates
a new item when COMPOSIO_CONFIRM_WRITE=yes is set.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/slack/examples/thread-summary"
```

Command thread-summary reads a full Slack thread in chronological order and
optionally posts a short summary reply in the same thread.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/slack/examples/upload-file"
```

Command upload-file uploads a local file to a Slack channel using streaming
external upload (Client.UploadStream).

