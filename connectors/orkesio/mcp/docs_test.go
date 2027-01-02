package orkesiomcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	"github.com/promovaweb/go-sdk/runtime/mcp/tooldocs"
	"github.com/promovaweb/go-sdk/connectors/orkesio"
)

// newPreviewFakeOrkesioServer serves deterministic fictional Orkesio JSON
// payloads so confirmation previews that inspect existing chats, webhooks, or
// inbox state render realistic, reproducible previews during doc verification.
func newPreviewFakeOrkesioServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		p := r.URL.Path
		switch {
		case r.Method == http.MethodGet && p == "/inbox/status":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":           "inb_exemplo_001",
				"name":         "Comercial",
				"profile_name": "Atendimento Exemplo",
				"status":       "connected",
				"channel":      "whatsapp_web",
				"phone":        "5511999990000",
				"is_business":  true,
			})
		case r.Method == http.MethodGet && strings.HasPrefix(p, "/chats/"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":     "5511999990001@s.whatsapp.net",
				"type":   "direct",
				"phone":  "5511999990001",
				"name":   "Maria Silva",
				"unread": 2,
			})
		case r.Method == http.MethodGet && p == "/integrations/chatwoot":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"enabled":           true,
				"url":               "https://chatwoot.example.com",
				"account_id":        1,
				"chatwoot_inbox_id": 2,
				"access_token":      "tok_chatwoot_preview",
			})
		case r.Method == http.MethodGet && p == "/webhooks":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"webhooks": []map[string]any{
					{
						"id":      "whk_exemplo_001",
						"name":    "CRM Principal",
						"url":     "https://example.com/webhooks/orkesio",
						"enabled": true,
					},
				},
			})
		case r.Method == http.MethodGet && strings.HasPrefix(p, "/webhooks/"):
			id := strings.TrimPrefix(p, "/webhooks/")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":      id,
				"name":    "CRM Principal",
				"url":     "https://example.com/webhooks/orkesio",
				"enabled": true,
			})
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	}))
}

// previewSamples returns representative fictional arguments for every
// confirming Orkesio MCP tool so TestToolDocsUpToDate records and checks the
// exact confirmation preview rendered by each tool.
func previewSamples() map[string]mcptest.PreviewSample {
	const acc = "comercial"
	return map[string]mcptest.PreviewSample{
		"orkesio_send_message": {
			Account: acc,
			Arguments: map[string]any{
				"phone": "5511999990001",
				"text":  "Olá Maria, confirmamos seu atendimento para amanhã às 10h.",
			},
		},
		"orkesio_update_account_privacy": {
			Account: acc,
			Arguments: map[string]any{
				"last_seen": "contacts",
			},
		},
		"orkesio_manage_block": {
			Account: acc,
			Arguments: map[string]any{
				"action":     "block",
				"contact_id": "5511999990001",
			},
		},
		"orkesio_update_business_profile": {
			Account: acc,
			Arguments: map[string]any{
				"address": "Av. Paulista, 1000, São Paulo - SP",
				"email":   "contato@example.com",
			},
		},
		"orkesio_create_catalog_product": {
			Account: acc,
			Arguments: map[string]any{
				"name": "Plano Mensal de Suporte",
				"url":  "https://example.com/produtos/plano-mensal",
			},
		},
		"orkesio_update_catalog_product": {
			Account: acc,
			Arguments: map[string]any{
				"product_id": "prod_exemplo_001",
				"name":       "Plano Mensal Atualizado",
			},
		},
		"orkesio_manage_catalog_collection": {
			Account: acc,
			Arguments: map[string]any{
				"action":      "create",
				"name":        "Destaques do Mês",
				"product_ids": []string{"prod_exemplo_001"},
			},
		},
		"orkesio_delete_catalog_item": {
			Account: acc,
			Arguments: map[string]any{
				"kind":    "product",
				"item_id": "prod_exemplo_001",
			},
		},
		"orkesio_make_call": {
			Account: acc,
			Arguments: map[string]any{
				"to":        "5511999990001",
				"audio_url": "https://example.com/audio/aviso.ogg",
			},
		},
		"orkesio_reject_call": {
			Account: acc,
			Arguments: map[string]any{
				"call_id": "call_exemplo_001",
			},
		},
		"orkesio_create_campaign": {
			Account: acc,
			Arguments: map[string]any{
				"name":       "Lembrete de Renovação",
				"recipients": []string{"5511999990001"},
				"text":       "Olá, sua assinatura vence em 3 dias.",
			},
		},
		"orkesio_update_campaign": {
			Account: acc,
			Arguments: map[string]any{
				"campaign_id": "camp_exemplo_001",
				"status":      "paused",
			},
		},
		"orkesio_delete_campaign": {
			Account: acc,
			Arguments: map[string]any{
				"campaign_id": "camp_exemplo_001",
			},
		},
		"orkesio_delete_many_campaigns": {
			Account: acc,
			Arguments: map[string]any{
				"status": "paused",
			},
		},
		"orkesio_update_chat": {
			Account: acc,
			Arguments: map[string]any{
				"chat_id":  "5511999990001@s.whatsapp.net",
				"archived": true,
			},
		},
		"orkesio_delete_chat": {
			Account: acc,
			Arguments: map[string]any{
				"chat_id": "5511999990001@s.whatsapp.net",
			},
		},
		"orkesio_save_contact": {
			Account: acc,
			Arguments: map[string]any{
				"contact_id": "5511999990001",
				"name":       "Maria Silva",
			},
		},
		"orkesio_delete_contact": {
			Account: acc,
			Arguments: map[string]any{
				"contact_id": "5511999990001",
			},
		},
		"orkesio_create_group": {
			Account: acc,
			Arguments: map[string]any{
				"name": "Equipe Comercial",
			},
		},
		"orkesio_update_group": {
			Account: acc,
			Arguments: map[string]any{
				"action":   "update",
				"group_id": "120363028782550019@g.us",
				"name":     "Equipe Comercial 2027",
			},
		},
		"orkesio_update_group_participants": {
			Account: acc,
			Arguments: map[string]any{
				"group_id":     "120363028782550019@g.us",
				"action":       "add",
				"participants": []string{"5511999990001"},
			},
		},
		"orkesio_accept_group_invite": {
			Account: acc,
			Arguments: map[string]any{
				"invite_code": "INVITEEXEMPLO123",
			},
		},
		"orkesio_leave_group": {
			Account: acc,
			Arguments: map[string]any{
				"group_id": "120363028782550019@g.us",
			},
		},
		"orkesio_update_inbox": {
			Account: acc,
			Arguments: map[string]any{
				"name": "Comercial Principal",
			},
		},
		"orkesio_disconnect_inbox": {
			Account: acc,
			Arguments: map[string]any{
				"action": "disconnect",
			},
		},
		"orkesio_manage_inbox_group": {
			Account: acc,
			Arguments: map[string]any{
				"action": "leave",
			},
		},
		"orkesio_delete_label": {
			Account: acc,
			Arguments: map[string]any{
				"label_id": "lbl_exemplo_001",
			},
		},
		"orkesio_update_lead_fields": {
			Account: acc,
			Arguments: map[string]any{
				"fields": map[string]any{"origem": "site"},
			},
		},
		"orkesio_delete_lead_tag": {
			Account: acc,
			Arguments: map[string]any{
				"tag_id": "tag_exemplo_001",
			},
		},
		"orkesio_edit_message": {
			Account: acc,
			Arguments: map[string]any{
				"message_id": "msg_exemplo_001",
				"text":       "Horário ajustado para 11h.",
			},
		},
		"orkesio_delete_message": {
			Account: acc,
			Arguments: map[string]any{
				"message_id": "msg_exemplo_001",
			},
		},
		"orkesio_react_message": {
			Account: acc,
			Arguments: map[string]any{
				"message_id": "msg_exemplo_001",
				"emoji":      "👍",
			},
		},
		"orkesio_pin_message": {
			Account: acc,
			Arguments: map[string]any{
				"message_id": "msg_exemplo_001",
				"pin":        true,
			},
		},
		"orkesio_update_payment_status": {
			Account: acc,
			Arguments: map[string]any{
				"message_id": "msg_exemplo_001",
				"status":     "paid",
			},
		},
		"orkesio_create_newsletter": {
			Account: acc,
			Arguments: map[string]any{
				"name": "Novidades da Empresa",
			},
		},
		"orkesio_update_newsletter": {
			Account: acc,
			Arguments: map[string]any{
				"newsletter_id": "120363198765432109@newsletter",
				"name":          "Novidades 2027",
			},
		},
		"orkesio_newsletter_membership": {
			Account: acc,
			Arguments: map[string]any{
				"action":        "follow",
				"newsletter_id": "120363198765432109@newsletter",
			},
		},
		"orkesio_newsletter_post_action": {
			Account: acc,
			Arguments: map[string]any{
				"action":        "edit_post",
				"newsletter_id": "120363198765432109@newsletter",
				"message_id":    "post_exemplo_001",
				"text":          "Texto atualizado do comunicado.",
			},
		},
		"orkesio_delete_newsletter_item": {
			Account: acc,
			Arguments: map[string]any{
				"kind":          "post",
				"newsletter_id": "120363198765432109@newsletter",
				"message_id":    "post_exemplo_001",
			},
		},
		"orkesio_update_profile": {
			Account: acc,
			Arguments: map[string]any{
				"name": "Atendimento Exemplo",
			},
		},
		"orkesio_update_proxy": {
			Account: acc,
			Arguments: map[string]any{
				"mode": "none",
			},
		},
		"orkesio_update_queue_settings": {
			Account: acc,
			Arguments: map[string]any{
				"delay_min_seconds": 2,
			},
		},
		"orkesio_clear_queue": {
			Account:   acc,
			Arguments: map[string]any{},
		},
		"orkesio_delete_reply": {
			Account: acc,
			Arguments: map[string]any{
				"reply_id": "rep_exemplo_001",
			},
		},
		"orkesio_post_status": {
			Account: acc,
			Arguments: map[string]any{
				"type": "text",
				"text": "Atendimento especial hoje até as 18h.",
			},
		},
		"orkesio_create_webhook": {
			Account: acc,
			Arguments: map[string]any{
				"url": "https://example.com/webhooks/orkesio",
			},
		},
		"orkesio_update_webhook": {
			Account: acc,
			Arguments: map[string]any{
				"webhook_id": "whk_exemplo_001",
				"url":        "https://example.com/webhooks/orkesio-v2",
			},
		},
		"orkesio_delete_webhook": {
			Account: acc,
			Arguments: map[string]any{
				"webhook_id": "whk_exemplo_001",
			},
		},
		"orkesio_resend_webhook_failures": {
			Account: acc,
			Arguments: map[string]any{
				"webhook_id": "whk_exemplo_001",
			},
		},
		"orkesio_update_chatwoot": {
			Account: acc,
			Arguments: map[string]any{
				"url": "https://chatwoot.example.com",
			},
		},
	}
}

// TestToolDocsUpToDate verifies that mcp/docs/tools.md, mcp/docs/tools.json,
// and every real confirmation_example in mcp/docs/tools.pt.json match the live
// Orkesio MCP module. Set UPDATE_TOOL_DOCS=1 to record live previews and
// regenerate the reference files.
func TestToolDocsUpToDate(t *testing.T) {
	t.Parallel()

	srv := newPreviewFakeOrkesioServer(t)
	defer srv.Close()

	cli, err := orkesio.NewClient(
		orkesio.WithBaseURL(srv.URL),
		orkesio.WithToken(orkesio.NewSecret("tok_preview_test")),
		orkesio.WithInboxID("inb_exemplo_001"),
		orkesio.WithRetry(orkesio.RetryPolicy{MaxAttempts: 1}),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	reg := NewAccountRegistry()
	if regErr := reg.Register("local", Account{
		Alias:  "comercial",
		Label:  "Comercial",
		Client: cli,
	}); regErr != nil {
		t.Fatalf("Register: %v", regErr)
	}

	mod := Module(reg, WithSkipConfirmForExistingChatReplies(), WithWebhookHosts("example.com", "chatwoot.example.com"))
	previews, err := mcptest.RecordPreviews(context.Background(), mod, previewSamples(), nil)
	if err != nil {
		t.Fatalf("mcptest.RecordPreviews: %v", err)
	}

	cfg := tooldocs.Config{
		Version:          "0.1.2",
		Title:            "Ferramentas do servidor MCP da Orkesio",
		ExpectedPreviews: previews,
	}

	const (
		ptPath   = "docs/tools.pt.json"
		mdPath   = "docs/tools.md"
		jsonPath = "docs/tools.json"
	)

	if os.Getenv("UPDATE_TOOL_DOCS") == "1" {
		if err := mcptest.UpdateCatalogPreviews(ptPath, previews); err != nil {
			t.Fatalf("mcptest.UpdateCatalogPreviews: %v", err)
		}
		if err := tooldocs.WriteFiles(mod, cfg, ptPath, mdPath, jsonPath); err != nil {
			t.Fatalf("tooldocs.WriteFiles: %v", err)
		}
	}

	tooldocs.AssertUpToDate(t, mod, cfg, ptPath, mdPath, jsonPath)
}
