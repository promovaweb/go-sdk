package zoom

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// Tool slug constants for the Zoom toolkit.
const (
	// SlugAddMeetingRegistrant is the Composio tool slug for Add a meeting registrant.
	SlugAddMeetingRegistrant = "ZOOM_ADD_A_MEETING_REGISTRANT"
	// SlugAddProjectCollaborators is the Composio tool slug for Add project collaborators.
	SlugAddProjectCollaborators = "ZOOM_ADD_PROJECT_COLLABORATORS"
	// SlugAddWebinarRegistrant is the Composio tool slug for Add a webinar registrant.
	SlugAddWebinarRegistrant = "ZOOM_ADD_A_WEBINAR_REGISTRANT"
	// SlugAddWhiteboardCollaborator is the Composio tool slug for Add whiteboard collaborator.
	SlugAddWhiteboardCollaborator = "ZOOM_ADD_WHITEBOARD_COLLABORATOR"
	// SlugApplyWhiteboardClassification is the Composio tool slug for Apply classification to whiteboard.
	SlugApplyWhiteboardClassification = "ZOOM_APPLY_CLASSIFICATION_TO_WHITEBOARD"
	// SlugCreateIQConversation is the Composio tool slug for Create IQ conversation.
	SlugCreateIQConversation = "ZOOM_CREATE_IQ_CONVERSATION"
	// SlugCreateIQConversationComment is the Composio tool slug for Create IQ conversation comment.
	SlugCreateIQConversationComment = "ZOOM_CREATE_IQ_CONVERSATION_COMMENT"
	// SlugCreateIQUserConversation is the Composio tool slug for Create IQ user conversation.
	SlugCreateIQUserConversation = "ZOOM_CREATE_IQ_USER_CONVERSATION"
	// SlugCreateMeeting is the Composio tool slug for Create a meeting.
	SlugCreateMeeting = "ZOOM_CREATE_A_MEETING"
	// SlugCreateProject is the Composio tool slug for Create whiteboard project.
	SlugCreateProject = "ZOOM_CREATE_PROJECT"
	// SlugCreateWhiteboard is the Composio tool slug for Create a whiteboard.
	SlugCreateWhiteboard = "ZOOM_CREATE_WHITEBOARD"
	// SlugCreateWhiteboardExport is the Composio tool slug for Create whiteboard export.
	SlugCreateWhiteboardExport = "ZOOM_CREATE_WHITEBOARD_EXPORT"
	// SlugCreateZRACRMAccounts is the Composio tool slug for Create ZRA CRM accounts.
	SlugCreateZRACRMAccounts = "ZOOM_CREATE_ZRA_CRM_ACCOUNTS"
	// SlugCreateZRACRMContacts is the Composio tool slug for Create ZRA CRM contacts.
	SlugCreateZRACRMContacts = "ZOOM_CREATE_ZRA_CRM_CONTACTS"
	// SlugCreateZRACRMDeals is the Composio tool slug for Create ZRA CRM deals.
	SlugCreateZRACRMDeals = "ZOOM_CREATE_ZRA_CRM_DEALS"
	// SlugCreateZRACRMLeads is the Composio tool slug for Bulk import ZRA CRM leads.
	SlugCreateZRACRMLeads = "ZOOM_CREATE_ZRA_CRM_LEADS"
	// SlugCreateZRACRMSettings is the Composio tool slug for Create ZRA CRM settings.
	SlugCreateZRACRMSettings = "ZOOM_CREATE_ZRA_CRM_SETTINGS"
	// SlugCreateZRAConversation is the Composio tool slug for Create ZRA conversation.
	SlugCreateZRAConversation = "ZOOM_CREATE_ZRA_CONVERSATION"
	// SlugCreateZRAConversationComment is the Composio tool slug for Create ZRA conversation comment.
	SlugCreateZRAConversationComment = "ZOOM_CREATE_ZRA_CONVERSATION_COMMENT"
	// SlugCreateZRAUserConversation is the Composio tool slug for Create ZRA user conversation.
	SlugCreateZRAUserConversation = "ZOOM_CREATE_ZRA_USER_CONVERSATION"
	// SlugDeleteIQConversation is the Composio tool slug for Delete IQ conversation.
	SlugDeleteIQConversation = "ZOOM_DELETE_IQ_CONVERSATION"
	// SlugDeleteIQConversationComment is the Composio tool slug for Delete IQ conversation comment.
	SlugDeleteIQConversationComment = "ZOOM_DELETE_IQ_CONVERSATION_COMMENT"
	// SlugDeleteIQDealActivities is the Composio tool slug for Delete IQ deal activities.
	SlugDeleteIQDealActivities = "ZOOM_DELETE_IQ_DEAL_ACTIVITIES"
	// SlugDeleteMeeting is the Composio tool slug for Delete a meeting.
	SlugDeleteMeeting = "ZOOM_DELETE_A_MEETING"
	// SlugDeleteMeetingRecordings is the Composio tool slug for Delete meeting recordings.
	SlugDeleteMeetingRecordings = "ZOOM_DELETE_MEETING_RECORDINGS"
	// SlugDeleteProject is the Composio tool slug for Delete whiteboard project.
	SlugDeleteProject = "ZOOM_DELETE_PROJECT"
	// SlugDeleteProjectCollaborator is the Composio tool slug for Remove project collaborator.
	SlugDeleteProjectCollaborator = "ZOOM_DELETE_PROJECT_COLLABORATOR"
	// SlugDeleteRecordingFile is the Composio tool slug for Delete recording file.
	SlugDeleteRecordingFile = "ZOOM_DELETE_RECORDING_FILE"
	// SlugDeleteWhiteboard is the Composio tool slug for Delete whiteboard.
	SlugDeleteWhiteboard = "ZOOM_DELETE_WHITEBOARD"
	// SlugDeleteWhiteboardCollaborator is the Composio tool slug for Delete whiteboard collaborator.
	SlugDeleteWhiteboardCollaborator = "ZOOM_DELETE_WHITEBOARD_COLLABORATOR"
	// SlugDeleteZRACRMSettings is the Composio tool slug for Delete ZRA CRM settings.
	SlugDeleteZRACRMSettings = "ZOOM_DELETE_ZRA_CRM_SETTINGS"
	// SlugDeleteZRAConversation is the Composio tool slug for Delete ZRA conversation.
	SlugDeleteZRAConversation = "ZOOM_DELETE_ZRA_CONVERSATION"
	// SlugDeleteZRAConversationComment is the Composio tool slug for Delete ZRA conversation comment.
	SlugDeleteZRAConversationComment = "ZOOM_DELETE_ZRA_CONVERSATION_COMMENT"
	// SlugDeleteZRADealActivities is the Composio tool slug for Delete ZRA deal activities.
	SlugDeleteZRADealActivities = "ZOOM_DELETE_ZRA_DEAL_ACTIVITIES"
	// SlugDownloadImportedWhiteboardFile is the Composio tool slug for Download imported whiteboard file.
	SlugDownloadImportedWhiteboardFile = "ZOOM_DOWNLOAD_IMPORTED_WHITEBOARD_FILE"
	// SlugDownloadRecordingFile is the Composio tool slug for Download recording file.
	SlugDownloadRecordingFile = "ZOOM_DOWNLOAD_RECORDING_FILE"
	// SlugDownloadWhiteboardExport is the Composio tool slug for Download whiteboard export.
	SlugDownloadWhiteboardExport = "ZOOM_DOWNLOAD_WHITEBOARD_EXPORT"
	// SlugDownloadWhiteboardSessionActivity is the Composio tool slug for Download whiteboard session activity.
	SlugDownloadWhiteboardSessionActivity = "ZOOM_DOWNLOAD_WHITEBOARD_SESSION_ACTIVITY"
	// SlugGetDailyUsageReport is the Composio tool slug for Get daily usage report.
	SlugGetDailyUsageReport = "ZOOM_GET_DAILY_USAGE_REPORT"
	// SlugGetIQConversationComments is the Composio tool slug for Get IQ conversation comments.
	SlugGetIQConversationComments = "ZOOM_GET_IQ_CONVERSATION_COMMENTS"
	// SlugGetIQConversationContentAnalysis is the Composio tool slug for Get IQ conversation content analysis.
	SlugGetIQConversationContentAnalysis = "ZOOM_GET_IQ_CONVERSATION_CONTENT_ANALYSIS"
	// SlugGetIQConversationInteractions is the Composio tool slug for Get IQ conversation interactions.
	SlugGetIQConversationInteractions = "ZOOM_GET_IQ_CONVERSATION_INTERACTIONS"
	// SlugGetIQConversationScorecards is the Composio tool slug for Get IQ conversation scorecards.
	SlugGetIQConversationScorecards = "ZOOM_GET_IQ_CONVERSATION_SCORECARDS"
	// SlugGetIQDeal is the Composio tool slug for Get IQ deal.
	SlugGetIQDeal = "ZOOM_GET_IQ_DEAL"
	// SlugGetIQDealActivities is the Composio tool slug for Get IQ deal activities.
	SlugGetIQDealActivities = "ZOOM_GET_IQ_DEAL_ACTIVITIES"
	// SlugGetIQUserConversationPlaylists is the Composio tool slug for Get IQ user conversation playlists.
	SlugGetIQUserConversationPlaylists = "ZOOM_GET_IQ_USER_CONVERSATIONS_PLAYLISTS"
	// SlugGetMarketplaceUserApps is the Composio tool slug for Get marketplace user apps.
	SlugGetMarketplaceUserApps = "ZOOM_GET_MARKETPLACE_USER_APPS"
	// SlugGetMarketplaceUserEntitlements is the Composio tool slug for Get marketplace user entitlements.
	SlugGetMarketplaceUserEntitlements = "ZOOM_GET_MARKETPLACE_USER_ENTITLEMENTS"
	// SlugGetMeeting is the Composio tool slug for Get a meeting.
	SlugGetMeeting = "ZOOM_GET_A_MEETING"
	// SlugGetMeetingRecordings is the Composio tool slug for Get meeting recordings.
	SlugGetMeetingRecordings = "ZOOM_GET_MEETING_RECORDINGS"
	// SlugGetMeetingSummary is the Composio tool slug for Get a meeting summary (Paid accounts only).
	SlugGetMeetingSummary = "ZOOM_GET_A_MEETING_SUMMARY"
	// SlugGetMeetingTranscript is the Composio tool slug for Get meeting transcript.
	SlugGetMeetingTranscript = "ZOOM_GET_MEETING_TRANSCRIPT"
	// SlugGetPastMeetingParticipants is the Composio tool slug for Get past meeting participants.
	SlugGetPastMeetingParticipants = "ZOOM_GET_PAST_MEETING_PARTICIPANTS"
	// SlugGetProject is the Composio tool slug for Get whiteboard project.
	SlugGetProject = "ZOOM_GET_PROJECT"
	// SlugGetUser is the Composio tool slug for Get a user.
	SlugGetUser = "ZOOM_GET_USER"
	// SlugGetUserSettings is the Composio tool slug for Get user settings.
	SlugGetUserSettings = "ZOOM_LIST_USERS_SETTINGS"
	// SlugGetWebinar is the Composio tool slug for Get a webinar.
	SlugGetWebinar = "ZOOM_GET_A_WEBINAR"
	// SlugGetWhiteboard is the Composio tool slug for Get a whiteboard.
	SlugGetWhiteboard = "ZOOM_GET_WHITEBOARD"
	// SlugGetWhiteboardExportStatus is the Composio tool slug for Get whiteboard export status.
	SlugGetWhiteboardExportStatus = "ZOOM_GET_WHITEBOARD_EXPORT_STATUS"
	// SlugGetWhiteboardSession is the Composio tool slug for Get a whiteboard session.
	SlugGetWhiteboardSession = "ZOOM_GET_WHITEBOARD_SESSION"
	// SlugGetZRAConversationComments is the Composio tool slug for Get ZRA conversation comments.
	SlugGetZRAConversationComments = "ZOOM_GET_ZRA_CONVERSATION_COMMENTS"
	// SlugGetZRAConversationInteractions is the Composio tool slug for Get ZRA conversation interactions.
	SlugGetZRAConversationInteractions = "ZOOM_GET_ZRA_CONVERSATION_INTERACTIONS"
	// SlugGetZRAConversationScorecards is the Composio tool slug for Get ZRA conversation scorecards.
	SlugGetZRAConversationScorecards = "ZOOM_GET_ZRA_CONVERSATION_SCORECARDS"
	// SlugGetZRADealActivities is the Composio tool slug for Get ZRA deal activities.
	SlugGetZRADealActivities = "ZOOM_GET_ZRA_DEAL_ACTIVITIES"
	// SlugImportWhiteboard is the Composio tool slug for Import whiteboard.
	SlugImportWhiteboard = "ZOOM_IMPORT_WHITEBOARD"
	// SlugListAllRecordings is the Composio tool slug for List all recordings.
	SlugListAllRecordings = "ZOOM_LIST_ALL_RECORDINGS"
	// SlugListArchivedFiles is the Composio tool slug for List archived files.
	SlugListArchivedFiles = "ZOOM_LIST_ARCHIVED_FILES"
	// SlugListDevices is the Composio tool slug for List devices.
	SlugListDevices = "ZOOM_LIST_DEVICES"
	// SlugListIQConversations is the Composio tool slug for List IQ conversations.
	SlugListIQConversations = "ZOOM_LIST_IQ_CONVERSATIONS"
	// SlugListIQDeals is the Composio tool slug for List IQ deals.
	SlugListIQDeals = "ZOOM_LIST_IQ_DEALS"
	// SlugListMarketplaceAppCustomFields is the Composio tool slug for List marketplace app custom fields.
	SlugListMarketplaceAppCustomFields = "ZOOM_LIST_MARKETPLACE_APP_CUSTOM_FIELDS"
	// SlugListMeetingNotes is the Composio tool slug for List meeting notes.
	SlugListMeetingNotes = "ZOOM_LIST_MEETING_NOTES"
	// SlugListMeetingRegistrants is the Composio tool slug for List meeting registrants.
	SlugListMeetingRegistrants = "ZOOM_LIST_MEETING_REGISTRANTS"
	// SlugListMeetingSummaryTemplates is the Composio tool slug for List meeting summary templates.
	SlugListMeetingSummaryTemplates = "ZOOM_LIST_MEETING_SUMMARY_TEMPLATES"
	// SlugListMeetings is the Composio tool slug for List meetings.
	SlugListMeetings = "ZOOM_LIST_MEETINGS"
	// SlugListPastMeetingInstances is the Composio tool slug for List past meeting instances.
	SlugListPastMeetingInstances = "ZOOM_LIST_PAST_MEETING_INSTANCES"
	// SlugListProjectCollaborators is the Composio tool slug for List project collaborators.
	SlugListProjectCollaborators = "ZOOM_LIST_PROJECT_COLLABORATORS"
	// SlugListProjects is the Composio tool slug for List whiteboard projects.
	SlugListProjects = "ZOOM_LIST_PROJECTS"
	// SlugListRecordingRegistrants is the Composio tool slug for List recording registrants.
	SlugListRecordingRegistrants = "ZOOM_LIST_RECORDING_REGISTRANTS"
	// SlugListTasks is the Composio tool slug for List tasks.
	SlugListTasks = "ZOOM_LIST_TASKS"
	// SlugListUserCollaborationDevices is the Composio tool slug for List user collaboration devices.
	SlugListUserCollaborationDevices = "ZOOM_LIST_USERS_COLLABORATION_DEVICES"
	// SlugListUsers is the Composio tool slug for List users.
	SlugListUsers = "ZOOM_LIST_USERS"
	// SlugListWebinarParticipants is the Composio tool slug for List webinar participants.
	SlugListWebinarParticipants = "ZOOM_LIST_WEBINAR_PARTICIPANTS"
	// SlugListWebinarRegistrants is the Composio tool slug for List webinar registrants.
	SlugListWebinarRegistrants = "ZOOM_LIST_WEBINAR_REGISTRANTS"
	// SlugListWebinars is the Composio tool slug for List webinars.
	SlugListWebinars = "ZOOM_LIST_WEBINARS"
	// SlugListWhiteboards is the Composio tool slug for List whiteboards.
	SlugListWhiteboards = "ZOOM_LIST_WHITEBOARDS"
	// SlugListZRACRMAccounts is the Composio tool slug for List ZRA CRM accounts.
	SlugListZRACRMAccounts = "ZOOM_LIST_ZRA_CRM_ACCOUNTS"
	// SlugListZRACRMContacts is the Composio tool slug for List ZRA CRM contacts.
	SlugListZRACRMContacts = "ZOOM_LIST_ZRA_CRM_CONTACTS"
	// SlugListZRACRMDeals is the Composio tool slug for List ZRA CRM deals.
	SlugListZRACRMDeals = "ZOOM_LIST_ZRA_CRM_DEALS"
	// SlugListZRACRMLeads is the Composio tool slug for List ZRA CRM leads.
	SlugListZRACRMLeads = "ZOOM_LIST_ZRA_CRM_LEADS"
	// SlugListZRACRMSettings is the Composio tool slug for List ZRA CRM settings.
	SlugListZRACRMSettings = "ZOOM_LIST_ZRA_CRM_SETTINGS"
	// SlugListZRAConversations is the Composio tool slug for List ZRA conversations.
	SlugListZRAConversations = "ZOOM_LIST_ZRA_CONVERSATIONS"
	// SlugListZRADeals is the Composio tool slug for List ZRA deals.
	SlugListZRADeals = "ZOOM_LIST_ZRA_DEALS"
	// SlugListZRAScheduled is the Composio tool slug for List ZRA scheduled items.
	SlugListZRAScheduled = "ZOOM_LIST_ZRA_SCHEDULED"
	// SlugListZRASettingsIndicators is the Composio tool slug for List ZRA settings indicators.
	SlugListZRASettingsIndicators = "ZOOM_LIST_ZRA_SETTINGS_INDICATORS"
	// SlugListZRAUserConversationPlaylists is the Composio tool slug for List ZRA user conversation playlists.
	SlugListZRAUserConversationPlaylists = "ZOOM_LIST_ZRA_USER_CONVERSATION_PLAYLISTS"
	// SlugMoveWhiteboardsToProject is the Composio tool slug for Move whiteboards to project.
	SlugMoveWhiteboardsToProject = "ZOOM_MOVE_WHITEBOARDS_TO_PROJECT"
	// SlugRemoveWhiteboardClassification is the Composio tool slug for Remove whiteboard classification.
	SlugRemoveWhiteboardClassification = "ZOOM_REMOVE_WHITEBOARD_CLASSIFICATION"
	// SlugRemoveWhiteboardsFromProject is the Composio tool slug for Remove whiteboards from project.
	SlugRemoveWhiteboardsFromProject = "ZOOM_REMOVE_WHITEBOARDS_FROM_PROJECT"
	// SlugSearchCompanyContacts is the Composio tool slug for Search company contacts.
	SlugSearchCompanyContacts = "ZOOM_SEARCH_COMPANY_CONTACTS"
	// SlugUpdateClassificationLabel is the Composio tool slug for Update classification label.
	SlugUpdateClassificationLabel = "ZOOM_UPDATE_CLASSIFICATION_LABEL"
	// SlugUpdateIQConversationComment is the Composio tool slug for Update IQ conversation comment.
	SlugUpdateIQConversationComment = "ZOOM_UPDATE_IQ_CONVERSATION_COMMENT"
	// SlugUpdateIQConversationHost is the Composio tool slug for Update IQ conversation host.
	SlugUpdateIQConversationHost = "ZOOM_UPDATE_IQ_CONVERSATION_HOST"
	// SlugUpdateMeeting is the Composio tool slug for Update a meeting.
	SlugUpdateMeeting = "ZOOM_UPDATE_A_MEETING"
	// SlugUpdateProject is the Composio tool slug for Update a whiteboard project.
	SlugUpdateProject = "ZOOM_UPDATE_PROJECT"
	// SlugUpdateProjectCollaborators is the Composio tool slug for Update project collaborators.
	SlugUpdateProjectCollaborators = "ZOOM_UPDATE_PROJECT_COLLABORATORS"
	// SlugUpdateTask is the Composio tool slug for Update task.
	SlugUpdateTask = "ZOOM_UPDATE_TASK"
	// SlugUpdateWhiteboardCollaborator is the Composio tool slug for Update whiteboard collaborator.
	SlugUpdateWhiteboardCollaborator = "ZOOM_UPDATE_WHITEBOARD_COLLABORATOR"
	// SlugUpdateWhiteboardShareSettings is the Composio tool slug for Update whiteboard share settings.
	SlugUpdateWhiteboardShareSettings = "ZOOM_UPDATE_WHITEBOARD_SHARE_SETTINGS"
	// SlugUpdateZRAConversationComment is the Composio tool slug for Update ZRA conversation comment.
	SlugUpdateZRAConversationComment = "ZOOM_UPDATE_ZRA_CONVERSATION_COMMENT"
	// SlugUpdateZRAConversationHost is the Composio tool slug for Update ZRA conversation host.
	SlugUpdateZRAConversationHost = "ZOOM_UPDATE_ZRA_CONVERSATION_HOST"
	// SlugUploadWhiteboardFile is the Composio tool slug for Upload Whiteboard File.
	SlugUploadWhiteboardFile = "ZOOM_UPLOAD_WHITEBOARD_FILE"
	// SlugValidateMarketplaceAppManifest is the Composio tool slug for Validate marketplace app manifest.
	SlugValidateMarketplaceAppManifest = "ZOOM_VALIDATE_MARKETPLACE_APP_MANIFEST"
)

// AddMeetingRegistrantParams holds input parameters for [Client.AddMeetingRegistrant] (ZOOM_ADD_A_MEETING_REGISTRANT).
type AddMeetingRegistrantParams struct {
	// Org: The registrant's organization.
	Org string `json:"org,omitzero"`
	// Zip: The registrant's ZIP or postal code.
	Zip string `json:"zip,omitzero"`
	// City: The registrant's city.
	City string `json:"city,omitzero"`
	// Email: The registrant's email address.
	Email string `json:"email"`
	// Phone: The registrant's phone number.
	Phone string `json:"phone,omitzero"`
	// State: The registrant's state or province.
	State string `json:"state,omitzero"`
	// Address: The registrant's address.
	Address string `json:"address,omitzero"`
	// Country: The registrant's two-letter [country code](https://marketplace.zoom.us/docs/api-reference/other-references/abbreviation-lists#countries).
	Country string `json:"country,omitzero"`
	// Comments: The registrant's questions and comments.
	Comments string `json:"comments,omitzero"`
	// Industry: The registrant's industry.
	Industry string `json:"industry,omitzero"`
	// Language: The registrant's language preference for confirmation emails: * `en-US` &mdash; English (US) * `de-DE` &mdash; German (Germany) *...
	Language string `json:"language,omitzero"`
	// JobTitle: The registrant's job title.
	JobTitle string `json:"job_title,omitzero"`
	// LastName: The registrant's last name.
	LastName string `json:"last_name"`
	// FirstName: The registrant's first name.
	FirstName string `json:"first_name"`
	// MeetingID: The meeting's ID.
	MeetingID int64 `json:"meeting_id"`
	// AutoApprove: If a meeting was scheduled with the `approval_type` field value of `1` (manual approval) but you want to automatically approve meeting...
	AutoApprove *bool `json:"auto_approve,omitzero"`
	// OccurrenceIDs: A comma-separated list of meeting occurrence IDs.
	OccurrenceIDs string `json:"occurrence_ids,omitzero"`
	// NoOfEmployees: The registrant's number of employees: * `1-20` * `21-50` * `51-100` * `101-500` * `500-1,000` * `1,001-5,000` * `5,001-10,000` * `More...
	NoOfEmployees string `json:"no_of_employees,omitzero"`
	// CustomQuestions: Information about custom questions.
	CustomQuestions []json.RawMessage `json:"custom_questions,omitzero"`
	// PurchasingTimeFrame: The registrant's purchasing time frame: * `Within a month` * `1-3 months` * `4-6 months` * `More than 6 months` * `No timeframe`.
	PurchasingTimeFrame string `json:"purchasing_time_frame,omitzero"`
	// RoleInPurchaseProcess: The registrant's role in the purchase process: * `Decision Maker` * `Evaluator/Recommender` * `Influencer` * `Not involved`.
	RoleInPurchaseProcess string `json:"role_in_purchase_process,omitzero"`
}

// AddMeetingRegistrant executes ZOOM_ADD_A_MEETING_REGISTRANT (Add a meeting registrant).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) AddMeetingRegistrant(ctx context.Context, in AddMeetingRegistrantParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Email) == "" {
		return ToolResult{}, nil, errors.New("zoom: email is required")
	}
	if strings.TrimSpace(in.LastName) == "" {
		return ToolResult{}, nil, errors.New("zoom: last_name is required")
	}
	if strings.TrimSpace(in.FirstName) == "" {
		return ToolResult{}, nil, errors.New("zoom: first_name is required")
	}
	return c.execute(ctx, SlugAddMeetingRegistrant, in)
}

// AddProjectCollaboratorsParams holds input parameters for [Client.AddProjectCollaborators] (ZOOM_ADD_PROJECT_COLLABORATORS).
type AddProjectCollaboratorsParams struct {
	// ProjectID: The unique identifier of the whiteboard project.
	ProjectID string `json:"project_id"`
	// Collaborators: List of users to add as collaborators with their email addresses and roles.
	Collaborators []json.RawMessage `json:"collaborators"`
	// InviteMessage: A custom message to include with the project invitation.
	InviteMessage string `json:"invite_message,omitzero"`
	// SkipNotifications: If set to true, collaborators will not receive email notifications about the invitation.
	SkipNotifications *bool `json:"skip_notifications,omitzero"`
}

// AddProjectCollaborators executes ZOOM_ADD_PROJECT_COLLABORATORS (Add project collaborators).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AddProjectCollaborators(ctx context.Context, in AddProjectCollaboratorsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ProjectID) == "" {
		return ToolResult{}, nil, errors.New("zoom: project_id is required")
	}
	if len(in.Collaborators) == 0 {
		return ToolResult{}, nil, errors.New("zoom: collaborators is required")
	}
	return c.execute(ctx, SlugAddProjectCollaborators, in)
}

// AddWebinarRegistrantParams holds input parameters for [Client.AddWebinarRegistrant] (ZOOM_ADD_A_WEBINAR_REGISTRANT).
type AddWebinarRegistrantParams struct {
	// Org: The registrant's organization.
	Org string `json:"org,omitzero"`
	// Zip: The registrant's ZIP or postal code.
	Zip string `json:"zip,omitzero"`
	// City: The registrant's city.
	City string `json:"city,omitzero"`
	// Email: The registrant's email address.
	Email string `json:"email"`
	// Phone: The registrant's phone number.
	Phone string `json:"phone,omitzero"`
	// State: The registrant's state or province.
	State string `json:"state,omitzero"`
	// Address: The registrant's address.
	Address string `json:"address,omitzero"`
	// Country: The registrant's two-letter [country code](https://developers.zoom.us/docs/api/rest/other-references/abbreviation-lists/#countries).
	Country string `json:"country,omitzero"`
	// Comments: The registrant's questions and comments.
	Comments string `json:"comments,omitzero"`
	// Industry: The registrant's industry.
	Industry string `json:"industry,omitzero"`
	// Language: The registrant's language preference for confirmation emails: * `en-US` - English (US) * `de-DE` - German (Germany) * `es-ES` - Spanish...
	Language string `json:"language,omitzero"`
	// JobTitle: The registrant's job title.
	JobTitle string `json:"job_title,omitzero"`
	// LastName: The registrant's last name.
	LastName string `json:"last_name,omitzero"`
	// SourceID: The tracking source's unique identifier.
	SourceID string `json:"source_id,omitzero"`
	// FirstName: The registrant's first name.
	FirstName string `json:"first_name"`
	// WebinarID: The webinar's ID.
	WebinarID string `json:"webinar_id"`
	// OccurrenceIDs: A comma-separated list of webinar occurrence IDs.
	OccurrenceIDs string `json:"occurrence_ids,omitzero"`
	// NoOfEmployees: The registrant's number of employees: * `1-20` * `21-50` * `51-100` * `101-500` * `500-1,000` * `1,001-5,000` * `5,001-10,000` * `More...
	NoOfEmployees string `json:"no_of_employees,omitzero"`
	// CustomQuestions: Information about custom questions.
	CustomQuestions []json.RawMessage `json:"custom_questions,omitzero"`
	// PurchasingTimeFrame: The registrant's purchasing time frame: * `Within a month` * `1-3 months` * `4-6 months` * `More than 6 months` * `No timeframe`.
	PurchasingTimeFrame string `json:"purchasing_time_frame,omitzero"`
	// RoleInPurchaseProcess: The registrant's role in the purchase process: * `Decision Maker` * `Evaluator/Recommender` * `Influencer` * `Not involved`.
	RoleInPurchaseProcess string `json:"role_in_purchase_process,omitzero"`
}

// AddWebinarRegistrant executes ZOOM_ADD_A_WEBINAR_REGISTRANT (Add a webinar registrant).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) AddWebinarRegistrant(ctx context.Context, in AddWebinarRegistrantParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Email) == "" {
		return ToolResult{}, nil, errors.New("zoom: email is required")
	}
	if strings.TrimSpace(in.FirstName) == "" {
		return ToolResult{}, nil, errors.New("zoom: first_name is required")
	}
	if strings.TrimSpace(in.WebinarID) == "" {
		return ToolResult{}, nil, errors.New("zoom: webinar_id is required")
	}
	return c.execute(ctx, SlugAddWebinarRegistrant, in)
}

// AddWhiteboardCollaboratorParams holds input parameters for [Client.AddWhiteboardCollaborator] (ZOOM_ADD_WHITEBOARD_COLLABORATOR).
type AddWhiteboardCollaboratorParams struct {
	// Collaborators: List of users or channels to add as collaborators.
	Collaborators []json.RawMessage `json:"collaborators"`
	// WhiteboardID: The unique identifier of the whiteboard.
	WhiteboardID string `json:"whiteboard_id"`
	// InviteMessage: A custom message to include with the collaborator invitation.
	InviteMessage string `json:"invite_message,omitzero"`
	// SkipNotifications: If true, collaborators will not receive email or in-app notifications about the invitation.
	SkipNotifications *bool `json:"skip_notifications,omitzero"`
}

// AddWhiteboardCollaborator executes ZOOM_ADD_WHITEBOARD_COLLABORATOR (Add whiteboard collaborator).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AddWhiteboardCollaborator(ctx context.Context, in AddWhiteboardCollaboratorParams) (ToolResult, *composio.Response, error) {
	if len(in.Collaborators) == 0 {
		return ToolResult{}, nil, errors.New("zoom: collaborators is required")
	}
	if strings.TrimSpace(in.WhiteboardID) == "" {
		return ToolResult{}, nil, errors.New("zoom: whiteboard_id is required")
	}
	return c.execute(ctx, SlugAddWhiteboardCollaborator, in)
}

// ApplyWhiteboardClassificationParams holds input parameters for [Client.ApplyWhiteboardClassification] (ZOOM_APPLY_CLASSIFICATION_TO_WHITEBOARD).
type ApplyWhiteboardClassificationParams struct {
	// WhiteboardID: The whiteboard's unique identifier.
	WhiteboardID string `json:"whiteboard_id"`
	// ClassificationID: The unique identifier of the classification label to apply to the whiteboard.
	ClassificationID string `json:"classification_id"`
}

// ApplyWhiteboardClassification executes ZOOM_APPLY_CLASSIFICATION_TO_WHITEBOARD (Apply classification to whiteboard).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) ApplyWhiteboardClassification(ctx context.Context, in ApplyWhiteboardClassificationParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.WhiteboardID) == "" {
		return ToolResult{}, nil, errors.New("zoom: whiteboard_id is required")
	}
	if strings.TrimSpace(in.ClassificationID) == "" {
		return ToolResult{}, nil, errors.New("zoom: classification_id is required")
	}
	return c.execute(ctx, SlugApplyWhiteboardClassification, in)
}

// CreateIQConversationParams holds input parameters for [Client.CreateIQConversation] (ZOOM_CREATE_IQ_CONVERSATION).
type CreateIQConversationParams struct {
	// Topic: Topic or title of the conversation.
	Topic string `json:"topic,omitzero"`
	// HostID: User ID of the conversation host.
	HostID string `json:"host_id,omitzero"`
	// Duration: Duration of the conversation in seconds.
	Duration *int64 `json:"duration,omitzero"`
	// MeetingID: Meeting ID to associate with this conversation.
	MeetingID string `json:"meeting_id,omitzero"`
	// StartTime: Conversation start time in ISO 8601 date-time format (e.g., 2024-01-15T10:30:00Z).
	StartTime string `json:"start_time,omitzero"`
	// PrimaryLanguage: Primary language code for the conversation (e.g., 'en', 'es', 'fr').
	PrimaryLanguage string `json:"primary_language,omitzero"`
	// ConversationType: Type of conversation (e.g., 'meeting', 'phone', 'external').
	ConversationType string `json:"conversation_type,omitzero"`
}

// CreateIQConversation executes ZOOM_CREATE_IQ_CONVERSATION (Create IQ conversation).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Zoom toolkit documentation. Prefer [Client.CreateZRAConversation].
func (c *Client) CreateIQConversation(ctx context.Context, in CreateIQConversationParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugCreateIQConversation, in)
}

// CreateIQConversationCommentParams holds input parameters for [Client.CreateIQConversationComment] (ZOOM_CREATE_IQ_CONVERSATION_COMMENT).
type CreateIQConversationCommentParams struct {
	// Comment: The text content of the comment to add to the conversation.
	Comment string `json:"comment"`
	// IsPrivate: Whether the comment is private (visible only to specific users) or public (visible to all conversation participants).
	IsPrivate *bool `json:"is_private,omitzero"`
	// ConversationID: The conversation's unique identifier.
	ConversationID string `json:"conversation_id"`
	// MentionTeamIDs: Array of team IDs to mention in the comment.
	MentionTeamIDs []string `json:"mention_team_ids,omitzero"`
	// MentionUserIDs: Array of user IDs to mention in the comment.
	MentionUserIDs []string `json:"mention_user_ids,omitzero"`
	// ParentCommentID: Parent comment ID for threaded replies.
	ParentCommentID string `json:"parent_comment_id,omitzero"`
	// TimeInRecording: Timestamp in the recording where the comment should be anchored.
	TimeInRecording string `json:"time_in_recording,omitzero"`
}

// CreateIQConversationComment executes ZOOM_CREATE_IQ_CONVERSATION_COMMENT (Create IQ conversation comment).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Zoom toolkit documentation. Prefer [Client.CreateZRAConversationComment].
func (c *Client) CreateIQConversationComment(ctx context.Context, in CreateIQConversationCommentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Comment) == "" {
		return ToolResult{}, nil, errors.New("zoom: comment is required")
	}
	if strings.TrimSpace(in.ConversationID) == "" {
		return ToolResult{}, nil, errors.New("zoom: conversation_id is required")
	}
	return c.execute(ctx, SlugCreateIQConversationComment, in)
}

// CreateIQUserConversationParams holds input parameters for [Client.CreateIQUserConversation] (ZOOM_CREATE_IQ_USER_CONVERSATION).
type CreateIQUserConversationParams struct {
	// ID: The user ID or email address of the user.
	ID string `json:"id,omitzero"`
	// Type: The type of conversation (e.g., 'meeting', 'phone_call').
	Type string `json:"type,omitzero"`
	// Topic: The topic or title of the conversation.
	Topic string `json:"topic,omitzero"`
}

// CreateIQUserConversation executes ZOOM_CREATE_IQ_USER_CONVERSATION (Create IQ user conversation).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Zoom toolkit documentation. Prefer [Client.CreateZRAUserConversation].
func (c *Client) CreateIQUserConversation(ctx context.Context, in CreateIQUserConversationParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugCreateIQUserConversation, in)
}

// CreateMeetingParams holds input parameters for [Client.CreateMeeting] (ZOOM_CREATE_A_MEETING).
type CreateMeetingParams struct {
	// Type: The type of meeting.
	Type *int64 `json:"type,omitzero"`
	// Topic: The meeting's topic.
	Topic string `json:"topic,omitzero"`
	// Agenda: The meeting's agenda.
	Agenda string `json:"agenda,omitzero"`
	// UserID: The user's user ID or email address.
	UserID string `json:"user_id,omitzero"`
	// Duration: The meeting's scheduled duration, in minutes.
	Duration *int64 `json:"duration,omitzero"`
	// Password: The passcode required to join the meeting.
	Password string `json:"password,omitzero"`
	// Timezone: The timezone to assign to the `start_time` value.
	Timezone string `json:"timezone,omitzero"`
	// StartTime: The meeting's start time.
	StartTime string `json:"start_time,omitzero"`
	// TemplateID: The account admin meeting template ID used to schedule a meeting using a [meeting...
	TemplateID string `json:"template_id,omitzero"`
	// PreSchedule: Whether to create a prescheduled meeting via the [GSuite...
	PreSchedule *bool `json:"pre_schedule,omitzero"`
	// ScheduleFor: The email address or user ID of the user to schedule a meeting for.
	ScheduleFor string `json:"schedule_for,omitzero"`
	// SettingsAudio: How participants join the audio portion of the meeting.
	SettingsAudio string `json:"settings__audio,omitzero"`
	// TrackingFields: Information about the meeting's tracking fields.
	TrackingFields []json.RawMessage `json:"tracking_fields,omitzero"`
	// DefaultPassword: Whether to generate a default passcode using the user's settings.
	DefaultPassword *bool `json:"default_password,omitzero"`
	// RecurrenceType: Recurrence meeting types.
	RecurrenceType *int64 `json:"recurrence__type,omitzero"`
	// SettingsUsePmi: Whether to use a [Personal Meeting ID...
	SettingsUsePmi *bool `json:"settings__use__pmi,omitzero"`
	// SettingsJbhTime: If the value of the `join_before_host` field is `true`, this field indicates the time limits when a participant can join a meeting...
	SettingsJbhTime *int64 `json:"settings__jbh__time,omitzero"`
	// SettingsResources: The meeting's resources.
	SettingsResources []json.RawMessage `json:"settings__resources,omitzero"`
	// SettingsWatermark: Whether to add a watermark when viewing a shared screen.
	SettingsWatermark *bool `json:"settings__watermark,omitzero"`
	// SettingsCnMeeting: Whether to host the meeting in China (CN).
	SettingsCnMeeting *bool `json:"settings__cn__meeting,omitzero"`
	// SettingsFocusMode: Whether to enable the [**Focus Mode** feature](https://support.zoom.us/hc/en-us/articles/360061113751-Using-focus-mode) when the meeting...
	SettingsFocusMode *bool `json:"settings__focus__mode,omitzero"`
	// SettingsHostVideo: Whether to start meetings with the host video on.
	SettingsHostVideo *bool `json:"settings__host__video,omitzero"`
	// SettingsInMeeting: Whether to host the meeting in India (IN).
	SettingsInMeeting *bool `json:"settings__in__meeting,omitzero"`
	// RecurrenceEndTimes: Select how many times the meeting should recur before it is canceled.
	RecurrenceEndTimes *int64 `json:"recurrence__end__times,omitzero"`
	// SettingsContactName: The contact name for meeting registration.
	SettingsContactName string `json:"settings__contact__name,omitzero"`
	// SettingsWaitingRoom: Whether to enable the [**Waiting Room** feature](https://support.zoom.us/hc/en-us/articles/115000332726-Waiting-Room).
	SettingsWaitingRoom *bool `json:"settings__waiting__room,omitzero"`
	// RecurrenceMonthlyDay: Use this field **only if you're scheduling a recurring meeting of type** `3` to state the day in a month when the meeting should recur.
	RecurrenceMonthlyDay *int64 `json:"recurrence__monthly__day,omitzero"`
	// RecurrenceWeeklyDays: This field is required if you're scheduling a recurring meeting of type `2` to state the days of the week when the meeting should repeat.
	RecurrenceWeeklyDays string `json:"recurrence__weekly__days,omitzero"`
	// SettingsApprovalType: Enable meeting registration approval.
	SettingsApprovalType *int64 `json:"settings__approval__type,omitzero"`
	// SettingsContactEmail: The contact email address for meeting registration.
	SettingsContactEmail string `json:"settings__contact__email,omitzero"`
	// RecurrenceMonthlyWeek: Use this field **only if you're scheduling a recurring meeting of type** `3` to state the week of the month when the meeting should recur.
	RecurrenceMonthlyWeek *int64 `json:"recurrence__monthly__week,omitzero"`
	// SettingsAutoRecording: The automatic recording settings.
	SettingsAutoRecording string `json:"settings__auto__recording,omitzero"`
	// SettingsEncryptionType: The type of [end-to-end (E2EE) encryption](https://support.zoom.us/hc/en-us/articles/360048660871) to use for the meeting.
	SettingsEncryptionType string `json:"settings__encryption__type,omitzero"`
	// SettingsPrivateMeeting: Whether to set the meeting as private.
	SettingsPrivateMeeting *bool `json:"settings__private__meeting,omitzero"`
	// RecurrenceEndDateTime: Select the final date when the meeting will recur before it is canceled.
	RecurrenceEndDateTime string `json:"recurrence__end__date__time,omitzero"`
	// SettingsInternalMeeting: Whether to set the meeting as an internal meeting.
	SettingsInternalMeeting *bool `json:"settings__internal__meeting,omitzero"`
	// SettingsMeetingInvitees: A list of the meeting's invitees.
	SettingsMeetingInvitees []json.RawMessage `json:"settings__meeting__invitees,omitzero"`
	// SettingsMuteUponEntry: Whether to mute participants upon entry.
	SettingsMuteUponEntry *bool `json:"settings__mute__upon__entry,omitzero"`
	// RecurrenceRepeatInterval: Define the interval when the meeting should recur.
	RecurrenceRepeatInterval *int64 `json:"recurrence__repeat__interval,omitzero"`
	// SettingsAlternativeHosts: A semicolon-separated list of the meeting's alternative hosts" email addresses or IDs.
	SettingsAlternativeHosts string `json:"settings__alternative__hosts,omitzero"`
	// SettingsJoinBeforeHost: Whether participants can join the meeting before its host.
	SettingsJoinBeforeHost *bool `json:"settings__join__before__host,omitzero"`
	// SettingsParticipantVideo: Whether to start meetings with the participant video on.
	SettingsParticipantVideo *bool `json:"settings__participant__video,omitzero"`
	// SettingsRegistrationType: The meeting's registration type.
	SettingsRegistrationType *int64 `json:"settings__registration__type,omitzero"`
	// SettingsCloseRegistration: Whether to close registration after the event date.
	SettingsCloseRegistration *bool `json:"settings__close__registration,omitzero"`
	// SettingsEmailNotification: Whether to send email notifications to [alternative hosts](https://support.zoom.us/hc/en-us/articles/208220166) and [users with...
	SettingsEmailNotification *bool `json:"settings__email__notification,omitzero"`
	// SettingsShowShareButton: Whether to include social media sharing buttons on the meeting's registration page.
	SettingsShowShareButton *bool `json:"settings__show__share__button,omitzero"`
	// RecurrenceMonthlyWeekDay: Use this field **only if you're scheduling a recurring meeting of type** `3` to state a specific day in a week when the monthly meeting...
	RecurrenceMonthlyWeekDay *int64 `json:"recurrence__monthly__week__day,omitzero"`
	// SettingsBreakoutRoomRooms: Information about the breakout rooms.
	SettingsBreakoutRoomRooms []json.RawMessage `json:"settings__breakout__room__rooms,omitzero"`
	// SettingsAuthenticationOption: If the `meeting_authentication` value is `true`, the type of authentication required for users to join a meeting.
	SettingsAuthenticationOption string `json:"settings__authentication__option,omitzero"`
	// SettingsBreakoutRoomEnable: Whether to enable the [**Breakout Room...
	SettingsBreakoutRoomEnable *bool `json:"settings__breakout__room__enable,omitzero"`
	// SettingsAudioConferenceInfo: Third party audio conference info.
	SettingsAudioConferenceInfo string `json:"settings__audio__conference__info,omitzero"`
	// SettingsAuthenticationDomains: The meeting's authenticated domains.
	SettingsAuthenticationDomains string `json:"settings__authentication__domains,omitzero"`
	// SettingsMeetingAuthentication: If true, only [authenticated](https://support.zoom.us/hc/en-us/articles/360037117472-Authentication-Profiles-for-Meetings-and-Webinars)...
	SettingsMeetingAuthentication *bool `json:"settings__meeting__authentication,omitzero"`
	// SettingsAllowMultipleDevices: Whether to allow attendees to join a meeting from multiple devices.
	SettingsAllowMultipleDevices *bool `json:"settings__allow__multiple__devices,omitzero"`
	// SettingsHostSaveVideoOrder: Whether the **Allow host to save video order** feature is enabled.
	SettingsHostSaveVideoOrder *bool `json:"settings__host__save__video__order,omitzero"`
	// SettingsAuthenticationException: A list of participants that can bypass meeting authentication.
	SettingsAuthenticationException []json.RawMessage `json:"settings__authentication__exception,omitzero"`
	// SettingsPushChangeToCalendar: Whether to push meeting changes to the calendar.
	SettingsPushChangeToCalendar *bool `json:"settings__push__change__to__calendar,omitzero"`
	// SettingsGlobalDialInCountries: A list of available global dial-in countries.
	SettingsGlobalDialInCountries []string `json:"settings__global__dial__in__countries,omitzero"`
	// SettingsAutoStartMeetingSummary: Whether to automatically start a meeting summary.
	SettingsAutoStartMeetingSummary *bool `json:"settings__auto__start__meeting__summary,omitzero"`
	// SettingsParticipantFocusedMeeting: Whether to set the meeting as a participant focused meeting.
	SettingsParticipantFocusedMeeting *bool `json:"settings__participant__focused__meeting,omitzero"`
	// SettingsAlternativeHostUpdatePolls: Whether the **Allow alternative hosts to add or edit polls** feature is enabled.
	SettingsAlternativeHostUpdatePolls *bool `json:"settings__alternative__host__update__polls,omitzero"`
	// SettingsLanguageInterpretationEnable: Whether to enable [language...
	SettingsLanguageInterpretationEnable *bool `json:"settings__language__interpretation__enable,omitzero"`
	// SettingsRegistrantsConfirmationEmail: Whether to send registrants an email confirmation.
	SettingsRegistrantsConfirmationEmail *bool `json:"settings__registrants__confirmation__email,omitzero"`
	// SettingsRegistrantsEmailNotification: Whether to send registrants email notifications about their registration approval, cancellation, or rejection.
	SettingsRegistrantsEmailNotification *bool `json:"settings__registrants__email__notification,omitzero"`
	// SettingsAdditionalDataCenterRegions: Add additional meeting [data center...
	SettingsAdditionalDataCenterRegions []string `json:"settings__additional__data__center__regions,omitzero"`
	// SettingsContinuousMeetingChatEnable: Whether to enable the **Enable continuous meeting chat** setting.
	SettingsContinuousMeetingChatEnable *bool `json:"settings__continuous__meeting__chat__enable,omitzero"`
	// SettingsApprovedDeniedRegionsDeniedList: The list of blocked countries or regions.
	SettingsApprovedDeniedRegionsDeniedList []string `json:"settings__approved_denied_regions__denied__list,omitzero"`
	// SettingsAutoStartAiCompanionQuestions: Whether to automatically start AI Companion questions.
	SettingsAutoStartAiCompanionQuestions *bool `json:"settings__auto__start__ai__companion__questions,omitzero"`
	// SettingsLanguageInterpretationInterpreters: Information about the meeting's language interpreters.
	SettingsLanguageInterpretationInterpreters []json.RawMessage `json:"settings__language__interpretation__interpreters,omitzero"`
	// SettingsSignLanguageInterpretationEnable: Whether to enable [sign language...
	SettingsSignLanguageInterpretationEnable *bool `json:"settings__sign__language__interpretation__enable,omitzero"`
	// SettingsAlternativeHostsEmailNotification: Whether to send email notifications to alternative hosts.
	SettingsAlternativeHostsEmailNotification *bool `json:"settings__alternative__hosts__email__notification,omitzero"`
	// SettingsApprovedDeniedRegionsApprovedList: The list of approved countries or regions.
	SettingsApprovedDeniedRegionsApprovedList []string `json:"settings__approved_denied_regions__approved__list,omitzero"`
	// SettingsMeetingChatAutoAddExternalUsers: Whether to enable the **Automatically add invited external users** setting.
	SettingsMeetingChatAutoAddExternalUsers *bool `json:"settings__meeting__chat__auto__add__external__users,omitzero"`
	// SettingsSignLanguageInterpretationInterpreters: Information about the meeting's sign language interpreters.
	SettingsSignLanguageInterpretationInterpreters []json.RawMessage `json:"settings__sign__language__interpretation__interpreters,omitzero"`
	// SettingsApprovedOrDeniedCountriesOrRegionsEnable: Whether to enable the [**Approve or block entry for users from specific...
	SettingsApprovedOrDeniedCountriesOrRegionsEnable *bool `json:"settings__approved__or__denied__countries__or__regions__enable,omitzero"`
	// SettingsApprovedOrDeniedCountriesOrRegionsMethod: Whether to allow or block users from specific countries or regions.
	SettingsApprovedOrDeniedCountriesOrRegionsMethod string `json:"settings__approved__or__denied__countries__or__regions__method,omitzero"`
}

// CreateMeeting executes ZOOM_CREATE_A_MEETING (Create a meeting).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateMeeting(ctx context.Context, in CreateMeetingParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugCreateMeeting, in)
}

// CreateProjectParams holds input parameters for [Client.CreateProject] (ZOOM_CREATE_PROJECT).
type CreateProjectParams struct {
	// OwnerEmail: Email address of the project owner.
	OwnerEmail string `json:"owner_email,omitzero"`
	// ProjectName: The name of the whiteboard project.
	ProjectName string `json:"project_name"`
	// Collaborators: List of collaborators to add to the project.
	Collaborators []json.RawMessage `json:"collaborators,omitzero"`
	// InviteMessage: The invite message to send to collaborators.
	InviteMessage string `json:"invite_message,omitzero"`
	// WhiteboardIDs: List of whiteboard IDs to add to the project.
	WhiteboardIDs []string `json:"whiteboard_ids,omitzero"`
	// SkipNotifications: If set to true, collaborators will not receive notifications when added to the project.
	SkipNotifications *bool `json:"skip_notifications,omitzero"`
}

// CreateProject executes ZOOM_CREATE_PROJECT (Create whiteboard project).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateProject(ctx context.Context, in CreateProjectParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ProjectName) == "" {
		return ToolResult{}, nil, errors.New("zoom: project_name is required")
	}
	return c.execute(ctx, SlugCreateProject, in)
}

// CreateWhiteboardParams holds input parameters for [Client.CreateWhiteboard] (ZOOM_CREATE_WHITEBOARD).
type CreateWhiteboardParams struct {
	// Name: The whiteboard name.
	Name string `json:"name,omitzero"`
}

// CreateWhiteboard executes ZOOM_CREATE_WHITEBOARD (Create a whiteboard).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateWhiteboard(ctx context.Context, in CreateWhiteboardParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugCreateWhiteboard, in)
}

// CreateWhiteboardExportParams holds input parameters for [Client.CreateWhiteboardExport] (ZOOM_CREATE_WHITEBOARD_EXPORT).
type CreateWhiteboardExportParams struct {
	// WhiteboardIDs: The list of whiteboard IDs to export.
	WhiteboardIDs []string `json:"whiteboard_ids"`
}

// CreateWhiteboardExport executes ZOOM_CREATE_WHITEBOARD_EXPORT (Create whiteboard export).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateWhiteboardExport(ctx context.Context, in CreateWhiteboardExportParams) (ToolResult, *composio.Response, error) {
	if len(in.WhiteboardIDs) == 0 {
		return ToolResult{}, nil, errors.New("zoom: whiteboard_ids is required")
	}
	return c.execute(ctx, SlugCreateWhiteboardExport, in)
}

// CreateZRACRMAccountsParams holds input parameters for [Client.CreateZRACRMAccounts] (ZOOM_CREATE_ZRA_CRM_ACCOUNTS).
type CreateZRACRMAccountsParams struct {
	// Data: Array of CRM account objects to create or update.
	Data []json.RawMessage `json:"data"`
}

// CreateZRACRMAccounts executes ZOOM_CREATE_ZRA_CRM_ACCOUNTS (Create ZRA CRM accounts).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) CreateZRACRMAccounts(ctx context.Context, in CreateZRACRMAccountsParams) (ToolResult, *composio.Response, error) {
	if len(in.Data) == 0 {
		return ToolResult{}, nil, errors.New("zoom: data is required")
	}
	return c.execute(ctx, SlugCreateZRACRMAccounts, in)
}

// CreateZRACRMContactsParams holds input parameters for [Client.CreateZRACRMContacts] (ZOOM_CREATE_ZRA_CRM_CONTACTS).
type CreateZRACRMContactsParams struct {
	// Data: Array of CRM contact objects.
	Data []json.RawMessage `json:"data"`
}

// CreateZRACRMContacts executes ZOOM_CREATE_ZRA_CRM_CONTACTS (Create ZRA CRM contacts).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) CreateZRACRMContacts(ctx context.Context, in CreateZRACRMContactsParams) (ToolResult, *composio.Response, error) {
	if len(in.Data) == 0 {
		return ToolResult{}, nil, errors.New("zoom: data is required")
	}
	return c.execute(ctx, SlugCreateZRACRMContacts, in)
}

// CreateZRACRMDealsParams holds input parameters for [Client.CreateZRACRMDeals] (ZOOM_CREATE_ZRA_CRM_DEALS).
type CreateZRACRMDealsParams struct {
	// Data: List of CRM deal objects for bulk import or deletion.
	Data []json.RawMessage `json:"data"`
}

// CreateZRACRMDeals executes ZOOM_CREATE_ZRA_CRM_DEALS (Create ZRA CRM deals).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) CreateZRACRMDeals(ctx context.Context, in CreateZRACRMDealsParams) (ToolResult, *composio.Response, error) {
	if len(in.Data) == 0 {
		return ToolResult{}, nil, errors.New("zoom: data is required")
	}
	return c.execute(ctx, SlugCreateZRACRMDeals, in)
}

// CreateZRACRMLeadsParams holds input parameters for [Client.CreateZRACRMLeads] (ZOOM_CREATE_ZRA_CRM_LEADS).
type CreateZRACRMLeadsParams struct {
	// Data: Array of CRM lead objects to bulk import.
	Data []json.RawMessage `json:"data"`
}

// CreateZRACRMLeads executes ZOOM_CREATE_ZRA_CRM_LEADS (Bulk import ZRA CRM leads).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) CreateZRACRMLeads(ctx context.Context, in CreateZRACRMLeadsParams) (ToolResult, *composio.Response, error) {
	if len(in.Data) == 0 {
		return ToolResult{}, nil, errors.New("zoom: data is required")
	}
	return c.execute(ctx, SlugCreateZRACRMLeads, in)
}

// CreateZRACRMSettingsParams holds input parameters for [Client.CreateZRACRMSettings] (ZOOM_CREATE_ZRA_CRM_SETTINGS).
type CreateZRACRMSettingsParams struct {
	// CRMName: Display name for the CRM type.
	CRMName string `json:"crm_name,omitzero"`
	// CRMType: CRM type identifier, 1-16 alphanumeric characters, must start with letter (e.g., 'oracle', 'salesforce').
	CRMType string `json:"crm_type"`
	// DealStages: Array of deal stage definitions.
	DealStages []json.RawMessage `json:"deal_stages"`
	// CurrencyType: Currency unit to use (e.g., 'USD', 'EUR', 'JPY').
	CurrencyType string `json:"currency_type,omitzero"`
	// URLPatternDeal: URL pattern template for opening deal objects in the CRM.
	URLPatternDeal string `json:"url_pattern_deal,omitzero"`
	// URLPatternLead: URL pattern template for opening lead objects in the CRM.
	URLPatternLead string `json:"url_pattern_lead,omitzero"`
	// URLPatternAccount: URL pattern template for opening account objects in the CRM.
	URLPatternAccount string `json:"url_pattern_account,omitzero"`
	// URLPatternContact: URL pattern template for opening contact objects in the CRM.
	URLPatternContact string `json:"url_pattern_contact,omitzero"`
}

// CreateZRACRMSettings executes ZOOM_CREATE_ZRA_CRM_SETTINGS (Create ZRA CRM settings).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateZRACRMSettings(ctx context.Context, in CreateZRACRMSettingsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CRMType) == "" {
		return ToolResult{}, nil, errors.New("zoom: crm_type is required")
	}
	if len(in.DealStages) == 0 {
		return ToolResult{}, nil, errors.New("zoom: deal_stages is required")
	}
	return c.execute(ctx, SlugCreateZRACRMSettings, in)
}

// CreateZRAConversationParams holds input parameters for [Client.CreateZRAConversation] (ZOOM_CREATE_ZRA_CONVERSATION).
type CreateZRAConversationParams struct {
	// DealID: Zoom deal ID to associate this conversation with a specific deal in your CRM.
	DealID string `json:"deal_id,omitzero"`
	// FileID: IQ file's unique identifier for uploading a recording file that was already uploaded to Zoom IQ.
	FileID string `json:"file_id,omitzero"`
	// HostID: Host user ID or email address.
	HostID string `json:"host_id,omitzero"`
	// Timeline: Speech timeline showing when each participant spoke during the recording.
	Timeline []json.RawMessage `json:"timeline,omitzero"`
	// Timezone: Time zone for formatting timestamps in the conversation analytics (e.g., 'America/New_York', 'Europe/London').
	Timezone string `json:"timezone,omitzero"`
	// DownloadURL: Third-party download URL for the recording file.
	DownloadURL string `json:"download_url,omitzero"`
	// Participants: List of participants in the conversation.
	Participants []json.RawMessage `json:"participants,omitzero"`
	// MeetingEndTime: End time of the meeting or call in ISO-8601 format.
	MeetingEndTime string `json:"meeting_end_time,omitzero"`
	// PrimaryLanguage: Supported primary languages for conversation analysis.
	PrimaryLanguage string `json:"primary_language,omitzero"`
	// ConversationType: Type of conversation to create.
	ConversationType string `json:"conversation_type"`
	// ConversationTopic: Topic or title of the meeting or phone call.
	ConversationTopic string `json:"conversation_topic,omitzero"`
	// MeetingStartTime: Start time of the meeting or call in ISO-8601 format (e.g., '2026-02-17T10:00:00Z').
	MeetingStartTime string `json:"meeting_start_time"`
}

// CreateZRAConversation executes ZOOM_CREATE_ZRA_CONVERSATION (Create ZRA conversation).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateZRAConversation(ctx context.Context, in CreateZRAConversationParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ConversationType) == "" {
		return ToolResult{}, nil, errors.New("zoom: conversation_type is required")
	}
	if strings.TrimSpace(in.MeetingStartTime) == "" {
		return ToolResult{}, nil, errors.New("zoom: meeting_start_time is required")
	}
	return c.execute(ctx, SlugCreateZRAConversation, in)
}

// CreateZRAConversationCommentParams holds input parameters for [Client.CreateZRAConversationComment] (ZOOM_CREATE_ZRA_CONVERSATION_COMMENT).
type CreateZRAConversationCommentParams struct {
	// ID: The conversation identifier for the Zoom Revenue Accelerator conversation.
	ID string `json:"id"`
	// Comment: The text content of the comment to add to the conversation.
	Comment string `json:"comment"`
	// IsPrivate: Whether the comment is private (visible only to specific users) or public (visible to all conversation participants).
	IsPrivate *bool `json:"is_private,omitzero"`
	// MentionTeamIDs: Array of team IDs to mention in the comment.
	MentionTeamIDs []string `json:"mention_team_ids,omitzero"`
	// MentionUserIDs: Array of user IDs to mention in the comment.
	MentionUserIDs []string `json:"mention_user_ids,omitzero"`
	// ParentCommentID: Parent comment ID for nested replies.
	ParentCommentID string `json:"parent_comment_id,omitzero"`
	// TimeInRecording: Timestamp in the recording where the comment should be anchored (format: HH:MM:SS).
	TimeInRecording string `json:"time_in_recording,omitzero"`
}

// CreateZRAConversationComment executes ZOOM_CREATE_ZRA_CONVERSATION_COMMENT (Create ZRA conversation comment).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateZRAConversationComment(ctx context.Context, in CreateZRAConversationCommentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("zoom: id is required")
	}
	if strings.TrimSpace(in.Comment) == "" {
		return ToolResult{}, nil, errors.New("zoom: comment is required")
	}
	return c.execute(ctx, SlugCreateZRAConversationComment, in)
}

// CreateZRAUserConversationParams holds input parameters for [Client.CreateZRAUserConversation] (ZOOM_CREATE_ZRA_USER_CONVERSATION).
type CreateZRAUserConversationParams struct {
	// ID: The user ID or 'me' to create a conversation for.
	ID string `json:"id"`
	// Topic: The conversation title/topic.
	Topic string `json:"topic"`
	// StartTime: Meeting start timestamp in ISO 8601 format (e.g., '2026-02-17T10:00:00Z').
	StartTime string `json:"start_time"`
}

// CreateZRAUserConversation executes ZOOM_CREATE_ZRA_USER_CONVERSATION (Create ZRA user conversation).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateZRAUserConversation(ctx context.Context, in CreateZRAUserConversationParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("zoom: id is required")
	}
	if strings.TrimSpace(in.Topic) == "" {
		return ToolResult{}, nil, errors.New("zoom: topic is required")
	}
	if strings.TrimSpace(in.StartTime) == "" {
		return ToolResult{}, nil, errors.New("zoom: start_time is required")
	}
	return c.execute(ctx, SlugCreateZRAUserConversation, in)
}

// DeleteIQConversationParams holds input parameters for [Client.DeleteIQConversation] (ZOOM_DELETE_IQ_CONVERSATION).
type DeleteIQConversationParams struct {
	// ID: The conversation ID to delete.
	ID string `json:"id"`
}

// DeleteIQConversation executes ZOOM_DELETE_IQ_CONVERSATION (Delete IQ conversation).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteIQConversation(ctx context.Context, in DeleteIQConversationParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("zoom: id is required")
	}
	return c.execute(ctx, SlugDeleteIQConversation, in)
}

// DeleteIQConversationCommentParams holds input parameters for [Client.DeleteIQConversationComment] (ZOOM_DELETE_IQ_CONVERSATION_COMMENT).
type DeleteIQConversationCommentParams struct {
	// CommentID: The comment's unique identifier within that conversation.
	CommentID string `json:"commentId"`
	// ConversationID: The conversation's unique identifier.
	ConversationID string `json:"conversationId"`
}

// DeleteIQConversationComment executes ZOOM_DELETE_IQ_CONVERSATION_COMMENT (Delete IQ conversation comment).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
//
// Deprecated: Marked deprecated in the Composio Zoom toolkit documentation. Prefer [Client.DeleteZRAConversationComment].
func (c *Client) DeleteIQConversationComment(ctx context.Context, in DeleteIQConversationCommentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CommentID) == "" {
		return ToolResult{}, nil, errors.New("zoom: commentId is required")
	}
	if strings.TrimSpace(in.ConversationID) == "" {
		return ToolResult{}, nil, errors.New("zoom: conversationId is required")
	}
	return c.execute(ctx, SlugDeleteIQConversationComment, in)
}

// DeleteIQDealActivitiesParams holds input parameters for [Client.DeleteIQDealActivities] (ZOOM_DELETE_IQ_DEAL_ACTIVITIES).
type DeleteIQDealActivitiesParams struct {
	// ID: The unique identifier of the deal whose activities should be deleted.
	ID string `json:"id"`
	// ActivityIDs: Comma-separated list of activity IDs to delete.
	ActivityIDs string `json:"activity_ids,omitzero"`
}

// DeleteIQDealActivities executes ZOOM_DELETE_IQ_DEAL_ACTIVITIES (Delete IQ deal activities).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
//
// Deprecated: Marked deprecated in the Composio Zoom toolkit documentation. Prefer [Client.DeleteZRADealActivities].
func (c *Client) DeleteIQDealActivities(ctx context.Context, in DeleteIQDealActivitiesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("zoom: id is required")
	}
	return c.execute(ctx, SlugDeleteIQDealActivities, in)
}

// DeleteMeetingParams holds input parameters for [Client.DeleteMeeting] (ZOOM_DELETE_A_MEETING).
type DeleteMeetingParams struct {
	// MeetingID: The meeting ID or meeting UUID to delete/cancel.
	MeetingID string `json:"meeting_id"`
	// OccurrenceID: The meeting occurrence ID to delete a specific occurrence of a recurring meeting.
	OccurrenceID string `json:"occurrence_id,omitzero"`
	// ScheduleForReminder: Whether to send a notification to the host and alternative hosts about the meeting cancellation.
	ScheduleForReminder *bool `json:"schedule_for_reminder,omitzero"`
	// CancelMeetingReminder: Whether to send a cancellation notification to meeting registrants.
	CancelMeetingReminder *bool `json:"cancel_meeting_reminder,omitzero"`
}

// DeleteMeeting executes ZOOM_DELETE_A_MEETING (Delete a meeting).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteMeeting(ctx context.Context, in DeleteMeetingParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.MeetingID) == "" {
		return ToolResult{}, nil, errors.New("zoom: meeting_id is required")
	}
	return c.execute(ctx, SlugDeleteMeeting, in)
}

// DeleteMeetingRecordingsParams holds input parameters for [Client.DeleteMeetingRecordings] (ZOOM_DELETE_MEETING_RECORDINGS).
type DeleteMeetingRecordingsParams struct {
	// Action: The delete action to perform: 'trash' (default) moves recordings to trash where they can be recovered; 'delete' permanently removes...
	Action string `json:"action,omitzero"`
	// MeetingID: The meeting ID or meeting UUID whose cloud recordings you want to delete.
	MeetingID string `json:"meetingId"`
}

// DeleteMeetingRecordings executes ZOOM_DELETE_MEETING_RECORDINGS (Delete meeting recordings).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteMeetingRecordings(ctx context.Context, in DeleteMeetingRecordingsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.MeetingID) == "" {
		return ToolResult{}, nil, errors.New("zoom: meetingId is required")
	}
	return c.execute(ctx, SlugDeleteMeetingRecordings, in)
}

// DeleteProjectParams holds input parameters for [Client.DeleteProject] (ZOOM_DELETE_PROJECT).
type DeleteProjectParams struct {
	// ProjectID: The project ID of the whiteboard project to delete.
	ProjectID string `json:"projectId"`
}

// DeleteProject executes ZOOM_DELETE_PROJECT (Delete whiteboard project).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteProject(ctx context.Context, in DeleteProjectParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ProjectID) == "" {
		return ToolResult{}, nil, errors.New("zoom: projectId is required")
	}
	return c.execute(ctx, SlugDeleteProject, in)
}

// DeleteProjectCollaboratorParams holds input parameters for [Client.DeleteProjectCollaborator] (ZOOM_DELETE_PROJECT_COLLABORATOR).
type DeleteProjectCollaboratorParams struct {
	// ProjectID: The unique identifier of the whiteboard project.
	ProjectID string `json:"project_id"`
	// CollaboratorID: The unique identifier of the collaborator to remove from the project.
	CollaboratorID string `json:"collaborator_id"`
}

// DeleteProjectCollaborator executes ZOOM_DELETE_PROJECT_COLLABORATOR (Remove project collaborator).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteProjectCollaborator(ctx context.Context, in DeleteProjectCollaboratorParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ProjectID) == "" {
		return ToolResult{}, nil, errors.New("zoom: project_id is required")
	}
	if strings.TrimSpace(in.CollaboratorID) == "" {
		return ToolResult{}, nil, errors.New("zoom: collaborator_id is required")
	}
	return c.execute(ctx, SlugDeleteProjectCollaborator, in)
}

// DeleteRecordingFileParams holds input parameters for [Client.DeleteRecordingFile] (ZOOM_DELETE_RECORDING_FILE).
type DeleteRecordingFileParams struct {
	// Action: The delete action to perform: 'trash' (default) moves the recording file to trash where it can be recovered; 'delete' permanently...
	Action string `json:"action,omitzero"`
	// MeetingID: The meeting ID or meeting UUID that contains the recording file you want to delete.
	MeetingID string `json:"meetingId"`
	// RecordingID: The unique identifier of the specific recording file to delete.
	RecordingID string `json:"recordingId"`
}

// DeleteRecordingFile executes ZOOM_DELETE_RECORDING_FILE (Delete recording file).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteRecordingFile(ctx context.Context, in DeleteRecordingFileParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.MeetingID) == "" {
		return ToolResult{}, nil, errors.New("zoom: meetingId is required")
	}
	if strings.TrimSpace(in.RecordingID) == "" {
		return ToolResult{}, nil, errors.New("zoom: recordingId is required")
	}
	return c.execute(ctx, SlugDeleteRecordingFile, in)
}

// DeleteWhiteboardParams holds input parameters for [Client.DeleteWhiteboard] (ZOOM_DELETE_WHITEBOARD).
type DeleteWhiteboardParams struct {
	// WhiteboardID: The ID of the whiteboard to delete.
	WhiteboardID string `json:"whiteboardId"`
}

// DeleteWhiteboard executes ZOOM_DELETE_WHITEBOARD (Delete whiteboard).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteWhiteboard(ctx context.Context, in DeleteWhiteboardParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.WhiteboardID) == "" {
		return ToolResult{}, nil, errors.New("zoom: whiteboardId is required")
	}
	return c.execute(ctx, SlugDeleteWhiteboard, in)
}

// DeleteWhiteboardCollaboratorParams holds input parameters for [Client.DeleteWhiteboardCollaborator] (ZOOM_DELETE_WHITEBOARD_COLLABORATOR).
type DeleteWhiteboardCollaboratorParams struct {
	// WhiteboardID: The unique identifier of the whiteboard from which to remove the collaborator.
	WhiteboardID string `json:"whiteboardId"`
	// CollaboratorID: The unique identifier of the collaborator to remove from the whiteboard.
	CollaboratorID string `json:"collaboratorId"`
}

// DeleteWhiteboardCollaborator executes ZOOM_DELETE_WHITEBOARD_COLLABORATOR (Delete whiteboard collaborator).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteWhiteboardCollaborator(ctx context.Context, in DeleteWhiteboardCollaboratorParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.WhiteboardID) == "" {
		return ToolResult{}, nil, errors.New("zoom: whiteboardId is required")
	}
	if strings.TrimSpace(in.CollaboratorID) == "" {
		return ToolResult{}, nil, errors.New("zoom: collaboratorId is required")
	}
	return c.execute(ctx, SlugDeleteWhiteboardCollaborator, in)
}

// DeleteZRACRMSettingsParams holds input parameters for [Client.DeleteZRACRMSettings] (ZOOM_DELETE_ZRA_CRM_SETTINGS).
type DeleteZRACRMSettingsParams struct {
}

// DeleteZRACRMSettings executes ZOOM_DELETE_ZRA_CRM_SETTINGS (Delete ZRA CRM settings).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteZRACRMSettings(ctx context.Context, in DeleteZRACRMSettingsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugDeleteZRACRMSettings, in)
}

// DeleteZRAConversationParams holds input parameters for [Client.DeleteZRAConversation] (ZOOM_DELETE_ZRA_CONVERSATION).
type DeleteZRAConversationParams struct {
	// ID: The ZRA (Zoom Revenue Accelerator) conversation ID to delete.
	ID string `json:"id"`
}

// DeleteZRAConversation executes ZOOM_DELETE_ZRA_CONVERSATION (Delete ZRA conversation).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteZRAConversation(ctx context.Context, in DeleteZRAConversationParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("zoom: id is required")
	}
	return c.execute(ctx, SlugDeleteZRAConversation, in)
}

// DeleteZRAConversationCommentParams holds input parameters for [Client.DeleteZRAConversationComment] (ZOOM_DELETE_ZRA_CONVERSATION_COMMENT).
type DeleteZRAConversationCommentParams struct {
	// CommentID: The ID of the comment to delete from the conversation.
	CommentID string `json:"comment_id"`
	// ConversationID: The ID of the Zoom Revenue Accelerator conversation containing the comment to delete.
	ConversationID string `json:"conversation_id"`
}

// DeleteZRAConversationComment executes ZOOM_DELETE_ZRA_CONVERSATION_COMMENT (Delete ZRA conversation comment).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteZRAConversationComment(ctx context.Context, in DeleteZRAConversationCommentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CommentID) == "" {
		return ToolResult{}, nil, errors.New("zoom: comment_id is required")
	}
	if strings.TrimSpace(in.ConversationID) == "" {
		return ToolResult{}, nil, errors.New("zoom: conversation_id is required")
	}
	return c.execute(ctx, SlugDeleteZRAConversationComment, in)
}

// DeleteZRADealActivitiesParams holds input parameters for [Client.DeleteZRADealActivities] (ZOOM_DELETE_ZRA_DEAL_ACTIVITIES).
type DeleteZRADealActivitiesParams struct {
	// ID: The deal ID for which to delete activities.
	ID string `json:"id"`
	// ActivityIDs: Comma-separated list of activity IDs to delete from the deal.
	ActivityIDs string `json:"activity_ids"`
}

// DeleteZRADealActivities executes ZOOM_DELETE_ZRA_DEAL_ACTIVITIES (Delete ZRA deal activities).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteZRADealActivities(ctx context.Context, in DeleteZRADealActivitiesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("zoom: id is required")
	}
	if strings.TrimSpace(in.ActivityIDs) == "" {
		return ToolResult{}, nil, errors.New("zoom: activity_ids is required")
	}
	return c.execute(ctx, SlugDeleteZRADealActivities, in)
}

// DownloadImportedWhiteboardFileParams holds input parameters for [Client.DownloadImportedWhiteboardFile] (ZOOM_DOWNLOAD_IMPORTED_WHITEBOARD_FILE).
type DownloadImportedWhiteboardFileParams struct {
	// FileID: The unique identifier of the file to download.
	FileID string `json:"fileId"`
	// WhiteboardID: The unique identifier of the whiteboard from which to download the file.
	WhiteboardID string `json:"whiteboardId"`
}

// DownloadImportedWhiteboardFile executes ZOOM_DOWNLOAD_IMPORTED_WHITEBOARD_FILE (Download imported whiteboard file).
func (c *Client) DownloadImportedWhiteboardFile(ctx context.Context, in DownloadImportedWhiteboardFileParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("zoom: fileId is required")
	}
	if strings.TrimSpace(in.WhiteboardID) == "" {
		return ToolResult{}, nil, errors.New("zoom: whiteboardId is required")
	}
	return c.execute(ctx, SlugDownloadImportedWhiteboardFile, in)
}

// DownloadRecordingFileParams holds input parameters for [Client.DownloadRecordingFile] (ZOOM_DOWNLOAD_RECORDING_FILE).
type DownloadRecordingFileParams struct {
	// FileName: Name to use for the returned downloadable file.
	FileName string `json:"file_name,omitzero"`
	// DownloadURL: HTTPS Zoom download_url returned by a recording or transcript metadata action.
	DownloadURL string `json:"download_url"`
}

// DownloadRecordingFile executes ZOOM_DOWNLOAD_RECORDING_FILE (Download recording file).
func (c *Client) DownloadRecordingFile(ctx context.Context, in DownloadRecordingFileParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DownloadURL) == "" {
		return ToolResult{}, nil, errors.New("zoom: download_url is required")
	}
	return c.execute(ctx, SlugDownloadRecordingFile, in)
}

// DownloadWhiteboardExportParams holds input parameters for [Client.DownloadWhiteboardExport] (ZOOM_DOWNLOAD_WHITEBOARD_EXPORT).
type DownloadWhiteboardExportParams struct {
	// TaskID: The unique identifier of the whiteboard export task.
	TaskID string `json:"taskId"`
}

// DownloadWhiteboardExport executes ZOOM_DOWNLOAD_WHITEBOARD_EXPORT (Download whiteboard export).
func (c *Client) DownloadWhiteboardExport(ctx context.Context, in DownloadWhiteboardExportParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TaskID) == "" {
		return ToolResult{}, nil, errors.New("zoom: taskId is required")
	}
	return c.execute(ctx, SlugDownloadWhiteboardExport, in)
}

// DownloadWhiteboardSessionActivityParams holds input parameters for [Client.DownloadWhiteboardSessionActivity] (ZOOM_DOWNLOAD_WHITEBOARD_SESSION_ACTIVITY).
type DownloadWhiteboardSessionActivityParams struct {
	// Path: The file path to the activity archive file.
	Path string `json:"path"`
}

// DownloadWhiteboardSessionActivity executes ZOOM_DOWNLOAD_WHITEBOARD_SESSION_ACTIVITY (Download whiteboard session activity).
func (c *Client) DownloadWhiteboardSessionActivity(ctx context.Context, in DownloadWhiteboardSessionActivityParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Path) == "" {
		return ToolResult{}, nil, errors.New("zoom: path is required")
	}
	return c.execute(ctx, SlugDownloadWhiteboardSessionActivity, in)
}

// GetDailyUsageReportParams holds input parameters for [Client.GetDailyUsageReport] (ZOOM_GET_DAILY_USAGE_REPORT).
type GetDailyUsageReportParams struct {
	// Year: Year for this report.
	Year *int64 `json:"year,omitzero"`
	// Month: Month for this report (1-12).
	Month *int64 `json:"month,omitzero"`
	// GroupID: The group ID to filter results.
	GroupID string `json:"group_id,omitzero"`
}

// GetDailyUsageReport executes ZOOM_GET_DAILY_USAGE_REPORT (Get daily usage report).
func (c *Client) GetDailyUsageReport(ctx context.Context, in GetDailyUsageReportParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetDailyUsageReport, in)
}

// GetIQConversationCommentsParams holds input parameters for [Client.GetIQConversationComments] (ZOOM_GET_IQ_CONVERSATION_COMMENTS).
type GetIQConversationCommentsParams struct {
	// PageSize: Number of records per API call.
	PageSize *int64 `json:"page_size,omitzero"`
	// ConversationID: The conversation's ID.
	ConversationID string `json:"conversation_id"`
	// NextPageToken: For pagination through large result sets with 15-minute expiration.
	NextPageToken string `json:"next_page_token,omitzero"`
}

// GetIQConversationComments executes ZOOM_GET_IQ_CONVERSATION_COMMENTS (Get IQ conversation comments).
//
// Deprecated: Marked deprecated in the Composio Zoom toolkit documentation. Prefer [Client.GetZRAConversationComments].
func (c *Client) GetIQConversationComments(ctx context.Context, in GetIQConversationCommentsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ConversationID) == "" {
		return ToolResult{}, nil, errors.New("zoom: conversation_id is required")
	}
	return c.execute(ctx, SlugGetIQConversationComments, in)
}

// GetIQConversationContentAnalysisParams holds input parameters for [Client.GetIQConversationContentAnalysis] (ZOOM_GET_IQ_CONVERSATION_CONTENT_ANALYSIS).
type GetIQConversationContentAnalysisParams struct {
	// ID: The conversation ID to analyze.
	ID string `json:"id"`
}

// GetIQConversationContentAnalysis executes ZOOM_GET_IQ_CONVERSATION_CONTENT_ANALYSIS (Get IQ conversation content analysis).
func (c *Client) GetIQConversationContentAnalysis(ctx context.Context, in GetIQConversationContentAnalysisParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("zoom: id is required")
	}
	return c.execute(ctx, SlugGetIQConversationContentAnalysis, in)
}

// GetIQConversationInteractionsParams holds input parameters for [Client.GetIQConversationInteractions] (ZOOM_GET_IQ_CONVERSATION_INTERACTIONS).
type GetIQConversationInteractionsParams struct {
	// ID: The unique identifier of the conversation for which to retrieve interactions.
	ID string `json:"id"`
	// PageSize: The number of records to return per page.
	PageSize *int64 `json:"page_size,omitzero"`
	// NextPageToken: Token to retrieve the next page of results.
	NextPageToken string `json:"next_page_token,omitzero"`
}

// GetIQConversationInteractions executes ZOOM_GET_IQ_CONVERSATION_INTERACTIONS (Get IQ conversation interactions).
//
// Deprecated: Marked deprecated in the Composio Zoom toolkit documentation. Prefer [Client.GetZRAConversationInteractions].
func (c *Client) GetIQConversationInteractions(ctx context.Context, in GetIQConversationInteractionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("zoom: id is required")
	}
	return c.execute(ctx, SlugGetIQConversationInteractions, in)
}

// GetIQConversationScorecardsParams holds input parameters for [Client.GetIQConversationScorecards] (ZOOM_GET_IQ_CONVERSATION_SCORECARDS).
type GetIQConversationScorecardsParams struct {
	// ID: The conversation ID to retrieve scorecards for.
	ID string `json:"id"`
}

// GetIQConversationScorecards executes ZOOM_GET_IQ_CONVERSATION_SCORECARDS (Get IQ conversation scorecards).
//
// Deprecated: Marked deprecated in the Composio Zoom toolkit documentation. Prefer [Client.GetZRAConversationScorecards].
func (c *Client) GetIQConversationScorecards(ctx context.Context, in GetIQConversationScorecardsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("zoom: id is required")
	}
	return c.execute(ctx, SlugGetIQConversationScorecards, in)
}

// GetIQDealParams holds input parameters for [Client.GetIQDeal] (ZOOM_GET_IQ_DEAL).
type GetIQDealParams struct {
	// ID: The unique identifier of the deal to retrieve.
	ID string `json:"id"`
}

// GetIQDeal executes ZOOM_GET_IQ_DEAL (Get IQ deal).
func (c *Client) GetIQDeal(ctx context.Context, in GetIQDealParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("zoom: id is required")
	}
	return c.execute(ctx, SlugGetIQDeal, in)
}

// GetIQDealActivitiesParams holds input parameters for [Client.GetIQDealActivities] (ZOOM_GET_IQ_DEAL_ACTIVITIES).
type GetIQDealActivitiesParams struct {
	// ID: The unique identifier of the deal whose activities to retrieve.
	ID string `json:"id"`
	// PageSize: Number of records to return per page.
	PageSize *int64 `json:"page_size,omitzero"`
	// NextPageToken: Token for pagination to fetch the next page of results.
	NextPageToken string `json:"next_page_token,omitzero"`
}

// GetIQDealActivities executes ZOOM_GET_IQ_DEAL_ACTIVITIES (Get IQ deal activities).
//
// Deprecated: Marked deprecated in the Composio Zoom toolkit documentation. Prefer [Client.GetZRADealActivities].
func (c *Client) GetIQDealActivities(ctx context.Context, in GetIQDealActivitiesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("zoom: id is required")
	}
	return c.execute(ctx, SlugGetIQDealActivities, in)
}

// GetIQUserConversationPlaylistsParams holds input parameters for [Client.GetIQUserConversationPlaylists] (ZOOM_GET_IQ_USER_CONVERSATIONS_PLAYLISTS).
type GetIQUserConversationPlaylistsParams struct {
	// ID: The user ID for which to retrieve conversation playlists.
	ID string `json:"id"`
	// PageSize: Number of records to return per page.
	PageSize *int64 `json:"page_size,omitzero"`
	// NextPageToken: Token for fetching the next page of results.
	NextPageToken string `json:"next_page_token,omitzero"`
}

// GetIQUserConversationPlaylists executes ZOOM_GET_IQ_USER_CONVERSATIONS_PLAYLISTS (Get IQ user conversation playlists).
//
// Deprecated: Marked deprecated in the Composio Zoom toolkit documentation. Prefer [Client.ListZRAUserConversationPlaylists].
func (c *Client) GetIQUserConversationPlaylists(ctx context.Context, in GetIQUserConversationPlaylistsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("zoom: id is required")
	}
	return c.execute(ctx, SlugGetIQUserConversationPlaylists, in)
}

// GetMarketplaceUserAppsParams holds input parameters for [Client.GetMarketplaceUserApps] (ZOOM_GET_MARKETPLACE_USER_APPS).
type GetMarketplaceUserAppsParams struct {
	// ID: The user ID. Can be retrieved using GET /users/me or GET /users endpoints.
	ID string `json:"id"`
	// PageSize: Number of records returned per page.
	PageSize *int64 `json:"page_size,omitzero"`
	// NextPageToken: Token for retrieving the next page of results.
	NextPageToken string `json:"next_page_token,omitzero"`
}

// GetMarketplaceUserApps executes ZOOM_GET_MARKETPLACE_USER_APPS (Get marketplace user apps).
func (c *Client) GetMarketplaceUserApps(ctx context.Context, in GetMarketplaceUserAppsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("zoom: id is required")
	}
	return c.execute(ctx, SlugGetMarketplaceUserApps, in)
}

// GetMarketplaceUserEntitlementsParams holds input parameters for [Client.GetMarketplaceUserEntitlements] (ZOOM_GET_MARKETPLACE_USER_ENTITLEMENTS).
type GetMarketplaceUserEntitlementsParams struct {
	// ID: The user ID or email address of the user.
	ID string `json:"id"`
}

// GetMarketplaceUserEntitlements executes ZOOM_GET_MARKETPLACE_USER_ENTITLEMENTS (Get marketplace user entitlements).
func (c *Client) GetMarketplaceUserEntitlements(ctx context.Context, in GetMarketplaceUserEntitlementsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("zoom: id is required")
	}
	return c.execute(ctx, SlugGetMarketplaceUserEntitlements, in)
}

// GetMeetingParams holds input parameters for [Client.GetMeeting] (ZOOM_GET_A_MEETING).
type GetMeetingParams struct {
	// MeetingID: The meeting's ID.
	MeetingID string `json:"meeting_id"`
	// OccurrenceID: Meeting occurrence ID.
	OccurrenceID string `json:"occurrence_id,omitzero"`
	// ShowPreviousOccurrences: Set this field's value to `true` to view meeting details of all previous occurrences of a [recurring...
	ShowPreviousOccurrences *bool `json:"show_previous_occurrences,omitzero"`
}

// GetMeeting executes ZOOM_GET_A_MEETING (Get a meeting).
func (c *Client) GetMeeting(ctx context.Context, in GetMeetingParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.MeetingID) == "" {
		return ToolResult{}, nil, errors.New("zoom: meeting_id is required")
	}
	return c.execute(ctx, SlugGetMeeting, in)
}

// GetMeetingRecordingsParams holds input parameters for [Client.GetMeetingRecordings] (ZOOM_GET_MEETING_RECORDINGS).
type GetMeetingRecordingsParams struct {
	// Ttl: The `download_access_token` Time to Live (TTL) value.
	Ttl *int64 `json:"ttl,omitzero"`
	// MeetingID: To get a meeting's cloud recordings, provide the meeting ID or UUID.
	MeetingID string `json:"meeting_id"`
	// IncludeFields: Set to 'download_access_token' to include a JWT token for downloading the meeting's recordings.
	IncludeFields string `json:"include_fields,omitzero"`
}

// GetMeetingRecordings executes ZOOM_GET_MEETING_RECORDINGS (Get meeting recordings).
func (c *Client) GetMeetingRecordings(ctx context.Context, in GetMeetingRecordingsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.MeetingID) == "" {
		return ToolResult{}, nil, errors.New("zoom: meeting_id is required")
	}
	return c.execute(ctx, SlugGetMeetingRecordings, in)
}

// GetMeetingSummaryParams holds input parameters for [Client.GetMeetingSummary] (ZOOM_GET_A_MEETING_SUMMARY).
type GetMeetingSummaryParams struct {
	// MeetingID: The meeting’s past instance UUID (e.g.
	MeetingID string `json:"meetingId"`
}

// GetMeetingSummary executes ZOOM_GET_A_MEETING_SUMMARY (Get a meeting summary (Paid accounts only)).
func (c *Client) GetMeetingSummary(ctx context.Context, in GetMeetingSummaryParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.MeetingID) == "" {
		return ToolResult{}, nil, errors.New("zoom: meetingId is required")
	}
	return c.execute(ctx, SlugGetMeetingSummary, in)
}

// GetMeetingTranscriptParams holds input parameters for [Client.GetMeetingTranscript] (ZOOM_GET_MEETING_TRANSCRIPT).
type GetMeetingTranscriptParams struct {
	// FileName: Plain filename to use for the returned VTT transcript.
	FileName string `json:"file_name,omitzero"`
	// MeetingID: Meeting ID or UUID.
	MeetingID string `json:"meeting_id"`
}

// GetMeetingTranscript executes ZOOM_GET_MEETING_TRANSCRIPT (Get meeting transcript).
func (c *Client) GetMeetingTranscript(ctx context.Context, in GetMeetingTranscriptParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.MeetingID) == "" {
		return ToolResult{}, nil, errors.New("zoom: meeting_id is required")
	}
	return c.execute(ctx, SlugGetMeetingTranscript, in)
}

// GetPastMeetingParticipantsParams holds input parameters for [Client.GetPastMeetingParticipants] (ZOOM_GET_PAST_MEETING_PARTICIPANTS).
type GetPastMeetingParticipantsParams struct {
	// PageSize: The number of records returned within a single API call.
	PageSize *int64 `json:"page_size,omitzero"`
	// MeetingID: The meeting's numeric ID or instance UUID.
	MeetingID string `json:"meeting_id"`
	// NextPageToken: Use the next page token to paginate through large result sets.
	NextPageToken string `json:"next_page_token,omitzero"`
}

// GetPastMeetingParticipants executes ZOOM_GET_PAST_MEETING_PARTICIPANTS (Get past meeting participants).
func (c *Client) GetPastMeetingParticipants(ctx context.Context, in GetPastMeetingParticipantsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.MeetingID) == "" {
		return ToolResult{}, nil, errors.New("zoom: meeting_id is required")
	}
	return c.execute(ctx, SlugGetPastMeetingParticipants, in)
}

// GetProjectParams holds input parameters for [Client.GetProject] (ZOOM_GET_PROJECT).
type GetProjectParams struct {
	// ProjectID: The unique identifier of the whiteboard project to retrieve.
	ProjectID string `json:"project_id"`
}

// GetProject executes ZOOM_GET_PROJECT (Get whiteboard project).
func (c *Client) GetProject(ctx context.Context, in GetProjectParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ProjectID) == "" {
		return ToolResult{}, nil, errors.New("zoom: project_id is required")
	}
	return c.execute(ctx, SlugGetProject, in)
}

// GetUserParams holds input parameters for [Client.GetUser] (ZOOM_GET_USER).
type GetUserParams struct {
	// UserID: The user ID or email address of the user.
	UserID string `json:"user_id"`
	// LoginType: The user's login method: `0` - Facebook OAuth, `1` - Google OAuth, `24` - Apple OAuth, `27` - Microsoft OAuth, `97` - Mobile device,...
	LoginType *int64 `json:"login_type,omitzero"`
	// EncryptedEmail: Whether the email address in the response should be encrypted.
	EncryptedEmail *bool `json:"encrypted_email,omitzero"`
	// SearchByUniqueID: Whether to search for the user by their unique ID (UID).
	SearchByUniqueID *bool `json:"search_by_unique_id,omitzero"`
}

// GetUser executes ZOOM_GET_USER (Get a user).
func (c *Client) GetUser(ctx context.Context, in GetUserParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("zoom: user_id is required")
	}
	return c.execute(ctx, SlugGetUser, in)
}

// GetUserSettingsParams holds input parameters for [Client.GetUserSettings] (ZOOM_LIST_USERS_SETTINGS).
type GetUserSettingsParams struct {
	// Option: Options for filtering the response fields.
	Option string `json:"option,omitzero"`
	// UserID: The user ID or email address of the user.
	UserID string `json:"user_id"`
	// LoginType: The user's login method.
	LoginType *int64 `json:"login_type,omitzero"`
	// CustomQueryFields: Comma-separated list of custom field names to include in the response.
	CustomQueryFields string `json:"custom_query_fields,omitzero"`
}

// GetUserSettings executes ZOOM_LIST_USERS_SETTINGS (Get user settings).
func (c *Client) GetUserSettings(ctx context.Context, in GetUserSettingsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("zoom: user_id is required")
	}
	return c.execute(ctx, SlugGetUserSettings, in)
}

// GetWebinarParams holds input parameters for [Client.GetWebinar] (ZOOM_GET_A_WEBINAR).
type GetWebinarParams struct {
	// WebinarID: The webinar's ID or universally unique ID (UUID).
	WebinarID string `json:"webinar_id"`
	// OccurrenceID: Unique identifier for an occurrence of a recurring webinar.
	OccurrenceID string `json:"occurrence_id,omitzero"`
	// ShowPreviousOccurrences: Set the value of this field to `true` if you would like to view Webinar details of all previous occurrences of a recurring Webinar.
	ShowPreviousOccurrences *bool `json:"show_previous_occurrences,omitzero"`
}

// GetWebinar executes ZOOM_GET_A_WEBINAR (Get a webinar).
func (c *Client) GetWebinar(ctx context.Context, in GetWebinarParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.WebinarID) == "" {
		return ToolResult{}, nil, errors.New("zoom: webinar_id is required")
	}
	return c.execute(ctx, SlugGetWebinar, in)
}

// GetWhiteboardParams holds input parameters for [Client.GetWhiteboard] (ZOOM_GET_WHITEBOARD).
type GetWhiteboardParams struct {
	// WhiteboardID: The unique identifier of the whiteboard.
	WhiteboardID string `json:"whiteboardId"`
}

// GetWhiteboard executes ZOOM_GET_WHITEBOARD (Get a whiteboard).
func (c *Client) GetWhiteboard(ctx context.Context, in GetWhiteboardParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.WhiteboardID) == "" {
		return ToolResult{}, nil, errors.New("zoom: whiteboardId is required")
	}
	return c.execute(ctx, SlugGetWhiteboard, in)
}

// GetWhiteboardExportStatusParams holds input parameters for [Client.GetWhiteboardExportStatus] (ZOOM_GET_WHITEBOARD_EXPORT_STATUS).
type GetWhiteboardExportStatusParams struct {
	// TaskID: The unique identifier of the whiteboard export task.
	TaskID string `json:"task_id"`
}

// GetWhiteboardExportStatus executes ZOOM_GET_WHITEBOARD_EXPORT_STATUS (Get whiteboard export status).
func (c *Client) GetWhiteboardExportStatus(ctx context.Context, in GetWhiteboardExportStatusParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TaskID) == "" {
		return ToolResult{}, nil, errors.New("zoom: task_id is required")
	}
	return c.execute(ctx, SlugGetWhiteboardExportStatus, in)
}

// GetWhiteboardSessionParams holds input parameters for [Client.GetWhiteboardSession] (ZOOM_GET_WHITEBOARD_SESSION).
type GetWhiteboardSessionParams struct {
	// PageSize: The number of records returned within a single API call.
	PageSize *int64 `json:"page_size,omitzero"`
	// SessionID: The session unique ID.
	SessionID string `json:"session_id"`
	// NextPageToken: The next page token is used to paginate through a large set of results.
	NextPageToken string `json:"next_page_token,omitzero"`
}

// GetWhiteboardSession executes ZOOM_GET_WHITEBOARD_SESSION (Get a whiteboard session).
func (c *Client) GetWhiteboardSession(ctx context.Context, in GetWhiteboardSessionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SessionID) == "" {
		return ToolResult{}, nil, errors.New("zoom: session_id is required")
	}
	return c.execute(ctx, SlugGetWhiteboardSession, in)
}

// GetZRAConversationCommentsParams holds input parameters for [Client.GetZRAConversationComments] (ZOOM_GET_ZRA_CONVERSATION_COMMENTS).
type GetZRAConversationCommentsParams struct {
	// ID: The conversation identifier for which to retrieve comments.
	ID string `json:"id"`
	// PageSize: Number of records to return per API call.
	PageSize *int64 `json:"page_size,omitzero"`
	// NextPageToken: Token for pagination to retrieve the next page of results.
	NextPageToken string `json:"next_page_token,omitzero"`
}

// GetZRAConversationComments executes ZOOM_GET_ZRA_CONVERSATION_COMMENTS (Get ZRA conversation comments).
func (c *Client) GetZRAConversationComments(ctx context.Context, in GetZRAConversationCommentsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("zoom: id is required")
	}
	return c.execute(ctx, SlugGetZRAConversationComments, in)
}

// GetZRAConversationInteractionsParams holds input parameters for [Client.GetZRAConversationInteractions] (ZOOM_GET_ZRA_CONVERSATION_INTERACTIONS).
type GetZRAConversationInteractionsParams struct {
	// ID: The conversation ID for which to retrieve interactions.
	ID string `json:"id"`
	// PageSize: Number of records to return per page.
	PageSize *int64 `json:"page_size,omitzero"`
	// NextPageToken: Token for fetching the next page of results.
	NextPageToken string `json:"next_page_token,omitzero"`
}

// GetZRAConversationInteractions executes ZOOM_GET_ZRA_CONVERSATION_INTERACTIONS (Get ZRA conversation interactions).
func (c *Client) GetZRAConversationInteractions(ctx context.Context, in GetZRAConversationInteractionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("zoom: id is required")
	}
	return c.execute(ctx, SlugGetZRAConversationInteractions, in)
}

// GetZRAConversationScorecardsParams holds input parameters for [Client.GetZRAConversationScorecards] (ZOOM_GET_ZRA_CONVERSATION_SCORECARDS).
type GetZRAConversationScorecardsParams struct {
	// ID: Conversation ID for which to retrieve scorecards.
	ID string `json:"id"`
}

// GetZRAConversationScorecards executes ZOOM_GET_ZRA_CONVERSATION_SCORECARDS (Get ZRA conversation scorecards).
func (c *Client) GetZRAConversationScorecards(ctx context.Context, in GetZRAConversationScorecardsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("zoom: id is required")
	}
	return c.execute(ctx, SlugGetZRAConversationScorecards, in)
}

// GetZRADealActivitiesParams holds input parameters for [Client.GetZRADealActivities] (ZOOM_GET_ZRA_DEAL_ACTIVITIES).
type GetZRADealActivitiesParams struct {
	// ID: The unique identifier of the deal whose activities to retrieve.
	ID string `json:"id"`
	// PageSize: Number of records to return per page.
	PageSize *int64 `json:"page_size,omitzero"`
	// NextPageToken: Token for pagination to fetch the next page of results.
	NextPageToken string `json:"next_page_token,omitzero"`
}

// GetZRADealActivities executes ZOOM_GET_ZRA_DEAL_ACTIVITIES (Get ZRA deal activities).
func (c *Client) GetZRADealActivities(ctx context.Context, in GetZRADealActivitiesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("zoom: id is required")
	}
	return c.execute(ctx, SlugGetZRADealActivities, in)
}

// ImportWhiteboardParams holds input parameters for [Client.ImportWhiteboard] (ZOOM_IMPORT_WHITEBOARD).
type ImportWhiteboardParams struct {
	// Type: The original file format of the file being imported.
	Type int64 `json:"type"`
	// FileID: The ID of the file to convert to a whiteboard.
	FileID string `json:"file_id"`
	// ProjectID: The ID of the project to add the whiteboard to.
	ProjectID string `json:"project_id,omitzero"`
	// OwnerEmail: The email address of the user who should be set as the whiteboard owner.
	OwnerEmail string `json:"owner_email,omitzero"`
	// Collaborators: List of users or team chat channels to add as collaborators on the whiteboard.
	Collaborators []json.RawMessage `json:"collaborators,omitzero"`
	// WhiteboardName: The name to assign to the newly created whiteboard.
	WhiteboardName string `json:"whiteboard_name,omitzero"`
	// SkipNotifications: If set to true, collaborators will not receive email notifications when the whiteboard is shared with them.
	SkipNotifications *bool `json:"skip_notifications,omitzero"`
}

// ImportWhiteboard executes ZOOM_IMPORT_WHITEBOARD (Import whiteboard).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) ImportWhiteboard(ctx context.Context, in ImportWhiteboardParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("zoom: file_id is required")
	}
	return c.execute(ctx, SlugImportWhiteboard, in)
}

// ListAllRecordingsParams holds input parameters for [Client.ListAllRecordings] (ZOOM_LIST_ALL_RECORDINGS).
type ListAllRecordingsParams struct {
	// Mc: The query metadata of the recording if using an on-premise meeting connector for the meeting.
	Mc string `json:"mc,omitzero"`
	// To: The end date in "yyyy-mm-dd" UTC format.
	To string `json:"to,omitzero"`
	// From: The start date in "yyyy-mm-dd" UTC format.
	From string `json:"from,omitzero"`
	// Trash: The query trash. * `true` - List recordings from trash. * `false` - Do not list recordings from the trash. The default value is `false`....
	Trash *bool `json:"trash,omitzero"`
	// UserID: The user's ID or email address.
	UserID string `json:"user_id"`
	// PageSize: The number of records returned within a single API call.
	PageSize *int64 `json:"page_size,omitzero"`
	// MeetingID: The meeting ID.
	MeetingID *int64 `json:"meeting_id,omitzero"`
	// TrashType: The type of cloud recording to retrieve from the trash.
	TrashType string `json:"trash_type,omitzero"`
	// NextPageToken: The next page token paginates through a large set of results.
	NextPageToken string `json:"next_page_token,omitzero"`
}

// ListAllRecordings executes ZOOM_LIST_ALL_RECORDINGS (List all recordings).
func (c *Client) ListAllRecordings(ctx context.Context, in ListAllRecordingsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("zoom: user_id is required")
	}
	return c.execute(ctx, SlugListAllRecordings, in)
}

// ListArchivedFilesParams holds input parameters for [Client.ListArchivedFiles] (ZOOM_LIST_ARCHIVED_FILES).
type ListArchivedFilesParams struct {
	// To: The query end date, in `yyyy-MM-dd"T"HH:mm:ssZ` format.
	To string `json:"to,omitzero"`
	// From: The query start date, in `yyyy-MM-dd"T"HH:mm:ssZ` format.
	From string `json:"from,omitzero"`
	// GroupID: The group ID. To get a group ID, use the [List...
	GroupID string `json:"group_id,omitzero"`
	// PageSize: The number of records returned within a single API call.
	PageSize *int64 `json:"page_size,omitzero"`
	// NextPageToken: Use the next page token to paginate through large result sets.
	NextPageToken string `json:"next_page_token,omitzero"`
	// QueryDateType: The type of query date.
	QueryDateType string `json:"query_date_type,omitzero"`
}

// ListArchivedFiles executes ZOOM_LIST_ARCHIVED_FILES (List archived files).
func (c *Client) ListArchivedFiles(ctx context.Context, in ListArchivedFilesParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListArchivedFiles, in)
}

// ListDevicesParams holds input parameters for [Client.ListDevices] (ZOOM_LIST_DEVICES).
type ListDevicesParams struct {
	// PageSize: The number of records returned within a single API call.
	PageSize *int64 `json:"page_size,omitzero"`
	// DeviceType: Filter devices by device type.
	DeviceType *int64 `json:"device_type,omitzero"`
	// PlatformOs: Filter devices by platform operating system.
	PlatformOs string `json:"platform_os,omitzero"`
	// SearchText: Filter devices by name or serial number.
	SearchText string `json:"search_text,omitzero"`
	// DeviceModel: Filter devices by model.
	DeviceModel string `json:"device_model,omitzero"`
	// DeviceStatus: Filter devices by status.
	DeviceStatus *int64 `json:"device_status,omitzero"`
	// DeviceVendor: Filter devices by vendor.
	DeviceVendor string `json:"device_vendor,omitzero"`
	// NextPageToken: Use the next page token to paginate through large result sets.
	NextPageToken string `json:"next_page_token,omitzero"`
	// IsEnrolledInZdm: Filter devices by enrollment in Zoom Device Management (ZDM).
	IsEnrolledInZdm *bool `json:"is_enrolled_in_zdm,omitzero"`
}

// ListDevices executes ZOOM_LIST_DEVICES (List devices).
func (c *Client) ListDevices(ctx context.Context, in ListDevicesParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListDevices, in)
}

// ListIQConversationsParams holds input parameters for [Client.ListIQConversations] (ZOOM_LIST_IQ_CONVERSATIONS).
type ListIQConversationsParams struct {
	// PageSize: Number of records to return per page.
	PageSize *int64 `json:"page_size,omitzero"`
	// NextPageToken: Token for pagination to fetch the next page of results.
	NextPageToken string `json:"next_page_token,omitzero"`
}

// ListIQConversations executes ZOOM_LIST_IQ_CONVERSATIONS (List IQ conversations).
//
// Deprecated: Marked deprecated in the Composio Zoom toolkit documentation. Prefer [Client.ListZRAConversations].
func (c *Client) ListIQConversations(ctx context.Context, in ListIQConversationsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListIQConversations, in)
}

// ListIQDealsParams holds input parameters for [Client.ListIQDeals] (ZOOM_LIST_IQ_DEALS).
type ListIQDealsParams struct {
	// PageSize: The number of records returned within a single API call.
	PageSize *int64 `json:"page_size,omitzero"`
	// NextPageToken: Use the next page token to paginate through large result sets.
	NextPageToken string `json:"next_page_token,omitzero"`
}

// ListIQDeals executes ZOOM_LIST_IQ_DEALS (List IQ deals).
//
// Deprecated: Marked deprecated in the Composio Zoom toolkit documentation. Prefer [Client.ListZRADeals].
func (c *Client) ListIQDeals(ctx context.Context, in ListIQDealsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListIQDeals, in)
}

// ListMarketplaceAppCustomFieldsParams holds input parameters for [Client.ListMarketplaceAppCustomFields] (ZOOM_LIST_MARKETPLACE_APP_CUSTOM_FIELDS).
type ListMarketplaceAppCustomFieldsParams struct {
}

// ListMarketplaceAppCustomFields executes ZOOM_LIST_MARKETPLACE_APP_CUSTOM_FIELDS (List marketplace app custom fields).
func (c *Client) ListMarketplaceAppCustomFields(ctx context.Context, in ListMarketplaceAppCustomFieldsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListMarketplaceAppCustomFields, in)
}

// ListMeetingNotesParams holds input parameters for [Client.ListMeetingNotes] (ZOOM_LIST_MEETING_NOTES).
type ListMeetingNotesParams struct {
	// MeetingID: Meeting ID whose associated My Notes documents to list.
	MeetingID string `json:"meeting_id"`
}

// ListMeetingNotes executes ZOOM_LIST_MEETING_NOTES (List meeting notes).
func (c *Client) ListMeetingNotes(ctx context.Context, in ListMeetingNotesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.MeetingID) == "" {
		return ToolResult{}, nil, errors.New("zoom: meeting_id is required")
	}
	return c.execute(ctx, SlugListMeetingNotes, in)
}

// ListMeetingRegistrantsParams holds input parameters for [Client.ListMeetingRegistrants] (ZOOM_LIST_MEETING_REGISTRANTS).
type ListMeetingRegistrantsParams struct {
	// Status: Registrant status to return: pending, approved, or denied.
	Status string `json:"status,omitzero"`
	// PageSize: The number of registrants returned in one API call, from 1 to 300.
	PageSize *int64 `json:"page_size,omitzero"`
	// MeetingID: The meeting ID, represented by Zoom as a 64-bit integer.
	MeetingID int64 `json:"meeting_id"`
	// OccurrenceID: Occurrence ID for a specific instance of a recurring meeting.
	OccurrenceID string `json:"occurrence_id,omitzero"`
	// NextPageToken: Continuation token from the previous response.
	NextPageToken string `json:"next_page_token,omitzero"`
}

// ListMeetingRegistrants executes ZOOM_LIST_MEETING_REGISTRANTS (List meeting registrants).
func (c *Client) ListMeetingRegistrants(ctx context.Context, in ListMeetingRegistrantsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListMeetingRegistrants, in)
}

// ListMeetingSummaryTemplatesParams holds input parameters for [Client.ListMeetingSummaryTemplates] (ZOOM_LIST_MEETING_SUMMARY_TEMPLATES).
type ListMeetingSummaryTemplatesParams struct {
	// UserID: The user ID or email address of the user.
	UserID string `json:"userId"`
}

// ListMeetingSummaryTemplates executes ZOOM_LIST_MEETING_SUMMARY_TEMPLATES (List meeting summary templates).
func (c *Client) ListMeetingSummaryTemplates(ctx context.Context, in ListMeetingSummaryTemplatesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("zoom: userId is required")
	}
	return c.execute(ctx, SlugListMeetingSummaryTemplates, in)
}

// ListMeetingsParams holds input parameters for [Client.ListMeetings] (ZOOM_LIST_MEETINGS).
type ListMeetingsParams struct {
	// To: The end date.
	To string `json:"to,omitzero"`
	// From: The start date.
	From string `json:"from,omitzero"`
	// Type: The type of meeting.
	Type string `json:"type,omitzero"`
	// UserID: The user's user ID or email address.
	UserID string `json:"user_id"`
	// Timezone: The timezone to assign to the `from` and `to` value.
	Timezone string `json:"timezone,omitzero"`
	// PageSize: The number of records returned within a single API call.
	PageSize *int64 `json:"page_size,omitzero"`
	// PageNumber: The page number of the current page in the returned records.
	PageNumber *int64 `json:"page_number,omitzero"`
	// NextPageToken: Use the next page token to paginate through large result sets.
	NextPageToken string `json:"next_page_token,omitzero"`
}

// ListMeetings executes ZOOM_LIST_MEETINGS (List meetings).
func (c *Client) ListMeetings(ctx context.Context, in ListMeetingsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("zoom: user_id is required")
	}
	return c.execute(ctx, SlugListMeetings, in)
}

// ListPastMeetingInstancesParams holds input parameters for [Client.ListPastMeetingInstances] (ZOOM_LIST_PAST_MEETING_INSTANCES).
type ListPastMeetingInstancesParams struct {
	// MeetingID: The meeting's numeric ID (e.g.
	MeetingID string `json:"meetingId"`
}

// ListPastMeetingInstances executes ZOOM_LIST_PAST_MEETING_INSTANCES (List past meeting instances).
func (c *Client) ListPastMeetingInstances(ctx context.Context, in ListPastMeetingInstancesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.MeetingID) == "" {
		return ToolResult{}, nil, errors.New("zoom: meetingId is required")
	}
	return c.execute(ctx, SlugListPastMeetingInstances, in)
}

// ListProjectCollaboratorsParams holds input parameters for [Client.ListProjectCollaborators] (ZOOM_LIST_PROJECT_COLLABORATORS).
type ListProjectCollaboratorsParams struct {
	// PageSize: Number of collaborators to return per page.
	PageSize *int64 `json:"page_size,omitzero"`
	// ProjectID: The unique identifier of the whiteboard project.
	ProjectID string `json:"project_id"`
	// NextPageToken: Token to retrieve the next page of results.
	NextPageToken string `json:"next_page_token,omitzero"`
}

// ListProjectCollaborators executes ZOOM_LIST_PROJECT_COLLABORATORS (List project collaborators).
func (c *Client) ListProjectCollaborators(ctx context.Context, in ListProjectCollaboratorsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ProjectID) == "" {
		return ToolResult{}, nil, errors.New("zoom: project_id is required")
	}
	return c.execute(ctx, SlugListProjectCollaborators, in)
}

// ListProjectsParams holds input parameters for [Client.ListProjects] (ZOOM_LIST_PROJECTS).
type ListProjectsParams struct {
	// UserID: The email address or user ID of the project owner.
	UserID string `json:"user_id,omitzero"`
	// PageSize: The number of records returned from a single API call.
	PageSize *int64 `json:"page_size,omitzero"`
	// SearchKey: The name of a project to search for.
	SearchKey string `json:"search_key,omitzero"`
	// NextPageToken: The next page token for pagination.
	NextPageToken string `json:"next_page_token,omitzero"`
}

// ListProjects executes ZOOM_LIST_PROJECTS (List whiteboard projects).
func (c *Client) ListProjects(ctx context.Context, in ListProjectsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListProjects, in)
}

// ListRecordingRegistrantsParams holds input parameters for [Client.ListRecordingRegistrants] (ZOOM_LIST_RECORDING_REGISTRANTS).
type ListRecordingRegistrantsParams struct {
	// Status: Registrant status to return: pending, approved, or denied.
	Status string `json:"status,omitzero"`
	// PageSize: The number of registrants returned in one API call, from 1 to 300.
	PageSize *int64 `json:"page_size,omitzero"`
	// MeetingID: The meeting ID, represented by Zoom as a 64-bit integer.
	MeetingID int64 `json:"meeting_id"`
	// NextPageToken: Continuation token from the previous response.
	NextPageToken string `json:"next_page_token,omitzero"`
}

// ListRecordingRegistrants executes ZOOM_LIST_RECORDING_REGISTRANTS (List recording registrants).
func (c *Client) ListRecordingRegistrants(ctx context.Context, in ListRecordingRegistrantsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListRecordingRegistrants, in)
}

// ListTasksParams holds input parameters for [Client.ListTasks] (ZOOM_LIST_TASKS).
type ListTasksParams struct {
	// Status: Filter tasks by their current status.
	Status string `json:"status,omitzero"`
	// Unread: Filter to tasks that are unread for the current user.
	Unread *bool `json:"unread,omitzero"`
	// SortBy: Task field used to sort the results.
	SortBy string `json:"sort_by,omitzero"`
	// Starred: Filter tasks by whether the current user starred them.
	Starred *bool `json:"starred,omitzero"`
	// SortAsc: Whether to sort results in ascending order.
	SortAsc *bool `json:"sort_asc,omitzero"`
	// PageSize: The number of task records returned in one API call, from 1 to 50.
	PageSize *int64 `json:"page_size,omitzero"`
	// SearchKey: Search keyword, up to 50 characters, matched against task titles and descriptions.
	SearchKey string `json:"search_key,omitzero"`
	// SourceType: Filter tasks by the source that created them.
	SourceType string `json:"source_type,omitzero"`
	// DueDateEnd: Inclusive due-date upper bound in YYYY-MM-DD format.
	DueDateEnd string `json:"due_date_end,omitzero"`
	// AssigneeEmail: Filter tasks by assignee email address.
	AssigneeEmail string `json:"assignee_email,omitzero"`
	// DueDateStart: Inclusive due-date lower bound in YYYY-MM-DD format.
	DueDateStart string `json:"due_date_start,omitzero"`
	// NextPageToken: Continuation token from the previous response.
	NextPageToken string `json:"next_page_token,omitzero"`
}

// ListTasks executes ZOOM_LIST_TASKS (List tasks).
func (c *Client) ListTasks(ctx context.Context, in ListTasksParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListTasks, in)
}

// ListUserCollaborationDevicesParams holds input parameters for [Client.ListUserCollaborationDevices] (ZOOM_LIST_USERS_COLLABORATION_DEVICES).
type ListUserCollaborationDevicesParams struct {
	// UserID: The user ID or email address of the user.
	UserID string `json:"userId"`
}

// ListUserCollaborationDevices executes ZOOM_LIST_USERS_COLLABORATION_DEVICES (List user collaboration devices).
func (c *Client) ListUserCollaborationDevices(ctx context.Context, in ListUserCollaborationDevicesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("zoom: userId is required")
	}
	return c.execute(ctx, SlugListUserCollaborationDevices, in)
}

// ListUsersParams holds input parameters for [Client.ListUsers] (ZOOM_LIST_USERS).
type ListUsersParams struct {
	// Status: Filter users by account status: active, inactive, or pending.
	Status string `json:"status,omitzero"`
	// License: Filter users assigned a Zoom Workforce or Compliance Management license.
	License string `json:"license,omitzero"`
	// RoleID: Filter users by their Zoom role ID.
	RoleID string `json:"role_id,omitzero"`
	// PageSize: The number of users returned in one API call, from 1 to 300.
	PageSize *int64 `json:"page_size,omitzero"`
	// PageNumber: Deprecated page number.
	PageNumber string `json:"page_number,omitzero"`
	// IncludeFields: Additional fields to include: account-defined custom_attributes or host_key.
	IncludeFields string `json:"include_fields,omitzero"`
	// NextPageToken: Continuation token from the previous response.
	NextPageToken string `json:"next_page_token,omitzero"`
}

// ListUsers executes ZOOM_LIST_USERS (List users).
func (c *Client) ListUsers(ctx context.Context, in ListUsersParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListUsers, in)
}

// ListWebinarParticipantsParams holds input parameters for [Client.ListWebinarParticipants] (ZOOM_LIST_WEBINAR_PARTICIPANTS).
type ListWebinarParticipantsParams struct {
	// PageSize: The number of records returned within a single API call.
	PageSize *int64 `json:"page_size,omitzero"`
	// WebinarID: The webinar's ID or universally unique ID (UUID).
	WebinarID string `json:"webinar_id"`
	// NextPageToken: Use the next page token to paginate through large result sets.
	NextPageToken string `json:"next_page_token,omitzero"`
}

// ListWebinarParticipants executes ZOOM_LIST_WEBINAR_PARTICIPANTS (List webinar participants).
func (c *Client) ListWebinarParticipants(ctx context.Context, in ListWebinarParticipantsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.WebinarID) == "" {
		return ToolResult{}, nil, errors.New("zoom: webinar_id is required")
	}
	return c.execute(ctx, SlugListWebinarParticipants, in)
}

// ListWebinarRegistrantsParams holds input parameters for [Client.ListWebinarRegistrants] (ZOOM_LIST_WEBINAR_REGISTRANTS).
type ListWebinarRegistrantsParams struct {
	// Status: Status filter for webinar registrants.
	Status string `json:"status,omitzero"`
	// PageSize: The number of records returned within a single API call.
	PageSize *int64 `json:"page_size,omitzero"`
	// WebinarID: The webinar's ID or universally unique ID (UUID).
	WebinarID string `json:"webinar_id"`
	// OccurrenceID: The webinar occurrence ID for which to list registrants.
	OccurrenceID string `json:"occurrence_id,omitzero"`
	// NextPageToken: Use the next page token to paginate through large result sets.
	NextPageToken string `json:"next_page_token,omitzero"`
	// TrackingSourceID: Filter registrants by tracking source ID.
	TrackingSourceID string `json:"tracking_source_id,omitzero"`
}

// ListWebinarRegistrants executes ZOOM_LIST_WEBINAR_REGISTRANTS (List webinar registrants).
func (c *Client) ListWebinarRegistrants(ctx context.Context, in ListWebinarRegistrantsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.WebinarID) == "" {
		return ToolResult{}, nil, errors.New("zoom: webinar_id is required")
	}
	return c.execute(ctx, SlugListWebinarRegistrants, in)
}

// ListWebinarsParams holds input parameters for [Client.ListWebinars] (ZOOM_LIST_WEBINARS).
type ListWebinarsParams struct {
	// Type: The type of webinar.
	Type string `json:"type,omitzero"`
	// UserID: The user's user ID or email address.
	UserID string `json:"user_id"`
	// PageSize: The number of records returned within a single API call.
	PageSize *int64 `json:"page_size,omitzero"`
	// PageNumber: **Deprecated** We will no longer support this field in a future release.
	PageNumber *int64 `json:"page_number,omitzero"`
	// NextPageToken: Token for fetching the next page of results.
	NextPageToken string `json:"next_page_token,omitzero"`
}

// ListWebinars executes ZOOM_LIST_WEBINARS (List webinars).
func (c *Client) ListWebinars(ctx context.Context, in ListWebinarsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("zoom: user_id is required")
	}
	return c.execute(ctx, SlugListWebinars, in)
}

// ListWhiteboardsParams holds input parameters for [Client.ListWhiteboards] (ZOOM_LIST_WHITEBOARDS).
type ListWhiteboardsParams struct {
	// To: The queried end date and time in UTC format.
	To string `json:"to,omitzero"`
	// From: The queried start date and time in UTC format.
	From string `json:"from,omitzero"`
	// UserID: The email address or user ID of the whiteboard owner.
	UserID string `json:"user_id,omitzero"`
	// PageSize: The number of records returned from a single API call.
	PageSize *int64 `json:"page_size,omitzero"`
	// ProjectID: Filter whiteboards by project ID.
	ProjectID string `json:"project_id,omitzero"`
	// SearchKey: Search for whiteboards by name.
	SearchKey string `json:"search_key,omitzero"`
	// NextPageToken: The next page token for pagination.
	NextPageToken string `json:"next_page_token,omitzero"`
	// DateFilterType: Date filter type for whiteboard listing.
	DateFilterType string `json:"date_filter_type,omitzero"`
}

// ListWhiteboards executes ZOOM_LIST_WHITEBOARDS (List whiteboards).
func (c *Client) ListWhiteboards(ctx context.Context, in ListWhiteboardsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListWhiteboards, in)
}

// ListZRACRMAccountsParams holds input parameters for [Client.ListZRACRMAccounts] (ZOOM_LIST_ZRA_CRM_ACCOUNTS).
type ListZRACRMAccountsParams struct {
	// CRMAccountIDs: Comma-separated list of CRM account IDs, up to a maximum of 100 IDs.
	CRMAccountIDs string `json:"crm_account_ids"`
}

// ListZRACRMAccounts executes ZOOM_LIST_ZRA_CRM_ACCOUNTS (List ZRA CRM accounts).
func (c *Client) ListZRACRMAccounts(ctx context.Context, in ListZRACRMAccountsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CRMAccountIDs) == "" {
		return ToolResult{}, nil, errors.New("zoom: crm_account_ids is required")
	}
	return c.execute(ctx, SlugListZRACRMAccounts, in)
}

// ListZRACRMContactsParams holds input parameters for [Client.ListZRACRMContacts] (ZOOM_LIST_ZRA_CRM_CONTACTS).
type ListZRACRMContactsParams struct {
	// CRMContactIDs: Comma-separated list of CRM contact IDs to retrieve.
	CRMContactIDs string `json:"crm_contact_ids"`
}

// ListZRACRMContacts executes ZOOM_LIST_ZRA_CRM_CONTACTS (List ZRA CRM contacts).
func (c *Client) ListZRACRMContacts(ctx context.Context, in ListZRACRMContactsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CRMContactIDs) == "" {
		return ToolResult{}, nil, errors.New("zoom: crm_contact_ids is required")
	}
	return c.execute(ctx, SlugListZRACRMContacts, in)
}

// ListZRACRMDealsParams holds input parameters for [Client.ListZRACRMDeals] (ZOOM_LIST_ZRA_CRM_DEALS).
type ListZRACRMDealsParams struct {
	// CRMDealIDs: Comma-separated list of CRM deal IDs to retrieve.
	CRMDealIDs string `json:"crm_deal_ids"`
}

// ListZRACRMDeals executes ZOOM_LIST_ZRA_CRM_DEALS (List ZRA CRM deals).
func (c *Client) ListZRACRMDeals(ctx context.Context, in ListZRACRMDealsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CRMDealIDs) == "" {
		return ToolResult{}, nil, errors.New("zoom: crm_deal_ids is required")
	}
	return c.execute(ctx, SlugListZRACRMDeals, in)
}

// ListZRACRMLeadsParams holds input parameters for [Client.ListZRACRMLeads] (ZOOM_LIST_ZRA_CRM_LEADS).
type ListZRACRMLeadsParams struct {
	// CRMLeadIDs: Comma-separated list of CRM lead IDs to retrieve.
	CRMLeadIDs string `json:"crm_lead_ids"`
}

// ListZRACRMLeads executes ZOOM_LIST_ZRA_CRM_LEADS (List ZRA CRM leads).
func (c *Client) ListZRACRMLeads(ctx context.Context, in ListZRACRMLeadsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CRMLeadIDs) == "" {
		return ToolResult{}, nil, errors.New("zoom: crm_lead_ids is required")
	}
	return c.execute(ctx, SlugListZRACRMLeads, in)
}

// ListZRACRMSettingsParams holds input parameters for [Client.ListZRACRMSettings] (ZOOM_LIST_ZRA_CRM_SETTINGS).
type ListZRACRMSettingsParams struct {
}

// ListZRACRMSettings executes ZOOM_LIST_ZRA_CRM_SETTINGS (List ZRA CRM settings).
func (c *Client) ListZRACRMSettings(ctx context.Context, in ListZRACRMSettingsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListZRACRMSettings, in)
}

// ListZRAConversationsParams holds input parameters for [Client.ListZRAConversations] (ZOOM_LIST_ZRA_CONVERSATIONS).
type ListZRAConversationsParams struct {
	// To: End date for filtering conversations in ISO 8601 format (e.g., '2024-01-31T23:59:59Z').
	To string `json:"to,omitzero"`
	// From: Start date for filtering conversations in ISO 8601 format (e.g., '2024-01-01T00:00:00Z').
	From string `json:"from,omitzero"`
	// DealID: Filter conversations by deal ID.
	DealID string `json:"deal_id,omitzero"`
	// HostID: Filter conversations by host ID.
	HostID string `json:"host_id,omitzero"`
	// TeamID: Filter conversations by team ID.
	TeamID string `json:"team_id,omitzero"`
	// PageSize: Number of records to return per page.
	PageSize *int64 `json:"page_size,omitzero"`
	// PeriodType: Period type for filtering conversations.
	PeriodType string `json:"period_type,omitzero"`
	// ParticipantID: Filter conversations by participant ID.
	ParticipantID string `json:"participant_id,omitzero"`
	// NextPageToken: Token for fetching the next page of results.
	NextPageToken string `json:"next_page_token,omitzero"`
	// ConversationType: Conversation type filter.
	ConversationType string `json:"conversation_type,omitzero"`
}

// ListZRAConversations executes ZOOM_LIST_ZRA_CONVERSATIONS (List ZRA conversations).
func (c *Client) ListZRAConversations(ctx context.Context, in ListZRAConversationsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListZRAConversations, in)
}

// ListZRADealsParams holds input parameters for [Client.ListZRADeals] (ZOOM_LIST_ZRA_DEALS).
type ListZRADealsParams struct {
	// PageSize: The number of records returned within a single API call.
	PageSize *int64 `json:"page_size,omitzero"`
	// NextPageToken: Use the next page token to paginate through large result sets.
	NextPageToken string `json:"next_page_token,omitzero"`
}

// ListZRADeals executes ZOOM_LIST_ZRA_DEALS (List ZRA deals).
func (c *Client) ListZRADeals(ctx context.Context, in ListZRADealsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListZRADeals, in)
}

// ListZRAScheduledParams holds input parameters for [Client.ListZRAScheduled] (ZOOM_LIST_ZRA_SCHEDULED).
type ListZRAScheduledParams struct {
	// PageSize: Number of records to return per page.
	PageSize *int64 `json:"page_size,omitzero"`
	// NextPageToken: Token for fetching the next page of results.
	NextPageToken string `json:"next_page_token,omitzero"`
}

// ListZRAScheduled executes ZOOM_LIST_ZRA_SCHEDULED (List ZRA scheduled items).
func (c *Client) ListZRAScheduled(ctx context.Context, in ListZRAScheduledParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListZRAScheduled, in)
}

// ListZRASettingsIndicatorsParams holds input parameters for [Client.ListZRASettingsIndicators] (ZOOM_LIST_ZRA_SETTINGS_INDICATORS).
type ListZRASettingsIndicatorsParams struct {
	// Type: Type of indicator to filter by.
	Type string `json:"type,omitzero"`
	// PageSize: Number of records to return per API call.
	PageSize *int64 `json:"page_size,omitzero"`
	// CategoryID: Filter indicators by category ID to show only indicators belonging to a specific category.
	CategoryID string `json:"category_id,omitzero"`
	// NextPageToken: Token for retrieving the next page of results.
	NextPageToken string `json:"next_page_token,omitzero"`
}

// ListZRASettingsIndicators executes ZOOM_LIST_ZRA_SETTINGS_INDICATORS (List ZRA settings indicators).
func (c *Client) ListZRASettingsIndicators(ctx context.Context, in ListZRASettingsIndicatorsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListZRASettingsIndicators, in)
}

// ListZRAUserConversationPlaylistsParams holds input parameters for [Client.ListZRAUserConversationPlaylists] (ZOOM_LIST_ZRA_USER_CONVERSATION_PLAYLISTS).
type ListZRAUserConversationPlaylistsParams struct {
	// ID: The user ID to retrieve playlists for.
	ID string `json:"id"`
}

// ListZRAUserConversationPlaylists executes ZOOM_LIST_ZRA_USER_CONVERSATION_PLAYLISTS (List ZRA user conversation playlists).
func (c *Client) ListZRAUserConversationPlaylists(ctx context.Context, in ListZRAUserConversationPlaylistsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("zoom: id is required")
	}
	return c.execute(ctx, SlugListZRAUserConversationPlaylists, in)
}

// MoveWhiteboardsToProjectParams holds input parameters for [Client.MoveWhiteboardsToProject] (ZOOM_MOVE_WHITEBOARDS_TO_PROJECT).
type MoveWhiteboardsToProjectParams struct {
	// ProjectID: The Project ID. This is a path parameter identifying the target project.
	ProjectID string `json:"project_id"`
	// WhiteboardIDs: List of whiteboard IDs to move to the specified project.
	WhiteboardIDs []string `json:"whiteboard_ids"`
}

// MoveWhiteboardsToProject executes ZOOM_MOVE_WHITEBOARDS_TO_PROJECT (Move whiteboards to project).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) MoveWhiteboardsToProject(ctx context.Context, in MoveWhiteboardsToProjectParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ProjectID) == "" {
		return ToolResult{}, nil, errors.New("zoom: project_id is required")
	}
	if len(in.WhiteboardIDs) == 0 {
		return ToolResult{}, nil, errors.New("zoom: whiteboard_ids is required")
	}
	return c.execute(ctx, SlugMoveWhiteboardsToProject, in)
}

// RemoveWhiteboardClassificationParams holds input parameters for [Client.RemoveWhiteboardClassification] (ZOOM_REMOVE_WHITEBOARD_CLASSIFICATION).
type RemoveWhiteboardClassificationParams struct {
	// WhiteboardID: The whiteboard's unique identifier.
	WhiteboardID string `json:"whiteboardId"`
}

// RemoveWhiteboardClassification executes ZOOM_REMOVE_WHITEBOARD_CLASSIFICATION (Remove whiteboard classification).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) RemoveWhiteboardClassification(ctx context.Context, in RemoveWhiteboardClassificationParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.WhiteboardID) == "" {
		return ToolResult{}, nil, errors.New("zoom: whiteboardId is required")
	}
	return c.execute(ctx, SlugRemoveWhiteboardClassification, in)
}

// RemoveWhiteboardsFromProjectParams holds input parameters for [Client.RemoveWhiteboardsFromProject] (ZOOM_REMOVE_WHITEBOARDS_FROM_PROJECT).
type RemoveWhiteboardsFromProjectParams struct {
	// ProjectID: The project ID from which to remove the whiteboards.
	ProjectID string `json:"project_id"`
	// WhiteboardIDs: The list of whiteboard IDs to remove from the project.
	WhiteboardIDs []string `json:"whiteboard_ids"`
}

// RemoveWhiteboardsFromProject executes ZOOM_REMOVE_WHITEBOARDS_FROM_PROJECT (Remove whiteboards from project).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) RemoveWhiteboardsFromProject(ctx context.Context, in RemoveWhiteboardsFromProjectParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ProjectID) == "" {
		return ToolResult{}, nil, errors.New("zoom: project_id is required")
	}
	if len(in.WhiteboardIDs) == 0 {
		return ToolResult{}, nil, errors.New("zoom: whiteboard_ids is required")
	}
	return c.execute(ctx, SlugRemoveWhiteboardsFromProject, in)
}

// SearchCompanyContactsParams holds input parameters for [Client.SearchCompanyContacts] (ZOOM_SEARCH_COMPANY_CONTACTS).
type SearchCompanyContactsParams struct {
	// PageSize: The number of records to be returned with a single API call.
	PageSize *int64 `json:"page_size,omitzero"`
	// SearchKey: Provide the keyword - either first name, last name or email of the contact whom you have to search for.
	SearchKey string `json:"search_key"`
	// NextPageToken: The next page token is used to paginate through large result sets.
	NextPageToken string `json:"next_page_token,omitzero"`
	// QueryPresenceStatus: Set `query_presence_status` to `true` in order to include the presence status of a contact in the response.
	QueryPresenceStatus *bool `json:"query_presence_status,omitzero"`
}

// SearchCompanyContacts executes ZOOM_SEARCH_COMPANY_CONTACTS (Search company contacts).
func (c *Client) SearchCompanyContacts(ctx context.Context, in SearchCompanyContactsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SearchKey) == "" {
		return ToolResult{}, nil, errors.New("zoom: search_key is required")
	}
	return c.execute(ctx, SlugSearchCompanyContacts, in)
}

// UpdateClassificationLabelParams holds input parameters for [Client.UpdateClassificationLabel] (ZOOM_UPDATE_CLASSIFICATION_LABEL).
type UpdateClassificationLabelParams struct {
	// Name: The display name of the classification label.
	Name string `json:"name,omitzero"`
	// Color: The hex color code for the label.
	Color string `json:"color,omitzero"`
	// IsDefault: Whether this label should be automatically applied to new whiteboards.
	IsDefault *bool `json:"is_default,omitzero"`
	// Description: A description of what this classification label represents.
	Description string `json:"description,omitzero"`
	// GuidelineURL: An HTTPS URL linking to classification guidelines or policies.
	GuidelineURL string `json:"guideline_url,omitzero"`
	// ClassificationID: The unique identifier of the classification label to update.
	ClassificationID string `json:"classification_id"`
	// SensitivityLevel: The sensitivity rank of the label.
	SensitivityLevel *int64 `json:"sensitivity_level,omitzero"`
}

// UpdateClassificationLabel executes ZOOM_UPDATE_CLASSIFICATION_LABEL (Update classification label).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateClassificationLabel(ctx context.Context, in UpdateClassificationLabelParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ClassificationID) == "" {
		return ToolResult{}, nil, errors.New("zoom: classification_id is required")
	}
	return c.execute(ctx, SlugUpdateClassificationLabel, in)
}

// UpdateIQConversationCommentParams holds input parameters for [Client.UpdateIQConversationComment] (ZOOM_UPDATE_IQ_CONVERSATION_COMMENT).
type UpdateIQConversationCommentParams struct {
	// Comment: The updated text content of the comment.
	Comment string `json:"comment,omitzero"`
	// CommentID: The comment's unique identifier within that conversation.
	CommentID string `json:"comment_id"`
	// ConversationID: The conversation's unique identifier.
	ConversationID string `json:"conversation_id"`
	// MentionTeamIDs: List of team IDs mentioned in the comment.
	MentionTeamIDs []string `json:"mention_team_ids,omitzero"`
	// MentionUserIDs: List of user IDs mentioned in the comment.
	MentionUserIDs []string `json:"mention_user_ids,omitzero"`
	// TimeInRecording: The time in the recording where the comment should be anchored.
	TimeInRecording string `json:"time_in_recording,omitzero"`
}

// UpdateIQConversationComment executes ZOOM_UPDATE_IQ_CONVERSATION_COMMENT (Update IQ conversation comment).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Zoom toolkit documentation. Prefer [Client.UpdateZRAConversationComment].
func (c *Client) UpdateIQConversationComment(ctx context.Context, in UpdateIQConversationCommentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CommentID) == "" {
		return ToolResult{}, nil, errors.New("zoom: comment_id is required")
	}
	if strings.TrimSpace(in.ConversationID) == "" {
		return ToolResult{}, nil, errors.New("zoom: conversation_id is required")
	}
	return c.execute(ctx, SlugUpdateIQConversationComment, in)
}

// UpdateIQConversationHostParams holds input parameters for [Client.UpdateIQConversationHost] (ZOOM_UPDATE_IQ_CONVERSATION_HOST).
type UpdateIQConversationHostParams struct {
	// ID: The conversation's unique identifier.
	ID string `json:"id"`
	// HostID: The email address or user ID of the new host for the conversation.
	HostID string `json:"host_id"`
}

// UpdateIQConversationHost executes ZOOM_UPDATE_IQ_CONVERSATION_HOST (Update IQ conversation host).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Zoom toolkit documentation. Prefer [Client.UpdateZRAConversationHost].
func (c *Client) UpdateIQConversationHost(ctx context.Context, in UpdateIQConversationHostParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("zoom: id is required")
	}
	if strings.TrimSpace(in.HostID) == "" {
		return ToolResult{}, nil, errors.New("zoom: host_id is required")
	}
	return c.execute(ctx, SlugUpdateIQConversationHost, in)
}

// UpdateMeetingParams holds input parameters for [Client.UpdateMeeting] (ZOOM_UPDATE_A_MEETING).
type UpdateMeetingParams struct {
	// Type: Meeting types. `1` - Instant meeting. `2` - Scheduled meeting. `3` - Recurring meeting with no fixed time. `8` - Recurring meeting with...
	Type *int64 `json:"type,omitzero"`
	// Topic: Meeting topic.
	Topic string `json:"topic,omitzero"`
	// Agenda: Meeting description.
	Agenda string `json:"agenda,omitzero"`
	// Duration: Meeting duration in minutes.
	Duration *int64 `json:"duration,omitzero"`
	// Password: Meeting passcode.
	Password string `json:"password,omitzero"`
	// Timezone: The timezone to assign to the `start_time` value.
	Timezone string `json:"timezone,omitzero"`
	// MeetingID: The meeting's ID.
	MeetingID int64 `json:"meeting_id"`
	// StartTime: Meeting start time.
	StartTime string `json:"start_time,omitzero"`
	// TemplateID: Unique identifier of the meeting template.
	TemplateID string `json:"template_id,omitzero"`
	// PreSchedule: Whether to create a prescheduled meeting through the [GSuite...
	PreSchedule *bool `json:"pre_schedule,omitzero"`
	// ScheduleFor: The email address or `userId` of the user to schedule a meeting for.
	ScheduleFor string `json:"schedule_for,omitzero"`
	// OccurrenceID: Meeting occurrence ID.
	OccurrenceID string `json:"occurrence_id,omitzero"`
	// SettingsAudio: Determine how participants can join the audio portion of the meeting.
	SettingsAudio string `json:"settings__audio,omitzero"`
	// TrackingFields: Tracking fields.
	TrackingFields []json.RawMessage `json:"tracking_fields,omitzero"`
	// RecurrenceType: Recurrence meeting types.
	RecurrenceType *int64 `json:"recurrence__type,omitzero"`
	// SettingsUsePmi: Use a [personal meeting ID (PMI)](https://developers.zoom.us/docs/api/rest/using-zoom-apis/#understanding-personal-meeting-id-pmi).
	SettingsUsePmi *bool `json:"settings__use__pmi,omitzero"`
	// SettingsJbhTime: If the value of `join_before_host` field is set to true, use this field to indicate time limits for a participant to join a meeting...
	SettingsJbhTime *int64 `json:"settings__jbh__time,omitzero"`
	// SettingsResources: The meeting's resources.
	SettingsResources []json.RawMessage `json:"settings__resources,omitzero"`
	// SettingsWatermark: Add a watermark when viewing a shared screen.
	SettingsWatermark *bool `json:"settings__watermark,omitzero"`
	// SettingsCnMeeting: Host the meeting in China.
	SettingsCnMeeting *bool `json:"settings__cn__meeting,omitzero"`
	// SettingsFocusMode: Whether the [**Focus Mode** feature](https://support.zoom.us/hc/en-us/articles/360061113751-Using-focus-mode) is enabled when the...
	SettingsFocusMode *bool `json:"settings__focus__mode,omitzero"`
	// SettingsHostVideo: Start video when the host joins the meeting.
	SettingsHostVideo *bool `json:"settings__host__video,omitzero"`
	// SettingsInMeeting: Host meeting in India.
	SettingsInMeeting *bool `json:"settings__in__meeting,omitzero"`
	// RecurrenceEndTimes: Select how many times the meeting should recur before it is canceled.
	RecurrenceEndTimes *int64 `json:"recurrence__end__times,omitzero"`
	// SettingsCustomKeys: Custom keys and values assigned to the meeting.
	SettingsCustomKeys []json.RawMessage `json:"settings__custom__keys,omitzero"`
	// SettingsContactName: Contact name for registration.
	SettingsContactName string `json:"settings__contact__name,omitzero"`
	// SettingsWaitingRoom: Enable waiting room.
	SettingsWaitingRoom *bool `json:"settings__waiting__room,omitzero"`
	// RecurrenceMonthlyDay: Use this field **only if you're scheduling a recurring meeting of type** `3` to state the day in a month when the meeting should recur.
	RecurrenceMonthlyDay *int64 `json:"recurrence__monthly__day,omitzero"`
	// RecurrenceWeeklyDays: This field is required if you're scheduling a recurring meeting of type `2`, to state which days of the week the meeting should repeat.
	RecurrenceWeeklyDays string `json:"recurrence__weekly__days,omitzero"`
	// SettingsApprovalType: Enable registration and set approval for the registration.
	SettingsApprovalType *int64 `json:"settings__approval__type,omitzero"`
	// SettingsCalendarType: The type of calendar integration used to schedule the meeting.
	SettingsCalendarType *int64 `json:"settings__calendar__type,omitzero"`
	// SettingsContactEmail: Contact email for registration.
	SettingsContactEmail string `json:"settings__contact__email,omitzero"`
	// SettingsEnforceLogin: Only signed in users can join this meeting.
	SettingsEnforceLogin *bool `json:"settings__enforce__login,omitzero"`
	// RecurrenceMonthlyWeek: Use this field **only if you're scheduling a recurring meeting of type** `3` to state the week of the month when the meeting should recur.
	RecurrenceMonthlyWeek *int64 `json:"recurrence__monthly__week,omitzero"`
	// SettingsAutoRecording: Automatic recording.
	SettingsAutoRecording string `json:"settings__auto__recording,omitzero"`
	// SettingsEncryptionType: Choose between enhanced encryption and [end-to-end encryption](https://support.zoom.us/hc/en-us/articles/360048660871) when starting or...
	SettingsEncryptionType string `json:"settings__encryption__type,omitzero"`
	// SettingsPrivateMeeting: Whether the meeting is set as private.
	SettingsPrivateMeeting *bool `json:"settings__private__meeting,omitzero"`
	// RecurrenceEndDateTime: Select the final date when the meeting recurs before it is canceled.
	RecurrenceEndDateTime string `json:"recurrence__end__date__time,omitzero"`
	// SettingsInternalMeeting: Whether to set the meeting as an internal meeting.
	SettingsInternalMeeting *bool `json:"settings__internal__meeting,omitzero"`
	// SettingsMeetingInvitees: A list of the meeting's invitees.
	SettingsMeetingInvitees []json.RawMessage `json:"settings__meeting__invitees,omitzero"`
	// SettingsMuteUponEntry: Mute participants upon entry.
	SettingsMuteUponEntry *bool `json:"settings__mute__upon__entry,omitzero"`
	// RecurrenceRepeatInterval: Define the interval when the meeting should recur.
	RecurrenceRepeatInterval *int64 `json:"recurrence__repeat__interval,omitzero"`
	// SettingsAlternativeHosts: A semicolon-separated list of the meeting's alternative hosts" email addresses or IDs.
	SettingsAlternativeHosts string `json:"settings__alternative__hosts,omitzero"`
	// SettingsJoinBeforeHost: Allow participants to join the meeting before the host starts the meeting.
	SettingsJoinBeforeHost *bool `json:"settings__join__before__host,omitzero"`
	// SettingsParticipantVideo: Start video when participants join the meeting.
	SettingsParticipantVideo *bool `json:"settings__participant__video,omitzero"`
	// SettingsRegistrationType: Registration type.
	SettingsRegistrationType *int64 `json:"settings__registration__type,omitzero"`
	// SettingsCloseRegistration: Close registration after the event date.
	SettingsCloseRegistration *bool `json:"settings__close__registration,omitzero"`
	// SettingsEmailNotification: Whether to send email notifications to [alternative hosts](https://support.zoom.us/hc/en-us/articles/208220166) and [users with...
	SettingsEmailNotification *bool `json:"settings__email__notification,omitzero"`
	// SettingsShowShareButton: Show social share buttons on the meeting registration page.
	SettingsShowShareButton *bool `json:"settings__show__share__button,omitzero"`
	// RecurrenceMonthlyWeekDay: Use this field only if you"re scheduling a recurring meeting of type `3` to state a specific day in a week when a monthly meeting should...
	RecurrenceMonthlyWeekDay *int64 `json:"recurrence__monthly__week__day,omitzero"`
	// SettingsAuthenticationName: Authentication name set in the [authentication...
	SettingsAuthenticationName string `json:"settings__authentication__name,omitzero"`
	// SettingsBreakoutRoomRooms: Create room(s).
	SettingsBreakoutRoomRooms []json.RawMessage `json:"settings__breakout__room__rooms,omitzero"`
	// SettingsAuthenticationOption: Meeting authentication option ID.
	SettingsAuthenticationOption string `json:"settings__authentication__option,omitzero"`
	// SettingsBreakoutRoomEnable: Set this field's value to `true` to enable the [breakout room...
	SettingsBreakoutRoomEnable *bool `json:"settings__breakout__room__enable,omitzero"`
	// SettingsAudioConferenceInfo: Third party audio conference info.
	SettingsAudioConferenceInfo string `json:"settings__audio__conference__info,omitzero"`
	// SettingsAuthenticationDomains: If user has configured [Sign Into Zoom with Specified...
	SettingsAuthenticationDomains string `json:"settings__authentication__domains,omitzero"`
	// SettingsEnforceLoginDomains: Only signed in users with specified domains can join meetings.
	SettingsEnforceLoginDomains string `json:"settings__enforce__login__domains,omitzero"`
	// SettingsMeetingAuthentication: `true`- Only authenticated users can join meetings.
	SettingsMeetingAuthentication *bool `json:"settings__meeting__authentication,omitzero"`
	// SettingsAllowMultipleDevices: Allow attendees to join the meeting from multiple devices.
	SettingsAllowMultipleDevices *bool `json:"settings__allow__multiple__devices,omitzero"`
	// SettingsHostSaveVideoOrder: Whether the **Allow host to save video order** feature is enabled.
	SettingsHostSaveVideoOrder *bool `json:"settings__host__save__video__order,omitzero"`
	// SettingsAuthenticationException: The participants added here will receive unique meeting invite links and bypass authentication.
	SettingsAuthenticationException []json.RawMessage `json:"settings__authentication__exception,omitzero"`
	// SettingsGlobalDialInNumbers: Global dial-in countries or regions.
	SettingsGlobalDialInNumbers []json.RawMessage `json:"settings__global__dial__in__numbers,omitzero"`
	// SettingsGlobalDialInCountries: List of global dial-in countries.
	SettingsGlobalDialInCountries []string `json:"settings__global__dial__in__countries,omitzero"`
	// SettingsAutoStartMeetingSummary: Whether to automatically start meeting summary.
	SettingsAutoStartMeetingSummary *bool `json:"settings__auto__start__meeting__summary,omitzero"`
	// SettingsParticipantFocusedMeeting: Whether to set the meeting as a participant focused meeting.
	SettingsParticipantFocusedMeeting *bool `json:"settings__participant__focused__meeting,omitzero"`
	// SettingsAlternativeHostUpdatePolls: Whether the **Allow alternative hosts to add or edit polls** feature is enabled.
	SettingsAlternativeHostUpdatePolls *bool `json:"settings__alternative__host__update__polls,omitzero"`
	// SettingsLanguageInterpretationEnable: Whether to enable [language...
	SettingsLanguageInterpretationEnable *bool `json:"settings__language__interpretation__enable,omitzero"`
	// SettingsRegistrantsConfirmationEmail: Whether to send registrants an email confirmation.
	SettingsRegistrantsConfirmationEmail *bool `json:"settings__registrants__confirmation__email,omitzero"`
	// SettingsRegistrantsEmailNotification: Whether to send registrants email notifications about their registration approval, cancellation, or rejection.
	SettingsRegistrantsEmailNotification *bool `json:"settings__registrants__email__notification,omitzero"`
	// SettingsContinuousMeetingChatEnable: Whether to enable the **Enable continuous meeting chat** setting.
	SettingsContinuousMeetingChatEnable *bool `json:"settings__continuous__meeting__chat__enable,omitzero"`
	// SettingsApprovedDeniedRegionsDeniedList: List of countries or regions from where participants can not join this meeting.
	SettingsApprovedDeniedRegionsDeniedList []string `json:"settings__approved_denied_regions__denied__list,omitzero"`
	// SettingsAutoStartAiCompanionQuestions: Whether to automatically start AI Companion questions.
	SettingsAutoStartAiCompanionQuestions *bool `json:"settings__auto__start__ai__companion__questions,omitzero"`
	// SettingsLanguageInterpretationInterpreters: Information about the meeting's language interpreters.
	SettingsLanguageInterpretationInterpreters []json.RawMessage `json:"settings__language__interpretation__interpreters,omitzero"`
	// SettingsSignLanguageInterpretationEnable: Whether to enable [sign language...
	SettingsSignLanguageInterpretationEnable *bool `json:"settings__sign__language__interpretation__enable,omitzero"`
	// SettingsAlternativeHostsEmailNotification: Flag to determine whether to send email notifications to alternative hosts, default value is true.
	SettingsAlternativeHostsEmailNotification *bool `json:"settings__alternative__hosts__email__notification,omitzero"`
	// SettingsApprovedDeniedRegionsApprovedList: List of countries or regions from where participants can join this meeting.
	SettingsApprovedDeniedRegionsApprovedList []string `json:"settings__approved_denied_regions__approved__list,omitzero"`
	// SettingsMeetingChatAutoAddExternalUsers: Whether to enable the **Automatically add invited external users** setting.
	SettingsMeetingChatAutoAddExternalUsers *bool `json:"settings__meeting__chat__auto__add__external__users,omitzero"`
	// SettingsSignLanguageInterpretationInterpreters: Information about the meeting's sign language interpreters.
	SettingsSignLanguageInterpretationInterpreters []json.RawMessage `json:"settings__sign__language__interpretation__interpreters,omitzero"`
	// SettingsApprovedOrDeniedCountriesOrRegionsEnable: `true` - Setting enabled to either allow users or block users from specific regions to join your meetings.
	SettingsApprovedOrDeniedCountriesOrRegionsEnable *bool `json:"settings__approved__or__denied__countries__or__regions__enable,omitzero"`
	// SettingsApprovedOrDeniedCountriesOrRegionsMethod: Specify whether to allow users from specific regions to join this meeting, or block users from specific regions from joining this meeting.
	SettingsApprovedOrDeniedCountriesOrRegionsMethod string `json:"settings__approved__or__denied__countries__or__regions__method,omitzero"`
}

// UpdateMeeting executes ZOOM_UPDATE_A_MEETING (Update a meeting).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateMeeting(ctx context.Context, in UpdateMeetingParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugUpdateMeeting, in)
}

// UpdateProjectParams holds input parameters for [Client.UpdateProject] (ZOOM_UPDATE_PROJECT).
type UpdateProjectParams struct {
	// ProjectID: The unique identifier of the whiteboard project you want to update.
	ProjectID string `json:"project_id"`
	// ProjectName: The new name for the whiteboard project.
	ProjectName string `json:"project_name,omitzero"`
}

// UpdateProject executes ZOOM_UPDATE_PROJECT (Update a whiteboard project).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateProject(ctx context.Context, in UpdateProjectParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ProjectID) == "" {
		return ToolResult{}, nil, errors.New("zoom: project_id is required")
	}
	return c.execute(ctx, SlugUpdateProject, in)
}

// UpdateProjectCollaboratorsParams holds input parameters for [Client.UpdateProjectCollaborators] (ZOOM_UPDATE_PROJECT_COLLABORATORS).
type UpdateProjectCollaboratorsParams struct {
	// ProjectID: The unique identifier of the whiteboard project.
	ProjectID string `json:"project_id"`
	// Collaborators: List of collaborators to update with their new roles.
	Collaborators []json.RawMessage `json:"collaborators"`
}

// UpdateProjectCollaborators executes ZOOM_UPDATE_PROJECT_COLLABORATORS (Update project collaborators).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateProjectCollaborators(ctx context.Context, in UpdateProjectCollaboratorsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ProjectID) == "" {
		return ToolResult{}, nil, errors.New("zoom: project_id is required")
	}
	if len(in.Collaborators) == 0 {
		return ToolResult{}, nil, errors.New("zoom: collaborators is required")
	}
	return c.execute(ctx, SlugUpdateProjectCollaborators, in)
}

// UpdateTaskParams holds input parameters for [Client.UpdateTask] (ZOOM_UPDATE_TASK).
type UpdateTaskParams struct {
	// Title: New task title, up to 500 characters.
	Title string `json:"title,omitzero"`
	// Status: New task status.
	Status string `json:"status,omitzero"`
	// Starred: Whether the current user has starred the task.
	Starred *bool `json:"starred,omitzero"`
	// TaskID: Unique task ID returned by ZOOM_LIST_TASKS.
	TaskID string `json:"task_id"`
	// DueDate: New due date in YYYY-MM-DD format.
	DueDate string `json:"due_date,omitzero"`
	// Priority: New task priority.
	Priority string `json:"priority,omitzero"`
	// IsPublic: Whether everyone in the organization can access the task.
	IsPublic *bool `json:"is_public,omitzero"`
	// Description: New task description, up to 10,000 characters.
	Description string `json:"description,omitzero"`
}

// UpdateTask executes ZOOM_UPDATE_TASK (Update task).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateTask(ctx context.Context, in UpdateTaskParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TaskID) == "" {
		return ToolResult{}, nil, errors.New("zoom: task_id is required")
	}
	return c.execute(ctx, SlugUpdateTask, in)
}

// UpdateWhiteboardCollaboratorParams holds input parameters for [Client.UpdateWhiteboardCollaborator] (ZOOM_UPDATE_WHITEBOARD_COLLABORATOR).
type UpdateWhiteboardCollaboratorParams struct {
	// WhiteboardID: The unique identifier of the whiteboard.
	WhiteboardID string `json:"whiteboardId"`
	// Collaborators: List of collaborators to update.
	Collaborators []json.RawMessage `json:"collaborators"`
}

// UpdateWhiteboardCollaborator executes ZOOM_UPDATE_WHITEBOARD_COLLABORATOR (Update whiteboard collaborator).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateWhiteboardCollaborator(ctx context.Context, in UpdateWhiteboardCollaboratorParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.WhiteboardID) == "" {
		return ToolResult{}, nil, errors.New("zoom: whiteboardId is required")
	}
	if len(in.Collaborators) == 0 {
		return ToolResult{}, nil, errors.New("zoom: collaborators is required")
	}
	return c.execute(ctx, SlugUpdateWhiteboardCollaborator, in)
}

// UpdateWhiteboardShareSettingsParams holds input parameters for [Client.UpdateWhiteboardShareSettings] (ZOOM_UPDATE_WHITEBOARD_SHARE_SETTINGS).
type UpdateWhiteboardShareSettingsParams struct {
	// WhiteboardID: The ID of the whiteboard.
	WhiteboardID string `json:"whiteboard_id"`
	// ShareLinkSetting: Share link settings for the whiteboard.
	ShareLinkSetting json.RawMessage `json:"share_link_setting,omitzero"`
	// AdvancedShareSetting: Advanced share settings for the whiteboard.
	AdvancedShareSetting json.RawMessage `json:"advanced_share_setting,omitzero"`
}

// UpdateWhiteboardShareSettings executes ZOOM_UPDATE_WHITEBOARD_SHARE_SETTINGS (Update whiteboard share settings).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateWhiteboardShareSettings(ctx context.Context, in UpdateWhiteboardShareSettingsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.WhiteboardID) == "" {
		return ToolResult{}, nil, errors.New("zoom: whiteboard_id is required")
	}
	return c.execute(ctx, SlugUpdateWhiteboardShareSettings, in)
}

// UpdateZRAConversationCommentParams holds input parameters for [Client.UpdateZRAConversationComment] (ZOOM_UPDATE_ZRA_CONVERSATION_COMMENT).
type UpdateZRAConversationCommentParams struct {
	// Comment: The updated comment text.
	Comment string `json:"comment,omitzero"`
	// CommentID: The ID of the comment to update within the conversation.
	CommentID string `json:"comment_id"`
	// ConversationID: The ID of the Zoom Revenue Accelerator conversation containing the comment to update.
	ConversationID string `json:"conversation_id"`
	// MentionTeamIDs: List of team IDs to mention in the updated comment.
	MentionTeamIDs []string `json:"mention_team_ids,omitzero"`
	// MentionUserIDs: List of user IDs to mention in the updated comment.
	MentionUserIDs []string `json:"mention_user_ids,omitzero"`
	// TimeInRecording: The timestamp in the recording to associate with this comment (format: HH:MM:SS).
	TimeInRecording string `json:"time_in_recording,omitzero"`
}

// UpdateZRAConversationComment executes ZOOM_UPDATE_ZRA_CONVERSATION_COMMENT (Update ZRA conversation comment).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateZRAConversationComment(ctx context.Context, in UpdateZRAConversationCommentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CommentID) == "" {
		return ToolResult{}, nil, errors.New("zoom: comment_id is required")
	}
	if strings.TrimSpace(in.ConversationID) == "" {
		return ToolResult{}, nil, errors.New("zoom: conversation_id is required")
	}
	return c.execute(ctx, SlugUpdateZRAConversationComment, in)
}

// UpdateZRAConversationHostParams holds input parameters for [Client.UpdateZRAConversationHost] (ZOOM_UPDATE_ZRA_CONVERSATION_HOST).
type UpdateZRAConversationHostParams struct {
	// ID: The conversation's unique identifier.
	ID string `json:"id"`
	// HostID: The email address or user ID of the new host for the conversation.
	HostID string `json:"host_id"`
}

// UpdateZRAConversationHost executes ZOOM_UPDATE_ZRA_CONVERSATION_HOST (Update ZRA conversation host).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateZRAConversationHost(ctx context.Context, in UpdateZRAConversationHostParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("zoom: id is required")
	}
	if strings.TrimSpace(in.HostID) == "" {
		return ToolResult{}, nil, errors.New("zoom: host_id is required")
	}
	return c.execute(ctx, SlugUpdateZRAConversationHost, in)
}

// UploadWhiteboardFileParams holds input parameters for [Client.UploadWhiteboardFile] (ZOOM_UPLOAD_WHITEBOARD_FILE).
type UploadWhiteboardFileParams struct {
	// File: The file to upload to the whiteboard.
	File json.RawMessage `json:"file"`
}

// UploadWhiteboardFile executes ZOOM_UPLOAD_WHITEBOARD_FILE (Upload Whiteboard File).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UploadWhiteboardFile(ctx context.Context, in UploadWhiteboardFileParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.File); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("zoom: file is required")
	}
	return c.execute(ctx, SlugUploadWhiteboardFile, in)
}

// ValidateMarketplaceAppManifestParams holds input parameters for [Client.ValidateMarketplaceAppManifest] (ZOOM_VALIDATE_MARKETPLACE_APP_MANIFEST).
type ValidateMarketplaceAppManifestParams struct {
	// AppID: Optional app ID to validate the manifest against an existing marketplace app.
	AppID string `json:"app_id,omitzero"`
	// Manifest: The complete app manifest object to validate.
	Manifest json.RawMessage `json:"manifest"`
}

// ValidateMarketplaceAppManifest executes ZOOM_VALIDATE_MARKETPLACE_APP_MANIFEST (Validate marketplace app manifest).
func (c *Client) ValidateMarketplaceAppManifest(ctx context.Context, in ValidateMarketplaceAppManifestParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.Manifest); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("zoom: manifest is required")
	}
	return c.execute(ctx, SlugValidateMarketplaceAppManifest, in)
}
