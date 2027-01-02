package gmailmcp

import (
	"context"
	"fmt"
	"strings"

	gmail "github.com/promovaweb/go-sdk/connectors/composio/gmail"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// deleteTools builds the isolated "permanent_delete" group (enabled only via
// WithPermanentDelete). Every tool permanently removes Gmail data and requires
// delete permission plus explicit human confirmation.
func deleteTools(reg *AccountRegistry, cfg *moduleConfig) []sdkmcp.Tool {
	_ = cfg
	return []sdkmcp.Tool{
		toolDeleteMessage(reg),
		toolDeleteThread(reg),
		toolBatchDeleteMessages(reg),
		toolDeleteDraft(reg),
		toolDeleteLabel(reg),
	}
}

// toolDeleteMessage permanently deletes a single message (bypasses Trash).
func toolDeleteMessage(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_message",
		Description:         "Permanently delete a single Gmail message (irreversible; bypasses Trash; isolated 'permanent_delete' group).",
		Group:               "permanent_delete",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Permanently delete Gmail message", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"message_id": map[string]any{"type": "string", "description": "Gmail message ID to permanently delete."},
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
				Summary: fmt.Sprintf("PERMANENTLY delete Gmail message %s on account %s - irreversible, bypasses Trash\nFrom: %s\nSubject: %s", sdkmcp.QuotePreviewLabel(messageID), formatAccountDisplay(acc), sdkmcp.QuotePreviewLabel(msg.Sender), sdkmcp.QuotePreviewLabel(msg.Subject)),
				Details: map[string]any{
					"account":       acc.Alias,
					"account_label": acc.Label,
					"message_id":    messageID,
					"sender":        msg.Sender,
					"subject":       msg.Subject,
					"warning":       "Permanent deletion bypasses Trash and cannot be undone.",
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
			if _, _, err := acc.Client.gmail.DeleteMessage(ctx, gmail.DeleteMessageParams{MessageID: messageID}); err != nil {
				return nil, mapWriteError(err, "gmail_get_message")
			}
			return map[string]any{"account": acc.Alias, "message_id": messageID, "status": "permanently_deleted"}, nil
		},
	}
}

// toolDeleteThread permanently deletes an entire conversation thread.
func toolDeleteThread(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_thread",
		Description:         "Permanently delete an entire Gmail thread (irreversible; bypasses Trash; isolated 'permanent_delete' group).",
		Group:               "permanent_delete",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Permanently delete Gmail thread", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":   map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"thread_id": map[string]any{"type": "string", "description": "Gmail thread ID to permanently delete."},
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
			header := fmt.Sprintf("PERMANENTLY delete Gmail thread %s (%d message(s)) on account %s - irreversible, bypasses Trash", sdkmcp.QuotePreviewLabel(threadID), len(msgs), formatAccountDisplay(acc))
			return sdkmcp.Preview{
				Summary: strings.Join(append([]string{header}, lines...), "\n"),
				Details: map[string]any{
					"account":       acc.Alias,
					"account_label": acc.Label,
					"thread_id":     threadID,
					"message_count": len(msgs),
					"messages":      items,
					"warning":       "Permanent deletion bypasses Trash and cannot be undone.",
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
			if _, _, err := acc.Client.gmail.DeleteThread(ctx, gmail.DeleteThreadParams{ID: threadID}); err != nil {
				return nil, mapWriteError(err, "gmail_get_thread")
			}
			return map[string]any{"account": acc.Alias, "thread_id": threadID, "status": "permanently_deleted"}, nil
		},
	}
}

// toolBatchDeleteMessages permanently deletes up to 20 messages, listing sender
// and subject of every message in confirmation.
func toolBatchDeleteMessages(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "batch_delete_messages",
		Description:         "Permanently delete up to 20 Gmail messages (irreversible; bypasses Trash; confirmation lists sender and subject of every message).",
		Group:               "permanent_delete",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Permanently delete Gmail messages in batch", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":     map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"message_ids": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "1 to 20 unique Gmail message IDs to permanently delete."},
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
			header := fmt.Sprintf("PERMANENTLY delete %d Gmail message(s) on account %s - irreversible, bypasses Trash", len(ids), formatAccountDisplay(acc))
			return sdkmcp.Preview{
				Summary: strings.Join(append([]string{header}, lines...), "\n"),
				Details: map[string]any{
					"account":       acc.Alias,
					"account_label": acc.Label,
					"message_ids":   ids,
					"count":         len(ids),
					"messages":      items,
					"warning":       "Permanent deletion bypasses Trash and cannot be undone.",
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
			if _, _, err := acc.Client.gmail.BatchDeleteMessages(ctx, gmail.BatchDeleteMessagesParams{MessageIDs: ids}); err != nil {
				return nil, mapWriteError(err, "gmail_search_messages")
			}
			return map[string]any{
				"account":     acc.Alias,
				"message_ids": ids,
				"count":       len(ids),
				"status":      "permanently_deleted",
			}, nil
		},
	}
}

// toolDeleteDraft permanently deletes an unsent draft.
func toolDeleteDraft(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_draft",
		Description:         "Permanently delete a Gmail draft (irreversible; isolated 'permanent_delete' group).",
		Group:               "permanent_delete",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Permanently delete Gmail draft", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":  map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"draft_id": map[string]any{"type": "string", "description": "Gmail draft ID to permanently delete."},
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
			cur, err := fetchDraftForPreview(ctx, acc.Client.gmail, draftID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return sdkmcp.Preview{
				Summary: fmt.Sprintf("PERMANENTLY delete Gmail draft %s on account %s - irreversible\nTo: %s\nSubject: %s", sdkmcp.QuotePreviewLabel(draftID), formatAccountDisplay(acc), sdkmcp.QuotePreviewLabel(cur.To), sdkmcp.QuotePreviewLabel(cur.Subject)),
				Details: map[string]any{
					"account":       acc.Alias,
					"account_label": acc.Label,
					"draft_id":      draftID,
					"to":            cur.To,
					"subject":       cur.Subject,
					"warning":       "Permanent deletion of a draft cannot be undone.",
				},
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
			if _, _, err := acc.Client.gmail.DeleteDraft(ctx, gmail.DeleteDraftParams{DraftID: draftID}); err != nil {
				return nil, mapWriteError(err, "gmail_list_drafts")
			}
			return map[string]any{"account": acc.Alias, "draft_id": draftID, "status": "permanently_deleted"}, nil
		},
	}
}

// toolDeleteLabel permanently deletes a user-created Gmail label.
func toolDeleteLabel(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_label",
		Description:         "Permanently delete a user-created Gmail label (irreversible; isolated 'permanent_delete' group).",
		Group:               "permanent_delete",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Permanently delete Gmail label", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":  map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"label_id": map[string]any{"type": "string", "description": "Gmail user label ID to permanently delete."},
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
			curName, msgTotal, err := fetchLabelForPreview(ctx, acc.Client.gmail, labelID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return sdkmcp.Preview{
				Summary: fmt.Sprintf("PERMANENTLY delete Gmail label %s (%s) on account %s - irreversible\nMessages carrying label: %d (messages are not deleted)", sdkmcp.QuotePreviewLabel(curName), sdkmcp.QuotePreviewLabel(labelID), formatAccountDisplay(acc), msgTotal),
				Details: map[string]any{
					"account":        acc.Alias,
					"account_label":  acc.Label,
					"label_id":       labelID,
					"label_name":     curName,
					"messages_total": msgTotal,
					"warning":        "Permanent deletion of a label cannot be undone (messages themselves are not deleted).",
				},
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
			if _, _, err := acc.Client.gmail.DeleteLabel(ctx, gmail.DeleteLabelParams{LabelID: labelID}); err != nil {
				return nil, mapWriteError(err, "gmail_list_labels")
			}
			return map[string]any{"account": acc.Alias, "label_id": labelID, "status": "permanently_deleted"}, nil
		},
	}
}
