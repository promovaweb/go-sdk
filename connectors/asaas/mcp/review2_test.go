package asaasmcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/asaas"
	asaasmcp "github.com/promovaweb/go-sdk/connectors/asaas/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

// TestAllWriteAndDeletePreviewsDisplayEverySchemaArgument reads the JSON
// InputSchema of EVERY write or delete tool in the module, fills every property
// (except "account") with a distinct valid value (one round per action/mode/kind
// variant when applicable), and asserts that EVERY supplied value appears in the
// confirmation preview. It also verifies that unused arguments for a chosen
// action/mode/kind are rejected rather than silently ignored.
func TestAllWriteAndDeletePreviewsDisplayEverySchemaArgument(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		p := strings.TrimSuffix(r.URL.Path, "/")
		switch {
		case p == "/v3/finance/balance":
			_, _ = w.Write([]byte(`{"balance":9999.00}`))
		case strings.HasPrefix(p, "/v3/customers/"):
			_, _ = w.Write([]byte(`{"id":"cus_1","name":"Cliente Real API","cpfCnpj":"12345678909","notificationDisabled":true}`))
		case strings.HasPrefix(p, "/v3/payments/"):
			_, _ = w.Write([]byte(`{"id":"pay_1","customer":"cus_1","status":"PENDING","billingType":"BOLETO","value":10.00,"dueDate":"2027-01-01"}`))
		case strings.HasPrefix(p, "/v3/lean/payments/"):
			_, _ = w.Write([]byte(`{"id":"pay_1","customerId":"cus_1","status":"PENDING","billingType":"BOLETO","value":10.00,"dueDate":"2027-01-01"}`))
		case strings.HasPrefix(p, "/v3/installments/"):
			_, _ = w.Write([]byte(`{"id":"inst_1","customer":"cus_1","value":300.00}`))
		case strings.HasPrefix(p, "/v3/subscriptions/"):
			_, _ = w.Write([]byte(`{"id":"sub_1","customer":"cus_1","status":"INACTIVE","billingType":"BOLETO","cycle":"YEARLY","value":99.00,"nextDueDate":"2027-01-01"}`))
		case strings.HasPrefix(p, "/v3/paymentLinks/"):
			_, _ = w.Write([]byte(`{"id":"pl_1","name":"Link Original","active":false}`))
		case strings.HasPrefix(p, "/v3/pix/addressKeys/"):
			_, _ = w.Write([]byte(`{"id":"key_1","type":"EVP","key":"chave-real-123"}`))
		case strings.HasPrefix(p, "/v3/pix/transactions/recurrings/"):
			_, _ = w.Write([]byte(`{"id":"rec_1","value":45.00,"status":"ACTIVE"}`))
		case strings.HasPrefix(p, "/v3/pix/transactions/"):
			_, _ = w.Write([]byte(`{"id":"ptx_1","value":55.00,"status":"SCHEDULED"}`))
		case p == "/v3/pix/qrCodes/decode":
			_, _ = w.Write([]byte(`{"payload":"000201","pixKey":"dest@pix.com","receiver":{"name":"Recebedor Real","cpfCnpj":"12345678909"}}`))
		case strings.HasPrefix(p, "/v3/pix/automatic/authorizations/"):
			_, _ = w.Write([]byte(`{"id":"auth_1","contractId":"CTR-REAL","status":"ACTIVE"}`))
		case strings.HasPrefix(p, "/v3/pix/automatic/paymentInstructions/"):
			_, _ = w.Write([]byte(`{"id":"pi_1","paymentId":"pay_auto_1","status":"FAILED"}`))
		case strings.HasPrefix(p, "/v3/transfers/"):
			_, _ = w.Write([]byte(`{"id":"tr_1","value":120.00,"status":"PENDING"}`))
		case strings.HasPrefix(p, "/v3/bill/"):
			_, _ = w.Write([]byte(`{"id":"bill_1","value":80.00,"status":"PENDING"}`))
		case strings.HasPrefix(p, "/v3/mobilePhoneRecharges/"):
			_, _ = w.Write([]byte(`{"id":"rec_1","value":30.00,"status":"PENDING"}`))
		case p == "/v3/anticipations/simulate":
			_, _ = w.Write([]byte(`{"value":100.00,"netValue":95.00,"fee":5.00}`))
		case strings.HasPrefix(p, "/v3/anticipations/"):
			_, _ = w.Write([]byte(`{"id":"ant_1","value":100.00,"status":"PENDING"}`))
		case strings.HasPrefix(p, "/v3/invoices/"):
			_, _ = w.Write([]byte(`{"id":"inv_1","value":200.00,"status":"SCHEDULED"}`))
		case strings.HasPrefix(p, "/v3/webhooks/"):
			_, _ = w.Write([]byte(`{"id":"wh_1","name":"Hook Original","url":"https://example.com/old","enabled":true,"interrupted":false,"hasAuthToken":false}`))
		case strings.HasPrefix(p, "/v3/paymentDunnings/"):
			_, _ = w.Write([]byte(`{"id":"dun_1","payment":"pay_1","status":"PENDING"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	reg := asaasmcp.NewAccountRegistry()
	if err := reg.Register("u1", newTestAccount("sb", "Sandbox", asaas.Sandbox, ts)); err != nil {
		t.Fatalf("Register: %v", err)
	}
	mod := asaasmcp.Module(reg, asaasmcp.WithMoneyOut(), asaasmcp.WithWebhookHosts("example.com"))
	ctx := context.Background()

	type variant struct {
		name      string
		args      map[string]any
		expect    map[string]string // prop -> substring expected in preview
		skipProps map[string]string // prop -> explicit reason why omitted in this variant
	}

	variantsByTool := map[string][]variant{
		"create_customer": {{
			name: "all",
			args: map[string]any{
				"name": "Joao Teste", "cpf_cnpj": "12345678909", "email": "joao@ex.com",
				"phone": "1133334444", "mobile_phone": "11999998888",
				"external_reference": "ext-cust-1", "observations": "Obs livre", "notify_customer": true,
			},
			expect: map[string]string{
				"name": "Joao Teste", "cpf_cnpj": "12345678909", "email": "joao@ex.com",
				"phone": "1133334444", "mobile_phone": "11999998888",
				"external_reference": "ext-cust-1", "observations": "Obs livre", "notify_customer": "true",
			},
		}},
		"update_customer": {{
			name: "all",
			args: map[string]any{
				"customer_id": "cus_1", "name": "Novo Nome", "cpf_cnpj": "98765432100", "email": "novo@ex.com",
				"phone": "1122223333", "mobile_phone": "11988887777",
				"external_reference": "ext-2", "observations": "Obs 2", "notify_customer": true,
			},
			expect: map[string]string{
				"customer_id": "cus_1", "name": "Novo Nome", "cpf_cnpj": "98765432100", "email": "novo@ex.com",
				"phone": "1122223333", "mobile_phone": "11988887777",
				"external_reference": "ext-2", "observations": "Obs 2", "notify_customer": "true",
			},
		}},
		"delete_customer":  {{name: "all", args: map[string]any{"customer_id": "cus_1"}, expect: map[string]string{"customer_id": "Cliente Real API"}}},
		"restore_customer": {{name: "all", args: map[string]any{"customer_id": "cus_1"}, expect: map[string]string{"customer_id": "Cliente Real API"}}},
		"update_notifications": {{
			name: "all",
			args: map[string]any{
				"customer_id": "cus_1", "notification_id": "not_7", "batch": true,
				"enabled": true, "email_enabled_for_customer": true, "sms_enabled_for_customer": false, "whatsapp_enabled_for_customer": true,
			},
			expect: map[string]string{
				"customer_id": "Cliente Real API", "notification_id": "not_7", "batch": "Batch: true",
				"enabled": "Enabled: true", "email_enabled_for_customer": "Email to customer: true",
				"sms_enabled_for_customer": "SMS to customer: false", "whatsapp_enabled_for_customer": "WhatsApp to customer: true",
			},
		}},
		"create_payment": {{
			name: "all",
			args: map[string]any{
				"customer_id": "cus_1", "billing_type": "PIX", "value": "150.00", "due_date": "2027-02-10",
				"description": "Plano Pro", "external_reference": "inv-99", "notify_customer": true, "lean": true,
			},
			expect: map[string]string{
				"customer_id": "Cliente Real API", "billing_type": "PIX", "value": "150.00", "due_date": "2027-02-10",
				"description": "Plano Pro", "external_reference": "inv-99", "notify_customer": "Notify customer:", "lean": "Endpoint: lean",
			},
		}},
		"update_payment": {{
			name: "all",
			args: map[string]any{
				"payment_id": "pay_1", "billing_type": "PIX", "value": "250.00", "due_date": "2027-02-15",
				"description": "Nova Desc", "external_reference": "ext-pay-2", "notify_customer": true, "lean": true,
			},
			expect: map[string]string{
				"payment_id": "pay_1", "billing_type": "PIX", "value": "250.00", "due_date": "2027-02-15",
				"description": "Nova Desc", "external_reference": "ext-pay-2", "notify_customer": "Notify customer:", "lean": "Endpoint: lean",
			},
		}},
		"delete_payment":  {{name: "all", args: map[string]any{"payment_id": "pay_1", "lean": true}, expect: map[string]string{"payment_id": "pay_1", "lean": "Lean: true"}}},
		"restore_payment": {{name: "all", args: map[string]any{"payment_id": "pay_1", "lean": true}, expect: map[string]string{"payment_id": "pay_1", "lean": "Lean: true"}}},
		"capture_payment": {{name: "all", args: map[string]any{"payment_id": "pay_1", "lean": true}, expect: map[string]string{"payment_id": "pay_1", "lean": "Lean: true"}}},
		"receive_payment_in_cash": {{
			name:   "all",
			args:   map[string]any{"payment_id": "pay_1", "payment_date": "2027-01-12", "value": "95.00", "notify_customer": true, "lean": true},
			expect: map[string]string{"payment_id": "pay_1", "payment_date": "2027-01-12", "value": "95.00", "notify_customer": "Notify customer: true", "lean": "Lean: true"},
		}},
		"undo_receive_in_cash": {{name: "all", args: map[string]any{"payment_id": "pay_1", "lean": true}, expect: map[string]string{"payment_id": "pay_1", "lean": "Lean: true"}}},
		"update_card_pre_auth": {{name: "all", args: map[string]any{"days_to_expire": 14}, expect: map[string]string{"days_to_expire": "14"}}},
		"create_installment": {{
			name:   "all",
			args:   map[string]any{"customer_id": "cus_1", "installment_count": 4, "billing_type": "PIX", "value": "125.00", "due_date": "2027-02-01", "description": "Parcelado"},
			expect: map[string]string{"customer_id": "Cliente Real API", "installment_count": "4 x", "billing_type": "PIX", "value": "125.00", "due_date": "2027-02-01", "description": "Parcelado"},
		}},
		"delete_installment": {{name: "all", args: map[string]any{"installment_id": "inst_1", "payments_only": true}, expect: map[string]string{"installment_id": "inst_1", "payments_only": "Payments only: true"}}},
		"create_subscription": {{
			name:   "all",
			args:   map[string]any{"customer_id": "cus_1", "billing_type": "PIX", "value": "99.90", "next_due_date": "2027-02-05", "cycle": "MONTHLY", "description": "Assinatura", "external_reference": "sub-ext"},
			expect: map[string]string{"customer_id": "Cliente Real API", "billing_type": "PIX", "value": "99.90", "next_due_date": "2027-02-05", "cycle": "MONTHLY", "description": "Assinatura", "external_reference": "sub-ext"},
		}},
		"update_subscription": {{
			name:   "all",
			args:   map[string]any{"subscription_id": "sub_1", "billing_type": "PIX", "status": "ACTIVE", "next_due_date": "2027-03-01", "cycle": "MONTHLY", "description": "Nova Sub", "external_reference": "sub-ext-2", "update_pending_payments": true},
			expect: map[string]string{"subscription_id": "sub_1", "billing_type": "PIX", "status": "ACTIVE", "next_due_date": "2027-03-01", "cycle": "MONTHLY", "description": "Nova Sub", "external_reference": "sub-ext-2", "update_pending_payments": "Update pending payments: true"},
		}},
		"delete_subscription": {{name: "all", args: map[string]any{"subscription_id": "sub_1"}, expect: map[string]string{"subscription_id": "sub_1"}}},
		"save_subscription_invoice_settings": {
			{
				name:   "create",
				args:   map[string]any{"subscription_id": "sub_1", "mode": "create", "municipal_service_id": "ms1", "municipal_service_code": "1.05", "municipal_service_name": "TI", "effective_date_period": "ON_PAYMENT_CONFIRMATION", "observations": "NF Obs", "received_only": true},
				expect: map[string]string{"subscription_id": "sub_1", "mode": "create", "municipal_service_id": "ms1", "municipal_service_code": "1.05", "municipal_service_name": "TI", "effective_date_period": "ON_PAYMENT_CONFIRMATION", "observations": "NF Obs", "received_only": "Received only: true"},
			},
			{
				name:      "update",
				args:      map[string]any{"subscription_id": "sub_1", "mode": "update", "effective_date_period": "ON_PAYMENT_CONFIRMATION", "observations": "NF Obs 2", "received_only": false},
				expect:    map[string]string{"subscription_id": "sub_1", "mode": "update", "effective_date_period": "ON_PAYMENT_CONFIRMATION", "observations": "NF Obs 2", "received_only": "Received only: false"},
				skipProps: map[string]string{"municipal_service_id": "create-only", "municipal_service_code": "create-only", "municipal_service_name": "create-only"},
			},
		},
		"delete_subscription_invoice_settings": {{name: "all", args: map[string]any{"subscription_id": "sub_1"}, expect: map[string]string{"subscription_id": "sub_1"}}},
		"create_payment_link": {{
			name:   "all",
			args:   map[string]any{"name": "Link VIP", "billing_type": "PIX", "charge_type": "DETACHED", "value": "89.00", "description": "Desc Link", "notification_enabled": true},
			expect: map[string]string{"name": "Link VIP", "billing_type": "PIX", "charge_type": "DETACHED", "value": "89.00", "description": "Desc Link", "notification_enabled": "Notification enabled: true"},
		}},
		"update_payment_link": {
			{
				name:      "fields",
				args:      map[string]any{"payment_link_id": "pl_1", "name": "Link 2", "description": "Desc 2", "value": "75.00", "active": true},
				expect:    map[string]string{"payment_link_id": "pl_1", "name": "Link 2", "description": "Desc 2", "value": "75.00", "active": "Active: false -> true"},
				skipProps: map[string]string{"main_image_id": "mutually exclusive with link field update"},
			},
			{
				name:      "main_image",
				args:      map[string]any{"payment_link_id": "pl_1", "main_image_id": "img_9"},
				expect:    map[string]string{"payment_link_id": "pl_1", "main_image_id": "img_9"},
				skipProps: map[string]string{"name": "unused in set_main_image", "description": "unused", "value": "unused", "active": "unused"},
			},
		},
		"delete_payment_link":  {{name: "all", args: map[string]any{"payment_link_id": "pl_1", "image_id": "img_1"}, expect: map[string]string{"payment_link_id": "pl_1", "image_id": "img_1"}}},
		"restore_payment_link": {{name: "all", args: map[string]any{"payment_link_id": "pl_1"}, expect: map[string]string{"payment_link_id": "pl_1"}}},
		"create_checkout": {{
			name:   "all",
			args:   map[string]any{"item_name": "Curso Go", "value": "199.00", "quantity": 2, "billing_type": "PIX", "charge_type": "DETACHED", "success_url": "https://example.com/ok", "cancel_url": "https://example.com/cancel", "expired_url": "https://example.com/exp"},
			expect: map[string]string{"item_name": "Curso Go", "value": "199.00", "quantity": "qty 2", "billing_type": "PIX", "charge_type": "DETACHED", "success_url": "https://example.com/ok", "cancel_url": "https://example.com/cancel", "expired_url": "https://example.com/exp"},
		}},
		"cancel_checkout": {{name: "all", args: map[string]any{"checkout_id": "chk_1"}, expect: map[string]string{"checkout_id": "chk_1"}}},
		"create_pix_key":  {{name: "all", args: map[string]any{"type": "EVP"}, expect: map[string]string{"type": "EVP"}}},
		"create_pix_qr_code": {{
			name:   "all",
			args:   map[string]any{"address_key": "chave-pix-1", "value": "42.00", "description": "QR Desc", "external_reference": "qr-ext"},
			expect: map[string]string{"address_key": "chave-pix-1", "value": "42.00", "description": "QR Desc", "external_reference": "qr-ext"},
		}},
		"delete_pix_resource": {{name: "key", args: map[string]any{"kind": "key", "id": "key_1"}, expect: map[string]string{"kind": "Delete Pix key", "id": "chave-real-123"}}},
		"manage_pix_automatic": {
			{
				name:      "create_authorization",
				args:      map[string]any{"action": "create_authorization", "customer_id": "cus_1", "contract_id": "CTR-88", "frequency": "MONTHLY", "start_date": "2027-02-01", "value": "70.00"},
				expect:    map[string]string{"action": "create_authorization", "customer_id": "Cliente Real API", "contract_id": "CTR-88", "frequency": "MONTHLY", "start_date": "2027-02-01", "value": "70.00"},
				skipProps: map[string]string{"id": "not used by create_authorization", "due_date": "not used by create_authorization"},
			},
			{
				name:      "cancel_authorization",
				args:      map[string]any{"action": "cancel_authorization", "id": "auth_1"},
				expect:    map[string]string{"action": "cancel_authorization", "id": "CTR-REAL"},
				skipProps: map[string]string{"customer_id": "unused", "contract_id": "unused", "frequency": "unused", "start_date": "unused", "due_date": "unused", "value": "unused"},
			},
			{
				name:      "retry_instruction",
				args:      map[string]any{"action": "retry_instruction", "id": "pi_1", "due_date": "2027-02-12"},
				expect:    map[string]string{"action": "retry_instruction", "id": "pay_auto_1", "due_date": "2027-02-12"},
				skipProps: map[string]string{"customer_id": "unused", "contract_id": "unused", "frequency": "unused", "start_date": "unused", "value": "unused"},
			},
		},
		"cancel_pix_recurring": {
			{name: "recurring", args: map[string]any{"recurring_id": "rec_1"}, expect: map[string]string{"recurring_id": "rec_1"}, skipProps: map[string]string{"item_id": "mutually exclusive"}},
			{name: "item", args: map[string]any{"item_id": "item_1"}, expect: map[string]string{"item_id": "item_1"}, skipProps: map[string]string{"recurring_id": "mutually exclusive"}},
		},
		"update_anticipation_config": {{name: "all", args: map[string]any{"credit_card_automatic_enabled": true}, expect: map[string]string{"credit_card_automatic_enabled": "true"}}},
		"create_invoice": {{
			name:   "all",
			args:   map[string]any{"payment": "pay_1", "installment": "inst_1", "customer": "cus_1", "service_description": "Servico TI", "observations": "Obs NF", "value": "300.00", "effective_date": "2027-02-01", "municipal_service_name": "Desenvolvimento", "municipal_service_code": "1.01"},
			expect: map[string]string{"payment": "pay_1", "installment": "inst_1", "customer": "Cliente Real API", "service_description": "Servico TI", "observations": "Obs NF", "value": "300.00", "effective_date": "2027-02-01", "municipal_service_name": "Desenvolvimento", "municipal_service_code": "1.01"},
		}},
		"update_invoice": {{
			name:   "all",
			args:   map[string]any{"invoice_id": "inv_1", "service_description": "Desc Up", "observations": "Obs Up", "value": "310.00", "effective_date": "2027-02-09"},
			expect: map[string]string{"invoice_id": "inv_1", "service_description": "Desc Up", "observations": "Obs Up", "value": "310.00", "effective_date": "2027-02-09"},
		}},
		"authorize_invoice": {{name: "all", args: map[string]any{"invoice_id": "inv_1"}, expect: map[string]string{"invoice_id": "inv_1"}}},
		"cancel_invoice":    {{name: "all", args: map[string]any{"invoice_id": "inv_1", "cancel_only_on_asaas": true}, expect: map[string]string{"invoice_id": "inv_1", "cancel_only_on_asaas": "Cancel only on Asaas: true"}}},
		"update_fiscal_preferences": {
			{name: "national_portal", args: map[string]any{"kind": "national_portal", "enabled": true}, expect: map[string]string{"kind": "national_portal", "enabled": "Enabled: true"}, skipProps: map[string]string{"default_extra_observations": "preferences-only"}},
			{name: "preferences", args: map[string]any{"kind": "preferences", "default_extra_observations": "Obs Padrao"}, expect: map[string]string{"kind": "preferences", "default_extra_observations": "Obs Padrao"}, skipProps: map[string]string{"enabled": "national_portal-only"}},
		},
		"create_webhook": {{
			name:   "all",
			args:   map[string]any{"name": "Meu Hook", "url": "https://example.com/wh", "email": "dev@ex.com", "enabled": false, "send_type": "NON_SEQUENTIALLY", "events": []any{"PAYMENT_RECEIVED", "PAYMENT_OVERDUE"}},
			expect: map[string]string{"name": "Meu Hook", "url": "https://example.com/wh", "email": "dev@ex.com", "enabled": "Enabled: false", "send_type": "NON_SEQUENTIALLY", "events": "PAYMENT_RECEIVED, PAYMENT_OVERDUE"},
		}},
		"update_webhook": {{
			name:   "all",
			args:   map[string]any{"webhook_id": "wh_1", "name": "Hook 2", "url": "https://example.com/wh2", "enabled": false, "interrupted": true, "events": []any{"PAYMENT_CREATED"}},
			expect: map[string]string{"webhook_id": "wh_1", "name": "Hook 2", "url": "https://example.com/wh2", "enabled": "Enabled: true -> false", "interrupted": "Interrupted: false -> true", "events": "PAYMENT_CREATED"},
		}},
		"remove_webhook_backoff": {{name: "all", args: map[string]any{"webhook_id": "wh_1"}, expect: map[string]string{"webhook_id": "wh_1"}}},
		"delete_webhook":         {{name: "all", args: map[string]any{"webhook_id": "wh_1"}, expect: map[string]string{"webhook_id": "wh_1"}}},
		"cancel_dunning":         {{name: "all", args: map[string]any{"dunning_id": "dun_1"}, expect: map[string]string{"dunning_id": "dun_1"}}},
		"create_credit_bureau_report": {{
			name:   "all",
			args:   map[string]any{"customer_id": "cus_1", "cpf_cnpj": "12345678909"},
			expect: map[string]string{"customer_id": "Cliente Real API", "cpf_cnpj": "12345678909"},
		}},
		"sandbox_simulate": {{
			name:   "confirm_payment",
			args:   map[string]any{"action": "confirm_payment", "payment_id": "pay_1"},
			expect: map[string]string{"action": "confirm_payment", "payment_id": "pay_1"},
		}},
		"create_transfer": {
			{
				name:      "pix",
				args:      map[string]any{"value": "200.00", "operation_type": "PIX", "pix_address_key": "pix@ex.com", "pix_address_key_type": "EMAIL", "schedule_date": "2027-02-01", "description": "Pagto", "external_reference": "tr-ext"},
				expect:    map[string]string{"value": "200.00", "operation_type": "PIX", "pix_address_key": "pix@ex.com", "pix_address_key_type": "EMAIL", "schedule_date": "2027-02-01", "description": "Pagto", "external_reference": "tr-ext"},
				skipProps: map[string]string{"bank_code": "bank-only", "owner_name": "bank-only", "owner_cpf_cnpj": "bank-only", "agency": "bank-only", "bank_account": "bank-only", "bank_account_digit": "bank-only", "bank_account_type": "bank-only"},
			},
			{
				name:      "bank",
				args:      map[string]any{"value": "300.00", "operation_type": "TED", "bank_code": "001", "owner_name": "Carlos", "owner_cpf_cnpj": "12345678909", "agency": "0001", "bank_account": "12345", "bank_account_digit": "6", "bank_account_type": "CONTA_CORRENTE", "schedule_date": "2027-02-02", "description": "TED", "external_reference": "tr-2"},
				expect:    map[string]string{"value": "300.00", "operation_type": "TED", "bank_code": "001", "owner_name": "Carlos", "owner_cpf_cnpj": "***.456.789-**", "agency": "0001", "bank_account": "12345", "bank_account_digit": "6", "bank_account_type": "TED", "schedule_date": "2027-02-02", "description": "TED", "external_reference": "tr-2"},
				skipProps: map[string]string{"pix_address_key": "pix-only", "pix_address_key_type": "pix-only"},
			},
		},
		"cancel_transfer": {{name: "all", args: map[string]any{"transfer_id": "tr_1"}, expect: map[string]string{"transfer_id": "tr_1"}}},
		"pay_pix_qr_code": {{
			name:   "all",
			args:   map[string]any{"payload": "000201", "value": "55.00", "description": "Cafe", "schedule_date": "2027-02-03"},
			expect: map[string]string{"payload": "Recebedor Real", "value": "55.00", "description": "Cafe", "schedule_date": "2027-02-03"},
		}},
		"pay_bill": {{
			name:   "all",
			args:   map[string]any{"identification_field": "23793381286008301352856000063307789840000010000", "value": "100.00", "schedule_date": "2027-02-04", "description": "Luz", "external_reference": "bill-ext"},
			expect: map[string]string{"identification_field": "23793381286008301352856000063307789840000010000", "value": "100.00", "schedule_date": "2027-02-04", "description": "Luz", "external_reference": "bill-ext"},
		}},
		"cancel_bill":            {{name: "all", args: map[string]any{"bill_id": "bill_1"}, expect: map[string]string{"bill_id": "bill_1"}}},
		"create_mobile_recharge": {{name: "all", args: map[string]any{"phone_number": "11999998888", "value": "30.00"}, expect: map[string]string{"phone_number": "11999998888", "value": "30.00"}}},
		"cancel_mobile_recharge": {{name: "all", args: map[string]any{"recharge_id": "rec_1"}, expect: map[string]string{"recharge_id": "rec_1"}}},
		"create_anticipation": {
			{name: "payment", args: map[string]any{"payment_id": "pay_1"}, expect: map[string]string{"payment_id": "pay_1"}, skipProps: map[string]string{"installment_id": "mutually exclusive"}},
			{name: "installment", args: map[string]any{"installment_id": "inst_1"}, expect: map[string]string{"installment_id": "inst_1"}, skipProps: map[string]string{"payment_id": "mutually exclusive"}},
		},
		"cancel_anticipation": {{name: "all", args: map[string]any{"anticipation_id": "ant_1"}, expect: map[string]string{"anticipation_id": "ant_1"}}},
		"refund_payment": {{
			name:   "all",
			args:   map[string]any{"payment_id": "pay_1", "value": "5.00", "description": "Estorno parcial", "bank_slip": true, "lean": true},
			expect: map[string]string{"payment_id": "pay_1", "value": "5.00", "description": "Estorno parcial", "bank_slip": "Bank slip: true", "lean": "Lean: true"},
		}},
		"refund_installment": {{
			name:   "all",
			args:   map[string]any{"installment_id": "inst_1", "value": "50.00"},
			expect: map[string]string{"installment_id": "inst_1", "value": "50.00"},
		}},
	}

	for _, tl := range mod.Tools {
		if tl.Permission == sdkmcp.PermissionRead {
			continue
		}
		if tl.Preview == nil {
			t.Fatalf("write/delete tool %q must define Preview", tl.Name)
		}
		var schema struct {
			Properties map[string]any `json:"properties"`
		}
		if err := json.Unmarshal(tl.InputSchema, &schema); err != nil {
			t.Fatalf("unmarshal schema for %q: %v", tl.Name, err)
		}
		variants, ok := variantsByTool[tl.Name]
		if !ok {
			t.Fatalf("missing preview coverage variants for write/delete tool %q", tl.Name)
		}
		for _, v := range variants {
			for prop := range schema.Properties {
				if prop == "account" {
					continue
				}
				if _, skipped := v.skipProps[prop]; skipped {
					continue
				}
				if _, hasArg := v.args[prop]; !hasArg {
					t.Errorf("%s/%s: schema property %q not supplied in test args", tl.Name, v.name, prop)
				}
				if _, hasExp := v.expect[prop]; !hasExp {
					t.Errorf("%s/%s: schema property %q missing expected preview match", tl.Name, v.name, prop)
				}
			}
			prev, err := tl.Preview(ctx, sdkmcp.ToolCall{
				Tool:      "asaas_" + tl.Name,
				Account:   "sb",
				Identity:  auth.Identity{Subject: "u1"},
				Arguments: v.args,
			})
			if err != nil {
				t.Fatalf("%s/%s: Preview returned error: %v", tl.Name, v.name, err)
			}
			if !strings.Contains(prev.Summary, "Environment: sandbox") {
				t.Errorf("%s/%s: preview missing environment:\n%s", tl.Name, v.name, prev.Summary)
			}
			for prop, want := range v.expect {
				if !strings.Contains(prev.Summary, want) {
					t.Errorf("%s/%s: preview missing %q for property %q:\n%s", tl.Name, v.name, want, prop, prev.Summary)
				}
			}
		}
	}

	// Verify unused arguments for multi-action tools are rejected (not silently ignored).
	rejectCases := []struct {
		tool string
		args map[string]any
	}{
		{"manage_pix_automatic", map[string]any{"action": "create_authorization", "id": "unused", "customer_id": "cus_1", "contract_id": "c1", "frequency": "MONTHLY", "start_date": "2027-01-20"}},
		{"manage_pix_automatic", map[string]any{"action": "cancel_authorization", "id": "auth_1", "value": "10.00"}},
		{"manage_pix_automatic", map[string]any{"action": "retry_instruction", "id": "pi_1", "due_date": "2027-01-20", "customer_id": "cus_1"}},
		{"update_fiscal_preferences", map[string]any{"kind": "national_portal", "enabled": true, "default_extra_observations": "unused"}},
		{"update_fiscal_preferences", map[string]any{"kind": "preferences", "enabled": true}},
		{"save_subscription_invoice_settings", map[string]any{"subscription_id": "sub_1", "mode": "update", "effective_date_period": "ON", "municipal_service_id": "unused"}},
		{"update_payment_link", map[string]any{"payment_link_id": "pl_1", "main_image_id": "img_1", "name": "unused"}},
		{"cancel_pix_recurring", map[string]any{"recurring_id": "rec_1", "item_id": "item_1"}},
	}
	byName := make(map[string]sdkmcp.Tool, len(mod.Tools))
	for _, tl := range mod.Tools {
		byName[tl.Name] = tl
	}
	for _, rc := range rejectCases {
		if _, err := byName[rc.tool].Preview(ctx, sdkmcp.ToolCall{
			Tool:      "asaas_" + rc.tool,
			Account:   "sb",
			Identity:  auth.Identity{Subject: "u1"},
			Arguments: rc.args,
		}); err == nil {
			t.Errorf("%s: expected unused argument rejection for %v", rc.tool, rc.args)
		}
	}
}

// TestReview2WebhookAuthTokenWarningAndCreditBureauPreview verifies items 3 & 4.
func TestReview2WebhookAuthTokenWarningAndCreditBureauPreview(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v3/webhooks":
			_, _ = w.Write([]byte(`{"id":"wh_1","name":"Hook","url":"https://example.com/wh","email":"a@b.com","enabled":true,"hasAuthToken":false,"sendType":"SEQUENTIALLY","events":["PAYMENT_RECEIVED"]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v3/webhooks/wh_1":
			_, _ = w.Write([]byte(`{"id":"wh_1","name":"Hook","url":"https://example.com/wh","email":"a@b.com","enabled":true,"hasAuthToken":false,"sendType":"SEQUENTIALLY","events":["PAYMENT_RECEIVED"]}`))
		case r.Method == http.MethodPut && r.URL.Path == "/v3/webhooks/wh_1":
			_, _ = w.Write([]byte(`{"id":"wh_1","name":"Hook2","url":"https://example.com/wh","email":"a@b.com","enabled":true,"hasAuthToken":false,"sendType":"SEQUENTIALLY","events":["PAYMENT_RECEIVED"]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	reg := asaasmcp.NewAccountRegistry()
	_ = reg.Register("local", newTestAccount("sb", "SB", asaas.Sandbox, ts))
	srv, err := asaasmcp.NewServer(reg, []sdkmcp.Option{
		sdkmcp.AllowWrite(),
		sdkmcp.WithGroups("integrations", "credit_bureau"),
		sdkmcp.WithIncludeDefault(),
	}, asaasmcp.WithWebhookHosts("example.com"))
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	h := mustHarness(t, srv)

	// create_webhook warns in preview AND response about missing auth token.
	prev := decodeToolJSON(t, mustCall(t, h, "asaas_create_webhook", map[string]any{
		"name": "Hook", "url": "https://example.com/wh", "email": "a@b.com", "events": []any{"PAYMENT_RECEIVED"},
	}))
	if !strings.Contains(prev["preview"].(map[string]any)["summary"].(string), "WITHOUT an authentication token") {
		t.Fatalf("create_webhook preview missing auth token warning: %v", prev)
	}
	created := decodeToolJSON(t, mustCall(t, h, "asaas_create_webhook", map[string]any{
		"name": "Hook", "url": "https://example.com/wh", "email": "a@b.com", "events": []any{"PAYMENT_RECEIVED"},
		"confirm_token": prev["confirm_token"],
	}))
	if _, ok := created["auth_token_warning"]; !ok {
		t.Fatalf("create_webhook response missing auth_token_warning: %v", created)
	}

	// update_webhook warns in preview AND response about missing auth token.
	upPrev := decodeToolJSON(t, mustCall(t, h, "asaas_update_webhook", map[string]any{
		"webhook_id": "wh_1", "name": "Hook2",
	}))
	if !strings.Contains(upPrev["preview"].(map[string]any)["summary"].(string), "NO authentication token") {
		t.Fatalf("update_webhook preview missing auth token warning: %v", upPrev)
	}
	updated := decodeToolJSON(t, mustCall(t, h, "asaas_update_webhook", map[string]any{
		"webhook_id": "wh_1", "name": "Hook2", "confirm_token": upPrev["confirm_token"],
	}))
	if _, ok := updated["auth_token_warning"]; !ok {
		t.Fatalf("update_webhook response missing auth_token_warning: %v", updated)
	}

	// create_credit_bureau_report shows full CPF and warns about personal credit query + fee.
	cbPrev := decodeToolJSON(t, mustCall(t, h, "asaas_create_credit_bureau_report", map[string]any{
		"cpf_cnpj": "12345678909",
	}))
	cbSum := cbPrev["preview"].(map[string]any)["summary"].(string)
	if !strings.Contains(cbSum, "12345678909") || !strings.Contains(cbSum, "personal credit data") {
		t.Fatalf("unexpected credit bureau preview:\n%s", cbSum)
	}
}

// TestReview2AsaasDomainHostEnforcement verifies item 5: sandbox rejects
// www.asaas.com / asaas.com / non-sandbox *.asaas.com; production rejects
// sandbox hosts; external hosts with matching key prefix are accepted.
func TestReview2AsaasDomainHostEnforcement(t *testing.T) {
	t.Parallel()

	reg := asaasmcp.NewAccountRegistry(asaasmcp.WithProduction())
	for _, bad := range []asaasmcp.Account{
		{Alias: "s1", Environment: asaas.Sandbox, APIKey: asaas.NewSecret("$aact_hmlg_1"), BaseURL: "https://www.asaas.com/api/v3"},
		{Alias: "s2", Environment: asaas.Sandbox, APIKey: asaas.NewSecret("$aact_hmlg_1"), BaseURL: "https://asaas.com/v3"},
		{Alias: "s3", Environment: asaas.Sandbox, APIKey: asaas.NewSecret("$aact_hmlg_1"), BaseURL: "https://legacy.asaas.com/v3"},
		{Alias: "p1", Environment: asaas.Production, APIKey: asaas.NewSecret("$aact_prod_1"), BaseURL: "https://sandbox.asaas.com/api/v3"},
		{Alias: "p2", Environment: asaas.Production, APIKey: asaas.NewSecret("$aact_prod_1"), BaseURL: "https://other.asaas.com/v3"},
	} {
		if err := reg.Register("u1", bad); err == nil {
			t.Errorf("expected Register to reject %s (%s)", bad.Alias, bad.BaseURL)
		}
	}
	// External custom proxy with matching key prefix is accepted.
	if err := reg.Register("u1", asaasmcp.Account{
		Alias: "proxy", Environment: asaas.Sandbox, APIKey: asaas.NewSecret("$aact_hmlg_1"), BaseURL: "https://proxy.example.com/v3",
	}); err != nil {
		t.Fatalf("expected external proxy host with matching prefix to succeed: %v", err)
	}
}

// TestReview2IntegrationsAndMoneyOutExplicitGroupOnly verifies item 6:
// integrations and money_out cannot be enabled via wildcard/all or default profile,
// only explicitly by name (and WithMoneyOut for money_out).
func TestReview2IntegrationsAndMoneyOutExplicitGroupOnly(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.NotFoundHandler())
	defer ts.Close()
	reg := asaasmcp.NewAccountRegistry()
	_ = reg.Register("local", newTestAccount("sb", "SB", asaas.Sandbox, ts))

	for _, wildcard := range []string{"*", "all"} {
		if _, err := asaasmcp.NewServer(reg, []sdkmcp.Option{
			sdkmcp.AllowWrite(),
			sdkmcp.AllowDelete(),
			sdkmcp.WithGroups(wildcard),
		}, asaasmcp.WithMoneyOut()); err == nil {
			t.Fatalf("expected wildcard group %q to be rejected", wildcard)
		}
	}

	// Default profile (even with AllowWrite/AllowDelete/WithMoneyOut) exposes neither integrations nor money_out nor credit_bureau.
	srvDef, err := asaasmcp.NewServer(reg, []sdkmcp.Option{
		sdkmcp.AllowWrite(),
		sdkmcp.AllowDelete(),
	}, asaasmcp.WithMoneyOut())
	if err != nil {
		t.Fatalf("NewServer default: %v", err)
	}
	hDef := mustHarness(t, srvDef)
	toolsDef, _ := hDef.ListTools(context.Background())
	for _, tl := range toolsDef {
		if strings.Contains(tl.Name, "webhook") || strings.Contains(tl.Name, "create_transfer") || strings.Contains(tl.Name, "credit_bureau") {
			t.Fatalf("isolated tool %q leaked into default profile", tl.Name)
		}
	}
}
