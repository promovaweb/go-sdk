package facebook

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

// ErrProviderAPI matches any [*ProviderError] returned when a Facebook tool
// execution fails due to an upstream Meta / Facebook Graph API error rather
// than a Composio platform error.
var ErrProviderAPI = errors.New("facebook: Meta Graph API error")

// ErrUnrecognizedResponse is returned by high-level helpers when a tool
// execution succeeded with a response shape that the helper could not
// recognize. Inspect Raw and LogID on the returned result for the original
// payload.
var ErrUnrecognizedResponse = errors.New("facebook: unrecognized tool response")

// ErrCursorLoop is returned by paginated helpers when the upstream response
// repeats a pagination cursor that was already requested. Partial results
// collected before the loop are returned alongside this error.
var ErrCursorLoop = errors.New("facebook: repeated pagination cursor")

// ErrScheduleOutOfRange is returned when a scheduled publish timestamp falls
// outside the scheduling window accepted by the target Meta tool.
var ErrScheduleOutOfRange = errors.New("facebook: scheduled publish time is outside the allowed range")

// ErrPublishResultUncertain is returned when a publish call succeeded without
// returning a post or photo identifier. Check the Page before retrying.
var ErrPublishResultUncertain = errors.New("facebook: publish succeeded without returning an id; check the Page before retrying")

// ErrCommentResultUncertain is returned when a comment call succeeded without
// returning a comment identifier. Check the post before retrying.
var ErrCommentResultUncertain = errors.New("facebook: comment succeeded without returning an id; check the post before retrying")

// ErrMessageResultUncertain is returned when a Messenger send call succeeded
// without returning a message identifier. Check the conversation before retrying.
var ErrMessageResultUncertain = errors.New("facebook: message send succeeded without returning an id; check the conversation before retrying")

// ProviderError represents a failure that originated in the Meta / Facebook
// Graph API while executing a Composio Facebook tool. It wraps the underlying
// [*composio.ToolExecutionError] (which already redacts request secrets and
// personal data) and adds upstream Meta fields such as Code, Subcode, Type,
// and FBTraceID.
type ProviderError struct {
	// ToolSlug is the executed Facebook tool slug.
	ToolSlug string
	// LogID is the Composio execution log identifier for debugging.
	LogID string
	// Message is the sanitized error message reported by Meta / Composio.
	Message string
	// Code is the Meta Graph API error code when extracted (for example,
	// "190", "368", "10", or "200").
	Code string
	// Subcode is the Meta Graph API error_subcode when extracted.
	Subcode string
	// Status is the upstream HTTP status code when reported.
	Status int
	// Type is the Meta Graph API error type when present (for example,
	// "OAuthException" or "GraphMethodException").
	Type string
	// FBTraceID is the Meta Graph API trace identifier when present.
	FBTraceID string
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

// Error implements the error interface with bounded length and single-line
// sanitized text without exposing credentials.
func (e *ProviderError) Error() string {
	var b strings.Builder
	b.WriteString("facebook: ")
	if slug := sanitizeErrorText(e.ToolSlug); slug != "" {
		b.WriteString(slug)
	} else {
		b.WriteString("tool")
	}
	b.WriteString(" failed [meta")
	if code := sanitizeErrorText(e.Code); code != "" {
		b.WriteString(" ")
		b.WriteString(code)
		if subcode := sanitizeErrorText(e.Subcode); subcode != "" {
			b.WriteString("/")
			b.WriteString(subcode)
		}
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
// Meta / Facebook Graph API failures in [*ProviderError] while leaving
// Composio platform errors untouched.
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
		Error *struct {
			Code         json.RawMessage `json:"code"`
			ErrorSubcode json.RawMessage `json:"error_subcode"`
			FBTraceID    string          `json:"fbtrace_id"`
			Type         string          `json:"type"`
		} `json:"error"`
		Status     int `json:"status"`
		StatusCode int `json:"status_code"`
	}
	if len(toolErr.Data) > 0 {
		_ = json.Unmarshal(toolErr.Data, &probe)
	}

	status := probe.Status
	if status == 0 {
		status = probe.StatusCode
	}
	if status == 0 {
		status = toolErr.ProviderStatus
	}

	code := toolErr.ProviderCode
	subcode := toolErr.ProviderSubcode
	var errType, fbTraceID string
	isMeta := false

	if probe.Error != nil {
		errType = probe.Error.Type
		fbTraceID = probe.Error.FBTraceID
		if c := parseJSONScalar(probe.Error.Code); c != "" {
			code = c
		}
		if sc := parseJSONScalar(probe.Error.ErrorSubcode); sc != "" {
			subcode = sc
		}
		lowerType := strings.ToLower(errType)
		if fbTraceID != "" ||
			strings.Contains(lowerType, "oauthexception") ||
			strings.Contains(lowerType, "graphmethodexception") ||
			strings.HasPrefix(strings.ToUpper(toolErr.ToolSlug), "FACEBOOK_") {
			isMeta = true
		}
	}

	if !isMeta && (toolErr.IsProviderError() ||
		strings.Contains(lowerMsg, "graph") ||
		strings.Contains(lowerMsg, "meta") ||
		strings.Contains(lowerMsg, "facebook") ||
		strings.Contains(lowerMsg, "oauthexception") ||
		status >= 400) {
		isMeta = true
		if code == "" {
			code = extractGraphCode(toolErr.Message)
		}
	}

	if !isMeta {
		return err
	}

	return &ProviderError{
		ToolSlug:  toolErr.ToolSlug,
		LogID:     toolErr.LogID,
		Message:   toolErr.Message,
		Code:      code,
		Subcode:   subcode,
		Status:    status,
		Type:      errType,
		FBTraceID: fbTraceID,
		Data:      toolErr.Data,
		Err:       toolErr,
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

// extractGraphCode extracts a known Meta Graph API error code mentioned in msg
// when structured error JSON is absent.
func extractGraphCode(msg string) string {
	for _, code := range []string{"190", "368", "200", "10"} {
		if strings.Contains(msg, fmt.Sprintf("code %s", code)) || strings.Contains(msg, fmt.Sprintf("(%s)", code)) {
			return code
		}
	}
	return ""
}

// sanitizeErrorText removes ASCII control characters and collapses whitespace
// so error strings remain single-line and safe for structured logs.
func sanitizeErrorText(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	lastSpace := false
	for _, r := range s {
		if r < 0x20 || r == 0x7f || r == ' ' {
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
