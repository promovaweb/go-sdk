package zoom

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// Bounds applied when formatting [*ProviderError.Error] so error strings stay
// concise and safe for logs.
const (
	// maxErrorStringBytes limits the total formatted length of [*ProviderError.Error].
	maxErrorStringBytes = 512
	// maxErrorLogIDBytes limits the log_id suffix length in [*ProviderError.Error].
	maxErrorLogIDBytes = 64
)

// ErrProviderAPI matches any [*ProviderError] returned when a Zoom tool
// execution fails due to an upstream Zoom API error rather than a
// Composio platform error.
var ErrProviderAPI = errors.New("zoom: Zoom API error")

// ErrUnrecognizedResponse is returned by high-level helpers when a tool
// execution succeeded with a response shape that the helper could not
// recognize. Inspect Raw and LogID on the returned result for the original
// payload.
var ErrUnrecognizedResponse = errors.New("zoom: unrecognized tool response")

// ErrMeetingResultUncertain is returned by [Client.ScheduleMeeting] when the
// write call succeeded without returning a meeting identifier or join URL.
// Check whether the meeting was created before retrying.
var ErrMeetingResultUncertain = errors.New("zoom: meeting creation response lacked an identifier; verify whether the meeting was created before retrying")

// ErrConfirmationRequired is returned when a destructive or irreversible helper
// operation is called without its explicit confirmation flag set to true.
var ErrConfirmationRequired = errors.New("zoom: explicit confirmation is required for this destructive action")

// ErrRepeatedPageToken is returned by paginated helpers when the server repeats
// a pagination token, preventing an infinite loop. Partial items, LogIDs, and
// Raws read before the repeated token are returned alongside this error.
var ErrRepeatedPageToken = errors.New("zoom: pagination token repeated by server")

// ErrInstanceNotFound is returned by [Client.MeetingSummary] when a numeric
// meeting ID has no ended past meeting instances available.
var ErrInstanceNotFound = errors.New("zoom: no past meeting instances found")

// ProviderError represents a failure that originated in the Zoom API
// while executing a Composio Zoom tool. It wraps the underlying
// [*composio.ToolExecutionError] (which already redacts request secrets and
// personal data) and adds upstream provider fields such as Code and Status.
type ProviderError struct {
	// ToolSlug is the executed Zoom tool slug.
	ToolSlug string
	// LogID is the Composio execution log identifier for debugging.
	LogID string
	// Message is the sanitized error message reported by the execution.
	Message string
	// Code is the upstream error code or reason extracted from the provider
	// payload when available.
	Code string
	// Status is the upstream HTTP status code when reported.
	Status int
	// Data holds the raw JSON data payload returned alongside the failure,
	// already redacted of request secrets by the Composio base client.
	Data json.RawMessage
	// Err is the underlying [*composio.ToolExecutionError].
	Err *composio.ToolExecutionError
}

// Unwrap returns the underlying [*composio.ToolExecutionError] so callers can
// inspect it with [errors.Is] and [errors.As].
func (e *ProviderError) Unwrap() error {
	if e == nil || e.Err == nil {
		return nil
	}
	return e.Err
}

// Is reports whether target matches [ErrProviderAPI] or
// [composio.ErrProviderError].
func (e *ProviderError) Is(target error) bool {
	return target == ErrProviderAPI || target == composio.ErrProviderError
}

// Error implements the error interface with bounded length, sanitized text, and
// Zoom secret redaction.
func (e *ProviderError) Error() string {
	var b strings.Builder
	b.WriteString("zoom: ")
	if slug := sanitizeErrorText(e.ToolSlug); slug != "" {
		b.WriteString(slug)
	} else {
		b.WriteString("tool")
	}
	b.WriteString(" failed [zoom")
	if code := sanitizeErrorText(e.Code); code != "" {
		b.WriteString(" ")
		b.WriteString(code)
	} else if e.Status > 0 {
		b.WriteString(" ")
		b.WriteString(strconv.Itoa(e.Status))
	}
	b.WriteString("]")
	if msg := sanitizeErrorText(redactZoomSecrets(e.Message)); msg != "" {
		b.WriteString(": ")
		b.WriteString(msg)
	}
	var suffix string
	if logID := sanitizeErrorText(e.LogID); logID != "" {
		suffix = " (log_id=" + truncateUTF8(logID, maxErrorLogIDBytes) + ")"
	}
	head := b.String()
	if len(head)+len(suffix) <= maxErrorStringBytes {
		return head + suffix
	}
	return truncateUTF8(head, maxErrorStringBytes-len(suffix)) + suffix
}

// String implements [fmt.Stringer] using the redacted error message.
func (e *ProviderError) String() string {
	if e == nil {
		return "<nil>"
	}
	return e.Error()
}

// GoString implements [fmt.GoStringer] without exposing raw payloads or secrets.
func (e *ProviderError) GoString() string {
	if e == nil {
		return "(*zoom.ProviderError)(nil)"
	}
	return fmt.Sprintf("&zoom.ProviderError{ToolSlug:%q, LogID:%q, Code:%q, Status:%d, Message:%q, Data:%s}",
		e.ToolSlug, e.LogID, e.Code, e.Status, sanitizeErrorText(redactZoomSecrets(e.Message)), redactedPlaceholder)
}

// classifyError inspects err from [composio.ToolsService.Execute] and wraps
// Zoom API failures in [*ProviderError] while leaving Composio
// platform errors untouched.
func classifyError(err error) error {
	var toolErr *composio.ToolExecutionError
	if !errors.As(err, &toolErr) {
		return err
	}

	lowerMsg := strings.ToLower(toolErr.Message)
	composioHints := []string{
		"connected account",
		"connected_account",
		"auth config",
		"auth_config",
		"composio",
		"tool not found",
		"invalid tool",
		"missing required parameter",
		"input validation",
		"managed_app",
		"7800",
	}
	for _, hint := range composioHints {
		if strings.Contains(lowerMsg, hint) {
			return err
		}
	}

	var probe struct {
		Code       json.RawMessage `json:"code"`
		Status     int             `json:"status"`
		StatusCode int             `json:"status_code"`
		Error      struct {
			Code   json.RawMessage `json:"code"`
			Status string          `json:"status"`
		} `json:"error"`
	}
	if len(toolErr.Data) > 0 {
		_ = json.Unmarshal(toolErr.Data, &probe)
	}

	code := parseJSONScalar(probe.Code)
	if code == "" {
		code = parseJSONScalar(probe.Error.Code)
	}
	if code == "" && strings.TrimSpace(probe.Error.Status) != "" {
		code = strings.TrimSpace(probe.Error.Status)
	}
	if code == "" {
		code = toolErr.ProviderCode
	}

	status := probe.Status
	if status == 0 {
		status = probe.StatusCode
	}
	if status == 0 {
		status = toolErr.ProviderStatus
	}
	if status == 0 {
		if n, convErr := strconv.Atoi(code); convErr == nil && n >= 400 && n < 600 {
			status = n
		}
	}

	isProvider := code != "" ||
		status >= 400 ||
		toolErr.IsProviderError() ||
		strings.Contains(lowerMsg, "quota") ||
		strings.Contains(lowerMsg, "rate limit") ||
		strings.Contains(lowerMsg, "forbidden") ||
		strings.Contains(lowerMsg, "not found") ||
		strings.Contains(lowerMsg, "insufficient")

	if !isProvider {
		return err
	}

	return &ProviderError{
		ToolSlug: toolErr.ToolSlug,
		LogID:    toolErr.LogID,
		Message:  redactZoomSecrets(toolErr.Message),
		Code:     code,
		Status:   status,
		Data:     toolErr.Data,
		Err:      toolErr,
	}
}

// parseJSONScalar converts a JSON string or number token into its unquoted
// string representation.
func parseJSONScalar(raw json.RawMessage) string {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return ""
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s
	}
	return trimmed
}

// sanitizeErrorText removes ASCII control characters and collapses whitespace
// so error strings remain single-line and safe for structured logs.
func sanitizeErrorText(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	lastSpace := false
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			if !lastSpace {
				b.WriteByte(' ')
				lastSpace = true
			}
			continue
		}
		if r == ' ' {
			if !lastSpace {
				b.WriteByte(' ')
				lastSpace = true
			}
			continue
		}
		b.WriteRune(r)
		lastSpace = false
	}
	return strings.TrimSpace(b.String())
}

// truncateUTF8 shortens s to at most maxBytes bytes without splitting a UTF-8
// rune.
func truncateUTF8(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	cut := maxBytes
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut]
}
