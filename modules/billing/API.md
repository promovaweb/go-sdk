# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/billing`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 57 tipo(s), 14 função(ões), 120 método(s), 11 constante(s), 13 variável(is)

## Pacote `billing`

```go
import "github.com/promovaweb/go-sdk/modules/billing"
```

Package billing provides a complete headless, multi-tenant financial suite
for subscriptions, one-time purchases, add-ons, trials, free tiers, allowance
grants, entitlements, quota enforcement, usage logging, own invoices (with
print-ready HTML), refunds, coupons, financial audit trails, and polymorphic
billable subjects (account, user, or mixed models).

All monetary values are represented strictly in int64 cents to avoid floating-
point rounding errors. All Service operations are fail-closed and require a
valid tenant in the context via core/tenant.

### Constantes

- `EventInvoiceCreated` = `"billing.invoice.created"`: Event topics published to runtime/events.Bus.
- `EventInvoicePaid` = `"billing.invoice.paid"`: Event topics published to runtime/events.Bus.
- `EventPaymentFailed` = `"billing.payment.failed"`: Event topics published to runtime/events.Bus.
- `EventQuotaExceeded` = `"billing.quota.exceeded"`: Event topics published to runtime/events.Bus.
- `EventQuotaSoftExceeded` = `"billing.quota.soft_exceeded"`: Event topics published to runtime/events.Bus.
- `EventRefundCreated` = `"billing.refund.created"`: Event topics published to runtime/events.Bus.
- `EventSubscriptionCanceled` = `"billing.subscription.canceled"`: Event topics published to runtime/events.Bus.
- `EventSubscriptionCreated` = `"billing.subscription.created"`: Event topics published to runtime/events.Bus.
- `EventSubscriptionPastDue` = `"billing.subscription.past_due"`: Event topics published to runtime/events.Bus.
- `EventSubscriptionUpdated` = `"billing.subscription.updated"`: Event topics published to runtime/events.Bus.
- `EventUsageRecorded` = `"billing.usage.recorded"`: Event topics published to runtime/events.Bus.

### Variáveis e Erros

- `ErrCouponExpired`: Sentinel errors returned by billing operations.
- `ErrCouponInvalid`: Sentinel errors returned by billing operations.
- `ErrCouponLimitReached`: Sentinel errors returned by billing operations.
- `ErrDuplicateExternalID`: Sentinel errors returned by billing operations.
- `ErrFeatureDenied`: Sentinel errors returned by billing operations.
- `ErrGatewayNotConfigured`: Sentinel errors returned by billing operations.
- `ErrInvalidInput`: Sentinel errors returned by billing operations.
- `ErrNilDB`: ErrNilDB is returned when NewSQLStore receives a nil *sql.DB.
- `ErrNotFound`: Sentinel errors returned by billing operations.
- `ErrQuotaExceeded`: Sentinel errors returned by billing operations.
- `ErrRefundExceedsPaid`: Sentinel errors returned by billing operations.
- `ErrSubscriptionInactive`: Sentinel errors returned by billing operations.
- `ErrTrialAlreadyUsed`: Sentinel errors returned by billing operations.

### Funções

```go
func AdvancePeriod(start time.Time, interval BillingInterval, count int) time.Time
```

- **Parâmetros:** `start time.Time`, `interval BillingInterval`, `count int`
- **Retornos:** `time.Time`

AdvancePeriod calculates the end of a billing/quota cycle starting at start.

```go
func FormatCents(cents int64, currency string) string
```

- **Parâmetros:** `cents int64`, `currency string`
- **Retornos:** `string`

FormatCents formats an int64 cent value into a human-readable currency string
without using floating-point arithmetic.

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations returns an fs.FS containing the embedded SQL migration files
compatible with infra/db.Migrator.

```go
func RenderInvoiceHTML(inv Invoice, profile *BillingProfile, issuerName string) (string, error)
```

- **Parâmetros:** `inv Invoice`, `profile *BillingProfile`, `issuerName string`
- **Retornos:** `string`, `error`

RenderInvoiceHTML renders a clean, responsive HTML document with @page CSS
ready to be converted to PDF by a browser rendering engine.

### Tipos

#### `type AddOn` (struct)

```go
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
```

AddOn represents an optional recurring or usage-expanding item attached to a subscription.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Code` (`string`) — tag ``json:"code"``
- `Name` (`string`) — tag ``json:"name"``
- `PriceCents` (`int64`) — tag ``json:"price_cents"``
- `Currency` (`string`) — tag ``json:"currency"``
- `BillingInterval` (`BillingInterval`) — tag ``json:"billing_interval"``
- `Features` (`map[string]bool`) — tag ``json:"features,omitempty"``
- `QuotaDeltas` (`map[string]int64`) — tag ``json:"quota_deltas,omitempty"``
- `MonthlyCredits` (`int64`) — tag ``json:"monthly_credits,omitempty"``
- `Active` (`bool`) — tag ``json:"active"``

#### `type AllowanceGrant` (struct)

```go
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
```

AllowanceGrant represents a free or promotional quota grant consumed before plan allowances (FIFO by expiry).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Subject` (`Subject`) — tag ``json:"subject"``
- `Metric` (`string`) — tag ``json:"metric"``
- `Amount` (`int64`) — tag ``json:"amount"``
- `Remaining` (`int64`) — tag ``json:"remaining"``
- `Reason` (`string`) — tag ``json:"reason,omitempty"``
- `ExpiresAt` (`*time.Time`) — tag ``json:"expires_at,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``

#### `type AuditEntry` (struct)

```go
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
```

AuditEntry records a financial or entitlement change for compliance and traceability.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Subject` (`Subject`) — tag ``json:"subject"``
- `ActorID` (`string`) — tag ``json:"actor_id,omitempty"``
- `Action` (`string`) — tag ``json:"action"``
- `ResourceType` (`string`) — tag ``json:"resource_type"``
- `ResourceID` (`string`) — tag ``json:"resource_id"``
- `Reason` (`string`) — tag ``json:"reason,omitempty"``
- `Before` (`map[string]any`) — tag ``json:"before,omitempty"``
- `After` (`map[string]any`) — tag ``json:"after,omitempty"``
- `OccurredAt` (`time.Time`) — tag ``json:"occurred_at"``

#### `type BillingInterval` (named)

```go
type BillingInterval string
```

BillingInterval represents the recurrence cadence of a plan, add-on, or quota reset.

#### `type BillingOverview` (struct)

```go
type BillingOverview struct {
	Subject                 Subject                `json:"subject"`
	Subscription            *Subscription          `json:"subscription,omitempty"`
	Plan                    *Plan                  `json:"plan,omitempty"`
	InGracePeriod           bool                   `json:"in_grace_period"`
	Quotas                  map[string]QuotaStatus `json:"quotas,omitempty"`
	Features                map[string]bool        `json:"features,omitempty"`
	RecentInvoices          []Invoice              `json:"recent_invoices,omitempty"`
	NextInvoicePreviewCents int64                  `json:"next_invoice_preview_cents"`
}
```

BillingOverview provides a consolidated snapshot of a subject's billing state.

**Campos:**

- `Subject` (`Subject`) — tag ``json:"subject"``
- `Subscription` (`*Subscription`) — tag ``json:"subscription,omitempty"``
- `Plan` (`*Plan`) — tag ``json:"plan,omitempty"``
- `InGracePeriod` (`bool`) — tag ``json:"in_grace_period"``
- `Quotas` (`map[string]QuotaStatus`) — tag ``json:"quotas,omitempty"``
- `Features` (`map[string]bool`) — tag ``json:"features,omitempty"``
- `RecentInvoices` (`[]Invoice`) — tag ``json:"recent_invoices,omitempty"``
- `NextInvoicePreviewCents` (`int64`) — tag ``json:"next_invoice_preview_cents"``

#### `type BillingProfile` (struct)

```go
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
```

BillingProfile stores fiscal and contact data for a billable subject (PCI-safe).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Subject` (`Subject`) — tag ``json:"subject"``
- `Name` (`string`) — tag ``json:"name"``
- `LegalName` (`string`) — tag ``json:"legal_name,omitempty"``
- `TaxID` (`string`) — tag ``json:"tax_id,omitempty"``
- `Email` (`string`) — tag ``json:"email,omitempty"``
- `Phone` (`string`) — tag ``json:"phone,omitempty"``
- `Address` (`string`) — tag ``json:"address,omitempty"``
- `StateReg` (`string`) — tag ``json:"state_reg,omitempty"``
- `MunicipalReg` (`string`) — tag ``json:"municipal_reg,omitempty"``
- `GatewayCustomerIDs` (`map[string]string`) — tag ``json:"gateway_customer_ids,omitempty"``

#### `type ChangePlanResult` (struct)

```go
type ChangePlanResult struct {
	Subscription   Subscription `json:"subscription"`
	ProrationCents int64        `json:"proration_cents"`
	Invoice        *Invoice     `json:"invoice,omitempty"`
}
```

ChangePlanResult reports the updated subscription and the int64 proration delta in cents
(positive means additional charge for upgrade, negative means credit for downgrade).

**Campos:**

- `Subscription` (`Subscription`) — tag ``json:"subscription"``
- `ProrationCents` (`int64`) — tag ``json:"proration_cents"``
- `Invoice` (`*Invoice`) — tag ``json:"invoice,omitempty"``

#### `type CheckoutRequest` (struct)

```go
type CheckoutRequest struct {
	CustomerID  string            `json:"customer_id"`
	AmountCents int64             `json:"amount_cents"`
	Currency    string            `json:"currency"`
	Description string            `json:"description"`
	InvoiceID   string            `json:"invoice_id,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}
```

CheckoutRequest represents a one-time or initial payment checkout request.

**Campos:**

- `CustomerID` (`string`) — tag ``json:"customer_id"``
- `AmountCents` (`int64`) — tag ``json:"amount_cents"``
- `Currency` (`string`) — tag ``json:"currency"``
- `Description` (`string`) — tag ``json:"description"``
- `InvoiceID` (`string`) — tag ``json:"invoice_id,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``

#### `type CheckoutResult` (struct)

```go
type CheckoutResult struct {
	ExternalID string `json:"external_id"`
	PaymentURL string `json:"payment_url,omitempty"`
	PixPayload string `json:"pix_payload,omitempty"`
	PixQRCode  string `json:"pix_qr_code,omitempty"`
	BoletoLine string `json:"boleto_line,omitempty"`
}
```

CheckoutResult holds payment instructions returned by a gateway.

**Campos:**

- `ExternalID` (`string`) — tag ``json:"external_id"``
- `PaymentURL` (`string`) — tag ``json:"payment_url,omitempty"``
- `PixPayload` (`string`) — tag ``json:"pix_payload,omitempty"``
- `PixQRCode` (`string`) — tag ``json:"pix_qr_code,omitempty"``
- `BoletoLine` (`string`) — tag ``json:"boleto_line,omitempty"``

#### `type ConsumeRequest` (struct)

```go
type ConsumeRequest struct {
	Metric         string            `json:"metric"`
	Quantity       int64             `json:"quantity"`
	CreditsPerUnit int64             `json:"credits_per_unit,omitempty"`
	ResourceType   string            `json:"resource_type,omitempty"`
	ResourceID     string            `json:"resource_id,omitempty"`
	IdempotencyKey string            `json:"idempotency_key,omitempty"`
	Metadata       map[string]string `json:"metadata,omitempty"`
}
```

ConsumeRequest describes a quota consumption operation.

**Campos:**

- `Metric` (`string`) — tag ``json:"metric"``
- `Quantity` (`int64`) — tag ``json:"quantity"``
- `CreditsPerUnit` (`int64`) — tag ``json:"credits_per_unit,omitempty"``
- `ResourceType` (`string`) — tag ``json:"resource_type,omitempty"``
- `ResourceID` (`string`) — tag ``json:"resource_id,omitempty"``
- `IdempotencyKey` (`string`) — tag ``json:"idempotency_key,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``

#### `type ConsumeResult` (struct)

```go
type ConsumeResult struct {
	Record         UsageRecord `json:"record"`
	FromGrants     int64       `json:"from_grants"`
	FromPlan       int64       `json:"from_plan"`
	CreditsCharged int64       `json:"credits_charged"`
	OverageUnits   int64       `json:"overage_units"`
	OverageCents   int64       `json:"overage_cents"`
	SoftExceeded   bool        `json:"soft_exceeded"`
}
```

ConsumeResult reports the outcome of a ConsumeQuota call.

**Campos:**

- `Record` (`UsageRecord`) — tag ``json:"record"``
- `FromGrants` (`int64`) — tag ``json:"from_grants"``
- `FromPlan` (`int64`) — tag ``json:"from_plan"``
- `CreditsCharged` (`int64`) — tag ``json:"credits_charged"``
- `OverageUnits` (`int64`) — tag ``json:"overage_units"``
- `OverageCents` (`int64`) — tag ``json:"overage_cents"``
- `SoftExceeded` (`bool`) — tag ``json:"soft_exceeded"``

#### `type Coupon` (struct)

```go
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
```

Coupon represents a discount code.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Code` (`string`) — tag ``json:"code"``
- `Kind` (`CouponKind`) — tag ``json:"kind"``
- `PercentOff` (`int`) — tag ``json:"percent_off,omitempty"``
- `AmountOffCents` (`int64`) — tag ``json:"amount_off_cents,omitempty"``
- `Currency` (`string`) — tag ``json:"currency,omitempty"``
- `Duration` (`CouponDuration`) — tag ``json:"duration"``
- `DurationCycles` (`int`) — tag ``json:"duration_cycles,omitempty"``
- `MaxRedemptions` (`int`) — tag ``json:"max_redemptions,omitempty"``
- `TimesRedeemed` (`int`) — tag ``json:"times_redeemed,omitempty"``
- `ExpiresAt` (`*time.Time`) — tag ``json:"expires_at,omitempty"``
- `Active` (`bool`) — tag ``json:"active"``

#### `type CouponDuration` (named)

```go
type CouponDuration string
```

CouponDuration defines how long a coupon remains active on a subscription.

#### `type CouponKind` (named)

```go
type CouponKind string
```

CouponKind defines whether a coupon applies a percentage or fixed amount discount.

#### `type CreditNote` (struct)

```go
type CreditNote struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	InvoiceID   string    `json:"invoice_id"`
	Number      string    `json:"number"`
	AmountCents int64     `json:"amount_cents"`
	Reason      string    `json:"reason,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}
```

CreditNote represents a fiscal/accounting credit note issued upon refund.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `InvoiceID` (`string`) — tag ``json:"invoice_id"``
- `Number` (`string`) — tag ``json:"number"``
- `AmountCents` (`int64`) — tag ``json:"amount_cents"``
- `Reason` (`string`) — tag ``json:"reason,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``

#### `type CreditsDebitFunc` (named)

```go
type CreditsDebitFunc func(ctx context.Context, subject Subject, amount int64, reason, idempotencyKey string) error
```

CreditsDebitFunc is an optional hook called to debit credits (e.g., from modules/credits)
when plan quota is exhausted and credit fallback is configured.

#### `type CreditsGrantFunc` (named)

```go
type CreditsGrantFunc func(ctx context.Context, subject Subject, amount int64, expiresAt *time.Time, reason, idempotencyKey string) error
```

CreditsGrantFunc is an optional hook called to grant credits (e.g., into modules/credits)
when a subscription invoice is paid or renewed.

#### `type EntitlementOverride` (struct)

```go
type EntitlementOverride struct {
	Feature    string     `json:"feature,omitempty"`
	Enabled    *bool      `json:"enabled,omitempty"`
	Metric     string     `json:"metric,omitempty"`
	LimitDelta int64      `json:"limit_delta,omitempty"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	Reason     string     `json:"reason,omitempty"`
}
```

EntitlementOverride allows per-subject feature or quota adjustments.

**Campos:**

- `Feature` (`string`) — tag ``json:"feature,omitempty"``
- `Enabled` (`*bool`) — tag ``json:"enabled,omitempty"``
- `Metric` (`string`) — tag ``json:"metric,omitempty"``
- `LimitDelta` (`int64`) — tag ``json:"limit_delta,omitempty"``
- `ExpiresAt` (`*time.Time`) — tag ``json:"expires_at,omitempty"``
- `Reason` (`string`) — tag ``json:"reason,omitempty"``

#### `type FeatureScope` (named)

```go
type FeatureScope string
```

FeatureScope defines where a feature flag is evaluated in polymorphic models.

#### `type Gateway` (interface)

```go
type Gateway interface {
	Name() string
	EnsureCustomer(ctx context.Context, profile BillingProfile) (string, error)
	CreateCheckout(ctx context.Context, req CheckoutRequest) (CheckoutResult, error)
	CreateSubscription(ctx context.Context, req GatewaySubRequest) (GatewaySubResult, error)
	UpdateSubscription(ctx context.Context, externalID string, req GatewaySubUpdate) error
	CancelSubscription(ctx context.Context, externalID string, atPeriodEnd bool) error
	RefundPayment(ctx context.Context, externalPaymentID string, amountCents int64, reason string) (string, error)
}
```

Gateway defines the pluggable payment processor contract.

**Métodos da interface:**

- `Name` (`func() string`)
- `EnsureCustomer` (`func(ctx context.Context, profile BillingProfile) (string, error)`)
- `CreateCheckout` (`func(ctx context.Context, req CheckoutRequest) (CheckoutResult, error)`)
- `CreateSubscription` (`func(ctx context.Context, req GatewaySubRequest) (GatewaySubResult, error)`)
- `UpdateSubscription` (`func(ctx context.Context, externalID string, req GatewaySubUpdate) error`)
- `CancelSubscription` (`func(ctx context.Context, externalID string, atPeriodEnd bool) error`)
- `RefundPayment` (`func(ctx context.Context, externalPaymentID string, amountCents int64, reason string) (string, error)`)

#### `type GatewaySubRequest` (struct)

```go
type GatewaySubRequest struct {
	CustomerID  string            `json:"customer_id"`
	PlanCode    string            `json:"plan_code"`
	AmountCents int64             `json:"amount_cents"`
	Currency    string            `json:"currency"`
	Interval    BillingInterval   `json:"interval"`
	Quantity    int64             `json:"quantity"`
	TrialEnd    *time.Time        `json:"trial_end,omitempty"`
	CouponCode  string            `json:"coupon_code,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}
```

GatewaySubRequest represents a subscription creation request sent to a gateway.

**Campos:**

- `CustomerID` (`string`) — tag ``json:"customer_id"``
- `PlanCode` (`string`) — tag ``json:"plan_code"``
- `AmountCents` (`int64`) — tag ``json:"amount_cents"``
- `Currency` (`string`) — tag ``json:"currency"``
- `Interval` (`BillingInterval`) — tag ``json:"interval"``
- `Quantity` (`int64`) — tag ``json:"quantity"``
- `TrialEnd` (`*time.Time`) — tag ``json:"trial_end,omitempty"``
- `CouponCode` (`string`) — tag ``json:"coupon_code,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``

#### `type GatewaySubResult` (struct)

```go
type GatewaySubResult struct {
	ExternalID string `json:"external_id"`
	PaymentURL string `json:"payment_url,omitempty"`
	PixPayload string `json:"pix_payload,omitempty"`
}
```

GatewaySubResult holds the gateway's subscription identifier and optional checkout details.

**Campos:**

- `ExternalID` (`string`) — tag ``json:"external_id"``
- `PaymentURL` (`string`) — tag ``json:"payment_url,omitempty"``
- `PixPayload` (`string`) — tag ``json:"pix_payload,omitempty"``

#### `type GatewaySubUpdate` (struct)

```go
type GatewaySubUpdate struct {
	PlanCode    string `json:"plan_code,omitempty"`
	AmountCents int64  `json:"amount_cents,omitempty"`
	Quantity    int64  `json:"quantity,omitempty"`
}
```

GatewaySubUpdate describes a subscription modification sent to a gateway.

**Campos:**

- `PlanCode` (`string`) — tag ``json:"plan_code,omitempty"``
- `AmountCents` (`int64`) — tag ``json:"amount_cents,omitempty"``
- `Quantity` (`int64`) — tag ``json:"quantity,omitempty"``

#### `type Invoice` (struct)

```go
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
```

Invoice represents a billing document issued to a subject.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Number` (`string`) — tag ``json:"number"``
- `Subject` (`Subject`) — tag ``json:"subject"``
- `SubscriptionID` (`string`) — tag ``json:"subscription_id,omitempty"``
- `Gateway` (`string`) — tag ``json:"gateway,omitempty"``
- `ExternalID` (`string`) — tag ``json:"external_id,omitempty"``
- `Status` (`InvoiceStatus`) — tag ``json:"status"``
- `Currency` (`string`) — tag ``json:"currency"``
- `SubtotalCents` (`int64`) — tag ``json:"subtotal_cents"``
- `DiscountCents` (`int64`) — tag ``json:"discount_cents"``
- `TaxCents` (`int64`) — tag ``json:"tax_cents"``
- `TotalCents` (`int64`) — tag ``json:"total_cents"``
- `PaidCents` (`int64`) — tag ``json:"paid_cents"``
- `RefundedCents` (`int64`) — tag ``json:"refunded_cents"``
- `Lines` (`[]InvoiceLine`) — tag ``json:"lines,omitempty"``
- `PaymentURL` (`string`) — tag ``json:"payment_url,omitempty"``
- `PixPayload` (`string`) — tag ``json:"pix_payload,omitempty"``
- `PixQRCode` (`string`) — tag ``json:"pix_qr_code,omitempty"``
- `BoletoLine` (`string`) — tag ``json:"boleto_line,omitempty"``
- `DueAt` (`time.Time`) — tag ``json:"due_at"``
- `PaidAt` (`*time.Time`) — tag ``json:"paid_at,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``

#### `type InvoiceLine` (struct)

```go
type InvoiceLine struct {
	Description    string          `json:"description"`
	Quantity       int64           `json:"quantity"`
	UnitPriceCents int64           `json:"unit_price_cents"`
	TotalCents     int64           `json:"total_cents"`
	Kind           InvoiceLineKind `json:"kind"`
}
```

InvoiceLine represents a single line item on an invoice.

**Campos:**

- `Description` (`string`) — tag ``json:"description"``
- `Quantity` (`int64`) — tag ``json:"quantity"``
- `UnitPriceCents` (`int64`) — tag ``json:"unit_price_cents"``
- `TotalCents` (`int64`) — tag ``json:"total_cents"``
- `Kind` (`InvoiceLineKind`) — tag ``json:"kind"``

#### `type InvoiceLineKind` (named)

```go
type InvoiceLineKind string
```

InvoiceLineKind categorizes an invoice line item.

#### `type InvoiceStatus` (named)

```go
type InvoiceStatus string
```

InvoiceStatus represents the payment state of an invoice.

#### `type ManualGateway` (struct)

```go
type ManualGateway struct {
	name  string
	seq   atomic.Uint64
	mu    sync.Mutex
	calls []ManualGatewayCall
}
```

ManualGateway is a thread-safe offline gateway suitable for B2B invoicing,
direct PIX workflows, and automated tests.

**Construtores:**

```go
func NewManualGateway(name string) *ManualGateway
```

- **Parâmetros:** `name string`
- **Retornos:** `*ManualGateway`

NewManualGateway creates a new ManualGateway with the given name (defaults to "manual").

**Métodos:**

```go
func (g *ManualGateway) Calls() []ManualGatewayCall
```

- **Retornos:** `[]ManualGatewayCall`

Calls returns a snapshot of all recorded calls.

```go
func (g *ManualGateway) CancelSubscription(_ context.Context, externalID string, atPeriodEnd bool) error
```

- **Parâmetros:** `_ context.Context`, `externalID string`, `atPeriodEnd bool`
- **Retornos:** `error`

```go
func (g *ManualGateway) CreateCheckout(_ context.Context, req CheckoutRequest) (CheckoutResult, error)
```

- **Parâmetros:** `_ context.Context`, `req CheckoutRequest`
- **Retornos:** `CheckoutResult`, `error`

```go
func (g *ManualGateway) CreateSubscription(_ context.Context, req GatewaySubRequest) (GatewaySubResult, error)
```

- **Parâmetros:** `_ context.Context`, `req GatewaySubRequest`
- **Retornos:** `GatewaySubResult`, `error`

```go
func (g *ManualGateway) EnsureCustomer(_ context.Context, profile BillingProfile) (string, error)
```

- **Parâmetros:** `_ context.Context`, `profile BillingProfile`
- **Retornos:** `string`, `error`

```go
func (g *ManualGateway) Name() string
```

- **Retornos:** `string`

Name returns the gateway identifier.

```go
func (g *ManualGateway) RefundPayment(_ context.Context, externalPaymentID string, amountCents int64, reason string) (string, error)
```

- **Parâmetros:** `_ context.Context`, `externalPaymentID string`, `amountCents int64`, `reason string`
- **Retornos:** `string`, `error`

```go
func (g *ManualGateway) UpdateSubscription(_ context.Context, externalID string, req GatewaySubUpdate) error
```

- **Parâmetros:** `_ context.Context`, `externalID string`, `req GatewaySubUpdate`
- **Retornos:** `error`

#### `type ManualGatewayCall` (struct)

```go
type ManualGatewayCall struct {
	Method string
	Args   map[string]any
}
```

ManualGatewayCall records a call made to ManualGateway for inspection in tests.

**Campos:**

- `Method` (`string`)
- `Args` (`map[string]any`)

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu      sync.RWMutex
	tenants map[string]*tenantData
}
```

MemoryStore is a thread-safe, tenant-isolated in-memory Store implementation.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore creates a new empty MemoryStore.

**Métodos:**

```go
func (m *MemoryStore) AddPaymentMethod(_ context.Context, tenantID string, pm PaymentMethod) (PaymentMethod, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `pm PaymentMethod`
- **Retornos:** `PaymentMethod`, `error`

```go
func (m *MemoryStore) GetActiveSubscription(_ context.Context, tenantID string, subject Subject) (Subscription, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `subject Subject`
- **Retornos:** `Subscription`, `error`

```go
func (m *MemoryStore) GetAddOn(_ context.Context, tenantID, id string) (AddOn, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `AddOn`, `error`

```go
func (m *MemoryStore) GetBillingProfile(_ context.Context, tenantID string, subject Subject) (BillingProfile, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `subject Subject`
- **Retornos:** `BillingProfile`, `error`

```go
func (m *MemoryStore) GetCouponByCode(_ context.Context, tenantID, code string) (Coupon, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `code string`
- **Retornos:** `Coupon`, `error`

```go
func (m *MemoryStore) GetInvoice(_ context.Context, tenantID, id string) (Invoice, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `Invoice`, `error`

```go
func (m *MemoryStore) GetInvoiceByExternalID(_ context.Context, tenantID, externalID string) (Invoice, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `externalID string`
- **Retornos:** `Invoice`, `error`

```go
func (m *MemoryStore) GetPlan(_ context.Context, tenantID, id string) (Plan, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `Plan`, `error`

```go
func (m *MemoryStore) GetPlanByCode(_ context.Context, tenantID, code string) (Plan, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `code string`
- **Retornos:** `Plan`, `error`

```go
func (m *MemoryStore) GetSubscription(_ context.Context, tenantID, id string) (Subscription, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `Subscription`, `error`

```go
func (m *MemoryStore) HasUsedTrial(_ context.Context, tenantID string, subject Subject, planID string) (bool, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `subject Subject`, `planID string`
- **Retornos:** `bool`, `error`

```go
func (m *MemoryStore) ListAudits(_ context.Context, tenantID string, subject *Subject) ([]AuditEntry, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `subject *Subject`
- **Retornos:** `[]AuditEntry`, `error`

```go
func (m *MemoryStore) ListGrants(_ context.Context, tenantID string, subject Subject, metric string) ([]AllowanceGrant, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `subject Subject`, `metric string`
- **Retornos:** `[]AllowanceGrant`, `error`

```go
func (m *MemoryStore) ListInvoices(_ context.Context, tenantID string, subject *Subject) ([]Invoice, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `subject *Subject`
- **Retornos:** `[]Invoice`, `error`

```go
func (m *MemoryStore) ListOverrides(_ context.Context, tenantID string, subject Subject) ([]EntitlementOverride, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `subject Subject`
- **Retornos:** `[]EntitlementOverride`, `error`

```go
func (m *MemoryStore) ListPaymentMethods(_ context.Context, tenantID string, subject Subject) ([]PaymentMethod, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `subject Subject`
- **Retornos:** `[]PaymentMethod`, `error`

```go
func (m *MemoryStore) ListPlans(_ context.Context, tenantID string) ([]Plan, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`
- **Retornos:** `[]Plan`, `error`

```go
func (m *MemoryStore) ListSubscriptions(_ context.Context, tenantID string) ([]Subscription, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`
- **Retornos:** `[]Subscription`, `error`

```go
func (m *MemoryStore) ListUsage(_ context.Context, tenantID string, f UsageFilter) ([]UsageRecord, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `f UsageFilter`
- **Retornos:** `[]UsageRecord`, `error`

```go
func (m *MemoryStore) MarkTrialUsed(_ context.Context, tenantID string, subject Subject, planID string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `subject Subject`, `planID string`
- **Retornos:** `error`

```go
func (m *MemoryStore) NextCreditNoteNumber(_ context.Context, tenantID string, year int) (string, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `year int`
- **Retornos:** `string`, `error`

```go
func (m *MemoryStore) NextInvoiceNumber(_ context.Context, tenantID string, year int) (string, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `year int`
- **Retornos:** `string`, `error`

```go
func (m *MemoryStore) SaveAudit(_ context.Context, tenantID string, a AuditEntry) (AuditEntry, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `a AuditEntry`
- **Retornos:** `AuditEntry`, `error`

```go
func (m *MemoryStore) SaveCreditNote(_ context.Context, tenantID string, cn CreditNote) (CreditNote, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `cn CreditNote`
- **Retornos:** `CreditNote`, `error`

```go
func (m *MemoryStore) SaveGrant(_ context.Context, tenantID string, g AllowanceGrant) (AllowanceGrant, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `g AllowanceGrant`
- **Retornos:** `AllowanceGrant`, `error`

```go
func (m *MemoryStore) SaveInvoice(_ context.Context, tenantID string, inv Invoice) (Invoice, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `inv Invoice`
- **Retornos:** `Invoice`, `error`

```go
func (m *MemoryStore) SaveOverride(_ context.Context, tenantID string, subject Subject, ov EntitlementOverride) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `subject Subject`, `ov EntitlementOverride`
- **Retornos:** `error`

```go
func (m *MemoryStore) SaveRefund(_ context.Context, tenantID string, r Refund) (Refund, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `r Refund`
- **Retornos:** `Refund`, `error`

```go
func (m *MemoryStore) SaveSubscription(_ context.Context, tenantID string, sub Subscription) (Subscription, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `sub Subscription`
- **Retornos:** `Subscription`, `error`

```go
func (m *MemoryStore) SaveUsage(_ context.Context, tenantID string, u UsageRecord) (UsageRecord, bool, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `u UsageRecord`
- **Retornos:** `UsageRecord`, `bool`, `error`

```go
func (m *MemoryStore) SumUsageInPeriod(_ context.Context, tenantID string, subject Subject, metric string, start, end time.Time) (int64, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `subject Subject`, `metric string`, `start time.Time`, `end time.Time`
- **Retornos:** `int64`, `error`

```go
func (m *MemoryStore) UpsertAddOn(_ context.Context, tenantID string, a AddOn) (AddOn, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `a AddOn`
- **Retornos:** `AddOn`, `error`

```go
func (m *MemoryStore) UpsertBillingProfile(_ context.Context, tenantID string, p BillingProfile) (BillingProfile, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `p BillingProfile`
- **Retornos:** `BillingProfile`, `error`

```go
func (m *MemoryStore) UpsertCoupon(_ context.Context, tenantID string, c Coupon) (Coupon, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `c Coupon`
- **Retornos:** `Coupon`, `error`

```go
func (m *MemoryStore) UpsertPlan(_ context.Context, tenantID string, p Plan) (Plan, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `p Plan`
- **Retornos:** `Plan`, `error`

#### `type OneTimePurchaseRequest` (struct)

```go
type OneTimePurchaseRequest struct {
	Subject     Subject
	Description string
	AmountCents int64
	Currency    string
	Gateway     string
	CouponCode  string
}
```

OneTimePurchaseRequest describes a one-time purchase.

**Campos:**

- `Subject` (`Subject`)
- `Description` (`string`)
- `AmountCents` (`int64`)
- `Currency` (`string`)
- `Gateway` (`string`)
- `CouponCode` (`string`)

#### `type PaymentMethod` (struct)

```go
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
```

PaymentMethod stores PCI-safe tokenized payment method metadata.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Subject` (`Subject`) — tag ``json:"subject"``
- `Gateway` (`string`) — tag ``json:"gateway"``
- `ExternalID` (`string`) — tag ``json:"external_id"``
- `Kind` (`string`) — tag ``json:"kind"``: pix, boleto, card
- `Brand` (`string`) — tag ``json:"brand,omitempty"``
- `Last4` (`string`) — tag ``json:"last4,omitempty"``
- `ExpMonth` (`int`) — tag ``json:"exp_month,omitempty"``
- `ExpYear` (`int`) — tag ``json:"exp_year,omitempty"``
- `Default` (`bool`) — tag ``json:"default"``

#### `type Plan` (struct)

```go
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
```

Plan represents a subscription tier (PriceCents == 0 is a native Free Tier without gateway).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `ProductID` (`string`) — tag ``json:"product_id,omitempty"``
- `Code` (`string`) — tag ``json:"code"``
- `Name` (`string`) — tag ``json:"name"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `PriceCents` (`int64`) — tag ``json:"price_cents"``
- `Currency` (`string`) — tag ``json:"currency"``
- `BillingInterval` (`BillingInterval`) — tag ``json:"billing_interval"``
- `BillingIntervalCount` (`int`) — tag ``json:"billing_interval_count,omitempty"``
- `QuotaResetInterval` (`BillingInterval`) — tag ``json:"quota_reset_interval,omitempty"``
- `TrialDays` (`int`) — tag ``json:"trial_days,omitempty"``
- `TrialQuotas` (`map[string]int64`) — tag ``json:"trial_quotas,omitempty"``
- `TrialEndBehavior` (`TrialEndBehavior`) — tag ``json:"trial_end_behavior,omitempty"``
- `MonthlyCredits` (`int64`) — tag ``json:"monthly_credits,omitempty"``
- `Features` (`map[string]bool`) — tag ``json:"features,omitempty"``
- `Quotas` (`map[string]QuotaRule`) — tag ``json:"quotas,omitempty"``
- `PerSeat` (`bool`) — tag ``json:"per_seat,omitempty"``
- `Active` (`bool`) — tag ``json:"active"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``

#### `type Product` (struct)

```go
type Product struct {
	ID          string            `json:"id"`
	TenantID    string            `json:"tenant_id"`
	Code        string            `json:"code"`
	Name        string            `json:"name"`
	Description string            `json:"description,omitempty"`
	Active      bool              `json:"active"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}
```

Product groups related billing plans.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Code` (`string`) — tag ``json:"code"``
- `Name` (`string`) — tag ``json:"name"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Active` (`bool`) — tag ``json:"active"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``

#### `type QuotaPolicy` (named)

```go
type QuotaPolicy string
```

QuotaPolicy controls how quota exhaustion is handled.

#### `type QuotaRule` (struct)

```go
type QuotaRule struct {
	Metric           string          `json:"metric"`
	Limit            int64           `json:"limit"`
	ResetInterval    BillingInterval `json:"reset_interval,omitempty"`
	Policy           QuotaPolicy     `json:"policy"`
	OverageUnitCents int64           `json:"overage_unit_cents,omitempty"`
	Rollover         bool            `json:"rollover,omitempty"`
}
```

QuotaRule configures a metered limit for a metric. Limit == -1 means unlimited.

**Campos:**

- `Metric` (`string`) — tag ``json:"metric"``
- `Limit` (`int64`) — tag ``json:"limit"``
- `ResetInterval` (`BillingInterval`) — tag ``json:"reset_interval,omitempty"``
- `Policy` (`QuotaPolicy`) — tag ``json:"policy"``
- `OverageUnitCents` (`int64`) — tag ``json:"overage_unit_cents,omitempty"``
- `Rollover` (`bool`) — tag ``json:"rollover,omitempty"``

#### `type QuotaSource` (named)

```go
type QuotaSource string
```

QuotaSource defines which subject(s) provide quota/credits in polymorphic models.

#### `type QuotaStatus` (struct)

```go
type QuotaStatus struct {
	Metric         string      `json:"metric"`
	Limit          int64       `json:"limit"`
	Used           int64       `json:"used"`
	Remaining      int64       `json:"remaining"`
	GrantRemaining int64       `json:"grant_remaining"`
	Policy         QuotaPolicy `json:"policy"`
	ResetAt        time.Time   `json:"reset_at"`
}
```

QuotaStatus reports current consumption and remaining allowance for a metric.

**Campos:**

- `Metric` (`string`) — tag ``json:"metric"``
- `Limit` (`int64`) — tag ``json:"limit"``
- `Used` (`int64`) — tag ``json:"used"``
- `Remaining` (`int64`) — tag ``json:"remaining"``
- `GrantRemaining` (`int64`) — tag ``json:"grant_remaining"``
- `Policy` (`QuotaPolicy`) — tag ``json:"policy"``
- `ResetAt` (`time.Time`) — tag ``json:"reset_at"``

#### `type Refund` (struct)

```go
type Refund struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	InvoiceID   string    `json:"invoice_id"`
	ExternalID  string    `json:"external_id,omitempty"`
	AmountCents int64     `json:"amount_cents"`
	Reason      string    `json:"reason,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}
```

Refund records a full or partial refund against a paid invoice.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `InvoiceID` (`string`) — tag ``json:"invoice_id"``
- `ExternalID` (`string`) — tag ``json:"external_id,omitempty"``
- `AmountCents` (`int64`) — tag ``json:"amount_cents"``
- `Reason` (`string`) — tag ``json:"reason,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``

#### `type ResolutionPolicy` (struct)

```go
type ResolutionPolicy struct {
	FeatureScopes       map[string]FeatureScope
	DefaultFeatureScope FeatureScope
	QuotaSources        map[string]QuotaSource
	DefaultQuotaSource  QuotaSource
}
```

ResolutionPolicy defines how features and quotas are resolved when both a
user subject and an account/team subject may be present.

**Campos:**

- `FeatureScopes` (`map[string]FeatureScope`)
- `DefaultFeatureScope` (`FeatureScope`)
- `QuotaSources` (`map[string]QuotaSource`)
- `DefaultQuotaSource` (`QuotaSource`)

#### `type Resolver` (struct)

```go
type Resolver struct {
	service *Service
	policy  ResolutionPolicy
}
```

Resolver evaluates entitlements and consumes quotas across user and account
subjects according to a ResolutionPolicy.

**Construtores:**

```go
func NewResolver(svc *Service, policy ResolutionPolicy) *Resolver
```

- **Parâmetros:** `svc *Service`, `policy ResolutionPolicy`
- **Retornos:** `*Resolver`

NewResolver creates a Resolver backed by svc and policy.

**Métodos:**

```go
func (r *Resolver) Consume(ctx context.Context, userSub, accountSub *Subject, req ConsumeRequest) (ConsumeResult, error)
```

- **Parâmetros:** `ctx context.Context`, `userSub *Subject`, `accountSub *Subject`, `req ConsumeRequest`
- **Retornos:** `ConsumeResult`, `error`

Consume consumes quota for metric from the subject(s) defined by the configured QuotaSource.

```go
func (r *Resolver) GetLimit(ctx context.Context, userSub, accountSub *Subject, metric string) (int64, error)
```

- **Parâmetros:** `ctx context.Context`, `userSub *Subject`, `accountSub *Subject`, `metric string`
- **Retornos:** `int64`, `error`

GetLimit returns the effective limit for metric according to the configured QuotaSource.
For fallback sources (user_then_account / account_then_user), returns the sum of limits
(or -1 if either is unlimited).

```go
func (r *Resolver) HasFeature(ctx context.Context, userSub, accountSub *Subject, feature string) (bool, error)
```

- **Parâmetros:** `ctx context.Context`, `userSub *Subject`, `accountSub *Subject`, `feature string`
- **Retornos:** `bool`, `error`

HasFeature checks whether feature is enabled according to the configured FeatureScope.

#### `type SQLOption` (named)

```go
type SQLOption func(*SQLStore)
```

SQLOption configures a SQLStore.

**Construtores:**

```go
func WithPostgresPlaceholders() SQLOption
```

- **Retornos:** `SQLOption`

WithPostgresPlaceholders configures SQLStore to rewrite ? placeholders into
PostgreSQL $1, $2, ... numbered parameters.

#### `type SQLStore` (struct)

```go
type SQLStore struct {
	db       *sql.DB
	postgres bool
}
```

SQLStore implements Store over *sql.DB using standard SQL with zero CGO.

**Construtores:**

```go
func NewSQLStore(db *sql.DB, opts ...SQLOption) (*SQLStore, error)
```

- **Parâmetros:** `db *sql.DB`, `opts ...SQLOption`
- **Retornos:** `*SQLStore`, `error`

NewSQLStore constructs a SQLStore backed by db.

**Métodos:**

```go
func (s *SQLStore) AddPaymentMethod(ctx context.Context, tenantID string, pm PaymentMethod) (PaymentMethod, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `pm PaymentMethod`
- **Retornos:** `PaymentMethod`, `error`

```go
func (s *SQLStore) GetActiveSubscription(ctx context.Context, tenantID string, subject Subject) (Subscription, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `subject Subject`
- **Retornos:** `Subscription`, `error`

```go
func (s *SQLStore) GetAddOn(ctx context.Context, tenantID, id string) (AddOn, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `AddOn`, `error`

```go
func (s *SQLStore) GetBillingProfile(ctx context.Context, tenantID string, subject Subject) (BillingProfile, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `subject Subject`
- **Retornos:** `BillingProfile`, `error`

```go
func (s *SQLStore) GetCouponByCode(ctx context.Context, tenantID, code string) (Coupon, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `code string`
- **Retornos:** `Coupon`, `error`

```go
func (s *SQLStore) GetInvoice(ctx context.Context, tenantID, id string) (Invoice, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `Invoice`, `error`

```go
func (s *SQLStore) GetInvoiceByExternalID(ctx context.Context, tenantID, externalID string) (Invoice, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `externalID string`
- **Retornos:** `Invoice`, `error`

```go
func (s *SQLStore) GetPlan(ctx context.Context, tenantID, id string) (Plan, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `Plan`, `error`

```go
func (s *SQLStore) GetPlanByCode(ctx context.Context, tenantID, code string) (Plan, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `code string`
- **Retornos:** `Plan`, `error`

```go
func (s *SQLStore) GetSubscription(ctx context.Context, tenantID, id string) (Subscription, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `Subscription`, `error`

```go
func (s *SQLStore) HasUsedTrial(ctx context.Context, tenantID string, subject Subject, planID string) (bool, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `subject Subject`, `planID string`
- **Retornos:** `bool`, `error`

```go
func (s *SQLStore) ListAudits(ctx context.Context, tenantID string, subject *Subject) ([]AuditEntry, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `subject *Subject`
- **Retornos:** `[]AuditEntry`, `error`

```go
func (s *SQLStore) ListGrants(ctx context.Context, tenantID string, subject Subject, metric string) ([]AllowanceGrant, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `subject Subject`, `metric string`
- **Retornos:** `[]AllowanceGrant`, `error`

```go
func (s *SQLStore) ListInvoices(ctx context.Context, tenantID string, subject *Subject) ([]Invoice, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `subject *Subject`
- **Retornos:** `[]Invoice`, `error`

```go
func (s *SQLStore) ListOverrides(ctx context.Context, tenantID string, subject Subject) ([]EntitlementOverride, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `subject Subject`
- **Retornos:** `[]EntitlementOverride`, `error`

```go
func (s *SQLStore) ListPaymentMethods(ctx context.Context, tenantID string, subject Subject) ([]PaymentMethod, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `subject Subject`
- **Retornos:** `[]PaymentMethod`, `error`

```go
func (s *SQLStore) ListPlans(ctx context.Context, tenantID string) ([]Plan, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`
- **Retornos:** `[]Plan`, `error`

```go
func (s *SQLStore) ListSubscriptions(ctx context.Context, tenantID string) ([]Subscription, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`
- **Retornos:** `[]Subscription`, `error`

```go
func (s *SQLStore) ListUsage(ctx context.Context, tenantID string, f UsageFilter) ([]UsageRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `f UsageFilter`
- **Retornos:** `[]UsageRecord`, `error`

```go
func (s *SQLStore) MarkTrialUsed(ctx context.Context, tenantID string, subject Subject, planID string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `subject Subject`, `planID string`
- **Retornos:** `error`

```go
func (s *SQLStore) NextCreditNoteNumber(ctx context.Context, tenantID string, year int) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `year int`
- **Retornos:** `string`, `error`

```go
func (s *SQLStore) NextInvoiceNumber(ctx context.Context, tenantID string, year int) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `year int`
- **Retornos:** `string`, `error`

```go
func (s *SQLStore) SaveAudit(ctx context.Context, tenantID string, a AuditEntry) (AuditEntry, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `a AuditEntry`
- **Retornos:** `AuditEntry`, `error`

```go
func (s *SQLStore) SaveCreditNote(ctx context.Context, tenantID string, cn CreditNote) (CreditNote, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `cn CreditNote`
- **Retornos:** `CreditNote`, `error`

```go
func (s *SQLStore) SaveGrant(ctx context.Context, tenantID string, g AllowanceGrant) (AllowanceGrant, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `g AllowanceGrant`
- **Retornos:** `AllowanceGrant`, `error`

```go
func (s *SQLStore) SaveInvoice(ctx context.Context, tenantID string, inv Invoice) (Invoice, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `inv Invoice`
- **Retornos:** `Invoice`, `error`

```go
func (s *SQLStore) SaveOverride(ctx context.Context, tenantID string, subject Subject, ov EntitlementOverride) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `subject Subject`, `ov EntitlementOverride`
- **Retornos:** `error`

```go
func (s *SQLStore) SaveRefund(ctx context.Context, tenantID string, r Refund) (Refund, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `r Refund`
- **Retornos:** `Refund`, `error`

```go
func (s *SQLStore) SaveSubscription(ctx context.Context, tenantID string, sub Subscription) (Subscription, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `sub Subscription`
- **Retornos:** `Subscription`, `error`

```go
func (s *SQLStore) SaveUsage(ctx context.Context, tenantID string, u UsageRecord) (UsageRecord, bool, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `u UsageRecord`
- **Retornos:** `UsageRecord`, `bool`, `error`

```go
func (s *SQLStore) SumUsageInPeriod(ctx context.Context, tenantID string, subject Subject, metric string, start, end time.Time) (int64, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `subject Subject`, `metric string`, `start time.Time`, `end time.Time`
- **Retornos:** `int64`, `error`

```go
func (s *SQLStore) UpsertAddOn(ctx context.Context, tenantID string, a AddOn) (AddOn, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `a AddOn`
- **Retornos:** `AddOn`, `error`

```go
func (s *SQLStore) UpsertBillingProfile(ctx context.Context, tenantID string, p BillingProfile) (BillingProfile, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `p BillingProfile`
- **Retornos:** `BillingProfile`, `error`

```go
func (s *SQLStore) UpsertCoupon(ctx context.Context, tenantID string, c Coupon) (Coupon, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `c Coupon`
- **Retornos:** `Coupon`, `error`

```go
func (s *SQLStore) UpsertPlan(ctx context.Context, tenantID string, p Plan) (Plan, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `p Plan`
- **Retornos:** `Plan`, `error`

#### `type Service` (struct)

```go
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
```

Service orchestrates all headless billing operations in fail-closed multi-tenant mode.

**Construtores:**

```go
func NewService(store Store, opts ...ServiceOption) *Service
```

- **Parâmetros:** `store Store`, `opts ...ServiceOption`
- **Retornos:** `*Service`

NewService creates a new billing Service.

**Métodos:**

```go
func (s *Service) AddPaymentMethod(ctx context.Context, pm PaymentMethod) (PaymentMethod, error)
```

- **Parâmetros:** `ctx context.Context`, `pm PaymentMethod`
- **Retornos:** `PaymentMethod`, `error`

AddPaymentMethod stores a PCI-safe tokenized payment method for a subject.

```go
func (s *Service) AddSubscriptionAddOn(ctx context.Context, subscriptionID, addOnID string, quantity int64) (Subscription, error)
```

- **Parâmetros:** `ctx context.Context`, `subscriptionID string`, `addOnID string`, `quantity int64`
- **Retornos:** `Subscription`, `error`

AddSubscriptionAddOn attaches an add-on to an existing subscription.

```go
func (s *Service) CancelSubscription(ctx context.Context, subscriptionID string, atPeriodEnd bool, reason string) (Subscription, error)
```

- **Parâmetros:** `ctx context.Context`, `subscriptionID string`, `atPeriodEnd bool`, `reason string`
- **Retornos:** `Subscription`, `error`

CancelSubscription cancels a subscription immediately or at the end of the current period.

```go
func (s *Service) ChangePlan(ctx context.Context, subscriptionID, newPlanID string, generateProrationInvoice bool) (ChangePlanResult, error)
```

- **Parâmetros:** `ctx context.Context`, `subscriptionID string`, `newPlanID string`, `generateProrationInvoice bool`
- **Retornos:** `ChangePlanResult`, `error`

ChangePlan upgrades or downgrades a subscription to newPlanID with exact int64 proration.

```go
func (s *Service) CheckQuota(ctx context.Context, subject Subject, metric string) (QuotaStatus, error)
```

- **Parâmetros:** `ctx context.Context`, `subject Subject`, `metric string`
- **Retornos:** `QuotaStatus`, `error`

CheckQuota returns the current QuotaStatus for subject and metric.

```go
func (s *Service) ConsumeQuota(ctx context.Context, subject Subject, req ConsumeRequest) (ConsumeResult, error)
```

- **Parâmetros:** `ctx context.Context`, `subject Subject`, `req ConsumeRequest`
- **Retornos:** `ConsumeResult`, `error`

ConsumeQuota consumes quota in deterministic order:
1) Free allowance grants (FIFO by earliest expiration)
2) Plan/add-on/override quota
3) CreditsDebitFunc (if configured and CreditsPerUnit > 0)
4) Policy handling: QuotaOverage, QuotaSoftCap, or QuotaHardCap (ErrQuotaExceeded)

```go
func (s *Service) ExtendTrial(ctx context.Context, subscriptionID string, extraDays int, reason string) (Subscription, error)
```

- **Parâmetros:** `ctx context.Context`, `subscriptionID string`, `extraDays int`, `reason string`
- **Retornos:** `Subscription`, `error`

ExtendTrial extends an active trial subscription by extraDays.

```go
func (s *Service) GenerateInvoice(ctx context.Context, subscriptionID string) (Invoice, error)
```

- **Parâmetros:** `ctx context.Context`, `subscriptionID string`
- **Retornos:** `Invoice`, `error`

GenerateInvoice builds and persists an invoice for a subscription's current cycle.

```go
func (s *Service) GetBillingOverview(ctx context.Context, subject Subject) (BillingOverview, error)
```

- **Parâmetros:** `ctx context.Context`, `subject Subject`
- **Retornos:** `BillingOverview`, `error`

GetBillingOverview returns a consolidated snapshot of a subject's subscription, quotas, features, and invoices.

```go
func (s *Service) GetBillingProfile(ctx context.Context, subject Subject) (BillingProfile, error)
```

- **Parâmetros:** `ctx context.Context`, `subject Subject`
- **Retornos:** `BillingProfile`, `error`

GetBillingProfile retrieves a subject's billing profile.

```go
func (s *Service) GetLimit(ctx context.Context, subject Subject, metric string) (int64, error)
```

- **Parâmetros:** `ctx context.Context`, `subject Subject`, `metric string`
- **Retornos:** `int64`, `error`

GetLimit returns the effective quota limit for subject and metric (-1 means unlimited).

```go
func (s *Service) GetPlan(ctx context.Context, id string) (Plan, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Plan`, `error`

GetPlan retrieves a plan by ID.

```go
func (s *Service) GrantAllowance(ctx context.Context, g AllowanceGrant) (AllowanceGrant, error)
```

- **Parâmetros:** `ctx context.Context`, `g AllowanceGrant`
- **Retornos:** `AllowanceGrant`, `error`

GrantAllowance awards a free/promotional quota grant to a subject.

```go
func (s *Service) HasFeature(ctx context.Context, subject Subject, feature string) (bool, error)
```

- **Parâmetros:** `ctx context.Context`, `subject Subject`, `feature string`
- **Retornos:** `bool`, `error`

HasFeature reports whether subject currently has access to feature.

```go
func (s *Service) ListAuditLogs(ctx context.Context, subject *Subject) ([]AuditEntry, error)
```

- **Parâmetros:** `ctx context.Context`, `subject *Subject`
- **Retornos:** `[]AuditEntry`, `error`

ListAuditLogs lists financial audit entries for the active tenant (optionally filtered by subject).

```go
func (s *Service) ListPlans(ctx context.Context) ([]Plan, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]Plan`, `error`

ListPlans lists all plans for the active tenant.

```go
func (s *Service) ListUsage(ctx context.Context, filter UsageFilter) ([]UsageRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `filter UsageFilter`
- **Retornos:** `[]UsageRecord`, `error`

ListUsage lists usage records matching filter.

```go
func (s *Service) MarkInvoiceFailed(ctx context.Context, invoiceID, reason string) (Invoice, error)
```

- **Parâmetros:** `ctx context.Context`, `invoiceID string`, `reason string`
- **Retornos:** `Invoice`, `error`

MarkInvoiceFailed records a payment failure and places the related subscription
into past_due with a GracePeriodEnd.

```go
func (s *Service) MarkInvoicePaid(ctx context.Context, invoiceID, externalPaymentID string) (Invoice, error)
```

- **Parâmetros:** `ctx context.Context`, `invoiceID string`, `externalPaymentID string`
- **Retornos:** `Invoice`, `error`

MarkInvoicePaid marks an invoice as paid (idempotent if already paid), reactivates
past-due subscriptions, and triggers CreditsGrantFunc for plan/add-on monthly credits.

```go
func (s *Service) PauseSubscription(ctx context.Context, subscriptionID, reason string) (Subscription, error)
```

- **Parâmetros:** `ctx context.Context`, `subscriptionID string`, `reason string`
- **Retornos:** `Subscription`, `error`

PauseSubscription pauses an active subscription.

```go
func (s *Service) ProcessDunning(ctx context.Context) (int, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `int`, `error`

ProcessDunning expires past-due subscriptions whose GracePeriodEnd has elapsed.

```go
func (s *Service) ProcessTrialExpirations(ctx context.Context) (int, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `int`, `error`

ProcessTrialExpirations transitions expired trials according to each plan's TrialEndBehavior.

```go
func (s *Service) PurchaseOneTime(ctx context.Context, req OneTimePurchaseRequest) (Invoice, error)
```

- **Parâmetros:** `ctx context.Context`, `req OneTimePurchaseRequest`
- **Retornos:** `Invoice`, `error`

PurchaseOneTime creates an open invoice for a one-time purchase and invokes gateway checkout if configured.

```go
func (s *Service) RefundInvoice(ctx context.Context, invoiceID string, amountCents int64, reason string) (Refund, CreditNote, error)
```

- **Parâmetros:** `ctx context.Context`, `invoiceID string`, `amountCents int64`, `reason string`
- **Retornos:** `Refund`, `CreditNote`, `error`

RefundInvoice issues a full or partial refund against a paid invoice and generates a CreditNote.

```go
func (s *Service) RegisterGateway(gw Gateway)
```

- **Parâmetros:** `gw Gateway`

RegisterGateway registers a payment gateway by its Name().

```go
func (s *Service) RequireActiveSubscription(extractor SubjectExtractor) func(http.Handler) http.Handler
```

- **Parâmetros:** `extractor SubjectExtractor`
- **Retornos:** `func(http.Handler) http.Handler`

RequireActiveSubscription returns an HTTP middleware that responds with 402 Payment Required
if the extracted subject does not have an active/entitled subscription.

```go
func (s *Service) RequireFeature(extractor SubjectExtractor, feature string) func(http.Handler) http.Handler
```

- **Parâmetros:** `extractor SubjectExtractor`, `feature string`
- **Retornos:** `func(http.Handler) http.Handler`

RequireFeature returns an HTTP middleware that responds with 403 Forbidden
if the extracted subject does not have access to feature.

```go
func (s *Service) ResetQuotaCycles(ctx context.Context) (int, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `int`, `error`

ResetQuotaCycles advances QuotaPeriodStart/QuotaPeriodEnd for active subscriptions
whose quota cycle has ended (e.g., monthly quota reset on an annual plan).

```go
func (s *Service) ResumeSubscription(ctx context.Context, subscriptionID string) (Subscription, error)
```

- **Parâmetros:** `ctx context.Context`, `subscriptionID string`
- **Retornos:** `Subscription`, `error`

ResumeSubscription resumes a paused or cancel-at-period-end subscription.

```go
func (s *Service) SetOverride(ctx context.Context, subject Subject, ov EntitlementOverride) error
```

- **Parâmetros:** `ctx context.Context`, `subject Subject`, `ov EntitlementOverride`
- **Retornos:** `error`

SetOverride attaches an entitlement override (feature flag or quota delta) to a subject.

```go
func (s *Service) Subscribe(ctx context.Context, req SubscribeRequest) (Subscription, error)
```

- **Parâmetros:** `ctx context.Context`, `req SubscribeRequest`
- **Retornos:** `Subscription`, `error`

Subscribe enrolls a subject in a plan. Free Tier plans (PriceCents == 0) do not
require a payment gateway. Plans with TrialDays enforce single-use trial prevention.

```go
func (s *Service) SummarizeUsage(ctx context.Context, filter UsageFilter, groupBy string) ([]UsageSummaryBucket, error)
```

- **Parâmetros:** `ctx context.Context`, `filter UsageFilter`, `groupBy string`
- **Retornos:** `[]UsageSummaryBucket`, `error`

SummarizeUsage aggregates usage records grouped by "day", "month", "actor", or "metric".

```go
func (s *Service) UpdateQuantity(ctx context.Context, subscriptionID string, quantity int64) (Subscription, error)
```

- **Parâmetros:** `ctx context.Context`, `subscriptionID string`, `quantity int64`
- **Retornos:** `Subscription`, `error`

UpdateQuantity updates the seat quantity of a subscription.

```go
func (s *Service) UpsertAddOn(ctx context.Context, a AddOn) (AddOn, error)
```

- **Parâmetros:** `ctx context.Context`, `a AddOn`
- **Retornos:** `AddOn`, `error`

UpsertAddOn creates or updates an add-on in the active tenant.

```go
func (s *Service) UpsertBillingProfile(ctx context.Context, p BillingProfile) (BillingProfile, error)
```

- **Parâmetros:** `ctx context.Context`, `p BillingProfile`
- **Retornos:** `BillingProfile`, `error`

UpsertBillingProfile creates or updates a subject's fiscal billing profile.

```go
func (s *Service) UpsertCoupon(ctx context.Context, c Coupon) (Coupon, error)
```

- **Parâmetros:** `ctx context.Context`, `c Coupon`
- **Retornos:** `Coupon`, `error`

UpsertCoupon creates or updates a coupon in the active tenant.

```go
func (s *Service) UpsertPlan(ctx context.Context, p Plan) (Plan, error)
```

- **Parâmetros:** `ctx context.Context`, `p Plan`
- **Retornos:** `Plan`, `error`

UpsertPlan creates or updates a plan in the active tenant.

#### `type ServiceOption` (named)

```go
type ServiceOption func(*Service)
```

ServiceOption configures a Service created with NewService.

**Construtores:**

```go
func WithClock(fn func() time.Time) ServiceOption
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `ServiceOption`

WithClock overrides the clock used by Service (useful for deterministic tests).

```go
func WithCreditsHooks(grant CreditsGrantFunc, debit CreditsDebitFunc) ServiceOption
```

- **Parâmetros:** `grant CreditsGrantFunc`, `debit CreditsDebitFunc`
- **Retornos:** `ServiceOption`

WithCreditsHooks attaches optional credit grant and debit hooks (e.g., modules/credits).

```go
func WithEventBus(bus *events.Bus) ServiceOption
```

- **Parâmetros:** `bus *events.Bus`
- **Retornos:** `ServiceOption`

WithEventBus attaches a runtime/events.Bus for publishing billing domain events.

```go
func WithGracePeriod(d time.Duration) ServiceOption
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `ServiceOption`

WithGracePeriod configures the dunning grace period duration after payment failure.

#### `type Store` (interface)

```go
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
```

Store defines the persistence contract for the billing service.
All implementations must isolate records strictly by tenantID.

**Métodos da interface:**

- `UpsertPlan` (`func(ctx context.Context, tenantID string, p Plan) (Plan, error)`): Catalog
- `GetPlan` (`func(ctx context.Context, tenantID, id string) (Plan, error)`)
- `GetPlanByCode` (`func(ctx context.Context, tenantID, code string) (Plan, error)`)
- `ListPlans` (`func(ctx context.Context, tenantID string) ([]Plan, error)`)
- `UpsertAddOn` (`func(ctx context.Context, tenantID string, a AddOn) (AddOn, error)`)
- `GetAddOn` (`func(ctx context.Context, tenantID, id string) (AddOn, error)`)
- `UpsertCoupon` (`func(ctx context.Context, tenantID string, c Coupon) (Coupon, error)`)
- `GetCouponByCode` (`func(ctx context.Context, tenantID, code string) (Coupon, error)`)
- `UpsertBillingProfile` (`func(ctx context.Context, tenantID string, p BillingProfile) (BillingProfile, error)`): Profiles & Payment Methods
- `GetBillingProfile` (`func(ctx context.Context, tenantID string, subject Subject) (BillingProfile, error)`)
- `AddPaymentMethod` (`func(ctx context.Context, tenantID string, pm PaymentMethod) (PaymentMethod, error)`)
- `ListPaymentMethods` (`func(ctx context.Context, tenantID string, subject Subject) ([]PaymentMethod, error)`)
- `SaveSubscription` (`func(ctx context.Context, tenantID string, sub Subscription) (Subscription, error)`): Subscriptions & Trial tracking
- `GetSubscription` (`func(ctx context.Context, tenantID, id string) (Subscription, error)`)
- `GetActiveSubscription` (`func(ctx context.Context, tenantID string, subject Subject) (Subscription, error)`)
- `ListSubscriptions` (`func(ctx context.Context, tenantID string) ([]Subscription, error)`)
- `HasUsedTrial` (`func(ctx context.Context, tenantID string, subject Subject, planID string) (bool, error)`)
- `MarkTrialUsed` (`func(ctx context.Context, tenantID string, subject Subject, planID string) error`)
- `SaveGrant` (`func(ctx context.Context, tenantID string, g AllowanceGrant) (AllowanceGrant, error)`): Grants & Overrides
- `ListGrants` (`func(ctx context.Context, tenantID string, subject Subject, metric string) ([]AllowanceGrant, error)`)
- `SaveOverride` (`func(ctx context.Context, tenantID string, subject Subject, ov EntitlementOverride) error`)
- `ListOverrides` (`func(ctx context.Context, tenantID string, subject Subject) ([]EntitlementOverride, error)`)
- `NextInvoiceNumber` (`func(ctx context.Context, tenantID string, year int) (string, error)`): Invoices, Refunds & Credit Notes
- `NextCreditNoteNumber` (`func(ctx context.Context, tenantID string, year int) (string, error)`)
- `SaveInvoice` (`func(ctx context.Context, tenantID string, inv Invoice) (Invoice, error)`)
- `GetInvoice` (`func(ctx context.Context, tenantID, id string) (Invoice, error)`)
- `GetInvoiceByExternalID` (`func(ctx context.Context, tenantID, externalID string) (Invoice, error)`)
- `ListInvoices` (`func(ctx context.Context, tenantID string, subject *Subject) ([]Invoice, error)`)
- `SaveRefund` (`func(ctx context.Context, tenantID string, r Refund) (Refund, error)`)
- `SaveCreditNote` (`func(ctx context.Context, tenantID string, cn CreditNote) (CreditNote, error)`)
- `SaveUsage` (`func(ctx context.Context, tenantID string, u UsageRecord) (UsageRecord, bool, error)`): Usage & Audit
- `ListUsage` (`func(ctx context.Context, tenantID string, f UsageFilter) ([]UsageRecord, error)`)
- `SumUsageInPeriod` (`func(ctx context.Context, tenantID string, subject Subject, metric string, start, end time.Time) (int64, error)`)
- `SaveAudit` (`func(ctx context.Context, tenantID string, a AuditEntry) (AuditEntry, error)`)
- `ListAudits` (`func(ctx context.Context, tenantID string, subject *Subject) ([]AuditEntry, error)`)

#### `type Subject` (struct)

```go
type Subject struct {
	Kind SubjectKind `json:"kind"`
	ID   string      `json:"id"`
}
```

Subject represents a polymorphic billable entity (account/team, individual user, or custom).

**Campos:**

- `Kind` (`SubjectKind`) — tag ``json:"kind"``
- `ID` (`string`) — tag ``json:"id"``

**Métodos:**

```go
func (s Subject) Key() string
```

- **Retornos:** `string`

Key returns a deterministic string key for map indexing.

```go
func (s Subject) Validate() error
```

- **Retornos:** `error`

Validate checks that the subject has a valid kind and non-empty ID.

#### `type SubjectExtractor` (named)

```go
type SubjectExtractor func(r *http.Request) (Subject, error)
```

SubjectExtractor extracts the billable Subject from an HTTP request.

#### `type SubjectKind` (named)

```go
type SubjectKind string
```

SubjectKind identifies the billable entity type.

#### `type SubscribeRequest` (struct)

```go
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
```

SubscribeRequest configures a new subscription.

**Campos:**

- `Subject` (`Subject`)
- `PlanID` (`string`)
- `Gateway` (`string`)
- `Quantity` (`int64`)
- `AddOnIDs` (`[]string`)
- `CouponCode` (`string`)
- `SkipTrial` (`bool`)
- `Metadata` (`map[string]string`)

#### `type Subscription` (struct)

```go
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
```

Subscription represents a subject's active or historical plan enrollment.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Subject` (`Subject`) — tag ``json:"subject"``
- `PlanID` (`string`) — tag ``json:"plan_id"``
- `Status` (`SubscriptionStatus`) — tag ``json:"status"``
- `Gateway` (`string`) — tag ``json:"gateway,omitempty"``
- `ExternalID` (`string`) — tag ``json:"external_id,omitempty"``
- `Quantity` (`int64`) — tag ``json:"quantity"``
- `Items` (`[]SubscriptionItem`) — tag ``json:"items,omitempty"``
- `CouponCode` (`string`) — tag ``json:"coupon_code,omitempty"``
- `CurrentPeriodStart` (`time.Time`) — tag ``json:"current_period_start"``
- `CurrentPeriodEnd` (`time.Time`) — tag ``json:"current_period_end"``
- `QuotaPeriodStart` (`time.Time`) — tag ``json:"quota_period_start"``
- `QuotaPeriodEnd` (`time.Time`) — tag ``json:"quota_period_end"``
- `TrialStart` (`*time.Time`) — tag ``json:"trial_start,omitempty"``
- `TrialEnd` (`*time.Time`) — tag ``json:"trial_end,omitempty"``
- `GracePeriodEnd` (`*time.Time`) — tag ``json:"grace_period_end,omitempty"``
- `CancelAtPeriodEnd` (`bool`) — tag ``json:"cancel_at_period_end,omitempty"``
- `CanceledAt` (`*time.Time`) — tag ``json:"canceled_at,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

#### `type SubscriptionItem` (struct)

```go
type SubscriptionItem struct {
	AddOnID        string `json:"addon_id"`
	Quantity       int64  `json:"quantity"`
	UnitPriceCents int64  `json:"unit_price_cents"`
}
```

SubscriptionItem represents an add-on attached to a subscription.

**Campos:**

- `AddOnID` (`string`) — tag ``json:"addon_id"``
- `Quantity` (`int64`) — tag ``json:"quantity"``
- `UnitPriceCents` (`int64`) — tag ``json:"unit_price_cents"``

#### `type SubscriptionStatus` (named)

```go
type SubscriptionStatus string
```

SubscriptionStatus represents the lifecycle state of a subscription.

#### `type TrialEndBehavior` (named)

```go
type TrialEndBehavior string
```

TrialEndBehavior defines what happens when a trial period ends without payment.

#### `type UsageFilter` (struct)

```go
type UsageFilter struct {
	Subject *Subject   `json:"subject,omitempty"`
	ActorID string     `json:"actor_id,omitempty"`
	Metric  string     `json:"metric,omitempty"`
	From    *time.Time `json:"from,omitempty"`
	To      *time.Time `json:"to,omitempty"`
	Limit   int        `json:"limit,omitempty"`
}
```

UsageFilter filters usage records for listing or summarization.

**Campos:**

- `Subject` (`*Subject`) — tag ``json:"subject,omitempty"``
- `ActorID` (`string`) — tag ``json:"actor_id,omitempty"``
- `Metric` (`string`) — tag ``json:"metric,omitempty"``
- `From` (`*time.Time`) — tag ``json:"from,omitempty"``
- `To` (`*time.Time`) — tag ``json:"to,omitempty"``
- `Limit` (`int`) — tag ``json:"limit,omitempty"``

#### `type UsageRecord` (struct)

```go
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
```

UsageRecord logs a metered consumption event with both payer (Subject) and consumer (ActorID).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Subject` (`Subject`) — tag ``json:"subject"``
- `ActorID` (`string`) — tag ``json:"actor_id,omitempty"``
- `SubscriptionID` (`string`) — tag ``json:"subscription_id,omitempty"``
- `Metric` (`string`) — tag ``json:"metric"``
- `Quantity` (`int64`) — tag ``json:"quantity"``
- `CreditsCharged` (`int64`) — tag ``json:"credits_charged,omitempty"``
- `UnitCostCents` (`int64`) — tag ``json:"unit_cost_cents,omitempty"``
- `ResourceType` (`string`) — tag ``json:"resource_type,omitempty"``
- `ResourceID` (`string`) — tag ``json:"resource_id,omitempty"``
- `IdempotencyKey` (`string`) — tag ``json:"idempotency_key,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``
- `OccurredAt` (`time.Time`) — tag ``json:"occurred_at"``

#### `type UsageSummaryBucket` (struct)

```go
type UsageSummaryBucket struct {
	Key            string `json:"key"`
	TotalQuantity  int64  `json:"total_quantity"`
	TotalCredits   int64  `json:"total_credits"`
	TotalCostCents int64  `json:"total_cost_cents"`
	Count          int64  `json:"count"`
}
```

UsageSummaryBucket aggregates usage metrics by day, month, actor, or metric.

**Campos:**

- `Key` (`string`) — tag ``json:"key"``
- `TotalQuantity` (`int64`) — tag ``json:"total_quantity"``
- `TotalCredits` (`int64`) — tag ``json:"total_credits"``
- `TotalCostCents` (`int64`) — tag ``json:"total_cost_cents"``
- `Count` (`int64`) — tag ``json:"count"``

