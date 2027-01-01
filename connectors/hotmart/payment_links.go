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

// PaymentLinksService provides operations on Hotmart payment links, additional
// offers/plans, and token-based charges.
type PaymentLinksService struct {
	// client is the parent Hotmart API client.
	client *Client
}

// PaymentLink represents a Hotmart payment link.
type PaymentLink struct {
	// UCode is the unique payment link identifier.
	UCode string `json:"ucode"`
	// Name is the payment link name.
	Name string `json:"name"`
	// Description is the payment link description.
	Description string `json:"description"`
	// Status is the payment link status.
	Status string `json:"status"`
	// URL is the public checkout URL.
	URL string `json:"url"`
	// ProductID is the associated product ID.
	ProductID int64 `json:"product_id"`
	// Price is the payment link price.
	Price Money `json:"price"`
	// CreationDate is when the payment link was created (Unix ms).
	CreationDate EpochMillis `json:"creation_date"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [PaymentLink] fields and preserves unknown JSON keys in Extra.
func (p *PaymentLink) UnmarshalJSON(data []byte) error {
	type alias PaymentLink
	return unmarshalWithExtra(data, (*alias)(p), &p.Extra)
}

// MarshalJSON encodes known [PaymentLink] fields merged with unknown fields preserved in Extra.
func (p PaymentLink) MarshalJSON() ([]byte, error) {
	type alias PaymentLink
	return marshalWithExtra(alias(p), p.Extra)
}

// PaymentLinksListOptions configures filters for [PaymentLinksService.List]
// and [PaymentLinksService.All].
type PaymentLinksListOptions struct {
	// ListOptions configures max_results, page_token, and select.
	ListOptions
	// ProductID filters by numeric product ID.
	ProductID int64
	// Status filters by payment link status.
	Status string
}

// toQuery converts opts into URL query parameters.
func (o PaymentLinksListOptions) toQuery() url.Values {
	q := url.Values{}
	o.applyToQuery(q)
	if o.ProductID > 0 {
		q.Set("product_id", strconv.FormatInt(o.ProductID, 10))
	}
	setOptionalString(q, "status", o.Status)
	return q
}

// List retrieves a page of payment links via GET /payments/api/v1/link.
func (s *PaymentLinksService) List(ctx context.Context, opts PaymentLinksListOptions) (Page[PaymentLink], *Response, error) {
	var page Page[PaymentLink]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments", "api", "v1", "link"},
		query:        opts.toQuery(),
	}, &page)
	if err != nil {
		return Page[PaymentLink]{}, resp, err
	}
	return page, resp, nil
}

// All iterates over all pages of payment links.
func (s *PaymentLinksService) All(ctx context.Context, opts PaymentLinksListOptions) iter.Seq2[PaymentLink, error] {
	return paginate(ctx, opts.PageToken, func(ctx context.Context, token string) (Page[PaymentLink], error) {
		cur := opts
		cur.PageToken = token
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// CreatePaymentLinkRequest configures [PaymentLinksService.Create].
type CreatePaymentLinkRequest struct {
	// Name is the payment link display name.
	Name string `json:"name"`
	// Description is an optional description.
	Description string `json:"description,omitempty"`
	// Price is the payment link monetary price.
	Price Money `json:"price"`
	// PaymentTypes lists allowed payment types (for example, CREDIT_CARD, PIX).
	PaymentTypes []PaymentType `json:"payment_types,omitempty"`
	// MaxInstallments is the maximum number of credit card installments.
	MaxInstallments *int `json:"max_installments,omitempty"`
}

// Create creates a new payment link via POST /payments/api/v1/link.
//
// WARNING: This operation creates a financial checkout link. It never retries
// automatically after failure and never follows HTTP redirects.
func (s *PaymentLinksService) Create(ctx context.Context, req CreatePaymentLinkRequest) (PaymentLink, *Response, error) {
	if err := requireNonEmpty("name", req.Name); err != nil {
		return PaymentLink{}, nil, err
	}
	if req.Price.Value.IsZero() {
		return PaymentLink{}, nil, errors.New("hotmart: price.value is required")
	}
	var out PaymentLink
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"payments", "api", "v1", "link"},
		body:         req,
	}, &out)
	if err != nil {
		return PaymentLink{}, resp, err
	}
	return out, resp, nil
}

// CreatePaymentLinkOfferRequest configures [PaymentLinksService.CreateOffer].
type CreatePaymentLinkOfferRequest struct {
	// Name is the offer display name.
	Name string `json:"name"`
	// Description is an optional offer description.
	Description string `json:"description,omitempty"`
	// Price is the offer price.
	Price Money `json:"price"`
	// PaymentTypes lists allowed payment types.
	PaymentTypes []PaymentType `json:"payment_types,omitempty"`
}

// PaymentLinkOfferResponse represents the created additional offer.
type PaymentLinkOfferResponse struct {
	// OfferCode is the generated offer code.
	OfferCode string `json:"offer_code"`
	// Name is the offer name.
	Name string `json:"name"`
	// URL is the checkout URL for the offer.
	URL string `json:"url"`
	// Price is the offer price.
	Price Money `json:"price"`
}

// CreateOffer creates an additional offer on paymentLinkUCode via
// POST /payments/api/v1/link/{payment_link_ucode}/offer.
//
// WARNING: This operation creates a billable offer. It never retries
// automatically after failure and never follows HTTP redirects.
func (s *PaymentLinksService) CreateOffer(ctx context.Context, paymentLinkUCode string, req CreatePaymentLinkOfferRequest) (PaymentLinkOfferResponse, *Response, error) {
	if err := validatePathSegment(paymentLinkUCode); err != nil {
		return PaymentLinkOfferResponse{}, nil, err
	}
	if err := requireNonEmpty("name", req.Name); err != nil {
		return PaymentLinkOfferResponse{}, nil, err
	}
	if req.Price.Value.IsZero() {
		return PaymentLinkOfferResponse{}, nil, errors.New("hotmart: price.value is required")
	}
	var out PaymentLinkOfferResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"payments", "api", "v1", "link", paymentLinkUCode, "offer"},
		body:         req,
	}, &out)
	if err != nil {
		return PaymentLinkOfferResponse{}, resp, err
	}
	return out, resp, nil
}

// CreatePaymentLinkPlanRequest configures [PaymentLinksService.CreatePlan].
type CreatePaymentLinkPlanRequest struct {
	// Name is the subscription plan name.
	Name string `json:"name"`
	// Description is an optional plan description.
	Description string `json:"description,omitempty"`
	// Periodicity is the billing periodicity (for example, MONTHLY, YEARLY).
	Periodicity string `json:"periodicity"`
	// Price is the recurring price.
	Price Money `json:"price"`
	// MaxChargeCycles is the optional maximum number of charge cycles.
	MaxChargeCycles *int `json:"max_charge_cycles,omitempty"`
	// TrialPeriod is the optional trial duration in days.
	TrialPeriod *int `json:"trial_period,omitempty"`
}

// PaymentLinkPlanResponse represents the created additional subscription plan.
type PaymentLinkPlanResponse struct {
	// PlanCode is the generated plan code.
	PlanCode string `json:"plan_code"`
	// Name is the plan name.
	Name string `json:"name"`
	// URL is the checkout URL for the plan.
	URL string `json:"url"`
	// Periodicity is the billing periodicity.
	Periodicity string `json:"periodicity"`
	// Price is the plan price.
	Price Money `json:"price"`
}

// CreatePlan creates an additional subscription plan on paymentLinkUCode via
// POST /payments/api/v1/link/{payment_link_ucode}/plan.
//
// WARNING: This operation creates a recurring billing plan. It never retries
// automatically after failure and never follows HTTP redirects.
func (s *PaymentLinksService) CreatePlan(ctx context.Context, paymentLinkUCode string, req CreatePaymentLinkPlanRequest) (PaymentLinkPlanResponse, *Response, error) {
	if err := validatePathSegment(paymentLinkUCode); err != nil {
		return PaymentLinkPlanResponse{}, nil, err
	}
	if err := requireNonEmpty("name", req.Name); err != nil {
		return PaymentLinkPlanResponse{}, nil, err
	}
	if err := requireNonEmpty("periodicity", req.Periodicity); err != nil {
		return PaymentLinkPlanResponse{}, nil, err
	}
	if req.Price.Value.IsZero() {
		return PaymentLinkPlanResponse{}, nil, errors.New("hotmart: price.value is required")
	}
	var out PaymentLinkPlanResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"payments", "api", "v1", "link", paymentLinkUCode, "plan"},
		body:         req,
	}, &out)
	if err != nil {
		return PaymentLinkPlanResponse{}, resp, err
	}
	return out, resp, nil
}

// ChargeByValueRequest configures [PaymentLinksService.ChargeByValue].
// PaymentToken is wrapped in [Secret] so printing, logging, or marshaling the
// struct never exposes the payment authorization token.
type ChargeByValueRequest struct {
	// PaymentToken is the tokenized customer payment instrument wrapped in [Secret].
	PaymentToken Secret `json:"-"`
	// ProductID is the numeric product ID.
	ProductID int64 `json:"product_id"`
	// Price is the exact monetary amount to charge.
	Price Money `json:"price"`
	// Installments is the optional installment count.
	Installments *int `json:"installments,omitempty"`
	// BuyerEmail is the optional buyer email address.
	BuyerEmail string `json:"buyer_email,omitempty"`
}

// chargeByValueWire is the internal wire struct used to marshal
// [ChargeByValueRequest] without exposing [Secret] in normal serialization.
type chargeByValueWire struct {
	// PaymentToken is the revealed payment token for the outgoing request body.
	PaymentToken string `json:"payment_token"`
	// ProductID is the numeric product ID.
	ProductID int64 `json:"product_id"`
	// Price is the exact monetary amount to charge.
	Price Money `json:"price"`
	// Installments is the optional installment count.
	Installments *int `json:"installments,omitempty"`
	// BuyerEmail is the optional buyer email address.
	BuyerEmail string `json:"buyer_email,omitempty"`
}

// ChargeByOfferRequest configures [PaymentLinksService.ChargeByOffer].
// PaymentToken is wrapped in [Secret] so printing, logging, or marshaling the
// struct never exposes the payment authorization token.
type ChargeByOfferRequest struct {
	// PaymentToken is the tokenized customer payment instrument wrapped in [Secret].
	PaymentToken Secret `json:"-"`
	// OfferCode is the offer code to charge.
	OfferCode string `json:"offer_code"`
	// Installments is the optional installment count.
	Installments *int `json:"installments,omitempty"`
	// BuyerEmail is the optional buyer email address.
	BuyerEmail string `json:"buyer_email,omitempty"`
}

// chargeByOfferWire is the internal wire struct used to marshal
// [ChargeByOfferRequest] without exposing [Secret] in normal serialization.
type chargeByOfferWire struct {
	// PaymentToken is the revealed payment token for the outgoing request body.
	PaymentToken string `json:"payment_token"`
	// OfferCode is the offer code to charge.
	OfferCode string `json:"offer_code"`
	// Installments is the optional installment count.
	Installments *int `json:"installments,omitempty"`
	// BuyerEmail is the optional buyer email address.
	BuyerEmail string `json:"buyer_email,omitempty"`
}

// TokenChargeResponse represents the result of a token-based charge.
type TokenChargeResponse struct {
	// Transaction is the resulting Hotmart transaction code.
	Transaction string `json:"transaction"`
	// Status is the transaction status.
	Status TransactionStatus `json:"status"`
	// Price is the charged monetary amount.
	Price Money `json:"price"`
}

// ChargeByValue charges a customer by value using a payment token via
// POST /payments/api/v1/link/token/charge/value.
//
// WARNING: This operation moves money and charges the customer immediately. It
// never retries automatically after failure and never follows HTTP redirects.
func (s *PaymentLinksService) ChargeByValue(ctx context.Context, req ChargeByValueRequest) (TokenChargeResponse, *Response, error) {
	if req.PaymentToken.IsZero() {
		return TokenChargeResponse{}, nil, errors.New("hotmart: payment_token is required")
	}
	if req.ProductID <= 0 {
		return TokenChargeResponse{}, nil, errors.New("hotmart: product_id must be positive")
	}
	if req.Price.Value.IsZero() {
		return TokenChargeResponse{}, nil, errors.New("hotmart: price.value is required")
	}
	tok := req.PaymentToken.Reveal()
	wire := chargeByValueWire{
		PaymentToken: tok,
		ProductID:    req.ProductID,
		Price:        req.Price,
		Installments: req.Installments,
		BuyerEmail:   req.BuyerEmail,
	}
	var out TokenChargeResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"payments", "api", "v1", "link", "token", "charge", "value"},
		body:          wire,
		redactSecrets: []string{tok},
	}, &out)
	if err != nil {
		return TokenChargeResponse{}, resp, err
	}
	return out, resp, nil
}

// ChargeByOffer charges a customer by offer code using a payment token via
// POST /payments/api/v1/link/token/charge/offer.
//
// WARNING: This operation moves money and charges the customer immediately. It
// never retries automatically after failure and never follows HTTP redirects.
func (s *PaymentLinksService) ChargeByOffer(ctx context.Context, req ChargeByOfferRequest) (TokenChargeResponse, *Response, error) {
	if req.PaymentToken.IsZero() {
		return TokenChargeResponse{}, nil, errors.New("hotmart: payment_token is required")
	}
	if err := requireNonEmpty("offer_code", req.OfferCode); err != nil {
		return TokenChargeResponse{}, nil, err
	}
	tok := req.PaymentToken.Reveal()
	wire := chargeByOfferWire{
		PaymentToken: tok,
		OfferCode:    req.OfferCode,
		Installments: req.Installments,
		BuyerEmail:   req.BuyerEmail,
	}
	var out TokenChargeResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"payments", "api", "v1", "link", "token", "charge", "offer"},
		body:          wire,
		redactSecrets: []string{tok},
	}, &out)
	if err != nil {
		return TokenChargeResponse{}, resp, err
	}
	return out, resp, nil
}
