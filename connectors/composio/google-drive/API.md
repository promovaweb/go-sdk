# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/google-drive`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 6 pacote(s), 120 tipo(s), 5 função(ões), 117 método(s), 109 constante(s), 6 variável(is)

## Pacote `drive`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-drive"
```

Package drive provides a Go client for the Composio Google Drive
toolkit (typed tools plus high-level streaming, search, folder, and sharing
helpers), built on top of github.com/promovaweb/go-sdk/connectors/composio.

Create a client from environment variables with [NewClientFromEnv] or share
an existing [*composio.Client] with [NewClient]. Write operations are never
retried automatically, public sharing requires explicit opt-in, and signed
URLs never appear in error strings or [DownloadResult.String].

### Constantes

- `DefaultDownloadIdleTimeout` = `30 * time.Second`: DefaultDownloadIdleTimeout is the default inactivity timeout applied by
- `DefaultVersion` = `"20261228_00"`: DefaultVersion is the pinned Composio Google Drive toolkit version used by
- `MaxSimpleUploadBytes` (`int64`) = `5 * 1024 * 1024`: MaxSimpleUploadBytes is the 5 MiB ceiling for GOOGLEDRIVE_UPLOAD_FILE.
- `SlugAddFileSharingPreference` = `"GOOGLEDRIVE_ADD_FILE_SHARING_PREFERENCE"`: SlugAddFileSharingPreference is the Composio tool slug for Add file sharing preference (Deprecated).
- `SlugAddParent` = `"GOOGLEDRIVE_ADD_PARENT"`: SlugAddParent is the Composio tool slug for Insert File Parent (v2).
- `SlugAddProperty` = `"GOOGLEDRIVE_ADD_PROPERTY"`: SlugAddProperty is the Composio tool slug for Insert Property (v2 API).
- `SlugBatchGetSpreadsheetValues` = `"GOOGLEDRIVE_BATCH_GET_SPREADSHEET_VALUES"`: SlugBatchGetSpreadsheetValues is the Composio tool slug for Batch Get Spreadsheet Values.
- `SlugBatchUpdateSpreadsheetValues` = `"GOOGLEDRIVE_BATCH_UPDATE_SPREADSHEET_VALUES"`: SlugBatchUpdateSpreadsheetValues is the Composio tool slug for Batch Update Spreadsheet Values.
- `SlugClearSpreadsheetValues` = `"GOOGLEDRIVE_CLEAR_SPREADSHEET_VALUES"`: SlugClearSpreadsheetValues is the Composio tool slug for Clear Spreadsheet Values.
- `SlugCopyFile` = `"GOOGLEDRIVE_COPY_FILE"`: SlugCopyFile is the Composio tool slug for Copy file (Deprecated).
- `SlugCopyFileAdvanced` = `"GOOGLEDRIVE_COPY_FILE_ADVANCED"`: SlugCopyFileAdvanced is the Composio tool slug for Copy file with advanced options.
- `SlugCreateComment` = `"GOOGLEDRIVE_CREATE_COMMENT"`: SlugCreateComment is the Composio tool slug for Create Comment.
- `SlugCreateDrive` = `"GOOGLEDRIVE_CREATE_DRIVE"`: SlugCreateDrive is the Composio tool slug for Create Shared Drive.
- `SlugCreateFile` = `"GOOGLEDRIVE_CREATE_FILE"`: SlugCreateFile is the Composio tool slug for Create File or Folder.
- `SlugCreateFileFromText` = `"GOOGLEDRIVE_CREATE_FILE_FROM_TEXT"`: SlugCreateFileFromText is the Composio tool slug for Create a File from Text.
- `SlugCreateFolder` = `"GOOGLEDRIVE_CREATE_FOLDER"`: SlugCreateFolder is the Composio tool slug for Create a folder.
- `SlugCreatePermission` = `"GOOGLEDRIVE_CREATE_PERMISSION"`: SlugCreatePermission is the Composio tool slug for Create Permission.
- `SlugCreatePermissionsBatch` = `"GOOGLEDRIVE_CREATE_PERMISSIONS_BATCH"`: SlugCreatePermissionsBatch is the Composio tool slug for Create Permissions Batch.
- `SlugCreateReply` = `"GOOGLEDRIVE_CREATE_REPLY"`: SlugCreateReply is the Composio tool slug for Create Reply.
- `SlugCreateShortcut` = `"GOOGLEDRIVE_CREATE_SHORTCUT_TO_FILE"`: SlugCreateShortcut is the Composio tool slug for Create Shortcut to File/Folder.
- `SlugCreateTeamDrive` = `"GOOGLEDRIVE_CREATE_TEAM_DRIVE"`: SlugCreateTeamDrive is the Composio tool slug for Create Team Drive (Deprecated).
- `SlugDeleteChild` = `"GOOGLEDRIVE_DELETE_CHILD"`: SlugDeleteChild is the Composio tool slug for Delete Child (v2).
- `SlugDeleteComment` = `"GOOGLEDRIVE_DELETE_COMMENT"`: SlugDeleteComment is the Composio tool slug for Delete Comment.
- `SlugDeleteDrive` = `"GOOGLEDRIVE_DELETE_DRIVE"`: SlugDeleteDrive is the Composio tool slug for Delete Shared Drive.
- `SlugDeleteFile` = `"GOOGLEDRIVE_DELETE_FILE"`: SlugDeleteFile is the Composio tool slug for Delete file.
- `SlugDeleteFileOrFolder` = `"GOOGLEDRIVE_GOOGLE_DRIVE_DELETE_FOLDER_OR_FILE_ACTION"`: SlugDeleteFileOrFolder is the Composio tool slug for Delete folder or file.
- `SlugDeleteParent` = `"GOOGLEDRIVE_DELETE_PARENT"`: SlugDeleteParent is the Composio tool slug for Delete Parent (v2).
- `SlugDeletePermission` = `"GOOGLEDRIVE_DELETE_PERMISSION"`: SlugDeletePermission is the Composio tool slug for Delete Permission.
- `SlugDeleteProperty` = `"GOOGLEDRIVE_DELETE_PROPERTY"`: SlugDeleteProperty is the Composio tool slug for Delete Property (v2 API).
- `SlugDeleteReply` = `"GOOGLEDRIVE_DELETE_REPLY"`: SlugDeleteReply is the Composio tool slug for Delete Reply.
- `SlugDeleteRevision` = `"GOOGLEDRIVE_DELETE_REVISION"`: SlugDeleteRevision is the Composio tool slug for Delete Revision.
- `SlugDeleteTeamDrive` = `"GOOGLEDRIVE_DELETE_TEAM_DRIVE"`: SlugDeleteTeamDrive is the Composio tool slug for Delete Team Drive (Deprecated).
- `SlugDownloadFile` = `"GOOGLEDRIVE_DOWNLOAD_FILE"`: SlugDownloadFile is the Composio tool slug for Download a file from Google Drive.
- `SlugDownloadFileOperation` = `"GOOGLEDRIVE_DOWNLOAD_FILE_OPERATION"`: SlugDownloadFileOperation is the Composio tool slug for Download file via operation.
- `SlugDownloadFileRevision` = `"GOOGLEDRIVE_DOWNLOAD_FILE_REVISION"`: SlugDownloadFileRevision is the Composio tool slug for Download File Revision.
- `SlugDownloadFileV2` = `"GOOGLEDRIVE_DOWNLOAD_FILE2"`: SlugDownloadFileV2 is the Composio tool slug for Download file content (Deprecated).
- `SlugEditFile` = `"GOOGLEDRIVE_EDIT_FILE"`: SlugEditFile is the Composio tool slug for Edit File.
- `SlugEmptyTrash` = `"GOOGLEDRIVE_EMPTY_TRASH"`: SlugEmptyTrash is the Composio tool slug for Empty Trash.
- `SlugExportWorkspaceFile` = `"GOOGLEDRIVE_EXPORT_GOOGLE_WORKSPACE_FILE"`: SlugExportWorkspaceFile is the Composio tool slug for Export Google Workspace file.
- `SlugFindFile` = `"GOOGLEDRIVE_FIND_FILE"`: SlugFindFile is the Composio tool slug for Find file.
- `SlugFindFolder` = `"GOOGLEDRIVE_FIND_FOLDER"`: SlugFindFolder is the Composio tool slug for Find folder.
- `SlugGenerateIDs` = `"GOOGLEDRIVE_GENERATE_IDS"`: SlugGenerateIDs is the Composio tool slug for Generate File IDs.
- `SlugGetAbout` = `"GOOGLEDRIVE_GET_ABOUT"`: SlugGetAbout is the Composio tool slug for Get about.
- `SlugGetApp` = `"GOOGLEDRIVE_GET_APP"`: SlugGetApp is the Composio tool slug for Get App.
- `SlugGetChange` = `"GOOGLEDRIVE_GET_CHANGE"`: SlugGetChange is the Composio tool slug for Get Change (v2 - Deprecated).
- `SlugGetChangesStartPageToken` = `"GOOGLEDRIVE_GET_CHANGES_START_PAGE_TOKEN"`: SlugGetChangesStartPageToken is the Composio tool slug for Get Changes Start Page Token.
- `SlugGetChild` = `"GOOGLEDRIVE_GET_CHILD"`: SlugGetChild is the Composio tool slug for Get Child Reference (v2).
- `SlugGetComment` = `"GOOGLEDRIVE_GET_COMMENT"`: SlugGetComment is the Composio tool slug for Get Comment.
- `SlugGetDocument` = `"GOOGLEDRIVE_GET_DOCUMENT"`: SlugGetDocument is the Composio tool slug for Get Document.
- `SlugGetDrive` = `"GOOGLEDRIVE_GET_DRIVE"`: SlugGetDrive is the Composio tool slug for Get Shared Drive.
- `SlugGetFileMetadata` = `"GOOGLEDRIVE_GET_FILE_METADATA"`: SlugGetFileMetadata is the Composio tool slug for Get File Metadata.
- `SlugGetFileProperty` = `"GOOGLEDRIVE_GET_FILE_PROPERTY"`: SlugGetFileProperty is the Composio tool slug for Get Property (v2).
- `SlugGetFileV2` = `"GOOGLEDRIVE_GET_FILE_V2"`: SlugGetFileV2 is the Composio tool slug for Get File (v2 API) (Deprecated).
- `SlugGetForm` = `"GOOGLEDRIVE_GET_FORM"`: SlugGetForm is the Composio tool slug for Get Google Form.
- `SlugGetParent` = `"GOOGLEDRIVE_GET_PARENT"`: SlugGetParent is the Composio tool slug for Get Parent Reference (v2).
- `SlugGetPermission` = `"GOOGLEDRIVE_GET_PERMISSION"`: SlugGetPermission is the Composio tool slug for Get Permission.
- `SlugGetPermissionIDForEmail` = `"GOOGLEDRIVE_GET_PERMISSION_ID_FOR_EMAIL"`: SlugGetPermissionIDForEmail is the Composio tool slug for Get Permission ID for Email.
- `SlugGetPresentation` = `"GOOGLEDRIVE_GET_PRESENTATION"`: SlugGetPresentation is the Composio tool slug for Get Google Slides Presentation.
- `SlugGetPresentationPageThumbnail` = `"GOOGLEDRIVE_GET_PRESENTATION_PAGE_THUMBNAIL"`: SlugGetPresentationPageThumbnail is the Composio tool slug for Get Presentation Page Thumbnail.
- `SlugGetReply` = `"GOOGLEDRIVE_GET_REPLY"`: SlugGetReply is the Composio tool slug for Get Reply.
- `SlugGetRevision` = `"GOOGLEDRIVE_GET_REVISION"`: SlugGetRevision is the Composio tool slug for Get Revision.
- `SlugGetSpreadsheet` = `"GOOGLEDRIVE_GET_SPREADSHEET"`: SlugGetSpreadsheet is the Composio tool slug for Get Spreadsheet.
- `SlugGetSpreadsheetValues` = `"GOOGLEDRIVE_GET_SPREADSHEET_VALUES"`: SlugGetSpreadsheetValues is the Composio tool slug for Get Spreadsheet Values.
- `SlugGetTeamDrive` = `"GOOGLEDRIVE_GET_TEAM_DRIVE"`: SlugGetTeamDrive is the Composio tool slug for Get Team Drive (Deprecated).
- `SlugHideDrive` = `"GOOGLEDRIVE_HIDE_DRIVE"`: SlugHideDrive is the Composio tool slug for Hide Shared Drive.
- `SlugInsertChild` = `"GOOGLEDRIVE_INSERT_CHILD"`: SlugInsertChild is the Composio tool slug for Insert Child Into Folder (v2).
- `SlugListAccessProposals` = `"GOOGLEDRIVE_LIST_ACCESS_PROPOSALS"`: SlugListAccessProposals is the Composio tool slug for List Access Proposals.
- `SlugListApprovals` = `"GOOGLEDRIVE_LIST_APPROVALS"`: SlugListApprovals is the Composio tool slug for List Approvals.
- `SlugListChanges` = `"GOOGLEDRIVE_LIST_CHANGES"`: SlugListChanges is the Composio tool slug for List Changes.
- `SlugListChildrenV2` = `"GOOGLEDRIVE_LIST_CHILDREN_V2"`: SlugListChildrenV2 is the Composio tool slug for List Folder Children (v2).
- `SlugListComments` = `"GOOGLEDRIVE_LIST_COMMENTS"`: SlugListComments is the Composio tool slug for List Comments.
- `SlugListFileLabels` = `"GOOGLEDRIVE_LIST_FILE_LABELS"`: SlugListFileLabels is the Composio tool slug for List File Labels.
- `SlugListFileProperties` = `"GOOGLEDRIVE_LIST_FILE_PROPERTIES"`: SlugListFileProperties is the Composio tool slug for List Properties (v2 API).
- `SlugListFiles` = `"GOOGLEDRIVE_LIST_FILES"`: SlugListFiles is the Composio tool slug for List Files and Folders (Deprecated).
- `SlugListFormResponses` = `"GOOGLEDRIVE_LIST_FORM_RESPONSES"`: SlugListFormResponses is the Composio tool slug for List Google Form Responses.
- `SlugListLabelDefinitions` = `"GOOGLEDRIVE_LIST_LABEL_DEFINITIONS"`: SlugListLabelDefinitions is the Composio tool slug for List Label Definitions.
- `SlugListPermissions` = `"GOOGLEDRIVE_LIST_PERMISSIONS"`: SlugListPermissions is the Composio tool slug for List Permissions.
- `SlugListReplies` = `"GOOGLEDRIVE_LIST_REPLIES"`: SlugListReplies is the Composio tool slug for List Replies to Comment.
- `SlugListRevisions` = `"GOOGLEDRIVE_LIST_REVISIONS"`: SlugListRevisions is the Composio tool slug for List File Revisions.
- `SlugListSharedDrives` = `"GOOGLEDRIVE_LIST_SHARED_DRIVES"`: SlugListSharedDrives is the Composio tool slug for List Shared Drives.
- `SlugListTeamDrives` = `"GOOGLEDRIVE_LIST_TEAM_DRIVES"`: SlugListTeamDrives is the Composio tool slug for List Team Drives (Deprecated).
- `SlugModifyFileLabels` = `"GOOGLEDRIVE_MODIFY_FILE_LABELS"`: SlugModifyFileLabels is the Composio tool slug for Modify File Labels.
- `SlugMoveFile` = `"GOOGLEDRIVE_MOVE_FILE"`: SlugMoveFile is the Composio tool slug for Move File.
- `SlugParseFile` = `"GOOGLEDRIVE_PARSE_FILE"`: SlugParseFile is the Composio tool slug for Export or download a file.
- `SlugPatchPermission` = `"GOOGLEDRIVE_PATCH_PERMISSION"`: SlugPatchPermission is the Composio tool slug for Patch Permission.
- `SlugPatchProperty` = `"GOOGLEDRIVE_PATCH_PROPERTY"`: SlugPatchProperty is the Composio tool slug for Patch Property (v2 API).
- `SlugReadSpreadsheetValues` = `"GOOGLEDRIVE_READ_SPREADSHEET_VALUES"`: SlugReadSpreadsheetValues is the Composio tool slug for Read Spreadsheet Values.
- `SlugResumableUpload` = `"GOOGLEDRIVE_RESUMABLE_UPLOAD"`: SlugResumableUpload is the Composio tool slug for Resumable Upload.
- `SlugStopWatchChannel` = `"GOOGLEDRIVE_STOP_WATCH_CHANNEL"`: SlugStopWatchChannel is the Composio tool slug for Stop Watch Channel.
- `SlugTrashFile` = `"GOOGLEDRIVE_TRASH_FILE"`: SlugTrashFile is the Composio tool slug for Trash File.
- `SlugUnhideDrive` = `"GOOGLEDRIVE_UNHIDE_DRIVE"`: SlugUnhideDrive is the Composio tool slug for Unhide Shared Drive.
- `SlugUntrashFile` = `"GOOGLEDRIVE_UNTRASH_FILE"`: SlugUntrashFile is the Composio tool slug for Untrash File.
- `SlugUpdateComment` = `"GOOGLEDRIVE_UPDATE_COMMENT"`: SlugUpdateComment is the Composio tool slug for Update Comment.
- `SlugUpdateDrive` = `"GOOGLEDRIVE_UPDATE_DRIVE"`: SlugUpdateDrive is the Composio tool slug for Update Shared Drive.
- `SlugUpdateFileMetadataPatch` = `"GOOGLEDRIVE_UPDATE_FILE_METADATA_PATCH"`: SlugUpdateFileMetadataPatch is the Composio tool slug for Update File Metadata (PATCH v2).
- `SlugUpdateFileProperty` = `"GOOGLEDRIVE_UPDATE_FILE_PROPERTY"`: SlugUpdateFileProperty is the Composio tool slug for Update Property (v2 API).
- `SlugUpdateFilePut` = `"GOOGLEDRIVE_UPDATE_FILE_PUT"`: SlugUpdateFilePut is the Composio tool slug for Update File (Metadata).
- `SlugUpdateFileRevisionMetadata` = `"GOOGLEDRIVE_UPDATE_FILE_REVISION_METADATA"`: SlugUpdateFileRevisionMetadata is the Composio tool slug for Update File Revision Metadata.
- `SlugUpdatePermission` = `"GOOGLEDRIVE_UPDATE_PERMISSION"`: SlugUpdatePermission is the Composio tool slug for Update Permission.
- `SlugUpdateReply` = `"GOOGLEDRIVE_UPDATE_REPLY"`: SlugUpdateReply is the Composio tool slug for Update Reply.
- `SlugUpdateSpreadsheetValues` = `"GOOGLEDRIVE_UPDATE_SPREADSHEET_VALUES"`: SlugUpdateSpreadsheetValues is the Composio tool slug for Update Spreadsheet Values.
- `SlugUpdateTeamDrive` = `"GOOGLEDRIVE_UPDATE_TEAM_DRIVE"`: SlugUpdateTeamDrive is the Composio tool slug for Update Team Drive (Deprecated).
- `SlugUploadFile` = `"GOOGLEDRIVE_UPLOAD_FILE"`: SlugUploadFile is the Composio tool slug for Upload File.
- `SlugUploadFromURL` = `"GOOGLEDRIVE_UPLOAD_FROM_URL"`: SlugUploadFromURL is the Composio tool slug for Upload File from URL to Drive.
- `SlugUploadUpdateFile` = `"GOOGLEDRIVE_UPLOAD_UPDATE_FILE"`: SlugUploadUpdateFile is the Composio tool slug for Upload/Update File Content.
- `SlugWatchChanges` = `"GOOGLEDRIVE_WATCH_CHANGES"`: SlugWatchChanges is the Composio tool slug for Watch Drive Changes.
- `SlugWatchFile` = `"GOOGLEDRIVE_WATCH_FILE"`: SlugWatchFile is the Composio tool slug for Watch File for Changes.
- `SlugWriteSpreadsheetValues` = `"GOOGLEDRIVE_WRITE_SPREADSHEET_VALUES"`: SlugWriteSpreadsheetValues is the Composio tool slug for Write Spreadsheet Values.
- `Version` = `"0.2.1"`: Version is the semantic version of the google-drive-composio-sdk-go module.

### Variáveis e Erros

- `ErrIncompleteDownload`: ErrIncompleteDownload is returned by [Client.DownloadTo] when the upstream
- `ErrMissingResultField`: ErrMissingResultField is returned by high-level helpers when a tool execution
- `ErrOwnershipTransferRequiresOptIn`: ErrOwnershipTransferRequiresOptIn is returned by [Client.Share] when Role is
- `ErrProviderAPI`: ErrProviderAPI matches any [*ProviderError] returned when a Google Drive tool
- `ErrPublicShareRequiresOptIn`: ErrPublicShareRequiresOptIn is returned by [Client.Share] when Type is
- `ErrUnrecognizedResponse`: ErrUnrecognizedResponse is returned by high-level helpers when a tool

### Tipos

#### `type AddFileSharingPreferenceParams` (struct)

```go
type AddFileSharingPreferenceParams struct {
	// Role: Permission role to grant.
	Role string `json:"role"`
	// Type: Type of grantee for the permission.
	Type string `json:"type"`
	// Domain: Domain to grant permission to (e.g., 'example.com').
	Domain string `json:"domain,omitzero"`
	// FileID: Unique identifier of the file to update sharing settings for.
	FileID string `json:"file_id"`
	// EmailAddress: Email address of the user or group.
	EmailAddress string `json:"email_address,omitzero"`
	// TransferOwnership: Whether to transfer ownership to the specified user.
	TransferOwnership *bool `json:"transfer_ownership,omitzero"`
}
```

AddFileSharingPreferenceParams holds input parameters for [Client.AddFileSharingPreference] (GOOGLEDRIVE_ADD_FILE_SHARING_PREFERENCE).

**Campos:**

- `Role` (`string`) — tag ``json:"role"``: Role: Permission role to grant.
- `Type` (`string`) — tag ``json:"type"``: Type: Type of grantee for the permission.
- `Domain` (`string`) — tag ``json:"domain,omitzero"``: Domain: Domain to grant permission to (e.g., 'example.com').
- `FileID` (`string`) — tag ``json:"file_id"``: FileID: Unique identifier of the file to update sharing settings for.
- `EmailAddress` (`string`) — tag ``json:"email_address,omitzero"``: EmailAddress: Email address of the user or group.
- `TransferOwnership` (`*bool`) — tag ``json:"transfer_ownership,omitzero"``: TransferOwnership: Whether to transfer ownership to the specified user.

#### `type AddParentParams` (struct)

```go
type AddParentParams struct {
	// ID: The ID of the parent folder to add.
	ID string `json:"id"`
	// FileID: The ID of the file to add a parent folder to.
	FileID string `json:"fileId"`
	// SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supportsAllDrives,omitzero"`
	// SupportsTeamDrives: Deprecated: Use supportsAllDrives instead.
	SupportsTeamDrives *bool `json:"supportsTeamDrives,omitzero"`
	// EnforceSingleParent: Deprecated: Adding files to multiple folders is no longer supported.
	EnforceSingleParent *bool `json:"enforceSingleParent,omitzero"`
}
```

AddParentParams holds input parameters for [Client.AddParent] (GOOGLEDRIVE_ADD_PARENT).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The ID of the parent folder to add.
- `FileID` (`string`) — tag ``json:"fileId"``: FileID: The ID of the file to add a parent folder to.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supportsAllDrives,omitzero"``: SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
- `SupportsTeamDrives` (`*bool`) — tag ``json:"supportsTeamDrives,omitzero"``: SupportsTeamDrives: Deprecated: Use supportsAllDrives instead.
- `EnforceSingleParent` (`*bool`) — tag ``json:"enforceSingleParent,omitzero"``: EnforceSingleParent: Deprecated: Adding files to multiple folders is no longer supported.

#### `type AddPropertyParams` (struct)

```go
type AddPropertyParams struct {
	// Alt: Data format for response.
	Alt string `json:"alt,omitzero"`
	// Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
	Key string `json:"key,omitzero"`
	// Xgafv: V1 error format values.
	Xgafv string `json:"xgafv,omitzero"`
	// Fields: Selector specifying which fields to include in a partial response.
	Fields string `json:"fields,omitzero"`
	// FileID: The ID of the file.
	FileID string `json:"fileId"`
	// Callback: JSONP callback function name.
	Callback string `json:"callback,omitzero"`
	// QuotaUser: Available to use for quota purposes for server-side applications.
	QuotaUser string `json:"quotaUser,omitzero"`
	// UploadType: Legacy upload protocol for media (e.g.
	UploadType string `json:"uploadType,omitzero"`
	// Visibility: Property visibility values.
	Visibility string `json:"visibility,omitzero"`
	// OAuthToken: OAuth 2.0 token for the current user.
	OAuthToken string `json:"oauth_token,omitzero"`
	// PrettyPrint: Returns response with indentations and line breaks.
	PrettyPrint *bool `json:"prettyPrint,omitzero"`
	// AccessToken: OAuth access token.
	AccessToken string `json:"access_token,omitzero"`
	// PropertyKey: The key of this property.
	PropertyKey string `json:"property_key"`
	// PropertyValue: The value of this property.
	PropertyValue string `json:"property_value"`
	// UploadProtocol: Upload protocol for media (e.g.
	UploadProtocol string `json:"upload_protocol,omitzero"`
}
```

AddPropertyParams holds input parameters for [Client.AddProperty] (GOOGLEDRIVE_ADD_PROPERTY).

**Campos:**

- `Alt` (`string`) — tag ``json:"alt,omitzero"``: Alt: Data format for response.
- `Key` (`string`) — tag ``json:"key,omitzero"``: Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
- `Xgafv` (`string`) — tag ``json:"xgafv,omitzero"``: Xgafv: V1 error format values.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Selector specifying which fields to include in a partial response.
- `FileID` (`string`) — tag ``json:"fileId"``: FileID: The ID of the file.
- `Callback` (`string`) — tag ``json:"callback,omitzero"``: Callback: JSONP callback function name.
- `QuotaUser` (`string`) — tag ``json:"quotaUser,omitzero"``: QuotaUser: Available to use for quota purposes for server-side applications.
- `UploadType` (`string`) — tag ``json:"uploadType,omitzero"``: UploadType: Legacy upload protocol for media (e.g.
- `Visibility` (`string`) — tag ``json:"visibility,omitzero"``: Visibility: Property visibility values.
- `OAuthToken` (`string`) — tag ``json:"oauth_token,omitzero"``: OAuthToken: OAuth 2.0 token for the current user.
- `PrettyPrint` (`*bool`) — tag ``json:"prettyPrint,omitzero"``: PrettyPrint: Returns response with indentations and line breaks.
- `AccessToken` (`string`) — tag ``json:"access_token,omitzero"``: AccessToken: OAuth access token.
- `PropertyKey` (`string`) — tag ``json:"property_key"``: PropertyKey: The key of this property.
- `PropertyValue` (`string`) — tag ``json:"property_value"``: PropertyValue: The value of this property.
- `UploadProtocol` (`string`) — tag ``json:"upload_protocol,omitzero"``: UploadProtocol: Upload protocol for media (e.g.

#### `type BatchGetSpreadsheetValuesParams` (struct)

```go
type BatchGetSpreadsheetValuesParams struct {
	// Ranges: One or more explicit A1 or R1C1 ranges to read, in request order.
	Ranges []string `json:"ranges"`
	// SpreadsheetID: The Google Spreadsheet ID from its URL.
	SpreadsheetID string `json:"spreadsheet_id"`
	// MajorDimension: Whether returned values are organized by rows or columns.
	MajorDimension string `json:"major_dimension,omitzero"`
	// ValueRenderOption: How cell values are rendered in the response.
	ValueRenderOption string `json:"value_render_option,omitzero"`
	// DateTimeRenderOption: How dates, times, and durations are rendered when values are not formatted.
	DateTimeRenderOption string `json:"date_time_render_option,omitzero"`
}
```

BatchGetSpreadsheetValuesParams holds input parameters for [Client.BatchGetSpreadsheetValues] (GOOGLEDRIVE_BATCH_GET_SPREADSHEET_VALUES).

**Campos:**

- `Ranges` (`[]string`) — tag ``json:"ranges"``: Ranges: One or more explicit A1 or R1C1 ranges to read, in request order.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The Google Spreadsheet ID from its URL.
- `MajorDimension` (`string`) — tag ``json:"major_dimension,omitzero"``: MajorDimension: Whether returned values are organized by rows or columns.
- `ValueRenderOption` (`string`) — tag ``json:"value_render_option,omitzero"``: ValueRenderOption: How cell values are rendered in the response.
- `DateTimeRenderOption` (`string`) — tag ``json:"date_time_render_option,omitzero"``: DateTimeRenderOption: How dates, times, and durations are rendered when values are not formatted.

#### `type BatchUpdateSpreadsheetValuesParams` (struct)

```go
type BatchUpdateSpreadsheetValuesParams struct {
	// Data: The native Google Sheets value ranges to update in request order.
	Data []json.RawMessage `json:"data"`
	// SpreadsheetID: The spreadsheet ID from its Google Sheets URL, not its title.
	SpreadsheetID string `json:"spreadsheet_id"`
	// ValueInputOption: How Google Sheets interprets input values: RAW stores them unchanged; USER_ENTERED parses them as if entered in the Sheets UI.
	ValueInputOption string `json:"value_input_option"`
	// IncludeValuesInResponse: Whether each update result should include the values written by Google Sheets.
	IncludeValuesInResponse *bool `json:"include_values_in_response,omitzero"`
	// ResponseValueRenderOption: How returned values are rendered when include_values_in_response is true.
	ResponseValueRenderOption string `json:"response_value_render_option,omitzero"`
	// ResponseDateTimeRenderOption: How returned dates and times are rendered when values are unformatted.
	ResponseDateTimeRenderOption string `json:"response_date_time_render_option,omitzero"`
}
```

BatchUpdateSpreadsheetValuesParams holds input parameters for [Client.BatchUpdateSpreadsheetValues] (GOOGLEDRIVE_BATCH_UPDATE_SPREADSHEET_VALUES).

**Campos:**

- `Data` (`[]json.RawMessage`) — tag ``json:"data"``: Data: The native Google Sheets value ranges to update in request order.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The spreadsheet ID from its Google Sheets URL, not its title.
- `ValueInputOption` (`string`) — tag ``json:"value_input_option"``: ValueInputOption: How Google Sheets interprets input values: RAW stores them unchanged; USER_ENTERED parses them as if entered in the Sheets UI.
- `IncludeValuesInResponse` (`*bool`) — tag ``json:"include_values_in_response,omitzero"``: IncludeValuesInResponse: Whether each update result should include the values written by Google Sheets.
- `ResponseValueRenderOption` (`string`) — tag ``json:"response_value_render_option,omitzero"``: ResponseValueRenderOption: How returned values are rendered when include_values_in_response is true.
- `ResponseDateTimeRenderOption` (`string`) — tag ``json:"response_date_time_render_option,omitzero"``: ResponseDateTimeRenderOption: How returned dates and times are rendered when values are unformatted.

#### `type ClearSpreadsheetValuesParams` (struct)

```go
type ClearSpreadsheetValuesParams struct {
	// Range: The A1 or R1C1 notation of the single range whose values should be permanently cleared, such as 'Sheet1!A1:B10'.
	Range string `json:"range"`
	// SpreadsheetID: The ID of the Google Sheets spreadsheet containing the values to clear.
	SpreadsheetID string `json:"spreadsheet_id"`
}
```

ClearSpreadsheetValuesParams holds input parameters for [Client.ClearSpreadsheetValues] (GOOGLEDRIVE_CLEAR_SPREADSHEET_VALUES).

**Campos:**

- `Range` (`string`) — tag ``json:"range"``: Range: The A1 or R1C1 notation of the single range whose values should be permanently cleared, such as 'Sheet1!A1:B10'.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The ID of the Google Sheets spreadsheet containing the values to clear.

#### `type Client` (struct)

```go
type Client struct {
	// composio is the underlying Platform API v3.1 client.
	composio *composio.Client
	// version is the pinned Google Drive toolkit version.
	version string
	// connectedAccountID is the optional default connected account ID.
	connectedAccountID string
	// userID is the optional default Composio user ID.
	userID string
}
```

Client executes typed Google Drive toolkit actions through a parent
[*composio.Client]. It is safe for concurrent use.

**Construtores:**

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

- **Parâmetros:** `base *composio.Client`, `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClient constructs a typed Google Drive [Client] backed by base.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClientFromEnv creates a Composio connection via
[composio.NewClientFromEnv] (reading COMPOSIO_API_KEY and related Composio
environment variables) and returns a configured Google Drive [Client].

It also reads optional Google Drive defaults from
COMPOSIO_GOOGLEDRIVE_CONNECTED_ACCOUNT_ID, COMPOSIO_GOOGLEDRIVE_USER_ID, and
COMPOSIO_GOOGLEDRIVE_VERSION. Explicit [Option] values passed in opts take
precedence over environment variables.

**Métodos:**

```go
func (c *Client) AddFileSharingPreference(ctx context.Context, in AddFileSharingPreferenceParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AddFileSharingPreferenceParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AddFileSharingPreference executes GOOGLEDRIVE_ADD_FILE_SHARING_PREFERENCE (Add file sharing preference (Deprecated)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Google Drive toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) AddParent(ctx context.Context, in AddParentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AddParentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AddParent executes GOOGLEDRIVE_ADD_PARENT (Insert File Parent (v2)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) AddProperty(ctx context.Context, in AddPropertyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AddPropertyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AddProperty executes GOOGLEDRIVE_ADD_PROPERTY (Insert Property (v2 API)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) BatchGetSpreadsheetValues(ctx context.Context, in BatchGetSpreadsheetValuesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in BatchGetSpreadsheetValuesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

BatchGetSpreadsheetValues executes GOOGLEDRIVE_BATCH_GET_SPREADSHEET_VALUES (Batch Get Spreadsheet Values).

```go
func (c *Client) BatchUpdateSpreadsheetValues(ctx context.Context, in BatchUpdateSpreadsheetValuesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in BatchUpdateSpreadsheetValuesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

BatchUpdateSpreadsheetValues executes GOOGLEDRIVE_BATCH_UPDATE_SPREADSHEET_VALUES (Batch Update Spreadsheet Values).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ClearSpreadsheetValues(ctx context.Context, in ClearSpreadsheetValuesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ClearSpreadsheetValuesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ClearSpreadsheetValues executes GOOGLEDRIVE_CLEAR_SPREADSHEET_VALUES (Clear Spreadsheet Values).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CopyFile(ctx context.Context, in CopyFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CopyFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CopyFile executes GOOGLEDRIVE_COPY_FILE (Copy file (Deprecated)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Google Drive toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) CopyFileAdvanced(ctx context.Context, in CopyFileAdvancedParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CopyFileAdvancedParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CopyFileAdvanced executes GOOGLEDRIVE_COPY_FILE_ADVANCED (Copy file with advanced options).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateComment(ctx context.Context, in CreateCommentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateCommentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateComment executes GOOGLEDRIVE_CREATE_COMMENT (Create Comment).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateDrive(ctx context.Context, in CreateDriveParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateDriveParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateDrive executes GOOGLEDRIVE_CREATE_DRIVE (Create Shared Drive).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateFile(ctx context.Context, in CreateFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateFile executes GOOGLEDRIVE_CREATE_FILE (Create File or Folder).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateFileFromText(ctx context.Context, in CreateFileFromTextParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateFileFromTextParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateFileFromText executes GOOGLEDRIVE_CREATE_FILE_FROM_TEXT (Create a File from Text).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateFolder(ctx context.Context, in CreateFolderParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateFolderParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateFolder executes GOOGLEDRIVE_CREATE_FOLDER (Create a folder).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreatePermission(ctx context.Context, in CreatePermissionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreatePermissionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreatePermission executes GOOGLEDRIVE_CREATE_PERMISSION (Create Permission).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreatePermissionsBatch(ctx context.Context, in CreatePermissionsBatchParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreatePermissionsBatchParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreatePermissionsBatch executes GOOGLEDRIVE_CREATE_PERMISSIONS_BATCH (Create Permissions Batch).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateReply(ctx context.Context, in CreateReplyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateReplyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateReply executes GOOGLEDRIVE_CREATE_REPLY (Create Reply).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateShortcut(ctx context.Context, in CreateShortcutParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateShortcutParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateShortcut executes GOOGLEDRIVE_CREATE_SHORTCUT_TO_FILE (Create Shortcut to File/Folder).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateTeamDrive(ctx context.Context, in CreateTeamDriveParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateTeamDriveParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateTeamDrive executes GOOGLEDRIVE_CREATE_TEAM_DRIVE (Create Team Drive (Deprecated)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Google Drive toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) DeleteChild(ctx context.Context, in DeleteChildParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteChildParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteChild executes GOOGLEDRIVE_DELETE_CHILD (Delete Child (v2)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) DeleteComment(ctx context.Context, in DeleteCommentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteCommentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteComment executes GOOGLEDRIVE_DELETE_COMMENT (Delete Comment).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteDrive(ctx context.Context, in DeleteDriveParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteDriveParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteDrive executes GOOGLEDRIVE_DELETE_DRIVE (Delete Shared Drive).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteFile(ctx context.Context, in DeleteFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteFile executes GOOGLEDRIVE_DELETE_FILE (Delete file).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

Deprecated: Marked deprecated in the Composio Google Drive toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) DeleteFileOrFolder(ctx context.Context, in DeleteFileOrFolderParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteFileOrFolderParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteFileOrFolder executes GOOGLEDRIVE_GOOGLE_DRIVE_DELETE_FOLDER_OR_FILE_ACTION (Delete folder or file).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteParent(ctx context.Context, in DeleteParentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteParentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteParent executes GOOGLEDRIVE_DELETE_PARENT (Delete Parent (v2)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) DeletePermission(ctx context.Context, in DeletePermissionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeletePermissionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeletePermission executes GOOGLEDRIVE_DELETE_PERMISSION (Delete Permission).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) DeleteProperty(ctx context.Context, in DeletePropertyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeletePropertyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteProperty executes GOOGLEDRIVE_DELETE_PROPERTY (Delete Property (v2 API)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) DeleteReply(ctx context.Context, in DeleteReplyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteReplyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteReply executes GOOGLEDRIVE_DELETE_REPLY (Delete Reply).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteRevision(ctx context.Context, in DeleteRevisionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteRevisionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteRevision executes GOOGLEDRIVE_DELETE_REVISION (Delete Revision).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteTeamDrive(ctx context.Context, in DeleteTeamDriveParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteTeamDriveParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteTeamDrive executes GOOGLEDRIVE_DELETE_TEAM_DRIVE (Delete Team Drive (Deprecated)).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

Deprecated: Marked deprecated in the Composio Google Drive toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) Download(ctx context.Context, req DownloadRequest) (DownloadResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req DownloadRequest`
- **Retornos:** `DownloadResult`, `error`

Download retrieves the download reference or inline content for a Google
Drive file. When req.ExportMIMEType is non-empty, it calls
GOOGLEDRIVE_EXPORT_GOOGLE_WORKSPACE_FILE; otherwise it calls
GOOGLEDRIVE_DOWNLOAD_FILE.

Inline content is preserved verbatim without trimming leading or trailing
whitespace. When the response explicitly indicates base64 encoding, Download
decodes it; otherwise the raw string bytes are returned as-is. An empty
content string with the content key present represents a valid 0-byte file.

```go
func (c *Client) DownloadFile(ctx context.Context, in DownloadFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DownloadFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DownloadFile executes GOOGLEDRIVE_DOWNLOAD_FILE (Download a file from Google Drive).

```go
func (c *Client) DownloadFileOperation(ctx context.Context, in DownloadFileOperationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DownloadFileOperationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DownloadFileOperation executes GOOGLEDRIVE_DOWNLOAD_FILE_OPERATION (Download file via operation).

```go
func (c *Client) DownloadFileRevision(ctx context.Context, in DownloadFileRevisionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DownloadFileRevisionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DownloadFileRevision executes GOOGLEDRIVE_DOWNLOAD_FILE_REVISION (Download File Revision).

```go
func (c *Client) DownloadFileV2(ctx context.Context, in DownloadFileV2Params) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DownloadFileV2Params`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DownloadFileV2 executes GOOGLEDRIVE_DOWNLOAD_FILE2 (Download file content (Deprecated)).

Deprecated: Marked deprecated in the Composio Google Drive toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) DownloadTo(ctx context.Context, req DownloadRequest, w io.Writer) (DownloadResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req DownloadRequest`, `w io.Writer`
- **Retornos:** `DownloadResult`, `error`

DownloadTo downloads a Google Drive file and streams its bytes into w.

When Composio returns a signed URL, DownloadTo requires https (allowing http
only for local loopback test hosts), sends no Composio API keys or custom
headers, refuses HTTP redirects, enforces an inactivity timeout covering
connection, response headers, and network reads (excluding time spent writing
to w), returns [ErrIncompleteDownload] on truncated bodies, returns
[io.ErrShortWrite] on short destination writes, and never exposes the signed
URL in errors.

```go
func (c *Client) EditFile(ctx context.Context, in EditFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in EditFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

EditFile executes GOOGLEDRIVE_EDIT_FILE (Edit File).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) EmptyTrash(ctx context.Context, in EmptyTrashParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in EmptyTrashParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

EmptyTrash executes GOOGLEDRIVE_EMPTY_TRASH (Empty Trash).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) ExportWorkspaceFile(ctx context.Context, in ExportWorkspaceFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ExportWorkspaceFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ExportWorkspaceFile executes GOOGLEDRIVE_EXPORT_GOOGLE_WORKSPACE_FILE (Export Google Workspace file).

```go
func (c *Client) FindFile(ctx context.Context, in FindFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FindFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

FindFile executes GOOGLEDRIVE_FIND_FILE (Find file).

```go
func (c *Client) FindFolder(ctx context.Context, in FindFolderParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FindFolderParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

FindFolder executes GOOGLEDRIVE_FIND_FOLDER (Find folder).

```go
func (c *Client) GenerateIDs(ctx context.Context, in GenerateIDsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GenerateIDsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GenerateIDs executes GOOGLEDRIVE_GENERATE_IDS (Generate File IDs).

```go
func (c *Client) GetAbout(ctx context.Context, in GetAboutParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAboutParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAbout executes GOOGLEDRIVE_GET_ABOUT (Get about).

```go
func (c *Client) GetApp(ctx context.Context, in GetAppParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAppParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetApp executes GOOGLEDRIVE_GET_APP (Get App).

```go
func (c *Client) GetChange(ctx context.Context, in GetChangeParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetChangeParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetChange executes GOOGLEDRIVE_GET_CHANGE (Get Change (v2 - Deprecated)).

Deprecated: Marked deprecated in the Composio Google Drive toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) GetChangesStartPageToken(ctx context.Context, in GetChangesStartPageTokenParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetChangesStartPageTokenParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetChangesStartPageToken executes GOOGLEDRIVE_GET_CHANGES_START_PAGE_TOKEN (Get Changes Start Page Token).

```go
func (c *Client) GetChild(ctx context.Context, in GetChildParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetChildParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetChild executes GOOGLEDRIVE_GET_CHILD (Get Child Reference (v2)).

```go
func (c *Client) GetComment(ctx context.Context, in GetCommentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetCommentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetComment executes GOOGLEDRIVE_GET_COMMENT (Get Comment).

```go
func (c *Client) GetDocument(ctx context.Context, in GetDocumentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetDocumentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetDocument executes GOOGLEDRIVE_GET_DOCUMENT (Get Document).

```go
func (c *Client) GetDrive(ctx context.Context, in GetDriveParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetDriveParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetDrive executes GOOGLEDRIVE_GET_DRIVE (Get Shared Drive).

```go
func (c *Client) GetFileMetadata(ctx context.Context, in GetFileMetadataParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetFileMetadataParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetFileMetadata executes GOOGLEDRIVE_GET_FILE_METADATA (Get File Metadata).

```go
func (c *Client) GetFileProperty(ctx context.Context, in GetFilePropertyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetFilePropertyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetFileProperty executes GOOGLEDRIVE_GET_FILE_PROPERTY (Get Property (v2)).

```go
func (c *Client) GetFileV2(ctx context.Context, in GetFileV2Params) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetFileV2Params`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetFileV2 executes GOOGLEDRIVE_GET_FILE_V2 (Get File (v2 API) (Deprecated)).

Deprecated: Marked deprecated in the Composio Google Drive toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) GetForm(ctx context.Context, in GetFormParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetFormParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetForm executes GOOGLEDRIVE_GET_FORM (Get Google Form).

```go
func (c *Client) GetParent(ctx context.Context, in GetParentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetParentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetParent executes GOOGLEDRIVE_GET_PARENT (Get Parent Reference (v2)).

```go
func (c *Client) GetPermission(ctx context.Context, in GetPermissionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPermissionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPermission executes GOOGLEDRIVE_GET_PERMISSION (Get Permission).

```go
func (c *Client) GetPermissionIDForEmail(ctx context.Context, in GetPermissionIDForEmailParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPermissionIDForEmailParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPermissionIDForEmail executes GOOGLEDRIVE_GET_PERMISSION_ID_FOR_EMAIL (Get Permission ID for Email).

```go
func (c *Client) GetPresentation(ctx context.Context, in GetPresentationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPresentationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPresentation executes GOOGLEDRIVE_GET_PRESENTATION (Get Google Slides Presentation).

```go
func (c *Client) GetPresentationPageThumbnail(ctx context.Context, in GetPresentationPageThumbnailParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPresentationPageThumbnailParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPresentationPageThumbnail executes GOOGLEDRIVE_GET_PRESENTATION_PAGE_THUMBNAIL (Get Presentation Page Thumbnail).

```go
func (c *Client) GetReply(ctx context.Context, in GetReplyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetReplyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetReply executes GOOGLEDRIVE_GET_REPLY (Get Reply).

```go
func (c *Client) GetRevision(ctx context.Context, in GetRevisionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetRevisionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetRevision executes GOOGLEDRIVE_GET_REVISION (Get Revision).

```go
func (c *Client) GetSpreadsheet(ctx context.Context, in GetSpreadsheetParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetSpreadsheetParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetSpreadsheet executes GOOGLEDRIVE_GET_SPREADSHEET (Get Spreadsheet).

```go
func (c *Client) GetSpreadsheetValues(ctx context.Context, in GetSpreadsheetValuesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetSpreadsheetValuesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetSpreadsheetValues executes GOOGLEDRIVE_GET_SPREADSHEET_VALUES (Get Spreadsheet Values).

```go
func (c *Client) GetTeamDrive(ctx context.Context, in GetTeamDriveParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetTeamDriveParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetTeamDrive executes GOOGLEDRIVE_GET_TEAM_DRIVE (Get Team Drive (Deprecated)).

Deprecated: Marked deprecated in the Composio Google Drive toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) HideDrive(ctx context.Context, in HideDriveParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in HideDriveParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

HideDrive executes GOOGLEDRIVE_HIDE_DRIVE (Hide Shared Drive).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) InsertChild(ctx context.Context, in InsertChildParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in InsertChildParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

InsertChild executes GOOGLEDRIVE_INSERT_CHILD (Insert Child Into Folder (v2)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ListAccessProposals(ctx context.Context, in ListAccessProposalsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAccessProposalsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAccessProposals executes GOOGLEDRIVE_LIST_ACCESS_PROPOSALS (List Access Proposals).

```go
func (c *Client) ListApprovals(ctx context.Context, in ListApprovalsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListApprovalsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListApprovals executes GOOGLEDRIVE_LIST_APPROVALS (List Approvals).

```go
func (c *Client) ListChanges(ctx context.Context, in ListChangesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListChangesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListChanges executes GOOGLEDRIVE_LIST_CHANGES (List Changes).

```go
func (c *Client) ListChildrenV2(ctx context.Context, in ListChildrenV2Params) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListChildrenV2Params`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListChildrenV2 executes GOOGLEDRIVE_LIST_CHILDREN_V2 (List Folder Children (v2)).

```go
func (c *Client) ListComments(ctx context.Context, in ListCommentsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListCommentsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListComments executes GOOGLEDRIVE_LIST_COMMENTS (List Comments).

```go
func (c *Client) ListFileLabels(ctx context.Context, in ListFileLabelsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListFileLabelsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListFileLabels executes GOOGLEDRIVE_LIST_FILE_LABELS (List File Labels).

```go
func (c *Client) ListFileProperties(ctx context.Context, in ListFilePropertiesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListFilePropertiesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListFileProperties executes GOOGLEDRIVE_LIST_FILE_PROPERTIES (List Properties (v2 API)).

```go
func (c *Client) ListFiles(ctx context.Context, in ListFilesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListFilesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListFiles executes GOOGLEDRIVE_LIST_FILES (List Files and Folders (Deprecated)).

Deprecated: Marked deprecated in the Composio Google Drive toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) ListFormResponses(ctx context.Context, in ListFormResponsesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListFormResponsesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListFormResponses executes GOOGLEDRIVE_LIST_FORM_RESPONSES (List Google Form Responses).

```go
func (c *Client) ListLabelDefinitions(ctx context.Context, in ListLabelDefinitionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListLabelDefinitionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListLabelDefinitions executes GOOGLEDRIVE_LIST_LABEL_DEFINITIONS (List Label Definitions).

```go
func (c *Client) ListPermissions(ctx context.Context, in ListPermissionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPermissionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPermissions executes GOOGLEDRIVE_LIST_PERMISSIONS (List Permissions).

```go
func (c *Client) ListReplies(ctx context.Context, in ListRepliesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListRepliesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListReplies executes GOOGLEDRIVE_LIST_REPLIES (List Replies to Comment).

```go
func (c *Client) ListRevisions(ctx context.Context, in ListRevisionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListRevisionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListRevisions executes GOOGLEDRIVE_LIST_REVISIONS (List File Revisions).

```go
func (c *Client) ListSharedDrives(ctx context.Context, in ListSharedDrivesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListSharedDrivesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListSharedDrives executes GOOGLEDRIVE_LIST_SHARED_DRIVES (List Shared Drives).

```go
func (c *Client) ListTeamDrives(ctx context.Context, in ListTeamDrivesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListTeamDrivesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListTeamDrives executes GOOGLEDRIVE_LIST_TEAM_DRIVES (List Team Drives (Deprecated)).

Deprecated: Marked deprecated in the Composio Google Drive toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) MakeFolder(ctx context.Context, req MakeFolderRequest) (MakeFolderResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req MakeFolderRequest`
- **Retornos:** `MakeFolderResult`, `error`

MakeFolder creates a Google Drive folder via GOOGLEDRIVE_CREATE_FOLDER and
returns its ID and metadata.

This write operation is never retried automatically.

```go
func (c *Client) ModifyFileLabels(ctx context.Context, in ModifyFileLabelsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ModifyFileLabelsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ModifyFileLabels executes GOOGLEDRIVE_MODIFY_FILE_LABELS (Modify File Labels).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) MoveFile(ctx context.Context, in MoveFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in MoveFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

MoveFile executes GOOGLEDRIVE_MOVE_FILE (Move File).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ParseFile(ctx context.Context, in ParseFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ParseFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ParseFile executes GOOGLEDRIVE_PARSE_FILE (Export or download a file).

Deprecated: Marked deprecated in the Composio Google Drive toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) PatchPermission(ctx context.Context, in PatchPermissionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PatchPermissionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

PatchPermission executes GOOGLEDRIVE_PATCH_PERMISSION (Patch Permission).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) PatchProperty(ctx context.Context, in PatchPropertyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PatchPropertyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

PatchProperty executes GOOGLEDRIVE_PATCH_PROPERTY (Patch Property (v2 API)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ReadSpreadsheetValues(ctx context.Context, in ReadSpreadsheetValuesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ReadSpreadsheetValuesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ReadSpreadsheetValues executes GOOGLEDRIVE_READ_SPREADSHEET_VALUES (Read Spreadsheet Values).

```go
func (c *Client) ResumableUpload(ctx context.Context, in ResumableUploadParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ResumableUploadParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ResumableUpload executes GOOGLEDRIVE_RESUMABLE_UPLOAD (Resumable Upload).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) Search(ctx context.Context, req SearchRequest) (SearchResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req SearchRequest`
- **Retornos:** `SearchResult`, `error`

Search searches Google Drive files and folders via GOOGLEDRIVE_FIND_FILE and
decodes recognized file fields while preserving the raw JSON response.

If the response shape is unrecognized or a list entry cannot be decoded as a
JSON object, Search returns [ErrUnrecognizedResponse] along with LogID and
Raw.

```go
func (c *Client) Share(ctx context.Context, req ShareRequest) (ShareResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req ShareRequest`
- **Retornos:** `ShareResult`, `error`

Share grants access to a Google Drive file or folder via
GOOGLEDRIVE_CREATE_PERMISSION.

Public sharing (Type="anyone") is refused unless AllowPublic is true
([ErrPublicShareRequiresOptIn]). Ownership transfer (Role="owner") is refused
unless AllowOwnershipTransfer is true ([ErrOwnershipTransferRequiresOptIn]).
This write operation is never retried automatically.

```go
func (c *Client) StopWatchChannel(ctx context.Context, in StopWatchChannelParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in StopWatchChannelParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

StopWatchChannel executes GOOGLEDRIVE_STOP_WATCH_CHANNEL (Stop Watch Channel).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) TrashFile(ctx context.Context, in TrashFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in TrashFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

TrashFile executes GOOGLEDRIVE_TRASH_FILE (Trash File).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UnhideDrive(ctx context.Context, in UnhideDriveParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UnhideDriveParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UnhideDrive executes GOOGLEDRIVE_UNHIDE_DRIVE (Unhide Shared Drive).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UntrashFile(ctx context.Context, in UntrashFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UntrashFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UntrashFile executes GOOGLEDRIVE_UNTRASH_FILE (Untrash File).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateComment(ctx context.Context, in UpdateCommentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateCommentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateComment executes GOOGLEDRIVE_UPDATE_COMMENT (Update Comment).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateDrive(ctx context.Context, in UpdateDriveParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateDriveParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateDrive executes GOOGLEDRIVE_UPDATE_DRIVE (Update Shared Drive).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateFileMetadataPatch(ctx context.Context, in UpdateFileMetadataPatchParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateFileMetadataPatchParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateFileMetadataPatch executes GOOGLEDRIVE_UPDATE_FILE_METADATA_PATCH (Update File Metadata (PATCH v2)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateFileProperty(ctx context.Context, in UpdateFilePropertyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateFilePropertyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateFileProperty executes GOOGLEDRIVE_UPDATE_FILE_PROPERTY (Update Property (v2 API)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateFilePut(ctx context.Context, in UpdateFilePutParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateFilePutParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateFilePut executes GOOGLEDRIVE_UPDATE_FILE_PUT (Update File (Metadata)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateFileRevisionMetadata(ctx context.Context, in UpdateFileRevisionMetadataParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateFileRevisionMetadataParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateFileRevisionMetadata executes GOOGLEDRIVE_UPDATE_FILE_REVISION_METADATA (Update File Revision Metadata).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdatePermission(ctx context.Context, in UpdatePermissionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdatePermissionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdatePermission executes GOOGLEDRIVE_UPDATE_PERMISSION (Update Permission).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateReply(ctx context.Context, in UpdateReplyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateReplyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateReply executes GOOGLEDRIVE_UPDATE_REPLY (Update Reply).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateSpreadsheetValues(ctx context.Context, in UpdateSpreadsheetValuesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateSpreadsheetValuesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateSpreadsheetValues executes GOOGLEDRIVE_UPDATE_SPREADSHEET_VALUES (Update Spreadsheet Values).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateTeamDrive(ctx context.Context, in UpdateTeamDriveParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateTeamDriveParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateTeamDrive executes GOOGLEDRIVE_UPDATE_TEAM_DRIVE (Update Team Drive (Deprecated)).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

Deprecated: Marked deprecated in the Composio Google Drive toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) UploadFile(ctx context.Context, in UploadFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UploadFile executes GOOGLEDRIVE_UPLOAD_FILE (Upload File).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UploadFromURL(ctx context.Context, in UploadFromURLParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadFromURLParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UploadFromURL executes GOOGLEDRIVE_UPLOAD_FROM_URL (Upload File from URL to Drive).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UploadStream(ctx context.Context, req UploadStreamRequest) (UploadStreamResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req UploadStreamRequest`
- **Retornos:** `UploadStreamResult`, `error`

UploadStream uploads Body to Composio storage without holding the entire file
in memory and then creates the file in Google Drive via
GOOGLEDRIVE_UPLOAD_FILE (or GOOGLEDRIVE_RESUMABLE_UPLOAD when Resumable is
true or the payload size exceeds [MaxSimpleUploadBytes]).

This write operation is never retried automatically.

```go
func (c *Client) UploadUpdateFile(ctx context.Context, in UploadUpdateFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadUpdateFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UploadUpdateFile executes GOOGLEDRIVE_UPLOAD_UPDATE_FILE (Upload/Update File Content).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) Version() string
```

- **Retornos:** `string`

Version returns the active pinned Google Drive toolkit version.

```go
func (c *Client) WatchChanges(ctx context.Context, in WatchChangesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in WatchChangesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

WatchChanges executes GOOGLEDRIVE_WATCH_CHANGES (Watch Drive Changes).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) WatchFile(ctx context.Context, in WatchFileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in WatchFileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

WatchFile executes GOOGLEDRIVE_WATCH_FILE (Watch File for Changes).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) WriteSpreadsheetValues(ctx context.Context, in WriteSpreadsheetValuesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in WriteSpreadsheetValuesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

WriteSpreadsheetValues executes GOOGLEDRIVE_WRITE_SPREADSHEET_VALUES (Write Spreadsheet Values).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

#### `type CopyFileAdvancedParams` (struct)

```go
type CopyFileAdvancedParams struct {
	// Alt: Data format for response.
	Alt string `json:"alt,omitzero"`
	// Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
	Key string `json:"key,omitzero"`
	// Name: The name of the copied file.
	Name string `json:"name,omitzero"`
	// Xgafv: V1 error format options.
	Xgafv string `json:"xgafv,omitzero"`
	// Fields: Selector specifying which fields to include in a partial response.
	Fields string `json:"fields,omitzero"`
	// FileID: The ID of the file to copy.
	FileID string `json:"fileId"`
	// Parents: The IDs of the parent folders which contain the file.
	Parents []string `json:"parents,omitzero"`
	// Starred: Whether the user has starred the file.
	Starred *bool `json:"starred,omitzero"`
	// Trashed: Whether the file has been trashed.
	Trashed *bool `json:"trashed,omitzero"`
	// Callback: JSONP callback parameter.
	Callback string `json:"callback,omitzero"`
	// MIMEType: The MIME type of the file.
	MIMEType string `json:"mimeType,omitzero"`
	// QuotaUser: Available to use for quota purposes for server-side applications.
	QuotaUser string `json:"quotaUser,omitzero"`
	// Properties: A collection of arbitrary key-value pairs which are visible to all apps.
	Properties json.RawMessage `json:"properties,omitzero"`
	// UploadType: Legacy upload protocol for media (e.g.
	UploadType string `json:"uploadType,omitzero"`
	// CreatedTime: The time at which the file was created (RFC 3339 date-time).
	CreatedTime string `json:"createdTime,omitzero"`
	// Description: A short description of the copied file.
	Description string `json:"description,omitzero"`
	// OAuthToken: OAuth 2.0 token for the current user.
	OAuthToken string `json:"oauth_token,omitzero"`
	// OcrLanguage: A language hint for OCR processing during image import (ISO 639-1 code).
	OcrLanguage string `json:"ocrLanguage,omitzero"`
	// PrettyPrint: Returns response with indentations and line breaks for improved readability.
	PrettyPrint *bool `json:"prettyPrint,omitzero"`
	// AccessToken: OAuth access token.
	AccessToken string `json:"access_token,omitzero"`
	// ModifiedTime: The last time the file was modified by anyone (RFC 3339 date-time).
	ModifiedTime string `json:"modifiedTime,omitzero"`
	// AppProperties: A collection of arbitrary key-value pairs which are private to the requesting app.
	AppProperties json.RawMessage `json:"appProperties,omitzero"`
	// IncludeLabels: A comma-separated list of IDs of labels to include in the labelInfo part of the response.
	IncludeLabels string `json:"includeLabels,omitzero"`
	// FolderColorRGB: The color for a folder or a shortcut to a folder as an RGB hex string.
	FolderColorRGB string `json:"folderColorRgb,omitzero"`
	// UploadProtocol: Upload protocol for media (e.g.
	UploadProtocol string `json:"upload_protocol,omitzero"`
	// WritersCanShare: Whether users with only writer permission can modify the file's permissions.
	WritersCanShare *bool `json:"writersCanShare,omitzero"`
	// SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supportsAllDrives,omitzero"`
	// SupportsTeamDrives: Deprecated: Use supportsAllDrives instead.
	SupportsTeamDrives *bool `json:"supportsTeamDrives,omitzero"`
	// EnforceSingleParent: Deprecated. Copying files into multiple folders is no longer supported. Use shortcuts instead.
	EnforceSingleParent *bool `json:"enforceSingleParent,omitzero"`
	// KeepRevisionForever: Whether to set the 'keepForever' field in the new head revision.
	KeepRevisionForever *bool `json:"keepRevisionForever,omitzero"`
	// IgnoreDefaultVisibility: Whether to ignore the domain's default visibility settings for the created file.
	IgnoreDefaultVisibility *bool `json:"ignoreDefaultVisibility,omitzero"`
	// IncludePermissionsForView: Specifies which additional view's permissions to include in the response.
	IncludePermissionsForView string `json:"includePermissionsForView,omitzero"`
	// CopyRequiresWriterPermission: Whether the options to copy, print, or download this file should be disabled for readers and commenters.
	CopyRequiresWriterPermission *bool `json:"copyRequiresWriterPermission,omitzero"`
}
```

CopyFileAdvancedParams holds input parameters for [Client.CopyFileAdvanced] (GOOGLEDRIVE_COPY_FILE_ADVANCED).

**Campos:**

- `Alt` (`string`) — tag ``json:"alt,omitzero"``: Alt: Data format for response.
- `Key` (`string`) — tag ``json:"key,omitzero"``: Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: The name of the copied file.
- `Xgafv` (`string`) — tag ``json:"xgafv,omitzero"``: Xgafv: V1 error format options.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Selector specifying which fields to include in a partial response.
- `FileID` (`string`) — tag ``json:"fileId"``: FileID: The ID of the file to copy.
- `Parents` (`[]string`) — tag ``json:"parents,omitzero"``: Parents: The IDs of the parent folders which contain the file.
- `Starred` (`*bool`) — tag ``json:"starred,omitzero"``: Starred: Whether the user has starred the file.
- `Trashed` (`*bool`) — tag ``json:"trashed,omitzero"``: Trashed: Whether the file has been trashed.
- `Callback` (`string`) — tag ``json:"callback,omitzero"``: Callback: JSONP callback parameter.
- `MIMEType` (`string`) — tag ``json:"mimeType,omitzero"``: MIMEType: The MIME type of the file.
- `QuotaUser` (`string`) — tag ``json:"quotaUser,omitzero"``: QuotaUser: Available to use for quota purposes for server-side applications.
- `Properties` (`json.RawMessage`) — tag ``json:"properties,omitzero"``: Properties: A collection of arbitrary key-value pairs which are visible to all apps.
- `UploadType` (`string`) — tag ``json:"uploadType,omitzero"``: UploadType: Legacy upload protocol for media (e.g.
- `CreatedTime` (`string`) — tag ``json:"createdTime,omitzero"``: CreatedTime: The time at which the file was created (RFC 3339 date-time).
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: A short description of the copied file.
- `OAuthToken` (`string`) — tag ``json:"oauth_token,omitzero"``: OAuthToken: OAuth 2.0 token for the current user.
- `OcrLanguage` (`string`) — tag ``json:"ocrLanguage,omitzero"``: OcrLanguage: A language hint for OCR processing during image import (ISO 639-1 code).
- `PrettyPrint` (`*bool`) — tag ``json:"prettyPrint,omitzero"``: PrettyPrint: Returns response with indentations and line breaks for improved readability.
- `AccessToken` (`string`) — tag ``json:"access_token,omitzero"``: AccessToken: OAuth access token.
- `ModifiedTime` (`string`) — tag ``json:"modifiedTime,omitzero"``: ModifiedTime: The last time the file was modified by anyone (RFC 3339 date-time).
- `AppProperties` (`json.RawMessage`) — tag ``json:"appProperties,omitzero"``: AppProperties: A collection of arbitrary key-value pairs which are private to the requesting app.
- `IncludeLabels` (`string`) — tag ``json:"includeLabels,omitzero"``: IncludeLabels: A comma-separated list of IDs of labels to include in the labelInfo part of the response.
- `FolderColorRGB` (`string`) — tag ``json:"folderColorRgb,omitzero"``: FolderColorRGB: The color for a folder or a shortcut to a folder as an RGB hex string.
- `UploadProtocol` (`string`) — tag ``json:"upload_protocol,omitzero"``: UploadProtocol: Upload protocol for media (e.g.
- `WritersCanShare` (`*bool`) — tag ``json:"writersCanShare,omitzero"``: WritersCanShare: Whether users with only writer permission can modify the file's permissions.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supportsAllDrives,omitzero"``: SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
- `SupportsTeamDrives` (`*bool`) — tag ``json:"supportsTeamDrives,omitzero"``: SupportsTeamDrives: Deprecated: Use supportsAllDrives instead.
- `EnforceSingleParent` (`*bool`) — tag ``json:"enforceSingleParent,omitzero"``: EnforceSingleParent: Deprecated. Copying files into multiple folders is no longer supported. Use shortcuts instead.
- `KeepRevisionForever` (`*bool`) — tag ``json:"keepRevisionForever,omitzero"``: KeepRevisionForever: Whether to set the 'keepForever' field in the new head revision.
- `IgnoreDefaultVisibility` (`*bool`) — tag ``json:"ignoreDefaultVisibility,omitzero"``: IgnoreDefaultVisibility: Whether to ignore the domain's default visibility settings for the created file.
- `IncludePermissionsForView` (`string`) — tag ``json:"includePermissionsForView,omitzero"``: IncludePermissionsForView: Specifies which additional view's permissions to include in the response.
- `CopyRequiresWriterPermission` (`*bool`) — tag ``json:"copyRequiresWriterPermission,omitzero"``: CopyRequiresWriterPermission: Whether the options to copy, print, or download this file should be disabled for readers and commenters.

#### `type CopyFileParams` (struct)

```go
type CopyFileParams struct {
	// FileID: The unique identifier for the file on Google Drive that you want to copy.
	FileID string `json:"file_id"`
	// NewTitle: The title to assign to the new copy of the file.
	NewTitle string `json:"new_title,omitzero"`
}
```

CopyFileParams holds input parameters for [Client.CopyFile] (GOOGLEDRIVE_COPY_FILE).

**Campos:**

- `FileID` (`string`) — tag ``json:"file_id"``: FileID: The unique identifier for the file on Google Drive that you want to copy.
- `NewTitle` (`string`) — tag ``json:"new_title,omitzero"``: NewTitle: The title to assign to the new copy of the file.

#### `type CreateCommentParams` (struct)

```go
type CreateCommentParams struct {
	// Anchor: A JSON string defining the region of the document to which the comment is anchored.
	Anchor string `json:"anchor,omitzero"`
	// Content: The plain text content of the comment.
	Content string `json:"content"`
	// FileID: The ID of the file.
	FileID string `json:"file_id"`
	// QuotedFileContentValue: The quoted content itself.
	QuotedFileContentValue string `json:"quoted_file_content_value,omitzero"`
	// QuotedFileContentMIMEType: The MIME type of the quoted content.
	QuotedFileContentMIMEType string `json:"quoted_file_content_mime_type,omitzero"`
}
```

CreateCommentParams holds input parameters for [Client.CreateComment] (GOOGLEDRIVE_CREATE_COMMENT).

**Campos:**

- `Anchor` (`string`) — tag ``json:"anchor,omitzero"``: Anchor: A JSON string defining the region of the document to which the comment is anchored.
- `Content` (`string`) — tag ``json:"content"``: Content: The plain text content of the comment.
- `FileID` (`string`) — tag ``json:"file_id"``: FileID: The ID of the file.
- `QuotedFileContentValue` (`string`) — tag ``json:"quoted_file_content_value,omitzero"``: QuotedFileContentValue: The quoted content itself.
- `QuotedFileContentMIMEType` (`string`) — tag ``json:"quoted_file_content_mime_type,omitzero"``: QuotedFileContentMIMEType: The MIME type of the quoted content.

#### `type CreateDriveParams` (struct)

```go
type CreateDriveParams struct {
	// Name: The name of this shared drive.
	Name string `json:"name"`
	// Hidden: Whether the shared drive is hidden from default view.
	Hidden *bool `json:"hidden,omitzero"`
	// ThemeID: The ID of the theme from which the background image and color will be set.
	ThemeID string `json:"themeId,omitzero"`
	// ColorRGB: The color of this shared drive as an RGB hex string.
	ColorRGB string `json:"colorRgb,omitzero"`
	// RequestID: Optional. An ID for idempotent creation of a shared drive. If not provided, a UUID will be auto-generated. Each requestId can only be...
	RequestID string `json:"requestId,omitzero"`
	// BackgroundImageFile: An image file and cropping parameters from which a background image for this shared drive is set.
	BackgroundImageFile json.RawMessage `json:"backgroundImageFile,omitzero"`
}
```

CreateDriveParams holds input parameters for [Client.CreateDrive] (GOOGLEDRIVE_CREATE_DRIVE).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: The name of this shared drive.
- `Hidden` (`*bool`) — tag ``json:"hidden,omitzero"``: Hidden: Whether the shared drive is hidden from default view.
- `ThemeID` (`string`) — tag ``json:"themeId,omitzero"``: ThemeID: The ID of the theme from which the background image and color will be set.
- `ColorRGB` (`string`) — tag ``json:"colorRgb,omitzero"``: ColorRGB: The color of this shared drive as an RGB hex string.
- `RequestID` (`string`) — tag ``json:"requestId,omitzero"``: RequestID: Optional. An ID for idempotent creation of a shared drive. If not provided, a UUID will be auto-generated. Each requestId can only be...
- `BackgroundImageFile` (`json.RawMessage`) — tag ``json:"backgroundImageFile,omitzero"``: BackgroundImageFile: An image file and cropping parameters from which a background image for this shared drive is set.

#### `type CreateFileFromTextParams` (struct)

```go
type CreateFileFromTextParams struct {
	// FileName: Required. Desired name for the new file on Google Drive. Also accepts 'title' or 'name' as aliases.
	FileName string `json:"file_name"`
	// MIMEType: MIME type for the new file, determining how Google Drive interprets its content.
	MIMEType string `json:"mime_type,omitzero"`
	// ParentID: IMPORTANT: Must be a valid Google Drive folder ID that exists and you have access to.
	ParentID string `json:"parent_id,omitzero"`
	// TextContent: Required. Plain text content to be written into the new file. Also accepts 'content', 'body', or 'text' as aliases. Only the documented...
	TextContent string `json:"text_content"`
}
```

CreateFileFromTextParams holds input parameters for [Client.CreateFileFromText] (GOOGLEDRIVE_CREATE_FILE_FROM_TEXT).

**Campos:**

- `FileName` (`string`) — tag ``json:"file_name"``: FileName: Required. Desired name for the new file on Google Drive. Also accepts 'title' or 'name' as aliases.
- `MIMEType` (`string`) — tag ``json:"mime_type,omitzero"``: MIMEType: MIME type for the new file, determining how Google Drive interprets its content.
- `ParentID` (`string`) — tag ``json:"parent_id,omitzero"``: ParentID: IMPORTANT: Must be a valid Google Drive folder ID that exists and you have access to.
- `TextContent` (`string`) — tag ``json:"text_content"``: TextContent: Required. Plain text content to be written into the new file. Also accepts 'content', 'body', or 'text' as aliases. Only the documented...

#### `type CreateFileParams` (struct)

```go
type CreateFileParams struct {
	// Name: The name of the file.
	Name string `json:"name,omitzero"`
	// Fields: A comma-separated list of fields to include in the response.
	Fields string `json:"fields,omitzero"`
	// Parents: Google Drive folder ID (not folder name) where the file will be created.
	Parents []string `json:"parents,omitzero"`
	// Starred: Whether the user has starred the file.
	Starred *bool `json:"starred,omitzero"`
	// MIMEType: Common MIME types for Google Drive file creation.
	MIMEType string `json:"mimeType,omitzero"`
	// Description: A short description of the file.
	Description string `json:"description,omitzero"`
	// FileToUpload: Optional file content to upload.
	FileToUpload json.RawMessage `json:"file_to_upload,omitzero"`
}
```

CreateFileParams holds input parameters for [Client.CreateFile] (GOOGLEDRIVE_CREATE_FILE).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: The name of the file.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: A comma-separated list of fields to include in the response.
- `Parents` (`[]string`) — tag ``json:"parents,omitzero"``: Parents: Google Drive folder ID (not folder name) where the file will be created.
- `Starred` (`*bool`) — tag ``json:"starred,omitzero"``: Starred: Whether the user has starred the file.
- `MIMEType` (`string`) — tag ``json:"mimeType,omitzero"``: MIMEType: Common MIME types for Google Drive file creation.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: A short description of the file.
- `FileToUpload` (`json.RawMessage`) — tag ``json:"file_to_upload,omitzero"``: FileToUpload: Optional file content to upload.

#### `type CreateFolderParams` (struct)

```go
type CreateFolderParams struct {
	// Name: Name for the new folder.
	Name string `json:"name"`
	// ParentID: ID or exact name of an EXISTING parent folder.
	ParentID string `json:"parent_id,omitzero"`
}
```

CreateFolderParams holds input parameters for [Client.CreateFolder] (GOOGLEDRIVE_CREATE_FOLDER).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name for the new folder.
- `ParentID` (`string`) — tag ``json:"parent_id,omitzero"``: ParentID: ID or exact name of an EXISTING parent folder.

#### `type CreatePermissionParams` (struct)

```go
type CreatePermissionParams struct {
	// Role: The role granted by this permission.
	Role string `json:"role"`
	// Type: The type of the grantee.
	Type string `json:"type"`
	// Domain: The domain to which this permission refers.
	Domain string `json:"domain,omitzero"`
	// FileID: The ID of the file or shared drive.
	FileID string `json:"file_id"`
	// EmailAddress: The email address of the user or group to which this permission refers.
	EmailAddress string `json:"email_address,omitzero"`
	// EmailMessage: A plain text custom message to include in the notification email.
	EmailMessage string `json:"email_message,omitzero"`
	// ExpirationTime: The time at which this permission will expire (RFC 3339 date-time).
	ExpirationTime string `json:"expiration_time,omitzero"`
	// TransferOwnership: Whether to transfer ownership to the specified user and downgrade the current owner to a writer.
	TransferOwnership *bool `json:"transfer_ownership,omitzero"`
	// SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supports_all_drives,omitzero"`
	// AllowFileDiscovery: Whether the permission allows the file to be discovered through search.
	AllowFileDiscovery *bool `json:"allow_file_discovery,omitzero"`
	// MoveToNewOwnersRoot: This parameter will only take effect if the item is not in a shared drive and the request is attempting to transfer the ownership of the...
	MoveToNewOwnersRoot *bool `json:"move_to_new_owners_root,omitzero"`
	// SendNotificationEmail: Whether to send a notification email when sharing to users or groups.
	SendNotificationEmail *bool `json:"send_notification_email,omitzero"`
	// UseDomainAdminAccess: Issue the request as a domain administrator; if set to true, then the requester will be granted access if the file ID parameter refers...
	UseDomainAdminAccess *bool `json:"use_domain_admin_access,omitzero"`
}
```

CreatePermissionParams holds input parameters for [Client.CreatePermission] (GOOGLEDRIVE_CREATE_PERMISSION).

**Campos:**

- `Role` (`string`) — tag ``json:"role"``: Role: The role granted by this permission.
- `Type` (`string`) — tag ``json:"type"``: Type: The type of the grantee.
- `Domain` (`string`) — tag ``json:"domain,omitzero"``: Domain: The domain to which this permission refers.
- `FileID` (`string`) — tag ``json:"file_id"``: FileID: The ID of the file or shared drive.
- `EmailAddress` (`string`) — tag ``json:"email_address,omitzero"``: EmailAddress: The email address of the user or group to which this permission refers.
- `EmailMessage` (`string`) — tag ``json:"email_message,omitzero"``: EmailMessage: A plain text custom message to include in the notification email.
- `ExpirationTime` (`string`) — tag ``json:"expiration_time,omitzero"``: ExpirationTime: The time at which this permission will expire (RFC 3339 date-time).
- `TransferOwnership` (`*bool`) — tag ``json:"transfer_ownership,omitzero"``: TransferOwnership: Whether to transfer ownership to the specified user and downgrade the current owner to a writer.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supports_all_drives,omitzero"``: SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
- `AllowFileDiscovery` (`*bool`) — tag ``json:"allow_file_discovery,omitzero"``: AllowFileDiscovery: Whether the permission allows the file to be discovered through search.
- `MoveToNewOwnersRoot` (`*bool`) — tag ``json:"move_to_new_owners_root,omitzero"``: MoveToNewOwnersRoot: This parameter will only take effect if the item is not in a shared drive and the request is attempting to transfer the ownership of the...
- `SendNotificationEmail` (`*bool`) — tag ``json:"send_notification_email,omitzero"``: SendNotificationEmail: Whether to send a notification email when sharing to users or groups.
- `UseDomainAdminAccess` (`*bool`) — tag ``json:"use_domain_admin_access,omitzero"``: UseDomainAdminAccess: Issue the request as a domain administrator; if set to true, then the requester will be granted access if the file ID parameter refers...

#### `type CreatePermissionsBatchParams` (struct)

```go
type CreatePermissionsBatchParams struct {
	// Permissions: A list of permissions to create.
	Permissions []json.RawMessage `json:"permissions"`
}
```

CreatePermissionsBatchParams holds input parameters for [Client.CreatePermissionsBatch] (GOOGLEDRIVE_CREATE_PERMISSIONS_BATCH).

**Campos:**

- `Permissions` (`[]json.RawMessage`) — tag ``json:"permissions"``: Permissions: A list of permissions to create.

#### `type CreateReplyParams` (struct)

```go
type CreateReplyParams struct {
	// Action: The action the reply performed to the parent comment.
	Action string `json:"action,omitzero"`
	// Fields: Selector specifying which fields to include in a partial response.
	Fields string `json:"fields,omitzero"`
	// Content: The plain text content of the reply.
	Content string `json:"content"`
	// FileID: The ID of the file.
	FileID string `json:"file_id"`
	// CommentID: The ID of the comment.
	CommentID string `json:"comment_id"`
}
```

CreateReplyParams holds input parameters for [Client.CreateReply] (GOOGLEDRIVE_CREATE_REPLY).

**Campos:**

- `Action` (`string`) — tag ``json:"action,omitzero"``: Action: The action the reply performed to the parent comment.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Selector specifying which fields to include in a partial response.
- `Content` (`string`) — tag ``json:"content"``: Content: The plain text content of the reply.
- `FileID` (`string`) — tag ``json:"file_id"``: FileID: The ID of the file.
- `CommentID` (`string`) — tag ``json:"comment_id"``: CommentID: The ID of the comment.

#### `type CreateShortcutParams` (struct)

```go
type CreateShortcutParams struct {
	// Name: The name of the shortcut.
	Name string `json:"name"`
	// TargetID: The ID of the file or folder that this shortcut points to.
	TargetID string `json:"target_id"`
	// IncludeLabels: A comma-separated list of IDs of labels to include in the labelInfo part of the response.
	IncludeLabels string `json:"includeLabels,omitzero"`
	// SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supportsAllDrives,omitzero"`
	// KeepRevisionForever: Whether to set the 'keepForever' field in the new head revision.
	KeepRevisionForever *bool `json:"keepRevisionForever,omitzero"`
	// IgnoreDefaultVisibility: Whether to ignore the domain's default visibility settings for the created file.
	IgnoreDefaultVisibility *bool `json:"ignoreDefaultVisibility,omitzero"`
	// IncludePermissionsForView: Enum for includePermissionsForView parameter.
	IncludePermissionsForView string `json:"includePermissionsForView,omitzero"`
}
```

CreateShortcutParams holds input parameters for [Client.CreateShortcut] (GOOGLEDRIVE_CREATE_SHORTCUT_TO_FILE).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: The name of the shortcut.
- `TargetID` (`string`) — tag ``json:"target_id"``: TargetID: The ID of the file or folder that this shortcut points to.
- `IncludeLabels` (`string`) — tag ``json:"includeLabels,omitzero"``: IncludeLabels: A comma-separated list of IDs of labels to include in the labelInfo part of the response.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supportsAllDrives,omitzero"``: SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
- `KeepRevisionForever` (`*bool`) — tag ``json:"keepRevisionForever,omitzero"``: KeepRevisionForever: Whether to set the 'keepForever' field in the new head revision.
- `IgnoreDefaultVisibility` (`*bool`) — tag ``json:"ignoreDefaultVisibility,omitzero"``: IgnoreDefaultVisibility: Whether to ignore the domain's default visibility settings for the created file.
- `IncludePermissionsForView` (`string`) — tag ``json:"includePermissionsForView,omitzero"``: IncludePermissionsForView: Enum for includePermissionsForView parameter.

#### `type CreateTeamDriveParams` (struct)

```go
type CreateTeamDriveParams struct {
	// Name: The name of this Team Drive.
	Name string `json:"name"`
	// ThemeID: The ID of the theme from which the background image and color will be set.
	ThemeID string `json:"themeId,omitzero"`
	// ColorRGB: The color of this Team Drive as an RGB hex string.
	ColorRGB string `json:"colorRgb,omitzero"`
	// RequestID: Optional. An ID for idempotent creation of a Team Drive. If not provided, a UUID will be auto-generated. Each requestId can only be used...
	RequestID string `json:"requestId,omitzero"`
	// BackgroundImageFile: An image file and cropping parameters from which a background image for this Team Drive is set.
	BackgroundImageFile json.RawMessage `json:"backgroundImageFile,omitzero"`
}
```

CreateTeamDriveParams holds input parameters for [Client.CreateTeamDrive] (GOOGLEDRIVE_CREATE_TEAM_DRIVE).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: The name of this Team Drive.
- `ThemeID` (`string`) — tag ``json:"themeId,omitzero"``: ThemeID: The ID of the theme from which the background image and color will be set.
- `ColorRGB` (`string`) — tag ``json:"colorRgb,omitzero"``: ColorRGB: The color of this Team Drive as an RGB hex string.
- `RequestID` (`string`) — tag ``json:"requestId,omitzero"``: RequestID: Optional. An ID for idempotent creation of a Team Drive. If not provided, a UUID will be auto-generated. Each requestId can only be used...
- `BackgroundImageFile` (`json.RawMessage`) — tag ``json:"backgroundImageFile,omitzero"``: BackgroundImageFile: An image file and cropping parameters from which a background image for this Team Drive is set.

#### `type DeleteChildParams` (struct)

```go
type DeleteChildParams struct {
	// Alt: Data format for response.
	Alt string `json:"alt,omitzero"`
	// Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
	Key string `json:"key,omitzero"`
	// Xgafv: V1 error format enum.
	Xgafv string `json:"xgafv,omitzero"`
	// Fields: Selector specifying which fields to include in a partial response.
	Fields string `json:"fields,omitzero"`
	// ChildID: The ID of the child.
	ChildID string `json:"childId"`
	// Callback: JSONP.
	Callback string `json:"callback,omitzero"`
	// FolderID: The ID of the folder.
	FolderID string `json:"folderId"`
	// QuotaUser: Available to use for quota purposes for server-side applications.
	QuotaUser string `json:"quotaUser,omitzero"`
	// UploadType: Legacy upload protocol for media (e.g.
	UploadType string `json:"uploadType,omitzero"`
	// OAuthToken: OAuth 2.0 token for the current user.
	OAuthToken string `json:"oauth_token,omitzero"`
	// PrettyPrint: Returns response with indentations and line breaks.
	PrettyPrint *bool `json:"prettyPrint,omitzero"`
	// AccessToken: OAuth access token.
	AccessToken string `json:"access_token,omitzero"`
	// UploadProtocol: Upload protocol for media (e.g.
	UploadProtocol string `json:"upload_protocol,omitzero"`
	// EnforceSingleParent: Deprecated: If an item is not in a shared drive and its last parent is removed, the item is placed under its owner's root.
	EnforceSingleParent *bool `json:"enforceSingleParent,omitzero"`
}
```

DeleteChildParams holds input parameters for [Client.DeleteChild] (GOOGLEDRIVE_DELETE_CHILD).

**Campos:**

- `Alt` (`string`) — tag ``json:"alt,omitzero"``: Alt: Data format for response.
- `Key` (`string`) — tag ``json:"key,omitzero"``: Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
- `Xgafv` (`string`) — tag ``json:"xgafv,omitzero"``: Xgafv: V1 error format enum.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Selector specifying which fields to include in a partial response.
- `ChildID` (`string`) — tag ``json:"childId"``: ChildID: The ID of the child.
- `Callback` (`string`) — tag ``json:"callback,omitzero"``: Callback: JSONP.
- `FolderID` (`string`) — tag ``json:"folderId"``: FolderID: The ID of the folder.
- `QuotaUser` (`string`) — tag ``json:"quotaUser,omitzero"``: QuotaUser: Available to use for quota purposes for server-side applications.
- `UploadType` (`string`) — tag ``json:"uploadType,omitzero"``: UploadType: Legacy upload protocol for media (e.g.
- `OAuthToken` (`string`) — tag ``json:"oauth_token,omitzero"``: OAuthToken: OAuth 2.0 token for the current user.
- `PrettyPrint` (`*bool`) — tag ``json:"prettyPrint,omitzero"``: PrettyPrint: Returns response with indentations and line breaks.
- `AccessToken` (`string`) — tag ``json:"access_token,omitzero"``: AccessToken: OAuth access token.
- `UploadProtocol` (`string`) — tag ``json:"upload_protocol,omitzero"``: UploadProtocol: Upload protocol for media (e.g.
- `EnforceSingleParent` (`*bool`) — tag ``json:"enforceSingleParent,omitzero"``: EnforceSingleParent: Deprecated: If an item is not in a shared drive and its last parent is removed, the item is placed under its owner's root.

#### `type DeleteCommentParams` (struct)

```go
type DeleteCommentParams struct {
	// FileID: The ID of the file.
	FileID string `json:"file_id"`
	// CommentID: The ID of the comment.
	CommentID string `json:"comment_id"`
}
```

DeleteCommentParams holds input parameters for [Client.DeleteComment] (GOOGLEDRIVE_DELETE_COMMENT).

**Campos:**

- `FileID` (`string`) — tag ``json:"file_id"``: FileID: The ID of the file.
- `CommentID` (`string`) — tag ``json:"comment_id"``: CommentID: The ID of the comment.

#### `type DeleteDriveParams` (struct)

```go
type DeleteDriveParams struct {
	// DriveID: The ID of the shared drive.
	DriveID string `json:"driveId"`
	// AllowItemDeletion: Whether any items inside the shared drive should also be deleted.
	AllowItemDeletion *bool `json:"allowItemDeletion,omitzero"`
	// UseDomainAdminAccess: Issue the request as a domain administrator; if set to true, then the requester will be granted access if they are an administrator of...
	UseDomainAdminAccess *bool `json:"useDomainAdminAccess,omitzero"`
}
```

DeleteDriveParams holds input parameters for [Client.DeleteDrive] (GOOGLEDRIVE_DELETE_DRIVE).

**Campos:**

- `DriveID` (`string`) — tag ``json:"driveId"``: DriveID: The ID of the shared drive.
- `AllowItemDeletion` (`*bool`) — tag ``json:"allowItemDeletion,omitzero"``: AllowItemDeletion: Whether any items inside the shared drive should also be deleted.
- `UseDomainAdminAccess` (`*bool`) — tag ``json:"useDomainAdminAccess,omitzero"``: UseDomainAdminAccess: Issue the request as a domain administrator; if set to true, then the requester will be granted access if they are an administrator of...

#### `type DeleteFileOrFolderParams` (struct)

```go
type DeleteFileOrFolderParams struct {
	// FileID: The ID of the file or folder to delete.
	FileID string `json:"fileId"`
	// SupportsAllDrives: Whether the application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supportsAllDrives,omitzero"`
}
```

DeleteFileOrFolderParams holds input parameters for [Client.DeleteFileOrFolder] (GOOGLEDRIVE_GOOGLE_DRIVE_DELETE_FOLDER_OR_FILE_ACTION).

**Campos:**

- `FileID` (`string`) — tag ``json:"fileId"``: FileID: The ID of the file or folder to delete.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supportsAllDrives,omitzero"``: SupportsAllDrives: Whether the application supports both My Drives and shared drives.

#### `type DeleteFileParams` (struct)

```go
type DeleteFileParams struct {
	// FileID: The ID of the file to delete.
	FileID string `json:"fileId"`
	// SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supportsAllDrives,omitzero"`
	// EnforceSingleParent: Deprecated parameter.
	EnforceSingleParent *bool `json:"enforceSingleParent,omitzero"`
}
```

DeleteFileParams holds input parameters for [Client.DeleteFile] (GOOGLEDRIVE_DELETE_FILE).

**Campos:**

- `FileID` (`string`) — tag ``json:"fileId"``: FileID: The ID of the file to delete.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supportsAllDrives,omitzero"``: SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
- `EnforceSingleParent` (`*bool`) — tag ``json:"enforceSingleParent,omitzero"``: EnforceSingleParent: Deprecated parameter.

#### `type DeleteParentParams` (struct)

```go
type DeleteParentParams struct {
	// Alt: Data format for response.
	Alt string `json:"alt,omitzero"`
	// Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
	Key string `json:"key,omitzero"`
	// Xgafv: V1 error format enum.
	Xgafv string `json:"xgafv,omitzero"`
	// Fields: Selector specifying which fields to include in a partial response.
	Fields string `json:"fields,omitzero"`
	// FileID: The ID of the file.
	FileID string `json:"fileId"`
	// Callback: JSONP.
	Callback string `json:"callback,omitzero"`
	// ParentID: The ID of the parent.
	ParentID string `json:"parentId"`
	// QuotaUser: Available to use for quota purposes for server-side applications.
	QuotaUser string `json:"quotaUser,omitzero"`
	// UploadType: Legacy upload protocol for media (e.g.
	UploadType string `json:"uploadType,omitzero"`
	// OAuthToken: OAuth 2.0 token for the current user.
	OAuthToken string `json:"oauth_token,omitzero"`
	// PrettyPrint: Returns response with indentations and line breaks.
	PrettyPrint *bool `json:"prettyPrint,omitzero"`
	// AccessToken: OAuth access token.
	AccessToken string `json:"access_token,omitzero"`
	// UploadProtocol: Upload protocol for media (e.g.
	UploadProtocol string `json:"upload_protocol,omitzero"`
	// EnforceSingleParent: Deprecated: If an item is not in a shared drive and its last parent is removed, the item is placed under its owner's root.
	EnforceSingleParent *bool `json:"enforceSingleParent,omitzero"`
}
```

DeleteParentParams holds input parameters for [Client.DeleteParent] (GOOGLEDRIVE_DELETE_PARENT).

**Campos:**

- `Alt` (`string`) — tag ``json:"alt,omitzero"``: Alt: Data format for response.
- `Key` (`string`) — tag ``json:"key,omitzero"``: Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
- `Xgafv` (`string`) — tag ``json:"xgafv,omitzero"``: Xgafv: V1 error format enum.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Selector specifying which fields to include in a partial response.
- `FileID` (`string`) — tag ``json:"fileId"``: FileID: The ID of the file.
- `Callback` (`string`) — tag ``json:"callback,omitzero"``: Callback: JSONP.
- `ParentID` (`string`) — tag ``json:"parentId"``: ParentID: The ID of the parent.
- `QuotaUser` (`string`) — tag ``json:"quotaUser,omitzero"``: QuotaUser: Available to use for quota purposes for server-side applications.
- `UploadType` (`string`) — tag ``json:"uploadType,omitzero"``: UploadType: Legacy upload protocol for media (e.g.
- `OAuthToken` (`string`) — tag ``json:"oauth_token,omitzero"``: OAuthToken: OAuth 2.0 token for the current user.
- `PrettyPrint` (`*bool`) — tag ``json:"prettyPrint,omitzero"``: PrettyPrint: Returns response with indentations and line breaks.
- `AccessToken` (`string`) — tag ``json:"access_token,omitzero"``: AccessToken: OAuth access token.
- `UploadProtocol` (`string`) — tag ``json:"upload_protocol,omitzero"``: UploadProtocol: Upload protocol for media (e.g.
- `EnforceSingleParent` (`*bool`) — tag ``json:"enforceSingleParent,omitzero"``: EnforceSingleParent: Deprecated: If an item is not in a shared drive and its last parent is removed, the item is placed under its owner's root.

#### `type DeletePermissionParams` (struct)

```go
type DeletePermissionParams struct {
	// FileID: The ID of the file or shared drive.
	FileID string `json:"file_id"`
	// PermissionID: The unique ID of the permission to delete.
	PermissionID string `json:"permission_id"`
	// SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supportsAllDrives,omitzero"`
	// UseDomainAdminAccess: Issue the request as a domain administrator; if set to true, then the requester will be granted access if the file ID parameter refers...
	UseDomainAdminAccess *bool `json:"useDomainAdminAccess,omitzero"`
}
```

DeletePermissionParams holds input parameters for [Client.DeletePermission] (GOOGLEDRIVE_DELETE_PERMISSION).

**Campos:**

- `FileID` (`string`) — tag ``json:"file_id"``: FileID: The ID of the file or shared drive.
- `PermissionID` (`string`) — tag ``json:"permission_id"``: PermissionID: The unique ID of the permission to delete.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supportsAllDrives,omitzero"``: SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
- `UseDomainAdminAccess` (`*bool`) — tag ``json:"useDomainAdminAccess,omitzero"``: UseDomainAdminAccess: Issue the request as a domain administrator; if set to true, then the requester will be granted access if the file ID parameter refers...

#### `type DeletePropertyParams` (struct)

```go
type DeletePropertyParams struct {
	// Alt: Data format for response.
	Alt string `json:"alt,omitzero"`
	// Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
	Key string `json:"key,omitzero"`
	// Xgafv: V1 error format values.
	Xgafv string `json:"xgafv,omitzero"`
	// Fields: Selector specifying which fields to include in a partial response.
	Fields string `json:"fields,omitzero"`
	// FileID: The ID of the file.
	FileID string `json:"fileId"`
	// Callback: JSONP callback function name.
	Callback string `json:"callback,omitzero"`
	// QuotaUser: Available to use for quota purposes for server-side applications.
	QuotaUser string `json:"quotaUser,omitzero"`
	// UploadType: Legacy upload protocol for media (e.g.
	UploadType string `json:"uploadType,omitzero"`
	// Visibility: The visibility of the property.
	Visibility string `json:"visibility,omitzero"`
	// OAuthToken: OAuth 2.0 token for the current user.
	OAuthToken string `json:"oauth_token,omitzero"`
	// PrettyPrint: Returns response with indentations and line breaks.
	PrettyPrint *bool `json:"prettyPrint,omitzero"`
	// PropertyKey: The key of the property to delete.
	PropertyKey string `json:"propertyKey"`
	// AccessToken: OAuth access token.
	AccessToken string `json:"access_token,omitzero"`
	// UploadProtocol: Upload protocol for media (e.g.
	UploadProtocol string `json:"upload_protocol,omitzero"`
}
```

DeletePropertyParams holds input parameters for [Client.DeleteProperty] (GOOGLEDRIVE_DELETE_PROPERTY).

**Campos:**

- `Alt` (`string`) — tag ``json:"alt,omitzero"``: Alt: Data format for response.
- `Key` (`string`) — tag ``json:"key,omitzero"``: Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
- `Xgafv` (`string`) — tag ``json:"xgafv,omitzero"``: Xgafv: V1 error format values.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Selector specifying which fields to include in a partial response.
- `FileID` (`string`) — tag ``json:"fileId"``: FileID: The ID of the file.
- `Callback` (`string`) — tag ``json:"callback,omitzero"``: Callback: JSONP callback function name.
- `QuotaUser` (`string`) — tag ``json:"quotaUser,omitzero"``: QuotaUser: Available to use for quota purposes for server-side applications.
- `UploadType` (`string`) — tag ``json:"uploadType,omitzero"``: UploadType: Legacy upload protocol for media (e.g.
- `Visibility` (`string`) — tag ``json:"visibility,omitzero"``: Visibility: The visibility of the property.
- `OAuthToken` (`string`) — tag ``json:"oauth_token,omitzero"``: OAuthToken: OAuth 2.0 token for the current user.
- `PrettyPrint` (`*bool`) — tag ``json:"prettyPrint,omitzero"``: PrettyPrint: Returns response with indentations and line breaks.
- `PropertyKey` (`string`) — tag ``json:"propertyKey"``: PropertyKey: The key of the property to delete.
- `AccessToken` (`string`) — tag ``json:"access_token,omitzero"``: AccessToken: OAuth access token.
- `UploadProtocol` (`string`) — tag ``json:"upload_protocol,omitzero"``: UploadProtocol: Upload protocol for media (e.g.

#### `type DeleteReplyParams` (struct)

```go
type DeleteReplyParams struct {
	// FileID: The ID of the file.
	FileID string `json:"file_id"`
	// ReplyID: The ID of the reply.
	ReplyID string `json:"reply_id"`
	// CommentID: The ID of the comment.
	CommentID string `json:"comment_id"`
}
```

DeleteReplyParams holds input parameters for [Client.DeleteReply] (GOOGLEDRIVE_DELETE_REPLY).

**Campos:**

- `FileID` (`string`) — tag ``json:"file_id"``: FileID: The ID of the file.
- `ReplyID` (`string`) — tag ``json:"reply_id"``: ReplyID: The ID of the reply.
- `CommentID` (`string`) — tag ``json:"comment_id"``: CommentID: The ID of the comment.

#### `type DeleteRevisionParams` (struct)

```go
type DeleteRevisionParams struct {
	// FileID: The ID of the file.
	FileID string `json:"file_id"`
	// RevisionID: The ID of the revision to delete.
	RevisionID string `json:"revision_id"`
}
```

DeleteRevisionParams holds input parameters for [Client.DeleteRevision] (GOOGLEDRIVE_DELETE_REVISION).

**Campos:**

- `FileID` (`string`) — tag ``json:"file_id"``: FileID: The ID of the file.
- `RevisionID` (`string`) — tag ``json:"revision_id"``: RevisionID: The ID of the revision to delete.

#### `type DeleteTeamDriveParams` (struct)

```go
type DeleteTeamDriveParams struct {
	// TeamDriveID: The ID of the Team Drive to delete.
	TeamDriveID string `json:"teamDriveId"`
}
```

DeleteTeamDriveParams holds input parameters for [Client.DeleteTeamDrive] (GOOGLEDRIVE_DELETE_TEAM_DRIVE).

**Campos:**

- `TeamDriveID` (`string`) — tag ``json:"teamDriveId"``: TeamDriveID: The ID of the Team Drive to delete.

#### `type DownloadFileOperationParams` (struct)

```go
type DownloadFileOperationParams struct {
	// FileID: The ID of the file to download.
	FileID string `json:"file_id"`
	// MIMEType: The MIME type for exporting Google Workspace documents (Google Docs, Sheets, Slides, etc.) to different formats.
	MIMEType string `json:"mime_type,omitzero"`
	// RevisionID: The ID of the revision to download.
	RevisionID string `json:"revision_id,omitzero"`
}
```

DownloadFileOperationParams holds input parameters for [Client.DownloadFileOperation] (GOOGLEDRIVE_DOWNLOAD_FILE_OPERATION).

**Campos:**

- `FileID` (`string`) — tag ``json:"file_id"``: FileID: The ID of the file to download.
- `MIMEType` (`string`) — tag ``json:"mime_type,omitzero"``: MIMEType: The MIME type for exporting Google Workspace documents (Google Docs, Sheets, Slides, etc.) to different formats.
- `RevisionID` (`string`) — tag ``json:"revision_id,omitzero"``: RevisionID: The ID of the revision to download.

#### `type DownloadFileParams` (struct)

```go
type DownloadFileParams struct {
	// FileID: The unique identifier of the file to be downloaded from Google Drive.
	FileID string `json:"fileId"`
	// MIMEType: ONLY for Google Workspace documents (Docs, Sheets, Slides, Drawings).
	MIMEType string `json:"mime_type,omitzero"`
}
```

DownloadFileParams holds input parameters for [Client.DownloadFile] (GOOGLEDRIVE_DOWNLOAD_FILE).

**Campos:**

- `FileID` (`string`) — tag ``json:"fileId"``: FileID: The unique identifier of the file to be downloaded from Google Drive.
- `MIMEType` (`string`) — tag ``json:"mime_type,omitzero"``: MIMEType: ONLY for Google Workspace documents (Docs, Sheets, Slides, Drawings).

#### `type DownloadFileRevisionParams` (struct)

```go
type DownloadFileRevisionParams struct {
	// FileID: The ID of the blob file whose revision will be downloaded.
	FileID string `json:"file_id"`
	// FileName: Optional name for the downloaded file.
	FileName string `json:"file_name,omitzero"`
	// RevisionID: The ID of the blob-file revision to download, obtained from a revisions list or metadata response.
	RevisionID string `json:"revision_id"`
	// AcknowledgeAbuse: Set explicitly to true only when the file owner or shared-drive organizer accepts the risk of downloading a file Google has flagged as...
	AcknowledgeAbuse *bool `json:"acknowledge_abuse,omitzero"`
}
```

DownloadFileRevisionParams holds input parameters for [Client.DownloadFileRevision] (GOOGLEDRIVE_DOWNLOAD_FILE_REVISION).

**Campos:**

- `FileID` (`string`) — tag ``json:"file_id"``: FileID: The ID of the blob file whose revision will be downloaded.
- `FileName` (`string`) — tag ``json:"file_name,omitzero"``: FileName: Optional name for the downloaded file.
- `RevisionID` (`string`) — tag ``json:"revision_id"``: RevisionID: The ID of the blob-file revision to download, obtained from a revisions list or metadata response.
- `AcknowledgeAbuse` (`*bool`) — tag ``json:"acknowledge_abuse,omitzero"``: AcknowledgeAbuse: Set explicitly to true only when the file owner or shared-drive organizer accepts the risk of downloading a file Google has flagged as...

#### `type DownloadFileV2Params` (struct)

```go
type DownloadFileV2Params struct {
	// FileID: The ID of the file to download.
	FileID string `json:"file_id"`
}
```

DownloadFileV2Params holds input parameters for [Client.DownloadFileV2] (GOOGLEDRIVE_DOWNLOAD_FILE2).

**Campos:**

- `FileID` (`string`) — tag ``json:"file_id"``: FileID: The ID of the file to download.

#### `type DownloadRequest` (struct)

```go
type DownloadRequest struct {
	// FileID is the Google Drive file ID to download or export (required).
	FileID string
	// ExportMIMEType exports a native Google Workspace document via
	// GOOGLEDRIVE_EXPORT_GOOGLE_WORKSPACE_FILE when non-empty. When empty,
	// GOOGLEDRIVE_DOWNLOAD_FILE is used.
	ExportMIMEType string
	// IdleTimeout bounds inactivity while [Client.DownloadTo] connects, waits
	// for headers, and reads from a signed download URL. Defaults to
	// [DefaultDownloadIdleTimeout].
	IdleTimeout time.Duration
}
```

DownloadRequest configures [Client.Download] and [Client.DownloadTo].

**Campos:**

- `FileID` (`string`): FileID is the Google Drive file ID to download or export (required).
- `ExportMIMEType` (`string`): ExportMIMEType exports a native Google Workspace document via
- `IdleTimeout` (`time.Duration`): IdleTimeout bounds inactivity while [Client.DownloadTo] connects, waits

#### `type DownloadResult` (struct)

```go
type DownloadResult struct {
	// FileID is the requested Google Drive file ID.
	FileID string
	// Name is the filename reported by the tool when available.
	Name string
	// MIMEType is the file or export MIME type when available.
	MIMEType string
	// DownloadURL is the signed URL returned by Composio for streaming download.
	// It is omitted from [DownloadResult.String] and never appears in errors.
	DownloadURL string
	// Content holds inline file bytes when returned directly by the tool.
	Content []byte
	// BytesWritten is the number of bytes written by [Client.DownloadTo].
	BytesWritten int64
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw preserves the original JSON data returned by the tool.
	Raw json.RawMessage
}
```

DownloadResult holds the download metadata returned by [Client.Download] or
[Client.DownloadTo]. Signed URLs are never included in [DownloadResult.String].

**Campos:**

- `FileID` (`string`): FileID is the requested Google Drive file ID.
- `Name` (`string`): Name is the filename reported by the tool when available.
- `MIMEType` (`string`): MIMEType is the file or export MIME type when available.
- `DownloadURL` (`string`): DownloadURL is the signed URL returned by Composio for streaming download.
- `Content` (`[]byte`): Content holds inline file bytes when returned directly by the tool.
- `BytesWritten` (`int64`): BytesWritten is the number of bytes written by [Client.DownloadTo].
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw preserves the original JSON data returned by the tool.

**Métodos:**

```go
func (r DownloadResult) String() string
```

- **Retornos:** `string`

String returns a log-safe summary of r without exposing any signed URL or
file content.

#### `type EditFileParams` (struct)

```go
type EditFileParams struct {
	// Content: New textual content to overwrite the existing file; will be UTF-8 encoded for upload.
	Content string `json:"content"`
	// FileID: ID of the Google Drive file to update.
	FileID string `json:"file_id"`
	// MIMEType: MIME type of the content being uploaded.
	MIMEType string `json:"mime_type,omitzero"`
}
```

EditFileParams holds input parameters for [Client.EditFile] (GOOGLEDRIVE_EDIT_FILE).

**Campos:**

- `Content` (`string`) — tag ``json:"content"``: Content: New textual content to overwrite the existing file; will be UTF-8 encoded for upload.
- `FileID` (`string`) — tag ``json:"file_id"``: FileID: ID of the Google Drive file to update.
- `MIMEType` (`string`) — tag ``json:"mime_type,omitzero"``: MIMEType: MIME type of the content being uploaded.

#### `type EmptyTrashParams` (struct)

```go
type EmptyTrashParams struct {
	// DriveID: If set, empties the trash of the provided shared drive.
	DriveID string `json:"driveId,omitzero"`
	// EnforceSingleParent: Deprecated: If an item is not in a shared drive and its last parent is deleted but the item itself is not, the item will be placed under...
	EnforceSingleParent *bool `json:"enforceSingleParent,omitzero"`
}
```

EmptyTrashParams holds input parameters for [Client.EmptyTrash] (GOOGLEDRIVE_EMPTY_TRASH).

**Campos:**

- `DriveID` (`string`) — tag ``json:"driveId,omitzero"``: DriveID: If set, empties the trash of the provided shared drive.
- `EnforceSingleParent` (`*bool`) — tag ``json:"enforceSingleParent,omitzero"``: EnforceSingleParent: Deprecated: If an item is not in a shared drive and its last parent is deleted but the item itself is not, the item will be placed under...

#### `type ExportWorkspaceFileParams` (struct)

```go
type ExportWorkspaceFileParams struct {
	// FileID: The ID of the Google Workspace file to export.
	FileID string `json:"fileId"`
	// MIMEType: The MIME type of the format requested for this export.
	MIMEType string `json:"mimeType"`
}
```

ExportWorkspaceFileParams holds input parameters for [Client.ExportWorkspaceFile] (GOOGLEDRIVE_EXPORT_GOOGLE_WORKSPACE_FILE).

**Campos:**

- `FileID` (`string`) — tag ``json:"fileId"``: FileID: The ID of the Google Workspace file to export.
- `MIMEType` (`string`) — tag ``json:"mimeType"``: MIMEType: The MIME type of the format requested for this export.

#### `type FileItem` (struct)

```go
type FileItem struct {
	// ID is the Google Drive file or folder ID.
	ID string
	// Name is the file or folder display name.
	Name string
	// MIMEType is the Google Drive MIME type.
	MIMEType string
	// Parents lists the parent folder IDs when present.
	Parents []string
	// WebViewLink is the browser link to the item when present.
	WebViewLink string
	// ModifiedTime is the RFC 3339 modification timestamp when present.
	ModifiedTime string
	// Size is the file size in bytes when present.
	Size string
	// Trashed reports whether the item is in the trash.
	Trashed bool
}
```

FileItem represents one Google Drive file or folder returned by [Client.Search].

**Campos:**

- `ID` (`string`): ID is the Google Drive file or folder ID.
- `Name` (`string`): Name is the file or folder display name.
- `MIMEType` (`string`): MIMEType is the Google Drive MIME type.
- `Parents` (`[]string`): Parents lists the parent folder IDs when present.
- `WebViewLink` (`string`): WebViewLink is the browser link to the item when present.
- `ModifiedTime` (`string`): ModifiedTime is the RFC 3339 modification timestamp when present.
- `Size` (`string`): Size is the file size in bytes when present.
- `Trashed` (`bool`): Trashed reports whether the item is in the trash.

#### `type FindFileParams` (struct)

```go
type FindFileParams struct {
	// Q: Query string to filter file results.
	Q string `json:"q,omitzero"`
	// Fields: Selector specifying which fields to include in a partial response.
	Fields string `json:"fields,omitzero"`
	// Spaces: A comma-separated list of spaces to query.
	Spaces string `json:"spaces,omitzero"`
	// Corpora: Specifies which collections of files to search.
	Corpora string `json:"corpora,omitzero"`
	// DriveID: ID of the shared drive to search.
	DriveID string `json:"driveId,omitzero"`
	// OrderBy: Comma-separated sort keys.
	OrderBy string `json:"orderBy,omitzero"`
	// PageSize: The maximum number of files to return per page.
	PageSize *int64 `json:"pageSize,omitzero"`
	// FolderID: ID of a specific folder to search within.
	FolderID string `json:"folder_id,omitzero"`
	// PageToken: The token for continuing a previous list request on the next page.
	PageToken string `json:"pageToken,omitzero"`
	// IncludeLabels: A comma-separated list of label IDs to include in the `labelInfo` part of the response for each file.
	IncludeLabels string `json:"include_labels,omitzero"`
	// PagetokenDropped: Indicates whether the page token was dropped from the request.
	PagetokenDropped *bool `json:"pagetoken_dropped,omitzero"`
	// SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supportsAllDrives,omitzero"`
	// OriginalEmailQuery: The original email query before transformation.
	OriginalEmailQuery string `json:"original_email_query,omitzero"`
	// EditorsFieldRemoved: Indicates whether the editors field was removed from the request.
	EditorsFieldRemoved *bool `json:"editors_field_removed,omitzero"`
	// EmailQueryTransformed: Indicates whether an email query was transformed into a search filter.
	EmailQueryTransformed *bool `json:"email_query_transformed,omitzero"`
	// OrderbySizeTransformed: Indicates whether the orderBy size value was transformed.
	OrderbySizeTransformed *bool `json:"orderby_size_transformed,omitzero"`
	// OriginalBareTextQuery: The original bare text query before transformation.
	OriginalBareTextQuery string `json:"original_bare_text_query,omitzero"`
	// IncludeItemsFromAllDrives: Whether both My Drive and shared drive items should be included in results.
	IncludeItemsFromAllDrives *bool `json:"includeItemsFromAllDrives,omitzero"`
	// EmailaddressFieldRemoved: Indicates whether the email address field was removed from the request.
	EmailaddressFieldRemoved *bool `json:"emailaddress_field_removed,omitzero"`
	// OriginalInvalidPagetoken: The original invalid page token that was dropped.
	OriginalInvalidPagetoken string `json:"original_invalid_pagetoken,omitzero"`
	// BareTextQueryTransformed: Indicates whether a bare text query was transformed into a search filter.
	BareTextQueryTransformed *bool `json:"bare_text_query_transformed,omitzero"`
	// IncludePermissionsForView: Specifies which additional view's permissions to include in the response.
	IncludePermissionsForView string `json:"include_permissions_for_view,omitzero"`
}
```

FindFileParams holds input parameters for [Client.FindFile] (GOOGLEDRIVE_FIND_FILE).

**Campos:**

- `Q` (`string`) — tag ``json:"q,omitzero"``: Q: Query string to filter file results.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Selector specifying which fields to include in a partial response.
- `Spaces` (`string`) — tag ``json:"spaces,omitzero"``: Spaces: A comma-separated list of spaces to query.
- `Corpora` (`string`) — tag ``json:"corpora,omitzero"``: Corpora: Specifies which collections of files to search.
- `DriveID` (`string`) — tag ``json:"driveId,omitzero"``: DriveID: ID of the shared drive to search.
- `OrderBy` (`string`) — tag ``json:"orderBy,omitzero"``: OrderBy: Comma-separated sort keys.
- `PageSize` (`*int64`) — tag ``json:"pageSize,omitzero"``: PageSize: The maximum number of files to return per page.
- `FolderID` (`string`) — tag ``json:"folder_id,omitzero"``: FolderID: ID of a specific folder to search within.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: The token for continuing a previous list request on the next page.
- `IncludeLabels` (`string`) — tag ``json:"include_labels,omitzero"``: IncludeLabels: A comma-separated list of label IDs to include in the `labelInfo` part of the response for each file.
- `PagetokenDropped` (`*bool`) — tag ``json:"pagetoken_dropped,omitzero"``: PagetokenDropped: Indicates whether the page token was dropped from the request.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supportsAllDrives,omitzero"``: SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
- `OriginalEmailQuery` (`string`) — tag ``json:"original_email_query,omitzero"``: OriginalEmailQuery: The original email query before transformation.
- `EditorsFieldRemoved` (`*bool`) — tag ``json:"editors_field_removed,omitzero"``: EditorsFieldRemoved: Indicates whether the editors field was removed from the request.
- `EmailQueryTransformed` (`*bool`) — tag ``json:"email_query_transformed,omitzero"``: EmailQueryTransformed: Indicates whether an email query was transformed into a search filter.
- `OrderbySizeTransformed` (`*bool`) — tag ``json:"orderby_size_transformed,omitzero"``: OrderbySizeTransformed: Indicates whether the orderBy size value was transformed.
- `OriginalBareTextQuery` (`string`) — tag ``json:"original_bare_text_query,omitzero"``: OriginalBareTextQuery: The original bare text query before transformation.
- `IncludeItemsFromAllDrives` (`*bool`) — tag ``json:"includeItemsFromAllDrives,omitzero"``: IncludeItemsFromAllDrives: Whether both My Drive and shared drive items should be included in results.
- `EmailaddressFieldRemoved` (`*bool`) — tag ``json:"emailaddress_field_removed,omitzero"``: EmailaddressFieldRemoved: Indicates whether the email address field was removed from the request.
- `OriginalInvalidPagetoken` (`string`) — tag ``json:"original_invalid_pagetoken,omitzero"``: OriginalInvalidPagetoken: The original invalid page token that was dropped.
- `BareTextQueryTransformed` (`*bool`) — tag ``json:"bare_text_query_transformed,omitzero"``: BareTextQueryTransformed: Indicates whether a bare text query was transformed into a search filter.
- `IncludePermissionsForView` (`string`) — tag ``json:"include_permissions_for_view,omitzero"``: IncludePermissionsForView: Specifies which additional view's permissions to include in the response.

#### `type FindFolderParams` (struct)

```go
type FindFolderParams struct {
	// Starred: Set to true to search for folders that are starred, or false for those that are not.
	Starred *bool `json:"starred,omitzero"`
	// PageSize: The maximum number of folders to return in this call (1-1000).
	PageSize *int64 `json:"page_size,omitzero"`
	// NameExact: The exact name of the folder to search for as a string.
	NameExact string `json:"name_exact,omitzero"`
	// PageToken: Opaque token for the next page.
	PageToken string `json:"page_token,omitzero"`
	// NameContains: A substring to search for within folder names as a string.
	NameContains string `json:"name_contains,omitzero"`
	// ModifiedAfter: Search for folders modified after a specific date and time.
	ModifiedAfter string `json:"modified_after,omitzero"`
	// ParentFolderID: The ID of the parent folder to search within.
	ParentFolderID string `json:"parent_folder_id,omitzero"`
	// NameNotContains: A substring to exclude from folder names as a string.
	NameNotContains string `json:"name_not_contains,omitzero"`
	// FullTextContains: A string to search for within the folder's name or description (NOT the content of files inside the folder).
	FullTextContains string `json:"full_text_contains,omitzero"`
	// FullTextNotContains: A string to exclude from the folder's name or description (NOT the content of files inside the folder).
	FullTextNotContains string `json:"full_text_not_contains,omitzero"`
}
```

FindFolderParams holds input parameters for [Client.FindFolder] (GOOGLEDRIVE_FIND_FOLDER).

**Campos:**

- `Starred` (`*bool`) — tag ``json:"starred,omitzero"``: Starred: Set to true to search for folders that are starred, or false for those that are not.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The maximum number of folders to return in this call (1-1000).
- `NameExact` (`string`) — tag ``json:"name_exact,omitzero"``: NameExact: The exact name of the folder to search for as a string.
- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: Opaque token for the next page.
- `NameContains` (`string`) — tag ``json:"name_contains,omitzero"``: NameContains: A substring to search for within folder names as a string.
- `ModifiedAfter` (`string`) — tag ``json:"modified_after,omitzero"``: ModifiedAfter: Search for folders modified after a specific date and time.
- `ParentFolderID` (`string`) — tag ``json:"parent_folder_id,omitzero"``: ParentFolderID: The ID of the parent folder to search within.
- `NameNotContains` (`string`) — tag ``json:"name_not_contains,omitzero"``: NameNotContains: A substring to exclude from folder names as a string.
- `FullTextContains` (`string`) — tag ``json:"full_text_contains,omitzero"``: FullTextContains: A string to search for within the folder's name or description (NOT the content of files inside the folder).
- `FullTextNotContains` (`string`) — tag ``json:"full_text_not_contains,omitzero"``: FullTextNotContains: A string to exclude from the folder's name or description (NOT the content of files inside the folder).

#### `type GenerateIDsParams` (struct)

```go
type GenerateIDsParams struct {
	// Type: The type of items for which the IDs can be used.
	Type string `json:"type,omitzero"`
	// Count: The number of IDs to return.
	Count *int64 `json:"count,omitzero"`
	// Space: The space in which the IDs can be used.
	Space string `json:"space,omitzero"`
}
```

GenerateIDsParams holds input parameters for [Client.GenerateIDs] (GOOGLEDRIVE_GENERATE_IDS).

**Campos:**

- `Type` (`string`) — tag ``json:"type,omitzero"``: Type: The type of items for which the IDs can be used.
- `Count` (`*int64`) — tag ``json:"count,omitzero"``: Count: The number of IDs to return.
- `Space` (`string`) — tag ``json:"space,omitzero"``: Space: The space in which the IDs can be used.

#### `type GetAboutParams` (struct)

```go
type GetAboutParams struct {
	// Fields: A comma-separated list of fields to include in the response.
	Fields string `json:"fields,omitzero"`
}
```

GetAboutParams holds input parameters for [Client.GetAbout] (GOOGLEDRIVE_GET_ABOUT).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: A comma-separated list of fields to include in the response.

#### `type GetAppParams` (struct)

```go
type GetAppParams struct {
	// AppID: The ID of the app.
	AppID string `json:"appId"`
}
```

GetAppParams holds input parameters for [Client.GetApp] (GOOGLEDRIVE_GET_APP).

**Campos:**

- `AppID` (`string`) — tag ``json:"appId"``: AppID: The ID of the app.

#### `type GetChangeParams` (struct)

```go
type GetChangeParams struct {
	// Alt: Data format for response.
	Alt string `json:"alt,omitzero"`
	// Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
	Key string `json:"key,omitzero"`
	// Xgafv: V1 error format.
	Xgafv string `json:"xgafv,omitzero"`
	// Fields: Selector specifying which fields to include in a partial response.
	Fields string `json:"fields,omitzero"`
	// DriveID: The shared drive from which the change will be returned.
	DriveID string `json:"driveId,omitzero"`
	// Callback: JSONP.
	Callback string `json:"callback,omitzero"`
	// ChangeID: The ID of the change.
	ChangeID string `json:"changeId"`
	// QuotaUser: Available to use for quota purposes for server-side applications.
	QuotaUser string `json:"quotaUser,omitzero"`
	// UploadType: Legacy upload protocol for media (e.g.
	UploadType string `json:"uploadType,omitzero"`
	// OAuthToken: OAuth 2.0 token for the current user.
	OAuthToken string `json:"oauth_token,omitzero"`
	// PrettyPrint: Returns response with indentations and line breaks.
	PrettyPrint *bool `json:"prettyPrint,omitzero"`
	// TeamDriveID: Deprecated: Use `driveId` instead.
	TeamDriveID string `json:"teamDriveId,omitzero"`
	// AccessToken: OAuth access token.
	AccessToken string `json:"access_token,omitzero"`
	// UploadProtocol: Upload protocol for media (e.g.
	UploadProtocol string `json:"upload_protocol,omitzero"`
	// SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supportsAllDrives,omitzero"`
	// SupportsTeamDrives: Deprecated: Use `supportsAllDrives` instead.
	SupportsTeamDrives *bool `json:"supportsTeamDrives,omitzero"`
}
```

GetChangeParams holds input parameters for [Client.GetChange] (GOOGLEDRIVE_GET_CHANGE).

**Campos:**

- `Alt` (`string`) — tag ``json:"alt,omitzero"``: Alt: Data format for response.
- `Key` (`string`) — tag ``json:"key,omitzero"``: Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
- `Xgafv` (`string`) — tag ``json:"xgafv,omitzero"``: Xgafv: V1 error format.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Selector specifying which fields to include in a partial response.
- `DriveID` (`string`) — tag ``json:"driveId,omitzero"``: DriveID: The shared drive from which the change will be returned.
- `Callback` (`string`) — tag ``json:"callback,omitzero"``: Callback: JSONP.
- `ChangeID` (`string`) — tag ``json:"changeId"``: ChangeID: The ID of the change.
- `QuotaUser` (`string`) — tag ``json:"quotaUser,omitzero"``: QuotaUser: Available to use for quota purposes for server-side applications.
- `UploadType` (`string`) — tag ``json:"uploadType,omitzero"``: UploadType: Legacy upload protocol for media (e.g.
- `OAuthToken` (`string`) — tag ``json:"oauth_token,omitzero"``: OAuthToken: OAuth 2.0 token for the current user.
- `PrettyPrint` (`*bool`) — tag ``json:"prettyPrint,omitzero"``: PrettyPrint: Returns response with indentations and line breaks.
- `TeamDriveID` (`string`) — tag ``json:"teamDriveId,omitzero"``: TeamDriveID: Deprecated: Use `driveId` instead.
- `AccessToken` (`string`) — tag ``json:"access_token,omitzero"``: AccessToken: OAuth access token.
- `UploadProtocol` (`string`) — tag ``json:"upload_protocol,omitzero"``: UploadProtocol: Upload protocol for media (e.g.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supportsAllDrives,omitzero"``: SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
- `SupportsTeamDrives` (`*bool`) — tag ``json:"supportsTeamDrives,omitzero"``: SupportsTeamDrives: Deprecated: Use `supportsAllDrives` instead.

#### `type GetChangesStartPageTokenParams` (struct)

```go
type GetChangesStartPageTokenParams struct {
	// DriveID: The ID of the shared drive for which the starting pageToken for listing future changes from that shared drive will be returned.
	DriveID string `json:"driveId,omitzero"`
	// TeamDriveID: Deprecated: Use driveId instead.
	TeamDriveID string `json:"teamDriveId,omitzero"`
	// SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supportsAllDrives,omitzero"`
	// SupportsTeamDrives: Deprecated: Use supportsAllDrives instead.
	SupportsTeamDrives *bool `json:"supportsTeamDrives,omitzero"`
}
```

GetChangesStartPageTokenParams holds input parameters for [Client.GetChangesStartPageToken] (GOOGLEDRIVE_GET_CHANGES_START_PAGE_TOKEN).

**Campos:**

- `DriveID` (`string`) — tag ``json:"driveId,omitzero"``: DriveID: The ID of the shared drive for which the starting pageToken for listing future changes from that shared drive will be returned.
- `TeamDriveID` (`string`) — tag ``json:"teamDriveId,omitzero"``: TeamDriveID: Deprecated: Use driveId instead.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supportsAllDrives,omitzero"``: SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
- `SupportsTeamDrives` (`*bool`) — tag ``json:"supportsTeamDrives,omitzero"``: SupportsTeamDrives: Deprecated: Use supportsAllDrives instead.

#### `type GetChildParams` (struct)

```go
type GetChildParams struct {
	// Alt: Data format for response.
	Alt string `json:"alt,omitzero"`
	// Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
	Key string `json:"key,omitzero"`
	// Xgafv: V1 error format options.
	Xgafv string `json:"xgafv,omitzero"`
	// Fields: Selector specifying which fields to include in a partial response.
	Fields string `json:"fields,omitzero"`
	// ChildID: The ID of the child.
	ChildID string `json:"childId"`
	// Callback: JSONP callback parameter.
	Callback string `json:"callback,omitzero"`
	// FolderID: The ID of the folder.
	FolderID string `json:"folderId"`
	// QuotaUser: Available to use for quota purposes for server-side applications.
	QuotaUser string `json:"quotaUser,omitzero"`
	// UploadType: Legacy upload protocol for media (e.g.
	UploadType string `json:"uploadType,omitzero"`
	// OAuthToken: OAuth 2.0 token for the current user.
	OAuthToken string `json:"oauth_token,omitzero"`
	// PrettyPrint: Returns response with indentations and line breaks.
	PrettyPrint *bool `json:"prettyPrint,omitzero"`
	// AccessToken: OAuth access token.
	AccessToken string `json:"access_token,omitzero"`
	// UploadProtocol: Upload protocol for media (e.g.
	UploadProtocol string `json:"upload_protocol,omitzero"`
}
```

GetChildParams holds input parameters for [Client.GetChild] (GOOGLEDRIVE_GET_CHILD).

**Campos:**

- `Alt` (`string`) — tag ``json:"alt,omitzero"``: Alt: Data format for response.
- `Key` (`string`) — tag ``json:"key,omitzero"``: Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
- `Xgafv` (`string`) — tag ``json:"xgafv,omitzero"``: Xgafv: V1 error format options.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Selector specifying which fields to include in a partial response.
- `ChildID` (`string`) — tag ``json:"childId"``: ChildID: The ID of the child.
- `Callback` (`string`) — tag ``json:"callback,omitzero"``: Callback: JSONP callback parameter.
- `FolderID` (`string`) — tag ``json:"folderId"``: FolderID: The ID of the folder.
- `QuotaUser` (`string`) — tag ``json:"quotaUser,omitzero"``: QuotaUser: Available to use for quota purposes for server-side applications.
- `UploadType` (`string`) — tag ``json:"uploadType,omitzero"``: UploadType: Legacy upload protocol for media (e.g.
- `OAuthToken` (`string`) — tag ``json:"oauth_token,omitzero"``: OAuthToken: OAuth 2.0 token for the current user.
- `PrettyPrint` (`*bool`) — tag ``json:"prettyPrint,omitzero"``: PrettyPrint: Returns response with indentations and line breaks.
- `AccessToken` (`string`) — tag ``json:"access_token,omitzero"``: AccessToken: OAuth access token.
- `UploadProtocol` (`string`) — tag ``json:"upload_protocol,omitzero"``: UploadProtocol: Upload protocol for media (e.g.

#### `type GetCommentParams` (struct)

```go
type GetCommentParams struct {
	// FileID: The ID of the file.
	FileID string `json:"fileId"`
	// CommentID: The ID of the comment.
	CommentID string `json:"commentId"`
	// IncludeDeleted: Whether to return deleted comments.
	IncludeDeleted *bool `json:"includeDeleted,omitzero"`
}
```

GetCommentParams holds input parameters for [Client.GetComment] (GOOGLEDRIVE_GET_COMMENT).

**Campos:**

- `FileID` (`string`) — tag ``json:"fileId"``: FileID: The ID of the file.
- `CommentID` (`string`) — tag ``json:"commentId"``: CommentID: The ID of the comment.
- `IncludeDeleted` (`*bool`) — tag ``json:"includeDeleted,omitzero"``: IncludeDeleted: Whether to return deleted comments.

#### `type GetDocumentParams` (struct)

```go
type GetDocumentParams struct {
	// DocumentID: The unique ID of a native Google Docs document.
	DocumentID string `json:"document_id"`
	// IncludeTabsContent: When true, return content for every tab under tabs.
	IncludeTabsContent *bool `json:"include_tabs_content,omitzero"`
	// SuggestionsViewMode: How suggested changes are represented in the returned document.
	SuggestionsViewMode string `json:"suggestions_view_mode,omitzero"`
}
```

GetDocumentParams holds input parameters for [Client.GetDocument] (GOOGLEDRIVE_GET_DOCUMENT).

**Campos:**

- `DocumentID` (`string`) — tag ``json:"document_id"``: DocumentID: The unique ID of a native Google Docs document.
- `IncludeTabsContent` (`*bool`) — tag ``json:"include_tabs_content,omitzero"``: IncludeTabsContent: When true, return content for every tab under tabs.
- `SuggestionsViewMode` (`string`) — tag ``json:"suggestions_view_mode,omitzero"``: SuggestionsViewMode: How suggested changes are represented in the returned document.

#### `type GetDriveParams` (struct)

```go
type GetDriveParams struct {
	// DriveID: The ID of the shared drive.
	DriveID string `json:"drive_id"`
	// UseDomainAdminAccess: Issue the request as a domain administrator; if set to true, then the requester will be granted access if they are an administrator of...
	UseDomainAdminAccess *bool `json:"use_domain_admin_access,omitzero"`
}
```

GetDriveParams holds input parameters for [Client.GetDrive] (GOOGLEDRIVE_GET_DRIVE).

**Campos:**

- `DriveID` (`string`) — tag ``json:"drive_id"``: DriveID: The ID of the shared drive.
- `UseDomainAdminAccess` (`*bool`) — tag ``json:"use_domain_admin_access,omitzero"``: UseDomainAdminAccess: Issue the request as a domain administrator; if set to true, then the requester will be granted access if they are an administrator of...

#### `type GetFileMetadataParams` (struct)

```go
type GetFileMetadataParams struct {
	// Fields: Comma-separated list of fields to include in the response.
	Fields string `json:"fields,omitzero"`
	// FileID: The Google Drive file ID (an opaque alphanumeric string like '1a2b3c4d5e6f7g8h9i0j'), NOT a file name.
	FileID string `json:"fileId"`
	// IncludeLabels: A comma-separated list of IDs of labels to include in the labelInfo part of the response.
	IncludeLabels string `json:"includeLabels,omitzero"`
	// SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supportsAllDrives,omitzero"`
	// IncludePermissionsForView: Specifies which additional view's permissions to include in the response.
	IncludePermissionsForView string `json:"includePermissionsForView,omitzero"`
}
```

GetFileMetadataParams holds input parameters for [Client.GetFileMetadata] (GOOGLEDRIVE_GET_FILE_METADATA).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to include in the response.
- `FileID` (`string`) — tag ``json:"fileId"``: FileID: The Google Drive file ID (an opaque alphanumeric string like '1a2b3c4d5e6f7g8h9i0j'), NOT a file name.
- `IncludeLabels` (`string`) — tag ``json:"includeLabels,omitzero"``: IncludeLabels: A comma-separated list of IDs of labels to include in the labelInfo part of the response.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supportsAllDrives,omitzero"``: SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
- `IncludePermissionsForView` (`string`) — tag ``json:"includePermissionsForView,omitzero"``: IncludePermissionsForView: Specifies which additional view's permissions to include in the response.

#### `type GetFilePropertyParams` (struct)

```go
type GetFilePropertyParams struct {
	// FileID: The ID of the file.
	FileID string `json:"fileId"`
	// Visibility: The visibility of the property.
	Visibility string `json:"visibility,omitzero"`
	// PropertyKey: The key of the property.
	PropertyKey string `json:"propertyKey"`
}
```

GetFilePropertyParams holds input parameters for [Client.GetFileProperty] (GOOGLEDRIVE_GET_FILE_PROPERTY).

**Campos:**

- `FileID` (`string`) — tag ``json:"fileId"``: FileID: The ID of the file.
- `Visibility` (`string`) — tag ``json:"visibility,omitzero"``: Visibility: The visibility of the property.
- `PropertyKey` (`string`) — tag ``json:"propertyKey"``: PropertyKey: The key of the property.

#### `type GetFileV2Params` (struct)

```go
type GetFileV2Params struct {
	// Alt: Data format for response.
	Alt string `json:"alt,omitzero"`
	// Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
	Key string `json:"key,omitzero"`
	// Xgafv: V1 error format values.
	Xgafv string `json:"xgafv,omitzero"`
	// Fields: Selector specifying which fields to include in a partial response.
	Fields string `json:"fields,omitzero"`
	// FileID: The ID for the file in question.
	FileID string `json:"fileId"`
	// Callback: JSONP callback function name.
	Callback string `json:"callback,omitzero"`
	// QuotaUser: Available to use for quota purposes for server-side applications.
	QuotaUser string `json:"quotaUser,omitzero"`
	// Projection: Projection parameter values (deprecated).
	Projection string `json:"projection,omitzero"`
	// RevisionID: Specifies the Revision ID that should be downloaded.
	RevisionID string `json:"revisionId,omitzero"`
	// UploadType: Legacy upload protocol for media (e.g.
	UploadType string `json:"uploadType,omitzero"`
	// OAuthToken: OAuth 2.0 token for the current user.
	OAuthToken string `json:"oauth_token,omitzero"`
	// PrettyPrint: Returns response with indentations and line breaks.
	PrettyPrint *bool `json:"prettyPrint,omitzero"`
	// AccessToken: OAuth access token.
	AccessToken string `json:"access_token,omitzero"`
	// IncludeLabels: A comma-separated list of IDs of labels to include in the labelInfo part of the response.
	IncludeLabels string `json:"includeLabels,omitzero"`
	// UploadProtocol: Upload protocol for media (e.g.
	UploadProtocol string `json:"upload_protocol,omitzero"`
	// AcknowledgeAbuse: Whether the user is acknowledging the risk of downloading known malware or other abusive files.
	AcknowledgeAbuse *bool `json:"acknowledgeAbuse,omitzero"`
	// UpdateViewedDate: Deprecated: Use files.update with modifiedDateBehavior=noChange, updateViewedDate=true and an empty request body.
	UpdateViewedDate *bool `json:"updateViewedDate,omitzero"`
	// SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supportsAllDrives,omitzero"`
	// SupportsTeamDrives: Deprecated: Use supportsAllDrives instead.
	SupportsTeamDrives *bool `json:"supportsTeamDrives,omitzero"`
	// IncludePermissionsForView: Specifies which additional view's permissions to include in the response.
	IncludePermissionsForView string `json:"includePermissionsForView,omitzero"`
}
```

GetFileV2Params holds input parameters for [Client.GetFileV2] (GOOGLEDRIVE_GET_FILE_V2).

**Campos:**

- `Alt` (`string`) — tag ``json:"alt,omitzero"``: Alt: Data format for response.
- `Key` (`string`) — tag ``json:"key,omitzero"``: Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
- `Xgafv` (`string`) — tag ``json:"xgafv,omitzero"``: Xgafv: V1 error format values.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Selector specifying which fields to include in a partial response.
- `FileID` (`string`) — tag ``json:"fileId"``: FileID: The ID for the file in question.
- `Callback` (`string`) — tag ``json:"callback,omitzero"``: Callback: JSONP callback function name.
- `QuotaUser` (`string`) — tag ``json:"quotaUser,omitzero"``: QuotaUser: Available to use for quota purposes for server-side applications.
- `Projection` (`string`) — tag ``json:"projection,omitzero"``: Projection: Projection parameter values (deprecated).
- `RevisionID` (`string`) — tag ``json:"revisionId,omitzero"``: RevisionID: Specifies the Revision ID that should be downloaded.
- `UploadType` (`string`) — tag ``json:"uploadType,omitzero"``: UploadType: Legacy upload protocol for media (e.g.
- `OAuthToken` (`string`) — tag ``json:"oauth_token,omitzero"``: OAuthToken: OAuth 2.0 token for the current user.
- `PrettyPrint` (`*bool`) — tag ``json:"prettyPrint,omitzero"``: PrettyPrint: Returns response with indentations and line breaks.
- `AccessToken` (`string`) — tag ``json:"access_token,omitzero"``: AccessToken: OAuth access token.
- `IncludeLabels` (`string`) — tag ``json:"includeLabels,omitzero"``: IncludeLabels: A comma-separated list of IDs of labels to include in the labelInfo part of the response.
- `UploadProtocol` (`string`) — tag ``json:"upload_protocol,omitzero"``: UploadProtocol: Upload protocol for media (e.g.
- `AcknowledgeAbuse` (`*bool`) — tag ``json:"acknowledgeAbuse,omitzero"``: AcknowledgeAbuse: Whether the user is acknowledging the risk of downloading known malware or other abusive files.
- `UpdateViewedDate` (`*bool`) — tag ``json:"updateViewedDate,omitzero"``: UpdateViewedDate: Deprecated: Use files.update with modifiedDateBehavior=noChange, updateViewedDate=true and an empty request body.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supportsAllDrives,omitzero"``: SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
- `SupportsTeamDrives` (`*bool`) — tag ``json:"supportsTeamDrives,omitzero"``: SupportsTeamDrives: Deprecated: Use supportsAllDrives instead.
- `IncludePermissionsForView` (`string`) — tag ``json:"includePermissionsForView,omitzero"``: IncludePermissionsForView: Specifies which additional view's permissions to include in the response.

#### `type GetFormParams` (struct)

```go
type GetFormParams struct {
	// FormID: The unique Google Form ID.
	FormID string `json:"form_id"`
}
```

GetFormParams holds input parameters for [Client.GetForm] (GOOGLEDRIVE_GET_FORM).

**Campos:**

- `FormID` (`string`) — tag ``json:"form_id"``: FormID: The unique Google Form ID.

#### `type GetParentParams` (struct)

```go
type GetParentParams struct {
	// Alt: Data format for response.
	Alt string `json:"alt,omitzero"`
	// Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
	Key string `json:"key,omitzero"`
	// Xgafv: V1 error format options.
	Xgafv string `json:"xgafv,omitzero"`
	// Fields: Selector specifying which fields to include in a partial response.
	Fields string `json:"fields,omitzero"`
	// FileID: The ID of the file.
	FileID string `json:"fileId"`
	// Callback: JSONP callback parameter.
	Callback string `json:"callback,omitzero"`
	// ParentID: The ID of the parent.
	ParentID string `json:"parentId"`
	// QuotaUser: Available to use for quota purposes for server-side applications.
	QuotaUser string `json:"quotaUser,omitzero"`
	// UploadType: Legacy upload protocol for media (e.g.
	UploadType string `json:"uploadType,omitzero"`
	// OAuthToken: OAuth 2.0 token for the current user.
	OAuthToken string `json:"oauth_token,omitzero"`
	// PrettyPrint: Returns response with indentations and line breaks.
	PrettyPrint *bool `json:"prettyPrint,omitzero"`
	// AccessToken: OAuth access token.
	AccessToken string `json:"access_token,omitzero"`
	// UploadProtocol: Upload protocol for media (e.g.
	UploadProtocol string `json:"upload_protocol,omitzero"`
}
```

GetParentParams holds input parameters for [Client.GetParent] (GOOGLEDRIVE_GET_PARENT).

**Campos:**

- `Alt` (`string`) — tag ``json:"alt,omitzero"``: Alt: Data format for response.
- `Key` (`string`) — tag ``json:"key,omitzero"``: Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
- `Xgafv` (`string`) — tag ``json:"xgafv,omitzero"``: Xgafv: V1 error format options.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Selector specifying which fields to include in a partial response.
- `FileID` (`string`) — tag ``json:"fileId"``: FileID: The ID of the file.
- `Callback` (`string`) — tag ``json:"callback,omitzero"``: Callback: JSONP callback parameter.
- `ParentID` (`string`) — tag ``json:"parentId"``: ParentID: The ID of the parent.
- `QuotaUser` (`string`) — tag ``json:"quotaUser,omitzero"``: QuotaUser: Available to use for quota purposes for server-side applications.
- `UploadType` (`string`) — tag ``json:"uploadType,omitzero"``: UploadType: Legacy upload protocol for media (e.g.
- `OAuthToken` (`string`) — tag ``json:"oauth_token,omitzero"``: OAuthToken: OAuth 2.0 token for the current user.
- `PrettyPrint` (`*bool`) — tag ``json:"prettyPrint,omitzero"``: PrettyPrint: Returns response with indentations and line breaks.
- `AccessToken` (`string`) — tag ``json:"access_token,omitzero"``: AccessToken: OAuth access token.
- `UploadProtocol` (`string`) — tag ``json:"upload_protocol,omitzero"``: UploadProtocol: Upload protocol for media (e.g.

#### `type GetPermissionIDForEmailParams` (struct)

```go
type GetPermissionIDForEmailParams struct {
	// Alt: Data format for response.
	Alt string `json:"alt,omitzero"`
	// Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
	Key string `json:"key,omitzero"`
	// Email: The email address for which to return a permission ID.
	Email string `json:"email"`
	// Xgafv: V1 error format options.
	Xgafv string `json:"xgafv,omitzero"`
	// Fields: Selector specifying which fields to include in a partial response.
	Fields string `json:"fields,omitzero"`
	// Callback: JSONP callback parameter.
	Callback string `json:"callback,omitzero"`
	// QuotaUser: Available to use for quota purposes for server-side applications.
	QuotaUser string `json:"quotaUser,omitzero"`
	// UploadType: Legacy upload protocol for media (e.g.
	UploadType string `json:"uploadType,omitzero"`
	// OAuthToken: OAuth 2.0 token for the current user.
	OAuthToken string `json:"oauth_token,omitzero"`
	// PrettyPrint: Returns response with indentations and line breaks.
	PrettyPrint *bool `json:"prettyPrint,omitzero"`
	// AccessToken: OAuth access token.
	AccessToken string `json:"access_token,omitzero"`
	// UploadProtocol: Upload protocol for media (e.g.
	UploadProtocol string `json:"upload_protocol,omitzero"`
}
```

GetPermissionIDForEmailParams holds input parameters for [Client.GetPermissionIDForEmail] (GOOGLEDRIVE_GET_PERMISSION_ID_FOR_EMAIL).

**Campos:**

- `Alt` (`string`) — tag ``json:"alt,omitzero"``: Alt: Data format for response.
- `Key` (`string`) — tag ``json:"key,omitzero"``: Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
- `Email` (`string`) — tag ``json:"email"``: Email: The email address for which to return a permission ID.
- `Xgafv` (`string`) — tag ``json:"xgafv,omitzero"``: Xgafv: V1 error format options.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Selector specifying which fields to include in a partial response.
- `Callback` (`string`) — tag ``json:"callback,omitzero"``: Callback: JSONP callback parameter.
- `QuotaUser` (`string`) — tag ``json:"quotaUser,omitzero"``: QuotaUser: Available to use for quota purposes for server-side applications.
- `UploadType` (`string`) — tag ``json:"uploadType,omitzero"``: UploadType: Legacy upload protocol for media (e.g.
- `OAuthToken` (`string`) — tag ``json:"oauth_token,omitzero"``: OAuthToken: OAuth 2.0 token for the current user.
- `PrettyPrint` (`*bool`) — tag ``json:"prettyPrint,omitzero"``: PrettyPrint: Returns response with indentations and line breaks.
- `AccessToken` (`string`) — tag ``json:"access_token,omitzero"``: AccessToken: OAuth access token.
- `UploadProtocol` (`string`) — tag ``json:"upload_protocol,omitzero"``: UploadProtocol: Upload protocol for media (e.g.

#### `type GetPermissionParams` (struct)

```go
type GetPermissionParams struct {
	// Fields: Selector specifying which fields to include in a partial response.
	Fields string `json:"fields,omitzero"`
	// FileID: The ID of the file.
	FileID string `json:"file_id"`
	// PermissionID: The numeric ID of the permission.
	PermissionID string `json:"permission_id"`
	// SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supports_all_drives,omitzero"`
	// UseDomainAdminAccess: Issue the request as a domain administrator; if set to true, then the requester will be granted access if the file ID parameter refers...
	UseDomainAdminAccess *bool `json:"use_domain_admin_access,omitzero"`
}
```

GetPermissionParams holds input parameters for [Client.GetPermission] (GOOGLEDRIVE_GET_PERMISSION).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Selector specifying which fields to include in a partial response.
- `FileID` (`string`) — tag ``json:"file_id"``: FileID: The ID of the file.
- `PermissionID` (`string`) — tag ``json:"permission_id"``: PermissionID: The numeric ID of the permission.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supports_all_drives,omitzero"``: SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
- `UseDomainAdminAccess` (`*bool`) — tag ``json:"use_domain_admin_access,omitzero"``: UseDomainAdminAccess: Issue the request as a domain administrator; if set to true, then the requester will be granted access if the file ID parameter refers...

#### `type GetPresentationPageThumbnailParams` (struct)

```go
type GetPresentationPageThumbnailParams struct {
	// MIMEType: Thumbnail image format.
	MIMEType string `json:"mime_type,omitzero"`
	// PageObjectID: The object ID of the slide, master, layout, notes page, or notes master to render.
	PageObjectID string `json:"page_object_id"`
	// ThumbnailSize: Maximum thumbnail width while preserving aspect ratio: LARGE is 1600 px, MEDIUM is 800 px, and SMALL is 200 px.
	ThumbnailSize string `json:"thumbnail_size,omitzero"`
	// PresentationID: The Google Slides presentation ID from its URL, not its title.
	PresentationID string `json:"presentation_id"`
}
```

GetPresentationPageThumbnailParams holds input parameters for [Client.GetPresentationPageThumbnail] (GOOGLEDRIVE_GET_PRESENTATION_PAGE_THUMBNAIL).

**Campos:**

- `MIMEType` (`string`) — tag ``json:"mime_type,omitzero"``: MIMEType: Thumbnail image format.
- `PageObjectID` (`string`) — tag ``json:"page_object_id"``: PageObjectID: The object ID of the slide, master, layout, notes page, or notes master to render.
- `ThumbnailSize` (`string`) — tag ``json:"thumbnail_size,omitzero"``: ThumbnailSize: Maximum thumbnail width while preserving aspect ratio: LARGE is 1600 px, MEDIUM is 800 px, and SMALL is 200 px.
- `PresentationID` (`string`) — tag ``json:"presentation_id"``: PresentationID: The Google Slides presentation ID from its URL, not its title.

#### `type GetPresentationParams` (struct)

```go
type GetPresentationParams struct {
	// Fields: A Google API partial-response selector.
	Fields string `json:"fields,omitzero"`
	// PresentationID: The Google Slides presentation ID from its URL, not its title.
	PresentationID string `json:"presentation_id"`
}
```

GetPresentationParams holds input parameters for [Client.GetPresentation] (GOOGLEDRIVE_GET_PRESENTATION).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: A Google API partial-response selector.
- `PresentationID` (`string`) — tag ``json:"presentation_id"``: PresentationID: The Google Slides presentation ID from its URL, not its title.

#### `type GetReplyParams` (struct)

```go
type GetReplyParams struct {
	// FileID: The ID of the file.
	FileID string `json:"fileId"`
	// ReplyID: The ID of the reply.
	ReplyID string `json:"replyId"`
	// CommentID: The ID of the comment.
	CommentID string `json:"commentId"`
	// IncludeDeleted: Whether to return deleted replies.
	IncludeDeleted *bool `json:"includeDeleted,omitzero"`
}
```

GetReplyParams holds input parameters for [Client.GetReply] (GOOGLEDRIVE_GET_REPLY).

**Campos:**

- `FileID` (`string`) — tag ``json:"fileId"``: FileID: The ID of the file.
- `ReplyID` (`string`) — tag ``json:"replyId"``: ReplyID: The ID of the reply.
- `CommentID` (`string`) — tag ``json:"commentId"``: CommentID: The ID of the comment.
- `IncludeDeleted` (`*bool`) — tag ``json:"includeDeleted,omitzero"``: IncludeDeleted: Whether to return deleted replies.

#### `type GetRevisionParams` (struct)

```go
type GetRevisionParams struct {
	// FileID: The ID of the file.
	FileID string `json:"file_id"`
	// RevisionID: The ID of the revision.
	RevisionID string `json:"revision_id"`
	// AcknowledgeAbuse: Whether the user is acknowledging the risk of downloading known malware or other abusive files.
	AcknowledgeAbuse *bool `json:"acknowledge_abuse,omitzero"`
}
```

GetRevisionParams holds input parameters for [Client.GetRevision] (GOOGLEDRIVE_GET_REVISION).

**Campos:**

- `FileID` (`string`) — tag ``json:"file_id"``: FileID: The ID of the file.
- `RevisionID` (`string`) — tag ``json:"revision_id"``: RevisionID: The ID of the revision.
- `AcknowledgeAbuse` (`*bool`) — tag ``json:"acknowledge_abuse,omitzero"``: AcknowledgeAbuse: Whether the user is acknowledging the risk of downloading known malware or other abusive files.

#### `type GetSpreadsheetParams` (struct)

```go
type GetSpreadsheetParams struct {
	// Fields: Google partial-response selector, for example 'spreadsheetId,properties(title),sheets(properties(sheetId,title))'.
	Fields string `json:"fields,omitzero"`
	// Ranges: Up to 10 A1 ranges whose sheet data should be returned.
	Ranges []string `json:"ranges,omitzero"`
	// SpreadsheetID: The spreadsheet ID from its Google Sheets URL, not its title or full URL.
	SpreadsheetID string `json:"spreadsheet_id"`
	// IncludeGridData: Include cell grid data for the requested ranges.
	IncludeGridData *bool `json:"include_grid_data,omitzero"`
	// ExcludeTablesInBandedRanges: Exclude table data embedded in banded ranges from the response.
	ExcludeTablesInBandedRanges *bool `json:"exclude_tables_in_banded_ranges,omitzero"`
}
```

GetSpreadsheetParams holds input parameters for [Client.GetSpreadsheet] (GOOGLEDRIVE_GET_SPREADSHEET).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Google partial-response selector, for example 'spreadsheetId,properties(title),sheets(properties(sheetId,title))'.
- `Ranges` (`[]string`) — tag ``json:"ranges,omitzero"``: Ranges: Up to 10 A1 ranges whose sheet data should be returned.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The spreadsheet ID from its Google Sheets URL, not its title or full URL.
- `IncludeGridData` (`*bool`) — tag ``json:"include_grid_data,omitzero"``: IncludeGridData: Include cell grid data for the requested ranges.
- `ExcludeTablesInBandedRanges` (`*bool`) — tag ``json:"exclude_tables_in_banded_ranges,omitzero"``: ExcludeTablesInBandedRanges: Exclude table data embedded in banded ranges from the response.

#### `type GetSpreadsheetValuesParams` (struct)

```go
type GetSpreadsheetValuesParams struct {
	// Range: An A1 or R1C1 range to read, such as 'Sheet1!A1:D100'.
	Range string `json:"range"`
	// SpreadsheetID: The spreadsheet ID from its Google Sheets URL, not its title.
	SpreadsheetID string `json:"spreadsheet_id"`
	// MajorDimension: Whether the outer values array represents rows or columns.
	MajorDimension string `json:"major_dimension,omitzero"`
	// ValueRenderOption: How cell values are rendered: formatted display values, unformatted calculated values, or formulas.
	ValueRenderOption string `json:"value_render_option,omitzero"`
	// DateTimeRenderOption: How dates, times, and durations are rendered when value_render_option is UNFORMATTED_VALUE.
	DateTimeRenderOption string `json:"date_time_render_option,omitzero"`
}
```

GetSpreadsheetValuesParams holds input parameters for [Client.GetSpreadsheetValues] (GOOGLEDRIVE_GET_SPREADSHEET_VALUES).

**Campos:**

- `Range` (`string`) — tag ``json:"range"``: Range: An A1 or R1C1 range to read, such as 'Sheet1!A1:D100'.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The spreadsheet ID from its Google Sheets URL, not its title.
- `MajorDimension` (`string`) — tag ``json:"major_dimension,omitzero"``: MajorDimension: Whether the outer values array represents rows or columns.
- `ValueRenderOption` (`string`) — tag ``json:"value_render_option,omitzero"``: ValueRenderOption: How cell values are rendered: formatted display values, unformatted calculated values, or formulas.
- `DateTimeRenderOption` (`string`) — tag ``json:"date_time_render_option,omitzero"``: DateTimeRenderOption: How dates, times, and durations are rendered when value_render_option is UNFORMATTED_VALUE.

#### `type GetTeamDriveParams` (struct)

```go
type GetTeamDriveParams struct {
	// TeamDriveID: The ID of the Team Drive.
	TeamDriveID string `json:"teamDriveId"`
	// UseDomainAdminAccess: Issue the request as a domain administrator; if set to true, then the requester will be granted access if they are an administrator of...
	UseDomainAdminAccess *bool `json:"useDomainAdminAccess,omitzero"`
}
```

GetTeamDriveParams holds input parameters for [Client.GetTeamDrive] (GOOGLEDRIVE_GET_TEAM_DRIVE).

**Campos:**

- `TeamDriveID` (`string`) — tag ``json:"teamDriveId"``: TeamDriveID: The ID of the Team Drive.
- `UseDomainAdminAccess` (`*bool`) — tag ``json:"useDomainAdminAccess,omitzero"``: UseDomainAdminAccess: Issue the request as a domain administrator; if set to true, then the requester will be granted access if they are an administrator of...

#### `type HideDriveParams` (struct)

```go
type HideDriveParams struct {
	// DriveID: The ID of the shared drive.
	DriveID string `json:"drive_id"`
}
```

HideDriveParams holds input parameters for [Client.HideDrive] (GOOGLEDRIVE_HIDE_DRIVE).

**Campos:**

- `DriveID` (`string`) — tag ``json:"drive_id"``: DriveID: The ID of the shared drive.

#### `type InsertChildParams` (struct)

```go
type InsertChildParams struct {
	// ID: The ID of the child file to insert into the folder.
	ID string `json:"id"`
	// Alt: Data format for response.
	Alt string `json:"alt,omitzero"`
	// Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
	Key string `json:"key,omitzero"`
	// Xgafv: V1 error format options.
	Xgafv string `json:"xgafv,omitzero"`
	// Fields: Selector specifying which fields to include in a partial response.
	Fields string `json:"fields,omitzero"`
	// Callback: JSONP callback parameter.
	Callback string `json:"callback,omitzero"`
	// FolderID: The ID of the folder.
	FolderID string `json:"folderId"`
	// QuotaUser: Available to use for quota purposes for server-side applications.
	QuotaUser string `json:"quotaUser,omitzero"`
	// UploadType: Legacy upload protocol for media (e.g.
	UploadType string `json:"uploadType,omitzero"`
	// OAuthToken: OAuth 2.0 token for the current user.
	OAuthToken string `json:"oauth_token,omitzero"`
	// PrettyPrint: Returns response with indentations and line breaks.
	PrettyPrint *bool `json:"prettyPrint,omitzero"`
	// AccessToken: OAuth access token.
	AccessToken string `json:"access_token,omitzero"`
	// UploadProtocol: Upload protocol for media (e.g.
	UploadProtocol string `json:"upload_protocol,omitzero"`
	// SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supportsAllDrives,omitzero"`
	// SupportsTeamDrives: Deprecated: Use supportsAllDrives instead.
	SupportsTeamDrives *bool `json:"supportsTeamDrives,omitzero"`
	// EnforceSingleParent: Deprecated: Adding files to multiple folders is no longer supported.
	EnforceSingleParent *bool `json:"enforceSingleParent,omitzero"`
}
```

InsertChildParams holds input parameters for [Client.InsertChild] (GOOGLEDRIVE_INSERT_CHILD).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The ID of the child file to insert into the folder.
- `Alt` (`string`) — tag ``json:"alt,omitzero"``: Alt: Data format for response.
- `Key` (`string`) — tag ``json:"key,omitzero"``: Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
- `Xgafv` (`string`) — tag ``json:"xgafv,omitzero"``: Xgafv: V1 error format options.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Selector specifying which fields to include in a partial response.
- `Callback` (`string`) — tag ``json:"callback,omitzero"``: Callback: JSONP callback parameter.
- `FolderID` (`string`) — tag ``json:"folderId"``: FolderID: The ID of the folder.
- `QuotaUser` (`string`) — tag ``json:"quotaUser,omitzero"``: QuotaUser: Available to use for quota purposes for server-side applications.
- `UploadType` (`string`) — tag ``json:"uploadType,omitzero"``: UploadType: Legacy upload protocol for media (e.g.
- `OAuthToken` (`string`) — tag ``json:"oauth_token,omitzero"``: OAuthToken: OAuth 2.0 token for the current user.
- `PrettyPrint` (`*bool`) — tag ``json:"prettyPrint,omitzero"``: PrettyPrint: Returns response with indentations and line breaks.
- `AccessToken` (`string`) — tag ``json:"access_token,omitzero"``: AccessToken: OAuth access token.
- `UploadProtocol` (`string`) — tag ``json:"upload_protocol,omitzero"``: UploadProtocol: Upload protocol for media (e.g.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supportsAllDrives,omitzero"``: SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
- `SupportsTeamDrives` (`*bool`) — tag ``json:"supportsTeamDrives,omitzero"``: SupportsTeamDrives: Deprecated: Use supportsAllDrives instead.
- `EnforceSingleParent` (`*bool`) — tag ``json:"enforceSingleParent,omitzero"``: EnforceSingleParent: Deprecated: Adding files to multiple folders is no longer supported.

#### `type ListAccessProposalsParams` (struct)

```go
type ListAccessProposalsParams struct {
	// FileID: The ID of the file to list access proposals for.
	FileID string `json:"fileId"`
	// PageSize: The number of results per page.
	PageSize *int64 `json:"pageSize,omitzero"`
	// PageToken: The continuation token on the list of access requests.
	PageToken string `json:"pageToken,omitzero"`
}
```

ListAccessProposalsParams holds input parameters for [Client.ListAccessProposals] (GOOGLEDRIVE_LIST_ACCESS_PROPOSALS).

**Campos:**

- `FileID` (`string`) — tag ``json:"fileId"``: FileID: The ID of the file to list access proposals for.
- `PageSize` (`*int64`) — tag ``json:"pageSize,omitzero"``: PageSize: The number of results per page.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: The continuation token on the list of access requests.

#### `type ListApprovalsParams` (struct)

```go
type ListApprovalsParams struct {
	// FileID: The ID of the file to list approvals for.
	FileID string `json:"fileId"`
	// PageSize: The maximum number of approvals to return per page.
	PageSize *int64 `json:"pageSize,omitzero"`
	// PageToken: A pagination token returned as 'nextPageToken' from a previous list approvals response.
	PageToken string `json:"pageToken,omitzero"`
}
```

ListApprovalsParams holds input parameters for [Client.ListApprovals] (GOOGLEDRIVE_LIST_APPROVALS).

**Campos:**

- `FileID` (`string`) — tag ``json:"fileId"``: FileID: The ID of the file to list approvals for.
- `PageSize` (`*int64`) — tag ``json:"pageSize,omitzero"``: PageSize: The maximum number of approvals to return per page.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: A pagination token returned as 'nextPageToken' from a previous list approvals response.

#### `type ListChangesParams` (struct)

```go
type ListChangesParams struct {
	// Fields: FieldMask selecting the change-list fields to return.
	Fields string `json:"fields,omitzero"`
	// Spaces: A comma-separated list of spaces to query within the corpora.
	Spaces string `json:"spaces,omitzero"`
	// DriveID: The shared drive from which changes will be returned.
	DriveID string `json:"driveId,omitzero"`
	// PageSize: The maximum number of changes to return per page.
	PageSize *int64 `json:"pageSize,omitzero"`
	// PageToken: The token for continuing a previous list request on the next page.
	PageToken string `json:"pageToken,omitzero"`
	// IncludeLabels: A comma-separated list of IDs of labels to include in the `labelInfo` part of the response.
	IncludeLabels string `json:"includeLabels,omitzero"`
	// IncludeRemoved: Whether to include changes indicating that items have been removed from the list of changes, for example by deletion or loss of access.
	IncludeRemoved *bool `json:"includeRemoved,omitzero"`
	// RestrictToMyDrive: Whether to restrict the results to changes inside the My Drive hierarchy.
	RestrictToMyDrive *bool `json:"restrictToMyDrive,omitzero"`
	// SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supportsAllDrives,omitzero"`
	// IncludeCorpusRemovals: Whether changes should include the file resource if the file is still accessible by the user at the time of the request, even when a...
	IncludeCorpusRemovals *bool `json:"includeCorpusRemovals,omitzero"`
	// IncludeItemsFromAllDrives: Whether both My Drive and shared drive items should be included in results.
	IncludeItemsFromAllDrives *bool `json:"includeItemsFromAllDrives,omitzero"`
	// IncludePermissionsForView: Specifies which additional view's permissions to include in the response.
	IncludePermissionsForView string `json:"includePermissionsForView,omitzero"`
}
```

ListChangesParams holds input parameters for [Client.ListChanges] (GOOGLEDRIVE_LIST_CHANGES).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: FieldMask selecting the change-list fields to return.
- `Spaces` (`string`) — tag ``json:"spaces,omitzero"``: Spaces: A comma-separated list of spaces to query within the corpora.
- `DriveID` (`string`) — tag ``json:"driveId,omitzero"``: DriveID: The shared drive from which changes will be returned.
- `PageSize` (`*int64`) — tag ``json:"pageSize,omitzero"``: PageSize: The maximum number of changes to return per page.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: The token for continuing a previous list request on the next page.
- `IncludeLabels` (`string`) — tag ``json:"includeLabels,omitzero"``: IncludeLabels: A comma-separated list of IDs of labels to include in the `labelInfo` part of the response.
- `IncludeRemoved` (`*bool`) — tag ``json:"includeRemoved,omitzero"``: IncludeRemoved: Whether to include changes indicating that items have been removed from the list of changes, for example by deletion or loss of access.
- `RestrictToMyDrive` (`*bool`) — tag ``json:"restrictToMyDrive,omitzero"``: RestrictToMyDrive: Whether to restrict the results to changes inside the My Drive hierarchy.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supportsAllDrives,omitzero"``: SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
- `IncludeCorpusRemovals` (`*bool`) — tag ``json:"includeCorpusRemovals,omitzero"``: IncludeCorpusRemovals: Whether changes should include the file resource if the file is still accessible by the user at the time of the request, even when a...
- `IncludeItemsFromAllDrives` (`*bool`) — tag ``json:"includeItemsFromAllDrives,omitzero"``: IncludeItemsFromAllDrives: Whether both My Drive and shared drive items should be included in results.
- `IncludePermissionsForView` (`string`) — tag ``json:"includePermissionsForView,omitzero"``: IncludePermissionsForView: Specifies which additional view's permissions to include in the response.

#### `type ListChildrenV2Params` (struct)

```go
type ListChildrenV2Params struct {
	// Q: Query string for searching children.
	Q string `json:"q,omitzero"`
	// Alt: Data format for response enum.
	Alt string `json:"alt,omitzero"`
	// Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
	Key string `json:"key,omitzero"`
	// Xgafv: V1 error format enum.
	Xgafv string `json:"xgafv,omitzero"`
	// Fields: Selector specifying which fields to include in a partial response.
	Fields string `json:"fields,omitzero"`
	// OrderBy: A comma-separated list of sort keys.
	OrderBy string `json:"orderBy,omitzero"`
	// Callback: JSONP callback parameter.
	Callback string `json:"callback,omitzero"`
	// FolderID: The ID of the folder.
	FolderID string `json:"folderId"`
	// PageToken: Page token for children.
	PageToken string `json:"pageToken,omitzero"`
	// QuotaUser: Available to use for quota purposes for server-side applications.
	QuotaUser string `json:"quotaUser,omitzero"`
	// MaxResults: Maximum number of children to return.
	MaxResults *int64 `json:"maxResults,omitzero"`
	// UploadType: Legacy upload protocol for media (e.g.
	UploadType string `json:"uploadType,omitzero"`
	// OAuthToken: OAuth 2.0 token for the current user.
	OAuthToken string `json:"oauth_token,omitzero"`
	// PrettyPrint: Returns response with indentations and line breaks.
	PrettyPrint *bool `json:"prettyPrint,omitzero"`
	// AccessToken: OAuth access token.
	AccessToken string `json:"access_token,omitzero"`
	// UploadProtocol: Upload protocol for media (e.g.
	UploadProtocol string `json:"upload_protocol,omitzero"`
}
```

ListChildrenV2Params holds input parameters for [Client.ListChildrenV2] (GOOGLEDRIVE_LIST_CHILDREN_V2).

**Campos:**

- `Q` (`string`) — tag ``json:"q,omitzero"``: Q: Query string for searching children.
- `Alt` (`string`) — tag ``json:"alt,omitzero"``: Alt: Data format for response enum.
- `Key` (`string`) — tag ``json:"key,omitzero"``: Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
- `Xgafv` (`string`) — tag ``json:"xgafv,omitzero"``: Xgafv: V1 error format enum.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Selector specifying which fields to include in a partial response.
- `OrderBy` (`string`) — tag ``json:"orderBy,omitzero"``: OrderBy: A comma-separated list of sort keys.
- `Callback` (`string`) — tag ``json:"callback,omitzero"``: Callback: JSONP callback parameter.
- `FolderID` (`string`) — tag ``json:"folderId"``: FolderID: The ID of the folder.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Page token for children.
- `QuotaUser` (`string`) — tag ``json:"quotaUser,omitzero"``: QuotaUser: Available to use for quota purposes for server-side applications.
- `MaxResults` (`*int64`) — tag ``json:"maxResults,omitzero"``: MaxResults: Maximum number of children to return.
- `UploadType` (`string`) — tag ``json:"uploadType,omitzero"``: UploadType: Legacy upload protocol for media (e.g.
- `OAuthToken` (`string`) — tag ``json:"oauth_token,omitzero"``: OAuthToken: OAuth 2.0 token for the current user.
- `PrettyPrint` (`*bool`) — tag ``json:"prettyPrint,omitzero"``: PrettyPrint: Returns response with indentations and line breaks.
- `AccessToken` (`string`) — tag ``json:"access_token,omitzero"``: AccessToken: OAuth access token.
- `UploadProtocol` (`string`) — tag ``json:"upload_protocol,omitzero"``: UploadProtocol: Upload protocol for media (e.g.

#### `type ListCommentsParams` (struct)

```go
type ListCommentsParams struct {
	// Fields: A comma-separated list of fields to include in the response.
	Fields string `json:"fields,omitzero"`
	// FileID: The ID of the file.
	FileID string `json:"fileId"`
	// PageSize: The maximum number of comments to return per page.
	PageSize *int64 `json:"pageSize,omitzero"`
	// PageToken: The token for continuing a previous list request on the next page.
	PageToken string `json:"pageToken,omitzero"`
	// IncludeDeleted: Whether to include deleted comments.
	IncludeDeleted *bool `json:"includeDeleted,omitzero"`
	// StartModifiedTime: The minimum value of 'modifiedTime' for the result comments (RFC 3339 date-time).
	StartModifiedTime string `json:"startModifiedTime,omitzero"`
}
```

ListCommentsParams holds input parameters for [Client.ListComments] (GOOGLEDRIVE_LIST_COMMENTS).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: A comma-separated list of fields to include in the response.
- `FileID` (`string`) — tag ``json:"fileId"``: FileID: The ID of the file.
- `PageSize` (`*int64`) — tag ``json:"pageSize,omitzero"``: PageSize: The maximum number of comments to return per page.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: The token for continuing a previous list request on the next page.
- `IncludeDeleted` (`*bool`) — tag ``json:"includeDeleted,omitzero"``: IncludeDeleted: Whether to include deleted comments.
- `StartModifiedTime` (`string`) — tag ``json:"startModifiedTime,omitzero"``: StartModifiedTime: The minimum value of 'modifiedTime' for the result comments (RFC 3339 date-time).

#### `type ListFileLabelsParams` (struct)

```go
type ListFileLabelsParams struct {
	// FileID: The ID of the file.
	FileID string `json:"file_id"`
	// PageToken: Token to retrieve a specific page of results.
	PageToken string `json:"page_token,omitzero"`
	// MaxResults: The maximum number of labels to return per page.
	MaxResults *int64 `json:"max_results,omitzero"`
}
```

ListFileLabelsParams holds input parameters for [Client.ListFileLabels] (GOOGLEDRIVE_LIST_FILE_LABELS).

**Campos:**

- `FileID` (`string`) — tag ``json:"file_id"``: FileID: The ID of the file.
- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: Token to retrieve a specific page of results.
- `MaxResults` (`*int64`) — tag ``json:"max_results,omitzero"``: MaxResults: The maximum number of labels to return per page.

#### `type ListFilePropertiesParams` (struct)

```go
type ListFilePropertiesParams struct {
	// Alt: Data format for response.
	Alt string `json:"alt,omitzero"`
	// Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
	Key string `json:"key,omitzero"`
	// Xgafv: V1 error format values.
	Xgafv string `json:"xgafv,omitzero"`
	// Fields: Selector specifying which fields to include in a partial response.
	Fields string `json:"fields,omitzero"`
	// FileID: The ID of the file.
	FileID string `json:"fileId"`
	// Callback: JSONP callback function name.
	Callback string `json:"callback,omitzero"`
	// QuotaUser: Available to use for quota purposes for server-side applications.
	QuotaUser string `json:"quotaUser,omitzero"`
	// UploadType: Legacy upload protocol for media (e.g.
	UploadType string `json:"uploadType,omitzero"`
	// OAuthToken: OAuth 2.0 token for the current user.
	OAuthToken string `json:"oauth_token,omitzero"`
	// PrettyPrint: Returns response with indentations and line breaks.
	PrettyPrint *bool `json:"prettyPrint,omitzero"`
	// AccessToken: OAuth access token.
	AccessToken string `json:"access_token,omitzero"`
	// UploadProtocol: Upload protocol for media (e.g.
	UploadProtocol string `json:"upload_protocol,omitzero"`
}
```

ListFilePropertiesParams holds input parameters for [Client.ListFileProperties] (GOOGLEDRIVE_LIST_FILE_PROPERTIES).

**Campos:**

- `Alt` (`string`) — tag ``json:"alt,omitzero"``: Alt: Data format for response.
- `Key` (`string`) — tag ``json:"key,omitzero"``: Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
- `Xgafv` (`string`) — tag ``json:"xgafv,omitzero"``: Xgafv: V1 error format values.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Selector specifying which fields to include in a partial response.
- `FileID` (`string`) — tag ``json:"fileId"``: FileID: The ID of the file.
- `Callback` (`string`) — tag ``json:"callback,omitzero"``: Callback: JSONP callback function name.
- `QuotaUser` (`string`) — tag ``json:"quotaUser,omitzero"``: QuotaUser: Available to use for quota purposes for server-side applications.
- `UploadType` (`string`) — tag ``json:"uploadType,omitzero"``: UploadType: Legacy upload protocol for media (e.g.
- `OAuthToken` (`string`) — tag ``json:"oauth_token,omitzero"``: OAuthToken: OAuth 2.0 token for the current user.
- `PrettyPrint` (`*bool`) — tag ``json:"prettyPrint,omitzero"``: PrettyPrint: Returns response with indentations and line breaks.
- `AccessToken` (`string`) — tag ``json:"access_token,omitzero"``: AccessToken: OAuth access token.
- `UploadProtocol` (`string`) — tag ``json:"upload_protocol,omitzero"``: UploadProtocol: Upload protocol for media (e.g.

#### `type ListFilesParams` (struct)

```go
type ListFilesParams struct {
	// Q: A query string for filtering the file results.
	Q string `json:"q,omitzero"`
	// Fields: Selector specifying which file fields to include in the response.
	Fields string `json:"fields,omitzero"`
	// Spaces: A comma-separated list of spaces to query within the corpora.
	Spaces string `json:"spaces,omitzero"`
	// Corpora: Specifies the bodies of items (files/documents) to which the query applies.
	Corpora string `json:"corpora,omitzero"`
	// DriveID: The ID of the shared drive to search.
	DriveID string `json:"driveId,omitzero"`
	// OrderBy: A comma-separated list of sort keys.
	OrderBy string `json:"orderBy,omitzero"`
	// FolderID: ID of a specific folder to list files from.
	FolderID string `json:"folderId,omitzero"`
	// PageSize: The maximum number of files to return per page.
	PageSize *int64 `json:"pageSize,omitzero"`
	// PageToken: The token for continuing a previous list request on the next page.
	PageToken string `json:"pageToken,omitzero"`
	// IncludeLabels: A comma-separated list of label IDs to include in the `labelInfo` part of the response for each file.
	IncludeLabels string `json:"includeLabels,omitzero"`
	// SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supportsAllDrives,omitzero"`
	// IncludeItemsFromAllDrives: Whether to include items from both My Drive and shared drives.
	IncludeItemsFromAllDrives *bool `json:"includeItemsFromAllDrives,omitzero"`
	// IncludePermissionsForView: Include additional permissions for a specific view.
	IncludePermissionsForView string `json:"includePermissionsForView,omitzero"`
}
```

ListFilesParams holds input parameters for [Client.ListFiles] (GOOGLEDRIVE_LIST_FILES).

**Campos:**

- `Q` (`string`) — tag ``json:"q,omitzero"``: Q: A query string for filtering the file results.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Selector specifying which file fields to include in the response.
- `Spaces` (`string`) — tag ``json:"spaces,omitzero"``: Spaces: A comma-separated list of spaces to query within the corpora.
- `Corpora` (`string`) — tag ``json:"corpora,omitzero"``: Corpora: Specifies the bodies of items (files/documents) to which the query applies.
- `DriveID` (`string`) — tag ``json:"driveId,omitzero"``: DriveID: The ID of the shared drive to search.
- `OrderBy` (`string`) — tag ``json:"orderBy,omitzero"``: OrderBy: A comma-separated list of sort keys.
- `FolderID` (`string`) — tag ``json:"folderId,omitzero"``: FolderID: ID of a specific folder to list files from.
- `PageSize` (`*int64`) — tag ``json:"pageSize,omitzero"``: PageSize: The maximum number of files to return per page.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: The token for continuing a previous list request on the next page.
- `IncludeLabels` (`string`) — tag ``json:"includeLabels,omitzero"``: IncludeLabels: A comma-separated list of label IDs to include in the `labelInfo` part of the response for each file.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supportsAllDrives,omitzero"``: SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
- `IncludeItemsFromAllDrives` (`*bool`) — tag ``json:"includeItemsFromAllDrives,omitzero"``: IncludeItemsFromAllDrives: Whether to include items from both My Drive and shared drives.
- `IncludePermissionsForView` (`string`) — tag ``json:"includePermissionsForView,omitzero"``: IncludePermissionsForView: Include additional permissions for a specific view.

#### `type ListFormResponsesParams` (struct)

```go
type ListFormResponsesParams struct {
	// Filter: Filter responses by submission time.
	Filter string `json:"filter,omitzero"`
	// FormID: The ID of the Google Form whose responses to list.
	FormID string `json:"form_id"`
	// PageSize: The maximum number of responses to return on this page, from 1 to 5000.
	PageSize *int64 `json:"page_size,omitzero"`
	// PageToken: The exact next_page_token returned by a previous call.
	PageToken string `json:"page_token,omitzero"`
}
```

ListFormResponsesParams holds input parameters for [Client.ListFormResponses] (GOOGLEDRIVE_LIST_FORM_RESPONSES).

**Campos:**

- `Filter` (`string`) — tag ``json:"filter,omitzero"``: Filter: Filter responses by submission time.
- `FormID` (`string`) — tag ``json:"form_id"``: FormID: The ID of the Google Form whose responses to list.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The maximum number of responses to return on this page, from 1 to 5000.
- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: The exact next_page_token returned by a previous call.

#### `type ListLabelDefinitionsParams` (struct)

```go
type ListLabelDefinitionsParams struct {
	// Customer: Customer resource name to scope the request to, such as customers/123abc789.
	Customer string `json:"customer,omitzero"`
	// PageSize: Maximum number of labels to return.
	PageSize *int64 `json:"page_size,omitzero"`
	// PageToken: Exact next-page token returned by an earlier call.
	PageToken string `json:"page_token,omitzero"`
	// MinimumRole: Minimum role the current user must have on returned labels.
	MinimumRole string `json:"minimum_role,omitzero"`
	// LanguageCode: BCP-47 language code used to evaluate localized field labels.
	LanguageCode string `json:"language_code,omitzero"`
	// PublishedOnly: Whether to return only current published label revisions.
	PublishedOnly *bool `json:"published_only,omitzero"`
}
```

ListLabelDefinitionsParams holds input parameters for [Client.ListLabelDefinitions] (GOOGLEDRIVE_LIST_LABEL_DEFINITIONS).

**Campos:**

- `Customer` (`string`) — tag ``json:"customer,omitzero"``: Customer: Customer resource name to scope the request to, such as customers/123abc789.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Maximum number of labels to return.
- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: Exact next-page token returned by an earlier call.
- `MinimumRole` (`string`) — tag ``json:"minimum_role,omitzero"``: MinimumRole: Minimum role the current user must have on returned labels.
- `LanguageCode` (`string`) — tag ``json:"language_code,omitzero"``: LanguageCode: BCP-47 language code used to evaluate localized field labels.
- `PublishedOnly` (`*bool`) — tag ``json:"published_only,omitzero"``: PublishedOnly: Whether to return only current published label revisions.

#### `type ListPermissionsParams` (struct)

```go
type ListPermissionsParams struct {
	// Fields: FieldMask selecting the permission-list fields to return.
	Fields string `json:"fields,omitzero"`
	// FileID: The ID of the file or shared drive.
	FileID string `json:"fileId"`
	// PageSize: The maximum number of permissions to return per page.
	PageSize *int64 `json:"pageSize,omitzero"`
	// PageToken: The token for continuing a previous list request on the next page.
	PageToken string `json:"pageToken,omitzero"`
	// SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supportsAllDrives,omitzero"`
	// UseDomainAdminAccess: Issue the request as a domain administrator; if set to true, then theRequester will be granted access if the file ID parameter refers to...
	UseDomainAdminAccess *bool `json:"useDomainAdminAccess,omitzero"`
	// IncludePermissionsForView: Specifies which additional view's permissions to include in the response.
	IncludePermissionsForView string `json:"includePermissionsForView,omitzero"`
}
```

ListPermissionsParams holds input parameters for [Client.ListPermissions] (GOOGLEDRIVE_LIST_PERMISSIONS).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: FieldMask selecting the permission-list fields to return.
- `FileID` (`string`) — tag ``json:"fileId"``: FileID: The ID of the file or shared drive.
- `PageSize` (`*int64`) — tag ``json:"pageSize,omitzero"``: PageSize: The maximum number of permissions to return per page.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: The token for continuing a previous list request on the next page.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supportsAllDrives,omitzero"``: SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
- `UseDomainAdminAccess` (`*bool`) — tag ``json:"useDomainAdminAccess,omitzero"``: UseDomainAdminAccess: Issue the request as a domain administrator; if set to true, then theRequester will be granted access if the file ID parameter refers to...
- `IncludePermissionsForView` (`string`) — tag ``json:"includePermissionsForView,omitzero"``: IncludePermissionsForView: Specifies which additional view's permissions to include in the response.

#### `type ListRepliesParams` (struct)

```go
type ListRepliesParams struct {
	// Fields: Selector specifying which fields to include in a partial response.
	Fields string `json:"fields,omitzero"`
	// FileID: The ID of the file.
	FileID string `json:"file_id"`
	// PageSize: The maximum number of replies to return per page.
	PageSize *int64 `json:"page_size,omitzero"`
	// CommentID: The ID of the comment.
	CommentID string `json:"comment_id"`
	// PageToken: The token for continuing a previous list request on the next page.
	PageToken string `json:"page_token,omitzero"`
	// IncludeDeleted: Whether to include deleted replies.
	IncludeDeleted *bool `json:"include_deleted,omitzero"`
}
```

ListRepliesParams holds input parameters for [Client.ListReplies] (GOOGLEDRIVE_LIST_REPLIES).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Selector specifying which fields to include in a partial response.
- `FileID` (`string`) — tag ``json:"file_id"``: FileID: The ID of the file.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The maximum number of replies to return per page.
- `CommentID` (`string`) — tag ``json:"comment_id"``: CommentID: The ID of the comment.
- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: The token for continuing a previous list request on the next page.
- `IncludeDeleted` (`*bool`) — tag ``json:"include_deleted,omitzero"``: IncludeDeleted: Whether to include deleted replies.

#### `type ListRevisionsParams` (struct)

```go
type ListRevisionsParams struct {
	// FileID: The ID of the file.
	FileID string `json:"fileId"`
	// PageSize: The maximum number of revisions to return per page.
	PageSize *int64 `json:"pageSize,omitzero"`
	// PageToken: The token for continuing a previous list request on the next page.
	PageToken string `json:"pageToken,omitzero"`
	// SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supportsAllDrives,omitzero"`
}
```

ListRevisionsParams holds input parameters for [Client.ListRevisions] (GOOGLEDRIVE_LIST_REVISIONS).

**Campos:**

- `FileID` (`string`) — tag ``json:"fileId"``: FileID: The ID of the file.
- `PageSize` (`*int64`) — tag ``json:"pageSize,omitzero"``: PageSize: The maximum number of revisions to return per page.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: The token for continuing a previous list request on the next page.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supportsAllDrives,omitzero"``: SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.

#### `type ListSharedDrivesParams` (struct)

```go
type ListSharedDrivesParams struct {
	// Q: Query string for searching shared drives using Google Drive query syntax (e.g., "name contains 'ProjectX'" or "createdTime >...
	Q string `json:"q,omitzero"`
	// Fields: FieldMask selecting the shared-drive list fields to return.
	Fields string `json:"fields,omitzero"`
	// PageSize: Maximum number of shared drives to return per page.
	PageSize *int64 `json:"pageSize,omitzero"`
	// PageToken: Page token for shared drives.
	PageToken string `json:"pageToken,omitzero"`
	// UseDomainAdminAccess: Issue the request as a domain administrator.
	UseDomainAdminAccess *bool `json:"useDomainAdminAccess,omitzero"`
}
```

ListSharedDrivesParams holds input parameters for [Client.ListSharedDrives] (GOOGLEDRIVE_LIST_SHARED_DRIVES).

**Campos:**

- `Q` (`string`) — tag ``json:"q,omitzero"``: Q: Query string for searching shared drives using Google Drive query syntax (e.g., "name contains 'ProjectX'" or "createdTime >...
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: FieldMask selecting the shared-drive list fields to return.
- `PageSize` (`*int64`) — tag ``json:"pageSize,omitzero"``: PageSize: Maximum number of shared drives to return per page.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Page token for shared drives.
- `UseDomainAdminAccess` (`*bool`) — tag ``json:"useDomainAdminAccess,omitzero"``: UseDomainAdminAccess: Issue the request as a domain administrator.

#### `type ListTeamDrivesParams` (struct)

```go
type ListTeamDrivesParams struct {
	// Q: Query string for searching Team Drives.
	Q string `json:"q,omitzero"`
	// Alt: Data format for response.
	Alt string `json:"alt,omitzero"`
	// Key: API key. Your API key identifies your project and provides you with API access, quota, and reports.
	Key string `json:"key,omitzero"`
	// Xgafv: V1 error format values.
	Xgafv string `json:"xgafv,omitzero"`
	// Fields: Selector specifying which fields to include in a partial response.
	Fields string `json:"fields,omitzero"`
	// Callback: JSONP callback.
	Callback string `json:"callback,omitzero"`
	// PageSize: Maximum number of Team Drives to return per page.
	PageSize *int64 `json:"pageSize,omitzero"`
	// PageToken: Page token for Team Drives.
	PageToken string `json:"pageToken,omitzero"`
	// QuotaUser: Available to use for quota purposes for server-side applications.
	QuotaUser string `json:"quotaUser,omitzero"`
	// UploadType: Legacy upload protocol for media (e.g.
	UploadType string `json:"uploadType,omitzero"`
	// OAuthToken: OAuth 2.0 token for the current user.
	OAuthToken string `json:"oauth_token,omitzero"`
	// PrettyPrint: Returns response with indentations and line breaks.
	PrettyPrint *bool `json:"prettyPrint,omitzero"`
	// AccessToken: OAuth access token.
	AccessToken string `json:"access_token,omitzero"`
	// UploadProtocol: Upload protocol for media (e.g.
	UploadProtocol string `json:"upload_protocol,omitzero"`
	// UseDomainAdminAccess: Issue the request as a domain administrator; if set to true, then all Team Drives of the domain in which the requester is an...
	UseDomainAdminAccess *bool `json:"useDomainAdminAccess,omitzero"`
}
```

ListTeamDrivesParams holds input parameters for [Client.ListTeamDrives] (GOOGLEDRIVE_LIST_TEAM_DRIVES).

**Campos:**

- `Q` (`string`) — tag ``json:"q,omitzero"``: Q: Query string for searching Team Drives.
- `Alt` (`string`) — tag ``json:"alt,omitzero"``: Alt: Data format for response.
- `Key` (`string`) — tag ``json:"key,omitzero"``: Key: API key. Your API key identifies your project and provides you with API access, quota, and reports.
- `Xgafv` (`string`) — tag ``json:"xgafv,omitzero"``: Xgafv: V1 error format values.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Selector specifying which fields to include in a partial response.
- `Callback` (`string`) — tag ``json:"callback,omitzero"``: Callback: JSONP callback.
- `PageSize` (`*int64`) — tag ``json:"pageSize,omitzero"``: PageSize: Maximum number of Team Drives to return per page.
- `PageToken` (`string`) — tag ``json:"pageToken,omitzero"``: PageToken: Page token for Team Drives.
- `QuotaUser` (`string`) — tag ``json:"quotaUser,omitzero"``: QuotaUser: Available to use for quota purposes for server-side applications.
- `UploadType` (`string`) — tag ``json:"uploadType,omitzero"``: UploadType: Legacy upload protocol for media (e.g.
- `OAuthToken` (`string`) — tag ``json:"oauth_token,omitzero"``: OAuthToken: OAuth 2.0 token for the current user.
- `PrettyPrint` (`*bool`) — tag ``json:"prettyPrint,omitzero"``: PrettyPrint: Returns response with indentations and line breaks.
- `AccessToken` (`string`) — tag ``json:"access_token,omitzero"``: AccessToken: OAuth access token.
- `UploadProtocol` (`string`) — tag ``json:"upload_protocol,omitzero"``: UploadProtocol: Upload protocol for media (e.g.
- `UseDomainAdminAccess` (`*bool`) — tag ``json:"useDomainAdminAccess,omitzero"``: UseDomainAdminAccess: Issue the request as a domain administrator; if set to true, then all Team Drives of the domain in which the requester is an...

#### `type MakeFolderRequest` (struct)

```go
type MakeFolderRequest struct {
	// Name is the new folder name (required).
	Name string
	// ParentID is the optional parent folder ID.
	ParentID string
}
```

MakeFolderRequest configures [Client.MakeFolder].

**Campos:**

- `Name` (`string`): Name is the new folder name (required).
- `ParentID` (`string`): ParentID is the optional parent folder ID.

#### `type MakeFolderResult` (struct)

```go
type MakeFolderResult struct {
	// FolderID is the created Google Drive folder ID.
	FolderID string
	// Name is the folder name reported by Google Drive.
	Name string
	// WebViewLink is the browser link to the folder when available.
	WebViewLink string
	// Parents lists parent folder IDs when available.
	Parents []string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw preserves the original JSON data returned by GOOGLEDRIVE_CREATE_FOLDER.
	Raw json.RawMessage
}
```

MakeFolderResult holds the created folder metadata from [Client.MakeFolder].

**Campos:**

- `FolderID` (`string`): FolderID is the created Google Drive folder ID.
- `Name` (`string`): Name is the folder name reported by Google Drive.
- `WebViewLink` (`string`): WebViewLink is the browser link to the folder when available.
- `Parents` (`[]string`): Parents lists parent folder IDs when available.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw preserves the original JSON data returned by GOOGLEDRIVE_CREATE_FOLDER.

#### `type ModifyFileLabelsParams` (struct)

```go
type ModifyFileLabelsParams struct {
	// Kind: This is always drive#modifyLabelsRequest.
	Kind string `json:"kind,omitzero"`
	// FileID: The ID of the file.
	FileID string `json:"file_id"`
	// LabelModifications: The list of modifications to apply to the labels on the file.
	LabelModifications []json.RawMessage `json:"label_modifications"`
}
```

ModifyFileLabelsParams holds input parameters for [Client.ModifyFileLabels] (GOOGLEDRIVE_MODIFY_FILE_LABELS).

**Campos:**

- `Kind` (`string`) — tag ``json:"kind,omitzero"``: Kind: This is always drive#modifyLabelsRequest.
- `FileID` (`string`) — tag ``json:"file_id"``: FileID: The ID of the file.
- `LabelModifications` (`[]json.RawMessage`) — tag ``json:"label_modifications"``: LabelModifications: The list of modifications to apply to the labels on the file.

#### `type MoveFileParams` (struct)

```go
type MoveFileParams struct {
	// FileID: The ID of the file to move.
	FileID string `json:"file_id"`
	// AddParents: The ID of the single destination folder (e.g., '1FmTIJYwTENUDXOKyNJp7OmcRBvP_6DmT').
	AddParents string `json:"add_parents,omitzero"`
	// OcrLanguage: A language hint for OCR processing during image import (ISO 639-1 code).
	OcrLanguage string `json:"ocr_language,omitzero"`
	// IncludeLabels: A comma-separated list of IDs of labels to include in the `labelInfo` part of the response.
	IncludeLabels string `json:"include_labels,omitzero"`
	// RemoveParents: A comma-separated list of current parent folder IDs to remove.
	RemoveParents string `json:"remove_parents,omitzero"`
	// SupportsAllDrives: Whether the request supports both My Drive and shared drives.
	SupportsAllDrives *bool `json:"supports_all_drives,omitzero"`
	// KeepRevisionForever: Whether to set the 'keepForever' field in the new head revision.
	KeepRevisionForever *bool `json:"keep_revision_forever,omitzero"`
	// IncludePermissionsForView: Specifies which additional view's permissions to include in the response.
	IncludePermissionsForView string `json:"include_permissions_for_view,omitzero"`
	// UseContentAsIndexableText: Whether to use the uploaded content as indexable text.
	UseContentAsIndexableText *bool `json:"use_content_as_indexable_text,omitzero"`
}
```

MoveFileParams holds input parameters for [Client.MoveFile] (GOOGLEDRIVE_MOVE_FILE).

**Campos:**

- `FileID` (`string`) — tag ``json:"file_id"``: FileID: The ID of the file to move.
- `AddParents` (`string`) — tag ``json:"add_parents,omitzero"``: AddParents: The ID of the single destination folder (e.g., '1FmTIJYwTENUDXOKyNJp7OmcRBvP_6DmT').
- `OcrLanguage` (`string`) — tag ``json:"ocr_language,omitzero"``: OcrLanguage: A language hint for OCR processing during image import (ISO 639-1 code).
- `IncludeLabels` (`string`) — tag ``json:"include_labels,omitzero"``: IncludeLabels: A comma-separated list of IDs of labels to include in the `labelInfo` part of the response.
- `RemoveParents` (`string`) — tag ``json:"remove_parents,omitzero"``: RemoveParents: A comma-separated list of current parent folder IDs to remove.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supports_all_drives,omitzero"``: SupportsAllDrives: Whether the request supports both My Drive and shared drives.
- `KeepRevisionForever` (`*bool`) — tag ``json:"keep_revision_forever,omitzero"``: KeepRevisionForever: Whether to set the 'keepForever' field in the new head revision.
- `IncludePermissionsForView` (`string`) — tag ``json:"include_permissions_for_view,omitzero"``: IncludePermissionsForView: Specifies which additional view's permissions to include in the response.
- `UseContentAsIndexableText` (`*bool`) — tag ``json:"use_content_as_indexable_text,omitzero"``: UseContentAsIndexableText: Whether to use the uploaded content as indexable text.

#### `type Option` (named)

```go
type Option func(*Client) error
```

Option configures a Google Drive [Client] created by [NewClient].

**Construtores:**

```go
func WithConnectedAccountID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithConnectedAccountID sets the default Composio connected account ID
(for example, "ca_...") sent with every Google Drive tool execution.

```go
func WithUserID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithUserID sets the default Composio end-user ID sent with every Google Drive
tool execution.

```go
func WithVersion(version string) Option
```

- **Parâmetros:** `version string`
- **Retornos:** `Option`

WithVersion overrides the pinned Composio Google Drive toolkit version
(default [DefaultVersion]).

#### `type ParseFileParams` (struct)

```go
type ParseFileParams struct {
	// FileID: The unique ID of the file stored in Google Drive that you want to export or download.
	FileID string `json:"file_id"`
	// MIMEType: Target MIME type for exporting Google Workspace files only.
	MIMEType string `json:"mime_type,omitzero"`
}
```

ParseFileParams holds input parameters for [Client.ParseFile] (GOOGLEDRIVE_PARSE_FILE).

**Campos:**

- `FileID` (`string`) — tag ``json:"file_id"``: FileID: The unique ID of the file stored in Google Drive that you want to export or download.
- `MIMEType` (`string`) — tag ``json:"mime_type,omitzero"``: MIMEType: Target MIME type for exporting Google Workspace files only.

#### `type PatchPermissionParams` (struct)

```go
type PatchPermissionParams struct {
	// Role: Permission roles that can be granted in Google Drive.
	Role string `json:"role,omitzero"`
	// FileID: The ID for the file or shared drive.
	FileID string `json:"file_id"`
	// WithLink: Whether the link is required for this permission.
	WithLink *bool `json:"with_link,omitzero"`
	// PermissionID: The ID for the permission.
	PermissionID string `json:"permission_id"`
	// ExpirationDate: The time at which this permission will expire (RFC 3339 date-time).
	ExpirationDate string `json:"expiration_date,omitzero"`
	// AdditionalRoles: Additional roles for this user.
	AdditionalRoles []string `json:"additional_roles,omitzero"`
	// RemoveExpiration: Whether to remove the expiration date.
	RemoveExpiration *bool `json:"remove_expiration,omitzero"`
	// TransferOwnership: Whether changing a role to 'owner' downgrades the current owners to writers.
	TransferOwnership *bool `json:"transfer_ownership,omitzero"`
	// SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supports_all_drives,omitzero"`
	// UseDomainAdminAccess: Issue the request as a domain administrator; if set to true, then the requester will be granted access if the file ID parameter refers...
	UseDomainAdminAccess *bool `json:"use_domain_admin_access,omitzero"`
}
```

PatchPermissionParams holds input parameters for [Client.PatchPermission] (GOOGLEDRIVE_PATCH_PERMISSION).

**Campos:**

- `Role` (`string`) — tag ``json:"role,omitzero"``: Role: Permission roles that can be granted in Google Drive.
- `FileID` (`string`) — tag ``json:"file_id"``: FileID: The ID for the file or shared drive.
- `WithLink` (`*bool`) — tag ``json:"with_link,omitzero"``: WithLink: Whether the link is required for this permission.
- `PermissionID` (`string`) — tag ``json:"permission_id"``: PermissionID: The ID for the permission.
- `ExpirationDate` (`string`) — tag ``json:"expiration_date,omitzero"``: ExpirationDate: The time at which this permission will expire (RFC 3339 date-time).
- `AdditionalRoles` (`[]string`) — tag ``json:"additional_roles,omitzero"``: AdditionalRoles: Additional roles for this user.
- `RemoveExpiration` (`*bool`) — tag ``json:"remove_expiration,omitzero"``: RemoveExpiration: Whether to remove the expiration date.
- `TransferOwnership` (`*bool`) — tag ``json:"transfer_ownership,omitzero"``: TransferOwnership: Whether changing a role to 'owner' downgrades the current owners to writers.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supports_all_drives,omitzero"``: SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
- `UseDomainAdminAccess` (`*bool`) — tag ``json:"use_domain_admin_access,omitzero"``: UseDomainAdminAccess: Issue the request as a domain administrator; if set to true, then the requester will be granted access if the file ID parameter refers...

#### `type PatchPropertyParams` (struct)

```go
type PatchPropertyParams struct {
	// Alt: Data format for response.
	Alt string `json:"alt,omitzero"`
	// Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
	Key string `json:"key,omitzero"`
	// Value: The value of this property.
	Value string `json:"value,omitzero"`
	// Xgafv: V1 error format values.
	Xgafv string `json:"xgafv,omitzero"`
	// Fields: Selector specifying which fields to include in a partial response.
	Fields string `json:"fields,omitzero"`
	// FileID: The ID of the file.
	FileID string `json:"fileId"`
	// Callback: JSONP callback function name.
	Callback string `json:"callback,omitzero"`
	// QuotaUser: Available to use for quota purposes for server-side applications.
	QuotaUser string `json:"quotaUser,omitzero"`
	// UploadType: Legacy upload protocol for media (e.g.
	UploadType string `json:"uploadType,omitzero"`
	// Visibility: Property visibility values.
	Visibility string `json:"visibility,omitzero"`
	// OAuthToken: OAuth 2.0 token for the current user.
	OAuthToken string `json:"oauth_token,omitzero"`
	// PrettyPrint: Returns response with indentations and line breaks.
	PrettyPrint *bool `json:"prettyPrint,omitzero"`
	// PropertyKey: The key of the property to update.
	PropertyKey string `json:"propertyKey"`
	// AccessToken: OAuth access token.
	AccessToken string `json:"access_token,omitzero"`
	// UploadProtocol: Upload protocol for media (e.g.
	UploadProtocol string `json:"upload_protocol,omitzero"`
}
```

PatchPropertyParams holds input parameters for [Client.PatchProperty] (GOOGLEDRIVE_PATCH_PROPERTY).

**Campos:**

- `Alt` (`string`) — tag ``json:"alt,omitzero"``: Alt: Data format for response.
- `Key` (`string`) — tag ``json:"key,omitzero"``: Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
- `Value` (`string`) — tag ``json:"value,omitzero"``: Value: The value of this property.
- `Xgafv` (`string`) — tag ``json:"xgafv,omitzero"``: Xgafv: V1 error format values.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Selector specifying which fields to include in a partial response.
- `FileID` (`string`) — tag ``json:"fileId"``: FileID: The ID of the file.
- `Callback` (`string`) — tag ``json:"callback,omitzero"``: Callback: JSONP callback function name.
- `QuotaUser` (`string`) — tag ``json:"quotaUser,omitzero"``: QuotaUser: Available to use for quota purposes for server-side applications.
- `UploadType` (`string`) — tag ``json:"uploadType,omitzero"``: UploadType: Legacy upload protocol for media (e.g.
- `Visibility` (`string`) — tag ``json:"visibility,omitzero"``: Visibility: Property visibility values.
- `OAuthToken` (`string`) — tag ``json:"oauth_token,omitzero"``: OAuthToken: OAuth 2.0 token for the current user.
- `PrettyPrint` (`*bool`) — tag ``json:"prettyPrint,omitzero"``: PrettyPrint: Returns response with indentations and line breaks.
- `PropertyKey` (`string`) — tag ``json:"propertyKey"``: PropertyKey: The key of the property to update.
- `AccessToken` (`string`) — tag ``json:"access_token,omitzero"``: AccessToken: OAuth access token.
- `UploadProtocol` (`string`) — tag ``json:"upload_protocol,omitzero"``: UploadProtocol: Upload protocol for media (e.g.

#### `type ProviderError` (struct)

```go
type ProviderError struct {
	// ToolSlug is the executed Google Drive tool slug.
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

ProviderError represents a failure that originated in the Google Drive API
while executing a Composio Google Drive tool. It wraps the underlying
[*composio.ToolExecutionError] (which already redacts request secrets and
personal data) and adds upstream provider fields such as Code and Status.

**Campos:**

- `ToolSlug` (`string`): ToolSlug is the executed Google Drive tool slug.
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

#### `type ReadSpreadsheetValuesParams` (struct)

```go
type ReadSpreadsheetValuesParams struct {
	// Ranges: One or more A1 or R1C1 ranges to read.
	Ranges []string `json:"ranges"`
	// SpreadsheetID: The ID of the Google spreadsheet, found in its URL between '/d/' and '/edit'.
	SpreadsheetID string `json:"spreadsheet_id"`
	// MajorDimension: Whether each inner values array represents a row or a column.
	MajorDimension string `json:"major_dimension,omitzero"`
	// ValueRenderOption: How values are represented.
	ValueRenderOption string `json:"value_render_option,omitzero"`
	// DateTimeRenderOption: How dates, times, and durations are represented when values are not formatted.
	DateTimeRenderOption string `json:"date_time_render_option,omitzero"`
}
```

ReadSpreadsheetValuesParams holds input parameters for [Client.ReadSpreadsheetValues] (GOOGLEDRIVE_READ_SPREADSHEET_VALUES).

**Campos:**

- `Ranges` (`[]string`) — tag ``json:"ranges"``: Ranges: One or more A1 or R1C1 ranges to read.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The ID of the Google spreadsheet, found in its URL between '/d/' and '/edit'.
- `MajorDimension` (`string`) — tag ``json:"major_dimension,omitzero"``: MajorDimension: Whether each inner values array represents a row or a column.
- `ValueRenderOption` (`string`) — tag ``json:"value_render_option,omitzero"``: ValueRenderOption: How values are represented.
- `DateTimeRenderOption` (`string`) — tag ``json:"date_time_render_option,omitzero"``: DateTimeRenderOption: How dates, times, and durations are represented when values are not formatted.

#### `type ResumableUploadParams` (struct)

```go
type ResumableUploadParams struct {
	// FileID: Optional file ID if updating an existing file instead of creating a new one.
	FileID string `json:"file_id,omitzero"`
	// Metadata: JSON metadata for the Drive File resource (e.g., {'name': 'photo.jpg', 'parents': ['folderId']}).
	Metadata json.RawMessage `json:"metadata,omitzero"`
	// ChunkSize: Chunk size in bytes; must be a multiple of 256 KB.
	ChunkSize *int64 `json:"chunkSize,omitzero"`
	// QueryParams: Optional Drive query parameters.
	QueryParams json.RawMessage `json:"queryParams,omitzero"`
	// FileToUpload: File to upload to Google Drive via resumable upload.
	FileToUpload json.RawMessage `json:"file_to_upload"`
	// FolderToUploadTo: Optional folder ID where NEW files should be uploaded.
	FolderToUploadTo string `json:"folder_to_upload_to,omitzero"`
}
```

ResumableUploadParams holds input parameters for [Client.ResumableUpload] (GOOGLEDRIVE_RESUMABLE_UPLOAD).

**Campos:**

- `FileID` (`string`) — tag ``json:"file_id,omitzero"``: FileID: Optional file ID if updating an existing file instead of creating a new one.
- `Metadata` (`json.RawMessage`) — tag ``json:"metadata,omitzero"``: Metadata: JSON metadata for the Drive File resource (e.g., {'name': 'photo.jpg', 'parents': ['folderId']}).
- `ChunkSize` (`*int64`) — tag ``json:"chunkSize,omitzero"``: ChunkSize: Chunk size in bytes; must be a multiple of 256 KB.
- `QueryParams` (`json.RawMessage`) — tag ``json:"queryParams,omitzero"``: QueryParams: Optional Drive query parameters.
- `FileToUpload` (`json.RawMessage`) — tag ``json:"file_to_upload"``: FileToUpload: File to upload to Google Drive via resumable upload.
- `FolderToUploadTo` (`string`) — tag ``json:"folder_to_upload_to,omitzero"``: FolderToUploadTo: Optional folder ID where NEW files should be uploaded.

#### `type SearchRequest` (struct)

```go
type SearchRequest struct {
	// Query filters files using Google Drive query syntax or plain text.
	Query string
	// FolderID limits the search to a single folder ID.
	FolderID string
	// PageSize limits the number of files returned per page.
	PageSize int64
	// PageToken continues a previous paginated search.
	PageToken string
	// OrderBy specifies comma-separated sort keys (for example, "modifiedTime desc").
	OrderBy string
	// Corpora selects collections to search ("user", "drive", "domain", "allDrives").
	Corpora string
	// DriveID restricts the search to a specific shared drive.
	DriveID string
	// IncludeSharedDrives includes shared drive items when true.
	IncludeSharedDrives *bool
}
```

SearchRequest configures [Client.Search].

**Campos:**

- `Query` (`string`): Query filters files using Google Drive query syntax or plain text.
- `FolderID` (`string`): FolderID limits the search to a single folder ID.
- `PageSize` (`int64`): PageSize limits the number of files returned per page.
- `PageToken` (`string`): PageToken continues a previous paginated search.
- `OrderBy` (`string`): OrderBy specifies comma-separated sort keys (for example, "modifiedTime desc").
- `Corpora` (`string`): Corpora selects collections to search ("user", "drive", "domain", "allDrives").
- `DriveID` (`string`): DriveID restricts the search to a specific shared drive.
- `IncludeSharedDrives` (`*bool`): IncludeSharedDrives includes shared drive items when true.

#### `type SearchResult` (struct)

```go
type SearchResult struct {
	// Files lists the recognized items from the search response.
	Files []FileItem
	// NextPageToken is the cursor for fetching the next page, if any.
	NextPageToken string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw preserves the original JSON data returned by GOOGLEDRIVE_FIND_FILE.
	Raw json.RawMessage
}
```

SearchResult holds the parsed files and pagination cursor from [Client.Search].

**Campos:**

- `Files` (`[]FileItem`): Files lists the recognized items from the search response.
- `NextPageToken` (`string`): NextPageToken is the cursor for fetching the next page, if any.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw preserves the original JSON data returned by GOOGLEDRIVE_FIND_FILE.

#### `type ShareRequest` (struct)

```go
type ShareRequest struct {
	// FileID is the Google Drive file or shared drive ID (required).
	FileID string
	// Type is the grantee type: "user", "group", "domain", or "anyone" (required).
	Type string
	// Role is the granted role: "reader", "commenter", "writer", "organizer",
	// "fileOrganizer", or "owner" (required).
	Role string
	// EmailAddress is required when Type is "user" or "group".
	EmailAddress string
	// Domain is required when Type is "domain".
	Domain string
	// AllowPublic must be explicitly set to true when Type is "anyone".
	AllowPublic bool
	// AllowOwnershipTransfer must be explicitly set to true when Role is "owner".
	AllowOwnershipTransfer bool
	// SendNotificationEmail controls whether Google Drive sends an email notice.
	SendNotificationEmail *bool
	// EmailMessage is an optional custom plain-text notification message,
	// passed verbatim without trimming.
	EmailMessage string
	// SupportsAllDrives enables shared drive support when true.
	SupportsAllDrives *bool
}
```

ShareRequest configures [Client.Share].

**Campos:**

- `FileID` (`string`): FileID is the Google Drive file or shared drive ID (required).
- `Type` (`string`): Type is the grantee type: "user", "group", "domain", or "anyone" (required).
- `Role` (`string`): Role is the granted role: "reader", "commenter", "writer", "organizer",
- `EmailAddress` (`string`): EmailAddress is required when Type is "user" or "group".
- `Domain` (`string`): Domain is required when Type is "domain".
- `AllowPublic` (`bool`): AllowPublic must be explicitly set to true when Type is "anyone".
- `AllowOwnershipTransfer` (`bool`): AllowOwnershipTransfer must be explicitly set to true when Role is "owner".
- `SendNotificationEmail` (`*bool`): SendNotificationEmail controls whether Google Drive sends an email notice.
- `EmailMessage` (`string`): EmailMessage is an optional custom plain-text notification message,
- `SupportsAllDrives` (`*bool`): SupportsAllDrives enables shared drive support when true.

#### `type ShareResult` (struct)

```go
type ShareResult struct {
	// PermissionID is the created Google Drive permission ID.
	PermissionID string
	// Type is the permission grantee type.
	Type string
	// Role is the granted permission role.
	Role string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw preserves the original JSON data returned by GOOGLEDRIVE_CREATE_PERMISSION.
	Raw json.RawMessage
}
```

ShareResult holds the created permission metadata from [Client.Share].

**Campos:**

- `PermissionID` (`string`): PermissionID is the created Google Drive permission ID.
- `Type` (`string`): Type is the permission grantee type.
- `Role` (`string`): Role is the granted permission role.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw preserves the original JSON data returned by GOOGLEDRIVE_CREATE_PERMISSION.

#### `type StopWatchChannelParams` (struct)

```go
type StopWatchChannelParams struct {
	// ID: The ID of the channel to stop.
	ID string `json:"id"`
	// Kind: Identifies this as a notification channel used to watch for changes to a resource.
	Kind string `json:"kind,omitzero"`
	// Token: An arbitrary string delivered to the target address with each notification delivered over this channel.
	Token string `json:"token,omitzero"`
	// Params: Additional parameters controlling delivery channel behavior.
	Params json.RawMessage `json:"params,omitzero"`
	// Address: The address where notifications are delivered for this channel.
	Address string `json:"address,omitzero"`
	// Payload: A Boolean value to indicate whether payload is wanted.
	Payload *bool `json:"payload,omitzero"`
	// Expiration: Date and time of notification channel expiration, expressed as a Unix timestamp, in milliseconds.
	Expiration string `json:"expiration,omitzero"`
	// ResourceID: The ID of the resource being watched.
	ResourceID string `json:"resourceId"`
	// ChannelType: The type of delivery mechanism used for this channel.
	ChannelType string `json:"channelType,omitzero"`
	// ResourceURI: A version-specific identifier for the watched resource.
	ResourceURI string `json:"resourceUri,omitzero"`
}
```

StopWatchChannelParams holds input parameters for [Client.StopWatchChannel] (GOOGLEDRIVE_STOP_WATCH_CHANNEL).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The ID of the channel to stop.
- `Kind` (`string`) — tag ``json:"kind,omitzero"``: Kind: Identifies this as a notification channel used to watch for changes to a resource.
- `Token` (`string`) — tag ``json:"token,omitzero"``: Token: An arbitrary string delivered to the target address with each notification delivered over this channel.
- `Params` (`json.RawMessage`) — tag ``json:"params,omitzero"``: Params: Additional parameters controlling delivery channel behavior.
- `Address` (`string`) — tag ``json:"address,omitzero"``: Address: The address where notifications are delivered for this channel.
- `Payload` (`*bool`) — tag ``json:"payload,omitzero"``: Payload: A Boolean value to indicate whether payload is wanted.
- `Expiration` (`string`) — tag ``json:"expiration,omitzero"``: Expiration: Date and time of notification channel expiration, expressed as a Unix timestamp, in milliseconds.
- `ResourceID` (`string`) — tag ``json:"resourceId"``: ResourceID: The ID of the resource being watched.
- `ChannelType` (`string`) — tag ``json:"channelType,omitzero"``: ChannelType: The type of delivery mechanism used for this channel.
- `ResourceURI` (`string`) — tag ``json:"resourceUri,omitzero"``: ResourceURI: A version-specific identifier for the watched resource.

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

ToolResult holds the structured output returned by a Composio Google Drive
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

#### `type TrashFileParams` (struct)

```go
type TrashFileParams struct {
	// Fields: Comma-separated list of fields to include in the response.
	Fields string `json:"fields,omitzero"`
	// FileID: The ID of the file to trash.
	FileID string `json:"file_id"`
	// SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supportsAllDrives,omitzero"`
}
```

TrashFileParams holds input parameters for [Client.TrashFile] (GOOGLEDRIVE_TRASH_FILE).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to include in the response.
- `FileID` (`string`) — tag ``json:"file_id"``: FileID: The ID of the file to trash.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supportsAllDrives,omitzero"``: SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.

#### `type UnhideDriveParams` (struct)

```go
type UnhideDriveParams struct {
	// DriveID: The ID of the shared drive.
	DriveID string `json:"driveId"`
}
```

UnhideDriveParams holds input parameters for [Client.UnhideDrive] (GOOGLEDRIVE_UNHIDE_DRIVE).

**Campos:**

- `DriveID` (`string`) — tag ``json:"driveId"``: DriveID: The ID of the shared drive.

#### `type UntrashFileParams` (struct)

```go
type UntrashFileParams struct {
	// FileID: The ID of the file to untrash.
	FileID string `json:"file_id"`
	// SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supportsAllDrives,omitzero"`
}
```

UntrashFileParams holds input parameters for [Client.UntrashFile] (GOOGLEDRIVE_UNTRASH_FILE).

**Campos:**

- `FileID` (`string`) — tag ``json:"file_id"``: FileID: The ID of the file to untrash.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supportsAllDrives,omitzero"``: SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.

#### `type UpdateCommentParams` (struct)

```go
type UpdateCommentParams struct {
	// Fields: Selector specifying which fields to include in a partial response.
	Fields string `json:"fields,omitzero"`
	// Content: The plain text content of the comment.
	Content string `json:"content,omitzero"`
	// FileID: The ID of the file.
	FileID string `json:"file_id"`
	// Resolved: NOTE: The 'resolved' field is READ-ONLY in the Google Drive API.
	Resolved *bool `json:"resolved,omitzero"`
	// CommentID: The ID of the comment to update.
	CommentID string `json:"comment_id"`
}
```

UpdateCommentParams holds input parameters for [Client.UpdateComment] (GOOGLEDRIVE_UPDATE_COMMENT).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Selector specifying which fields to include in a partial response.
- `Content` (`string`) — tag ``json:"content,omitzero"``: Content: The plain text content of the comment.
- `FileID` (`string`) — tag ``json:"file_id"``: FileID: The ID of the file.
- `Resolved` (`*bool`) — tag ``json:"resolved,omitzero"``: Resolved: NOTE: The 'resolved' field is READ-ONLY in the Google Drive API.
- `CommentID` (`string`) — tag ``json:"comment_id"``: CommentID: The ID of the comment to update.

#### `type UpdateDriveParams` (struct)

```go
type UpdateDriveParams struct {
	// Name: The new name for the shared drive.
	Name string `json:"name,omitzero"`
	// Hidden: Whether the shared drive is hidden from the default view.
	Hidden *bool `json:"hidden,omitzero"`
	// DriveID: The ID of the shared drive to update.
	DriveID string `json:"driveId"`
	// ThemeID: The ID of a theme to apply to the shared drive.
	ThemeID string `json:"themeId,omitzero"`
	// ColorRGB: The color of this shared drive as an RGB hex string (e.g., "#FF0000").
	ColorRGB string `json:"colorRgb,omitzero"`
	// Restrictions: A set of restrictions to apply to the shared drive.
	Restrictions json.RawMessage `json:"restrictions,omitzero"`
	// BackgroundImageFile: An image file and cropping parameters for the shared drive's background.
	BackgroundImageFile json.RawMessage `json:"backgroundImageFile,omitzero"`
	// UseDomainAdminAccess: If set to true, the request is issued as a domain administrator.
	UseDomainAdminAccess *bool `json:"useDomainAdminAccess,omitzero"`
}
```

UpdateDriveParams holds input parameters for [Client.UpdateDrive] (GOOGLEDRIVE_UPDATE_DRIVE).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: The new name for the shared drive.
- `Hidden` (`*bool`) — tag ``json:"hidden,omitzero"``: Hidden: Whether the shared drive is hidden from the default view.
- `DriveID` (`string`) — tag ``json:"driveId"``: DriveID: The ID of the shared drive to update.
- `ThemeID` (`string`) — tag ``json:"themeId,omitzero"``: ThemeID: The ID of a theme to apply to the shared drive.
- `ColorRGB` (`string`) — tag ``json:"colorRgb,omitzero"``: ColorRGB: The color of this shared drive as an RGB hex string (e.g., "#FF0000").
- `Restrictions` (`json.RawMessage`) — tag ``json:"restrictions,omitzero"``: Restrictions: A set of restrictions to apply to the shared drive.
- `BackgroundImageFile` (`json.RawMessage`) — tag ``json:"backgroundImageFile,omitzero"``: BackgroundImageFile: An image file and cropping parameters for the shared drive's background.
- `UseDomainAdminAccess` (`*bool`) — tag ``json:"useDomainAdminAccess,omitzero"``: UseDomainAdminAccess: If set to true, the request is issued as a domain administrator.

#### `type UpdateFileMetadataPatchParams` (struct)

```go
type UpdateFileMetadataPatchParams struct {
	// Ocr: Whether to attempt OCR on .jpg, .png, .gif, or .pdf uploads.
	Ocr *bool `json:"ocr,omitzero"`
	// Title: The title of the file.
	Title string `json:"title,omitzero"`
	// FileID: The ID of the file to update.
	FileID string `json:"fileId"`
	// Labels: A group of labels for the file.
	Labels json.RawMessage `json:"labels,omitzero"`
	// Pinned: Whether to pin the new revision.
	Pinned *bool `json:"pinned,omitzero"`
	// MIMEType: The MIME type of the file.
	MIMEType string `json:"mimeType,omitzero"`
	// AddParents: Comma-separated list of parent IDs to add.
	AddParents string `json:"addParents,omitzero"`
	// Properties: The list of properties.
	Properties []json.RawMessage `json:"properties,omitzero"`
	// Description: A short description of the file.
	Description string `json:"description,omitzero"`
	// NewRevision: Whether a blob upload should create a new revision.
	NewRevision *bool `json:"newRevision,omitzero"`
	// OcrLanguage: If ocr is true, hints at the language to use.
	OcrLanguage string `json:"ocrLanguage,omitzero"`
	// ModifiedDate: Last time this file was modified by anyone (RFC 3339 date-time).
	ModifiedDate string `json:"modifiedDate,omitzero"`
	// IncludeLabels: A comma-separated list of IDs of labels to include in the labelInfo part of the response.
	IncludeLabels string `json:"includeLabels,omitzero"`
	// IndexableText: Indexable text attributes for the file (can be used to improve fulltext queries).
	IndexableText json.RawMessage `json:"indexableText,omitzero"`
	// RemoveParents: Comma-separated list of parent IDs to remove.
	RemoveParents string `json:"removeParents,omitzero"`
	// SetModifiedDate: Whether to set the modified date using the value supplied in the request body.
	SetModifiedDate *bool `json:"setModifiedDate,omitzero"`
	// WritersCanShare: Whether writers can share the document with other users.
	WritersCanShare *bool `json:"writersCanShare,omitzero"`
	// UpdateViewedDate: Whether to update the view date after successfully updating the file.
	UpdateViewedDate *bool `json:"updateViewedDate,omitzero"`
	// SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supportsAllDrives,omitzero"`
	// TimedTextLanguage: The language of the timed text.
	TimedTextLanguage string `json:"timedTextLanguage,omitzero"`
	// TimedTextTrackName: The timed text track name.
	TimedTextTrackName string `json:"timedTextTrackName,omitzero"`
	// IncludePermissionsForView: Specifies which additional view's permissions to include in the response.
	IncludePermissionsForView string `json:"includePermissionsForView,omitzero"`
	// UseContentAsIndexableText: Whether to use the content as indexable text.
	UseContentAsIndexableText *bool `json:"useContentAsIndexableText,omitzero"`
}
```

UpdateFileMetadataPatchParams holds input parameters for [Client.UpdateFileMetadataPatch] (GOOGLEDRIVE_UPDATE_FILE_METADATA_PATCH).

**Campos:**

- `Ocr` (`*bool`) — tag ``json:"ocr,omitzero"``: Ocr: Whether to attempt OCR on .jpg, .png, .gif, or .pdf uploads.
- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: The title of the file.
- `FileID` (`string`) — tag ``json:"fileId"``: FileID: The ID of the file to update.
- `Labels` (`json.RawMessage`) — tag ``json:"labels,omitzero"``: Labels: A group of labels for the file.
- `Pinned` (`*bool`) — tag ``json:"pinned,omitzero"``: Pinned: Whether to pin the new revision.
- `MIMEType` (`string`) — tag ``json:"mimeType,omitzero"``: MIMEType: The MIME type of the file.
- `AddParents` (`string`) — tag ``json:"addParents,omitzero"``: AddParents: Comma-separated list of parent IDs to add.
- `Properties` (`[]json.RawMessage`) — tag ``json:"properties,omitzero"``: Properties: The list of properties.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: A short description of the file.
- `NewRevision` (`*bool`) — tag ``json:"newRevision,omitzero"``: NewRevision: Whether a blob upload should create a new revision.
- `OcrLanguage` (`string`) — tag ``json:"ocrLanguage,omitzero"``: OcrLanguage: If ocr is true, hints at the language to use.
- `ModifiedDate` (`string`) — tag ``json:"modifiedDate,omitzero"``: ModifiedDate: Last time this file was modified by anyone (RFC 3339 date-time).
- `IncludeLabels` (`string`) — tag ``json:"includeLabels,omitzero"``: IncludeLabels: A comma-separated list of IDs of labels to include in the labelInfo part of the response.
- `IndexableText` (`json.RawMessage`) — tag ``json:"indexableText,omitzero"``: IndexableText: Indexable text attributes for the file (can be used to improve fulltext queries).
- `RemoveParents` (`string`) — tag ``json:"removeParents,omitzero"``: RemoveParents: Comma-separated list of parent IDs to remove.
- `SetModifiedDate` (`*bool`) — tag ``json:"setModifiedDate,omitzero"``: SetModifiedDate: Whether to set the modified date using the value supplied in the request body.
- `WritersCanShare` (`*bool`) — tag ``json:"writersCanShare,omitzero"``: WritersCanShare: Whether writers can share the document with other users.
- `UpdateViewedDate` (`*bool`) — tag ``json:"updateViewedDate,omitzero"``: UpdateViewedDate: Whether to update the view date after successfully updating the file.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supportsAllDrives,omitzero"``: SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
- `TimedTextLanguage` (`string`) — tag ``json:"timedTextLanguage,omitzero"``: TimedTextLanguage: The language of the timed text.
- `TimedTextTrackName` (`string`) — tag ``json:"timedTextTrackName,omitzero"``: TimedTextTrackName: The timed text track name.
- `IncludePermissionsForView` (`string`) — tag ``json:"includePermissionsForView,omitzero"``: IncludePermissionsForView: Specifies which additional view's permissions to include in the response.
- `UseContentAsIndexableText` (`*bool`) — tag ``json:"useContentAsIndexableText,omitzero"``: UseContentAsIndexableText: Whether to use the content as indexable text.

#### `type UpdateFilePropertyParams` (struct)

```go
type UpdateFilePropertyParams struct {
	// Alt: Data format for response.
	Alt string `json:"alt,omitzero"`
	// Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
	Key string `json:"key,omitzero"`
	// Xgafv: V1 error format values.
	Xgafv string `json:"xgafv,omitzero"`
	// Fields: Selector specifying which fields to include in a partial response.
	Fields string `json:"fields,omitzero"`
	// FileID: The ID of the file.
	FileID string `json:"fileId"`
	// Callback: JSONP callback function name.
	Callback string `json:"callback,omitzero"`
	// QuotaUser: Available to use for quota purposes for server-side applications.
	QuotaUser string `json:"quotaUser,omitzero"`
	// UploadType: Legacy upload protocol for media (e.g.
	UploadType string `json:"uploadType,omitzero"`
	// Visibility: Visibility options for the property.
	Visibility string `json:"visibility,omitzero"`
	// OAuthToken: OAuth 2.0 token for the current user.
	OAuthToken string `json:"oauth_token,omitzero"`
	// PrettyPrint: Returns response with indentations and line breaks.
	PrettyPrint *bool `json:"prettyPrint,omitzero"`
	// PropertyKey: The key of the property.
	PropertyKey string `json:"propertyKey"`
	// AccessToken: OAuth access token.
	AccessToken string `json:"access_token,omitzero"`
	// PropertyValue: The value of this property.
	PropertyValue string `json:"property_value,omitzero"`
	// UploadProtocol: Upload protocol for media (e.g.
	UploadProtocol string `json:"upload_protocol,omitzero"`
	// PropertyVisibility: Visibility options for the property.
	PropertyVisibility string `json:"property_visibility,omitzero"`
}
```

UpdateFilePropertyParams holds input parameters for [Client.UpdateFileProperty] (GOOGLEDRIVE_UPDATE_FILE_PROPERTY).

**Campos:**

- `Alt` (`string`) — tag ``json:"alt,omitzero"``: Alt: Data format for response.
- `Key` (`string`) — tag ``json:"key,omitzero"``: Key: API key. Your API key identifies your project and provides you with API access, quota, and reports. Required unless you provide an OAuth...
- `Xgafv` (`string`) — tag ``json:"xgafv,omitzero"``: Xgafv: V1 error format values.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Selector specifying which fields to include in a partial response.
- `FileID` (`string`) — tag ``json:"fileId"``: FileID: The ID of the file.
- `Callback` (`string`) — tag ``json:"callback,omitzero"``: Callback: JSONP callback function name.
- `QuotaUser` (`string`) — tag ``json:"quotaUser,omitzero"``: QuotaUser: Available to use for quota purposes for server-side applications.
- `UploadType` (`string`) — tag ``json:"uploadType,omitzero"``: UploadType: Legacy upload protocol for media (e.g.
- `Visibility` (`string`) — tag ``json:"visibility,omitzero"``: Visibility: Visibility options for the property.
- `OAuthToken` (`string`) — tag ``json:"oauth_token,omitzero"``: OAuthToken: OAuth 2.0 token for the current user.
- `PrettyPrint` (`*bool`) — tag ``json:"prettyPrint,omitzero"``: PrettyPrint: Returns response with indentations and line breaks.
- `PropertyKey` (`string`) — tag ``json:"propertyKey"``: PropertyKey: The key of the property.
- `AccessToken` (`string`) — tag ``json:"access_token,omitzero"``: AccessToken: OAuth access token.
- `PropertyValue` (`string`) — tag ``json:"property_value,omitzero"``: PropertyValue: The value of this property.
- `UploadProtocol` (`string`) — tag ``json:"upload_protocol,omitzero"``: UploadProtocol: Upload protocol for media (e.g.
- `PropertyVisibility` (`string`) — tag ``json:"property_visibility,omitzero"``: PropertyVisibility: Visibility options for the property.

#### `type UpdateFilePutParams` (struct)

```go
type UpdateFilePutParams struct {
	// Name: The name of the file.
	Name string `json:"name,omitzero"`
	// FileID: The ID of the file to update.
	FileID string `json:"fileId"`
	// Starred: Whether the user has starred the file.
	Starred *bool `json:"starred,omitzero"`
	// MIMEType: The MIME type of the file.
	MIMEType string `json:"mime_type,omitzero"`
	// AddParents: Comma-separated list of folder IDs (not folder names) to add as parents.
	AddParents string `json:"add_parents,omitzero"`
	// Description: A short description of the file.
	Description string `json:"description,omitzero"`
	// OcrLanguage: A language hint for OCR processing during image import (ISO 639-1 code).
	OcrLanguage string `json:"ocr_language,omitzero"`
	// RemoveParents: Comma-separated list of folder IDs (not folder names) to remove as parents.
	RemoveParents string `json:"remove_parents,omitzero"`
	// WritersCanShare: Whether writers can share the document with other users.
	WritersCanShare *bool `json:"writers_can_share,omitzero"`
	// SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supports_all_drives,omitzero"`
	// KeepRevisionForever: Whether to set this revision of the file to be kept forever.
	KeepRevisionForever *bool `json:"keep_revision_forever,omitzero"`
	// UseDomainAdminAccess: Whether the requesting application is using domain-wide delegation to access content belonging to a user in a different domain.
	UseDomainAdminAccess *bool `json:"use_domain_admin_access,omitzero"`
	// ViewersCanCopyContent: Whether viewers are prevented from copying content of the file.
	ViewersCanCopyContent *bool `json:"viewers_can_copy_content,omitzero"`
}
```

UpdateFilePutParams holds input parameters for [Client.UpdateFilePut] (GOOGLEDRIVE_UPDATE_FILE_PUT).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: The name of the file.
- `FileID` (`string`) — tag ``json:"fileId"``: FileID: The ID of the file to update.
- `Starred` (`*bool`) — tag ``json:"starred,omitzero"``: Starred: Whether the user has starred the file.
- `MIMEType` (`string`) — tag ``json:"mime_type,omitzero"``: MIMEType: The MIME type of the file.
- `AddParents` (`string`) — tag ``json:"add_parents,omitzero"``: AddParents: Comma-separated list of folder IDs (not folder names) to add as parents.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: A short description of the file.
- `OcrLanguage` (`string`) — tag ``json:"ocr_language,omitzero"``: OcrLanguage: A language hint for OCR processing during image import (ISO 639-1 code).
- `RemoveParents` (`string`) — tag ``json:"remove_parents,omitzero"``: RemoveParents: Comma-separated list of folder IDs (not folder names) to remove as parents.
- `WritersCanShare` (`*bool`) — tag ``json:"writers_can_share,omitzero"``: WritersCanShare: Whether writers can share the document with other users.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supports_all_drives,omitzero"``: SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
- `KeepRevisionForever` (`*bool`) — tag ``json:"keep_revision_forever,omitzero"``: KeepRevisionForever: Whether to set this revision of the file to be kept forever.
- `UseDomainAdminAccess` (`*bool`) — tag ``json:"use_domain_admin_access,omitzero"``: UseDomainAdminAccess: Whether the requesting application is using domain-wide delegation to access content belonging to a user in a different domain.
- `ViewersCanCopyContent` (`*bool`) — tag ``json:"viewers_can_copy_content,omitzero"``: ViewersCanCopyContent: Whether viewers are prevented from copying content of the file.

#### `type UpdateFileRevisionMetadataParams` (struct)

```go
type UpdateFileRevisionMetadataParams struct {
	// FileID: Required. The ID of the file whose revision metadata you want to update. Use LIST_FILES or FIND_FILE to get the file ID.
	FileID string `json:"file_id"`
	// Published: Whether this revision is published.
	Published *bool `json:"published,omitzero"`
	// KeepForever: Whether to keep this revision forever, even if it is no longer the head revision.
	KeepForever *bool `json:"keepForever,omitzero"`
	// PublishAuto: Whether subsequent revisions will be automatically republished.
	PublishAuto *bool `json:"publishAuto,omitzero"`
	// RevisionID: Required. The ID of the revision to update. Use LIST_REVISIONS to get available revision IDs for a file.
	RevisionID string `json:"revision_id"`
	// PublishedOutsideDomain: Whether this revision is published outside the domain.
	PublishedOutsideDomain *bool `json:"publishedOutsideDomain,omitzero"`
}
```

UpdateFileRevisionMetadataParams holds input parameters for [Client.UpdateFileRevisionMetadata] (GOOGLEDRIVE_UPDATE_FILE_REVISION_METADATA).

**Campos:**

- `FileID` (`string`) — tag ``json:"file_id"``: FileID: Required. The ID of the file whose revision metadata you want to update. Use LIST_FILES or FIND_FILE to get the file ID.
- `Published` (`*bool`) — tag ``json:"published,omitzero"``: Published: Whether this revision is published.
- `KeepForever` (`*bool`) — tag ``json:"keepForever,omitzero"``: KeepForever: Whether to keep this revision forever, even if it is no longer the head revision.
- `PublishAuto` (`*bool`) — tag ``json:"publishAuto,omitzero"``: PublishAuto: Whether subsequent revisions will be automatically republished.
- `RevisionID` (`string`) — tag ``json:"revision_id"``: RevisionID: Required. The ID of the revision to update. Use LIST_REVISIONS to get available revision IDs for a file.
- `PublishedOutsideDomain` (`*bool`) — tag ``json:"publishedOutsideDomain,omitzero"``: PublishedOutsideDomain: Whether this revision is published outside the domain.

#### `type UpdatePermissionParams` (struct)

```go
type UpdatePermissionParams struct {
	// FileID: The ID of the file or shared drive.
	FileID string `json:"fileId"`
	// Permission: The permission resource to update.
	Permission json.RawMessage `json:"permission"`
	// PermissionID: The ID of the permission.
	PermissionID string `json:"permissionId"`
	// RemoveExpiration: Whether to remove the expiration date.
	RemoveExpiration *bool `json:"removeExpiration,omitzero"`
	// SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supportsAllDrives,omitzero"`
	// TransferOwnership: Whether to transfer ownership to the specified user and downgrade the current owner to a writer.
	TransferOwnership *bool `json:"transferOwnership,omitzero"`
	// UseDomainAdminAccess: Issue the request as a domain administrator; if set to true, then the requester will be granted access if the file ID parameter refers...
	UseDomainAdminAccess *bool `json:"useDomainAdminAccess,omitzero"`
	// EnforceExpansiveAccess: Whether the request should enforce expansive access rules.
	EnforceExpansiveAccess *bool `json:"enforceExpansiveAccess,omitzero"`
}
```

UpdatePermissionParams holds input parameters for [Client.UpdatePermission] (GOOGLEDRIVE_UPDATE_PERMISSION).

**Campos:**

- `FileID` (`string`) — tag ``json:"fileId"``: FileID: The ID of the file or shared drive.
- `Permission` (`json.RawMessage`) — tag ``json:"permission"``: Permission: The permission resource to update.
- `PermissionID` (`string`) — tag ``json:"permissionId"``: PermissionID: The ID of the permission.
- `RemoveExpiration` (`*bool`) — tag ``json:"removeExpiration,omitzero"``: RemoveExpiration: Whether to remove the expiration date.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supportsAllDrives,omitzero"``: SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
- `TransferOwnership` (`*bool`) — tag ``json:"transferOwnership,omitzero"``: TransferOwnership: Whether to transfer ownership to the specified user and downgrade the current owner to a writer.
- `UseDomainAdminAccess` (`*bool`) — tag ``json:"useDomainAdminAccess,omitzero"``: UseDomainAdminAccess: Issue the request as a domain administrator; if set to true, then the requester will be granted access if the file ID parameter refers...
- `EnforceExpansiveAccess` (`*bool`) — tag ``json:"enforceExpansiveAccess,omitzero"``: EnforceExpansiveAccess: Whether the request should enforce expansive access rules.

#### `type UpdateReplyParams` (struct)

```go
type UpdateReplyParams struct {
	// Fields: Selector specifying which fields to include in a partial response.
	Fields string `json:"fields,omitzero"`
	// Content: The new plain text content of the reply.
	Content string `json:"content"`
	// FileID: The ID of the file.
	FileID string `json:"file_id"`
	// ReplyID: The ID of the reply.
	ReplyID string `json:"reply_id"`
	// CommentID: The ID of the comment.
	CommentID string `json:"comment_id"`
}
```

UpdateReplyParams holds input parameters for [Client.UpdateReply] (GOOGLEDRIVE_UPDATE_REPLY).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Selector specifying which fields to include in a partial response.
- `Content` (`string`) — tag ``json:"content"``: Content: The new plain text content of the reply.
- `FileID` (`string`) — tag ``json:"file_id"``: FileID: The ID of the file.
- `ReplyID` (`string`) — tag ``json:"reply_id"``: ReplyID: The ID of the reply.
- `CommentID` (`string`) — tag ``json:"comment_id"``: CommentID: The ID of the comment.

#### `type UpdateSpreadsheetValuesParams` (struct)

```go
type UpdateSpreadsheetValuesParams struct {
	// Range: The exact A1 notation of the range to update, such as 'Sheet1!A1:C2'.
	Range string `json:"range"`
	// Values: Values to write. The outer list follows major_dimension. A null skips the corresponding cell; an empty string writes an empty value.
	Values []json.RawMessage `json:"values"`
	// SpreadsheetID: The Google Spreadsheet ID from its URL.
	SpreadsheetID string `json:"spreadsheet_id"`
	// MajorDimension: Whether each inner values list represents a row or a column.
	MajorDimension string `json:"major_dimension,omitzero"`
	// ValueInputOption: How Google Sheets interprets input: RAW stores values as supplied; USER_ENTERED parses them as if entered in the Sheets UI.
	ValueInputOption string `json:"value_input_option"`
	// IncludeValuesInResponse: Whether the response should include the resulting cell values in updated_data.
	IncludeValuesInResponse *bool `json:"include_values_in_response,omitzero"`
	// ResponseValueRenderOption: How returned values are rendered when include_values_in_response is true.
	ResponseValueRenderOption string `json:"response_value_render_option,omitzero"`
	// ResponseDateTimeRenderOption: How returned dates, times, and durations are rendered when values are unformatted.
	ResponseDateTimeRenderOption string `json:"response_date_time_render_option,omitzero"`
}
```

UpdateSpreadsheetValuesParams holds input parameters for [Client.UpdateSpreadsheetValues] (GOOGLEDRIVE_UPDATE_SPREADSHEET_VALUES).

**Campos:**

- `Range` (`string`) — tag ``json:"range"``: Range: The exact A1 notation of the range to update, such as 'Sheet1!A1:C2'.
- `Values` (`[]json.RawMessage`) — tag ``json:"values"``: Values: Values to write. The outer list follows major_dimension. A null skips the corresponding cell; an empty string writes an empty value.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The Google Spreadsheet ID from its URL.
- `MajorDimension` (`string`) — tag ``json:"major_dimension,omitzero"``: MajorDimension: Whether each inner values list represents a row or a column.
- `ValueInputOption` (`string`) — tag ``json:"value_input_option"``: ValueInputOption: How Google Sheets interprets input: RAW stores values as supplied; USER_ENTERED parses them as if entered in the Sheets UI.
- `IncludeValuesInResponse` (`*bool`) — tag ``json:"include_values_in_response,omitzero"``: IncludeValuesInResponse: Whether the response should include the resulting cell values in updated_data.
- `ResponseValueRenderOption` (`string`) — tag ``json:"response_value_render_option,omitzero"``: ResponseValueRenderOption: How returned values are rendered when include_values_in_response is true.
- `ResponseDateTimeRenderOption` (`string`) — tag ``json:"response_date_time_render_option,omitzero"``: ResponseDateTimeRenderOption: How returned dates, times, and durations are rendered when values are unformatted.

#### `type UpdateTeamDriveParams` (struct)

```go
type UpdateTeamDriveParams struct {
	// Name: The name of this Team Drive.
	Name string `json:"name,omitzero"`
	// ThemeID: The ID of the theme from which the background image and color will be set.
	ThemeID string `json:"themeId,omitzero"`
	// ColorRGB: The color of this Team Drive as an RGB hex string.
	ColorRGB string `json:"colorRgb,omitzero"`
	// TeamDriveID: The ID of the Team Drive to update.
	TeamDriveID string `json:"teamDriveId"`
	// Restrictions: A set of restrictions that apply to this Team Drive or items inside this Team Drive.
	Restrictions json.RawMessage `json:"restrictions,omitzero"`
	// BackgroundImageFile: An image file and cropping parameters from which a background image for this Team Drive is set.
	BackgroundImageFile json.RawMessage `json:"backgroundImageFile,omitzero"`
	// UseDomainAdminAccess: Issue the request as a domain administrator; if set to true, then the requester will be granted access if they are an administrator of...
	UseDomainAdminAccess *bool `json:"useDomainAdminAccess,omitzero"`
}
```

UpdateTeamDriveParams holds input parameters for [Client.UpdateTeamDrive] (GOOGLEDRIVE_UPDATE_TEAM_DRIVE).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: The name of this Team Drive.
- `ThemeID` (`string`) — tag ``json:"themeId,omitzero"``: ThemeID: The ID of the theme from which the background image and color will be set.
- `ColorRGB` (`string`) — tag ``json:"colorRgb,omitzero"``: ColorRGB: The color of this Team Drive as an RGB hex string.
- `TeamDriveID` (`string`) — tag ``json:"teamDriveId"``: TeamDriveID: The ID of the Team Drive to update.
- `Restrictions` (`json.RawMessage`) — tag ``json:"restrictions,omitzero"``: Restrictions: A set of restrictions that apply to this Team Drive or items inside this Team Drive.
- `BackgroundImageFile` (`json.RawMessage`) — tag ``json:"backgroundImageFile,omitzero"``: BackgroundImageFile: An image file and cropping parameters from which a background image for this Team Drive is set.
- `UseDomainAdminAccess` (`*bool`) — tag ``json:"useDomainAdminAccess,omitzero"``: UseDomainAdminAccess: Issue the request as a domain administrator; if set to true, then the requester will be granted access if they are an administrator of...

#### `type UploadFileParams` (struct)

```go
type UploadFileParams struct {
	// FileToUpload: File to upload to Google Drive (max 5MB).
	FileToUpload json.RawMessage `json:"file_to_upload"`
	// FolderToUploadTo: Optional ID of the target Google Drive folder; can be obtained using 'Find Folder' or similar actions.
	FolderToUploadTo string `json:"folder_to_upload_to,omitzero"`
}
```

UploadFileParams holds input parameters for [Client.UploadFile] (GOOGLEDRIVE_UPLOAD_FILE).

**Campos:**

- `FileToUpload` (`json.RawMessage`) — tag ``json:"file_to_upload"``: FileToUpload: File to upload to Google Drive (max 5MB).
- `FolderToUploadTo` (`string`) — tag ``json:"folder_to_upload_to,omitzero"``: FolderToUploadTo: Optional ID of the target Google Drive folder; can be obtained using 'Find Folder' or similar actions.

#### `type UploadFromURLParams` (struct)

```go
type UploadFromURLParams struct {
	// Name: Name for the file in Google Drive, including extension (e.g., 'report.pdf', 'image.png').
	Name string `json:"name"`
	// MIMEType: Target MIME type for the file in Google Drive.
	MIMEType string `json:"mime_type,omitzero"`
	// SourceURL: HTTPS URL of the file to download and upload to Google Drive.
	SourceURL string `json:"source_url"`
	// VerifySsl: Whether to verify SSL certificates when downloading from HTTPS URLs.
	VerifySsl *bool `json:"verify_ssl,omitzero"`
	// SourceHeaders: Optional HTTP headers to include when downloading from source_url.
	SourceHeaders json.RawMessage `json:"source_headers,omitzero"`
	// ParentFolderID: ID of the parent folder in Google Drive.
	ParentFolderID string `json:"parent_folder_id,omitzero"`
	// SupportsAllDrives: Whether the request supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supports_all_drives,omitzero"`
}
```

UploadFromURLParams holds input parameters for [Client.UploadFromURL] (GOOGLEDRIVE_UPLOAD_FROM_URL).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name for the file in Google Drive, including extension (e.g., 'report.pdf', 'image.png').
- `MIMEType` (`string`) — tag ``json:"mime_type,omitzero"``: MIMEType: Target MIME type for the file in Google Drive.
- `SourceURL` (`string`) — tag ``json:"source_url"``: SourceURL: HTTPS URL of the file to download and upload to Google Drive.
- `VerifySsl` (`*bool`) — tag ``json:"verify_ssl,omitzero"``: VerifySsl: Whether to verify SSL certificates when downloading from HTTPS URLs.
- `SourceHeaders` (`json.RawMessage`) — tag ``json:"source_headers,omitzero"``: SourceHeaders: Optional HTTP headers to include when downloading from source_url.
- `ParentFolderID` (`string`) — tag ``json:"parent_folder_id,omitzero"``: ParentFolderID: ID of the parent folder in Google Drive.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supports_all_drives,omitzero"``: SupportsAllDrives: Whether the request supports both My Drives and shared drives.

#### `type UploadStreamRequest` (struct)

```go
type UploadStreamRequest struct {
	// Name is the desired filename in Google Drive (required).
	Name string
	// MIMEType is the file MIME type, such as "application/pdf" (required).
	MIMEType string
	// Body supplies the file bytes to upload in a stream (required).
	Body io.Reader
	// ContentLength is the optional byte length of Body. When positive and the
	// actual stream size differs, UploadStream fails before uploading.
	ContentLength int64
	// MD5 is the optional hex-encoded MD5 digest of Body. When omitted (or when
	// ContentLength is omitted) and Body does not implement [io.ReadSeeker],
	// UploadStream spools Body to a temporary file on disk (removed on return)
	// so the file is never buffered entirely in memory.
	MD5 string
	// FolderID is the optional destination Google Drive folder ID.
	FolderID string
	// Resumable forces GOOGLEDRIVE_RESUMABLE_UPLOAD instead of
	// GOOGLEDRIVE_UPLOAD_FILE. Payloads larger than [MaxSimpleUploadBytes]
	// automatically use resumable upload even when Resumable is false.
	Resumable bool
}
```

UploadStreamRequest configures [Client.UploadStream].

**Campos:**

- `Name` (`string`): Name is the desired filename in Google Drive (required).
- `MIMEType` (`string`): MIMEType is the file MIME type, such as "application/pdf" (required).
- `Body` (`io.Reader`): Body supplies the file bytes to upload in a stream (required).
- `ContentLength` (`int64`): ContentLength is the optional byte length of Body. When positive and the
- `MD5` (`string`): MD5 is the optional hex-encoded MD5 digest of Body. When omitted (or when
- `FolderID` (`string`): FolderID is the optional destination Google Drive folder ID.
- `Resumable` (`bool`): Resumable forces GOOGLEDRIVE_RESUMABLE_UPLOAD instead of

#### `type UploadStreamResult` (struct)

```go
type UploadStreamResult struct {
	// FileID is the created Google Drive file ID.
	FileID string
	// Name is the file name reported by Google Drive (falls back to request Name).
	Name string
	// MIMEType is the MIME type reported by Google Drive (falls back to request MIMEType).
	MIMEType string
	// WebViewLink is the Google Drive web link when present in the response.
	WebViewLink string
	// S3Key is the Composio storage key assigned to the uploaded file.
	S3Key string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw preserves the original JSON data returned by the tool.
	Raw json.RawMessage
}
```

UploadStreamResult reports the uploaded file metadata returned by
[Client.UploadStream].

**Campos:**

- `FileID` (`string`): FileID is the created Google Drive file ID.
- `Name` (`string`): Name is the file name reported by Google Drive (falls back to request Name).
- `MIMEType` (`string`): MIMEType is the MIME type reported by Google Drive (falls back to request MIMEType).
- `WebViewLink` (`string`): WebViewLink is the Google Drive web link when present in the response.
- `S3Key` (`string`): S3Key is the Composio storage key assigned to the uploaded file.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw preserves the original JSON data returned by the tool.

#### `type UploadUpdateFileParams` (struct)

```go
type UploadUpdateFileParams struct {
	// FileID: The ID of the file to update with new content.
	FileID string `json:"fileId"`
	// AddParents: Comma-separated list of parent folder IDs to add.
	AddParents string `json:"addParents,omitzero"`
	// UploadType: The type of upload request.
	UploadType string `json:"uploadType,omitzero"`
	// OcrLanguage: Language hint for OCR processing (ISO 639-1 code, e.g., 'en').
	OcrLanguage string `json:"ocrLanguage,omitzero"`
	// RemoveParents: Comma-separated list of parent folder IDs to remove.
	RemoveParents string `json:"removeParents,omitzero"`
	// FileToUpload: The file content to upload.
	FileToUpload json.RawMessage `json:"file_to_upload"`
	// SupportsAllDrives: Whether the app supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supportsAllDrives,omitzero"`
	// KeepRevisionForever: Whether to set the 'keepForever' field in the new head revision.
	KeepRevisionForever *bool `json:"keepRevisionForever,omitzero"`
	// UseContentAsIndexableText: Whether to use the uploaded content as indexable text for search.
	UseContentAsIndexableText *bool `json:"useContentAsIndexableText,omitzero"`
}
```

UploadUpdateFileParams holds input parameters for [Client.UploadUpdateFile] (GOOGLEDRIVE_UPLOAD_UPDATE_FILE).

**Campos:**

- `FileID` (`string`) — tag ``json:"fileId"``: FileID: The ID of the file to update with new content.
- `AddParents` (`string`) — tag ``json:"addParents,omitzero"``: AddParents: Comma-separated list of parent folder IDs to add.
- `UploadType` (`string`) — tag ``json:"uploadType,omitzero"``: UploadType: The type of upload request.
- `OcrLanguage` (`string`) — tag ``json:"ocrLanguage,omitzero"``: OcrLanguage: Language hint for OCR processing (ISO 639-1 code, e.g., 'en').
- `RemoveParents` (`string`) — tag ``json:"removeParents,omitzero"``: RemoveParents: Comma-separated list of parent folder IDs to remove.
- `FileToUpload` (`json.RawMessage`) — tag ``json:"file_to_upload"``: FileToUpload: The file content to upload.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supportsAllDrives,omitzero"``: SupportsAllDrives: Whether the app supports both My Drives and shared drives.
- `KeepRevisionForever` (`*bool`) — tag ``json:"keepRevisionForever,omitzero"``: KeepRevisionForever: Whether to set the 'keepForever' field in the new head revision.
- `UseContentAsIndexableText` (`*bool`) — tag ``json:"useContentAsIndexableText,omitzero"``: UseContentAsIndexableText: Whether to use the uploaded content as indexable text for search.

#### `type WatchChangesParams` (struct)

```go
type WatchChangesParams struct {
	// ID: A unique string that identifies this channel.
	ID string `json:"id"`
	// Type: The type of delivery mechanism for notifications.
	Type string `json:"type"`
	// Token: An arbitrary string that will be delivered with each notification.
	Token string `json:"token,omitzero"`
	// Params: Optional parameters for the notification channel.
	Params json.RawMessage `json:"params,omitzero"`
	// Spaces: A comma-separated list of spaces to query within the corpora.
	Spaces string `json:"spaces,omitzero"`
	// Address: The URL where notifications are to be delivered.
	Address string `json:"address"`
	// DriveID: The shared drive from which changes will be returned.
	DriveID string `json:"drive_id,omitzero"`
	// PageSize: The maximum number of changes to return per page.
	PageSize *int64 `json:"page_size,omitzero"`
	// Expiration: Timestamp in milliseconds since the epoch for when the channel should expire.
	Expiration *int64 `json:"expiration,omitzero"`
	// PageToken: The token for continuing a previous list request on the next page.
	PageToken string `json:"page_token,omitzero"`
	// IncludeLabels: A comma-separated list of IDs of labels to include in the labelInfo part of the response.
	IncludeLabels string `json:"include_labels,omitzero"`
	// IncludeRemoved: Whether to include changes indicating that items have been removed from the list of changes (e.g., by deletion or loss of access).
	IncludeRemoved *bool `json:"include_removed,omitzero"`
	// SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supports_all_drives,omitzero"`
	// RestrictToMyDrive: Whether to restrict the results to changes inside the My Drive hierarchy.
	RestrictToMyDrive *bool `json:"restrict_to_my_drive,omitzero"`
	// IncludeCorpusRemovals: Whether changes should include the file resource if the file is still accessible by the user at the time of the request, even when a...
	IncludeCorpusRemovals *bool `json:"include_corpus_removals,omitzero"`
	// IncludePermissionsForView: Specifies which additional view's permissions to include in the response.
	IncludePermissionsForView string `json:"include_permissions_for_view,omitzero"`
	// IncludeItemsFromAllDrives: Whether both My Drive and shared drive items should be included in results.
	IncludeItemsFromAllDrives *bool `json:"include_items_from_all_drives,omitzero"`
}
```

WatchChangesParams holds input parameters for [Client.WatchChanges] (GOOGLEDRIVE_WATCH_CHANGES).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: A unique string that identifies this channel.
- `Type` (`string`) — tag ``json:"type"``: Type: The type of delivery mechanism for notifications.
- `Token` (`string`) — tag ``json:"token,omitzero"``: Token: An arbitrary string that will be delivered with each notification.
- `Params` (`json.RawMessage`) — tag ``json:"params,omitzero"``: Params: Optional parameters for the notification channel.
- `Spaces` (`string`) — tag ``json:"spaces,omitzero"``: Spaces: A comma-separated list of spaces to query within the corpora.
- `Address` (`string`) — tag ``json:"address"``: Address: The URL where notifications are to be delivered.
- `DriveID` (`string`) — tag ``json:"drive_id,omitzero"``: DriveID: The shared drive from which changes will be returned.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The maximum number of changes to return per page.
- `Expiration` (`*int64`) — tag ``json:"expiration,omitzero"``: Expiration: Timestamp in milliseconds since the epoch for when the channel should expire.
- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: The token for continuing a previous list request on the next page.
- `IncludeLabels` (`string`) — tag ``json:"include_labels,omitzero"``: IncludeLabels: A comma-separated list of IDs of labels to include in the labelInfo part of the response.
- `IncludeRemoved` (`*bool`) — tag ``json:"include_removed,omitzero"``: IncludeRemoved: Whether to include changes indicating that items have been removed from the list of changes (e.g., by deletion or loss of access).
- `SupportsAllDrives` (`*bool`) — tag ``json:"supports_all_drives,omitzero"``: SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
- `RestrictToMyDrive` (`*bool`) — tag ``json:"restrict_to_my_drive,omitzero"``: RestrictToMyDrive: Whether to restrict the results to changes inside the My Drive hierarchy.
- `IncludeCorpusRemovals` (`*bool`) — tag ``json:"include_corpus_removals,omitzero"``: IncludeCorpusRemovals: Whether changes should include the file resource if the file is still accessible by the user at the time of the request, even when a...
- `IncludePermissionsForView` (`string`) — tag ``json:"include_permissions_for_view,omitzero"``: IncludePermissionsForView: Specifies which additional view's permissions to include in the response.
- `IncludeItemsFromAllDrives` (`*bool`) — tag ``json:"include_items_from_all_drives,omitzero"``: IncludeItemsFromAllDrives: Whether both My Drive and shared drive items should be included in results.

#### `type WatchFileParams` (struct)

```go
type WatchFileParams struct {
	// ID: A UUID or similar unique string that identifies this notification channel (max 64 characters).
	ID string `json:"id"`
	// Type: The type of delivery mechanism used for this channel.
	Type string `json:"type"`
	// Token: An arbitrary string delivered to the target address with each notification for verification (max 256 characters).
	Token string `json:"token,omitzero"`
	// FileID: The ID of the file to watch for changes.
	FileID string `json:"fileId"`
	// Params: Additional parameters controlling delivery channel behavior.
	Params json.RawMessage `json:"params,omitzero"`
	// Address: The HTTPS address where notifications are delivered for this channel.
	Address string `json:"address"`
	// Payload: Whether payload data should be included in notifications.
	Payload *bool `json:"payload,omitzero"`
	// Expiration: Date and time of notification channel expiration as Unix timestamp in milliseconds.
	Expiration *int64 `json:"expiration,omitzero"`
	// IncludeLabels: A comma-separated list of IDs of labels to include in the labelInfo part of the response.
	IncludeLabels string `json:"includeLabels,omitzero"`
	// AcknowledgeAbuse: Whether the user is acknowledging the risk of downloading known malware or other abusive files.
	AcknowledgeAbuse *bool `json:"acknowledgeAbuse,omitzero"`
	// SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supportsAllDrives,omitzero"`
	// SupportsTeamDrives: Deprecated. Use supportsAllDrives instead.
	SupportsTeamDrives *bool `json:"supportsTeamDrives,omitzero"`
	// IncludePermissionsForView: Specifies which additional view's permissions to include in the response.
	IncludePermissionsForView string `json:"includePermissionsForView,omitzero"`
}
```

WatchFileParams holds input parameters for [Client.WatchFile] (GOOGLEDRIVE_WATCH_FILE).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: A UUID or similar unique string that identifies this notification channel (max 64 characters).
- `Type` (`string`) — tag ``json:"type"``: Type: The type of delivery mechanism used for this channel.
- `Token` (`string`) — tag ``json:"token,omitzero"``: Token: An arbitrary string delivered to the target address with each notification for verification (max 256 characters).
- `FileID` (`string`) — tag ``json:"fileId"``: FileID: The ID of the file to watch for changes.
- `Params` (`json.RawMessage`) — tag ``json:"params,omitzero"``: Params: Additional parameters controlling delivery channel behavior.
- `Address` (`string`) — tag ``json:"address"``: Address: The HTTPS address where notifications are delivered for this channel.
- `Payload` (`*bool`) — tag ``json:"payload,omitzero"``: Payload: Whether payload data should be included in notifications.
- `Expiration` (`*int64`) — tag ``json:"expiration,omitzero"``: Expiration: Date and time of notification channel expiration as Unix timestamp in milliseconds.
- `IncludeLabels` (`string`) — tag ``json:"includeLabels,omitzero"``: IncludeLabels: A comma-separated list of IDs of labels to include in the labelInfo part of the response.
- `AcknowledgeAbuse` (`*bool`) — tag ``json:"acknowledgeAbuse,omitzero"``: AcknowledgeAbuse: Whether the user is acknowledging the risk of downloading known malware or other abusive files.
- `SupportsAllDrives` (`*bool`) — tag ``json:"supportsAllDrives,omitzero"``: SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
- `SupportsTeamDrives` (`*bool`) — tag ``json:"supportsTeamDrives,omitzero"``: SupportsTeamDrives: Deprecated. Use supportsAllDrives instead.
- `IncludePermissionsForView` (`string`) — tag ``json:"includePermissionsForView,omitzero"``: IncludePermissionsForView: Specifies which additional view's permissions to include in the response.

#### `type WriteSpreadsheetValuesParams` (struct)

```go
type WriteSpreadsheetValuesParams struct {
	// Range: The A1 notation range whose values to replace, such as 'Sheet1!A1:B2'.
	Range string `json:"range"`
	// Values: A matrix of string, number, boolean, or null cell values.
	Values []json.RawMessage `json:"values"`
	// SpreadsheetID: The ID of the Google spreadsheet to update.
	SpreadsheetID string `json:"spreadsheet_id"`
	// MajorDimension: How the values matrix is oriented.
	MajorDimension string `json:"major_dimension,omitzero"`
	// ValueInputOption: Required interpretation mode.
	ValueInputOption string `json:"value_input_option"`
	// IncludeValuesInResponse: Whether the response should include the values written in updatedData.
	IncludeValuesInResponse *bool `json:"include_values_in_response,omitzero"`
	// ResponseValueRenderOption: How values in updatedData are rendered when updated values are included.
	ResponseValueRenderOption string `json:"response_value_render_option,omitzero"`
	// ResponseDateTimeRenderOption: How dates, times, and durations in updatedData are rendered when updated values are included.
	ResponseDateTimeRenderOption string `json:"response_date_time_render_option,omitzero"`
}
```

WriteSpreadsheetValuesParams holds input parameters for [Client.WriteSpreadsheetValues] (GOOGLEDRIVE_WRITE_SPREADSHEET_VALUES).

**Campos:**

- `Range` (`string`) — tag ``json:"range"``: Range: The A1 notation range whose values to replace, such as 'Sheet1!A1:B2'.
- `Values` (`[]json.RawMessage`) — tag ``json:"values"``: Values: A matrix of string, number, boolean, or null cell values.
- `SpreadsheetID` (`string`) — tag ``json:"spreadsheet_id"``: SpreadsheetID: The ID of the Google spreadsheet to update.
- `MajorDimension` (`string`) — tag ``json:"major_dimension,omitzero"``: MajorDimension: How the values matrix is oriented.
- `ValueInputOption` (`string`) — tag ``json:"value_input_option"``: ValueInputOption: Required interpretation mode.
- `IncludeValuesInResponse` (`*bool`) — tag ``json:"include_values_in_response,omitzero"``: IncludeValuesInResponse: Whether the response should include the values written in updatedData.
- `ResponseValueRenderOption` (`string`) — tag ``json:"response_value_render_option,omitzero"``: ResponseValueRenderOption: How values in updatedData are rendered when updated values are included.
- `ResponseDateTimeRenderOption` (`string`) — tag ``json:"response_date_time_render_option,omitzero"``: ResponseDateTimeRenderOption: How dates, times, and durations in updatedData are rendered when updated values are included.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-drive/examples/audit-public-links"
```

Command audit-public-links searches files shared publicly (type=anyone) and
optionally revokes those permissions when COMPOSIO_CONFIRM_WRITE=yes is set.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-drive/examples/backup-from-url"
```

Command backup-from-url uploads a remote file URL directly into a Google
Drive folder using GOOGLEDRIVE_UPLOAD_FROM_URL.

Set COMPOSIO_CONFIRM_WRITE=yes, DRIVE_SOURCE_URL, DRIVE_FILE_NAME, and
optionally DRIVE_FOLDER_ID before running.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-drive/examples/client-folder-kit"
```

Command client-folder-kit creates a project root folder, standard subfolders,
and shares the project folder with a team member.

Set COMPOSIO_CONFIRM_WRITE=yes, DRIVE_CLIENT_NAME, and DRIVE_SHARE_EMAIL.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-drive/examples/organize-pdfs"
```

Command organize-pdfs locates loose PDF files in Google Drive root and moves
them into a monthly folder (YYYY-MM).

Because it creates a folder and moves files, set COMPOSIO_CONFIRM_WRITE=yes.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-drive/examples/watch-new-docs"
```

Command watch-new-docs reads the current Google Drive changes cursor and
lists recent changes in read-only mode. For continuous event-driven polling,
configure the GOOGLEDRIVE_FILE_CREATED_TRIGGER trigger in Composio.

