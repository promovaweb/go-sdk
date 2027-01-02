package asaasbilling

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/promovaweb/go-sdk/connectors/asaas"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/billing"
)

const webhookEventPaymentFailed asaas.WebhookEventType = "PAYMENT_FAILED"

// TenantResolver extracts a tenant identifier from an incoming webhook HTTP request.
type TenantResolver func(*http.Request) (string, error)

// WebhookOption configures [WebhookHandler].
type WebhookOption func(*webhookConfig)

type webhookConfig struct {
	token          string
	tenantResolver TenantResolver
	maxBodyBytes   int64
}

// WithWebhookToken configures the static token validated in constant time
// against the Asaas "asaas-access-token" HTTP header.
func WithWebhookToken(token string) WebhookOption {
	return func(c *webhookConfig) {
		c.token = token
	}
}

// WithTenantResolver configures the fail-closed tenant resolver used to bind
// each webhook request to a tenant context.
func WithTenantResolver(fn TenantResolver) WebhookOption {
	return func(c *webhookConfig) {
		c.tenantResolver = fn
	}
}

// WithMaxBodyBytes overrides the maximum webhook request body size in bytes.
func WithMaxBodyBytes(n int64) WebhookOption {
	return func(c *webhookConfig) {
		if n > 0 {
			c.maxBodyBytes = n
		}
	}
}

// WebhookHandler returns an [http.Handler] that processes Asaas webhook events
// idempotently against svc in fail-closed multi-tenant mode.
func WebhookHandler(svc *billing.Service, opts ...WebhookOption) http.Handler {
	cfg := webhookConfig{
		maxBodyBytes: asaas.DefaultMaxWebhookBodyBytes,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}

		if cfg.token != "" {
			got := r.Header.Get(asaas.WebhookTokenHeader)
			if !constantTimeTokenMatch(got, cfg.token) {
				writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "invalid webhook token"})
				return
			}
		}

		var tenantID string
		if cfg.tenantResolver != nil {
			var err error
			tenantID, err = cfg.tenantResolver(r)
			if err != nil || strings.TrimSpace(tenantID) == "" {
				writeJSON(w, http.StatusForbidden, map[string]any{"error": "tenant required"})
				return
			}
		} else {
			var ok bool
			tenantID, ok = tenant.FromContext(r.Context())
			if !ok || strings.TrimSpace(tenantID) == "" {
				writeJSON(w, http.StatusForbidden, map[string]any{"error": "tenant required"})
				return
			}
		}

		ctx, err := tenant.WithTenant(r.Context(), strings.TrimSpace(tenantID))
		if err != nil {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "invalid tenant"})
			return
		}

		if svc == nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "billing service unavailable"})
			return
		}

		limited := io.LimitReader(r.Body, cfg.maxBodyBytes+1)
		body, err := io.ReadAll(limited)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "failed to read body"})
			return
		}
		if int64(len(body)) > cfg.maxBodyBytes {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]any{"error": "payload too large"})
			return
		}

		var ev asaas.WebhookEvent
		if err := json.Unmarshal(body, &ev); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json payload"})
			return
		}
		ev.Raw = body

		switch ev.Event {
		case asaas.WebhookEventPaymentConfirmed, asaas.WebhookEventPaymentReceived:
			pay, err := ev.Payment()
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "missing payment payload"})
				return
			}
			invID := firstNonEmpty(pay.ExternalReference, pay.ID)
			if _, err := svc.MarkInvoicePaid(ctx, invID, pay.ID); err != nil && !errors.Is(err, billing.ErrNotFound) {
				writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "failed to mark invoice paid"})
				return
			}

		case asaas.WebhookEventPaymentOverdue, webhookEventPaymentFailed, asaas.WebhookEventPaymentCreditCardCaptureRefused:
			pay, err := ev.Payment()
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "missing payment payload"})
				return
			}
			invID := firstNonEmpty(pay.ExternalReference, pay.ID)
			if _, err := svc.MarkInvoiceFailed(ctx, invID, string(ev.Event)); err != nil && !errors.Is(err, billing.ErrNotFound) {
				writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "failed to mark invoice failed"})
				return
			}

		case asaas.WebhookEventPaymentRefunded, asaas.WebhookEventPaymentPartiallyRefunded:
			pay, err := ev.Payment()
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "missing payment payload"})
				return
			}
			invID := firstNonEmpty(pay.ExternalReference, pay.ID)
			amountCents := pay.Value.Minor()
			if amountCents > 0 {
				if _, _, err := svc.RefundInvoice(ctx, invID, amountCents, string(ev.Event)); err != nil &&
					!errors.Is(err, billing.ErrNotFound) &&
					!errors.Is(err, billing.ErrRefundExceedsPaid) {
					writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "failed to refund invoice"})
					return
				}
			}

		case asaas.WebhookEventSubscriptionDeleted, asaas.WebhookEventSubscriptionInactivated:
			sub, err := ev.Subscription()
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "missing subscription payload"})
				return
			}
			subID := firstNonEmpty(sub.ExternalReference, sub.ID)
			if _, err := svc.CancelSubscription(ctx, subID, false, string(ev.Event)); err != nil && !errors.Is(err, billing.ErrNotFound) {
				writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "failed to cancel subscription"})
				return
			}
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"received": true,
			"event":    string(ev.Event),
		})
	})
}

func constantTimeTokenMatch(got, expected string) bool {
	if got == "" || expected == "" {
		return false
	}
	gotHash := sha256.Sum256([]byte(got))
	expHash := sha256.Sum256([]byte(expected))
	return subtle.ConstantTimeCompare(gotHash[:], expHash[:]) == 1
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

func writeJSON(w http.ResponseWriter, status int, payload map[string]any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
