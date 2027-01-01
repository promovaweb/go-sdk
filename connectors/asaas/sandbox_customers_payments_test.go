//go:build sandbox

package asaas_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"testing"

	asaas "github.com/promovaweb/go-sdk/connectors/asaas"
)

// TestSandboxCustomersAndPayments exercises customer CRUD/restore, Pix and
// boleto payments, payment documents, lean payments, receive-in-cash,
// SandboxService confirm/overdue/refund simulations, and typed errors against
// the real Asaas sandbox. All created resources are removed in t.Cleanup.
func TestSandboxCustomersAndPayments(t *testing.T) {
	client := newSandboxClient(t)

	ctx, cancel := context.WithTimeout(t.Context(), sandboxGroupTimeout)
	defer cancel()

	customerID, ok := createSandboxCustomer(t, ctx, client)
	if !ok {
		return
	}

	notificationDisabled := true
	ref := sandboxTestRef
	desc := sandboxTestDesc
	dueDate := sandboxDueDate(t, 5)
	val := sandboxMoney(t, 1234)

	t.Run("CustomerCRUDAndRestore", func(t *testing.T) {
		got, _, err := client.Customers.Get(ctx, customerID)
		if checkSandboxErr(t, "Customers.Get", err) && got.ID != customerID {
			t.Errorf("Customers.Get returned unexpected resource")
		}
		updatedName := "SDK Go Sandbox Test Customer Updated"
		updated, _, err := client.Customers.Update(ctx, customerID, asaas.CustomerUpdate{
			Name:                 &updatedName,
			NotificationDisabled: &notificationDisabled,
		})
		if checkSandboxErr(t, "Customers.Update", err) && updated.Name != updatedName {
			t.Errorf("Customers.Update did not persist updated name")
		}
		del, _, err := client.Customers.Delete(ctx, customerID)
		if checkSandboxErr(t, "Customers.Delete", err) && !del.Deleted {
			t.Errorf("Customers.Delete returned deleted=false")
		}
		restored, _, err := client.Customers.Restore(ctx, customerID)
		if checkSandboxErr(t, "Customers.Restore", err) && restored.Deleted {
			t.Errorf("Customers.Restore left customer deleted")
		}
	})

	t.Run("PaymentsSimulate", func(t *testing.T) {
		_, _, err := client.Payments.Simulate(ctx, asaas.PaymentSimulateRequest{
			Value:        val,
			BillingTypes: []asaas.BillingType{asaas.BillingTypePix, asaas.BillingTypeBoleto},
		})
		checkSandboxErr(t, "Payments.Simulate", err)
	})

	for _, bt := range []asaas.BillingType{asaas.BillingTypePix, asaas.BillingTypeBoleto} {
		t.Run("Payment_"+string(bt), func(t *testing.T) {
			payment, _, err := client.Payments.Create(ctx, asaas.PaymentCreate{
				Customer:          customerID,
				BillingType:       bt,
				Value:             val,
				DueDate:           dueDate,
				Description:       &desc,
				ExternalReference: &ref,
			})
			if !checkSandboxErr(t, "Payments.Create/"+string(bt), err) {
				return
			}
			paymentID := payment.ID
			t.Cleanup(func() {
				cleanupSandboxDelete(t, ctx, "Payments.Delete("+string(bt)+")", func(cleanupCtx context.Context) error {
					_, _, delErr := client.Payments.Delete(cleanupCtx, paymentID)
					return delErr
				})
			})

			got, _, err := client.Payments.Get(ctx, paymentID)
			if checkSandboxErr(t, "Payments.Get/"+string(bt), err) {
				if got.Value != val {
					t.Errorf("Payments.Get(%s): value mismatch", bt)
				}
				if got.DueDate != dueDate {
					t.Errorf("Payments.Get(%s): dueDate mismatch", bt)
				}
			}

			updatedDesc := sandboxTestDesc + " updated"
			_, _, err = client.Payments.Update(ctx, paymentID, asaas.PaymentUpdate{
				BillingType: bt,
				Value:       val,
				DueDate:     dueDate,
				Description: &updatedDesc,
			})
			checkSandboxErr(t, "Payments.Update/"+string(bt), err)

			st, _, err := client.Payments.Status(ctx, paymentID)
			if checkSandboxErr(t, "Payments.Status/"+string(bt), err) && st.Status == "" {
				t.Errorf("Payments.Status(%s): empty status", bt)
			}

			_, _, err = client.Payments.BillingInfo(ctx, paymentID)
			checkSandboxErr(t, "Payments.BillingInfo/"+string(bt), err)

			_, _, err = client.Payments.ViewingInfo(ctx, paymentID)
			checkSandboxErr(t, "Payments.ViewingInfo/"+string(bt), err)

			_, _, err = client.Payments.ListRefunds(ctx, paymentID)
			checkSandboxErr(t, "Payments.ListRefunds/"+string(bt), err)

			_, _, err = client.Payments.ListContractualEffectRestrictions(ctx, paymentID, asaas.ListOptions{Limit: 3})
			checkSandboxErr(t, "Payments.ListContractualEffectRestrictions/"+string(bt), err)

			switch bt {
			case asaas.BillingTypePix:
				qr, _, qrErr := client.Payments.PixQRCode(ctx, paymentID)
				if checkSandboxErr(t, "Payments.PixQRCode", qrErr) {
					if len(qr.EncodedImage) == 0 || len(qr.Payload) == 0 {
						t.Errorf("Payments.PixQRCode: empty QR fields")
					}
				}
			case asaas.BillingTypeBoleto:
				field, _, fieldErr := client.Payments.IdentificationField(ctx, paymentID)
				if checkSandboxErr(t, "Payments.IdentificationField", fieldErr) && len(field.IdentificationField) == 0 {
					t.Errorf("Payments.IdentificationField: empty identificationField")
				}
			}

			// Delete and restore cycle on the payment created by this test.
			if del, _, delErr := client.Payments.Delete(ctx, paymentID); checkSandboxErr(t, "Payments.Delete/"+string(bt), delErr) && !del.Deleted {
				t.Errorf("Payments.Delete(%s) returned deleted=false", bt)
			}
			_, _, err = client.Payments.Restore(ctx, paymentID)
			checkSandboxErr(t, "Payments.Restore/"+string(bt), err)
		})
	}

	t.Run("PaymentDocumentsAndReceiveInCash", func(t *testing.T) {
		payment, _, err := client.Payments.Create(ctx, asaas.PaymentCreate{
			Customer:          customerID,
			BillingType:       asaas.BillingTypeBoleto,
			Value:             val,
			DueDate:           dueDate,
			Description:       &desc,
			ExternalReference: &ref,
		})
		if !checkSandboxErr(t, "Payments.Create/docs", err) {
			return
		}
		paymentID := payment.ID
		t.Cleanup(func() {
			cleanupCtx, cleanupCancel := context.WithTimeout(context.WithoutCancel(ctx), sandboxCleanupTimeout)
			defer cleanupCancel()
			_, _, _ = client.Payments.Delete(cleanupCtx, paymentID)
		})

		png := sandboxMinimalPNGBytes(t)
		doc, _, err := client.Payments.UploadDocument(ctx, paymentID, asaas.PaymentDocumentUpload{
			AvailableAfterPayment: false,
			Type:                  asaas.PaymentDocumentTypeOther,
			File: asaas.UploadFile{
				FileName: "sandbox-test.png",
				Reader:   bytes.NewReader(png),
				Size:     int64(len(png)),
			},
		})
		if checkSandboxErr(t, "Payments.UploadDocument", err) {
			docID := doc.ID
			t.Cleanup(func() {
				cleanupCtx, cleanupCancel := context.WithTimeout(context.WithoutCancel(ctx), sandboxCleanupTimeout)
				defer cleanupCancel()
				_, _, _ = client.Payments.DeleteDocument(cleanupCtx, paymentID, docID)
			})
			_, _, err = client.Payments.ListDocuments(ctx, paymentID)
			checkSandboxErr(t, "Payments.ListDocuments", err)
			_, _, err = client.Payments.GetDocument(ctx, paymentID, docID)
			checkSandboxErr(t, "Payments.GetDocument", err)
			_, _, err = client.Payments.UpdateDocument(ctx, paymentID, docID, asaas.PaymentDocumentUpdate{
				AvailableAfterPayment: true,
				Type:                  asaas.PaymentDocumentTypeOther,
			})
			checkSandboxErr(t, "Payments.UpdateDocument", err)
			_, _, err = client.Payments.DeleteDocument(ctx, paymentID, docID)
			checkSandboxErr(t, "Payments.DeleteDocument", err)
		}

		today := sandboxDueDate(t, 0)
		notify := false
		_, _, err = client.Payments.ReceiveInCash(ctx, paymentID, asaas.PaymentReceiveInCash{
			PaymentDate:    &today,
			Value:          &val,
			NotifyCustomer: &notify,
		})
		if checkSandboxErr(t, "Payments.ReceiveInCash", err) {
			_, _, err = client.Payments.UndoReceivedInCash(ctx, paymentID)
			checkSandboxErr(t, "Payments.UndoReceivedInCash", err)
		}

		t.Run("PaymentEscrowRead", func(t *testing.T) {
			_, _, escrowErr := client.Accounts.GetPaymentEscrow(ctx, paymentID)
			if escrowErr != nil && !errors.Is(escrowErr, asaas.ErrNotFound) {
				checkSandboxErr(t, "Accounts.GetPaymentEscrow", escrowErr)
			}
		})
	})

	t.Run("SandboxServiceSimulationsAndRefund", func(t *testing.T) {
		pConfirm, _, err := client.Payments.Create(ctx, asaas.PaymentCreate{
			Customer:          customerID,
			BillingType:       asaas.BillingTypePix,
			Value:             val,
			DueDate:           dueDate,
			Description:       &desc,
			ExternalReference: &ref,
		})
		if checkSandboxErr(t, "Payments.Create/confirm", err) {
			pid := pConfirm.ID
			t.Cleanup(func() {
				cleanupCtx, cleanupCancel := context.WithTimeout(context.WithoutCancel(ctx), sandboxCleanupTimeout)
				defer cleanupCancel()
				_, _, _ = client.Payments.Delete(cleanupCtx, pid)
			})
			_, _, err = client.Sandbox.ConfirmPayment(ctx, pid)
			if checkSandboxErr(t, "Sandbox.ConfirmPayment", err) {
				retrySandboxRefund(t, ctx, "Payments.Refund", func() error {
					_, _, refundErr := client.Payments.Refund(ctx, pid, asaas.PaymentRefundRequest{Description: &desc})
					return refundErr
				})
			}
		}

		pOverdue, _, err := client.Payments.Create(ctx, asaas.PaymentCreate{
			Customer:          customerID,
			BillingType:       asaas.BillingTypeBoleto,
			Value:             val,
			DueDate:           dueDate,
			Description:       &desc,
			ExternalReference: &ref,
		})
		if checkSandboxErr(t, "Payments.Create/overdue", err) {
			pid := pOverdue.ID
			t.Cleanup(func() {
				cleanupCtx, cleanupCancel := context.WithTimeout(context.WithoutCancel(ctx), sandboxCleanupTimeout)
				defer cleanupCancel()
				_, _, _ = client.Payments.Delete(cleanupCtx, pid)
			})
			_, _, err = client.Sandbox.ForceOverdue(ctx, pid)
			checkSandboxErr(t, "Sandbox.ForceOverdue", err)
		}
	})

	t.Run("LeanPaymentsLifecycle", func(t *testing.T) {
		_, _, err := client.Payments.Lean.List(ctx, asaas.PaymentListOptions{ListOptions: asaas.ListOptions{Limit: 3}})
		checkSandboxErr(t, "LeanPayments.List", err)

		lp, _, err := client.Payments.Lean.Create(ctx, asaas.PaymentCreate{
			Customer:          customerID,
			BillingType:       asaas.BillingTypePix,
			Value:             val,
			DueDate:           dueDate,
			Description:       &desc,
			ExternalReference: &ref,
		})
		if !checkSandboxErr(t, "LeanPayments.Create", err) {
			return
		}
		lpID := lp.ID
		t.Cleanup(func() {
			cleanupCtx, cleanupCancel := context.WithTimeout(context.WithoutCancel(ctx), sandboxCleanupTimeout)
			defer cleanupCancel()
			_, _, _ = client.Payments.Lean.Delete(cleanupCtx, lpID)
		})

		_, _, err = client.Payments.Lean.Get(ctx, lpID)
		checkSandboxErr(t, "LeanPayments.Get", err)

		updatedDesc := sandboxTestDesc + " lean"
		_, _, err = client.Payments.Lean.Update(ctx, lpID, asaas.PaymentUpdate{
			BillingType: asaas.BillingTypePix,
			Value:       val,
			DueDate:     dueDate,
			Description: &updatedDesc,
		})
		checkSandboxErr(t, "LeanPayments.Update", err)

		today := sandboxDueDate(t, 0)
		notify := false
		_, _, err = client.Payments.Lean.ReceiveInCash(ctx, lpID, asaas.PaymentReceiveInCash{
			PaymentDate:    &today,
			Value:          &val,
			NotifyCustomer: &notify,
		})
		if checkSandboxErr(t, "LeanPayments.ReceiveInCash", err) {
			_, _, err = client.Payments.Lean.UndoReceivedInCash(ctx, lpID)
			checkSandboxErr(t, "LeanPayments.UndoReceivedInCash", err)
		}

		_, _, err = client.Payments.Lean.Delete(ctx, lpID)
		if checkSandboxErr(t, "LeanPayments.Delete", err) {
			_, _, err = client.Payments.Lean.Restore(ctx, lpID)
			checkSandboxErr(t, "LeanPayments.Restore", err)
		}
	})

	t.Run("NonexistentCustomerError", func(t *testing.T) {
		p, _, badErr := client.Payments.Create(ctx, asaas.PaymentCreate{
			Customer:    "cus_inexistente",
			BillingType: asaas.BillingTypePix,
			Value:       val,
			DueDate:     dueDate,
		})
		if badErr == nil {
			pid := p.ID
			t.Cleanup(func() {
				cleanupCtx, cleanupCancel := context.WithTimeout(context.WithoutCancel(ctx), sandboxCleanupTimeout)
				defer cleanupCancel()
				_, _, _ = client.Payments.Delete(cleanupCtx, pid)
			})
			t.Errorf("Payments.Create(nonexistent customer) = nil, want *asaas.APIError")
			return
		}
		var apiErr *asaas.APIError
		if !errors.As(badErr, &apiErr) {
			t.Errorf("Payments.Create(nonexistent customer) error type = %T, want *asaas.APIError", badErr)
			return
		}
		if apiErr.StatusCode < http.StatusBadRequest || apiErr.StatusCode >= http.StatusInternalServerError {
			t.Errorf("Payments.Create(nonexistent customer) status = %d, want 4xx", apiErr.StatusCode)
		}
	})
}
