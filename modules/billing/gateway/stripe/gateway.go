package stripebilling

import (
	"context"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/connectors/stripe"
	"github.com/promovaweb/go-sdk/modules/billing"
)

// Compile-time check ensuring Gateway implements billing.Gateway.
var _ billing.Gateway = (*Gateway)(nil)

var (
	// ErrNilClient é retornado quando New recebe um *stripe.Client nulo.
	ErrNilClient = errors.New("stripebilling: stripe client is required")
	// ErrInvalidInput é retornado quando uma operação recebe parâmetros inválidos.
	ErrInvalidInput = errors.New("stripebilling: invalid input")
)

var secretPattern = regexp.MustCompile(`\b(?:sk|rk|whsec)_(?:live|test)?_?[A-Za-z0-9_]+\b`)

// Option configura uma instância de [Gateway].
type Option func(*Gateway)

// WithSuccessURL define a URL padrão de sucesso usada em Checkout Sessions.
func WithSuccessURL(url string) Option {
	return func(g *Gateway) {
		g.successURL = strings.TrimSpace(url)
	}
}

// WithCancelURL define a URL padrão de cancelamento usada em Checkout Sessions.
func WithCancelURL(url string) Option {
	return func(g *Gateway) {
		g.cancelURL = strings.TrimSpace(url)
	}
}

// WithReturnURL define a URL padrão de retorno usada no Customer Portal.
func WithReturnURL(url string) Option {
	return func(g *Gateway) {
		g.returnURL = strings.TrimSpace(url)
	}
}

// WithGatewayClock sobrescreve o relógio usado para cálculos de trial em testes.
func WithGatewayClock(fn func() time.Time) Option {
	return func(g *Gateway) {
		if fn != nil {
			g.now = fn
		}
	}
}

// Gateway implementa [billing.Gateway] sobre [*stripe.Client].
type Gateway struct {
	client     *stripe.Client
	successURL string
	cancelURL  string
	returnURL  string
	now        func() time.Time
}

// New cria uma nova instância de [Gateway] utilizando client e opções.
func New(client *stripe.Client, opts ...Option) (*Gateway, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	g := &Gateway{
		client: client,
		now:    time.Now,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(g)
		}
	}
	return g, nil
}

// Name retorna o identificador canônico do gateway ("stripe").
func (g *Gateway) Name() string {
	return "stripe"
}

// EnsureCustomer cria, localiza ou atualiza um cliente no Stripe a partir de profile.
func (g *Gateway) EnsureCustomer(ctx context.Context, profile billing.BillingProfile) (string, error) {
	name := strings.TrimSpace(profile.Name)
	if name == "" {
		name = strings.TrimSpace(profile.LegalName)
	}
	email := strings.TrimSpace(profile.Email)
	if name == "" && email == "" {
		return "", fmt.Errorf("%w: customer name or email is required", ErrInvalidInput)
	}

	meta := buildCustomerMetadata(profile)
	if existingID := strings.TrimSpace(profile.GatewayCustomerIDs[g.Name()]); existingID != "" {
		if _, err := g.client.UpdateCustomer(ctx, existingID, stripe.UpdateCustomerParams{
			Name:     name,
			Email:    email,
			Phone:    strings.TrimSpace(profile.Phone),
			Metadata: meta,
		}); err != nil {
			return "", sanitizeError(err)
		}
		return existingID, nil
	}

	if email != "" {
		list, err := g.client.ListCustomers(ctx, stripe.ListCustomersParams{
			ListParams: stripe.ListParams{Limit: 1},
			Email:      email,
		})
		if err != nil {
			return "", sanitizeError(err)
		}
		if len(list.Data) > 0 && list.Data[0].ID != "" {
			id := list.Data[0].ID
			if _, err := g.client.UpdateCustomer(ctx, id, stripe.UpdateCustomerParams{
				Name:     name,
				Email:    email,
				Phone:    strings.TrimSpace(profile.Phone),
				Metadata: meta,
			}); err != nil {
				return "", sanitizeError(err)
			}
			return id, nil
		}
	}

	cust, err := g.client.CreateCustomer(ctx, stripe.CreateCustomerParams{
		Name:     name,
		Email:    email,
		Phone:    strings.TrimSpace(profile.Phone),
		Metadata: meta,
	})
	if err != nil {
		return "", sanitizeError(err)
	}
	return cust.ID, nil
}

// CreateCheckout cria uma Stripe Checkout Session em modo "payment" ou "subscription".
func (g *Gateway) CreateCheckout(ctx context.Context, req billing.CheckoutRequest) (billing.CheckoutResult, error) {
	customerID := strings.TrimSpace(req.CustomerID)
	if customerID == "" {
		return billing.CheckoutResult{}, fmt.Errorf("%w: customer_id is required", ErrInvalidInput)
	}

	mode := "payment"
	if req.Metadata != nil {
		if m := strings.ToLower(strings.TrimSpace(req.Metadata["mode"])); m == "subscription" || m == "payment" {
			mode = m
		}
	}

	priceID := ""
	if req.Metadata != nil {
		priceID = strings.TrimSpace(req.Metadata["price_id"])
	}

	if priceID == "" {
		if req.AmountCents <= 0 {
			return billing.CheckoutResult{}, fmt.Errorf("%w: amount_cents must be > 0", ErrInvalidInput)
		}
		prodName := strings.TrimSpace(req.Description)
		if prodName == "" {
			prodName = "Billing Checkout"
		}
		prod, err := g.client.CreateProduct(ctx, stripe.CreateProductParams{
			Name: prodName,
		})
		if err != nil {
			return billing.CheckoutResult{}, sanitizeError(err)
		}

		priceParams := stripe.CreatePriceParams{
			Product:    prod.ID,
			Currency:   normalizeCurrency(req.Currency),
			UnitAmount: req.AmountCents,
		}
		if mode == "subscription" {
			priceParams.Recurring = &stripe.Recurring{
				Interval:      "month",
				IntervalCount: 1,
			}
		}
		price, err := g.client.CreatePrice(ctx, priceParams)
		if err != nil {
			return billing.CheckoutResult{}, sanitizeError(err)
		}
		priceID = price.ID
	}

	meta := cloneMetadata(req.Metadata)
	if invID := strings.TrimSpace(req.InvoiceID); invID != "" {
		meta["invoice_id"] = invID
	}

	successURL := g.successURL
	cancelURL := g.cancelURL
	if req.Metadata != nil {
		if v := strings.TrimSpace(req.Metadata["success_url"]); v != "" {
			successURL = v
		}
		if v := strings.TrimSpace(req.Metadata["cancel_url"]); v != "" {
			cancelURL = v
		}
	}

	sess, err := g.client.CreateCheckoutSession(ctx, stripe.CreateCheckoutSessionParams{
		Mode:       mode,
		Customer:   customerID,
		LineItems:  []stripe.CheckoutLineItem{{Price: priceID, Quantity: 1}},
		SuccessURL: successURL,
		CancelURL:  cancelURL,
		Metadata:   meta,
	})
	if err != nil {
		return billing.CheckoutResult{}, sanitizeError(err)
	}

	return billing.CheckoutResult{
		ExternalID: sess.ID,
		PaymentURL: sess.URL,
	}, nil
}

// CreatePortalURL cria uma sessão do Stripe Customer Portal e retorna sua URL.
func (g *Gateway) CreatePortalURL(ctx context.Context, customerID, returnURL string) (string, error) {
	custID := strings.TrimSpace(customerID)
	if custID == "" {
		return "", fmt.Errorf("%w: customer_id is required", ErrInvalidInput)
	}
	ret := strings.TrimSpace(returnURL)
	if ret == "" {
		ret = g.returnURL
	}
	sess, err := g.client.CreatePortalSession(ctx, stripe.CreatePortalSessionParams{
		Customer:  custID,
		ReturnURL: ret,
	})
	if err != nil {
		return "", sanitizeError(err)
	}
	return sess.URL, nil
}

// CreateSubscription cria uma assinatura recorrente no Stripe.
func (g *Gateway) CreateSubscription(ctx context.Context, req billing.GatewaySubRequest) (billing.GatewaySubResult, error) {
	customerID := strings.TrimSpace(req.CustomerID)
	if customerID == "" {
		return billing.GatewaySubResult{}, fmt.Errorf("%w: customer_id is required", ErrInvalidInput)
	}

	qty := req.Quantity
	if qty <= 0 {
		qty = 1
	}

	priceID := ""
	if req.Metadata != nil {
		priceID = strings.TrimSpace(req.Metadata["price_id"])
	}

	if priceID == "" {
		if req.AmountCents <= 0 {
			return billing.GatewaySubResult{}, fmt.Errorf("%w: amount_cents must be > 0", ErrInvalidInput)
		}
		prodName := strings.TrimSpace(req.PlanCode)
		if prodName == "" {
			prodName = "Subscription Plan"
		}
		prod, err := g.client.CreateProduct(ctx, stripe.CreateProductParams{
			Name: prodName,
		})
		if err != nil {
			return billing.GatewaySubResult{}, sanitizeError(err)
		}
		price, err := g.client.CreatePrice(ctx, stripe.CreatePriceParams{
			Product:    prod.ID,
			Currency:   normalizeCurrency(req.Currency),
			UnitAmount: req.AmountCents,
			Recurring:  mapBillingInterval(req.Interval),
		})
		if err != nil {
			return billing.GatewaySubResult{}, sanitizeError(err)
		}
		priceID = price.ID
	}

	var trialDays int64
	if req.TrialEnd != nil && !req.TrialEnd.IsZero() {
		diff := req.TrialEnd.Sub(g.now())
		if diff > 0 {
			trialDays = int64(math.Ceil(diff.Hours() / 24))
			if trialDays < 1 {
				trialDays = 1
			}
		}
	}

	meta := cloneMetadata(req.Metadata)
	if planCode := strings.TrimSpace(req.PlanCode); planCode != "" {
		meta["plan_code"] = planCode
	}

	sub, err := g.client.CreateSubscription(ctx, stripe.CreateSubscriptionParams{
		Customer:        customerID,
		Items:           []stripe.SubscriptionItem{{Price: priceID, Quantity: qty}},
		TrialPeriodDays: trialDays,
		Coupon:          strings.TrimSpace(req.CouponCode),
		Metadata:        meta,
	})
	if err != nil {
		return billing.GatewaySubResult{}, sanitizeError(err)
	}

	return billing.GatewaySubResult{
		ExternalID: sub.ID,
	}, nil
}

// UpdateSubscription atualiza metadados ou itens de uma assinatura existente no Stripe.
func (g *Gateway) UpdateSubscription(ctx context.Context, externalID string, req billing.GatewaySubUpdate) error {
	id := strings.TrimSpace(externalID)
	if id == "" {
		return fmt.Errorf("%w: external_id is required", ErrInvalidInput)
	}

	meta := map[string]string{}
	if planCode := strings.TrimSpace(req.PlanCode); planCode != "" {
		meta["plan_code"] = planCode
	}
	if req.AmountCents > 0 {
		meta["amount_cents"] = fmt.Sprintf("%d", req.AmountCents)
	}
	if req.Quantity > 0 {
		meta["quantity"] = fmt.Sprintf("%d", req.Quantity)
	}

	params := stripe.UpdateSubscriptionParams{}
	if len(meta) > 0 {
		params.Metadata = meta
	}

	if _, err := g.client.UpdateSubscription(ctx, id, params); err != nil {
		return sanitizeError(err)
	}
	return nil
}

// CancelSubscription cancela uma assinatura imediatamente ou ao fim do período atual.
func (g *Gateway) CancelSubscription(ctx context.Context, externalID string, atPeriodEnd bool) error {
	id := strings.TrimSpace(externalID)
	if id == "" {
		return fmt.Errorf("%w: external_id is required", ErrInvalidInput)
	}
	if _, err := g.client.CancelSubscription(ctx, id, stripe.CancelSubscriptionParams{
		CancelAtPeriodEnd: atPeriodEnd,
	}); err != nil {
		return sanitizeError(err)
	}
	return nil
}

// RefundPayment executa estorno total ou parcial de um pagamento no Stripe.
func (g *Gateway) RefundPayment(ctx context.Context, externalPaymentID string, amountCents int64, reason string) (string, error) {
	id := strings.TrimSpace(externalPaymentID)
	if id == "" {
		return "", fmt.Errorf("%w: external_payment_id is required", ErrInvalidInput)
	}

	params := stripe.CreateRefundParams{}
	if strings.HasPrefix(id, "ch_") {
		params.Charge = id
	} else {
		params.PaymentIntent = id
	}
	if amountCents > 0 {
		params.Amount = amountCents
	}

	if r := strings.TrimSpace(reason); r != "" {
		switch r {
		case "duplicate", "fraudulent", "requested_by_customer":
			params.Reason = r
		default:
			params.Metadata = map[string]string{"reason": r}
		}
	}

	ref, err := g.client.CreateRefund(ctx, params)
	if err != nil {
		return "", sanitizeError(err)
	}
	return ref.ID, nil
}

func buildCustomerMetadata(profile billing.BillingProfile) map[string]string {
	meta := map[string]string{}
	if key := strings.TrimSpace(profile.Subject.Key()); key != "" {
		meta["subject_key"] = key
	}
	if taxID := strings.TrimSpace(profile.TaxID); taxID != "" {
		meta["tax_id"] = taxID
	}
	if len(meta) == 0 {
		return nil
	}
	return meta
}

func normalizeCurrency(currency string) string {
	cur := strings.ToLower(strings.TrimSpace(currency))
	if cur == "" {
		return "brl"
	}
	return cur
}

func mapBillingInterval(interval billing.BillingInterval) *stripe.Recurring {
	switch interval {
	case billing.IntervalWeek:
		return &stripe.Recurring{Interval: "week", IntervalCount: 1}
	case billing.IntervalMonth:
		return &stripe.Recurring{Interval: "month", IntervalCount: 1}
	case billing.IntervalQuarter:
		return &stripe.Recurring{Interval: "month", IntervalCount: 3}
	case billing.IntervalSemiannual:
		return &stripe.Recurring{Interval: "month", IntervalCount: 6}
	case billing.IntervalYear:
		return &stripe.Recurring{Interval: "year", IntervalCount: 1}
	default:
		return &stripe.Recurring{Interval: "month", IntervalCount: 1}
	}
}

func cloneMetadata(in map[string]string) map[string]string {
	out := make(map[string]string, len(in)+1)
	for k, v := range in {
		out[k] = v
	}
	return out
}

func sanitizeError(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	redacted := secretPattern.ReplaceAllString(msg, "[REDACTED]")
	if redacted == msg {
		return err
	}
	return errors.New(redacted)
}
