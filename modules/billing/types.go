package billing

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Sentinel errors returned by billing operations.
var (
	ErrNotFound             = errors.New("billing: not found")
	ErrInvalidInput         = errors.New("billing: invalid input")
	ErrDuplicateExternalID  = errors.New("billing: duplicate external id")
	ErrQuotaExceeded        = errors.New("billing: quota exceeded")
	ErrFeatureDenied        = errors.New("billing: feature denied")
	ErrSubscriptionInactive = errors.New("billing: subscription inactive")
	ErrTrialAlreadyUsed     = errors.New("billing: trial already used")
	ErrCouponInvalid        = errors.New("billing: coupon invalid")
	ErrCouponExpired        = errors.New("billing: coupon expired")
	ErrCouponLimitReached   = errors.New("billing: coupon redemption limit reached")
	ErrGatewayNotConfigured = errors.New("billing: gateway not configured")
	ErrRefundExceedsPaid    = errors.New("billing: refund exceeds paid amount")
)

// Event topics published to runtime/events.Bus.
const (
	EventSubscriptionCreated = "billing.subscription.created"
	EventSubscriptionUpdated = "billing.subscription.updated"
	EventSubscriptionPastDue = "billing.subscription.past_due"
	EventSubscriptionCanceled = "billing.subscription.canceled"
	EventInvoiceCreated      = "billing.invoice.created"
	EventInvoicePaid         = "billing.invoice.paid"
	EventPaymentFailed       = "billing.payment.failed"
	EventQuotaSoftExceeded   = "billing.quota.soft_exceeded"
	EventQuotaExceeded       = "billing.quota.exceeded"
	EventUsageRecorded       = "billing.usage.recorded"
	EventRefundCreated       = "billing.refund.created"
)

// SubjectKind identifies the billable entity type.
type SubjectKind string

const (
	SubjectAccount SubjectKind = "account"
	SubjectUser    SubjectKind = "user"
	SubjectCustom  SubjectKind = "custom"
)

// Subject represents a polymorphic billable entity (account/team, individual user, or custom).
type Subject struct {
	Kind SubjectKind `json:"kind"`
	ID   string      `json:"id"`
}

// Validate checks that the subject has a valid kind and non-empty ID.
func (s Subject) Validate() error {
	switch s.Kind {
	case SubjectAccount, SubjectUser, SubjectCustom:
	default:
		return fmt.Errorf("%w: invalid subject kind %q", ErrInvalidInput, s.Kind)
	}
	if strings.TrimSpace(s.ID) == "" {
		return fmt.Errorf("%w: subject id is required", ErrInvalidInput)
	}
	return nil
}

// Key returns a deterministic string key for map indexing.
func (s Subject) Key() string {
	return string(s.Kind) + ":" + s.ID
}

// BillingInterval represents the recurrence cadence of a plan, add-on, or quota reset.
type BillingInterval string

const (
	IntervalDay        BillingInterval = "day"
	IntervalWeek       BillingInterval = "week"
	IntervalMonth      BillingInterval = "month"
	IntervalQuarter    BillingInterval = "quarter"
	IntervalSemiannual BillingInterval = "semiannual"
	IntervalYear       BillingInterval = "year"
	IntervalCustom     BillingInterval = "custom"
	IntervalLifetime   BillingInterval = "lifetime"
)

// AdvancePeriod calculates the end of a billing/quota cycle starting at start.
func AdvancePeriod(start time.Time, interval BillingInterval, count int) time.Time {
	if count <= 0 {
		count = 1
	}
	switch interval {
	case IntervalDay:
		return start.AddDate(0, 0, count)
	case IntervalWeek:
		return start.AddDate(0, 0, 7*count)
	case IntervalMonth:
		return start.AddDate(0, count, 0)
	case IntervalQuarter:
		return start.AddDate(0, 3*count, 0)
	case IntervalSemiannual:
		return start.AddDate(0, 6*count, 0)
	case IntervalYear:
		return start.AddDate(count, 0, 0)
	case IntervalCustom:
		return start.AddDate(0, 0, count)
	case IntervalLifetime:
		return start.AddDate(100, 0, 0)
	default:
		return start.AddDate(0, count, 0)
	}
}

// QuotaPolicy controls how quota exhaustion is handled.
type QuotaPolicy string

const (
	QuotaHardCap QuotaPolicy = "hard_cap"
	QuotaSoftCap QuotaPolicy = "soft_cap"
	QuotaOverage QuotaPolicy = "overage"
)

// TrialEndBehavior defines what happens when a trial period ends without payment.
type TrialEndBehavior string

const (
	TrialEndDowngradeFree TrialEndBehavior = "downgrade_free"
	TrialEndExpire        TrialEndBehavior = "expire"
	TrialEndCharge        TrialEndBehavior = "charge"
)

// FeatureScope defines where a feature flag is evaluated in polymorphic models.
type FeatureScope string

const (
	ScopeAccountOnly FeatureScope = "account_only"
	ScopeUserOnly    FeatureScope = "user_only"
	ScopeEither      FeatureScope = "either"
)

// QuotaSource defines which subject(s) provide quota/credits in polymorphic models.
type QuotaSource string

const (
	QuotaSourceAccountOnly     QuotaSource = "account_only"
	QuotaSourceUserOnly        QuotaSource = "user_only"
	QuotaSourceUserThenAccount QuotaSource = "user_then_account"
	QuotaSourceAccountThenUser QuotaSource = "account_then_user"
)

// Product groups related billing plans.
type Product struct {
	ID          string            `json:"id"`
	TenantID    string            `json:"tenant_id"`
	Code        string            `json:"code"`
	Name        string            `json:"name"`
	Description string            `json:"description,omitempty"`
	Active      bool              `json:"active"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// QuotaRule configures a metered limit for a metric. Limit == -1 means unlimited.
type QuotaRule struct {
	Metric           string          `json:"metric"`
	Limit            int64           `json:"limit"`
	ResetInterval    BillingInterval `json:"reset_interval,omitempty"`
	Policy           QuotaPolicy     `json:"policy"`
	OverageUnitCents int64           `json:"overage_unit_cents,omitempty"`
	Rollover         bool            `json:"rollover,omitempty"`
}

// Plan represents a subscription tier (PriceCents == 0 is a native Free Tier without gateway).
type Plan struct {
	ID                   string               `json:"id"`
	TenantID             string               `json:"tenant_id"`
	ProductID            string               `json:"product_id,omitempty"`
	Code                 string               `json:"code"`
	Name                 string               `json:"name"`
	Description          string               `json:"description,omitempty"`
	PriceCents           int64                `json:"price_cents"`
	Currency             string               `json:"currency"`
	BillingInterval      BillingInterval      `json:"billing_interval"`
	BillingIntervalCount int                  `json:"billing_interval_count,omitempty"`
	QuotaResetInterval   BillingInterval      `json:"quota_reset_interval,omitempty"`
	TrialDays            int                  `json:"trial_days,omitempty"`
	TrialQuotas          map[string]int64     `json:"trial_quotas,omitempty"`
	TrialEndBehavior     TrialEndBehavior     `json:"trial_end_behavior,omitempty"`
	MonthlyCredits       int64                `json:"monthly_credits,omitempty"`
	Features             map[string]bool      `json:"features,omitempty"`
	Quotas               map[string]QuotaRule `json:"quotas,omitempty"`
	PerSeat              bool                 `json:"per_seat,omitempty"`
	Active               bool                 `json:"active"`
	Metadata             map[string]string    `json:"metadata,omitempty"`
}

// AddOn represents an optional recurring or usage-expanding item attached to a subscription.
type AddOn struct {
	ID              string           `json:"id"`
	TenantID        string           `json:"tenant_id"`
	Code            string           `json:"code"`
	Name            string           `json:"name"`
	PriceCents      int64            `json:"price_cents"`
	Currency        string           `json:"currency"`
	BillingInterval BillingInterval  `json:"billing_interval"`
	Features        map[string]bool  `json:"features,omitempty"`
	QuotaDeltas     map[string]int64 `json:"quota_deltas,omitempty"`
	MonthlyCredits  int64            `json:"monthly_credits,omitempty"`
	Active          bool             `json:"active"`
}

// BillingProfile stores fiscal and contact data for a billable subject (PCI-safe).
type BillingProfile struct {
	ID                 string            `json:"id"`
	TenantID           string            `json:"tenant_id"`
	Subject            Subject           `json:"subject"`
	Name               string            `json:"name"`
	LegalName          string            `json:"legal_name,omitempty"`
	TaxID              string            `json:"tax_id,omitempty"`
	Email              string            `json:"email,omitempty"`
	Phone              string            `json:"phone,omitempty"`
	Address            string            `json:"address,omitempty"`
	StateReg           string            `json:"state_reg,omitempty"`
	MunicipalReg       string            `json:"municipal_reg,omitempty"`
	GatewayCustomerIDs map[string]string `json:"gateway_customer_ids,omitempty"`
}

// PaymentMethod stores PCI-safe tokenized payment method metadata.
type PaymentMethod struct {
	ID         string  `json:"id"`
	TenantID   string  `json:"tenant_id"`
	Subject    Subject `json:"subject"`
	Gateway    string  `json:"gateway"`
	ExternalID string  `json:"external_id"`
	Kind       string  `json:"kind"` // pix, boleto, card
	Brand      string  `json:"brand,omitempty"`
	Last4      string  `json:"last4,omitempty"`
	ExpMonth   int     `json:"exp_month,omitempty"`
	ExpYear    int     `json:"exp_year,omitempty"`
	Default    bool    `json:"default"`
}

// SubscriptionStatus represents the lifecycle state of a subscription.
type SubscriptionStatus string

const (
	SubStatusTrialing   SubscriptionStatus = "trialing"
	SubStatusActive     SubscriptionStatus = "active"
	SubStatusPastDue    SubscriptionStatus = "past_due"
	SubStatusPaused     SubscriptionStatus = "paused"
	SubStatusCanceled   SubscriptionStatus = "canceled"
	SubStatusExpired    SubscriptionStatus = "expired"
	SubStatusIncomplete SubscriptionStatus = "incomplete"
)

// SubscriptionItem represents an add-on attached to a subscription.
type SubscriptionItem struct {
	AddOnID        string `json:"addon_id"`
	Quantity       int64  `json:"quantity"`
	UnitPriceCents int64  `json:"unit_price_cents"`
}

// Subscription represents a subject's active or historical plan enrollment.
type Subscription struct {
	ID                 string             `json:"id"`
	TenantID           string             `json:"tenant_id"`
	Subject            Subject            `json:"subject"`
	PlanID             string             `json:"plan_id"`
	Status             SubscriptionStatus `json:"status"`
	Gateway            string             `json:"gateway,omitempty"`
	ExternalID         string             `json:"external_id,omitempty"`
	Quantity           int64              `json:"quantity"`
	Items              []SubscriptionItem `json:"items,omitempty"`
	CouponCode         string             `json:"coupon_code,omitempty"`
	CurrentPeriodStart time.Time          `json:"current_period_start"`
	CurrentPeriodEnd   time.Time          `json:"current_period_end"`
	QuotaPeriodStart   time.Time          `json:"quota_period_start"`
	QuotaPeriodEnd     time.Time          `json:"quota_period_end"`
	TrialStart         *time.Time         `json:"trial_start,omitempty"`
	TrialEnd           *time.Time         `json:"trial_end,omitempty"`
	GracePeriodEnd     *time.Time         `json:"grace_period_end,omitempty"`
	CancelAtPeriodEnd  bool               `json:"cancel_at_period_end,omitempty"`
	CanceledAt         *time.Time         `json:"canceled_at,omitempty"`
	Metadata           map[string]string  `json:"metadata,omitempty"`
	CreatedAt          time.Time          `json:"created_at"`
	UpdatedAt          time.Time          `json:"updated_at"`
}

// AllowanceGrant represents a free or promotional quota grant consumed before plan allowances (FIFO by expiry).
type AllowanceGrant struct {
	ID        string     `json:"id"`
	TenantID  string     `json:"tenant_id"`
	Subject   Subject    `json:"subject"`
	Metric    string     `json:"metric"`
	Amount    int64      `json:"amount"`
	Remaining int64      `json:"remaining"`
	Reason    string     `json:"reason,omitempty"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

// EntitlementOverride allows per-subject feature or quota adjustments.
type EntitlementOverride struct {
	Feature    string     `json:"feature,omitempty"`
	Enabled    *bool      `json:"enabled,omitempty"`
	Metric     string     `json:"metric,omitempty"`
	LimitDelta int64      `json:"limit_delta,omitempty"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	Reason     string     `json:"reason,omitempty"`
}

// InvoiceStatus represents the payment state of an invoice.
type InvoiceStatus string

const (
	InvoiceDraft             InvoiceStatus = "draft"
	InvoiceOpen              InvoiceStatus = "open"
	InvoicePaid              InvoiceStatus = "paid"
	InvoiceVoid              InvoiceStatus = "void"
	InvoiceUncollectible     InvoiceStatus = "uncollectible"
	InvoiceRefunded          InvoiceStatus = "refunded"
	InvoicePartiallyRefunded InvoiceStatus = "partially_refunded"
)

// InvoiceLineKind categorizes an invoice line item.
type InvoiceLineKind string

const (
	LineSubscription InvoiceLineKind = "subscription"
	LineAddOn        InvoiceLineKind = "addon"
	LineOverage      InvoiceLineKind = "overage"
	LineOneTime      InvoiceLineKind = "one_time"
	LineProration    InvoiceLineKind = "proration"
	LineDiscount     InvoiceLineKind = "discount"
	LineTax          InvoiceLineKind = "tax"
)

// InvoiceLine represents a single line item on an invoice.
type InvoiceLine struct {
	Description    string          `json:"description"`
	Quantity       int64           `json:"quantity"`
	UnitPriceCents int64           `json:"unit_price_cents"`
	TotalCents     int64           `json:"total_cents"`
	Kind           InvoiceLineKind `json:"kind"`
}

// Invoice represents a billing document issued to a subject.
type Invoice struct {
	ID             string        `json:"id"`
	TenantID       string        `json:"tenant_id"`
	Number         string        `json:"number"`
	Subject        Subject       `json:"subject"`
	SubscriptionID string        `json:"subscription_id,omitempty"`
	Gateway        string        `json:"gateway,omitempty"`
	ExternalID     string        `json:"external_id,omitempty"`
	Status         InvoiceStatus `json:"status"`
	Currency       string        `json:"currency"`
	SubtotalCents  int64         `json:"subtotal_cents"`
	DiscountCents  int64         `json:"discount_cents"`
	TaxCents       int64         `json:"tax_cents"`
	TotalCents     int64         `json:"total_cents"`
	PaidCents      int64         `json:"paid_cents"`
	RefundedCents  int64         `json:"refunded_cents"`
	Lines          []InvoiceLine `json:"lines,omitempty"`
	PaymentURL     string        `json:"payment_url,omitempty"`
	PixPayload     string        `json:"pix_payload,omitempty"`
	PixQRCode      string        `json:"pix_qr_code,omitempty"`
	BoletoLine     string        `json:"boleto_line,omitempty"`
	DueAt          time.Time     `json:"due_at"`
	PaidAt         *time.Time    `json:"paid_at,omitempty"`
	CreatedAt      time.Time     `json:"created_at"`
}

// Refund records a full or partial refund against a paid invoice.
type Refund struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	InvoiceID   string    `json:"invoice_id"`
	ExternalID  string    `json:"external_id,omitempty"`
	AmountCents int64     `json:"amount_cents"`
	Reason      string    `json:"reason,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// CreditNote represents a fiscal/accounting credit note issued upon refund.
type CreditNote struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	InvoiceID   string    `json:"invoice_id"`
	Number      string    `json:"number"`
	AmountCents int64     `json:"amount_cents"`
	Reason      string    `json:"reason,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// CouponKind defines whether a coupon applies a percentage or fixed amount discount.
type CouponKind string

const (
	CouponPercent CouponKind = "percent"
	CouponFixed   CouponKind = "fixed"
)

// CouponDuration defines how long a coupon remains active on a subscription.
type CouponDuration string

const (
	CouponOnce      CouponDuration = "once"
	CouponRepeating CouponDuration = "repeating"
	CouponForever   CouponDuration = "forever"
)

// Coupon represents a discount code.
type Coupon struct {
	ID             string         `json:"id"`
	TenantID       string         `json:"tenant_id"`
	Code           string         `json:"code"`
	Kind           CouponKind     `json:"kind"`
	PercentOff     int            `json:"percent_off,omitempty"`
	AmountOffCents int64          `json:"amount_off_cents,omitempty"`
	Currency       string         `json:"currency,omitempty"`
	Duration       CouponDuration `json:"duration"`
	DurationCycles int            `json:"duration_cycles,omitempty"`
	MaxRedemptions int            `json:"max_redemptions,omitempty"`
	TimesRedeemed  int            `json:"times_redeemed,omitempty"`
	ExpiresAt      *time.Time     `json:"expires_at,omitempty"`
	Active         bool           `json:"active"`
}

// UsageRecord logs a metered consumption event with both payer (Subject) and consumer (ActorID).
type UsageRecord struct {
	ID             string            `json:"id"`
	TenantID       string            `json:"tenant_id"`
	Subject        Subject           `json:"subject"`
	ActorID        string            `json:"actor_id,omitempty"`
	SubscriptionID string            `json:"subscription_id,omitempty"`
	Metric         string            `json:"metric"`
	Quantity       int64             `json:"quantity"`
	CreditsCharged int64             `json:"credits_charged,omitempty"`
	UnitCostCents  int64             `json:"unit_cost_cents,omitempty"`
	ResourceType   string            `json:"resource_type,omitempty"`
	ResourceID     string            `json:"resource_id,omitempty"`
	IdempotencyKey string            `json:"idempotency_key,omitempty"`
	Metadata       map[string]string `json:"metadata,omitempty"`
	OccurredAt     time.Time         `json:"occurred_at"`
}

// UsageFilter filters usage records for listing or summarization.
type UsageFilter struct {
	Subject *Subject   `json:"subject,omitempty"`
	ActorID string     `json:"actor_id,omitempty"`
	Metric  string     `json:"metric,omitempty"`
	From    *time.Time `json:"from,omitempty"`
	To      *time.Time `json:"to,omitempty"`
	Limit   int        `json:"limit,omitempty"`
}

// UsageSummaryBucket aggregates usage metrics by day, month, actor, or metric.
type UsageSummaryBucket struct {
	Key            string `json:"key"`
	TotalQuantity  int64  `json:"total_quantity"`
	TotalCredits   int64  `json:"total_credits"`
	TotalCostCents int64  `json:"total_cost_cents"`
	Count          int64  `json:"count"`
}

// AuditEntry records a financial or entitlement change for compliance and traceability.
type AuditEntry struct {
	ID           string         `json:"id"`
	TenantID     string         `json:"tenant_id"`
	Subject      Subject        `json:"subject"`
	ActorID      string         `json:"actor_id,omitempty"`
	Action       string         `json:"action"`
	ResourceType string         `json:"resource_type"`
	ResourceID   string         `json:"resource_id"`
	Reason       string         `json:"reason,omitempty"`
	Before       map[string]any `json:"before,omitempty"`
	After        map[string]any `json:"after,omitempty"`
	OccurredAt   time.Time      `json:"occurred_at"`
}

// QuotaStatus reports current consumption and remaining allowance for a metric.
type QuotaStatus struct {
	Metric         string      `json:"metric"`
	Limit          int64       `json:"limit"`
	Used           int64       `json:"used"`
	Remaining      int64       `json:"remaining"`
	GrantRemaining int64       `json:"grant_remaining"`
	Policy         QuotaPolicy `json:"policy"`
	ResetAt        time.Time   `json:"reset_at"`
}

// BillingOverview provides a consolidated snapshot of a subject's billing state.
type BillingOverview struct {
	Subject                Subject                `json:"subject"`
	Subscription           *Subscription          `json:"subscription,omitempty"`
	Plan                   *Plan                  `json:"plan,omitempty"`
	InGracePeriod          bool                   `json:"in_grace_period"`
	Quotas                 map[string]QuotaStatus `json:"quotas,omitempty"`
	Features               map[string]bool        `json:"features,omitempty"`
	RecentInvoices         []Invoice              `json:"recent_invoices,omitempty"`
	NextInvoicePreviewCents int64                 `json:"next_invoice_preview_cents"`
}

// ConsumeRequest describes a quota consumption operation.
type ConsumeRequest struct {
	Metric         string            `json:"metric"`
	Quantity       int64             `json:"quantity"`
	CreditsPerUnit int64             `json:"credits_per_unit,omitempty"`
	ResourceType   string            `json:"resource_type,omitempty"`
	ResourceID     string            `json:"resource_id,omitempty"`
	IdempotencyKey string            `json:"idempotency_key,omitempty"`
	Metadata       map[string]string `json:"metadata,omitempty"`
}

// ConsumeResult reports the outcome of a ConsumeQuota call.
type ConsumeResult struct {
	Record         UsageRecord `json:"record"`
	FromGrants     int64       `json:"from_grants"`
	FromPlan       int64       `json:"from_plan"`
	CreditsCharged int64       `json:"credits_charged"`
	OverageUnits   int64       `json:"overage_units"`
	OverageCents   int64       `json:"overage_cents"`
	SoftExceeded   bool        `json:"soft_exceeded"`
}
