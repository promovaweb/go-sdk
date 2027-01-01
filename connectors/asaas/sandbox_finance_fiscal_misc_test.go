//go:build sandbox

package asaas_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	asaas "github.com/promovaweb/go-sdk/connectors/asaas"
)

// TestSandboxFinanceFiscalMisc exercises read-only endpoints and safe
// simulations across finance, splits, anticipations, bills, invoices, fiscal
// info, dunnings, credit bureau, chargebacks, mobile recharges, accounts
// escrow config, and myAccount read endpoints against the real Asaas sandbox.
func TestSandboxFinanceFiscalMisc(t *testing.T) {
	client := newSandboxClient(t)

	ctx, cancel := context.WithTimeout(t.Context(), sandboxGroupTimeout)
	defer cancel()

	limit := asaas.ListOptions{Limit: 3}

	reads := []struct {
		name string
		run  func(*testing.T) error
	}{
		{
			name: "Finance.SplitStatistics",
			run: func(*testing.T) error {
				_, _, err := client.Finance.SplitStatistics(ctx)
				return err
			},
		},
		{
			name: "Payments.ListPaidSplits",
			run: func(*testing.T) error {
				_, _, err := client.Payments.ListPaidSplits(ctx, asaas.SplitListOptions{ListOptions: limit})
				return err
			},
		},
		{
			name: "Payments.ListReceivedSplits",
			run: func(*testing.T) error {
				_, _, err := client.Payments.ListReceivedSplits(ctx, asaas.SplitListOptions{ListOptions: limit})
				return err
			},
		},
		{
			name: "Anticipations.List",
			run: func(*testing.T) error {
				_, _, err := client.Anticipations.List(ctx, asaas.AnticipationListOptions{ListOptions: limit})
				return err
			},
		},
		{
			name: "Anticipations.Limits",
			run: func(*testing.T) error {
				_, _, err := client.Anticipations.Limits(ctx)
				return err
			},
		},
		{
			name: "Anticipations.GetConfiguration",
			run: func(*testing.T) error {
				_, _, err := client.Anticipations.GetConfiguration(ctx)
				return err
			},
		},
		{
			name: "Bills.List",
			run: func(*testing.T) error {
				_, _, err := client.Bills.List(ctx, asaas.BillListOptions{ListOptions: limit})
				return err
			},
		},
		{
			name: "Invoices.List",
			run: func(*testing.T) error {
				_, _, err := client.Invoices.List(ctx, asaas.InvoiceListOptions{ListOptions: limit})
				return err
			},
		},
		{
			name: "FiscalInfo.Get",
			run: func(t *testing.T) error {
				_, _, err := client.FiscalInfo.Get(ctx)
				if errors.Is(err, asaas.ErrNotFound) {
					t.Skipf("sandbox account has no fiscal info configured (404): %s", sandboxErrSummary(err))
				}
				return err
			},
		},
		{
			name: "FiscalInfo.GetMunicipalOptions",
			run: func(t *testing.T) error {
				_, _, err := client.FiscalInfo.GetMunicipalOptions(ctx)
				var apiErr *asaas.APIError
				if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusInternalServerError {
					t.Skipf("Asaas sandbox returned HTTP 500 on FiscalInfo.GetMunicipalOptions: %s", sandboxErrSummary(err))
				}
				return err
			},
		},
		{
			name: "FiscalInfo.GetPreferences",
			run: func(*testing.T) error {
				_, _, err := client.FiscalInfo.GetPreferences(ctx)
				return err
			},
		},
		{
			name: "FiscalInfo.ListServices",
			run: func(*testing.T) error {
				_, _, err := client.FiscalInfo.ListServices(ctx, asaas.FiscalInfoServicesListOptions{ListOptions: limit})
				return err
			},
		},
		{
			name: "FiscalInfo.ListNBSCodes",
			run: func(*testing.T) error {
				_, _, err := client.FiscalInfo.ListNBSCodes(ctx, asaas.FiscalInfoNBSCodeListOptions{ListOptions: limit})
				return err
			},
		},
		{
			name: "FiscalInfo.ListFederalServiceCodes",
			run: func(t *testing.T) error {
				_, _, err := client.FiscalInfo.ListFederalServiceCodes(ctx, asaas.FiscalInfoCodeListOptions{ListOptions: limit})
				var apiErr *asaas.APIError
				if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusInternalServerError {
					t.Skipf("Asaas sandbox returned HTTP 500 on FiscalInfo.ListFederalServiceCodes: %s", sandboxErrSummary(err))
				}
				return err
			},
		},
		{
			name: "FiscalInfo.ListOperationIndicatorCodes",
			run: func(t *testing.T) error {
				_, _, err := client.FiscalInfo.ListOperationIndicatorCodes(ctx, asaas.FiscalInfoCodeListOptions{ListOptions: limit})
				var apiErr *asaas.APIError
				if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusInternalServerError {
					t.Skipf("Asaas sandbox returned HTTP 500 on FiscalInfo.ListOperationIndicatorCodes: %s", sandboxErrSummary(err))
				}
				return err
			},
		},
		{
			name: "FiscalInfo.ListTaxClassificationCodes",
			run: func(t *testing.T) error {
				_, _, err := client.FiscalInfo.ListTaxClassificationCodes(ctx, asaas.FiscalInfoTaxClassificationListOptions{ListOptions: limit})
				var apiErr *asaas.APIError
				if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusInternalServerError {
					t.Skipf("Asaas sandbox returned HTTP 500 on FiscalInfo.ListTaxClassificationCodes: %s", sandboxErrSummary(err))
				}
				return err
			},
		},
		{
			name: "FiscalInfo.ListTaxSituationCodes",
			run: func(t *testing.T) error {
				_, _, err := client.FiscalInfo.ListTaxSituationCodes(ctx, asaas.FiscalInfoCodeListOptions{ListOptions: limit})
				var apiErr *asaas.APIError
				if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusInternalServerError {
					t.Skipf("Asaas sandbox returned HTTP 500 on FiscalInfo.ListTaxSituationCodes: %s", sandboxErrSummary(err))
				}
				return err
			},
		},
		{
			name: "Dunnings.List",
			run: func(*testing.T) error {
				_, _, err := client.Dunnings.List(ctx, asaas.PaymentDunningListOptions{ListOptions: limit})
				return err
			},
		},
		{
			name: "Dunnings.ListAvailablePayments",
			run: func(*testing.T) error {
				_, _, err := client.Dunnings.ListAvailablePayments(ctx, limit)
				return err
			},
		},
		{
			name: "CreditBureau.List",
			run: func(*testing.T) error {
				_, _, err := client.CreditBureau.List(ctx, asaas.CreditBureauListOptions{ListOptions: limit})
				return err
			},
		},
		{
			name: "Chargebacks.List",
			run: func(*testing.T) error {
				_, _, err := client.Chargebacks.List(ctx, asaas.ChargebackListOptions{ListOptions: limit})
				return err
			},
		},
		{
			name: "MobileRecharges.List",
			run: func(*testing.T) error {
				_, _, err := client.MobileRecharges.List(ctx, limit)
				return err
			},
		},
		{
			name: "MobileRecharges.FindProvider",
			run: func(*testing.T) error {
				_, _, err := client.MobileRecharges.FindProvider(ctx, "11999999999")
				return err
			},
		},
		{
			name: "Accounts.GetDefaultEscrowConfig",
			run: func(t *testing.T) error {
				_, _, err := client.Accounts.GetDefaultEscrowConfig(ctx)
				if errors.Is(err, asaas.ErrNotFound) {
					t.Skipf("sandbox account has no default escrow config (404): %s", sandboxErrSummary(err))
				}
				return err
			},
		},
		{
			name: "MyAccount.GetPaymentCheckoutConfig",
			run: func(*testing.T) error {
				_, _, err := client.MyAccount.GetPaymentCheckoutConfig(ctx)
				return err
			},
		},
		{
			name: "MyAccount.GetAccountOpeningPermission",
			run: func(*testing.T) error {
				_, _, err := client.MyAccount.GetAccountOpeningPermission(ctx)
				return err
			},
		},
	}

	for _, tc := range reads {
		t.Run(tc.name, func(t *testing.T) {
			checkSandboxErr(t, tc.name, tc.run(t))
		})
	}

	t.Run("SimulationsOnTestBoleto", func(t *testing.T) {
		customerID, ok := createSandboxCustomer(t, ctx, client)
		if !ok {
			return
		}
		dueDate := sandboxDueDate(t, 5)
		val := sandboxMoney(t, 2500)
		desc := sandboxTestDesc
		ref := sandboxTestRef

		payment, _, err := client.Payments.Create(ctx, asaas.PaymentCreate{
			Customer:          customerID,
			BillingType:       asaas.BillingTypeBoleto,
			Value:             val,
			DueDate:           dueDate,
			Description:       &desc,
			ExternalReference: &ref,
		})
		if !checkSandboxErr(t, "Payments.Create/sim", err) {
			return
		}
		pid := payment.ID
		t.Cleanup(func() {
			cleanupCtx, cleanupCancel := context.WithTimeout(context.WithoutCancel(ctx), sandboxCleanupTimeout)
			defer cleanupCancel()
			_, _, _ = client.Payments.Delete(cleanupCtx, pid)
		})

		t.Run("Bills.Simulate", func(t *testing.T) {
			field, _, fieldErr := client.Payments.IdentificationField(ctx, pid)
			if !checkSandboxErr(t, "Payments.IdentificationField", fieldErr) || field.IdentificationField == "" {
				return
			}
			_, _, simErr := client.Bills.Simulate(ctx, asaas.BillSimulateRequest{
				IdentificationField: &field.IdentificationField,
			})
			checkSandboxErr(t, "Bills.Simulate", simErr)
		})

		t.Run("Anticipations.Simulate", func(t *testing.T) {
			card := sandboxTestCreditCard()
			holder := sandboxTestHolderInfo()
			ccPay, _, ccErr := client.Payments.CreateWithCreditCard(ctx, asaas.PaymentCreateWithCreditCard{
				Customer:             customerID,
				BillingType:          asaas.BillingTypeCreditCard,
				Value:                val,
				DueDate:              dueDate,
				Description:          &desc,
				ExternalReference:    &ref,
				CreditCard:           &card,
				CreditCardHolderInfo: &holder,
				RemoteIP:             "127.0.0.1",
			})
			if !checkSandboxErr(t, "Payments.CreateWithCreditCard/anticipation", ccErr) {
				return
			}
			ccID := ccPay.ID
			t.Cleanup(func() {
				cleanupCtx, cleanupCancel := context.WithTimeout(context.WithoutCancel(ctx), sandboxCleanupTimeout)
				defer cleanupCancel()
				_, _, _ = client.Payments.Delete(cleanupCtx, ccID)
			})
			_, _, simErr := client.Anticipations.Simulate(ctx, asaas.AnticipationSimulateRequest{
				Payment: &ccID,
			})
			var apiErr *asaas.APIError
			if errors.As(simErr, &apiErr) && apiErr.StatusCode == http.StatusBadRequest && apiErr.HasCode("cannotAnticipate") {
				t.Skipf("sandbox account/payment cannot be anticipated: %s", sandboxErrSummary(simErr))
			}
			checkSandboxErr(t, "Anticipations.Simulate", simErr)
		})

		t.Run("Dunnings.Simulate", func(t *testing.T) {
			if _, _, ovErr := client.Sandbox.ForceOverdue(ctx, pid); !checkSandboxErr(t, "Sandbox.ForceOverdue", ovErr) {
				return
			}
			_, _, simErr := client.Dunnings.Simulate(ctx, pid)
			checkSandboxErr(t, "Dunnings.Simulate", simErr)
		})
	})
}
