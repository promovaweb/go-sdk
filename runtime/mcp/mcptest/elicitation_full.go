package mcptest

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// FullElicitationConfig configures AssertElicitationShowsFullPreview.
type FullElicitationConfig struct {
	// Tool is the full exposed MCP tool name (for example, "gmail_send_email").
	Tool string
	// Arguments holds the tool input arguments.
	Arguments map[string]any
	// ExpectedSubstrings lists sensitive values (such as a full SQL statement,
	// email body tail, recipient address, or monetary amount) that must appear
	// verbatim in the Elicitation Message shown to the human.
	ExpectedSubstrings []string
	// VerifyNotExecuted optionally asserts that the write handler did not
	// execute when the test harness declined the Elicitation prompt.
	VerifyNotExecuted func()
}

// checkElicitationShowsFullPreview runs a real Elicitation call that declines
// the action and checks that every expected substring appears in the prompt
// message shown to the human.
func checkElicitationShowsFullPreview(ctx context.Context, srv *sdkmcp.Server, cfg FullElicitationConfig) error {
	if cfg.Tool == "" {
		return errors.New("mcptest: FullElicitationConfig.Tool is required")
	}
	if len(cfg.ExpectedSubstrings) == 0 {
		return errors.New("mcptest: FullElicitationConfig.ExpectedSubstrings must not be empty")
	}

	var elicited bool
	var capturedMessage string
	h, err := NewHarness(ctx, srv, WithElicitation(func(_ context.Context, req *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
		elicited = true
		if req != nil && req.Params != nil {
			capturedMessage = req.Params.Message
		}
		return &mcp.ElicitResult{Action: "decline"}, nil
	}))
	if err != nil {
		return fmt.Errorf("mcptest: NewHarness: %w", err)
	}
	defer func() { _ = h.Close() }()

	res, err := h.CallTool(ctx, cfg.Tool, cfg.Arguments)
	if err != nil {
		return fmt.Errorf("mcptest: CallTool(%q): %w", cfg.Tool, err)
	}
	if err := validateElicitationOutcome(cfg.Tool, elicited, capturedMessage, res, cfg.ExpectedSubstrings); err != nil {
		return err
	}
	if cfg.VerifyNotExecuted != nil {
		cfg.VerifyNotExecuted()
	}
	return nil
}

// validateElicitationOutcome verifies that Elicitation was triggered, declining
// returned confirmation_declined, and every expected substring appeared in full.
func validateElicitationOutcome(tool string, elicited bool, capturedMessage string, res *mcp.CallToolResult, expectedSubstrings []string) error {
	if !elicited {
		return fmt.Errorf("mcptest: %q did not trigger an Elicitation prompt (res=%+v)", tool, res)
	}
	if res == nil || !res.IsError {
		return fmt.Errorf("mcptest: declined Elicitation on %q must return IsError=true", tool)
	}
	var declined struct {
		Code string `json:"code"`
	}
	if err := DecodeJSONResult(res, &declined); err != nil || declined.Code != sdkmcp.CodeConfirmationDeclined {
		return fmt.Errorf("mcptest: declined Elicitation on %q returned code=%q, want %q", tool, declined.Code, sdkmcp.CodeConfirmationDeclined)
	}
	for _, want := range expectedSubstrings {
		if !strings.Contains(capturedMessage, want) {
			return fmt.Errorf("mcptest: Elicitation message for %q missing expected substring %q\nfull message:\n%s", tool, want, capturedMessage)
		}
	}
	return nil
}

// AssertElicitationShowsFullPreview drives srv through a real MCP Elicitation
// prompt (declining execution so no write runs) and verifies that every value
// in cfg.ExpectedSubstrings appears in full inside the Elicitation Message.
func AssertElicitationShowsFullPreview(ctx context.Context, t testing.TB, srv *sdkmcp.Server, cfg FullElicitationConfig) {
	t.Helper()
	if err := checkElicitationShowsFullPreview(ctx, srv, cfg); err != nil {
		t.Fatal(err)
	}
}
