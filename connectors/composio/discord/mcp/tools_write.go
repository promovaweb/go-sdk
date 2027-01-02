package discordmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	discord "github.com/promovaweb/go-sdk/connectors/composio/discord"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// maxMessageContentRunes is Discord's maximum message length.
const maxMessageContentRunes = 2000

// maxThreadNameRunes is Discord's maximum thread name length.
const maxThreadNameRunes = 100

// validAutoArchiveDurations lists the Discord-supported thread auto-archive minutes.
var validAutoArchiveDurations = []int{60, 1440, 4320, 10080}

// messagesWriteTools returns the isolated "messages_write" group tools.
func messagesWriteTools(reg *AccountRegistry, allowMassMentions bool) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		sendMessageTool(reg, allowMassMentions),
		editMessageTool(reg, allowMassMentions),
		createThreadTool(reg),
		addReactionTool(reg),
	}
}

// permanentDeleteTools returns the isolated "permanent_delete" group tools.
func permanentDeleteTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		deleteMessageTool(reg),
	}
}

// validateMessageContent ensures Discord message text is non-empty and within 2000 runes.
func validateMessageContent(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			"Message content must not be empty.",
			"Provide non-empty text for \"content\".",
		)
	}
	if utf8.RuneCountInString(raw) > maxMessageContentRunes {
		return "", sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf("Message content exceeds Discord's %d-character limit.", maxMessageContentRunes),
			fmt.Sprintf("Shorten \"content\" to at most %d characters.", maxMessageContentRunes),
		)
	}
	return raw, nil
}

// sendMessageArgs holds validated arguments for send_message.
type sendMessageArgs struct {
	// ChannelID is the target Discord channel snowflake ID.
	ChannelID string
	// Content is the full message body to send.
	Content string
	// ReplyToMessageID is the optional message ID being replied to.
	ReplyToMessageID string
}

// parseSendMessageArgs parses and validates send_message arguments.
func parseSendMessageArgs(call sdkmcp.ToolCall) (sendMessageArgs, error) {
	rawChID, err := call.RequiredString("channel_id")
	if err != nil {
		return sendMessageArgs{}, err
	}
	chID, err := validateSnowflake(rawChID, "channel_id")
	if err != nil {
		return sendMessageArgs{}, err
	}
	rawContent, err := call.RequiredString("content")
	if err != nil {
		return sendMessageArgs{}, err
	}
	content, err := validateMessageContent(rawContent)
	if err != nil {
		return sendMessageArgs{}, err
	}
	rawReply, err := call.String("reply_to_message_id")
	if err != nil {
		return sendMessageArgs{}, err
	}
	replyID, err := validateOptionalSnowflake(rawReply, "reply_to_message_id")
	if err != nil {
		return sendMessageArgs{}, err
	}
	return sendMessageArgs{
		ChannelID:        chID,
		Content:          content,
		ReplyToMessageID: replyID,
	}, nil
}

// sendMessageTool sends a message to a Discord channel under mandatory confirmation.
func sendMessageTool(reg *AccountRegistry, allowMassMentions bool) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "send_message",
		Description:         "Send a message to a Discord channel in the isolated messages_write group (requires human confirmation).",
		Group:               "messages_write",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Discord send message", false),
		InputSchema: mustSchema(map[string]any{
			"type":     "object",
			"required": []string{"channel_id", "content"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Registered Discord Bot account alias.",
				},
				"channel_id": map[string]any{
					"type":        "string",
					"description": "Target Discord channel snowflake ID.",
				},
				"content": map[string]any{
					"type":        "string",
					"description": "Full text content of the message (1 to 2000 characters).",
				},
				"reply_to_message_id": map[string]any{
					"type":        "string",
					"description": "Optional message snowflake ID in the same channel to reply to.",
				},
			},
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			args, err := parseSendMessageArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			ch, err := fetchVerifiedChannel(ctx, acc.Client, args.ChannelID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if err := validateMessageableChannel(ch); err != nil {
				return sdkmcp.Preview{}, err
			}
			mentions := parseMentions(args.Content)
			if err := checkMentionsAllowed(mentions, allowMassMentions); err != nil {
				return sdkmcp.Preview{}, err
			}
			guildName := fetchGuildNameBestEffort(ctx, acc.Client, ch.GuildID)
			lines := []string{
				fmt.Sprintf("Send Discord message on account %s", formatAccountDisplay(acc)),
				sdkmcp.FormatPreviewField("Server", formatServerDisplay(guildName, ch.GuildID)),
				sdkmcp.FormatPreviewField("Channel", fmt.Sprintf("#%s (id=%s)", sdkmcp.QuotePreviewLabel(sdkmcp.MaskSensitiveText(ch.Name)), ch.ID)),
			}
			if ch.Type == channelTypeGuildAnnouncement {
				lines = append(lines, "WARNING: Announcement channel — this message can be crossposted to external servers following this channel.")
			}
			if mentions.hasAny() {
				lines = append(lines, sdkmcp.FormatPreviewField("Mentions notified", resolveMentionHighlights(ctx, acc.Client, ch.GuildID, mentions)))
			}
			if args.ReplyToMessageID != "" {
				replied, err := fetchVerifiedMessage(ctx, acc.Client, args.ChannelID, args.ReplyToMessageID)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				repliedBody, _ := describeMessageContent(replied)
				lines = append(lines, fmt.Sprintf("Reply to: message %s by %s", replied.ID, formatAuthorDisplay(replied.Author)))
				lines = append(lines, "Replied user notification: off (replied_user=false; the replied author will NOT be pinged)")
				lines = append(lines, sdkmcp.FormatPreviewBody("Replied message", repliedBody))
			}
			lines = append(lines, sdkmcp.FormatPreviewBody("Message content", args.Content))
			lines = append(lines, fmt.Sprintf("WARNING: Visible to all members with access to #%s (including external server members).", sdkmcp.QuotePreviewLabel(sdkmcp.MaskSensitiveText(ch.Name))))
			lines = append(lines, "Effect: Publishes this message immediately in the Discord channel.")
			return makePreview(acc, lines...), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			args, err := parseSendMessageArgs(call)
			if err != nil {
				return nil, err
			}
			ch, err := fetchVerifiedChannel(ctx, acc.Client, args.ChannelID)
			if err != nil {
				return nil, err
			}
			if err = validateMessageableChannel(ch); err != nil {
				return nil, err
			}
			mentions := parseMentions(args.Content)
			if err = checkMentionsAllowed(mentions, allowMassMentions); err != nil {
				return nil, err
			}
			params := discord.CreateMessageParams{
				ChannelID:       args.ChannelID,
				Content:         args.Content,
				AllowedMentions: buildAllowedMentionsJSON(mentions, allowMassMentions, args.ReplyToMessageID != ""),
			}
			if args.ReplyToMessageID != "" {
				refBytes, _ := json.Marshal(map[string]any{
					"message_id": args.ReplyToMessageID,
					"channel_id": args.ChannelID,
				})
				params.MessageReference = refBytes
			}
			res, _, err := acc.Client.bot.CreateMessage(ctx, params)
			if err != nil {
				return nil, mapWriteError(err, "discord_list_messages")
			}
			raw, err := decodePayload(res)
			if err != nil {
				return nil, mapWriteError(err, "discord_list_messages")
			}
			var sent rawMessage
			if err := json.Unmarshal(raw, &sent); err != nil || strings.TrimSpace(sent.ID) == "" {
				return nil, mapWriteError(fmt.Errorf("discordmcp: missing created message ID"), "discord_list_messages")
			}
			return map[string]any{
				"account": acc.Alias,
				"message": summarizeMessage(sent),
			}, nil
		},
	}
}

// editMessageArgs holds validated arguments for edit_message.
type editMessageArgs struct {
	// ChannelID is the channel containing the message.
	ChannelID string
	// MessageID is the message to edit.
	MessageID string
	// Content is the replacement message body.
	Content string
}

// parseEditMessageArgs parses and validates edit_message arguments.
func parseEditMessageArgs(call sdkmcp.ToolCall) (editMessageArgs, error) {
	rawChID, err := call.RequiredString("channel_id")
	if err != nil {
		return editMessageArgs{}, err
	}
	chID, err := validateSnowflake(rawChID, "channel_id")
	if err != nil {
		return editMessageArgs{}, err
	}
	rawMsgID, err := call.RequiredString("message_id")
	if err != nil {
		return editMessageArgs{}, err
	}
	msgID, err := validateSnowflake(rawMsgID, "message_id")
	if err != nil {
		return editMessageArgs{}, err
	}
	rawContent, err := call.RequiredString("content")
	if err != nil {
		return editMessageArgs{}, err
	}
	content, err := validateMessageContent(rawContent)
	if err != nil {
		return editMessageArgs{}, err
	}
	return editMessageArgs{
		ChannelID: chID,
		MessageID: msgID,
		Content:   content,
	}, nil
}

// editMessageTool updates an existing Discord message showing before and after content.
func editMessageTool(reg *AccountRegistry, allowMassMentions bool) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "edit_message",
		Description:         "Edit an existing Discord message in the isolated messages_write group (requires human confirmation with before and after preview).",
		Group:               "messages_write",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Discord edit message", true),
		InputSchema: mustSchema(map[string]any{
			"type":     "object",
			"required": []string{"channel_id", "message_id", "content"},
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
					"description": "Discord message snowflake ID to edit.",
				},
				"content": map[string]any{
					"type":        "string",
					"description": "New full text content (1 to 2000 characters).",
				},
			},
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			args, err := parseEditMessageArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			ch, err := fetchVerifiedChannel(ctx, acc.Client, args.ChannelID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			cur, err := fetchVerifiedMessage(ctx, acc.Client, args.ChannelID, args.MessageID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			botID := fetchBotUserID(ctx, acc.Client)
			if botID == "" || cur.Author.ID != botID {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					sdkmcp.CodePermissionDenied,
					"Discord only allows a bot to edit its own messages; this message belongs to another author.",
					"Choose a message authored by this bot.",
				)
			}
			beforeBody, readable := describeMessageContent(cur)
			if !readable {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					sdkmcp.CodeUpstreamError,
					"Cannot preview edit_message: current message text could not be read (bot may lack Message Content Intent) and no attachments or embeds were returned.",
					"Enable Message Content Intent for the bot or inspect the message before editing.",
				)
			}
			if cur.Content == args.Content {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					sdkmcp.CodeInvalidArguments,
					"New message content is identical to the current message content; nothing would change.",
					"Provide different text for \"content\".",
				)
			}
			mentions := parseMentions(args.Content)
			if err := checkMentionsAllowed(mentions, allowMassMentions); err != nil {
				return sdkmcp.Preview{}, err
			}
			guildName := fetchGuildNameBestEffort(ctx, acc.Client, ch.GuildID)
			lines := []string{
				fmt.Sprintf("Edit Discord message %s on account %s", cur.ID, formatAccountDisplay(acc)),
				sdkmcp.FormatPreviewField("Server", formatServerDisplay(guildName, ch.GuildID)),
				sdkmcp.FormatPreviewField("Channel", fmt.Sprintf("#%s (id=%s)", sdkmcp.QuotePreviewLabel(sdkmcp.MaskSensitiveText(ch.Name)), ch.ID)),
				fmt.Sprintf("Author: %s", formatAuthorDisplay(cur.Author)),
			}
			if mentions.hasAny() {
				lines = append(lines, sdkmcp.FormatPreviewField("Mentions in edited text", resolveMentionHighlights(ctx, acc.Client, ch.GuildID, mentions)))
				lines = append(lines, "Discord note: editing a message does not send new push notifications for mentions, but allowed_mentions controls which mentions render as parsed.")
			}
			lines = append(lines,
				sdkmcp.FormatPreviewBody("Before", beforeBody),
				sdkmcp.FormatPreviewBody("After", args.Content),
				fmt.Sprintf("WARNING: Updated message remains visible to all members with access to #%s.", sdkmcp.QuotePreviewLabel(sdkmcp.MaskSensitiveText(ch.Name))),
				"Effect: Replaces the existing message content in Discord.",
			)
			return makePreview(acc, lines...), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			args, err := parseEditMessageArgs(call)
			if err != nil {
				return nil, err
			}
			cur, err := fetchVerifiedMessage(ctx, acc.Client, args.ChannelID, args.MessageID)
			if err != nil {
				return nil, err
			}
			botID := fetchBotUserID(ctx, acc.Client)
			if botID == "" || cur.Author.ID != botID {
				return nil, sdkmcp.NewToolError(
					sdkmcp.CodePermissionDenied,
					"Discord only allows a bot to edit its own messages; this message belongs to another author.",
					"Choose a message authored by this bot.",
				)
			}
			if cur.Content == args.Content {
				return nil, sdkmcp.NewToolError(
					sdkmcp.CodeInvalidArguments,
					"New message content is identical to the current message content; nothing would change.",
					"Provide different text for \"content\".",
				)
			}
			mentions := parseMentions(args.Content)
			if err = checkMentionsAllowed(mentions, allowMassMentions); err != nil {
				return nil, err
			}
			res, _, err := acc.Client.bot.UpdateMessage(ctx, discord.UpdateMessageParams{
				ChannelID:       args.ChannelID,
				MessageID:       args.MessageID,
				Content:         args.Content,
				AllowedMentions: buildAllowedMentionsJSON(mentions, allowMassMentions, false),
			})
			if err != nil {
				return nil, mapWriteError(err, "discord_get_message")
			}
			raw, err := decodePayload(res)
			if err != nil {
				return nil, mapWriteError(err, "discord_get_message")
			}
			var updated rawMessage
			if err := json.Unmarshal(raw, &updated); err != nil || strings.TrimSpace(updated.ID) != args.MessageID {
				return nil, mapWriteError(fmt.Errorf("discordmcp: edited message ID mismatch"), "discord_get_message")
			}
			return map[string]any{
				"account": acc.Alias,
				"message": summarizeMessage(updated),
			}, nil
		},
	}
}

// createThreadArgs holds validated arguments for create_thread.
type createThreadArgs struct {
	// ChannelID is the parent channel snowflake ID.
	ChannelID string
	// Name is the thread title.
	Name string
	// AutoArchiveDuration is the optional inactivity archive minutes.
	AutoArchiveDuration *int64
}

// parseCreateThreadArgs parses and validates create_thread arguments.
func parseCreateThreadArgs(call sdkmcp.ToolCall) (createThreadArgs, error) {
	rawChID, err := call.RequiredString("channel_id")
	if err != nil {
		return createThreadArgs{}, err
	}
	chID, err := validateSnowflake(rawChID, "channel_id")
	if err != nil {
		return createThreadArgs{}, err
	}
	rawName, err := call.RequiredString("name")
	if err != nil {
		return createThreadArgs{}, err
	}
	name := strings.TrimSpace(rawName)
	if utf8.RuneCountInString(name) > maxThreadNameRunes {
		return createThreadArgs{}, sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf("Thread name exceeds %d characters.", maxThreadNameRunes),
			fmt.Sprintf("Shorten thread name to at most %d characters.", maxThreadNameRunes),
		)
	}
	var durPtr *int64
	if _, hasDur := call.Arguments["auto_archive_duration"]; hasDur {
		val, err := call.Int("auto_archive_duration")
		if err != nil {
			return createThreadArgs{}, err
		}
		valid := false
		for _, allowed := range validAutoArchiveDurations {
			if val == allowed {
				valid = true
				break
			}
		}
		if !valid {
			return createThreadArgs{}, sdkmcp.NewToolError(
				sdkmcp.CodeInvalidArguments,
				fmt.Sprintf("Invalid auto_archive_duration %d.", val),
				"Use one of 60, 1440, 4320, or 10080 minutes.",
			)
		}
		durPtr = int64Ptr(int64(val))
	}
	return createThreadArgs{
		ChannelID:           chID,
		Name:                name,
		AutoArchiveDuration: durPtr,
	}, nil
}

// createThreadTool creates a new thread in a Discord channel under confirmation.
func createThreadTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_thread",
		Description:         "Create a new thread in a Discord channel in the isolated messages_write group (requires human confirmation).",
		Group:               "messages_write",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Discord create thread", false),
		InputSchema: mustSchema(map[string]any{
			"type":     "object",
			"required": []string{"channel_id", "name"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Registered Discord Bot account alias.",
				},
				"channel_id": map[string]any{
					"type":        "string",
					"description": "Parent Discord channel snowflake ID.",
				},
				"name": map[string]any{
					"type":        "string",
					"description": "Thread title (1 to 100 characters).",
				},
				"auto_archive_duration": map[string]any{
					"type":        "integer",
					"enum":        validAutoArchiveDurations,
					"description": "Minutes of inactivity before auto-archiving (60, 1440, 4320, or 10080).",
				},
			},
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			args, err := parseCreateThreadArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			ch, err := fetchVerifiedChannel(ctx, acc.Client, args.ChannelID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if err := validateThreadHostChannel(ch); err != nil {
				return sdkmcp.Preview{}, err
			}
			guildName := fetchGuildNameBestEffort(ctx, acc.Client, ch.GuildID)
			lines := []string{
				fmt.Sprintf("Create Discord thread on account %s", formatAccountDisplay(acc)),
				sdkmcp.FormatPreviewField("Server", formatServerDisplay(guildName, ch.GuildID)),
				sdkmcp.FormatPreviewField("Parent channel", fmt.Sprintf("#%s (id=%s)", sdkmcp.QuotePreviewLabel(sdkmcp.MaskSensitiveText(ch.Name)), ch.ID)),
				fmt.Sprintf("Thread name: %s", sdkmcp.QuotePreviewLabel(args.Name)),
			}
			if args.AutoArchiveDuration != nil {
				lines = append(lines, fmt.Sprintf("Auto-archive duration: %d minutes", *args.AutoArchiveDuration))
			}
			lines = append(lines, fmt.Sprintf("WARNING: Visible to all members with access to #%s (including external server members).", sdkmcp.QuotePreviewLabel(sdkmcp.MaskSensitiveText(ch.Name))))
			lines = append(lines, "Effect: Creates a new thread visible to channel members.")
			return makePreview(acc, lines...), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			args, err := parseCreateThreadArgs(call)
			if err != nil {
				return nil, err
			}
			ch, err := fetchVerifiedChannel(ctx, acc.Client, args.ChannelID)
			if err != nil {
				return nil, err
			}
			if err = validateThreadHostChannel(ch); err != nil {
				return nil, err
			}
			res, _, err := acc.Client.bot.CreateThread(ctx, discord.CreateThreadParams{
				ChannelID:           args.ChannelID,
				Name:                args.Name,
				AutoArchiveDuration: args.AutoArchiveDuration,
			})
			if err != nil {
				return nil, mapWriteError(err, "discord_list_active_threads")
			}
			raw, err := decodePayload(res)
			if err != nil {
				return nil, mapWriteError(err, "discord_list_active_threads")
			}
			var th rawChannel
			if err := json.Unmarshal(raw, &th); err != nil || strings.TrimSpace(th.ID) == "" {
				return nil, mapWriteError(fmt.Errorf("discordmcp: missing created thread ID"), "discord_list_active_threads")
			}
			return map[string]any{
				"account": acc.Alias,
				"thread":  summarizeChannel(th),
			}, nil
		},
	}
}

// addReactionArgs holds validated arguments for add_reaction.
type addReactionArgs struct {
	// ChannelID is the channel containing the message.
	ChannelID string
	// MessageID is the target message snowflake ID.
	MessageID string
	// Emoji is the emoji string to react with.
	Emoji string
}

// parseAddReactionArgs parses and validates add_reaction arguments.
func parseAddReactionArgs(call sdkmcp.ToolCall) (addReactionArgs, error) {
	rawChID, err := call.RequiredString("channel_id")
	if err != nil {
		return addReactionArgs{}, err
	}
	chID, err := validateSnowflake(rawChID, "channel_id")
	if err != nil {
		return addReactionArgs{}, err
	}
	rawMsgID, err := call.RequiredString("message_id")
	if err != nil {
		return addReactionArgs{}, err
	}
	msgID, err := validateSnowflake(rawMsgID, "message_id")
	if err != nil {
		return addReactionArgs{}, err
	}
	rawEmoji, err := call.RequiredString("emoji")
	if err != nil {
		return addReactionArgs{}, err
	}
	emoji := strings.TrimSpace(rawEmoji)
	if emoji == "" || strings.ContainsAny(emoji, "\r\n") {
		return addReactionArgs{}, sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			"Invalid emoji value.",
			"Provide a single-line Unicode emoji or custom name:id.",
		)
	}
	return addReactionArgs{
		ChannelID: chID,
		MessageID: msgID,
		Emoji:     emoji,
	}, nil
}

// addReactionTool adds a bot reaction to a Discord message under confirmation.
func addReactionTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "add_reaction",
		Description:         "Add an emoji reaction to a Discord message in the isolated messages_write group (requires human confirmation).",
		Group:               "messages_write",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Discord add reaction", true),
		InputSchema: mustSchema(map[string]any{
			"type":     "object",
			"required": []string{"channel_id", "message_id", "emoji"},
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
				"emoji": map[string]any{
					"type":        "string",
					"description": "Unicode emoji or custom emoji in name:id format.",
				},
			},
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			args, err := parseAddReactionArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			ch, err := fetchVerifiedChannel(ctx, acc.Client, args.ChannelID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			msg, err := fetchVerifiedMessage(ctx, acc.Client, args.ChannelID, args.MessageID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			guildName := fetchGuildNameBestEffort(ctx, acc.Client, ch.GuildID)
			msgBody, _ := describeMessageContent(msg)
			lines := []string{
				fmt.Sprintf("Add Discord reaction on account %s", formatAccountDisplay(acc)),
				sdkmcp.FormatPreviewField("Server", formatServerDisplay(guildName, ch.GuildID)),
				sdkmcp.FormatPreviewField("Channel", fmt.Sprintf("#%s (id=%s) | Message ID: %s", sdkmcp.QuotePreviewLabel(sdkmcp.MaskSensitiveText(ch.Name)), ch.ID, msg.ID)),
				fmt.Sprintf("Author: %s", formatAuthorDisplay(msg.Author)),
				fmt.Sprintf("Emoji: %s", sdkmcp.QuotePreviewLabel(args.Emoji)),
				sdkmcp.FormatPreviewBody("Target message", msgBody),
				"Effect: Adds this emoji reaction from the bot to the message.",
			}
			return makePreview(acc, lines...), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			args, err := parseAddReactionArgs(call)
			if err != nil {
				return nil, err
			}
			if _, err = fetchVerifiedMessage(ctx, acc.Client, args.ChannelID, args.MessageID); err != nil {
				return nil, err
			}
			res, _, err := acc.Client.bot.AddMyMessageReaction(ctx, discord.AddMyMessageReactionParams{
				ChannelID: args.ChannelID,
				MessageID: args.MessageID,
				Emoji:     args.Emoji,
			})
			if err != nil {
				return nil, mapWriteError(err, "discord_get_message")
			}
			if err := verifyActionConfirmed(res, "discord_get_message", "add_reaction"); err != nil {
				return nil, err
			}
			return map[string]any{
				"account":    acc.Alias,
				"channel_id": args.ChannelID,
				"message_id": args.MessageID,
				"emoji":      args.Emoji,
				"status":     "reacted",
			}, nil
		},
	}
}

// deleteMessageArgs holds validated arguments for delete_message.
type deleteMessageArgs struct {
	// ChannelID is the channel containing the message.
	ChannelID string
	// MessageID is the message snowflake ID to permanently delete.
	MessageID string
}

// parseDeleteMessageArgs parses and validates delete_message arguments.
func parseDeleteMessageArgs(call sdkmcp.ToolCall) (deleteMessageArgs, error) {
	rawChID, err := call.RequiredString("channel_id")
	if err != nil {
		return deleteMessageArgs{}, err
	}
	chID, err := validateSnowflake(rawChID, "channel_id")
	if err != nil {
		return deleteMessageArgs{}, err
	}
	rawMsgID, err := call.RequiredString("message_id")
	if err != nil {
		return deleteMessageArgs{}, err
	}
	msgID, err := validateSnowflake(rawMsgID, "message_id")
	if err != nil {
		return deleteMessageArgs{}, err
	}
	return deleteMessageArgs{
		ChannelID: chID,
		MessageID: msgID,
	}, nil
}

// deleteMessageTool permanently deletes a Discord message in the isolated
// permanent_delete group under mandatory human confirmation.
func deleteMessageTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_message",
		Description:         "PERMANENTLY delete a Discord message in the isolated permanent_delete group (irreversible, requires human confirmation).",
		Group:               "permanent_delete",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Discord permanent delete message", false),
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
					"description": "Discord message snowflake ID to delete permanently.",
				},
			},
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			args, err := parseDeleteMessageArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			ch, err := fetchVerifiedChannel(ctx, acc.Client, args.ChannelID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			cur, err := fetchVerifiedMessage(ctx, acc.Client, args.ChannelID, args.MessageID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			curBody, readable := describeMessageContent(cur)
			if !readable {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					sdkmcp.CodeUpstreamError,
					"Cannot preview delete_message: message text could not be read (bot may lack Message Content Intent) and no attachments or embeds were returned.",
					"Enable Message Content Intent for the bot or inspect the message before deleting.",
				)
			}
			guildName := fetchGuildNameBestEffort(ctx, acc.Client, ch.GuildID)
			lines := []string{
				fmt.Sprintf("PERMANENTLY delete Discord message %s on account %s (irreversible)", cur.ID, formatAccountDisplay(acc)),
				sdkmcp.FormatPreviewField("Server", formatServerDisplay(guildName, ch.GuildID)),
				sdkmcp.FormatPreviewField("Channel", fmt.Sprintf("#%s (id=%s)", sdkmcp.QuotePreviewLabel(sdkmcp.MaskSensitiveText(ch.Name)), ch.ID)),
				fmt.Sprintf("Author: %s", formatAuthorDisplay(cur.Author)),
			}
			botID := fetchBotUserID(ctx, acc.Client)
			if cur.Author.ID != "" && (botID == "" || cur.Author.ID != botID) {
				lines = append(lines, "WARNING: This message was written by another user, not this bot.")
			}
			if cur.Thread != nil && strings.TrimSpace(cur.Thread.ID) != "" {
				lines = append(lines, sdkmcp.FormatPreviewField("WARNING", fmt.Sprintf("Thread %s (id=%s) is attached to this message; deleting the message detaches it from its starter message.", sdkmcp.QuotePreviewLabel(sdkmcp.MaskSensitiveText(cur.Thread.Name)), cur.Thread.ID)))
			}
			lines = append(lines, sdkmcp.FormatPreviewBody("Message content", curBody))
			if len(cur.Attachments) > 0 {
				attNames := make([]string, 0, len(cur.Attachments))
				for _, att := range cur.Attachments {
					attNames = append(attNames, fmt.Sprintf("%s (%d bytes)", sdkmcp.QuotePreviewLabel(sdkmcp.MaskSensitiveText(att.Filename)), att.Size))
				}
				lines = append(lines, fmt.Sprintf("Attachments permanently lost (%d): %s", len(cur.Attachments), strings.Join(attNames, ", ")))
			}
			lines = append(lines, "Effect: Permanently removes this message and its attachments from Discord. This action cannot be undone.")
			return makePreview(acc, lines...), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			args, err := parseDeleteMessageArgs(call)
			if err != nil {
				return nil, err
			}
			if _, err = fetchVerifiedMessage(ctx, acc.Client, args.ChannelID, args.MessageID); err != nil {
				return nil, err
			}
			res, _, err := acc.Client.bot.DeleteMessage(ctx, discord.DeleteMessageParams{
				ChannelID: args.ChannelID,
				MessageID: args.MessageID,
			})
			if err != nil {
				return nil, mapWriteError(err, "discord_get_message")
			}
			if err := verifyActionConfirmed(res, "discord_get_message", "delete_message"); err != nil {
				return nil, err
			}
			return map[string]any{
				"account":    acc.Alias,
				"channel_id": args.ChannelID,
				"message_id": args.MessageID,
				"status":     "deleted",
			}, nil
		},
	}
}
