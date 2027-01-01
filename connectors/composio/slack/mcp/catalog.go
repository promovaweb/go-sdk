package slackmcp

// CatalogStatus classifies how an exported *slack.Client method is handled by slackmcp.
type CatalogStatus string

const (
	// StatusExposed indicates the SDK method is exposed directly by an MCP tool.
	StatusExposed CatalogStatus = "exposed"
	// StatusExcluded indicates the SDK method is intentionally not exposed as an MCP tool.
	StatusExcluded CatalogStatus = "excluded"
)

// CatalogEntry records the MCP mapping or objective exclusion reason for one
// exported *slack.Client API or helper method.
type CatalogEntry struct {
	// SDKMethod is the qualified method name on *slack.Client (for example, "Client.WhoAmI").
	SDKMethod string
	// Status is StatusExposed or StatusExcluded.
	Status CatalogStatus
	// ToolName is the full prefixed MCP tool name when Status == StatusExposed.
	ToolName string
	// Group is the tool group name when Status == StatusExposed.
	Group string
	// Reason explains why the method is excluded when Status == StatusExcluded.
	Reason string
}

// OperationCatalog returns an exhaustive catalog covering every exported API
// and helper method on *slack.Client. Verified against *slack.Client by
// mcptest.AssertCatalogContract.
func OperationCatalog() []CatalogEntry {
	return []CatalogEntry{
		// Default read-only tools.
		{SDKMethod: "Client.WhoAmI", Status: StatusExposed, ToolName: "slack_get_workspace_user", Group: GroupDefault},
		{SDKMethod: "Client.ListAllChannels", Status: StatusExposed, ToolName: "slack_list_channels", Group: GroupDefault},
		{SDKMethod: "Client.GetConversationInfo", Status: StatusExposed, ToolName: "slack_get_channel_info", Group: GroupDefault},
		{SDKMethod: "Client.ListUnreadChannelMessages", Status: StatusExposed, ToolName: "slack_get_unread_messages", Group: GroupDefault},
		{SDKMethod: "Client.GetUnreadMessagesFromUser", Status: StatusExposed, ToolName: "slack_get_unread_from_user", Group: GroupDefault},
		{SDKMethod: "Client.SearchMessages", Status: StatusExposed, ToolName: "slack_search_messages", Group: GroupDefault},
		{SDKMethod: "Client.FetchConversationHistory", Status: StatusExposed, ToolName: "slack_get_conversation_history", Group: GroupDefault},
		{SDKMethod: "Client.FetchThreadReplies", Status: StatusExposed, ToolName: "slack_get_thread_replies", Group: GroupDefault},
		{SDKMethod: "Client.ListAllUsers", Status: StatusExposed, ToolName: "slack_list_users", Group: GroupDefault},

		// Optional write tools (WithWrite).
		{SDKMethod: "Client.AddReaction", Status: StatusExposed, ToolName: "slack_add_reaction", Group: GroupWrite},
		{SDKMethod: "Client.RemoveReaction", Status: StatusExposed, ToolName: "slack_remove_reaction", Group: GroupWrite},
		{SDKMethod: "Client.UpdateMessage", Status: StatusExposed, ToolName: "slack_update_message", Group: GroupWrite},

		// Isolated send tools (WithSendMessage).
		{SDKMethod: "Client.WriteMessage", Status: StatusExposed, ToolName: "slack_send_message", Group: GroupSend},
		{SDKMethod: "Client.ReplyThread", Status: StatusExposed, ToolName: "slack_reply_thread", Group: GroupSend},

		// Isolated delete tool (WithDeleteMessage).
		{SDKMethod: "Client.DeleteMessage", Status: StatusExposed, ToolName: "slack_delete_message", Group: GroupDelete},

		// Isolated invite tool (WithInviteUsers).
		{SDKMethod: "Client.InviteUsersToChannel", Status: StatusExposed, ToolName: "slack_invite_users", Group: GroupInvite},
		{SDKMethod: "Client.GetUserInfo", Status: StatusExposed, ToolName: "slack_invite_users", Group: GroupInvite},

		// Redundant or legacy message/channel/search/thread methods covered by canonical tools.
		{SDKMethod: "Client.SendMessage", Status: StatusExcluded, Reason: "Covered by slack_send_message via WriteMessage, which enforces broadcast mention guards."},
		{SDKMethod: "Client.SendMessageLegacy", Status: StatusExcluded, Reason: "Legacy chat.postMessage wrapper superseded by slack_send_message."},
		{SDKMethod: "Client.SendEphemeralMessage", Status: StatusExcluded, Reason: "Ephemeral messages are transient UI prompts outside the curated MCP workflow."},
		{SDKMethod: "Client.SendMeMessage", Status: StatusExcluded, Reason: "Legacy /me formatted post superseded by slack_send_message."},
		{SDKMethod: "Client.ScheduleMessage", Status: StatusExcluded, Reason: "Scheduled posting is out of scope for the curated Slack MCP profile."},
		{SDKMethod: "Client.SchedulePost", Status: StatusExcluded, Reason: "Scheduled posting helper is out of scope for the curated Slack MCP profile."},
		{SDKMethod: "Client.ListScheduledMessages", Status: StatusExcluded, Reason: "Scheduled message management is out of scope for the curated Slack MCP profile."},
		{SDKMethod: "Client.DeleteScheduledMessage", Status: StatusExcluded, Reason: "Scheduled message deletion is out of scope for the curated Slack MCP profile."},
		{SDKMethod: "Client.ReadThread", Status: StatusExcluded, Reason: "Full-thread helper superseded by paginated slack_get_thread_replies."},
		{SDKMethod: "Client.FindMessages", Status: StatusExcluded, Reason: "Search helper superseded by paginated slack_search_messages."},
		{SDKMethod: "Client.FindChannels", Status: StatusExcluded, Reason: "Redundant channel listing superseded by slack_list_channels."},
		{SDKMethod: "Client.ListConversations", Status: StatusExcluded, Reason: "Redundant conversation listing superseded by slack_list_channels."},
		{SDKMethod: "Client.FindUsers", Status: StatusExcluded, Reason: "Redundant user lookup superseded by slack_list_users."},
		{SDKMethod: "Client.FindUserByEmail", Status: StatusExcluded, Reason: "Email-based user lookup is omitted to avoid exposing personal email addresses to agents."},
		{SDKMethod: "Client.ListConversationMembers", Status: StatusExcluded, Reason: "Bulk channel member enumeration is omitted to keep the default profile compact."},
		{SDKMethod: "Client.GetMessagePermalink", Status: StatusExcluded, Reason: "Permalinks are already returned in search results and message lookups."},
		{SDKMethod: "Client.SearchAll", Status: StatusExcluded, Reason: "Combined file and message search is superseded by slack_search_messages."},
		{SDKMethod: "Client.SearchContext", Status: StatusExcluded, Reason: "Assistant context search is superseded by slack_search_messages."},
		{SDKMethod: "Client.GetSearchCapabilities", Status: StatusExcluded, Reason: "Assistant search capability metadata is not needed in the curated profile."},
		{SDKMethod: "Client.FetchItemReactions", Status: StatusExcluded, Reason: "Reaction listing is outside the core unread/search/conversation workflow."},
		{SDKMethod: "Client.ListUserReactions", Status: StatusExcluded, Reason: "Per-user reaction history is outside the curated MCP workflow."},
		{SDKMethod: "Client.SetReadCursor", Status: StatusExcluded, Reason: "Mutating read cursors alters unread state for the human user."},
		{SDKMethod: "Client.OpenDM", Status: StatusExcluded, Reason: "Opening DMs programmatically is omitted to keep outbound messaging scoped to explicit channel IDs."},
		{SDKMethod: "Client.CloseDM", Status: StatusExcluded, Reason: "Closing DMs alters the human user's sidebar state."},

		// Channel lifecycle and settings (high-impact administrative actions).
		{SDKMethod: "Client.CreateChannel", Status: StatusExcluded, Reason: "Creating workspace channels is an administrative action outside the curated MCP profile."},
		{SDKMethod: "Client.ArchiveConversation", Status: StatusExcluded, Reason: "Archiving channels disrupts team communication and is excluded from the MCP profile."},
		{SDKMethod: "Client.UnarchiveChannel", Status: StatusExcluded, Reason: "Unarchiving channels is an administrative action outside the curated MCP profile."},
		{SDKMethod: "Client.DeleteChannel", Status: StatusExcluded, Reason: "Permanent channel deletion is a destructive administrative action excluded from the MCP profile."},
		{SDKMethod: "Client.ConvertChannelToPrivate", Status: StatusExcluded, Reason: "Changing channel visibility is an irreversible administrative action excluded from the MCP profile."},
		{SDKMethod: "Client.RenameConversation", Status: StatusExcluded, Reason: "Renaming channels is an administrative action outside the curated MCP profile."},
		{SDKMethod: "Client.JoinConversation", Status: StatusExcluded, Reason: "Joining channels alters workspace membership and is excluded from the MCP profile."},
		{SDKMethod: "Client.LeaveConversation", Status: StatusExcluded, Reason: "Leaving channels alters workspace membership and is excluded from the MCP profile."},
		{SDKMethod: "Client.LeaveConversationLegacy", Status: StatusExcluded, Reason: "Legacy channel leave endpoint excluded from the MCP profile."},
		{SDKMethod: "Client.RemoveUserFromConversation", Status: StatusExcluded, Reason: "Kicking users from channels is an administrative moderation action excluded from the MCP profile."},
		{SDKMethod: "Client.SetConversationPurpose", Status: StatusExcluded, Reason: "Modifying channel purpose is outside the curated MCP profile."},
		{SDKMethod: "Client.SetConversationTopic", Status: StatusExcluded, Reason: "Modifying channel topic is outside the curated MCP profile."},
		{SDKMethod: "Client.SetConversationPrefs", Status: StatusExcluded, Reason: "Modifying Enterprise channel preferences is an administrative action excluded from the MCP profile."},
		{SDKMethod: "Client.GetChannelPreferences", Status: StatusExcluded, Reason: "Enterprise channel preference inspection is outside the curated MCP profile."},
		{SDKMethod: "Client.SetChannelWorkspaces", Status: StatusExcluded, Reason: "Enterprise Grid channel-workspace mapping is an administrative action excluded from the MCP profile."},
		{SDKMethod: "Client.GetChannelWorkspaceConnections", Status: StatusExcluded, Reason: "Enterprise Grid workspace connection inspection is outside the curated MCP profile."},
		{SDKMethod: "Client.ListChannelIDPGroups", Status: StatusExcluded, Reason: "Enterprise IDP group listing is an administrative action excluded from the MCP profile."},

		// Pins, stars, bookmarks, and reminders.
		{SDKMethod: "Client.PinItem", Status: StatusExcluded, Reason: "Pin management is outside the core messaging profile."},
		{SDKMethod: "Client.UnpinItem", Status: StatusExcluded, Reason: "Pin management is outside the core messaging profile."},
		{SDKMethod: "Client.ListPinnedItems", Status: StatusExcluded, Reason: "Pin listing is outside the core unread/search/conversation profile."},
		{SDKMethod: "Client.AddStar", Status: StatusExcluded, Reason: "Starred items are deprecated in Slack and outside the MCP profile."},
		{SDKMethod: "Client.RemoveStar", Status: StatusExcluded, Reason: "Starred items are deprecated in Slack and outside the MCP profile."},
		{SDKMethod: "Client.ListStarredItems", Status: StatusExcluded, Reason: "Starred items are deprecated in Slack and outside the MCP profile."},
		{SDKMethod: "Client.AddChannelBookmark", Status: StatusExcluded, Reason: "Bookmark management is outside the curated MCP profile."},
		{SDKMethod: "Client.ListChannelBookmarks", Status: StatusExcluded, Reason: "Bookmark listing is outside the curated MCP profile."},
		{SDKMethod: "Client.CreateReminder", Status: StatusExcluded, Reason: "Reminder management is outside the curated MCP profile."},
		{SDKMethod: "Client.DeleteReminder", Status: StatusExcluded, Reason: "Reminder management is outside the curated MCP profile."},
		{SDKMethod: "Client.GetReminder", Status: StatusExcluded, Reason: "Reminder management is outside the curated MCP profile."},
		{SDKMethod: "Client.ListReminders", Status: StatusExcluded, Reason: "Reminder management is outside the curated MCP profile."},

		// Files and remote files (binary transfer and public sharing risks).
		{SDKMethod: "Client.ListFiles", Status: StatusExcluded, Reason: "File listing is outside the core conversation profile."},
		{SDKMethod: "Client.SearchFiles", Status: StatusExcluded, Reason: "File search is outside the core conversation profile."},
		{SDKMethod: "Client.GetFileInfo", Status: StatusExcluded, Reason: "File metadata inspection is outside the core conversation profile."},
		{SDKMethod: "Client.DownloadFile", Status: StatusExcluded, Reason: "Binary file download is outside the text-oriented MCP profile."},
		{SDKMethod: "Client.DownloadTo", Status: StatusExcluded, Reason: "Binary streaming download (which may require public file exposure) is excluded from the MCP profile."},
		{SDKMethod: "Client.UploadFile", Status: StatusExcluded, Reason: "Binary file upload is outside the text-oriented MCP profile."},
		{SDKMethod: "Client.UploadStream", Status: StatusExcluded, Reason: "Binary stream upload is outside the text-oriented MCP profile."},
		{SDKMethod: "Client.ReserveFileUpload", Status: StatusExcluded, Reason: "Low-level upload URL reservation is excluded because upload URLs are sensitive."},
		{SDKMethod: "Client.CompleteExternalFileUpload", Status: StatusExcluded, Reason: "Low-level upload completion is excluded from the MCP profile."},
		{SDKMethod: "Client.DeleteFile", Status: StatusExcluded, Reason: "Permanent file deletion is excluded from the MCP profile."},
		{SDKMethod: "Client.DeleteFileComment", Status: StatusExcluded, Reason: "File comment deletion is excluded from the MCP profile."},
		{SDKMethod: "Client.EnableFilePublicSharing", Status: StatusExcluded, Reason: "Exposing private Slack files publicly on the internet is excluded for security."},
		{SDKMethod: "Client.RevokeFilePublicSharing", Status: StatusExcluded, Reason: "Public file sharing management is excluded alongside EnableFilePublicSharing."},
		{SDKMethod: "Client.AddRemoteFile", Status: StatusExcluded, Reason: "Remote file registration is outside the curated MCP profile."},
		{SDKMethod: "Client.GetRemoteFile", Status: StatusExcluded, Reason: "Remote file inspection is outside the curated MCP profile."},
		{SDKMethod: "Client.ListRemoteFiles", Status: StatusExcluded, Reason: "Remote file listing is outside the curated MCP profile."},
		{SDKMethod: "Client.UpdateRemoteFile", Status: StatusExcluded, Reason: "Remote file updates are outside the curated MCP profile."},
		{SDKMethod: "Client.RemoveRemoteFile", Status: StatusExcluded, Reason: "Remote file removal is outside the curated MCP profile."},
		{SDKMethod: "Client.ShareRemoteFile", Status: StatusExcluded, Reason: "Remote file sharing is outside the curated MCP profile."},

		// Canvases and Slack Lists.
		{SDKMethod: "Client.CreateCanvas", Status: StatusExcluded, Reason: "Slack Canvas authoring is outside the curated messaging MCP profile."},
		{SDKMethod: "Client.CreateChannelCanvas", Status: StatusExcluded, Reason: "Slack Canvas authoring is outside the curated messaging MCP profile."},
		{SDKMethod: "Client.EditCanvas", Status: StatusExcluded, Reason: "Slack Canvas editing is outside the curated messaging MCP profile."},
		{SDKMethod: "Client.DeleteCanvas", Status: StatusExcluded, Reason: "Slack Canvas deletion is outside the curated messaging MCP profile."},
		{SDKMethod: "Client.GetCanvasContent", Status: StatusExcluded, Reason: "Slack Canvas inspection is outside the curated messaging MCP profile."},
		{SDKMethod: "Client.GetCanvasLegacy", Status: StatusExcluded, Reason: "Legacy Slack Canvas endpoint is excluded from the MCP profile."},
		{SDKMethod: "Client.ListCanvasesLegacy", Status: StatusExcluded, Reason: "Legacy Slack Canvas listing is excluded from the MCP profile."},
		{SDKMethod: "Client.LookupCanvasSections", Status: StatusExcluded, Reason: "Slack Canvas section lookup is outside the curated messaging MCP profile."},
		{SDKMethod: "Client.SetCanvasAccess", Status: StatusExcluded, Reason: "Changing Canvas permissions is an access-control action excluded from the MCP profile."},
		{SDKMethod: "Client.CreateSlackList", Status: StatusExcluded, Reason: "Slack Lists management is outside the curated messaging MCP profile."},
		{SDKMethod: "Client.UpdateSlackList", Status: StatusExcluded, Reason: "Slack Lists management is outside the curated messaging MCP profile."},
		{SDKMethod: "Client.CreateSlackListItem", Status: StatusExcluded, Reason: "Slack Lists management is outside the curated messaging MCP profile."},
		{SDKMethod: "Client.GetSlackListItem", Status: StatusExcluded, Reason: "Slack Lists management is outside the curated messaging MCP profile."},
		{SDKMethod: "Client.ListSlackListItems", Status: StatusExcluded, Reason: "Slack Lists management is outside the curated messaging MCP profile."},
		{SDKMethod: "Client.UpdateSlackListItem", Status: StatusExcluded, Reason: "Slack Lists management is outside the curated messaging MCP profile."},
		{SDKMethod: "Client.DeleteSlackListItem", Status: StatusExcluded, Reason: "Slack Lists deletion is outside the curated messaging MCP profile."},
		{SDKMethod: "Client.DeleteMultipleSlackListItems", Status: StatusExcluded, Reason: "Bulk Slack Lists deletion is outside the curated messaging MCP profile."},
		{SDKMethod: "Client.SetSlackListAccess", Status: StatusExcluded, Reason: "Changing Slack List permissions is an access-control action excluded from the MCP profile."},
		{SDKMethod: "Client.DeleteSlackListAccess", Status: StatusExcluded, Reason: "Changing Slack List permissions is an access-control action excluded from the MCP profile."},

		// Calls, DND, presence, profile, and user groups.
		{SDKMethod: "Client.StartCall", Status: StatusExcluded, Reason: "Call lifecycle management is outside the curated messaging MCP profile."},
		{SDKMethod: "Client.EndCall", Status: StatusExcluded, Reason: "Call lifecycle management is outside the curated messaging MCP profile."},
		{SDKMethod: "Client.GetCallInfo", Status: StatusExcluded, Reason: "Call metadata inspection is outside the curated messaging MCP profile."},
		{SDKMethod: "Client.UpdateCallInfo", Status: StatusExcluded, Reason: "Call metadata updates are outside the curated messaging MCP profile."},
		{SDKMethod: "Client.AddCallParticipants", Status: StatusExcluded, Reason: "Call participant management is outside the curated messaging MCP profile."},
		{SDKMethod: "Client.RemoveCallParticipants", Status: StatusExcluded, Reason: "Call participant management is outside the curated messaging MCP profile."},
		{SDKMethod: "Client.GetUserDNDStatus", Status: StatusExcluded, Reason: "Do-Not-Disturb status is outside the curated messaging MCP profile."},
		{SDKMethod: "Client.GetUsersDNDStatus", Status: StatusExcluded, Reason: "Bulk Do-Not-Disturb status is outside the curated messaging MCP profile."},
		{SDKMethod: "Client.SetDNDDuration", Status: StatusExcluded, Reason: "Modifying user Do-Not-Disturb settings is outside the curated MCP profile."},
		{SDKMethod: "Client.EndDND", Status: StatusExcluded, Reason: "Modifying user Do-Not-Disturb settings is outside the curated MCP profile."},
		{SDKMethod: "Client.EndSnooze", Status: StatusExcluded, Reason: "Modifying user snooze settings is outside the curated MCP profile."},
		{SDKMethod: "Client.GetUserPresence", Status: StatusExcluded, Reason: "User presence lookup is outside the curated messaging MCP profile."},
		{SDKMethod: "Client.SetUserPresence", Status: StatusExcluded, Reason: "Altering human user presence is outside the curated MCP profile."},
		{SDKMethod: "Client.SetUserPresenceLegacy", Status: StatusExcluded, Reason: "Legacy presence endpoint is excluded from the MCP profile."},
		{SDKMethod: "Client.SetUserActiveLegacy", Status: StatusExcluded, Reason: "Legacy user activity endpoint is excluded from the MCP profile."},
		{SDKMethod: "Client.SetStatusLegacy", Status: StatusExcluded, Reason: "Legacy user status endpoint is excluded from the MCP profile."},
		{SDKMethod: "Client.GetUserProfile", Status: StatusExcluded, Reason: "Detailed profile fields (including personal email/phone) are omitted to minimize PII exposure."},
		{SDKMethod: "Client.SetUserProfile", Status: StatusExcluded, Reason: "Modifying user profile fields is outside the curated MCP profile."},
		{SDKMethod: "Client.SetProfilePhoto", Status: StatusExcluded, Reason: "Modifying user profile photos is outside the curated MCP profile."},
		{SDKMethod: "Client.DeleteUserProfilePhoto", Status: StatusExcluded, Reason: "Deleting user profile photos is outside the curated MCP profile."},
		{SDKMethod: "Client.GetUserIdentity", Status: StatusExcluded, Reason: "Superseded by slack_get_workspace_user (WhoAmI)."},
		{SDKMethod: "Client.ListUserGroups", Status: StatusExcluded, Reason: "User group administration is outside the curated messaging MCP profile."},
		{SDKMethod: "Client.ListUserGroupMembers", Status: StatusExcluded, Reason: "User group administration is outside the curated messaging MCP profile."},
		{SDKMethod: "Client.CreateUserGroup", Status: StatusExcluded, Reason: "User group administration is outside the curated messaging MCP profile."},
		{SDKMethod: "Client.UpdateUserGroup", Status: StatusExcluded, Reason: "User group administration is outside the curated messaging MCP profile."},
		{SDKMethod: "Client.UpdateUserGroupMembers", Status: StatusExcluded, Reason: "User group administration is outside the curated messaging MCP profile."},
		{SDKMethod: "Client.EnableUserGroup", Status: StatusExcluded, Reason: "User group administration is outside the curated messaging MCP profile."},
		{SDKMethod: "Client.DisableUserGroup", Status: StatusExcluded, Reason: "User group administration is outside the curated messaging MCP profile."},

		// Custom emojis, unfurling, auth diagnostics, bots, and RTM.
		{SDKMethod: "Client.ListCustomEmojis", Status: StatusExcluded, Reason: "Workspace emoji catalog is outside the curated messaging MCP profile."},
		{SDKMethod: "Client.AddEmoji", Status: StatusExcluded, Reason: "Workspace emoji administration is excluded from the MCP profile."},
		{SDKMethod: "Client.AddEmojiAlias", Status: StatusExcluded, Reason: "Workspace emoji administration is excluded from the MCP profile."},
		{SDKMethod: "Client.RenameEmoji", Status: StatusExcluded, Reason: "Workspace emoji administration is excluded from the MCP profile."},
		{SDKMethod: "Client.RemoveEmoji", Status: StatusExcluded, Reason: "Workspace emoji administration is excluded from the MCP profile."},
		{SDKMethod: "Client.CustomizeURLUnfurl", Status: StatusExcluded, Reason: "Interactive URL unfurl customization is for app bots, not MCP agents."},
		{SDKMethod: "Client.APITest", Status: StatusExcluded, Reason: "Low-level connectivity diagnostic not needed in the MCP profile."},
		{SDKMethod: "Client.TestAuth", Status: StatusExcluded, Reason: "Superseded by slack_get_workspace_user (WhoAmI)."},
		{SDKMethod: "Client.GetAppPermissionScopes", Status: StatusExcluded, Reason: "App OAuth scope inspection is a diagnostic action excluded from the MCP profile."},
		{SDKMethod: "Client.GetBotUser", Status: StatusExcluded, Reason: "Bot metadata inspection is outside the curated User Token MCP profile."},
		{SDKMethod: "Client.FetchTeamInfo", Status: StatusExcluded, Reason: "Basic workspace identity is already returned by slack_get_workspace_user."},
		{SDKMethod: "Client.GetTeamProfile", Status: StatusExcluded, Reason: "Team profile schema inspection is outside the curated MCP profile."},
		{SDKMethod: "Client.ListAuthTeams", Status: StatusExcluded, Reason: "Multi-team auth listing is outside the single-account MCP model."},
		{SDKMethod: "Client.RTMConnect", Status: StatusExcluded, Reason: "Real-Time Messaging WebSocket bootstrap is incompatible with request-response MCP tools."},
		{SDKMethod: "Client.RTMStartLegacy", Status: StatusExcluded, Reason: "Deprecated RTM WebSocket bootstrap is incompatible with MCP tools."},

		// Enterprise Grid and workspace administration (high-privilege, excluded).
		{SDKMethod: "Client.AddEnterpriseUserToWorkspace", Status: StatusExcluded, Reason: "Enterprise Grid user provisioning is a privileged admin action excluded from the MCP profile."},
		{SDKMethod: "Client.CreateEnterpriseChannel", Status: StatusExcluded, Reason: "Enterprise Grid channel administration is excluded from the MCP profile."},
		{SDKMethod: "Client.CreateEnterpriseTeam", Status: StatusExcluded, Reason: "Enterprise Grid workspace creation is excluded from the MCP profile."},
		{SDKMethod: "Client.GetAuditActionTypes", Status: StatusExcluded, Reason: "Enterprise Audit Logs API is a privileged admin surface excluded from the MCP profile."},
		{SDKMethod: "Client.GetAuditSchemas", Status: StatusExcluded, Reason: "Enterprise Audit Logs API is a privileged admin surface excluded from the MCP profile."},
		{SDKMethod: "Client.ReadAuditLogs", Status: StatusExcluded, Reason: "Enterprise Audit Logs contain sensitive org-wide security telemetry and are excluded."},
		{SDKMethod: "Client.GetSCIMConfig", Status: StatusExcluded, Reason: "Enterprise SCIM identity provisioning is a privileged admin surface excluded from the MCP profile."},
		{SDKMethod: "Client.GetWorkspaceSettings", Status: StatusExcluded, Reason: "Enterprise workspace settings are a privileged admin surface excluded from the MCP profile."},
		{SDKMethod: "Client.InviteUsersToEnterpriseChannel", Status: StatusExcluded, Reason: "Enterprise Grid channel membership admin is excluded; standard invite_users covers regular channels."},
		{SDKMethod: "Client.InviteUserToWorkspace", Status: StatusExcluded, Reason: "Workspace-level user invitation is a privileged admin action excluded from the MCP profile."},
		{SDKMethod: "Client.ListAdminAppRequests", Status: StatusExcluded, Reason: "Enterprise app governance is a privileged admin surface excluded from the MCP profile."},
		{SDKMethod: "Client.ListAdminEmojis", Status: StatusExcluded, Reason: "Enterprise emoji governance is a privileged admin surface excluded from the MCP profile."},
		{SDKMethod: "Client.ListApprovedAdminApps", Status: StatusExcluded, Reason: "Enterprise app governance is a privileged admin surface excluded from the MCP profile."},
		{SDKMethod: "Client.ListApprovedInviteRequests", Status: StatusExcluded, Reason: "Enterprise workspace invite governance is excluded from the MCP profile."},
		{SDKMethod: "Client.ListAvailableWorkspaces", Status: StatusExcluded, Reason: "Enterprise Grid workspace enumeration is excluded from the MCP profile."},
		{SDKMethod: "Client.ListDeniedInviteRequests", Status: StatusExcluded, Reason: "Enterprise workspace invite governance is excluded from the MCP profile."},
		{SDKMethod: "Client.ListEnterpriseTeams", Status: StatusExcluded, Reason: "Enterprise Grid team listing is excluded from the MCP profile."},
		{SDKMethod: "Client.ListPendingInviteRequests", Status: StatusExcluded, Reason: "Enterprise workspace invite governance is excluded from the MCP profile."},
		{SDKMethod: "Client.ListRestrictedAdminApps", Status: StatusExcluded, Reason: "Enterprise app governance is a privileged admin surface excluded from the MCP profile."},
		{SDKMethod: "Client.ListWorkspaceAdmins", Status: StatusExcluded, Reason: "Enterprise admin listing is a privileged admin surface excluded from the MCP profile."},
		{SDKMethod: "Client.ListWorkspaceOwners", Status: StatusExcluded, Reason: "Enterprise owner listing is a privileged admin surface excluded from the MCP profile."},
		{SDKMethod: "Client.ListWorkspaceUsers", Status: StatusExcluded, Reason: "Enterprise org-wide user listing is excluded; slack_list_users covers workspace users."},
		{SDKMethod: "Client.RemoveUserFromWorkspace", Status: StatusExcluded, Reason: "Removing users from a workspace is a destructive admin action excluded from the MCP profile."},
		{SDKMethod: "Client.ResetUserSessions", Status: StatusExcluded, Reason: "Revoking user sessions is a privileged security admin action excluded from the MCP profile."},
		{SDKMethod: "Client.RestrictAppInstallation", Status: StatusExcluded, Reason: "Enterprise app restriction is a privileged admin action excluded from the MCP profile."},
		{SDKMethod: "Client.SearchEnterpriseChannels", Status: StatusExcluded, Reason: "Enterprise Grid channel search is excluded; slack_list_channels covers workspace channels."},
		{SDKMethod: "Client.SetAdminUser", Status: StatusExcluded, Reason: "Granting workspace admin privileges is excluded from the MCP profile."},
		{SDKMethod: "Client.SetDefaultChannels", Status: StatusExcluded, Reason: "Changing default workspace channels is an admin action excluded from the MCP profile."},
		{SDKMethod: "Client.SetWorkspaceDescription", Status: StatusExcluded, Reason: "Changing workspace metadata is an admin action excluded from the MCP profile."},
		{SDKMethod: "Client.SetWorkspaceIcon", Status: StatusExcluded, Reason: "Changing workspace metadata is an admin action excluded from the MCP profile."},
		{SDKMethod: "Client.SetWorkspaceName", Status: StatusExcluded, Reason: "Changing workspace metadata is an admin action excluded from the MCP profile."},
		{SDKMethod: "Client.SetWorkspaceOwner", Status: StatusExcluded, Reason: "Granting workspace owner privileges is excluded from the MCP profile."},
	}
}
