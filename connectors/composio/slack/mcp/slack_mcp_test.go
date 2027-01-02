package slackmcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	slackmcp "github.com/promovaweb/go-sdk/connectors/composio/slack/mcp"
)

// TestDefaultReadOnlyProfileAndIsolation verifies that only the 10 read-only
// tools are exposed by default and that secrets never leak.
func TestDefaultReadOnlyProfileAndIsolation(t *testing.T) {
	t.Parallel()

	fake := newFakeSlackServer()
	defer fake.Close()

	reg := slackmcp.NewAccountRegistry(slackmcp.WithCustomHosts())
	if err := reg.Register("local", slackmcp.Account{
		Alias:              "work",
		Label:              "Work Slack",
		APIKey:             composio.NewSecret("ak_local_test"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_slack",
		BaseURL:            fake.URL(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	srv, err := slackmcp.NewServer(reg, nil)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	ctx := context.Background()
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	tools, err := h.ListTools(ctx)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	if len(tools) != 10 {
		t.Fatalf("expected 10 default read-only tools, got %d", len(tools))
	}
	for _, tool := range tools {
		if tool.Name == "slack_send_message" || tool.Name == "slack_delete_message" || tool.Name == "slack_invite_users" || tool.Name == "slack_update_message" {
			t.Fatalf("write/isolated tool %q must not be enabled by default", tool.Name)
		}
	}

	// Verify list_accounts does not leak API key or user/connected IDs.
	res, err := h.CallTool(ctx, "slack_list_accounts", map[string]any{})
	if err != nil {
		t.Fatalf("slack_list_accounts: %v", err)
	}
	txt := textOutput(res)
	if strings.Contains(txt, "ak_local_test") || strings.Contains(txt, "ca_alice_slack") {
		t.Fatalf("list_accounts leaked secret/internal ID: %s", txt)
	}

	// Verify read tools work and wrap untrusted text.
	readCalls := []struct {
		name string
		args map[string]any
		want string
	}{
		{"slack_get_workspace_user", map[string]any{}, "Equipe Acme"},
		{"slack_list_channels", map[string]any{"types": "public_channel,private_channel", "exclude_archived": true, "limit": 10}, "C01GENERAL"},
		{"slack_get_channel_info", map[string]any{"channel": "C01GENERAL"}, "num_members"},
		{"slack_get_unread_messages", map[string]any{"channel": "C01GENERAL", "limit": 5}, "Deploy da versao"},
		{"slack_get_unread_from_user", map[string]any{"user_id": "U01ALICE", "limit": 5}, "Pode revisar o PR"},
		{"slack_search_messages", map[string]any{"query": "deploy", "sort": "timestamp", "sort_dir": "desc", "page": 1, "limit": 5}, "Deploy da versao"},
		{"slack_get_conversation_history", map[string]any{"channel": "C01GENERAL", "oldest": "1700000000.000000", "latest": "1700000000.999999", "limit": 5}, "Deploy da versao"},
		{"slack_get_thread_replies", map[string]any{"channel": "C01GENERAL", "ts": "1700000000.000100", "limit": 5}, "Confirmado"},
		{"slack_list_users", map[string]any{"limit": 10}, "Alice Silva"},
	}
	for _, tc := range readCalls {
		r, callErr := h.CallTool(ctx, tc.name, tc.args)
		if callErr != nil {
			t.Fatalf("%s transport error: %v", tc.name, callErr)
		}
		if r.IsError {
			t.Fatalf("%s returned error: %s", tc.name, textOutput(r))
		}
		out := textOutput(r)
		if !strings.Contains(out, tc.want) {
			t.Fatalf("%s output missing %q: %s", tc.name, tc.want, out)
		}
	}
}

// TestOwnershipAndIDMismatchRejections verifies server-side ownership checks,
// toolkit slug enforcement, and strict channel ID verification.
func TestOwnershipAndIDMismatchRejections(t *testing.T) {
	t.Parallel()

	fake := newFakeSlackServer()
	defer fake.Close()

	reg := slackmcp.NewAccountRegistry(slackmcp.WithCustomHosts())
	if err := reg.Register("local", slackmcp.Account{
		Alias:              "work",
		APIKey:             composio.NewSecret("ak_local_test"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_slack",
		BaseURL:            fake.URL(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	srv, err := slackmcp.NewServer(reg, nil)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	ctx := context.Background()
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	// Channel ID mismatch in get_channel_info must be rejected as not_found.
	fake.mu.Lock()
	fake.overrideChannel["C01GENERAL"] = map[string]any{"id": "C99WRONG", "name": "wrong"}
	fake.mu.Unlock()

	res, err := h.CallTool(ctx, "slack_get_channel_info", map[string]any{"channel": "C01GENERAL"})
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	if !res.IsError || !strings.Contains(textOutput(res), "C99WRONG") {
		t.Fatalf("expected channel ID mismatch rejection, got isError=%v out=%s", res.IsError, textOutput(res))
	}

	// Reset override and test wrong toolkit slug in connected accounts.
	fake.mu.Lock()
	delete(fake.overrideChannel, "C01GENERAL")
	fake.connectedToolkit = "gmail"
	fake.mu.Unlock()

	res, err = h.CallTool(ctx, "slack_get_workspace_user", map[string]any{})
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	if !res.IsError || !strings.Contains(textOutput(res), "not a Slack connection") {
		t.Fatalf("expected wrong toolkit rejection, got isError=%v out=%s", res.IsError, textOutput(res))
	}

	// Test mismatched user_id ownership.
	fake.mu.Lock()
	fake.connectedToolkit = "slack"
	fake.connectedUserID = "user_other"
	fake.mu.Unlock()

	res, err = h.CallTool(ctx, "slack_get_workspace_user", map[string]any{})
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	if !res.IsError || !strings.Contains(textOutput(res), "ownership could not be verified") {
		t.Fatalf("expected ownership rejection, got isError=%v out=%s", res.IsError, textOutput(res))
	}
}

// TestRegisterAndConfirmedFlows verifies two-step confirmation execution and
// handling of Composio successful=false envelopes.
func TestRegisterAndConfirmedFlows(t *testing.T) {
	t.Parallel()

	fake := newFakeSlackServer()
	defer fake.Close()

	reg := slackmcp.NewAccountRegistry(slackmcp.WithCustomHosts())
	if err := reg.Register("local", slackmcp.Account{
		Alias:              "work",
		APIKey:             composio.NewSecret("ak_local_test"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_slack",
		BaseURL:            fake.URL(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	srv, err := sdkmcp.New(
		sdkmcp.WithBranding(sdkmcp.Branding{
			Name:    "combined-test",
			Version: "0.1.0",
		}),
		sdkmcp.WithModule(slackmcp.Module(reg,
			slackmcp.WithSendMessage(),
			slackmcp.WithDeleteMessage(),
			slackmcp.WithInviteUsers(),
		)),
		sdkmcp.AllowWrite(),
		sdkmcp.AllowDelete(),
		sdkmcp.WithAllGroups(),
		sdkmcp.WithGroups("write", "send", "delete", "invite"),
	)
	if err != nil {
		t.Fatalf("sdkmcp.New: %v", err)
	}

	ctx := context.Background()
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	// Confirm send_message with two-step token.
	first, err := h.CallTool(ctx, "slack_send_message", map[string]any{
		"channel":  "C01GENERAL",
		"markdown": "Bom dia equipe!",
	})
	if err != nil || first.IsError {
		t.Fatalf("send_message preview failed: err=%v out=%s", err, textOutput(first))
	}
	var previewResp struct {
		ConfirmToken string `json:"confirm_token"`
	}
	if uErr := json.Unmarshal([]byte(textOutput(first)), &previewResp); uErr != nil || previewResp.ConfirmToken == "" {
		t.Fatalf("expected confirm_token in preview response: %s", textOutput(first))
	}
	second, err := h.CallTool(ctx, "slack_send_message", map[string]any{
		"channel":       "C01GENERAL",
		"markdown":      "Bom dia equipe!",
		"confirm_token": previewResp.ConfirmToken,
	})
	if err != nil || second.IsError {
		t.Fatalf("send_message confirmed failed: err=%v out=%s", err, textOutput(second))
	}
	if !strings.Contains(textOutput(second), `"sent":true`) && !strings.Contains(textOutput(second), `"sent": true`) {
		t.Fatalf("expected sent=true, got %s", textOutput(second))
	}

	// Verify successful=false from Composio returns tool error.
	fake.mu.Lock()
	fake.failAction["SLACK_LIST_ALL_CHANNELS"] = func(w http.ResponseWriter) {
		fake.writeJSON(w, http.StatusOK, map[string]any{
			"successful": false,
			"error":      "token_revoked",
			"data":       map[string]any{"ok": false, "error": "token_revoked"},
		})
	}
	fake.mu.Unlock()

	errRes, err := h.CallTool(ctx, "slack_list_channels", map[string]any{})
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	if !errRes.IsError {
		t.Fatalf("expected error on successful=false, got %s", textOutput(errRes))
	}
}
