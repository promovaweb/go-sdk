package discord

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Official Discord limits validated by high-level helpers before sending
// requests. Character counts use Unicode code points ([utf8.RuneCountInString])
// matching Discord's server-side validation.
const (
	// MaxContentLength is the maximum Unicode code points in message content.
	MaxContentLength = 2000
	// MaxEmbeds is the maximum number of embeds per message.
	MaxEmbeds = 10
	// MaxEmbedTitleLength is the maximum Unicode code points in an embed title.
	MaxEmbedTitleLength = 256
	// MaxEmbedDescriptionLength is the maximum Unicode code points in an embed description.
	MaxEmbedDescriptionLength = 4096
	// MaxEmbedFields is the maximum number of fields in a single embed.
	MaxEmbedFields = 25
	// MaxEmbedFieldNameLength is the maximum Unicode code points in an embed field name.
	MaxEmbedFieldNameLength = 256
	// MaxEmbedFieldValueLength is the maximum Unicode code points in an embed field value.
	MaxEmbedFieldValueLength = 1024
	// MaxEmbedFooterTextLength is the maximum Unicode code points in an embed footer text.
	MaxEmbedFooterTextLength = 2048
	// MaxEmbedAuthorNameLength is the maximum Unicode code points in an embed author name.
	MaxEmbedAuthorNameLength = 256
	// MaxEmbedTotalLength is the maximum combined Unicode code points across all embeds in a message.
	MaxEmbedTotalLength = 6000
	// MaxThreadNameLength is the maximum Unicode code points in a thread name.
	MaxThreadNameLength = 100
	// MaxSlowmodeSeconds is the maximum rate_limit_per_user value (6 hours).
	MaxSlowmodeSeconds = 21600
	// MaxAllowedMentionIDs is the maximum IDs in allowed_mentions.users or roles.
	MaxAllowedMentionIDs = 100

	// discordEpochMillis is the Discord snowflake epoch (2015-01-01T00:00:00.000Z).
	discordEpochMillis = 1420070400000
	// flagSuppressEmbeds is Discord message flag SUPPRESS_EMBEDS (1 << 2).
	flagSuppressEmbeds int64 = 4
	// flagSuppressNotifications is Discord message flag SUPPRESS_NOTIFICATIONS (1 << 12).
	flagSuppressNotifications int64 = 4096
)

// roleMentionPattern matches Discord role mentions (<@&123456789012345678>).
var roleMentionPattern = regexp.MustCompile(`<@&[0-9]+>`)

// broadcastMentionPattern matches @everyone and @here tokens in message text.
var broadcastMentionPattern = regexp.MustCompile(`(?i)@(everyone|here)\b`)

// MentionPolicy controls which mentions in message content trigger Discord
// notifications (allowed_mentions).
//
// Safe default: zero value sends {"parse":[]}, which suppresses ALL
// notifications — including @everyone, @here, roles, and individual user
// mentions (<@user_id>). To notify specific users, pass their snowflake IDs
// in UserIDs (recommended) or set AllowUsers: true to allow all user mentions
// in the text. To allow @everyone/@here, set AllowEveryone: true. To allow
// role mentions, set AllowRoles: true (and optionally restrict to RoleIDs).
type MentionPolicy struct {
	// AllowEveryone permits @everyone and @here notifications.
	AllowEveryone bool
	// AllowRoles permits role mention notifications (<@&role_id>). When RoleIDs
	// is empty, all role mentions in content are allowed; when RoleIDs is set,
	// only those roles are notified.
	AllowRoles bool
	// RoleIDs restricts role notifications to the listed role snowflakes
	// (up to 100). Requires AllowRoles: true.
	RoleIDs []string
	// AllowUsers permits notifying any user mentioned with <@user_id> in the
	// message content. Mutually exclusive with UserIDs.
	AllowUsers bool
	// UserIDs restricts user notifications to the listed user snowflakes
	// (up to 100), leaving all other <@id> mentions silent. Mutually exclusive
	// with AllowUsers.
	UserIDs []string
	// RepliedUser notifies the author of the message being replied to
	// (used by [BotClient.ReplyMessage]; defaults to false).
	RepliedUser bool
}

// Embed represents a Discord rich embed object with validated field limits.
type Embed struct {
	// Title is the embed title (max 256 Unicode code points).
	Title string `json:"title,omitempty"`
	// Description is the embed description (max 4096 Unicode code points).
	Description string `json:"description,omitempty"`
	// URL is the clickable URL for the embed title.
	URL string `json:"url,omitempty"`
	// Timestamp is an optional ISO-8601 timestamp displayed in the footer.
	Timestamp string `json:"timestamp,omitempty"`
	// Color is the 24-bit RGB color code (0 to 0xFFFFFF).
	Color *int `json:"color,omitempty"`
	// Footer is the optional embed footer.
	Footer *EmbedFooter `json:"footer,omitempty"`
	// Image is the optional embed image.
	Image *EmbedMedia `json:"image,omitempty"`
	// Thumbnail is the optional embed thumbnail.
	Thumbnail *EmbedMedia `json:"thumbnail,omitempty"`
	// Author is the optional embed author header.
	Author *EmbedAuthor `json:"author,omitempty"`
	// Fields holds up to 25 structured key/value fields.
	Fields []EmbedField `json:"fields,omitempty"`
}

// EmbedFooter represents the footer section of an [Embed].
type EmbedFooter struct {
	// Text is the footer text (max 2048 Unicode code points).
	Text string `json:"text"`
	// IconURL is an optional icon URL for the footer.
	IconURL string `json:"icon_url,omitempty"`
}

// EmbedMedia represents an image or thumbnail URL in an [Embed].
type EmbedMedia struct {
	// URL is the media URL.
	URL string `json:"url"`
}

// EmbedAuthor represents the author section of an [Embed].
type EmbedAuthor struct {
	// Name is the author display name (max 256 Unicode code points).
	Name string `json:"name"`
	// URL is an optional clickable author link.
	URL string `json:"url,omitempty"`
	// IconURL is an optional author avatar URL.
	IconURL string `json:"icon_url,omitempty"`
}

// EmbedField represents one field inside [Embed.Fields].
type EmbedField struct {
	// Name is the field heading (required, max 256 Unicode code points).
	Name string `json:"name"`
	// Value is the field body (required, max 1024 Unicode code points).
	Value string `json:"value"`
	// Inline displays the field side-by-side when true.
	Inline bool `json:"inline,omitempty"`
}

// SendMessageRequest configures [BotClient.SendMessage].
type SendMessageRequest struct {
	// ChannelID is the target channel or thread snowflake (required).
	ChannelID string
	// Content is the message text preserved verbatim without TrimSpace
	// (max 2000 Unicode code points). Required if Embeds is empty.
	Content string
	// Embeds holds up to 10 rich embeds.
	Embeds []Embed
	// TTS sends a text-to-speech message when true.
	TTS bool
	// SuppressEmbeds sets the SUPPRESS_EMBEDS message flag when true.
	SuppressEmbeds bool
	// SuppressNotifications sets the SUPPRESS_NOTIFICATIONS flag when true.
	SuppressNotifications bool
	// Mentions controls allowed_mentions. Zero value suppresses all pings,
	// including individual user mentions (<@id>).
	Mentions MentionPolicy
}

// ReplyMessageRequest configures [BotClient.ReplyMessage].
type ReplyMessageRequest struct {
	// ChannelID is the channel snowflake containing MessageID (required).
	ChannelID string
	// MessageID is the target message snowflake to reply to (required).
	MessageID string
	// Content is the reply text preserved verbatim without TrimSpace
	// (max 2000 Unicode code points). Required if Embeds is empty.
	Content string
	// Embeds holds up to 10 rich embeds.
	Embeds []Embed
	// FailIfNotExists controls Discord's message_reference.fail_if_not_exists.
	// Discord defaults to true; pass a pointer to false to send false explicitly.
	FailIfNotExists *bool
	// PingRepliedUser notifies the replied message's author when true.
	// Defaults to false for safety.
	PingRepliedUser bool
	// TTS sends a text-to-speech message when true.
	TTS bool
	// SuppressEmbeds sets the SUPPRESS_EMBEDS message flag when true.
	SuppressEmbeds bool
	// SuppressNotifications sets the SUPPRESS_NOTIFICATIONS flag when true.
	SuppressNotifications bool
	// Mentions controls allowed_mentions. Zero value suppresses all pings,
	// including individual user mentions (<@id>).
	Mentions MentionPolicy
}

// MessageResult holds the structured output of [BotClient.SendMessage] and
// [BotClient.ReplyMessage].
type MessageResult struct {
	// ID is the created message snowflake.
	ID string
	// ChannelID is the destination channel snowflake.
	ChannelID string
	// GuildID is the server snowflake when returned by Discord.
	GuildID string
	// Timestamp is the ISO-8601 creation timestamp when returned.
	Timestamp string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the unmodified JSON response payload.
	Raw json.RawMessage
}

// String implements [fmt.Stringer] omitting Raw payload bytes.
func (r MessageResult) String() string {
	return fmt.Sprintf("MessageResult{ID:%q, ChannelID:%q, LogID:%q}", r.ID, r.ChannelID, r.LogID)
}

// GoString implements [fmt.GoStringer] omitting Raw payload bytes.
func (r MessageResult) GoString() string {
	return fmt.Sprintf("discord.MessageResult{ID:%q, ChannelID:%q, LogID:%q, Raw:%s}", r.ID, r.ChannelID, r.LogID, redactedPlaceholder)
}

// SendMessage sends a message (and/or embeds) to a Discord channel as the bot.
// It always sends a safe allowed_mentions payload (no notifications by default,
// including <@id> user mentions) and validates text and embed limits before
// calling DISCORDBOT_CREATE_MESSAGE once without automatic retries.
func (c *BotClient) SendMessage(ctx context.Context, req SendMessageRequest) (MessageResult, error) {
	channelID, err := validateSnowflake("channel_id", req.ChannelID)
	if err != nil {
		return MessageResult{}, err
	}
	if req.Content == "" && len(req.Embeds) == 0 {
		return MessageResult{}, errors.New("discord: content or at least one embed is required")
	}
	if req.Mentions.RepliedUser {
		return MessageResult{}, errors.New("discord: RepliedUser is only valid in ReplyMessage")
	}
	rawEmbeds, err := validateAndMarshalEmbeds(req.Content, req.Embeds)
	if err != nil {
		return MessageResult{}, err
	}
	allowedMentions, err := buildAllowedMentions(req.Content, req.Mentions, false)
	if err != nil {
		return MessageResult{}, err
	}
	params := CreateMessageParams{
		ChannelID:       channelID,
		Content:         req.Content,
		Embeds:          rawEmbeds,
		AllowedMentions: allowedMentions,
		Flags:           messageFlags(req.SuppressEmbeds, req.SuppressNotifications),
	}
	if req.TTS {
		tts := true
		params.Tts = &tts
	}
	return c.executeMessageCreate(ctx, channelID, params)
}

// ReplyMessage sends a reply to an existing message in a Discord channel as the
// bot. By default, neither broadcast/role/user mentions nor the replied user
// are notified unless explicitly enabled. Never retried automatically.
func (c *BotClient) ReplyMessage(ctx context.Context, req ReplyMessageRequest) (MessageResult, error) {
	channelID, err := validateSnowflake("channel_id", req.ChannelID)
	if err != nil {
		return MessageResult{}, err
	}
	messageID, err := validateSnowflake("message_id", req.MessageID)
	if err != nil {
		return MessageResult{}, err
	}
	if req.Content == "" && len(req.Embeds) == 0 {
		return MessageResult{}, errors.New("discord: content or at least one embed is required")
	}
	rawEmbeds, err := validateAndMarshalEmbeds(req.Content, req.Embeds)
	if err != nil {
		return MessageResult{}, err
	}
	policy := req.Mentions
	if req.PingRepliedUser {
		policy.RepliedUser = true
	}
	allowedMentions, err := buildAllowedMentions(req.Content, policy, true)
	if err != nil {
		return MessageResult{}, err
	}
	ref := map[string]any{
		"message_id": messageID,
		"channel_id": channelID,
	}
	if req.FailIfNotExists != nil {
		ref["fail_if_not_exists"] = *req.FailIfNotExists
	}
	rawRef, _ := json.Marshal(ref)
	params := CreateMessageParams{
		ChannelID:        channelID,
		Content:          req.Content,
		Embeds:           rawEmbeds,
		AllowedMentions:  allowedMentions,
		MessageReference: rawRef,
		Flags:            messageFlags(req.SuppressEmbeds, req.SuppressNotifications),
	}
	if req.TTS {
		tts := true
		params.Tts = &tts
	}
	return c.executeMessageCreate(ctx, channelID, params)
}

// executeMessageCreate invokes CreateMessage and parses the message response.
func (c *BotClient) executeMessageCreate(ctx context.Context, channelID string, params CreateMessageParams) (MessageResult, error) {
	res, _, err := c.CreateMessage(ctx, params)
	out := MessageResult{
		ChannelID: channelID,
		LogID:     res.LogID,
		Raw:       res.Data,
	}
	if err != nil {
		return out, err
	}
	msg, ok, parseErr := parseMessagePayload(res.Data)
	if parseErr != nil {
		return out, fmt.Errorf("%w: %w", ErrUnrecognizedResponse, parseErr)
	}
	if !ok || msg.ID == "" {
		return out, ErrMessageResultUncertain
	}
	out.ID = msg.ID
	if msg.ChannelID != "" {
		out.ChannelID = msg.ChannelID
	}
	out.GuildID = msg.GuildID
	out.Timestamp = msg.Timestamp
	return out, nil
}

// ThreadInitialMessage defines the first message when creating a forum or media
// thread via [BotClient.OpenThread].
type ThreadInitialMessage struct {
	// Content is the initial message text preserved verbatim without TrimSpace.
	Content string
	// Embeds holds up to 10 embeds for the initial message.
	Embeds []Embed
	// Mentions controls allowed_mentions (safe default suppresses all pings).
	Mentions MentionPolicy
}

// CreateThreadRequest configures [BotClient.OpenThread].
type CreateThreadRequest struct {
	// ChannelID is the parent channel snowflake (required).
	ChannelID string
	// Name is the thread title (required, 1 to 100 Unicode code points).
	Name string
	// MessageID creates the thread from an existing message using
	// DISCORDBOT_CREATE_THREAD_FROM_MESSAGE when non-empty. Mutually exclusive
	// with Type, Invitable, AppliedTags, and InitialMessage.
	MessageID string
	// Type selects the thread channel type when MessageID is empty:
	// 10 (announcement), 11 (public), or 12 (private).
	Type int
	// AutoArchiveMinutes sets inactivity auto-archive duration: 60, 1440, 4320,
	// or 10080. Zero leaves the channel default.
	AutoArchiveMinutes int
	// SlowmodeSeconds sets rate_limit_per_user (0 to 21600). Nil omits the field.
	SlowmodeSeconds *int64
	// Invitable allows non-moderators to add others. Only valid for private
	// threads (Type == 12).
	Invitable *bool
	// AppliedTags attaches forum/media tag snowflakes. Only valid when
	// MessageID is empty.
	AppliedTags []string
	// InitialMessage sends the opening post in forum/media channels. Only valid
	// when MessageID is empty.
	InitialMessage *ThreadInitialMessage
}

// ThreadResult holds the created thread returned by [BotClient.OpenThread].
type ThreadResult struct {
	// ID is the created thread channel snowflake.
	ID string
	// ParentID is the parent channel snowflake.
	ParentID string
	// Name is the thread name.
	Name string
	// Type is the Discord thread channel type when returned.
	Type *int
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the unmodified JSON response payload.
	Raw json.RawMessage
}

// String implements [fmt.Stringer] omitting Raw payload bytes.
func (r ThreadResult) String() string {
	return fmt.Sprintf("ThreadResult{ID:%q, ParentID:%q, LogID:%q}", r.ID, r.ParentID, r.LogID)
}

// GoString implements [fmt.GoStringer] omitting Raw payload bytes.
func (r ThreadResult) GoString() string {
	return fmt.Sprintf("discord.ThreadResult{ID:%q, ParentID:%q, LogID:%q, Raw:%s}", r.ID, r.ParentID, r.LogID, redactedPlaceholder)
}

// OpenThread creates a Discord thread in a channel or attached to an existing
// message. Options not supported by the selected Discord action are rejected
// before sending. Never retried automatically.
func (c *BotClient) OpenThread(ctx context.Context, req CreateThreadRequest) (ThreadResult, error) {
	channelID, err := validateSnowflake("channel_id", req.ChannelID)
	if err != nil {
		return ThreadResult{}, err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return ThreadResult{}, errors.New("discord: thread name is required")
	}
	if utf8.RuneCountInString(name) > MaxThreadNameLength {
		return ThreadResult{}, fmt.Errorf("discord: thread name exceeds %d characters", MaxThreadNameLength)
	}
	if req.AutoArchiveMinutes != 0 {
		switch req.AutoArchiveMinutes {
		case 60, 1440, 4320, 10080:
		default:
			return ThreadResult{}, errors.New("discord: AutoArchiveMinutes must be 60, 1440, 4320, or 10080")
		}
	}
	if req.SlowmodeSeconds != nil && (*req.SlowmodeSeconds < 0 || *req.SlowmodeSeconds > MaxSlowmodeSeconds) {
		return ThreadResult{}, fmt.Errorf("discord: SlowmodeSeconds must be between 0 and %d", MaxSlowmodeSeconds)
	}

	var res ToolResult
	if strings.TrimSpace(req.MessageID) != "" {
		msgID, idErr := validateSnowflake("message_id", req.MessageID)
		if idErr != nil {
			return ThreadResult{}, idErr
		}
		if req.Type != 0 || req.Invitable != nil || len(req.AppliedTags) > 0 || req.InitialMessage != nil {
			return ThreadResult{}, errors.New("discord: Type, Invitable, AppliedTags, and InitialMessage are not supported when MessageID is set")
		}
		params := CreateThreadFromMessageParams{
			ChannelID:        channelID,
			MessageID:        msgID,
			Name:             name,
			RateLimitPerUser: req.SlowmodeSeconds,
		}
		if req.AutoArchiveMinutes != 0 {
			dur := int64(req.AutoArchiveMinutes)
			params.AutoArchiveDuration = &dur
		}
		res, _, err = c.CreateThreadFromMessage(ctx, params)
	} else {
		if req.Type != 0 && req.Type != 10 && req.Type != 11 && req.Type != 12 {
			return ThreadResult{}, errors.New("discord: thread Type must be 10 (announcement), 11 (public), or 12 (private)")
		}
		if req.Invitable != nil && req.Type != 12 {
			return ThreadResult{}, errors.New("discord: Invitable is only valid for private threads (Type=12)")
		}
		tags := make([]string, 0, len(req.AppliedTags))
		for _, tag := range req.AppliedTags {
			tid, tErr := validateSnowflake("applied_tag", tag)
			if tErr != nil {
				return ThreadResult{}, tErr
			}
			tags = append(tags, tid)
		}
		params := CreateThreadParams{
			ChannelID:        channelID,
			Name:             name,
			Invitable:        req.Invitable,
			AppliedTags:      tags,
			RateLimitPerUser: req.SlowmodeSeconds,
		}
		if req.Type != 0 {
			t := int64(req.Type)
			params.Type = &t
		}
		if req.AutoArchiveMinutes != 0 {
			dur := int64(req.AutoArchiveMinutes)
			params.AutoArchiveDuration = &dur
		}
		if req.InitialMessage != nil {
			if req.InitialMessage.Content == "" && len(req.InitialMessage.Embeds) == 0 {
				return ThreadResult{}, errors.New("discord: InitialMessage requires content or at least one embed")
			}
			rawEmbeds, eErr := validateAndMarshalEmbeds(req.InitialMessage.Content, req.InitialMessage.Embeds)
			if eErr != nil {
				return ThreadResult{}, eErr
			}
			am, amErr := buildAllowedMentions(req.InitialMessage.Content, req.InitialMessage.Mentions, false)
			if amErr != nil {
				return ThreadResult{}, amErr
			}
			msgObj := map[string]any{"allowed_mentions": am}
			if req.InitialMessage.Content != "" {
				msgObj["content"] = req.InitialMessage.Content
			}
			if len(rawEmbeds) > 0 {
				msgObj["embeds"] = rawEmbeds
			}
			rawMsg, _ := json.Marshal(msgObj)
			params.Message = rawMsg
		}
		res, _, err = c.CreateThread(ctx, params)
	}

	out := ThreadResult{ParentID: channelID, Name: name, LogID: res.LogID, Raw: res.Data}
	if err != nil {
		return out, err
	}
	ch, ok, parseErr := parseChannelPayload(res.Data)
	if parseErr != nil {
		return out, fmt.Errorf("%w: %w", ErrUnrecognizedResponse, parseErr)
	}
	if !ok || ch.ID == "" {
		return out, ErrActionResultUncertain
	}
	out.ID = ch.ID
	if ch.ParentID != "" {
		out.ParentID = ch.ParentID
	}
	if ch.Name != "" {
		out.Name = ch.Name
	}
	out.Type = ch.Type
	return out, nil
}

// DirectMessageRequest configures [BotClient.SendDirectMessage].
type DirectMessageRequest struct {
	// RecipientID is the target user snowflake (required).
	RecipientID string
	// Content is the DM text preserved verbatim without TrimSpace
	// (max 2000 Unicode code points). Required if Embeds is empty.
	Content string
	// Embeds holds up to 10 rich embeds.
	Embeds []Embed
	// Mentions controls allowed_mentions (safe default suppresses all pings).
	Mentions MentionPolicy
}

// DirectMessageResult holds the outcome of [BotClient.SendDirectMessage],
// recording LogIDs and Raws from both DM channel opening and message sending.
type DirectMessageResult struct {
	// DMChannelID is the 1-on-1 DM channel snowflake opened by DISCORDBOT_CREATE_DM.
	DMChannelID string
	// MessageID is the sent message snowflake.
	MessageID string
	// Timestamp is the ISO-8601 message timestamp when returned.
	Timestamp string
	// LogIDs lists the Composio execution log IDs in call order.
	LogIDs []string
	// Raws lists the raw JSON payloads in call order.
	Raws []json.RawMessage
}

// String implements [fmt.Stringer] omitting Raws payload bytes.
func (r DirectMessageResult) String() string {
	return fmt.Sprintf("DirectMessageResult{DMChannelID:%q, MessageID:%q, LogIDs:%v}", r.DMChannelID, r.MessageID, r.LogIDs)
}

// GoString implements [fmt.GoStringer] omitting Raws payload bytes.
func (r DirectMessageResult) GoString() string {
	return fmt.Sprintf("discord.DirectMessageResult{DMChannelID:%q, MessageID:%q, LogIDs:%#v, Raws:%s}", r.DMChannelID, r.MessageID, r.LogIDs, redactedPlaceholder)
}

// SendDirectMessage opens (or retrieves) a 1-on-1 DM channel with RecipientID
// via DISCORDBOT_CREATE_DM and sends the message via DISCORDBOT_CREATE_MESSAGE.
// Note: Discord DMs require a custom Discord application; they are unavailable
// on the Composio-managed bot. If message sending fails, DMChannelID and both
// LogIDs/Raws are returned alongside the error.
func (c *BotClient) SendDirectMessage(ctx context.Context, req DirectMessageRequest) (DirectMessageResult, error) {
	recipientID, err := validateSnowflake("recipient_id", req.RecipientID)
	if err != nil {
		return DirectMessageResult{}, err
	}
	if req.Content == "" && len(req.Embeds) == 0 {
		return DirectMessageResult{}, errors.New("discord: content or at least one embed is required")
	}
	if req.Mentions.RepliedUser {
		return DirectMessageResult{}, errors.New("discord: RepliedUser is only valid in ReplyMessage")
	}
	rawEmbeds, err := validateAndMarshalEmbeds(req.Content, req.Embeds)
	if err != nil {
		return DirectMessageResult{}, err
	}
	allowedMentions, err := buildAllowedMentions(req.Content, req.Mentions, false)
	if err != nil {
		return DirectMessageResult{}, err
	}

	dmRes, _, err := c.CreateDM(ctx, CreateDMParams{RecipientID: recipientID})
	out := DirectMessageResult{}
	out.LogIDs, out.Raws = appendCall(out.LogIDs, out.Raws, dmRes.LogID, dmRes.Data)
	if err != nil {
		return out, err
	}
	dmCh, ok, parseErr := parseChannelPayload(dmRes.Data)
	if parseErr != nil {
		return out, fmt.Errorf("%w: %w", ErrUnrecognizedResponse, parseErr)
	}
	if !ok || dmCh.ID == "" {
		return out, ErrActionResultUncertain
	}
	out.DMChannelID = dmCh.ID

	msgRes, _, err := c.CreateMessage(ctx, CreateMessageParams{
		ChannelID:       dmCh.ID,
		Content:         req.Content,
		Embeds:          rawEmbeds,
		AllowedMentions: allowedMentions,
	})
	out.LogIDs, out.Raws = appendCall(out.LogIDs, out.Raws, msgRes.LogID, msgRes.Data)
	if err != nil {
		return out, err
	}
	msg, ok, parseErr := parseMessagePayload(msgRes.Data)
	if parseErr != nil {
		return out, fmt.Errorf("%w: %w", ErrUnrecognizedResponse, parseErr)
	}
	if !ok || msg.ID == "" {
		return out, ErrMessageResultUncertain
	}
	out.MessageID = msg.ID
	out.Timestamp = msg.Timestamp
	return out, nil
}

// Message represents a decoded Discord channel message with snowflake IDs kept
// as strings.
type Message struct {
	// ID is the message snowflake string.
	ID string
	// ChannelID is the channel snowflake string.
	ChannelID string
	// GuildID is the server snowflake string when present.
	GuildID string
	// AuthorID is the author user snowflake string.
	AuthorID string
	// AuthorUsername is the author username when present.
	AuthorUsername string
	// Content is the message text. May be empty if the bot lacks the
	// MESSAGE_CONTENT privileged intent or READ_MESSAGE_HISTORY permission.
	Content string
	// Timestamp is the ISO-8601 creation timestamp.
	Timestamp string
	// EditedTimestamp is non-nil only when the message was edited.
	EditedTimestamp *string
	// Pinned is non-nil when reported by Discord.
	Pinned *bool
}

// ChannelHistoryRequest configures [BotClient.ReadChannelHistory].
type ChannelHistoryRequest struct {
	// ChannelID is the target channel or thread snowflake (required).
	ChannelID string
	// Before fetches messages older than this message snowflake. Mutually
	// exclusive with After and Around.
	Before string
	// After fetches messages newer than this message snowflake. Mutually
	// exclusive with Before and Around.
	After string
	// Around fetches a single page of messages around this message snowflake.
	// Mutually exclusive with Before and After; MaxPages must be 0 or 1.
	Around string
	// PageSize is the number of messages per page (1 to 100, default 50).
	PageSize int
	// MaxPages bounds the number of API calls (default 10; must be >= 0).
	MaxPages int
	// MaxMessages bounds the total messages returned (0 means unlimited).
	MaxMessages int
}

// ChannelHistoryResult holds messages read by [BotClient.ReadChannelHistory]
// sorted in ascending chronological order (oldest first).
type ChannelHistoryResult struct {
	// ChannelID is the channel snowflake.
	ChannelID string
	// Messages holds the retrieved messages sorted oldest-to-newest by
	// snowflake uint64 value (never float64).
	Messages []Message
	// OldestID is the oldest message snowflake in Messages, if any.
	OldestID string
	// NewestID is the newest message snowflake in Messages, if any.
	NewestID string
	// PagesRead is the number of pages fetched.
	PagesRead int
	// Truncated is true when more pages may exist or MaxMessages cut a page.
	Truncated bool
	// LogIDs lists the Composio execution log IDs for every page.
	LogIDs []string
	// Raws lists the raw JSON payloads for every page.
	Raws []json.RawMessage
}

// String implements [fmt.Stringer] omitting message text and Raw payloads.
func (r ChannelHistoryResult) String() string {
	return fmt.Sprintf("ChannelHistoryResult{ChannelID:%q, Messages:%d, PagesRead:%d, Truncated:%t}", r.ChannelID, len(r.Messages), r.PagesRead, r.Truncated)
}

// GoString implements [fmt.GoStringer] omitting message text and Raw payloads.
func (r ChannelHistoryResult) GoString() string {
	return fmt.Sprintf("discord.ChannelHistoryResult{ChannelID:%q, Messages:%d, PagesRead:%d, Truncated:%t, Raws:%s}", r.ChannelID, len(r.Messages), r.PagesRead, r.Truncated, redactedPlaceholder)
}

// ReadChannelHistory paginates DISCORDBOT_LIST_MESSAGES and returns messages in
// ascending chronological order (oldest first, sorted by uint64 snowflake).
//
// Note: If the bot lacks the MESSAGE_CONTENT privileged intent (or
// READ_MESSAGE_HISTORY permission), Discord may return messages with empty
// Content fields even when the call succeeds.
func (c *BotClient) ReadChannelHistory(ctx context.Context, req ChannelHistoryRequest) (ChannelHistoryResult, error) {
	channelID, err := validateSnowflake("channel_id", req.ChannelID)
	if err != nil {
		return ChannelHistoryResult{}, err
	}
	before, after, around, mode, err := validateHistoryAnchors(req.Before, req.After, req.Around)
	if err != nil {
		return ChannelHistoryResult{}, err
	}
	if req.PageSize < 0 || req.PageSize > 100 {
		return ChannelHistoryResult{}, errors.New("discord: PageSize must be between 1 and 100")
	}
	pageSize := req.PageSize
	if pageSize == 0 {
		pageSize = 50
	}
	if req.MaxPages < 0 {
		return ChannelHistoryResult{}, errors.New("discord: MaxPages must not be negative")
	}
	maxPages := req.MaxPages
	if maxPages == 0 {
		if mode == "around" {
			maxPages = 1
		} else {
			maxPages = 10
		}
	}
	if mode == "around" && maxPages > 1 {
		return ChannelHistoryResult{}, errors.New("discord: Around supports at most 1 page")
	}
	if req.MaxMessages < 0 {
		return ChannelHistoryResult{}, errors.New("discord: MaxMessages must not be negative")
	}

	out := ChannelHistoryResult{ChannelID: channelID}
	seenCursors := make(map[string]struct{})
	seenIDs := make(map[string]struct{})
	cursor := before
	if mode == "after" {
		cursor = after
	}

	for page := 0; page < maxPages; page++ {
		if cursor != "" {
			if _, dup := seenCursors[cursor]; dup {
				sortMessagesAscending(out.Messages)
				setHistoryBounds(&out)
				return out, ErrRepeatedCursor
			}
			seenCursors[cursor] = struct{}{}
		}

		lim := int64(pageSize)
		params := ListMessagesParams{ChannelID: channelID, Limit: &lim}
		switch mode {
		case "after":
			params.After = cursor
		case "around":
			params.Around = around
		default:
			params.Before = cursor
		}

		res, _, callErr := c.ListMessages(ctx, params)
		out.LogIDs, out.Raws = appendCall(out.LogIDs, out.Raws, res.LogID, res.Data)
		if callErr != nil {
			sortMessagesAscending(out.Messages)
			setHistoryBounds(&out)
			return out, callErr
		}
		msgs, parseErr := parseMessageListPayload(res.Data)
		if parseErr != nil {
			sortMessagesAscending(out.Messages)
			setHistoryBounds(&out)
			return out, fmt.Errorf("%w: %w", ErrUnrecognizedResponse, parseErr)
		}
		out.PagesRead++
		if len(msgs) == 0 {
			break
		}

		var minID, maxID uint64
		var minStr, maxStr string
		for _, m := range msgs {
			idNum, idErr := parseSnowflakeUint64(m.ID)
			if idErr != nil {
				sortMessagesAscending(out.Messages)
				setHistoryBounds(&out)
				return out, fmt.Errorf("%w: invalid message id %q", ErrUnrecognizedResponse, m.ID)
			}
			if minStr == "" || idNum < minID {
				minID, minStr = idNum, m.ID
			}
			if maxStr == "" || idNum > maxID {
				maxID, maxStr = idNum, m.ID
			}
			if _, dup := seenIDs[m.ID]; dup {
				continue
			}
			seenIDs[m.ID] = struct{}{}
			out.Messages = append(out.Messages, m)
		}

		if req.MaxMessages > 0 && len(out.Messages) >= req.MaxMessages {
			sortMessagesAscending(out.Messages)
			if len(out.Messages) > req.MaxMessages {
				if mode == "after" {
					out.Messages = out.Messages[:req.MaxMessages]
				} else {
					out.Messages = out.Messages[len(out.Messages)-req.MaxMessages:]
				}
				out.Truncated = true
			} else if len(msgs) == pageSize {
				out.Truncated = true
			}
			setHistoryBounds(&out)
			return out, nil
		}

		if len(msgs) < pageSize || mode == "around" {
			break
		}
		if page == maxPages-1 {
			out.Truncated = true
			break
		}
		if mode == "after" {
			cursor = maxStr
		} else {
			cursor = minStr
		}
	}

	sortMessagesAscending(out.Messages)
	setHistoryBounds(&out)
	return out, nil
}

// Guild represents a Discord server (guild) with snowflake ID kept as string.
type Guild struct {
	// ID is the guild snowflake string.
	ID string
	// Name is the guild name.
	Name string
	// Owner is non-nil when reported by Discord.
	Owner *bool
	// ApproximateMemberCount is non-nil when with_counts=true was returned.
	ApproximateMemberCount *int64
	// ApproximatePresenceCount is non-nil when with_counts=true was returned.
	ApproximatePresenceCount *int64
}

// ListGuildsRequest configures [UserClient.ListGuilds].
type ListGuildsRequest struct {
	// Before fetches guilds with IDs smaller than this snowflake. Mutually
	// exclusive with After.
	Before string
	// After fetches guilds with IDs larger than this snowflake. Mutually
	// exclusive with Before.
	After string
	// PageSize is the number of guilds per page (1 to 200, default 200).
	PageSize int
	// WithCounts requests approximate member and presence counts.
	WithCounts bool
	// MaxPages bounds the number of API calls (default 10; must be >= 0).
	MaxPages int
	// MaxGuilds bounds total guilds returned (0 means unlimited).
	MaxGuilds int
}

// GuildListResult holds the guilds returned by [UserClient.ListGuilds].
type GuildListResult struct {
	// Guilds holds the retrieved Discord servers.
	Guilds []Guild
	// PagesRead is the number of pages fetched.
	PagesRead int
	// Truncated is true when more pages may exist or MaxGuilds cut a page.
	Truncated bool
	// LogIDs lists the Composio execution log IDs for every page.
	LogIDs []string
	// Raws lists the raw JSON payloads for every page.
	Raws []json.RawMessage
}

// String implements [fmt.Stringer] omitting Raw payloads.
func (r GuildListResult) String() string {
	return fmt.Sprintf("GuildListResult{Guilds:%d, PagesRead:%d, Truncated:%t}", len(r.Guilds), r.PagesRead, r.Truncated)
}

// GoString implements [fmt.GoStringer] omitting Raw payloads.
func (r GuildListResult) GoString() string {
	return fmt.Sprintf("discord.GuildListResult{Guilds:%d, PagesRead:%d, Truncated:%t, Raws:%s}", len(r.Guilds), r.PagesRead, r.Truncated, redactedPlaceholder)
}

// ListGuilds paginates DISCORD_LIST_MY_GUILDS as the authenticated OAuth2 user.
func (c *UserClient) ListGuilds(ctx context.Context, req ListGuildsRequest) (GuildListResult, error) {
	before := strings.TrimSpace(req.Before)
	after := strings.TrimSpace(req.After)
	if before != "" && after != "" {
		return GuildListResult{}, errors.New("discord: Before and After are mutually exclusive")
	}
	if before != "" {
		var err error
		if before, err = validateSnowflake("before", before); err != nil {
			return GuildListResult{}, err
		}
	}
	if after != "" {
		var err error
		if after, err = validateSnowflake("after", after); err != nil {
			return GuildListResult{}, err
		}
	}
	if req.PageSize < 0 || req.PageSize > 200 {
		return GuildListResult{}, errors.New("discord: PageSize must be between 1 and 200")
	}
	pageSize := req.PageSize
	if pageSize == 0 {
		pageSize = 200
	}
	if req.MaxPages < 0 {
		return GuildListResult{}, errors.New("discord: MaxPages must not be negative")
	}
	maxPages := req.MaxPages
	if maxPages == 0 {
		maxPages = 10
	}
	if req.MaxGuilds < 0 {
		return GuildListResult{}, errors.New("discord: MaxGuilds must not be negative")
	}

	out := GuildListResult{}
	seenCursors := make(map[string]struct{})
	seenIDs := make(map[string]struct{})
	cursor := after
	backward := before != ""
	if backward {
		cursor = before
	}

	for page := 0; page < maxPages; page++ {
		if cursor != "" {
			if _, dup := seenCursors[cursor]; dup {
				return out, ErrRepeatedCursor
			}
			seenCursors[cursor] = struct{}{}
		}
		lim := int64(pageSize)
		params := UserListMyGuildsParams{Limit: &lim}
		if req.WithCounts {
			wc := true
			params.WithCounts = &wc
		}
		if backward {
			params.Before = cursor
		} else {
			params.After = cursor
		}

		res, _, err := c.ListMyGuilds(ctx, params)
		out.LogIDs, out.Raws = appendCall(out.LogIDs, out.Raws, res.LogID, res.Data)
		if err != nil {
			return out, err
		}
		guilds, parseErr := parseGuildListPayload(res.Data)
		if parseErr != nil {
			return out, fmt.Errorf("%w: %w", ErrUnrecognizedResponse, parseErr)
		}
		out.PagesRead++
		if len(guilds) == 0 {
			break
		}

		var nextCursor string
		for i, g := range guilds {
			if _, err := parseSnowflakeUint64(g.ID); err != nil {
				return out, fmt.Errorf("%w: invalid guild id %q", ErrUnrecognizedResponse, g.ID)
			}
			if backward && i == 0 {
				nextCursor = g.ID
			} else if !backward {
				nextCursor = g.ID
			}
			if _, dup := seenIDs[g.ID]; dup {
				continue
			}
			seenIDs[g.ID] = struct{}{}
			out.Guilds = append(out.Guilds, g)
		}

		if req.MaxGuilds > 0 && len(out.Guilds) >= req.MaxGuilds {
			if len(out.Guilds) > req.MaxGuilds {
				out.Guilds = out.Guilds[:req.MaxGuilds]
				out.Truncated = true
			} else if len(guilds) == pageSize {
				out.Truncated = true
			}
			return out, nil
		}
		if len(guilds) < pageSize {
			break
		}
		if page == maxPages-1 {
			out.Truncated = true
			break
		}
		cursor = nextCursor
	}
	return out, nil
}

// ConnectedGuildRequest configures [BotClient.ConnectedGuild].
type ConnectedGuildRequest struct {
	// WithCounts fetches approximate member and presence counts via
	// DISCORDBOT_GET_GUILD after resolving the connected guild.
	WithCounts bool
}

// GuildResult holds the connected server returned by [BotClient.ConnectedGuild].
type GuildResult struct {
	// Guild holds the connected server metadata.
	Guild Guild
	// LogIDs lists the Composio execution log IDs in call order.
	LogIDs []string
	// Raws lists the raw JSON payloads in call order.
	Raws []json.RawMessage
}

// String implements [fmt.Stringer] omitting Raw payloads.
func (r GuildResult) String() string {
	return fmt.Sprintf("GuildResult{GuildID:%q, Name:%q, LogIDs:%v}", r.Guild.ID, r.Guild.Name, r.LogIDs)
}

// GoString implements [fmt.GoStringer] omitting Raw payloads.
func (r GuildResult) GoString() string {
	return fmt.Sprintf("discord.GuildResult{GuildID:%q, Name:%q, LogIDs:%#v, Raws:%s}", r.Guild.ID, r.Guild.Name, r.LogIDs, redactedPlaceholder)
}

// ConnectedGuild returns the server where the Discord Bot is installed using
// DISCORDBOT_GET_CONNECTED_GUILD, optionally enriching with counts via
// DISCORDBOT_GET_GUILD.
func (c *BotClient) ConnectedGuild(ctx context.Context, req ConnectedGuildRequest) (GuildResult, error) {
	res, _, err := c.GetConnectedGuild(ctx, GetConnectedGuildParams{})
	out := GuildResult{}
	out.LogIDs, out.Raws = appendCall(out.LogIDs, out.Raws, res.LogID, res.Data)
	if err != nil {
		return out, err
	}
	g, ok, parseErr := parseGuildPayload(res.Data)
	if parseErr != nil || !ok || g.ID == "" {
		return out, fmt.Errorf("%w: missing guild id", ErrUnrecognizedResponse)
	}
	out.Guild = g
	if !req.WithCounts {
		return out, nil
	}
	wc := true
	detRes, _, err := c.GetGuild(ctx, GetGuildParams{GuildID: g.ID, WithCounts: &wc})
	out.LogIDs, out.Raws = appendCall(out.LogIDs, out.Raws, detRes.LogID, detRes.Data)
	if err != nil {
		return out, err
	}
	full, ok, parseErr := parseGuildPayload(detRes.Data)
	if parseErr != nil || !ok || full.ID == "" {
		return out, fmt.Errorf("%w: missing guild details", ErrUnrecognizedResponse)
	}
	out.Guild = full
	return out, nil
}

// Channel represents a Discord channel with snowflake IDs kept as strings.
type Channel struct {
	// ID is the channel snowflake string.
	ID string
	// GuildID is the server snowflake string when present.
	GuildID string
	// ParentID is the category or parent channel snowflake when present.
	ParentID string
	// Name is the channel name.
	Name string
	// Type is the Discord channel type integer when present.
	Type *int
	// Position is the channel sort position when present.
	Position *int
}

// ListChannelsRequest configures [BotClient.ListChannels].
type ListChannelsRequest struct {
	// GuildID is the server snowflake. When empty, the helper resolves the
	// bot's connected server via DISCORDBOT_GET_CONNECTED_GUILD first.
	GuildID string
}

// ChannelListResult holds channels returned by [BotClient.ListChannels].
type ChannelListResult struct {
	// GuildID is the server snowflake whose channels were listed.
	GuildID string
	// Channels holds all channels returned by DISCORDBOT_LIST_GUILD_CHANNELS.
	Channels []Channel
	// LogIDs lists the Composio execution log IDs in call order.
	LogIDs []string
	// Raws lists the raw JSON payloads in call order.
	Raws []json.RawMessage
}

// String implements [fmt.Stringer] omitting Raw payloads.
func (r ChannelListResult) String() string {
	return fmt.Sprintf("ChannelListResult{GuildID:%q, Channels:%d, LogIDs:%v}", r.GuildID, len(r.Channels), r.LogIDs)
}

// GoString implements [fmt.GoStringer] omitting Raw payloads.
func (r ChannelListResult) GoString() string {
	return fmt.Sprintf("discord.ChannelListResult{GuildID:%q, Channels:%d, LogIDs:%#v, Raws:%s}", r.GuildID, len(r.Channels), r.LogIDs, redactedPlaceholder)
}

// ListChannels lists all channels in a Discord server. When GuildID is empty,
// it resolves the connected server via DISCORDBOT_GET_CONNECTED_GUILD first.
func (c *BotClient) ListChannels(ctx context.Context, req ListChannelsRequest) (ChannelListResult, error) {
	out := ChannelListResult{}
	guildID := strings.TrimSpace(req.GuildID)
	if guildID != "" {
		var err error
		if guildID, err = validateSnowflake("guild_id", guildID); err != nil {
			return out, err
		}
	} else {
		gRes, err := c.ConnectedGuild(ctx, ConnectedGuildRequest{})
		out.LogIDs = append(out.LogIDs, gRes.LogIDs...)
		out.Raws = append(out.Raws, gRes.Raws...)
		if err != nil {
			return out, err
		}
		guildID = gRes.Guild.ID
	}
	out.GuildID = guildID

	res, _, err := c.ListGuildChannels(ctx, ListGuildChannelsParams{GuildID: guildID})
	out.LogIDs, out.Raws = appendCall(out.LogIDs, out.Raws, res.LogID, res.Data)
	if err != nil {
		return out, err
	}
	channels, parseErr := parseChannelListPayload(res.Data)
	if parseErr != nil {
		return out, fmt.Errorf("%w: %w", ErrUnrecognizedResponse, parseErr)
	}
	out.Channels = channels
	return out, nil
}

// validateSnowflake trims id and verifies it is a valid unsigned 64-bit
// decimal Discord snowflake string (17 to 20 digits, never parsed via float64).
func validateSnowflake(field, id string) (string, error) {
	trimmed := strings.TrimSpace(id)
	if trimmed == "" {
		return "", fmt.Errorf("discord: %s is required", field)
	}
	if _, err := parseSnowflakeUint64(trimmed); err != nil {
		return "", fmt.Errorf("discord: invalid %s snowflake: %w", field, err)
	}
	return trimmed, nil
}

// parseSnowflakeUint64 parses a Discord snowflake decimal string as uint64.
func parseSnowflakeUint64(id string) (uint64, error) {
	if len(id) < 17 || len(id) > 20 {
		return 0, errors.New("snowflake must be 17 to 20 decimal digits")
	}
	for i := 0; i < len(id); i++ {
		if id[i] < '0' || id[i] > '9' {
			return 0, errors.New("snowflake must contain only ASCII digits")
		}
	}
	v, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return 0, errors.New("snowflake overflows uint64")
	}
	return v, nil
}

// snowflakeTimestamp extracts the UTC creation time encoded in a Discord
// snowflake ID.
func snowflakeTimestamp(id string) (time.Time, error) {
	v, err := parseSnowflakeUint64(id)
	if err != nil {
		return time.Time{}, err
	}
	ms := int64(v>>22) + discordEpochMillis
	return time.UnixMilli(ms).UTC(), nil
}

// validateAndMarshalEmbeds validates content length (Unicode code points) and
// all official Discord embed limits, returning marshaled embed JSON objects.
func validateAndMarshalEmbeds(content string, embeds []Embed) ([]json.RawMessage, error) {
	if utf8.RuneCountInString(content) > MaxContentLength {
		return nil, fmt.Errorf("discord: content exceeds %d characters", MaxContentLength)
	}
	if len(embeds) > MaxEmbeds {
		return nil, fmt.Errorf("discord: at most %d embeds are allowed per message", MaxEmbeds)
	}
	if len(embeds) == 0 {
		return nil, nil
	}
	totalChars := 0
	rawEmbeds := make([]json.RawMessage, 0, len(embeds))
	for i, e := range embeds {
		if e.Color != nil && (*e.Color < 0 || *e.Color > 0xFFFFFF) {
			return nil, fmt.Errorf("discord: embed[%d] color must be between 0 and 0xFFFFFF", i)
		}
		titleLen := utf8.RuneCountInString(e.Title)
		if titleLen > MaxEmbedTitleLength {
			return nil, fmt.Errorf("discord: embed[%d] title exceeds %d characters", i, MaxEmbedTitleLength)
		}
		descLen := utf8.RuneCountInString(e.Description)
		if descLen > MaxEmbedDescriptionLength {
			return nil, fmt.Errorf("discord: embed[%d] description exceeds %d characters", i, MaxEmbedDescriptionLength)
		}
		totalChars += titleLen + descLen
		if e.Footer != nil {
			fLen := utf8.RuneCountInString(e.Footer.Text)
			if fLen > MaxEmbedFooterTextLength {
				return nil, fmt.Errorf("discord: embed[%d] footer text exceeds %d characters", i, MaxEmbedFooterTextLength)
			}
			totalChars += fLen
		}
		if e.Author != nil {
			aLen := utf8.RuneCountInString(e.Author.Name)
			if aLen > MaxEmbedAuthorNameLength {
				return nil, fmt.Errorf("discord: embed[%d] author name exceeds %d characters", i, MaxEmbedAuthorNameLength)
			}
			totalChars += aLen
		}
		if len(e.Fields) > MaxEmbedFields {
			return nil, fmt.Errorf("discord: embed[%d] exceeds %d fields", i, MaxEmbedFields)
		}
		for j, f := range e.Fields {
			nLen := utf8.RuneCountInString(f.Name)
			vLen := utf8.RuneCountInString(f.Value)
			if nLen == 0 || vLen == 0 {
				return nil, fmt.Errorf("discord: embed[%d] field[%d] requires non-empty name and value", i, j)
			}
			if nLen > MaxEmbedFieldNameLength {
				return nil, fmt.Errorf("discord: embed[%d] field[%d] name exceeds %d characters", i, j, MaxEmbedFieldNameLength)
			}
			if vLen > MaxEmbedFieldValueLength {
				return nil, fmt.Errorf("discord: embed[%d] field[%d] value exceeds %d characters", i, j, MaxEmbedFieldValueLength)
			}
			totalChars += nLen + vLen
		}
		b, _ := json.Marshal(e)
		rawEmbeds = append(rawEmbeds, b)
	}
	if totalChars > MaxEmbedTotalLength {
		return nil, fmt.Errorf("discord: combined embed text exceeds %d characters", MaxEmbedTotalLength)
	}
	return rawEmbeds, nil
}

// buildAllowedMentions validates MentionPolicy against content and returns a
// marshaled Discord allowed_mentions JSON object. Zero policy always emits
// {"parse":[]} so no notifications (not even <@id> user mentions) are sent.
func buildAllowedMentions(content string, policy MentionPolicy, isReply bool) (json.RawMessage, error) {
	if broadcastMentionPattern.MatchString(content) && !policy.AllowEveryone {
		return nil, fmt.Errorf("%w: @everyone/@here requires AllowEveryone=true", ErrMentionNotAllowed)
	}
	if roleMentionPattern.MatchString(content) && !policy.AllowRoles {
		return nil, fmt.Errorf("%w: role mention requires AllowRoles=true", ErrMentionNotAllowed)
	}
	if len(policy.RoleIDs) > 0 && !policy.AllowRoles {
		return nil, fmt.Errorf("%w: RoleIDs requires AllowRoles=true", ErrMentionNotAllowed)
	}
	if policy.AllowUsers && len(policy.UserIDs) > 0 {
		return nil, errors.New("discord: AllowUsers and UserIDs are mutually exclusive")
	}
	if len(policy.RoleIDs) > MaxAllowedMentionIDs {
		return nil, fmt.Errorf("discord: RoleIDs exceeds maximum of %d", MaxAllowedMentionIDs)
	}
	if len(policy.UserIDs) > MaxAllowedMentionIDs {
		return nil, fmt.Errorf("discord: UserIDs exceeds maximum of %d", MaxAllowedMentionIDs)
	}

	parse := make([]string, 0, 3)
	if policy.AllowEveryone {
		parse = append(parse, "everyone")
	}
	var roles []string
	if policy.AllowRoles {
		if len(policy.RoleIDs) > 0 {
			roles = make([]string, 0, len(policy.RoleIDs))
			for _, id := range policy.RoleIDs {
				rid, err := validateSnowflake("role_id", id)
				if err != nil {
					return nil, err
				}
				roles = append(roles, rid)
			}
		} else {
			parse = append(parse, "roles")
		}
	}
	var users []string
	if policy.AllowUsers {
		parse = append(parse, "users")
	} else if len(policy.UserIDs) > 0 {
		users = make([]string, 0, len(policy.UserIDs))
		for _, id := range policy.UserIDs {
			uid, err := validateSnowflake("user_id", id)
			if err != nil {
				return nil, err
			}
			users = append(users, uid)
		}
	}

	payload := map[string]any{"parse": parse}
	if len(roles) > 0 {
		payload["roles"] = roles
	}
	if len(users) > 0 {
		payload["users"] = users
	}
	if isReply {
		payload["replied_user"] = policy.RepliedUser
	}
	b, _ := json.Marshal(payload)
	return b, nil
}

// messageFlags combines optional Discord message flag bits.
func messageFlags(suppressEmbeds, suppressNotifications bool) *int64 {
	var f int64
	if suppressEmbeds {
		f |= flagSuppressEmbeds
	}
	if suppressNotifications {
		f |= flagSuppressNotifications
	}
	if f == 0 {
		return nil
	}
	return &f
}

// appendCall appends a call's LogID and raw Data to slice accumulators.
func appendCall(logIDs []string, raws []json.RawMessage, logID string, raw json.RawMessage) ([]string, []json.RawMessage) {
	if logID != "" {
		logIDs = append(logIDs, logID)
	}
	if len(raw) > 0 {
		raws = append(raws, raw)
	}
	return logIDs, raws
}

// validateHistoryAnchors enforces mutual exclusivity of Before, After, and Around.
func validateHistoryAnchors(before, after, around string) (string, string, string, string, error) {
	b := strings.TrimSpace(before)
	a := strings.TrimSpace(after)
	r := strings.TrimSpace(around)
	count := 0
	if b != "" {
		count++
	}
	if a != "" {
		count++
	}
	if r != "" {
		count++
	}
	if count > 1 {
		return "", "", "", "", errors.New("discord: Before, After, and Around are mutually exclusive")
	}
	var err error
	if b != "" {
		if b, err = validateSnowflake("before", b); err != nil {
			return "", "", "", "", err
		}
		return b, "", "", "before", nil
	}
	if a != "" {
		if a, err = validateSnowflake("after", a); err != nil {
			return "", "", "", "", err
		}
		return "", a, "", "after", nil
	}
	if r != "" {
		if r, err = validateSnowflake("around", r); err != nil {
			return "", "", "", "", err
		}
		return "", "", r, "around", nil
	}
	return "", "", "", "before", nil
}

// sortMessagesAscending sorts messages oldest-to-newest by uint64 snowflake.
func sortMessagesAscending(msgs []Message) {
	sort.SliceStable(msgs, func(i, j int) bool {
		a, _ := parseSnowflakeUint64(msgs[i].ID)
		b, _ := parseSnowflakeUint64(msgs[j].ID)
		return a < b
	})
}

// setHistoryBounds populates OldestID and NewestID from sorted Messages.
func setHistoryBounds(res *ChannelHistoryResult) {
	if len(res.Messages) == 0 {
		res.OldestID = ""
		res.NewestID = ""
		return
	}
	res.OldestID = res.Messages[0].ID
	res.NewestID = res.Messages[len(res.Messages)-1].ID
}

// wireMessage mirrors the Discord message fields decoded by helpers.
type wireMessage struct {
	// ID is the message snowflake.
	ID string `json:"id"`
	// ChannelID is the channel snowflake.
	ChannelID string `json:"channel_id"`
	// GuildID is the server snowflake.
	GuildID string `json:"guild_id"`
	// Content is the message text.
	Content string `json:"content"`
	// Timestamp is the ISO-8601 creation timestamp.
	Timestamp string `json:"timestamp"`
	// EditedTimestamp is the optional ISO-8601 edit timestamp.
	EditedTimestamp *string `json:"edited_timestamp"`
	// Pinned reports whether the message is pinned.
	Pinned *bool `json:"pinned"`
	// Author holds the decoded message author subset.
	Author *struct {
		ID       string `json:"id"`
		Username string `json:"username"`
	} `json:"author"`
}

// toMessage converts a wireMessage into a public [Message].
func (w wireMessage) toMessage() Message {
	m := Message{
		ID:              w.ID,
		ChannelID:       w.ChannelID,
		GuildID:         w.GuildID,
		Content:         w.Content,
		Timestamp:       w.Timestamp,
		EditedTimestamp: w.EditedTimestamp,
		Pinned:          w.Pinned,
	}
	if w.Author != nil {
		m.AuthorID = w.Author.ID
		m.AuthorUsername = w.Author.Username
	}
	return m
}

// parseMessagePayload decodes a single Discord message from raw JSON,
// supporting direct objects or envelope keys ("message", "data", "response_data").
func parseMessagePayload(raw json.RawMessage) (Message, bool, error) {
	body := unwrapToolData(raw)
	if len(body) == 0 {
		return Message{}, false, errors.New("empty payload")
	}
	var env map[string]json.RawMessage
	if err := json.Unmarshal(body, &env); err != nil {
		return Message{}, false, err
	}
	for _, key := range []string{"message", "data", "response_data"} {
		if sub, ok := env[key]; ok && len(bytes.TrimSpace(sub)) > 0 && bytes.TrimSpace(sub)[0] == '{' {
			body = sub
			break
		}
	}
	var wm wireMessage
	if err := json.Unmarshal(body, &wm); err != nil {
		return Message{}, false, err
	}
	if wm.ID == "" {
		return Message{}, false, nil
	}
	return wm.toMessage(), true, nil
}

// parseMessageListPayload decodes a list of Discord messages from either a JSON
// array or an envelope containing "messages", "items", "data", or "response_data".
func parseMessageListPayload(raw json.RawMessage) ([]Message, error) {
	arr, err := extractJSONArray(raw, "messages", "items", "data", "response_data")
	if err != nil {
		return nil, err
	}
	out := make([]Message, 0, len(arr))
	for i, item := range arr {
		var wm wireMessage
		if err := json.Unmarshal(item, &wm); err != nil {
			return nil, fmt.Errorf("message[%d]: %w", i, err)
		}
		if wm.ID == "" {
			return nil, fmt.Errorf("message[%d]: missing id", i)
		}
		out = append(out, wm.toMessage())
	}
	return out, nil
}

// wireChannel mirrors Discord channel/thread fields decoded by helpers.
type wireChannel struct {
	// ID is the channel snowflake.
	ID string `json:"id"`
	// GuildID is the server snowflake.
	GuildID string `json:"guild_id"`
	// ParentID is the parent category or channel snowflake.
	ParentID string `json:"parent_id"`
	// Name is the channel name.
	Name string `json:"name"`
	// Type is the Discord channel type code.
	Type *int `json:"type"`
	// Position is the channel sort position.
	Position *int `json:"position"`
}

// parseChannelPayload decodes a single Discord channel or thread object.
func parseChannelPayload(raw json.RawMessage) (Channel, bool, error) {
	body := unwrapToolData(raw)
	if len(body) == 0 {
		return Channel{}, false, errors.New("empty payload")
	}
	var env map[string]json.RawMessage
	if err := json.Unmarshal(body, &env); err != nil {
		return Channel{}, false, err
	}
	for _, key := range []string{"channel", "thread", "data", "response_data"} {
		if sub, ok := env[key]; ok && len(bytes.TrimSpace(sub)) > 0 && bytes.TrimSpace(sub)[0] == '{' {
			body = sub
			break
		}
	}
	var wc wireChannel
	if err := json.Unmarshal(body, &wc); err != nil {
		return Channel{}, false, err
	}
	if wc.ID == "" {
		return Channel{}, false, nil
	}
	return Channel(wc), true, nil
}

// parseChannelListPayload decodes a list of Discord channels.
func parseChannelListPayload(raw json.RawMessage) ([]Channel, error) {
	arr, err := extractJSONArray(raw, "channels", "items", "data", "response_data")
	if err != nil {
		return nil, err
	}
	out := make([]Channel, 0, len(arr))
	for i, item := range arr {
		var wc wireChannel
		if err := json.Unmarshal(item, &wc); err != nil {
			return nil, fmt.Errorf("channel[%d]: %w", i, err)
		}
		if wc.ID == "" {
			return nil, fmt.Errorf("channel[%d]: missing id", i)
		}
		out = append(out, Channel(wc))
	}
	return out, nil
}

// wireGuild mirrors Discord guild fields decoded by helpers.
type wireGuild struct {
	// ID is the guild snowflake.
	ID string `json:"id"`
	// GuildID is an alternative guild snowflake key returned by some tools.
	GuildID string `json:"guild_id"`
	// Name is the guild name.
	Name string `json:"name"`
	// Owner reports whether the authenticated user owns the guild.
	Owner *bool `json:"owner"`
	// ApproximateMemberCount is the approximate member count when requested.
	ApproximateMemberCount *int64 `json:"approximate_member_count"`
	// ApproximatePresenceCount is the approximate online count when requested.
	ApproximatePresenceCount *int64 `json:"approximate_presence_count"`
}

// parseGuildPayload decodes a single Discord guild object.
func parseGuildPayload(raw json.RawMessage) (Guild, bool, error) {
	body := unwrapToolData(raw)
	if len(body) == 0 {
		return Guild{}, false, errors.New("empty payload")
	}
	var env map[string]json.RawMessage
	if err := json.Unmarshal(body, &env); err != nil {
		return Guild{}, false, err
	}
	for _, key := range []string{"guild", "data", "response_data"} {
		if sub, ok := env[key]; ok && len(bytes.TrimSpace(sub)) > 0 && bytes.TrimSpace(sub)[0] == '{' {
			body = sub
			break
		}
	}
	var wg wireGuild
	if err := json.Unmarshal(body, &wg); err != nil {
		return Guild{}, false, err
	}
	id := wg.ID
	if id == "" {
		id = wg.GuildID
	}
	if id == "" {
		return Guild{}, false, nil
	}
	return Guild{
		ID:                       id,
		Name:                     wg.Name,
		Owner:                    wg.Owner,
		ApproximateMemberCount:   wg.ApproximateMemberCount,
		ApproximatePresenceCount: wg.ApproximatePresenceCount,
	}, true, nil
}

// parseGuildListPayload decodes a list of Discord guilds.
func parseGuildListPayload(raw json.RawMessage) ([]Guild, error) {
	arr, err := extractJSONArray(raw, "guilds", "items", "data", "response_data")
	if err != nil {
		return nil, err
	}
	out := make([]Guild, 0, len(arr))
	for i, item := range arr {
		var wg wireGuild
		if err := json.Unmarshal(item, &wg); err != nil {
			return nil, fmt.Errorf("guild[%d]: %w", i, err)
		}
		if wg.ID == "" {
			return nil, fmt.Errorf("guild[%d]: missing id", i)
		}
		out = append(out, Guild{
			ID:                       wg.ID,
			Name:                     wg.Name,
			Owner:                    wg.Owner,
			ApproximateMemberCount:   wg.ApproximateMemberCount,
			ApproximatePresenceCount: wg.ApproximatePresenceCount,
		})
	}
	return out, nil
}

// extractJSONArray extracts a JSON array either at the root or under one of the
// recognized envelope keys. Unrecognized shapes return an error.
func extractJSONArray(raw json.RawMessage, keys ...string) ([]json.RawMessage, error) {
	body := unwrapToolData(raw)
	if len(body) == 0 {
		return nil, errors.New("empty payload")
	}
	if body[0] == '[' {
		var arr []json.RawMessage
		if err := json.Unmarshal(body, &arr); err != nil {
			return nil, err
		}
		return arr, nil
	}
	if body[0] != '{' {
		return nil, errors.New("expected JSON array or object")
	}
	var env map[string]json.RawMessage
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, err
	}
	for _, key := range keys {
		sub, ok := env[key]
		if !ok {
			continue
		}
		trimmed := bytes.TrimSpace(sub)
		if len(trimmed) > 0 && trimmed[0] == '[' {
			var arr []json.RawMessage
			_ = json.Unmarshal(trimmed, &arr)
			return arr, nil
		}
	}
	return nil, errors.New("no recognized list key in response")
}
