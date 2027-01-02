package tiktokmcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	tiktok "github.com/promovaweb/go-sdk/connectors/composio/tiktok"
)

const (
	// maxListVideosCount is TikTok's maximum videos per list/query request.
	maxListVideosCount = 20
	// maxCollabListItems caps collaboration list responses.
	maxCollabListItems = 100
	// maxErrorTextLen caps sanitized upstream error messages.
	maxErrorTextLen = 280
	// untrustedSource identifies external TikTok content in UntrustedText wrappers.
	untrustedSource = "tiktok"
)

// mustSchema marshals a static JSON Schema map into json.RawMessage.
func mustSchema(schema map[string]any) json.RawMessage {
	data, err := json.Marshal(schema)
	if err != nil {
		panic(fmt.Sprintf("tiktokmcp: invalid schema: %v", err))
	}
	return data
}

// untrustedText masks sensitive tokens in raw and wraps non-empty text in
// sdkmcp.Untrusted.
func untrustedText(raw string) *sdkmcp.UntrustedText {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	u := sdkmcp.Untrusted(untrustedSource, sdkmcp.MaskSensitiveText(raw))
	return &u
}

// resolveAccount extracts the optional "account" argument and resolves the
// caller's registered TikTok account from reg.
func resolveAccount(reg *AccountRegistry, call sdkmcp.ToolCall) (resolvedAccount, error) {
	alias, err := call.String("account")
	if err != nil {
		return resolvedAccount{}, err
	}
	return reg.Resolve(call.Identity.Subject, alias)
}

// verifyConnectedAccountOwnership confirms server-side that
// bc.connectedAccountID belongs to bc.userID and targets the tiktok toolkit.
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
		slug := ""
		if item.Toolkit != nil {
			slug = strings.TrimSpace(item.Toolkit.Slug)
		}
		if !strings.EqualFold(slug, tiktokToolkitSlug) {
			return sdkmcp.NewToolError(
				"forbidden",
				fmt.Sprintf("Connected account %q is not a TikTok connection.", bc.connectedAccountID),
				"Register a Composio connected account for the tiktok toolkit.",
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

// resolveAccountAndVerify resolves the caller's TikTok account and verifies
// server-side ownership of the Composio connected account before any TikTok call.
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

// validatePlainID rejects empty IDs, whitespace, control characters, path
// separators, query/fragment delimiters, percent-encoding, and traversal.
func validatePlainID(field, raw string) (string, error) {
	id := strings.TrimSpace(raw)
	if id == "" {
		return "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter %q is required.", field),
			fmt.Sprintf("Provide a valid %s identifier.", field),
		)
	}
	if strings.Contains(id, "..") {
		return "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter %q contains forbidden characters.", field),
			fmt.Sprintf("Provide a plain %s identifier.", field),
		)
	}
	for _, r := range id {
		if r == '/' || r == '\\' || r == '?' || r == '#' || r == '%' || unicode.IsSpace(r) || unicode.IsControl(r) {
			return "", sdkmcp.NewToolError(
				"invalid_argument",
				fmt.Sprintf("Parameter %q contains forbidden characters.", field),
				fmt.Sprintf("Provide a plain %s identifier.", field),
			)
		}
	}
	return id, nil
}

// validateDigitsID ensures raw is a positive base-10 integer string without
// rounding through float64.
func validateDigitsID(field, raw string) (string, error) {
	id, err := validatePlainID(field, raw)
	if err != nil {
		return "", err
	}
	for _, r := range id {
		if r < '0' || r > '9' {
			return "", sdkmcp.NewToolError(
				"invalid_argument",
				fmt.Sprintf("Parameter %q must be a numeric ID string.", field),
				fmt.Sprintf("Pass %s as an exact decimal string.", field),
			)
		}
	}
	return id, nil
}

// validateTikTokURL verifies that raw is an HTTPS URL targeting tiktok.com or
// a subdomain of tiktok.com without userinfo.
func validateTikTokURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", sdkmcp.NewToolError("invalid_argument", `Parameter "url" is required.`, "Provide a public https://www.tiktok.com/... URL.")
	}
	u, err := url.Parse(trimmed)
	if err != nil || !strings.EqualFold(u.Scheme, "https") || u.Host == "" || u.User != nil {
		return "", sdkmcp.NewToolError("invalid_argument", `Parameter "url" must be a valid https://tiktok.com URL without credentials.`, "Provide a public https://www.tiktok.com/... URL.")
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if host != "tiktok.com" && !strings.HasSuffix(host, ".tiktok.com") {
		return "", sdkmcp.NewToolError("invalid_argument", fmt.Sprintf("URL host %q is not a tiktok.com domain.", host), "Provide a public URL on tiktok.com.")
	}
	return trimmed, nil
}

// sanitizeUpstreamMessage redacts credentials and caps upstream error length.
func sanitizeUpstreamMessage(msg string) string {
	cleaned := strings.TrimSpace(sdkmcp.MaskSensitiveText(msg))
	cleaned = strings.ReplaceAll(cleaned, "\r", " ")
	cleaned = strings.ReplaceAll(cleaned, "\n", " ")
	if len(cleaned) <= maxErrorTextLen {
		return cleaned
	}
	cut := maxErrorTextLen
	for cut > 0 && !utf8.RuneStart(cleaned[cut]) {
		cut--
	}
	return cleaned[:cut] + "..."
}

// mapReadError translates TikTok and Composio SDK errors from read operations
// into safe ToolErrors without leaking secrets.
func mapReadError(err error) error {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	var provErr *tiktok.ProviderError
	if errors.As(err, &provErr) {
		switch provErr.Status {
		case http.StatusNotFound:
			return sdkmcp.NewToolError("not_found", "The requested TikTok resource was not found.", "Verify the identifier and retry.")
		case http.StatusForbidden:
			return sdkmcp.NewToolError("forbidden", "The connected TikTok account does not have permission for this operation.", "Check the TikTok OAuth scopes on the Composio connected account.")
		case http.StatusTooManyRequests:
			return &sdkmcp.ToolError{Code: "rate_limited", Message: "TikTok API rate limit reached.", Hint: "Wait briefly and try again.", Retryable: true}
		default:
			if provErr.Status >= 500 {
				return &sdkmcp.ToolError{Code: "upstream_unavailable", Message: fmt.Sprintf("TikTok API returned HTTP %d.", provErr.Status), Hint: "Retry after a short delay.", Retryable: true}
			}
			return sdkmcp.UpstreamRejectionError(provErr.Status, provErr.Code, sanitizeUpstreamMessage(provErr.Message))
		}
	}
	var execErr *composio.ToolExecutionError
	if errors.As(err, &execErr) {
		return sdkmcp.NewToolError("upstream_rejected", fmt.Sprintf("TikTok tool execution failed: %s", sanitizeUpstreamMessage(execErr.Message)), "Verify the request parameters and TikTok connection status.")
	}
	var apiErr *composio.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.StatusCode {
		case http.StatusUnauthorized:
			return sdkmcp.NewToolError("unauthorized", "Composio rejected the API key for this account.", "Check the registered COMPOSIO_API_KEY and retry.")
		case http.StatusForbidden:
			return sdkmcp.NewToolError("forbidden", "This Composio API key does not have permission for the requested resource.", "Verify the project permissions for this account.")
		case http.StatusNotFound:
			return sdkmcp.NewToolError("not_found", "The requested resource was not found.", "Verify the account and resource identifiers.")
		case http.StatusTooManyRequests:
			return &sdkmcp.ToolError{Code: "rate_limited", Message: "Composio rate limit reached.", Hint: "Wait briefly and try again.", Retryable: true}
		default:
			if apiErr.StatusCode >= 500 {
				return &sdkmcp.ToolError{Code: "upstream_unavailable", Message: fmt.Sprintf("Composio returned HTTP %d.", apiErr.StatusCode), Hint: "Retry after a short delay.", Retryable: true}
			}
			return sdkmcp.UpstreamRejectionError(apiErr.StatusCode, apiErr.Code, sanitizeUpstreamMessage(apiErr.Message))
		}
	}
	return &sdkmcp.ToolError{Code: "upstream_error", Message: "Failed to reach TikTok through Composio.", Hint: "Check network connectivity and retry.", Retryable: true}
}

// decodeJSONObject parses raw JSON into a map using json.Number so large 64-bit
// TikTok IDs never lose precision through float64.
func decodeJSONObject(raw json.RawMessage) map[string]any {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) || trimmed[0] != '{' {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		return nil
	}
	return m
}

// unwrapDataObject unwraps common Composio/TikTok envelopes ("data",
// "response_data", "user") into the inner JSON object.
func unwrapDataObject(raw json.RawMessage, extraKeys ...string) map[string]any {
	obj := decodeJSONObject(raw)
	if obj == nil {
		return nil
	}
	keys := append([]string{"response_data", "data"}, extraKeys...)
	for _, k := range keys {
		if sub, ok := obj[k].(map[string]any); ok {
			obj = sub
		}
	}
	return obj
}

// stringField extracts a string or exact json.Number string from obj.
func stringField(obj map[string]any, keys ...string) string {
	for _, k := range keys {
		v, ok := obj[k]
		if !ok || v == nil {
			continue
		}
		switch typed := v.(type) {
		case string:
			if typed != "" {
				return typed
			}
		case json.Number:
			if typed.String() != "" {
				return typed.String()
			}
		}
	}
	return ""
}

// boolField extracts a boolean pointer from obj when present.
func boolField(obj map[string]any, keys ...string) *bool {
	for _, k := range keys {
		if b, ok := obj[k].(bool); ok {
			return &b
		}
	}
	return nil
}

// int64Field extracts an int64 pointer from obj when present.
func int64Field(obj map[string]any, keys ...string) *int64 {
	for _, k := range keys {
		v, ok := obj[k]
		if !ok || v == nil {
			continue
		}
		if num, ok := v.(json.Number); ok {
			if n, err := num.Int64(); err == nil {
				return &n
			}
		}
	}
	return nil
}

// stringSliceField extracts a string slice from obj.
func stringSliceField(obj map[string]any, keys ...string) []string {
	for _, k := range keys {
		arr, ok := obj[k].([]any)
		if !ok {
			continue
		}
		out := make([]string, 0, len(arr))
		for _, elem := range arr {
			if s, ok := elem.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return []string{}
}

// mapSliceField extracts a slice of JSON objects from obj.
func mapSliceField(obj map[string]any, keys ...string) []map[string]any {
	for _, k := range keys {
		arr, ok := obj[k].([]any)
		if !ok {
			continue
		}
		out := make([]map[string]any, 0, len(arr))
		for _, elem := range arr {
			if m, ok := elem.(map[string]any); ok {
				out = append(out, m)
			}
		}
		return out
	}
	return []map[string]any{}
}

// formatVideoObject sanitizes one TikTok video JSON object, preserving ID as an
// exact string and wrapping external text fields as Untrusted.
func formatVideoObject(obj map[string]any) map[string]any {
	out := map[string]any{
		"id":            stringField(obj, "id", "video_id"),
		"create_time":   int64Field(obj, "create_time"),
		"duration":      int64Field(obj, "duration"),
		"view_count":    int64Field(obj, "view_count"),
		"like_count":    int64Field(obj, "like_count"),
		"comment_count": int64Field(obj, "comment_count"),
		"share_count":   int64Field(obj, "share_count"),
	}
	if u := untrustedText(stringField(obj, "title")); u != nil {
		out["title"] = u
	}
	if u := untrustedText(stringField(obj, "video_description", "description")); u != nil {
		out["description"] = u
	}
	if u := untrustedText(stringField(obj, "share_url")); u != nil {
		out["share_url"] = u
	}
	if u := untrustedText(stringField(obj, "cover_image_url")); u != nil {
		out["cover_image_url"] = u
	}
	return out
}

// accountDisplayName returns a human-readable account label including alias.
func accountDisplayName(acc resolvedAccount) string {
	label := strings.TrimSpace(acc.Label)
	if label != "" && label != acc.Alias {
		return fmt.Sprintf("%s (%s)", sanitizePreviewLine(label), acc.Alias)
	}
	return acc.Alias
}

// sanitizePreviewLine collapses newlines and masks sensitive tokens so
// user-supplied text cannot forge additional lines in confirmation previews.
func sanitizePreviewLine(raw string) string {
	cleaned := sdkmcp.MaskSensitiveText(raw)
	cleaned = strings.ReplaceAll(cleaned, "\r\n", " ")
	cleaned = strings.ReplaceAll(cleaned, "\r", " ")
	cleaned = strings.ReplaceAll(cleaned, "\n", " ")
	return strings.TrimSpace(cleaned)
}

// formatPreviewTextBody renders a user-supplied caption, title, or description
// with sdkmcp.FormatPreviewBody so line breaks are preserved while forged
// confirmation headers remain impossible. When sdkmcp.MaskSensitiveText masks
// any credential-like segment, masked is true and the returned block includes
// an explicit notice stating that the original text will still be sent.
func formatPreviewTextBody(label, raw string) (block, displayText string, masked bool) {
	if raw == "" {
		return "", "", false
	}
	displayText = sdkmcp.MaskSensitiveText(raw)
	masked = displayText != raw
	block = sdkmcp.FormatPreviewBody(label, displayText)
	if masked {
		block += fmt.Sprintf("\nWARNING (%s): A credential-like segment was masked in this preview; the original unmodified text will be sent to TikTok.", label)
	}
	return block, displayText, masked
}

// utf16Len returns the length of s in UTF-16 code units, matching TikTok limits.
func utf16Len(s string) int {
	return len(utf16.Encode([]rune(s)))
}

// validateTextLimit enforces TikTok's documented UTF-16 character limit.
func validateTextLimit(field, raw string, maxUnits int) error {
	if n := utf16Len(raw); n > maxUnits {
		return sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter %q exceeds TikTok's limit of %d UTF-16 characters (got %d).", field, maxUnits, n),
			fmt.Sprintf("Shorten %s to at most %d UTF-16 characters.", field, maxUnits),
		)
	}
	return nil
}

// validateMediaHTTPSURL validates that raw is an HTTPS media URL without
// credentials, whitespace, or control characters (never a local file path).
func validateMediaHTTPSURL(field, raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", sdkmcp.NewToolError("invalid_argument", fmt.Sprintf("Parameter %q is required.", field), fmt.Sprintf("Provide a publicly accessible https:// URL for %s.", field))
	}
	for _, r := range trimmed {
		if unicode.IsControl(r) || unicode.IsSpace(r) {
			return "", sdkmcp.NewToolError("invalid_argument", fmt.Sprintf("Parameter %q contains invalid whitespace or control characters.", field), fmt.Sprintf("Provide a valid https:// URL for %s.", field))
		}
	}
	u, err := url.Parse(trimmed)
	if err != nil || !strings.EqualFold(u.Scheme, "https") || u.Host == "" || u.User != nil {
		return "", sdkmcp.NewToolError("invalid_argument", fmt.Sprintf("Parameter %q must be a public https:// URL without credentials (local file paths are not allowed).", field), fmt.Sprintf("Provide an https:// URL on a TikTok-verified domain for %s.", field))
	}
	return trimmed, nil
}

// validatePrivacyLevel checks that raw is one of TikTok's four Content Posting
// API privacy level values.
func validatePrivacyLevel(raw string) (string, error) {
	level := strings.TrimSpace(raw)
	switch level {
	case tiktok.PrivacyPublicToEveryone,
		tiktok.PrivacyMutualFollowFriends,
		tiktok.PrivacyFollowerOfCreator,
		tiktok.PrivacySelfOnly:
		return level, nil
	default:
		return "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf(`Parameter "privacy_level" must be one of %s, %s, %s, or %s.`,
				tiktok.PrivacyPublicToEveryone,
				tiktok.PrivacyMutualFollowFriends,
				tiktok.PrivacyFollowerOfCreator,
				tiktok.PrivacySelfOnly,
			),
			"Call tiktok_query_creator_info to inspect allowed privacy levels for this account.",
		)
	}
}

// creatorGateInfo holds the verified creator rules consulted before publishing.
type creatorGateInfo struct {
	// creatorUsername is the sanitized creator handle when reported.
	creatorUsername string
	// creatorNickname is the sanitized creator nickname when reported.
	creatorNickname string
	// allowedPrivacy lists privacy levels currently accepted by TikTok for this account.
	allowedPrivacy []string
}

// verifyCreatorPrivacyGate queries TIKTOK_QUERY_CREATOR_INFO and rejects any
// privacy level not permitted for the connected account (including non-SELF_ONLY
// requests on unaudited apps).
func verifyCreatorPrivacyGate(ctx context.Context, acc resolvedAccount, requested string) (creatorGateInfo, error) {
	res, _, err := acc.Client.tiktok.QueryCreatorInfo(ctx, tiktok.QueryCreatorInfoParams{})
	if err != nil {
		return creatorGateInfo{}, mapReadError(err)
	}
	obj := unwrapDataObject(res.Data)
	if obj == nil {
		return creatorGateInfo{}, sdkmcp.NewToolError("upstream_error", "TikTok creator info response was empty or invalid.", "Retry after checking account status.")
	}
	allowed := stringSliceField(obj, "privacy_level_options")
	if len(allowed) == 0 {
		return creatorGateInfo{}, sdkmcp.NewToolError("upstream_error", "TikTok creator info did not return privacy_level_options.", "Retry after checking account permissions.")
	}
	info := creatorGateInfo{
		creatorUsername: sanitizePreviewLine(stringField(obj, "creator_username")),
		creatorNickname: sanitizePreviewLine(stringField(obj, "creator_nickname")),
		allowedPrivacy:  allowed,
	}
	for _, opt := range allowed {
		if strings.TrimSpace(opt) == requested {
			return info, nil
		}
	}
	if len(allowed) == 1 && strings.TrimSpace(allowed[0]) == tiktok.PrivacySelfOnly {
		return creatorGateInfo{}, sdkmcp.NewToolError(
			"forbidden",
			fmt.Sprintf("Privacy level %q is not allowed: this TikTok app is restricted to SELF_ONLY until audited.", requested),
			"Use privacy_level=SELF_ONLY or upload as an inbox draft instead.",
		)
	}
	return creatorGateInfo{}, sdkmcp.NewToolError(
		"invalid_argument",
		fmt.Sprintf("Privacy level %q is not permitted by this creator account (allowed: %s).", requested, strings.Join(allowed, ", ")),
		"Choose one of the privacy levels returned by tiktok_query_creator_info.",
	)
}

// boolVal dereferences an optional *bool, defaulting to false.
func boolVal(p *bool) bool {
	if p == nil {
		return false
	}
	return *p
}

// onOff formats an optional *bool as "ON" or "OFF" for human previews.
func onOff(p *bool) string {
	if boolVal(p) {
		return "ON"
	}
	return "OFF"
}

// mapWriteError translates SDK/API errors from write, publish, or destructive
// operations, mapping ambiguous failures (network, 5xx, unreadable or missing
// confirmation fields) to uncertain_outcome so callers check state before retrying.
func mapWriteError(err error, checkHint string) error {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	if errors.Is(err, composio.ErrWriteResponseUnreadable) ||
		errors.Is(err, tiktok.ErrMissingResultField) ||
		errors.Is(err, tiktok.ErrUnrecognizedResponse) {
		return sdkmcp.UncertainOutcomeError(err, 0, checkHint)
	}
	if errors.Is(err, tiktok.ErrPrivacyLevelNotAllowed) {
		return sdkmcp.NewToolError("forbidden", "Requested privacy level is not allowed for this TikTok account.", "Call tiktok_query_creator_info to check allowed privacy levels.")
	}
	if errors.Is(err, tiktok.ErrInvalidPrivacyLevel) || errors.Is(err, tiktok.ErrInvalidPhotoMode) {
		return sdkmcp.NewToolError("invalid_argument", sanitizeUpstreamMessage(err.Error()), "Verify the parameters and retry.")
	}
	var provErr *tiktok.ProviderError
	if errors.As(err, &provErr) {
		switch provErr.Status {
		case http.StatusNotFound:
			return sdkmcp.NewToolError("not_found", "The requested TikTok resource was not found.", "Verify the identifier and retry.")
		case http.StatusForbidden:
			return sdkmcp.NewToolError("forbidden", "The connected TikTok account does not have permission for this operation.", "Check the TikTok OAuth scopes on the Composio connected account.")
		case http.StatusTooManyRequests:
			return &sdkmcp.ToolError{Code: "rate_limited", Message: "TikTok API rate limit reached.", Hint: "Wait briefly and try again.", Retryable: true}
		default:
			if provErr.Status >= 500 {
				return sdkmcp.UncertainOutcomeError(err, provErr.Status, checkHint)
			}
			return sdkmcp.UpstreamRejectionError(provErr.Status, provErr.Code, sanitizeUpstreamMessage(provErr.Message))
		}
	}
	var execErr *composio.ToolExecutionError
	if errors.As(err, &execErr) {
		return sdkmcp.NewToolError("upstream_rejected", fmt.Sprintf("TikTok tool execution failed: %s", sanitizeUpstreamMessage(execErr.Message)), "Verify the request parameters and TikTok connection status.")
	}
	var apiErr *composio.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.StatusCode {
		case http.StatusUnauthorized:
			return sdkmcp.NewToolError("unauthorized", "Composio rejected the API key for this account.", "Check the registered COMPOSIO_API_KEY and retry.")
		case http.StatusForbidden:
			return sdkmcp.NewToolError("forbidden", "This Composio API key does not have permission for the requested resource.", "Verify the project permissions for this account.")
		case http.StatusNotFound:
			return sdkmcp.NewToolError("not_found", "The requested resource was not found.", "Verify the account and resource identifiers.")
		case http.StatusTooManyRequests:
			return &sdkmcp.ToolError{Code: "rate_limited", Message: "Composio rate limit reached.", Hint: "Wait briefly and try again.", Retryable: true}
		default:
			if apiErr.StatusCode >= 500 {
				return sdkmcp.UncertainOutcomeError(err, apiErr.StatusCode, checkHint)
			}
			return sdkmcp.UpstreamRejectionError(apiErr.StatusCode, apiErr.Code, sanitizeUpstreamMessage(apiErr.Message))
		}
	}
	return sdkmcp.UncertainOutcomeError(err, 0, checkHint)
}

// verifyConfirmedWriteObject validates the payload of a cancel, respond, or
// leave mutation after Composio returned successful: true. In Composio, an
// empty or null data payload with successful: true is valid confirmation; any
// unreadable non-empty payload, explicit negative flag, FAILED/ERROR status,
// or mismatched identifier returns uncertain_outcome.
func verifyConfirmedWriteObject(raw json.RawMessage, idKey, expectedID, checkHint string) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) || bytes.Equal(trimmed, []byte("{}")) {
		return nil
	}
	obj := unwrapDataObject(trimmed)
	if obj == nil {
		return sdkmcp.UncertainOutcomeError(errors.New("unreadable confirmation response"), 0, checkHint)
	}
	for _, flagKey := range []string{"canceled", "cancelled", "left", "success", "ok", "confirmed"} {
		if b := boolField(obj, flagKey); b != nil && !*b {
			return sdkmcp.UncertainOutcomeError(fmt.Errorf("provider returned %s=false", flagKey), 0, checkHint)
		}
	}
	status := strings.ToUpper(strings.TrimSpace(stringField(obj, "status")))
	if status == "FAILED" || status == "ERROR" {
		return sdkmcp.UncertainOutcomeError(fmt.Errorf("provider returned status %s", status), 0, checkHint)
	}
	if idKey != "" && expectedID != "" {
		if retID := stringField(obj, idKey, "id"); retID != "" && retID != expectedID {
			return sdkmcp.UncertainOutcomeError(fmt.Errorf("mismatched %s %q", idKey, retID), 0, checkHint)
		}
	}
	return nil
}
