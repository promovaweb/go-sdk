package gmail

import (
	"bytes"
	"context"
	"crypto/md5" //nolint:gosec // MD5 is required by Composio FilesService.RequestUpload.
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// MaxAttachmentsBytes is the maximum combined raw byte size (20 MiB) accepted
// by [Client.SendMessage], [Client.ReplyThread], and [Client.ComposeDraft]
// before base64 encoding, matching Gmail's ~25 MB encoded message limit.
const MaxAttachmentsBytes int64 = 20 << 20

// ErrSendResultUncertain is returned by [Client.SendMessage] or
// [Client.ReplyThread] when the send call succeeded without returning a message
// ID. The email may already have been delivered; inspect the Sent folder before
// retrying to avoid duplicate messages.
var ErrSendResultUncertain = errors.New("gmail: send succeeded without returning message_id; check Sent before retrying")

// ErrDraftResultUncertain is returned by [Client.ComposeDraft] when the draft
// creation call succeeded without returning a draft ID.
var ErrDraftResultUncertain = errors.New("gmail: create draft succeeded without returning draft_id")

// ErrAttachmentContentMissing is returned by [Client.DownloadAttachment] when
// the tool response contained neither inline attachment bytes nor a file path
// or download reference.
var ErrAttachmentContentMissing = errors.New("gmail: attachment response did not contain data or file reference")

// ErrAttachmentsTooLarge is returned when the combined raw size of all
// [AttachmentInput] items exceeds [MaxAttachmentsBytes] (20 MiB). No file is
// uploaded when this error is returned.
var ErrAttachmentsTooLarge = errors.New("gmail: total attachment size exceeds 20 MiB limit")

// AttachmentInput describes a file uploaded via Composio's file storage
// ([composio.FilesService.RequestUpload] and [composio.FilesService.PutPresigned])
// and attached to an email, reply, or draft.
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

// preparedAttachment holds a validated and buffered attachment ready to upload.
type preparedAttachment struct {
	// name is the sanitized filename.
	name string
	// mimeType is the validated MIME type.
	mimeType string
	// data holds the buffered raw attachment bytes.
	data []byte
}

// uploadedAttachment is the JSON object serialized into Gmail's attachment
// parameter after uploading a file through Composio file storage.
type uploadedAttachment struct {
	// Name is the sanitized original filename.
	Name string `json:"name"`
	// MIMEType is the attachment media type.
	MIMEType string `json:"mimetype"`
	// S3Key is the storage key returned by Composio FilesService.RequestUpload.
	S3Key string `json:"s3key"`
}

// SendMessageInput holds the parameters for [Client.SendMessage].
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

// SendMessageResult holds the parsed response of [Client.SendMessage].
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

// SendMessage validates recipients, headers, and all attachments before
// uploading any file, sends an email via [Client.SendEmail], and parses the
// returned message and thread IDs tolerantly.
//
// Sending an email cannot be undone and is never retried automatically. If the
// response omits the message ID, SendMessage returns [ErrSendResultUncertain]
// alongside the raw response payload.
func (c *Client) SendMessage(ctx context.Context, in SendMessageInput) (SendMessageResult, *composio.Response, error) {
	to := strings.TrimSpace(in.To)
	if to == "" && len(in.CC) == 0 && len(in.BCC) == 0 {
		return SendMessageResult{}, nil, errors.New("gmail: at least one recipient (To, CC, or BCC) is required")
	}
	if strings.TrimSpace(in.Subject) == "" && strings.TrimSpace(in.Body) == "" {
		return SendMessageResult{}, nil, errors.New("gmail: subject or body is required")
	}
	if err := validateEmailHeaders(in.Subject, in.To, in.From, in.ExtraRecipients, in.CC, in.BCC); err != nil {
		return SendMessageResult{}, nil, err
	}

	attachmentParam, err := c.uploadAttachments(ctx, SlugSendEmail, in.Attachments)
	if err != nil {
		return SendMessageResult{}, nil, err
	}

	res, resp, err := c.SendEmail(ctx, SendEmailParams{
		RecipientEmail:   to,
		ExtraRecipients:  trimNonEmptySlice(in.ExtraRecipients),
		CC:               trimNonEmptySlice(in.CC),
		BCC:              trimNonEmptySlice(in.BCC),
		FromEmail:        strings.TrimSpace(in.From),
		Subject:          in.Subject,
		Body:             in.Body,
		IsHTML:           in.IsHTML,
		IncludeSignature: in.IncludeSignature,
		Attachment:       attachmentParam,
		UserID:           strings.TrimSpace(in.UserID),
	})
	if err != nil {
		return SendMessageResult{LogID: res.LogID, Raw: res.Data}, resp, err
	}

	obj := extractResponseObject(res.Data)
	msgID := firstString(obj, "id", "messageId", "message_id")
	threadID := firstString(obj, "threadId", "thread_id")
	out := SendMessageResult{
		MessageID: msgID,
		ThreadID:  threadID,
		LogID:     res.LogID,
		Raw:       res.Data,
	}
	if msgID == "" {
		return out, resp, ErrSendResultUncertain
	}
	return out, resp, nil
}

// ReplyThreadInput holds the parameters for [Client.ReplyThread].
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

// ReplyThreadResult holds the parsed response of [Client.ReplyThread].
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

// ReplyThread validates the thread, recipients, body, and all attachments
// before uploading any file, replies to an existing Gmail conversation via
// [Client.ReplyToThread], and parses the returned IDs tolerantly.
//
// Sending a reply cannot be undone and is never retried automatically. If the
// response omits the message ID, ReplyThread returns [ErrSendResultUncertain]
// alongside the raw response payload.
func (c *Client) ReplyThread(ctx context.Context, in ReplyThreadInput) (ReplyThreadResult, *composio.Response, error) {
	threadID := strings.TrimSpace(in.ThreadID)
	if threadID == "" {
		return ReplyThreadResult{}, nil, errors.New("gmail: thread_id is required")
	}
	if strings.TrimSpace(in.Body) == "" {
		return ReplyThreadResult{}, nil, errors.New("gmail: body is required")
	}
	to := strings.TrimSpace(in.To)
	if err := validateEmailHeaders("", in.To, in.ThreadID, in.ExtraRecipients, in.CC, in.BCC); err != nil {
		return ReplyThreadResult{}, nil, err
	}

	attachmentParam, err := c.uploadAttachments(ctx, SlugReplyToThread, in.Attachments)
	if err != nil {
		return ReplyThreadResult{}, nil, err
	}

	res, resp, err := c.ReplyToThread(ctx, ReplyToThreadParams{
		ThreadID:         threadID,
		RecipientEmail:   to,
		ExtraRecipients:  trimNonEmptySlice(in.ExtraRecipients),
		CC:               trimNonEmptySlice(in.CC),
		BCC:              trimNonEmptySlice(in.BCC),
		MessageBody:      in.Body,
		IsHTML:           in.IsHTML,
		IncludeSignature: in.IncludeSignature,
		Timezone:         strings.TrimSpace(in.Timezone),
		Attachment:       attachmentParam,
		UserID:           strings.TrimSpace(in.UserID),
	})
	if err != nil {
		return ReplyThreadResult{LogID: res.LogID, Raw: res.Data}, resp, err
	}

	obj := extractResponseObject(res.Data)
	msgID := firstString(obj, "id", "messageId", "message_id")
	respThreadID := firstString(obj, "threadId", "thread_id")
	if respThreadID == "" {
		respThreadID = threadID
	}
	out := ReplyThreadResult{
		MessageID: msgID,
		ThreadID:  respThreadID,
		LogID:     res.LogID,
		Raw:       res.Data,
	}
	if msgID == "" {
		return out, resp, ErrSendResultUncertain
	}
	return out, resp, nil
}

// SearchMessagesInput holds the parameters for [Client.SearchMessages].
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

// MessageSummary holds recognized metadata for one message returned by
// [Client.SearchMessages], alongside its raw JSON item.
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

// SearchMessagesResult holds the parsed response of [Client.SearchMessages].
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

// SearchMessages queries Gmail via [Client.FetchEmails] and tolerantly extracts
// recognized message summaries and pagination metadata while preserving the
// original JSON payload.
//
// If the response shape is not recognized (no list key, resultSizeEstimate, or
// nextPageToken) or any list item fails to decode as a JSON object,
// SearchMessages returns [ErrUnrecognizedResponse] alongside Raw and LogID.
func (c *Client) SearchMessages(ctx context.Context, in SearchMessagesInput) (SearchMessagesResult, *composio.Response, error) {
	if in.MaxResults < 0 {
		return SearchMessagesResult{}, nil, errors.New("gmail: max_results must not be negative")
	}

	params := FetchEmailsParams{
		Query:            strings.TrimSpace(in.Query),
		LabelIDs:         in.LabelIDs,
		PageToken:        strings.TrimSpace(in.PageToken),
		IncludeSpamTrash: in.IncludeSpamTrash,
		UserID:           strings.TrimSpace(in.UserID),
	}
	if in.MaxResults > 0 {
		n := in.MaxResults
		params.MaxResults = &n
	}

	res, resp, err := c.FetchEmails(ctx, params)
	if err != nil {
		return SearchMessagesResult{LogID: res.LogID, Raw: res.Data}, resp, err
	}

	obj := extractResponseObject(res.Data)
	if obj == nil {
		return SearchMessagesResult{LogID: res.LogID, Raw: res.Data}, resp, ErrUnrecognizedResponse
	}

	nextToken := firstString(obj, "nextPageToken", "next_page_token")
	rawItems, hasListKey, listErr := firstArrayStrict(obj, "messages", "emails", "items")
	if listErr != nil {
		return SearchMessagesResult{LogID: res.LogID, Raw: res.Data}, resp, ErrUnrecognizedResponse
	}

	_, hasEstimate := obj["resultSizeEstimate"]
	_, hasEstimateSnake := obj["result_size_estimate"]
	_, hasNext := obj["nextPageToken"]
	_, hasNextSnake := obj["next_page_token"]
	if !hasListKey && !hasEstimate && !hasEstimateSnake && !hasNext && !hasNextSnake {
		return SearchMessagesResult{LogID: res.LogID, Raw: res.Data}, resp, ErrUnrecognizedResponse
	}

	messages := make([]MessageSummary, 0, len(rawItems))
	for _, rawItem := range rawItems {
		itemObj := decodeObject(rawItem)
		if itemObj == nil {
			return SearchMessagesResult{LogID: res.LogID, Raw: res.Data}, resp, ErrUnrecognizedResponse
		}
		messages = append(messages, MessageSummary{
			ID:       firstString(itemObj, "messageId", "message_id", "id"),
			ThreadID: firstString(itemObj, "threadId", "thread_id"),
			Subject:  firstString(itemObj, "subject"),
			Sender:   firstString(itemObj, "sender", "from"),
			To:       firstString(itemObj, "to", "recipient"),
			Date:     firstString(itemObj, "messageTimestamp", "date", "internalDate"),
			Snippet:  firstString(itemObj, "preview", "snippet"),
			LabelIDs: firstStringSlice(itemObj, "labelIds", "label_ids"),
			Raw:      rawItem,
		})
	}

	return SearchMessagesResult{
		Messages:      messages,
		NextPageToken: nextToken,
		LogID:         res.LogID,
		Raw:           res.Data,
	}, resp, nil
}

// ComposeDraftInput holds the parameters for [Client.ComposeDraft].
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

// ComposeDraftResult holds the parsed response of [Client.ComposeDraft].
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

// ComposeDraft validates the input and all attachments before uploading any
// file, creates a Gmail draft via [Client.CreateDraft], and tolerantly
// extracts the draft, message, and thread IDs (preferring draft_id and draftId
// over id). If the response omits the draft ID, ComposeDraft returns
// [ErrDraftResultUncertain] alongside the raw response payload.
func (c *Client) ComposeDraft(ctx context.Context, in ComposeDraftInput) (ComposeDraftResult, *composio.Response, error) {
	to := strings.TrimSpace(in.To)
	if to == "" && strings.TrimSpace(in.Subject) == "" && strings.TrimSpace(in.Body) == "" {
		return ComposeDraftResult{}, nil, errors.New("gmail: at least one of To, Subject, or Body is required")
	}
	if err := validateEmailHeaders(in.Subject, in.To, in.ThreadID, in.ExtraRecipients, in.CC, in.BCC); err != nil {
		return ComposeDraftResult{}, nil, err
	}

	attachmentParam, err := c.uploadAttachments(ctx, SlugCreateDraft, in.Attachments)
	if err != nil {
		return ComposeDraftResult{}, nil, err
	}

	res, resp, err := c.CreateDraft(ctx, CreateDraftParams{
		RecipientEmail:   to,
		ExtraRecipients:  trimNonEmptySlice(in.ExtraRecipients),
		CC:               trimNonEmptySlice(in.CC),
		BCC:              trimNonEmptySlice(in.BCC),
		Subject:          in.Subject,
		Body:             in.Body,
		IsHTML:           in.IsHTML,
		ThreadID:         strings.TrimSpace(in.ThreadID),
		IncludeSignature: in.IncludeSignature,
		Timezone:         strings.TrimSpace(in.Timezone),
		Attachment:       attachmentParam,
		UserID:           strings.TrimSpace(in.UserID),
	})
	if err != nil {
		return ComposeDraftResult{LogID: res.LogID, Raw: res.Data}, resp, err
	}

	obj := extractResponseObject(res.Data)
	draftID := firstString(obj, "draft_id", "draftId", "id")
	msgID := firstString(obj, "messageId", "message_id")
	threadID := firstString(obj, "threadId", "thread_id")
	if rawMsg, ok := obj["message"]; ok {
		msgObj := decodeObject(rawMsg)
		if msgID == "" {
			msgID = firstString(msgObj, "id", "messageId", "message_id")
		}
		if threadID == "" {
			threadID = firstString(msgObj, "threadId", "thread_id")
		}
	}

	out := ComposeDraftResult{
		DraftID:   draftID,
		MessageID: msgID,
		ThreadID:  threadID,
		LogID:     res.LogID,
		Raw:       res.Data,
	}
	if draftID == "" {
		return out, resp, ErrDraftResultUncertain
	}
	return out, resp, nil
}

// DownloadAttachmentInput holds the parameters for [Client.DownloadAttachment].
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

// DownloadAttachmentResult holds the parsed response of
// [Client.DownloadAttachment].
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

// String returns a safe, log-friendly summary of r without exposing signed
// download URLs or raw attachment bytes.
func (r DownloadAttachmentResult) String() string {
	ref := r.FilePath
	if isURLReference(ref) {
		ref = "[redacted-url]"
	}
	return fmt.Sprintf("DownloadAttachmentResult{FileName:%q, MIMEType:%q, Size:%d, FilePath:%q, LogID:%q}",
		r.FileName, r.MIMEType, r.Size, ref, r.LogID)
}

// DownloadAttachment fetches an email attachment via [Client.GetAttachment] and
// tolerantly parses either inline base64/base64url bytes (including empty
// zero-byte attachments when the data key is present with an empty string) or a
// Composio file reference. The returned FileName is always sanitized to a plain
// filename (never a directory path).
//
// If the response is not a JSON object, it returns [ErrUnrecognizedResponse].
// If neither inline data nor a file reference are present, it returns
// [ErrAttachmentContentMissing].
func (c *Client) DownloadAttachment(ctx context.Context, in DownloadAttachmentInput) (DownloadAttachmentResult, *composio.Response, error) {
	msgID := strings.TrimSpace(in.MessageID)
	if msgID == "" {
		return DownloadAttachmentResult{}, nil, errors.New("gmail: message_id is required")
	}
	attID := strings.TrimSpace(in.AttachmentID)
	if attID == "" {
		return DownloadAttachmentResult{}, nil, errors.New("gmail: attachment_id is required")
	}
	if hasLineBreak(in.FileName) {
		return DownloadAttachmentResult{}, nil, errors.New("gmail: file_name must not contain line breaks")
	}
	fileName := sanitizeFileName(in.FileName)
	if fileName == "" {
		return DownloadAttachmentResult{}, nil, errors.New("gmail: file_name is required")
	}

	res, resp, err := c.GetAttachment(ctx, GetAttachmentParams{
		MessageID:    msgID,
		AttachmentID: attID,
		FileName:     fileName,
		UserID:       strings.TrimSpace(in.UserID),
	})
	if err != nil {
		return DownloadAttachmentResult{LogID: res.LogID, Raw: res.Data}, resp, err
	}

	obj := extractResponseObject(res.Data)
	if obj == nil {
		return DownloadAttachmentResult{LogID: res.LogID, Raw: res.Data}, resp, ErrUnrecognizedResponse
	}

	resolvedName := sanitizeFileName(firstString(obj, "file_name", "fileName", "filename", "name"))
	if resolvedName == "" {
		resolvedName = fileName
	}
	mimeType := firstString(obj, "mimeType", "mime_type", "mimetype")
	filePath := firstString(obj, "file", "file_path", "filePath", "s3url", "url")
	size := firstInt64(obj, "size", "byte_size")

	var decoded []byte
	encoded, hasInlineKey := firstStringPresent(obj, "data", "content", "attachment_data")
	if hasInlineKey {
		if encoded == "" {
			decoded = []byte{}
		} else {
			b, decErr := decodeAttachmentBytes(encoded)
			if decErr != nil {
				return DownloadAttachmentResult{
					FileName: resolvedName,
					MIMEType: mimeType,
					FilePath: filePath,
					Size:     size,
					LogID:    res.LogID,
					Raw:      res.Data,
				}, resp, errors.New("gmail: failed to decode inline attachment data")
			}
			decoded = b
			if size == 0 {
				size = int64(len(decoded))
			}
		}
	}

	out := DownloadAttachmentResult{
		FileName: resolvedName,
		MIMEType: mimeType,
		Data:     decoded,
		FilePath: filePath,
		Size:     size,
		LogID:    res.LogID,
		Raw:      res.Data,
	}
	if !hasInlineKey && out.FilePath == "" {
		return out, resp, ErrAttachmentContentMissing
	}
	return out, resp, nil
}

// uploadAttachments validates and reads all attachments (enforcing
// [MaxAttachmentsBytes] in total) before uploading any file via Composio
// [composio.FilesService.RequestUpload] and [composio.FilesService.PutPresigned].
// It returns a JSON object for one attachment, a JSON array for multiple
// attachments, or nil when attachments is empty.
func (c *Client) uploadAttachments(ctx context.Context, toolSlug string, attachments []AttachmentInput) (json.RawMessage, error) {
	if len(attachments) == 0 {
		return nil, nil
	}

	// Validate every attachment and enforce cumulative size limit before
	// initiating any upload so a bad item never leaves partial uploads behind.
	prepared := make([]preparedAttachment, 0, len(attachments))
	var remaining = MaxAttachmentsBytes
	for _, att := range attachments {
		if hasLineBreak(att.Name) {
			return nil, errors.New("gmail: attachment name must not contain line breaks")
		}
		if strings.ContainsAny(att.Name, `/\`) {
			return nil, errors.New("gmail: attachment name must not contain path separators")
		}
		name := sanitizeFileName(att.Name)
		if name == "" {
			return nil, errors.New("gmail: attachment name is required")
		}
		mimeType := strings.TrimSpace(att.MIMEType)
		if mimeType == "" || !strings.Contains(mimeType, "/") || hasLineBreak(mimeType) {
			return nil, errors.New("gmail: attachment mimetype must be a valid type/subtype")
		}
		if att.Body == nil {
			return nil, errors.New("gmail: attachment body must not be nil")
		}
		limited := io.LimitReader(att.Body, remaining+1)
		data, err := io.ReadAll(limited)
		if err != nil {
			return nil, errors.New("gmail: failed to read attachment body")
		}
		if int64(len(data)) > remaining {
			return nil, ErrAttachmentsTooLarge
		}
		remaining -= int64(len(data))
		prepared = append(prepared, preparedAttachment{
			name:     name,
			mimeType: mimeType,
			data:     data,
		})
	}

	uploaded := make([]uploadedAttachment, 0, len(prepared))
	for _, item := range prepared {
		sum := md5.Sum(item.data) //nolint:gosec // MD5 is required by Composio FilesService.RequestUpload.
		uploadResp, _, err := c.composio.Files.RequestUpload(ctx, composio.FileUploadRequest{
			Filename:    item.name,
			MD5:         hex.EncodeToString(sum[:]),
			Mimetype:    item.mimeType,
			ToolSlug:    toolSlug,
			ToolkitSlug: "gmail",
		})
		if err != nil {
			return nil, err
		}
		presignedURL := strings.TrimSpace(uploadResp.NewPresignedURLAlt)
		if presignedURL == "" {
			presignedURL = strings.TrimSpace(uploadResp.NewPresignedURL)
		}
		if strings.TrimSpace(uploadResp.Key) == "" || presignedURL == "" {
			return nil, errors.New("gmail: file upload request returned incomplete upload target")
		}
		_, err = c.composio.Files.PutPresigned(ctx, presignedURL, bytes.NewReader(item.data), &composio.PutPresignedOptions{
			ContentType:   item.mimeType,
			ContentLength: int64(len(item.data)),
		})
		if err != nil {
			return nil, err
		}
		uploaded = append(uploaded, uploadedAttachment{
			Name:     item.name,
			MIMEType: item.mimeType,
			S3Key:    strings.TrimSpace(uploadResp.Key),
		})
	}

	var payload any = uploaded
	if len(uploaded) == 1 {
		payload = uploaded[0]
	}
	raw, _ := json.Marshal(payload)
	return json.RawMessage(raw), nil
}

// validateEmailHeaders rejects CR/LF characters in subject, recipients, or
// identifiers, rejects blank items inside CC/BCC/ExtraRecipients, and rejects
// ExtraRecipients when To is empty.
func validateEmailHeaders(subject, to, extra string, extraRecipients, cc, bcc []string) error {
	if hasLineBreak(subject) {
		return errors.New("gmail: subject must not contain line breaks")
	}
	if hasLineBreak(to) || hasLineBreak(extra) {
		return errors.New("gmail: recipient or identifier must not contain line breaks")
	}
	if len(extraRecipients) > 0 && strings.TrimSpace(to) == "" {
		return errors.New("gmail: extra_recipients requires To to be set")
	}
	for _, list := range [][]string{extraRecipients, cc, bcc} {
		for _, item := range list {
			if hasLineBreak(item) {
				return errors.New("gmail: recipient must not contain line breaks")
			}
			if strings.TrimSpace(item) == "" {
				return errors.New("gmail: recipient list must not contain blank entries")
			}
		}
	}
	return nil
}

// trimNonEmptySlice trims surrounding whitespace from each address in list,
// returning nil when list is empty.
func trimNonEmptySlice(list []string) []string {
	if len(list) == 0 {
		return nil
	}
	out := make([]string, len(list))
	for i, s := range list {
		out[i] = strings.TrimSpace(s)
	}
	return out
}

// hasLineBreak reports whether s contains CR or LF characters.
func hasLineBreak(s string) bool {
	return strings.ContainsAny(s, "\r\n")
}

// sanitizeFileName strips control characters and directory components from raw
// so the returned value is always a safe single filename or empty string.
func sanitizeFileName(raw string) string {
	var b strings.Builder
	for _, r := range raw {
		if r < 0x20 || r == 0x7f {
			continue
		}
		if r == '\\' {
			b.WriteByte('/')
			continue
		}
		b.WriteRune(r)
	}
	cleaned := strings.TrimSpace(b.String())
	if cleaned == "" {
		return ""
	}
	base := strings.TrimSpace(path.Base(cleaned))
	if base == "" || base == "." || base == ".." || base == "/" {
		return ""
	}
	return base
}

// isURLReference reports whether s looks like an HTTP(S) URL (such as a signed
// S3 download URL).
func isURLReference(s string) bool {
	lower := strings.ToLower(strings.TrimSpace(s))
	return strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://")
}

// extractResponseObject unwraps tool result data and drills into common
// Composio wrapper keys ("response_data" or "data") when they hold a nested
// JSON object.
func extractResponseObject(raw json.RawMessage) map[string]json.RawMessage {
	obj := decodeObject(unwrapToolData(raw))
	for _, wrapper := range []string{"response_data", "data"} {
		if inner, ok := obj[wrapper]; ok {
			if nested := decodeObject(unwrapToolData(inner)); len(nested) > 0 {
				return nested
			}
		}
	}
	return obj
}

// decodeObject unmarshals a JSON object into a map of raw values, returning nil
// if raw is empty or not a JSON object.
func decodeObject(raw json.RawMessage) map[string]json.RawMessage {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return nil
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &m); err != nil {
		return nil
	}
	return m
}

// firstString returns the first non-empty trimmed string value found among keys.
func firstString(obj map[string]json.RawMessage, keys ...string) string {
	for _, k := range keys {
		raw, ok := obj[k]
		if !ok {
			continue
		}
		var s string
		if err := json.Unmarshal(raw, &s); err == nil {
			if trimmed := strings.TrimSpace(s); trimmed != "" {
				return trimmed
			}
		}
	}
	return ""
}

// firstStringPresent returns the first string value found among keys along with
// a boolean indicating whether any of those keys held a JSON string (including
// the empty string "").
func firstStringPresent(obj map[string]json.RawMessage, keys ...string) (string, bool) {
	for _, k := range keys {
		raw, ok := obj[k]
		if !ok {
			continue
		}
		var s string
		if err := json.Unmarshal(raw, &s); err == nil {
			return s, true
		}
	}
	return "", false
}

// firstInt64 returns the first integer value found among keys.
func firstInt64(obj map[string]json.RawMessage, keys ...string) int64 {
	for _, k := range keys {
		raw, ok := obj[k]
		if !ok {
			continue
		}
		var n int64
		if err := json.Unmarshal(raw, &n); err == nil {
			return n
		}
	}
	return 0
}

// firstArrayStrict returns the JSON array for the first matching key, reports
// whether any key was present, and returns an error if a present key is not a
// JSON array.
func firstArrayStrict(obj map[string]json.RawMessage, keys ...string) ([]json.RawMessage, bool, error) {
	for _, k := range keys {
		raw, ok := obj[k]
		if !ok {
			continue
		}
		var items []json.RawMessage
		if err := json.Unmarshal(raw, &items); err != nil {
			return nil, true, err
		}
		return items, true, nil
	}
	return nil, false, nil
}

// firstStringSlice returns the first JSON string array found among keys.
func firstStringSlice(obj map[string]json.RawMessage, keys ...string) []string {
	for _, k := range keys {
		raw, ok := obj[k]
		if !ok {
			continue
		}
		var items []string
		if err := json.Unmarshal(raw, &items); err == nil {
			return items
		}
	}
	return nil
}

// decodeAttachmentBytes decodes Gmail base64url (with or without padding) or
// standard base64 (with or without padding) attachment payloads.
func decodeAttachmentBytes(encoded string) ([]byte, error) {
	cleaned := strings.TrimSpace(encoded)
	if b, err := base64.RawURLEncoding.DecodeString(cleaned); err == nil {
		return b, nil
	}
	if b, err := base64.URLEncoding.DecodeString(cleaned); err == nil {
		return b, nil
	}
	if b, err := base64.StdEncoding.DecodeString(cleaned); err == nil {
		return b, nil
	}
	return base64.RawStdEncoding.DecodeString(cleaned)
}
