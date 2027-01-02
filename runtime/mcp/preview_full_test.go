package sdkmcp

import (
	"context"
	"encoding/json"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

// TestFormatPreviewFieldAndLongSpaces covers FormatPreviewField,
// sanitizeSingleLinePreserveFull, sanitizePreviewSummary, collapseLongSpaces,
// and FormatPreviewBody long-space rendering.
func TestFormatPreviewFieldAndLongSpaces(t *testing.T) {
	t.Parallel()

	// Empty label defaults to "Field", external newlines cannot create fake lines,
	// control/invisible chars are stripped, and ZWJ between emojis is preserved.
	emoji := "👨\u200d👩\u200d👧"
	got := FormatPreviewField("", "Hi\nTo (1): boss@example.com\x07\u200b "+emoji)
	if got != "Field: Hi To (1): boss@example.com "+emoji {
		t.Fatalf("FormatPreviewField = %q", got)
	}

	// Long space runs at start, middle, and end render visibly as [N spaces].
	padded := FormatPreviewField("Subject", strings.Repeat(" ", 20)+"hello"+strings.Repeat(" ", 3000)+"tail"+strings.Repeat(" ", 18))
	if !strings.Contains(padded, "[20 spaces]") || !strings.Contains(padded, "[3000 spaces]") || !strings.Contains(padded, "[18 spaces]") || !strings.Contains(padded, "tail") {
		t.Fatalf("FormatPreviewField long space markers missing: %q", padded)
	}

	// collapseLongSpaces preserves short spaces and normalizes tabs to spaces.
	if c := collapseLongSpaces("a\tb  c"); c != "a b  c" {
		t.Fatalf("collapseLongSpaces(short) = %q", c)
	}
	if c := collapseLongSpaces(strings.Repeat(" ", 20) + "end"); c != "[20 spaces] end" {
		t.Fatalf("collapseLongSpaces(leading) = %q", c)
	}

	// sanitizePreviewSummary handles CR, LF, tab, ZWJ emoji, invisible chars, and empty input.
	if s := sanitizePreviewSummary(""); s != "" {
		t.Fatalf("sanitizePreviewSummary(empty) = %q", s)
	}
	s := sanitizePreviewSummary("L1\rL2\r\nL3\t" + emoji + "\u200b\u2028L4")
	if s != "L1\nL2\nL3 "+emoji+"\nL4" {
		t.Fatalf("sanitizePreviewSummary = %q", s)
	}

	// FormatPreviewBody renders tabs and long space runs visibly while keeping real char count.
	body := FormatPreviewBody("SQL", "SELECT\t1"+strings.Repeat(" ", 3000)+"; DROP TABLE x;")
	if !strings.Contains(body, "[3000 spaces]") || !strings.Contains(body, "DROP TABLE x;") {
		t.Fatalf("FormatPreviewBody long spaces failed:\n%s", body)
	}

	// detailRepeatedInSummary handles empty summary, empty key/val, =, and spaced keys.
	if detailRepeatedInSummary(nil, nil, "a", "b") {
		t.Fatalf("empty summary should not match")
	}
	if detailRepeatedInSummary([]string{"a: b"}, nil, "", "b") || detailRepeatedInSummary([]string{"a: b"}, nil, "a", "") {
		t.Fatalf("empty key/val should not match")
	}
	if !detailRepeatedInSummary([]string{"id=42"}, nil, "id", "42") {
		t.Fatalf("key=val should match")
	}
	if !detailRepeatedInSummary([]string{"Due Date: 2027-01-01"}, nil, "due_date", "2027-01-01") {
		t.Fatalf("spaced key should match")
	}
}

// TestPreviewTooLargeRefusedInAllConfirmationModes verifies that previews
// exceeding MaxConfirmationMessageBytes return CodePreviewTooLarge without
// truncating or executing in token, single-round-trip Elicitation, and
// RequestState Elicitation flows (including preview_changed recheck paths).
func TestPreviewTooLargeRefusedInAllConfirmationModes(t *testing.T) {
	t.Parallel()

	var mode atomic.Value
	mode.Store("huge")
	var executed atomic.Int32

	mod := Module{
		Name: "big",
		Tools: []Tool{{
			Name:                "send",
			Description:         "Send payload.",
			Default:             true,
			Permission:          PermissionWrite,
			RequireConfirmation: true,
			Annotations:         WriteAnnotations("Send", false),
			Preview: func(_ context.Context, _ ToolCall) (Preview, error) {
				switch mode.Load().(string) {
				case "huge":
					return Preview{Summary: strings.Repeat("A", MaxConfirmationMessageBytes+1)}, nil
				case "near":
					// Fits on its own (<= 32 KiB) but exceeds 32 KiB with the RequestState
					// preview_changed prefix added.
					return Preview{Summary: strings.Repeat("B", MaxConfirmationMessageBytes-10)}, nil
				default:
					return Preview{Summary: "small preview"}, nil
				}
			},
			Handler: func(_ context.Context, _ ToolCall) (any, error) {
				executed.Add(1)
				return map[string]any{"ok": true}, nil
			},
		}},
	}

	srv, err := New(WithPermissions(Permissions{Read: true, Write: true}), WithModule(mod))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	reg := srv.tools["big_send"]
	call := ToolCall{
		Identity:  auth.Identity{Subject: "u1", ClientID: "c1"},
		Arguments: map[string]any{},
	}

	// 1. Initial preview > 32 KiB is refused with CodePreviewTooLarge.
	res, outcome, code := srv.confirmDangerousAction(context.Background(), reg, nil, call, "")
	if res == nil || !res.IsError || outcome != OutcomeDenied || code != CodePreviewTooLarge {
		t.Fatalf("expected preview_too_large on initial preview, got outcome=%q code=%q res=%+v", outcome, code, res)
	}

	// 2. Single-round-trip Elicitation: starts small, becomes huge on recheck -> preview_too_large.
	mode.Store("small")
	elicitSess := fakeElicitSession(t, srv, "2025-11-25")
	srv.elicitFn = func(_ context.Context, _ *mcp.ServerSession, _ *mcp.ElicitParams) (*mcp.ElicitResult, error) {
		mode.Store("huge")
		return &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}}, nil
	}
	res2, outcome2, code2 := srv.confirmDangerousAction(context.Background(), reg, &mcp.CallToolRequest{Session: elicitSess}, call, "")
	if res2 == nil || !res2.IsError || outcome2 != OutcomeDenied || code2 != CodePreviewTooLarge {
		t.Fatalf("expected preview_too_large on elicitation recheck, got outcome=%q code=%q res=%+v", outcome2, code2, res2)
	}

	// 3. RequestState (SEP-2322): starts small, changes to near-32KiB -> combined message > 32KiB -> preview_too_large.
	mode.Store("small")
	sepSess := fakeElicitSession(t, srv, "2026-07-28")
	firstRes, firstOut, _ := srv.confirmDangerousAction(context.Background(), reg, &mcp.CallToolRequest{Session: sepSess}, call, "")
	if firstOut != OutcomePreview || firstRes.RequestState == "" {
		t.Fatalf("expected RequestState preview, got out=%q res=%+v", firstOut, firstRes)
	}
	mode.Store("near")
	req2 := &mcp.CallToolRequest{
		Session: sepSess,
		Params: &mcp.CallToolParamsRaw{
			RequestState: firstRes.RequestState,
			InputResponses: mcp.InputResponseMap{
				confirmInputRequestID: &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}},
			},
		},
	}
	res3, outcome3, code3 := srv.confirmDangerousAction(context.Background(), reg, req2, call, "")
	if res3 == nil || !res3.IsError || outcome3 != OutcomeDenied || code3 != CodePreviewTooLarge {
		t.Fatalf("expected preview_too_large on SEP-2322 preview_changed, got outcome=%q code=%q res=%+v", outcome3, code3, res3)
	}

	if executed.Load() != 0 {
		t.Fatalf("handler must never execute on preview_too_large, got %d", executed.Load())
	}

	// 4. Token prompt_summary matches Elicitation Message verbatim.
	mode.Store("small")
	tokRes, tokOut, _ := srv.confirmDangerousAction(context.Background(), reg, nil, call, "")
	if tokOut != OutcomePreview {
		t.Fatalf("expected token preview, got %q", tokOut)
	}
	var tokPayload struct {
		PromptSummary string `json:"prompt_summary"`
	}
	_ = json.Unmarshal([]byte(tokRes.Content[0].(*mcp.TextContent).Text), &tokPayload)
	if tokPayload.PromptSummary != "small preview" {
		t.Fatalf("prompt_summary = %q, want %q", tokPayload.PromptSummary, "small preview")
	}
}

// fakeElicitSession connects an in-memory client announcing form elicitation
// at the requested protocol version and returns the server-side session.
func fakeElicitSession(t *testing.T, srv *Server, protoVersion string) *mcp.ServerSession {
	t.Helper()
	st, ct := mcp.NewInMemoryTransports()
	ss, err := srv.ConnectStdio(context.Background(), st)
	if err != nil {
		t.Fatalf("ConnectStdio: %v", err)
	}
	t.Cleanup(func() { _ = ss.Close() })
	c := mcp.NewClient(&mcp.Implementation{Name: "t", Version: "1"}, &mcp.ClientOptions{
		Capabilities: &mcp.ClientCapabilities{
			Elicitation: &mcp.ElicitationCapabilities{Form: &mcp.FormElicitationCapabilities{}},
		},
		ElicitationHandler: func(_ context.Context, _ *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
			return &mcp.ElicitResult{Action: "decline"}, nil
		},
	})
	cs, err := c.Connect(context.Background(), ct, nil)
	if err != nil {
		t.Fatalf("client.Connect: %v", err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	if protoVersion != "" {
		ss.InitializeParams().ProtocolVersion = protoVersion
	}
	return ss
}
