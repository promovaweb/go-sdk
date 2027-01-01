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

// TransactionStatus represents the status of a Hotmart sale or transaction.
// Unknown values returned by the API are preserved as-is.
type TransactionStatus string

// Documented Hotmart transaction statuses. Note that Hotmart's official API
// preserves a spelling variant on [TransactionStatusUnderAnalysis] in sales
// history responses.
const (
	// TransactionStatusApproved indicates an approved transaction.
	TransactionStatusApproved TransactionStatus = "APPROVED"
	// TransactionStatusBlocked indicates a blocked transaction.
	TransactionStatusBlocked TransactionStatus = "BLOCKED"
	// TransactionStatusCancelled indicates a canceled transaction (REST spelling).
	TransactionStatusCancelled TransactionStatus = "CANCELLED"
	// TransactionStatusCanceled indicates a canceled transaction (Webhook spelling).
	TransactionStatusCanceled TransactionStatus = "CANCELED"
	// TransactionStatusChargeback indicates a chargeback transaction.
	TransactionStatusChargeback TransactionStatus = "CHARGEBACK"
	// TransactionStatusComplete indicates a completed transaction.
	TransactionStatusComplete TransactionStatus = "COMPLETE"
	// TransactionStatusExpired indicates an expired transaction.
	TransactionStatusExpired TransactionStatus = "EXPIRED"
	// TransactionStatusNoFunds indicates insufficient funds.
	TransactionStatusNoFunds TransactionStatus = "NO_FUNDS"
	// TransactionStatusOverdue indicates an overdue payment.
	TransactionStatusOverdue TransactionStatus = "OVERDUE"
	// TransactionStatusPartiallyRefunded indicates a partially refunded sale.
	TransactionStatusPartiallyRefunded TransactionStatus = "PARTIALLY_REFUNDED"
	// TransactionStatusPreOrder indicates a pre-order transaction.
	TransactionStatusPreOrder TransactionStatus = "PRE_ORDER"
	// TransactionStatusPrintedBillet indicates a printed bank slip (boleto).
	TransactionStatusPrintedBillet TransactionStatus = "PRINTED_BILLET"
	// TransactionStatusProcessingTransaction indicates a transaction being processed.
	TransactionStatusProcessingTransaction TransactionStatus = "PROCESSING_TRANSACTION"
	// TransactionStatusProtest indicates a protested payment.
	TransactionStatusProtest TransactionStatus = "PROTEST"
	// TransactionStatusRefunded indicates a refunded transaction.
	TransactionStatusRefunded TransactionStatus = "REFUNDED"
	// TransactionStatusStarted indicates a started checkout.
	TransactionStatusStarted TransactionStatus = "STARTED"
	// TransactionStatusUnderAnalysis reflects Hotmart's official REST status
	// string for transactions under review.
	TransactionStatusUnderAnalysis TransactionStatus = "UNDER_ANALISYS" //nolint:misspell // Hotmart API spelling
	// TransactionStatusWaitingPayment indicates a transaction awaiting payment.
	TransactionStatusWaitingPayment TransactionStatus = "WAITING_PAYMENT"
)

// PaymentType represents a Hotmart payment type. Unknown values are preserved.
type PaymentType string

// Common Hotmart payment types.
const (
	// PaymentTypeBillet represents a bank slip (boleto).
	PaymentTypeBillet PaymentType = "BILLET"
	// PaymentTypeCreditCard represents a credit card payment.
	PaymentTypeCreditCard PaymentType = "CREDIT_CARD"
	// PaymentTypePix represents a Brazilian Pix payment.
	PaymentTypePix PaymentType = "PIX"
	// PaymentTypePayPal represents a PayPal payment.
	PaymentTypePayPal PaymentType = "PAYPAL"
	// PaymentTypeGooglePay represents a Google Pay payment.
	PaymentTypeGooglePay PaymentType = "GOOGLE_PAY"
	// PaymentTypeApplePay represents an Apple Pay payment.
	PaymentTypeApplePay PaymentType = "APPLE_PAY"
)

// CommissionRole represents a participant's commission role in a sale.
// Unknown values are preserved.
type CommissionRole string

// Common Hotmart commission roles.
const (
	// CommissionRoleProducer represents the product creator.
	CommissionRoleProducer CommissionRole = "PRODUCER"
	// CommissionRoleCoproducer represents a co-producer.
	CommissionRoleCoproducer CommissionRole = "COPRODUCER"
	// CommissionRoleAffiliate represents an affiliate.
	CommissionRoleAffiliate CommissionRole = "AFFILIATE"
)

// SalesService provides operations on Hotmart sales, participants,
// commissions, price details, refunds, and billets.
type SalesService struct {
	// client is the parent Hotmart API client.
	client *Client
}

// SaleProductRef identifies a product inside sales and subscription payloads.
type SaleProductRef struct {
	// ID is the numeric Hotmart product ID.
	ID int64 `json:"id"`
	// Name is the product name.
	Name string `json:"name"`
}

// SaleBuyer holds buyer details inside sales payloads.
type SaleBuyer struct {
	// Name is the buyer's full name.
	Name string `json:"name"`
	// UCode is the buyer's unique Hotmart identifier.
	UCode string `json:"ucode"`
	// Email is the buyer's email address.
	Email string `json:"email"`
}

// SaleProducer holds producer or participant summary details.
type SaleProducer struct {
	// Name is the producer's name.
	Name string `json:"name"`
	// UCode is the producer's unique Hotmart identifier.
	UCode string `json:"ucode"`
}

// SalePayment describes payment method and installment information for a sale.
type SalePayment struct {
	// Method is the payment method code.
	Method string `json:"method"`
	// InstallmentsNumber is the number of installments.
	InstallmentsNumber int `json:"installments_number"`
	// Type is the payment type (for example, CREDIT_CARD, PIX, BILLET).
	Type PaymentType `json:"type"`
}

// SaleOffer identifies the offer used in a sale.
type SaleOffer struct {
	// PaymentMode is the offer payment mode.
	PaymentMode string `json:"payment_mode"`
	// Code is the offer code.
	Code string `json:"code"`
}

// SaleTracking holds UTM/SCK tracking parameters attached to a sale.
type SaleTracking struct {
	// SourceSCK is the Hotmart sck tracking parameter.
	SourceSCK string `json:"source_sck"`
	// Source is the Hotmart src tracking parameter.
	Source string `json:"source"`
	// ExternalCode is an optional external tracking code.
	ExternalCode string `json:"external_code"`
}

// PlatformFee describes Hotmart platform fees applied to a sale.
type PlatformFee struct {
	// Total is the total fee amount.
	Total Decimal `json:"total"`
	// Fixed is the fixed fee component.
	Fixed Decimal `json:"fixed"`
	// CurrencyCode is the ISO 4217 currency code.
	CurrencyCode string `json:"currency_code"`
	// Base is the base amount used to compute the fee.
	Base Decimal `json:"base"`
	// Percentage is the percentage fee rate.
	Percentage Decimal `json:"percentage"`
}

// SalePurchase contains transaction details for a sales history entry.
type SalePurchase struct {
	// Transaction is the unique Hotmart transaction code.
	Transaction string `json:"transaction"`
	// OrderDate is when the order was created (Unix ms).
	OrderDate EpochMillis `json:"order_date"`
	// ApprovedDate is when the payment was approved (Unix ms).
	ApprovedDate EpochMillis `json:"approved_date"`
	// Status is the transaction status.
	Status TransactionStatus `json:"status"`
	// RecurrencyNumber is the recurrence cycle number for subscriptions.
	RecurrencyNumber int `json:"recurrency_number"`
	// IsSubscription reports whether the purchase is part of a subscription.
	IsSubscription bool `json:"is_subscription"`
	// CommissionAs indicates the caller's role in the transaction.
	CommissionAs CommissionRole `json:"commission_as"`
	// Price is the sale price.
	Price Money `json:"price"`
	// Payment describes the payment method and installments.
	Payment SalePayment `json:"payment"`
	// Tracking holds source tracking parameters.
	Tracking SaleTracking `json:"tracking"`
	// WarrantyExpireDate is when the warranty period expires (Unix ms).
	WarrantyExpireDate EpochMillis `json:"warranty_expire_date"`
	// Offer identifies the offer associated with the purchase.
	Offer SaleOffer `json:"offer"`
	// HotmartFee describes the Hotmart platform fees.
	HotmartFee PlatformFee `json:"hotmart_fee"`
}

// SalesHistoryItem represents a single entry returned by [SalesService.History].
type SalesHistoryItem struct {
	// Product identifies the purchased product.
	Product SaleProductRef `json:"product"`
	// Buyer holds buyer details.
	Buyer SaleBuyer `json:"buyer"`
	// Producer holds producer details.
	Producer SaleProducer `json:"producer"`
	// Purchase holds transaction and payment details.
	Purchase SalePurchase `json:"purchase"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [SalesHistoryItem] fields and preserves unknown JSON keys in Extra.
func (s *SalesHistoryItem) UnmarshalJSON(data []byte) error {
	type alias SalesHistoryItem
	return unmarshalWithExtra(data, (*alias)(s), &s.Extra)
}

// MarshalJSON encodes known [SalesHistoryItem] fields merged with unknown fields preserved in Extra.
func (s SalesHistoryItem) MarshalJSON() ([]byte, error) {
	type alias SalesHistoryItem
	return marshalWithExtra(alias(s), s.Extra)
}

// SalesHistoryOptions configures filters and pagination for
// [SalesService.History] and [SalesService.AllHistory].
type SalesHistoryOptions struct {
	// ListOptions configures max_results, page_token, and select.
	ListOptions
	// ProductID filters by numeric product ID.
	ProductID int64
	// StartDate filters sales from this UTC timestamp (Unix ms).
	StartDate EpochMillis
	// EndDate filters sales up to this UTC timestamp (Unix ms).
	EndDate EpochMillis
	// SalesSource filters by src tracking parameter.
	SalesSource string
	// Transaction filters by transaction code.
	Transaction string
	// BuyerName filters by buyer name.
	BuyerName string
	// BuyerEmail filters by buyer email.
	BuyerEmail string
	// TransactionStatus filters by transaction status.
	TransactionStatus TransactionStatus
	// PaymentType filters by payment type.
	PaymentType PaymentType
	// OfferCode filters by offer code.
	OfferCode string
	// CommissionAs filters by commission role.
	CommissionAs CommissionRole
}

// toQuery converts opts into URL query parameters, rejecting unambiguous
// seconds-precision timestamps.
func (o SalesHistoryOptions) toQuery() (url.Values, error) {
	q := url.Values{}
	o.applyToQuery(q)
	if o.ProductID > 0 {
		q.Set("product_id", strconv.FormatInt(o.ProductID, 10))
	}
	if err := setFilterMillis(q, "start_date", o.StartDate); err != nil {
		return nil, err
	}
	if err := setFilterMillis(q, "end_date", o.EndDate); err != nil {
		return nil, err
	}
	setOptionalString(q, "sales_source", o.SalesSource)
	setOptionalString(q, "transaction", o.Transaction)
	setOptionalString(q, "buyer_name", o.BuyerName)
	setOptionalString(q, "buyer_email", o.BuyerEmail)
	setOptionalString(q, "transaction_status", string(o.TransactionStatus))
	setOptionalString(q, "payment_type", string(o.PaymentType))
	setOptionalString(q, "offer_code", o.OfferCode)
	setOptionalString(q, "commission_as", string(o.CommissionAs))
	return q, nil
}

// History retrieves a single page of sales history via
// GET /payments/api/v1/sales/history. Heavy queries without a narrow date
// window may receive HTTP 502 from Hotmart's 30-second database timeout.
func (s *SalesService) History(ctx context.Context, opts SalesHistoryOptions) (Page[SalesHistoryItem], *Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		return Page[SalesHistoryItem]{}, nil, err
	}
	var page Page[SalesHistoryItem]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments", "api", "v1", "sales", "history"},
		query:        q,
	}, &page)
	if err != nil {
		return Page[SalesHistoryItem]{}, resp, err
	}
	return page, resp, nil
}

// AllHistory iterates over all pages of sales history.
func (s *SalesService) AllHistory(ctx context.Context, opts SalesHistoryOptions) iter.Seq2[SalesHistoryItem, error] {
	return paginate(ctx, opts.PageToken, func(ctx context.Context, token string) (Page[SalesHistoryItem], error) {
		cur := opts
		cur.PageToken = token
		page, _, err := s.History(ctx, cur)
		return page, err
	})
}

// SalesSummaryItem represents a currency-grouped sales summary entry.
type SalesSummaryItem struct {
	// TotalItems is the count of sales in this currency group.
	TotalItems int `json:"total_items"`
	// TotalValue is the total monetary value for this currency group.
	TotalValue Money `json:"total_value"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [SalesSummaryItem] fields and preserves unknown JSON keys in Extra.
func (s *SalesSummaryItem) UnmarshalJSON(data []byte) error {
	type alias SalesSummaryItem
	return unmarshalWithExtra(data, (*alias)(s), &s.Extra)
}

// MarshalJSON encodes known [SalesSummaryItem] fields merged with unknown fields preserved in Extra.
func (s SalesSummaryItem) MarshalJSON() ([]byte, error) {
	type alias SalesSummaryItem
	return marshalWithExtra(alias(s), s.Extra)
}

// SalesSummaryOptions configures filters for [SalesService.Summary].
type SalesSummaryOptions struct {
	// ListOptions configures max_results, page_token, and select.
	ListOptions
	// ProductID filters by numeric product ID.
	ProductID int64
	// StartDate filters sales from this UTC timestamp (Unix ms).
	StartDate EpochMillis
	// EndDate filters sales up to this UTC timestamp (Unix ms).
	EndDate EpochMillis
	// SalesSource filters by src tracking parameter.
	SalesSource string
	// Transaction filters by transaction code.
	Transaction string
	// AffiliateName filters by affiliate name.
	AffiliateName string
	// PaymentType filters by payment type.
	PaymentType PaymentType
	// OfferCode filters by offer code.
	OfferCode string
	// TransactionStatus filters by transaction status.
	TransactionStatus TransactionStatus
}

// toQuery converts opts into URL query parameters.
func (o SalesSummaryOptions) toQuery() (url.Values, error) {
	q := url.Values{}
	o.applyToQuery(q)
	if o.ProductID > 0 {
		q.Set("product_id", strconv.FormatInt(o.ProductID, 10))
	}
	if err := setFilterMillis(q, "start_date", o.StartDate); err != nil {
		return nil, err
	}
	if err := setFilterMillis(q, "end_date", o.EndDate); err != nil {
		return nil, err
	}
	setOptionalString(q, "sales_source", o.SalesSource)
	setOptionalString(q, "transaction", o.Transaction)
	setOptionalString(q, "affiliate_name", o.AffiliateName)
	setOptionalString(q, "payment_type", string(o.PaymentType))
	setOptionalString(q, "offer_code", o.OfferCode)
	setOptionalString(q, "transaction_status", string(o.TransactionStatus))
	return q, nil
}

// Summary retrieves sales totals grouped by currency via
// GET /payments/api/v1/sales/summary.
func (s *SalesService) Summary(ctx context.Context, opts SalesSummaryOptions) (Page[SalesSummaryItem], *Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		return Page[SalesSummaryItem]{}, nil, err
	}
	var page Page[SalesSummaryItem]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments", "api", "v1", "sales", "summary"},
		query:        q,
	}, &page)
	if err != nil {
		return Page[SalesSummaryItem]{}, resp, err
	}
	return page, resp, nil
}

// UserDocument represents an identification document (such as CPF or CNPJ).
type UserDocument struct {
	// Value is the document number.
	Value string `json:"value"`
	// Type is the document type.
	Type string `json:"type"`
}

// UserAddress represents a postal address returned in sales participant data.
type UserAddress struct {
	// City is the city name.
	City string `json:"city"`
	// State is the state or province code.
	State string `json:"state"`
	// Country is the country name or code.
	Country string `json:"country"`
	// ZipCode is the postal code.
	ZipCode string `json:"zip_code"`
	// Address is the street address.
	Address string `json:"address"`
	// Number is the street number.
	Number string `json:"number"`
	// Complement is the address complement.
	Complement string `json:"complement"`
	// Neighborhood is the neighborhood or district.
	Neighborhood string `json:"neighborhood"`
}

// SaleUserInfo contains detailed participant profile information.
type SaleUserInfo struct {
	// UCode is the user's unique Hotmart identifier.
	UCode string `json:"ucode"`
	// Locale is the user's locale.
	Locale string `json:"locale"`
	// Name is the user's full name.
	Name string `json:"name"`
	// TradeName is the user's trade name, if applicable.
	TradeName string `json:"trade_name"`
	// Cellphone is the user's mobile phone number.
	Cellphone string `json:"cellphone"`
	// Phone is the user's landline phone number.
	Phone string `json:"phone"`
	// Email is the user's email address.
	Email string `json:"email"`
	// Documents lists the user's identification documents.
	Documents []UserDocument `json:"documents"`
	// Address holds the user's postal address.
	Address UserAddress `json:"address"`
}

// SaleParticipant associates a role with a participant user in a sale.
type SaleParticipant struct {
	// Role is the participant's role (for example, BUYER, PRODUCER, AFFILIATE).
	Role string `json:"role"`
	// User holds the participant's details.
	User SaleUserInfo `json:"user"`
}

// SalesUsersItem represents a transaction and its participants.
type SalesUsersItem struct {
	// Transaction is the Hotmart transaction code.
	Transaction string `json:"transaction"`
	// Product identifies the purchased product.
	Product SaleProductRef `json:"product"`
	// Users lists the participants involved in the sale.
	Users []SaleParticipant `json:"users"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [SalesUsersItem] fields and preserves unknown JSON keys in Extra.
func (s *SalesUsersItem) UnmarshalJSON(data []byte) error {
	type alias SalesUsersItem
	return unmarshalWithExtra(data, (*alias)(s), &s.Extra)
}

// MarshalJSON encodes known [SalesUsersItem] fields merged with unknown fields preserved in Extra.
func (s SalesUsersItem) MarshalJSON() ([]byte, error) {
	type alias SalesUsersItem
	return marshalWithExtra(alias(s), s.Extra)
}

// SalesUsersOptions configures filters for [SalesService.Users].
type SalesUsersOptions struct {
	// ListOptions configures max_results, page_token, and select.
	ListOptions
	// ProductID filters by numeric product ID.
	ProductID int64
	// StartDate filters sales from this UTC timestamp (Unix ms).
	StartDate EpochMillis
	// EndDate filters sales up to this UTC timestamp (Unix ms).
	EndDate EpochMillis
	// SalesSource filters by src tracking parameter.
	SalesSource string
	// Transaction filters by transaction code.
	Transaction string
	// BuyerEmail filters by buyer email.
	BuyerEmail string
	// BuyerName filters by buyer name.
	BuyerName string
	// CommissionAs filters by commission role.
	CommissionAs CommissionRole
	// TransactionStatus filters by transaction status.
	TransactionStatus TransactionStatus
}

// toQuery converts opts into URL query parameters.
func (o SalesUsersOptions) toQuery() (url.Values, error) {
	q := url.Values{}
	o.applyToQuery(q)
	if o.ProductID > 0 {
		q.Set("product_id", strconv.FormatInt(o.ProductID, 10))
	}
	if err := setFilterMillis(q, "start_date", o.StartDate); err != nil {
		return nil, err
	}
	if err := setFilterMillis(q, "end_date", o.EndDate); err != nil {
		return nil, err
	}
	setOptionalString(q, "sales_source", o.SalesSource)
	setOptionalString(q, "transaction", o.Transaction)
	setOptionalString(q, "buyer_email", o.BuyerEmail)
	setOptionalString(q, "buyer_name", o.BuyerName)
	setOptionalString(q, "commission_as", string(o.CommissionAs))
	setOptionalString(q, "transaction_status", string(o.TransactionStatus))
	return q, nil
}

// Users retrieves sale participants via GET /payments/api/v1/sales/users.
func (s *SalesService) Users(ctx context.Context, opts SalesUsersOptions) (Page[SalesUsersItem], *Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		return Page[SalesUsersItem]{}, nil, err
	}
	var page Page[SalesUsersItem]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments", "api", "v1", "sales", "users"},
		query:        q,
	}, &page)
	if err != nil {
		return Page[SalesUsersItem]{}, resp, err
	}
	return page, resp, nil
}

// CommissionEntry describes an individual commission split for a sale.
type CommissionEntry struct {
	// Commission is the monetary amount of the commission.
	Commission Money `json:"commission"`
	// Source is the commission source role (for example, PRODUCER, AFFILIATE).
	Source string `json:"source"`
	// User identifies the commission recipient.
	User SaleProducer `json:"user"`
}

// SalesCommissionsItem represents commissions for a single transaction.
type SalesCommissionsItem struct {
	// Transaction is the Hotmart transaction code.
	Transaction string `json:"transaction"`
	// Product identifies the purchased product.
	Product SaleProductRef `json:"product"`
	// ExchangeRateCurrencyPayout is the currency conversion rate for payout.
	ExchangeRateCurrencyPayout Decimal `json:"exchange_rate_currency_payout"`
	// Commissions lists the individual commission entries.
	Commissions []CommissionEntry `json:"commissions"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [SalesCommissionsItem] fields and preserves unknown JSON keys in Extra.
func (s *SalesCommissionsItem) UnmarshalJSON(data []byte) error {
	type alias SalesCommissionsItem
	return unmarshalWithExtra(data, (*alias)(s), &s.Extra)
}

// MarshalJSON encodes known [SalesCommissionsItem] fields merged with unknown fields preserved in Extra.
func (s SalesCommissionsItem) MarshalJSON() ([]byte, error) {
	type alias SalesCommissionsItem
	return marshalWithExtra(alias(s), s.Extra)
}

// SalesCommissionsOptions configures filters for [SalesService.Commissions].
type SalesCommissionsOptions struct {
	// ListOptions configures max_results, page_token, and select.
	ListOptions
	// ProductID filters by numeric product ID.
	ProductID int64
	// StartDate filters sales from this UTC timestamp (Unix ms).
	StartDate EpochMillis
	// EndDate filters sales up to this UTC timestamp (Unix ms).
	EndDate EpochMillis
	// Transaction filters by transaction code.
	Transaction string
	// CommissionAs filters by commission role.
	CommissionAs CommissionRole
	// TransactionStatus filters by transaction status.
	TransactionStatus TransactionStatus
}

// toQuery converts opts into URL query parameters.
func (o SalesCommissionsOptions) toQuery() (url.Values, error) {
	q := url.Values{}
	o.applyToQuery(q)
	if o.ProductID > 0 {
		q.Set("product_id", strconv.FormatInt(o.ProductID, 10))
	}
	if err := setFilterMillis(q, "start_date", o.StartDate); err != nil {
		return nil, err
	}
	if err := setFilterMillis(q, "end_date", o.EndDate); err != nil {
		return nil, err
	}
	setOptionalString(q, "transaction", o.Transaction)
	setOptionalString(q, "commission_as", string(o.CommissionAs))
	setOptionalString(q, "transaction_status", string(o.TransactionStatus))
	return q, nil
}

// Commissions retrieves sales commissions via
// GET /payments/api/v1/sales/commissions.
func (s *SalesService) Commissions(ctx context.Context, opts SalesCommissionsOptions) (Page[SalesCommissionsItem], *Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		return Page[SalesCommissionsItem]{}, nil, err
	}
	var page Page[SalesCommissionsItem]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments", "api", "v1", "sales", "commissions"},
		query:        q,
	}, &page)
	if err != nil {
		return Page[SalesCommissionsItem]{}, resp, err
	}
	return page, resp, nil
}

// SaleCouponInfo describes a discount coupon applied to a sale.
type SaleCouponInfo struct {
	// Type is the coupon discount type.
	Type string `json:"type"`
	// Code is the coupon code.
	Code string `json:"code"`
	// Value is the discount value.
	Value Decimal `json:"value"`
}

// SalesPriceDetailsItem represents the price, tax, and fee breakdown of a sale.
type SalesPriceDetailsItem struct {
	// Transaction is the Hotmart transaction code.
	Transaction string `json:"transaction"`
	// Product identifies the purchased product.
	Product SaleProductRef `json:"product"`
	// Base is the base product price.
	Base Money `json:"base"`
	// Total is the total amount charged to the buyer.
	Total Money `json:"total"`
	// VAT is the value-added tax amount.
	VAT Money `json:"vat"`
	// Fee is the platform fee amount.
	Fee Money `json:"fee"`
	// Coupon holds coupon discount details, if any.
	Coupon SaleCouponInfo `json:"coupon"`
	// RealConversionRate is the currency conversion rate applied.
	RealConversionRate Decimal `json:"real_conversion_rate"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [SalesPriceDetailsItem] fields and preserves unknown JSON keys in Extra.
func (s *SalesPriceDetailsItem) UnmarshalJSON(data []byte) error {
	type alias SalesPriceDetailsItem
	return unmarshalWithExtra(data, (*alias)(s), &s.Extra)
}

// MarshalJSON encodes known [SalesPriceDetailsItem] fields merged with unknown fields preserved in Extra.
func (s SalesPriceDetailsItem) MarshalJSON() ([]byte, error) {
	type alias SalesPriceDetailsItem
	return marshalWithExtra(alias(s), s.Extra)
}

// SalesPriceDetailsOptions configures filters for [SalesService.PriceDetails].
type SalesPriceDetailsOptions struct {
	// ListOptions configures max_results, page_token, and select.
	ListOptions
	// ProductID filters by numeric product ID.
	ProductID int64
	// StartDate filters sales from this UTC timestamp (Unix ms).
	StartDate EpochMillis
	// EndDate filters sales up to this UTC timestamp (Unix ms).
	EndDate EpochMillis
	// Transaction filters by transaction code.
	Transaction string
	// PaymentType filters by payment type.
	PaymentType PaymentType
	// TransactionStatus filters by transaction status.
	TransactionStatus TransactionStatus
}

// toQuery converts opts into URL query parameters.
func (o SalesPriceDetailsOptions) toQuery() (url.Values, error) {
	q := url.Values{}
	o.applyToQuery(q)
	if o.ProductID > 0 {
		q.Set("product_id", strconv.FormatInt(o.ProductID, 10))
	}
	if err := setFilterMillis(q, "start_date", o.StartDate); err != nil {
		return nil, err
	}
	if err := setFilterMillis(q, "end_date", o.EndDate); err != nil {
		return nil, err
	}
	setOptionalString(q, "transaction", o.Transaction)
	setOptionalString(q, "payment_type", string(o.PaymentType))
	setOptionalString(q, "transaction_status", string(o.TransactionStatus))
	return q, nil
}

// PriceDetails retrieves price, fee, and tax breakdowns via
// GET /payments/api/v1/sales/price/details.
func (s *SalesService) PriceDetails(ctx context.Context, opts SalesPriceDetailsOptions) (Page[SalesPriceDetailsItem], *Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		return Page[SalesPriceDetailsItem]{}, nil, err
	}
	var page Page[SalesPriceDetailsItem]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments", "api", "v1", "sales", "price", "details"},
		query:        q,
	}, &page)
	if err != nil {
		return Page[SalesPriceDetailsItem]{}, resp, err
	}
	return page, resp, nil
}

// RefundResponse represents the server response to [SalesService.Refund].
type RefundResponse struct {
	// Transaction is the refunded Hotmart transaction code.
	Transaction string `json:"transaction"`
	// Status is the updated transaction status.
	Status TransactionStatus `json:"status"`
}

// Refund requests a refund for transactionCode via
// PUT /payments/api/v1/sales/{transaction_code}/refund.
//
// WARNING: This operation moves money and notifies the buyer. It never retries
// automatically after failure and never follows HTTP redirects.
func (s *SalesService) Refund(ctx context.Context, transactionCode string) (RefundResponse, *Response, error) {
	if err := validatePathSegment(transactionCode); err != nil {
		return RefundResponse{}, nil, err
	}
	var out RefundResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"payments", "api", "v1", "sales", transactionCode, "refund"},
	}, &out)
	if err != nil {
		return RefundResponse{}, resp, err
	}
	return out, resp, nil
}

// GenerateBilletRequest holds optional parameters for
// [SalesService.GenerateBillet].
type GenerateBilletRequest struct {
	// DueDate is the optional new due date for the billet (Unix ms).
	DueDate *EpochMillis `json:"due_date,omitempty"`
}

// GenerateBilletResponse represents the newly generated bank slip (boleto).
type GenerateBilletResponse struct {
	// Transaction is the Hotmart transaction code.
	Transaction string `json:"transaction"`
	// BilletURL is the URL where the buyer can view or print the billet.
	BilletURL string `json:"billet_url"`
	// BilletBarcode is the numeric barcode line for payment.
	BilletBarcode string `json:"billet_barcode"`
	// DueDate is the billet due date (Unix ms).
	DueDate EpochMillis `json:"due_date"`
}

// GenerateBillet generates a new bank slip (boleto) for transaction via
// PUT /payments/api/v1/sales/{transaction}/billet.
//
// WARNING: This operation creates a financial payment instrument. It never
// retries automatically after failure and never follows HTTP redirects.
func (s *SalesService) GenerateBillet(ctx context.Context, transaction string, req GenerateBilletRequest) (GenerateBilletResponse, *Response, error) {
	if err := validatePathSegment(transaction); err != nil {
		return GenerateBilletResponse{}, nil, err
	}
	if req.DueDate != nil {
		if err := validateFilterMillis("due_date", *req.DueDate); err != nil {
			return GenerateBilletResponse{}, nil, err
		}
	}
	var out GenerateBilletResponse
	var body any
	if req.DueDate != nil {
		body = req
	}
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"payments", "api", "v1", "sales", transaction, "billet"},
		body:         body,
	}, &out)
	if err != nil {
		return GenerateBilletResponse{}, resp, err
	}
	return out, resp, nil
}

// setOptionalString adds key=val to q when val is non-empty.
func setOptionalString(q url.Values, key, val string) {
	if val != "" {
		q.Set(key, val)
	}
}

// requireNonEmpty validates that value is non-empty for required parameters.
func requireNonEmpty(field, value string) error {
	if value == "" {
		return errors.New("hotmart: " + field + " is required")
	}
	return nil
}
