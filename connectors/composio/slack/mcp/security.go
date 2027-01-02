package slackmcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	slack "github.com/promovaweb/go-sdk/connectors/composio/slack"
)

// Limits enforced across read and write tools.
const (
	// defaultListLimit is the default page size for Slack list and search tools.
	defaultListLimit = 20
	// maxListLimit is the maximum page size accepted by list, history, and search tools.
	maxListLimit = 50
	// maxInviteUsers is the maximum number of users accepted in a single invite_users call.
	maxInviteUsers = 30
	// maxErrorTextLen caps sanitized upstream error messages.
	maxErrorTextLen = 280
)

// broadcastMentionRe detects Slack broadcast and user-group mentions in both
// raw (@channel, @here, @everyone) and Slack mrkdwn (<!channel>, <!here>,
// <!everyone>, <!subteam^...>) forms.
var broadcastMentionRe = regexp.MustCompile(`(?i)(<!(?:channel|here|everyone|subteam\^[^>|]+)(?:\|[^>]*)?>|(?:^|[^a-zA-Z0-9._-])@(?:channel|here|everyone)\b)`)

// boolPtr returns a pointer to v.
func boolPtr(v bool) *bool {
	return &v
}

// int64Ptr returns a pointer to v.
func int64Ptr(v int64) *int64 {
	return &v
}

// detectBroadcastMentions returns the sorted, deduplicated list of broadcast
// or user-group mentions found in text.
func detectBroadcastMentions(text string) []string {
	matches := broadcastMentionRe.FindAllString(text, -1)
	if len(matches) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(matches))
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		cleaned := strings.TrimSpace(m)
		if idx := strings.IndexAny(cleaned, "<@"); idx > 0 {
			cleaned = cleaned[idx:]
		}
		lower := strings.ToLower(cleaned)
		if _, ok := seen[lower]; ok {
			continue
		}
		seen[lower] = struct{}{}
		out = append(out, cleaned)
	}
	sort.Strings(out)
	return out
}

// resolveAccount extracts the optional "account" argument and resolves the
// caller's registered Slack account from reg.
func resolveAccount(reg *AccountRegistry, call sdkmcp.ToolCall) (resolvedAccount, error) {
	alias, err := call.String("account")
	if err != nil {
		return resolvedAccount{}, err
	}
	return reg.Resolve(call.Identity.Subject, alias)
}

// verifyConnectedAccountOwnership confirms server-side that bc.connectedAccountID
// belongs to bc.userID and targets the Slack toolkit. Responses without an
// explicit matching user_id are always rejected.
func verifyConnectedAccountOwnership(ctx context.Context, bc boundClient) error {
	page, _, err := bc.composio.ConnectedAccounts.List(ctx, &composio.ConnectedAccountListOptions{
		UserIDs:             []string{bc.userID},
		ConnectedAccountIDs: []string{bc.connectedAccountID},
		Limit:               1,
	})
	if err != nil {
		return mapReadError(err)
	}
	for _, item := range page.Items {
		if item.ID != bc.connectedAccountID || item.UserID != bc.userID {
			continue
		}
		if item.Toolkit != nil && strings.TrimSpace(item.Toolkit.Slug) != "" && !strings.EqualFold(strings.TrimSpace(item.Toolkit.Slug), slackToolkitSlug) {
			return sdkmcp.NewToolError(
				"forbidden",
				fmt.Sprintf("Connected account %q is not a Slack connection.", bc.connectedAccountID),
				"Register a Composio connected account for the slack toolkit.",
			)
		}
		return nil
	}
	return sdkmcp.NewToolError(
		"not_found",
		fmt.Sprintf("Connected account %q was not found or ownership could not be verified for this user.", bc.connectedAccountID),
		"Check the registered UserID and ConnectedAccountID for this account.",
	)
}

// resolveAccountAndVerify resolves the caller's Slack account and verifies
// server-side ownership of the Composio connected account before any Slack call.
func resolveAccountAndVerify(ctx context.Context, reg *AccountRegistry, call sdkmcp.ToolCall) (resolvedAccount, error) {
	acc, err := resolveAccount(reg, call)
	if err != nil {
		return resolvedAccount{}, err
	}
	if err := verifyConnectedAccountOwnership(ctx, acc.Client); err != nil {
		return resolvedAccount{}, err
	}
	return acc, nil
}

// resolveBoundedLimit reads an optional integer "limit" parameter bounded
// between 1 and maxListLimit, falling back to defaultListLimit when omitted.
func resolveBoundedLimit(call sdkmcp.ToolCall) (int, error) {
	ptr, err := call.IntPtr("limit")
	if err != nil {
		return 0, err
	}
	if ptr == nil {
		return defaultListLimit, nil
	}
	val := *ptr
	if val < 1 || val > maxListLimit {
		return 0, sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter \"limit\" must be between 1 and %d (got %d).", maxListLimit, val),
			fmt.Sprintf("Pass a limit between 1 and %d.", maxListLimit),
		)
	}
	return val, nil
}

// formatAccountDisplay formats the account alias and optional non-empty label
// safely for confirmation previews, omitting parentheses when Label is empty.
func formatAccountDisplay(acc resolvedAccount) string {
	alias := sdkmcp.QuotePreviewLabel(acc.Alias)
	if strings.TrimSpace(acc.Label) == "" {
		return alias
	}
	return fmt.Sprintf("%s (%s)", alias, sdkmcp.QuotePreviewLabel(acc.Label))
}

// untrustedField wraps value with sdkmcp.Untrusted when non-empty.
func untrustedField(source, value string) *sdkmcp.UntrustedText {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	u := sdkmcp.Untrusted(source, value)
	return &u
}

// sanitizeErrText masks sensitive tokens and bounds error length.
func sanitizeErrText(s string) string {
	if s == "" {
		return ""
	}
	masked := sdkmcp.MaskSensitiveText(s)
	if len(masked) > maxErrorTextLen {
		return masked[:maxErrorTextLen] + "..."
	}
	return masked
}

// mapReadError translates Slack and Composio SDK errors from read operations
// into safe ToolErrors without leaking secrets.
func mapReadError(err error) error {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	var provErr *slack.ProviderError
	if errors.As(err, &provErr) {
		switch provErr.Code {
		case "channel_not_found", "message_not_found", "thread_not_found", "user_not_found":
			return sdkmcp.NewToolError(
				"not_found",
				"The requested Slack resource was not found.",
				"Verify the channel, user, or message timestamp using slack_list_channels or slack_list_users.",
			)
		case "not_in_channel", "missing_scope", "not_allowed_token_type", "cant_invite_self":
			return sdkmcp.NewToolError(
				"forbidden",
				fmt.Sprintf("Slack denied access to this resource (%s).", sanitizeErrText(provErr.Code)),
				"Check the Slack workspace permissions and channel membership for the connected user.",
			)
		case "ratelimited":
			return &sdkmcp.ToolError{
				Code:      "rate_limited",
				Message:   "Slack API rate limit reached.",
				Hint:      "Wait briefly and try again.",
				Retryable: true,
			}
		}
		if provErr.Status == http.StatusTooManyRequests {
			return &sdkmcp.ToolError{
				Code:      "rate_limited",
				Message:   "Slack API rate limit reached.",
				Hint:      "Wait briefly and try again.",
				Retryable: true,
			}
		}
		if provErr.Status >= 500 {
			return &sdkmcp.ToolError{
				Code:      "upstream_unavailable",
				Message:   fmt.Sprintf("Slack API returned HTTP %d.", provErr.Status),
				Hint:      "Retry after a short delay.",
				Retryable: true,
			}
		}
		return sdkmcp.UpstreamRejectionError(provErr.Status, provErr.Code, sanitizeErrText(provErr.Message))
	}
	var execErr *composio.ToolExecutionError
	if errors.As(err, &execErr) {
		return sdkmcp.NewToolError(
			"upstream_rejected",
			fmt.Sprintf("Slack tool execution failed: %s", sanitizeErrText(execErr.Message)),
			"Verify the request parameters and Slack connection status.",
		)
	}
	var apiErr *composio.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.StatusCode {
		case http.StatusUnauthorized:
			return sdkmcp.NewToolError(
				"unauthorized",
				"Composio rejected the API key for this account.",
				"Check the registered COMPOSIO_API_KEY and retry.",
			)
		case http.StatusForbidden:
			return sdkmcp.NewToolError(
				"forbidden",
				"This Composio API key does not have permission for the requested resource.",
				"Verify the project permissions for this account.",
			)
		case http.StatusNotFound:
			return sdkmcp.NewToolError(
				"not_found",
				"The requested resource was not found.",
				"Verify the account and resource identifiers.",
			)
		case http.StatusTooManyRequests:
			return &sdkmcp.ToolError{
				Code:      "rate_limited",
				Message:   "Composio rate limit reached.",
				Hint:      "Wait briefly and try again.",
				Retryable: true,
			}
		default:
			if apiErr.StatusCode >= 500 {
				return &sdkmcp.ToolError{
					Code:      "upstream_unavailable",
					Message:   fmt.Sprintf("Composio returned HTTP %d.", apiErr.StatusCode),
					Hint:      "Retry after a short delay.",
					Retryable: true,
				}
			}
			return sdkmcp.UpstreamRejectionError(apiErr.StatusCode, apiErr.Code, sanitizeErrText(apiErr.Message))
		}
	}
	return &sdkmcp.ToolError{
		Code:      "upstream_error",
		Message:   "Failed to reach Slack through Composio.",
		Hint:      "Check network connectivity and retry.",
		Retryable: true,
	}
}

// mapWriteError translates Slack and Composio SDK errors from write, send,
// delete, or invite operations into either uncertain_outcome or a sanitized
// 4xx rejection.
func mapWriteError(err error, checkTool string) error {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	if errors.Is(err, slack.ErrBroadcastMentionNotAllowed) {
		return sdkmcp.NewToolError(
			"invalid_argument",
			"Broadcast mentions (@channel, @here, @everyone, or user-group mentions) require allow_broadcast_mentions=true.",
			"Remove the broadcast mention or pass allow_broadcast_mentions=true explicitly.",
		)
	}
	hint := fmt.Sprintf("Check the current Slack state with %s before retrying.", checkTool)
	if errors.Is(err, slack.ErrMessageResultUncertain) ||
		errors.Is(err, composio.ErrWriteResponseUnreadable) {
		return &sdkmcp.ToolError{
			Code:      "uncertain_outcome",
			Message:   "The Slack operation completed without a confirmable timestamp; it may already have taken effect.",
			Hint:      hint,
			Retryable: false,
		}
	}
	var provErr *slack.ProviderError
	if errors.As(err, &provErr) {
		if provErr.Status >= 500 {
			return &sdkmcp.ToolError{
				Code:      "uncertain_outcome",
				Message:   fmt.Sprintf("Slack returned an indeterminate failure (status %d); the action may already have taken effect.", provErr.Status),
				Hint:      hint,
				Retryable: false,
			}
		}
		return sdkmcp.UpstreamRejectionError(provErr.Status, provErr.Code, sanitizeErrText(provErr.Message))
	}
	var execErr *composio.ToolExecutionError
	if errors.As(err, &execErr) {
		return sdkmcp.NewToolError(
			"upstream_rejected",
			fmt.Sprintf("Slack tool execution failed: %s", sanitizeErrText(execErr.Message)),
			hint,
		)
	}
	statusCode := 0
	var apiErr *composio.APIError
	if errors.As(err, &apiErr) {
		statusCode = apiErr.StatusCode
	}
	if uncertain := sdkmcp.UncertainOutcomeError(err, statusCode, hint); uncertain != nil {
		return uncertain
	}
	return sdkmcp.UpstreamRejectionError(apiErr.StatusCode, apiErr.Code, sanitizeErrText(apiErr.Message))
}

// decodeJSONObject unmarshals a JSON object (including JSON-encoded object
// strings) into a map[string]json.RawMessage.
func decodeJSONObject(raw json.RawMessage) map[string]json.RawMessage {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return nil
	}
	if strings.HasPrefix(trimmed, "\"") {
		var inner string
		if json.Unmarshal([]byte(trimmed), &inner) == nil {
			trimmed = strings.TrimSpace(inner)
		}
	}
	var m map[string]json.RawMessage
	if json.Unmarshal([]byte(trimmed), &m) != nil {
		return nil
	}
	return m
}

// firstJSONString returns the first non-empty string value among keys in obj.
func firstJSONString(obj map[string]json.RawMessage, keys ...string) string {
	for _, k := range keys {
		raw, ok := obj[k]
		if !ok {
			continue
		}
		var s string
		if json.Unmarshal(raw, &s) == nil && s != "" {
			return s
		}
	}
	return ""
}

// firstJSONBool returns the boolean value of the first matching key in obj.
func firstJSONBool(obj map[string]json.RawMessage, keys ...string) bool {
	for _, k := range keys {
		raw, ok := obj[k]
		if !ok {
			continue
		}
		var b bool
		if json.Unmarshal(raw, &b) == nil {
			return b
		}
	}
	return false
}

// firstJSONInt returns the integer value and presence flag of the first
// matching key in obj.
func firstJSONInt(obj map[string]json.RawMessage, keys ...string) (int, bool) {
	for _, k := range keys {
		raw, ok := obj[k]
		if !ok {
			continue
		}
		var n int
		if json.Unmarshal(raw, &n) == nil {
			return n, true
		}
	}
	return 0, false
}

// extractNextCursor extracts response_metadata.next_cursor or top-level
// next_cursor from a Slack response object.
func extractNextCursor(obj map[string]json.RawMessage) string {
	if obj == nil {
		return ""
	}
	if meta := decodeJSONObject(obj["response_metadata"]); meta != nil {
		if c := firstJSONString(meta, "next_cursor"); c != "" {
			return c
		}
	}
	return firstJSONString(obj, "next_cursor")
}

// firstJSONBoolWithPresence returns the boolean value and whether the key was
// explicitly present with a boolean value in obj.
func firstJSONBoolWithPresence(obj map[string]json.RawMessage, key string) (bool, bool) {
	raw, ok := obj[key]
	if !ok {
		return false, false
	}
	var b bool
	if json.Unmarshal(raw, &b) == nil {
		return b, true
	}
	return false, false
}

// hasJSONArrayInfo reports whether any of keys is present in obj and whether
// any present array contains at least one element.
func hasJSONArrayInfo(obj map[string]json.RawMessage, keys ...string) (present bool, nonEmpty bool) {
	for _, k := range keys {
		raw, ok := obj[k]
		if !ok {
			continue
		}
		var arr []json.RawMessage
		if json.Unmarshal(raw, &arr) == nil {
			present = true
			if len(arr) > 0 {
				nonEmpty = true
			}
		}
	}
	return present, nonEmpty
}

// channelSummary holds verified metadata for a Slack channel read by ID.
type channelSummary struct {
	// ID is the verified Slack channel ID.
	ID string
	// Name is the channel name (or DM identifier).
	Name string
	// Visibility describes whether the conversation is public, private, direct message, or group DM.
	Visibility string
	// IsPrivate reports whether the channel is private.
	IsPrivate bool
	// IsArchived reports whether the channel is archived.
	IsArchived bool
	// IsShared reports whether Slack marked the channel with is_shared=true.
	IsShared bool
	// IsExtShared reports whether Slack marked the channel with is_ext_shared=true (Slack Connect).
	IsExtShared bool
	// IsOrgShared reports whether Slack marked the channel with is_org_shared=true.
	IsOrgShared bool
	// HasExternalTeams reports whether Slack returned non-empty shared/connected team IDs.
	HasExternalTeams bool
	// HasSharedInfo reports whether Slack returned any external-sharing metadata fields.
	HasSharedInfo bool
	// DMUserID holds the peer user ID on direct message (is_im) conversations.
	DMUserID string
	// ParticipantNames holds resolved human names for direct message or group DM participants.
	ParticipantNames []string
	// NumMembers is the number of members in the conversation when reported by Slack.
	NumMembers int
	// HasNumMembers reports whether Slack returned num_members.
	HasNumMembers bool
	// Topic is the channel topic text.
	Topic string
	// Purpose is the channel purpose text.
	Purpose string
}

// parseChannelSummary extracts a channelSummary from a Slack channel JSON object.
func parseChannelSummary(obj map[string]json.RawMessage) channelSummary {
	if obj == nil {
		return channelSummary{}
	}
	isPrivate := firstJSONBool(obj, "is_private")
	isIM := firstJSONBool(obj, "is_im")
	isMPIM := firstJSONBool(obj, "is_mpim")
	visibility := "public"
	switch {
	case isIM:
		visibility = "direct_message"
	case isMPIM:
		visibility = "group_dm"
	case isPrivate:
		visibility = "private"
	}
	isShared, hasShared := firstJSONBoolWithPresence(obj, "is_shared")
	isExtShared, hasExtShared := firstJSONBoolWithPresence(obj, "is_ext_shared")
	isOrgShared, hasOrgShared := firstJSONBoolWithPresence(obj, "is_org_shared")
	hasTeamKeys, hasExternalTeams := hasJSONArrayInfo(obj, "shared_team_ids", "connected_team_ids", "pending_connected_team_ids")
	numMembers, hasMembers := firstJSONInt(obj, "num_members")
	var topic, purpose string
	if tObj := decodeJSONObject(obj["topic"]); tObj != nil {
		topic = firstJSONString(tObj, "value")
	}
	if pObj := decodeJSONObject(obj["purpose"]); pObj != nil {
		purpose = firstJSONString(pObj, "value")
	}
	return channelSummary{
		ID:               firstJSONString(obj, "id"),
		Name:             firstJSONString(obj, "name"),
		Visibility:       visibility,
		IsPrivate:        isPrivate || isIM || isMPIM,
		IsArchived:       firstJSONBool(obj, "is_archived"),
		IsShared:         isShared,
		IsExtShared:      isExtShared,
		IsOrgShared:      isOrgShared,
		HasExternalTeams: hasExternalTeams,
		HasSharedInfo:    hasShared || hasExtShared || hasOrgShared || hasTeamKeys,
		DMUserID:         firstJSONString(obj, "user"),
		NumMembers:       numMembers,
		HasNumMembers:    hasMembers,
		Topic:            topic,
		Purpose:          purpose,
	}
}

// formatChannelAudience describes the channel name (or resolved DM/group DM
// participant names), visibility, and audience size for confirmation previews,
// emitting an explicit warning if member count is unavailable.
func formatChannelAudience(ch channelSummary) string {
	var label string
	switch {
	case ch.Visibility == "direct_message" && len(ch.ParticipantNames) > 0:
		label = fmt.Sprintf("DM with %s (%s, direct_message)", strings.Join(ch.ParticipantNames, ", "), ch.ID)
	case ch.Visibility == "group_dm" && len(ch.ParticipantNames) > 0:
		label = fmt.Sprintf("Group DM with %s (%s, group_dm)", strings.Join(ch.ParticipantNames, ", "), ch.ID)
	default:
		name := ch.Name
		if name == "" {
			name = ch.ID
		} else {
			name = "#" + name
		}
		label = fmt.Sprintf("%s (%s, %s)", sdkmcp.QuotePreviewLabel(name), ch.ID, ch.Visibility)
	}
	if ch.HasNumMembers {
		return fmt.Sprintf("%s — visible to %d members", label, ch.NumMembers)
	}
	return fmt.Sprintf("%s — WARNING: member count unavailable from Slack", label)
}

// formatExternalSharingLine returns a clear preview line stating whether a
// channel is shared with an external organization (Slack Connect), workspace-only,
// or unknown because Slack did not return sharing metadata.
func formatExternalSharingLine(ch channelSummary) string {
	if ch.IsExtShared || ch.IsShared || ch.IsOrgShared || ch.HasExternalTeams {
		return "WARNING: Shared with external organization (Slack Connect) — people outside your company can read this!"
	}
	if !ch.HasSharedInfo {
		return "WARNING: External sharing status unknown — Slack did not report whether people outside your company have access to this channel."
	}
	return "External sharing: internal workspace only (not shared externally)"
}

// resolveDMParticipants populates ParticipantNames for direct_message and
// group_dm channels so confirmation previews show people by name, not just ID.
func resolveDMParticipants(ctx context.Context, cli *slack.Client, ch *channelSummary) {
	switch ch.Visibility {
	case "direct_message":
		if ch.DMUserID == "" {
			return
		}
		ch.ParticipantNames = []string{resolveAuthorDisplay(ctx, cli, ch.DMUserID)}
	case "group_dm":
		res, _, err := cli.ListConversationMembers(ctx, slack.ListConversationMembersParams{
			Channel: ch.ID,
			Limit:   int64Ptr(20),
		})
		if err != nil {
			ch.ParticipantNames = []string{"(participants unavailable from Slack)"}
			return
		}
		root := decodeJSONObject(res.Data)
		var memberIDs []string
		if root != nil {
			if raw, ok := root["members"]; ok {
				_ = json.Unmarshal(raw, &memberIDs)
			}
		}
		if len(memberIDs) == 0 {
			ch.ParticipantNames = []string{"(participants unavailable from Slack)"}
			return
		}
		names := make([]string, 0, len(memberIDs))
		for _, uid := range memberIDs {
			names = append(names, resolveAuthorDisplay(ctx, cli, uid))
		}
		ch.ParticipantNames = names
	}
}

// fetchChannelForPreview retrieves a Slack channel by ID with member count
// enabled, strictly verifies that the returned channel ID matches channelID,
// and resolves participant names for direct and group DM conversations.
func fetchChannelForPreview(ctx context.Context, cli *slack.Client, channelID string) (channelSummary, error) {
	res, _, err := cli.GetConversationInfo(ctx, slack.GetConversationInfoParams{
		Channel:           channelID,
		IncludeNumMembers: boolPtr(true),
	})
	if err != nil {
		return channelSummary{}, mapReadError(err)
	}
	root := decodeJSONObject(res.Data)
	if root == nil {
		return channelSummary{}, sdkmcp.NewToolError("not_found", fmt.Sprintf("Channel %q returned an unrecognized payload.", channelID), "Verify channel using slack_list_channels.")
	}
	chObj := root
	if nested := decodeJSONObject(root["channel"]); nested != nil {
		chObj = nested
	}
	summary := parseChannelSummary(chObj)
	if summary.ID == "" || !strings.EqualFold(summary.ID, strings.TrimSpace(channelID)) {
		return channelSummary{}, sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("Slack returned channel ID %q instead of requested %q.", summary.ID, channelID),
			"Verify channel using slack_list_channels.",
		)
	}
	resolveDMParticipants(ctx, cli, &summary)
	return summary, nil
}

// messageSummary holds verified metadata for a single Slack message read by ts.
type messageSummary struct {
	// TS is the verified Slack message timestamp.
	TS string
	// User is the author's Slack user ID.
	User string
	// Text is the message text.
	Text string
	// ThreadTS is the parent thread timestamp when the message belongs to a thread.
	ThreadTS string
	// ReplyCount is the number of replies on this message.
	ReplyCount int
}

// fetchMessageForPreview retrieves a single message by (channelID, ts). When
// threadTS is non-empty, it queries FetchThreadReplies so replies inside a
// thread can be found; otherwise it queries FetchConversationHistory.
func fetchMessageForPreview(ctx context.Context, cli *slack.Client, channelID, ts, threadTS string) (messageSummary, error) {
	var (
		res slack.ToolResult
		err error
	)
	trimmedThread := strings.TrimSpace(threadTS)
	if trimmedThread != "" {
		res, _, err = cli.FetchThreadReplies(ctx, slack.FetchThreadRepliesParams{
			Channel:   channelID,
			Ts:        trimmedThread,
			Oldest:    ts,
			Latest:    ts,
			Inclusive: boolPtr(true),
			Limit:     int64Ptr(20),
		})
	} else {
		res, _, err = cli.FetchConversationHistory(ctx, slack.FetchConversationHistoryParams{
			Channel:   channelID,
			Oldest:    ts,
			Latest:    ts,
			Inclusive: boolPtr(true),
			Limit:     int64Ptr(5),
		})
	}
	if err != nil {
		return messageSummary{}, mapReadError(err)
	}
	root := decodeJSONObject(res.Data)
	if root == nil {
		return messageSummary{}, sdkmcp.NewToolError("not_found", fmt.Sprintf("Message %q in channel %q returned an unrecognized payload.", ts, channelID), "Verify channel and ts using slack_get_conversation_history or slack_get_thread_replies.")
	}
	var rawMsgs []json.RawMessage
	if raw, ok := root["messages"]; ok {
		_ = json.Unmarshal(raw, &rawMsgs)
	}
	wantTS := strings.TrimSpace(ts)
	for _, rawMsg := range rawMsgs {
		mObj := decodeJSONObject(rawMsg)
		if mObj == nil {
			continue
		}
		if firstJSONString(mObj, "ts") != wantTS {
			continue
		}
		replies, _ := firstJSONInt(mObj, "reply_count")
		return messageSummary{
			TS:         wantTS,
			User:       firstJSONString(mObj, "user", "bot_id"),
			Text:       firstJSONString(mObj, "text"),
			ThreadTS:   firstJSONString(mObj, "thread_ts"),
			ReplyCount: replies,
		}, nil
	}
	return messageSummary{}, sdkmcp.NewToolError(
		"not_found",
		fmt.Sprintf("Message %q was not found in channel %q.", ts, channelID),
		"Verify channel, ts, and thread_ts using slack_get_conversation_history or slack_get_thread_replies.",
	)
}

// resolveAuthorDisplay resolves a Slack user ID to a human-readable display
// name for confirmation previews, falling back to the quoted ID if unavailable.
func resolveAuthorDisplay(ctx context.Context, cli *slack.Client, userID string) string {
	trimmed := strings.TrimSpace(userID)
	if trimmed == "" {
		return "unknown"
	}
	u, err := fetchUserForPreview(ctx, cli, trimmed)
	if err != nil {
		return fmt.Sprintf("%s (name unavailable)", sdkmcp.QuotePreviewLabel(trimmed))
	}
	return formatUserDisplay(u)
}

// formatAuthorOwnershipWarning returns a prominent warning line when the target
// message belongs to a user other than the connected Slack user, or when the
// connected user identity cannot be verified.
func formatAuthorOwnershipWarning(ctx context.Context, cli *slack.Client, msgUserID, authorDisplay string) string {
	res, _, err := cli.WhoAmI(ctx, slack.WhoAmIParams{})
	if err != nil {
		return "WARNING: Could not verify whether this message was authored by the connected user."
	}
	root := decodeJSONObject(res.Data)
	myID := firstJSONString(root, "user_id", "id")
	if myID == "" {
		return "WARNING: Could not verify whether this message was authored by the connected user."
	}
	if strings.TrimSpace(msgUserID) != "" && !strings.EqualFold(myID, strings.TrimSpace(msgUserID)) {
		return fmt.Sprintf("WARNING: This message was authored by another person (%s), NOT the connected user (%s)!", authorDisplay, myID)
	}
	return ""
}

// userSummary holds verified metadata for a Slack user read by ID.
type userSummary struct {
	// ID is the verified Slack user ID.
	ID string
	// Name is the Slack username/handle.
	Name string
	// RealName is the user's full display name.
	RealName string
	// DisplayName is the user's profile display name.
	DisplayName string
	// IsBot reports whether the user is a bot.
	IsBot bool
	// Deleted reports whether the user is deactivated.
	Deleted bool
	// IsGuest reports whether the user is an external/guest account (restricted, ultra_restricted, or stranger).
	IsGuest bool
}

// parseUserSummary extracts a userSummary from a Slack user JSON object.
func parseUserSummary(obj map[string]json.RawMessage) userSummary {
	if obj == nil {
		return userSummary{}
	}
	realName := firstJSONString(obj, "real_name")
	var displayName string
	if prof := decodeJSONObject(obj["profile"]); prof != nil {
		if realName == "" {
			realName = firstJSONString(prof, "real_name")
		}
		displayName = firstJSONString(prof, "display_name")
	}
	return userSummary{
		ID:          firstJSONString(obj, "id"),
		Name:        firstJSONString(obj, "name"),
		RealName:    realName,
		DisplayName: displayName,
		IsBot:       firstJSONBool(obj, "is_bot"),
		Deleted:     firstJSONBool(obj, "deleted"),
		IsGuest:     firstJSONBool(obj, "is_restricted") || firstJSONBool(obj, "is_ultra_restricted") || firstJSONBool(obj, "is_stranger"),
	}
}

// formatUserDisplay formats a resolved user with quoted display name and ID.
func formatUserDisplay(u userSummary) string {
	label := u.RealName
	if label == "" {
		label = u.DisplayName
	}
	if label == "" {
		label = u.Name
	}
	if label == "" {
		return u.ID
	}
	return fmt.Sprintf("%s (%s)", sdkmcp.QuotePreviewLabel(label), u.ID)
}

// fetchUserForPreview retrieves a Slack user by ID and strictly verifies that
// the returned user ID matches userID.
func fetchUserForPreview(ctx context.Context, cli *slack.Client, userID string) (userSummary, error) {
	res, _, err := cli.GetUserInfo(ctx, slack.GetUserInfoParams{User: userID})
	if err != nil {
		return userSummary{}, mapReadError(err)
	}
	root := decodeJSONObject(res.Data)
	if root == nil {
		return userSummary{}, sdkmcp.NewToolError("not_found", fmt.Sprintf("User %q returned an unrecognized payload.", userID), "Verify user IDs using slack_list_users.")
	}
	uObj := root
	if nested := decodeJSONObject(root["user"]); nested != nil {
		uObj = nested
	}
	summary := parseUserSummary(uObj)
	if summary.ID == "" || !strings.EqualFold(summary.ID, strings.TrimSpace(userID)) {
		return userSummary{}, sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("Slack returned user ID %q instead of requested %q.", summary.ID, userID),
			"Verify user IDs using slack_list_users.",
		)
	}
	return summary, nil
}

// mustSchema marshals a JSON Schema map into json.RawMessage.
func mustSchema(schema map[string]any) json.RawMessage {
	b, err := json.Marshal(schema)
	if err != nil {
		panic(fmt.Sprintf("slackmcp: invalid tool input schema: %v", err))
	}
	return b
}

// verifyWriteEnvelope verifies that a Slack write response (delete, update, or
// reaction) is readable, does not report ok=false, and matches expectedChannel
// and expectedTS whenever those fields are returned. Any negative or mismatched
// response returns uncertain_outcome instead of reporting success.
func verifyWriteEnvelope(res slack.ToolResult, expectedChannel, expectedTS string) error {
	const hint = "Check the current Slack state with slack_get_conversation_history before retrying."
	root := decodeJSONObject(res.Data)
	if root == nil {
		return &sdkmcp.ToolError{
			Code:      "uncertain_outcome",
			Message:   "Slack returned an unreadable write response; cannot confirm whether the action succeeded.",
			Hint:      hint,
			Retryable: false,
		}
	}
	if okVal, hasOK := firstJSONBoolWithPresence(root, "ok"); hasOK && !okVal {
		return &sdkmcp.ToolError{
			Code:      "uncertain_outcome",
			Message:   "Slack reported ok=false in the write response; the action did not confirm success.",
			Hint:      hint,
			Retryable: false,
		}
	}
	if retCh := firstJSONString(root, "channel"); retCh != "" && !strings.EqualFold(retCh, strings.TrimSpace(expectedChannel)) {
		return &sdkmcp.ToolError{
			Code:      "uncertain_outcome",
			Message:   fmt.Sprintf("Slack returned channel %q instead of expected %q.", retCh, strings.TrimSpace(expectedChannel)),
			Hint:      hint,
			Retryable: false,
		}
	}
	if retTS := firstJSONString(root, "ts", "timestamp"); retTS != "" && retTS != strings.TrimSpace(expectedTS) {
		return &sdkmcp.ToolError{
			Code:      "uncertain_outcome",
			Message:   fmt.Sprintf("Slack returned timestamp %q instead of expected %q.", retTS, strings.TrimSpace(expectedTS)),
			Hint:      hint,
			Retryable: false,
		}
	}
	return nil
}

// fetchChannelMemberSet returns a set of current channel member IDs when
// ListConversationMembers succeeds, or nil when unavailable.
func fetchChannelMemberSet(ctx context.Context, cli *slack.Client, channelID string) map[string]bool {
	res, _, err := cli.ListConversationMembers(ctx, slack.ListConversationMembersParams{
		Channel: channelID,
		Limit:   int64Ptr(200),
	})
	if err != nil {
		return nil
	}
	root := decodeJSONObject(res.Data)
	if root == nil {
		return nil
	}
	var ids []string
	if raw, ok := root["members"]; ok {
		_ = json.Unmarshal(raw, &ids)
	}
	if len(ids) == 0 {
		return nil
	}
	set := make(map[string]bool, len(ids))
	for _, id := range ids {
		set[strings.TrimSpace(id)] = true
	}
	return set
}
