package metaads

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

// ErrProviderAPI matches any [*ProviderError] returned when a Meta Ads tool
// execution fails due to an upstream Meta Ads API error rather than a
// Composio platform error.
var ErrProviderAPI = errors.New("metaads: Meta Ads API error")

// ErrUnrecognizedResponse is returned by high-level helpers when a tool
// execution succeeded with a response shape that the helper could not
// recognize. Inspect Raw and LogID on the returned result for the original
// payload.
var ErrUnrecognizedResponse = errors.New("metaads: unrecognized tool response")

// ErrActivationConfirmationRequired is returned by [Client.ActivateObject]
// when DryRun is false and ConfirmActivation is not explicitly set to true.
var ErrActivationConfirmationRequired = errors.New("metaads: activation requires ConfirmActivation=true")

// ErrIncompleteActivationPreview is returned by [Client.ActivateObject] when
// child ad sets or ads cannot be read completely before activation.
var ErrIncompleteActivationPreview = errors.New("metaads: incomplete activation preview; refusing to activate")

// ErrBudgetChangeConfirmationRequired is returned by [Client.AdjustBudget]
// when increasing a budget, switching between daily and lifetime budgets,
// removing a spend cap, or scheduling a temporary budget increase without
// ConfirmBudgetChange=true.
var ErrBudgetChangeConfirmationRequired = errors.New("metaads: budget change requires ConfirmBudgetChange=true")

// ErrUnsupportedAdSetBudgetUpdate is returned by [Client.AdjustBudget] when a
// permanent budget field is supplied for an AD_SET, because the Composio
// Meta Ads toolkit only exposes temporary budget schedules for ad sets.
var ErrUnsupportedAdSetBudgetUpdate = errors.New("metaads: permanent ad set budget updates are not supported by the toolkit; use TemporarySchedule")

// ErrDeleteConfirmationRequired is returned by [Client.DeleteObject] when
// ConfirmDelete is not explicitly set to true.
var ErrDeleteConfirmationRequired = errors.New("metaads: deletion requires ConfirmDelete=true")

// ErrUnknownCurrency is returned when a currency code is not in the supported
// Meta Marketing API currency offset table.
var ErrUnknownCurrency = errors.New("metaads: unknown currency code")

// ErrCurrencyMismatch is returned when a [Money] currency does not match the
// ad account's configured currency.
var ErrCurrencyMismatch = errors.New("metaads: money currency does not match ad account currency")

// ErrInvalidMoney is returned when a [Money] value has a non-positive amount
// or exceeds [MaxSafeMoneyUnits] (2^53).
var ErrInvalidMoney = errors.New("metaads: money amount must be between 1 and 2^53")

// ErrAccountMismatch is returned when an explicit AccountID differs from the
// object's own account_id returned by Meta Ads.
var ErrAccountMismatch = errors.New("metaads: requested account_id does not match object account_id")

// ErrWriteRejected is returned when a write action returned HTTP 200 with
// success=false in the provider payload.
var ErrWriteRejected = errors.New("metaads: provider rejected write with success=false")

// ErrInvalidPhone is returned when a phone number for a custom audience does
// not include an explicit country code (leading '+') or valid E.164 digits.
var ErrInvalidPhone = errors.New("metaads: phone number must include an explicit country code starting with '+'")

// ErrWriteResultUncertain is returned when a write action succeeded without
// returning the expected object identifier. Check Meta Ads before retrying.
var ErrWriteResultUncertain = errors.New("metaads: write response missing object ID; check Meta Ads before retrying")

// ErrRepeatedCursor is returned by paginated helpers when Meta Ads returns a
// cursor that was already requested, preventing an infinite loop.
var ErrRepeatedCursor = errors.New("metaads: pagination cursor repeated")

// ProviderError represents a failure that originated in the Meta Ads API
// while executing a Composio Meta Ads tool. It wraps the underlying
// [*composio.ToolExecutionError] (which already redacts request secrets and
// personal data) and adds upstream provider fields such as Code and Status.
type ProviderError struct {
	// ToolSlug is the executed Meta Ads tool slug.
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
	b.WriteString("metaads: ")
	if slug := sanitizeErrorText(e.ToolSlug); slug != "" {
		b.WriteString(slug)
	} else {
		b.WriteString("tool")
	}
	b.WriteString(" failed [metaads")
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
// Meta Ads API failures in [*ProviderError] while leaving Composio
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
