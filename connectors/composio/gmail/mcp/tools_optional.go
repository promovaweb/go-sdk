package gmailmcp

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"

	gmail "github.com/promovaweb/go-sdk/connectors/composio/gmail"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// optionalTools builds optional write and attachment tools (OFF in default
// read-only profile unless their group and permission are enabled).
func optionalTools(reg *AccountRegistry, cfg *moduleConfig) []sdkmcp.Tool {
	_ = cfg
	return []sdkmcp.Tool{
		toolDownloadAttachment(reg),
		toolCreateDraft(reg),
		toolUpdateDraft(reg),
		toolTrashMessage(reg),
		toolUntrashMessage(reg),
		toolTrashThread(reg),
		toolUntrashThread(reg),
		toolArchiveMessages(reg),
		toolBatchTrashMessages(reg),
		toolModifyMessageLabels(reg),
		toolModifyThreadLabels(reg),
		toolCreateLabel(reg),
		toolUpdateLabel(reg),
	}
}

// toolDownloadAttachment downloads an email attachment into memory with a
// strict 2 MiB limit, never writing to disk and never opening external URLs.
func toolDownloadAttachment(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "download_attachment",
		Description: "Download a Gmail attachment into memory (maximum 2 MiB; never writes to disk and never fetches remote URLs). Filename and text previews are marked as Untrusted.",
		Group:       "attachments",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Download Gmail attachment"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":       map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"message_id":    map[string]any{"type": "string", "description": "Gmail message ID containing the attachment."},
				"attachment_id": map[string]any{"type": "string", "description": "Gmail attachment ID obtained from gmail_get_message or gmail_get_thread."},
				"file_name":     map[string]any{"type": "string", "description": "Expected attachment filename (no path separators or line breaks)."},
			},
			"required":             []string{"message_id", "attachment_id", "file_name"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			messageID, err := call.RequiredString("message_id")
			if err != nil {
				return nil, err
			}
			attachmentID, err := call.RequiredString("attachment_id")
			if err != nil {
				return nil, err
			}
			fileName, err := call.RequiredString("file_name")
			if err != nil {
				return nil, err
			}
			if strings.ContainsAny(fileName, "/\\\r\n") {
				return nil, sdkmcp.NewToolError(
					"invalid_argument",
					"Parameter \"file_name\" must be a plain filename without path separators or line breaks.",
					"Pass only the base filename from gmail_get_message.",
				)
			}

			// Check declared attachment size on the message before downloading when available.
			if msg, msgErr := fetchMessageSummaryForPreview(ctx, acc.Client.gmail, messageID); msgErr == nil {
				for _, att := range msg.Attachments {
					if att.AttachmentID == attachmentID && att.SizeBytes > maxAttachmentDownloadBytes {
						return nil, sdkmcp.NewToolError(
							"attachment_too_large",
							fmt.Sprintf("Attachment size (%d bytes) exceeds the %d-byte in-memory limit.", att.SizeBytes, maxAttachmentDownloadBytes),
							"Attachments larger than 2 MiB cannot be downloaded through this MCP server.",
						)
					}
				}
			}

			res, _, err := acc.Client.gmail.DownloadAttachment(ctx, gmail.DownloadAttachmentInput{
				MessageID:    messageID,
				AttachmentID: attachmentID,
				FileName:     fileName,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			if res.Size > maxAttachmentDownloadBytes || int64(len(res.Data)) > maxAttachmentDownloadBytes {
				return nil, sdkmcp.NewToolError(
					"attachment_too_large",
					fmt.Sprintf("Attachment exceeds the %d-byte in-memory limit.", maxAttachmentDownloadBytes),
					"Attachments larger than 2 MiB cannot be downloaded through this MCP server.",
				)
			}
			if res.Data == nil {
				return nil, sdkmcp.NewToolError(
					"inline_data_unavailable",
					"Composio returned only a remote file reference instead of inline bytes; remote URLs are not opened and files are never written to disk.",
					"Inspect attachment metadata with gmail_get_message or download directly in Gmail.",
				)
			}

			out := map[string]any{
				"account":        acc.Alias,
				"message_id":     messageID,
				"attachment_id":  attachmentID,
				"filename":       sdkmcp.Untrusted("gmail_attachment_name", res.FileName),
				"mime_type":      res.MIMEType,
				"size_bytes":     int64(len(res.Data)),
				"content_base64": base64.StdEncoding.EncodeToString(res.Data),
				"written_disk":   false,
			}
			if strings.HasPrefix(strings.ToLower(res.MIMEType), "text/") {
				cleanText, _, _ := sanitizePlainText(string(res.Data))
				out["text_content"] = sdkmcp.Untrusted("gmail_attachment_text", cleanText)
			}
			return out, nil
		},
	}
}

// toolCreateDraft creates a Gmail draft with full human confirmation.
func toolCreateDraft(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_draft",
		Description:         "Create a new Gmail draft (standard write with confirmation; does not send the email).",
		Group:               "write",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Create Gmail draft", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":           map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"to":                map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Primary recipient email addresses."},
				"cc":                map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Carbon copy (CC) recipient email addresses."},
				"bcc":               map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Blind carbon copy (BCC) recipient email addresses."},
				"subject":           map[string]any{"type": "string", "description": "Draft subject line."},
				"body":              map[string]any{"type": "string", "description": "Draft body content."},
				"is_html":           map[string]any{"type": "boolean", "description": "Set true when body is HTML."},
				"thread_id":         map[string]any{"type": "string", "description": "Optional thread ID to attach the draft as a reply."},
				"include_signature": map[string]any{"type": "boolean", "description": "Append the Gmail account signature when true."},
			},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			in, err := parseDraftArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			lines := []string{
				fmt.Sprintf("Create Gmail draft (not sent) on account %s", formatAccountDisplay(acc)),
				fmt.Sprintf("To: %s", formatRecipientsFull(in.allTo)),
				fmt.Sprintf("CC: %s", formatRecipientsFull(in.cc)),
				fmt.Sprintf("BCC: %s", formatRecipientsFull(in.bcc)),
				fmt.Sprintf("Subject: %s", sdkmcp.QuotePreviewLabel(in.subject)),
				fmt.Sprintf("Format HTML: %t", in.isHTML),
				fmt.Sprintf("Include signature: %t", in.includeSignature),
			}
			details := map[string]any{
				"account":           acc.Alias,
				"account_label":     acc.Label,
				"to":                in.allTo,
				"cc":                in.cc,
				"bcc":               in.bcc,
				"subject":           in.subject,
				"body":              in.body,
				"is_html":           in.isHTML,
				"include_signature": in.includeSignature,
			}
			if in.threadID != "" {
				lines = append(lines, fmt.Sprintf("Thread ID: %s", sdkmcp.QuotePreviewLabel(in.threadID)))
				details["thread_id"] = in.threadID
			}
			lines = append(lines, sdkmcp.FormatPreviewBody("Body", in.body))
			return sdkmcp.Preview{
				Summary: strings.Join(lines, "\n"),
				Details: details,
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			in, err := parseDraftArgs(call)
			if err != nil {
				return nil, err
			}
			var primaryTo string
			var extraTo []string
			if len(in.allTo) > 0 {
				primaryTo = in.allTo[0]
				extraTo = in.allTo[1:]
			}
			res, _, err := acc.Client.gmail.ComposeDraft(ctx, gmail.ComposeDraftInput{
				To:               primaryTo,
				ExtraRecipients:  extraTo,
				CC:               in.cc,
				BCC:              in.bcc,
				Subject:          in.subject,
				Body:             in.body,
				IsHTML:           boolPtr(in.isHTML),
				ThreadID:         in.threadID,
				IncludeSignature: boolPtr(in.includeSignature),
			})
			if err != nil {
				return nil, mapWriteError(err, "gmail_list_drafts")
			}
			return map[string]any{
				"account":    acc.Alias,
				"draft_id":   res.DraftID,
				"message_id": res.MessageID,
				"thread_id":  res.ThreadID,
				"status":     "draft_created",
			}, nil
		},
	}
}

// parsedDraftArgs holds validated arguments for creating or updating a draft.
type parsedDraftArgs struct {
	// allTo holds all primary To recipients.
	allTo []string
	// cc holds CC recipients.
	cc []string
	// bcc holds BCC recipients.
	bcc []string
	// subject is the draft subject line.
	subject string
	// body is the draft body content.
	body string
	// isHTML indicates HTML body formatting.
	isHTML bool
	// threadID optionally links the draft to a conversation.
	threadID string
	// includeSignature appends the Gmail signature when true.
	includeSignature bool
}

// parseDraftArgs validates draft creation/update parameters before preview and execution.
func parseDraftArgs(call sdkmcp.ToolCall) (parsedDraftArgs, error) {
	rawTo, err := call.StringSlice("to")
	if err != nil {
		return parsedDraftArgs{}, err
	}
	to, err := validateRecipientList("to", rawTo)
	if err != nil {
		return parsedDraftArgs{}, err
	}
	rawCC, err := call.StringSlice("cc")
	if err != nil {
		return parsedDraftArgs{}, err
	}
	cc, err := validateRecipientList("cc", rawCC)
	if err != nil {
		return parsedDraftArgs{}, err
	}
	rawBCC, err := call.StringSlice("bcc")
	if err != nil {
		return parsedDraftArgs{}, err
	}
	bcc, err := validateRecipientList("bcc", rawBCC)
	if err != nil {
		return parsedDraftArgs{}, err
	}
	subject, err := call.String("subject")
	if err != nil {
		return parsedDraftArgs{}, err
	}
	if strings.ContainsAny(subject, "\r\n") {
		return parsedDraftArgs{}, sdkmcp.NewToolError("invalid_argument", "Parameter \"subject\" must not contain line breaks.", "Pass a single-line subject.")
	}
	body, err := call.String("body")
	if err != nil {
		return parsedDraftArgs{}, err
	}
	if len(to) == 0 && strings.TrimSpace(subject) == "" && strings.TrimSpace(body) == "" {
		return parsedDraftArgs{}, sdkmcp.NewToolError("invalid_argument", "At least one of to, subject, or body is required for a draft.", "Provide recipients, subject, or body.")
	}
	isHTMLPtr, err := call.BoolPtr("is_html")
	if err != nil {
		return parsedDraftArgs{}, err
	}
	threadID, err := call.String("thread_id")
	if err != nil {
		return parsedDraftArgs{}, err
	}
	if strings.ContainsAny(threadID, "\r\n") {
		return parsedDraftArgs{}, sdkmcp.NewToolError("invalid_argument", "Parameter \"thread_id\" must not contain line breaks.", "Pass a valid thread ID.")
	}
	sigPtr, err := call.BoolPtr("include_signature")
	if err != nil {
		return parsedDraftArgs{}, err
	}
	return parsedDraftArgs{
		allTo:            to,
		cc:               cc,
		bcc:              bcc,
		subject:          subject,
		body:             body,
		isHTML:           isHTMLPtr != nil && *isHTMLPtr,
		threadID:         strings.TrimSpace(threadID),
		includeSignature: sigPtr != nil && *sigPtr,
	}, nil
}

// toolUpdateDraft updates an existing draft after reading current content for comparison.
func toolUpdateDraft(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_draft",
		Description:         "Replace the contents of an existing Gmail draft (standard write with confirmation; shows current and new content).",
		Group:               "write",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Update Gmail draft", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":           map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"draft_id":          map[string]any{"type": "string", "description": "Gmail draft ID to update."},
				"to":                map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Primary recipient email addresses."},
				"cc":                map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Carbon copy (CC) recipient email addresses."},
				"bcc":               map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Blind carbon copy (BCC) recipient email addresses."},
				"subject":           map[string]any{"type": "string", "description": "Replacement subject line."},
				"body":              map[string]any{"type": "string", "description": "Replacement body content."},
				"is_html":           map[string]any{"type": "boolean", "description": "Set true when body is HTML."},
				"thread_id":         map[string]any{"type": "string", "description": "Optional thread ID."},
				"include_signature": map[string]any{"type": "boolean", "description": "Append the Gmail account signature when true."},
			},
			"required":             []string{"draft_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			draftID, err := call.RequiredString("draft_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			in, err := parseDraftArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			cur, err := fetchDraftForPreview(ctx, acc.Client.gmail, draftID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			lines := []string{
				fmt.Sprintf("Replace Gmail draft %s on account %s - existing draft content will be overwritten", sdkmcp.QuotePreviewLabel(draftID), formatAccountDisplay(acc)),
				fmt.Sprintf("Current subject: %s | New subject: %s", sdkmcp.QuotePreviewLabel(cur.Subject), sdkmcp.QuotePreviewLabel(in.subject)),
				fmt.Sprintf("Current To: %s | New To: %s", sdkmcp.QuotePreviewLabel(cur.To), formatRecipientsFull(in.allTo)),
				fmt.Sprintf("CC: %s", formatRecipientsFull(in.cc)),
				fmt.Sprintf("BCC: %s", formatRecipientsFull(in.bcc)),
				fmt.Sprintf("Format HTML: %t", in.isHTML),
				fmt.Sprintf("Include signature: %t", in.includeSignature),
				fmt.Sprintf("Current body length: %d chars", len(cur.BodyText)),
			}
			details := map[string]any{
				"account":             acc.Alias,
				"account_label":       acc.Label,
				"draft_id":            draftID,
				"replaces_existing":   true,
				"current_subject":     cur.Subject,
				"subject":             in.subject,
				"current_to":          cur.To,
				"to":                  in.allTo,
				"cc":                  in.cc,
				"bcc":                 in.bcc,
				"is_html":             in.isHTML,
				"include_signature":   in.includeSignature,
				"current_body_length": len(cur.BodyText),
				"body":                in.body,
			}
			if in.threadID != "" {
				lines = append(lines, fmt.Sprintf("Thread ID: %s", sdkmcp.QuotePreviewLabel(in.threadID)))
				details["thread_id"] = in.threadID
			}
			lines = append(lines, sdkmcp.FormatPreviewBody("New body", in.body))
			return sdkmcp.Preview{
				Summary: strings.Join(lines, "\n"),
				Details: details,
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			draftID, err := call.RequiredString("draft_id")
			if err != nil {
				return nil, err
			}
			in, err := parseDraftArgs(call)
			if err != nil {
				return nil, err
			}
			var primaryTo string
			var extraTo []string
			if len(in.allTo) > 0 {
				primaryTo = in.allTo[0]
				extraTo = in.allTo[1:]
			}
			_, _, err = acc.Client.gmail.UpdateDraft(ctx, gmail.UpdateDraftParams{
				DraftID:          draftID,
				RecipientEmail:   primaryTo,
				ExtraRecipients:  extraTo,
				CC:               in.cc,
				BCC:              in.bcc,
				Subject:          in.subject,
				Body:             in.body,
				IsHTML:           boolPtr(in.isHTML),
				ThreadID:         in.threadID,
				IncludeSignature: boolPtr(in.includeSignature),
			})
			if err != nil {
				return nil, mapWriteError(err, "gmail_get_draft")
			}
			return map[string]any{
				"account":  acc.Alias,
				"draft_id": draftID,
				"status":   "draft_updated",
			}, nil
		},
	}
}

// toolTrashMessage moves a single message to Trash (reversible within Gmail retention).
func toolTrashMessage(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "trash_message",
		Description:         "Move a single Gmail message to Trash (reversible; requires confirmation showing sender and subject).",
		Group:               "write",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Trash Gmail message", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"message_id": map[string]any{"type": "string", "description": "Gmail message ID to move to Trash."},
			},
			"required":             []string{"message_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			messageID, err := call.RequiredString("message_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			msg, err := fetchMessageSummaryForPreview(ctx, acc.Client.gmail, messageID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return sdkmcp.Preview{
				Summary: fmt.Sprintf("Move Gmail message %s to Trash on account %s\nFrom: %s\nSubject: %s", sdkmcp.QuotePreviewLabel(messageID), formatAccountDisplay(acc), sdkmcp.QuotePreviewLabel(msg.Sender), sdkmcp.QuotePreviewLabel(msg.Subject)),
				Details: map[string]any{
					"account":       acc.Alias,
					"account_label": acc.Label,
					"message_id":    messageID,
					"sender":        msg.Sender,
					"subject":       msg.Subject,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			messageID, err := call.RequiredString("message_id")
			if err != nil {
				return nil, err
			}
			if _, _, err := acc.Client.gmail.MoveToTrash(ctx, gmail.MoveToTrashParams{MessageID: messageID}); err != nil {
				return nil, mapWriteError(err, "gmail_get_message")
			}
			return map[string]any{"account": acc.Alias, "message_id": messageID, "status": "trashed"}, nil
		},
	}
}

// toolUntrashMessage restores a single message from Trash.
func toolUntrashMessage(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "untrash_message",
		Description:         "Restore a Gmail message from Trash (requires confirmation showing sender and subject).",
		Group:               "write",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Restore Gmail message from Trash", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"message_id": map[string]any{"type": "string", "description": "Gmail message ID to restore from Trash."},
			},
			"required":             []string{"message_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			messageID, err := call.RequiredString("message_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			msg, err := fetchMessageSummaryForPreview(ctx, acc.Client.gmail, messageID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return sdkmcp.Preview{
				Summary: fmt.Sprintf("Restore Gmail message %s from Trash on account %s\nFrom: %s\nSubject: %s", sdkmcp.QuotePreviewLabel(messageID), formatAccountDisplay(acc), sdkmcp.QuotePreviewLabel(msg.Sender), sdkmcp.QuotePreviewLabel(msg.Subject)),
				Details: map[string]any{
					"account":       acc.Alias,
					"account_label": acc.Label,
					"message_id":    messageID,
					"sender":        msg.Sender,
					"subject":       msg.Subject,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			messageID, err := call.RequiredString("message_id")
			if err != nil {
				return nil, err
			}
			if _, _, err := acc.Client.gmail.UntrashMessage(ctx, gmail.UntrashMessageParams{MessageID: messageID}); err != nil {
				return nil, mapWriteError(err, "gmail_get_message")
			}
			return map[string]any{"account": acc.Alias, "message_id": messageID, "status": "restored"}, nil
		},
	}
}

// toolTrashThread moves an entire conversation thread to Trash.
func toolTrashThread(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "trash_thread",
		Description:         "Move an entire Gmail conversation thread to Trash (reversible; requires confirmation listing thread messages).",
		Group:               "write",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Trash Gmail thread", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":   map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"thread_id": map[string]any{"type": "string", "description": "Gmail thread ID to move to Trash."},
			},
			"required":             []string{"thread_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			threadID, err := call.RequiredString("thread_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			msgs, _, err := fetchThreadMessages(ctx, acc.Client.gmail, threadID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			items, lines := formatThreadPreviewItems(msgs)
			header := fmt.Sprintf("Move Gmail thread %s (%d message(s)) to Trash on account %s", sdkmcp.QuotePreviewLabel(threadID), len(msgs), formatAccountDisplay(acc))
			return sdkmcp.Preview{
				Summary: strings.Join(append([]string{header}, lines...), "\n"),
				Details: map[string]any{
					"account":       acc.Alias,
					"account_label": acc.Label,
					"thread_id":     threadID,
					"message_count": len(msgs),
					"messages":      items,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			threadID, err := call.RequiredString("thread_id")
			if err != nil {
				return nil, err
			}
			if _, _, err := acc.Client.gmail.MoveThreadToTrash(ctx, gmail.MoveThreadToTrashParams{ThreadID: threadID}); err != nil {
				return nil, mapWriteError(err, "gmail_get_thread")
			}
			return map[string]any{"account": acc.Alias, "thread_id": threadID, "status": "trashed"}, nil
		},
	}
}

// toolUntrashThread restores a conversation thread from Trash.
func toolUntrashThread(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "untrash_thread",
		Description:         "Restore a Gmail conversation thread from Trash (requires confirmation listing thread messages).",
		Group:               "write",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Restore Gmail thread from Trash", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":   map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"thread_id": map[string]any{"type": "string", "description": "Gmail thread ID to restore from Trash."},
			},
			"required":             []string{"thread_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			threadID, err := call.RequiredString("thread_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			msgs, _, err := fetchThreadMessages(ctx, acc.Client.gmail, threadID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			items, lines := formatThreadPreviewItems(msgs)
			header := fmt.Sprintf("Restore Gmail thread %s (%d message(s)) from Trash on account %s", sdkmcp.QuotePreviewLabel(threadID), len(msgs), formatAccountDisplay(acc))
			return sdkmcp.Preview{
				Summary: strings.Join(append([]string{header}, lines...), "\n"),
				Details: map[string]any{
					"account":       acc.Alias,
					"account_label": acc.Label,
					"thread_id":     threadID,
					"message_count": len(msgs),
					"messages":      items,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			threadID, err := call.RequiredString("thread_id")
			if err != nil {
				return nil, err
			}
			if _, _, err := acc.Client.gmail.UntrashThread(ctx, gmail.UntrashThreadParams{ThreadID: threadID}); err != nil {
				return nil, mapWriteError(err, "gmail_get_thread")
			}
			return map[string]any{"account": acc.Alias, "thread_id": threadID, "status": "restored"}, nil
		},
	}
}

// toolArchiveMessages archives 1..20 messages (removing INBOX) with sender and subject of EACH message in preview.
func toolArchiveMessages(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "archive_messages",
		Description:         "Archive up to 20 Gmail messages (removes INBOX label). Confirmation lists sender and subject of every message.",
		Group:               "write",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Archive Gmail messages", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":     map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"message_ids": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "1 to 20 unique Gmail message IDs to archive."},
			},
			"required":             []string{"message_ids"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			rawIDs, err := call.StringSlice("message_ids")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			ids, err := validateBatchMessageIDs(rawIDs)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			items, lines, err := fetchBatchMessagePreviewItems(ctx, acc.Client.gmail, ids)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			header := fmt.Sprintf("Archive %d Gmail message(s) (remove INBOX) on account %s", len(ids), formatAccountDisplay(acc))
			return sdkmcp.Preview{
				Summary: strings.Join(append([]string{header}, lines...), "\n"),
				Details: map[string]any{
					"account":       acc.Alias,
					"account_label": acc.Label,
					"operation":     "archive (remove INBOX)",
					"message_ids":   ids,
					"count":         len(ids),
					"messages":      items,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawIDs, err := call.StringSlice("message_ids")
			if err != nil {
				return nil, err
			}
			ids, err := validateBatchMessageIDs(rawIDs)
			if err != nil {
				return nil, err
			}
			if _, _, err := acc.Client.gmail.BatchModifyMessages(ctx, gmail.BatchModifyMessagesParams{
				MessageIDs:     ids,
				RemoveLabelIDs: []string{"INBOX"},
			}); err != nil {
				return nil, mapWriteError(err, "gmail_search_messages")
			}
			return map[string]any{
				"account":     acc.Alias,
				"message_ids": ids,
				"count":       len(ids),
				"status":      "archived",
			}, nil
		},
	}
}

// toolBatchTrashMessages moves 1..20 messages to Trash with sender and subject of EACH message in preview.
func toolBatchTrashMessages(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "batch_trash_messages",
		Description:         "Move up to 20 Gmail messages to Trash in one batch. Confirmation lists sender and subject of every message.",
		Group:               "write",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Trash Gmail messages in batch", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":     map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"message_ids": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "1 to 20 unique Gmail message IDs to move to Trash."},
			},
			"required":             []string{"message_ids"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			rawIDs, err := call.StringSlice("message_ids")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			ids, err := validateBatchMessageIDs(rawIDs)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			items, lines, err := fetchBatchMessagePreviewItems(ctx, acc.Client.gmail, ids)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			header := fmt.Sprintf("Move %d Gmail message(s) to Trash on account %s", len(ids), formatAccountDisplay(acc))
			return sdkmcp.Preview{
				Summary: strings.Join(append([]string{header}, lines...), "\n"),
				Details: map[string]any{
					"account":       acc.Alias,
					"account_label": acc.Label,
					"operation":     "move to TRASH (remove INBOX)",
					"message_ids":   ids,
					"count":         len(ids),
					"messages":      items,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawIDs, err := call.StringSlice("message_ids")
			if err != nil {
				return nil, err
			}
			ids, err := validateBatchMessageIDs(rawIDs)
			if err != nil {
				return nil, err
			}
			if _, _, err := acc.Client.gmail.BatchModifyMessages(ctx, gmail.BatchModifyMessagesParams{
				MessageIDs:     ids,
				AddLabelIDs:    []string{"TRASH"},
				RemoveLabelIDs: []string{"INBOX"},
			}); err != nil {
				return nil, mapWriteError(err, "gmail_search_messages")
			}
			return map[string]any{
				"account":     acc.Alias,
				"message_ids": ids,
				"count":       len(ids),
				"status":      "trashed",
			}, nil
		},
	}
}

// formatThreadPreviewItems formats thread messages into structured maps and
// summary lines containing each message's ID, sender, and subject.
func formatThreadPreviewItems(msgs []parsedMessage) ([]map[string]any, []string) {
	items := make([]map[string]any, 0, len(msgs))
	lines := make([]string, 0, len(msgs))
	for i, m := range msgs {
		items = append(items, map[string]any{
			"message_id": m.ID,
			"sender":     m.Sender,
			"subject":    m.Subject,
		})
		lines = append(lines, fmt.Sprintf("%d. [%s] From: %s | Subject: %s", i+1, sdkmcp.QuotePreviewLabel(m.ID), sdkmcp.QuotePreviewLabel(m.Sender), sdkmcp.QuotePreviewLabel(m.Subject)))
	}
	return items, lines
}

// fetchBatchMessagePreviewItems fetches every message in ids and returns
// structured preview items and summary lines containing each message's ID,
// sender, and subject.
func fetchBatchMessagePreviewItems(ctx context.Context, cli *gmail.Client, ids []string) ([]map[string]any, []string, error) {
	items := make([]map[string]any, 0, len(ids))
	lines := make([]string, 0, len(ids))
	for i, id := range ids {
		msg, err := fetchMessageSummaryForPreview(ctx, cli, id)
		if err != nil {
			return nil, nil, err
		}
		items = append(items, map[string]any{
			"message_id": id,
			"sender":     msg.Sender,
			"subject":    msg.Subject,
		})
		lines = append(lines, fmt.Sprintf("%d. [%s] From: %s | Subject: %s", i+1, sdkmcp.QuotePreviewLabel(id), sdkmcp.QuotePreviewLabel(msg.Sender), sdkmcp.QuotePreviewLabel(msg.Subject)))
	}
	return items, lines, nil
}

// toolModifyMessageLabels adds or removes labels on a single message.
func toolModifyMessageLabels(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "modify_message_labels",
		Description:         "Add or remove Gmail labels on a message (for example, mark read/unread or apply a custom label).",
		Group:               "write",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Modify Gmail message labels", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":          map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"message_id":       map[string]any{"type": "string", "description": "Gmail message ID."},
				"add_label_ids":    map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Label IDs to add."},
				"remove_label_ids": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Label IDs to remove."},
			},
			"required":             []string{"message_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			messageID, err := call.RequiredString("message_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			addIDs, removeIDs, err := parseLabelChangeArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			msg, err := fetchMessageSummaryForPreview(ctx, acc.Client.gmail, messageID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return sdkmcp.Preview{
				Summary: fmt.Sprintf("Modify labels on Gmail message %s on account %s\nFrom: %s\nSubject: %s\nAdd labels: %s\nRemove labels: %s", sdkmcp.QuotePreviewLabel(messageID), formatAccountDisplay(acc), sdkmcp.QuotePreviewLabel(msg.Sender), sdkmcp.QuotePreviewLabel(msg.Subject), formatRecipientsFull(addIDs), formatRecipientsFull(removeIDs)),
				Details: map[string]any{
					"account":          acc.Alias,
					"account_label":    acc.Label,
					"message_id":       messageID,
					"sender":           msg.Sender,
					"subject":          msg.Subject,
					"add_label_ids":    addIDs,
					"remove_label_ids": removeIDs,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			messageID, err := call.RequiredString("message_id")
			if err != nil {
				return nil, err
			}
			addIDs, removeIDs, err := parseLabelChangeArgs(call)
			if err != nil {
				return nil, err
			}
			if _, _, err := acc.Client.gmail.ModifyMessageLabels(ctx, gmail.ModifyMessageLabelsParams{
				MessageID:      messageID,
				AddLabelIDs:    addIDs,
				RemoveLabelIDs: removeIDs,
			}); err != nil {
				return nil, mapWriteError(err, "gmail_get_message")
			}
			return map[string]any{
				"account":           acc.Alias,
				"message_id":        messageID,
				"added_label_ids":   addIDs,
				"removed_label_ids": removeIDs,
				"status":            "labels_updated",
			}, nil
		},
	}
}

// toolModifyThreadLabels adds or removes labels on an entire thread.
func toolModifyThreadLabels(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "modify_thread_labels",
		Description:         "Add or remove Gmail labels on an entire conversation thread.",
		Group:               "write",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Modify Gmail thread labels", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":          map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"thread_id":        map[string]any{"type": "string", "description": "Gmail thread ID."},
				"add_label_ids":    map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Label IDs to add."},
				"remove_label_ids": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Label IDs to remove."},
			},
			"required":             []string{"thread_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			threadID, err := call.RequiredString("thread_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			addIDs, removeIDs, err := parseLabelChangeArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			msgs, _, err := fetchThreadMessages(ctx, acc.Client.gmail, threadID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			details := map[string]any{
				"account":          acc.Alias,
				"account_label":    acc.Label,
				"thread_id":        threadID,
				"message_count":    len(msgs),
				"add_label_ids":    addIDs,
				"remove_label_ids": removeIDs,
			}
			subjectLine := ""
			if len(msgs) > 0 {
				details["subject"] = msgs[0].Subject
				subjectLine = fmt.Sprintf("\nSubject: %s", sdkmcp.QuotePreviewLabel(msgs[0].Subject))
			}
			return sdkmcp.Preview{
				Summary: fmt.Sprintf("Modify labels on Gmail thread %s (%d message(s)) on account %s%s\nAdd labels: %s\nRemove labels: %s", sdkmcp.QuotePreviewLabel(threadID), len(msgs), formatAccountDisplay(acc), subjectLine, formatRecipientsFull(addIDs), formatRecipientsFull(removeIDs)),
				Details: details,
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			threadID, err := call.RequiredString("thread_id")
			if err != nil {
				return nil, err
			}
			addIDs, removeIDs, err := parseLabelChangeArgs(call)
			if err != nil {
				return nil, err
			}
			if _, _, err := acc.Client.gmail.ModifyThreadLabels(ctx, gmail.ModifyThreadLabelsParams{
				ThreadID:       threadID,
				AddLabelIDs:    addIDs,
				RemoveLabelIDs: removeIDs,
			}); err != nil {
				return nil, mapWriteError(err, "gmail_get_thread")
			}
			return map[string]any{
				"account":           acc.Alias,
				"thread_id":         threadID,
				"added_label_ids":   addIDs,
				"removed_label_ids": removeIDs,
				"status":            "labels_updated",
			}, nil
		},
	}
}

// parseLabelChangeArgs validates add_label_ids and remove_label_ids.
func parseLabelChangeArgs(call sdkmcp.ToolCall) ([]string, []string, error) {
	addIDs, err := call.StringSlice("add_label_ids")
	if err != nil {
		return nil, nil, err
	}
	removeIDs, err := call.StringSlice("remove_label_ids")
	if err != nil {
		return nil, nil, err
	}
	if len(addIDs) == 0 && len(removeIDs) == 0 {
		return nil, nil, sdkmcp.NewToolError(
			"invalid_argument",
			"At least one of add_label_ids or remove_label_ids must be non-empty.",
			"Specify label IDs to add or remove.",
		)
	}
	return addIDs, removeIDs, nil
}

// toolCreateLabel creates a new Gmail user label.
func toolCreateLabel(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_label",
		Description:         "Create a new Gmail user label.",
		Group:               "write",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Create Gmail label", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":                 map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"name":                    map[string]any{"type": "string", "description": "New label display name."},
				"label_list_visibility":   map[string]any{"type": "string", "enum": []string{"labelShow", "labelShowIfUnread", "labelHide"}, "description": "Sidebar visibility for the label."},
				"message_list_visibility": map[string]any{"type": "string", "enum": []string{"show", "hide"}, "description": "Message list visibility for the label."},
				"background_color":        map[string]any{"type": "string", "description": "Optional Gmail palette hex background color."},
				"text_color":              map[string]any{"type": "string", "description": "Optional Gmail palette hex text color."},
			},
			"required":             []string{"name"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			name, err := call.RequiredString("name")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			llv, err := call.String("label_list_visibility")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			mlv, err := call.String("message_list_visibility")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			bg, err := call.String("background_color")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			fg, err := call.String("text_color")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			lines := []string{
				fmt.Sprintf("Create Gmail label %s on account %s", sdkmcp.QuotePreviewLabel(name), formatAccountDisplay(acc)),
			}
			if llv != "" {
				lines = append(lines, fmt.Sprintf("Label list visibility: %s", llv))
			}
			if mlv != "" {
				lines = append(lines, fmt.Sprintf("Message list visibility: %s", mlv))
			}
			if bg != "" {
				lines = append(lines, fmt.Sprintf("Background color: %s", bg))
			}
			if fg != "" {
				lines = append(lines, fmt.Sprintf("Text color: %s", fg))
			}
			details := map[string]any{
				"account":                 acc.Alias,
				"account_label":           acc.Label,
				"name":                    name,
				"label_list_visibility":   llv,
				"message_list_visibility": mlv,
				"background_color":        bg,
				"text_color":              fg,
			}
			return sdkmcp.Preview{
				Summary: strings.Join(lines, "\n"),
				Details: details,
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			name, err := call.RequiredString("name")
			if err != nil {
				return nil, err
			}
			llv, err := call.String("label_list_visibility")
			if err != nil {
				return nil, err
			}
			mlv, err := call.String("message_list_visibility")
			if err != nil {
				return nil, err
			}
			bg, err := call.String("background_color")
			if err != nil {
				return nil, err
			}
			fg, err := call.String("text_color")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.gmail.CreateLabel(ctx, gmail.CreateLabelParams{
				LabelName:             name,
				LabelListVisibility:   llv,
				MessageListVisibility: mlv,
				BackgroundColor:       bg,
				TextColor:             fg,
			})
			if err != nil {
				return nil, mapWriteError(err, "gmail_list_labels")
			}
			obj := decodeJSONObject(res.Data)
			return map[string]any{
				"account":  acc.Alias,
				"label_id": firstJSONString(obj, "id"),
				"name":     name,
				"status":   "label_created",
			}, nil
		},
	}
}

// toolUpdateLabel updates an existing Gmail user label.
func toolUpdateLabel(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_label",
		Description:         "Update an existing Gmail user label's name or visibility settings.",
		Group:               "write",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Update Gmail label", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":                 map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"label_id":                map[string]any{"type": "string", "description": "Gmail label ID to update."},
				"name":                    map[string]any{"type": "string", "description": "Updated label display name."},
				"label_list_visibility":   map[string]any{"type": "string", "enum": []string{"labelShow", "labelShowIfUnread", "labelHide"}, "description": "Sidebar visibility for the label."},
				"message_list_visibility": map[string]any{"type": "string", "enum": []string{"show", "hide"}, "description": "Message list visibility for the label."},
			},
			"required":             []string{"label_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			labelID, err := call.RequiredString("label_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			name, err := call.String("name")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			llv, err := call.String("label_list_visibility")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			mlv, err := call.String("message_list_visibility")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if name == "" && llv == "" && mlv == "" {
				return sdkmcp.Preview{}, sdkmcp.NewToolError("invalid_argument", "Provide at least one field to update (name, label_list_visibility, or message_list_visibility).", "Specify the label properties to change.")
			}
			curName, _, err := fetchLabelForPreview(ctx, acc.Client.gmail, labelID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			lines := []string{
				fmt.Sprintf("Update Gmail label %s (current name: %s) on account %s", sdkmcp.QuotePreviewLabel(labelID), sdkmcp.QuotePreviewLabel(curName), formatAccountDisplay(acc)),
			}
			if name != "" {
				lines = append(lines, fmt.Sprintf("New name: %s", sdkmcp.QuotePreviewLabel(name)))
			}
			if llv != "" {
				lines = append(lines, fmt.Sprintf("Label list visibility: %s", llv))
			}
			if mlv != "" {
				lines = append(lines, fmt.Sprintf("Message list visibility: %s", mlv))
			}
			details := map[string]any{
				"account":                 acc.Alias,
				"account_label":           acc.Label,
				"label_id":                labelID,
				"current_name":            curName,
				"name":                    name,
				"label_list_visibility":   llv,
				"message_list_visibility": mlv,
			}
			return sdkmcp.Preview{
				Summary: strings.Join(lines, "\n"),
				Details: details,
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			labelID, err := call.RequiredString("label_id")
			if err != nil {
				return nil, err
			}
			name, err := call.String("name")
			if err != nil {
				return nil, err
			}
			llv, err := call.String("label_list_visibility")
			if err != nil {
				return nil, err
			}
			mlv, err := call.String("message_list_visibility")
			if err != nil {
				return nil, err
			}
			if _, _, err := acc.Client.gmail.UpdateLabel(ctx, gmail.UpdateLabelParams{
				ID:                    labelID,
				Name:                  name,
				LabelListVisibility:   llv,
				MessageListVisibility: mlv,
			}); err != nil {
				return nil, mapWriteError(err, "gmail_list_labels")
			}
			return map[string]any{
				"account":  acc.Alias,
				"label_id": labelID,
				"status":   "label_updated",
			}, nil
		},
	}
}
