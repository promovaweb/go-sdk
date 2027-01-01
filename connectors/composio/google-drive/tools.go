package drive

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// Tool slug constants for the Google Drive toolkit.
const (
	// SlugAddFileSharingPreference is the Composio tool slug for Add file sharing preference (Deprecated).
	SlugAddFileSharingPreference = "GOOGLEDRIVE_ADD_FILE_SHARING_PREFERENCE"
	// SlugAddParent is the Composio tool slug for Insert File Parent (v2).
	SlugAddParent = "GOOGLEDRIVE_ADD_PARENT"
	// SlugAddProperty is the Composio tool slug for Insert Property (v2 API).
	SlugAddProperty = "GOOGLEDRIVE_ADD_PROPERTY"
	// SlugBatchGetSpreadsheetValues is the Composio tool slug for Batch Get Spreadsheet Values.
	SlugBatchGetSpreadsheetValues = "GOOGLEDRIVE_BATCH_GET_SPREADSHEET_VALUES"
	// SlugBatchUpdateSpreadsheetValues is the Composio tool slug for Batch Update Spreadsheet Values.
	SlugBatchUpdateSpreadsheetValues = "GOOGLEDRIVE_BATCH_UPDATE_SPREADSHEET_VALUES"
	// SlugClearSpreadsheetValues is the Composio tool slug for Clear Spreadsheet Values.
	SlugClearSpreadsheetValues = "GOOGLEDRIVE_CLEAR_SPREADSHEET_VALUES"
	// SlugCopyFile is the Composio tool slug for Copy file (Deprecated).
	SlugCopyFile = "GOOGLEDRIVE_COPY_FILE"
	// SlugCopyFileAdvanced is the Composio tool slug for Copy file with advanced options.
	SlugCopyFileAdvanced = "GOOGLEDRIVE_COPY_FILE_ADVANCED"
	// SlugCreateComment is the Composio tool slug for Create Comment.
	SlugCreateComment = "GOOGLEDRIVE_CREATE_COMMENT"
	// SlugCreateDrive is the Composio tool slug for Create Shared Drive.
	SlugCreateDrive = "GOOGLEDRIVE_CREATE_DRIVE"
	// SlugCreateFile is the Composio tool slug for Create File or Folder.
	SlugCreateFile = "GOOGLEDRIVE_CREATE_FILE"
	// SlugCreateFileFromText is the Composio tool slug for Create a File from Text.
	SlugCreateFileFromText = "GOOGLEDRIVE_CREATE_FILE_FROM_TEXT"
	// SlugCreateFolder is the Composio tool slug for Create a folder.
	SlugCreateFolder = "GOOGLEDRIVE_CREATE_FOLDER"
	// SlugCreatePermission is the Composio tool slug for Create Permission.
	SlugCreatePermission = "GOOGLEDRIVE_CREATE_PERMISSION"
	// SlugCreatePermissionsBatch is the Composio tool slug for Create Permissions Batch.
	SlugCreatePermissionsBatch = "GOOGLEDRIVE_CREATE_PERMISSIONS_BATCH"
	// SlugCreateReply is the Composio tool slug for Create Reply.
	SlugCreateReply = "GOOGLEDRIVE_CREATE_REPLY"
	// SlugCreateShortcut is the Composio tool slug for Create Shortcut to File/Folder.
	SlugCreateShortcut = "GOOGLEDRIVE_CREATE_SHORTCUT_TO_FILE"
	// SlugCreateTeamDrive is the Composio tool slug for Create Team Drive (Deprecated).
	SlugCreateTeamDrive = "GOOGLEDRIVE_CREATE_TEAM_DRIVE"
	// SlugDeleteChild is the Composio tool slug for Delete Child (v2).
	SlugDeleteChild = "GOOGLEDRIVE_DELETE_CHILD"
	// SlugDeleteComment is the Composio tool slug for Delete Comment.
	SlugDeleteComment = "GOOGLEDRIVE_DELETE_COMMENT"
	// SlugDeleteDrive is the Composio tool slug for Delete Shared Drive.
	SlugDeleteDrive = "GOOGLEDRIVE_DELETE_DRIVE"
	// SlugDeleteFile is the Composio tool slug for Delete file.
	SlugDeleteFile = "GOOGLEDRIVE_DELETE_FILE"
	// SlugDeleteFileOrFolder is the Composio tool slug for Delete folder or file.
	SlugDeleteFileOrFolder = "GOOGLEDRIVE_GOOGLE_DRIVE_DELETE_FOLDER_OR_FILE_ACTION"
	// SlugDeleteParent is the Composio tool slug for Delete Parent (v2).
	SlugDeleteParent = "GOOGLEDRIVE_DELETE_PARENT"
	// SlugDeletePermission is the Composio tool slug for Delete Permission.
	SlugDeletePermission = "GOOGLEDRIVE_DELETE_PERMISSION"
	// SlugDeleteProperty is the Composio tool slug for Delete Property (v2 API).
	SlugDeleteProperty = "GOOGLEDRIVE_DELETE_PROPERTY"
	// SlugDeleteReply is the Composio tool slug for Delete Reply.
	SlugDeleteReply = "GOOGLEDRIVE_DELETE_REPLY"
	// SlugDeleteRevision is the Composio tool slug for Delete Revision.
	SlugDeleteRevision = "GOOGLEDRIVE_DELETE_REVISION"
	// SlugDeleteTeamDrive is the Composio tool slug for Delete Team Drive (Deprecated).
	SlugDeleteTeamDrive = "GOOGLEDRIVE_DELETE_TEAM_DRIVE"
	// SlugDownloadFile is the Composio tool slug for Download a file from Google Drive.
	SlugDownloadFile = "GOOGLEDRIVE_DOWNLOAD_FILE"
	// SlugDownloadFileOperation is the Composio tool slug for Download file via operation.
	SlugDownloadFileOperation = "GOOGLEDRIVE_DOWNLOAD_FILE_OPERATION"
	// SlugDownloadFileRevision is the Composio tool slug for Download File Revision.
	SlugDownloadFileRevision = "GOOGLEDRIVE_DOWNLOAD_FILE_REVISION"
	// SlugDownloadFileV2 is the Composio tool slug for Download file content (Deprecated).
	SlugDownloadFileV2 = "GOOGLEDRIVE_DOWNLOAD_FILE2"
	// SlugEditFile is the Composio tool slug for Edit File.
	SlugEditFile = "GOOGLEDRIVE_EDIT_FILE"
	// SlugEmptyTrash is the Composio tool slug for Empty Trash.
	SlugEmptyTrash = "GOOGLEDRIVE_EMPTY_TRASH"
	// SlugExportWorkspaceFile is the Composio tool slug for Export Google Workspace file.
	SlugExportWorkspaceFile = "GOOGLEDRIVE_EXPORT_GOOGLE_WORKSPACE_FILE"
	// SlugFindFile is the Composio tool slug for Find file.
	SlugFindFile = "GOOGLEDRIVE_FIND_FILE"
	// SlugFindFolder is the Composio tool slug for Find folder.
	SlugFindFolder = "GOOGLEDRIVE_FIND_FOLDER"
	// SlugGenerateIDs is the Composio tool slug for Generate File IDs.
	SlugGenerateIDs = "GOOGLEDRIVE_GENERATE_IDS"
	// SlugGetAbout is the Composio tool slug for Get about.
	SlugGetAbout = "GOOGLEDRIVE_GET_ABOUT"
	// SlugGetApp is the Composio tool slug for Get App.
	SlugGetApp = "GOOGLEDRIVE_GET_APP"
	// SlugGetChange is the Composio tool slug for Get Change (v2 - Deprecated).
	SlugGetChange = "GOOGLEDRIVE_GET_CHANGE"
	// SlugGetChangesStartPageToken is the Composio tool slug for Get Changes Start Page Token.
	SlugGetChangesStartPageToken = "GOOGLEDRIVE_GET_CHANGES_START_PAGE_TOKEN"
	// SlugGetChild is the Composio tool slug for Get Child Reference (v2).
	SlugGetChild = "GOOGLEDRIVE_GET_CHILD"
	// SlugGetComment is the Composio tool slug for Get Comment.
	SlugGetComment = "GOOGLEDRIVE_GET_COMMENT"
	// SlugGetDocument is the Composio tool slug for Get Document.
	SlugGetDocument = "GOOGLEDRIVE_GET_DOCUMENT"
	// SlugGetDrive is the Composio tool slug for Get Shared Drive.
	SlugGetDrive = "GOOGLEDRIVE_GET_DRIVE"
	// SlugGetFileMetadata is the Composio tool slug for Get File Metadata.
	SlugGetFileMetadata = "GOOGLEDRIVE_GET_FILE_METADATA"
	// SlugGetFileProperty is the Composio tool slug for Get Property (v2).
	SlugGetFileProperty = "GOOGLEDRIVE_GET_FILE_PROPERTY"
	// SlugGetFileV2 is the Composio tool slug for Get File (v2 API) (Deprecated).
	SlugGetFileV2 = "GOOGLEDRIVE_GET_FILE_V2"
	// SlugGetForm is the Composio tool slug for Get Google Form.
	SlugGetForm = "GOOGLEDRIVE_GET_FORM"
	// SlugGetParent is the Composio tool slug for Get Parent Reference (v2).
	SlugGetParent = "GOOGLEDRIVE_GET_PARENT"
	// SlugGetPermission is the Composio tool slug for Get Permission.
	SlugGetPermission = "GOOGLEDRIVE_GET_PERMISSION"
	// SlugGetPermissionIDForEmail is the Composio tool slug for Get Permission ID for Email.
	SlugGetPermissionIDForEmail = "GOOGLEDRIVE_GET_PERMISSION_ID_FOR_EMAIL"
	// SlugGetPresentation is the Composio tool slug for Get Google Slides Presentation.
	SlugGetPresentation = "GOOGLEDRIVE_GET_PRESENTATION"
	// SlugGetPresentationPageThumbnail is the Composio tool slug for Get Presentation Page Thumbnail.
	SlugGetPresentationPageThumbnail = "GOOGLEDRIVE_GET_PRESENTATION_PAGE_THUMBNAIL"
	// SlugGetReply is the Composio tool slug for Get Reply.
	SlugGetReply = "GOOGLEDRIVE_GET_REPLY"
	// SlugGetRevision is the Composio tool slug for Get Revision.
	SlugGetRevision = "GOOGLEDRIVE_GET_REVISION"
	// SlugGetSpreadsheet is the Composio tool slug for Get Spreadsheet.
	SlugGetSpreadsheet = "GOOGLEDRIVE_GET_SPREADSHEET"
	// SlugGetSpreadsheetValues is the Composio tool slug for Get Spreadsheet Values.
	SlugGetSpreadsheetValues = "GOOGLEDRIVE_GET_SPREADSHEET_VALUES"
	// SlugGetTeamDrive is the Composio tool slug for Get Team Drive (Deprecated).
	SlugGetTeamDrive = "GOOGLEDRIVE_GET_TEAM_DRIVE"
	// SlugHideDrive is the Composio tool slug for Hide Shared Drive.
	SlugHideDrive = "GOOGLEDRIVE_HIDE_DRIVE"
	// SlugInsertChild is the Composio tool slug for Insert Child Into Folder (v2).
	SlugInsertChild = "GOOGLEDRIVE_INSERT_CHILD"
	// SlugListAccessProposals is the Composio tool slug for List Access Proposals.
	SlugListAccessProposals = "GOOGLEDRIVE_LIST_ACCESS_PROPOSALS"
	// SlugListApprovals is the Composio tool slug for List Approvals.
	SlugListApprovals = "GOOGLEDRIVE_LIST_APPROVALS"
	// SlugListChanges is the Composio tool slug for List Changes.
	SlugListChanges = "GOOGLEDRIVE_LIST_CHANGES"
	// SlugListChildrenV2 is the Composio tool slug for List Folder Children (v2).
	SlugListChildrenV2 = "GOOGLEDRIVE_LIST_CHILDREN_V2"
	// SlugListComments is the Composio tool slug for List Comments.
	SlugListComments = "GOOGLEDRIVE_LIST_COMMENTS"
	// SlugListFileLabels is the Composio tool slug for List File Labels.
	SlugListFileLabels = "GOOGLEDRIVE_LIST_FILE_LABELS"
	// SlugListFileProperties is the Composio tool slug for List Properties (v2 API).
	SlugListFileProperties = "GOOGLEDRIVE_LIST_FILE_PROPERTIES"
	// SlugListFiles is the Composio tool slug for List Files and Folders (Deprecated).
	SlugListFiles = "GOOGLEDRIVE_LIST_FILES"
	// SlugListFormResponses is the Composio tool slug for List Google Form Responses.
	SlugListFormResponses = "GOOGLEDRIVE_LIST_FORM_RESPONSES"
	// SlugListLabelDefinitions is the Composio tool slug for List Label Definitions.
	SlugListLabelDefinitions = "GOOGLEDRIVE_LIST_LABEL_DEFINITIONS"
	// SlugListPermissions is the Composio tool slug for List Permissions.
	SlugListPermissions = "GOOGLEDRIVE_LIST_PERMISSIONS"
	// SlugListReplies is the Composio tool slug for List Replies to Comment.
	SlugListReplies = "GOOGLEDRIVE_LIST_REPLIES"
	// SlugListRevisions is the Composio tool slug for List File Revisions.
	SlugListRevisions = "GOOGLEDRIVE_LIST_REVISIONS"
	// SlugListSharedDrives is the Composio tool slug for List Shared Drives.
	SlugListSharedDrives = "GOOGLEDRIVE_LIST_SHARED_DRIVES"
	// SlugListTeamDrives is the Composio tool slug for List Team Drives (Deprecated).
	SlugListTeamDrives = "GOOGLEDRIVE_LIST_TEAM_DRIVES"
	// SlugModifyFileLabels is the Composio tool slug for Modify File Labels.
	SlugModifyFileLabels = "GOOGLEDRIVE_MODIFY_FILE_LABELS"
	// SlugMoveFile is the Composio tool slug for Move File.
	SlugMoveFile = "GOOGLEDRIVE_MOVE_FILE"
	// SlugParseFile is the Composio tool slug for Export or download a file.
	SlugParseFile = "GOOGLEDRIVE_PARSE_FILE"
	// SlugPatchPermission is the Composio tool slug for Patch Permission.
	SlugPatchPermission = "GOOGLEDRIVE_PATCH_PERMISSION"
	// SlugPatchProperty is the Composio tool slug for Patch Property (v2 API).
	SlugPatchProperty = "GOOGLEDRIVE_PATCH_PROPERTY"
	// SlugReadSpreadsheetValues is the Composio tool slug for Read Spreadsheet Values.
	SlugReadSpreadsheetValues = "GOOGLEDRIVE_READ_SPREADSHEET_VALUES"
	// SlugResumableUpload is the Composio tool slug for Resumable Upload.
	SlugResumableUpload = "GOOGLEDRIVE_RESUMABLE_UPLOAD"
	// SlugStopWatchChannel is the Composio tool slug for Stop Watch Channel.
	SlugStopWatchChannel = "GOOGLEDRIVE_STOP_WATCH_CHANNEL"
	// SlugTrashFile is the Composio tool slug for Trash File.
	SlugTrashFile = "GOOGLEDRIVE_TRASH_FILE"
	// SlugUnhideDrive is the Composio tool slug for Unhide Shared Drive.
	SlugUnhideDrive = "GOOGLEDRIVE_UNHIDE_DRIVE"
	// SlugUntrashFile is the Composio tool slug for Untrash File.
	SlugUntrashFile = "GOOGLEDRIVE_UNTRASH_FILE"
	// SlugUpdateComment is the Composio tool slug for Update Comment.
	SlugUpdateComment = "GOOGLEDRIVE_UPDATE_COMMENT"
	// SlugUpdateDrive is the Composio tool slug for Update Shared Drive.
	SlugUpdateDrive = "GOOGLEDRIVE_UPDATE_DRIVE"
	// SlugUpdateFileMetadataPatch is the Composio tool slug for Update File Metadata (PATCH v2).
	SlugUpdateFileMetadataPatch = "GOOGLEDRIVE_UPDATE_FILE_METADATA_PATCH"
	// SlugUpdateFileProperty is the Composio tool slug for Update Property (v2 API).
	SlugUpdateFileProperty = "GOOGLEDRIVE_UPDATE_FILE_PROPERTY"
	// SlugUpdateFilePut is the Composio tool slug for Update File (Metadata).
	SlugUpdateFilePut = "GOOGLEDRIVE_UPDATE_FILE_PUT"
	// SlugUpdateFileRevisionMetadata is the Composio tool slug for Update File Revision Metadata.
	SlugUpdateFileRevisionMetadata = "GOOGLEDRIVE_UPDATE_FILE_REVISION_METADATA"
	// SlugUpdatePermission is the Composio tool slug for Update Permission.
	SlugUpdatePermission = "GOOGLEDRIVE_UPDATE_PERMISSION"
	// SlugUpdateReply is the Composio tool slug for Update Reply.
	SlugUpdateReply = "GOOGLEDRIVE_UPDATE_REPLY"
	// SlugUpdateSpreadsheetValues is the Composio tool slug for Update Spreadsheet Values.
	SlugUpdateSpreadsheetValues = "GOOGLEDRIVE_UPDATE_SPREADSHEET_VALUES"
	// SlugUpdateTeamDrive is the Composio tool slug for Update Team Drive (Deprecated).
	SlugUpdateTeamDrive = "GOOGLEDRIVE_UPDATE_TEAM_DRIVE"
	// SlugUploadFile is the Composio tool slug for Upload File.
	SlugUploadFile = "GOOGLEDRIVE_UPLOAD_FILE"
	// SlugUploadFromURL is the Composio tool slug for Upload File from URL to Drive.
	SlugUploadFromURL = "GOOGLEDRIVE_UPLOAD_FROM_URL"
	// SlugUploadUpdateFile is the Composio tool slug for Upload/Update File Content.
	SlugUploadUpdateFile = "GOOGLEDRIVE_UPLOAD_UPDATE_FILE"
	// SlugWatchChanges is the Composio tool slug for Watch Drive Changes.
	SlugWatchChanges = "GOOGLEDRIVE_WATCH_CHANGES"
	// SlugWatchFile is the Composio tool slug for Watch File for Changes.
	SlugWatchFile = "GOOGLEDRIVE_WATCH_FILE"
	// SlugWriteSpreadsheetValues is the Composio tool slug for Write Spreadsheet Values.
	SlugWriteSpreadsheetValues = "GOOGLEDRIVE_WRITE_SPREADSHEET_VALUES"
)

// AddFileSharingPreferenceParams holds input parameters for [Client.AddFileSharingPreference] (GOOGLEDRIVE_ADD_FILE_SHARING_PREFERENCE).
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

// AddFileSharingPreference executes GOOGLEDRIVE_ADD_FILE_SHARING_PREFERENCE (Add file sharing preference (Deprecated)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Google Drive toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) AddFileSharingPreference(ctx context.Context, in AddFileSharingPreferenceParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Role) == "" {
		return ToolResult{}, nil, errors.New("drive: role is required")
	}
	if strings.TrimSpace(in.Type) == "" {
		return ToolResult{}, nil, errors.New("drive: type is required")
	}
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: file_id is required")
	}
	return c.execute(ctx, SlugAddFileSharingPreference, in)
}

// AddParentParams holds input parameters for [Client.AddParent] (GOOGLEDRIVE_ADD_PARENT).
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

// AddParent executes GOOGLEDRIVE_ADD_PARENT (Insert File Parent (v2)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AddParent(ctx context.Context, in AddParentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("drive: id is required")
	}
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: fileId is required")
	}
	return c.execute(ctx, SlugAddParent, in)
}

// AddPropertyParams holds input parameters for [Client.AddProperty] (GOOGLEDRIVE_ADD_PROPERTY).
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

// AddProperty executes GOOGLEDRIVE_ADD_PROPERTY (Insert Property (v2 API)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AddProperty(ctx context.Context, in AddPropertyParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: fileId is required")
	}
	if strings.TrimSpace(in.PropertyKey) == "" {
		return ToolResult{}, nil, errors.New("drive: property_key is required")
	}
	if strings.TrimSpace(in.PropertyValue) == "" {
		return ToolResult{}, nil, errors.New("drive: property_value is required")
	}
	return c.execute(ctx, SlugAddProperty, in)
}

// BatchGetSpreadsheetValuesParams holds input parameters for [Client.BatchGetSpreadsheetValues] (GOOGLEDRIVE_BATCH_GET_SPREADSHEET_VALUES).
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

// BatchGetSpreadsheetValues executes GOOGLEDRIVE_BATCH_GET_SPREADSHEET_VALUES (Batch Get Spreadsheet Values).
func (c *Client) BatchGetSpreadsheetValues(ctx context.Context, in BatchGetSpreadsheetValuesParams) (ToolResult, *composio.Response, error) {
	if len(in.Ranges) == 0 {
		return ToolResult{}, nil, errors.New("drive: ranges is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("drive: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugBatchGetSpreadsheetValues, in)
}

// BatchUpdateSpreadsheetValuesParams holds input parameters for [Client.BatchUpdateSpreadsheetValues] (GOOGLEDRIVE_BATCH_UPDATE_SPREADSHEET_VALUES).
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

// BatchUpdateSpreadsheetValues executes GOOGLEDRIVE_BATCH_UPDATE_SPREADSHEET_VALUES (Batch Update Spreadsheet Values).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) BatchUpdateSpreadsheetValues(ctx context.Context, in BatchUpdateSpreadsheetValuesParams) (ToolResult, *composio.Response, error) {
	if len(in.Data) == 0 {
		return ToolResult{}, nil, errors.New("drive: data is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("drive: spreadsheet_id is required")
	}
	if strings.TrimSpace(in.ValueInputOption) == "" {
		return ToolResult{}, nil, errors.New("drive: value_input_option is required")
	}
	return c.execute(ctx, SlugBatchUpdateSpreadsheetValues, in)
}

// ClearSpreadsheetValuesParams holds input parameters for [Client.ClearSpreadsheetValues] (GOOGLEDRIVE_CLEAR_SPREADSHEET_VALUES).
type ClearSpreadsheetValuesParams struct {
	// Range: The A1 or R1C1 notation of the single range whose values should be permanently cleared, such as 'Sheet1!A1:B10'.
	Range string `json:"range"`
	// SpreadsheetID: The ID of the Google Sheets spreadsheet containing the values to clear.
	SpreadsheetID string `json:"spreadsheet_id"`
}

// ClearSpreadsheetValues executes GOOGLEDRIVE_CLEAR_SPREADSHEET_VALUES (Clear Spreadsheet Values).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) ClearSpreadsheetValues(ctx context.Context, in ClearSpreadsheetValuesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Range) == "" {
		return ToolResult{}, nil, errors.New("drive: range is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("drive: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugClearSpreadsheetValues, in)
}

// CopyFileParams holds input parameters for [Client.CopyFile] (GOOGLEDRIVE_COPY_FILE).
type CopyFileParams struct {
	// FileID: The unique identifier for the file on Google Drive that you want to copy.
	FileID string `json:"file_id"`
	// NewTitle: The title to assign to the new copy of the file.
	NewTitle string `json:"new_title,omitzero"`
}

// CopyFile executes GOOGLEDRIVE_COPY_FILE (Copy file (Deprecated)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Google Drive toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) CopyFile(ctx context.Context, in CopyFileParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: file_id is required")
	}
	return c.execute(ctx, SlugCopyFile, in)
}

// CopyFileAdvancedParams holds input parameters for [Client.CopyFileAdvanced] (GOOGLEDRIVE_COPY_FILE_ADVANCED).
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

// CopyFileAdvanced executes GOOGLEDRIVE_COPY_FILE_ADVANCED (Copy file with advanced options).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CopyFileAdvanced(ctx context.Context, in CopyFileAdvancedParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: fileId is required")
	}
	return c.execute(ctx, SlugCopyFileAdvanced, in)
}

// CreateCommentParams holds input parameters for [Client.CreateComment] (GOOGLEDRIVE_CREATE_COMMENT).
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

// CreateComment executes GOOGLEDRIVE_CREATE_COMMENT (Create Comment).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateComment(ctx context.Context, in CreateCommentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Content) == "" {
		return ToolResult{}, nil, errors.New("drive: content is required")
	}
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: file_id is required")
	}
	return c.execute(ctx, SlugCreateComment, in)
}

// CreateDriveParams holds input parameters for [Client.CreateDrive] (GOOGLEDRIVE_CREATE_DRIVE).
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

// CreateDrive executes GOOGLEDRIVE_CREATE_DRIVE (Create Shared Drive).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateDrive(ctx context.Context, in CreateDriveParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("drive: name is required")
	}
	return c.execute(ctx, SlugCreateDrive, in)
}

// CreateFileParams holds input parameters for [Client.CreateFile] (GOOGLEDRIVE_CREATE_FILE).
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

// CreateFile executes GOOGLEDRIVE_CREATE_FILE (Create File or Folder).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateFile(ctx context.Context, in CreateFileParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugCreateFile, in)
}

// CreateFileFromTextParams holds input parameters for [Client.CreateFileFromText] (GOOGLEDRIVE_CREATE_FILE_FROM_TEXT).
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

// CreateFileFromText executes GOOGLEDRIVE_CREATE_FILE_FROM_TEXT (Create a File from Text).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateFileFromText(ctx context.Context, in CreateFileFromTextParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileName) == "" {
		return ToolResult{}, nil, errors.New("drive: file_name is required")
	}
	if strings.TrimSpace(in.TextContent) == "" {
		return ToolResult{}, nil, errors.New("drive: text_content is required")
	}
	return c.execute(ctx, SlugCreateFileFromText, in)
}

// CreateFolderParams holds input parameters for [Client.CreateFolder] (GOOGLEDRIVE_CREATE_FOLDER).
type CreateFolderParams struct {
	// Name: Name for the new folder.
	Name string `json:"name"`
	// ParentID: ID or exact name of an EXISTING parent folder.
	ParentID string `json:"parent_id,omitzero"`
}

// CreateFolder executes GOOGLEDRIVE_CREATE_FOLDER (Create a folder).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateFolder(ctx context.Context, in CreateFolderParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("drive: name is required")
	}
	return c.execute(ctx, SlugCreateFolder, in)
}

// CreatePermissionParams holds input parameters for [Client.CreatePermission] (GOOGLEDRIVE_CREATE_PERMISSION).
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

// CreatePermission executes GOOGLEDRIVE_CREATE_PERMISSION (Create Permission).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreatePermission(ctx context.Context, in CreatePermissionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Role) == "" {
		return ToolResult{}, nil, errors.New("drive: role is required")
	}
	if strings.TrimSpace(in.Type) == "" {
		return ToolResult{}, nil, errors.New("drive: type is required")
	}
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: file_id is required")
	}
	return c.execute(ctx, SlugCreatePermission, in)
}

// CreatePermissionsBatchParams holds input parameters for [Client.CreatePermissionsBatch] (GOOGLEDRIVE_CREATE_PERMISSIONS_BATCH).
type CreatePermissionsBatchParams struct {
	// Permissions: A list of permissions to create.
	Permissions []json.RawMessage `json:"permissions"`
}

// CreatePermissionsBatch executes GOOGLEDRIVE_CREATE_PERMISSIONS_BATCH (Create Permissions Batch).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreatePermissionsBatch(ctx context.Context, in CreatePermissionsBatchParams) (ToolResult, *composio.Response, error) {
	if len(in.Permissions) == 0 {
		return ToolResult{}, nil, errors.New("drive: permissions is required")
	}
	return c.execute(ctx, SlugCreatePermissionsBatch, in)
}

// CreateReplyParams holds input parameters for [Client.CreateReply] (GOOGLEDRIVE_CREATE_REPLY).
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

// CreateReply executes GOOGLEDRIVE_CREATE_REPLY (Create Reply).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateReply(ctx context.Context, in CreateReplyParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Content) == "" {
		return ToolResult{}, nil, errors.New("drive: content is required")
	}
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: file_id is required")
	}
	if strings.TrimSpace(in.CommentID) == "" {
		return ToolResult{}, nil, errors.New("drive: comment_id is required")
	}
	return c.execute(ctx, SlugCreateReply, in)
}

// CreateShortcutParams holds input parameters for [Client.CreateShortcut] (GOOGLEDRIVE_CREATE_SHORTCUT_TO_FILE).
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

// CreateShortcut executes GOOGLEDRIVE_CREATE_SHORTCUT_TO_FILE (Create Shortcut to File/Folder).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateShortcut(ctx context.Context, in CreateShortcutParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("drive: name is required")
	}
	if strings.TrimSpace(in.TargetID) == "" {
		return ToolResult{}, nil, errors.New("drive: target_id is required")
	}
	return c.execute(ctx, SlugCreateShortcut, in)
}

// CreateTeamDriveParams holds input parameters for [Client.CreateTeamDrive] (GOOGLEDRIVE_CREATE_TEAM_DRIVE).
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

// CreateTeamDrive executes GOOGLEDRIVE_CREATE_TEAM_DRIVE (Create Team Drive (Deprecated)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Google Drive toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) CreateTeamDrive(ctx context.Context, in CreateTeamDriveParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("drive: name is required")
	}
	return c.execute(ctx, SlugCreateTeamDrive, in)
}

// DeleteChildParams holds input parameters for [Client.DeleteChild] (GOOGLEDRIVE_DELETE_CHILD).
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

// DeleteChild executes GOOGLEDRIVE_DELETE_CHILD (Delete Child (v2)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) DeleteChild(ctx context.Context, in DeleteChildParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChildID) == "" {
		return ToolResult{}, nil, errors.New("drive: childId is required")
	}
	if strings.TrimSpace(in.FolderID) == "" {
		return ToolResult{}, nil, errors.New("drive: folderId is required")
	}
	return c.execute(ctx, SlugDeleteChild, in)
}

// DeleteCommentParams holds input parameters for [Client.DeleteComment] (GOOGLEDRIVE_DELETE_COMMENT).
type DeleteCommentParams struct {
	// FileID: The ID of the file.
	FileID string `json:"file_id"`
	// CommentID: The ID of the comment.
	CommentID string `json:"comment_id"`
}

// DeleteComment executes GOOGLEDRIVE_DELETE_COMMENT (Delete Comment).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteComment(ctx context.Context, in DeleteCommentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: file_id is required")
	}
	if strings.TrimSpace(in.CommentID) == "" {
		return ToolResult{}, nil, errors.New("drive: comment_id is required")
	}
	return c.execute(ctx, SlugDeleteComment, in)
}

// DeleteDriveParams holds input parameters for [Client.DeleteDrive] (GOOGLEDRIVE_DELETE_DRIVE).
type DeleteDriveParams struct {
	// DriveID: The ID of the shared drive.
	DriveID string `json:"driveId"`
	// AllowItemDeletion: Whether any items inside the shared drive should also be deleted.
	AllowItemDeletion *bool `json:"allowItemDeletion,omitzero"`
	// UseDomainAdminAccess: Issue the request as a domain administrator; if set to true, then the requester will be granted access if they are an administrator of...
	UseDomainAdminAccess *bool `json:"useDomainAdminAccess,omitzero"`
}

// DeleteDrive executes GOOGLEDRIVE_DELETE_DRIVE (Delete Shared Drive).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteDrive(ctx context.Context, in DeleteDriveParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DriveID) == "" {
		return ToolResult{}, nil, errors.New("drive: driveId is required")
	}
	return c.execute(ctx, SlugDeleteDrive, in)
}

// DeleteFileParams holds input parameters for [Client.DeleteFile] (GOOGLEDRIVE_DELETE_FILE).
type DeleteFileParams struct {
	// FileID: The ID of the file to delete.
	FileID string `json:"fileId"`
	// SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supportsAllDrives,omitzero"`
	// EnforceSingleParent: Deprecated parameter.
	EnforceSingleParent *bool `json:"enforceSingleParent,omitzero"`
}

// DeleteFile executes GOOGLEDRIVE_DELETE_FILE (Delete file).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
//
// Deprecated: Marked deprecated in the Composio Google Drive toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) DeleteFile(ctx context.Context, in DeleteFileParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: fileId is required")
	}
	return c.execute(ctx, SlugDeleteFile, in)
}

// DeleteFileOrFolderParams holds input parameters for [Client.DeleteFileOrFolder] (GOOGLEDRIVE_GOOGLE_DRIVE_DELETE_FOLDER_OR_FILE_ACTION).
type DeleteFileOrFolderParams struct {
	// FileID: The ID of the file or folder to delete.
	FileID string `json:"fileId"`
	// SupportsAllDrives: Whether the application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supportsAllDrives,omitzero"`
}

// DeleteFileOrFolder executes GOOGLEDRIVE_GOOGLE_DRIVE_DELETE_FOLDER_OR_FILE_ACTION (Delete folder or file).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteFileOrFolder(ctx context.Context, in DeleteFileOrFolderParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: fileId is required")
	}
	return c.execute(ctx, SlugDeleteFileOrFolder, in)
}

// DeleteParentParams holds input parameters for [Client.DeleteParent] (GOOGLEDRIVE_DELETE_PARENT).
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

// DeleteParent executes GOOGLEDRIVE_DELETE_PARENT (Delete Parent (v2)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) DeleteParent(ctx context.Context, in DeleteParentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: fileId is required")
	}
	if strings.TrimSpace(in.ParentID) == "" {
		return ToolResult{}, nil, errors.New("drive: parentId is required")
	}
	return c.execute(ctx, SlugDeleteParent, in)
}

// DeletePermissionParams holds input parameters for [Client.DeletePermission] (GOOGLEDRIVE_DELETE_PERMISSION).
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

// DeletePermission executes GOOGLEDRIVE_DELETE_PERMISSION (Delete Permission).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) DeletePermission(ctx context.Context, in DeletePermissionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: file_id is required")
	}
	if strings.TrimSpace(in.PermissionID) == "" {
		return ToolResult{}, nil, errors.New("drive: permission_id is required")
	}
	return c.execute(ctx, SlugDeletePermission, in)
}

// DeletePropertyParams holds input parameters for [Client.DeleteProperty] (GOOGLEDRIVE_DELETE_PROPERTY).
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

// DeleteProperty executes GOOGLEDRIVE_DELETE_PROPERTY (Delete Property (v2 API)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) DeleteProperty(ctx context.Context, in DeletePropertyParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: fileId is required")
	}
	if strings.TrimSpace(in.PropertyKey) == "" {
		return ToolResult{}, nil, errors.New("drive: propertyKey is required")
	}
	return c.execute(ctx, SlugDeleteProperty, in)
}

// DeleteReplyParams holds input parameters for [Client.DeleteReply] (GOOGLEDRIVE_DELETE_REPLY).
type DeleteReplyParams struct {
	// FileID: The ID of the file.
	FileID string `json:"file_id"`
	// ReplyID: The ID of the reply.
	ReplyID string `json:"reply_id"`
	// CommentID: The ID of the comment.
	CommentID string `json:"comment_id"`
}

// DeleteReply executes GOOGLEDRIVE_DELETE_REPLY (Delete Reply).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteReply(ctx context.Context, in DeleteReplyParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: file_id is required")
	}
	if strings.TrimSpace(in.ReplyID) == "" {
		return ToolResult{}, nil, errors.New("drive: reply_id is required")
	}
	if strings.TrimSpace(in.CommentID) == "" {
		return ToolResult{}, nil, errors.New("drive: comment_id is required")
	}
	return c.execute(ctx, SlugDeleteReply, in)
}

// DeleteRevisionParams holds input parameters for [Client.DeleteRevision] (GOOGLEDRIVE_DELETE_REVISION).
type DeleteRevisionParams struct {
	// FileID: The ID of the file.
	FileID string `json:"file_id"`
	// RevisionID: The ID of the revision to delete.
	RevisionID string `json:"revision_id"`
}

// DeleteRevision executes GOOGLEDRIVE_DELETE_REVISION (Delete Revision).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteRevision(ctx context.Context, in DeleteRevisionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: file_id is required")
	}
	if strings.TrimSpace(in.RevisionID) == "" {
		return ToolResult{}, nil, errors.New("drive: revision_id is required")
	}
	return c.execute(ctx, SlugDeleteRevision, in)
}

// DeleteTeamDriveParams holds input parameters for [Client.DeleteTeamDrive] (GOOGLEDRIVE_DELETE_TEAM_DRIVE).
type DeleteTeamDriveParams struct {
	// TeamDriveID: The ID of the Team Drive to delete.
	TeamDriveID string `json:"teamDriveId"`
}

// DeleteTeamDrive executes GOOGLEDRIVE_DELETE_TEAM_DRIVE (Delete Team Drive (Deprecated)).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
//
// Deprecated: Marked deprecated in the Composio Google Drive toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) DeleteTeamDrive(ctx context.Context, in DeleteTeamDriveParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TeamDriveID) == "" {
		return ToolResult{}, nil, errors.New("drive: teamDriveId is required")
	}
	return c.execute(ctx, SlugDeleteTeamDrive, in)
}

// DownloadFileParams holds input parameters for [Client.DownloadFile] (GOOGLEDRIVE_DOWNLOAD_FILE).
type DownloadFileParams struct {
	// FileID: The unique identifier of the file to be downloaded from Google Drive.
	FileID string `json:"fileId"`
	// MIMEType: ONLY for Google Workspace documents (Docs, Sheets, Slides, Drawings).
	MIMEType string `json:"mime_type,omitzero"`
}

// DownloadFile executes GOOGLEDRIVE_DOWNLOAD_FILE (Download a file from Google Drive).
func (c *Client) DownloadFile(ctx context.Context, in DownloadFileParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: fileId is required")
	}
	return c.execute(ctx, SlugDownloadFile, in)
}

// DownloadFileOperationParams holds input parameters for [Client.DownloadFileOperation] (GOOGLEDRIVE_DOWNLOAD_FILE_OPERATION).
type DownloadFileOperationParams struct {
	// FileID: The ID of the file to download.
	FileID string `json:"file_id"`
	// MIMEType: The MIME type for exporting Google Workspace documents (Google Docs, Sheets, Slides, etc.) to different formats.
	MIMEType string `json:"mime_type,omitzero"`
	// RevisionID: The ID of the revision to download.
	RevisionID string `json:"revision_id,omitzero"`
}

// DownloadFileOperation executes GOOGLEDRIVE_DOWNLOAD_FILE_OPERATION (Download file via operation).
func (c *Client) DownloadFileOperation(ctx context.Context, in DownloadFileOperationParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: file_id is required")
	}
	return c.execute(ctx, SlugDownloadFileOperation, in)
}

// DownloadFileRevisionParams holds input parameters for [Client.DownloadFileRevision] (GOOGLEDRIVE_DOWNLOAD_FILE_REVISION).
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

// DownloadFileRevision executes GOOGLEDRIVE_DOWNLOAD_FILE_REVISION (Download File Revision).
func (c *Client) DownloadFileRevision(ctx context.Context, in DownloadFileRevisionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: file_id is required")
	}
	if strings.TrimSpace(in.RevisionID) == "" {
		return ToolResult{}, nil, errors.New("drive: revision_id is required")
	}
	return c.execute(ctx, SlugDownloadFileRevision, in)
}

// DownloadFileV2Params holds input parameters for [Client.DownloadFileV2] (GOOGLEDRIVE_DOWNLOAD_FILE2).
type DownloadFileV2Params struct {
	// FileID: The ID of the file to download.
	FileID string `json:"file_id"`
}

// DownloadFileV2 executes GOOGLEDRIVE_DOWNLOAD_FILE2 (Download file content (Deprecated)).
//
// Deprecated: Marked deprecated in the Composio Google Drive toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) DownloadFileV2(ctx context.Context, in DownloadFileV2Params) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: file_id is required")
	}
	return c.execute(ctx, SlugDownloadFileV2, in)
}

// EditFileParams holds input parameters for [Client.EditFile] (GOOGLEDRIVE_EDIT_FILE).
type EditFileParams struct {
	// Content: New textual content to overwrite the existing file; will be UTF-8 encoded for upload.
	Content string `json:"content"`
	// FileID: ID of the Google Drive file to update.
	FileID string `json:"file_id"`
	// MIMEType: MIME type of the content being uploaded.
	MIMEType string `json:"mime_type,omitzero"`
}

// EditFile executes GOOGLEDRIVE_EDIT_FILE (Edit File).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) EditFile(ctx context.Context, in EditFileParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Content) == "" {
		return ToolResult{}, nil, errors.New("drive: content is required")
	}
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: file_id is required")
	}
	return c.execute(ctx, SlugEditFile, in)
}

// EmptyTrashParams holds input parameters for [Client.EmptyTrash] (GOOGLEDRIVE_EMPTY_TRASH).
type EmptyTrashParams struct {
	// DriveID: If set, empties the trash of the provided shared drive.
	DriveID string `json:"driveId,omitzero"`
	// EnforceSingleParent: Deprecated: If an item is not in a shared drive and its last parent is deleted but the item itself is not, the item will be placed under...
	EnforceSingleParent *bool `json:"enforceSingleParent,omitzero"`
}

// EmptyTrash executes GOOGLEDRIVE_EMPTY_TRASH (Empty Trash).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) EmptyTrash(ctx context.Context, in EmptyTrashParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugEmptyTrash, in)
}

// ExportWorkspaceFileParams holds input parameters for [Client.ExportWorkspaceFile] (GOOGLEDRIVE_EXPORT_GOOGLE_WORKSPACE_FILE).
type ExportWorkspaceFileParams struct {
	// FileID: The ID of the Google Workspace file to export.
	FileID string `json:"fileId"`
	// MIMEType: The MIME type of the format requested for this export.
	MIMEType string `json:"mimeType"`
}

// ExportWorkspaceFile executes GOOGLEDRIVE_EXPORT_GOOGLE_WORKSPACE_FILE (Export Google Workspace file).
func (c *Client) ExportWorkspaceFile(ctx context.Context, in ExportWorkspaceFileParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: fileId is required")
	}
	if strings.TrimSpace(in.MIMEType) == "" {
		return ToolResult{}, nil, errors.New("drive: mimeType is required")
	}
	return c.execute(ctx, SlugExportWorkspaceFile, in)
}

// FindFileParams holds input parameters for [Client.FindFile] (GOOGLEDRIVE_FIND_FILE).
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

// FindFile executes GOOGLEDRIVE_FIND_FILE (Find file).
func (c *Client) FindFile(ctx context.Context, in FindFileParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugFindFile, in)
}

// FindFolderParams holds input parameters for [Client.FindFolder] (GOOGLEDRIVE_FIND_FOLDER).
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

// FindFolder executes GOOGLEDRIVE_FIND_FOLDER (Find folder).
func (c *Client) FindFolder(ctx context.Context, in FindFolderParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugFindFolder, in)
}

// GenerateIDsParams holds input parameters for [Client.GenerateIDs] (GOOGLEDRIVE_GENERATE_IDS).
type GenerateIDsParams struct {
	// Type: The type of items for which the IDs can be used.
	Type string `json:"type,omitzero"`
	// Count: The number of IDs to return.
	Count *int64 `json:"count,omitzero"`
	// Space: The space in which the IDs can be used.
	Space string `json:"space,omitzero"`
}

// GenerateIDs executes GOOGLEDRIVE_GENERATE_IDS (Generate File IDs).
func (c *Client) GenerateIDs(ctx context.Context, in GenerateIDsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGenerateIDs, in)
}

// GetAboutParams holds input parameters for [Client.GetAbout] (GOOGLEDRIVE_GET_ABOUT).
type GetAboutParams struct {
	// Fields: A comma-separated list of fields to include in the response.
	Fields string `json:"fields,omitzero"`
}

// GetAbout executes GOOGLEDRIVE_GET_ABOUT (Get about).
func (c *Client) GetAbout(ctx context.Context, in GetAboutParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetAbout, in)
}

// GetAppParams holds input parameters for [Client.GetApp] (GOOGLEDRIVE_GET_APP).
type GetAppParams struct {
	// AppID: The ID of the app.
	AppID string `json:"appId"`
}

// GetApp executes GOOGLEDRIVE_GET_APP (Get App).
func (c *Client) GetApp(ctx context.Context, in GetAppParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AppID) == "" {
		return ToolResult{}, nil, errors.New("drive: appId is required")
	}
	return c.execute(ctx, SlugGetApp, in)
}

// GetChangeParams holds input parameters for [Client.GetChange] (GOOGLEDRIVE_GET_CHANGE).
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

// GetChange executes GOOGLEDRIVE_GET_CHANGE (Get Change (v2 - Deprecated)).
//
// Deprecated: Marked deprecated in the Composio Google Drive toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) GetChange(ctx context.Context, in GetChangeParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChangeID) == "" {
		return ToolResult{}, nil, errors.New("drive: changeId is required")
	}
	return c.execute(ctx, SlugGetChange, in)
}

// GetChangesStartPageTokenParams holds input parameters for [Client.GetChangesStartPageToken] (GOOGLEDRIVE_GET_CHANGES_START_PAGE_TOKEN).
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

// GetChangesStartPageToken executes GOOGLEDRIVE_GET_CHANGES_START_PAGE_TOKEN (Get Changes Start Page Token).
func (c *Client) GetChangesStartPageToken(ctx context.Context, in GetChangesStartPageTokenParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetChangesStartPageToken, in)
}

// GetChildParams holds input parameters for [Client.GetChild] (GOOGLEDRIVE_GET_CHILD).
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

// GetChild executes GOOGLEDRIVE_GET_CHILD (Get Child Reference (v2)).
func (c *Client) GetChild(ctx context.Context, in GetChildParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ChildID) == "" {
		return ToolResult{}, nil, errors.New("drive: childId is required")
	}
	if strings.TrimSpace(in.FolderID) == "" {
		return ToolResult{}, nil, errors.New("drive: folderId is required")
	}
	return c.execute(ctx, SlugGetChild, in)
}

// GetCommentParams holds input parameters for [Client.GetComment] (GOOGLEDRIVE_GET_COMMENT).
type GetCommentParams struct {
	// FileID: The ID of the file.
	FileID string `json:"fileId"`
	// CommentID: The ID of the comment.
	CommentID string `json:"commentId"`
	// IncludeDeleted: Whether to return deleted comments.
	IncludeDeleted *bool `json:"includeDeleted,omitzero"`
}

// GetComment executes GOOGLEDRIVE_GET_COMMENT (Get Comment).
func (c *Client) GetComment(ctx context.Context, in GetCommentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: fileId is required")
	}
	if strings.TrimSpace(in.CommentID) == "" {
		return ToolResult{}, nil, errors.New("drive: commentId is required")
	}
	return c.execute(ctx, SlugGetComment, in)
}

// GetDocumentParams holds input parameters for [Client.GetDocument] (GOOGLEDRIVE_GET_DOCUMENT).
type GetDocumentParams struct {
	// DocumentID: The unique ID of a native Google Docs document.
	DocumentID string `json:"document_id"`
	// IncludeTabsContent: When true, return content for every tab under tabs.
	IncludeTabsContent *bool `json:"include_tabs_content,omitzero"`
	// SuggestionsViewMode: How suggested changes are represented in the returned document.
	SuggestionsViewMode string `json:"suggestions_view_mode,omitzero"`
}

// GetDocument executes GOOGLEDRIVE_GET_DOCUMENT (Get Document).
func (c *Client) GetDocument(ctx context.Context, in GetDocumentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DocumentID) == "" {
		return ToolResult{}, nil, errors.New("drive: document_id is required")
	}
	return c.execute(ctx, SlugGetDocument, in)
}

// GetDriveParams holds input parameters for [Client.GetDrive] (GOOGLEDRIVE_GET_DRIVE).
type GetDriveParams struct {
	// DriveID: The ID of the shared drive.
	DriveID string `json:"drive_id"`
	// UseDomainAdminAccess: Issue the request as a domain administrator; if set to true, then the requester will be granted access if they are an administrator of...
	UseDomainAdminAccess *bool `json:"use_domain_admin_access,omitzero"`
}

// GetDrive executes GOOGLEDRIVE_GET_DRIVE (Get Shared Drive).
func (c *Client) GetDrive(ctx context.Context, in GetDriveParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DriveID) == "" {
		return ToolResult{}, nil, errors.New("drive: drive_id is required")
	}
	return c.execute(ctx, SlugGetDrive, in)
}

// GetFileMetadataParams holds input parameters for [Client.GetFileMetadata] (GOOGLEDRIVE_GET_FILE_METADATA).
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

// GetFileMetadata executes GOOGLEDRIVE_GET_FILE_METADATA (Get File Metadata).
func (c *Client) GetFileMetadata(ctx context.Context, in GetFileMetadataParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: fileId is required")
	}
	return c.execute(ctx, SlugGetFileMetadata, in)
}

// GetFilePropertyParams holds input parameters for [Client.GetFileProperty] (GOOGLEDRIVE_GET_FILE_PROPERTY).
type GetFilePropertyParams struct {
	// FileID: The ID of the file.
	FileID string `json:"fileId"`
	// Visibility: The visibility of the property.
	Visibility string `json:"visibility,omitzero"`
	// PropertyKey: The key of the property.
	PropertyKey string `json:"propertyKey"`
}

// GetFileProperty executes GOOGLEDRIVE_GET_FILE_PROPERTY (Get Property (v2)).
func (c *Client) GetFileProperty(ctx context.Context, in GetFilePropertyParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: fileId is required")
	}
	if strings.TrimSpace(in.PropertyKey) == "" {
		return ToolResult{}, nil, errors.New("drive: propertyKey is required")
	}
	return c.execute(ctx, SlugGetFileProperty, in)
}

// GetFileV2Params holds input parameters for [Client.GetFileV2] (GOOGLEDRIVE_GET_FILE_V2).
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

// GetFileV2 executes GOOGLEDRIVE_GET_FILE_V2 (Get File (v2 API) (Deprecated)).
//
// Deprecated: Marked deprecated in the Composio Google Drive toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) GetFileV2(ctx context.Context, in GetFileV2Params) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: fileId is required")
	}
	return c.execute(ctx, SlugGetFileV2, in)
}

// GetFormParams holds input parameters for [Client.GetForm] (GOOGLEDRIVE_GET_FORM).
type GetFormParams struct {
	// FormID: The unique Google Form ID.
	FormID string `json:"form_id"`
}

// GetForm executes GOOGLEDRIVE_GET_FORM (Get Google Form).
func (c *Client) GetForm(ctx context.Context, in GetFormParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FormID) == "" {
		return ToolResult{}, nil, errors.New("drive: form_id is required")
	}
	return c.execute(ctx, SlugGetForm, in)
}

// GetParentParams holds input parameters for [Client.GetParent] (GOOGLEDRIVE_GET_PARENT).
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

// GetParent executes GOOGLEDRIVE_GET_PARENT (Get Parent Reference (v2)).
func (c *Client) GetParent(ctx context.Context, in GetParentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: fileId is required")
	}
	if strings.TrimSpace(in.ParentID) == "" {
		return ToolResult{}, nil, errors.New("drive: parentId is required")
	}
	return c.execute(ctx, SlugGetParent, in)
}

// GetPermissionParams holds input parameters for [Client.GetPermission] (GOOGLEDRIVE_GET_PERMISSION).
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

// GetPermission executes GOOGLEDRIVE_GET_PERMISSION (Get Permission).
func (c *Client) GetPermission(ctx context.Context, in GetPermissionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: file_id is required")
	}
	if strings.TrimSpace(in.PermissionID) == "" {
		return ToolResult{}, nil, errors.New("drive: permission_id is required")
	}
	return c.execute(ctx, SlugGetPermission, in)
}

// GetPermissionIDForEmailParams holds input parameters for [Client.GetPermissionIDForEmail] (GOOGLEDRIVE_GET_PERMISSION_ID_FOR_EMAIL).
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

// GetPermissionIDForEmail executes GOOGLEDRIVE_GET_PERMISSION_ID_FOR_EMAIL (Get Permission ID for Email).
func (c *Client) GetPermissionIDForEmail(ctx context.Context, in GetPermissionIDForEmailParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Email) == "" {
		return ToolResult{}, nil, errors.New("drive: email is required")
	}
	return c.execute(ctx, SlugGetPermissionIDForEmail, in)
}

// GetPresentationParams holds input parameters for [Client.GetPresentation] (GOOGLEDRIVE_GET_PRESENTATION).
type GetPresentationParams struct {
	// Fields: A Google API partial-response selector.
	Fields string `json:"fields,omitzero"`
	// PresentationID: The Google Slides presentation ID from its URL, not its title.
	PresentationID string `json:"presentation_id"`
}

// GetPresentation executes GOOGLEDRIVE_GET_PRESENTATION (Get Google Slides Presentation).
func (c *Client) GetPresentation(ctx context.Context, in GetPresentationParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PresentationID) == "" {
		return ToolResult{}, nil, errors.New("drive: presentation_id is required")
	}
	return c.execute(ctx, SlugGetPresentation, in)
}

// GetPresentationPageThumbnailParams holds input parameters for [Client.GetPresentationPageThumbnail] (GOOGLEDRIVE_GET_PRESENTATION_PAGE_THUMBNAIL).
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

// GetPresentationPageThumbnail executes GOOGLEDRIVE_GET_PRESENTATION_PAGE_THUMBNAIL (Get Presentation Page Thumbnail).
func (c *Client) GetPresentationPageThumbnail(ctx context.Context, in GetPresentationPageThumbnailParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageObjectID) == "" {
		return ToolResult{}, nil, errors.New("drive: page_object_id is required")
	}
	if strings.TrimSpace(in.PresentationID) == "" {
		return ToolResult{}, nil, errors.New("drive: presentation_id is required")
	}
	return c.execute(ctx, SlugGetPresentationPageThumbnail, in)
}

// GetReplyParams holds input parameters for [Client.GetReply] (GOOGLEDRIVE_GET_REPLY).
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

// GetReply executes GOOGLEDRIVE_GET_REPLY (Get Reply).
func (c *Client) GetReply(ctx context.Context, in GetReplyParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: fileId is required")
	}
	if strings.TrimSpace(in.ReplyID) == "" {
		return ToolResult{}, nil, errors.New("drive: replyId is required")
	}
	if strings.TrimSpace(in.CommentID) == "" {
		return ToolResult{}, nil, errors.New("drive: commentId is required")
	}
	return c.execute(ctx, SlugGetReply, in)
}

// GetRevisionParams holds input parameters for [Client.GetRevision] (GOOGLEDRIVE_GET_REVISION).
type GetRevisionParams struct {
	// FileID: The ID of the file.
	FileID string `json:"file_id"`
	// RevisionID: The ID of the revision.
	RevisionID string `json:"revision_id"`
	// AcknowledgeAbuse: Whether the user is acknowledging the risk of downloading known malware or other abusive files.
	AcknowledgeAbuse *bool `json:"acknowledge_abuse,omitzero"`
}

// GetRevision executes GOOGLEDRIVE_GET_REVISION (Get Revision).
func (c *Client) GetRevision(ctx context.Context, in GetRevisionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: file_id is required")
	}
	if strings.TrimSpace(in.RevisionID) == "" {
		return ToolResult{}, nil, errors.New("drive: revision_id is required")
	}
	return c.execute(ctx, SlugGetRevision, in)
}

// GetSpreadsheetParams holds input parameters for [Client.GetSpreadsheet] (GOOGLEDRIVE_GET_SPREADSHEET).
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

// GetSpreadsheet executes GOOGLEDRIVE_GET_SPREADSHEET (Get Spreadsheet).
func (c *Client) GetSpreadsheet(ctx context.Context, in GetSpreadsheetParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("drive: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugGetSpreadsheet, in)
}

// GetSpreadsheetValuesParams holds input parameters for [Client.GetSpreadsheetValues] (GOOGLEDRIVE_GET_SPREADSHEET_VALUES).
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

// GetSpreadsheetValues executes GOOGLEDRIVE_GET_SPREADSHEET_VALUES (Get Spreadsheet Values).
func (c *Client) GetSpreadsheetValues(ctx context.Context, in GetSpreadsheetValuesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Range) == "" {
		return ToolResult{}, nil, errors.New("drive: range is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("drive: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugGetSpreadsheetValues, in)
}

// GetTeamDriveParams holds input parameters for [Client.GetTeamDrive] (GOOGLEDRIVE_GET_TEAM_DRIVE).
type GetTeamDriveParams struct {
	// TeamDriveID: The ID of the Team Drive.
	TeamDriveID string `json:"teamDriveId"`
	// UseDomainAdminAccess: Issue the request as a domain administrator; if set to true, then the requester will be granted access if they are an administrator of...
	UseDomainAdminAccess *bool `json:"useDomainAdminAccess,omitzero"`
}

// GetTeamDrive executes GOOGLEDRIVE_GET_TEAM_DRIVE (Get Team Drive (Deprecated)).
//
// Deprecated: Marked deprecated in the Composio Google Drive toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) GetTeamDrive(ctx context.Context, in GetTeamDriveParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TeamDriveID) == "" {
		return ToolResult{}, nil, errors.New("drive: teamDriveId is required")
	}
	return c.execute(ctx, SlugGetTeamDrive, in)
}

// HideDriveParams holds input parameters for [Client.HideDrive] (GOOGLEDRIVE_HIDE_DRIVE).
type HideDriveParams struct {
	// DriveID: The ID of the shared drive.
	DriveID string `json:"drive_id"`
}

// HideDrive executes GOOGLEDRIVE_HIDE_DRIVE (Hide Shared Drive).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) HideDrive(ctx context.Context, in HideDriveParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DriveID) == "" {
		return ToolResult{}, nil, errors.New("drive: drive_id is required")
	}
	return c.execute(ctx, SlugHideDrive, in)
}

// InsertChildParams holds input parameters for [Client.InsertChild] (GOOGLEDRIVE_INSERT_CHILD).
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

// InsertChild executes GOOGLEDRIVE_INSERT_CHILD (Insert Child Into Folder (v2)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) InsertChild(ctx context.Context, in InsertChildParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("drive: id is required")
	}
	if strings.TrimSpace(in.FolderID) == "" {
		return ToolResult{}, nil, errors.New("drive: folderId is required")
	}
	return c.execute(ctx, SlugInsertChild, in)
}

// ListAccessProposalsParams holds input parameters for [Client.ListAccessProposals] (GOOGLEDRIVE_LIST_ACCESS_PROPOSALS).
type ListAccessProposalsParams struct {
	// FileID: The ID of the file to list access proposals for.
	FileID string `json:"fileId"`
	// PageSize: The number of results per page.
	PageSize *int64 `json:"pageSize,omitzero"`
	// PageToken: The continuation token on the list of access requests.
	PageToken string `json:"pageToken,omitzero"`
}

// ListAccessProposals executes GOOGLEDRIVE_LIST_ACCESS_PROPOSALS (List Access Proposals).
func (c *Client) ListAccessProposals(ctx context.Context, in ListAccessProposalsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: fileId is required")
	}
	return c.execute(ctx, SlugListAccessProposals, in)
}

// ListApprovalsParams holds input parameters for [Client.ListApprovals] (GOOGLEDRIVE_LIST_APPROVALS).
type ListApprovalsParams struct {
	// FileID: The ID of the file to list approvals for.
	FileID string `json:"fileId"`
	// PageSize: The maximum number of approvals to return per page.
	PageSize *int64 `json:"pageSize,omitzero"`
	// PageToken: A pagination token returned as 'nextPageToken' from a previous list approvals response.
	PageToken string `json:"pageToken,omitzero"`
}

// ListApprovals executes GOOGLEDRIVE_LIST_APPROVALS (List Approvals).
func (c *Client) ListApprovals(ctx context.Context, in ListApprovalsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: fileId is required")
	}
	return c.execute(ctx, SlugListApprovals, in)
}

// ListChangesParams holds input parameters for [Client.ListChanges] (GOOGLEDRIVE_LIST_CHANGES).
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

// ListChanges executes GOOGLEDRIVE_LIST_CHANGES (List Changes).
func (c *Client) ListChanges(ctx context.Context, in ListChangesParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListChanges, in)
}

// ListChildrenV2Params holds input parameters for [Client.ListChildrenV2] (GOOGLEDRIVE_LIST_CHILDREN_V2).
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

// ListChildrenV2 executes GOOGLEDRIVE_LIST_CHILDREN_V2 (List Folder Children (v2)).
func (c *Client) ListChildrenV2(ctx context.Context, in ListChildrenV2Params) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FolderID) == "" {
		return ToolResult{}, nil, errors.New("drive: folderId is required")
	}
	return c.execute(ctx, SlugListChildrenV2, in)
}

// ListCommentsParams holds input parameters for [Client.ListComments] (GOOGLEDRIVE_LIST_COMMENTS).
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

// ListComments executes GOOGLEDRIVE_LIST_COMMENTS (List Comments).
func (c *Client) ListComments(ctx context.Context, in ListCommentsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: fileId is required")
	}
	return c.execute(ctx, SlugListComments, in)
}

// ListFileLabelsParams holds input parameters for [Client.ListFileLabels] (GOOGLEDRIVE_LIST_FILE_LABELS).
type ListFileLabelsParams struct {
	// FileID: The ID of the file.
	FileID string `json:"file_id"`
	// PageToken: Token to retrieve a specific page of results.
	PageToken string `json:"page_token,omitzero"`
	// MaxResults: The maximum number of labels to return per page.
	MaxResults *int64 `json:"max_results,omitzero"`
}

// ListFileLabels executes GOOGLEDRIVE_LIST_FILE_LABELS (List File Labels).
func (c *Client) ListFileLabels(ctx context.Context, in ListFileLabelsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: file_id is required")
	}
	return c.execute(ctx, SlugListFileLabels, in)
}

// ListFilePropertiesParams holds input parameters for [Client.ListFileProperties] (GOOGLEDRIVE_LIST_FILE_PROPERTIES).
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

// ListFileProperties executes GOOGLEDRIVE_LIST_FILE_PROPERTIES (List Properties (v2 API)).
func (c *Client) ListFileProperties(ctx context.Context, in ListFilePropertiesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: fileId is required")
	}
	return c.execute(ctx, SlugListFileProperties, in)
}

// ListFilesParams holds input parameters for [Client.ListFiles] (GOOGLEDRIVE_LIST_FILES).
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

// ListFiles executes GOOGLEDRIVE_LIST_FILES (List Files and Folders (Deprecated)).
//
// Deprecated: Marked deprecated in the Composio Google Drive toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) ListFiles(ctx context.Context, in ListFilesParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListFiles, in)
}

// ListFormResponsesParams holds input parameters for [Client.ListFormResponses] (GOOGLEDRIVE_LIST_FORM_RESPONSES).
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

// ListFormResponses executes GOOGLEDRIVE_LIST_FORM_RESPONSES (List Google Form Responses).
func (c *Client) ListFormResponses(ctx context.Context, in ListFormResponsesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FormID) == "" {
		return ToolResult{}, nil, errors.New("drive: form_id is required")
	}
	return c.execute(ctx, SlugListFormResponses, in)
}

// ListLabelDefinitionsParams holds input parameters for [Client.ListLabelDefinitions] (GOOGLEDRIVE_LIST_LABEL_DEFINITIONS).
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

// ListLabelDefinitions executes GOOGLEDRIVE_LIST_LABEL_DEFINITIONS (List Label Definitions).
func (c *Client) ListLabelDefinitions(ctx context.Context, in ListLabelDefinitionsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListLabelDefinitions, in)
}

// ListPermissionsParams holds input parameters for [Client.ListPermissions] (GOOGLEDRIVE_LIST_PERMISSIONS).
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

// ListPermissions executes GOOGLEDRIVE_LIST_PERMISSIONS (List Permissions).
func (c *Client) ListPermissions(ctx context.Context, in ListPermissionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: fileId is required")
	}
	return c.execute(ctx, SlugListPermissions, in)
}

// ListRepliesParams holds input parameters for [Client.ListReplies] (GOOGLEDRIVE_LIST_REPLIES).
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

// ListReplies executes GOOGLEDRIVE_LIST_REPLIES (List Replies to Comment).
func (c *Client) ListReplies(ctx context.Context, in ListRepliesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: file_id is required")
	}
	if strings.TrimSpace(in.CommentID) == "" {
		return ToolResult{}, nil, errors.New("drive: comment_id is required")
	}
	return c.execute(ctx, SlugListReplies, in)
}

// ListRevisionsParams holds input parameters for [Client.ListRevisions] (GOOGLEDRIVE_LIST_REVISIONS).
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

// ListRevisions executes GOOGLEDRIVE_LIST_REVISIONS (List File Revisions).
func (c *Client) ListRevisions(ctx context.Context, in ListRevisionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: fileId is required")
	}
	return c.execute(ctx, SlugListRevisions, in)
}

// ListSharedDrivesParams holds input parameters for [Client.ListSharedDrives] (GOOGLEDRIVE_LIST_SHARED_DRIVES).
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

// ListSharedDrives executes GOOGLEDRIVE_LIST_SHARED_DRIVES (List Shared Drives).
func (c *Client) ListSharedDrives(ctx context.Context, in ListSharedDrivesParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListSharedDrives, in)
}

// ListTeamDrivesParams holds input parameters for [Client.ListTeamDrives] (GOOGLEDRIVE_LIST_TEAM_DRIVES).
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

// ListTeamDrives executes GOOGLEDRIVE_LIST_TEAM_DRIVES (List Team Drives (Deprecated)).
//
// Deprecated: Marked deprecated in the Composio Google Drive toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) ListTeamDrives(ctx context.Context, in ListTeamDrivesParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListTeamDrives, in)
}

// ModifyFileLabelsParams holds input parameters for [Client.ModifyFileLabels] (GOOGLEDRIVE_MODIFY_FILE_LABELS).
type ModifyFileLabelsParams struct {
	// Kind: This is always drive#modifyLabelsRequest.
	Kind string `json:"kind,omitzero"`
	// FileID: The ID of the file.
	FileID string `json:"file_id"`
	// LabelModifications: The list of modifications to apply to the labels on the file.
	LabelModifications []json.RawMessage `json:"label_modifications"`
}

// ModifyFileLabels executes GOOGLEDRIVE_MODIFY_FILE_LABELS (Modify File Labels).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) ModifyFileLabels(ctx context.Context, in ModifyFileLabelsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: file_id is required")
	}
	if in.LabelModifications == nil {
		return ToolResult{}, nil, errors.New("drive: label_modifications is required")
	}
	return c.execute(ctx, SlugModifyFileLabels, in)
}

// MoveFileParams holds input parameters for [Client.MoveFile] (GOOGLEDRIVE_MOVE_FILE).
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

// MoveFile executes GOOGLEDRIVE_MOVE_FILE (Move File).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) MoveFile(ctx context.Context, in MoveFileParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: file_id is required")
	}
	return c.execute(ctx, SlugMoveFile, in)
}

// ParseFileParams holds input parameters for [Client.ParseFile] (GOOGLEDRIVE_PARSE_FILE).
type ParseFileParams struct {
	// FileID: The unique ID of the file stored in Google Drive that you want to export or download.
	FileID string `json:"file_id"`
	// MIMEType: Target MIME type for exporting Google Workspace files only.
	MIMEType string `json:"mime_type,omitzero"`
}

// ParseFile executes GOOGLEDRIVE_PARSE_FILE (Export or download a file).
//
// Deprecated: Marked deprecated in the Composio Google Drive toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) ParseFile(ctx context.Context, in ParseFileParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: file_id is required")
	}
	return c.execute(ctx, SlugParseFile, in)
}

// PatchPermissionParams holds input parameters for [Client.PatchPermission] (GOOGLEDRIVE_PATCH_PERMISSION).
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

// PatchPermission executes GOOGLEDRIVE_PATCH_PERMISSION (Patch Permission).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) PatchPermission(ctx context.Context, in PatchPermissionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: file_id is required")
	}
	if strings.TrimSpace(in.PermissionID) == "" {
		return ToolResult{}, nil, errors.New("drive: permission_id is required")
	}
	return c.execute(ctx, SlugPatchPermission, in)
}

// PatchPropertyParams holds input parameters for [Client.PatchProperty] (GOOGLEDRIVE_PATCH_PROPERTY).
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

// PatchProperty executes GOOGLEDRIVE_PATCH_PROPERTY (Patch Property (v2 API)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) PatchProperty(ctx context.Context, in PatchPropertyParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: fileId is required")
	}
	if strings.TrimSpace(in.PropertyKey) == "" {
		return ToolResult{}, nil, errors.New("drive: propertyKey is required")
	}
	return c.execute(ctx, SlugPatchProperty, in)
}

// ReadSpreadsheetValuesParams holds input parameters for [Client.ReadSpreadsheetValues] (GOOGLEDRIVE_READ_SPREADSHEET_VALUES).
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

// ReadSpreadsheetValues executes GOOGLEDRIVE_READ_SPREADSHEET_VALUES (Read Spreadsheet Values).
func (c *Client) ReadSpreadsheetValues(ctx context.Context, in ReadSpreadsheetValuesParams) (ToolResult, *composio.Response, error) {
	if in.Ranges == nil {
		return ToolResult{}, nil, errors.New("drive: ranges is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("drive: spreadsheet_id is required")
	}
	return c.execute(ctx, SlugReadSpreadsheetValues, in)
}

// ResumableUploadParams holds input parameters for [Client.ResumableUpload] (GOOGLEDRIVE_RESUMABLE_UPLOAD).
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

// ResumableUpload executes GOOGLEDRIVE_RESUMABLE_UPLOAD (Resumable Upload).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) ResumableUpload(ctx context.Context, in ResumableUploadParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.FileToUpload); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("drive: file_to_upload is required")
	}
	return c.execute(ctx, SlugResumableUpload, in)
}

// StopWatchChannelParams holds input parameters for [Client.StopWatchChannel] (GOOGLEDRIVE_STOP_WATCH_CHANNEL).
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

// StopWatchChannel executes GOOGLEDRIVE_STOP_WATCH_CHANNEL (Stop Watch Channel).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) StopWatchChannel(ctx context.Context, in StopWatchChannelParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("drive: id is required")
	}
	if strings.TrimSpace(in.ResourceID) == "" {
		return ToolResult{}, nil, errors.New("drive: resourceId is required")
	}
	return c.execute(ctx, SlugStopWatchChannel, in)
}

// TrashFileParams holds input parameters for [Client.TrashFile] (GOOGLEDRIVE_TRASH_FILE).
type TrashFileParams struct {
	// Fields: Comma-separated list of fields to include in the response.
	Fields string `json:"fields,omitzero"`
	// FileID: The ID of the file to trash.
	FileID string `json:"file_id"`
	// SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supportsAllDrives,omitzero"`
}

// TrashFile executes GOOGLEDRIVE_TRASH_FILE (Trash File).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) TrashFile(ctx context.Context, in TrashFileParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: file_id is required")
	}
	return c.execute(ctx, SlugTrashFile, in)
}

// UnhideDriveParams holds input parameters for [Client.UnhideDrive] (GOOGLEDRIVE_UNHIDE_DRIVE).
type UnhideDriveParams struct {
	// DriveID: The ID of the shared drive.
	DriveID string `json:"driveId"`
}

// UnhideDrive executes GOOGLEDRIVE_UNHIDE_DRIVE (Unhide Shared Drive).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UnhideDrive(ctx context.Context, in UnhideDriveParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DriveID) == "" {
		return ToolResult{}, nil, errors.New("drive: driveId is required")
	}
	return c.execute(ctx, SlugUnhideDrive, in)
}

// UntrashFileParams holds input parameters for [Client.UntrashFile] (GOOGLEDRIVE_UNTRASH_FILE).
type UntrashFileParams struct {
	// FileID: The ID of the file to untrash.
	FileID string `json:"file_id"`
	// SupportsAllDrives: Whether the requesting application supports both My Drives and shared drives.
	SupportsAllDrives *bool `json:"supportsAllDrives,omitzero"`
}

// UntrashFile executes GOOGLEDRIVE_UNTRASH_FILE (Untrash File).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UntrashFile(ctx context.Context, in UntrashFileParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: file_id is required")
	}
	return c.execute(ctx, SlugUntrashFile, in)
}

// UpdateCommentParams holds input parameters for [Client.UpdateComment] (GOOGLEDRIVE_UPDATE_COMMENT).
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

// UpdateComment executes GOOGLEDRIVE_UPDATE_COMMENT (Update Comment).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateComment(ctx context.Context, in UpdateCommentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: file_id is required")
	}
	if strings.TrimSpace(in.CommentID) == "" {
		return ToolResult{}, nil, errors.New("drive: comment_id is required")
	}
	return c.execute(ctx, SlugUpdateComment, in)
}

// UpdateDriveParams holds input parameters for [Client.UpdateDrive] (GOOGLEDRIVE_UPDATE_DRIVE).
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

// UpdateDrive executes GOOGLEDRIVE_UPDATE_DRIVE (Update Shared Drive).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateDrive(ctx context.Context, in UpdateDriveParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DriveID) == "" {
		return ToolResult{}, nil, errors.New("drive: driveId is required")
	}
	return c.execute(ctx, SlugUpdateDrive, in)
}

// UpdateFileMetadataPatchParams holds input parameters for [Client.UpdateFileMetadataPatch] (GOOGLEDRIVE_UPDATE_FILE_METADATA_PATCH).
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

// UpdateFileMetadataPatch executes GOOGLEDRIVE_UPDATE_FILE_METADATA_PATCH (Update File Metadata (PATCH v2)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateFileMetadataPatch(ctx context.Context, in UpdateFileMetadataPatchParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: fileId is required")
	}
	return c.execute(ctx, SlugUpdateFileMetadataPatch, in)
}

// UpdateFilePropertyParams holds input parameters for [Client.UpdateFileProperty] (GOOGLEDRIVE_UPDATE_FILE_PROPERTY).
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

// UpdateFileProperty executes GOOGLEDRIVE_UPDATE_FILE_PROPERTY (Update Property (v2 API)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateFileProperty(ctx context.Context, in UpdateFilePropertyParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: fileId is required")
	}
	if strings.TrimSpace(in.PropertyKey) == "" {
		return ToolResult{}, nil, errors.New("drive: propertyKey is required")
	}
	return c.execute(ctx, SlugUpdateFileProperty, in)
}

// UpdateFilePutParams holds input parameters for [Client.UpdateFilePut] (GOOGLEDRIVE_UPDATE_FILE_PUT).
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

// UpdateFilePut executes GOOGLEDRIVE_UPDATE_FILE_PUT (Update File (Metadata)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateFilePut(ctx context.Context, in UpdateFilePutParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: fileId is required")
	}
	return c.execute(ctx, SlugUpdateFilePut, in)
}

// UpdateFileRevisionMetadataParams holds input parameters for [Client.UpdateFileRevisionMetadata] (GOOGLEDRIVE_UPDATE_FILE_REVISION_METADATA).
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

// UpdateFileRevisionMetadata executes GOOGLEDRIVE_UPDATE_FILE_REVISION_METADATA (Update File Revision Metadata).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateFileRevisionMetadata(ctx context.Context, in UpdateFileRevisionMetadataParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: file_id is required")
	}
	if strings.TrimSpace(in.RevisionID) == "" {
		return ToolResult{}, nil, errors.New("drive: revision_id is required")
	}
	return c.execute(ctx, SlugUpdateFileRevisionMetadata, in)
}

// UpdatePermissionParams holds input parameters for [Client.UpdatePermission] (GOOGLEDRIVE_UPDATE_PERMISSION).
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

// UpdatePermission executes GOOGLEDRIVE_UPDATE_PERMISSION (Update Permission).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdatePermission(ctx context.Context, in UpdatePermissionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: fileId is required")
	}
	if raw := bytes.TrimSpace(in.Permission); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("drive: permission is required")
	}
	if strings.TrimSpace(in.PermissionID) == "" {
		return ToolResult{}, nil, errors.New("drive: permissionId is required")
	}
	return c.execute(ctx, SlugUpdatePermission, in)
}

// UpdateReplyParams holds input parameters for [Client.UpdateReply] (GOOGLEDRIVE_UPDATE_REPLY).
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

// UpdateReply executes GOOGLEDRIVE_UPDATE_REPLY (Update Reply).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateReply(ctx context.Context, in UpdateReplyParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Content) == "" {
		return ToolResult{}, nil, errors.New("drive: content is required")
	}
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: file_id is required")
	}
	if strings.TrimSpace(in.ReplyID) == "" {
		return ToolResult{}, nil, errors.New("drive: reply_id is required")
	}
	if strings.TrimSpace(in.CommentID) == "" {
		return ToolResult{}, nil, errors.New("drive: comment_id is required")
	}
	return c.execute(ctx, SlugUpdateReply, in)
}

// UpdateSpreadsheetValuesParams holds input parameters for [Client.UpdateSpreadsheetValues] (GOOGLEDRIVE_UPDATE_SPREADSHEET_VALUES).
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

// UpdateSpreadsheetValues executes GOOGLEDRIVE_UPDATE_SPREADSHEET_VALUES (Update Spreadsheet Values).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateSpreadsheetValues(ctx context.Context, in UpdateSpreadsheetValuesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Range) == "" {
		return ToolResult{}, nil, errors.New("drive: range is required")
	}
	if in.Values == nil {
		return ToolResult{}, nil, errors.New("drive: values is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("drive: spreadsheet_id is required")
	}
	if strings.TrimSpace(in.ValueInputOption) == "" {
		return ToolResult{}, nil, errors.New("drive: value_input_option is required")
	}
	return c.execute(ctx, SlugUpdateSpreadsheetValues, in)
}

// UpdateTeamDriveParams holds input parameters for [Client.UpdateTeamDrive] (GOOGLEDRIVE_UPDATE_TEAM_DRIVE).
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

// UpdateTeamDrive executes GOOGLEDRIVE_UPDATE_TEAM_DRIVE (Update Team Drive (Deprecated)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Google Drive toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) UpdateTeamDrive(ctx context.Context, in UpdateTeamDriveParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TeamDriveID) == "" {
		return ToolResult{}, nil, errors.New("drive: teamDriveId is required")
	}
	return c.execute(ctx, SlugUpdateTeamDrive, in)
}

// UploadFileParams holds input parameters for [Client.UploadFile] (GOOGLEDRIVE_UPLOAD_FILE).
type UploadFileParams struct {
	// FileToUpload: File to upload to Google Drive (max 5MB).
	FileToUpload json.RawMessage `json:"file_to_upload"`
	// FolderToUploadTo: Optional ID of the target Google Drive folder; can be obtained using 'Find Folder' or similar actions.
	FolderToUploadTo string `json:"folder_to_upload_to,omitzero"`
}

// UploadFile executes GOOGLEDRIVE_UPLOAD_FILE (Upload File).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UploadFile(ctx context.Context, in UploadFileParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.FileToUpload); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("drive: file_to_upload is required")
	}
	return c.execute(ctx, SlugUploadFile, in)
}

// UploadFromURLParams holds input parameters for [Client.UploadFromURL] (GOOGLEDRIVE_UPLOAD_FROM_URL).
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

// UploadFromURL executes GOOGLEDRIVE_UPLOAD_FROM_URL (Upload File from URL to Drive).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UploadFromURL(ctx context.Context, in UploadFromURLParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("drive: name is required")
	}
	if strings.TrimSpace(in.SourceURL) == "" {
		return ToolResult{}, nil, errors.New("drive: source_url is required")
	}
	return c.execute(ctx, SlugUploadFromURL, in)
}

// UploadUpdateFileParams holds input parameters for [Client.UploadUpdateFile] (GOOGLEDRIVE_UPLOAD_UPDATE_FILE).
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

// UploadUpdateFile executes GOOGLEDRIVE_UPLOAD_UPDATE_FILE (Upload/Update File Content).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UploadUpdateFile(ctx context.Context, in UploadUpdateFileParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: fileId is required")
	}
	if raw := bytes.TrimSpace(in.FileToUpload); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("drive: file_to_upload is required")
	}
	return c.execute(ctx, SlugUploadUpdateFile, in)
}

// WatchChangesParams holds input parameters for [Client.WatchChanges] (GOOGLEDRIVE_WATCH_CHANGES).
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

// WatchChanges executes GOOGLEDRIVE_WATCH_CHANGES (Watch Drive Changes).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) WatchChanges(ctx context.Context, in WatchChangesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("drive: id is required")
	}
	if strings.TrimSpace(in.Type) == "" {
		return ToolResult{}, nil, errors.New("drive: type is required")
	}
	if strings.TrimSpace(in.Address) == "" {
		return ToolResult{}, nil, errors.New("drive: address is required")
	}
	return c.execute(ctx, SlugWatchChanges, in)
}

// WatchFileParams holds input parameters for [Client.WatchFile] (GOOGLEDRIVE_WATCH_FILE).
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

// WatchFile executes GOOGLEDRIVE_WATCH_FILE (Watch File for Changes).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) WatchFile(ctx context.Context, in WatchFileParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("drive: id is required")
	}
	if strings.TrimSpace(in.Type) == "" {
		return ToolResult{}, nil, errors.New("drive: type is required")
	}
	if strings.TrimSpace(in.FileID) == "" {
		return ToolResult{}, nil, errors.New("drive: fileId is required")
	}
	if strings.TrimSpace(in.Address) == "" {
		return ToolResult{}, nil, errors.New("drive: address is required")
	}
	return c.execute(ctx, SlugWatchFile, in)
}

// WriteSpreadsheetValuesParams holds input parameters for [Client.WriteSpreadsheetValues] (GOOGLEDRIVE_WRITE_SPREADSHEET_VALUES).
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

// WriteSpreadsheetValues executes GOOGLEDRIVE_WRITE_SPREADSHEET_VALUES (Write Spreadsheet Values).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) WriteSpreadsheetValues(ctx context.Context, in WriteSpreadsheetValuesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Range) == "" {
		return ToolResult{}, nil, errors.New("drive: range is required")
	}
	if in.Values == nil {
		return ToolResult{}, nil, errors.New("drive: values is required")
	}
	if strings.TrimSpace(in.SpreadsheetID) == "" {
		return ToolResult{}, nil, errors.New("drive: spreadsheet_id is required")
	}
	if strings.TrimSpace(in.ValueInputOption) == "" {
		return ToolResult{}, nil, errors.New("drive: value_input_option is required")
	}
	return c.execute(ctx, SlugWriteSpreadsheetValues, in)
}
