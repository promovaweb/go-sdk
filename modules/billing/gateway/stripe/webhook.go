package stripebilling

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/connectors/stripe"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/billing"
)

const (
	// StripeSignatureHeader é o nome do cabeçalho de assinatura HMAC do Stripe.
	StripeSignatureHeader = "Stripe-Signature"
	// DefaultMaxWebhookBodyBytes define o limite padrão de 1 MiB para payloads de webhook.
	DefaultMaxWebhookBodyBytes int64 = 1 << 20
)

// TenantResolver extrai o identificador do tenant a partir de uma requisição HTTP de webhook.
type TenantResolver func(*http.Request) (string, error)

// WebhookOption configura [WebhookHandler].
type WebhookOption func(*webhookConfig)

type webhookConfig struct {
	secret         string
	tolerance      time.Duration
	now            func() time.Time
	tenantResolver TenantResolver
	maxBodyBytes   int64
}

// WithWebhookSecret configura o segredo usado para validar o cabeçalho Stripe-Signature
// via [stripe.VerifyWebhookSignature].
func WithWebhookSecret(secret string) WebhookOption {
	return func(c *webhookConfig) {
		c.secret = secret
	}
}

// WithTolerance define a janela anti-replay aplicada à validação de Stripe-Signature.
func WithTolerance(d time.Duration) WebhookOption {
	return func(c *webhookConfig) {
		c.tolerance = d
	}
}

// WithClock sobrescreve o relógio usado na validação anti-replay do webhook.
func WithClock(fn func() time.Time) WebhookOption {
	return func(c *webhookConfig) {
		if fn != nil {
			c.now = fn
		}
	}
}

// WithTenantResolver configura o resolvedor de tenant fail-closed para webhooks.
func WithTenantResolver(fn TenantResolver) WebhookOption {
	return func(c *webhookConfig) {
		c.tenantResolver = fn
	}
}

// WithMaxBodyBytes sobrescreve o tamanho máximo aceito para o corpo do webhook em bytes.
func WithMaxBodyBytes(n int64) WebhookOption {
	return func(c *webhookConfig) {
		if n > 0 {
			c.maxBodyBytes = n
		}
	}
}

type stripeChargePayload struct {
	ID             string            `json:"id"`
	PaymentIntent  string            `json:"payment_intent"`
	Amount         int64             `json:"amount"`
	AmountRefunded int64             `json:"amount_refunded"`
	Metadata       map[string]string `json:"metadata"`
}

// WebhookHandler retorna um [http.Handler] que processa eventos de webhook do Stripe
// de forma idempotente contra svc em modo fail-closed multi-tenant.
func WebhookHandler(svc *billing.Service, opts ...WebhookOption) http.Handler {
	cfg := webhookConfig{
		tolerance:    stripe.DefaultWebhookTolerance,
		now:          time.Now,
		maxBodyBytes: DefaultMaxWebhookBodyBytes,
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

		var ev stripe.Event
		if cfg.secret != "" {
			sigHeader := r.Header.Get(StripeSignatureHeader)
			ev, err = stripe.VerifyWebhookSignature(body, sigHeader, cfg.secret, cfg.tolerance, cfg.now())
			if err != nil {
				if errors.Is(err, stripe.ErrTimestampExpired) || errors.Is(err, stripe.ErrInvalidSignature) {
					writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "invalid webhook signature"})
					return
				}
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid webhook payload"})
				return
			}
		} else {
			if err := json.Unmarshal(body, &ev); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json payload"})
				return
			}
		}

		switch ev.Type {
		case "invoice.paid":
			var inv stripe.Invoice
			if err := json.Unmarshal(ev.Data.Object, &inv); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid invoice payload"})
				return
			}
			invID := firstNonEmpty(inv.Metadata["invoice_id"], inv.ID)
			if _, err := svc.MarkInvoicePaid(ctx, invID, inv.ID); err != nil && !errors.Is(err, billing.ErrNotFound) {
				writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "failed to mark invoice paid"})
				return
			}

		case "checkout.session.completed":
			var sess stripe.CheckoutSession
			if err := json.Unmarshal(ev.Data.Object, &sess); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid checkout session payload"})
				return
			}
			invID := firstNonEmpty(sess.Metadata["invoice_id"], sess.ID)
			extPayID := firstNonEmpty(sess.PaymentIntent, sess.ID)
			if _, err := svc.MarkInvoicePaid(ctx, invID, extPayID); err != nil && !errors.Is(err, billing.ErrNotFound) {
				writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "failed to mark invoice paid"})
				return
			}

		case "invoice.payment_failed":
			var inv stripe.Invoice
			if err := json.Unmarshal(ev.Data.Object, &inv); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid invoice payload"})
				return
			}
			invID := firstNonEmpty(inv.Metadata["invoice_id"], inv.ID)
			if _, err := svc.MarkInvoiceFailed(ctx, invID, ev.Type); err != nil && !errors.Is(err, billing.ErrNotFound) {
				writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "failed to mark invoice failed"})
				return
			}

		case "charge.refunded":
			var ch stripeChargePayload
			if err := json.Unmarshal(ev.Data.Object, &ch); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid charge payload"})
				return
			}
			invID := firstNonEmpty(ch.Metadata["invoice_id"], ch.PaymentIntent, ch.ID)
			amountCents := ch.AmountRefunded
			if amountCents <= 0 {
				amountCents = ch.Amount
			}
			if amountCents > 0 {
				if _, _, err := svc.RefundInvoice(ctx, invID, amountCents, ev.Type); err != nil &&
					!errors.Is(err, billing.ErrNotFound) &&
					!errors.Is(err, billing.ErrRefundExceedsPaid) {
					writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "failed to refund invoice"})
					return
				}
			}

		case "customer.subscription.deleted":
			var sub stripe.Subscription
			if err := json.Unmarshal(ev.Data.Object, &sub); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid subscription payload"})
				return
			}
			subID := firstNonEmpty(sub.Metadata["subscription_id"], sub.ID)
			if _, err := svc.CancelSubscription(ctx, subID, false, ev.Type); err != nil && !errors.Is(err, billing.ErrNotFound) {
				writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "failed to cancel subscription"})
				return
			}
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"received": true,
			"event":    ev.Type,
		})
	})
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
