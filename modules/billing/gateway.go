package billing

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// CheckoutRequest represents a one-time or initial payment checkout request.
type CheckoutRequest struct {
	CustomerID  string            `json:"customer_id"`
	AmountCents int64             `json:"amount_cents"`
	Currency    string            `json:"currency"`
	Description string            `json:"description"`
	InvoiceID   string            `json:"invoice_id,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// CheckoutResult holds payment instructions returned by a gateway.
type CheckoutResult struct {
	ExternalID string `json:"external_id"`
	PaymentURL string `json:"payment_url,omitempty"`
	PixPayload string `json:"pix_payload,omitempty"`
	PixQRCode  string `json:"pix_qr_code,omitempty"`
	BoletoLine string `json:"boleto_line,omitempty"`
}

// GatewaySubRequest represents a subscription creation request sent to a gateway.
type GatewaySubRequest struct {
	CustomerID   string            `json:"customer_id"`
	PlanCode     string            `json:"plan_code"`
	AmountCents  int64             `json:"amount_cents"`
	Currency     string            `json:"currency"`
	Interval     BillingInterval   `json:"interval"`
	Quantity     int64             `json:"quantity"`
	TrialEnd     *time.Time        `json:"trial_end,omitempty"`
	CouponCode   string            `json:"coupon_code,omitempty"`
	Metadata     map[string]string `json:"metadata,omitempty"`
}

// GatewaySubResult holds the gateway's subscription identifier and optional checkout details.
type GatewaySubResult struct {
	ExternalID string `json:"external_id"`
	PaymentURL string `json:"payment_url,omitempty"`
	PixPayload string `json:"pix_payload,omitempty"`
}

// GatewaySubUpdate describes a subscription modification sent to a gateway.
type GatewaySubUpdate struct {
	PlanCode    string `json:"plan_code,omitempty"`
	AmountCents int64  `json:"amount_cents,omitempty"`
	Quantity    int64  `json:"quantity,omitempty"`
}

// Gateway defines the pluggable payment processor contract.
type Gateway interface {
	Name() string
	EnsureCustomer(ctx context.Context, profile BillingProfile) (string, error)
	CreateCheckout(ctx context.Context, req CheckoutRequest) (CheckoutResult, error)
	CreateSubscription(ctx context.Context, req GatewaySubRequest) (GatewaySubResult, error)
	UpdateSubscription(ctx context.Context, externalID string, req GatewaySubUpdate) error
	CancelSubscription(ctx context.Context, externalID string, atPeriodEnd bool) error
	RefundPayment(ctx context.Context, externalPaymentID string, amountCents int64, reason string) (string, error)
}

// CreditsGrantFunc is an optional hook called to grant credits (e.g., into modules/credits)
// when a subscription invoice is paid or renewed.
type CreditsGrantFunc func(ctx context.Context, subject Subject, amount int64, expiresAt *time.Time, reason, idempotencyKey string) error

// CreditsDebitFunc is an optional hook called to debit credits (e.g., from modules/credits)
// when plan quota is exhausted and credit fallback is configured.
type CreditsDebitFunc func(ctx context.Context, subject Subject, amount int64, reason, idempotencyKey string) error

// ManualGatewayCall records a call made to ManualGateway for inspection in tests.
type ManualGatewayCall struct {
	Method string
	Args   map[string]any
}

// ManualGateway is a thread-safe offline gateway suitable for B2B invoicing,
// direct PIX workflows, and automated tests.
type ManualGateway struct {
	name  string
	seq   atomic.Uint64
	mu    sync.Mutex
	calls []ManualGatewayCall
}

// NewManualGateway creates a new ManualGateway with the given name (defaults to "manual").
func NewManualGateway(name string) *ManualGateway {
	if name == "" {
		name = "manual"
	}
	return &ManualGateway{name: name}
}

// Name returns the gateway identifier.
func (g *ManualGateway) Name() string {
	return g.name
}

// Calls returns a snapshot of all recorded calls.
func (g *ManualGateway) Calls() []ManualGatewayCall {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := make([]ManualGatewayCall, len(g.calls))
	copy(out, g.calls)
	return out
}

func (g *ManualGateway) record(method string, args map[string]any) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.calls = append(g.calls, ManualGatewayCall{Method: method, Args: args})
}

func (g *ManualGateway) nextID(prefix string) string {
	return fmt.Sprintf("%s_%s_%d", g.name, prefix, g.seq.Add(1))
}

func (g *ManualGateway) EnsureCustomer(_ context.Context, profile BillingProfile) (string, error) {
	id := g.nextID("cus")
	g.record("EnsureCustomer", map[string]any{
		"subject": profile.Subject.Key(),
		"name":    profile.Name,
		"id":      id,
	})
	return id, nil
}

func (g *ManualGateway) CreateCheckout(_ context.Context, req CheckoutRequest) (CheckoutResult, error) {
	id := g.nextID("chk")
	g.record("CreateCheckout", map[string]any{
		"customer_id":  req.CustomerID,
		"amount_cents": req.AmountCents,
		"invoice_id":   req.InvoiceID,
		"id":           id,
	})
	return CheckoutResult{
		ExternalID: id,
		PaymentURL: "https://pay.manual.local/checkout/" + id,
		PixPayload: "00020126580014BR.GOV.BCB.PIX0136" + id,
	}, nil
}

func (g *ManualGateway) CreateSubscription(_ context.Context, req GatewaySubRequest) (GatewaySubResult, error) {
	id := g.nextID("sub")
	g.record("CreateSubscription", map[string]any{
		"customer_id":  req.CustomerID,
		"plan_code":    req.PlanCode,
		"amount_cents": req.AmountCents,
		"quantity":     req.Quantity,
		"id":           id,
	})
	return GatewaySubResult{
		ExternalID: id,
		PaymentURL: "https://pay.manual.local/sub/" + id,
	}, nil
}

func (g *ManualGateway) UpdateSubscription(_ context.Context, externalID string, req GatewaySubUpdate) error {
	g.record("UpdateSubscription", map[string]any{
		"external_id":  externalID,
		"plan_code":    req.PlanCode,
		"amount_cents": req.AmountCents,
		"quantity":     req.Quantity,
	})
	return nil
}

func (g *ManualGateway) CancelSubscription(_ context.Context, externalID string, atPeriodEnd bool) error {
	g.record("CancelSubscription", map[string]any{
		"external_id":   externalID,
		"at_period_end": atPeriodEnd,
	})
	return nil
}

func (g *ManualGateway) RefundPayment(_ context.Context, externalPaymentID string, amountCents int64, reason string) (string, error) {
	id := g.nextID("ref")
	g.record("RefundPayment", map[string]any{
		"external_payment_id": externalPaymentID,
		"amount_cents":        amountCents,
		"reason":              reason,
		"id":                  id,
	})
	return id, nil
}
