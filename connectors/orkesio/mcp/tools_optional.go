package orkesiomcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/connectors/orkesio"
)

// previewField is a label/value pair rendered in confirmation previews.
type previewField struct {
	// label is the human-readable field name.
	label string
	// value is the rendered field value.
	value string
}

// buildPreview formats a header and every non-empty previewField into a clear
// multiline confirmation summary. Every field value is sanitized to a single
// line so untrusted input cannot forge extra preview headers.
func buildPreview(header string, fields ...previewField) sdkmcp.Preview {
	var b strings.Builder
	b.WriteString(sanitizePreviewSingleLine(header, 0))
	for _, f := range fields {
		if f.value == "" {
			continue
		}
		fmt.Fprintf(&b, "\n%s: %s", f.label, sanitizePreviewSingleLine(f.value, 0))
	}
	return sdkmcp.Preview{Summary: b.String()}
}

// buildPreviewWithBody renders single-line metadata fields followed by a
// clearly delimited, "> "-prefixed multiline message body at the end of the preview.
func buildPreviewWithBody(header, body string, fields ...previewField) sdkmcp.Preview {
	base := buildPreview(header, fields...).Summary
	return sdkmcp.Preview{
		Summary: base + "\n" + formatQuotedPreviewBody(body),
	}
}

// formatBoolPtr formats a *bool as "true", "false", or "" when nil.
func formatBoolPtr(v *bool) string {
	if v == nil {
		return ""
	}
	return strconv.FormatBool(*v)
}

// formatIntPtr formats an *int as decimal text or "" when nil.
func formatIntPtr(v *int) string {
	if v == nil {
		return ""
	}
	return strconv.Itoa(*v)
}

// optionalTools returns all optional tools across every group (including the
// isolated "integrations" group). None of these are active unless the caller
// enables their group via sdkmcp.WithGroups(...).
func optionalTools(reg *AccountRegistry, cfg *moduleConfig) []sdkmcp.Tool {
	tools := []sdkmcp.Tool{
		// Account (5 ops)
		toolGetAccountInfo(reg),
		toolUpdateAccountPrivacy(reg),
		// Blocks (3 ops)
		toolListBlocks(reg),
		toolManageBlock(reg),
		// Calls (3 ops)
		toolListCallAgents(reg),
		toolMakeCall(reg),
		toolRejectCall(reg),
		// Chats optional (6 ops)
		toolGetChatPicture(reg),
		toolUpdateChat(reg),
		toolChatAction(reg),
		toolDeleteChat(reg),
		// Contacts optional (2 ops)
		toolSaveContact(reg),
		toolDeleteContact(reg),
		// Labels optional (4 ops)
		toolCreateLabel(reg),
		toolUpdateLabel(reg),
		toolSyncLabels(reg),
		toolDeleteLabel(reg),
		// Leads (9 ops)
		toolListLeads(reg),
		toolGetLeadInfo(reg),
		toolUpdateLead(reg),
		toolUpdateLeadFields(reg),
		toolSaveLeadTag(reg),
		toolDeleteLeadTag(reg),
		// Messages optional (9 ops)
		toolMessageActivity(reg),
		toolGetMessageReceipts(reg),
		toolEditMessage(reg),
		toolMessageAction(reg),
		toolReactMessage(reg),
		toolPinMessage(reg),
		toolUpdatePaymentStatus(reg),
		toolDeleteMessage(reg),
		// Profile (1 op)
		toolUpdateProfile(reg),
		// Queue (4 ops)
		toolGetQueueInfo(reg),
		toolUpdateQueueSettings(reg),
		toolClearQueue(reg),
		// Replies optional (4 ops)
		toolGetReply(reg),
		toolSaveReply(reg),
		toolDeleteReply(reg),
		// StatusPosts (2 ops)
		toolListStatusPosts(reg),
		toolPostStatus(reg),
	}
	tools = append(tools, optionalGroupsAndCampaignsTools(reg)...)
	tools = append(tools, optionalBusinessAndNewslettersTools(reg)...)
	tools = append(tools, optionalIntegrationsTools(reg, cfg)...)
	return tools
}

// toolGetAccountInfo reads privacy, devices, history sync status, or message limits.
func toolGetAccountInfo(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_account_info",
		Description: "Read WhatsApp account settings: privacy, linked devices, history_sync status, or message_limits.",
		Group:       "account",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["kind"],
			"properties": {
				"account": {"type": "string"},
				"kind": {"type": "string", "enum": ["privacy", "devices", "history_sync", "message_limits"]}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Get account info"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			switch argString(call.Arguments, "kind") {
			case "privacy":
				res, _, err := acc.Client.Account.GetPrivacy(ctx)
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "privacy": res}, nil
			case "devices":
				res, _, err := acc.Client.Account.ListDevices(ctx)
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "devices": res}, nil
			case "history_sync":
				res, _, err := acc.Client.Account.HistorySyncStatus(ctx)
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "history_sync": res}, nil
			case "message_limits":
				res, _, err := acc.Client.Account.MessageLimits(ctx)
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "message_limits": res}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: "invalid_argument", Message: "kind must be privacy, devices, history_sync, or message_limits."}
			}
		},
	}
}

// toolUpdateAccountPrivacy updates WhatsApp privacy settings with confirmation.
func toolUpdateAccountPrivacy(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_account_privacy",
		Description:         "Update WhatsApp account privacy settings (partial PATCH; omitted fields are preserved). Requires confirmation.",
		Group:               "account",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"account": {"type": "string"},
				"group_add": {"type": "string"},
				"last_seen": {"type": "string"},
				"status": {"type": "string"},
				"profile_picture": {"type": "string"},
				"read_receipts": {"type": "string"},
				"online": {"type": "string"},
				"call_add": {"type": "string"},
				"default_ephemeral_seconds": {"type": "integer"},
				"link_previews": {"type": "string"},
				"messages": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Update account privacy", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Update WhatsApp account privacy",
				previewField{"Account", acc.Alias},
				previewField{"Group add", argString(call.Arguments, "group_add")},
				previewField{"Last seen", argString(call.Arguments, "last_seen")},
				previewField{"Status", argString(call.Arguments, "status")},
				previewField{"Profile picture", argString(call.Arguments, "profile_picture")},
				previewField{"Read receipts", argString(call.Arguments, "read_receipts")},
				previewField{"Online", argString(call.Arguments, "online")},
				previewField{"Call add", argString(call.Arguments, "call_add")},
				previewField{"Default ephemeral seconds", formatIntPtr(argIntPtr(call.Arguments, "default_ephemeral_seconds"))},
				previewField{"Link previews", argString(call.Arguments, "link_previews")},
				previewField{"Messages", argString(call.Arguments, "messages")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.Account.UpdatePrivacy(ctx, orkesio.InboxPrivacyUpdateParams{
				GroupAdd:                argStringPtr(call.Arguments, "group_add"),
				LastSeen:                argStringPtr(call.Arguments, "last_seen"),
				Status:                  argStringPtr(call.Arguments, "status"),
				ProfilePicture:          argStringPtr(call.Arguments, "profile_picture"),
				ReadReceipts:            argStringPtr(call.Arguments, "read_receipts"),
				Online:                  argStringPtr(call.Arguments, "online"),
				CallAdd:                 argStringPtr(call.Arguments, "call_add"),
				DefaultEphemeralSeconds: argIntPtr(call.Arguments, "default_ephemeral_seconds"),
				LinkPreviews:            argStringPtr(call.Arguments, "link_previews"),
				Messages:                argStringPtr(call.Arguments, "messages"),
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "privacy": res}, nil
		},
	}
}

// toolListBlocks lists blocked contacts on an account.
func toolListBlocks(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_blocks",
		Description: "List blocked WhatsApp contact IDs on an account.",
		Group:       "blocks",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{"type":"object","properties":{"account":{"type":"string"}}}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("List blocked contacts"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			list, _, err := acc.Client.Blocks.List(ctx)
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "blocked": list}, nil
		},
	}
}

// toolManageBlock blocks or unblocks a contact with confirmation.
func toolManageBlock(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "manage_block",
		Description:         "Block or unblock a WhatsApp contact. Requires confirmation.",
		Group:               "blocks",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["action", "contact_id"],
			"properties": {
				"account": {"type": "string"},
				"action": {"type": "string", "enum": ["block", "unblock"]},
				"contact_id": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Block or unblock contact", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Manage WhatsApp contact block",
				previewField{"Account", acc.Alias},
				previewField{"Action", argString(call.Arguments, "action")},
				previewField{"Contact ID", argString(call.Arguments, "contact_id")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			contactID := argString(call.Arguments, "contact_id")
			switch argString(call.Arguments, "action") {
			case "block":
				list, _, err := acc.Client.Blocks.Block(ctx, orkesio.BlockContactParams{ContactID: contactID})
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "blocked": list}, nil
			case "unblock":
				list, _, err := acc.Client.Blocks.Unblock(ctx, contactID)
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "blocked": list}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: "invalid_argument", Message: "action must be block or unblock."}
			}
		},
	}
}

// toolListCallAgents lists configured voice call agents.
func toolListCallAgents(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_call_agents",
		Description: "List voice call agents available for an account.",
		Group:       "calls",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{"type":"object","properties":{"account":{"type":"string"}}}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("List call agents"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			agents, _, err := acc.Client.Calls.ListAgents(ctx)
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "agents": agents}, nil
		},
	}
}

// toolMakeCall places an outgoing WhatsApp voice call with confirmation and
// uncertain_outcome error handling (B4).
func toolMakeCall(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "make_call",
		Description:         "Place an outgoing WhatsApp voice call. Requires confirmation; network or 5xx errors return uncertain_outcome without retrying.",
		Group:               "calls",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["to"],
			"properties": {
				"account": {"type": "string"},
				"to": {"type": "string"},
				"max_seconds": {"type": "integer", "minimum": 1},
				"audio_url": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Place WhatsApp call", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			audioURL, err := validatePublicHTTPSURL("audio_url", argString(call.Arguments, "audio_url"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Place outgoing WhatsApp voice call",
				previewField{"Account", acc.Alias},
				previewField{"To", argString(call.Arguments, "to")},
				previewField{"Max seconds", formatIntPtr(argIntPtr(call.Arguments, "max_seconds"))},
				previewField{"Audio URL", audioURL},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			audioURL, err := validatePublicHTTPSURL("audio_url", argString(call.Arguments, "audio_url"))
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.Calls.Make(ctx, orkesio.CallMakeParams{
				To:         argString(call.Arguments, "to"),
				MaxSeconds: argIntPtr(call.Arguments, "max_seconds"),
				URL:        audioURL,
			})
			if err != nil {
				return nil, translateSendError(err)
			}
			return map[string]any{"account": acc.Alias, "call": res}, nil
		},
	}
}

// toolRejectCall rejects an incoming WhatsApp call with confirmation.
func toolRejectCall(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "reject_call",
		Description:         "Reject an incoming WhatsApp voice call. Requires confirmation.",
		Group:               "calls",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["call_id"],
			"properties": {
				"account": {"type": "string"},
				"call_id": {"type": "string"},
				"chat_id": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Reject WhatsApp call", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Reject incoming WhatsApp call",
				previewField{"Account", acc.Alias},
				previewField{"Call ID", argString(call.Arguments, "call_id")},
				previewField{"Chat ID", argString(call.Arguments, "chat_id")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			if _, err := acc.Client.Calls.Reject(ctx, orkesio.CallRejectParams{
				CallID: argString(call.Arguments, "call_id"),
				ChatID: argString(call.Arguments, "chat_id"),
			}); err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "rejected": true}, nil
		},
	}
}

// toolGetChatPicture fetches the profile picture URL for a chat.
func toolGetChatPicture(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_chat_picture",
		Description: "Fetch the profile picture reference URL for a WhatsApp chat (never returns raw base64).",
		Group:       "chats",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["chat_id"],
			"properties": {
				"account": {"type": "string"},
				"chat_id": {"type": "string"},
				"size": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Get chat picture"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			pic, _, err := acc.Client.Chats.Picture(ctx, argString(call.Arguments, "chat_id"), orkesio.ChatPictureParams{
				Size: argString(call.Arguments, "size"),
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{
				"account": acc.Alias,
				"url":     sanitizeURLForOutput(pic.URL),
			}, nil
		},
	}
}

// toolUpdateChat updates chat metadata (partial PATCH) with confirmation.
func toolUpdateChat(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_chat",
		Description:         "Update chat metadata (assignment, archive, pin, unread, labels, notes). Partial PATCH; omitted fields are preserved. Requires confirmation.",
		Group:               "chats",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["chat_id"],
			"properties": {
				"account": {"type": "string"},
				"chat_id": {"type": "string"},
				"assigned_to": {"type": "string"},
				"ticket_open": {"type": "boolean"},
				"archived": {"type": "boolean"},
				"pinned": {"type": "boolean"},
				"unread": {"type": "boolean"},
				"notes": {"type": "string"},
				"add_labels": {"type": "array", "items": {"type": "string"}},
				"remove_labels": {"type": "array", "items": {"type": "string"}}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Update WhatsApp chat", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Update WhatsApp chat",
				previewField{"Account", acc.Alias},
				previewField{"Chat ID", argString(call.Arguments, "chat_id")},
				previewField{"Assigned to", argString(call.Arguments, "assigned_to")},
				previewField{"Ticket open", formatBoolPtr(argBoolPtr(call.Arguments, "ticket_open"))},
				previewField{"Archived", formatBoolPtr(argBoolPtr(call.Arguments, "archived"))},
				previewField{"Pinned", formatBoolPtr(argBoolPtr(call.Arguments, "pinned"))},
				previewField{"Unread", formatBoolPtr(argBoolPtr(call.Arguments, "unread"))},
				previewField{"Notes", argString(call.Arguments, "notes")},
				previewField{"Add labels", strings.Join(argStringSlice(call.Arguments, "add_labels"), ", ")},
				previewField{"Remove labels", strings.Join(argStringSlice(call.Arguments, "remove_labels"), ", ")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			ch, _, err := acc.Client.Chats.Update(ctx, orkesio.ChatUpdateParams{
				ChatID:       argString(call.Arguments, "chat_id"),
				AssignedTo:   argStringPtr(call.Arguments, "assigned_to"),
				TicketOpen:   argBoolPtr(call.Arguments, "ticket_open"),
				Archived:     argBoolPtr(call.Arguments, "archived"),
				Pinned:       argBoolPtr(call.Arguments, "pinned"),
				Unread:       argBoolPtr(call.Arguments, "unread"),
				Notes:        argStringPtr(call.Arguments, "notes"),
				AddLabels:    argStringSlice(call.Arguments, "add_labels"),
				RemoveLabels: argStringSlice(call.Arguments, "remove_labels"),
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "chat_id": ch.ID}, nil
		},
	}
}

// toolChatAction performs chat utility actions: refresh_notes, request_history,
// or send_presence.
func toolChatAction(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "chat_action",
		Description: "Run a chat utility action: refresh_notes, request_history, or send_presence.",
		Group:       "chats",
		Permission:  sdkmcp.PermissionWrite,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["action", "chat_id"],
			"properties": {
				"account": {"type": "string"},
				"action": {"type": "string", "enum": ["refresh_notes", "request_history", "send_presence"]},
				"chat_id": {"type": "string"},
				"state": {"type": "string", "description": "Presence state for send_presence (composing, recording, paused)."},
				"count": {"type": "integer", "description": "Message count for request_history."}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Run chat action", false),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			chatID := argString(call.Arguments, "chat_id")
			switch argString(call.Arguments, "action") {
			case "refresh_notes":
				res, _, err := acc.Client.Chats.RefreshNotes(ctx, orkesio.ChatRefreshNotesParams{ChatID: chatID})
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "chat_id": chatID, "notes": untrusted("chat_notes", res.Notes)}, nil
			case "request_history":
				res, _, err := acc.Client.Chats.RequestHistory(ctx, orkesio.ChatHistorySyncParams{
					ChatID: chatID,
					Count:  argIntPtr(call.Arguments, "count"),
				})
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "result": res}, nil
			case "send_presence":
				if _, err := acc.Client.Chats.SendPresence(ctx, orkesio.ChatPresenceParams{
					ChatID: chatID,
					State:  argString(call.Arguments, "state"),
				}); err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "chat_id": chatID, "sent": true}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: "invalid_argument", Message: "action must be refresh_notes, request_history, or send_presence."}
			}
		},
	}
}

// toolDeleteChat deletes a conversation (requires delete + confirmation).
func toolDeleteChat(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_chat",
		Description:         "Delete a WhatsApp conversation. Requires delete permission and confirmation.",
		Group:               "chats",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["chat_id"],
			"properties": {
				"account": {"type": "string"},
				"chat_id": {"type": "string"},
				"whatsapp": {"type": "boolean"},
				"local": {"type": "boolean"}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Delete WhatsApp chat", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Delete 1 conversation",
				previewField{"Account", acc.Alias},
				previewField{"Chat ID", argString(call.Arguments, "chat_id")},
				previewField{"Delete on WhatsApp", formatBoolPtr(argBoolPtr(call.Arguments, "whatsapp"))},
				previewField{"Delete locally", formatBoolPtr(argBoolPtr(call.Arguments, "local"))},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			if _, err := acc.Client.Chats.Delete(ctx, argString(call.Arguments, "chat_id"), orkesio.ChatDeleteParams{
				WhatsApp: argBoolPtr(call.Arguments, "whatsapp"),
				Local:    argBoolPtr(call.Arguments, "local"),
			}); err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "deleted": true}, nil
		},
	}
}

// toolSaveContact saves or updates a contact name with confirmation.
func toolSaveContact(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "save_contact",
		Description:         "Save a WhatsApp contact name. Requires confirmation.",
		Group:               "contacts",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["contact_id", "name"],
			"properties": {
				"account": {"type": "string"},
				"contact_id": {"type": "string"},
				"name": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Save WhatsApp contact", true),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Save WhatsApp contact",
				previewField{"Account", acc.Alias},
				previewField{"Contact ID", argString(call.Arguments, "contact_id")},
				previewField{"Name", argString(call.Arguments, "name")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			if _, err := acc.Client.Contacts.Save(ctx, orkesio.ContactSaveParams{
				ContactID: argString(call.Arguments, "contact_id"),
				Name:      argString(call.Arguments, "name"),
			}); err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "saved": true}, nil
		},
	}
}

// toolDeleteContact removes a saved contact with confirmation.
func toolDeleteContact(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_contact",
		Description:         "Delete a saved WhatsApp contact. Requires delete permission and confirmation.",
		Group:               "contacts",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["contact_id"],
			"properties": {
				"account": {"type": "string"},
				"contact_id": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Delete WhatsApp contact", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Delete 1 contact",
				previewField{"Account", acc.Alias},
				previewField{"Contact ID", argString(call.Arguments, "contact_id")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			if _, err := acc.Client.Contacts.Delete(ctx, argString(call.Arguments, "contact_id")); err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "deleted": true}, nil
		},
	}
}

// toolCreateLabel creates a WhatsApp Business label.
func toolCreateLabel(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "create_label",
		Description: "Create a WhatsApp Business label.",
		Group:       "labels",
		Permission:  sdkmcp.PermissionWrite,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["name"],
			"properties": {
				"account": {"type": "string"},
				"name": {"type": "string"},
				"color": {"type": "integer"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Create label", false),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			lb, _, err := acc.Client.Labels.Create(ctx, orkesio.LabelCreateParams{
				Name:  argString(call.Arguments, "name"),
				Color: argIntPtr(call.Arguments, "color"),
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "label_id": lb.ID, "name": untrusted("label_name", lb.Name)}, nil
		},
	}
}

// toolUpdateLabel updates a label using read-modify-write via Labels.List so
// omitted fields are never wiped by PUT /labels (B2).
func toolUpdateLabel(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "update_label",
		Description: "Update a WhatsApp Business label preserving omitted fields.",
		Group:       "labels",
		Permission:  sdkmcp.PermissionWrite,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["label_id"],
			"properties": {
				"account": {"type": "string"},
				"label_id": {"type": "string"},
				"name": {"type": "string"},
				"color": {"type": "integer"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Update label", true),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			labelID := argString(call.Arguments, "label_id")
			name := argString(call.Arguments, "name")
			color := argIntPtr(call.Arguments, "color")

			if name == "" || color == nil {
				existing, _, lErr := acc.Client.Labels.List(ctx)
				if lErr != nil {
					return nil, translateOrkesioError(lErr)
				}
				for _, lb := range existing {
					if lb.ID == labelID {
						if name == "" {
							name = lb.Name
						}
						if color == nil {
							c := lb.Color
							color = &c
						}
						break
					}
				}
			}
			lb, _, err := acc.Client.Labels.Update(ctx, orkesio.LabelUpdateParams{
				LabelID: labelID,
				Name:    name,
				Color:   color,
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "label_id": lb.ID, "name": untrusted("label_name", lb.Name), "color": lb.Color}, nil
		},
	}
}

// toolSyncLabels triggers label synchronization.
func toolSyncLabels(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "sync_labels",
		Description: "Synchronize WhatsApp Business labels.",
		Group:       "labels",
		Permission:  sdkmcp.PermissionWrite,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"account": {"type": "string"},
				"full": {"type": "boolean"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Sync labels", true),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.Labels.Sync(ctx, orkesio.LabelSyncParams{
				Full: argBoolPtr(call.Arguments, "full"),
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "status": res.Status, "full": res.Full}, nil
		},
	}
}

// toolDeleteLabel deletes a label with confirmation.
func toolDeleteLabel(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_label",
		Description:         "Delete a WhatsApp Business label. Requires delete permission and confirmation.",
		Group:               "labels",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["label_id"],
			"properties": {
				"account": {"type": "string"},
				"label_id": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Delete label", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Delete 1 label",
				previewField{"Account", acc.Alias},
				previewField{"Label ID", argString(call.Arguments, "label_id")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			if _, err := acc.Client.Labels.Delete(ctx, argString(call.Arguments, "label_id")); err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "deleted": true}, nil
		},
	}
}

// toolListLeads lists CRM leads wrapping external lead fields in untrusted_content.
func toolListLeads(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_leads",
		Description: "List CRM leads on an account. Lead names, emails, and custom fields are returned as untrusted_content.",
		Group:       "leads",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"account": {"type": "string"},
				"limit": {"type": "integer", "minimum": 1, "maximum": 100},
				"cursor": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("List leads"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			limit := argInt(call.Arguments, "limit")
			if limit <= 0 || limit > 100 {
				limit = 20
			}
			page, _, err := acc.Client.Leads.List(ctx, orkesio.LeadListParams{
				ListOptions: orkesio.ListOptions{Limit: limit, Cursor: argString(call.Arguments, "cursor")},
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			items := make([]map[string]any, 0, len(page.Items))
			for _, ld := range page.Items {
				items = append(items, map[string]any{
					"lead_id": ld.ID,
					"phone":   ld.Phone,
					"status":  ld.Status,
					"name":    untrusted("lead_field", ld.Name),
					"email":   untrusted("lead_field", ld.Email),
					"notes":   untrusted("lead_field", ld.Notes),
					"tags":    ld.Tags,
				})
			}
			return map[string]any{"account": acc.Alias, "leads": items, "next_cursor": page.NextCursor, "has_more": page.NextCursor != ""}, nil
		},
	}
}

// toolGetLeadInfo reads a single lead, lead field definitions, or lead tags.
func toolGetLeadInfo(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_lead_info",
		Description: "Read a single lead (kind=lead), custom lead field definitions (kind=fields), or lead tags (kind=tags).",
		Group:       "leads",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["kind"],
			"properties": {
				"account": {"type": "string"},
				"kind": {"type": "string", "enum": ["lead", "fields", "tags"]},
				"chat_id": {"type": "string", "description": "Required when kind=lead."}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Get lead info"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			switch argString(call.Arguments, "kind") {
			case "lead":
				ld, _, err := acc.Client.Leads.Get(ctx, argString(call.Arguments, "chat_id"))
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{
					"account": acc.Alias,
					"lead_id": ld.ID,
					"phone":   ld.Phone,
					"status":  ld.Status,
					"name":    untrusted("lead_field", ld.Name),
					"email":   untrusted("lead_field", ld.Email),
					"notes":   untrusted("lead_field", ld.Notes),
				}, nil
			case "fields":
				fields, _, err := acc.Client.Leads.GetFields(ctx)
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "fields": fields}, nil
			case "tags":
				tags, _, err := acc.Client.Leads.ListTags(ctx)
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "tags": tags}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: "invalid_argument", Message: "kind must be lead, fields, or tags."}
			}
		},
	}
}

// toolUpdateLead updates a single CRM lead (partial PATCH; omitted fields are
// preserved and never wiped).
func toolUpdateLead(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "update_lead",
		Description: "Update a CRM lead (partial PATCH; omitted fields are preserved).",
		Group:       "leads",
		Permission:  sdkmcp.PermissionWrite,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["chat_id"],
			"properties": {
				"account": {"type": "string"},
				"chat_id": {"type": "string"},
				"name": {"type": "string"},
				"email": {"type": "string"},
				"status": {"type": "string"},
				"notes": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Update lead", false),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			ld, _, err := acc.Client.Leads.Update(ctx, orkesio.LeadUpdateParams{
				ChatID: argString(call.Arguments, "chat_id"),
				Name:   argStringPtr(call.Arguments, "name"),
				Email:  argStringPtr(call.Arguments, "email"),
				Status: argStringPtr(call.Arguments, "status"),
				Notes:  argStringPtr(call.Arguments, "notes"),
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "lead_id": ld.ID, "status": ld.Status}, nil
		},
	}
}

// toolUpdateLeadFields updates custom CRM lead field definitions (affects the
// whole inbox schema, so it requires confirmation).
func toolUpdateLeadFields(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_lead_fields",
		Description:         "Update custom CRM lead field definitions for the inbox. Requires confirmation.",
		Group:               "leads",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["fields"],
			"properties": {
				"account": {"type": "string"},
				"fields": {"type": "object", "additionalProperties": {"type": "string"}}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Update lead field definitions", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			fields := argStringMap(call.Arguments, "fields")
			parts := make([]string, 0, len(fields))
			for k, v := range fields {
				parts = append(parts, fmt.Sprintf("%s=%s", k, quoteUntrustedPreviewLabel(v)))
			}
			return buildPreview("Update inbox custom lead field definitions",
				previewField{"Account", acc.Alias},
				previewField{"Fields", strings.Join(parts, ", ")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			defs, _, err := acc.Client.Leads.UpdateFields(ctx, argStringMap(call.Arguments, "fields"))
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "fields": defs}, nil
		},
	}
}

// toolSaveLeadTag creates or updates a lead tag.
func toolSaveLeadTag(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "save_lead_tag",
		Description: "Create or update a CRM lead tag.",
		Group:       "leads",
		Permission:  sdkmcp.PermissionWrite,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["action"],
			"properties": {
				"account": {"type": "string"},
				"action": {"type": "string", "enum": ["create", "update"]},
				"tag_id": {"type": "string"},
				"name": {"type": "string"},
				"board": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Save lead tag", false),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			switch argString(call.Arguments, "action") {
			case "create":
				tag, _, err := acc.Client.Leads.CreateTag(ctx, orkesio.LeadTagCreateParams{
					Name:  argString(call.Arguments, "name"),
					Board: argString(call.Arguments, "board"),
				})
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "tag": tag}, nil
			case "update":
				tag, _, err := acc.Client.Leads.UpdateTag(ctx, orkesio.LeadTagUpdateParams{
					TagID: argString(call.Arguments, "tag_id"),
					Name:  argStringPtr(call.Arguments, "name"),
					Board: argStringPtr(call.Arguments, "board"),
				})
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "tag": tag}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: "invalid_argument", Message: "action must be create or update."}
			}
		},
	}
}

// toolDeleteLeadTag deletes a lead tag with confirmation.
func toolDeleteLeadTag(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_lead_tag",
		Description:         "Delete a CRM lead tag. Requires delete permission and confirmation.",
		Group:               "leads",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["tag_id"],
			"properties": {
				"account": {"type": "string"},
				"tag_id": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Delete lead tag", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Delete 1 lead tag",
				previewField{"Account", acc.Alias},
				previewField{"Tag ID", argString(call.Arguments, "tag_id")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			if _, err := acc.Client.Leads.DeleteTag(ctx, argString(call.Arguments, "tag_id")); err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "deleted": true}, nil
		},
	}
}

// toolMessageActivity returns recent message activity summary (optional per A1).
func toolMessageActivity(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "message_activity",
		Description: "Get a recent message activity summary for a WhatsApp account.",
		Group:       "messages",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{"type":"object","properties":{"account":{"type":"string"}}}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Get message activity"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			act, _, err := acc.Client.Messages.Activity(ctx)
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "activity": act}, nil
		},
	}
}

// toolGetMessageReceipts lists delivery/read receipts for a message.
func toolGetMessageReceipts(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_message_receipts",
		Description: "List delivery and read receipts for a WhatsApp message.",
		Group:       "messages",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["message_id"],
			"properties": {
				"account": {"type": "string"},
				"message_id": {"type": "string"},
				"status": {"type": "string"},
				"limit": {"type": "integer", "minimum": 1, "maximum": 100},
				"cursor": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Get message receipts"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			limit := argInt(call.Arguments, "limit")
			if limit <= 0 || limit > 100 {
				limit = 20
			}
			res, _, err := acc.Client.Messages.Receipts(ctx, argString(call.Arguments, "message_id"), orkesio.MessageReceiptsParams{
				ListOptions: orkesio.ListOptions{Limit: limit, Cursor: argString(call.Arguments, "cursor")},
				Status:      argString(call.Arguments, "status"),
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "receipts": res}, nil
		},
	}
}

// toolEditMessage edits a previously sent message (requires confirmation).
func toolEditMessage(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "edit_message",
		Description:         "Edit a sent WhatsApp message. Always requires confirmation showing full new text.",
		Group:               "messages",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["message_id", "text"],
			"properties": {
				"account": {"type": "string"},
				"message_id": {"type": "string"},
				"text": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Edit WhatsApp message", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreviewWithBody("Edit WhatsApp message", argString(call.Arguments, "text"),
				previewField{"Account", acc.Alias},
				previewField{"Message ID", argString(call.Arguments, "message_id")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			msg, _, err := acc.Client.Messages.Edit(ctx, orkesio.MessageEditParams{
				MessageID: argString(call.Arguments, "message_id"),
				Text:      argString(call.Arguments, "text"),
			})
			if err != nil {
				return nil, translateSendError(err)
			}
			return map[string]any{"account": acc.Alias, "message_id": msg.ID, "status": msg.Status}, nil
		},
	}
}

// toolMessageAction runs local/internal message actions (mark_read or reload)
// that do not alter what other participants see.
func toolMessageAction(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "message_action",
		Description: "Run a message utility action: mark_read or reload.",
		Group:       "messages",
		Permission:  sdkmcp.PermissionWrite,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["action"],
			"properties": {
				"account": {"type": "string"},
				"action": {"type": "string", "enum": ["mark_read", "reload"]},
				"message_id": {"type": "string"},
				"message_ids": {"type": "array", "items": {"type": "string"}}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Run message action", false),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			msgID := argString(call.Arguments, "message_id")
			switch argString(call.Arguments, "action") {
			case "mark_read":
				ids := argStringSlice(call.Arguments, "message_ids")
				if len(ids) == 0 && msgID != "" {
					ids = []string{msgID}
				}
				if _, _, err := acc.Client.Messages.MarkRead(ctx, orkesio.MessageReadParams{MessageIDs: ids}); err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "marked_read": len(ids)}, nil
			case "reload":
				if _, err := acc.Client.Messages.Reload(ctx, orkesio.MessageReloadParams{MessageID: msgID}); err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "message_id": msgID, "reloaded": true}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: "invalid_argument", Message: "action must be mark_read or reload."}
			}
		},
	}
}

// toolReactMessage sends a visible emoji reaction on a message (requires confirmation).
func toolReactMessage(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "react_message",
		Description:         "Send a visible emoji reaction to a WhatsApp message. Requires confirmation.",
		Group:               "messages",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["message_id", "emoji"],
			"properties": {
				"account": {"type": "string"},
				"message_id": {"type": "string"},
				"emoji": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("React to WhatsApp message", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("React to WhatsApp message",
				previewField{"Account", acc.Alias},
				previewField{"Message ID", argString(call.Arguments, "message_id")},
				previewField{"Emoji", argString(call.Arguments, "emoji")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.Messages.React(ctx, orkesio.MessageReactParams{
				MessageID: argString(call.Arguments, "message_id"),
				Emoji:     argString(call.Arguments, "emoji"),
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "message_id": res.ID}, nil
		},
	}
}

// toolPinMessage pins or unpins a message visibly in a conversation (requires confirmation).
func toolPinMessage(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "pin_message",
		Description:         "Pin or unpin a WhatsApp message visibly in the conversation. Requires confirmation.",
		Group:               "messages",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["message_id"],
			"properties": {
				"account": {"type": "string"},
				"message_id": {"type": "string"},
				"pin": {"type": "boolean"},
				"duration_days": {"type": "integer", "minimum": 1}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Pin WhatsApp message", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Pin or unpin WhatsApp message",
				previewField{"Account", acc.Alias},
				previewField{"Message ID", argString(call.Arguments, "message_id")},
				previewField{"Pin", formatBoolPtr(argBoolPtr(call.Arguments, "pin"))},
				previewField{"Duration days", formatIntPtr(argIntPtr(call.Arguments, "duration_days"))},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			msgID := argString(call.Arguments, "message_id")
			pinVal := true
			if b := argBoolPtr(call.Arguments, "pin"); b != nil {
				pinVal = *b
			}
			if _, _, err := acc.Client.Messages.Pin(ctx, orkesio.MessagePinParams{
				MessageID:    msgID,
				Pin:          pinVal,
				DurationDays: argIntPtr(call.Arguments, "duration_days"),
			}); err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "message_id": msgID, "pinned": pinVal}, nil
		},
	}
}

// toolUpdatePaymentStatus sends a visible payment status update on a payment
// message (requires confirmation).
func toolUpdatePaymentStatus(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_payment_status",
		Description:         "Update the visible payment status of a WhatsApp payment message. Requires confirmation.",
		Group:               "messages",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["message_id"],
			"properties": {
				"account": {"type": "string"},
				"message_id": {"type": "string"},
				"status": {"type": "string"},
				"paid": {"type": "boolean"},
				"note": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Update payment status", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Update visible payment status",
				previewField{"Account", acc.Alias},
				previewField{"Message ID", argString(call.Arguments, "message_id")},
				previewField{"Status", argString(call.Arguments, "status")},
				previewField{"Paid", formatBoolPtr(argBoolPtr(call.Arguments, "paid"))},
				previewField{"Note", argString(call.Arguments, "note")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.Messages.UpdatePaymentStatus(ctx, orkesio.PaymentStatusUpdateParams{
				MessageID: argString(call.Arguments, "message_id"),
				Status:    argString(call.Arguments, "status"),
				Paid:      argBoolPtr(call.Arguments, "paid"),
				Note:      argString(call.Arguments, "note"),
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "payment": res}, nil
		},
	}
}

// toolDeleteMessage deletes a message (requires delete + confirmation).
func toolDeleteMessage(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_message",
		Description:         "Delete a WhatsApp message. Requires delete permission and confirmation.",
		Group:               "messages",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["message_id"],
			"properties": {
				"account": {"type": "string"},
				"message_id": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Delete WhatsApp message", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Delete 1 message",
				previewField{"Account", acc.Alias},
				previewField{"Message ID", argString(call.Arguments, "message_id")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			if _, err := acc.Client.Messages.Delete(ctx, argString(call.Arguments, "message_id")); err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "deleted": true}, nil
		},
	}
}

// toolUpdateProfile changes public WhatsApp profile name/about (requires confirmation).
func toolUpdateProfile(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_profile",
		Description:         "Update the public WhatsApp profile name or about text. Requires confirmation.",
		Group:               "profile",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"account": {"type": "string"},
				"name": {"type": "string"},
				"about": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Update WhatsApp profile", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Update public WhatsApp profile",
				previewField{"Account", acc.Alias},
				previewField{"Name", argString(call.Arguments, "name")},
				previewField{"About", argString(call.Arguments, "about")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.Profile.Update(ctx, orkesio.InboxProfileUpdateParams{
				Name:  argStringPtr(call.Arguments, "name"),
				About: argStringPtr(call.Arguments, "about"),
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "profile_name": untrusted("profile_name", res.ProfileName)}, nil
		},
	}
}

// toolGetQueueInfo inspects the outgoing message queue or its delay settings.
func toolGetQueueInfo(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_queue_info",
		Description: "Inspect the outgoing send queue (kind=queue) or delay settings (kind=settings).",
		Group:       "queue",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["kind"],
			"properties": {
				"account": {"type": "string"},
				"kind": {"type": "string", "enum": ["queue", "settings"]}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Get send queue info"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			switch argString(call.Arguments, "kind") {
			case "queue":
				q, _, err := acc.Client.Queue.Get(ctx)
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "queue": q}, nil
			case "settings":
				s, _, err := acc.Client.Queue.Settings(ctx)
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "settings": s}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: "invalid_argument", Message: "kind must be queue or settings."}
			}
		},
	}
}

// toolUpdateQueueSettings updates outgoing queue delay settings with confirmation.
func toolUpdateQueueSettings(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_queue_settings",
		Description:         "Update outgoing send queue delay settings (partial PATCH). Requires confirmation.",
		Group:               "queue",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"account": {"type": "string"},
				"delay_min_seconds": {"type": "integer", "minimum": 0},
				"delay_max_seconds": {"type": "integer", "minimum": 0}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Update queue settings", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Update send queue delay settings",
				previewField{"Account", acc.Alias},
				previewField{"Delay min seconds", formatIntPtr(argIntPtr(call.Arguments, "delay_min_seconds"))},
				previewField{"Delay max seconds", formatIntPtr(argIntPtr(call.Arguments, "delay_max_seconds"))},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.Queue.UpdateSettings(ctx, orkesio.QueueSettings{
				DelayMinSeconds: argIntPtr(call.Arguments, "delay_min_seconds"),
				DelayMaxSeconds: argIntPtr(call.Arguments, "delay_max_seconds"),
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "settings": res}, nil
		},
	}
}

// toolClearQueue clears pending outgoing messages with confirmation.
func toolClearQueue(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "clear_queue",
		Description:         "Cancel all pending messages in the outgoing send queue. Requires delete permission and confirmation.",
		Group:               "queue",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema:         json.RawMessage(`{"type":"object","properties":{"account":{"type":"string"}}}`),
		Annotations:         sdkmcp.DestructiveAnnotations("Clear send queue", false),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pending := "unknown"
			if q, _, qErr := acc.Client.Queue.Get(ctx); qErr == nil {
				pending = strconv.Itoa(q.Pending)
			}
			return buildPreview("Clear outgoing send queue",
				previewField{"Account", acc.Alias},
				previewField{"Pending messages", pending},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.Queue.Clear(ctx)
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "canceled": res.Canceled}, nil
		},
	}
}

// toolGetReply fetches a single quick reply.
func toolGetReply(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_reply",
		Description: "Fetch a single quick reply by reply_id.",
		Group:       "replies",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["reply_id"],
			"properties": {
				"account": {"type": "string"},
				"reply_id": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Get quick reply"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			rp, _, err := acc.Client.Replies.Get(ctx, argString(call.Arguments, "reply_id"))
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "reply": rp}, nil
		},
	}
}

// toolSaveReply creates or updates a quick reply.
func toolSaveReply(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "save_reply",
		Description: "Create or update a quick reply template.",
		Group:       "replies",
		Permission:  sdkmcp.PermissionWrite,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["action"],
			"properties": {
				"account": {"type": "string"},
				"action": {"type": "string", "enum": ["create", "update"]},
				"reply_id": {"type": "string"},
				"shortcut": {"type": "string"},
				"text": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Save quick reply", false),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			text := argString(call.Arguments, "text")
			switch argString(call.Arguments, "action") {
			case "create":
				rp, _, err := acc.Client.Replies.Create(ctx, orkesio.ReplyCreateParams{
					Shortcut: argString(call.Arguments, "shortcut"),
					Message:  &orkesio.ReplyMessage{Type: "text", Text: text},
				})
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "reply_id": rp.ID, "shortcut": rp.Shortcut}, nil
			case "update":
				params := orkesio.ReplyUpdateParams{
					ReplyID:  argString(call.Arguments, "reply_id"),
					Shortcut: argStringPtr(call.Arguments, "shortcut"),
				}
				if text != "" {
					params.Message = &orkesio.ReplyMessage{Type: "text", Text: text}
				}
				rp, _, err := acc.Client.Replies.Update(ctx, params)
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "reply_id": rp.ID, "shortcut": rp.Shortcut}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: "invalid_argument", Message: "action must be create or update."}
			}
		},
	}
}

// toolDeleteReply deletes a quick reply with confirmation.
func toolDeleteReply(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_reply",
		Description:         "Delete a quick reply. Requires delete permission and confirmation.",
		Group:               "replies",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["reply_id"],
			"properties": {
				"account": {"type": "string"},
				"reply_id": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Delete quick reply", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Delete 1 quick reply",
				previewField{"Account", acc.Alias},
				previewField{"Reply ID", argString(call.Arguments, "reply_id")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			if _, err := acc.Client.Replies.Delete(ctx, argString(call.Arguments, "reply_id")); err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "deleted": true}, nil
		},
	}
}

// toolListStatusPosts lists recent WhatsApp Status posts.
func toolListStatusPosts(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_status_posts",
		Description: "List recent WhatsApp Status posts.",
		Group:       "status_posts",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"account": {"type": "string"},
				"limit": {"type": "integer", "minimum": 1, "maximum": 100},
				"cursor": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("List status posts"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			limit := argInt(call.Arguments, "limit")
			if limit <= 0 || limit > 100 {
				limit = 20
			}
			page, _, err := acc.Client.StatusPosts.List(ctx, orkesio.ListOptions{
				Limit:  limit,
				Cursor: argString(call.Arguments, "cursor"),
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			posts := make([]map[string]any, 0, len(page.Items))
			for _, m := range page.Items {
				posts = append(posts, map[string]any{
					"message_id": m.ID,
					"type":       m.Type,
					"text":       untrusted("status_post", m.Text),
					"timestamp":  formatTimeRFC3339(m.SentAt),
				})
			}
			return map[string]any{"account": acc.Alias, "posts": posts, "next_cursor": page.NextCursor, "has_more": page.NextCursor != ""}, nil
		},
	}
}

// toolPostStatus publishes a WhatsApp Status post (requires confirmation +
// uncertain_outcome on network/5xx error per B4).
func toolPostStatus(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "post_status",
		Description:         "Publish a WhatsApp Status post visible to contacts. Requires confirmation; network or 5xx errors return uncertain_outcome without retrying.",
		Group:               "status_posts",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["type"],
			"properties": {
				"account": {"type": "string"},
				"type": {"type": "string", "enum": ["text", "image", "video", "audio"]},
				"text": {"type": "string"},
				"media_url": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Post WhatsApp status", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			mediaURL, err := validatePublicHTTPSURL("media_url", argString(call.Arguments, "media_url"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreviewWithBody("Publish WhatsApp Status", argString(call.Arguments, "text"),
				previewField{"Account", acc.Alias},
				previewField{"Type", argString(call.Arguments, "type")},
				previewField{"Media URL", mediaURL},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			mediaURL, err := validatePublicHTTPSURL("media_url", argString(call.Arguments, "media_url"))
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.StatusPosts.Post(ctx, orkesio.StatusPostCreateParams{
				Type: argString(call.Arguments, "type"),
				Text: argString(call.Arguments, "text"),
				URL:  mediaURL,
			})
			if err != nil {
				return nil, translateSendError(err)
			}
			return map[string]any{"account": acc.Alias, "message_id": res.Message.ID, "status": res.Message.Status}, nil
		},
	}
}
