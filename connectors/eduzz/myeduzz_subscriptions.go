package eduzz

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
	"time"
)

// SubscriptionStatus identifies the status of a MyEduzz subscription contract.
type SubscriptionStatus string

// Documented [SubscriptionStatus] values.
const (
	// SubscriptionStatusUpToDate indicates an active, up-to-date subscription.
	SubscriptionStatusUpToDate SubscriptionStatus = "upToDate"
	// SubscriptionStatusAwaitingPayment indicates a subscription awaiting payment.
	SubscriptionStatusAwaitingPayment SubscriptionStatus = "awaitingPayment"
	// SubscriptionStatusLate indicates a late subscription.
	SubscriptionStatusLate SubscriptionStatus = "late"
	// SubscriptionStatusCanceled indicates a canceled subscription.
	SubscriptionStatusCanceled SubscriptionStatus = "canceled"
	// SubscriptionStatusDefaulter indicates a defaulting subscription.
	SubscriptionStatusDefaulter SubscriptionStatus = "defaulter"
	// SubscriptionStatusSuspended indicates a suspended subscription.
	SubscriptionStatusSuspended SubscriptionStatus = "suspended"
	// SubscriptionStatusTrial indicates a subscription in trial period.
	SubscriptionStatusTrial SubscriptionStatus = "trial"
	// SubscriptionStatusFinished indicates a completed finite subscription.
	SubscriptionStatusFinished SubscriptionStatus = "finished"
	// SubscriptionStatusFree indicates a free subscription.
	SubscriptionStatusFree SubscriptionStatus = "free"
)

// MyEduzzPhone represents a structured phone number returned by MyEduzz
// subscription and customer endpoints.
type MyEduzzPhone struct {
	// CountryCode is the international calling code.
	CountryCode string `json:"countryCode"`
	// AreaCode is the regional area code.
	AreaCode string `json:"areaCode"`
	// Number is the subscriber phone number.
	Number string `json:"number"`
}

// SubscriptionInterruption holds cancellation or suspension metadata.
type SubscriptionInterruption struct {
	// CreatedAt is when the interruption was recorded.
	CreatedAt string `json:"createdAt"`
	// Type is the interruption kind ("cancel" or "suspend").
	Type string `json:"type"`
	// RemoveAccessDate is when student/customer access is scheduled to end.
	RemoveAccessDate string `json:"removeAccessDate"`
	// Reason is the interruption reason.
	Reason string `json:"reason"`
	// Origin identifies where the interruption originated.
	Origin string `json:"origin"`
	// PreviousStatus is the subscription status before the interruption.
	PreviousStatus SubscriptionStatus `json:"previousStatus"`
	// Responsible identifies who triggered the interruption.
	Responsible string `json:"responsible"`
}

// SubscriptionFrequency describes the billing cadence of a subscription.
type SubscriptionFrequency struct {
	// Type is the cadence unit ("daily", "weekly", "monthly", "yearly").
	Type string `json:"type"`
	// Value is the number of units between charges.
	Value int `json:"value"`
}

// SubscriptionRecurrence describes schedule dates and billing frequency.
type SubscriptionRecurrence struct {
	// StartsAt is when the subscription started.
	StartsAt string `json:"startsAt"`
	// NextDueDate is the next scheduled billing date.
	NextDueDate string `json:"nextDueDate"`
	// CurrentDueDate is the current billing cycle due date.
	CurrentDueDate string `json:"currentDueDate"`
	// FinalDueDate is the final due date for finite subscriptions.
	FinalDueDate string `json:"finalDueDate"`
	// FinishesAt is when the subscription ends.
	FinishesAt string `json:"finishesAt"`
	// Frequency describes the billing interval.
	Frequency SubscriptionFrequency `json:"frequency"`
}

// SubscriptionCharges summarizes charge counts for a subscription.
type SubscriptionCharges struct {
	// Total is the total number of charges.
	Total int `json:"total"`
	// Current is the current cycle number.
	Current int `json:"current"`
	// Paid is the count of paid charges.
	Paid int `json:"paid"`
	// Pending is the count of pending charges.
	Pending int `json:"pending"`
	// Negotiated is the count of negotiated charges.
	Negotiated int `json:"negotiated"`
}

// SubscriptionProduct describes a product included in a [Subscription].
type SubscriptionProduct struct {
	// ID is the product identifier.
	ID string `json:"id"`
	// Title is the product title.
	Title string `json:"title"`
	// HasMembershipFee reports whether the product includes a membership fee.
	HasMembershipFee bool `json:"hasMembershipFee"`
	// MembershipFee is the membership fee amount.
	MembershipFee Money `json:"membershipFee"`
	// Deliveries lists delivery identifiers linked to this product.
	Deliveries []string `json:"deliveries,omitempty"`
}

// SubscriptionPayment describes recurring payment terms on a [Subscription].
type SubscriptionPayment struct {
	// Price is the recurring charge amount.
	Price Money `json:"price"`
	// Method is the payment method ("bankslip", "creditcard", "pix", "unknown").
	Method string `json:"method"`
	// Installments is the number of installments.
	Installments int `json:"installments"`
}

// SubscriptionClient describes the subscriber on a [Subscription].
type SubscriptionClient struct {
	// Name is the subscriber name.
	Name string `json:"name"`
	// Email is the subscriber email.
	Email string `json:"email"`
	// Phone is the subscriber structured phone number.
	Phone MyEduzzPhone `json:"phone"`
}

// Subscription is the central MyEduzz subscription type returned by
// ListSubscriptions, GetSubscription, and GetSubscriptionCustomer.
type Subscription struct {
	// ID is the subscription contract identifier.
	ID string `json:"id"`
	// CreatedAt is when the subscription was created.
	CreatedAt string `json:"createdAt"`
	// UpdatedAt is when the subscription was last updated.
	UpdatedAt string `json:"updatedAt"`
	// Status is the current subscription status.
	Status SubscriptionStatus `json:"status"`
	// FirstInvoiceID is the identifier of the first invoice.
	FirstInvoiceID string `json:"firstInvoiceId"`
	// IsFinite reports whether the subscription has a fixed number of cycles.
	IsFinite bool `json:"isFinite"`
	// IsUnlimitedInstallments reports whether installments are unlimited.
	IsUnlimitedInstallments bool `json:"isUnlimitedInstallments"`
	// HasNegotiation reports whether the subscription has an active negotiation.
	HasNegotiation bool `json:"hasNegotiation"`
	// Interruption holds cancellation/suspension details when interrupted.
	Interruption *SubscriptionInterruption `json:"interruption,omitzero"`
	// Recurrence holds billing schedule and cadence.
	Recurrence SubscriptionRecurrence `json:"recurrence"`
	// Charges holds charge counters.
	Charges SubscriptionCharges `json:"charges"`
	// Products lists the products covered by the subscription.
	Products []SubscriptionProduct `json:"products"`
	// Payment holds recurring payment method and price.
	Payment SubscriptionPayment `json:"payment"`
	// Client describes the subscriber.
	Client SubscriptionClient `json:"client"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListSubscriptionsOptions filters GET /myeduzz/v1/subscriptions.
type ListSubscriptionsOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// StartDate filters from this UTC timestamp (formatted with Z suffix).
	StartDate time.Time
	// EndDate filters until this UTC timestamp (formatted with Z suffix).
	EndDate time.Time
	// FilterBy selects whether dates filter by "creation" or "update".
	FilterBy string
}

// toQuery encodes opts into URL query parameters.
func (o ListSubscriptionsOptions) toQuery() url.Values {
	q := url.Values{}
	o.applyToQuery(q)
	if !o.StartDate.IsZero() {
		q.Set("startDate", FormatUTC(o.StartDate))
	}
	if !o.EndDate.IsZero() {
		q.Set("endDate", FormatUTC(o.EndDate))
	}
	if o.FilterBy != "" {
		q.Set("filterBy", o.FilterBy)
	}
	return q
}

// ListSubscriptions returns a paginated page of subscriptions
// (GET /myeduzz/v1/subscriptions).
func (s *MyEduzzService) ListSubscriptions(ctx context.Context, opts ListSubscriptionsOptions) (Page[Subscription], *Response, error) {
	var out Page[Subscription]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"myeduzz", "v1", "subscriptions"},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return Page[Subscription]{}, resp, err
	}
	return out, resp, nil
}

// SubscriptionsIter returns an iterator over all subscriptions matching opts.
func (s *MyEduzzService) SubscriptionsIter(ctx context.Context, opts ListSubscriptionsOptions) iter.Seq2[Subscription, error] {
	return paginate(ctx, opts.PageOptions, func(ctx context.Context, po PageOptions) (Page[Subscription], error) {
		cur := opts
		cur.PageOptions = po
		page, _, err := s.ListSubscriptions(ctx, cur)
		return page, err
	})
}

// GetSubscription returns a single subscription by ID
// (GET /myeduzz/v1/subscriptions/{id}).
func (s *MyEduzzService) GetSubscription(ctx context.Context, id string) (Subscription, *Response, error) {
	if err := validatePathSegment(id); err != nil {
		return Subscription{}, nil, err
	}
	var out Subscription
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"myeduzz", "v1", "subscriptions", id},
	}, &out)
	if err != nil {
		return Subscription{}, resp, err
	}
	return out, resp, nil
}

// SubscriptionCustomer represents a subscriber and their subscriptions returned
// by GET /myeduzz/v1/subscriptions/customers/{email}.
type SubscriptionCustomer struct {
	// Name is the subscriber name.
	Name string `json:"name"`
	// Email is the subscriber email address.
	Email string `json:"email"`
	// Phone is the subscriber structured phone number.
	Phone MyEduzzPhone `json:"phone"`
	// Subscriptions lists the subscriber's subscription contracts.
	Subscriptions []Subscription `json:"subscriptions"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// GetSubscriptionCustomer returns subscriber details and subscriptions by email
// (GET /myeduzz/v1/subscriptions/customers/{email}).
func (s *MyEduzzService) GetSubscriptionCustomer(ctx context.Context, email string) (SubscriptionCustomer, *Response, error) {
	if err := validatePathSegment(email); err != nil {
		return SubscriptionCustomer{}, nil, err
	}
	var out SubscriptionCustomer
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"myeduzz", "v1", "subscriptions", "customers", email},
	}, &out)
	if err != nil {
		return SubscriptionCustomer{}, resp, err
	}
	return out, resp, nil
}

// SubscriptionInvoicePayment describes payment info on a [SubscriptionInvoice].
type SubscriptionInvoicePayment struct {
	// Amount is the invoice total amount.
	Amount Money `json:"amount"`
	// Link is the payment URL.
	Link string `json:"link"`
	// Method is the payment method.
	Method string `json:"method"`
}

// SubscriptionInvoiceProduct identifies a product on a [SubscriptionInvoiceItem].
type SubscriptionInvoiceProduct struct {
	// ID is the product identifier.
	ID string `json:"id"`
	// Title is the product title.
	Title string `json:"title"`
}

// SubscriptionInvoiceItemAmount holds unit and total monetary amounts for an
// invoice line item.
type SubscriptionInvoiceItemAmount struct {
	// Amount is the unit amount.
	Amount Money `json:"amount"`
	// Total is the line total amount.
	Total Money `json:"total"`
}

// SubscriptionInvoiceItem describes one item on a [SubscriptionInvoice].
type SubscriptionInvoiceItem struct {
	// Product identifies the billed product.
	Product SubscriptionInvoiceProduct `json:"product"`
	// Description describes the line item.
	Description string `json:"description"`
	// Amount holds unit and total prices.
	Amount SubscriptionInvoiceItemAmount `json:"amount"`
	// Quantity is the billed quantity.
	Quantity int `json:"quantity"`
}

// SubscriptionInvoice represents an invoice belonging to a subscription.
type SubscriptionInvoice struct {
	// ID is the invoice identifier.
	ID string `json:"id"`
	// SubscriptionID is the parent subscription identifier.
	SubscriptionID string `json:"subscriptionId"`
	// CreatedAt is when the invoice was created.
	CreatedAt string `json:"createdAt"`
	// DueDate is the invoice due timestamp.
	DueDate string `json:"dueDate"`
	// Coupon is the coupon code applied, if any.
	Coupon string `json:"coupon"`
	// HasAffiliate reports whether an affiliate is linked to this invoice.
	HasAffiliate bool `json:"hasAffiliate"`
	// Status is the current invoice status.
	Status string `json:"status"`
	// Payment holds payment details.
	Payment SubscriptionInvoicePayment `json:"payment"`
	// Items lists the billed items.
	Items []SubscriptionInvoiceItem `json:"items"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListSubscriptionInvoices returns the invoices of a subscription
// (GET /myeduzz/v1/subscriptions/{id}/invoices).
func (s *MyEduzzService) ListSubscriptionInvoices(ctx context.Context, id string) (ItemsEnvelope[SubscriptionInvoice], *Response, error) {
	if err := validatePathSegment(id); err != nil {
		return ItemsEnvelope[SubscriptionInvoice]{}, nil, err
	}
	var out ItemsEnvelope[SubscriptionInvoice]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"myeduzz", "v1", "subscriptions", id, "invoices"},
	}, &out)
	if err != nil {
		return ItemsEnvelope[SubscriptionInvoice]{}, resp, err
	}
	return out, resp, nil
}

// AdditionalChargeInput is the request payload for
// POST /myeduzz/v1/subscriptions/additional-charges.
type AdditionalChargeInput struct {
	// SubscriptionID is the target subscription identifier.
	SubscriptionID string `json:"subscriptionId"`
	// OriginKey is the caller-defined origin reference key.
	OriginKey string `json:"originKey"`
	// ReferenceDate is the billing reference date (YYYY-MM-DD or UTC RFC 3339).
	ReferenceDate string `json:"referenceDate"`
	// PaymentStatusCallbackURL is the webhook callback URL for charge status updates.
	PaymentStatusCallbackURL string `json:"paymentStatusCallbackUrl"`
	// ContentID is the associated Eduzz content/product ID.
	ContentID string `json:"contentId"`
	// Price is the exact monetary amount to add to the next invoice.
	Price Money `json:"price"`
	// Description is the charge description shown on the invoice.
	Description string `json:"description"`
}

// AdditionalCharge is the response from
// POST /myeduzz/v1/subscriptions/additional-charges.
type AdditionalCharge struct {
	// ID is the created additional charge identifier.
	ID string `json:"id"`
	// OriginKey is the origin reference key.
	OriginKey string `json:"originKey"`
	// SubscriptionID is the target subscription identifier.
	SubscriptionID string `json:"subscriptionId"`
	// Status is the charge status ("pending", "paid", "canceled").
	Status string `json:"status"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// AddAdditionalCharge adds an extra charge to the next invoice of a
// subscription (POST /myeduzz/v1/subscriptions/additional-charges).
//
// This operation affects customer billing and is never retried automatically.
func (s *MyEduzzService) AddAdditionalCharge(ctx context.Context, in AdditionalChargeInput) (AdditionalCharge, *Response, error) {
	var out AdditionalCharge
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"myeduzz", "v1", "subscriptions", "additional-charges"},
		body:          in,
		sideEffecting: true,
	}, &out)
	if err != nil {
		return AdditionalCharge{}, resp, err
	}
	return out, resp, nil
}

// ChangeRecurringDateInput is the request payload for
// PUT /myeduzz/v1/subscriptions/{id}/recurring-date.
type ChangeRecurringDateInput struct {
	// DueDateDay is the new recurring billing day ("1", "5", "10", "15", "20", or "25").
	DueDateDay string `json:"dueDateDay"`
	// Motive is the documented reason for changing the billing day.
	Motive string `json:"motive"`
}

// ChangeRecurringDate changes the recurring billing day of a subscription
// (PUT /myeduzz/v1/subscriptions/{id}/recurring-date).
//
// This operation affects customer billing and is never retried automatically.
func (s *MyEduzzService) ChangeRecurringDate(ctx context.Context, id string, in ChangeRecurringDateInput) (StatusMessage, *Response, error) {
	if err := validatePathSegment(id); err != nil {
		return StatusMessage{}, nil, err
	}
	var out StatusMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPut,
		pathSegments:  []string{"myeduzz", "v1", "subscriptions", id, "recurring-date"},
		body:          in,
		sideEffecting: true,
	}, &out)
	if err != nil {
		return StatusMessage{}, resp, err
	}
	return out, resp, nil
}

// BulkCancelSubscriptionsInput is the request payload for
// POST /myeduzz/v1/subscriptions/bulk-cancel.
type BulkCancelSubscriptionsInput struct {
	// Subscriptions lists the subscription contract IDs to cancel.
	Subscriptions []string `json:"subscriptions"`
	// CancelReason is an optional cancellation reason.
	CancelReason string `json:"cancelReason,omitempty"`
}

// BulkCancelItemResult describes the per-item outcome for a subscription
// submitted to [MyEduzzService.BulkCancelSubscriptions].
type BulkCancelItemResult struct {
	// SubscriptionID is the subscription identifier.
	SubscriptionID string `json:"subscriptionId"`
	// Status is the per-item status ("accepted", "canceled", "failed", etc.).
	Status string `json:"status"`
	// Error holds an item-level error message when the item failed, if any.
	Error string `json:"error,omitempty"`
}

// BulkCancelResult is the response returned by
// [MyEduzzService.BulkCancelSubscriptions]. Eduzz processes bulk cancellation
// asynchronously (HTTP 202 with a status message); Results is populated only
// when the server explicitly returns per-item outcomes and remains empty
// otherwise. Confirm individual cancellations by calling
// [MyEduzzService.GetSubscription] for each subscription ID.
type BulkCancelResult struct {
	// Message is the status message returned by Eduzz.
	Message string `json:"message"`
	// Results holds per-subscription outcomes when explicitly returned by the server.
	Results []BulkCancelItemResult `json:"results,omitempty"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// BulkCancelSubscriptions requests asynchronous cancellation of multiple
// subscriptions (POST /myeduzz/v1/subscriptions/bulk-cancel).
//
// Because Eduzz queues bulk cancellations asynchronously (HTTP 202), Results
// stays empty unless the server explicitly returns per-item entries; confirm
// completion by querying each subscription via [MyEduzzService.GetSubscription].
//
// This operation affects customer billing and is never retried automatically.
func (s *MyEduzzService) BulkCancelSubscriptions(ctx context.Context, in BulkCancelSubscriptionsInput) (BulkCancelResult, *Response, error) {
	var out BulkCancelResult
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"myeduzz", "v1", "subscriptions", "bulk-cancel"},
		body:          in,
		sideEffecting: true,
	}, &out)
	if err != nil {
		return BulkCancelResult{}, resp, err
	}
	return out, resp, nil
}

// ReactivateSubscription reactivates a subscription contract
// (POST /myeduzz/v1/subscriptions/{id}/reactivate).
//
// This operation affects customer billing and is never retried automatically.
func (s *MyEduzzService) ReactivateSubscription(ctx context.Context, id string) (StatusMessage, *Response, error) {
	if err := validatePathSegment(id); err != nil {
		return StatusMessage{}, nil, err
	}
	var out StatusMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"myeduzz", "v1", "subscriptions", id, "reactivate"},
		sideEffecting: true,
	}, &out)
	if err != nil {
		return StatusMessage{}, resp, err
	}
	return out, resp, nil
}

// SendCardChangeEmail emails the subscriber a link to update their payment card
// (PUT /myeduzz/v1/subscriptions/{id}/send-card-change-email).
//
// This operation sends an email to a person and is never retried automatically.
func (s *MyEduzzService) SendCardChangeEmail(ctx context.Context, id string) (*Response, error) {
	if err := validatePathSegment(id); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:        http.MethodPut,
		pathSegments:  []string{"myeduzz", "v1", "subscriptions", id, "send-card-change-email"},
		sideEffecting: true,
	}, nil)
}
