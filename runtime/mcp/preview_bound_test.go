package sdkmcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

// TestPreviewBoundConfirmationToken verifies preview-bound confirm_token
// behavior: Summary change, Details-only change, unchanged execution, fresh
// token usability, rejection of replaying spent tokens, preview error/panic
// blocking execution, and unmarshalable Details hashing.
func TestPreviewBoundConfirmationToken(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	var count atomic.Int64
	count.Store(100)
	var detailTag atomic.Value
	detailTag.Store("v1")
	var failPreview atomic.Bool
	var executions atomic.Int64

	mod := Module{
		Name: "campaign",
		Tools: []Tool{{
			Name:                "send",
			Description:         "Send campaign",
			Group:               "campaigns",
			Default:             true,
			Permission:          PermissionWrite,
			RequireConfirmation: true,
			Annotations:         WriteAnnotations("Send campaign", false),
			InputSchema:         json.RawMessage(`{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]}`),
			Preview: func(_ context.Context, call ToolCall) (Preview, error) {
				if failPreview.Load() {
					return Preview{}, errors.New("upstream unavailable")
				}
				return Preview{
					Summary: fmt.Sprintf("Send campaign %v to %d contacts", call.Arguments["id"], count.Load()),
					Details: map[string]any{"recipient_count": count.Load(), "tag": detailTag.Load().(string)},
				}, nil
			},
			Handler: func(_ context.Context, _ ToolCall) (any, error) {
				executions.Add(1)
				return map[string]any{"sent": count.Load()}, nil
			},
		}},
	}

	srv, err := New(WithStderr(io.Discard), AllowWrite(), WithModule(mod))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	cs, cleanup := connectTestClient(t, ctx, srv, nil)
	defer cleanup()

	// 1. Initial preview for 100 contacts.
	res1, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "campaign_send",
		Arguments: map[string]any{"id": "c1"},
	})
	if err != nil || res1.IsError {
		t.Fatalf("initial preview failed: res=%+v err=%v", res1, err)
	}
	var prev1 struct {
		ConfirmToken string `json:"confirm_token"`
	}
	_ = json.Unmarshal([]byte(res1.Content[0].(*mcp.TextContent).Text), &prev1)

	// 2. List grows to 50000 before confirmation -> must refuse with preview_changed,
	// spend the old token, execute nothing, and return a fresh preview + fresh token.
	count.Store(50000)
	res2, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "campaign_send",
		Arguments: map[string]any{"id": "c1", "confirm_token": prev1.ConfirmToken},
	})
	if err != nil || !res2.IsError {
		t.Fatalf("changed Summary must fail with preview_changed, got res=%+v err=%v", res2, err)
	}
	if executions.Load() != 0 {
		t.Fatalf("handler must not execute on preview_changed, got %d executions", executions.Load())
	}
	var changed1 struct {
		Code         string  `json:"code"`
		ConfirmToken string  `json:"confirm_token"`
		Preview      Preview `json:"preview"`
	}
	_ = json.Unmarshal([]byte(res2.Content[0].(*mcp.TextContent).Text), &changed1)
	if changed1.Code != CodePreviewChanged {
		t.Fatalf("code=%q, want %q", changed1.Code, CodePreviewChanged)
	}
	if changed1.ConfirmToken == "" || changed1.ConfirmToken == prev1.ConfirmToken {
		t.Fatalf("expected fresh confirm_token, got %q", changed1.ConfirmToken)
	}
	if !strings.Contains(changed1.Preview.Summary, "50000") {
		t.Fatalf("refreshed preview must show 50000, got %q", changed1.Preview.Summary)
	}

	// 3. Replaying the spent first token returns invalid_confirm_token.
	resReplay, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "campaign_send",
		Arguments: map[string]any{"id": "c1", "confirm_token": prev1.ConfirmToken},
	})
	if err != nil || !resReplay.IsError {
		t.Fatalf("replayed token must fail")
	}
	var replayErr ToolError
	_ = json.Unmarshal([]byte(resReplay.Content[0].(*mcp.TextContent).Text), &replayErr)
	if replayErr.Code != CodeInvalidConfirmToken {
		t.Fatalf("replayed token code=%q, want %q", replayErr.Code, CodeInvalidConfirmToken)
	}

	// 4. Only Details changes -> must also refuse with preview_changed and issue another fresh token.
	detailTag.Store("v2")
	res3, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "campaign_send",
		Arguments: map[string]any{"id": "c1", "confirm_token": changed1.ConfirmToken},
	})
	if err != nil || !res3.IsError {
		t.Fatalf("changed Details must fail with preview_changed")
	}
	var changed2 struct {
		Code         string `json:"code"`
		ConfirmToken string `json:"confirm_token"`
	}
	_ = json.Unmarshal([]byte(res3.Content[0].(*mcp.TextContent).Text), &changed2)
	if changed2.Code != CodePreviewChanged || changed2.ConfirmToken == "" {
		t.Fatalf("expected preview_changed with fresh token, got %+v", changed2)
	}

	// 5. Preview failure during confirmation blocks execution (and does not consume blindly).
	failPreview.Store(true)
	resErr, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "campaign_send",
		Arguments: map[string]any{"id": "c1", "confirm_token": changed2.ConfirmToken},
	})
	if err != nil || !resErr.IsError {
		t.Fatalf("preview error during confirm must fail")
	}
	if executions.Load() != 0 {
		t.Fatalf("handler must not execute when preview errors")
	}
	failPreview.Store(false)

	// 6. Confirming when preview is unchanged executes exactly once.
	resOK, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "campaign_send",
		Arguments: map[string]any{"id": "c1", "confirm_token": changed2.ConfirmToken},
	})
	if err != nil || resOK.IsError {
		t.Fatalf("unchanged preview confirm failed: res=%+v err=%v", resOK, err)
	}
	if executions.Load() != 1 {
		t.Fatalf("expected 1 execution, got %d", executions.Load())
	}

	// 7. Unmarshalable Details fallback hash still differentiates distinct previews.
	h1 := canonicalPreviewHash(Preview{Summary: "A", Details: map[string]any{"fn": func() {}}})
	h2 := canonicalPreviewHash(Preview{Summary: "B", Details: map[string]any{"fn": func() {}}})
	if h1 == h2 {
		t.Fatal("distinct unmarshalable previews must not hash identically")
	}
}

// TestPreviewBoundConfirmationRequestState verifies SEP-2322 RequestState
// preview binding: changed Summary or Details returns preview_changed with a
// fresh InputRequests + RequestState, spent RequestState cannot be replayed,
// and confirming the fresh RequestState executes when unchanged.
func TestPreviewBoundConfirmationRequestState(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	var amount atomic.Value
	amount.Store("100.00")
	var executions atomic.Int64

	mod := Module{
		Name: "pay",
		Tools: []Tool{{
			Name:                "charge",
			Description:         "Charge customer",
			Group:               "billing",
			Default:             true,
			Permission:          PermissionWrite,
			RequireConfirmation: true,
			Annotations:         WriteAnnotations("Charge customer", false),
			InputSchema:         json.RawMessage(`{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]}`),
			Preview: func(_ context.Context, _ ToolCall) (Preview, error) {
				return Preview{
					Summary: "Charge BRL " + amount.Load().(string),
					Details: map[string]any{"amount": amount.Load().(string)},
				}, nil
			},
			Handler: func(_ context.Context, _ ToolCall) (any, error) {
				executions.Add(1)
				return map[string]any{"charged": amount.Load().(string)}, nil
			},
		}},
	}

	srv, err := New(WithStderr(io.Discard), AllowWrite(), WithModule(mod))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	// Connect a client advertising form elicitation and override negotiated protocol version to SEP-2322.
	st, ct := mcp.NewInMemoryTransports()
	serverSess, err := srv.ConnectStdio(ctx, st)
	if err != nil {
		t.Fatalf("ConnectStdio: %v", err)
	}
	defer func() { _ = serverSess.Close() }()
	cl := mcp.NewClient(&mcp.Implementation{Name: "sep2322", Version: "1.0.0"}, &mcp.ClientOptions{
		Capabilities: &mcp.ClientCapabilities{
			Elicitation: &mcp.ElicitationCapabilities{
				Form: &mcp.FormElicitationCapabilities{},
			},
		},
	})
	cs, err := cl.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatalf("client Connect: %v", err)
	}
	defer func() { _ = cs.Close() }()
	serverSess.InitializeParams().ProtocolVersion = multiRoundTripProtocolVersion

	reg := srv.tools["pay_charge"]
	baseCall := ToolCall{
		Identity:  auth.Identity{Subject: "local", ClientID: "sep2322"},
		Arguments: map[string]any{"id": "inv1"},
	}

	// 1. Initial call issues RequestState bound to preview for 100.00.
	res1, outcome1, _ := srv.confirmDangerousAction(ctx, reg, &mcp.CallToolRequest{
		Session: serverSess,
		Params:  &mcp.CallToolParamsRaw{Name: "pay_charge"},
	}, baseCall, "")
	if outcome1 != OutcomePreview || res1.RequestState == "" || len(res1.InputRequests) == 0 {
		t.Fatalf("expected initial SEP-2322 RequestState, got outcome=%s res=%+v", outcome1, res1)
	}

	// 2. Amount changes to 999.00 before confirmation -> returns preview_changed + fresh RequestState.
	amount.Store("999.00")
	res2, outcome2, code2 := srv.confirmDangerousAction(ctx, reg, &mcp.CallToolRequest{
		Session: serverSess,
		Params: &mcp.CallToolParamsRaw{
			Name:         "pay_charge",
			RequestState: res1.RequestState,
			InputResponses: mcp.InputResponseMap{
				confirmInputRequestID: &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}},
			},
		},
	}, baseCall, "")
	if outcome2 != OutcomeDenied || code2 != CodePreviewChanged {
		t.Fatalf("expected preview_changed, got outcome=%s code=%q", outcome2, code2)
	}
	if res2.RequestState == "" || res2.RequestState == res1.RequestState || len(res2.InputRequests) == 0 {
		t.Fatalf("expected fresh RequestState and InputRequests on preview_changed, got %+v", res2)
	}

	// 3. Replaying old RequestState returns invalid_confirm_token.
	_, outcomeReplay, codeReplay := srv.confirmDangerousAction(ctx, reg, &mcp.CallToolRequest{
		Session: serverSess,
		Params: &mcp.CallToolParamsRaw{
			Name:         "pay_charge",
			RequestState: res1.RequestState,
			InputResponses: mcp.InputResponseMap{
				confirmInputRequestID: &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}},
			},
		},
	}, baseCall, "")
	if outcomeReplay != OutcomeDenied || codeReplay != CodeInvalidConfirmToken {
		t.Fatalf("replayed RequestState got outcome=%s code=%q", outcomeReplay, codeReplay)
	}

	// 4. Confirming fresh RequestState while amount stays 999.00 succeeds (nil CallToolResult).
	resOK, _, _ := srv.confirmDangerousAction(ctx, reg, &mcp.CallToolRequest{
		Session: serverSess,
		Params: &mcp.CallToolParamsRaw{
			Name:         "pay_charge",
			RequestState: res2.RequestState,
			InputResponses: mcp.InputResponseMap{
				confirmInputRequestID: &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}},
			},
		},
	}, baseCall, "")
	if resOK != nil {
		t.Fatalf("unchanged SEP-2322 confirmation should proceed (nil), got %+v", resOK)
	}
}

// TestPreviewBoundConfirmationElicitation verifies single-round-trip Elicitation
// recomputes and compares the preview after user approval, rejecting with
// preview_changed when state changed and blocking execution if re-preview
// errors or panics.
func TestPreviewBoundConfirmationElicitation(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	var stage atomic.Value
	stage.Store("v1")
	var failSecond atomic.Bool
	var panicSecond atomic.Bool
	var previewCalls atomic.Int64
	var executions atomic.Int64

	mod := Module{
		Name: "elicit",
		Tools: []Tool{{
			Name:                "run",
			Description:         "Run action",
			Group:               "ops",
			Default:             true,
			Permission:          PermissionWrite,
			RequireConfirmation: true,
			Annotations:         WriteAnnotations("Run action", false),
			InputSchema:         json.RawMessage(`{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]}`),
			Preview: func(_ context.Context, _ ToolCall) (Preview, error) {
				n := previewCalls.Add(1)
				if n%2 == 0 {
					if panicSecond.Load() {
						panic("re-preview boom")
					}
					if failSecond.Load() {
						return Preview{}, errors.New("re-preview failed")
					}
				}
				return Preview{
					Summary: "Run action state=" + stage.Load().(string),
					Details: map[string]any{"state": stage.Load().(string)},
				}, nil
			},
			Handler: func(_ context.Context, _ ToolCall) (any, error) {
				executions.Add(1)
				return map[string]any{"ok": true}, nil
			},
		}},
	}

	srv, err := New(WithStderr(io.Discard), AllowWrite(), WithModule(mod))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	mutateOnElicit := true
	srv.elicitFn = func(_ context.Context, _ *mcp.ServerSession, _ *mcp.ElicitParams) (*mcp.ElicitResult, error) {
		if mutateOnElicit {
			stage.Store("v2")
		}
		return &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}}, nil
	}
	st, ct := mcp.NewInMemoryTransports()
	serverSess, err := srv.ConnectStdio(ctx, st)
	if err != nil {
		t.Fatalf("ConnectStdio: %v", err)
	}
	defer func() { _ = serverSess.Close() }()
	cl := mcp.NewClient(&mcp.Implementation{Name: "legacy-elicit", Version: "1.0.0"}, &mcp.ClientOptions{
		Capabilities: &mcp.ClientCapabilities{
			Elicitation: &mcp.ElicitationCapabilities{
				Form: &mcp.FormElicitationCapabilities{},
			},
		},
	})
	cs, err := cl.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatalf("client Connect: %v", err)
	}
	defer func() { _ = cs.Close() }()
	// Force pre-SEP-2322 single-round-trip Elicitation so s.elicitFn is exercised.
	serverSess.InitializeParams().ProtocolVersion = "2025-11-25"

	// 1. State changes while waiting for Elicitation approval -> preview_changed, nothing executed.
	res1, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "elicit_run", Arguments: map[string]any{"id": "1"}})
	if err != nil || !res1.IsError {
		t.Fatalf("expected preview_changed error, got res=%+v err=%v", res1, err)
	}
	if executions.Load() != 0 {
		t.Fatalf("handler must not execute on elicitation preview_changed")
	}
	var te ToolError
	_ = json.Unmarshal([]byte(res1.Content[0].(*mcp.TextContent).Text), &te)
	if te.Code != CodePreviewChanged {
		t.Fatalf("code=%q, want %q", te.Code, CodePreviewChanged)
	}

	// 2. Re-preview error after approval blocks execution.
	mutateOnElicit = false
	failSecond.Store(true)
	res2, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "elicit_run", Arguments: map[string]any{"id": "1"}})
	if err != nil || !res2.IsError || executions.Load() != 0 {
		t.Fatalf("re-preview error must block execution, got res=%+v execs=%d", res2, executions.Load())
	}
	failSecond.Store(false)

	// 3. Re-preview panic after approval blocks execution cleanly.
	panicSecond.Store(true)
	res3, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "elicit_run", Arguments: map[string]any{"id": "1"}})
	if err != nil || !res3.IsError || executions.Load() != 0 {
		t.Fatalf("re-preview panic must block execution, got res=%+v execs=%d", res3, executions.Load())
	}
	panicSecond.Store(false)

	// 4. Declining in single-round-trip Elicitation returns confirmation_declined without re-previewing.
	origElicit := srv.elicitFn
	srv.elicitFn = func(_ context.Context, _ *mcp.ServerSession, _ *mcp.ElicitParams) (*mcp.ElicitResult, error) {
		return &mcp.ElicitResult{Action: "decline"}, nil
	}
	resDecline, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "elicit_run", Arguments: map[string]any{"id": "1"}})
	if err != nil || !resDecline.IsError || executions.Load() != 0 {
		t.Fatalf("declined elicitation must not execute, got res=%+v execs=%d", resDecline, executions.Load())
	}
	srv.elicitFn = origElicit

	// 5. Unchanged preview executes normally.
	res4, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "elicit_run", Arguments: map[string]any{"id": "1"}})
	if err != nil || res4.IsError || executions.Load() != 1 {
		t.Fatalf("unchanged elicitation should execute once, got res=%+v execs=%d", res4, executions.Load())
	}
}

// TestPreviewCompareValueAndConcurrency verifies Preview.CompareValue stays
// hidden from users, allows self-changing display text (like timestamps) to
// confirm, rejects when CompareValue changes, and handles concurrent confirms
// atomically under -race.
func TestPreviewCompareValueAndConcurrency(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	var tick atomic.Int64
	var material atomic.Value
	material.Store("recipients=100")
	var executions atomic.Int64

	mod := Module{
		Name: "timed",
		Tools: []Tool{{
			Name:                "send",
			Description:         "Send timed message",
			Group:               "ops",
			Default:             true,
			Permission:          PermissionWrite,
			RequireConfirmation: true,
			Annotations:         WriteAnnotations("Send timed message", false),
			InputSchema:         json.RawMessage(`{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]}`),
			Preview: func(_ context.Context, _ ToolCall) (Preview, error) {
				n := tick.Add(1)
				return Preview{
					Summary:      fmt.Sprintf("Send message at tick=%d (%s)", n, material.Load().(string)),
					Details:      map[string]any{"checked_at": fmt.Sprintf("2027-01-01T12:00:%02dZ", n)},
					CompareValue: "SECRET_INTERNAL_COMPARE_KEY:" + material.Load().(string),
				}, nil
			},
			Handler: func(_ context.Context, _ ToolCall) (any, error) {
				executions.Add(1)
				return map[string]any{"ok": true}, nil
			},
		}},
	}

	srv, err := New(WithStderr(io.Discard), AllowWrite(), WithModule(mod))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	cs, cleanup := connectTestClient(t, ctx, srv, nil)
	defer cleanup()

	// 1. CompareValue must NEVER appear in serialized preview JSON.
	res1, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "timed_send", Arguments: map[string]any{"id": "1"}})
	if err != nil || res1.IsError {
		t.Fatalf("preview failed: %v", err)
	}
	raw1 := res1.Content[0].(*mcp.TextContent).Text
	if strings.Contains(raw1, "SECRET_INTERNAL_COMPARE_KEY") {
		t.Fatalf("CompareValue must not be exposed in JSON: %s", raw1)
	}
	var prev1 struct {
		ConfirmToken string `json:"confirm_token"`
	}
	_ = json.Unmarshal([]byte(raw1), &prev1)

	// 2. Concurrent confirmation of the same token with unchanged CompareValue:
	// tick increments on every preview, yet EXACTLY ONE goroutine succeeds!
	const workers = 8
	var wg sync.WaitGroup
	var okCount atomic.Int64
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, cErr := cs.CallTool(ctx, &mcp.CallToolParams{
				Name:      "timed_send",
				Arguments: map[string]any{"id": "1", "confirm_token": prev1.ConfirmToken},
			})
			if cErr == nil && !r.IsError {
				okCount.Add(1)
			}
		}()
	}
	wg.Wait()
	if okCount.Load() != 1 || executions.Load() != 1 {
		t.Fatalf("expected exactly 1 concurrent confirmation to execute, got ok=%d exec=%d", okCount.Load(), executions.Load())
	}

	// 3. Changing CompareValue still triggers preview_changed.
	res2, _ := cs.CallTool(ctx, &mcp.CallToolParams{Name: "timed_send", Arguments: map[string]any{"id": "2"}})
	var prev2 struct {
		ConfirmToken string `json:"confirm_token"`
	}
	_ = json.Unmarshal([]byte(res2.Content[0].(*mcp.TextContent).Text), &prev2)
	material.Store("recipients=50000")
	res3, _ := cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "timed_send",
		Arguments: map[string]any{"id": "2", "confirm_token": prev2.ConfirmToken},
	})
	if !res3.IsError {
		t.Fatal("changing CompareValue must reject with preview_changed")
	}
	var te ToolError
	_ = json.Unmarshal([]byte(res3.Content[0].(*mcp.TextContent).Text), &te)
	if te.Code != CodePreviewChanged {
		t.Fatalf("code=%q, want %q", te.Code, CodePreviewChanged)
	}
	_ = time.Second
}
