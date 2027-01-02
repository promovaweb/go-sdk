package gmailmcp_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	gmailmcp "github.com/promovaweb/go-sdk/connectors/composio/gmail/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	"github.com/promovaweb/go-sdk/runtime/mcp/tooldocs"
)

// TestToolDocsUpToDate validates mcp/docs/tools.pt.json against the real Gmail
// MCP module, verifies that every confirmation_example matches the live preview
// produced by mcptest.RecordPreviews, and checks that mcp/docs/tools.md and
// mcp/docs/tools.json are completely up to date. Set UPDATE_TOOLDOCS=1 to
// refresh recorded previews and regenerate both files.
func TestToolDocsUpToDate(t *testing.T) {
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
	cfg := tooldocs.Config{
		Version:     "0.1.0",
		Title:       "Ferramentas MCP do Gmail pelo Composio",
		Description: "Referência completa das ferramentas MCP para triagem, leitura, rascunhos, organização e envio protegido de e-mails no Gmail via Composio.",
	}

	samples := map[string]mcptest.PreviewSample{
		"create_draft": {
			Account: "trabalho",
			Arguments: map[string]any{
				"to":      []any{"bob@example.com"},
				"subject": "Proposta",
				"body":    "Olá Bob, segue a proposta.",
			},
		},
		"update_draft": {
			Account: "trabalho",
			Arguments: map[string]any{
				"draft_id": "dr_1",
				"to":       []any{"bob@example.com"},
				"subject":  "Proposta revisada",
				"body":     "Olá Bob, segue a versão revisada.",
			},
		},
		"trash_message": {
			Account:   "trabalho",
			Arguments: map[string]any{"message_id": "msg_1"},
		},
		"untrash_message": {
			Account:   "trabalho",
			Arguments: map[string]any{"message_id": "msg_1"},
		},
		"trash_thread": {
			Account:   "trabalho",
			Arguments: map[string]any{"thread_id": "thr_1"},
		},
		"untrash_thread": {
			Account:   "trabalho",
			Arguments: map[string]any{"thread_id": "thr_1"},
		},
		"archive_messages": {
			Account:   "trabalho",
			Arguments: map[string]any{"message_ids": []any{"msg_1", "msg_2"}},
		},
		"batch_trash_messages": {
			Account:   "trabalho",
			Arguments: map[string]any{"message_ids": []any{"msg_1", "msg_2"}},
		},
		"modify_message_labels": {
			Account:   "trabalho",
			Arguments: map[string]any{"message_id": "msg_1", "remove_label_ids": []any{"UNREAD"}},
		},
		"modify_thread_labels": {
			Account:   "trabalho",
			Arguments: map[string]any{"thread_id": "thr_1", "add_label_ids": []any{"Label_1"}},
		},
		"create_label": {
			Account:   "trabalho",
			Arguments: map[string]any{"name": "VIP", "label_list_visibility": "labelShow"},
		},
		"update_label": {
			Account:   "trabalho",
			Arguments: map[string]any{"label_id": "Label_1", "name": "Projetos VIP"},
		},
		"send_email": {
			Account: "trabalho",
			Arguments: map[string]any{
				"to":      []any{"bob@example.com"},
				"cc":      []any{"carol@example.com"},
				"subject": "Fechamento Q1",
				"body":    "Olá, segue o resumo do fechamento.",
			},
		},
		"reply_to_thread": {
			Account: "trabalho",
			Arguments: map[string]any{
				"thread_id": "thr_1",
				"reply_all": true,
				"cc":        []any{"outsider@external.org"},
				"body":      "Concordo com o plano.",
			},
		},
		"forward_message": {
			Account: "trabalho",
			Arguments: map[string]any{
				"message_id":      "msg_1",
				"recipients":      []any{"partner@external.org"},
				"additional_text": "Segue para sua análise.",
			},
		},
		"send_draft": {
			Account:   "trabalho",
			Arguments: map[string]any{"draft_id": "dr_1"},
		},
		"delete_message": {
			Account:   "trabalho",
			Arguments: map[string]any{"message_id": "msg_1"},
		},
		"delete_thread": {
			Account:   "trabalho",
			Arguments: map[string]any{"thread_id": "thr_1"},
		},
		"batch_delete_messages": {
			Account:   "trabalho",
			Arguments: map[string]any{"message_ids": []any{"msg_1", "msg_2"}},
		},
		"delete_draft": {
			Account:   "trabalho",
			Arguments: map[string]any{"draft_id": "dr_1"},
		},
		"delete_label": {
			Account:   "trabalho",
			Arguments: map[string]any{"label_id": "Label_1"},
		},
	}

	previews, err := mcptest.RecordPreviews(context.Background(), mod, samples, nil)
	if err != nil {
		t.Fatalf("RecordPreviews: %v", err)
	}

	ptPath := filepath.Join("docs", "tools.pt.json")
	mdPath := filepath.Join("docs", "tools.md")
	jsonPath := filepath.Join("docs", "tools.json")

	if os.Getenv("UPDATE_TOOLDOCS") == "1" {
		if err := mcptest.UpdateCatalogPreviews(ptPath, previews); err != nil {
			t.Fatalf("UpdateCatalogPreviews: %v", err)
		}
		if err := tooldocs.WriteFiles(mod, cfg, ptPath, mdPath, jsonPath); err != nil {
			t.Fatalf("WriteFiles: %v", err)
		}
	}
	mcptest.AssertPreviewsMatch(t, ptPath, previews)
	tooldocs.AssertUpToDate(t, mod, cfg, ptPath, mdPath, jsonPath)
}
