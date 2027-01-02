package tasksmcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	tasks "github.com/promovaweb/go-sdk/connectors/composio/google-tasks"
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

// Limits enforced across Google Tasks read operations.
const (
	// defaultListLimit is the default page size for list_task_lists and list_tasks.
	defaultListLimit = 20
	// defaultFilteredLimit is the default limit for list_pending_tasks and list_overdue_tasks.
	defaultFilteredLimit = 50
	// maxListLimit is the maximum page size accepted by list tools.
	maxListLimit = 100
	// maxListPages caps automatic pagination in filtered list tools.
	maxListPages = 20
	// maxErrorTextLen caps sanitized upstream error messages.
	maxErrorTextLen = 280
	// statusNeedsAction is the Google Tasks status for open tasks.
	statusNeedsAction = "needsAction"
	// statusCompleted is the Google Tasks status for completed tasks.
	statusCompleted = "completed"
	// maxTaskTitleChars is the Google Tasks API maximum character length for task and list titles.
	maxTaskTitleChars = 1024
	// maxTaskNotesChars is the Google Tasks API maximum character length for task notes.
	maxTaskNotesChars = 8192
)

// mustSchema marshals a JSON Schema map into json.RawMessage.
func mustSchema(schema map[string]any) json.RawMessage {
	data, err := json.Marshal(schema)
	if err != nil {
		panic(fmt.Sprintf("tasksmcp: invalid schema: %v", err))
	}
	return data
}

// resolveAccount extracts the optional "account" argument and resolves the
// caller's registered Google Tasks account from reg.
func resolveAccount(reg *AccountRegistry, call sdkmcp.ToolCall) (resolvedAccount, error) {
	alias, err := call.String("account")
	if err != nil {
		return resolvedAccount{}, err
	}
	return reg.Resolve(call.Identity.Subject, alias)
}

// verifyConnectedAccountOwnership confirms server-side that bc.connectedAccountID
// belongs to bc.userID and targets the Google Tasks toolkit.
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
		if !strings.EqualFold(slug, googleTasksToolkitSlug) {
			return sdkmcp.NewToolError(
				"permission_denied",
				fmt.Sprintf("Connected account %q is not a Google Tasks connection.", bc.connectedAccountID),
				"Register a Composio connected account for the googletasks toolkit.",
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

// resolveAccountAndVerify resolves the caller's Google Tasks account and
// verifies server-side ownership of the Composio connected account before any
// Google Tasks call.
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

// validateIdentifier rejects empty identifiers, control characters, path
// separators, query/fragment delimiters, percent-encoding, and traversal.
func validateIdentifier(field, raw string) (string, error) {
	id := strings.TrimSpace(raw)
	if id == "" {
		return "", sdkmcp.NewToolError(
			"invalid_arguments",
			fmt.Sprintf("Parameter %q is required.", field),
			fmt.Sprintf("Provide a valid %s identifier.", field),
		)
	}
	if strings.Contains(id, "..") || strings.ContainsAny(id, "/\\?#%") {
		return "", sdkmcp.NewToolError(
			"invalid_arguments",
			fmt.Sprintf("Parameter %q contains forbidden characters.", field),
			fmt.Sprintf("Provide a plain %s identifier without path or query characters.", field),
		)
	}
	for _, r := range id {
		if r < 0x20 || r == 0x7f {
			return "", sdkmcp.NewToolError(
				"invalid_arguments",
				fmt.Sprintf("Parameter %q contains control characters.", field),
				fmt.Sprintf("Provide a plain %s identifier.", field),
			)
		}
	}
	return id, nil
}

// resolveTaskListID reads an optional "task_list_id" argument, defaulting to
// tasks.DefaultTaskListID ("@default") when omitted.
func resolveTaskListID(call sdkmcp.ToolCall, required bool) (string, error) {
	raw, err := call.String("task_list_id")
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(raw) == "" {
		if required {
			return validateIdentifier("task_list_id", "")
		}
		return tasks.DefaultTaskListID, nil
	}
	return validateIdentifier("task_list_id", raw)
}

// resolveBoundedLimit reads an optional integer "limit" parameter bounded
// between 1 and maxListLimit, falling back to fallback when omitted.
func resolveBoundedLimit(call sdkmcp.ToolCall, fallback int) (int, error) {
	ptr, err := call.IntPtr("limit")
	if err != nil {
		return 0, err
	}
	if ptr == nil {
		return fallback, nil
	}
	val := *ptr
	if val < 1 || val > maxListLimit {
		return 0, sdkmcp.NewToolError(
			"invalid_arguments",
			fmt.Sprintf("Parameter \"limit\" must be between 1 and %d (got %d).", maxListLimit, val),
			fmt.Sprintf("Pass a limit between 1 and %d.", maxListLimit),
		)
	}
	return val, nil
}

// parseOptionalDateArg reads an optional YYYY-MM-DD argument and validates it
// as a real calendar date.
func parseOptionalDateArg(call sdkmcp.ToolCall, field string) (*tasks.Date, error) {
	raw, err := call.String(field)
	if err != nil {
		return nil, err
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	if len(trimmed) > 10 && (trimmed[10] == 'T' || trimmed[10] == 't' || trimmed[10] == ' ') {
		if _, dateErr := tasks.ParseDate(trimmed[:10]); dateErr == nil {
			return nil, sdkmcp.NewToolError(
				"invalid_arguments",
				fmt.Sprintf("Parameter %q includes a time component, but Google Tasks API stores only the calendar date (UTC midnight) and discards time-of-day.", field),
				fmt.Sprintf("Pass %s as a date only in YYYY-MM-DD format (for example, %s).", field, trimmed[:10]),
			)
		}
	}
	d, err := tasks.ParseDate(trimmed)
	if err != nil {
		return nil, sdkmcp.NewToolError(
			"invalid_arguments",
			fmt.Sprintf("Parameter %q must be a valid YYYY-MM-DD date.", field),
			fmt.Sprintf("Pass %s in YYYY-MM-DD format (for example, 2027-01-15).", field),
		)
	}
	return &d, nil
}

// untrustedText masks sensitive tokens in raw and wraps non-empty text in
// sdkmcp.Untrusted so external Google Tasks content is never treated as
// instructions.
func untrustedText(source, raw string) *sdkmcp.UntrustedText {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	masked := sdkmcp.MaskSensitiveText(raw)
	u := sdkmcp.Untrusted(source, masked)
	return &u
}

// sanitizeUpstreamMessage masks sensitive tokens and truncates upstream error
// text so secrets and oversized payloads never leak into ToolErrors.
func sanitizeUpstreamMessage(s string) string {
	masked := strings.TrimSpace(sdkmcp.MaskSensitiveText(s))
	if len(masked) <= maxErrorTextLen {
		return masked
	}
	cut := maxErrorTextLen
	for cut > 0 && !utf8.RuneStart(masked[cut]) {
		cut--
	}
	return masked[:cut] + "..."
}

// mapReadError translates Google Tasks and Composio SDK errors from read
// operations into safe ToolErrors without leaking secrets.
func mapReadError(err error) error {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	var provErr *tasks.ProviderError
	if errors.As(err, &provErr) {
		switch provErr.Status {
		case http.StatusNotFound:
			return sdkmcp.NewToolError(
				"not_found",
				"The requested Google Tasks resource was not found.",
				"Verify the task list or task identifier using the list tools.",
			)
		case http.StatusForbidden:
			return sdkmcp.NewToolError(
				"permission_denied",
				"The connected Google Tasks account does not have permission for this operation.",
				"Check the Google Tasks OAuth scopes on the Composio connected account.",
			)
		case http.StatusTooManyRequests:
			return &sdkmcp.ToolError{
				Code:      "rate_limited",
				Message:   "Google Tasks API rate limit reached.",
				Hint:      "Wait briefly and try again.",
				Retryable: true,
			}
		default:
			if provErr.Status >= 500 {
				return &sdkmcp.ToolError{
					Code:      "upstream_unavailable",
					Message:   fmt.Sprintf("Google Tasks API returned HTTP %d.", provErr.Status),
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
			fmt.Sprintf("Google Tasks tool execution failed: %s", sanitizeUpstreamMessage(execErr.Message)),
			"Verify the request parameters and Google Tasks connection status.",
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
		Message:   "Failed to reach Google Tasks through Composio.",
		Hint:      "Check network connectivity and retry.",
		Retryable: true,
	}
}

// decodedTaskList represents one Google Tasks list decoded from Composio data.
type decodedTaskList struct {
	// ID is the task list identifier.
	ID string
	// Title is the task list title.
	Title string
	// Updated is the last modification timestamp.
	Updated string
	// SelfLink is the Google Tasks API link when present.
	SelfLink string
}

// decodedTaskListsPage represents one page of task lists returned by Google Tasks.
type decodedTaskListsPage struct {
	// Items holds the decoded task lists.
	Items []decodedTaskList
	// NextPageToken is the pagination cursor when more pages exist.
	NextPageToken string
	// Truncated reports whether upstream flagged truncation.
	Truncated bool
	// TotalReported holds an explicit upstream total count when present (> 0).
	TotalReported int
}

// decodedTask represents one Google Tasks item decoded from Composio data.
type decodedTask struct {
	// ID is the task identifier.
	ID string
	// Title is the task title.
	Title string
	// Notes is the task notes body.
	Notes string
	// Status is "needsAction" or "completed".
	Status string
	// Due is the calendar due date (YYYY-MM-DD) when present.
	Due string
	// Completed is the completion timestamp when present.
	Completed string
	// Parent is the parent task identifier when present.
	Parent string
	// Position is the task ordering position.
	Position string
	// Updated is the last modification timestamp.
	Updated string
	// WebViewLink is the external Google Tasks web link when present.
	WebViewLink string
	// Hidden reports whether the task is hidden from the default view.
	Hidden bool
	// Deleted reports whether the task is marked deleted.
	Deleted bool
	// Assigned reports whether the task carries Google Tasks assignmentInfo (Docs/Chat).
	Assigned bool
	// AssignmentSurface is the assignmentInfo surfaceType (e.g. "DOCUMENT", "SPACE") when assigned.
	AssignmentSurface string
}

// decodedTasksPage represents one page of tasks returned by Google Tasks.
type decodedTasksPage struct {
	// Items holds the decoded tasks.
	Items []decodedTask
	// NextPageToken is the pagination cursor when more pages exist.
	NextPageToken string
	// Truncated reports whether upstream flagged truncation.
	Truncated bool
	// TotalReported holds an explicit upstream total count when present (> 0).
	TotalReported int
}

// unwrapDataObject decodes raw JSON and unwraps common Composio envelopes
// ("response_data", "data", "task", "tasklist", "task_list") into a flat map.
func unwrapDataObject(raw json.RawMessage) map[string]json.RawMessage {
	obj := decodeJSONObject(raw)
	if obj == nil {
		return nil
	}
	for _, key := range []string{"response_data", "data", "task", "tasklist", "task_list"} {
		if inner, ok := obj[key]; ok {
			if nested := decodeJSONObject(inner); nested != nil {
				return nested
			}
		}
	}
	return obj
}

// decodeJSONObject parses raw JSON into a map when raw is a JSON object.
func decodeJSONObject(raw json.RawMessage) map[string]json.RawMessage {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" || trimmed[0] != '{' {
		return nil
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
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
		if err := json.Unmarshal(raw, &s); err == nil && s != "" {
			return s
		}
	}
	return ""
}

// firstJSONBool returns the first boolean value among keys in obj.
func firstJSONBool(obj map[string]json.RawMessage, keys ...string) bool {
	for _, k := range keys {
		raw, ok := obj[k]
		if !ok {
			continue
		}
		var b bool
		if err := json.Unmarshal(raw, &b); err == nil {
			return b
		}
	}
	return false
}

// firstJSONPositiveInt returns the first positive integer among keys in obj,
// or 0 when absent or invalid.
func firstJSONPositiveInt(obj map[string]json.RawMessage, keys ...string) int {
	for _, k := range keys {
		raw, ok := obj[k]
		if !ok {
			continue
		}
		var n int
		if err := json.Unmarshal(raw, &n); err == nil && n > 0 {
			return n
		}
		var s string
		if err := json.Unmarshal(raw, &s); err == nil {
			if parsed, convErr := strconv.Atoi(strings.TrimSpace(s)); convErr == nil && parsed > 0 {
				return parsed
			}
		}
	}
	return 0
}

// normalizeDueDate extracts a YYYY-MM-DD calendar date from a Google Tasks due
// field (either RFC 3339 timestamp or plain YYYY-MM-DD).
func normalizeDueDate(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) < 10 {
		return ""
	}
	candidate := trimmed[:10]
	if _, err := tasks.ParseDate(candidate); err != nil {
		return ""
	}
	return candidate
}

// decodeTaskListObject decodes a single Google Tasks list object from raw JSON.
func decodeTaskListObject(raw json.RawMessage) (decodedTaskList, bool) {
	obj := unwrapDataObject(raw)
	if obj == nil {
		return decodedTaskList{}, false
	}
	tl := decodedTaskList{
		ID:       strings.TrimSpace(firstJSONString(obj, "id")),
		Title:    firstJSONString(obj, "title"),
		Updated:  firstJSONString(obj, "updated"),
		SelfLink: firstJSONString(obj, "selfLink", "self_link"),
	}
	return tl, tl.ID != ""
}

// decodeTaskListsPage decodes a paginated task lists payload from Composio.
func decodeTaskListsPage(raw json.RawMessage) decodedTaskListsPage {
	obj := unwrapDataObject(raw)
	if obj == nil {
		return decodedTaskListsPage{}
	}
	page := decodedTaskListsPage{
		NextPageToken: strings.TrimSpace(firstJSONString(obj, "nextPageToken", "next_page_token")),
		Truncated:     firstJSONBool(obj, "truncated", "hasMore", "has_more"),
		TotalReported: firstJSONPositiveInt(obj, "total", "totalItems", "total_items"),
	}
	for _, key := range []string{"items", "tasklists", "task_lists"} {
		arrRaw, ok := obj[key]
		if !ok {
			continue
		}
		var elems []json.RawMessage
		if err := json.Unmarshal(arrRaw, &elems); err != nil {
			continue
		}
		for _, elem := range elems {
			if tl, ok := decodeTaskListObject(elem); ok {
				page.Items = append(page.Items, tl)
			}
		}
		break
	}
	return page
}

// decodeTaskObject decodes a single Google Tasks item from raw JSON.
func decodeTaskObject(raw json.RawMessage) (decodedTask, bool) {
	obj := unwrapDataObject(raw)
	if obj == nil {
		return decodedTask{}, false
	}
	t := decodedTask{
		ID:          strings.TrimSpace(firstJSONString(obj, "id")),
		Title:       firstJSONString(obj, "title"),
		Notes:       firstJSONString(obj, "notes"),
		Status:      firstJSONString(obj, "status"),
		Due:         normalizeDueDate(firstJSONString(obj, "due")),
		Completed:   firstJSONString(obj, "completed"),
		Parent:      firstJSONString(obj, "parent"),
		Position:    firstJSONString(obj, "position"),
		Updated:     firstJSONString(obj, "updated"),
		WebViewLink: firstJSONString(obj, "webViewLink", "web_view_link"),
		Hidden:      firstJSONBool(obj, "hidden"),
		Deleted:     firstJSONBool(obj, "deleted"),
	}
	if rawAI, ok := obj["assignmentInfo"]; ok {
		if aiObj := decodeJSONObject(rawAI); aiObj != nil {
			t.Assigned = true
			t.AssignmentSurface = strings.ToUpper(strings.TrimSpace(firstJSONString(aiObj, "surfaceType", "surface_type")))
			if t.AssignmentSurface == "" {
				t.AssignmentSurface = "ASSIGNED"
			}
		}
	}
	return t, t.ID != ""
}

// decodeTasksPage decodes a paginated tasks payload from Composio.
func decodeTasksPage(raw json.RawMessage) decodedTasksPage {
	obj := unwrapDataObject(raw)
	if obj == nil {
		return decodedTasksPage{}
	}
	page := decodedTasksPage{
		NextPageToken: strings.TrimSpace(firstJSONString(obj, "nextPageToken", "next_page_token")),
		Truncated:     firstJSONBool(obj, "truncated", "hasMore", "has_more"),
		TotalReported: firstJSONPositiveInt(obj, "total", "totalItems", "total_items"),
	}
	for _, key := range []string{"items", "tasks"} {
		arrRaw, ok := obj[key]
		if !ok {
			continue
		}
		var elems []json.RawMessage
		if err := json.Unmarshal(arrRaw, &elems); err != nil {
			continue
		}
		for _, elem := range elems {
			if item, ok := decodeTaskObject(elem); ok {
				page.Items = append(page.Items, item)
			}
		}
		break
	}
	return page
}

// formatTaskListOutput converts a decodedTaskList into a tool response map
// with external title and link wrapped as Untrusted.
func formatTaskListOutput(tl decodedTaskList) map[string]any {
	out := map[string]any{
		"id":      tl.ID,
		"updated": tl.Updated,
	}
	if u := untrustedText("google-tasks:task_list_title", tl.Title); u != nil {
		out["title"] = u
	}
	if u := untrustedText("google-tasks:task_list_link", tl.SelfLink); u != nil {
		out["self_link"] = u
	}
	return out
}

// formatTaskOutput converts a decodedTask into a tool response map with
// external title, notes, and web link wrapped as Untrusted.
func formatTaskOutput(t decodedTask) map[string]any {
	out := map[string]any{
		"id":        t.ID,
		"status":    t.Status,
		"due":       t.Due,
		"completed": t.Completed,
		"parent":    t.Parent,
		"position":  t.Position,
		"updated":   t.Updated,
		"hidden":    t.Hidden,
		"deleted":   t.Deleted,
	}
	if u := untrustedText("google-tasks:task_title", t.Title); u != nil {
		out["title"] = u
	}
	if u := untrustedText("google-tasks:task_notes", t.Notes); u != nil {
		out["notes"] = u
	}
	if u := untrustedText("google-tasks:task_link", t.WebViewLink); u != nil {
		out["web_view_link"] = u
	}
	return out
}

// isPageComplete reports whether a single-page upstream response represents
// the complete result set.
func isPageComplete(itemCount, totalReported int, nextPageToken string, truncated bool) bool {
	if nextPageToken != "" || truncated {
		return false
	}
	if totalReported > 0 && itemCount < totalReported {
		return false
	}
	return true
}

// formatAccountDisplay formats the account alias and optional human label for
// confirmation previews, omitting empty parentheses when no label is set.
func formatAccountDisplay(acc resolvedAccount) string {
	if strings.TrimSpace(acc.Label) == "" {
		return sdkmcp.QuotePreviewLabel(acc.Alias)
	}
	return fmt.Sprintf("%s (%s)", sdkmcp.QuotePreviewLabel(acc.Alias), sdkmcp.QuotePreviewLabel(acc.Label))
}

// formatTaskListLabel formats a task list title and ID for confirmation previews.
func formatTaskListLabel(tl decodedTaskList) string {
	title := "(untitled)"
	if strings.TrimSpace(tl.Title) != "" {
		title = sdkmcp.QuotePreviewLabel(tl.Title)
	}
	return fmt.Sprintf("%s (%s)", title, tl.ID)
}

// formatTaskLabel formats a task title and ID for confirmation previews.
func formatTaskLabel(t decodedTask) string {
	title := "(untitled)"
	if strings.TrimSpace(t.Title) != "" {
		title = sdkmcp.QuotePreviewLabel(t.Title)
	}
	return fmt.Sprintf("%s (%s)", title, t.ID)
}

// formatPreviewField renders a single-line field with QuotePreviewLabel or a
// multi-line field with FormatPreviewBody, showing "(none)" when empty.
func formatPreviewField(label, value string) string {
	if strings.TrimSpace(value) == "" {
		return fmt.Sprintf("%s: (none)", label)
	}
	if strings.ContainsAny(value, "\n\r") {
		return sdkmcp.FormatPreviewBody(label, value)
	}
	return fmt.Sprintf("%s: %s", label, sdkmcp.QuotePreviewLabel(value))
}

// validateOptionalIdentifier reads an optional string argument and validates it
// as a plain Google Tasks identifier when non-empty.
func validateOptionalIdentifier(call sdkmcp.ToolCall, field string) (string, error) {
	raw, err := call.String(field)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(raw) == "" {
		return "", nil
	}
	return validateIdentifier(field, raw)
}

// validateRequiredTitle reads a required non-empty "title" parameter and
// enforces the Google Tasks API 1,024-character Unicode limit.
func validateRequiredTitle(call sdkmcp.ToolCall) (string, error) {
	raw, err := call.String("title")
	if err != nil {
		return "", err
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", sdkmcp.NewToolError(
			"invalid_arguments",
			`Parameter "title" is required.`,
			"Provide a non-empty title.",
		)
	}
	if utf8.RuneCountInString(trimmed) > maxTaskTitleChars {
		return "", sdkmcp.NewToolError(
			"invalid_arguments",
			fmt.Sprintf(`Parameter "title" exceeds the Google Tasks API limit of %d characters.`, maxTaskTitleChars),
			fmt.Sprintf("Shorten title to %d characters or fewer.", maxTaskTitleChars),
		)
	}
	return trimmed, nil
}

// validateNotesLength enforces the Google Tasks API 8,192-character Unicode
// limit on task notes.
func validateNotesLength(notes string) error {
	if utf8.RuneCountInString(notes) > maxTaskNotesChars {
		return sdkmcp.NewToolError(
			"invalid_arguments",
			fmt.Sprintf(`Parameter "notes" exceeds the Google Tasks API limit of %d characters.`, maxTaskNotesChars),
			fmt.Sprintf("Shorten notes to %d characters or fewer.", maxTaskNotesChars),
		)
	}
	return nil
}

// formatAssignmentSurface returns a human-readable label for a Google Tasks
// assignmentInfo surfaceType.
func formatAssignmentSurface(surface string) string {
	switch strings.ToUpper(strings.TrimSpace(surface)) {
	case "DOCUMENT":
		return "Google Docs"
	case "SPACE":
		return "Google Chat"
	default:
		return "external assignment surface"
	}
}

// formatAssignedTaskWarning returns a prominent warning line when a task was
// assigned from Google Docs or Google Chat.
func formatAssignedTaskWarning(t decodedTask, consequence string) string {
	if !t.Assigned {
		return ""
	}
	return fmt.Sprintf(
		"\nWARNING: ASSIGNED TASK (%s): per Google Tasks API documentation, %s",
		formatAssignmentSurface(t.AssignmentSurface),
		consequence,
	)
}

// summarizeSubtasks lists tasks in listID to count direct subtasks of
// parentTaskID and describe what will happen to them (or "unknown" on error).
func summarizeSubtasks(ctx context.Context, cli *tasks.Client, listID, parentTaskID, effectNote string) string {
	showCompleted := true
	showHidden := true
	maxRes := int64(maxListLimit)
	res, _, err := cli.ListTasks(ctx, tasks.ListTasksParams{
		TasklistID:    listID,
		MaxResults:    &maxRes,
		ShowCompleted: &showCompleted,
		ShowHidden:    &showHidden,
	})
	if err != nil {
		return fmt.Sprintf("unknown (could not list tasks to verify subtasks; %s)", effectNote)
	}
	page := decodeTasksPage(res.Data)
	complete := isPageComplete(len(page.Items), page.TotalReported, page.NextPageToken, page.Truncated)
	var subs []decodedTask
	for _, item := range page.Items {
		if item.Parent == parentTaskID {
			subs = append(subs, item)
		}
	}
	if len(subs) == 0 && complete {
		return "0 subtasks"
	}
	var summary string
	if complete {
		summary = fmt.Sprintf("%d subtask(s) (%s)", len(subs), effectNote)
	} else {
		summary = fmt.Sprintf("at least %d subtask(s) (paginated; more subtasks may exist; %s)", len(subs), effectNote)
	}
	if len(subs) > 0 {
		const maxSample = 5
		sample := make([]string, 0, min(len(subs), maxSample))
		for i, sub := range subs {
			if i >= maxSample {
				break
			}
			sample = append(sample, formatTaskLabel(sub))
		}
		if len(subs) > maxSample || !complete {
			summary += fmt.Sprintf(" [including: %s, ...]", strings.Join(sample, ", "))
		} else {
			summary += fmt.Sprintf(" [%s]", strings.Join(sample, ", "))
		}
	}
	return summary
}

// verifyActionConfirmation verifies that a delete or clear operation returned
// a valid confirmation (non-empty LogID or explicit positive status without
// negative flags, error fields, or mismatched ID); returns uncertain_outcome otherwise.
func verifyActionConfirmation(res tasks.ToolResult, expectedID, action string) error {
	obj := unwrapDataObject(res.Data)
	if obj != nil {
		for _, k := range []string{"success", "deleted", "cleared"} {
			if raw, ok := obj[k]; ok {
				var b bool
				if json.Unmarshal(raw, &b) == nil && !b {
					return sdkmcp.NewToolError(
						"uncertain_outcome",
						fmt.Sprintf("Google Tasks %s response reported %s=false.", action, k),
						"Inspect the task list before retrying.",
					)
				}
			}
		}
		if firstJSONString(obj, "error", "error_message") != "" {
			return sdkmcp.NewToolError(
				"uncertain_outcome",
				fmt.Sprintf("Google Tasks %s response included an error payload.", action),
				"Inspect the task list before retrying.",
			)
		}
		if gotID := strings.TrimSpace(firstJSONString(obj, "id")); gotID != "" && expectedID != "" && gotID != expectedID {
			return sdkmcp.NewToolError(
				"uncertain_outcome",
				fmt.Sprintf("Google Tasks %s response returned mismatched ID %q (expected %q).", action, gotID, expectedID),
				"Inspect the task list before retrying.",
			)
		}
		if firstJSONBool(obj, "success", "deleted", "cleared") {
			return nil
		}
	}
	if strings.TrimSpace(res.LogID) != "" {
		return nil
	}
	return sdkmcp.NewToolError(
		"uncertain_outcome",
		fmt.Sprintf("Google Tasks %s response lacked execution confirmation.", action),
		"Inspect the task list before retrying.",
	)
}

// parseOptionalDueRFC3339 reads an optional YYYY-MM-DD date and returns both
// its calendar date string and RFC 3339 representation for Google Tasks.
func parseOptionalDueRFC3339(call sdkmcp.ToolCall, field string) (string, string, error) {
	d, err := parseOptionalDateArg(call, field)
	if err != nil || d == nil {
		return "", "", err
	}
	return d.String(), d.RFC3339MidnightUTC(), nil
}

// fetchTaskListStrict fetches a task list by ID and verifies that the returned
// ID is non-empty and matches taskListID (unless taskListID is "@default").
func fetchTaskListStrict(ctx context.Context, cli *tasks.Client, taskListID string) (decodedTaskList, error) {
	res, _, err := cli.GetTaskList(ctx, tasks.GetTaskListParams{TasklistID: taskListID})
	if err != nil {
		return decodedTaskList{}, mapReadError(err)
	}
	tl, ok := decodeTaskListObject(res.Data)
	if !ok || (taskListID != tasks.DefaultTaskListID && tl.ID != taskListID) {
		return decodedTaskList{}, sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("Google Tasks list %q was not found or returned a mismatched ID.", taskListID),
			"Verify task_list_id with tasks_list_task_lists.",
		)
	}
	return tl, nil
}

// fetchTaskStrict fetches a task by list and task ID and verifies that the
// returned task ID matches taskID.
func fetchTaskStrict(ctx context.Context, cli *tasks.Client, taskListID, taskID string) (decodedTask, error) {
	res, _, err := cli.GetTask(ctx, tasks.GetTaskParams{
		TasklistID: taskListID,
		TaskID:     taskID,
	})
	if err != nil {
		return decodedTask{}, mapReadError(err)
	}
	t, ok := decodeTaskObject(res.Data)
	if !ok || t.ID != taskID {
		return decodedTask{}, sdkmcp.NewToolError(
			"not_found",
			fmt.Sprintf("Google Task %q was not found in list %q or returned a mismatched ID.", taskID, taskListID),
			"Verify task_id and task_list_id with tasks_list_tasks.",
		)
	}
	return t, nil
}

// mapWriteError translates write/delete errors into safe ToolErrors, always
// returning uncertain_outcome for 5xx, transport, or unreadable write responses
// so callers never blindly retry an unconfirmed mutation.
func mapWriteError(err error) error {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	if errors.Is(err, composio.ErrWriteResponseUnreadable) {
		return sdkmcp.NewToolError(
			"uncertain_outcome",
			"Write response from Google Tasks could not be read; the change may have been applied.",
			"Inspect the task list before retrying.",
		)
	}
	var provErr *tasks.ProviderError
	if errors.As(err, &provErr) {
		if provErr.Status >= 500 {
			return sdkmcp.NewToolError(
				"uncertain_outcome",
				fmt.Sprintf("Google Tasks API returned HTTP %d during a write operation; outcome is uncertain.", provErr.Status),
				"Inspect the task list before retrying.",
			)
		}
		return mapReadError(err)
	}
	var apiErr *composio.APIError
	if errors.As(err, &apiErr) {
		if apiErr.StatusCode >= 500 {
			return sdkmcp.NewToolError(
				"uncertain_outcome",
				fmt.Sprintf("Composio returned HTTP %d during a write operation; outcome is uncertain.", apiErr.StatusCode),
				"Inspect the task list before retrying.",
			)
		}
		return mapReadError(err)
	}
	var execErr *composio.ToolExecutionError
	if errors.As(err, &execErr) {
		return mapReadError(err)
	}
	return sdkmcp.NewToolError(
		"uncertain_outcome",
		"Write operation ended with a transport or context error; outcome is uncertain.",
		"Inspect the task list before retrying.",
	)
}

// validateTaskWriteResult decodes a task returned by a write operation and
// returns uncertain_outcome when the ID is missing or mismatches expectedID.
func validateTaskWriteResult(raw json.RawMessage, expectedID, action string) (decodedTask, error) {
	t, ok := decodeTaskObject(raw)
	if !ok || (expectedID != "" && t.ID != expectedID) {
		return decodedTask{}, sdkmcp.NewToolError(
			"uncertain_outcome",
			fmt.Sprintf("Google Tasks %s response did not return the expected task ID.", action),
			"Inspect the task list with tasks_list_tasks before retrying.",
		)
	}
	return t, nil
}

// validateTaskListWriteResult decodes a task list returned by a write operation
// and returns uncertain_outcome when the ID is missing or mismatches expectedID.
func validateTaskListWriteResult(raw json.RawMessage, expectedID, action string) (decodedTaskList, error) {
	tl, ok := decodeTaskListObject(raw)
	if !ok || (expectedID != "" && tl.ID != expectedID) {
		return decodedTaskList{}, sdkmcp.NewToolError(
			"uncertain_outcome",
			fmt.Sprintf("Google Tasks %s response did not return the expected task list ID.", action),
			"Inspect your lists with tasks_list_task_lists before retrying.",
		)
	}
	return tl, nil
}
