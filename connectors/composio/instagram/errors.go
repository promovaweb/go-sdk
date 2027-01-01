package instagram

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

// ErrProviderAPI matches any [*ProviderError] returned when an Instagram tool
// execution fails due to an upstream Meta / Instagram Graph API error rather
// than a Composio platform error.
var ErrProviderAPI = errors.New("instagram: Meta Graph API error")

// ProviderError represents an upstream Meta / Instagram Graph API failure
// returned during a Composio Instagram tool execution. It wraps the underlying
// [*composio.ToolExecutionError] (already redacted of credentials and personal
// data) and matches both [ErrProviderAPI] and [composio.ErrProviderError] via
// [errors.Is].
type ProviderError struct {
	// ToolSlug is the executed Instagram tool slug.
	ToolSlug string
	// LogID is the Composio execution log identifier for debugging.
	LogID string
	// Message is the sanitized error message reported by Meta / Composio.
	Message string
	// Code is the Meta Graph API error code when extracted (for example,
	// "9007", "190", "368", or "10").
	Code string
	// Subcode is the Meta Graph API error_subcode when extracted.
	Subcode string
	// Status is the upstream HTTP status code when reported.
	Status int
	// Type is the Meta Graph API error type when present (for example,
	// "OAuthException" or "IGApiException").
	Type string
	// FBTraceID is the Meta Graph API trace identifier when present.
	FBTraceID string
	// Data holds the raw JSON payload returned alongside the failure, already
	// redacted by the underlying Composio client.
	Data json.RawMessage
	// err is the underlying [*composio.ToolExecutionError].
	err *composio.ToolExecutionError
}

// Error implements the error interface with bounded length and single-line
// sanitized text without exposing credentials.
func (e *ProviderError) Error() string {
	var b strings.Builder
	b.WriteString("instagram: ")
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

// Unwrap returns the underlying [*composio.ToolExecutionError] so callers can
// also inspect it with [errors.As] or match [composio.ErrToolExecution].
func (e *ProviderError) Unwrap() error {
	return e.err
}

// Is reports whether target matches [ErrProviderAPI] or
// [composio.ErrProviderError].
func (e *ProviderError) Is(target error) bool {
	return target == ErrProviderAPI || target == composio.ErrProviderError
}

// classifyToolExecutionError inspects a [*composio.ToolExecutionError] and
// wraps Meta / Instagram Graph API failures as [*ProviderError]. Composio
// platform errors and non-tool errors are returned unchanged.
func classifyToolExecutionError(err error) error {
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
			strings.Contains(lowerType, "igapiexception") ||
			strings.HasPrefix(strings.ToUpper(toolErr.ToolSlug), "INSTAGRAM_") {
			isMeta = true
		}
	}

	if !isMeta && (toolErr.IsProviderError() ||
		strings.Contains(lowerMsg, "graph") ||
		strings.Contains(lowerMsg, "meta") ||
		strings.Contains(lowerMsg, "instagram") ||
		strings.Contains(lowerMsg, "9007") ||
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
		err:       toolErr,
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
	for _, code := range []string{"9007", "190", "368", "10"} {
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
