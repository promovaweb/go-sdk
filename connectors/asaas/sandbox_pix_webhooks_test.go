//go:build sandbox

package asaas_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	asaas "github.com/promovaweb/go-sdk/connectors/asaas"
)

// TestSandboxPixAndWebhooks exercises Pix keys/static QR codes/read endpoints,
// disabled webhooks pointing to example.com, and customer notifications against
// the real Asaas sandbox. It never deletes pre-existing Pix keys or webhooks.
func TestSandboxPixAndWebhooks(t *testing.T) {
	client := newSandboxClient(t)

	ctx, cancel := context.WithTimeout(t.Context(), sandboxGroupTimeout)
	defer cancel()

	limit := asaas.ListOptions{Limit: 3}

	t.Run("PixReads", func(t *testing.T) {
		t.Run("ListKeys", func(t *testing.T) {
			_, _, err := client.Pix.ListKeys(ctx, asaas.PixAddressKeyListOptions{ListOptions: limit})
			checkSandboxErr(t, "Pix.ListKeys", err)
		})
		t.Run("TokenBucket", func(t *testing.T) {
			_, _, err := client.Pix.TokenBucket(ctx)
			checkSandboxErr(t, "Pix.TokenBucket", err)
		})
		t.Run("ListTransactions", func(t *testing.T) {
			_, _, err := client.Pix.ListTransactions(ctx, asaas.PixTransactionListOptions{ListOptions: limit})
			checkSandboxErr(t, "Pix.ListTransactions", err)
		})
		t.Run("AutomaticListAuthorizations", func(t *testing.T) {
			_, _, err := client.Pix.Automatic.ListAuthorizations(ctx, asaas.PixAutomaticAuthorizationListOptions{ListOptions: limit})
			checkSandboxErr(t, "Pix.Automatic.ListAuthorizations", err)
		})
		t.Run("AutomaticListPaymentInstructions", func(t *testing.T) {
			_, _, err := client.Pix.Automatic.ListPaymentInstructions(ctx, asaas.PixAutomaticInstructionListOptions{ListOptions: limit})
			checkSandboxErr(t, "Pix.Automatic.ListPaymentInstructions", err)
		})
		t.Run("RecurringList", func(t *testing.T) {
			_, _, err := client.Pix.Recurring.List(ctx, asaas.PixRecurringListOptions{ListOptions: limit})
			checkSandboxErr(t, "Pix.Recurring.List", err)
		})
	})

	t.Run("PixStaticQRCodeAndDecode", func(t *testing.T) {
		val := sandboxMoney(t, 500)
		desc := "SDK Go Sandbox QR"
		ref := sandboxTestRef
		allowMultiple := false
		qr, _, err := client.Pix.CreateStaticQRCode(ctx, asaas.PixStaticQRCodeCreate{
			Description:            &desc,
			Value:                  &val,
			AllowsMultiplePayments: &allowMultiple,
			ExternalReference:      &ref,
		})
		if !checkSandboxErr(t, "Pix.CreateStaticQRCode", err) {
			return
		}
		qrID := qr.ID
		t.Cleanup(func() {
			cleanupSandboxDelete(t, ctx, "Pix.DeleteStaticQRCode", func(cleanupCtx context.Context) error {
				_, _, delErr := client.Pix.DeleteStaticQRCode(cleanupCtx, qrID)
				return delErr
			})
		})
		if qr.Payload != "" {
			_, _, decErr := client.Pix.DecodeQRCode(ctx, asaas.PixQRCodeDecodeRequest{Payload: qr.Payload})
			checkSandboxErr(t, "Pix.DecodeQRCode", decErr)
		}
	})

	t.Run("WebhooksLifecycleDisabledExampleCom", func(t *testing.T) {
		apiVer := 3
		wh, _, err := client.Webhooks.Create(ctx, asaas.WebhookConfigCreate{
			Name:        "SDK Go Sandbox Webhook",
			URL:         "https://example.com/asaas-sdk-go/webhook",
			Email:       "sandbox-test@example.com",
			Enabled:     false,
			Interrupted: false,
			APIVersion:  &apiVer,
			AuthToken:   asaas.NewSecret("whsec_sdk_go_sandbox_webhook_test_token_01"),
			SendType:    asaas.WebhookSendTypeSequentially,
			Events:      []asaas.WebhookEventType{asaas.WebhookEventPaymentCreated},
		})
		if !checkSandboxErr(t, "Webhooks.Create", err) {
			return
		}
		whID := wh.ID
		t.Cleanup(func() {
			cleanupSandboxDelete(t, ctx, "Webhooks.Delete", func(cleanupCtx context.Context) error {
				_, _, delErr := client.Webhooks.Delete(cleanupCtx, whID)
				return delErr
			})
		})

		_, _, err = client.Webhooks.Get(ctx, whID)
		checkSandboxErr(t, "Webhooks.Get", err)

		updatedName := "SDK Go Sandbox Webhook Updated"
		disabled := false
		_, _, err = client.Webhooks.Update(ctx, whID, asaas.WebhookConfigUpdate{
			Name:    &updatedName,
			Enabled: &disabled,
		})
		checkSandboxErr(t, "Webhooks.Update", err)

		_, err = client.Webhooks.RemoveBackoff(ctx, whID)
		if err != nil {
			var apiErr *asaas.APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusBadRequest || !apiErr.HasCode("invalid_object") ||
				(!strings.Contains(apiErr.Error(), "inativa") && !strings.Contains(apiErr.Error(), "penalizados")) {
				checkSandboxErr(t, "Webhooks.RemoveBackoff", err)
			}
		}
	})

	t.Run("CustomerNotificationsLifecycle", func(t *testing.T) {
		customerID, ok := createSandboxCustomer(t, ctx, client)
		if !ok {
			return
		}
		notifs, _, err := client.Customers.ListNotifications(ctx, customerID, limit)
		if !checkSandboxErr(t, "Customers.ListNotifications", err) || len(notifs.Data) == 0 {
			return
		}
		disabled := false
		firstID := notifs.Data[0].ID
		_, _, err = client.Notifications.Update(ctx, firstID, asaas.NotificationUpdate{
			Enabled:                 &disabled,
			EmailEnabledForCustomer: &disabled,
			SMSEnabledForCustomer:   &disabled,
		})
		checkSandboxErr(t, "Notifications.Update", err)

		_, _, err = client.Notifications.UpdateBatch(ctx, asaas.NotificationBatchUpdate{
			Customer: customerID,
			Notifications: []asaas.NotificationBatchItem{
				{
					ID:                      firstID,
					Enabled:                 &disabled,
					EmailEnabledForCustomer: &disabled,
					SMSEnabledForCustomer:   &disabled,
				},
			},
		})
		checkSandboxErr(t, "Notifications.UpdateBatch", err)
	})
}
