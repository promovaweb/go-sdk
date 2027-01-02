package gmailmcp_test

import (
	"context"
	"slices"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	gmailmcp "github.com/promovaweb/go-sdk/connectors/composio/gmail/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
)

// TestAllWriteAndDeletePreviewsCoverInputSchema proves that every write, send,
// and permanent_delete tool surfaces every InputSchema property in its
// confirmation preview with mutation-sensitive values.
func TestAllWriteAndDeletePreviewsCoverInputSchema(t *testing.T) {
	t.Parallel()

	fake := newFakeGmailServer()
	defer fake.Close()

	reg := gmailmcp.NewAccountRegistry(gmailmcp.WithCustomHosts())
	if err := reg.Register("local", gmailmcp.Account{
		Alias:              "trabalho",
		Label:              "Gmail Trabalho",
		APIKey:             composio.NewSecret("ak_local_test"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_gmail",
		BaseURL:            fake.URL(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	mod := gmailmcp.Module(
		reg,
		gmailmcp.WithClock(fixedClock),
		gmailmcp.WithSendEmail(),
		gmailmcp.WithPermanentDelete(),
	)

	mcptest.AssertPreviewCoversInputSchema(context.Background(), t, mod, mcptest.PreviewCoverageConfig{
		Variants: map[string][]mcptest.PreviewVariant{
			"create_draft": {{
				Account: "trabalho",
				Arguments: map[string]any{
					"to":                []any{"bob@example.com"},
					"cc":                []any{"carol@example.com"},
					"bcc":               []any{"audit@example.com"},
					"subject":           "Proposta",
					"body":              "Texto do rascunho",
					"is_html":           true,
					"thread_id":         "thr_1",
					"include_signature": true,
				},
				AlternateArguments: map[string]any{"subject": "Outro assunto"},
				Expect: map[string]string{
					"to":                "bob@example.com",
					"cc":                "carol@example.com",
					"bcc":               "audit@example.com",
					"subject":           "Proposta",
					"body":              "Texto do rascunho",
					"is_html":           "Format HTML: true",
					"thread_id":         "thr_1",
					"include_signature": "Include signature: true",
				},
			}},
			"update_draft": {{
				Account: "trabalho",
				Arguments: map[string]any{
					"draft_id":          "dr_1",
					"to":                []any{"bob@example.com"},
					"cc":                []any{"carol@example.com"},
					"bcc":               []any{"audit@example.com"},
					"subject":           "Assunto novo",
					"body":              "Corpo novo",
					"is_html":           false,
					"thread_id":         "thr_1",
					"include_signature": true,
				},
				AlternateArguments: map[string]any{"subject": "Outro assunto"},
				Expect: map[string]string{
					"draft_id":          "dr_1",
					"to":                "bob@example.com",
					"cc":                "carol@example.com",
					"bcc":               "audit@example.com",
					"subject":           "Assunto novo",
					"body":              "Corpo novo",
					"is_html":           "Format HTML: false",
					"thread_id":         "thr_1",
					"include_signature": "Include signature: true",
				},
			}},
			"trash_message": {{
				Account:   "trabalho",
				Arguments: map[string]any{"message_id": "msg_1"},
				Expect:    map[string]string{"message_id": "msg_1"},
			}},
			"untrash_message": {{
				Account:   "trabalho",
				Arguments: map[string]any{"message_id": "msg_1"},
				Expect:    map[string]string{"message_id": "msg_1"},
			}},
			"trash_thread": {{
				Account:   "trabalho",
				Arguments: map[string]any{"thread_id": "thr_1"},
				Expect:    map[string]string{"thread_id": "thr_1"},
			}},
			"untrash_thread": {{
				Account:   "trabalho",
				Arguments: map[string]any{"thread_id": "thr_1"},
				Expect:    map[string]string{"thread_id": "thr_1"},
			}},
			"archive_messages": {{
				Account:   "trabalho",
				Arguments: map[string]any{"message_ids": []any{"msg_1"}},
				Expect:    map[string]string{"message_ids": "msg_1"},
			}},
			"batch_trash_messages": {{
				Account:   "trabalho",
				Arguments: map[string]any{"message_ids": []any{"msg_1"}},
				Expect:    map[string]string{"message_ids": "msg_1"},
			}},
			"modify_message_labels": {{
				Account: "trabalho",
				Arguments: map[string]any{
					"message_id":       "msg_1",
					"add_label_ids":    []any{"Label_1"},
					"remove_label_ids": []any{"UNREAD"},
				},
				Expect: map[string]string{
					"message_id":       "msg_1",
					"add_label_ids":    "Label_1",
					"remove_label_ids": "UNREAD",
				},
			}},
			"modify_thread_labels": {{
				Account: "trabalho",
				Arguments: map[string]any{
					"thread_id":        "thr_1",
					"add_label_ids":    []any{"Label_1"},
					"remove_label_ids": []any{"UNREAD"},
				},
				Expect: map[string]string{
					"thread_id":        "thr_1",
					"add_label_ids":    "Label_1",
					"remove_label_ids": "UNREAD",
				},
			}},
			"create_label": {{
				Account: "trabalho",
				Arguments: map[string]any{
					"name":                    "VIP",
					"label_list_visibility":   "labelShow",
					"message_list_visibility": "show",
					"background_color":        "#16a766",
					"text_color":              "#ffffff",
				},
				AlternateArguments: map[string]any{"name": "Etiqueta Nova"},
				Expect: map[string]string{
					"name":                    "VIP",
					"label_list_visibility":   "labelShow",
					"message_list_visibility": "show",
					"background_color":        "#16a766",
					"text_color":              "#ffffff",
				},
			}},
			"update_label": {{
				Account: "trabalho",
				Arguments: map[string]any{
					"label_id":                "Label_1",
					"name":                    "Projetos VIP",
					"label_list_visibility":   "labelShowIfUnread",
					"message_list_visibility": "hide",
				},
				AlternateArguments: map[string]any{"name": "Outro Nome"},
				Expect: map[string]string{
					"label_id":                "Label_1",
					"name":                    "Projetos VIP",
					"label_list_visibility":   "labelShowIfUnread",
					"message_list_visibility": "hide",
				},
			}},
			"send_email": {{
				Account: "trabalho",
				Arguments: map[string]any{
					"to":                []any{"bob@example.com"},
					"cc":                []any{"carol@example.com"},
					"bcc":               []any{"audit@example.com"},
					"from":              "alias@example.com",
					"subject":           "Envio teste",
					"body":              "Corpo completo",
					"is_html":           true,
					"include_signature": true,
				},
				AlternateArguments: map[string]any{"subject": "Outro envio"},
				Expect: map[string]string{
					"to":                "bob@example.com",
					"cc":                "carol@example.com",
					"bcc":               "audit@example.com",
					"from":              "alias@example.com",
					"subject":           "Envio teste",
					"body":              "Corpo completo",
					"is_html":           "Format HTML: true",
					"include_signature": "Include signature: true",
				},
			}},
			"reply_to_thread": {{
				Account: "trabalho",
				Arguments: map[string]any{
					"thread_id":         "thr_1",
					"reply_all":         true,
					"to":                []any{"bob@example.com"},
					"cc":                []any{"carol@example.com"},
					"bcc":               []any{"audit@example.com"},
					"body":              "Resposta completa",
					"is_html":           false,
					"include_signature": true,
				},
				AlternateArguments: map[string]any{"body": "Texto alternativo"},
				Expect: map[string]string{
					"thread_id":         "thr_1",
					"reply_all":         "Reply all: true",
					"to":                "bob@example.com",
					"cc":                "carol@example.com",
					"bcc":               "audit@example.com",
					"body":              "Resposta completa",
					"is_html":           "Format HTML: false",
					"include_signature": "Include signature: true",
				},
			}},
			"forward_message": {{
				Account: "trabalho",
				Arguments: map[string]any{
					"message_id":        "msg_1",
					"recipients":        []any{"partner@external.org"},
					"cc":                []any{"carol@example.com"},
					"bcc":               []any{"audit@example.com"},
					"additional_text":   "Segue anexo",
					"include_signature": true,
				},
				AlternateArguments: map[string]any{"additional_text": "Outro texto"},
				Expect: map[string]string{
					"message_id":        "msg_1",
					"recipients":        "partner@external.org",
					"cc":                "carol@example.com",
					"bcc":               "audit@example.com",
					"additional_text":   "Segue anexo",
					"include_signature": "Include signature: true",
				},
			}},
			"send_draft": {{
				Account:   "trabalho",
				Arguments: map[string]any{"draft_id": "dr_1"},
				Expect:    map[string]string{"draft_id": "dr_1"},
			}},
			"delete_message": {{
				Account:   "trabalho",
				Arguments: map[string]any{"message_id": "msg_1"},
				Expect:    map[string]string{"message_id": "msg_1"},
			}},
			"delete_thread": {{
				Account:   "trabalho",
				Arguments: map[string]any{"thread_id": "thr_1"},
				Expect:    map[string]string{"thread_id": "thr_1"},
			}},
			"batch_delete_messages": {{
				Account:   "trabalho",
				Arguments: map[string]any{"message_ids": []any{"msg_1"}},
				Expect:    map[string]string{"message_ids": "msg_1"},
			}},
			"delete_draft": {{
				Account:   "trabalho",
				Arguments: map[string]any{"draft_id": "dr_1"},
				Expect:    map[string]string{"draft_id": "dr_1"},
			}},
			"delete_label": {{
				Account:   "trabalho",
				Arguments: map[string]any{"label_id": "Label_1"},
				Expect:    map[string]string{"label_id": "Label_1"},
			}},
		},
	})
}

// TestChangedPreviewRejected uses mcptest.AssertRejectsChangedPreview to prove
// that sending a draft, replying to all, and permanently deleting messages or
// threads all reject stale confirm_tokens when upstream state changes between
// preview and confirmation, without executing the write/delete call.
func TestChangedPreviewRejected(t *testing.T) {
	t.Parallel()

	newServer := func(t *testing.T, fake *fakeGmailServer) *sdkmcp.Server {
		t.Helper()
		reg := gmailmcp.NewAccountRegistry(gmailmcp.WithCustomHosts())
		if err := reg.Register("local", gmailmcp.Account{
			Alias:              "trabalho",
			Label:              "Gmail Trabalho",
			APIKey:             composio.NewSecret("ak_local_test"),
			UserID:             "user_alice",
			ConnectedAccountID: "ca_alice_gmail",
			BaseURL:            fake.URL(),
		}); err != nil {
			t.Fatalf("Register: %v", err)
		}
		srv, err := gmailmcp.NewServer(
			reg,
			[]sdkmcp.Option{
				sdkmcp.AllowWrite(),
				sdkmcp.AllowDelete(),
				sdkmcp.WithAllGroups(),
				sdkmcp.WithGroups("send", "permanent_delete"),
			},
			gmailmcp.WithClock(fixedClock),
			gmailmcp.WithSendEmail(),
			gmailmcp.WithPermanentDelete(),
		)
		if err != nil {
			t.Fatalf("NewServer: %v", err)
		}
		return srv
	}

	assertSlugNotExecuted := func(t *testing.T, fake *fakeGmailServer, slug string) {
		t.Helper()
		fake.mu.Lock()
		executed := slices.Contains(fake.executedSlugs, slug)
		fake.mu.Unlock()
		if executed {
			t.Fatalf("expected %s NOT to execute after preview changed", slug)
		}
	}

	ctx := context.Background()

	t.Run("send_draft_changed", func(t *testing.T) {
		t.Parallel()
		fake := newFakeGmailServer()
		defer fake.Close()
		srv := newServer(t, fake)

		mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
			Tool:      "gmail_send_draft",
			Arguments: map[string]any{"draft_id": "dr_1"},
			Mutate: func() {
				fake.mu.Lock()
				fake.draftToOverride = "bob@example.com, novo.destinatario@external.org"
				fake.mu.Unlock()
			},
			VerifyNotExecuted: func() { assertSlugNotExecuted(t, fake, "GMAIL_SEND_DRAFT") },
		})
	})

	t.Run("reply_all_participants_changed", func(t *testing.T) {
		t.Parallel()
		fake := newFakeGmailServer()
		defer fake.Close()
		srv := newServer(t, fake)

		mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
			Tool: "gmail_reply_to_thread",
			Arguments: map[string]any{
				"thread_id": "thr_1",
				"reply_all": true,
				"body":      "Concordo com a proposta.",
			},
			Mutate: func() {
				fake.mu.Lock()
				fake.extraThreadParticipant = "novo.participante@external.org"
				fake.mu.Unlock()
			},
			VerifyNotExecuted: func() { assertSlugNotExecuted(t, fake, "GMAIL_REPLY_TO_THREAD") },
		})
	})

	t.Run("permanent_delete_message_changed", func(t *testing.T) {
		t.Parallel()
		fake := newFakeGmailServer()
		defer fake.Close()
		srv := newServer(t, fake)

		mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
			Tool:      "gmail_delete_message",
			Arguments: map[string]any{"message_id": "msg_1"},
			Mutate: func() {
				fake.mu.Lock()
				fake.messageSubjectOverride = "Assunto alterado antes de apagar"
				fake.mu.Unlock()
			},
			VerifyNotExecuted: func() { assertSlugNotExecuted(t, fake, "GMAIL_DELETE_MESSAGE") },
		})
	})

	t.Run("permanent_delete_thread_changed", func(t *testing.T) {
		t.Parallel()
		fake := newFakeGmailServer()
		defer fake.Close()
		srv := newServer(t, fake)

		mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
			Tool:      "gmail_delete_thread",
			Arguments: map[string]any{"thread_id": "thr_1"},
			Mutate: func() {
				fake.mu.Lock()
				fake.extraThreadParticipant = "chegou.agora@example.com"
				fake.mu.Unlock()
			},
			VerifyNotExecuted: func() { assertSlugNotExecuted(t, fake, "GMAIL_DELETE_THREAD") },
		})
	})

	t.Run("permanent_delete_batch_changed", func(t *testing.T) {
		t.Parallel()
		fake := newFakeGmailServer()
		defer fake.Close()
		srv := newServer(t, fake)

		mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
			Tool:      "gmail_batch_delete_messages",
			Arguments: map[string]any{"message_ids": []any{"msg_1", "msg_2"}},
			Mutate: func() {
				fake.mu.Lock()
				fake.messageSubjectOverride = "Assunto modificado no lote"
				fake.mu.Unlock()
			},
			VerifyNotExecuted: func() { assertSlugNotExecuted(t, fake, "GMAIL_BATCH_DELETE_MESSAGES") },
		})
	})
}
