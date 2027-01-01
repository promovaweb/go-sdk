package slack

import (
	"encoding/json"
	"errors"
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

// ErrProviderAPI matches any [*ProviderError] returned when a Slack tool
// execution fails due to an upstream Slack API error rather than a
// Composio platform error.
var ErrProviderAPI = errors.New("slack: Slack API error")

// ErrUnrecognizedResponse is returned by high-level helpers when a tool
// execution succeeded with a response shape that the helper could not
// recognize. Inspect Raw and LogID on the returned result for the original
// payload.
var ErrUnrecognizedResponse = errors.New("slack: unrecognized tool response")

// ErrBroadcastMentionNotAllowed is returned when a message or file comment
// contains a broadcast or user-group mention (<!channel>, <!here>, <!everyone>,
// or <!subteam^ID>) without AllowBroadcastMentions set to true.
var ErrBroadcastMentionNotAllowed = errors.New("slack: broadcast or user-group mention requires AllowBroadcastMentions=true")

// ErrPublicExposureRequired is returned by [Client.DownloadTo] when
// AllowPublicURL is not explicitly set to true, because SLACK_DOWNLOAD_SLACK_FILE
// exposes the file through a publicly accessible URL.
var ErrPublicExposureRequired = errors.New("slack: downloading a file exposes a public URL and requires AllowPublicURL=true")

// ErrMessageResultUncertain is returned when a message send or schedule tool
// succeeded without returning a message timestamp or scheduled message ID.
// Check the destination conversation in Slack before retrying.
var ErrMessageResultUncertain = errors.New("slack: message operation succeeded without identifier; check Slack before retrying")

// ErrUploadResultUncertain is returned when [Client.UploadStream] completed
// the upload call without a file identifier. Check Slack before retrying.
var ErrUploadResultUncertain = errors.New("slack: file upload completed without identifier; check Slack before retrying")

// ErrRepeatedCursor is returned by paginated helpers when Slack returns a
// pagination cursor that was already requested in the same call.
var ErrRepeatedCursor = errors.New("slack: pagination cursor repeated")

// ErrIncompleteDownload is returned by [Client.DownloadTo] when the upstream
// response ends with fewer bytes than declared in Content-Length.
var ErrIncompleteDownload = errors.New("slack: incomplete download: received fewer bytes than expected")

// ProviderError represents a failure that originated in the Slack API
// while executing a Composio Slack tool. It wraps the underlying
// [*composio.ToolExecutionError] (which already redacts request secrets and
// personal data) and adds upstream provider fields such as Code and Status.
type ProviderError struct {
	// ToolSlug is the executed Slack tool slug.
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

// Error implements the error interface with bounded length and sanitized text.
func (e *ProviderError) Error() string {
	var b strings.Builder
	b.WriteString("slack: ")
	if slug := sanitizeErrorText(e.ToolSlug); slug != "" {
		b.WriteString(slug)
	} else {
		b.WriteString("tool")
	}
	b.WriteString(" failed [slack")
	if code := sanitizeErrorText(e.Code); code != "" {
		b.WriteString(" ")
		b.WriteString(code)
	} else if e.Status > 0 {
		b.WriteString(" ")
		b.WriteString(strconv.Itoa(e.Status))
	}
	b.WriteString("]")
	if msg := sanitizeErrorText(e.Message); msg != "" {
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

// classifyError inspects err from [composio.ToolsService.Execute] and wraps
// Slack API failures in [*ProviderError] while leaving Composio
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
		Error      json.RawMessage `json:"error"`
	}
	if len(toolErr.Data) > 0 {
		_ = json.Unmarshal(toolErr.Data, &probe)
	}

	code := parseJSONScalar(probe.Code)
	if code == "" && len(probe.Error) > 0 {
		var errStr string
		if json.Unmarshal(probe.Error, &errStr) == nil && strings.TrimSpace(errStr) != "" {
			code = strings.TrimSpace(errStr)
		} else {
			var errObj struct {
				Code   json.RawMessage `json:"code"`
				Status string          `json:"status"`
			}
			if json.Unmarshal(probe.Error, &errObj) == nil {
				code = parseJSONScalar(errObj.Code)
				if code == "" && strings.TrimSpace(errObj.Status) != "" {
					code = strings.TrimSpace(errObj.Status)
				}
			}
		}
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
		Message:  toolErr.Message,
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
