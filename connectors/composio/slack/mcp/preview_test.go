package slackmcp_test

import (
	"context"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	slackmcp "github.com/promovaweb/go-sdk/connectors/composio/slack/mcp"
)

// TestPreviewCoversInputSchemaAndSensitiveGuards runs
// mcptest.AssertPreviewCoversInputSchema across all write/send/delete/invite
// tools, plus AssertRejectsChangedPreview and AssertElicitationShowsFullPreview
// on sensitive Slack actions.
func TestPreviewCoversInputSchemaAndSensitiveGuards(t *testing.T) {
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

	mod := slackmcp.Module(
		reg,
		slackmcp.WithSendMessage(),
		slackmcp.WithDeleteMessage(),
		slackmcp.WithInviteUsers(),
	)

	ctx := context.Background()

	mcptest.AssertPreviewCoversInputSchema(ctx, t, mod, mcptest.PreviewCoverageConfig{
		Variants: map[string][]mcptest.PreviewVariant{
			"add_reaction": {{
				Account: "work",
				Arguments: map[string]any{
					"channel":   "C01GENERAL",
					"timestamp": "1700000000.000100",
					"name":      "thumbsup",
				},
				AlternateArguments: map[string]any{"name": "rocket"},
				Expect: map[string]string{
					"channel":   "C01GENERAL",
					"timestamp": "1700000000.000100",
					"name":      "thumbsup",
				},
			}},
			"remove_reaction": {{
				Account: "work",
				Arguments: map[string]any{
					"channel":   "C01GENERAL",
					"timestamp": "1700000000.000100",
					"name":      "thumbsup",
				},
				AlternateArguments: map[string]any{"name": "rocket"},
				Expect: map[string]string{
					"channel":   "C01GENERAL",
					"timestamp": "1700000000.000100",
					"name":      "thumbsup",
				},
			}},
			"update_message": {{
				Account: "work",
				Arguments: map[string]any{
					"channel":                  "C01GENERAL",
					"ts":                       "1700000000.000999",
					"thread_ts":                "1700000000.000100",
					"markdown_text":            "Deploy finalizado com sucesso.",
					"allow_broadcast_mentions": true,
				},
				AlternateArguments: map[string]any{"markdown_text": "Outro texto."},
				Expect: map[string]string{
					"channel":                  "C01GENERAL",
					"ts":                       "1700000000.000999",
					"thread_ts":                "1700000000.000100",
					"markdown_text":            "Deploy finalizado com sucesso.",
					"allow_broadcast_mentions": "true",
				},
			}},
			"send_message": {{
				Account: "work",
				Arguments: map[string]any{
					"channel":                  "C01GENERAL",
					"markdown":                 "Aviso <!here>: release 0.2.0 publicada.",
					"allow_broadcast_mentions": true,
					"unfurl_links":             false,
					"unfurl_media":             false,
				},
				AlternateArguments: map[string]any{"markdown": "Outra mensagem."},
				Expect: map[string]string{
					"channel":                  "C01GENERAL",
					"markdown":                 "Aviso <!here>: release 0.2.0 publicada.",
					"allow_broadcast_mentions": "Allow broadcast mentions: true",
					"unfurl_links":             "Unfurl links: false",
					"unfurl_media":             "Unfurl media: false",
				},
			}},
			"reply_thread": {{
				Account: "work",
				Arguments: map[string]any{
					"channel":                  "C01GENERAL",
					"thread_ts":                "1700000000.000100",
					"markdown":                 "Confirmado na thread.",
					"broadcast_to_channel":     true,
					"allow_broadcast_mentions": true,
					"unfurl_links":             false,
					"unfurl_media":             true,
				},
				AlternateArguments: map[string]any{"markdown": "Outra resposta."},
				Expect: map[string]string{
					"channel":                  "C01GENERAL",
					"thread_ts":                "1700000000.000100",
					"markdown":                 "Confirmado na thread.",
					"broadcast_to_channel":     "Broadcast to channel: true",
					"allow_broadcast_mentions": "Allow broadcast mentions: true",
					"unfurl_links":             "Unfurl links: false",
					"unfurl_media":             "Unfurl media: true",
				},
			}},
			"delete_message": {{
				Account: "work",
				Arguments: map[string]any{
					"channel":   "C01GENERAL",
					"ts":        "1700000000.000999",
					"thread_ts": "1700000000.000100",
				},
				AlternateArguments: map[string]any{"ts": "1700000000.000100"},
				Expect: map[string]string{
					"channel":   "C01GENERAL",
					"ts":        "1700000000.000999",
					"thread_ts": "1700000000.000100",
				},
			}},
			"invite_users": {{
				Account: "work",
				Arguments: map[string]any{
					"channel": "C01GENERAL",
					"users":   []any{"U01ALICE", "U02BOB"},
					"force":   true,
				},
				AlternateArguments: map[string]any{"users": []any{"U02BOB"}},
				Expect: map[string]string{
					"channel": "C01GENERAL",
					"users":   "U01ALICE",
					"force":   "true",
				},
			}},
		},
	})

	srv, err := slackmcp.NewServer(
		reg,
		[]sdkmcp.Option{
			sdkmcp.AllowWrite(),
			sdkmcp.AllowDelete(),
			sdkmcp.WithAllGroups(),
			sdkmcp.WithGroups("write", "send", "delete", "invite"),
		},
		slackmcp.WithSendMessage(),
		slackmcp.WithDeleteMessage(),
		slackmcp.WithInviteUsers(),
	)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	// 1. AssertRejectsChangedPreview when channel audience changes before send_message confirms.
	mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
		Tool: "slack_send_message",
		Arguments: map[string]any{
			"channel":  "C01GENERAL",
			"markdown": "Release pronta para revisao.",
		},
		Mutate: func() {
			fake.mu.Lock()
			fake.channels["C01GENERAL"]["num_members"] = 250
			fake.mu.Unlock()
		},
		VerifyNotExecuted: func() {
			fake.mu.Lock()
			defer fake.mu.Unlock()
			if fake.sentCount != 0 {
				t.Fatalf("expected 0 messages sent when channel changed, got %d", fake.sentCount)
			}
		},
	})

	fake.mu.Lock()
	fake.channels["C01GENERAL"]["num_members"] = 42
	fake.mu.Unlock()

	// 2. AssertRejectsChangedPreview when message content changes before delete_message confirms.
	mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
		Tool: "slack_delete_message",
		Arguments: map[string]any{
			"channel": "C01GENERAL",
			"ts":      "1700000000.000100",
		},
		Mutate: func() {
			fake.mu.Lock()
			fake.messages["C01GENERAL"]["1700000000.000100"]["text"] = "Texto alterado antes da exclusao."
			fake.mu.Unlock()
		},
		VerifyNotExecuted: func() {
			fake.mu.Lock()
			defer fake.mu.Unlock()
			if fake.deletedCount != 0 {
				t.Fatalf("expected 0 messages deleted when target changed, got %d", fake.deletedCount)
			}
		},
	})

	fake.mu.Lock()
	fake.messages["C01GENERAL"]["1700000000.000100"]["text"] = "Deploy da versao 0.2.0 agendado para 18h."
	fake.mu.Unlock()

	// 3. AssertRejectsChangedPreview when invited user profile changes before invite_users confirms.
	mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
		Tool: "slack_invite_users",
		Arguments: map[string]any{
			"channel": "C01GENERAL",
			"users":   []any{"U01ALICE"},
		},
		Mutate: func() {
			fake.mu.Lock()
			fake.users["U01ALICE"]["real_name"] = "Outro Usuario"
			fake.mu.Unlock()
		},
		VerifyNotExecuted: func() {
			fake.mu.Lock()
			defer fake.mu.Unlock()
			if fake.invitedCount != 0 {
				t.Fatalf("expected 0 invites executed when user changed, got %d", fake.invitedCount)
			}
		},
	})

	fake.mu.Lock()
	fake.users["U01ALICE"]["real_name"] = "Alice Silva"
	fake.mu.Unlock()

	// 4. AssertRejectsChangedPreview when message changes before update_message confirms.
	mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
		Tool: "slack_update_message",
		Arguments: map[string]any{
			"channel":       "C01GENERAL",
			"ts":            "1700000000.000100",
			"markdown_text": "Novo texto aprovado.",
		},
		Mutate: func() {
			fake.mu.Lock()
			fake.messages["C01GENERAL"]["1700000000.000100"]["text"] = "Editado por outra pessoa."
			fake.mu.Unlock()
		},
		VerifyNotExecuted: func() {
			fake.mu.Lock()
			defer fake.mu.Unlock()
			if fake.updatedCount != 0 {
				t.Fatalf("expected 0 updates executed when message changed, got %d", fake.updatedCount)
			}
		},
	})

	fake.mu.Lock()
	fake.messages["C01GENERAL"]["1700000000.000100"]["text"] = "Deploy da versao 0.2.0 agendado para 18h."
	fake.mu.Unlock()

	// 5. AssertElicitationShowsFullPreview on sensitive actions (send, delete, invite, update).
	longTail := "CLAUSULA-FINAL-SIGILOSA-9988"
	longBody := strings.Repeat("Aviso importante sobre a entrega. ", 20) + longTail
	mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
		Tool: "slack_send_message",
		Arguments: map[string]any{
			"channel":                  "C01GENERAL",
			"markdown":                 "Aviso @channel: " + longBody,
			"allow_broadcast_mentions": true,
		},
		ExpectedSubstrings: []string{
			"#geral",
			"42 members",
			"WARNING: Message contains broadcast mentions",
			longTail,
		},
		VerifyNotExecuted: func() {
			fake.mu.Lock()
			defer fake.mu.Unlock()
			if fake.sentCount != 0 {
				t.Fatalf("expected 0 sends during elicitation decline, got %d", fake.sentCount)
			}
		},
	})

	mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
		Tool: "slack_delete_message",
		Arguments: map[string]any{
			"channel": "C01GENERAL",
			"ts":      "1700000000.000100",
		},
		ExpectedSubstrings: []string{
			"PERMANENTLY DELETE",
			"#geral",
			"Deploy da versao 0.2.0 agendado para 18h.",
		},
		VerifyNotExecuted: func() {
			fake.mu.Lock()
			defer fake.mu.Unlock()
			if fake.deletedCount != 0 {
				t.Fatalf("expected 0 deletes during elicitation decline, got %d", fake.deletedCount)
			}
		},
	})

	mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
		Tool: "slack_invite_users",
		Arguments: map[string]any{
			"channel": "C01GENERAL",
			"users":   []any{"U01ALICE", "U02BOB"},
		},
		ExpectedSubstrings: []string{
			"#geral",
			"Alice Silva",
			"Bob Costa",
		},
		VerifyNotExecuted: func() {
			fake.mu.Lock()
			defer fake.mu.Unlock()
			if fake.invitedCount != 0 {
				t.Fatalf("expected 0 invites during elicitation decline, got %d", fake.invitedCount)
			}
		},
	})

	mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
		Tool: "slack_update_message",
		Arguments: map[string]any{
			"channel":       "C01GENERAL",
			"ts":            "1700000000.000100",
			"markdown_text": "Texto revisado da release.",
		},
		ExpectedSubstrings: []string{
			"Deploy da versao 0.2.0 agendado para 18h.",
			"Texto revisado da release.",
		},
		VerifyNotExecuted: func() {
			fake.mu.Lock()
			defer fake.mu.Unlock()
			if fake.updatedCount != 0 {
				t.Fatalf("expected 0 updates during elicitation decline, got %d", fake.updatedCount)
			}
		},
	})

	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	// 6. Broadcast mentions without allow_broadcast_mentions=true must be rejected in preview.
	res, err := h.CallTool(ctx, "slack_send_message", map[string]any{
		"channel":  "C01GENERAL",
		"markdown": "Atencao @here equipe!",
	})
	if err != nil {
		t.Fatalf("CallTool transport error: %v", err)
	}
	if !res.IsError || !strings.Contains(textOutput(res), "allow_broadcast_mentions") {
		t.Fatalf("expected broadcast mention error in preview, got isError=%v text=%q", res.IsError, textOutput(res))
	}

	// 7. Missing member count in channel must emit explicit WARNING in preview.
	res, err = h.CallTool(ctx, "slack_send_message", map[string]any{
		"channel":  "C03NOCOUNT",
		"markdown": "Mensagem de teste.",
	})
	if err != nil {
		t.Fatalf("CallTool transport error: %v", err)
	}
	if !strings.Contains(textOutput(res), "WARNING: member count unavailable") {
		t.Fatalf("expected member count unavailable warning in preview, got %q", textOutput(res))
	}
}
