package billing_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/billing"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func tenantCtx(t *testing.T, tenantID string) context.Context {
	t.Helper()
	ctx, err := tenant.WithTenant(context.Background(), tenantID)
	if err != nil {
		t.Fatalf("WithTenant: %v", err)
	}
	return ctx
}

func actorCtx(ctx context.Context, actorID string) context.Context {
	return identity.WithActor(ctx, identity.Actor{
		ID:   actorID,
		Type: identity.TypeUser,
	})
}

func TestFailClosedAndMultiTenantIsolation(t *testing.T) {
	svc := billing.NewService(billing.NewMemoryStore())

	// Missing tenant must fail closed.
	if _, err := svc.ListPlans(context.Background()); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant, got %v", err)
	}

	ctxA := tenantCtx(t, "tenant-a")
	ctxB := tenantCtx(t, "tenant-b")

	planA, err := svc.UpsertPlan(ctxA, billing.Plan{
		Code:       "pro",
		Name:       "Pro A",
		PriceCents: 9900,
		Active:     true,
	})
	if err != nil {
		t.Fatalf("UpsertPlan A: %v", err)
	}

	// Tenant B must not see Tenant A's plan.
	if _, err := svc.GetPlan(ctxB, planA.ID); !errors.Is(err, billing.ErrNotFound) {
		t.Fatalf("expected ErrNotFound across tenants, got %v", err)
	}
	plansB, err := svc.ListPlans(ctxB)
	if err != nil || len(plansB) != 0 {
		t.Fatalf("expected 0 plans for tenant-b, got %d (err=%v)", len(plansB), err)
	}
}

func TestFreeTierAndCycles(t *testing.T) {
	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	svc := billing.NewService(billing.NewMemoryStore(), billing.WithClock(clock))
	ctx := tenantCtx(t, "acme")

	// Free tier without gateway.
	freePlan, err := svc.UpsertPlan(ctx, billing.Plan{
		Code:            "free",
		Name:            "Free Tier",
		PriceCents:      0,
		BillingInterval: billing.IntervalMonth,
		Features:        map[string]bool{"basic": true},
		Quotas: map[string]billing.QuotaRule{
			"api_calls": {Metric: "api_calls", Limit: 100, Policy: billing.QuotaHardCap},
		},
		Active: true,
	})
	if err != nil {
		t.Fatalf("UpsertPlan free: %v", err)
	}

	subFree, err := svc.Subscribe(ctx, billing.SubscribeRequest{
		Subject: billing.Subject{Kind: billing.SubjectAccount, ID: "acc_free"},
		PlanID:  freePlan.ID,
	})
	if err != nil {
		t.Fatalf("Subscribe free: %v", err)
	}
	if subFree.Status != billing.SubStatusActive || subFree.Gateway != "" {
		t.Fatalf("unexpected free sub: %+v", subFree)
	}

	// Annual plan with monthly quota reset.
	annualPlan, err := svc.UpsertPlan(ctx, billing.Plan{
		Code:               "annual-pro",
		Name:               "Annual Pro",
		PriceCents:         99000,
		BillingInterval:    billing.IntervalYear,
		QuotaResetInterval: billing.IntervalMonth,
		Quotas: map[string]billing.QuotaRule{
			"docs": {Metric: "docs", Limit: 50, Policy: billing.QuotaHardCap},
		},
		Active: true,
	})
	if err != nil {
		t.Fatalf("UpsertPlan annual: %v", err)
	}
	accAnnual := billing.Subject{Kind: billing.SubjectAccount, ID: "acc_annual"}
	subAnnual, err := svc.Subscribe(ctx, billing.SubscribeRequest{
		Subject: accAnnual,
		PlanID:  annualPlan.ID,
	})
	if err != nil {
		t.Fatalf("Subscribe annual: %v", err)
	}
	if subAnnual.CurrentPeriodEnd.Year() != 2027 {
		t.Fatalf("expected annual period end in 2027, got %v", subAnnual.CurrentPeriodEnd)
	}
	if subAnnual.QuotaPeriodEnd.Month() != time.February {
		t.Fatalf("expected monthly quota reset in Feb, got %v", subAnnual.QuotaPeriodEnd)
	}

	// Consume 40 docs in January.
	if _, err := svc.ConsumeQuota(ctx, accAnnual, billing.ConsumeRequest{Metric: "docs", Quantity: 40}); err != nil {
		t.Fatalf("ConsumeQuota Jan: %v", err)
	}

	// Advance clock to February and reset quota cycles.
	now = time.Date(2026, 2, 2, 0, 0, 0, 0, time.UTC)
	resetCount, err := svc.ResetQuotaCycles(ctx)
	if err != nil || resetCount < 1 {
		t.Fatalf("ResetQuotaCycles: count=%d err=%v", resetCount, err)
	}
	qs, err := svc.CheckQuota(ctx, accAnnual, "docs")
	if err != nil || qs.Used != 0 || qs.Remaining != 50 {
		t.Fatalf("expected reset quota (used=0, rem=50), got %+v (err=%v)", qs, err)
	}

	// Lifetime plan.
	lifePlan, err := svc.UpsertPlan(ctx, billing.Plan{
		Code:            "lifetime",
		Name:            "Lifetime",
		PriceCents:      199900,
		BillingInterval: billing.IntervalLifetime,
		Active:          true,
	})
	if err != nil {
		t.Fatalf("UpsertPlan lifetime: %v", err)
	}
	subLife, err := svc.Subscribe(ctx, billing.SubscribeRequest{
		Subject: billing.Subject{Kind: billing.SubjectUser, ID: "usr_life"},
		PlanID:  lifePlan.ID,
	})
	if err != nil {
		t.Fatalf("Subscribe lifetime: %v", err)
	}
	if subLife.CurrentPeriodEnd.Year() < 2100 {
		t.Fatalf("expected lifetime period end >= 2100, got %v", subLife.CurrentPeriodEnd)
	}
}

func TestTrialQuotasAbusePreventionExtendAndExpiration(t *testing.T) {
	now := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	svc := billing.NewService(billing.NewMemoryStore(), billing.WithClock(func() time.Time { return now }))
	ctx := tenantCtx(t, "acme")

	freePlan, _ := svc.UpsertPlan(ctx, billing.Plan{
		Code:       "free",
		Name:       "Free",
		PriceCents: 0,
		Active:     true,
	})
	proDowngrade, _ := svc.UpsertPlan(ctx, billing.Plan{
		Code:             "pro-dg",
		Name:             "Pro Downgrade",
		PriceCents:       4900,
		TrialDays:        7,
		TrialQuotas:      map[string]int64{"ai_runs": 5},
		TrialEndBehavior: billing.TrialEndDowngradeFree,
		Quotas: map[string]billing.QuotaRule{
			"ai_runs": {Metric: "ai_runs", Limit: 500, Policy: billing.QuotaHardCap},
		},
		Active: true,
	})
	proExpire, _ := svc.UpsertPlan(ctx, billing.Plan{
		Code:             "pro-exp",
		Name:             "Pro Expire",
		PriceCents:       4900,
		TrialDays:        7,
		TrialEndBehavior: billing.TrialEndExpire,
		Active:           true,
	})

	sub1Subject := billing.Subject{Kind: billing.SubjectAccount, ID: "acc_trial_1"}
	sub1, err := svc.Subscribe(ctx, billing.SubscribeRequest{Subject: sub1Subject, PlanID: proDowngrade.ID})
	if err != nil || sub1.Status != billing.SubStatusTrialing {
		t.Fatalf("expected trialing sub, got %+v err=%v", sub1, err)
	}

	// Trial quota should be 5 (not 500).
	lim, err := svc.GetLimit(ctx, sub1Subject, "ai_runs")
	if err != nil || lim != 5 {
		t.Fatalf("expected trial limit 5, got %d err=%v", lim, err)
	}

	// Anti-abuse: second trial on same plan must fail with ErrTrialAlreadyUsed.
	if _, err := svc.Subscribe(ctx, billing.SubscribeRequest{Subject: sub1Subject, PlanID: proDowngrade.ID}); !errors.Is(err, billing.ErrTrialAlreadyUsed) {
		t.Fatalf("expected ErrTrialAlreadyUsed, got %v", err)
	}

	// Extend trial by 3 days.
	sub1Ext, err := svc.ExtendTrial(ctx, sub1.ID, 3, "VIP customer")
	if err != nil {
		t.Fatalf("ExtendTrial: %v", err)
	}
	if !sub1Ext.TrialEnd.Equal(now.AddDate(0, 0, 10)) {
		t.Fatalf("expected extended trial end +10d, got %v", sub1Ext.TrialEnd)
	}

	// Second subject with TrialEndExpire.
	sub2Subject := billing.Subject{Kind: billing.SubjectAccount, ID: "acc_trial_2"}
	sub2, err := svc.Subscribe(ctx, billing.SubscribeRequest{Subject: sub2Subject, PlanID: proExpire.ID})
	if err != nil {
		t.Fatalf("Subscribe expire trial: %v", err)
	}

	// Advance 11 days and process expirations.
	now = now.AddDate(0, 0, 11)
	n, err := svc.ProcessTrialExpirations(ctx)
	if err != nil || n != 2 {
		t.Fatalf("ProcessTrialExpirations: n=%d err=%v", n, err)
	}

	// sub1 should have downgraded to freePlan.
	ov1, _ := svc.GetBillingOverview(ctx, sub1Subject)
	if ov1.Subscription == nil || ov1.Subscription.PlanID != freePlan.ID || ov1.Subscription.Status != billing.SubStatusActive {
		t.Fatalf("expected downgrade to free plan, got %+v", ov1.Subscription)
	}

	// sub2 should be expired (no active subscription).
	ov2, _ := svc.GetBillingOverview(ctx, sub2Subject)
	if ov2.Subscription != nil {
		t.Fatalf("expected sub2 expired (nil active), got %+v (id=%s)", ov2.Subscription, sub2.ID)
	}
}

func TestGrantsFIFOAndQuotaPoliciesAndCreditsFallback(t *testing.T) {
	now := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	var debitedCredits int64
	svc := billing.NewService(
		billing.NewMemoryStore(),
		billing.WithClock(func() time.Time { return now }),
		billing.WithCreditsHooks(
			nil,
			func(_ context.Context, _ billing.Subject, amount int64, _, _ string) error {
				debitedCredits += amount
				return nil
			},
		),
	)
	ctx := tenantCtx(t, "acme")

	plan, _ := svc.UpsertPlan(ctx, billing.Plan{
		Code:       "starter",
		Name:       "Starter",
		PriceCents: 2900,
		Quotas: map[string]billing.QuotaRule{
			"hard": {Metric: "hard", Limit: 10, Policy: billing.QuotaHardCap},
			"soft": {Metric: "soft", Limit: 5, Policy: billing.QuotaSoftCap},
			"over": {Metric: "over", Limit: 5, Policy: billing.QuotaOverage, OverageUnitCents: 150},
		},
		Active: true,
	})
	subj := billing.Subject{Kind: billing.SubjectAccount, ID: "acc_q"}
	_, _ = svc.Subscribe(ctx, billing.SubscribeRequest{Subject: subj, PlanID: plan.ID})

	// Two grants with different expirations: grantSoon expires in 2d, grantLater expires in 10d.
	expSoon := now.AddDate(0, 0, 2)
	expLater := now.AddDate(0, 0, 10)
	_, _ = svc.GrantAllowance(ctx, billing.AllowanceGrant{Subject: subj, Metric: "hard", Amount: 5, ExpiresAt: &expLater, Reason: "later"})
	_, _ = svc.GrantAllowance(ctx, billing.AllowanceGrant{Subject: subj, Metric: "hard", Amount: 3, ExpiresAt: &expSoon, Reason: "soon"})

	// Consume 6: should take 3 from grantSoon + 3 from grantLater (0 from plan).
	res1, err := svc.ConsumeQuota(ctx, subj, billing.ConsumeRequest{Metric: "hard", Quantity: 6})
	if err != nil {
		t.Fatalf("ConsumeQuota grants: %v", err)
	}
	if res1.FromGrants != 6 || res1.FromPlan != 0 {
		t.Fatalf("expected FromGrants=6 FromPlan=0, got %+v", res1)
	}

	// Remaining grants = 2, plan = 10. Consume 12 -> 2 from grants + 10 from plan.
	res2, err := svc.ConsumeQuota(ctx, subj, billing.ConsumeRequest{Metric: "hard", Quantity: 12})
	if err != nil || res2.FromGrants != 2 || res2.FromPlan != 10 {
		t.Fatalf("expected FromGrants=2 FromPlan=10, got %+v err=%v", res2, err)
	}

	// Now hard cap is exhausted: without CreditsPerUnit -> ErrQuotaExceeded.
	if _, err := svc.ConsumeQuota(ctx, subj, billing.ConsumeRequest{Metric: "hard", Quantity: 1}); !errors.Is(err, billing.ErrQuotaExceeded) {
		t.Fatalf("expected ErrQuotaExceeded, got %v", err)
	}

	// With CreditsPerUnit=5 -> falls back to CreditsDebitFunc.
	resCred, err := svc.ConsumeQuota(ctx, subj, billing.ConsumeRequest{Metric: "hard", Quantity: 2, CreditsPerUnit: 5})
	if err != nil || resCred.CreditsCharged != 10 || debitedCredits != 10 {
		t.Fatalf("expected 10 credits debited, got res=%+v debited=%d err=%v", resCred, debitedCredits, err)
	}

	// Soft cap allows exceeding and flags SoftExceeded=true.
	resSoft, err := svc.ConsumeQuota(ctx, subj, billing.ConsumeRequest{Metric: "soft", Quantity: 8})
	if err != nil || !resSoft.SoftExceeded {
		t.Fatalf("expected SoftExceeded=true, got %+v err=%v", resSoft, err)
	}

	// Overage calculates exact int64 cents.
	resOver, err := svc.ConsumeQuota(ctx, subj, billing.ConsumeRequest{Metric: "over", Quantity: 7})
	if err != nil || resOver.OverageUnits != 2 || resOver.OverageCents != 300 {
		t.Fatalf("expected OverageUnits=2 OverageCents=300, got %+v err=%v", resOver, err)
	}
}

func TestPolymorphicSubjectsAndMixedResolver(t *testing.T) {
	svc := billing.NewService(billing.NewMemoryStore())
	ctx := tenantCtx(t, "acme")

	teamPlan, _ := svc.UpsertPlan(ctx, billing.Plan{
		Code:       "team",
		Name:       "Team Plan",
		PriceCents: 19900,
		Features:   map[string]bool{"sso": true},
		Quotas: map[string]billing.QuotaRule{
			"tokens": {Metric: "tokens", Limit: 100, Policy: billing.QuotaHardCap},
		},
		Active: true,
	})
	userPlan, _ := svc.UpsertPlan(ctx, billing.Plan{
		Code:       "personal",
		Name:       "Personal Plan",
		PriceCents: 2900,
		Features:   map[string]bool{"beta_ui": true},
		Quotas: map[string]billing.QuotaRule{
			"tokens": {Metric: "tokens", Limit: 20, Policy: billing.QuotaHardCap},
		},
		Active: true,
	})

	accSub := billing.Subject{Kind: billing.SubjectAccount, ID: "team_1"}
	userSub := billing.Subject{Kind: billing.SubjectUser, ID: "usr_alice"}
	otherAcc := billing.Subject{Kind: billing.SubjectAccount, ID: "team_other"}

	_, _ = svc.Subscribe(ctx, billing.SubscribeRequest{Subject: accSub, PlanID: teamPlan.ID})
	_, _ = svc.Subscribe(ctx, billing.SubscribeRequest{Subject: userSub, PlanID: userPlan.ID})

	// 1) SubjectAccount: team shares quota and UsageRecord captures ActorID of each member.
	_, err := svc.ConsumeQuota(actorCtx(ctx, "usr_alice"), accSub, billing.ConsumeRequest{Metric: "tokens", Quantity: 10})
	if err != nil {
		t.Fatalf("alice consume team: %v", err)
	}
	_, err = svc.ConsumeQuota(actorCtx(ctx, "usr_bob"), accSub, billing.ConsumeRequest{Metric: "tokens", Quantity: 15})
	if err != nil {
		t.Fatalf("bob consume team: %v", err)
	}

	byActor, err := svc.SummarizeUsage(ctx, billing.UsageFilter{Subject: &accSub}, "actor")
	if err != nil || len(byActor) != 2 {
		t.Fatalf("expected 2 actor buckets, got %+v err=%v", byActor, err)
	}

	// 2) SubjectUser isolation: otherAcc does NOT inherit userSub's feature.
	hasBeta, _ := svc.HasFeature(ctx, otherAcc, "beta_ui")
	if hasBeta {
		t.Fatalf("otherAcc must not inherit userSub feature")
	}

	// 3) Mixed model via Resolver: account enables "sso", user_then_account for "tokens".
	resolver := billing.NewResolver(svc, billing.ResolutionPolicy{
		FeatureScopes: map[string]billing.FeatureScope{
			"sso":     billing.ScopeAccountOnly,
			"beta_ui": billing.ScopeUserOnly,
		},
		QuotaSources: map[string]billing.QuotaSource{
			"tokens": billing.QuotaSourceUserThenAccount,
		},
	})

	if ok, _ := resolver.HasFeature(ctx, &userSub, &accSub, "sso"); !ok {
		t.Fatalf("expected sso=true from account")
	}
	if ok, _ := resolver.HasFeature(ctx, &userSub, &accSub, "beta_ui"); !ok {
		t.Fatalf("expected beta_ui=true from user")
	}

	// User has 20 tokens; consuming 20 uses userSub.
	r1, err := resolver.Consume(actorCtx(ctx, "usr_alice"), &userSub, &accSub, billing.ConsumeRequest{Metric: "tokens", Quantity: 20})
	if err != nil || r1.Record.Subject != userSub {
		t.Fatalf("expected first 20 from userSub, got %+v err=%v", r1, err)
	}
	// Next 10 falls back to accSub!
	r2, err := resolver.Consume(actorCtx(ctx, "usr_alice"), &userSub, &accSub, billing.ConsumeRequest{Metric: "tokens", Quantity: 10})
	if err != nil || r2.Record.Subject != accSub {
		t.Fatalf("expected fallback to accSub, got %+v err=%v", r2, err)
	}
}

func TestUpgradeProrationCouponsInvoicesHTMLRefundsAndDunning(t *testing.T) {
	now := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	bus := events.NewBus()
	defer bus.Close()

	var grantedCredits int64
	gw := billing.NewManualGateway("manual")
	svc := billing.NewService(
		billing.NewMemoryStore(),
		billing.WithClock(func() time.Time { return now }),
		billing.WithEventBus(bus),
		billing.WithGracePeriod(5*24*time.Hour),
		billing.WithCreditsHooks(
			func(_ context.Context, _ billing.Subject, amount int64, _ *time.Time, _, _ string) error {
				grantedCredits += amount
				return nil
			},
			nil,
		),
	)
	svc.RegisterGateway(gw)

	ctx := actorCtx(tenantCtx(t, "acme"), "admin_1")
	subj := billing.Subject{Kind: billing.SubjectAccount, ID: "acc_corp"}

	_, _ = svc.UpsertBillingProfile(ctx, billing.BillingProfile{
		Subject: subj,
		Name:    "Acme Corp",
		TaxID:   "12.345.678/0001-99",
		Email:   "finance@acme.test",
	})

	basic, _ := svc.UpsertPlan(ctx, billing.Plan{
		Code:            "basic",
		Name:            "Basic",
		PriceCents:      10000, // R$ 100,00
		BillingInterval: billing.IntervalMonth,
		MonthlyCredits:  1000,
		Active:          true,
	})
	pro, _ := svc.UpsertPlan(ctx, billing.Plan{
		Code:            "pro",
		Name:            "Pro",
		PriceCents:      30000, // R$ 300,00
		BillingInterval: billing.IntervalMonth,
		MonthlyCredits:  5000,
		Active:          true,
	})

	// Coupon 20% off.
	_, _ = svc.UpsertCoupon(ctx, billing.Coupon{
		Code:           "SAVE20",
		Kind:           billing.CouponPercent,
		PercentOff:     20,
		Duration:       billing.CouponOnce,
		MaxRedemptions: 1,
		Active:         true,
	})

	sub, err := svc.Subscribe(ctx, billing.SubscribeRequest{
		Subject:    subj,
		PlanID:     basic.ID,
		Gateway:    "manual",
		CouponCode: "SAVE20",
	})
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}

	// Coupon limit reached on second use.
	if _, err := svc.Subscribe(ctx, billing.SubscribeRequest{
		Subject:    billing.Subject{Kind: billing.SubjectAccount, ID: "acc_2"},
		PlanID:     basic.ID,
		CouponCode: "SAVE20",
	}); !errors.Is(err, billing.ErrCouponLimitReached) {
		t.Fatalf("expected ErrCouponLimitReached, got %v", err)
	}

	// Advance halfway through May (May 16 -> 16 days remaining of 31).
	now = time.Date(2026, 5, 16, 12, 0, 0, 0, time.UTC)
	chg, err := svc.ChangePlan(ctx, sub.ID, pro.ID, true)
	if err != nil {
		t.Fatalf("ChangePlan: %v", err)
	}
	if chg.ProrationCents <= 0 || chg.Invoice == nil {
		t.Fatalf("expected positive proration and invoice, got %+v", chg)
	}

	// Generate regular invoice, render HTML, pay (idempotent), refund partially + CreditNote.
	inv, err := svc.GenerateInvoice(ctx, sub.ID)
	if err != nil {
		t.Fatalf("GenerateInvoice: %v", err)
	}
	if !strings.HasPrefix(inv.Number, "INV-2026-") {
		t.Fatalf("unexpected invoice number: %s", inv.Number)
	}

	prof, _ := svc.GetBillingProfile(ctx, subj)
	htmlDoc, err := billing.RenderInvoiceHTML(inv, &prof, "Promovaweb")
	if err != nil {
		t.Fatalf("RenderInvoiceHTML: %v", err)
	}
	if !strings.Contains(htmlDoc, inv.Number) || !strings.Contains(htmlDoc, "Acme Corp") || !strings.Contains(htmlDoc, "@page") {
		t.Fatalf("rendered HTML missing expected content")
	}

	paidInv, err := svc.MarkInvoicePaid(ctx, inv.ID, "pay_ext_1")
	if err != nil || paidInv.Status != billing.InvoicePaid {
		t.Fatalf("MarkInvoicePaid: %+v err=%v", paidInv, err)
	}
	// Idempotent second call must not grant credits twice.
	_, _ = svc.MarkInvoicePaid(ctx, inv.ID, "pay_ext_1")
	if grantedCredits != 5000 {
		t.Fatalf("expected 5000 credits granted once, got %d", grantedCredits)
	}

	// Partial refund + CreditNote.
	ref, cn, err := svc.RefundInvoice(ctx, inv.ID, 5000, "Desconto comercial")
	if err != nil || ref.AmountCents != 5000 || !strings.HasPrefix(cn.Number, "CN-2026-") {
		t.Fatalf("RefundInvoice: ref=%+v cn=%+v err=%v", ref, cn, err)
	}
	// Refund exceeding paid must fail.
	if _, _, err := svc.RefundInvoice(ctx, inv.ID, paidInv.PaidCents, "too much"); !errors.Is(err, billing.ErrRefundExceedsPaid) {
		t.Fatalf("expected ErrRefundExceedsPaid, got %v", err)
	}

	// Dunning flow: fail proration invoice -> past_due with grace period -> expire after grace.
	_, err = svc.MarkInvoiceFailed(ctx, chg.Invoice.ID, "card declined")
	if err != nil {
		t.Fatalf("MarkInvoiceFailed: %v", err)
	}
	ov, _ := svc.GetBillingOverview(ctx, subj)
	if !ov.InGracePeriod {
		t.Fatalf("expected InGracePeriod=true")
	}
	now = now.Add(6 * 24 * time.Hour)
	expired, err := svc.ProcessDunning(ctx)
	if err != nil || expired != 1 {
		t.Fatalf("ProcessDunning: expired=%d err=%v", expired, err)
	}

	// Audit logs recorded.
	audits, err := svc.ListAuditLogs(ctx, &subj)
	if err != nil || len(audits) < 4 {
		t.Fatalf("expected >=4 audit entries, got %d err=%v", len(audits), err)
	}
}

func TestHTTPMiddlewares(t *testing.T) {
	svc := billing.NewService(billing.NewMemoryStore())
	ctx := tenantCtx(t, "acme")
	plan, _ := svc.UpsertPlan(ctx, billing.Plan{
		Code:     "pro",
		Name:     "Pro",
		Features: map[string]bool{"export_pdf": true},
		Active:   true,
	})
	acc := billing.Subject{Kind: billing.SubjectAccount, ID: "acc_http"}
	_, _ = svc.Subscribe(ctx, billing.SubscribeRequest{Subject: acc, PlanID: plan.ID})

	extractor := func(r *http.Request) (billing.Subject, error) {
		return billing.Subject{Kind: billing.SubjectAccount, ID: r.Header.Get("X-Account-ID")}, nil
	}

	okHandler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// Active subscription middleware.
	hSub := svc.RequireActiveSubscription(extractor)(okHandler)
	req := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx)
	req.Header.Set("X-Account-ID", "acc_http")
	rec := httptest.NewRecorder()
	hSub.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	reqNoSub := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx)
	reqNoSub.Header.Set("X-Account-ID", "acc_none")
	recNoSub := httptest.NewRecorder()
	hSub.ServeHTTP(recNoSub, reqNoSub)
	if recNoSub.Code != http.StatusPaymentRequired {
		t.Fatalf("expected 402, got %d", recNoSub.Code)
	}

	// Feature middleware.
	hFeat := svc.RequireFeature(extractor, "export_pdf")(okHandler)
	recFeat := httptest.NewRecorder()
	hFeat.ServeHTTP(recFeat, req)
	if recFeat.Code != http.StatusOK {
		t.Fatalf("expected 200 for allowed feature, got %d", recFeat.Code)
	}

	hDenied := svc.RequireFeature(extractor, "enterprise_sso")(okHandler)
	recDenied := httptest.NewRecorder()
	hDenied.ServeHTTP(recDenied, req)
	if recDenied.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for denied feature, got %d", recDenied.Code)
	}
}

func TestConcurrencyUnderRace(t *testing.T) {
	svc := billing.NewService(billing.NewMemoryStore())
	ctx := tenantCtx(t, "acme")
	plan, _ := svc.UpsertPlan(ctx, billing.Plan{
		Code: "conc",
		Name: "Concurrency",
		Quotas: map[string]billing.QuotaRule{
			"req": {Metric: "req", Limit: 50, Policy: billing.QuotaHardCap},
		},
		Active: true,
	})
	subj := billing.Subject{Kind: billing.SubjectAccount, ID: "acc_race"}
	_, _ = svc.Subscribe(ctx, billing.SubscribeRequest{Subject: subj, PlanID: plan.ID})

	var succeeded atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 80; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := svc.ConsumeQuota(ctx, subj, billing.ConsumeRequest{Metric: "req", Quantity: 1}); err == nil {
				succeeded.Add(1)
			}
		}()
	}
	wg.Wait()

	if succeeded.Load() != 50 {
		t.Fatalf("expected exactly 50 successful consumptions under race, got %d", succeeded.Load())
	}
}
