package linkedinmcp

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
	"unicode/utf8"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	linkedin "github.com/promovaweb/go-sdk/connectors/composio/linkedin"
)

// Limits enforced across LinkedIn read operations and error sanitization.
const (
	// defaultPageCount is the default page size for LinkedIn offset-paginated tools.
	defaultPageCount = 20
	// maxPageCount is the maximum page size accepted by LinkedIn list tools.
	maxPageCount = 50
	// maxErrorTextLen caps sanitized upstream error messages.
	maxErrorTextLen = 280
	// maxPostCommentaryChars is LinkedIn's documented 3000-character limit for post commentary.
	maxPostCommentaryChars = 3000
	// maxCommentChars is LinkedIn's documented 1250-character limit for comments.
	maxCommentChars = 1250
)

// reLinkedInMention matches structured LinkedIn mentions such as
// @[Display Name](urn:li:person:abc) or @[Acme Corp](urn:li:organization:123).
var reLinkedInMention = regexp.MustCompile(`@\[([^\]]+)\]\((urn:li:(?:person|organization):[^\s)]+)\)`)

// rePlainMention matches plain @handle mentions outside email addresses.
var rePlainMention = regexp.MustCompile(`(?:^|[\s(])@([A-Za-z0-9][A-Za-z0-9._-]{1,63})`)

// reMultiNewline collapses three or more consecutive newlines into two.
var reMultiNewline = regexp.MustCompile(`\n{3,}`)

// reProviderSecret matches LinkedIn OAuth tokens and common bare provider secrets.
var reProviderSecret = regexp.MustCompile(`\b(?:AQ[A-Za-z0-9_\-]{18,}|sk-(?:proj-|live-|test-)?[A-Za-z0-9_\-]{16,}|gh[pousr]_[A-Za-z0-9_]{20,}|xox[baprs]-[A-Za-z0-9\-]{10,}|AKIA[0-9A-Z]{16})\b`)

// maskSecrets masks sensitive credentials, LinkedIn tokens, and API keys.
func maskSecrets(s string) string {
	if s == "" {
		return ""
	}
	masked := sdkmcp.MaskSensitiveText(s)
	return reProviderSecret.ReplaceAllString(masked, "[REDACTED]")
}

// resolveAccount extracts the optional "account" argument and resolves the
// caller's registered LinkedIn account from reg.
func resolveAccount(reg *AccountRegistry, call sdkmcp.ToolCall) (resolvedAccount, error) {
	alias, err := call.String("account")
	if err != nil {
		return resolvedAccount{}, err
	}
	return reg.Resolve(call.Identity.Subject, alias)
}

// verifyConnectedAccountOwnership confirms server-side that
// bc.connectedAccountID belongs to bc.userID and targets the linkedin toolkit.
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
		if item.Toolkit != nil && strings.TrimSpace(item.Toolkit.Slug) != "" && !strings.EqualFold(strings.TrimSpace(item.Toolkit.Slug), linkedinToolkitSlug) {
			return sdkmcp.NewToolError(
				sdkmcp.CodePermissionDenied,
				fmt.Sprintf("Connected account %q is not a LinkedIn connection.", bc.connectedAccountID),
				"Register a Composio connected account for the linkedin toolkit.",
			)
		}
		return nil
	}
	return sdkmcp.NewToolError(
		sdkmcp.CodeNotFound,
		fmt.Sprintf("Connected account %q was not found or ownership could not be verified for this user.", bc.connectedAccountID),
		"Check the registered UserID and ConnectedAccountID for this account.",
	)
}

// resolveAccountAndVerify resolves the caller's LinkedIn account and verifies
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

// resolveBoundedCount reads an optional integer "count" parameter bounded
// between 1 and maxPageCount, falling back to defaultPageCount.
func resolveBoundedCount(call sdkmcp.ToolCall) (int64, error) {
	ptr, err := call.IntPtr("count")
	if err != nil {
		return 0, err
	}
	if ptr == nil {
		return defaultPageCount, nil
	}
	val := *ptr
	if val < 1 || val > maxPageCount {
		return 0, sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf("Parameter \"count\" must be between 1 and %d (got %d).", maxPageCount, val),
			fmt.Sprintf("Pass a count between 1 and %d.", maxPageCount),
		)
	}
	return int64(val), nil
}

// resolveNonNegativeStart reads an optional integer "start" offset (>= 0).
func resolveNonNegativeStart(call sdkmcp.ToolCall) (int64, error) {
	ptr, err := call.IntPtr("start")
	if err != nil {
		return 0, err
	}
	if ptr == nil {
		return 0, nil
	}
	if *ptr < 0 {
		return 0, sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf("Parameter \"start\" must be >= 0 (got %d).", *ptr),
			"Pass a non-negative integer offset.",
		)
	}
	return int64(*ptr), nil
}

// validateIdentifier rejects empty, whitespace-containing, control-character,
// or path/query-traversal identifiers/URNs before they are sent upstream.
func validateIdentifier(field, raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf("Parameter %q is required.", field),
			fmt.Sprintf("Provide a valid %s.", field),
		)
	}
	if strings.Contains(trimmed, "..") || strings.ContainsAny(trimmed, "/\\?# \t\r\n") {
		return "", sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf("Parameter %q contains disallowed characters.", field),
			fmt.Sprintf("Provide a clean %s without spaces, slashes, query markers, or line breaks.", field),
		)
	}
	for _, r := range trimmed {
		if r < 0x20 || r == 0x7f {
			return "", sdkmcp.NewToolError(
				sdkmcp.CodeInvalidArguments,
				fmt.Sprintf("Parameter %q contains control characters.", field),
				fmt.Sprintf("Provide a valid %s.", field),
			)
		}
	}
	return trimmed, nil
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

// mapReadError translates LinkedIn and Composio SDK errors from read
// operations into safe ToolErrors without leaking secrets or personal data.
func mapReadError(err error) error {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	var provErr *linkedin.ProviderError
	if errors.As(err, &provErr) {
		switch provErr.Status {
		case http.StatusNotFound:
			return sdkmcp.NewToolError(
				sdkmcp.CodeNotFound,
				"The requested LinkedIn resource was not found.",
				"Verify the URN, organization ID, or post ID.",
			)
		case http.StatusForbidden:
			return sdkmcp.NewToolError(
				sdkmcp.CodePermissionDenied,
				"The connected LinkedIn account does not have permission for this resource.",
				"Check LinkedIn Community Management API scopes on the Composio connected account.",
			)
		case http.StatusTooManyRequests:
			return &sdkmcp.ToolError{
				Code:      sdkmcp.CodeRateLimited,
				Message:   "LinkedIn API rate limit reached.",
				Hint:      "Wait briefly and try again.",
				Retryable: true,
			}
		default:
			if provErr.Status >= 500 {
				return &sdkmcp.ToolError{
					Code:      sdkmcp.CodeUpstreamError,
					Message:   fmt.Sprintf("LinkedIn API returned HTTP %d.", provErr.Status),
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
			sdkmcp.CodeUpstreamRejected,
			fmt.Sprintf("LinkedIn tool execution failed: %s", sanitizeErrorText(execErr.Message)),
			"Verify the request parameters and LinkedIn connection status.",
		)
	}
	var apiErr *composio.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.StatusCode {
		case http.StatusUnauthorized:
			return sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamUnauthorized,
				"Composio rejected the API key for this account.",
				"Check the registered COMPOSIO_API_KEY and retry.",
			)
		case http.StatusForbidden:
			return sdkmcp.NewToolError(
				sdkmcp.CodePermissionDenied,
				"This Composio API key does not have permission for the requested resource.",
				"Verify the project permissions for this account.",
			)
		case http.StatusNotFound:
			return sdkmcp.NewToolError(
				sdkmcp.CodeNotFound,
				"The requested resource was not found.",
				"Verify the account and resource identifiers.",
			)
		case http.StatusTooManyRequests:
			return &sdkmcp.ToolError{
				Code:      sdkmcp.CodeRateLimited,
				Message:   "Composio rate limit reached.",
				Hint:      "Wait briefly and try again.",
				Retryable: true,
			}
		default:
			if apiErr.StatusCode >= 500 {
				return &sdkmcp.ToolError{
					Code:      sdkmcp.CodeUpstreamError,
					Message:   fmt.Sprintf("Composio returned HTTP %d.", apiErr.StatusCode),
					Hint:      "Retry after a short delay.",
					Retryable: true,
				}
			}
			return sdkmcp.UpstreamRejectionError(apiErr.StatusCode, apiErr.Code, sanitizeErrorText(apiErr.Message))
		}
	}
	return &sdkmcp.ToolError{
		Code:      sdkmcp.CodeUpstreamError,
		Message:   "Failed to reach LinkedIn through Composio.",
		Hint:      "Check network connectivity and retry.",
		Retryable: true,
	}
}

// mustSchema marshals a JSON Schema map into json.RawMessage.
func mustSchema(schema map[string]any) json.RawMessage {
	b, err := json.Marshal(schema)
	if err != nil {
		panic(fmt.Sprintf("linkedinmcp: invalid tool input schema: %v", err))
	}
	return b
}

// unwrapToolData returns data directly when it is already a JSON object/array,
// or unquotes it when Composio serialized JSON inside a JSON string.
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

// decodeJSONObject unmarshals a JSON object into map[string]json.RawMessage.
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
// keys across objs, or nil when absent (never defaulting unknown totals to zero).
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

// firstJSONArray returns the first JSON array found under keys across objs.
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

// extractLinkedInPaging extracts total and next-page indicators from LinkedIn
// RestLi paging envelopes (paging.total, paging.links rel=next).
func extractLinkedInPaging(objs []map[string]json.RawMessage) (total *int64, hasNext bool) {
	total = firstJSONInt64Ptr(objs, "total", "totalCount", "total_count")
	for _, obj := range objs {
		pRaw, ok := obj["paging"]
		if !ok {
			continue
		}
		pObj := decodeJSONObject(pRaw)
		if pObj == nil {
			continue
		}
		pObjs := []map[string]json.RawMessage{pObj}
		if total == nil {
			total = firstJSONInt64Ptr(pObjs, "total", "totalCount")
		}
		if links, ok := firstJSONArray(pObjs, "links"); ok {
			for _, rawLink := range links {
				lObj := decodeJSONObject(rawLink)
				if lObj != nil && strings.EqualFold(firstJSONString([]map[string]json.RawMessage{lObj}, "rel"), "next") {
					hasNext = true
				}
			}
		}
	}
	return total, hasNext
}

// computeOffsetListComplete reports whether an offset-paginated LinkedIn list
// contains the entire result set. It is true only when starting at offset 0,
// no next link is signaled, and either total is known and itemCount >= *total
// or total is absent and itemCount < count.
func computeOffsetListComplete(start int64, hasNext bool, total *int64, itemCount int, count int64) bool {
	if start > 0 {
		return false
	}
	if hasNext {
		return false
	}
	if total != nil {
		return int64(itemCount) >= *total
	}
	if count > 0 && int64(itemCount) >= count {
		return false
	}
	return true
}

// verifyReturnedID checks that returnedID is non-empty and matches expectedID
// (accepting exact URN equality or bare ID matching the last URN segment when
// LinkedIn normalizes between bare ID and urn:li:*:ID).
func verifyReturnedID(resource, expectedID, returnedID, hint string) error {
	got := strings.TrimSpace(returnedID)
	want := strings.TrimSpace(expectedID)
	if got == "" {
		return sdkmcp.NewToolError(
			sdkmcp.CodeNotFound,
			fmt.Sprintf("LinkedIn returned an empty %s ID instead of requested %q.", resource, want),
			hint,
		)
	}
	if got == want {
		return nil
	}
	if strings.HasPrefix(got, "urn:li:") && strings.HasSuffix(got, ":"+want) {
		return nil
	}
	if strings.HasPrefix(want, "urn:li:") && strings.HasSuffix(want, ":"+got) {
		return nil
	}
	return sdkmcp.NewToolError(
		sdkmcp.CodeNotFound,
		fmt.Sprintf("LinkedIn returned %s ID %q instead of requested %q.", resource, got, want),
		hint,
	)
}

// formatAccountDisplay formats the account alias and optional label safely for
// confirmation previews, omitting "()" when Label is empty.
func formatAccountDisplay(acc resolvedAccount) string {
	alias := sdkmcp.QuotePreviewLabel(acc.Alias)
	if strings.TrimSpace(acc.Label) == "" {
		return alias
	}
	return fmt.Sprintf("%s (%s)", alias, sdkmcp.QuotePreviewLabel(acc.Label))
}

// validateTextCharLimit checks that text is non-empty and within LinkedIn's
// documented Unicode character (rune) limit.
func validateTextCharLimit(field, text string, maxChars int) error {
	if strings.TrimSpace(text) == "" {
		return sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf("Parameter %q is required.", field),
			fmt.Sprintf("Provide non-empty text (up to %d characters).", maxChars),
		)
	}
	if n := utf8.RuneCountInString(text); n > maxChars {
		return sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf("Parameter %q exceeds LinkedIn's %d-character limit (got %d characters).", field, maxChars, n),
			fmt.Sprintf("Shorten %s to at most %d Unicode characters.", field, maxChars),
		)
	}
	return nil
}

// validatePublicHTTPSURL validates that rawURL is a clean public https:// URL
// without embedded credentials.
func validatePublicHTTPSURL(field, rawURL string) (string, error) {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return "", sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf("Parameter %q is required.", field),
			fmt.Sprintf("Provide a valid https:// URL for %s.", field),
		)
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Host == "" || strings.ToLower(u.Scheme) != "https" || u.User != nil {
		return "", sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf("Parameter %q must be a valid https:// URL without credentials.", field),
			fmt.Sprintf("Provide a clean public https:// URL for %s.", field),
		)
	}
	return trimmed, nil
}

// extractMentions finds LinkedIn structured mentions (@[Name](urn:li:...)) and
// plain @handle mentions in text so confirmation previews state who will be notified.
func extractMentions(text string) []string {
	seen := make(map[string]bool)
	var out []string
	stripped := reLinkedInMention.ReplaceAllStringFunc(text, func(match string) string {
		parts := reLinkedInMention.FindStringSubmatch(match)
		label := fmt.Sprintf("%s (%s)", sdkmcp.QuotePreviewLabel(parts[1]), sdkmcp.QuotePreviewLabel(parts[2]))
		if !seen[label] {
			seen[label] = true
			out = append(out, label)
		}
		return " "
	})
	for _, m := range rePlainMention.FindAllStringSubmatch(stripped, -1) {
		handle := "@" + m[1]
		if !seen[handle] {
			seen[handle] = true
			out = append(out, sdkmcp.QuotePreviewLabel(handle))
		}
	}
	return out
}

// resolveAuthorForPreview validates authorURN (urn:li:person:... or
// urn:li:organization:...) and resolves the publishing person or organization
// by name. For organizations, it verifies via GetCompanyInfo that the connected
// account holds an APPROVED publishing role (ADMINISTRATOR, CONTENT_ADMIN, or
// DIRECT_SPONSORED_CONTENT_POSTER).
func resolveAuthorForPreview(ctx context.Context, acc resolvedAccount, authorURN string) (string, error) {
	switch {
	case strings.HasPrefix(authorURN, "urn:li:organization:"):
		count := int64(maxPageCount)
		res, _, err := acc.Client.li.GetCompanyInfo(ctx, linkedin.GetCompanyInfoParams{
			State: "APPROVED",
			Count: &count,
		})
		if err != nil {
			return "", mapReadError(err)
		}
		objs := responseObjects(res.Data)
		rawItems, _ := firstJSONArray(objs, "elements", "organizations", "items", "data")
		for _, raw := range rawItems {
			obj := decodeJSONObject(raw)
			if obj == nil {
				continue
			}
			oObjs := []map[string]json.RawMessage{obj}
			org := firstJSONString(oObjs, "organization", "organizationalTarget", "urn", "id")
			if org != authorURN {
				continue
			}
			state := strings.ToUpper(firstJSONString(oObjs, "state"))
			if state != "" && state != "APPROVED" {
				continue
			}
			role := strings.ToUpper(firstJSONString(oObjs, "role"))
			switch role {
			case "ADMINISTRATOR", "CONTENT_ADMIN", "DIRECT_SPONSORED_CONTENT_POSTER":
				name, _ := sanitizeExternalText(firstJSONString(oObjs, "name", "localizedName"))
				if name == "" {
					return "", sdkmcp.NewToolError(
						sdkmcp.CodeNotFound,
						fmt.Sprintf("Organization %q response omitted display name.", authorURN),
						"Verify the organization via linkedin_get_company_info.",
					)
				}
				return fmt.Sprintf("Organization %s (%s, role=%s)", sdkmcp.QuotePreviewLabel(name), sdkmcp.QuotePreviewLabel(authorURN), role), nil
			}
		}
		return "", sdkmcp.NewToolError(
			sdkmcp.CodePermissionDenied,
			fmt.Sprintf("Connected account does not hold an APPROVED publishing role (ADMINISTRATOR or CONTENT_ADMIN) for organization %q.", authorURN),
			"Check your organization ACL roles with linkedin_get_company_info.",
		)
	case strings.HasPrefix(authorURN, "urn:li:person:"):
		res, _, err := acc.Client.li.GetMyInfo(ctx, linkedin.GetMyInfoParams{})
		if err != nil {
			return "", mapReadError(err)
		}
		objs := responseObjects(res.Data)
		if len(objs) == 0 {
			return "", sdkmcp.NewToolError(
				sdkmcp.CodeNotFound,
				"Could not read the connected LinkedIn member profile.",
				"Verify the account with linkedin_get_profile.",
			)
		}
		memberID := firstJSONString(objs, "sub", "id", "author_id", "person_urn")
		if err := verifyReturnedID("member", authorURN, memberID, "Use your own member URN from linkedin_get_profile."); err != nil {
			return "", err
		}
		name, _ := sanitizeExternalText(firstJSONString(objs, "name", "localizedFirstName"))
		if name == "" {
			return "", sdkmcp.NewToolError(
				sdkmcp.CodeNotFound,
				"Connected LinkedIn member profile omitted display name.",
				"Verify the account with linkedin_get_profile.",
			)
		}
		return fmt.Sprintf("Member %s (%s)", sdkmcp.QuotePreviewLabel(name), sdkmcp.QuotePreviewLabel(authorURN)), nil
	default:
		return "", sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf("Author URN %q must start with \"urn:li:person:\" or \"urn:li:organization:\".", authorURN),
			"Use a valid LinkedIn person or organization URN.",
		)
	}
}

// previewPostInfo holds verified post details read from GetPostContent.
type previewPostInfo struct {
	// PostURN is the verified post URN.
	PostURN string
	// Author is the post author URN.
	Author string
	// Visibility is the post visibility when present.
	Visibility string
	// Commentary is the sanitized post text.
	Commentary string
	// Comments holds any embedded comment objects returned by GetPostContent.
	Comments []json.RawMessage
}

// fetchPostForPreview reads a LinkedIn post by URN and verifies the returned ID.
func fetchPostForPreview(ctx context.Context, acc resolvedAccount, postURN string) (previewPostInfo, error) {
	res, _, err := acc.Client.li.GetPostContent(ctx, linkedin.GetPostContentParams{
		PostID: postURN,
	})
	if err != nil {
		return previewPostInfo{}, mapReadError(err)
	}
	objs := responseObjects(res.Data)
	if len(objs) == 0 {
		return previewPostInfo{}, sdkmcp.NewToolError(
			sdkmcp.CodeNotFound,
			fmt.Sprintf("Post %q returned an unrecognized payload.", postURN),
			"Verify the LinkedIn post URN.",
		)
	}
	returnedID := firstJSONString(objs, "id", "post_id", "urn")
	if err := verifyReturnedID("post", postURN, returnedID, "Verify the LinkedIn post URN."); err != nil {
		return previewPostInfo{}, err
	}
	commentary, _ := sanitizeExternalText(firstJSONString(objs, "commentary", "text", "message"))
	comments, _ := firstJSONArray(objs, "comments", "elements")
	return previewPostInfo{
		PostURN:    returnedID,
		Author:     firstJSONString(objs, "author"),
		Visibility: firstJSONString(objs, "visibility"),
		Commentary: commentary,
		Comments:   comments,
	}, nil
}

// findCommentInPost searches embedded comments returned by GetPostContent for
// commentID and returns its sanitized author and real text.
func findCommentInPost(comments []json.RawMessage, commentID string) (author, text string, found bool) {
	for _, raw := range comments {
		obj := decodeJSONObject(raw)
		if obj == nil {
			continue
		}
		cObjs := []map[string]json.RawMessage{obj}
		cid := firstJSONString(cObjs, "id", "comment_id", "urn")
		if cid == "" {
			continue
		}
		if verifyReturnedID("comment", commentID, cid, "") != nil {
			continue
		}
		text, _ = sanitizeExternalText(firstJSONString(cObjs, "message", "text", "commentary"))
		if text == "" {
			if msgRaw, ok := obj["message"]; ok {
				if msgObj := decodeJSONObject(msgRaw); msgObj != nil {
					text, _ = sanitizeExternalText(firstJSONString([]map[string]json.RawMessage{msgObj}, "text"))
				}
			}
		}
		if text == "" {
			return "", "", false
		}
		author, _ = sanitizeExternalText(firstJSONString(cObjs, "actorName", "actor_name", "actor"))
		return author, text, true
	}
	return "", "", false
}

// mapWriteError translates LinkedIn and Composio write/delete errors into
// non-retryable uncertain_outcome on network/timeout/5xx/unreadable responses,
// or sanitized upstream rejections on 4xx/execution failures.
func mapWriteError(err error) error {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	const hint = "Inspect LinkedIn with linkedin_get_post before retrying; never repeat blindly to avoid duplicate posts."
	if errors.Is(err, composio.ErrWriteResponseUnreadable) {
		return sdkmcp.UncertainOutcomeError(err, 0, hint)
	}
	var provErr *linkedin.ProviderError
	if errors.As(err, &provErr) {
		if provErr.Status >= 500 || provErr.Status == 0 {
			return sdkmcp.UncertainOutcomeError(err, provErr.Status, hint)
		}
		return sdkmcp.UpstreamRejectionError(provErr.Status, provErr.Code, sanitizeErrorText(provErr.Message))
	}
	var execErr *composio.ToolExecutionError
	if errors.As(err, &execErr) {
		return sdkmcp.NewToolError(
			sdkmcp.CodeUpstreamRejected,
			fmt.Sprintf("LinkedIn tool execution failed: %s", sanitizeErrorText(execErr.Message)),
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

// verifyWriteReturnedID checks that a publish/comment response returned a
// confirmable URN/ID, returning non-retryable uncertain_outcome otherwise.
func verifyWriteReturnedID(raw json.RawMessage, expectedID string, keys ...string) (string, error) {
	objs := responseObjects(raw)
	returnedID := firstJSONString(objs, keys...)
	const hint = "Inspect LinkedIn with linkedin_get_post before retrying; never repeat blindly."
	if returnedID == "" {
		return "", sdkmcp.UncertainOutcomeError(errors.New("linkedinmcp: write response omitted resource URN/ID"), 0, hint)
	}
	if expectedID != "" && verifyReturnedID("resource", expectedID, returnedID, hint) != nil {
		return "", sdkmcp.UncertainOutcomeError(
			fmt.Errorf("linkedinmcp: write response returned mismatched ID %q (expected %q)", returnedID, expectedID),
			0,
			hint,
		)
	}
	return returnedID, nil
}

// verifyDeleteConfirmed checks a permanent deletion payload after Composio has
// confirmed successful:true (non-true or missing successful is already rejected
// as ToolExecutionError by composio-sdk-go). An empty data object ({} or null)
// is valid confirmation; only a mismatched returned ID or an explicit
// deleted/success/ok=false flag returns non-retryable uncertain_outcome.
func verifyDeleteConfirmed(raw json.RawMessage, resource, expectedID string) error {
	hint := fmt.Sprintf("Inspect LinkedIn with linkedin_get_post to verify whether the %s still exists.", resource)
	objs := responseObjects(raw)
	if len(objs) == 0 {
		return nil
	}
	returnedID := firstJSONString(objs, "id", "urn", "post_urn", "comment_id")
	if expectedID != "" && returnedID != "" && verifyReturnedID(resource, expectedID, returnedID, hint) != nil {
		return sdkmcp.UncertainOutcomeError(
			fmt.Errorf("linkedinmcp: delete %s response returned mismatched ID %q", resource, returnedID),
			0,
			hint,
		)
	}
	for _, obj := range objs {
		for _, k := range []string{"deleted", "success", "ok"} {
			if rawVal, ok := obj[k]; ok {
				var b bool
				if json.Unmarshal(rawVal, &b) == nil && !b {
					return sdkmcp.UncertainOutcomeError(fmt.Errorf("linkedinmcp: delete %s returned %s=false", resource, k), 0, hint)
				}
			}
		}
	}
	return nil
}
