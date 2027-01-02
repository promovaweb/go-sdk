package hotmartmcp_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	"github.com/promovaweb/go-sdk/connectors/hotmart"
	hotmartmcp "github.com/promovaweb/go-sdk/connectors/hotmart/mcp"
)

// newFakeHotmartServer returns an httptest.Server responding with valid JSON
// for every Hotmart API route and recording every HTTP method and path into rec.
func newFakeHotmartServer(rec *mcptest.RequestRecorder) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if rec != nil {
			rec.Record(r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		p := r.URL.Path
		switch {
		case r.Method == http.MethodGet && p == "/user/api/v1/me":
			_, _ = w.Write([]byte(`{"id":1,"ucode":"u1","name":"Produtor Teste","email":"produtor@example.com","locale":"pt-BR","timezone":"America/Sao_Paulo"}`))
		case r.Method == http.MethodGet && p == "/payments/api/v1/sales/history":
			tx := r.URL.Query().Get("transaction")
			if tx == "" {
				tx = "HP100"
			}
			saleSt := "APPROVED"
			if strings.Contains(strings.ToUpper(tx), "BILLET") {
				saleSt = "WAITING_PAYMENT"
			}
			_, _ = fmt.Fprintf(w, `{"items":[{"product":{"id":101,"name":"Curso Go"},"buyer":{"name":"Maria Silva","ucode":"b1","email":"maria@example.com"},"purchase":{"transaction":%q,"status":%q,"order_date":1735689600000,"approved_date":1735689600000,"price":{"value":197.00,"currency_code":"BRL"},"payment":{"type":"PIX","installments_number":1},"commission_as":"PRODUCER"}}],"page_info":{"results_per_page":20}}`, tx, saleSt)
		case r.Method == http.MethodGet && p == "/payments/api/v1/sales/summary":
			_, _ = w.Write([]byte(`{"items":[{"total_items":3,"total_value":{"value":591.00,"currency_code":"BRL"}}],"page_info":{"results_per_page":100}}`))
		case r.Method == http.MethodGet && p == "/payments/api/v1/sales/users":
			_, _ = w.Write([]byte(`{"items":[{"transaction":"HP100","product":{"id":101,"name":"Curso Go"},"users":[{"role":"BUYER","user":{"name":"Maria Silva","email":"maria@example.com","cellphone":"11988887777","documents":[{"value":"12345678909","type":"CPF"}]}}]}],"page_info":{}}`))
		case r.Method == http.MethodGet && p == "/payments/api/v1/sales/commissions":
			_, _ = w.Write([]byte(`{"items":[{"transaction":"HP100","product":{"id":101,"name":"Curso Go"},"commissions":[{"source":"PRODUCER","commission":{"value":170.50,"currency_code":"BRL"},"user":{"name":"Produtor Teste","ucode":"u1"}}]}],"page_info":{}}`))
		case r.Method == http.MethodGet && p == "/payments/api/v1/sales/price/details":
			_, _ = w.Write([]byte(`{"items":[{"transaction":"HP100","product":{"id":101,"name":"Curso Go"},"base":{"value":197.00,"currency_code":"BRL"},"total":{"value":197.00,"currency_code":"BRL"},"fee":{"value":19.70,"currency_code":"BRL"}}],"page_info":{}}`))
		case r.Method == http.MethodPut && strings.HasSuffix(p, "/refund"):
			_, _ = w.Write([]byte(`{"transaction":"HP100","status":"REFUNDED"}`))
		case r.Method == http.MethodPut && strings.HasSuffix(p, "/billet"):
			_, _ = w.Write([]byte(`{"transaction":"HP100","billet_url":"https://hotmart.example/billet/1","billet_barcode":"23790001","due_date":1738281600000}`))
		case r.Method == http.MethodGet && p == "/payments/api/v1/subscriptions":
			subCode := r.URL.Query().Get("subscriber_code")
			if subCode == "" {
				subCode = "SUB1"
			}
			st := "ACTIVE"
			if strings.Contains(strings.ToUpper(subCode), "CANCEL") {
				st = "CANCELLED_BY_SELLER"
			}
			_, _ = fmt.Fprintf(w, `{"items":[{"subscriber_code":%q,"subscription_id":500,"status":%q,"accession_date":1735689600000,"date_next_charge":1738281600000,"plan":{"id":10,"name":"Mensal"},"product":{"id":101,"name":"Curso Go"},"price":{"value":99.00,"currency_code":"BRL"},"subscriber":{"code":%q,"name":"Maria Silva","email":"maria@example.com"}},{"subscriber_code":"SUB501","subscription_id":501,"status":"DELAYED","accession_date":1735689600000,"date_next_charge":1738281600000,"plan":{"id":10,"name":"Mensal"},"product":{"id":101,"name":"Curso Go"},"price":{"value":99.00,"currency_code":"BRL"},"subscriber":{"code":"SUB501","name":"Carlos Souza","email":"carlos@example.com"}},{"subscriber_code":"SUB502","subscription_id":502,"status":"OVERDUE","accession_date":1735689600000,"date_next_charge":1738281600000,"plan":{"id":10,"name":"Mensal"},"product":{"id":101,"name":"Curso Go"},"price":{"value":99.00,"currency_code":"BRL"},"subscriber":{"code":"SUB502","name":"Ana Lima","email":"ana@example.com"}}],"page_info":{}}`, subCode, st, subCode)
		case r.Method == http.MethodGet && p == "/payments/api/v1/subscriptions/summary":
			_, _ = w.Write([]byte(`{"items":[{"subscriber_code":"SUB1","subscription_id":500,"status":"ACTIVE","product_id":101,"product_name":"Curso Go","subscriber":{"name":"Maria Silva","email":"maria@example.com"},"last_recurrency":{"number":2,"status":"PAID"}}],"page_info":{"total_results":1}}`))
		case r.Method == http.MethodGet && p == "/payments/api/v1/subscriptions/transactions":
			_, _ = w.Write([]byte(`{"items":[{"transaction":"HP200","subscriber_code":"SUB1","status":"APPROVED","recurrency_status":"PAID","price":{"value":99.00,"currency_code":"BRL"}}],"page_info":{}}`))
		case r.Method == http.MethodGet && strings.HasSuffix(p, "/purchases"):
			_, _ = w.Write([]byte(`[{"transaction":"HP200","status":"APPROVED","recurrency_number":2,"approved_date":1735689600000,"price":{"value":99.00,"currency_code":"BRL"},"payment_type":"CREDIT_CARD"}]`))
		case r.Method == http.MethodPost && strings.HasSuffix(p, "/cancel") && strings.Contains(p, "/SUB1/"):
			_, _ = w.Write([]byte(`{"subscriber_code":"SUB1","status":"CANCELLED_BY_SELLER"}`))
		case r.Method == http.MethodPost && p == "/payments/api/v1/subscriptions/cancel":
			_, _ = w.Write([]byte(`{"success_subscriptions":[{"subscriber_code":"SUB1","status":"CANCELLED_BY_SELLER"}],"fail_subscriptions":[]}`))
		case r.Method == http.MethodPost && strings.HasSuffix(p, "/reactivate") && strings.Contains(p, "/subscriptions/"):
			_, _ = w.Write([]byte(`{"subscriber_code":"SUB_CANCEL1","status":"ACTIVE"}`))
		case r.Method == http.MethodPost && p == "/payments/api/v1/subscriptions/reactivate":
			_, _ = w.Write([]byte(`{"success_subscriptions":[{"subscriber_code":"SUB1","status":"ACTIVE"}],"fail_subscriptions":[]}`))
		case r.Method == http.MethodPatch && strings.HasPrefix(p, "/payments/api/v1/subscriptions/"):
			_, _ = w.Write([]byte(`{"subscriber_code":"SUB1","due_day":15,"date_next_charge":1739577600000}`))
		case r.Method == http.MethodGet && p == "/payments/api/v1/subscriptions/switch-plan/plans":
			_, _ = w.Write([]byte(`{"plans":[{"name":"Annual","offer_key":"of_annual","recurrency_period":365,"price":{"value":990.00,"currency_code":"BRL"}}]}`))
		case r.Method == http.MethodPost && p == "/payments/api/v1/subscriptions/switch-plan":
			_, _ = w.Write([]byte(`{"subscriber_code":"SUB1","offer_key":"of_annual","status":"ACTIVE"}`))
		case r.Method == http.MethodPost && p == "/payments/api/v1/installments/negotiate":
			_, _ = w.Write([]byte(`{"transaction":"HP300","payment_type":"PIX","pix_code":"000201","amount":{"value":180.00,"currency_code":"BRL"},"expiration_date":1738281600000}`))
		case r.Method == http.MethodGet && p == "/payments/api/v1/link":
			_, _ = w.Write([]byte(`{"items":[{"ucode":"pl1","name":"Mentoria","status":"ACTIVE","url":"https://pay.hotmart.example/pl1?secret=1","price":{"value":197.00,"currency_code":"BRL"}}],"page_info":{}}`))
		case r.Method == http.MethodPost && p == "/payments/api/v1/link":
			_, _ = w.Write([]byte(`{"ucode":"pl2","name":"Mentoria","url":"https://pay.hotmart.example/pl2"}`))
		case r.Method == http.MethodPost && strings.HasSuffix(p, "/offer") && strings.Contains(p, "/link/"):
			_, _ = w.Write([]byte(`{"offer_code":"of1","name":"Promo","url":"https://pay.hotmart.example/of1"}`))
		case r.Method == http.MethodPost && strings.HasSuffix(p, "/plan") && strings.Contains(p, "/link/"):
			_, _ = w.Write([]byte(`{"plan_code":"pln1","name":"Mensal","periodicity":"MONTHLY","url":"https://pay.hotmart.example/pln1"}`))
		case r.Method == http.MethodPost && p == "/payments/api/v1/link/token/charge/value":
			_, _ = w.Write([]byte(`{"transaction":"HP400","status":"APPROVED","price":{"value":150.00,"currency_code":"BRL"}}`))
		case r.Method == http.MethodPost && p == "/payments/api/v1/link/token/charge/offer":
			_, _ = w.Write([]byte(`{"transaction":"HP401","status":"APPROVED","price":{"value":150.00,"currency_code":"BRL"}}`))
		case r.Method == http.MethodGet && p == "/products/api/v1/products":
			pid := int64(101)
			if rawID := r.URL.Query().Get("id"); rawID != "" {
				if parsed, err := strconv.ParseInt(rawID, 10, 64); err == nil {
					pid = parsed
				}
			}
			_, _ = fmt.Fprintf(w, `{"items":[{"id":%d,"ucode":"prod1","name":"Curso Go","status":"ACTIVE","format":"ONLINE_COURSE","is_subscription":false,"warranty_period":7}],"page_info":{}}`, pid)
		case r.Method == http.MethodGet && strings.HasSuffix(p, "/offers"):
			_, _ = w.Write([]byte(`{"items":[{"code":"of1","name":"Principal","payment_mode":"PAY_IN_FULL","price":{"value":197.00,"currency_code":"BRL"},"is_main_offer":true}],"page_info":{}}`))
		case r.Method == http.MethodGet && strings.HasSuffix(p, "/plans"):
			_, _ = w.Write([]byte(`{"items":[{"code":"pln1","name":"Mensal","periodicity":"MONTHLY","trial_period":7,"price":{"value":99.00,"currency_code":"BRL"}}],"page_info":{}}`))
		case r.Method == http.MethodPut && strings.HasPrefix(p, "/products/api/v1/product/configuration/"):
			_, _ = w.Write([]byte(`{"product_id":101,"block_transactional_emails":true}`))
		case r.Method == http.MethodGet && strings.HasPrefix(p, "/products/api/v1/coupon/product/"):
			_, _ = w.Write([]byte(`{"items":[{"id":90,"coupon_code":"PROMO20","active":true,"status":"VALID","discount":0.20,"start_date":1735689600000,"end_date":1738281600000}],"page_info":{}}`))
		case r.Method == http.MethodPost && strings.HasSuffix(p, "/coupon"):
			_, _ = w.Write([]byte(`{"id":91,"coupon_code":"PROMO20","active":true,"discount":0.20}`))
		case r.Method == http.MethodDelete && strings.HasPrefix(p, "/products/api/v1/coupon/"):
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && p == "/club/api/v1/modules":
			_, _ = w.Write([]byte(`[{"module_id":"mod1","name":"Módulo 1","sequence":1,"is_extra":false,"pages":[{"page_id":"p1","name":"Aula 1","type":"CONTENT","published":true}]}]`))
		case r.Method == http.MethodGet && strings.HasPrefix(p, "/club/api/v2/modules/"):
			_, _ = w.Write([]byte(`[{"page_id":"p1","name":"Aula 1","type":"CONTENT","published":true,"has_media":true,"total_comments":5}]`))
		case r.Method == http.MethodGet && strings.HasPrefix(p, "/club/api/v1/modules/"):
			_, _ = w.Write([]byte(`[{"page_id":"p1","name":"Aula 1","type":"CONTENT","published":true}]`))
		case r.Method == http.MethodGet && p == "/club/api/v1/users":
			_, _ = w.Write([]byte(`{"items":[{"user_id":"usr1","name":"Aluno Teste","email":"aluno@example.com","role":"STUDENT","status":"ACTIVE","access_count":10,"progress":{"completed":3,"total":10,"completed_percentage":30},"last_access_date":1735689600000}],"page_info":{}}`))
		case r.Method == http.MethodGet && strings.HasPrefix(p, "/club/api/v1/users/"):
			_, _ = w.Write([]byte(`{"lessons":[{"page_id":"p1","page_name":"Aula 1","module_name":"Módulo 1","is_completed":true,"completed_date":1735689600000}]}`))
		case r.Method == http.MethodGet && strings.HasSuffix(p, "/info") && strings.HasPrefix(p, "/events/api/v1/"):
			_, _ = w.Write([]byte(`{"id":77,"name":"Evento Go","start_date":1735689600000,"end_date":1735776000000,"location":"São Paulo","lots":[{"id":"l1","name":"Lote 1"}],"ticket_types":[{"id":"t1","name":"VIP"}]}`))
		case r.Method == http.MethodGet && strings.HasSuffix(p, "/participants"):
			_, _ = w.Write([]byte(`{"items":[{"eticket":"ET1","status":"CONFIRMED","participant_name":"Ana","participant_email":"ana@example.com","buyer_name":"Ana","buyer_email":"ana@example.com","ticket_type":"VIP","lot":"Lote 1"}],"page_info":{}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"not_found","error_description":"route not mocked"}`))
		}
	}))
}

// TestCatalogCoversAllClientOperationsAndRoutes uses reflection on
// hotmart.Client and mcptest.AssertCatalogContract to verify that all 55
// exported SDK operations are accounted for and every exposed operation hits
// its exact HTTP method and route on the fake Hotmart server.
func TestCatalogCoversAllClientOperationsAndRoutes(t *testing.T) {
	t.Parallel()

	cliType := reflect.TypeFor[hotmart.Client]()
	var discovered []string
	for i := range cliType.NumField() {
		field := cliType.Field(i)
		if !field.IsExported() || field.Type.Kind() != reflect.Pointer {
			continue
		}
		for m := range field.Type.NumMethod() {
			method := field.Type.Method(m)
			if !method.IsExported() || strings.HasPrefix(method.Name, "All") {
				continue
			}
			discovered = append(discovered, field.Name+"."+method.Name)
		}
	}
	if len(discovered) != 55 {
		t.Fatalf("expected 55 exported Hotmart SDK operations, discovered %d", len(discovered))
	}

	rec := &mcptest.RequestRecorder{}
	ts := newFakeHotmartServer(rec)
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

	srv, err := hotmartmcp.NewServer(
		reg,
		[]sdkmcp.Option{
			sdkmcp.AllowWrite(),
			sdkmcp.AllowBulkWrite(),
			sdkmcp.AllowDelete(),
			sdkmcp.WithAllGroups(),
			sdkmcp.WithGroups("money", "subscription_cancel"),
		},
		hotmartmcp.WithMoney(),
		hotmartmcp.WithSubscriptionCancel(),
	)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	ctx := context.Background()
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	rawCat := hotmartmcp.OperationCatalog()
	entries := make([]mcptest.CatalogEntry, 0, len(rawCat))
	for _, e := range rawCat {
		entries = append(entries, mcptest.CatalogEntry{
			Operation:      e.Service + "." + e.Method,
			Group:          e.Group,
			Tool:           e.Tool,
			ExcludedReason: e.ExcludedReason,
		})
	}

	probes := map[string]mcptest.RouteProbe{
		"Sales.History":                 {Arguments: map[string]any{}, Method: "GET", PathContains: "/payments/api/v1/sales/history"},
		"Sales.Summary":                 {Arguments: map[string]any{}, Method: "GET", PathContains: "/payments/api/v1/sales/summary"},
		"Sales.Users":                   {Arguments: map[string]any{}, Method: "GET", PathContains: "/payments/api/v1/sales/users"},
		"Sales.Commissions":             {Arguments: map[string]any{}, Method: "GET", PathContains: "/payments/api/v1/sales/commissions"},
		"Sales.PriceDetails":            {Arguments: map[string]any{}, Method: "GET", PathContains: "/payments/api/v1/sales/price/details"},
		"Sales.Refund":                  {Arguments: map[string]any{"transaction_code": "HP100"}, Method: "PUT", PathContains: "/payments/api/v1/sales/HP100/refund", Confirmed: true},
		"Sales.GenerateBillet":          {Arguments: map[string]any{"transaction": "HP_BILLET1", "due_date": "2027-02-10"}, Method: "PUT", PathContains: "/payments/api/v1/sales/HP_BILLET1/billet", Confirmed: true},
		"Subscriptions.List":            {Arguments: map[string]any{}, Method: "GET", PathContains: "/payments/api/v1/subscriptions"},
		"Subscriptions.Summary":         {Arguments: map[string]any{}, Method: "GET", PathContains: "/payments/api/v1/subscriptions/summary"},
		"Subscriptions.Transactions":    {Arguments: map[string]any{}, Method: "GET", PathContains: "/payments/api/v1/subscriptions/transactions"},
		"Subscriptions.Purchases":       {Arguments: map[string]any{"subscriber_code": "SUB1"}, Method: "GET", PathContains: "/payments/api/v1/subscriptions/SUB1/purchases"},
		"Subscriptions.Cancel":          {Arguments: map[string]any{"subscriber_code": "SUB1", "send_mail": true}, Method: "POST", PathContains: "/payments/api/v1/subscriptions/SUB1/cancel", Confirmed: true},
		"Subscriptions.CancelBatch":     {Arguments: map[string]any{"subscriber_codes": []any{"SUB1"}, "send_mail": false}, Method: "POST", PathContains: "/payments/api/v1/subscriptions/cancel", Confirmed: true},
		"Subscriptions.Reactivate":      {Arguments: map[string]any{"subscriber_code": "SUB_CANCEL1", "charge": false}, Method: "POST", PathContains: "/payments/api/v1/subscriptions/SUB_CANCEL1/reactivate", Confirmed: true},
		"Subscriptions.ReactivateBatch": {Arguments: map[string]any{"subscriber_codes": []any{"SUB_CANCEL1"}, "charge": false}, Method: "POST", PathContains: "/payments/api/v1/subscriptions/reactivate", Confirmed: true},
		"Subscriptions.ChangeDueDay":    {Arguments: map[string]any{"subscriber_code": "SUB1", "due_day": 15}, Method: "PATCH", PathContains: "/payments/api/v1/subscriptions/SUB1", Confirmed: true},
		"Subscriptions.ListSwitchPlans": {Arguments: map[string]any{"product_id": 101, "subscriber_code": "SUB1"}, Method: "GET", PathContains: "/payments/api/v1/subscriptions/switch-plan/plans"},
		"Subscriptions.SwitchPlan":      {Arguments: map[string]any{"subscriber_code": "SUB1", "offer_key": "of_annual"}, Method: "POST", PathContains: "/payments/api/v1/subscriptions/switch-plan", Confirmed: true},
		"Negotiate.Generate":            {Arguments: map[string]any{"subscription_id": 501, "recurrencies": []any{2, 3}, "payment_type": "PIX", "discount_type": "PERCENTAGE", "discount_value": "10.00"}, Method: "POST", PathContains: "/payments/api/v1/installments/negotiate", Confirmed: true},
		"PaymentLinks.List":             {Arguments: map[string]any{}, Method: "GET", PathContains: "/payments/api/v1/link"},
		"PaymentLinks.Create":           {Arguments: map[string]any{"name": "Mentoria", "value": "197.00", "currency": "BRL", "payment_types": []any{"PIX"}, "max_installments": 6}, Method: "POST", PathContains: "/payments/api/v1/link", Confirmed: true},
		"PaymentLinks.CreateOffer":      {Arguments: map[string]any{"payment_link_ucode": "pl1", "name": "Promo", "value": "147.00", "currency": "BRL"}, Method: "POST", PathContains: "/payments/api/v1/link/pl1/offer", Confirmed: true},
		"PaymentLinks.CreatePlan":       {Arguments: map[string]any{"payment_link_ucode": "pl1", "name": "Mensal", "periodicity": "MONTHLY", "value": "99.00", "currency": "BRL", "trial_period": 7}, Method: "POST", PathContains: "/payments/api/v1/link/pl1/plan", Confirmed: true},
		"Products.List":                 {Arguments: map[string]any{}, Method: "GET", PathContains: "/products/api/v1/products"},
		"Products.Offers":               {Arguments: map[string]any{"ucode": "prod1"}, Method: "GET", PathContains: "/products/api/v1/products/prod1/offers"},
		"Products.Plans":                {Arguments: map[string]any{"ucode": "prod1"}, Method: "GET", PathContains: "/products/api/v1/products/prod1/plans"},
		"Products.UpdateConfiguration":  {Arguments: map[string]any{"product_id": 101, "block_transactional_emails": true}, Method: "PUT", PathContains: "/products/api/v1/product/configuration/101", Confirmed: true},
		"Coupons.List":                  {Arguments: map[string]any{"product_id": 101}, Method: "GET", PathContains: "/products/api/v1/coupon/product/101"},
		"Coupons.Create":                {Arguments: map[string]any{"product_id": 101, "code": "PROMO20", "discount": "0.20", "start_date": "2027-01-01", "end_date": "2027-01-31", "affiliate": "aff1", "offer_ids": []any{"of1"}}, Method: "POST", PathContains: "/products/api/v1/product/101/coupon", Confirmed: true},
		"Coupons.Delete":                {Arguments: map[string]any{"coupon_id": 90}, Method: "DELETE", PathContains: "/products/api/v1/coupon/90", Confirmed: true},
		"Club.Modules":                  {Arguments: map[string]any{"subdomain": "minhaescola"}, Method: "GET", PathContains: "/club/api/v1/modules"},
		"Club.Pages":                    {Arguments: map[string]any{"subdomain": "minhaescola", "module_id": "mod1", "product_id": 101}, Method: "GET", PathContains: "/club/api/v2/modules/mod1/pages"},
		"Club.PagesV1":                  {Arguments: map[string]any{"subdomain": "minhaescola", "module_id": "mod1", "api_version": "v1"}, Method: "GET", PathContains: "/club/api/v1/modules/mod1/pages"},
		"Club.Users":                    {Arguments: map[string]any{"subdomain": "minhaescola"}, Method: "GET", PathContains: "/club/api/v1/users"},
		"Club.UserLessons":              {Arguments: map[string]any{"subdomain": "minhaescola", "user_id": "usr1"}, Method: "GET", PathContains: "/club/api/v1/users/usr1/lessons"},
		"Tickets.EventInfo":             {Arguments: map[string]any{"event_id": 77}, Method: "GET", PathContains: "/events/api/v1/77/info"},
		"Tickets.Participants":          {Arguments: map[string]any{"event_id": 77}, Method: "GET", PathContains: "/events/api/v1/77/participants"},
		"User.Me":                       {Arguments: map[string]any{}, Method: "GET", PathContains: "/user/api/v1/me"},
	}

	mcptest.AssertCatalogContract(ctx, t, h, mcptest.CatalogConfig{
		Discovered:       discovered,
		Catalog:          entries,
		Probes:           probes,
		ResetRequests:    rec.Reset,
		RecordedRequests: rec.Requests,
	})
}
