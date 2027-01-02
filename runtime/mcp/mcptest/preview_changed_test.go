package mcptest

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sync/atomic"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// fatalSpyTB intercepts t.Fatal calls in unit tests for AssertRejectsChangedPreview.
type fatalSpyTB struct {
	// TB embeds the real testing.TB for unused methods.
	testing.TB
	// called records whether Fatal was invoked.
	called bool
}

// Helper is a no-op so fatalSpyTB does not forward helper marks.
func (s *fatalSpyTB) Helper() {}

// Fatal records the failure and unwinds the call stack with a sentinel panic.
func (s *fatalSpyTB) Fatal(_ ...any) {
	s.called = true
	panic("spy-fatal")
}

// TestAssertRejectsChangedPreview exercises AssertRejectsChangedPreview and
// every failure path of checkRejectsChangedPreview and validateChangedPreviewResults.
func TestAssertRejectsChangedPreview(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	var count atomic.Int64
	count.Store(100)
	var executed atomic.Bool

	mod := sdkmcp.Module{
		Name: "mail",
		Tools: []sdkmcp.Tool{
			{
				Name:                "broadcast",
				Description:         "Send broadcast",
				Group:               "mail",
				Default:             true,
				Permission:          sdkmcp.PermissionWrite,
				RequireConfirmation: true,
				Annotations:         sdkmcp.WriteAnnotations("Send broadcast", false),
				InputSchema:         json.RawMessage(`{"type":"object","properties":{"list_id":{"type":"string"}},"required":["list_id"]}`),
				Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
					return sdkmcp.Preview{
						Summary: fmt.Sprintf("Send to list %v (%d recipients)", call.Arguments["list_id"], count.Load()),
						Details: map[string]any{"count": count.Load()},
					}, nil
				},
				Handler: func(_ context.Context, _ sdkmcp.ToolCall) (any, error) {
					executed.Store(true)
					return map[string]any{"sent": true}, nil
				},
			},
			{
				Name:        "ping",
				Description: "Read-only ping",
				Group:       "mail",
				Default:     true,
				Permission:  sdkmcp.PermissionRead,
				Annotations: sdkmcp.ReadOnlyAnnotations("Ping"),
				InputSchema: json.RawMessage(`{"type":"object","properties":{}}`),
				Handler: func(_ context.Context, _ sdkmcp.ToolCall) (any, error) {
					return map[string]any{"pong": true}, nil
				},
			},
		},
	}

	srv, err := sdkmcp.New(sdkmcp.WithStderr(io.Discard), sdkmcp.AllowWrite(), sdkmcp.WithModule(mod))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	AssertRejectsChangedPreview(ctx, t, srv, ChangedPreviewConfig{
		Tool:      "mail_broadcast",
		Arguments: map[string]any{"list_id": "vip"},
		Mutate: func() {
			count.Store(50000)
		},
		VerifyNotExecuted: func() {
			if executed.Load() {
				t.Fatal("handler executed despite changed preview")
			}
		},
	})

	// Error paths in checkRejectsChangedPreview.
	if err := checkRejectsChangedPreview(ctx, srv, ChangedPreviewConfig{}); err == nil {
		t.Fatal("missing Tool must error")
	}
	if err := checkRejectsChangedPreview(ctx, srv, ChangedPreviewConfig{Tool: "mail_broadcast"}); err == nil {
		t.Fatal("missing Mutate must error")
	}
	cancelledCtx, cancel := context.WithCancel(ctx)
	cancel()
	if err := checkRejectsChangedPreview(cancelledCtx, srv, ChangedPreviewConfig{Tool: "mail_broadcast", Mutate: func() {}}); err == nil {
		t.Fatal("cancelled context NewHarness must error")
	}
	if err := checkRejectsChangedPreview(ctx, srv, ChangedPreviewConfig{Tool: "mail_broadcast", Arguments: map[string]any{}, Mutate: func() {}}); err == nil {
		t.Fatal("invalid initial preview call must error")
	}
	if err := checkRejectsChangedPreview(ctx, srv, ChangedPreviewConfig{Tool: "mail_ping", Arguments: map[string]any{}, Mutate: func() {}}); err == nil {
		t.Fatal("non-confirmation tool without confirm_token must error")
	}
	if err := checkRejectsChangedPreview(ctx, srv, ChangedPreviewConfig{Tool: "mail_broadcast", Arguments: map[string]any{"list_id": "vip"}, Mutate: func() {}}); err == nil {
		t.Fatal("unchanged preview that executes must error")
	}
	// Error path where preview fails during confirmation (returns non-preview_changed error).
	badMod := sdkmcp.Module{
		Name: "errprev",
		Tools: []sdkmcp.Tool{{
			Name:                "act",
			Description:         "Act",
			Group:               "g",
			Default:             true,
			Permission:          sdkmcp.PermissionWrite,
			RequireConfirmation: true,
			Annotations:         sdkmcp.WriteAnnotations("Act", false),
			InputSchema:         json.RawMessage(`{"type":"object","properties":{}}`),
			Preview: func(_ context.Context, _ sdkmcp.ToolCall) (sdkmcp.Preview, error) {
				if count.Load() == 999 {
					return sdkmcp.Preview{}, sdkmcp.NewToolError(sdkmcp.CodeNotFound, "gone", "stop")
				}
				return sdkmcp.Preview{Summary: "ok"}, nil
			},
			Handler: func(_ context.Context, _ sdkmcp.ToolCall) (any, error) { return map[string]any{"ok": true}, nil },
		}},
	}
	badSrv, _ := sdkmcp.New(sdkmcp.WithStderr(io.Discard), sdkmcp.AllowWrite(), sdkmcp.WithModule(badMod))
	if err := checkRejectsChangedPreview(ctx, badSrv, ChangedPreviewConfig{
		Tool:   "errprev_act",
		Mutate: func() { count.Store(999) },
	}); err == nil {
		t.Fatal("non-preview_changed error during confirm must fail checkRejectsChangedPreview")
	}

	// Direct unit coverage for validateChangedPreviewResults edge cases.
	mkRes := func(body string, isErr bool) *mcp.CallToolResult {
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: body}},
			IsError: isErr,
		}
	}
	validChanged := mkRes(`{"code":"preview_changed","confirm_token":"cfm_new","preview":{"summary":"new"}}`, true)
	if err := validateChangedPreviewResults("t", "cfm_old", mkRes(`{"code":"preview_changed","confirm_token":"cfm_old","preview":{"summary":"new"}}`, true), nil); err == nil {
		t.Fatal("reused confirm_token must fail")
	}
	if err := validateChangedPreviewResults("t", "cfm_old", validChanged, mkRes(`{"ok":true}`, false)); err == nil {
		t.Fatal("non-error replay must fail")
	}
	if err := validateChangedPreviewResults("t", "cfm_old", validChanged, mkRes(`{"code":"other_error"}`, true)); err == nil {
		t.Fatal("wrong replay error code must fail")
	}

	// Cover AssertRejectsChangedPreview calling t.Fatal.
	spy := &fatalSpyTB{TB: t}
	func() {
		defer func() { _ = recover() }()
		AssertRejectsChangedPreview(ctx, spy, srv, ChangedPreviewConfig{})
	}()
	if !spy.called {
		t.Fatal("expected AssertRejectsChangedPreview to call Fatal on invalid config")
	}
}
