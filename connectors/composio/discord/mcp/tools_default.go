package discordmcp

import (
	"context"
	"encoding/json"
	"strings"

	discord "github.com/promovaweb/go-sdk/connectors/composio/discord"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// rawGuild represents a Discord guild returned by Composio.
type rawGuild struct {
	// ID is the Discord guild snowflake ID.
	ID string `json:"id"`
	// GuildID is an alternative field name returned by some Composio actions.
	GuildID string `json:"guild_id"`
	// Name is the guild display name.
	Name string `json:"name"`
	// Description is the optional guild description.
	Description string `json:"description"`
	// OwnerID is the snowflake ID of the guild owner.
	OwnerID string `json:"owner_id"`
	// ApproximateMemberCount is the approximate member count when requested.
	ApproximateMemberCount *int `json:"approximate_member_count"`
	// ApproximatePresenceCount is the approximate online count when requested.
	ApproximatePresenceCount *int `json:"approximate_presence_count"`
}

// resolvedID returns the guild ID from either ID or GuildID.
func (g rawGuild) resolvedID() string {
	if strings.TrimSpace(g.ID) != "" {
		return strings.TrimSpace(g.ID)
	}
	return strings.TrimSpace(g.GuildID)
}

// rawChannel represents a Discord channel or thread returned by Composio.
type rawChannel struct {
	// ID is the Discord channel snowflake ID.
	ID string `json:"id"`
	// GuildID is the parent guild snowflake ID.
	GuildID string `json:"guild_id"`
	// ParentID is the parent category or channel ID.
	ParentID string `json:"parent_id"`
	// Name is the channel or thread name.
	Name string `json:"name"`
	// Topic is the channel topic.
	Topic string `json:"topic"`
	// Type is the numeric Discord channel type.
	Type int `json:"type"`
	// Position is the channel sort order.
	Position int `json:"position"`
	// NSFW reports whether the channel is age-restricted.
	NSFW bool `json:"nsfw"`
}

// rawAuthor represents a Discord message author or user object.
type rawAuthor struct {
	// ID is the user snowflake ID.
	ID string `json:"id"`
	// Username is the Discord username.
	Username string `json:"username"`
	// GlobalName is the user's global display name.
	GlobalName string `json:"global_name"`
	// Bot reports whether the user is a bot account.
	Bot bool `json:"bot"`
}

// rawAttachment represents a Discord message attachment metadata entry.
type rawAttachment struct {
	// ID is the attachment snowflake ID.
	ID string `json:"id"`
	// Filename is the attachment file name.
	Filename string `json:"filename"`
	// ContentType is the MIME type reported by Discord.
	ContentType string `json:"content_type"`
	// Size is the file size in bytes.
	Size int64 `json:"size"`
}

// rawMessage represents a Discord message returned by Composio.
type rawMessage struct {
	// ID is the message snowflake ID.
	ID string `json:"id"`
	// ChannelID is the channel containing the message.
	ChannelID string `json:"channel_id"`
	// Content is the text body of the message.
	Content string `json:"content"`
	// Timestamp is the ISO8601 creation timestamp.
	Timestamp string `json:"timestamp"`
	// EditedTimestamp is the ISO8601 edit timestamp, when edited.
	EditedTimestamp string `json:"edited_timestamp"`
	// Pinned reports whether the message is pinned.
	Pinned bool `json:"pinned"`
	// Author is the message author.
	Author rawAuthor `json:"author"`
	// Attachments holds metadata for attached files.
	Attachments []rawAttachment `json:"attachments"`
	// Embeds holds raw embed objects attached to the message.
	Embeds []json.RawMessage `json:"embeds"`
	// StickerItems holds raw sticker items attached to the message.
	StickerItems []json.RawMessage `json:"sticker_items"`
	// Thread holds the thread started from this message, when present.
	Thread *rawChannel `json:"thread"`
}

// rawMember represents a Discord guild member returned by Composio.
type rawMember struct {
	// User is the underlying Discord user object.
	User rawAuthor `json:"user"`
	// Nick is the server-specific nickname.
	Nick string `json:"nick"`
	// Roles holds the role snowflake IDs assigned to the member.
	Roles []string `json:"roles"`
	// JoinedAt is the ISO8601 join timestamp.
	JoinedAt string `json:"joined_at"`
}

// rawRole represents a Discord guild role returned by Composio.
type rawRole struct {
	// ID is the role snowflake ID.
	ID string `json:"id"`
	// Name is the role display name.
	Name string `json:"name"`
	// Position is the role hierarchy position.
	Position int `json:"position"`
	// Permissions is the Discord permissions bitfield string.
	Permissions string `json:"permissions"`
	// Managed reports whether the role is managed by an integration.
	Managed bool `json:"managed"`
	// Mentionable reports whether the role can be mentioned.
	Mentionable bool `json:"mentionable"`
}

// summarizeGuild converts a rawGuild into a safe output map with untrusted text.
func summarizeGuild(g rawGuild) map[string]any {
	out := map[string]any{
		"id":          g.resolvedID(),
		"name":        untrustedSafe("discord_guild_name", g.Name),
		"description": untrustedSafe("discord_guild_description", g.Description),
		"owner_id":    g.OwnerID,
	}
	if g.ApproximateMemberCount != nil {
		out["approximate_member_count"] = *g.ApproximateMemberCount
	}
	if g.ApproximatePresenceCount != nil {
		out["approximate_presence_count"] = *g.ApproximatePresenceCount
	}
	return out
}

// summarizeChannel converts a rawChannel into a safe output map.
func summarizeChannel(ch rawChannel) map[string]any {
	return map[string]any{
		"id":        ch.ID,
		"guild_id":  ch.GuildID,
		"parent_id": ch.ParentID,
		"name":      untrustedSafe("discord_channel_name", ch.Name),
		"topic":     untrustedSafe("discord_channel_topic", ch.Topic),
		"type":      ch.Type,
		"position":  ch.Position,
		"nsfw":      ch.NSFW,
	}
}

// summarizeMessage converts a rawMessage into a safe output map with masked
// untrusted text.
func summarizeMessage(m rawMessage) map[string]any {
	atts := make([]map[string]any, 0, len(m.Attachments))
	for _, a := range m.Attachments {
		atts = append(atts, map[string]any{
			"id":           a.ID,
			"filename":     untrustedSafe("discord_attachment_filename", a.Filename),
			"content_type": a.ContentType,
			"size":         a.Size,
		})
	}
	return map[string]any{
		"id":               m.ID,
		"channel_id":       m.ChannelID,
		"content":          untrustedSafe("discord_message_content", m.Content),
		"timestamp":        m.Timestamp,
		"edited_timestamp": m.EditedTimestamp,
		"pinned":           m.Pinned,
		"author": map[string]any{
			"id":          m.Author.ID,
			"username":    untrustedSafe("discord_username", m.Author.Username),
			"global_name": untrustedSafe("discord_global_name", m.Author.GlobalName),
			"bot":         m.Author.Bot,
		},
		"attachments": atts,
	}
}

// summarizeMember converts a rawMember into a safe output map.
func summarizeMember(mb rawMember) map[string]any {
	roles := mb.Roles
	if roles == nil {
		roles = []string{}
	}
	return map[string]any{
		"user_id":     mb.User.ID,
		"username":    untrustedSafe("discord_username", mb.User.Username),
		"global_name": untrustedSafe("discord_global_name", mb.User.GlobalName),
		"nick":        untrustedSafe("discord_nickname", mb.Nick),
		"bot":         mb.User.Bot,
		"roles":       roles,
		"joined_at":   mb.JoinedAt,
	}
}

// summarizeRole converts a rawRole into a safe output map.
func summarizeRole(rl rawRole) map[string]any {
	return map[string]any{
		"id":          rl.ID,
		"name":        untrustedSafe("discord_role_name", rl.Name),
		"position":    rl.Position,
		"permissions": rl.Permissions,
		"managed":     rl.Managed,
		"mentionable": rl.Mentionable,
	}
}

// listAccountsTool lists Discord Bot accounts registered for the authenticated user.
func listAccountsTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_accounts",
		Description: "List the Discord Bot Composio accounts registered for the current user without exposing secrets.",
		Group:       "accounts",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Discord Bot accounts"),
		InputSchema: mustSchema(map[string]any{
			"type":       "object",
			"properties": map[string]any{},
		}),
		Handler: func(_ context.Context, call sdkmcp.ToolCall) (any, error) {
			summaries := reg.List(call.Identity.Subject)
			items := make([]map[string]any, 0, len(summaries))
			for _, s := range summaries {
				items = append(items, map[string]any{
					"alias": s.Alias,
					"label": s.Label,
				})
			}
			return map[string]any{"accounts": items}, nil
		},
	}
}

// getConnectedGuildTool returns the Discord guild connected to the bot account.
func getConnectedGuildTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_connected_guild",
		Description: "Get the Discord server (guild) connected to the configured Discord Bot account.",
		Group:       "guilds",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Discord Bot connected guild"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Registered Discord Bot account alias.",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.bot.GetConnectedGuild(ctx, discord.GetConnectedGuildParams{})
			if err != nil {
				return nil, mapReadError(err)
			}
			raw, err := decodePayload(res)
			if err != nil {
				return nil, err
			}
			var g rawGuild
			if err := json.Unmarshal(raw, &g); err != nil {
				return nil, sdkmcp.NewToolError(sdkmcp.CodeUpstreamError, "Failed to decode Discord guild response.", "Try again.")
			}
			if g.resolvedID() == "" {
				return nil, sdkmcp.NewToolError(sdkmcp.CodeNotFound, "Discord did not return a connected guild ID.", "Check that the bot is installed in a Discord server.")
			}
			return map[string]any{
				"account": acc.Alias,
				"guild":   summarizeGuild(g),
			}, nil
		},
	}
}

// getGuildTool retrieves details for a specific Discord guild by ID.
func getGuildTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_guild",
		Description: "Retrieve details of a Discord server (guild) by ID.",
		Group:       "guilds",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Discord Bot guild details"),
		InputSchema: mustSchema(map[string]any{
			"type":     "object",
			"required": []string{"guild_id"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Registered Discord Bot account alias.",
				},
				"guild_id": map[string]any{
					"type":        "string",
					"description": "Discord server (guild) snowflake ID.",
				},
				"with_counts": map[string]any{
					"type":        "boolean",
					"description": "Include approximate member and online counts.",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawGuildID, err := call.RequiredString("guild_id")
			if err != nil {
				return nil, err
			}
			guildID, err := validateSnowflake(rawGuildID, "guild_id")
			if err != nil {
				return nil, err
			}
			params := discord.GetGuildParams{GuildID: guildID}
			if _, hasCounts := call.Arguments["with_counts"]; hasCounts {
				var withCounts bool
				withCounts, err = call.Bool("with_counts")
				if err != nil {
					return nil, err
				}
				params.WithCounts = boolPtr(withCounts)
			}
			res, _, err := acc.Client.bot.GetGuild(ctx, params)
			if err != nil {
				return nil, mapReadError(err)
			}
			raw, err := decodePayload(res)
			if err != nil {
				return nil, err
			}
			var g rawGuild
			if err := json.Unmarshal(raw, &g); err != nil {
				return nil, sdkmcp.NewToolError(sdkmcp.CodeUpstreamError, "Failed to decode Discord guild response.", "Try again.")
			}
			if err := verifyReturnedID(guildID, g.resolvedID(), "guild"); err != nil {
				return nil, err
			}
			return map[string]any{
				"account": acc.Alias,
				"guild":   summarizeGuild(g),
			}, nil
		},
	}
}

// listChannelsTool lists all channels in a Discord guild.
func listChannelsTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_channels",
		Description: "List channels in a Discord server (guild).",
		Group:       "channels",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Discord Bot guild channels"),
		InputSchema: mustSchema(map[string]any{
			"type":     "object",
			"required": []string{"guild_id"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Registered Discord Bot account alias.",
				},
				"guild_id": map[string]any{
					"type":        "string",
					"description": "Discord server (guild) snowflake ID.",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawGuildID, err := call.RequiredString("guild_id")
			if err != nil {
				return nil, err
			}
			guildID, err := validateSnowflake(rawGuildID, "guild_id")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.bot.ListGuildChannels(ctx, discord.ListGuildChannelsParams{GuildID: guildID})
			if err != nil {
				return nil, mapReadError(err)
			}
			channels, err := decodeSlice[rawChannel](res, "channels", "items")
			if err != nil {
				return nil, err
			}
			items := make([]map[string]any, 0, len(channels))
			for _, ch := range channels {
				items = append(items, summarizeChannel(ch))
			}
			return map[string]any{
				"account":  acc.Alias,
				"guild_id": guildID,
				"items":    items,
				"complete": true,
			}, nil
		},
	}
}

// getChannelTool retrieves a single Discord channel by ID.
func getChannelTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_channel",
		Description: "Retrieve details of a Discord channel by ID.",
		Group:       "channels",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Discord Bot channel details"),
		InputSchema: mustSchema(map[string]any{
			"type":     "object",
			"required": []string{"channel_id"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Registered Discord Bot account alias.",
				},
				"channel_id": map[string]any{
					"type":        "string",
					"description": "Discord channel snowflake ID.",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawChID, err := call.RequiredString("channel_id")
			if err != nil {
				return nil, err
			}
			chID, err := validateSnowflake(rawChID, "channel_id")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.bot.GetChannel(ctx, discord.GetChannelParams{ChannelID: chID})
			if err != nil {
				return nil, mapReadError(err)
			}
			raw, err := decodePayload(res)
			if err != nil {
				return nil, err
			}
			var ch rawChannel
			if err := json.Unmarshal(raw, &ch); err != nil {
				return nil, sdkmcp.NewToolError(sdkmcp.CodeUpstreamError, "Failed to decode Discord channel response.", "Try again.")
			}
			if err := verifyReturnedID(chID, ch.ID, "channel"); err != nil {
				return nil, err
			}
			return map[string]any{
				"account": acc.Alias,
				"channel": summarizeChannel(ch),
			}, nil
		},
	}
}

// listMessagesTool reads messages from a Discord channel with cursor pagination.
func listMessagesTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_messages",
		Description: "List recent messages from a Discord channel with optional before/after/around cursor pagination.",
		Group:       "messages",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Discord Bot channel messages"),
		InputSchema: mustSchema(map[string]any{
			"type":     "object",
			"required": []string{"channel_id"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Registered Discord Bot account alias.",
				},
				"channel_id": map[string]any{
					"type":        "string",
					"description": "Discord channel snowflake ID.",
				},
				"limit": map[string]any{
					"type":        "integer",
					"description": "Maximum number of messages to return (1-100, default 20).",
				},
				"before": map[string]any{
					"type":        "string",
					"description": "Return messages before this message snowflake ID.",
				},
				"after": map[string]any{
					"type":        "string",
					"description": "Return messages after this message snowflake ID.",
				},
				"around": map[string]any{
					"type":        "string",
					"description": "Return messages around this message snowflake ID.",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawChID, err := call.RequiredString("channel_id")
			if err != nil {
				return nil, err
			}
			chID, err := validateSnowflake(rawChID, "channel_id")
			if err != nil {
				return nil, err
			}
			limit, err := resolveLimit(call)
			if err != nil {
				return nil, err
			}
			rawBefore, err := call.String("before")
			if err != nil {
				return nil, err
			}
			before, err := validateOptionalSnowflake(rawBefore, "before")
			if err != nil {
				return nil, err
			}
			rawAfter, err := call.String("after")
			if err != nil {
				return nil, err
			}
			after, err := validateOptionalSnowflake(rawAfter, "after")
			if err != nil {
				return nil, err
			}
			rawAround, err := call.String("around")
			if err != nil {
				return nil, err
			}
			around, err := validateOptionalSnowflake(rawAround, "around")
			if err != nil {
				return nil, err
			}
			cursorCount := 0
			for _, cur := range []string{before, after, around} {
				if cur != "" {
					cursorCount++
				}
			}
			if cursorCount > 1 {
				return nil, sdkmcp.NewToolError(
					sdkmcp.CodeInvalidArguments,
					"Only one of before, after, or around may be specified at a time.",
					"Pass at most one pagination cursor.",
				)
			}

			res, _, err := acc.Client.bot.ListMessages(ctx, discord.ListMessagesParams{
				ChannelID: chID,
				Limit:     int64Ptr(limit),
				Before:    before,
				After:     after,
				Around:    around,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			msgs, err := decodeSlice[rawMessage](res, "messages", "items")
			if err != nil {
				return nil, err
			}
			items := make([]map[string]any, 0, len(msgs))
			for _, m := range msgs {
				items = append(items, summarizeMessage(m))
			}
			// Discord returns up to limit messages without reporting a total count.
			// When len(items) reaches limit (or around cursor is used), more messages may exist.
			complete := int64(len(items)) < limit && around == ""
			out := map[string]any{
				"account":    acc.Alias,
				"channel_id": chID,
				"items":      items,
				"complete":   complete,
			}
			if len(msgs) > 0 && !complete {
				out["next_before"] = msgs[len(msgs)-1].ID
			}
			return out, nil
		},
	}
}

// getMessageTool retrieves a single message by channel ID and message ID.
func getMessageTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_message",
		Description: "Retrieve a single Discord message by channel ID and message ID.",
		Group:       "messages",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Discord Bot message details"),
		InputSchema: mustSchema(map[string]any{
			"type":     "object",
			"required": []string{"channel_id", "message_id"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Registered Discord Bot account alias.",
				},
				"channel_id": map[string]any{
					"type":        "string",
					"description": "Discord channel snowflake ID.",
				},
				"message_id": map[string]any{
					"type":        "string",
					"description": "Discord message snowflake ID.",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawChID, err := call.RequiredString("channel_id")
			if err != nil {
				return nil, err
			}
			chID, err := validateSnowflake(rawChID, "channel_id")
			if err != nil {
				return nil, err
			}
			rawMsgID, err := call.RequiredString("message_id")
			if err != nil {
				return nil, err
			}
			msgID, err := validateSnowflake(rawMsgID, "message_id")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.bot.GetMessage(ctx, discord.GetMessageParams{
				ChannelID: chID,
				MessageID: msgID,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			raw, err := decodePayload(res)
			if err != nil {
				return nil, err
			}
			var msg rawMessage
			if err := json.Unmarshal(raw, &msg); err != nil {
				return nil, sdkmcp.NewToolError(sdkmcp.CodeUpstreamError, "Failed to decode Discord message response.", "Try again.")
			}
			if err := verifyReturnedID(msgID, msg.ID, "message"); err != nil {
				return nil, err
			}
			if strings.TrimSpace(msg.ChannelID) != "" {
				if err := verifyReturnedID(chID, msg.ChannelID, "channel"); err != nil {
					return nil, err
				}
			}
			return map[string]any{
				"account": acc.Alias,
				"message": summarizeMessage(msg),
			}, nil
		},
	}
}

// listActiveThreadsTool lists active threads in a Discord guild.
func listActiveThreadsTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_active_threads",
		Description: "List active threads in a Discord server (guild).",
		Group:       "channels",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Discord Bot active threads"),
		InputSchema: mustSchema(map[string]any{
			"type":     "object",
			"required": []string{"guild_id"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Registered Discord Bot account alias.",
				},
				"guild_id": map[string]any{
					"type":        "string",
					"description": "Discord server (guild) snowflake ID.",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawGuildID, err := call.RequiredString("guild_id")
			if err != nil {
				return nil, err
			}
			guildID, err := validateSnowflake(rawGuildID, "guild_id")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.bot.GetActiveGuildThreads(ctx, discord.GetActiveGuildThreadsParams{GuildID: guildID})
			if err != nil {
				return nil, mapReadError(err)
			}
			threads, err := decodeSlice[rawChannel](res, "threads", "items")
			if err != nil {
				return nil, err
			}
			items := make([]map[string]any, 0, len(threads))
			for _, th := range threads {
				items = append(items, summarizeChannel(th))
			}
			return map[string]any{
				"account":  acc.Alias,
				"guild_id": guildID,
				"items":    items,
				"complete": true,
			}, nil
		},
	}
}

// listMembersTool lists members of a Discord guild with cursor pagination.
func listMembersTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_members",
		Description: "List members of a Discord server (guild) with cursor pagination.",
		Group:       "members",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Discord Bot guild members"),
		InputSchema: mustSchema(map[string]any{
			"type":     "object",
			"required": []string{"guild_id"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Registered Discord Bot account alias.",
				},
				"guild_id": map[string]any{
					"type":        "string",
					"description": "Discord server (guild) snowflake ID.",
				},
				"limit": map[string]any{
					"type":        "integer",
					"description": "Maximum number of members to return (1-100, default 20).",
				},
				"after": map[string]any{
					"type":        "string",
					"description": "Return members with user IDs greater than this snowflake ID.",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawGuildID, err := call.RequiredString("guild_id")
			if err != nil {
				return nil, err
			}
			guildID, err := validateSnowflake(rawGuildID, "guild_id")
			if err != nil {
				return nil, err
			}
			limit, err := resolveLimit(call)
			if err != nil {
				return nil, err
			}
			rawAfter, err := call.String("after")
			if err != nil {
				return nil, err
			}
			after, err := validateOptionalSnowflake(rawAfter, "after")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.bot.ListGuildMembers(ctx, discord.ListGuildMembersParams{
				GuildID: guildID,
				Limit:   int64Ptr(limit),
				After:   after,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			members, err := decodeSlice[rawMember](res, "members", "items")
			if err != nil {
				return nil, err
			}
			items := make([]map[string]any, 0, len(members))
			for _, mb := range members {
				items = append(items, summarizeMember(mb))
			}
			complete := int64(len(items)) < limit
			out := map[string]any{
				"account":  acc.Alias,
				"guild_id": guildID,
				"items":    items,
				"complete": complete,
			}
			if len(members) > 0 && !complete {
				out["next_after"] = members[len(members)-1].User.ID
			}
			return out, nil
		},
	}
}

// listRolesTool lists roles in a Discord guild.
func listRolesTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_roles",
		Description: "List roles in a Discord server (guild).",
		Group:       "guilds",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Discord Bot guild roles"),
		InputSchema: mustSchema(map[string]any{
			"type":     "object",
			"required": []string{"guild_id"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Registered Discord Bot account alias.",
				},
				"guild_id": map[string]any{
					"type":        "string",
					"description": "Discord server (guild) snowflake ID.",
				},
			},
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawGuildID, err := call.RequiredString("guild_id")
			if err != nil {
				return nil, err
			}
			guildID, err := validateSnowflake(rawGuildID, "guild_id")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.bot.ListGuildRoles(ctx, discord.ListGuildRolesParams{GuildID: guildID})
			if err != nil {
				return nil, mapReadError(err)
			}
			roles, err := decodeSlice[rawRole](res, "roles", "items")
			if err != nil {
				return nil, err
			}
			items := make([]map[string]any, 0, len(roles))
			for _, rl := range roles {
				items = append(items, summarizeRole(rl))
			}
			return map[string]any{
				"account":  acc.Alias,
				"guild_id": guildID,
				"items":    items,
				"complete": true,
			}, nil
		},
	}
}
