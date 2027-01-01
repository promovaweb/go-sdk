package gmail

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// Tool slug constants for the Gmail toolkit.
const (
	// SlugBatchDeleteMessages is the Composio tool slug for Batch delete Gmail messages.
	SlugBatchDeleteMessages = "GMAIL_BATCH_DELETE_MESSAGES"
	// SlugBatchModifyMessages is the Composio tool slug for Batch modify Gmail messages.
	SlugBatchModifyMessages = "GMAIL_BATCH_MODIFY_MESSAGES"
	// SlugCreateDraft is the Composio tool slug for Create email draft.
	SlugCreateDraft = "GMAIL_CREATE_EMAIL_DRAFT"
	// SlugCreateFilter is the Composio tool slug for Create Gmail filter.
	SlugCreateFilter = "GMAIL_CREATE_FILTER"
	// SlugCreateLabel is the Composio tool slug for Create label.
	SlugCreateLabel = "GMAIL_CREATE_LABEL"
	// SlugDeleteDraft is the Composio tool slug for Delete Draft.
	SlugDeleteDraft = "GMAIL_DELETE_DRAFT"
	// SlugDeleteFilter is the Composio tool slug for Delete Gmail filter.
	SlugDeleteFilter = "GMAIL_DELETE_FILTER"
	// SlugDeleteLabel is the Composio tool slug for Delete label from account (permanent).
	SlugDeleteLabel = "GMAIL_DELETE_LABEL"
	// SlugDeleteMessage is the Composio tool slug for Delete message.
	SlugDeleteMessage = "GMAIL_DELETE_MESSAGE"
	// SlugDeleteThread is the Composio tool slug for Delete thread.
	SlugDeleteThread = "GMAIL_DELETE_THREAD"
	// SlugFetchEmails is the Composio tool slug for Fetch emails.
	SlugFetchEmails = "GMAIL_FETCH_EMAILS"
	// SlugForwardMessage is the Composio tool slug for Forward email message.
	SlugForwardMessage = "GMAIL_FORWARD_MESSAGE"
	// SlugGetAttachment is the Composio tool slug for Get Gmail attachment.
	SlugGetAttachment = "GMAIL_GET_ATTACHMENT"
	// SlugGetAutoForwarding is the Composio tool slug for Get Auto-Forwarding Settings.
	SlugGetAutoForwarding = "GMAIL_GET_AUTO_FORWARDING"
	// SlugGetContacts is the Composio tool slug for Get contacts.
	SlugGetContacts = "GMAIL_GET_CONTACTS"
	// SlugGetDraft is the Composio tool slug for Get Draft.
	SlugGetDraft = "GMAIL_GET_DRAFT"
	// SlugGetFilter is the Composio tool slug for Get Gmail filter.
	SlugGetFilter = "GMAIL_GET_FILTER"
	// SlugGetIMAPSettings is the Composio tool slug for Get IMAP Settings.
	SlugGetIMAPSettings = "GMAIL_SETTINGS_GET_IMAP"
	// SlugGetLabel is the Composio tool slug for Get label details.
	SlugGetLabel = "GMAIL_GET_LABEL"
	// SlugGetLanguageSettings is the Composio tool slug for Get Language Settings.
	SlugGetLanguageSettings = "GMAIL_GET_LANGUAGE_SETTINGS"
	// SlugGetMessage is the Composio tool slug for Fetch message by message ID.
	SlugGetMessage = "GMAIL_FETCH_MESSAGE_BY_MESSAGE_ID"
	// SlugGetPOPSettings is the Composio tool slug for Get POP settings.
	SlugGetPOPSettings = "GMAIL_SETTINGS_GET_POP"
	// SlugGetPeople is the Composio tool slug for Get People.
	SlugGetPeople = "GMAIL_GET_PEOPLE"
	// SlugGetProfile is the Composio tool slug for Get Profile.
	SlugGetProfile = "GMAIL_GET_PROFILE"
	// SlugGetSendAs is the Composio tool slug for Get send-as alias.
	SlugGetSendAs = "GMAIL_SETTINGS_SEND_AS_GET"
	// SlugGetThread is the Composio tool slug for Fetch Message by Thread ID.
	SlugGetThread = "GMAIL_FETCH_MESSAGE_BY_THREAD_ID"
	// SlugGetVacationSettings is the Composio tool slug for Get Vacation Settings.
	SlugGetVacationSettings = "GMAIL_GET_VACATION_SETTINGS"
	// SlugImportMessage is the Composio tool slug for Import message.
	SlugImportMessage = "GMAIL_IMPORT_MESSAGE"
	// SlugInsertMessage is the Composio tool slug for Insert message into mailbox.
	SlugInsertMessage = "GMAIL_INSERT_MESSAGE"
	// SlugListCSEIdentities is the Composio tool slug for List CSE identities.
	SlugListCSEIdentities = "GMAIL_LIST_CSE_IDENTITIES"
	// SlugListCSEKeypairs is the Composio tool slug for List CSE key pairs.
	SlugListCSEKeypairs = "GMAIL_LIST_CSE_KEYPAIRS"
	// SlugListDrafts is the Composio tool slug for List Drafts.
	SlugListDrafts = "GMAIL_LIST_DRAFTS"
	// SlugListFilters is the Composio tool slug for List Gmail filters.
	SlugListFilters = "GMAIL_LIST_FILTERS"
	// SlugListForwardingAddresses is the Composio tool slug for List forwarding addresses.
	SlugListForwardingAddresses = "GMAIL_LIST_FORWARDING_ADDRESSES"
	// SlugListHistory is the Composio tool slug for List Gmail history.
	SlugListHistory = "GMAIL_LIST_HISTORY"
	// SlugListLabels is the Composio tool slug for List Gmail labels.
	SlugListLabels = "GMAIL_LIST_LABELS"
	// SlugListMessages is the Composio tool slug for List Gmail messages (Deprecated).
	SlugListMessages = "GMAIL_LIST_MESSAGES"
	// SlugListSMIMEInfo is the Composio tool slug for List S/MIME configs.
	SlugListSMIMEInfo = "GMAIL_LIST_SMIME_INFO"
	// SlugListSendAs is the Composio tool slug for List send-as aliases.
	SlugListSendAs = "GMAIL_LIST_SEND_AS"
	// SlugListThreads is the Composio tool slug for List threads.
	SlugListThreads = "GMAIL_LIST_THREADS"
	// SlugModifyMessageLabels is the Composio tool slug for Modify email labels.
	SlugModifyMessageLabels = "GMAIL_ADD_LABEL_TO_EMAIL"
	// SlugModifyThreadLabels is the Composio tool slug for Modify thread labels.
	SlugModifyThreadLabels = "GMAIL_MODIFY_THREAD_LABELS"
	// SlugMoveThreadToTrash is the Composio tool slug for Trash thread.
	SlugMoveThreadToTrash = "GMAIL_MOVE_THREAD_TO_TRASH"
	// SlugMoveToTrash is the Composio tool slug for Move to Trash.
	SlugMoveToTrash = "GMAIL_MOVE_TO_TRASH"
	// SlugPatchLabel is the Composio tool slug for Patch Label.
	SlugPatchLabel = "GMAIL_PATCH_LABEL"
	// SlugPatchSendAs is the Composio tool slug for Patch send-as alias.
	SlugPatchSendAs = "GMAIL_PATCH_SEND_AS"
	// SlugRemoveLabel is the Composio tool slug for Remove label (Deprecated).
	SlugRemoveLabel = "GMAIL_REMOVE_LABEL"
	// SlugReplyToThread is the Composio tool slug for Reply to email thread.
	SlugReplyToThread = "GMAIL_REPLY_TO_THREAD"
	// SlugSearchPeople is the Composio tool slug for Search People.
	SlugSearchPeople = "GMAIL_SEARCH_PEOPLE"
	// SlugSendDraft is the Composio tool slug for Send Draft.
	SlugSendDraft = "GMAIL_SEND_DRAFT"
	// SlugSendEmail is the Composio tool slug for Send Email.
	SlugSendEmail = "GMAIL_SEND_EMAIL"
	// SlugStopWatch is the Composio tool slug for Stop watch notifications.
	SlugStopWatch = "GMAIL_STOP_WATCH"
	// SlugUntrashMessage is the Composio tool slug for Untrash Message.
	SlugUntrashMessage = "GMAIL_UNTRASH_MESSAGE"
	// SlugUntrashThread is the Composio tool slug for Untrash thread.
	SlugUntrashThread = "GMAIL_UNTRASH_THREAD"
	// SlugUpdateContact is the Composio tool slug for Update Google Contact.
	SlugUpdateContact = "GMAIL_UPDATE_CONTACT"
	// SlugUpdateDraft is the Composio tool slug for Update draft.
	SlugUpdateDraft = "GMAIL_UPDATE_DRAFT"
	// SlugUpdateIMAPSettings is the Composio tool slug for Update IMAP settings.
	SlugUpdateIMAPSettings = "GMAIL_UPDATE_IMAP_SETTINGS"
	// SlugUpdateLabel is the Composio tool slug for Update Label.
	SlugUpdateLabel = "GMAIL_UPDATE_LABEL"
	// SlugUpdateLanguageSettings is the Composio tool slug for Update Language Settings.
	SlugUpdateLanguageSettings = "GMAIL_UPDATE_LANGUAGE_SETTINGS"
	// SlugUpdatePOPSettings is the Composio tool slug for Update POP settings.
	SlugUpdatePOPSettings = "GMAIL_UPDATE_POP_SETTINGS"
	// SlugUpdateSendAs is the Composio tool slug for Update send-as alias.
	SlugUpdateSendAs = "GMAIL_UPDATE_SEND_AS"
	// SlugUpdateVacationSettings is the Composio tool slug for Update Vacation Settings.
	SlugUpdateVacationSettings = "GMAIL_UPDATE_VACATION_SETTINGS"
	// SlugWhoAmI is the Composio tool slug for Who Am I.
	SlugWhoAmI = "GMAIL_WHO_AM_I"
)

// BatchDeleteMessagesParams holds input parameters for [Client.BatchDeleteMessages] (GMAIL_BATCH_DELETE_MESSAGES).
type BatchDeleteMessagesParams struct {
	// UserID: User's email address or 'me' for the authenticated user.
	UserID string `json:"userId,omitzero"`
	// MessageIDs: List of Gmail message IDs to delete.
	MessageIDs []string `json:"messageIds"`
}

// BatchDeleteMessages executes GMAIL_BATCH_DELETE_MESSAGES (Batch delete Gmail messages).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) BatchDeleteMessages(ctx context.Context, in BatchDeleteMessagesParams) (ToolResult, *composio.Response, error) {
	if len(in.MessageIDs) == 0 {
		return ToolResult{}, nil, errors.New("gmail: messageIds is required")
	}
	return c.execute(ctx, SlugBatchDeleteMessages, in)
}

// BatchModifyMessagesParams holds input parameters for [Client.BatchModifyMessages] (GMAIL_BATCH_MODIFY_MESSAGES).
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

// BatchModifyMessages executes GMAIL_BATCH_MODIFY_MESSAGES (Batch modify Gmail messages).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) BatchModifyMessages(ctx context.Context, in BatchModifyMessagesParams) (ToolResult, *composio.Response, error) {
	if len(in.MessageIDs) == 0 {
		return ToolResult{}, nil, errors.New("gmail: messageIds is required")
	}
	return c.execute(ctx, SlugBatchModifyMessages, in)
}

// CreateDraftParams holds input parameters for [Client.CreateDraft] (GMAIL_CREATE_EMAIL_DRAFT).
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

// CreateDraft executes GMAIL_CREATE_EMAIL_DRAFT (Create email draft).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateDraft(ctx context.Context, in CreateDraftParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugCreateDraft, in)
}

// CreateFilterParams holds input parameters for [Client.CreateFilter] (GMAIL_CREATE_FILTER).
type CreateFilterParams struct {
	// Action: REQUIRED. Action that the filter will perform on messages matching the criteria. At least one action field must be specified.
	Action json.RawMessage `json:"action"`
	// UserID: The user's email address or the special value 'me' to indicate the authenticated user for whom the filter will be created.
	UserID string `json:"user_id,omitzero"`
	// Criteria: REQUIRED. Message matching criteria that determines which messages the filter will apply to. At least one criteria field must be specified.
	Criteria json.RawMessage `json:"criteria"`
}

// CreateFilter executes GMAIL_CREATE_FILTER (Create Gmail filter).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateFilter(ctx context.Context, in CreateFilterParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.Action); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("gmail: action is required")
	}
	if raw := bytes.TrimSpace(in.Criteria); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("gmail: criteria is required")
	}
	return c.execute(ctx, SlugCreateFilter, in)
}

// CreateLabelParams holds input parameters for [Client.CreateLabel] (GMAIL_CREATE_LABEL).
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

// CreateLabel executes GMAIL_CREATE_LABEL (Create label).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateLabel(ctx context.Context, in CreateLabelParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.LabelName) == "" {
		return ToolResult{}, nil, errors.New("gmail: label_name is required")
	}
	return c.execute(ctx, SlugCreateLabel, in)
}

// DeleteDraftParams holds input parameters for [Client.DeleteDraft] (GMAIL_DELETE_DRAFT).
type DeleteDraftParams struct {
	// UserID: User's email address or 'me' for the authenticated user; 'me' is recommended.
	UserID string `json:"user_id,omitzero"`
	// DraftID: Immutable ID of the draft to delete.
	DraftID string `json:"draft_id"`
}

// DeleteDraft executes GMAIL_DELETE_DRAFT (Delete Draft).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteDraft(ctx context.Context, in DeleteDraftParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DraftID) == "" {
		return ToolResult{}, nil, errors.New("gmail: draft_id is required")
	}
	return c.execute(ctx, SlugDeleteDraft, in)
}

// DeleteFilterParams holds input parameters for [Client.DeleteFilter] (GMAIL_DELETE_FILTER).
type DeleteFilterParams struct {
	// UserID: User's email address or 'me' for the authenticated user.
	UserID string `json:"user_id,omitzero"`
	// FilterID: The ID of the filter to be deleted.
	FilterID string `json:"filter_id"`
}

// DeleteFilter executes GMAIL_DELETE_FILTER (Delete Gmail filter).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteFilter(ctx context.Context, in DeleteFilterParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FilterID) == "" {
		return ToolResult{}, nil, errors.New("gmail: filter_id is required")
	}
	return c.execute(ctx, SlugDeleteFilter, in)
}

// DeleteLabelParams holds input parameters for [Client.DeleteLabel] (GMAIL_DELETE_LABEL).
type DeleteLabelParams struct {
	// UserID: User's email address or 'me' for the authenticated user.
	UserID string `json:"user_id,omitzero"`
	// LabelID: ID of the user-created label to be permanently DELETED from the account.
	LabelID string `json:"label_id"`
}

// DeleteLabel executes GMAIL_DELETE_LABEL (Delete label from account (permanent)).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteLabel(ctx context.Context, in DeleteLabelParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.LabelID) == "" {
		return ToolResult{}, nil, errors.New("gmail: label_id is required")
	}
	return c.execute(ctx, SlugDeleteLabel, in)
}

// DeleteMessageParams holds input parameters for [Client.DeleteMessage] (GMAIL_DELETE_MESSAGE).
type DeleteMessageParams struct {
	// UserID: User's email address.
	UserID string `json:"user_id,omitzero"`
	// MessageID: Identifier of the email message to delete.
	MessageID string `json:"message_id"`
}

// DeleteMessage executes GMAIL_DELETE_MESSAGE (Delete message).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteMessage(ctx context.Context, in DeleteMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.MessageID) == "" {
		return ToolResult{}, nil, errors.New("gmail: message_id is required")
	}
	return c.execute(ctx, SlugDeleteMessage, in)
}

// DeleteThreadParams holds input parameters for [Client.DeleteThread] (GMAIL_DELETE_THREAD).
type DeleteThreadParams struct {
	// ID: ID of the Thread to delete.
	ID string `json:"id"`
	// UserID: User's email address.
	UserID string `json:"user_id,omitzero"`
}

// DeleteThread executes GMAIL_DELETE_THREAD (Delete thread).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteThread(ctx context.Context, in DeleteThreadParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("gmail: id is required")
	}
	return c.execute(ctx, SlugDeleteThread, in)
}

// FetchEmailsParams holds input parameters for [Client.FetchEmails] (GMAIL_FETCH_EMAILS).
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

// FetchEmails executes GMAIL_FETCH_EMAILS (Fetch emails).
func (c *Client) FetchEmails(ctx context.Context, in FetchEmailsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugFetchEmails, in)
}

// ForwardMessageParams holds input parameters for [Client.ForwardMessage] (GMAIL_FORWARD_MESSAGE).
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

// ForwardMessage executes GMAIL_FORWARD_MESSAGE (Forward email message).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) ForwardMessage(ctx context.Context, in ForwardMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.MessageID) == "" {
		return ToolResult{}, nil, errors.New("gmail: message_id is required")
	}
	if len(in.Recipients) == 0 {
		return ToolResult{}, nil, errors.New("gmail: recipients is required")
	}
	return c.execute(ctx, SlugForwardMessage, in)
}

// GetAttachmentParams holds input parameters for [Client.GetAttachment] (GMAIL_GET_ATTACHMENT).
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

// GetAttachment executes GMAIL_GET_ATTACHMENT (Get Gmail attachment).
func (c *Client) GetAttachment(ctx context.Context, in GetAttachmentParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.FileName) == "" {
		return ToolResult{}, nil, errors.New("gmail: file_name is required")
	}
	if strings.TrimSpace(in.MessageID) == "" {
		return ToolResult{}, nil, errors.New("gmail: message_id is required")
	}
	if strings.TrimSpace(in.AttachmentID) == "" {
		return ToolResult{}, nil, errors.New("gmail: attachment_id is required")
	}
	return c.execute(ctx, SlugGetAttachment, in)
}

// GetAutoForwardingParams holds input parameters for [Client.GetAutoForwarding] (GMAIL_GET_AUTO_FORWARDING).
type GetAutoForwardingParams struct {
	// UserID: The user's email address.
	UserID string `json:"user_id,omitzero"`
}

// GetAutoForwarding executes GMAIL_GET_AUTO_FORWARDING (Get Auto-Forwarding Settings).
func (c *Client) GetAutoForwarding(ctx context.Context, in GetAutoForwardingParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetAutoForwarding, in)
}

// GetContactsParams holds input parameters for [Client.GetContacts] (GMAIL_GET_CONTACTS).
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

// GetContacts executes GMAIL_GET_CONTACTS (Get contacts).
func (c *Client) GetContacts(ctx context.Context, in GetContactsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetContacts, in)
}

// GetDraftParams holds input parameters for [Client.GetDraft] (GMAIL_GET_DRAFT).
type GetDraftParams struct {
	// Format: Format for the draft message: 'minimal' (ID/labels only), 'full' (complete data with parsed payload), 'raw' (base64url-encoded RFC 2822...
	Format string `json:"format,omitzero"`
	// UserID: The user's email address.
	UserID string `json:"user_id,omitzero"`
	// DraftID: The ID of the draft to retrieve.
	DraftID string `json:"draft_id"`
}

// GetDraft executes GMAIL_GET_DRAFT (Get Draft).
func (c *Client) GetDraft(ctx context.Context, in GetDraftParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DraftID) == "" {
		return ToolResult{}, nil, errors.New("gmail: draft_id is required")
	}
	return c.execute(ctx, SlugGetDraft, in)
}

// GetFilterParams holds input parameters for [Client.GetFilter] (GMAIL_GET_FILTER).
type GetFilterParams struct {
	// ID: The ID of the filter to be fetched.
	ID string `json:"id"`
	// UserID: The user's email address or the special value 'me' to indicate the authenticated user.
	UserID string `json:"user_id,omitzero"`
}

// GetFilter executes GMAIL_GET_FILTER (Get Gmail filter).
func (c *Client) GetFilter(ctx context.Context, in GetFilterParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("gmail: id is required")
	}
	return c.execute(ctx, SlugGetFilter, in)
}

// GetIMAPSettingsParams holds input parameters for [Client.GetIMAPSettings] (GMAIL_SETTINGS_GET_IMAP).
type GetIMAPSettingsParams struct {
	// UserID: The user's email address or the special value 'me' to indicate the authenticated user.
	UserID string `json:"user_id,omitzero"`
}

// GetIMAPSettings executes GMAIL_SETTINGS_GET_IMAP (Get IMAP Settings).
func (c *Client) GetIMAPSettings(ctx context.Context, in GetIMAPSettingsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetIMAPSettings, in)
}

// GetLabelParams holds input parameters for [Client.GetLabel] (GMAIL_GET_LABEL).
type GetLabelParams struct {
	// ID: The ID of the label to retrieve.
	ID string `json:"id"`
	// UserID: The user's email address.
	UserID string `json:"user_id,omitzero"`
}

// GetLabel executes GMAIL_GET_LABEL (Get label details).
func (c *Client) GetLabel(ctx context.Context, in GetLabelParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("gmail: id is required")
	}
	return c.execute(ctx, SlugGetLabel, in)
}

// GetLanguageSettingsParams holds input parameters for [Client.GetLanguageSettings] (GMAIL_GET_LANGUAGE_SETTINGS).
type GetLanguageSettingsParams struct {
	// UserID: The email address of the Gmail user whose language settings are to be retrieved, or the special value 'me' to indicate the currently...
	UserID string `json:"user_id,omitzero"`
}

// GetLanguageSettings executes GMAIL_GET_LANGUAGE_SETTINGS (Get Language Settings).
func (c *Client) GetLanguageSettings(ctx context.Context, in GetLanguageSettingsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetLanguageSettings, in)
}

// GetMessageParams holds input parameters for [Client.GetMessage] (GMAIL_FETCH_MESSAGE_BY_MESSAGE_ID).
type GetMessageParams struct {
	// Format: Format for message content.
	Format string `json:"format,omitzero"`
	// UserID: User's email address or 'me' for the authenticated user.
	UserID string `json:"user_id,omitzero"`
	// MessageID: The Gmail API message ID (hexadecimal string, typically 15-16 characters like '19b11732c1b578fd').
	MessageID string `json:"message_id"`
}

// GetMessage executes GMAIL_FETCH_MESSAGE_BY_MESSAGE_ID (Fetch message by message ID).
func (c *Client) GetMessage(ctx context.Context, in GetMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.MessageID) == "" {
		return ToolResult{}, nil, errors.New("gmail: message_id is required")
	}
	return c.execute(ctx, SlugGetMessage, in)
}

// GetPOPSettingsParams holds input parameters for [Client.GetPOPSettings] (GMAIL_SETTINGS_GET_POP).
type GetPOPSettingsParams struct {
	// UserID: The user's email address.
	UserID string `json:"user_id,omitzero"`
}

// GetPOPSettings executes GMAIL_SETTINGS_GET_POP (Get POP settings).
func (c *Client) GetPOPSettings(ctx context.Context, in GetPOPSettingsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetPOPSettings, in)
}

// GetPeopleParams holds input parameters for [Client.GetPeople] (GMAIL_GET_PEOPLE).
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

// GetPeople executes GMAIL_GET_PEOPLE (Get People).
func (c *Client) GetPeople(ctx context.Context, in GetPeopleParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetPeople, in)
}

// GetProfileParams holds input parameters for [Client.GetProfile] (GMAIL_GET_PROFILE).
type GetProfileParams struct {
	// UserID: The email address of the Gmail user whose profile is to be retrieved, or the special value 'me' to indicate the currently authenticated...
	UserID string `json:"user_id,omitzero"`
}

// GetProfile executes GMAIL_GET_PROFILE (Get Profile).
func (c *Client) GetProfile(ctx context.Context, in GetProfileParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetProfile, in)
}

// GetSendAsParams holds input parameters for [Client.GetSendAs] (GMAIL_SETTINGS_SEND_AS_GET).
type GetSendAsParams struct {
	// UserID: The email address of the Gmail user whose send-as alias to retrieve, or the special value 'me' to indicate the authenticated user.
	UserID string `json:"user_id,omitzero"`
	// SendAsEmail: The send-as alias email address to retrieve.
	SendAsEmail string `json:"send_as_email"`
}

// GetSendAs executes GMAIL_SETTINGS_SEND_AS_GET (Get send-as alias).
func (c *Client) GetSendAs(ctx context.Context, in GetSendAsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SendAsEmail) == "" {
		return ToolResult{}, nil, errors.New("gmail: send_as_email is required")
	}
	return c.execute(ctx, SlugGetSendAs, in)
}

// GetThreadParams holds input parameters for [Client.GetThread] (GMAIL_FETCH_MESSAGE_BY_THREAD_ID).
type GetThreadParams struct {
	// UserID: The email address of the user.
	UserID string `json:"user_id,omitzero"`
	// ThreadID: Hexadecimal thread ID from Gmail API (e.g., '19bf77729bcb3a44').
	ThreadID string `json:"thread_id"`
	// PageToken: Opaque page token for fetching a specific page of messages if results are paginated.
	PageToken string `json:"page_token,omitzero"`
}

// GetThread executes GMAIL_FETCH_MESSAGE_BY_THREAD_ID (Fetch Message by Thread ID).
func (c *Client) GetThread(ctx context.Context, in GetThreadParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ThreadID) == "" {
		return ToolResult{}, nil, errors.New("gmail: thread_id is required")
	}
	return c.execute(ctx, SlugGetThread, in)
}

// GetVacationSettingsParams holds input parameters for [Client.GetVacationSettings] (GMAIL_GET_VACATION_SETTINGS).
type GetVacationSettingsParams struct {
	// UserID: The email address of the Gmail user whose vacation settings are to be retrieved, or the special value 'me' to indicate the currently...
	UserID string `json:"user_id,omitzero"`
}

// GetVacationSettings executes GMAIL_GET_VACATION_SETTINGS (Get Vacation Settings).
func (c *Client) GetVacationSettings(ctx context.Context, in GetVacationSettingsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetVacationSettings, in)
}

// ImportMessageParams holds input parameters for [Client.ImportMessage] (GMAIL_IMPORT_MESSAGE).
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

// ImportMessage executes GMAIL_IMPORT_MESSAGE (Import message).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) ImportMessage(ctx context.Context, in ImportMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Raw) == "" {
		return ToolResult{}, nil, errors.New("gmail: raw is required")
	}
	return c.execute(ctx, SlugImportMessage, in)
}

// InsertMessageParams holds input parameters for [Client.InsertMessage] (GMAIL_INSERT_MESSAGE).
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

// InsertMessage executes GMAIL_INSERT_MESSAGE (Insert message into mailbox).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) InsertMessage(ctx context.Context, in InsertMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Raw) == "" {
		return ToolResult{}, nil, errors.New("gmail: raw is required")
	}
	return c.execute(ctx, SlugInsertMessage, in)
}

// ListCSEIdentitiesParams holds input parameters for [Client.ListCSEIdentities] (GMAIL_LIST_CSE_IDENTITIES).
type ListCSEIdentitiesParams struct {
	// UserID: The requester's primary email address.
	UserID string `json:"user_id,omitzero"`
	// PageSize: The number of identities to return.
	PageSize *int64 `json:"page_size,omitzero"`
	// PageToken: Pagination token indicating which page of identities to return.
	PageToken string `json:"page_token,omitzero"`
}

// ListCSEIdentities executes GMAIL_LIST_CSE_IDENTITIES (List CSE identities).
func (c *Client) ListCSEIdentities(ctx context.Context, in ListCSEIdentitiesParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListCSEIdentities, in)
}

// ListCSEKeypairsParams holds input parameters for [Client.ListCSEKeypairs] (GMAIL_LIST_CSE_KEYPAIRS).
type ListCSEKeypairsParams struct {
	// UserID: The requester's primary email address.
	UserID string `json:"user_id,omitzero"`
	// PageSize: The number of key pairs to return per page.
	PageSize *int64 `json:"page_size,omitzero"`
	// PageToken: Pagination token indicating which page of key pairs to return.
	PageToken string `json:"page_token,omitzero"`
}

// ListCSEKeypairs executes GMAIL_LIST_CSE_KEYPAIRS (List CSE key pairs).
func (c *Client) ListCSEKeypairs(ctx context.Context, in ListCSEKeypairsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListCSEKeypairs, in)
}

// ListDraftsParams holds input parameters for [Client.ListDrafts] (GMAIL_LIST_DRAFTS).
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

// ListDrafts executes GMAIL_LIST_DRAFTS (List Drafts).
func (c *Client) ListDrafts(ctx context.Context, in ListDraftsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListDrafts, in)
}

// ListFiltersParams holds input parameters for [Client.ListFilters] (GMAIL_LIST_FILTERS).
type ListFiltersParams struct {
	// UserID: The user's email address or the special value 'me' to indicate the authenticated user whose filters will be retrieved.
	UserID string `json:"user_id,omitzero"`
}

// ListFilters executes GMAIL_LIST_FILTERS (List Gmail filters).
func (c *Client) ListFilters(ctx context.Context, in ListFiltersParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListFilters, in)
}

// ListForwardingAddressesParams holds input parameters for [Client.ListForwardingAddresses] (GMAIL_LIST_FORWARDING_ADDRESSES).
type ListForwardingAddressesParams struct {
	// UserID: The user's email address or the special value 'me' to indicate the authenticated user whose forwarding addresses will be retrieved.
	UserID string `json:"user_id,omitzero"`
}

// ListForwardingAddresses executes GMAIL_LIST_FORWARDING_ADDRESSES (List forwarding addresses).
func (c *Client) ListForwardingAddresses(ctx context.Context, in ListForwardingAddressesParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListForwardingAddresses, in)
}

// ListHistoryParams holds input parameters for [Client.ListHistory] (GMAIL_LIST_HISTORY).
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

// ListHistory executes GMAIL_LIST_HISTORY (List Gmail history).
func (c *Client) ListHistory(ctx context.Context, in ListHistoryParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.StartHistoryID) == "" {
		return ToolResult{}, nil, errors.New("gmail: start_history_id is required")
	}
	return c.execute(ctx, SlugListHistory, in)
}

// ListLabelsParams holds input parameters for [Client.ListLabels] (GMAIL_LIST_LABELS).
type ListLabelsParams struct {
	// UserID: Identifies the Gmail account (owner's email or 'me' for authenticated user) for which labels will be listed.
	UserID string `json:"user_id,omitzero"`
	// IncludeDetails: If true, fetches detailed info for each label including message/thread counts (messagesTotal, messagesUnread, threadsTotal, threadsUnread).
	IncludeDetails *bool `json:"include_details,omitzero"`
}

// ListLabels executes GMAIL_LIST_LABELS (List Gmail labels).
func (c *Client) ListLabels(ctx context.Context, in ListLabelsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListLabels, in)
}

// ListMessagesParams holds input parameters for [Client.ListMessages] (GMAIL_LIST_MESSAGES).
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

// ListMessages executes GMAIL_LIST_MESSAGES (List Gmail messages (Deprecated)).
//
// Deprecated: Marked deprecated in the Composio Gmail toolkit documentation. Prefer [Client.FetchEmails].
func (c *Client) ListMessages(ctx context.Context, in ListMessagesParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListMessages, in)
}

// ListSMIMEInfoParams holds input parameters for [Client.ListSMIMEInfo] (GMAIL_LIST_SMIME_INFO).
type ListSMIMEInfoParams struct {
	// UserID: The user's email address.
	UserID string `json:"user_id,omitzero"`
	// SendAsEmail: The email address that appears in the 'From:' header for mail sent using this alias.
	SendAsEmail string `json:"send_as_email"`
}

// ListSMIMEInfo executes GMAIL_LIST_SMIME_INFO (List S/MIME configs).
func (c *Client) ListSMIMEInfo(ctx context.Context, in ListSMIMEInfoParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SendAsEmail) == "" {
		return ToolResult{}, nil, errors.New("gmail: send_as_email is required")
	}
	return c.execute(ctx, SlugListSMIMEInfo, in)
}

// ListSendAsParams holds input parameters for [Client.ListSendAs] (GMAIL_LIST_SEND_AS).
type ListSendAsParams struct {
	// UserID: The user's email address or the special value 'me' to indicate the authenticated user whose send-as aliases will be retrieved.
	UserID string `json:"user_id,omitzero"`
}

// ListSendAs executes GMAIL_LIST_SEND_AS (List send-as aliases).
func (c *Client) ListSendAs(ctx context.Context, in ListSendAsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListSendAs, in)
}

// ListThreadsParams holds input parameters for [Client.ListThreads] (GMAIL_LIST_THREADS).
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

// ListThreads executes GMAIL_LIST_THREADS (List threads).
func (c *Client) ListThreads(ctx context.Context, in ListThreadsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListThreads, in)
}

// ModifyMessageLabelsParams holds input parameters for [Client.ModifyMessageLabels] (GMAIL_ADD_LABEL_TO_EMAIL).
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

// ModifyMessageLabels executes GMAIL_ADD_LABEL_TO_EMAIL (Modify email labels).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) ModifyMessageLabels(ctx context.Context, in ModifyMessageLabelsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.MessageID) == "" {
		return ToolResult{}, nil, errors.New("gmail: message_id is required")
	}
	return c.execute(ctx, SlugModifyMessageLabels, in)
}

// ModifyThreadLabelsParams holds input parameters for [Client.ModifyThreadLabels] (GMAIL_MODIFY_THREAD_LABELS).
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

// ModifyThreadLabels executes GMAIL_MODIFY_THREAD_LABELS (Modify thread labels).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) ModifyThreadLabels(ctx context.Context, in ModifyThreadLabelsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ThreadID) == "" {
		return ToolResult{}, nil, errors.New("gmail: thread_id is required")
	}
	return c.execute(ctx, SlugModifyThreadLabels, in)
}

// MoveThreadToTrashParams holds input parameters for [Client.MoveThreadToTrash] (GMAIL_MOVE_THREAD_TO_TRASH).
type MoveThreadToTrashParams struct {
	// UserID: The user's email address.
	UserID string `json:"user_id,omitzero"`
	// ThreadID: Required. The ID of the thread to trash. This moves all messages in the thread to trash.
	ThreadID string `json:"thread_id"`
}

// MoveThreadToTrash executes GMAIL_MOVE_THREAD_TO_TRASH (Trash thread).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) MoveThreadToTrash(ctx context.Context, in MoveThreadToTrashParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ThreadID) == "" {
		return ToolResult{}, nil, errors.New("gmail: thread_id is required")
	}
	return c.execute(ctx, SlugMoveThreadToTrash, in)
}

// MoveToTrashParams holds input parameters for [Client.MoveToTrash] (GMAIL_MOVE_TO_TRASH).
type MoveToTrashParams struct {
	// UserID: User's email address or 'me' for the authenticated user.
	UserID string `json:"user_id,omitzero"`
	// MessageID: Required. The unique identifier of the email message to move to trash. This is a hexadecimal string that can be obtained from listing or...
	MessageID string `json:"message_id"`
}

// MoveToTrash executes GMAIL_MOVE_TO_TRASH (Move to Trash).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) MoveToTrash(ctx context.Context, in MoveToTrashParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.MessageID) == "" {
		return ToolResult{}, nil, errors.New("gmail: message_id is required")
	}
	return c.execute(ctx, SlugMoveToTrash, in)
}

// PatchLabelParams holds input parameters for [Client.PatchLabel] (GMAIL_PATCH_LABEL).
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

// PatchLabel executes GMAIL_PATCH_LABEL (Patch Label).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) PatchLabel(ctx context.Context, in PatchLabelParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("gmail: id is required")
	}
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("gmail: userId is required")
	}
	return c.execute(ctx, SlugPatchLabel, in)
}

// PatchSendAsParams holds input parameters for [Client.PatchSendAs] (GMAIL_PATCH_SEND_AS).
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

// PatchSendAs executes GMAIL_PATCH_SEND_AS (Patch send-as alias).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) PatchSendAs(ctx context.Context, in PatchSendAsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SendAsEmail) == "" {
		return ToolResult{}, nil, errors.New("gmail: send_as_email is required")
	}
	return c.execute(ctx, SlugPatchSendAs, in)
}

// RemoveLabelParams holds input parameters for [Client.RemoveLabel] (GMAIL_REMOVE_LABEL).
type RemoveLabelParams struct {
	// UserID: User's email address or 'me' for the authenticated user.
	UserID string `json:"user_id,omitzero"`
	// LabelID: ID of the user-created label to be permanently deleted; must exist and not be a system label.
	LabelID string `json:"label_id"`
}

// RemoveLabel executes GMAIL_REMOVE_LABEL (Remove label (Deprecated)).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
//
// Deprecated: Marked deprecated in the Composio Gmail toolkit documentation. Prefer [Client.DeleteLabel].
func (c *Client) RemoveLabel(ctx context.Context, in RemoveLabelParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.LabelID) == "" {
		return ToolResult{}, nil, errors.New("gmail: label_id is required")
	}
	return c.execute(ctx, SlugRemoveLabel, in)
}

// ReplyToThreadParams holds input parameters for [Client.ReplyToThread] (GMAIL_REPLY_TO_THREAD).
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

// ReplyToThread executes GMAIL_REPLY_TO_THREAD (Reply to email thread).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) ReplyToThread(ctx context.Context, in ReplyToThreadParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ThreadID) == "" {
		return ToolResult{}, nil, errors.New("gmail: thread_id is required")
	}
	return c.execute(ctx, SlugReplyToThread, in)
}

// SearchPeopleParams holds input parameters for [Client.SearchPeople] (GMAIL_SEARCH_PEOPLE).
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

// SearchPeople executes GMAIL_SEARCH_PEOPLE (Search People).
func (c *Client) SearchPeople(ctx context.Context, in SearchPeopleParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Query) == "" {
		return ToolResult{}, nil, errors.New("gmail: query is required")
	}
	return c.execute(ctx, SlugSearchPeople, in)
}

// SendDraftParams holds input parameters for [Client.SendDraft] (GMAIL_SEND_DRAFT).
type SendDraftParams struct {
	// UserID: The user's email address.
	UserID string `json:"user_id,omitzero"`
	// DraftID: The ID of the draft to send.
	DraftID string `json:"draft_id"`
}

// SendDraft executes GMAIL_SEND_DRAFT (Send Draft).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) SendDraft(ctx context.Context, in SendDraftParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DraftID) == "" {
		return ToolResult{}, nil, errors.New("gmail: draft_id is required")
	}
	return c.execute(ctx, SlugSendDraft, in)
}

// SendEmailParams holds input parameters for [Client.SendEmail] (GMAIL_SEND_EMAIL).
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

// SendEmail executes GMAIL_SEND_EMAIL (Send Email).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) SendEmail(ctx context.Context, in SendEmailParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugSendEmail, in)
}

// StopWatchParams holds input parameters for [Client.StopWatch] (GMAIL_STOP_WATCH).
type StopWatchParams struct {
	// UserID: The user's email address.
	UserID string `json:"user_id,omitzero"`
}

// StopWatch executes GMAIL_STOP_WATCH (Stop watch notifications).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) StopWatch(ctx context.Context, in StopWatchParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugStopWatch, in)
}

// UntrashMessageParams holds input parameters for [Client.UntrashMessage] (GMAIL_UNTRASH_MESSAGE).
type UntrashMessageParams struct {
	// UserID: User's email address or 'me' for the authenticated user.
	UserID string `json:"user_id,omitzero"`
	// MessageID: Required. The unique identifier of the email message to remove from trash. This is a hexadecimal string that can be obtained from...
	MessageID string `json:"message_id"`
}

// UntrashMessage executes GMAIL_UNTRASH_MESSAGE (Untrash Message).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UntrashMessage(ctx context.Context, in UntrashMessageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.MessageID) == "" {
		return ToolResult{}, nil, errors.New("gmail: message_id is required")
	}
	return c.execute(ctx, SlugUntrashMessage, in)
}

// UntrashThreadParams holds input parameters for [Client.UntrashThread] (GMAIL_UNTRASH_THREAD).
type UntrashThreadParams struct {
	// UserID: The user's email address.
	UserID string `json:"user_id,omitzero"`
	// ThreadID: The ID of the thread to remove from trash.
	ThreadID string `json:"thread_id"`
}

// UntrashThread executes GMAIL_UNTRASH_THREAD (Untrash thread).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UntrashThread(ctx context.Context, in UntrashThreadParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ThreadID) == "" {
		return ToolResult{}, nil, errors.New("gmail: thread_id is required")
	}
	return c.execute(ctx, SlugUntrashThread, in)
}

// UpdateContactParams holds input parameters for [Client.UpdateContact] (GMAIL_UPDATE_CONTACT).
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

// UpdateContact executes GMAIL_UPDATE_CONTACT (Update Google Contact).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateContact(ctx context.Context, in UpdateContactParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.Person); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("gmail: person is required")
	}
	if strings.TrimSpace(in.ResourceName) == "" {
		return ToolResult{}, nil, errors.New("gmail: resource_name is required")
	}
	if strings.TrimSpace(in.UpdatePersonFields) == "" {
		return ToolResult{}, nil, errors.New("gmail: update_person_fields is required")
	}
	return c.execute(ctx, SlugUpdateContact, in)
}

// UpdateDraftParams holds input parameters for [Client.UpdateDraft] (GMAIL_UPDATE_DRAFT).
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

// UpdateDraft executes GMAIL_UPDATE_DRAFT (Update draft).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateDraft(ctx context.Context, in UpdateDraftParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DraftID) == "" {
		return ToolResult{}, nil, errors.New("gmail: draft_id is required")
	}
	return c.execute(ctx, SlugUpdateDraft, in)
}

// UpdateIMAPSettingsParams holds input parameters for [Client.UpdateIMAPSettings] (GMAIL_UPDATE_IMAP_SETTINGS).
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

// UpdateIMAPSettings executes GMAIL_UPDATE_IMAP_SETTINGS (Update IMAP settings).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateIMAPSettings(ctx context.Context, in UpdateIMAPSettingsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugUpdateIMAPSettings, in)
}

// UpdateLabelParams holds input parameters for [Client.UpdateLabel] (GMAIL_UPDATE_LABEL).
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

// UpdateLabel executes GMAIL_UPDATE_LABEL (Update Label).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateLabel(ctx context.Context, in UpdateLabelParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("gmail: id is required")
	}
	return c.execute(ctx, SlugUpdateLabel, in)
}

// UpdateLanguageSettingsParams holds input parameters for [Client.UpdateLanguageSettings] (GMAIL_UPDATE_LANGUAGE_SETTINGS).
type UpdateLanguageSettingsParams struct {
	// UserID: The email address of the Gmail user whose language settings are to be updated, or the special value 'me' to indicate the currently...
	UserID string `json:"user_id,omitzero"`
	// DisplayLanguage: The language to display Gmail in, formatted as an RFC 3066 Language Tag (e.g., 'en-GB' for British English, 'fr' for French, 'ja' for...
	DisplayLanguage string `json:"display_language"`
}

// UpdateLanguageSettings executes GMAIL_UPDATE_LANGUAGE_SETTINGS (Update Language Settings).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateLanguageSettings(ctx context.Context, in UpdateLanguageSettingsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.DisplayLanguage) == "" {
		return ToolResult{}, nil, errors.New("gmail: display_language is required")
	}
	return c.execute(ctx, SlugUpdateLanguageSettings, in)
}

// UpdatePOPSettingsParams holds input parameters for [Client.UpdatePOPSettings] (GMAIL_UPDATE_POP_SETTINGS).
type UpdatePOPSettingsParams struct {
	// UserID: The user's email address.
	UserID string `json:"user_id,omitzero"`
	// Disposition: The action that will be executed on a message after it has been fetched via POP.
	Disposition string `json:"disposition,omitzero"`
	// AccessWindow: The range of messages which are accessible via POP.
	AccessWindow string `json:"access_window,omitzero"`
}

// UpdatePOPSettings executes GMAIL_UPDATE_POP_SETTINGS (Update POP settings).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdatePOPSettings(ctx context.Context, in UpdatePOPSettingsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugUpdatePOPSettings, in)
}

// UpdateSendAsParams holds input parameters for [Client.UpdateSendAs] (GMAIL_UPDATE_SEND_AS).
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

// UpdateSendAs executes GMAIL_UPDATE_SEND_AS (Update send-as alias).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateSendAs(ctx context.Context, in UpdateSendAsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SendAsEmail) == "" {
		return ToolResult{}, nil, errors.New("gmail: send_as_email is required")
	}
	return c.execute(ctx, SlugUpdateSendAs, in)
}

// UpdateVacationSettingsParams holds input parameters for [Client.UpdateVacationSettings] (GMAIL_UPDATE_VACATION_SETTINGS).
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

// UpdateVacationSettings executes GMAIL_UPDATE_VACATION_SETTINGS (Update Vacation Settings).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateVacationSettings(ctx context.Context, in UpdateVacationSettingsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugUpdateVacationSettings, in)
}

// WhoAmIParams holds input parameters for [Client.WhoAmI] (GMAIL_WHO_AM_I).
type WhoAmIParams struct {
}

// WhoAmI executes GMAIL_WHO_AM_I (Who Am I).
func (c *Client) WhoAmI(ctx context.Context, in WhoAmIParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugWhoAmI, in)
}
