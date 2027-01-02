package facebookmcp

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	facebook "github.com/promovaweb/go-sdk/connectors/composio/facebook"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// maxMessengerTextChars is the Meta Messenger Platform Send API character limit
// for text messages (2,000 UTF-8 characters).
const maxMessengerTextChars = 2000

// messengerTools builds the isolated "messenger" group (disabled by default;
// enabled only via WithMessenger). Every tool sends a private Messenger message
// to an external person and requires write permission plus human confirmation.
func messengerTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolSendMessage(reg),
	}
}

// toolSendMessage sends a private Facebook Messenger message from a Page to an
// external recipient (PSID), resolving Page and recipient by name in the preview.
func toolSendMessage(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "send_message",
		Description:         "Send a private Messenger message from a Facebook Page to an external person (isolated 'messenger' group; requires confirmation showing Page name, recipient name, external-contact warning, and full message).",
		Group:               GroupMessenger,
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Send Facebook Messenger message", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":        map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"page_id":        map[string]any{"type": "string", "description": "Numeric Facebook Page ID sending the message."},
				"recipient_id":   map[string]any{"type": "string", "description": "Numeric recipient PSID."},
				"message_text":   map[string]any{"type": "string", "description": "Full text message to send."},
				"messaging_type": map[string]any{"type": "string", "description": "Optional messaging type: RESPONSE, UPDATE, or MESSAGE_TAG."},
				"tag":            map[string]any{"type": "string", "description": "Optional Meta message tag (required when messaging_type is MESSAGE_TAG)."},
			},
			"required":             []string{"page_id", "recipient_id", "message_text"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pageID, recipientID, msgText, msgType, tag, err := parseSendMessageArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pageName, err := fetchPageNameForPreview(ctx, acc.Client.fb, pageID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			recipientName, err := resolveRecipientName(ctx, acc.Client.fb, pageID, recipientID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			recipientDisplay := fmt.Sprintf("%s (%s)", sdkmcp.QuotePreviewLabel(recipientName), sdkmcp.QuotePreviewLabel(recipientID))
			typeLabel := msgType
			if typeLabel == "" {
				typeLabel = "RESPONSE"
			}
			tagLabel := "(none)"
			windowNote := "24-hour window: Meta only allows standard Messenger messages within 24 hours of the recipient's last interaction with the Page."
			if tag != "" {
				tagLabel = sdkmcp.QuotePreviewLabel(tag)
				windowNote = "Outside 24-hour window (MESSAGE_TAG=HUMAN_AGENT): permitted only for human support replies within 7 days of the user's message; promotional content is prohibited."
			}
			return sdkmcp.Preview{
				Summary: fmt.Sprintf("SEND private Messenger message from Page %s (%s) on account %s\nWARNING: This sends a direct message to an external person.\nRecipient: %s\nMessaging type: %s | Tag: %s\n%s\n%s",
					sdkmcp.QuotePreviewLabel(pageName), sdkmcp.QuotePreviewLabel(pageID), formatAccountDisplay(acc), recipientDisplay, typeLabel, tagLabel, windowNote,
					sdkmcp.FormatPreviewBody("Message", msgText)),
				Details: map[string]any{
					"account":        acc.Alias,
					"page_id":        pageID,
					"page_name":      pageName,
					"recipient_id":   recipientID,
					"recipient_name": recipientName,
					"messaging_type": typeLabel,
					"tag":            tag,
					"window_policy":  windowNote,
					"message_text":   msgText,
					"warning":        "This sends a private Messenger message directly to an external person.",
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			pageID, recipientID, msgText, msgType, tag, err := parseSendMessageArgs(call)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.fb.SendMessage(ctx, facebook.SendMessageParams{
				PageID:        pageID,
				RecipientID:   recipientID,
				MessageText:   msgText,
				MessagingType: msgType,
				Tag:           tag,
			})
			if err != nil {
				return nil, mapWriteError(err, "facebook_list_conversations")
			}
			msgID, err := verifyWriteReturnedID(res.Data, "facebook_list_conversations", "message_id", "id")
			if err != nil {
				return nil, err
			}
			return map[string]any{
				"account":      acc.Alias,
				"page_id":      pageID,
				"recipient_id": recipientID,
				"message_id":   msgID,
				"status":       "sent",
			}, nil
		},
	}
}

// parseSendMessageArgs validates arguments for send_message.
func parseSendMessageArgs(call sdkmcp.ToolCall) (string, string, string, string, string, error) {
	rawPageID, err := call.String("page_id")
	if err != nil {
		return "", "", "", "", "", err
	}
	pageID, err := validateIdentifier("page_id", rawPageID)
	if err != nil {
		return "", "", "", "", "", err
	}
	rawRecipID, err := call.String("recipient_id")
	if err != nil {
		return "", "", "", "", "", err
	}
	recipientID, err := validateIdentifier("recipient_id", rawRecipID)
	if err != nil {
		return "", "", "", "", "", err
	}
	msgText, err := call.String("message_text")
	if err != nil {
		return "", "", "", "", "", err
	}
	if strings.TrimSpace(msgText) == "" {
		return "", "", "", "", "", sdkmcp.NewToolError(
			"invalid_argument",
			"Parameter \"message_text\" is required.",
			"Provide non-empty message text.",
		)
	}
	if chars := utf8.RuneCountInString(msgText); chars > maxMessengerTextChars {
		return "", "", "", "", "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter \"message_text\" exceeds Meta Messenger limit of %d UTF-8 characters (got %d).", maxMessengerTextChars, chars),
			"Shorten message_text to at most 2,000 characters.",
		)
	}
	rawType, err := call.String("messaging_type")
	if err != nil {
		return "", "", "", "", "", err
	}
	msgType := strings.ToUpper(strings.TrimSpace(rawType))
	if msgType != "" && msgType != "RESPONSE" && msgType != "UPDATE" && msgType != "MESSAGE_TAG" {
		return "", "", "", "", "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter \"messaging_type\" must be RESPONSE, UPDATE, or MESSAGE_TAG (got %q).", rawType),
			"Use RESPONSE, UPDATE, or MESSAGE_TAG.",
		)
	}
	rawTag, err := call.String("tag")
	if err != nil {
		return "", "", "", "", "", err
	}
	tag := strings.ToUpper(strings.TrimSpace(rawTag))
	if tag != "" && msgType != "MESSAGE_TAG" {
		return "", "", "", "", "", sdkmcp.NewToolError(
			"invalid_argument",
			"Parameter \"tag\" can only be supplied when messaging_type is MESSAGE_TAG.",
			"Set messaging_type=\"MESSAGE_TAG\" or omit tag.",
		)
	}
	if msgType == "MESSAGE_TAG" && tag != "HUMAN_AGENT" {
		return "", "", "", "", "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter \"tag\" must be \"HUMAN_AGENT\" when messaging_type is MESSAGE_TAG (got %q; legacy tags CONFIRMED_EVENT_UPDATE, POST_PURCHASE_UPDATE, and ACCOUNT_UPDATE were retired by Meta in April 2026).", rawTag),
			"Use tag=\"HUMAN_AGENT\" with messaging_type=\"MESSAGE_TAG\".",
		)
	}
	return pageID, recipientID, msgText, msgType, tag, nil
}
