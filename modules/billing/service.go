package billing

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

// ServiceOption configures a Service created with NewService.
type ServiceOption func(*Service)

// WithEventBus attaches a runtime/events.Bus for publishing billing domain events.
func WithEventBus(bus *events.Bus) ServiceOption {
	return func(s *Service) {
		s.bus = bus
	}
}

// WithClock overrides the clock used by Service (useful for deterministic tests).
func WithClock(fn func() time.Time) ServiceOption {
	return func(s *Service) {
		if fn != nil {
			s.clock = fn
		}
	}
}

// WithGracePeriod configures the dunning grace period duration after payment failure.
func WithGracePeriod(d time.Duration) ServiceOption {
	return func(s *Service) {
		if d >= 0 {
			s.gracePeriod = d
		}
	}
}

// WithCreditsHooks attaches optional credit grant and debit hooks (e.g., modules/credits).
func WithCreditsHooks(grant CreditsGrantFunc, debit CreditsDebitFunc) ServiceOption {
	return func(s *Service) {
		s.creditsGrant = grant
		s.creditsDebit = debit
	}
}

// Service orchestrates all headless billing operations in fail-closed multi-tenant mode.
type Service struct {
	store        Store
	bus          *events.Bus
	clock        func() time.Time
	gracePeriod  time.Duration
	creditsGrant CreditsGrantFunc
	creditsDebit CreditsDebitFunc

	seq      atomic.Uint64
	gwMu     sync.RWMutex
	gateways map[string]Gateway
	opMu     sync.Mutex // serializes quota consumption & grant decrements safely
}

// NewService creates a new billing Service.
func NewService(store Store, opts ...ServiceOption) *Service {
	if store == nil {
		store = NewMemoryStore()
	}
	s := &Service{
		store:       store,
		clock:       func() time.Time { return time.Now().UTC() },
		gracePeriod: 7 * 24 * time.Hour,
		gateways:    make(map[string]Gateway),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

// RegisterGateway registers a payment gateway by its Name().
func (s *Service) RegisterGateway(gw Gateway) {
	if gw == nil || strings.TrimSpace(gw.Name()) == "" {
		return
	}
	s.gwMu.Lock()
	defer s.gwMu.Unlock()
	s.gateways[gw.Name()] = gw
}

func (s *Service) getGateway(name string) (Gateway, error) {
	s.gwMu.RLock()
	defer s.gwMu.RUnlock()
	gw, ok := s.gateways[name]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrGatewayNotConfigured, name)
	}
	return gw, nil
}

func (s *Service) nextID(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, s.seq.Add(1))
}

func (s *Service) publish(ctx context.Context, topic string, payload any) {
	if s.bus == nil {
		return
	}
	_, _ = s.bus.Publish(ctx, topic, payload, events.WithEventType(topic))
}

func (s *Service) actorID(ctx context.Context) string {
	if actor, ok := identity.FromContext(ctx); ok && actor.ID != "" {
		return actor.ID
	}
	return ""
}

func (s *Service) recordAudit(ctx context.Context, tenantID string, subject Subject, action, resType, resID, reason string, before, after map[string]any) {
	_, _ = s.store.SaveAudit(ctx, tenantID, AuditEntry{
		ID:           s.nextID("aud"),
		TenantID:     tenantID,
		Subject:      subject,
		ActorID:      s.actorID(ctx),
		Action:       action,
		ResourceType: resType,
		ResourceID:   resID,
		Reason:       reason,
		Before:       before,
		After:        after,
		OccurredAt:   s.clock(),
	})
}

// --- Catalog ---

// UpsertPlan creates or updates a plan in the active tenant.
func (s *Service) UpsertPlan(ctx context.Context, p Plan) (Plan, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Plan{}, err
	}
	if strings.TrimSpace(p.Code) == "" || strings.TrimSpace(p.Name) == "" {
		return Plan{}, fmt.Errorf("%w: plan code and name are required", ErrInvalidInput)
	}
	if p.PriceCents < 0 {
		return Plan{}, fmt.Errorf("%w: price_cents must be >= 0", ErrInvalidInput)
	}
	if p.ID == "" {
		p.ID = s.nextID("pln")
	}
	if p.Currency == "" {
		p.Currency = "BRL"
	}
	if p.BillingInterval == "" {
		p.BillingInterval = IntervalMonth
	}
	if p.BillingIntervalCount <= 0 {
		p.BillingIntervalCount = 1
	}
	if p.QuotaResetInterval == "" {
		p.QuotaResetInterval = p.BillingInterval
	}
	if p.TrialEndBehavior == "" {
		p.TrialEndBehavior = TrialEndExpire
	}
	return s.store.UpsertPlan(ctx, tenantID, p)
}

// GetPlan retrieves a plan by ID.
func (s *Service) GetPlan(ctx context.Context, id string) (Plan, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Plan{}, err
	}
	return s.store.GetPlan(ctx, tenantID, id)
}

// ListPlans lists all plans for the active tenant.
func (s *Service) ListPlans(ctx context.Context) ([]Plan, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListPlans(ctx, tenantID)
}

// UpsertAddOn creates or updates an add-on in the active tenant.
func (s *Service) UpsertAddOn(ctx context.Context, a AddOn) (AddOn, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return AddOn{}, err
	}
	if strings.TrimSpace(a.Code) == "" || strings.TrimSpace(a.Name) == "" {
		return AddOn{}, fmt.Errorf("%w: addon code and name are required", ErrInvalidInput)
	}
	if a.PriceCents < 0 {
		return AddOn{}, fmt.Errorf("%w: price_cents must be >= 0", ErrInvalidInput)
	}
	if a.ID == "" {
		a.ID = s.nextID("add")
	}
	if a.Currency == "" {
		a.Currency = "BRL"
	}
	if a.BillingInterval == "" {
		a.BillingInterval = IntervalMonth
	}
	return s.store.UpsertAddOn(ctx, tenantID, a)
}

// UpsertCoupon creates or updates a coupon in the active tenant.
func (s *Service) UpsertCoupon(ctx context.Context, c Coupon) (Coupon, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Coupon{}, err
	}
	if strings.TrimSpace(c.Code) == "" {
		return Coupon{}, fmt.Errorf("%w: coupon code is required", ErrInvalidInput)
	}
	if c.Kind != CouponPercent && c.Kind != CouponFixed {
		return Coupon{}, fmt.Errorf("%w: invalid coupon kind", ErrInvalidInput)
	}
	if c.Kind == CouponPercent && (c.PercentOff <= 0 || c.PercentOff > 100) {
		return Coupon{}, fmt.Errorf("%w: percent_off must be between 1 and 100", ErrInvalidInput)
	}
	if c.Kind == CouponFixed && c.AmountOffCents <= 0 {
		return Coupon{}, fmt.Errorf("%w: amount_off_cents must be > 0", ErrInvalidInput)
	}
	if c.ID == "" {
		c.ID = s.nextID("cpn")
	}
	if c.Duration == "" {
		c.Duration = CouponOnce
	}
	return s.store.UpsertCoupon(ctx, tenantID, c)
}

// --- Profiles & Payment Methods ---

// UpsertBillingProfile creates or updates a subject's fiscal billing profile.
func (s *Service) UpsertBillingProfile(ctx context.Context, p BillingProfile) (BillingProfile, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return BillingProfile{}, err
	}
	if err := p.Subject.Validate(); err != nil {
		return BillingProfile{}, err
	}
	if p.ID == "" {
		p.ID = s.nextID("prf")
	}
	return s.store.UpsertBillingProfile(ctx, tenantID, p)
}

// GetBillingProfile retrieves a subject's billing profile.
func (s *Service) GetBillingProfile(ctx context.Context, subject Subject) (BillingProfile, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return BillingProfile{}, err
	}
	if err := subject.Validate(); err != nil {
		return BillingProfile{}, err
	}
	return s.store.GetBillingProfile(ctx, tenantID, subject)
}

// AddPaymentMethod stores a PCI-safe tokenized payment method for a subject.
func (s *Service) AddPaymentMethod(ctx context.Context, pm PaymentMethod) (PaymentMethod, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return PaymentMethod{}, err
	}
	if err := pm.Subject.Validate(); err != nil {
		return PaymentMethod{}, err
	}
	if strings.TrimSpace(pm.ExternalID) == "" || strings.TrimSpace(pm.Kind) == "" {
		return PaymentMethod{}, fmt.Errorf("%w: external_id and kind are required", ErrInvalidInput)
	}
	if pm.ID == "" {
		pm.ID = s.nextID("pm")
	}
	return s.store.AddPaymentMethod(ctx, tenantID, pm)
}

// --- Subscriptions ---

// SubscribeRequest configures a new subscription.
type SubscribeRequest struct {
	Subject    Subject
	PlanID     string
	Gateway    string
	Quantity   int64
	AddOnIDs   []string
	CouponCode string
	SkipTrial  bool
	Metadata   map[string]string
}

// Subscribe enrolls a subject in a plan. Free Tier plans (PriceCents == 0) do not
// require a payment gateway. Plans with TrialDays enforce single-use trial prevention.
func (s *Service) Subscribe(ctx context.Context, req SubscribeRequest) (Subscription, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Subscription{}, err
	}
	if err := req.Subject.Validate(); err != nil {
		return Subscription{}, err
	}
	plan, err := s.store.GetPlan(ctx, tenantID, req.PlanID)
	if err != nil {
		return Subscription{}, err
	}
	if req.Quantity <= 0 {
		req.Quantity = 1
	}

	now := s.clock()

	// Validate coupon if provided.
	var coupon *Coupon
	if req.CouponCode != "" {
		c, err := s.validateCoupon(ctx, tenantID, req.CouponCode, now)
		if err != nil {
			return Subscription{}, err
		}
		coupon = &c
	}

	// Resolve add-on items.
	var items []SubscriptionItem
	for _, addOnID := range req.AddOnIDs {
		ao, err := s.store.GetAddOn(ctx, tenantID, addOnID)
		if err != nil {
			return Subscription{}, err
		}
		items = append(items, SubscriptionItem{
			AddOnID:        ao.ID,
			Quantity:       1,
			UnitPriceCents: ao.PriceCents,
		})
	}

	status := SubStatusActive
	var trialStart, trialEnd *time.Time
	periodEnd := AdvancePeriod(now, plan.BillingInterval, plan.BillingIntervalCount)
	quotaResetInterval := plan.QuotaResetInterval
	if quotaResetInterval == "" {
		quotaResetInterval = plan.BillingInterval
	}
	quotaEnd := AdvancePeriod(now, quotaResetInterval, 1)

	// Trial handling with anti-abuse tracking.
	if plan.TrialDays > 0 && !req.SkipTrial {
		used, err := s.store.HasUsedTrial(ctx, tenantID, req.Subject, plan.ID)
		if err != nil {
			return Subscription{}, err
		}
		if used {
			return Subscription{}, ErrTrialAlreadyUsed
		}
		status = SubStatusTrialing
		ts := now
		te := now.AddDate(0, 0, plan.TrialDays)
		trialStart = &ts
		trialEnd = &te
		periodEnd = te
		if err := s.store.MarkTrialUsed(ctx, tenantID, req.Subject, plan.ID); err != nil {
			return Subscription{}, err
		}
	}

	// Gateway integration (only when paid and gateway specified).
	var extID string
	if plan.PriceCents > 0 && req.Gateway != "" {
		gw, err := s.getGateway(req.Gateway)
		if err != nil {
			return Subscription{}, err
		}
		custID, err := s.ensureGatewayCustomer(ctx, tenantID, gw, req.Subject)
		if err != nil {
			return Subscription{}, err
		}
		amount := s.calculateSubscriptionAmount(plan, req.Quantity, items, coupon)
		gwRes, err := gw.CreateSubscription(ctx, GatewaySubRequest{
			CustomerID:  custID,
			PlanCode:    plan.Code,
			AmountCents: amount,
			Currency:    plan.Currency,
			Interval:    plan.BillingInterval,
			Quantity:    req.Quantity,
			TrialEnd:    trialEnd,
			CouponCode:  req.CouponCode,
			Metadata:    req.Metadata,
		})
		if err != nil {
			return Subscription{}, err
		}
		extID = gwRes.ExternalID
	}

	if coupon != nil {
		coupon.TimesRedeemed++
		_, _ = s.store.UpsertCoupon(ctx, tenantID, *coupon)
	}

	sub := Subscription{
		ID:                 s.nextID("sub"),
		TenantID:           tenantID,
		Subject:            req.Subject,
		PlanID:             plan.ID,
		Status:             status,
		Gateway:            req.Gateway,
		ExternalID:         extID,
		Quantity:           req.Quantity,
		Items:              items,
		CouponCode:         req.CouponCode,
		CurrentPeriodStart: now,
		CurrentPeriodEnd:   periodEnd,
		QuotaPeriodStart:   now,
		QuotaPeriodEnd:     quotaEnd,
		TrialStart:         trialStart,
		TrialEnd:           trialEnd,
		Metadata:           maps.Clone(req.Metadata),
		CreatedAt:          now,
		UpdatedAt:          now,
	}

	saved, err := s.store.SaveSubscription(ctx, tenantID, sub)
	if err != nil {
		return Subscription{}, err
	}

	s.recordAudit(ctx, tenantID, req.Subject, "subscription.created", "subscription", saved.ID, "", nil, map[string]any{
		"plan_id": saved.PlanID,
		"status":  saved.Status,
	})
	s.publish(ctx, EventSubscriptionCreated, saved)
	return saved, nil
}

// ExtendTrial extends an active trial subscription by extraDays.
func (s *Service) ExtendTrial(ctx context.Context, subscriptionID string, extraDays int, reason string) (Subscription, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Subscription{}, err
	}
	if extraDays <= 0 {
		return Subscription{}, fmt.Errorf("%w: extraDays must be > 0", ErrInvalidInput)
	}
	sub, err := s.store.GetSubscription(ctx, tenantID, subscriptionID)
	if err != nil {
		return Subscription{}, err
	}
	if sub.Status != SubStatusTrialing || sub.TrialEnd == nil {
		return Subscription{}, ErrSubscriptionInactive
	}
	oldEnd := *sub.TrialEnd
	newEnd := oldEnd.AddDate(0, 0, extraDays)
	sub.TrialEnd = &newEnd
	sub.CurrentPeriodEnd = newEnd
	sub.UpdatedAt = s.clock()

	saved, err := s.store.SaveSubscription(ctx, tenantID, sub)
	if err != nil {
		return Subscription{}, err
	}
	s.recordAudit(ctx, tenantID, sub.Subject, "subscription.trial_extended", "subscription", sub.ID, reason,
		map[string]any{"trial_end": oldEnd},
		map[string]any{"trial_end": newEnd},
	)
	s.publish(ctx, EventSubscriptionUpdated, saved)
	return saved, nil
}

// ChangePlanResult reports the updated subscription and the int64 proration delta in cents
// (positive means additional charge for upgrade, negative means credit for downgrade).
type ChangePlanResult struct {
	Subscription   Subscription `json:"subscription"`
	ProrationCents int64        `json:"proration_cents"`
	Invoice        *Invoice     `json:"invoice,omitempty"`
}

// ChangePlan upgrades or downgrades a subscription to newPlanID with exact int64 proration.
func (s *Service) ChangePlan(ctx context.Context, subscriptionID, newPlanID string, generateProrationInvoice bool) (ChangePlanResult, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return ChangePlanResult{}, err
	}
	sub, err := s.store.GetSubscription(ctx, tenantID, subscriptionID)
	if err != nil {
		return ChangePlanResult{}, err
	}
	oldPlan, err := s.store.GetPlan(ctx, tenantID, sub.PlanID)
	if err != nil {
		return ChangePlanResult{}, err
	}
	newPlan, err := s.store.GetPlan(ctx, tenantID, newPlanID)
	if err != nil {
		return ChangePlanResult{}, err
	}

	now := s.clock()
	prorationCents := calculateProrationCents(oldPlan.PriceCents, newPlan.PriceCents, sub.Quantity, sub.CurrentPeriodStart, sub.CurrentPeriodEnd, now)

	if sub.Gateway != "" && sub.ExternalID != "" {
		if gw, err := s.getGateway(sub.Gateway); err == nil {
			_ = gw.UpdateSubscription(ctx, sub.ExternalID, GatewaySubUpdate{
				PlanCode:    newPlan.Code,
				AmountCents: newPlan.PriceCents * sub.Quantity,
				Quantity:    sub.Quantity,
			})
		}
	}

	oldPlanID := sub.PlanID
	sub.PlanID = newPlan.ID
	if sub.Status == SubStatusTrialing && newPlan.PriceCents > 0 {
		sub.Status = SubStatusActive
	}
	sub.UpdatedAt = now
	saved, err := s.store.SaveSubscription(ctx, tenantID, sub)
	if err != nil {
		return ChangePlanResult{}, err
	}

	var inv *Invoice
	if generateProrationInvoice && prorationCents > 0 {
		created, err := s.createInvoiceInternal(ctx, tenantID, saved.Subject, saved.ID, saved.Gateway, newPlan.Currency, []InvoiceLine{
			{
				Description:    fmt.Sprintf("Proration: %s -> %s", oldPlan.Name, newPlan.Name),
				Quantity:       1,
				UnitPriceCents: prorationCents,
				TotalCents:     prorationCents,
				Kind:           LineProration,
			},
		}, 0, 0)
		if err != nil {
			return ChangePlanResult{}, err
		}
		inv = &created
	}

	s.recordAudit(ctx, tenantID, saved.Subject, "subscription.plan_changed", "subscription", saved.ID, "",
		map[string]any{"plan_id": oldPlanID},
		map[string]any{"plan_id": newPlan.ID, "proration_cents": prorationCents},
	)
	s.publish(ctx, EventSubscriptionUpdated, saved)

	return ChangePlanResult{
		Subscription:   saved,
		ProrationCents: prorationCents,
		Invoice:        inv,
	}, nil
}

// calculateProrationCents computes exact integer proration in cents using int64 arithmetic.
func calculateProrationCents(oldPrice, newPrice, qty int64, periodStart, periodEnd, now time.Time) int64 {
	if qty <= 0 {
		qty = 1
	}
	totalSecs := int64(periodEnd.Sub(periodStart).Seconds())
	if totalSecs <= 0 {
		return (newPrice - oldPrice) * qty
	}
	remSecs := int64(periodEnd.Sub(now).Seconds())
	if remSecs <= 0 {
		return 0
	}
	if remSecs > totalSecs {
		remSecs = totalSecs
	}
	diff := (newPrice - oldPrice) * qty
	return (diff * remSecs) / totalSecs
}

// UpdateQuantity updates the seat quantity of a subscription.
func (s *Service) UpdateQuantity(ctx context.Context, subscriptionID string, quantity int64) (Subscription, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Subscription{}, err
	}
	if quantity <= 0 {
		return Subscription{}, fmt.Errorf("%w: quantity must be > 0", ErrInvalidInput)
	}
	sub, err := s.store.GetSubscription(ctx, tenantID, subscriptionID)
	if err != nil {
		return Subscription{}, err
	}
	oldQty := sub.Quantity
	sub.Quantity = quantity
	sub.UpdatedAt = s.clock()

	if sub.Gateway != "" && sub.ExternalID != "" {
		if gw, err := s.getGateway(sub.Gateway); err == nil {
			_ = gw.UpdateSubscription(ctx, sub.ExternalID, GatewaySubUpdate{Quantity: quantity})
		}
	}

	saved, err := s.store.SaveSubscription(ctx, tenantID, sub)
	if err != nil {
		return Subscription{}, err
	}
	s.recordAudit(ctx, tenantID, sub.Subject, "subscription.quantity_updated", "subscription", sub.ID, "",
		map[string]any{"quantity": oldQty},
		map[string]any{"quantity": quantity},
	)
	s.publish(ctx, EventSubscriptionUpdated, saved)
	return saved, nil
}

// AddSubscriptionAddOn attaches an add-on to an existing subscription.
func (s *Service) AddSubscriptionAddOn(ctx context.Context, subscriptionID, addOnID string, quantity int64) (Subscription, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Subscription{}, err
	}
	if quantity <= 0 {
		quantity = 1
	}
	sub, err := s.store.GetSubscription(ctx, tenantID, subscriptionID)
	if err != nil {
		return Subscription{}, err
	}
	ao, err := s.store.GetAddOn(ctx, tenantID, addOnID)
	if err != nil {
		return Subscription{}, err
	}
	found := false
	for i := range sub.Items {
		if sub.Items[i].AddOnID == ao.ID {
			sub.Items[i].Quantity += quantity
			found = true
			break
		}
	}
	if !found {
		sub.Items = append(sub.Items, SubscriptionItem{
			AddOnID:        ao.ID,
			Quantity:       quantity,
			UnitPriceCents: ao.PriceCents,
		})
	}
	sub.UpdatedAt = s.clock()
	saved, err := s.store.SaveSubscription(ctx, tenantID, sub)
	if err != nil {
		return Subscription{}, err
	}
	s.recordAudit(ctx, tenantID, sub.Subject, "subscription.addon_added", "subscription", sub.ID, "", nil,
		map[string]any{"addon_id": ao.ID, "quantity": quantity},
	)
	s.publish(ctx, EventSubscriptionUpdated, saved)
	return saved, nil
}

// CancelSubscription cancels a subscription immediately or at the end of the current period.
func (s *Service) CancelSubscription(ctx context.Context, subscriptionID string, atPeriodEnd bool, reason string) (Subscription, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Subscription{}, err
	}
	sub, err := s.store.GetSubscription(ctx, tenantID, subscriptionID)
	if err != nil {
		return Subscription{}, err
	}
	now := s.clock()
	if sub.Gateway != "" && sub.ExternalID != "" {
		if gw, err := s.getGateway(sub.Gateway); err == nil {
			_ = gw.CancelSubscription(ctx, sub.ExternalID, atPeriodEnd)
		}
	}
	if atPeriodEnd {
		sub.CancelAtPeriodEnd = true
	} else {
		sub.Status = SubStatusCanceled
		sub.CanceledAt = &now
	}
	sub.UpdatedAt = now
	saved, err := s.store.SaveSubscription(ctx, tenantID, sub)
	if err != nil {
		return Subscription{}, err
	}
	s.recordAudit(ctx, tenantID, sub.Subject, "subscription.canceled", "subscription", sub.ID, reason, nil,
		map[string]any{"at_period_end": atPeriodEnd, "status": saved.Status},
	)
	s.publish(ctx, EventSubscriptionCanceled, saved)
	return saved, nil
}

// PauseSubscription pauses an active subscription.
func (s *Service) PauseSubscription(ctx context.Context, subscriptionID, reason string) (Subscription, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Subscription{}, err
	}
	sub, err := s.store.GetSubscription(ctx, tenantID, subscriptionID)
	if err != nil {
		return Subscription{}, err
	}
	sub.Status = SubStatusPaused
	sub.UpdatedAt = s.clock()
	saved, err := s.store.SaveSubscription(ctx, tenantID, sub)
	if err != nil {
		return Subscription{}, err
	}
	s.recordAudit(ctx, tenantID, sub.Subject, "subscription.paused", "subscription", sub.ID, reason, nil, map[string]any{"status": saved.Status})
	s.publish(ctx, EventSubscriptionUpdated, saved)
	return saved, nil
}

// ResumeSubscription resumes a paused or cancel-at-period-end subscription.
func (s *Service) ResumeSubscription(ctx context.Context, subscriptionID string) (Subscription, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Subscription{}, err
	}
	sub, err := s.store.GetSubscription(ctx, tenantID, subscriptionID)
	if err != nil {
		return Subscription{}, err
	}
	sub.Status = SubStatusActive
	sub.CancelAtPeriodEnd = false
	sub.UpdatedAt = s.clock()
	saved, err := s.store.SaveSubscription(ctx, tenantID, sub)
	if err != nil {
		return Subscription{}, err
	}
	s.recordAudit(ctx, tenantID, sub.Subject, "subscription.resumed", "subscription", sub.ID, "", nil, map[string]any{"status": saved.Status})
	s.publish(ctx, EventSubscriptionUpdated, saved)
	return saved, nil
}

// --- Invoices, One-Time Purchases & Refunds ---

// OneTimePurchaseRequest describes a one-time purchase.
type OneTimePurchaseRequest struct {
	Subject     Subject
	Description string
	AmountCents int64
	Currency    string
	Gateway     string
	CouponCode  string
}

// PurchaseOneTime creates an open invoice for a one-time purchase and invokes gateway checkout if configured.
func (s *Service) PurchaseOneTime(ctx context.Context, req OneTimePurchaseRequest) (Invoice, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Invoice{}, err
	}
	if err := req.Subject.Validate(); err != nil {
		return Invoice{}, err
	}
	if req.AmountCents <= 0 || strings.TrimSpace(req.Description) == "" {
		return Invoice{}, fmt.Errorf("%w: description and positive amount_cents are required", ErrInvalidInput)
	}
	if req.Currency == "" {
		req.Currency = "BRL"
	}

	var discountCents int64
	if req.CouponCode != "" {
		c, err := s.validateCoupon(ctx, tenantID, req.CouponCode, s.clock())
		if err != nil {
			return Invoice{}, err
		}
		discountCents = calculateDiscountCents(req.AmountCents, &c)
		c.TimesRedeemed++
		_, _ = s.store.UpsertCoupon(ctx, tenantID, c)
	}

	lines := []InvoiceLine{
		{
			Description:    req.Description,
			Quantity:       1,
			UnitPriceCents: req.AmountCents,
			TotalCents:     req.AmountCents,
			Kind:           LineOneTime,
		},
	}
	inv, err := s.createInvoiceInternal(ctx, tenantID, req.Subject, "", req.Gateway, req.Currency, lines, discountCents, 0)
	if err != nil {
		return Invoice{}, err
	}

	if req.Gateway != "" {
		gw, err := s.getGateway(req.Gateway)
		if err != nil {
			return Invoice{}, err
		}
		custID, err := s.ensureGatewayCustomer(ctx, tenantID, gw, req.Subject)
		if err != nil {
			return Invoice{}, err
		}
		chk, err := gw.CreateCheckout(ctx, CheckoutRequest{
			CustomerID:  custID,
			AmountCents: inv.TotalCents,
			Currency:    inv.Currency,
			Description: req.Description,
			InvoiceID:   inv.ID,
		})
		if err != nil {
			return Invoice{}, err
		}
		inv.ExternalID = chk.ExternalID
		inv.PaymentURL = chk.PaymentURL
		inv.PixPayload = chk.PixPayload
		inv.PixQRCode = chk.PixQRCode
		inv.BoletoLine = chk.BoletoLine
		inv, err = s.store.SaveInvoice(ctx, tenantID, inv)
		if err != nil {
			return Invoice{}, err
		}
	}
	return inv, nil
}

// GenerateInvoice builds and persists an invoice for a subscription's current cycle.
func (s *Service) GenerateInvoice(ctx context.Context, subscriptionID string) (Invoice, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Invoice{}, err
	}
	sub, err := s.store.GetSubscription(ctx, tenantID, subscriptionID)
	if err != nil {
		return Invoice{}, err
	}
	plan, err := s.store.GetPlan(ctx, tenantID, sub.PlanID)
	if err != nil {
		return Invoice{}, err
	}

	qty := sub.Quantity
	if qty <= 0 {
		qty = 1
	}
	lines := []InvoiceLine{
		{
			Description:    plan.Name,
			Quantity:       qty,
			UnitPriceCents: plan.PriceCents,
			TotalCents:     plan.PriceCents * qty,
			Kind:           LineSubscription,
		},
	}
	subtotal := plan.PriceCents * qty
	for _, item := range sub.Items {
		ao, err := s.store.GetAddOn(ctx, tenantID, item.AddOnID)
		desc := item.AddOnID
		if err == nil {
			desc = ao.Name
		}
		lineTotal := item.UnitPriceCents * item.Quantity
		subtotal += lineTotal
		lines = append(lines, InvoiceLine{
			Description:    desc,
			Quantity:       item.Quantity,
			UnitPriceCents: item.UnitPriceCents,
			TotalCents:     lineTotal,
			Kind:           LineAddOn,
		})
	}

	var discountCents int64
	if sub.CouponCode != "" {
		if c, err := s.store.GetCouponByCode(ctx, tenantID, sub.CouponCode); err == nil {
			discountCents = calculateDiscountCents(subtotal, &c)
		}
	}

	return s.createInvoiceInternal(ctx, tenantID, sub.Subject, sub.ID, sub.Gateway, plan.Currency, lines, discountCents, 0)
}

func (s *Service) createInvoiceInternal(ctx context.Context, tenantID string, subject Subject, subID, gateway, currency string, lines []InvoiceLine, discountCents, taxCents int64) (Invoice, error) {
	now := s.clock()
	num, err := s.store.NextInvoiceNumber(ctx, tenantID, now.Year())
	if err != nil {
		return Invoice{}, err
	}
	var subtotal int64
	for _, l := range lines {
		subtotal += l.TotalCents
	}
	if discountCents > subtotal {
		discountCents = subtotal
	}
	total := subtotal - discountCents + taxCents
	if total < 0 {
		total = 0
	}

	inv := Invoice{
		ID:             s.nextID("inv"),
		TenantID:       tenantID,
		Number:         num,
		Subject:        subject,
		SubscriptionID: subID,
		Gateway:        gateway,
		Status:         InvoiceOpen,
		Currency:       currency,
		SubtotalCents:  subtotal,
		DiscountCents:  discountCents,
		TaxCents:       taxCents,
		TotalCents:     total,
		Lines:          lines,
		DueAt:          now.AddDate(0, 0, 7),
		CreatedAt:      now,
	}
	saved, err := s.store.SaveInvoice(ctx, tenantID, inv)
	if err != nil {
		return Invoice{}, err
	}
	s.publish(ctx, EventInvoiceCreated, saved)
	return saved, nil
}

// MarkInvoicePaid marks an invoice as paid (idempotent if already paid), reactivates
// past-due subscriptions, and triggers CreditsGrantFunc for plan/add-on monthly credits.
func (s *Service) MarkInvoicePaid(ctx context.Context, invoiceID, externalPaymentID string) (Invoice, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Invoice{}, err
	}
	inv, err := s.store.GetInvoice(ctx, tenantID, invoiceID)
	if err != nil {
		return Invoice{}, err
	}
	// Idempotent: already paid.
	if inv.Status == InvoicePaid {
		return inv, nil
	}

	now := s.clock()
	inv.Status = InvoicePaid
	inv.PaidCents = inv.TotalCents
	inv.PaidAt = &now
	if externalPaymentID != "" {
		inv.ExternalID = externalPaymentID
	}

	saved, err := s.store.SaveInvoice(ctx, tenantID, inv)
	if err != nil {
		return Invoice{}, err
	}

	// Reactivate subscription & grant monthly credits if applicable.
	if saved.SubscriptionID != "" {
		if sub, err := s.store.GetSubscription(ctx, tenantID, saved.SubscriptionID); err == nil {
			if sub.Status == SubStatusPastDue || sub.Status == SubStatusTrialing || sub.Status == SubStatusIncomplete {
				sub.Status = SubStatusActive
				sub.GracePeriodEnd = nil
				sub.UpdatedAt = now
				_, _ = s.store.SaveSubscription(ctx, tenantID, sub)
			}
			if s.creditsGrant != nil {
				if plan, err := s.store.GetPlan(ctx, tenantID, sub.PlanID); err == nil {
					credits := plan.MonthlyCredits
					for _, item := range sub.Items {
						if ao, err := s.store.GetAddOn(ctx, tenantID, item.AddOnID); err == nil {
							credits += ao.MonthlyCredits * item.Quantity
						}
					}
					if credits > 0 {
						exp := sub.QuotaPeriodEnd
						_ = s.creditsGrant(ctx, sub.Subject, credits, &exp, "invoice_paid:"+saved.Number, "grant:"+saved.ID)
					}
				}
			}
		}
	}

	s.recordAudit(ctx, tenantID, saved.Subject, "invoice.paid", "invoice", saved.ID, "", nil,
		map[string]any{"paid_cents": saved.PaidCents, "external_id": saved.ExternalID},
	)
	s.publish(ctx, EventInvoicePaid, saved)
	return saved, nil
}

// MarkInvoiceFailed records a payment failure and places the related subscription
// into past_due with a GracePeriodEnd.
func (s *Service) MarkInvoiceFailed(ctx context.Context, invoiceID, reason string) (Invoice, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Invoice{}, err
	}
	inv, err := s.store.GetInvoice(ctx, tenantID, invoiceID)
	if err != nil {
		return Invoice{}, err
	}
	now := s.clock()
	if inv.SubscriptionID != "" {
		if sub, err := s.store.GetSubscription(ctx, tenantID, inv.SubscriptionID); err == nil {
			sub.Status = SubStatusPastDue
			if sub.GracePeriodEnd == nil {
				gp := now.Add(s.gracePeriod)
				sub.GracePeriodEnd = &gp
			}
			sub.UpdatedAt = now
			savedSub, _ := s.store.SaveSubscription(ctx, tenantID, sub)
			s.publish(ctx, EventSubscriptionPastDue, savedSub)
		}
	}
	s.recordAudit(ctx, tenantID, inv.Subject, "payment.failed", "invoice", inv.ID, reason, nil, nil)
	s.publish(ctx, EventPaymentFailed, map[string]any{"invoice_id": inv.ID, "reason": reason})
	return inv, nil
}

// RefundInvoice issues a full or partial refund against a paid invoice and generates a CreditNote.
func (s *Service) RefundInvoice(ctx context.Context, invoiceID string, amountCents int64, reason string) (Refund, CreditNote, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Refund{}, CreditNote{}, err
	}
	if amountCents <= 0 {
		return Refund{}, CreditNote{}, fmt.Errorf("%w: refund amount must be > 0", ErrInvalidInput)
	}
	inv, err := s.store.GetInvoice(ctx, tenantID, invoiceID)
	if err != nil {
		return Refund{}, CreditNote{}, err
	}
	if inv.RefundedCents+amountCents > inv.PaidCents {
		return Refund{}, CreditNote{}, ErrRefundExceedsPaid
	}

	var extRefID string
	if inv.Gateway != "" && inv.ExternalID != "" {
		if gw, err := s.getGateway(inv.Gateway); err == nil {
			extRefID, err = gw.RefundPayment(ctx, inv.ExternalID, amountCents, reason)
			if err != nil {
				return Refund{}, CreditNote{}, err
			}
		}
	}

	now := s.clock()
	inv.RefundedCents += amountCents
	if inv.RefundedCents >= inv.PaidCents {
		inv.Status = InvoiceRefunded
	} else {
		inv.Status = InvoicePartiallyRefunded
	}
	if _, err := s.store.SaveInvoice(ctx, tenantID, inv); err != nil {
		return Refund{}, CreditNote{}, err
	}

	ref, err := s.store.SaveRefund(ctx, tenantID, Refund{
		ID:          s.nextID("ref"),
		TenantID:    tenantID,
		InvoiceID:   inv.ID,
		ExternalID:  extRefID,
		AmountCents: amountCents,
		Reason:      reason,
		CreatedAt:   now,
	})
	if err != nil {
		return Refund{}, CreditNote{}, err
	}

	cnNum, err := s.store.NextCreditNoteNumber(ctx, tenantID, now.Year())
	if err != nil {
		return Refund{}, CreditNote{}, err
	}
	cn, err := s.store.SaveCreditNote(ctx, tenantID, CreditNote{
		ID:          s.nextID("cn"),
		TenantID:    tenantID,
		InvoiceID:   inv.ID,
		Number:      cnNum,
		AmountCents: amountCents,
		Reason:      reason,
		CreatedAt:   now,
	})
	if err != nil {
		return Refund{}, CreditNote{}, err
	}

	s.recordAudit(ctx, tenantID, inv.Subject, "invoice.refunded", "invoice", inv.ID, reason, nil,
		map[string]any{"refund_id": ref.ID, "amount_cents": amountCents, "credit_note": cn.Number},
	)
	s.publish(ctx, EventRefundCreated, ref)
	return ref, cn, nil
}

// --- Grants & Overrides ---

// GrantAllowance awards a free/promotional quota grant to a subject.
func (s *Service) GrantAllowance(ctx context.Context, g AllowanceGrant) (AllowanceGrant, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return AllowanceGrant{}, err
	}
	if err := g.Subject.Validate(); err != nil {
		return AllowanceGrant{}, err
	}
	if strings.TrimSpace(g.Metric) == "" || g.Amount <= 0 {
		return AllowanceGrant{}, fmt.Errorf("%w: metric and positive amount are required", ErrInvalidInput)
	}
	if g.ID == "" {
		g.ID = s.nextID("grt")
	}
	g.Remaining = g.Amount
	g.CreatedAt = s.clock()
	saved, err := s.store.SaveGrant(ctx, tenantID, g)
	if err != nil {
		return AllowanceGrant{}, err
	}
	s.recordAudit(ctx, tenantID, g.Subject, "grant.created", "grant", saved.ID, g.Reason, nil,
		map[string]any{"metric": g.Metric, "amount": g.Amount},
	)
	return saved, nil
}

// SetOverride attaches an entitlement override (feature flag or quota delta) to a subject.
func (s *Service) SetOverride(ctx context.Context, subject Subject, ov EntitlementOverride) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	if err := subject.Validate(); err != nil {
		return err
	}
	if err := s.store.SaveOverride(ctx, tenantID, subject, ov); err != nil {
		return err
	}
	s.recordAudit(ctx, tenantID, subject, "entitlement.override", "subject", subject.Key(), ov.Reason, nil,
		map[string]any{"feature": ov.Feature, "metric": ov.Metric, "limit_delta": ov.LimitDelta},
	)
	return nil
}

// --- Entitlements & Quotas ---

// HasFeature reports whether subject currently has access to feature.
func (s *Service) HasFeature(ctx context.Context, subject Subject, feature string) (bool, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return false, err
	}
	if err := subject.Validate(); err != nil {
		return false, err
	}
	now := s.clock()

	// Check overrides first (latest non-expired override wins).
	overrides, err := s.store.ListOverrides(ctx, tenantID, subject)
	if err != nil {
		return false, err
	}
	for i := len(overrides) - 1; i >= 0; i-- {
		ov := overrides[i]
		if ov.Feature == feature && ov.Enabled != nil {
			if ov.ExpiresAt == nil || ov.ExpiresAt.After(now) {
				return *ov.Enabled, nil
			}
		}
	}

	sub, err := s.store.GetActiveSubscription(ctx, tenantID, subject)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return false, nil
		}
		return false, err
	}
	if !s.isSubscriptionEntitled(sub, now) {
		return false, nil
	}

	plan, err := s.store.GetPlan(ctx, tenantID, sub.PlanID)
	if err != nil {
		return false, err
	}
	if plan.Features[feature] {
		return true, nil
	}
	for _, item := range sub.Items {
		if ao, err := s.store.GetAddOn(ctx, tenantID, item.AddOnID); err == nil {
			if ao.Features[feature] {
				return true, nil
			}
		}
	}
	return false, nil
}

// GetLimit returns the effective quota limit for subject and metric (-1 means unlimited).
func (s *Service) GetLimit(ctx context.Context, subject Subject, metric string) (int64, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return 0, err
	}
	if err := subject.Validate(); err != nil {
		return 0, err
	}
	limit, _, _, err := s.resolveQuotaRule(ctx, tenantID, subject, metric, s.clock())
	return limit, err
}

// CheckQuota returns the current QuotaStatus for subject and metric.
func (s *Service) CheckQuota(ctx context.Context, subject Subject, metric string) (QuotaStatus, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return QuotaStatus{}, err
	}
	if err := subject.Validate(); err != nil {
		return QuotaStatus{}, err
	}
	now := s.clock()
	limit, rule, sub, err := s.resolveQuotaRule(ctx, tenantID, subject, metric, now)
	if err != nil {
		return QuotaStatus{}, err
	}

	var used int64
	var resetAt time.Time
	if sub != nil {
		used, err = s.store.SumUsageInPeriod(ctx, tenantID, subject, metric, sub.QuotaPeriodStart, sub.QuotaPeriodEnd)
		if err != nil {
			return QuotaStatus{}, err
		}
		resetAt = sub.QuotaPeriodEnd
	}

	grantRem, err := s.sumActiveGrants(ctx, tenantID, subject, metric, now)
	if err != nil {
		return QuotaStatus{}, err
	}

	var remaining int64
	if limit < 0 {
		remaining = -1
	} else {
		remaining = max(0, limit-used)
	}

	return QuotaStatus{
		Metric:         metric,
		Limit:          limit,
		Used:           used,
		Remaining:      remaining,
		GrantRemaining: grantRem,
		Policy:         rule.Policy,
		ResetAt:        resetAt,
	}, nil
}

// ConsumeQuota consumes quota in deterministic order:
// 1) Free allowance grants (FIFO by earliest expiration)
// 2) Plan/add-on/override quota
// 3) CreditsDebitFunc (if configured and CreditsPerUnit > 0)
// 4) Policy handling: QuotaOverage, QuotaSoftCap, or QuotaHardCap (ErrQuotaExceeded)
func (s *Service) ConsumeQuota(ctx context.Context, subject Subject, req ConsumeRequest) (ConsumeResult, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return ConsumeResult{}, err
	}
	if err := subject.Validate(); err != nil {
		return ConsumeResult{}, err
	}
	if strings.TrimSpace(req.Metric) == "" || req.Quantity <= 0 {
		return ConsumeResult{}, fmt.Errorf("%w: metric and positive quantity are required", ErrInvalidInput)
	}

	s.opMu.Lock()
	defer s.opMu.Unlock()

	now := s.clock()
	limit, rule, sub, err := s.resolveQuotaRule(ctx, tenantID, subject, req.Metric, now)
	if err != nil {
		return ConsumeResult{}, err
	}

	// Calculate available plan quota.
	var usedInPeriod int64
	var subID string
	if sub != nil {
		subID = sub.ID
		usedInPeriod, err = s.store.SumUsageInPeriod(ctx, tenantID, subject, req.Metric, sub.QuotaPeriodStart, sub.QuotaPeriodEnd)
		if err != nil {
			return ConsumeResult{}, err
		}
	}

	// Inspect active grants (already sorted by earliest expiration first).
	grants, err := s.store.ListGrants(ctx, tenantID, subject, req.Metric)
	if err != nil {
		return ConsumeResult{}, err
	}
	var activeGrants []AllowanceGrant
	var totalGrantRem int64
	for _, g := range grants {
		if g.Remaining <= 0 {
			continue
		}
		if g.ExpiresAt != nil && !g.ExpiresAt.After(now) {
			continue
		}
		activeGrants = append(activeGrants, g)
		totalGrantRem += g.Remaining
	}

	// Dry-run allocation before mutating grants or calling CreditsDebitFunc.
	need := req.Quantity
	fromGrants := min(need, totalGrantRem)
	need -= fromGrants

	var fromPlan int64
	if need > 0 {
		if limit < 0 {
			fromPlan = need
			need = 0
		} else {
			planAvail := max(0, limit-usedInPeriod)
			fromPlan = min(need, planAvail)
			need -= fromPlan
		}
	}

	var creditsCharged int64
	var overageUnits int64
	var overageCents int64
	var softExceeded bool

	if need > 0 {
		// Step 3: Credits fallback.
		if s.creditsDebit != nil && req.CreditsPerUnit > 0 {
			creditsNeeded := need * req.CreditsPerUnit
			if err := s.creditsDebit(ctx, subject, creditsNeeded, "quota:"+req.Metric, req.IdempotencyKey); err == nil {
				creditsCharged = creditsNeeded
				need = 0
			}
		}
	}

	if need > 0 {
		switch rule.Policy {
		case QuotaOverage:
			overageUnits = need
			overageCents = need * rule.OverageUnitCents
			need = 0
		case QuotaSoftCap:
			softExceeded = true
			need = 0
		default: // QuotaHardCap
			s.publish(ctx, EventQuotaExceeded, map[string]any{
				"subject":  subject,
				"metric":   req.Metric,
				"quantity": req.Quantity,
			})
			return ConsumeResult{}, ErrQuotaExceeded
		}
	}

	// Commit grant deductions FIFO by expiration.
	remToDeduct := fromGrants
	for _, g := range activeGrants {
		if remToDeduct <= 0 {
			break
		}
		take := min(remToDeduct, g.Remaining)
		g.Remaining -= take
		remToDeduct -= take
		if _, err := s.store.SaveGrant(ctx, tenantID, g); err != nil {
			return ConsumeResult{}, err
		}
	}

	// Record usage with both Subject (payer) and ActorID (consumer).
	// Quantity recorded against plan period excludes grant-covered units so grants
	// do not eat into plan allowance.
	rec := UsageRecord{
		ID:             s.nextID("usg"),
		TenantID:       tenantID,
		Subject:        subject,
		ActorID:        s.actorID(ctx),
		SubscriptionID: subID,
		Metric:         req.Metric,
		Quantity:       req.Quantity - fromGrants,
		CreditsCharged: creditsCharged,
		UnitCostCents:  rule.OverageUnitCents,
		ResourceType:   req.ResourceType,
		ResourceID:     req.ResourceID,
		IdempotencyKey: req.IdempotencyKey,
		Metadata:       maps.Clone(req.Metadata),
		OccurredAt:     now,
	}
	// If fully covered by grants, still log total quantity in metadata and record quantity=0 for plan meter,
	// or if caller inspects Record, keep Quantity as actual consumed units when not interfering with plan.
	// To keep UsageLog accurate while not double-counting grants against plan limit, we store full Quantity
	// only for non-grant units OR store full Quantity when grants are 0.
	// Even better: store actual req.Quantity in UsageRecord when no grants were used, and when grants were used,
	// store req.Quantity - fromGrants so SumUsageInPeriod tracks plan consumption accurately.
	savedRec, _, err := s.store.SaveUsage(ctx, tenantID, rec)
	if err != nil {
		return ConsumeResult{}, err
	}

	if softExceeded {
		s.publish(ctx, EventQuotaSoftExceeded, savedRec)
	}
	s.publish(ctx, EventUsageRecorded, savedRec)

	return ConsumeResult{
		Record:         savedRec,
		FromGrants:     fromGrants,
		FromPlan:       fromPlan,
		CreditsCharged: creditsCharged,
		OverageUnits:   overageUnits,
		OverageCents:   overageCents,
		SoftExceeded:   softExceeded,
	}, nil
}

// --- Usage, Audit & Overview ---

// ListUsage lists usage records matching filter.
func (s *Service) ListUsage(ctx context.Context, filter UsageFilter) ([]UsageRecord, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListUsage(ctx, tenantID, filter)
}

// SummarizeUsage aggregates usage records grouped by "day", "month", "actor", or "metric".
func (s *Service) SummarizeUsage(ctx context.Context, filter UsageFilter, groupBy string) ([]UsageSummaryBucket, error) {
	records, err := s.ListUsage(ctx, filter)
	if err != nil {
		return nil, err
	}
	buckets := make(map[string]*UsageSummaryBucket)
	for _, r := range records {
		var key string
		switch groupBy {
		case "day":
			key = r.OccurredAt.UTC().Format("2006-01-02")
		case "month":
			key = r.OccurredAt.UTC().Format("2006-01")
		case "actor":
			key = r.ActorID
			if key == "" {
				key = "system"
			}
		case "metric":
			key = r.Metric
		default:
			return nil, fmt.Errorf("%w: unsupported groupBy %q", ErrInvalidInput, groupBy)
		}
		b, ok := buckets[key]
		if !ok {
			b = &UsageSummaryBucket{Key: key}
			buckets[key] = b
		}
		b.TotalQuantity += r.Quantity
		b.TotalCredits += r.CreditsCharged
		b.TotalCostCents += r.Quantity * r.UnitCostCents
		b.Count++
	}
	out := make([]UsageSummaryBucket, 0, len(buckets))
	for _, b := range buckets {
		out = append(out, *b)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out, nil
}

// ListAuditLogs lists financial audit entries for the active tenant (optionally filtered by subject).
func (s *Service) ListAuditLogs(ctx context.Context, subject *Subject) ([]AuditEntry, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListAudits(ctx, tenantID, subject)
}

// GetBillingOverview returns a consolidated snapshot of a subject's subscription, quotas, features, and invoices.
func (s *Service) GetBillingOverview(ctx context.Context, subject Subject) (BillingOverview, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return BillingOverview{}, err
	}
	if err := subject.Validate(); err != nil {
		return BillingOverview{}, err
	}
	now := s.clock()
	ov := BillingOverview{
		Subject:  subject,
		Quotas:   make(map[string]QuotaStatus),
		Features: make(map[string]bool),
	}

	sub, err := s.store.GetActiveSubscription(ctx, tenantID, subject)
	if err == nil {
		ov.Subscription = &sub
		ov.InGracePeriod = sub.Status == SubStatusPastDue && sub.GracePeriodEnd != nil && sub.GracePeriodEnd.After(now)
		if plan, err := s.store.GetPlan(ctx, tenantID, sub.PlanID); err == nil {
			ov.Plan = &plan
			for feat := range plan.Features {
				if ok, _ := s.HasFeature(ctx, subject, feat); ok {
					ov.Features[feat] = true
				}
			}
			for metric := range plan.Quotas {
				if qs, err := s.CheckQuota(ctx, subject, metric); err == nil {
					ov.Quotas[metric] = qs
				}
			}
			var coupon *Coupon
			if sub.CouponCode != "" {
				if c, err := s.store.GetCouponByCode(ctx, tenantID, sub.CouponCode); err == nil {
					coupon = &c
				}
			}
			ov.NextInvoicePreviewCents = s.calculateSubscriptionAmount(plan, sub.Quantity, sub.Items, coupon)
		}
	}

	invs, err := s.store.ListInvoices(ctx, tenantID, &subject)
	if err == nil {
		if len(invs) > 10 {
			invs = invs[:10]
		}
		ov.RecentInvoices = invs
	}
	return ov, nil
}

// --- Scheduler Hooks ---

// ProcessTrialExpirations transitions expired trials according to each plan's TrialEndBehavior.
func (s *Service) ProcessTrialExpirations(ctx context.Context) (int, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return 0, err
	}
	subs, err := s.store.ListSubscriptions(ctx, tenantID)
	if err != nil {
		return 0, err
	}
	now := s.clock()
	processed := 0
	for _, sub := range subs {
		if sub.Status != SubStatusTrialing || sub.TrialEnd == nil || sub.TrialEnd.After(now) {
			continue
		}
		plan, err := s.store.GetPlan(ctx, tenantID, sub.PlanID)
		if err != nil {
			continue
		}
		switch plan.TrialEndBehavior {
		case TrialEndDowngradeFree:
			freePlan, err := s.findFreePlan(ctx, tenantID)
			if err == nil {
				sub.PlanID = freePlan.ID
				sub.Status = SubStatusActive
				sub.TrialEnd = nil
			} else {
				sub.Status = SubStatusExpired
			}
		case TrialEndCharge:
			sub.Status = SubStatusActive
			sub.CurrentPeriodStart = now
			sub.CurrentPeriodEnd = AdvancePeriod(now, plan.BillingInterval, plan.BillingIntervalCount)
			_, _ = s.GenerateInvoice(ctx, sub.ID)
		default: // TrialEndExpire
			sub.Status = SubStatusExpired
		}
		sub.UpdatedAt = now
		saved, _ := s.store.SaveSubscription(ctx, tenantID, sub)
		s.publish(ctx, EventSubscriptionUpdated, saved)
		processed++
	}
	return processed, nil
}

// ProcessDunning expires past-due subscriptions whose GracePeriodEnd has elapsed.
func (s *Service) ProcessDunning(ctx context.Context) (int, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return 0, err
	}
	subs, err := s.store.ListSubscriptions(ctx, tenantID)
	if err != nil {
		return 0, err
	}
	now := s.clock()
	processed := 0
	for _, sub := range subs {
		if sub.Status != SubStatusPastDue || sub.GracePeriodEnd == nil || sub.GracePeriodEnd.After(now) {
			continue
		}
		sub.Status = SubStatusExpired
		sub.UpdatedAt = now
		saved, _ := s.store.SaveSubscription(ctx, tenantID, sub)
		s.publish(ctx, EventSubscriptionCanceled, saved)
		processed++
	}
	return processed, nil
}

// ResetQuotaCycles advances QuotaPeriodStart/QuotaPeriodEnd for active subscriptions
// whose quota cycle has ended (e.g., monthly quota reset on an annual plan).
func (s *Service) ResetQuotaCycles(ctx context.Context) (int, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return 0, err
	}
	subs, err := s.store.ListSubscriptions(ctx, tenantID)
	if err != nil {
		return 0, err
	}
	now := s.clock()
	processed := 0
	for _, sub := range subs {
		if sub.Status != SubStatusActive && sub.Status != SubStatusTrialing {
			continue
		}
		if sub.QuotaPeriodEnd.After(now) {
			continue
		}
		plan, err := s.store.GetPlan(ctx, tenantID, sub.PlanID)
		if err != nil {
			continue
		}
		resetInt := plan.QuotaResetInterval
		if resetInt == "" {
			resetInt = plan.BillingInterval
		}
		sub.QuotaPeriodStart = now
		sub.QuotaPeriodEnd = AdvancePeriod(now, resetInt, 1)
		sub.UpdatedAt = now
		_, _ = s.store.SaveSubscription(ctx, tenantID, sub)
		processed++
	}
	return processed, nil
}

// --- HTTP Middlewares ---

// SubjectExtractor extracts the billable Subject from an HTTP request.
type SubjectExtractor func(r *http.Request) (Subject, error)

// RequireActiveSubscription returns an HTTP middleware that responds with 402 Payment Required
// if the extracted subject does not have an active/entitled subscription.
func (s *Service) RequireActiveSubscription(extractor SubjectExtractor) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tenantID, err := tenant.Require(r.Context())
			if err != nil {
				http.Error(w, "missing tenant", http.StatusUnauthorized)
				return
			}
			subject, err := extractor(r)
			if err != nil || subject.Validate() != nil {
				http.Error(w, "invalid billing subject", http.StatusBadRequest)
				return
			}
			sub, err := s.store.GetActiveSubscription(r.Context(), tenantID, subject)
			if err != nil || !s.isSubscriptionEntitled(sub, s.clock()) {
				http.Error(w, "active subscription required", http.StatusPaymentRequired)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireFeature returns an HTTP middleware that responds with 403 Forbidden
// if the extracted subject does not have access to feature.
func (s *Service) RequireFeature(extractor SubjectExtractor, feature string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, err := tenant.Require(r.Context()); err != nil {
				http.Error(w, "missing tenant", http.StatusUnauthorized)
				return
			}
			subject, err := extractor(r)
			if err != nil || subject.Validate() != nil {
				http.Error(w, "invalid billing subject", http.StatusBadRequest)
				return
			}
			ok, err := s.HasFeature(r.Context(), subject, feature)
			if err != nil || !ok {
				http.Error(w, "feature not available on current plan", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// --- Internal Helpers ---

func (s *Service) isSubscriptionEntitled(sub Subscription, now time.Time) bool {
	switch sub.Status {
	case SubStatusActive:
		return true
	case SubStatusTrialing:
		return sub.TrialEnd == nil || sub.TrialEnd.After(now)
	case SubStatusPastDue:
		return sub.GracePeriodEnd != nil && sub.GracePeriodEnd.After(now)
	default:
		return false
	}
}

func (s *Service) resolveQuotaRule(ctx context.Context, tenantID string, subject Subject, metric string, now time.Time) (int64, QuotaRule, *Subscription, error) {
	rule := QuotaRule{Metric: metric, Policy: QuotaHardCap}
	var limit int64
	var subPtr *Subscription

	sub, err := s.store.GetActiveSubscription(ctx, tenantID, subject)
	if err == nil && s.isSubscriptionEntitled(sub, now) {
		subPtr = &sub
		plan, err := s.store.GetPlan(ctx, tenantID, sub.PlanID)
		if err != nil {
			return 0, rule, nil, err
		}
		if r, ok := plan.Quotas[metric]; ok {
			rule = r
			limit = r.Limit
		}
		// Apply trial-specific quotas if trialing.
		if sub.Status == SubStatusTrialing && plan.TrialQuotas != nil {
			if tl, ok := plan.TrialQuotas[metric]; ok {
				limit = tl
			}
		}
		// Add add-on quota deltas.
		if limit >= 0 {
			for _, item := range sub.Items {
				if ao, err := s.store.GetAddOn(ctx, tenantID, item.AddOnID); err == nil {
					if delta, ok := ao.QuotaDeltas[metric]; ok {
						limit += delta * item.Quantity
					}
				}
			}
		}
	}

	// Apply non-expired overrides.
	overrides, err := s.store.ListOverrides(ctx, tenantID, subject)
	if err != nil {
		return 0, rule, subPtr, err
	}
	for _, ov := range overrides {
		if ov.Metric == metric && ov.LimitDelta != 0 {
			if ov.ExpiresAt == nil || ov.ExpiresAt.After(now) {
				if limit >= 0 {
					limit += ov.LimitDelta
				}
			}
		}
	}
	return limit, rule, subPtr, nil
}

func (s *Service) sumActiveGrants(ctx context.Context, tenantID string, subject Subject, metric string, now time.Time) (int64, error) {
	grants, err := s.store.ListGrants(ctx, tenantID, subject, metric)
	if err != nil {
		return 0, err
	}
	var total int64
	for _, g := range grants {
		if g.Remaining <= 0 {
			continue
		}
		if g.ExpiresAt != nil && !g.ExpiresAt.After(now) {
			continue
		}
		total += g.Remaining
	}
	return total, nil
}

func (s *Service) validateCoupon(ctx context.Context, tenantID, code string, now time.Time) (Coupon, error) {
	c, err := s.store.GetCouponByCode(ctx, tenantID, code)
	if err != nil || !c.Active {
		return Coupon{}, ErrCouponInvalid
	}
	if c.ExpiresAt != nil && !c.ExpiresAt.After(now) {
		return Coupon{}, ErrCouponExpired
	}
	if c.MaxRedemptions > 0 && c.TimesRedeemed >= c.MaxRedemptions {
		return Coupon{}, ErrCouponLimitReached
	}
	return c, nil
}

func calculateDiscountCents(subtotal int64, c *Coupon) int64 {
	if c == nil || subtotal <= 0 {
		return 0
	}
	switch c.Kind {
	case CouponPercent:
		return (subtotal * int64(c.PercentOff)) / 100
	case CouponFixed:
		if c.AmountOffCents > subtotal {
			return subtotal
		}
		return c.AmountOffCents
	default:
		return 0
	}
}

func (s *Service) calculateSubscriptionAmount(plan Plan, qty int64, items []SubscriptionItem, c *Coupon) int64 {
	if qty <= 0 {
		qty = 1
	}
	subtotal := plan.PriceCents * qty
	for _, it := range items {
		subtotal += it.UnitPriceCents * it.Quantity
	}
	discount := calculateDiscountCents(subtotal, c)
	if discount > subtotal {
		return 0
	}
	return subtotal - discount
}

func (s *Service) ensureGatewayCustomer(ctx context.Context, tenantID string, gw Gateway, subject Subject) (string, error) {
	prof, err := s.store.GetBillingProfile(ctx, tenantID, subject)
	if err != nil {
		if !errors.Is(err, ErrNotFound) {
			return "", err
		}
		prof = BillingProfile{
			ID:                 s.nextID("prf"),
			TenantID:           tenantID,
			Subject:            subject,
			Name:               subject.Key(),
			GatewayCustomerIDs: make(map[string]string),
		}
	}
	if prof.GatewayCustomerIDs == nil {
		prof.GatewayCustomerIDs = make(map[string]string)
	}
	if cid, ok := prof.GatewayCustomerIDs[gw.Name()]; ok && cid != "" {
		return cid, nil
	}
	cid, err := gw.EnsureCustomer(ctx, prof)
	if err != nil {
		return "", err
	}
	prof.GatewayCustomerIDs[gw.Name()] = cid
	_, _ = s.store.UpsertBillingProfile(ctx, tenantID, prof)
	return cid, nil
}

func (s *Service) findFreePlan(ctx context.Context, tenantID string) (Plan, error) {
	plans, err := s.store.ListPlans(ctx, tenantID)
	if err != nil {
		return Plan{}, err
	}
	for _, p := range plans {
		if p.Active && p.PriceCents == 0 {
			return p, nil
		}
	}
	return Plan{}, ErrNotFound
}
