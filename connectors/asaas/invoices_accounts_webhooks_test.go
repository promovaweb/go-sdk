package asaas_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/asaas"
)

// newEndpointServer starts a test HTTP server and registers cleanup.
func newEndpointServer(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return srv
}

// writeEndpointJSON writes a JSON response with status code.
func writeEndpointJSON(t *testing.T, w http.ResponseWriter, status int, v any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		t.Errorf("encode JSON: %v", err)
	}
}

// newEndpointClient builds a sandbox client pointed at baseURL.
func newEndpointClient(t *testing.T, baseURL string) *asaas.Client {
	t.Helper()
	c, err := asaas.NewClient(
		asaas.WithAuth(asaas.APIKeyAuth(asaas.NewSecret("$aact_hmlg_endpoint_test_key"))),
		asaas.WithBaseURL(baseURL+"/v3"),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c
}

// testBRL returns a BRL Money value for minor cents.
func testBRL(t *testing.T, minor int64) asaas.Money {
	t.Helper()
	m, err := asaas.NewMoney(minor, asaas.BRL)
	if err != nil {
		t.Fatalf("NewMoney: %v", err)
	}
	return m
}

// strPtr returns a pointer to s.
func strPtr(s string) *string { return &s }

// TestInvoicesAndFiscalInfoEndpoints exercises all Invoices and FiscalInfo
// endpoints including multipart Save with Secret credentials.
func TestInvoicesAndFiscalInfoEndpoints(t *testing.T) {
	t.Parallel()

	var sawAuthHeader bool
	var sawMultipartFields map[string]string

	srv := newEndpointServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("access_token") != "" {
			sawAuthHeader = true
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v3/invoices/inv_1":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "inv_1", "status": "AUTHORIZED", "value": 150.0})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/invoices":
			if r.URL.Query().Get("effectiveDate[Ge]") != "2026-01-01" {
				t.Errorf("effectiveDate[Ge] = %q", r.URL.Query().Get("effectiveDate[Ge]"))
			}
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{
				"object": "list", "hasMore": false, "totalCount": 1, "limit": 10, "offset": 0,
				"data": []map[string]any{{"id": "inv_1", "status": "SCHEDULED"}},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/invoices":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "inv_2", "status": "SCHEDULED"})
		case r.Method == http.MethodPut && r.URL.Path == "/v3/invoices/inv_2":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "inv_2", "observations": "updated"})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/invoices/inv_2/authorize":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "inv_2", "status": "SYNCHRONIZED"})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/invoices/inv_2/cancel":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "inv_2", "status": "CANCELED"})

		case r.Method == http.MethodGet && r.URL.Path == "/v3/fiscalInfo/":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"email": "fiscal@example.com", "rpsSerie": "1"})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/fiscalInfo/":
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Fatalf("ParseMultipartForm: %v", err)
			}
			sawMultipartFields = map[string]string{
				"email":        r.FormValue("email"),
				"password":     r.FormValue("password"),
				"accessToken":  r.FormValue("accessToken"),
				"certPassword": r.FormValue("certificatePassword"),
				"simples":      r.FormValue("simplesNacional"),
			}
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"email": "fiscal@example.com"})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/fiscalInfo/municipalOptions":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"authenticationType": "CERTIFICATE"})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/fiscalInfo/nationalPortal":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"enabled": true})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/fiscalInfo/services":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"object": "list", "hasMore": false, "totalCount": 1, "limit": 10, "offset": 0, "data": []map[string]any{{"id": "srv_1", "description": "Consulting"}}})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/fiscalInfo/federalServiceCodes":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"object": "list", "hasMore": false, "totalCount": 1, "limit": 10, "offset": 0, "data": []map[string]any{{"code": "01.07", "description": "IT Support"}}})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/fiscalInfo/nbsCodes":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"object": "list", "hasMore": false, "totalCount": 1, "limit": 10, "offset": 0, "data": []map[string]any{{"nbsCode": "115021000", "codeDescription": "Software"}}})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/fiscalInfo/operationIndicatorCodes":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"object": "list", "hasMore": false, "totalCount": 1, "limit": 10, "offset": 0, "data": []map[string]any{{"code": "1", "description": "Normal"}}})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/fiscalInfo/taxClassificationCodes":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"object": "list", "hasMore": false, "totalCount": 1, "limit": 10, "offset": 0, "data": []map[string]any{{"code": "01", "name": "Standard"}}})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/fiscalInfo/taxSituationCodes":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"object": "list", "hasMore": false, "totalCount": 1, "limit": 10, "offset": 0, "data": []map[string]any{{"code": "00", "name": "Taxed"}}})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/fiscalInfo/preferences":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"useNationalPortal": true})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/fiscalInfo/preferences":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"useNationalPortal": false})
		default:
			t.Fatalf("unexpected %s %s", r.Method, r.URL.String())
		}
	})

	client := newEndpointClient(t, srv.URL)
	ctx := t.Context()

	inv, _, err := client.Invoices.Get(ctx, "inv_1")
	if err != nil || inv.ID != "inv_1" {
		t.Fatalf("Invoices.Get: %+v, %v", inv, err)
	}
	effDate, _ := asaas.ParseDate("2026-01-01")
	page, _, err := client.Invoices.List(ctx, asaas.InvoiceListOptions{EffectiveDateFrom: effDate})
	if err != nil || len(page.Data) != 1 {
		t.Fatalf("Invoices.List: %+v, %v", page, err)
	}
	var allCount int
	for _, err := range client.Invoices.All(ctx, asaas.InvoiceListOptions{EffectiveDateFrom: effDate}) {
		if err != nil {
			t.Fatalf("Invoices.All: %v", err)
		}
		allCount++
	}
	if allCount != 1 {
		t.Fatalf("Invoices.All count = %d, want 1", allCount)
	}
	if _, _, err := client.Invoices.Create(ctx, asaas.InvoiceCreate{
		Payment:              strPtr("pay_1"),
		ServiceDescription:   "Plan",
		Observations:         "Monthly",
		Value:                testBRL(t, 15000),
		EffectiveDate:        effDate,
		MunicipalServiceName: "Consulting",
	}); err != nil {
		t.Fatalf("Invoices.Create: %v", err)
	}
	if _, _, err := client.Invoices.Update(ctx, "inv_2", asaas.InvoiceUpdate{Observations: strPtr("updated")}); err != nil {
		t.Fatalf("Invoices.Update: %v", err)
	}
	if _, _, err := client.Invoices.Authorize(ctx, "inv_2"); err != nil {
		t.Fatalf("Invoices.Authorize: %v", err)
	}
	cancelOn := true
	if _, _, err := client.Invoices.Cancel(ctx, "inv_2", asaas.InvoiceCancelRequest{CancelOnlyOnAsaas: &cancelOn}); err != nil {
		t.Fatalf("Invoices.Cancel: %v", err)
	}

	// FiscalInfo
	if _, _, err := client.FiscalInfo.Get(ctx); err != nil {
		t.Fatalf("FiscalInfo.Get: %v", err)
	}
	simples := true
	saveIn := asaas.FiscalInfoSave{
		Email:               "fiscal@example.com",
		SimplesNacional:     &simples,
		Password:            asaas.NewSecret("prefeitura_secret_pw"),
		AccessToken:         asaas.NewSecret("prefeitura_secret_tok"),
		CertificatePassword: asaas.NewSecret("pfx_secret_pw"),
		CertificateFile:     &asaas.UploadFile{FileName: "cert.pfx", Reader: bytes.NewReader([]byte("PFX")), Size: 3},
	}
	if _, _, err := client.FiscalInfo.Save(ctx, saveIn); err != nil {
		t.Fatalf("FiscalInfo.Save: %v", err)
	}
	if sawMultipartFields["password"] != "prefeitura_secret_pw" || sawMultipartFields["accessToken"] != "prefeitura_secret_tok" || sawMultipartFields["certPassword"] != "pfx_secret_pw" {
		t.Fatalf("unexpected multipart fields: %+v", sawMultipartFields)
	}
	if _, _, err := client.FiscalInfo.GetMunicipalOptions(ctx); err != nil {
		t.Fatalf("FiscalInfo.GetMunicipalOptions: %v", err)
	}
	if _, _, err := client.FiscalInfo.UpdateNationalPortal(ctx, asaas.FiscalInfoNationalPortalRequest{Enabled: true}); err != nil {
		t.Fatalf("FiscalInfo.UpdateNationalPortal: %v", err)
	}
	if _, _, err := client.FiscalInfo.ListServices(ctx, asaas.FiscalInfoServicesListOptions{Description: "Consult"}); err != nil {
		t.Fatalf("FiscalInfo.ListServices: %v", err)
	}
	if _, _, err := client.FiscalInfo.ListFederalServiceCodes(ctx, asaas.FiscalInfoCodeListOptions{Code: "01.07"}); err != nil {
		t.Fatalf("FiscalInfo.ListFederalServiceCodes: %v", err)
	}
	if _, _, err := client.FiscalInfo.ListNBSCodes(ctx, asaas.FiscalInfoNBSCodeListOptions{}); err != nil {
		t.Fatalf("FiscalInfo.ListNBSCodes: %v", err)
	}
	if _, _, err := client.FiscalInfo.ListOperationIndicatorCodes(ctx, asaas.FiscalInfoCodeListOptions{}); err != nil {
		t.Fatalf("FiscalInfo.ListOperationIndicatorCodes: %v", err)
	}
	if _, _, err := client.FiscalInfo.ListTaxClassificationCodes(ctx, asaas.FiscalInfoTaxClassificationListOptions{}); err != nil {
		t.Fatalf("FiscalInfo.ListTaxClassificationCodes: %v", err)
	}
	if _, _, err := client.FiscalInfo.ListTaxSituationCodes(ctx, asaas.FiscalInfoCodeListOptions{}); err != nil {
		t.Fatalf("FiscalInfo.ListTaxSituationCodes: %v", err)
	}
	if _, _, err := client.FiscalInfo.GetPreferences(ctx); err != nil {
		t.Fatalf("FiscalInfo.GetPreferences: %v", err)
	}
	if _, _, err := client.FiscalInfo.UpdatePreferences(ctx, asaas.FiscalInfoPreferencesUpdate{DefaultExtraObservations: strPtr("obs")}); err != nil {
		t.Fatalf("FiscalInfo.UpdatePreferences: %v", err)
	}
	if !sawAuthHeader {
		t.Fatal("expected access_token header on requests")
	}
}

// TestAccountsAndEscrowEndpoints exercises all Subaccounts, Access Tokens, and
// Escrow endpoints, including Secret decoding for one-time API keys.
func TestAccountsAndEscrowEndpoints(t *testing.T) {
	t.Parallel()

	srv := newEndpointServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v3/accounts/acc_1":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "acc_1", "name": "Sub One", "walletId": "wal_1"})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/accounts":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"object": "list", "hasMore": false, "totalCount": 1, "limit": 10, "offset": 0, "data": []map[string]any{{"id": "acc_1"}}})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/accounts":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "acc_2", "name": "Sub Two", "accessToken": map[string]any{"id": "tok_init", "apiKey": "$aact_onetime_subaccount_secret_key"}})
		case r.Method == http.MethodDelete && r.URL.Path == "/v3/accounts/acc_2":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "acc_2", "deleted": true})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/accounts/acc_1/resendActivationLink":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/v3/accounts/acc_1/accessTokens":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"data": []map[string]any{{"id": "tok_1", "name": "Primary", "enabled": true}}})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/accounts/acc_1/accessTokens":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "tok_2", "name": "Secondary", "apiKey": "$aact_onetime_token_secret"})
		case r.Method == http.MethodPut && r.URL.Path == "/v3/accounts/acc_1/accessTokens/tok_2":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "tok_2", "name": "Renamed"})
		case r.Method == http.MethodDelete && r.URL.Path == "/v3/accounts/acc_1/accessTokens/tok_2":
			w.WriteHeader(http.StatusNoContent)

		case r.Method == http.MethodGet && r.URL.Path == "/v3/accounts/escrow":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"daysToExpire": 15, "enabled": true})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/accounts/escrow":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"daysToExpire": 30, "enabled": true})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/accounts/acc_1/escrow":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"daysToExpire": 10, "enabled": true})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/accounts/acc_1/escrow":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"daysToExpire": 20, "enabled": true})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/payments/pay_1/escrow":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "esc_1", "status": "ACTIVE"})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/escrow/esc_1/finish":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "pay_1", "status": "RECEIVED"})
		default:
			t.Fatalf("unexpected %s %s", r.Method, r.URL.String())
		}
	})

	client := newEndpointClient(t, srv.URL)
	ctx := t.Context()

	if _, _, err := client.Accounts.Get(ctx, "acc_1"); err != nil {
		t.Fatalf("Accounts.Get: %v", err)
	}
	if _, _, err := client.Accounts.List(ctx, asaas.AccountListOptions{}); err != nil {
		t.Fatalf("Accounts.List: %v", err)
	}
	for _, err := range client.Accounts.All(ctx, asaas.AccountListOptions{}) {
		if err != nil {
			t.Fatalf("Accounts.All: %v", err)
		}
	}
	acc, _, err := client.Accounts.Create(ctx, asaas.AccountCreate{
		Name:          "Sub Two",
		Email:         "sub2@example.com",
		CPFCNPJ:       "12345678000195",
		MobilePhone:   "11999999999",
		IncomeValue:   testBRL(t, 500000),
		Address:       "Av Paulista",
		AddressNumber: "100",
		Province:      "Centro",
		PostalCode:    "01310100",
	})
	if err != nil {
		t.Fatalf("Accounts.Create: %v", err)
	}
	if acc.AccessToken == nil || acc.AccessToken.APIKey.Reveal() != "$aact_onetime_subaccount_secret_key" {
		t.Fatalf("acc.AccessToken = %+v", acc.AccessToken)
	}
	// Marshaling Account must redact APIKey because it is a Secret.
	rawAcc, err := json.Marshal(acc)
	if err != nil {
		t.Fatalf("json.Marshal(acc): %v", err)
	}
	if strings.Contains(string(rawAcc), "onetime_subaccount_secret") {
		t.Fatalf("subaccount APIKey leaked in json.Marshal: %s", rawAcc)
	}

	if _, _, err = client.Accounts.Delete(ctx, "acc_2"); err != nil {
		t.Fatalf("Accounts.Delete: %v", err)
	}
	if _, err = client.Accounts.ResendActivationLink(ctx, "acc_1"); err != nil {
		t.Fatalf("Accounts.ResendActivationLink: %v", err)
	}
	if _, _, err = client.Accounts.ListAccessTokens(ctx, "acc_1"); err != nil {
		t.Fatalf("Accounts.ListAccessTokens: %v", err)
	}
	tok, _, err := client.Accounts.CreateAccessToken(ctx, "acc_1", asaas.AccountAccessTokenCreate{Name: strPtr("Secondary")})
	if err != nil || tok.APIKey.Reveal() != "$aact_onetime_token_secret" {
		t.Fatalf("Accounts.CreateAccessToken: %+v, %v", tok, err)
	}
	if _, _, err = client.Accounts.UpdateAccessToken(ctx, "acc_1", "tok_2", asaas.AccountAccessTokenUpdate{Name: "Renamed"}); err != nil {
		t.Fatalf("Accounts.UpdateAccessToken: %v", err)
	}
	if _, err = client.Accounts.DeleteAccessToken(ctx, "acc_1", "tok_2"); err != nil {
		t.Fatalf("Accounts.DeleteAccessToken: %v", err)
	}

	// Escrow
	if _, _, err = client.Accounts.GetDefaultEscrowConfig(ctx); err != nil {
		t.Fatalf("Accounts.GetDefaultEscrowConfig: %v", err)
	}
	if _, _, err = client.Accounts.SaveDefaultEscrowConfig(ctx, asaas.AccountEscrowConfig{DaysToExpire: 30}); err != nil {
		t.Fatalf("Accounts.SaveDefaultEscrowConfig: %v", err)
	}
	if _, _, err = client.Accounts.GetEscrowConfig(ctx, "acc_1"); err != nil {
		t.Fatalf("Accounts.GetEscrowConfig: %v", err)
	}
	if _, _, err = client.Accounts.SaveEscrowConfig(ctx, "acc_1", asaas.AccountEscrowConfig{DaysToExpire: 30}); err != nil {
		t.Fatalf("Accounts.SaveEscrowConfig: %v", err)
	}
	if _, _, err = client.Accounts.GetPaymentEscrow(ctx, "pay_1"); err != nil {
		t.Fatalf("Accounts.GetPaymentEscrow: %v", err)
	}
	if _, _, err = client.Accounts.FinishEscrow(ctx, "esc_1"); err != nil {
		t.Fatalf("Accounts.FinishEscrow: %v", err)
	}
}

// TestMyAccountAndWhiteLabelEndpoints exercises all MyAccount, BC Protege+,
// and White Label document endpoints.
func TestMyAccountAndWhiteLabelEndpoints(t *testing.T) {
	t.Parallel()

	srv := newEndpointServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v3/myAccount/commercialInfo/":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"name": "Exemplo Ltda"})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/myAccount/commercialInfo/":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"name": "Exemplo Ltda Atualizado"})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/myAccount/paymentCheckoutConfig/":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"logoBackgroundColor": "#FFFFFF"})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/myAccount/paymentCheckoutConfig/":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"logoBackgroundColor": "#000000"})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/myAccount/accountNumber":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"agency": "0001", "account": "123456", "accountDigit": "7"})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/myAccount/fees/":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"payment": map[string]any{}})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/myAccount/status/":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"general": "APPROVED"})
		case r.Method == http.MethodDelete && r.URL.Path == "/v3/myAccount/":
			if r.URL.Query().Get("removeReason") != "closing" {
				t.Errorf("removeReason = %q", r.URL.Query().Get("removeReason"))
			}
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"observations": "disabled"})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/wallets/":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"object": "list", "hasMore": false, "totalCount": 1, "limit": 10, "offset": 0, "data": []map[string]any{{"id": "wal_1"}}})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/myAccount/accountOpeningPermission/":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"status": "ALLOWED"})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/myAccount/accountOpeningPermission/query":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/v3/myAccount/documents":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"data": []map[string]any{{"id": "doc_group_1", "status": "PENDING"}}})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/myAccount/documents/doc_group_1":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "file_1", "status": "PENDING"})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/myAccount/documents/files/file_1":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "file_1", "status": "APPROVED"})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/myAccount/documents/files/file_1":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "file_1", "status": "PENDING"})
		case r.Method == http.MethodDelete && r.URL.Path == "/v3/myAccount/documents/files/file_1":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "file_1", "deleted": true})
		default:
			t.Fatalf("unexpected %s %s", r.Method, r.URL.String())
		}
	})

	client := newEndpointClient(t, srv.URL)
	ctx := t.Context()

	if _, _, err := client.MyAccount.GetCommercialInfo(ctx); err != nil {
		t.Fatalf("GetCommercialInfo: %v", err)
	}
	if _, _, err := client.MyAccount.UpdateCommercialInfo(ctx, asaas.CommercialInfoUpdate{Email: strPtr("a@b.com")}); err != nil {
		t.Fatalf("UpdateCommercialInfo: %v", err)
	}
	if _, _, err := client.MyAccount.GetPaymentCheckoutConfig(ctx); err != nil {
		t.Fatalf("GetPaymentCheckoutConfig: %v", err)
	}
	if _, _, err := client.MyAccount.SavePaymentCheckoutConfig(ctx, asaas.PaymentCheckoutConfigSave{
		LogoBackgroundColor: "#000000",
		LogoFile:            &asaas.UploadFile{FileName: "logo.png", Reader: bytes.NewReader([]byte("PNG")), Size: 3},
	}); err != nil {
		t.Fatalf("SavePaymentCheckoutConfig: %v", err)
	}
	if _, _, err := client.MyAccount.GetAccountNumber(ctx); err != nil {
		t.Fatalf("GetAccountNumber: %v", err)
	}
	if _, _, err := client.MyAccount.GetFees(ctx); err != nil {
		t.Fatalf("GetFees: %v", err)
	}
	if _, _, err := client.MyAccount.GetStatus(ctx); err != nil {
		t.Fatalf("GetStatus: %v", err)
	}
	if _, _, err := client.MyAccount.Delete(ctx, "closing"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, _, err := client.MyAccount.ListWallets(ctx); err != nil {
		t.Fatalf("ListWallets: %v", err)
	}
	if _, _, err := client.MyAccount.GetAccountOpeningPermission(ctx); err != nil {
		t.Fatalf("GetAccountOpeningPermission: %v", err)
	}
	if _, err := client.MyAccount.QueryAccountOpeningPermission(ctx); err != nil {
		t.Fatalf("QueryAccountOpeningPermission: %v", err)
	}
	if _, _, err := client.MyAccount.ListDocuments(ctx); err != nil {
		t.Fatalf("ListDocuments: %v", err)
	}
	if _, _, err := client.MyAccount.UploadDocument(ctx, "doc_group_1", asaas.AccountDocumentUpload{
		Type:         "IDENTIFICATION",
		DocumentFile: asaas.UploadFile{FileName: "id.pdf", Reader: bytes.NewReader([]byte("PDF")), Size: 3},
	}); err != nil {
		t.Fatalf("UploadDocument: %v", err)
	}
	if _, _, err := client.MyAccount.GetDocumentFile(ctx, "file_1"); err != nil {
		t.Fatalf("GetDocumentFile: %v", err)
	}
	if _, _, err := client.MyAccount.UpdateDocumentFile(ctx, "file_1", asaas.UploadFile{FileName: "id2.pdf", Reader: bytes.NewReader([]byte("PDF2")), Size: 4}); err != nil {
		t.Fatalf("UpdateDocumentFile: %v", err)
	}
	if _, _, err := client.MyAccount.DeleteDocumentFile(ctx, "file_1"); err != nil {
		t.Fatalf("DeleteDocumentFile: %v", err)
	}
}

// TestWebhooksAndNotificationsEndpoints exercises all Webhook config CRUD and
// Notification endpoints, verifying authToken is sent on the wire and redacted
// in local JSON.
func TestWebhooksAndNotificationsEndpoints(t *testing.T) {
	t.Parallel()

	var receivedAuthToken string
	srv := newEndpointServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v3/webhooks/wh_1":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "wh_1", "name": "Main", "enabled": true})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/webhooks":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"object": "list", "hasMore": false, "totalCount": 1, "limit": 10, "offset": 0, "data": []map[string]any{{"id": "wh_1"}}})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/webhooks":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode webhook create: %v", err)
			}
			receivedAuthToken, _ = body["authToken"].(string)
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "wh_2", "name": "Created", "hasAuthToken": true})
		case r.Method == http.MethodPut && r.URL.Path == "/v3/webhooks/wh_2":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "wh_2", "name": "Updated"})
		case r.Method == http.MethodDelete && r.URL.Path == "/v3/webhooks/wh_2":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "wh_2", "deleted": true})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/webhooks/wh_1/removeBackoff":
			w.WriteHeader(http.StatusNoContent)

		case r.Method == http.MethodPut && r.URL.Path == "/v3/notifications/not_1":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "not_1", "enabled": true})
		case r.Method == http.MethodPut && r.URL.Path == "/v3/notifications/batch":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"notifications": []map[string]any{{"id": "not_1", "enabled": false}}})
		default:
			t.Fatalf("unexpected %s %s", r.Method, r.URL.String())
		}
	})

	client := newEndpointClient(t, srv.URL)
	ctx := t.Context()

	if _, _, err := client.Webhooks.Get(ctx, "wh_1"); err != nil {
		t.Fatalf("Webhooks.Get: %v", err)
	}
	if _, _, err := client.Webhooks.List(ctx, asaas.ListOptions{}); err != nil {
		t.Fatalf("Webhooks.List: %v", err)
	}
	for _, err := range client.Webhooks.All(ctx, asaas.ListOptions{}) {
		if err != nil {
			t.Fatalf("Webhooks.All: %v", err)
		}
	}
	createIn := asaas.WebhookConfigCreate{
		Name:      "Created",
		URL:       "https://example.com/hook",
		Email:     "ops@example.com",
		AuthToken: asaas.NewSecret("whsec_secret_token_xyz"),
		Events:    []asaas.WebhookEventType{asaas.WebhookEventPaymentReceived},
	}
	// Local json.Marshal must redact authToken.
	localJSON, err := json.Marshal(createIn)
	if err != nil {
		t.Fatalf("json.Marshal(createIn): %v", err)
	}
	if strings.Contains(string(localJSON), "whsec_secret_token_xyz") {
		t.Fatalf("authToken leaked in json.Marshal: %s", localJSON)
	}
	if _, _, err := client.Webhooks.Create(ctx, createIn); err != nil {
		t.Fatalf("Webhooks.Create: %v", err)
	}
	if receivedAuthToken != "whsec_secret_token_xyz" {
		t.Fatalf("wire authToken = %q, want whsec_secret_token_xyz", receivedAuthToken)
	}
	if _, _, err := client.Webhooks.Update(ctx, "wh_2", asaas.WebhookConfigUpdate{
		Name:      strPtr("Updated"),
		AuthToken: asaas.NewSecret("whsec_rotated_token"),
	}); err != nil {
		t.Fatalf("Webhooks.Update: %v", err)
	}
	if _, _, err := client.Webhooks.Delete(ctx, "wh_2"); err != nil {
		t.Fatalf("Webhooks.Delete: %v", err)
	}
	if _, err := client.Webhooks.RemoveBackoff(ctx, "wh_1"); err != nil {
		t.Fatalf("Webhooks.RemoveBackoff: %v", err)
	}

	enabled := true
	if _, _, err := client.Notifications.Update(ctx, "not_1", asaas.NotificationUpdate{Enabled: &enabled}); err != nil {
		t.Fatalf("Notifications.Update: %v", err)
	}
	disabled := false
	if _, _, err := client.Notifications.UpdateBatch(ctx, asaas.NotificationBatchUpdate{
		Customer:      "cus_1",
		Notifications: []asaas.NotificationBatchItem{{ID: "not_1", Enabled: &disabled}},
	}); err != nil {
		t.Fatalf("Notifications.UpdateBatch: %v", err)
	}
}

// TestDunningsCreditBureauChargebacksAndReceivables exercises all Dunnings,
// CreditBureau, Chargebacks, and Contractual Effect Restrictions endpoints.
func TestDunningsCreditBureauChargebacksAndReceivables(t *testing.T) {
	t.Parallel()

	srv := newEndpointServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v3/paymentDunnings/dun_1":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "dun_1", "status": "PENDING"})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/paymentDunnings":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"object": "list", "hasMore": false, "totalCount": 1, "limit": 10, "offset": 0, "data": []map[string]any{{"id": "dun_1"}}})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/paymentDunnings":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "dun_2", "status": "PENDING"})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/paymentDunnings/simulate":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"payment": "pay_1", "value": 100.0})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/paymentDunnings/dun_2/cancel":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "dun_2", "status": "CANCELED"})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/paymentDunnings/dun_1/documents":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "dun_1"})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/paymentDunnings/paymentsAvailableForDunning":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"object": "list", "hasMore": false, "totalCount": 1, "limit": 10, "offset": 0, "data": []map[string]any{{"payment": "pay_1"}}})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/paymentDunnings/dun_1/history":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"object": "list", "hasMore": false, "totalCount": 1, "limit": 10, "offset": 0, "data": []map[string]any{{"status": "PENDING"}}})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/paymentDunnings/dun_1/partialPayments":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"object": "list", "hasMore": false, "totalCount": 1, "limit": 10, "offset": 0, "data": []map[string]any{{"value": 50.0}}})

		case r.Method == http.MethodGet && r.URL.Path == "/v3/creditBureauReport/cb_1":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "cb_1", "state": "SP"})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/creditBureauReport":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"object": "list", "hasMore": false, "totalCount": 1, "limit": 10, "offset": 0, "data": []map[string]any{{"id": "cb_1"}}})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/creditBureauReport":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "cb_2"})

		case r.Method == http.MethodGet && r.URL.Path == "/v3/chargebacks/":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"object": "list", "hasMore": false, "totalCount": 1, "limit": 10, "offset": 0, "data": []map[string]any{{"id": "chg_1", "status": "REQUESTED"}}})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/payments/pay_1/chargeback":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "chg_1", "status": "REQUESTED"})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/chargebacks/chg_1/dispute":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"chargebackId": "chg_1", "status": "IN_DISPUTE"})

		case r.Method == http.MethodGet && r.URL.Path == "/v3/payments/pay_1/contractualEffectRestrictions":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"object": "list", "hasMore": false, "totalCount": 1, "limit": 10, "offset": 0, "data": []map[string]any{{"id": "cer_1", "status": "ACTIVE"}}})
		default:
			t.Fatalf("unexpected %s %s", r.Method, r.URL.String())
		}
	})

	client := newEndpointClient(t, srv.URL)
	ctx := t.Context()

	if _, _, err := client.Dunnings.Get(ctx, "dun_1"); err != nil {
		t.Fatalf("Dunnings.Get: %v", err)
	}
	if _, _, err := client.Dunnings.List(ctx, asaas.PaymentDunningListOptions{}); err != nil {
		t.Fatalf("Dunnings.List: %v", err)
	}
	for _, err := range client.Dunnings.All(ctx, asaas.PaymentDunningListOptions{}) {
		if err != nil {
			t.Fatalf("Dunnings.All: %v", err)
		}
	}
	if _, _, err := client.Dunnings.Create(ctx, asaas.PaymentDunningCreate{
		Payment:               "pay_1",
		Type:                  "CREDIT_BUREAU",
		CustomerName:          "Joao Silva",
		CustomerCPFCNPJ:       "12345678909",
		CustomerPrimaryPhone:  "11999999999",
		CustomerPostalCode:    "01310100",
		CustomerAddress:       "Av Paulista",
		CustomerAddressNumber: "100",
		CustomerProvince:      "Centro",
		Documents:             []asaas.UploadFile{{FileName: "proof.pdf", Reader: bytes.NewReader([]byte("PDF")), Size: 3}},
	}); err != nil {
		t.Fatalf("Dunnings.Create: %v", err)
	}
	if _, _, err := client.Dunnings.Simulate(ctx, "pay_1"); err != nil {
		t.Fatalf("Dunnings.Simulate: %v", err)
	}
	if _, _, err := client.Dunnings.Cancel(ctx, "dun_2"); err != nil {
		t.Fatalf("Dunnings.Cancel: %v", err)
	}
	if _, _, err := client.Dunnings.ResendDocuments(ctx, "dun_1", []asaas.UploadFile{{FileName: "proof2.pdf", Reader: bytes.NewReader([]byte("PDF2")), Size: 4}}); err != nil {
		t.Fatalf("Dunnings.ResendDocuments: %v", err)
	}
	if _, _, err := client.Dunnings.ListAvailablePayments(ctx, asaas.ListOptions{}); err != nil {
		t.Fatalf("Dunnings.ListAvailablePayments: %v", err)
	}
	if _, _, err := client.Dunnings.ListHistory(ctx, "dun_1", asaas.ListOptions{}); err != nil {
		t.Fatalf("Dunnings.ListHistory: %v", err)
	}
	if _, _, err := client.Dunnings.ListPartialPayments(ctx, "dun_1", asaas.ListOptions{}); err != nil {
		t.Fatalf("Dunnings.ListPartialPayments: %v", err)
	}

	if _, _, err := client.CreditBureau.Get(ctx, "cb_1"); err != nil {
		t.Fatalf("CreditBureau.Get: %v", err)
	}
	if _, _, err := client.CreditBureau.List(ctx, asaas.CreditBureauListOptions{}); err != nil {
		t.Fatalf("CreditBureau.List: %v", err)
	}
	for _, err := range client.CreditBureau.All(ctx, asaas.CreditBureauListOptions{}) {
		if err != nil {
			t.Fatalf("CreditBureau.All: %v", err)
		}
	}
	if _, _, err := client.CreditBureau.Create(ctx, asaas.CreditBureauReportCreate{Customer: strPtr("cus_1")}); err != nil {
		t.Fatalf("CreditBureau.Create: %v", err)
	}

	if _, _, err := client.Chargebacks.List(ctx, asaas.ChargebackListOptions{}); err != nil {
		t.Fatalf("Chargebacks.List: %v", err)
	}
	for _, err := range client.Chargebacks.All(ctx, asaas.ChargebackListOptions{}) {
		if err != nil {
			t.Fatalf("Chargebacks.All: %v", err)
		}
	}
	if _, _, err := client.Chargebacks.GetByPayment(ctx, "pay_1"); err != nil {
		t.Fatalf("Chargebacks.GetByPayment: %v", err)
	}
	if _, _, err := client.Chargebacks.CreateDispute(ctx, "chg_1", []asaas.UploadFile{{FileName: "receipt.pdf", Reader: bytes.NewReader([]byte("PDF")), Size: 3}}); err != nil {
		t.Fatalf("Chargebacks.CreateDispute: %v", err)
	}
	if _, _, err := client.Payments.ListContractualEffectRestrictions(ctx, "pay_1", asaas.ListOptions{}); err != nil {
		t.Fatalf("Payments.ListContractualEffectRestrictions: %v", err)
	}
}

// TestMobileRechargesAndSandboxEndpoints exercises all MobileRecharges and
// Sandbox endpoints, plus ErrSandboxOnly enforcement in Production.
func TestMobileRechargesAndSandboxEndpoints(t *testing.T) {
	t.Parallel()

	var hitCount atomic.Int32
	srv := newEndpointServer(t, func(w http.ResponseWriter, r *http.Request) {
		hitCount.Add(1)
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v3/mobilePhoneRecharges/rec_1":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "rec_1", "status": "CONFIRMED", "value": 20.0})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/mobilePhoneRecharges":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"object": "list", "hasMore": false, "totalCount": 1, "limit": 10, "offset": 0, "data": []map[string]any{{"id": "rec_1"}}})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/mobilePhoneRecharges":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "rec_2", "status": "PENDING"})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/mobilePhoneRecharges/rec_2/cancel":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "rec_2", "status": "CANCELLED"})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/mobilePhoneRecharges/11999999999/provider":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"name": "Vivo"})

		case r.Method == http.MethodPost && r.URL.Path == "/v3/sandbox/myAccount/approve":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"general": "APPROVED"})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/sandbox/myAccount/accountOpeningPermission/updateStatus":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"status": "ALLOWED"})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/sandbox/payment/pay_1/confirm":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "pay_1", "status": "RECEIVED"})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/sandbox/payment/pay_1/overdue":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "pay_1", "status": "OVERDUE"})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/sandbox/payment/pay_1/chargeback":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "chg_1", "status": "REQUESTED"})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/sandbox/payment/pay_1/chargeback/dispute":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "chg_1", "status": "IN_DISPUTE"})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/sandbox/payment/pay_1/chargeback/dispute/win":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "chg_1", "status": "DONE"})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/sandbox/payment/pay_1/chargeback/dispute/lose":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "chg_1", "status": "DONE"})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/sandbox/payment/pay_1/refund/confirm":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "pay_1", "status": "REFUNDED"})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/sandbox/payment/pay_1/refund/fail":
			writeEndpointJSON(t, w, http.StatusOK, map[string]any{"id": "pay_1", "status": "RECEIVED"})
		default:
			t.Fatalf("unexpected %s %s", r.Method, r.URL.String())
		}
	})

	// Sandbox client: all operations succeed.
	sandboxClient, err := asaas.NewClient(
		asaas.WithAuth(asaas.APIKeyAuth(asaas.NewSecret("$aact_hmlg_sandbox_test_key"))),
		asaas.WithEnvironment(asaas.Sandbox),
		asaas.WithBaseURL(srv.URL+"/v3"),
		asaas.WithHTTPClient(srv.Client()),
	)
	if err != nil {
		t.Fatalf("NewClient sandbox: %v", err)
	}
	ctx := t.Context()

	if _, _, err = sandboxClient.MobileRecharges.Get(ctx, "rec_1"); err != nil {
		t.Fatalf("MobileRecharges.Get: %v", err)
	}
	if _, _, err = sandboxClient.MobileRecharges.List(ctx, asaas.ListOptions{}); err != nil {
		t.Fatalf("MobileRecharges.List: %v", err)
	}
	for _, iterErr := range sandboxClient.MobileRecharges.All(ctx, asaas.ListOptions{}) {
		if iterErr != nil {
			t.Fatalf("MobileRecharges.All: %v", iterErr)
		}
	}
	if _, _, err = sandboxClient.MobileRecharges.Create(ctx, asaas.MobilePhoneRechargeCreate{
		PhoneNumber: "11999999999",
		Value:       testBRL(t, 2000),
	}); err != nil {
		t.Fatalf("MobileRecharges.Create: %v", err)
	}
	if _, _, err = sandboxClient.MobileRecharges.Cancel(ctx, "rec_2"); err != nil {
		t.Fatalf("MobileRecharges.Cancel: %v", err)
	}
	if _, _, err = sandboxClient.MobileRecharges.FindProvider(ctx, "11999999999"); err != nil {
		t.Fatalf("MobileRecharges.FindProvider: %v", err)
	}

	if _, _, err = sandboxClient.Sandbox.ApproveAccount(ctx); err != nil {
		t.Fatalf("Sandbox.ApproveAccount: %v", err)
	}
	if _, _, err = sandboxClient.Sandbox.UpdateAccountOpeningPermissionStatus(ctx, asaas.SandboxUpdateAccountOpeningPermissionRequest{Status: "ALLOWED"}); err != nil {
		t.Fatalf("Sandbox.UpdateAccountOpeningPermissionStatus: %v", err)
	}
	if _, _, err = sandboxClient.Sandbox.ConfirmPayment(ctx, "pay_1"); err != nil {
		t.Fatalf("Sandbox.ConfirmPayment: %v", err)
	}
	if _, _, err = sandboxClient.Sandbox.ForceOverdue(ctx, "pay_1"); err != nil {
		t.Fatalf("Sandbox.ForceOverdue: %v", err)
	}
	if _, _, err = sandboxClient.Sandbox.SimulateChargeback(ctx, "pay_1"); err != nil {
		t.Fatalf("Sandbox.SimulateChargeback: %v", err)
	}
	if _, _, err = sandboxClient.Sandbox.SimulateChargebackDispute(ctx, "pay_1"); err != nil {
		t.Fatalf("Sandbox.SimulateChargebackDispute: %v", err)
	}
	if _, _, err = sandboxClient.Sandbox.SimulateChargebackDisputeWin(ctx, "pay_1"); err != nil {
		t.Fatalf("Sandbox.SimulateChargebackDisputeWin: %v", err)
	}
	if _, _, err = sandboxClient.Sandbox.SimulateChargebackDisputeLose(ctx, "pay_1"); err != nil {
		t.Fatalf("Sandbox.SimulateChargebackDisputeLose: %v", err)
	}
	if _, _, err = sandboxClient.Sandbox.ConfirmRefund(ctx, "pay_1"); err != nil {
		t.Fatalf("Sandbox.ConfirmRefund: %v", err)
	}
	if _, _, err = sandboxClient.Sandbox.FailRefund(ctx, "pay_1"); err != nil {
		t.Fatalf("Sandbox.FailRefund: %v", err)
	}

	// Production client: every Sandbox method must fail locally with ErrSandboxOnly
	// without issuing any HTTP request.
	before := hitCount.Load()
	prodClient, err := asaas.NewClient(
		asaas.WithAuth(asaas.APIKeyAuth(asaas.NewSecret("$aact_prod_production_test_key"))),
		asaas.WithEnvironment(asaas.Production),
		asaas.WithBaseURL(srv.URL+"/v3"),
		asaas.WithHTTPClient(srv.Client()),
	)
	if err != nil {
		t.Fatalf("NewClient production: %v", err)
	}

	sandboxCalls := []struct {
		name string
		call func() error
	}{
		{"ApproveAccount", func() error { _, _, err := prodClient.Sandbox.ApproveAccount(ctx); return err }},
		{"UpdateAccountOpeningPermissionStatus", func() error {
			_, _, err := prodClient.Sandbox.UpdateAccountOpeningPermissionStatus(ctx, asaas.SandboxUpdateAccountOpeningPermissionRequest{Status: "ALLOWED"})
			return err
		}},
		{"ConfirmPayment", func() error { _, _, err := prodClient.Sandbox.ConfirmPayment(ctx, "pay_1"); return err }},
		{"ForceOverdue", func() error { _, _, err := prodClient.Sandbox.ForceOverdue(ctx, "pay_1"); return err }},
		{"SimulateChargeback", func() error { _, _, err := prodClient.Sandbox.SimulateChargeback(ctx, "pay_1"); return err }},
		{"SimulateChargebackDispute", func() error { _, _, err := prodClient.Sandbox.SimulateChargebackDispute(ctx, "pay_1"); return err }},
		{"SimulateChargebackDisputeWin", func() error { _, _, err := prodClient.Sandbox.SimulateChargebackDisputeWin(ctx, "pay_1"); return err }},
		{"SimulateChargebackDisputeLose", func() error { _, _, err := prodClient.Sandbox.SimulateChargebackDisputeLose(ctx, "pay_1"); return err }},
		{"ConfirmRefund", func() error { _, _, err := prodClient.Sandbox.ConfirmRefund(ctx, "pay_1"); return err }},
		{"FailRefund", func() error { _, _, err := prodClient.Sandbox.FailRefund(ctx, "pay_1"); return err }},
	}
	for _, tc := range sandboxCalls {
		if err := tc.call(); !errors.Is(err, asaas.ErrSandboxOnly) {
			t.Errorf("Sandbox.%s in Production: err = %v, want ErrSandboxOnly", tc.name, err)
		}
	}
	if hitCount.Load() != before {
		t.Fatalf("Sandbox methods in Production made %d HTTP requests, want 0", hitCount.Load()-before)
	}
}

// TestFinancialSideEffectsSingleCall verifies that MobileRecharges.Create,
// Dunnings.Create, CreditBureau.Create, and Accounts.Create never retry on
// HTTP 500 or on a dropped connection.
func TestFinancialSideEffectsSingleCall(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name string
		call func(c *asaas.Client) error
	}
	cases := []testCase{
		{
			name: "MobileRecharges.Create",
			call: func(c *asaas.Client) error {
				_, _, err := c.MobileRecharges.Create(t.Context(), asaas.MobilePhoneRechargeCreate{
					PhoneNumber: "11999999999",
					Value:       testBRL(t, 2000),
				})
				return err
			},
		},
		{
			name: "Dunnings.Create",
			call: func(c *asaas.Client) error {
				_, _, err := c.Dunnings.Create(t.Context(), asaas.PaymentDunningCreate{
					Payment:               "pay_1",
					Type:                  "CREDIT_BUREAU",
					CustomerName:          "Joao Silva",
					CustomerCPFCNPJ:       "12345678909",
					CustomerPrimaryPhone:  "11999999999",
					CustomerPostalCode:    "01310100",
					CustomerAddress:       "Av Paulista",
					CustomerAddressNumber: "100",
					CustomerProvince:      "Centro",
				})
				return err
			},
		},
		{
			name: "CreditBureau.Create",
			call: func(c *asaas.Client) error {
				_, _, err := c.CreditBureau.Create(t.Context(), asaas.CreditBureauReportCreate{
					Customer: strPtr("cus_1"),
				})
				return err
			},
		},
		{
			name: "Accounts.Create",
			call: func(c *asaas.Client) error {
				_, _, err := c.Accounts.Create(t.Context(), asaas.AccountCreate{
					Name:          "Sub",
					Email:         "sub@example.com",
					CPFCNPJ:       "12345678000195",
					MobilePhone:   "11999999999",
					IncomeValue:   testBRL(t, 500000),
					Address:       "Av Paulista",
					AddressNumber: "100",
					Province:      "Centro",
					PostalCode:    "01310100",
				})
				return err
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name+"/HTTP500", func(t *testing.T) {
			t.Parallel()
			var calls atomic.Int32
			srv := newEndpointServer(t, func(w http.ResponseWriter, _ *http.Request) {
				calls.Add(1)
				writeEndpointJSON(t, w, http.StatusInternalServerError, map[string]any{
					"errors": []map[string]string{{"code": "internal_error", "description": "boom"}},
				})
			})
			c := newEndpointClient(t, srv.URL)
			if err := tc.call(c); err == nil {
				t.Fatal("expected error on HTTP 500")
			}
			if got := calls.Load(); got != 1 {
				t.Fatalf("calls = %d, want 1 (POST must never retry)", got)
			}
		})

		t.Run(tc.name+"/DroppedConnection", func(t *testing.T) {
			t.Parallel()
			var calls atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				calls.Add(1)
				hj, ok := w.(http.Hijacker)
				if !ok {
					t.Error("ResponseWriter does not implement http.Hijacker")
					return
				}
				conn, _, err := hj.Hijack()
				if err != nil {
					t.Errorf("Hijack: %v", err)
					return
				}
				_ = conn.Close()
			}))
			t.Cleanup(srv.Close)

			c, err := asaas.NewClient(
				asaas.WithAuth(asaas.APIKeyAuth(asaas.NewSecret("$aact_hmlg_drop_test"))),
				asaas.WithBaseURL(srv.URL+"/v3"),
				asaas.WithHTTPClient(srv.Client()),
			)
			if err != nil {
				t.Fatalf("NewClient: %v", err)
			}
			if err := tc.call(c); err == nil {
				t.Fatal("expected error on dropped connection")
			}
			if got := calls.Load(); got != 1 {
				t.Fatalf("calls = %d, want 1 (POST must never retry on dropped connection)", got)
			}
		})
	}
}

// TestWebhookTypedEventDecoders verifies WebhookEventType constants, typed
// payload decoding helpers, ErrWebhookPayloadMissing, and forward compatibility
// with unknown event types.
func TestWebhookTypedEventDecoders(t *testing.T) {
	t.Parallel()

	token := asaas.NewSecret("whsec_typed_decoder_test_token")
	v, err := asaas.NewWebhookVerifier(token)
	if err != nil {
		t.Fatalf("NewWebhookVerifier: %v", err)
	}
	h := make(http.Header)
	h.Set(asaas.WebhookTokenHeader, token.Reveal())

	payloads := []struct {
		name  string
		body  string
		event asaas.WebhookEventType
		check func(t *testing.T, ev asaas.WebhookEvent)
	}{
		{
			name:  "payment",
			body:  `{"id":"e1","event":"PAYMENT_RECEIVED","payment":{"id":"pay_1","value":49.90}}`,
			event: asaas.WebhookEventPaymentReceived,
			check: func(t *testing.T, ev asaas.WebhookEvent) {
				p, err := ev.Payment()
				if err != nil || p.ID != "pay_1" || p.Value.Minor() != 4990 {
					t.Fatalf("Payment() = %+v, %v", p, err)
				}
				if _, err := ev.Invoice(); !errors.Is(err, asaas.ErrWebhookPayloadMissing) {
					t.Fatalf("Invoice() on payment event = %v, want ErrWebhookPayloadMissing", err)
				}
			},
		},
		{
			name:  "subscription",
			body:  `{"id":"e2","event":"SUBSCRIPTION_CREATED","subscription":{"id":"sub_1","value":99.00}}`,
			event: asaas.WebhookEventSubscriptionCreated,
			check: func(t *testing.T, ev asaas.WebhookEvent) {
				s, err := ev.Subscription()
				if err != nil || s.ID != "sub_1" {
					t.Fatalf("Subscription() = %+v, %v", s, err)
				}
			},
		},
		{
			name:  "transfer",
			body:  `{"id":"e3","event":"TRANSFER_DONE","transfer":{"id":"tr_1","value":10.00}}`,
			event: asaas.WebhookEventTransferDone,
			check: func(t *testing.T, ev asaas.WebhookEvent) {
				tr, err := ev.Transfer()
				if err != nil || tr.ID != "tr_1" {
					t.Fatalf("Transfer() = %+v, %v", tr, err)
				}
			},
		},
		{
			name:  "invoice",
			body:  `{"id":"e4","event":"INVOICE_AUTHORIZED","invoice":{"id":"inv_1","value":100.00}}`,
			event: asaas.WebhookEventInvoiceAuthorized,
			check: func(t *testing.T, ev asaas.WebhookEvent) {
				inv, err := ev.Invoice()
				if err != nil || inv.ID != "inv_1" {
					t.Fatalf("Invoice() = %+v, %v", inv, err)
				}
			},
		},
		{
			name:  "bill",
			body:  `{"id":"e5","event":"BILL_PAID","bill":{"id":"bill_1","value":75.00}}`,
			event: asaas.WebhookEventBillPaid,
			check: func(t *testing.T, ev asaas.WebhookEvent) {
				b, err := ev.Bill()
				if err != nil || b.ID != "bill_1" {
					t.Fatalf("Bill() = %+v, %v", b, err)
				}
			},
		},
		{
			name:  "anticipation",
			body:  `{"id":"e6","event":"RECEIVABLE_ANTICIPATION_CREDITED","anticipation":{"id":"ant_1"}}`,
			event: asaas.WebhookEventReceivableAnticipationCredited,
			check: func(t *testing.T, ev asaas.WebhookEvent) {
				a, err := ev.Anticipation()
				if err != nil || a.ID != "ant_1" {
					t.Fatalf("Anticipation() = %+v, %v", a, err)
				}
			},
		},
		{
			name:  "mobilePhoneRecharge",
			body:  `{"id":"e7","event":"MOBILE_PHONE_RECHARGE_CONFIRMED","mobilePhoneRecharge":{"id":"rec_1"}}`,
			event: asaas.WebhookEventMobilePhoneRechargeConfirmed,
			check: func(t *testing.T, ev asaas.WebhookEvent) {
				r, err := ev.MobilePhoneRecharge()
				if err != nil || r.ID != "rec_1" {
					t.Fatalf("MobilePhoneRecharge() = %+v, %v", r, err)
				}
			},
		},
		{
			name:  "checkout",
			body:  `{"id":"e8","event":"CHECKOUT_PAID","checkout":{"id":"chk_1"}}`,
			event: asaas.WebhookEventCheckoutPaid,
			check: func(t *testing.T, ev asaas.WebhookEvent) {
				ch, err := ev.Checkout()
				if err != nil || ch.ID != "chk_1" {
					t.Fatalf("Checkout() = %+v, %v", ch, err)
				}
			},
		},
		{
			name:  "accountStatus",
			body:  `{"id":"e9","event":"ACCOUNT_STATUS_GENERAL_APPROVAL_APPROVED","accountStatus":{"general":"APPROVED"}}`,
			event: asaas.WebhookEventAccountStatusGeneralApprovalApproved,
			check: func(t *testing.T, ev asaas.WebhookEvent) {
				st, err := ev.AccountStatus()
				if err != nil || st.General != "APPROVED" {
					t.Fatalf("AccountStatus() = %+v, %v", st, err)
				}
			},
		},
		{
			name:  "pixAutomaticAuthorization",
			body:  `{"id":"e10","event":"PIX_AUTOMATIC_RECURRING_AUTHORIZATION_ACTIVATED","pixAutomaticRecurringAuthorization":{"id":"auth_1"}}`,
			event: asaas.WebhookEventPixAutomaticRecurringAuthorizationActivated,
			check: func(t *testing.T, ev asaas.WebhookEvent) {
				au, err := ev.PixAutomaticAuthorization()
				if err != nil || au.ID != "auth_1" {
					t.Fatalf("PixAutomaticAuthorization() = %+v, %v", au, err)
				}
			},
		},
		{
			name:  "pixAutomaticPaymentInstruction",
			body:  `{"id":"e11","event":"PIX_AUTOMATIC_RECURRING_PAYMENT_INSTRUCTION_SCHEDULED","pixAutomaticRecurringPaymentInstruction":{"id":"pi_1"}}`,
			event: asaas.WebhookEventPixAutomaticRecurringPaymentInstructionScheduled,
			check: func(t *testing.T, ev asaas.WebhookEvent) {
				pi, err := ev.PixAutomaticPaymentInstruction()
				if err != nil || pi.ID != "pi_1" {
					t.Fatalf("PixAutomaticPaymentInstruction() = %+v, %v", pi, err)
				}
			},
		},
		{
			name:  "unknownFutureEvent",
			body:  `{"id":"e12","event":"BRAND_NEW_2027_EVENT","custom":{"ok":true}}`,
			event: asaas.WebhookEventType("BRAND_NEW_2027_EVENT"),
			check: func(t *testing.T, ev asaas.WebhookEvent) {
				var custom struct {
					OK bool `json:"ok"`
				}
				if err := ev.DecodeField("custom", &custom); err != nil || !custom.OK {
					t.Fatalf("DecodeField(custom) = %+v, %v", custom, err)
				}
			},
		},
	}

	for _, tc := range payloads {
		t.Run(tc.name, func(t *testing.T) {
			ev, err := v.Parse([]byte(tc.body), h)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			if ev.Event != tc.event {
				t.Fatalf("Event = %q, want %q", ev.Event, tc.event)
			}
			tc.check(t, ev)
		})
	}

	// Ensure zero-value WebhookEvent returns ErrWebhookPayloadMissing.
	var empty asaas.WebhookEvent
	if _, err := empty.Payment(); !errors.Is(err, asaas.ErrWebhookPayloadMissing) {
		t.Fatalf("empty.Payment() = %v, want ErrWebhookPayloadMissing", err)
	}
	_ = io.EOF
}

// TestSecondaryServicesValidationErrors exercises local input validation
// branches across invoices, fiscal info, accounts, webhooks, dunnings,
// credit bureau, chargebacks, mobile recharges, and sandbox services.
func TestSecondaryServicesValidationErrors(t *testing.T) {
	t.Parallel()

	srv := newEndpointServer(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("unexpected HTTP call for invalid input: %s %s", r.Method, r.URL.Path)
	})
	c := newEndpointClient(t, srv.URL)
	ctx := t.Context()

	effDate, _ := asaas.ParseDate("2026-06-01")
	checks := []struct {
		name string
		err  error
	}{
		{"Invoices.Get empty", func() error { _, _, err := c.Invoices.Get(ctx, ""); return err }()},
		{"Invoices.Update empty", func() error { _, _, err := c.Invoices.Update(ctx, "", asaas.InvoiceUpdate{}); return err }()},
		{"Invoices.Authorize empty", func() error { _, _, err := c.Invoices.Authorize(ctx, ""); return err }()},
		{"Invoices.Cancel empty", func() error { _, _, err := c.Invoices.Cancel(ctx, "", asaas.InvoiceCancelRequest{}); return err }()},
		{"Invoices.Create no desc", func() error { _, _, err := c.Invoices.Create(ctx, asaas.InvoiceCreate{}); return err }()},
		{"Invoices.Create no value", func() error {
			_, _, err := c.Invoices.Create(ctx, asaas.InvoiceCreate{ServiceDescription: "x", Observations: "y", EffectiveDate: effDate, MunicipalServiceName: "z"})
			return err
		}()},
		{"FiscalInfo.Save no email", func() error { _, _, err := c.FiscalInfo.Save(ctx, asaas.FiscalInfoSave{}); return err }()},
		{"Accounts.Get empty", func() error { _, _, err := c.Accounts.Get(ctx, ""); return err }()},
		{"Accounts.Delete empty", func() error { _, _, err := c.Accounts.Delete(ctx, ""); return err }()},
		{"Accounts.ResendActivationLink empty", func() error { _, err := c.Accounts.ResendActivationLink(ctx, ""); return err }()},
		{"Accounts.ListAccessTokens empty", func() error { _, _, err := c.Accounts.ListAccessTokens(ctx, ""); return err }()},
		{"Accounts.CreateAccessToken empty", func() error {
			_, _, err := c.Accounts.CreateAccessToken(ctx, "", asaas.AccountAccessTokenCreate{})
			return err
		}()},
		{"Accounts.UpdateAccessToken empty", func() error {
			_, _, err := c.Accounts.UpdateAccessToken(ctx, "", "", asaas.AccountAccessTokenUpdate{})
			return err
		}()},
		{"Accounts.DeleteAccessToken empty", func() error { _, err := c.Accounts.DeleteAccessToken(ctx, "", ""); return err }()},
		{"Accounts.GetEscrowConfig empty", func() error { _, _, err := c.Accounts.GetEscrowConfig(ctx, ""); return err }()},
		{"Accounts.SaveEscrowConfig empty", func() error {
			_, _, err := c.Accounts.SaveEscrowConfig(ctx, "", asaas.AccountEscrowConfig{})
			return err
		}()},
		{"Accounts.GetPaymentEscrow empty", func() error { _, _, err := c.Accounts.GetPaymentEscrow(ctx, ""); return err }()},
		{"Accounts.FinishEscrow empty", func() error { _, _, err := c.Accounts.FinishEscrow(ctx, ""); return err }()},
		{"Accounts.Create empty", func() error { _, _, err := c.Accounts.Create(ctx, asaas.AccountCreate{}); return err }()},
		{"MyAccount.UploadDocument empty", func() error {
			_, _, err := c.MyAccount.UploadDocument(ctx, "", asaas.AccountDocumentUpload{})
			return err
		}()},
		{"MyAccount.GetDocumentFile empty", func() error { _, _, err := c.MyAccount.GetDocumentFile(ctx, ""); return err }()},
		{"MyAccount.UpdateDocumentFile empty", func() error { _, _, err := c.MyAccount.UpdateDocumentFile(ctx, "", asaas.UploadFile{}); return err }()},
		{"MyAccount.DeleteDocumentFile empty", func() error { _, _, err := c.MyAccount.DeleteDocumentFile(ctx, ""); return err }()},
		{"Webhooks.Get empty", func() error { _, _, err := c.Webhooks.Get(ctx, ""); return err }()},
		{"Webhooks.Update empty", func() error { _, _, err := c.Webhooks.Update(ctx, "", asaas.WebhookConfigUpdate{}); return err }()},
		{"Webhooks.Delete empty", func() error { _, _, err := c.Webhooks.Delete(ctx, ""); return err }()},
		{"Webhooks.RemoveBackoff empty", func() error { _, err := c.Webhooks.RemoveBackoff(ctx, ""); return err }()},
		{"Webhooks.Create empty", func() error { _, _, err := c.Webhooks.Create(ctx, asaas.WebhookConfigCreate{}); return err }()},
		{"Notifications.Update empty", func() error { _, _, err := c.Notifications.Update(ctx, "", asaas.NotificationUpdate{}); return err }()},
		{"Notifications.UpdateBatch empty", func() error {
			_, _, err := c.Notifications.UpdateBatch(ctx, asaas.NotificationBatchUpdate{})
			return err
		}()},
		{"Dunnings.Get empty", func() error { _, _, err := c.Dunnings.Get(ctx, ""); return err }()},
		{"Dunnings.Simulate empty", func() error { _, _, err := c.Dunnings.Simulate(ctx, ""); return err }()},
		{"Dunnings.Cancel empty", func() error { _, _, err := c.Dunnings.Cancel(ctx, ""); return err }()},
		{"Dunnings.ResendDocuments empty", func() error { _, _, err := c.Dunnings.ResendDocuments(ctx, "", nil); return err }()},
		{"Dunnings.ListHistory empty", func() error { _, _, err := c.Dunnings.ListHistory(ctx, "", asaas.ListOptions{}); return err }()},
		{"Dunnings.ListPartialPayments empty", func() error { _, _, err := c.Dunnings.ListPartialPayments(ctx, "", asaas.ListOptions{}); return err }()},
		{"Dunnings.Create empty", func() error { _, _, err := c.Dunnings.Create(ctx, asaas.PaymentDunningCreate{}); return err }()},
		{"CreditBureau.Get empty", func() error { _, _, err := c.CreditBureau.Get(ctx, ""); return err }()},
		{"CreditBureau.Create empty", func() error { _, _, err := c.CreditBureau.Create(ctx, asaas.CreditBureauReportCreate{}); return err }()},
		{"Chargebacks.GetByPayment empty", func() error { _, _, err := c.Chargebacks.GetByPayment(ctx, ""); return err }()},
		{"Chargebacks.CreateDispute empty", func() error { _, _, err := c.Chargebacks.CreateDispute(ctx, "", nil); return err }()},
		{"Payments.ListContractualEffectRestrictions empty", func() error {
			_, _, err := c.Payments.ListContractualEffectRestrictions(ctx, "", asaas.ListOptions{})
			return err
		}()},
		{"MobileRecharges.Get empty", func() error { _, _, err := c.MobileRecharges.Get(ctx, ""); return err }()},
		{"MobileRecharges.Cancel empty", func() error { _, _, err := c.MobileRecharges.Cancel(ctx, ""); return err }()},
		{"MobileRecharges.FindProvider empty", func() error { _, _, err := c.MobileRecharges.FindProvider(ctx, ""); return err }()},
		{"MobileRecharges.Create empty", func() error {
			_, _, err := c.MobileRecharges.Create(ctx, asaas.MobilePhoneRechargeCreate{})
			return err
		}()},
		{"Sandbox.ConfirmPayment empty", func() error { _, _, err := c.Sandbox.ConfirmPayment(ctx, ""); return err }()},
		{"Sandbox.ForceOverdue empty", func() error { _, _, err := c.Sandbox.ForceOverdue(ctx, ""); return err }()},
		{"Sandbox.SimulateChargeback empty", func() error { _, _, err := c.Sandbox.SimulateChargeback(ctx, ""); return err }()},
		{"Sandbox.SimulateChargebackDispute empty", func() error { _, _, err := c.Sandbox.SimulateChargebackDispute(ctx, ""); return err }()},
		{"Sandbox.SimulateChargebackDisputeWin empty", func() error { _, _, err := c.Sandbox.SimulateChargebackDisputeWin(ctx, ""); return err }()},
		{"Sandbox.SimulateChargebackDisputeLose empty", func() error { _, _, err := c.Sandbox.SimulateChargebackDisputeLose(ctx, ""); return err }()},
		{"Sandbox.ConfirmRefund empty", func() error { _, _, err := c.Sandbox.ConfirmRefund(ctx, ""); return err }()},
		{"Sandbox.FailRefund empty", func() error { _, _, err := c.Sandbox.FailRefund(ctx, ""); return err }()},
	}

	for _, tc := range checks {
		if tc.err == nil {
			t.Errorf("%s: expected validation error, got nil", tc.name)
		}
	}

	// Secret.UnmarshalJSON null and invalid JSON handling.
	var sec asaas.Secret
	if err := json.Unmarshal([]byte("null"), &sec); err != nil || !sec.IsZero() {
		t.Fatalf("Secret UnmarshalJSON(null): zero=%v, err=%v", sec.IsZero(), err)
	}
	if err := json.Unmarshal([]byte("123"), &sec); err == nil {
		t.Fatal("Secret UnmarshalJSON(123): expected error")
	}
}

// TestAccountCreateWebhooksWireAuthToken proves that Accounts.Create sends the
// real webhook AuthToken on the wire (and omits it when empty) rather than
// sending "[REDACTED]", while json.Marshal still redacts it.
func TestAccountCreateWebhooksWireAuthToken(t *testing.T) {
	t.Parallel()

	const rawToken = "whsec_real_subaccount_token_123"
	var gotBody []byte
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"object":"account","id":"acc_1","name":"Sub"}`)
	})

	req := asaas.AccountCreate{
		Name:          "Sub Ltd",
		Email:         "sub@example.com",
		CPFCNPJ:       "11222333000181",
		MobilePhone:   "11999999999",
		IncomeValue:   mustBRL(t, 500000),
		Address:       "Rua A",
		AddressNumber: "10",
		Province:      "Centro",
		PostalCode:    "01001000",
		Webhooks: []asaas.WebhookConfigCreate{
			{
				Name:      "Events",
				URL:       "https://example.com/hook",
				Email:     "ops@example.com",
				Enabled:   true,
				SendType:  asaas.WebhookSendTypeSequentially,
				AuthToken: asaas.NewSecret(rawToken),
				Events:    []asaas.WebhookEventType{asaas.WebhookEventPaymentReceived},
			},
			{
				Name:     "NoAuth",
				URL:      "https://example.com/hook2",
				Email:    "ops@example.com",
				Enabled:  true,
				SendType: asaas.WebhookSendTypeSequentially,
				Events:   []asaas.WebhookEventType{asaas.WebhookEventPaymentCreated},
			},
		},
	}

	pubJSON, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("json.Marshal(AccountCreate): %v", err)
	}
	if strings.Contains(string(pubJSON), rawToken) {
		t.Fatalf("json.Marshal(AccountCreate) leaked webhook AuthToken: %s", pubJSON)
	}

	if _, _, err := c.Accounts.Create(t.Context(), req); err != nil {
		t.Fatalf("Accounts.Create: %v", err)
	}

	var decoded struct {
		Webhooks []map[string]any `json:"webhooks"`
	}
	if err := json.Unmarshal(gotBody, &decoded); err != nil {
		t.Fatalf("unmarshal sent body: %v", err)
	}
	if len(decoded.Webhooks) != 2 {
		t.Fatalf("sent %d webhooks, want 2", len(decoded.Webhooks))
	}
	if got := decoded.Webhooks[0]["authToken"]; got != rawToken {
		t.Errorf("webhooks[0].authToken = %v, want %q", got, rawToken)
	}
	if got, exists := decoded.Webhooks[1]["authToken"]; exists {
		t.Errorf("webhooks[1].authToken should be omitted when zero, got %v", got)
	}
}

// TestAccountDocumentResponsibleUnmarshalJSON verifies that
// [asaas.AccountDocumentResponsible] accepts type as a JSON string, an array of
// strings, null, or omitted, while rejecting incompatible JSON types.
func TestAccountDocumentResponsibleUnmarshalJSON(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		input    string
		wantName string
		wantType []string
		wantNil  bool
		wantErr  bool
	}{
		{
			name:     "string",
			input:    `{"name":"John Doe","type":"ASSOCIATION"}`,
			wantName: "John Doe",
			wantType: []string{"ASSOCIATION"},
		},
		{
			name:     "empty_string",
			input:    `{"name":"John Doe","type":""}`,
			wantName: "John Doe",
			wantType: []string{""},
		},
		{
			name:     "array",
			input:    `{"name":"Jane Doe","type":["ASSOCIATION","PARTNER"]}`,
			wantName: "Jane Doe",
			wantType: []string{"ASSOCIATION", "PARTNER"},
		},
		{
			name:     "empty_array",
			input:    `{"name":"Jane Doe","type":[]}`,
			wantName: "Jane Doe",
			wantType: []string{},
		},
		{
			name:     "null_type",
			input:    `{"name":"John Doe","type":null}`,
			wantName: "John Doe",
			wantNil:  true,
		},
		{
			name:     "missing_type",
			input:    `{"name":"John Doe"}`,
			wantName: "John Doe",
			wantNil:  true,
		},
		{
			name:    "top_level_null",
			input:   `null`,
			wantNil: true,
		},
		{
			name:    "invalid_number",
			input:   `{"name":"John Doe","type":123}`,
			wantErr: true,
		},
		{
			name:    "invalid_object",
			input:   `{"name":"John Doe","type":{"role":"PARTNER"}}`,
			wantErr: true,
		},
		{
			name:    "invalid_json",
			input:   `{`,
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var got asaas.AccountDocumentResponsible
			err := json.Unmarshal([]byte(tc.input), &got)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("json.Unmarshal(%s) = nil, want error", tc.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("json.Unmarshal(%s) error = %v", tc.input, err)
			}
			if got.Name != tc.wantName {
				t.Errorf("Name = %q, want %q", got.Name, tc.wantName)
			}
			if tc.wantNil {
				if got.Type != nil {
					t.Errorf("Type = %#v, want nil", got.Type)
				}
				return
			}
			if got.Type == nil {
				t.Fatalf("Type = nil, want %#v", tc.wantType)
			}
			if !slices.Equal(got.Type, tc.wantType) {
				t.Errorf("Type = %#v, want %#v", got.Type, tc.wantType)
			}
		})
	}
}

// TestMyAccountListDocumentsResponsibleTypeFormats verifies that
// MyAccount.ListDocuments decodes live-style string and schema-style array
// values for responsible.type in the same response.
func TestMyAccountListDocumentsResponsibleTypeFormats(t *testing.T) {
	t.Parallel()

	srv := newEndpointServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/myAccount/documents" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"rejectReasons": "",
			"data": [
				{
					"id": "doc_1",
					"status": "NOT_SENT",
					"type": "IDENTIFICATION",
					"title": "Documento de identificacao",
					"responsible": {"name": "Owner", "type": "ASAAS_ACCOUNT_OWNER"}
				},
				{
					"id": "doc_2",
					"status": "NOT_SENT",
					"type": "SOCIAL_CONTRACT",
					"title": "Contrato social",
					"responsible": {"name": "Partner", "type": ["LIMITED_COMPANY", "PARTNER"]}
				},
				{
					"id": "doc_3",
					"status": "NOT_SENT",
					"type": "CUSTOM",
					"title": "Outro",
					"responsible": {"name": "None", "type": null}
				}
			]
		}`))
	})

	c, err := asaas.NewClient(
		asaas.WithBaseURL(srv.URL),
		asaas.WithAuth(asaas.APIKeyAuth(asaas.NewSecret("$aact_hmlg_test"))),
		asaas.WithEnvironment(asaas.Sandbox),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	got, _, err := c.MyAccount.ListDocuments(t.Context())
	if err != nil {
		t.Fatalf("MyAccount.ListDocuments: %v", err)
	}
	if len(got.Data) != 3 {
		t.Fatalf("len(Data) = %d, want 3", len(got.Data))
	}
	if !slices.Equal(got.Data[0].Responsible.Type, []string{"ASAAS_ACCOUNT_OWNER"}) {
		t.Errorf("Data[0].Responsible.Type = %#v, want [ASAAS_ACCOUNT_OWNER]", got.Data[0].Responsible.Type)
	}
	if !slices.Equal(got.Data[1].Responsible.Type, []string{"LIMITED_COMPANY", "PARTNER"}) {
		t.Errorf("Data[1].Responsible.Type = %#v, want [LIMITED_COMPANY PARTNER]", got.Data[1].Responsible.Type)
	}
	if got.Data[2].Responsible.Type != nil {
		t.Errorf("Data[2].Responsible.Type = %#v, want nil", got.Data[2].Responsible.Type)
	}
}
