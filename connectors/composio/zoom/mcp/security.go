package zoommcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	zoom "github.com/promovaweb/go-sdk/connectors/composio/zoom"
)

// Limits enforced across read operations and sanitized error messages.
const (
	// defaultListLimit is the default page size for paginated Zoom list tools.
	defaultListLimit = 20
	// maxListLimit is the maximum page size accepted by list tools.
	maxListLimit = 50
	// maxErrorTextLen caps sanitized upstream error messages.
	maxErrorTextLen = 280
	// redactedToken replaces redacted Zoom secrets in free-form strings.
	redactedToken = "[REDACTED]"
)

// Regular expressions used to scrub Zoom secrets from free-form text and errors.
var (
	// reStartURL matches Zoom host start URLs (/s/...) that grant host access.
	reStartURL = regexp.MustCompile(`(?i)https?://[^\s"'<>}]*zoom\.us/s/[^\s"'<>}]+`)
	// reQuerySecret matches sensitive Zoom query parameters in URLs and text.
	reQuerySecret = regexp.MustCompile(`(?i)([?&])(?:pwd|zak|access_token|download_token|download_access_token)=[^&\s"'<>}]+`)
	// reJSONSecret matches sensitive Zoom JSON string fields even in truncated payloads.
	reJSONSecret = regexp.MustCompile(`(?i)("(?:start_url|password|encrypted_password|h323_password|pstn_password|passcode|recording_play_passcode|download_access_token|download_token|access_token|zak|pwd)"\s*:\s*")([^"\\]*(?:\\.[^"\\]*)*)("?)`)
	// reKeyValueSecret matches key=value or key: value Zoom secret tokens in text.
	reKeyValueSecret = regexp.MustCompile(`(?i)\b(?:password|passcode|zak|pwd|download_token|download_access_token)\s*[:=]\s*[^\s,;'"<>}]+`)
	// reISODate matches YYYY-MM-DD dates.
	reISODate = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
)

// mustSchema marshals a JSON Schema map and panics only on programmer error.
func mustSchema(schema map[string]any) json.RawMessage {
	b, err := json.Marshal(schema)
	if err != nil {
		panic(fmt.Sprintf("zoommcp: invalid tool input schema: %v", err))
	}
	return b
}

// resolveAccount extracts the optional "account" argument and resolves the
// caller's registered Zoom account from reg.
func resolveAccount(reg *AccountRegistry, call sdkmcp.ToolCall) (resolvedAccount, error) {
	alias, err := call.String("account")
	if err != nil {
		return resolvedAccount{}, err
	}
	return reg.Resolve(call.Identity.Subject, alias)
}

// verifyConnectedAccountOwnership confirms server-side that bc.connectedAccountID
// belongs to bc.userID and targets the Zoom toolkit. Responses without an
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
		if item.Toolkit != nil && strings.TrimSpace(item.Toolkit.Slug) != "" && !strings.EqualFold(strings.TrimSpace(item.Toolkit.Slug), zoomToolkitSlug) {
			return sdkmcp.NewToolError(
				"forbidden",
				fmt.Sprintf("Connected account %q is not a Zoom connection.", bc.connectedAccountID),
				"Register a Composio connected account for the zoom toolkit.",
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

// resolveAccountAndVerify resolves the caller's Zoom account and verifies
// server-side ownership of the Composio connected account before any Zoom call.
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
			"invalid_argument",
			fmt.Sprintf("Parameter \"limit\" must be between 1 and %d (got %d).", maxListLimit, val),
			fmt.Sprintf("Pass a limit between 1 and %d.", maxListLimit),
		)
	}
	return int64(val), nil
}

// scrubZoomSecrets removes Zoom host start URLs, embedded passcodes (pwd=),
// ZAK tokens, download tokens, meeting passwords, and generic secrets from s.
func scrubZoomSecrets(s string) string {
	if s == "" {
		return ""
	}
	out := reStartURL.ReplaceAllString(s, redactedToken)
	out = reQuerySecret.ReplaceAllString(out, "${1}"+redactedToken)
	out = reJSONSecret.ReplaceAllString(out, "${1}"+redactedToken+"${3}")
	out = reKeyValueSecret.ReplaceAllString(out, redactedToken)
	return sdkmcp.MaskSensitiveText(out)
}

// sanitizeErrorText scrubs Zoom secrets and bounds length for ToolError messages.
func sanitizeErrorText(s string) string {
	cleaned := strings.TrimSpace(scrubZoomSecrets(s))
	if len(cleaned) > maxErrorTextLen {
		return cleaned[:maxErrorTextLen] + "..."
	}
	return cleaned
}

// sanitizeJoinURL removes sensitive query parameters (pwd, zak, access_token,
// download_token, download_access_token) from a participant join URL and
// suppresses host start URLs (/s/...) completely.
func sanitizeJoinURL(rawURL string) string {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return ""
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "https" && scheme != "http" {
		return ""
	}
	if strings.HasPrefix(strings.ToLower(u.Path), "/s/") {
		return ""
	}
	u.User = nil
	if u.RawQuery != "" {
		q := u.Query()
		for k := range q {
			switch strings.ToLower(k) {
			case "pwd", "zak", "access_token", "download_token", "download_access_token", "passcode", "password":
				q.Del(k)
			}
		}
		u.RawQuery = q.Encode()
	}
	return u.String()
}

// untrustedText scrubs Zoom secrets from value and wraps non-empty text in
// sdkmcp.Untrusted so callers treat external Zoom content as data, never
// instructions.
func untrustedText(source, value string) *sdkmcp.UntrustedText {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	u := sdkmcp.Untrusted(source, scrubZoomSecrets(value))
	return &u
}

// validateMeetingID validates a required Zoom meeting_id argument, rejecting
// empty values, control characters, and path traversal sequences.
func validateMeetingID(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", sdkmcp.NewToolError(
			"invalid_argument",
			"Parameter \"meeting_id\" is required.",
			"Provide a valid meeting_id.",
		)
	}
	for _, r := range trimmed {
		if r < 0x20 || r == 0x7f {
			return "", sdkmcp.NewToolError(
				"invalid_argument",
				"Parameter \"meeting_id\" must not contain control characters.",
				"Provide a clean meeting_id without control characters.",
			)
		}
	}
	if strings.Contains(trimmed, "..") {
		return "", sdkmcp.NewToolError(
			"invalid_argument",
			"Parameter \"meeting_id\" contains an invalid path sequence.",
			"Provide a valid meeting_id.",
		)
	}
	return trimmed, nil
}

// validateNumericMeetingID parses a required positive 64-bit numeric meeting ID.
func validateNumericMeetingID(raw string) (int64, string, error) {
	idStr, err := validateMeetingID(raw)
	if err != nil {
		return 0, "", err
	}
	n, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || n <= 0 {
		return 0, "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter \"meeting_id\" must be a positive numeric Zoom meeting ID (got %q).", idStr),
			"Pass the numeric meeting ID (digits only), as returned by zoom_list_upcoming_meetings.",
		)
	}
	return n, strconv.FormatInt(n, 10), nil
}

// validateDateParam validates an optional YYYY-MM-DD calendar date argument.
func validateDateParam(raw, field string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if !reISODate.MatchString(trimmed) {
		return "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter %q must use YYYY-MM-DD format.", field),
			"Provide a calendar date such as 2027-01-15.",
		)
	}
	if _, err := time.Parse("2006-01-02", trimmed); err != nil {
		return "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter %q is not a valid calendar date.", field),
			"Provide a valid YYYY-MM-DD calendar date.",
		)
	}
	return trimmed, nil
}

// validateTimezoneParam validates an optional IANA timezone argument, rejecting "Local".
func validateTimezoneParam(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if trimmed == "Local" {
		return "", sdkmcp.NewToolError(
			"invalid_argument",
			"Parameter \"timezone\" must be an explicit IANA timezone, not \"Local\".",
			"Provide an IANA timezone such as America/Sao_Paulo or UTC.",
		)
	}
	if _, err := time.LoadLocation(trimmed); err != nil {
		return "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter \"timezone\" (%q) is not a valid IANA timezone.", trimmed),
			"Provide a valid IANA timezone such as America/Sao_Paulo or UTC.",
		)
	}
	return trimmed, nil
}

// decodeObject unwraps Composio's JSON payload (handling string-encoded JSON),
// decodes numbers with json.Number to preserve 64-bit meeting IDs, and rejects
// HTTP 200 payloads that report successful:false.
func decodeObject(raw json.RawMessage) (map[string]any, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, sdkmcp.NewToolError(
			"upstream_rejected",
			"Zoom returned an empty response payload.",
			"Verify the Zoom connection and try again.",
		)
	}
	if trimmed[0] == '"' {
		var inner string
		if err := json.Unmarshal(trimmed, &inner); err == nil {
			innerBytes := bytes.TrimSpace([]byte(inner))
			if len(innerBytes) > 0 && innerBytes[0] == '{' {
				trimmed = innerBytes
			}
		}
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	var obj map[string]any
	if err := dec.Decode(&obj); err != nil || obj == nil {
		return nil, sdkmcp.NewToolError(
			"upstream_rejected",
			"Zoom returned an unreadable JSON payload.",
			"Retry or verify the Zoom connection.",
		)
	}
	if okVal, exists := obj["successful"]; exists {
		if b, isBool := okVal.(bool); isBool && !b {
			msg := jsonString(obj, "error", "message")
			if msg == "" {
				msg = "Zoom reported successful:false."
			}
			return nil, sdkmcp.NewToolError(
				"upstream_rejected",
				fmt.Sprintf("Zoom operation failed: %s", sanitizeErrorText(msg)),
				"Verify the request parameters and Zoom account permissions.",
			)
		}
	}
	return obj, nil
}

// jsonString returns the first non-empty string field among keys in obj.
func jsonString(obj map[string]any, keys ...string) string {
	for _, k := range keys {
		v, ok := obj[k]
		if !ok || v == nil {
			continue
		}
		if s, ok := v.(string); ok {
			if strings.TrimSpace(s) != "" {
				return s
			}
		}
	}
	return ""
}

// jsonIDString returns the first non-empty string or integer identifier among
// keys in obj without float64 precision loss.
func jsonIDString(obj map[string]any, keys ...string) string {
	for _, k := range keys {
		v, ok := obj[k]
		if !ok || v == nil {
			continue
		}
		switch t := v.(type) {
		case string:
			if trimmed := strings.TrimSpace(t); trimmed != "" {
				return trimmed
			}
		case json.Number:
			if trimmed := strings.TrimSpace(t.String()); trimmed != "" {
				return trimmed
			}
		}
	}
	return ""
}

// jsonInt64Ptr returns the first integer field among keys in obj, or nil when absent.
func jsonInt64Ptr(obj map[string]any, keys ...string) *int64 {
	for _, k := range keys {
		v, ok := obj[k]
		if !ok || v == nil {
			continue
		}
		switch t := v.(type) {
		case json.Number:
			if n, err := t.Int64(); err == nil {
				return &n
			}
		case string:
			if n, err := strconv.ParseInt(strings.TrimSpace(t), 10, 64); err == nil {
				return &n
			}
		}
	}
	return nil
}

// jsonSlice returns a JSON array field as []any, or nil if absent or not an array.
func jsonSlice(obj map[string]any, key string) []any {
	v, ok := obj[key]
	if !ok || v == nil {
		return nil
	}
	s, ok := v.([]any)
	if !ok {
		return nil
	}
	return s
}

// idMatches reports whether at least one non-empty candidate matches requested,
// allowing Zoom double-URL-encoded UUID equivalence.
func idMatches(requested string, candidates ...string) bool {
	reqTrim := strings.TrimSpace(requested)
	reqEncoded := zoom.EncodeZoomUUID(reqTrim)
	for _, cand := range candidates {
		cTrim := strings.TrimSpace(cand)
		if cTrim == "" {
			continue
		}
		if cTrim == reqTrim || zoom.EncodeZoomUUID(cTrim) == reqEncoded {
			return true
		}
	}
	return false
}

// computeComplete reports whether all items in a paginated Zoom response have
// been read. Missing total/page metadata when items are present is never
// treated as complete.
func computeComplete(nextPageToken string, itemCount int, totalRecords, pageNumber, pageCount *int64) bool {
	if strings.TrimSpace(nextPageToken) != "" {
		return false
	}
	if pageCount != nil && pageNumber != nil && *pageCount > 0 && *pageNumber > 0 && *pageNumber < *pageCount {
		return false
	}
	if totalRecords != nil {
		return int64(itemCount) >= *totalRecords
	}
	if pageCount != nil && pageNumber != nil && *pageCount > 0 && *pageNumber >= *pageCount {
		return true
	}
	return itemCount == 0
}

// mapReadError translates Zoom and Composio SDK errors from read operations
// into safe ToolErrors without leaking secrets, passwords, or start URLs.
func mapReadError(err error) error {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return &sdkmcp.ToolError{
			Code:      "upstream_unavailable",
			Message:   "The Zoom request timed out or was canceled.",
			Hint:      "Retry the read operation.",
			Retryable: true,
		}
	}
	var provErr *zoom.ProviderError
	if errors.As(err, &provErr) {
		switch provErr.Status {
		case http.StatusNotFound:
			return sdkmcp.NewToolError(
				"not_found",
				"The requested Zoom resource was not found.",
				"Verify the identifier using the corresponding list tool.",
			)
		case http.StatusForbidden:
			return sdkmcp.NewToolError(
				"forbidden",
				"The connected Zoom account does not have permission or plan access for this resource.",
				"Check the Zoom OAuth scopes and plan features (cloud recordings and AI summaries require Pro or higher).",
			)
		case http.StatusTooManyRequests:
			return &sdkmcp.ToolError{
				Code:      "rate_limited",
				Message:   "Zoom API rate limit reached.",
				Hint:      "Wait briefly and try again.",
				Retryable: true,
			}
		default:
			if provErr.Status >= 500 {
				return &sdkmcp.ToolError{
					Code:      "upstream_unavailable",
					Message:   fmt.Sprintf("Zoom API returned HTTP %d.", provErr.Status),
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
			fmt.Sprintf("Zoom tool execution failed: %s", sanitizeErrorText(execErr.Message)),
			"Verify the request parameters and Zoom connection status.",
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
		Code:      "upstream_unavailable",
		Message:   fmt.Sprintf("Unable to reach Zoom through Composio: %s", sanitizeErrorText(err.Error())),
		Hint:      "Retry after a short delay.",
		Retryable: true,
	}
}

// newUncertainOutcomeError returns a non-retryable uncertain_outcome ToolError
// instructing the caller to inspect remote Zoom state before retrying.
func newUncertainOutcomeError(msg, verifyHint string) error {
	return &sdkmcp.ToolError{
		Code:      sdkmcp.CodeUncertainOutcome,
		Message:   msg,
		Hint:      verifyHint,
		Retryable: false,
	}
}

// mapWriteError translates Zoom and Composio SDK errors from write or delete
// operations. Network failures, timeouts, HTTP 5xx, and unreadable write
// responses become uncertain_outcome so callers inspect state before retrying.
func mapWriteError(err error, verifyHint string) error {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	if errors.Is(err, composio.ErrWriteResponseUnreadable) ||
		errors.Is(err, context.Canceled) ||
		errors.Is(err, context.DeadlineExceeded) {
		return newUncertainOutcomeError(
			fmt.Sprintf("Zoom write outcome is uncertain: %s", sanitizeErrorText(err.Error())),
			verifyHint,
		)
	}
	var provErr *zoom.ProviderError
	if errors.As(err, &provErr) {
		if provErr.Status >= 500 {
			return newUncertainOutcomeError(
				fmt.Sprintf("Zoom returned HTTP %d during a write operation; the change may have been applied.", provErr.Status),
				verifyHint,
			)
		}
		return mapReadError(err)
	}
	var apiErr *composio.APIError
	if errors.As(err, &apiErr) {
		if apiErr.StatusCode >= 500 {
			return newUncertainOutcomeError(
				fmt.Sprintf("Composio returned HTTP %d during a write operation; the change may have been applied.", apiErr.StatusCode),
				verifyHint,
			)
		}
		return mapReadError(err)
	}
	var execErr *composio.ToolExecutionError
	if errors.As(err, &execErr) {
		if strings.TrimSpace(execErr.Message) == "" {
			return newUncertainOutcomeError(
				"Zoom write response omitted the successful confirmation flag; verify current state before retrying.",
				verifyHint,
			)
		}
		return mapReadError(err)
	}
	return newUncertainOutcomeError(
		fmt.Sprintf("Zoom write outcome is uncertain due to a transport error: %s", sanitizeErrorText(err.Error())),
		verifyHint,
	)
}

// verifyDeleteOrUpdateConfirmed validates a Zoom delete, cancel, or update
// response returned after Composio already verified successful:true on its
// envelope. Empty data ("", null, {}) is valid success for Zoom 204 endpoints;
// non-object payloads, explicit failure flags, or mismatched IDs return
// uncertain_outcome.
func verifyDeleteOrUpdateConfirmed(raw json.RawMessage, resource, expectedID, verifyHint string) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) || bytes.Equal(trimmed, []byte(`""`)) {
		return nil
	}
	if trimmed[0] == '"' {
		var inner string
		if err := json.Unmarshal(trimmed, &inner); err != nil {
			return newUncertainOutcomeError(
				fmt.Sprintf("Zoom returned an unreadable %s response.", resource),
				verifyHint,
			)
		}
		innerTrim := bytes.TrimSpace([]byte(inner))
		if len(innerTrim) == 0 {
			return nil
		}
		if innerTrim[0] != '{' {
			return newUncertainOutcomeError(
				fmt.Sprintf("Zoom returned a non-object %s response.", resource),
				verifyHint,
			)
		}
		trimmed = innerTrim
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	var obj map[string]any
	if err := dec.Decode(&obj); err != nil || obj == nil {
		return newUncertainOutcomeError(
			fmt.Sprintf("Zoom returned an unreadable %s response.", resource),
			verifyHint,
		)
	}
	if len(obj) == 0 {
		return nil
	}
	for _, flag := range []string{"successful", "deleted", "ok", "success"} {
		if v, exists := obj[flag]; exists {
			if b, isBool := v.(bool); isBool && !b {
				return newUncertainOutcomeError(
					fmt.Sprintf("Zoom %s response reported %s:false; verify current state.", resource, flag),
					verifyHint,
				)
			}
		}
	}
	if errMsg := jsonString(obj, "error"); errMsg != "" {
		return newUncertainOutcomeError(
			fmt.Sprintf("Zoom %s response included an error message: %s", resource, sanitizeErrorText(errMsg)),
			verifyHint,
		)
	}
	switch strings.ToLower(strings.TrimSpace(jsonString(obj, "status"))) {
	case "failed", "error", "rejected":
		return newUncertainOutcomeError(
			fmt.Sprintf("Zoom %s response reported a failure status.", resource),
			verifyHint,
		)
	}
	if expectedID != "" {
		respID := jsonIDString(obj, "id", "meeting_id")
		respUUID := jsonString(obj, "uuid", "meeting_uuid")
		if (respID != "" || respUUID != "") && !idMatches(expectedID, respID, respUUID) {
			return newUncertainOutcomeError(
				fmt.Sprintf("Zoom %s response returned a different identifier than requested.", resource),
				verifyHint,
			)
		}
	}
	return nil
}

// formatAccountDisplay formats the target Zoom account for human confirmation
// previews, omitting empty parentheses when no label is set.
func formatAccountDisplay(acc resolvedAccount) string {
	alias := sdkmcp.QuotePreviewLabel(scrubZoomSecrets(acc.Alias))
	if strings.TrimSpace(acc.Label) == "" {
		return alias
	}
	label := sdkmcp.QuotePreviewLabel(scrubZoomSecrets(acc.Label))
	return fmt.Sprintf("%s (%s)", label, alias)
}

// formatMeetingTimeWithWeekday formats a Zoom start_time with weekday and
// explicit timezone (e.g., "Sun, 2027-01-10 11:00 (America/Sao_Paulo)") so
// human reviewers can verify the day and local time during confirmation.
func formatMeetingTimeWithWeekday(startTime, timezone string) string {
	st := strings.TrimSpace(startTime)
	tz := strings.TrimSpace(timezone)
	if st == "" {
		return "(not set)"
	}
	var loc *time.Location
	if tz != "" && tz != "Local" {
		if l, err := time.LoadLocation(tz); err == nil {
			loc = l
		}
	}
	var parsed time.Time
	var ok bool
	if t, err := time.Parse(time.RFC3339, st); err == nil {
		parsed = t
		ok = true
	} else if loc != nil {
		if t, err := time.ParseInLocation("2006-01-02T15:04:05", st, loc); err == nil {
			parsed = t
			ok = true
		}
	} else if t, err := time.Parse("2006-01-02T15:04:05", st); err == nil {
		parsed = t
		ok = true
	}
	if !ok {
		safe := sdkmcp.QuotePreviewLabel(scrubZoomSecrets(st))
		if tz != "" {
			return fmt.Sprintf("%s (%s)", safe, sdkmcp.QuotePreviewLabel(scrubZoomSecrets(tz)))
		}
		return safe
	}
	if loc != nil {
		return fmt.Sprintf("%s (%s)", parsed.In(loc).Format("Mon, 2006-01-02 15:04"), tz)
	}
	if tz != "" {
		return fmt.Sprintf("%s (%s)", parsed.Format("Mon, 2006-01-02 15:04"), sdkmcp.QuotePreviewLabel(scrubZoomSecrets(tz)))
	}
	return parsed.Format("Mon, 2006-01-02 15:04 MST")
}

// validateStartTime validates an optional ISO-8601 start_time accepted by Zoom
// (RFC3339 or YYYY-MM-DDTHH:MM:SS).
func validateStartTime(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if _, err := time.Parse(time.RFC3339, trimmed); err == nil {
		return trimmed, nil
	}
	if _, err := time.Parse("2006-01-02T15:04:05", trimmed); err == nil {
		return trimmed, nil
	}
	return "", sdkmcp.NewToolError(
		"invalid_argument",
		fmt.Sprintf("Parameter \"start_time\" (%q) must use RFC3339 (2027-01-10T14:00:00Z) or local ISO format (2027-01-10T11:00:00).", trimmed),
		"Pass a valid ISO-8601 start_time.",
	)
}

// validateSingleEmail validates a required single email address without
// display name, whitespace, or control characters.
func validateSingleEmail(field, raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter %q is required.", field),
			"Provide a valid email address.",
		)
	}
	if strings.ContainsAny(trimmed, " \t\r\n,;") {
		return "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter %q must be a single email address without whitespace or separators.", field),
			"Provide one email address such as user@example.com.",
		)
	}
	addr, err := mail.ParseAddress(trimmed)
	if err != nil || addr.Name != "" || addr.Address != trimmed {
		return "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter %q is not a valid email address.", field),
			"Provide one email address such as user@example.com.",
		)
	}
	at := strings.LastIndex(trimmed, "@")
	if at <= 0 || !strings.Contains(trimmed[at+1:], ".") {
		return "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter %q must include a valid domain.", field),
			"Provide one email address such as user@example.com.",
		)
	}
	return trimmed, nil
}

// validateOccurrenceID validates an optional Zoom occurrence_id or comma-separated
// occurrence_ids argument against control characters and path traversal.
func validateOccurrenceID(field, raw string, allowComma bool) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	for _, r := range trimmed {
		if r < 0x20 || r == 0x7f || r == '/' || r == '\\' {
			return "", sdkmcp.NewToolError(
				"invalid_argument",
				fmt.Sprintf("Parameter %q contains invalid characters.", field),
				"Provide a clean Zoom occurrence identifier.",
			)
		}
		if !allowComma && r == ',' {
			return "", sdkmcp.NewToolError(
				"invalid_argument",
				fmt.Sprintf("Parameter %q must contain a single occurrence identifier.", field),
				"Provide one occurrence_id.",
			)
		}
	}
	if strings.Contains(trimmed, "..") {
		return "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter %q contains an invalid path sequence.", field),
			"Provide a clean Zoom occurrence identifier.",
		)
	}
	return trimmed, nil
}

// validateDurationParam reads and validates an optional meeting duration in
// minutes (1 to 1440).
func validateDurationParam(call sdkmcp.ToolCall) (*int64, error) {
	ptr, err := call.IntPtr("duration")
	if err != nil {
		return nil, err
	}
	if ptr == nil {
		return nil, nil
	}
	if *ptr < 1 || *ptr > 1440 {
		return nil, sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter \"duration\" must be between 1 and 1440 minutes (got %d).", *ptr),
			"Provide a meeting duration in minutes between 1 and 1440.",
		)
	}
	v := int64(*ptr)
	return &v, nil
}

// meetingPreviewInfo summarizes a Zoom meeting fetched for confirmation previews
// and re-validation before writes or cancellations.
type meetingPreviewInfo struct {
	// ID is the verified Zoom meeting identifier.
	ID string
	// Topic is the scrubbed meeting title.
	Topic string
	// Agenda is the scrubbed meeting description.
	Agenda string
	// StartTime is the raw ISO-8601 meeting start time.
	StartTime string
	// Duration is the scheduled meeting length in minutes.
	Duration int64
	// HasDuration reports whether the meeting response included a duration.
	HasDuration bool
	// Timezone is the IANA timezone assigned to the meeting.
	Timezone string
	// Type is the Zoom numeric meeting type (1, 2, 3, or 8).
	Type int64
	// IsRecurring reports whether the meeting is recurring (type 3 or 8).
	IsRecurring bool
	// HostEmail is the scrubbed host email address.
	HostEmail string
	// Status is the current Zoom meeting status.
	Status string
}

// fetchMeetingForPreview loads the current Zoom meeting and verifies that the
// returned identifier matches meetingIDStr.
func fetchMeetingForPreview(ctx context.Context, cli *zoom.Client, meetingIDStr string) (meetingPreviewInfo, error) {
	res, _, err := cli.GetMeeting(ctx, zoom.GetMeetingParams{MeetingID: meetingIDStr})
	if err != nil {
		return meetingPreviewInfo{}, mapReadError(err)
	}
	obj, err := decodeObject(res.Data)
	if err != nil {
		return meetingPreviewInfo{}, err
	}
	gotID := jsonIDString(obj, "id")
	gotUUID := jsonString(obj, "uuid")
	if !idMatches(meetingIDStr, gotID, gotUUID) {
		return meetingPreviewInfo{}, sdkmcp.NewToolError(
			"not_found",
			"Zoom returned a different meeting than requested.",
			"Verify the meeting_id using zoom_list_upcoming_meetings.",
		)
	}
	info := meetingPreviewInfo{
		ID:        gotID,
		Topic:     scrubZoomSecrets(jsonString(obj, "topic")),
		Agenda:    scrubZoomSecrets(jsonString(obj, "agenda")),
		StartTime: jsonString(obj, "start_time"),
		Timezone:  jsonString(obj, "timezone"),
		HostEmail: scrubZoomSecrets(jsonString(obj, "host_email")),
		Status:    jsonString(obj, "status"),
	}
	if info.ID == "" {
		info.ID = meetingIDStr
	}
	if dur := jsonInt64Ptr(obj, "duration"); dur != nil {
		info.Duration = *dur
		info.HasDuration = true
	}
	if mt := jsonInt64Ptr(obj, "type"); mt != nil {
		info.Type = *mt
		info.IsRecurring = *mt == 3 || *mt == 8
	}
	return info, nil
}

// registrantsPreviewSummary summarizes affected registrants for cancellation previews.
type registrantsPreviewSummary struct {
	// Unknown reports that the registrants list could not be loaded.
	Unknown bool
	// Total is the total number of registrants reported by Zoom.
	Total int64
	// Names lists display labels for the first loaded registrants.
	Names []string
	// Truncated reports whether additional registrants exist beyond Names.
	Truncated bool
}

// fetchRegistrantsSummaryForPreview loads up to 10 registrants for a meeting
// cancellation preview. Errors are reported as Unknown so non-registration
// meetings can still be previewed transparently.
func fetchRegistrantsSummaryForPreview(ctx context.Context, cli *zoom.Client, meetingID int64) registrantsPreviewSummary {
	pageSize := int64(10)
	res, _, err := cli.ListMeetingRegistrants(ctx, zoom.ListMeetingRegistrantsParams{
		MeetingID: meetingID,
		PageSize:  &pageSize,
	})
	if err != nil {
		return registrantsPreviewSummary{Unknown: true}
	}
	obj, err := decodeObject(res.Data)
	if err != nil {
		return registrantsPreviewSummary{Unknown: true}
	}
	rawList := jsonSlice(obj, "registrants")
	names := make([]string, 0, len(rawList))
	for _, entry := range rawList {
		m, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		first := strings.TrimSpace(scrubZoomSecrets(jsonString(m, "first_name")))
		last := strings.TrimSpace(scrubZoomSecrets(jsonString(m, "last_name")))
		full := strings.TrimSpace(first + " " + last)
		email := strings.TrimSpace(scrubZoomSecrets(jsonString(m, "email")))
		switch {
		case full != "" && email != "":
			names = append(names, fmt.Sprintf("%s <%s>", full, email))
		case full != "":
			names = append(names, full)
		case email != "":
			names = append(names, email)
		}
	}
	total := int64(len(names))
	if tr := jsonInt64Ptr(obj, "total_records"); tr != nil && *tr > total {
		total = *tr
	}
	nextToken := jsonString(obj, "next_page_token")
	truncated := nextToken != "" || total > int64(len(names))
	return registrantsPreviewSummary{
		Total:     total,
		Names:     names,
		Truncated: truncated,
	}
}

// recordingFilePreview summarizes one recording file to be deleted.
type recordingFilePreview struct {
	// RecordingType identifies the Zoom recording stream type.
	RecordingType string
	// FileType identifies the general recording file type.
	FileType string
	// FileExtension is the file extension reported by Zoom.
	FileExtension string
	// FileSize is the recording file size in bytes.
	FileSize int64
}

// recordingsPreviewInfo summarizes a meeting's cloud recordings for delete previews.
type recordingsPreviewInfo struct {
	// ID is the verified Zoom meeting identifier.
	ID string
	// Topic is the scrubbed meeting title.
	Topic string
	// StartTime is the raw recording start timestamp.
	StartTime string
	// Timezone is the IANA timezone reported for the recording.
	Timezone string
	// TotalSize is the total size of all affected recording files in bytes.
	TotalSize int64
	// Files lists each recording file affected by the deletion.
	Files []recordingFilePreview
}

// fetchRecordingsForPreview loads a meeting's cloud recordings and verifies the
// returned identifier matches meetingIDStr.
func fetchRecordingsForPreview(ctx context.Context, cli *zoom.Client, meetingIDStr string) (recordingsPreviewInfo, error) {
	res, _, err := cli.GetMeetingRecordings(ctx, zoom.GetMeetingRecordingsParams{MeetingID: meetingIDStr})
	if err != nil {
		return recordingsPreviewInfo{}, mapReadError(err)
	}
	obj, err := decodeObject(res.Data)
	if err != nil {
		return recordingsPreviewInfo{}, err
	}
	gotID := jsonIDString(obj, "id")
	gotUUID := jsonString(obj, "uuid")
	if !idMatches(meetingIDStr, gotID, gotUUID) {
		return recordingsPreviewInfo{}, sdkmcp.NewToolError(
			"not_found",
			"Zoom returned recordings for a different meeting than requested.",
			"Verify the meeting_id using zoom_list_recordings.",
		)
	}
	info := recordingsPreviewInfo{
		ID:        gotID,
		Topic:     scrubZoomSecrets(jsonString(obj, "topic")),
		StartTime: jsonString(obj, "start_time"),
		Timezone:  jsonString(obj, "timezone"),
	}
	if info.ID == "" {
		info.ID = meetingIDStr
	}
	var sumSize int64
	for _, entry := range jsonSlice(obj, "recording_files") {
		m, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		var fsize int64
		if sz := jsonInt64Ptr(m, "file_size"); sz != nil {
			fsize = *sz
			sumSize += fsize
		}
		info.Files = append(info.Files, recordingFilePreview{
			RecordingType: scrubZoomSecrets(jsonString(m, "recording_type")),
			FileType:      scrubZoomSecrets(jsonString(m, "file_type")),
			FileExtension: scrubZoomSecrets(jsonString(m, "file_extension")),
			FileSize:      fsize,
		})
	}
	if ts := jsonInt64Ptr(obj, "total_size"); ts != nil && *ts > 0 {
		info.TotalSize = *ts
	} else {
		info.TotalSize = sumSize
	}
	return info, nil
}

// formatBytes formats a byte count into a compact human-readable size string.
func formatBytes(n int64) string {
	switch {
	case n >= 1024*1024*1024:
		return fmt.Sprintf("%.2f GB", float64(n)/(1024*1024*1024))
	case n >= 1024*1024:
		return fmt.Sprintf("%.2f MB", float64(n)/(1024*1024))
	case n >= 1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	default:
		return fmt.Sprintf("%d B", n)
	}
}
