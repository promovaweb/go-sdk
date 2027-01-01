package hotmarttest_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"testing"

	hotmart "github.com/promovaweb/go-sdk/connectors/hotmart"
	"github.com/promovaweb/go-sdk/connectors/hotmart/hotmarttest"
)

// TestServerAllRoutesAndStrictness exercises the fake server's OAuth2 token
// exchange, route overrides, request recording, strict body/query rejection,
// and every default route.
func TestServerAllRoutesAndStrictness(t *testing.T) {
	srv := hotmarttest.NewServer(t,
		hotmarttest.WithAccessToken("custom-token"),
		hotmarttest.WithCredentials("cid", "csec"),
		nil,
	)
	client := srv.Client()
	ctx := context.Background()

	// Exercise User & Accounts.
	me, _, err := client.User.Me(ctx)
	if err != nil || me.UCode != "usr-1" {
		t.Fatalf("User.Me = %+v, %v", me, err)
	}
	if _, _, err := client.Accounts.Info(ctx, hotmart.AccountInfoGraphQLRequest{Query: "{ account { ucode } }"}); err != nil {
		t.Fatalf("Accounts.Info: %v", err)
	}

	// Exercise Sales.
	if _, _, err := client.Sales.History(ctx, hotmart.SalesHistoryOptions{}); err != nil {
		t.Fatalf("Sales.History: %v", err)
	}
	if _, _, err := client.Sales.Summary(ctx, hotmart.SalesSummaryOptions{}); err != nil {
		t.Fatalf("Sales.Summary: %v", err)
	}
	if _, _, err := client.Sales.Users(ctx, hotmart.SalesUsersOptions{}); err != nil {
		t.Fatalf("Sales.Users: %v", err)
	}
	if _, _, err := client.Sales.Commissions(ctx, hotmart.SalesCommissionsOptions{}); err != nil {
		t.Fatalf("Sales.Commissions: %v", err)
	}
	if _, _, err := client.Sales.PriceDetails(ctx, hotmart.SalesPriceDetailsOptions{}); err != nil {
		t.Fatalf("Sales.PriceDetails: %v", err)
	}
	if _, _, err := client.Sales.Refund(ctx, "HP123"); err != nil {
		t.Fatalf("Sales.Refund: %v", err)
	}
	due := hotmart.EpochMillisFromUnixMilli(1700000000000)
	if _, _, err := client.Sales.GenerateBillet(ctx, "HP123", hotmart.GenerateBilletRequest{DueDate: &due}); err != nil {
		t.Fatalf("Sales.GenerateBillet: %v", err)
	}

	// Exercise Subscriptions.
	if _, _, err := client.Subscriptions.List(ctx, hotmart.SubscriptionsListOptions{}); err != nil {
		t.Fatalf("Subscriptions.List: %v", err)
	}
	if _, _, err := client.Subscriptions.Summary(ctx, hotmart.SubscriptionsSummaryOptions{}); err != nil {
		t.Fatalf("Subscriptions.Summary: %v", err)
	}
	if _, _, err := client.Subscriptions.Transactions(ctx, hotmart.SubscriptionTransactionsOptions{}); err != nil {
		t.Fatalf("Subscriptions.Transactions: %v", err)
	}
	if _, _, err := client.Subscriptions.Purchases(ctx, "SUB1"); err != nil {
		t.Fatalf("Subscriptions.Purchases: %v", err)
	}
	if _, _, err := client.Subscriptions.Cancel(ctx, "SUB1", hotmart.CancelSubscriptionRequest{SendMail: new(false)}); err != nil {
		t.Fatalf("Subscriptions.Cancel: %v", err)
	}
	if _, _, err := client.Subscriptions.CancelBatch(ctx, hotmart.CancelSubscriptionsBatchRequest{SubscriberCodes: []string{"SUB1"}}); err != nil {
		t.Fatalf("Subscriptions.CancelBatch: %v", err)
	}
	if _, _, err := client.Subscriptions.Reactivate(ctx, "SUB1", hotmart.ReactivateSubscriptionRequest{Charge: new(false)}); err != nil {
		t.Fatalf("Subscriptions.Reactivate: %v", err)
	}
	if _, _, err := client.Subscriptions.ReactivateBatch(ctx, hotmart.ReactivateSubscriptionsBatchRequest{SubscriberCodes: []string{"SUB1"}, Charge: new(true)}); err != nil {
		t.Fatalf("Subscriptions.ReactivateBatch: %v", err)
	}
	if _, _, err := client.Subscriptions.ChangeDueDay(ctx, "SUB1", hotmart.ChangeDueDayRequest{DueDay: 15}); err != nil {
		t.Fatalf("Subscriptions.ChangeDueDay: %v", err)
	}
	if _, _, err := client.Subscriptions.ListSwitchPlans(ctx, hotmart.SwitchPlanListOptions{ProductID: 101, SubscriberCode: "SUB1"}); err != nil {
		t.Fatalf("Subscriptions.ListSwitchPlans: %v", err)
	}
	if _, _, err := client.Subscriptions.SwitchPlan(ctx, hotmart.SwitchPlanRequest{SubscriberCode: "SUB1", OfferKey: "off-pro"}); err != nil {
		t.Fatalf("Subscriptions.SwitchPlan: %v", err)
	}

	// Exercise Negotiate & PaymentLinks.
	if _, _, err := client.Negotiate.Generate(ctx, hotmart.NegotiateRequest{SubscriptionID: 1, Recurrencies: []int{2}, PaymentType: hotmart.PaymentTypePix}); err != nil {
		t.Fatalf("Negotiate.Generate: %v", err)
	}
	if _, _, err := client.PaymentLinks.List(ctx, hotmart.PaymentLinksListOptions{}); err != nil {
		t.Fatalf("PaymentLinks.List: %v", err)
	}
	price := hotmart.Money{Value: "50.00", CurrencyCode: "BRL"}
	if _, _, err := client.PaymentLinks.Create(ctx, hotmart.CreatePaymentLinkRequest{Name: "PL", Price: price}); err != nil {
		t.Fatalf("PaymentLinks.Create: %v", err)
	}
	if _, _, err := client.PaymentLinks.CreateOffer(ctx, "pl-1", hotmart.CreatePaymentLinkOfferRequest{Name: "Off", Price: price}); err != nil {
		t.Fatalf("PaymentLinks.CreateOffer: %v", err)
	}
	if _, _, err := client.PaymentLinks.CreatePlan(ctx, "pl-1", hotmart.CreatePaymentLinkPlanRequest{Name: "Pln", Periodicity: "MONTHLY", Price: price}); err != nil {
		t.Fatalf("PaymentLinks.CreatePlan: %v", err)
	}
	if _, _, err := client.PaymentLinks.ChargeByValue(ctx, hotmart.ChargeByValueRequest{PaymentToken: hotmart.NewSecret("tok-val-123"), ProductID: 101, Price: price}); err != nil {
		t.Fatalf("PaymentLinks.ChargeByValue: %v", err)
	}
	if _, _, err := client.PaymentLinks.ChargeByOffer(ctx, hotmart.ChargeByOfferRequest{PaymentToken: hotmart.NewSecret("tok-off-123"), OfferCode: "off-1"}); err != nil {
		t.Fatalf("PaymentLinks.ChargeByOffer: %v", err)
	}

	// Exercise Products & Coupons.
	if _, _, err := client.Products.List(ctx, hotmart.ProductsListOptions{}); err != nil {
		t.Fatalf("Products.List: %v", err)
	}
	if _, _, err := client.Products.Offers(ctx, "prod-1", hotmart.ListOptions{}); err != nil {
		t.Fatalf("Products.Offers: %v", err)
	}
	if _, _, err := client.Products.Plans(ctx, "prod-1", hotmart.ListOptions{}); err != nil {
		t.Fatalf("Products.Plans: %v", err)
	}
	if _, _, err := client.Products.UpdateConfiguration(ctx, 101, hotmart.ProductConfigurationRequest{BlockTransactionalEmails: new(true)}); err != nil {
		t.Fatalf("Products.UpdateConfiguration: %v", err)
	}
	if _, _, err := client.Coupons.Create(ctx, 101, hotmart.CreateCouponRequest{Code: "SAVE10", Discount: "0.10"}); err != nil {
		t.Fatalf("Coupons.Create: %v", err)
	}
	if _, _, err := client.Coupons.List(ctx, 101, hotmart.CouponsListOptions{}); err != nil {
		t.Fatalf("Coupons.List: %v", err)
	}
	if _, err := client.Coupons.Delete(ctx, 77); err != nil {
		t.Fatalf("Coupons.Delete: %v", err)
	}

	// Exercise Club & Tickets.
	if _, _, err := client.Club.Modules(ctx, hotmart.ClubModulesOptions{Subdomain: "sub"}); err != nil {
		t.Fatalf("Club.Modules: %v", err)
	}
	if _, _, err := client.Club.Pages(ctx, "mod-1", hotmart.ClubPagesOptions{Subdomain: "sub", ProductID: 101}); err != nil {
		t.Fatalf("Club.Pages: %v", err)
	}
	if _, _, err := client.Club.PagesV1(ctx, "mod-1", hotmart.ClubPagesV1Options{Subdomain: "sub"}); err != nil {
		t.Fatalf("Club.PagesV1: %v", err)
	}
	if _, _, err := client.Club.Users(ctx, hotmart.ClubUsersOptions{Subdomain: "sub"}); err != nil {
		t.Fatalf("Club.Users: %v", err)
	}
	if _, _, err := client.Club.UserLessons(ctx, "u-1", hotmart.ClubUserLessonsOptions{Subdomain: "sub"}); err != nil {
		t.Fatalf("Club.UserLessons: %v", err)
	}
	if _, _, err := client.Tickets.EventInfo(ctx, 55); err != nil {
		t.Fatalf("Tickets.EventInfo: %v", err)
	}
	if _, _, err := client.Tickets.Participants(ctx, 55, hotmart.EventParticipantsOptions{}); err != nil {
		t.Fatalf("Tickets.Participants: %v", err)
	}

	// Exercise PhysicalProducts.
	if _, _, err := client.PhysicalProducts.CreateV1(ctx, hotmart.PhysicalProductV1Request{Name: "Book", Price: price}); err != nil {
		t.Fatalf("PhysicalProducts.CreateV1: %v", err)
	}
	variant := hotmart.PhysicalProductVariant{SKU: "SKU1", Name: "Std", Price: price}
	if _, _, err := client.PhysicalProducts.CreateV2(ctx, hotmart.PhysicalProductV2Request{Name: "Book", Variants: []hotmart.PhysicalProductVariant{variant}}); err != nil {
		t.Fatalf("PhysicalProducts.CreateV2: %v", err)
	}
	if _, _, err := client.PhysicalProducts.CreateBatch(ctx, hotmart.PhysicalProductBatchRequest{Products: []hotmart.PhysicalProductV2Request{{Name: "Book", Variants: []hotmart.PhysicalProductVariant{variant}}}}); err != nil {
		t.Fatalf("PhysicalProducts.CreateBatch: %v", err)
	}
	if _, _, err := client.PhysicalProducts.Update(ctx, "pp-1", hotmart.PhysicalProductUpdateRequest{Name: new("Book 2")}); err != nil {
		t.Fatalf("PhysicalProducts.Update: %v", err)
	}
	if _, _, err := client.PhysicalProducts.UpdateStatus(ctx, "pp-1", hotmart.PhysicalProductStatusRequest{Status: "ACTIVE"}); err != nil {
		t.Fatalf("PhysicalProducts.UpdateStatus: %v", err)
	}
	if _, _, err := client.PhysicalProducts.UpdateVariants(ctx, "pp-1", hotmart.PhysicalProductVariantsRequest{Variants: []hotmart.PhysicalProductVariant{variant}}); err != nil {
		t.Fatalf("PhysicalProducts.UpdateVariants: %v", err)
	}
	cred := hotmart.PartnerCredentialRequest{ClientID: "p-1", ClientSecret: hotmart.NewSecret("p-sec")}
	if _, _, err := client.PhysicalProducts.CreateCredential(ctx, cred); err != nil {
		t.Fatalf("PhysicalProducts.CreateCredential: %v", err)
	}
	if _, _, err := client.PhysicalProducts.UpdateCredential(ctx, "p-1", cred); err != nil {
		t.Fatalf("PhysicalProducts.UpdateCredential: %v", err)
	}
	if _, err := client.PhysicalProducts.DeleteCredential(ctx, "p-1"); err != nil {
		t.Fatalf("PhysicalProducts.DeleteCredential: %v", err)
	}
	wh := hotmart.PhysicalWebhookRequest{URL: "https://example.com/wh", Events: []string{"ORDER_FULFILLMENT"}, Hottok: hotmart.NewSecret("ht")}
	if _, _, err := client.PhysicalProducts.CreateWebhook(ctx, wh); err != nil {
		t.Fatalf("PhysicalProducts.CreateWebhook: %v", err)
	}
	if _, _, err := client.PhysicalProducts.UpdateWebhook(ctx, "wh-1", wh); err != nil {
		t.Fatalf("PhysicalProducts.UpdateWebhook: %v", err)
	}
	if _, err := client.PhysicalProducts.DeleteWebhook(ctx, "wh-1"); err != nil {
		t.Fatalf("PhysicalProducts.DeleteWebhook: %v", err)
	}
	if _, _, err := client.PhysicalProducts.UpdateShipmentStatus(ctx, hotmart.ShipmentStatusRequest{Transaction: "HP123", Status: "SHIPPED"}); err != nil {
		t.Fatalf("PhysicalProducts.UpdateShipmentStatus: %v", err)
	}
	if _, _, err := client.PhysicalProducts.SendShipmentTracking(ctx, hotmart.ShipmentTrackingRequest{Transaction: "HP123", TrackingCode: "BR123"}); err != nil {
		t.Fatalf("PhysicalProducts.SendShipmentTracking: %v", err)
	}

	if len(srv.Requests()) == 0 {
		t.Fatal("expected recorded requests")
	}
	srv.ResetRequests()
	if len(srv.Requests()) != 0 {
		t.Fatal("expected empty requests after reset")
	}
}

// TestServerErrorBranches covers strict server error rejections (auth, method,
// missing query params, unknown JSON fields, undocumented routes, overrides).
func TestServerErrorBranches(t *testing.T) {
	srv := hotmarttest.NewServer(t)

	// Override and remove override.
	srv.Handle(http.MethodGet, "/user/api/v1/me", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})
	resp, err := http.Get(srv.URL() + "/user/api/v1/me") //nolint:noctx
	if err != nil {
		t.Fatalf("GET override: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusTeapot {
		t.Fatalf("status = %d, want 418", resp.StatusCode)
	}
	srv.Handle(http.MethodGet, "/user/api/v1/me", nil)

	// OAuth wrong method and wrong credentials.
	r1, _ := http.Get(srv.TokenURL()) //nolint:noctx
	_ = r1.Body.Close()
	if r1.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("oauth GET status = %d, want 405", r1.StatusCode)
	}
	r2, _ := http.Post(srv.TokenURL(), "application/json", nil) //nolint:noctx
	_ = r2.Body.Close()
	if r2.StatusCode != http.StatusUnauthorized {
		t.Fatalf("oauth bad creds status = %d, want 401", r2.StatusCode)
	}

	// Missing Bearer token.
	r3, _ := http.Get(srv.URL() + "/user/api/v1/me") //nolint:noctx
	_ = r3.Body.Close()
	if r3.StatusCode != http.StatusUnauthorized {
		t.Fatalf("missing bearer status = %d, want 401", r3.StatusCode)
	}

	doAuth := func(method, path, body string) int {
		req, err := http.NewRequestWithContext(context.Background(), method, srv.URL()+path, bytes.NewBufferString(body))
		if err != nil {
			t.Fatalf("new req: %v", err)
		}
		req.Header.Set("Authorization", "Bearer "+hotmarttest.DefaultAccessToken)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("do %s %s: %v", method, path, err)
		}
		_ = res.Body.Close()
		return res.StatusCode
	}

	// Undocumented route -> 404.
	if got := doAuth(http.MethodGet, "/unknown/path", ""); got != http.StatusNotFound {
		t.Fatalf("unknown route status = %d, want 404", got)
	}

	// Missing required query parameters -> 400.
	missingQueryPaths := []string{
		"/payments/api/v1/subscriptions/switch-plan/plans",
		"/club/api/v1/modules",
		"/club/api/v2/modules/m1/pages",
		"/club/api/v1/modules/m1/pages",
		"/club/api/v1/users",
		"/club/api/v1/users/u1/lessons",
	}
	for _, p := range missingQueryPaths {
		if got := doAuth(http.MethodGet, p, ""); got != http.StatusBadRequest {
			t.Errorf("GET %s without query = %d, want 400", p, got)
		}
	}

	// Unknown JSON field on every write route -> 400.
	badBody := `{"unknown_field":1}`
	badBodyRoutes := []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/accounts/api/v1/info"},
		{http.MethodPut, "/payments/api/v1/sales/HP1/billet"},
		{http.MethodPost, "/payments/api/v1/subscriptions/switch-plan"},
		{http.MethodPost, "/payments/api/v1/subscriptions/cancel"},
		{http.MethodPost, "/payments/api/v1/subscriptions/reactivate"},
		{http.MethodPost, "/payments/api/v1/subscriptions/SUB1/cancel"},
		{http.MethodPost, "/payments/api/v1/subscriptions/SUB1/reactivate"},
		{http.MethodPatch, "/payments/api/v1/subscriptions/SUB1"},
		{http.MethodPost, "/payments/api/v1/installments/negotiate"},
		{http.MethodPost, "/payments/api/v1/link"},
		{http.MethodPost, "/payments/api/v1/link/token/charge/value"},
		{http.MethodPost, "/payments/api/v1/link/token/charge/offer"},
		{http.MethodPost, "/payments/api/v1/link/pl-1/offer"},
		{http.MethodPost, "/payments/api/v1/link/pl-1/plan"},
		{http.MethodPut, "/products/api/v1/product/configuration/101"},
		{http.MethodPost, "/products/api/v1/product/101/coupon"},
		{http.MethodPost, "/physicalproducts/api/v1/product"},
		{http.MethodPost, "/physicalproducts/api/v2/product"},
		{http.MethodPost, "/physicalproducts/api/v1/batch/product"},
		{http.MethodPut, "/physicalproducts/api/v1/product/pp-1/status"},
		{http.MethodPatch, "/physicalproducts/api/v1/product/pp-1/variants"},
		{http.MethodPut, "/physicalproducts/api/v1/product/pp-1"},
		{http.MethodPost, "/physicalproducts/api/v1/credentials"},
		{http.MethodPut, "/physicalproducts/api/v1/credentials/c1"},
		{http.MethodPost, "/physicalproducts/api/v1/webhook"},
		{http.MethodPut, "/physicalproducts/api/v1/webhook/w1"},
		{http.MethodPost, "/physicalproducts/api/v1/shipments/status"},
		{http.MethodPost, "/physicalproducts/api/v1/shipments/tracking"},
	}
	for _, rt := range badBodyRoutes {
		if got := doAuth(rt.method, rt.path, badBody); got != http.StatusBadRequest {
			t.Errorf("%s %s bad body = %d, want 400", rt.method, rt.path, got)
		}
	}

	// Verify bad client option panics in Server.Client.
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic on invalid option")
			}
		}()
		srv.Client(hotmart.WithTimeout(-1))
	}()
	// Verify empty credentials panic in Server.Client.
	badSrv := hotmarttest.NewServer(t, hotmarttest.WithCredentials("", ""))
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic on empty credentials")
			}
		}()
		badSrv.Client()
	}()

	// Verify WebhookHeaders helper.
	hottok := hotmart.NewSecret("my-hottok")
	if err := hotmart.VerifyWebhook(hotmarttest.WebhookHeaders(hottok), hottok); err != nil {
		t.Fatalf("VerifyWebhook: %v", err)
	}
	if err := hotmart.VerifyWebhook(hotmarttest.WebhookHeaders(hotmart.NewSecret("wrong")), hottok); !errors.Is(err, hotmart.ErrInvalidWebhookToken) {
		t.Fatalf("expected ErrInvalidWebhookToken, got %v", err)
	}
}
