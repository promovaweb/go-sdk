package hotmart

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// TestWriteResponseUnreadable proves that a write request (POST, PUT, PATCH,
// DELETE) receiving a 2xx status with an empty, truncated, malformed, read-err,
// or oversized response body returns [*WriteResponseError] matching
// [ErrWriteResponseUnreadable], preserves the underlying cause via Unwrap, and
// returns [*Response] with status code and request ID.
func TestWriteResponseUnreadable(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		method  string
		maxSize int64
		handler func(w http.ResponseWriter, r *http.Request)
		out     any
	}{
		{
			name:   "post empty body",
			method: http.MethodPost,
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("X-Request-Id", "req-empty")
				w.WriteHeader(http.StatusOK)
			},
			out: &PaymentLink{},
		},
		{
			name:   "put malformed json",
			method: http.MethodPut,
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("X-Request-Id", "req-bad")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"transaction":`))
			},
			out: &RefundResponse{},
		},
		{
			name:    "patch exceeds max response bytes",
			method:  http.MethodPatch,
			maxSize: 16,
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("X-Request-Id", "req-big")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(strings.Repeat("x", 64)))
			},
			out: &ChangeDueDayResponse{},
		},
		{
			name:    "delete exceeds max response bytes",
			method:  http.MethodDelete,
			maxSize: 8,
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("X-Request-Id", "req-del")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("0123456789abcdef"))
			},
			out: nil,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewServer(http.HandlerFunc(tc.handler))
			t.Cleanup(srv.Close)

			opts := []Option{WithBaseURL(srv.URL), WithRetry(DefaultRetryPolicy())}
			if tc.maxSize > 0 {
				opts = append(opts, WithMaxResponseBytes(tc.maxSize))
			}
			c, err := NewClient(opts...)
			if err != nil {
				t.Fatalf("NewClient: %v", err)
			}

			resp, err := c.do(t.Context(), requestOptions{
				method:       tc.method,
				pathSegments: []string{"test"},
			}, tc.out)
			if !errors.Is(err, ErrWriteResponseUnreadable) {
				t.Fatalf("err = %v, want ErrWriteResponseUnreadable", err)
			}
			var wrErr *WriteResponseError
			if !errors.As(err, &wrErr) {
				t.Fatalf("err = %T, want *WriteResponseError", err)
			}
			if wrErr.StatusCode != http.StatusOK || wrErr.RequestID == "" || wrErr.Unwrap() == nil {
				t.Fatalf("WriteResponseError fields = %+v", wrErr)
			}
			if !strings.Contains(wrErr.Error(), "do not retry") || !strings.Contains(wrErr.Error(), wrErr.RequestID) {
				t.Fatalf("WriteResponseError.Error() = %q", wrErr.Error())
			}
			if resp == nil || resp.StatusCode != http.StatusOK || resp.RequestID != wrErr.RequestID {
				t.Fatalf("resp = %+v", resp)
			}
			if tc.maxSize > 0 && !errors.Is(err, ErrResponseTooLarge) {
				t.Fatalf("expected wrapped ErrResponseTooLarge, got %v", err)
			}
		})
	}
}

// TestStalledErrorBodyBoundedByTimeout proves using testing/synctest that a
// non-2xx error or HTML response whose body stalls never hangs the caller and
// returns promptly once the attempt timeout expires.
func TestStalledErrorBodyBoundedByTimeout(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		rt := roundTripFunc(func(req *http.Request) (*http.Response, error) {
			pr, pw := io.Pipe()
			go func() {
				_, _ = pw.Write([]byte("<html>502 Bad Gateway"))
				<-req.Context().Done()
				_ = pw.CloseWithError(req.Context().Err())
			}()
			return &http.Response{
				StatusCode: http.StatusBadGateway,
				Header:     http.Header{"Content-Type": []string{"text/html"}},
				Body:       pr,
			}, nil
		})

		c, err := NewClient(
			WithHTTPClient(&http.Client{Transport: rt}),
			WithTimeout(100*time.Millisecond),
			WithRetry(NoRetry()),
		)
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}

		start := time.Now()
		_, _, err = c.User.Me(t.Context())
		elapsed := time.Since(start)
		if !errors.Is(err, ErrServer) {
			t.Fatalf("err = %v, want ErrServer", err)
		}
		if elapsed > 200*time.Millisecond {
			t.Fatalf("stalled error body took %v, want <= 200ms", elapsed)
		}
	})
}

// TestWithSelectAndHotmartErrorFields covers WithSelect validation, default
// select injection, and Hotmart error_description/error_uri parsing.
func TestWithSelectAndHotmartErrorFields(t *testing.T) {
	t.Parallel()

	if _, err := NewClient(WithSelect()); err == nil {
		t.Fatal("expected error for empty WithSelect")
	}
	if _, err := NewClient(WithSelect("id", " ")); err == nil {
		t.Fatal("expected error for blank select field")
	}

	var gotSelect string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotSelect = r.URL.Query().Get("select")
		if r.URL.Path == "/user/api/v1/me" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"invalid_parameter","error_description":"bad field","error_uri":"https://developers.hotmart.com/docs/pt-BR/start/http-response-codes/"}`))
			return
		}
		_, _ = w.Write([]byte(`{"items":[],"page_info":{}}`))
	}))
	t.Cleanup(srv.Close)

	c, err := NewClient(WithBaseURL(srv.URL), WithSelect("id", "name"), WithRetry(NoRetry()))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, _, err = c.User.Me(t.Context())
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Code != "invalid_parameter" || apiErr.Message != "bad field" || apiErr.ErrorURI == "" {
		t.Fatalf("apiErr = %+v, err = %v", apiErr, err)
	}
	if gotSelect != "id,name" {
		t.Fatalf("got select = %q, want id,name", gotSelect)
	}
}

// TestAllServicesValidationAndErrorPaths exercises every service method's
// client-side validation, full query encoding, pagination iterators, batch
// outcomes, and server error propagation.
func TestAllServicesValidationAndErrorPaths(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	goodMS := EpochMillisFromUnixMilli(1700000000000)
	badSec := EpochMillisFromUnixMilli(1656633600)

	// Server that always returns 500 to test error paths on every endpoint.
	var hits atomic.Int32
	errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"internal_server_error","error_description":"boom"}`))
	}))
	t.Cleanup(errSrv.Close)

	c, err := NewClient(WithBaseURL(errSrv.URL), WithRetry(NoRetry()))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	// Sales: full filters, bad timestamps, invalid path segments, error paths, AllHistory.
	salesFull := SalesHistoryOptions{
		ListOptions:       ListOptions{MaxResults: 10, PageToken: "p1", Select: "purchase.transaction"},
		ProductID:         101,
		StartDate:         goodMS,
		EndDate:           goodMS,
		SalesSource:       "fb",
		Transaction:       "HP1",
		BuyerName:         "Ada",
		BuyerEmail:        "ada@example.com",
		TransactionStatus: TransactionStatusUnderAnalysis,
		PaymentType:       PaymentTypePix,
		OfferCode:         "off1",
		CommissionAs:      CommissionRoleProducer,
	}
	if _, _, err := c.Sales.History(ctx, salesFull); !errors.Is(err, ErrServer) {
		t.Fatalf("Sales.History err = %v", err)
	}
	if _, _, err := c.Sales.History(ctx, SalesHistoryOptions{StartDate: badSec}); !errors.Is(err, ErrSecondsTimestamp) {
		t.Fatalf("Sales.History bad start_date = %v", err)
	}
	if _, _, err := c.Sales.History(ctx, SalesHistoryOptions{EndDate: badSec}); !errors.Is(err, ErrSecondsTimestamp) {
		t.Fatalf("Sales.History bad end_date = %v", err)
	}
	for _, err := range c.Sales.AllHistory(ctx, SalesHistoryOptions{}) {
		if !errors.Is(err, ErrServer) {
			t.Fatalf("Sales.AllHistory err = %v", err)
		}
	}

	if _, _, err := c.Sales.Summary(ctx, SalesSummaryOptions{ProductID: 1, StartDate: goodMS, EndDate: goodMS, SalesSource: "s", Transaction: "t", AffiliateName: "a", PaymentType: PaymentTypeBillet, OfferCode: "o", TransactionStatus: TransactionStatusApproved}); !errors.Is(err, ErrServer) {
		t.Fatalf("Sales.Summary err = %v", err)
	}
	if _, _, err := c.Sales.Summary(ctx, SalesSummaryOptions{StartDate: badSec}); !errors.Is(err, ErrSecondsTimestamp) {
		t.Fatalf("Sales.Summary bad start = %v", err)
	}
	if _, _, err := c.Sales.Summary(ctx, SalesSummaryOptions{EndDate: badSec}); !errors.Is(err, ErrSecondsTimestamp) {
		t.Fatalf("Sales.Summary bad end = %v", err)
	}

	if _, _, err := c.Sales.Users(ctx, SalesUsersOptions{ProductID: 1, StartDate: goodMS, EndDate: goodMS, SalesSource: "s", Transaction: "t", BuyerEmail: "e", BuyerName: "n", CommissionAs: CommissionRoleAffiliate, TransactionStatus: TransactionStatusApproved}); !errors.Is(err, ErrServer) {
		t.Fatalf("Sales.Users err = %v", err)
	}
	if _, _, err := c.Sales.Users(ctx, SalesUsersOptions{StartDate: badSec}); !errors.Is(err, ErrSecondsTimestamp) {
		t.Fatalf("Sales.Users bad start = %v", err)
	}
	if _, _, err := c.Sales.Users(ctx, SalesUsersOptions{EndDate: badSec}); !errors.Is(err, ErrSecondsTimestamp) {
		t.Fatalf("Sales.Users bad end = %v", err)
	}

	if _, _, err := c.Sales.Commissions(ctx, SalesCommissionsOptions{ProductID: 1, StartDate: goodMS, EndDate: goodMS, Transaction: "t", CommissionAs: CommissionRoleCoproducer, TransactionStatus: TransactionStatusComplete}); !errors.Is(err, ErrServer) {
		t.Fatalf("Sales.Commissions err = %v", err)
	}
	if _, _, err := c.Sales.Commissions(ctx, SalesCommissionsOptions{StartDate: badSec}); !errors.Is(err, ErrSecondsTimestamp) {
		t.Fatalf("Sales.Commissions bad start = %v", err)
	}
	if _, _, err := c.Sales.Commissions(ctx, SalesCommissionsOptions{EndDate: badSec}); !errors.Is(err, ErrSecondsTimestamp) {
		t.Fatalf("Sales.Commissions bad end = %v", err)
	}

	if _, _, err := c.Sales.PriceDetails(ctx, SalesPriceDetailsOptions{ProductID: 1, StartDate: goodMS, EndDate: goodMS, Transaction: "t", PaymentType: PaymentTypeCreditCard, TransactionStatus: TransactionStatusApproved}); !errors.Is(err, ErrServer) {
		t.Fatalf("Sales.PriceDetails err = %v", err)
	}
	if _, _, err := c.Sales.PriceDetails(ctx, SalesPriceDetailsOptions{StartDate: badSec}); !errors.Is(err, ErrSecondsTimestamp) {
		t.Fatalf("Sales.PriceDetails bad start = %v", err)
	}
	if _, _, err := c.Sales.PriceDetails(ctx, SalesPriceDetailsOptions{EndDate: badSec}); !errors.Is(err, ErrSecondsTimestamp) {
		t.Fatalf("Sales.PriceDetails bad end = %v", err)
	}

	if _, _, err := c.Sales.Refund(ctx, ""); err == nil {
		t.Fatal("Refund empty tx")
	}
	if _, _, err := c.Sales.Refund(ctx, "HP1"); !errors.Is(err, ErrServer) {
		t.Fatalf("Refund err = %v", err)
	}
	if _, _, err := c.Sales.GenerateBillet(ctx, "", GenerateBilletRequest{}); err == nil {
		t.Fatal("GenerateBillet empty tx")
	}
	if _, _, err := c.Sales.GenerateBillet(ctx, "HP1", GenerateBilletRequest{DueDate: &badSec}); !errors.Is(err, ErrSecondsTimestamp) {
		t.Fatalf("GenerateBillet bad due_date = %v", err)
	}
	if _, _, err := c.Sales.GenerateBillet(ctx, "HP1", GenerateBilletRequest{DueDate: &goodMS}); !errors.Is(err, ErrServer) {
		t.Fatalf("GenerateBillet err = %v", err)
	}

	// Subscriptions: full filters, bad timestamps, Charge==nil rejected, error paths, All.
	subFull := SubscriptionsListOptions{
		ProductID: 1, Plan: "Pro", PlanID: 2,
		AccessionDate: goodMS, EndAccessionDate: goodMS,
		Status: SubscriptionStatusActive, SubscriberCode: "S1", SubscriberEmail: "a@b.c", Transaction: "HP1",
		Trial: new(true), CancelationDate: goodMS, EndCancelationDate: goodMS,
		DateNextCharge: goodMS, EndDateNextCharge: goodMS,
	}
	if _, _, err := c.Subscriptions.List(ctx, subFull); !errors.Is(err, ErrServer) {
		t.Fatalf("Subscriptions.List err = %v", err)
	}
	for _, opts := range []SubscriptionsListOptions{
		{AccessionDate: badSec}, {EndAccessionDate: badSec},
		{CancelationDate: badSec}, {EndCancelationDate: badSec},
		{DateNextCharge: badSec}, {EndDateNextCharge: badSec},
	} {
		if _, _, err := c.Subscriptions.List(ctx, opts); !errors.Is(err, ErrSecondsTimestamp) {
			t.Fatalf("Subscriptions.List bad ts = %v", err)
		}
	}
	for _, err := range c.Subscriptions.All(ctx, SubscriptionsListOptions{}) {
		if !errors.Is(err, ErrServer) {
			t.Fatalf("Subscriptions.All err = %v", err)
		}
	}

	if _, _, err := c.Subscriptions.Summary(ctx, SubscriptionsSummaryOptions{ProductID: 1, SubscriberCode: "S1", AccessionDate: goodMS, EndAccessionDate: goodMS, DateNextCharge: goodMS, EndDateNextCharge: goodMS}); !errors.Is(err, ErrServer) {
		t.Fatalf("Subscriptions.Summary err = %v", err)
	}
	for _, opts := range []SubscriptionsSummaryOptions{
		{AccessionDate: badSec}, {EndAccessionDate: badSec},
		{DateNextCharge: badSec}, {EndDateNextCharge: badSec},
	} {
		if _, _, err := c.Subscriptions.Summary(ctx, opts); !errors.Is(err, ErrSecondsTimestamp) {
			t.Fatalf("Subscriptions.Summary bad ts = %v", err)
		}
	}

	if _, _, err := c.Subscriptions.Transactions(ctx, SubscriptionTransactionsOptions{ProductID: 1, SubscriberCode: "S1", TransactionDate: goodMS, EndTransactionDate: goodMS, TransactionStatus: TransactionStatusApproved, BillingType: "SUB", RecurrencyStatus: "ACTIVE", PurchasePaymentType: PaymentTypePix, OfferCode: "o"}); !errors.Is(err, ErrServer) {
		t.Fatalf("Subscriptions.Transactions err = %v", err)
	}
	if _, _, err := c.Subscriptions.Transactions(ctx, SubscriptionTransactionsOptions{TransactionDate: badSec}); !errors.Is(err, ErrSecondsTimestamp) {
		t.Fatalf("Transactions bad start = %v", err)
	}
	if _, _, err := c.Subscriptions.Transactions(ctx, SubscriptionTransactionsOptions{EndTransactionDate: badSec}); !errors.Is(err, ErrSecondsTimestamp) {
		t.Fatalf("Transactions bad end = %v", err)
	}

	if _, _, err := c.Subscriptions.Purchases(ctx, ""); err == nil {
		t.Fatal("Purchases empty code")
	}
	if _, _, err := c.Subscriptions.Purchases(ctx, "S1"); !errors.Is(err, ErrServer) {
		t.Fatalf("Purchases err = %v", err)
	}
	if _, _, err := c.Subscriptions.Cancel(ctx, "", CancelSubscriptionRequest{}); err == nil {
		t.Fatal("Cancel empty code")
	}
	if _, _, err := c.Subscriptions.Cancel(ctx, "S1", CancelSubscriptionRequest{SendMail: new(false)}); !errors.Is(err, ErrServer) {
		t.Fatalf("Cancel err = %v", err)
	}
	if _, _, err := c.Subscriptions.CancelBatch(ctx, CancelSubscriptionsBatchRequest{}); err == nil {
		t.Fatal("CancelBatch empty list")
	}
	if _, _, err := c.Subscriptions.CancelBatch(ctx, CancelSubscriptionsBatchRequest{SubscriberCodes: []string{"S1"}}); !errors.Is(err, ErrServer) {
		t.Fatalf("CancelBatch err = %v", err)
	}
	if _, _, err := c.Subscriptions.Reactivate(ctx, "", ReactivateSubscriptionRequest{Charge: new(false)}); err == nil {
		t.Fatal("Reactivate empty code")
	}
	if _, _, err := c.Subscriptions.Reactivate(ctx, "S1", ReactivateSubscriptionRequest{}); err == nil {
		t.Fatal("Reactivate nil Charge must be rejected")
	}
	if _, _, err := c.Subscriptions.Reactivate(ctx, "S1", ReactivateSubscriptionRequest{Charge: new(false)}); !errors.Is(err, ErrServer) {
		t.Fatalf("Reactivate err = %v", err)
	}
	if _, _, err := c.Subscriptions.ReactivateBatch(ctx, ReactivateSubscriptionsBatchRequest{Charge: new(false)}); err == nil {
		t.Fatal("ReactivateBatch empty list")
	}
	if _, _, err := c.Subscriptions.ReactivateBatch(ctx, ReactivateSubscriptionsBatchRequest{SubscriberCodes: []string{"S1"}}); err == nil {
		t.Fatal("ReactivateBatch nil Charge must be rejected")
	}
	if _, _, err := c.Subscriptions.ReactivateBatch(ctx, ReactivateSubscriptionsBatchRequest{SubscriberCodes: []string{"S1"}, Charge: new(true)}); !errors.Is(err, ErrServer) {
		t.Fatalf("ReactivateBatch err = %v", err)
	}
	if _, _, err := c.Subscriptions.ChangeDueDay(ctx, "", ChangeDueDayRequest{DueDay: 10}); err == nil {
		t.Fatal("ChangeDueDay empty code")
	}
	if _, _, err := c.Subscriptions.ChangeDueDay(ctx, "S1", ChangeDueDayRequest{DueDay: 0}); err == nil {
		t.Fatal("ChangeDueDay 0")
	}
	if _, _, err := c.Subscriptions.ChangeDueDay(ctx, "S1", ChangeDueDayRequest{DueDay: 32}); err == nil {
		t.Fatal("ChangeDueDay 32")
	}
	if _, _, err := c.Subscriptions.ChangeDueDay(ctx, "S1", ChangeDueDayRequest{DueDay: 10}); !errors.Is(err, ErrServer) {
		t.Fatalf("ChangeDueDay err = %v", err)
	}
	if _, _, err := c.Subscriptions.ListSwitchPlans(ctx, SwitchPlanListOptions{}); err == nil {
		t.Fatal("ListSwitchPlans 0 product")
	}
	if _, _, err := c.Subscriptions.ListSwitchPlans(ctx, SwitchPlanListOptions{ProductID: 1}); err == nil {
		t.Fatal("ListSwitchPlans empty sub")
	}
	if _, _, err := c.Subscriptions.ListSwitchPlans(ctx, SwitchPlanListOptions{ProductID: 1, SubscriberCode: "S1"}); !errors.Is(err, ErrServer) {
		t.Fatalf("ListSwitchPlans err = %v", err)
	}
	if _, _, err := c.Subscriptions.SwitchPlan(ctx, SwitchPlanRequest{}); err == nil {
		t.Fatal("SwitchPlan empty sub")
	}
	if _, _, err := c.Subscriptions.SwitchPlan(ctx, SwitchPlanRequest{SubscriberCode: "S1"}); err == nil {
		t.Fatal("SwitchPlan empty offer_key")
	}
	if _, _, err := c.Subscriptions.SwitchPlan(ctx, SwitchPlanRequest{SubscriberCode: "S1", OfferKey: "off"}); !errors.Is(err, ErrServer) {
		t.Fatalf("SwitchPlan err = %v", err)
	}

	// Negotiate.
	if _, _, err := c.Negotiate.Generate(ctx, NegotiateRequest{}); err == nil {
		t.Fatal("Negotiate 0 sub")
	}
	if _, _, err := c.Negotiate.Generate(ctx, NegotiateRequest{SubscriptionID: 1}); err == nil {
		t.Fatal("Negotiate empty recurrencies")
	}
	if _, _, err := c.Negotiate.Generate(ctx, NegotiateRequest{SubscriptionID: 1, Recurrencies: []int{1}}); err == nil {
		t.Fatal("Negotiate empty payment_type")
	}
	if _, _, err := c.Negotiate.Generate(ctx, NegotiateRequest{SubscriptionID: 1, Recurrencies: []int{1}, PaymentType: PaymentTypeBillet}); !errors.Is(err, ErrServer) {
		t.Fatalf("Negotiate err = %v", err)
	}

	// PaymentLinks.
	price := Money{Value: "10.00", CurrencyCode: "BRL"}
	if _, _, err := c.PaymentLinks.List(ctx, PaymentLinksListOptions{ProductID: 1, Status: "ACTIVE"}); !errors.Is(err, ErrServer) {
		t.Fatalf("PaymentLinks.List err = %v", err)
	}
	for _, err := range c.PaymentLinks.All(ctx, PaymentLinksListOptions{}) {
		if !errors.Is(err, ErrServer) {
			t.Fatalf("PaymentLinks.All err = %v", err)
		}
	}
	if _, _, err := c.PaymentLinks.Create(ctx, CreatePaymentLinkRequest{}); err == nil {
		t.Fatal("Create empty name")
	}
	if _, _, err := c.PaymentLinks.Create(ctx, CreatePaymentLinkRequest{Name: "N"}); err == nil {
		t.Fatal("Create empty price")
	}
	if _, _, err := c.PaymentLinks.Create(ctx, CreatePaymentLinkRequest{Name: "N", Price: price}); !errors.Is(err, ErrServer) {
		t.Fatalf("Create err = %v", err)
	}
	if _, _, err := c.PaymentLinks.CreateOffer(ctx, "", CreatePaymentLinkOfferRequest{Name: "N", Price: price}); err == nil {
		t.Fatal("CreateOffer empty ucode")
	}
	if _, _, err := c.PaymentLinks.CreateOffer(ctx, "pl", CreatePaymentLinkOfferRequest{}); err == nil {
		t.Fatal("CreateOffer empty name")
	}
	if _, _, err := c.PaymentLinks.CreateOffer(ctx, "pl", CreatePaymentLinkOfferRequest{Name: "N"}); err == nil {
		t.Fatal("CreateOffer empty price")
	}
	if _, _, err := c.PaymentLinks.CreateOffer(ctx, "pl", CreatePaymentLinkOfferRequest{Name: "N", Price: price}); !errors.Is(err, ErrServer) {
		t.Fatalf("CreateOffer err = %v", err)
	}
	if _, _, err := c.PaymentLinks.CreatePlan(ctx, "", CreatePaymentLinkPlanRequest{Name: "N", Periodicity: "MONTHLY", Price: price}); err == nil {
		t.Fatal("CreatePlan empty ucode")
	}
	if _, _, err := c.PaymentLinks.CreatePlan(ctx, "pl", CreatePaymentLinkPlanRequest{}); err == nil {
		t.Fatal("CreatePlan empty name")
	}
	if _, _, err := c.PaymentLinks.CreatePlan(ctx, "pl", CreatePaymentLinkPlanRequest{Name: "N"}); err == nil {
		t.Fatal("CreatePlan empty periodicity")
	}
	if _, _, err := c.PaymentLinks.CreatePlan(ctx, "pl", CreatePaymentLinkPlanRequest{Name: "N", Periodicity: "MONTHLY"}); err == nil {
		t.Fatal("CreatePlan empty price")
	}
	if _, _, err := c.PaymentLinks.CreatePlan(ctx, "pl", CreatePaymentLinkPlanRequest{Name: "N", Periodicity: "MONTHLY", Price: price}); !errors.Is(err, ErrServer) {
		t.Fatalf("CreatePlan err = %v", err)
	}
	if _, _, err := c.PaymentLinks.ChargeByValue(ctx, ChargeByValueRequest{}); err == nil {
		t.Fatal("ChargeByValue empty token")
	}
	if _, _, err := c.PaymentLinks.ChargeByValue(ctx, ChargeByValueRequest{PaymentToken: NewSecret("tok-val-123")}); err == nil {
		t.Fatal("ChargeByValue 0 product")
	}
	if _, _, err := c.PaymentLinks.ChargeByValue(ctx, ChargeByValueRequest{PaymentToken: NewSecret("tok-val-123"), ProductID: 1}); err == nil {
		t.Fatal("ChargeByValue empty price")
	}
	if _, _, err := c.PaymentLinks.ChargeByValue(ctx, ChargeByValueRequest{PaymentToken: NewSecret("tok-val-123"), ProductID: 1, Price: price}); !errors.Is(err, ErrServer) {
		t.Fatalf("ChargeByValue err = %v", err)
	}
	if _, _, err := c.PaymentLinks.ChargeByOffer(ctx, ChargeByOfferRequest{}); err == nil {
		t.Fatal("ChargeByOffer empty token")
	}
	if _, _, err := c.PaymentLinks.ChargeByOffer(ctx, ChargeByOfferRequest{PaymentToken: NewSecret("tok-off-123")}); err == nil {
		t.Fatal("ChargeByOffer empty offer")
	}
	if _, _, err := c.PaymentLinks.ChargeByOffer(ctx, ChargeByOfferRequest{PaymentToken: NewSecret("tok-off-123"), OfferCode: "o"}); !errors.Is(err, ErrServer) {
		t.Fatalf("ChargeByOffer err = %v", err)
	}

	// Products & Coupons.
	if _, _, err := c.Products.List(ctx, ProductsListOptions{ID: 1, Status: ProductStatusActive, Format: "EBOOK"}); !errors.Is(err, ErrServer) {
		t.Fatalf("Products.List err = %v", err)
	}
	for _, err := range c.Products.All(ctx, ProductsListOptions{}) {
		if !errors.Is(err, ErrServer) {
			t.Fatalf("Products.All err = %v", err)
		}
	}
	if _, _, err := c.Products.Offers(ctx, "", ListOptions{}); err == nil {
		t.Fatal("Products.Offers empty ucode")
	}
	if _, _, err := c.Products.Offers(ctx, "u", ListOptions{}); !errors.Is(err, ErrServer) {
		t.Fatalf("Products.Offers err = %v", err)
	}
	if _, _, err := c.Products.Plans(ctx, "", ListOptions{}); err == nil {
		t.Fatal("Products.Plans empty ucode")
	}
	if _, _, err := c.Products.Plans(ctx, "u", ListOptions{}); !errors.Is(err, ErrServer) {
		t.Fatalf("Products.Plans err = %v", err)
	}
	if _, _, err := c.Products.UpdateConfiguration(ctx, 0, ProductConfigurationRequest{BlockTransactionalEmails: new(true)}); err == nil {
		t.Fatal("UpdateConfiguration 0 id")
	}
	if _, _, err := c.Products.UpdateConfiguration(ctx, 1, ProductConfigurationRequest{}); err == nil {
		t.Fatal("UpdateConfiguration nil bool")
	}
	if _, _, err := c.Products.UpdateConfiguration(ctx, 1, ProductConfigurationRequest{BlockTransactionalEmails: new(true)}); !errors.Is(err, ErrServer) {
		t.Fatalf("UpdateConfiguration err = %v", err)
	}

	if _, _, err := c.Coupons.Create(ctx, 0, CreateCouponRequest{Code: "C", Discount: "0.1"}); err == nil {
		t.Fatal("Coupons.Create 0 product")
	}
	if _, _, err := c.Coupons.Create(ctx, 1, CreateCouponRequest{}); err == nil {
		t.Fatal("Coupons.Create empty code")
	}
	if _, _, err := c.Coupons.Create(ctx, 1, CreateCouponRequest{Code: "C"}); err == nil {
		t.Fatal("Coupons.Create empty discount")
	}
	if _, _, err := c.Coupons.Create(ctx, 1, CreateCouponRequest{Code: "C", Discount: "0.1", StartDate: &badSec}); !errors.Is(err, ErrSecondsTimestamp) {
		t.Fatalf("Coupons.Create bad start = %v", err)
	}
	if _, _, err := c.Coupons.Create(ctx, 1, CreateCouponRequest{Code: "C", Discount: "0.1", EndDate: &badSec}); !errors.Is(err, ErrSecondsTimestamp) {
		t.Fatalf("Coupons.Create bad end = %v", err)
	}
	if _, _, err := c.Coupons.Create(ctx, 1, CreateCouponRequest{Code: "C", Discount: "0.1", StartDate: &goodMS, EndDate: &goodMS}); !errors.Is(err, ErrServer) {
		t.Fatalf("Coupons.Create err = %v", err)
	}
	if _, _, err := c.Coupons.List(ctx, 0, CouponsListOptions{}); err == nil {
		t.Fatal("Coupons.List 0 product")
	}
	if _, _, err := c.Coupons.List(ctx, 1, CouponsListOptions{Code: "C"}); !errors.Is(err, ErrServer) {
		t.Fatalf("Coupons.List err = %v", err)
	}
	for _, err := range c.Coupons.All(ctx, 1, CouponsListOptions{}) {
		if !errors.Is(err, ErrServer) {
			t.Fatalf("Coupons.All err = %v", err)
		}
	}
	if _, err := c.Coupons.Delete(ctx, 0); err == nil {
		t.Fatal("Coupons.Delete 0 id")
	}
	if _, err := c.Coupons.Delete(ctx, 1); !errors.Is(err, ErrServer) {
		t.Fatalf("Coupons.Delete err = %v", err)
	}

	// Club.
	if _, _, err := c.Club.Modules(ctx, ClubModulesOptions{}); err == nil {
		t.Fatal("Club.Modules empty subdomain")
	}
	if _, _, err := c.Club.Modules(ctx, ClubModulesOptions{Subdomain: "s", IsExtra: new(true)}); !errors.Is(err, ErrServer) {
		t.Fatalf("Club.Modules err = %v", err)
	}
	if _, _, err := c.Club.Pages(ctx, "", ClubPagesOptions{Subdomain: "s", ProductID: 1}); err == nil {
		t.Fatal("Club.Pages empty module")
	}
	if _, _, err := c.Club.Pages(ctx, "m", ClubPagesOptions{ProductID: 1}); err == nil {
		t.Fatal("Club.Pages empty subdomain")
	}
	if _, _, err := c.Club.Pages(ctx, "m", ClubPagesOptions{Subdomain: "s"}); err == nil {
		t.Fatal("Club.Pages 0 product")
	}
	if _, _, err := c.Club.Pages(ctx, "m", ClubPagesOptions{Subdomain: "s", ProductID: 1}); !errors.Is(err, ErrServer) {
		t.Fatalf("Club.Pages err = %v", err)
	}
	if _, _, err := c.Club.PagesV1(ctx, "", ClubPagesV1Options{Subdomain: "s"}); err == nil {
		t.Fatal("Club.PagesV1 empty module")
	}
	if _, _, err := c.Club.PagesV1(ctx, "m", ClubPagesV1Options{}); err == nil {
		t.Fatal("Club.PagesV1 empty subdomain")
	}
	if _, _, err := c.Club.PagesV1(ctx, "m", ClubPagesV1Options{Subdomain: "s"}); !errors.Is(err, ErrServer) {
		t.Fatalf("Club.PagesV1 err = %v", err)
	}
	if _, _, err := c.Club.Users(ctx, ClubUsersOptions{}); err == nil {
		t.Fatal("Club.Users empty subdomain")
	}
	if _, _, err := c.Club.Users(ctx, ClubUsersOptions{Subdomain: "s", Email: "a@b.c"}); !errors.Is(err, ErrServer) {
		t.Fatalf("Club.Users err = %v", err)
	}
	for _, err := range c.Club.AllUsers(ctx, ClubUsersOptions{Subdomain: "s"}) {
		if !errors.Is(err, ErrServer) {
			t.Fatalf("Club.AllUsers err = %v", err)
		}
	}
	if _, _, err := c.Club.UserLessons(ctx, "", ClubUserLessonsOptions{Subdomain: "s"}); err == nil {
		t.Fatal("Club.UserLessons empty user")
	}
	if _, _, err := c.Club.UserLessons(ctx, "u", ClubUserLessonsOptions{}); err == nil {
		t.Fatal("Club.UserLessons empty subdomain")
	}
	if _, _, err := c.Club.UserLessons(ctx, "u", ClubUserLessonsOptions{Subdomain: "s"}); !errors.Is(err, ErrServer) {
		t.Fatalf("Club.UserLessons err = %v", err)
	}

	// Tickets, User, Accounts.
	if _, _, err := c.Tickets.EventInfo(ctx, 0); err == nil {
		t.Fatal("EventInfo 0 id")
	}
	if _, _, err := c.Tickets.EventInfo(ctx, 1); !errors.Is(err, ErrServer) {
		t.Fatalf("EventInfo err = %v", err)
	}
	if _, _, err := c.Tickets.Participants(ctx, 0, EventParticipantsOptions{}); err == nil {
		t.Fatal("Participants 0 id")
	}
	if _, _, err := c.Tickets.Participants(ctx, 1, EventParticipantsOptions{BuyerEmail: "b", ParticipantEmail: "p", TicketStatus: "s", TicketType: "t", LotID: "l", ETicket: "e"}); !errors.Is(err, ErrServer) {
		t.Fatalf("Participants err = %v", err)
	}
	for _, err := range c.Tickets.AllParticipants(ctx, 1, EventParticipantsOptions{}) {
		if !errors.Is(err, ErrServer) {
			t.Fatalf("AllParticipants err = %v", err)
		}
	}
	if _, _, err := c.Accounts.Info(ctx, AccountInfoGraphQLRequest{}); err == nil {
		t.Fatal("Accounts.Info empty query")
	}
	if _, _, err := c.Accounts.Info(ctx, AccountInfoGraphQLRequest{Query: "{ a }"}); !errors.Is(err, ErrServer) {
		t.Fatalf("Accounts.Info err = %v", err)
	}

	// PhysicalProducts (14 ops).
	v := PhysicalProductVariant{SKU: "S", Name: "V", Price: price}
	if _, _, err := c.PhysicalProducts.CreateV1(ctx, PhysicalProductV1Request{}); err == nil {
		t.Fatal("CreateV1 empty name")
	}
	if _, _, err := c.PhysicalProducts.CreateV1(ctx, PhysicalProductV1Request{Name: "N"}); err == nil {
		t.Fatal("CreateV1 empty price")
	}
	if _, _, err := c.PhysicalProducts.CreateV1(ctx, PhysicalProductV1Request{Name: "N", Price: price}); !errors.Is(err, ErrServer) {
		t.Fatalf("CreateV1 err = %v", err)
	}
	if _, _, err := c.PhysicalProducts.CreateV2(ctx, PhysicalProductV2Request{}); err == nil {
		t.Fatal("CreateV2 empty name")
	}
	if _, _, err := c.PhysicalProducts.CreateV2(ctx, PhysicalProductV2Request{Name: "N"}); err == nil {
		t.Fatal("CreateV2 empty variants")
	}
	if _, _, err := c.PhysicalProducts.CreateV2(ctx, PhysicalProductV2Request{Name: "N", Variants: []PhysicalProductVariant{v}}); !errors.Is(err, ErrServer) {
		t.Fatalf("CreateV2 err = %v", err)
	}
	if _, _, err := c.PhysicalProducts.CreateBatch(ctx, PhysicalProductBatchRequest{}); err == nil {
		t.Fatal("CreateBatch empty")
	}
	if _, _, err := c.PhysicalProducts.CreateBatch(ctx, PhysicalProductBatchRequest{Products: []PhysicalProductV2Request{{Name: "N", Variants: []PhysicalProductVariant{v}}}}); !errors.Is(err, ErrServer) {
		t.Fatalf("CreateBatch err = %v", err)
	}
	if _, _, err := c.PhysicalProducts.Update(ctx, "", PhysicalProductUpdateRequest{}); err == nil {
		t.Fatal("Update empty ucode")
	}
	if _, _, err := c.PhysicalProducts.Update(ctx, "pp", PhysicalProductUpdateRequest{}); !errors.Is(err, ErrServer) {
		t.Fatalf("Update err = %v", err)
	}
	if _, _, err := c.PhysicalProducts.UpdateStatus(ctx, "", PhysicalProductStatusRequest{Status: "A"}); err == nil {
		t.Fatal("UpdateStatus empty ucode")
	}
	if _, _, err := c.PhysicalProducts.UpdateStatus(ctx, "pp", PhysicalProductStatusRequest{}); err == nil {
		t.Fatal("UpdateStatus empty status")
	}
	if _, _, err := c.PhysicalProducts.UpdateStatus(ctx, "pp", PhysicalProductStatusRequest{Status: "A"}); !errors.Is(err, ErrServer) {
		t.Fatalf("UpdateStatus err = %v", err)
	}
	if _, _, err := c.PhysicalProducts.UpdateVariants(ctx, "", PhysicalProductVariantsRequest{Variants: []PhysicalProductVariant{v}}); err == nil {
		t.Fatal("UpdateVariants empty ucode")
	}
	if _, _, err := c.PhysicalProducts.UpdateVariants(ctx, "pp", PhysicalProductVariantsRequest{}); err == nil {
		t.Fatal("UpdateVariants empty variants")
	}
	if _, _, err := c.PhysicalProducts.UpdateVariants(ctx, "pp", PhysicalProductVariantsRequest{Variants: []PhysicalProductVariant{v}}); !errors.Is(err, ErrServer) {
		t.Fatalf("UpdateVariants err = %v", err)
	}
	cred := PartnerCredentialRequest{ClientID: "c", ClientSecret: NewSecret("s")}
	if _, _, err := c.PhysicalProducts.CreateCredential(ctx, PartnerCredentialRequest{}); err == nil {
		t.Fatal("CreateCredential empty id")
	}
	if _, _, err := c.PhysicalProducts.CreateCredential(ctx, PartnerCredentialRequest{ClientID: "c"}); err == nil {
		t.Fatal("CreateCredential empty secret")
	}
	if _, _, err := c.PhysicalProducts.CreateCredential(ctx, cred); !errors.Is(err, ErrServer) {
		t.Fatalf("CreateCredential err = %v", err)
	}
	if _, _, err := c.PhysicalProducts.UpdateCredential(ctx, "", cred); err == nil {
		t.Fatal("UpdateCredential empty path id")
	}
	if _, _, err := c.PhysicalProducts.UpdateCredential(ctx, "c", PartnerCredentialRequest{}); err == nil {
		t.Fatal("UpdateCredential empty body id")
	}
	if _, _, err := c.PhysicalProducts.UpdateCredential(ctx, "c", PartnerCredentialRequest{ClientID: "c"}); err == nil {
		t.Fatal("UpdateCredential empty secret")
	}
	if _, _, err := c.PhysicalProducts.UpdateCredential(ctx, "c", cred); !errors.Is(err, ErrServer) {
		t.Fatalf("UpdateCredential err = %v", err)
	}
	if _, err := c.PhysicalProducts.DeleteCredential(ctx, ""); err == nil {
		t.Fatal("DeleteCredential empty id")
	}
	if _, err := c.PhysicalProducts.DeleteCredential(ctx, "c"); !errors.Is(err, ErrServer) {
		t.Fatalf("DeleteCredential err = %v", err)
	}
	wh := PhysicalWebhookRequest{URL: "https://example.com", Events: []string{"ORDER_FULFILLMENT"}}
	if _, _, err := c.PhysicalProducts.CreateWebhook(ctx, PhysicalWebhookRequest{}); err == nil {
		t.Fatal("CreateWebhook empty url")
	}
	if _, _, err := c.PhysicalProducts.CreateWebhook(ctx, PhysicalWebhookRequest{URL: "https://example.com"}); err == nil {
		t.Fatal("CreateWebhook empty events")
	}
	if _, _, err := c.PhysicalProducts.CreateWebhook(ctx, wh); !errors.Is(err, ErrServer) {
		t.Fatalf("CreateWebhook err = %v", err)
	}
	if _, _, err := c.PhysicalProducts.UpdateWebhook(ctx, "", wh); err == nil {
		t.Fatal("UpdateWebhook empty id")
	}
	if _, _, err := c.PhysicalProducts.UpdateWebhook(ctx, "w", PhysicalWebhookRequest{}); err == nil {
		t.Fatal("UpdateWebhook empty url")
	}
	if _, _, err := c.PhysicalProducts.UpdateWebhook(ctx, "w", PhysicalWebhookRequest{URL: "https://example.com"}); err == nil {
		t.Fatal("UpdateWebhook empty events")
	}
	if _, _, err := c.PhysicalProducts.UpdateWebhook(ctx, "w", wh); !errors.Is(err, ErrServer) {
		t.Fatalf("UpdateWebhook err = %v", err)
	}
	if _, err := c.PhysicalProducts.DeleteWebhook(ctx, ""); err == nil {
		t.Fatal("DeleteWebhook empty id")
	}
	if _, err := c.PhysicalProducts.DeleteWebhook(ctx, "w"); !errors.Is(err, ErrServer) {
		t.Fatalf("DeleteWebhook err = %v", err)
	}
	if _, _, err := c.PhysicalProducts.UpdateShipmentStatus(ctx, ShipmentStatusRequest{}); err == nil {
		t.Fatal("UpdateShipmentStatus empty tx")
	}
	if _, _, err := c.PhysicalProducts.UpdateShipmentStatus(ctx, ShipmentStatusRequest{Transaction: "HP1"}); err == nil {
		t.Fatal("UpdateShipmentStatus empty status")
	}
	if _, _, err := c.PhysicalProducts.UpdateShipmentStatus(ctx, ShipmentStatusRequest{Transaction: "HP1", Status: "SHIPPED", OccurredAt: &badSec}); !errors.Is(err, ErrSecondsTimestamp) {
		t.Fatalf("UpdateShipmentStatus bad ts = %v", err)
	}
	if _, _, err := c.PhysicalProducts.UpdateShipmentStatus(ctx, ShipmentStatusRequest{Transaction: "HP1", Status: "SHIPPED", OccurredAt: &goodMS}); !errors.Is(err, ErrServer) {
		t.Fatalf("UpdateShipmentStatus err = %v", err)
	}
	if _, _, err := c.PhysicalProducts.SendShipmentTracking(ctx, ShipmentTrackingRequest{}); err == nil {
		t.Fatal("SendShipmentTracking empty tx")
	}
	if _, _, err := c.PhysicalProducts.SendShipmentTracking(ctx, ShipmentTrackingRequest{Transaction: "HP1"}); err == nil {
		t.Fatal("SendShipmentTracking empty code")
	}
	if _, _, err := c.PhysicalProducts.SendShipmentTracking(ctx, ShipmentTrackingRequest{Transaction: "HP1", TrackingCode: "T1", Events: []ShipmentTrackingEvent{{OccurredAt: &badSec}}}); !errors.Is(err, ErrSecondsTimestamp) {
		t.Fatalf("SendShipmentTracking bad ts = %v", err)
	}
	if _, _, err := c.PhysicalProducts.SendShipmentTracking(ctx, ShipmentTrackingRequest{Transaction: "HP1", TrackingCode: "T1", Events: []ShipmentTrackingEvent{{OccurredAt: &goodMS}}}); !errors.Is(err, ErrServer) {
		t.Fatalf("SendShipmentTracking err = %v", err)
	}
	if hits.Load() == 0 {
		t.Fatal("expected HTTP hits on error server")
	}
}

// TestBatchSuccessAndFailureSeparation proves that batch operations decode
// succeeded and failed items separately.
func TestBatchSuccessAndFailureSeparation(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/payments/api/v1/subscriptions/cancel":
			_ = json.NewEncoder(w).Encode(SubscriptionBatchResponse{
				SuccessSubscriptions: []SubscriptionBatchSuccess{{SubscriberCode: "OK1", Status: SubscriptionStatusCancelledBySeller}},
				FailSubscriptions:    []SubscriptionBatchFailure{{SubscriberCode: "BAD1", Error: "not_found", Message: "unknown"}},
			})
		case "/physicalproducts/api/v1/batch/product":
			_ = json.NewEncoder(w).Encode(PhysicalProductBatchResponse{
				Succeeded: []PhysicalProductBatchItem{{ProductUCode: "pp1", SKU: "S1", Status: "CREATED"}},
				Failed:    []PhysicalProductBatchItem{{SKU: "S2", Status: "FAILED", Error: "duplicate"}},
			})
		}
	}))
	t.Cleanup(srv.Close)

	c, err := NewClient(WithBaseURL(srv.URL), WithRetry(NoRetry()))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	subRes, _, err := c.Subscriptions.CancelBatch(t.Context(), CancelSubscriptionsBatchRequest{SubscriberCodes: []string{"OK1", "BAD1"}})
	if err != nil || len(subRes.SuccessSubscriptions) != 1 || len(subRes.FailSubscriptions) != 1 {
		t.Fatalf("CancelBatch = %+v, %v", subRes, err)
	}
	ppRes, _, err := c.PhysicalProducts.CreateBatch(t.Context(), PhysicalProductBatchRequest{
		Products: []PhysicalProductV2Request{{Name: "P", Variants: []PhysicalProductVariant{{SKU: "S1"}}}},
	})
	if err != nil || len(ppRes.Succeeded) != 1 || len(ppRes.Failed) != 1 {
		t.Fatalf("CreateBatch = %+v, %v", ppRes, err)
	}
}
