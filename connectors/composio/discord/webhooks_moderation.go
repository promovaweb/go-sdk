package discord

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

// Official Discord limits for webhooks and destructive moderation actions.
const (
	// MaxWebhookUsernameLength is the maximum Unicode code points in a webhook username.
	MaxWebhookUsernameLength = 80
	// MaxDeleteMessageSeconds is the maximum message history window (7 days) on ban.
	MaxDeleteMessageSeconds = 604800
	// MaxBulkBanUsers is the maximum users in a single bulk ban call.
	MaxBulkBanUsers = 200
	// MinBulkDeleteMessages is the minimum message IDs in bulk delete.
	MinBulkDeleteMessages = 2
	// MaxBulkDeleteMessages is the maximum message IDs in bulk delete.
	MaxBulkDeleteMessages = 100
	// bulkDeleteMaxAge is Discord's 14-day age limit for bulk message deletion.
	bulkDeleteMaxAge = 14 * 24 * time.Hour
)

// officialDiscordWebhookHosts lists the official Discord hosts accepted by
// [parseOfficialWebhookURL].
var officialDiscordWebhookHosts = map[string]struct{}{
	"discord.com":           {},
	"discordapp.com":        {},
	"ptb.discord.com":       {},
	"canary.discord.com":    {},
	"ptb.discordapp.com":    {},
	"canary.discordapp.com": {},
}

// SendWebhookRequest configures [BotClient.SendWebhook]. Provide either
// WebhookID + WebhookToken or WebhookURL (mutually exclusive).
type SendWebhookRequest struct {
	// WebhookID is the webhook snowflake. Mutually exclusive with WebhookURL.
	WebhookID string
	// WebhookToken is the secret webhook token wrapped in [Secret]. Mutually
	// exclusive with WebhookURL.
	WebhookToken Secret
	// WebhookURL is the full official Discord webhook URL wrapped in [Secret]
	// (https://discord.com/api/webhooks/<id>/<token> or official ptb/canary/
	// discordapp.com hosts). Mutually exclusive with WebhookID/WebhookToken.
	WebhookURL Secret
	// Content is the message text preserved verbatim without TrimSpace
	// (max 2000 Unicode code points).
	Content string
	// Embeds holds up to 10 rich embeds.
	Embeds []Embed
	// Poll is an optional Discord poll JSON object.
	Poll json.RawMessage
	// Username overrides the webhook display name (max 80 Unicode code points).
	Username string
	// AvatarURL overrides the webhook avatar URL (must be https).
	AvatarURL string
	// ThreadID posts into an existing thread snowflake. Mutually exclusive with
	// ThreadName.
	ThreadID string
	// ThreadName creates a new forum thread (max 100 Unicode code points).
	// Mutually exclusive with ThreadID.
	ThreadName string
	// AppliedTags applies forum tag snowflakes. Only valid with ThreadName.
	AppliedTags []string
	// Wait controls DISCORDBOT_EXECUTE_WEBHOOK's wait flag. Discord/Composio
	// defaults to true; pass a pointer to false to send false explicitly.
	Wait *bool
	// TTS sends a text-to-speech message when true.
	TTS bool
	// SuppressEmbeds sets the SUPPRESS_EMBEDS flag when true.
	SuppressEmbeds bool
	// SuppressNotifications sets the SUPPRESS_NOTIFICATIONS flag when true.
	SuppressNotifications bool
	// Mentions controls allowed_mentions. Zero value suppresses all pings,
	// including individual user mentions (<@id>).
	Mentions MentionPolicy
}

// WebhookMessageResult holds the output of [BotClient.SendWebhook]. Its String
// and GoString methods never print Raw so webhook tokens cannot leak into logs.
type WebhookMessageResult struct {
	// MessageID is the created message snowflake (empty when Wait is false).
	MessageID string
	// ChannelID is the destination channel snowflake when returned.
	ChannelID string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the unmodified JSON response payload. Never printed by String
	// or GoString.
	Raw json.RawMessage
}

// String implements [fmt.Stringer] without printing Raw payload bytes.
func (r WebhookMessageResult) String() string {
	return fmt.Sprintf("WebhookMessageResult{MessageID:%q, ChannelID:%q, LogID:%q}", r.MessageID, r.ChannelID, r.LogID)
}

// GoString implements [fmt.GoStringer] without printing Raw payload bytes.
func (r WebhookMessageResult) GoString() string {
	return fmt.Sprintf("discord.WebhookMessageResult{MessageID:%q, ChannelID:%q, LogID:%q, Raw:%s}", r.MessageID, r.ChannelID, r.LogID, redactedPlaceholder)
}

// SendWebhook executes a Discord webhook via DISCORDBOT_EXECUTE_WEBHOOK with
// official host validation, safe allowed_mentions, and strict secret redaction.
// Never retried automatically.
func (c *BotClient) SendWebhook(ctx context.Context, req SendWebhookRequest) (WebhookMessageResult, error) {
	webhookID, webhookToken, err := resolveWebhookCredentials(req.WebhookID, req.WebhookToken, req.WebhookURL)
	if err != nil {
		return WebhookMessageResult{}, err
	}
	hasPoll := len(strings.TrimSpace(string(req.Poll))) > 0
	if req.Content == "" && len(req.Embeds) == 0 && !hasPoll {
		return WebhookMessageResult{}, errors.New("discord: webhook requires content, embeds, or poll")
	}
	if req.Mentions.RepliedUser {
		return WebhookMessageResult{}, errors.New("discord: RepliedUser is only valid in ReplyMessage")
	}
	rawEmbeds, err := validateAndMarshalEmbeds(req.Content, req.Embeds)
	if err != nil {
		return WebhookMessageResult{}, err
	}
	allowedMentions, err := buildAllowedMentions(req.Content, req.Mentions, false)
	if err != nil {
		return WebhookMessageResult{}, err
	}
	username := strings.TrimSpace(req.Username)
	if utf8.RuneCountInString(username) > MaxWebhookUsernameLength {
		return WebhookMessageResult{}, fmt.Errorf("discord: webhook username exceeds %d characters", MaxWebhookUsernameLength)
	}
	avatarURL := strings.TrimSpace(req.AvatarURL)
	if avatarURL != "" {
		u, uErr := url.Parse(avatarURL)
		if uErr != nil || u.Scheme != "https" || u.Host == "" {
			return WebhookMessageResult{}, errors.New("discord: AvatarURL must be a valid https URL")
		}
	}
	threadID := strings.TrimSpace(req.ThreadID)
	threadName := strings.TrimSpace(req.ThreadName)
	if threadID != "" && threadName != "" {
		return WebhookMessageResult{}, errors.New("discord: ThreadID and ThreadName are mutually exclusive")
	}
	if threadID != "" {
		if threadID, err = validateSnowflake("thread_id", threadID); err != nil {
			return WebhookMessageResult{}, err
		}
	}
	if utf8.RuneCountInString(threadName) > MaxThreadNameLength {
		return WebhookMessageResult{}, fmt.Errorf("discord: ThreadName exceeds %d characters", MaxThreadNameLength)
	}
	if len(req.AppliedTags) > 0 && threadName == "" {
		return WebhookMessageResult{}, errors.New("discord: AppliedTags requires ThreadName")
	}
	tags := make([]string, 0, len(req.AppliedTags))
	for _, t := range req.AppliedTags {
		tid, tErr := validateSnowflake("applied_tag", t)
		if tErr != nil {
			return WebhookMessageResult{}, tErr
		}
		tags = append(tags, tid)
	}

	params := ExecuteWebhookParams{
		WebhookID:       webhookID,
		WebhookToken:    webhookToken,
		Content:         req.Content,
		Embeds:          rawEmbeds,
		Poll:            req.Poll,
		Username:        username,
		AvatarURL:       avatarURL,
		ThreadID:        threadID,
		ThreadName:      threadName,
		AppliedTags:     tags,
		Wait:            req.Wait,
		AllowedMentions: allowedMentions,
		Flags:           messageFlags(req.SuppressEmbeds, req.SuppressNotifications),
	}
	if req.TTS {
		tts := true
		params.Tts = &tts
	}

	res, _, callErr := c.ExecuteWebhook(ctx, params)
	secrets := []string{webhookToken, req.WebhookURL.Expose()}
	out := WebhookMessageResult{
		LogID: redactWebhookSecrets(res.LogID, secrets...),
		Raw:   redactJSONRaw(res.Data, secrets...),
	}
	if callErr != nil {
		return out, scrubErrorSecrets(callErr, secrets...)
	}

	// When Wait is explicitly false, Discord returns 204/empty body without a message ID.
	if req.Wait != nil && !*req.Wait {
		if msg, ok, _ := parseMessagePayload(out.Raw); ok {
			out.MessageID = msg.ID
			out.ChannelID = msg.ChannelID
		}
		return out, nil
	}

	msg, ok, parseErr := parseMessagePayload(out.Raw)
	if parseErr != nil {
		return out, fmt.Errorf("%w: %s", ErrUnrecognizedResponse, redactWebhookSecrets(parseErr.Error(), secrets...))
	}
	if !ok || msg.ID == "" {
		return out, ErrMessageResultUncertain
	}
	out.MessageID = msg.ID
	out.ChannelID = msg.ChannelID
	return out, nil
}

// resolveWebhookCredentials validates either WebhookID+WebhookToken or
// WebhookURL and returns the extracted (id, token) pair.
func resolveWebhookCredentials(id string, token, rawURL Secret) (string, string, error) {
	hasIDOrToken := strings.TrimSpace(id) != "" || !token.IsEmpty()
	hasURL := !rawURL.IsEmpty()
	if hasIDOrToken && hasURL {
		return "", "", errors.New("discord: provide either WebhookID+WebhookToken or WebhookURL, not both")
	}
	if hasURL {
		return parseOfficialWebhookURL(rawURL.Expose())
	}
	wid, err := validateSnowflake("webhook_id", id)
	if err != nil {
		return "", "", err
	}
	tok := token.Expose()
	if tok == "" {
		return "", "", errors.New("discord: webhook_token is required")
	}
	return wid, tok, nil
}

// parseOfficialWebhookURL parses a Discord webhook URL, accepting ONLY https
// URLs on official Discord hosts (discord.com, discordapp.com, ptb/canary
// subdomains) and path /api[/vN]/webhooks/<snowflake>/<token>.
func parseOfficialWebhookURL(raw string) (string, string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return "", "", errors.New("discord: WebhookURL must be a valid https Discord webhook URL")
	}
	if u.User != nil {
		return "", "", errors.New("discord: WebhookURL must not contain userinfo")
	}
	host := strings.ToLower(u.Hostname())
	if _, ok := officialDiscordWebhookHosts[host]; !ok {
		return "", "", errors.New("discord: WebhookURL host is not an official Discord domain")
	}
	if u.Port() != "" && u.Port() != "443" {
		return "", "", errors.New("discord: WebhookURL must use the standard https port")
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	// Expected: api/webhooks/<id>/<token> OR api/v10/webhooks/<id>/<token>
	var wid, tok string
	switch {
	case len(parts) == 4 && parts[0] == "api" && parts[1] == "webhooks":
		wid, tok = parts[2], parts[3]
	case len(parts) == 5 && parts[0] == "api" && strings.HasPrefix(parts[1], "v") && parts[2] == "webhooks":
		wid, tok = parts[3], parts[4]
	default:
		return "", "", errors.New("discord: WebhookURL path must match /api/webhooks/<id>/<token>")
	}
	validID, err := validateSnowflake("webhook_id", wid)
	if err != nil {
		return "", "", errors.New("discord: WebhookURL contains an invalid webhook id")
	}
	if strings.TrimSpace(tok) == "" {
		return "", "", errors.New("discord: WebhookURL is missing webhook token")
	}
	return validID, tok, nil
}

// ActionResult holds the outcome of a guarded destructive or moderation helper.
type ActionResult struct {
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the unmodified JSON response payload.
	Raw json.RawMessage
}

// String implements [fmt.Stringer] omitting Raw payload bytes.
func (r ActionResult) String() string {
	return fmt.Sprintf("ActionResult{LogID:%q}", r.LogID)
}

// GoString implements [fmt.GoStringer] omitting Raw payload bytes.
func (r ActionResult) GoString() string {
	return fmt.Sprintf("discord.ActionResult{LogID:%q, Raw:%s}", r.LogID, redactedPlaceholder)
}

// BanMemberRequest configures [BotClient.BanMember].
type BanMemberRequest struct {
	// GuildID is the server snowflake (required).
	GuildID string
	// UserID is the target user snowflake (required).
	UserID string
	// DeleteMessageSeconds deletes the user's recent messages (0 to 604800).
	DeleteMessageSeconds *int64
	// Confirm must be true to execute this irreversible ban.
	Confirm bool
}

// BanMember permanently bans a user from a Discord server. Requires
// Confirm: true and never retries automatically.
func (c *BotClient) BanMember(ctx context.Context, req BanMemberRequest) (ActionResult, error) {
	if !req.Confirm {
		return ActionResult{}, fmt.Errorf("%w: BanMember requires Confirm=true", ErrConfirmationRequired)
	}
	guildID, err := validateSnowflake("guild_id", req.GuildID)
	if err != nil {
		return ActionResult{}, err
	}
	userID, err := validateSnowflake("user_id", req.UserID)
	if err != nil {
		return ActionResult{}, err
	}
	if req.DeleteMessageSeconds != nil && (*req.DeleteMessageSeconds < 0 || *req.DeleteMessageSeconds > MaxDeleteMessageSeconds) {
		return ActionResult{}, fmt.Errorf("discord: DeleteMessageSeconds must be between 0 and %d", MaxDeleteMessageSeconds)
	}
	res, _, err := c.BanUserFromGuild(ctx, BanUserFromGuildParams{
		GuildID:              guildID,
		UserID:               userID,
		DeleteMessageSeconds: req.DeleteMessageSeconds,
	})
	return ActionResult{LogID: res.LogID, Raw: res.Data}, err
}

// BulkBanMembersRequest configures [BotClient.BulkBanMembers].
type BulkBanMembersRequest struct {
	// GuildID is the server snowflake (required).
	GuildID string
	// UserIDs lists 1 to 200 user snowflakes to ban.
	UserIDs []string
	// DeleteMessageSeconds deletes recent messages (0 to 604800).
	DeleteMessageSeconds *int64
	// Confirm must be true to execute this irreversible bulk ban.
	Confirm bool
}

// BulkBanResult holds the per-user outcome of [BotClient.BulkBanMembers].
type BulkBanResult struct {
	// BannedUsers lists user snowflakes successfully banned by Discord.
	BannedUsers []string
	// FailedUsers lists user snowflakes Discord could not ban.
	FailedUsers []string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw holds the unmodified JSON response payload.
	Raw json.RawMessage
}

// String implements [fmt.Stringer] omitting Raw payload bytes.
func (r BulkBanResult) String() string {
	return fmt.Sprintf("BulkBanResult{Banned:%d, Failed:%d, LogID:%q}", len(r.BannedUsers), len(r.FailedUsers), r.LogID)
}

// GoString implements [fmt.GoStringer] omitting Raw payload bytes.
func (r BulkBanResult) GoString() string {
	return fmt.Sprintf("discord.BulkBanResult{Banned:%d, Failed:%d, LogID:%q, Raw:%s}", len(r.BannedUsers), len(r.FailedUsers), r.LogID, redactedPlaceholder)
}

// BulkBanMembers permanently bans up to 200 unique users from a Discord server.
// Duplicate IDs are removed before checking limits and sending. When Discord
// reports any entry in failed_users, the populated [BulkBanResult] is returned
// alongside [ErrBulkBanPartial]. Requires Confirm: true and never retries
// automatically.
func (c *BotClient) BulkBanMembers(ctx context.Context, req BulkBanMembersRequest) (BulkBanResult, error) {
	if !req.Confirm {
		return BulkBanResult{}, fmt.Errorf("%w: BulkBanMembers requires Confirm=true", ErrConfirmationRequired)
	}
	guildID, err := validateSnowflake("guild_id", req.GuildID)
	if err != nil {
		return BulkBanResult{}, err
	}
	ids, err := dedupeSnowflakes("user_id", req.UserIDs)
	if err != nil {
		return BulkBanResult{}, err
	}
	if len(ids) == 0 || len(ids) > MaxBulkBanUsers {
		return BulkBanResult{}, fmt.Errorf("discord: BulkBanMembers requires 1 to %d unique user IDs", MaxBulkBanUsers)
	}
	if req.DeleteMessageSeconds != nil && (*req.DeleteMessageSeconds < 0 || *req.DeleteMessageSeconds > MaxDeleteMessageSeconds) {
		return BulkBanResult{}, fmt.Errorf("discord: DeleteMessageSeconds must be between 0 and %d", MaxDeleteMessageSeconds)
	}
	res, _, err := c.BulkBanUsersFromGuild(ctx, BulkBanUsersFromGuildParams{
		GuildID:              guildID,
		UserIDs:              ids,
		DeleteMessageSeconds: req.DeleteMessageSeconds,
	})
	out := BulkBanResult{LogID: res.LogID, Raw: res.Data}
	if err != nil {
		return out, err
	}
	banned, failed, parseErr := parseBulkBanPayload(res.Data)
	if parseErr != nil {
		return out, fmt.Errorf("%w: %w", ErrUnrecognizedResponse, parseErr)
	}
	out.BannedUsers = banned
	out.FailedUsers = failed
	if len(failed) > 0 {
		return out, fmt.Errorf("%w: %d user(s) failed", ErrBulkBanPartial, len(failed))
	}
	return out, nil
}

// KickMemberRequest configures [BotClient.KickMember].
type KickMemberRequest struct {
	// GuildID is the server snowflake (required).
	GuildID string
	// UserID is the target user snowflake (required).
	UserID string
	// Confirm must be true to execute this kick.
	Confirm bool
}

// KickMember removes (kicks) a member from a Discord server. Requires
// Confirm: true and never retries automatically.
func (c *BotClient) KickMember(ctx context.Context, req KickMemberRequest) (ActionResult, error) {
	if !req.Confirm {
		return ActionResult{}, fmt.Errorf("%w: KickMember requires Confirm=true", ErrConfirmationRequired)
	}
	guildID, err := validateSnowflake("guild_id", req.GuildID)
	if err != nil {
		return ActionResult{}, err
	}
	userID, err := validateSnowflake("user_id", req.UserID)
	if err != nil {
		return ActionResult{}, err
	}
	res, _, err := c.DeleteGuildMember(ctx, DeleteGuildMemberParams{
		GuildID: guildID,
		UserID:  userID,
	})
	return ActionResult{LogID: res.LogID, Raw: res.Data}, err
}

// BulkDeleteMessagesRequest configures [BotClient.PurgeMessages].
type BulkDeleteMessagesRequest struct {
	// ChannelID is the channel snowflake (required).
	ChannelID string
	// MessageIDs lists 2 to 100 message snowflakes, all less than 14 days old.
	MessageIDs []string
	// Confirm must be true to execute this irreversible bulk deletion.
	Confirm bool
}

// PurgeMessages permanently deletes 2 to 100 unique messages younger than 14
// days from a Discord channel via DISCORDBOT_BULK_DELETE_MESSAGES. Duplicate
// IDs are removed before checking the minimum of 2 messages. Requires
// Confirm: true and never retries automatically.
func (c *BotClient) PurgeMessages(ctx context.Context, req BulkDeleteMessagesRequest) (ActionResult, error) {
	if !req.Confirm {
		return ActionResult{}, fmt.Errorf("%w: PurgeMessages requires Confirm=true", ErrConfirmationRequired)
	}
	channelID, err := validateSnowflake("channel_id", req.ChannelID)
	if err != nil {
		return ActionResult{}, err
	}
	ids, err := dedupeSnowflakes("message_id", req.MessageIDs)
	if err != nil {
		return ActionResult{}, err
	}
	if len(ids) < MinBulkDeleteMessages || len(ids) > MaxBulkDeleteMessages {
		return ActionResult{}, fmt.Errorf("discord: PurgeMessages requires %d to %d unique message IDs", MinBulkDeleteMessages, MaxBulkDeleteMessages)
	}
	cutoff := c.now().UTC().Add(-bulkDeleteMaxAge)
	for _, mid := range ids {
		ts, _ := snowflakeTimestamp(mid)
		if !ts.After(cutoff) {
			return ActionResult{}, fmt.Errorf("discord: message %s is older than 14 days and cannot be bulk-deleted", mid)
		}
	}
	res, _, err := c.BulkDeleteMessages(ctx, BulkDeleteMessagesParams{
		ChannelID: channelID,
		Messages:  ids,
	})
	return ActionResult{LogID: res.LogID, Raw: res.Data}, err
}

// dedupeSnowflakes validates every snowflake in raw and returns the unique IDs
// preserving their original order.
func dedupeSnowflakes(field string, raw []string) ([]string, error) {
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))
	for _, id := range raw {
		valid, err := validateSnowflake(field, id)
		if err != nil {
			return nil, err
		}
		if _, dup := seen[valid]; dup {
			continue
		}
		seen[valid] = struct{}{}
		out = append(out, valid)
	}
	return out, nil
}

// parseBulkBanPayload decodes Discord's bulk ban response containing
// banned_users and/or failed_users arrays.
func parseBulkBanPayload(raw json.RawMessage) ([]string, []string, error) {
	body := unwrapToolData(raw)
	if len(body) == 0 {
		return nil, nil, errors.New("empty payload")
	}
	var env map[string]json.RawMessage
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, nil, err
	}
	for _, key := range []string{"data", "response_data"} {
		if sub, ok := env[key]; ok {
			trimmed := strings.TrimSpace(string(sub))
			if len(trimmed) > 0 && trimmed[0] == '{' {
				body = sub
				_ = json.Unmarshal(body, &env)
				break
			}
		}
	}
	_, hasBanned := env["banned_users"]
	_, hasFailed := env["failed_users"]
	if !hasBanned && !hasFailed {
		return nil, nil, errors.New("missing banned_users/failed_users in bulk ban response")
	}
	var parsed struct {
		// BannedUsers is the list of banned user snowflakes.
		BannedUsers []string `json:"banned_users"`
		// FailedUsers is the list of user snowflakes that failed to ban.
		FailedUsers []string `json:"failed_users"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, nil, err
	}
	return parsed.BannedUsers, parsed.FailedUsers, nil
}

// DeleteChannelRequest configures [BotClient.RemoveChannel].
type DeleteChannelRequest struct {
	// ChannelID is the channel snowflake to permanently delete (required).
	ChannelID string
	// Confirm must be true to execute this irreversible deletion.
	Confirm bool
}

// RemoveChannel permanently deletes a Discord channel via
// DISCORDBOT_DELETE_CHANNEL. Requires Confirm: true and never retries
// automatically.
func (c *BotClient) RemoveChannel(ctx context.Context, req DeleteChannelRequest) (ActionResult, error) {
	if !req.Confirm {
		return ActionResult{}, fmt.Errorf("%w: RemoveChannel requires Confirm=true", ErrConfirmationRequired)
	}
	channelID, err := validateSnowflake("channel_id", req.ChannelID)
	if err != nil {
		return ActionResult{}, err
	}
	res, _, err := c.DeleteChannel(ctx, DeleteChannelParams{ChannelID: channelID})
	return ActionResult{LogID: res.LogID, Raw: res.Data}, err
}

// DeleteGuildRequest configures [BotClient.RemoveGuild].
type DeleteGuildRequest struct {
	// GuildID is the server snowflake to permanently delete (required).
	GuildID string
	// ConfirmGuildID must exactly match GuildID to prevent accidental server deletion.
	ConfirmGuildID string
	// Confirm must be true to execute this irreversible server deletion.
	Confirm bool
}

// RemoveGuild permanently deletes a Discord server via DISCORDBOT_DELETE_GUILD.
// Requires Confirm: true and ConfirmGuildID == GuildID, and never retries
// automatically.
func (c *BotClient) RemoveGuild(ctx context.Context, req DeleteGuildRequest) (ActionResult, error) {
	if !req.Confirm {
		return ActionResult{}, fmt.Errorf("%w: RemoveGuild requires Confirm=true", ErrConfirmationRequired)
	}
	guildID, err := validateSnowflake("guild_id", req.GuildID)
	if err != nil {
		return ActionResult{}, err
	}
	if strings.TrimSpace(req.ConfirmGuildID) != guildID {
		return ActionResult{}, fmt.Errorf("%w: RemoveGuild requires ConfirmGuildID to match GuildID", ErrConfirmationRequired)
	}
	res, _, err := c.DeleteGuild(ctx, DeleteGuildParams{GuildID: guildID})
	return ActionResult{LogID: res.LogID, Raw: res.Data}, err
}
