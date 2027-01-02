package billing

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sort"
	"sync"
	"time"
)

// Store defines the persistence contract for the billing service.
// All implementations must isolate records strictly by tenantID.
type Store interface {
	// Catalog
	UpsertPlan(ctx context.Context, tenantID string, p Plan) (Plan, error)
	GetPlan(ctx context.Context, tenantID, id string) (Plan, error)
	GetPlanByCode(ctx context.Context, tenantID, code string) (Plan, error)
	ListPlans(ctx context.Context, tenantID string) ([]Plan, error)
	UpsertAddOn(ctx context.Context, tenantID string, a AddOn) (AddOn, error)
	GetAddOn(ctx context.Context, tenantID, id string) (AddOn, error)
	UpsertCoupon(ctx context.Context, tenantID string, c Coupon) (Coupon, error)
	GetCouponByCode(ctx context.Context, tenantID, code string) (Coupon, error)

	// Profiles & Payment Methods
	UpsertBillingProfile(ctx context.Context, tenantID string, p BillingProfile) (BillingProfile, error)
	GetBillingProfile(ctx context.Context, tenantID string, subject Subject) (BillingProfile, error)
	AddPaymentMethod(ctx context.Context, tenantID string, pm PaymentMethod) (PaymentMethod, error)
	ListPaymentMethods(ctx context.Context, tenantID string, subject Subject) ([]PaymentMethod, error)

	// Subscriptions & Trial tracking
	SaveSubscription(ctx context.Context, tenantID string, sub Subscription) (Subscription, error)
	GetSubscription(ctx context.Context, tenantID, id string) (Subscription, error)
	GetActiveSubscription(ctx context.Context, tenantID string, subject Subject) (Subscription, error)
	ListSubscriptions(ctx context.Context, tenantID string) ([]Subscription, error)
	HasUsedTrial(ctx context.Context, tenantID string, subject Subject, planID string) (bool, error)
	MarkTrialUsed(ctx context.Context, tenantID string, subject Subject, planID string) error

	// Grants & Overrides
	SaveGrant(ctx context.Context, tenantID string, g AllowanceGrant) (AllowanceGrant, error)
	ListGrants(ctx context.Context, tenantID string, subject Subject, metric string) ([]AllowanceGrant, error)
	SaveOverride(ctx context.Context, tenantID string, subject Subject, ov EntitlementOverride) error
	ListOverrides(ctx context.Context, tenantID string, subject Subject) ([]EntitlementOverride, error)

	// Invoices, Refunds & Credit Notes
	NextInvoiceNumber(ctx context.Context, tenantID string, year int) (string, error)
	NextCreditNoteNumber(ctx context.Context, tenantID string, year int) (string, error)
	SaveInvoice(ctx context.Context, tenantID string, inv Invoice) (Invoice, error)
	GetInvoice(ctx context.Context, tenantID, id string) (Invoice, error)
	GetInvoiceByExternalID(ctx context.Context, tenantID, externalID string) (Invoice, error)
	ListInvoices(ctx context.Context, tenantID string, subject *Subject) ([]Invoice, error)
	SaveRefund(ctx context.Context, tenantID string, r Refund) (Refund, error)
	SaveCreditNote(ctx context.Context, tenantID string, cn CreditNote) (CreditNote, error)

	// Usage & Audit
	SaveUsage(ctx context.Context, tenantID string, u UsageRecord) (UsageRecord, bool, error)
	ListUsage(ctx context.Context, tenantID string, f UsageFilter) ([]UsageRecord, error)
	SumUsageInPeriod(ctx context.Context, tenantID string, subject Subject, metric string, start, end time.Time) (int64, error)
	SaveAudit(ctx context.Context, tenantID string, a AuditEntry) (AuditEntry, error)
	ListAudits(ctx context.Context, tenantID string, subject *Subject) ([]AuditEntry, error)
}

type tenantData struct {
	plans            map[string]Plan
	addons           map[string]AddOn
	coupons          map[string]Coupon
	profiles         map[string]BillingProfile
	paymentMethods   map[string][]PaymentMethod
	subscriptions    map[string]Subscription
	trialUsed        map[string]bool // subjectKey + "|" + planID
	grants           map[string]AllowanceGrant
	overrides        map[string][]EntitlementOverride
	invoices         map[string]Invoice
	invoiceByExt     map[string]string
	invoiceSeq       map[int]int64
	creditNoteSeq    map[int]int64
	refunds          map[string]Refund
	creditNotes      map[string]CreditNote
	usage            []UsageRecord
	usageByIdemKey   map[string]UsageRecord
	audits           []AuditEntry
}

func newTenantData() *tenantData {
	return &tenantData{
		plans:          make(map[string]Plan),
		addons:         make(map[string]AddOn),
		coupons:        make(map[string]Coupon),
		profiles:       make(map[string]BillingProfile),
		paymentMethods: make(map[string][]PaymentMethod),
		subscriptions:  make(map[string]Subscription),
		trialUsed:      make(map[string]bool),
		grants:         make(map[string]AllowanceGrant),
		overrides:      make(map[string][]EntitlementOverride),
		invoices:       make(map[string]Invoice),
		invoiceByExt:   make(map[string]string),
		invoiceSeq:     make(map[int]int64),
		creditNoteSeq:  make(map[int]int64),
		refunds:        make(map[string]Refund),
		creditNotes:    make(map[string]CreditNote),
		usageByIdemKey: make(map[string]UsageRecord),
	}
}

// MemoryStore is a thread-safe, tenant-isolated in-memory Store implementation.
type MemoryStore struct {
	mu      sync.RWMutex
	tenants map[string]*tenantData
}

// NewMemoryStore creates a new empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		tenants: make(map[string]*tenantData),
	}
}

func (m *MemoryStore) ensureTenant(tenantID string) *tenantData {
	td, ok := m.tenants[tenantID]
	if !ok {
		td = newTenantData()
		m.tenants[tenantID] = td
	}
	return td
}

func clonePlan(p Plan) Plan {
	cp := p
	cp.TrialQuotas = maps.Clone(p.TrialQuotas)
	cp.Features = maps.Clone(p.Features)
	cp.Quotas = maps.Clone(p.Quotas)
	cp.Metadata = maps.Clone(p.Metadata)
	return cp
}

func cloneAddOn(a AddOn) AddOn {
	cp := a
	cp.Features = maps.Clone(a.Features)
	cp.QuotaDeltas = maps.Clone(a.QuotaDeltas)
	return cp
}

func cloneProfile(p BillingProfile) BillingProfile {
	cp := p
	cp.GatewayCustomerIDs = maps.Clone(p.GatewayCustomerIDs)
	return cp
}

func cloneSub(s Subscription) Subscription {
	cp := s
	cp.Items = slices.Clone(s.Items)
	cp.Metadata = maps.Clone(s.Metadata)
	if s.TrialStart != nil {
		t := *s.TrialStart
		cp.TrialStart = &t
	}
	if s.TrialEnd != nil {
		t := *s.TrialEnd
		cp.TrialEnd = &t
	}
	if s.GracePeriodEnd != nil {
		t := *s.GracePeriodEnd
		cp.GracePeriodEnd = &t
	}
	if s.CanceledAt != nil {
		t := *s.CanceledAt
		cp.CanceledAt = &t
	}
	return cp
}

func cloneGrant(g AllowanceGrant) AllowanceGrant {
	cp := g
	if g.ExpiresAt != nil {
		t := *g.ExpiresAt
		cp.ExpiresAt = &t
	}
	return cp
}

func cloneOverride(o EntitlementOverride) EntitlementOverride {
	cp := o
	if o.Enabled != nil {
		b := *o.Enabled
		cp.Enabled = &b
	}
	if o.ExpiresAt != nil {
		t := *o.ExpiresAt
		cp.ExpiresAt = &t
	}
	return cp
}

func cloneInvoice(inv Invoice) Invoice {
	cp := inv
	cp.Lines = slices.Clone(inv.Lines)
	if inv.PaidAt != nil {
		t := *inv.PaidAt
		cp.PaidAt = &t
	}
	return cp
}

func cloneCoupon(c Coupon) Coupon {
	cp := c
	if c.ExpiresAt != nil {
		t := *c.ExpiresAt
		cp.ExpiresAt = &t
	}
	return cp
}

func cloneUsage(u UsageRecord) UsageRecord {
	cp := u
	cp.Metadata = maps.Clone(u.Metadata)
	return cp
}

func cloneAudit(a AuditEntry) AuditEntry {
	cp := a
	cp.Before = maps.Clone(a.Before)
	cp.After = maps.Clone(a.After)
	return cp
}

func (m *MemoryStore) UpsertPlan(_ context.Context, tenantID string, p Plan) (Plan, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	td := m.ensureTenant(tenantID)
	p.TenantID = tenantID
	td.plans[p.ID] = clonePlan(p)
	return clonePlan(p), nil
}

func (m *MemoryStore) GetPlan(_ context.Context, tenantID, id string) (Plan, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	td, ok := m.tenants[tenantID]
	if !ok {
		return Plan{}, ErrNotFound
	}
	p, ok := td.plans[id]
	if !ok {
		return Plan{}, ErrNotFound
	}
	return clonePlan(p), nil
}

func (m *MemoryStore) GetPlanByCode(_ context.Context, tenantID, code string) (Plan, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	td, ok := m.tenants[tenantID]
	if !ok {
		return Plan{}, ErrNotFound
	}
	for _, p := range td.plans {
		if p.Code == code {
			return clonePlan(p), nil
		}
	}
	return Plan{}, ErrNotFound
}

func (m *MemoryStore) ListPlans(_ context.Context, tenantID string) ([]Plan, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	td, ok := m.tenants[tenantID]
	if !ok {
		return nil, nil
	}
	out := make([]Plan, 0, len(td.plans))
	for _, p := range td.plans {
		out = append(out, clonePlan(p))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out, nil
}

func (m *MemoryStore) UpsertAddOn(_ context.Context, tenantID string, a AddOn) (AddOn, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	td := m.ensureTenant(tenantID)
	a.TenantID = tenantID
	td.addons[a.ID] = cloneAddOn(a)
	return cloneAddOn(a), nil
}

func (m *MemoryStore) GetAddOn(_ context.Context, tenantID, id string) (AddOn, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	td, ok := m.tenants[tenantID]
	if !ok {
		return AddOn{}, ErrNotFound
	}
	a, ok := td.addons[id]
	if !ok {
		return AddOn{}, ErrNotFound
	}
	return cloneAddOn(a), nil
}

func (m *MemoryStore) UpsertCoupon(_ context.Context, tenantID string, c Coupon) (Coupon, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	td := m.ensureTenant(tenantID)
	c.TenantID = tenantID
	td.coupons[c.Code] = cloneCoupon(c)
	return cloneCoupon(c), nil
}

func (m *MemoryStore) GetCouponByCode(_ context.Context, tenantID, code string) (Coupon, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	td, ok := m.tenants[tenantID]
	if !ok {
		return Coupon{}, ErrNotFound
	}
	c, ok := td.coupons[code]
	if !ok {
		return Coupon{}, ErrNotFound
	}
	return cloneCoupon(c), nil
}

func (m *MemoryStore) UpsertBillingProfile(_ context.Context, tenantID string, p BillingProfile) (BillingProfile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	td := m.ensureTenant(tenantID)
	p.TenantID = tenantID
	td.profiles[p.Subject.Key()] = cloneProfile(p)
	return cloneProfile(p), nil
}

func (m *MemoryStore) GetBillingProfile(_ context.Context, tenantID string, subject Subject) (BillingProfile, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	td, ok := m.tenants[tenantID]
	if !ok {
		return BillingProfile{}, ErrNotFound
	}
	p, ok := td.profiles[subject.Key()]
	if !ok {
		return BillingProfile{}, ErrNotFound
	}
	return cloneProfile(p), nil
}

func (m *MemoryStore) AddPaymentMethod(_ context.Context, tenantID string, pm PaymentMethod) (PaymentMethod, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	td := m.ensureTenant(tenantID)
	pm.TenantID = tenantID
	key := pm.Subject.Key()
	if pm.Default {
		for i := range td.paymentMethods[key] {
			td.paymentMethods[key][i].Default = false
		}
	}
	td.paymentMethods[key] = append(td.paymentMethods[key], pm)
	return pm, nil
}

func (m *MemoryStore) ListPaymentMethods(_ context.Context, tenantID string, subject Subject) ([]PaymentMethod, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	td, ok := m.tenants[tenantID]
	if !ok {
		return nil, nil
	}
	return slices.Clone(td.paymentMethods[subject.Key()]), nil
}

func (m *MemoryStore) SaveSubscription(_ context.Context, tenantID string, sub Subscription) (Subscription, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	td := m.ensureTenant(tenantID)
	sub.TenantID = tenantID
	td.subscriptions[sub.ID] = cloneSub(sub)
	return cloneSub(sub), nil
}

func (m *MemoryStore) GetSubscription(_ context.Context, tenantID, id string) (Subscription, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	td, ok := m.tenants[tenantID]
	if !ok {
		return Subscription{}, ErrNotFound
	}
	sub, ok := td.subscriptions[id]
	if !ok {
		return Subscription{}, ErrNotFound
	}
	return cloneSub(sub), nil
}

func (m *MemoryStore) GetActiveSubscription(_ context.Context, tenantID string, subject Subject) (Subscription, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	td, ok := m.tenants[tenantID]
	if !ok {
		return Subscription{}, ErrNotFound
	}
	key := subject.Key()
	var best *Subscription
	for _, sub := range td.subscriptions {
		if sub.Subject.Key() != key {
			continue
		}
		if sub.Status == SubStatusActive || sub.Status == SubStatusTrialing || sub.Status == SubStatusPastDue {
			if best == nil || sub.CreatedAt.After(best.CreatedAt) {
				cp := cloneSub(sub)
				best = &cp
			}
		}
	}
	if best == nil {
		return Subscription{}, ErrNotFound
	}
	return *best, nil
}

func (m *MemoryStore) ListSubscriptions(_ context.Context, tenantID string) ([]Subscription, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	td, ok := m.tenants[tenantID]
	if !ok {
		return nil, nil
	}
	out := make([]Subscription, 0, len(td.subscriptions))
	for _, sub := range td.subscriptions {
		out = append(out, cloneSub(sub))
	}
	return out, nil
}

func (m *MemoryStore) HasUsedTrial(_ context.Context, tenantID string, subject Subject, planID string) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	td, ok := m.tenants[tenantID]
	if !ok {
		return false, nil
	}
	return td.trialUsed[subject.Key()+"|"+planID], nil
}

func (m *MemoryStore) MarkTrialUsed(_ context.Context, tenantID string, subject Subject, planID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	td := m.ensureTenant(tenantID)
	td.trialUsed[subject.Key()+"|"+planID] = true
	return nil
}

func (m *MemoryStore) SaveGrant(_ context.Context, tenantID string, g AllowanceGrant) (AllowanceGrant, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	td := m.ensureTenant(tenantID)
	g.TenantID = tenantID
	td.grants[g.ID] = cloneGrant(g)
	return cloneGrant(g), nil
}

func (m *MemoryStore) ListGrants(_ context.Context, tenantID string, subject Subject, metric string) ([]AllowanceGrant, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	td, ok := m.tenants[tenantID]
	if !ok {
		return nil, nil
	}
	key := subject.Key()
	var out []AllowanceGrant
	for _, g := range td.grants {
		if g.Subject.Key() != key {
			continue
		}
		if metric != "" && g.Metric != metric {
			continue
		}
		out = append(out, cloneGrant(g))
	}
	// Sort by earliest expiration first (nil expires_at goes last), then CreatedAt.
	sort.Slice(out, func(i, j int) bool {
		ei, ej := out[i].ExpiresAt, out[j].ExpiresAt
		if ei != nil && ej != nil {
			if !ei.Equal(*ej) {
				return ei.Before(*ej)
			}
		} else if ei != nil {
			return true
		} else if ej != nil {
			return false
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out, nil
}

func (m *MemoryStore) SaveOverride(_ context.Context, tenantID string, subject Subject, ov EntitlementOverride) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	td := m.ensureTenant(tenantID)
	key := subject.Key()
	td.overrides[key] = append(td.overrides[key], cloneOverride(ov))
	return nil
}

func (m *MemoryStore) ListOverrides(_ context.Context, tenantID string, subject Subject) ([]EntitlementOverride, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	td, ok := m.tenants[tenantID]
	if !ok {
		return nil, nil
	}
	raw := td.overrides[subject.Key()]
	out := make([]EntitlementOverride, len(raw))
	for i, o := range raw {
		out[i] = cloneOverride(o)
	}
	return out, nil
}

func (m *MemoryStore) NextInvoiceNumber(_ context.Context, tenantID string, year int) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	td := m.ensureTenant(tenantID)
	td.invoiceSeq[year]++
	return fmt.Sprintf("INV-%04d-%05d", year, td.invoiceSeq[year]), nil
}

func (m *MemoryStore) NextCreditNoteNumber(_ context.Context, tenantID string, year int) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	td := m.ensureTenant(tenantID)
	td.creditNoteSeq[year]++
	return fmt.Sprintf("CN-%04d-%05d", year, td.creditNoteSeq[year]), nil
}

func (m *MemoryStore) SaveInvoice(_ context.Context, tenantID string, inv Invoice) (Invoice, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	td := m.ensureTenant(tenantID)
	inv.TenantID = tenantID
	if inv.ExternalID != "" {
		if existingID, exists := td.invoiceByExt[inv.ExternalID]; exists && existingID != inv.ID {
			return Invoice{}, ErrDuplicateExternalID
		}
		td.invoiceByExt[inv.ExternalID] = inv.ID
	}
	td.invoices[inv.ID] = cloneInvoice(inv)
	return cloneInvoice(inv), nil
}

func (m *MemoryStore) GetInvoice(_ context.Context, tenantID, id string) (Invoice, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	td, ok := m.tenants[tenantID]
	if !ok {
		return Invoice{}, ErrNotFound
	}
	inv, ok := td.invoices[id]
	if !ok {
		return Invoice{}, ErrNotFound
	}
	return cloneInvoice(inv), nil
}

func (m *MemoryStore) GetInvoiceByExternalID(_ context.Context, tenantID, externalID string) (Invoice, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	td, ok := m.tenants[tenantID]
	if !ok {
		return Invoice{}, ErrNotFound
	}
	id, ok := td.invoiceByExt[externalID]
	if !ok {
		return Invoice{}, ErrNotFound
	}
	return cloneInvoice(td.invoices[id]), nil
}

func (m *MemoryStore) ListInvoices(_ context.Context, tenantID string, subject *Subject) ([]Invoice, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	td, ok := m.tenants[tenantID]
	if !ok {
		return nil, nil
	}
	var out []Invoice
	for _, inv := range td.invoices {
		if subject != nil && inv.Subject.Key() != subject.Key() {
			continue
		}
		out = append(out, cloneInvoice(inv))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (m *MemoryStore) SaveRefund(_ context.Context, tenantID string, r Refund) (Refund, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	td := m.ensureTenant(tenantID)
	r.TenantID = tenantID
	td.refunds[r.ID] = r
	return r, nil
}

func (m *MemoryStore) SaveCreditNote(_ context.Context, tenantID string, cn CreditNote) (CreditNote, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	td := m.ensureTenant(tenantID)
	cn.TenantID = tenantID
	td.creditNotes[cn.ID] = cn
	return cn, nil
}

func (m *MemoryStore) SaveUsage(_ context.Context, tenantID string, u UsageRecord) (UsageRecord, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	td := m.ensureTenant(tenantID)
	u.TenantID = tenantID
	if u.IdempotencyKey != "" {
		if existing, ok := td.usageByIdemKey[u.IdempotencyKey]; ok {
			return cloneUsage(existing), false, nil
		}
		td.usageByIdemKey[u.IdempotencyKey] = cloneUsage(u)
	}
	td.usage = append(td.usage, cloneUsage(u))
	return cloneUsage(u), true, nil
}

func (m *MemoryStore) ListUsage(_ context.Context, tenantID string, f UsageFilter) ([]UsageRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	td, ok := m.tenants[tenantID]
	if !ok {
		return nil, nil
	}
	var out []UsageRecord
	for _, u := range td.usage {
		if f.Subject != nil && u.Subject.Key() != f.Subject.Key() {
			continue
		}
		if f.ActorID != "" && u.ActorID != f.ActorID {
			continue
		}
		if f.Metric != "" && u.Metric != f.Metric {
			continue
		}
		if f.From != nil && u.OccurredAt.Before(*f.From) {
			continue
		}
		if f.To != nil && u.OccurredAt.After(*f.To) {
			continue
		}
		out = append(out, cloneUsage(u))
		if f.Limit > 0 && len(out) >= f.Limit {
			break
		}
	}
	return out, nil
}

func (m *MemoryStore) SumUsageInPeriod(_ context.Context, tenantID string, subject Subject, metric string, start, end time.Time) (int64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	td, ok := m.tenants[tenantID]
	if !ok {
		return 0, nil
	}
	key := subject.Key()
	var total int64
	for _, u := range td.usage {
		if u.Subject.Key() != key || u.Metric != metric {
			continue
		}
		if !u.OccurredAt.Before(start) && u.OccurredAt.Before(end) {
			total += u.Quantity
		}
	}
	return total, nil
}

func (m *MemoryStore) SaveAudit(_ context.Context, tenantID string, a AuditEntry) (AuditEntry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	td := m.ensureTenant(tenantID)
	a.TenantID = tenantID
	td.audits = append(td.audits, cloneAudit(a))
	return cloneAudit(a), nil
}

func (m *MemoryStore) ListAudits(_ context.Context, tenantID string, subject *Subject) ([]AuditEntry, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	td, ok := m.tenants[tenantID]
	if !ok {
		return nil, nil
	}
	var out []AuditEntry
	for _, a := range td.audits {
		if subject != nil && a.Subject.Key() != subject.Key() {
			continue
		}
		out = append(out, cloneAudit(a))
	}
	return out, nil
}
