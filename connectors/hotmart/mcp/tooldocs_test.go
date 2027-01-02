package hotmartmcp_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	"github.com/promovaweb/go-sdk/runtime/mcp/tooldocs"
	"github.com/promovaweb/go-sdk/connectors/hotmart"
	hotmartmcp "github.com/promovaweb/go-sdk/connectors/hotmart/mcp"
)

// TestToolDocsUpToDate validates mcp/docs/tools.pt.json against the real
// Hotmart MCP module, verifies that every confirmation_example matches the live
// preview produced by mcptest.RecordPreviews, and checks that mcp/docs/tools.md
// and mcp/docs/tools.json are completely up to date. Set UPDATE_TOOLDOCS=1 to
// refresh recorded previews and regenerate both files.
func TestToolDocsUpToDate(t *testing.T) {
	t.Parallel()

	ts := newFakeHotmartServer(nil)
	defer ts.Close()

	reg := hotmartmcp.NewAccountRegistry(hotmartmcp.WithCustomHosts())
	if err := reg.Register("local", hotmartmcp.Account{
		Alias:       "principal",
		Label:       "Sandbox",
		Environment: hotmart.Sandbox,
		AccessToken: hotmart.NewSecret("tok-sandbox"),
		BaseURL:     ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	mod := hotmartmcp.Module(reg, hotmartmcp.WithMoney(), hotmartmcp.WithSubscriptionCancel())
	cfg := tooldocs.Config{
		Version: "0.2.0",
		Title:   "Ferramentas MCP da Hotmart",
	}

	samples := map[string]mcptest.PreviewSample{
		"change_subscription_due_day":    {Account: "principal", Arguments: map[string]any{"subscriber_code": "SUB1", "due_day": 15}},
		"switch_subscription_plan":       {Account: "principal", Arguments: map[string]any{"subscriber_code": "SUB1", "offer_key": "of_annual"}},
		"update_product_email_config":    {Account: "principal", Arguments: map[string]any{"product_id": 101, "block_transactional_emails": true}},
		"create_coupon":                  {Account: "principal", Arguments: map[string]any{"product_id": 101, "code": "PROMO20", "discount": "0.20", "start_date": "2027-01-01", "end_date": "2027-01-31"}},
		"delete_coupon":                  {Account: "principal", Arguments: map[string]any{"coupon_id": 90}},
		"create_payment_link":            {Account: "principal", Arguments: map[string]any{"name": "Mentoria VIP", "value": "197.00", "currency": "BRL", "payment_types": []string{"PIX"}, "max_installments": 6}},
		"create_payment_link_offer":      {Account: "principal", Arguments: map[string]any{"payment_link_ucode": "pl_abc", "name": "Oferta Flash", "value": "147.00", "currency": "BRL"}},
		"create_payment_link_plan":       {Account: "principal", Arguments: map[string]any{"payment_link_ucode": "pl_abc", "name": "Plano Mensal", "periodicity": "MONTHLY", "value": "99.00", "currency": "BRL", "trial_period": 7}},
		"refund_sale":                    {Account: "principal", Arguments: map[string]any{"transaction_code": "HP100"}},
		"generate_billet":                {Account: "principal", Arguments: map[string]any{"transaction": "HP_BILLET1", "due_date": "2027-02-10"}},
		"negotiate_installments":         {Account: "principal", Arguments: map[string]any{"subscription_id": 501, "recurrencies": []any{2, 3}, "payment_type": "PIX", "discount_type": "PERCENTAGE", "discount_value": "10.00"}},
		"reactivate_subscription":        {Account: "principal", Arguments: map[string]any{"subscriber_code": "SUB_CANCEL1", "charge": true}},
		"reactivate_subscriptions_batch": {Account: "principal", Arguments: map[string]any{"subscriber_codes": []string{"SUB_CANCEL1", "SUB_CANCEL2"}, "charge": true}},
		"cancel_subscription":            {Account: "principal", Arguments: map[string]any{"subscriber_code": "SUB1", "send_mail": true}},
		"cancel_subscriptions_batch":     {Account: "principal", Arguments: map[string]any{"subscriber_codes": []string{"SUB1", "SUB2"}, "send_mail": false}},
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
