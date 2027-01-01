package slack

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// Tool slug constants for the Slack toolkit.
const (
	// SlugAPITest is the Composio tool slug for Test Slack API connection.
	SlugAPITest = "SLACK_API_TEST"
	// SlugAddCallParticipants is the Composio tool slug for Add call participants.
	SlugAddCallParticipants = "SLACK_ADD_CALL_PARTICIPANTS"
	// SlugAddChannelBookmark is the Composio tool slug for Add channel bookmark.
	SlugAddChannelBookmark = "SLACK_ADD_CHANNEL_BOOKMARK"
	// SlugAddEmoji is the Composio tool slug for Add emoji.
	SlugAddEmoji = "SLACK_ADD_EMOJI"
	// SlugAddEmojiAlias is the Composio tool slug for Add an emoji alias.
	SlugAddEmojiAlias = "SLACK_ADD_EMOJI_ALIAS"
	// SlugAddEnterpriseUserToWorkspace is the Composio tool slug for Add Enterprise user to workspace.
	SlugAddEnterpriseUserToWorkspace = "SLACK_ADD_ENTERPRISE_USER_TO_WORKSPACE"
	// SlugAddReaction is the Composio tool slug for Add reaction to message.
	SlugAddReaction = "SLACK_ADD_REACTION_TO_AN_ITEM"
	// SlugAddRemoteFile is the Composio tool slug for Add a remote file.
	SlugAddRemoteFile = "SLACK_ADD_REMOTE_FILE"
	// SlugAddStar is the Composio tool slug for Add a star to an item.
	SlugAddStar = "SLACK_ADD_STAR"
	// SlugArchiveConversation is the Composio tool slug for Archive a Slack conversation.
	SlugArchiveConversation = "SLACK_ARCHIVE_CONVERSATION"
	// SlugCloseDM is the Composio tool slug for Close conversation channel.
	SlugCloseDM = "SLACK_CLOSE_DM"
	// SlugCompleteExternalFileUpload is the Composio tool slug for Complete external file upload.
	SlugCompleteExternalFileUpload = "SLACK_COMPLETE_EXTERNAL_FILE_UPLOAD"
	// SlugConvertChannelToPrivate is the Composio tool slug for Convert public channel to private.
	SlugConvertChannelToPrivate = "SLACK_CONVERT_CHANNEL_TO_PRIVATE"
	// SlugCreateCanvas is the Composio tool slug for Create Slack Canvas.
	SlugCreateCanvas = "SLACK_CREATE_CANVAS"
	// SlugCreateChannel is the Composio tool slug for Create channel.
	SlugCreateChannel = "SLACK_CREATE_CHANNEL"
	// SlugCreateChannelCanvas is the Composio tool slug for Create Slack Channel Canvas.
	SlugCreateChannelCanvas = "SLACK_CREATE_CHANNEL_CANVAS"
	// SlugCreateEnterpriseChannel is the Composio tool slug for Create a channel-based conversation.
	SlugCreateEnterpriseChannel = "SLACK_CREATE_CHANNEL_BASED_CONVERSATION"
	// SlugCreateEnterpriseTeam is the Composio tool slug for Create Enterprise team.
	SlugCreateEnterpriseTeam = "SLACK_CREATE_ENTERPRISE_TEAM"
	// SlugCreateReminder is the Composio tool slug for Create a reminder.
	SlugCreateReminder = "SLACK_CREATE_A_REMINDER"
	// SlugCreateSlackList is the Composio tool slug for Create Slack List.
	SlugCreateSlackList = "SLACK_CREATE_SLACK_LIST"
	// SlugCreateSlackListItem is the Composio tool slug for Create Slack List item.
	SlugCreateSlackListItem = "SLACK_CREATE_SLACK_LIST_ITEM"
	// SlugCreateUserGroup is the Composio tool slug for Create a Slack user group.
	SlugCreateUserGroup = "SLACK_CREATE_USER_GROUP"
	// SlugCustomizeURLUnfurl is the Composio tool slug for Customize URL unfurl.
	SlugCustomizeURLUnfurl = "SLACK_CUSTOMIZE_URL_UNFURL"
	// SlugDeleteCanvas is the Composio tool slug for Delete Slack Canvas.
	SlugDeleteCanvas = "SLACK_DELETE_CANVAS"
	// SlugDeleteChannel is the Composio tool slug for Delete a public or private channel.
	SlugDeleteChannel = "SLACK_DELETE_CHANNEL"
	// SlugDeleteFile is the Composio tool slug for Delete a file by ID.
	SlugDeleteFile = "SLACK_DELETE_FILE"
	// SlugDeleteFileComment is the Composio tool slug for Delete file comment.
	SlugDeleteFileComment = "SLACK_DELETE_FILE_COMMENT"
	// SlugDeleteMessage is the Composio tool slug for Delete a message from a chat.
	SlugDeleteMessage = "SLACK_DELETES_A_MESSAGE_FROM_A_CHAT"
	// SlugDeleteMultipleSlackListItems is the Composio tool slug for Delete multiple Slack List items.
	SlugDeleteMultipleSlackListItems = "SLACK_DELETE_MULTIPLE_SLACK_LIST_ITEMS"
	// SlugDeleteReminder is the Composio tool slug for Delete a Slack reminder.
	SlugDeleteReminder = "SLACK_DELETE_REMINDER"
	// SlugDeleteScheduledMessage is the Composio tool slug for Delete scheduled chat message.
	SlugDeleteScheduledMessage = "SLACK_DELETE_SCHEDULED_MESSAGE"
	// SlugDeleteSlackListAccess is the Composio tool slug for Delete Slack List access.
	SlugDeleteSlackListAccess = "SLACK_DELETE_SLACK_LIST_ACCESS"
	// SlugDeleteSlackListItem is the Composio tool slug for Delete Slack List item.
	SlugDeleteSlackListItem = "SLACK_DELETE_SLACK_LIST_ITEM"
	// SlugDeleteUserProfilePhoto is the Composio tool slug for Delete user profile photo.
	SlugDeleteUserProfilePhoto = "SLACK_DELETE_USER_PROFILE_PHOTO"
	// SlugDisableUserGroup is the Composio tool slug for Disable a Slack user group.
	SlugDisableUserGroup = "SLACK_DISABLE_USER_GROUP"
	// SlugDownloadFile is the Composio tool slug for Download Slack file.
	SlugDownloadFile = "SLACK_DOWNLOAD_SLACK_FILE"
	// SlugEditCanvas is the Composio tool slug for Edit Slack Canvas.
	SlugEditCanvas = "SLACK_EDIT_CANVAS"
	// SlugEnableFilePublicSharing is the Composio tool slug for Share file public url.
	SlugEnableFilePublicSharing = "SLACK_ENABLE_PUBLIC_SHARING_OF_A_FILE"
	// SlugEnableUserGroup is the Composio tool slug for Enable a user group.
	SlugEnableUserGroup = "SLACK_ENABLE_USER_GROUP"
	// SlugEndCall is the Composio tool slug for End a call.
	SlugEndCall = "SLACK_END_CALL"
	// SlugEndDND is the Composio tool slug for End DND session.
	SlugEndDND = "SLACK_END_DND"
	// SlugEndSnooze is the Composio tool slug for End snooze.
	SlugEndSnooze = "SLACK_END_SNOOZE"
	// SlugFetchConversationHistory is the Composio tool slug for Fetch conversation history.
	SlugFetchConversationHistory = "SLACK_FETCH_CONVERSATION_HISTORY"
	// SlugFetchItemReactions is the Composio tool slug for Fetch item reactions.
	SlugFetchItemReactions = "SLACK_FETCH_ITEM_REACTIONS"
	// SlugFetchTeamInfo is the Composio tool slug for Fetch team info.
	SlugFetchTeamInfo = "SLACK_FETCH_TEAM_INFO"
	// SlugFetchThreadReplies is the Composio tool slug for Retrieve conversation replies.
	SlugFetchThreadReplies = "SLACK_FETCH_MESSAGE_THREAD_FROM_A_CONVERSATION"
	// SlugFindChannels is the Composio tool slug for Find channels.
	SlugFindChannels = "SLACK_FIND_CHANNELS"
	// SlugFindUserByEmail is the Composio tool slug for Lookup users by email.
	SlugFindUserByEmail = "SLACK_FIND_USER_BY_EMAIL_ADDRESS"
	// SlugFindUsers is the Composio tool slug for Find users.
	SlugFindUsers = "SLACK_FIND_USERS"
	// SlugGetAppPermissionScopes is the Composio tool slug for Get app permission scopes.
	SlugGetAppPermissionScopes = "SLACK_GET_APP_PERMISSION_SCOPES"
	// SlugGetAuditActionTypes is the Composio tool slug for Get Audit Action Types.
	SlugGetAuditActionTypes = "SLACK_GET_AUDIT_ACTION_TYPES"
	// SlugGetAuditSchemas is the Composio tool slug for Get Audit Schemas.
	SlugGetAuditSchemas = "SLACK_GET_AUDIT_SCHEMAS"
	// SlugGetBotUser is the Composio tool slug for Fetch bot user information.
	SlugGetBotUser = "SLACK_GET_BOT_USER"
	// SlugGetCallInfo is the Composio tool slug for Retrieve call information.
	SlugGetCallInfo = "SLACK_GET_CALL_INFO"
	// SlugGetCanvasContent is the Composio tool slug for Get Slack Canvas Content.
	SlugGetCanvasContent = "SLACK_GET_CANVAS_CONTENT"
	// SlugGetCanvasLegacy is the Composio tool slug for Get Slack Canvas (Deprecated).
	SlugGetCanvasLegacy = "SLACK_GET_CANVAS"
	// SlugGetChannelPreferences is the Composio tool slug for Get channel conversation preferences.
	SlugGetChannelPreferences = "SLACK_GET_CHANNEL_CONVERSATION_PREFERENCES"
	// SlugGetChannelWorkspaceConnections is the Composio tool slug for Get workspace connections for channel.
	SlugGetChannelWorkspaceConnections = "SLACK_GET_WORKSPACE_CONNECTIONS_FOR_CHANNEL"
	// SlugGetConversationInfo is the Composio tool slug for Retrieve conversation information.
	SlugGetConversationInfo = "SLACK_RETRIEVE_CONVERSATION_INFORMATION"
	// SlugGetFileInfo is the Composio tool slug for Retrieve detailed file information.
	SlugGetFileInfo = "SLACK_RETRIEVE_DETAILED_INFORMATION_ABOUT_A_FILE"
	// SlugGetMessagePermalink is the Composio tool slug for Retrieve message permalink.
	SlugGetMessagePermalink = "SLACK_RETRIEVE_MESSAGE_PERMALINK_URL"
	// SlugGetReminder is the Composio tool slug for Get reminder information.
	SlugGetReminder = "SLACK_GET_REMINDER"
	// SlugGetRemoteFile is the Composio tool slug for Get remote file.
	SlugGetRemoteFile = "SLACK_GET_REMOTE_FILE"
	// SlugGetSCIMConfig is the Composio tool slug for Get SCIM service provider configuration.
	SlugGetSCIMConfig = "SLACK_SCIM_GET_CONFIG"
	// SlugGetSearchCapabilities is the Composio tool slug for Check search capabilities.
	SlugGetSearchCapabilities = "SLACK_ASSISTANT_SEARCH_INFO"
	// SlugGetSlackListItem is the Composio tool slug for Get Slack List item.
	SlugGetSlackListItem = "SLACK_GET_SLACK_LIST_ITEM"
	// SlugGetTeamProfile is the Composio tool slug for Retrieve team profile details.
	SlugGetTeamProfile = "SLACK_GET_TEAM_PROFILE"
	// SlugGetUnreadMessagesFromUser is the Composio tool slug for Get unread messages from user.
	SlugGetUnreadMessagesFromUser = "SLACK_GET_UNREAD_MESSAGES_FROM_USER"
	// SlugGetUserDNDStatus is the Composio tool slug for Retrieve user DND status.
	SlugGetUserDNDStatus = "SLACK_RETRIEVE_CURRENT_USER_DND_STATUS"
	// SlugGetUserIdentity is the Composio tool slug for Retrieve a user's identity details.
	SlugGetUserIdentity = "SLACK_RETRIEVE_A_USER_S_IDENTITY_DETAILS"
	// SlugGetUserInfo is the Composio tool slug for Retrieve detailed user information.
	SlugGetUserInfo = "SLACK_RETRIEVE_DETAILED_USER_INFORMATION"
	// SlugGetUserPresence is the Composio tool slug for Retrieve user presence.
	SlugGetUserPresence = "SLACK_GET_USER_PRESENCE"
	// SlugGetUserProfile is the Composio tool slug for Retrieve user profile information.
	SlugGetUserProfile = "SLACK_RETRIEVE_USER_PROFILE_INFORMATION"
	// SlugGetUsersDNDStatus is the Composio tool slug for Get team DND status.
	SlugGetUsersDNDStatus = "SLACK_GET_USER_DND_STATUS"
	// SlugGetWorkspaceSettings is the Composio tool slug for Fetch workspace settings information.
	SlugGetWorkspaceSettings = "SLACK_GET_WORKSPACE_SETTINGS"
	// SlugInviteUserToWorkspace is the Composio tool slug for Invite user to workspace.
	SlugInviteUserToWorkspace = "SLACK_INVITE_USER_TO_WORKSPACE"
	// SlugInviteUsersToChannel is the Composio tool slug for Invite users to a Slack channel.
	SlugInviteUsersToChannel = "SLACK_INVITE_USERS_TO_A_SLACK_CHANNEL"
	// SlugInviteUsersToEnterpriseChannel is the Composio tool slug for Invite users to channel.
	SlugInviteUsersToEnterpriseChannel = "SLACK_INVITE_USER_TO_CHANNEL"
	// SlugJoinConversation is the Composio tool slug for Join conversation by channel id.
	SlugJoinConversation = "SLACK_JOIN_AN_EXISTING_CONVERSATION"
	// SlugLeaveConversation is the Composio tool slug for Leave conversation channel.
	SlugLeaveConversation = "SLACK_LEAVE_CONVERSATION"
	// SlugLeaveConversationLegacy is the Composio tool slug for Leave conversation channel.
	SlugLeaveConversationLegacy = "SLACK_LEAVE_A_CONVERSATION"
	// SlugListAdminAppRequests is the Composio tool slug for List app requests.
	SlugListAdminAppRequests = "SLACK_LIST_ADMIN_APPS_REQUESTS"
	// SlugListAdminEmojis is the Composio tool slug for List admin emoji.
	SlugListAdminEmojis = "SLACK_LIST_ADMIN_EMOJI"
	// SlugListAllChannels is the Composio tool slug for List all channels.
	SlugListAllChannels = "SLACK_LIST_ALL_CHANNELS"
	// SlugListAllUsers is the Composio tool slug for List all users.
	SlugListAllUsers = "SLACK_LIST_ALL_USERS"
	// SlugListApprovedAdminApps is the Composio tool slug for List approved apps.
	SlugListApprovedAdminApps = "SLACK_LIST_ADMIN_APPS_APPROVED"
	// SlugListApprovedInviteRequests is the Composio tool slug for List approved workspace invite requests.
	SlugListApprovedInviteRequests = "SLACK_LIST_APPROVED_WORKSPACE_INVITE_REQUESTS"
	// SlugListAuthTeams is the Composio tool slug for List authorized teams.
	SlugListAuthTeams = "SLACK_LIST_AUTH_TEAMS"
	// SlugListAvailableWorkspaces is the Composio tool slug for List available workspaces.
	SlugListAvailableWorkspaces = "SLACK_LIST_AVAILABLE_WORKSPACES"
	// SlugListCanvasesLegacy is the Composio tool slug for List Slack Canvases (Deprecated).
	SlugListCanvasesLegacy = "SLACK_LIST_CANVASES"
	// SlugListChannelBookmarks is the Composio tool slug for List channel bookmarks.
	SlugListChannelBookmarks = "SLACK_LIST_CHANNEL_BOOKMARKS"
	// SlugListChannelIDPGroups is the Composio tool slug for List IDP groups linked to channel.
	SlugListChannelIDPGroups = "SLACK_LIST_IDP_GROUPS_LINKED_TO_CHANNEL"
	// SlugListConversationMembers is the Composio tool slug for Get conversation members.
	SlugListConversationMembers = "SLACK_RETRIEVE_CONVERSATION_MEMBERS_LIST"
	// SlugListConversations is the Composio tool slug for List conversations.
	SlugListConversations = "SLACK_LIST_CONVERSATIONS"
	// SlugListCustomEmojis is the Composio tool slug for List team custom emojis.
	SlugListCustomEmojis = "SLACK_LIST_CUSTOM_EMOJIS"
	// SlugListDeniedInviteRequests is the Composio tool slug for List denied workspace invite requests.
	SlugListDeniedInviteRequests = "SLACK_LIST_DENIED_WORKSPACE_INVITE_REQUESTS"
	// SlugListEnterpriseTeams is the Composio tool slug for List Enterprise teams.
	SlugListEnterpriseTeams = "SLACK_LIST_ENTERPRISE_TEAMS"
	// SlugListFiles is the Composio tool slug for List Slack files.
	SlugListFiles = "SLACK_LIST_FILES_WITH_FILTERS_IN_SLACK"
	// SlugListPendingInviteRequests is the Composio tool slug for List pending workspace invite requests.
	SlugListPendingInviteRequests = "SLACK_LIST_PENDING_WORKSPACE_INVITE_REQUESTS"
	// SlugListPinnedItems is the Composio tool slug for List pinned items in a channel.
	SlugListPinnedItems = "SLACK_LIST_PINNED_ITEMS"
	// SlugListReminders is the Composio tool slug for List reminders.
	SlugListReminders = "SLACK_LIST_REMINDERS"
	// SlugListRemoteFiles is the Composio tool slug for List remote files.
	SlugListRemoteFiles = "SLACK_LIST_REMOTE_FILES"
	// SlugListRestrictedAdminApps is the Composio tool slug for List Restricted Apps.
	SlugListRestrictedAdminApps = "SLACK_LIST_RESTRICTED_APPS"
	// SlugListScheduledMessages is the Composio tool slug for List scheduled messages.
	SlugListScheduledMessages = "SLACK_LIST_SCHEDULED_MESSAGES"
	// SlugListSlackListItems is the Composio tool slug for List Slack List items.
	SlugListSlackListItems = "SLACK_LIST_SLACK_LIST_ITEMS"
	// SlugListStarredItems is the Composio tool slug for List starred items.
	SlugListStarredItems = "SLACK_LIST_STARRED_ITEMS"
	// SlugListUnreadChannelMessages is the Composio tool slug for List unread channel messages.
	SlugListUnreadChannelMessages = "SLACK_LIST_UNREAD_CHANNEL_MESSAGES"
	// SlugListUserGroupMembers is the Composio tool slug for List all users in a user group.
	SlugListUserGroupMembers = "SLACK_LIST_USER_GROUP_MEMBERS"
	// SlugListUserGroups is the Composio tool slug for List user groups.
	SlugListUserGroups = "SLACK_LIST_USER_GROUPS"
	// SlugListUserReactions is the Composio tool slug for List user reactions.
	SlugListUserReactions = "SLACK_LIST_USER_REACTIONS"
	// SlugListWorkspaceAdmins is the Composio tool slug for List workspace admins.
	SlugListWorkspaceAdmins = "SLACK_LIST_WORKSPACE_ADMINS"
	// SlugListWorkspaceOwners is the Composio tool slug for List workspace owners.
	SlugListWorkspaceOwners = "SLACK_LIST_WORKSPACE_OWNERS"
	// SlugListWorkspaceUsers is the Composio tool slug for List admin users.
	SlugListWorkspaceUsers = "SLACK_LIST_WORKSPACE_USERS"
	// SlugLookupCanvasSections is the Composio tool slug for Lookup Canvas Sections.
	SlugLookupCanvasSections = "SLACK_LOOKUP_CANVAS_SECTIONS"
	// SlugOpenDM is the Composio tool slug for Open DM.
	SlugOpenDM = "SLACK_OPEN_DM"
	// SlugPinItem is the Composio tool slug for Pin an item to a channel.
	SlugPinItem = "SLACK_PIN_ITEM"
	// SlugRTMConnect is the Composio tool slug for Start RTM session.
	SlugRTMConnect = "SLACK_RTM_CONNECT"
	// SlugRTMStartLegacy is the Composio tool slug for Start RTM session.
	SlugRTMStartLegacy = "SLACK_RTM_START"
	// SlugReadAuditLogs is the Composio tool slug for Read Audit Logs.
	SlugReadAuditLogs = "SLACK_READ_AUDIT_LOGS"
	// SlugRemoveCallParticipants is the Composio tool slug for Remove call participants.
	SlugRemoveCallParticipants = "SLACK_REMOVE_CALL_PARTICIPANTS"
	// SlugRemoveEmoji is the Composio tool slug for Remove emoji.
	SlugRemoveEmoji = "SLACK_REMOVE_EMOJI"
	// SlugRemoveReaction is the Composio tool slug for Remove reaction from item.
	SlugRemoveReaction = "SLACK_REMOVE_REACTION_FROM_ITEM"
	// SlugRemoveRemoteFile is the Composio tool slug for Remove remote file.
	SlugRemoveRemoteFile = "SLACK_REMOVE_REMOTE_FILE"
	// SlugRemoveStar is the Composio tool slug for Remove a star from an item.
	SlugRemoveStar = "SLACK_REMOVE_STAR"
	// SlugRemoveUserFromConversation is the Composio tool slug for Remove user from conversation.
	SlugRemoveUserFromConversation = "SLACK_REMOVE_USER_FROM_CONVERSATION"
	// SlugRemoveUserFromWorkspace is the Composio tool slug for Remove user from workspace.
	SlugRemoveUserFromWorkspace = "SLACK_REMOVE_USER_FROM_WORKSPACE"
	// SlugRenameConversation is the Composio tool slug for Rename a conversation.
	SlugRenameConversation = "SLACK_RENAME_CONVERSATION"
	// SlugRenameEmoji is the Composio tool slug for Rename an emoji.
	SlugRenameEmoji = "SLACK_RENAME_EMOJI"
	// SlugReserveFileUpload is the Composio tool slug for Reserve Slack file upload.
	SlugReserveFileUpload = "SLACK_RESERVE_FILE_UPLOAD"
	// SlugResetUserSessions is the Composio tool slug for Reset user sessions.
	SlugResetUserSessions = "SLACK_RESET_USER_SESSIONS"
	// SlugRestrictAppInstallation is the Composio tool slug for Restrict app installation.
	SlugRestrictAppInstallation = "SLACK_RESTRICT_APP_INSTALLATION"
	// SlugRevokeFilePublicSharing is the Composio tool slug for Revoke a file's public url.
	SlugRevokeFilePublicSharing = "SLACK_REVOKE_FILE_PUBLIC_SHARING"
	// SlugScheduleMessage is the Composio tool slug for Schedule message.
	SlugScheduleMessage = "SLACK_SCHEDULE_MESSAGE"
	// SlugSearchAll is the Composio tool slug for Search all content.
	SlugSearchAll = "SLACK_SEARCH_ALL"
	// SlugSearchContext is the Composio tool slug for Real-time search.
	SlugSearchContext = "SLACK_ASSISTANT_SEARCH_CONTEXT"
	// SlugSearchEnterpriseChannels is the Composio tool slug for Search for channels in Enterprise organization.
	SlugSearchEnterpriseChannels = "SLACK_ADMIN_CONVERSATIONS_SEARCH"
	// SlugSearchFiles is the Composio tool slug for Search Slack files.
	SlugSearchFiles = "SLACK_SEARCH_FILES"
	// SlugSearchMessages is the Composio tool slug for Search messages.
	SlugSearchMessages = "SLACK_SEARCH_MESSAGES"
	// SlugSendEphemeralMessage is the Composio tool slug for Send ephemeral message.
	SlugSendEphemeralMessage = "SLACK_SEND_EPHEMERAL_MESSAGE"
	// SlugSendMeMessage is the Composio tool slug for Share a me message in a channel.
	SlugSendMeMessage = "SLACK_SEND_ME_MESSAGE"
	// SlugSendMessage is the Composio tool slug for Send message.
	SlugSendMessage = "SLACK_SEND_MESSAGE"
	// SlugSendMessageLegacy is the Composio tool slug for Send message.
	SlugSendMessageLegacy = "SLACK_CHAT_POST_MESSAGE"
	// SlugSetAdminUser is the Composio tool slug for Set admin user.
	SlugSetAdminUser = "SLACK_SET_ADMIN_USER"
	// SlugSetCanvasAccess is the Composio tool slug for Set canvas access.
	SlugSetCanvasAccess = "SLACK_SET_CANVAS_ACCESS"
	// SlugSetChannelWorkspaces is the Composio tool slug for Set workspaces for channel.
	SlugSetChannelWorkspaces = "SLACK_SET_WORKSPACES_FOR_CHANNEL"
	// SlugSetConversationPrefs is the Composio tool slug for Set conversation preferences.
	SlugSetConversationPrefs = "SLACK_SET_CONVERSATION_PREFS"
	// SlugSetConversationPurpose is the Composio tool slug for Set a conversation's purpose.
	SlugSetConversationPurpose = "SLACK_SET_CONVERSATION_PURPOSE"
	// SlugSetConversationTopic is the Composio tool slug for Set conversation topic.
	SlugSetConversationTopic = "SLACK_SET_THE_TOPIC_OF_A_CONVERSATION"
	// SlugSetDNDDuration is the Composio tool slug for Set DND duration.
	SlugSetDNDDuration = "SLACK_SET_DND_DURATION"
	// SlugSetDefaultChannels is the Composio tool slug for Set default channels.
	SlugSetDefaultChannels = "SLACK_SET_DEFAULT_CHANNELS"
	// SlugSetProfilePhoto is the Composio tool slug for Set profile photo.
	SlugSetProfilePhoto = "SLACK_SET_PROFILE_PHOTO"
	// SlugSetReadCursor is the Composio tool slug for Set conversation read cursor.
	SlugSetReadCursor = "SLACK_SET_READ_CURSOR_IN_A_CONVERSATION"
	// SlugSetSlackListAccess is the Composio tool slug for Set Slack List access.
	SlugSetSlackListAccess = "SLACK_SET_SLACK_LIST_ACCESS"
	// SlugSetStatusLegacy is the Composio tool slug for Set Slack user profile information.
	SlugSetStatusLegacy = "SLACK_SET_STATUS"
	// SlugSetUserActiveLegacy is the Composio tool slug for Mark user as active.
	SlugSetUserActiveLegacy = "SLACK_SET_USER_ACTIVE"
	// SlugSetUserPresence is the Composio tool slug for Set user presence.
	SlugSetUserPresence = "SLACK_SET_USER_PRESENCE"
	// SlugSetUserPresenceLegacy is the Composio tool slug for Set user presence.
	SlugSetUserPresenceLegacy = "SLACK_MANUALLY_SET_USER_PRESENCE"
	// SlugSetUserProfile is the Composio tool slug for Set Slack user profile information.
	SlugSetUserProfile = "SLACK_SET_USER_PROFILE"
	// SlugSetWorkspaceDescription is the Composio tool slug for Set workspace description.
	SlugSetWorkspaceDescription = "SLACK_SET_WORKSPACE_DESCRIPTION"
	// SlugSetWorkspaceIcon is the Composio tool slug for Set workspace icon.
	SlugSetWorkspaceIcon = "SLACK_SET_WORKSPACE_ICON"
	// SlugSetWorkspaceName is the Composio tool slug for Set workspace name.
	SlugSetWorkspaceName = "SLACK_SET_WORKSPACE_NAME"
	// SlugSetWorkspaceOwner is the Composio tool slug for Set workspace owner.
	SlugSetWorkspaceOwner = "SLACK_SET_WORKSPACE_OWNER"
	// SlugShareRemoteFile is the Composio tool slug for Share a remote file in channels.
	SlugShareRemoteFile = "SLACK_SHARE_REMOTE_FILE"
	// SlugStartCall is the Composio tool slug for Start call.
	SlugStartCall = "SLACK_START_CALL"
	// SlugTestAuth is the Composio tool slug for Test authentication.
	SlugTestAuth = "SLACK_TEST_AUTH"
	// SlugUnarchiveChannel is the Composio tool slug for Unarchive channel.
	SlugUnarchiveChannel = "SLACK_UNARCHIVE_CHANNEL"
	// SlugUnpinItem is the Composio tool slug for Unpin message from channel.
	SlugUnpinItem = "SLACK_UNPIN_ITEM"
	// SlugUpdateCallInfo is the Composio tool slug for Update call information.
	SlugUpdateCallInfo = "SLACK_UPDATE_CALL_INFO"
	// SlugUpdateMessage is the Composio tool slug for Update a Slack message.
	SlugUpdateMessage = "SLACK_UPDATES_A_SLACK_MESSAGE"
	// SlugUpdateRemoteFile is the Composio tool slug for Update an existing remote file.
	SlugUpdateRemoteFile = "SLACK_UPDATE_REMOTE_FILE"
	// SlugUpdateSlackList is the Composio tool slug for Update Slack List.
	SlugUpdateSlackList = "SLACK_UPDATE_SLACK_LIST"
	// SlugUpdateSlackListItem is the Composio tool slug for Update Slack List item.
	SlugUpdateSlackListItem = "SLACK_UPDATE_SLACK_LIST_ITEM"
	// SlugUpdateUserGroup is the Composio tool slug for Update Slack user group.
	SlugUpdateUserGroup = "SLACK_UPDATE_USER_GROUP"
	// SlugUpdateUserGroupMembers is the Composio tool slug for Update user group members.
	SlugUpdateUserGroupMembers = "SLACK_UPDATE_USER_GROUP_MEMBERS"
	// SlugUploadFile is the Composio tool slug for Upload or create a file in Slack.
	SlugUploadFile = "SLACK_UPLOAD_OR_CREATE_A_FILE_IN_SLACK"
	// SlugWhoAmI is the Composio tool slug for Who Am I.
	SlugWhoAmI = "SLACK_WHO_AM_I"
)

// APITestParams holds input parameters for [Client.APITest] (SLACK_API_TEST).
type APITestParams struct {
	// Foo: Example property to return in the response.
	Foo string `json:"foo,omitzero"`
	// Error: Error response to return.
	Error string `json:"error,omitzero"`
}

// APITest executes SLACK_API_TEST (Test Slack API connection).
func (c *Client) APITest(ctx context.Context, in APITestParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugAPITest, in)
}

// AddCallParticipantsParams holds input parameters for [Client.AddCallParticipants] (SLACK_ADD_CALL_PARTICIPANTS).
type AddCallParticipantsParams struct {
	// ID: ID of the call returned by the add method.
	ID string `json:"id"`
	// Users: The list of users to add as participants in the call.
	Users string `json:"users"`
}

// AddCallParticipants executes SLACK_ADD_CALL_PARTICIPANTS (Add call participants).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AddCallParticipants(ctx context.Context, in AddCallParticipantsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("slack: id is required")
	}
	if strings.TrimSpace(in.Users) == "" {
		return ToolResult{}, nil, errors.New("slack: users is required")
	}
	return c.execute(ctx, SlugAddCallParticipants, in)
}

// AddChannelBookmarkParams holds input parameters for [Client.AddChannelBookmark] (SLACK_ADD_CHANNEL_BOOKMARK).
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

// AddChannelBookmark executes SLACK_ADD_CHANNEL_BOOKMARK (Add channel bookmark).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AddChannelBookmark(ctx context.Context, in AddChannelBookmarkParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Link) == "" {
		return ToolResult{}, nil, errors.New("slack: link is required")
	}
	if strings.TrimSpace(in.Title) == "" {
		return ToolResult{}, nil, errors.New("slack: title is required")
	}
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("slack: channel_id is required")
	}
	return c.execute(ctx, SlugAddChannelBookmark, in)
}

// AddEmojiParams holds input parameters for [Client.AddEmoji] (SLACK_ADD_EMOJI).
type AddEmojiParams struct {
	// URL: The URL of the image file to be used as the custom emoji.
	URL string `json:"url"`
	// Name: The desired name for the new custom emoji.
	Name string `json:"name"`
}

// AddEmoji executes SLACK_ADD_EMOJI (Add emoji).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AddEmoji(ctx context.Context, in AddEmojiParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.URL) == "" {
		return ToolResult{}, nil, errors.New("slack: url is required")
	}
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("slack: name is required")
	}
	return c.execute(ctx, SlugAddEmoji, in)
}

// AddEmojiAliasParams holds input parameters for [Client.AddEmojiAlias] (SLACK_ADD_EMOJI_ALIAS).
type AddEmojiAliasParams struct {
	// Name: The new alias to be created for the emoji specified in `alias_for` (e.g., `new_emoji_alias`).
	Name string `json:"name"`
	// AliasFor: The canonical name of the existing custom emoji (e.g., `original_emoji`).
	AliasFor string `json:"alias_for"`
}

// AddEmojiAlias executes SLACK_ADD_EMOJI_ALIAS (Add an emoji alias).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AddEmojiAlias(ctx context.Context, in AddEmojiAliasParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("slack: name is required")
	}
	if strings.TrimSpace(in.AliasFor) == "" {
		return ToolResult{}, nil, errors.New("slack: alias_for is required")
	}
	return c.execute(ctx, SlugAddEmojiAlias, in)
}

// AddEnterpriseUserToWorkspaceParams holds input parameters for [Client.AddEnterpriseUserToWorkspace] (SLACK_ADD_ENTERPRISE_USER_TO_WORKSPACE).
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

// AddEnterpriseUserToWorkspace executes SLACK_ADD_ENTERPRISE_USER_TO_WORKSPACE (Add Enterprise user to workspace).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AddEnterpriseUserToWorkspace(ctx context.Context, in AddEnterpriseUserToWorkspaceParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TeamID) == "" {
		return ToolResult{}, nil, errors.New("slack: team_id is required")
	}
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("slack: user_id is required")
	}
	return c.execute(ctx, SlugAddEnterpriseUserToWorkspace, in)
}

// AddReactionParams holds input parameters for [Client.AddReaction] (SLACK_ADD_REACTION_TO_AN_ITEM).
type AddReactionParams struct {
	// Name: Name of the emoji to add as a reaction (e.g., 'thumbsup').
	Name string `json:"name"`
	// Channel: ID of the channel where the message to add the reaction to was posted.
	Channel string `json:"channel"`
	// Timestamp: Timestamp of the message to which the reaction will be added.
	Timestamp string `json:"timestamp"`
}

// AddReaction executes SLACK_ADD_REACTION_TO_AN_ITEM (Add reaction to message).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AddReaction(ctx context.Context, in AddReactionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("slack: name is required")
	}
	if strings.TrimSpace(in.Channel) == "" {
		return ToolResult{}, nil, errors.New("slack: channel is required")
	}
	if strings.TrimSpace(in.Timestamp) == "" {
		return ToolResult{}, nil, errors.New("slack: timestamp is required")
	}
	return c.execute(ctx, SlugAddReaction, in)
}

// AddRemoteFileParams holds input parameters for [Client.AddRemoteFile] (SLACK_ADD_REMOTE_FILE).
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

// AddRemoteFile executes SLACK_ADD_REMOTE_FILE (Add a remote file).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AddRemoteFile(ctx context.Context, in AddRemoteFileParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Title) == "" {
		return ToolResult{}, nil, errors.New("slack: title is required")
	}
	if strings.TrimSpace(in.ExternalID) == "" {
		return ToolResult{}, nil, errors.New("slack: external_id is required")
	}
	if strings.TrimSpace(in.ExternalURL) == "" {
		return ToolResult{}, nil, errors.New("slack: external_url is required")
	}
	return c.execute(ctx, SlugAddRemoteFile, in)
}

// AddStarParams holds input parameters for [Client.AddStar] (SLACK_ADD_STAR).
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

// AddStar executes SLACK_ADD_STAR (Add a star to an item).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AddStar(ctx context.Context, in AddStarParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugAddStar, in)
}

// ArchiveConversationParams holds input parameters for [Client.ArchiveConversation] (SLACK_ARCHIVE_CONVERSATION).
type ArchiveConversationParams struct {
	// Channel: ID of the Slack conversation to archive.
	Channel string `json:"channel,omitzero"`
}

// ArchiveConversation executes SLACK_ARCHIVE_CONVERSATION (Archive a Slack conversation).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) ArchiveConversation(ctx context.Context, in ArchiveConversationParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugArchiveConversation, in)
}

// CloseDMParams holds input parameters for [Client.CloseDM] (SLACK_CLOSE_DM).
type CloseDMParams struct {
	// Channel: The ID of the direct message or multi-person direct message channel to close.
	Channel string `json:"channel"`
}

// CloseDM executes SLACK_CLOSE_DM (Close conversation channel).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CloseDM(ctx context.Context, in CloseDMParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Channel) == "" {
		return ToolResult{}, nil, errors.New("slack: channel is required")
	}
	return c.execute(ctx, SlugCloseDM, in)
}

// CompleteExternalFileUploadParams holds input parameters for [Client.CompleteExternalFileUpload] (SLACK_COMPLETE_EXTERNAL_FILE_UPLOAD).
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

// CompleteExternalFileUpload executes SLACK_COMPLETE_EXTERNAL_FILE_UPLOAD (Complete external file upload).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) CompleteExternalFileUpload(ctx context.Context, in CompleteExternalFileUploadParams) (ToolResult, *composio.Response, error) {
	if in.Files == nil {
		return ToolResult{}, nil, errors.New("slack: files is required")
	}
	return c.execute(ctx, SlugCompleteExternalFileUpload, in)
}

// ConvertChannelToPrivateParams holds input parameters for [Client.ConvertChannelToPrivate] (SLACK_CONVERT_CHANNEL_TO_PRIVATE).
type ConvertChannelToPrivateParams struct {
	// Name: Optional name parameter.
	Name string `json:"name,omitzero"`
	// ChannelID: The ID of the public channel to convert to private.
	ChannelID string `json:"channel_id"`
}

// ConvertChannelToPrivate executes SLACK_CONVERT_CHANNEL_TO_PRIVATE (Convert public channel to private).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) ConvertChannelToPrivate(ctx context.Context, in ConvertChannelToPrivateParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("slack: channel_id is required")
	}
	return c.execute(ctx, SlugConvertChannelToPrivate, in)
}

// CreateCanvasParams holds input parameters for [Client.CreateCanvas] (SLACK_CREATE_CANVAS).
type CreateCanvasParams struct {
	// Title: The title of the canvas to create.
	Title string `json:"title,omitzero"`
	// ChannelID: Optional channel ID (e.g., 'C1234567890').
	ChannelID string `json:"channel_id,omitzero"`
	// DocumentContent: Optional canvas content in Slack's document format.
	DocumentContent json.RawMessage `json:"document_content,omitzero"`
}

// CreateCanvas executes SLACK_CREATE_CANVAS (Create Slack Canvas).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateCanvas(ctx context.Context, in CreateCanvasParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugCreateCanvas, in)
}

// CreateChannelParams holds input parameters for [Client.CreateChannel] (SLACK_CREATE_CHANNEL).
type CreateChannelParams struct {
	// Name: Name of the public or private channel to create Must be lowercase, unique, and contain no spaces or periods; max 80 characters.
	Name string `json:"name"`
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
	// IsPrivate: Create a private channel instead of a public one.
	IsPrivate *bool `json:"is_private,omitzero"`
}

// CreateChannel executes SLACK_CREATE_CHANNEL (Create channel).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateChannel(ctx context.Context, in CreateChannelParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("slack: name is required")
	}
	return c.execute(ctx, SlugCreateChannel, in)
}

// CreateChannelCanvasParams holds input parameters for [Client.CreateChannelCanvas] (SLACK_CREATE_CHANNEL_CANVAS).
type CreateChannelCanvasParams struct {
	// Title: Title for the newly created channel canvas.
	Title string `json:"title,omitzero"`
	// ChannelID: ID of the Slack channel that will own and display the canvas.
	ChannelID string `json:"channel_id"`
	// DocumentContent: Initial markdown content for a Slack channel canvas.
	DocumentContent json.RawMessage `json:"document_content,omitzero"`
}

// CreateChannelCanvas executes SLACK_CREATE_CHANNEL_CANVAS (Create Slack Channel Canvas).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateChannelCanvas(ctx context.Context, in CreateChannelCanvasParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("slack: channel_id is required")
	}
	return c.execute(ctx, SlugCreateChannelCanvas, in)
}

// CreateEnterpriseChannelParams holds input parameters for [Client.CreateEnterpriseChannel] (SLACK_CREATE_CHANNEL_BASED_CONVERSATION).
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

// CreateEnterpriseChannel executes SLACK_CREATE_CHANNEL_BASED_CONVERSATION (Create a channel-based conversation).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateEnterpriseChannel(ctx context.Context, in CreateEnterpriseChannelParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("slack: name is required")
	}
	return c.execute(ctx, SlugCreateEnterpriseChannel, in)
}

// CreateEnterpriseTeamParams holds input parameters for [Client.CreateEnterpriseTeam] (SLACK_CREATE_ENTERPRISE_TEAM).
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

// CreateEnterpriseTeam executes SLACK_CREATE_ENTERPRISE_TEAM (Create Enterprise team).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateEnterpriseTeam(ctx context.Context, in CreateEnterpriseTeamParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TeamName) == "" {
		return ToolResult{}, nil, errors.New("slack: team_name is required")
	}
	if strings.TrimSpace(in.TeamDomain) == "" {
		return ToolResult{}, nil, errors.New("slack: team_domain is required")
	}
	return c.execute(ctx, SlugCreateEnterpriseTeam, in)
}

// CreateReminderParams holds input parameters for [Client.CreateReminder] (SLACK_CREATE_A_REMINDER).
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

// CreateReminder executes SLACK_CREATE_A_REMINDER (Create a reminder).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateReminder(ctx context.Context, in CreateReminderParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Text) == "" {
		return ToolResult{}, nil, errors.New("slack: text is required")
	}
	if strings.TrimSpace(in.Time) == "" {
		return ToolResult{}, nil, errors.New("slack: time is required")
	}
	return c.execute(ctx, SlugCreateReminder, in)
}

// CreateSlackListParams holds input parameters for [Client.CreateSlackList] (SLACK_CREATE_SLACK_LIST).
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

// CreateSlackList executes SLACK_CREATE_SLACK_LIST (Create Slack List).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateSlackList(ctx context.Context, in CreateSlackListParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("slack: name is required")
	}
	return c.execute(ctx, SlugCreateSlackList, in)
}

// CreateSlackListItemParams holds input parameters for [Client.CreateSlackListItem] (SLACK_CREATE_SLACK_LIST_ITEM).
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

// CreateSlackListItem executes SLACK_CREATE_SLACK_LIST_ITEM (Create Slack List item).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateSlackListItem(ctx context.Context, in CreateSlackListItemParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ListID) == "" {
		return ToolResult{}, nil, errors.New("slack: list_id is required")
	}
	return c.execute(ctx, SlugCreateSlackListItem, in)
}

// CreateUserGroupParams holds input parameters for [Client.CreateUserGroup] (SLACK_CREATE_USER_GROUP).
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

// CreateUserGroup executes SLACK_CREATE_USER_GROUP (Create a Slack user group).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateUserGroup(ctx context.Context, in CreateUserGroupParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("slack: name is required")
	}
	return c.execute(ctx, SlugCreateUserGroup, in)
}

// CustomizeURLUnfurlParams holds input parameters for [Client.CustomizeURLUnfurl] (SLACK_CUSTOMIZE_URL_UNFURL).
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

// CustomizeURLUnfurl executes SLACK_CUSTOMIZE_URL_UNFURL (Customize URL unfurl).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CustomizeURLUnfurl(ctx context.Context, in CustomizeURLUnfurlParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugCustomizeURLUnfurl, in)
}

// DeleteCanvasParams holds input parameters for [Client.DeleteCanvas] (SLACK_DELETE_CANVAS).
type DeleteCanvasParams struct {
	// CanvasID: The unique identifier of the canvas to delete.
	CanvasID string `json:"canvas_id"`
}

// DeleteCanvas executes SLACK_DELETE_CANVAS (Delete Slack Canvas).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteCanvas(ctx context.Context, in DeleteCanvasParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CanvasID) == "" {
		return ToolResult{}, nil, errors.New("slack: canvas_id is required")
	}
	return c.execute(ctx, SlugDeleteCanvas, in)
}

// DeleteChannelParams holds input parameters for [Client.DeleteChannel] (SLACK_DELETE_CHANNEL).
type DeleteChannelParams struct {
	// ChannelID: ID of the channel to be permanently deleted.
	ChannelID string `json:"channel_id"`
}

// DeleteChannel executes SLACK_DELETE_CHANNEL (Delete a public or private channel).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteChannel(ctx context.Context, in DeleteChannelParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("slack: channel_id is required")
	}
	return c.execute(ctx, SlugDeleteChannel, in)
}

// DeleteFileParams holds input parameters for [Client.DeleteFile] (SLACK_DELETE_FILE).
type DeleteFileParams struct {
	// File: ID of the file to delete.
	File string `json:"file"`
}

// DeleteFile executes SLACK_DELETE_FILE (Delete a file by ID).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteFile(ctx context.Context, in DeleteFileParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.File) == "" {
		return ToolResult{}, nil, errors.New("slack: file is required")
	}
	return c.execute(ctx, SlugDeleteFile, in)
}

// DeleteFileCommentParams holds input parameters for [Client.DeleteFileComment] (SLACK_DELETE_FILE_COMMENT).
type DeleteFileCommentParams struct {
	// ID: ID of the comment to delete.
	ID string `json:"id"`
	// File: ID of the file to delete a comment from.
	File string `json:"file"`
}

// DeleteFileComment executes SLACK_DELETE_FILE_COMMENT (Delete file comment).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteFileComment(ctx context.Context, in DeleteFileCommentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("slack: id is required")
	}
	if strings.TrimSpace(in.File) == "" {
		return ToolResult{}, nil, errors.New("slack: file is required")
	}
	return c.execute(ctx, SlugDeleteFileComment, in)
}

// DeleteMessageParams holds input parameters for [Client.DeleteMessage] (SLACK_DELETES_A_MESSAGE_FROM_A_CHAT).
type DeleteMessageParams struct {
	// Ts: Timestamp of the message to be deleted.
	Ts string `json:"ts,omitzero"`
	// AsUser: Legacy parameter for classic Slack apps.
	AsUser *bool `json:"as_user,omitzero"`
	// Channel: The ID of the channel, private group, or direct message conversation containing the message to be deleted.
	Channel string `json:"channel,omitzero"`
}

// DeleteMessage executes SLACK_DELETES_A_MESSAGE_FROM_A_CHAT (Delete a message from a chat).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteMessage(ctx context.Context, in DeleteMessageParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugDeleteMessage, in)
}

// DeleteMultipleSlackListItemsParams holds input parameters for [Client.DeleteMultipleSlackListItems] (SLACK_DELETE_MULTIPLE_SLACK_LIST_ITEMS).
type DeleteMultipleSlackListItemsParams struct {
	// IDs: Array of item (row) IDs to delete from the List in a single call, e.g.
	IDs []string `json:"ids"`
	// ListID: ID of the Slack List to delete items (rows) from, e.g.
	ListID string `json:"list_id"`
}

// DeleteMultipleSlackListItems executes SLACK_DELETE_MULTIPLE_SLACK_LIST_ITEMS (Delete multiple Slack List items).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteMultipleSlackListItems(ctx context.Context, in DeleteMultipleSlackListItemsParams) (ToolResult, *composio.Response, error) {
	if len(in.IDs) == 0 {
		return ToolResult{}, nil, errors.New("slack: ids is required")
	}
	if strings.TrimSpace(in.ListID) == "" {
		return ToolResult{}, nil, errors.New("slack: list_id is required")
	}
	return c.execute(ctx, SlugDeleteMultipleSlackListItems, in)
}

// DeleteReminderParams holds input parameters for [Client.DeleteReminder] (SLACK_DELETE_REMINDER).
type DeleteReminderParams struct {
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
	// Reminder: The unique identifier of the reminder to be deleted.
	Reminder string `json:"reminder"`
}

// DeleteReminder executes SLACK_DELETE_REMINDER (Delete a Slack reminder).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteReminder(ctx context.Context, in DeleteReminderParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Reminder) == "" {
		return ToolResult{}, nil, errors.New("slack: reminder is required")
	}
	return c.execute(ctx, SlugDeleteReminder, in)
}

// DeleteScheduledMessageParams holds input parameters for [Client.DeleteScheduledMessage] (SLACK_DELETE_SCHEDULED_MESSAGE).
type DeleteScheduledMessageParams struct {
	// AsUser: Pass true to delete the message as the authed user with chat:write:user scope.
	AsUser *bool `json:"as_user,omitzero"`
	// Channel: ID of the channel, private group, or DM conversation where the message is scheduled.
	Channel string `json:"channel"`
	// ScheduledMessageID: Unique ID (`scheduled_message_id`) of the message to be deleted; obtained from `chat.scheduleMessage` response.
	ScheduledMessageID string `json:"scheduled_message_id"`
}

// DeleteScheduledMessage executes SLACK_DELETE_SCHEDULED_MESSAGE (Delete scheduled chat message).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteScheduledMessage(ctx context.Context, in DeleteScheduledMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Channel) == "" {
		return ToolResult{}, nil, errors.New("slack: channel is required")
	}
	if strings.TrimSpace(in.ScheduledMessageID) == "" {
		return ToolResult{}, nil, errors.New("slack: scheduled_message_id is required")
	}
	return c.execute(ctx, SlugDeleteScheduledMessage, in)
}

// DeleteSlackListAccessParams holds input parameters for [Client.DeleteSlackListAccess] (SLACK_DELETE_SLACK_LIST_ACCESS).
type DeleteSlackListAccessParams struct {
	// ListID: ID of the Slack List to revoke sharing access on, e.g.
	ListID string `json:"list_id"`
	// UserIDs: IDs of the users to revoke access from, e.g.
	UserIDs []string `json:"user_ids,omitzero"`
	// ChannelIDs: IDs of the channels to revoke access from, e.g.
	ChannelIDs []string `json:"channel_ids,omitzero"`
}

// DeleteSlackListAccess executes SLACK_DELETE_SLACK_LIST_ACCESS (Delete Slack List access).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) DeleteSlackListAccess(ctx context.Context, in DeleteSlackListAccessParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ListID) == "" {
		return ToolResult{}, nil, errors.New("slack: list_id is required")
	}
	return c.execute(ctx, SlugDeleteSlackListAccess, in)
}

// DeleteSlackListItemParams holds input parameters for [Client.DeleteSlackListItem] (SLACK_DELETE_SLACK_LIST_ITEM).
type DeleteSlackListItemParams struct {
	// ID: ID of the item (row) to delete from the List, e.g.
	ID string `json:"id"`
	// ListID: ID of the Slack List that contains the item (row) to delete, e.g.
	ListID string `json:"list_id"`
}

// DeleteSlackListItem executes SLACK_DELETE_SLACK_LIST_ITEM (Delete Slack List item).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteSlackListItem(ctx context.Context, in DeleteSlackListItemParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("slack: id is required")
	}
	if strings.TrimSpace(in.ListID) == "" {
		return ToolResult{}, nil, errors.New("slack: list_id is required")
	}
	return c.execute(ctx, SlugDeleteSlackListItem, in)
}

// DeleteUserProfilePhotoParams holds input parameters for [Client.DeleteUserProfilePhoto] (SLACK_DELETE_USER_PROFILE_PHOTO).
type DeleteUserProfilePhotoParams struct {
}

// DeleteUserProfilePhoto executes SLACK_DELETE_USER_PROFILE_PHOTO (Delete user profile photo).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteUserProfilePhoto(ctx context.Context, in DeleteUserProfilePhotoParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugDeleteUserProfilePhoto, in)
}

// DisableUserGroupParams holds input parameters for [Client.DisableUserGroup] (SLACK_DISABLE_USER_GROUP).
type DisableUserGroupParams struct {
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
	// Usergroup: Unique encoded ID of the User Group to disable.
	Usergroup string `json:"usergroup"`
	// IncludeCount: If true, include the number of users in the User Group in the response.
	IncludeCount *bool `json:"include_count,omitzero"`
}

// DisableUserGroup executes SLACK_DISABLE_USER_GROUP (Disable a Slack user group).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) DisableUserGroup(ctx context.Context, in DisableUserGroupParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Usergroup) == "" {
		return ToolResult{}, nil, errors.New("slack: usergroup is required")
	}
	return c.execute(ctx, SlugDisableUserGroup, in)
}

// DownloadFileParams holds input parameters for [Client.DownloadFile] (SLACK_DOWNLOAD_SLACK_FILE).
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

// DownloadFile executes SLACK_DOWNLOAD_SLACK_FILE (Download Slack file).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) DownloadFile(ctx context.Context, in DownloadFileParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.File) == "" {
		return ToolResult{}, nil, errors.New("slack: file is required")
	}
	return c.execute(ctx, SlugDownloadFile, in)
}

// EditCanvasParams holds input parameters for [Client.EditCanvas] (SLACK_EDIT_CANVAS).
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

// EditCanvas executes SLACK_EDIT_CANVAS (Edit Slack Canvas).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) EditCanvas(ctx context.Context, in EditCanvasParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CanvasID) == "" {
		return ToolResult{}, nil, errors.New("slack: canvas_id is required")
	}
	return c.execute(ctx, SlugEditCanvas, in)
}

// EnableFilePublicSharingParams holds input parameters for [Client.EnableFilePublicSharing] (SLACK_ENABLE_PUBLIC_SHARING_OF_A_FILE).
type EnableFilePublicSharingParams struct {
	// File: The ID of the file to be shared publicly.
	File string `json:"file"`
}

// EnableFilePublicSharing executes SLACK_ENABLE_PUBLIC_SHARING_OF_A_FILE (Share file public url).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) EnableFilePublicSharing(ctx context.Context, in EnableFilePublicSharingParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.File) == "" {
		return ToolResult{}, nil, errors.New("slack: file is required")
	}
	return c.execute(ctx, SlugEnableFilePublicSharing, in)
}

// EnableUserGroupParams holds input parameters for [Client.EnableUserGroup] (SLACK_ENABLE_USER_GROUP).
type EnableUserGroupParams struct {
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
	// Usergroup: The unique encoded ID of the User Group to enable.
	Usergroup string `json:"usergroup"`
	// IncludeCount: If true, includes the count of users in the User Group in the response.
	IncludeCount *bool `json:"include_count,omitzero"`
}

// EnableUserGroup executes SLACK_ENABLE_USER_GROUP (Enable a user group).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) EnableUserGroup(ctx context.Context, in EnableUserGroupParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Usergroup) == "" {
		return ToolResult{}, nil, errors.New("slack: usergroup is required")
	}
	return c.execute(ctx, SlugEnableUserGroup, in)
}

// EndCallParams holds input parameters for [Client.EndCall] (SLACK_END_CALL).
type EndCallParams struct {
	// ID: Unique identifier of the call to be ended, obtained from the `calls.add` method.
	ID string `json:"id"`
	// Duration: Duration of the call in seconds.
	Duration *int64 `json:"duration,omitzero"`
}

// EndCall executes SLACK_END_CALL (End a call).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) EndCall(ctx context.Context, in EndCallParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("slack: id is required")
	}
	return c.execute(ctx, SlugEndCall, in)
}

// EndDNDParams holds input parameters for [Client.EndDND] (SLACK_END_DND).
type EndDNDParams struct {
}

// EndDND executes SLACK_END_DND (End DND session).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) EndDND(ctx context.Context, in EndDNDParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugEndDND, in)
}

// EndSnoozeParams holds input parameters for [Client.EndSnooze] (SLACK_END_SNOOZE).
type EndSnoozeParams struct {
}

// EndSnooze executes SLACK_END_SNOOZE (End snooze).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) EndSnooze(ctx context.Context, in EndSnoozeParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugEndSnooze, in)
}

// FetchConversationHistoryParams holds input parameters for [Client.FetchConversationHistory] (SLACK_FETCH_CONVERSATION_HISTORY).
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

// FetchConversationHistory executes SLACK_FETCH_CONVERSATION_HISTORY (Fetch conversation history).
func (c *Client) FetchConversationHistory(ctx context.Context, in FetchConversationHistoryParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Channel) == "" {
		return ToolResult{}, nil, errors.New("slack: channel is required")
	}
	return c.execute(ctx, SlugFetchConversationHistory, in)
}

// FetchItemReactionsParams holds input parameters for [Client.FetchItemReactions] (SLACK_FETCH_ITEM_REACTIONS).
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

// FetchItemReactions executes SLACK_FETCH_ITEM_REACTIONS (Fetch item reactions).
func (c *Client) FetchItemReactions(ctx context.Context, in FetchItemReactionsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugFetchItemReactions, in)
}

// FetchTeamInfoParams holds input parameters for [Client.FetchTeamInfo] (SLACK_FETCH_TEAM_INFO).
type FetchTeamInfoParams struct {
	// Team: The ID of the team to retrieve information for.
	Team string `json:"team,omitzero"`
	// Domain: Query by domain instead of team (only when team is null).
	Domain string `json:"domain,omitzero"`
}

// FetchTeamInfo executes SLACK_FETCH_TEAM_INFO (Fetch team info).
func (c *Client) FetchTeamInfo(ctx context.Context, in FetchTeamInfoParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugFetchTeamInfo, in)
}

// FetchThreadRepliesParams holds input parameters for [Client.FetchThreadReplies] (SLACK_FETCH_MESSAGE_THREAD_FROM_A_CONVERSATION).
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

// FetchThreadReplies executes SLACK_FETCH_MESSAGE_THREAD_FROM_A_CONVERSATION (Retrieve conversation replies).
func (c *Client) FetchThreadReplies(ctx context.Context, in FetchThreadRepliesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Ts) == "" {
		return ToolResult{}, nil, errors.New("slack: ts is required")
	}
	if strings.TrimSpace(in.Channel) == "" {
		return ToolResult{}, nil, errors.New("slack: channel is required")
	}
	return c.execute(ctx, SlugFetchThreadReplies, in)
}

// FindChannelsParams holds input parameters for [Client.FindChannels] (SLACK_FIND_CHANNELS).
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

// FindChannels executes SLACK_FIND_CHANNELS (Find channels).
func (c *Client) FindChannels(ctx context.Context, in FindChannelsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Query) == "" {
		return ToolResult{}, nil, errors.New("slack: query is required")
	}
	return c.execute(ctx, SlugFindChannels, in)
}

// FindUserByEmailParams holds input parameters for [Client.FindUserByEmail] (SLACK_FIND_USER_BY_EMAIL_ADDRESS).
type FindUserByEmailParams struct {
	// Email: The email address of the user to look up.
	Email string `json:"email"`
}

// FindUserByEmail executes SLACK_FIND_USER_BY_EMAIL_ADDRESS (Lookup users by email).
func (c *Client) FindUserByEmail(ctx context.Context, in FindUserByEmailParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Email) == "" {
		return ToolResult{}, nil, errors.New("slack: email is required")
	}
	return c.execute(ctx, SlugFindUserByEmail, in)
}

// FindUsersParams holds input parameters for [Client.FindUsers] (SLACK_FIND_USERS).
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

// FindUsers executes SLACK_FIND_USERS (Find users).
func (c *Client) FindUsers(ctx context.Context, in FindUsersParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugFindUsers, in)
}

// GetAppPermissionScopesParams holds input parameters for [Client.GetAppPermissionScopes] (SLACK_GET_APP_PERMISSION_SCOPES).
type GetAppPermissionScopesParams struct {
	// RequiredScopes: Optional list of OAuth scopes to check against the token's granted scopes.
	RequiredScopes []string `json:"required_scopes,omitzero"`
}

// GetAppPermissionScopes executes SLACK_GET_APP_PERMISSION_SCOPES (Get app permission scopes).
//
// Deprecated: Marked deprecated in the Composio Slack toolkit documentation. Prefer [Client.TestAuth].
func (c *Client) GetAppPermissionScopes(ctx context.Context, in GetAppPermissionScopesParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetAppPermissionScopes, in)
}

// GetAuditActionTypesParams holds input parameters for [Client.GetAuditActionTypes] (SLACK_GET_AUDIT_ACTION_TYPES).
type GetAuditActionTypesParams struct {
}

// GetAuditActionTypes executes SLACK_GET_AUDIT_ACTION_TYPES (Get Audit Action Types).
func (c *Client) GetAuditActionTypes(ctx context.Context, in GetAuditActionTypesParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetAuditActionTypes, in)
}

// GetAuditSchemasParams holds input parameters for [Client.GetAuditSchemas] (SLACK_GET_AUDIT_SCHEMAS).
type GetAuditSchemasParams struct {
}

// GetAuditSchemas executes SLACK_GET_AUDIT_SCHEMAS (Get Audit Schemas).
func (c *Client) GetAuditSchemas(ctx context.Context, in GetAuditSchemasParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetAuditSchemas, in)
}

// GetBotUserParams holds input parameters for [Client.GetBotUser] (SLACK_GET_BOT_USER).
type GetBotUserParams struct {
	// Bot: The ID of the bot user to retrieve information for.
	Bot string `json:"bot,omitzero"`
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
}

// GetBotUser executes SLACK_GET_BOT_USER (Fetch bot user information).
func (c *Client) GetBotUser(ctx context.Context, in GetBotUserParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetBotUser, in)
}

// GetCallInfoParams holds input parameters for [Client.GetCallInfo] (SLACK_GET_CALL_INFO).
type GetCallInfoParams struct {
	// ID: Unique identifier of the Slack call for which to retrieve information.
	ID string `json:"id"`
}

// GetCallInfo executes SLACK_GET_CALL_INFO (Retrieve call information).
func (c *Client) GetCallInfo(ctx context.Context, in GetCallInfoParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("slack: id is required")
	}
	return c.execute(ctx, SlugGetCallInfo, in)
}

// GetCanvasContentParams holds input parameters for [Client.GetCanvasContent] (SLACK_GET_CANVAS_CONTENT).
type GetCanvasContentParams struct {
	// CanvasID: Encoded Slack Canvas ID.
	CanvasID string `json:"canvas_id"`
	// ContentType: Format of the returned canvas content.
	ContentType string `json:"content_type,omitzero"`
}

// GetCanvasContent executes SLACK_GET_CANVAS_CONTENT (Get Slack Canvas Content).
func (c *Client) GetCanvasContent(ctx context.Context, in GetCanvasContentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CanvasID) == "" {
		return ToolResult{}, nil, errors.New("slack: canvas_id is required")
	}
	return c.execute(ctx, SlugGetCanvasContent, in)
}

// GetCanvasLegacyParams holds input parameters for [Client.GetCanvasLegacy] (SLACK_GET_CANVAS).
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

// GetCanvasLegacy executes SLACK_GET_CANVAS (Get Slack Canvas (Deprecated)).
//
// Deprecated: Marked deprecated in the Composio Slack toolkit documentation. Prefer [Client.GetCanvasContent].
func (c *Client) GetCanvasLegacy(ctx context.Context, in GetCanvasLegacyParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CanvasID) == "" {
		return ToolResult{}, nil, errors.New("slack: canvas_id is required")
	}
	return c.execute(ctx, SlugGetCanvasLegacy, in)
}

// GetChannelPreferencesParams holds input parameters for [Client.GetChannelPreferences] (SLACK_GET_CHANNEL_CONVERSATION_PREFERENCES).
type GetChannelPreferencesParams struct {
	// ChannelID: Identifier of the channel for which to retrieve conversation preferences.
	ChannelID string `json:"channel_id"`
}

// GetChannelPreferences executes SLACK_GET_CHANNEL_CONVERSATION_PREFERENCES (Get channel conversation preferences).
func (c *Client) GetChannelPreferences(ctx context.Context, in GetChannelPreferencesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("slack: channel_id is required")
	}
	return c.execute(ctx, SlugGetChannelPreferences, in)
}

// GetChannelWorkspaceConnectionsParams holds input parameters for [Client.GetChannelWorkspaceConnections] (SLACK_GET_WORKSPACE_CONNECTIONS_FOR_CHANNEL).
type GetChannelWorkspaceConnectionsParams struct {
	// Limit: Maximum number of items to return per page.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Pagination cursor from `next_cursor` in the previous response.
	Cursor string `json:"cursor,omitzero"`
	// ChannelID: The channel ID to determine connected workspaces within the organization for.
	ChannelID string `json:"channel_id"`
}

// GetChannelWorkspaceConnections executes SLACK_GET_WORKSPACE_CONNECTIONS_FOR_CHANNEL (Get workspace connections for channel).
func (c *Client) GetChannelWorkspaceConnections(ctx context.Context, in GetChannelWorkspaceConnectionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("slack: channel_id is required")
	}
	return c.execute(ctx, SlugGetChannelWorkspaceConnections, in)
}

// GetConversationInfoParams holds input parameters for [Client.GetConversationInfo] (SLACK_RETRIEVE_CONVERSATION_INFORMATION).
type GetConversationInfoParams struct {
	// Channel: The ID of the conversation (channel, direct message, or multi-person direct message) to retrieve information for.
	Channel string `json:"channel,omitzero"`
	// IncludeLocale: If true, the response will include the locale setting for the conversation.
	IncludeLocale *bool `json:"include_locale,omitzero"`
	// IncludeNumMembers: If true, the response will include the number of members in the conversation.
	IncludeNumMembers *bool `json:"include_num_members,omitzero"`
}

// GetConversationInfo executes SLACK_RETRIEVE_CONVERSATION_INFORMATION (Retrieve conversation information).
func (c *Client) GetConversationInfo(ctx context.Context, in GetConversationInfoParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetConversationInfo, in)
}

// GetFileInfoParams holds input parameters for [Client.GetFileInfo] (SLACK_RETRIEVE_DETAILED_INFORMATION_ABOUT_A_FILE).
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

// GetFileInfo executes SLACK_RETRIEVE_DETAILED_INFORMATION_ABOUT_A_FILE (Retrieve detailed file information).
func (c *Client) GetFileInfo(ctx context.Context, in GetFileInfoParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.File) == "" {
		return ToolResult{}, nil, errors.New("slack: file is required")
	}
	return c.execute(ctx, SlugGetFileInfo, in)
}

// GetMessagePermalinkParams holds input parameters for [Client.GetMessagePermalink] (SLACK_RETRIEVE_MESSAGE_PERMALINK_URL).
type GetMessagePermalinkParams struct {
	// Channel: The ID of the conversation or channel containing the message.
	Channel string `json:"channel"`
	// MessageTs: A message's `ts` value (timestamp), uniquely identifying it within a channel.
	MessageTs string `json:"message_ts"`
}

// GetMessagePermalink executes SLACK_RETRIEVE_MESSAGE_PERMALINK_URL (Retrieve message permalink).
func (c *Client) GetMessagePermalink(ctx context.Context, in GetMessagePermalinkParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Channel) == "" {
		return ToolResult{}, nil, errors.New("slack: channel is required")
	}
	if strings.TrimSpace(in.MessageTs) == "" {
		return ToolResult{}, nil, errors.New("slack: message_ts is required")
	}
	return c.execute(ctx, SlugGetMessagePermalink, in)
}

// GetReminderParams holds input parameters for [Client.GetReminder] (SLACK_GET_REMINDER).
type GetReminderParams struct {
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
	// Reminder: The unique identifier of the reminder to retrieve information for.
	Reminder string `json:"reminder"`
}

// GetReminder executes SLACK_GET_REMINDER (Get reminder information).
func (c *Client) GetReminder(ctx context.Context, in GetReminderParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Reminder) == "" {
		return ToolResult{}, nil, errors.New("slack: reminder is required")
	}
	return c.execute(ctx, SlugGetReminder, in)
}

// GetRemoteFileParams holds input parameters for [Client.GetRemoteFile] (SLACK_GET_REMOTE_FILE).
type GetRemoteFileParams struct {
	// File: Specify a file by providing its ID.
	File string `json:"file,omitzero"`
	// ExternalID: Creator defined GUID for the file.
	ExternalID string `json:"external_id,omitzero"`
}

// GetRemoteFile executes SLACK_GET_REMOTE_FILE (Get remote file).
func (c *Client) GetRemoteFile(ctx context.Context, in GetRemoteFileParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetRemoteFile, in)
}

// GetSCIMConfigParams holds input parameters for [Client.GetSCIMConfig] (SLACK_SCIM_GET_CONFIG).
type GetSCIMConfigParams struct {
}

// GetSCIMConfig executes SLACK_SCIM_GET_CONFIG (Get SCIM service provider configuration).
func (c *Client) GetSCIMConfig(ctx context.Context, in GetSCIMConfigParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetSCIMConfig, in)
}

// GetSearchCapabilitiesParams holds input parameters for [Client.GetSearchCapabilities] (SLACK_ASSISTANT_SEARCH_INFO).
type GetSearchCapabilitiesParams struct {
}

// GetSearchCapabilities executes SLACK_ASSISTANT_SEARCH_INFO (Check search capabilities).
func (c *Client) GetSearchCapabilities(ctx context.Context, in GetSearchCapabilitiesParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetSearchCapabilities, in)
}

// GetSlackListItemParams holds input parameters for [Client.GetSlackListItem] (SLACK_GET_SLACK_LIST_ITEM).
type GetSlackListItemParams struct {
	// ID: ID of the item (row) to fetch from the List, e.g.
	ID string `json:"id"`
	// ListID: ID of the Slack List that contains the item (row) to fetch, e.g.
	ListID string `json:"list_id"`
	// IncludeIsSubscribed: When true, the returned row's `record` includes an `is_subscribed` flag indicating whether the calling user is subscribed to that item.
	IncludeIsSubscribed *bool `json:"include_is_subscribed,omitzero"`
}

// GetSlackListItem executes SLACK_GET_SLACK_LIST_ITEM (Get Slack List item).
func (c *Client) GetSlackListItem(ctx context.Context, in GetSlackListItemParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("slack: id is required")
	}
	if strings.TrimSpace(in.ListID) == "" {
		return ToolResult{}, nil, errors.New("slack: list_id is required")
	}
	return c.execute(ctx, SlugGetSlackListItem, in)
}

// GetTeamProfileParams holds input parameters for [Client.GetTeamProfile] (SLACK_GET_TEAM_PROFILE).
type GetTeamProfileParams struct {
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
	// Visibility: Enum for visibility filter values.
	Visibility string `json:"visibility,omitzero"`
}

// GetTeamProfile executes SLACK_GET_TEAM_PROFILE (Retrieve team profile details).
func (c *Client) GetTeamProfile(ctx context.Context, in GetTeamProfileParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetTeamProfile, in)
}

// GetUnreadMessagesFromUserParams holds input parameters for [Client.GetUnreadMessagesFromUser] (SLACK_GET_UNREAD_MESSAGES_FROM_USER).
type GetUnreadMessagesFromUserParams struct {
	// Limit: Maximum number of unread messages to retrieve.
	Limit *int64 `json:"limit,omitzero"`
	// UserID: The ID of the user to retrieve unread direct messages from.
	UserID string `json:"user_id"`
}

// GetUnreadMessagesFromUser executes SLACK_GET_UNREAD_MESSAGES_FROM_USER (Get unread messages from user).
func (c *Client) GetUnreadMessagesFromUser(ctx context.Context, in GetUnreadMessagesFromUserParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("slack: user_id is required")
	}
	return c.execute(ctx, SlugGetUnreadMessagesFromUser, in)
}

// GetUserDNDStatusParams holds input parameters for [Client.GetUserDNDStatus] (SLACK_RETRIEVE_CURRENT_USER_DND_STATUS).
type GetUserDNDStatusParams struct {
	// User: User ID to fetch DND status for.
	User string `json:"user,omitzero"`
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
}

// GetUserDNDStatus executes SLACK_RETRIEVE_CURRENT_USER_DND_STATUS (Retrieve user DND status).
func (c *Client) GetUserDNDStatus(ctx context.Context, in GetUserDNDStatusParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetUserDNDStatus, in)
}

// GetUserIdentityParams holds input parameters for [Client.GetUserIdentity] (SLACK_RETRIEVE_A_USER_S_IDENTITY_DETAILS).
type GetUserIdentityParams struct {
}

// GetUserIdentity executes SLACK_RETRIEVE_A_USER_S_IDENTITY_DETAILS (Retrieve a user's identity details).
func (c *Client) GetUserIdentity(ctx context.Context, in GetUserIdentityParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetUserIdentity, in)
}

// GetUserInfoParams holds input parameters for [Client.GetUserInfo] (SLACK_RETRIEVE_DETAILED_USER_INFORMATION).
type GetUserInfoParams struct {
	// User: The ID of the user to retrieve information for.
	User string `json:"user,omitzero"`
	// IncludeLocale: Set to `true` to include the user's locale (e.g., `en-US`) in the response.
	IncludeLocale *bool `json:"include_locale,omitzero"`
}

// GetUserInfo executes SLACK_RETRIEVE_DETAILED_USER_INFORMATION (Retrieve detailed user information).
func (c *Client) GetUserInfo(ctx context.Context, in GetUserInfoParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetUserInfo, in)
}

// GetUserPresenceParams holds input parameters for [Client.GetUserPresence] (SLACK_GET_USER_PRESENCE).
type GetUserPresenceParams struct {
	// User: The ID of the user to query for presence information.
	User string `json:"user,omitzero"`
}

// GetUserPresence executes SLACK_GET_USER_PRESENCE (Retrieve user presence).
func (c *Client) GetUserPresence(ctx context.Context, in GetUserPresenceParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetUserPresence, in)
}

// GetUserProfileParams holds input parameters for [Client.GetUserProfile] (SLACK_RETRIEVE_USER_PROFILE_INFORMATION).
type GetUserProfileParams struct {
	// User: User ID to retrieve profile information for; defaults to the authenticated user.
	User string `json:"user,omitzero"`
	// IncludeLabels: Include human-readable labels for custom profile fields.
	IncludeLabels *bool `json:"include_labels,omitzero"`
}

// GetUserProfile executes SLACK_RETRIEVE_USER_PROFILE_INFORMATION (Retrieve user profile information).
func (c *Client) GetUserProfile(ctx context.Context, in GetUserProfileParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetUserProfile, in)
}

// GetUsersDNDStatusParams holds input parameters for [Client.GetUsersDNDStatus] (SLACK_GET_USER_DND_STATUS).
type GetUsersDNDStatusParams struct {
	// Users: Comma-separated list of users to fetch Do Not Disturb status for.
	Users string `json:"users"`
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
}

// GetUsersDNDStatus executes SLACK_GET_USER_DND_STATUS (Get team DND status).
func (c *Client) GetUsersDNDStatus(ctx context.Context, in GetUsersDNDStatusParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Users) == "" {
		return ToolResult{}, nil, errors.New("slack: users is required")
	}
	return c.execute(ctx, SlugGetUsersDNDStatus, in)
}

// GetWorkspaceSettingsParams holds input parameters for [Client.GetWorkspaceSettings] (SLACK_GET_WORKSPACE_SETTINGS).
type GetWorkspaceSettingsParams struct {
	// TeamID: The unique identifier of the Slack team (workspace) for which to fetch settings.
	TeamID string `json:"team_id"`
}

// GetWorkspaceSettings executes SLACK_GET_WORKSPACE_SETTINGS (Fetch workspace settings information).
func (c *Client) GetWorkspaceSettings(ctx context.Context, in GetWorkspaceSettingsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TeamID) == "" {
		return ToolResult{}, nil, errors.New("slack: team_id is required")
	}
	return c.execute(ctx, SlugGetWorkspaceSettings, in)
}

// InviteUserToWorkspaceParams holds input parameters for [Client.InviteUserToWorkspace] (SLACK_INVITE_USER_TO_WORKSPACE).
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

// InviteUserToWorkspace executes SLACK_INVITE_USER_TO_WORKSPACE (Invite user to workspace).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) InviteUserToWorkspace(ctx context.Context, in InviteUserToWorkspaceParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Email) == "" {
		return ToolResult{}, nil, errors.New("slack: email is required")
	}
	if strings.TrimSpace(in.TeamID) == "" {
		return ToolResult{}, nil, errors.New("slack: team_id is required")
	}
	if strings.TrimSpace(in.ChannelIDs) == "" {
		return ToolResult{}, nil, errors.New("slack: channel_ids is required")
	}
	return c.execute(ctx, SlugInviteUserToWorkspace, in)
}

// InviteUsersToChannelParams holds input parameters for [Client.InviteUsersToChannel] (SLACK_INVITE_USERS_TO_A_SLACK_CHANNEL).
type InviteUsersToChannelParams struct {
	// Force: When set to true and multiple user IDs are provided, continue inviting the valid ones while disregarding invalid IDs.
	Force *bool `json:"force,omitzero"`
	// Users: Comma-separated string of valid Slack User IDs to invite.
	Users string `json:"users,omitzero"`
	// Channel: ID of the public or private Slack channel to invite users to; must be an existing channel.
	Channel string `json:"channel,omitzero"`
}

// InviteUsersToChannel executes SLACK_INVITE_USERS_TO_A_SLACK_CHANNEL (Invite users to a Slack channel).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) InviteUsersToChannel(ctx context.Context, in InviteUsersToChannelParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugInviteUsersToChannel, in)
}

// InviteUsersToEnterpriseChannelParams holds input parameters for [Client.InviteUsersToEnterpriseChannel] (SLACK_INVITE_USER_TO_CHANNEL).
type InviteUsersToEnterpriseChannelParams struct {
	// UserIDs: A comma-separated string of Slack User IDs to invite to the channel.
	UserIDs string `json:"user_ids"`
	// ChannelID: The ID of the public or private Slack channel to which users will be invited.
	ChannelID string `json:"channel_id"`
}

// InviteUsersToEnterpriseChannel executes SLACK_INVITE_USER_TO_CHANNEL (Invite users to channel).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) InviteUsersToEnterpriseChannel(ctx context.Context, in InviteUsersToEnterpriseChannelParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UserIDs) == "" {
		return ToolResult{}, nil, errors.New("slack: user_ids is required")
	}
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("slack: channel_id is required")
	}
	return c.execute(ctx, SlugInviteUsersToEnterpriseChannel, in)
}

// JoinConversationParams holds input parameters for [Client.JoinConversation] (SLACK_JOIN_AN_EXISTING_CONVERSATION).
type JoinConversationParams struct {
	// Channel: ID of the Slack conversation (public channel, private channel, or multi-person direct message) to join.
	Channel string `json:"channel"`
}

// JoinConversation executes SLACK_JOIN_AN_EXISTING_CONVERSATION (Join conversation by channel id).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) JoinConversation(ctx context.Context, in JoinConversationParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Channel) == "" {
		return ToolResult{}, nil, errors.New("slack: channel is required")
	}
	return c.execute(ctx, SlugJoinConversation, in)
}

// LeaveConversationParams holds input parameters for [Client.LeaveConversation] (SLACK_LEAVE_CONVERSATION).
type LeaveConversationParams struct {
	// Channel: ID of the conversation to leave (e.g., C1234567890).
	Channel string `json:"channel"`
}

// LeaveConversation executes SLACK_LEAVE_CONVERSATION (Leave conversation channel).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) LeaveConversation(ctx context.Context, in LeaveConversationParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Channel) == "" {
		return ToolResult{}, nil, errors.New("slack: channel is required")
	}
	return c.execute(ctx, SlugLeaveConversation, in)
}

// LeaveConversationLegacyParams holds input parameters for [Client.LeaveConversationLegacy] (SLACK_LEAVE_A_CONVERSATION).
type LeaveConversationLegacyParams struct {
	// Channel: ID of the conversation to leave (e.g., C1234567890).
	Channel string `json:"channel"`
}

// LeaveConversationLegacy executes SLACK_LEAVE_A_CONVERSATION (Leave conversation channel).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) LeaveConversationLegacy(ctx context.Context, in LeaveConversationLegacyParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Channel) == "" {
		return ToolResult{}, nil, errors.New("slack: channel is required")
	}
	return c.execute(ctx, SlugLeaveConversationLegacy, in)
}

// ListAdminAppRequestsParams holds input parameters for [Client.ListAdminAppRequests] (SLACK_LIST_ADMIN_APPS_REQUESTS).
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

// ListAdminAppRequests executes SLACK_LIST_ADMIN_APPS_REQUESTS (List app requests).
func (c *Client) ListAdminAppRequests(ctx context.Context, in ListAdminAppRequestsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListAdminAppRequests, in)
}

// ListAdminEmojisParams holds input parameters for [Client.ListAdminEmojis] (SLACK_LIST_ADMIN_EMOJI).
type ListAdminEmojisParams struct {
	// Limit: Maximum number of items to return.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Pagination cursor from response_metadata.next_cursor of a previous response.
	Cursor string `json:"cursor,omitzero"`
}

// ListAdminEmojis executes SLACK_LIST_ADMIN_EMOJI (List admin emoji).
func (c *Client) ListAdminEmojis(ctx context.Context, in ListAdminEmojisParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListAdminEmojis, in)
}

// ListAllChannelsParams holds input parameters for [Client.ListAllChannels] (SLACK_LIST_ALL_CHANNELS).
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

// ListAllChannels executes SLACK_LIST_ALL_CHANNELS (List all channels).
func (c *Client) ListAllChannels(ctx context.Context, in ListAllChannelsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListAllChannels, in)
}

// ListAllUsersParams holds input parameters for [Client.ListAllUsers] (SLACK_LIST_ALL_USERS).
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

// ListAllUsers executes SLACK_LIST_ALL_USERS (List all users).
func (c *Client) ListAllUsers(ctx context.Context, in ListAllUsersParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListAllUsers, in)
}

// ListApprovedAdminAppsParams holds input parameters for [Client.ListApprovedAdminApps] (SLACK_LIST_ADMIN_APPS_APPROVED).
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

// ListApprovedAdminApps executes SLACK_LIST_ADMIN_APPS_APPROVED (List approved apps).
func (c *Client) ListApprovedAdminApps(ctx context.Context, in ListApprovedAdminAppsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListApprovedAdminApps, in)
}

// ListApprovedInviteRequestsParams holds input parameters for [Client.ListApprovedInviteRequests] (SLACK_LIST_APPROVED_WORKSPACE_INVITE_REQUESTS).
type ListApprovedInviteRequestsParams struct {
	// Limit: The number of results that will be returned by the API on each invocation.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Value of the `next_cursor` field sent as part of the previous API response.
	Cursor string `json:"cursor,omitzero"`
	// TeamID: ID for the workspace where the invite requests were made.
	TeamID string `json:"team_id,omitzero"`
}

// ListApprovedInviteRequests executes SLACK_LIST_APPROVED_WORKSPACE_INVITE_REQUESTS (List approved workspace invite requests).
func (c *Client) ListApprovedInviteRequests(ctx context.Context, in ListApprovedInviteRequestsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListApprovedInviteRequests, in)
}

// ListAuthTeamsParams holds input parameters for [Client.ListAuthTeams] (SLACK_LIST_AUTH_TEAMS).
type ListAuthTeamsParams struct {
	// Limit: The maximum number of items to return.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Paginate through collections of data by setting the cursor parameter to a next_cursor attribute returned by a previous request's...
	Cursor string `json:"cursor,omitzero"`
	// IncludeIcon: When true, the response returns URIs to the avatar images that represent each workspace.
	IncludeIcon *bool `json:"include_icon,omitzero"`
}

// ListAuthTeams executes SLACK_LIST_AUTH_TEAMS (List authorized teams).
func (c *Client) ListAuthTeams(ctx context.Context, in ListAuthTeamsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListAuthTeams, in)
}

// ListAvailableWorkspacesParams holds input parameters for [Client.ListAvailableWorkspaces] (SLACK_LIST_AVAILABLE_WORKSPACES).
type ListAvailableWorkspacesParams struct {
	// User: Slack user ID whose Enterprise Grid workspace memberships should be matched against the bot-authorized workspaces, such as U0123456789...
	User string `json:"user"`
	// Cursor: Pagination cursor from response_metadata.next_cursor of a previous response.
	Cursor string `json:"cursor,omitzero"`
}

// ListAvailableWorkspaces executes SLACK_LIST_AVAILABLE_WORKSPACES (List available workspaces).
func (c *Client) ListAvailableWorkspaces(ctx context.Context, in ListAvailableWorkspacesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.User) == "" {
		return ToolResult{}, nil, errors.New("slack: user is required")
	}
	return c.execute(ctx, SlugListAvailableWorkspaces, in)
}

// ListCanvasesLegacyParams holds input parameters for [Client.ListCanvasesLegacy] (SLACK_LIST_CANVASES).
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

// ListCanvasesLegacy executes SLACK_LIST_CANVASES (List Slack Canvases (Deprecated)).
//
// Deprecated: Marked deprecated in the Composio Slack toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) ListCanvasesLegacy(ctx context.Context, in ListCanvasesLegacyParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListCanvasesLegacy, in)
}

// ListChannelBookmarksParams holds input parameters for [Client.ListChannelBookmarks] (SLACK_LIST_CHANNEL_BOOKMARKS).
type ListChannelBookmarksParams struct {
	// ChannelID: Slack channel ID whose bookmarks should be listed.
	ChannelID string `json:"channel_id"`
}

// ListChannelBookmarks executes SLACK_LIST_CHANNEL_BOOKMARKS (List channel bookmarks).
func (c *Client) ListChannelBookmarks(ctx context.Context, in ListChannelBookmarksParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("slack: channel_id is required")
	}
	return c.execute(ctx, SlugListChannelBookmarks, in)
}

// ListChannelIDPGroupsParams holds input parameters for [Client.ListChannelIDPGroups] (SLACK_LIST_IDP_GROUPS_LINKED_TO_CHANNEL).
type ListChannelIDPGroupsParams struct {
	// TeamID: The workspace where the channel exists.
	TeamID string `json:"team_id,omitzero"`
	// ChannelID: The channel ID to list IDP groups for.
	ChannelID string `json:"channel_id"`
}

// ListChannelIDPGroups executes SLACK_LIST_IDP_GROUPS_LINKED_TO_CHANNEL (List IDP groups linked to channel).
func (c *Client) ListChannelIDPGroups(ctx context.Context, in ListChannelIDPGroupsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("slack: channel_id is required")
	}
	return c.execute(ctx, SlugListChannelIDPGroups, in)
}

// ListConversationMembersParams holds input parameters for [Client.ListConversationMembers] (SLACK_RETRIEVE_CONVERSATION_MEMBERS_LIST).
type ListConversationMembersParams struct {
	// Limit: The maximum number of members to return per page.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Pagination cursor value for fetching specific pages of results.
	Cursor string `json:"cursor,omitzero"`
	// Channel: ID of the conversation (public channel, private channel, direct message, or multi-person direct message) for which to retrieve the...
	Channel string `json:"channel,omitzero"`
}

// ListConversationMembers executes SLACK_RETRIEVE_CONVERSATION_MEMBERS_LIST (Get conversation members).
func (c *Client) ListConversationMembers(ctx context.Context, in ListConversationMembersParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListConversationMembers, in)
}

// ListConversationsParams holds input parameters for [Client.ListConversations] (SLACK_LIST_CONVERSATIONS).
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

// ListConversations executes SLACK_LIST_CONVERSATIONS (List conversations).
func (c *Client) ListConversations(ctx context.Context, in ListConversationsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListConversations, in)
}

// ListCustomEmojisParams holds input parameters for [Client.ListCustomEmojis] (SLACK_LIST_CUSTOM_EMOJIS).
type ListCustomEmojisParams struct {
	// IncludeCategories: Include a list of categories for Unicode emoji and the emoji in each category.
	IncludeCategories *bool `json:"include_categories,omitzero"`
}

// ListCustomEmojis executes SLACK_LIST_CUSTOM_EMOJIS (List team custom emojis).
func (c *Client) ListCustomEmojis(ctx context.Context, in ListCustomEmojisParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListCustomEmojis, in)
}

// ListDeniedInviteRequestsParams holds input parameters for [Client.ListDeniedInviteRequests] (SLACK_LIST_DENIED_WORKSPACE_INVITE_REQUESTS).
type ListDeniedInviteRequestsParams struct {
	// Limit: The number of results that will be returned by the API on each invocation.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Value of the next_cursor field sent as part of the previous API response for pagination.
	Cursor string `json:"cursor,omitzero"`
	// TeamID: ID for the workspace where the invite requests were made.
	TeamID string `json:"team_id,omitzero"`
}

// ListDeniedInviteRequests executes SLACK_LIST_DENIED_WORKSPACE_INVITE_REQUESTS (List denied workspace invite requests).
func (c *Client) ListDeniedInviteRequests(ctx context.Context, in ListDeniedInviteRequestsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListDeniedInviteRequests, in)
}

// ListEnterpriseTeamsParams holds input parameters for [Client.ListEnterpriseTeams] (SLACK_LIST_ENTERPRISE_TEAMS).
type ListEnterpriseTeamsParams struct {
	// Limit: The maximum number of items to return per page.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Set cursor to next_cursor returned by the previous call to list items in the next page.
	Cursor string `json:"cursor,omitzero"`
}

// ListEnterpriseTeams executes SLACK_LIST_ENTERPRISE_TEAMS (List Enterprise teams).
func (c *Client) ListEnterpriseTeams(ctx context.Context, in ListEnterpriseTeamsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListEnterpriseTeams, in)
}

// ListFilesParams holds input parameters for [Client.ListFiles] (SLACK_LIST_FILES_WITH_FILTERS_IN_SLACK).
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

// ListFiles executes SLACK_LIST_FILES_WITH_FILTERS_IN_SLACK (List Slack files).
func (c *Client) ListFiles(ctx context.Context, in ListFilesParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListFiles, in)
}

// ListPendingInviteRequestsParams holds input parameters for [Client.ListPendingInviteRequests] (SLACK_LIST_PENDING_WORKSPACE_INVITE_REQUESTS).
type ListPendingInviteRequestsParams struct {
	// Limit: The number of results that will be returned by the API on each invocation.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Value of the `next_cursor` field sent as part of the previous API response.
	Cursor string `json:"cursor,omitzero"`
	// TeamID: ID for the workspace where the invite requests were made.
	TeamID string `json:"team_id,omitzero"`
}

// ListPendingInviteRequests executes SLACK_LIST_PENDING_WORKSPACE_INVITE_REQUESTS (List pending workspace invite requests).
func (c *Client) ListPendingInviteRequests(ctx context.Context, in ListPendingInviteRequestsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListPendingInviteRequests, in)
}

// ListPinnedItemsParams holds input parameters for [Client.ListPinnedItems] (SLACK_LIST_PINNED_ITEMS).
type ListPinnedItemsParams struct {
	// Channel: The ID of the channel to retrieve pinned items from.
	Channel string `json:"channel"`
}

// ListPinnedItems executes SLACK_LIST_PINNED_ITEMS (List pinned items in a channel).
func (c *Client) ListPinnedItems(ctx context.Context, in ListPinnedItemsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Channel) == "" {
		return ToolResult{}, nil, errors.New("slack: channel is required")
	}
	return c.execute(ctx, SlugListPinnedItems, in)
}

// ListRemindersParams holds input parameters for [Client.ListReminders] (SLACK_LIST_REMINDERS).
type ListRemindersParams struct {
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
}

// ListReminders executes SLACK_LIST_REMINDERS (List reminders).
func (c *Client) ListReminders(ctx context.Context, in ListRemindersParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListReminders, in)
}

// ListRemoteFilesParams holds input parameters for [Client.ListRemoteFiles] (SLACK_LIST_REMOTE_FILES).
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

// ListRemoteFiles executes SLACK_LIST_REMOTE_FILES (List remote files).
func (c *Client) ListRemoteFiles(ctx context.Context, in ListRemoteFilesParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListRemoteFiles, in)
}

// ListRestrictedAdminAppsParams holds input parameters for [Client.ListRestrictedAdminApps] (SLACK_LIST_RESTRICTED_APPS).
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

// ListRestrictedAdminApps executes SLACK_LIST_RESTRICTED_APPS (List Restricted Apps).
func (c *Client) ListRestrictedAdminApps(ctx context.Context, in ListRestrictedAdminAppsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListRestrictedAdminApps, in)
}

// ListScheduledMessagesParams holds input parameters for [Client.ListScheduledMessages] (SLACK_LIST_SCHEDULED_MESSAGES).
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

// ListScheduledMessages executes SLACK_LIST_SCHEDULED_MESSAGES (List scheduled messages).
func (c *Client) ListScheduledMessages(ctx context.Context, in ListScheduledMessagesParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListScheduledMessages, in)
}

// ListSlackListItemsParams holds input parameters for [Client.ListSlackListItems] (SLACK_LIST_SLACK_LIST_ITEMS).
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

// ListSlackListItems executes SLACK_LIST_SLACK_LIST_ITEMS (List Slack List items).
func (c *Client) ListSlackListItems(ctx context.Context, in ListSlackListItemsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ListID) == "" {
		return ToolResult{}, nil, errors.New("slack: list_id is required")
	}
	return c.execute(ctx, SlugListSlackListItems, in)
}

// ListStarredItemsParams holds input parameters for [Client.ListStarredItems] (SLACK_LIST_STARRED_ITEMS).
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

// ListStarredItems executes SLACK_LIST_STARRED_ITEMS (List starred items).
func (c *Client) ListStarredItems(ctx context.Context, in ListStarredItemsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListStarredItems, in)
}

// ListUnreadChannelMessagesParams holds input parameters for [Client.ListUnreadChannelMessages] (SLACK_LIST_UNREAD_CHANNEL_MESSAGES).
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

// ListUnreadChannelMessages executes SLACK_LIST_UNREAD_CHANNEL_MESSAGES (List unread channel messages).
func (c *Client) ListUnreadChannelMessages(ctx context.Context, in ListUnreadChannelMessagesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Channel) == "" {
		return ToolResult{}, nil, errors.New("slack: channel is required")
	}
	return c.execute(ctx, SlugListUnreadChannelMessages, in)
}

// ListUserGroupMembersParams holds input parameters for [Client.ListUserGroupMembers] (SLACK_LIST_USER_GROUP_MEMBERS).
type ListUserGroupMembersParams struct {
	// TeamID: ID of the Slack workspace (team) to operate on, e.g.
	TeamID string `json:"team_id,omitzero"`
	// Usergroup: The encoded ID of the User Group to list users from.
	Usergroup string `json:"usergroup"`
	// IncludeDisabled: Set to `true` to include users from disabled user groups.
	IncludeDisabled *bool `json:"include_disabled,omitzero"`
}

// ListUserGroupMembers executes SLACK_LIST_USER_GROUP_MEMBERS (List all users in a user group).
func (c *Client) ListUserGroupMembers(ctx context.Context, in ListUserGroupMembersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Usergroup) == "" {
		return ToolResult{}, nil, errors.New("slack: usergroup is required")
	}
	return c.execute(ctx, SlugListUserGroupMembers, in)
}

// ListUserGroupsParams holds input parameters for [Client.ListUserGroups] (SLACK_LIST_USER_GROUPS).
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

// ListUserGroups executes SLACK_LIST_USER_GROUPS (List user groups).
func (c *Client) ListUserGroups(ctx context.Context, in ListUserGroupsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListUserGroups, in)
}

// ListUserReactionsParams holds input parameters for [Client.ListUserReactions] (SLACK_LIST_USER_REACTIONS).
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

// ListUserReactions executes SLACK_LIST_USER_REACTIONS (List user reactions).
func (c *Client) ListUserReactions(ctx context.Context, in ListUserReactionsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListUserReactions, in)
}

// ListWorkspaceAdminsParams holds input parameters for [Client.ListWorkspaceAdmins] (SLACK_LIST_WORKSPACE_ADMINS).
type ListWorkspaceAdminsParams struct {
	// Limit: The maximum number of items to return per page.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Pagination cursor for fetching subsequent pages.
	Cursor string `json:"cursor,omitzero"`
	// TeamID: The ID of the workspace to list admins for.
	TeamID string `json:"team_id"`
}

// ListWorkspaceAdmins executes SLACK_LIST_WORKSPACE_ADMINS (List workspace admins).
func (c *Client) ListWorkspaceAdmins(ctx context.Context, in ListWorkspaceAdminsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TeamID) == "" {
		return ToolResult{}, nil, errors.New("slack: team_id is required")
	}
	return c.execute(ctx, SlugListWorkspaceAdmins, in)
}

// ListWorkspaceOwnersParams holds input parameters for [Client.ListWorkspaceOwners] (SLACK_LIST_WORKSPACE_OWNERS).
type ListWorkspaceOwnersParams struct {
	// Limit: The maximum number of items to return.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Set cursor to next_cursor returned by the previous call to list items in the next page.
	Cursor string `json:"cursor,omitzero"`
	// TeamID: The workspace ID to list owners for.
	TeamID string `json:"team_id"`
}

// ListWorkspaceOwners executes SLACK_LIST_WORKSPACE_OWNERS (List workspace owners).
func (c *Client) ListWorkspaceOwners(ctx context.Context, in ListWorkspaceOwnersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TeamID) == "" {
		return ToolResult{}, nil, errors.New("slack: team_id is required")
	}
	return c.execute(ctx, SlugListWorkspaceOwners, in)
}

// ListWorkspaceUsersParams holds input parameters for [Client.ListWorkspaceUsers] (SLACK_LIST_WORKSPACE_USERS).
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

// ListWorkspaceUsers executes SLACK_LIST_WORKSPACE_USERS (List admin users).
func (c *Client) ListWorkspaceUsers(ctx context.Context, in ListWorkspaceUsersParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListWorkspaceUsers, in)
}

// LookupCanvasSectionsParams holds input parameters for [Client.LookupCanvasSections] (SLACK_LOOKUP_CANVAS_SECTIONS).
type LookupCanvasSectionsParams struct {
	// Criteria: Search criteria to find sections.
	Criteria json.RawMessage `json:"criteria"`
	// CanvasID: The unique identifier of the canvas to lookup sections in.
	CanvasID string `json:"canvas_id"`
}

// LookupCanvasSections executes SLACK_LOOKUP_CANVAS_SECTIONS (Lookup Canvas Sections).
func (c *Client) LookupCanvasSections(ctx context.Context, in LookupCanvasSectionsParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.Criteria); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("slack: criteria is required")
	}
	if strings.TrimSpace(in.CanvasID) == "" {
		return ToolResult{}, nil, errors.New("slack: canvas_id is required")
	}
	return c.execute(ctx, SlugLookupCanvasSections, in)
}

// OpenDMParams holds input parameters for [Client.OpenDM] (SLACK_OPEN_DM).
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

// OpenDM executes SLACK_OPEN_DM (Open DM).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) OpenDM(ctx context.Context, in OpenDMParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugOpenDM, in)
}

// PinItemParams holds input parameters for [Client.PinItem] (SLACK_PIN_ITEM).
type PinItemParams struct {
	// Channel: The ID of the channel where the message will be pinned.
	Channel string `json:"channel"`
	// Timestamp: Timestamp of the message to pin, in ‘epoch_time.microseconds’ format (e.g., ‘1624464000.000200’).
	Timestamp string `json:"timestamp"`
}

// PinItem executes SLACK_PIN_ITEM (Pin an item to a channel).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) PinItem(ctx context.Context, in PinItemParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Channel) == "" {
		return ToolResult{}, nil, errors.New("slack: channel is required")
	}
	if strings.TrimSpace(in.Timestamp) == "" {
		return ToolResult{}, nil, errors.New("slack: timestamp is required")
	}
	return c.execute(ctx, SlugPinItem, in)
}

// RTMConnectParams holds input parameters for [Client.RTMConnect] (SLACK_RTM_CONNECT).
type RTMConnectParams struct {
	// PresenceSub: Only deliver presence events when requested by subscription.
	PresenceSub *bool `json:"presence_sub,omitzero"`
	// BatchPresenceAware: Batch presence deliveries via subscription.
	BatchPresenceAware *bool `json:"batch_presence_aware,omitzero"`
}

// RTMConnect executes SLACK_RTM_CONNECT (Start RTM session).
func (c *Client) RTMConnect(ctx context.Context, in RTMConnectParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugRTMConnect, in)
}

// RTMStartLegacyParams holds input parameters for [Client.RTMStartLegacy] (SLACK_RTM_START).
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

// RTMStartLegacy executes SLACK_RTM_START (Start RTM session).
//
// Deprecated: Marked deprecated in the Composio Slack toolkit documentation. Prefer [Client.RTMConnect].
func (c *Client) RTMStartLegacy(ctx context.Context, in RTMStartLegacyParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugRTMStartLegacy, in)
}

// ReadAuditLogsParams holds input parameters for [Client.ReadAuditLogs] (SLACK_READ_AUDIT_LOGS).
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

// ReadAuditLogs executes SLACK_READ_AUDIT_LOGS (Read Audit Logs).
func (c *Client) ReadAuditLogs(ctx context.Context, in ReadAuditLogsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugReadAuditLogs, in)
}

// RemoveCallParticipantsParams holds input parameters for [Client.RemoveCallParticipants] (SLACK_REMOVE_CALL_PARTICIPANTS).
type RemoveCallParticipantsParams struct {
	// ID: ID of the call returned by the add method.
	ID string `json:"id"`
	// Users: The list of users to remove as participants in the call.
	Users string `json:"users"`
}

// RemoveCallParticipants executes SLACK_REMOVE_CALL_PARTICIPANTS (Remove call participants).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) RemoveCallParticipants(ctx context.Context, in RemoveCallParticipantsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("slack: id is required")
	}
	if strings.TrimSpace(in.Users) == "" {
		return ToolResult{}, nil, errors.New("slack: users is required")
	}
	return c.execute(ctx, SlugRemoveCallParticipants, in)
}

// RemoveEmojiParams holds input parameters for [Client.RemoveEmoji] (SLACK_REMOVE_EMOJI).
type RemoveEmojiParams struct {
	// Name: The name of the emoji to be removed.
	Name string `json:"name"`
}

// RemoveEmoji executes SLACK_REMOVE_EMOJI (Remove emoji).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) RemoveEmoji(ctx context.Context, in RemoveEmojiParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("slack: name is required")
	}
	return c.execute(ctx, SlugRemoveEmoji, in)
}

// RemoveReactionParams holds input parameters for [Client.RemoveReaction] (SLACK_REMOVE_REACTION_FROM_ITEM).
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

// RemoveReaction executes SLACK_REMOVE_REACTION_FROM_ITEM (Remove reaction from item).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) RemoveReaction(ctx context.Context, in RemoveReactionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("slack: name is required")
	}
	return c.execute(ctx, SlugRemoveReaction, in)
}

// RemoveRemoteFileParams holds input parameters for [Client.RemoveRemoteFile] (SLACK_REMOVE_REMOTE_FILE).
type RemoveRemoteFileParams struct {
	// File: Slack-specific file ID.
	File string `json:"file,omitzero"`
	// Token: Authentication token.
	Token string `json:"token,omitzero"`
	// ExternalID: Creator-defined, globally unique ID (GUID) for the file.
	ExternalID string `json:"external_id,omitzero"`
}

// RemoveRemoteFile executes SLACK_REMOVE_REMOTE_FILE (Remove remote file).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) RemoveRemoteFile(ctx context.Context, in RemoveRemoteFileParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugRemoveRemoteFile, in)
}

// RemoveStarParams holds input parameters for [Client.RemoveStar] (SLACK_REMOVE_STAR).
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

// RemoveStar executes SLACK_REMOVE_STAR (Remove a star from an item).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) RemoveStar(ctx context.Context, in RemoveStarParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugRemoveStar, in)
}

// RemoveUserFromConversationParams holds input parameters for [Client.RemoveUserFromConversation] (SLACK_REMOVE_USER_FROM_CONVERSATION).
type RemoveUserFromConversationParams struct {
	// User: The ID of the user to be removed from the conversation.
	User string `json:"user,omitzero"`
	// Channel: ID of the conversation (channel) to remove the user from.
	Channel string `json:"channel,omitzero"`
}

// RemoveUserFromConversation executes SLACK_REMOVE_USER_FROM_CONVERSATION (Remove user from conversation).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) RemoveUserFromConversation(ctx context.Context, in RemoveUserFromConversationParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugRemoveUserFromConversation, in)
}

// RemoveUserFromWorkspaceParams holds input parameters for [Client.RemoveUserFromWorkspace] (SLACK_REMOVE_USER_FROM_WORKSPACE).
type RemoveUserFromWorkspaceParams struct {
	// TeamID: The ID of the workspace (e.g., T1234567890) from which to remove the user.
	TeamID string `json:"team_id"`
	// UserID: The ID of the user to remove from the workspace.
	UserID string `json:"user_id"`
}

// RemoveUserFromWorkspace executes SLACK_REMOVE_USER_FROM_WORKSPACE (Remove user from workspace).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) RemoveUserFromWorkspace(ctx context.Context, in RemoveUserFromWorkspaceParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TeamID) == "" {
		return ToolResult{}, nil, errors.New("slack: team_id is required")
	}
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("slack: user_id is required")
	}
	return c.execute(ctx, SlugRemoveUserFromWorkspace, in)
}

// RenameConversationParams holds input parameters for [Client.RenameConversation] (SLACK_RENAME_CONVERSATION).
type RenameConversationParams struct {
	// Name: New name for the conversation.
	Name string `json:"name,omitzero"`
	// Channel: ID of the conversation (channel) to rename.
	Channel string `json:"channel,omitzero"`
}

// RenameConversation executes SLACK_RENAME_CONVERSATION (Rename a conversation).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) RenameConversation(ctx context.Context, in RenameConversationParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugRenameConversation, in)
}

// RenameEmojiParams holds input parameters for [Client.RenameEmoji] (SLACK_RENAME_EMOJI).
type RenameEmojiParams struct {
	// Name: Current name of the custom emoji to be renamed.
	Name string `json:"name"`
	// NewName: Desired new name for the custom emoji.
	NewName string `json:"new_name"`
}

// RenameEmoji executes SLACK_RENAME_EMOJI (Rename an emoji).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) RenameEmoji(ctx context.Context, in RenameEmojiParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("slack: name is required")
	}
	if strings.TrimSpace(in.NewName) == "" {
		return ToolResult{}, nil, errors.New("slack: new_name is required")
	}
	return c.execute(ctx, SlugRenameEmoji, in)
}

// ReserveFileUploadParams holds input parameters for [Client.ReserveFileUpload] (SLACK_RESERVE_FILE_UPLOAD).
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

// ReserveFileUpload executes SLACK_RESERVE_FILE_UPLOAD (Reserve Slack file upload).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) ReserveFileUpload(ctx context.Context, in ReserveFileUploadParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Filename) == "" {
		return ToolResult{}, nil, errors.New("slack: filename is required")
	}
	return c.execute(ctx, SlugReserveFileUpload, in)
}

// ResetUserSessionsParams holds input parameters for [Client.ResetUserSessions] (SLACK_RESET_USER_SESSIONS).
type ResetUserSessionsParams struct {
	// UserID: The ID of the user to wipe sessions for (e.g., U1234567890).
	UserID string `json:"user_id"`
	// WebOnly: Only expire web sessions.
	WebOnly *bool `json:"web_only,omitzero"`
	// MobileOnly: Only expire mobile sessions.
	MobileOnly *bool `json:"mobile_only,omitzero"`
}

// ResetUserSessions executes SLACK_RESET_USER_SESSIONS (Reset user sessions).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) ResetUserSessions(ctx context.Context, in ResetUserSessionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("slack: user_id is required")
	}
	return c.execute(ctx, SlugResetUserSessions, in)
}

// RestrictAppInstallationParams holds input parameters for [Client.RestrictAppInstallation] (SLACK_RESTRICT_APP_INSTALLATION).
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

// RestrictAppInstallation executes SLACK_RESTRICT_APP_INSTALLATION (Restrict app installation).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) RestrictAppInstallation(ctx context.Context, in RestrictAppInstallationParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugRestrictAppInstallation, in)
}

// RevokeFilePublicSharingParams holds input parameters for [Client.RevokeFilePublicSharing] (SLACK_REVOKE_FILE_PUBLIC_SHARING).
type RevokeFilePublicSharingParams struct {
	// File: The ID of the file for which to revoke the public URL.
	File string `json:"file"`
}

// RevokeFilePublicSharing executes SLACK_REVOKE_FILE_PUBLIC_SHARING (Revoke a file's public url).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) RevokeFilePublicSharing(ctx context.Context, in RevokeFilePublicSharingParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.File) == "" {
		return ToolResult{}, nil, errors.New("slack: file is required")
	}
	return c.execute(ctx, SlugRevokeFilePublicSharing, in)
}

// ScheduleMessageParams holds input parameters for [Client.ScheduleMessage] (SLACK_SCHEDULE_MESSAGE).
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

// ScheduleMessage executes SLACK_SCHEDULE_MESSAGE (Schedule message).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) ScheduleMessage(ctx context.Context, in ScheduleMessageParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugScheduleMessage, in)
}

// SearchAllParams holds input parameters for [Client.SearchAll] (SLACK_SEARCH_ALL).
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

// SearchAll executes SLACK_SEARCH_ALL (Search all content).
func (c *Client) SearchAll(ctx context.Context, in SearchAllParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Query) == "" {
		return ToolResult{}, nil, errors.New("slack: query is required")
	}
	return c.execute(ctx, SlugSearchAll, in)
}

// SearchContextParams holds input parameters for [Client.SearchContext] (SLACK_ASSISTANT_SEARCH_CONTEXT).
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

// SearchContext executes SLACK_ASSISTANT_SEARCH_CONTEXT (Real-time search).
func (c *Client) SearchContext(ctx context.Context, in SearchContextParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Query) == "" {
		return ToolResult{}, nil, errors.New("slack: query is required")
	}
	return c.execute(ctx, SlugSearchContext, in)
}

// SearchEnterpriseChannelsParams holds input parameters for [Client.SearchEnterpriseChannels] (SLACK_ADMIN_CONVERSATIONS_SEARCH).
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

// SearchEnterpriseChannels executes SLACK_ADMIN_CONVERSATIONS_SEARCH (Search for channels in Enterprise organization).
func (c *Client) SearchEnterpriseChannels(ctx context.Context, in SearchEnterpriseChannelsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugSearchEnterpriseChannels, in)
}

// SearchFilesParams holds input parameters for [Client.SearchFiles] (SLACK_SEARCH_FILES).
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

// SearchFiles executes SLACK_SEARCH_FILES (Search Slack files).
func (c *Client) SearchFiles(ctx context.Context, in SearchFilesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Query) == "" {
		return ToolResult{}, nil, errors.New("slack: query is required")
	}
	return c.execute(ctx, SlugSearchFiles, in)
}

// SearchMessagesParams holds input parameters for [Client.SearchMessages] (SLACK_SEARCH_MESSAGES).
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

// SearchMessages executes SLACK_SEARCH_MESSAGES (Search messages).
func (c *Client) SearchMessages(ctx context.Context, in SearchMessagesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Query) == "" {
		return ToolResult{}, nil, errors.New("slack: query is required")
	}
	return c.execute(ctx, SlugSearchMessages, in)
}

// SendEphemeralMessageParams holds input parameters for [Client.SendEphemeralMessage] (SLACK_SEND_EPHEMERAL_MESSAGE).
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

// SendEphemeralMessage executes SLACK_SEND_EPHEMERAL_MESSAGE (Send ephemeral message).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) SendEphemeralMessage(ctx context.Context, in SendEphemeralMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.User) == "" {
		return ToolResult{}, nil, errors.New("slack: user is required")
	}
	if strings.TrimSpace(in.Channel) == "" {
		return ToolResult{}, nil, errors.New("slack: channel is required")
	}
	return c.execute(ctx, SlugSendEphemeralMessage, in)
}

// SendMeMessageParams holds input parameters for [Client.SendMeMessage] (SLACK_SEND_ME_MESSAGE).
type SendMeMessageParams struct {
	// Text: Content of the 'me message', displayed as an action performed by the user (e.g., if text is 'is feeling happy', it appears as '*User is...
	Text string `json:"text,omitzero"`
	// Channel: Specifies the target channel by its public ID (e.g., 'C1234567890'), private group ID, IM channel ID, or name (e.g., '#general',...
	Channel string `json:"channel,omitzero"`
}

// SendMeMessage executes SLACK_SEND_ME_MESSAGE (Share a me message in a channel).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) SendMeMessage(ctx context.Context, in SendMeMessageParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugSendMeMessage, in)
}

// SendMessageParams holds input parameters for [Client.SendMessage] (SLACK_SEND_MESSAGE).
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

// SendMessage executes SLACK_SEND_MESSAGE (Send message).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) SendMessage(ctx context.Context, in SendMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Channel) == "" {
		return ToolResult{}, nil, errors.New("slack: channel is required")
	}
	return c.execute(ctx, SlugSendMessage, in)
}

// SendMessageLegacyParams holds input parameters for [Client.SendMessageLegacy] (SLACK_CHAT_POST_MESSAGE).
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

// SendMessageLegacy executes SLACK_CHAT_POST_MESSAGE (Send message).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
//
// Deprecated: Marked deprecated in the Composio Slack toolkit documentation. Prefer [Client.SendMessage].
func (c *Client) SendMessageLegacy(ctx context.Context, in SendMessageLegacyParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Channel) == "" {
		return ToolResult{}, nil, errors.New("slack: channel is required")
	}
	return c.execute(ctx, SlugSendMessageLegacy, in)
}

// SetAdminUserParams holds input parameters for [Client.SetAdminUser] (SLACK_SET_ADMIN_USER).
type SetAdminUserParams struct {
	// TeamID: The ID of the workspace (e.g., T1234567890) where the user will be set as admin.
	TeamID string `json:"team_id"`
	// UserID: The ID of the user (e.g., U1234567890) to designate as an admin.
	UserID string `json:"user_id"`
}

// SetAdminUser executes SLACK_SET_ADMIN_USER (Set admin user).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) SetAdminUser(ctx context.Context, in SetAdminUserParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TeamID) == "" {
		return ToolResult{}, nil, errors.New("slack: team_id is required")
	}
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("slack: user_id is required")
	}
	return c.execute(ctx, SlugSetAdminUser, in)
}

// SetCanvasAccessParams holds input parameters for [Client.SetCanvasAccess] (SLACK_SET_CANVAS_ACCESS).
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

// SetCanvasAccess executes SLACK_SET_CANVAS_ACCESS (Set canvas access).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SetCanvasAccess(ctx context.Context, in SetCanvasAccessParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CanvasID) == "" {
		return ToolResult{}, nil, errors.New("slack: canvas_id is required")
	}
	if strings.TrimSpace(in.AccessLevel) == "" {
		return ToolResult{}, nil, errors.New("slack: access_level is required")
	}
	return c.execute(ctx, SlugSetCanvasAccess, in)
}

// SetChannelWorkspacesParams holds input parameters for [Client.SetChannelWorkspaces] (SLACK_SET_WORKSPACES_FOR_CHANNEL).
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

// SetChannelWorkspaces executes SLACK_SET_WORKSPACES_FOR_CHANNEL (Set workspaces for channel).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SetChannelWorkspaces(ctx context.Context, in SetChannelWorkspacesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("slack: channel_id is required")
	}
	return c.execute(ctx, SlugSetChannelWorkspaces, in)
}

// SetConversationPrefsParams holds input parameters for [Client.SetConversationPrefs] (SLACK_SET_CONVERSATION_PREFS).
type SetConversationPrefsParams struct {
	// Prefs: The prefs for this channel in a stringified JSON format.
	Prefs string `json:"prefs"`
	// ChannelID: The channel to set the prefs for.
	ChannelID string `json:"channel_id"`
}

// SetConversationPrefs executes SLACK_SET_CONVERSATION_PREFS (Set conversation preferences).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SetConversationPrefs(ctx context.Context, in SetConversationPrefsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Prefs) == "" {
		return ToolResult{}, nil, errors.New("slack: prefs is required")
	}
	if strings.TrimSpace(in.ChannelID) == "" {
		return ToolResult{}, nil, errors.New("slack: channel_id is required")
	}
	return c.execute(ctx, SlugSetConversationPrefs, in)
}

// SetConversationPurposeParams holds input parameters for [Client.SetConversationPurpose] (SLACK_SET_CONVERSATION_PURPOSE).
type SetConversationPurposeParams struct {
	// Channel: The ID of the conversation (channel, direct message, or group message) to set the purpose for.
	Channel string `json:"channel,omitzero"`
	// Purpose: The new purpose for the conversation.
	Purpose string `json:"purpose,omitzero"`
}

// SetConversationPurpose executes SLACK_SET_CONVERSATION_PURPOSE (Set a conversation's purpose).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SetConversationPurpose(ctx context.Context, in SetConversationPurposeParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugSetConversationPurpose, in)
}

// SetConversationTopicParams holds input parameters for [Client.SetConversationTopic] (SLACK_SET_THE_TOPIC_OF_A_CONVERSATION).
type SetConversationTopicParams struct {
	// Topic: The new topic for the conversation.
	Topic string `json:"topic,omitzero"`
	// Channel: The ID of the public channel, private channel, direct message, or multi-person direct message conversation for which the topic will be set.
	Channel string `json:"channel,omitzero"`
}

// SetConversationTopic executes SLACK_SET_THE_TOPIC_OF_A_CONVERSATION (Set conversation topic).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SetConversationTopic(ctx context.Context, in SetConversationTopicParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugSetConversationTopic, in)
}

// SetDNDDurationParams holds input parameters for [Client.SetDNDDuration] (SLACK_SET_DND_DURATION).
type SetDNDDurationParams struct {
	// NumMinutes: Number of minutes, from now, to snooze until.
	NumMinutes string `json:"num_minutes"`
}

// SetDNDDuration executes SLACK_SET_DND_DURATION (Set DND duration).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SetDNDDuration(ctx context.Context, in SetDNDDurationParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.NumMinutes) == "" {
		return ToolResult{}, nil, errors.New("slack: num_minutes is required")
	}
	return c.execute(ctx, SlugSetDNDDuration, in)
}

// SetDefaultChannelsParams holds input parameters for [Client.SetDefaultChannels] (SLACK_SET_DEFAULT_CHANNELS).
type SetDefaultChannelsParams struct {
	// TeamID: ID for the workspace to set the default channel for.
	TeamID string `json:"team_id"`
	// ChannelIDs: A list of channel IDs to set as default channels.
	ChannelIDs json.RawMessage `json:"channel_ids"`
}

// SetDefaultChannels executes SLACK_SET_DEFAULT_CHANNELS (Set default channels).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SetDefaultChannels(ctx context.Context, in SetDefaultChannelsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TeamID) == "" {
		return ToolResult{}, nil, errors.New("slack: team_id is required")
	}
	if raw := bytes.TrimSpace(in.ChannelIDs); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("slack: channel_ids is required")
	}
	return c.execute(ctx, SlugSetDefaultChannels, in)
}

// SetProfilePhotoParams holds input parameters for [Client.SetProfilePhoto] (SLACK_SET_PROFILE_PHOTO).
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

// SetProfilePhoto executes SLACK_SET_PROFILE_PHOTO (Set profile photo).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SetProfilePhoto(ctx context.Context, in SetProfilePhotoParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.Image); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("slack: image is required")
	}
	return c.execute(ctx, SlugSetProfilePhoto, in)
}

// SetReadCursorParams holds input parameters for [Client.SetReadCursor] (SLACK_SET_READ_CURSOR_IN_A_CONVERSATION).
type SetReadCursorParams struct {
	// Ts: The timestamp of the message to mark as the most recently read.
	Ts string `json:"ts,omitzero"`
	// Channel: The ID of the public channel, private channel, or direct message to set the read cursor for.
	Channel string `json:"channel,omitzero"`
}

// SetReadCursor executes SLACK_SET_READ_CURSOR_IN_A_CONVERSATION (Set conversation read cursor).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SetReadCursor(ctx context.Context, in SetReadCursorParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugSetReadCursor, in)
}

// SetSlackListAccessParams holds input parameters for [Client.SetSlackListAccess] (SLACK_SET_SLACK_LIST_ACCESS).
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

// SetSlackListAccess executes SLACK_SET_SLACK_LIST_ACCESS (Set Slack List access).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SetSlackListAccess(ctx context.Context, in SetSlackListAccessParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ListID) == "" {
		return ToolResult{}, nil, errors.New("slack: list_id is required")
	}
	if strings.TrimSpace(in.AccessLevel) == "" {
		return ToolResult{}, nil, errors.New("slack: access_level is required")
	}
	return c.execute(ctx, SlugSetSlackListAccess, in)
}

// SetStatusLegacyParams holds input parameters for [Client.SetStatusLegacy] (SLACK_SET_STATUS).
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

// SetStatusLegacy executes SLACK_SET_STATUS (Set Slack user profile information).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SetStatusLegacy(ctx context.Context, in SetStatusLegacyParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugSetStatusLegacy, in)
}

// SetUserActiveLegacyParams holds input parameters for [Client.SetUserActiveLegacy] (SLACK_SET_USER_ACTIVE).
type SetUserActiveLegacyParams struct {
}

// SetUserActiveLegacy executes SLACK_SET_USER_ACTIVE (Mark user as active).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Slack toolkit documentation. Prefer [Client.SetUserPresence].
func (c *Client) SetUserActiveLegacy(ctx context.Context, in SetUserActiveLegacyParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugSetUserActiveLegacy, in)
}

// SetUserPresenceParams holds input parameters for [Client.SetUserPresence] (SLACK_SET_USER_PRESENCE).
type SetUserPresenceParams struct {
	// Presence: The presence state to set for the user.
	Presence string `json:"presence"`
}

// SetUserPresence executes SLACK_SET_USER_PRESENCE (Set user presence).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SetUserPresence(ctx context.Context, in SetUserPresenceParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Presence) == "" {
		return ToolResult{}, nil, errors.New("slack: presence is required")
	}
	return c.execute(ctx, SlugSetUserPresence, in)
}

// SetUserPresenceLegacyParams holds input parameters for [Client.SetUserPresenceLegacy] (SLACK_MANUALLY_SET_USER_PRESENCE).
type SetUserPresenceLegacyParams struct {
	// Presence: The presence state to set for the user.
	Presence string `json:"presence"`
}

// SetUserPresenceLegacy executes SLACK_MANUALLY_SET_USER_PRESENCE (Set user presence).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SetUserPresenceLegacy(ctx context.Context, in SetUserPresenceLegacyParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Presence) == "" {
		return ToolResult{}, nil, errors.New("slack: presence is required")
	}
	return c.execute(ctx, SlugSetUserPresenceLegacy, in)
}

// SetUserProfileParams holds input parameters for [Client.SetUserProfile] (SLACK_SET_USER_PROFILE).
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

// SetUserProfile executes SLACK_SET_USER_PROFILE (Set Slack user profile information).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SetUserProfile(ctx context.Context, in SetUserProfileParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugSetUserProfile, in)
}

// SetWorkspaceDescriptionParams holds input parameters for [Client.SetWorkspaceDescription] (SLACK_SET_WORKSPACE_DESCRIPTION).
type SetWorkspaceDescriptionParams struct {
	// TeamID: ID for the workspace to set the description for.
	TeamID string `json:"team_id"`
	// Description: The new description for the workspace.
	Description string `json:"description"`
}

// SetWorkspaceDescription executes SLACK_SET_WORKSPACE_DESCRIPTION (Set workspace description).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SetWorkspaceDescription(ctx context.Context, in SetWorkspaceDescriptionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TeamID) == "" {
		return ToolResult{}, nil, errors.New("slack: team_id is required")
	}
	if strings.TrimSpace(in.Description) == "" {
		return ToolResult{}, nil, errors.New("slack: description is required")
	}
	return c.execute(ctx, SlugSetWorkspaceDescription, in)
}

// SetWorkspaceIconParams holds input parameters for [Client.SetWorkspaceIcon] (SLACK_SET_WORKSPACE_ICON).
type SetWorkspaceIconParams struct {
	// TeamID: ID of the workspace to set the icon for.
	TeamID string `json:"team_id"`
	// ImageURL: Publicly accessible URL of the image to set as the workspace icon.
	ImageURL string `json:"image_url"`
}

// SetWorkspaceIcon executes SLACK_SET_WORKSPACE_ICON (Set workspace icon).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SetWorkspaceIcon(ctx context.Context, in SetWorkspaceIconParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TeamID) == "" {
		return ToolResult{}, nil, errors.New("slack: team_id is required")
	}
	if strings.TrimSpace(in.ImageURL) == "" {
		return ToolResult{}, nil, errors.New("slack: image_url is required")
	}
	return c.execute(ctx, SlugSetWorkspaceIcon, in)
}

// SetWorkspaceNameParams holds input parameters for [Client.SetWorkspaceName] (SLACK_SET_WORKSPACE_NAME).
type SetWorkspaceNameParams struct {
	// Name: The new name of the workspace.
	Name string `json:"name"`
	// TeamID: ID for the workspace to set the name for.
	TeamID string `json:"team_id"`
}

// SetWorkspaceName executes SLACK_SET_WORKSPACE_NAME (Set workspace name).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SetWorkspaceName(ctx context.Context, in SetWorkspaceNameParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("slack: name is required")
	}
	if strings.TrimSpace(in.TeamID) == "" {
		return ToolResult{}, nil, errors.New("slack: team_id is required")
	}
	return c.execute(ctx, SlugSetWorkspaceName, in)
}

// SetWorkspaceOwnerParams holds input parameters for [Client.SetWorkspaceOwner] (SLACK_SET_WORKSPACE_OWNER).
type SetWorkspaceOwnerParams struct {
	// TeamID: The ID of the workspace or organization (e.g., T1234567890).
	TeamID string `json:"team_id"`
	// UserID: The ID of the user to promote to workspace owner (e.g., U1234567890).
	UserID string `json:"user_id"`
}

// SetWorkspaceOwner executes SLACK_SET_WORKSPACE_OWNER (Set workspace owner).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) SetWorkspaceOwner(ctx context.Context, in SetWorkspaceOwnerParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TeamID) == "" {
		return ToolResult{}, nil, errors.New("slack: team_id is required")
	}
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("slack: user_id is required")
	}
	return c.execute(ctx, SlugSetWorkspaceOwner, in)
}

// ShareRemoteFileParams holds input parameters for [Client.ShareRemoteFile] (SLACK_SHARE_REMOTE_FILE).
type ShareRemoteFileParams struct {
	// File: The unique ID of the remote file registered with Slack.
	File string `json:"file,omitzero"`
	// Channels: A comma-separated list of channel IDs where the remote file will be shared.
	Channels string `json:"channels"`
	// ExternalID: The globally unique identifier (GUID) for the remote file, as provided by the app that registered it with Slack.
	ExternalID string `json:"external_id,omitzero"`
}

// ShareRemoteFile executes SLACK_SHARE_REMOTE_FILE (Share a remote file in channels).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) ShareRemoteFile(ctx context.Context, in ShareRemoteFileParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Channels) == "" {
		return ToolResult{}, nil, errors.New("slack: channels is required")
	}
	return c.execute(ctx, SlugShareRemoteFile, in)
}

// StartCallParams holds input parameters for [Client.StartCall] (SLACK_START_CALL).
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

// StartCall executes SLACK_START_CALL (Start call).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) StartCall(ctx context.Context, in StartCallParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.JoinURL) == "" {
		return ToolResult{}, nil, errors.New("slack: join_url is required")
	}
	if strings.TrimSpace(in.ExternalUniqueID) == "" {
		return ToolResult{}, nil, errors.New("slack: external_unique_id is required")
	}
	return c.execute(ctx, SlugStartCall, in)
}

// TestAuthParams holds input parameters for [Client.TestAuth] (SLACK_TEST_AUTH).
type TestAuthParams struct {
}

// TestAuth executes SLACK_TEST_AUTH (Test authentication).
func (c *Client) TestAuth(ctx context.Context, in TestAuthParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugTestAuth, in)
}

// UnarchiveChannelParams holds input parameters for [Client.UnarchiveChannel] (SLACK_UNARCHIVE_CHANNEL).
type UnarchiveChannelParams struct {
	// Channel: ID of conversation to unarchive.
	Channel string `json:"channel"`
}

// UnarchiveChannel executes SLACK_UNARCHIVE_CHANNEL (Unarchive channel).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UnarchiveChannel(ctx context.Context, in UnarchiveChannelParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Channel) == "" {
		return ToolResult{}, nil, errors.New("slack: channel is required")
	}
	return c.execute(ctx, SlugUnarchiveChannel, in)
}

// UnpinItemParams holds input parameters for [Client.UnpinItem] (SLACK_UNPIN_ITEM).
type UnpinItemParams struct {
	// Channel: The ID of the channel where the message is pinned (e.g., a public channel, private channel, or direct message).
	Channel string `json:"channel"`
	// Timestamp: Timestamp of the message to unpin.
	Timestamp string `json:"timestamp"`
}

// UnpinItem executes SLACK_UNPIN_ITEM (Unpin message from channel).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UnpinItem(ctx context.Context, in UnpinItemParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Channel) == "" {
		return ToolResult{}, nil, errors.New("slack: channel is required")
	}
	if strings.TrimSpace(in.Timestamp) == "" {
		return ToolResult{}, nil, errors.New("slack: timestamp is required")
	}
	return c.execute(ctx, SlugUnpinItem, in)
}

// UpdateCallInfoParams holds input parameters for [Client.UpdateCallInfo] (SLACK_UPDATE_CALL_INFO).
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

// UpdateCallInfo executes SLACK_UPDATE_CALL_INFO (Update call information).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateCallInfo(ctx context.Context, in UpdateCallInfoParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("slack: id is required")
	}
	return c.execute(ctx, SlugUpdateCallInfo, in)
}

// UpdateMessageParams holds input parameters for [Client.UpdateMessage] (SLACK_UPDATES_A_SLACK_MESSAGE).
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

// UpdateMessage executes SLACK_UPDATES_A_SLACK_MESSAGE (Update a Slack message).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateMessage(ctx context.Context, in UpdateMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Ts) == "" {
		return ToolResult{}, nil, errors.New("slack: ts is required")
	}
	if strings.TrimSpace(in.Channel) == "" {
		return ToolResult{}, nil, errors.New("slack: channel is required")
	}
	return c.execute(ctx, SlugUpdateMessage, in)
}

// UpdateRemoteFileParams holds input parameters for [Client.UpdateRemoteFile] (SLACK_UPDATE_REMOTE_FILE).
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

// UpdateRemoteFile executes SLACK_UPDATE_REMOTE_FILE (Update an existing remote file).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateRemoteFile(ctx context.Context, in UpdateRemoteFileParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugUpdateRemoteFile, in)
}

// UpdateSlackListParams holds input parameters for [Client.UpdateSlackList] (SLACK_UPDATE_SLACK_LIST).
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

// UpdateSlackList executes SLACK_UPDATE_SLACK_LIST (Update Slack List).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateSlackList(ctx context.Context, in UpdateSlackListParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("slack: id is required")
	}
	return c.execute(ctx, SlugUpdateSlackList, in)
}

// UpdateSlackListItemParams holds input parameters for [Client.UpdateSlackListItem] (SLACK_UPDATE_SLACK_LIST_ITEM).
type UpdateSlackListItemParams struct {
	// Cells: The cells to write.
	Cells []json.RawMessage `json:"cells"`
	// ListID: ID of the Slack List that contains the row(s) to update, e.g.
	ListID string `json:"list_id"`
}

// UpdateSlackListItem executes SLACK_UPDATE_SLACK_LIST_ITEM (Update Slack List item).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateSlackListItem(ctx context.Context, in UpdateSlackListItemParams) (ToolResult, *composio.Response, error) {
	if in.Cells == nil {
		return ToolResult{}, nil, errors.New("slack: cells is required")
	}
	if strings.TrimSpace(in.ListID) == "" {
		return ToolResult{}, nil, errors.New("slack: list_id is required")
	}
	return c.execute(ctx, SlugUpdateSlackListItem, in)
}

// UpdateUserGroupParams holds input parameters for [Client.UpdateUserGroup] (SLACK_UPDATE_USER_GROUP).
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

// UpdateUserGroup executes SLACK_UPDATE_USER_GROUP (Update Slack user group).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateUserGroup(ctx context.Context, in UpdateUserGroupParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Usergroup) == "" {
		return ToolResult{}, nil, errors.New("slack: usergroup is required")
	}
	return c.execute(ctx, SlugUpdateUserGroup, in)
}

// UpdateUserGroupMembersParams holds input parameters for [Client.UpdateUserGroupMembers] (SLACK_UPDATE_USER_GROUP_MEMBERS).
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

// UpdateUserGroupMembers executes SLACK_UPDATE_USER_GROUP_MEMBERS (Update user group members).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateUserGroupMembers(ctx context.Context, in UpdateUserGroupMembersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Users) == "" {
		return ToolResult{}, nil, errors.New("slack: users is required")
	}
	if strings.TrimSpace(in.Usergroup) == "" {
		return ToolResult{}, nil, errors.New("slack: usergroup is required")
	}
	return c.execute(ctx, SlugUpdateUserGroupMembers, in)
}

// UploadFileParams holds input parameters for [Client.UploadFile] (SLACK_UPLOAD_OR_CREATE_A_FILE_IN_SLACK).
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

// UploadFile executes SLACK_UPLOAD_OR_CREATE_A_FILE_IN_SLACK (Upload or create a file in Slack).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) UploadFile(ctx context.Context, in UploadFileParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugUploadFile, in)
}

// WhoAmIParams holds input parameters for [Client.WhoAmI] (SLACK_WHO_AM_I).
type WhoAmIParams struct {
}

// WhoAmI executes SLACK_WHO_AM_I (Who Am I).
func (c *Client) WhoAmI(ctx context.Context, in WhoAmIParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugWhoAmI, in)
}
