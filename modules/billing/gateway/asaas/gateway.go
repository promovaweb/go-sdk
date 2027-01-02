package asaasbilling

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/connectors/asaas"
	"github.com/promovaweb/go-sdk/modules/billing"
)

// Compile-time check ensuring Gateway implements billing.Gateway.
var _ billing.Gateway = (*Gateway)(nil)

var (
	// ErrNilClient is returned when New receives a nil *asaas.Client.
	ErrNilClient = errors.New("asaasbilling: asaas client is required")
	// ErrInvalidInput is returned when a gateway operation receives invalid parameters.
	ErrInvalidInput = errors.New("asaasbilling: invalid input")
)

const (
	defaultDueDays = 3
)

var secretPattern = regexp.MustCompile(`\$aact_(?:prod|hmlg)_[A-Za-z0-9_=-]+`)

// Option configures a [Gateway] instance.
type Option func(*Gateway)

// WithDefaultBillingType sets the default Asaas billing type used when creating
// charges or subscriptions (for example "PIX", "BOLETO", "CREDIT_CARD", or "UNDEFINED").
func WithDefaultBillingType(billingType string) Option {
	return func(g *Gateway) {
		bt := strings.ToUpper(strings.TrimSpace(billingType))
		if bt != "" {
			g.defaultBillingType = asaas.BillingType(bt)
		}
	}
}

// WithDefaultDueDays sets the number of days from now used as the default due
// date for one-time checkout charges.
func WithDefaultDueDays(days int) Option {
	return func(g *Gateway) {
		if days >= 0 {
			g.defaultDueDays = days
		}
	}
}

// WithClock overrides the clock function used to compute due dates.
func WithClock(fn func() time.Time) Option {
	return func(g *Gateway) {
		if fn != nil {
			g.now = fn
		}
	}
}

// Gateway implements [billing.Gateway] backed by [*asaas.Client].
type Gateway struct {
	client             *asaas.Client
	defaultBillingType asaas.BillingType
	defaultDueDays     int
	now                func() time.Time
}

// New constructs a new [Gateway] using client and optional configuration.
func New(client *asaas.Client, opts ...Option) (*Gateway, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	g := &Gateway{
		client:             client,
		defaultBillingType: asaas.BillingTypePix,
		defaultDueDays:     defaultDueDays,
		now:                time.Now,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(g)
		}
	}
	return g, nil
}

// Name returns the canonical gateway identifier ("asaas").
func (g *Gateway) Name() string {
	return "asaas"
}

// EnsureCustomer creates, locates, or updates a customer in Asaas for profile
// and returns the Asaas customer identifier.
func (g *Gateway) EnsureCustomer(ctx context.Context, profile billing.BillingProfile) (string, error) {
	name := strings.TrimSpace(profile.Name)
	if name == "" {
		name = strings.TrimSpace(profile.LegalName)
	}
	if name == "" {
		return "", fmt.Errorf("%w: customer name is required", ErrInvalidInput)
	}

	extRef := strings.TrimSpace(profile.Subject.Key())
	if existingID := strings.TrimSpace(profile.GatewayCustomerIDs[g.Name()]); existingID != "" {
		upd := buildCustomerUpdate(name, profile, extRef)
		if _, _, err := g.client.Customers.Update(ctx, existingID, upd); err != nil {
			return "", sanitizeError(err)
		}
		return existingID, nil
	}

	if extRef != "" {
		page, _, err := g.client.Customers.List(ctx, asaas.CustomerListOptions{
			ListOptions:       asaas.ListOptions{Limit: 1},
			ExternalReference: extRef,
		})
		if err != nil {
			return "", sanitizeError(err)
		}
		if len(page.Data) > 0 && page.Data[0].ID != "" {
			id := page.Data[0].ID
			upd := buildCustomerUpdate(name, profile, extRef)
			if _, _, err := g.client.Customers.Update(ctx, id, upd); err != nil {
				return "", sanitizeError(err)
			}
			return id, nil
		}
	}

	if taxID := strings.TrimSpace(profile.TaxID); taxID != "" {
		page, _, err := g.client.Customers.List(ctx, asaas.CustomerListOptions{
			ListOptions: asaas.ListOptions{Limit: 1},
			CPFCNPJ:     taxID,
		})
		if err != nil {
			return "", sanitizeError(err)
		}
		if len(page.Data) > 0 && page.Data[0].ID != "" {
			id := page.Data[0].ID
			upd := buildCustomerUpdate(name, profile, extRef)
			if _, _, err := g.client.Customers.Update(ctx, id, upd); err != nil {
				return "", sanitizeError(err)
			}
			return id, nil
		}
	}

	in := asaas.CustomerCreate{
		Name:    name,
		CPFCNPJ: strings.TrimSpace(profile.TaxID),
	}
	if v := strings.TrimSpace(profile.Email); v != "" {
		in.Email = &v
	}
	if v := strings.TrimSpace(profile.Phone); v != "" {
		in.Phone = &v
	}
	if v := strings.TrimSpace(profile.Address); v != "" {
		in.Address = &v
	}
	if extRef != "" {
		in.ExternalReference = &extRef
	}
	if v := strings.TrimSpace(profile.MunicipalReg); v != "" {
		in.MunicipalInscription = &v
	}
	if v := strings.TrimSpace(profile.StateReg); v != "" {
		in.StateInscription = &v
	}

	cust, _, err := g.client.Customers.Create(ctx, in)
	if err != nil {
		return "", sanitizeError(err)
	}
	return cust.ID, nil
}

// CreateCheckout creates a one-time charge in Asaas and enriches the result
// with Pix QR code or Boleto digitable line details when available.
func (g *Gateway) CreateCheckout(ctx context.Context, req billing.CheckoutRequest) (billing.CheckoutResult, error) {
	if strings.TrimSpace(req.CustomerID) == "" {
		return billing.CheckoutResult{}, fmt.Errorf("%w: customer_id is required", ErrInvalidInput)
	}
	if req.AmountCents <= 0 {
		return billing.CheckoutResult{}, fmt.Errorf("%w: amount_cents must be > 0", ErrInvalidInput)
	}

	val, err := centsToMoney(req.AmountCents, req.Currency)
	if err != nil {
		return billing.CheckoutResult{}, err
	}

	bt := g.resolveBillingType(req.Metadata)
	dueDate := asaas.DateFromTime(g.now().UTC().AddDate(0, 0, g.defaultDueDays))

	in := asaas.PaymentCreate{
		Customer:    strings.TrimSpace(req.CustomerID),
		BillingType: bt,
		Value:       val,
		DueDate:     dueDate,
	}
	if desc := strings.TrimSpace(req.Description); desc != "" {
		in.Description = &desc
	}
	if invID := strings.TrimSpace(req.InvoiceID); invID != "" {
		in.ExternalReference = &invID
	}

	pay, _, err := g.client.Payments.Create(ctx, in)
	if err != nil {
		return billing.CheckoutResult{}, sanitizeError(err)
	}

	res := billing.CheckoutResult{
		ExternalID: pay.ID,
		PaymentURL: pay.InvoiceURL,
	}
	if res.PaymentURL == "" {
		res.PaymentURL = pay.BankSlipURL
	}

	switch bt {
	case asaas.BillingTypePix, asaas.BillingTypeUndefined:
		if qr, _, err := g.client.Payments.PixQRCode(ctx, pay.ID); err == nil {
			res.PixPayload = qr.Payload
			res.PixQRCode = qr.EncodedImage
		}
	case asaas.BillingTypeBoleto:
		if field, _, err := g.client.Payments.IdentificationField(ctx, pay.ID); err == nil {
			res.BoletoLine = field.IdentificationField
		}
	}

	return res, nil
}

// CreateSubscription creates a recurring subscription in Asaas.
func (g *Gateway) CreateSubscription(ctx context.Context, req billing.GatewaySubRequest) (billing.GatewaySubResult, error) {
	if strings.TrimSpace(req.CustomerID) == "" {
		return billing.GatewaySubResult{}, fmt.Errorf("%w: customer_id is required", ErrInvalidInput)
	}
	if req.AmountCents <= 0 {
		return billing.GatewaySubResult{}, fmt.Errorf("%w: amount_cents must be > 0", ErrInvalidInput)
	}

	qty := req.Quantity
	if qty <= 0 {
		qty = 1
	}
	totalCents := req.AmountCents * qty

	val, err := centsToMoney(totalCents, req.Currency)
	if err != nil {
		return billing.GatewaySubResult{}, err
	}

	cycle := mapBillingInterval(req.Interval)
	bt := g.resolveBillingType(req.Metadata)

	nextDue := asaas.DateFromTime(g.now().UTC())
	if req.TrialEnd != nil && !req.TrialEnd.IsZero() {
		nextDue = asaas.DateFromTime(req.TrialEnd.UTC())
	}

	in := asaas.SubscriptionCreate{
		Customer:    strings.TrimSpace(req.CustomerID),
		BillingType: bt,
		Value:       val,
		NextDueDate: nextDue,
		Cycle:       cycle,
	}
	if planCode := strings.TrimSpace(req.PlanCode); planCode != "" {
		in.Description = &planCode
	}
	if subRef := strings.TrimSpace(req.Metadata["subscription_id"]); subRef != "" {
		in.ExternalReference = &subRef
	}

	sub, _, err := g.client.Subscriptions.Create(ctx, in)
	if err != nil {
		return billing.GatewaySubResult{}, sanitizeError(err)
	}

	return billing.GatewaySubResult{
		ExternalID: sub.ID,
	}, nil
}

// UpdateSubscription updates an existing Asaas subscription's metadata or description.
func (g *Gateway) UpdateSubscription(ctx context.Context, externalID string, req billing.GatewaySubUpdate) error {
	id := strings.TrimSpace(externalID)
	if id == "" {
		return fmt.Errorf("%w: external_id is required", ErrInvalidInput)
	}

	updatePending := true
	in := asaas.SubscriptionUpdate{
		UpdatePendingPayments: &updatePending,
	}
	if planCode := strings.TrimSpace(req.PlanCode); planCode != "" {
		in.Description = &planCode
	}

	if _, _, err := g.client.Subscriptions.Update(ctx, id, in); err != nil {
		return sanitizeError(err)
	}
	return nil
}

// CancelSubscription cancels or inactivates an Asaas subscription.
func (g *Gateway) CancelSubscription(ctx context.Context, externalID string, atPeriodEnd bool) error {
	id := strings.TrimSpace(externalID)
	if id == "" {
		return fmt.Errorf("%w: external_id is required", ErrInvalidInput)
	}

	if atPeriodEnd {
		status := asaas.SubscriptionStatusInactive
		if _, _, err := g.client.Subscriptions.Update(ctx, id, asaas.SubscriptionUpdate{
			Status: &status,
		}); err != nil {
			return sanitizeError(err)
		}
		return nil
	}

	if _, _, err := g.client.Subscriptions.Delete(ctx, id); err != nil {
		return sanitizeError(err)
	}
	return nil
}

// RefundPayment issues a full or partial refund for an Asaas payment.
func (g *Gateway) RefundPayment(ctx context.Context, externalPaymentID string, amountCents int64, reason string) (string, error) {
	id := strings.TrimSpace(externalPaymentID)
	if id == "" {
		return "", fmt.Errorf("%w: external_payment_id is required", ErrInvalidInput)
	}

	var in asaas.PaymentRefundRequest
	if amountCents > 0 {
		val, err := centsToMoney(amountCents, string(asaas.BRL))
		if err != nil {
			return "", err
		}
		in.Value = &val
	}
	if desc := strings.TrimSpace(reason); desc != "" {
		in.Description = &desc
	}

	pay, _, err := g.client.Payments.Refund(ctx, id, in)
	if err != nil {
		return "", sanitizeError(err)
	}
	return pay.ID, nil
}

func (g *Gateway) resolveBillingType(meta map[string]string) asaas.BillingType {
	if meta != nil {
		if raw := strings.ToUpper(strings.TrimSpace(meta["billing_type"])); raw != "" {
			return asaas.BillingType(raw)
		}
	}
	return g.defaultBillingType
}

func buildCustomerUpdate(name string, profile billing.BillingProfile, extRef string) asaas.CustomerUpdate {
	upd := asaas.CustomerUpdate{
		Name: &name,
	}
	if v := strings.TrimSpace(profile.TaxID); v != "" {
		upd.CPFCNPJ = &v
	}
	if v := strings.TrimSpace(profile.Email); v != "" {
		upd.Email = &v
	}
	if v := strings.TrimSpace(profile.Phone); v != "" {
		upd.Phone = &v
	}
	if v := strings.TrimSpace(profile.Address); v != "" {
		upd.Address = &v
	}
	if extRef != "" {
		upd.ExternalReference = &extRef
	}
	if v := strings.TrimSpace(profile.MunicipalReg); v != "" {
		upd.MunicipalInscription = &v
	}
	if v := strings.TrimSpace(profile.StateReg); v != "" {
		upd.StateInscription = &v
	}
	return upd
}

func centsToMoney(amountCents int64, currency string) (asaas.Money, error) {
	cur := asaas.Currency(strings.ToUpper(strings.TrimSpace(currency)))
	if cur == "" {
		cur = asaas.BRL
	}
	m, err := asaas.NewMoney(amountCents, cur)
	if err != nil {
		return asaas.Money{}, fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}
	return m, nil
}

func mapBillingInterval(interval billing.BillingInterval) asaas.SubscriptionCycle {
	switch interval {
	case billing.IntervalWeek:
		return asaas.SubscriptionCycleWeekly
	case billing.IntervalMonth:
		return asaas.SubscriptionCycleMonthly
	case billing.IntervalQuarter:
		return asaas.SubscriptionCycleQuarterly
	case billing.IntervalSemiannual:
		return asaas.SubscriptionCycleSemiannually
	case billing.IntervalYear:
		return asaas.SubscriptionCycleYearly
	default:
		return asaas.SubscriptionCycleMonthly
	}
}

// sanitizeError ensures Asaas API keys never leak in returned error messages.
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
