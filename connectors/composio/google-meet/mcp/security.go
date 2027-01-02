package meetmcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	meet "github.com/promovaweb/go-sdk/connectors/composio/google-meet"
)

const (
	// defaultListLimit is the default page size for Google Meet list tools.
	defaultListLimit = 20
	// maxListLimit is the maximum page size accepted by list tools.
	maxListLimit = 100
	// maxErrorTextLen caps sanitized upstream error messages.
	maxErrorTextLen = 280
	// untrustedSource identifies Google Meet external data in UntrustedText wrappers.
	untrustedSource = "google_meet"
)

// reEmailAddress redacts email addresses from upstream error strings.
var reEmailAddress = regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`)

// mustSchema encodes a static JSON Schema map into json.RawMessage.
func mustSchema(v map[string]any) json.RawMessage {
	b, _ := json.Marshal(v)
	return json.RawMessage(b)
}

// int64Ptr returns a pointer to v.
func int64Ptr(v int64) *int64 {
	return &v
}

// untrustedText masks sensitive tokens/personal IDs with sdkmcp.MaskSensitiveText
// and wraps the text in an UntrustedText envelope.
func untrustedText(raw string) sdkmcp.UntrustedText {
	return sdkmcp.Untrusted(untrustedSource, sdkmcp.MaskSensitiveText(raw))
}

// resolveAccount extracts the optional "account" argument and resolves the
// caller's registered Google Meet account from reg.
func resolveAccount(reg *AccountRegistry, call sdkmcp.ToolCall) (resolvedAccount, error) {
	alias, err := call.String("account")
	if err != nil {
		return resolvedAccount{}, err
	}
	return reg.Resolve(call.Identity.Subject, alias)
}

// verifyConnectedAccountOwnership confirms server-side that
// bc.connectedAccountID belongs to bc.userID and targets the googlemeet
// toolkit. Responses without an explicit matching user_id are always rejected.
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
		if item.Toolkit != nil && strings.TrimSpace(item.Toolkit.Slug) != "" && !strings.EqualFold(strings.TrimSpace(item.Toolkit.Slug), googleMeetToolkitSlug) {
			return sdkmcp.NewToolError(
				"permission_denied",
				fmt.Sprintf("Connected account %q is not a Google Meet connection.", bc.connectedAccountID),
				"Register a Composio connected account for the googlemeet toolkit.",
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

// resolveAccountAndVerify resolves the caller's Google Meet account and
// verifies server-side ownership of the Composio connected account before any
// Google Meet call.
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
func resolveBoundedLimit(call sdkmcp.ToolCall) (int64, error) {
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
			"invalid_arguments",
			fmt.Sprintf("Parameter \"limit\" must be between 1 and %d (got %d).", maxListLimit, val),
			fmt.Sprintf("Pass a limit between 1 and %d.", maxListLimit),
		)
	}
	return int64(val), nil
}

// isSafeResourceSegment reports whether seg is a non-empty single path segment
// free of path traversal, query/fragment delimiters, percent-encoding,
// whitespace, and control characters.
func isSafeResourceSegment(seg string) bool {
	if seg == "" || seg == "." || seg == ".." || strings.Contains(seg, "..") {
		return false
	}
	for _, r := range seg {
		if r == '/' || r == '\\' || r == '?' || r == '#' || r == '%' || unicode.IsSpace(r) || unicode.IsControl(r) {
			return false
		}
	}
	return true
}

// normalizeResourceName validates raw as either "<prefix><id>" or "<id>" and
// returns the canonical "<prefix><id>" along with the raw "<id>".
func normalizeResourceName(field, raw, prefix string) (string, string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", "", sdkmcp.NewToolError(
			"invalid_arguments",
			fmt.Sprintf("Parameter %q is required.", field),
			fmt.Sprintf("Provide a valid identifier for %s.", field),
		)
	}
	id := strings.TrimPrefix(trimmed, prefix)
	if !isSafeResourceSegment(id) {
		return "", "", sdkmcp.NewToolError(
			"invalid_arguments",
			fmt.Sprintf("Parameter %q has an invalid resource identifier format.", field),
			fmt.Sprintf("Provide a single safe identifier or %s<id>.", prefix),
		)
	}
	return prefix + id, id, nil
}

// validateChildSegmentID validates a single segment ID, optionally stripping a
// leading resource path ending in marker (for example, "/participants/").
func validateChildSegmentID(field, raw, marker string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", sdkmcp.NewToolError(
			"invalid_arguments",
			fmt.Sprintf("Parameter %q is required.", field),
			fmt.Sprintf("Provide a valid identifier for %s.", field),
		)
	}
	id := trimmed
	if idx := strings.LastIndex(trimmed, marker); idx >= 0 {
		id = trimmed[idx+len(marker):]
	}
	if !isSafeResourceSegment(id) {
		return "", sdkmcp.NewToolError(
			"invalid_arguments",
			fmt.Sprintf("Parameter %q has an invalid identifier format.", field),
			fmt.Sprintf("Provide a single safe identifier for %s.", field),
		)
	}
	return id, nil
}

// sanitizeUpstreamMessage redacts credentials, personal identifiers, and email
// addresses from an upstream error message and caps its length.
func sanitizeUpstreamMessage(msg string) string {
	cleaned := strings.TrimSpace(sdkmcp.MaskSensitiveText(msg))
	cleaned = reEmailAddress.ReplaceAllString(cleaned, "[redacted-email]")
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

// mapReadError translates Google Meet and Composio SDK errors from read
// operations into safe ToolErrors without leaking secrets or personal data.
func mapReadError(err error) error {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	var provErr *meet.ProviderError
	if errors.As(err, &provErr) {
		switch provErr.Status {
		case http.StatusNotFound:
			return sdkmcp.NewToolError(
				"not_found",
				"The requested Google Meet resource was not found.",
				"Verify the identifier using the corresponding list tool.",
			)
		case http.StatusForbidden:
			return sdkmcp.NewToolError(
				"permission_denied",
				"The connected Google Meet account does not have permission for this resource (some features such as recordings or Smart Notes require a compatible Google Workspace edition).",
				"Check the Google Workspace edition and OAuth scopes on the Composio connected account.",
			)
		case http.StatusTooManyRequests:
			return &sdkmcp.ToolError{
				Code:      "rate_limited",
				Message:   "Google Meet API rate limit reached.",
				Hint:      "Wait briefly and try again.",
				Retryable: true,
			}
		default:
			if provErr.Status >= 500 {
				return &sdkmcp.ToolError{
					Code:      "upstream_unavailable",
					Message:   fmt.Sprintf("Google Meet API returned HTTP %d.", provErr.Status),
					Hint:      "Retry after a short delay.",
					Retryable: true,
				}
			}
			return sdkmcp.UpstreamRejectionError(provErr.Status, provErr.Code, sanitizeUpstreamMessage(provErr.Message))
		}
	}
	var execErr *composio.ToolExecutionError
	if errors.As(err, &execErr) {
		return sdkmcp.NewToolError(
			"upstream_rejected",
			fmt.Sprintf("Google Meet tool execution failed: %s", sanitizeUpstreamMessage(execErr.Message)),
			"Verify the request parameters and Google Meet connection status.",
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
				"permission_denied",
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
			return sdkmcp.UpstreamRejectionError(apiErr.StatusCode, apiErr.Code, sanitizeUpstreamMessage(apiErr.Message))
		}
	}
	return &sdkmcp.ToolError{
		Code:      "upstream_error",
		Message:   "Failed to reach Google Meet through Composio.",
		Hint:      "Check network connectivity and retry.",
		Retryable: true,
	}
}

// decodeJSONObject unmarshals a JSON object into a map[string]json.RawMessage.
func decodeJSONObject(raw json.RawMessage) map[string]json.RawMessage {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return nil
	}
	var m map[string]json.RawMessage
	if json.Unmarshal([]byte(trimmed), &m) != nil {
		return nil
	}
	return m
}

// unwrapObject decodes raw as a JSON object and unwraps one level of common
// Composio envelope keys when present.
func unwrapObject(raw json.RawMessage, wrapperKeys ...string) map[string]json.RawMessage {
	obj := decodeJSONObject(raw)
	if obj == nil {
		return nil
	}
	for _, k := range wrapperKeys {
		if inner, ok := obj[k]; ok {
			if sub := decodeJSONObject(inner); sub != nil {
				return sub
			}
		}
	}
	return obj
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

// nestedJSONObject returns the first nested JSON object found under keys.
func nestedJSONObject(obj map[string]json.RawMessage, keys ...string) map[string]json.RawMessage {
	for _, k := range keys {
		raw, ok := obj[k]
		if !ok {
			continue
		}
		if sub := decodeJSONObject(raw); sub != nil {
			return sub
		}
	}
	return nil
}

// extractListObjects extracts a slice of JSON objects and nextPageToken from
// a Composio/Google Meet list payload. When raw is not a valid JSON object,
// ok is false.
func extractListObjects(raw json.RawMessage, listKeys ...string) ([]map[string]json.RawMessage, string, bool) {
	root := unwrapObject(raw, "data", "response_data")
	if root == nil {
		return nil, "", false
	}
	nextToken := firstJSONString(root, "nextPageToken", "next_page_token")
	var rawItems []json.RawMessage
	for _, k := range listKeys {
		if arrRaw, ok := root[k]; ok {
			trimmed := strings.TrimSpace(string(arrRaw))
			if trimmed == "" || trimmed == "null" {
				break
			}
			if json.Unmarshal(arrRaw, &rawItems) == nil {
				break
			}
		}
	}
	out := make([]map[string]json.RawMessage, 0, len(rawItems))
	for _, item := range rawItems {
		if obj := decodeJSONObject(item); obj != nil {
			out = append(out, obj)
		}
	}
	return out, nextToken, true
}

// formatAccountDisplay formats the account alias and optional label for
// confirmation previews, omitting empty parentheses when Label is blank.
func formatAccountDisplay(acc resolvedAccount) string {
	label := strings.TrimSpace(acc.Label)
	if label == "" {
		return acc.Alias
	}
	return fmt.Sprintf("%s (%s)", acc.Alias, sdkmcp.QuotePreviewLabel(sdkmcp.MaskSensitiveText(label)))
}

// mapWriteError translates Google Meet and Composio SDK errors from write or
// conference-control operations into either uncertain_outcome (network,
// timeout, 5xx, unreadable write response) or a sanitized 4xx rejection
// without leaking secrets or personal data.
func mapWriteError(err error) error {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	if errors.Is(err, composio.ErrWriteResponseUnreadable) {
		return sdkmcp.UncertainOutcomeError(
			err,
			0,
			"Google Meet write response could not be read; call meet_get_space to verify the current state before retrying.",
		)
	}
	var provErr *meet.ProviderError
	if errors.As(err, &provErr) {
		switch {
		case provErr.Status >= 500:
			return sdkmcp.UncertainOutcomeError(
				provErr,
				provErr.Status,
				fmt.Sprintf("Google Meet API returned HTTP %d; call meet_get_space to verify whether the action succeeded before retrying.", provErr.Status),
			)
		case provErr.Status == http.StatusNotFound:
			return sdkmcp.NewToolError(
				"not_found",
				"The requested Google Meet resource was not found.",
				"Verify the identifier using the corresponding read tool.",
			)
		case provErr.Status == http.StatusForbidden:
			return sdkmcp.NewToolError(
				"permission_denied",
				"The connected Google Meet account does not have permission for this action.",
				"Check the Google Workspace edition and OAuth scopes on the Composio connected account.",
			)
		case provErr.Status == http.StatusTooManyRequests:
			return &sdkmcp.ToolError{
				Code:      "rate_limited",
				Message:   "Google Meet API rate limit reached.",
				Hint:      "Wait briefly and try again.",
				Retryable: true,
			}
		default:
			return sdkmcp.UpstreamRejectionError(provErr.Status, provErr.Code, sanitizeUpstreamMessage(provErr.Message))
		}
	}
	var execErr *composio.ToolExecutionError
	if errors.As(err, &execErr) {
		return sdkmcp.NewToolError(
			"upstream_rejected",
			fmt.Sprintf("Google Meet action failed: %s", sanitizeUpstreamMessage(execErr.Message)),
			"Verify the request parameters and Google Meet connection status.",
		)
	}
	var apiErr *composio.APIError
	if errors.As(err, &apiErr) {
		switch {
		case apiErr.StatusCode >= 500:
			return sdkmcp.UncertainOutcomeError(
				apiErr,
				apiErr.StatusCode,
				fmt.Sprintf("Composio returned HTTP %d; call meet_get_space to verify whether the action succeeded before retrying.", apiErr.StatusCode),
			)
		case apiErr.StatusCode == http.StatusUnauthorized:
			return sdkmcp.NewToolError(
				"unauthorized",
				"Composio rejected the API key for this account.",
				"Check the registered COMPOSIO_API_KEY and retry.",
			)
		case apiErr.StatusCode == http.StatusForbidden:
			return sdkmcp.NewToolError(
				"permission_denied",
				"This Composio API key does not have permission for the requested action.",
				"Verify the project permissions for this account.",
			)
		case apiErr.StatusCode == http.StatusNotFound:
			return sdkmcp.NewToolError(
				"not_found",
				"The requested resource was not found.",
				"Verify the account and resource identifiers.",
			)
		case apiErr.StatusCode == http.StatusTooManyRequests:
			return &sdkmcp.ToolError{
				Code:      "rate_limited",
				Message:   "Composio rate limit reached.",
				Hint:      "Wait briefly and try again.",
				Retryable: true,
			}
		default:
			return sdkmcp.UpstreamRejectionError(apiErr.StatusCode, apiErr.Code, sanitizeUpstreamMessage(apiErr.Message))
		}
	}
	return sdkmcp.UncertainOutcomeError(
		err,
		0,
		"Could not confirm whether the Google Meet action succeeded; call meet_get_space to verify before retrying.",
	)
}

// validateSpaceEnum validates an optional Google Meet space configuration enum
// value against allowed, normalizing to uppercase.
func validateSpaceEnum(field, raw string, allowed ...string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	upper := strings.ToUpper(trimmed)
	for _, okVal := range allowed {
		if upper == okVal {
			return upper, nil
		}
	}
	return "", sdkmcp.NewToolError(
		"invalid_arguments",
		fmt.Sprintf("Parameter %q has unsupported value %q (allowed: %s).", field, trimmed, strings.Join(allowed, ", ")),
		fmt.Sprintf("Pass one of: %s.", strings.Join(allowed, ", ")),
	)
}

// spacePreviewState holds the current state of a Google Meet space fetched for
// confirmation previews and pre-write revalidation.
type spacePreviewState struct {
	// Name is the canonical resource name ("spaces/<id>").
	Name string
	// MeetingCode is the human-facing meeting code when returned.
	MeetingCode string
	// MeetingURI is the join URL when returned.
	MeetingURI string
	// AccessType is the current space access type (OPEN, TRUSTED, RESTRICTED).
	AccessType string
	// EntryPointAccess is the current entry point policy (ALL, CREATOR_APP_ONLY).
	EntryPointAccess string
	// Moderation is the current moderation setting (ON, OFF).
	Moderation string
	// ActiveConferenceRecord is the active conference resource name when live.
	ActiveConferenceRecord string
}

// parseSpaceObject extracts a spacePreviewState from a Composio space payload.
func parseSpaceObject(raw json.RawMessage) (spacePreviewState, bool) {
	obj := unwrapObject(raw, "data", "response_data", "space")
	if obj == nil {
		return spacePreviewState{}, false
	}
	state := spacePreviewState{
		Name:        strings.TrimSpace(firstJSONString(obj, "name")),
		MeetingCode: firstJSONString(obj, "meetingCode", "meeting_code"),
		MeetingURI:  firstJSONString(obj, "meetingUri", "meeting_uri"),
	}
	if cfg := nestedJSONObject(obj, "config"); cfg != nil {
		state.AccessType = firstJSONString(cfg, "accessType", "access_type")
		state.EntryPointAccess = firstJSONString(cfg, "entryPointAccess", "entry_point_access")
		state.Moderation = firstJSONString(cfg, "moderation")
	}
	if active := nestedJSONObject(obj, "activeConference", "active_conference"); active != nil {
		state.ActiveConferenceRecord = firstJSONString(active, "conferenceRecord", "conference_record")
	}
	return state, state.Name != ""
}

// fetchSpaceForPreview loads the current Google Meet space state and verifies
// that the returned resource name matches spaceName.
func fetchSpaceForPreview(ctx context.Context, cli *meet.Client, spaceName string) (spacePreviewState, error) {
	res, _, err := cli.GetSpace(ctx, meet.GetSpaceParams{SpaceName: spaceName})
	if err != nil {
		return spacePreviewState{}, mapReadError(err)
	}
	state, ok := parseSpaceObject(res.Data)
	if !ok || state.Name != spaceName {
		return spacePreviewState{}, sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("Space %q was not found or returned a mismatched identifier.", spaceName),
			"Verify the space_name using meet_get_space.",
		)
	}
	return state, nil
}
