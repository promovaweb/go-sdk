package zoommcp

import (
	"slices"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// CatalogStatus classifies whether an exported *zoom.Client method is exposed
// as an MCP tool or intentionally excluded.
type CatalogStatus string

const (
	// StatusExposed indicates the SDK method is exposed through an MCP tool.
	StatusExposed CatalogStatus = "exposed"
	// StatusExcluded indicates the SDK method is intentionally not exposed via MCP.
	StatusExcluded CatalogStatus = "excluded"
)

// CatalogEntry maps one exported *zoom.Client method to its MCP classification.
type CatalogEntry struct {
	// SDKMethod is the qualified SDK method name (for example, "Client.GetMeeting").
	SDKMethod string
	// Status is StatusExposed or StatusExcluded.
	Status CatalogStatus
	// ToolName is the MCP tool name when Status is StatusExposed.
	ToolName string
	// Group is the tool group name when Status is StatusExposed.
	Group string
	// Permission is the required MCP permission level when Status is StatusExposed.
	Permission sdkmcp.Permission
	// Reason explains the classification, mandatory for StatusExcluded entries.
	Reason string
}

// OperationCatalog returns the exhaustive classification of every exported
// method on *zoom.Client.
func OperationCatalog() []CatalogEntry {
	return slices.Clone(operationCatalog)
}

// operationCatalog is the canonical table backing OperationCatalog.
var operationCatalog = []CatalogEntry{
	// Default read-only profile.
	{SDKMethod: "Client.GetUser", Status: StatusExposed, ToolName: "zoom_get_current_user", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "Read the connected Zoom user profile with Untrusted text fields."},
	{SDKMethod: "Client.ListMeetings", Status: StatusExposed, ToolName: "zoom_list_upcoming_meetings", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "List upcoming Zoom meetings with faithful pagination completeness and secret stripping."},
	{SDKMethod: "Client.GetMeeting", Status: StatusExposed, ToolName: "zoom_get_meeting", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "Read meeting details with server-side ID verification and password/start_url redaction."},
	{SDKMethod: "Client.ListAllRecordings", Status: StatusExposed, ToolName: "zoom_list_recordings", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "List cloud recordings by date range without download tokens."},
	{SDKMethod: "Client.GetMeetingRecordings", Status: StatusExposed, ToolName: "zoom_get_meeting_recordings", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "List recording files for one meeting with server-side ID verification and token stripping."},
	{SDKMethod: "Client.GetMeetingSummary", Status: StatusExposed, ToolName: "zoom_get_meeting_summary", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "Read AI meeting summary wrapped as Untrusted external content."},
	{SDKMethod: "Client.GetMeetingTranscript", Status: StatusExposed, ToolName: "zoom_get_meeting_transcript", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "Read meeting transcript wrapped as Untrusted external content."},
	{SDKMethod: "Client.GetPastMeetingParticipants", Status: StatusExposed, ToolName: "zoom_list_past_participants", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "List past meeting participants with Untrusted names and faithful pagination."},
	{SDKMethod: "Client.ListMeetingRegistrants", Status: StatusExposed, ToolName: "zoom_list_meeting_registrants", Group: GroupDefault, Permission: sdkmcp.PermissionRead, Reason: "List meeting registrants with Untrusted names and stripped join URL secrets."},

	// Optional write group (disabled by default; requires AllowWrite + WithGroups("write")).
	{SDKMethod: "Client.UpdateMeeting", Status: StatusExposed, ToolName: "zoom_update_meeting", Group: GroupWrite, Permission: sdkmcp.PermissionWrite, Reason: "Update requested meeting fields with before/after preview, timezone preservation, and recurring scope clarity."},
	{SDKMethod: "Client.AddMeetingRegistrant", Status: StatusExposed, ToolName: "zoom_add_meeting_registrant", Group: GroupWrite, Permission: sdkmcp.PermissionWrite, Reason: "Add a registrant to a meeting after showing meeting name, schedule, and email notification notice."},

	// Isolated meetings group (disabled by default; requires WithCreateMeeting()).
	{SDKMethod: "Client.CreateMeeting", Status: StatusExposed, ToolName: "zoom_create_meeting", Group: GroupMeetings, Permission: sdkmcp.PermissionWrite, Reason: "Create a new Zoom meeting under confirmation without exposing passwords or start_url."},

	// Isolated cancel group (disabled by default; requires WithCancelMeeting()).
	{SDKMethod: "Client.DeleteMeeting", Status: StatusExposed, ToolName: "zoom_cancel_meeting", Group: GroupCancel, Permission: sdkmcp.PermissionDelete, Reason: "Cancel a Zoom meeting under destructive confirmation showing affected registrants and email notices."},

	// Isolated delete_recordings group (disabled by default; requires WithDeleteRecordings()).
	{SDKMethod: "Client.DeleteMeetingRecordings", Status: StatusExposed, ToolName: "zoom_delete_meeting_recordings", Group: GroupDeleteRecordings, Permission: sdkmcp.PermissionDelete, Reason: "Move cloud recordings to trash (30-day retention) or permanently delete under destructive confirmation."},

	// Excluded: local metadata and high-level Go convenience helpers.
	{SDKMethod: "Client.Version", Status: StatusExcluded, Reason: "Local toolkit version metadata with no remote API call."},
	{SDKMethod: "Client.AttendanceReport", Status: StatusExcluded, Reason: "Go convenience helper composing past participant pagination; MCP exposes zoom_list_past_participants directly."},
	{SDKMethod: "Client.DeleteRecordings", Status: StatusExcluded, Reason: "Go convenience helper wrapping DeleteMeetingRecordings; MCP exposes zoom_delete_meeting_recordings with human confirmation."},
	{SDKMethod: "Client.MeetingRecordings", Status: StatusExcluded, Reason: "Go convenience helper wrapping GetMeetingRecordings; MCP exposes zoom_get_meeting_recordings directly."},
	{SDKMethod: "Client.MeetingSummary", Status: StatusExcluded, Reason: "Go convenience helper wrapping GetMeetingSummary; MCP exposes zoom_get_meeting_summary directly."},
	{SDKMethod: "Client.MeetingTranscript", Status: StatusExcluded, Reason: "Go convenience helper wrapping GetMeetingTranscript; MCP exposes zoom_get_meeting_transcript directly."},
	{SDKMethod: "Client.ScheduleMeeting", Status: StatusExcluded, Reason: "Go convenience helper wrapping CreateMeeting; MCP exposes zoom_create_meeting with human confirmation."},
	{SDKMethod: "Client.UpcomingMeetings", Status: StatusExcluded, Reason: "Go convenience helper paginating ListMeetings; MCP exposes zoom_list_upcoming_meetings with explicit pagination."},

	// Excluded: binary recording downloads and granular/archive recording operations.
	{SDKMethod: "Client.DownloadRecordingFile", Status: StatusExcluded, Reason: "Binary media download is excluded from MCP to prevent streaming large audio/video files or leaking download tokens."},
	{SDKMethod: "Client.DeleteRecordingFile", Status: StatusExcluded, Reason: "Granular single-file recording deletion is excluded in favor of meeting-level zoom_delete_meeting_recordings with full recording inventory preview."},
	{SDKMethod: "Client.ListArchivedFiles", Status: StatusExcluded, Reason: "Compliance archive listing is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.ListRecordingRegistrants", Status: StatusExcluded, Reason: "Recording registrant management is excluded from the Zoom meetings MCP profile."},

	// Excluded: Zoom IQ sales intelligence.
	{SDKMethod: "Client.CreateIQConversation", Status: StatusExcluded, Reason: "Zoom IQ sales intelligence is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.CreateIQConversationComment", Status: StatusExcluded, Reason: "Zoom IQ sales intelligence is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.CreateIQUserConversation", Status: StatusExcluded, Reason: "Zoom IQ sales intelligence is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.DeleteIQConversation", Status: StatusExcluded, Reason: "Zoom IQ sales intelligence is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.DeleteIQConversationComment", Status: StatusExcluded, Reason: "Zoom IQ sales intelligence is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.DeleteIQDealActivities", Status: StatusExcluded, Reason: "Zoom IQ sales intelligence is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.GetIQConversationComments", Status: StatusExcluded, Reason: "Zoom IQ sales intelligence is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.GetIQConversationContentAnalysis", Status: StatusExcluded, Reason: "Zoom IQ sales intelligence is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.GetIQConversationInteractions", Status: StatusExcluded, Reason: "Zoom IQ sales intelligence is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.GetIQConversationScorecards", Status: StatusExcluded, Reason: "Zoom IQ sales intelligence is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.GetIQDeal", Status: StatusExcluded, Reason: "Zoom IQ sales intelligence is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.GetIQDealActivities", Status: StatusExcluded, Reason: "Zoom IQ sales intelligence is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.GetIQUserConversationPlaylists", Status: StatusExcluded, Reason: "Zoom IQ sales intelligence is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.ListIQConversations", Status: StatusExcluded, Reason: "Zoom IQ sales intelligence is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.ListIQDeals", Status: StatusExcluded, Reason: "Zoom IQ sales intelligence is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.UpdateIQConversationComment", Status: StatusExcluded, Reason: "Zoom IQ sales intelligence is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.UpdateIQConversationHost", Status: StatusExcluded, Reason: "Zoom IQ sales intelligence is excluded from the Zoom meetings MCP profile."},

	// Excluded: Zoom Revenue Accelerator (ZRA) and CRM integration.
	{SDKMethod: "Client.CreateZRAConversation", Status: StatusExcluded, Reason: "Zoom Revenue Accelerator (ZRA) and CRM operations are excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.CreateZRAConversationComment", Status: StatusExcluded, Reason: "Zoom Revenue Accelerator (ZRA) and CRM operations are excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.CreateZRACRMAccounts", Status: StatusExcluded, Reason: "Zoom Revenue Accelerator (ZRA) and CRM operations are excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.CreateZRACRMContacts", Status: StatusExcluded, Reason: "Zoom Revenue Accelerator (ZRA) and CRM operations are excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.CreateZRACRMDeals", Status: StatusExcluded, Reason: "Zoom Revenue Accelerator (ZRA) and CRM operations are excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.CreateZRACRMLeads", Status: StatusExcluded, Reason: "Zoom Revenue Accelerator (ZRA) and CRM operations are excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.CreateZRACRMSettings", Status: StatusExcluded, Reason: "Zoom Revenue Accelerator (ZRA) and CRM operations are excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.CreateZRAUserConversation", Status: StatusExcluded, Reason: "Zoom Revenue Accelerator (ZRA) and CRM operations are excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.DeleteZRAConversation", Status: StatusExcluded, Reason: "Zoom Revenue Accelerator (ZRA) and CRM operations are excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.DeleteZRAConversationComment", Status: StatusExcluded, Reason: "Zoom Revenue Accelerator (ZRA) and CRM operations are excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.DeleteZRACRMSettings", Status: StatusExcluded, Reason: "Zoom Revenue Accelerator (ZRA) and CRM operations are excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.DeleteZRADealActivities", Status: StatusExcluded, Reason: "Zoom Revenue Accelerator (ZRA) and CRM operations are excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.GetZRAConversationComments", Status: StatusExcluded, Reason: "Zoom Revenue Accelerator (ZRA) and CRM operations are excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.GetZRAConversationInteractions", Status: StatusExcluded, Reason: "Zoom Revenue Accelerator (ZRA) and CRM operations are excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.GetZRAConversationScorecards", Status: StatusExcluded, Reason: "Zoom Revenue Accelerator (ZRA) and CRM operations are excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.GetZRADealActivities", Status: StatusExcluded, Reason: "Zoom Revenue Accelerator (ZRA) and CRM operations are excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.ListZRAConversations", Status: StatusExcluded, Reason: "Zoom Revenue Accelerator (ZRA) and CRM operations are excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.ListZRACRMAccounts", Status: StatusExcluded, Reason: "Zoom Revenue Accelerator (ZRA) and CRM operations are excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.ListZRACRMContacts", Status: StatusExcluded, Reason: "Zoom Revenue Accelerator (ZRA) and CRM operations are excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.ListZRACRMDeals", Status: StatusExcluded, Reason: "Zoom Revenue Accelerator (ZRA) and CRM operations are excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.ListZRACRMLeads", Status: StatusExcluded, Reason: "Zoom Revenue Accelerator (ZRA) and CRM operations are excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.ListZRACRMSettings", Status: StatusExcluded, Reason: "Zoom Revenue Accelerator (ZRA) and CRM operations are excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.ListZRADeals", Status: StatusExcluded, Reason: "Zoom Revenue Accelerator (ZRA) and CRM operations are excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.ListZRAScheduled", Status: StatusExcluded, Reason: "Zoom Revenue Accelerator (ZRA) and CRM operations are excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.ListZRASettingsIndicators", Status: StatusExcluded, Reason: "Zoom Revenue Accelerator (ZRA) and CRM operations are excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.ListZRAUserConversationPlaylists", Status: StatusExcluded, Reason: "Zoom Revenue Accelerator (ZRA) and CRM operations are excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.UpdateZRAConversationComment", Status: StatusExcluded, Reason: "Zoom Revenue Accelerator (ZRA) and CRM operations are excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.UpdateZRAConversationHost", Status: StatusExcluded, Reason: "Zoom Revenue Accelerator (ZRA) and CRM operations are excluded from the Zoom meetings MCP profile."},

	// Excluded: Zoom Whiteboards.
	{SDKMethod: "Client.AddWhiteboardCollaborator", Status: StatusExcluded, Reason: "Zoom Whiteboards management is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.ApplyWhiteboardClassification", Status: StatusExcluded, Reason: "Zoom Whiteboards management is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.CreateWhiteboard", Status: StatusExcluded, Reason: "Zoom Whiteboards management is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.CreateWhiteboardExport", Status: StatusExcluded, Reason: "Zoom Whiteboards management is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.DeleteWhiteboard", Status: StatusExcluded, Reason: "Zoom Whiteboards management is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.DeleteWhiteboardCollaborator", Status: StatusExcluded, Reason: "Zoom Whiteboards management is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.DownloadImportedWhiteboardFile", Status: StatusExcluded, Reason: "Zoom Whiteboards binary file downloads are excluded from MCP."},
	{SDKMethod: "Client.DownloadWhiteboardExport", Status: StatusExcluded, Reason: "Zoom Whiteboards binary file downloads are excluded from MCP."},
	{SDKMethod: "Client.DownloadWhiteboardSessionActivity", Status: StatusExcluded, Reason: "Zoom Whiteboards session activity downloads are excluded from MCP."},
	{SDKMethod: "Client.GetWhiteboard", Status: StatusExcluded, Reason: "Zoom Whiteboards management is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.GetWhiteboardExportStatus", Status: StatusExcluded, Reason: "Zoom Whiteboards management is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.GetWhiteboardSession", Status: StatusExcluded, Reason: "Zoom Whiteboards management is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.ImportWhiteboard", Status: StatusExcluded, Reason: "Zoom Whiteboards file imports are excluded from MCP."},
	{SDKMethod: "Client.ListWhiteboards", Status: StatusExcluded, Reason: "Zoom Whiteboards management is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.MoveWhiteboardsToProject", Status: StatusExcluded, Reason: "Zoom Whiteboards management is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.RemoveWhiteboardClassification", Status: StatusExcluded, Reason: "Zoom Whiteboards management is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.RemoveWhiteboardsFromProject", Status: StatusExcluded, Reason: "Zoom Whiteboards management is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.UpdateClassificationLabel", Status: StatusExcluded, Reason: "Classification label administration is excluded from MCP."},
	{SDKMethod: "Client.UpdateWhiteboardCollaborator", Status: StatusExcluded, Reason: "Zoom Whiteboards management is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.UpdateWhiteboardShareSettings", Status: StatusExcluded, Reason: "Zoom Whiteboards sharing administration is excluded from MCP."},
	{SDKMethod: "Client.UploadWhiteboardFile", Status: StatusExcluded, Reason: "Zoom Whiteboards binary file uploads are excluded from MCP."},

	// Excluded: Zoom Projects and Tasks.
	{SDKMethod: "Client.AddProjectCollaborators", Status: StatusExcluded, Reason: "Zoom Projects and Tasks management is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.CreateProject", Status: StatusExcluded, Reason: "Zoom Projects and Tasks management is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.DeleteProject", Status: StatusExcluded, Reason: "Zoom Projects and Tasks management is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.DeleteProjectCollaborator", Status: StatusExcluded, Reason: "Zoom Projects and Tasks management is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.GetProject", Status: StatusExcluded, Reason: "Zoom Projects and Tasks management is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.ListProjectCollaborators", Status: StatusExcluded, Reason: "Zoom Projects and Tasks management is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.ListProjects", Status: StatusExcluded, Reason: "Zoom Projects and Tasks management is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.ListTasks", Status: StatusExcluded, Reason: "Zoom Projects and Tasks management is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.UpdateProject", Status: StatusExcluded, Reason: "Zoom Projects and Tasks management is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.UpdateProjectCollaborators", Status: StatusExcluded, Reason: "Zoom Projects and Tasks management is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.UpdateTask", Status: StatusExcluded, Reason: "Zoom Projects and Tasks management is excluded from the Zoom meetings MCP profile."},

	// Excluded: Zoom Webinars.
	{SDKMethod: "Client.AddWebinarRegistrant", Status: StatusExcluded, Reason: "Zoom Webinars management is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.GetWebinar", Status: StatusExcluded, Reason: "Zoom Webinars management is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.ListWebinarParticipants", Status: StatusExcluded, Reason: "Zoom Webinars management is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.ListWebinarRegistrants", Status: StatusExcluded, Reason: "Zoom Webinars management is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.ListWebinars", Status: StatusExcluded, Reason: "Zoom Webinars management is excluded from the Zoom meetings MCP profile."},

	// Excluded: Marketplace, account administration, devices, reports, and auxiliary metadata.
	{SDKMethod: "Client.GetMarketplaceUserApps", Status: StatusExcluded, Reason: "Zoom Marketplace administration is excluded from MCP."},
	{SDKMethod: "Client.GetMarketplaceUserEntitlements", Status: StatusExcluded, Reason: "Zoom Marketplace administration is excluded from MCP."},
	{SDKMethod: "Client.ListMarketplaceAppCustomFields", Status: StatusExcluded, Reason: "Zoom Marketplace administration is excluded from MCP."},
	{SDKMethod: "Client.ValidateMarketplaceAppManifest", Status: StatusExcluded, Reason: "Zoom Marketplace administration is excluded from MCP."},
	{SDKMethod: "Client.GetDailyUsageReport", Status: StatusExcluded, Reason: "Account-wide administrative usage reporting is excluded from MCP."},
	{SDKMethod: "Client.GetUserSettings", Status: StatusExcluded, Reason: "Account-wide user settings administration is excluded from MCP."},
	{SDKMethod: "Client.ListDevices", Status: StatusExcluded, Reason: "Account-wide device inventory administration is excluded from MCP."},
	{SDKMethod: "Client.ListMeetingNotes", Status: StatusExcluded, Reason: "Zoom Notes listing is excluded from the Zoom meetings MCP profile."},
	{SDKMethod: "Client.ListMeetingSummaryTemplates", Status: StatusExcluded, Reason: "Summary template administration is excluded from MCP."},
	{SDKMethod: "Client.ListPastMeetingInstances", Status: StatusExcluded, Reason: "Granular past meeting UUID instance listing is excluded from the default Zoom meetings MCP profile."},
	{SDKMethod: "Client.ListUserCollaborationDevices", Status: StatusExcluded, Reason: "Account-wide device administration is excluded from MCP."},
	{SDKMethod: "Client.ListUsers", Status: StatusExcluded, Reason: "Account-wide user directory administration is excluded from MCP."},
	{SDKMethod: "Client.SearchCompanyContacts", Status: StatusExcluded, Reason: "Company-wide contact directory search is excluded from MCP for privacy."},
}
