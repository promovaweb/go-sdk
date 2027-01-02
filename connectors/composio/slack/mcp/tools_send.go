package slackmcp

import (
	"context"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	slack "github.com/promovaweb/go-sdk/connectors/composio/slack"
)

// sendTools returns the isolated "send" group tools (disabled by default;
// enabled via WithSendMessage).
func sendTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		newSendMessageTool(reg),
		newReplyThreadTool(reg),
	}
}

// formatOptionalBool renders an optional bool pointer for human previews.
func formatOptionalBool(v *bool) string {
	if v == nil {
		return "default"
	}
	if *v {
		return "true"
	}
	return "false"
}

// newSendMessageTool creates slack_send_message.
func newSendMessageTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "send_message",
		Description:         "Send a Markdown message to a Slack channel or DM conversation as the connected user. Disabled by default (requires WithSendMessage) and requires human confirmation.",
		Group:               GroupSend,
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Send Slack Message", false),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"channel", "markdown"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias (optional when only one account is configured).",
				},
				"channel": map[string]any{
					"type":        "string",
					"description": "Destination Slack channel or DM conversation ID.",
				},
				"markdown": map[string]any{
					"type":        "string",
					"description": "Message body in Slack Markdown.",
				},
				"allow_broadcast_mentions": map[string]any{
					"type":        "boolean",
					"description": "Must be true to allow @channel, @here, @everyone, or user-group mentions.",
				},
				"unfurl_links": map[string]any{
					"type":        "boolean",
					"description": "Control link preview unfurling (optional).",
				},
				"unfurl_media": map[string]any{
					"type":        "boolean",
					"description": "Control media preview unfurling (optional).",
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
			markdown, err := call.RequiredString("markdown")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			allowBroadcast, err := call.Bool("allow_broadcast_mentions")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			unfurlLinks, err := call.BoolPtr("unfurl_links")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			unfurlMedia, err := call.BoolPtr("unfurl_media")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			mentions := detectBroadcastMentions(markdown)
			if len(mentions) > 0 && !allowBroadcast {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"invalid_argument",
					fmt.Sprintf("Message contains broadcast mentions (%s) without allow_broadcast_mentions=true.", strings.Join(mentions, ", ")),
					"Remove the broadcast mention or pass allow_broadcast_mentions=true explicitly.",
				)
			}
			ch, err := fetchChannelForPreview(ctx, acc.Client.slack, channelID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			var b strings.Builder
			fmt.Fprintf(&b, "Send Slack message (as connected user)\nAccount: %s\nChannel: %s\n%s\nAllow broadcast mentions: %t\nUnfurl links: %s\nUnfurl media: %s",
				formatAccountDisplay(acc),
				formatChannelAudience(ch),
				formatExternalSharingLine(ch),
				allowBroadcast,
				formatOptionalBool(unfurlLinks),
				formatOptionalBool(unfurlMedia),
			)
			if len(mentions) > 0 {
				fmt.Fprintf(&b, "\nWARNING: Message contains broadcast mentions (%s) that will notify everyone in this channel!", strings.Join(mentions, ", "))
			}
			b.WriteString("\n")
			b.WriteString(sdkmcp.FormatPreviewBody("Message", markdown))
			return sdkmcp.Preview{
				Summary: b.String(),
				Details: map[string]any{
					"account":                  acc.Alias,
					"channel":                  ch.ID,
					"channel_name":             ch.Name,
					"visibility":               ch.Visibility,
					"num_members":              ch.NumMembers,
					"has_num_members":          ch.HasNumMembers,
					"allow_broadcast_mentions": allowBroadcast,
					"broadcast_mentions":       mentions,
					"unfurl_links":             unfurlLinks,
					"unfurl_media":             unfurlMedia,
					"markdown":                 markdown,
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
			markdown, err := call.RequiredString("markdown")
			if err != nil {
				return nil, err
			}
			allowBroadcast, err := call.Bool("allow_broadcast_mentions")
			if err != nil {
				return nil, err
			}
			unfurlLinks, err := call.BoolPtr("unfurl_links")
			if err != nil {
				return nil, err
			}
			unfurlMedia, err := call.BoolPtr("unfurl_media")
			if err != nil {
				return nil, err
			}
			mentions := detectBroadcastMentions(markdown)
			if len(mentions) > 0 && !allowBroadcast {
				return nil, sdkmcp.NewToolError(
					"invalid_argument",
					fmt.Sprintf("Message contains broadcast mentions (%s) without allow_broadcast_mentions=true.", strings.Join(mentions, ", ")),
					"Remove the broadcast mention or pass allow_broadcast_mentions=true explicitly.",
				)
			}
			res, err := acc.Client.slack.WriteMessage(ctx, slack.WriteMessageRequest{
				Channel:                strings.TrimSpace(channelID),
				Markdown:               markdown,
				UnfurlLinks:            unfurlLinks,
				UnfurlMedia:            unfurlMedia,
				AllowBroadcastMentions: allowBroadcast,
			})
			if err != nil {
				return nil, mapWriteError(err, "slack_get_conversation_history")
			}
			return map[string]any{
				"account": acc.Alias,
				"channel": res.Channel,
				"ts":      res.TS,
				"sent":    true,
				"log_id":  res.LogID,
			}, nil
		},
	}
}

// newReplyThreadTool creates slack_reply_thread.
func newReplyThreadTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "reply_thread",
		Description:         "Reply in an existing Slack thread as the connected user. Disabled by default (requires WithSendMessage) and requires human confirmation.",
		Group:               GroupSend,
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Reply to Slack Thread", false),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"channel", "thread_ts", "markdown"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias (optional when only one account is configured).",
				},
				"channel": map[string]any{
					"type":        "string",
					"description": "Slack channel ID containing the thread.",
				},
				"thread_ts": map[string]any{
					"type":        "string",
					"description": "Timestamp of the parent message in the thread.",
				},
				"markdown": map[string]any{
					"type":        "string",
					"description": "Reply body in Slack Markdown.",
				},
				"broadcast_to_channel": map[string]any{
					"type":        "boolean",
					"description": "Also post the threaded reply to the main channel when true.",
				},
				"allow_broadcast_mentions": map[string]any{
					"type":        "boolean",
					"description": "Must be true to allow @channel, @here, @everyone, or user-group mentions.",
				},
				"unfurl_links": map[string]any{
					"type":        "boolean",
					"description": "Control link preview unfurling (optional).",
				},
				"unfurl_media": map[string]any{
					"type":        "boolean",
					"description": "Control media preview unfurling (optional).",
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
			threadTS, err := call.RequiredString("thread_ts")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			markdown, err := call.RequiredString("markdown")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			broadcastToChannel, err := call.Bool("broadcast_to_channel")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			allowBroadcast, err := call.Bool("allow_broadcast_mentions")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			unfurlLinks, err := call.BoolPtr("unfurl_links")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			unfurlMedia, err := call.BoolPtr("unfurl_media")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			mentions := detectBroadcastMentions(markdown)
			if len(mentions) > 0 && !allowBroadcast {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"invalid_argument",
					fmt.Sprintf("Reply contains broadcast mentions (%s) without allow_broadcast_mentions=true.", strings.Join(mentions, ", ")),
					"Remove the broadcast mention or pass allow_broadcast_mentions=true explicitly.",
				)
			}
			ch, err := fetchChannelForPreview(ctx, acc.Client.slack, channelID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			parentMsg, parentErr := fetchMessageForPreview(ctx, acc.Client.slack, channelID, threadTS, "")
			if parentErr != nil {
				return sdkmcp.Preview{}, parentErr
			}
			parentAuthor := resolveAuthorDisplay(ctx, acc.Client.slack, parentMsg.User)
			var b strings.Builder
			fmt.Fprintf(&b, "Reply to Slack thread (as connected user)\nAccount: %s\nChannel: %s\n%s\nThread parent timestamp: %s\nBroadcast to channel: %t\nAllow broadcast mentions: %t\nUnfurl links: %s\nUnfurl media: %s\nParent author: %s\nParent message: %s",
				formatAccountDisplay(acc),
				formatChannelAudience(ch),
				formatExternalSharingLine(ch),
				sdkmcp.QuotePreviewLabel(threadTS),
				broadcastToChannel,
				allowBroadcast,
				formatOptionalBool(unfurlLinks),
				formatOptionalBool(unfurlMedia),
				parentAuthor,
				sdkmcp.QuotePreviewLabel(parentMsg.Text),
			)
			if broadcastToChannel {
				b.WriteString("\nWARNING: broadcast_to_channel=true will also post this reply to the main channel for all members!")
			}
			if len(mentions) > 0 {
				fmt.Fprintf(&b, "\nWARNING: Reply contains broadcast mentions (%s) that will notify everyone in this channel!", strings.Join(mentions, ", "))
			}
			b.WriteString("\n")
			b.WriteString(sdkmcp.FormatPreviewBody("Reply", markdown))
			return sdkmcp.Preview{
				Summary: b.String(),
				Details: map[string]any{
					"account":                  acc.Alias,
					"channel":                  ch.ID,
					"thread_ts":                strings.TrimSpace(threadTS),
					"broadcast_to_channel":     broadcastToChannel,
					"allow_broadcast_mentions": allowBroadcast,
					"broadcast_mentions":       mentions,
					"unfurl_links":             unfurlLinks,
					"unfurl_media":             unfurlMedia,
					"markdown":                 markdown,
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
			threadTS, err := call.RequiredString("thread_ts")
			if err != nil {
				return nil, err
			}
			markdown, err := call.RequiredString("markdown")
			if err != nil {
				return nil, err
			}
			broadcastToChannel, err := call.Bool("broadcast_to_channel")
			if err != nil {
				return nil, err
			}
			allowBroadcast, err := call.Bool("allow_broadcast_mentions")
			if err != nil {
				return nil, err
			}
			unfurlLinks, err := call.BoolPtr("unfurl_links")
			if err != nil {
				return nil, err
			}
			unfurlMedia, err := call.BoolPtr("unfurl_media")
			if err != nil {
				return nil, err
			}
			mentions := detectBroadcastMentions(markdown)
			if len(mentions) > 0 && !allowBroadcast {
				return nil, sdkmcp.NewToolError(
					"invalid_argument",
					fmt.Sprintf("Reply contains broadcast mentions (%s) without allow_broadcast_mentions=true.", strings.Join(mentions, ", ")),
					"Remove the broadcast mention or pass allow_broadcast_mentions=true explicitly.",
				)
			}
			res, err := acc.Client.slack.ReplyThread(ctx, slack.ReplyThreadRequest{
				Channel:                strings.TrimSpace(channelID),
				ThreadTS:               strings.TrimSpace(threadTS),
				Markdown:               markdown,
				BroadcastToChannel:     broadcastToChannel,
				UnfurlLinks:            unfurlLinks,
				UnfurlMedia:            unfurlMedia,
				AllowBroadcastMentions: allowBroadcast,
			})
			if err != nil {
				return nil, mapWriteError(err, "slack_get_thread_replies")
			}
			return map[string]any{
				"account":   acc.Alias,
				"channel":   res.Channel,
				"ts":        res.TS,
				"thread_ts": res.ThreadTS,
				"sent":      true,
				"log_id":    res.LogID,
			}, nil
		},
	}
}
