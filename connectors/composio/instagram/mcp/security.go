package instagrammcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	instagram "github.com/promovaweb/go-sdk/connectors/composio/instagram"
)

const (
	// maxPageLimit documents maxPageLimit in the Instagram MCP module.
	maxPageLimit = 50
	// defaultPageLimit documents defaultPageLimit in the Instagram MCP module.
	defaultPageLimit = 20
	// maxCaptionChars is the Instagram Graph API Content Publishing character limit for captions.
	maxCaptionChars = 2200
	// maxCaptionHashtags is the Instagram Graph API Content Publishing hashtag limit per caption.
	maxCaptionHashtags = 30
	// maxCaptionMentions is the Instagram Graph API Content Publishing @mention limit per caption.
	maxCaptionMentions = 20
	// maxAltTextChars is the Instagram Graph API character limit for image alt text.
	maxAltTextChars = 1000
	// maxReplyChars is the Instagram Graph API character limit for comment replies.
	maxReplyChars = 2200
	// minCarouselSlides documents minCarouselSlides in the Instagram MCP module.
	minCarouselSlides = 2
	// maxCarouselSlides documents maxCarouselSlides in the Instagram MCP module.
	maxCarouselSlides = 20
)

// isWordRune reports whether r is a Unicode letter, digit, or underscore.
func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

// isMentionRune reports whether r can appear in an Instagram username mention.
func isMentionRune(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '.'
}

// countHashtags counts Instagram hashtags (#tag) in text.
func countHashtags(text string) int {
	runes := []rune(text)
	count := 0
	for i, r := range runes {
		if r != '#' || i+1 >= len(runes) {
			continue
		}
		if i > 0 && isWordRune(runes[i-1]) {
			continue
		}
		if isWordRune(runes[i+1]) {
			count++
		}
	}
	return count
}

// countMentions counts Instagram @mentions in text while ignoring email addresses.
func countMentions(text string) int {
	runes := []rune(text)
	count := 0
	for i, r := range runes {
		if r != '@' || i+1 >= len(runes) {
			continue
		}
		if i > 0 && (isWordRune(runes[i-1]) || runes[i-1] == '.') {
			continue
		}
		if isMentionRune(runes[i+1]) {
			count++
		}
	}
	return count
}

// validateCaption checks Instagram Graph API caption limits (characters, hashtags, and mentions).
func validateCaption(caption string) error {
	if utf8.RuneCountInString(caption) > maxCaptionChars {
		return sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("caption exceeds %d characters.", maxCaptionChars),
			fmt.Sprintf("Shorten caption to %d characters or fewer.", maxCaptionChars),
		)
	}
	if n := countHashtags(caption); n > maxCaptionHashtags {
		return sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("caption has %d hashtags (maximum is %d).", n, maxCaptionHashtags),
			fmt.Sprintf("Reduce hashtags to %d or fewer.", maxCaptionHashtags),
		)
	}
	if n := countMentions(caption); n > maxCaptionMentions {
		return sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("caption has %d mentions (maximum is %d).", n, maxCaptionMentions),
			fmt.Sprintf("Reduce @mentions to %d or fewer.", maxCaptionMentions),
		)
	}
	return nil
}

// validateAltText checks Instagram Graph API image alt_text character limits.
func validateAltText(altText, fieldName string) error {
	if utf8.RuneCountInString(altText) > maxAltTextChars {
		return sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("%s exceeds %d characters.", fieldName, maxAltTextChars),
			fmt.Sprintf("Shorten alt_text to %d characters or fewer.", maxAltTextChars),
		)
	}
	return nil
}

// validateReplyMessage checks Instagram Graph API comment reply character limits.
func validateReplyMessage(msg string) error {
	if utf8.RuneCountInString(msg) > maxReplyChars {
		return sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("message exceeds %d characters.", maxReplyChars),
			fmt.Sprintf("Shorten the reply message to %d characters or fewer.", maxReplyChars),
		)
	}
	return nil
}

// argString documents argString in the Instagram MCP module.
func argString(call sdkmcp.ToolCall, key string) string {
	v, _ := call.String(key)
	return v
}

// argInt documents argInt in the Instagram MCP module.
func argInt(call sdkmcp.ToolCall, key string) int {
	v, _ := call.Int(key)
	return v
}

// argBool documents argBool in the Instagram MCP module.
func argBool(call sdkmcp.ToolCall, key string) bool {
	v, _ := call.Bool(key)
	return v
}

// formatAccountDisplay documents formatAccountDisplay in the Instagram MCP module.
func formatAccountDisplay(acc resolvedAccount) string {
	if strings.TrimSpace(acc.Label) == "" {
		return sdkmcp.QuotePreviewLabel(acc.Alias)
	}
	return fmt.Sprintf("%s (%s)", sdkmcp.QuotePreviewLabel(acc.Alias), sdkmcp.QuotePreviewLabel(acc.Label))
}

// resolveVerifiedAccount documents resolveVerifiedAccount in the Instagram MCP module.
func resolveVerifiedAccount(ctx context.Context, reg *AccountRegistry, call sdkmcp.ToolCall) (resolvedAccount, error) {
	acc, err := reg.Resolve(call.Identity.Subject, argString(call, "account"))
	if err != nil {
		return resolvedAccount{}, err
	}
	if err := verifyConnectedAccountOwnership(ctx, acc.Client.composio, acc.Client.userID, acc.Client.connectedAccountID); err != nil {
		return resolvedAccount{}, err
	}
	return acc, nil
}

// verifyConnectedAccountOwnership documents verifyConnectedAccountOwnership in the Instagram MCP module.
func verifyConnectedAccountOwnership(ctx context.Context, cli *composio.Client, userID, connectedAccountID string) error {
	page, _, err := cli.ConnectedAccounts.List(ctx, &composio.ConnectedAccountListOptions{
		UserIDs:             []string{userID},
		ConnectedAccountIDs: []string{connectedAccountID},
		Limit:               1,
	})
	if err != nil {
		return mapReadError(err)
	}
	for _, item := range page.Items {
		if item.ID != connectedAccountID {
			continue
		}
		if strings.TrimSpace(item.UserID) == "" || item.UserID != userID {
			return sdkmcp.NewToolError(
				"not_found",
				"Connected Instagram account does not belong to the registered user.",
				"Verify UserID and ConnectedAccountID in AccountRegistry.",
			)
		}
		if !strings.EqualFold(strings.TrimSpace(item.Toolkit.Slug), instagramToolkitSlug) {
			return sdkmcp.NewToolError(
				"not_found",
				"Connected account does not belong to the Instagram toolkit.",
				"Register a Composio connected account for the instagram toolkit.",
			)
		}
		return nil
	}
	return sdkmcp.NewToolError(
		"not_found",
		"Connected Instagram account was not found for the registered user.",
		"Verify ConnectedAccountID and UserID in AccountRegistry.",
	)
}

// validateNumericID documents validateNumericID in the Instagram MCP module.
func validateNumericID(raw, field string) (string, error) {
	v := strings.TrimSpace(raw)
	if v == "" {
		return "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("%s is required.", field),
			fmt.Sprintf("Provide a numeric Instagram %s.", field),
		)
	}
	for i := range len(v) {
		if v[i] < '0' || v[i] > '9' {
			return "", sdkmcp.NewToolError(
				"invalid_argument",
				fmt.Sprintf("%s must contain only digits.", field),
				fmt.Sprintf("Provide a valid numeric Instagram %s without spaces, slashes, or shortcodes.", field),
			)
		}
	}
	return v, nil
}

// normalizeMediaHost documents normalizeMediaHost in the Instagram MCP module.
func normalizeMediaHost(raw string) (string, error) {
	h := strings.TrimSpace(raw)
	if h == "" {
		return "", errors.New("instagrammcp: allowed media host cannot be empty")
	}
	if strings.Contains(h, "://") {
		u, err := url.Parse(h)
		if err != nil || u.Hostname() == "" {
			return "", fmt.Errorf("instagrammcp: invalid allowed media host %q", raw)
		}
		h = u.Hostname()
	}
	h = strings.ToLower(strings.TrimSuffix(h, "."))
	if h == "" || strings.ContainsAny(h, "/\\ \t\r\n:@?") {
		return "", fmt.Errorf("instagrammcp: invalid allowed media host %q", raw)
	}
	return h, nil
}

// validateAllowedMediaURL documents validateAllowedMediaURL in the Instagram MCP module.
func validateAllowedMediaURL(reg *AccountRegistry, raw, field string) (string, error) {
	v := strings.TrimSpace(raw)
	if v == "" {
		return "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("%s is required.", field),
			fmt.Sprintf("Provide an HTTPS URL from a server-approved media host in %s.", field),
		)
	}
	if !reg.hasAllowedMediaHosts() {
		return "", sdkmcp.NewToolError(
			"forbidden",
			"No allowed media hosts are configured on this server.",
			"Configure WithAllowedMediaHosts(...) on the server before publishing media URLs.",
		)
	}
	u, err := url.Parse(v)
	if err != nil || !u.IsAbs() || u.Hostname() == "" {
		return "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("%s must be a valid absolute HTTPS URL.", field),
			"Provide a complete https:// URL.",
		)
	}
	if !strings.EqualFold(u.Scheme, "https") {
		return "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("%s must use the https scheme.", field),
			"Host media over HTTPS on an allowlisted domain.",
		)
	}
	if u.User != nil {
		return "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("%s must not include embedded credentials.", field),
			"Remove username/password from the media URL.",
		)
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if !reg.isMediaHostAllowed(host) {
		return "", sdkmcp.NewToolError(
			"forbidden",
			fmt.Sprintf("Media host %q in %s is not in the server allowlist.", host, field),
			"Use a URL hosted on a domain configured with WithAllowedMediaHosts(...).",
		)
	}
	return v, nil
}

// normalizePageLimit documents normalizePageLimit in the Instagram MCP module.
func normalizePageLimit(raw int) (int, error) {
	if raw == 0 {
		return defaultPageLimit, nil
	}
	if raw < 0 || raw > maxPageLimit {
		return 0, sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("limit must be between 1 and %d.", maxPageLimit),
			fmt.Sprintf("Pass a limit between 1 and %d.", maxPageLimit),
		)
	}
	return raw, nil
}

// mapReadError documents mapReadError in the Instagram MCP module.
func mapReadError(err error) error {
	return mapError(err, false)
}

// mapWriteError documents mapWriteError in the Instagram MCP module.
func mapWriteError(err error) error {
	return mapError(err, true)
}

// mapError documents mapError in the Instagram MCP module.
func mapError(err error, isWrite bool) error {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	if isWrite && (errors.Is(err, instagram.ErrPublishResultUncertain) || errors.Is(err, composio.ErrWriteResponseUnreadable)) {
		return sdkmcp.NewToolError(
			"uncertain_outcome",
			"Instagram accepted the request but returned an unreadable or incomplete response.",
			"Check the Instagram account before retrying to avoid duplicate publications or replies.",
		)
	}
	if errors.Is(err, instagram.ErrMediaNotReady) {
		return sdkmcp.NewToolError(
			"upstream_unavailable",
			"Instagram media container did not finish processing in time.",
			"Verify the media URL format and codecs, then check the account before retrying.",
		)
	}
	var provErr *instagram.ProviderError
	if errors.As(err, &provErr) {
		switch provErr.Status {
		case http.StatusUnauthorized:
			return sdkmcp.NewToolError("unauthorized", "Instagram authentication failed or expired.", "Reconnect the Instagram account in Composio.")
		case http.StatusForbidden:
			return sdkmcp.NewToolError("forbidden", "Instagram denied permission for this operation.", "Check the Instagram Business permissions granted to Composio.")
		case http.StatusNotFound:
			return sdkmcp.NewToolError("not_found", "Requested Instagram resource was not found.", "Verify the numeric ID and try again.")
		case http.StatusTooManyRequests:
			return sdkmcp.NewToolError("rate_limited", "Instagram rate limit reached.", "Wait and retry later.")
		default:
			if isWrite && provErr.Status >= 500 {
				return sdkmcp.NewToolError("uncertain_outcome", "Instagram returned a server error during a write operation.", "Check the account before retrying.")
			}
			return sdkmcp.NewToolError("upstream_rejected", "Instagram API rejected the request.", "Review the parameters and account state.")
		}
	}
	var apiErr *composio.APIError
	if errors.As(err, &apiErr) {
		switch {
		case apiErr.StatusCode == http.StatusUnauthorized:
			return sdkmcp.NewToolError("unauthorized", "Composio API key was rejected.", "Check COMPOSIO_API_KEY.")
		case apiErr.StatusCode == http.StatusForbidden:
			return sdkmcp.NewToolError("forbidden", "Composio denied access to this operation.", "Verify account permissions in Composio.")
		case apiErr.StatusCode == http.StatusNotFound:
			return sdkmcp.NewToolError("not_found", "Requested Composio resource was not found.", "Verify the registered ConnectedAccountID.")
		case apiErr.StatusCode == http.StatusTooManyRequests:
			return sdkmcp.NewToolError("rate_limited", "Composio rate limit reached.", "Wait before retrying.")
		case apiErr.StatusCode >= 500:
			if isWrite {
				return sdkmcp.NewToolError("uncertain_outcome", "Composio returned a server error during a write operation.", "Verify the Instagram account before retrying.")
			}
			return sdkmcp.NewToolError("upstream_unavailable", "Composio returned a temporary server error.", "Retry after a short delay.")
		default:
			return sdkmcp.NewToolError("upstream_rejected", "Composio rejected the request.", "Verify the input parameters.")
		}
	}
	var execErr *composio.ToolExecutionError
	if errors.As(err, &execErr) {
		return sdkmcp.NewToolError("upstream_rejected", "Composio tool execution failed.", "Verify the connected Instagram account and parameters.")
	}
	if isWrite {
		return sdkmcp.NewToolError(
			"uncertain_outcome",
			"Write operation ended with a transport or context error; outcome is uncertain.",
			"Inspect the Instagram account before retrying.",
		)
	}
	return sdkmcp.NewToolError("upstream_unavailable", "Could not complete request to Instagram via Composio.", "Retry after verifying network connectivity.")
}

// mustSchema documents mustSchema in the Instagram MCP module.
func mustSchema(v any) json.RawMessage {
	raw, err := json.Marshal(v)
	if err != nil {
		panic(fmt.Sprintf("instagrammcp: invalid tool input schema: %v", err))
	}
	return json.RawMessage(raw)
}

// jsonStringField documents jsonStringField in the Instagram MCP module.
func jsonStringField(m map[string]json.RawMessage, key string) string {
	raw, ok := m[key]
	if !ok || len(raw) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return strings.TrimSpace(s)
	}
	return strings.TrimSpace(string(raw))
}

// jsonIntField documents jsonIntField in the Instagram MCP module.
func jsonIntField(m map[string]json.RawMessage, key string) int64 {
	raw, ok := m[key]
	if !ok || len(raw) == 0 {
		return 0
	}
	var n int64
	if json.Unmarshal(raw, &n) == nil {
		return n
	}
	return 0
}

// graphPageEnvelope documents graphPageEnvelope in the Instagram MCP module.
type graphPageEnvelope struct {
	// Data documents graphPageEnvelope.Data in the Instagram MCP module.
	Data []map[string]json.RawMessage `json:"data"`
	// Paging documents graphPageEnvelope.Paging in the Instagram MCP module.
	Paging *struct {
		Cursors *struct {
			After string `json:"after"`
		} `json:"cursors"`
		Next string `json:"next"`
	} `json:"paging"`
}

// nextCursorAndComplete documents nextCursorAndComplete in the Instagram MCP module.
func nextCursorAndComplete(env graphPageEnvelope) (string, bool) {
	if env.Paging == nil {
		return "", true
	}
	nextURL := strings.TrimSpace(env.Paging.Next)
	after := ""
	if env.Paging.Cursors != nil {
		after = strings.TrimSpace(env.Paging.Cursors.After)
	}
	if nextURL != "" {
		return after, false
	}
	return "", true
}

// igProfileInfo documents igProfileInfo in the Instagram MCP module.
type igProfileInfo struct {
	// ID documents igProfileInfo.ID in the Instagram MCP module.
	ID string
	// Username documents igProfileInfo.Username in the Instagram MCP module.
	Username string
	// Name documents igProfileInfo.Name in the Instagram MCP module.
	Name string
	// Biography documents igProfileInfo.Biography in the Instagram MCP module.
	Biography string
	// FollowersCount documents igProfileInfo.FollowersCount in the Instagram MCP module.
	FollowersCount int64
	// FollowsCount documents igProfileInfo.FollowsCount in the Instagram MCP module.
	FollowsCount int64
	// MediaCount documents igProfileInfo.MediaCount in the Instagram MCP module.
	MediaCount int64
	// AccountType documents igProfileInfo.AccountType in the Instagram MCP module.
	AccountType string
}

// fetchProfile documents fetchProfile in the Instagram MCP module.
func fetchProfile(ctx context.Context, cli *instagram.Client, igUserID string) (igProfileInfo, error) {
	tr, _, err := cli.GetUserInfo(ctx, instagram.GetUserInfoParams{
		IGUserID: igUserID,
		Fields:   "id,username,name,biography,followers_count,follows_count,media_count,account_type",
	})
	if err != nil {
		return igProfileInfo{}, mapReadError(err)
	}
	var obj map[string]json.RawMessage
	if err := tr.Decode(&obj); err != nil {
		return igProfileInfo{}, sdkmcp.NewToolError("upstream_error", "Could not decode Instagram profile payload.", "Retry or verify the connected Instagram account.")
	}
	gotID := jsonStringField(obj, "id")
	if igUserID != "" && gotID != igUserID {
		return igProfileInfo{}, sdkmcp.NewToolError("not_found", "Requested Instagram profile was not found.", "Verify ig_user_id and try again.")
	}
	if gotID == "" {
		return igProfileInfo{}, sdkmcp.NewToolError("not_found", "Instagram profile response did not include an account ID.", "Verify the connected Instagram account.")
	}
	return igProfileInfo{
		ID:             gotID,
		Username:       jsonStringField(obj, "username"),
		Name:           jsonStringField(obj, "name"),
		Biography:      jsonStringField(obj, "biography"),
		FollowersCount: jsonIntField(obj, "followers_count"),
		FollowsCount:   jsonIntField(obj, "follows_count"),
		MediaCount:     jsonIntField(obj, "media_count"),
		AccountType:    jsonStringField(obj, "account_type"),
	}, nil
}

// fetchMediaStrict documents fetchMediaStrict in the Instagram MCP module.
func fetchMediaStrict(ctx context.Context, cli *instagram.Client, mediaID string) (map[string]json.RawMessage, error) {
	tr, _, err := cli.GetMedia(ctx, instagram.GetMediaParams{
		IGMediaID: mediaID,
		Fields:    "id,caption,media_type,media_product_type,permalink,timestamp,like_count,comments_count,username",
	})
	if err != nil {
		return nil, mapReadError(err)
	}
	var obj map[string]json.RawMessage
	if err := tr.Decode(&obj); err != nil {
		return nil, sdkmcp.NewToolError("upstream_error", "Could not decode Instagram media payload.", "Verify the media_id and try again.")
	}
	if jsonStringField(obj, "id") != mediaID {
		return nil, sdkmcp.NewToolError("not_found", "Requested Instagram post was not found.", "Verify media_id and try again.")
	}
	return obj, nil
}

// igCommentInfo documents igCommentInfo in the Instagram MCP module.
type igCommentInfo struct {
	// ID documents igCommentInfo.ID in the Instagram MCP module.
	ID string
	// Text documents igCommentInfo.Text in the Instagram MCP module.
	Text string
	// Username documents igCommentInfo.Username in the Instagram MCP module.
	Username string
	// Timestamp documents igCommentInfo.Timestamp in the Instagram MCP module.
	Timestamp string
	// Hidden documents igCommentInfo.Hidden in the Instagram MCP module.
	Hidden bool
	// LikeCount documents igCommentInfo.LikeCount in the Instagram MCP module.
	LikeCount int64
	// MediaID is the parent IG Media ID reported by the IG Comment node, if present.
	MediaID string
	// MediaProductType is the parent IG Media product type (e.g. FEED, REELS), if present.
	MediaProductType string
	// RepliesKnown reports whether the replies edge was returned and decoded.
	RepliesKnown bool
	// ReplyCount is the number of replies returned on the first page.
	ReplyCount int
	// RepliesComplete reports whether the replies edge had no further pages.
	RepliesComplete bool
}

// fetchCommentStrict documents fetchCommentStrict in the Instagram MCP module.
func fetchCommentStrict(ctx context.Context, cli *instagram.Client, commentID string) (igCommentInfo, error) {
	tr, _, err := cli.GetComment(ctx, instagram.GetCommentParams{
		IGCommentID: commentID,
		Fields:      "id,text,username,timestamp,hidden,like_count,media{id,media_product_type},replies.limit(50){id}",
	})
	if err != nil {
		return igCommentInfo{}, mapReadError(err)
	}
	var obj map[string]json.RawMessage
	if err := tr.Decode(&obj); err != nil {
		return igCommentInfo{}, sdkmcp.NewToolError("upstream_error", "Could not decode Instagram comment payload.", "Verify comment_id and try again.")
	}
	if jsonStringField(obj, "id") != commentID {
		return igCommentInfo{}, sdkmcp.NewToolError("not_found", "Requested Instagram comment was not found.", "Verify comment_id and try again.")
	}
	var hidden bool
	if raw, ok := obj["hidden"]; ok {
		_ = json.Unmarshal(raw, &hidden)
	}
	info := igCommentInfo{
		ID:        commentID,
		Text:      jsonStringField(obj, "text"),
		Username:  jsonStringField(obj, "username"),
		Timestamp: jsonStringField(obj, "timestamp"),
		Hidden:    hidden,
		LikeCount: jsonIntField(obj, "like_count"),
	}
	if rawMedia, ok := obj["media"]; ok && len(rawMedia) > 0 {
		var mediaObj map[string]json.RawMessage
		if json.Unmarshal(rawMedia, &mediaObj) == nil {
			info.MediaID = jsonStringField(mediaObj, "id")
			info.MediaProductType = jsonStringField(mediaObj, "media_product_type")
		}
	}
	if rawReplies, ok := obj["replies"]; ok && len(rawReplies) > 0 {
		var env graphPageEnvelope
		if json.Unmarshal(rawReplies, &env) == nil {
			info.RepliesKnown = true
			info.ReplyCount = len(env.Data)
			_, info.RepliesComplete = nextCursorAndComplete(env)
		}
	}
	return info, nil
}

// formatCommentTextPreview renders comment text with QuotePreviewLabel for
// single-line text or FormatPreviewBody when the comment spans multiple lines.
func formatCommentTextPreview(label, text string) string {
	if strings.ContainsAny(text, "\n\r") {
		return sdkmcp.FormatPreviewBody(label, text)
	}
	return fmt.Sprintf("%s: %s", label, sdkmcp.QuotePreviewLabel(text))
}

// formatCommentPostContext formats the parent post context for a comment,
// enriching with caption and permalink when readable and stating explicitly
// when the parent post could not be determined.
func formatCommentPostContext(ctx context.Context, cli *instagram.Client, c igCommentInfo) string {
	if c.MediaID == "" {
		return "unknown (Instagram API did not return parent post)"
	}
	label := fmt.Sprintf("post %s", c.MediaID)
	if c.MediaProductType != "" {
		label = fmt.Sprintf("post %s (%s)", c.MediaID, c.MediaProductType)
	}
	mediaObj, err := fetchMediaStrict(ctx, cli, c.MediaID)
	if err != nil {
		return label
	}
	if capText := jsonStringField(mediaObj, "caption"); capText != "" {
		runes := []rune(capText)
		if len(runes) > 80 {
			capText = string(runes[:80]) + "..."
		}
		label += fmt.Sprintf(" (%s)", sdkmcp.QuotePreviewLabel(capText))
	}
	if link := jsonStringField(mediaObj, "permalink"); link != "" {
		label += fmt.Sprintf(" [%s]", sdkmcp.QuotePreviewLabel(link))
	}
	return label
}

// formatDeletedRepliesSummary describes how many replies will be permanently
// deleted alongside a parent comment, or states explicitly when unknown or paginated.
func formatDeletedRepliesSummary(c igCommentInfo) string {
	if !c.RepliesKnown {
		return "unknown (Instagram API did not report how many replies will be deleted with this comment)"
	}
	if !c.RepliesComplete {
		return fmt.Sprintf("at least %d replies (paginated; more replies will also be permanently deleted)", c.ReplyCount)
	}
	if c.ReplyCount == 1 {
		return "1 reply will also be permanently deleted"
	}
	return fmt.Sprintf("%d replies will also be permanently deleted", c.ReplyCount)
}

// verifySuccessResponse checks that a boolean-style Instagram write/delete
// response returned success=true and, if an ID is present, that it matches expectedID.
func verifySuccessResponse(tr instagram.ToolResult, expectedID, action string) error {
	var obj map[string]json.RawMessage
	if err := tr.Decode(&obj); err != nil || len(obj) == 0 {
		return sdkmcp.NewToolError(
			"uncertain_outcome",
			fmt.Sprintf("Instagram %s response was empty or unreadable.", action),
			"Inspect the comment state before retrying.",
		)
	}
	rawSuccess, ok := obj["success"]
	var confirmed bool
	if !ok || json.Unmarshal(rawSuccess, &confirmed) != nil || !confirmed {
		return sdkmcp.NewToolError(
			"uncertain_outcome",
			fmt.Sprintf("Instagram %s response did not confirm success=true.", action),
			"Inspect the comment state before retrying.",
		)
	}
	if gotID := jsonStringField(obj, "id"); gotID != "" && gotID != expectedID {
		return sdkmcp.NewToolError(
			"uncertain_outcome",
			fmt.Sprintf("Instagram %s response returned mismatched comment ID %q (expected %q).", action, gotID, expectedID),
			"Inspect the comment state before retrying.",
		)
	}
	return nil
}

// formatProfileLabel documents formatProfileLabel in the Instagram MCP module.
func formatProfileLabel(p igProfileInfo) string {
	if p.Username != "" {
		return fmt.Sprintf("@%s (ID %s)", sdkmcp.QuotePreviewLabel(p.Username), p.ID)
	}
	return fmt.Sprintf("IG %s", p.ID)
}
