package slackmcp

import (
	"context"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	slack "github.com/promovaweb/go-sdk/connectors/composio/slack"
)

// deleteTools returns the isolated "delete" group tools (disabled by default;
// enabled via WithDeleteMessage).
func deleteTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		newDeleteMessageTool(reg),
	}
}

// newDeleteMessageTool creates slack_delete_message.
func newDeleteMessageTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_message",
		Description:         "Permanently delete a Slack message from a channel or DM. Disabled by default (requires WithDeleteMessage) and requires human confirmation.",
		Group:               GroupDelete,
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Delete Slack Message", true),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"channel", "ts"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias (optional when only one account is configured).",
				},
				"channel": map[string]any{
					"type":        "string",
					"description": "Slack channel ID containing the message.",
				},
				"ts": map[string]any{
					"type":        "string",
					"description": "Timestamp of the message to permanently delete.",
				},
				"thread_ts": map[string]any{
					"type":        "string",
					"description": "Optional parent thread timestamp when deleting a reply inside a thread.",
				},
			},
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			channelID, err := call.RequiredString("channel")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			ts, err := call.RequiredString("ts")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			threadTS, err := call.String("thread_ts")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			ch, err := fetchChannelForPreview(ctx, acc.Client.slack, channelID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			msg, err := fetchMessageForPreview(ctx, acc.Client.slack, channelID, ts, threadTS)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			authorDisplay := resolveAuthorDisplay(ctx, acc.Client.slack, msg.User)
			ownerWarn := formatAuthorOwnershipWarning(ctx, acc.Client.slack, msg.User, authorDisplay)
			var b strings.Builder
			fmt.Fprintf(&b, "PERMANENTLY DELETE Slack message (cannot be undone)\nAccount: %s\nChannel: %s\nMessage timestamp: %s\nAuthor: %s",
				formatAccountDisplay(acc),
				formatChannelAudience(ch),
				sdkmcp.QuotePreviewLabel(msg.TS),
				authorDisplay,
			)
			if strings.TrimSpace(threadTS) != "" {
				fmt.Fprintf(&b, "\nThread parent timestamp: %s", sdkmcp.QuotePreviewLabel(strings.TrimSpace(threadTS)))
			}
			if ownerWarn != "" {
				fmt.Fprintf(&b, "\n%s", ownerWarn)
			}
			if msg.ReplyCount > 0 {
				fmt.Fprintf(&b, "\nThread replies: %d — WARNING: deleting this parent message leaves its %d thread replies as an orphaned thread (replies remain visible in the thread, not deleted).", msg.ReplyCount, msg.ReplyCount)
			} else {
				b.WriteString("\nThread replies: 0")
			}
			b.WriteString("\n")
			b.WriteString(sdkmcp.FormatPreviewBody("Message to delete", msg.Text))
			return sdkmcp.Preview{
				Summary: b.String(),
				Details: map[string]any{
					"account":     acc.Alias,
					"channel":     ch.ID,
					"ts":          msg.TS,
					"thread_ts":   strings.TrimSpace(threadTS),
					"user":        msg.User,
					"author":      authorDisplay,
					"reply_count": msg.ReplyCount,
					"text":        msg.Text,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			channelID, err := call.RequiredString("channel")
			if err != nil {
				return nil, err
			}
			ts, err := call.RequiredString("ts")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.slack.DeleteMessage(ctx, slack.DeleteMessageParams{
				Channel: strings.TrimSpace(channelID),
				Ts:      strings.TrimSpace(ts),
			})
			if err != nil {
				return nil, mapWriteError(err, "slack_get_conversation_history")
			}
			if err := verifyWriteEnvelope(res, channelID, ts); err != nil {
				return nil, err
			}
			return map[string]any{
				"account": acc.Alias,
				"channel": strings.TrimSpace(channelID),
				"ts":      strings.TrimSpace(ts),
				"deleted": true,
				"log_id":  res.LogID,
			}, nil
		},
	}
}
