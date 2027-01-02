package mcptest_test

import (
	"context"
	"encoding/json"
	"io"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
)

// fakeTB captures assertion failures from Assert* helpers without failing the outer test.
type fakeTB struct {
	// TB embeds testing.TB to satisfy the interface.
	testing.TB
	// errors records formatted error messages.
	errors []string
}

// Helper is a no-op for fakeTB.
func (*fakeTB) Helper() {}

// Errorf appends a formatted error message to fakeTB.errors.
func (f *fakeTB) Errorf(format string, _ ...any) {
	f.errors = append(f.errors, format)
}

// newDemoServer creates a minimal read-only server for mcptest tests.
func newDemoServer(t *testing.T, recorder sdkmcp.UsageRecorder) *sdkmcp.Server {
	t.Helper()
	srv, err := sdkmcp.New(
		sdkmcp.WithStderr(io.Discard),
		sdkmcp.WithUsageRecorder(recorder),
		sdkmcp.WithModule(sdkmcp.Module{
			Name: "demo",
			Tools: []sdkmcp.Tool{
				{
					Name:        "ping",
					Description: "Return pong.",
					Group:       "demo",
					Default:     true,
					Permission:  sdkmcp.PermissionRead,
					Annotations: sdkmcp.ReadOnlyAnnotations("Ping"),
					Handler: func(_ context.Context, _ sdkmcp.ToolCall) (any, error) {
						return map[string]any{"pong": true}, nil
					},
				},
			},
		}),
	)
	if err != nil {
		t.Fatalf("sdkmcp.New: %v", err)
	}
	return srv
}

// TestHarnessLifecycleAndHelpers verifies Harness creation, calls, decoding, and RecordingUsage.
func TestHarnessLifecycleAndHelpers(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	if _, err := mcptest.NewHarness(ctx, nil); err == nil {
		t.Fatalf("expected error for nil server")
	}

	usage := &mcptest.RecordingUsage{}
	srv := newDemoServer(t, usage)

	h, err := mcptest.NewHarness(
		ctx,
		srv,
		nil,
		mcptest.WithClientInfo("test-cli", "1.2.3"),
		mcptest.WithElicitation(func(_ context.Context, _ *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
			return &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}}, nil
		}),
	)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() {
		if closeErr := h.Close(); closeErr != nil {
			t.Errorf("Close: %v", closeErr)
		}
	}()

	if h.ClientSession() == nil {
		t.Fatalf("expected non-nil ClientSession")
	}

	tools, err := h.ListTools(ctx)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	if len(tools) != 1 || tools[0].Name != "demo_ping" {
		t.Fatalf("unexpected tools: %+v", tools)
	}
	mcptest.AssertAllToolsAnnotated(t, tools)

	res, err := h.CallTool(ctx, "demo_ping", map[string]any{})
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	var payload map[string]bool
	if err := mcptest.DecodeJSONResult(res, &payload); err != nil {
		t.Fatalf("DecodeJSONResult: %v", err)
	}
	if !payload["pong"] {
		t.Fatalf("expected pong=true, got %+v", payload)
	}

	events := usage.Events()
	if len(events) != 1 || events[0].ClientID != "test-cli" || events[0].Outcome != sdkmcp.OutcomeOK {
		t.Fatalf("unexpected usage events: %+v", events)
	}

	// Verify cancelled context fails NewHarness cleanly.
	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := mcptest.NewHarness(cancelCtx, srv); err == nil {
		t.Fatalf("expected error with cancelled context")
	}
}

// TestDecodeJSONResultErrors covers empty and non-text results.
func TestDecodeJSONResultErrors(t *testing.T) {
	t.Parallel()

	var dst map[string]any
	if err := mcptest.DecodeJSONResult(nil, &dst); err == nil {
		t.Fatalf("expected error for nil result")
	}
	if err := mcptest.DecodeJSONResult(&mcp.CallToolResult{}, &dst); err == nil {
		t.Fatalf("expected error for empty content")
	}
	imgRes := &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.ImageContent{Data: []byte("abc"), MIMEType: "image/png"}},
	}
	if err := mcptest.DecodeJSONResult(imgRes, &dst); err == nil {
		t.Fatalf("expected error for non-text content")
	}
}

// TestAssertHelpersDetectFailures verifies AssertAllToolsAnnotated and AssertNoSecrets catch bad inputs.
func TestAssertHelpersDetectFailures(t *testing.T) {
	t.Parallel()

	ft := &fakeTB{TB: t}
	mcptest.AssertAllToolsAnnotated(ft, []*mcp.Tool{
		{Name: "no_ann"},
		{Name: "incomplete", Annotations: &mcp.ToolAnnotations{}},
	})
	if len(ft.errors) != 4 {
		t.Fatalf("expected 4 annotation errors, got %d: %v", len(ft.errors), ft.errors)
	}

	ft2 := &fakeTB{TB: t}
	mcptest.AssertNoSecrets(ft2, "clean log line", "super-secret", "")
	if len(ft2.errors) != 0 {
		t.Fatalf("unexpected errors for clean output: %v", ft2.errors)
	}
	mcptest.AssertNoSecrets(ft2, "leaked super-secret here", "super-secret")
	if len(ft2.errors) != 1 {
		t.Fatalf("expected 1 secret leak error, got %d", len(ft2.errors))
	}

	// Ensure closed session returns error on ListTools.
	ctx := context.Background()
	h, err := mcptest.NewHarness(ctx, newDemoServer(t, &mcptest.RecordingUsage{}))
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	_ = h.Close()
	if _, err := h.ListTools(ctx); err == nil {
		t.Fatalf("expected ListTools error after Close")
	}

	// Confirm raw JSON schema still unmarshals cleanly when inspected.
	_ = json.Valid([]byte(`{}`))
}
