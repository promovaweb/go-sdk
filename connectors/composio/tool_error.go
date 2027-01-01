package composio

import (
	"encoding/json"
	"errors"
	"strings"
)

// ToolErrorSource identifies whether a logical tool execution failure came from
// the Composio platform or from an upstream provider.
type ToolErrorSource string

// Recognized tool execution error sources.
const (
	// ToolErrorSourceComposio indicates the failure originated in the Composio
	// platform itself (for example, invalid input, missing connected account, or
	// Composio managed-app rate limit).
	ToolErrorSourceComposio ToolErrorSource = "composio"
	// ToolErrorSourceProvider indicates the failure originated in an upstream
	// third-party provider called by the tool.
	ToolErrorSourceProvider ToolErrorSource = "provider"
)

// Sentinel errors matched by [*ToolExecutionError.Is].
var (
	// ErrToolExecution matches any [*ToolExecutionError] returned when a tool
	// execution endpoint responds with HTTP 200 and successful=false.
	ErrToolExecution = errors.New("composio: tool execution failed")
	// ErrProviderError matches any [*ToolExecutionError] whose failure originated
	// in an upstream third-party provider rather than the Composio platform.
	ErrProviderError = errors.New("composio: upstream provider error")
)

// ToolExecutionError represents a logical failure returned by Composio tool
// execution endpoints with HTTP 200 and successful=false.
//
// All text fields and [ToolExecutionError.Data] are scrubbed of request secrets
// and PII before the error is returned, so downstream toolkit packages can
// safely inspect ToolSlug, ProviderCode, ProviderSubcode, ProviderStatus,
// Message, and Data to apply provider-specific classification.
type ToolExecutionError struct {
	// ToolSlug is the executed tool slug (for example, GMAIL_FETCH_EMAILS).
	ToolSlug string
	// LogID is the Composio execution log identifier for debugging.
	LogID string
	// Message is the sanitized error message reported by the execution.
	Message string
	// Source identifies whether the failure originated in Composio or in an
	// upstream third-party provider.
	Source ToolErrorSource
	// ProviderCode is the upstream provider error code when extracted from
	// structured error data.
	ProviderCode string
	// ProviderSubcode is the upstream provider error subcode when extracted from
	// structured error data.
	ProviderSubcode string
	// ProviderStatus is the upstream provider HTTP status code when reported.
	ProviderStatus int
	// Data holds the raw JSON data payload returned alongside the failure,
	// redacted of any request secrets and PII.
	Data json.RawMessage
}

// IsProviderError reports whether e originated in an upstream third-party
// provider rather than the Composio platform.
func (e *ToolExecutionError) IsProviderError() bool {
	return e != nil && e.Source != "" && e.Source != ToolErrorSourceComposio
}

// Is reports whether target matches [ErrToolExecution], or [ErrProviderError]
// when the error originated in an upstream provider.
func (e *ToolExecutionError) Is(target error) bool {
	if target == ErrToolExecution {
		return true
	}
	if target == ErrProviderError {
		return e.IsProviderError()
	}
	return false
}

// Error implements the error interface with bounded length and without exposing
// credentials.
func (e *ToolExecutionError) Error() string {
	var b strings.Builder
	b.WriteString("composio: tool ")
	if slug := sanitizeErrorText(e.ToolSlug); slug != "" {
		b.WriteString(slug)
	} else {
		b.WriteString("execution")
	}
	b.WriteString(" failed")
	if e.Source != "" {
		b.WriteString(" [")
		b.WriteString(string(e.Source))
		if code := sanitizeErrorText(e.ProviderCode); code != "" {
			b.WriteString(" ")
			b.WriteString(code)
		}
		b.WriteString("]")
	}
	if msg := sanitizeErrorText(e.Message); msg != "" {
		b.WriteString(": ")
		b.WriteString(msg)
	}
	var suffix string
	if logID := sanitizeErrorText(e.LogID); logID != "" {
		suffix = " (log_id=" + truncateUTF8(logID, maxErrorRequestIDBytes) + ")"
	}
	head := b.String()
	if len(head)+len(suffix) <= maxErrorStringBytes {
		return head + suffix
	}
	return truncateUTF8(head, maxErrorStringBytes-len(suffix)) + suffix
}

// newToolExecutionError builds a [*ToolExecutionError] from a failed tool
// execution envelope, classifying Composio vs upstream provider errors and
// scrubbing any sensitive strings.
func newToolExecutionError(toolSlug, logID, msg string, data json.RawMessage, secrets []string) *ToolExecutionError {
	src, code, subcode, status := classifyToolError(msg, data)
	err := &ToolExecutionError{
		ToolSlug:        toolSlug,
		LogID:           logID,
		Message:         msg,
		Source:          src,
		ProviderCode:    code,
		ProviderSubcode: subcode,
		ProviderStatus:  status,
		Data:            data,
	}
	redactToolExecutionError(err, secrets)
	return err
}

// redactToolExecutionError scrubs qualifying secrets from all text fields and
// raw data stored on err.
func redactToolExecutionError(err *ToolExecutionError, secrets []string) {
	replacer := buildSecretReplacer(secrets)
	if replacer == nil {
		return
	}
	err.Message = replacer.Replace(err.Message)
	err.LogID = replacer.Replace(err.LogID)
	err.ProviderCode = replacer.Replace(err.ProviderCode)
	err.ProviderSubcode = replacer.Replace(err.ProviderSubcode)
	if len(err.Data) > 0 {
		err.Data = json.RawMessage(replacer.Replace(string(err.Data)))
	}
}

// classifyToolError inspects the error message and raw data payload to separate
// Composio platform errors from upstream provider errors.
func classifyToolError(msg string, data json.RawMessage) (ToolErrorSource, string, string, int) {
	lowerMsg := strings.ToLower(msg)

	// Explicitly Composio-originated errors take precedence regardless of toolkit.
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
			return ToolErrorSourceComposio, "", "", 0
		}
	}

	// Inspect structured provider error details inside data when present.
	var probe struct {
		Error *struct {
			Code         json.RawMessage `json:"code"`
			ErrorSubcode json.RawMessage `json:"error_subcode"`
			Subcode      json.RawMessage `json:"subcode"`
			Type         string          `json:"type"`
		} `json:"error"`
		Code             json.RawMessage `json:"code"`
		ServiceErrorCode json.RawMessage `json:"serviceErrorCode"`
		Status           int             `json:"status"`
		StatusCode       int             `json:"status_code"`
	}
	if len(data) > 0 {
		_ = json.Unmarshal(data, &probe)
	}

	providerStatus := probe.Status
	if providerStatus == 0 {
		providerStatus = probe.StatusCode
	}

	var code, subcode string
	if probe.Error != nil {
		code = parseJSONScalar(probe.Error.Code)
		subcode = parseJSONScalar(probe.Error.ErrorSubcode)
		if subcode == "" {
			subcode = parseJSONScalar(probe.Error.Subcode)
		}
	}
	if code == "" {
		code = parseJSONScalar(probe.ServiceErrorCode)
	}
	if code == "" {
		code = parseJSONScalar(probe.Code)
	}

	if providerStatus >= 400 ||
		code != "" ||
		subcode != "" ||
		(probe.Error != nil && probe.Error.Type != "") {
		return ToolErrorSourceProvider, code, subcode, providerStatus
	}

	return ToolErrorSourceComposio, "", "", 0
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
