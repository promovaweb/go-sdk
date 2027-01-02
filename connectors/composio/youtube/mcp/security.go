package youtubemcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	youtube "github.com/promovaweb/go-sdk/connectors/composio/youtube"
)

// Limits enforced across read operations.
const (
	// defaultListLimit is the default page size for paginated YouTube lists.
	defaultListLimit = 20
	// maxListLimit is the maximum page size accepted by list tools.
	maxListLimit = 50
	// maxErrorTextLen caps sanitized upstream error messages.
	maxErrorTextLen = 280
	// maxVideoTitleRunes is the YouTube Data API maximum video title length in characters.
	maxVideoTitleRunes = 100
	// maxVideoDescriptionRunes is the YouTube Data API maximum video description length in characters.
	maxVideoDescriptionRunes = 5000
	// maxVideoTagsTotalRunes is the YouTube Data API maximum combined tags length in characters.
	maxVideoTagsTotalRunes = 500
	// maxPlaylistTitleRunes is the YouTube Data API maximum playlist title length in characters.
	maxPlaylistTitleRunes = 150
	// maxPlaylistDescriptionRunes is the YouTube Data API maximum playlist description length in characters.
	maxPlaylistDescriptionRunes = 5000
	// maxCommentTextRunes is the YouTube Data API maximum comment length in characters.
	maxCommentTextRunes = 10000
)

// Regular expressions used to redact live stream ingestion keys, RTMP(S) URLs,
// and email addresses from error messages and untrusted text.
var (
	// reStreamURL matches rtmp:// and rtmps:// ingestion URLs.
	reStreamURL = regexp.MustCompile(`(?i)rtmps?://[^\s"',}\]]+`)
	// reStreamKeyJSON matches JSON key/value pairs carrying live stream secrets.
	reStreamKeyJSON = regexp.MustCompile(`(?i)("(?:stream_?name|stream_?key|(?:rtmps_?)?(?:backup_?)?ingestion_?address)"\s*:\s*)"[^"]*"`)
	// reStreamKeyKV matches key=value or key: value forms of live stream secrets.
	reStreamKeyKV = regexp.MustCompile(`(?i)\b(stream_?name|stream_?key|(?:rtmps_?)?(?:backup_?)?ingestion_?address)\s*([=:])\s*[^\s,;}\]]+`)
	// reEmailAddress matches email addresses in error messages.
	reEmailAddress = regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`)
)

// boolPtr returns a pointer to v.
func boolPtr(v bool) *bool {
	return &v
}

// int64Ptr returns a pointer to v.
func int64Ptr(v int64) *int64 {
	return &v
}

// redactLiveStreamSecrets masks RTMP(S) URLs and live stream key/name fields
// so live broadcast secrets never appear in tool outputs or errors.
func redactLiveStreamSecrets(s string) string {
	if s == "" {
		return ""
	}
	s = reStreamURL.ReplaceAllString(s, "[REDACTED_STREAM_URL]")
	s = reStreamKeyJSON.ReplaceAllString(s, `$1"[REDACTED_STREAM_KEY]"`)
	s = reStreamKeyKV.ReplaceAllString(s, `$1$2[REDACTED_STREAM_KEY]`)
	return s
}

// sanitizeErrorText redacts live stream secrets and email addresses from an
// upstream error string and truncates it to maxErrorTextLen runes.
func sanitizeErrorText(s string) string {
	s = strings.TrimSpace(redactLiveStreamSecrets(s))
	s = reEmailAddress.ReplaceAllString(s, "[REDACTED_EMAIL]")
	runes := []rune(s)
	if len(runes) > maxErrorTextLen {
		return string(runes[:maxErrorTextLen]) + "..."
	}
	return s
}

// resolveAccount extracts the optional "account" argument and resolves the
// caller's registered YouTube account from reg.
func resolveAccount(reg *AccountRegistry, call sdkmcp.ToolCall) (resolvedAccount, error) {
	alias, err := call.String("account")
	if err != nil {
		return resolvedAccount{}, err
	}
	return reg.Resolve(call.Identity.Subject, alias)
}

// verifyConnectedAccountOwnership confirms server-side that bc.connectedAccountID
// belongs to bc.userID and targets the YouTube toolkit. Responses without an
// explicit matching user_id or with a different toolkit are always rejected.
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
		if item.Toolkit == nil || !strings.EqualFold(strings.TrimSpace(item.Toolkit.Slug), youtubeToolkitSlug) {
			return sdkmcp.NewToolError(
				"forbidden",
				fmt.Sprintf("Connected account %q is not a YouTube connection.", bc.connectedAccountID),
				"Register a Composio connected account for the youtube toolkit.",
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

// resolveAccountAndVerify resolves the caller's YouTube account and verifies
// server-side ownership of the Composio connected account before any YouTube call.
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

// mapReadError translates YouTube and Composio SDK errors from read operations
// into sanitized *sdkmcp.ToolError values without leaking secrets or stream keys.
func mapReadError(err error) error {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	var provErr *youtube.ProviderError
	if errors.As(err, &provErr) {
		switch provErr.Status {
		case http.StatusNotFound:
			return sdkmcp.NewToolError(
				"not_found",
				"The requested YouTube resource was not found.",
				"Verify the identifier using the corresponding list or search tool.",
			)
		case http.StatusForbidden:
			return sdkmcp.NewToolError(
				"forbidden",
				"The connected YouTube account does not have permission for this operation.",
				"Check the YouTube OAuth scopes and channel permissions on the Composio connected account.",
			)
		case http.StatusTooManyRequests:
			return &sdkmcp.ToolError{
				Code:      "rate_limited",
				Message:   "YouTube API rate limit or quota reached.",
				Hint:      "Wait briefly and try again.",
				Retryable: true,
			}
		default:
			if provErr.Status >= 500 {
				return &sdkmcp.ToolError{
					Code:      "upstream_unavailable",
					Message:   fmt.Sprintf("YouTube API returned HTTP %d.", provErr.Status),
					Hint:      "Retry after a short delay.",
					Retryable: true,
				}
			}
			return sdkmcp.UpstreamRejectionError(provErr.Status, provErr.Code, sanitizeErrorText(provErr.Message))
		}
	}
	var execErr *composio.ToolExecutionError
	if errors.As(err, &execErr) {
		return sdkmcp.NewToolError(
			"upstream_rejected",
			fmt.Sprintf("YouTube tool execution failed: %s", sanitizeErrorText(execErr.Message)),
			"Verify the request parameters and YouTube connection status.",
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
			return sdkmcp.UpstreamRejectionError(apiErr.StatusCode, apiErr.Code, sanitizeErrorText(apiErr.Message))
		}
	}
	return &sdkmcp.ToolError{
		Code:      "upstream_error",
		Message:   "Failed to reach YouTube through Composio.",
		Hint:      "Check network connectivity and retry.",
		Retryable: true,
	}
}

// untrustedField wraps non-empty untrusted YouTube text with sdkmcp.Untrusted
// after redacting any live stream keys or RTMP(S) URLs.
func untrustedField(source, value string) any {
	clean := redactLiveStreamSecrets(value)
	if clean == "" {
		return nil
	}
	return sdkmcp.Untrusted(source, clean)
}

// decodeJSONObject unmarshals raw into a map of field names to raw JSON values.
func decodeJSONObject(raw json.RawMessage) map[string]json.RawMessage {
	if len(raw) == 0 {
		return nil
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil
	}
	return obj
}

// unwrapResponseData unwraps Composio's optional nested "response_data" envelope
// when present and returns the inner JSON object.
func unwrapResponseData(raw json.RawMessage) map[string]json.RawMessage {
	obj := decodeJSONObject(raw)
	if obj == nil {
		return nil
	}
	if nested, ok := obj["response_data"]; ok {
		if inner := decodeJSONObject(nested); inner != nil {
			return inner
		}
	}
	return obj
}

// decodeJSONObjectSlice extracts an array of JSON objects from obj[key].
func decodeJSONObjectSlice(obj map[string]json.RawMessage, keys ...string) []map[string]json.RawMessage {
	for _, k := range keys {
		raw, ok := obj[k]
		if !ok {
			continue
		}
		var list []map[string]json.RawMessage
		if err := json.Unmarshal(raw, &list); err == nil {
			return list
		}
	}
	return nil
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

// firstJSONInt64Ptr returns the first integer value (numeric or numeric string)
// among keys in obj, or nil when absent or unparseable so unknown totals are
// never reported as zero.
func firstJSONInt64Ptr(obj map[string]json.RawMessage, keys ...string) *int64 {
	for _, k := range keys {
		raw, ok := obj[k]
		if !ok {
			continue
		}
		var n int64
		if json.Unmarshal(raw, &n) == nil {
			return &n
		}
		var s string
		if json.Unmarshal(raw, &s) == nil {
			if parsed, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64); err == nil {
				return &parsed
			}
		}
	}
	return nil
}

// firstJSONBoolPtr returns the first boolean value among keys in obj, or nil
// when absent.
func firstJSONBoolPtr(obj map[string]json.RawMessage, keys ...string) *bool {
	for _, k := range keys {
		raw, ok := obj[k]
		if !ok {
			continue
		}
		var b bool
		if json.Unmarshal(raw, &b) == nil {
			return &b
		}
	}
	return nil
}

// firstJSONStringSlice returns the first string slice among keys in obj.
func firstJSONStringSlice(obj map[string]json.RawMessage, keys ...string) []string {
	for _, k := range keys {
		raw, ok := obj[k]
		if !ok {
			continue
		}
		var list []string
		if json.Unmarshal(raw, &list) == nil {
			return list
		}
	}
	return nil
}

// mustSchema marshals a JSON Schema map into json.RawMessage.
func mustSchema(schema map[string]any) json.RawMessage {
	b, err := json.Marshal(schema)
	if err != nil {
		panic(fmt.Sprintf("youtubemcp: invalid tool input schema: %v", err))
	}
	return b
}

// requireExactID verifies that returnedID is non-empty and equals expectedID,
// returning a not_found ToolError otherwise.
func requireExactID(resource, expectedID, returnedID, hint string) error {
	if strings.TrimSpace(returnedID) == "" {
		return sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("YouTube returned an empty %s ID instead of requested %q.", resource, expectedID),
			hint,
		)
	}
	if returnedID != expectedID {
		return sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("YouTube returned %s ID %q instead of requested %q.", resource, returnedID, expectedID),
			hint,
		)
	}
	return nil
}

// formatAccountDisplay formats the account alias and optional non-empty label
// safely for confirmation previews.
func formatAccountDisplay(acc resolvedAccount) string {
	alias := sdkmcp.QuotePreviewLabel(acc.Alias)
	if strings.TrimSpace(acc.Label) == "" {
		return alias
	}
	return fmt.Sprintf("%s (%s)", alias, sdkmcp.QuotePreviewLabel(acc.Label))
}

// mapWriteError translates YouTube and Composio SDK errors from write, publish,
// comment, or delete operations into uncertain_outcome (network, timeout, 5xx,
// unreadable write response) or a sanitized 4xx rejection.
func mapWriteError(err error, checkTool string) error {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	hint := fmt.Sprintf("Check the current YouTube state with %s before retrying; do not repeat blindly.", checkTool)
	if errors.Is(err, composio.ErrWriteResponseUnreadable) {
		return &sdkmcp.ToolError{
			Code:      "uncertain_outcome",
			Message:   "The write completed without a readable confirmation response; it may already have taken effect.",
			Hint:      hint,
			Retryable: false,
		}
	}
	var provErr *youtube.ProviderError
	if errors.As(err, &provErr) {
		switch provErr.Status {
		case http.StatusNotFound:
			return sdkmcp.NewToolError(
				"not_found",
				"The requested YouTube resource was not found.",
				fmt.Sprintf("Verify the identifier with %s.", checkTool),
			)
		case http.StatusForbidden:
			return sdkmcp.NewToolError(
				"forbidden",
				"The connected YouTube account does not have permission for this write operation.",
				"Check the YouTube OAuth scopes and channel ownership on the Composio connected account.",
			)
		case http.StatusTooManyRequests:
			return &sdkmcp.ToolError{
				Code:      "rate_limited",
				Message:   "YouTube API rate limit or quota reached.",
				Hint:      "Wait briefly and try again.",
				Retryable: true,
			}
		default:
			if provErr.Status >= 500 || provErr.Status == 0 {
				return &sdkmcp.ToolError{
					Code:      "uncertain_outcome",
					Message:   fmt.Sprintf("YouTube API returned an uncertain failure (HTTP %d); the operation may already have taken effect.", provErr.Status),
					Hint:      hint,
					Retryable: false,
				}
			}
			return sdkmcp.UpstreamRejectionError(provErr.Status, provErr.Code, sanitizeErrorText(provErr.Message))
		}
	}
	var execErr *composio.ToolExecutionError
	if errors.As(err, &execErr) {
		return sdkmcp.NewToolError(
			"upstream_rejected",
			fmt.Sprintf("YouTube write execution failed: %s", sanitizeErrorText(execErr.Message)),
			fmt.Sprintf("Verify the parameters and check current state with %s.", checkTool),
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
				"This Composio API key does not have permission for this operation.",
				"Verify the project permissions for this account.",
			)
		case http.StatusNotFound:
			return sdkmcp.NewToolError(
				"not_found",
				"The requested resource was not found.",
				fmt.Sprintf("Verify the identifiers using %s.", checkTool),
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
					Code:      "uncertain_outcome",
					Message:   fmt.Sprintf("Composio returned HTTP %d during write; the operation may already have taken effect.", apiErr.StatusCode),
					Hint:      hint,
					Retryable: false,
				}
			}
			return sdkmcp.UpstreamRejectionError(apiErr.StatusCode, apiErr.Code, sanitizeErrorText(apiErr.Message))
		}
	}
	return &sdkmcp.ToolError{
		Code:      "uncertain_outcome",
		Message:   "Network or timeout error while writing to YouTube; the operation may already have taken effect.",
		Hint:      hint,
		Retryable: false,
	}
}

// validatePrivacyStatus ensures status is one of "public", "unlisted", or "private".
func validatePrivacyStatus(field, status string) (string, error) {
	v := strings.ToLower(strings.TrimSpace(status))
	switch v {
	case "public", "unlisted", "private":
		return v, nil
	default:
		return "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter %q must be one of \"public\", \"unlisted\", or \"private\" (got %q).", field, status),
			"Choose \"private\", \"unlisted\", or \"public\".",
		)
	}
}

// validateMaxRunes checks that s has at most maxRunes Unicode characters.
func validateMaxRunes(field, s string, maxRunes int) error {
	if count := utf8.RuneCountInString(s); count > maxRunes {
		return sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter %q exceeds the maximum length of %d characters (got %d).", field, maxRunes, count),
			fmt.Sprintf("Shorten %q to at most %d characters.", field, maxRunes),
		)
	}
	return nil
}

// validateNoAngleBrackets rejects '<' and '>' characters in YouTube video
// titles and descriptions, which the YouTube Data API does not allow.
func validateNoAngleBrackets(field, s string) error {
	if strings.ContainsAny(s, "<>") {
		return sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter %q must not contain '<' or '>' characters (not accepted by the YouTube Data API).", field),
			fmt.Sprintf("Remove '<' and '>' from %q and try again.", field),
		)
	}
	return nil
}

// validateVideoTags checks that tags are non-empty strings whose combined length
// does not exceed maxVideoTagsTotalRunes characters.
func validateVideoTags(tags []string) ([]string, error) {
	cleaned := make([]string, 0, len(tags))
	totalRunes := 0
	for _, t := range tags {
		v := strings.TrimSpace(t)
		if v == "" {
			return nil, sdkmcp.NewToolError(
				"invalid_argument",
				"Parameter \"tags\" must not contain empty tag values.",
				"Remove empty strings from tags.",
			)
		}
		totalRunes += utf8.RuneCountInString(v)
		cleaned = append(cleaned, v)
	}
	if totalRunes > maxVideoTagsTotalRunes {
		return nil, sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Combined length of \"tags\" exceeds the maximum of %d characters (got %d).", maxVideoTagsTotalRunes, totalRunes),
			fmt.Sprintf("Keep total tag characters at or below %d.", maxVideoTagsTotalRunes),
		)
	}
	return cleaned, nil
}

// previewVideo holds the full current metadata of a YouTube video needed to
// render faithful previews and preserve unmodified fields on update.
type previewVideo struct {
	// ID is the verified YouTube video ID.
	ID string
	// ChannelID is the owning channel ID of the video.
	ChannelID string
	// ChannelTitle is the owning channel title.
	ChannelTitle string
	// Title is the current video title.
	Title string
	// Description is the current video description.
	Description string
	// CategoryID is the current video category ID.
	CategoryID string
	// Tags holds the current video tags.
	Tags []string
	// PrivacyStatus is the current privacy status (public, unlisted, private).
	PrivacyStatus string
	// License is the current video license (for example, "youtube" or "creativeCommon").
	License string
	// Embeddable reports whether the video can currently be embedded, when known.
	Embeddable *bool
	// PublicStatsViewable reports whether extended video statistics are publicly viewable, when known.
	PublicStatsViewable *bool
	// DefaultAudioLanguage is the current default audio language (for example, "pt-BR").
	DefaultAudioLanguage string
	// PublishAt is the scheduled publication timestamp, when set.
	PublishAt string
	// ViewCount is the reported view count, when present.
	ViewCount *int64
	// CommentCount is the reported comment count, when present.
	CommentCount *int64
}

// previewPlaylist holds the full current metadata of a YouTube playlist needed
// to render previews and preserve unmodified fields on playlists.update.
type previewPlaylist struct {
	// ID is the verified YouTube playlist ID.
	ID string
	// ChannelID is the owning channel ID of the playlist.
	ChannelID string
	// ChannelTitle is the owning channel title.
	ChannelTitle string
	// Title is the current playlist title.
	Title string
	// Description is the current playlist description.
	Description string
	// PrivacyStatus is the current privacy status.
	PrivacyStatus string
	// ItemCount is the reported item count, when present.
	ItemCount *int64
	// RawSnippet preserves all existing snippet fields for full-part replacement.
	RawSnippet map[string]any
	// RawStatus preserves all existing status fields for full-part replacement.
	RawStatus map[string]any
}

// previewComment holds the current metadata of a YouTube comment or reply.
type previewComment struct {
	// ID is the verified comment ID.
	ID string
	// VideoID is the video ID associated with the comment, when known.
	VideoID string
	// ParentID is the parent comment ID when this comment is a reply.
	ParentID string
	// Author is the comment author display name.
	Author string
	// Text is the current comment text.
	Text string
	// IsTopLevel reports whether the comment is a top-level thread comment.
	IsTopLevel bool
	// TotalReplyCount is the number of replies on a top-level comment, when known.
	TotalReplyCount *int64
}

// fetchOwnChannelID retrieves the authenticated user's own YouTube channel ID.
func fetchOwnChannelID(ctx context.Context, cli *youtube.Client) (string, error) {
	res, _, err := cli.ListChannels(ctx, youtube.ListChannelsParams{
		Mine:       boolPtr(true),
		Part:       "id,snippet",
		MaxResults: int64Ptr(1),
	})
	if err != nil {
		return "", mapReadError(err)
	}
	obj := unwrapResponseData(res.Data)
	items := decodeJSONObjectSlice(obj, "items", "channels")
	if len(items) == 0 {
		return "", sdkmcp.NewToolError(
			"forbidden",
			"Could not verify the authenticated YouTube channel.",
			"Check the connected account using youtube_list_channels.",
		)
	}
	channelID := strings.TrimSpace(firstJSONString(items[0], "id"))
	if channelID == "" {
		return "", sdkmcp.NewToolError(
			"forbidden",
			"Authenticated YouTube channel returned an empty channel ID.",
			"Check the connected account using youtube_list_channels.",
		)
	}
	return channelID, nil
}

// fetchVideoForPreview retrieves the full video metadata and verifies that the
// returned ID matches videoID.
func fetchVideoForPreview(ctx context.Context, cli *youtube.Client, videoID string) (previewVideo, error) {
	res, _, err := cli.GetVideoDetailsBatch(ctx, youtube.GetVideoDetailsBatchParams{
		ID:    []string{videoID},
		Parts: []string{"snippet", "status", "statistics", "contentDetails"},
	})
	if err != nil {
		return previewVideo{}, mapReadError(err)
	}
	obj := unwrapResponseData(res.Data)
	items := decodeJSONObjectSlice(obj, "items", "videos")
	if len(items) == 0 {
		return previewVideo{}, sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("Video %q was not found or could not be read.", videoID),
			"Verify video_id using youtube_list_channel_videos.",
		)
	}
	item := items[0]
	if err := requireExactID("video", videoID, firstJSONString(item, "id"), "Verify video_id using youtube_list_channel_videos."); err != nil {
		return previewVideo{}, err
	}
	snippet := decodeJSONObject(item["snippet"])
	status := decodeJSONObject(item["status"])
	stats := decodeJSONObject(item["statistics"])
	return previewVideo{
		ID:                   videoID,
		ChannelID:            firstJSONString(snippet, "channelId", "channel_id"),
		ChannelTitle:         firstJSONString(snippet, "channelTitle", "channel_title"),
		Title:                firstJSONString(snippet, "title"),
		Description:          firstJSONString(snippet, "description"),
		CategoryID:           firstJSONString(snippet, "categoryId", "category_id"),
		Tags:                 firstJSONStringSlice(snippet, "tags"),
		PrivacyStatus:        firstJSONString(status, "privacyStatus", "privacy_status"),
		License:              firstJSONString(status, "license"),
		Embeddable:           firstJSONBoolPtr(status, "embeddable"),
		PublicStatsViewable:  firstJSONBoolPtr(status, "publicStatsViewable", "public_stats_viewable"),
		DefaultAudioLanguage: firstJSONString(snippet, "defaultAudioLanguage", "default_audio_language"),
		PublishAt:            firstJSONString(status, "publishAt", "publish_at"),
		ViewCount:            firstJSONInt64Ptr(stats, "viewCount", "view_count"),
		CommentCount:         firstJSONInt64Ptr(stats, "commentCount", "comment_count"),
	}, nil
}

// verifyVideoBelongsToOwnChannel refuses video edits and deletions when the
// target video belongs to a different YouTube channel.
func verifyVideoBelongsToOwnChannel(ctx context.Context, cli *youtube.Client, vid previewVideo) error {
	ownChannelID, err := fetchOwnChannelID(ctx, cli)
	if err != nil {
		return err
	}
	if strings.TrimSpace(vid.ChannelID) == "" || vid.ChannelID != ownChannelID {
		return sdkmcp.NewToolError(
			"forbidden",
			fmt.Sprintf("Video %q belongs to channel %q, not to the authenticated channel %q.", vid.ID, vid.ChannelID, ownChannelID),
			"Only videos owned by your connected YouTube channel can be modified or deleted.",
		)
	}
	return nil
}

// fetchPlaylistForPreview retrieves the full playlist metadata (including raw
// snippet and status maps) and verifies that the returned ID matches playlistID.
func fetchPlaylistForPreview(ctx context.Context, cli *youtube.Client, playlistID string) (previewPlaylist, error) {
	res, _, err := cli.GetPlaylistsByID(ctx, youtube.GetPlaylistsByIDParams{
		ID:         playlistID,
		Part:       "snippet,status,contentDetails",
		MaxResults: int64Ptr(1),
	})
	if err != nil {
		return previewPlaylist{}, mapReadError(err)
	}
	obj := unwrapResponseData(res.Data)
	items := decodeJSONObjectSlice(obj, "items", "playlists")
	if len(items) == 0 {
		return previewPlaylist{}, sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("Playlist %q was not found or could not be read.", playlistID),
			"Verify playlist_id using youtube_list_playlists.",
		)
	}
	item := items[0]
	if err := requireExactID("playlist", playlistID, firstJSONString(item, "id"), "Verify playlist_id using youtube_list_playlists."); err != nil {
		return previewPlaylist{}, err
	}
	snippet := decodeJSONObject(item["snippet"])
	status := decodeJSONObject(item["status"])
	contentDetails := decodeJSONObject(item["contentDetails"])

	rawSnippet := map[string]any{}
	if len(item["snippet"]) > 0 {
		_ = json.Unmarshal(item["snippet"], &rawSnippet)
	}
	rawStatus := map[string]any{}
	if len(item["status"]) > 0 {
		_ = json.Unmarshal(item["status"], &rawStatus)
	}
	return previewPlaylist{
		ID:            playlistID,
		ChannelID:     firstJSONString(snippet, "channelId", "channel_id"),
		ChannelTitle:  firstJSONString(snippet, "channelTitle", "channel_title"),
		Title:         firstJSONString(snippet, "title"),
		Description:   firstJSONString(snippet, "description"),
		PrivacyStatus: firstJSONString(status, "privacyStatus", "privacy_status"),
		ItemCount:     firstJSONInt64Ptr(contentDetails, "itemCount", "item_count"),
		RawSnippet:    rawSnippet,
		RawStatus:     rawStatus,
	}, nil
}

// fetchCommentForPreview retrieves a comment (top-level thread or reply) by ID
// and verifies that the returned ID matches commentID.
func fetchCommentForPreview(ctx context.Context, cli *youtube.Client, commentID string) (previewComment, error) {
	// Try top-level comment thread first so totalReplyCount is available.
	res, _, err := cli.ListCommentThreads(ctx, youtube.ListCommentThreadsParams{
		ID:         commentID,
		Part:       "snippet",
		TextFormat: "plainText",
	})
	if err == nil {
		obj := unwrapResponseData(res.Data)
		items := decodeJSONObjectSlice(obj, "items", "comments")
		if len(items) > 0 {
			item := items[0]
			snippet := decodeJSONObject(item["snippet"])
			topLevel := decodeJSONObject(snippet["topLevelComment"])
			topSnippet := decodeJSONObject(topLevel["snippet"])
			returnedID := firstJSONString(topLevel, "id")
			if returnedID == "" {
				returnedID = firstJSONString(item, "id")
			}
			if returnedID == commentID {
				return previewComment{
					ID:              commentID,
					VideoID:         firstJSONString(snippet, "videoId", "video_id"),
					Author:          firstJSONString(topSnippet, "authorDisplayName", "author_display_name"),
					Text:            firstJSONString(topSnippet, "textOriginal", "textDisplay", "text"),
					IsTopLevel:      true,
					TotalReplyCount: firstJSONInt64Ptr(snippet, "totalReplyCount", "total_reply_count"),
				}, nil
			}
		}
	}

	// Fall back to direct comment lookup (handles reply comments).
	replyRes, _, replyErr := cli.ListCommentReplies(ctx, youtube.ListCommentRepliesParams{
		ID:         commentID,
		Part:       "snippet",
		TextFormat: "plainText",
	})
	if replyErr != nil {
		return previewComment{}, mapReadError(replyErr)
	}
	obj := unwrapResponseData(replyRes.Data)
	items := decodeJSONObjectSlice(obj, "items", "comments")
	if len(items) == 0 {
		return previewComment{}, sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("Comment %q was not found or could not be read.", commentID),
			"Verify comment_id using youtube_list_comments or youtube_list_comment_replies.",
		)
	}
	item := items[0]
	if err := requireExactID("comment", commentID, firstJSONString(item, "id"), "Verify comment_id using youtube_list_comments."); err != nil {
		return previewComment{}, err
	}
	snippet := decodeJSONObject(item["snippet"])
	return previewComment{
		ID:         commentID,
		VideoID:    firstJSONString(snippet, "videoId", "video_id"),
		ParentID:   firstJSONString(snippet, "parentId", "parent_id"),
		Author:     firstJSONString(snippet, "authorDisplayName", "author_display_name"),
		Text:       firstJSONString(snippet, "textOriginal", "textDisplay", "text"),
		IsTopLevel: firstJSONString(snippet, "parentId", "parent_id") == "",
	}, nil
}

// formatQuotedList formats a slice of strings one by one in quotes for previews.
func formatQuotedList(items []string) string {
	if len(items) == 0 {
		return "(none)"
	}
	quoted := make([]string, 0, len(items))
	for _, it := range items {
		quoted = append(quoted, sdkmcp.QuotePreviewLabel(it))
	}
	return strings.Join(quoted, ", ")
}

// appendUncontrolledVideoFieldsNotice lists current values of video settings
// that videos.update may reset when omitted and cannot be sent through this
// tool, asking the user to check YouTube Studio after confirming.
func appendUncontrolledVideoFieldsNotice(b *strings.Builder, details map[string]any, vid previewVideo) {
	var lines []string
	atRisk := map[string]any{}

	if vid.License != "" && vid.License != "youtube" {
		lines = append(lines, fmt.Sprintf("license: %s (default if omitted: youtube)", vid.License))
		atRisk["license"] = vid.License
	}
	if vid.Embeddable != nil && *vid.Embeddable {
		lines = append(lines, "embeddable: true (default if omitted: false)")
		atRisk["embeddable"] = true
	}
	if vid.PublicStatsViewable != nil && *vid.PublicStatsViewable {
		lines = append(lines, "publicStatsViewable: true (default if omitted: false)")
		atRisk["public_stats_viewable"] = true
	}
	if vid.DefaultAudioLanguage != "" && vid.DefaultAudioLanguage != "en-US" {
		lines = append(lines, fmt.Sprintf("defaultAudioLanguage: %s (default if omitted: en-US)", vid.DefaultAudioLanguage))
		atRisk["default_audio_language"] = vid.DefaultAudioLanguage
	}
	if vid.PublishAt != "" {
		lines = append(lines, fmt.Sprintf("publishAt: %s", vid.PublishAt))
		atRisk["publish_at"] = vid.PublishAt
	}

	if len(lines) > 0 {
		details["uncontrolled_fields"] = atRisk
		b.WriteString("Settings that may be reset or affected by videos.update (current values):\n")
		for _, line := range lines {
			fmt.Fprintf(b, "- %s\n", line)
		}
	}
	b.WriteString("Note: This tool cannot send license, embeddable, publicStatsViewable, defaultAudioLanguage, or publishAt through the underlying update call. Check these settings in YouTube Studio after confirming.")
}

// boolPtrEqual reports whether two optional booleans represent the same value.
func boolPtrEqual(a, b *bool) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// boolPtrValue returns the underlying boolean value or nil when unset.
func boolPtrValue(p *bool) any {
	if p == nil {
		return nil
	}
	return *p
}

// detectUnrequestedVideoChanges compares video state before and after an update
// and returns every field that changed without being requested.
func detectUnrequestedVideoChanges(before, after previewVideo, requested map[string]bool) []map[string]any {
	changes := make([]map[string]any, 0)
	type stringField struct {
		name          string
		before, after string
	}
	for _, f := range []stringField{
		{"title", before.Title, after.Title},
		{"description", before.Description, after.Description},
		{"category_id", before.CategoryID, after.CategoryID},
		{"privacy_status", before.PrivacyStatus, after.PrivacyStatus},
		{"license", before.License, after.License},
		{"default_audio_language", before.DefaultAudioLanguage, after.DefaultAudioLanguage},
		{"publish_at", before.PublishAt, after.PublishAt},
	} {
		if !requested[f.name] && f.before != f.after {
			changes = append(changes, map[string]any{
				"field":  f.name,
				"before": f.before,
				"after":  f.after,
			})
		}
	}
	if !requested["tags"] && !slices.Equal(before.Tags, after.Tags) {
		beforeTags := slices.Clone(before.Tags)
		if beforeTags == nil {
			beforeTags = []string{}
		}
		afterTags := slices.Clone(after.Tags)
		if afterTags == nil {
			afterTags = []string{}
		}
		changes = append(changes, map[string]any{
			"field":  "tags",
			"before": beforeTags,
			"after":  afterTags,
		})
	}
	type boolField struct {
		name          string
		before, after *bool
	}
	for _, f := range []boolField{
		{"embeddable", before.Embeddable, after.Embeddable},
		{"public_stats_viewable", before.PublicStatsViewable, after.PublicStatsViewable},
	} {
		if !boolPtrEqual(f.before, f.after) {
			changes = append(changes, map[string]any{
				"field":  f.name,
				"before": boolPtrValue(f.before),
				"after":  boolPtrValue(f.after),
			})
		}
	}
	return changes
}

// attachPostUpdateVideoCheck re-reads the updated video and records any
// unrequested field changes in out. A failed re-read adds a warning without
// turning a completed update into an error.
func attachPostUpdateVideoCheck(ctx context.Context, cli *youtube.Client, before previewVideo, requested map[string]bool, out map[string]any) {
	after, err := fetchVideoForPreview(ctx, cli, before.ID)
	if err != nil {
		out["post_update_check"] = "failed"
		out["post_update_check_warning"] = "Could not re-read the video after update; check YouTube Studio to verify whether any unrequested settings changed."
		return
	}
	changes := detectUnrequestedVideoChanges(before, after, requested)
	out["post_update_check"] = "ok"
	out["unrequested_changes"] = changes
	if len(changes) > 0 {
		out["warning"] = "One or more unrequested video settings changed after the update; review and restore them in YouTube Studio if needed."
	}
}
