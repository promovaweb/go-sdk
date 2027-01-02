package sdkmcp

import (
	"context"
	"log/slog"
	"time"
)

// Outcome classifies the result of a tool invocation in usage logs.
type Outcome string

const (
	// OutcomeOK indicates the tool executed and returned a non-error result.
	OutcomeOK Outcome = "ok"
	// OutcomeDenied indicates execution was blocked by permissions or confirmation.
	OutcomeDenied Outcome = "denied"
	// OutcomeError indicates the tool failed with an error result.
	OutcomeError Outcome = "error"
	// OutcomePreview indicates a dangerous action returned a preview and confirm_token.
	OutcomePreview Outcome = "preview"
)

// UsageEvent records sanitized operational telemetry for one tool call.
//
// By design it never carries tool arguments, return values, personal data,
// headers, cookies, tokens, passwords, or query strings.
type UsageEvent struct {
	// Timestamp is the UTC time when the tool call finished.
	Timestamp time.Time `json:"timestamp"`
	// Transport identifies the transport used ("stdio" or "http").
	Transport string `json:"transport"`
	// UserID is the opaque subject identifier of the caller ("local" in STDIO).
	UserID string `json:"user_id"`
	// ClientID is the OAuth client ID or MCP client name.
	ClientID string `json:"client_id"`
	// Module is the registered module name that owns the tool.
	Module string `json:"module"`
	// Tool is the exposed MCP tool name.
	Tool string `json:"tool"`
	// Account is the non-secret account alias targeted by the call, if any.
	Account string `json:"account,omitempty"`
	// DurationMS is the elapsed call duration in milliseconds.
	DurationMS int64 `json:"duration_ms"`
	// Outcome classifies the final state of the call.
	Outcome Outcome `json:"outcome"`
	// ErrorCode is the short error code when Outcome is denied or error.
	ErrorCode string `json:"error_code,omitempty"`
}

// UsageRecorder receives sanitized UsageEvent records after each tool call.
type UsageRecorder interface {
	// Record persists or emits one sanitized usage event.
	Record(ctx context.Context, event UsageEvent)
}

// UsageRecorderFunc adapts a function into a UsageRecorder.
type UsageRecorderFunc func(ctx context.Context, event UsageEvent)

// Record calls f(ctx, event).
func (f UsageRecorderFunc) Record(ctx context.Context, event UsageEvent) {
	f(ctx, event)
}

// SlogUsageRecorder returns a UsageRecorder that writes structured, sanitized
// usage events to logger.
func SlogUsageRecorder(logger *slog.Logger) UsageRecorder {
	return UsageRecorderFunc(func(ctx context.Context, event UsageEvent) {
		if logger == nil {
			return
		}
		attrs := []slog.Attr{
			slog.Time("timestamp", event.Timestamp.UTC()),
			slog.String("transport", event.Transport),
			slog.String("user_id", event.UserID),
			slog.String("client_id", event.ClientID),
			slog.String("module", event.Module),
			slog.String("tool", event.Tool),
			slog.Int64("duration_ms", event.DurationMS),
			slog.String("outcome", string(event.Outcome)),
		}
		if event.Account != "" {
			attrs = append(attrs, slog.String("account", event.Account))
		}
		if event.ErrorCode != "" {
			attrs = append(attrs, slog.String("error_code", event.ErrorCode))
		}
		logger.LogAttrs(ctx, slog.LevelInfo, "mcp_tool_call", attrs...)
	})
}

// transportContextKey is the unexported context key used to tag the transport name.
type transportContextKey struct{}

// ContextWithTransport returns a derived context tagged with transport ("stdio" or "http").
func ContextWithTransport(ctx context.Context, transport string) context.Context {
	return context.WithValue(ctx, transportContextKey{}, transport)
}

// transportFromContext returns the transport name stored in ctx, defaulting to "stdio".
func transportFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(transportContextKey{}).(string); ok && v != "" {
		return v
	}
	return "stdio"
}
