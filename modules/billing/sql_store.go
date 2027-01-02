package billing

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ErrNilDB is returned when NewSQLStore receives a nil *sql.DB.
var ErrNilDB = errors.New("billing: nil db")

var _ Store = (*SQLStore)(nil)

// SQLOption configures a SQLStore.
type SQLOption func(*SQLStore)

// WithPostgresPlaceholders configures SQLStore to rewrite ? placeholders into
// PostgreSQL $1, $2, ... numbered parameters.
func WithPostgresPlaceholders() SQLOption {
	return func(s *SQLStore) {
		s.postgres = true
	}
}

// SQLStore implements Store over *sql.DB using standard SQL with zero CGO.
type SQLStore struct {
	db       *sql.DB
	postgres bool
}

// NewSQLStore constructs a SQLStore backed by db.
func NewSQLStore(db *sql.DB, opts ...SQLOption) (*SQLStore, error) {
	if db == nil {
		return nil, ErrNilDB
	}
	s := &SQLStore{db: db}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s, nil
}

func (s *SQLStore) q(query string) string {
	if !s.postgres {
		return query
	}
	var b strings.Builder
	b.Grow(len(query) + 16)
	idx := 1
	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			b.WriteByte('$')
			b.WriteString(strconv.Itoa(idx))
			idx++
		} else {
			b.WriteByte(query[i])
		}
	}
	return b.String()
}

func marshalJSON(v any, empty string) string {
	if v == nil {
		return empty
	}
	b, err := json.Marshal(v)
	if err != nil || string(b) == "null" {
		return empty
	}
	return string(b)
}

// --- Catalog ---

func (s *SQLStore) UpsertPlan(ctx context.Context, tenantID string, p Plan) (Plan, error) {
	p.TenantID = tenantID
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Plan{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, s.q(`DELETE FROM plans WHERE tenant_id = ? AND id = ?`), tenantID, p.ID); err != nil {
		return Plan{}, err
	}
	_, err = tx.ExecContext(ctx, s.q(`
		INSERT INTO plans (
			id, tenant_id, product_id, code, name, description, price_cents, currency,
			billing_interval, billing_interval_count, quota_reset_interval, trial_days,
			trial_quotas_json, trial_end_behavior, monthly_credits, features_json,
			quotas_json, per_seat, active, metadata_json
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`),
		p.ID, tenantID, p.ProductID, p.Code, p.Name, p.Description, p.PriceCents, p.Currency,
		string(p.BillingInterval), p.BillingIntervalCount, string(p.QuotaResetInterval), p.TrialDays,
		marshalJSON(p.TrialQuotas, "{}"), string(p.TrialEndBehavior), p.MonthlyCredits, marshalJSON(p.Features, "{}"),
		marshalJSON(p.Quotas, "{}"), p.PerSeat, p.Active, marshalJSON(p.Metadata, "{}"),
	)
	if err != nil {
		return Plan{}, err
	}
	if err := tx.Commit(); err != nil {
		return Plan{}, err
	}
	return clonePlan(p), nil
}

func (s *SQLStore) GetPlan(ctx context.Context, tenantID, id string) (Plan, error) {
	row := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, product_id, code, name, description, price_cents, currency,
		       billing_interval, billing_interval_count, quota_reset_interval, trial_days,
		       trial_quotas_json, trial_end_behavior, monthly_credits, features_json,
		       quotas_json, per_seat, active, metadata_json
		FROM plans WHERE tenant_id = ? AND id = ?
	`), tenantID, id)
	p, err := scanPlan(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Plan{}, ErrNotFound
		}
		return Plan{}, err
	}
	return p, nil
}

func (s *SQLStore) GetPlanByCode(ctx context.Context, tenantID, code string) (Plan, error) {
	row := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, product_id, code, name, description, price_cents, currency,
		       billing_interval, billing_interval_count, quota_reset_interval, trial_days,
		       trial_quotas_json, trial_end_behavior, monthly_credits, features_json,
		       quotas_json, per_seat, active, metadata_json
		FROM plans WHERE tenant_id = ? AND code = ?
	`), tenantID, code)
	p, err := scanPlan(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Plan{}, ErrNotFound
		}
		return Plan{}, err
	}
	return p, nil
}

func (s *SQLStore) ListPlans(ctx context.Context, tenantID string) ([]Plan, error) {
	rows, err := s.db.QueryContext(ctx, s.q(`
		SELECT id, tenant_id, product_id, code, name, description, price_cents, currency,
		       billing_interval, billing_interval_count, quota_reset_interval, trial_days,
		       trial_quotas_json, trial_end_behavior, monthly_credits, features_json,
		       quotas_json, per_seat, active, metadata_json
		FROM plans WHERE tenant_id = ? ORDER BY code ASC
	`), tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Plan
	for rows.Next() {
		p, err := scanPlan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *SQLStore) UpsertAddOn(ctx context.Context, tenantID string, a AddOn) (AddOn, error) {
	a.TenantID = tenantID
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return AddOn{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, s.q(`DELETE FROM addons WHERE tenant_id = ? AND id = ?`), tenantID, a.ID); err != nil {
		return AddOn{}, err
	}
	_, err = tx.ExecContext(ctx, s.q(`
		INSERT INTO addons (
			id, tenant_id, code, name, price_cents, currency, billing_interval,
			features_json, quota_deltas_json, monthly_credits, active
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`),
		a.ID, tenantID, a.Code, a.Name, a.PriceCents, a.Currency, string(a.BillingInterval),
		marshalJSON(a.Features, "{}"), marshalJSON(a.QuotaDeltas, "{}"), a.MonthlyCredits, a.Active,
	)
	if err != nil {
		return AddOn{}, err
	}
	if err := tx.Commit(); err != nil {
		return AddOn{}, err
	}
	return cloneAddOn(a), nil
}

func (s *SQLStore) GetAddOn(ctx context.Context, tenantID, id string) (AddOn, error) {
	var a AddOn
	var interval, featJSON, deltaJSON string
	err := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, code, name, price_cents, currency, billing_interval,
		       features_json, quota_deltas_json, monthly_credits, active
		FROM addons WHERE tenant_id = ? AND id = ?
	`), tenantID, id).Scan(
		&a.ID, &a.TenantID, &a.Code, &a.Name, &a.PriceCents, &a.Currency, &interval,
		&featJSON, &deltaJSON, &a.MonthlyCredits, &a.Active,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return AddOn{}, ErrNotFound
		}
		return AddOn{}, err
	}
	a.BillingInterval = BillingInterval(interval)
	if featJSON != "" && featJSON != "{}" {
		_ = json.Unmarshal([]byte(featJSON), &a.Features)
	}
	if deltaJSON != "" && deltaJSON != "{}" {
		_ = json.Unmarshal([]byte(deltaJSON), &a.QuotaDeltas)
	}
	return a, nil
}

func (s *SQLStore) UpsertCoupon(ctx context.Context, tenantID string, c Coupon) (Coupon, error) {
	c.TenantID = tenantID
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Coupon{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, s.q(`DELETE FROM coupons WHERE tenant_id = ? AND code = ?`), tenantID, c.Code); err != nil {
		return Coupon{}, err
	}
	_, err = tx.ExecContext(ctx, s.q(`
		INSERT INTO coupons (
			id, tenant_id, code, kind, percent_off, amount_off_cents, currency,
			duration, duration_cycles, max_redemptions, times_redeemed, expires_at, active
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`),
		c.ID, tenantID, c.Code, string(c.Kind), c.PercentOff, c.AmountOffCents, c.Currency,
		string(c.Duration), c.DurationCycles, c.MaxRedemptions, c.TimesRedeemed, c.ExpiresAt, c.Active,
	)
	if err != nil {
		return Coupon{}, err
	}
	if err := tx.Commit(); err != nil {
		return Coupon{}, err
	}
	return cloneCoupon(c), nil
}

func (s *SQLStore) GetCouponByCode(ctx context.Context, tenantID, code string) (Coupon, error) {
	var c Coupon
	var kind, dur string
	var exp sql.NullTime
	err := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, code, kind, percent_off, amount_off_cents, currency,
		       duration, duration_cycles, max_redemptions, times_redeemed, expires_at, active
		FROM coupons WHERE tenant_id = ? AND code = ?
	`), tenantID, code).Scan(
		&c.ID, &c.TenantID, &c.Code, &kind, &c.PercentOff, &c.AmountOffCents, &c.Currency,
		&dur, &c.DurationCycles, &c.MaxRedemptions, &c.TimesRedeemed, &exp, &c.Active,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Coupon{}, ErrNotFound
		}
		return Coupon{}, err
	}
	c.Kind = CouponKind(kind)
	c.Duration = CouponDuration(dur)
	if exp.Valid {
		t := exp.Time.UTC()
		c.ExpiresAt = &t
	}
	return c, nil
}

// --- Profiles & Payment Methods ---

func (s *SQLStore) UpsertBillingProfile(ctx context.Context, tenantID string, p BillingProfile) (BillingProfile, error) {
	p.TenantID = tenantID
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return BillingProfile{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, s.q(`
		DELETE FROM billing_profiles WHERE tenant_id = ? AND subject_kind = ? AND subject_id = ?
	`), tenantID, string(p.Subject.Kind), p.Subject.ID); err != nil {
		return BillingProfile{}, err
	}
	_, err = tx.ExecContext(ctx, s.q(`
		INSERT INTO billing_profiles (
			id, tenant_id, subject_kind, subject_id, name, legal_name, tax_id,
			email, phone, address, state_reg, municipal_reg, gateway_customer_ids_json
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`),
		p.ID, tenantID, string(p.Subject.Kind), p.Subject.ID, p.Name, p.LegalName, p.TaxID,
		p.Email, p.Phone, p.Address, p.StateReg, p.MunicipalReg, marshalJSON(p.GatewayCustomerIDs, "{}"),
	)
	if err != nil {
		return BillingProfile{}, err
	}
	if err := tx.Commit(); err != nil {
		return BillingProfile{}, err
	}
	return cloneProfile(p), nil
}

func (s *SQLStore) GetBillingProfile(ctx context.Context, tenantID string, subject Subject) (BillingProfile, error) {
	var p BillingProfile
	var sk, gwJSON string
	err := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, subject_kind, subject_id, name, legal_name, tax_id,
		       email, phone, address, state_reg, municipal_reg, gateway_customer_ids_json
		FROM billing_profiles WHERE tenant_id = ? AND subject_kind = ? AND subject_id = ?
	`), tenantID, string(subject.Kind), subject.ID).Scan(
		&p.ID, &p.TenantID, &sk, &p.Subject.ID, &p.Name, &p.LegalName, &p.TaxID,
		&p.Email, &p.Phone, &p.Address, &p.StateReg, &p.MunicipalReg, &gwJSON,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return BillingProfile{}, ErrNotFound
		}
		return BillingProfile{}, err
	}
	p.Subject.Kind = SubjectKind(sk)
	if gwJSON != "" && gwJSON != "{}" {
		_ = json.Unmarshal([]byte(gwJSON), &p.GatewayCustomerIDs)
	}
	return p, nil
}

func (s *SQLStore) AddPaymentMethod(ctx context.Context, tenantID string, pm PaymentMethod) (PaymentMethod, error) {
	pm.TenantID = tenantID
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return PaymentMethod{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if pm.Default {
		if _, err := tx.ExecContext(ctx, s.q(`
			UPDATE payment_methods SET is_default = FALSE
			WHERE tenant_id = ? AND subject_kind = ? AND subject_id = ?
		`), tenantID, string(pm.Subject.Kind), pm.Subject.ID); err != nil {
			return PaymentMethod{}, err
		}
	}
	_, err = tx.ExecContext(ctx, s.q(`
		INSERT INTO payment_methods (
			id, tenant_id, subject_kind, subject_id, gateway, external_id,
			kind, brand, last4, exp_month, exp_year, is_default
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`),
		pm.ID, tenantID, string(pm.Subject.Kind), pm.Subject.ID, pm.Gateway, pm.ExternalID,
		pm.Kind, pm.Brand, pm.Last4, pm.ExpMonth, pm.ExpYear, pm.Default,
	)
	if err != nil {
		return PaymentMethod{}, err
	}
	if err := tx.Commit(); err != nil {
		return PaymentMethod{}, err
	}
	return pm, nil
}

func (s *SQLStore) ListPaymentMethods(ctx context.Context, tenantID string, subject Subject) ([]PaymentMethod, error) {
	rows, err := s.db.QueryContext(ctx, s.q(`
		SELECT id, tenant_id, subject_kind, subject_id, gateway, external_id,
		       kind, brand, last4, exp_month, exp_year, is_default
		FROM payment_methods WHERE tenant_id = ? AND subject_kind = ? AND subject_id = ?
	`), tenantID, string(subject.Kind), subject.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PaymentMethod
	for rows.Next() {
		var pm PaymentMethod
		var sk string
		if err := rows.Scan(
			&pm.ID, &pm.TenantID, &sk, &pm.Subject.ID, &pm.Gateway, &pm.ExternalID,
			&pm.Kind, &pm.Brand, &pm.Last4, &pm.ExpMonth, &pm.ExpYear, &pm.Default,
		); err != nil {
			return nil, err
		}
		pm.Subject.Kind = SubjectKind(sk)
		out = append(out, pm)
	}
	return out, rows.Err()
}

// --- Subscriptions & Trial tracking ---

func (s *SQLStore) SaveSubscription(ctx context.Context, tenantID string, sub Subscription) (Subscription, error) {
	sub.TenantID = tenantID
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Subscription{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, s.q(`DELETE FROM subscriptions WHERE tenant_id = ? AND id = ?`), tenantID, sub.ID); err != nil {
		return Subscription{}, err
	}
	_, err = tx.ExecContext(ctx, s.q(`
		INSERT INTO subscriptions (
			id, tenant_id, subject_kind, subject_id, plan_id, status, gateway, external_id,
			quantity, items_json, coupon_code, current_period_start, current_period_end,
			quota_period_start, quota_period_end, trial_start, trial_end, grace_period_end,
			cancel_at_period_end, canceled_at, metadata_json, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`),
		sub.ID, tenantID, string(sub.Subject.Kind), sub.Subject.ID, sub.PlanID, string(sub.Status), sub.Gateway, sub.ExternalID,
		sub.Quantity, marshalJSON(sub.Items, "[]"), sub.CouponCode, sub.CurrentPeriodStart, sub.CurrentPeriodEnd,
		sub.QuotaPeriodStart, sub.QuotaPeriodEnd, sub.TrialStart, sub.TrialEnd, sub.GracePeriodEnd,
		sub.CancelAtPeriodEnd, sub.CanceledAt, marshalJSON(sub.Metadata, "{}"), sub.CreatedAt, sub.UpdatedAt,
	)
	if err != nil {
		return Subscription{}, err
	}
	if err := tx.Commit(); err != nil {
		return Subscription{}, err
	}
	return cloneSub(sub), nil
}

func (s *SQLStore) GetSubscription(ctx context.Context, tenantID, id string) (Subscription, error) {
	row := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, subject_kind, subject_id, plan_id, status, gateway, external_id,
		       quantity, items_json, coupon_code, current_period_start, current_period_end,
		       quota_period_start, quota_period_end, trial_start, trial_end, grace_period_end,
		       cancel_at_period_end, canceled_at, metadata_json, created_at, updated_at
		FROM subscriptions WHERE tenant_id = ? AND id = ?
	`), tenantID, id)
	sub, err := scanSubscription(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Subscription{}, ErrNotFound
		}
		return Subscription{}, err
	}
	return sub, nil
}

func (s *SQLStore) GetActiveSubscription(ctx context.Context, tenantID string, subject Subject) (Subscription, error) {
	row := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, subject_kind, subject_id, plan_id, status, gateway, external_id,
		       quantity, items_json, coupon_code, current_period_start, current_period_end,
		       quota_period_start, quota_period_end, trial_start, trial_end, grace_period_end,
		       cancel_at_period_end, canceled_at, metadata_json, created_at, updated_at
		FROM subscriptions
		WHERE tenant_id = ? AND subject_kind = ? AND subject_id = ?
		  AND status IN (?, ?, ?)
		ORDER BY created_at DESC
		LIMIT 1
	`), tenantID, string(subject.Kind), subject.ID, string(SubStatusActive), string(SubStatusTrialing), string(SubStatusPastDue))
	sub, err := scanSubscription(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Subscription{}, ErrNotFound
		}
		return Subscription{}, err
	}
	return sub, nil
}

func (s *SQLStore) ListSubscriptions(ctx context.Context, tenantID string) ([]Subscription, error) {
	rows, err := s.db.QueryContext(ctx, s.q(`
		SELECT id, tenant_id, subject_kind, subject_id, plan_id, status, gateway, external_id,
		       quantity, items_json, coupon_code, current_period_start, current_period_end,
		       quota_period_start, quota_period_end, trial_start, trial_end, grace_period_end,
		       cancel_at_period_end, canceled_at, metadata_json, created_at, updated_at
		FROM subscriptions WHERE tenant_id = ?
	`), tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Subscription
	for rows.Next() {
		sub, err := scanSubscription(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, sub)
	}
	return out, rows.Err()
}

func (s *SQLStore) HasUsedTrial(ctx context.Context, tenantID string, subject Subject, planID string) (bool, error) {
	var exists int
	err := s.db.QueryRowContext(ctx, s.q(`
		SELECT 1 FROM trial_redemptions
		WHERE tenant_id = ? AND subject_kind = ? AND subject_id = ? AND plan_id = ?
	`), tenantID, string(subject.Kind), subject.ID, planID).Scan(&exists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (s *SQLStore) MarkTrialUsed(ctx context.Context, tenantID string, subject Subject, planID string) error {
	used, err := s.HasUsedTrial(ctx, tenantID, subject, planID)
	if err != nil || used {
		return err
	}
	_, err = s.db.ExecContext(ctx, s.q(`
		INSERT INTO trial_redemptions (tenant_id, subject_kind, subject_id, plan_id)
		VALUES (?, ?, ?, ?)
	`), tenantID, string(subject.Kind), subject.ID, planID)
	return err
}

// --- Grants & Overrides ---

func (s *SQLStore) SaveGrant(ctx context.Context, tenantID string, g AllowanceGrant) (AllowanceGrant, error) {
	g.TenantID = tenantID
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return AllowanceGrant{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, s.q(`DELETE FROM allowance_grants WHERE tenant_id = ? AND id = ?`), tenantID, g.ID); err != nil {
		return AllowanceGrant{}, err
	}
	_, err = tx.ExecContext(ctx, s.q(`
		INSERT INTO allowance_grants (
			id, tenant_id, subject_kind, subject_id, metric, amount, remaining, reason, expires_at, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`), g.ID, tenantID, string(g.Subject.Kind), g.Subject.ID, g.Metric, g.Amount, g.Remaining, g.Reason, g.ExpiresAt, g.CreatedAt)
	if err != nil {
		return AllowanceGrant{}, err
	}
	if err := tx.Commit(); err != nil {
		return AllowanceGrant{}, err
	}
	return cloneGrant(g), nil
}

func (s *SQLStore) ListGrants(ctx context.Context, tenantID string, subject Subject, metric string) ([]AllowanceGrant, error) {
	query := `
		SELECT id, tenant_id, subject_kind, subject_id, metric, amount, remaining, reason, expires_at, created_at
		FROM allowance_grants
		WHERE tenant_id = ? AND subject_kind = ? AND subject_id = ?`
	args := []any{tenantID, string(subject.Kind), subject.ID}
	if metric != "" {
		query += " AND metric = ?"
		args = append(args, metric)
	}
	rows, err := s.db.QueryContext(ctx, s.q(query), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AllowanceGrant
	for rows.Next() {
		var g AllowanceGrant
		var sk string
		var exp sql.NullTime
		if err := rows.Scan(&g.ID, &g.TenantID, &sk, &g.Subject.ID, &g.Metric, &g.Amount, &g.Remaining, &g.Reason, &exp, &g.CreatedAt); err != nil {
			return nil, err
		}
		g.Subject.Kind = SubjectKind(sk)
		if exp.Valid {
			t := exp.Time.UTC()
			g.ExpiresAt = &t
		}
		out = append(out, g)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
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

func (s *SQLStore) SaveOverride(ctx context.Context, tenantID string, subject Subject, ov EntitlementOverride) error {
	_, err := s.db.ExecContext(ctx, s.q(`
		INSERT INTO entitlements (tenant_id, subject_kind, subject_id, feature, enabled, metric, limit_delta, expires_at, reason)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`), tenantID, string(subject.Kind), subject.ID, ov.Feature, ov.Enabled, ov.Metric, ov.LimitDelta, ov.ExpiresAt, ov.Reason)
	return err
}

func (s *SQLStore) ListOverrides(ctx context.Context, tenantID string, subject Subject) ([]EntitlementOverride, error) {
	rows, err := s.db.QueryContext(ctx, s.q(`
		SELECT feature, enabled, metric, limit_delta, expires_at, reason
		FROM entitlements WHERE tenant_id = ? AND subject_kind = ? AND subject_id = ?
	`), tenantID, string(subject.Kind), subject.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []EntitlementOverride
	for rows.Next() {
		var ov EntitlementOverride
		var enabled sql.NullBool
		var exp sql.NullTime
		if err := rows.Scan(&ov.Feature, &enabled, &ov.Metric, &ov.LimitDelta, &exp, &ov.Reason); err != nil {
			return nil, err
		}
		if enabled.Valid {
			b := enabled.Bool
			ov.Enabled = &b
		}
		if exp.Valid {
			t := exp.Time.UTC()
			ov.ExpiresAt = &t
		}
		out = append(out, ov)
	}
	return out, rows.Err()
}

// --- Invoices, Refunds & Credit Notes ---

func (s *SQLStore) nextSequence(ctx context.Context, tenantID, kind string, year int) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	var last int64
	err = tx.QueryRowContext(ctx, s.q(`
		SELECT last_val FROM billing_sequences WHERE tenant_id = ? AND kind = ? AND year = ?
	`), tenantID, kind, year).Scan(&last)
	if errors.Is(err, sql.ErrNoRows) {
		last = 1
		if _, err := tx.ExecContext(ctx, s.q(`
			INSERT INTO billing_sequences (tenant_id, kind, year, last_val) VALUES (?, ?, ?, ?)
		`), tenantID, kind, year, last); err != nil {
			return 0, err
		}
	} else if err != nil {
		return 0, err
	} else {
		last++
		if _, err := tx.ExecContext(ctx, s.q(`
			UPDATE billing_sequences SET last_val = ? WHERE tenant_id = ? AND kind = ? AND year = ?
		`), last, tenantID, kind, year); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return last, nil
}

func (s *SQLStore) NextInvoiceNumber(ctx context.Context, tenantID string, year int) (string, error) {
	seq, err := s.nextSequence(ctx, tenantID, "invoice", year)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("INV-%04d-%05d", year, seq), nil
}

func (s *SQLStore) NextCreditNoteNumber(ctx context.Context, tenantID string, year int) (string, error) {
	seq, err := s.nextSequence(ctx, tenantID, "credit_note", year)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("CN-%04d-%05d", year, seq), nil
}

func (s *SQLStore) SaveInvoice(ctx context.Context, tenantID string, inv Invoice) (Invoice, error) {
	inv.TenantID = tenantID
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Invoice{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if inv.ExternalID != "" {
		var existingID string
		err := tx.QueryRowContext(ctx, s.q(`
			SELECT id FROM invoices WHERE tenant_id = ? AND external_id = ? LIMIT 1
		`), tenantID, inv.ExternalID).Scan(&existingID)
		if err == nil && existingID != inv.ID {
			return Invoice{}, ErrDuplicateExternalID
		}
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return Invoice{}, err
		}
	}

	if _, err := tx.ExecContext(ctx, s.q(`DELETE FROM invoices WHERE tenant_id = ? AND id = ?`), tenantID, inv.ID); err != nil {
		return Invoice{}, err
	}
	_, err = tx.ExecContext(ctx, s.q(`
		INSERT INTO invoices (
			id, tenant_id, number, subject_kind, subject_id, subscription_id, gateway, external_id,
			status, currency, subtotal_cents, discount_cents, tax_cents, total_cents, paid_cents,
			refunded_cents, lines_json, payment_url, pix_payload, pix_qr_code, boleto_line,
			due_at, paid_at, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`),
		inv.ID, tenantID, inv.Number, string(inv.Subject.Kind), inv.Subject.ID, inv.SubscriptionID, inv.Gateway, inv.ExternalID,
		string(inv.Status), inv.Currency, inv.SubtotalCents, inv.DiscountCents, inv.TaxCents, inv.TotalCents, inv.PaidCents,
		inv.RefundedCents, marshalJSON(inv.Lines, "[]"), inv.PaymentURL, inv.PixPayload, inv.PixQRCode, inv.BoletoLine,
		inv.DueAt, inv.PaidAt, inv.CreatedAt,
	)
	if err != nil {
		return Invoice{}, err
	}
	if err := tx.Commit(); err != nil {
		return Invoice{}, err
	}
	return cloneInvoice(inv), nil
}

func (s *SQLStore) GetInvoice(ctx context.Context, tenantID, id string) (Invoice, error) {
	row := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, number, subject_kind, subject_id, subscription_id, gateway, external_id,
		       status, currency, subtotal_cents, discount_cents, tax_cents, total_cents, paid_cents,
		       refunded_cents, lines_json, payment_url, pix_payload, pix_qr_code, boleto_line,
		       due_at, paid_at, created_at
		FROM invoices WHERE tenant_id = ? AND id = ?
	`), tenantID, id)
	inv, err := scanInvoice(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Invoice{}, ErrNotFound
		}
		return Invoice{}, err
	}
	return inv, nil
}

func (s *SQLStore) GetInvoiceByExternalID(ctx context.Context, tenantID, externalID string) (Invoice, error) {
	row := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, number, subject_kind, subject_id, subscription_id, gateway, external_id,
		       status, currency, subtotal_cents, discount_cents, tax_cents, total_cents, paid_cents,
		       refunded_cents, lines_json, payment_url, pix_payload, pix_qr_code, boleto_line,
		       due_at, paid_at, created_at
		FROM invoices WHERE tenant_id = ? AND external_id = ?
	`), tenantID, externalID)
	inv, err := scanInvoice(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Invoice{}, ErrNotFound
		}
		return Invoice{}, err
	}
	return inv, nil
}

func (s *SQLStore) ListInvoices(ctx context.Context, tenantID string, subject *Subject) ([]Invoice, error) {
	query := `
		SELECT id, tenant_id, number, subject_kind, subject_id, subscription_id, gateway, external_id,
		       status, currency, subtotal_cents, discount_cents, tax_cents, total_cents, paid_cents,
		       refunded_cents, lines_json, payment_url, pix_payload, pix_qr_code, boleto_line,
		       due_at, paid_at, created_at
		FROM invoices WHERE tenant_id = ?`
	args := []any{tenantID}
	if subject != nil {
		query += " AND subject_kind = ? AND subject_id = ?"
		args = append(args, string(subject.Kind), subject.ID)
	}
	query += " ORDER BY created_at DESC"
	rows, err := s.db.QueryContext(ctx, s.q(query), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Invoice
	for rows.Next() {
		inv, err := scanInvoice(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, inv)
	}
	return out, rows.Err()
}

func (s *SQLStore) SaveRefund(ctx context.Context, tenantID string, r Refund) (Refund, error) {
	r.TenantID = tenantID
	_, err := s.db.ExecContext(ctx, s.q(`
		INSERT INTO refunds (id, tenant_id, invoice_id, external_id, amount_cents, reason, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`), r.ID, tenantID, r.InvoiceID, r.ExternalID, r.AmountCents, r.Reason, r.CreatedAt)
	if err != nil {
		return Refund{}, err
	}
	return r, nil
}

func (s *SQLStore) SaveCreditNote(ctx context.Context, tenantID string, cn CreditNote) (CreditNote, error) {
	cn.TenantID = tenantID
	_, err := s.db.ExecContext(ctx, s.q(`
		INSERT INTO credit_notes (id, tenant_id, invoice_id, number, amount_cents, reason, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`), cn.ID, tenantID, cn.InvoiceID, cn.Number, cn.AmountCents, cn.Reason, cn.CreatedAt)
	if err != nil {
		return CreditNote{}, err
	}
	return cn, nil
}

// --- Usage & Audit ---

func (s *SQLStore) SaveUsage(ctx context.Context, tenantID string, u UsageRecord) (UsageRecord, bool, error) {
	u.TenantID = tenantID
	if u.IdempotencyKey != "" {
		row := s.db.QueryRowContext(ctx, s.q(`
			SELECT id, tenant_id, subject_kind, subject_id, actor_id, subscription_id, metric,
			       quantity, credits_charged, unit_cost_cents, resource_type, resource_id,
			       idempotency_key, metadata_json, occurred_at
			FROM usage_logs WHERE tenant_id = ? AND idempotency_key = ? LIMIT 1
		`), tenantID, u.IdempotencyKey)
		existing, err := scanUsage(row)
		if err == nil {
			return existing, false, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return UsageRecord{}, false, err
		}
	}
	_, err := s.db.ExecContext(ctx, s.q(`
		INSERT INTO usage_logs (
			id, tenant_id, subject_kind, subject_id, actor_id, subscription_id, metric,
			quantity, credits_charged, unit_cost_cents, resource_type, resource_id,
			idempotency_key, metadata_json, occurred_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`),
		u.ID, tenantID, string(u.Subject.Kind), u.Subject.ID, u.ActorID, u.SubscriptionID, u.Metric,
		u.Quantity, u.CreditsCharged, u.UnitCostCents, u.ResourceType, u.ResourceID,
		u.IdempotencyKey, marshalJSON(u.Metadata, "{}"), u.OccurredAt,
	)
	if err != nil {
		return UsageRecord{}, false, err
	}
	return cloneUsage(u), true, nil
}

func (s *SQLStore) ListUsage(ctx context.Context, tenantID string, f UsageFilter) ([]UsageRecord, error) {
	where := []string{"tenant_id = ?"}
	args := []any{tenantID}
	if f.Subject != nil {
		where = append(where, "subject_kind = ? AND subject_id = ?")
		args = append(args, string(f.Subject.Kind), f.Subject.ID)
	}
	if f.ActorID != "" {
		where = append(where, "actor_id = ?")
		args = append(args, f.ActorID)
	}
	if f.Metric != "" {
		where = append(where, "metric = ?")
		args = append(args, f.Metric)
	}
	if f.From != nil {
		where = append(where, "occurred_at >= ?")
		args = append(args, *f.From)
	}
	if f.To != nil {
		where = append(where, "occurred_at <= ?")
		args = append(args, *f.To)
	}
	query := `
		SELECT id, tenant_id, subject_kind, subject_id, actor_id, subscription_id, metric,
		       quantity, credits_charged, unit_cost_cents, resource_type, resource_id,
		       idempotency_key, metadata_json, occurred_at
		FROM usage_logs WHERE ` + strings.Join(where, " AND ") + ` ORDER BY occurred_at ASC`
	if f.Limit > 0 {
		query += " LIMIT ?"
		args = append(args, f.Limit)
	}
	rows, err := s.db.QueryContext(ctx, s.q(query), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []UsageRecord
	for rows.Next() {
		u, err := scanUsage(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (s *SQLStore) SumUsageInPeriod(ctx context.Context, tenantID string, subject Subject, metric string, start, end time.Time) (int64, error) {
	var total sql.NullInt64
	err := s.db.QueryRowContext(ctx, s.q(`
		SELECT COALESCE(SUM(quantity), 0)
		FROM usage_logs
		WHERE tenant_id = ? AND subject_kind = ? AND subject_id = ? AND metric = ?
		  AND occurred_at >= ? AND occurred_at < ?
	`), tenantID, string(subject.Kind), subject.ID, metric, start, end).Scan(&total)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	return total.Int64, nil
}

func (s *SQLStore) SaveAudit(ctx context.Context, tenantID string, a AuditEntry) (AuditEntry, error) {
	a.TenantID = tenantID
	_, err := s.db.ExecContext(ctx, s.q(`
		INSERT INTO audit_logs (
			id, tenant_id, subject_kind, subject_id, actor_id, action,
			resource_type, resource_id, reason, before_json, after_json, occurred_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`),
		a.ID, tenantID, string(a.Subject.Kind), a.Subject.ID, a.ActorID, a.Action,
		a.ResourceType, a.ResourceID, a.Reason, marshalJSON(a.Before, "{}"), marshalJSON(a.After, "{}"), a.OccurredAt,
	)
	if err != nil {
		return AuditEntry{}, err
	}
	return cloneAudit(a), nil
}

func (s *SQLStore) ListAudits(ctx context.Context, tenantID string, subject *Subject) ([]AuditEntry, error) {
	query := `
		SELECT id, tenant_id, subject_kind, subject_id, actor_id, action,
		       resource_type, resource_id, reason, before_json, after_json, occurred_at
		FROM audit_logs WHERE tenant_id = ?`
	args := []any{tenantID}
	if subject != nil {
		query += " AND subject_kind = ? AND subject_id = ?"
		args = append(args, string(subject.Kind), subject.ID)
	}
	query += " ORDER BY occurred_at ASC"
	rows, err := s.db.QueryContext(ctx, s.q(query), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AuditEntry
	for rows.Next() {
		var a AuditEntry
		var sk, beforeJSON, afterJSON string
		if err := rows.Scan(
			&a.ID, &a.TenantID, &sk, &a.Subject.ID, &a.ActorID, &a.Action,
			&a.ResourceType, &a.ResourceID, &a.Reason, &beforeJSON, &afterJSON, &a.OccurredAt,
		); err != nil {
			return nil, err
		}
		a.Subject.Kind = SubjectKind(sk)
		if beforeJSON != "" && beforeJSON != "{}" {
			_ = json.Unmarshal([]byte(beforeJSON), &a.Before)
		}
		if afterJSON != "" && afterJSON != "{}" {
			_ = json.Unmarshal([]byte(afterJSON), &a.After)
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// --- Scanners ---

type scanner interface {
	Scan(dest ...any) error
}

func scanPlan(s scanner) (Plan, error) {
	var p Plan
	var bi, qri, teb, tqJSON, featJSON, quotasJSON, metaJSON string
	err := s.Scan(
		&p.ID, &p.TenantID, &p.ProductID, &p.Code, &p.Name, &p.Description, &p.PriceCents, &p.Currency,
		&bi, &p.BillingIntervalCount, &qri, &p.TrialDays,
		&tqJSON, &teb, &p.MonthlyCredits, &featJSON,
		&quotasJSON, &p.PerSeat, &p.Active, &metaJSON,
	)
	if err != nil {
		return Plan{}, err
	}
	p.BillingInterval = BillingInterval(bi)
	p.QuotaResetInterval = BillingInterval(qri)
	p.TrialEndBehavior = TrialEndBehavior(teb)
	if tqJSON != "" && tqJSON != "{}" {
		_ = json.Unmarshal([]byte(tqJSON), &p.TrialQuotas)
	}
	if featJSON != "" && featJSON != "{}" {
		_ = json.Unmarshal([]byte(featJSON), &p.Features)
	}
	if quotasJSON != "" && quotasJSON != "{}" {
		_ = json.Unmarshal([]byte(quotasJSON), &p.Quotas)
	}
	if metaJSON != "" && metaJSON != "{}" {
		_ = json.Unmarshal([]byte(metaJSON), &p.Metadata)
	}
	return p, nil
}

func scanSubscription(s scanner) (Subscription, error) {
	var sub Subscription
	var sk, status, itemsJSON, metaJSON string
	var ts, te, gpe, ca sql.NullTime
	err := s.Scan(
		&sub.ID, &sub.TenantID, &sk, &sub.Subject.ID, &sub.PlanID, &status, &sub.Gateway, &sub.ExternalID,
		&sub.Quantity, &itemsJSON, &sub.CouponCode, &sub.CurrentPeriodStart, &sub.CurrentPeriodEnd,
		&sub.QuotaPeriodStart, &sub.QuotaPeriodEnd, &ts, &te, &gpe,
		&sub.CancelAtPeriodEnd, &ca, &metaJSON, &sub.CreatedAt, &sub.UpdatedAt,
	)
	if err != nil {
		return Subscription{}, err
	}
	sub.Subject.Kind = SubjectKind(sk)
	sub.Status = SubscriptionStatus(status)
	if ts.Valid {
		t := ts.Time.UTC()
		sub.TrialStart = &t
	}
	if te.Valid {
		t := te.Time.UTC()
		sub.TrialEnd = &t
	}
	if gpe.Valid {
		t := gpe.Time.UTC()
		sub.GracePeriodEnd = &t
	}
	if ca.Valid {
		t := ca.Time.UTC()
		sub.CanceledAt = &t
	}
	if itemsJSON != "" && itemsJSON != "[]" {
		_ = json.Unmarshal([]byte(itemsJSON), &sub.Items)
	}
	if metaJSON != "" && metaJSON != "{}" {
		_ = json.Unmarshal([]byte(metaJSON), &sub.Metadata)
	}
	return sub, nil
}

func scanInvoice(s scanner) (Invoice, error) {
	var inv Invoice
	var sk, status, linesJSON string
	var paidAt sql.NullTime
	err := s.Scan(
		&inv.ID, &inv.TenantID, &inv.Number, &sk, &inv.Subject.ID, &inv.SubscriptionID, &inv.Gateway, &inv.ExternalID,
		&status, &inv.Currency, &inv.SubtotalCents, &inv.DiscountCents, &inv.TaxCents, &inv.TotalCents, &inv.PaidCents,
		&inv.RefundedCents, &linesJSON, &inv.PaymentURL, &inv.PixPayload, &inv.PixQRCode, &inv.BoletoLine,
		&inv.DueAt, &paidAt, &inv.CreatedAt,
	)
	if err != nil {
		return Invoice{}, err
	}
	inv.Subject.Kind = SubjectKind(sk)
	inv.Status = InvoiceStatus(status)
	if paidAt.Valid {
		t := paidAt.Time.UTC()
		inv.PaidAt = &t
	}
	if linesJSON != "" && linesJSON != "[]" {
		_ = json.Unmarshal([]byte(linesJSON), &inv.Lines)
	}
	return inv, nil
}

func scanUsage(s scanner) (UsageRecord, error) {
	var u UsageRecord
	var sk, metaJSON string
	err := s.Scan(
		&u.ID, &u.TenantID, &sk, &u.Subject.ID, &u.ActorID, &u.SubscriptionID, &u.Metric,
		&u.Quantity, &u.CreditsCharged, &u.UnitCostCents, &u.ResourceType, &u.ResourceID,
		&u.IdempotencyKey, &metaJSON, &u.OccurredAt,
	)
	if err != nil {
		return UsageRecord{}, err
	}
	u.Subject.Kind = SubjectKind(sk)
	if metaJSON != "" && metaJSON != "{}" {
		_ = json.Unmarshal([]byte(metaJSON), &u.Metadata)
	}
	return u, nil
}
