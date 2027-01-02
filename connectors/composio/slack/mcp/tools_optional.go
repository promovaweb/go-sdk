package slackmcp

import (
	"context"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	slack "github.com/promovaweb/go-sdk/connectors/composio/slack"
)

// writeTools returns the optional "write" group tools (reactions and message updates).
func writeTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		newAddReactionTool(reg),
		newRemoveReactionTool(reg),
		newUpdateMessageTool(reg),
	}
}

// normalizeEmojiName strips surrounding colons from an emoji name.
func normalizeEmojiName(name string) string {
	return strings.Trim(strings.TrimSpace(name), ":")
}

// newAddReactionTool creates slack_add_reaction.
func newAddReactionTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "add_reaction",
		Description:         "Add an emoji reaction to a Slack message. Requires human confirmation.",
		Group:               GroupWrite,
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Add Slack Reaction", true),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"channel", "timestamp", "name"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias (optional when only one account is configured).",
				},
				"channel": map[string]any{
					"type":        "string",
					"description": "Slack channel ID containing the message.",
				},
				"timestamp": map[string]any{
					"type":        "string",
					"description": "Timestamp of the message to react to.",
				},
				"name": map[string]any{
					"type":        "string",
					"description": "Emoji name without colons (for example, thumbsup).",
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
			ts, err := call.RequiredString("timestamp")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			rawEmoji, err := call.RequiredString("name")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			emoji := normalizeEmojiName(rawEmoji)
			if emoji == "" {
				return sdkmcp.Preview{}, sdkmcp.NewToolError("invalid_argument", "Parameter \"name\" must not be empty.", "Provide an emoji name such as thumbsup.")
			}
			ch, err := fetchChannelForPreview(ctx, acc.Client.slack, channelID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			msg, err := fetchMessageForPreview(ctx, acc.Client.slack, channelID, ts, "")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			authorDisplay := resolveAuthorDisplay(ctx, acc.Client.slack, msg.User)
			var b strings.Builder
			fmt.Fprintf(&b, "Add reaction :%s: on Slack\nAccount: %s\nChannel: %s\nMessage timestamp: %s\nAuthor: %s\n",
				sdkmcp.QuotePreviewLabel(emoji),
				formatAccountDisplay(acc),
				formatChannelAudience(ch),
				sdkmcp.QuotePreviewLabel(msg.TS),
				authorDisplay,
			)
			b.WriteString(sdkmcp.FormatPreviewBody("Message", msg.Text))
			return sdkmcp.Preview{
				Summary: b.String(),
				Details: map[string]any{
					"account":   acc.Alias,
					"channel":   ch.ID,
					"timestamp": msg.TS,
					"name":      emoji,
					"author":    authorDisplay,
					"text":      msg.Text,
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
			ts, err := call.RequiredString("timestamp")
			if err != nil {
				return nil, err
			}
			rawEmoji, err := call.RequiredString("name")
			if err != nil {
				return nil, err
			}
			emoji := normalizeEmojiName(rawEmoji)
			if emoji == "" {
				return nil, sdkmcp.NewToolError("invalid_argument", "Parameter \"name\" must not be empty.", "Provide an emoji name such as thumbsup.")
			}
			res, _, err := acc.Client.slack.AddReaction(ctx, slack.AddReactionParams{
				Channel:   strings.TrimSpace(channelID),
				Timestamp: strings.TrimSpace(ts),
				Name:      emoji,
			})
			if err != nil {
				return nil, mapWriteError(err, "slack_get_conversation_history")
			}
			if err := verifyWriteEnvelope(res, channelID, ts); err != nil {
				return nil, err
			}
			return map[string]any{
				"account":   acc.Alias,
				"channel":   strings.TrimSpace(channelID),
				"timestamp": strings.TrimSpace(ts),
				"name":      emoji,
				"added":     true,
				"log_id":    res.LogID,
			}, nil
		},
	}
}

// newRemoveReactionTool creates slack_remove_reaction.
func newRemoveReactionTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "remove_reaction",
		Description:         "Remove an emoji reaction from a Slack message. Requires human confirmation.",
		Group:               GroupWrite,
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Remove Slack Reaction", true),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"channel", "timestamp", "name"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias (optional when only one account is configured).",
				},
				"channel": map[string]any{
					"type":        "string",
					"description": "Slack channel ID containing the message.",
				},
				"timestamp": map[string]any{
					"type":        "string",
					"description": "Timestamp of the message.",
				},
				"name": map[string]any{
					"type":        "string",
					"description": "Emoji name without colons (for example, thumbsup).",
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
			ts, err := call.RequiredString("timestamp")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			rawEmoji, err := call.RequiredString("name")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			emoji := normalizeEmojiName(rawEmoji)
			if emoji == "" {
				return sdkmcp.Preview{}, sdkmcp.NewToolError("invalid_argument", "Parameter \"name\" must not be empty.", "Provide an emoji name such as thumbsup.")
			}
			ch, err := fetchChannelForPreview(ctx, acc.Client.slack, channelID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			msg, err := fetchMessageForPreview(ctx, acc.Client.slack, channelID, ts, "")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			authorDisplay := resolveAuthorDisplay(ctx, acc.Client.slack, msg.User)
			var b strings.Builder
			fmt.Fprintf(&b, "Remove reaction :%s: on Slack\nAccount: %s\nChannel: %s\nMessage timestamp: %s\nAuthor: %s\n",
				sdkmcp.QuotePreviewLabel(emoji),
				formatAccountDisplay(acc),
				formatChannelAudience(ch),
				sdkmcp.QuotePreviewLabel(msg.TS),
				authorDisplay,
			)
			b.WriteString(sdkmcp.FormatPreviewBody("Message", msg.Text))
			return sdkmcp.Preview{
				Summary: b.String(),
				Details: map[string]any{
					"account":   acc.Alias,
					"channel":   ch.ID,
					"timestamp": msg.TS,
					"name":      emoji,
					"author":    authorDisplay,
					"text":      msg.Text,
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
			ts, err := call.RequiredString("timestamp")
			if err != nil {
				return nil, err
			}
			rawEmoji, err := call.RequiredString("name")
			if err != nil {
				return nil, err
			}
			emoji := normalizeEmojiName(rawEmoji)
			if emoji == "" {
				return nil, sdkmcp.NewToolError("invalid_argument", "Parameter \"name\" must not be empty.", "Provide an emoji name such as thumbsup.")
			}
			res, _, err := acc.Client.slack.RemoveReaction(ctx, slack.RemoveReactionParams{
				Channel:   strings.TrimSpace(channelID),
				Timestamp: strings.TrimSpace(ts),
				Name:      emoji,
			})
			if err != nil {
				return nil, mapWriteError(err, "slack_get_conversation_history")
			}
			if err := verifyWriteEnvelope(res, channelID, ts); err != nil {
				return nil, err
			}
			return map[string]any{
				"account":   acc.Alias,
				"channel":   strings.TrimSpace(channelID),
				"timestamp": strings.TrimSpace(ts),
				"name":      emoji,
				"removed":   true,
				"log_id":    res.LogID,
			}, nil
		},
	}
}

// newUpdateMessageTool creates slack_update_message.
func newUpdateMessageTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_message",
		Description:         "Edit the Markdown text of an existing Slack message. Requires human confirmation with full before/after preview.",
		Group:               GroupWrite,
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Update Slack Message", true),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"channel", "ts", "markdown_text"},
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
					"description": "Timestamp of the message to edit.",
				},
				"thread_ts": map[string]any{
					"type":        "string",
					"description": "Optional parent thread timestamp when editing a reply inside a thread.",
				},
				"markdown_text": map[string]any{
					"type":        "string",
					"description": "New Markdown text for the message.",
				},
				"allow_broadcast_mentions": map[string]any{
					"type":        "boolean",
					"description": "Must be true to allow @channel, @here, @everyone, or user-group mentions.",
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
			markdown, err := call.RequiredString("markdown_text")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			allowBroadcast, err := call.Bool("allow_broadcast_mentions")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			mentions := detectBroadcastMentions(markdown)
			if len(mentions) > 0 && !allowBroadcast {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"invalid_argument",
					fmt.Sprintf("Updated message contains broadcast mentions (%s) without allow_broadcast_mentions=true.", strings.Join(mentions, ", ")),
					"Remove the broadcast mention or pass allow_broadcast_mentions=true explicitly.",
				)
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
			fmt.Fprintf(&b, "Update Slack message\nAccount: %s\nChannel: %s\n%s\nMessage timestamp: %s\nAuthor: %s\nAllow broadcast mentions: %t",
				formatAccountDisplay(acc),
				formatChannelAudience(ch),
				formatExternalSharingLine(ch),
				sdkmcp.QuotePreviewLabel(msg.TS),
				authorDisplay,
				allowBroadcast,
			)
			if strings.TrimSpace(threadTS) != "" {
				fmt.Fprintf(&b, "\nThread parent timestamp: %s", sdkmcp.QuotePreviewLabel(strings.TrimSpace(threadTS)))
			}
			if ownerWarn != "" {
				fmt.Fprintf(&b, "\n%s", ownerWarn)
			}
			if len(mentions) > 0 {
				fmt.Fprintf(&b, "\nWARNING: Updated message contains broadcast mentions (%s) that can notify everyone in the channel!", strings.Join(mentions, ", "))
			}
			b.WriteString("\n")
			b.WriteString(sdkmcp.FormatPreviewBody("Current message", msg.Text))
			b.WriteString("\n")
			b.WriteString(sdkmcp.FormatPreviewBody("Updated message", markdown))
			return sdkmcp.Preview{
				Summary: b.String(),
				Details: map[string]any{
					"account":                  acc.Alias,
					"channel":                  ch.ID,
					"ts":                       msg.TS,
					"thread_ts":                strings.TrimSpace(threadTS),
					"author":                   authorDisplay,
					"current_text":             msg.Text,
					"markdown_text":            markdown,
					"allow_broadcast_mentions": allowBroadcast,
					"broadcast_mentions":       mentions,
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
			markdown, err := call.RequiredString("markdown_text")
			if err != nil {
				return nil, err
			}
			allowBroadcast, err := call.Bool("allow_broadcast_mentions")
			if err != nil {
				return nil, err
			}
			mentions := detectBroadcastMentions(markdown)
			if len(mentions) > 0 && !allowBroadcast {
				return nil, sdkmcp.NewToolError(
					"invalid_argument",
					fmt.Sprintf("Updated message contains broadcast mentions (%s) without allow_broadcast_mentions=true.", strings.Join(mentions, ", ")),
					"Remove the broadcast mention or pass allow_broadcast_mentions=true explicitly.",
				)
			}
			res, _, err := acc.Client.slack.UpdateMessage(ctx, slack.UpdateMessageParams{
				Channel:      strings.TrimSpace(channelID),
				Ts:           strings.TrimSpace(ts),
				MarkdownText: markdown,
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
				"updated": true,
				"log_id":  res.LogID,
			}, nil
		},
	}
}
