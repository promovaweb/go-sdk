package youtube

import (
	"encoding/json"
	"errors"
	"regexp"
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

// Patterns used to redact YouTube live stream ingestion keys and RTMP(S)
// endpoints from error messages and String() output.
var (
	// streamURLPattern matches rtmp:// and rtmps:// stream ingestion URLs.
	streamURLPattern = regexp.MustCompile(`(?i)rtmps?://[^\s"',}\]]+`)
	// streamKeyJSONPattern matches JSON key/value pairs carrying live stream
	// secrets such as streamName, streamKey, and ingestion addresses.
	streamKeyJSONPattern = regexp.MustCompile(`(?i)("(?:stream_?name|stream_?key|(?:rtmps_?)?(?:backup_?)?ingestion_?address)"\s*:\s*)"[^"]*"`)
	// streamKeyKVPattern matches key=value or key: value forms of live stream
	// secrets in plain text error messages.
	streamKeyKVPattern = regexp.MustCompile(`(?i)\b(stream_?name|stream_?key|(?:rtmps_?)?(?:backup_?)?ingestion_?address)\s*([=:])\s*[^\s,;}\]]+`)
)

// ErrProviderAPI matches any [*ProviderError] returned when a YouTube tool
// execution fails due to an upstream YouTube API error rather than a
// Composio platform error.
var ErrProviderAPI = errors.New("youtube: YouTube API error")

// ErrUnrecognizedResponse is returned by high-level helpers when a tool
// execution succeeded with a response shape that the helper could not
// recognize. Inspect Raw and LogID on the returned result for the original
// payload.
var ErrUnrecognizedResponse = errors.New("youtube: unrecognized tool response")

// ProviderError represents a failure that originated in the YouTube API
// while executing a Composio YouTube tool. It wraps the underlying
// [*composio.ToolExecutionError] (which already redacts request secrets and
// personal data) and adds upstream provider fields such as Code and Status.
// Live stream keys and ingestion URLs are redacted from Message, Data, and
// Error() output.
type ProviderError struct {
	// ToolSlug is the executed YouTube tool slug.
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
	// redacted of request secrets and live stream ingestion keys.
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

// String returns the same bounded, redacted representation as [ProviderError.Error].
func (e *ProviderError) String() string {
	return e.Error()
}

// Error implements the error interface with bounded length and sanitized text.
func (e *ProviderError) Error() string {
	var b strings.Builder
	b.WriteString("youtube: ")
	if slug := sanitizeErrorText(e.ToolSlug); slug != "" {
		b.WriteString(slug)
	} else {
		b.WriteString("tool")
	}
	b.WriteString(" failed [youtube")
	if code := sanitizeErrorText(e.Code); code != "" {
		b.WriteString(" ")
		b.WriteString(code)
	} else if e.Status > 0 {
		b.WriteString(" ")
		b.WriteString(strconv.Itoa(e.Status))
	}
	b.WriteString("]")
	if msg := sanitizeErrorText(redactStreamSecrets(e.Message)); msg != "" {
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

// redactStreamSecrets strips YouTube live stream keys and RTMP/RTMPS ingestion
// URLs from free-form text so stream credentials never leak into logs or errors.
func redactStreamSecrets(s string) string {
	if s == "" {
		return ""
	}
	out := streamURLPattern.ReplaceAllString(s, "[REDACTED_STREAM_URL]")
	out = streamKeyJSONPattern.ReplaceAllString(out, `${1}"[REDACTED_STREAM_KEY]"`)
	out = streamKeyKVPattern.ReplaceAllString(out, `${1}${2}[REDACTED_STREAM_KEY]`)
	return out
}

// redactJSONStreamSecrets returns a copy of raw with any YouTube live stream
// key fields and RTMP(S) addresses redacted.
func redactJSONStreamSecrets(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 {
		return nil
	}
	return json.RawMessage(redactStreamSecrets(string(raw)))
}

// classifyError inspects err from [composio.ToolsService.Execute] and wraps
// YouTube API failures in [*ProviderError] while leaving Composio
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
		strings.Contains(lowerMsg, "youtube") ||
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
		Message:  redactStreamSecrets(toolErr.Message),
		Code:     code,
		Status:   status,
		Data:     redactJSONStreamSecrets(toolErr.Data),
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
