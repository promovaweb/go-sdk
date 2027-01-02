package asaasmcp_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/asaas"
	asaasmcp "github.com/promovaweb/go-sdk/connectors/asaas/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
)

// discoverAsaasOperations inspects *asaas.Client via reflection across all 26
// services (including sub-services Payments.Lean, Pix.Automatic, Pix.Recurring),
// skipping All* pagination iterators and SavePaymentBook disk-save wrappers.
func discoverAsaasOperations() map[string]struct{} {
	out := make(map[string]struct{})
	var walk func(prefix string, t reflect.Type)
	walk = func(prefix string, t reflect.Type) {
		if t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
		for i := range t.NumField() {
			f := t.Field(i)
			if !f.IsExported() || f.Type.Kind() != reflect.Pointer {
				continue
			}
			svcName := f.Name
			if prefix != "" {
				svcName = prefix + "." + f.Name
			}
			for m := range f.Type.NumMethod() {
				meth := f.Type.Method(m)
				if !meth.IsExported() || strings.HasPrefix(meth.Name, "All") || meth.Name == "SavePaymentBook" {
					continue
				}
				out[svcName+"."+meth.Name] = struct{}{}
			}
			// Recurse into sub-services such as Payments.Lean, Pix.Automatic, Pix.Recurring.
			if f.Type.Elem().Kind() == reflect.Struct {
				walk(svcName, f.Type.Elem())
			}
		}
	}
	walk("", reflect.TypeFor[asaas.Client]())
	return out
}

// TestCatalogCoversAllClientOperationsAndRoutes proves by reflection that all
// 224 exported Asaas SDK operations appear in OperationCatalog() and that every
// exposed entry resolves to a real MCP tool hitting its expected HTTP method
// and route on a simulated Asaas server.
func TestCatalogCoversAllClientOperationsAndRoutes(t *testing.T) {
	t.Parallel()

	discovered := discoverAsaasOperations()
	if len(discovered) != 224 {
		t.Fatalf("expected 224 exported Asaas SDK operations, discovered %d", len(discovered))
	}

	catalog := asaasmcp.OperationCatalog()
	seen := make(map[string]asaasmcp.CatalogEntry, len(catalog))
	exposedCount := 0
	excludedCount := 0
	groupSet := make(map[string]struct{})

	for _, entry := range catalog {
		key := entry.Service + "." + entry.Method
		if _, dup := seen[key]; dup {
			t.Fatalf("duplicate catalog entry: %s", key)
		}
		seen[key] = entry
		if entry.ExcludedReason != "" {
			if entry.Group != "" || entry.Tool != "" {
				t.Fatalf("excluded entry %s must not set Group or Tool", key)
			}
			excludedCount++
			continue
		}
		if entry.Group == "" || entry.Tool == "" {
			t.Fatalf("exposed entry %s must set both Group and Tool", key)
		}
		groupSet[entry.Group] = struct{}{}
		exposedCount++
	}

	for key := range discovered {
		if _, ok := seen[key]; !ok {
			t.Fatalf("SDK operation missing from OperationCatalog(): %s", key)
		}
	}
	for key := range seen {
		if _, ok := discovered[key]; !ok {
			t.Fatalf("OperationCatalog() contains unknown SDK operation: %s", key)
		}
	}
	if exposedCount+excludedCount != 224 {
		t.Fatalf("expected 224 total operations, got %d exposed + %d excluded", exposedCount, excludedCount)
	}

	// Recording fake Asaas server returning valid JSON for every route.
	var mu sync.Mutex
	var recorded []string
	record := func(method, path string) {
		mu.Lock()
		recorded = append(recorded, method+" "+path)
		mu.Unlock()
	}
	resetRecorded := func() {
		mu.Lock()
		recorded = nil
		mu.Unlock()
	}
	hasHit := func(wantMethod, wantPathSubstr string) bool {
		mu.Lock()
		defer mu.Unlock()
		for _, r := range recorded {
			if strings.HasPrefix(r, wantMethod+" ") && strings.Contains(r, wantPathSubstr) {
				return true
			}
		}
		return false
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		record(r.Method, r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		p := strings.TrimSuffix(r.URL.Path, "/")
		switch {
		case p == "/v3/finance/balance":
			_, _ = w.Write([]byte(`{"balance":1000.00}`))
		case p == "/v3/finance/payment/statistics":
			_, _ = w.Write([]byte(`{"quantity":1,"value":100.00,"netValue":95.00}`))
		case p == "/v3/finance/split/statistics":
			_, _ = w.Write([]byte(`{"income":10.00,"value":5.00}`))
		case p == "/v3/financialTransactions":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":1,"limit":20,"offset":0,"data":[{"id":"tx_1","value":100.00,"balance":1000.00,"type":"PAYMENT_RECEIVED","date":"2027-01-01","description":"Ok"}]}`))
		case p == "/v3/customers/cus_1":
			_, _ = w.Write([]byte(`{"id":"cus_1","name":"Maria","cpfCnpj":"12345678909","notificationDisabled":true}`))
		case p == "/v3/customers/cus_1/restore":
			_, _ = w.Write([]byte(`{"id":"cus_1","name":"Maria","cpfCnpj":"12345678909","notificationDisabled":true}`))
		case p == "/v3/customers/cus_1/notifications":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":0,"limit":20,"offset":0,"data":[]}`))
		case p == "/v3/customers" && r.Method == http.MethodPost:
			_, _ = w.Write([]byte(`{"id":"cus_1","name":"Maria","cpfCnpj":"12345678909","notificationDisabled":true}`))
		case p == "/v3/customers":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":0,"limit":20,"offset":0,"data":[]}`))
		case p == "/v3/notifications/batch":
			_, _ = w.Write([]byte(`{"notifications":[{"id":"not_1","enabled":true}]}`))
		case strings.HasPrefix(p, "/v3/notifications/"):
			_, _ = w.Write([]byte(`{"id":"not_1","enabled":true}`))
		case p == "/v3/payments/pay_1/status":
			_, _ = w.Write([]byte(`{"status":"RECEIVED"}`))
		case p == "/v3/payments/pay_1/billingInfo":
			_, _ = w.Write([]byte(`{}`))
		case p == "/v3/payments/pay_1/viewingInfo":
			_, _ = w.Write([]byte(`{}`))
		case p == "/v3/payments/pay_1/pixQrCode":
			_, _ = w.Write([]byte(`{"payload":"000201","expirationDate":"2027-01-02"}`))
		case p == "/v3/payments/pay_1/identificationField":
			_, _ = w.Write([]byte(`{"identificationField":"12345","nossoNumero":"1","barCode":"12345"}`))
		case p == "/v3/payments/pay_1/refunds" || p == "/v3/payments/pay_1/contractualEffectRestrictions":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":0,"limit":20,"offset":0,"data":[]}`))
		case p == "/v3/payments/pay_1/bankSlip/refund":
			_, _ = w.Write([]byte(`{"requestUrl":"https://asaas.com/refund"}`))
		case p == "/v3/payments/limits":
			_, _ = w.Write([]byte(`{"creation":{"daily":{"limit":100,"used":1,"wasReached":false}}}`))
		case p == "/v3/payments/simulate":
			_, _ = w.Write([]byte(`{"value":100.00}`))
		case strings.HasPrefix(p, "/v3/payments/splits/paid/spl_1") || strings.HasPrefix(p, "/v3/payments/splits/received/spl_1"):
			_, _ = w.Write([]byte(`{"id":"spl_1","status":"DONE"}`))
		case strings.HasPrefix(p, "/v3/payments/splits/"):
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":0,"limit":20,"offset":0,"data":[]}`))
		case strings.HasPrefix(p, "/v3/payments/pay_1") && r.Method == http.MethodDelete:
			_, _ = w.Write([]byte(`{"id":"pay_1","deleted":true}`))
		case strings.HasPrefix(p, "/v3/payments/pay_1") || (p == "/v3/payments" && r.Method == http.MethodPost):
			_, _ = w.Write([]byte(`{"id":"pay_1","customer":"cus_1","status":"PENDING","billingType":"PIX","value":100.00,"dueDate":"2027-01-20"}`))
		case p == "/v3/payments":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":0,"limit":20,"offset":0,"data":[]}`))
		case strings.HasPrefix(p, "/v3/lean/payments/pay_1") && r.Method == http.MethodDelete:
			_, _ = w.Write([]byte(`{"id":"pay_1","deleted":true}`))
		case strings.HasPrefix(p, "/v3/lean/payments/pay_1") || (p == "/v3/lean/payments" && r.Method == http.MethodPost):
			_, _ = w.Write([]byte(`{"id":"pay_1","customerId":"cus_1","status":"PENDING","billingType":"PIX","value":100.00,"dueDate":"2027-01-20"}`))
		case p == "/v3/lean/payments":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":0,"limit":20,"offset":0,"data":[]}`))
		case p == "/v3/creditCard/preAuthorization/config":
			_, _ = w.Write([]byte(`{"daysToExpire":7}`))
		case p == "/v3/installments/inst_1/payments" && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":0,"limit":20,"offset":0,"data":[]}`))
		case p == "/v3/installments/inst_1/payments" && r.Method == http.MethodDelete:
			_, _ = w.Write([]byte(`{"deleted":true}`))
		case p == "/v3/installments/inst_1" && r.Method == http.MethodDelete:
			_, _ = w.Write([]byte(`{"id":"inst_1","deleted":true}`))
		case strings.HasPrefix(p, "/v3/installments/inst_1") || (p == "/v3/installments" && r.Method == http.MethodPost):
			_, _ = w.Write([]byte(`{"id":"inst_1","customer":"cus_1","billingType":"PIX","installmentCount":3,"value":300.00}`))
		case p == "/v3/installments":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":0,"limit":20,"offset":0,"data":[]}`))
		case p == "/v3/subscriptions/sub_1/payments" || p == "/v3/subscriptions/sub_1/invoices":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":0,"limit":20,"offset":0,"data":[]}`))
		case p == "/v3/subscriptions/sub_1/invoiceSettings" && r.Method == http.MethodDelete:
			_, _ = w.Write([]byte(`{"id":"sub_1","deleted":true}`))
		case p == "/v3/subscriptions/sub_1/invoiceSettings":
			_, _ = w.Write([]byte(`{"effectiveDatePeriod":"ON_PAYMENT_CONFIRMATION"}`))
		case p == "/v3/subscriptions/sub_1" && r.Method == http.MethodDelete:
			_, _ = w.Write([]byte(`{"id":"sub_1","deleted":true}`))
		case strings.HasPrefix(p, "/v3/subscriptions/sub_1") || (p == "/v3/subscriptions" && r.Method == http.MethodPost):
			_, _ = w.Write([]byte(`{"id":"sub_1","customer":"cus_1","status":"ACTIVE","billingType":"PIX","cycle":"MONTHLY","value":99.90,"nextDueDate":"2027-02-01"}`))
		case p == "/v3/subscriptions":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":0,"limit":20,"offset":0,"data":[]}`))
		case p == "/v3/paymentLinks/pl_1/images" && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":0,"limit":20,"offset":0,"data":[]}`))
		case strings.HasPrefix(p, "/v3/paymentLinks/pl_1/images/img_1") && r.Method == http.MethodDelete:
			_, _ = w.Write([]byte(`{"id":"img_1","deleted":true}`))
		case strings.HasPrefix(p, "/v3/paymentLinks/pl_1/images/img_1"):
			_, _ = w.Write([]byte(`{"id":"img_1","main":true}`))
		case p == "/v3/paymentLinks/pl_1" && r.Method == http.MethodDelete:
			_, _ = w.Write([]byte(`{"id":"pl_1","deleted":true}`))
		case strings.HasPrefix(p, "/v3/paymentLinks/pl_1") || (p == "/v3/paymentLinks" && r.Method == http.MethodPost):
			_, _ = w.Write([]byte(`{"id":"pl_1","name":"Link","active":true,"billingType":"PIX","chargeType":"DETACHED"}`))
		case p == "/v3/paymentLinks":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":0,"limit":20,"offset":0,"data":[]}`))
		case strings.HasPrefix(p, "/v3/checkouts"):
			_, _ = w.Write([]byte(`{"id":"chk_1","status":"ACTIVE"}`))
		case p == "/v3/pix/addressKeys" && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":0,"limit":20,"offset":0,"data":[]}`))
		case strings.HasPrefix(p, "/v3/pix/addressKeys"):
			_, _ = w.Write([]byte(`{"id":"key_1","type":"EVP","status":"ACTIVE"}`))
		case p == "/v3/pix/qrCodes/static/qr_1" && r.Method == http.MethodDelete:
			_, _ = w.Write([]byte(`{"id":"qr_1","deleted":true}`))
		case p == "/v3/pix/qrCodes/static":
			_, _ = w.Write([]byte(`{"id":"qr_1","payload":"000201"}`))
		case p == "/v3/pix/qrCodes/decode":
			_, _ = w.Write([]byte(`{"payload":"000201","pixKey":"a@b.com","receiver":{"name":"Dest","cpfCnpj":"12345678909"}}`))
		case p == "/v3/pix/qrCodes/pay":
			_, _ = w.Write([]byte(`{"id":"ptx_1","value":50.00,"status":"DONE"}`))
		case p == "/v3/pix/transactions" && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":0,"limit":20,"offset":0,"data":[]}`))
		case strings.HasPrefix(p, "/v3/pix/transactions"):
			_, _ = w.Write([]byte(`{"id":"ptx_1","value":50.00,"status":"DONE"}`))
		case p == "/v3/pix/tokenBucket/addressKey":
			_, _ = w.Write([]byte(`{"capacity":10,"remaining":10}`))
		case p == "/v3/pix/automatic/authorizations" && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":0,"limit":20,"offset":0,"data":[]}`))
		case strings.HasPrefix(p, "/v3/pix/automatic/authorizations"):
			_, _ = w.Write([]byte(`{"id":"auth_1","status":"ACTIVE"}`))
		case p == "/v3/pix/automatic/paymentInstructions" && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":0,"limit":20,"offset":0,"data":[]}`))
		case strings.HasPrefix(p, "/v3/pix/automatic/paymentInstructions/inst_1/retries"):
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		case strings.HasPrefix(p, "/v3/pix/automatic/paymentInstructions"):
			_, _ = w.Write([]byte(`{"id":"inst_1","status":"SCHEDULED"}`))
		case p == "/v3/pix/transactions/recurrings/rec_1/items" || (p == "/v3/pix/transactions/recurrings" && r.Method == http.MethodGet):
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":0,"limit":20,"offset":0,"data":[]}`))
		case strings.HasPrefix(p, "/v3/pix/transactions/recurrings"):
			_, _ = w.Write([]byte(`{"id":"rec_1","status":"ACTIVE"}`))
		case strings.HasPrefix(p, "/v3/transfers/tr_1") || (p == "/v3/transfers" && r.Method == http.MethodPost):
			_, _ = w.Write([]byte(`{"id":"tr_1","value":100.00,"status":"PENDING","operationType":"PIX"}`))
		case p == "/v3/transfers":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":0,"limit":20,"offset":0,"data":[]}`))
		case p == "/v3/bill/simulate":
			_, _ = w.Write([]byte(`{"minimumScheduleDate":"2027-01-02"}`))
		case strings.HasPrefix(p, "/v3/bill/bill_1") || (p == "/v3/bill" && r.Method == http.MethodPost):
			_, _ = w.Write([]byte(`{"id":"bill_1","value":100.00,"status":"PENDING"}`))
		case p == "/v3/bill":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":0,"limit":20,"offset":0,"data":[]}`))
		case p == "/v3/anticipations/simulate":
			_, _ = w.Write([]byte(`{"value":100.00,"netValue":95.00,"fee":5.00}`))
		case p == "/v3/anticipations/limits":
			_, _ = w.Write([]byte(`{}`))
		case p == "/v3/anticipations/configurations":
			_, _ = w.Write([]byte(`{"creditCardAutomaticEnabled":false}`))
		case strings.HasPrefix(p, "/v3/anticipations/ant_1") || (p == "/v3/anticipations" && r.Method == http.MethodPost):
			_, _ = w.Write([]byte(`{"id":"ant_1","status":"PENDING","value":100.00}`))
		case p == "/v3/anticipations":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":0,"limit":20,"offset":0,"data":[]}`))
		case strings.HasPrefix(p, "/v3/invoices/inv_1") || (p == "/v3/invoices" && r.Method == http.MethodPost):
			_, _ = w.Write([]byte(`{"id":"inv_1","status":"SCHEDULED","value":100.00,"effectiveDate":"2027-01-20","serviceDescription":"Svc","observations":"Obs"}`))
		case p == "/v3/invoices":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":0,"limit":20,"offset":0,"data":[]}`))
		case strings.HasPrefix(p, "/v3/fiscalInfo/services") ||
			strings.HasPrefix(p, "/v3/fiscalInfo/nbsCodes") ||
			strings.HasPrefix(p, "/v3/fiscalInfo/federalServiceCodes") ||
			strings.HasPrefix(p, "/v3/fiscalInfo/operationIndicatorCodes") ||
			strings.HasPrefix(p, "/v3/fiscalInfo/taxClassificationCodes") ||
			strings.HasPrefix(p, "/v3/fiscalInfo/taxSituationCodes"):
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":0,"limit":20,"offset":0,"data":[]}`))
		case strings.HasPrefix(p, "/v3/fiscalInfo"):
			_, _ = w.Write([]byte(`{"email":"fiscal@example.com"}`))
		case p == "/v3/webhooks/wh_1/removeBackoff":
			_, _ = w.Write([]byte(`{}`))
		case p == "/v3/webhooks/wh_1" && r.Method == http.MethodDelete:
			_, _ = w.Write([]byte(`{"id":"wh_1","deleted":true}`))
		case strings.HasPrefix(p, "/v3/webhooks/wh_1") || (p == "/v3/webhooks" && r.Method == http.MethodPost):
			_, _ = w.Write([]byte(`{"id":"wh_1","name":"Hook","url":"https://example.com/hook/secret","email":"a@b.com","enabled":true,"sendType":"SEQUENTIALLY","events":["PAYMENT_RECEIVED"]}`))
		case p == "/v3/webhooks":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":0,"limit":20,"offset":0,"data":[]}`))
		case strings.HasPrefix(p, "/v3/myAccount"):
			_, _ = w.Write([]byte(`{"status":"APPROVED"}`))
		case p == "/v3/paymentDunnings/dun_1/cancel" || p == "/v3/paymentDunnings/dun_1":
			_, _ = w.Write([]byte(`{"id":"dun_1","status":"PENDING"}`))
		case p == "/v3/paymentDunnings/simulate":
			_, _ = w.Write([]byte(`{"payment":"pay_1"}`))
		case strings.HasPrefix(p, "/v3/paymentDunnings"):
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":0,"limit":20,"offset":0,"data":[]}`))
		case p == "/v3/creditBureauReport/rep_1" || (p == "/v3/creditBureauReport" && r.Method == http.MethodPost):
			_, _ = w.Write([]byte(`{"id":"rep_1"}`))
		case p == "/v3/creditBureauReport":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":0,"limit":20,"offset":0,"data":[]}`))
		case p == "/v3/payments/pay_1/chargeback":
			_, _ = w.Write([]byte(`{"id":"cb_1","status":"REQUESTED"}`))
		case p == "/v3/chargebacks":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":0,"limit":20,"offset":0,"data":[]}`))
		case strings.HasPrefix(p, "/v3/mobilePhoneRecharges/119"):
			_, _ = w.Write([]byte(`{"name":"Vivo"}`))
		case strings.HasPrefix(p, "/v3/mobilePhoneRecharges/rec_1") || (p == "/v3/mobilePhoneRecharges" && r.Method == http.MethodPost):
			_, _ = w.Write([]byte(`{"id":"rec_1","value":30.00,"status":"PENDING"}`))
		case p == "/v3/mobilePhoneRecharges":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":0,"limit":20,"offset":0,"data":[]}`))
		case strings.HasPrefix(p, "/v3/sandbox/"):
			_, _ = w.Write([]byte(`{"id":"pay_1","customer":"cus_1","status":"RECEIVED","billingType":"PIX","value":100.00,"dueDate":"2027-01-20"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"errors":[{"code":"not_found","description":"` + p + `"}]}`))
		}
	}))
	defer ts.Close()

	reg := asaasmcp.NewAccountRegistry()
	if err := reg.Register("local", newTestAccount("sb", "Sandbox", asaas.Sandbox, ts)); err != nil {
		t.Fatalf("Register: %v", err)
	}

	allGroups := make([]string, 0, len(groupSet))
	for g := range groupSet {
		allGroups = append(allGroups, g)
	}

	srv, err := asaasmcp.NewServer(reg, []sdkmcp.Option{
		sdkmcp.AllowWrite(),
		sdkmcp.AllowDelete(),
		sdkmcp.WithGroups(allGroups...),
		sdkmcp.WithIncludeDefault(),
	}, asaasmcp.WithMoneyOut(), asaasmcp.WithWebhookHosts("example.com"))
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	h := mustHarness(t, srv)
	ctx := context.Background()
	listed, err := h.ListTools(ctx)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	mcptest.AssertAllToolsAnnotated(t, listed)
	toolSet := make(map[string]struct{}, len(listed))
	for _, tl := range listed {
		toolSet[tl.Name] = struct{}{}
	}

	type opRoute struct {
		args       map[string]any
		wantMethod string
		wantPath   string
	}
	routes := map[string]opRoute{
		// Anticipations
		"Anticipations.Cancel":              {map[string]any{"anticipation_id": "ant_1"}, "POST", "/v3/anticipations/ant_1/cancel"},
		"Anticipations.Create":              {map[string]any{"payment_id": "pay_1"}, "POST", "/v3/anticipations"},
		"Anticipations.Get":                 {map[string]any{"kind": "get", "anticipation_id": "ant_1"}, "GET", "/v3/anticipations/ant_1"},
		"Anticipations.GetConfiguration":    {map[string]any{"kind": "configuration"}, "GET", "/v3/anticipations/configurations"},
		"Anticipations.Limits":              {map[string]any{"kind": "limits"}, "GET", "/v3/anticipations/limits"},
		"Anticipations.List":                {map[string]any{"kind": "list"}, "GET", "/v3/anticipations"},
		"Anticipations.Simulate":            {map[string]any{"kind": "simulate", "payment_id": "pay_1"}, "POST", "/v3/anticipations/simulate"},
		"Anticipations.UpdateConfiguration": {map[string]any{"credit_card_automatic_enabled": true}, "PUT", "/v3/anticipations/configurations"},

		// Bills
		"Bills.Cancel":   {map[string]any{"bill_id": "bill_1"}, "POST", "/v3/bill/bill_1/cancel"},
		"Bills.Create":   {map[string]any{"identification_field": "12345", "value": "100.00"}, "POST", "/v3/bill"},
		"Bills.Get":      {map[string]any{"bill_id": "bill_1"}, "GET", "/v3/bill/bill_1"},
		"Bills.List":     {map[string]any{}, "GET", "/v3/bill"},
		"Bills.Simulate": {map[string]any{"identification_field": "12345"}, "POST", "/v3/bill/simulate"},

		// Chargebacks
		"Chargebacks.GetByPayment": {map[string]any{"payment_id": "pay_1"}, "GET", "/v3/payments/pay_1/chargeback"},
		"Chargebacks.List":         {map[string]any{}, "GET", "/v3/chargebacks"},

		// Checkouts
		"Checkouts.Cancel": {map[string]any{"checkout_id": "chk_1"}, "POST", "/v3/checkouts/chk_1/cancel"},
		"Checkouts.Create": {map[string]any{"item_name": "Plano", "value": "100.00", "success_url": "https://example.com/ok", "cancel_url": "https://example.com/cancel", "expired_url": "https://example.com/exp"}, "POST", "/v3/checkouts"},

		// CreditBureau
		"CreditBureau.Create": {map[string]any{"customer_id": "cus_1"}, "POST", "/v3/creditBureauReport"},
		"CreditBureau.Get":    {map[string]any{"report_id": "rep_1"}, "GET", "/v3/creditBureauReport/rep_1"},
		"CreditBureau.List":   {map[string]any{}, "GET", "/v3/creditBureauReport"},

		// CreditCards
		"CreditCards.GetPreAuthorizationConfig":    {map[string]any{"kind": "card_pre_auth"}, "GET", "/v3/creditCard/preAuthorization/config"},
		"CreditCards.UpdatePreAuthorizationConfig": {map[string]any{"days_to_expire": 7}, "POST", "/v3/creditCard/preAuthorization/config"},

		// Customers
		"Customers.Create":            {map[string]any{"name": "Maria", "cpf_cnpj": "12345678909"}, "POST", "/v3/customers"},
		"Customers.Delete":            {map[string]any{"customer_id": "cus_1"}, "DELETE", "/v3/customers/cus_1"},
		"Customers.Get":               {map[string]any{"customer_id": "cus_1"}, "GET", "/v3/customers/cus_1"},
		"Customers.List":              {map[string]any{}, "GET", "/v3/customers"},
		"Customers.ListNotifications": {map[string]any{"customer_id": "cus_1", "include_notifications": true}, "GET", "/v3/customers/cus_1/notifications"},
		"Customers.Restore":           {map[string]any{"customer_id": "cus_1"}, "POST", "/v3/customers/cus_1/restore"},
		"Customers.Update":            {map[string]any{"customer_id": "cus_1", "email": "m@e.com"}, "PUT", "/v3/customers/cus_1"},

		// Dunnings
		"Dunnings.Cancel":                {map[string]any{"dunning_id": "dun_1"}, "POST", "/v3/paymentDunnings/dun_1/cancel"},
		"Dunnings.Get":                   {map[string]any{"kind": "get", "dunning_id": "dun_1"}, "GET", "/v3/paymentDunnings/dun_1"},
		"Dunnings.List":                  {map[string]any{"kind": "list"}, "GET", "/v3/paymentDunnings"},
		"Dunnings.ListAvailablePayments": {map[string]any{"kind": "available_payments"}, "GET", "/v3/paymentDunnings/paymentsAvailableForDunning"},
		"Dunnings.ListHistory":           {map[string]any{"kind": "history", "dunning_id": "dun_1"}, "GET", "/v3/paymentDunnings/dun_1/history"},
		"Dunnings.ListPartialPayments":   {map[string]any{"kind": "partial_payments", "dunning_id": "dun_1"}, "GET", "/v3/paymentDunnings/dun_1/partialPayments"},
		"Dunnings.Simulate":              {map[string]any{"kind": "simulate", "payment_id": "pay_1"}, "POST", "/v3/paymentDunnings/simulate"},

		// Finance
		"Finance.Balance":           {map[string]any{}, "GET", "/v3/finance/balance"},
		"Finance.ListTransactions":  {map[string]any{}, "GET", "/v3/financialTransactions"},
		"Finance.PaymentStatistics": {map[string]any{}, "GET", "/v3/finance/payment/statistics"},
		"Finance.SplitStatistics":   {map[string]any{}, "GET", "/v3/finance/split/statistics"},

		// FiscalInfo
		"FiscalInfo.Get":                         {map[string]any{"kind": "info"}, "GET", "/v3/fiscalInfo"},
		"FiscalInfo.GetMunicipalOptions":         {map[string]any{"kind": "municipal_options"}, "GET", "/v3/fiscalInfo/municipalOptions"},
		"FiscalInfo.GetPreferences":              {map[string]any{"kind": "preferences"}, "GET", "/v3/fiscalInfo/preferences"},
		"FiscalInfo.ListFederalServiceCodes":     {map[string]any{"kind": "federal_service_codes"}, "GET", "/v3/fiscalInfo/federalServiceCodes"},
		"FiscalInfo.ListNBSCodes":                {map[string]any{"kind": "nbs_codes"}, "GET", "/v3/fiscalInfo/nbsCodes"},
		"FiscalInfo.ListOperationIndicatorCodes": {map[string]any{"kind": "operation_indicator_codes"}, "GET", "/v3/fiscalInfo/operationIndicatorCodes"},
		"FiscalInfo.ListServices":                {map[string]any{"kind": "services"}, "GET", "/v3/fiscalInfo/services"},
		"FiscalInfo.ListTaxClassificationCodes":  {map[string]any{"kind": "tax_classification_codes"}, "GET", "/v3/fiscalInfo/taxClassificationCodes"},
		"FiscalInfo.ListTaxSituationCodes":       {map[string]any{"kind": "tax_situation_codes"}, "GET", "/v3/fiscalInfo/taxSituationCodes"},
		"FiscalInfo.UpdateNationalPortal":        {map[string]any{"kind": "national_portal", "enabled": true}, "POST", "/v3/fiscalInfo/nationalPortal"},
		"FiscalInfo.UpdatePreferences":           {map[string]any{"kind": "preferences", "default_extra_observations": "Obs"}, "POST", "/v3/fiscalInfo/preferences"},

		// Installments
		"Installments.Create":         {map[string]any{"customer_id": "cus_1", "installment_count": 3, "billing_type": "PIX", "value": "100.00", "due_date": "2027-01-20"}, "POST", "/v3/installments"},
		"Installments.Delete":         {map[string]any{"installment_id": "inst_1"}, "DELETE", "/v3/installments/inst_1"},
		"Installments.DeletePayments": {map[string]any{"installment_id": "inst_1", "payments_only": true}, "DELETE", "/v3/installments/inst_1/payments"},
		"Installments.Get":            {map[string]any{"installment_id": "inst_1"}, "GET", "/v3/installments/inst_1"},
		"Installments.List":           {map[string]any{}, "GET", "/v3/installments"},
		"Installments.ListPayments":   {map[string]any{"installment_id": "inst_1", "include_payments": true}, "GET", "/v3/installments/inst_1/payments"},
		"Installments.Refund":         {map[string]any{"installment_id": "inst_1"}, "POST", "/v3/installments/inst_1/refund"},

		// Invoices
		"Invoices.Authorize": {map[string]any{"invoice_id": "inv_1"}, "POST", "/v3/invoices/inv_1/authorize"},
		"Invoices.Cancel":    {map[string]any{"invoice_id": "inv_1"}, "POST", "/v3/invoices/inv_1/cancel"},
		"Invoices.Create":    {map[string]any{"service_description": "Consultoria", "observations": "Obs", "value": "100.00", "effective_date": "2027-01-20", "municipal_service_name": "TI"}, "POST", "/v3/invoices"},
		"Invoices.Get":       {map[string]any{"invoice_id": "inv_1"}, "GET", "/v3/invoices/inv_1"},
		"Invoices.List":      {map[string]any{}, "GET", "/v3/invoices"},
		"Invoices.Update":    {map[string]any{"invoice_id": "inv_1", "observations": "Nova"}, "PUT", "/v3/invoices/inv_1"},

		// MobileRecharges
		"MobileRecharges.Cancel":       {map[string]any{"recharge_id": "rec_1"}, "POST", "/v3/mobilePhoneRecharges/rec_1/cancel"},
		"MobileRecharges.Create":       {map[string]any{"phone_number": "11999999999", "value": "30.00"}, "POST", "/v3/mobilePhoneRecharges"},
		"MobileRecharges.FindProvider": {map[string]any{"phone_number": "11999999999"}, "GET", "/v3/mobilePhoneRecharges/11999999999/provider"},
		"MobileRecharges.Get":          {map[string]any{"recharge_id": "rec_1"}, "GET", "/v3/mobilePhoneRecharges/rec_1"},
		"MobileRecharges.List":         {map[string]any{}, "GET", "/v3/mobilePhoneRecharges"},

		// MyAccount
		"MyAccount.GetAccountNumber":            {map[string]any{"kind": "account_number"}, "GET", "/v3/myAccount/accountNumber"},
		"MyAccount.GetAccountOpeningPermission": {map[string]any{"kind": "opening_permission"}, "GET", "/v3/myAccount/accountOpeningPermission"},
		"MyAccount.GetCommercialInfo":           {map[string]any{"kind": "commercial_info"}, "GET", "/v3/myAccount/commercialInfo"},
		"MyAccount.GetFees":                     {map[string]any{"kind": "fees"}, "GET", "/v3/myAccount/fees"},
		"MyAccount.GetPaymentCheckoutConfig":    {map[string]any{"kind": "checkout_config"}, "GET", "/v3/myAccount/paymentCheckoutConfig"},
		"MyAccount.GetStatus":                   {map[string]any{"kind": "status"}, "GET", "/v3/myAccount/status"},

		// Notifications
		"Notifications.Update":      {map[string]any{"customer_id": "cus_1", "notification_id": "not_1", "enabled": true}, "PUT", "/v3/notifications/not_1"},
		"Notifications.UpdateBatch": {map[string]any{"customer_id": "cus_1", "notification_id": "not_1", "batch": true, "enabled": true}, "PUT", "/v3/notifications/batch"},

		// PaymentLinks
		"PaymentLinks.Create":       {map[string]any{"name": "Link", "billing_type": "PIX", "charge_type": "DETACHED"}, "POST", "/v3/paymentLinks"},
		"PaymentLinks.Delete":       {map[string]any{"payment_link_id": "pl_1"}, "DELETE", "/v3/paymentLinks/pl_1"},
		"PaymentLinks.DeleteImage":  {map[string]any{"payment_link_id": "pl_1", "image_id": "img_1"}, "DELETE", "/v3/paymentLinks/pl_1/images/img_1"},
		"PaymentLinks.Get":          {map[string]any{"payment_link_id": "pl_1"}, "GET", "/v3/paymentLinks/pl_1"},
		"PaymentLinks.GetImage":     {map[string]any{"payment_link_id": "pl_1", "image_id": "img_1"}, "GET", "/v3/paymentLinks/pl_1/images/img_1"},
		"PaymentLinks.List":         {map[string]any{}, "GET", "/v3/paymentLinks"},
		"PaymentLinks.ListImages":   {map[string]any{"payment_link_id": "pl_1", "include_images": true}, "GET", "/v3/paymentLinks/pl_1/images"},
		"PaymentLinks.Restore":      {map[string]any{"payment_link_id": "pl_1"}, "POST", "/v3/paymentLinks/pl_1/restore"},
		"PaymentLinks.SetMainImage": {map[string]any{"payment_link_id": "pl_1", "main_image_id": "img_1"}, "PUT", "/v3/paymentLinks/pl_1/images/img_1/setAsMain"},
		"PaymentLinks.Update":       {map[string]any{"payment_link_id": "pl_1", "name": "Novo"}, "PUT", "/v3/paymentLinks/pl_1"},

		// Payments
		"Payments.BillingInfo":                       {map[string]any{"payment_id": "pay_1", "include_billing_info": true}, "GET", "/v3/payments/pay_1/billingInfo"},
		"Payments.CaptureAuthorized":                 {map[string]any{"payment_id": "pay_1"}, "POST", "/v3/payments/pay_1/captureAuthorizedPayment"},
		"Payments.Create":                            {map[string]any{"customer_id": "cus_1", "billing_type": "PIX", "value": "100.00", "due_date": "2027-01-20"}, "POST", "/v3/payments"},
		"Payments.Delete":                            {map[string]any{"payment_id": "pay_1"}, "DELETE", "/v3/payments/pay_1"},
		"Payments.Get":                               {map[string]any{"payment_id": "pay_1"}, "GET", "/v3/payments/pay_1"},
		"Payments.GetPaidSplit":                      {map[string]any{"direction": "paid", "split_id": "spl_1"}, "GET", "/v3/payments/splits/paid/spl_1"},
		"Payments.GetReceivedSplit":                  {map[string]any{"direction": "received", "split_id": "spl_1"}, "GET", "/v3/payments/splits/received/spl_1"},
		"Payments.IdentificationField":               {map[string]any{"payment_id": "pay_1", "include_boleto_line": true}, "GET", "/v3/payments/pay_1/identificationField"},
		"Payments.Limits":                            {map[string]any{"kind": "limits"}, "GET", "/v3/payments/limits"},
		"Payments.List":                              {map[string]any{}, "GET", "/v3/payments"},
		"Payments.ListContractualEffectRestrictions": {map[string]any{"payment_id": "pay_1", "kind": "restrictions"}, "GET", "/v3/payments/pay_1/contractualEffectRestrictions"},
		"Payments.ListPaidSplits":                    {map[string]any{"direction": "paid"}, "GET", "/v3/payments/splits/paid"},
		"Payments.ListReceivedSplits":                {map[string]any{"direction": "received"}, "GET", "/v3/payments/splits/received"},
		"Payments.ListRefunds":                       {map[string]any{"payment_id": "pay_1", "kind": "refunds"}, "GET", "/v3/payments/pay_1/refunds"},
		"Payments.PixQRCode":                         {map[string]any{"payment_id": "pay_1", "include_pix_qr": true}, "GET", "/v3/payments/pay_1/pixQrCode"},
		"Payments.ReceiveInCash":                     {map[string]any{"payment_id": "pay_1"}, "POST", "/v3/payments/pay_1/receiveInCash"},
		"Payments.Refund":                            {map[string]any{"payment_id": "pay_1"}, "POST", "/v3/payments/pay_1/refund"},
		"Payments.RefundBankSlip":                    {map[string]any{"payment_id": "pay_1", "bank_slip": true}, "POST", "/v3/payments/pay_1/bankSlip/refund"},
		"Payments.Restore":                           {map[string]any{"payment_id": "pay_1"}, "POST", "/v3/payments/pay_1/restore"},
		"Payments.Simulate":                          {map[string]any{"value": "100.00", "billing_types": []any{"PIX"}}, "POST", "/v3/payments/simulate"},
		"Payments.Status":                            {map[string]any{"payment_id": "pay_1", "include_status": true}, "GET", "/v3/payments/pay_1/status"},
		"Payments.UndoReceivedInCash":                {map[string]any{"payment_id": "pay_1"}, "POST", "/v3/payments/pay_1/undoReceivedInCash"},
		"Payments.Update":                            {map[string]any{"payment_id": "pay_1", "value": "120.00"}, "PUT", "/v3/payments/pay_1"},
		"Payments.ViewingInfo":                       {map[string]any{"payment_id": "pay_1", "include_viewing_info": true}, "GET", "/v3/payments/pay_1/viewingInfo"},

		// Payments.Lean
		"Payments.Lean.CaptureAuthorized":  {map[string]any{"payment_id": "pay_1", "lean": true}, "POST", "/v3/lean/payments/pay_1/captureAuthorizedPayment"},
		"Payments.Lean.Create":             {map[string]any{"customer_id": "cus_1", "billing_type": "PIX", "value": "100.00", "due_date": "2027-01-20", "lean": true}, "POST", "/v3/lean/payments"},
		"Payments.Lean.Delete":             {map[string]any{"payment_id": "pay_1", "lean": true}, "DELETE", "/v3/lean/payments/pay_1"},
		"Payments.Lean.Get":                {map[string]any{"payment_id": "pay_1", "lean": true}, "GET", "/v3/lean/payments/pay_1"},
		"Payments.Lean.List":               {map[string]any{"lean": true}, "GET", "/v3/lean/payments"},
		"Payments.Lean.ReceiveInCash":      {map[string]any{"payment_id": "pay_1", "lean": true}, "POST", "/v3/lean/payments/pay_1/receiveInCash"},
		"Payments.Lean.Refund":             {map[string]any{"payment_id": "pay_1", "lean": true}, "POST", "/v3/lean/payments/pay_1/refund"},
		"Payments.Lean.Restore":            {map[string]any{"payment_id": "pay_1", "lean": true}, "POST", "/v3/lean/payments/pay_1/restore"},
		"Payments.Lean.UndoReceivedInCash": {map[string]any{"payment_id": "pay_1", "lean": true}, "POST", "/v3/lean/payments/pay_1/undoReceivedInCash"},
		"Payments.Lean.Update":             {map[string]any{"payment_id": "pay_1", "value": "120.00", "lean": true}, "PUT", "/v3/lean/payments/pay_1"},

		// Pix
		"Pix.CancelTransaction":  {map[string]any{"kind": "transaction", "id": "ptx_1"}, "POST", "/v3/pix/transactions/ptx_1/cancel"},
		"Pix.CreateKey":          {map[string]any{"type": "EVP"}, "POST", "/v3/pix/addressKeys"},
		"Pix.CreateStaticQRCode": {map[string]any{"value": "50.00"}, "POST", "/v3/pix/qrCodes/static"},
		"Pix.DecodeQRCode":       {map[string]any{"kind": "decode_qr_code", "payload": "000201"}, "POST", "/v3/pix/qrCodes/decode"},
		"Pix.DeleteKey":          {map[string]any{"kind": "key", "id": "key_1"}, "DELETE", "/v3/pix/addressKeys/key_1"},
		"Pix.DeleteStaticQRCode": {map[string]any{"kind": "static_qr", "id": "qr_1"}, "DELETE", "/v3/pix/qrCodes/static/qr_1"},
		"Pix.GetKey":             {map[string]any{"kind": "get_key", "key_id": "key_1"}, "GET", "/v3/pix/addressKeys/key_1"},
		"Pix.GetTransaction":     {map[string]any{"transaction_id": "ptx_1"}, "GET", "/v3/pix/transactions/ptx_1"},
		"Pix.ListKeys":           {map[string]any{"kind": "list_keys"}, "GET", "/v3/pix/addressKeys"},
		"Pix.ListTransactions":   {map[string]any{}, "GET", "/v3/pix/transactions"},
		"Pix.LookupExternalKey":  {map[string]any{"kind": "lookup_external_key", "key_type": "EMAIL", "key": "a@b.com"}, "GET", "/v3/pix/addressKeys/external"},
		"Pix.PayQRCode":          {map[string]any{"payload": "000201", "value": "50.00"}, "POST", "/v3/pix/qrCodes/pay"},
		"Pix.TokenBucket":        {map[string]any{"kind": "token_bucket"}, "GET", "/v3/pix/tokenBucket/addressKey"},

		// Pix.Automatic
		"Pix.Automatic.CancelAuthorization":     {map[string]any{"action": "cancel_authorization", "id": "auth_1"}, "DELETE", "/v3/pix/automatic/authorizations/auth_1"},
		"Pix.Automatic.CreateAuthorization":     {map[string]any{"action": "create_authorization", "customer_id": "cus_1", "contract_id": "c1", "frequency": "MONTHLY", "start_date": "2027-01-20"}, "POST", "/v3/pix/automatic/authorizations"},
		"Pix.Automatic.GetAuthorization":        {map[string]any{"kind": "get_authorization", "id": "auth_1"}, "GET", "/v3/pix/automatic/authorizations/auth_1"},
		"Pix.Automatic.GetPaymentInstruction":   {map[string]any{"kind": "get_instruction", "id": "inst_1"}, "GET", "/v3/pix/automatic/paymentInstructions/inst_1"},
		"Pix.Automatic.ListAuthorizations":      {map[string]any{"kind": "list_authorizations"}, "GET", "/v3/pix/automatic/authorizations"},
		"Pix.Automatic.ListPaymentInstructions": {map[string]any{"kind": "list_instructions"}, "GET", "/v3/pix/automatic/paymentInstructions"},
		"Pix.Automatic.RetryPaymentInstruction": {map[string]any{"action": "retry_instruction", "id": "inst_1", "due_date": "2027-01-25"}, "POST", "/v3/pix/automatic/paymentInstructions/inst_1/retries"},

		// Pix.Recurring
		"Pix.Recurring.Cancel":     {map[string]any{"recurring_id": "rec_1"}, "POST", "/v3/pix/transactions/recurrings/rec_1/cancel"},
		"Pix.Recurring.CancelItem": {map[string]any{"item_id": "item_1"}, "POST", "/v3/pix/transactions/recurrings/items/item_1/cancel"},
		"Pix.Recurring.Get":        {map[string]any{"recurring_id": "rec_1"}, "GET", "/v3/pix/transactions/recurrings/rec_1"},
		"Pix.Recurring.List":       {map[string]any{}, "GET", "/v3/pix/transactions/recurrings"},
		"Pix.Recurring.ListItems":  {map[string]any{"recurring_id": "rec_1", "include_items": true}, "GET", "/v3/pix/transactions/recurrings/rec_1/items"},

		// Sandbox
		"Sandbox.ConfirmPayment":                {map[string]any{"action": "confirm_payment", "payment_id": "pay_1"}, "POST", "/v3/sandbox/payment/pay_1/confirm"},
		"Sandbox.ConfirmRefund":                 {map[string]any{"action": "confirm_refund", "payment_id": "pay_1"}, "POST", "/v3/sandbox/payment/pay_1/refund/confirm"},
		"Sandbox.FailRefund":                    {map[string]any{"action": "fail_refund", "payment_id": "pay_1"}, "POST", "/v3/sandbox/payment/pay_1/refund/fail"},
		"Sandbox.ForceOverdue":                  {map[string]any{"action": "force_overdue", "payment_id": "pay_1"}, "POST", "/v3/sandbox/payment/pay_1/overdue"},
		"Sandbox.SimulateChargeback":            {map[string]any{"action": "simulate_chargeback", "payment_id": "pay_1"}, "POST", "/v3/sandbox/payment/pay_1/chargeback"},
		"Sandbox.SimulateChargebackDispute":     {map[string]any{"action": "simulate_chargeback_dispute", "payment_id": "pay_1"}, "POST", "/v3/sandbox/payment/pay_1/chargeback/dispute"},
		"Sandbox.SimulateChargebackDisputeLose": {map[string]any{"action": "simulate_chargeback_dispute_lose", "payment_id": "pay_1"}, "POST", "/v3/sandbox/payment/pay_1/chargeback/dispute/lose"},
		"Sandbox.SimulateChargebackDisputeWin":  {map[string]any{"action": "simulate_chargeback_dispute_win", "payment_id": "pay_1"}, "POST", "/v3/sandbox/payment/pay_1/chargeback/dispute/win"},

		// Subscriptions
		"Subscriptions.Create":                {map[string]any{"customer_id": "cus_1", "billing_type": "PIX", "value": "99.90", "next_due_date": "2027-02-01", "cycle": "MONTHLY"}, "POST", "/v3/subscriptions"},
		"Subscriptions.CreateInvoiceSettings": {map[string]any{"subscription_id": "sub_1", "mode": "create", "effective_date_period": "ON_PAYMENT_CONFIRMATION"}, "POST", "/v3/subscriptions/sub_1/invoiceSettings"},
		"Subscriptions.Delete":                {map[string]any{"subscription_id": "sub_1"}, "DELETE", "/v3/subscriptions/sub_1"},
		"Subscriptions.DeleteInvoiceSettings": {map[string]any{"subscription_id": "sub_1"}, "DELETE", "/v3/subscriptions/sub_1/invoiceSettings"},
		"Subscriptions.Get":                   {map[string]any{"subscription_id": "sub_1"}, "GET", "/v3/subscriptions/sub_1"},
		"Subscriptions.GetInvoiceSettings":    {map[string]any{"subscription_id": "sub_1"}, "GET", "/v3/subscriptions/sub_1/invoiceSettings"},
		"Subscriptions.List":                  {map[string]any{}, "GET", "/v3/subscriptions"},
		"Subscriptions.ListInvoices":          {map[string]any{"subscription_id": "sub_1", "include_invoices": true}, "GET", "/v3/subscriptions/sub_1/invoices"},
		"Subscriptions.ListPayments":          {map[string]any{"subscription_id": "sub_1", "include_payments": true}, "GET", "/v3/subscriptions/sub_1/payments"},
		"Subscriptions.Update":                {map[string]any{"subscription_id": "sub_1", "status": "ACTIVE"}, "PUT", "/v3/subscriptions/sub_1"},
		"Subscriptions.UpdateInvoiceSettings": {map[string]any{"subscription_id": "sub_1", "mode": "update", "effective_date_period": "ON_PAYMENT_CONFIRMATION"}, "PUT", "/v3/subscriptions/sub_1/invoiceSettings"},

		// Transfers
		"Transfers.Cancel": {map[string]any{"transfer_id": "tr_1"}, "DELETE", "/v3/transfers/tr_1/cancel"},
		"Transfers.Create": {map[string]any{"value": "100.00", "pix_address_key": "a@b.com", "pix_address_key_type": "EMAIL"}, "POST", "/v3/transfers"},
		"Transfers.Get":    {map[string]any{"transfer_id": "tr_1"}, "GET", "/v3/transfers/tr_1"},
		"Transfers.List":   {map[string]any{}, "GET", "/v3/transfers"},

		// Webhooks
		"Webhooks.Create":        {map[string]any{"name": "Hook", "url": "https://example.com/hook", "email": "a@b.com", "events": []any{"PAYMENT_RECEIVED"}}, "POST", "/v3/webhooks"},
		"Webhooks.Delete":        {map[string]any{"webhook_id": "wh_1"}, "DELETE", "/v3/webhooks/wh_1"},
		"Webhooks.Get":           {map[string]any{"webhook_id": "wh_1"}, "GET", "/v3/webhooks/wh_1"},
		"Webhooks.List":          {map[string]any{}, "GET", "/v3/webhooks"},
		"Webhooks.RemoveBackoff": {map[string]any{"webhook_id": "wh_1"}, "POST", "/v3/webhooks/wh_1/removeBackoff"},
		"Webhooks.Update":        {map[string]any{"webhook_id": "wh_1", "enabled": false}, "PUT", "/v3/webhooks/wh_1"},
	}

	for _, entry := range catalog {
		if entry.ExcludedReason != "" {
			continue
		}
		key := entry.Service + "." + entry.Method
		if _, ok := toolSet[entry.Tool]; !ok {
			t.Fatalf("catalog entry %s points to unregistered tool %q", key, entry.Tool)
		}
		spec, ok := routes[key]
		if !ok {
			t.Fatalf("missing routing test spec for catalog entry %s", key)
		}

		resetRecorded()
		res := mustCall(t, h, entry.Tool, spec.args)
		if res.IsError {
			t.Fatalf("%s (%s) returned unexpected error: %s", key, entry.Tool, resultText(res))
		}
		decoded := decodeToolJSON(t, res)
		if tok, ok := decoded["confirm_token"].(string); ok && tok != "" {
			confirmedArgs := make(map[string]any, len(spec.args)+1)
			for k, v := range spec.args {
				confirmedArgs[k] = v
			}
			confirmedArgs["confirm_token"] = tok
			resetRecorded()
			res2 := mustCall(t, h, entry.Tool, confirmedArgs)
			if res2.IsError {
				t.Fatalf("%s (%s) confirmed call returned error: %s", key, entry.Tool, resultText(res2))
			}
		}
		if !hasHit(spec.wantMethod, spec.wantPath) {
			mu.Lock()
			got := append([]string(nil), recorded...)
			mu.Unlock()
			t.Errorf("%s (%s): expected %s %s, recorded: %v", key, entry.Tool, spec.wantMethod, spec.wantPath, got)
		}
	}
}
