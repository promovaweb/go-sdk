package slackmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	slack "github.com/promovaweb/go-sdk/connectors/composio/slack"
)

// defaultReadTools returns the read-only Slack tools enabled by default.
func defaultReadTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		newListAccountsTool(reg),
		newGetWorkspaceUserTool(reg),
		newListChannelsTool(reg),
		newGetChannelInfoTool(reg),
		newGetUnreadMessagesTool(reg),
		newGetUnreadFromUserTool(reg),
		newSearchMessagesTool(reg),
		newGetConversationHistoryTool(reg),
		newGetThreadRepliesTool(reg),
		newListUsersTool(reg),
	}
}

// newListAccountsTool creates slack_list_accounts.
func newListAccountsTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_accounts",
		Description: "List Slack accounts configured for the authenticated caller without exposing API keys or tokens.",
		Group:       GroupDefault,
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Slack Accounts"),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"properties":           map[string]any{},
		}),
		Handler: func(_ context.Context, call sdkmcp.ToolCall) (any, error) {
			type accountItem struct {
				Alias string `json:"alias"`
				Label string `json:"label,omitempty"`
			}
			summaries := reg.List(call.Identity.Subject)
			items := make([]accountItem, 0, len(summaries))
			for _, s := range summaries {
				items = append(items, accountItem{
					Alias: s.Alias,
					Label: s.Label,
				})
			}
			return map[string]any{
				"accounts": items,
				"count":    len(items),
				"complete": true,
			}, nil
		},
	}
}

// newGetWorkspaceUserTool creates slack_get_workspace_user.
func newGetWorkspaceUserTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_workspace_user",
		Description: "Return the authenticated Slack user and workspace identity for the connected account (User Token).",
		Group:       GroupDefault,
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Slack Workspace User"),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias (optional when only one account is configured).",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.slack.WhoAmI(ctx, slack.WhoAmIParams{})
			if err != nil {
				return nil, mapReadError(err)
			}
			root := decodeJSONObject(res.Data)
			return map[string]any{
				"account": acc.Alias,
				"user_id": firstJSONString(root, "user_id"),
				"user":    untrustedField("slack:user_name", firstJSONString(root, "user")),
				"team_id": firstJSONString(root, "team_id"),
				"team":    untrustedField("slack:team_name", firstJSONString(root, "team")),
				"url":     untrustedField("slack:workspace_url", firstJSONString(root, "url")),
			}, nil
		},
	}
}

// newListChannelsTool creates slack_list_channels.
func newListChannelsTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_channels",
		Description: "List Slack channels (public, private, or DMs) visible to the connected user.",
		Group:       GroupDefault,
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Slack Channels"),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias (optional when only one account is configured).",
				},
				"types": map[string]any{
					"type":        "string",
					"description": "Comma-separated channel types (for example, public_channel,private_channel).",
				},
				"exclude_archived": map[string]any{
					"type":        "boolean",
					"description": "Exclude archived channels when true.",
				},
				"limit": map[string]any{
					"type":        "integer",
					"description": fmt.Sprintf("Maximum number of channels to return (1-%d, default %d).", maxListLimit, defaultListLimit),
				},
				"cursor": map[string]any{
					"type":        "string",
					"description": "Pagination cursor returned by a previous call.",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			types, err := call.String("types")
			if err != nil {
				return nil, err
			}
			cursor, err := call.String("cursor")
			if err != nil {
				return nil, err
			}
			excludeArchived, err := call.BoolPtr("exclude_archived")
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.slack.ListAllChannels(ctx, slack.ListAllChannelsParams{
				Types:           strings.TrimSpace(types),
				ExcludeArchived: excludeArchived,
				Limit:           int64Ptr(int64(limit)),
				Cursor:          strings.TrimSpace(cursor),
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			root := decodeJSONObject(res.Data)
			var rawItems []json.RawMessage
			if root != nil {
				_ = json.Unmarshal(root["channels"], &rawItems)
			}
			type channelItem struct {
				ID         string                `json:"id"`
				Name       *sdkmcp.UntrustedText `json:"name,omitempty"`
				Visibility string                `json:"visibility"`
				IsArchived bool                  `json:"is_archived"`
				NumMembers *int                  `json:"num_members,omitempty"`
				Topic      *sdkmcp.UntrustedText `json:"topic,omitempty"`
				Purpose    *sdkmcp.UntrustedText `json:"purpose,omitempty"`
			}
			items := make([]channelItem, 0, len(rawItems))
			for _, raw := range rawItems {
				ch := parseChannelSummary(decodeJSONObject(raw))
				if ch.ID == "" {
					continue
				}
				var nm *int
				if ch.HasNumMembers {
					v := ch.NumMembers
					nm = &v
				}
				items = append(items, channelItem{
					ID:         ch.ID,
					Name:       untrustedField("slack:channel_name", ch.Name),
					Visibility: ch.Visibility,
					IsArchived: ch.IsArchived,
					NumMembers: nm,
					Topic:      untrustedField("slack:channel_topic", ch.Topic),
					Purpose:    untrustedField("slack:channel_purpose", ch.Purpose),
				})
			}
			nextCursor := extractNextCursor(root)
			return map[string]any{
				"account":     acc.Alias,
				"channels":    items,
				"count":       len(items),
				"next_cursor": nextCursor,
				"complete":    nextCursor == "",
			}, nil
		},
	}
}

// newGetChannelInfoTool creates slack_get_channel_info.
func newGetChannelInfoTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_channel_info",
		Description: "Fetch detailed metadata for a Slack channel (name, visibility, member count, topic, and purpose).",
		Group:       GroupDefault,
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Slack Channel Info"),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"channel"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias (optional when only one account is configured).",
				},
				"channel": map[string]any{
					"type":        "string",
					"description": "Slack channel or conversation ID (for example, C0123456789).",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			channelID, err := call.RequiredString("channel")
			if err != nil {
				return nil, err
			}
			ch, err := fetchChannelForPreview(ctx, acc.Client.slack, channelID)
			if err != nil {
				return nil, err
			}
			out := map[string]any{
				"account":     acc.Alias,
				"id":          ch.ID,
				"name":        untrustedField("slack:channel_name", ch.Name),
				"visibility":  ch.Visibility,
				"is_private":  ch.IsPrivate,
				"is_archived": ch.IsArchived,
				"topic":       untrustedField("slack:channel_topic", ch.Topic),
				"purpose":     untrustedField("slack:channel_purpose", ch.Purpose),
			}
			if ch.HasNumMembers {
				out["num_members"] = ch.NumMembers
			}
			return out, nil
		},
	}
}

// messageOutputItem is the standardized untrusted message shape returned by
// read tools.
type messageOutputItem struct {
	// TS is the Slack message timestamp.
	TS string `json:"ts"`
	// Channel is the Slack channel ID where the message was posted.
	Channel string `json:"channel,omitempty"`
	// User is the author's Slack user or bot ID.
	User string `json:"user,omitempty"`
	// Username is the author's untrusted display handle.
	Username *sdkmcp.UntrustedText `json:"username,omitempty"`
	// Text is the untrusted message body.
	Text *sdkmcp.UntrustedText `json:"text,omitempty"`
	// ThreadTS is the parent thread timestamp when the message belongs to a thread.
	ThreadTS string `json:"thread_ts,omitempty"`
	// ReplyCount is the number of thread replies on this message.
	ReplyCount int `json:"reply_count,omitempty"`
	// Permalink is the untrusted Slack permalink URL.
	Permalink *sdkmcp.UntrustedText `json:"permalink,omitempty"`
}

// parseMessageItems extracts untrusted message items from a raw JSON array.
func parseMessageItems(rawMessages json.RawMessage, fallbackChannel string) []messageOutputItem {
	var rawList []json.RawMessage
	if len(rawMessages) == 0 || json.Unmarshal(rawMessages, &rawList) != nil {
		return []messageOutputItem{}
	}
	items := make([]messageOutputItem, 0, len(rawList))
	for _, raw := range rawList {
		obj := decodeJSONObject(raw)
		if obj == nil {
			continue
		}
		ch := firstJSONString(obj, "channel")
		if ch == "" {
			if chObj := decodeJSONObject(obj["channel"]); chObj != nil {
				ch = firstJSONString(chObj, "id", "name")
			}
		}
		if ch == "" {
			ch = fallbackChannel
		}
		replies, _ := firstJSONInt(obj, "reply_count")
		items = append(items, messageOutputItem{
			TS:         firstJSONString(obj, "ts"),
			Channel:    ch,
			User:       firstJSONString(obj, "user", "bot_id"),
			Username:   untrustedField("slack:username", firstJSONString(obj, "username")),
			Text:       untrustedField("slack:message_text", firstJSONString(obj, "text")),
			ThreadTS:   firstJSONString(obj, "thread_ts"),
			ReplyCount: replies,
			Permalink:  untrustedField("slack:permalink", firstJSONString(obj, "permalink")),
		})
	}
	return items
}

// newGetUnreadMessagesTool creates slack_get_unread_messages.
func newGetUnreadMessagesTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_unread_messages",
		Description: "List unread messages waiting for attention in a Slack channel.",
		Group:       GroupDefault,
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Unread Slack Messages"),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"channel"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias (optional when only one account is configured).",
				},
				"channel": map[string]any{
					"type":        "string",
					"description": "Slack channel ID to check for unread messages.",
				},
				"limit": map[string]any{
					"type":        "integer",
					"description": fmt.Sprintf("Maximum number of unread messages to return (1-%d, default %d).", maxListLimit, defaultListLimit),
				},
				"cursor": map[string]any{
					"type":        "string",
					"description": "Pagination cursor returned by a previous call.",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			channelID, err := call.RequiredString("channel")
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			cursor, err := call.String("cursor")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.slack.ListUnreadChannelMessages(ctx, slack.ListUnreadChannelMessagesParams{
				Channel: strings.TrimSpace(channelID),
				Limit:   int64Ptr(int64(limit)),
				Cursor:  strings.TrimSpace(cursor),
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			root := decodeJSONObject(res.Data)
			items := []messageOutputItem{}
			if root != nil {
				items = parseMessageItems(root["messages"], strings.TrimSpace(channelID))
			}
			hasMore := firstJSONBool(root, "has_more")
			nextCursor := extractNextCursor(root)
			return map[string]any{
				"account":     acc.Alias,
				"channel":     strings.TrimSpace(channelID),
				"messages":    items,
				"count":       len(items),
				"has_more":    hasMore,
				"next_cursor": nextCursor,
				"complete":    !hasMore && nextCursor == "",
			}, nil
		},
	}
}

// newGetUnreadFromUserTool creates slack_get_unread_from_user.
func newGetUnreadFromUserTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_unread_from_user",
		Description: "List unread direct messages received from a specific Slack user.",
		Group:       GroupDefault,
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Unread Direct Messages From User"),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"user_id"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias (optional when only one account is configured).",
				},
				"user_id": map[string]any{
					"type":        "string",
					"description": "Slack user ID (for example, U0123456789).",
				},
				"limit": map[string]any{
					"type":        "integer",
					"description": fmt.Sprintf("Maximum number of unread messages to return (1-%d, default %d).", maxListLimit, defaultListLimit),
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			userID, err := call.RequiredString("user_id")
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.slack.GetUnreadMessagesFromUser(ctx, slack.GetUnreadMessagesFromUserParams{
				UserID: strings.TrimSpace(userID),
				Limit:  int64Ptr(int64(limit)),
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			root := decodeJSONObject(res.Data)
			items := []messageOutputItem{}
			if root != nil {
				items = parseMessageItems(root["messages"], firstJSONString(root, "channel"))
			}
			hasMore := firstJSONBool(root, "has_more")
			nextCursor := extractNextCursor(root)
			return map[string]any{
				"account":     acc.Alias,
				"user_id":     strings.TrimSpace(userID),
				"messages":    items,
				"count":       len(items),
				"has_more":    hasMore,
				"next_cursor": nextCursor,
				"complete":    !hasMore && nextCursor == "",
			}, nil
		},
	}
}

// newSearchMessagesTool creates slack_search_messages.
func newSearchMessagesTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "search_messages",
		Description: "Search Slack messages across channels using Slack search syntax (for example, in:#general from:@alice).",
		Group:       GroupDefault,
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Search Slack Messages"),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"query"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias (optional when only one account is configured).",
				},
				"query": map[string]any{
					"type":        "string",
					"description": "Slack search query string.",
				},
				"sort": map[string]any{
					"type":        "string",
					"enum":        []string{"score", "timestamp"},
					"description": "Sort criterion: score (relevance) or timestamp (chronological).",
				},
				"sort_dir": map[string]any{
					"type":        "string",
					"enum":        []string{"asc", "desc"},
					"description": "Sort direction: asc or desc.",
				},
				"limit": map[string]any{
					"type":        "integer",
					"description": fmt.Sprintf("Maximum number of matches per page (1-%d, default %d).", maxListLimit, defaultListLimit),
				},
				"page": map[string]any{
					"type":        "integer",
					"description": "1-based page number for pagination (optional).",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			query, err := call.RequiredString("query")
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			sortBy, err := call.String("sort")
			if err != nil {
				return nil, err
			}
			sortDir, err := call.String("sort_dir")
			if err != nil {
				return nil, err
			}
			pagePtr, err := call.IntPtr("page")
			if err != nil {
				return nil, err
			}
			var page64 *int64
			if pagePtr != nil {
				if *pagePtr < 1 {
					return nil, sdkmcp.NewToolError("invalid_argument", "Parameter \"page\" must be >= 1.", "Pass a positive 1-based page number.")
				}
				v := int64(*pagePtr)
				page64 = &v
			}
			res, _, err := acc.Client.slack.SearchMessages(ctx, slack.SearchMessagesParams{
				Query:   strings.TrimSpace(query),
				Sort:    strings.TrimSpace(sortBy),
				SortDir: strings.TrimSpace(sortDir),
				Count:   int64Ptr(int64(limit)),
				Page:    page64,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			root := decodeJSONObject(res.Data)
			items := []messageOutputItem{}
			total := 0
			pageNum := 1
			pageCount := 1
			if root != nil {
				if msgObj := decodeJSONObject(root["messages"]); msgObj != nil {
					items = parseMessageItems(msgObj["matches"], "")
					if t, ok := firstJSONInt(msgObj, "total"); ok {
						total = t
					}
					if paging := decodeJSONObject(msgObj["pagination"]); paging != nil {
						if p, ok := firstJSONInt(paging, "page"); ok {
							pageNum = p
						}
						if pc, ok := firstJSONInt(paging, "page_count"); ok {
							pageCount = pc
						}
					}
				} else {
					items = parseMessageItems(root["matches"], "")
				}
			}
			if total == 0 {
				total = len(items)
			}
			hasMore := pageNum < pageCount
			return map[string]any{
				"account":    acc.Alias,
				"query":      strings.TrimSpace(query),
				"messages":   items,
				"count":      len(items),
				"total":      total,
				"page":       pageNum,
				"page_count": pageCount,
				"has_more":   hasMore,
				"complete":   !hasMore,
			}, nil
		},
	}
}

// newGetConversationHistoryTool creates slack_get_conversation_history.
func newGetConversationHistoryTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_conversation_history",
		Description: "Read recent messages from a Slack channel or direct message conversation.",
		Group:       GroupDefault,
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Slack Conversation History"),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"channel"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias (optional when only one account is configured).",
				},
				"channel": map[string]any{
					"type":        "string",
					"description": "Slack channel or DM conversation ID.",
				},
				"oldest": map[string]any{
					"type":        "string",
					"description": "Start of the time range (Slack timestamp).",
				},
				"latest": map[string]any{
					"type":        "string",
					"description": "End of the time range (Slack timestamp).",
				},
				"limit": map[string]any{
					"type":        "integer",
					"description": fmt.Sprintf("Maximum number of messages to return (1-%d, default %d).", maxListLimit, defaultListLimit),
				},
				"cursor": map[string]any{
					"type":        "string",
					"description": "Pagination cursor returned by a previous call.",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			channelID, err := call.RequiredString("channel")
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			oldest, err := call.String("oldest")
			if err != nil {
				return nil, err
			}
			latest, err := call.String("latest")
			if err != nil {
				return nil, err
			}
			cursor, err := call.String("cursor")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.slack.FetchConversationHistory(ctx, slack.FetchConversationHistoryParams{
				Channel: strings.TrimSpace(channelID),
				Oldest:  strings.TrimSpace(oldest),
				Latest:  strings.TrimSpace(latest),
				Limit:   int64Ptr(int64(limit)),
				Cursor:  strings.TrimSpace(cursor),
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			root := decodeJSONObject(res.Data)
			items := []messageOutputItem{}
			if root != nil {
				items = parseMessageItems(root["messages"], strings.TrimSpace(channelID))
			}
			hasMore := firstJSONBool(root, "has_more")
			nextCursor := extractNextCursor(root)
			return map[string]any{
				"account":     acc.Alias,
				"channel":     strings.TrimSpace(channelID),
				"messages":    items,
				"count":       len(items),
				"has_more":    hasMore,
				"next_cursor": nextCursor,
				"complete":    !hasMore && nextCursor == "",
			}, nil
		},
	}
}

// newGetThreadRepliesTool creates slack_get_thread_replies.
func newGetThreadRepliesTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_thread_replies",
		Description: "Read messages in a Slack thread given the channel and parent message timestamp.",
		Group:       GroupDefault,
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Slack Thread Replies"),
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
					"description": "Slack channel ID containing the thread.",
				},
				"ts": map[string]any{
					"type":        "string",
					"description": "Timestamp of the parent message (for example, 1700000000.000100).",
				},
				"limit": map[string]any{
					"type":        "integer",
					"description": fmt.Sprintf("Maximum number of messages to return (1-%d, default %d).", maxListLimit, defaultListLimit),
				},
				"cursor": map[string]any{
					"type":        "string",
					"description": "Pagination cursor returned by a previous call.",
				},
			},
		}),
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
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			cursor, err := call.String("cursor")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.slack.FetchThreadReplies(ctx, slack.FetchThreadRepliesParams{
				Channel: strings.TrimSpace(channelID),
				Ts:      strings.TrimSpace(ts),
				Limit:   int64Ptr(int64(limit)),
				Cursor:  strings.TrimSpace(cursor),
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			root := decodeJSONObject(res.Data)
			items := []messageOutputItem{}
			if root != nil {
				items = parseMessageItems(root["messages"], strings.TrimSpace(channelID))
			}
			hasMore := firstJSONBool(root, "has_more")
			nextCursor := extractNextCursor(root)
			return map[string]any{
				"account":     acc.Alias,
				"channel":     strings.TrimSpace(channelID),
				"thread_ts":   strings.TrimSpace(ts),
				"messages":    items,
				"count":       len(items),
				"has_more":    hasMore,
				"next_cursor": nextCursor,
				"complete":    !hasMore && nextCursor == "",
			}, nil
		},
	}
}

// newListUsersTool creates slack_list_users.
func newListUsersTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_users",
		Description: "List users in the Slack workspace to resolve names and user IDs.",
		Group:       GroupDefault,
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Slack Users"),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias (optional when only one account is configured).",
				},
				"limit": map[string]any{
					"type":        "integer",
					"description": fmt.Sprintf("Maximum number of users to return (1-%d, default %d).", maxListLimit, defaultListLimit),
				},
				"cursor": map[string]any{
					"type":        "string",
					"description": "Pagination cursor returned by a previous call.",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			cursor, err := call.String("cursor")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.slack.ListAllUsers(ctx, slack.ListAllUsersParams{
				Limit:  int64Ptr(int64(limit)),
				Cursor: strings.TrimSpace(cursor),
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			root := decodeJSONObject(res.Data)
			var rawMembers []json.RawMessage
			if root != nil {
				if raw, ok := root["members"]; ok {
					_ = json.Unmarshal(raw, &rawMembers)
				} else if raw, ok := root["users"]; ok {
					_ = json.Unmarshal(raw, &rawMembers)
				}
			}
			type userOutputItem struct {
				ID          string                `json:"id"`
				Name        *sdkmcp.UntrustedText `json:"name,omitempty"`
				RealName    *sdkmcp.UntrustedText `json:"real_name,omitempty"`
				DisplayName *sdkmcp.UntrustedText `json:"display_name,omitempty"`
				IsBot       bool                  `json:"is_bot"`
				Deleted     bool                  `json:"deleted"`
			}
			items := make([]userOutputItem, 0, len(rawMembers))
			for _, raw := range rawMembers {
				u := parseUserSummary(decodeJSONObject(raw))
				if u.ID == "" {
					continue
				}
				items = append(items, userOutputItem{
					ID:          u.ID,
					Name:        untrustedField("slack:username", u.Name),
					RealName:    untrustedField("slack:real_name", u.RealName),
					DisplayName: untrustedField("slack:display_name", u.DisplayName),
					IsBot:       u.IsBot,
					Deleted:     u.Deleted,
				})
			}
			nextCursor := extractNextCursor(root)
			return map[string]any{
				"account":     acc.Alias,
				"users":       items,
				"count":       len(items),
				"next_cursor": nextCursor,
				"complete":    nextCursor == "",
			}, nil
		},
	}
}
