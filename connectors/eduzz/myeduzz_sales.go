package eduzz

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// MyEduzzService provides access to MyEduzz sales, subscriptions, products,
// customers, affiliates, and financial endpoints.
type MyEduzzService struct {
	// client is the owning Eduzz API client.
	client *Client
}

// SaleStatus identifies the lifecycle status of a MyEduzz sale.
type SaleStatus string

// Documented [SaleStatus] values.
const (
	// SaleStatusOpen indicates an open sale.
	SaleStatusOpen SaleStatus = "open"
	// SaleStatusProcessing indicates a sale being processed.
	SaleStatusProcessing SaleStatus = "processing"
	// SaleStatusPaid indicates a paid sale.
	SaleStatusPaid SaleStatus = "paid"
	// SaleStatusCanceled indicates a canceled sale.
	SaleStatusCanceled SaleStatus = "canceled"
	// SaleStatusWaitingRefund indicates a sale waiting for refund.
	SaleStatusWaitingRefund SaleStatus = "waitingRefund"
	// SaleStatusRefunded indicates a refunded sale.
	SaleStatusRefunded SaleStatus = "refunded"
	// SaleStatusDuplicated indicates a duplicated sale.
	SaleStatusDuplicated SaleStatus = "duplicated"
	// SaleStatusExpired indicates an expired sale.
	SaleStatusExpired SaleStatus = "expired"
	// SaleStatusRecovering indicates a sale in recovery.
	SaleStatusRecovering SaleStatus = "recovering"
	// SaleStatusWaitingPayment indicates a sale awaiting payment.
	SaleStatusWaitingPayment SaleStatus = "waitingPayment"
	// SaleStatusScheduled indicates a scheduled sale.
	SaleStatusScheduled SaleStatus = "scheduled"
	// SaleStatusNegotiated indicates a negotiated sale.
	SaleStatusNegotiated SaleStatus = "negotiated"
)

// ChargebackStatus identifies the status of a sale chargeback.
type ChargebackStatus string

// Documented [ChargebackStatus] values.
const (
	// ChargebackStatusNew indicates a newly opened chargeback.
	ChargebackStatusNew ChargebackStatus = "new"
	// ChargebackStatusWon indicates a chargeback won by the producer.
	ChargebackStatusWon ChargebackStatus = "won"
	// ChargebackStatusLost indicates a chargeback lost by the producer.
	ChargebackStatusLost ChargebackStatus = "lost"
	// ChargebackStatusWaitingDocuments indicates a chargeback awaiting evidence.
	ChargebackStatusWaitingDocuments ChargebackStatus = "waitingDocuments"
	// ChargebackStatusInAnalysis indicates a chargeback under analysis.
	ChargebackStatusInAnalysis ChargebackStatus = "inAnalysis"
)

// SalePayment describes payment method details of a [Sale].
type SalePayment struct {
	// Method is the high-level payment method (for example, "pix" or "creditCard").
	Method string `json:"method"`
	// Detail is the detailed payment method (for example, "visaCreditCard").
	Detail string `json:"detail"`
	// Link is the payment checkout or bankslip URL, if available.
	Link string `json:"link,omitempty"`
}

// SaleProduct describes the product associated with a [Sale] or [ChargebackItem].
type SaleProduct struct {
	// ID is the product identifier.
	ID string `json:"id"`
	// Name is the product name.
	Name string `json:"name"`
	// Type is the product category (digital, physical, service, ticket, etc.).
	Type string `json:"type"`
	// BillingType is the billing model (recurrence, single, free, other, unknown).
	BillingType string `json:"billingType,omitempty"`
	// SKU is the optional product SKU.
	SKU string `json:"sku,omitempty"`
}

// SaleRefund describes refund details on a [Sale].
type SaleRefund struct {
	// Type is the refund kind ("common" or "partial").
	Type string `json:"type"`
	// Value is the total refunded amount.
	Value Money `json:"value"`
	// PartialValue is the partial refund amount, if applicable.
	PartialValue Money `json:"partialValue"`
	// RefundedAt is the timestamp when the refund completed.
	RefundedAt string `json:"refundedAt,omitempty"`
	// RequestedAt is the timestamp when the refund was requested.
	RequestedAt string `json:"requestedAt,omitempty"`
	// Motive is the refund reason, if provided.
	Motive string `json:"motive,omitempty"`
	// RequesterName is the name of the person who requested the refund.
	RequesterName string `json:"requesterName,omitempty"`
}

// SalePartyRef identifies an affiliate or producer on a [Sale].
type SalePartyRef struct {
	// ID is the party identifier.
	ID string `json:"id"`
	// Name is the party display name.
	Name string `json:"name"`
}

// SalePerson describes a recipient or buyer on a [Sale].
type SalePerson struct {
	// ID is the person identifier.
	ID string `json:"id"`
	// Name is the person's full name.
	Name string `json:"name"`
	// Email is the person's email address.
	Email string `json:"email"`
	// Document is the person's tax document (CPF/CNPJ).
	Document string `json:"document"`
	// Phone is the primary phone number.
	Phone string `json:"phone"`
	// Phone2 is an optional secondary phone number.
	Phone2 string `json:"phone2,omitempty"`
	// Phone3 is an optional tertiary phone number.
	Phone3 string `json:"phone3,omitempty"`
	// Address is the buyer address returned on detailed sale views.
	Address *SaleAddress `json:"address,omitzero"`
}

// SaleAddress describes a buyer address on a detailed [Sale].
type SaleAddress struct {
	// ZipCode is the postal code.
	ZipCode string `json:"zipCode"`
	// Street is the street name.
	Street string `json:"street"`
	// Number is the street number, if provided.
	Number string `json:"number,omitempty"`
	// Complement is the address complement, if provided.
	Complement string `json:"complement,omitempty"`
	// Neighborhood is the neighborhood or district.
	Neighborhood string `json:"neighborhood"`
	// City is the city name.
	City string `json:"city"`
	// State is the state code or name.
	State string `json:"state"`
}

// SaleCommissionParty describes an affiliate or partner entry in a detailed [Sale].
type SaleCommissionParty struct {
	// ID is the party identifier.
	ID string `json:"id"`
	// Name is the party name.
	Name string `json:"name"`
	// Email is the party email.
	Email string `json:"email"`
	// NetGain is the party's net commission amount.
	NetGain Money `json:"netGain"`
}

// SaleLineItem describes an individual item inside a detailed [Sale].
type SaleLineItem struct {
	// ID is the line item identifier.
	ID string `json:"id"`
	// ProductID is the associated product identifier.
	ProductID string `json:"productId"`
	// Description is the item description.
	Description string `json:"description"`
	// UnitValue is the unit price.
	UnitValue Money `json:"unitValue"`
	// Quantity is the purchased quantity.
	Quantity int `json:"quantity"`
	// Value is the total line item value.
	Value Money `json:"value"`
	// Discount is the optional discount applied to this item.
	Discount *Money `json:"discount,omitzero"`
	// FreightType is the shipping method for physical goods, if any.
	FreightType string `json:"freightType,omitempty"`
	// FreightDeadline is the shipping deadline description, if any.
	FreightDeadline string `json:"freightDeadline,omitempty"`
	// TrackingCode is the shipment tracking code, if any.
	TrackingCode string `json:"trackingCode,omitempty"`
}

// SaleOffer identifies the offer used in a [Sale].
type SaleOffer struct {
	// Name is the offer name, if any.
	Name string `json:"name,omitempty"`
}

// SaleUTM holds UTM marketing attribution parameters captured on a [Sale].
type SaleUTM struct {
	// Source is the utm_source parameter.
	Source string `json:"source,omitempty"`
	// Campaign is the utm_campaign parameter.
	Campaign string `json:"campaign,omitempty"`
	// Medium is the utm_medium parameter.
	Medium string `json:"medium,omitempty"`
	// Content is the utm_content parameter.
	Content string `json:"content,omitempty"`
	// Term is the utm_term parameter.
	Term string `json:"term,omitempty"`
}

// SaleOrderBump describes order bump metadata on a [Sale].
type SaleOrderBump struct {
	// Has reports whether this sale involves an order bump.
	Has bool `json:"has"`
	// IsMainSale reports whether this sale is the main checkout sale.
	IsMainSale bool `json:"isMainSale"`
	// MainSaleID is the main sale identifier when this sale is a bump item.
	MainSaleID int64 `json:"mainSaleId,omitempty"`
}

// Sale is the central MyEduzz sale type used by both ListSales and GetSale.
type Sale struct {
	// ID is the sale identifier.
	ID string `json:"id"`
	// ContractID is the subscription contract identifier, if applicable.
	ContractID string `json:"contractId,omitempty"`
	// Status is the current sale status.
	Status SaleStatus `json:"status"`
	// GrossGain is the producer gross gain.
	GrossGain Money `json:"grossGain"`
	// NetGain is the producer net gain.
	NetGain Money `json:"netGain"`
	// PartnersGain is the total partners gain.
	PartnersGain Money `json:"partnersGain"`
	// AffiliatesGain is the total affiliates gain.
	AffiliatesGain Money `json:"affiliatesGain"`
	// Fee is the platform fee, if present.
	Fee *Money `json:"fee,omitzero"`
	// Total is the total amount charged to the buyer.
	Total Money `json:"total"`
	// TotalInterest is the installment interest amount.
	TotalInterest Money `json:"totalInterest"`
	// Installments is the number of payment installments.
	Installments int `json:"installments"`
	// AlumyFee is the Alumy fee, if present.
	AlumyFee *Money `json:"alumyFee,omitzero"`
	// InstallmentSettlementFee is the installment settlement fee, if present.
	InstallmentSettlementFee *Money `json:"installmentSettlementFee,omitzero"`
	// Others holds other miscellaneous monetary amounts.
	Others Money `json:"others"`
	// Currency is the sale currency code.
	Currency string `json:"currency"`
	// Locale is the buyer locale.
	Locale string `json:"locale"`
	// DueDate is the invoice due timestamp.
	DueDate string `json:"dueDate"`
	// PaidAt is the payment confirmation timestamp, if paid.
	PaidAt string `json:"paidAt,omitempty"`
	// CreditDate is the date funds become available, if applicable.
	CreditDate string `json:"creditDate,omitempty"`
	// IsInfiniteFunnel reports whether the sale came from an infinite funnel.
	IsInfiniteFunnel bool `json:"isInfiniteFunnel"`
	// RecoveringStatus is the recovery workflow status ("inactive", "active", "canceled").
	RecoveringStatus string `json:"recoveringStatus"`
	// Tracker is the primary custom tracker parameter.
	Tracker string `json:"tracker,omitempty"`
	// Tracker2 is the second custom tracker parameter.
	Tracker2 string `json:"tracker2,omitempty"`
	// Tracker3 is the third custom tracker parameter.
	Tracker3 string `json:"tracker3,omitempty"`
	// CreatedAt is the sale creation timestamp.
	CreatedAt string `json:"createdAt"`
	// UpdatedAt is the sale last-update timestamp.
	UpdatedAt string `json:"updatedAt"`
	// Payment contains payment method details.
	Payment SalePayment `json:"payment"`
	// Product describes the purchased product.
	Product SaleProduct `json:"product"`
	// Refund holds refund details when refunded.
	Refund *SaleRefund `json:"refund,omitzero"`
	// Affiliate is the primary affiliate reference, if any.
	Affiliate *SalePartyRef `json:"affiliate,omitzero"`
	// Recipient describes the order recipient.
	Recipient SalePerson `json:"recipient"`
	// Buyer describes the buyer.
	Buyer SalePerson `json:"buyer"`
	// Producer identifies the product producer.
	Producer SalePartyRef `json:"producer"`
	// Affiliates lists all affiliates sharing commission (returned by GetSale).
	Affiliates []SaleCommissionParty `json:"affiliates,omitempty"`
	// Partners lists all co-producers sharing commission (returned by GetSale).
	Partners []SaleCommissionParty `json:"partners,omitempty"`
	// Items lists individual line items (returned by GetSale).
	Items []SaleLineItem `json:"items,omitempty"`
	// Offer holds offer metadata.
	Offer SaleOffer `json:"offer"`
	// UTM holds marketing attribution parameters.
	UTM *SaleUTM `json:"utm,omitzero"`
	// OrderBump holds order bump relationship flags.
	OrderBump SaleOrderBump `json:"orderBump"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListSalesOptions filters GET /myeduzz/v1/sales. StartDate and EndDate are
// always formatted in UTC with a "Z" suffix.
type ListSalesOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// StartDate is the required inclusive start of the date range (formatted in UTC Z).
	StartDate time.Time
	// EndDate is the required inclusive end of the date range (formatted in UTC Z).
	EndDate time.Time
	// ReferenceDate selects which timestamp StartDate/EndDate filter ("dueDate", "paidAt", "createdAt", "updatedAt").
	ReferenceDate string
	// ContractID filters by subscription contract ID.
	ContractID int64
	// Status filters by sale status.
	Status SaleStatus
	// ProductID filters by product ID.
	ProductID int64
	// AffiliateID filters by affiliate ID.
	AffiliateID int64
	// BuyerEmail filters by buyer email.
	BuyerEmail string
	// BuyerDocument filters by buyer tax document.
	BuyerDocument string
}

// toQuery encodes opts into URL query parameters.
func (o ListSalesOptions) toQuery() url.Values {
	q := url.Values{}
	o.applyToQuery(q)
	if !o.StartDate.IsZero() {
		q.Set("startDate", FormatUTC(o.StartDate))
	}
	if !o.EndDate.IsZero() {
		q.Set("endDate", FormatUTC(o.EndDate))
	}
	if o.ReferenceDate != "" {
		q.Set("referenceDate", o.ReferenceDate)
	}
	if o.ContractID > 0 {
		q.Set("contractId", strconv.FormatInt(o.ContractID, 10))
	}
	if o.Status != "" {
		q.Set("status", string(o.Status))
	}
	if o.ProductID > 0 {
		q.Set("productId", strconv.FormatInt(o.ProductID, 10))
	}
	if o.AffiliateID > 0 {
		q.Set("affiliateId", strconv.FormatInt(o.AffiliateID, 10))
	}
	if o.BuyerEmail != "" {
		q.Set("buyerEmail", o.BuyerEmail)
	}
	if o.BuyerDocument != "" {
		q.Set("buyerDocument", o.BuyerDocument)
	}
	return q
}

// ListSales returns a paginated page of sales (GET /myeduzz/v1/sales).
func (s *MyEduzzService) ListSales(ctx context.Context, opts ListSalesOptions) (Page[Sale], *Response, error) {
	var out Page[Sale]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"myeduzz", "v1", "sales"},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return Page[Sale]{}, resp, err
	}
	return out, resp, nil
}

// SalesIter returns an iterator over all sales matching opts across pages.
func (s *MyEduzzService) SalesIter(ctx context.Context, opts ListSalesOptions) iter.Seq2[Sale, error] {
	return paginate(ctx, opts.PageOptions, func(ctx context.Context, po PageOptions) (Page[Sale], error) {
		cur := opts
		cur.PageOptions = po
		page, _, err := s.ListSales(ctx, cur)
		return page, err
	})
}

// GetSale returns the full details of a single sale (GET /myeduzz/v1/sales/{id}).
func (s *MyEduzzService) GetSale(ctx context.Context, id string) (Sale, *Response, error) {
	if err := validatePathSegment(id); err != nil {
		return Sale{}, nil, err
	}
	var out Sale
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"myeduzz", "v1", "sales", id},
	}, &out)
	if err != nil {
		return Sale{}, resp, err
	}
	return out, resp, nil
}

// SalesSummaryOptions filters GET /myeduzz/v1/sales/summary.
type SalesSummaryOptions struct {
	// StartDate is the required inclusive start timestamp (formatted in UTC Z).
	StartDate time.Time
	// EndDate is the required inclusive end timestamp (formatted in UTC Z).
	EndDate time.Time
	// ContractID filters by subscription contract ID.
	ContractID int64
	// ProductID filters by product ID.
	ProductID int64
	// AffiliateID filters by affiliate ID.
	AffiliateID int64
	// Status filters by sale status.
	Status SaleStatus
}

// toQuery encodes opts into URL query parameters.
func (o SalesSummaryOptions) toQuery() url.Values {
	q := url.Values{}
	if !o.StartDate.IsZero() {
		q.Set("startDate", FormatUTC(o.StartDate))
	}
	if !o.EndDate.IsZero() {
		q.Set("endDate", FormatUTC(o.EndDate))
	}
	if o.ContractID > 0 {
		q.Set("contractId", strconv.FormatInt(o.ContractID, 10))
	}
	if o.ProductID > 0 {
		q.Set("productId", strconv.FormatInt(o.ProductID, 10))
	}
	if o.AffiliateID > 0 {
		q.Set("affiliateId", strconv.FormatInt(o.AffiliateID, 10))
	}
	if o.Status != "" {
		q.Set("status", string(o.Status))
	}
	return q
}

// SalesSummary represents aggregated monetary totals returned by
// GET /myeduzz/v1/sales/summary.
type SalesSummary struct {
	// Discount is the total discount amount.
	Discount Money `json:"discount"`
	// GrossGain is the total gross gain.
	GrossGain Money `json:"grossGain"`
	// NetGain is the total net gain.
	NetGain Money `json:"netGain"`
	// PartnersGain is the total partners gain.
	PartnersGain Money `json:"partnersGain"`
	// AffiliatesGain is the total affiliates gain.
	AffiliatesGain Money `json:"affiliatesGain"`
	// Fee is the total platform fee.
	Fee Money `json:"fee"`
	// InstallmentSettlementFee is the total installment settlement fee.
	InstallmentSettlementFee Money `json:"installmentSettlementFee"`
	// Others holds other miscellaneous monetary totals.
	Others Money `json:"others"`
	// Total is the gross total amount across matching sales.
	Total Money `json:"total"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// SalesSummary returns aggregated sales totals for the given period
// (GET /myeduzz/v1/sales/summary).
func (s *MyEduzzService) SalesSummary(ctx context.Context, opts SalesSummaryOptions) (SalesSummary, *Response, error) {
	var out SalesSummary
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"myeduzz", "v1", "sales", "summary"},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return SalesSummary{}, resp, err
	}
	return out, resp, nil
}

// ChargebackDetail holds chargeback timestamps and status on a [ChargebackItem].
type ChargebackDetail struct {
	// RequestedAt is when the chargeback was opened.
	RequestedAt string `json:"requestedAt"`
	// LimitDate is the deadline to submit dispute documents.
	LimitDate string `json:"limitDate,omitempty"`
	// DocumentsUploadedAt is when dispute documents were uploaded.
	DocumentsUploadedAt string `json:"documentsUploadedAt,omitempty"`
	// Status is the current chargeback status.
	Status ChargebackStatus `json:"status"`
}

// ChargebackItem represents one chargeback returned by
// GET /myeduzz/v1/sales/chargebacks.
type ChargebackItem struct {
	// ID is the sale identifier associated with the chargeback.
	ID string `json:"id"`
	// Total is the disputed sale total.
	Total Money `json:"total"`
	// Chargeback holds dispute lifecycle metadata.
	Chargeback ChargebackDetail `json:"chargeback"`
	// Affiliate is the optional affiliate reference.
	Affiliate *SalePartyRef `json:"affiliate,omitzero"`
	// Product describes the disputed product.
	Product SaleProduct `json:"product"`
	// Buyer describes the buyer who initiated the chargeback.
	Buyer SalePerson `json:"buyer"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListChargebacksOptions filters GET /myeduzz/v1/sales/chargebacks.
type ListChargebacksOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// StartDate is the required inclusive start timestamp (formatted in UTC Z).
	StartDate time.Time
	// EndDate is the required inclusive end timestamp (formatted in UTC Z).
	EndDate time.Time
	// ID filters by sale ID.
	ID int64
	// ChargebackStatus filters by chargeback status.
	ChargebackStatus ChargebackStatus
	// BuyerEmail filters by buyer email.
	BuyerEmail string
}

// toQuery encodes opts into URL query parameters.
func (o ListChargebacksOptions) toQuery() url.Values {
	q := url.Values{}
	o.applyToQuery(q)
	if !o.StartDate.IsZero() {
		q.Set("startDate", FormatUTC(o.StartDate))
	}
	if !o.EndDate.IsZero() {
		q.Set("endDate", FormatUTC(o.EndDate))
	}
	if o.ID > 0 {
		q.Set("id", strconv.FormatInt(o.ID, 10))
	}
	if o.ChargebackStatus != "" {
		q.Set("chargebackStatus", string(o.ChargebackStatus))
	}
	if o.BuyerEmail != "" {
		q.Set("buyerEmail", o.BuyerEmail)
	}
	return q
}

// ListChargebacks returns a paginated page of chargebacks
// (GET /myeduzz/v1/sales/chargebacks).
func (s *MyEduzzService) ListChargebacks(ctx context.Context, opts ListChargebacksOptions) (Page[ChargebackItem], *Response, error) {
	var out Page[ChargebackItem]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"myeduzz", "v1", "sales", "chargebacks"},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return Page[ChargebackItem]{}, resp, err
	}
	return out, resp, nil
}

// ChargebacksIter returns an iterator over all chargebacks matching opts across pages.
func (s *MyEduzzService) ChargebacksIter(ctx context.Context, opts ListChargebacksOptions) iter.Seq2[ChargebackItem, error] {
	return paginate(ctx, opts.PageOptions, func(ctx context.Context, po PageOptions) (Page[ChargebackItem], error) {
		cur := opts
		cur.PageOptions = po
		page, _, err := s.ListChargebacks(ctx, cur)
		return page, err
	})
}
