package hotmartmcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	"github.com/promovaweb/go-sdk/connectors/hotmart"
	hotmartmcp "github.com/promovaweb/go-sdk/connectors/hotmart/mcp"
)

// TestAllWriteAndDeletePreviewsCoverInputSchema uses
// mcptest.AssertPreviewCoversInputSchema to prove that every write and delete
// tool in the Hotmart MCP module surfaces every InputSchema property in its
// confirmation preview with distinct, mutation-sensitive values.
func TestAllWriteAndDeletePreviewsCoverInputSchema(t *testing.T) {
	t.Parallel()

	ts := newFakeHotmartServer(nil)
	defer ts.Close()

	reg := hotmartmcp.NewAccountRegistry(hotmartmcp.WithCustomHosts())
	if err := reg.Register("local", hotmartmcp.Account{
		Alias:       "sb",
		Label:       "Sandbox",
		Environment: hotmart.Sandbox,
		AccessToken: hotmart.NewSecret("tok-sandbox"),
		BaseURL:     ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	mod := hotmartmcp.Module(reg, hotmartmcp.WithMoney(), hotmartmcp.WithSubscriptionCancel())
	ctx := context.Background()

	mcptest.AssertPreviewCoversInputSchema(ctx, t, mod, mcptest.PreviewCoverageConfig{
		Variants: map[string][]mcptest.PreviewVariant{
			"change_subscription_due_day": {{
				Account:            "sb",
				Arguments:          map[string]any{"subscriber_code": "SUB1", "due_day": 15},
				AlternateArguments: map[string]any{"due_day": 22},
				Expect:             map[string]string{"subscriber_code": "SUB1", "due_day": "New due day: 15"},
			}},
			"switch_subscription_plan": {{
				Account:   "sb",
				Arguments: map[string]any{"subscriber_code": "SUB1", "offer_key": "of_annual"},
				Expect:    map[string]string{"subscriber_code": "SUB1", "offer_key": "of_annual"},
			}},
			"update_product_email_config": {{
				Account:   "sb",
				Arguments: map[string]any{"product_id": 101, "block_transactional_emails": true},
				Expect:    map[string]string{"product_id": "id=101", "block_transactional_emails": "Block transactional emails to buyers: true"},
			}},
			"create_coupon": {{
				Account:            "sb",
				Arguments:          map[string]any{"product_id": 101, "code": "PROMO20", "discount": "0.20", "start_date": "2027-01-01", "end_date": "2027-01-31", "affiliate": "aff_99", "offer_ids": []string{"of_alpha"}},
				AlternateArguments: map[string]any{"discount": "0.35"},
				Expect: map[string]string{
					"product_id": "id=101",
					"code":       "PROMO20",
					"discount":   "Discount rate: 0.20",
					"start_date": "2027-01-01",
					"end_date":   "2027-01-31",
					"affiliate":  "aff_99",
					"offer_ids":  "of_alpha",
				},
			}},
			"delete_coupon": {{
				Account:   "sb",
				Arguments: map[string]any{"coupon_id": 90},
				Expect:    map[string]string{"coupon_id": "Coupon ID: 90"},
			}},
			"create_payment_link": {{
				Account:            "sb",
				Arguments:          map[string]any{"name": "Mentoria VIP", "description": "Sessao individual", "value": "197.00", "currency": "BRL", "payment_types": []string{"PIX"}, "max_installments": 6},
				AlternateArguments: map[string]any{"value": "299.00", "currency": "USD"},
				Expect: map[string]string{
					"name":             "Mentoria VIP",
					"description":      "Sessao individual",
					"value":            "197.00",
					"currency":         "BRL",
					"payment_types":    "PIX",
					"max_installments": "Max installments: 6",
				},
			}},
			"create_payment_link_offer": {{
				Account:            "sb",
				Arguments:          map[string]any{"payment_link_ucode": "pl_abc", "name": "Oferta Flash", "description": "Desc oferta", "value": "147.00", "currency": "BRL"},
				AlternateArguments: map[string]any{"value": "188.00", "currency": "EUR"},
				Expect: map[string]string{
					"payment_link_ucode": "pl_abc",
					"name":               "Oferta Flash",
					"description":        "Desc oferta",
					"value":              "147.00",
					"currency":           "BRL",
				},
			}},
			"create_payment_link_plan": {{
				Account:            "sb",
				Arguments:          map[string]any{"payment_link_ucode": "pl_abc", "name": "Plano Pro", "periodicity": "MONTHLY", "value": "99.00", "currency": "BRL", "trial_period": 7},
				AlternateArguments: map[string]any{"value": "129.00", "currency": "USD", "trial_period": 14},
				Expect: map[string]string{
					"payment_link_ucode": "pl_abc",
					"name":               "Plano Pro",
					"periodicity":        "MONTHLY",
					"value":              "99.00",
					"currency":           "BRL",
					"trial_period":       "Trial days: 7",
				},
			}},
			"refund_sale": {{
				Account:   "sb",
				Arguments: map[string]any{"transaction_code": "HP100"},
				Expect:    map[string]string{"transaction_code": "HP100"},
			}},
			"generate_billet": {{
				Account:            "sb",
				Arguments:          map[string]any{"transaction": "HP_BILLET1", "due_date": "2027-02-10"},
				AlternateArguments: map[string]any{"transaction": "HP_BILLET2"},
				Expect:             map[string]string{"transaction": "HP_BILLET1", "due_date": "2027-02-10"},
			}},
			"negotiate_installments": {{
				Account:            "sb",
				Arguments:          map[string]any{"subscription_id": 501, "recurrencies": []any{2, 3}, "payment_type": "PIX", "discount_type": "PERCENTAGE", "discount_value": "10.00"},
				AlternateArguments: map[string]any{"subscription_id": 502, "recurrencies": []any{4, 5}, "payment_type": "BILLET"},
				Expect: map[string]string{
					"subscription_id": "Subscription ID: 501",
					"recurrencies":    "[2 3]",
					"payment_type":    "PIX",
					"discount_type":   "PERCENTAGE",
					"discount_value":  "10.00",
				},
			}},
			"reactivate_subscription": {{
				Account:            "sb",
				Arguments:          map[string]any{"subscriber_code": "SUB_CANCEL1", "charge": true},
				AlternateArguments: map[string]any{"subscriber_code": "SUB_CANCEL2"},
				Expect:             map[string]string{"subscriber_code": "SUB_CANCEL1", "charge": "Immediate charge: true"},
			}},
			"reactivate_subscriptions_batch": {{
				Account:            "sb",
				Arguments:          map[string]any{"subscriber_codes": []string{"SUB_CANCEL1", "SUB_CANCEL2"}, "charge": true},
				AlternateArguments: map[string]any{"subscriber_codes": []string{"SUB_CANCEL3"}},
				Expect:             map[string]string{"subscriber_codes": "SUB_CANCEL2", "charge": "Total immediate charge by currency: BRL 198.00"},
			}},
			"cancel_subscription": {{
				Account:   "sb",
				Arguments: map[string]any{"subscriber_code": "SUB1", "send_mail": true},
				Expect:    map[string]string{"subscriber_code": "SUB1", "send_mail": "Send cancellation email to subscriber: true"},
			}},
			"cancel_subscriptions_batch": {{
				Account:            "sb",
				Arguments:          map[string]any{"subscriber_codes": []string{"SUB1", "SUB2"}, "send_mail": false},
				AlternateArguments: map[string]any{"subscriber_codes": []string{"SUB3"}},
				Expect:             map[string]string{"subscriber_codes": "SUB2", "send_mail": "Send cancellation email to subscribers: false"},
			}},
		},
	})
}

// TestPreviewChangedRejectsStaleConfirmation proves that mutating upstream
// Hotmart state between preview and confirmation causes go-sdk-mcp v0.3.0 to
// reject the stale confirmation with preview_changed and never execute the write.
func TestPreviewChangedRejectsStaleConfirmation(t *testing.T) {
	t.Parallel()

	var salePrice atomic.Int64
	salePrice.Store(100)
	var subStatus atomic.Value
	subStatus.Store("ACTIVE")
	var refundCalls atomic.Int32
	var cancelCalls atomic.Int32
	var dueDayCalls atomic.Int32

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/payments/api/v1/sales/history":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{{
					"product": map[string]any{"id": 10, "name": "Course"},
					"buyer":   map[string]any{"name": "Buyer", "email": "buyer@example.com"},
					"purchase": map[string]any{
						"transaction": "HP100",
						"status":      "APPROVED",
						"price":       map[string]any{"value": salePrice.Load(), "currency_code": "BRL"},
					},
				}},
			})
		case r.Method == http.MethodPut && r.URL.Path == "/payments/api/v1/sales/HP100/refund":
			refundCalls.Add(1)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"REFUNDED"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/payments/api/v1/subscriptions":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{{
					"subscriber_code":  "SUB1",
					"status":           subStatus.Load().(string),
					"product":          map[string]any{"id": 10, "name": "Course"},
					"plan":             map[string]any{"name": "Monthly"},
					"subscriber":       map[string]any{"name": "Buyer", "email": "buyer@example.com"},
					"date_next_charge": 1700000000000,
				}},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/payments/api/v1/subscriptions/SUB1/cancel":
			cancelCalls.Add(1)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"CANCELLED_BY_SELLER"}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/payments/api/v1/subscriptions/SUB1":
			dueDayCalls.Add(1)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"ACTIVE"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	reg := hotmartmcp.NewAccountRegistry(hotmartmcp.WithCustomHosts())
	if err := reg.Register("local", hotmartmcp.Account{
		Alias:       "sb",
		Label:       "Sandbox",
		Environment: hotmart.Sandbox,
		AccessToken: hotmart.NewSecret("tok-sandbox"),
		BaseURL:     ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	srv, err := hotmartmcp.NewServer(reg, []sdkmcp.Option{
		sdkmcp.WithPermissions(sdkmcp.Permissions{Read: true, Write: true, Delete: true}),
		sdkmcp.WithGroups("money", "subscription_cancel", "subscriptions"),
	}, hotmartmcp.WithMoney(), hotmartmcp.WithSubscriptionCancel())
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	ctx := context.Background()

	mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
		Tool:      "hotmart_refund_sale",
		Arguments: map[string]any{"account": "sb", "transaction_code": "HP100"},
		Mutate: func() {
			salePrice.Store(5000)
		},
		VerifyNotExecuted: func() {
			if refundCalls.Load() != 0 {
				t.Fatalf("refund executed despite changed preview: %d", refundCalls.Load())
			}
		},
	})

	mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
		Tool:      "hotmart_cancel_subscription",
		Arguments: map[string]any{"account": "sb", "subscriber_code": "SUB1", "send_mail": true},
		Mutate: func() {
			subStatus.Store("DELAYED")
		},
		VerifyNotExecuted: func() {
			if cancelCalls.Load() != 0 {
				t.Fatalf("cancel executed despite changed preview: %d", cancelCalls.Load())
			}
		},
	})

	mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
		Tool:      "hotmart_change_subscription_due_day",
		Arguments: map[string]any{"account": "sb", "subscriber_code": "SUB1", "due_day": 20},
		Mutate: func() {
			subStatus.Store("ACTIVE")
		},
		VerifyNotExecuted: func() {
			if dueDayCalls.Load() != 0 {
				t.Fatalf("due_day change executed despite changed preview: %d", dueDayCalls.Load())
			}
		},
	})
}
