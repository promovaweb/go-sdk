package hotmart

import (
	"context"
	"encoding/json"
	"errors"
	"iter"
	"net/http"
	"net/url"
	"strconv"
)

// SubscriptionStatus represents a Hotmart subscription status. Unknown values
// returned by the API are preserved as-is.
//
// Note on Hotmart spellings: REST endpoints use double-L and SELLER
// (CANCELLED_BY_CUSTOMER, CANCELLED_BY_SELLER, CANCELLED_BY_ADMIN), whereas
// Webhooks v2.0.0 use single-L and VENDOR (CANCELED_BY_CUSTOMER,
// CANCELED_BY_VENDOR, CANCELED_BY_ADMIN). Both sets of constants are provided.
type SubscriptionStatus string

// Documented Hotmart subscription statuses (REST and Webhook spellings).
const (
	// SubscriptionStatusActive indicates an active subscription.
	SubscriptionStatusActive SubscriptionStatus = "ACTIVE"
	// SubscriptionStatusInactive indicates an inactive subscription.
	SubscriptionStatusInactive SubscriptionStatus = "INACTIVE"
	// SubscriptionStatusDelayed indicates a subscription with delayed payment.
	SubscriptionStatusDelayed SubscriptionStatus = "DELAYED"
	// SubscriptionStatusStarted indicates a newly started subscription.
	SubscriptionStatusStarted SubscriptionStatus = "STARTED"
	// SubscriptionStatusOverdue indicates an overdue subscription.
	SubscriptionStatusOverdue SubscriptionStatus = "OVERDUE"
	// SubscriptionStatusCancelledByCustomer is the REST spelling for customer cancellation.
	SubscriptionStatusCancelledByCustomer SubscriptionStatus = "CANCELLED_BY_CUSTOMER"
	// SubscriptionStatusCancelledBySeller is the REST spelling for seller cancellation.
	SubscriptionStatusCancelledBySeller SubscriptionStatus = "CANCELLED_BY_SELLER"
	// SubscriptionStatusCancelledByAdmin is the REST spelling for admin cancellation.
	SubscriptionStatusCancelledByAdmin SubscriptionStatus = "CANCELLED_BY_ADMIN"
	// SubscriptionStatusCanceledByCustomer is the Webhook v2 spelling for customer cancellation.
	SubscriptionStatusCanceledByCustomer SubscriptionStatus = "CANCELED_BY_CUSTOMER"
	// SubscriptionStatusCanceledByVendor is the Webhook v2 spelling for vendor cancellation.
	SubscriptionStatusCanceledByVendor SubscriptionStatus = "CANCELED_BY_VENDOR"
	// SubscriptionStatusCanceledByAdmin is the Webhook v2 spelling for admin cancellation.
	SubscriptionStatusCanceledByAdmin SubscriptionStatus = "CANCELED_BY_ADMIN"
)

// SubscriptionsService provides operations on Hotmart subscriptions, billing
// cycles, cancellations, reactivations, due days, and plan switches.
type SubscriptionsService struct {
	// client is the parent Hotmart API client.
	client *Client
}

// SubscriptionPlan describes a subscription plan attached to a subscriber.
type SubscriptionPlan struct {
	// ID is the numeric plan ID.
	ID int64 `json:"id"`
	// Name is the plan name.
	Name string `json:"name"`
	// RecurrencyPeriod is the billing period in days.
	RecurrencyPeriod int `json:"recurrency_period"`
	// MaxChargeCycles is the maximum number of billing cycles.
	MaxChargeCycles int `json:"max_charge_cycles"`
	// OfferCode is the plan offer code.
	OfferCode string `json:"offer_code"`
}

// SubscriptionSubscriber identifies a subscriber inside subscription payloads.
type SubscriptionSubscriber struct {
	// Code is the unique subscriber code.
	Code string `json:"code"`
	// Name is the subscriber's full name.
	Name string `json:"name"`
	// Email is the subscriber's email address.
	Email string `json:"email"`
	// UCode is the subscriber's unique Hotmart user identifier.
	UCode string `json:"ucode"`
}

// SubscriptionItem represents a subscription returned by
// [SubscriptionsService.List].
type SubscriptionItem struct {
	// SubscriberCode is the unique subscriber code.
	SubscriberCode string `json:"subscriber_code"`
	// SubscriptionID is the numeric subscription ID.
	SubscriptionID int64 `json:"subscription_id"`
	// Status is the current subscription status.
	Status SubscriptionStatus `json:"status"`
	// AccessionDate is when the subscription started (Unix ms).
	AccessionDate EpochMillis `json:"accession_date"`
	// EndAccessionDate is when the subscription ended, if applicable (Unix ms).
	EndAccessionDate EpochMillis `json:"end_accession_date"`
	// RequestDate is when the subscription was requested (Unix ms).
	RequestDate EpochMillis `json:"request_date"`
	// DateNextCharge is the scheduled next billing date (Unix ms).
	DateNextCharge EpochMillis `json:"date_next_charge"`
	// Trial reports whether the subscription is in a trial period.
	Trial bool `json:"trial"`
	// Plan describes the subscribed plan.
	Plan SubscriptionPlan `json:"plan"`
	// Product identifies the subscribed product.
	Product SaleProductRef `json:"product"`
	// Price is the subscription price.
	Price Money `json:"price"`
	// Subscriber holds subscriber identity details.
	Subscriber SubscriptionSubscriber `json:"subscriber"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [SubscriptionItem] fields and preserves unknown JSON keys in Extra.
func (s *SubscriptionItem) UnmarshalJSON(data []byte) error {
	type alias SubscriptionItem
	return unmarshalWithExtra(data, (*alias)(s), &s.Extra)
}

// MarshalJSON encodes known [SubscriptionItem] fields merged with unknown fields preserved in Extra.
func (s SubscriptionItem) MarshalJSON() ([]byte, error) {
	type alias SubscriptionItem
	return marshalWithExtra(alias(s), s.Extra)
}

// SubscriptionsListOptions configures filters for [SubscriptionsService.List]
// and [SubscriptionsService.All].
type SubscriptionsListOptions struct {
	// ListOptions configures max_results, page_token, and select.
	ListOptions
	// ProductID filters by numeric product ID.
	ProductID int64
	// Plan filters by plan name.
	Plan string
	// PlanID filters by numeric plan ID.
	PlanID int64
	// AccessionDate filters subscriptions starting from this UTC timestamp (Unix ms).
	AccessionDate EpochMillis
	// EndAccessionDate filters subscriptions up to this UTC timestamp (Unix ms).
	EndAccessionDate EpochMillis
	// Status filters by subscription status.
	Status SubscriptionStatus
	// SubscriberCode filters by subscriber code.
	SubscriberCode string
	// SubscriberEmail filters by subscriber email.
	SubscriberEmail string
	// Transaction filters by transaction code.
	Transaction string
	// Trial filters by trial status when non-nil.
	Trial *bool
	// CancelationDate filters cancellations from this UTC timestamp (Unix ms).
	CancelationDate EpochMillis
	// EndCancelationDate filters cancellations up to this UTC timestamp (Unix ms).
	EndCancelationDate EpochMillis
	// DateNextCharge filters next charge from this UTC timestamp (Unix ms).
	DateNextCharge EpochMillis
	// EndDateNextCharge filters next charge up to this UTC timestamp (Unix ms).
	EndDateNextCharge EpochMillis
}

// toQuery converts opts into URL query parameters.
func (o SubscriptionsListOptions) toQuery() (url.Values, error) {
	q := url.Values{}
	o.applyToQuery(q)
	if o.ProductID > 0 {
		q.Set("product_id", strconv.FormatInt(o.ProductID, 10))
	}
	setOptionalString(q, "plan", o.Plan)
	if o.PlanID > 0 {
		q.Set("plan_id", strconv.FormatInt(o.PlanID, 10))
	}
	if err := setFilterMillis(q, "accession_date", o.AccessionDate); err != nil {
		return nil, err
	}
	if err := setFilterMillis(q, "end_accession_date", o.EndAccessionDate); err != nil {
		return nil, err
	}
	setOptionalString(q, "status", string(o.Status))
	setOptionalString(q, "subscriber_code", o.SubscriberCode)
	setOptionalString(q, "subscriber_email", o.SubscriberEmail)
	setOptionalString(q, "transaction", o.Transaction)
	if o.Trial != nil {
		q.Set("trial", strconv.FormatBool(*o.Trial))
	}
	if err := setFilterMillis(q, "cancelation_date", o.CancelationDate); err != nil {
		return nil, err
	}
	if err := setFilterMillis(q, "end_cancelation_date", o.EndCancelationDate); err != nil {
		return nil, err
	}
	if err := setFilterMillis(q, "date_next_charge", o.DateNextCharge); err != nil {
		return nil, err
	}
	if err := setFilterMillis(q, "end_date_next_charge", o.EndDateNextCharge); err != nil {
		return nil, err
	}
	return q, nil
}

// List retrieves a page of subscriptions via GET /payments/api/v1/subscriptions.
func (s *SubscriptionsService) List(ctx context.Context, opts SubscriptionsListOptions) (Page[SubscriptionItem], *Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		return Page[SubscriptionItem]{}, nil, err
	}
	var page Page[SubscriptionItem]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments", "api", "v1", "subscriptions"},
		query:        q,
	}, &page)
	if err != nil {
		return Page[SubscriptionItem]{}, resp, err
	}
	return page, resp, nil
}

// All iterates over all pages of subscriptions.
func (s *SubscriptionsService) All(ctx context.Context, opts SubscriptionsListOptions) iter.Seq2[SubscriptionItem, error] {
	return paginate(ctx, opts.PageToken, func(ctx context.Context, token string) (Page[SubscriptionItem], error) {
		cur := opts
		cur.PageToken = token
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// SubscriptionRecurrency summarizes the latest recurrence cycle of a
// subscription.
type SubscriptionRecurrency struct {
	// Number is the recurrence cycle number.
	Number int `json:"number"`
	// RequestDate is when the recurrence was requested (Unix ms).
	RequestDate EpochMillis `json:"request_date"`
	// TransactionNumber is the transaction code for the recurrence.
	TransactionNumber string `json:"transaction_number"`
	// BillingType is the billing type for the recurrence.
	BillingType string `json:"billing_type"`
	// Status is the recurrence status.
	Status string `json:"status"`
}

// SubscriptionSummaryItem represents an entry returned by
// [SubscriptionsService.Summary].
type SubscriptionSummaryItem struct {
	// SubscriberCode is the unique subscriber code.
	SubscriberCode string `json:"subscriber_code"`
	// SubscriptionID is the numeric subscription ID.
	SubscriptionID int64 `json:"subscription_id"`
	// Status is the subscription status.
	Status SubscriptionStatus `json:"status"`
	// AccessionDate is when the subscription started (Unix ms).
	AccessionDate EpochMillis `json:"accession_date"`
	// DateNextCharge is the next scheduled charge date (Unix ms).
	DateNextCharge EpochMillis `json:"date_next_charge"`
	// Lifetime is the subscription lifetime in days.
	Lifetime int `json:"lifetime"`
	// PlanName is the subscribed plan name.
	PlanName string `json:"plan_name"`
	// ProductName is the subscribed product name.
	ProductName string `json:"product_name"`
	// ProductID is the numeric product ID.
	ProductID int64 `json:"product_id"`
	// Subscriber holds subscriber identity details.
	Subscriber SubscriptionSubscriber `json:"subscriber"`
	// LastRecurrency summarizes the latest recurrence cycle.
	LastRecurrency SubscriptionRecurrency `json:"last_recurrency"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [SubscriptionSummaryItem] fields and preserves unknown JSON keys in Extra.
func (s *SubscriptionSummaryItem) UnmarshalJSON(data []byte) error {
	type alias SubscriptionSummaryItem
	return unmarshalWithExtra(data, (*alias)(s), &s.Extra)
}

// MarshalJSON encodes known [SubscriptionSummaryItem] fields merged with unknown fields preserved in Extra.
func (s SubscriptionSummaryItem) MarshalJSON() ([]byte, error) {
	type alias SubscriptionSummaryItem
	return marshalWithExtra(alias(s), s.Extra)
}

// SubscriptionsSummaryOptions configures filters for
// [SubscriptionsService.Summary].
type SubscriptionsSummaryOptions struct {
	// ListOptions configures max_results, page_token, and select.
	ListOptions
	// ProductID filters by numeric product ID.
	ProductID int64
	// SubscriberCode filters by subscriber code.
	SubscriberCode string
	// AccessionDate filters by start of accession date range (Unix ms).
	AccessionDate EpochMillis
	// EndAccessionDate filters by end of accession date range (Unix ms).
	EndAccessionDate EpochMillis
	// DateNextCharge filters by start of next charge date range (Unix ms).
	DateNextCharge EpochMillis
	// EndDateNextCharge filters by end of next charge date range (Unix ms).
	EndDateNextCharge EpochMillis
}

// toQuery converts opts into URL query parameters.
func (o SubscriptionsSummaryOptions) toQuery() (url.Values, error) {
	q := url.Values{}
	o.applyToQuery(q)
	if o.ProductID > 0 {
		q.Set("product_id", strconv.FormatInt(o.ProductID, 10))
	}
	setOptionalString(q, "subscriber_code", o.SubscriberCode)
	if err := setFilterMillis(q, "accession_date", o.AccessionDate); err != nil {
		return nil, err
	}
	if err := setFilterMillis(q, "end_accession_date", o.EndAccessionDate); err != nil {
		return nil, err
	}
	if err := setFilterMillis(q, "date_next_charge", o.DateNextCharge); err != nil {
		return nil, err
	}
	if err := setFilterMillis(q, "end_date_next_charge", o.EndDateNextCharge); err != nil {
		return nil, err
	}
	return q, nil
}

// Summary retrieves a page of subscription summaries via
// GET /payments/api/v1/subscriptions/summary.
func (s *SubscriptionsService) Summary(ctx context.Context, opts SubscriptionsSummaryOptions) (Page[SubscriptionSummaryItem], *Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		return Page[SubscriptionSummaryItem]{}, nil, err
	}
	var page Page[SubscriptionSummaryItem]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments", "api", "v1", "subscriptions", "summary"},
		query:        q,
	}, &page)
	if err != nil {
		return Page[SubscriptionSummaryItem]{}, resp, err
	}
	return page, resp, nil
}

// SubscriptionTransactionItem represents a billing transaction for a
// subscription.
type SubscriptionTransactionItem struct {
	// Transaction is the Hotmart transaction code.
	Transaction string `json:"transaction"`
	// SubscriberCode is the subscriber code.
	SubscriberCode string `json:"subscriber_code"`
	// Status is the transaction status.
	Status TransactionStatus `json:"status"`
	// RecurrencyStatus is the recurrence status.
	RecurrencyStatus string `json:"recurrency_status"`
	// BillingType is the billing type.
	BillingType string `json:"billing_type"`
	// PaymentType is the payment type.
	PaymentType PaymentType `json:"payment_type"`
	// OrderDate is when the order was created (Unix ms).
	OrderDate EpochMillis `json:"order_date"`
	// ApprovedDate is when the payment was approved (Unix ms).
	ApprovedDate EpochMillis `json:"approved_date"`
	// Product identifies the subscribed product.
	Product SaleProductRef `json:"product"`
	// Plan describes the subscribed plan.
	Plan SubscriptionPlan `json:"plan"`
	// Price is the transaction amount.
	Price Money `json:"price"`
	// Buyer holds buyer details.
	Buyer SaleBuyer `json:"buyer"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [SubscriptionTransactionItem] fields and preserves unknown JSON keys in Extra.
func (s *SubscriptionTransactionItem) UnmarshalJSON(data []byte) error {
	type alias SubscriptionTransactionItem
	return unmarshalWithExtra(data, (*alias)(s), &s.Extra)
}

// MarshalJSON encodes known [SubscriptionTransactionItem] fields merged with unknown fields preserved in Extra.
func (s SubscriptionTransactionItem) MarshalJSON() ([]byte, error) {
	type alias SubscriptionTransactionItem
	return marshalWithExtra(alias(s), s.Extra)
}

// SubscriptionTransactionsOptions configures filters for
// [SubscriptionsService.Transactions].
type SubscriptionTransactionsOptions struct {
	// ListOptions configures max_results, page_token, and select.
	ListOptions
	// ProductID filters by numeric product ID.
	ProductID int64
	// SubscriberCode filters by subscriber code.
	SubscriberCode string
	// TransactionDate filters transactions from this UTC timestamp (Unix ms).
	TransactionDate EpochMillis
	// EndTransactionDate filters transactions up to this UTC timestamp (Unix ms).
	EndTransactionDate EpochMillis
	// TransactionStatus filters by transaction status.
	TransactionStatus TransactionStatus
	// BillingType filters by billing type.
	BillingType string
	// RecurrencyStatus filters by recurrence status.
	RecurrencyStatus string
	// PurchasePaymentType filters by purchase payment type.
	PurchasePaymentType PaymentType
	// OfferCode filters by offer code.
	OfferCode string
}

// toQuery converts opts into URL query parameters.
func (o SubscriptionTransactionsOptions) toQuery() (url.Values, error) {
	q := url.Values{}
	o.applyToQuery(q)
	if o.ProductID > 0 {
		q.Set("product_id", strconv.FormatInt(o.ProductID, 10))
	}
	setOptionalString(q, "subscriber_code", o.SubscriberCode)
	if err := setFilterMillis(q, "transaction_date", o.TransactionDate); err != nil {
		return nil, err
	}
	if err := setFilterMillis(q, "end_transaction_date", o.EndTransactionDate); err != nil {
		return nil, err
	}
	setOptionalString(q, "transaction_status", string(o.TransactionStatus))
	setOptionalString(q, "billing_type", o.BillingType)
	setOptionalString(q, "recurrency_status", o.RecurrencyStatus)
	setOptionalString(q, "purchase_payment_type", string(o.PurchasePaymentType))
	setOptionalString(q, "offer_code", o.OfferCode)
	return q, nil
}

// Transactions retrieves subscription billing transactions via
// GET /payments/api/v1/subscriptions/transactions.
func (s *SubscriptionsService) Transactions(ctx context.Context, opts SubscriptionTransactionsOptions) (Page[SubscriptionTransactionItem], *Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		return Page[SubscriptionTransactionItem]{}, nil, err
	}
	var page Page[SubscriptionTransactionItem]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments", "api", "v1", "subscriptions", "transactions"},
		query:        q,
	}, &page)
	if err != nil {
		return Page[SubscriptionTransactionItem]{}, resp, err
	}
	return page, resp, nil
}

// SubscriptionPurchase represents a single charge/purchase for a subscriber.
type SubscriptionPurchase struct {
	// Transaction is the Hotmart transaction code.
	Transaction string `json:"transaction"`
	// ApprovedDate is when the charge was approved (Unix ms).
	ApprovedDate EpochMillis `json:"approved_date"`
	// PaymentEngine is the payment engine name.
	PaymentEngine string `json:"payment_engine"`
	// Status is the transaction status.
	Status TransactionStatus `json:"status"`
	// Price is the charge amount.
	Price Money `json:"price"`
	// PaymentType is the payment type.
	PaymentType PaymentType `json:"payment_type"`
	// PaymentMethod is the payment method code.
	PaymentMethod string `json:"payment_method"`
	// RecurrencyNumber is the recurrence cycle number.
	RecurrencyNumber int `json:"recurrency_number"`
	// UnderWarranty reports whether the purchase is still under warranty.
	UnderWarranty bool `json:"under_warranty"`
	// PurchaseSubscription reports whether this purchase belongs to a subscription.
	PurchaseSubscription bool `json:"purchase_subscription"`
}

// Purchases retrieves all purchases for subscriberCode via
// GET /payments/api/v1/subscriptions/{subscriber_code}/purchases.
func (s *SubscriptionsService) Purchases(ctx context.Context, subscriberCode string) ([]SubscriptionPurchase, *Response, error) {
	if err := validatePathSegment(subscriberCode); err != nil {
		return nil, nil, err
	}
	var out []SubscriptionPurchase
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments", "api", "v1", "subscriptions", subscriberCode, "purchases"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// CancelSubscriptionRequest configures [SubscriptionsService.Cancel].
type CancelSubscriptionRequest struct {
	// SendMail controls whether Hotmart emails the subscriber about the
	// cancellation. Use a pointer to distinguish omitted from false.
	SendMail *bool `json:"send_mail,omitempty"`
}

// CancelSubscriptionsBatchRequest configures
// [SubscriptionsService.CancelBatch].
type CancelSubscriptionsBatchRequest struct {
	// SubscriberCodes is the list of subscriber codes to cancel.
	SubscriberCodes []string `json:"subscriber_code"`
	// SendMail controls whether Hotmart emails subscribers about the
	// cancellation.
	SendMail *bool `json:"send_mail,omitempty"`
}

// MarshalJSON encodes [CancelSubscriptionsBatchRequest] ensuring required array
// fields marshal as [] instead of null without mutating the caller's value.
func (r CancelSubscriptionsBatchRequest) MarshalJSON() ([]byte, error) {
	type alias CancelSubscriptionsBatchRequest
	r.SubscriberCodes = nonNilSlice(r.SubscriberCodes)
	return json.Marshal(alias(r))
}

// ReactivateSubscriptionRequest configures [SubscriptionsService.Reactivate].
// Charge is required and must be set explicitly (true or false) so callers
// never trigger an unintended immediate charge by default.
type ReactivateSubscriptionRequest struct {
	// Charge specifies whether to trigger an immediate charge upon reactivation.
	// Required: must be non-nil.
	Charge *bool `json:"charge"`
}

// ReactivateSubscriptionsBatchRequest configures
// [SubscriptionsService.ReactivateBatch]. Charge is required and must be set
// explicitly (true or false).
type ReactivateSubscriptionsBatchRequest struct {
	// SubscriberCodes is the list of subscriber codes to reactivate.
	SubscriberCodes []string `json:"subscriber_code"`
	// Charge specifies whether to trigger an immediate charge upon reactivation.
	// Required: must be non-nil.
	Charge *bool `json:"charge"`
}

// MarshalJSON encodes [ReactivateSubscriptionsBatchRequest] ensuring required
// array fields marshal as [] instead of null without mutating the caller's
// value.
func (r ReactivateSubscriptionsBatchRequest) MarshalJSON() ([]byte, error) {
	type alias ReactivateSubscriptionsBatchRequest
	r.SubscriberCodes = nonNilSlice(r.SubscriberCodes)
	return json.Marshal(alias(r))
}

// SubscriptionShopper holds shopper contact details returned on subscription
// state changes.
type SubscriptionShopper struct {
	// Email is the shopper's email address.
	Email string `json:"email"`
	// Phone is the shopper's phone number.
	Phone string `json:"phone"`
}

// SubscriptionBatchSuccess represents a single successful item in a batch
// subscription operation.
type SubscriptionBatchSuccess struct {
	// SubscriberCode is the subscriber code that succeeded.
	SubscriberCode string `json:"subscriber_code"`
	// Status is the resulting subscription status.
	Status SubscriptionStatus `json:"status"`
}

// SubscriptionBatchFailure represents a single failed item in a batch
// subscription operation.
type SubscriptionBatchFailure struct {
	// SubscriberCode is the subscriber code that failed.
	SubscriberCode string `json:"subscriber_code"`
	// Error is the error code for this item.
	Error string `json:"error"`
	// Message is the human-readable failure reason.
	Message string `json:"message"`
}

// SubscriptionStatusResponse represents the server response to
// [SubscriptionsService.Cancel] or [SubscriptionsService.Reactivate].
type SubscriptionStatusResponse struct {
	// Status is the resulting subscription status.
	Status SubscriptionStatus `json:"status"`
	// SubscriberCode is the subscriber code.
	SubscriberCode string `json:"subscriber_code"`
	// CreationDate is when the subscription was created (Unix ms).
	CreationDate EpochMillis `json:"creation_date"`
	// CurrentRecurrency is the current recurrence cycle number.
	CurrentRecurrency int `json:"current_recurrency"`
	// DateLastRecurrency is the date of the last recurrence (Unix ms).
	DateLastRecurrency EpochMillis `json:"date_last_recurrency"`
	// DateNextCharge is the next scheduled billing date (Unix ms).
	DateNextCharge EpochMillis `json:"date_next_charge"`
	// DueDay is the monthly billing day.
	DueDay int `json:"due_day"`
	// TrialPeriod is the trial period duration in days.
	TrialPeriod int `json:"trial_period"`
	// IntervalTypeBetweenCharges is the billing interval unit (for example, DAY, MONTH).
	IntervalTypeBetweenCharges string `json:"interval_type_between_charges"`
	// IntervalBetweenCharges is the number of interval units between charges.
	IntervalBetweenCharges int `json:"interval_between_charges"`
	// MaxChargeCycles is the maximum number of charge cycles.
	MaxChargeCycles int `json:"max_charge_cycles"`
	// ActivationDate is when the subscription was activated (Unix ms).
	ActivationDate EpochMillis `json:"activation_date"`
	// Shopper holds shopper contact details.
	Shopper SubscriptionShopper `json:"shopper"`
	// FailSubscriptions lists any failed subscription entries returned inline.
	FailSubscriptions []SubscriptionBatchFailure `json:"fail_subscriptions"`
	// SuccessSubscriptions lists any succeeded subscription entries returned inline.
	SuccessSubscriptions []SubscriptionBatchSuccess `json:"success_subscriptions"`
}

// SubscriptionBatchResponse returns per-item results for batch subscription
// operations, separating successes and failures.
type SubscriptionBatchResponse struct {
	// SuccessSubscriptions lists subscriptions that succeeded.
	SuccessSubscriptions []SubscriptionBatchSuccess `json:"success_subscriptions"`
	// FailSubscriptions lists subscriptions that failed with per-item errors.
	FailSubscriptions []SubscriptionBatchFailure `json:"fail_subscriptions"`
}

// Cancel cancels a single subscription via
// POST /payments/api/v1/subscriptions/{subscriber_code}/cancel.
//
// WARNING: This operation affects billing and may notify the subscriber by
// email. It never retries automatically and never follows HTTP redirects.
func (s *SubscriptionsService) Cancel(ctx context.Context, subscriberCode string, req CancelSubscriptionRequest) (SubscriptionStatusResponse, *Response, error) {
	if err := validatePathSegment(subscriberCode); err != nil {
		return SubscriptionStatusResponse{}, nil, err
	}
	var out SubscriptionStatusResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"payments", "api", "v1", "subscriptions", subscriberCode, "cancel"},
		body:         req,
	}, &out)
	if err != nil {
		return SubscriptionStatusResponse{}, resp, err
	}
	return out, resp, nil
}

// CancelBatch cancels multiple subscriptions via
// POST /payments/api/v1/subscriptions/cancel, returning per-item successes and
// failures.
//
// WARNING: This operation affects billing and may notify subscribers by email.
// It never retries automatically and never follows HTTP redirects.
func (s *SubscriptionsService) CancelBatch(ctx context.Context, req CancelSubscriptionsBatchRequest) (SubscriptionBatchResponse, *Response, error) {
	if len(req.SubscriberCodes) == 0 {
		return SubscriptionBatchResponse{}, nil, errors.New("hotmart: subscriber_code list must not be empty")
	}
	var out SubscriptionBatchResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"payments", "api", "v1", "subscriptions", "cancel"},
		body:         req,
	}, &out)
	if err != nil {
		return SubscriptionBatchResponse{}, resp, err
	}
	return out, resp, nil
}

// Reactivate requests reactivation of a subscription via
// POST /payments/api/v1/subscriptions/{subscriber_code}/reactivate.
//
// WARNING: This operation may charge the subscriber immediately and sends an
// email with a payment link. Callers must explicitly set [ReactivateSubscriptionRequest.Charge]
// to true or false (nil is rejected). It never retries automatically and never
// follows HTTP redirects.
func (s *SubscriptionsService) Reactivate(ctx context.Context, subscriberCode string, req ReactivateSubscriptionRequest) (SubscriptionStatusResponse, *Response, error) {
	if err := validatePathSegment(subscriberCode); err != nil {
		return SubscriptionStatusResponse{}, nil, err
	}
	if req.Charge == nil {
		return SubscriptionStatusResponse{}, nil, errors.New("hotmart: charge must be explicitly set (true or false) on reactivate")
	}
	var out SubscriptionStatusResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"payments", "api", "v1", "subscriptions", subscriberCode, "reactivate"},
		body:         req,
	}, &out)
	if err != nil {
		return SubscriptionStatusResponse{}, resp, err
	}
	return out, resp, nil
}

// ReactivateBatch requests reactivation of multiple subscriptions via
// POST /payments/api/v1/subscriptions/reactivate, returning per-item successes
// and failures.
//
// WARNING: This operation may charge subscribers immediately and sends emails.
// Callers must explicitly set [ReactivateSubscriptionsBatchRequest.Charge] to
// true or false (nil is rejected). It never retries automatically and never
// follows HTTP redirects.
func (s *SubscriptionsService) ReactivateBatch(ctx context.Context, req ReactivateSubscriptionsBatchRequest) (SubscriptionBatchResponse, *Response, error) {
	if len(req.SubscriberCodes) == 0 {
		return SubscriptionBatchResponse{}, nil, errors.New("hotmart: subscriber_code list must not be empty")
	}
	if req.Charge == nil {
		return SubscriptionBatchResponse{}, nil, errors.New("hotmart: charge must be explicitly set (true or false) on reactivate")
	}
	var out SubscriptionBatchResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"payments", "api", "v1", "subscriptions", "reactivate"},
		body:         req,
	}, &out)
	if err != nil {
		return SubscriptionBatchResponse{}, resp, err
	}
	return out, resp, nil
}

// ChangeDueDayRequest configures [SubscriptionsService.ChangeDueDay].
type ChangeDueDayRequest struct {
	// DueDay is the new day of the month for billing (1..31).
	DueDay int `json:"due_day"`
}

// ChangeDueDayResponse represents the updated billing due day.
type ChangeDueDayResponse struct {
	// SubscriberCode is the subscriber code.
	SubscriberCode string `json:"subscriber_code"`
	// DueDay is the new billing day of the month.
	DueDay int `json:"due_day"`
	// DateNextCharge is the updated next charge timestamp (Unix ms).
	DateNextCharge EpochMillis `json:"date_next_charge"`
}

// ChangeDueDay updates the billing due day of a subscription via
// PATCH /payments/api/v1/subscriptions/{subscriber_code}.
//
// WARNING: This operation alters recurring billing schedules. It never retries
// automatically and never follows HTTP redirects.
func (s *SubscriptionsService) ChangeDueDay(ctx context.Context, subscriberCode string, req ChangeDueDayRequest) (ChangeDueDayResponse, *Response, error) {
	if err := validatePathSegment(subscriberCode); err != nil {
		return ChangeDueDayResponse{}, nil, err
	}
	if req.DueDay < 1 || req.DueDay > 31 {
		return ChangeDueDayResponse{}, nil, errors.New("hotmart: due_day must be between 1 and 31")
	}
	var out ChangeDueDayResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"payments", "api", "v1", "subscriptions", subscriberCode},
		body:         req,
	}, &out)
	if err != nil {
		return ChangeDueDayResponse{}, resp, err
	}
	return out, resp, nil
}

// SwitchPlanOption represents an eligible plan returned by
// [SubscriptionsService.ListSwitchPlans].
type SwitchPlanOption struct {
	// Name is the plan name.
	Name string `json:"name"`
	// OfferKey is the offer key required to switch to this plan.
	OfferKey string `json:"offer_key"`
	// RecurrencyPeriod is the billing period in days.
	RecurrencyPeriod int `json:"recurrency_period"`
	// Price is the plan price.
	Price Money `json:"price"`
}

// SwitchPlanListResponse wraps the eligible plans returned by
// [SubscriptionsService.ListSwitchPlans].
type SwitchPlanListResponse struct {
	// Plans lists the eligible destination plans.
	Plans []SwitchPlanOption `json:"plans"`
}

// SwitchPlanListOptions configures [SubscriptionsService.ListSwitchPlans].
type SwitchPlanListOptions struct {
	// ProductID is the required numeric product ID.
	ProductID int64
	// SubscriberCode is the required subscriber code.
	SubscriberCode string
	// Select is an optional comma-separated field list for Custom Response.
	Select string
}

// ListSwitchPlans lists eligible destination plans for a subscriber via
// GET /payments/api/v1/subscriptions/switch-plan/plans.
func (s *SubscriptionsService) ListSwitchPlans(ctx context.Context, opts SwitchPlanListOptions) (SwitchPlanListResponse, *Response, error) {
	if opts.ProductID <= 0 {
		return SwitchPlanListResponse{}, nil, errors.New("hotmart: product_id must be positive")
	}
	if err := requireNonEmpty("subscriber_code", opts.SubscriberCode); err != nil {
		return SwitchPlanListResponse{}, nil, err
	}
	q := url.Values{}
	q.Set("product_id", strconv.FormatInt(opts.ProductID, 10))
	q.Set("subscriber_code", opts.SubscriberCode)
	setOptionalString(q, "select", opts.Select)

	var out SwitchPlanListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments", "api", "v1", "subscriptions", "switch-plan", "plans"},
		query:        q,
	}, &out)
	if err != nil {
		return SwitchPlanListResponse{}, resp, err
	}
	return out, resp, nil
}

// SwitchPlanRequest configures [SubscriptionsService.SwitchPlan].
type SwitchPlanRequest struct {
	// SubscriberCode is the subscriber code to switch.
	SubscriberCode string `json:"subscriber_code"`
	// OfferKey is the target plan offer key.
	OfferKey string `json:"offer_key"`
}

// SwitchPlanResponse represents the result of [SubscriptionsService.SwitchPlan].
type SwitchPlanResponse struct {
	// SubscriberCode is the subscriber code.
	SubscriberCode string `json:"subscriber_code"`
	// OfferKey is the new offer key.
	OfferKey string `json:"offer_key"`
	// Status is the updated subscription status.
	Status SubscriptionStatus `json:"status"`
}

// SwitchPlan switches a subscriber to a different plan via
// POST /payments/api/v1/subscriptions/switch-plan.
//
// WARNING: This operation modifies recurring billing and pricing for the
// subscriber. It never retries automatically and never follows HTTP redirects.
func (s *SubscriptionsService) SwitchPlan(ctx context.Context, req SwitchPlanRequest) (SwitchPlanResponse, *Response, error) {
	if err := requireNonEmpty("subscriber_code", req.SubscriberCode); err != nil {
		return SwitchPlanResponse{}, nil, err
	}
	if err := requireNonEmpty("offer_key", req.OfferKey); err != nil {
		return SwitchPlanResponse{}, nil, err
	}
	var out SwitchPlanResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"payments", "api", "v1", "subscriptions", "switch-plan"},
		body:         req,
	}, &out)
	if err != nil {
		return SwitchPlanResponse{}, resp, err
	}
	return out, resp, nil
}
