package composiomcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// saoPauloLoc caches the America/Sao_Paulo time zone (falling back to UTC-3 if
// the host lacks tzdata).
var saoPauloLoc = loadSaoPauloLocation(time.LoadLocation)

// loadSaoPauloLocation loads America/Sao_Paulo or falls back to fixed UTC-3.
func loadSaoPauloLocation(loader func(string) (*time.Location, error)) *time.Location {
	loc, err := loader("America/Sao_Paulo")
	if err != nil {
		return time.FixedZone("America/Sao_Paulo", -3*60*60)
	}
	return loc
}

// Pagination and date-window limits enforced across read tools.
const (
	// defaultListLimit is the default page size for list endpoints.
	defaultListLimit = 25
	// maxListLimit is the maximum page size accepted by list endpoints.
	maxListLimit = 100
	// defaultLogLimit is the default number of execution logs per query.
	defaultLogLimit = 20
	// maxLogLimit is the maximum number of execution logs per query.
	maxLogLimit = 50
	// defaultLogDays is the default time window (in days) for execution log queries.
	defaultLogDays = 7
	// maxLogDays is the maximum time window (in days) for execution log queries.
	maxLogDays = 31
	// maxHealthPages caps automatic pagination in composio_connections_health.
	maxHealthPages = 10
	// healthPageSize is the per-page size requested by composio_connections_health.
	healthPageSize = 50
	// maxStringPreviewLen caps individual text snippets in scrubbed read outputs.
	maxStringPreviewLen = 400
	// maxPreviewArgLen caps non-recipient string argument values in confirmation previews.
	maxPreviewArgLen = 240
)

// sensitiveKeyFragments lists lowercase JSON key substrings whose values must
// always be redacted before returning data to an AI assistant.
var sensitiveKeyFragments = []string{
	"token",
	"secret",
	"password",
	"passwd",
	"api_key",
	"apikey",
	"authorization",
	"cookie",
	"credential",
	"private_key",
	"client_secret",
	"redirect_url",
	"connect_link",
	"auth_url",
	"webhook_secret",
	"whsec",
	"signing_secret",
	"bearer",
}

// normalizeToolSlug normalizes a Composio tool slug for case-insensitive matching.
func normalizeToolSlug(raw string) string {
	return strings.ToUpper(strings.TrimSpace(raw))
}

// boolPtr returns a pointer to v.
func boolPtr(v bool) *bool {
	return &v
}

// float64Ptr returns a pointer to v.
func float64Ptr(v float64) *float64 {
	return &v
}

// resolveAccount extracts the optional "account" argument and resolves the
// caller's registered Composio account from reg.
func resolveAccount(reg *AccountRegistry, call sdkmcp.ToolCall) (resolvedAccount, error) {
	alias, err := call.String("account")
	if err != nil {
		return resolvedAccount{}, err
	}
	return reg.Resolve(call.Identity.Subject, alias)
}

// resolveBoundedLimit reads an optional integer "limit" parameter bounded
// between 1 and maxVal, falling back to defVal when omitted.
func resolveBoundedLimit(call sdkmcp.ToolCall, defVal, maxVal int) (int, error) {
	ptr, err := call.IntPtr("limit")
	if err != nil {
		return 0, err
	}
	if ptr == nil {
		return defVal, nil
	}
	val := *ptr
	if val < 1 || val > maxVal {
		return 0, sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Parameter \"limit\" must be between 1 and %d (got %d).", maxVal, val),
			fmt.Sprintf("Pass a limit between 1 and %d.", maxVal),
		)
	}
	return val, nil
}

// resolveLogPeriod parses optional YYYY-MM-DD start_date and end_date strings
// in America/Sao_Paulo, defaulting to the last 7 days ending today and
// rejecting inverted ranges or windows exceeding 31 days.
func resolveLogPeriod(call sdkmcp.ToolCall, now time.Time) (time.Time, time.Time, string, string, error) {
	localNow := now.In(saoPauloLoc)
	defaultEnd := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, saoPauloLoc)
	defaultStart := defaultEnd.AddDate(0, 0, -(defaultLogDays - 1))

	startPtr, err := call.DatePtr("start_date")
	if err != nil {
		return time.Time{}, time.Time{}, "", "", err
	}
	endPtr, err := call.DatePtr("end_date")
	if err != nil {
		return time.Time{}, time.Time{}, "", "", err
	}

	startDay := defaultStart
	endDay := defaultEnd
	if startPtr != nil && endPtr != nil {
		startDay = time.Date(startPtr.Year(), startPtr.Month(), startPtr.Day(), 0, 0, 0, 0, saoPauloLoc)
		endDay = time.Date(endPtr.Year(), endPtr.Month(), endPtr.Day(), 0, 0, 0, 0, saoPauloLoc)
	} else if startPtr != nil {
		startDay = time.Date(startPtr.Year(), startPtr.Month(), startPtr.Day(), 0, 0, 0, 0, saoPauloLoc)
		endDay = startDay.AddDate(0, 0, defaultLogDays-1)
		if endDay.After(defaultEnd) {
			endDay = defaultEnd
		}
	} else if endPtr != nil {
		endDay = time.Date(endPtr.Year(), endPtr.Month(), endPtr.Day(), 0, 0, 0, 0, saoPauloLoc)
		startDay = endDay.AddDate(0, 0, -(defaultLogDays - 1))
	}

	if endDay.Before(startDay) {
		return time.Time{}, time.Time{}, "", "", sdkmcp.NewToolError(
			"invalid_argument",
			"end_date must be on or after start_date.",
			"Provide start_date <= end_date in YYYY-MM-DD format.",
		)
	}
	days := int(endDay.Sub(startDay)/(24*time.Hour)) + 1
	if days > maxLogDays {
		return time.Time{}, time.Time{}, "", "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Log query period cannot exceed %d days (requested %d days).", maxLogDays, days),
			fmt.Sprintf("Narrow start_date and end_date to at most %d days.", maxLogDays),
		)
	}

	from := startDay.UTC()
	to := endDay.Add(24*time.Hour - time.Millisecond).UTC()
	return from, to, startDay.Format("2006-01-02"), endDay.Format("2006-01-02"), nil
}

// validatePathID verifies that an identifier interpolated into a Composio URL
// path is non-empty and contains no path traversal, slashes, query/fragment
// delimiters, percent-encoding, whitespace, or control characters.
func validatePathID(fieldName, id string) error {
	if id == "" || strings.Contains(id, "..") {
		return sdkmcp.NewToolError(
			"invalid_arguments",
			fmt.Sprintf("Invalid %s format.", fieldName),
			fmt.Sprintf("Provide a plain %s without slashes, spaces, or path traversal.", fieldName),
		)
	}
	for _, r := range id {
		if r <= 0x20 || r == 0x7f || r == '/' || r == '\\' || r == '?' || r == '#' || r == '%' {
			return sdkmcp.NewToolError(
				"invalid_arguments",
				fmt.Sprintf("Invalid %s format.", fieldName),
				fmt.Sprintf("Provide a plain %s without slashes, spaces, or path traversal.", fieldName),
			)
		}
	}
	return nil
}

// verifyConnectedAccountOwnership confirms server-side that connectedAccountID
// belongs to bc.userID by listing with both user_ids and connected_account_ids.
// Responses without an explicit matching user_id are always rejected.
func verifyConnectedAccountOwnership(ctx context.Context, bc boundClient, connectedAccountID string) (composio.ConnectedAccountSummary, error) {
	if err := validatePathID("connected_account_id", connectedAccountID); err != nil {
		return composio.ConnectedAccountSummary{}, err
	}
	page, _, err := bc.client.ConnectedAccounts.List(ctx, &composio.ConnectedAccountListOptions{
		UserIDs:             []string{bc.userID},
		ConnectedAccountIDs: []string{connectedAccountID},
		Limit:               1,
	})
	if err != nil {
		return composio.ConnectedAccountSummary{}, mapReadError(err)
	}
	for _, item := range page.Items {
		if item.ID == connectedAccountID && item.UserID == bc.userID {
			return item, nil
		}
	}
	return composio.ConnectedAccountSummary{}, sdkmcp.NewToolError(
		"not_found",
		fmt.Sprintf("Connected account %q was not found or ownership could not be verified for this user.", connectedAccountID),
		"Call composio_list_connected_accounts to view your connected accounts.",
	)
}

// verifyConnectedAccountDetail confirms ownership and fetches the full
// ConnectedAccount record, requiring an explicit matching ID and UserID.
func verifyConnectedAccountDetail(ctx context.Context, bc boundClient, connectedAccountID string) (composio.ConnectedAccount, error) {
	if _, err := verifyConnectedAccountOwnership(ctx, bc, connectedAccountID); err != nil {
		return composio.ConnectedAccount{}, err
	}
	got, _, err := bc.client.ConnectedAccounts.Get(ctx, connectedAccountID)
	if err != nil {
		return composio.ConnectedAccount{}, mapReadError(err)
	}
	if got.ID != connectedAccountID || got.UserID != bc.userID {
		return composio.ConnectedAccount{}, sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("Connected account %q was not found or ownership could not be verified for this user.", connectedAccountID),
			"Call composio_list_connected_accounts to verify the connected account ID.",
		)
	}
	return got, nil
}

// verifyTriggerOwnership confirms server-side that triggerID belongs to bc.userID.
// Responses without an explicit matching user_id are always rejected.
func verifyTriggerOwnership(ctx context.Context, bc boundClient, triggerID string) (composio.TriggerInstance, error) {
	if err := validatePathID("trigger_id", triggerID); err != nil {
		return composio.TriggerInstance{}, err
	}
	page, _, err := bc.client.Triggers.ListActive(ctx, &composio.ActiveTriggerListOptions{
		UserIDs:      []string{bc.userID},
		TriggerIDs:   []string{triggerID},
		ShowDisabled: boolPtr(true),
		Limit:        1,
	})
	if err != nil {
		return composio.TriggerInstance{}, mapReadError(err)
	}
	for _, item := range page.Items {
		if item.ID == triggerID && item.UserID == bc.userID {
			return item, nil
		}
	}
	return composio.TriggerInstance{}, sdkmcp.NewToolError(
		"not_found",
		fmt.Sprintf("Trigger %q was not found or ownership could not be verified for this user.", triggerID),
		"Call composio_list_active_triggers to view your trigger instances.",
	)
}

// validateAllowedEgressURL ensures egress_url is explicitly enabled via
// WithEgressHosts, is a valid public HTTPS URL without userinfo or private
// IPs, and targets an exact hostname from allowedHosts.
func validateAllowedEgressURL(raw string, allowedHosts map[string]struct{}) error {
	if len(allowedHosts) == 0 {
		return sdkmcp.NewToolError(
			"egress_not_allowed",
			"Parameter \"egress_url\" is disabled unless the server configures WithEgressHosts(...).",
			"Omit egress_url or configure WithEgressHosts(...) on the server.",
		)
	}
	normalized, err := sdkmcp.ValidatePublicHTTPSURL("egress_url", raw)
	if err != nil {
		return err
	}
	u, _ := url.Parse(normalized)
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if _, ok := allowedHosts[host]; !ok {
		return sdkmcp.NewToolError(
			"egress_host_not_allowed",
			fmt.Sprintf("Egress host %q is not in the server's WithEgressHosts allowlist.", host),
			fmt.Sprintf("Allowed egress hosts: %s.", strings.Join(sortedKeys(allowedHosts), ", ")),
		)
	}
	return nil
}

// logOwnersCtxKey is the context key carrying a per-call map of execution log
// IDs to their top-level owner (user_id or entity_id) captured from the HTTP
// response of POST /api/v3.1/logs/tool_execution.
type logOwnersCtxKey struct{}

// withLogOwnersCapture returns a child context carrying an empty map that
// logOwnerRoundTripper populates with top-level user_id/entity_id values from
// execution log query responses.
func withLogOwnersCapture(ctx context.Context) (context.Context, map[string]string) {
	owners := make(map[string]string)
	return context.WithValue(ctx, logOwnersCtxKey{}, owners), owners
}

// logOwnerRoundTripper inspects 2xx responses from POST /api/v3.1/logs/tool_execution
// to record top-level user_id/entity_id fields of each log item without ever
// inspecting tool content (data/metrics) or modifying the response body.
type logOwnerRoundTripper struct {
	// base is the underlying HTTP transport.
	base http.RoundTripper
}

// RoundTrip delegates to base and, for log query calls with a capture map on
// context, extracts top-level user_id/entity_id from each item in logs[].
func (rt *logOwnerRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := rt.base.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	owners, _ := req.Context().Value(logOwnersCtxKey{}).(map[string]string)
	if owners == nil || req.Method != http.MethodPost || !strings.HasSuffix(req.URL.Path, "/api/v3.1/logs/tool_execution") || resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp, nil
	}
	const maxLogInspectBytes = 16 << 20
	body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxLogInspectBytes))
	_ = resp.Body.Close()
	resp.Body = io.NopCloser(bytes.NewReader(body))
	if readErr == nil {
		var payload struct {
			Logs []struct {
				ID       string `json:"id"`
				UserID   string `json:"user_id"`
				EntityID string `json:"entity_id"`
			} `json:"logs"`
		}
		if json.Unmarshal(body, &payload) == nil {
			for _, item := range payload.Logs {
				owner := strings.TrimSpace(item.UserID)
				if owner == "" {
					owner = strings.TrimSpace(item.EntityID)
				}
				if item.ID != "" && owner != "" {
					owners[item.ID] = owner
				}
			}
		}
	}
	return resp, nil
}

// wrapHTTPClientWithLogOwnerCapture returns a shallow copy of src whose
// Transport wraps the underlying RoundTripper with logOwnerRoundTripper.
func wrapHTTPClientWithLogOwnerCapture(src *http.Client) *http.Client {
	var clone http.Client
	if src != nil {
		clone = *src
	}
	base := clone.Transport
	if base == nil {
		base = http.DefaultTransport
	}
	clone.Transport = &logOwnerRoundTripper{base: base}
	return &clone
}

// extractLogOwner extracts an explicit top-level user_id or entity_id from the
// log record's own Extra metadata. It NEVER inspects third-party content such
// as Data or Metrics. Returns empty string when the API omitted the owner.
func extractLogOwner(extra map[string]json.RawMessage) string {
	for _, k := range []string{"user_id", "entity_id"} {
		if raw, ok := extra[k]; ok {
			var s string
			if json.Unmarshal(raw, &s) == nil && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}

// verifyExecutionLogOwnership confirms that logID belongs to bc.userID using
// ONLY the log record's own top-level metadata (never third-party Data). If the
// record omits owner metadata, ownership is confirmed via a user-scoped
// QueryExecutions call AND the returned item's top-level owner is also checked.
func verifyExecutionLogOwnership(ctx context.Context, bc boundClient, logID string, entry composio.ExecutionLog) error {
	if entry.ID != logID {
		return sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("Execution log %q was not found.", logID),
			"Verify log_id using composio_list_execution_logs.",
		)
	}
	owner := extractLogOwner(entry.Extra)
	if owner != "" {
		if owner != bc.userID {
			return sdkmcp.NewToolError(
				"not_found",
				fmt.Sprintf("Execution log %q was not found for this user.", logID),
				"Use composio_list_execution_logs to inspect your own execution logs.",
			)
		}
		return nil
	}
	// Owner absent from GetExecution top-level fields: confirm via user-scoped query.
	qCtx, owners := withLogOwnersCapture(ctx)
	qRes, _, err := bc.client.Logs.QueryExecutions(qCtx, composio.ExecutionLogQueryRequest{
		Filters: []composio.ExecutionLogQueryRequestFiltersItem{
			{Field: "user_id", Operator: "eq", Value: bc.userID},
			{Field: "id", Operator: "eq", Value: logID},
		},
		Limit: float64Ptr(1),
	})
	if err != nil {
		return sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("Execution log %q ownership could not be verified for this user.", logID),
			"Use composio_list_execution_logs to inspect your own execution logs.",
		)
	}
	for _, item := range qRes.Logs {
		if item.ID != logID {
			continue
		}
		itemOwner := owners[item.ID]
		if itemOwner != bc.userID {
			return sdkmcp.NewToolError(
				"not_found",
				fmt.Sprintf("Execution log %q was not found for this user.", logID),
				"Use composio_list_execution_logs to inspect your own execution logs.",
			)
		}
		return nil
	}
	return sdkmcp.NewToolError(
		"not_found",
		fmt.Sprintf("Execution log %q was not found for this user.", logID),
		"Use composio_list_execution_logs to inspect your own execution logs.",
	)
}

// toolkitSlugOf returns the toolkit slug from a connected account toolkit ref.
func toolkitSlugOf(tk *composio.AuthConfigCreateResponseToolkit) string {
	if tk == nil {
		return ""
	}
	return tk.Slug
}

// connectedAccountStatusCategory classifies a connected account status into
// "active", "pending", or "needs_reauth".
func connectedAccountStatusCategory(status string, disabled bool) string {
	if disabled {
		return "needs_reauth"
	}
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "ACTIVE":
		return "active"
	case "INITIATED", "INITIALIZING":
		return "pending"
	default:
		return "needs_reauth"
	}
}

// isSensitiveKey reports whether a JSON property name indicates a secret,
// credential, or connect link that must never be returned.
func isSensitiveKey(key string) bool {
	lower := strings.ToLower(strings.TrimSpace(key))
	for _, frag := range sensitiveKeyFragments {
		if strings.Contains(lower, frag) {
			return true
		}
	}
	return false
}

// scrubText redacts sensitive tokens and masks URLs with query credentials.
func scrubText(s string) string {
	if s == "" {
		return ""
	}
	masked := sdkmcp.MaskSensitiveText(s)
	if strings.Contains(masked, "https://") || strings.Contains(masked, "http://") {
		words := strings.Fields(masked)
		changed := false
		for i, w := range words {
			trimmed := strings.Trim(w, ".,;:()[]\"'<>")
			if strings.HasPrefix(trimmed, "https://") || strings.HasPrefix(trimmed, "http://") {
				clean := sdkmcp.SanitizeURLForOutput(trimmed)
				if clean != trimmed {
					words[i] = strings.Replace(w, trimmed, clean, 1)
					changed = true
				}
			}
		}
		if changed {
			masked = strings.Join(words, " ")
		}
	}
	if len(masked) > maxStringPreviewLen {
		return masked[:maxStringPreviewLen] + "..."
	}
	return masked
}

// scrubJSONValue recursively redacts sensitive keys and masks secret strings in
// decoded JSON structures.
func scrubJSONValue(v any) any {
	switch val := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(val))
		for k, item := range val {
			if isSensitiveKey(k) {
				out[k] = "[REDACTED]"
				continue
			}
			out[k] = scrubJSONValue(item)
		}
		return out
	case []any:
		out := make([]any, len(val))
		for i, item := range val {
			out[i] = scrubJSONValue(item)
		}
		return out
	case string:
		return scrubText(val)
	default:
		return val
	}
}

// scrubRawJSON parses raw JSON and returns a redacted value safe for output.
func scrubRawJSON(raw json.RawMessage) any {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return nil
	}
	var decoded any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return scrubText(trimmed)
	}
	return scrubJSONValue(decoded)
}

// untrustedIfNonEmpty wraps non-empty text with sdkmcp.Untrusted after scrubbing.
func untrustedIfNonEmpty(label, value string) *sdkmcp.UntrustedText {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	u := sdkmcp.Untrusted(label, scrubText(value))
	return &u
}

// mapReadError translates Composio SDK errors from read operations into safe
// ToolErrors without leaking raw bodies or credentials.
func mapReadError(err error) error {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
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
				"The requested Composio resource was not found.",
				"Verify the identifier using the corresponding list tool.",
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
			return sdkmcp.UpstreamRejectionError(apiErr.StatusCode, apiErr.Code, apiErr.Message, extractAPIErrorDetails(apiErr)...)
		}
	}
	return &sdkmcp.ToolError{
		Code:      "upstream_error",
		Message:   "Failed to reach Composio API.",
		Hint:      "Check network connectivity and retry.",
		Retryable: true,
	}
}

// mapWriteError translates Composio SDK errors from write, delete, or execution
// operations into either uncertain_outcome (network, timeout, 5xx, unreadable
// write response) or a sanitized 4xx UpstreamRejectionError.
func mapWriteError(err error, checkTool string) error {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	var execErr *composio.ToolExecutionError
	if errors.As(err, &execErr) {
		return sdkmcp.NewToolError(
			"tool_execution_failed",
			fmt.Sprintf("Tool %q reported an execution failure (log_id=%s): %s", execErr.ToolSlug, execErr.LogID, scrubText(execErr.Message)),
			fmt.Sprintf("Inspect the log with %s using log_id=%s before retrying.", checkTool, execErr.LogID),
		)
	}
	statusCode := 0
	var apiErr *composio.APIError
	if errors.As(err, &apiErr) {
		statusCode = apiErr.StatusCode
	}
	hint := fmt.Sprintf("Check the current state with %s before retrying.", checkTool)
	if uncertain := sdkmcp.UncertainOutcomeError(err, statusCode, hint); uncertain != nil {
		return uncertain
	}
	return sdkmcp.UpstreamRejectionError(apiErr.StatusCode, apiErr.Code, apiErr.Message, extractAPIErrorDetails(apiErr)...)
}

// extractAPIErrorDetails returns sanitized detail strings from an *composio.APIError.
func extractAPIErrorDetails(apiErr *composio.APIError) []string {
	if apiErr == nil || len(apiErr.Errors) == 0 {
		return nil
	}
	out := make([]string, 0, len(apiErr.Errors))
	for _, item := range apiErr.Errors {
		part := strings.TrimSpace(item.Description)
		if item.Field != "" && part != "" {
			part = item.Field + ": " + part
		} else if part == "" {
			part = strings.TrimSpace(item.Code)
		}
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

// isRecipientKey reports whether a JSON argument name represents a recipient
// or destination identifier that must never be truncated in previews.
func isRecipientKey(key string) bool {
	switch strings.ToLower(strings.TrimSpace(key)) {
	case "to", "cc", "bcc", "recipient", "recipients", "email", "emails",
		"channel", "channel_id", "chat_id", "phone", "phone_number",
		"user_id", "assignee", "attendees", "destination", "target",
		"account_id", "connected_account_id":
		return true
	default:
		return false
	}
}

// scrubPreviewText redacts sensitive tokens/URLs without truncating.
func scrubPreviewText(s string) string {
	if s == "" {
		return ""
	}
	masked := sdkmcp.MaskSensitiveText(s)
	if strings.Contains(masked, "https://") || strings.Contains(masked, "http://") {
		words := strings.Fields(masked)
		changed := false
		for i, w := range words {
			trimmed := strings.Trim(w, ".,;:()[]\"'<>")
			if strings.HasPrefix(trimmed, "https://") || strings.HasPrefix(trimmed, "http://") {
				clean := sdkmcp.SanitizeURLForOutput(trimmed)
				if clean != trimmed {
					words[i] = strings.Replace(w, trimmed, clean, 1)
					changed = true
				}
			}
		}
		if changed {
			masked = strings.Join(words, " ")
		}
	}
	return masked
}

// scrubPreviewValue recursively scrubs argument values for confirmation
// previews, preserving recipient fields in full and explicitly stating how
// many characters were omitted when a non-recipient string is truncated.
func scrubPreviewValue(key string, v any) any {
	switch val := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(val))
		for k, item := range val {
			if isSensitiveKey(k) {
				out[k] = "[REDACTED]"
				continue
			}
			out[k] = scrubPreviewValue(k, item)
		}
		return out
	case []any:
		out := make([]any, len(val))
		for i, item := range val {
			out[i] = scrubPreviewValue(key, item)
		}
		return out
	case string:
		clean := scrubPreviewText(val)
		if !isRecipientKey(key) && len(clean) > maxPreviewArgLen {
			omitted := len(clean) - maxPreviewArgLen
			return fmt.Sprintf("%s... [truncated: %d chars omitted]", clean[:maxPreviewArgLen], omitted)
		}
		return clean
	default:
		return val
	}
}

// extractRawJSONObject extracts a named JSON object property from rawArgs
// without ever converting numbers through float64 (preserving 64-bit integer
// IDs verbatim via json.RawMessage and json.Number). Returns nil, nil when the
// property is absent or null.
func extractRawJSONObject(rawArgs json.RawMessage, fallback map[string]any, field string) (json.RawMessage, map[string]any, error) {
	if len(bytes.TrimSpace(rawArgs)) > 0 {
		var top map[string]json.RawMessage
		if err := json.Unmarshal(rawArgs, &top); err != nil {
			return nil, nil, sdkmcp.NewToolError("invalid_argument", fmt.Sprintf("Raw arguments for %q are not valid JSON.", field), "Pass a valid JSON object.")
		}
		rawVal, exists := top[field]
		if !exists {
			return nil, nil, nil
		}
		trimmed := bytes.TrimSpace(rawVal)
		if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
			return nil, nil, nil
		}
		dec := json.NewDecoder(bytes.NewReader(trimmed))
		dec.UseNumber()
		var decoded any
		_ = dec.Decode(&decoded)
		m, ok := decoded.(map[string]any)
		if !ok {
			return nil, nil, sdkmcp.NewToolError("invalid_argument", fmt.Sprintf("Parameter %q must be a JSON object.", field), "Pass a JSON object.")
		}
		return trimmed, m, nil
	}
	rawFallback, exists := fallback[field]
	if !exists || rawFallback == nil {
		return nil, nil, nil
	}
	m, ok := rawFallback.(map[string]any)
	if !ok {
		return nil, nil, sdkmcp.NewToolError("invalid_argument", fmt.Sprintf("Parameter %q must be a JSON object.", field), "Pass a JSON object.")
	}
	encoded, err := json.Marshal(m)
	if err != nil {
		return nil, nil, sdkmcp.NewToolError("invalid_argument", fmt.Sprintf("Parameter %q could not be encoded as JSON.", field), "Pass a valid JSON object.")
	}
	return encoded, m, nil
}

// formatSafeArguments formats a map[string]any for human confirmation previews
// in deterministic sorted key order, redacting any sensitive key values,
// preserving recipient fields in full, and reporting omitted length when cut.
func formatSafeArguments(args map[string]any) string {
	if len(args) == 0 {
		return "{}"
	}
	scrubbed := scrubPreviewValue("", args)
	b, err := json.MarshalIndent(scrubbed, "", "  ")
	if err != nil {
		return "{}"
	}
	return string(b)
}

// mustSchema marshals a JSON Schema map into json.RawMessage.
func mustSchema(schema map[string]any) json.RawMessage {
	b, err := json.Marshal(schema)
	if err != nil {
		panic(fmt.Sprintf("composiomcp: invalid tool input schema: %v", err))
	}
	return b
}

// sortedKeys returns the sorted keys of a string set.
func sortedKeys(m map[string]struct{}) []string {
	if len(m) == 0 {
		return nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
