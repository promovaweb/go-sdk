# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/zoom`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 6 pacote(s), 137 tipo(s), 7 função(ões), 141 método(s), 115 constante(s), 6 variável(is)

## Pacote `zoom`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/zoom"
```

Package zoom provides a typed Go client for the Composio Zoom
toolkit actions built on top of [github.com/promovaweb/go-sdk/connectors/composio].

A Composio account, API key, and a connected Zoom account are required.

# Quick Start

Use [NewClientFromEnv] to create both the Composio base connection and the
Zoom client from environment variables, or pass an existing
[*composio.Client] to [NewClient] when sharing one Composio connection
across multiple toolkits.

# Pinned Toolkit Version

By default, every call pins [DefaultVersion] ("20261210_00"). Use
[WithVersion] or COMPOSIO_ZOOM_VERSION to override the toolkit version.

# Errors and Safety

Upstream Zoom API failures returned through Composio are wrapped in
[*ProviderError] (matching [ErrProviderAPI] and [composio.ErrProviderError]),
while Composio platform failures remain [*composio.ToolExecutionError]
(matching [composio.ErrToolExecution]). Write and destructive actions are
never retried automatically.

### Constantes

- `DefaultVersion` = `"20261210_00"`: DefaultVersion is the pinned Composio Zoom toolkit version used by
- `SlugAddMeetingRegistrant` = `"ZOOM_ADD_A_MEETING_REGISTRANT"`: SlugAddMeetingRegistrant is the Composio tool slug for Add a meeting registrant.
- `SlugAddProjectCollaborators` = `"ZOOM_ADD_PROJECT_COLLABORATORS"`: SlugAddProjectCollaborators is the Composio tool slug for Add project collaborators.
- `SlugAddWebinarRegistrant` = `"ZOOM_ADD_A_WEBINAR_REGISTRANT"`: SlugAddWebinarRegistrant is the Composio tool slug for Add a webinar registrant.
- `SlugAddWhiteboardCollaborator` = `"ZOOM_ADD_WHITEBOARD_COLLABORATOR"`: SlugAddWhiteboardCollaborator is the Composio tool slug for Add whiteboard collaborator.
- `SlugApplyWhiteboardClassification` = `"ZOOM_APPLY_CLASSIFICATION_TO_WHITEBOARD"`: SlugApplyWhiteboardClassification is the Composio tool slug for Apply classification to whiteboard.
- `SlugCreateIQConversation` = `"ZOOM_CREATE_IQ_CONVERSATION"`: SlugCreateIQConversation is the Composio tool slug for Create IQ conversation.
- `SlugCreateIQConversationComment` = `"ZOOM_CREATE_IQ_CONVERSATION_COMMENT"`: SlugCreateIQConversationComment is the Composio tool slug for Create IQ conversation comment.
- `SlugCreateIQUserConversation` = `"ZOOM_CREATE_IQ_USER_CONVERSATION"`: SlugCreateIQUserConversation is the Composio tool slug for Create IQ user conversation.
- `SlugCreateMeeting` = `"ZOOM_CREATE_A_MEETING"`: SlugCreateMeeting is the Composio tool slug for Create a meeting.
- `SlugCreateProject` = `"ZOOM_CREATE_PROJECT"`: SlugCreateProject is the Composio tool slug for Create whiteboard project.
- `SlugCreateWhiteboard` = `"ZOOM_CREATE_WHITEBOARD"`: SlugCreateWhiteboard is the Composio tool slug for Create a whiteboard.
- `SlugCreateWhiteboardExport` = `"ZOOM_CREATE_WHITEBOARD_EXPORT"`: SlugCreateWhiteboardExport is the Composio tool slug for Create whiteboard export.
- `SlugCreateZRACRMAccounts` = `"ZOOM_CREATE_ZRA_CRM_ACCOUNTS"`: SlugCreateZRACRMAccounts is the Composio tool slug for Create ZRA CRM accounts.
- `SlugCreateZRACRMContacts` = `"ZOOM_CREATE_ZRA_CRM_CONTACTS"`: SlugCreateZRACRMContacts is the Composio tool slug for Create ZRA CRM contacts.
- `SlugCreateZRACRMDeals` = `"ZOOM_CREATE_ZRA_CRM_DEALS"`: SlugCreateZRACRMDeals is the Composio tool slug for Create ZRA CRM deals.
- `SlugCreateZRACRMLeads` = `"ZOOM_CREATE_ZRA_CRM_LEADS"`: SlugCreateZRACRMLeads is the Composio tool slug for Bulk import ZRA CRM leads.
- `SlugCreateZRACRMSettings` = `"ZOOM_CREATE_ZRA_CRM_SETTINGS"`: SlugCreateZRACRMSettings is the Composio tool slug for Create ZRA CRM settings.
- `SlugCreateZRAConversation` = `"ZOOM_CREATE_ZRA_CONVERSATION"`: SlugCreateZRAConversation is the Composio tool slug for Create ZRA conversation.
- `SlugCreateZRAConversationComment` = `"ZOOM_CREATE_ZRA_CONVERSATION_COMMENT"`: SlugCreateZRAConversationComment is the Composio tool slug for Create ZRA conversation comment.
- `SlugCreateZRAUserConversation` = `"ZOOM_CREATE_ZRA_USER_CONVERSATION"`: SlugCreateZRAUserConversation is the Composio tool slug for Create ZRA user conversation.
- `SlugDeleteIQConversation` = `"ZOOM_DELETE_IQ_CONVERSATION"`: SlugDeleteIQConversation is the Composio tool slug for Delete IQ conversation.
- `SlugDeleteIQConversationComment` = `"ZOOM_DELETE_IQ_CONVERSATION_COMMENT"`: SlugDeleteIQConversationComment is the Composio tool slug for Delete IQ conversation comment.
- `SlugDeleteIQDealActivities` = `"ZOOM_DELETE_IQ_DEAL_ACTIVITIES"`: SlugDeleteIQDealActivities is the Composio tool slug for Delete IQ deal activities.
- `SlugDeleteMeeting` = `"ZOOM_DELETE_A_MEETING"`: SlugDeleteMeeting is the Composio tool slug for Delete a meeting.
- `SlugDeleteMeetingRecordings` = `"ZOOM_DELETE_MEETING_RECORDINGS"`: SlugDeleteMeetingRecordings is the Composio tool slug for Delete meeting recordings.
- `SlugDeleteProject` = `"ZOOM_DELETE_PROJECT"`: SlugDeleteProject is the Composio tool slug for Delete whiteboard project.
- `SlugDeleteProjectCollaborator` = `"ZOOM_DELETE_PROJECT_COLLABORATOR"`: SlugDeleteProjectCollaborator is the Composio tool slug for Remove project collaborator.
- `SlugDeleteRecordingFile` = `"ZOOM_DELETE_RECORDING_FILE"`: SlugDeleteRecordingFile is the Composio tool slug for Delete recording file.
- `SlugDeleteWhiteboard` = `"ZOOM_DELETE_WHITEBOARD"`: SlugDeleteWhiteboard is the Composio tool slug for Delete whiteboard.
- `SlugDeleteWhiteboardCollaborator` = `"ZOOM_DELETE_WHITEBOARD_COLLABORATOR"`: SlugDeleteWhiteboardCollaborator is the Composio tool slug for Delete whiteboard collaborator.
- `SlugDeleteZRACRMSettings` = `"ZOOM_DELETE_ZRA_CRM_SETTINGS"`: SlugDeleteZRACRMSettings is the Composio tool slug for Delete ZRA CRM settings.
- `SlugDeleteZRAConversation` = `"ZOOM_DELETE_ZRA_CONVERSATION"`: SlugDeleteZRAConversation is the Composio tool slug for Delete ZRA conversation.
- `SlugDeleteZRAConversationComment` = `"ZOOM_DELETE_ZRA_CONVERSATION_COMMENT"`: SlugDeleteZRAConversationComment is the Composio tool slug for Delete ZRA conversation comment.
- `SlugDeleteZRADealActivities` = `"ZOOM_DELETE_ZRA_DEAL_ACTIVITIES"`: SlugDeleteZRADealActivities is the Composio tool slug for Delete ZRA deal activities.
- `SlugDownloadImportedWhiteboardFile` = `"ZOOM_DOWNLOAD_IMPORTED_WHITEBOARD_FILE"`: SlugDownloadImportedWhiteboardFile is the Composio tool slug for Download imported whiteboard file.
- `SlugDownloadRecordingFile` = `"ZOOM_DOWNLOAD_RECORDING_FILE"`: SlugDownloadRecordingFile is the Composio tool slug for Download recording file.
- `SlugDownloadWhiteboardExport` = `"ZOOM_DOWNLOAD_WHITEBOARD_EXPORT"`: SlugDownloadWhiteboardExport is the Composio tool slug for Download whiteboard export.
- `SlugDownloadWhiteboardSessionActivity` = `"ZOOM_DOWNLOAD_WHITEBOARD_SESSION_ACTIVITY"`: SlugDownloadWhiteboardSessionActivity is the Composio tool slug for Download whiteboard session activity.
- `SlugGetDailyUsageReport` = `"ZOOM_GET_DAILY_USAGE_REPORT"`: SlugGetDailyUsageReport is the Composio tool slug for Get daily usage report.
- `SlugGetIQConversationComments` = `"ZOOM_GET_IQ_CONVERSATION_COMMENTS"`: SlugGetIQConversationComments is the Composio tool slug for Get IQ conversation comments.
- `SlugGetIQConversationContentAnalysis` = `"ZOOM_GET_IQ_CONVERSATION_CONTENT_ANALYSIS"`: SlugGetIQConversationContentAnalysis is the Composio tool slug for Get IQ conversation content analysis.
- `SlugGetIQConversationInteractions` = `"ZOOM_GET_IQ_CONVERSATION_INTERACTIONS"`: SlugGetIQConversationInteractions is the Composio tool slug for Get IQ conversation interactions.
- `SlugGetIQConversationScorecards` = `"ZOOM_GET_IQ_CONVERSATION_SCORECARDS"`: SlugGetIQConversationScorecards is the Composio tool slug for Get IQ conversation scorecards.
- `SlugGetIQDeal` = `"ZOOM_GET_IQ_DEAL"`: SlugGetIQDeal is the Composio tool slug for Get IQ deal.
- `SlugGetIQDealActivities` = `"ZOOM_GET_IQ_DEAL_ACTIVITIES"`: SlugGetIQDealActivities is the Composio tool slug for Get IQ deal activities.
- `SlugGetIQUserConversationPlaylists` = `"ZOOM_GET_IQ_USER_CONVERSATIONS_PLAYLISTS"`: SlugGetIQUserConversationPlaylists is the Composio tool slug for Get IQ user conversation playlists.
- `SlugGetMarketplaceUserApps` = `"ZOOM_GET_MARKETPLACE_USER_APPS"`: SlugGetMarketplaceUserApps is the Composio tool slug for Get marketplace user apps.
- `SlugGetMarketplaceUserEntitlements` = `"ZOOM_GET_MARKETPLACE_USER_ENTITLEMENTS"`: SlugGetMarketplaceUserEntitlements is the Composio tool slug for Get marketplace user entitlements.
- `SlugGetMeeting` = `"ZOOM_GET_A_MEETING"`: SlugGetMeeting is the Composio tool slug for Get a meeting.
- `SlugGetMeetingRecordings` = `"ZOOM_GET_MEETING_RECORDINGS"`: SlugGetMeetingRecordings is the Composio tool slug for Get meeting recordings.
- `SlugGetMeetingSummary` = `"ZOOM_GET_A_MEETING_SUMMARY"`: SlugGetMeetingSummary is the Composio tool slug for Get a meeting summary (Paid accounts only).
- `SlugGetMeetingTranscript` = `"ZOOM_GET_MEETING_TRANSCRIPT"`: SlugGetMeetingTranscript is the Composio tool slug for Get meeting transcript.
- `SlugGetPastMeetingParticipants` = `"ZOOM_GET_PAST_MEETING_PARTICIPANTS"`: SlugGetPastMeetingParticipants is the Composio tool slug for Get past meeting participants.
- `SlugGetProject` = `"ZOOM_GET_PROJECT"`: SlugGetProject is the Composio tool slug for Get whiteboard project.
- `SlugGetUser` = `"ZOOM_GET_USER"`: SlugGetUser is the Composio tool slug for Get a user.
- `SlugGetUserSettings` = `"ZOOM_LIST_USERS_SETTINGS"`: SlugGetUserSettings is the Composio tool slug for Get user settings.
- `SlugGetWebinar` = `"ZOOM_GET_A_WEBINAR"`: SlugGetWebinar is the Composio tool slug for Get a webinar.
- `SlugGetWhiteboard` = `"ZOOM_GET_WHITEBOARD"`: SlugGetWhiteboard is the Composio tool slug for Get a whiteboard.
- `SlugGetWhiteboardExportStatus` = `"ZOOM_GET_WHITEBOARD_EXPORT_STATUS"`: SlugGetWhiteboardExportStatus is the Composio tool slug for Get whiteboard export status.
- `SlugGetWhiteboardSession` = `"ZOOM_GET_WHITEBOARD_SESSION"`: SlugGetWhiteboardSession is the Composio tool slug for Get a whiteboard session.
- `SlugGetZRAConversationComments` = `"ZOOM_GET_ZRA_CONVERSATION_COMMENTS"`: SlugGetZRAConversationComments is the Composio tool slug for Get ZRA conversation comments.
- `SlugGetZRAConversationInteractions` = `"ZOOM_GET_ZRA_CONVERSATION_INTERACTIONS"`: SlugGetZRAConversationInteractions is the Composio tool slug for Get ZRA conversation interactions.
- `SlugGetZRAConversationScorecards` = `"ZOOM_GET_ZRA_CONVERSATION_SCORECARDS"`: SlugGetZRAConversationScorecards is the Composio tool slug for Get ZRA conversation scorecards.
- `SlugGetZRADealActivities` = `"ZOOM_GET_ZRA_DEAL_ACTIVITIES"`: SlugGetZRADealActivities is the Composio tool slug for Get ZRA deal activities.
- `SlugImportWhiteboard` = `"ZOOM_IMPORT_WHITEBOARD"`: SlugImportWhiteboard is the Composio tool slug for Import whiteboard.
- `SlugListAllRecordings` = `"ZOOM_LIST_ALL_RECORDINGS"`: SlugListAllRecordings is the Composio tool slug for List all recordings.
- `SlugListArchivedFiles` = `"ZOOM_LIST_ARCHIVED_FILES"`: SlugListArchivedFiles is the Composio tool slug for List archived files.
- `SlugListDevices` = `"ZOOM_LIST_DEVICES"`: SlugListDevices is the Composio tool slug for List devices.
- `SlugListIQConversations` = `"ZOOM_LIST_IQ_CONVERSATIONS"`: SlugListIQConversations is the Composio tool slug for List IQ conversations.
- `SlugListIQDeals` = `"ZOOM_LIST_IQ_DEALS"`: SlugListIQDeals is the Composio tool slug for List IQ deals.
- `SlugListMarketplaceAppCustomFields` = `"ZOOM_LIST_MARKETPLACE_APP_CUSTOM_FIELDS"`: SlugListMarketplaceAppCustomFields is the Composio tool slug for List marketplace app custom fields.
- `SlugListMeetingNotes` = `"ZOOM_LIST_MEETING_NOTES"`: SlugListMeetingNotes is the Composio tool slug for List meeting notes.
- `SlugListMeetingRegistrants` = `"ZOOM_LIST_MEETING_REGISTRANTS"`: SlugListMeetingRegistrants is the Composio tool slug for List meeting registrants.
- `SlugListMeetingSummaryTemplates` = `"ZOOM_LIST_MEETING_SUMMARY_TEMPLATES"`: SlugListMeetingSummaryTemplates is the Composio tool slug for List meeting summary templates.
- `SlugListMeetings` = `"ZOOM_LIST_MEETINGS"`: SlugListMeetings is the Composio tool slug for List meetings.
- `SlugListPastMeetingInstances` = `"ZOOM_LIST_PAST_MEETING_INSTANCES"`: SlugListPastMeetingInstances is the Composio tool slug for List past meeting instances.
- `SlugListProjectCollaborators` = `"ZOOM_LIST_PROJECT_COLLABORATORS"`: SlugListProjectCollaborators is the Composio tool slug for List project collaborators.
- `SlugListProjects` = `"ZOOM_LIST_PROJECTS"`: SlugListProjects is the Composio tool slug for List whiteboard projects.
- `SlugListRecordingRegistrants` = `"ZOOM_LIST_RECORDING_REGISTRANTS"`: SlugListRecordingRegistrants is the Composio tool slug for List recording registrants.
- `SlugListTasks` = `"ZOOM_LIST_TASKS"`: SlugListTasks is the Composio tool slug for List tasks.
- `SlugListUserCollaborationDevices` = `"ZOOM_LIST_USERS_COLLABORATION_DEVICES"`: SlugListUserCollaborationDevices is the Composio tool slug for List user collaboration devices.
- `SlugListUsers` = `"ZOOM_LIST_USERS"`: SlugListUsers is the Composio tool slug for List users.
- `SlugListWebinarParticipants` = `"ZOOM_LIST_WEBINAR_PARTICIPANTS"`: SlugListWebinarParticipants is the Composio tool slug for List webinar participants.
- `SlugListWebinarRegistrants` = `"ZOOM_LIST_WEBINAR_REGISTRANTS"`: SlugListWebinarRegistrants is the Composio tool slug for List webinar registrants.
- `SlugListWebinars` = `"ZOOM_LIST_WEBINARS"`: SlugListWebinars is the Composio tool slug for List webinars.
- `SlugListWhiteboards` = `"ZOOM_LIST_WHITEBOARDS"`: SlugListWhiteboards is the Composio tool slug for List whiteboards.
- `SlugListZRACRMAccounts` = `"ZOOM_LIST_ZRA_CRM_ACCOUNTS"`: SlugListZRACRMAccounts is the Composio tool slug for List ZRA CRM accounts.
- `SlugListZRACRMContacts` = `"ZOOM_LIST_ZRA_CRM_CONTACTS"`: SlugListZRACRMContacts is the Composio tool slug for List ZRA CRM contacts.
- `SlugListZRACRMDeals` = `"ZOOM_LIST_ZRA_CRM_DEALS"`: SlugListZRACRMDeals is the Composio tool slug for List ZRA CRM deals.
- `SlugListZRACRMLeads` = `"ZOOM_LIST_ZRA_CRM_LEADS"`: SlugListZRACRMLeads is the Composio tool slug for List ZRA CRM leads.
- `SlugListZRACRMSettings` = `"ZOOM_LIST_ZRA_CRM_SETTINGS"`: SlugListZRACRMSettings is the Composio tool slug for List ZRA CRM settings.
- `SlugListZRAConversations` = `"ZOOM_LIST_ZRA_CONVERSATIONS"`: SlugListZRAConversations is the Composio tool slug for List ZRA conversations.
- `SlugListZRADeals` = `"ZOOM_LIST_ZRA_DEALS"`: SlugListZRADeals is the Composio tool slug for List ZRA deals.
- `SlugListZRAScheduled` = `"ZOOM_LIST_ZRA_SCHEDULED"`: SlugListZRAScheduled is the Composio tool slug for List ZRA scheduled items.
- `SlugListZRASettingsIndicators` = `"ZOOM_LIST_ZRA_SETTINGS_INDICATORS"`: SlugListZRASettingsIndicators is the Composio tool slug for List ZRA settings indicators.
- `SlugListZRAUserConversationPlaylists` = `"ZOOM_LIST_ZRA_USER_CONVERSATION_PLAYLISTS"`: SlugListZRAUserConversationPlaylists is the Composio tool slug for List ZRA user conversation playlists.
- `SlugMoveWhiteboardsToProject` = `"ZOOM_MOVE_WHITEBOARDS_TO_PROJECT"`: SlugMoveWhiteboardsToProject is the Composio tool slug for Move whiteboards to project.
- `SlugRemoveWhiteboardClassification` = `"ZOOM_REMOVE_WHITEBOARD_CLASSIFICATION"`: SlugRemoveWhiteboardClassification is the Composio tool slug for Remove whiteboard classification.
- `SlugRemoveWhiteboardsFromProject` = `"ZOOM_REMOVE_WHITEBOARDS_FROM_PROJECT"`: SlugRemoveWhiteboardsFromProject is the Composio tool slug for Remove whiteboards from project.
- `SlugSearchCompanyContacts` = `"ZOOM_SEARCH_COMPANY_CONTACTS"`: SlugSearchCompanyContacts is the Composio tool slug for Search company contacts.
- `SlugUpdateClassificationLabel` = `"ZOOM_UPDATE_CLASSIFICATION_LABEL"`: SlugUpdateClassificationLabel is the Composio tool slug for Update classification label.
- `SlugUpdateIQConversationComment` = `"ZOOM_UPDATE_IQ_CONVERSATION_COMMENT"`: SlugUpdateIQConversationComment is the Composio tool slug for Update IQ conversation comment.
- `SlugUpdateIQConversationHost` = `"ZOOM_UPDATE_IQ_CONVERSATION_HOST"`: SlugUpdateIQConversationHost is the Composio tool slug for Update IQ conversation host.
- `SlugUpdateMeeting` = `"ZOOM_UPDATE_A_MEETING"`: SlugUpdateMeeting is the Composio tool slug for Update a meeting.
- `SlugUpdateProject` = `"ZOOM_UPDATE_PROJECT"`: SlugUpdateProject is the Composio tool slug for Update a whiteboard project.
- `SlugUpdateProjectCollaborators` = `"ZOOM_UPDATE_PROJECT_COLLABORATORS"`: SlugUpdateProjectCollaborators is the Composio tool slug for Update project collaborators.
- `SlugUpdateTask` = `"ZOOM_UPDATE_TASK"`: SlugUpdateTask is the Composio tool slug for Update task.
- `SlugUpdateWhiteboardCollaborator` = `"ZOOM_UPDATE_WHITEBOARD_COLLABORATOR"`: SlugUpdateWhiteboardCollaborator is the Composio tool slug for Update whiteboard collaborator.
- `SlugUpdateWhiteboardShareSettings` = `"ZOOM_UPDATE_WHITEBOARD_SHARE_SETTINGS"`: SlugUpdateWhiteboardShareSettings is the Composio tool slug for Update whiteboard share settings.
- `SlugUpdateZRAConversationComment` = `"ZOOM_UPDATE_ZRA_CONVERSATION_COMMENT"`: SlugUpdateZRAConversationComment is the Composio tool slug for Update ZRA conversation comment.
- `SlugUpdateZRAConversationHost` = `"ZOOM_UPDATE_ZRA_CONVERSATION_HOST"`: SlugUpdateZRAConversationHost is the Composio tool slug for Update ZRA conversation host.
- `SlugUploadWhiteboardFile` = `"ZOOM_UPLOAD_WHITEBOARD_FILE"`: SlugUploadWhiteboardFile is the Composio tool slug for Upload Whiteboard File.
- `SlugValidateMarketplaceAppManifest` = `"ZOOM_VALIDATE_MARKETPLACE_APP_MANIFEST"`: SlugValidateMarketplaceAppManifest is the Composio tool slug for Validate marketplace app manifest.
- `Version` = `"0.2.0"`: Version is the semantic version of the zoom-composio-sdk-go module.

### Variáveis e Erros

- `ErrConfirmationRequired`: ErrConfirmationRequired is returned when a destructive or irreversible helper
- `ErrInstanceNotFound`: ErrInstanceNotFound is returned by [Client.MeetingSummary] when a numeric
- `ErrMeetingResultUncertain`: ErrMeetingResultUncertain is returned by [Client.ScheduleMeeting] when the
- `ErrProviderAPI`: ErrProviderAPI matches any [*ProviderError] returned when a Zoom tool
- `ErrRepeatedPageToken`: ErrRepeatedPageToken is returned by paginated helpers when the server repeats
- `ErrUnrecognizedResponse`: ErrUnrecognizedResponse is returned by high-level helpers when a tool

### Funções

```go
func EncodeZoomUUID(id string) string
```

- **Parâmetros:** `id string`
- **Retornos:** `string`

EncodeZoomUUID applies Zoom's double-URL-encoding rule when id starts with
"/" or contains "//". Numeric meeting IDs and UUIDs without those sequences
are returned trimmed and unchanged.

### Tipos

#### `type AddMeetingRegistrantParams` (struct)

```go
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
```

AddMeetingRegistrantParams holds input parameters for [Client.AddMeetingRegistrant] (ZOOM_ADD_A_MEETING_REGISTRANT).

**Campos:**

- `Org` (`string`) — tag ``json:"org,omitzero"``: Org: The registrant's organization.
- `Zip` (`string`) — tag ``json:"zip,omitzero"``: Zip: The registrant's ZIP or postal code.
- `City` (`string`) — tag ``json:"city,omitzero"``: City: The registrant's city.
- `Email` (`string`) — tag ``json:"email"``: Email: The registrant's email address.
- `Phone` (`string`) — tag ``json:"phone,omitzero"``: Phone: The registrant's phone number.
- `State` (`string`) — tag ``json:"state,omitzero"``: State: The registrant's state or province.
- `Address` (`string`) — tag ``json:"address,omitzero"``: Address: The registrant's address.
- `Country` (`string`) — tag ``json:"country,omitzero"``: Country: The registrant's two-letter [country code](https://marketplace.zoom.us/docs/api-reference/other-references/abbreviation-lists#countries).
- `Comments` (`string`) — tag ``json:"comments,omitzero"``: Comments: The registrant's questions and comments.
- `Industry` (`string`) — tag ``json:"industry,omitzero"``: Industry: The registrant's industry.
- `Language` (`string`) — tag ``json:"language,omitzero"``: Language: The registrant's language preference for confirmation emails: * `en-US` &mdash; English (US) * `de-DE` &mdash; German (Germany) *...
- `JobTitle` (`string`) — tag ``json:"job_title,omitzero"``: JobTitle: The registrant's job title.
- `LastName` (`string`) — tag ``json:"last_name"``: LastName: The registrant's last name.
- `FirstName` (`string`) — tag ``json:"first_name"``: FirstName: The registrant's first name.
- `MeetingID` (`int64`) — tag ``json:"meeting_id"``: MeetingID: The meeting's ID.
- `AutoApprove` (`*bool`) — tag ``json:"auto_approve,omitzero"``: AutoApprove: If a meeting was scheduled with the `approval_type` field value of `1` (manual approval) but you want to automatically approve meeting...
- `OccurrenceIDs` (`string`) — tag ``json:"occurrence_ids,omitzero"``: OccurrenceIDs: A comma-separated list of meeting occurrence IDs.
- `NoOfEmployees` (`string`) — tag ``json:"no_of_employees,omitzero"``: NoOfEmployees: The registrant's number of employees: * `1-20` * `21-50` * `51-100` * `101-500` * `500-1,000` * `1,001-5,000` * `5,001-10,000` * `More...
- `CustomQuestions` (`[]json.RawMessage`) — tag ``json:"custom_questions,omitzero"``: CustomQuestions: Information about custom questions.
- `PurchasingTimeFrame` (`string`) — tag ``json:"purchasing_time_frame,omitzero"``: PurchasingTimeFrame: The registrant's purchasing time frame: * `Within a month` * `1-3 months` * `4-6 months` * `More than 6 months` * `No timeframe`.
- `RoleInPurchaseProcess` (`string`) — tag ``json:"role_in_purchase_process,omitzero"``: RoleInPurchaseProcess: The registrant's role in the purchase process: * `Decision Maker` * `Evaluator/Recommender` * `Influencer` * `Not involved`.

#### `type AddProjectCollaboratorsParams` (struct)

```go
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
```

AddProjectCollaboratorsParams holds input parameters for [Client.AddProjectCollaborators] (ZOOM_ADD_PROJECT_COLLABORATORS).

**Campos:**

- `ProjectID` (`string`) — tag ``json:"project_id"``: ProjectID: The unique identifier of the whiteboard project.
- `Collaborators` (`[]json.RawMessage`) — tag ``json:"collaborators"``: Collaborators: List of users to add as collaborators with their email addresses and roles.
- `InviteMessage` (`string`) — tag ``json:"invite_message,omitzero"``: InviteMessage: A custom message to include with the project invitation.
- `SkipNotifications` (`*bool`) — tag ``json:"skip_notifications,omitzero"``: SkipNotifications: If set to true, collaborators will not receive email notifications about the invitation.

#### `type AddWebinarRegistrantParams` (struct)

```go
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
```

AddWebinarRegistrantParams holds input parameters for [Client.AddWebinarRegistrant] (ZOOM_ADD_A_WEBINAR_REGISTRANT).

**Campos:**

- `Org` (`string`) — tag ``json:"org,omitzero"``: Org: The registrant's organization.
- `Zip` (`string`) — tag ``json:"zip,omitzero"``: Zip: The registrant's ZIP or postal code.
- `City` (`string`) — tag ``json:"city,omitzero"``: City: The registrant's city.
- `Email` (`string`) — tag ``json:"email"``: Email: The registrant's email address.
- `Phone` (`string`) — tag ``json:"phone,omitzero"``: Phone: The registrant's phone number.
- `State` (`string`) — tag ``json:"state,omitzero"``: State: The registrant's state or province.
- `Address` (`string`) — tag ``json:"address,omitzero"``: Address: The registrant's address.
- `Country` (`string`) — tag ``json:"country,omitzero"``: Country: The registrant's two-letter [country code](https://developers.zoom.us/docs/api/rest/other-references/abbreviation-lists/#countries).
- `Comments` (`string`) — tag ``json:"comments,omitzero"``: Comments: The registrant's questions and comments.
- `Industry` (`string`) — tag ``json:"industry,omitzero"``: Industry: The registrant's industry.
- `Language` (`string`) — tag ``json:"language,omitzero"``: Language: The registrant's language preference for confirmation emails: * `en-US` - English (US) * `de-DE` - German (Germany) * `es-ES` - Spanish...
- `JobTitle` (`string`) — tag ``json:"job_title,omitzero"``: JobTitle: The registrant's job title.
- `LastName` (`string`) — tag ``json:"last_name,omitzero"``: LastName: The registrant's last name.
- `SourceID` (`string`) — tag ``json:"source_id,omitzero"``: SourceID: The tracking source's unique identifier.
- `FirstName` (`string`) — tag ``json:"first_name"``: FirstName: The registrant's first name.
- `WebinarID` (`string`) — tag ``json:"webinar_id"``: WebinarID: The webinar's ID.
- `OccurrenceIDs` (`string`) — tag ``json:"occurrence_ids,omitzero"``: OccurrenceIDs: A comma-separated list of webinar occurrence IDs.
- `NoOfEmployees` (`string`) — tag ``json:"no_of_employees,omitzero"``: NoOfEmployees: The registrant's number of employees: * `1-20` * `21-50` * `51-100` * `101-500` * `500-1,000` * `1,001-5,000` * `5,001-10,000` * `More...
- `CustomQuestions` (`[]json.RawMessage`) — tag ``json:"custom_questions,omitzero"``: CustomQuestions: Information about custom questions.
- `PurchasingTimeFrame` (`string`) — tag ``json:"purchasing_time_frame,omitzero"``: PurchasingTimeFrame: The registrant's purchasing time frame: * `Within a month` * `1-3 months` * `4-6 months` * `More than 6 months` * `No timeframe`.
- `RoleInPurchaseProcess` (`string`) — tag ``json:"role_in_purchase_process,omitzero"``: RoleInPurchaseProcess: The registrant's role in the purchase process: * `Decision Maker` * `Evaluator/Recommender` * `Influencer` * `Not involved`.

#### `type AddWhiteboardCollaboratorParams` (struct)

```go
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
```

AddWhiteboardCollaboratorParams holds input parameters for [Client.AddWhiteboardCollaborator] (ZOOM_ADD_WHITEBOARD_COLLABORATOR).

**Campos:**

- `Collaborators` (`[]json.RawMessage`) — tag ``json:"collaborators"``: Collaborators: List of users or channels to add as collaborators.
- `WhiteboardID` (`string`) — tag ``json:"whiteboard_id"``: WhiteboardID: The unique identifier of the whiteboard.
- `InviteMessage` (`string`) — tag ``json:"invite_message,omitzero"``: InviteMessage: A custom message to include with the collaborator invitation.
- `SkipNotifications` (`*bool`) — tag ``json:"skip_notifications,omitzero"``: SkipNotifications: If true, collaborators will not receive email or in-app notifications about the invitation.

#### `type ApplyWhiteboardClassificationParams` (struct)

```go
type ApplyWhiteboardClassificationParams struct {
	// WhiteboardID: The whiteboard's unique identifier.
	WhiteboardID string `json:"whiteboard_id"`
	// ClassificationID: The unique identifier of the classification label to apply to the whiteboard.
	ClassificationID string `json:"classification_id"`
}
```

ApplyWhiteboardClassificationParams holds input parameters for [Client.ApplyWhiteboardClassification] (ZOOM_APPLY_CLASSIFICATION_TO_WHITEBOARD).

**Campos:**

- `WhiteboardID` (`string`) — tag ``json:"whiteboard_id"``: WhiteboardID: The whiteboard's unique identifier.
- `ClassificationID` (`string`) — tag ``json:"classification_id"``: ClassificationID: The unique identifier of the classification label to apply to the whiteboard.

#### `type AttendanceEntry` (struct)

```go
type AttendanceEntry struct {
	// Key is the deduplication key used to group sessions (email:, user:, id:, or name:).
	Key string
	// UserID is the Zoom participant user_id when reported.
	UserID string
	// Name is the participant display name.
	Name string
	// Email is the participant email address when reported.
	Email string
	// TotalDuration is the merged non-overlapping attendance duration.
	TotalDuration time.Duration
	// Sessions is the number of join/leave records observed for this participant.
	Sessions int
	// FirstJoin is the earliest observed join time, or nil if unavailable.
	FirstJoin *time.Time
	// LastLeave is the latest observed leave time, or nil if unavailable.
	LastLeave *time.Time
	// Ongoing reports whether at least one session had no leave_time and no
	// MeetingEndTime was supplied to bound it.
	Ongoing bool
	// EndEstimated reports whether at least one open session was capped at
	// MeetingEndTime.
	EndEstimated bool
	// IdentityUncertain is true when the participant had neither email nor
	// user_id/id and could only be grouped by display name, meaning distinct
	// attendees sharing the same name cannot be separated.
	IdentityUncertain bool
}
```

AttendanceEntry summarizes total attendance for a single participant.

**Campos:**

- `Key` (`string`): Key is the deduplication key used to group sessions (email:, user:, id:, or name:).
- `UserID` (`string`): UserID is the Zoom participant user_id when reported.
- `Name` (`string`): Name is the participant display name.
- `Email` (`string`): Email is the participant email address when reported.
- `TotalDuration` (`time.Duration`): TotalDuration is the merged non-overlapping attendance duration.
- `Sessions` (`int`): Sessions is the number of join/leave records observed for this participant.
- `FirstJoin` (`*time.Time`): FirstJoin is the earliest observed join time, or nil if unavailable.
- `LastLeave` (`*time.Time`): LastLeave is the latest observed leave time, or nil if unavailable.
- `Ongoing` (`bool`): Ongoing reports whether at least one session had no leave_time and no
- `EndEstimated` (`bool`): EndEstimated reports whether at least one open session was capped at
- `IdentityUncertain` (`bool`): IdentityUncertain is true when the participant had neither email nor

#### `type AttendanceRequest` (struct)

```go
type AttendanceRequest struct {
	// MeetingID is the numeric meeting ID (latest instance) or instance UUID.
	// UUIDs starting with "/" or containing "//" are double-URL-encoded automatically.
	MeetingID string
	// MeetingEndTime optionally caps open participant sessions that have no
	// leave_time, marking EndEstimated: true instead of Ongoing: true.
	MeetingEndTime *time.Time
	// PageSize overrides the page size per API call (>= 0).
	PageSize int
	// MaxPages bounds the number of pages fetched (defaults to 50; >= 0).
	MaxPages int
}
```

AttendanceRequest holds parameters for [Client.AttendanceReport].

**Campos:**

- `MeetingID` (`string`): MeetingID is the numeric meeting ID (latest instance) or instance UUID.
- `MeetingEndTime` (`*time.Time`): MeetingEndTime optionally caps open participant sessions that have no
- `PageSize` (`int`): PageSize overrides the page size per API call (>= 0).
- `MaxPages` (`int`): MaxPages bounds the number of pages fetched (defaults to 50; >= 0).

#### `type AttendanceResult` (struct)

```go
type AttendanceResult struct {
	// MeetingID is the normalized meeting identifier queried.
	MeetingID string
	// Entries lists aggregated attendance per participant.
	Entries []AttendanceEntry
	// PagesRead is the number of API pages successfully fetched.
	PagesRead int
	// Truncated reports whether additional pages remained after MaxPages.
	Truncated bool
	// LogIDs holds the Composio log ID of every API call made.
	LogIDs []string
	// Raw holds the raw JSON payload of the last API call.
	Raw json.RawMessage
	// Raws holds the raw JSON payload of every API call made.
	Raws []json.RawMessage
}
```

AttendanceResult holds the aggregated attendance report from
[Client.AttendanceReport].

**Campos:**

- `MeetingID` (`string`): MeetingID is the normalized meeting identifier queried.
- `Entries` (`[]AttendanceEntry`): Entries lists aggregated attendance per participant.
- `PagesRead` (`int`): PagesRead is the number of API pages successfully fetched.
- `Truncated` (`bool`): Truncated reports whether additional pages remained after MaxPages.
- `LogIDs` (`[]string`): LogIDs holds the Composio log ID of every API call made.
- `Raw` (`json.RawMessage`): Raw holds the raw JSON payload of the last API call.
- `Raws` (`[]json.RawMessage`): Raws holds the raw JSON payload of every API call made.

#### `type Client` (struct)

```go
type Client struct {
	// composio is the underlying Platform API v3.1 client.
	composio *composio.Client
	// version is the pinned Zoom toolkit version.
	version string
	// connectedAccountID is the optional default connected account ID.
	connectedAccountID string
	// userID is the optional default Composio user ID.
	userID string
}
```

Client executes typed Zoom toolkit actions through a parent
[*composio.Client]. It is safe for concurrent use.

**Construtores:**

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

- **Parâmetros:** `base *composio.Client`, `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClient constructs a typed Zoom [Client] backed by base.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClientFromEnv creates a Composio connection via
[composio.NewClientFromEnv] (reading COMPOSIO_API_KEY and related Composio
environment variables) and returns a configured Zoom [Client].

It also reads optional Zoom defaults from
COMPOSIO_ZOOM_CONNECTED_ACCOUNT_ID, COMPOSIO_ZOOM_USER_ID, and
COMPOSIO_ZOOM_VERSION. Explicit [Option] values passed in opts take
precedence over environment variables.

**Métodos:**

```go
func (c *Client) AddMeetingRegistrant(ctx context.Context, in AddMeetingRegistrantParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AddMeetingRegistrantParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AddMeetingRegistrant executes ZOOM_ADD_A_MEETING_REGISTRANT (Add a meeting registrant).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) AddProjectCollaborators(ctx context.Context, in AddProjectCollaboratorsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AddProjectCollaboratorsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AddProjectCollaborators executes ZOOM_ADD_PROJECT_COLLABORATORS (Add project collaborators).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) AddWebinarRegistrant(ctx context.Context, in AddWebinarRegistrantParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AddWebinarRegistrantParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AddWebinarRegistrant executes ZOOM_ADD_A_WEBINAR_REGISTRANT (Add a webinar registrant).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) AddWhiteboardCollaborator(ctx context.Context, in AddWhiteboardCollaboratorParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AddWhiteboardCollaboratorParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AddWhiteboardCollaborator executes ZOOM_ADD_WHITEBOARD_COLLABORATOR (Add whiteboard collaborator).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ApplyWhiteboardClassification(ctx context.Context, in ApplyWhiteboardClassificationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ApplyWhiteboardClassificationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ApplyWhiteboardClassification executes ZOOM_APPLY_CLASSIFICATION_TO_WHITEBOARD (Apply classification to whiteboard).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) AttendanceReport(ctx context.Context, req AttendanceRequest) (AttendanceResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req AttendanceRequest`
- **Retornos:** `AttendanceResult`, `error`

AttendanceReport paginates [Client.GetPastMeetingParticipants] and aggregates
total attendance per person, merging overlapping sessions so concurrent
devices are not double-counted.

When a participant has no email, user_id, or id, sessions are grouped by name
with IdentityUncertain set to true. A participant record with no identifier
at all returns [ErrUnrecognizedResponse] alongside any partial data already read.

```go
func (c *Client) CreateIQConversation(ctx context.Context, in CreateIQConversationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateIQConversationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateIQConversation executes ZOOM_CREATE_IQ_CONVERSATION (Create IQ conversation).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Zoom toolkit documentation. Prefer [Client.CreateZRAConversation].

```go
func (c *Client) CreateIQConversationComment(ctx context.Context, in CreateIQConversationCommentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateIQConversationCommentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateIQConversationComment executes ZOOM_CREATE_IQ_CONVERSATION_COMMENT (Create IQ conversation comment).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Zoom toolkit documentation. Prefer [Client.CreateZRAConversationComment].

```go
func (c *Client) CreateIQUserConversation(ctx context.Context, in CreateIQUserConversationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateIQUserConversationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateIQUserConversation executes ZOOM_CREATE_IQ_USER_CONVERSATION (Create IQ user conversation).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Zoom toolkit documentation. Prefer [Client.CreateZRAUserConversation].

```go
func (c *Client) CreateMeeting(ctx context.Context, in CreateMeetingParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateMeetingParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateMeeting executes ZOOM_CREATE_A_MEETING (Create a meeting).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateProject(ctx context.Context, in CreateProjectParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateProjectParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateProject executes ZOOM_CREATE_PROJECT (Create whiteboard project).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateWhiteboard(ctx context.Context, in CreateWhiteboardParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateWhiteboardParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateWhiteboard executes ZOOM_CREATE_WHITEBOARD (Create a whiteboard).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateWhiteboardExport(ctx context.Context, in CreateWhiteboardExportParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateWhiteboardExportParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateWhiteboardExport executes ZOOM_CREATE_WHITEBOARD_EXPORT (Create whiteboard export).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateZRACRMAccounts(ctx context.Context, in CreateZRACRMAccountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateZRACRMAccountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateZRACRMAccounts executes ZOOM_CREATE_ZRA_CRM_ACCOUNTS (Create ZRA CRM accounts).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CreateZRACRMContacts(ctx context.Context, in CreateZRACRMContactsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateZRACRMContactsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateZRACRMContacts executes ZOOM_CREATE_ZRA_CRM_CONTACTS (Create ZRA CRM contacts).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CreateZRACRMDeals(ctx context.Context, in CreateZRACRMDealsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateZRACRMDealsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateZRACRMDeals executes ZOOM_CREATE_ZRA_CRM_DEALS (Create ZRA CRM deals).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CreateZRACRMLeads(ctx context.Context, in CreateZRACRMLeadsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateZRACRMLeadsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateZRACRMLeads executes ZOOM_CREATE_ZRA_CRM_LEADS (Bulk import ZRA CRM leads).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CreateZRACRMSettings(ctx context.Context, in CreateZRACRMSettingsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateZRACRMSettingsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateZRACRMSettings executes ZOOM_CREATE_ZRA_CRM_SETTINGS (Create ZRA CRM settings).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateZRAConversation(ctx context.Context, in CreateZRAConversationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateZRAConversationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateZRAConversation executes ZOOM_CREATE_ZRA_CONVERSATION (Create ZRA conversation).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateZRAConversationComment(ctx context.Context, in CreateZRAConversationCommentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateZRAConversationCommentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateZRAConversationComment executes ZOOM_CREATE_ZRA_CONVERSATION_COMMENT (Create ZRA conversation comment).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateZRAUserConversation(ctx context.Context, in CreateZRAUserConversationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateZRAUserConversationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateZRAUserConversation executes ZOOM_CREATE_ZRA_USER_CONVERSATION (Create ZRA user conversation).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) DeleteIQConversation(ctx context.Context, in DeleteIQConversationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteIQConversationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteIQConversation executes ZOOM_DELETE_IQ_CONVERSATION (Delete IQ conversation).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteIQConversationComment(ctx context.Context, in DeleteIQConversationCommentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteIQConversationCommentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteIQConversationComment executes ZOOM_DELETE_IQ_CONVERSATION_COMMENT (Delete IQ conversation comment).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

Deprecated: Marked deprecated in the Composio Zoom toolkit documentation. Prefer [Client.DeleteZRAConversationComment].

```go
func (c *Client) DeleteIQDealActivities(ctx context.Context, in DeleteIQDealActivitiesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteIQDealActivitiesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteIQDealActivities executes ZOOM_DELETE_IQ_DEAL_ACTIVITIES (Delete IQ deal activities).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

Deprecated: Marked deprecated in the Composio Zoom toolkit documentation. Prefer [Client.DeleteZRADealActivities].

```go
func (c *Client) DeleteMeeting(ctx context.Context, in DeleteMeetingParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteMeetingParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteMeeting executes ZOOM_DELETE_A_MEETING (Delete a meeting).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteMeetingRecordings(ctx context.Context, in DeleteMeetingRecordingsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteMeetingRecordingsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteMeetingRecordings executes ZOOM_DELETE_MEETING_RECORDINGS (Delete meeting recordings).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteProject(ctx context.Context, in DeleteProjectParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteProjectParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteProject executes ZOOM_DELETE_PROJECT (Delete whiteboard project).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteProjectCollaborator(ctx context.Context, in DeleteProjectCollaboratorParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteProjectCollaboratorParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteProjectCollaborator executes ZOOM_DELETE_PROJECT_COLLABORATOR (Remove project collaborator).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteRecordingFile(ctx context.Context, in DeleteRecordingFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteRecordingFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteRecordingFile executes ZOOM_DELETE_RECORDING_FILE (Delete recording file).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteRecordings(ctx context.Context, req DeleteRecordingsRequest) (DeleteRecordingsResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req DeleteRecordingsRequest`
- **Retornos:** `DeleteRecordingsResult`, `error`

DeleteRecordings moves cloud recordings to trash by default, or permanently
deletes them when both Permanent and ConfirmPermanentDelete are true.

This destructive operation is never retried automatically.

```go
func (c *Client) DeleteWhiteboard(ctx context.Context, in DeleteWhiteboardParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteWhiteboardParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteWhiteboard executes ZOOM_DELETE_WHITEBOARD (Delete whiteboard).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteWhiteboardCollaborator(ctx context.Context, in DeleteWhiteboardCollaboratorParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteWhiteboardCollaboratorParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteWhiteboardCollaborator executes ZOOM_DELETE_WHITEBOARD_COLLABORATOR (Delete whiteboard collaborator).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteZRACRMSettings(ctx context.Context, in DeleteZRACRMSettingsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteZRACRMSettingsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteZRACRMSettings executes ZOOM_DELETE_ZRA_CRM_SETTINGS (Delete ZRA CRM settings).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteZRAConversation(ctx context.Context, in DeleteZRAConversationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteZRAConversationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteZRAConversation executes ZOOM_DELETE_ZRA_CONVERSATION (Delete ZRA conversation).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteZRAConversationComment(ctx context.Context, in DeleteZRAConversationCommentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteZRAConversationCommentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteZRAConversationComment executes ZOOM_DELETE_ZRA_CONVERSATION_COMMENT (Delete ZRA conversation comment).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteZRADealActivities(ctx context.Context, in DeleteZRADealActivitiesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteZRADealActivitiesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteZRADealActivities executes ZOOM_DELETE_ZRA_DEAL_ACTIVITIES (Delete ZRA deal activities).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DownloadImportedWhiteboardFile(ctx context.Context, in DownloadImportedWhiteboardFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DownloadImportedWhiteboardFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DownloadImportedWhiteboardFile executes ZOOM_DOWNLOAD_IMPORTED_WHITEBOARD_FILE (Download imported whiteboard file).

```go
func (c *Client) DownloadRecordingFile(ctx context.Context, in DownloadRecordingFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DownloadRecordingFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DownloadRecordingFile executes ZOOM_DOWNLOAD_RECORDING_FILE (Download recording file).

```go
func (c *Client) DownloadWhiteboardExport(ctx context.Context, in DownloadWhiteboardExportParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DownloadWhiteboardExportParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DownloadWhiteboardExport executes ZOOM_DOWNLOAD_WHITEBOARD_EXPORT (Download whiteboard export).

```go
func (c *Client) DownloadWhiteboardSessionActivity(ctx context.Context, in DownloadWhiteboardSessionActivityParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DownloadWhiteboardSessionActivityParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DownloadWhiteboardSessionActivity executes ZOOM_DOWNLOAD_WHITEBOARD_SESSION_ACTIVITY (Download whiteboard session activity).

```go
func (c *Client) GetDailyUsageReport(ctx context.Context, in GetDailyUsageReportParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetDailyUsageReportParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetDailyUsageReport executes ZOOM_GET_DAILY_USAGE_REPORT (Get daily usage report).

```go
func (c *Client) GetIQConversationComments(ctx context.Context, in GetIQConversationCommentsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetIQConversationCommentsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetIQConversationComments executes ZOOM_GET_IQ_CONVERSATION_COMMENTS (Get IQ conversation comments).

Deprecated: Marked deprecated in the Composio Zoom toolkit documentation. Prefer [Client.GetZRAConversationComments].

```go
func (c *Client) GetIQConversationContentAnalysis(ctx context.Context, in GetIQConversationContentAnalysisParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetIQConversationContentAnalysisParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetIQConversationContentAnalysis executes ZOOM_GET_IQ_CONVERSATION_CONTENT_ANALYSIS (Get IQ conversation content analysis).

```go
func (c *Client) GetIQConversationInteractions(ctx context.Context, in GetIQConversationInteractionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetIQConversationInteractionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetIQConversationInteractions executes ZOOM_GET_IQ_CONVERSATION_INTERACTIONS (Get IQ conversation interactions).

Deprecated: Marked deprecated in the Composio Zoom toolkit documentation. Prefer [Client.GetZRAConversationInteractions].

```go
func (c *Client) GetIQConversationScorecards(ctx context.Context, in GetIQConversationScorecardsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetIQConversationScorecardsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetIQConversationScorecards executes ZOOM_GET_IQ_CONVERSATION_SCORECARDS (Get IQ conversation scorecards).

Deprecated: Marked deprecated in the Composio Zoom toolkit documentation. Prefer [Client.GetZRAConversationScorecards].

```go
func (c *Client) GetIQDeal(ctx context.Context, in GetIQDealParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetIQDealParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetIQDeal executes ZOOM_GET_IQ_DEAL (Get IQ deal).

```go
func (c *Client) GetIQDealActivities(ctx context.Context, in GetIQDealActivitiesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetIQDealActivitiesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetIQDealActivities executes ZOOM_GET_IQ_DEAL_ACTIVITIES (Get IQ deal activities).

Deprecated: Marked deprecated in the Composio Zoom toolkit documentation. Prefer [Client.GetZRADealActivities].

```go
func (c *Client) GetIQUserConversationPlaylists(ctx context.Context, in GetIQUserConversationPlaylistsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetIQUserConversationPlaylistsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetIQUserConversationPlaylists executes ZOOM_GET_IQ_USER_CONVERSATIONS_PLAYLISTS (Get IQ user conversation playlists).

Deprecated: Marked deprecated in the Composio Zoom toolkit documentation. Prefer [Client.ListZRAUserConversationPlaylists].

```go
func (c *Client) GetMarketplaceUserApps(ctx context.Context, in GetMarketplaceUserAppsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetMarketplaceUserAppsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetMarketplaceUserApps executes ZOOM_GET_MARKETPLACE_USER_APPS (Get marketplace user apps).

```go
func (c *Client) GetMarketplaceUserEntitlements(ctx context.Context, in GetMarketplaceUserEntitlementsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetMarketplaceUserEntitlementsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetMarketplaceUserEntitlements executes ZOOM_GET_MARKETPLACE_USER_ENTITLEMENTS (Get marketplace user entitlements).

```go
func (c *Client) GetMeeting(ctx context.Context, in GetMeetingParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetMeetingParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetMeeting executes ZOOM_GET_A_MEETING (Get a meeting).

```go
func (c *Client) GetMeetingRecordings(ctx context.Context, in GetMeetingRecordingsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetMeetingRecordingsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetMeetingRecordings executes ZOOM_GET_MEETING_RECORDINGS (Get meeting recordings).

```go
func (c *Client) GetMeetingSummary(ctx context.Context, in GetMeetingSummaryParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetMeetingSummaryParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetMeetingSummary executes ZOOM_GET_A_MEETING_SUMMARY (Get a meeting summary (Paid accounts only)).

```go
func (c *Client) GetMeetingTranscript(ctx context.Context, in GetMeetingTranscriptParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetMeetingTranscriptParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetMeetingTranscript executes ZOOM_GET_MEETING_TRANSCRIPT (Get meeting transcript).

```go
func (c *Client) GetPastMeetingParticipants(ctx context.Context, in GetPastMeetingParticipantsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPastMeetingParticipantsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPastMeetingParticipants executes ZOOM_GET_PAST_MEETING_PARTICIPANTS (Get past meeting participants).

```go
func (c *Client) GetProject(ctx context.Context, in GetProjectParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetProjectParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetProject executes ZOOM_GET_PROJECT (Get whiteboard project).

```go
func (c *Client) GetUser(ctx context.Context, in GetUserParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetUserParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetUser executes ZOOM_GET_USER (Get a user).

```go
func (c *Client) GetUserSettings(ctx context.Context, in GetUserSettingsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetUserSettingsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetUserSettings executes ZOOM_LIST_USERS_SETTINGS (Get user settings).

```go
func (c *Client) GetWebinar(ctx context.Context, in GetWebinarParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetWebinarParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetWebinar executes ZOOM_GET_A_WEBINAR (Get a webinar).

```go
func (c *Client) GetWhiteboard(ctx context.Context, in GetWhiteboardParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetWhiteboardParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetWhiteboard executes ZOOM_GET_WHITEBOARD (Get a whiteboard).

```go
func (c *Client) GetWhiteboardExportStatus(ctx context.Context, in GetWhiteboardExportStatusParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetWhiteboardExportStatusParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetWhiteboardExportStatus executes ZOOM_GET_WHITEBOARD_EXPORT_STATUS (Get whiteboard export status).

```go
func (c *Client) GetWhiteboardSession(ctx context.Context, in GetWhiteboardSessionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetWhiteboardSessionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetWhiteboardSession executes ZOOM_GET_WHITEBOARD_SESSION (Get a whiteboard session).

```go
func (c *Client) GetZRAConversationComments(ctx context.Context, in GetZRAConversationCommentsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetZRAConversationCommentsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetZRAConversationComments executes ZOOM_GET_ZRA_CONVERSATION_COMMENTS (Get ZRA conversation comments).

```go
func (c *Client) GetZRAConversationInteractions(ctx context.Context, in GetZRAConversationInteractionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetZRAConversationInteractionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetZRAConversationInteractions executes ZOOM_GET_ZRA_CONVERSATION_INTERACTIONS (Get ZRA conversation interactions).

```go
func (c *Client) GetZRAConversationScorecards(ctx context.Context, in GetZRAConversationScorecardsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetZRAConversationScorecardsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetZRAConversationScorecards executes ZOOM_GET_ZRA_CONVERSATION_SCORECARDS (Get ZRA conversation scorecards).

```go
func (c *Client) GetZRADealActivities(ctx context.Context, in GetZRADealActivitiesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetZRADealActivitiesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetZRADealActivities executes ZOOM_GET_ZRA_DEAL_ACTIVITIES (Get ZRA deal activities).

```go
func (c *Client) ImportWhiteboard(ctx context.Context, in ImportWhiteboardParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ImportWhiteboardParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ImportWhiteboard executes ZOOM_IMPORT_WHITEBOARD (Import whiteboard).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ListAllRecordings(ctx context.Context, in ListAllRecordingsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAllRecordingsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAllRecordings executes ZOOM_LIST_ALL_RECORDINGS (List all recordings).

```go
func (c *Client) ListArchivedFiles(ctx context.Context, in ListArchivedFilesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListArchivedFilesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListArchivedFiles executes ZOOM_LIST_ARCHIVED_FILES (List archived files).

```go
func (c *Client) ListDevices(ctx context.Context, in ListDevicesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListDevicesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListDevices executes ZOOM_LIST_DEVICES (List devices).

```go
func (c *Client) ListIQConversations(ctx context.Context, in ListIQConversationsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListIQConversationsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListIQConversations executes ZOOM_LIST_IQ_CONVERSATIONS (List IQ conversations).

Deprecated: Marked deprecated in the Composio Zoom toolkit documentation. Prefer [Client.ListZRAConversations].

```go
func (c *Client) ListIQDeals(ctx context.Context, in ListIQDealsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListIQDealsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListIQDeals executes ZOOM_LIST_IQ_DEALS (List IQ deals).

Deprecated: Marked deprecated in the Composio Zoom toolkit documentation. Prefer [Client.ListZRADeals].

```go
func (c *Client) ListMarketplaceAppCustomFields(ctx context.Context, in ListMarketplaceAppCustomFieldsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListMarketplaceAppCustomFieldsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListMarketplaceAppCustomFields executes ZOOM_LIST_MARKETPLACE_APP_CUSTOM_FIELDS (List marketplace app custom fields).

```go
func (c *Client) ListMeetingNotes(ctx context.Context, in ListMeetingNotesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListMeetingNotesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListMeetingNotes executes ZOOM_LIST_MEETING_NOTES (List meeting notes).

```go
func (c *Client) ListMeetingRegistrants(ctx context.Context, in ListMeetingRegistrantsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListMeetingRegistrantsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListMeetingRegistrants executes ZOOM_LIST_MEETING_REGISTRANTS (List meeting registrants).

```go
func (c *Client) ListMeetingSummaryTemplates(ctx context.Context, in ListMeetingSummaryTemplatesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListMeetingSummaryTemplatesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListMeetingSummaryTemplates executes ZOOM_LIST_MEETING_SUMMARY_TEMPLATES (List meeting summary templates).

```go
func (c *Client) ListMeetings(ctx context.Context, in ListMeetingsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListMeetingsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListMeetings executes ZOOM_LIST_MEETINGS (List meetings).

```go
func (c *Client) ListPastMeetingInstances(ctx context.Context, in ListPastMeetingInstancesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPastMeetingInstancesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPastMeetingInstances executes ZOOM_LIST_PAST_MEETING_INSTANCES (List past meeting instances).

```go
func (c *Client) ListProjectCollaborators(ctx context.Context, in ListProjectCollaboratorsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListProjectCollaboratorsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListProjectCollaborators executes ZOOM_LIST_PROJECT_COLLABORATORS (List project collaborators).

```go
func (c *Client) ListProjects(ctx context.Context, in ListProjectsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListProjectsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListProjects executes ZOOM_LIST_PROJECTS (List whiteboard projects).

```go
func (c *Client) ListRecordingRegistrants(ctx context.Context, in ListRecordingRegistrantsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListRecordingRegistrantsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListRecordingRegistrants executes ZOOM_LIST_RECORDING_REGISTRANTS (List recording registrants).

```go
func (c *Client) ListTasks(ctx context.Context, in ListTasksParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListTasksParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListTasks executes ZOOM_LIST_TASKS (List tasks).

```go
func (c *Client) ListUserCollaborationDevices(ctx context.Context, in ListUserCollaborationDevicesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListUserCollaborationDevicesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListUserCollaborationDevices executes ZOOM_LIST_USERS_COLLABORATION_DEVICES (List user collaboration devices).

```go
func (c *Client) ListUsers(ctx context.Context, in ListUsersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListUsersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListUsers executes ZOOM_LIST_USERS (List users).

```go
func (c *Client) ListWebinarParticipants(ctx context.Context, in ListWebinarParticipantsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListWebinarParticipantsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListWebinarParticipants executes ZOOM_LIST_WEBINAR_PARTICIPANTS (List webinar participants).

```go
func (c *Client) ListWebinarRegistrants(ctx context.Context, in ListWebinarRegistrantsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListWebinarRegistrantsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListWebinarRegistrants executes ZOOM_LIST_WEBINAR_REGISTRANTS (List webinar registrants).

```go
func (c *Client) ListWebinars(ctx context.Context, in ListWebinarsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListWebinarsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListWebinars executes ZOOM_LIST_WEBINARS (List webinars).

```go
func (c *Client) ListWhiteboards(ctx context.Context, in ListWhiteboardsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListWhiteboardsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListWhiteboards executes ZOOM_LIST_WHITEBOARDS (List whiteboards).

```go
func (c *Client) ListZRACRMAccounts(ctx context.Context, in ListZRACRMAccountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListZRACRMAccountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListZRACRMAccounts executes ZOOM_LIST_ZRA_CRM_ACCOUNTS (List ZRA CRM accounts).

```go
func (c *Client) ListZRACRMContacts(ctx context.Context, in ListZRACRMContactsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListZRACRMContactsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListZRACRMContacts executes ZOOM_LIST_ZRA_CRM_CONTACTS (List ZRA CRM contacts).

```go
func (c *Client) ListZRACRMDeals(ctx context.Context, in ListZRACRMDealsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListZRACRMDealsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListZRACRMDeals executes ZOOM_LIST_ZRA_CRM_DEALS (List ZRA CRM deals).

```go
func (c *Client) ListZRACRMLeads(ctx context.Context, in ListZRACRMLeadsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListZRACRMLeadsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListZRACRMLeads executes ZOOM_LIST_ZRA_CRM_LEADS (List ZRA CRM leads).

```go
func (c *Client) ListZRACRMSettings(ctx context.Context, in ListZRACRMSettingsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListZRACRMSettingsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListZRACRMSettings executes ZOOM_LIST_ZRA_CRM_SETTINGS (List ZRA CRM settings).

```go
func (c *Client) ListZRAConversations(ctx context.Context, in ListZRAConversationsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListZRAConversationsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListZRAConversations executes ZOOM_LIST_ZRA_CONVERSATIONS (List ZRA conversations).

```go
func (c *Client) ListZRADeals(ctx context.Context, in ListZRADealsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListZRADealsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListZRADeals executes ZOOM_LIST_ZRA_DEALS (List ZRA deals).

```go
func (c *Client) ListZRAScheduled(ctx context.Context, in ListZRAScheduledParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListZRAScheduledParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListZRAScheduled executes ZOOM_LIST_ZRA_SCHEDULED (List ZRA scheduled items).

```go
func (c *Client) ListZRASettingsIndicators(ctx context.Context, in ListZRASettingsIndicatorsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListZRASettingsIndicatorsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListZRASettingsIndicators executes ZOOM_LIST_ZRA_SETTINGS_INDICATORS (List ZRA settings indicators).

```go
func (c *Client) ListZRAUserConversationPlaylists(ctx context.Context, in ListZRAUserConversationPlaylistsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListZRAUserConversationPlaylistsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListZRAUserConversationPlaylists executes ZOOM_LIST_ZRA_USER_CONVERSATION_PLAYLISTS (List ZRA user conversation playlists).

```go
func (c *Client) MeetingRecordings(ctx context.Context, req MeetingRecordingsRequest) (MeetingRecordingsResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req MeetingRecordingsRequest`
- **Retornos:** `MeetingRecordingsResult`, `error`

MeetingRecordings fetches cloud recording metadata for a meeting or webinar,
protecting any recording password and download access token in [ProtectedValue].

```go
func (c *Client) MeetingSummary(ctx context.Context, req MeetingSummaryRequest) (MeetingSummaryResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req MeetingSummaryRequest`
- **Retornos:** `MeetingSummaryResult`, `error`

MeetingSummary retrieves a Zoom AI Companion meeting summary by instance UUID,
or resolves the latest ended instance UUID from a numeric MeetingID first.

```go
func (c *Client) MeetingTranscript(ctx context.Context, req MeetingTranscriptRequest) (MeetingTranscriptResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req MeetingTranscriptRequest`
- **Retornos:** `MeetingTranscriptResult`, `error`

MeetingTranscript fetches a meeting transcript via [Client.GetMeetingTranscript],
preserving verbatim text and parsing WebVTT cues when present.

```go
func (c *Client) MoveWhiteboardsToProject(ctx context.Context, in MoveWhiteboardsToProjectParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in MoveWhiteboardsToProjectParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

MoveWhiteboardsToProject executes ZOOM_MOVE_WHITEBOARDS_TO_PROJECT (Move whiteboards to project).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) RemoveWhiteboardClassification(ctx context.Context, in RemoveWhiteboardClassificationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RemoveWhiteboardClassificationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RemoveWhiteboardClassification executes ZOOM_REMOVE_WHITEBOARD_CLASSIFICATION (Remove whiteboard classification).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) RemoveWhiteboardsFromProject(ctx context.Context, in RemoveWhiteboardsFromProjectParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RemoveWhiteboardsFromProjectParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RemoveWhiteboardsFromProject executes ZOOM_REMOVE_WHITEBOARDS_FROM_PROJECT (Remove whiteboards from project).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) ScheduleMeeting(ctx context.Context, req ScheduleMeetingRequest) (ScheduledMeeting, error)
```

- **Parâmetros:** `ctx context.Context`, `req ScheduleMeetingRequest`
- **Retornos:** `ScheduledMeeting`, `error`

ScheduleMeeting creates a scheduled Zoom meeting preserving wall-clock time
in the chosen IANA timezone without shifting the hour.

This write operation is never retried automatically. If Zoom succeeds without
returning an identifier or join URL, [ErrMeetingResultUncertain] is returned.

```go
func (c *Client) SearchCompanyContacts(ctx context.Context, in SearchCompanyContactsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SearchCompanyContactsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SearchCompanyContacts executes ZOOM_SEARCH_COMPANY_CONTACTS (Search company contacts).

```go
func (c *Client) UpcomingMeetings(ctx context.Context, req UpcomingMeetingsRequest) (UpcomingMeetingsResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req UpcomingMeetingsRequest`
- **Retornos:** `UpcomingMeetingsResult`, `error`

UpcomingMeetings paginates [Client.ListMeetings] and returns upcoming (or
filtered) meetings with cursor-loop protection and precision-safe IDs.

```go
func (c *Client) UpdateClassificationLabel(ctx context.Context, in UpdateClassificationLabelParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateClassificationLabelParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateClassificationLabel executes ZOOM_UPDATE_CLASSIFICATION_LABEL (Update classification label).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateIQConversationComment(ctx context.Context, in UpdateIQConversationCommentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateIQConversationCommentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateIQConversationComment executes ZOOM_UPDATE_IQ_CONVERSATION_COMMENT (Update IQ conversation comment).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Zoom toolkit documentation. Prefer [Client.UpdateZRAConversationComment].

```go
func (c *Client) UpdateIQConversationHost(ctx context.Context, in UpdateIQConversationHostParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateIQConversationHostParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateIQConversationHost executes ZOOM_UPDATE_IQ_CONVERSATION_HOST (Update IQ conversation host).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Zoom toolkit documentation. Prefer [Client.UpdateZRAConversationHost].

```go
func (c *Client) UpdateMeeting(ctx context.Context, in UpdateMeetingParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateMeetingParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateMeeting executes ZOOM_UPDATE_A_MEETING (Update a meeting).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateProject(ctx context.Context, in UpdateProjectParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateProjectParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateProject executes ZOOM_UPDATE_PROJECT (Update a whiteboard project).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateProjectCollaborators(ctx context.Context, in UpdateProjectCollaboratorsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateProjectCollaboratorsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateProjectCollaborators executes ZOOM_UPDATE_PROJECT_COLLABORATORS (Update project collaborators).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateTask(ctx context.Context, in UpdateTaskParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateTaskParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateTask executes ZOOM_UPDATE_TASK (Update task).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateWhiteboardCollaborator(ctx context.Context, in UpdateWhiteboardCollaboratorParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateWhiteboardCollaboratorParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateWhiteboardCollaborator executes ZOOM_UPDATE_WHITEBOARD_COLLABORATOR (Update whiteboard collaborator).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateWhiteboardShareSettings(ctx context.Context, in UpdateWhiteboardShareSettingsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateWhiteboardShareSettingsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateWhiteboardShareSettings executes ZOOM_UPDATE_WHITEBOARD_SHARE_SETTINGS (Update whiteboard share settings).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateZRAConversationComment(ctx context.Context, in UpdateZRAConversationCommentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateZRAConversationCommentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateZRAConversationComment executes ZOOM_UPDATE_ZRA_CONVERSATION_COMMENT (Update ZRA conversation comment).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateZRAConversationHost(ctx context.Context, in UpdateZRAConversationHostParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateZRAConversationHostParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateZRAConversationHost executes ZOOM_UPDATE_ZRA_CONVERSATION_HOST (Update ZRA conversation host).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UploadWhiteboardFile(ctx context.Context, in UploadWhiteboardFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadWhiteboardFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UploadWhiteboardFile executes ZOOM_UPLOAD_WHITEBOARD_FILE (Upload Whiteboard File).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ValidateMarketplaceAppManifest(ctx context.Context, in ValidateMarketplaceAppManifestParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ValidateMarketplaceAppManifestParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ValidateMarketplaceAppManifest executes ZOOM_VALIDATE_MARKETPLACE_APP_MANIFEST (Validate marketplace app manifest).

```go
func (c *Client) Version() string
```

- **Retornos:** `string`

Version returns the active pinned Zoom toolkit version.

#### `type CreateIQConversationCommentParams` (struct)

```go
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
```

CreateIQConversationCommentParams holds input parameters for [Client.CreateIQConversationComment] (ZOOM_CREATE_IQ_CONVERSATION_COMMENT).

**Campos:**

- `Comment` (`string`) — tag ``json:"comment"``: Comment: The text content of the comment to add to the conversation.
- `IsPrivate` (`*bool`) — tag ``json:"is_private,omitzero"``: IsPrivate: Whether the comment is private (visible only to specific users) or public (visible to all conversation participants).
- `ConversationID` (`string`) — tag ``json:"conversation_id"``: ConversationID: The conversation's unique identifier.
- `MentionTeamIDs` (`[]string`) — tag ``json:"mention_team_ids,omitzero"``: MentionTeamIDs: Array of team IDs to mention in the comment.
- `MentionUserIDs` (`[]string`) — tag ``json:"mention_user_ids,omitzero"``: MentionUserIDs: Array of user IDs to mention in the comment.
- `ParentCommentID` (`string`) — tag ``json:"parent_comment_id,omitzero"``: ParentCommentID: Parent comment ID for threaded replies.
- `TimeInRecording` (`string`) — tag ``json:"time_in_recording,omitzero"``: TimeInRecording: Timestamp in the recording where the comment should be anchored.

#### `type CreateIQConversationParams` (struct)

```go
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
```

CreateIQConversationParams holds input parameters for [Client.CreateIQConversation] (ZOOM_CREATE_IQ_CONVERSATION).

**Campos:**

- `Topic` (`string`) — tag ``json:"topic,omitzero"``: Topic: Topic or title of the conversation.
- `HostID` (`string`) — tag ``json:"host_id,omitzero"``: HostID: User ID of the conversation host.
- `Duration` (`*int64`) — tag ``json:"duration,omitzero"``: Duration: Duration of the conversation in seconds.
- `MeetingID` (`string`) — tag ``json:"meeting_id,omitzero"``: MeetingID: Meeting ID to associate with this conversation.
- `StartTime` (`string`) — tag ``json:"start_time,omitzero"``: StartTime: Conversation start time in ISO 8601 date-time format (e.g., 2024-01-15T10:30:00Z).
- `PrimaryLanguage` (`string`) — tag ``json:"primary_language,omitzero"``: PrimaryLanguage: Primary language code for the conversation (e.g., 'en', 'es', 'fr').
- `ConversationType` (`string`) — tag ``json:"conversation_type,omitzero"``: ConversationType: Type of conversation (e.g., 'meeting', 'phone', 'external').

#### `type CreateIQUserConversationParams` (struct)

```go
type CreateIQUserConversationParams struct {
	// ID: The user ID or email address of the user.
	ID string `json:"id,omitzero"`
	// Type: The type of conversation (e.g., 'meeting', 'phone_call').
	Type string `json:"type,omitzero"`
	// Topic: The topic or title of the conversation.
	Topic string `json:"topic,omitzero"`
}
```

CreateIQUserConversationParams holds input parameters for [Client.CreateIQUserConversation] (ZOOM_CREATE_IQ_USER_CONVERSATION).

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitzero"``: ID: The user ID or email address of the user.
- `Type` (`string`) — tag ``json:"type,omitzero"``: Type: The type of conversation (e.g., 'meeting', 'phone_call').
- `Topic` (`string`) — tag ``json:"topic,omitzero"``: Topic: The topic or title of the conversation.

#### `type CreateMeetingParams` (struct)

```go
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
```

CreateMeetingParams holds input parameters for [Client.CreateMeeting] (ZOOM_CREATE_A_MEETING).

**Campos:**

- `Type` (`*int64`) — tag ``json:"type,omitzero"``: Type: The type of meeting.
- `Topic` (`string`) — tag ``json:"topic,omitzero"``: Topic: The meeting's topic.
- `Agenda` (`string`) — tag ``json:"agenda,omitzero"``: Agenda: The meeting's agenda.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user's user ID or email address.
- `Duration` (`*int64`) — tag ``json:"duration,omitzero"``: Duration: The meeting's scheduled duration, in minutes.
- `Password` (`string`) — tag ``json:"password,omitzero"``: Password: The passcode required to join the meeting.
- `Timezone` (`string`) — tag ``json:"timezone,omitzero"``: Timezone: The timezone to assign to the `start_time` value.
- `StartTime` (`string`) — tag ``json:"start_time,omitzero"``: StartTime: The meeting's start time.
- `TemplateID` (`string`) — tag ``json:"template_id,omitzero"``: TemplateID: The account admin meeting template ID used to schedule a meeting using a [meeting...
- `PreSchedule` (`*bool`) — tag ``json:"pre_schedule,omitzero"``: PreSchedule: Whether to create a prescheduled meeting via the [GSuite...
- `ScheduleFor` (`string`) — tag ``json:"schedule_for,omitzero"``: ScheduleFor: The email address or user ID of the user to schedule a meeting for.
- `SettingsAudio` (`string`) — tag ``json:"settings__audio,omitzero"``: SettingsAudio: How participants join the audio portion of the meeting.
- `TrackingFields` (`[]json.RawMessage`) — tag ``json:"tracking_fields,omitzero"``: TrackingFields: Information about the meeting's tracking fields.
- `DefaultPassword` (`*bool`) — tag ``json:"default_password,omitzero"``: DefaultPassword: Whether to generate a default passcode using the user's settings.
- `RecurrenceType` (`*int64`) — tag ``json:"recurrence__type,omitzero"``: RecurrenceType: Recurrence meeting types.
- `SettingsUsePmi` (`*bool`) — tag ``json:"settings__use__pmi,omitzero"``: SettingsUsePmi: Whether to use a [Personal Meeting ID...
- `SettingsJbhTime` (`*int64`) — tag ``json:"settings__jbh__time,omitzero"``: SettingsJbhTime: If the value of the `join_before_host` field is `true`, this field indicates the time limits when a participant can join a meeting...
- `SettingsResources` (`[]json.RawMessage`) — tag ``json:"settings__resources,omitzero"``: SettingsResources: The meeting's resources.
- `SettingsWatermark` (`*bool`) — tag ``json:"settings__watermark,omitzero"``: SettingsWatermark: Whether to add a watermark when viewing a shared screen.
- `SettingsCnMeeting` (`*bool`) — tag ``json:"settings__cn__meeting,omitzero"``: SettingsCnMeeting: Whether to host the meeting in China (CN).
- `SettingsFocusMode` (`*bool`) — tag ``json:"settings__focus__mode,omitzero"``: SettingsFocusMode: Whether to enable the [**Focus Mode** feature](https://support.zoom.us/hc/en-us/articles/360061113751-Using-focus-mode) when the meeting...
- `SettingsHostVideo` (`*bool`) — tag ``json:"settings__host__video,omitzero"``: SettingsHostVideo: Whether to start meetings with the host video on.
- `SettingsInMeeting` (`*bool`) — tag ``json:"settings__in__meeting,omitzero"``: SettingsInMeeting: Whether to host the meeting in India (IN).
- `RecurrenceEndTimes` (`*int64`) — tag ``json:"recurrence__end__times,omitzero"``: RecurrenceEndTimes: Select how many times the meeting should recur before it is canceled.
- `SettingsContactName` (`string`) — tag ``json:"settings__contact__name,omitzero"``: SettingsContactName: The contact name for meeting registration.
- `SettingsWaitingRoom` (`*bool`) — tag ``json:"settings__waiting__room,omitzero"``: SettingsWaitingRoom: Whether to enable the [**Waiting Room** feature](https://support.zoom.us/hc/en-us/articles/115000332726-Waiting-Room).
- `RecurrenceMonthlyDay` (`*int64`) — tag ``json:"recurrence__monthly__day,omitzero"``: RecurrenceMonthlyDay: Use this field **only if you're scheduling a recurring meeting of type** `3` to state the day in a month when the meeting should recur.
- `RecurrenceWeeklyDays` (`string`) — tag ``json:"recurrence__weekly__days,omitzero"``: RecurrenceWeeklyDays: This field is required if you're scheduling a recurring meeting of type `2` to state the days of the week when the meeting should repeat.
- `SettingsApprovalType` (`*int64`) — tag ``json:"settings__approval__type,omitzero"``: SettingsApprovalType: Enable meeting registration approval.
- `SettingsContactEmail` (`string`) — tag ``json:"settings__contact__email,omitzero"``: SettingsContactEmail: The contact email address for meeting registration.
- `RecurrenceMonthlyWeek` (`*int64`) — tag ``json:"recurrence__monthly__week,omitzero"``: RecurrenceMonthlyWeek: Use this field **only if you're scheduling a recurring meeting of type** `3` to state the week of the month when the meeting should recur.
- `SettingsAutoRecording` (`string`) — tag ``json:"settings__auto__recording,omitzero"``: SettingsAutoRecording: The automatic recording settings.
- `SettingsEncryptionType` (`string`) — tag ``json:"settings__encryption__type,omitzero"``: SettingsEncryptionType: The type of [end-to-end (E2EE) encryption](https://support.zoom.us/hc/en-us/articles/360048660871) to use for the meeting.
- `SettingsPrivateMeeting` (`*bool`) — tag ``json:"settings__private__meeting,omitzero"``: SettingsPrivateMeeting: Whether to set the meeting as private.
- `RecurrenceEndDateTime` (`string`) — tag ``json:"recurrence__end__date__time,omitzero"``: RecurrenceEndDateTime: Select the final date when the meeting will recur before it is canceled.
- `SettingsInternalMeeting` (`*bool`) — tag ``json:"settings__internal__meeting,omitzero"``: SettingsInternalMeeting: Whether to set the meeting as an internal meeting.
- `SettingsMeetingInvitees` (`[]json.RawMessage`) — tag ``json:"settings__meeting__invitees,omitzero"``: SettingsMeetingInvitees: A list of the meeting's invitees.
- `SettingsMuteUponEntry` (`*bool`) — tag ``json:"settings__mute__upon__entry,omitzero"``: SettingsMuteUponEntry: Whether to mute participants upon entry.
- `RecurrenceRepeatInterval` (`*int64`) — tag ``json:"recurrence__repeat__interval,omitzero"``: RecurrenceRepeatInterval: Define the interval when the meeting should recur.
- `SettingsAlternativeHosts` (`string`) — tag ``json:"settings__alternative__hosts,omitzero"``: SettingsAlternativeHosts: A semicolon-separated list of the meeting's alternative hosts" email addresses or IDs.
- `SettingsJoinBeforeHost` (`*bool`) — tag ``json:"settings__join__before__host,omitzero"``: SettingsJoinBeforeHost: Whether participants can join the meeting before its host.
- `SettingsParticipantVideo` (`*bool`) — tag ``json:"settings__participant__video,omitzero"``: SettingsParticipantVideo: Whether to start meetings with the participant video on.
- `SettingsRegistrationType` (`*int64`) — tag ``json:"settings__registration__type,omitzero"``: SettingsRegistrationType: The meeting's registration type.
- `SettingsCloseRegistration` (`*bool`) — tag ``json:"settings__close__registration,omitzero"``: SettingsCloseRegistration: Whether to close registration after the event date.
- `SettingsEmailNotification` (`*bool`) — tag ``json:"settings__email__notification,omitzero"``: SettingsEmailNotification: Whether to send email notifications to [alternative hosts](https://support.zoom.us/hc/en-us/articles/208220166) and [users with...
- `SettingsShowShareButton` (`*bool`) — tag ``json:"settings__show__share__button,omitzero"``: SettingsShowShareButton: Whether to include social media sharing buttons on the meeting's registration page.
- `RecurrenceMonthlyWeekDay` (`*int64`) — tag ``json:"recurrence__monthly__week__day,omitzero"``: RecurrenceMonthlyWeekDay: Use this field **only if you're scheduling a recurring meeting of type** `3` to state a specific day in a week when the monthly meeting...
- `SettingsBreakoutRoomRooms` (`[]json.RawMessage`) — tag ``json:"settings__breakout__room__rooms,omitzero"``: SettingsBreakoutRoomRooms: Information about the breakout rooms.
- `SettingsAuthenticationOption` (`string`) — tag ``json:"settings__authentication__option,omitzero"``: SettingsAuthenticationOption: If the `meeting_authentication` value is `true`, the type of authentication required for users to join a meeting.
- `SettingsBreakoutRoomEnable` (`*bool`) — tag ``json:"settings__breakout__room__enable,omitzero"``: SettingsBreakoutRoomEnable: Whether to enable the [**Breakout Room...
- `SettingsAudioConferenceInfo` (`string`) — tag ``json:"settings__audio__conference__info,omitzero"``: SettingsAudioConferenceInfo: Third party audio conference info.
- `SettingsAuthenticationDomains` (`string`) — tag ``json:"settings__authentication__domains,omitzero"``: SettingsAuthenticationDomains: The meeting's authenticated domains.
- `SettingsMeetingAuthentication` (`*bool`) — tag ``json:"settings__meeting__authentication,omitzero"``: SettingsMeetingAuthentication: If true, only [authenticated](https://support.zoom.us/hc/en-us/articles/360037117472-Authentication-Profiles-for-Meetings-and-Webinars)...
- `SettingsAllowMultipleDevices` (`*bool`) — tag ``json:"settings__allow__multiple__devices,omitzero"``: SettingsAllowMultipleDevices: Whether to allow attendees to join a meeting from multiple devices.
- `SettingsHostSaveVideoOrder` (`*bool`) — tag ``json:"settings__host__save__video__order,omitzero"``: SettingsHostSaveVideoOrder: Whether the **Allow host to save video order** feature is enabled.
- `SettingsAuthenticationException` (`[]json.RawMessage`) — tag ``json:"settings__authentication__exception,omitzero"``: SettingsAuthenticationException: A list of participants that can bypass meeting authentication.
- `SettingsPushChangeToCalendar` (`*bool`) — tag ``json:"settings__push__change__to__calendar,omitzero"``: SettingsPushChangeToCalendar: Whether to push meeting changes to the calendar.
- `SettingsGlobalDialInCountries` (`[]string`) — tag ``json:"settings__global__dial__in__countries,omitzero"``: SettingsGlobalDialInCountries: A list of available global dial-in countries.
- `SettingsAutoStartMeetingSummary` (`*bool`) — tag ``json:"settings__auto__start__meeting__summary,omitzero"``: SettingsAutoStartMeetingSummary: Whether to automatically start a meeting summary.
- `SettingsParticipantFocusedMeeting` (`*bool`) — tag ``json:"settings__participant__focused__meeting,omitzero"``: SettingsParticipantFocusedMeeting: Whether to set the meeting as a participant focused meeting.
- `SettingsAlternativeHostUpdatePolls` (`*bool`) — tag ``json:"settings__alternative__host__update__polls,omitzero"``: SettingsAlternativeHostUpdatePolls: Whether the **Allow alternative hosts to add or edit polls** feature is enabled.
- `SettingsLanguageInterpretationEnable` (`*bool`) — tag ``json:"settings__language__interpretation__enable,omitzero"``: SettingsLanguageInterpretationEnable: Whether to enable [language...
- `SettingsRegistrantsConfirmationEmail` (`*bool`) — tag ``json:"settings__registrants__confirmation__email,omitzero"``: SettingsRegistrantsConfirmationEmail: Whether to send registrants an email confirmation.
- `SettingsRegistrantsEmailNotification` (`*bool`) — tag ``json:"settings__registrants__email__notification,omitzero"``: SettingsRegistrantsEmailNotification: Whether to send registrants email notifications about their registration approval, cancellation, or rejection.
- `SettingsAdditionalDataCenterRegions` (`[]string`) — tag ``json:"settings__additional__data__center__regions,omitzero"``: SettingsAdditionalDataCenterRegions: Add additional meeting [data center...
- `SettingsContinuousMeetingChatEnable` (`*bool`) — tag ``json:"settings__continuous__meeting__chat__enable,omitzero"``: SettingsContinuousMeetingChatEnable: Whether to enable the **Enable continuous meeting chat** setting.
- `SettingsApprovedDeniedRegionsDeniedList` (`[]string`) — tag ``json:"settings__approved_denied_regions__denied__list,omitzero"``: SettingsApprovedDeniedRegionsDeniedList: The list of blocked countries or regions.
- `SettingsAutoStartAiCompanionQuestions` (`*bool`) — tag ``json:"settings__auto__start__ai__companion__questions,omitzero"``: SettingsAutoStartAiCompanionQuestions: Whether to automatically start AI Companion questions.
- `SettingsLanguageInterpretationInterpreters` (`[]json.RawMessage`) — tag ``json:"settings__language__interpretation__interpreters,omitzero"``: SettingsLanguageInterpretationInterpreters: Information about the meeting's language interpreters.
- `SettingsSignLanguageInterpretationEnable` (`*bool`) — tag ``json:"settings__sign__language__interpretation__enable,omitzero"``: SettingsSignLanguageInterpretationEnable: Whether to enable [sign language...
- `SettingsAlternativeHostsEmailNotification` (`*bool`) — tag ``json:"settings__alternative__hosts__email__notification,omitzero"``: SettingsAlternativeHostsEmailNotification: Whether to send email notifications to alternative hosts.
- `SettingsApprovedDeniedRegionsApprovedList` (`[]string`) — tag ``json:"settings__approved_denied_regions__approved__list,omitzero"``: SettingsApprovedDeniedRegionsApprovedList: The list of approved countries or regions.
- `SettingsMeetingChatAutoAddExternalUsers` (`*bool`) — tag ``json:"settings__meeting__chat__auto__add__external__users,omitzero"``: SettingsMeetingChatAutoAddExternalUsers: Whether to enable the **Automatically add invited external users** setting.
- `SettingsSignLanguageInterpretationInterpreters` (`[]json.RawMessage`) — tag ``json:"settings__sign__language__interpretation__interpreters,omitzero"``: SettingsSignLanguageInterpretationInterpreters: Information about the meeting's sign language interpreters.
- `SettingsApprovedOrDeniedCountriesOrRegionsEnable` (`*bool`) — tag ``json:"settings__approved__or__denied__countries__or__regions__enable,omitzero"``: SettingsApprovedOrDeniedCountriesOrRegionsEnable: Whether to enable the [**Approve or block entry for users from specific...
- `SettingsApprovedOrDeniedCountriesOrRegionsMethod` (`string`) — tag ``json:"settings__approved__or__denied__countries__or__regions__method,omitzero"``: SettingsApprovedOrDeniedCountriesOrRegionsMethod: Whether to allow or block users from specific countries or regions.

#### `type CreateProjectParams` (struct)

```go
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
```

CreateProjectParams holds input parameters for [Client.CreateProject] (ZOOM_CREATE_PROJECT).

**Campos:**

- `OwnerEmail` (`string`) — tag ``json:"owner_email,omitzero"``: OwnerEmail: Email address of the project owner.
- `ProjectName` (`string`) — tag ``json:"project_name"``: ProjectName: The name of the whiteboard project.
- `Collaborators` (`[]json.RawMessage`) — tag ``json:"collaborators,omitzero"``: Collaborators: List of collaborators to add to the project.
- `InviteMessage` (`string`) — tag ``json:"invite_message,omitzero"``: InviteMessage: The invite message to send to collaborators.
- `WhiteboardIDs` (`[]string`) — tag ``json:"whiteboard_ids,omitzero"``: WhiteboardIDs: List of whiteboard IDs to add to the project.
- `SkipNotifications` (`*bool`) — tag ``json:"skip_notifications,omitzero"``: SkipNotifications: If set to true, collaborators will not receive notifications when added to the project.

#### `type CreateWhiteboardExportParams` (struct)

```go
type CreateWhiteboardExportParams struct {
	// WhiteboardIDs: The list of whiteboard IDs to export.
	WhiteboardIDs []string `json:"whiteboard_ids"`
}
```

CreateWhiteboardExportParams holds input parameters for [Client.CreateWhiteboardExport] (ZOOM_CREATE_WHITEBOARD_EXPORT).

**Campos:**

- `WhiteboardIDs` (`[]string`) — tag ``json:"whiteboard_ids"``: WhiteboardIDs: The list of whiteboard IDs to export.

#### `type CreateWhiteboardParams` (struct)

```go
type CreateWhiteboardParams struct {
	// Name: The whiteboard name.
	Name string `json:"name,omitzero"`
}
```

CreateWhiteboardParams holds input parameters for [Client.CreateWhiteboard] (ZOOM_CREATE_WHITEBOARD).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: The whiteboard name.

#### `type CreateZRACRMAccountsParams` (struct)

```go
type CreateZRACRMAccountsParams struct {
	// Data: Array of CRM account objects to create or update.
	Data []json.RawMessage `json:"data"`
}
```

CreateZRACRMAccountsParams holds input parameters for [Client.CreateZRACRMAccounts] (ZOOM_CREATE_ZRA_CRM_ACCOUNTS).

**Campos:**

- `Data` (`[]json.RawMessage`) — tag ``json:"data"``: Data: Array of CRM account objects to create or update.

#### `type CreateZRACRMContactsParams` (struct)

```go
type CreateZRACRMContactsParams struct {
	// Data: Array of CRM contact objects.
	Data []json.RawMessage `json:"data"`
}
```

CreateZRACRMContactsParams holds input parameters for [Client.CreateZRACRMContacts] (ZOOM_CREATE_ZRA_CRM_CONTACTS).

**Campos:**

- `Data` (`[]json.RawMessage`) — tag ``json:"data"``: Data: Array of CRM contact objects.

#### `type CreateZRACRMDealsParams` (struct)

```go
type CreateZRACRMDealsParams struct {
	// Data: List of CRM deal objects for bulk import or deletion.
	Data []json.RawMessage `json:"data"`
}
```

CreateZRACRMDealsParams holds input parameters for [Client.CreateZRACRMDeals] (ZOOM_CREATE_ZRA_CRM_DEALS).

**Campos:**

- `Data` (`[]json.RawMessage`) — tag ``json:"data"``: Data: List of CRM deal objects for bulk import or deletion.

#### `type CreateZRACRMLeadsParams` (struct)

```go
type CreateZRACRMLeadsParams struct {
	// Data: Array of CRM lead objects to bulk import.
	Data []json.RawMessage `json:"data"`
}
```

CreateZRACRMLeadsParams holds input parameters for [Client.CreateZRACRMLeads] (ZOOM_CREATE_ZRA_CRM_LEADS).

**Campos:**

- `Data` (`[]json.RawMessage`) — tag ``json:"data"``: Data: Array of CRM lead objects to bulk import.

#### `type CreateZRACRMSettingsParams` (struct)

```go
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
```

CreateZRACRMSettingsParams holds input parameters for [Client.CreateZRACRMSettings] (ZOOM_CREATE_ZRA_CRM_SETTINGS).

**Campos:**

- `CRMName` (`string`) — tag ``json:"crm_name,omitzero"``: CRMName: Display name for the CRM type.
- `CRMType` (`string`) — tag ``json:"crm_type"``: CRMType: CRM type identifier, 1-16 alphanumeric characters, must start with letter (e.g., 'oracle', 'salesforce').
- `DealStages` (`[]json.RawMessage`) — tag ``json:"deal_stages"``: DealStages: Array of deal stage definitions.
- `CurrencyType` (`string`) — tag ``json:"currency_type,omitzero"``: CurrencyType: Currency unit to use (e.g., 'USD', 'EUR', 'JPY').
- `URLPatternDeal` (`string`) — tag ``json:"url_pattern_deal,omitzero"``: URLPatternDeal: URL pattern template for opening deal objects in the CRM.
- `URLPatternLead` (`string`) — tag ``json:"url_pattern_lead,omitzero"``: URLPatternLead: URL pattern template for opening lead objects in the CRM.
- `URLPatternAccount` (`string`) — tag ``json:"url_pattern_account,omitzero"``: URLPatternAccount: URL pattern template for opening account objects in the CRM.
- `URLPatternContact` (`string`) — tag ``json:"url_pattern_contact,omitzero"``: URLPatternContact: URL pattern template for opening contact objects in the CRM.

#### `type CreateZRAConversationCommentParams` (struct)

```go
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
```

CreateZRAConversationCommentParams holds input parameters for [Client.CreateZRAConversationComment] (ZOOM_CREATE_ZRA_CONVERSATION_COMMENT).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The conversation identifier for the Zoom Revenue Accelerator conversation.
- `Comment` (`string`) — tag ``json:"comment"``: Comment: The text content of the comment to add to the conversation.
- `IsPrivate` (`*bool`) — tag ``json:"is_private,omitzero"``: IsPrivate: Whether the comment is private (visible only to specific users) or public (visible to all conversation participants).
- `MentionTeamIDs` (`[]string`) — tag ``json:"mention_team_ids,omitzero"``: MentionTeamIDs: Array of team IDs to mention in the comment.
- `MentionUserIDs` (`[]string`) — tag ``json:"mention_user_ids,omitzero"``: MentionUserIDs: Array of user IDs to mention in the comment.
- `ParentCommentID` (`string`) — tag ``json:"parent_comment_id,omitzero"``: ParentCommentID: Parent comment ID for nested replies.
- `TimeInRecording` (`string`) — tag ``json:"time_in_recording,omitzero"``: TimeInRecording: Timestamp in the recording where the comment should be anchored (format: HH:MM:SS).

#### `type CreateZRAConversationParams` (struct)

```go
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
```

CreateZRAConversationParams holds input parameters for [Client.CreateZRAConversation] (ZOOM_CREATE_ZRA_CONVERSATION).

**Campos:**

- `DealID` (`string`) — tag ``json:"deal_id,omitzero"``: DealID: Zoom deal ID to associate this conversation with a specific deal in your CRM.
- `FileID` (`string`) — tag ``json:"file_id,omitzero"``: FileID: IQ file's unique identifier for uploading a recording file that was already uploaded to Zoom IQ.
- `HostID` (`string`) — tag ``json:"host_id,omitzero"``: HostID: Host user ID or email address.
- `Timeline` (`[]json.RawMessage`) — tag ``json:"timeline,omitzero"``: Timeline: Speech timeline showing when each participant spoke during the recording.
- `Timezone` (`string`) — tag ``json:"timezone,omitzero"``: Timezone: Time zone for formatting timestamps in the conversation analytics (e.g., 'America/New_York', 'Europe/London').
- `DownloadURL` (`string`) — tag ``json:"download_url,omitzero"``: DownloadURL: Third-party download URL for the recording file.
- `Participants` (`[]json.RawMessage`) — tag ``json:"participants,omitzero"``: Participants: List of participants in the conversation.
- `MeetingEndTime` (`string`) — tag ``json:"meeting_end_time,omitzero"``: MeetingEndTime: End time of the meeting or call in ISO-8601 format.
- `PrimaryLanguage` (`string`) — tag ``json:"primary_language,omitzero"``: PrimaryLanguage: Supported primary languages for conversation analysis.
- `ConversationType` (`string`) — tag ``json:"conversation_type"``: ConversationType: Type of conversation to create.
- `ConversationTopic` (`string`) — tag ``json:"conversation_topic,omitzero"``: ConversationTopic: Topic or title of the meeting or phone call.
- `MeetingStartTime` (`string`) — tag ``json:"meeting_start_time"``: MeetingStartTime: Start time of the meeting or call in ISO-8601 format (e.g., '2026-02-17T10:00:00Z').

#### `type CreateZRAUserConversationParams` (struct)

```go
type CreateZRAUserConversationParams struct {
	// ID: The user ID or 'me' to create a conversation for.
	ID string `json:"id"`
	// Topic: The conversation title/topic.
	Topic string `json:"topic"`
	// StartTime: Meeting start timestamp in ISO 8601 format (e.g., '2026-02-17T10:00:00Z').
	StartTime string `json:"start_time"`
}
```

CreateZRAUserConversationParams holds input parameters for [Client.CreateZRAUserConversation] (ZOOM_CREATE_ZRA_USER_CONVERSATION).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The user ID or 'me' to create a conversation for.
- `Topic` (`string`) — tag ``json:"topic"``: Topic: The conversation title/topic.
- `StartTime` (`string`) — tag ``json:"start_time"``: StartTime: Meeting start timestamp in ISO 8601 format (e.g., '2026-02-17T10:00:00Z').

#### `type DeleteIQConversationCommentParams` (struct)

```go
type DeleteIQConversationCommentParams struct {
	// CommentID: The comment's unique identifier within that conversation.
	CommentID string `json:"commentId"`
	// ConversationID: The conversation's unique identifier.
	ConversationID string `json:"conversationId"`
}
```

DeleteIQConversationCommentParams holds input parameters for [Client.DeleteIQConversationComment] (ZOOM_DELETE_IQ_CONVERSATION_COMMENT).

**Campos:**

- `CommentID` (`string`) — tag ``json:"commentId"``: CommentID: The comment's unique identifier within that conversation.
- `ConversationID` (`string`) — tag ``json:"conversationId"``: ConversationID: The conversation's unique identifier.

#### `type DeleteIQConversationParams` (struct)

```go
type DeleteIQConversationParams struct {
	// ID: The conversation ID to delete.
	ID string `json:"id"`
}
```

DeleteIQConversationParams holds input parameters for [Client.DeleteIQConversation] (ZOOM_DELETE_IQ_CONVERSATION).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The conversation ID to delete.

#### `type DeleteIQDealActivitiesParams` (struct)

```go
type DeleteIQDealActivitiesParams struct {
	// ID: The unique identifier of the deal whose activities should be deleted.
	ID string `json:"id"`
	// ActivityIDs: Comma-separated list of activity IDs to delete.
	ActivityIDs string `json:"activity_ids,omitzero"`
}
```

DeleteIQDealActivitiesParams holds input parameters for [Client.DeleteIQDealActivities] (ZOOM_DELETE_IQ_DEAL_ACTIVITIES).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The unique identifier of the deal whose activities should be deleted.
- `ActivityIDs` (`string`) — tag ``json:"activity_ids,omitzero"``: ActivityIDs: Comma-separated list of activity IDs to delete.

#### `type DeleteMeetingParams` (struct)

```go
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
```

DeleteMeetingParams holds input parameters for [Client.DeleteMeeting] (ZOOM_DELETE_A_MEETING).

**Campos:**

- `MeetingID` (`string`) — tag ``json:"meeting_id"``: MeetingID: The meeting ID or meeting UUID to delete/cancel.
- `OccurrenceID` (`string`) — tag ``json:"occurrence_id,omitzero"``: OccurrenceID: The meeting occurrence ID to delete a specific occurrence of a recurring meeting.
- `ScheduleForReminder` (`*bool`) — tag ``json:"schedule_for_reminder,omitzero"``: ScheduleForReminder: Whether to send a notification to the host and alternative hosts about the meeting cancellation.
- `CancelMeetingReminder` (`*bool`) — tag ``json:"cancel_meeting_reminder,omitzero"``: CancelMeetingReminder: Whether to send a cancellation notification to meeting registrants.

#### `type DeleteMeetingRecordingsParams` (struct)

```go
type DeleteMeetingRecordingsParams struct {
	// Action: The delete action to perform: 'trash' (default) moves recordings to trash where they can be recovered; 'delete' permanently removes...
	Action string `json:"action,omitzero"`
	// MeetingID: The meeting ID or meeting UUID whose cloud recordings you want to delete.
	MeetingID string `json:"meetingId"`
}
```

DeleteMeetingRecordingsParams holds input parameters for [Client.DeleteMeetingRecordings] (ZOOM_DELETE_MEETING_RECORDINGS).

**Campos:**

- `Action` (`string`) — tag ``json:"action,omitzero"``: Action: The delete action to perform: 'trash' (default) moves recordings to trash where they can be recovered; 'delete' permanently removes...
- `MeetingID` (`string`) — tag ``json:"meetingId"``: MeetingID: The meeting ID or meeting UUID whose cloud recordings you want to delete.

#### `type DeleteProjectCollaboratorParams` (struct)

```go
type DeleteProjectCollaboratorParams struct {
	// ProjectID: The unique identifier of the whiteboard project.
	ProjectID string `json:"project_id"`
	// CollaboratorID: The unique identifier of the collaborator to remove from the project.
	CollaboratorID string `json:"collaborator_id"`
}
```

DeleteProjectCollaboratorParams holds input parameters for [Client.DeleteProjectCollaborator] (ZOOM_DELETE_PROJECT_COLLABORATOR).

**Campos:**

- `ProjectID` (`string`) — tag ``json:"project_id"``: ProjectID: The unique identifier of the whiteboard project.
- `CollaboratorID` (`string`) — tag ``json:"collaborator_id"``: CollaboratorID: The unique identifier of the collaborator to remove from the project.

#### `type DeleteProjectParams` (struct)

```go
type DeleteProjectParams struct {
	// ProjectID: The project ID of the whiteboard project to delete.
	ProjectID string `json:"projectId"`
}
```

DeleteProjectParams holds input parameters for [Client.DeleteProject] (ZOOM_DELETE_PROJECT).

**Campos:**

- `ProjectID` (`string`) — tag ``json:"projectId"``: ProjectID: The project ID of the whiteboard project to delete.

#### `type DeleteRecordingFileParams` (struct)

```go
type DeleteRecordingFileParams struct {
	// Action: The delete action to perform: 'trash' (default) moves the recording file to trash where it can be recovered; 'delete' permanently...
	Action string `json:"action,omitzero"`
	// MeetingID: The meeting ID or meeting UUID that contains the recording file you want to delete.
	MeetingID string `json:"meetingId"`
	// RecordingID: The unique identifier of the specific recording file to delete.
	RecordingID string `json:"recordingId"`
}
```

DeleteRecordingFileParams holds input parameters for [Client.DeleteRecordingFile] (ZOOM_DELETE_RECORDING_FILE).

**Campos:**

- `Action` (`string`) — tag ``json:"action,omitzero"``: Action: The delete action to perform: 'trash' (default) moves the recording file to trash where it can be recovered; 'delete' permanently...
- `MeetingID` (`string`) — tag ``json:"meetingId"``: MeetingID: The meeting ID or meeting UUID that contains the recording file you want to delete.
- `RecordingID` (`string`) — tag ``json:"recordingId"``: RecordingID: The unique identifier of the specific recording file to delete.

#### `type DeleteRecordingsRequest` (struct)

```go
type DeleteRecordingsRequest struct {
	// MeetingID is the numeric meeting/webinar ID or instance UUID (required).
	// UUIDs starting with "/" or containing "//" are double-URL-encoded automatically.
	MeetingID string
	// RecordingID optionally targets a single recording file via
	// [Client.DeleteRecordingFile]. When empty, all recordings for the meeting
	// are targeted via [Client.DeleteMeetingRecordings].
	RecordingID string
	// Permanent requests permanent deletion ("delete") instead of moving to
	// trash ("trash", the default). Requires ConfirmPermanentDelete to be true.
	Permanent bool
	// ConfirmPermanentDelete must be true when Permanent is true.
	ConfirmPermanentDelete bool
}
```

DeleteRecordingsRequest holds parameters for [Client.DeleteRecordings].

**Campos:**

- `MeetingID` (`string`): MeetingID is the numeric meeting/webinar ID or instance UUID (required).
- `RecordingID` (`string`): RecordingID optionally targets a single recording file via
- `Permanent` (`bool`): Permanent requests permanent deletion ("delete") instead of moving to
- `ConfirmPermanentDelete` (`bool`): ConfirmPermanentDelete must be true when Permanent is true.

#### `type DeleteRecordingsResult` (struct)

```go
type DeleteRecordingsResult struct {
	// MeetingID is the normalized meeting identifier sent to Zoom.
	MeetingID string
	// RecordingID is the targeted recording file ID, if any.
	RecordingID string
	// Action is the delete action sent ("trash" or "delete").
	Action string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the raw JSON response returned by Zoom.
	Raw json.RawMessage
}
```

DeleteRecordingsResult holds the outcome of [Client.DeleteRecordings].

**Campos:**

- `MeetingID` (`string`): MeetingID is the normalized meeting identifier sent to Zoom.
- `RecordingID` (`string`): RecordingID is the targeted recording file ID, if any.
- `Action` (`string`): Action is the delete action sent ("trash" or "delete").
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw holds the raw JSON response returned by Zoom.

#### `type DeleteWhiteboardCollaboratorParams` (struct)

```go
type DeleteWhiteboardCollaboratorParams struct {
	// WhiteboardID: The unique identifier of the whiteboard from which to remove the collaborator.
	WhiteboardID string `json:"whiteboardId"`
	// CollaboratorID: The unique identifier of the collaborator to remove from the whiteboard.
	CollaboratorID string `json:"collaboratorId"`
}
```

DeleteWhiteboardCollaboratorParams holds input parameters for [Client.DeleteWhiteboardCollaborator] (ZOOM_DELETE_WHITEBOARD_COLLABORATOR).

**Campos:**

- `WhiteboardID` (`string`) — tag ``json:"whiteboardId"``: WhiteboardID: The unique identifier of the whiteboard from which to remove the collaborator.
- `CollaboratorID` (`string`) — tag ``json:"collaboratorId"``: CollaboratorID: The unique identifier of the collaborator to remove from the whiteboard.

#### `type DeleteWhiteboardParams` (struct)

```go
type DeleteWhiteboardParams struct {
	// WhiteboardID: The ID of the whiteboard to delete.
	WhiteboardID string `json:"whiteboardId"`
}
```

DeleteWhiteboardParams holds input parameters for [Client.DeleteWhiteboard] (ZOOM_DELETE_WHITEBOARD).

**Campos:**

- `WhiteboardID` (`string`) — tag ``json:"whiteboardId"``: WhiteboardID: The ID of the whiteboard to delete.

#### `type DeleteZRACRMSettingsParams` (struct)

```go
type DeleteZRACRMSettingsParams struct {
}
```

DeleteZRACRMSettingsParams holds input parameters for [Client.DeleteZRACRMSettings] (ZOOM_DELETE_ZRA_CRM_SETTINGS).

#### `type DeleteZRAConversationCommentParams` (struct)

```go
type DeleteZRAConversationCommentParams struct {
	// CommentID: The ID of the comment to delete from the conversation.
	CommentID string `json:"comment_id"`
	// ConversationID: The ID of the Zoom Revenue Accelerator conversation containing the comment to delete.
	ConversationID string `json:"conversation_id"`
}
```

DeleteZRAConversationCommentParams holds input parameters for [Client.DeleteZRAConversationComment] (ZOOM_DELETE_ZRA_CONVERSATION_COMMENT).

**Campos:**

- `CommentID` (`string`) — tag ``json:"comment_id"``: CommentID: The ID of the comment to delete from the conversation.
- `ConversationID` (`string`) — tag ``json:"conversation_id"``: ConversationID: The ID of the Zoom Revenue Accelerator conversation containing the comment to delete.

#### `type DeleteZRAConversationParams` (struct)

```go
type DeleteZRAConversationParams struct {
	// ID: The ZRA (Zoom Revenue Accelerator) conversation ID to delete.
	ID string `json:"id"`
}
```

DeleteZRAConversationParams holds input parameters for [Client.DeleteZRAConversation] (ZOOM_DELETE_ZRA_CONVERSATION).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The ZRA (Zoom Revenue Accelerator) conversation ID to delete.

#### `type DeleteZRADealActivitiesParams` (struct)

```go
type DeleteZRADealActivitiesParams struct {
	// ID: The deal ID for which to delete activities.
	ID string `json:"id"`
	// ActivityIDs: Comma-separated list of activity IDs to delete from the deal.
	ActivityIDs string `json:"activity_ids"`
}
```

DeleteZRADealActivitiesParams holds input parameters for [Client.DeleteZRADealActivities] (ZOOM_DELETE_ZRA_DEAL_ACTIVITIES).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The deal ID for which to delete activities.
- `ActivityIDs` (`string`) — tag ``json:"activity_ids"``: ActivityIDs: Comma-separated list of activity IDs to delete from the deal.

#### `type DownloadImportedWhiteboardFileParams` (struct)

```go
type DownloadImportedWhiteboardFileParams struct {
	// FileID: The unique identifier of the file to download.
	FileID string `json:"fileId"`
	// WhiteboardID: The unique identifier of the whiteboard from which to download the file.
	WhiteboardID string `json:"whiteboardId"`
}
```

DownloadImportedWhiteboardFileParams holds input parameters for [Client.DownloadImportedWhiteboardFile] (ZOOM_DOWNLOAD_IMPORTED_WHITEBOARD_FILE).

**Campos:**

- `FileID` (`string`) — tag ``json:"fileId"``: FileID: The unique identifier of the file to download.
- `WhiteboardID` (`string`) — tag ``json:"whiteboardId"``: WhiteboardID: The unique identifier of the whiteboard from which to download the file.

#### `type DownloadRecordingFileParams` (struct)

```go
type DownloadRecordingFileParams struct {
	// FileName: Name to use for the returned downloadable file.
	FileName string `json:"file_name,omitzero"`
	// DownloadURL: HTTPS Zoom download_url returned by a recording or transcript metadata action.
	DownloadURL string `json:"download_url"`
}
```

DownloadRecordingFileParams holds input parameters for [Client.DownloadRecordingFile] (ZOOM_DOWNLOAD_RECORDING_FILE).

**Campos:**

- `FileName` (`string`) — tag ``json:"file_name,omitzero"``: FileName: Name to use for the returned downloadable file.
- `DownloadURL` (`string`) — tag ``json:"download_url"``: DownloadURL: HTTPS Zoom download_url returned by a recording or transcript metadata action.

#### `type DownloadWhiteboardExportParams` (struct)

```go
type DownloadWhiteboardExportParams struct {
	// TaskID: The unique identifier of the whiteboard export task.
	TaskID string `json:"taskId"`
}
```

DownloadWhiteboardExportParams holds input parameters for [Client.DownloadWhiteboardExport] (ZOOM_DOWNLOAD_WHITEBOARD_EXPORT).

**Campos:**

- `TaskID` (`string`) — tag ``json:"taskId"``: TaskID: The unique identifier of the whiteboard export task.

#### `type DownloadWhiteboardSessionActivityParams` (struct)

```go
type DownloadWhiteboardSessionActivityParams struct {
	// Path: The file path to the activity archive file.
	Path string `json:"path"`
}
```

DownloadWhiteboardSessionActivityParams holds input parameters for [Client.DownloadWhiteboardSessionActivity] (ZOOM_DOWNLOAD_WHITEBOARD_SESSION_ACTIVITY).

**Campos:**

- `Path` (`string`) — tag ``json:"path"``: Path: The file path to the activity archive file.

#### `type GetDailyUsageReportParams` (struct)

```go
type GetDailyUsageReportParams struct {
	// Year: Year for this report.
	Year *int64 `json:"year,omitzero"`
	// Month: Month for this report (1-12).
	Month *int64 `json:"month,omitzero"`
	// GroupID: The group ID to filter results.
	GroupID string `json:"group_id,omitzero"`
}
```

GetDailyUsageReportParams holds input parameters for [Client.GetDailyUsageReport] (ZOOM_GET_DAILY_USAGE_REPORT).

**Campos:**

- `Year` (`*int64`) — tag ``json:"year,omitzero"``: Year: Year for this report.
- `Month` (`*int64`) — tag ``json:"month,omitzero"``: Month: Month for this report (1-12).
- `GroupID` (`string`) — tag ``json:"group_id,omitzero"``: GroupID: The group ID to filter results.

#### `type GetIQConversationCommentsParams` (struct)

```go
type GetIQConversationCommentsParams struct {
	// PageSize: Number of records per API call.
	PageSize *int64 `json:"page_size,omitzero"`
	// ConversationID: The conversation's ID.
	ConversationID string `json:"conversation_id"`
	// NextPageToken: For pagination through large result sets with 15-minute expiration.
	NextPageToken string `json:"next_page_token,omitzero"`
}
```

GetIQConversationCommentsParams holds input parameters for [Client.GetIQConversationComments] (ZOOM_GET_IQ_CONVERSATION_COMMENTS).

**Campos:**

- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Number of records per API call.
- `ConversationID` (`string`) — tag ``json:"conversation_id"``: ConversationID: The conversation's ID.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: For pagination through large result sets with 15-minute expiration.

#### `type GetIQConversationContentAnalysisParams` (struct)

```go
type GetIQConversationContentAnalysisParams struct {
	// ID: The conversation ID to analyze.
	ID string `json:"id"`
}
```

GetIQConversationContentAnalysisParams holds input parameters for [Client.GetIQConversationContentAnalysis] (ZOOM_GET_IQ_CONVERSATION_CONTENT_ANALYSIS).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The conversation ID to analyze.

#### `type GetIQConversationInteractionsParams` (struct)

```go
type GetIQConversationInteractionsParams struct {
	// ID: The unique identifier of the conversation for which to retrieve interactions.
	ID string `json:"id"`
	// PageSize: The number of records to return per page.
	PageSize *int64 `json:"page_size,omitzero"`
	// NextPageToken: Token to retrieve the next page of results.
	NextPageToken string `json:"next_page_token,omitzero"`
}
```

GetIQConversationInteractionsParams holds input parameters for [Client.GetIQConversationInteractions] (ZOOM_GET_IQ_CONVERSATION_INTERACTIONS).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The unique identifier of the conversation for which to retrieve interactions.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The number of records to return per page.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: Token to retrieve the next page of results.

#### `type GetIQConversationScorecardsParams` (struct)

```go
type GetIQConversationScorecardsParams struct {
	// ID: The conversation ID to retrieve scorecards for.
	ID string `json:"id"`
}
```

GetIQConversationScorecardsParams holds input parameters for [Client.GetIQConversationScorecards] (ZOOM_GET_IQ_CONVERSATION_SCORECARDS).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The conversation ID to retrieve scorecards for.

#### `type GetIQDealActivitiesParams` (struct)

```go
type GetIQDealActivitiesParams struct {
	// ID: The unique identifier of the deal whose activities to retrieve.
	ID string `json:"id"`
	// PageSize: Number of records to return per page.
	PageSize *int64 `json:"page_size,omitzero"`
	// NextPageToken: Token for pagination to fetch the next page of results.
	NextPageToken string `json:"next_page_token,omitzero"`
}
```

GetIQDealActivitiesParams holds input parameters for [Client.GetIQDealActivities] (ZOOM_GET_IQ_DEAL_ACTIVITIES).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The unique identifier of the deal whose activities to retrieve.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Number of records to return per page.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: Token for pagination to fetch the next page of results.

#### `type GetIQDealParams` (struct)

```go
type GetIQDealParams struct {
	// ID: The unique identifier of the deal to retrieve.
	ID string `json:"id"`
}
```

GetIQDealParams holds input parameters for [Client.GetIQDeal] (ZOOM_GET_IQ_DEAL).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The unique identifier of the deal to retrieve.

#### `type GetIQUserConversationPlaylistsParams` (struct)

```go
type GetIQUserConversationPlaylistsParams struct {
	// ID: The user ID for which to retrieve conversation playlists.
	ID string `json:"id"`
	// PageSize: Number of records to return per page.
	PageSize *int64 `json:"page_size,omitzero"`
	// NextPageToken: Token for fetching the next page of results.
	NextPageToken string `json:"next_page_token,omitzero"`
}
```

GetIQUserConversationPlaylistsParams holds input parameters for [Client.GetIQUserConversationPlaylists] (ZOOM_GET_IQ_USER_CONVERSATIONS_PLAYLISTS).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The user ID for which to retrieve conversation playlists.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Number of records to return per page.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: Token for fetching the next page of results.

#### `type GetMarketplaceUserAppsParams` (struct)

```go
type GetMarketplaceUserAppsParams struct {
	// ID: The user ID. Can be retrieved using GET /users/me or GET /users endpoints.
	ID string `json:"id"`
	// PageSize: Number of records returned per page.
	PageSize *int64 `json:"page_size,omitzero"`
	// NextPageToken: Token for retrieving the next page of results.
	NextPageToken string `json:"next_page_token,omitzero"`
}
```

GetMarketplaceUserAppsParams holds input parameters for [Client.GetMarketplaceUserApps] (ZOOM_GET_MARKETPLACE_USER_APPS).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The user ID. Can be retrieved using GET /users/me or GET /users endpoints.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Number of records returned per page.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: Token for retrieving the next page of results.

#### `type GetMarketplaceUserEntitlementsParams` (struct)

```go
type GetMarketplaceUserEntitlementsParams struct {
	// ID: The user ID or email address of the user.
	ID string `json:"id"`
}
```

GetMarketplaceUserEntitlementsParams holds input parameters for [Client.GetMarketplaceUserEntitlements] (ZOOM_GET_MARKETPLACE_USER_ENTITLEMENTS).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The user ID or email address of the user.

#### `type GetMeetingParams` (struct)

```go
type GetMeetingParams struct {
	// MeetingID: The meeting's ID.
	MeetingID string `json:"meeting_id"`
	// OccurrenceID: Meeting occurrence ID.
	OccurrenceID string `json:"occurrence_id,omitzero"`
	// ShowPreviousOccurrences: Set this field's value to `true` to view meeting details of all previous occurrences of a [recurring...
	ShowPreviousOccurrences *bool `json:"show_previous_occurrences,omitzero"`
}
```

GetMeetingParams holds input parameters for [Client.GetMeeting] (ZOOM_GET_A_MEETING).

**Campos:**

- `MeetingID` (`string`) — tag ``json:"meeting_id"``: MeetingID: The meeting's ID.
- `OccurrenceID` (`string`) — tag ``json:"occurrence_id,omitzero"``: OccurrenceID: Meeting occurrence ID.
- `ShowPreviousOccurrences` (`*bool`) — tag ``json:"show_previous_occurrences,omitzero"``: ShowPreviousOccurrences: Set this field's value to `true` to view meeting details of all previous occurrences of a [recurring...

#### `type GetMeetingRecordingsParams` (struct)

```go
type GetMeetingRecordingsParams struct {
	// Ttl: The `download_access_token` Time to Live (TTL) value.
	Ttl *int64 `json:"ttl,omitzero"`
	// MeetingID: To get a meeting's cloud recordings, provide the meeting ID or UUID.
	MeetingID string `json:"meeting_id"`
	// IncludeFields: Set to 'download_access_token' to include a JWT token for downloading the meeting's recordings.
	IncludeFields string `json:"include_fields,omitzero"`
}
```

GetMeetingRecordingsParams holds input parameters for [Client.GetMeetingRecordings] (ZOOM_GET_MEETING_RECORDINGS).

**Campos:**

- `Ttl` (`*int64`) — tag ``json:"ttl,omitzero"``: Ttl: The `download_access_token` Time to Live (TTL) value.
- `MeetingID` (`string`) — tag ``json:"meeting_id"``: MeetingID: To get a meeting's cloud recordings, provide the meeting ID or UUID.
- `IncludeFields` (`string`) — tag ``json:"include_fields,omitzero"``: IncludeFields: Set to 'download_access_token' to include a JWT token for downloading the meeting's recordings.

#### `type GetMeetingSummaryParams` (struct)

```go
type GetMeetingSummaryParams struct {
	// MeetingID: The meeting’s past instance UUID (e.g.
	MeetingID string `json:"meetingId"`
}
```

GetMeetingSummaryParams holds input parameters for [Client.GetMeetingSummary] (ZOOM_GET_A_MEETING_SUMMARY).

**Campos:**

- `MeetingID` (`string`) — tag ``json:"meetingId"``: MeetingID: The meeting’s past instance UUID (e.g.

#### `type GetMeetingTranscriptParams` (struct)

```go
type GetMeetingTranscriptParams struct {
	// FileName: Plain filename to use for the returned VTT transcript.
	FileName string `json:"file_name,omitzero"`
	// MeetingID: Meeting ID or UUID.
	MeetingID string `json:"meeting_id"`
}
```

GetMeetingTranscriptParams holds input parameters for [Client.GetMeetingTranscript] (ZOOM_GET_MEETING_TRANSCRIPT).

**Campos:**

- `FileName` (`string`) — tag ``json:"file_name,omitzero"``: FileName: Plain filename to use for the returned VTT transcript.
- `MeetingID` (`string`) — tag ``json:"meeting_id"``: MeetingID: Meeting ID or UUID.

#### `type GetPastMeetingParticipantsParams` (struct)

```go
type GetPastMeetingParticipantsParams struct {
	// PageSize: The number of records returned within a single API call.
	PageSize *int64 `json:"page_size,omitzero"`
	// MeetingID: The meeting's numeric ID or instance UUID.
	MeetingID string `json:"meeting_id"`
	// NextPageToken: Use the next page token to paginate through large result sets.
	NextPageToken string `json:"next_page_token,omitzero"`
}
```

GetPastMeetingParticipantsParams holds input parameters for [Client.GetPastMeetingParticipants] (ZOOM_GET_PAST_MEETING_PARTICIPANTS).

**Campos:**

- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The number of records returned within a single API call.
- `MeetingID` (`string`) — tag ``json:"meeting_id"``: MeetingID: The meeting's numeric ID or instance UUID.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: Use the next page token to paginate through large result sets.

#### `type GetProjectParams` (struct)

```go
type GetProjectParams struct {
	// ProjectID: The unique identifier of the whiteboard project to retrieve.
	ProjectID string `json:"project_id"`
}
```

GetProjectParams holds input parameters for [Client.GetProject] (ZOOM_GET_PROJECT).

**Campos:**

- `ProjectID` (`string`) — tag ``json:"project_id"``: ProjectID: The unique identifier of the whiteboard project to retrieve.

#### `type GetUserParams` (struct)

```go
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
```

GetUserParams holds input parameters for [Client.GetUser] (ZOOM_GET_USER).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The user ID or email address of the user.
- `LoginType` (`*int64`) — tag ``json:"login_type,omitzero"``: LoginType: The user's login method: `0` - Facebook OAuth, `1` - Google OAuth, `24` - Apple OAuth, `27` - Microsoft OAuth, `97` - Mobile device,...
- `EncryptedEmail` (`*bool`) — tag ``json:"encrypted_email,omitzero"``: EncryptedEmail: Whether the email address in the response should be encrypted.
- `SearchByUniqueID` (`*bool`) — tag ``json:"search_by_unique_id,omitzero"``: SearchByUniqueID: Whether to search for the user by their unique ID (UID).

#### `type GetUserSettingsParams` (struct)

```go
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
```

GetUserSettingsParams holds input parameters for [Client.GetUserSettings] (ZOOM_LIST_USERS_SETTINGS).

**Campos:**

- `Option` (`string`) — tag ``json:"option,omitzero"``: Option: Options for filtering the response fields.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The user ID or email address of the user.
- `LoginType` (`*int64`) — tag ``json:"login_type,omitzero"``: LoginType: The user's login method.
- `CustomQueryFields` (`string`) — tag ``json:"custom_query_fields,omitzero"``: CustomQueryFields: Comma-separated list of custom field names to include in the response.

#### `type GetWebinarParams` (struct)

```go
type GetWebinarParams struct {
	// WebinarID: The webinar's ID or universally unique ID (UUID).
	WebinarID string `json:"webinar_id"`
	// OccurrenceID: Unique identifier for an occurrence of a recurring webinar.
	OccurrenceID string `json:"occurrence_id,omitzero"`
	// ShowPreviousOccurrences: Set the value of this field to `true` if you would like to view Webinar details of all previous occurrences of a recurring Webinar.
	ShowPreviousOccurrences *bool `json:"show_previous_occurrences,omitzero"`
}
```

GetWebinarParams holds input parameters for [Client.GetWebinar] (ZOOM_GET_A_WEBINAR).

**Campos:**

- `WebinarID` (`string`) — tag ``json:"webinar_id"``: WebinarID: The webinar's ID or universally unique ID (UUID).
- `OccurrenceID` (`string`) — tag ``json:"occurrence_id,omitzero"``: OccurrenceID: Unique identifier for an occurrence of a recurring webinar.
- `ShowPreviousOccurrences` (`*bool`) — tag ``json:"show_previous_occurrences,omitzero"``: ShowPreviousOccurrences: Set the value of this field to `true` if you would like to view Webinar details of all previous occurrences of a recurring Webinar.

#### `type GetWhiteboardExportStatusParams` (struct)

```go
type GetWhiteboardExportStatusParams struct {
	// TaskID: The unique identifier of the whiteboard export task.
	TaskID string `json:"task_id"`
}
```

GetWhiteboardExportStatusParams holds input parameters for [Client.GetWhiteboardExportStatus] (ZOOM_GET_WHITEBOARD_EXPORT_STATUS).

**Campos:**

- `TaskID` (`string`) — tag ``json:"task_id"``: TaskID: The unique identifier of the whiteboard export task.

#### `type GetWhiteboardParams` (struct)

```go
type GetWhiteboardParams struct {
	// WhiteboardID: The unique identifier of the whiteboard.
	WhiteboardID string `json:"whiteboardId"`
}
```

GetWhiteboardParams holds input parameters for [Client.GetWhiteboard] (ZOOM_GET_WHITEBOARD).

**Campos:**

- `WhiteboardID` (`string`) — tag ``json:"whiteboardId"``: WhiteboardID: The unique identifier of the whiteboard.

#### `type GetWhiteboardSessionParams` (struct)

```go
type GetWhiteboardSessionParams struct {
	// PageSize: The number of records returned within a single API call.
	PageSize *int64 `json:"page_size,omitzero"`
	// SessionID: The session unique ID.
	SessionID string `json:"session_id"`
	// NextPageToken: The next page token is used to paginate through a large set of results.
	NextPageToken string `json:"next_page_token,omitzero"`
}
```

GetWhiteboardSessionParams holds input parameters for [Client.GetWhiteboardSession] (ZOOM_GET_WHITEBOARD_SESSION).

**Campos:**

- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The number of records returned within a single API call.
- `SessionID` (`string`) — tag ``json:"session_id"``: SessionID: The session unique ID.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: The next page token is used to paginate through a large set of results.

#### `type GetZRAConversationCommentsParams` (struct)

```go
type GetZRAConversationCommentsParams struct {
	// ID: The conversation identifier for which to retrieve comments.
	ID string `json:"id"`
	// PageSize: Number of records to return per API call.
	PageSize *int64 `json:"page_size,omitzero"`
	// NextPageToken: Token for pagination to retrieve the next page of results.
	NextPageToken string `json:"next_page_token,omitzero"`
}
```

GetZRAConversationCommentsParams holds input parameters for [Client.GetZRAConversationComments] (ZOOM_GET_ZRA_CONVERSATION_COMMENTS).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The conversation identifier for which to retrieve comments.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Number of records to return per API call.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: Token for pagination to retrieve the next page of results.

#### `type GetZRAConversationInteractionsParams` (struct)

```go
type GetZRAConversationInteractionsParams struct {
	// ID: The conversation ID for which to retrieve interactions.
	ID string `json:"id"`
	// PageSize: Number of records to return per page.
	PageSize *int64 `json:"page_size,omitzero"`
	// NextPageToken: Token for fetching the next page of results.
	NextPageToken string `json:"next_page_token,omitzero"`
}
```

GetZRAConversationInteractionsParams holds input parameters for [Client.GetZRAConversationInteractions] (ZOOM_GET_ZRA_CONVERSATION_INTERACTIONS).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The conversation ID for which to retrieve interactions.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Number of records to return per page.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: Token for fetching the next page of results.

#### `type GetZRAConversationScorecardsParams` (struct)

```go
type GetZRAConversationScorecardsParams struct {
	// ID: Conversation ID for which to retrieve scorecards.
	ID string `json:"id"`
}
```

GetZRAConversationScorecardsParams holds input parameters for [Client.GetZRAConversationScorecards] (ZOOM_GET_ZRA_CONVERSATION_SCORECARDS).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: Conversation ID for which to retrieve scorecards.

#### `type GetZRADealActivitiesParams` (struct)

```go
type GetZRADealActivitiesParams struct {
	// ID: The unique identifier of the deal whose activities to retrieve.
	ID string `json:"id"`
	// PageSize: Number of records to return per page.
	PageSize *int64 `json:"page_size,omitzero"`
	// NextPageToken: Token for pagination to fetch the next page of results.
	NextPageToken string `json:"next_page_token,omitzero"`
}
```

GetZRADealActivitiesParams holds input parameters for [Client.GetZRADealActivities] (ZOOM_GET_ZRA_DEAL_ACTIVITIES).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The unique identifier of the deal whose activities to retrieve.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Number of records to return per page.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: Token for pagination to fetch the next page of results.

#### `type ImportWhiteboardParams` (struct)

```go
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
```

ImportWhiteboardParams holds input parameters for [Client.ImportWhiteboard] (ZOOM_IMPORT_WHITEBOARD).

**Campos:**

- `Type` (`int64`) — tag ``json:"type"``: Type: The original file format of the file being imported.
- `FileID` (`string`) — tag ``json:"file_id"``: FileID: The ID of the file to convert to a whiteboard.
- `ProjectID` (`string`) — tag ``json:"project_id,omitzero"``: ProjectID: The ID of the project to add the whiteboard to.
- `OwnerEmail` (`string`) — tag ``json:"owner_email,omitzero"``: OwnerEmail: The email address of the user who should be set as the whiteboard owner.
- `Collaborators` (`[]json.RawMessage`) — tag ``json:"collaborators,omitzero"``: Collaborators: List of users or team chat channels to add as collaborators on the whiteboard.
- `WhiteboardName` (`string`) — tag ``json:"whiteboard_name,omitzero"``: WhiteboardName: The name to assign to the newly created whiteboard.
- `SkipNotifications` (`*bool`) — tag ``json:"skip_notifications,omitzero"``: SkipNotifications: If set to true, collaborators will not receive email notifications when the whiteboard is shared with them.

#### `type ListAllRecordingsParams` (struct)

```go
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
```

ListAllRecordingsParams holds input parameters for [Client.ListAllRecordings] (ZOOM_LIST_ALL_RECORDINGS).

**Campos:**

- `Mc` (`string`) — tag ``json:"mc,omitzero"``: Mc: The query metadata of the recording if using an on-premise meeting connector for the meeting.
- `To` (`string`) — tag ``json:"to,omitzero"``: To: The end date in "yyyy-mm-dd" UTC format.
- `From` (`string`) — tag ``json:"from,omitzero"``: From: The start date in "yyyy-mm-dd" UTC format.
- `Trash` (`*bool`) — tag ``json:"trash,omitzero"``: Trash: The query trash. * `true` - List recordings from trash. * `false` - Do not list recordings from the trash. The default value is `false`....
- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The user's ID or email address.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The number of records returned within a single API call.
- `MeetingID` (`*int64`) — tag ``json:"meeting_id,omitzero"``: MeetingID: The meeting ID.
- `TrashType` (`string`) — tag ``json:"trash_type,omitzero"``: TrashType: The type of cloud recording to retrieve from the trash.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: The next page token paginates through a large set of results.

#### `type ListArchivedFilesParams` (struct)

```go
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
```

ListArchivedFilesParams holds input parameters for [Client.ListArchivedFiles] (ZOOM_LIST_ARCHIVED_FILES).

**Campos:**

- `To` (`string`) — tag ``json:"to,omitzero"``: To: The query end date, in `yyyy-MM-dd"T"HH:mm:ssZ` format.
- `From` (`string`) — tag ``json:"from,omitzero"``: From: The query start date, in `yyyy-MM-dd"T"HH:mm:ssZ` format.
- `GroupID` (`string`) — tag ``json:"group_id,omitzero"``: GroupID: The group ID. To get a group ID, use the [List...
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The number of records returned within a single API call.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: Use the next page token to paginate through large result sets.
- `QueryDateType` (`string`) — tag ``json:"query_date_type,omitzero"``: QueryDateType: The type of query date.

#### `type ListDevicesParams` (struct)

```go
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
```

ListDevicesParams holds input parameters for [Client.ListDevices] (ZOOM_LIST_DEVICES).

**Campos:**

- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The number of records returned within a single API call.
- `DeviceType` (`*int64`) — tag ``json:"device_type,omitzero"``: DeviceType: Filter devices by device type.
- `PlatformOs` (`string`) — tag ``json:"platform_os,omitzero"``: PlatformOs: Filter devices by platform operating system.
- `SearchText` (`string`) — tag ``json:"search_text,omitzero"``: SearchText: Filter devices by name or serial number.
- `DeviceModel` (`string`) — tag ``json:"device_model,omitzero"``: DeviceModel: Filter devices by model.
- `DeviceStatus` (`*int64`) — tag ``json:"device_status,omitzero"``: DeviceStatus: Filter devices by status.
- `DeviceVendor` (`string`) — tag ``json:"device_vendor,omitzero"``: DeviceVendor: Filter devices by vendor.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: Use the next page token to paginate through large result sets.
- `IsEnrolledInZdm` (`*bool`) — tag ``json:"is_enrolled_in_zdm,omitzero"``: IsEnrolledInZdm: Filter devices by enrollment in Zoom Device Management (ZDM).

#### `type ListIQConversationsParams` (struct)

```go
type ListIQConversationsParams struct {
	// PageSize: Number of records to return per page.
	PageSize *int64 `json:"page_size,omitzero"`
	// NextPageToken: Token for pagination to fetch the next page of results.
	NextPageToken string `json:"next_page_token,omitzero"`
}
```

ListIQConversationsParams holds input parameters for [Client.ListIQConversations] (ZOOM_LIST_IQ_CONVERSATIONS).

**Campos:**

- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Number of records to return per page.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: Token for pagination to fetch the next page of results.

#### `type ListIQDealsParams` (struct)

```go
type ListIQDealsParams struct {
	// PageSize: The number of records returned within a single API call.
	PageSize *int64 `json:"page_size,omitzero"`
	// NextPageToken: Use the next page token to paginate through large result sets.
	NextPageToken string `json:"next_page_token,omitzero"`
}
```

ListIQDealsParams holds input parameters for [Client.ListIQDeals] (ZOOM_LIST_IQ_DEALS).

**Campos:**

- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The number of records returned within a single API call.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: Use the next page token to paginate through large result sets.

#### `type ListMarketplaceAppCustomFieldsParams` (struct)

```go
type ListMarketplaceAppCustomFieldsParams struct {
}
```

ListMarketplaceAppCustomFieldsParams holds input parameters for [Client.ListMarketplaceAppCustomFields] (ZOOM_LIST_MARKETPLACE_APP_CUSTOM_FIELDS).

#### `type ListMeetingNotesParams` (struct)

```go
type ListMeetingNotesParams struct {
	// MeetingID: Meeting ID whose associated My Notes documents to list.
	MeetingID string `json:"meeting_id"`
}
```

ListMeetingNotesParams holds input parameters for [Client.ListMeetingNotes] (ZOOM_LIST_MEETING_NOTES).

**Campos:**

- `MeetingID` (`string`) — tag ``json:"meeting_id"``: MeetingID: Meeting ID whose associated My Notes documents to list.

#### `type ListMeetingRegistrantsParams` (struct)

```go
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
```

ListMeetingRegistrantsParams holds input parameters for [Client.ListMeetingRegistrants] (ZOOM_LIST_MEETING_REGISTRANTS).

**Campos:**

- `Status` (`string`) — tag ``json:"status,omitzero"``: Status: Registrant status to return: pending, approved, or denied.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The number of registrants returned in one API call, from 1 to 300.
- `MeetingID` (`int64`) — tag ``json:"meeting_id"``: MeetingID: The meeting ID, represented by Zoom as a 64-bit integer.
- `OccurrenceID` (`string`) — tag ``json:"occurrence_id,omitzero"``: OccurrenceID: Occurrence ID for a specific instance of a recurring meeting.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: Continuation token from the previous response.

#### `type ListMeetingSummaryTemplatesParams` (struct)

```go
type ListMeetingSummaryTemplatesParams struct {
	// UserID: The user ID or email address of the user.
	UserID string `json:"userId"`
}
```

ListMeetingSummaryTemplatesParams holds input parameters for [Client.ListMeetingSummaryTemplates] (ZOOM_LIST_MEETING_SUMMARY_TEMPLATES).

**Campos:**

- `UserID` (`string`) — tag ``json:"userId"``: UserID: The user ID or email address of the user.

#### `type ListMeetingsParams` (struct)

```go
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
```

ListMeetingsParams holds input parameters for [Client.ListMeetings] (ZOOM_LIST_MEETINGS).

**Campos:**

- `To` (`string`) — tag ``json:"to,omitzero"``: To: The end date.
- `From` (`string`) — tag ``json:"from,omitzero"``: From: The start date.
- `Type` (`string`) — tag ``json:"type,omitzero"``: Type: The type of meeting.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The user's user ID or email address.
- `Timezone` (`string`) — tag ``json:"timezone,omitzero"``: Timezone: The timezone to assign to the `from` and `to` value.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The number of records returned within a single API call.
- `PageNumber` (`*int64`) — tag ``json:"page_number,omitzero"``: PageNumber: The page number of the current page in the returned records.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: Use the next page token to paginate through large result sets.

#### `type ListPastMeetingInstancesParams` (struct)

```go
type ListPastMeetingInstancesParams struct {
	// MeetingID: The meeting's numeric ID (e.g.
	MeetingID string `json:"meetingId"`
}
```

ListPastMeetingInstancesParams holds input parameters for [Client.ListPastMeetingInstances] (ZOOM_LIST_PAST_MEETING_INSTANCES).

**Campos:**

- `MeetingID` (`string`) — tag ``json:"meetingId"``: MeetingID: The meeting's numeric ID (e.g.

#### `type ListProjectCollaboratorsParams` (struct)

```go
type ListProjectCollaboratorsParams struct {
	// PageSize: Number of collaborators to return per page.
	PageSize *int64 `json:"page_size,omitzero"`
	// ProjectID: The unique identifier of the whiteboard project.
	ProjectID string `json:"project_id"`
	// NextPageToken: Token to retrieve the next page of results.
	NextPageToken string `json:"next_page_token,omitzero"`
}
```

ListProjectCollaboratorsParams holds input parameters for [Client.ListProjectCollaborators] (ZOOM_LIST_PROJECT_COLLABORATORS).

**Campos:**

- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Number of collaborators to return per page.
- `ProjectID` (`string`) — tag ``json:"project_id"``: ProjectID: The unique identifier of the whiteboard project.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: Token to retrieve the next page of results.

#### `type ListProjectsParams` (struct)

```go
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
```

ListProjectsParams holds input parameters for [Client.ListProjects] (ZOOM_LIST_PROJECTS).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The email address or user ID of the project owner.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The number of records returned from a single API call.
- `SearchKey` (`string`) — tag ``json:"search_key,omitzero"``: SearchKey: The name of a project to search for.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: The next page token for pagination.

#### `type ListRecordingRegistrantsParams` (struct)

```go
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
```

ListRecordingRegistrantsParams holds input parameters for [Client.ListRecordingRegistrants] (ZOOM_LIST_RECORDING_REGISTRANTS).

**Campos:**

- `Status` (`string`) — tag ``json:"status,omitzero"``: Status: Registrant status to return: pending, approved, or denied.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The number of registrants returned in one API call, from 1 to 300.
- `MeetingID` (`int64`) — tag ``json:"meeting_id"``: MeetingID: The meeting ID, represented by Zoom as a 64-bit integer.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: Continuation token from the previous response.

#### `type ListTasksParams` (struct)

```go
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
```

ListTasksParams holds input parameters for [Client.ListTasks] (ZOOM_LIST_TASKS).

**Campos:**

- `Status` (`string`) — tag ``json:"status,omitzero"``: Status: Filter tasks by their current status.
- `Unread` (`*bool`) — tag ``json:"unread,omitzero"``: Unread: Filter to tasks that are unread for the current user.
- `SortBy` (`string`) — tag ``json:"sort_by,omitzero"``: SortBy: Task field used to sort the results.
- `Starred` (`*bool`) — tag ``json:"starred,omitzero"``: Starred: Filter tasks by whether the current user starred them.
- `SortAsc` (`*bool`) — tag ``json:"sort_asc,omitzero"``: SortAsc: Whether to sort results in ascending order.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The number of task records returned in one API call, from 1 to 50.
- `SearchKey` (`string`) — tag ``json:"search_key,omitzero"``: SearchKey: Search keyword, up to 50 characters, matched against task titles and descriptions.
- `SourceType` (`string`) — tag ``json:"source_type,omitzero"``: SourceType: Filter tasks by the source that created them.
- `DueDateEnd` (`string`) — tag ``json:"due_date_end,omitzero"``: DueDateEnd: Inclusive due-date upper bound in YYYY-MM-DD format.
- `AssigneeEmail` (`string`) — tag ``json:"assignee_email,omitzero"``: AssigneeEmail: Filter tasks by assignee email address.
- `DueDateStart` (`string`) — tag ``json:"due_date_start,omitzero"``: DueDateStart: Inclusive due-date lower bound in YYYY-MM-DD format.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: Continuation token from the previous response.

#### `type ListUserCollaborationDevicesParams` (struct)

```go
type ListUserCollaborationDevicesParams struct {
	// UserID: The user ID or email address of the user.
	UserID string `json:"userId"`
}
```

ListUserCollaborationDevicesParams holds input parameters for [Client.ListUserCollaborationDevices] (ZOOM_LIST_USERS_COLLABORATION_DEVICES).

**Campos:**

- `UserID` (`string`) — tag ``json:"userId"``: UserID: The user ID or email address of the user.

#### `type ListUsersParams` (struct)

```go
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
```

ListUsersParams holds input parameters for [Client.ListUsers] (ZOOM_LIST_USERS).

**Campos:**

- `Status` (`string`) — tag ``json:"status,omitzero"``: Status: Filter users by account status: active, inactive, or pending.
- `License` (`string`) — tag ``json:"license,omitzero"``: License: Filter users assigned a Zoom Workforce or Compliance Management license.
- `RoleID` (`string`) — tag ``json:"role_id,omitzero"``: RoleID: Filter users by their Zoom role ID.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The number of users returned in one API call, from 1 to 300.
- `PageNumber` (`string`) — tag ``json:"page_number,omitzero"``: PageNumber: Deprecated page number.
- `IncludeFields` (`string`) — tag ``json:"include_fields,omitzero"``: IncludeFields: Additional fields to include: account-defined custom_attributes or host_key.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: Continuation token from the previous response.

#### `type ListWebinarParticipantsParams` (struct)

```go
type ListWebinarParticipantsParams struct {
	// PageSize: The number of records returned within a single API call.
	PageSize *int64 `json:"page_size,omitzero"`
	// WebinarID: The webinar's ID or universally unique ID (UUID).
	WebinarID string `json:"webinar_id"`
	// NextPageToken: Use the next page token to paginate through large result sets.
	NextPageToken string `json:"next_page_token,omitzero"`
}
```

ListWebinarParticipantsParams holds input parameters for [Client.ListWebinarParticipants] (ZOOM_LIST_WEBINAR_PARTICIPANTS).

**Campos:**

- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The number of records returned within a single API call.
- `WebinarID` (`string`) — tag ``json:"webinar_id"``: WebinarID: The webinar's ID or universally unique ID (UUID).
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: Use the next page token to paginate through large result sets.

#### `type ListWebinarRegistrantsParams` (struct)

```go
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
```

ListWebinarRegistrantsParams holds input parameters for [Client.ListWebinarRegistrants] (ZOOM_LIST_WEBINAR_REGISTRANTS).

**Campos:**

- `Status` (`string`) — tag ``json:"status,omitzero"``: Status: Status filter for webinar registrants.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The number of records returned within a single API call.
- `WebinarID` (`string`) — tag ``json:"webinar_id"``: WebinarID: The webinar's ID or universally unique ID (UUID).
- `OccurrenceID` (`string`) — tag ``json:"occurrence_id,omitzero"``: OccurrenceID: The webinar occurrence ID for which to list registrants.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: Use the next page token to paginate through large result sets.
- `TrackingSourceID` (`string`) — tag ``json:"tracking_source_id,omitzero"``: TrackingSourceID: Filter registrants by tracking source ID.

#### `type ListWebinarsParams` (struct)

```go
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
```

ListWebinarsParams holds input parameters for [Client.ListWebinars] (ZOOM_LIST_WEBINARS).

**Campos:**

- `Type` (`string`) — tag ``json:"type,omitzero"``: Type: The type of webinar.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The user's user ID or email address.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The number of records returned within a single API call.
- `PageNumber` (`*int64`) — tag ``json:"page_number,omitzero"``: PageNumber: **Deprecated** We will no longer support this field in a future release.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: Token for fetching the next page of results.

#### `type ListWhiteboardsParams` (struct)

```go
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
```

ListWhiteboardsParams holds input parameters for [Client.ListWhiteboards] (ZOOM_LIST_WHITEBOARDS).

**Campos:**

- `To` (`string`) — tag ``json:"to,omitzero"``: To: The queried end date and time in UTC format.
- `From` (`string`) — tag ``json:"from,omitzero"``: From: The queried start date and time in UTC format.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The email address or user ID of the whiteboard owner.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The number of records returned from a single API call.
- `ProjectID` (`string`) — tag ``json:"project_id,omitzero"``: ProjectID: Filter whiteboards by project ID.
- `SearchKey` (`string`) — tag ``json:"search_key,omitzero"``: SearchKey: Search for whiteboards by name.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: The next page token for pagination.
- `DateFilterType` (`string`) — tag ``json:"date_filter_type,omitzero"``: DateFilterType: Date filter type for whiteboard listing.

#### `type ListZRACRMAccountsParams` (struct)

```go
type ListZRACRMAccountsParams struct {
	// CRMAccountIDs: Comma-separated list of CRM account IDs, up to a maximum of 100 IDs.
	CRMAccountIDs string `json:"crm_account_ids"`
}
```

ListZRACRMAccountsParams holds input parameters for [Client.ListZRACRMAccounts] (ZOOM_LIST_ZRA_CRM_ACCOUNTS).

**Campos:**

- `CRMAccountIDs` (`string`) — tag ``json:"crm_account_ids"``: CRMAccountIDs: Comma-separated list of CRM account IDs, up to a maximum of 100 IDs.

#### `type ListZRACRMContactsParams` (struct)

```go
type ListZRACRMContactsParams struct {
	// CRMContactIDs: Comma-separated list of CRM contact IDs to retrieve.
	CRMContactIDs string `json:"crm_contact_ids"`
}
```

ListZRACRMContactsParams holds input parameters for [Client.ListZRACRMContacts] (ZOOM_LIST_ZRA_CRM_CONTACTS).

**Campos:**

- `CRMContactIDs` (`string`) — tag ``json:"crm_contact_ids"``: CRMContactIDs: Comma-separated list of CRM contact IDs to retrieve.

#### `type ListZRACRMDealsParams` (struct)

```go
type ListZRACRMDealsParams struct {
	// CRMDealIDs: Comma-separated list of CRM deal IDs to retrieve.
	CRMDealIDs string `json:"crm_deal_ids"`
}
```

ListZRACRMDealsParams holds input parameters for [Client.ListZRACRMDeals] (ZOOM_LIST_ZRA_CRM_DEALS).

**Campos:**

- `CRMDealIDs` (`string`) — tag ``json:"crm_deal_ids"``: CRMDealIDs: Comma-separated list of CRM deal IDs to retrieve.

#### `type ListZRACRMLeadsParams` (struct)

```go
type ListZRACRMLeadsParams struct {
	// CRMLeadIDs: Comma-separated list of CRM lead IDs to retrieve.
	CRMLeadIDs string `json:"crm_lead_ids"`
}
```

ListZRACRMLeadsParams holds input parameters for [Client.ListZRACRMLeads] (ZOOM_LIST_ZRA_CRM_LEADS).

**Campos:**

- `CRMLeadIDs` (`string`) — tag ``json:"crm_lead_ids"``: CRMLeadIDs: Comma-separated list of CRM lead IDs to retrieve.

#### `type ListZRACRMSettingsParams` (struct)

```go
type ListZRACRMSettingsParams struct {
}
```

ListZRACRMSettingsParams holds input parameters for [Client.ListZRACRMSettings] (ZOOM_LIST_ZRA_CRM_SETTINGS).

#### `type ListZRAConversationsParams` (struct)

```go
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
```

ListZRAConversationsParams holds input parameters for [Client.ListZRAConversations] (ZOOM_LIST_ZRA_CONVERSATIONS).

**Campos:**

- `To` (`string`) — tag ``json:"to,omitzero"``: To: End date for filtering conversations in ISO 8601 format (e.g., '2024-01-31T23:59:59Z').
- `From` (`string`) — tag ``json:"from,omitzero"``: From: Start date for filtering conversations in ISO 8601 format (e.g., '2024-01-01T00:00:00Z').
- `DealID` (`string`) — tag ``json:"deal_id,omitzero"``: DealID: Filter conversations by deal ID.
- `HostID` (`string`) — tag ``json:"host_id,omitzero"``: HostID: Filter conversations by host ID.
- `TeamID` (`string`) — tag ``json:"team_id,omitzero"``: TeamID: Filter conversations by team ID.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Number of records to return per page.
- `PeriodType` (`string`) — tag ``json:"period_type,omitzero"``: PeriodType: Period type for filtering conversations.
- `ParticipantID` (`string`) — tag ``json:"participant_id,omitzero"``: ParticipantID: Filter conversations by participant ID.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: Token for fetching the next page of results.
- `ConversationType` (`string`) — tag ``json:"conversation_type,omitzero"``: ConversationType: Conversation type filter.

#### `type ListZRADealsParams` (struct)

```go
type ListZRADealsParams struct {
	// PageSize: The number of records returned within a single API call.
	PageSize *int64 `json:"page_size,omitzero"`
	// NextPageToken: Use the next page token to paginate through large result sets.
	NextPageToken string `json:"next_page_token,omitzero"`
}
```

ListZRADealsParams holds input parameters for [Client.ListZRADeals] (ZOOM_LIST_ZRA_DEALS).

**Campos:**

- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The number of records returned within a single API call.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: Use the next page token to paginate through large result sets.

#### `type ListZRAScheduledParams` (struct)

```go
type ListZRAScheduledParams struct {
	// PageSize: Number of records to return per page.
	PageSize *int64 `json:"page_size,omitzero"`
	// NextPageToken: Token for fetching the next page of results.
	NextPageToken string `json:"next_page_token,omitzero"`
}
```

ListZRAScheduledParams holds input parameters for [Client.ListZRAScheduled] (ZOOM_LIST_ZRA_SCHEDULED).

**Campos:**

- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Number of records to return per page.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: Token for fetching the next page of results.

#### `type ListZRASettingsIndicatorsParams` (struct)

```go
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
```

ListZRASettingsIndicatorsParams holds input parameters for [Client.ListZRASettingsIndicators] (ZOOM_LIST_ZRA_SETTINGS_INDICATORS).

**Campos:**

- `Type` (`string`) — tag ``json:"type,omitzero"``: Type: Type of indicator to filter by.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Number of records to return per API call.
- `CategoryID` (`string`) — tag ``json:"category_id,omitzero"``: CategoryID: Filter indicators by category ID to show only indicators belonging to a specific category.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: Token for retrieving the next page of results.

#### `type ListZRAUserConversationPlaylistsParams` (struct)

```go
type ListZRAUserConversationPlaylistsParams struct {
	// ID: The user ID to retrieve playlists for.
	ID string `json:"id"`
}
```

ListZRAUserConversationPlaylistsParams holds input parameters for [Client.ListZRAUserConversationPlaylists] (ZOOM_LIST_ZRA_USER_CONVERSATION_PLAYLISTS).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The user ID to retrieve playlists for.

#### `type MeetingRecordingsRequest` (struct)

```go
type MeetingRecordingsRequest struct {
	// MeetingID is the numeric meeting/webinar ID or instance UUID.
	// UUIDs starting with "/" or containing "//" are double-URL-encoded automatically.
	MeetingID string
	// IncludeDownloadToken requests a download_access_token JWT from Zoom.
	IncludeDownloadToken bool
	// TokenTTLSeconds optionally sets the download_access_token TTL in seconds.
	// Rejected if set when IncludeDownloadToken is false or if negative.
	TokenTTLSeconds *int64
}
```

MeetingRecordingsRequest holds parameters for [Client.MeetingRecordings].

**Campos:**

- `MeetingID` (`string`): MeetingID is the numeric meeting/webinar ID or instance UUID.
- `IncludeDownloadToken` (`bool`): IncludeDownloadToken requests a download_access_token JWT from Zoom.
- `TokenTTLSeconds` (`*int64`): TokenTTLSeconds optionally sets the download_access_token TTL in seconds.

#### `type MeetingRecordingsResult` (struct)

```go
type MeetingRecordingsResult struct {
	// ID is the numeric meeting ID stored as a string without float64 loss.
	ID string
	// UUID is the meeting instance UUID.
	UUID string
	// Topic is the meeting title.
	Topic string
	// StartTime is the meeting start timestamp string.
	StartTime string
	// DurationMinutes is the recording duration in minutes, or nil when omitted.
	DurationMinutes *int64
	// TotalSizeBytes is the total recording size in bytes, or nil when omitted.
	TotalSizeBytes *int64
	// RecordingCount is the number of recording files reported, or nil when omitted.
	RecordingCount *int64
	// ShareURL is the cloud recording share URL.
	ShareURL string
	// Password is the recording passcode wrapped in [ProtectedValue].
	Password ProtectedValue
	// DownloadAccessToken is the optional JWT download token wrapped in [ProtectedValue].
	DownloadAccessToken ProtectedValue
	// Files lists the individual cloud recording artifacts.
	Files []RecordingFile
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the raw JSON response returned by Zoom.
	Raw json.RawMessage
}
```

MeetingRecordingsResult holds cloud recording metadata returned by
[Client.MeetingRecordings].

**Campos:**

- `ID` (`string`): ID is the numeric meeting ID stored as a string without float64 loss.
- `UUID` (`string`): UUID is the meeting instance UUID.
- `Topic` (`string`): Topic is the meeting title.
- `StartTime` (`string`): StartTime is the meeting start timestamp string.
- `DurationMinutes` (`*int64`): DurationMinutes is the recording duration in minutes, or nil when omitted.
- `TotalSizeBytes` (`*int64`): TotalSizeBytes is the total recording size in bytes, or nil when omitted.
- `RecordingCount` (`*int64`): RecordingCount is the number of recording files reported, or nil when omitted.
- `ShareURL` (`string`): ShareURL is the cloud recording share URL.
- `Password` (`ProtectedValue`): Password is the recording passcode wrapped in [ProtectedValue].
- `DownloadAccessToken` (`ProtectedValue`): DownloadAccessToken is the optional JWT download token wrapped in [ProtectedValue].
- `Files` (`[]RecordingFile`): Files lists the individual cloud recording artifacts.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw holds the raw JSON response returned by Zoom.

**Métodos:**

```go
func (r MeetingRecordingsResult) GoString() string
```

- **Retornos:** `string`

GoString implements [fmt.GoStringer] without exposing Password, DownloadAccessToken, or Raw.

```go
func (r MeetingRecordingsResult) String() string
```

- **Retornos:** `string`

String implements [fmt.Stringer] without exposing Password, DownloadAccessToken, or Raw.

#### `type MeetingSummary` (struct)

```go
type MeetingSummary struct {
	// ID is the numeric Zoom meeting ID stored as a string without float64 loss.
	ID string
	// UUID is the Zoom meeting UUID.
	UUID string
	// Topic is the meeting title.
	Topic string
	// Type is the Zoom meeting type code, or nil when omitted.
	Type *int64
	// StartTime is the meeting start timestamp string.
	StartTime string
	// DurationMinutes is the scheduled duration in minutes, or nil when omitted.
	DurationMinutes *int64
	// Timezone is the meeting timezone.
	Timezone string
	// JoinURL is the participant join URL (masked in String and GoString).
	JoinURL string
}
```

MeetingSummary describes a single meeting returned by [Client.UpcomingMeetings].

**Campos:**

- `ID` (`string`): ID is the numeric Zoom meeting ID stored as a string without float64 loss.
- `UUID` (`string`): UUID is the Zoom meeting UUID.
- `Topic` (`string`): Topic is the meeting title.
- `Type` (`*int64`): Type is the Zoom meeting type code, or nil when omitted.
- `StartTime` (`string`): StartTime is the meeting start timestamp string.
- `DurationMinutes` (`*int64`): DurationMinutes is the scheduled duration in minutes, or nil when omitted.
- `Timezone` (`string`): Timezone is the meeting timezone.
- `JoinURL` (`string`): JoinURL is the participant join URL (masked in String and GoString).

**Métodos:**

```go
func (m MeetingSummary) GoString() string
```

- **Retornos:** `string`

GoString implements [fmt.GoStringer] while masking any embedded password in JoinURL.

```go
func (m MeetingSummary) String() string
```

- **Retornos:** `string`

String implements [fmt.Stringer] while masking any embedded password in JoinURL.

#### `type MeetingSummaryRequest` (struct)

```go
type MeetingSummaryRequest struct {
	// MeetingUUID is the past meeting instance UUID. Mutually exclusive with MeetingID.
	// UUIDs starting with "/" or containing "//" are double-URL-encoded automatically.
	MeetingUUID string
	// MeetingID is a numeric meeting ID whose latest ended instance UUID will be
	// resolved via [Client.ListPastMeetingInstances]. Mutually exclusive with MeetingUUID.
	MeetingID string
}
```

MeetingSummaryRequest holds parameters for [Client.MeetingSummary].

**Campos:**

- `MeetingUUID` (`string`): MeetingUUID is the past meeting instance UUID. Mutually exclusive with MeetingID.
- `MeetingID` (`string`): MeetingID is a numeric meeting ID whose latest ended instance UUID will be

#### `type MeetingSummaryResult` (struct)

```go
type MeetingSummaryResult struct {
	// MeetingUUID is the resolved meeting instance UUID.
	MeetingUUID string
	// MeetingID is the numeric meeting ID when available.
	MeetingID string
	// Topic is the meeting topic or summary title.
	Topic string
	// Overview is the overall AI summary text preserved without trimming.
	Overview string
	// Details lists structured summary sections when provided.
	Details []SummarySection
	// NextSteps lists action items returned by Zoom AI Companion.
	NextSteps []string
	// StartTime is the meeting start timestamp string.
	StartTime string
	// EndTime is the meeting end timestamp string.
	EndTime string
	// LogID is the Composio log ID of the final API call.
	LogID string
	// LogIDs holds the Composio log ID of every API call made.
	LogIDs []string
	// Raw holds the raw JSON payload of the final API call.
	Raw json.RawMessage
	// Raws holds the raw JSON payload of every API call made.
	Raws []json.RawMessage
}
```

MeetingSummaryResult holds the AI meeting summary returned by
[Client.MeetingSummary].

**Campos:**

- `MeetingUUID` (`string`): MeetingUUID is the resolved meeting instance UUID.
- `MeetingID` (`string`): MeetingID is the numeric meeting ID when available.
- `Topic` (`string`): Topic is the meeting topic or summary title.
- `Overview` (`string`): Overview is the overall AI summary text preserved without trimming.
- `Details` (`[]SummarySection`): Details lists structured summary sections when provided.
- `NextSteps` (`[]string`): NextSteps lists action items returned by Zoom AI Companion.
- `StartTime` (`string`): StartTime is the meeting start timestamp string.
- `EndTime` (`string`): EndTime is the meeting end timestamp string.
- `LogID` (`string`): LogID is the Composio log ID of the final API call.
- `LogIDs` (`[]string`): LogIDs holds the Composio log ID of every API call made.
- `Raw` (`json.RawMessage`): Raw holds the raw JSON payload of the final API call.
- `Raws` (`[]json.RawMessage`): Raws holds the raw JSON payload of every API call made.

#### `type MeetingTranscriptRequest` (struct)

```go
type MeetingTranscriptRequest struct {
	// MeetingID is the numeric meeting ID or instance UUID (required).
	// UUIDs starting with "/" or containing "//" are double-URL-encoded automatically.
	MeetingID string
	// FileName is an optional plain filename hint for the VTT transcript.
	FileName string
}
```

MeetingTranscriptRequest holds parameters for [Client.MeetingTranscript].

**Campos:**

- `MeetingID` (`string`): MeetingID is the numeric meeting ID or instance UUID (required).
- `FileName` (`string`): FileName is an optional plain filename hint for the VTT transcript.

#### `type MeetingTranscriptResult` (struct)

```go
type MeetingTranscriptResult struct {
	// MeetingID is the normalized meeting identifier queried.
	MeetingID string
	// FileName is the transcript file name when reported.
	FileName string
	// Content holds the raw transcript text verbatim (without TrimSpace).
	Content string
	// DownloadURL holds the transcript file URL when Zoom/Composio returned a file reference.
	DownloadURL string
	// Cues contains parsed WebVTT cues when Content is in WebVTT format.
	Cues []TranscriptCue
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the raw JSON response returned by Zoom.
	Raw json.RawMessage
}
```

MeetingTranscriptResult holds the transcript returned by
[Client.MeetingTranscript].

**Campos:**

- `MeetingID` (`string`): MeetingID is the normalized meeting identifier queried.
- `FileName` (`string`): FileName is the transcript file name when reported.
- `Content` (`string`): Content holds the raw transcript text verbatim (without TrimSpace).
- `DownloadURL` (`string`): DownloadURL holds the transcript file URL when Zoom/Composio returned a file reference.
- `Cues` (`[]TranscriptCue`): Cues contains parsed WebVTT cues when Content is in WebVTT format.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw holds the raw JSON response returned by Zoom.

#### `type MoveWhiteboardsToProjectParams` (struct)

```go
type MoveWhiteboardsToProjectParams struct {
	// ProjectID: The Project ID. This is a path parameter identifying the target project.
	ProjectID string `json:"project_id"`
	// WhiteboardIDs: List of whiteboard IDs to move to the specified project.
	WhiteboardIDs []string `json:"whiteboard_ids"`
}
```

MoveWhiteboardsToProjectParams holds input parameters for [Client.MoveWhiteboardsToProject] (ZOOM_MOVE_WHITEBOARDS_TO_PROJECT).

**Campos:**

- `ProjectID` (`string`) — tag ``json:"project_id"``: ProjectID: The Project ID. This is a path parameter identifying the target project.
- `WhiteboardIDs` (`[]string`) — tag ``json:"whiteboard_ids"``: WhiteboardIDs: List of whiteboard IDs to move to the specified project.

#### `type Option` (named)

```go
type Option func(*Client) error
```

Option configures a Zoom [Client] created by [NewClient].

**Construtores:**

```go
func WithConnectedAccountID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithConnectedAccountID sets the default Composio connected account ID
(for example, "ca_...") sent with every Zoom tool execution.

```go
func WithUserID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithUserID sets the default Composio end-user ID sent with every Zoom
tool execution.

```go
func WithVersion(version string) Option
```

- **Parâmetros:** `version string`
- **Retornos:** `Option`

WithVersion overrides the pinned Composio Zoom toolkit version
(default [DefaultVersion]).

#### `type ProtectedValue` (struct)

```go
type ProtectedValue struct {
	// value stores the raw sensitive string.
	value string
}
```

ProtectedValue holds a sensitive Zoom credential or capability URL (such as
a host start_url, meeting passcode, or cloud-recording download token).

Formatting a ProtectedValue with %v, %+v, %#v, %s, or %q never exposes the
underlying value. Callers must opt in explicitly via [ProtectedValue.Value].

**Construtores:**

```go
func NewProtectedValue(v string) ProtectedValue
```

- **Parâmetros:** `v string`
- **Retornos:** `ProtectedValue`

NewProtectedValue wraps v in a [ProtectedValue].

**Métodos:**

```go
func (p ProtectedValue) Format(state fmt.State, verb rune)
```

- **Parâmetros:** `state fmt.State`, `verb rune`

Format implements [fmt.Formatter] so %v, %+v, %#v, %s, and %q never leak the
underlying secret.

```go
func (p ProtectedValue) GoString() string
```

- **Retornos:** `string`

GoString implements [fmt.GoStringer] without disclosing the secret.

```go
func (p ProtectedValue) IsZero() bool
```

- **Retornos:** `bool`

IsZero reports whether the protected value is empty.

```go
func (p ProtectedValue) MarshalText() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalText implements [encoding.TextMarshaler] without disclosing the secret.

```go
func (p ProtectedValue) String() string
```

- **Retornos:** `string`

String implements [fmt.Stringer] without disclosing the secret.

```go
func (p ProtectedValue) Value() string
```

- **Retornos:** `string`

Value returns the underlying sensitive string.

#### `type ProviderError` (struct)

```go
type ProviderError struct {
	// ToolSlug is the executed Zoom tool slug.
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

ProviderError represents a failure that originated in the Zoom API
while executing a Composio Zoom tool. It wraps the underlying
[*composio.ToolExecutionError] (which already redacts request secrets and
personal data) and adds upstream provider fields such as Code and Status.

**Campos:**

- `ToolSlug` (`string`): ToolSlug is the executed Zoom tool slug.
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

Error implements the error interface with bounded length, sanitized text, and
Zoom secret redaction.

```go
func (e *ProviderError) GoString() string
```

- **Retornos:** `string`

GoString implements [fmt.GoStringer] without exposing raw payloads or secrets.

```go
func (e *ProviderError) Is(target error) bool
```

- **Parâmetros:** `target error`
- **Retornos:** `bool`

Is reports whether target matches [ErrProviderAPI] or
[composio.ErrProviderError].

```go
func (e *ProviderError) String() string
```

- **Retornos:** `string`

String implements [fmt.Stringer] using the redacted error message.

```go
func (e *ProviderError) Unwrap() error
```

- **Retornos:** `error`

Unwrap returns the underlying [*composio.ToolExecutionError] so callers can
inspect it with [errors.Is] and [errors.As].

#### `type RecordingFile` (struct)

```go
type RecordingFile struct {
	// ID is the unique recording file identifier.
	ID string
	// MeetingID is the owning meeting UUID/ID.
	MeetingID string
	// RecordingStart is the recording start timestamp string.
	RecordingStart string
	// RecordingEnd is the recording end timestamp string.
	RecordingEnd string
	// FileType is the Zoom file type (for example, "MP4", "M4A", "TRANSCRIPT").
	FileType string
	// FileExtension is the file extension (for example, "MP4", "VTT").
	FileExtension string
	// FileSizeBytes is the file size in bytes, or nil when omitted.
	FileSizeBytes *int64
	// PlayURL is the streaming playback URL.
	PlayURL string
	// DownloadURL is the HTTPS download URL.
	DownloadURL string
	// Status is the recording processing status.
	Status string
	// RecordingType is the Zoom recording type (for example, "shared_screen_with_speaker_view").
	RecordingType string
}
```

RecordingFile describes a single cloud recording file returned by Zoom.

**Campos:**

- `ID` (`string`): ID is the unique recording file identifier.
- `MeetingID` (`string`): MeetingID is the owning meeting UUID/ID.
- `RecordingStart` (`string`): RecordingStart is the recording start timestamp string.
- `RecordingEnd` (`string`): RecordingEnd is the recording end timestamp string.
- `FileType` (`string`): FileType is the Zoom file type (for example, "MP4", "M4A", "TRANSCRIPT").
- `FileExtension` (`string`): FileExtension is the file extension (for example, "MP4", "VTT").
- `FileSizeBytes` (`*int64`): FileSizeBytes is the file size in bytes, or nil when omitted.
- `PlayURL` (`string`): PlayURL is the streaming playback URL.
- `DownloadURL` (`string`): DownloadURL is the HTTPS download URL.
- `Status` (`string`): Status is the recording processing status.
- `RecordingType` (`string`): RecordingType is the Zoom recording type (for example, "shared_screen_with_speaker_view").

#### `type RemoveWhiteboardClassificationParams` (struct)

```go
type RemoveWhiteboardClassificationParams struct {
	// WhiteboardID: The whiteboard's unique identifier.
	WhiteboardID string `json:"whiteboardId"`
}
```

RemoveWhiteboardClassificationParams holds input parameters for [Client.RemoveWhiteboardClassification] (ZOOM_REMOVE_WHITEBOARD_CLASSIFICATION).

**Campos:**

- `WhiteboardID` (`string`) — tag ``json:"whiteboardId"``: WhiteboardID: The whiteboard's unique identifier.

#### `type RemoveWhiteboardsFromProjectParams` (struct)

```go
type RemoveWhiteboardsFromProjectParams struct {
	// ProjectID: The project ID from which to remove the whiteboards.
	ProjectID string `json:"project_id"`
	// WhiteboardIDs: The list of whiteboard IDs to remove from the project.
	WhiteboardIDs []string `json:"whiteboard_ids"`
}
```

RemoveWhiteboardsFromProjectParams holds input parameters for [Client.RemoveWhiteboardsFromProject] (ZOOM_REMOVE_WHITEBOARDS_FROM_PROJECT).

**Campos:**

- `ProjectID` (`string`) — tag ``json:"project_id"``: ProjectID: The project ID from which to remove the whiteboards.
- `WhiteboardIDs` (`[]string`) — tag ``json:"whiteboard_ids"``: WhiteboardIDs: The list of whiteboard IDs to remove from the project.

#### `type ScheduleMeetingRequest` (struct)

```go
type ScheduleMeetingRequest struct {
	// UserID is the Zoom user ID or email address (defaults to "me").
	UserID string
	// Topic is the meeting title (required; preserved without trimming).
	Topic string
	// Agenda is the optional meeting description (max 2,000 characters;
	// preserved without trimming).
	Agenda string
	// StartTime is the meeting start date and wall-clock time (required).
	// Its wall-clock clock components are preserved in Timezone without
	// shifting the hour.
	StartTime time.Time
	// Timezone is the IANA timezone ID (for example, "America/Sao_Paulo").
	// When empty, StartTime.Location() is used if it is a valid IANA zone
	// (never "Local").
	Timezone string
	// DurationMinutes is the optional scheduled duration in minutes (>= 0).
	DurationMinutes *int64
	// Password is an optional meeting passcode.
	Password string
	// DefaultPassword requests Zoom's default passcode generation when set.
	DefaultPassword *bool
	// WaitingRoom enables or disables the Zoom waiting room when set.
	WaitingRoom *bool
	// JoinBeforeHost enables or disables joining before the host when set.
	JoinBeforeHost *bool
	// MuteUponEntry mutes participants upon entry when set.
	MuteUponEntry *bool
	// AutoRecording controls automatic recording ("local", "cloud", or "none").
	AutoRecording string
}
```

ScheduleMeetingRequest holds parameters for [Client.ScheduleMeeting].

**Campos:**

- `UserID` (`string`): UserID is the Zoom user ID or email address (defaults to "me").
- `Topic` (`string`): Topic is the meeting title (required; preserved without trimming).
- `Agenda` (`string`): Agenda is the optional meeting description (max 2,000 characters;
- `StartTime` (`time.Time`): StartTime is the meeting start date and wall-clock time (required).
- `Timezone` (`string`): Timezone is the IANA timezone ID (for example, "America/Sao_Paulo").
- `DurationMinutes` (`*int64`): DurationMinutes is the optional scheduled duration in minutes (>= 0).
- `Password` (`string`): Password is an optional meeting passcode.
- `DefaultPassword` (`*bool`): DefaultPassword requests Zoom's default passcode generation when set.
- `WaitingRoom` (`*bool`): WaitingRoom enables or disables the Zoom waiting room when set.
- `JoinBeforeHost` (`*bool`): JoinBeforeHost enables or disables joining before the host when set.
- `MuteUponEntry` (`*bool`): MuteUponEntry mutes participants upon entry when set.
- `AutoRecording` (`string`): AutoRecording controls automatic recording ("local", "cloud", or "none").

#### `type ScheduledMeeting` (struct)

```go
type ScheduledMeeting struct {
	// ID is the numeric Zoom meeting ID stored as a string to preserve full precision.
	ID string
	// UUID is the Zoom meeting UUID.
	UUID string
	// Topic is the meeting title.
	Topic string
	// StartTime is the start timestamp returned by Zoom.
	StartTime string
	// Timezone is the IANA timezone returned by Zoom.
	Timezone string
	// DurationMinutes is the scheduled duration in minutes, or nil if omitted.
	DurationMinutes *int64
	// JoinURL is the participant join URL (may include an embedded pwd= parameter).
	JoinURL string
	// StartURL is the host start URL granting host access without login.
	StartURL ProtectedValue
	// Password is the meeting passcode.
	Password ProtectedValue
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the raw JSON response returned by Zoom.
	Raw json.RawMessage
}
```

ScheduledMeeting holds the parsed result of [Client.ScheduleMeeting].

Host start URLs and meeting passcodes are wrapped in [ProtectedValue], and
JoinURL (which may embed pwd=) is masked in String and GoString output along
with Raw.

**Campos:**

- `ID` (`string`): ID is the numeric Zoom meeting ID stored as a string to preserve full precision.
- `UUID` (`string`): UUID is the Zoom meeting UUID.
- `Topic` (`string`): Topic is the meeting title.
- `StartTime` (`string`): StartTime is the start timestamp returned by Zoom.
- `Timezone` (`string`): Timezone is the IANA timezone returned by Zoom.
- `DurationMinutes` (`*int64`): DurationMinutes is the scheduled duration in minutes, or nil if omitted.
- `JoinURL` (`string`): JoinURL is the participant join URL (may include an embedded pwd= parameter).
- `StartURL` (`ProtectedValue`): StartURL is the host start URL granting host access without login.
- `Password` (`ProtectedValue`): Password is the meeting passcode.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw holds the raw JSON response returned by Zoom.

**Métodos:**

```go
func (m ScheduledMeeting) GoString() string
```

- **Retornos:** `string`

GoString implements [fmt.GoStringer] while masking JoinURL, StartURL, Password, and Raw.

```go
func (m ScheduledMeeting) String() string
```

- **Retornos:** `string`

String implements [fmt.Stringer] while masking JoinURL, StartURL, Password, and Raw.

#### `type SearchCompanyContactsParams` (struct)

```go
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
```

SearchCompanyContactsParams holds input parameters for [Client.SearchCompanyContacts] (ZOOM_SEARCH_COMPANY_CONTACTS).

**Campos:**

- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The number of records to be returned with a single API call.
- `SearchKey` (`string`) — tag ``json:"search_key"``: SearchKey: Provide the keyword - either first name, last name or email of the contact whom you have to search for.
- `NextPageToken` (`string`) — tag ``json:"next_page_token,omitzero"``: NextPageToken: The next page token is used to paginate through large result sets.
- `QueryPresenceStatus` (`*bool`) — tag ``json:"query_presence_status,omitzero"``: QueryPresenceStatus: Set `query_presence_status` to `true` in order to include the presence status of a contact in the response.

#### `type SummarySection` (struct)

```go
type SummarySection struct {
	// Label is the section heading.
	Label string
	// Summary is the section body preserved without trimming.
	Summary string
}
```

SummarySection represents one titled section in a Zoom AI Companion summary.

**Campos:**

- `Label` (`string`): Label is the section heading.
- `Summary` (`string`): Summary is the section body preserved without trimming.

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

ToolResult holds the structured output returned by a Composio Zoom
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

#### `type TranscriptCue` (struct)

```go
type TranscriptCue struct {
	// Start is the cue start timestamp (for example, "00:00:01.000").
	Start string
	// End is the cue end timestamp (for example, "00:00:04.500").
	End string
	// Speaker is the speaker prefix parsed from "Speaker: text" lines, if present.
	Speaker string
	// Text is the cue text preserved without trimming surrounding whitespace.
	Text string
}
```

TranscriptCue represents one parsed cue from a WebVTT meeting transcript.

**Campos:**

- `Start` (`string`): Start is the cue start timestamp (for example, "00:00:01.000").
- `End` (`string`): End is the cue end timestamp (for example, "00:00:04.500").
- `Speaker` (`string`): Speaker is the speaker prefix parsed from "Speaker: text" lines, if present.
- `Text` (`string`): Text is the cue text preserved without trimming surrounding whitespace.

#### `type UpcomingMeetingsRequest` (struct)

```go
type UpcomingMeetingsRequest struct {
	// UserID is the Zoom user ID or email address (defaults to "me").
	UserID string
	// Type selects the meeting filter (defaults to "upcoming"). Accepted values:
	// "upcoming", "upcoming_meetings", "scheduled", "live", "previous_meetings".
	Type string
	// From is an optional start date in YYYY-MM-DD format.
	From string
	// To is an optional end date in YYYY-MM-DD format.
	To string
	// Timezone is an optional IANA timezone applied to From and To.
	Timezone string
	// PageSize overrides the page size per API call (>= 0).
	PageSize int
	// MaxPages bounds the number of pages fetched (defaults to 50; >= 0).
	MaxPages int
	// MaxItems caps the total number of meetings returned (>= 0).
	MaxItems int
}
```

UpcomingMeetingsRequest holds parameters for [Client.UpcomingMeetings].

**Campos:**

- `UserID` (`string`): UserID is the Zoom user ID or email address (defaults to "me").
- `Type` (`string`): Type selects the meeting filter (defaults to "upcoming"). Accepted values:
- `From` (`string`): From is an optional start date in YYYY-MM-DD format.
- `To` (`string`): To is an optional end date in YYYY-MM-DD format.
- `Timezone` (`string`): Timezone is an optional IANA timezone applied to From and To.
- `PageSize` (`int`): PageSize overrides the page size per API call (>= 0).
- `MaxPages` (`int`): MaxPages bounds the number of pages fetched (defaults to 50; >= 0).
- `MaxItems` (`int`): MaxItems caps the total number of meetings returned (>= 0).

#### `type UpcomingMeetingsResult` (struct)

```go
type UpcomingMeetingsResult struct {
	// Meetings contains the collected meetings across fetched pages.
	Meetings []MeetingSummary
	// PagesRead is the number of API pages successfully fetched.
	PagesRead int
	// Truncated reports whether additional meetings were omitted because
	// MaxPages or MaxItems was reached.
	Truncated bool
	// LogIDs holds the Composio log ID of every API call made.
	LogIDs []string
	// Raw holds the raw JSON payload of the last API call.
	Raw json.RawMessage
	// Raws holds the raw JSON payload of every API call made.
	Raws []json.RawMessage
}
```

UpcomingMeetingsResult holds paginated meetings returned by [Client.UpcomingMeetings].

**Campos:**

- `Meetings` (`[]MeetingSummary`): Meetings contains the collected meetings across fetched pages.
- `PagesRead` (`int`): PagesRead is the number of API pages successfully fetched.
- `Truncated` (`bool`): Truncated reports whether additional meetings were omitted because
- `LogIDs` (`[]string`): LogIDs holds the Composio log ID of every API call made.
- `Raw` (`json.RawMessage`): Raw holds the raw JSON payload of the last API call.
- `Raws` (`[]json.RawMessage`): Raws holds the raw JSON payload of every API call made.

**Métodos:**

```go
func (r UpcomingMeetingsResult) GoString() string
```

- **Retornos:** `string`

GoString implements [fmt.GoStringer] without exposing raw payloads or join passcodes.

```go
func (r UpcomingMeetingsResult) String() string
```

- **Retornos:** `string`

String implements [fmt.Stringer] without exposing raw payloads or join passcodes.

#### `type UpdateClassificationLabelParams` (struct)

```go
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
```

UpdateClassificationLabelParams holds input parameters for [Client.UpdateClassificationLabel] (ZOOM_UPDATE_CLASSIFICATION_LABEL).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: The display name of the classification label.
- `Color` (`string`) — tag ``json:"color,omitzero"``: Color: The hex color code for the label.
- `IsDefault` (`*bool`) — tag ``json:"is_default,omitzero"``: IsDefault: Whether this label should be automatically applied to new whiteboards.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: A description of what this classification label represents.
- `GuidelineURL` (`string`) — tag ``json:"guideline_url,omitzero"``: GuidelineURL: An HTTPS URL linking to classification guidelines or policies.
- `ClassificationID` (`string`) — tag ``json:"classification_id"``: ClassificationID: The unique identifier of the classification label to update.
- `SensitivityLevel` (`*int64`) — tag ``json:"sensitivity_level,omitzero"``: SensitivityLevel: The sensitivity rank of the label.

#### `type UpdateIQConversationCommentParams` (struct)

```go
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
```

UpdateIQConversationCommentParams holds input parameters for [Client.UpdateIQConversationComment] (ZOOM_UPDATE_IQ_CONVERSATION_COMMENT).

**Campos:**

- `Comment` (`string`) — tag ``json:"comment,omitzero"``: Comment: The updated text content of the comment.
- `CommentID` (`string`) — tag ``json:"comment_id"``: CommentID: The comment's unique identifier within that conversation.
- `ConversationID` (`string`) — tag ``json:"conversation_id"``: ConversationID: The conversation's unique identifier.
- `MentionTeamIDs` (`[]string`) — tag ``json:"mention_team_ids,omitzero"``: MentionTeamIDs: List of team IDs mentioned in the comment.
- `MentionUserIDs` (`[]string`) — tag ``json:"mention_user_ids,omitzero"``: MentionUserIDs: List of user IDs mentioned in the comment.
- `TimeInRecording` (`string`) — tag ``json:"time_in_recording,omitzero"``: TimeInRecording: The time in the recording where the comment should be anchored.

#### `type UpdateIQConversationHostParams` (struct)

```go
type UpdateIQConversationHostParams struct {
	// ID: The conversation's unique identifier.
	ID string `json:"id"`
	// HostID: The email address or user ID of the new host for the conversation.
	HostID string `json:"host_id"`
}
```

UpdateIQConversationHostParams holds input parameters for [Client.UpdateIQConversationHost] (ZOOM_UPDATE_IQ_CONVERSATION_HOST).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The conversation's unique identifier.
- `HostID` (`string`) — tag ``json:"host_id"``: HostID: The email address or user ID of the new host for the conversation.

#### `type UpdateMeetingParams` (struct)

```go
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
```

UpdateMeetingParams holds input parameters for [Client.UpdateMeeting] (ZOOM_UPDATE_A_MEETING).

**Campos:**

- `Type` (`*int64`) — tag ``json:"type,omitzero"``: Type: Meeting types. `1` - Instant meeting. `2` - Scheduled meeting. `3` - Recurring meeting with no fixed time. `8` - Recurring meeting with...
- `Topic` (`string`) — tag ``json:"topic,omitzero"``: Topic: Meeting topic.
- `Agenda` (`string`) — tag ``json:"agenda,omitzero"``: Agenda: Meeting description.
- `Duration` (`*int64`) — tag ``json:"duration,omitzero"``: Duration: Meeting duration in minutes.
- `Password` (`string`) — tag ``json:"password,omitzero"``: Password: Meeting passcode.
- `Timezone` (`string`) — tag ``json:"timezone,omitzero"``: Timezone: The timezone to assign to the `start_time` value.
- `MeetingID` (`int64`) — tag ``json:"meeting_id"``: MeetingID: The meeting's ID.
- `StartTime` (`string`) — tag ``json:"start_time,omitzero"``: StartTime: Meeting start time.
- `TemplateID` (`string`) — tag ``json:"template_id,omitzero"``: TemplateID: Unique identifier of the meeting template.
- `PreSchedule` (`*bool`) — tag ``json:"pre_schedule,omitzero"``: PreSchedule: Whether to create a prescheduled meeting through the [GSuite...
- `ScheduleFor` (`string`) — tag ``json:"schedule_for,omitzero"``: ScheduleFor: The email address or `userId` of the user to schedule a meeting for.
- `OccurrenceID` (`string`) — tag ``json:"occurrence_id,omitzero"``: OccurrenceID: Meeting occurrence ID.
- `SettingsAudio` (`string`) — tag ``json:"settings__audio,omitzero"``: SettingsAudio: Determine how participants can join the audio portion of the meeting.
- `TrackingFields` (`[]json.RawMessage`) — tag ``json:"tracking_fields,omitzero"``: TrackingFields: Tracking fields.
- `RecurrenceType` (`*int64`) — tag ``json:"recurrence__type,omitzero"``: RecurrenceType: Recurrence meeting types.
- `SettingsUsePmi` (`*bool`) — tag ``json:"settings__use__pmi,omitzero"``: SettingsUsePmi: Use a [personal meeting ID (PMI)](https://developers.zoom.us/docs/api/rest/using-zoom-apis/#understanding-personal-meeting-id-pmi).
- `SettingsJbhTime` (`*int64`) — tag ``json:"settings__jbh__time,omitzero"``: SettingsJbhTime: If the value of `join_before_host` field is set to true, use this field to indicate time limits for a participant to join a meeting...
- `SettingsResources` (`[]json.RawMessage`) — tag ``json:"settings__resources,omitzero"``: SettingsResources: The meeting's resources.
- `SettingsWatermark` (`*bool`) — tag ``json:"settings__watermark,omitzero"``: SettingsWatermark: Add a watermark when viewing a shared screen.
- `SettingsCnMeeting` (`*bool`) — tag ``json:"settings__cn__meeting,omitzero"``: SettingsCnMeeting: Host the meeting in China.
- `SettingsFocusMode` (`*bool`) — tag ``json:"settings__focus__mode,omitzero"``: SettingsFocusMode: Whether the [**Focus Mode** feature](https://support.zoom.us/hc/en-us/articles/360061113751-Using-focus-mode) is enabled when the...
- `SettingsHostVideo` (`*bool`) — tag ``json:"settings__host__video,omitzero"``: SettingsHostVideo: Start video when the host joins the meeting.
- `SettingsInMeeting` (`*bool`) — tag ``json:"settings__in__meeting,omitzero"``: SettingsInMeeting: Host meeting in India.
- `RecurrenceEndTimes` (`*int64`) — tag ``json:"recurrence__end__times,omitzero"``: RecurrenceEndTimes: Select how many times the meeting should recur before it is canceled.
- `SettingsCustomKeys` (`[]json.RawMessage`) — tag ``json:"settings__custom__keys,omitzero"``: SettingsCustomKeys: Custom keys and values assigned to the meeting.
- `SettingsContactName` (`string`) — tag ``json:"settings__contact__name,omitzero"``: SettingsContactName: Contact name for registration.
- `SettingsWaitingRoom` (`*bool`) — tag ``json:"settings__waiting__room,omitzero"``: SettingsWaitingRoom: Enable waiting room.
- `RecurrenceMonthlyDay` (`*int64`) — tag ``json:"recurrence__monthly__day,omitzero"``: RecurrenceMonthlyDay: Use this field **only if you're scheduling a recurring meeting of type** `3` to state the day in a month when the meeting should recur.
- `RecurrenceWeeklyDays` (`string`) — tag ``json:"recurrence__weekly__days,omitzero"``: RecurrenceWeeklyDays: This field is required if you're scheduling a recurring meeting of type `2`, to state which days of the week the meeting should repeat.
- `SettingsApprovalType` (`*int64`) — tag ``json:"settings__approval__type,omitzero"``: SettingsApprovalType: Enable registration and set approval for the registration.
- `SettingsCalendarType` (`*int64`) — tag ``json:"settings__calendar__type,omitzero"``: SettingsCalendarType: The type of calendar integration used to schedule the meeting.
- `SettingsContactEmail` (`string`) — tag ``json:"settings__contact__email,omitzero"``: SettingsContactEmail: Contact email for registration.
- `SettingsEnforceLogin` (`*bool`) — tag ``json:"settings__enforce__login,omitzero"``: SettingsEnforceLogin: Only signed in users can join this meeting.
- `RecurrenceMonthlyWeek` (`*int64`) — tag ``json:"recurrence__monthly__week,omitzero"``: RecurrenceMonthlyWeek: Use this field **only if you're scheduling a recurring meeting of type** `3` to state the week of the month when the meeting should recur.
- `SettingsAutoRecording` (`string`) — tag ``json:"settings__auto__recording,omitzero"``: SettingsAutoRecording: Automatic recording.
- `SettingsEncryptionType` (`string`) — tag ``json:"settings__encryption__type,omitzero"``: SettingsEncryptionType: Choose between enhanced encryption and [end-to-end encryption](https://support.zoom.us/hc/en-us/articles/360048660871) when starting or...
- `SettingsPrivateMeeting` (`*bool`) — tag ``json:"settings__private__meeting,omitzero"``: SettingsPrivateMeeting: Whether the meeting is set as private.
- `RecurrenceEndDateTime` (`string`) — tag ``json:"recurrence__end__date__time,omitzero"``: RecurrenceEndDateTime: Select the final date when the meeting recurs before it is canceled.
- `SettingsInternalMeeting` (`*bool`) — tag ``json:"settings__internal__meeting,omitzero"``: SettingsInternalMeeting: Whether to set the meeting as an internal meeting.
- `SettingsMeetingInvitees` (`[]json.RawMessage`) — tag ``json:"settings__meeting__invitees,omitzero"``: SettingsMeetingInvitees: A list of the meeting's invitees.
- `SettingsMuteUponEntry` (`*bool`) — tag ``json:"settings__mute__upon__entry,omitzero"``: SettingsMuteUponEntry: Mute participants upon entry.
- `RecurrenceRepeatInterval` (`*int64`) — tag ``json:"recurrence__repeat__interval,omitzero"``: RecurrenceRepeatInterval: Define the interval when the meeting should recur.
- `SettingsAlternativeHosts` (`string`) — tag ``json:"settings__alternative__hosts,omitzero"``: SettingsAlternativeHosts: A semicolon-separated list of the meeting's alternative hosts" email addresses or IDs.
- `SettingsJoinBeforeHost` (`*bool`) — tag ``json:"settings__join__before__host,omitzero"``: SettingsJoinBeforeHost: Allow participants to join the meeting before the host starts the meeting.
- `SettingsParticipantVideo` (`*bool`) — tag ``json:"settings__participant__video,omitzero"``: SettingsParticipantVideo: Start video when participants join the meeting.
- `SettingsRegistrationType` (`*int64`) — tag ``json:"settings__registration__type,omitzero"``: SettingsRegistrationType: Registration type.
- `SettingsCloseRegistration` (`*bool`) — tag ``json:"settings__close__registration,omitzero"``: SettingsCloseRegistration: Close registration after the event date.
- `SettingsEmailNotification` (`*bool`) — tag ``json:"settings__email__notification,omitzero"``: SettingsEmailNotification: Whether to send email notifications to [alternative hosts](https://support.zoom.us/hc/en-us/articles/208220166) and [users with...
- `SettingsShowShareButton` (`*bool`) — tag ``json:"settings__show__share__button,omitzero"``: SettingsShowShareButton: Show social share buttons on the meeting registration page.
- `RecurrenceMonthlyWeekDay` (`*int64`) — tag ``json:"recurrence__monthly__week__day,omitzero"``: RecurrenceMonthlyWeekDay: Use this field only if you"re scheduling a recurring meeting of type `3` to state a specific day in a week when a monthly meeting should...
- `SettingsAuthenticationName` (`string`) — tag ``json:"settings__authentication__name,omitzero"``: SettingsAuthenticationName: Authentication name set in the [authentication...
- `SettingsBreakoutRoomRooms` (`[]json.RawMessage`) — tag ``json:"settings__breakout__room__rooms,omitzero"``: SettingsBreakoutRoomRooms: Create room(s).
- `SettingsAuthenticationOption` (`string`) — tag ``json:"settings__authentication__option,omitzero"``: SettingsAuthenticationOption: Meeting authentication option ID.
- `SettingsBreakoutRoomEnable` (`*bool`) — tag ``json:"settings__breakout__room__enable,omitzero"``: SettingsBreakoutRoomEnable: Set this field's value to `true` to enable the [breakout room...
- `SettingsAudioConferenceInfo` (`string`) — tag ``json:"settings__audio__conference__info,omitzero"``: SettingsAudioConferenceInfo: Third party audio conference info.
- `SettingsAuthenticationDomains` (`string`) — tag ``json:"settings__authentication__domains,omitzero"``: SettingsAuthenticationDomains: If user has configured [Sign Into Zoom with Specified...
- `SettingsEnforceLoginDomains` (`string`) — tag ``json:"settings__enforce__login__domains,omitzero"``: SettingsEnforceLoginDomains: Only signed in users with specified domains can join meetings.
- `SettingsMeetingAuthentication` (`*bool`) — tag ``json:"settings__meeting__authentication,omitzero"``: SettingsMeetingAuthentication: `true`- Only authenticated users can join meetings.
- `SettingsAllowMultipleDevices` (`*bool`) — tag ``json:"settings__allow__multiple__devices,omitzero"``: SettingsAllowMultipleDevices: Allow attendees to join the meeting from multiple devices.
- `SettingsHostSaveVideoOrder` (`*bool`) — tag ``json:"settings__host__save__video__order,omitzero"``: SettingsHostSaveVideoOrder: Whether the **Allow host to save video order** feature is enabled.
- `SettingsAuthenticationException` (`[]json.RawMessage`) — tag ``json:"settings__authentication__exception,omitzero"``: SettingsAuthenticationException: The participants added here will receive unique meeting invite links and bypass authentication.
- `SettingsGlobalDialInNumbers` (`[]json.RawMessage`) — tag ``json:"settings__global__dial__in__numbers,omitzero"``: SettingsGlobalDialInNumbers: Global dial-in countries or regions.
- `SettingsGlobalDialInCountries` (`[]string`) — tag ``json:"settings__global__dial__in__countries,omitzero"``: SettingsGlobalDialInCountries: List of global dial-in countries.
- `SettingsAutoStartMeetingSummary` (`*bool`) — tag ``json:"settings__auto__start__meeting__summary,omitzero"``: SettingsAutoStartMeetingSummary: Whether to automatically start meeting summary.
- `SettingsParticipantFocusedMeeting` (`*bool`) — tag ``json:"settings__participant__focused__meeting,omitzero"``: SettingsParticipantFocusedMeeting: Whether to set the meeting as a participant focused meeting.
- `SettingsAlternativeHostUpdatePolls` (`*bool`) — tag ``json:"settings__alternative__host__update__polls,omitzero"``: SettingsAlternativeHostUpdatePolls: Whether the **Allow alternative hosts to add or edit polls** feature is enabled.
- `SettingsLanguageInterpretationEnable` (`*bool`) — tag ``json:"settings__language__interpretation__enable,omitzero"``: SettingsLanguageInterpretationEnable: Whether to enable [language...
- `SettingsRegistrantsConfirmationEmail` (`*bool`) — tag ``json:"settings__registrants__confirmation__email,omitzero"``: SettingsRegistrantsConfirmationEmail: Whether to send registrants an email confirmation.
- `SettingsRegistrantsEmailNotification` (`*bool`) — tag ``json:"settings__registrants__email__notification,omitzero"``: SettingsRegistrantsEmailNotification: Whether to send registrants email notifications about their registration approval, cancellation, or rejection.
- `SettingsContinuousMeetingChatEnable` (`*bool`) — tag ``json:"settings__continuous__meeting__chat__enable,omitzero"``: SettingsContinuousMeetingChatEnable: Whether to enable the **Enable continuous meeting chat** setting.
- `SettingsApprovedDeniedRegionsDeniedList` (`[]string`) — tag ``json:"settings__approved_denied_regions__denied__list,omitzero"``: SettingsApprovedDeniedRegionsDeniedList: List of countries or regions from where participants can not join this meeting.
- `SettingsAutoStartAiCompanionQuestions` (`*bool`) — tag ``json:"settings__auto__start__ai__companion__questions,omitzero"``: SettingsAutoStartAiCompanionQuestions: Whether to automatically start AI Companion questions.
- `SettingsLanguageInterpretationInterpreters` (`[]json.RawMessage`) — tag ``json:"settings__language__interpretation__interpreters,omitzero"``: SettingsLanguageInterpretationInterpreters: Information about the meeting's language interpreters.
- `SettingsSignLanguageInterpretationEnable` (`*bool`) — tag ``json:"settings__sign__language__interpretation__enable,omitzero"``: SettingsSignLanguageInterpretationEnable: Whether to enable [sign language...
- `SettingsAlternativeHostsEmailNotification` (`*bool`) — tag ``json:"settings__alternative__hosts__email__notification,omitzero"``: SettingsAlternativeHostsEmailNotification: Flag to determine whether to send email notifications to alternative hosts, default value is true.
- `SettingsApprovedDeniedRegionsApprovedList` (`[]string`) — tag ``json:"settings__approved_denied_regions__approved__list,omitzero"``: SettingsApprovedDeniedRegionsApprovedList: List of countries or regions from where participants can join this meeting.
- `SettingsMeetingChatAutoAddExternalUsers` (`*bool`) — tag ``json:"settings__meeting__chat__auto__add__external__users,omitzero"``: SettingsMeetingChatAutoAddExternalUsers: Whether to enable the **Automatically add invited external users** setting.
- `SettingsSignLanguageInterpretationInterpreters` (`[]json.RawMessage`) — tag ``json:"settings__sign__language__interpretation__interpreters,omitzero"``: SettingsSignLanguageInterpretationInterpreters: Information about the meeting's sign language interpreters.
- `SettingsApprovedOrDeniedCountriesOrRegionsEnable` (`*bool`) — tag ``json:"settings__approved__or__denied__countries__or__regions__enable,omitzero"``: SettingsApprovedOrDeniedCountriesOrRegionsEnable: `true` - Setting enabled to either allow users or block users from specific regions to join your meetings.
- `SettingsApprovedOrDeniedCountriesOrRegionsMethod` (`string`) — tag ``json:"settings__approved__or__denied__countries__or__regions__method,omitzero"``: SettingsApprovedOrDeniedCountriesOrRegionsMethod: Specify whether to allow users from specific regions to join this meeting, or block users from specific regions from joining this meeting.

#### `type UpdateProjectCollaboratorsParams` (struct)

```go
type UpdateProjectCollaboratorsParams struct {
	// ProjectID: The unique identifier of the whiteboard project.
	ProjectID string `json:"project_id"`
	// Collaborators: List of collaborators to update with their new roles.
	Collaborators []json.RawMessage `json:"collaborators"`
}
```

UpdateProjectCollaboratorsParams holds input parameters for [Client.UpdateProjectCollaborators] (ZOOM_UPDATE_PROJECT_COLLABORATORS).

**Campos:**

- `ProjectID` (`string`) — tag ``json:"project_id"``: ProjectID: The unique identifier of the whiteboard project.
- `Collaborators` (`[]json.RawMessage`) — tag ``json:"collaborators"``: Collaborators: List of collaborators to update with their new roles.

#### `type UpdateProjectParams` (struct)

```go
type UpdateProjectParams struct {
	// ProjectID: The unique identifier of the whiteboard project you want to update.
	ProjectID string `json:"project_id"`
	// ProjectName: The new name for the whiteboard project.
	ProjectName string `json:"project_name,omitzero"`
}
```

UpdateProjectParams holds input parameters for [Client.UpdateProject] (ZOOM_UPDATE_PROJECT).

**Campos:**

- `ProjectID` (`string`) — tag ``json:"project_id"``: ProjectID: The unique identifier of the whiteboard project you want to update.
- `ProjectName` (`string`) — tag ``json:"project_name,omitzero"``: ProjectName: The new name for the whiteboard project.

#### `type UpdateTaskParams` (struct)

```go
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
```

UpdateTaskParams holds input parameters for [Client.UpdateTask] (ZOOM_UPDATE_TASK).

**Campos:**

- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: New task title, up to 500 characters.
- `Status` (`string`) — tag ``json:"status,omitzero"``: Status: New task status.
- `Starred` (`*bool`) — tag ``json:"starred,omitzero"``: Starred: Whether the current user has starred the task.
- `TaskID` (`string`) — tag ``json:"task_id"``: TaskID: Unique task ID returned by ZOOM_LIST_TASKS.
- `DueDate` (`string`) — tag ``json:"due_date,omitzero"``: DueDate: New due date in YYYY-MM-DD format.
- `Priority` (`string`) — tag ``json:"priority,omitzero"``: Priority: New task priority.
- `IsPublic` (`*bool`) — tag ``json:"is_public,omitzero"``: IsPublic: Whether everyone in the organization can access the task.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: New task description, up to 10,000 characters.

#### `type UpdateWhiteboardCollaboratorParams` (struct)

```go
type UpdateWhiteboardCollaboratorParams struct {
	// WhiteboardID: The unique identifier of the whiteboard.
	WhiteboardID string `json:"whiteboardId"`
	// Collaborators: List of collaborators to update.
	Collaborators []json.RawMessage `json:"collaborators"`
}
```

UpdateWhiteboardCollaboratorParams holds input parameters for [Client.UpdateWhiteboardCollaborator] (ZOOM_UPDATE_WHITEBOARD_COLLABORATOR).

**Campos:**

- `WhiteboardID` (`string`) — tag ``json:"whiteboardId"``: WhiteboardID: The unique identifier of the whiteboard.
- `Collaborators` (`[]json.RawMessage`) — tag ``json:"collaborators"``: Collaborators: List of collaborators to update.

#### `type UpdateWhiteboardShareSettingsParams` (struct)

```go
type UpdateWhiteboardShareSettingsParams struct {
	// WhiteboardID: The ID of the whiteboard.
	WhiteboardID string `json:"whiteboard_id"`
	// ShareLinkSetting: Share link settings for the whiteboard.
	ShareLinkSetting json.RawMessage `json:"share_link_setting,omitzero"`
	// AdvancedShareSetting: Advanced share settings for the whiteboard.
	AdvancedShareSetting json.RawMessage `json:"advanced_share_setting,omitzero"`
}
```

UpdateWhiteboardShareSettingsParams holds input parameters for [Client.UpdateWhiteboardShareSettings] (ZOOM_UPDATE_WHITEBOARD_SHARE_SETTINGS).

**Campos:**

- `WhiteboardID` (`string`) — tag ``json:"whiteboard_id"``: WhiteboardID: The ID of the whiteboard.
- `ShareLinkSetting` (`json.RawMessage`) — tag ``json:"share_link_setting,omitzero"``: ShareLinkSetting: Share link settings for the whiteboard.
- `AdvancedShareSetting` (`json.RawMessage`) — tag ``json:"advanced_share_setting,omitzero"``: AdvancedShareSetting: Advanced share settings for the whiteboard.

#### `type UpdateZRAConversationCommentParams` (struct)

```go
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
```

UpdateZRAConversationCommentParams holds input parameters for [Client.UpdateZRAConversationComment] (ZOOM_UPDATE_ZRA_CONVERSATION_COMMENT).

**Campos:**

- `Comment` (`string`) — tag ``json:"comment,omitzero"``: Comment: The updated comment text.
- `CommentID` (`string`) — tag ``json:"comment_id"``: CommentID: The ID of the comment to update within the conversation.
- `ConversationID` (`string`) — tag ``json:"conversation_id"``: ConversationID: The ID of the Zoom Revenue Accelerator conversation containing the comment to update.
- `MentionTeamIDs` (`[]string`) — tag ``json:"mention_team_ids,omitzero"``: MentionTeamIDs: List of team IDs to mention in the updated comment.
- `MentionUserIDs` (`[]string`) — tag ``json:"mention_user_ids,omitzero"``: MentionUserIDs: List of user IDs to mention in the updated comment.
- `TimeInRecording` (`string`) — tag ``json:"time_in_recording,omitzero"``: TimeInRecording: The timestamp in the recording to associate with this comment (format: HH:MM:SS).

#### `type UpdateZRAConversationHostParams` (struct)

```go
type UpdateZRAConversationHostParams struct {
	// ID: The conversation's unique identifier.
	ID string `json:"id"`
	// HostID: The email address or user ID of the new host for the conversation.
	HostID string `json:"host_id"`
}
```

UpdateZRAConversationHostParams holds input parameters for [Client.UpdateZRAConversationHost] (ZOOM_UPDATE_ZRA_CONVERSATION_HOST).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The conversation's unique identifier.
- `HostID` (`string`) — tag ``json:"host_id"``: HostID: The email address or user ID of the new host for the conversation.

#### `type UploadWhiteboardFileParams` (struct)

```go
type UploadWhiteboardFileParams struct {
	// File: The file to upload to the whiteboard.
	File json.RawMessage `json:"file"`
}
```

UploadWhiteboardFileParams holds input parameters for [Client.UploadWhiteboardFile] (ZOOM_UPLOAD_WHITEBOARD_FILE).

**Campos:**

- `File` (`json.RawMessage`) — tag ``json:"file"``: File: The file to upload to the whiteboard.

#### `type ValidateMarketplaceAppManifestParams` (struct)

```go
type ValidateMarketplaceAppManifestParams struct {
	// AppID: Optional app ID to validate the manifest against an existing marketplace app.
	AppID string `json:"app_id,omitzero"`
	// Manifest: The complete app manifest object to validate.
	Manifest json.RawMessage `json:"manifest"`
}
```

ValidateMarketplaceAppManifestParams holds input parameters for [Client.ValidateMarketplaceAppManifest] (ZOOM_VALIDATE_MARKETPLACE_APP_MANIFEST).

**Campos:**

- `AppID` (`string`) — tag ``json:"app_id,omitzero"``: AppID: Optional app ID to validate the manifest against an existing marketplace app.
- `Manifest` (`json.RawMessage`) — tag ``json:"manifest"``: Manifest: The complete app manifest object to validate.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/zoom/examples/attendance-report"
```

Command attendance-report prints total attendance per participant for a past
Zoom meeting, merging overlapping sessions.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/zoom/examples/export-whiteboard"
```

Command export-whiteboard triggers a PDF export task for a Zoom Whiteboard.
Set COMPOSIO_CONFIRM_WRITE=yes before running.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/zoom/examples/meeting-summary"
```

Command meeting-summary retrieves the Zoom AI Companion summary for a
meeting ID (resolving the latest ended instance) or an instance UUID.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/zoom/examples/transcript"
```

Command transcript fetches a Zoom meeting transcript and prints its cues.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/zoom/examples/webinar-registrant"
```

Command webinar-registrant registers a participant in a Zoom webinar.
Set COMPOSIO_CONFIRM_WRITE=yes before running.

