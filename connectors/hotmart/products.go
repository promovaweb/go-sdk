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

// ProductStatus represents a Hotmart product status. Unknown values are
// preserved as-is.
type ProductStatus string

// Common Hotmart product statuses.
const (
	// ProductStatusActive indicates an active product.
	ProductStatusActive ProductStatus = "ACTIVE"
	// ProductStatusDraft indicates a draft product.
	ProductStatusDraft ProductStatus = "DRAFT"
	// ProductStatusChangesPendingOnProduct indicates pending review changes.
	ProductStatusChangesPendingOnProduct ProductStatus = "CHANGES_PENDING_ON_PRODUCT"
	// ProductStatusDeleted indicates a deleted product.
	ProductStatusDeleted ProductStatus = "DELETED"
	// ProductStatusInReview indicates a product under review.
	ProductStatusInReview ProductStatus = "IN_REVIEW"
	// ProductStatusNotApproved indicates a rejected product.
	ProductStatusNotApproved ProductStatus = "NOT_APPROVED"
	// ProductStatusPaused indicates a paused product.
	ProductStatusPaused ProductStatus = "PAUSED"
)

// ProductsService provides operations on Hotmart products, offers, plans, and
// transactional email configuration.
type ProductsService struct {
	// client is the parent Hotmart API client.
	client *Client
}

// Product represents a Hotmart product.
type Product struct {
	// ID is the numeric product ID.
	ID int64 `json:"id"`
	// Name is the product name.
	Name string `json:"name"`
	// UCode is the unique product UCode.
	UCode string `json:"ucode"`
	// Status is the product status.
	Status ProductStatus `json:"status"`
	// CreatedAt is when the product was created (Unix ms).
	CreatedAt EpochMillis `json:"created_at"`
	// Format is the product format (for example, EBOOK, ONLINE_COURSE).
	Format string `json:"format"`
	// IsSubscription reports whether the product is a subscription.
	IsSubscription bool `json:"is_subscription"`
	// WarrantyPeriod is the warranty period in days.
	WarrantyPeriod int `json:"warranty_period"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [Product] fields and preserves unknown JSON keys in Extra.
func (p *Product) UnmarshalJSON(data []byte) error {
	type alias Product
	return unmarshalWithExtra(data, (*alias)(p), &p.Extra)
}

// MarshalJSON encodes known [Product] fields merged with unknown fields preserved in Extra.
func (p Product) MarshalJSON() ([]byte, error) {
	type alias Product
	return marshalWithExtra(alias(p), p.Extra)
}

// ProductsListOptions configures filters for [ProductsService.List] and
// [ProductsService.All].
type ProductsListOptions struct {
	// ListOptions configures max_results, page_token, and select.
	ListOptions
	// ID filters by numeric product ID.
	ID int64
	// Status filters by product status.
	Status ProductStatus
	// Format filters by product format.
	Format string
}

// toQuery converts opts into URL query parameters.
func (o ProductsListOptions) toQuery() url.Values {
	q := url.Values{}
	o.applyToQuery(q)
	if o.ID > 0 {
		q.Set("id", strconv.FormatInt(o.ID, 10))
	}
	setOptionalString(q, "status", string(o.Status))
	setOptionalString(q, "format", o.Format)
	return q
}

// List retrieves a page of products via GET /products/api/v1/products.
func (s *ProductsService) List(ctx context.Context, opts ProductsListOptions) (Page[Product], *Response, error) {
	var page Page[Product]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"products", "api", "v1", "products"},
		query:        opts.toQuery(),
	}, &page)
	if err != nil {
		return Page[Product]{}, resp, err
	}
	return page, resp, nil
}

// All iterates over all pages of products.
func (s *ProductsService) All(ctx context.Context, opts ProductsListOptions) iter.Seq2[Product, error] {
	return paginate(ctx, opts.PageToken, func(ctx context.Context, token string) (Page[Product], error) {
		cur := opts
		cur.PageToken = token
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// ProductOffer represents an offer belonging to a product.
type ProductOffer struct {
	// Code is the offer code.
	Code string `json:"code"`
	// Name is the offer name.
	Name string `json:"name"`
	// Description is the offer description.
	Description string `json:"description"`
	// PaymentMode is the offer payment mode.
	PaymentMode string `json:"payment_mode"`
	// Price is the offer price.
	Price Money `json:"price"`
	// IsMainOffer reports whether this is the product's main offer.
	IsMainOffer bool `json:"is_main_offer"`
	// IsCurrencyConversionEnabled reports whether currency conversion is enabled.
	IsCurrencyConversionEnabled bool `json:"is_currency_conversion_enabled"`
	// IsSmartRecoveryEnabled reports whether Smart Recovery is enabled.
	IsSmartRecoveryEnabled bool `json:"is_smart_recovery_enabled"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [ProductOffer] fields and preserves unknown JSON keys in Extra.
func (p *ProductOffer) UnmarshalJSON(data []byte) error {
	type alias ProductOffer
	return unmarshalWithExtra(data, (*alias)(p), &p.Extra)
}

// MarshalJSON encodes known [ProductOffer] fields merged with unknown fields preserved in Extra.
func (p ProductOffer) MarshalJSON() ([]byte, error) {
	type alias ProductOffer
	return marshalWithExtra(alias(p), p.Extra)
}

// Offers retrieves a page of offers for product ucode via
// GET /products/api/v1/products/{ucode}/offers.
func (s *ProductsService) Offers(ctx context.Context, ucode string, opts ListOptions) (Page[ProductOffer], *Response, error) {
	if err := validatePathSegment(ucode); err != nil {
		return Page[ProductOffer]{}, nil, err
	}
	q := url.Values{}
	opts.applyToQuery(q)
	var page Page[ProductOffer]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"products", "api", "v1", "products", ucode, "offers"},
		query:        q,
	}, &page)
	if err != nil {
		return Page[ProductOffer]{}, resp, err
	}
	return page, resp, nil
}

// ProductPlan represents a subscription plan belonging to a product.
type ProductPlan struct {
	// Code is the plan code.
	Code string `json:"code"`
	// Name is the plan name.
	Name string `json:"name"`
	// Description is the plan description.
	Description string `json:"description"`
	// PaymentMode is the payment mode.
	PaymentMode string `json:"payment_mode"`
	// Periodicity is the billing periodicity.
	Periodicity string `json:"periodicity"`
	// MaxChargeCycles is the maximum number of charge cycles.
	MaxChargeCycles int `json:"max_charge_cycles"`
	// TrialPeriod is the trial period in days.
	TrialPeriod int `json:"trial_period"`
	// Price is the plan price.
	Price Money `json:"price"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [ProductPlan] fields and preserves unknown JSON keys in Extra.
func (p *ProductPlan) UnmarshalJSON(data []byte) error {
	type alias ProductPlan
	return unmarshalWithExtra(data, (*alias)(p), &p.Extra)
}

// MarshalJSON encodes known [ProductPlan] fields merged with unknown fields preserved in Extra.
func (p ProductPlan) MarshalJSON() ([]byte, error) {
	type alias ProductPlan
	return marshalWithExtra(alias(p), p.Extra)
}

// Plans retrieves a page of subscription plans for product ucode via
// GET /products/api/v1/products/{ucode}/plans.
func (s *ProductsService) Plans(ctx context.Context, ucode string, opts ListOptions) (Page[ProductPlan], *Response, error) {
	if err := validatePathSegment(ucode); err != nil {
		return Page[ProductPlan]{}, nil, err
	}
	q := url.Values{}
	opts.applyToQuery(q)
	var page Page[ProductPlan]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"products", "api", "v1", "products", ucode, "plans"},
		query:        q,
	}, &page)
	if err != nil {
		return Page[ProductPlan]{}, resp, err
	}
	return page, resp, nil
}

// ProductConfigurationRequest configures [ProductsService.UpdateConfiguration].
type ProductConfigurationRequest struct {
	// BlockTransactionalEmails blocks (true) or enables (false) Hotmart
	// transactional emails for the product. Required: must be non-nil.
	BlockTransactionalEmails *bool `json:"block_transactional_emails"`
}

// ProductConfigurationResponse represents the updated product email
// configuration.
type ProductConfigurationResponse struct {
	// ProductID is the numeric product ID.
	ProductID int64 `json:"product_id"`
	// BlockTransactionalEmails reports whether Hotmart transactional emails are
	// blocked for the product.
	BlockTransactionalEmails bool `json:"block_transactional_emails"`
}

// UpdateConfiguration updates transactional email settings for productID via
// PUT /products/api/v1/product/configuration/{product_id}.
//
// WARNING: This operation controls whether Hotmart sends transactional emails
// to buyers. It never retries automatically and never follows HTTP redirects.
func (s *ProductsService) UpdateConfiguration(ctx context.Context, productID int64, req ProductConfigurationRequest) (ProductConfigurationResponse, *Response, error) {
	if productID <= 0 {
		return ProductConfigurationResponse{}, nil, errors.New("hotmart: product_id must be positive")
	}
	if req.BlockTransactionalEmails == nil {
		return ProductConfigurationResponse{}, nil, errors.New("hotmart: block_transactional_emails must be set")
	}
	var out ProductConfigurationResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"products", "api", "v1", "product", "configuration", strconv.FormatInt(productID, 10)},
		body:         req,
	}, &out)
	if err != nil {
		return ProductConfigurationResponse{}, resp, err
	}
	return out, resp, nil
}
