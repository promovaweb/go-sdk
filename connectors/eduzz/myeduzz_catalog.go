package eduzz

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ProductPaymentMethods indicates which payment methods are enabled on a [Product].
type ProductPaymentMethods struct {
	// Bankslip reports whether bankslip (boleto) is enabled.
	Bankslip bool `json:"bankslip"`
	// Pix reports whether Pix is enabled.
	Pix bool `json:"pix"`
	// Card reports whether credit card is enabled.
	Card bool `json:"card"`
	// MultipleCards reports whether split multi-card payment is enabled.
	MultipleCards bool `json:"multipleCards"`
}

// ProductPayment describes pricing and payment configuration of a [Product].
type ProductPayment struct {
	// Type is the billing model ("oneTime", "subscription", "free", "open").
	Type string `json:"type"`
	// Price is the base product price.
	Price Money `json:"price"`
	// Methods lists enabled payment methods.
	Methods ProductPaymentMethods `json:"methods"`
}

// Product is the central MyEduzz product type returned by ListProducts and GetProduct.
type Product struct {
	// ID is the product identifier.
	ID string `json:"id"`
	// Name is the product name.
	Name string `json:"name"`
	// Description is the product description.
	Description string `json:"description"`
	// ProducerID is the owning producer identifier.
	ProducerID string `json:"producerId"`
	// Type is the product category ("digital", "physical", "service", "ticket", "ecommerce", "package", "project").
	Type string `json:"type"`
	// Status is the product status ("active" or "inactive").
	Status string `json:"status"`
	// Author is the product author name.
	Author string `json:"author"`
	// Moderation is the moderation status ("new", "approved", "pending", "refused").
	Moderation string `json:"moderation"`
	// CreatedAt is when the product was created.
	CreatedAt string `json:"createdAt"`
	// UpdatedAt is when the product was last updated.
	UpdatedAt string `json:"updatedAt"`
	// Payment holds pricing and enabled payment methods.
	Payment ProductPayment `json:"payment"`
	// ImageURL is the product cover image URL.
	ImageURL string `json:"imageUrl"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListProducts returns a paginated page of producer products
// (GET /myeduzz/v1/products).
func (s *MyEduzzService) ListProducts(ctx context.Context, opts PageOptions) (Page[Product], *Response, error) {
	q := url.Values{}
	opts.applyToQuery(q)
	var out Page[Product]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"myeduzz", "v1", "products"},
		query:        q,
	}, &out)
	if err != nil {
		return Page[Product]{}, resp, err
	}
	return out, resp, nil
}

// ProductsIter returns an iterator over all producer products across pages.
func (s *MyEduzzService) ProductsIter(ctx context.Context, opts PageOptions) iter.Seq2[Product, error] {
	return paginate(ctx, opts, func(ctx context.Context, po PageOptions) (Page[Product], error) {
		page, _, err := s.ListProducts(ctx, po)
		return page, err
	})
}

// GetProduct returns details for a single product (GET /myeduzz/v1/products/{id}).
func (s *MyEduzzService) GetProduct(ctx context.Context, id string) (Product, *Response, error) {
	if err := validatePathSegment(id); err != nil {
		return Product{}, nil, err
	}
	var out Product
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"myeduzz", "v1", "products", id},
	}, &out)
	if err != nil {
		return Product{}, resp, err
	}
	return out, resp, nil
}

// ProductOffer represents an offer for a product
// (GET /myeduzz/v1/products/{id}/offers).
type ProductOffer struct {
	// ID is the offer identifier.
	ID string `json:"id"`
	// IsDefault reports whether this is the default offer.
	IsDefault bool `json:"isDefault"`
	// Name is the offer display name.
	Name string `json:"name"`
	// IsVisibleToAffiliates reports whether affiliates can promote this offer.
	IsVisibleToAffiliates bool `json:"isVisibleToAffiliates"`
	// CheckoutURL is the checkout link for this offer.
	CheckoutURL string `json:"checkoutUrl"`
	// DefaultPrice is the default offer price.
	DefaultPrice Money `json:"defaultPrice"`
	// Prices lists prices in available currencies.
	Prices []Money `json:"prices"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListProductOffers returns the offers for a product
// (GET /myeduzz/v1/products/{id}/offers).
func (s *MyEduzzService) ListProductOffers(ctx context.Context, id string) ([]ProductOffer, *Response, error) {
	if err := validatePathSegment(id); err != nil {
		return nil, nil, err
	}
	var out []ProductOffer
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"myeduzz", "v1", "products", id, "offers"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// CampaignClickResult holds click metrics for a [ProductCampaign].
type CampaignClickResult struct {
	// Affiliate is the affiliate click conversion count.
	Affiliate int `json:"affiliate"`
	// Producer is the producer click conversion count.
	Producer int `json:"producer"`
}

// ProductCampaign represents a promotional campaign for a product
// (GET /myeduzz/v1/products/{id}/campaigns).
type ProductCampaign struct {
	// ID is the campaign identifier.
	ID string `json:"id"`
	// Key is the public campaign key.
	Key string `json:"key"`
	// Title is the campaign title.
	Title string `json:"title"`
	// URL is the campaign destination URL.
	URL string `json:"url"`
	// ResultPerClick holds click conversion stats.
	ResultPerClick CampaignClickResult `json:"resultPerClick"`
	// IsInfinityFunnel reports whether infinite funnel tracking is active.
	IsInfinityFunnel bool `json:"isInfinityFunnel"`
	// IsActive reports whether the campaign is active.
	IsActive bool `json:"isActive"`
	// CreatedAt is when the campaign was created.
	CreatedAt string `json:"createdAt"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListProductCampaigns returns the campaigns for a product
// (GET /myeduzz/v1/products/{id}/campaigns).
func (s *MyEduzzService) ListProductCampaigns(ctx context.Context, id string) ([]ProductCampaign, *Response, error) {
	if err := validatePathSegment(id); err != nil {
		return nil, nil, err
	}
	var out []ProductCampaign
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"myeduzz", "v1", "products", id, "campaigns"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// ProductPartnerCommission describes commission terms for a [ProductPartner].
type ProductPartnerCommission struct {
	// Type is the commission model ("percentage" or "value").
	Type string `json:"type"`
	// Value is the exact commission percentage or fixed amount.
	Value Decimal `json:"value"`
	// OnlyByAffiliate reports whether commission applies only to affiliate sales.
	OnlyByAffiliate bool `json:"onlyByAffiliate"`
}

// ProductPartnerPermission describes permissions granted to a [ProductPartner].
type ProductPartnerPermission struct {
	// CanManageAffiliates reports whether the partner can manage affiliates.
	CanManageAffiliates bool `json:"canManageAffiliates"`
	// CanRefund reports whether the partner can issue refunds.
	CanRefund bool `json:"canRefund"`
	// CanViewCustomerData reports whether the partner can view buyer details.
	CanViewCustomerData bool `json:"canViewCustomerData"`
}

// ProductPartner represents a co-producer/partner on a product
// (GET /myeduzz/v1/products/{id}/partners).
type ProductPartner struct {
	// ID is the partner identifier.
	ID string `json:"id"`
	// Name is the partner name.
	Name string `json:"name"`
	// Email is the partner email.
	Email string `json:"email"`
	// Commission holds commission configuration.
	Commission ProductPartnerCommission `json:"commission"`
	// Permission holds partner access flags.
	Permission ProductPartnerPermission `json:"permission"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListProductPartners returns the partners/co-producers of a product
// (GET /myeduzz/v1/products/{id}/partners).
func (s *MyEduzzService) ListProductPartners(ctx context.Context, id string) ([]ProductPartner, *Response, error) {
	if err := validatePathSegment(id); err != nil {
		return nil, nil, err
	}
	var out []ProductPartner
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"myeduzz", "v1", "products", id, "partners"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// CouponProduct describes a product eligible for a [ProductCoupon].
type CouponProduct struct {
	// ID is the product identifier.
	ID string `json:"id"`
	// Title is the product title.
	Title string `json:"title"`
	// Price is the original product price.
	Price Money `json:"price"`
	// PriceWithDiscount is the discounted product price.
	PriceWithDiscount Money `json:"priceWithDiscount"`
	// Link is the discounted checkout link.
	Link string `json:"link"`
}

// ProductCoupon represents a discount coupon returned by
// GET /myeduzz/v1/products/coupons.
type ProductCoupon struct {
	// Code is the coupon code.
	Code string `json:"code"`
	// Description is the coupon description.
	Description string `json:"description"`
	// Value is the exact discount value or percentage.
	Value Decimal `json:"value"`
	// Type is the discount kind ("value" or "percentage").
	Type string `json:"type"`
	// Quantity is the remaining coupon quantity.
	Quantity int `json:"quantity"`
	// LimitDate is the optional expiration timestamp.
	LimitDate string `json:"limitDate,omitempty"`
	// Products lists the products covered by the coupon.
	Products []CouponProduct `json:"products"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListProductCoupons returns a paginated page of product coupons
// (GET /myeduzz/v1/products/coupons).
func (s *MyEduzzService) ListProductCoupons(ctx context.Context, opts PageOptions) (Page[ProductCoupon], *Response, error) {
	q := url.Values{}
	opts.applyToQuery(q)
	var out Page[ProductCoupon]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"myeduzz", "v1", "products", "coupons"},
		query:        q,
	}, &out)
	if err != nil {
		return Page[ProductCoupon]{}, resp, err
	}
	return out, resp, nil
}

// ProductCouponsIter returns an iterator over all product coupons across pages.
func (s *MyEduzzService) ProductCouponsIter(ctx context.Context, opts PageOptions) iter.Seq2[ProductCoupon, error] {
	return paginate(ctx, opts, func(ctx context.Context, po PageOptions) (Page[ProductCoupon], error) {
		page, _, err := s.ListProductCoupons(ctx, po)
		return page, err
	})
}

// CustomerAddress represents a buyer's address returned by
// GET /myeduzz/v1/customers/{email}.
type CustomerAddress struct {
	// Street is the street name.
	Street string `json:"street,omitempty"`
	// Number is the street number.
	Number string `json:"number,omitempty"`
	// Supplement is the address complement.
	Supplement string `json:"supplement,omitempty"`
	// CEP is the postal code.
	CEP string `json:"cep,omitempty"`
	// State is the state code.
	State string `json:"state,omitempty"`
	// Country is the country name or code.
	Country string `json:"country,omitempty"`
}

// CustomerPurchaseHistory summarizes a buyer's purchase totals in ListCustomers.
type CustomerPurchaseHistory struct {
	// ProductsQuantity is the count of purchased products.
	ProductsQuantity int `json:"productsQuantity"`
	// Net is the total net purchase value.
	Net Money `json:"net"`
	// Gross is the total gross purchase value.
	Gross Money `json:"gross"`
}

// Customer is the central MyEduzz buyer type returned by ListCustomers and
// GetCustomerByEmail.
type Customer struct {
	// ID is the customer identifier.
	ID string `json:"id"`
	// Name is the customer's full name.
	Name string `json:"name"`
	// Email is the customer's email address.
	Email string `json:"email"`
	// Phone is the customer's structured phone number.
	Phone MyEduzzPhone `json:"phone"`
	// Address holds the customer's address (returned by GetCustomerByEmail).
	Address *CustomerAddress `json:"address,omitzero"`
	// PurchaseHistoryOverview holds purchase summary totals (returned by ListCustomers).
	PurchaseHistoryOverview *CustomerPurchaseHistory `json:"purchaseHistoryOverview,omitzero"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListCustomersOptions filters GET /myeduzz/v1/customers.
type ListCustomersOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// Order sets sort direction ("asc" or "desc").
	Order string
	// StartDate filters from this UTC timestamp (formatted with Z suffix).
	StartDate time.Time
	// EndDate filters until this UTC timestamp (formatted with Z suffix).
	EndDate time.Time
}

// toQuery encodes opts into URL query parameters.
func (o ListCustomersOptions) toQuery() url.Values {
	q := url.Values{}
	o.applyToQuery(q)
	if o.Order != "" {
		q.Set("order", o.Order)
	}
	if !o.StartDate.IsZero() {
		q.Set("startDate", FormatUTC(o.StartDate))
	}
	if !o.EndDate.IsZero() {
		q.Set("endDate", FormatUTC(o.EndDate))
	}
	return q
}

// ListCustomers returns a paginated page of MyEduzz customers
// (GET /myeduzz/v1/customers).
func (s *MyEduzzService) ListCustomers(ctx context.Context, opts ListCustomersOptions) (Page[Customer], *Response, error) {
	var out Page[Customer]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"myeduzz", "v1", "customers"},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return Page[Customer]{}, resp, err
	}
	return out, resp, nil
}

// CustomersIter returns an iterator over all MyEduzz customers matching opts.
func (s *MyEduzzService) CustomersIter(ctx context.Context, opts ListCustomersOptions) iter.Seq2[Customer, error] {
	return paginate(ctx, opts.PageOptions, func(ctx context.Context, po PageOptions) (Page[Customer], error) {
		cur := opts
		cur.PageOptions = po
		page, _, err := s.ListCustomers(ctx, cur)
		return page, err
	})
}

// GetCustomerByEmail returns customer details by email address
// (GET /myeduzz/v1/customers/{email}).
func (s *MyEduzzService) GetCustomerByEmail(ctx context.Context, email string) (Customer, *Response, error) {
	if err := validatePathSegment(email); err != nil {
		return Customer{}, nil, err
	}
	var out Customer
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"myeduzz", "v1", "customers", email},
	}, &out)
	if err != nil {
		return Customer{}, resp, err
	}
	return out, resp, nil
}

// Affiliate represents an affiliate relationship returned by
// GET /myeduzz/v1/affiliates.
type Affiliate struct {
	// ID is the affiliation identifier.
	ID string `json:"id"`
	// Status is the affiliation status ("approved", "canceled", "pending", "removed").
	Status string `json:"status"`
	// RequestedAt is when affiliation was requested.
	RequestedAt string `json:"requestedAt"`
	// ApprovedAt is when affiliation was approved.
	ApprovedAt string `json:"approvedAt"`
	// UpdatedAt is when the record was last updated.
	UpdatedAt string `json:"updatedAt"`
	// CreatedAt is when the record was created.
	CreatedAt string `json:"createdAt"`
	// Product identifies the promoted product.
	Product SalePartyRef `json:"product"`
	// Customer identifies the affiliate user.
	Customer SalePartyRef `json:"customer"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListAffiliatesOptions filters GET /myeduzz/v1/affiliates.
type ListAffiliatesOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// ProductIDs filters by one or more product IDs (comma-joined in productIds).
	ProductIDs []string
}

// toQuery encodes opts into URL query parameters.
func (o ListAffiliatesOptions) toQuery() url.Values {
	q := url.Values{}
	o.applyToQuery(q)
	if len(o.ProductIDs) > 0 {
		q.Set("productIds", strings.Join(o.ProductIDs, ","))
	}
	return q
}

// ListAffiliates returns a paginated page of affiliates
// (GET /myeduzz/v1/affiliates).
func (s *MyEduzzService) ListAffiliates(ctx context.Context, opts ListAffiliatesOptions) (Page[Affiliate], *Response, error) {
	var out Page[Affiliate]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"myeduzz", "v1", "affiliates"},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return Page[Affiliate]{}, resp, err
	}
	return out, resp, nil
}

// AffiliatesIter returns an iterator over all affiliates matching opts.
func (s *MyEduzzService) AffiliatesIter(ctx context.Context, opts ListAffiliatesOptions) iter.Seq2[Affiliate, error] {
	return paginate(ctx, opts.PageOptions, func(ctx context.Context, po PageOptions) (Page[Affiliate], error) {
		cur := opts
		cur.PageOptions = po
		page, _, err := s.ListAffiliates(ctx, cur)
		return page, err
	})
}
