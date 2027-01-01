package todoist

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// BillingService provides access to all 7 Todoist API v1 payment and usage
// billing endpoints.
type BillingService struct {
	// client is the parent Todoist API client.
	client *Client
}

// CancelPlanRequest is the request body for
// [BillingService.CancelPlanWithRedirectToStripe].
type CancelPlanRequest struct {
	// ReasonFlag is an optional cancellation reason identifier.
	ReasonFlag string `json:"reason_flag,omitempty"`
	// ReasonText is an optional short cancellation reason.
	ReasonText string `json:"reason_text,omitempty"`
	// ReasonDescription is an optional detailed cancellation explanation.
	ReasonDescription string `json:"reason_description,omitempty"`
	// ReturnURL is the URL to redirect back to from Stripe.
	ReturnURL string `json:"return_url,omitempty"`
}

// BillingPortalURLResponse is returned by
// [BillingService.CancelPlanWithRedirectToStripe].
type BillingPortalURLResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// BillingPortalURL is the Stripe billing portal redirect URL.
	BillingPortalURL string `json:"billing_portal_url"`
}

// UnmarshalJSON decodes a [BillingPortalURLResponse] while preserving unknown fields.
func (r *BillingPortalURLResponse) UnmarshalJSON(data []byte) error {
	type alias BillingPortalURLResponse
	return unmarshalWithUnknown(data, (*alias)(r), &r.ExtraFields)
}

// MarshalJSON encodes r while preserving any unknown JSON fields.
func (r BillingPortalURLResponse) MarshalJSON() ([]byte, error) {
	type alias BillingPortalURLResponse
	return marshalWithUnknown(alias(r), r.ExtraFields)
}

// SubscriptionInfo describes the user's current Todoist subscription status.
type SubscriptionInfo struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Plan is "free", "pro", "pro_gifted", or "pro_legacy".
	Plan string `json:"plan"`
	// Status is "none", "autorenew", "canceled", "expired", "trial", or "trial_canceled".
	Status string `json:"status"`
	// ActivationMethod is "stripe", "appstore", "playstore", "teams", or "manual".
	ActivationMethod string `json:"activation_method"`
	// ExpirationDate is the subscription expiration timestamp, if any.
	ExpirationDate string `json:"expiration_date,omitempty"`
	// HasBillingPortal reports whether a billing portal URL is available.
	HasBillingPortal bool `json:"has_billing_portal"`
	// BillingPortalURL is the billing portal URL, if available.
	BillingPortalURL string `json:"billing_portal_url,omitempty"`
	// HasBillingPortalSwitchToAnnual reports whether an annual switch URL exists.
	HasBillingPortalSwitchToAnnual bool `json:"has_billing_portal_switch_to_annual"`
	// BillingPortalSwitchToAnnualURL is the URL to switch to annual billing.
	BillingPortalSwitchToAnnualURL string `json:"billing_portal_switch_to_annual_url,omitempty"`
	// HasSwitchLegacyToCurrent reports whether legacy-to-current switch is available.
	HasSwitchLegacyToCurrent bool `json:"has_switch_legacy_to_current"`
	// InvoiceCreditBalance maps ISO 4217 currency codes to credit balances in
	// smallest integer currency units (cents).
	InvoiceCreditBalance map[string]int64 `json:"invoice_credit_balance,omitempty"`
	// PlanPrice holds the active plan price, when known.
	PlanPrice *PlanPrice `json:"plan_price,omitempty"`
}

// UnmarshalJSON decodes [SubscriptionInfo] while preserving unknown fields.
func (s *SubscriptionInfo) UnmarshalJSON(data []byte) error {
	type alias SubscriptionInfo
	return unmarshalWithUnknown(data, (*alias)(s), &s.ExtraFields)
}

// MarshalJSON encodes s while preserving any unknown JSON fields.
func (s SubscriptionInfo) MarshalJSON() ([]byte, error) {
	type alias SubscriptionInfo
	return marshalWithUnknown(alias(s), s.ExtraFields)
}

// UsageBillingHistoryOptions configures [BillingService.UsageHistory].
type UsageBillingHistoryOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// Product is the product identifier.
	Product string
	// Types filters history entry types.
	Types string
	// WorkspaceID optionally scopes history to a workspace.
	WorkspaceID *int64
}

// UsageHistoryEntry represents a single credit or debit entry in usage billing
// history (_HistoryEntry). Monetary amounts are integer microdollars.
type UsageHistoryEntry struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the entry identifier.
	ID int64 `json:"id"`
	// Type is the entry type (for example, "top_up", "usage", "adjustment").
	Type string `json:"type"`
	// Category is the usage category, if present.
	Category string `json:"category,omitempty"`
	// Description is a human-readable summary.
	Description string `json:"description,omitempty"`
	// Status is the settlement status.
	Status string `json:"status,omitempty"`
	// CreatedAt is the RFC 3339 creation timestamp.
	CreatedAt string `json:"created_at"`
	// InitiatingUserID is the user ID that triggered the entry, if any.
	InitiatingUserID string `json:"initiating_user_id,omitempty"`
	// ChargedAmount is the debited amount in integer microdollars, or nil.
	ChargedAmount *int64 `json:"charged_amount,omitempty"`
	// ChargedUnits is the debited usage units, or nil.
	ChargedUnits *int64 `json:"charged_units,omitempty"`
	// CreditedAmount is the credited amount in integer microdollars, or nil.
	CreditedAmount *int64 `json:"credited_amount,omitempty"`
	// CreditedUnits is the credited usage units, or nil.
	CreditedUnits *int64 `json:"credited_units,omitempty"`
	// Refs holds free-form reference metadata for the entry.
	Refs json.RawMessage `json:"refs,omitempty"`
}

// UnmarshalJSON decodes a [UsageHistoryEntry] while preserving unknown fields.
func (e *UsageHistoryEntry) UnmarshalJSON(data []byte) error {
	type alias UsageHistoryEntry
	return unmarshalWithUnknown(data, (*alias)(e), &e.ExtraFields)
}

// MarshalJSON encodes e while preserving any unknown JSON fields.
func (e UsageHistoryEntry) MarshalJSON() ([]byte, error) {
	type alias UsageHistoryEntry
	return marshalWithUnknown(alias(e), e.ExtraFields)
}

// UsageBillingHistoryResponse is returned by [BillingService.UsageHistory].
type UsageBillingHistoryResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Currency is the ISO 4217 currency code for all amounts in this page.
	Currency string `json:"currency"`
	// Entries holds the billing history entries.
	Entries []UsageHistoryEntry `json:"entries"`
	// HasMore reports whether more entries are available.
	HasMore bool `json:"has_more"`
	// NextCursor is the opaque pagination cursor for the next page.
	NextCursor string `json:"next_cursor,omitempty"`
}

// UnmarshalJSON decodes a [UsageBillingHistoryResponse] while preserving unknown fields.
func (r *UsageBillingHistoryResponse) UnmarshalJSON(data []byte) error {
	type alias UsageBillingHistoryResponse
	return unmarshalWithUnknown(data, (*alias)(r), &r.ExtraFields)
}

// MarshalJSON encodes r while preserving any unknown JSON fields.
func (r UsageBillingHistoryResponse) MarshalJSON() ([]byte, error) {
	type alias UsageBillingHistoryResponse
	return marshalWithUnknown(alias(r), r.ExtraFields)
}

// UsageBillingStateOptions configures [BillingService.UsageState].
type UsageBillingStateOptions struct {
	// Product is the product identifier.
	Product string
	// WorkspaceID optionally scopes state to a workspace.
	WorkspaceID *int64
}

// CreditStateResponse is returned by [BillingService.UsageState]. Monetary
// amounts are integer microdollars or minor currency units (no float64).
type CreditStateResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Currency is the account's ISO currency code.
	Currency string `json:"currency"`
	// AvailableAmount is the available balance in microdollars, or nil.
	AvailableAmount *int64 `json:"available_amount,omitempty"`
	// AvailableUnits is the available usage units, or nil.
	AvailableUnits *int64 `json:"available_units,omitempty"`
	// SettledAmount is the settled balance in microdollars, or nil.
	SettledAmount *int64 `json:"settled_amount,omitempty"`
	// SettledUnits is the settled usage units, or nil.
	SettledUnits *int64 `json:"settled_units,omitempty"`
	// Depleted reports whether available balance is exhausted.
	Depleted bool `json:"depleted"`
	// LowBalance reports whether available balance is at or below threshold.
	LowBalance bool `json:"low_balance"`
	// IsSettledLowBalance reports whether settled balance is at or below threshold.
	IsSettledLowBalance bool `json:"is_settled_low_balance"`
	// MinTopUpAmount is the smallest allowed top-up in minor currency units.
	MinTopUpAmount int64 `json:"min_top_up_amount"`
	// TopUpPresets lists suggested top-up amounts in minor currency units.
	TopUpPresets []int64 `json:"top_up_presets"`
	// UsageAllowed reports whether metered usage is currently permitted.
	UsageAllowed bool `json:"usage_allowed"`
	// UsageBlockReason explains why usage is blocked, when UsageAllowed is false.
	UsageBlockReason string `json:"usage_block_reason,omitempty"`
}

// UnmarshalJSON decodes a [CreditStateResponse] while preserving unknown fields.
func (r *CreditStateResponse) UnmarshalJSON(data []byte) error {
	type alias CreditStateResponse
	return unmarshalWithUnknown(data, (*alias)(r), &r.ExtraFields)
}

// MarshalJSON encodes r while preserving any unknown JSON fields.
func (r CreditStateResponse) MarshalJSON() ([]byte, error) {
	type alias CreditStateResponse
	return marshalWithUnknown(alias(r), r.ExtraFields)
}

// TopUpRequest is the request body for [BillingService.TopUp].
type TopUpRequest struct {
	// Amount is the top-up amount in the currency's smallest integer unit
	// (for example, 1000 for $10.00, required).
	Amount int64 `json:"amount"`
	// Currency is the ISO 4217 currency code (for example, "usd", required).
	Currency string `json:"currency"`
	// ReturnURL is the redirect URL after Stripe checkout completes (required).
	ReturnURL string `json:"return_url"`
	// WorkspaceID optionally targets a workspace balance.
	WorkspaceID *int64 `json:"workspace_id,omitempty"`
}

// TopUpResponse is returned by [BillingService.TopUp].
type TopUpResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// CheckoutURL is the Stripe Checkout URL.
	CheckoutURL string `json:"checkout_url"`
	// SessionID is the Stripe Checkout session ID.
	SessionID string `json:"session_id"`
}

// UnmarshalJSON decodes a [TopUpResponse] while preserving unknown fields.
func (r *TopUpResponse) UnmarshalJSON(data []byte) error {
	type alias TopUpResponse
	return unmarshalWithUnknown(data, (*alias)(r), &r.ExtraFields)
}

// MarshalJSON encodes r while preserving any unknown JSON fields.
func (r TopUpResponse) MarshalJSON() ([]byte, error) {
	type alias TopUpResponse
	return marshalWithUnknown(alias(r), r.ExtraFields)
}

// UsageSummaryOptions configures [BillingService.UsageSummary].
type UsageSummaryOptions struct {
	// Product is the product identifier.
	Product string
	// Category optionally filters by usage category.
	Category string
	// Since is the optional inclusive start timestamp.
	Since string
	// Until is the optional inclusive end timestamp.
	Until string
	// GroupBy groups summary rows by "automation" or "user".
	GroupBy string
	// WorkspaceID optionally scopes summary to a workspace.
	WorkspaceID *int64
}

// UsageGroupSummary represents one grouped row in [UsageSummaryResponse].
type UsageGroupSummary struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// AutomationID is the automation ID when grouped by automation.
	AutomationID string `json:"automation_id,omitempty"`
	// UserID is the user ID when grouped by user.
	UserID string `json:"user_id,omitempty"`
	// Description is a human-readable group label.
	Description string `json:"description,omitempty"`
	// ChargedAmount is the charged amount in integer microdollars.
	ChargedAmount int64 `json:"charged_amount"`
	// ChargedUnits is the charged usage units.
	ChargedUnits int64 `json:"charged_units"`
	// UsageCount is the number of usage runs in this group.
	UsageCount int64 `json:"usage_count"`
}

// UnmarshalJSON decodes a [UsageGroupSummary] while preserving unknown fields.
func (g *UsageGroupSummary) UnmarshalJSON(data []byte) error {
	type alias UsageGroupSummary
	return unmarshalWithUnknown(data, (*alias)(g), &g.ExtraFields)
}

// MarshalJSON encodes g while preserving any unknown JSON fields.
func (g UsageGroupSummary) MarshalJSON() ([]byte, error) {
	type alias UsageGroupSummary
	return marshalWithUnknown(alias(g), g.ExtraFields)
}

// UsageSummaryResponse is returned by [BillingService.UsageSummary].
type UsageSummaryResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Currency is the ISO 4217 currency code.
	Currency string `json:"currency"`
	// ChargedAmount is the total charged amount in integer microdollars.
	ChargedAmount int64 `json:"charged_amount"`
	// ChargedUnits is the total charged usage units.
	ChargedUnits int64 `json:"charged_units"`
	// UsageCount is the total number of usage runs.
	UsageCount int64 `json:"usage_count"`
	// Groups holds per-automation or per-user breakdowns when GroupBy is set.
	Groups []UsageGroupSummary `json:"groups,omitempty"`
}

// UnmarshalJSON decodes a [UsageSummaryResponse] while preserving unknown fields.
func (r *UsageSummaryResponse) UnmarshalJSON(data []byte) error {
	type alias UsageSummaryResponse
	return unmarshalWithUnknown(data, (*alias)(r), &r.ExtraFields)
}

// MarshalJSON encodes r while preserving any unknown JSON fields.
func (r UsageSummaryResponse) MarshalJSON() ([]byte, error) {
	type alias UsageSummaryResponse
	return marshalWithUnknown(alias(r), r.ExtraFields)
}

// CancelPlanWithRedirectToStripe initiates plan cancellation and returns a
// Stripe billing portal URL
// (POST /api/v1/payments/cancel_plan_with_redirect_to_stripe).
//
// Billing operation: modifies an active paid subscription and never retries
// automatically after failure.
func (s *BillingService) CancelPlanWithRedirectToStripe(ctx context.Context, params CancelPlanRequest) (BillingPortalURLResponse, *Response, error) {
	var out BillingPortalURLResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "payments", "cancel_plan_with_redirect_to_stripe"},
		body:         params,
	}, &out)
	return out, resp, err
}

// GetSubscriptionInfo retrieves the authenticated user's subscription details
// (POST /api/v1/payments/get_subscription_info). Never retries automatically.
func (s *BillingService) GetSubscriptionInfo(ctx context.Context) (SubscriptionInfo, *Response, error) {
	var out SubscriptionInfo
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "payments", "get_subscription_info"},
	}, &out)
	return out, resp, err
}

// ReactivatePlan reactivates a canceled subscription plan
// (POST /api/v1/payments/reactivate_plan).
//
// Billing operation: resumes recurring charges and never retries automatically
// after failure.
func (s *BillingService) ReactivatePlan(ctx context.Context) (SubscriptionInfo, *Response, error) {
	var out SubscriptionInfo
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "payments", "reactivate_plan"},
	}, &out)
	return out, resp, err
}

// UsageHistory returns a page of metered usage billing history
// (GET /api/v1/usage_billing/history).
func (s *BillingService) UsageHistory(ctx context.Context, opts UsageBillingHistoryOptions) (UsageBillingHistoryResponse, *Response, error) {
	q := url.Values{}
	opts.applyQuery(q)
	setIfNonEmpty(q, "product", opts.Product)
	setIfNonEmpty(q, "types", opts.Types)
	if opts.WorkspaceID != nil {
		q.Set("workspace_id", strconv.FormatInt(*opts.WorkspaceID, 10))
	}
	var out UsageBillingHistoryResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "usage_billing", "history"},
		query:        q,
	}, &out)
	return out, resp, err
}

// UsageState returns the current metered credit balance and limits
// (GET /api/v1/usage_billing/state).
func (s *BillingService) UsageState(ctx context.Context, opts UsageBillingStateOptions) (CreditStateResponse, *Response, error) {
	q := url.Values{}
	setIfNonEmpty(q, "product", opts.Product)
	if opts.WorkspaceID != nil {
		q.Set("workspace_id", strconv.FormatInt(*opts.WorkspaceID, 10))
	}
	var out CreditStateResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "usage_billing", "state"},
		query:        q,
	}, &out)
	return out, resp, err
}

// TopUp starts a credit top-up checkout session
// (POST /api/v1/usage_billing/top_up).
//
// Billing operation: initiates a monetary charge and never retries
// automatically after failure.
func (s *BillingService) TopUp(ctx context.Context, params TopUpRequest) (TopUpResponse, *Response, error) {
	if params.Amount <= 0 {
		return TopUpResponse{}, nil, errors.New("todoist: top_up amount must be positive")
	}
	if strings.TrimSpace(params.Currency) == "" {
		return TopUpResponse{}, nil, errors.New("todoist: top_up currency is required")
	}
	if strings.TrimSpace(params.ReturnURL) == "" {
		return TopUpResponse{}, nil, errors.New("todoist: top_up return_url is required")
	}
	var out TopUpResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "usage_billing", "top_up"},
		body:         params,
	}, &out)
	return out, resp, err
}

// UsageSummary returns aggregated usage billing totals and optional group
// breakdowns (GET /api/v1/usage_billing/usage_summary).
func (s *BillingService) UsageSummary(ctx context.Context, opts UsageSummaryOptions) (UsageSummaryResponse, *Response, error) {
	q := url.Values{}
	setIfNonEmpty(q, "product", opts.Product)
	setIfNonEmpty(q, "category", opts.Category)
	setIfNonEmpty(q, "since", opts.Since)
	setIfNonEmpty(q, "until", opts.Until)
	setIfNonEmpty(q, "group_by", opts.GroupBy)
	if opts.WorkspaceID != nil {
		q.Set("workspace_id", strconv.FormatInt(*opts.WorkspaceID, 10))
	}
	var out UsageSummaryResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "usage_billing", "usage_summary"},
		query:        q,
	}, &out)
	return out, resp, err
}
