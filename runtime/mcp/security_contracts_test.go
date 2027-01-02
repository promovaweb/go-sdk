package sdkmcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

// TestLongNumbersPreserveDigits verifies that 64-bit integers like
// 17841400000000123 never lose precision in arguments, confirmation hashes,
// StructuredContent, or response truncation.
func TestLongNumbersPreserveDigits(t *testing.T) {
	t.Parallel()

	const bigID int64 = 17841400000000123
	const bigIDStr = "17841400000000123"

	var receivedID int64
	mod := Module{
		Name: "ids",
		Tools: []Tool{
			{
				Name:        "echo",
				Description: "Echo a 64-bit integer ID.",
				Group:       "ids",
				Default:     true,
				Permission:  PermissionRead,
				InputSchema: json.RawMessage(`{"type":"object","properties":{"id":{"type":"integer"}},"required":["id"]}`),
				Annotations: ReadOnlyAnnotations("Echo ID"),
				Handler: func(_ context.Context, call ToolCall) (any, error) {
					var in struct {
						ID int64 `json:"id"`
					}
					if err := call.Decode(&in); err != nil {
						return nil, err
					}
					receivedID = in.ID
					return map[string]any{"id": in.ID}, nil
				},
			},
			{
				Name:        "remove",
				Description: "Remove by 64-bit integer ID.",
				Group:       "ids",
				Default:     false,
				Permission:  PermissionDelete,
				InputSchema: json.RawMessage(`{"type":"object","properties":{"id":{"type":"integer"}},"required":["id"]}`),
				Annotations: DestructiveAnnotations("Remove ID", true),
				Handler: func(_ context.Context, call ToolCall) (any, error) {
					var in struct {
						ID int64 `json:"id"`
					}
					_ = call.Decode(&in)
					return map[string]any{"removed": in.ID}, nil
				},
			},
		},
	}

	srv, err := New(WithStderr(io.Discard), WithGroups("ids"), AllowDelete(), WithModule(mod))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	// Send raw JSON with exact 64-bit integer.
	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	ss, err := srv.ConnectStdio(ctx, st)
	if err != nil {
		t.Fatalf("ConnectStdio: %v", err)
	}
	defer func() { _ = ss.Close() }()
	client := mcp.NewClient(&mcp.Implementation{Name: "num-client", Version: "0.1.0"}, nil)
	cs, err := client.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatalf("client.Connect: %v", err)
	}
	defer func() { _ = cs.Close() }()

	res, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "ids_echo",
		Arguments: json.RawMessage(`{"id":17841400000000123}`),
	})
	if err != nil || res.IsError {
		t.Fatalf("ids_echo failed: err=%v res=%+v", err, res)
	}
	if receivedID != bigID {
		t.Fatalf("handler received %d, want %d", receivedID, bigID)
	}
	scJSON, _ := json.Marshal(res.StructuredContent)
	if !strings.Contains(string(scJSON), bigIDStr) {
		t.Fatalf("StructuredContent lost digits: %s", string(scJSON))
	}

	// Confirm that 17841400000000123 and 17841400000000124 produce different confirm hashes.
	prevRes, _ := cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "ids_remove",
		Arguments: json.RawMessage(`{"id":17841400000000123}`),
	})
	var prev struct {
		ConfirmToken string `json:"confirm_token"`
	}
	_ = json.Unmarshal([]byte(prevRes.Content[0].(*mcp.TextContent).Text), &prev)

	wrongIDRes, _ := cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "ids_remove",
		Arguments: json.RawMessage(`{"id":17841400000000124,"confirm_token":"` + prev.ConfirmToken + `"}`),
	})
	if !wrongIDRes.IsError {
		t.Fatalf("expected confirm_token to reject 17841400000000124 when issued for 17841400000000123")
	}
}

// TestInputSchemaValidationBeforeConfirmAndHandler verifies that
// missing required fields, wrong types, unknown fields, non-string account,
// and invalid schemas in New are rejected without echoing received values.
func TestInputSchemaValidationBeforeConfirmAndHandler(t *testing.T) {
	t.Parallel()

	// Invalid JSON Schema (non-object type or broken $ref) fails in New.
	badSchemaMod := Module{
		Name: "bad",
		Tools: []Tool{{
			Name:        "t",
			Description: "Bad schema.",
			Default:     true,
			Permission:  PermissionRead,
			InputSchema: json.RawMessage(`{"type":"string"}`),
			Annotations: ReadOnlyAnnotations("Bad"),
			Handler:     func(_ context.Context, _ ToolCall) (any, error) { return nil, nil },
		}},
	}
	if _, err := New(WithStderr(io.Discard), WithModule(badSchemaMod)); err == nil {
		t.Fatalf("expected New to reject non-object InputSchema")
	}

	handlerCalled := false
	previewCalled := false
	mod := Module{
		Name: "strict",
		Tools: []Tool{{
			Name:        "remove",
			Description: "Strict delete.",
			Group:       "strict",
			Default:     true,
			Permission:  PermissionDelete,
			InputSchema: json.RawMessage(`{"type":"object","properties":{"id":{"type":"integer"},"account":{"type":"string"}},"required":["id"]}`),
			Annotations: DestructiveAnnotations("Strict delete", true),
			Preview: func(_ context.Context, _ ToolCall) (Preview, error) {
				previewCalled = true
				return Preview{Summary: "delete"}, nil
			},
			Handler: func(_ context.Context, _ ToolCall) (any, error) {
				handlerCalled = true
				return map[string]any{"ok": true}, nil
			},
		}},
	}

	srv, err := New(WithStderr(io.Discard), AllowDelete(), WithModule(mod))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	ss, _ := srv.ConnectStdio(ctx, st)
	defer func() { _ = ss.Close() }()
	cs, _ := mcp.NewClient(&mcp.Implementation{Name: "c", Version: "0.1.0"}, nil).Connect(ctx, ct, nil)
	defer func() { _ = cs.Close() }()

	cases := []struct {
		name      string
		args      map[string]any
		wantField string
		secretVal string
	}{
		{name: "missing required", args: map[string]any{}, wantField: "id"},
		{name: "wrong type", args: map[string]any{"id": "secret-val-999"}, wantField: "id", secretVal: "secret-val-999"},
		{name: "unknown field", args: map[string]any{"id": 1, "extra_field": "secret-extra-888"}, wantField: "extra_field", secretVal: "secret-extra-888"},
		{name: "non-string account", args: map[string]any{"id": 1, "account": 12345}, wantField: "account", secretVal: "12345"},
	}

	for _, tc := range cases {
		res, callErr := cs.CallTool(ctx, &mcp.CallToolParams{Name: "strict_remove", Arguments: tc.args})
		if callErr != nil || !res.IsError {
			t.Fatalf("%s: expected error result, got err=%v res=%+v", tc.name, callErr, res)
		}
		body := res.Content[0].(*mcp.TextContent).Text
		if !strings.Contains(body, tc.wantField) {
			t.Fatalf("%s: error %q did not cite field %q", tc.name, body, tc.wantField)
		}
		if tc.secretVal != "" && strings.Contains(body, tc.secretVal) {
			t.Fatalf("%s: error leaked received value %q in %q", tc.name, tc.secretVal, body)
		}
	}
	if handlerCalled || previewCalled {
		t.Fatalf("invalid arguments must never reach preview (%v) or handler (%v)", previewCalled, handlerCalled)
	}
}

// TestUnknownGroupsAndToolsFailInNew verifies that unknown group or tool
// names in WithGroups, WithTools, Module.Groups, and Module.EnabledTools fail
// in New and list the valid names.
func TestUnknownGroupsAndToolsFailInNew(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		opts []Option
		want string
	}{
		{name: "server unknown group", opts: []Option{WithStderr(io.Discard), WithGroups("nope"), WithModule(sampleModule())}, want: "contacts"},
		{name: "server unknown tool", opts: []Option{WithStderr(io.Discard), WithTools("nope"), WithModule(sampleModule())}, want: "contacts_list"},
		{name: "module unknown group", opts: []Option{WithStderr(io.Discard), WithModule(func() Module { m := sampleModule(); m.Groups = []string{"badgrp"}; return m }())}, want: "contacts"},
		{name: "module unknown tool", opts: []Option{WithStderr(io.Discard), WithModule(func() Module { m := sampleModule(); m.EnabledTools = []string{"badtool"}; return m }())}, want: "contacts_list"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := New(tc.opts...)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got err=%v, want error citing valid option %q", err, tc.want)
			}
		})
	}
}

// TestTruncationClearsNextCursorAndPreservesNumbers verifies truncation clears
// next_cursor and preserves numeric precision.
func TestTruncationClearsNextCursorAndPreservesNumbers(t *testing.T) {
	t.Parallel()

	type row struct {
		ID   int64  `json:"id"`
		Body string `json:"body"`
	}
	items := make([]row, 10)
	for i := range items {
		items[i] = row{ID: 17841400000000120 + int64(i), Body: strings.Repeat("a", 40)}
	}
	res, err := buildSuccessResult(ListResult[row]{
		Items:      items,
		HasMore:    true,
		NextCursor: "cursor_page_2",
	}, 420)
	if err != nil {
		t.Fatalf("buildSuccessResult: %v", err)
	}
	text := res.Content[0].(*mcp.TextContent).Text
	if strings.Contains(text, "cursor_page_2") {
		t.Fatalf("truncated list must clear next_cursor, got: %s", text)
	}
	if !strings.Contains(text, "17841400000000120") {
		t.Fatalf("truncated list lost 64-bit integer precision or order: %s", text)
	}
	if !strings.Contains(text, "smaller limit") {
		t.Fatalf("truncation notice must advise retrying with a smaller limit: %s", text)
	}
}

// TestNonStdioWithoutOrExpiredIdentityBlocked verifies that
// raw MCPServer().Connect without Identity neither lists nor executes tools,
// and an expired Identity is also rejected.
func TestNonStdioWithoutOrExpiredIdentityBlocked(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	srv, err := New(WithStderr(io.Discard), WithClock(func() time.Time { return now }), WithModule(sampleModule()))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	ss, err := srv.MCPServer().Connect(ctx, st, nil)
	if err != nil {
		t.Fatalf("raw Connect: %v", err)
	}
	defer func() { _ = ss.Close() }()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "http-sim", Version: "0.1.0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatalf("client Connect: %v", err)
	}
	defer func() { _ = cs.Close() }()

	// Without local STDIO and without auth.Identity, tools/list must be empty.
	listRes, err := cs.ListTools(ctx, &mcp.ListToolsParams{})
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	if len(listRes.Tools) != 0 {
		t.Fatalf("expected 0 tools without identity on non-STDIO connection, got %d", len(listRes.Tools))
	}

	// Direct call without identity must be rejected.
	callRes, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "crm_contacts_list", Arguments: map[string]any{}})
	if err != nil || !callRes.IsError {
		t.Fatalf("expected error calling tool without identity on non-STDIO connection")
	}

	// Expired identity must also be rejected in handleToolCall and effectivePermissions.
	expiredCtx := auth.ContextWithIdentity(ctx, auth.Identity{
		Subject:   "usr_exp",
		ClientID:  "cli",
		Method:    auth.MethodOAuth,
		Scopes:    []string{auth.ScopeRead},
		ExpiresAt: now.Add(-time.Second),
	})
	expRes := srv.handleToolCall(expiredCtx, srv.tools["crm_contacts_list"], &mcp.CallToolRequest{
		Params: &mcp.CallToolParamsRaw{Name: "crm_contacts_list", Arguments: json.RawMessage(`{}`)},
	})
	if !expRes.IsError {
		t.Fatalf("expected expired identity to be rejected")
	}
}

// TestInputResponsesBoundToRequestState verifies that unsolicited
// InputResponses or changed arguments between question and answer are rejected.
func TestInputResponsesBoundToRequestState(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	srv, err := New(WithStderr(io.Discard), WithGroups("contacts"), AllowDelete(), WithModule(sampleModule()))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	st, ct := mcp.NewInMemoryTransports()
	ss, err := srv.ConnectStdio(ctx, st)
	if err != nil {
		t.Fatalf("ConnectStdio: %v", err)
	}
	defer func() { _ = ss.Close() }()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "mrr-test", Version: "0.1.0"}, &mcp.ClientOptions{
		Capabilities: &mcp.ClientCapabilities{
			Elicitation: &mcp.ElicitationCapabilities{Form: &mcp.FormElicitationCapabilities{}},
		},
	}).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatalf("client Connect: %v", err)
	}
	defer func() { _ = cs.Close() }()

	reg := srv.tools["crm_contacts_delete"]
	// Unsolicited InputResponses without RequestState must be rejected.
	forgedReq := &mcp.CallToolRequest{
		Session: ss,
		Params: &mcp.CallToolParamsRaw{
			Name:      reg.fullName,
			Arguments: json.RawMessage(`{"id":"c1"}`),
			InputResponses: mcp.InputResponseMap{
				confirmInputRequestID: &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}},
			},
		},
	}
	forgedRes := srv.handleToolCall(ctx, reg, forgedReq)
	if !forgedRes.IsError {
		t.Fatalf("expected unsolicited InputResponses without RequestState to be rejected")
	}

	// Ask first -> get RequestState -> tamper arguments on retry -> must be rejected.
	askReq := &mcp.CallToolRequest{
		Session: ss,
		Params:  &mcp.CallToolParamsRaw{Name: reg.fullName, Arguments: json.RawMessage(`{"id":"c1"}`)},
	}
	askRes := srv.handleToolCall(ctx, reg, askReq)
	if askRes.RequestState == "" {
		t.Fatalf("expected non-empty RequestState on InputRequests response")
	}
	tamperedRetry := &mcp.CallToolRequest{
		Session: ss,
		Params: &mcp.CallToolParamsRaw{
			Name:         reg.fullName,
			Arguments:    json.RawMessage(`{"id":"c2"}`),
			RequestState: askRes.RequestState,
			InputResponses: mcp.InputResponseMap{
				confirmInputRequestID: &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}},
			},
		},
	}
	tamperedRes := srv.handleToolCall(ctx, reg, tamperedRetry)
	if !tamperedRes.IsError {
		t.Fatalf("expected changed arguments with valid RequestState to be rejected")
	}
}

// TestConfirmationPromptIncludesSanitizedDetails verifies confirmation prompts
// preserve intentional summary line breaks, include all non-duplicated details
// one per line without truncation, sanitize control characters and newlines in
// detail values, and visibly collapse long runs of spaces.
func TestConfirmationPromptIncludesSanitizedDetails(t *testing.T) {
	t.Parallel()

	longVal := strings.Repeat("x", 600) + "-END-MARKER"
	msg, err := formatConfirmationMessage(Preview{
		Summary: "Delete webhook\nAccount: sales\r\nPadding: start" + strings.Repeat(" ", 3000) + "tail\x07",
		Details: map[string]any{
			"id":            "wh_123",
			"account":       "sales",
			"note":          "line1\nTo (1): boss@example.com",
			"long":          longVal,
			"empty_val":     nil,
			"item_count":    42,
			"already_equal": "yes",
		},
	})
	if err != nil {
		t.Fatalf("formatConfirmationMessage unexpected error: %v", err)
	}
	if strings.ContainsAny(msg, "\r\x07") {
		t.Fatalf("confirmation message must strip CR and control chars: %q", msg)
	}
	if strings.Contains(msg, "\nTo (1): boss@example.com") {
		t.Fatalf("newline inside detail value must not forge a new line: %q", msg)
	}
	if !strings.Contains(msg, "[3000 spaces]") || !strings.Contains(msg, "tail") {
		t.Fatalf("long run of spaces must be rendered visibly with tail intact: %q", msg)
	}
	if !strings.Contains(msg, "id: wh_123") || !strings.Contains(msg, "long: "+longVal) || !strings.Contains(msg, "item_count: 42") {
		t.Fatalf("confirmation message must include full non-duplicated details: %q", msg)
	}
	if strings.Contains(msg, "\naccount: sales") {
		t.Fatalf("detail already repeated in summary should not be duplicated: %q", msg)
	}
	if strings.Contains(msg, "...") || strings.Contains(msg, "more") {
		t.Fatalf("confirmation message must never truncate: %q", msg)
	}
}

// TestInternalErrorCorrelationAndPanicRecovery verifies correlation ID logging
// to stderr and panic recovery in tool handlers and previews.
func TestInternalErrorCorrelationAndPanicRecovery(t *testing.T) {
	t.Parallel()

	var stderr bytes.Buffer
	mod := Module{
		Name: "errtest",
		Tools: []Tool{
			{
				Name:        "fail",
				Description: "Return secret error.",
				Default:     true,
				Permission:  PermissionRead,
				Annotations: ReadOnlyAnnotations("Fail"),
				Handler: func(_ context.Context, _ ToolCall) (any, error) {
					return nil, errors.New("raw-secret-key-xyz")
				},
			},
			{
				Name:        "panic_handler",
				Description: "Panic in handler.",
				Default:     true,
				Permission:  PermissionRead,
				Annotations: ReadOnlyAnnotations("Panic handler"),
				Handler: func(_ context.Context, _ ToolCall) (any, error) {
					panic("panic-secret-token-abc")
				},
			},
			{
				Name:        "panic_preview",
				Description: "Panic in preview.",
				Default:     true,
				Permission:  PermissionDelete,
				Annotations: DestructiveAnnotations("Panic preview", true),
				Preview: func(_ context.Context, _ ToolCall) (Preview, error) {
					panic("preview-secret-def")
				},
				Handler: func(_ context.Context, _ ToolCall) (any, error) {
					return map[string]any{"ok": true}, nil
				},
			},
		},
	}

	srv, err := New(WithStderr(&stderr), AllowDelete(), WithModule(mod))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	ss, _ := srv.ConnectStdio(ctx, st)
	defer func() { _ = ss.Close() }()
	cs, _ := mcp.NewClient(&mcp.Implementation{Name: "c", Version: "0.1.0"}, nil).Connect(ctx, ct, nil)
	defer func() { _ = cs.Close() }()

	for _, toolName := range []string{"errtest_fail", "errtest_panic_handler", "errtest_panic_preview"} {
		res, callErr := cs.CallTool(ctx, &mcp.CallToolParams{Name: toolName, Arguments: map[string]any{}})
		if callErr != nil || !res.IsError {
			t.Fatalf("%s: expected ToolError, got err=%v res=%+v", toolName, callErr, res)
		}
		var te ToolError
		_ = json.Unmarshal([]byte(res.Content[0].(*mcp.TextContent).Text), &te)
		if te.Code != CodeInternalError || te.CorrelationID == "" {
			t.Fatalf("%s: expected internal_error with correlation_id, got %+v", toolName, te)
		}
		if !strings.Contains(stderr.String(), te.CorrelationID) {
			t.Fatalf("%s: stderr missing correlation ID %q:\n%s", toolName, te.CorrelationID, stderr.String())
		}
	}
	for _, secret := range []string{"raw-secret-key-xyz", "panic-secret-token-abc", "preview-secret-def"} {
		if strings.Contains(stderr.String(), secret) {
			t.Fatalf("stderr leaked raw error/panic message %q:\n%s", secret, stderr.String())
		}
	}
}

// TestConfirmStoreCapacityLimit verifies the in-memory pending confirmation cap.
func TestConfirmStoreCapacityLimit(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	store := newConfirmStore(time.Minute, 2, func() time.Time { return now })
	t1 := store.issue("u", "c", "tool", "a", "h1", "p1")
	now = now.Add(time.Second)
	t2 := store.issue("u", "c", "tool", "a", "h2", "p2")
	now = now.Add(time.Second)
	t3 := store.issue("u", "c", "tool", "a", "h3", "p3")

	if len(store.entries) != 2 {
		t.Fatalf("expected confirmStore capped at 2 entries, got %d", len(store.entries))
	}
	if store.consume(t1, "u", "c", "tool", "a", "h1", "p1") != consumeInvalid {
		t.Fatalf("oldest token t1 should have been evicted")
	}
	if store.consume(t2, "u", "c", "tool", "a", "h2", "p2") != consumeOK || store.consume(t3, "u", "c", "tool", "a", "h3", "p3") != consumeOK {
		t.Fatalf("newer tokens t2 and t3 should remain valid")
	}

	// Verify WithMaxPendingConfirms validation in New.
	if _, err := New(WithStderr(io.Discard), WithMaxPendingConfirms(0), WithModule(sampleModule())); err == nil {
		t.Fatalf("expected error for WithMaxPendingConfirms(0)")
	}
}

// TestSchemaAndConfirmationEdgeCases covers remaining branches in schema validation,
// confirmation formatting, preview internal errors, and cancelled transport errors.
func TestSchemaAndConfirmationEdgeCases(t *testing.T) {
	t.Parallel()

	// Trailing JSON data is rejected.
	if _, err := unmarshalObjectUseNumber([]byte(`{"a":1} {"b":2}`)); err == nil {
		t.Fatalf("expected error for trailing JSON data")
	}

	// Unresolvable InputSchema and OutputSchema fail in New.
	unresolvable := json.RawMessage(`{"type":"object","$ref":"#/$defs/missing"}`)
	if _, err := compileInputSchema("t", unresolvable); err == nil {
		t.Fatalf("expected compileInputSchema to fail on broken $ref")
	}
	if err := validateOutputSchema("t", unresolvable); err == nil {
		t.Fatalf("expected validateOutputSchema to fail on broken $ref")
	}

	// Object-level constraint failure (minProperties) returns generic schema error.
	cs, err := compileInputSchema("t", json.RawMessage(`{"type":"object","minProperties":1,"properties":{"a":{"type":"number"},"list":{"type":"array","items":{"type":"number"}}}}`))
	if err != nil {
		t.Fatalf("compileInputSchema: %v", err)
	}
	if te := cs.validate(map[string]any{}); te == nil || te.Code != CodeInvalidArguments {
		t.Fatalf("expected invalid_arguments for minProperties violation, got %+v", te)
	}
	if te := cs.validate(map[string]any{"a": json.Number("1.5"), "list": []any{json.Number("2.5")}}); te != nil {
		t.Fatalf("expected float and slice json.Number to validate, got %+v", te)
	}
	if got := normalizeNumbersForSchema(json.Number("not-a-number")); got != json.Number("not-a-number") {
		t.Fatalf("invalid json.Number should fall through unchanged")
	}

	// formatConfirmationMessage with >6 details shows ALL details (one per line)
	// with no "+N more" truncation, and refuses previews over MaxConfirmationMessageBytes
	// with CodePreviewTooLarge instead of truncating.
	many := map[string]any{
		"k1": "v1", "k2": "v2", "k3": "v3", "k4": "v4", "k5": "v5", "k6": "v6", "k7": "extra",
	}
	longMsg, longErr := formatConfirmationMessage(Preview{Summary: "Delete items", Details: many})
	if longErr != nil {
		t.Fatalf("unexpected error for 7 details: %v", longErr)
	}
	if strings.Contains(longMsg, "+1 more") || !strings.Contains(longMsg, "k7: extra") {
		t.Fatalf("expected all 7 details without +N more, got: %q", longMsg)
	}
	// Empty summary with details only.
	detailsOnly, dErr := formatConfirmationMessage(Preview{Details: map[string]any{"target_host": "api.example.com"}})
	if dErr != nil || detailsOnly != "target_host: api.example.com" {
		t.Fatalf("unexpected details-only message: %q err=%v", detailsOnly, dErr)
	}
	// Exceeding MaxConfirmationMessageBytes returns CodePreviewTooLarge.
	hugeSummary := strings.Repeat("x", MaxConfirmationMessageBytes+1)
	if _, tooLargeErr := formatConfirmationMessage(Preview{Summary: hugeSummary}); tooLargeErr == nil || tooLargeErr.Code != CodePreviewTooLarge {
		t.Fatalf("expected CodePreviewTooLarge, got %+v", tooLargeErr)
	}

	// sortedKeys on empty map (unknown group when module declares no groups).
	noGroupMod := Module{
		Name: "nogrp",
		Tools: []Tool{{
			Name: "ping", Description: "Ping.", Default: true, Permission: PermissionRead,
			Annotations: ReadOnlyAnnotations("Ping"),
			Handler:     func(_ context.Context, _ ToolCall) (any, error) { return nil, nil },
		}},
	}
	if _, newErr := New(WithStderr(io.Discard), WithGroups("missing"), WithModule(noGroupMod)); newErr == nil || !strings.Contains(newErr.Error(), "none") {
		t.Fatalf("expected unknown group error with 'none', got %v", newErr)
	}

	// Non-ToolError returned from Preview logs correlation ID and returns internal_error.
	var stderr bytes.Buffer
	prevErrMod := Module{
		Name: "pe",
		Tools: []Tool{{
			Name: "del", Description: "Del.", Default: true, Permission: PermissionDelete,
			Annotations: DestructiveAnnotations("Del", true),
			Preview: func(_ context.Context, _ ToolCall) (Preview, error) {
				return Preview{}, errors.New("preview-raw-secret")
			},
			Handler: func(_ context.Context, _ ToolCall) (any, error) { return nil, nil },
		}},
	}
	srv, err := New(WithStderr(&stderr), AllowDelete(), WithModule(prevErrMod))
	if err != nil {
		t.Fatalf("New prevErrMod: %v", err)
	}
	if _, authErr := srv.resolveCaller(context.Background(), nil); authErr == nil {
		t.Fatalf("expected resolveCaller(ctx, nil) without identity to fail")
	}
	cs2, cleanup := connectTestClient(t, context.Background(), srv, nil)
	defer cleanup()
	res, err := cs2.CallTool(context.Background(), &mcp.CallToolParams{Name: "pe_del", Arguments: map[string]any{}})
	if err != nil || !res.IsError || strings.Contains(stderr.String(), "preview-raw-secret") {
		t.Fatalf("expected sanitized internal_error from preview error")
	}

	// RunTransport with already-cancelled context and failing transport returns nil.
	cancelCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := srv.RunTransport(cancelCtx, failingTransport{}); err != nil {
		t.Fatalf("expected nil on cancelled RunTransport with failingTransport, got %v", err)
	}
}
