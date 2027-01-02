package sdkmcp

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	// CodeUnauthorized reports missing, invalid, or expired authentication credentials.
	CodeUnauthorized = "unauthorized"
	// CodePermissionDenied reports that the caller lacks the required permission.
	CodePermissionDenied = "permission_denied"
	// CodeBulkDestructiveDisabled reports that bulk destructive operations are disabled.
	CodeBulkDestructiveDisabled = "bulk_destructive_disabled"
	// CodeBulkWriteDisabled reports that bulk write operations are disabled.
	CodeBulkWriteDisabled = "bulk_write_disabled"
	// CodeElicitationRequired reports that the operation requires a client with MCP Elicitation support.
	CodeElicitationRequired = "elicitation_required"
	// CodeConfirmationDeclined reports that the user declined a dangerous action.
	CodeConfirmationDeclined = "confirmation_declined"
	// CodeConfirmationCancelled reports that the user cancelled a confirmation prompt.
	CodeConfirmationCancelled = "confirmation_cancelled"
	// CodeConfirmationFailed reports that the client failed to complete confirmation.
	CodeConfirmationFailed = "confirmation_failed"
	// CodeInvalidConfirmToken reports a missing, expired, reused, or mismatched confirm_token or RequestState.
	CodeInvalidConfirmToken = "invalid_confirm_token"
	// CodePreviewChanged reports that the recomputed preview differed from the
	// preview shown to the user before confirmation, so nothing was executed.
	CodePreviewChanged = "preview_changed"
	// CodePreviewTooLarge reports that the confirmation preview exceeds
	// MaxConfirmationMessageBytes and was refused instead of truncated.
	CodePreviewTooLarge = "preview_too_large"
	// CodeInvalidArguments reports malformed or invalid tool input arguments.
	CodeInvalidArguments = "invalid_arguments"
	// CodeAccountNotConfigured reports that the caller has no account configured.
	CodeAccountNotConfigured = "account_not_configured"
	// CodeAccountRequired reports that the caller must specify an account alias.
	CodeAccountRequired = "account_required"
	// CodeAccountNotFound reports that the requested account does not exist for this caller.
	CodeAccountNotFound = "account_not_found"
	// CodeInvalidURL reports a rejected or non-public URL argument.
	CodeInvalidURL = "invalid_url"
	// CodeNotFound reports that the requested resource does not exist.
	CodeNotFound = "not_found"
	// CodeRateLimited reports that the upstream API or per-tool rate limit was reached.
	CodeRateLimited = "rate_limited"
	// CodeUpstreamUnauthorized reports that the upstream API rejected the credentials.
	CodeUpstreamUnauthorized = "upstream_unauthorized"
	// CodeUpstreamForbidden reports that the upstream API refused access for this account.
	CodeUpstreamForbidden = "upstream_forbidden"
	// CodeUpstreamRejected reports that the upstream API rejected the request (4xx).
	CodeUpstreamRejected = "upstream_rejected"
	// CodeUncertainOutcome reports an ambiguous failure after sending a non-idempotent request.
	CodeUncertainOutcome = "uncertain_outcome"
	// CodeUpstreamTimeout reports that the call exceeded its deadline or was cancelled.
	CodeUpstreamTimeout = "upstream_timeout"
	// CodeUpstreamError reports an unexpected failure from the upstream API.
	CodeUpstreamError = "upstream_error"
	// CodeInternalError reports an unexpected internal failure without leaking details.
	CodeInternalError = "internal_error"
)

// ToolError is a structured, actionable error returned to MCP clients inside
// a CallToolResult with IsError set to true.
type ToolError struct {
	// Code is a short machine-readable error identifier.
	Code string `json:"code"`
	// Message explains what went wrong in a short, clear sentence.
	Message string `json:"message"`
	// Hint tells the caller or user how to resolve the error.
	Hint string `json:"hint"`
	// Retryable reports whether retrying the same call later may succeed.
	Retryable bool `json:"retryable,omitempty"`
	// CorrelationID links an internal error response to its sanitized stderr log entry.
	CorrelationID string `json:"correlation_id,omitempty"`
}

// Error implements the error interface.
func (e *ToolError) Error() string {
	return fmt.Sprintf("%s: %s (%s)", e.Code, e.Message, e.Hint)
}

// NewToolError constructs an actionable ToolError.
func NewToolError(code, message, hint string) *ToolError {
	return &ToolError{
		Code:    code,
		Message: message,
		Hint:    hint,
	}
}

// ErrorTranslator converts arbitrary errors returned by tool handlers into
// safe, actionable *ToolError values without leaking secrets or internals.
type ErrorTranslator func(err error) *ToolError

// newCorrelationID generates a short opaque reference ID for internal errors.
func newCorrelationID() string {
	var raw [6]byte
	_, _ = rand.Read(raw[:])
	return "err_" + hex.EncodeToString(raw[:])
}

// internalToolError constructs a safe internal_error ToolError carrying corrID.
func internalToolError(corrID string) *ToolError {
	return &ToolError{
		Code:          CodeInternalError,
		Message:       fmt.Sprintf("The tool failed to complete the request (ref: %s).", corrID),
		Hint:          fmt.Sprintf("Check the arguments and try again, or inspect the server stderr logs for correlation ID %s.", corrID),
		CorrelationID: corrID,
	}
}

// translateError converts err into a safe *ToolError using the custom
// translator first, falling back to built-in rules. The boolean reports whether
// the error fell back to an unexpected internal error that should be logged
// to stderr with a correlation ID.
func translateError(err error, custom ErrorTranslator) (*ToolError, bool) {
	var toolErr *ToolError
	if errors.As(err, &toolErr) {
		return toolErr, false
	}
	if custom != nil {
		if translated := custom(err); translated != nil {
			return translated, false
		}
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return &ToolError{
			Code:      CodeUpstreamTimeout,
			Message:   "The operation timed out or was cancelled.",
			Hint:      "Retry the request or narrow the query scope.",
			Retryable: true,
		}, false
	}
	return internalToolError(newCorrelationID()), true
}

// errorToolResult encodes toolErr as an MCP CallToolResult with IsError=true.
func errorToolResult(toolErr *ToolError) *mcp.CallToolResult {
	payload := map[string]any{
		"code":    toolErr.Code,
		"message": toolErr.Message,
		"hint":    toolErr.Hint,
	}
	if toolErr.Retryable {
		payload["retryable"] = true
	}
	if toolErr.CorrelationID != "" {
		payload["correlation_id"] = toolErr.CorrelationID
	}
	text, _ := json.Marshal(payload)
	return &mcp.CallToolResult{
		Content:           []mcp.Content{&mcp.TextContent{Text: string(text)}},
		StructuredContent: payload,
		IsError:           true,
	}
}
