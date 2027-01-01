package eduzz_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	eduzz "github.com/promovaweb/go-sdk/connectors/eduzz"
)

// strictRoute defines an expected HTTP method, path, response status, and JSON
// response body for the strict fake Eduzz server.
type strictRoute struct {
	// status is the HTTP status code returned by the fake server.
	status int
	// body is the raw JSON response body returned by the fake server.
	body string
	// check optionally validates query parameters, headers, or request body.
	check func(t *testing.T, r *http.Request)
}

// newStrictClient creates a local httptest.Server that rejects any unregistered
// method+path or missing Bearer token and returns an [*eduzz.Client] wired to it.
func newStrictClient(t *testing.T, routes map[string]strictRoute) *eduzz.Client {
	t.Helper()
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test_bearer_123456" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"code":"UNAUTHORIZED","message":"missing bearer"}`))
			return
		}
		key := r.Method + " " + r.URL.Path
		mu.Lock()
		rt, ok := routes[key]
		mu.Unlock()
		if !ok {
			t.Errorf("unexpected request: %s (query=%s)", key, r.URL.RawQuery)
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NOT_FOUND","message":"unregistered route"}`))
			return
		}
		if rt.check != nil {
			rt.check(t, r)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(rt.status)
		if rt.body != "" {
			_, _ = w.Write([]byte(rt.body))
		}
	}))
	t.Cleanup(srv.Close)

	c, err := eduzz.NewClient(
		eduzz.WithBaseURL(srv.URL),
		eduzz.WithAuth(eduzz.BearerAuth(eduzz.NewSecret("test_bearer_123456"))),
		eduzz.WithRetry(eduzz.NoRetry()),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c
}

// boolPtr returns a pointer to b.
func boolPtr(b bool) *bool { return &b }

// TestAccountsAndMyEduzzOperations covers all 29 Accounts + MyEduzz operations
// (success, query UTC Z formatting, iterators, per-item bulk cancel, invalid
// path segments, and server errors).
func TestAccountsAndMyEduzzOperations(t *testing.T) {
	t.Parallel()

	brt := time.FixedZone("BRT", -3*3600)
	start := time.Date(2027, 1, 1, 9, 0, 0, 0, brt)
	end := time.Date(2027, 1, 2, 9, 0, 0, 0, brt)

	checkUTC := func(t *testing.T, r *http.Request) {
		t.Helper()
		q := r.URL.Query()
		if sd := q.Get("startDate"); sd != "" && !strings.HasSuffix(sd, "Z") {
			t.Errorf("%s startDate=%q must end in Z", r.URL.Path, sd)
		}
		if ed := q.Get("endDate"); ed != "" && !strings.HasSuffix(ed, "Z") {
			t.Errorf("%s endDate=%q must end in Z", r.URL.Path, ed)
		}
	}

	routes := map[string]strictRoute{
		"GET /accounts/v1/me": {200, `{"id":"u1","name":"Ana","email":"ana@example.com"}`, nil},

		"GET /myeduzz/v1/sales":             {200, `{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"id":"s1","status":"paid","grossGain":{"currency":"BRL","value":100.50}}]}`, checkUTC},
		"GET /myeduzz/v1/sales/s1":          {200, `{"id":"s1","status":"paid","grossGain":{"currency":"BRL","value":100.50}}`, nil},
		"GET /myeduzz/v1/sales/summary":     {200, `{"total":{"currency":"BRL","value":500.00}}`, checkUTC},
		"GET /myeduzz/v1/sales/chargebacks": {200, `{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"id":"s1","total":{"currency":"BRL","value":100.50},"chargeback":{"status":"new"}}]}`, checkUTC},

		"GET /myeduzz/v1/subscriptions":                             {200, `{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"id":"sub1","status":"upToDate"}]}`, checkUTC},
		"GET /myeduzz/v1/subscriptions/sub1":                        {200, `{"id":"sub1","status":"upToDate"}`, nil},
		"GET /myeduzz/v1/subscriptions/sub1/invoices":               {200, `{"items":[{"id":"inv1","subscriptionId":"sub1"}]}`, nil},
		"GET /myeduzz/v1/subscriptions/customers/ana@example.com":   {200, `{"name":"Ana","email":"ana@example.com","subscriptions":[{"id":"sub1"}]}`, nil},
		"POST /myeduzz/v1/subscriptions/additional-charges":         {200, `{"id":"chg1","originKey":"ok1","subscriptionId":"sub1","status":"pending"}`, nil},
		"PUT /myeduzz/v1/subscriptions/sub1/recurring-date":         {200, `{"message":"ok"}`, nil},
		"POST /myeduzz/v1/subscriptions/bulk-cancel":                {202, `{"message":"queued"}`, nil},
		"POST /myeduzz/v1/subscriptions/sub1/reactivate":            {200, `{"message":"reactivated"}`, nil},
		"PUT /myeduzz/v1/subscriptions/sub1/send-card-change-email": {202, ``, nil},

		"GET /myeduzz/v1/products":                  {200, `{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"id":"p1","name":"Curso Go"}]}`, nil},
		"GET /myeduzz/v1/products/p1":               {200, `{"id":"p1","name":"Curso Go"}`, nil},
		"GET /myeduzz/v1/products/p1/offers":        {200, `[{"id":"off1","name":"Padrao","defaultPrice":{"currency":"BRL","value":99.90}}]`, nil},
		"GET /myeduzz/v1/products/p1/campaigns":     {200, `[{"id":"cmp1","key":"K1","title":"Lancamento"}]`, nil},
		"GET /myeduzz/v1/products/p1/partners":      {200, `[{"id":"pt1","name":"Co","commission":{"type":"percentage","value":20}}]`, nil},
		"GET /myeduzz/v1/products/coupons":          {200, `{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"code":"DESC10","value":10,"type":"percentage"}]}`, nil},
		"GET /myeduzz/v1/customers":                 {200, `{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"id":"c1","email":"ana@example.com"}]}`, checkUTC},
		"GET /myeduzz/v1/customers/ana@example.com": {200, `{"id":"c1","email":"ana@example.com"}`, nil},
		"GET /myeduzz/v1/affiliates":                {200, `{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"id":"af1","status":"approved"}]}`, nil},

		"GET /myeduzz/v2/financial/statement":                                      {200, `{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"id":"st1","value":{"currency":"BRL","value":50.00}}]}`, checkUTC},
		"GET /myeduzz/v1/financial/transfers":                                      {200, `{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"id":"tr1","value":{"currency":"BRL","value":500.00}}]}`, nil},
		"GET /myeduzz/v1/financial/buyer/fiscal-documents":                         {200, `{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"document":{"id":"fd1"}}]}`, checkUTC},
		"PATCH /myeduzz/v1/financial/buyer/fiscal-documents/fd1/change-status":     {200, `{"updated":true}`, nil},
		"GET /myeduzz/v1/financial/affiliate/fiscal-documents":                     {200, `{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"document":{"id":"fd2"}}]}`, checkUTC},
		"PATCH /myeduzz/v1/financial/affiliate/fiscal-documents/fd2/change-status": {200, `{"updated":true}`, nil},
	}

	c := newStrictClient(t, routes)
	ctx := context.Background()

	if me, _, err := c.Accounts.Me(ctx); err != nil || me.ID != "u1" {
		t.Fatalf("Me() = (%+v, %v)", me, err)
	}

	salesOpts := eduzz.ListSalesOptions{
		PageOptions:   eduzz.PageOptions{Page: 1, ItemsPerPage: 10},
		StartDate:     start,
		EndDate:       end,
		ReferenceDate: "paidAt",
		ContractID:    1,
		Status:        eduzz.SaleStatusPaid,
		ProductID:     2,
		AffiliateID:   3,
		BuyerEmail:    "a@b.com",
		BuyerDocument: "000",
	}
	if p, _, err := c.MyEduzz.ListSales(ctx, salesOpts); err != nil || len(p.Items) != 1 {
		t.Fatalf("ListSales: %+v %v", p, err)
	}
	for item, err := range c.MyEduzz.SalesIter(ctx, salesOpts) {
		if err != nil || item.ID != "s1" {
			t.Fatalf("SalesIter: %+v %v", item, err)
		}
	}
	if s, _, err := c.MyEduzz.GetSale(ctx, "s1"); err != nil || s.ID != "s1" {
		t.Fatalf("GetSale: %+v %v", s, err)
	}
	if _, _, err := c.MyEduzz.GetSale(ctx, ""); err == nil {
		t.Fatal("GetSale empty id should fail")
	}
	if sum, _, err := c.MyEduzz.SalesSummary(ctx, eduzz.SalesSummaryOptions{StartDate: start, EndDate: end, ContractID: 1, ProductID: 2, AffiliateID: 3, Status: eduzz.SaleStatusPaid}); err != nil || sum.Total.Value != "500.00" {
		t.Fatalf("SalesSummary: %+v %v", sum, err)
	}
	cbOpts := eduzz.ListChargebacksOptions{PageOptions: eduzz.PageOptions{Page: 1}, StartDate: start, EndDate: end, ID: 10, ChargebackStatus: eduzz.ChargebackStatusNew, BuyerEmail: "a@b.com"}
	for item, err := range c.MyEduzz.ChargebacksIter(ctx, cbOpts) {
		if err != nil || item.ID != "s1" {
			t.Fatalf("ChargebacksIter: %+v %v", item, err)
		}
	}

	subOpts := eduzz.ListSubscriptionsOptions{PageOptions: eduzz.PageOptions{Page: 1}, StartDate: start, EndDate: end, FilterBy: "creation"}
	for item, err := range c.MyEduzz.SubscriptionsIter(ctx, subOpts) {
		if err != nil || item.ID != "sub1" {
			t.Fatalf("SubscriptionsIter: %+v %v", item, err)
		}
	}
	if _, _, err := c.MyEduzz.GetSubscription(ctx, "sub1"); err != nil {
		t.Fatalf("GetSubscription: %v", err)
	}
	if _, _, err := c.MyEduzz.GetSubscription(ctx, ".."); err == nil {
		t.Fatal("GetSubscription invalid id should fail")
	}
	if inv, _, err := c.MyEduzz.ListSubscriptionInvoices(ctx, "sub1"); err != nil || len(inv.Items) != 1 {
		t.Fatalf("ListSubscriptionInvoices: %+v %v", inv, err)
	}
	if _, _, err := c.MyEduzz.ListSubscriptionInvoices(ctx, ""); err == nil {
		t.Fatal("ListSubscriptionInvoices empty id should fail")
	}
	if sc, _, err := c.MyEduzz.GetSubscriptionCustomer(ctx, "ana@example.com"); err != nil || sc.Email != "ana@example.com" {
		t.Fatalf("GetSubscriptionCustomer: %+v %v", sc, err)
	}
	if _, _, err := c.MyEduzz.GetSubscriptionCustomer(ctx, ""); err == nil {
		t.Fatal("GetSubscriptionCustomer empty email should fail")
	}
	if chg, _, err := c.MyEduzz.AddAdditionalCharge(ctx, eduzz.AdditionalChargeInput{SubscriptionID: "sub1", Price: eduzz.Money{Currency: "BRL", Value: "10.00"}}); err != nil || chg.ID != "chg1" {
		t.Fatalf("AddAdditionalCharge: %+v %v", chg, err)
	}
	if _, _, err := c.MyEduzz.ChangeRecurringDate(ctx, "sub1", eduzz.ChangeRecurringDateInput{DueDateDay: "10", Motive: "Solicitação do cliente"}); err != nil {
		t.Fatalf("ChangeRecurringDate: %v", err)
	}
	if _, _, err := c.MyEduzz.ChangeRecurringDate(ctx, "", eduzz.ChangeRecurringDateInput{}); err == nil {
		t.Fatal("ChangeRecurringDate empty id should fail")
	}
	bulkRes, _, err := c.MyEduzz.BulkCancelSubscriptions(ctx, eduzz.BulkCancelSubscriptionsInput{Subscriptions: []string{"sub1", "sub2"}, CancelReason: "test"})
	if err != nil || bulkRes.Message != "queued" || len(bulkRes.Results) != 0 {
		t.Fatalf("BulkCancelSubscriptions: %+v %v (expected empty Results when server only returns message)", bulkRes, err)
	}
	if _, _, err := c.MyEduzz.ReactivateSubscription(ctx, "sub1"); err != nil {
		t.Fatalf("ReactivateSubscription: %v", err)
	}
	if _, _, err := c.MyEduzz.ReactivateSubscription(ctx, ""); err == nil {
		t.Fatal("ReactivateSubscription empty id should fail")
	}
	if _, err := c.MyEduzz.SendCardChangeEmail(ctx, "sub1"); err != nil {
		t.Fatalf("SendCardChangeEmail: %v", err)
	}
	if _, err := c.MyEduzz.SendCardChangeEmail(ctx, ""); err == nil {
		t.Fatal("SendCardChangeEmail empty id should fail")
	}

	for item, err := range c.MyEduzz.ProductsIter(ctx, eduzz.PageOptions{Page: 1}) {
		if err != nil || item.ID != "p1" {
			t.Fatalf("ProductsIter: %+v %v", item, err)
		}
	}
	if _, _, err := c.MyEduzz.GetProduct(ctx, "p1"); err != nil {
		t.Fatalf("GetProduct: %v", err)
	}
	if _, _, err := c.MyEduzz.GetProduct(ctx, ""); err == nil {
		t.Fatal("GetProduct empty id should fail")
	}
	if _, _, err := c.MyEduzz.ListProductOffers(ctx, "p1"); err != nil {
		t.Fatalf("ListProductOffers: %v", err)
	}
	if _, _, err := c.MyEduzz.ListProductOffers(ctx, ""); err == nil {
		t.Fatal("ListProductOffers empty id should fail")
	}
	if _, _, err := c.MyEduzz.ListProductCampaigns(ctx, "p1"); err != nil {
		t.Fatalf("ListProductCampaigns: %v", err)
	}
	if _, _, err := c.MyEduzz.ListProductCampaigns(ctx, ""); err == nil {
		t.Fatal("ListProductCampaigns empty id should fail")
	}
	if _, _, err := c.MyEduzz.ListProductPartners(ctx, "p1"); err != nil {
		t.Fatalf("ListProductPartners: %v", err)
	}
	if _, _, err := c.MyEduzz.ListProductPartners(ctx, ""); err == nil {
		t.Fatal("ListProductPartners empty id should fail")
	}
	for item, err := range c.MyEduzz.ProductCouponsIter(ctx, eduzz.PageOptions{Page: 1}) {
		if err != nil || item.Code != "DESC10" {
			t.Fatalf("ProductCouponsIter: %+v %v", item, err)
		}
	}
	custOpts := eduzz.ListCustomersOptions{PageOptions: eduzz.PageOptions{Page: 1}, Order: "asc", StartDate: start, EndDate: end}
	for item, err := range c.MyEduzz.CustomersIter(ctx, custOpts) {
		if err != nil || item.ID != "c1" {
			t.Fatalf("CustomersIter: %+v %v", item, err)
		}
	}
	if _, _, err := c.MyEduzz.GetCustomerByEmail(ctx, "ana@example.com"); err != nil {
		t.Fatalf("GetCustomerByEmail: %v", err)
	}
	if _, _, err := c.MyEduzz.GetCustomerByEmail(ctx, ""); err == nil {
		t.Fatal("GetCustomerByEmail empty email should fail")
	}
	for item, err := range c.MyEduzz.AffiliatesIter(ctx, eduzz.ListAffiliatesOptions{ProductIDs: []string{"p1", "p2"}}) {
		if err != nil || item.ID != "af1" {
			t.Fatalf("AffiliatesIter: %+v %v", item, err)
		}
	}

	stmtOpts := eduzz.ListFinancialStatementOptions{StartDate: start, EndDate: end, SaleID: 123}
	for item, err := range c.MyEduzz.FinancialStatementIter(ctx, stmtOpts) {
		if err != nil || item.ID != "st1" {
			t.Fatalf("FinancialStatementIter: %+v %v", item, err)
		}
	}
	for item, err := range c.MyEduzz.TransfersIter(ctx, eduzz.PageOptions{Page: 1}) {
		if err != nil || item.ID != "tr1" {
			t.Fatalf("TransfersIter: %+v %v", item, err)
		}
	}
	fdOpts := eduzz.ListFiscalDocumentsOptions{StartDate: start, EndDate: end, Status: eduzz.FiscalDocumentStatusApproved, Name: "Ana", Email: "a@b.com", SaleID: "1", ProductID: "2", DocumentID: "3"}
	for item, err := range c.MyEduzz.BuyerFiscalDocumentsIter(ctx, fdOpts) {
		if err != nil || item.Document.ID != "fd1" {
			t.Fatalf("BuyerFiscalDocumentsIter: %+v %v", item, err)
		}
	}
	if r, _, err := c.MyEduzz.ChangeBuyerFiscalDocumentStatus(ctx, "fd1", eduzz.ChangeFiscalDocumentStatusInput{Status: eduzz.FiscalDocumentStatusApproved}); err != nil || !r.Updated {
		t.Fatalf("ChangeBuyerFiscalDocumentStatus: %+v %v", r, err)
	}
	if _, _, err := c.MyEduzz.ChangeBuyerFiscalDocumentStatus(ctx, "", eduzz.ChangeFiscalDocumentStatusInput{}); err == nil {
		t.Fatal("ChangeBuyerFiscalDocumentStatus empty id should fail")
	}
	for item, err := range c.MyEduzz.AffiliateFiscalDocumentsIter(ctx, fdOpts) {
		if err != nil || item.Document.ID != "fd2" {
			t.Fatalf("AffiliateFiscalDocumentsIter: %+v %v", item, err)
		}
	}
	if r, _, err := c.MyEduzz.ChangeAffiliateFiscalDocumentStatus(ctx, "fd2", eduzz.ChangeFiscalDocumentStatusInput{Status: eduzz.FiscalDocumentStatusApproved}); err != nil || !r.Updated {
		t.Fatalf("ChangeAffiliateFiscalDocumentStatus: %+v %v", r, err)
	}
	if _, _, err := c.MyEduzz.ChangeAffiliateFiscalDocumentStatus(ctx, "", eduzz.ChangeFiscalDocumentStatusInput{}); err == nil {
		t.Fatal("ChangeAffiliateFiscalDocumentStatus empty id should fail")
	}
}

// TestWebhooksSunAlpaclassSafeVideoOperations covers all 28 operations across
// Webhooks (10), Sun (1), Alpaclass (10), and SafeVideo (7).
func TestWebhooksSunAlpaclassSafeVideoOperations(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	routes := map[string]strictRoute{
		// Webhooks (10)
		"GET /webhook/v1/subscription":                       {200, `[{"id":"w1","secretId":"sid1","name":"Hook","status":"active","url":"https://example.com/wh","events":["myeduzz.invoice_paid"]}]`, nil},
		"POST /webhook/v1/subscription":                      {200, `{"id":"w1","name":"Hook","secretId":"sid1","events":[{"name":"myeduzz.invoice_paid"}],"url":"https://example.com/wh","status":"active"}`, nil},
		"PUT /webhook/v1/subscription/w1":                    {200, `{"id":"w1","name":"Hook2","secretId":"sid1","events":[{"name":"myeduzz.invoice_paid"}],"url":"https://example.com/wh","status":"active"}`, nil},
		"DELETE /webhook/v1/subscription/w1":                 {204, ``, nil},
		"DELETE /webhook/v1/subscription":                    {204, ``, nil},
		"POST /webhook/v1/subscription/w1/status":            {200, `{"id":"w1"}`, nil},
		"POST /webhook/v1/subscription/sample":               {200, `{"statusCode":200,"body":"ok","timeTaken":42}`, nil},
		"GET /webhook/v1/origin":                             {200, `[{"id":"o1","name":"MyEduzz","prefix":"myeduzz","events":[{"name":"myeduzz.invoice_paid","metadata":["producerId"],"description":"paid"}]}]`, nil},
		"GET /webhook/v1/origin/sample/myeduzz.invoice_paid": {200, `{"id":"evt1","event":"myeduzz.invoice_paid","data":{},"sentDate":"2027-01-01T00:00:00Z"}`, nil},
		"GET /webhook/v1/secret":                             {200, `{"id":"sec1","name":"Default","appId":"app1","secret":"whsec_real_987654","default":true}`, nil},

		// Sun (1)
		"POST /sun/v1/cart": {201, `{"id":"cart1","key":"k1","orderId":"ord1","paymentUrl":"https://chk.eduzz.com/cart1"}`, nil},

		// Alpaclass (10)
		"GET /alpaclass/v1/producer/teams":                                    {200, `{"items":[{"id":"t1","name":"Escola","url":"https://escola.example.com"}]}`, nil},
		"GET /alpaclass/v1/producer/teams/t1/students":                        {200, `{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"id":"st1","name":"Joao","email":"joao@example.com"}]}`, nil},
		"POST /alpaclass/v1/producer/teams/t1/students":                       {201, `{"id":"st1","name":"Joao","email":"joao@example.com"}`, nil},
		"GET /alpaclass/v1/producer/teams/t1/students/st1":                    {200, `{"id":"st1","name":"Joao","email":"joao@example.com","pendingDocuments":false}`, nil},
		"PUT /alpaclass/v1/producer/teams/t1/students/st1/pending-documents":  {200, `{"id":"st1","pendingDocuments":true}`, nil},
		"GET /alpaclass/v1/producer/teams/t1/students/st1/enrollments":        {200, `{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"id":"en1","progress":50,"course":{"id":"c1","name":"Go"}}]}`, nil},
		"POST /alpaclass/v1/producer/teams/slug1/enrollments/en1/certificate": {204, ``, nil},
		"GET /alpaclass/v1/producer/teams/t1/deliveries":                      {200, `{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"id":"d1","name":"Ent1","platform":"eduzz"}]}`, nil},
		"GET /alpaclass/v1/producer/teams/t1/deliveries/d1":                   {200, `{"id":"d1","name":"Ent1","platform":"eduzz","endsAfter":365}`, nil},
		"GET /alpaclass/v1/producer/teams/t1/deliveries/d1/courses":           {200, `{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"id":"c1","name":"Go"}]}`, nil},

		// SafeVideo (7)
		"GET /safevideo/v1/medias":               {200, `[{"id":"m1","key":"k1","title":"Aula 1","status":"encoded"}]`, nil},
		"GET /safevideo/v1/medias/m1":            {200, `{"id":"m1","key":"k1","title":"Aula 1","status":"encoded"}`, nil},
		"PUT /safevideo/v1/medias/m1":            {204, ``, nil},
		"DELETE /safevideo/v1/medias/m1":         {204, ``, nil},
		"GET /safevideo/v1/medias/m1/embed":      {200, `{"link":"https://embed.example.com/m1"}`, nil},
		"PUT /safevideo/v1/medias/m1/domains":    {201, `{"link":"https://embed.example.com/m1"}`, nil},
		"DELETE /safevideo/v1/medias/m1/domains": {204, ``, nil},
	}

	c := newStrictClient(t, routes)
	ctx := context.Background()

	// Webhooks
	if _, _, err := c.Webhooks.ListSubscriptions(ctx, eduzz.ListWebhookSubscriptionsOptions{ID: "w1", Email: "a@b.com"}); err != nil {
		t.Fatalf("ListSubscriptions: %v", err)
	}
	subIn := eduzz.WebhookSubscriptionInput{Name: "Hook", URL: "https://example.com/wh", Events: []eduzz.WebhookEventRef{{Name: eduzz.WebhookEventMyEduzzInvoicePaid}}}
	if _, _, err := c.Webhooks.CreateSubscription(ctx, subIn); err != nil {
		t.Fatalf("CreateSubscription: %v", err)
	}
	if _, _, err := c.Webhooks.UpdateSubscription(ctx, "w1", subIn); err != nil {
		t.Fatalf("UpdateSubscription: %v", err)
	}
	if _, _, err := c.Webhooks.UpdateSubscription(ctx, "", subIn); err == nil {
		t.Fatal("UpdateSubscription empty id should fail")
	}
	if _, err := c.Webhooks.DeleteSubscriptionByID(ctx, "w1"); err != nil {
		t.Fatalf("DeleteSubscriptionByID: %v", err)
	}
	if _, err := c.Webhooks.DeleteSubscriptionByID(ctx, ""); err == nil {
		t.Fatal("DeleteSubscriptionByID empty id should fail")
	}
	if _, err := c.Webhooks.DeleteSubscriptionByURL(ctx); err != nil {
		t.Fatalf("DeleteSubscriptionByURL: %v", err)
	}
	if _, _, err := c.Webhooks.UpdateSubscriptionStatus(ctx, "w1", eduzz.UpdateWebhookStatusInput{Status: "inactive"}); err != nil {
		t.Fatalf("UpdateSubscriptionStatus: %v", err)
	}
	if _, _, err := c.Webhooks.UpdateSubscriptionStatus(ctx, "", eduzz.UpdateWebhookStatusInput{}); err == nil {
		t.Fatal("UpdateSubscriptionStatus empty id should fail")
	}
	if _, _, err := c.Webhooks.SendSample(ctx, eduzz.SendWebhookSampleInput{SubscriptionID: "w1", Event: eduzz.WebhookEventMyEduzzInvoicePaid}); err != nil {
		t.Fatalf("SendSample: %v", err)
	}
	if _, _, err := c.Webhooks.ListOrigins(ctx); err != nil {
		t.Fatalf("ListOrigins: %v", err)
	}
	if _, _, err := c.Webhooks.GetOriginSample(ctx, eduzz.WebhookEventMyEduzzInvoicePaid); err != nil {
		t.Fatalf("GetOriginSample: %v", err)
	}
	if _, _, err := c.Webhooks.GetOriginSample(ctx, ""); err == nil {
		t.Fatal("GetOriginSample empty event should fail")
	}
	sec, _, err := c.Webhooks.GetSecret(ctx)
	if err != nil || sec.Secret.Reveal() != "whsec_real_987654" {
		t.Fatalf("GetSecret: %+v %v", sec, err)
	}

	// Sun
	if cart, _, err := c.Sun.CreateCart(ctx, eduzz.CreateSunCartInput{OrderID: "ord1", ShippingValue: "15.00"}); err != nil || cart.ID != "cart1" {
		t.Fatalf("CreateCart: %+v %v", cart, err)
	}

	// Alpaclass
	if _, _, err := c.Alpaclass.ListTeams(ctx, eduzz.ListAlpaclassTeamsOptions{Sort: "name"}); err != nil {
		t.Fatalf("ListTeams: %v", err)
	}
	alpaOpts := eduzz.ListAlpaclassStudentsOptions{Sort: "name", ID: "st1", Email: "a@b.com", Document: "000", StartDate: now, EndDate: now, IsFrozen: boolPtr(false)}
	for item, err := range c.Alpaclass.StudentsIter(ctx, "t1", alpaOpts) {
		if err != nil || item.ID != "st1" {
			t.Fatalf("Alpaclass StudentsIter: %+v %v", item, err)
		}
	}
	if _, _, err := c.Alpaclass.ListStudents(ctx, "", alpaOpts); err == nil {
		t.Fatal("ListStudents empty team should fail")
	}
	if _, _, err := c.Alpaclass.CreateStudent(ctx, "t1", eduzz.CreateAlpaclassStudentInput{Name: "Joao"}); err != nil {
		t.Fatalf("CreateStudent: %v", err)
	}
	if _, _, err := c.Alpaclass.CreateStudent(ctx, "", eduzz.CreateAlpaclassStudentInput{}); err == nil {
		t.Fatal("CreateStudent empty team should fail")
	}
	if _, _, err := c.Alpaclass.GetStudent(ctx, "t1", "st1"); err != nil {
		t.Fatalf("GetStudent: %v", err)
	}
	if _, _, err := c.Alpaclass.GetStudent(ctx, "", "st1"); err == nil {
		t.Fatal("GetStudent empty team should fail")
	}
	if _, _, err := c.Alpaclass.GetStudent(ctx, "t1", ""); err == nil {
		t.Fatal("GetStudent empty student should fail")
	}
	if _, _, err := c.Alpaclass.SetStudentPendingDocuments(ctx, "t1", "st1", eduzz.SetAlpaclassPendingDocumentsInput{PendingDocuments: true}); err != nil {
		t.Fatalf("SetStudentPendingDocuments: %v", err)
	}
	if _, _, err := c.Alpaclass.SetStudentPendingDocuments(ctx, "", "st1", eduzz.SetAlpaclassPendingDocumentsInput{}); err == nil {
		t.Fatal("SetStudentPendingDocuments empty team should fail")
	}
	if _, _, err := c.Alpaclass.SetStudentPendingDocuments(ctx, "t1", "", eduzz.SetAlpaclassPendingDocumentsInput{}); err == nil {
		t.Fatal("SetStudentPendingDocuments empty student should fail")
	}
	if _, _, err := c.Alpaclass.ListStudentEnrollments(ctx, "t1", "st1", eduzz.PageOptions{Page: 1}); err != nil {
		t.Fatalf("ListStudentEnrollments: %v", err)
	}
	if _, _, err := c.Alpaclass.ListStudentEnrollments(ctx, "", "st1", eduzz.PageOptions{}); err == nil {
		t.Fatal("ListStudentEnrollments empty team should fail")
	}
	if _, _, err := c.Alpaclass.ListStudentEnrollments(ctx, "t1", "", eduzz.PageOptions{}); err == nil {
		t.Fatal("ListStudentEnrollments empty student should fail")
	}
	if _, err := c.Alpaclass.ReplaceEnrollmentCertificate(ctx, "slug1", "en1", eduzz.ReplaceAlpaclassCertificateInput{URL: "https://example.com/cert.pdf"}); err != nil {
		t.Fatalf("ReplaceEnrollmentCertificate: %v", err)
	}
	if _, err := c.Alpaclass.ReplaceEnrollmentCertificate(ctx, "", "en1", eduzz.ReplaceAlpaclassCertificateInput{}); err == nil {
		t.Fatal("ReplaceEnrollmentCertificate empty slug should fail")
	}
	if _, err := c.Alpaclass.ReplaceEnrollmentCertificate(ctx, "slug1", "", eduzz.ReplaceAlpaclassCertificateInput{}); err == nil {
		t.Fatal("ReplaceEnrollmentCertificate empty enrollment should fail")
	}
	if _, _, err := c.Alpaclass.ListDeliveries(ctx, "t1", eduzz.ListAlpaclassDeliveriesOptions{Sort: "name"}); err != nil {
		t.Fatalf("ListDeliveries: %v", err)
	}
	if _, _, err := c.Alpaclass.ListDeliveries(ctx, "", eduzz.ListAlpaclassDeliveriesOptions{}); err == nil {
		t.Fatal("ListDeliveries empty team should fail")
	}
	if _, _, err := c.Alpaclass.GetDelivery(ctx, "t1", "d1"); err != nil {
		t.Fatalf("GetDelivery: %v", err)
	}
	if _, _, err := c.Alpaclass.GetDelivery(ctx, "", "d1"); err == nil {
		t.Fatal("GetDelivery empty team should fail")
	}
	if _, _, err := c.Alpaclass.GetDelivery(ctx, "t1", ""); err == nil {
		t.Fatal("GetDelivery empty delivery should fail")
	}
	if _, _, err := c.Alpaclass.ListDeliveryCourses(ctx, "t1", "d1", eduzz.ListAlpaclassDeliveriesOptions{Sort: "name"}); err != nil {
		t.Fatalf("ListDeliveryCourses: %v", err)
	}
	if _, _, err := c.Alpaclass.ListDeliveryCourses(ctx, "", "d1", eduzz.ListAlpaclassDeliveriesOptions{}); err == nil {
		t.Fatal("ListDeliveryCourses empty team should fail")
	}
	if _, _, err := c.Alpaclass.ListDeliveryCourses(ctx, "t1", "", eduzz.ListAlpaclassDeliveriesOptions{}); err == nil {
		t.Fatal("ListDeliveryCourses empty delivery should fail")
	}

	// SafeVideo
	if _, _, err := c.SafeVideo.ListMedias(ctx, eduzz.ListSafeVideoMediasOptions{ID: "m1", Title: "Aula", Type: "video"}); err != nil {
		t.Fatalf("ListMedias: %v", err)
	}
	if _, _, err := c.SafeVideo.GetMedia(ctx, "m1"); err != nil {
		t.Fatalf("GetMedia: %v", err)
	}
	if _, _, err := c.SafeVideo.GetMedia(ctx, ""); err == nil {
		t.Fatal("GetMedia empty id should fail")
	}
	if _, err := c.SafeVideo.UpdateMedia(ctx, "m1", eduzz.UpdateSafeVideoMediaInput{Title: "T", Description: "D"}); err != nil {
		t.Fatalf("UpdateMedia: %v", err)
	}
	if _, err := c.SafeVideo.UpdateMedia(ctx, "", eduzz.UpdateSafeVideoMediaInput{}); err == nil {
		t.Fatal("UpdateMedia empty id should fail")
	}
	if _, err := c.SafeVideo.DeleteMedia(ctx, "m1"); err != nil {
		t.Fatalf("DeleteMedia: %v", err)
	}
	if _, err := c.SafeVideo.DeleteMedia(ctx, ""); err == nil {
		t.Fatal("DeleteMedia empty id should fail")
	}
	if _, _, err := c.SafeVideo.GetMediaEmbed(ctx, "m1"); err != nil {
		t.Fatalf("GetMediaEmbed: %v", err)
	}
	if _, _, err := c.SafeVideo.GetMediaEmbed(ctx, ""); err == nil {
		t.Fatal("GetMediaEmbed empty id should fail")
	}
	if _, _, err := c.SafeVideo.SetMediaDomains(ctx, "m1", eduzz.SetSafeVideoDomainsInput{Domains: []string{"https://example.com"}}); err != nil {
		t.Fatalf("SetMediaDomains: %v", err)
	}
	if _, _, err := c.SafeVideo.SetMediaDomains(ctx, "", eduzz.SetSafeVideoDomainsInput{}); err == nil {
		t.Fatal("SetMediaDomains empty id should fail")
	}
	if _, err := c.SafeVideo.DeleteMediaDomains(ctx, "m1"); err != nil {
		t.Fatalf("DeleteMediaDomains: %v", err)
	}
	if _, err := c.SafeVideo.DeleteMediaDomains(ctx, ""); err == nil {
		t.Fatal("DeleteMediaDomains empty id should fail")
	}
}

// TestNutrorBlinketHeyCampOperations covers all 56 operations across Nutror
// (26), Blinket (14), and HeyCamp (16).
func TestNutrorBlinketHeyCampOperations(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	routes := map[string]strictRoute{
		// Nutror (26)
		"GET /nutror/v1/students":                        {200, `{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"id":"ns1","name":"Maria"}]}`, nil},
		"GET /nutror/v1/students/ns1":                    {200, `{"id":"ns1","name":"Maria"}`, nil},
		"DELETE /nutror/v1/students/ns1":                 {204, ``, nil},
		"GET /nutror/v1/students/ns1/enrollments":        {200, `{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"id":"ne1","progress":100}]}`, nil},
		"PUT /nutror/v1/enrollments/ne1/block":           {201, ``, nil},
		"PUT /nutror/v1/enrollments/ne1/extend-access":   {201, ``, nil},
		"PUT /nutror/v1/enrollments/ne1/release-modules": {201, ``, nil},
		"DELETE /nutror/v1/enrollments/ne1":              {204, ``, nil},
		"GET /nutror/v1/courses":                         {200, `[{"id":1,"title":"Curso"}]`, nil},
		"GET /nutror/v1/courses/1":                       {200, `{"id":1,"title":"Curso"}`, nil},
		"PUT /nutror/v1/courses/1":                       {200, `{"message":"ok"}`, nil},
		"DELETE /nutror/v1/courses/1":                    {200, `{"message":"ok"}`, nil},
		"PUT /nutror/v1/courses/1/advanced":              {200, `{"message":"ok"}`, nil},
		"PUT /nutror/v1/courses/1/customization":         {200, `{"message":"ok"}`, nil},
		"GET /nutror/v1/courses/1/modules":               {200, `[{"id":2,"title":"Mod 1"}]`, nil},
		"GET /nutror/v1/courses/1/modules/2":             {200, `{"id":2,"title":"Mod 1"}`, nil},
		"PUT /nutror/v1/courses/1/modules/2":             {200, `{"message":"ok"}`, nil},
		"DELETE /nutror/v1/courses/1/modules/2":          {200, `{"message":"ok"}`, nil},
		"GET /nutror/v1/lessons/3":                       {200, `{"id":3,"title":"Aula 1"}`, nil},
		"GET /nutror/v1/comments":                        {200, `{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"id":4,"text":"Bom"}]}`, nil},
		"GET /nutror/v1/comments/4":                      {200, `{"id":4,"text":"Bom"}`, nil},
		"PATCH /nutror/v1/comments/4":                    {204, ``, nil},
		"DELETE /nutror/v1/comments/4":                   {204, ``, nil},
		"GET /nutror/v1/comments/4/answers":              {200, `{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"id":5,"text":"Obrigado"}]}`, nil},
		"POST /nutror/v1/comments/4/answers":             {201, ``, nil},
		"DELETE /nutror/v1/answers/5":                    {204, ``, nil},

		// Blinket (14)
		"GET /blinket/v1/events":                                  {200, `{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"id":"ev1","title":"Conf"}]}`, nil},
		"GET /blinket/v1/events/ev1":                              {200, `{"id":"ev1","title":"Conf"}`, nil},
		"GET /blinket/v1/attendance-tags":                         {200, `{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"id":"tg1","title":"VIP"}]}`, nil},
		"POST /blinket/v1/attendance-tags":                        {201, `{"id":"tg1","title":"VIP"}`, nil},
		"PUT /blinket/v1/attendance-tags/tg1":                     {200, `{"id":"tg1","title":"VIP2"}`, nil},
		"DELETE /blinket/v1/attendance-tags/tg1":                  {204, ``, nil},
		"GET /blinket/v1/attendance-tags/tg1/attendance-list":     {200, `{"items":["att1"]}`, nil},
		"DELETE /blinket/v1/attendance-tags/tg1/attendance-list":  {204, ``, nil},
		"POST /blinket/v2/attendance-tags/tg1/attendance-list":    {204, ``, nil},
		"GET /blinket/v1/attendance-list/by-event/ev1":            {200, `{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"id":"att1","invoiceAmount":50.00,"customFields":{"shirt":"M"}}]}`, nil},
		"POST /blinket/v1/attendance-list/add-manually":           {201, `{"id":"att1","inviteKey":"ik1"}`, nil},
		"PUT /blinket/v1/attendance-list/update-by-invitekey/ik1": {200, `{"id":"att1","inviteKey":"ik1"}`, nil},
		"PUT /blinket/v1/attendance-list/check-in":                {204, ``, nil},
		"POST /blinket/v1/attendance-list/resend-ticket-email":    {204, ``, nil},

		// HeyCamp (16)
		"GET /heycamp/v1/spaces/community/com1":               {200, `{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"id":1,"name":"Geral"}]}`, nil},
		"POST /heycamp/v1/invitations":                        {201, `{"id":10,"invitationUrl":"https://heycamp.example.com/inv"}`, nil},
		"GET /heycamp/v1/invitations/com1":                    {200, `{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"id":10}]}`, nil},
		"PUT /heycamp/v1/members/m1":                          {200, `{"id":1,"email":"a@b.com","name":"Ana"}`, nil},
		"GET /heycamp/v1/members/m1/community/com1":           {200, `{"id":1,"email":"a@b.com","name":"Ana"}`, nil},
		"DELETE /heycamp/v1/members/m1/community/com1":        {200, `{"message":"deleted"}`, nil},
		"DELETE /heycamp/v1/members/bulk":                     {200, `{"message":"queued"}`, nil},
		"GET /heycamp/v1/members/community/com1":              {200, `{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"id":1,"name":"Ana"}]}`, nil},
		"GET /heycamp/v1/members/community/com1/comments":     {200, `{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"id":1,"name":"Ana"}]}`, nil},
		"GET /heycamp/v1/members/community/com1/likes":        {200, `{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"id":1,"name":"Ana"}]}`, nil},
		"GET /heycamp/v1/posts/p1/community/com1":             {200, `{"id":1,"title":"Post"}`, nil},
		"GET /heycamp/v1/posts/community/com1":                {200, `{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"id":1,"title":"Post"}]}`, nil},
		"GET /heycamp/v1/posts/community/com1/top/commented":  {200, `{"items":[{"id":1,"title":"Post"}]}`, nil},
		"GET /heycamp/v1/posts/community/com1/top/liked":      {200, `{"items":[{"id":1,"title":"Post"}]}`, nil},
		"GET /heycamp/v1/posts/community/com1/total/comments": {200, `{"totalComments":7}`, nil},
		"GET /heycamp/v1/comments/on-post/p1/community/com1":  {200, `{"id":1,"title":"Post","comments":[{"id":2,"text":"Oi"}]}`, nil},
	}

	c := newStrictClient(t, routes)
	ctx := context.Background()

	// Nutror (26)
	for item, err := range c.Nutror.StudentsIter(ctx, eduzz.ListNutrorStudentsOptions{ID: "ns1", Email: "a@b.com"}) {
		if err != nil || item.ID != "ns1" {
			t.Fatalf("Nutror StudentsIter: %+v %v", item, err)
		}
	}
	if _, _, err := c.Nutror.GetStudent(ctx, "ns1"); err != nil {
		t.Fatalf("Nutror GetStudent: %v", err)
	}
	if _, _, err := c.Nutror.GetStudent(ctx, ""); err == nil {
		t.Fatal("expected error")
	}
	if _, err := c.Nutror.DeleteStudent(ctx, "ns1"); err != nil {
		t.Fatalf("Nutror DeleteStudent: %v", err)
	}
	if _, err := c.Nutror.DeleteStudent(ctx, ""); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.Nutror.ListStudentEnrollments(ctx, "ns1", eduzz.PageOptions{Page: 1}); err != nil {
		t.Fatalf("Nutror ListStudentEnrollments: %v", err)
	}
	if _, _, err := c.Nutror.ListStudentEnrollments(ctx, "", eduzz.PageOptions{}); err == nil {
		t.Fatal("expected error")
	}
	if _, err := c.Nutror.BlockEnrollment(ctx, "ne1"); err != nil {
		t.Fatalf("BlockEnrollment: %v", err)
	}
	if _, err := c.Nutror.BlockEnrollment(ctx, ""); err == nil {
		t.Fatal("expected error")
	}
	if _, err := c.Nutror.ExtendEnrollmentAccess(ctx, "ne1", eduzz.ExtendEnrollmentAccessInput{ExpiredAt: eduzz.FormatUTC(now)}); err != nil {
		t.Fatalf("ExtendEnrollmentAccess: %v", err)
	}
	if _, err := c.Nutror.ExtendEnrollmentAccess(ctx, "", eduzz.ExtendEnrollmentAccessInput{}); err == nil {
		t.Fatal("expected error")
	}
	if _, err := c.Nutror.ReleaseEnrollmentModules(ctx, "ne1"); err != nil {
		t.Fatalf("ReleaseEnrollmentModules: %v", err)
	}
	if _, err := c.Nutror.ReleaseEnrollmentModules(ctx, ""); err == nil {
		t.Fatal("expected error")
	}
	if _, err := c.Nutror.DeleteEnrollment(ctx, "ne1"); err != nil {
		t.Fatalf("DeleteEnrollment: %v", err)
	}
	if _, err := c.Nutror.DeleteEnrollment(ctx, ""); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.Nutror.ListCourses(ctx); err != nil {
		t.Fatalf("ListCourses: %v", err)
	}
	if _, _, err := c.Nutror.GetCourse(ctx, "1"); err != nil {
		t.Fatalf("GetCourse: %v", err)
	}
	if _, _, err := c.Nutror.GetCourse(ctx, ""); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.Nutror.UpdateCourse(ctx, "1", eduzz.UpdateNutrorCourseInput{Title: "T"}); err != nil {
		t.Fatalf("UpdateCourse: %v", err)
	}
	if _, _, err := c.Nutror.UpdateCourse(ctx, "", eduzz.UpdateNutrorCourseInput{}); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.Nutror.DeleteCourse(ctx, "1"); err != nil {
		t.Fatalf("DeleteCourse: %v", err)
	}
	if _, _, err := c.Nutror.DeleteCourse(ctx, ""); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.Nutror.UpdateCourseAdvanced(ctx, "1", eduzz.UpdateNutrorCourseAdvancedInput{ProgressBar: true}); err != nil {
		t.Fatalf("UpdateCourseAdvanced: %v", err)
	}
	if _, _, err := c.Nutror.UpdateCourseAdvanced(ctx, "", eduzz.UpdateNutrorCourseAdvancedInput{}); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.Nutror.UpdateCourseCustomization(ctx, "1", eduzz.UpdateNutrorCourseCustomizationInput{Background: "#fff"}); err != nil {
		t.Fatalf("UpdateCourseCustomization: %v", err)
	}
	if _, _, err := c.Nutror.UpdateCourseCustomization(ctx, "", eduzz.UpdateNutrorCourseCustomizationInput{}); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.Nutror.ListCourseModules(ctx, "1"); err != nil {
		t.Fatalf("ListCourseModules: %v", err)
	}
	if _, _, err := c.Nutror.ListCourseModules(ctx, ""); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.Nutror.GetCourseModule(ctx, "1", "2"); err != nil {
		t.Fatalf("GetCourseModule: %v", err)
	}
	if _, _, err := c.Nutror.GetCourseModule(ctx, "", "2"); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.Nutror.GetCourseModule(ctx, "1", ""); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.Nutror.UpdateCourseModule(ctx, "1", "2", eduzz.UpdateNutrorModuleInput{Title: "M"}); err != nil {
		t.Fatalf("UpdateCourseModule: %v", err)
	}
	if _, _, err := c.Nutror.UpdateCourseModule(ctx, "", "2", eduzz.UpdateNutrorModuleInput{}); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.Nutror.UpdateCourseModule(ctx, "1", "", eduzz.UpdateNutrorModuleInput{}); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.Nutror.DeleteCourseModule(ctx, "1", "2"); err != nil {
		t.Fatalf("DeleteCourseModule: %v", err)
	}
	if _, _, err := c.Nutror.DeleteCourseModule(ctx, "", "2"); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.Nutror.DeleteCourseModule(ctx, "1", ""); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.Nutror.GetLesson(ctx, "3"); err != nil {
		t.Fatalf("GetLesson: %v", err)
	}
	if _, _, err := c.Nutror.GetLesson(ctx, ""); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.Nutror.ListComments(ctx, eduzz.ListNutrorCommentsOptions{
		PageOptions: eduzz.PageOptions{Page: 1, ItemsPerPage: 10},
		CourseID:    1, LessonID: 3, Status: "approved",
		Favorite: boolPtr(true), Answered: boolPtr(false), Read: boolPtr(true), Fixed: boolPtr(false), Email: "a@b.com",
	}); err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	if _, _, err := c.Nutror.GetComment(ctx, "4"); err != nil {
		t.Fatalf("GetComment: %v", err)
	}
	if _, _, err := c.Nutror.GetComment(ctx, ""); err == nil {
		t.Fatal("expected error")
	}
	if _, err := c.Nutror.PatchComment(ctx, "4", eduzz.PatchNutrorCommentInput{IsRead: boolPtr(true), IsFixed: boolPtr(false)}); err != nil {
		t.Fatalf("PatchComment: %v", err)
	}
	if _, err := c.Nutror.PatchComment(ctx, "", eduzz.PatchNutrorCommentInput{}); err == nil {
		t.Fatal("expected error")
	}
	if _, err := c.Nutror.DeleteComment(ctx, "4"); err != nil {
		t.Fatalf("DeleteComment: %v", err)
	}
	if _, err := c.Nutror.DeleteComment(ctx, ""); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.Nutror.ListCommentAnswers(ctx, "4", eduzz.PageOptions{Page: 1, ItemsPerPage: 10}); err != nil {
		t.Fatalf("ListCommentAnswers: %v", err)
	}
	if _, _, err := c.Nutror.ListCommentAnswers(ctx, "", eduzz.PageOptions{}); err == nil {
		t.Fatal("expected error")
	}
	if _, err := c.Nutror.CreateCommentAnswer(ctx, "4", eduzz.CreateNutrorAnswerInput{Text: "Oi"}); err != nil {
		t.Fatalf("CreateCommentAnswer: %v", err)
	}
	if _, err := c.Nutror.CreateCommentAnswer(ctx, "", eduzz.CreateNutrorAnswerInput{}); err == nil {
		t.Fatal("expected error")
	}
	if _, err := c.Nutror.DeleteAnswer(ctx, "5"); err != nil {
		t.Fatalf("DeleteAnswer: %v", err)
	}
	if _, err := c.Nutror.DeleteAnswer(ctx, ""); err == nil {
		t.Fatal("expected error")
	}

	// Blinket (14)
	evOpts := eduzz.ListBlinketEventsOptions{Order: "asc", Type: "online", Search: "Conf", StartDate: now, EndDate: now}
	for item, err := range c.Blinket.EventsIter(ctx, evOpts) {
		if err != nil || item.ID != "ev1" {
			t.Fatalf("EventsIter: %+v %v", item, err)
		}
	}
	if _, _, err := c.Blinket.GetEvent(ctx, "ev1"); err != nil {
		t.Fatalf("GetEvent: %v", err)
	}
	if _, _, err := c.Blinket.GetEvent(ctx, ""); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.Blinket.ListAttendanceTags(ctx, eduzz.PageOptions{Page: 1}); err != nil {
		t.Fatalf("ListAttendanceTags: %v", err)
	}
	if _, _, err := c.Blinket.CreateAttendanceTag(ctx, eduzz.BlinketAttendanceTagInput{Title: "VIP", Color: "#ff0"}); err != nil {
		t.Fatalf("CreateAttendanceTag: %v", err)
	}
	if _, _, err := c.Blinket.UpdateAttendanceTag(ctx, "tg1", eduzz.BlinketAttendanceTagInput{Title: "VIP2", Color: "#0ff"}); err != nil {
		t.Fatalf("UpdateAttendanceTag: %v", err)
	}
	if _, _, err := c.Blinket.UpdateAttendanceTag(ctx, "", eduzz.BlinketAttendanceTagInput{}); err == nil {
		t.Fatal("expected error")
	}
	if _, err := c.Blinket.DeleteAttendanceTag(ctx, "tg1"); err != nil {
		t.Fatalf("DeleteAttendanceTag: %v", err)
	}
	if _, err := c.Blinket.DeleteAttendanceTag(ctx, ""); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.Blinket.ListAttendanceTagMembers(ctx, "tg1"); err != nil {
		t.Fatalf("ListAttendanceTagMembers: %v", err)
	}
	if _, _, err := c.Blinket.ListAttendanceTagMembers(ctx, ""); err == nil {
		t.Fatal("expected error")
	}
	if _, err := c.Blinket.RemoveAttendanceTagMembers(ctx, "tg1"); err != nil {
		t.Fatalf("RemoveAttendanceTagMembers: %v", err)
	}
	if _, err := c.Blinket.RemoveAttendanceTagMembers(ctx, ""); err == nil {
		t.Fatal("expected error")
	}
	if _, err := c.Blinket.AssignAttendanceTag(ctx, "tg1", eduzz.AssignAttendanceTagInput{AttendanceIDs: []string{"att1"}}); err != nil {
		t.Fatalf("AssignAttendanceTag: %v", err)
	}
	if _, err := c.Blinket.AssignAttendanceTag(ctx, "", eduzz.AssignAttendanceTagInput{}); err == nil {
		t.Fatal("expected error")
	}
	if p, _, err := c.Blinket.ListAttendancesByEvent(ctx, "ev1", eduzz.ListBlinketAttendancesOptions{
		ID: "att1", Search: "Ana", Order: "desc", Tickets: "t1", Tags: "tg1",
		AttendanceSituation: "checked_in", Status: "paid", ModifiedAtGte: now, ModifiedAtLte: now,
	}); err != nil || len(p.Items) != 1 || p.Items[0].InvoiceAmount != "50.00" {
		t.Fatalf("ListAttendancesByEvent: %+v %v", p, err)
	}
	if _, _, err := c.Blinket.ListAttendancesByEvent(ctx, "", eduzz.ListBlinketAttendancesOptions{}); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.Blinket.AddAttendanceManually(ctx, eduzz.AddBlinketAttendanceInput{EventID: "ev1", Name: "Ana"}); err != nil {
		t.Fatalf("AddAttendanceManually: %v", err)
	}
	if _, _, err := c.Blinket.UpdateAttendanceByInviteKey(ctx, "ik1", eduzz.UpdateBlinketAttendanceInput{Name: "Ana"}); err != nil {
		t.Fatalf("UpdateAttendanceByInviteKey: %v", err)
	}
	if _, _, err := c.Blinket.UpdateAttendanceByInviteKey(ctx, "", eduzz.UpdateBlinketAttendanceInput{}); err == nil {
		t.Fatal("expected error")
	}
	if _, err := c.Blinket.CheckIn(ctx, eduzz.BlinketCheckInInput{Checkin: boolPtr(true), Attendances: []eduzz.BlinketCheckInItem{{InviteKey: "ik1"}}}); err != nil {
		t.Fatalf("CheckIn: %v", err)
	}
	if _, err := c.Blinket.ResendTicketEmail(ctx, eduzz.ResendTicketEmailInput{UserEmail: "ana@example.com", EventID: "ev1"}); err != nil {
		t.Fatalf("ResendTicketEmail: %v", err)
	}

	// HeyCamp (16)
	if _, _, err := c.HeyCamp.ListSpaces(ctx, "com1", eduzz.PageOptions{Page: 1}); err != nil {
		t.Fatalf("ListSpaces: %v", err)
	}
	if _, _, err := c.HeyCamp.ListSpaces(ctx, "", eduzz.PageOptions{}); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.HeyCamp.CreateInvitation(ctx, eduzz.CreateHeyCampInvitationInput{CommunityID: 1, SpaceID: 2, Email: "a@b.com"}); err != nil {
		t.Fatalf("CreateInvitation: %v", err)
	}
	if _, _, err := c.HeyCamp.ListInvitations(ctx, "com1", eduzz.ListHeyCampInvitationsOptions{Status: "pending"}); err != nil {
		t.Fatalf("ListInvitations: %v", err)
	}
	if _, _, err := c.HeyCamp.ListInvitations(ctx, "", eduzz.ListHeyCampInvitationsOptions{}); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.HeyCamp.UpdateMember(ctx, "m1", eduzz.UpdateHeyCampMemberInput{Email: "a@b.com"}); err != nil {
		t.Fatalf("UpdateMember: %v", err)
	}
	if _, _, err := c.HeyCamp.UpdateMember(ctx, "", eduzz.UpdateHeyCampMemberInput{}); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.HeyCamp.GetMember(ctx, "m1", "com1"); err != nil {
		t.Fatalf("GetMember: %v", err)
	}
	if _, _, err := c.HeyCamp.GetMember(ctx, "", "com1"); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.HeyCamp.GetMember(ctx, "m1", ""); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.HeyCamp.DeleteMember(ctx, "m1", "com1"); err != nil {
		t.Fatalf("DeleteMember: %v", err)
	}
	if _, _, err := c.HeyCamp.DeleteMember(ctx, "", "com1"); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.HeyCamp.DeleteMember(ctx, "m1", ""); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.HeyCamp.BulkDeleteMembers(ctx); err != nil {
		t.Fatalf("BulkDeleteMembers: %v", err)
	}
	if _, _, err := c.HeyCamp.ListMembers(ctx, "com1", eduzz.ListHeyCampMembersOptions{StartDate: now, EndDate: now, Status: "active"}); err != nil {
		t.Fatalf("ListMembers: %v", err)
	}
	if _, _, err := c.HeyCamp.ListMembers(ctx, "", eduzz.ListHeyCampMembersOptions{}); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.HeyCamp.ListMemberComments(ctx, "com1", eduzz.ListHeyCampEngagementOptions{Days: 7}); err != nil {
		t.Fatalf("ListMemberComments: %v", err)
	}
	if _, _, err := c.HeyCamp.ListMemberComments(ctx, "", eduzz.ListHeyCampEngagementOptions{}); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.HeyCamp.ListMemberLikes(ctx, "com1", eduzz.ListHeyCampEngagementOptions{Days: 7}); err != nil {
		t.Fatalf("ListMemberLikes: %v", err)
	}
	if _, _, err := c.HeyCamp.ListMemberLikes(ctx, "", eduzz.ListHeyCampEngagementOptions{}); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.HeyCamp.GetPost(ctx, "p1", "com1"); err != nil {
		t.Fatalf("GetPost: %v", err)
	}
	if _, _, err := c.HeyCamp.GetPost(ctx, "", "com1"); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.HeyCamp.GetPost(ctx, "p1", ""); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.HeyCamp.ListPosts(ctx, "com1", eduzz.PageOptions{Page: 1}); err != nil {
		t.Fatalf("ListPosts: %v", err)
	}
	if _, _, err := c.HeyCamp.ListPosts(ctx, "", eduzz.PageOptions{}); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.HeyCamp.TopCommentedPosts(ctx, "com1", eduzz.HeyCampDaysOptions{Days: 30}); err != nil {
		t.Fatalf("TopCommentedPosts: %v", err)
	}
	if _, _, err := c.HeyCamp.TopCommentedPosts(ctx, "", eduzz.HeyCampDaysOptions{}); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.HeyCamp.TopLikedPosts(ctx, "com1", eduzz.HeyCampDaysOptions{Days: 30}); err != nil {
		t.Fatalf("TopLikedPosts: %v", err)
	}
	if _, _, err := c.HeyCamp.TopLikedPosts(ctx, "", eduzz.HeyCampDaysOptions{}); err == nil {
		t.Fatal("expected error")
	}
	if tot, _, err := c.HeyCamp.TotalPostComments(ctx, "com1", eduzz.HeyCampDaysOptions{Days: 30}); err != nil || tot.TotalComments != 7 {
		t.Fatalf("TotalPostComments: %+v %v", tot, err)
	}
	if _, _, err := c.HeyCamp.TotalPostComments(ctx, "", eduzz.HeyCampDaysOptions{}); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.HeyCamp.ListPostComments(ctx, "p1", "com1"); err != nil {
		t.Fatalf("ListPostComments: %v", err)
	}
	if _, _, err := c.HeyCamp.ListPostComments(ctx, "", "com1"); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := c.HeyCamp.ListPostComments(ctx, "p1", ""); err == nil {
		t.Fatal("expected error")
	}
}

// TestSideEffectingOperationsNeverRetry proves that mutating operations that
// affect billing, delete data, or send emails never retry automatically even
// when RetryPolicy.MaxAttempts > 1 and the server returns HTTP 503.
func TestSideEffectingOperationsNeverRetry(t *testing.T) {
	t.Parallel()

	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"code":"UNAVAILABLE","message":"try later"}`))
	}))
	defer srv.Close()

	c, err := eduzz.NewClient(
		eduzz.WithBaseURL(srv.URL),
		eduzz.WithAuth(eduzz.BearerAuth(eduzz.NewSecret("tok_123456"))),
		eduzz.WithRetry(eduzz.RetryPolicy{MaxAttempts: 3, MinDelay: 0, MaxDelay: 0}),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	ctx := context.Background()
	calls := []struct {
		name string
		fn   func() error
	}{
		{"AddAdditionalCharge", func() error { _, _, e := c.MyEduzz.AddAdditionalCharge(ctx, eduzz.AdditionalChargeInput{}); return e }},
		{"ChangeRecurringDate", func() error {
			_, _, e := c.MyEduzz.ChangeRecurringDate(ctx, "1", eduzz.ChangeRecurringDateInput{})
			return e
		}},
		{"BulkCancelSubscriptions", func() error {
			_, _, e := c.MyEduzz.BulkCancelSubscriptions(ctx, eduzz.BulkCancelSubscriptionsInput{})
			return e
		}},
		{"ReactivateSubscription", func() error { _, _, e := c.MyEduzz.ReactivateSubscription(ctx, "1"); return e }},
		{"SendCardChangeEmail", func() error { _, e := c.MyEduzz.SendCardChangeEmail(ctx, "1"); return e }},
		{"CreateCart", func() error { _, _, e := c.Sun.CreateCart(ctx, eduzz.CreateSunCartInput{}); return e }},
		{"DeleteSubscriptionByID", func() error { _, e := c.Webhooks.DeleteSubscriptionByID(ctx, "1"); return e }},
		{"DeleteEnrollment", func() error { _, e := c.Nutror.DeleteEnrollment(ctx, "1"); return e }},
		{"ResendTicketEmail", func() error { _, e := c.Blinket.ResendTicketEmail(ctx, eduzz.ResendTicketEmailInput{}); return e }},
		{"CreateInvitation", func() error {
			_, _, e := c.HeyCamp.CreateInvitation(ctx, eduzz.CreateHeyCampInvitationInput{})
			return e
		}},
		{"DeleteMedia", func() error { _, e := c.SafeVideo.DeleteMedia(ctx, "1"); return e }},
	}

	for _, tc := range calls {
		attempts.Store(0)
		err := tc.fn()
		if !errors.Is(err, eduzz.ErrServer) {
			t.Errorf("%s error = %v, want ErrServer", tc.name, err)
		}
		if got := attempts.Load(); got != 1 {
			t.Errorf("%s attempts = %d, want 1 (must never auto-retry)", tc.name, got)
		}
	}
}

// TestAllServicesErrorPaths ensures every service method cleanly propagates
// server errors (HTTP 500) without swallowing errors.
func TestAllServicesErrorPaths(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"code": "INTERNAL", "message": "server error"})
	}))
	defer srv.Close()

	c, err := eduzz.NewClient(
		eduzz.WithBaseURL(srv.URL),
		eduzz.WithAuth(eduzz.BearerAuth(eduzz.NewSecret("tok_123456"))),
		eduzz.WithRetry(eduzz.NoRetry()),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	ctx := context.Background()

	checks := []error{
		func() error { _, _, e := c.Accounts.Me(ctx); return e }(),
		func() error { _, _, e := c.MyEduzz.ListSales(ctx, eduzz.ListSalesOptions{}); return e }(),
		func() error { _, _, e := c.MyEduzz.GetSale(ctx, "1"); return e }(),
		func() error { _, _, e := c.MyEduzz.SalesSummary(ctx, eduzz.SalesSummaryOptions{}); return e }(),
		func() error { _, _, e := c.MyEduzz.ListChargebacks(ctx, eduzz.ListChargebacksOptions{}); return e }(),
		func() error { _, _, e := c.MyEduzz.ListSubscriptions(ctx, eduzz.ListSubscriptionsOptions{}); return e }(),
		func() error { _, _, e := c.MyEduzz.GetSubscription(ctx, "1"); return e }(),
		func() error { _, _, e := c.MyEduzz.ListSubscriptionInvoices(ctx, "1"); return e }(),
		func() error { _, _, e := c.MyEduzz.GetSubscriptionCustomer(ctx, "a@b.com"); return e }(),
		func() error { _, _, e := c.MyEduzz.ListProducts(ctx, eduzz.PageOptions{}); return e }(),
		func() error { _, _, e := c.MyEduzz.GetProduct(ctx, "1"); return e }(),
		func() error { _, _, e := c.MyEduzz.ListProductOffers(ctx, "1"); return e }(),
		func() error { _, _, e := c.MyEduzz.ListProductCampaigns(ctx, "1"); return e }(),
		func() error { _, _, e := c.MyEduzz.ListProductPartners(ctx, "1"); return e }(),
		func() error { _, _, e := c.MyEduzz.ListProductCoupons(ctx, eduzz.PageOptions{}); return e }(),
		func() error { _, _, e := c.MyEduzz.ListCustomers(ctx, eduzz.ListCustomersOptions{}); return e }(),
		func() error { _, _, e := c.MyEduzz.GetCustomerByEmail(ctx, "a@b.com"); return e }(),
		func() error { _, _, e := c.MyEduzz.ListAffiliates(ctx, eduzz.ListAffiliatesOptions{}); return e }(),
		func() error {
			_, _, e := c.MyEduzz.ListFinancialStatement(ctx, eduzz.ListFinancialStatementOptions{})
			return e
		}(),
		func() error { _, _, e := c.MyEduzz.ListTransfers(ctx, eduzz.PageOptions{}); return e }(),
		func() error {
			_, _, e := c.MyEduzz.ListBuyerFiscalDocuments(ctx, eduzz.ListFiscalDocumentsOptions{})
			return e
		}(),
		func() error {
			_, _, e := c.MyEduzz.ChangeBuyerFiscalDocumentStatus(ctx, "1", eduzz.ChangeFiscalDocumentStatusInput{})
			return e
		}(),
		func() error {
			_, _, e := c.MyEduzz.ListAffiliateFiscalDocuments(ctx, eduzz.ListFiscalDocumentsOptions{})
			return e
		}(),
		func() error {
			_, _, e := c.MyEduzz.ChangeAffiliateFiscalDocumentStatus(ctx, "1", eduzz.ChangeFiscalDocumentStatusInput{})
			return e
		}(),
		func() error {
			_, _, e := c.Webhooks.ListSubscriptions(ctx, eduzz.ListWebhookSubscriptionsOptions{})
			return e
		}(),
		func() error {
			_, _, e := c.Webhooks.CreateSubscription(ctx, eduzz.WebhookSubscriptionInput{})
			return e
		}(),
		func() error {
			_, _, e := c.Webhooks.UpdateSubscription(ctx, "1", eduzz.WebhookSubscriptionInput{})
			return e
		}(),
		func() error {
			_, _, e := c.Webhooks.UpdateSubscriptionStatus(ctx, "1", eduzz.UpdateWebhookStatusInput{})
			return e
		}(),
		func() error { _, _, e := c.Webhooks.SendSample(ctx, eduzz.SendWebhookSampleInput{}); return e }(),
		func() error { _, _, e := c.Webhooks.ListOrigins(ctx); return e }(),
		func() error { _, _, e := c.Webhooks.GetOriginSample(ctx, "ping"); return e }(),
		func() error { _, _, e := c.Webhooks.GetSecret(ctx); return e }(),
		func() error { _, _, e := c.Nutror.ListStudents(ctx, eduzz.ListNutrorStudentsOptions{}); return e }(),
		func() error { _, _, e := c.Nutror.GetStudent(ctx, "1"); return e }(),
		func() error { _, _, e := c.Nutror.ListStudentEnrollments(ctx, "1", eduzz.PageOptions{}); return e }(),
		func() error { _, _, e := c.Nutror.ListCourses(ctx); return e }(),
		func() error { _, _, e := c.Nutror.GetCourse(ctx, "1"); return e }(),
		func() error { _, _, e := c.Nutror.UpdateCourse(ctx, "1", eduzz.UpdateNutrorCourseInput{}); return e }(),
		func() error { _, _, e := c.Nutror.DeleteCourse(ctx, "1"); return e }(),
		func() error {
			_, _, e := c.Nutror.UpdateCourseAdvanced(ctx, "1", eduzz.UpdateNutrorCourseAdvancedInput{})
			return e
		}(),
		func() error {
			_, _, e := c.Nutror.UpdateCourseCustomization(ctx, "1", eduzz.UpdateNutrorCourseCustomizationInput{})
			return e
		}(),
		func() error { _, _, e := c.Nutror.ListCourseModules(ctx, "1"); return e }(),
		func() error { _, _, e := c.Nutror.GetCourseModule(ctx, "1", "2"); return e }(),
		func() error {
			_, _, e := c.Nutror.UpdateCourseModule(ctx, "1", "2", eduzz.UpdateNutrorModuleInput{})
			return e
		}(),
		func() error { _, _, e := c.Nutror.DeleteCourseModule(ctx, "1", "2"); return e }(),
		func() error { _, _, e := c.Nutror.GetLesson(ctx, "1"); return e }(),
		func() error { _, _, e := c.Nutror.ListComments(ctx, eduzz.ListNutrorCommentsOptions{}); return e }(),
		func() error { _, _, e := c.Nutror.GetComment(ctx, "1"); return e }(),
		func() error { _, _, e := c.Nutror.ListCommentAnswers(ctx, "1", eduzz.PageOptions{}); return e }(),
		func() error { _, _, e := c.Alpaclass.ListTeams(ctx, eduzz.ListAlpaclassTeamsOptions{}); return e }(),
		func() error {
			_, _, e := c.Alpaclass.ListStudents(ctx, "1", eduzz.ListAlpaclassStudentsOptions{})
			return e
		}(),
		func() error {
			_, _, e := c.Alpaclass.CreateStudent(ctx, "1", eduzz.CreateAlpaclassStudentInput{})
			return e
		}(),
		func() error { _, _, e := c.Alpaclass.GetStudent(ctx, "1", "2"); return e }(),
		func() error {
			_, _, e := c.Alpaclass.SetStudentPendingDocuments(ctx, "1", "2", eduzz.SetAlpaclassPendingDocumentsInput{})
			return e
		}(),
		func() error {
			_, _, e := c.Alpaclass.ListStudentEnrollments(ctx, "1", "2", eduzz.PageOptions{})
			return e
		}(),
		func() error {
			_, _, e := c.Alpaclass.ListDeliveries(ctx, "1", eduzz.ListAlpaclassDeliveriesOptions{})
			return e
		}(),
		func() error { _, _, e := c.Alpaclass.GetDelivery(ctx, "1", "2"); return e }(),
		func() error {
			_, _, e := c.Alpaclass.ListDeliveryCourses(ctx, "1", "2", eduzz.ListAlpaclassDeliveriesOptions{})
			return e
		}(),
		func() error { _, _, e := c.Blinket.ListEvents(ctx, eduzz.ListBlinketEventsOptions{}); return e }(),
		func() error { _, _, e := c.Blinket.GetEvent(ctx, "1"); return e }(),
		func() error { _, _, e := c.Blinket.ListAttendanceTags(ctx, eduzz.PageOptions{}); return e }(),
		func() error {
			_, _, e := c.Blinket.CreateAttendanceTag(ctx, eduzz.BlinketAttendanceTagInput{})
			return e
		}(),
		func() error {
			_, _, e := c.Blinket.UpdateAttendanceTag(ctx, "1", eduzz.BlinketAttendanceTagInput{})
			return e
		}(),
		func() error { _, _, e := c.Blinket.ListAttendanceTagMembers(ctx, "1"); return e }(),
		func() error {
			_, _, e := c.Blinket.ListAttendancesByEvent(ctx, "1", eduzz.ListBlinketAttendancesOptions{})
			return e
		}(),
		func() error {
			_, _, e := c.Blinket.AddAttendanceManually(ctx, eduzz.AddBlinketAttendanceInput{})
			return e
		}(),
		func() error {
			_, _, e := c.Blinket.UpdateAttendanceByInviteKey(ctx, "1", eduzz.UpdateBlinketAttendanceInput{})
			return e
		}(),
		func() error { _, _, e := c.HeyCamp.ListSpaces(ctx, "1", eduzz.PageOptions{}); return e }(),
		func() error {
			_, _, e := c.HeyCamp.ListInvitations(ctx, "1", eduzz.ListHeyCampInvitationsOptions{})
			return e
		}(),
		func() error { _, _, e := c.HeyCamp.UpdateMember(ctx, "1", eduzz.UpdateHeyCampMemberInput{}); return e }(),
		func() error { _, _, e := c.HeyCamp.GetMember(ctx, "1", "2"); return e }(),
		func() error { _, _, e := c.HeyCamp.DeleteMember(ctx, "1", "2"); return e }(),
		func() error { _, _, e := c.HeyCamp.BulkDeleteMembers(ctx); return e }(),
		func() error { _, _, e := c.HeyCamp.ListMembers(ctx, "1", eduzz.ListHeyCampMembersOptions{}); return e }(),
		func() error {
			_, _, e := c.HeyCamp.ListMemberComments(ctx, "1", eduzz.ListHeyCampEngagementOptions{})
			return e
		}(),
		func() error {
			_, _, e := c.HeyCamp.ListMemberLikes(ctx, "1", eduzz.ListHeyCampEngagementOptions{})
			return e
		}(),
		func() error { _, _, e := c.HeyCamp.GetPost(ctx, "1", "2"); return e }(),
		func() error { _, _, e := c.HeyCamp.ListPosts(ctx, "1", eduzz.PageOptions{}); return e }(),
		func() error { _, _, e := c.HeyCamp.TopCommentedPosts(ctx, "1", eduzz.HeyCampDaysOptions{}); return e }(),
		func() error { _, _, e := c.HeyCamp.TopLikedPosts(ctx, "1", eduzz.HeyCampDaysOptions{}); return e }(),
		func() error { _, _, e := c.HeyCamp.TotalPostComments(ctx, "1", eduzz.HeyCampDaysOptions{}); return e }(),
		func() error { _, _, e := c.HeyCamp.ListPostComments(ctx, "1", "2"); return e }(),
		func() error { _, _, e := c.SafeVideo.ListMedias(ctx, eduzz.ListSafeVideoMediasOptions{}); return e }(),
		func() error { _, _, e := c.SafeVideo.GetMedia(ctx, "1"); return e }(),
		func() error { _, _, e := c.SafeVideo.GetMediaEmbed(ctx, "1"); return e }(),
		func() error {
			_, _, e := c.SafeVideo.SetMediaDomains(ctx, "1", eduzz.SetSafeVideoDomainsInput{})
			return e
		}(),
	}
	for i, e := range checks {
		if !errors.Is(e, eduzz.ErrServer) {
			t.Errorf("check[%d] = %v, want ErrServer", i, e)
		}
	}
}
