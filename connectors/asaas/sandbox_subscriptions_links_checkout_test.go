//go:build sandbox

package asaas_test

import (
	"bytes"
	"context"
	"io"
	"testing"

	asaas "github.com/promovaweb/go-sdk/connectors/asaas"
)

// TestSandboxSubscriptionsLinksCheckout exercises subscriptions (including
// payment book and invoice settings), payment links (including images and
// restore), and checkout sessions against the real Asaas sandbox. Every created
// resource is removed in t.Cleanup.
func TestSandboxSubscriptionsLinksCheckout(t *testing.T) {
	client := newSandboxClient(t)

	ctx, cancel := context.WithTimeout(t.Context(), sandboxGroupTimeout)
	defer cancel()

	customerID, ok := createSandboxCustomer(t, ctx, client)
	if !ok {
		return
	}

	dueDate := sandboxDueDate(t, 5)
	val := sandboxMoney(t, 1500)
	desc := sandboxTestDesc
	ref := sandboxTestRef

	t.Run("SubscriptionLifecycle", func(t *testing.T) {
		sub, _, err := client.Subscriptions.Create(ctx, asaas.SubscriptionCreate{
			Customer:          customerID,
			BillingType:       asaas.BillingTypeBoleto,
			Value:             val,
			NextDueDate:       dueDate,
			Cycle:             asaas.SubscriptionCycleMonthly,
			Description:       &desc,
			ExternalReference: &ref,
		})
		if !checkSandboxErr(t, "Subscriptions.Create", err) {
			return
		}
		subID := sub.ID
		t.Cleanup(func() {
			cleanupSandboxDelete(t, ctx, "Subscriptions.Delete", func(cleanupCtx context.Context) error {
				_, _, delErr := client.Subscriptions.Delete(cleanupCtx, subID)
				return delErr
			})
		})

		_, _, err = client.Subscriptions.Get(ctx, subID)
		checkSandboxErr(t, "Subscriptions.Get", err)

		updatedDesc := sandboxTestDesc + " updated"
		_, _, err = client.Subscriptions.Update(ctx, subID, asaas.SubscriptionUpdate{Description: &updatedDesc})
		checkSandboxErr(t, "Subscriptions.Update", err)

		_, _, err = client.Subscriptions.ListPayments(ctx, subID, asaas.SubscriptionListPaymentsOptions{})
		checkSandboxErr(t, "Subscriptions.ListPayments", err)

		_, _, err = client.Subscriptions.ListInvoices(ctx, subID, asaas.SubscriptionListInvoicesOptions{})
		checkSandboxErr(t, "Subscriptions.ListInvoices", err)

		meta, _, err := client.Subscriptions.PaymentBook(ctx, subID, asaas.SubscriptionPaymentBookOptions{
			Month: int(dueDate.Month()),
			Year:  dueDate.Year(),
		}, io.Discard)
		if checkSandboxErr(t, "Subscriptions.PaymentBook", err) && meta.BytesWritten == 0 {
			t.Errorf("Subscriptions.PaymentBook wrote 0 bytes")
		}

		t.Run("InvoiceSettings", func(t *testing.T) {
			services, _, svcErr := client.FiscalInfo.ListServices(ctx, asaas.FiscalInfoServicesListOptions{
				ListOptions: asaas.ListOptions{Limit: 1},
			})
			if !checkSandboxErr(t, "FiscalInfo.ListServices", svcErr) {
				return
			}
			if len(services.Data) == 0 {
				t.Skip("sandbox account has no municipal services configured for Subscriptions.CreateInvoiceSettings")
			}
			svc := services.Data[0]
			zero, _ := asaas.ParseDecimal("0")
			_, _, invErr := client.Subscriptions.CreateInvoiceSettings(ctx, subID, asaas.SubscriptionInvoiceSettingsCreate{
				MunicipalServiceID:   svc.ID,
				MunicipalServiceName: svc.Description,
				EffectiveDatePeriod:  "ON_PAYMENT_CONFIRMATION",
				Taxes: &asaas.SubscriptionInvoiceTaxesInput{
					RetainISS: false,
					ISS:       zero,
					COFINS:    zero,
					CSLL:      zero,
					INSS:      zero,
					IR:        zero,
					PIS:       zero,
				},
			})
			if !checkSandboxErr(t, "Subscriptions.CreateInvoiceSettings", invErr) {
				return
			}
			t.Cleanup(func() {
				cleanupCtx, cleanupCancel := context.WithTimeout(context.WithoutCancel(ctx), sandboxCleanupTimeout)
				defer cleanupCancel()
				_, _, _ = client.Subscriptions.DeleteInvoiceSettings(cleanupCtx, subID)
			})
			_, _, getErr := client.Subscriptions.GetInvoiceSettings(ctx, subID)
			checkSandboxErr(t, "Subscriptions.GetInvoiceSettings", getErr)

			obs := "Updated by SDK Go sandbox test"
			_, _, updErr := client.Subscriptions.UpdateInvoiceSettings(ctx, subID, asaas.SubscriptionInvoiceSettingsUpdate{
				EffectiveDatePeriod: "ON_PAYMENT_CONFIRMATION",
				Observations:        &obs,
				Taxes: &asaas.SubscriptionInvoiceTaxesInput{
					RetainISS: false,
					ISS:       zero,
					COFINS:    zero,
					CSLL:      zero,
					INSS:      zero,
					IR:        zero,
					PIS:       zero,
				},
			})
			checkSandboxErr(t, "Subscriptions.UpdateInvoiceSettings", updErr)
		})
	})

	t.Run("PaymentLinksAndImages", func(t *testing.T) {
		notifyDisabled := false
		dueLimit := 5
		link, _, err := client.PaymentLinks.Create(ctx, asaas.PaymentLinkCreate{
			Name:                "SDK Go Sandbox Link",
			Description:         &desc,
			Value:               &val,
			BillingType:         asaas.BillingTypePix,
			ChargeType:          asaas.ChargeTypeDetached,
			DueDateLimitDays:    &dueLimit,
			ExternalReference:   &ref,
			NotificationEnabled: &notifyDisabled,
		})
		if !checkSandboxErr(t, "PaymentLinks.Create", err) {
			return
		}
		linkID := link.ID
		t.Cleanup(func() {
			cleanupSandboxDelete(t, ctx, "PaymentLinks.Delete", func(cleanupCtx context.Context) error {
				_, _, delErr := client.PaymentLinks.Delete(cleanupCtx, linkID)
				return delErr
			})
		})

		_, _, err = client.PaymentLinks.Get(ctx, linkID)
		checkSandboxErr(t, "PaymentLinks.Get", err)

		updatedName := "SDK Go Sandbox Link Updated"
		_, _, err = client.PaymentLinks.Update(ctx, linkID, asaas.PaymentLinkUpdate{Name: &updatedName})
		checkSandboxErr(t, "PaymentLinks.Update", err)

		png := sandboxMinimalPNGBytes(t)
		img, _, err := client.PaymentLinks.UploadImage(ctx, linkID, asaas.PaymentLinkImageUpload{
			Main: false,
			Image: asaas.UploadFile{
				FileName: "link-test.png",
				Reader:   bytes.NewReader(png),
				Size:     int64(len(png)),
			},
		})
		if checkSandboxErr(t, "PaymentLinks.UploadImage", err) {
			imgID := img.ID
			t.Cleanup(func() {
				cleanupCtx, cleanupCancel := context.WithTimeout(context.WithoutCancel(ctx), sandboxCleanupTimeout)
				defer cleanupCancel()
				_, _, _ = client.PaymentLinks.DeleteImage(cleanupCtx, linkID, imgID)
			})
			_, _, err = client.PaymentLinks.ListImages(ctx, linkID)
			checkSandboxErr(t, "PaymentLinks.ListImages", err)
			_, _, err = client.PaymentLinks.GetImage(ctx, linkID, imgID)
			checkSandboxErr(t, "PaymentLinks.GetImage", err)
			_, _, err = client.PaymentLinks.SetMainImage(ctx, linkID, imgID)
			checkSandboxErr(t, "PaymentLinks.SetMainImage", err)
			_, _, err = client.PaymentLinks.DeleteImage(ctx, linkID, imgID)
			checkSandboxErr(t, "PaymentLinks.DeleteImage", err)
		}

		if del, _, delErr := client.PaymentLinks.Delete(ctx, linkID); checkSandboxErr(t, "PaymentLinks.Delete", delErr) && !del.Deleted {
			t.Errorf("PaymentLinks.Delete returned deleted=false")
		}
		_, _, err = client.PaymentLinks.Restore(ctx, linkID)
		checkSandboxErr(t, "PaymentLinks.Restore", err)
	})

	t.Run("CheckoutCreateAndCancel", func(t *testing.T) {
		expMinutes := 30
		sess, _, err := client.Checkouts.Create(ctx, asaas.CheckoutSessionCreate{
			BillingTypes:    []asaas.BillingType{asaas.BillingTypePix},
			ChargeTypes:     []asaas.ChargeType{asaas.ChargeTypeDetached},
			MinutesToExpire: &expMinutes,
			Callback: asaas.CheckoutCallback{
				SuccessURL: "https://example.com/asaas-sdk-go/success",
				CancelURL:  "https://example.com/asaas-sdk-go/cancel",
			},
			Items: []asaas.CheckoutItem{
				{
					Name:        "SDK Go Sandbox Item",
					Quantity:    1,
					Value:       val,
					ImageBase64: sandboxMinimalPNGBase64,
				},
			},
		})
		if !checkSandboxErr(t, "Checkouts.Create", err) {
			return
		}
		sessID := sess.ID
		t.Cleanup(func() {
			cleanupSandboxDelete(t, ctx, "Checkouts.Cancel", func(cleanupCtx context.Context) error {
				_, _, cancelErr := client.Checkouts.Cancel(cleanupCtx, sessID)
				return cancelErr
			})
		})
	})
}
