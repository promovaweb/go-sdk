package gmailmcp

import (
	"slices"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// OperationStatus classifies whether an SDK operation is exposed as an MCP
// tool or intentionally excluded.
type OperationStatus string

const (
	// StatusExposed indicates the SDK method is exposed through an MCP tool.
	StatusExposed OperationStatus = "exposed"
	// StatusExcluded indicates the SDK method is intentionally not exposed via MCP.
	StatusExcluded OperationStatus = "excluded"
)

// CatalogEntry maps one exported *gmail.Client SDK method to its MCP status.
type CatalogEntry struct {
	// SDKMethod is the qualified SDK method name (for example, "Client.SearchMessages").
	SDKMethod string
	// Status is StatusExposed or StatusExcluded.
	Status OperationStatus
	// ToolName is the MCP tool name when Status is StatusExposed.
	ToolName string
	// Group is the optional or isolated tool group name (empty for default profile).
	Group string
	// Permission is the required MCP permission level when Status is StatusExposed.
	Permission sdkmcp.Permission
	// Reason explains the classification, mandatory for StatusExcluded entries.
	Reason string
}

// OperationCatalog returns the exhaustive classification of every exported API
// and helper method on *gmail.Client.
func OperationCatalog() []CatalogEntry {
	return slices.Clone(operationCatalog)
}

// operationCatalog is the canonical table backing OperationCatalog.
var operationCatalog = []CatalogEntry{
	// Default read-only profile.
	{SDKMethod: "Client.GetProfile", Status: StatusExposed, ToolName: "gmail_get_profile", Group: "accounts", Permission: sdkmcp.PermissionRead, Reason: "Mailbox address and message/thread totals."},
	{SDKMethod: "Client.SearchMessages", Status: StatusExposed, ToolName: "gmail_search_messages", Group: "inbox", Permission: sdkmcp.PermissionRead, Reason: "Structured search by sender, subject, period, and unread triage."},
	{SDKMethod: "Client.FetchEmails", Status: StatusExposed, ToolName: "gmail_search_messages", Group: "inbox", Permission: sdkmcp.PermissionRead, Reason: "Underlying email query invoked by gmail_search_messages and gmail_get_today_unread."},
	{SDKMethod: "Client.GetMessage", Status: StatusExposed, ToolName: "gmail_get_message", Group: "inbox", Permission: sdkmcp.PermissionRead, Reason: "Read one message with HTML hidden-text stripping and Untrusted markers."},
	{SDKMethod: "Client.GetThread", Status: StatusExposed, ToolName: "gmail_get_thread", Group: "inbox", Permission: sdkmcp.PermissionRead, Reason: "Read an entire conversation thread with participants list."},
	{SDKMethod: "Client.ListThreads", Status: StatusExposed, ToolName: "gmail_list_threads", Group: "inbox", Permission: sdkmcp.PermissionRead, Reason: "Browse conversation threads by optional Gmail query."},
	{SDKMethod: "Client.ListDrafts", Status: StatusExposed, ToolName: "gmail_list_drafts", Group: "drafts", Permission: sdkmcp.PermissionRead, Reason: "List pending drafts in the mailbox."},
	{SDKMethod: "Client.GetDraft", Status: StatusExposed, ToolName: "gmail_get_draft", Group: "drafts", Permission: sdkmcp.PermissionRead, Reason: "Read a pending draft in full."},
	{SDKMethod: "Client.ListLabels", Status: StatusExposed, ToolName: "gmail_list_labels", Group: "labels", Permission: sdkmcp.PermissionRead, Reason: "List system and user labels with unread counts."},

	// Optional attachments group (read-only, bounded in-memory download).
	{SDKMethod: "Client.DownloadAttachment", Status: StatusExposed, ToolName: "gmail_download_attachment", Group: "attachments", Permission: sdkmcp.PermissionRead, Reason: "In-memory attachment download capped at 2 MiB without writing to disk."},
	{SDKMethod: "Client.GetAttachment", Status: StatusExposed, ToolName: "gmail_download_attachment", Group: "attachments", Permission: sdkmcp.PermissionRead, Reason: "Underlying attachment fetch invoked by gmail_download_attachment."},

	// Optional standard write group (confirmation required).
	{SDKMethod: "Client.ComposeDraft", Status: StatusExposed, ToolName: "gmail_create_draft", Group: "write", Permission: sdkmcp.PermissionWrite, Reason: "Create a draft with human confirmation."},
	{SDKMethod: "Client.CreateDraft", Status: StatusExposed, ToolName: "gmail_create_draft", Group: "write", Permission: sdkmcp.PermissionWrite, Reason: "Underlying draft creation invoked by gmail_create_draft."},
	{SDKMethod: "Client.UpdateDraft", Status: StatusExposed, ToolName: "gmail_update_draft", Group: "write", Permission: sdkmcp.PermissionWrite, Reason: "Update an existing draft showing current and replacement contents."},
	{SDKMethod: "Client.MoveToTrash", Status: StatusExposed, ToolName: "gmail_trash_message", Group: "write", Permission: sdkmcp.PermissionWrite, Reason: "Move a single message to Trash with confirmation."},
	{SDKMethod: "Client.UntrashMessage", Status: StatusExposed, ToolName: "gmail_untrash_message", Group: "write", Permission: sdkmcp.PermissionWrite, Reason: "Restore a single message from Trash with confirmation."},
	{SDKMethod: "Client.MoveThreadToTrash", Status: StatusExposed, ToolName: "gmail_trash_thread", Group: "write", Permission: sdkmcp.PermissionWrite, Reason: "Move a thread to Trash with confirmation."},
	{SDKMethod: "Client.UntrashThread", Status: StatusExposed, ToolName: "gmail_untrash_thread", Group: "write", Permission: sdkmcp.PermissionWrite, Reason: "Restore a thread from Trash with confirmation."},
	{SDKMethod: "Client.BatchModifyMessages", Status: StatusExposed, ToolName: "gmail_archive_messages", Group: "write", Permission: sdkmcp.PermissionWrite, Reason: "Batch archive and batch trash up to 20 messages listing sender and subject of each."},
	{SDKMethod: "Client.ModifyMessageLabels", Status: StatusExposed, ToolName: "gmail_modify_message_labels", Group: "write", Permission: sdkmcp.PermissionWrite, Reason: "Add or remove labels on a message with confirmation."},
	{SDKMethod: "Client.ModifyThreadLabels", Status: StatusExposed, ToolName: "gmail_modify_thread_labels", Group: "write", Permission: sdkmcp.PermissionWrite, Reason: "Add or remove labels on a thread with confirmation."},
	{SDKMethod: "Client.CreateLabel", Status: StatusExposed, ToolName: "gmail_create_label", Group: "write", Permission: sdkmcp.PermissionWrite, Reason: "Create a user label with confirmation."},
	{SDKMethod: "Client.UpdateLabel", Status: StatusExposed, ToolName: "gmail_update_label", Group: "write", Permission: sdkmcp.PermissionWrite, Reason: "Update a user label with confirmation."},
	{SDKMethod: "Client.GetLabel", Status: StatusExposed, ToolName: "gmail_update_label", Group: "write", Permission: sdkmcp.PermissionWrite, Reason: "Reads current label metadata before update or permanent deletion."},

	// Isolated send group (disabled by default; requires WithSendEmail).
	{SDKMethod: "Client.SendMessage", Status: StatusExposed, ToolName: "gmail_send_email", Group: "send", Permission: sdkmcp.PermissionWrite, Reason: "Send a new email with full recipient and body confirmation."},
	{SDKMethod: "Client.SendEmail", Status: StatusExposed, ToolName: "gmail_send_email", Group: "send", Permission: sdkmcp.PermissionWrite, Reason: "Underlying email send invoked by gmail_send_email."},
	{SDKMethod: "Client.ReplyThread", Status: StatusExposed, ToolName: "gmail_reply_to_thread", Group: "send", Permission: sdkmcp.PermissionWrite, Reason: "Reply or reply-all to a thread highlighting recipients outside the conversation."},
	{SDKMethod: "Client.ReplyToThread", Status: StatusExposed, ToolName: "gmail_reply_to_thread", Group: "send", Permission: sdkmcp.PermissionWrite, Reason: "Underlying thread reply invoked by gmail_reply_to_thread."},
	{SDKMethod: "Client.ForwardMessage", Status: StatusExposed, ToolName: "gmail_forward_message", Group: "send", Permission: sdkmcp.PermissionWrite, Reason: "Forward a message with full recipient, body, and attachment confirmation."},
	{SDKMethod: "Client.SendDraft", Status: StatusExposed, ToolName: "gmail_send_draft", Group: "send", Permission: sdkmcp.PermissionWrite, Reason: "Send an existing draft after inspecting all recipients and full body."},

	// Isolated permanent_delete group (disabled by default; requires WithPermanentDelete).
	{SDKMethod: "Client.DeleteMessage", Status: StatusExposed, ToolName: "gmail_delete_message", Group: "permanent_delete", Permission: sdkmcp.PermissionDelete, Reason: "Permanently delete a message bypassing Trash."},
	{SDKMethod: "Client.DeleteThread", Status: StatusExposed, ToolName: "gmail_delete_thread", Group: "permanent_delete", Permission: sdkmcp.PermissionDelete, Reason: "Permanently delete a thread bypassing Trash."},
	{SDKMethod: "Client.BatchDeleteMessages", Status: StatusExposed, ToolName: "gmail_batch_delete_messages", Group: "permanent_delete", Permission: sdkmcp.PermissionDelete, Reason: "Permanently delete up to 20 messages listing sender and subject of each."},
	{SDKMethod: "Client.DeleteDraft", Status: StatusExposed, ToolName: "gmail_delete_draft", Group: "permanent_delete", Permission: sdkmcp.PermissionDelete, Reason: "Permanently delete an unsent draft."},
	{SDKMethod: "Client.DeleteLabel", Status: StatusExposed, ToolName: "gmail_delete_label", Group: "permanent_delete", Permission: sdkmcp.PermissionDelete, Reason: "Permanently delete a user-created label."},

	// Excluded: Filters and auto-forwarding (silent email exfiltration / diversion).
	{SDKMethod: "Client.CreateFilter", Status: StatusExcluded, Reason: "Filters can silently divert, delete, or forward incoming emails without user visibility."},
	{SDKMethod: "Client.DeleteFilter", Status: StatusExcluded, Reason: "Filter administration alters automated routing rules and belongs in the Gmail settings console."},
	{SDKMethod: "Client.GetFilter", Status: StatusExcluded, Reason: "Filter inspection is excluded alongside filter management to avoid rule reconnaissance."},
	{SDKMethod: "Client.ListFilters", Status: StatusExcluded, Reason: "Filter inspection is excluded alongside filter management to avoid rule reconnaissance."},
	{SDKMethod: "Client.GetAutoForwarding", Status: StatusExcluded, Reason: "Auto-forwarding settings govern mailbox exfiltration paths and are excluded from AI assistants."},
	{SDKMethod: "Client.ListForwardingAddresses", Status: StatusExcluded, Reason: "Forwarding address administration governs mailbox diversion paths and is excluded from AI assistants."},

	// Excluded: Send-as aliases, SMTP relay, S/MIME, and Client-Side Encryption.
	{SDKMethod: "Client.GetSendAs", Status: StatusExcluded, Reason: "Send-as alias configuration controls sender identity and SMTP relay settings."},
	{SDKMethod: "Client.ListSendAs", Status: StatusExcluded, Reason: "Send-as alias configuration controls sender identity and SMTP relay settings."},
	{SDKMethod: "Client.PatchSendAs", Status: StatusExcluded, Reason: "Modifying send-as aliases or SMTP relays can alter sender identity and signatures silently."},
	{SDKMethod: "Client.UpdateSendAs", Status: StatusExcluded, Reason: "Modifying send-as aliases or SMTP relays can alter sender identity and signatures silently."},
	{SDKMethod: "Client.ListSMIMEInfo", Status: StatusExcluded, Reason: "S/MIME certificate settings are cryptographic administration outside assistant scope."},
	{SDKMethod: "Client.ListCSEIdentities", Status: StatusExcluded, Reason: "Client-side encryption identity management belongs to Workspace administrators."},
	{SDKMethod: "Client.ListCSEKeypairs", Status: StatusExcluded, Reason: "Client-side encryption keypair management belongs to Workspace administrators."},

	// Excluded: Protocol, mailbox administration, and push watch settings.
	{SDKMethod: "Client.GetIMAPSettings", Status: StatusExcluded, Reason: "IMAP protocol administration is outside conversational email workflows."},
	{SDKMethod: "Client.UpdateIMAPSettings", Status: StatusExcluded, Reason: "Enabling or changing IMAP settings alters mailbox access protocols and expunge behavior."},
	{SDKMethod: "Client.GetPOPSettings", Status: StatusExcluded, Reason: "POP protocol administration is outside conversational email workflows."},
	{SDKMethod: "Client.UpdatePOPSettings", Status: StatusExcluded, Reason: "Enabling or changing POP settings alters mailbox access protocols and retention."},
	{SDKMethod: "Client.GetLanguageSettings", Status: StatusExcluded, Reason: "Account UI language settings are outside assistant email triage scope."},
	{SDKMethod: "Client.UpdateLanguageSettings", Status: StatusExcluded, Reason: "Account UI language settings are outside assistant email triage scope."},
	{SDKMethod: "Client.GetVacationSettings", Status: StatusExcluded, Reason: "Vacation auto-responder settings can automatically reply to arbitrary external senders."},
	{SDKMethod: "Client.UpdateVacationSettings", Status: StatusExcluded, Reason: "Vacation auto-responder changes automatically send replies to external senders without per-message review."},
	{SDKMethod: "Client.StopWatch", Status: StatusExcluded, Reason: "Stopping Gmail Pub/Sub push notifications can silently break backend integrations."},

	// Excluded: Raw RFC 2822 message injection and low-level history sync.
	{SDKMethod: "Client.ImportMessage", Status: StatusExcluded, Reason: "Importing raw base64url RFC 2822 messages bypasses normal delivery and can inject calendar invites or spoofed headers."},
	{SDKMethod: "Client.InsertMessage", Status: StatusExcluded, Reason: "Inserting raw base64url RFC 2822 messages directly into the mailbox bypasses normal delivery and can mark messages permanently deleted."},
	{SDKMethod: "Client.ListHistory", Status: StatusExcluded, Reason: "Incremental history ID synchronization is an internal sync primitive better served by search and thread tools."},

	// Excluded: Google Contacts / People directory operations.
	{SDKMethod: "Client.GetContacts", Status: StatusExcluded, Reason: "Bulk contact directory export exposes unrelated personal data outside email triage."},
	{SDKMethod: "Client.GetPeople", Status: StatusExcluded, Reason: "People directory inspection is outside Gmail inbox triage scope."},
	{SDKMethod: "Client.SearchPeople", Status: StatusExcluded, Reason: "People directory search is outside Gmail inbox triage scope."},
	{SDKMethod: "Client.UpdateContact", Status: StatusExcluded, Reason: "Modifying Google Contacts is outside Gmail mailbox operations."},

	// Excluded: Deprecated or superseded wrappers.
	{SDKMethod: "Client.ListMessages", Status: StatusExcluded, Reason: "Deprecated in the Composio Gmail toolkit; superseded by gmail_search_messages."},
	{SDKMethod: "Client.RemoveLabel", Status: StatusExcluded, Reason: "Deprecated in the Composio Gmail toolkit; superseded by gmail_delete_label."},
	{SDKMethod: "Client.PatchLabel", Status: StatusExcluded, Reason: "Superseded by gmail_update_label."},
	{SDKMethod: "Client.WhoAmI", Status: StatusExcluded, Reason: "Superseded by gmail_get_profile."},
}
