package asaas

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

// TestAllServiceMethodsServerErrors verifies that every exported operation on
// every service of [Client] propagates HTTP 500 server failures as a typed
// [*APIError] with StatusCode 500 and Code "internal_error".
func TestAllServiceMethodsServerErrors(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"errors":[{"code":"internal_error","description":"server failure"}]}`))
	}))
	t.Cleanup(srv.Close)

	c, err := NewClient(
		WithBaseURL(srv.URL),
		WithAuth(APIKeyAuth(NewSecret("$aact_hmlg_test"))),
		WithEnvironment(Sandbox),
		WithRetry(RetryPolicy{MaxAttempts: 1}),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	tempDir := t.TempDir()
	services := []struct {
		name string
		val  any
	}{
		{"Customers", c.Customers},
		{"Payments", c.Payments},
		{"Payments.Lean", c.Payments.Lean},
		{"Installments", c.Installments},
		{"CreditCards", c.CreditCards},
		{"Subscriptions", c.Subscriptions},
		{"PaymentLinks", c.PaymentLinks},
		{"Checkouts", c.Checkouts},
		{"Pix", c.Pix},
		{"Pix.Automatic", c.Pix.Automatic},
		{"Pix.Recurring", c.Pix.Recurring},
		{"Transfers", c.Transfers},
		{"Bills", c.Bills},
		{"Anticipations", c.Anticipations},
		{"Finance", c.Finance},
		{"Invoices", c.Invoices},
		{"FiscalInfo", c.FiscalInfo},
		{"Accounts", c.Accounts},
		{"MyAccount", c.MyAccount},
		{"Webhooks", c.Webhooks},
		{"Notifications", c.Notifications},
		{"Dunnings", c.Dunnings},
		{"CreditBureau", c.CreditBureau},
		{"Chargebacks", c.Chargebacks},
		{"MobileRecharges", c.MobileRecharges},
		{"Sandbox", c.Sandbox},
	}

	errType := reflect.TypeFor[error]()
	tested := 0

	for _, svc := range services {
		rv := reflect.ValueOf(svc.val)
		rt := rv.Type()
		for i := range rt.NumMethod() {
			m := rt.Method(i)
			mv := rv.Method(i)
			mt := mv.Type()
			// Skip iter.Seq2 methods (All*) here; tested below.
			if strings.HasPrefix(m.Name, "All") {
				continue
			}
			if mt.NumOut() == 0 || !mt.Out(mt.NumOut()-1).Implements(errType) {
				continue
			}
			args := buildContractCallArgs(mt, m.Name, svc.name, tempDir)
			// Replace context.Background() with t.Context().
			if len(args) > 0 && args[0].Type() == reflect.TypeFor[context.Context]() {
				args[0] = reflect.ValueOf(t.Context())
			}
			res := mv.Call(args)
			last := res[len(res)-1].Interface()
			if last == nil {
				t.Errorf("%s.%s: expected *APIError on HTTP 500, got nil", svc.name, m.Name)
				continue
			}
			callErr, _ := last.(error)
			var apiErr *APIError
			if !errors.As(callErr, &apiErr) || apiErr.StatusCode != http.StatusInternalServerError || !apiErr.HasCode("internal_error") {
				t.Errorf("%s.%s: got error %v, want *APIError(500, internal_error)", svc.name, m.Name, callErr)
			}
			tested++
		}
	}

	if tested < 220 {
		t.Fatalf("tested only %d service methods on HTTP 500, want >= 220", tested)
	}
}

// TestAllServiceMethodsEmptyIDValidation verifies that service methods taking
// a resource ID string reject an empty ID locally without making any HTTP call.
func TestAllServiceMethodsEmptyIDValidation(t *testing.T) {
	t.Parallel()

	var hits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)

	c, err := NewClient(
		WithBaseURL(srv.URL),
		WithAuth(APIKeyAuth(NewSecret("$aact_hmlg_test"))),
		WithEnvironment(Sandbox),
		WithRetry(RetryPolicy{MaxAttempts: 1}),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	// Representative empty-ID rejections across services that validate path IDs.
	emptyIDCalls := []struct {
		name string
		fn   func() error
	}{
		{"Customers.Get", func() error { _, _, e := c.Customers.Get(t.Context(), ""); return e }},
		{"Customers.Delete", func() error { _, _, e := c.Customers.Delete(t.Context(), ""); return e }},
		{"Payments.Get", func() error { _, _, e := c.Payments.Get(t.Context(), ""); return e }},
		{"Payments.Lean.Get", func() error { _, _, e := c.Payments.Lean.Get(t.Context(), ""); return e }},
		{"Payments.GetDocument", func() error { _, _, e := c.Payments.GetDocument(t.Context(), "pay_1", ""); return e }},
		{"Payments.GetPaidSplit", func() error { _, _, e := c.Payments.GetPaidSplit(t.Context(), ""); return e }},
		{"Payments.GetReceivedSplit", func() error { _, _, e := c.Payments.GetReceivedSplit(t.Context(), ""); return e }},
		{"Installments.Get", func() error { _, _, e := c.Installments.Get(t.Context(), ""); return e }},
		{"Installments.PaymentBook", func() error {
			_, _, e := c.Installments.PaymentBook(t.Context(), "", InstallmentPaymentBookOptions{}, nil)
			return e
		}},
		{"Subscriptions.Get", func() error { _, _, e := c.Subscriptions.Get(t.Context(), ""); return e }},
		{"Subscriptions.PaymentBook", func() error {
			_, _, e := c.Subscriptions.PaymentBook(t.Context(), "", SubscriptionPaymentBookOptions{}, nil)
			return e
		}},
		{"PaymentLinks.Get", func() error { _, _, e := c.PaymentLinks.Get(t.Context(), ""); return e }},
		{"PaymentLinks.GetImage", func() error { _, _, e := c.PaymentLinks.GetImage(t.Context(), "lnk_1", ""); return e }},
		{"Checkouts.Cancel", func() error { _, _, e := c.Checkouts.Cancel(t.Context(), ""); return e }},
		{"Pix.GetKey", func() error { _, _, e := c.Pix.GetKey(t.Context(), ""); return e }},
		{"Pix.Automatic.GetAuthorization", func() error { _, _, e := c.Pix.Automatic.GetAuthorization(t.Context(), ""); return e }},
		{"Pix.Recurring.Get", func() error { _, _, e := c.Pix.Recurring.Get(t.Context(), ""); return e }},
		{"Transfers.Get", func() error { _, _, e := c.Transfers.Get(t.Context(), ""); return e }},
		{"Bills.Get", func() error { _, _, e := c.Bills.Get(t.Context(), ""); return e }},
		{"Anticipations.Get", func() error { _, _, e := c.Anticipations.Get(t.Context(), ""); return e }},
		{"Invoices.Get", func() error { _, _, e := c.Invoices.Get(t.Context(), ""); return e }},
		{"Accounts.Get", func() error { _, _, e := c.Accounts.Get(t.Context(), ""); return e }},
		{"MyAccount.GetDocumentFile", func() error { _, _, e := c.MyAccount.GetDocumentFile(t.Context(), ""); return e }},
		{"Webhooks.Get", func() error { _, _, e := c.Webhooks.Get(t.Context(), ""); return e }},
		{"Notifications.Update", func() error { _, _, e := c.Notifications.Update(t.Context(), "", NotificationUpdate{}); return e }},
		{"Dunnings.Get", func() error { _, _, e := c.Dunnings.Get(t.Context(), ""); return e }},
		{"CreditBureau.Get", func() error { _, _, e := c.CreditBureau.Get(t.Context(), ""); return e }},
		{"Chargebacks.GetByPayment", func() error { _, _, e := c.Chargebacks.GetByPayment(t.Context(), ""); return e }},
		{"MobileRecharges.Get", func() error { _, _, e := c.MobileRecharges.Get(t.Context(), ""); return e }},
		{"Sandbox.ConfirmPayment", func() error { _, _, e := c.Sandbox.ConfirmPayment(t.Context(), ""); return e }},
	}

	for _, tc := range emptyIDCalls {
		if err := tc.fn(); err == nil {
			t.Errorf("%s(empty id) = nil, want error", tc.name)
		}
	}
	if hits.Load() != 0 {
		t.Errorf("empty ID calls hit server %d times, want 0", hits.Load())
	}
}

// TestServiceInputValidationAndListErrors verifies local input validation on
// Create/Tokenize/Update/List operations across all services, ensuring invalid
// requests fail locally without making HTTP calls.
func TestServiceInputValidationAndListErrors(t *testing.T) {
	t.Parallel()

	var hits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)

	c, err := NewClient(
		WithBaseURL(srv.URL),
		WithAuth(APIKeyAuth(NewSecret("$aact_hmlg_test"))),
		WithEnvironment(Sandbox),
		WithRetry(RetryPolicy{MaxAttempts: 1}),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	badList := ListOptions{Limit: 999}
	due, _ := ParseDate("2027-02-01")
	val, _ := NewMoney(1000, BRL)

	cases := []struct {
		name string
		fn   func() error
	}{
		// ListOptions validation across all List endpoints.
		{"Customers.List", func() error {
			_, _, e := c.Customers.List(t.Context(), CustomerListOptions{ListOptions: badList})
			return e
		}},
		{"Customers.ListNotifications", func() error { _, _, e := c.Customers.ListNotifications(t.Context(), "cus_1", badList); return e }},
		{"Payments.List", func() error {
			_, _, e := c.Payments.List(t.Context(), PaymentListOptions{ListOptions: badList})
			return e
		}},
		{"Payments.Lean.List", func() error {
			_, _, e := c.Payments.Lean.List(t.Context(), PaymentListOptions{ListOptions: badList})
			return e
		}},
		{"Payments.ListPaidSplits", func() error {
			_, _, e := c.Payments.ListPaidSplits(t.Context(), SplitListOptions{ListOptions: badList})
			return e
		}},
		{"Payments.ListReceivedSplits", func() error {
			_, _, e := c.Payments.ListReceivedSplits(t.Context(), SplitListOptions{ListOptions: badList})
			return e
		}},
		{"Payments.ListContractualEffectRestrictions", func() error {
			_, _, e := c.Payments.ListContractualEffectRestrictions(t.Context(), "pay_1", badList)
			return e
		}},
		{"Installments.List", func() error { _, _, e := c.Installments.List(t.Context(), badList); return e }},
		{"Installments.ListPayments", func() error {
			_, _, e := c.Installments.ListPayments(t.Context(), "inst_1", InstallmentListPaymentsOptions{ListOptions: badList})
			return e
		}},
		{"Subscriptions.List", func() error {
			_, _, e := c.Subscriptions.List(t.Context(), SubscriptionListOptions{ListOptions: badList})
			return e
		}},
		{"Subscriptions.ListPayments", func() error {
			_, _, e := c.Subscriptions.ListPayments(t.Context(), "sub_1", SubscriptionListPaymentsOptions{ListOptions: badList})
			return e
		}},
		{"Subscriptions.ListInvoices", func() error {
			_, _, e := c.Subscriptions.ListInvoices(t.Context(), "sub_1", SubscriptionListInvoicesOptions{ListOptions: badList})
			return e
		}},
		{"PaymentLinks.List", func() error {
			_, _, e := c.PaymentLinks.List(t.Context(), PaymentLinkListOptions{ListOptions: badList})
			return e
		}},
		{"Pix.ListKeys", func() error {
			_, _, e := c.Pix.ListKeys(t.Context(), PixAddressKeyListOptions{ListOptions: badList})
			return e
		}},
		{"Pix.ListTransactions", func() error {
			_, _, e := c.Pix.ListTransactions(t.Context(), PixTransactionListOptions{ListOptions: badList})
			return e
		}},
		{"Pix.Automatic.ListAuthorizations", func() error {
			_, _, e := c.Pix.Automatic.ListAuthorizations(t.Context(), PixAutomaticAuthorizationListOptions{ListOptions: badList})
			return e
		}},
		{"Pix.Automatic.ListPaymentInstructions", func() error {
			_, _, e := c.Pix.Automatic.ListPaymentInstructions(t.Context(), PixAutomaticInstructionListOptions{ListOptions: badList})
			return e
		}},
		{"Pix.Recurring.List", func() error {
			_, _, e := c.Pix.Recurring.List(t.Context(), PixRecurringListOptions{ListOptions: badList})
			return e
		}},
		{"Pix.Recurring.ListItems", func() error { _, _, e := c.Pix.Recurring.ListItems(t.Context(), "rec_1", badList); return e }},
		{"Transfers.List", func() error {
			_, _, e := c.Transfers.List(t.Context(), TransferListOptions{ListOptions: badList})
			return e
		}},
		{"Bills.List", func() error { _, _, e := c.Bills.List(t.Context(), BillListOptions{ListOptions: badList}); return e }},
		{"Anticipations.List", func() error {
			_, _, e := c.Anticipations.List(t.Context(), AnticipationListOptions{ListOptions: badList})
			return e
		}},
		{"Finance.ListTransactions", func() error {
			_, _, e := c.Finance.ListTransactions(t.Context(), FinancialTransactionListOptions{ListOptions: badList})
			return e
		}},
		{"Invoices.List", func() error {
			_, _, e := c.Invoices.List(t.Context(), InvoiceListOptions{ListOptions: badList})
			return e
		}},
		{"FiscalInfo.ListServices", func() error {
			_, _, e := c.FiscalInfo.ListServices(t.Context(), FiscalInfoServicesListOptions{ListOptions: badList})
			return e
		}},
		{"FiscalInfo.ListFederalServiceCodes", func() error {
			_, _, e := c.FiscalInfo.ListFederalServiceCodes(t.Context(), FiscalInfoCodeListOptions{ListOptions: badList})
			return e
		}},
		{"FiscalInfo.ListNBSCodes", func() error {
			_, _, e := c.FiscalInfo.ListNBSCodes(t.Context(), FiscalInfoNBSCodeListOptions{ListOptions: badList})
			return e
		}},
		{"FiscalInfo.ListOperationIndicatorCodes", func() error {
			_, _, e := c.FiscalInfo.ListOperationIndicatorCodes(t.Context(), FiscalInfoCodeListOptions{ListOptions: badList})
			return e
		}},
		{"FiscalInfo.ListTaxClassificationCodes", func() error {
			_, _, e := c.FiscalInfo.ListTaxClassificationCodes(t.Context(), FiscalInfoTaxClassificationListOptions{ListOptions: badList})
			return e
		}},
		{"FiscalInfo.ListTaxSituationCodes", func() error {
			_, _, e := c.FiscalInfo.ListTaxSituationCodes(t.Context(), FiscalInfoCodeListOptions{ListOptions: badList})
			return e
		}},
		{"Accounts.List", func() error {
			_, _, e := c.Accounts.List(t.Context(), AccountListOptions{ListOptions: badList})
			return e
		}},
		{"Webhooks.List", func() error { _, _, e := c.Webhooks.List(t.Context(), badList); return e }},
		{"Dunnings.List", func() error {
			_, _, e := c.Dunnings.List(t.Context(), PaymentDunningListOptions{ListOptions: badList})
			return e
		}},
		{"Dunnings.ListAvailablePayments", func() error { _, _, e := c.Dunnings.ListAvailablePayments(t.Context(), badList); return e }},
		{"Dunnings.ListHistory", func() error { _, _, e := c.Dunnings.ListHistory(t.Context(), "dun_1", badList); return e }},
		{"Dunnings.ListPartialPayments", func() error { _, _, e := c.Dunnings.ListPartialPayments(t.Context(), "dun_1", badList); return e }},
		{"CreditBureau.List", func() error {
			_, _, e := c.CreditBureau.List(t.Context(), CreditBureauListOptions{ListOptions: badList})
			return e
		}},
		{"Chargebacks.List", func() error {
			_, _, e := c.Chargebacks.List(t.Context(), ChargebackListOptions{ListOptions: badList})
			return e
		}},
		{"MobileRecharges.List", func() error { _, _, e := c.MobileRecharges.List(t.Context(), badList); return e }},

		// Create / Tokenize required field validations.
		{"Customers.Create/noName", func() error { _, _, e := c.Customers.Create(t.Context(), CustomerCreate{CPFCNPJ: "123"}); return e }},
		{"Installments.Create/noCount", func() error { _, _, e := c.Installments.Create(t.Context(), InstallmentCreate{}); return e }},
		{"Installments.Create/noCust", func() error {
			_, _, e := c.Installments.Create(t.Context(), InstallmentCreate{InstallmentCount: 2})
			return e
		}},
		{"Installments.Create/noBilling", func() error {
			_, _, e := c.Installments.Create(t.Context(), InstallmentCreate{InstallmentCount: 2, Customer: "c"})
			return e
		}},
		{"Installments.Create/noDue", func() error {
			_, _, e := c.Installments.Create(t.Context(), InstallmentCreate{InstallmentCount: 2, Customer: "c", BillingType: BillingTypePix})
			return e
		}},
		{"Installments.CreateCC/noCount", func() error {
			_, _, e := c.Installments.CreateWithCreditCard(t.Context(), InstallmentCreateWithCreditCard{})
			return e
		}},
		{"Installments.CreateCC/noCust", func() error {
			_, _, e := c.Installments.CreateWithCreditCard(t.Context(), InstallmentCreateWithCreditCard{InstallmentCount: 2})
			return e
		}},
		{"Installments.CreateCC/noBilling", func() error {
			_, _, e := c.Installments.CreateWithCreditCard(t.Context(), InstallmentCreateWithCreditCard{InstallmentCount: 2, Customer: "c"})
			return e
		}},
		{"Installments.CreateCC/noDue", func() error {
			_, _, e := c.Installments.CreateWithCreditCard(t.Context(), InstallmentCreateWithCreditCard{InstallmentCount: 2, Customer: "c", BillingType: BillingTypeCreditCard})
			return e
		}},
		{"Installments.CreateCC/noVal", func() error {
			_, _, e := c.Installments.CreateWithCreditCard(t.Context(), InstallmentCreateWithCreditCard{InstallmentCount: 2, Customer: "c", BillingType: BillingTypeCreditCard, DueDate: due})
			return e
		}},
		{"Installments.CreateCC/noIP", func() error {
			_, _, e := c.Installments.CreateWithCreditCard(t.Context(), InstallmentCreateWithCreditCard{InstallmentCount: 2, Customer: "c", BillingType: BillingTypeCreditCard, DueDate: due, Value: &val})
			return e
		}},
		{"CreditCards.Tokenize/noCust", func() error { _, _, e := c.CreditCards.Tokenize(t.Context(), CreditCardTokenizeRequest{}); return e }},
		{"CreditCards.Tokenize/noIP", func() error {
			_, _, e := c.CreditCards.Tokenize(t.Context(), CreditCardTokenizeRequest{Customer: "c"})
			return e
		}},
		{"CreditCards.Tokenize/noNum", func() error {
			_, _, e := c.CreditCards.Tokenize(t.Context(), CreditCardTokenizeRequest{Customer: "c", RemoteIP: "1.1.1.1"})
			return e
		}},
		{"Accounts.Create/noEmail", func() error { _, _, e := c.Accounts.Create(t.Context(), AccountCreate{Name: "A"}); return e }},
		{"Accounts.Create/noCPF", func() error {
			_, _, e := c.Accounts.Create(t.Context(), AccountCreate{Name: "A", Email: "a@b.c"})
			return e
		}},
		{"Accounts.Create/noPhone", func() error {
			_, _, e := c.Accounts.Create(t.Context(), AccountCreate{Name: "A", Email: "a@b.c", CPFCNPJ: "1"})
			return e
		}},
		{"Accounts.Create/noIncome", func() error {
			_, _, e := c.Accounts.Create(t.Context(), AccountCreate{Name: "A", Email: "a@b.c", CPFCNPJ: "1", MobilePhone: "1"})
			return e
		}},
		{"Dunnings.Create/noType", func() error { _, _, e := c.Dunnings.Create(t.Context(), PaymentDunningCreate{Payment: "p"}); return e }},
		{"Dunnings.Create/noName", func() error {
			_, _, e := c.Dunnings.Create(t.Context(), PaymentDunningCreate{Payment: "p", Type: "CREDIT_BUREAU"})
			return e
		}},
		{"Dunnings.Create/noCPF", func() error {
			_, _, e := c.Dunnings.Create(t.Context(), PaymentDunningCreate{Payment: "p", Type: "CREDIT_BUREAU", CustomerName: "A"})
			return e
		}},
		{"Webhooks.Create/noURL", func() error { _, _, e := c.Webhooks.Create(t.Context(), WebhookConfigCreate{Name: "W"}); return e }},
		{"Webhooks.Create/noEmail", func() error {
			_, _, e := c.Webhooks.Create(t.Context(), WebhookConfigCreate{Name: "W", URL: "https://example.com"})
			return e
		}},
		{"Webhooks.Create/noEvents", func() error {
			_, _, e := c.Webhooks.Create(t.Context(), WebhookConfigCreate{Name: "W", URL: "https://example.com", Email: "a@b.c"})
			return e
		}},
		{"MobileRecharges.Create/noPhone", func() error {
			_, _, e := c.MobileRecharges.Create(t.Context(), MobilePhoneRechargeCreate{Value: val})
			return e
		}},
		{"Checkouts.Create/noCallback", func() error {
			_, _, e := c.Checkouts.Create(t.Context(), CheckoutSessionCreate{BillingTypes: []BillingType{BillingTypePix}, ChargeTypes: []ChargeType{ChargeTypeDetached}, Items: []CheckoutItem{{Name: "A", Quantity: 1, Value: val}}})
			return e
		}},
		{"LeanPayments.Create/invalid", func() error { _, _, e := c.Payments.Lean.Create(t.Context(), PaymentCreate{}); return e }},
		{"LeanPayments.CreateCC/invalid", func() error {
			_, _, e := c.Payments.Lean.CreateWithCreditCard(t.Context(), PaymentCreateWithCreditCard{})
			return e
		}},
		{"LeanPayments.ReceiveInCash/invalid", func() error {
			zero, _ := NewMoney(0, BRL)
			_, _, e := c.Payments.Lean.ReceiveInCash(t.Context(), "p", PaymentReceiveInCash{Value: &zero})
			return e
		}},
		{"LeanPayments.Update/invalid", func() error { _, _, e := c.Payments.Lean.Update(t.Context(), "p", PaymentUpdate{}); return e }},
		{"LeanPayments.Refund/invalid", func() error {
			zero, _ := NewMoney(0, BRL)
			_, _, e := c.Payments.Lean.Refund(t.Context(), "p", PaymentRefundRequest{Value: &zero})
			return e
		}},
		{"LeanPayments.Refund/invalidSplit", func() error {
			zero, _ := NewMoney(0, BRL)
			_, _, e := c.Payments.Lean.Refund(t.Context(), "p", PaymentRefundRequest{SplitRefunds: []PaymentRefundSplitRequest{{ID: "sp_1", Value: zero}}})
			return e
		}},
		{"Payments.Create/noBilling", func() error { _, _, e := c.Payments.Create(t.Context(), PaymentCreate{Customer: "c"}); return e }},
		{"Payments.CreateCC/noBilling", func() error {
			_, _, e := c.Payments.CreateWithCreditCard(t.Context(), PaymentCreateWithCreditCard{Customer: "c"})
			return e
		}},
		{"Payments.CreateCC/noVal", func() error {
			_, _, e := c.Payments.CreateWithCreditCard(t.Context(), PaymentCreateWithCreditCard{Customer: "c", BillingType: BillingTypeCreditCard})
			return e
		}},
		{"Payments.CreateCC/noDue", func() error {
			_, _, e := c.Payments.CreateWithCreditCard(t.Context(), PaymentCreateWithCreditCard{Customer: "c", BillingType: BillingTypeCreditCard, Value: val})
			return e
		}},
		{"Payments.CreateCC/noIP", func() error {
			_, _, e := c.Payments.CreateWithCreditCard(t.Context(), PaymentCreateWithCreditCard{Customer: "c", BillingType: BillingTypeCreditCard, Value: val, DueDate: due})
			return e
		}},
		{"Payments.Update/noBilling", func() error { _, _, e := c.Payments.Update(t.Context(), "p", PaymentUpdate{}); return e }},
		{"Payments.Update/noVal", func() error {
			_, _, e := c.Payments.Update(t.Context(), "p", PaymentUpdate{BillingType: BillingTypePix})
			return e
		}},
		{"Payments.Update/noDue", func() error {
			_, _, e := c.Payments.Update(t.Context(), "p", PaymentUpdate{BillingType: BillingTypePix, Value: val})
			return e
		}},
		{"Subscriptions.CreateCC/noCust", func() error {
			_, _, e := c.Subscriptions.CreateWithCreditCard(t.Context(), SubscriptionCreateWithCreditCard{})
			return e
		}},
		{"Subscriptions.CreateCC/noBilling", func() error {
			_, _, e := c.Subscriptions.CreateWithCreditCard(t.Context(), SubscriptionCreateWithCreditCard{Customer: "c"})
			return e
		}},
		{"Subscriptions.CreateCC/noVal", func() error {
			_, _, e := c.Subscriptions.CreateWithCreditCard(t.Context(), SubscriptionCreateWithCreditCard{Customer: "c", BillingType: BillingTypeCreditCard})
			return e
		}},
		{"Subscriptions.CreateCC/noDue", func() error {
			_, _, e := c.Subscriptions.CreateWithCreditCard(t.Context(), SubscriptionCreateWithCreditCard{Customer: "c", BillingType: BillingTypeCreditCard, Value: val})
			return e
		}},
		{"Subscriptions.CreateCC/noCycle", func() error {
			_, _, e := c.Subscriptions.CreateWithCreditCard(t.Context(), SubscriptionCreateWithCreditCard{Customer: "c", BillingType: BillingTypeCreditCard, Value: val, NextDueDate: due})
			return e
		}},
		{"Invoices.Create/noEffectiveDate", func() error {
			p := "p"
			_, _, e := c.Invoices.Create(t.Context(), InvoiceCreate{Payment: &p, ServiceDescription: "s", Value: val})
			return e
		}},
	}

	for _, tc := range cases {
		if err := tc.fn(); err == nil {
			t.Errorf("%s = nil, want validation error", tc.name)
		}
	}
	if hits.Load() != 0 {
		t.Errorf("local validation tests hit server %d times, want 0", hits.Load())
	}

	// SavePaymentBook server errors on Installments and Subscriptions.
	if _, _, err := c.Installments.SavePaymentBook(t.Context(), "inst_1", InstallmentPaymentBookOptions{}, filepath.Join(t.TempDir(), "a.pdf")); err == nil {
		t.Errorf("Installments.SavePaymentBook(500) = nil, want error")
	}
	if _, _, err := c.Subscriptions.SavePaymentBook(t.Context(), "sub_1", SubscriptionPaymentBookOptions{}, filepath.Join(t.TempDir(), "b.pdf")); err == nil {
		t.Errorf("Subscriptions.SavePaymentBook(500) = nil, want error")
	}

	// AccountNumber redaction (String, GoString, Format, LogValue) and InstallmentPaymentDeleted edge cases.
	acct := AccountNumber{Agency: "0001", Account: "12345", AccountDigit: "6"}
	if !strings.Contains(acct.String(), redactedValue) || !strings.Contains(acct.GoString(), redactedValue) || !strings.Contains(fmt.Sprintf("%v", acct), redactedValue) || !strings.Contains(acct.LogValue().String(), redactedValue) {
		t.Errorf("AccountNumber must redact in String/GoString/Format/LogValue")
	}
	var instDel InstallmentPaymentDeleted
	if err := instDel.UnmarshalJSON([]byte(`{bad`)); err == nil {
		t.Errorf("InstallmentPaymentDeleted(bad json) = nil")
	}
	if err := instDel.UnmarshalJSON([]byte(`{"id":"1","deleted":true,"installmentNumber":null}`)); err != nil || instDel.InstallmentNumber != 0 {
		t.Errorf("InstallmentPaymentDeleted(null) = (%+v, %v)", instDel, err)
	}
	if err := instDel.UnmarshalJSON([]byte(`{"id":"1","deleted":true,"installmentNumber":""}`)); err != nil || instDel.InstallmentNumber != 0 {
		t.Errorf("InstallmentPaymentDeleted(empty) = (%+v, %v)", instDel, err)
	}
	if err := instDel.UnmarshalJSON([]byte(`{"id":"1","deleted":true,"installmentNumber":"abc"}`)); err == nil {
		t.Errorf("InstallmentPaymentDeleted(abc) = nil, want error")
	}
}
