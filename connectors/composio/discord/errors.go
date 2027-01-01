package discord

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

// ErrProviderAPI matches any [*ProviderError] returned when a Discord or
// Discord Bot tool execution fails due to an upstream Discord API error rather
// than a Composio platform error.
var ErrProviderAPI = errors.New("discord: Discord API error")

// ErrUnrecognizedResponse is returned by high-level helpers when a tool
// execution succeeded with a response shape that the helper could not
// recognize. Inspect Raw and LogID on the returned result for the original
// payload.
var ErrUnrecognizedResponse = errors.New("discord: unrecognized tool response")

// ErrMentionNotAllowed is returned when message content or MentionPolicy
// includes @everyone, @here, or role mentions (<@&id>) without explicit opt-in
// via AllowEveryone or AllowRoles.
var ErrMentionNotAllowed = errors.New("discord: broadcast or role mention requires explicit opt-in")

// ErrConfirmationRequired is returned by destructive moderation and deletion
// helpers (BanMember, BulkBanMembers, KickMember, BulkDeleteMessages,
// DeleteChannel, DeleteGuild) when Confirm is not explicitly set to true.
var ErrConfirmationRequired = errors.New("discord: destructive action requires explicit confirmation")

// ErrMessageResultUncertain is returned when a message or webhook send tool
// succeeded without returning a message ID. Check the destination channel in
// Discord before retrying.
var ErrMessageResultUncertain = errors.New("discord: message operation succeeded without identifier; check Discord before retrying")

// ErrActionResultUncertain is returned when a write action (such as thread or
// DM creation) succeeded without returning its expected identifier. Check
// Discord before retrying.
var ErrActionResultUncertain = errors.New("discord: write operation succeeded without identifier; check Discord before retrying")

// ErrRepeatedCursor is returned by paginated helpers when Discord returns a
// pagination cursor or snowflake ID that was already requested in the same
// call.
var ErrRepeatedCursor = errors.New("discord: pagination cursor repeated")

// ErrBulkBanPartial is returned by [BotClient.BulkBanMembers] when Discord
// reports one or more user IDs in failed_users. The returned [BulkBanResult]
// still contains both BannedUsers and FailedUsers along with LogID and Raw.
var ErrBulkBanPartial = errors.New("discord: bulk ban completed with failed users")

// ProviderError represents a failure that originated in the Discord API
// while executing a Composio Discord or Discord Bot tool. It wraps the
// underlying [*composio.ToolExecutionError] and adds upstream provider fields
// such as Code and Status.
type ProviderError struct {
	// ToolSlug is the executed Discord or Discord Bot tool slug.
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
	// Data holds the raw JSON data payload returned alongside the failure.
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
	b.WriteString("discord: ")
	if slug := sanitizeErrorText(e.ToolSlug); slug != "" {
		b.WriteString(slug)
	} else {
		b.WriteString("tool")
	}
	b.WriteString(" failed [discord")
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
// Discord API failures in [*ProviderError] while leaving Composio platform
// errors untouched.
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
		strings.Contains(lowerMsg, "insufficient") ||
		strings.Contains(lowerMsg, "missing permissions") ||
		strings.Contains(lowerMsg, "missing access")

	if !isProvider {
		return err
	}

	cleanErr := scrubToolExecutionError(toolErr)
	return &ProviderError{
		ToolSlug: cleanErr.ToolSlug,
		LogID:    cleanErr.LogID,
		Message:  cleanErr.Message,
		Code:     redactWebhookSecrets(code),
		Status:   status,
		Data:     cleanErr.Data,
		Err:      cleanErr,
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

// sanitizeErrorText removes ASCII control characters, redacts webhook URL
// tokens, and collapses whitespace so error strings remain single-line and
// safe for structured logs.
func sanitizeErrorText(s string) string {
	s = redactWebhookSecrets(s)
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
