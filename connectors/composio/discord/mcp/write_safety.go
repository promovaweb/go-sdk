package discordmcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"

	discord "github.com/promovaweb/go-sdk/connectors/composio/discord"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// Discord channel type constants relevant to message sending and crossposting.
const (
	// channelTypeGuildCategory is a category container (cannot receive messages or threads).
	channelTypeGuildCategory = 4
	// channelTypeGuildAnnouncement is an announcement channel whose messages can be crossposted.
	channelTypeGuildAnnouncement = 5
	// channelTypeGuildDirectory is a student hub directory (cannot receive messages or threads).
	channelTypeGuildDirectory = 14
	// channelTypeGuildForum is a forum channel (only accepts threads, not direct messages).
	channelTypeGuildForum = 15
	// channelTypeGuildMedia is a media channel (only accepts threads, not direct messages).
	channelTypeGuildMedia = 16
)

var (
	// roleMentionRE matches Discord role mentions of the form <@&snowflake>.
	roleMentionRE = regexp.MustCompile(`<@&(\d{1,25})>`)
	// userMentionRE matches Discord user mentions of the form <@snowflake> or <@!snowflake>.
	userMentionRE = regexp.MustCompile(`<@!?(\d{1,25})>`)
)

// parsedMentions holds all Discord mentions detected in a message body.
type parsedMentions struct {
	// HasEveryone reports whether @everyone appears in the content.
	HasEveryone bool
	// HasHere reports whether @here appears in the content.
	HasHere bool
	// RoleIDs holds unique role snowflake IDs from <@&id> mentions.
	RoleIDs []string
	// UserIDs holds unique user snowflake IDs from <@id> or <@!id> mentions.
	UserIDs []string
}

// hasMassMention reports whether content mentions @everyone, @here, or any role.
func (p parsedMentions) hasMassMention() bool {
	return p.HasEveryone || p.HasHere || len(p.RoleIDs) > 0
}

// hasAny reports whether any mention was detected.
func (p parsedMentions) hasAny() bool {
	return p.hasMassMention() || len(p.UserIDs) > 0
}

// parseMentions extracts @everyone, @here, role mentions (<@&id>), and user
// mentions (<@id> / <@!id>) from content.
func parseMentions(content string) parsedMentions {
	var out parsedMentions
	out.HasEveryone = strings.Contains(content, "@everyone")
	out.HasHere = strings.Contains(content, "@here")

	roleSet := make(map[string]struct{})
	for _, m := range roleMentionRE.FindAllStringSubmatch(content, -1) {
		roleSet[m[1]] = struct{}{}
	}
	for id := range roleSet {
		out.RoleIDs = append(out.RoleIDs, id)
	}
	sort.Strings(out.RoleIDs)

	userSet := make(map[string]struct{})
	for _, m := range userMentionRE.FindAllStringSubmatch(content, -1) {
		userSet[m[1]] = struct{}{}
	}
	for id := range userSet {
		out.UserIDs = append(out.UserIDs, id)
	}
	sort.Strings(out.UserIDs)
	return out
}

// checkMentionsAllowed enforces the server-level WithMassMentions policy.
func checkMentionsAllowed(m parsedMentions, allowMassMentions bool) error {
	if m.hasMassMention() && !allowMassMentions {
		return sdkmcp.NewToolError(
			sdkmcp.CodePermissionDenied,
			"Mass mentions (@everyone, @here, or role mentions <@&id>) are disabled by default.",
			"Remove @everyone, @here, and role mentions, or enable discordmcp.WithMassMentions() on the server.",
		)
	}
	return nil
}

// buildAllowedMentionsJSON builds a Discord allowed_mentions payload matching
// exactly the confirmed mentions and (for replies) replied_user=false.
func buildAllowedMentionsJSON(m parsedMentions, allowMassMentions, isReply bool) json.RawMessage {
	parse := []string{}
	if allowMassMentions && (m.HasEveryone || m.HasHere) {
		parse = append(parse, "everyone")
	}
	payload := map[string]any{
		"parse": parse,
	}
	if allowMassMentions && len(m.RoleIDs) > 0 {
		payload["roles"] = m.RoleIDs
	}
	if len(m.UserIDs) > 0 {
		payload["users"] = m.UserIDs
	}
	if isReply {
		payload["replied_user"] = false
	}
	raw, _ := json.Marshal(payload)
	return raw
}

// resolveMentionHighlights resolves role and user display names best-effort
// and formats a clear list of who will be notified by the mentions in m.
func resolveMentionHighlights(ctx context.Context, bc boundClient, guildID string, m parsedMentions) string {
	if !m.hasAny() {
		return "(none)"
	}
	parts := make([]string, 0, 2+len(m.RoleIDs)+len(m.UserIDs))
	if m.HasEveryone {
		parts = append(parts, "@everyone (all server members)")
	}
	if m.HasHere {
		parts = append(parts, "@here (all online members in channel)")
	}
	if len(m.RoleIDs) > 0 {
		roleNames := fetchRoleNameMapBestEffort(ctx, bc, guildID)
		for _, rid := range m.RoleIDs {
			if name, ok := roleNames[rid]; ok && strings.TrimSpace(name) != "" {
				parts = append(parts, fmt.Sprintf("role %s (id=%s)", sdkmcp.QuotePreviewLabel(sdkmcp.MaskSensitiveText(name)), rid))
			} else {
				parts = append(parts, fmt.Sprintf("role unknown (id=%s)", rid))
			}
		}
	}
	for _, uid := range m.UserIDs {
		name := fetchUserNameBestEffort(ctx, bc, uid)
		parts = append(parts, fmt.Sprintf("user %s (id=%s)", sdkmcp.QuotePreviewLabel(sdkmcp.MaskSensitiveText(name)), uid))
	}
	return strings.Join(parts, ", ")
}

// fetchRoleNameMapBestEffort loads role ID -> name for guildID, returning an
// empty map if guildID is empty or the lookup fails.
func fetchRoleNameMapBestEffort(ctx context.Context, bc boundClient, guildID string) map[string]string {
	out := make(map[string]string)
	if strings.TrimSpace(guildID) == "" {
		return out
	}
	res, _, err := bc.bot.ListGuildRoles(ctx, discord.ListGuildRolesParams{GuildID: guildID})
	if err != nil {
		return out
	}
	roles, err := decodeSlice[rawRole](res, "roles", "items")
	if err != nil {
		return out
	}
	for _, rl := range roles {
		if strings.TrimSpace(rl.ID) != "" {
			out[rl.ID] = rl.Name
		}
	}
	return out
}

// fetchUserNameBestEffort resolves a Discord user's display name for mention
// highlights, returning "unknown" when the lookup fails.
func fetchUserNameBestEffort(ctx context.Context, bc boundClient, userID string) string {
	res, _, err := bc.bot.GetUser(ctx, discord.GetUserParams{UserID: userID})
	if err != nil {
		return "unknown"
	}
	raw, err := decodePayload(res)
	if err != nil {
		return "unknown"
	}
	var u rawAuthor
	if json.Unmarshal(raw, &u) != nil {
		return "unknown"
	}
	if strings.TrimSpace(u.GlobalName) != "" {
		return u.GlobalName
	}
	if strings.TrimSpace(u.Username) != "" {
		return u.Username
	}
	return "unknown"
}

// fetchGuildNameBestEffort returns the verified server name for guildID, or
// "unknown" when guildID is empty or the lookup fails.
func fetchGuildNameBestEffort(ctx context.Context, bc boundClient, guildID string) string {
	gid := strings.TrimSpace(guildID)
	if gid == "" {
		return "unknown"
	}
	res, _, err := bc.bot.GetGuild(ctx, discord.GetGuildParams{GuildID: gid})
	if err != nil {
		return "unknown"
	}
	raw, err := decodePayload(res)
	if err != nil {
		return "unknown"
	}
	var g rawGuild
	if json.Unmarshal(raw, &g) != nil || g.resolvedID() != gid || strings.TrimSpace(g.Name) == "" {
		return "unknown"
	}
	return sdkmcp.MaskSensitiveText(g.Name)
}

// formatServerDisplay formats the server name and ID line for confirmation previews.
func formatServerDisplay(guildName, guildID string) string {
	gid := sanitizeIdentifier(guildID)
	if guildName == "unknown" || strings.TrimSpace(guildName) == "" {
		if gid == "" {
			return "unknown"
		}
		return fmt.Sprintf("unknown (id=%s)", gid)
	}
	if gid == "" {
		return sdkmcp.QuotePreviewLabel(guildName)
	}
	return fmt.Sprintf("%s (id=%s)", sdkmcp.QuotePreviewLabel(guildName), gid)
}

// validateMessageableChannel refuses Discord channel types that do not accept
// direct messages (categories, directories, forum channels, and media channels).
func validateMessageableChannel(ch rawChannel) error {
	switch ch.Type {
	case channelTypeGuildCategory:
		return sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, fmt.Sprintf("Channel %q (type %d) is a category and cannot receive messages.", ch.ID, ch.Type), "Choose a text, announcement, or thread channel.")
	case channelTypeGuildDirectory:
		return sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, fmt.Sprintf("Channel %q (type %d) is a directory and cannot receive messages.", ch.ID, ch.Type), "Choose a text, announcement, or thread channel.")
	case channelTypeGuildForum:
		return sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, fmt.Sprintf("Channel %q (type %d) is a forum channel; send messages inside a thread or use discord_create_thread.", ch.ID, ch.Type), "Create or select a thread inside the forum channel.")
	case channelTypeGuildMedia:
		return sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, fmt.Sprintf("Channel %q (type %d) is a media channel; send messages inside a thread or use discord_create_thread.", ch.ID, ch.Type), "Create or select a thread inside the media channel.")
	default:
		return nil
	}
}

// validateThreadHostChannel refuses Discord channel types that cannot host new
// threads (categories and directories).
func validateThreadHostChannel(ch rawChannel) error {
	switch ch.Type {
	case channelTypeGuildCategory, channelTypeGuildDirectory:
		return sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, fmt.Sprintf("Channel %q (type %d) cannot host threads.", ch.ID, ch.Type), "Choose a text, announcement, forum, or media channel.")
	default:
		return nil
	}
}

// describeMessageContent returns a human-readable body for a fetched Discord
// message and reports whether any content (text, attachments, embeds, or
// stickers) could be read. Empty content is never shown as blank because a bot
// without Message Content Intent receives empty strings for other users' text.
func describeMessageContent(m rawMessage) (string, bool) {
	if strings.TrimSpace(m.Content) != "" {
		return sdkmcp.MaskSensitiveText(m.Content), true
	}
	parts := []string{"[Message text could not be read — empty content, bot may lack Message Content Intent]"}
	readable := false
	if len(m.Attachments) > 0 {
		readable = true
		names := make([]string, 0, len(m.Attachments))
		for _, a := range m.Attachments {
			names = append(names, fmt.Sprintf("%s (%d bytes)", sdkmcp.QuotePreviewLabel(sdkmcp.MaskSensitiveText(a.Filename)), a.Size))
		}
		parts = append(parts, fmt.Sprintf("Attachments (%d): %s", len(m.Attachments), strings.Join(names, ", ")))
	}
	if len(m.Embeds) > 0 {
		readable = true
		parts = append(parts, fmt.Sprintf("Embeds: %d", len(m.Embeds)))
	}
	if len(m.StickerItems) > 0 {
		readable = true
		parts = append(parts, fmt.Sprintf("Stickers: %d", len(m.StickerItems)))
	}
	return strings.Join(parts, "\n"), readable
}

// rawBotApplication decodes the bot user ID from DISCORDBOT_GET_MY_APPLICATION.
type rawBotApplication struct {
	// ID is the application snowflake ID (also the bot user ID for modern Discord bots).
	ID string `json:"id"`
	// Bot optionally contains the nested bot user object.
	Bot *rawAuthor `json:"bot"`
}

// fetchBotUserID resolves the authenticated bot's own Discord user ID via
// GetMyApplication. Returns empty string when unavailable.
func fetchBotUserID(ctx context.Context, bc boundClient) string {
	res, _, err := bc.bot.GetMyApplication(ctx, discord.GetMyApplicationParams{})
	if err != nil {
		return ""
	}
	raw, err := decodePayload(res)
	if err != nil {
		return ""
	}
	var app rawBotApplication
	if json.Unmarshal(raw, &app) != nil {
		return ""
	}
	if app.Bot != nil && strings.TrimSpace(app.Bot.ID) != "" {
		return strings.TrimSpace(app.Bot.ID)
	}
	return strings.TrimSpace(app.ID)
}

// verifyActionConfirmed checks that a Discord mutation (delete_message or
// add_reaction) returned an explicit confirmation from Composio/Discord.
// Without confirmation, returns uncertain_outcome so the caller inspects before
// retrying.
func verifyActionConfirmed(res discord.ToolResult, checkTool, action string) error {
	trimmed := bytes.TrimSpace(res.Data)
	hasData := len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("{}")) && !bytes.Equal(trimmed, []byte("null")) && !bytes.Equal(trimmed, []byte(`""`))
	if strings.TrimSpace(res.LogID) == "" && !hasData {
		return mapWriteError(fmt.Errorf("discordmcp: %s returned no confirmation payload", action), checkTool)
	}
	return nil
}
