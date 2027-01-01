package sdkmcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// TestResponseTruncationAndFormatting verifies normal results, nil results,
// list item trimming, non-list envelope truncation, and UTF-8 rune boundaries.
func TestResponseTruncationAndFormatting(t *testing.T) {
	t.Parallel()

	// Nil value becomes {"ok":true}.
	res, err := buildSuccessResult(nil, DefaultMaxResponseBytes)
	if err != nil || res.StructuredContent == nil {
		t.Fatalf("buildSuccessResult(nil): err=%v res=%+v", err, res)
	}

	// Non-object JSON (slice) sets TextContent without StructuredContent.
	sliceRes, err := buildSuccessResult([]string{"a", "b"}, DefaultMaxResponseBytes)
	if err != nil || sliceRes.StructuredContent != nil {
		t.Fatalf("expected nil StructuredContent for JSON array")
	}

	// Unserializable value returns an error.
	if _, marshalErr := buildSuccessResult(make(chan int), DefaultMaxResponseBytes); marshalErr == nil {
		t.Fatalf("expected marshal error for chan")
	}

	// ListResult exceeding maxBytes trims trailing items and emits truncation notice.
	items := make([]string, 30)
	for i := range items {
		items[i] = strings.Repeat("x", 30)
	}
	trimmedRes, err := buildSuccessResult(ListResult[string]{Items: items, HasMore: true}, 400)
	if err != nil {
		t.Fatalf("buildSuccessResult list trim: %v", err)
	}
	text := trimmedRes.Content[0].(*mcp.TextContent).Text
	if len(text) > 400 {
		t.Fatalf("trimmed list exceeded maxBytes: len=%d", len(text))
	}
	var trimmedObj map[string]any
	_ = json.Unmarshal([]byte(text), &trimmedObj)
	if trimmedObj["truncated"] != true || trimmedObj["omitted_items"] == nil {
		t.Fatalf("expected truncation metadata, got %+v", trimmedObj)
	}

	// ListResult whose non-item overhead still exceeds maxBytes falls back to envelope.
	hugeOverhead := map[string]any{
		"items": []string{"a"},
		"meta":  strings.Repeat("m", 500),
	}
	envRes, err := buildSuccessResult(hugeOverhead, 300)
	if err != nil {
		t.Fatalf("buildSuccessResult envelope fallback: %v", err)
	}
	if len(envRes.Content[0].(*mcp.TextContent).Text) > 300 {
		t.Fatalf("envelope exceeded maxBytes")
	}

	// Non-list large payload with tiny cap hits empty preview branch.
	tinyEnv := buildTruncationEnvelope([]byte(strings.Repeat("z", 500)), 180)
	var tinyObj map[string]any
	_ = json.Unmarshal(tinyEnv, &tinyObj)
	if tinyObj["truncated"] != true {
		t.Fatalf("expected truncated=true in tiny envelope")
	}

	// UTF-8 safe truncation does not split multi-byte characters.
	if got := truncateUTF8("abc", 10); got != "abc" {
		t.Fatalf("got %q, want abc", got)
	}
	if got := truncateUTF8("abc", 0); got != "" {
		t.Fatalf("got %q, want empty", got)
	}
	// "é" is 2 bytes in UTF-8; cutting at 3 bytes from "aéa" must stop before "é" or after "é" cleanly.
	utf := truncateUTF8("aéé", 2)
	if utf != "a" {
		t.Fatalf("got %q, want %q", utf, "a")
	}
}

// TestErrorsAndUsageSanitization verifies ToolError translation, custom error
// translators, unserializable tool output, and that usage logs never leak secrets or args.
func TestErrorsAndUsageSanitization(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))

	sentinel := errors.New("api_rate_limit")
	mod := Module{
		Name: "svc",
		Tools: []Tool{
			{
				Name:        "ok",
				Description: "Echo safely.",
				Default:     true,
				Permission:  PermissionRead,
				InputSchema: json.RawMessage(`{"type":"object","properties":{"account":{"type":"string"},"token":{"type":"string"},"email":{"type":"string"}}}`),
				Annotations: ReadOnlyAnnotations("OK"),
				Handler: func(_ context.Context, call ToolCall) (any, error) {
					return map[string]any{"ok": true, "account": call.Account}, nil
				},
			},
			{
				Name:        "fail_custom",
				Description: "Return custom sentinel error.",
				Default:     true,
				Permission:  PermissionRead,
				Annotations: ReadOnlyAnnotations("Fail custom"),
				Handler: func(_ context.Context, _ ToolCall) (any, error) {
					return nil, sentinel
				},
			},
			{
				Name:        "fail_timeout",
				Description: "Return deadline exceeded.",
				Default:     true,
				Permission:  PermissionRead,
				Annotations: ReadOnlyAnnotations("Fail timeout"),
				Handler: func(_ context.Context, _ ToolCall) (any, error) {
					return nil, context.DeadlineExceeded
				},
			},
			{
				Name:        "fail_unknown",
				Description: "Return unknown error.",
				Default:     true,
				Permission:  PermissionRead,
				Annotations: ReadOnlyAnnotations("Fail unknown"),
				Handler: func(_ context.Context, _ ToolCall) (any, error) {
					return nil, errors.New("secret-db-password-123")
				},
			},
			{
				Name:        "fail_marshal",
				Description: "Return unserializable value.",
				Default:     true,
				Permission:  PermissionRead,
				Annotations: ReadOnlyAnnotations("Fail marshal"),
				Handler: func(_ context.Context, _ ToolCall) (any, error) {
					return make(chan int), nil
				},
			},
		},
	}

	// Inject a clock that steps backward once to cover the negative-duration guard.
	tick := 0
	base := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time {
		tick++
		if tick == 2 {
			return base.Add(-time.Second)
		}
		return base
	}

	srv, err := New(
		WithStderr(io.Discard),
		WithClock(clock),
		WithUsageRecorder(SlogUsageRecorder(logger)),
		WithErrorTranslator(func(err error) *ToolError {
			if errors.Is(err, sentinel) {
				return &ToolError{
					Code:      CodeRateLimited,
					Message:   "Upstream API rate limit reached.",
					Hint:      "Wait a few seconds and retry.",
					Retryable: true,
				}
			}
			return nil
		}),
		WithModule(mod),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	cs, cleanup := connectTestClient(t, ctx, srv, nil)
	defer cleanup()

	// Call with sensitive-looking arguments and verify they NEVER appear in usage logs.
	secretArg := "tok_super_secret_999"
	piiEmail := "alice@example.com"
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name: "svc_ok",
		Arguments: map[string]any{
			"account": "prod",
			"token":   secretArg,
			"email":   piiEmail,
		},
	})
	if err != nil || res.IsError {
		t.Fatalf("svc_ok failed: err=%v res=%+v", err, res)
	}

	for _, name := range []string{"svc_fail_custom", "svc_fail_timeout", "svc_fail_unknown", "svc_fail_marshal"} {
		r, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: map[string]any{}})
		if err != nil || !r.IsError {
			t.Fatalf("expected error result for %s", name)
		}
	}

	// Verify ToolError.Error() formatting and nil slog logger guard.
	te := NewToolError(CodeNotFound, "Missing item.", "Check ID.")
	if !strings.Contains(te.Error(), CodeNotFound) {
		t.Fatalf("unexpected ToolError.Error(): %s", te.Error())
	}
	SlogUsageRecorder(nil).Record(ctx, UsageEvent{Tool: "noop"})

	// Verify invalid JSON arguments directly via handleToolCall with a valid local identity.
	st, ct := mcp.NewInMemoryTransports()
	localSS, _ := srv.ConnectStdio(ctx, st)
	defer func() { _ = localSS.Close() }()
	localCS, _ := mcp.NewClient(&mcp.Implementation{Name: "raw-test", Version: "0.1.0"}, nil).Connect(ctx, ct, nil)
	defer func() { _ = localCS.Close() }()
	badArgsRes := srv.handleToolCall(ctx, srv.tools["svc_ok"], &mcp.CallToolRequest{
		Session: localSS,
		Params:  &mcp.CallToolParamsRaw{Arguments: json.RawMessage(`"not-an-object"`)},
	})
	if !badArgsRes.IsError {
		t.Fatalf("expected error for non-object raw arguments")
	}

	// Verify decodeToolArguments on null JSON object.
	argsMap, _, _, parseErr := decodeToolArguments(json.RawMessage("null"))
	if parseErr != nil || argsMap == nil {
		t.Fatalf("expected empty map for null arguments")
	}

	// Ensure NO secrets, PII, or raw internal errors leaked into usage logs.
	logs := logBuf.String()
	for _, forbidden := range []string{secretArg, piiEmail, "secret-db-password-123"} {
		if strings.Contains(logs, forbidden) {
			t.Fatalf("usage log leaked forbidden string %q:\n%s", forbidden, logs)
		}
	}
	if !strings.Contains(logs, `"account":"prod"`) || !strings.Contains(logs, `"error_code":"rate_limited"`) {
		t.Fatalf("expected account and error_code in usage log:\n%s", logs)
	}
}

// TestStdioTransportIsolation verifies that RunTransport writes only MCP frames
// to stdout and puts startup diagnostics and usage logs exclusively on stderr.
func TestStdioTransportIsolation(t *testing.T) {
	t.Parallel()

	var stderr bytes.Buffer
	srv, err := New(
		WithBranding(Branding{Name: "iso-mcp", Version: "0.1.0"}),
		WithStderr(&stderr),
		WithModule(sampleModule()),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	// Connect over pipe-backed IOTransport (same framing as StdioTransport).
	c2sR, c2sW := io.Pipe()
	s2cR, s2cW := io.Pipe()
	serverTransport := &mcp.IOTransport{Reader: c2sR, Writer: s2cW}
	clientTransport := &mcp.IOTransport{Reader: s2cR, Writer: c2sW}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- srv.RunTransport(ctx, serverTransport)
	}()

	client := mcp.NewClient(&mcp.Implementation{Name: "stdio-test", Version: "0.1.0"}, nil)
	cs, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("client.Connect over IOTransport: %v", err)
	}
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "crm_contacts_list", Arguments: map[string]any{}})
	if err != nil || res.IsError {
		t.Fatalf("CallTool over IOTransport: err=%v res=%+v", err, res)
	}
	_ = cs.Close()
	if err := <-done; err != nil {
		t.Fatalf("RunTransport returned error: %v", err)
	}
	cancel()

	if !strings.Contains(stderr.String(), "iso-mcp 0.1.0: mcp server running over stdio") {
		t.Fatalf("expected startup banner on stderr, got: %s", stderr.String())
	}
	if !strings.Contains(stderr.String(), `"transport":"stdio"`) {
		t.Fatalf("expected sanitized usage log on stderr, got: %s", stderr.String())
	}

	// Verify ContextWithTransport helper directly.
	if got := transportFromContext(ContextWithTransport(context.Background(), "http")); got != "http" {
		t.Fatalf("got transport %q, want http", got)
	}

	// Verify RunStdio exits cleanly when context is already cancelled.
	cancelCtx, cancelNow := context.WithCancel(context.Background())
	cancelNow()
	if err := srv.RunStdio(cancelCtx); err != nil {
		t.Fatalf("RunStdio with cancelled context returned error: %v", err)
	}

	// Verify RunTransport propagates transport error when context is not cancelled.
	if err := srv.RunTransport(context.Background(), failingTransport{}); err == nil {
		t.Fatalf("expected error from failingTransport")
	}
}

// failingTransport is a stub mcp.Transport whose Connect always fails.
type failingTransport struct{}

// Connect always returns an error.
func (failingTransport) Connect(context.Context) (mcp.Connection, error) {
	return nil, errors.New("transport unavailable")
}
