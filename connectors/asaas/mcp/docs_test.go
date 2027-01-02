package asaasmcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/asaas"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	"github.com/promovaweb/go-sdk/runtime/mcp/tooldocs"
)

// newPreviewFakeAsaasServer serves deterministic fictional Asaas JSON payloads
// so confirmation previews that look up customers, payments, balances, QR codes,
// or subscriptions render real, reproducible previews during doc verification.
func newPreviewFakeAsaasServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		p := r.URL.Path
		switch {
		case strings.HasSuffix(p, "/finance/balance"):
			_ = json.NewEncoder(w).Encode(map[string]any{"balance": 5000.00})
		case strings.Contains(p, "/customers/"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":                   "cus_000005401844",
				"name":                 "Maria Silva",
				"cpfCnpj":              "12345678909",
				"email":                "maria@example.com",
				"notificationDisabled": true,
			})
		case strings.Contains(p, "/payments/"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":          "pay_080225913252",
				"customer":    "cus_000005401844",
				"billingType": "PIX",
				"value":       150.00,
				"dueDate":     "2027-02-10",
				"status":      "PENDING",
				"description": "Consultoria mensal",
			})
		case strings.Contains(p, "/installments/"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":               "inst_000001234567",
				"customer":         "cus_000005401844",
				"billingType":      "BOLETO",
				"value":            600.00,
				"paymentValue":     100.00,
				"installmentCount": 6,
			})
		case strings.Contains(p, "/subscriptions/"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":          "sub_000001234567",
				"customer":    "cus_000005401844",
				"billingType": "PIX",
				"value":       199.00,
				"nextDueDate": "2027-02-05",
				"cycle":       "MONTHLY",
				"status":      "ACTIVE",
				"description": "Plano Mensal",
			})
		case strings.HasSuffix(p, "/pix/qrCodes/decode"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"payload":   "00020101021226830014br.gov.bcb.pix",
				"value":     80.00,
				"canBePaid": true,
				"receiver": map[string]any{
					"name":    "Fornecedor Exemplo Ltda",
					"cpfCnpj": "11222333000181",
					"ispb":    "60701190",
				},
			})
		case strings.HasSuffix(p, "/bill/simulate"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"fee":                 0.00,
				"minimumScheduleDate": "2027-02-10",
				"bankSlipInfo": map[string]any{
					"identificationField": "23793381286000000000300000000400184340000015000",
					"value":               150.00,
					"dueDate":             "2027-02-10",
					"beneficiaryName":     "Energia Exemplo S.A.",
					"beneficiaryCpfCnpj":  "11222333000181",
					"companyName":         "Energia Exemplo S.A.",
				},
			})
		case strings.HasSuffix(p, "/anticipations/simulate"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"value":    150.00,
				"fee":      7.50,
				"netValue": 142.50,
			})
		case strings.Contains(p, "/invoices/"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":                 "inv_000001234567",
				"customer":           "cus_000005401844",
				"payment":            "pay_080225913252",
				"value":              500.00,
				"effectiveDate":      "2027-02-15",
				"status":             "SCHEDULED",
				"serviceDescription": "Consultoria de software",
			})
		case strings.Contains(p, "/webhooks/"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":      "whk_000001234567",
				"name":    "ERP Principal",
				"url":     "https://example.com/webhooks/asaas",
				"enabled": true,
				"events":  []string{"PAYMENT_RECEIVED"},
			})
		case strings.Contains(p, "/paymentLinks/"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":          "lnk_000001234567",
				"name":        "Consultoria 1h",
				"billingType": "PIX",
				"chargeType":  "DETACHED",
				"value":       350.00,
				"active":      true,
			})
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "res_000001234567"})
		}
	}))
}

// previewSamples provides deterministic fictional inputs for every confirming
// tool in the Asaas MCP module.
func previewSamples() map[string]mcptest.PreviewSample {
	const acc = "sandbox"
	return map[string]mcptest.PreviewSample{
		"asaas_create_customer": {
			Account: acc,
			Arguments: map[string]any{
				"name":            "Maria Silva",
				"cpf_cnpj":        "12345678909",
				"email":           "maria@example.com",
				"notify_customer": false,
			},
		},
		"asaas_update_customer": {
			Account: acc,
			Arguments: map[string]any{
				"customer_id":  "cus_000005401844",
				"mobile_phone": "11988887777",
			},
		},
		"asaas_delete_customer": {
			Account:   acc,
			Arguments: map[string]any{"customer_id": "cus_000005401844"},
		},
		"asaas_restore_customer": {
			Account:   acc,
			Arguments: map[string]any{"customer_id": "cus_000005401844"},
		},
		"asaas_update_notifications": {
			Account: acc,
			Arguments: map[string]any{
				"customer_id":              "cus_000005401844",
				"notification_id":          "not_000001234567",
				"sms_enabled_for_customer": false,
			},
		},
		"asaas_create_payment": {
			Account: acc,
			Arguments: map[string]any{
				"customer_id":     "cus_000005401844",
				"billing_type":    "PIX",
				"value":           "150.00",
				"due_date":        "2027-02-10",
				"description":     "Consultoria mensal",
				"notify_customer": false,
			},
		},
		"asaas_update_payment": {
			Account: acc,
			Arguments: map[string]any{
				"payment_id": "pay_080225913252",
				"due_date":   "2027-02-20",
				"value":      "180.00",
			},
		},
		"asaas_delete_payment": {
			Account:   acc,
			Arguments: map[string]any{"payment_id": "pay_080225913252"},
		},
		"asaas_restore_payment": {
			Account:   acc,
			Arguments: map[string]any{"payment_id": "pay_080225913252"},
		},
		"asaas_capture_payment": {
			Account:   acc,
			Arguments: map[string]any{"payment_id": "pay_080225913252"},
		},
		"asaas_receive_payment_in_cash": {
			Account: acc,
			Arguments: map[string]any{
				"payment_id":      "pay_080225913252",
				"payment_date":    "2027-02-10",
				"value":           "150.00",
				"notify_customer": false,
			},
		},
		"asaas_undo_receive_in_cash": {
			Account:   acc,
			Arguments: map[string]any{"payment_id": "pay_080225913252"},
		},
		"asaas_update_card_pre_auth": {
			Account:   acc,
			Arguments: map[string]any{"days_to_expire": 5},
		},
		"asaas_create_transfer": {
			Account: acc,
			Arguments: map[string]any{
				"value":                "250.00",
				"operation_type":       "PIX",
				"pix_address_key":      "fornecedor@example.com",
				"pix_address_key_type": "EMAIL",
				"description":          "Pagamento fornecedor",
			},
		},
		"asaas_cancel_transfer": {
			Account:   acc,
			Arguments: map[string]any{"transfer_id": "trf_000001234567"},
		},
		"asaas_pay_pix_qr_code": {
			Account: acc,
			Arguments: map[string]any{
				"payload": "00020101021226830014br.gov.bcb.pix",
				"value":   "80.00",
			},
		},
		"asaas_pay_bill": {
			Account: acc,
			Arguments: map[string]any{
				"identification_field": "23793381286000000000300000000400184340000015000",
				"value":                "150.00",
				"description":          "Energia eletrica",
			},
		},
		"asaas_cancel_bill": {
			Account:   acc,
			Arguments: map[string]any{"bill_id": "bill_000001234567"},
		},
		"asaas_create_mobile_recharge": {
			Account: acc,
			Arguments: map[string]any{
				"phone_number": "11999990000",
				"value":        "20.00",
			},
		},
		"asaas_cancel_mobile_recharge": {
			Account:   acc,
			Arguments: map[string]any{"recharge_id": "rec_000001234567"},
		},
		"asaas_create_anticipation": {
			Account:   acc,
			Arguments: map[string]any{"payment_id": "pay_080225913252"},
		},
		"asaas_cancel_anticipation": {
			Account:   acc,
			Arguments: map[string]any{"anticipation_id": "ant_000001234567"},
		},
		"asaas_refund_payment": {
			Account: acc,
			Arguments: map[string]any{
				"payment_id":  "pay_080225913252",
				"value":       "50.00",
				"description": "Desconto acordado",
			},
		},
		"asaas_refund_installment": {
			Account: acc,
			Arguments: map[string]any{
				"installment_id": "inst_000001234567",
				"value":          "100.00",
			},
		},
		"asaas_create_invoice": {
			Account: acc,
			Arguments: map[string]any{
				"payment":                "pay_080225913252",
				"service_description":    "Consultoria de software",
				"observations":           "Referente a 02/2027",
				"value":                  "500.00",
				"effective_date":         "2027-02-15",
				"municipal_service_name": "Analise de sistemas",
			},
		},
		"asaas_update_invoice": {
			Account: acc,
			Arguments: map[string]any{
				"invoice_id":     "inv_000001234567",
				"effective_date": "2027-02-20",
			},
		},
		"asaas_authorize_invoice": {
			Account:   acc,
			Arguments: map[string]any{"invoice_id": "inv_000001234567"},
		},
		"asaas_cancel_invoice": {
			Account: acc,
			Arguments: map[string]any{
				"invoice_id":           "inv_000001234567",
				"cancel_only_on_asaas": false,
			},
		},
		"asaas_update_fiscal_preferences": {
			Account: acc,
			Arguments: map[string]any{
				"kind":    "national_portal",
				"enabled": true,
			},
		},
		"asaas_create_webhook": {
			Account: acc,
			Arguments: map[string]any{
				"name":   "ERP Principal",
				"url":    "https://example.com/webhooks/asaas",
				"email":  "alertas@example.com",
				"events": []any{"PAYMENT_RECEIVED"},
			},
		},
		"asaas_update_webhook": {
			Account: acc,
			Arguments: map[string]any{
				"webhook_id": "whk_000001234567",
				"enabled":    true,
			},
		},
		"asaas_remove_webhook_backoff": {
			Account:   acc,
			Arguments: map[string]any{"webhook_id": "whk_000001234567"},
		},
		"asaas_delete_webhook": {
			Account:   acc,
			Arguments: map[string]any{"webhook_id": "whk_000001234567"},
		},
		"asaas_cancel_dunning": {
			Account:   acc,
			Arguments: map[string]any{"dunning_id": "dun_000001234567"},
		},
		"asaas_create_credit_bureau_report": {
			Account:   acc,
			Arguments: map[string]any{"cpf_cnpj": "11222333000181"},
		},
		"asaas_sandbox_simulate": {
			Account: acc,
			Arguments: map[string]any{
				"action":     "confirm_payment",
				"payment_id": "pay_080225913252",
			},
		},
		"asaas_create_pix_key": {
			Account:   acc,
			Arguments: map[string]any{"type": "EVP"},
		},
		"asaas_create_pix_qr_code": {
			Account: acc,
			Arguments: map[string]any{
				"address_key": "pix@example.com",
				"value":       "80.00",
				"description": "Venda balcao",
			},
		},
		"asaas_delete_pix_resource": {
			Account: acc,
			Arguments: map[string]any{
				"kind": "static_qr",
				"id":   "qr_000001234567",
			},
		},
		"asaas_manage_pix_automatic": {
			Account: acc,
			Arguments: map[string]any{
				"action":      "create_authorization",
				"customer_id": "cus_000005401844",
				"contract_id": "CTR-2027-001",
				"frequency":   "MONTHLY",
				"start_date":  "2027-02-01",
				"value":       "99.90",
			},
		},
		"asaas_cancel_pix_recurring": {
			Account:   acc,
			Arguments: map[string]any{"recurring_id": "recpix_000001234567"},
		},
		"asaas_update_anticipation_config": {
			Account:   acc,
			Arguments: map[string]any{"credit_card_automatic_enabled": false},
		},
		"asaas_create_installment": {
			Account: acc,
			Arguments: map[string]any{
				"customer_id":       "cus_000005401844",
				"installment_count": 6,
				"billing_type":      "BOLETO",
				"value":             "100.00",
				"due_date":          "2027-02-10",
				"description":       "Curso parcelado",
			},
		},
		"asaas_delete_installment": {
			Account: acc,
			Arguments: map[string]any{
				"installment_id": "inst_000001234567",
				"payments_only":  true,
			},
		},
		"asaas_create_subscription": {
			Account: acc,
			Arguments: map[string]any{
				"customer_id":   "cus_000005401844",
				"billing_type":  "PIX",
				"value":         "199.00",
				"next_due_date": "2027-02-05",
				"cycle":         "MONTHLY",
				"description":   "Plano Mensal",
			},
		},
		"asaas_update_subscription": {
			Account: acc,
			Arguments: map[string]any{
				"subscription_id": "sub_000001234567",
				"status":          "INACTIVE",
			},
		},
		"asaas_delete_subscription": {
			Account:   acc,
			Arguments: map[string]any{"subscription_id": "sub_000001234567"},
		},
		"asaas_save_subscription_invoice_settings": {
			Account: acc,
			Arguments: map[string]any{
				"subscription_id":        "sub_000001234567",
				"mode":                   "create",
				"municipal_service_name": "Analise de sistemas",
				"effective_date_period":  "ON_PAYMENT_CONFIRMATION",
				"received_only":          true,
			},
		},
		"asaas_delete_subscription_invoice_settings": {
			Account:   acc,
			Arguments: map[string]any{"subscription_id": "sub_000001234567"},
		},
		"asaas_create_payment_link": {
			Account: acc,
			Arguments: map[string]any{
				"name":         "Consultoria 1h",
				"billing_type": "PIX",
				"charge_type":  "DETACHED",
				"value":        "350.00",
			},
		},
		"asaas_update_payment_link": {
			Account: acc,
			Arguments: map[string]any{
				"payment_link_id": "lnk_000001234567",
				"active":          false,
			},
		},
		"asaas_delete_payment_link": {
			Account:   acc,
			Arguments: map[string]any{"payment_link_id": "lnk_000001234567"},
		},
		"asaas_restore_payment_link": {
			Account:   acc,
			Arguments: map[string]any{"payment_link_id": "lnk_000001234567"},
		},
		"asaas_create_checkout": {
			Account: acc,
			Arguments: map[string]any{
				"item_name":   "Curso de Go",
				"value":       "299.00",
				"quantity":    1,
				"success_url": "https://example.com/obrigado",
				"cancel_url":  "https://example.com/cancelado",
				"expired_url": "https://example.com/expirado",
			},
		},
		"asaas_cancel_checkout": {
			Account:   acc,
			Arguments: map[string]any{"checkout_id": "chk_000001234567"},
		},
	}
}

// TestToolDocsUpToDate verifies that mcp/docs/tools.md, mcp/docs/tools.json,
// and every real confirmation_example in mcp/docs/tools.pt.json match the live
// Asaas MCP module (including isolated money_out tools). Set UPDATE_TOOL_DOCS=1
// to record live previews and regenerate the reference files.
func TestToolDocsUpToDate(t *testing.T) {
	t.Parallel()

	srv := newPreviewFakeAsaasServer(t)
	defer srv.Close()

	reg := NewAccountRegistry()
	if err := reg.Register("local", Account{
		Alias:       "sandbox",
		Label:       "Sandbox",
		Environment: asaas.Sandbox,
		APIKey:      asaas.NewSecret("$aact_hmlg_preview_test"),
		BaseURL:     srv.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	mod := Module(reg, WithMoneyOut(), WithWebhookHosts("example.com"))
	previews, err := mcptest.RecordPreviews(context.Background(), mod, previewSamples(), nil)
	if err != nil {
		t.Fatalf("mcptest.RecordPreviews: %v", err)
	}

	cfg := tooldocs.Config{
		Version:          "0.2.1",
		Title:            "Ferramentas do servidor MCP do Asaas",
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
