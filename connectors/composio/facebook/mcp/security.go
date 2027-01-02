package facebookmcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/connectors/composio"
	facebook "github.com/promovaweb/go-sdk/connectors/composio/facebook"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// Limits enforced across Facebook read operations and error sanitization.
const (
	// defaultListLimit is the default page size for Facebook list tools.
	defaultListLimit = 20
	// maxListLimit is the maximum page size accepted by standard list tools.
	maxListLimit = 50
	// maxMessengerLimit is the maximum page size accepted by Messenger conversation/message tools.
	maxMessengerLimit = 25
	// maxErrorTextLen caps sanitized upstream error messages.
	maxErrorTextLen = 280
)

// reMultiNewline collapses three or more consecutive newlines into two.
var reMultiNewline = regexp.MustCompile(`\n{3,}`)

// reGraphMention matches Facebook Graph API @[ID] mention syntax in posts and comments.
var reGraphMention = regexp.MustCompile(`@\[([0-9A-Za-z._-]+)\]`)

// formatScheduleDisplay formats a Unix UTC timestamp with RFC3339, weekday, and UTC timezone.
func formatScheduleDisplay(unixSec int64) string {
	t := time.Unix(unixSec, 0).UTC()
	return fmt.Sprintf("%s (%s, UTC)", t.Format(time.RFC3339), t.Weekday().String()[:3])
}

// extractGraphMentions returns unique Facebook @[ID] mention tokens found in text.
func extractGraphMentions(text string) []string {
	matches := reGraphMention.FindAllString(text, -1)
	if len(matches) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(matches))
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		if _, ok := seen[m]; ok {
			continue
		}
		seen[m] = struct{}{}
		out = append(out, m)
	}
	return out
}

// formatMentionWarning returns a prominent warning line when text contains
// Facebook @[ID] mentions that trigger notifications, or empty string otherwise.
func formatMentionWarning(text string) string {
	mentions := extractGraphMentions(text)
	if len(mentions) == 0 {
		return ""
	}
	return fmt.Sprintf("\nWARNING: Text contains Facebook @mentions that will notify: %s", strings.Join(mentions, ", "))
}

// reProviderSecret matches Meta access tokens and common bare provider secrets.
var reProviderSecret = regexp.MustCompile(`\b(?:EAA[A-Za-z0-9]{16,}|sk-(?:proj-|live-|test-)?[A-Za-z0-9_\-]{16,}|gh[pousr]_[A-Za-z0-9_]{20,}|xox[baprs]-[A-Za-z0-9\-]{10,}|AKIA[0-9A-Z]{16})\b`)

// maskSecrets masks sensitive credentials, Meta access tokens, and API keys.
func maskSecrets(s string) string {
	if s == "" {
		return ""
	}
	masked := sdkmcp.MaskSensitiveText(s)
	return reProviderSecret.ReplaceAllString(masked, "[REDACTED]")
}

// resolveAccount extracts the optional "account" argument and resolves the
// caller's registered Facebook account from reg.
func resolveAccount(reg *AccountRegistry, call sdkmcp.ToolCall) (resolvedAccount, error) {
	alias, err := call.String("account")
	if err != nil {
		return resolvedAccount{}, err
	}
	return reg.Resolve(call.Identity.Subject, alias)
}

// verifyConnectedAccountOwnership confirms server-side that
// bc.connectedAccountID belongs to bc.userID and targets the facebook toolkit.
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
		if item.Toolkit != nil && strings.TrimSpace(item.Toolkit.Slug) != "" && !strings.EqualFold(strings.TrimSpace(item.Toolkit.Slug), facebookToolkitSlug) {
			return sdkmcp.NewToolError(
				"forbidden",
				fmt.Sprintf("Connected account %q is not a Facebook connection.", bc.connectedAccountID),
				"Register a Composio connected account for the facebook toolkit.",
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

// resolveAccountAndVerify resolves the caller's Facebook account and verifies
// server-side ownership of the Composio connected account before any call.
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
// between 1 and maxLimit, falling back to defaultListLimit (capped by maxLimit).
func resolveBoundedLimit(call sdkmcp.ToolCall, maxLimit int) (int, error) {
	ptr, err := call.IntPtr("limit")
	if err != nil {
		return 0, err
	}
	if ptr == nil {
		if defaultListLimit > maxLimit {
			return maxLimit, nil
		}
		return defaultListLimit, nil
	}
	val := *ptr
	if val < 1 || val > maxLimit {
		return 0, sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter %q must be between 1 and %d (got %d).", "limit", maxLimit, val),
			fmt.Sprintf("Pass a limit between 1 and %d.", maxLimit),
		)
	}
	return val, nil
}

// validateIdentifier rejects empty, whitespace-containing, control-character,
// or path/query-traversal identifiers before they are sent to upstream APIs.
func validateIdentifier(field, raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter %q is required.", field),
			fmt.Sprintf("Provide a valid %s.", field),
		)
	}
	if strings.Contains(trimmed, "..") || strings.ContainsAny(trimmed, "/\\?# \t\r\n") {
		return "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter %q contains disallowed characters.", field),
			fmt.Sprintf("Provide a clean %s without spaces, slashes, query markers, or line breaks.", field),
		)
	}
	for _, r := range trimmed {
		if r < 0x20 || r == 0x7f {
			return "", sdkmcp.NewToolError(
				"invalid_argument",
				fmt.Sprintf("Parameter %q contains control characters.", field),
				fmt.Sprintf("Provide a valid %s.", field),
			)
		}
	}
	return trimmed, nil
}

// validateOptionalIdentifier validates an optional identifier when non-empty.
func validateOptionalIdentifier(field, raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", nil
	}
	return validateIdentifier(field, raw)
}

// stripInvisibleRunes strips zero-width and bidirectional override runes from s
// and reports how many were removed.
func stripInvisibleRunes(s string) (string, int) {
	var b strings.Builder
	b.Grow(len(s))
	removed := 0
	for _, r := range s {
		switch {
		case r == '\u200B' || r == '\u200C' || r == '\u200D' || r == '\u2060' || r == '\uFEFF':
			removed++
		case (r >= '\u202A' && r <= '\u202E') || (r >= '\u2066' && r <= '\u2069'):
			removed++
		default:
			b.WriteRune(r)
		}
	}
	return b.String(), removed
}

// normalizeMultilineText normalizes line endings and trims excessive blank lines.
func normalizeMultilineText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
	}
	joined := strings.Join(lines, "\n")
	joined = reMultiNewline.ReplaceAllString(joined, "\n\n")
	return strings.TrimSpace(joined)
}

// sanitizeExternalText strips invisible Unicode characters, normalizes line
// breaks, and masks sensitive secrets in untrusted external text.
func sanitizeExternalText(raw string) (string, int) {
	if raw == "" {
		return "", 0
	}
	clean, removed := stripInvisibleRunes(raw)
	clean = normalizeMultilineText(clean)
	clean = maskSecrets(clean)
	return clean, removed
}

// untrustedField sanitizes value, masks secrets, and wraps it with
// sdkmcp.Untrusted when non-empty.
func untrustedField(source, value string) (*sdkmcp.UntrustedText, int) {
	clean, removed := sanitizeExternalText(value)
	if strings.TrimSpace(clean) == "" {
		return nil, removed
	}
	u := sdkmcp.Untrusted(source, clean)
	return &u, removed
}

// sanitizeErrorText masks sensitive tokens and caps length for error messages.
func sanitizeErrorText(s string) string {
	if s == "" {
		return ""
	}
	masked := maskSecrets(s)
	if len(masked) > maxErrorTextLen {
		return masked[:maxErrorTextLen] + "..."
	}
	return masked
}

// mapReadError translates Facebook and Composio SDK errors from read
// operations into safe ToolErrors without leaking secrets or Page tokens.
func mapReadError(err error) error {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	var provErr *facebook.ProviderError
	if errors.As(err, &provErr) {
		switch provErr.Status {
		case http.StatusNotFound:
			return sdkmcp.NewToolError(
				"not_found",
				"The requested Facebook resource was not found.",
				"Verify the Page, post, comment, or conversation identifier.",
			)
		case http.StatusForbidden:
			return sdkmcp.NewToolError(
				"forbidden",
				"The connected Facebook account does not have permission for this resource.",
				"Check the Facebook Page permissions on the Composio connected account.",
			)
		case http.StatusTooManyRequests:
			return &sdkmcp.ToolError{
				Code:      "rate_limited",
				Message:   "Facebook Graph API rate limit reached.",
				Hint:      "Wait briefly and try again.",
				Retryable: true,
			}
		default:
			if provErr.Status >= 500 {
				return &sdkmcp.ToolError{
					Code:      "upstream_unavailable",
					Message:   fmt.Sprintf("Facebook Graph API returned HTTP %d.", provErr.Status),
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
			fmt.Sprintf("Facebook tool execution failed: %s", sanitizeErrorText(execErr.Message)),
			"Verify the request parameters and Facebook connection status.",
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
		Message:   "Failed to reach Facebook through Composio.",
		Hint:      "Check network connectivity and retry.",
		Retryable: true,
	}
}

// mustSchema marshals a JSON Schema map into json.RawMessage.
func mustSchema(schema map[string]any) json.RawMessage {
	b, err := json.Marshal(schema)
	if err != nil {
		panic(fmt.Sprintf("facebookmcp: invalid tool input schema: %v", err))
	}
	return b
}

// unwrapToolData returns data directly when it is already a JSON object/array,
// or unquotes it when the Composio API returned JSON serialized inside a JSON
// string.
func unwrapToolData(data json.RawMessage) json.RawMessage {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil
	}
	if trimmed[0] == '"' {
		var inner string
		if err := json.Unmarshal(trimmed, &inner); err == nil {
			innerBytes := bytes.TrimSpace([]byte(inner))
			if len(innerBytes) > 0 && (innerBytes[0] == '{' || innerBytes[0] == '[') {
				return json.RawMessage(innerBytes)
			}
		}
	}
	return trimmed
}

// decodeJSONObject unmarshals a JSON object (including JSON-encoded object
// strings) into a map[string]json.RawMessage.
func decodeJSONObject(raw json.RawMessage) map[string]json.RawMessage {
	unwrapped := unwrapToolData(raw)
	if len(unwrapped) == 0 || bytes.Equal(unwrapped, []byte("null")) {
		return nil
	}
	var m map[string]json.RawMessage
	if json.Unmarshal(unwrapped, &m) != nil {
		return nil
	}
	return m
}

// responseObjects unwraps raw JSON into the top-level object and common nested
// envelope objects ("response_data", "data", "result") when they are objects.
func responseObjects(raw json.RawMessage) []map[string]json.RawMessage {
	root := decodeJSONObject(raw)
	if len(root) == 0 {
		return nil
	}
	objs := []map[string]json.RawMessage{root}
	for _, key := range []string{"response_data", "data", "result"} {
		childRaw, ok := root[key]
		if !ok {
			continue
		}
		if child := decodeJSONObject(childRaw); len(child) > 0 {
			objs = append(objs, child)
		}
	}
	return objs
}

// firstJSONString returns the first non-empty trimmed string value among keys
// across objs.
func firstJSONString(objs []map[string]json.RawMessage, keys ...string) string {
	for _, obj := range objs {
		for _, k := range keys {
			raw, ok := obj[k]
			if !ok {
				continue
			}
			var s string
			if json.Unmarshal(raw, &s) == nil && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}

// firstJSONInt64Ptr returns a pointer to the first integer value found under
// keys across objs, or nil when absent/unparseable (never defaulting unknown
// totals to zero).
func firstJSONInt64Ptr(objs []map[string]json.RawMessage, keys ...string) *int64 {
	for _, obj := range objs {
		for _, k := range keys {
			raw, ok := obj[k]
			if !ok {
				continue
			}
			trimmed := bytes.TrimSpace(raw)
			if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
				continue
			}
			var n int64
			if json.Unmarshal(trimmed, &n) == nil {
				return &n
			}
			var s string
			if json.Unmarshal(trimmed, &s) == nil {
				if parsed, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64); err == nil {
					return &parsed
				}
			}
		}
	}
	return nil
}

// firstJSONBoolPtr returns a pointer to the first boolean value found under
// keys across objs, or nil when absent.
func firstJSONBoolPtr(objs []map[string]json.RawMessage, keys ...string) *bool {
	for _, obj := range objs {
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
	}
	return nil
}

// firstJSONArray returns the first JSON array found under keys across objs,
// plus whether any key matched as a JSON array.
func firstJSONArray(objs []map[string]json.RawMessage, keys ...string) ([]json.RawMessage, bool) {
	for _, obj := range objs {
		for _, k := range keys {
			raw, ok := obj[k]
			if !ok {
				continue
			}
			unwrapped := unwrapToolData(raw)
			if len(unwrapped) == 0 || unwrapped[0] != '[' {
				continue
			}
			var list []json.RawMessage
			if json.Unmarshal(unwrapped, &list) == nil {
				return list, true
			}
		}
	}
	return nil, false
}

// extractPagingInfo extracts Facebook Graph paging cursors and next-page
// signal from response objects.
func extractPagingInfo(objs []map[string]json.RawMessage) (nextCursor string, hasNext bool) {
	for _, obj := range objs {
		pRaw, ok := obj["paging"]
		if !ok {
			continue
		}
		pObj := decodeJSONObject(pRaw)
		if pObj == nil {
			continue
		}
		if nextURL := firstJSONString([]map[string]json.RawMessage{pObj}, "next"); nextURL != "" {
			hasNext = true
		}
		if cRaw, ok := pObj["cursors"]; ok {
			if cObj := decodeJSONObject(cRaw); cObj != nil {
				if after := firstJSONString([]map[string]json.RawMessage{cObj}, "after"); after != "" {
					nextCursor = after
				}
			}
		}
	}
	if nextCursor == "" {
		nextCursor = firstJSONString(objs, "next_cursor", "nextCursor", "next_page_token")
	}
	if nextCursor != "" {
		hasNext = true
	}
	return nextCursor, hasNext
}

// extractTotalCount returns an explicit total count from Graph summary/total
// fields when present, or nil when unknown (never defaulting to zero).
func extractTotalCount(objs []map[string]json.RawMessage) *int64 {
	if total := firstJSONInt64Ptr(objs, "total_count", "totalCount", "total"); total != nil {
		return total
	}
	for _, obj := range objs {
		sRaw, ok := obj["summary"]
		if !ok {
			continue
		}
		if sObj := decodeJSONObject(sRaw); sObj != nil {
			if total := firstJSONInt64Ptr([]map[string]json.RawMessage{sObj}, "total_count", "totalCount", "total"); total != nil {
				return total
			}
		}
	}
	return nil
}

// computeListComplete reports whether a paginated list response contains the
// entire result set. It is true only when starting from the first page (empty
// requestedCursor), no next page is signaled, hasMore is not true, when an
// explicit total is known itemCount is at least *total, and when total is
// absent a full page (limit > 0 && itemCount >= limit) is treated as incomplete.
func computeListComplete(requestedCursor string, hasNext bool, hasMore *bool, total *int64, itemCount, limit int) bool {
	if strings.TrimSpace(requestedCursor) != "" {
		return false
	}
	if hasNext {
		return false
	}
	if hasMore != nil && *hasMore {
		return false
	}
	if total != nil {
		return int64(itemCount) >= *total
	}
	if limit > 0 && itemCount >= limit {
		return false
	}
	return true
}

// verifyReturnedID checks that returnedID is non-empty and equals expectedID,
// returning a not_found ToolError otherwise.
func verifyReturnedID(resource, expectedID, returnedID, hint string) error {
	if strings.TrimSpace(returnedID) == "" {
		return sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("Facebook returned an empty %s ID instead of requested %q.", resource, expectedID),
			hint,
		)
	}
	if returnedID != expectedID {
		return sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("Facebook returned %s ID %q instead of requested %q.", resource, returnedID, expectedID),
			hint,
		)
	}
	return nil
}

// formatAuthorObject extracts a Facebook "from" user/page object with name
// wrapped as Untrusted.
func formatAuthorObject(raw json.RawMessage) (map[string]any, int) {
	obj := decodeJSONObject(raw)
	if obj == nil {
		return nil, 0
	}
	objs := []map[string]json.RawMessage{obj}
	out := map[string]any{}
	hidden := 0
	if id := firstJSONString(objs, "id"); id != "" {
		out["id"] = id
	}
	if u, h := untrustedField("facebook_author_name", firstJSONString(objs, "name")); u != nil {
		out["name"] = u
		hidden += h
	}
	if len(out) == 0 {
		return nil, hidden
	}
	return out, hidden
}

// mapWriteError translates Facebook and Composio SDK errors from write,
// publish, Messenger send, or delete operations into either uncertain_outcome
// (network, timeout, 5xx, unreadable response, uncertain publish/comment/send)
// or a sanitized 4xx/execution rejection without leaking secrets.
func mapWriteError(err error, checkTool string) error {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	hint := fmt.Sprintf("Inspect the current Page state with %s before retrying; do not repeat blindly.", checkTool)
	if errors.Is(err, facebook.ErrPublishResultUncertain) ||
		errors.Is(err, facebook.ErrCommentResultUncertain) ||
		errors.Is(err, facebook.ErrMessageResultUncertain) ||
		errors.Is(err, composio.ErrWriteResponseUnreadable) {
		return &sdkmcp.ToolError{
			Code:      "uncertain_outcome",
			Message:   "The operation completed without a confirmable identifier; it may already have taken effect.",
			Hint:      hint,
			Retryable: false,
		}
	}
	var provErr *facebook.ProviderError
	if errors.As(err, &provErr) {
		if provErr.Status >= 500 || provErr.Status == 0 {
			return &sdkmcp.ToolError{
				Code:      "uncertain_outcome",
				Message:   fmt.Sprintf("Facebook Graph API returned an indeterminate failure (status %d); the action may already have taken effect.", provErr.Status),
				Hint:      hint,
				Retryable: false,
			}
		}
		return sdkmcp.UpstreamRejectionError(provErr.Status, provErr.Code, sanitizeErrorText(provErr.Message))
	}
	var execErr *composio.ToolExecutionError
	if errors.As(err, &execErr) {
		return sdkmcp.NewToolError(
			"upstream_rejected",
			fmt.Sprintf("Facebook tool execution failed: %s", sanitizeErrorText(execErr.Message)),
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
	return sdkmcp.UpstreamRejectionError(apiErr.StatusCode, apiErr.Code, sanitizeErrorText(apiErr.Message))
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

// validateScheduleTime parses a Unix timestamp (seconds) or RFC3339 timestamp
// and enforces Meta's scheduling window (10 minutes to 6 months ahead of now).
func validateScheduleTime(raw string, now time.Time) (int64, string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return 0, "", sdkmcp.NewToolError(
			"invalid_argument",
			"Parameter \"scheduled_publish_time\" is required.",
			"Provide a future UTC timestamp (RFC3339 or Unix seconds) between 10 minutes and 6 months from now.",
		)
	}
	var ts time.Time
	if unixSec, err := strconv.ParseInt(trimmed, 10, 64); err == nil {
		ts = time.Unix(unixSec, 0).UTC()
	} else if parsed, pErr := time.Parse(time.RFC3339, trimmed); pErr == nil {
		ts = parsed.UTC()
	} else {
		return 0, "", sdkmcp.NewToolError(
			"invalid_argument",
			"Parameter \"scheduled_publish_time\" must be a valid RFC3339 timestamp or Unix seconds.",
			"Provide a UTC timestamp such as 2027-01-15T15:00:00Z.",
		)
	}
	minTime := now.UTC().Add(10 * time.Minute)
	maxTime := now.UTC().AddDate(0, 6, 0)
	if ts.Before(minTime) || ts.After(maxTime) {
		return 0, "", sdkmcp.NewToolError(
			"invalid_argument",
			"Parameter \"scheduled_publish_time\" is outside Meta's accepted scheduling window (10 minutes to 6 months ahead).",
			"Choose a publish time between 10 minutes and 6 months in the future.",
		)
	}
	return ts.Unix(), ts.Format(time.RFC3339), nil
}

// validatePublicHTTPSURL validates that rawURL is a clean https:// URL without
// embedded credentials.
func validatePublicHTTPSURL(field, rawURL string) (string, error) {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter %q is required.", field),
			fmt.Sprintf("Provide a valid https:// URL for %s.", field),
		)
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Host == "" || strings.ToLower(u.Scheme) != "https" || u.User != nil {
		return "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter %q must be a valid https:// URL without credentials.", field),
			fmt.Sprintf("Provide a clean public https:// URL for %s.", field),
		)
	}
	return trimmed, nil
}

// fetchPageNameForPreview fetches a Facebook Page by ID, verifies the returned
// ID matches pageID, and returns its sanitized display name.
func fetchPageNameForPreview(ctx context.Context, cli *facebook.Client, pageID string) (string, error) {
	res, _, err := cli.GetPageDetails(ctx, facebook.GetPageDetailsParams{
		PageID: pageID,
		Fields: "id,name",
	})
	if err != nil {
		return "", mapReadError(err)
	}
	objs := responseObjects(res.Data)
	if len(objs) == 0 {
		return "", sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("Page %q returned an unrecognized payload.", pageID),
			"Verify page_id using facebook_list_pages.",
		)
	}
	returnedID := firstJSONString(objs, "id", "page_id")
	if err := verifyReturnedID("Page", pageID, returnedID, "Verify page_id using facebook_list_pages."); err != nil {
		return "", err
	}
	name, _ := sanitizeExternalText(firstJSONString(objs, "name"))
	if name == "" {
		return "", sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("Page %q response omitted Page name.", pageID),
			"Verify page_id using facebook_list_pages.",
		)
	}
	return name, nil
}

// previewPostInfo holds verified current post data for confirmation previews.
type previewPostInfo struct {
	// PostID is the verified Facebook post ID.
	PostID string
	// Message is the sanitized current post text.
	Message string
	// HasMessageField reports whether the API payload included a message or story field.
	HasMessageField bool
	// Author is the sanitized author display name.
	Author string
	// AuthorID is the author/page ID from the "from" object when present.
	AuthorID string
	// IsPublished reports whether the post is published when known.
	IsPublished *bool
	// IsHidden reports whether the post is hidden when known.
	IsHidden *bool
	// ScheduledTime is the current scheduled Unix timestamp when present.
	ScheduledTime *int64
	// AttachmentSummary describes attached media (photo, video, link, attachment) when present.
	AttachmentSummary string
	// CommentCount is the known comment count when reported.
	CommentCount *int64
}

// hasAnyKey reports whether any object in objs defines at least one of keys.
func hasAnyKey(objs []map[string]json.RawMessage, keys ...string) bool {
	for _, obj := range objs {
		for _, k := range keys {
			if _, ok := obj[k]; ok {
				return true
			}
		}
	}
	return false
}

// extractAttachmentSummary describes media attachments (photo, video, link, etc.)
// found on a Facebook post or comment payload.
func extractAttachmentSummary(objs []map[string]json.RawMessage) string {
	var parts []string
	seen := map[string]struct{}{}
	addKind := func(raw string) {
		k := strings.ToLower(strings.TrimSpace(raw))
		if k == "" || k == "status" {
			return
		}
		if _, ok := seen[k]; ok {
			return
		}
		seen[k] = struct{}{}
		parts = append(parts, k)
	}
	for _, obj := range objs {
		if attRaw, ok := obj["attachments"]; ok {
			items, _ := firstJSONArray(responseObjects(attRaw), "data")
			for _, item := range items {
				if aObj := decodeJSONObject(item); aObj != nil {
					aObjs := []map[string]json.RawMessage{aObj}
					kind := firstJSONString(aObjs, "media_type", "type")
					if kind == "" {
						kind = "attachment"
					}
					addKind(kind)
				}
			}
		}
		if attRaw, ok := obj["attachment"]; ok {
			if aObj := decodeJSONObject(attRaw); aObj != nil {
				aObjs := []map[string]json.RawMessage{aObj}
				kind := firstJSONString(aObjs, "media_type", "type")
				if kind == "" {
					kind = "attachment"
				}
				addKind(kind)
			}
		}
		if firstJSONString([]map[string]json.RawMessage{obj}, "full_picture") != "" {
			addKind("photo")
		}
		addKind(firstJSONString([]map[string]json.RawMessage{obj}, "type"))
	}
	return strings.Join(parts, ", ")
}

// formatContentForPreview formats post or comment text for previews, clearly
// distinguishing unreadable/omitted text from empty text and surfacing media
// attachments whenever present.
func formatContentForPreview(message string, hasMessageField bool, attachmentSummary string) string {
	if message != "" {
		if attachmentSummary != "" {
			return fmt.Sprintf("%s [attachment: %s]", message, attachmentSummary)
		}
		return message
	}
	if attachmentSummary != "" {
		return fmt.Sprintf("(no text; attachment: %s)", attachmentSummary)
	}
	if !hasMessageField {
		return "(text unavailable from API)"
	}
	return "(empty text)"
}

// isNumericID reports whether s consists solely of ASCII digits.
func isNumericID(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// verifyIDBelongsToPage rejects a composite Facebook ID (<pageID>_<itemID>)
// whose numeric Page prefix belongs to a different Page than pageID.
func verifyIDBelongsToPage(resource, targetID, pageID string) error {
	if idx := strings.IndexByte(targetID, '_'); idx > 0 {
		prefix := targetID[:idx]
		if isNumericID(prefix) && prefix != pageID {
			return sdkmcp.NewToolError(
				"forbidden",
				fmt.Sprintf("Facebook %s %q belongs to Page %q, not requested Page %q.", resource, targetID, prefix, pageID),
				"Use the matching page_id that owns this resource.",
			)
		}
	}
	return nil
}

// fetchPostForPreview fetches a post by ID, verifies the returned ID matches,
// and confirms the post belongs to pageID.
func fetchPostForPreview(ctx context.Context, cli *facebook.Client, postID, pageID string) (previewPostInfo, error) {
	if err := verifyIDBelongsToPage("post", postID, pageID); err != nil {
		return previewPostInfo{}, err
	}
	res, _, err := cli.GetPost(ctx, facebook.GetPostParams{
		PostID: postID,
		PageID: pageID,
		Fields: "id,message,story,from,is_published,is_hidden,scheduled_publish_time,type,status_type,full_picture,attachments{media_type,type,title,url},comments.summary(true).limit(0)",
	})
	if err != nil {
		return previewPostInfo{}, mapReadError(err)
	}
	objs := responseObjects(res.Data)
	if len(objs) == 0 {
		return previewPostInfo{}, sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("Post %q returned an unrecognized payload.", postID),
			"Verify post_id using facebook_list_page_posts.",
		)
	}
	returnedID := firstJSONString(objs, "id", "post_id")
	if err := verifyReturnedID("post", postID, returnedID, "Verify post_id using facebook_list_page_posts."); err != nil {
		return previewPostInfo{}, err
	}
	hasMsgField := hasAnyKey(objs, "message", "story")
	msg, _ := sanitizeExternalText(firstJSONString(objs, "message", "story"))
	var author, authorID string
	var commentCount *int64
	for _, obj := range objs {
		if fromRaw, ok := obj["from"]; ok && author == "" && authorID == "" {
			if fObj := decodeJSONObject(fromRaw); fObj != nil {
				fObjs := []map[string]json.RawMessage{fObj}
				author, _ = sanitizeExternalText(firstJSONString(fObjs, "name"))
				authorID = firstJSONString(fObjs, "id")
			}
		}
		if cRaw, ok := obj["comments"]; ok && commentCount == nil {
			commentCount = extractTotalCount(responseObjects(cRaw))
		}
	}
	if authorID != "" && authorID != pageID {
		return previewPostInfo{}, sdkmcp.NewToolError(
			"forbidden",
			fmt.Sprintf("Facebook post %q is owned by %q, not requested Page %q.", postID, authorID, pageID),
			"Use the matching page_id that owns this post.",
		)
	}
	return previewPostInfo{
		PostID:            returnedID,
		Message:           msg,
		HasMessageField:   hasMsgField,
		Author:            author,
		AuthorID:          authorID,
		IsPublished:       firstJSONBoolPtr(objs, "is_published"),
		IsHidden:          firstJSONBoolPtr(objs, "is_hidden"),
		ScheduledTime:     firstJSONInt64Ptr(objs, "scheduled_publish_time"),
		AttachmentSummary: extractAttachmentSummary(objs),
		CommentCount:      commentCount,
	}, nil
}

// previewCommentInfo holds verified current comment data for confirmation previews.
type previewCommentInfo struct {
	// CommentID is the verified Facebook comment ID.
	CommentID string
	// Message is the sanitized current comment text.
	Message string
	// HasMessageField reports whether the API payload included a message field.
	HasMessageField bool
	// Author is the sanitized author display name.
	Author string
	// AuthorID is the comment author's ID from the "from" object when present.
	AuthorID string
	// ObjectID is the parent post/object ID when reported.
	ObjectID string
	// IsHidden reports whether the comment is currently hidden when known.
	IsHidden *bool
	// AttachmentSummary describes attached media on the comment when present.
	AttachmentSummary string
	// ReplyCount is the number of replies when reported.
	ReplyCount *int64
}

// fetchCommentForPreview fetches a comment by ID, verifies the returned ID
// matches, and confirms the parent object belongs to pageID when reported.
func fetchCommentForPreview(ctx context.Context, cli *facebook.Client, commentID, pageID string) (previewCommentInfo, error) {
	res, _, err := cli.GetComment(ctx, facebook.GetCommentParams{
		CommentID: commentID,
		PageID:    pageID,
		Fields:    "id,message,from,is_hidden,comment_count,object{id},attachment{media_type,type,title,url}",
	})
	if err != nil {
		return previewCommentInfo{}, mapReadError(err)
	}
	objs := responseObjects(res.Data)
	if len(objs) == 0 {
		return previewCommentInfo{}, sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("Comment %q returned an unrecognized payload.", commentID),
			"Verify comment_id using facebook_list_comments.",
		)
	}
	returnedID := firstJSONString(objs, "id", "comment_id")
	if err := verifyReturnedID("comment", commentID, returnedID, "Verify comment_id using facebook_list_comments."); err != nil {
		return previewCommentInfo{}, err
	}
	hasMsgField := hasAnyKey(objs, "message")
	msg, _ := sanitizeExternalText(firstJSONString(objs, "message"))
	var author, authorID, objectID string
	for _, obj := range objs {
		if fromRaw, ok := obj["from"]; ok && author == "" && authorID == "" {
			if fObj := decodeJSONObject(fromRaw); fObj != nil {
				fObjs := []map[string]json.RawMessage{fObj}
				author, _ = sanitizeExternalText(firstJSONString(fObjs, "name"))
				authorID = firstJSONString(fObjs, "id")
			}
		}
		if objRaw, ok := obj["object"]; ok && objectID == "" {
			if oObj := decodeJSONObject(objRaw); oObj != nil {
				objectID = firstJSONString([]map[string]json.RawMessage{oObj}, "id")
			}
		}
	}
	if objectID != "" {
		if err := verifyIDBelongsToPage("comment target post", objectID, pageID); err != nil {
			return previewCommentInfo{}, err
		}
	}
	return previewCommentInfo{
		CommentID:         returnedID,
		Message:           msg,
		HasMessageField:   hasMsgField,
		Author:            author,
		AuthorID:          authorID,
		ObjectID:          objectID,
		IsHidden:          firstJSONBoolPtr(objs, "is_hidden"),
		AttachmentSummary: extractAttachmentSummary(objs),
		ReplyCount:        firstJSONInt64Ptr(objs, "comment_count"),
	}, nil
}

// fetchCommentTargetForPreview resolves objectID as either a post or a comment
// owned by pageID so create_comment can show target author and content.
func fetchCommentTargetForPreview(ctx context.Context, cli *facebook.Client, objectID, pageID string) (kind, author, content string, err error) {
	postInfo, postErr := fetchPostForPreview(ctx, cli, objectID, pageID)
	if postErr == nil {
		a := postInfo.Author
		if a == "" {
			a = "(unknown)"
		}
		return "post", a, formatContentForPreview(postInfo.Message, postInfo.HasMessageField, postInfo.AttachmentSummary), nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(postErr, &toolErr) && toolErr.Code == "forbidden" {
		return "", "", "", postErr
	}
	cInfo, cErr := fetchCommentForPreview(ctx, cli, objectID, pageID)
	if cErr == nil {
		a := cInfo.Author
		if a == "" {
			a = "(unknown)"
		}
		return "comment", a, formatContentForPreview(cInfo.Message, cInfo.HasMessageField, cInfo.AttachmentSummary), nil
	}
	if errors.As(cErr, &toolErr) && toolErr.Code == "forbidden" {
		return "", "", "", cErr
	}
	return "", "", "", sdkmcp.NewToolError(
		"not_found",
		fmt.Sprintf("Target post or comment %q could not be read on Page %q.", objectID, pageID),
		"Verify object_id using facebook_list_page_posts or facebook_list_comments before commenting.",
	)
}

// resolveRecipientName searches recent Page Messenger conversations to resolve
// recipientID to a human display name, refusing if no name can be resolved.
func resolveRecipientName(ctx context.Context, cli *facebook.Client, pageID, recipientID string) (string, error) {
	lim := int64(maxMessengerLimit)
	res, _, err := cli.GetPageConversations(ctx, facebook.GetPageConversationsParams{
		PageID: pageID,
		Fields: "id,participants",
		Limit:  &lim,
	})
	if err != nil {
		return "", mapReadError(err)
	}
	objs := responseObjects(res.Data)
	rawConvs, _ := firstJSONArray(objs, "conversations", "data", "items")
	for _, rc := range rawConvs {
		cObj := decodeJSONObject(rc)
		if cObj == nil {
			continue
		}
		pRaw, ok := cObj["participants"]
		if !ok {
			continue
		}
		rawParts, _ := firstJSONArray(responseObjects(pRaw), "data")
		for _, rp := range rawParts {
			pObj := decodeJSONObject(rp)
			if pObj == nil {
				continue
			}
			pObjs := []map[string]json.RawMessage{pObj}
			if firstJSONString(pObjs, "id") == recipientID {
				name, _ := sanitizeExternalText(firstJSONString(pObjs, "name"))
				if name != "" {
					return name, nil
				}
			}
		}
	}
	return "", sdkmcp.NewToolError(
		"not_found",
		fmt.Sprintf("Recipient %q was not found with a display name in Page %q Messenger conversations.", recipientID, pageID),
		"Verify recipient_id using facebook_list_conversations before sending a Messenger message.",
	)
}

// verifyWriteSuccessOrID checks a Facebook Graph API mutation response
// (update_post, reschedule_post, update_comment, delete_post, delete_comment).
// Graph API typically returns {"success": true} without an id field:
//   - success == true -> confirmed
//   - success == false -> upstream_rejected
//   - no success flag, matching expectedID -> confirmed
//   - neither -> non-retryable uncertain_outcome
func verifyWriteSuccessOrID(raw json.RawMessage, expectedID, checkTool string, idKeys ...string) error {
	objs := responseObjects(raw)
	if okPtr := firstJSONBoolPtr(objs, "success"); okPtr != nil {
		if *okPtr {
			return nil
		}
		return sdkmcp.NewToolError(
			"upstream_rejected",
			"Facebook Graph API reported success=false for this mutation.",
			fmt.Sprintf("Inspect the current Page state with %s before retrying.", checkTool),
		)
	}
	returnedID := firstJSONString(objs, idKeys...)
	if returnedID != "" && (expectedID == "" || returnedID == expectedID) {
		return nil
	}
	return &sdkmcp.ToolError{
		Code:      "uncertain_outcome",
		Message:   fmt.Sprintf("Facebook returned neither success=true nor matching ID %q; the action may already have taken effect.", expectedID),
		Hint:      fmt.Sprintf("Inspect the current Page state with %s before retrying; do not repeat blindly.", checkTool),
		Retryable: false,
	}
}

// verifyWriteReturnedID checks that a create/publish/send response returned a
// non-empty created resource ID, returning non-retryable uncertain_outcome
// otherwise.
func verifyWriteReturnedID(raw json.RawMessage, checkTool string, keys ...string) (string, error) {
	objs := responseObjects(raw)
	returnedID := firstJSONString(objs, keys...)
	if returnedID == "" {
		return "", &sdkmcp.ToolError{
			Code:      "uncertain_outcome",
			Message:   "Facebook returned an empty resource ID; the action may already have taken effect.",
			Hint:      fmt.Sprintf("Inspect the current Page state with %s before retrying; do not repeat blindly.", checkTool),
			Retryable: false,
		}
	}
	return returnedID, nil
}
