# Lista de ferramentas do toolkit Google Drive (105 ações)

Referência das 105 ferramentas do toolkit Google Drive na Composio cobertas pelo pacote `drive`.

- **Fonte oficial**: <https://docs.composio.dev/toolkits/googledrive>
- **Versão fixada padrão (`DefaultVersion`)**: `20261228_00`
- **Data da conferência**: 01/01/2027

| Método Go | Slug Composio | Categoria | Observação |
| --- | --- | --- | --- |
| `AddFileSharingPreference` | `GOOGLEDRIVE_ADD_FILE_SHARING_PREFERENCE` | Permissoes | `Deprecated`; Escrita, sem retry |
| `AddParent` | `GOOGLEDRIVE_ADD_PARENT` | Pastas | Escrita, sem retry |
| `AddProperty` | `GOOGLEDRIVE_ADD_PROPERTY` | Metadados e revisoes | Escrita, sem retry |
| `BatchGetSpreadsheetValues` | `GOOGLEDRIVE_BATCH_GET_SPREADSHEET_VALUES` | Google Workspace | Leitura |
| `BatchUpdateSpreadsheetValues` | `GOOGLEDRIVE_BATCH_UPDATE_SPREADSHEET_VALUES` | Google Workspace | Escrita, sem retry |
| `ClearSpreadsheetValues` | `GOOGLEDRIVE_CLEAR_SPREADSHEET_VALUES` | Google Workspace | Exclusão definitiva, sem retry |
| `CopyFile` | `GOOGLEDRIVE_COPY_FILE` | Arquivos | `Deprecated`; Escrita, sem retry |
| `CopyFileAdvanced` | `GOOGLEDRIVE_COPY_FILE_ADVANCED` | Arquivos | Escrita, sem retry |
| `CreateComment` | `GOOGLEDRIVE_CREATE_COMMENT` | Comentarios | Escrita, sem retry |
| `CreateDrive` | `GOOGLEDRIVE_CREATE_DRIVE` | Drives compartilhados | Escrita, sem retry |
| `CreateFile` | `GOOGLEDRIVE_CREATE_FILE` | Arquivos | Escrita, sem retry |
| `CreateFileFromText` | `GOOGLEDRIVE_CREATE_FILE_FROM_TEXT` | Arquivos | Escrita, sem retry |
| `CreateFolder` | `GOOGLEDRIVE_CREATE_FOLDER` | Pastas | Escrita, sem retry |
| `CreatePermission` | `GOOGLEDRIVE_CREATE_PERMISSION` | Permissoes | Escrita, sem retry |
| `CreatePermissionsBatch` | `GOOGLEDRIVE_CREATE_PERMISSIONS_BATCH` | Permissoes | Escrita, sem retry |
| `CreateReply` | `GOOGLEDRIVE_CREATE_REPLY` | Comentarios | Escrita, sem retry |
| `CreateShortcut` | `GOOGLEDRIVE_CREATE_SHORTCUT_TO_FILE` | Arquivos | Escrita, sem retry |
| `CreateTeamDrive` | `GOOGLEDRIVE_CREATE_TEAM_DRIVE` | Drives compartilhados | `Deprecated`; Escrita, sem retry |
| `DeleteChild` | `GOOGLEDRIVE_DELETE_CHILD` | Pastas | Exclusão, sem retry |
| `DeleteComment` | `GOOGLEDRIVE_DELETE_COMMENT` | Comentarios | Exclusão definitiva, sem retry |
| `DeleteDrive` | `GOOGLEDRIVE_DELETE_DRIVE` | Drives compartilhados | Exclusão definitiva, sem retry |
| `DeleteFile` | `GOOGLEDRIVE_DELETE_FILE` | Arquivos | `Deprecated`; Exclusão definitiva, sem retry |
| `DeleteFileOrFolder` | `GOOGLEDRIVE_GOOGLE_DRIVE_DELETE_FOLDER_OR_FILE_ACTION` | Pastas | Exclusão definitiva, sem retry |
| `DeleteParent` | `GOOGLEDRIVE_DELETE_PARENT` | Pastas | Exclusão, sem retry |
| `DeletePermission` | `GOOGLEDRIVE_DELETE_PERMISSION` | Permissoes | Exclusão, sem retry |
| `DeleteProperty` | `GOOGLEDRIVE_DELETE_PROPERTY` | Metadados e revisoes | Exclusão, sem retry |
| `DeleteReply` | `GOOGLEDRIVE_DELETE_REPLY` | Comentarios | Exclusão definitiva, sem retry |
| `DeleteRevision` | `GOOGLEDRIVE_DELETE_REVISION` | Metadados e revisoes | Exclusão definitiva, sem retry |
| `DeleteTeamDrive` | `GOOGLEDRIVE_DELETE_TEAM_DRIVE` | Drives compartilhados | `Deprecated`; Exclusão definitiva, sem retry |
| `DownloadFile` | `GOOGLEDRIVE_DOWNLOAD_FILE` | Arquivos | Leitura |
| `DownloadFileOperation` | `GOOGLEDRIVE_DOWNLOAD_FILE_OPERATION` | Arquivos | Leitura |
| `DownloadFileRevision` | `GOOGLEDRIVE_DOWNLOAD_FILE_REVISION` | Metadados e revisoes | Leitura |
| `DownloadFileV2` | `GOOGLEDRIVE_DOWNLOAD_FILE2` | Arquivos | `Deprecated`; Leitura |
| `EditFile` | `GOOGLEDRIVE_EDIT_FILE` | Arquivos | Escrita, sem retry |
| `EmptyTrash` | `GOOGLEDRIVE_EMPTY_TRASH` | Arquivos | Exclusão definitiva, sem retry |
| `ExportWorkspaceFile` | `GOOGLEDRIVE_EXPORT_GOOGLE_WORKSPACE_FILE` | Arquivos | Leitura |
| `FindFile` | `GOOGLEDRIVE_FIND_FILE` | Arquivos | Leitura |
| `FindFolder` | `GOOGLEDRIVE_FIND_FOLDER` | Pastas | Leitura |
| `GenerateIDs` | `GOOGLEDRIVE_GENERATE_IDS` | Arquivos | Leitura |
| `GetAbout` | `GOOGLEDRIVE_GET_ABOUT` | Arquivos | Leitura |
| `GetApp` | `GOOGLEDRIVE_GET_APP` | Arquivos | Leitura |
| `GetChange` | `GOOGLEDRIVE_GET_CHANGE` | Alteracoes e notificacoes | `Deprecated`; Leitura |
| `GetChangesStartPageToken` | `GOOGLEDRIVE_GET_CHANGES_START_PAGE_TOKEN` | Alteracoes e notificacoes | Leitura |
| `GetChild` | `GOOGLEDRIVE_GET_CHILD` | Pastas | Leitura |
| `GetComment` | `GOOGLEDRIVE_GET_COMMENT` | Comentarios | Leitura |
| `GetDocument` | `GOOGLEDRIVE_GET_DOCUMENT` | Google Workspace | Leitura |
| `GetDrive` | `GOOGLEDRIVE_GET_DRIVE` | Drives compartilhados | Leitura |
| `GetFileMetadata` | `GOOGLEDRIVE_GET_FILE_METADATA` | Arquivos | Leitura |
| `GetFileProperty` | `GOOGLEDRIVE_GET_FILE_PROPERTY` | Metadados e revisoes | Leitura |
| `GetFileV2` | `GOOGLEDRIVE_GET_FILE_V2` | Arquivos | `Deprecated`; Leitura |
| `GetForm` | `GOOGLEDRIVE_GET_FORM` | Google Workspace | Leitura |
| `GetParent` | `GOOGLEDRIVE_GET_PARENT` | Pastas | Leitura |
| `GetPermission` | `GOOGLEDRIVE_GET_PERMISSION` | Permissoes | Leitura |
| `GetPermissionIDForEmail` | `GOOGLEDRIVE_GET_PERMISSION_ID_FOR_EMAIL` | Permissoes | Leitura |
| `GetPresentation` | `GOOGLEDRIVE_GET_PRESENTATION` | Google Workspace | Leitura |
| `GetPresentationPageThumbnail` | `GOOGLEDRIVE_GET_PRESENTATION_PAGE_THUMBNAIL` | Google Workspace | Leitura |
| `GetReply` | `GOOGLEDRIVE_GET_REPLY` | Comentarios | Leitura |
| `GetRevision` | `GOOGLEDRIVE_GET_REVISION` | Metadados e revisoes | Leitura |
| `GetSpreadsheet` | `GOOGLEDRIVE_GET_SPREADSHEET` | Google Workspace | Leitura |
| `GetSpreadsheetValues` | `GOOGLEDRIVE_GET_SPREADSHEET_VALUES` | Google Workspace | Leitura |
| `GetTeamDrive` | `GOOGLEDRIVE_GET_TEAM_DRIVE` | Drives compartilhados | `Deprecated`; Leitura |
| `HideDrive` | `GOOGLEDRIVE_HIDE_DRIVE` | Drives compartilhados | Escrita, sem retry |
| `InsertChild` | `GOOGLEDRIVE_INSERT_CHILD` | Pastas | Escrita, sem retry |
| `ListAccessProposals` | `GOOGLEDRIVE_LIST_ACCESS_PROPOSALS` | Permissoes | Leitura |
| `ListApprovals` | `GOOGLEDRIVE_LIST_APPROVALS` | Metadados e revisoes | Leitura |
| `ListChanges` | `GOOGLEDRIVE_LIST_CHANGES` | Alteracoes e notificacoes | Leitura |
| `ListChildrenV2` | `GOOGLEDRIVE_LIST_CHILDREN_V2` | Pastas | Leitura |
| `ListComments` | `GOOGLEDRIVE_LIST_COMMENTS` | Comentarios | Leitura |
| `ListFileLabels` | `GOOGLEDRIVE_LIST_FILE_LABELS` | Metadados e revisoes | Leitura |
| `ListFileProperties` | `GOOGLEDRIVE_LIST_FILE_PROPERTIES` | Arquivos | Leitura |
| `ListFiles` | `GOOGLEDRIVE_LIST_FILES` | Arquivos | `Deprecated`; Leitura |
| `ListFormResponses` | `GOOGLEDRIVE_LIST_FORM_RESPONSES` | Google Workspace | Leitura |
| `ListLabelDefinitions` | `GOOGLEDRIVE_LIST_LABEL_DEFINITIONS` | Metadados e revisoes | Leitura |
| `ListPermissions` | `GOOGLEDRIVE_LIST_PERMISSIONS` | Permissoes | Leitura |
| `ListReplies` | `GOOGLEDRIVE_LIST_REPLIES` | Arquivos | Leitura |
| `ListRevisions` | `GOOGLEDRIVE_LIST_REVISIONS` | Metadados e revisoes | Leitura |
| `ListSharedDrives` | `GOOGLEDRIVE_LIST_SHARED_DRIVES` | Drives compartilhados | Leitura |
| `ListTeamDrives` | `GOOGLEDRIVE_LIST_TEAM_DRIVES` | Drives compartilhados | `Deprecated`; Leitura |
| `ModifyFileLabels` | `GOOGLEDRIVE_MODIFY_FILE_LABELS` | Metadados e revisoes | Escrita, sem retry |
| `MoveFile` | `GOOGLEDRIVE_MOVE_FILE` | Arquivos | Escrita, sem retry |
| `ParseFile` | `GOOGLEDRIVE_PARSE_FILE` | Arquivos | `Deprecated`; Leitura |
| `PatchPermission` | `GOOGLEDRIVE_PATCH_PERMISSION` | Permissoes | Escrita, sem retry |
| `PatchProperty` | `GOOGLEDRIVE_PATCH_PROPERTY` | Metadados e revisoes | Escrita, sem retry |
| `ReadSpreadsheetValues` | `GOOGLEDRIVE_READ_SPREADSHEET_VALUES` | Google Workspace | Leitura |
| `ResumableUpload` | `GOOGLEDRIVE_RESUMABLE_UPLOAD` | Arquivos | Escrita, sem retry |
| `StopWatchChannel` | `GOOGLEDRIVE_STOP_WATCH_CHANNEL` | Alteracoes e notificacoes | Escrita, sem retry |
| `TrashFile` | `GOOGLEDRIVE_TRASH_FILE` | Arquivos | Escrita, sem retry |
| `UnhideDrive` | `GOOGLEDRIVE_UNHIDE_DRIVE` | Drives compartilhados | Escrita, sem retry |
| `UntrashFile` | `GOOGLEDRIVE_UNTRASH_FILE` | Arquivos | Escrita, sem retry |
| `UpdateComment` | `GOOGLEDRIVE_UPDATE_COMMENT` | Comentarios | Escrita, sem retry |
| `UpdateDrive` | `GOOGLEDRIVE_UPDATE_DRIVE` | Drives compartilhados | Escrita, sem retry |
| `UpdateFileMetadataPatch` | `GOOGLEDRIVE_UPDATE_FILE_METADATA_PATCH` | Arquivos | Escrita, sem retry |
| `UpdateFileProperty` | `GOOGLEDRIVE_UPDATE_FILE_PROPERTY` | Metadados e revisoes | Escrita, sem retry |
| `UpdateFilePut` | `GOOGLEDRIVE_UPDATE_FILE_PUT` | Arquivos | Escrita, sem retry |
| `UpdateFileRevisionMetadata` | `GOOGLEDRIVE_UPDATE_FILE_REVISION_METADATA` | Metadados e revisoes | Escrita, sem retry |
| `UpdatePermission` | `GOOGLEDRIVE_UPDATE_PERMISSION` | Permissoes | Escrita, sem retry |
| `UpdateReply` | `GOOGLEDRIVE_UPDATE_REPLY` | Comentarios | Escrita, sem retry |
| `UpdateSpreadsheetValues` | `GOOGLEDRIVE_UPDATE_SPREADSHEET_VALUES` | Google Workspace | Escrita, sem retry |
| `UpdateTeamDrive` | `GOOGLEDRIVE_UPDATE_TEAM_DRIVE` | Drives compartilhados | `Deprecated`; Escrita, sem retry |
| `UploadFile` | `GOOGLEDRIVE_UPLOAD_FILE` | Arquivos | Escrita, sem retry |
| `UploadFromURL` | `GOOGLEDRIVE_UPLOAD_FROM_URL` | Arquivos | Escrita, sem retry |
| `UploadUpdateFile` | `GOOGLEDRIVE_UPLOAD_UPDATE_FILE` | Arquivos | Escrita, sem retry |
| `WatchChanges` | `GOOGLEDRIVE_WATCH_CHANGES` | Alteracoes e notificacoes | Escrita, sem retry |
| `WatchFile` | `GOOGLEDRIVE_WATCH_FILE` | Alteracoes e notificacoes | Escrita, sem retry |
| `WriteSpreadsheetValues` | `GOOGLEDRIVE_WRITE_SPREADSHEET_VALUES` | Google Workspace | Escrita, sem retry |
