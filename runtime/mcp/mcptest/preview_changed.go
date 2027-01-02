package mcptest

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// ChangedPreviewConfig configures AssertRejectsChangedPreview.
type ChangedPreviewConfig struct {
	// Tool is the full exposed MCP tool name (for example, "hubspot_update_record").
	Tool string
	// Arguments holds the tool input arguments without confirm_token.
	Arguments map[string]any
	// Mutate changes upstream state between the initial preview and the
	// confirmation call so the recomputed preview differs.
	Mutate func()
	// VerifyNotExecuted optionally asserts that the write handler did not
	// execute after preview_changed was returned.
	VerifyNotExecuted func()
}

// validateChangedPreviewResults checks that res2 returned preview_changed with
// a distinct fresh confirm_token and refreshed preview, and that resReplay
// rejected the spent token with invalid_confirm_token.
func validateChangedPreviewResults(tool, oldToken string, res2, resReplay *mcp.CallToolResult) error {
	var changed struct {
		Code         string         `json:"code"`
		ConfirmToken string         `json:"confirm_token"`
		Preview      sdkmcp.Preview `json:"preview"`
	}
	if err := DecodeJSONResult(res2, &changed); err != nil || changed.Code != sdkmcp.CodePreviewChanged {
		return fmt.Errorf("mcptest: %q returned code=%q, want %q (err=%w)", tool, changed.Code, sdkmcp.CodePreviewChanged, err)
	}
	if changed.ConfirmToken == "" || changed.ConfirmToken == oldToken || changed.Preview.Summary == "" {
		return fmt.Errorf("mcptest: %q preview_changed must return a fresh distinct confirm_token and refreshed preview", tool)
	}
	if resReplay == nil || !resReplay.IsError {
		return fmt.Errorf("mcptest: replaying spent token on %q must fail", tool)
	}
	var replayErr struct {
		Code string `json:"code"`
	}
	if err := DecodeJSONResult(resReplay, &replayErr); err != nil || replayErr.Code != sdkmcp.CodeInvalidConfirmToken {
		return fmt.Errorf("mcptest: replaying spent token on %q returned code=%q, want %q", tool, replayErr.Code, sdkmcp.CodeInvalidConfirmToken)
	}
	return nil
}

// checkRejectsChangedPreview runs the preview -> mutate -> confirm -> replay
// contract against srv and returns a descriptive error on any violation.
func checkRejectsChangedPreview(ctx context.Context, srv *sdkmcp.Server, cfg ChangedPreviewConfig) error {
	if cfg.Tool == "" {
		return errors.New("mcptest: ChangedPreviewConfig.Tool is required")
	}
	if cfg.Mutate == nil {
		return errors.New("mcptest: ChangedPreviewConfig.Mutate is required")
	}

	h, err := NewHarness(ctx, srv)
	if err != nil {
		return fmt.Errorf("mcptest: NewHarness: %w", err)
	}
	defer func() { _ = h.Close() }()

	baseArgs := make(map[string]any, len(cfg.Arguments)+1)
	maps.Copy(baseArgs, cfg.Arguments)

	res1, err := h.CallTool(ctx, cfg.Tool, baseArgs)
	if err != nil || res1.IsError {
		return fmt.Errorf("mcptest: initial preview call %q failed: res=%+v err=%w", cfg.Tool, res1, err)
	}
	var prev1 struct {
		ConfirmToken string `json:"confirm_token"`
	}
	if err = DecodeJSONResult(res1, &prev1); err != nil || prev1.ConfirmToken == "" {
		return fmt.Errorf("mcptest: initial preview call %q did not return confirm_token (err=%w)", cfg.Tool, err)
	}

	cfg.Mutate()

	confirmArgs := make(map[string]any, len(baseArgs)+1)
	maps.Copy(confirmArgs, baseArgs)
	confirmArgs["confirm_token"] = prev1.ConfirmToken

	res2, err := h.CallTool(ctx, cfg.Tool, confirmArgs)
	if err != nil || !res2.IsError {
		return fmt.Errorf("mcptest: %q did not reject changed preview (res=%+v err=%w)", cfg.Tool, res2, err)
	}
	resReplay, _ := h.CallTool(ctx, cfg.Tool, confirmArgs)
	if err := validateChangedPreviewResults(cfg.Tool, prev1.ConfirmToken, res2, resReplay); err != nil {
		return err
	}

	if cfg.VerifyNotExecuted != nil {
		cfg.VerifyNotExecuted()
	}
	return nil
}

// AssertRejectsChangedPreview drives srv through a real preview -> mutate ->
// confirm cycle and verifies that:
//  1. The initial call returns a non-empty confirm_token.
//  2. After cfg.Mutate() changes upstream state, confirming with the old token
//     is rejected with IsError=true, code=sdkmcp.CodePreviewChanged, a refreshed
//     preview, and a distinct new confirm_token.
//  3. Replaying the spent first confirm_token fails with
//     sdkmcp.CodeInvalidConfirmToken.
//  4. cfg.VerifyNotExecuted (when set) confirms no write was executed.
func AssertRejectsChangedPreview(ctx context.Context, t testing.TB, srv *sdkmcp.Server, cfg ChangedPreviewConfig) {
	t.Helper()
	if err := checkRejectsChangedPreview(ctx, srv, cfg); err != nil {
		t.Fatal(err)
	}
}
