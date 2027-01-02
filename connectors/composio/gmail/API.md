# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/gmail`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 6 pacote(s), 79 tipo(s), 5 função(ões), 74 método(s), 66 constante(s), 6 variável(is)

## Pacote `gmail`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/gmail"
```

Package gmail provides a typed Go client for the Composio Gmail toolkit
actions built on top of [github.com/promovaweb/go-sdk/connectors/composio].

A Composio account, API key, and a connected Gmail account are required.

# Quick Start

Use [NewClientFromEnv] to create both the Composio base connection and the
Gmail client from environment variables, or pass an existing
[*composio.Client] to [NewClient] when sharing one Composio connection
across multiple toolkits.

# High-Level Helpers

In addition to the typed toolkit actions, [Client] exposes five
high-level helpers for common workflows without requiring raw JSON:
[Client.SendMessage], [Client.ReplyThread], [Client.SearchMessages],
[Client.ComposeDraft], and [Client.DownloadAttachment]. Each helper parses
responses tolerantly, always returns the original JSON payload, and returns
a clear error when essential fields are absent.

# Pinned Toolkit Version

By default, every call pins [DefaultVersion] ("20261216_01"). Use
[WithVersion] or COMPOSIO_GMAIL_VERSION to override the toolkit version.

# Errors and Safety

Upstream Gmail API failures returned through Composio are wrapped in
[*ProviderError] (matching [ErrProviderAPI] and [composio.ErrProviderError]),
while Composio platform failures remain [*composio.ToolExecutionError]
(matching [composio.ErrToolExecution]). Sending, modifying, and permanent
deletion actions are never retried automatically. Message contents, email
addresses, names, and tokens are never included in validation or helper
error messages.

### Constantes

- `DefaultVersion` = `"20261216_01"`: DefaultVersion is the pinned Composio Gmail toolkit version used by
- `MaxAttachmentsBytes` (`int64`) = `20 << 20`: MaxAttachmentsBytes is the maximum combined raw byte size (20 MiB) accepted
- `SlugBatchDeleteMessages` = `"GMAIL_BATCH_DELETE_MESSAGES"`: SlugBatchDeleteMessages is the Composio tool slug for Batch delete Gmail messages.
- `SlugBatchModifyMessages` = `"GMAIL_BATCH_MODIFY_MESSAGES"`: SlugBatchModifyMessages is the Composio tool slug for Batch modify Gmail messages.
- `SlugCreateDraft` = `"GMAIL_CREATE_EMAIL_DRAFT"`: SlugCreateDraft is the Composio tool slug for Create email draft.
- `SlugCreateFilter` = `"GMAIL_CREATE_FILTER"`: SlugCreateFilter is the Composio tool slug for Create Gmail filter.
- `SlugCreateLabel` = `"GMAIL_CREATE_LABEL"`: SlugCreateLabel is the Composio tool slug for Create label.
- `SlugDeleteDraft` = `"GMAIL_DELETE_DRAFT"`: SlugDeleteDraft is the Composio tool slug for Delete Draft.
- `SlugDeleteFilter` = `"GMAIL_DELETE_FILTER"`: SlugDeleteFilter is the Composio tool slug for Delete Gmail filter.
- `SlugDeleteLabel` = `"GMAIL_DELETE_LABEL"`: SlugDeleteLabel is the Composio tool slug for Delete label from account (permanent).
- `SlugDeleteMessage` = `"GMAIL_DELETE_MESSAGE"`: SlugDeleteMessage is the Composio tool slug for Delete message.
- `SlugDeleteThread` = `"GMAIL_DELETE_THREAD"`: SlugDeleteThread is the Composio tool slug for Delete thread.
- `SlugFetchEmails` = `"GMAIL_FETCH_EMAILS"`: SlugFetchEmails is the Composio tool slug for Fetch emails.
- `SlugForwardMessage` = `"GMAIL_FORWARD_MESSAGE"`: SlugForwardMessage is the Composio tool slug for Forward email message.
- `SlugGetAttachment` = `"GMAIL_GET_ATTACHMENT"`: SlugGetAttachment is the Composio tool slug for Get Gmail attachment.
- `SlugGetAutoForwarding` = `"GMAIL_GET_AUTO_FORWARDING"`: SlugGetAutoForwarding is the Composio tool slug for Get Auto-Forwarding Settings.
- `SlugGetContacts` = `"GMAIL_GET_CONTACTS"`: SlugGetContacts is the Composio tool slug for Get contacts.
- `SlugGetDraft` = `"GMAIL_GET_DRAFT"`: SlugGetDraft is the Composio tool slug for Get Draft.
- `SlugGetFilter` = `"GMAIL_GET_FILTER"`: SlugGetFilter is the Composio tool slug for Get Gmail filter.
- `SlugGetIMAPSettings` = `"GMAIL_SETTINGS_GET_IMAP"`: SlugGetIMAPSettings is the Composio tool slug for Get IMAP Settings.
- `SlugGetLabel` = `"GMAIL_GET_LABEL"`: SlugGetLabel is the Composio tool slug for Get label details.
- `SlugGetLanguageSettings` = `"GMAIL_GET_LANGUAGE_SETTINGS"`: SlugGetLanguageSettings is the Composio tool slug for Get Language Settings.
- `SlugGetMessage` = `"GMAIL_FETCH_MESSAGE_BY_MESSAGE_ID"`: SlugGetMessage is the Composio tool slug for Fetch message by message ID.
- `SlugGetPOPSettings` = `"GMAIL_SETTINGS_GET_POP"`: SlugGetPOPSettings is the Composio tool slug for Get POP settings.
- `SlugGetPeople` = `"GMAIL_GET_PEOPLE"`: SlugGetPeople is the Composio tool slug for Get People.
- `SlugGetProfile` = `"GMAIL_GET_PROFILE"`: SlugGetProfile is the Composio tool slug for Get Profile.
- `SlugGetSendAs` = `"GMAIL_SETTINGS_SEND_AS_GET"`: SlugGetSendAs is the Composio tool slug for Get send-as alias.
- `SlugGetThread` = `"GMAIL_FETCH_MESSAGE_BY_THREAD_ID"`: SlugGetThread is the Composio tool slug for Fetch Message by Thread ID.
- `SlugGetVacationSettings` = `"GMAIL_GET_VACATION_SETTINGS"`: SlugGetVacationSettings is the Composio tool slug for Get Vacation Settings.
- `SlugImportMessage` = `"GMAIL_IMPORT_MESSAGE"`: SlugImportMessage is the Composio tool slug for Import message.
- `SlugInsertMessage` = `"GMAIL_INSERT_MESSAGE"`: SlugInsertMessage is the Composio tool slug for Insert message into mailbox.
- `SlugListCSEIdentities` = `"GMAIL_LIST_CSE_IDENTITIES"`: SlugListCSEIdentities is the Composio tool slug for List CSE identities.
- `SlugListCSEKeypairs` = `"GMAIL_LIST_CSE_KEYPAIRS"`: SlugListCSEKeypairs is the Composio tool slug for List CSE key pairs.
- `SlugListDrafts` = `"GMAIL_LIST_DRAFTS"`: SlugListDrafts is the Composio tool slug for List Drafts.
- `SlugListFilters` = `"GMAIL_LIST_FILTERS"`: SlugListFilters is the Composio tool slug for List Gmail filters.
- `SlugListForwardingAddresses` = `"GMAIL_LIST_FORWARDING_ADDRESSES"`: SlugListForwardingAddresses is the Composio tool slug for List forwarding addresses.
- `SlugListHistory` = `"GMAIL_LIST_HISTORY"`: SlugListHistory is the Composio tool slug for List Gmail history.
- `SlugListLabels` = `"GMAIL_LIST_LABELS"`: SlugListLabels is the Composio tool slug for List Gmail labels.
- `SlugListMessages` = `"GMAIL_LIST_MESSAGES"`: SlugListMessages is the Composio tool slug for List Gmail messages (Deprecated).
- `SlugListSMIMEInfo` = `"GMAIL_LIST_SMIME_INFO"`: SlugListSMIMEInfo is the Composio tool slug for List S/MIME configs.
- `SlugListSendAs` = `"GMAIL_LIST_SEND_AS"`: SlugListSendAs is the Composio tool slug for List send-as aliases.
- `SlugListThreads` = `"GMAIL_LIST_THREADS"`: SlugListThreads is the Composio tool slug for List threads.
- `SlugModifyMessageLabels` = `"GMAIL_ADD_LABEL_TO_EMAIL"`: SlugModifyMessageLabels is the Composio tool slug for Modify email labels.
- `SlugModifyThreadLabels` = `"GMAIL_MODIFY_THREAD_LABELS"`: SlugModifyThreadLabels is the Composio tool slug for Modify thread labels.
- `SlugMoveThreadToTrash` = `"GMAIL_MOVE_THREAD_TO_TRASH"`: SlugMoveThreadToTrash is the Composio tool slug for Trash thread.
- `SlugMoveToTrash` = `"GMAIL_MOVE_TO_TRASH"`: SlugMoveToTrash is the Composio tool slug for Move to Trash.
- `SlugPatchLabel` = `"GMAIL_PATCH_LABEL"`: SlugPatchLabel is the Composio tool slug for Patch Label.
- `SlugPatchSendAs` = `"GMAIL_PATCH_SEND_AS"`: SlugPatchSendAs is the Composio tool slug for Patch send-as alias.
- `SlugRemoveLabel` = `"GMAIL_REMOVE_LABEL"`: SlugRemoveLabel is the Composio tool slug for Remove label (Deprecated).
- `SlugReplyToThread` = `"GMAIL_REPLY_TO_THREAD"`: SlugReplyToThread is the Composio tool slug for Reply to email thread.
- `SlugSearchPeople` = `"GMAIL_SEARCH_PEOPLE"`: SlugSearchPeople is the Composio tool slug for Search People.
- `SlugSendDraft` = `"GMAIL_SEND_DRAFT"`: SlugSendDraft is the Composio tool slug for Send Draft.
- `SlugSendEmail` = `"GMAIL_SEND_EMAIL"`: SlugSendEmail is the Composio tool slug for Send Email.
- `SlugStopWatch` = `"GMAIL_STOP_WATCH"`: SlugStopWatch is the Composio tool slug for Stop watch notifications.
- `SlugUntrashMessage` = `"GMAIL_UNTRASH_MESSAGE"`: SlugUntrashMessage is the Composio tool slug for Untrash Message.
- `SlugUntrashThread` = `"GMAIL_UNTRASH_THREAD"`: SlugUntrashThread is the Composio tool slug for Untrash thread.
- `SlugUpdateContact` = `"GMAIL_UPDATE_CONTACT"`: SlugUpdateContact is the Composio tool slug for Update Google Contact.
- `SlugUpdateDraft` = `"GMAIL_UPDATE_DRAFT"`: SlugUpdateDraft is the Composio tool slug for Update draft.
- `SlugUpdateIMAPSettings` = `"GMAIL_UPDATE_IMAP_SETTINGS"`: SlugUpdateIMAPSettings is the Composio tool slug for Update IMAP settings.
- `SlugUpdateLabel` = `"GMAIL_UPDATE_LABEL"`: SlugUpdateLabel is the Composio tool slug for Update Label.
- `SlugUpdateLanguageSettings` = `"GMAIL_UPDATE_LANGUAGE_SETTINGS"`: SlugUpdateLanguageSettings is the Composio tool slug for Update Language Settings.
- `SlugUpdatePOPSettings` = `"GMAIL_UPDATE_POP_SETTINGS"`: SlugUpdatePOPSettings is the Composio tool slug for Update POP settings.
- `SlugUpdateSendAs` = `"GMAIL_UPDATE_SEND_AS"`: SlugUpdateSendAs is the Composio tool slug for Update send-as alias.
- `SlugUpdateVacationSettings` = `"GMAIL_UPDATE_VACATION_SETTINGS"`: SlugUpdateVacationSettings is the Composio tool slug for Update Vacation Settings.
- `SlugWhoAmI` = `"GMAIL_WHO_AM_I"`: SlugWhoAmI is the Composio tool slug for Who Am I.
- `Version` = `"0.2.2"`: Version is the semantic version of the gmail-composio-sdk-go module.

### Variáveis e Erros

- `ErrAttachmentContentMissing`: ErrAttachmentContentMissing is returned by [Client.DownloadAttachment] when
- `ErrAttachmentsTooLarge`: ErrAttachmentsTooLarge is returned when the combined raw size of all
- `ErrDraftResultUncertain`: ErrDraftResultUncertain is returned by [Client.ComposeDraft] when the draft
- `ErrProviderAPI`: ErrProviderAPI matches any [*ProviderError] returned when a Gmail tool
- `ErrSendResultUncertain`: ErrSendResultUncertain is returned by [Client.SendMessage] or
- `ErrUnrecognizedResponse`: ErrUnrecognizedResponse is returned by high-level helpers when a tool

### Tipos

#### `type AttachmentInput` (struct)

```go
type AttachmentInput struct {
	// Name is the original filename (for example, "invoice.pdf"). It must not
	// contain line breaks or path separators.
	Name string
	// MIMEType is the media type containing a '/' separator (for example,
	// "application/pdf").
	MIMEType string
	// Body supplies the attachment bytes to upload.
	Body io.Reader
}
```

AttachmentInput describes a file uploaded via Composio's file storage
([composio.FilesService.RequestUpload] and [composio.FilesService.PutPresigned])
and attached to an email, reply, or draft.

**Campos:**

- `Name` (`string`): Name is the original filename (for example, "invoice.pdf"). It must not
- `MIMEType` (`string`): MIMEType is the media type containing a '/' separator (for example,
- `Body` (`io.Reader`): Body supplies the attachment bytes to upload.

#### `type BatchDeleteMessagesParams` (struct)

```go
type BatchDeleteMessagesParams struct {
	// UserID: User's email address or 'me' for the authenticated user.
	UserID string `json:"userId,omitzero"`
	// MessageIDs: List of Gmail message IDs to delete.
	MessageIDs []string `json:"messageIds"`
}
```

BatchDeleteMessagesParams holds input parameters for [Client.BatchDeleteMessages] (GMAIL_BATCH_DELETE_MESSAGES).

**Campos:**

- `UserID` (`string`) — tag ``json:"userId,omitzero"``: UserID: User's email address or 'me' for the authenticated user.
- `MessageIDs` (`[]string`) — tag ``json:"messageIds"``: MessageIDs: List of Gmail message IDs to delete.

#### `type BatchModifyMessagesParams` (struct)

```go
type BatchModifyMessagesParams struct {
	// UserID: User's email address or 'me' for the authenticated user.
	UserID string `json:"userId,omitzero"`
	// MessageIDs: List of message IDs to modify.
	MessageIDs []string `json:"messageIds"`
	// AddLabelIDs: List of label IDs to add to the messages.
	AddLabelIDs []string `json:"addLabelIds,omitzero"`
	// RemoveLabelIDs: List of label IDs to remove from the messages.
	RemoveLabelIDs []string `json:"removeLabelIds,omitzero"`
}
```

BatchModifyMessagesParams holds input parameters for [Client.BatchModifyMessages] (GMAIL_BATCH_MODIFY_MESSAGES).

**Campos:**

- `UserID` (`string`) — tag ``json:"userId,omitzero"``: UserID: User's email address or 'me' for the authenticated user.
- `MessageIDs` (`[]string`) — tag ``json:"messageIds"``: MessageIDs: List of message IDs to modify.
- `AddLabelIDs` (`[]string`) — tag ``json:"addLabelIds,omitzero"``: AddLabelIDs: List of label IDs to add to the messages.
- `RemoveLabelIDs` (`[]string`) — tag ``json:"removeLabelIds,omitzero"``: RemoveLabelIDs: List of label IDs to remove from the messages.

#### `type Client` (struct)

```go
type Client struct {
	// composio is the underlying Platform API v3.1 client.
	composio *composio.Client
	// version is the pinned Gmail toolkit version.
	version string
	// connectedAccountID is the optional default connected account ID.
	connectedAccountID string
	// userID is the optional default Composio user ID.
	userID string
}
```

Client executes typed Gmail toolkit actions through a parent
[*composio.Client]. It is safe for concurrent use.

**Construtores:**

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

- **Parâmetros:** `base *composio.Client`, `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClient constructs a typed Gmail [Client] backed by base.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClientFromEnv creates a Composio connection via
[composio.NewClientFromEnv] (reading COMPOSIO_API_KEY and related Composio
environment variables) and returns a configured Gmail [Client].

It also reads optional Gmail defaults from
COMPOSIO_GMAIL_CONNECTED_ACCOUNT_ID, COMPOSIO_GMAIL_USER_ID, and
COMPOSIO_GMAIL_VERSION. Explicit [Option] values passed in opts take
precedence over environment variables.

**Métodos:**

```go
func (c *Client) BatchDeleteMessages(ctx context.Context, in BatchDeleteMessagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in BatchDeleteMessagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

BatchDeleteMessages executes GMAIL_BATCH_DELETE_MESSAGES (Batch delete Gmail messages).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) BatchModifyMessages(ctx context.Context, in BatchModifyMessagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in BatchModifyMessagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

BatchModifyMessages executes GMAIL_BATCH_MODIFY_MESSAGES (Batch modify Gmail messages).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ComposeDraft(ctx context.Context, in ComposeDraftInput) (ComposeDraftResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ComposeDraftInput`
- **Retornos:** `ComposeDraftResult`, `*composio.Response`, `error`

ComposeDraft validates the input and all attachments before uploading any
file, creates a Gmail draft via [Client.CreateDraft], and tolerantly
extracts the draft, message, and thread IDs (preferring draft_id and draftId
over id). If the response omits the draft ID, ComposeDraft returns
[ErrDraftResultUncertain] alongside the raw response payload.

```go
func (c *Client) CreateDraft(ctx context.Context, in CreateDraftParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateDraftParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateDraft executes GMAIL_CREATE_EMAIL_DRAFT (Create email draft).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateFilter(ctx context.Context, in CreateFilterParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateFilterParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateFilter executes GMAIL_CREATE_FILTER (Create Gmail filter).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateLabel(ctx context.Context, in CreateLabelParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateLabelParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateLabel executes GMAIL_CREATE_LABEL (Create label).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) DeleteDraft(ctx context.Context, in DeleteDraftParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteDraftParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteDraft executes GMAIL_DELETE_DRAFT (Delete Draft).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteFilter(ctx context.Context, in DeleteFilterParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteFilterParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteFilter executes GMAIL_DELETE_FILTER (Delete Gmail filter).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteLabel(ctx context.Context, in DeleteLabelParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteLabelParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteLabel executes GMAIL_DELETE_LABEL (Delete label from account (permanent)).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteMessage(ctx context.Context, in DeleteMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteMessage executes GMAIL_DELETE_MESSAGE (Delete message).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteThread(ctx context.Context, in DeleteThreadParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteThreadParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteThread executes GMAIL_DELETE_THREAD (Delete thread).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DownloadAttachment(ctx context.Context, in DownloadAttachmentInput) (DownloadAttachmentResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DownloadAttachmentInput`
- **Retornos:** `DownloadAttachmentResult`, `*composio.Response`, `error`

DownloadAttachment fetches an email attachment via [Client.GetAttachment] and
tolerantly parses either inline base64/base64url bytes (including empty
zero-byte attachments when the data key is present with an empty string) or a
Composio file reference. The returned FileName is always sanitized to a plain
filename (never a directory path).

If the response is not a JSON object, it returns [ErrUnrecognizedResponse].
If neither inline data nor a file reference are present, it returns
[ErrAttachmentContentMissing].

```go
func (c *Client) FetchEmails(ctx context.Context, in FetchEmailsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FetchEmailsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

FetchEmails executes GMAIL_FETCH_EMAILS (Fetch emails).

```go
func (c *Client) ForwardMessage(ctx context.Context, in ForwardMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ForwardMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ForwardMessage executes GMAIL_FORWARD_MESSAGE (Forward email message).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) GetAttachment(ctx context.Context, in GetAttachmentParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAttachmentParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAttachment executes GMAIL_GET_ATTACHMENT (Get Gmail attachment).

```go
func (c *Client) GetAutoForwarding(ctx context.Context, in GetAutoForwardingParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAutoForwardingParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAutoForwarding executes GMAIL_GET_AUTO_FORWARDING (Get Auto-Forwarding Settings).

```go
func (c *Client) GetContacts(ctx context.Context, in GetContactsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetContactsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetContacts executes GMAIL_GET_CONTACTS (Get contacts).

```go
func (c *Client) GetDraft(ctx context.Context, in GetDraftParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetDraftParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetDraft executes GMAIL_GET_DRAFT (Get Draft).

```go
func (c *Client) GetFilter(ctx context.Context, in GetFilterParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetFilterParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetFilter executes GMAIL_GET_FILTER (Get Gmail filter).

```go
func (c *Client) GetIMAPSettings(ctx context.Context, in GetIMAPSettingsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetIMAPSettingsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetIMAPSettings executes GMAIL_SETTINGS_GET_IMAP (Get IMAP Settings).

```go
func (c *Client) GetLabel(ctx context.Context, in GetLabelParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetLabelParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetLabel executes GMAIL_GET_LABEL (Get label details).

```go
func (c *Client) GetLanguageSettings(ctx context.Context, in GetLanguageSettingsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetLanguageSettingsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetLanguageSettings executes GMAIL_GET_LANGUAGE_SETTINGS (Get Language Settings).

```go
func (c *Client) GetMessage(ctx context.Context, in GetMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetMessage executes GMAIL_FETCH_MESSAGE_BY_MESSAGE_ID (Fetch message by message ID).

```go
func (c *Client) GetPOPSettings(ctx context.Context, in GetPOPSettingsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPOPSettingsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPOPSettings executes GMAIL_SETTINGS_GET_POP (Get POP settings).

```go
func (c *Client) GetPeople(ctx context.Context, in GetPeopleParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPeopleParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPeople executes GMAIL_GET_PEOPLE (Get People).

```go
func (c *Client) GetProfile(ctx context.Context, in GetProfileParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetProfileParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetProfile executes GMAIL_GET_PROFILE (Get Profile).

```go
func (c *Client) GetSendAs(ctx context.Context, in GetSendAsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetSendAsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetSendAs executes GMAIL_SETTINGS_SEND_AS_GET (Get send-as alias).

```go
func (c *Client) GetThread(ctx context.Context, in GetThreadParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetThreadParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetThread executes GMAIL_FETCH_MESSAGE_BY_THREAD_ID (Fetch Message by Thread ID).

```go
func (c *Client) GetVacationSettings(ctx context.Context, in GetVacationSettingsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetVacationSettingsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetVacationSettings executes GMAIL_GET_VACATION_SETTINGS (Get Vacation Settings).

```go
func (c *Client) ImportMessage(ctx context.Context, in ImportMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ImportMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ImportMessage executes GMAIL_IMPORT_MESSAGE (Import message).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) InsertMessage(ctx context.Context, in InsertMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in InsertMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

InsertMessage executes GMAIL_INSERT_MESSAGE (Insert message into mailbox).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ListCSEIdentities(ctx context.Context, in ListCSEIdentitiesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListCSEIdentitiesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListCSEIdentities executes GMAIL_LIST_CSE_IDENTITIES (List CSE identities).

```go
func (c *Client) ListCSEKeypairs(ctx context.Context, in ListCSEKeypairsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListCSEKeypairsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListCSEKeypairs executes GMAIL_LIST_CSE_KEYPAIRS (List CSE key pairs).

```go
func (c *Client) ListDrafts(ctx context.Context, in ListDraftsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListDraftsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListDrafts executes GMAIL_LIST_DRAFTS (List Drafts).

```go
func (c *Client) ListFilters(ctx context.Context, in ListFiltersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListFiltersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListFilters executes GMAIL_LIST_FILTERS (List Gmail filters).

```go
func (c *Client) ListForwardingAddresses(ctx context.Context, in ListForwardingAddressesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListForwardingAddressesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListForwardingAddresses executes GMAIL_LIST_FORWARDING_ADDRESSES (List forwarding addresses).

```go
func (c *Client) ListHistory(ctx context.Context, in ListHistoryParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListHistoryParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListHistory executes GMAIL_LIST_HISTORY (List Gmail history).

```go
func (c *Client) ListLabels(ctx context.Context, in ListLabelsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListLabelsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListLabels executes GMAIL_LIST_LABELS (List Gmail labels).

```go
func (c *Client) ListMessages(ctx context.Context, in ListMessagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListMessagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListMessages executes GMAIL_LIST_MESSAGES (List Gmail messages (Deprecated)).

Deprecated: Marked deprecated in the Composio Gmail toolkit documentation. Prefer [Client.FetchEmails].

```go
func (c *Client) ListSMIMEInfo(ctx context.Context, in ListSMIMEInfoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListSMIMEInfoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListSMIMEInfo executes GMAIL_LIST_SMIME_INFO (List S/MIME configs).

```go
func (c *Client) ListSendAs(ctx context.Context, in ListSendAsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListSendAsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListSendAs executes GMAIL_LIST_SEND_AS (List send-as aliases).

```go
func (c *Client) ListThreads(ctx context.Context, in ListThreadsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListThreadsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListThreads executes GMAIL_LIST_THREADS (List threads).

```go
func (c *Client) ModifyMessageLabels(ctx context.Context, in ModifyMessageLabelsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ModifyMessageLabelsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ModifyMessageLabels executes GMAIL_ADD_LABEL_TO_EMAIL (Modify email labels).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ModifyThreadLabels(ctx context.Context, in ModifyThreadLabelsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ModifyThreadLabelsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ModifyThreadLabels executes GMAIL_MODIFY_THREAD_LABELS (Modify thread labels).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) MoveThreadToTrash(ctx context.Context, in MoveThreadToTrashParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in MoveThreadToTrashParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

MoveThreadToTrash executes GMAIL_MOVE_THREAD_TO_TRASH (Trash thread).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) MoveToTrash(ctx context.Context, in MoveToTrashParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in MoveToTrashParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

MoveToTrash executes GMAIL_MOVE_TO_TRASH (Move to Trash).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) PatchLabel(ctx context.Context, in PatchLabelParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PatchLabelParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

PatchLabel executes GMAIL_PATCH_LABEL (Patch Label).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) PatchSendAs(ctx context.Context, in PatchSendAsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PatchSendAsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

PatchSendAs executes GMAIL_PATCH_SEND_AS (Patch send-as alias).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) RemoveLabel(ctx context.Context, in RemoveLabelParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RemoveLabelParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RemoveLabel executes GMAIL_REMOVE_LABEL (Remove label (Deprecated)).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

Deprecated: Marked deprecated in the Composio Gmail toolkit documentation. Prefer [Client.DeleteLabel].

```go
func (c *Client) ReplyThread(ctx context.Context, in ReplyThreadInput) (ReplyThreadResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ReplyThreadInput`
- **Retornos:** `ReplyThreadResult`, `*composio.Response`, `error`

ReplyThread validates the thread, recipients, body, and all attachments
before uploading any file, replies to an existing Gmail conversation via
[Client.ReplyToThread], and parses the returned IDs tolerantly.

Sending a reply cannot be undone and is never retried automatically. If the
response omits the message ID, ReplyThread returns [ErrSendResultUncertain]
alongside the raw response payload.

```go
func (c *Client) ReplyToThread(ctx context.Context, in ReplyToThreadParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ReplyToThreadParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ReplyToThread executes GMAIL_REPLY_TO_THREAD (Reply to email thread).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) SearchMessages(ctx context.Context, in SearchMessagesInput) (SearchMessagesResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SearchMessagesInput`
- **Retornos:** `SearchMessagesResult`, `*composio.Response`, `error`

SearchMessages queries Gmail via [Client.FetchEmails] and tolerantly extracts
recognized message summaries and pagination metadata while preserving the
original JSON payload.

If the response shape is not recognized (no list key, resultSizeEstimate, or
nextPageToken) or any list item fails to decode as a JSON object,
SearchMessages returns [ErrUnrecognizedResponse] alongside Raw and LogID.

```go
func (c *Client) SearchPeople(ctx context.Context, in SearchPeopleParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SearchPeopleParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SearchPeople executes GMAIL_SEARCH_PEOPLE (Search People).

```go
func (c *Client) SendDraft(ctx context.Context, in SendDraftParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SendDraftParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SendDraft executes GMAIL_SEND_DRAFT (Send Draft).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) SendEmail(ctx context.Context, in SendEmailParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SendEmailParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SendEmail executes GMAIL_SEND_EMAIL (Send Email).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) SendMessage(ctx context.Context, in SendMessageInput) (SendMessageResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SendMessageInput`
- **Retornos:** `SendMessageResult`, `*composio.Response`, `error`

SendMessage validates recipients, headers, and all attachments before
uploading any file, sends an email via [Client.SendEmail], and parses the
returned message and thread IDs tolerantly.

Sending an email cannot be undone and is never retried automatically. If the
response omits the message ID, SendMessage returns [ErrSendResultUncertain]
alongside the raw response payload.

```go
func (c *Client) StopWatch(ctx context.Context, in StopWatchParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in StopWatchParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

StopWatch executes GMAIL_STOP_WATCH (Stop watch notifications).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UntrashMessage(ctx context.Context, in UntrashMessageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UntrashMessageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UntrashMessage executes GMAIL_UNTRASH_MESSAGE (Untrash Message).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UntrashThread(ctx context.Context, in UntrashThreadParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UntrashThreadParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UntrashThread executes GMAIL_UNTRASH_THREAD (Untrash thread).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateContact(ctx context.Context, in UpdateContactParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateContactParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateContact executes GMAIL_UPDATE_CONTACT (Update Google Contact).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateDraft(ctx context.Context, in UpdateDraftParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateDraftParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateDraft executes GMAIL_UPDATE_DRAFT (Update draft).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateIMAPSettings(ctx context.Context, in UpdateIMAPSettingsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateIMAPSettingsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateIMAPSettings executes GMAIL_UPDATE_IMAP_SETTINGS (Update IMAP settings).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateLabel(ctx context.Context, in UpdateLabelParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateLabelParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateLabel executes GMAIL_UPDATE_LABEL (Update Label).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateLanguageSettings(ctx context.Context, in UpdateLanguageSettingsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateLanguageSettingsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateLanguageSettings executes GMAIL_UPDATE_LANGUAGE_SETTINGS (Update Language Settings).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdatePOPSettings(ctx context.Context, in UpdatePOPSettingsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdatePOPSettingsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdatePOPSettings executes GMAIL_UPDATE_POP_SETTINGS (Update POP settings).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateSendAs(ctx context.Context, in UpdateSendAsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateSendAsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateSendAs executes GMAIL_UPDATE_SEND_AS (Update send-as alias).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateVacationSettings(ctx context.Context, in UpdateVacationSettingsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateVacationSettingsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateVacationSettings executes GMAIL_UPDATE_VACATION_SETTINGS (Update Vacation Settings).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) Version() string
```

- **Retornos:** `string`

Version returns the active pinned Gmail toolkit version.

```go
func (c *Client) WhoAmI(ctx context.Context, in WhoAmIParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in WhoAmIParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

WhoAmI executes GMAIL_WHO_AM_I (Who Am I).

#### `type ComposeDraftInput` (struct)

```go
type ComposeDraftInput struct {
	// To is the primary recipient email address.
	To string
	// ExtraRecipients holds additional primary recipient email addresses.
	// Requires To to be set.
	ExtraRecipients []string
	// CC holds carbon-copy recipient email addresses.
	CC []string
	// BCC holds blind carbon-copy recipient email addresses.
	BCC []string
	// Subject is the draft subject line (passed without trimming).
	Subject string
	// Body is the draft message body (passed without trimming).
	Body string
	// IsHTML stores Body as HTML when set.
	IsHTML *bool
	// ThreadID attaches the draft as a reply to an existing conversation.
	ThreadID string
	// IncludeSignature appends the account's Gmail signature when set.
	IncludeSignature *bool
	// Timezone is an optional IANA timezone name.
	Timezone string
	// Attachments lists optional files uploaded via Composio file storage and
	// attached to the draft (combined size must not exceed [MaxAttachmentsBytes]).
	Attachments []AttachmentInput
	// UserID is the optional Gmail mailbox identifier (defaults to "me").
	UserID string
}
```

ComposeDraftInput holds the parameters for [Client.ComposeDraft].

**Campos:**

- `To` (`string`): To is the primary recipient email address.
- `ExtraRecipients` (`[]string`): ExtraRecipients holds additional primary recipient email addresses.
- `CC` (`[]string`): CC holds carbon-copy recipient email addresses.
- `BCC` (`[]string`): BCC holds blind carbon-copy recipient email addresses.
- `Subject` (`string`): Subject is the draft subject line (passed without trimming).
- `Body` (`string`): Body is the draft message body (passed without trimming).
- `IsHTML` (`*bool`): IsHTML stores Body as HTML when set.
- `ThreadID` (`string`): ThreadID attaches the draft as a reply to an existing conversation.
- `IncludeSignature` (`*bool`): IncludeSignature appends the account's Gmail signature when set.
- `Timezone` (`string`): Timezone is an optional IANA timezone name.
- `Attachments` (`[]AttachmentInput`): Attachments lists optional files uploaded via Composio file storage and
- `UserID` (`string`): UserID is the optional Gmail mailbox identifier (defaults to "me").

#### `type ComposeDraftResult` (struct)

```go
type ComposeDraftResult struct {
	// DraftID is the Gmail identifier of the created draft.
	DraftID string
	// MessageID is the underlying draft message identifier when returned.
	MessageID string
	// ThreadID is the conversation identifier when returned.
	ThreadID string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw is the original JSON data payload returned by the tool.
	Raw json.RawMessage
}
```

ComposeDraftResult holds the parsed response of [Client.ComposeDraft].

**Campos:**

- `DraftID` (`string`): DraftID is the Gmail identifier of the created draft.
- `MessageID` (`string`): MessageID is the underlying draft message identifier when returned.
- `ThreadID` (`string`): ThreadID is the conversation identifier when returned.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw is the original JSON data payload returned by the tool.

#### `type CreateDraftParams` (struct)

```go
type CreateDraftParams struct {
	// CC: Carbon Copy (CC) recipients' email addresses.
	CC []string `json:"cc,omitzero"`
	// BCC: Blind Carbon Copy (BCC) recipients' email addresses.
	BCC []string `json:"bcc,omitzero"`
	// Body: Email body content (plain text or HTML); `is_html` must be True if HTML.
	Body string `json:"body,omitzero"`
	// IsHTML: Set to True if `body` is already formatted HTML.
	IsHTML *bool `json:"is_html,omitzero"`
	// Subject: Email subject line.
	Subject string `json:"subject,omitzero"`
	// UserID: User's email address or 'me' for the authenticated user.
	UserID string `json:"user_id,omitzero"`
	// Timezone: IANA timezone (e.g., 'America/Toronto') for the date in the quoted 'On <date>, <sender> wrote:' line.
	Timezone string `json:"timezone,omitzero"`
	// ThreadID: ID of an existing Gmail thread to reply to; omit for new thread.
	ThreadID string `json:"thread_id,omitzero"`
	// Attachment: File(s) to attach to the email.
	Attachment json.RawMessage `json:"attachment,omitzero"`
	// RecipientEmail: Primary recipient's email address.
	RecipientEmail string `json:"recipient_email,omitzero"`
	// ExtraRecipients: Additional 'To' recipients' email addresses (not Cc or Bcc).
	ExtraRecipients []string `json:"extra_recipients,omitzero"`
	// IncludeSignature: Append the sender's Gmail signature (the 'Send mail as' signature configured in Gmail settings) to the message body, ahead of any quoted...
	IncludeSignature *bool `json:"include_signature,omitzero"`
}
```

CreateDraftParams holds input parameters for [Client.CreateDraft] (GMAIL_CREATE_EMAIL_DRAFT).

**Campos:**

- `CC` (`[]string`) — tag ``json:"cc,omitzero"``: CC: Carbon Copy (CC) recipients' email addresses.
- `BCC` (`[]string`) — tag ``json:"bcc,omitzero"``: BCC: Blind Carbon Copy (BCC) recipients' email addresses.
- `Body` (`string`) — tag ``json:"body,omitzero"``: Body: Email body content (plain text or HTML); `is_html` must be True if HTML.
- `IsHTML` (`*bool`) — tag ``json:"is_html,omitzero"``: IsHTML: Set to True if `body` is already formatted HTML.
- `Subject` (`string`) — tag ``json:"subject,omitzero"``: Subject: Email subject line.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: User's email address or 'me' for the authenticated user.
- `Timezone` (`string`) — tag ``json:"timezone,omitzero"``: Timezone: IANA timezone (e.g., 'America/Toronto') for the date in the quoted 'On <date>, <sender> wrote:' line.
- `ThreadID` (`string`) — tag ``json:"thread_id,omitzero"``: ThreadID: ID of an existing Gmail thread to reply to; omit for new thread.
- `Attachment` (`json.RawMessage`) — tag ``json:"attachment,omitzero"``: Attachment: File(s) to attach to the email.
- `RecipientEmail` (`string`) — tag ``json:"recipient_email,omitzero"``: RecipientEmail: Primary recipient's email address.
- `ExtraRecipients` (`[]string`) — tag ``json:"extra_recipients,omitzero"``: ExtraRecipients: Additional 'To' recipients' email addresses (not Cc or Bcc).
- `IncludeSignature` (`*bool`) — tag ``json:"include_signature,omitzero"``: IncludeSignature: Append the sender's Gmail signature (the 'Send mail as' signature configured in Gmail settings) to the message body, ahead of any quoted...

#### `type CreateFilterParams` (struct)

```go
type CreateFilterParams struct {
	// Action: REQUIRED. Action that the filter will perform on messages matching the criteria. At least one action field must be specified.
	Action json.RawMessage `json:"action"`
	// UserID: The user's email address or the special value 'me' to indicate the authenticated user for whom the filter will be created.
	UserID string `json:"user_id,omitzero"`
	// Criteria: REQUIRED. Message matching criteria that determines which messages the filter will apply to. At least one criteria field must be specified.
	Criteria json.RawMessage `json:"criteria"`
}
```

CreateFilterParams holds input parameters for [Client.CreateFilter] (GMAIL_CREATE_FILTER).

**Campos:**

- `Action` (`json.RawMessage`) — tag ``json:"action"``: Action: REQUIRED. Action that the filter will perform on messages matching the criteria. At least one action field must be specified.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user's email address or the special value 'me' to indicate the authenticated user for whom the filter will be created.
- `Criteria` (`json.RawMessage`) — tag ``json:"criteria"``: Criteria: REQUIRED. Message matching criteria that determines which messages the filter will apply to. At least one criteria field must be specified.

#### `type CreateLabelParams` (struct)

```go
type CreateLabelParams struct {
	// UserID: The email address of the user in whose account the label will be created.
	UserID string `json:"user_id,omitzero"`
	// LabelName: REQUIRED. The name for the new label. Must be unique within the account, non-blank, maximum length 225 characters, cannot contain commas...
	LabelName string `json:"label_name"`
	// TextColor: Text color for the label.
	TextColor string `json:"text_color,omitzero"`
	// BackgroundColor: Background color for the label.
	BackgroundColor string `json:"background_color,omitzero"`
	// LabelListVisibility: Controls how the label is displayed in the label list in the Gmail sidebar.
	LabelListVisibility string `json:"label_list_visibility,omitzero"`
	// MessageListVisibility: Controls how messages with this label are displayed in the message list.
	MessageListVisibility string `json:"message_list_visibility,omitzero"`
}
```

CreateLabelParams holds input parameters for [Client.CreateLabel] (GMAIL_CREATE_LABEL).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The email address of the user in whose account the label will be created.
- `LabelName` (`string`) — tag ``json:"label_name"``: LabelName: REQUIRED. The name for the new label. Must be unique within the account, non-blank, maximum length 225 characters, cannot contain commas...
- `TextColor` (`string`) — tag ``json:"text_color,omitzero"``: TextColor: Text color for the label.
- `BackgroundColor` (`string`) — tag ``json:"background_color,omitzero"``: BackgroundColor: Background color for the label.
- `LabelListVisibility` (`string`) — tag ``json:"label_list_visibility,omitzero"``: LabelListVisibility: Controls how the label is displayed in the label list in the Gmail sidebar.
- `MessageListVisibility` (`string`) — tag ``json:"message_list_visibility,omitzero"``: MessageListVisibility: Controls how messages with this label are displayed in the message list.

#### `type DeleteDraftParams` (struct)

```go
type DeleteDraftParams struct {
	// UserID: User's email address or 'me' for the authenticated user; 'me' is recommended.
	UserID string `json:"user_id,omitzero"`
	// DraftID: Immutable ID of the draft to delete.
	DraftID string `json:"draft_id"`
}
```

DeleteDraftParams holds input parameters for [Client.DeleteDraft] (GMAIL_DELETE_DRAFT).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: User's email address or 'me' for the authenticated user; 'me' is recommended.
- `DraftID` (`string`) — tag ``json:"draft_id"``: DraftID: Immutable ID of the draft to delete.

#### `type DeleteFilterParams` (struct)

```go
type DeleteFilterParams struct {
	// UserID: User's email address or 'me' for the authenticated user.
	UserID string `json:"user_id,omitzero"`
	// FilterID: The ID of the filter to be deleted.
	FilterID string `json:"filter_id"`
}
```

DeleteFilterParams holds input parameters for [Client.DeleteFilter] (GMAIL_DELETE_FILTER).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: User's email address or 'me' for the authenticated user.
- `FilterID` (`string`) — tag ``json:"filter_id"``: FilterID: The ID of the filter to be deleted.

#### `type DeleteLabelParams` (struct)

```go
type DeleteLabelParams struct {
	// UserID: User's email address or 'me' for the authenticated user.
	UserID string `json:"user_id,omitzero"`
	// LabelID: ID of the user-created label to be permanently DELETED from the account.
	LabelID string `json:"label_id"`
}
```

DeleteLabelParams holds input parameters for [Client.DeleteLabel] (GMAIL_DELETE_LABEL).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: User's email address or 'me' for the authenticated user.
- `LabelID` (`string`) — tag ``json:"label_id"``: LabelID: ID of the user-created label to be permanently DELETED from the account.

#### `type DeleteMessageParams` (struct)

```go
type DeleteMessageParams struct {
	// UserID: User's email address.
	UserID string `json:"user_id,omitzero"`
	// MessageID: Identifier of the email message to delete.
	MessageID string `json:"message_id"`
}
```

DeleteMessageParams holds input parameters for [Client.DeleteMessage] (GMAIL_DELETE_MESSAGE).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: User's email address.
- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID: Identifier of the email message to delete.

#### `type DeleteThreadParams` (struct)

```go
type DeleteThreadParams struct {
	// ID: ID of the Thread to delete.
	ID string `json:"id"`
	// UserID: User's email address.
	UserID string `json:"user_id,omitzero"`
}
```

DeleteThreadParams holds input parameters for [Client.DeleteThread] (GMAIL_DELETE_THREAD).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: ID of the Thread to delete.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: User's email address.

#### `type DownloadAttachmentInput` (struct)

```go
type DownloadAttachmentInput struct {
	// MessageID is the Gmail message identifier containing the attachment (required).
	MessageID string
	// AttachmentID is the Gmail attachment identifier to download (required).
	AttachmentID string
	// FileName is the expected filename of the attachment (required). It must
	// not contain line breaks or path separators.
	FileName string
	// UserID is the optional Gmail mailbox identifier (defaults to "me").
	UserID string
}
```

DownloadAttachmentInput holds the parameters for [Client.DownloadAttachment].

**Campos:**

- `MessageID` (`string`): MessageID is the Gmail message identifier containing the attachment (required).
- `AttachmentID` (`string`): AttachmentID is the Gmail attachment identifier to download (required).
- `FileName` (`string`): FileName is the expected filename of the attachment (required). It must
- `UserID` (`string`): UserID is the optional Gmail mailbox identifier (defaults to "me").

#### `type DownloadAttachmentResult` (struct)

```go
type DownloadAttachmentResult struct {
	// FileName is the sanitized attachment filename (never a directory path).
	FileName string
	// MIMEType is the attachment MIME type when returned.
	MIMEType string
	// Data holds the decoded attachment bytes when returned inline.
	Data []byte
	// FilePath holds the local path or download URL when Composio returns a
	// file reference instead of inline bytes. Signed URLs are redacted by
	// [DownloadAttachmentResult.String].
	FilePath string
	// Size is the attachment byte length when available.
	Size int64
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw is the original JSON data payload returned by the tool.
	Raw json.RawMessage
}
```

DownloadAttachmentResult holds the parsed response of
[Client.DownloadAttachment].

**Campos:**

- `FileName` (`string`): FileName is the sanitized attachment filename (never a directory path).
- `MIMEType` (`string`): MIMEType is the attachment MIME type when returned.
- `Data` (`[]byte`): Data holds the decoded attachment bytes when returned inline.
- `FilePath` (`string`): FilePath holds the local path or download URL when Composio returns a
- `Size` (`int64`): Size is the attachment byte length when available.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw is the original JSON data payload returned by the tool.

**Métodos:**

```go
func (r DownloadAttachmentResult) String() string
```

- **Retornos:** `string`

String returns a safe, log-friendly summary of r without exposing signed
download URLs or raw attachment bytes.

#### `type FetchEmailsParams` (struct)

```go
type FetchEmailsParams struct {
	// Query: Gmail advanced search query (e.g., 'from:user subject:meeting').
	Query string `json:"query,omitzero"`
	// UserID: User's email address or 'me' for the authenticated user.
	UserID string `json:"user_id,omitzero"`
	// Verbose: If false, uses optimized concurrent metadata fetching for faster performance (~75% improvement).
	Verbose *bool `json:"verbose,omitzero"`
	// IDsOnly: If true, only returns message IDs from the list API without fetching individual message details.
	IDsOnly *bool `json:"ids_only,omitzero"`
	// LabelIDs: Filter by label IDs; only messages with all specified labels are returned (AND logic).
	LabelIDs []string `json:"label_ids,omitzero"`
	// PageToken: Token for retrieving a specific page, obtained from a previous response's `nextPageToken`.
	PageToken string `json:"page_token,omitzero"`
	// MaxResults: Maximum number of messages to retrieve per page.
	MaxResults *int64 `json:"max_results,omitzero"`
	// IncludePayload: Set to true to include full message payload (headers, body, attachments); false for metadata only.
	IncludePayload *bool `json:"include_payload,omitzero"`
	// IncludeSpamTrash: Set to true to include messages from 'SPAM' and 'TRASH'.
	IncludeSpamTrash *bool `json:"include_spam_trash,omitzero"`
}
```

FetchEmailsParams holds input parameters for [Client.FetchEmails] (GMAIL_FETCH_EMAILS).

**Campos:**

- `Query` (`string`) — tag ``json:"query,omitzero"``: Query: Gmail advanced search query (e.g., 'from:user subject:meeting').
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: User's email address or 'me' for the authenticated user.
- `Verbose` (`*bool`) — tag ``json:"verbose,omitzero"``: Verbose: If false, uses optimized concurrent metadata fetching for faster performance (~75% improvement).
- `IDsOnly` (`*bool`) — tag ``json:"ids_only,omitzero"``: IDsOnly: If true, only returns message IDs from the list API without fetching individual message details.
- `LabelIDs` (`[]string`) — tag ``json:"label_ids,omitzero"``: LabelIDs: Filter by label IDs; only messages with all specified labels are returned (AND logic).
- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: Token for retrieving a specific page, obtained from a previous response's `nextPageToken`.
- `MaxResults` (`*int64`) — tag ``json:"max_results,omitzero"``: MaxResults: Maximum number of messages to retrieve per page.
- `IncludePayload` (`*bool`) — tag ``json:"include_payload,omitzero"``: IncludePayload: Set to true to include full message payload (headers, body, attachments); false for metadata only.
- `IncludeSpamTrash` (`*bool`) — tag ``json:"include_spam_trash,omitzero"``: IncludeSpamTrash: Set to true to include messages from 'SPAM' and 'TRASH'.

#### `type ForwardMessageParams` (struct)

```go
type ForwardMessageParams struct {
	// CC: List of email addresses to CC.
	CC []string `json:"cc,omitzero"`
	// BCC: List of email addresses to BCC.
	BCC []string `json:"bcc,omitzero"`
	// UserID: User's email address or 'me' for the authenticated user.
	UserID string `json:"user_id,omitzero"`
	// MessageID: Gmail message ID (hexadecimal string, e.g., '17f45ec49a9c3f1b').
	MessageID string `json:"message_id"`
	// Recipients: List of email addresses to forward the message to.
	Recipients []string `json:"recipients"`
	// AdditionalText: Optional additional text to include before the forwarded content.
	AdditionalText string `json:"additional_text,omitzero"`
	// IncludeSignature: Append the sender's Gmail signature (the 'Send mail as' signature configured in Gmail settings) to the message body, ahead of any quoted...
	IncludeSignature *bool `json:"include_signature,omitzero"`
}
```

ForwardMessageParams holds input parameters for [Client.ForwardMessage] (GMAIL_FORWARD_MESSAGE).

**Campos:**

- `CC` (`[]string`) — tag ``json:"cc,omitzero"``: CC: List of email addresses to CC.
- `BCC` (`[]string`) — tag ``json:"bcc,omitzero"``: BCC: List of email addresses to BCC.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: User's email address or 'me' for the authenticated user.
- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID: Gmail message ID (hexadecimal string, e.g., '17f45ec49a9c3f1b').
- `Recipients` (`[]string`) — tag ``json:"recipients"``: Recipients: List of email addresses to forward the message to.
- `AdditionalText` (`string`) — tag ``json:"additional_text,omitzero"``: AdditionalText: Optional additional text to include before the forwarded content.
- `IncludeSignature` (`*bool`) — tag ``json:"include_signature,omitzero"``: IncludeSignature: Append the sender's Gmail signature (the 'Send mail as' signature configured in Gmail settings) to the message body, ahead of any quoted...

#### `type GetAttachmentParams` (struct)

```go
type GetAttachmentParams struct {
	// UserID: User's email address ('me' for authenticated user).
	UserID string `json:"user_id,omitzero"`
	// FileName: Desired filename for the downloaded attachment.
	FileName string `json:"file_name"`
	// MessageID: Immutable ID of the message containing the attachment.
	MessageID string `json:"message_id"`
	// AttachmentID: The internal Gmail attachment ID (NOT the filename).
	AttachmentID string `json:"attachment_id"`
}
```

GetAttachmentParams holds input parameters for [Client.GetAttachment] (GMAIL_GET_ATTACHMENT).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: User's email address ('me' for authenticated user).
- `FileName` (`string`) — tag ``json:"file_name"``: FileName: Desired filename for the downloaded attachment.
- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID: Immutable ID of the message containing the attachment.
- `AttachmentID` (`string`) — tag ``json:"attachment_id"``: AttachmentID: The internal Gmail attachment ID (NOT the filename).

#### `type GetAutoForwardingParams` (struct)

```go
type GetAutoForwardingParams struct {
	// UserID: The user's email address.
	UserID string `json:"user_id,omitzero"`
}
```

GetAutoForwardingParams holds input parameters for [Client.GetAutoForwarding] (GMAIL_GET_AUTO_FORWARDING).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user's email address.

#### `type GetContactsParams` (struct)

```go
type GetContactsParams struct {
	// PageToken: Token to retrieve a specific page of results, obtained from 'nextPageToken' in a previous response.
	PageToken string `json:"page_token,omitzero"`
	// PersonFields: Comma-separated person fields to retrieve for each contact (e.g., 'names,emailAddresses').
	PersonFields string `json:"person_fields,omitzero"`
	// ResourceName: Identifier for the person resource whose connections are listed; use 'people/me' for the authenticated user.
	ResourceName string `json:"resource_name,omitzero"`
	// IncludeOtherContacts: Include 'Other Contacts' (interacted with but not explicitly saved) in addition to regular contacts.
	IncludeOtherContacts *bool `json:"include_other_contacts,omitzero"`
}
```

GetContactsParams holds input parameters for [Client.GetContacts] (GMAIL_GET_CONTACTS).

**Campos:**

- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: Token to retrieve a specific page of results, obtained from 'nextPageToken' in a previous response.
- `PersonFields` (`string`) — tag ``json:"person_fields,omitzero"``: PersonFields: Comma-separated person fields to retrieve for each contact (e.g., 'names,emailAddresses').
- `ResourceName` (`string`) — tag ``json:"resource_name,omitzero"``: ResourceName: Identifier for the person resource whose connections are listed; use 'people/me' for the authenticated user.
- `IncludeOtherContacts` (`*bool`) — tag ``json:"include_other_contacts,omitzero"``: IncludeOtherContacts: Include 'Other Contacts' (interacted with but not explicitly saved) in addition to regular contacts.

#### `type GetDraftParams` (struct)

```go
type GetDraftParams struct {
	// Format: Format for the draft message: 'minimal' (ID/labels only), 'full' (complete data with parsed payload), 'raw' (base64url-encoded RFC 2822...
	Format string `json:"format,omitzero"`
	// UserID: The user's email address.
	UserID string `json:"user_id,omitzero"`
	// DraftID: The ID of the draft to retrieve.
	DraftID string `json:"draft_id"`
}
```

GetDraftParams holds input parameters for [Client.GetDraft] (GMAIL_GET_DRAFT).

**Campos:**

- `Format` (`string`) — tag ``json:"format,omitzero"``: Format: Format for the draft message: 'minimal' (ID/labels only), 'full' (complete data with parsed payload), 'raw' (base64url-encoded RFC 2822...
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user's email address.
- `DraftID` (`string`) — tag ``json:"draft_id"``: DraftID: The ID of the draft to retrieve.

#### `type GetFilterParams` (struct)

```go
type GetFilterParams struct {
	// ID: The ID of the filter to be fetched.
	ID string `json:"id"`
	// UserID: The user's email address or the special value 'me' to indicate the authenticated user.
	UserID string `json:"user_id,omitzero"`
}
```

GetFilterParams holds input parameters for [Client.GetFilter] (GMAIL_GET_FILTER).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The ID of the filter to be fetched.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user's email address or the special value 'me' to indicate the authenticated user.

#### `type GetIMAPSettingsParams` (struct)

```go
type GetIMAPSettingsParams struct {
	// UserID: The user's email address or the special value 'me' to indicate the authenticated user.
	UserID string `json:"user_id,omitzero"`
}
```

GetIMAPSettingsParams holds input parameters for [Client.GetIMAPSettings] (GMAIL_SETTINGS_GET_IMAP).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user's email address or the special value 'me' to indicate the authenticated user.

#### `type GetLabelParams` (struct)

```go
type GetLabelParams struct {
	// ID: The ID of the label to retrieve.
	ID string `json:"id"`
	// UserID: The user's email address.
	UserID string `json:"user_id,omitzero"`
}
```

GetLabelParams holds input parameters for [Client.GetLabel] (GMAIL_GET_LABEL).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The ID of the label to retrieve.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user's email address.

#### `type GetLanguageSettingsParams` (struct)

```go
type GetLanguageSettingsParams struct {
	// UserID: The email address of the Gmail user whose language settings are to be retrieved, or the special value 'me' to indicate the currently...
	UserID string `json:"user_id,omitzero"`
}
```

GetLanguageSettingsParams holds input parameters for [Client.GetLanguageSettings] (GMAIL_GET_LANGUAGE_SETTINGS).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The email address of the Gmail user whose language settings are to be retrieved, or the special value 'me' to indicate the currently...

#### `type GetMessageParams` (struct)

```go
type GetMessageParams struct {
	// Format: Format for message content.
	Format string `json:"format,omitzero"`
	// UserID: User's email address or 'me' for the authenticated user.
	UserID string `json:"user_id,omitzero"`
	// MessageID: The Gmail API message ID (hexadecimal string, typically 15-16 characters like '19b11732c1b578fd').
	MessageID string `json:"message_id"`
}
```

GetMessageParams holds input parameters for [Client.GetMessage] (GMAIL_FETCH_MESSAGE_BY_MESSAGE_ID).

**Campos:**

- `Format` (`string`) — tag ``json:"format,omitzero"``: Format: Format for message content.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: User's email address or 'me' for the authenticated user.
- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID: The Gmail API message ID (hexadecimal string, typically 15-16 characters like '19b11732c1b578fd').

#### `type GetPOPSettingsParams` (struct)

```go
type GetPOPSettingsParams struct {
	// UserID: The user's email address.
	UserID string `json:"user_id,omitzero"`
}
```

GetPOPSettingsParams holds input parameters for [Client.GetPOPSettings] (GMAIL_SETTINGS_GET_POP).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user's email address.

#### `type GetPeopleParams` (struct)

```go
type GetPeopleParams struct {
	// Sources: Source types to include when retrieving other contacts.
	Sources []string `json:"sources,omitzero"`
	// PageSize: The number of 'Other Contacts' to return per page.
	PageSize *int64 `json:"page_size,omitzero"`
	// PageToken: An opaque token from a previous response to retrieve the next page of 'Other Contacts' results.
	PageToken string `json:"page_token,omitzero"`
	// SyncToken: A token from a previous 'Other Contacts' list call to retrieve only changes since the last sync; leave empty for an initial full sync.
	SyncToken string `json:"sync_token,omitzero"`
	// PersonFields: A comma-separated field mask to restrict which fields on the person (or persons) are returned.
	PersonFields string `json:"person_fields,omitzero"`
	// ResourceName: Resource name identifying the person for whom to retrieve information (like the authenticated user or a specific contact).
	ResourceName string `json:"resource_name,omitzero"`
	// OtherContacts: If true, retrieves 'Other Contacts' (people interacted with but not explicitly saved), ignoring `resource_name` and enabling...
	OtherContacts *bool `json:"other_contacts,omitzero"`
}
```

GetPeopleParams holds input parameters for [Client.GetPeople] (GMAIL_GET_PEOPLE).

**Campos:**

- `Sources` (`[]string`) — tag ``json:"sources,omitzero"``: Sources: Source types to include when retrieving other contacts.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The number of 'Other Contacts' to return per page.
- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: An opaque token from a previous response to retrieve the next page of 'Other Contacts' results.
- `SyncToken` (`string`) — tag ``json:"sync_token,omitzero"``: SyncToken: A token from a previous 'Other Contacts' list call to retrieve only changes since the last sync; leave empty for an initial full sync.
- `PersonFields` (`string`) — tag ``json:"person_fields,omitzero"``: PersonFields: A comma-separated field mask to restrict which fields on the person (or persons) are returned.
- `ResourceName` (`string`) — tag ``json:"resource_name,omitzero"``: ResourceName: Resource name identifying the person for whom to retrieve information (like the authenticated user or a specific contact).
- `OtherContacts` (`*bool`) — tag ``json:"other_contacts,omitzero"``: OtherContacts: If true, retrieves 'Other Contacts' (people interacted with but not explicitly saved), ignoring `resource_name` and enabling...

#### `type GetProfileParams` (struct)

```go
type GetProfileParams struct {
	// UserID: The email address of the Gmail user whose profile is to be retrieved, or the special value 'me' to indicate the currently authenticated...
	UserID string `json:"user_id,omitzero"`
}
```

GetProfileParams holds input parameters for [Client.GetProfile] (GMAIL_GET_PROFILE).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The email address of the Gmail user whose profile is to be retrieved, or the special value 'me' to indicate the currently authenticated...

#### `type GetSendAsParams` (struct)

```go
type GetSendAsParams struct {
	// UserID: The email address of the Gmail user whose send-as alias to retrieve, or the special value 'me' to indicate the authenticated user.
	UserID string `json:"user_id,omitzero"`
	// SendAsEmail: The send-as alias email address to retrieve.
	SendAsEmail string `json:"send_as_email"`
}
```

GetSendAsParams holds input parameters for [Client.GetSendAs] (GMAIL_SETTINGS_SEND_AS_GET).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The email address of the Gmail user whose send-as alias to retrieve, or the special value 'me' to indicate the authenticated user.
- `SendAsEmail` (`string`) — tag ``json:"send_as_email"``: SendAsEmail: The send-as alias email address to retrieve.

#### `type GetThreadParams` (struct)

```go
type GetThreadParams struct {
	// UserID: The email address of the user.
	UserID string `json:"user_id,omitzero"`
	// ThreadID: Hexadecimal thread ID from Gmail API (e.g., '19bf77729bcb3a44').
	ThreadID string `json:"thread_id"`
	// PageToken: Opaque page token for fetching a specific page of messages if results are paginated.
	PageToken string `json:"page_token,omitzero"`
}
```

GetThreadParams holds input parameters for [Client.GetThread] (GMAIL_FETCH_MESSAGE_BY_THREAD_ID).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The email address of the user.
- `ThreadID` (`string`) — tag ``json:"thread_id"``: ThreadID: Hexadecimal thread ID from Gmail API (e.g., '19bf77729bcb3a44').
- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: Opaque page token for fetching a specific page of messages if results are paginated.

#### `type GetVacationSettingsParams` (struct)

```go
type GetVacationSettingsParams struct {
	// UserID: The email address of the Gmail user whose vacation settings are to be retrieved, or the special value 'me' to indicate the currently...
	UserID string `json:"user_id,omitzero"`
}
```

GetVacationSettingsParams holds input parameters for [Client.GetVacationSettings] (GMAIL_GET_VACATION_SETTINGS).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The email address of the Gmail user whose vacation settings are to be retrieved, or the special value 'me' to indicate the currently...

#### `type ImportMessageParams` (struct)

```go
type ImportMessageParams struct {
	// Raw: The entire email message in RFC 2822 format, base64url-encoded.
	Raw string `json:"raw"`
	// Deleted: Mark the email as permanently deleted (not TRASH) and only visible in Google Vault to a Vault administrator.
	Deleted *bool `json:"deleted,omitzero"`
	// UserID: The user's email address.
	UserID string `json:"user_id,omitzero"`
	// NeverMarkSpam: Ignore the Gmail spam classifier decision and never mark this email as SPAM in the mailbox.
	NeverMarkSpam *bool `json:"never_mark_spam,omitzero"`
	// InternalDateSource: Source for Gmail's internal date of the message.
	InternalDateSource string `json:"internal_date_source,omitzero"`
	// ProcessForCalendar: Process calendar invites in the email and add any extracted meetings to the Google Calendar for this user.
	ProcessForCalendar *bool `json:"process_for_calendar,omitzero"`
}
```

ImportMessageParams holds input parameters for [Client.ImportMessage] (GMAIL_IMPORT_MESSAGE).

**Campos:**

- `Raw` (`string`) — tag ``json:"raw"``: Raw: The entire email message in RFC 2822 format, base64url-encoded.
- `Deleted` (`*bool`) — tag ``json:"deleted,omitzero"``: Deleted: Mark the email as permanently deleted (not TRASH) and only visible in Google Vault to a Vault administrator.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user's email address.
- `NeverMarkSpam` (`*bool`) — tag ``json:"never_mark_spam,omitzero"``: NeverMarkSpam: Ignore the Gmail spam classifier decision and never mark this email as SPAM in the mailbox.
- `InternalDateSource` (`string`) — tag ``json:"internal_date_source,omitzero"``: InternalDateSource: Source for Gmail's internal date of the message.
- `ProcessForCalendar` (`*bool`) — tag ``json:"process_for_calendar,omitzero"``: ProcessForCalendar: Process calendar invites in the email and add any extracted meetings to the Google Calendar for this user.

#### `type InsertMessageParams` (struct)

```go
type InsertMessageParams struct {
	// Raw: The entire email message in RFC 2822 formatted and base64url encoded string.
	Raw string `json:"raw"`
	// Deleted: Mark the email as permanently deleted (not TRASH) and only visible in Google Vault to a Vault administrator.
	Deleted *bool `json:"deleted,omitzero"`
	// UserID: The user's email address.
	UserID string `json:"user_id,omitzero"`
	// InternalDateSource: Source for Gmail's internal date of the message.
	InternalDateSource string `json:"internalDateSource,omitzero"`
}
```

InsertMessageParams holds input parameters for [Client.InsertMessage] (GMAIL_INSERT_MESSAGE).

**Campos:**

- `Raw` (`string`) — tag ``json:"raw"``: Raw: The entire email message in RFC 2822 formatted and base64url encoded string.
- `Deleted` (`*bool`) — tag ``json:"deleted,omitzero"``: Deleted: Mark the email as permanently deleted (not TRASH) and only visible in Google Vault to a Vault administrator.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user's email address.
- `InternalDateSource` (`string`) — tag ``json:"internalDateSource,omitzero"``: InternalDateSource: Source for Gmail's internal date of the message.

#### `type ListCSEIdentitiesParams` (struct)

```go
type ListCSEIdentitiesParams struct {
	// UserID: The requester's primary email address.
	UserID string `json:"user_id,omitzero"`
	// PageSize: The number of identities to return.
	PageSize *int64 `json:"page_size,omitzero"`
	// PageToken: Pagination token indicating which page of identities to return.
	PageToken string `json:"page_token,omitzero"`
}
```

ListCSEIdentitiesParams holds input parameters for [Client.ListCSEIdentities] (GMAIL_LIST_CSE_IDENTITIES).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The requester's primary email address.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The number of identities to return.
- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: Pagination token indicating which page of identities to return.

#### `type ListCSEKeypairsParams` (struct)

```go
type ListCSEKeypairsParams struct {
	// UserID: The requester's primary email address.
	UserID string `json:"user_id,omitzero"`
	// PageSize: The number of key pairs to return per page.
	PageSize *int64 `json:"page_size,omitzero"`
	// PageToken: Pagination token indicating which page of key pairs to return.
	PageToken string `json:"page_token,omitzero"`
}
```

ListCSEKeypairsParams holds input parameters for [Client.ListCSEKeypairs] (GMAIL_LIST_CSE_KEYPAIRS).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The requester's primary email address.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: The number of key pairs to return per page.
- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: Pagination token indicating which page of key pairs to return.

#### `type ListDraftsParams` (struct)

```go
type ListDraftsParams struct {
	// UserID: User's mailbox ID; use 'me' for the authenticated user.
	UserID string `json:"user_id,omitzero"`
	// Verbose: If true, fetches full draft details including subject, sender, recipient, body, and timestamp.
	Verbose *bool `json:"verbose,omitzero"`
	// PageToken: Token from a previous response to retrieve a specific page of drafts.
	PageToken string `json:"page_token,omitzero"`
	// MaxResults: Maximum number of drafts to return per page.
	MaxResults *int64 `json:"max_results,omitzero"`
}
```

ListDraftsParams holds input parameters for [Client.ListDrafts] (GMAIL_LIST_DRAFTS).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: User's mailbox ID; use 'me' for the authenticated user.
- `Verbose` (`*bool`) — tag ``json:"verbose,omitzero"``: Verbose: If true, fetches full draft details including subject, sender, recipient, body, and timestamp.
- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: Token from a previous response to retrieve a specific page of drafts.
- `MaxResults` (`*int64`) — tag ``json:"max_results,omitzero"``: MaxResults: Maximum number of drafts to return per page.

#### `type ListFiltersParams` (struct)

```go
type ListFiltersParams struct {
	// UserID: The user's email address or the special value 'me' to indicate the authenticated user whose filters will be retrieved.
	UserID string `json:"user_id,omitzero"`
}
```

ListFiltersParams holds input parameters for [Client.ListFilters] (GMAIL_LIST_FILTERS).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user's email address or the special value 'me' to indicate the authenticated user whose filters will be retrieved.

#### `type ListForwardingAddressesParams` (struct)

```go
type ListForwardingAddressesParams struct {
	// UserID: The user's email address or the special value 'me' to indicate the authenticated user whose forwarding addresses will be retrieved.
	UserID string `json:"user_id,omitzero"`
}
```

ListForwardingAddressesParams holds input parameters for [Client.ListForwardingAddresses] (GMAIL_LIST_FORWARDING_ADDRESSES).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user's email address or the special value 'me' to indicate the authenticated user whose forwarding addresses will be retrieved.

#### `type ListHistoryParams` (struct)

```go
type ListHistoryParams struct {
	// UserID: The user's email address.
	UserID string `json:"user_id,omitzero"`
	// LabelID: Only return history records involving messages with this label ID.
	LabelID string `json:"label_id,omitzero"`
	// PageToken: Token to retrieve a specific page of results.
	PageToken string `json:"page_token,omitzero"`
	// MaxResults: Maximum number of history records to return.
	MaxResults *int64 `json:"max_results,omitzero"`
	// HistoryTypes: Filter by specific history types.
	HistoryTypes []string `json:"history_types,omitzero"`
	// StartHistoryID: Required. Returns history records after this ID. If the ID is invalid or too old, the API returns 404. Perform a full sync in that case....
	StartHistoryID string `json:"start_history_id"`
}
```

ListHistoryParams holds input parameters for [Client.ListHistory] (GMAIL_LIST_HISTORY).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user's email address.
- `LabelID` (`string`) — tag ``json:"label_id,omitzero"``: LabelID: Only return history records involving messages with this label ID.
- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: Token to retrieve a specific page of results.
- `MaxResults` (`*int64`) — tag ``json:"max_results,omitzero"``: MaxResults: Maximum number of history records to return.
- `HistoryTypes` (`[]string`) — tag ``json:"history_types,omitzero"``: HistoryTypes: Filter by specific history types.
- `StartHistoryID` (`string`) — tag ``json:"start_history_id"``: StartHistoryID: Required. Returns history records after this ID. If the ID is invalid or too old, the API returns 404. Perform a full sync in that case....

#### `type ListLabelsParams` (struct)

```go
type ListLabelsParams struct {
	// UserID: Identifies the Gmail account (owner's email or 'me' for authenticated user) for which labels will be listed.
	UserID string `json:"user_id,omitzero"`
	// IncludeDetails: If true, fetches detailed info for each label including message/thread counts (messagesTotal, messagesUnread, threadsTotal, threadsUnread).
	IncludeDetails *bool `json:"include_details,omitzero"`
}
```

ListLabelsParams holds input parameters for [Client.ListLabels] (GMAIL_LIST_LABELS).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: Identifies the Gmail account (owner's email or 'me' for authenticated user) for which labels will be listed.
- `IncludeDetails` (`*bool`) — tag ``json:"include_details,omitzero"``: IncludeDetails: If true, fetches detailed info for each label including message/thread counts (messagesTotal, messagesUnread, threadsTotal, threadsUnread).

#### `type ListMessagesParams` (struct)

```go
type ListMessagesParams struct {
	// Q: Only return messages matching the specified query.
	Q string `json:"q,omitzero"`
	// UserID: The user's email address or 'me' to specify the authenticated user.
	UserID string `json:"user_id,omitzero"`
	// LabelIDs: Only return messages with labels that match all of the specified label IDs.
	LabelIDs []string `json:"label_ids,omitzero"`
	// PageToken: Page token to retrieve a specific page of results in the list.
	PageToken string `json:"page_token,omitzero"`
	// MaxResults: Maximum number of messages to return.
	MaxResults *int64 `json:"max_results,omitzero"`
	// IncludeSpamTrash: Include messages from SPAM and TRASH in the results.
	IncludeSpamTrash *bool `json:"include_spam_trash,omitzero"`
}
```

ListMessagesParams holds input parameters for [Client.ListMessages] (GMAIL_LIST_MESSAGES).

**Campos:**

- `Q` (`string`) — tag ``json:"q,omitzero"``: Q: Only return messages matching the specified query.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user's email address or 'me' to specify the authenticated user.
- `LabelIDs` (`[]string`) — tag ``json:"label_ids,omitzero"``: LabelIDs: Only return messages with labels that match all of the specified label IDs.
- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: Page token to retrieve a specific page of results in the list.
- `MaxResults` (`*int64`) — tag ``json:"max_results,omitzero"``: MaxResults: Maximum number of messages to return.
- `IncludeSpamTrash` (`*bool`) — tag ``json:"include_spam_trash,omitzero"``: IncludeSpamTrash: Include messages from SPAM and TRASH in the results.

#### `type ListSMIMEInfoParams` (struct)

```go
type ListSMIMEInfoParams struct {
	// UserID: The user's email address.
	UserID string `json:"user_id,omitzero"`
	// SendAsEmail: The email address that appears in the 'From:' header for mail sent using this alias.
	SendAsEmail string `json:"send_as_email"`
}
```

ListSMIMEInfoParams holds input parameters for [Client.ListSMIMEInfo] (GMAIL_LIST_SMIME_INFO).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user's email address.
- `SendAsEmail` (`string`) — tag ``json:"send_as_email"``: SendAsEmail: The email address that appears in the 'From:' header for mail sent using this alias.

#### `type ListSendAsParams` (struct)

```go
type ListSendAsParams struct {
	// UserID: The user's email address or the special value 'me' to indicate the authenticated user whose send-as aliases will be retrieved.
	UserID string `json:"user_id,omitzero"`
}
```

ListSendAsParams holds input parameters for [Client.ListSendAs] (GMAIL_LIST_SEND_AS).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user's email address or the special value 'me' to indicate the authenticated user whose send-as aliases will be retrieved.

#### `type ListThreadsParams` (struct)

```go
type ListThreadsParams struct {
	// Query: Filter for threads, using Gmail search query syntax (e.g., 'from:user@example.com is:unread').
	Query string `json:"query,omitzero"`
	// UserID: The user's email address or 'me' to specify the authenticated Gmail account.
	UserID string `json:"user_id,omitzero"`
	// Verbose: If false, returns threads with basic fields (id, snippet, historyId).
	Verbose *bool `json:"verbose,omitzero"`
	// PageToken: Token from a previous response to retrieve a specific page of results; omit for the first page.
	PageToken string `json:"page_token,omitzero"`
	// MaxResults: Maximum number of threads to return.
	MaxResults *int64 `json:"max_results,omitzero"`
}
```

ListThreadsParams holds input parameters for [Client.ListThreads] (GMAIL_LIST_THREADS).

**Campos:**

- `Query` (`string`) — tag ``json:"query,omitzero"``: Query: Filter for threads, using Gmail search query syntax (e.g., 'from:user@example.com is:unread').
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user's email address or 'me' to specify the authenticated Gmail account.
- `Verbose` (`*bool`) — tag ``json:"verbose,omitzero"``: Verbose: If false, returns threads with basic fields (id, snippet, historyId).
- `PageToken` (`string`) — tag ``json:"page_token,omitzero"``: PageToken: Token from a previous response to retrieve a specific page of results; omit for the first page.
- `MaxResults` (`*int64`) — tag ``json:"max_results,omitzero"``: MaxResults: Maximum number of threads to return.

#### `type MessageSummary` (struct)

```go
type MessageSummary struct {
	// ID is the Gmail message identifier.
	ID string
	// ThreadID is the Gmail conversation identifier.
	ThreadID string
	// Subject is the email subject when present.
	Subject string
	// Sender is the From address/header when present.
	Sender string
	// To is the recipient header when present.
	To string
	// Date is the message timestamp or Date header when present.
	Date string
	// Snippet is the short preview text when present.
	Snippet string
	// LabelIDs lists the Gmail label IDs attached to the message.
	LabelIDs []string
	// Raw is the original JSON object for this message.
	Raw json.RawMessage
}
```

MessageSummary holds recognized metadata for one message returned by
[Client.SearchMessages], alongside its raw JSON item.

**Campos:**

- `ID` (`string`): ID is the Gmail message identifier.
- `ThreadID` (`string`): ThreadID is the Gmail conversation identifier.
- `Subject` (`string`): Subject is the email subject when present.
- `Sender` (`string`): Sender is the From address/header when present.
- `To` (`string`): To is the recipient header when present.
- `Date` (`string`): Date is the message timestamp or Date header when present.
- `Snippet` (`string`): Snippet is the short preview text when present.
- `LabelIDs` (`[]string`): LabelIDs lists the Gmail label IDs attached to the message.
- `Raw` (`json.RawMessage`): Raw is the original JSON object for this message.

#### `type ModifyMessageLabelsParams` (struct)

```go
type ModifyMessageLabelsParams struct {
	// UserID: User's email address or 'me' for the authenticated user.
	UserID string `json:"user_id,omitzero"`
	// MessageID: Immutable ID of the message to modify.
	MessageID string `json:"message_id"`
	// AddLabelIDs: Label IDs to add (IDs, not display names).
	AddLabelIDs []string `json:"add_label_ids,omitzero"`
	// RemoveLabelIDs: Label IDs to remove (IDs, not display names).
	RemoveLabelIDs []string `json:"remove_label_ids,omitzero"`
}
```

ModifyMessageLabelsParams holds input parameters for [Client.ModifyMessageLabels] (GMAIL_ADD_LABEL_TO_EMAIL).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: User's email address or 'me' for the authenticated user.
- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID: Immutable ID of the message to modify.
- `AddLabelIDs` (`[]string`) — tag ``json:"add_label_ids,omitzero"``: AddLabelIDs: Label IDs to add (IDs, not display names).
- `RemoveLabelIDs` (`[]string`) — tag ``json:"remove_label_ids,omitzero"``: RemoveLabelIDs: Label IDs to remove (IDs, not display names).

#### `type ModifyThreadLabelsParams` (struct)

```go
type ModifyThreadLabelsParams struct {
	// UserID: User's email address or 'me' for the authenticated user.
	UserID string `json:"user_id,omitzero"`
	// ThreadID: Immutable ID of the thread to modify.
	ThreadID string `json:"thread_id"`
	// AddLabelIDs: List of label IDs to add to the thread.
	AddLabelIDs []string `json:"add_label_ids,omitzero"`
	// RemoveLabelIDs: List of label IDs to remove from the thread.
	RemoveLabelIDs []string `json:"remove_label_ids,omitzero"`
}
```

ModifyThreadLabelsParams holds input parameters for [Client.ModifyThreadLabels] (GMAIL_MODIFY_THREAD_LABELS).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: User's email address or 'me' for the authenticated user.
- `ThreadID` (`string`) — tag ``json:"thread_id"``: ThreadID: Immutable ID of the thread to modify.
- `AddLabelIDs` (`[]string`) — tag ``json:"add_label_ids,omitzero"``: AddLabelIDs: List of label IDs to add to the thread.
- `RemoveLabelIDs` (`[]string`) — tag ``json:"remove_label_ids,omitzero"``: RemoveLabelIDs: List of label IDs to remove from the thread.

#### `type MoveThreadToTrashParams` (struct)

```go
type MoveThreadToTrashParams struct {
	// UserID: The user's email address.
	UserID string `json:"user_id,omitzero"`
	// ThreadID: Required. The ID of the thread to trash. This moves all messages in the thread to trash.
	ThreadID string `json:"thread_id"`
}
```

MoveThreadToTrashParams holds input parameters for [Client.MoveThreadToTrash] (GMAIL_MOVE_THREAD_TO_TRASH).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user's email address.
- `ThreadID` (`string`) — tag ``json:"thread_id"``: ThreadID: Required. The ID of the thread to trash. This moves all messages in the thread to trash.

#### `type MoveToTrashParams` (struct)

```go
type MoveToTrashParams struct {
	// UserID: User's email address or 'me' for the authenticated user.
	UserID string `json:"user_id,omitzero"`
	// MessageID: Required. The unique identifier of the email message to move to trash. This is a hexadecimal string that can be obtained from listing or...
	MessageID string `json:"message_id"`
}
```

MoveToTrashParams holds input parameters for [Client.MoveToTrash] (GMAIL_MOVE_TO_TRASH).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: User's email address or 'me' for the authenticated user.
- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID: Required. The unique identifier of the email message to move to trash. This is a hexadecimal string that can be obtained from listing or...

#### `type Option` (named)

```go
type Option func(*Client) error
```

Option configures a Gmail [Client] created by [NewClient].

**Construtores:**

```go
func WithConnectedAccountID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithConnectedAccountID sets the default Composio connected account ID
(for example, "ca_...") sent with every Gmail tool execution.

```go
func WithUserID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithUserID sets the default Composio end-user ID sent with every Gmail
tool execution.

```go
func WithVersion(version string) Option
```

- **Parâmetros:** `version string`
- **Retornos:** `Option`

WithVersion overrides the pinned Composio Gmail toolkit version
(default [DefaultVersion]).

#### `type PatchLabelParams` (struct)

```go
type PatchLabelParams struct {
	// ID: The ID of the label to update.
	ID string `json:"id"`
	// Name: The display name of the label.
	Name string `json:"name,omitzero"`
	// Color: The color to assign to the label.
	Color json.RawMessage `json:"color,omitzero"`
	// UserID: The user's email address.
	UserID string `json:"userId"`
	// LabelListVisibility: The visibility of the label in the label list in the Gmail web interface.
	LabelListVisibility string `json:"labelListVisibility,omitzero"`
	// MessageListVisibility: The visibility of messages with this label in the message list in the Gmail web interface.
	MessageListVisibility string `json:"messageListVisibility,omitzero"`
}
```

PatchLabelParams holds input parameters for [Client.PatchLabel] (GMAIL_PATCH_LABEL).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The ID of the label to update.
- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: The display name of the label.
- `Color` (`json.RawMessage`) — tag ``json:"color,omitzero"``: Color: The color to assign to the label.
- `UserID` (`string`) — tag ``json:"userId"``: UserID: The user's email address.
- `LabelListVisibility` (`string`) — tag ``json:"labelListVisibility,omitzero"``: LabelListVisibility: The visibility of the label in the label list in the Gmail web interface.
- `MessageListVisibility` (`string`) — tag ``json:"messageListVisibility,omitzero"``: MessageListVisibility: The visibility of messages with this label in the message list in the Gmail web interface.

#### `type PatchSendAsParams` (struct)

```go
type PatchSendAsParams struct {
	// UserID: The user's email address or the special value 'me' to indicate the authenticated user.
	UserID string `json:"user_id,omitzero"`
	// SMTPMSA: Configuration for SMTP relay service.
	SMTPMSA json.RawMessage `json:"smtp_msa,omitzero"`
	// Signature: An optional HTML signature that is included in messages composed with this alias in the Gmail web UI.
	Signature string `json:"signature,omitzero"`
	// IsDefault: Whether this address is selected as the default 'From:' address in situations such as composing a new message or sending a vacation...
	IsDefault *bool `json:"is_default,omitzero"`
	// DisplayName: A name that appears in the 'From:' header for mail sent using this alias.
	DisplayName string `json:"display_name,omitzero"`
	// SendAsEmail: The send-as alias email address to update.
	SendAsEmail string `json:"send_as_email"`
	// TreatAsAlias: Whether Gmail should treat this address as an alias for the user's primary email address.
	TreatAsAlias *bool `json:"treat_as_alias,omitzero"`
	// ReplyToAddress: An optional email address that is included in a 'Reply-To:' header for mail sent using this alias.
	ReplyToAddress string `json:"reply_to_address,omitzero"`
}
```

PatchSendAsParams holds input parameters for [Client.PatchSendAs] (GMAIL_PATCH_SEND_AS).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user's email address or the special value 'me' to indicate the authenticated user.
- `SMTPMSA` (`json.RawMessage`) — tag ``json:"smtp_msa,omitzero"``: SMTPMSA: Configuration for SMTP relay service.
- `Signature` (`string`) — tag ``json:"signature,omitzero"``: Signature: An optional HTML signature that is included in messages composed with this alias in the Gmail web UI.
- `IsDefault` (`*bool`) — tag ``json:"is_default,omitzero"``: IsDefault: Whether this address is selected as the default 'From:' address in situations such as composing a new message or sending a vacation...
- `DisplayName` (`string`) — tag ``json:"display_name,omitzero"``: DisplayName: A name that appears in the 'From:' header for mail sent using this alias.
- `SendAsEmail` (`string`) — tag ``json:"send_as_email"``: SendAsEmail: The send-as alias email address to update.
- `TreatAsAlias` (`*bool`) — tag ``json:"treat_as_alias,omitzero"``: TreatAsAlias: Whether Gmail should treat this address as an alias for the user's primary email address.
- `ReplyToAddress` (`string`) — tag ``json:"reply_to_address,omitzero"``: ReplyToAddress: An optional email address that is included in a 'Reply-To:' header for mail sent using this alias.

#### `type ProviderError` (struct)

```go
type ProviderError struct {
	// ToolSlug is the executed Gmail tool slug.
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

ProviderError represents a failure that originated in the Gmail API
while executing a Composio Gmail tool. It wraps the underlying
[*composio.ToolExecutionError] (which already redacts request secrets and
personal data) and adds upstream provider fields such as Code and Status.

**Campos:**

- `ToolSlug` (`string`): ToolSlug is the executed Gmail tool slug.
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

#### `type RemoveLabelParams` (struct)

```go
type RemoveLabelParams struct {
	// UserID: User's email address or 'me' for the authenticated user.
	UserID string `json:"user_id,omitzero"`
	// LabelID: ID of the user-created label to be permanently deleted; must exist and not be a system label.
	LabelID string `json:"label_id"`
}
```

RemoveLabelParams holds input parameters for [Client.RemoveLabel] (GMAIL_REMOVE_LABEL).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: User's email address or 'me' for the authenticated user.
- `LabelID` (`string`) — tag ``json:"label_id"``: LabelID: ID of the user-created label to be permanently deleted; must exist and not be a system label.

#### `type ReplyThreadInput` (struct)

```go
type ReplyThreadInput struct {
	// ThreadID is the Gmail conversation identifier to reply to (required).
	ThreadID string
	// To is the optional primary recipient email address.
	To string
	// ExtraRecipients holds additional primary recipient email addresses.
	// Requires To to be set.
	ExtraRecipients []string
	// CC holds carbon-copy recipient email addresses.
	CC []string
	// BCC holds blind carbon-copy recipient email addresses.
	BCC []string
	// Body is the reply message body (required; passed without trimming).
	Body string
	// IsHTML sends Body as HTML when set.
	IsHTML *bool
	// IncludeSignature appends the account's Gmail signature when set.
	IncludeSignature *bool
	// Timezone is an optional IANA timezone name for reply headers.
	Timezone string
	// Attachments lists optional files uploaded via Composio file storage and
	// attached to the reply (combined size must not exceed [MaxAttachmentsBytes]).
	Attachments []AttachmentInput
	// UserID is the optional Gmail mailbox identifier (defaults to "me").
	UserID string
}
```

ReplyThreadInput holds the parameters for [Client.ReplyThread].

**Campos:**

- `ThreadID` (`string`): ThreadID is the Gmail conversation identifier to reply to (required).
- `To` (`string`): To is the optional primary recipient email address.
- `ExtraRecipients` (`[]string`): ExtraRecipients holds additional primary recipient email addresses.
- `CC` (`[]string`): CC holds carbon-copy recipient email addresses.
- `BCC` (`[]string`): BCC holds blind carbon-copy recipient email addresses.
- `Body` (`string`): Body is the reply message body (required; passed without trimming).
- `IsHTML` (`*bool`): IsHTML sends Body as HTML when set.
- `IncludeSignature` (`*bool`): IncludeSignature appends the account's Gmail signature when set.
- `Timezone` (`string`): Timezone is an optional IANA timezone name for reply headers.
- `Attachments` (`[]AttachmentInput`): Attachments lists optional files uploaded via Composio file storage and
- `UserID` (`string`): UserID is the optional Gmail mailbox identifier (defaults to "me").

#### `type ReplyThreadResult` (struct)

```go
type ReplyThreadResult struct {
	// MessageID is the Gmail identifier of the sent reply.
	MessageID string
	// ThreadID is the Gmail conversation identifier.
	ThreadID string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw is the original JSON data payload returned by the tool.
	Raw json.RawMessage
}
```

ReplyThreadResult holds the parsed response of [Client.ReplyThread].

**Campos:**

- `MessageID` (`string`): MessageID is the Gmail identifier of the sent reply.
- `ThreadID` (`string`): ThreadID is the Gmail conversation identifier.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw is the original JSON data payload returned by the tool.

#### `type ReplyToThreadParams` (struct)

```go
type ReplyToThreadParams struct {
	// CC: Carbon Copy (CC) recipients' email addresses in format 'user@domain.com'.
	CC []string `json:"cc,omitzero"`
	// BCC: Blind Carbon Copy (BCC) recipients' email addresses in format 'user@domain.com'.
	BCC []string `json:"bcc,omitzero"`
	// IsHTML: Indicates if `message_body` is HTML; if True, body must be valid HTML, if False, body should not contain HTML tags.
	IsHTML *bool `json:"is_html,omitzero"`
	// UserID: Identifier for the user sending the reply; 'me' refers to the authenticated user.
	UserID string `json:"user_id,omitzero"`
	// Timezone: IANA timezone (e.g., 'America/Toronto') for the date in the quoted 'On <date>, <sender> wrote:' line.
	Timezone string `json:"timezone,omitzero"`
	// ThreadID: Identifier of the Gmail thread for the reply.
	ThreadID string `json:"thread_id"`
	// Attachment: File(s) to attach to the reply.
	Attachment json.RawMessage `json:"attachment,omitzero"`
	// MessageBody: Content of the reply message, either plain text or HTML.
	MessageBody string `json:"message_body,omitzero"`
	// RecipientEmail: Primary recipient's email address in format 'user@domain.com'.
	RecipientEmail string `json:"recipient_email,omitzero"`
	// ExtraRecipients: Additional 'To' recipients' email addresses in format 'user@domain.com' (not Cc or Bcc).
	ExtraRecipients []string `json:"extra_recipients,omitzero"`
	// IncludeSignature: Append the sender's Gmail signature (the 'Send mail as' signature configured in Gmail settings) to the message body, ahead of any quoted...
	IncludeSignature *bool `json:"include_signature,omitzero"`
}
```

ReplyToThreadParams holds input parameters for [Client.ReplyToThread] (GMAIL_REPLY_TO_THREAD).

**Campos:**

- `CC` (`[]string`) — tag ``json:"cc,omitzero"``: CC: Carbon Copy (CC) recipients' email addresses in format 'user@domain.com'.
- `BCC` (`[]string`) — tag ``json:"bcc,omitzero"``: BCC: Blind Carbon Copy (BCC) recipients' email addresses in format 'user@domain.com'.
- `IsHTML` (`*bool`) — tag ``json:"is_html,omitzero"``: IsHTML: Indicates if `message_body` is HTML; if True, body must be valid HTML, if False, body should not contain HTML tags.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: Identifier for the user sending the reply; 'me' refers to the authenticated user.
- `Timezone` (`string`) — tag ``json:"timezone,omitzero"``: Timezone: IANA timezone (e.g., 'America/Toronto') for the date in the quoted 'On <date>, <sender> wrote:' line.
- `ThreadID` (`string`) — tag ``json:"thread_id"``: ThreadID: Identifier of the Gmail thread for the reply.
- `Attachment` (`json.RawMessage`) — tag ``json:"attachment,omitzero"``: Attachment: File(s) to attach to the reply.
- `MessageBody` (`string`) — tag ``json:"message_body,omitzero"``: MessageBody: Content of the reply message, either plain text or HTML.
- `RecipientEmail` (`string`) — tag ``json:"recipient_email,omitzero"``: RecipientEmail: Primary recipient's email address in format 'user@domain.com'.
- `ExtraRecipients` (`[]string`) — tag ``json:"extra_recipients,omitzero"``: ExtraRecipients: Additional 'To' recipients' email addresses in format 'user@domain.com' (not Cc or Bcc).
- `IncludeSignature` (`*bool`) — tag ``json:"include_signature,omitzero"``: IncludeSignature: Append the sender's Gmail signature (the 'Send mail as' signature configured in Gmail settings) to the message body, ahead of any quoted...

#### `type SearchMessagesInput` (struct)

```go
type SearchMessagesInput struct {
	// Query is a Gmail search query (for example, "is:unread has:attachment").
	Query string
	// LabelIDs filters messages that contain all listed Gmail label IDs.
	LabelIDs []string
	// MaxResults limits the number of returned messages when positive.
	MaxResults int64
	// PageToken requests the next page from a previous search response.
	PageToken string
	// IncludeSpamTrash includes SPAM and TRASH messages when set.
	IncludeSpamTrash *bool
	// UserID is the optional Gmail mailbox identifier (defaults to "me").
	UserID string
}
```

SearchMessagesInput holds the parameters for [Client.SearchMessages].

**Campos:**

- `Query` (`string`): Query is a Gmail search query (for example, "is:unread has:attachment").
- `LabelIDs` (`[]string`): LabelIDs filters messages that contain all listed Gmail label IDs.
- `MaxResults` (`int64`): MaxResults limits the number of returned messages when positive.
- `PageToken` (`string`): PageToken requests the next page from a previous search response.
- `IncludeSpamTrash` (`*bool`): IncludeSpamTrash includes SPAM and TRASH messages when set.
- `UserID` (`string`): UserID is the optional Gmail mailbox identifier (defaults to "me").

#### `type SearchMessagesResult` (struct)

```go
type SearchMessagesResult struct {
	// Messages lists the matched messages recognized in the response.
	Messages []MessageSummary
	// NextPageToken is the pagination cursor for the next page when present.
	NextPageToken string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw is the original JSON data payload returned by the tool.
	Raw json.RawMessage
}
```

SearchMessagesResult holds the parsed response of [Client.SearchMessages].

**Campos:**

- `Messages` (`[]MessageSummary`): Messages lists the matched messages recognized in the response.
- `NextPageToken` (`string`): NextPageToken is the pagination cursor for the next page when present.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw is the original JSON data payload returned by the tool.

#### `type SearchPeopleParams` (struct)

```go
type SearchPeopleParams struct {
	// Query: Matches contact names, nicknames, email addresses, phone numbers, and organization fields.
	Query string `json:"query"`
	// PageSize: Maximum results to return; values >30 are capped to 30 by the API.
	PageSize *int64 `json:"page_size,omitzero"`
	// PersonFields: Comma-separated fields to return (e.g., 'names,emailAddresses').
	PersonFields string `json:"person_fields,omitzero"`
	// OtherContacts: When True, searches both saved contacts and 'Other Contacts' (people you've interacted with but not explicitly saved).
	OtherContacts *bool `json:"other_contacts,omitzero"`
}
```

SearchPeopleParams holds input parameters for [Client.SearchPeople] (GMAIL_SEARCH_PEOPLE).

**Campos:**

- `Query` (`string`) — tag ``json:"query"``: Query: Matches contact names, nicknames, email addresses, phone numbers, and organization fields.
- `PageSize` (`*int64`) — tag ``json:"page_size,omitzero"``: PageSize: Maximum results to return; values >30 are capped to 30 by the API.
- `PersonFields` (`string`) — tag ``json:"person_fields,omitzero"``: PersonFields: Comma-separated fields to return (e.g., 'names,emailAddresses').
- `OtherContacts` (`*bool`) — tag ``json:"other_contacts,omitzero"``: OtherContacts: When True, searches both saved contacts and 'Other Contacts' (people you've interacted with but not explicitly saved).

#### `type SendDraftParams` (struct)

```go
type SendDraftParams struct {
	// UserID: The user's email address.
	UserID string `json:"user_id,omitzero"`
	// DraftID: The ID of the draft to send.
	DraftID string `json:"draft_id"`
}
```

SendDraftParams holds input parameters for [Client.SendDraft] (GMAIL_SEND_DRAFT).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user's email address.
- `DraftID` (`string`) — tag ``json:"draft_id"``: DraftID: The ID of the draft to send.

#### `type SendEmailParams` (struct)

```go
type SendEmailParams struct {
	// CC: Carbon Copy (CC) recipients' email addresses.
	CC []string `json:"cc,omitzero"`
	// BCC: Blind Carbon Copy (BCC) recipients' email addresses.
	BCC []string `json:"bcc,omitzero"`
	// Body: Email content (plain text or HTML).
	Body string `json:"body,omitzero"`
	// IsHTML: Set to `True` if the email body contains HTML tags.
	IsHTML *bool `json:"is_html,omitzero"`
	// Subject: Subject line of the email.
	Subject string `json:"subject,omitzero"`
	// UserID: User's email address; the literal 'me' refers to the authenticated user.
	UserID string `json:"user_id,omitzero"`
	// Attachment: File(s) to attach.
	Attachment json.RawMessage `json:"attachment,omitzero"`
	// FromEmail: Sender email address for the 'From' header.
	FromEmail string `json:"from_email,omitzero"`
	// RecipientEmail: Primary recipient's email address.
	RecipientEmail string `json:"recipient_email,omitzero"`
	// ExtraRecipients: Additional 'To' recipients' email addresses (not Cc or Bcc).
	ExtraRecipients []string `json:"extra_recipients,omitzero"`
	// IncludeSignature: Append the sender's Gmail signature (the 'Send mail as' signature configured in Gmail settings) to the message body, ahead of any quoted...
	IncludeSignature *bool `json:"include_signature,omitzero"`
}
```

SendEmailParams holds input parameters for [Client.SendEmail] (GMAIL_SEND_EMAIL).

**Campos:**

- `CC` (`[]string`) — tag ``json:"cc,omitzero"``: CC: Carbon Copy (CC) recipients' email addresses.
- `BCC` (`[]string`) — tag ``json:"bcc,omitzero"``: BCC: Blind Carbon Copy (BCC) recipients' email addresses.
- `Body` (`string`) — tag ``json:"body,omitzero"``: Body: Email content (plain text or HTML).
- `IsHTML` (`*bool`) — tag ``json:"is_html,omitzero"``: IsHTML: Set to `True` if the email body contains HTML tags.
- `Subject` (`string`) — tag ``json:"subject,omitzero"``: Subject: Subject line of the email.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: User's email address; the literal 'me' refers to the authenticated user.
- `Attachment` (`json.RawMessage`) — tag ``json:"attachment,omitzero"``: Attachment: File(s) to attach.
- `FromEmail` (`string`) — tag ``json:"from_email,omitzero"``: FromEmail: Sender email address for the 'From' header.
- `RecipientEmail` (`string`) — tag ``json:"recipient_email,omitzero"``: RecipientEmail: Primary recipient's email address.
- `ExtraRecipients` (`[]string`) — tag ``json:"extra_recipients,omitzero"``: ExtraRecipients: Additional 'To' recipients' email addresses (not Cc or Bcc).
- `IncludeSignature` (`*bool`) — tag ``json:"include_signature,omitzero"``: IncludeSignature: Append the sender's Gmail signature (the 'Send mail as' signature configured in Gmail settings) to the message body, ahead of any quoted...

#### `type SendMessageInput` (struct)

```go
type SendMessageInput struct {
	// To is the primary recipient email address.
	To string
	// ExtraRecipients holds additional primary recipient email addresses.
	// Requires To to be set.
	ExtraRecipients []string
	// CC holds carbon-copy recipient email addresses.
	CC []string
	// BCC holds blind carbon-copy recipient email addresses.
	BCC []string
	// From is an optional verified send-as alias email address.
	From string
	// Subject is the email subject line (passed without trimming).
	Subject string
	// Body is the email message body (plain text or HTML when IsHTML is true;
	// passed without trimming).
	Body string
	// IsHTML sends Body as HTML when set.
	IsHTML *bool
	// IncludeSignature appends the account's Gmail signature when set.
	IncludeSignature *bool
	// Attachments lists optional files uploaded via Composio file storage and
	// attached to the email (combined size must not exceed [MaxAttachmentsBytes]).
	Attachments []AttachmentInput
	// UserID is the optional Gmail mailbox identifier (defaults to "me").
	UserID string
}
```

SendMessageInput holds the parameters for [Client.SendMessage].

**Campos:**

- `To` (`string`): To is the primary recipient email address.
- `ExtraRecipients` (`[]string`): ExtraRecipients holds additional primary recipient email addresses.
- `CC` (`[]string`): CC holds carbon-copy recipient email addresses.
- `BCC` (`[]string`): BCC holds blind carbon-copy recipient email addresses.
- `From` (`string`): From is an optional verified send-as alias email address.
- `Subject` (`string`): Subject is the email subject line (passed without trimming).
- `Body` (`string`): Body is the email message body (plain text or HTML when IsHTML is true;
- `IsHTML` (`*bool`): IsHTML sends Body as HTML when set.
- `IncludeSignature` (`*bool`): IncludeSignature appends the account's Gmail signature when set.
- `Attachments` (`[]AttachmentInput`): Attachments lists optional files uploaded via Composio file storage and
- `UserID` (`string`): UserID is the optional Gmail mailbox identifier (defaults to "me").

#### `type SendMessageResult` (struct)

```go
type SendMessageResult struct {
	// MessageID is the Gmail identifier of the sent message.
	MessageID string
	// ThreadID is the Gmail conversation identifier when returned.
	ThreadID string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw is the original JSON data payload returned by the tool.
	Raw json.RawMessage
}
```

SendMessageResult holds the parsed response of [Client.SendMessage].

**Campos:**

- `MessageID` (`string`): MessageID is the Gmail identifier of the sent message.
- `ThreadID` (`string`): ThreadID is the Gmail conversation identifier when returned.
- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Raw` (`json.RawMessage`): Raw is the original JSON data payload returned by the tool.

#### `type StopWatchParams` (struct)

```go
type StopWatchParams struct {
	// UserID: The user's email address.
	UserID string `json:"user_id,omitzero"`
}
```

StopWatchParams holds input parameters for [Client.StopWatch] (GMAIL_STOP_WATCH).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user's email address.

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

ToolResult holds the structured output returned by a Composio Gmail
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

#### `type UntrashMessageParams` (struct)

```go
type UntrashMessageParams struct {
	// UserID: User's email address or 'me' for the authenticated user.
	UserID string `json:"user_id,omitzero"`
	// MessageID: Required. The unique identifier of the email message to remove from trash. This is a hexadecimal string that can be obtained from...
	MessageID string `json:"message_id"`
}
```

UntrashMessageParams holds input parameters for [Client.UntrashMessage] (GMAIL_UNTRASH_MESSAGE).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: User's email address or 'me' for the authenticated user.
- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID: Required. The unique identifier of the email message to remove from trash. This is a hexadecimal string that can be obtained from...

#### `type UntrashThreadParams` (struct)

```go
type UntrashThreadParams struct {
	// UserID: The user's email address.
	UserID string `json:"user_id,omitzero"`
	// ThreadID: The ID of the thread to remove from trash.
	ThreadID string `json:"thread_id"`
}
```

UntrashThreadParams holds input parameters for [Client.UntrashThread] (GMAIL_UNTRASH_THREAD).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user's email address.
- `ThreadID` (`string`) — tag ``json:"thread_id"``: ThreadID: The ID of the thread to remove from trash.

#### `type UpdateContactParams` (struct)

```go
type UpdateContactParams struct {
	// Person: Google Person resource containing metadata.sources and replacement values.
	Person json.RawMessage `json:"person"`
	// Sources: Source types to include in the returned Person resource.
	Sources []string `json:"sources,omitzero"`
	// PersonFields: Comma-separated field mask of Person fields to return after the update.
	PersonFields string `json:"person_fields,omitzero"`
	// ResourceName: Saved contact resource name in people/{person_id} form.
	ResourceName string `json:"resource_name"`
	// UpdatePersonFields: Comma-separated field mask of Person fields to replace.
	UpdatePersonFields string `json:"update_person_fields"`
}
```

UpdateContactParams holds input parameters for [Client.UpdateContact] (GMAIL_UPDATE_CONTACT).

**Campos:**

- `Person` (`json.RawMessage`) — tag ``json:"person"``: Person: Google Person resource containing metadata.sources and replacement values.
- `Sources` (`[]string`) — tag ``json:"sources,omitzero"``: Sources: Source types to include in the returned Person resource.
- `PersonFields` (`string`) — tag ``json:"person_fields,omitzero"``: PersonFields: Comma-separated field mask of Person fields to return after the update.
- `ResourceName` (`string`) — tag ``json:"resource_name"``: ResourceName: Saved contact resource name in people/{person_id} form.
- `UpdatePersonFields` (`string`) — tag ``json:"update_person_fields"``: UpdatePersonFields: Comma-separated field mask of Person fields to replace.

#### `type UpdateDraftParams` (struct)

```go
type UpdateDraftParams struct {
	// CC: Carbon Copy (CC) recipients' email addresses.
	CC []string `json:"cc,omitzero"`
	// BCC: Blind Carbon Copy (BCC) recipients' email addresses.
	BCC []string `json:"bcc,omitzero"`
	// Body: Email body content (plain text or HTML); is_html must be True if HTML.
	Body string `json:"body,omitzero"`
	// IsHTML: Set to True if body is already formatted HTML.
	IsHTML *bool `json:"is_html,omitzero"`
	// Subject: Email subject line.
	Subject string `json:"subject,omitzero"`
	// UserID: User's email address or 'me' for the authenticated user.
	UserID string `json:"user_id,omitzero"`
	// DraftID: The ID of the draft to update.
	DraftID string `json:"draft_id"`
	// ThreadID: ID of an existing Gmail thread.
	ThreadID string `json:"thread_id,omitzero"`
	// Attachment: File(s) to attach to the draft.
	Attachment json.RawMessage `json:"attachment,omitzero"`
	// RecipientEmail: Primary recipient's email address.
	RecipientEmail string `json:"recipient_email,omitzero"`
	// ExtraRecipients: Additional 'To' recipients' email addresses.
	ExtraRecipients []string `json:"extra_recipients,omitzero"`
	// IncludeSignature: Append the sender's Gmail signature (the 'Send mail as' signature configured in Gmail settings) to the message body, ahead of any quoted...
	IncludeSignature *bool `json:"include_signature,omitzero"`
}
```

UpdateDraftParams holds input parameters for [Client.UpdateDraft] (GMAIL_UPDATE_DRAFT).

**Campos:**

- `CC` (`[]string`) — tag ``json:"cc,omitzero"``: CC: Carbon Copy (CC) recipients' email addresses.
- `BCC` (`[]string`) — tag ``json:"bcc,omitzero"``: BCC: Blind Carbon Copy (BCC) recipients' email addresses.
- `Body` (`string`) — tag ``json:"body,omitzero"``: Body: Email body content (plain text or HTML); is_html must be True if HTML.
- `IsHTML` (`*bool`) — tag ``json:"is_html,omitzero"``: IsHTML: Set to True if body is already formatted HTML.
- `Subject` (`string`) — tag ``json:"subject,omitzero"``: Subject: Email subject line.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: User's email address or 'me' for the authenticated user.
- `DraftID` (`string`) — tag ``json:"draft_id"``: DraftID: The ID of the draft to update.
- `ThreadID` (`string`) — tag ``json:"thread_id,omitzero"``: ThreadID: ID of an existing Gmail thread.
- `Attachment` (`json.RawMessage`) — tag ``json:"attachment,omitzero"``: Attachment: File(s) to attach to the draft.
- `RecipientEmail` (`string`) — tag ``json:"recipient_email,omitzero"``: RecipientEmail: Primary recipient's email address.
- `ExtraRecipients` (`[]string`) — tag ``json:"extra_recipients,omitzero"``: ExtraRecipients: Additional 'To' recipients' email addresses.
- `IncludeSignature` (`*bool`) — tag ``json:"include_signature,omitzero"``: IncludeSignature: Append the sender's Gmail signature (the 'Send mail as' signature configured in Gmail settings) to the message body, ahead of any quoted...

#### `type UpdateIMAPSettingsParams` (struct)

```go
type UpdateIMAPSettingsParams struct {
	// Enabled: Whether IMAP is enabled for the account.
	Enabled *bool `json:"enabled,omitzero"`
	// UserID: The user's email address.
	UserID string `json:"user_id,omitzero"`
	// AutoExpunge: If this value is true, Gmail will immediately expunge a message when it is marked as deleted in IMAP.
	AutoExpunge *bool `json:"autoExpunge,omitzero"`
	// MaxFolderSize: An optional limit on the number of messages that an IMAP folder may contain.
	MaxFolderSize *int64 `json:"maxFolderSize,omitzero"`
	// ExpungeBehavior: The action that will be executed on a message when it is marked as deleted and expunged from the last visible IMAP folder.
	ExpungeBehavior string `json:"expungeBehavior,omitzero"`
}
```

UpdateIMAPSettingsParams holds input parameters for [Client.UpdateIMAPSettings] (GMAIL_UPDATE_IMAP_SETTINGS).

**Campos:**

- `Enabled` (`*bool`) — tag ``json:"enabled,omitzero"``: Enabled: Whether IMAP is enabled for the account.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user's email address.
- `AutoExpunge` (`*bool`) — tag ``json:"autoExpunge,omitzero"``: AutoExpunge: If this value is true, Gmail will immediately expunge a message when it is marked as deleted in IMAP.
- `MaxFolderSize` (`*int64`) — tag ``json:"maxFolderSize,omitzero"``: MaxFolderSize: An optional limit on the number of messages that an IMAP folder may contain.
- `ExpungeBehavior` (`string`) — tag ``json:"expungeBehavior,omitzero"``: ExpungeBehavior: The action that will be executed on a message when it is marked as deleted and expunged from the last visible IMAP folder.

#### `type UpdateLabelParams` (struct)

```go
type UpdateLabelParams struct {
	// ID: The ID of the label to update.
	ID string `json:"id"`
	// Name: The display name of the label.
	Name string `json:"name,omitzero"`
	// Color: Color settings for the label.
	Color json.RawMessage `json:"color,omitzero"`
	// UserID: The user's email address.
	UserID string `json:"userId,omitzero"`
	// LabelListVisibility: Visibility of the label in the label list (Gmail sidebar).
	LabelListVisibility string `json:"labelListVisibility,omitzero"`
	// MessageListVisibility: Visibility of messages with this label in the message list.
	MessageListVisibility string `json:"messageListVisibility,omitzero"`
}
```

UpdateLabelParams holds input parameters for [Client.UpdateLabel] (GMAIL_UPDATE_LABEL).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The ID of the label to update.
- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: The display name of the label.
- `Color` (`json.RawMessage`) — tag ``json:"color,omitzero"``: Color: Color settings for the label.
- `UserID` (`string`) — tag ``json:"userId,omitzero"``: UserID: The user's email address.
- `LabelListVisibility` (`string`) — tag ``json:"labelListVisibility,omitzero"``: LabelListVisibility: Visibility of the label in the label list (Gmail sidebar).
- `MessageListVisibility` (`string`) — tag ``json:"messageListVisibility,omitzero"``: MessageListVisibility: Visibility of messages with this label in the message list.

#### `type UpdateLanguageSettingsParams` (struct)

```go
type UpdateLanguageSettingsParams struct {
	// UserID: The email address of the Gmail user whose language settings are to be updated, or the special value 'me' to indicate the currently...
	UserID string `json:"user_id,omitzero"`
	// DisplayLanguage: The language to display Gmail in, formatted as an RFC 3066 Language Tag (e.g., 'en-GB' for British English, 'fr' for French, 'ja' for...
	DisplayLanguage string `json:"display_language"`
}
```

UpdateLanguageSettingsParams holds input parameters for [Client.UpdateLanguageSettings] (GMAIL_UPDATE_LANGUAGE_SETTINGS).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The email address of the Gmail user whose language settings are to be updated, or the special value 'me' to indicate the currently...
- `DisplayLanguage` (`string`) — tag ``json:"display_language"``: DisplayLanguage: The language to display Gmail in, formatted as an RFC 3066 Language Tag (e.g., 'en-GB' for British English, 'fr' for French, 'ja' for...

#### `type UpdatePOPSettingsParams` (struct)

```go
type UpdatePOPSettingsParams struct {
	// UserID: The user's email address.
	UserID string `json:"user_id,omitzero"`
	// Disposition: The action that will be executed on a message after it has been fetched via POP.
	Disposition string `json:"disposition,omitzero"`
	// AccessWindow: The range of messages which are accessible via POP.
	AccessWindow string `json:"access_window,omitzero"`
}
```

UpdatePOPSettingsParams holds input parameters for [Client.UpdatePOPSettings] (GMAIL_UPDATE_POP_SETTINGS).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user's email address.
- `Disposition` (`string`) — tag ``json:"disposition,omitzero"``: Disposition: The action that will be executed on a message after it has been fetched via POP.
- `AccessWindow` (`string`) — tag ``json:"access_window,omitzero"``: AccessWindow: The range of messages which are accessible via POP.

#### `type UpdateSendAsParams` (struct)

```go
type UpdateSendAsParams struct {
	// UserID: The email address of the Gmail user whose send-as alias to update, or the special value 'me' to indicate the authenticated user.
	UserID string `json:"user_id,omitzero"`
	// SMTPMSA: SMTP relay configuration for the send-as alias.
	SMTPMSA json.RawMessage `json:"smtp_msa,omitzero"`
	// Signature: Optional HTML signature for messages composed with this alias in Gmail web UI.
	Signature string `json:"signature,omitzero"`
	// IsDefault: Set to true to make this the default 'From:' address for composing messages and vacation auto-replies.
	IsDefault *bool `json:"is_default,omitzero"`
	// DisplayName: Name to appear in 'From:' header.
	DisplayName string `json:"display_name,omitzero"`
	// SendAsEmail: The send-as alias email address to update.
	SendAsEmail string `json:"send_as_email"`
	// TreatAsAlias: Whether Gmail treats this address as an alias for the user's primary email.
	TreatAsAlias *bool `json:"treat_as_alias,omitzero"`
	// ReplyToAddress: Optional email address for 'Reply-To:' header.
	ReplyToAddress string `json:"reply_to_address,omitzero"`
}
```

UpdateSendAsParams holds input parameters for [Client.UpdateSendAs] (GMAIL_UPDATE_SEND_AS).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The email address of the Gmail user whose send-as alias to update, or the special value 'me' to indicate the authenticated user.
- `SMTPMSA` (`json.RawMessage`) — tag ``json:"smtp_msa,omitzero"``: SMTPMSA: SMTP relay configuration for the send-as alias.
- `Signature` (`string`) — tag ``json:"signature,omitzero"``: Signature: Optional HTML signature for messages composed with this alias in Gmail web UI.
- `IsDefault` (`*bool`) — tag ``json:"is_default,omitzero"``: IsDefault: Set to true to make this the default 'From:' address for composing messages and vacation auto-replies.
- `DisplayName` (`string`) — tag ``json:"display_name,omitzero"``: DisplayName: Name to appear in 'From:' header.
- `SendAsEmail` (`string`) — tag ``json:"send_as_email"``: SendAsEmail: The send-as alias email address to update.
- `TreatAsAlias` (`*bool`) — tag ``json:"treat_as_alias,omitzero"``: TreatAsAlias: Whether Gmail treats this address as an alias for the user's primary email.
- `ReplyToAddress` (`string`) — tag ``json:"reply_to_address,omitzero"``: ReplyToAddress: Optional email address for 'Reply-To:' header.

#### `type UpdateVacationSettingsParams` (struct)

```go
type UpdateVacationSettingsParams struct {
	// UserID: The user's email address.
	UserID string `json:"userId,omitzero"`
	// EndTime: An optional end time for sending auto-replies (epoch ms).
	EndTime string `json:"endTime,omitzero"`
	// StartTime: An optional start time for sending auto-replies (epoch ms).
	StartTime string `json:"startTime,omitzero"`
	// EnableAutoReply: Flag that controls whether Gmail automatically replies to messages.
	EnableAutoReply *bool `json:"enableAutoReply,omitzero"`
	// ResponseSubject: Optional text to prepend to the subject line in vacation responses.
	ResponseSubject string `json:"responseSubject,omitzero"`
	// ResponseBodyHTML: Response body in HTML format.
	ResponseBodyHTML string `json:"responseBodyHtml,omitzero"`
	// RestrictToDomain: Flag that determines whether responses are sent to recipients who are outside of the user's domain.
	RestrictToDomain *bool `json:"restrictToDomain,omitzero"`
	// RestrictToContacts: Flag that determines whether responses are sent to recipients who are not in the user's list of contacts.
	RestrictToContacts *bool `json:"restrictToContacts,omitzero"`
	// ResponseBodyPlainText: Response body in plain text format.
	ResponseBodyPlainText string `json:"responseBodyPlainText,omitzero"`
}
```

UpdateVacationSettingsParams holds input parameters for [Client.UpdateVacationSettings] (GMAIL_UPDATE_VACATION_SETTINGS).

**Campos:**

- `UserID` (`string`) — tag ``json:"userId,omitzero"``: UserID: The user's email address.
- `EndTime` (`string`) — tag ``json:"endTime,omitzero"``: EndTime: An optional end time for sending auto-replies (epoch ms).
- `StartTime` (`string`) — tag ``json:"startTime,omitzero"``: StartTime: An optional start time for sending auto-replies (epoch ms).
- `EnableAutoReply` (`*bool`) — tag ``json:"enableAutoReply,omitzero"``: EnableAutoReply: Flag that controls whether Gmail automatically replies to messages.
- `ResponseSubject` (`string`) — tag ``json:"responseSubject,omitzero"``: ResponseSubject: Optional text to prepend to the subject line in vacation responses.
- `ResponseBodyHTML` (`string`) — tag ``json:"responseBodyHtml,omitzero"``: ResponseBodyHTML: Response body in HTML format.
- `RestrictToDomain` (`*bool`) — tag ``json:"restrictToDomain,omitzero"``: RestrictToDomain: Flag that determines whether responses are sent to recipients who are outside of the user's domain.
- `RestrictToContacts` (`*bool`) — tag ``json:"restrictToContacts,omitzero"``: RestrictToContacts: Flag that determines whether responses are sent to recipients who are not in the user's list of contacts.
- `ResponseBodyPlainText` (`string`) — tag ``json:"responseBodyPlainText,omitzero"``: ResponseBodyPlainText: Response body in plain text format.

#### `type WhoAmIParams` (struct)

```go
type WhoAmIParams struct {
}
```

WhoAmIParams holds input parameters for [Client.WhoAmI] (GMAIL_WHO_AM_I).

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/gmail/examples/audit-filters"
```

Command audit-filters lists all active Gmail filters and forwarding
addresses in the connected account for security auditing.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/gmail/examples/download-pdfs"
```

Command download-pdfs searches Gmail for messages with PDF attachments and
downloads a specified attachment using Client.DownloadAttachment.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/gmail/examples/draft-reply"
```

Command draft-reply fetches a Gmail thread and creates a reply draft ready
for human review when COMPOSIO_CONFIRM_WRITE=yes.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/gmail/examples/triage-inbox"
```

Command triage-inbox searches unread emails from the last 7 days and
optionally applies a Gmail label in batch when COMPOSIO_CONFIRM_WRITE=yes.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/gmail/examples/vacation-mode"
```

Command vacation-mode inspects the current Gmail out-of-office responder and
optionally enables it with explicit dates when COMPOSIO_CONFIRM_WRITE=yes.

