# Lista de ferramentas do toolkit Zoom (113 ações)

Referência das 113 ferramentas do toolkit Zoom na Composio cobertas pelo pacote `zoom`.

- **Fonte oficial**: <https://docs.composio.dev/toolkits/zoom>
- **Versão fixada padrão (`DefaultVersion`)**: `20261210_00`
- **Data da conferência**: 01/01/2027

| Método Go | Slug Composio | Categoria | Observação |
| --- | --- | --- | --- |
| `AddMeetingRegistrant` | `ZOOM_ADD_A_MEETING_REGISTRANT` | Reuniões | Escrita irreversível, sem retry |
| `AddProjectCollaborators` | `ZOOM_ADD_PROJECT_COLLABORATORS` | Whiteboards | Escrita, sem retry |
| `AddWebinarRegistrant` | `ZOOM_ADD_A_WEBINAR_REGISTRANT` | Webinars | Escrita irreversível, sem retry |
| `AddWhiteboardCollaborator` | `ZOOM_ADD_WHITEBOARD_COLLABORATOR` | Whiteboards | Escrita, sem retry |
| `ApplyWhiteboardClassification` | `ZOOM_APPLY_CLASSIFICATION_TO_WHITEBOARD` | Whiteboards | Escrita, sem retry |
| `CreateIQConversation` | `ZOOM_CREATE_IQ_CONVERSATION` | ZRA (legado IQ) | `Deprecated`, prefira `CreateZRAConversation`; Escrita, sem retry |
| `CreateIQConversationComment` | `ZOOM_CREATE_IQ_CONVERSATION_COMMENT` | ZRA (legado IQ) | `Deprecated`, prefira `CreateZRAConversationComment`; Escrita, sem retry |
| `CreateIQUserConversation` | `ZOOM_CREATE_IQ_USER_CONVERSATION` | ZRA (legado IQ) | `Deprecated`, prefira `CreateZRAUserConversation`; Escrita, sem retry |
| `CreateMeeting` | `ZOOM_CREATE_A_MEETING` | Reuniões | Escrita, sem retry |
| `CreateProject` | `ZOOM_CREATE_PROJECT` | Whiteboards | Escrita, sem retry |
| `CreateWhiteboard` | `ZOOM_CREATE_WHITEBOARD` | Whiteboards | Escrita, sem retry |
| `CreateWhiteboardExport` | `ZOOM_CREATE_WHITEBOARD_EXPORT` | Whiteboards | Escrita, sem retry |
| `CreateZRACRMAccounts` | `ZOOM_CREATE_ZRA_CRM_ACCOUNTS` | ZRA | Escrita irreversível, sem retry |
| `CreateZRACRMContacts` | `ZOOM_CREATE_ZRA_CRM_CONTACTS` | ZRA | Escrita irreversível, sem retry |
| `CreateZRACRMDeals` | `ZOOM_CREATE_ZRA_CRM_DEALS` | ZRA | Escrita irreversível, sem retry |
| `CreateZRACRMLeads` | `ZOOM_CREATE_ZRA_CRM_LEADS` | ZRA | Escrita irreversível, sem retry |
| `CreateZRACRMSettings` | `ZOOM_CREATE_ZRA_CRM_SETTINGS` | ZRA | Escrita, sem retry |
| `CreateZRAConversation` | `ZOOM_CREATE_ZRA_CONVERSATION` | ZRA | Escrita, sem retry |
| `CreateZRAConversationComment` | `ZOOM_CREATE_ZRA_CONVERSATION_COMMENT` | ZRA | Escrita, sem retry |
| `CreateZRAUserConversation` | `ZOOM_CREATE_ZRA_USER_CONVERSATION` | ZRA | Escrita, sem retry |
| `DeleteIQConversation` | `ZOOM_DELETE_IQ_CONVERSATION` | ZRA (legado IQ) | Exclusão definitiva, sem retry |
| `DeleteIQConversationComment` | `ZOOM_DELETE_IQ_CONVERSATION_COMMENT` | ZRA (legado IQ) | `Deprecated`, prefira `DeleteZRAConversationComment`; Exclusão definitiva, sem retry |
| `DeleteIQDealActivities` | `ZOOM_DELETE_IQ_DEAL_ACTIVITIES` | ZRA (legado IQ) | `Deprecated`, prefira `DeleteZRADealActivities`; Exclusão definitiva, sem retry |
| `DeleteMeeting` | `ZOOM_DELETE_A_MEETING` | Reuniões | Exclusão definitiva, sem retry |
| `DeleteMeetingRecordings` | `ZOOM_DELETE_MEETING_RECORDINGS` | Gravações e transcrições | Exclusão definitiva, sem retry |
| `DeleteProject` | `ZOOM_DELETE_PROJECT` | Whiteboards | Exclusão definitiva, sem retry |
| `DeleteProjectCollaborator` | `ZOOM_DELETE_PROJECT_COLLABORATOR` | Whiteboards | Exclusão definitiva, sem retry |
| `DeleteRecordingFile` | `ZOOM_DELETE_RECORDING_FILE` | Gravações e transcrições | Exclusão definitiva, sem retry |
| `DeleteWhiteboard` | `ZOOM_DELETE_WHITEBOARD` | Whiteboards | Exclusão definitiva, sem retry |
| `DeleteWhiteboardCollaborator` | `ZOOM_DELETE_WHITEBOARD_COLLABORATOR` | Whiteboards | Exclusão definitiva, sem retry |
| `DeleteZRACRMSettings` | `ZOOM_DELETE_ZRA_CRM_SETTINGS` | ZRA | Exclusão definitiva, sem retry |
| `DeleteZRAConversation` | `ZOOM_DELETE_ZRA_CONVERSATION` | ZRA | Exclusão definitiva, sem retry |
| `DeleteZRAConversationComment` | `ZOOM_DELETE_ZRA_CONVERSATION_COMMENT` | ZRA | Exclusão definitiva, sem retry |
| `DeleteZRADealActivities` | `ZOOM_DELETE_ZRA_DEAL_ACTIVITIES` | ZRA | Exclusão definitiva, sem retry |
| `DownloadImportedWhiteboardFile` | `ZOOM_DOWNLOAD_IMPORTED_WHITEBOARD_FILE` | Whiteboards | Leitura |
| `DownloadRecordingFile` | `ZOOM_DOWNLOAD_RECORDING_FILE` | Gravações e transcrições | Leitura |
| `DownloadWhiteboardExport` | `ZOOM_DOWNLOAD_WHITEBOARD_EXPORT` | Whiteboards | Leitura |
| `DownloadWhiteboardSessionActivity` | `ZOOM_DOWNLOAD_WHITEBOARD_SESSION_ACTIVITY` | Whiteboards | Leitura |
| `GetDailyUsageReport` | `ZOOM_GET_DAILY_USAGE_REPORT` | Usuários e conta | Leitura |
| `GetIQConversationComments` | `ZOOM_GET_IQ_CONVERSATION_COMMENTS` | ZRA (legado IQ) | `Deprecated`, prefira `GetZRAConversationComments`; Leitura |
| `GetIQConversationContentAnalysis` | `ZOOM_GET_IQ_CONVERSATION_CONTENT_ANALYSIS` | ZRA (legado IQ) | Leitura |
| `GetIQConversationInteractions` | `ZOOM_GET_IQ_CONVERSATION_INTERACTIONS` | ZRA (legado IQ) | `Deprecated`, prefira `GetZRAConversationInteractions`; Leitura |
| `GetIQConversationScorecards` | `ZOOM_GET_IQ_CONVERSATION_SCORECARDS` | ZRA (legado IQ) | `Deprecated`, prefira `GetZRAConversationScorecards`; Leitura |
| `GetIQDeal` | `ZOOM_GET_IQ_DEAL` | ZRA (legado IQ) | Leitura |
| `GetIQDealActivities` | `ZOOM_GET_IQ_DEAL_ACTIVITIES` | ZRA (legado IQ) | `Deprecated`, prefira `GetZRADealActivities`; Leitura |
| `GetIQUserConversationPlaylists` | `ZOOM_GET_IQ_USER_CONVERSATIONS_PLAYLISTS` | ZRA (legado IQ) | `Deprecated`, prefira `ListZRAUserConversationPlaylists`; Leitura |
| `GetMarketplaceUserApps` | `ZOOM_GET_MARKETPLACE_USER_APPS` | Marketplace | Leitura |
| `GetMarketplaceUserEntitlements` | `ZOOM_GET_MARKETPLACE_USER_ENTITLEMENTS` | Marketplace | Leitura |
| `GetMeeting` | `ZOOM_GET_A_MEETING` | Reuniões | Leitura |
| `GetMeetingRecordings` | `ZOOM_GET_MEETING_RECORDINGS` | Gravações e transcrições | Leitura |
| `GetMeetingSummary` | `ZOOM_GET_A_MEETING_SUMMARY` | Reuniões | Leitura |
| `GetMeetingTranscript` | `ZOOM_GET_MEETING_TRANSCRIPT` | Gravações e transcrições | Leitura |
| `GetPastMeetingParticipants` | `ZOOM_GET_PAST_MEETING_PARTICIPANTS` | Reuniões | Leitura |
| `GetProject` | `ZOOM_GET_PROJECT` | Whiteboards | Leitura |
| `GetUser` | `ZOOM_GET_USER` | Usuários e conta | Leitura |
| `GetUserSettings` | `ZOOM_LIST_USERS_SETTINGS` | Usuários e conta | Leitura |
| `GetWebinar` | `ZOOM_GET_A_WEBINAR` | Webinars | Leitura |
| `GetWhiteboard` | `ZOOM_GET_WHITEBOARD` | Whiteboards | Leitura |
| `GetWhiteboardExportStatus` | `ZOOM_GET_WHITEBOARD_EXPORT_STATUS` | Whiteboards | Leitura |
| `GetWhiteboardSession` | `ZOOM_GET_WHITEBOARD_SESSION` | Whiteboards | Leitura |
| `GetZRAConversationComments` | `ZOOM_GET_ZRA_CONVERSATION_COMMENTS` | ZRA | Leitura |
| `GetZRAConversationInteractions` | `ZOOM_GET_ZRA_CONVERSATION_INTERACTIONS` | ZRA | Leitura |
| `GetZRAConversationScorecards` | `ZOOM_GET_ZRA_CONVERSATION_SCORECARDS` | ZRA | Leitura |
| `GetZRADealActivities` | `ZOOM_GET_ZRA_DEAL_ACTIVITIES` | ZRA | Leitura |
| `ImportWhiteboard` | `ZOOM_IMPORT_WHITEBOARD` | Whiteboards | Escrita, sem retry |
| `ListAllRecordings` | `ZOOM_LIST_ALL_RECORDINGS` | Gravações e transcrições | Leitura |
| `ListArchivedFiles` | `ZOOM_LIST_ARCHIVED_FILES` | Gravações e transcrições | Leitura |
| `ListDevices` | `ZOOM_LIST_DEVICES` | Usuários e conta | Leitura |
| `ListIQConversations` | `ZOOM_LIST_IQ_CONVERSATIONS` | ZRA (legado IQ) | `Deprecated`, prefira `ListZRAConversations`; Leitura |
| `ListIQDeals` | `ZOOM_LIST_IQ_DEALS` | ZRA (legado IQ) | `Deprecated`, prefira `ListZRADeals`; Leitura |
| `ListMarketplaceAppCustomFields` | `ZOOM_LIST_MARKETPLACE_APP_CUSTOM_FIELDS` | Marketplace | Leitura |
| `ListMeetingNotes` | `ZOOM_LIST_MEETING_NOTES` | Reuniões | Leitura |
| `ListMeetingRegistrants` | `ZOOM_LIST_MEETING_REGISTRANTS` | Reuniões | Leitura |
| `ListMeetingSummaryTemplates` | `ZOOM_LIST_MEETING_SUMMARY_TEMPLATES` | Reuniões | Leitura |
| `ListMeetings` | `ZOOM_LIST_MEETINGS` | Reuniões | Leitura |
| `ListPastMeetingInstances` | `ZOOM_LIST_PAST_MEETING_INSTANCES` | Reuniões | Leitura |
| `ListProjectCollaborators` | `ZOOM_LIST_PROJECT_COLLABORATORS` | Whiteboards | Leitura |
| `ListProjects` | `ZOOM_LIST_PROJECTS` | Whiteboards | Leitura |
| `ListRecordingRegistrants` | `ZOOM_LIST_RECORDING_REGISTRANTS` | Gravações e transcrições | Leitura |
| `ListTasks` | `ZOOM_LIST_TASKS` | Tarefas | Leitura |
| `ListUserCollaborationDevices` | `ZOOM_LIST_USERS_COLLABORATION_DEVICES` | Usuários e conta | Leitura |
| `ListUsers` | `ZOOM_LIST_USERS` | Usuários e conta | Leitura |
| `ListWebinarParticipants` | `ZOOM_LIST_WEBINAR_PARTICIPANTS` | Webinars | Leitura |
| `ListWebinarRegistrants` | `ZOOM_LIST_WEBINAR_REGISTRANTS` | Webinars | Leitura |
| `ListWebinars` | `ZOOM_LIST_WEBINARS` | Webinars | Leitura |
| `ListWhiteboards` | `ZOOM_LIST_WHITEBOARDS` | Whiteboards | Leitura |
| `ListZRACRMAccounts` | `ZOOM_LIST_ZRA_CRM_ACCOUNTS` | ZRA | Leitura |
| `ListZRACRMContacts` | `ZOOM_LIST_ZRA_CRM_CONTACTS` | ZRA | Leitura |
| `ListZRACRMDeals` | `ZOOM_LIST_ZRA_CRM_DEALS` | ZRA | Leitura |
| `ListZRACRMLeads` | `ZOOM_LIST_ZRA_CRM_LEADS` | ZRA | Leitura |
| `ListZRACRMSettings` | `ZOOM_LIST_ZRA_CRM_SETTINGS` | ZRA | Leitura |
| `ListZRAConversations` | `ZOOM_LIST_ZRA_CONVERSATIONS` | ZRA | Leitura |
| `ListZRADeals` | `ZOOM_LIST_ZRA_DEALS` | ZRA | Leitura |
| `ListZRAScheduled` | `ZOOM_LIST_ZRA_SCHEDULED` | ZRA | Leitura |
| `ListZRASettingsIndicators` | `ZOOM_LIST_ZRA_SETTINGS_INDICATORS` | ZRA | Leitura |
| `ListZRAUserConversationPlaylists` | `ZOOM_LIST_ZRA_USER_CONVERSATION_PLAYLISTS` | ZRA | Leitura |
| `MoveWhiteboardsToProject` | `ZOOM_MOVE_WHITEBOARDS_TO_PROJECT` | Whiteboards | Escrita, sem retry |
| `RemoveWhiteboardClassification` | `ZOOM_REMOVE_WHITEBOARD_CLASSIFICATION` | Whiteboards | Exclusão, sem retry |
| `RemoveWhiteboardsFromProject` | `ZOOM_REMOVE_WHITEBOARDS_FROM_PROJECT` | Whiteboards | Exclusão definitiva, sem retry |
| `SearchCompanyContacts` | `ZOOM_SEARCH_COMPANY_CONTACTS` | Usuários e conta | Leitura |
| `UpdateClassificationLabel` | `ZOOM_UPDATE_CLASSIFICATION_LABEL` | Whiteboards | Escrita, sem retry |
| `UpdateIQConversationComment` | `ZOOM_UPDATE_IQ_CONVERSATION_COMMENT` | ZRA (legado IQ) | `Deprecated`, prefira `UpdateZRAConversationComment`; Escrita, sem retry |
| `UpdateIQConversationHost` | `ZOOM_UPDATE_IQ_CONVERSATION_HOST` | ZRA (legado IQ) | `Deprecated`, prefira `UpdateZRAConversationHost`; Escrita, sem retry |
| `UpdateMeeting` | `ZOOM_UPDATE_A_MEETING` | Reuniões | Escrita, sem retry |
| `UpdateProject` | `ZOOM_UPDATE_PROJECT` | Whiteboards | Escrita, sem retry |
| `UpdateProjectCollaborators` | `ZOOM_UPDATE_PROJECT_COLLABORATORS` | Whiteboards | Escrita, sem retry |
| `UpdateTask` | `ZOOM_UPDATE_TASK` | Tarefas | Escrita, sem retry |
| `UpdateWhiteboardCollaborator` | `ZOOM_UPDATE_WHITEBOARD_COLLABORATOR` | Whiteboards | Escrita, sem retry |
| `UpdateWhiteboardShareSettings` | `ZOOM_UPDATE_WHITEBOARD_SHARE_SETTINGS` | Whiteboards | Escrita, sem retry |
| `UpdateZRAConversationComment` | `ZOOM_UPDATE_ZRA_CONVERSATION_COMMENT` | ZRA | Escrita, sem retry |
| `UpdateZRAConversationHost` | `ZOOM_UPDATE_ZRA_CONVERSATION_HOST` | ZRA | Escrita, sem retry |
| `UploadWhiteboardFile` | `ZOOM_UPLOAD_WHITEBOARD_FILE` | Whiteboards | Escrita, sem retry |
| `ValidateMarketplaceAppManifest` | `ZOOM_VALIDATE_MARKETPLACE_APP_MANIFEST` | Marketplace | Leitura |
