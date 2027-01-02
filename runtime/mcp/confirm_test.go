package sdkmcp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// TestElicitationConfirmationFlows verifies accept, decline, cancel, and client errors
// when the client supports MCP Elicitation.
func TestElicitationConfirmationFlows(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	cases := []struct {
		name        string
		elicit      func(context.Context, *mcp.ElicitRequest) (*mcp.ElicitResult, error)
		wantCallErr bool
		wantErr     bool
		wantCode    string
	}{
		{
			name: "accept true executes",
			elicit: func(_ context.Context, _ *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
				return &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}}, nil
			},
			wantErr: false,
		},
		{
			name: "accept false declines",
			elicit: func(_ context.Context, _ *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
				return &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": false}}, nil
			},
			wantErr:  true,
			wantCode: CodeConfirmationDeclined,
		},
		{
			name: "decline",
			elicit: func(_ context.Context, _ *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
				return &mcp.ElicitResult{Action: "decline"}, nil
			},
			wantErr:  true,
			wantCode: CodeConfirmationDeclined,
		},
		{
			name: "cancel",
			elicit: func(_ context.Context, _ *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
				return &mcp.ElicitResult{Action: "cancel"}, nil
			},
			wantErr:  true,
			wantCode: CodeConfirmationCancelled,
		},
		{
			name: "elicit error",
			elicit: func(_ context.Context, _ *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
				return nil, errors.New("dialog failed")
			},
			wantCallErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv, err := New(
				WithStderr(io.Discard),
				WithGroups("contacts"),
				AllowDelete(),
				WithModule(sampleModule()),
			)
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			cs, cleanup := connectTestClient(t, ctx, srv, &mcp.ClientOptions{
				ElicitationHandler: tc.elicit,
				Capabilities: &mcp.ClientCapabilities{
					Elicitation: &mcp.ElicitationCapabilities{
						Form: &mcp.FormElicitationCapabilities{},
					},
				},
			})
			defer cleanup()

			res, err := cs.CallTool(ctx, &mcp.CallToolParams{
				Name:      "crm_contacts_delete",
				Arguments: map[string]any{"id": "c1"},
			})
			if tc.wantCallErr {
				if err == nil {
					t.Fatalf("expected CallTool error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("CallTool: %v", err)
			}
			if res.IsError != tc.wantErr {
				t.Fatalf("IsError=%v, want %v (body=%s)", res.IsError, tc.wantErr, res.Content[0].(*mcp.TextContent).Text)
			}
			if tc.wantErr {
				var te ToolError
				_ = json.Unmarshal([]byte(res.Content[0].(*mcp.TextContent).Text), &te)
				if te.Code != tc.wantCode {
					t.Fatalf("got error code %q, want %q", te.Code, tc.wantCode)
				}
			}
		})
	}
}

// TestConfirmTokenFallbackSecurity verifies single-use, argument binding,
// account binding, expiration, and RequireElicitationForBulk enforcement.
func TestConfirmTokenFallbackSecurity(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }

	srv, err := New(
		WithStderr(io.Discard),
		WithGroups("contacts", "admin"),
		AllowDelete(),
		AllowBulkDestructive(),
		RequireElicitationForBulk(),
		WithConfirmTTL(time.Minute),
		WithClock(clock),
		WithModule(sampleModule()),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	cs, cleanup := connectTestClient(t, ctx, srv, nil)
	defer cleanup()

	// Bulk destructive with RequireElicitationForBulk is blocked when client lacks elicitation.
	bulkRes, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "crm_contacts_purge", Arguments: map[string]any{}})
	if err != nil || !bulkRes.IsError {
		t.Fatalf("expected elicitation_required for bulk tool")
	}
	var te ToolError
	_ = json.Unmarshal([]byte(bulkRes.Content[0].(*mcp.TextContent).Text), &te)
	if te.Code != CodeElicitationRequired {
		t.Fatalf("got %q, want %q", te.Code, CodeElicitationRequired)
	}

	// Step 1: request preview + confirm_token.
	prevRes, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "crm_contacts_delete",
		Arguments: map[string]any{"id": "c1", "account": "sales"},
	})
	if err != nil || prevRes.IsError {
		t.Fatalf("preview failed: err=%v res=%+v", err, prevRes)
	}
	var previewOut struct {
		Status       string `json:"status"`
		ConfirmToken string `json:"confirm_token"`
	}
	_ = json.Unmarshal([]byte(prevRes.Content[0].(*mcp.TextContent).Text), &previewOut)
	if previewOut.Status != "confirmation_required" || previewOut.ConfirmToken == "" {
		t.Fatalf("unexpected preview payload: %+v", previewOut)
	}

	// Changed argument must reject AND consume the token.
	tamperedRes, _ := cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "crm_contacts_delete",
		Arguments: map[string]any{"id": "c2", "account": "sales", "confirm_token": previewOut.ConfirmToken},
	})
	if !tamperedRes.IsError {
		t.Fatalf("expected error for tampered arguments")
	}

	// Reusing the same token with original arguments must also fail (single-use).
	replayRes, _ := cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "crm_contacts_delete",
		Arguments: map[string]any{"id": "c1", "account": "sales", "confirm_token": previewOut.ConfirmToken},
	})
	if !replayRes.IsError {
		t.Fatalf("expected error when replaying consumed token")
	}

	// Issue fresh token and succeed with exact match.
	prevRes2, _ := cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "crm_contacts_delete",
		Arguments: map[string]any{"id": "c1", "account": "sales"},
	})
	_ = json.Unmarshal([]byte(prevRes2.Content[0].(*mcp.TextContent).Text), &previewOut)
	okRes, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "crm_contacts_delete",
		Arguments: map[string]any{"id": "c1", "account": "sales", "confirm_token": previewOut.ConfirmToken},
	})
	if err != nil || okRes.IsError {
		t.Fatalf("expected delete to succeed with valid token: err=%v res=%+v", err, okRes)
	}

	// Issue token, advance clock past TTL, and verify expiration rejects it.
	prevRes3, _ := cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "crm_contacts_delete",
		Arguments: map[string]any{"id": "c1", "account": "sales"},
	})
	_ = json.Unmarshal([]byte(prevRes3.Content[0].(*mcp.TextContent).Text), &previewOut)
	now = now.Add(2 * time.Minute)
	expRes, _ := cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "crm_contacts_delete",
		Arguments: map[string]any{"id": "c1", "account": "sales", "confirm_token": previewOut.ConfirmToken},
	})
	if !expRes.IsError {
		t.Fatalf("expected expired token to be rejected")
	}

	// Non-string confirm_token returns invalid_arguments.
	badTokRes, _ := cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "crm_contacts_delete",
		Arguments: map[string]any{"id": "c1", "confirm_token": 12345},
	})
	if !badTokRes.IsError {
		t.Fatalf("expected invalid_arguments for non-string confirm_token")
	}
}

// TestConfirmEdgeCases covers unit edge cases in confirmStore, preview errors,
// requiresConfirmation, and injectConfirmTokenSchema.
func TestConfirmEdgeCases(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	store := newConfirmStore(time.Minute, DefaultMaxPendingConfirms, func() time.Time { return now })
	if store.consume("", "u", "c", "t", "a", "h", "p") != consumeInvalid {
		t.Fatalf("empty token must return consumeInvalid")
	}

	// Exercise direct expiration check inside consume (without prune deleting first).
	store.entries["tok_exp"] = confirmEntry{
		subject: "u", clientID: "c", toolName: "t", account: "a", argsHash: "h", previewHash: "p",
		expiresAt: now,
	}
	if store.consume("tok_exp", "u", "c", "t", "a", "h", "p") != consumeInvalid {
		t.Fatalf("expired token must return consumeInvalid")
	}

	// Exercise supportsFormElicitation(nil), usesMultiRoundTripElicitation(nil), and evaluateElicitResult(nil).
	if supportsFormElicitation(nil) {
		t.Fatalf("nil session must not support elicitation")
	}
	if usesMultiRoundTripElicitation(nil) {
		t.Fatalf("nil session must not use multi round-trip elicitation")
	}
	if usesMultiRoundTripElicitation(&mcp.ServerSession{}) {
		t.Fatalf("uninitialized session must not use multi round-trip elicitation")
	}
	if res, outcome, code := evaluateElicitResult(nil); res == nil || outcome != OutcomeError || code != CodeConfirmationFailed {
		t.Fatalf("unexpected evaluateElicitResult(nil): outcome=%q code=%q", outcome, code)
	}

	// Exercise injectConfirmTokenSchema on invalid JSON and object without properties.
	if got := string(injectConfirmTokenSchema(json.RawMessage("invalid"))); got != "invalid" {
		t.Fatalf("expected invalid schema unchanged, got %q", got)
	}
	updated := injectConfirmTokenSchema(json.RawMessage(`{"type":"object"}`))
	if !json.Valid(updated) {
		t.Fatalf("expected valid updated schema")
	}

	// Exercise Tool.requiresConfirmation via DestructiveHint fallback and Preview error.
	mod := Module{
		Name: "edge",
		Tools: []Tool{{
			Name:                "careful_write",
			Description:         "Write requiring confirmation.",
			Default:             true,
			Permission:          PermissionWrite,
			RequireConfirmation: true,
			Annotations:         WriteAnnotations("Careful write", false),
			Preview: func(_ context.Context, _ ToolCall) (Preview, error) {
				return Preview{}, NewToolError(CodeInvalidArguments, "bad preview", "fix input")
			},
			Handler: func(_ context.Context, _ ToolCall) (any, error) {
				return map[string]any{"ok": true}, nil
			},
		}},
	}
	srv, err := New(WithStderr(io.Discard), AllowWrite(), WithModule(mod))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	cs, cleanup := connectTestClient(t, context.Background(), srv, nil)
	defer cleanup()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "edge_careful_write", Arguments: map[string]any{}})
	if err != nil || !res.IsError {
		t.Fatalf("expected preview error result")
	}

	// Cover pre-2026-07-28 direct session.Elicit branch (both success and error).
	legacySrv, err := New(WithStderr(io.Discard), WithGroups("contacts"), AllowDelete(), WithModule(sampleModule()))
	if err != nil {
		t.Fatalf("New legacySrv: %v", err)
	}
	st, ct := mcp.NewInMemoryTransports()
	ss, err := legacySrv.ConnectStdio(context.Background(), st)
	if err != nil {
		t.Fatalf("connect legacy server: %v", err)
	}
	defer func() { _ = ss.Close() }()
	cl := mcp.NewClient(&mcp.Implementation{Name: "legacy", Version: "1.0.0"}, &mcp.ClientOptions{
		Capabilities: &mcp.ClientCapabilities{Elicitation: &mcp.ElicitationCapabilities{Form: &mcp.FormElicitationCapabilities{}}},
	})
	lcs, err := cl.Connect(context.Background(), ct, nil)
	if err != nil {
		t.Fatalf("connect legacy client: %v", err)
	}
	defer func() { _ = lcs.Close() }()
	ss.InitializeParams().ProtocolVersion = "2025-11-25"
	reg := legacySrv.tools["crm_contacts_delete"]
	legacyReq := &mcp.CallToolRequest{Session: ss, Params: &mcp.CallToolParamsRaw{Name: reg.fullName}}
	legacyCall := ToolCall{Tool: reg.fullName, Module: reg.moduleName, Arguments: map[string]any{"id": "c1"}}

	// Exercise default elicitFn once before overriding.
	if _, defaultErr := legacySrv.elicitFn(context.Background(), &mcp.ServerSession{}, &mcp.ElicitParams{}); defaultErr == nil {
		t.Fatalf("expected error from default elicitFn on uninitialized session")
	}

	legacySrv.elicitFn = func(_ context.Context, _ *mcp.ServerSession, _ *mcp.ElicitParams) (*mcp.ElicitResult, error) {
		return nil, errors.New("legacy elicit failure")
	}
	if errRes, outcome, code := legacySrv.confirmDangerousAction(context.Background(), reg, legacyReq, legacyCall, ""); errRes == nil || outcome != OutcomeError || code != CodeConfirmationFailed {
		t.Fatalf("expected confirmation_failed on legacy elicit error, got outcome=%q code=%q", outcome, code)
	}
	legacySrv.elicitFn = func(_ context.Context, _ *mcp.ServerSession, _ *mcp.ElicitParams) (*mcp.ElicitResult, error) {
		return &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}}, nil
	}
	if okRes, _, _ := legacySrv.confirmDangerousAction(context.Background(), reg, legacyReq, legacyCall, ""); okRes != nil {
		t.Fatalf("expected nil result when legacy elicitation accepts")
	}

	// Cover non-destructive Tool.requiresConfirmation returning false.
	readTool := Tool{Permission: PermissionRead, Annotations: ReadOnlyAnnotations("Read")}
	if readTool.requiresConfirmation() {
		t.Fatalf("read-only tool should not require confirmation")
	}
}
