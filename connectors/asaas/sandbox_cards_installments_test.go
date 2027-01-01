//go:build sandbox

package asaas_test

import (
	"bytes"
	"context"
	"io"
	"testing"

	asaas "github.com/promovaweb/go-sdk/connectors/asaas"
)

// TestSandboxCardsAndInstallments exercises credit card tokenization and
// payments using only the Asaas published sandbox test card, installments,
// payment book PDF download, credit card subscriptions, and chargeback
// simulation on test-created charges.
func TestSandboxCardsAndInstallments(t *testing.T) {
	client := newSandboxClient(t)

	ctx, cancel := context.WithTimeout(t.Context(), sandboxGroupTimeout)
	defer cancel()

	customerID, ok := createSandboxCustomer(t, ctx, client)
	if !ok {
		return
	}

	dueDate := sandboxDueDate(t, 5)
	val := sandboxMoney(t, 2000)
	totalVal := sandboxMoney(t, 4000)
	desc := sandboxTestDesc
	ref := sandboxTestRef
	card := sandboxTestCreditCard()
	holder := sandboxTestHolderInfo()
	remoteIP := "127.0.0.1"

	t.Run("CreditCardsPreAuthConfigRead", func(t *testing.T) {
		_, _, err := client.CreditCards.GetPreAuthorizationConfig(ctx)
		checkSandboxErr(t, "CreditCards.GetPreAuthorizationConfig", err)
	})

	var cardToken string
	t.Run("CreditCardsTokenize", func(t *testing.T) {
		info, _, err := client.CreditCards.Tokenize(ctx, asaas.CreditCardTokenizeRequest{
			Customer:             customerID,
			CreditCard:           card,
			CreditCardHolderInfo: holder,
			RemoteIP:             remoteIP,
		})
		if checkSandboxErr(t, "CreditCards.Tokenize", err) {
			cardToken = info.CreditCardToken
		}
	})

	t.Run("PaymentCreateWithCreditCardAndChargeback", func(t *testing.T) {
		p, _, err := client.Payments.CreateWithCreditCard(ctx, asaas.PaymentCreateWithCreditCard{
			Customer:             customerID,
			BillingType:          asaas.BillingTypeCreditCard,
			Value:                val,
			DueDate:              dueDate,
			Description:          &desc,
			ExternalReference:    &ref,
			CreditCard:           &card,
			CreditCardHolderInfo: &holder,
			RemoteIP:             remoteIP,
		})
		if !checkSandboxErr(t, "Payments.CreateWithCreditCard", err) {
			return
		}
		pid := p.ID
		t.Cleanup(func() {
			cleanupCtx, cleanupCancel := context.WithTimeout(context.WithoutCancel(ctx), sandboxCleanupTimeout)
			defer cleanupCancel()
			_, _, _ = client.Payments.Refund(cleanupCtx, pid, asaas.PaymentRefundRequest{Description: &desc})
			_, _, _ = client.Payments.Delete(cleanupCtx, pid)
		})

		t.Run("SimulateChargeback", func(t *testing.T) {
			cb, _, cbErr := client.Sandbox.SimulateChargeback(ctx, pid)
			if !checkSandboxErr(t, "Sandbox.SimulateChargeback", cbErr) {
				return
			}
			getCB, _, getErr := client.Chargebacks.GetByPayment(ctx, pid)
			checkSandboxErr(t, "Chargebacks.GetByPayment", getErr)

			cbID := cb.ID
			if cbID == "" {
				cbID = getCB.ID
			}
			if cbID != "" {
				pdf := []byte("%PDF-1.4\n1 0 obj<<>>endobj\ntrailer<<>>\n%%EOF\n")
				_, _, dispErr := client.Chargebacks.CreateDispute(ctx, cbID, []asaas.UploadFile{{
					FileName:    "dispute-test.pdf",
					ContentType: "application/pdf",
					Reader:      bytes.NewReader(pdf),
					Size:        int64(len(pdf)),
				}})
				checkSandboxErr(t, "Chargebacks.CreateDispute", dispErr)
			}
			_, _, dErr := client.Sandbox.SimulateChargebackDispute(ctx, pid)
			if checkSandboxErr(t, "Sandbox.SimulateChargebackDispute", dErr) {
				_, _, winErr := client.Sandbox.SimulateChargebackDisputeWin(ctx, pid)
				checkSandboxErr(t, "Sandbox.SimulateChargebackDisputeWin", winErr)
			}
		})
	})

	t.Run("PaymentPayWithCreditCard", func(t *testing.T) {
		p, _, err := client.Payments.Create(ctx, asaas.PaymentCreate{
			Customer:          customerID,
			BillingType:       asaas.BillingTypeCreditCard,
			Value:             val,
			DueDate:           dueDate,
			Description:       &desc,
			ExternalReference: &ref,
		})
		if !checkSandboxErr(t, "Payments.Create/cc", err) {
			return
		}
		pid := p.ID
		t.Cleanup(func() {
			cleanupCtx, cleanupCancel := context.WithTimeout(context.WithoutCancel(ctx), sandboxCleanupTimeout)
			defer cleanupCancel()
			_, _, _ = client.Payments.Refund(cleanupCtx, pid, asaas.PaymentRefundRequest{Description: &desc})
			_, _, _ = client.Payments.Delete(cleanupCtx, pid)
		})

		req := asaas.PaymentPayWithCreditCard{
			CreditCard:           &card,
			CreditCardHolderInfo: &holder,
		}
		if cardToken != "" {
			req = asaas.PaymentPayWithCreditCard{CreditCardToken: &cardToken}
		}
		_, _, err = client.Payments.PayWithCreditCard(ctx, pid, req)
		checkSandboxErr(t, "Payments.PayWithCreditCard", err)
	})

	t.Run("LeanPaymentCreateWithCreditCardAndRefund", func(t *testing.T) {
		lp, _, err := client.Payments.Lean.CreateWithCreditCard(ctx, asaas.PaymentCreateWithCreditCard{
			Customer:             customerID,
			BillingType:          asaas.BillingTypeCreditCard,
			Value:                val,
			DueDate:              dueDate,
			Description:          &desc,
			ExternalReference:    &ref,
			CreditCard:           &card,
			CreditCardHolderInfo: &holder,
			RemoteIP:             remoteIP,
		})
		if !checkSandboxErr(t, "LeanPayments.CreateWithCreditCard", err) {
			return
		}
		lpID := lp.ID
		t.Cleanup(func() {
			cleanupCtx, cleanupCancel := context.WithTimeout(context.WithoutCancel(ctx), sandboxCleanupTimeout)
			defer cleanupCancel()
			_, _, _ = client.Payments.Lean.Delete(cleanupCtx, lpID)
		})
		retrySandboxRefund(t, ctx, "LeanPayments.Refund", func() error {
			_, _, refundErr := client.Payments.Lean.Refund(ctx, lpID, asaas.PaymentRefundRequest{Description: &desc})
			return refundErr
		})
	})

	t.Run("InstallmentsBoletoAndPaymentBook", func(t *testing.T) {
		inst, _, err := client.Installments.Create(ctx, asaas.InstallmentCreate{
			InstallmentCount:         2,
			Customer:                 customerID,
			TotalValue:               &totalVal,
			BillingType:              asaas.BillingTypeBoleto,
			DueDate:                  dueDate,
			Description:              &desc,
			PaymentExternalReference: &ref,
		})
		if !checkSandboxErr(t, "Installments.Create", err) {
			return
		}
		instID := inst.ID
		t.Cleanup(func() {
			cleanupSandboxDelete(t, ctx, "Installments.Delete", func(cleanupCtx context.Context) error {
				_, _, delErr := client.Installments.Delete(cleanupCtx, instID)
				return delErr
			})
		})

		_, _, err = client.Installments.Get(ctx, instID)
		checkSandboxErr(t, "Installments.Get", err)

		_, _, err = client.Installments.ListPayments(ctx, instID, asaas.InstallmentListPaymentsOptions{
			ListOptions: asaas.ListOptions{Limit: 5},
		})
		checkSandboxErr(t, "Installments.ListPayments", err)

		meta, _, err := client.Installments.PaymentBook(ctx, instID, asaas.InstallmentPaymentBookOptions{}, io.Discard)
		if checkSandboxErr(t, "Installments.PaymentBook", err) && meta.BytesWritten == 0 {
			t.Errorf("Installments.PaymentBook wrote 0 bytes")
		}

		_, _, err = client.Installments.DeletePayments(ctx, instID)
		checkSandboxErr(t, "Installments.DeletePayments", err)
	})

	t.Run("InstallmentsWithCreditCardAndRefund", func(t *testing.T) {
		inst, _, err := client.Installments.CreateWithCreditCard(ctx, asaas.InstallmentCreateWithCreditCard{
			InstallmentCount:         2,
			Customer:                 customerID,
			TotalValue:               &totalVal,
			BillingType:              asaas.BillingTypeCreditCard,
			DueDate:                  dueDate,
			Description:              &desc,
			PaymentExternalReference: &ref,
			CreditCard:               &card,
			CreditCardHolderInfo:     &holder,
			RemoteIP:                 remoteIP,
		})
		if !checkSandboxErr(t, "Installments.CreateWithCreditCard", err) {
			return
		}
		instID := inst.ID
		t.Cleanup(func() {
			cleanupCtx, cleanupCancel := context.WithTimeout(context.WithoutCancel(ctx), sandboxCleanupTimeout)
			defer cleanupCancel()
			_, _, _ = client.Installments.Delete(cleanupCtx, instID)
		})

		retrySandboxRefund(t, ctx, "Installments.Refund", func() error {
			_, _, refundErr := client.Installments.Refund(ctx, instID, asaas.InstallmentRefundRequest{})
			return refundErr
		})
	})

	t.Run("SubscriptionWithCreditCardAndUpdateCard", func(t *testing.T) {
		sub, _, err := client.Subscriptions.CreateWithCreditCard(ctx, asaas.SubscriptionCreateWithCreditCard{
			Customer:             customerID,
			BillingType:          asaas.BillingTypeCreditCard,
			Value:                val,
			NextDueDate:          dueDate,
			Cycle:                asaas.SubscriptionCycleMonthly,
			Description:          &desc,
			ExternalReference:    &ref,
			CreditCard:           &card,
			CreditCardHolderInfo: &holder,
			RemoteIP:             remoteIP,
		})
		if !checkSandboxErr(t, "Subscriptions.CreateWithCreditCard", err) {
			return
		}
		subID := sub.ID
		t.Cleanup(func() {
			cleanupSandboxDelete(t, ctx, "Subscriptions.Delete", func(cleanupCtx context.Context) error {
				_, _, delErr := client.Subscriptions.Delete(cleanupCtx, subID)
				return delErr
			})
		})

		_, _, err = client.Subscriptions.UpdateCreditCard(ctx, subID, asaas.SubscriptionUpdateCreditCard{
			CreditCard:           &card,
			CreditCardHolderInfo: &holder,
			RemoteIP:             remoteIP,
		})
		checkSandboxErr(t, "Subscriptions.UpdateCreditCard", err)
	})
}
