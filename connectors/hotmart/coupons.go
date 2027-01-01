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

// CouponsService provides operations on Hotmart discount coupons. Note that
// Hotmart does not support creating coupons for subscription products.
type CouponsService struct {
	// client is the parent Hotmart API client.
	client *Client
}

// CreateCouponRequest configures [CouponsService.Create].
type CreateCouponRequest struct {
	// Code is the coupon code string.
	Code string `json:"code"`
	// Discount is the exact decimal discount rate (for example, 0.20 for 20%).
	Discount Decimal `json:"discount"`
	// StartDate is the optional validity start timestamp (Unix ms).
	StartDate *EpochMillis `json:"start_date,omitempty"`
	// EndDate is the optional validity end timestamp (Unix ms).
	EndDate *EpochMillis `json:"end_date,omitempty"`
	// Affiliate is an optional affiliate identifier restricting the coupon.
	Affiliate string `json:"affiliate,omitempty"`
	// OfferIDs optionally restricts the coupon to specific offer IDs.
	OfferIDs []string `json:"offer_ids,omitempty"`
}

// Coupon represents a Hotmart discount coupon.
type Coupon struct {
	// ID is the numeric coupon ID.
	ID int64 `json:"id"`
	// CouponCode is the coupon code string.
	CouponCode string `json:"coupon_code"`
	// Active reports whether the coupon is active.
	Active bool `json:"active"`
	// Status is the coupon status (for example, VALID, EXPIRED).
	Status string `json:"status"`
	// Discount is the exact decimal discount rate.
	Discount Decimal `json:"discount"`
	// StartDate is when the coupon becomes valid (Unix ms).
	StartDate EpochMillis `json:"start_date"`
	// EndDate is when the coupon expires (Unix ms).
	EndDate EpochMillis `json:"end_date"`
	// TimeZone preserves the raw timezone object returned by Hotmart. Kept as
	// raw JSON because the official documentation does not specify a fixed
	// schema for its sub-properties:
	// https://developers.hotmart.com/docs/pt-BR/v1/coupon/coupon-get-coupon/
	TimeZone json.RawMessage `json:"time_zone,omitempty"`
	// Affiliate is the optional restricted affiliate identifier.
	Affiliate string `json:"affiliate"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [Coupon] fields and preserves unknown JSON keys in Extra.
func (c *Coupon) UnmarshalJSON(data []byte) error {
	type alias Coupon
	return unmarshalWithExtra(data, (*alias)(c), &c.Extra)
}

// MarshalJSON encodes known [Coupon] fields merged with unknown fields preserved in Extra.
func (c Coupon) MarshalJSON() ([]byte, error) {
	type alias Coupon
	return marshalWithExtra(alias(c), c.Extra)
}

// Create creates a discount coupon for productID via
// POST /products/api/v1/product/{product_id}/coupon. Hotmart rejects
// subscription products on this endpoint.
//
// This write operation never retries automatically and never follows redirects.
func (s *CouponsService) Create(ctx context.Context, productID int64, req CreateCouponRequest) (Coupon, *Response, error) {
	if productID <= 0 {
		return Coupon{}, nil, errors.New("hotmart: product_id must be positive")
	}
	if err := requireNonEmpty("code", req.Code); err != nil {
		return Coupon{}, nil, err
	}
	if req.Discount.IsZero() {
		return Coupon{}, nil, errors.New("hotmart: discount is required")
	}
	if req.StartDate != nil {
		if err := validateFilterMillis("start_date", *req.StartDate); err != nil {
			return Coupon{}, nil, err
		}
	}
	if req.EndDate != nil {
		if err := validateFilterMillis("end_date", *req.EndDate); err != nil {
			return Coupon{}, nil, err
		}
	}
	var out Coupon
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"products", "api", "v1", "product", strconv.FormatInt(productID, 10), "coupon"},
		body:         req,
	}, &out)
	if err != nil {
		return Coupon{}, resp, err
	}
	return out, resp, nil
}

// CouponsListOptions configures filters for [CouponsService.List] and
// [CouponsService.All].
type CouponsListOptions struct {
	// ListOptions configures max_results, page_token, and select.
	ListOptions
	// Code filters by coupon code.
	Code string
}

// toQuery converts opts into URL query parameters.
func (o CouponsListOptions) toQuery() url.Values {
	q := url.Values{}
	o.applyToQuery(q)
	setOptionalString(q, "code", o.Code)
	return q
}

// List retrieves a page of coupons for productID via
// GET /products/api/v1/coupon/product/{product_id}.
func (s *CouponsService) List(ctx context.Context, productID int64, opts CouponsListOptions) (Page[Coupon], *Response, error) {
	if productID <= 0 {
		return Page[Coupon]{}, nil, errors.New("hotmart: product_id must be positive")
	}
	var page Page[Coupon]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"products", "api", "v1", "coupon", "product", strconv.FormatInt(productID, 10)},
		query:        opts.toQuery(),
	}, &page)
	if err != nil {
		return Page[Coupon]{}, resp, err
	}
	return page, resp, nil
}

// All iterates over all pages of coupons for productID.
func (s *CouponsService) All(ctx context.Context, productID int64, opts CouponsListOptions) iter.Seq2[Coupon, error] {
	return paginate(ctx, opts.PageToken, func(ctx context.Context, token string) (Page[Coupon], error) {
		cur := opts
		cur.PageToken = token
		page, _, err := s.List(ctx, productID, cur)
		return page, err
	})
}

// Delete permanently removes a coupon via DELETE /products/api/v1/coupon/{coupon_id}.
//
// WARNING: This operation deletes data. It never retries automatically after
// failure and never follows HTTP redirects.
func (s *CouponsService) Delete(ctx context.Context, couponID int64) (*Response, error) {
	if couponID <= 0 {
		return nil, errors.New("hotmart: coupon_id must be positive")
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"products", "api", "v1", "coupon", strconv.FormatInt(couponID, 10)},
	}, nil)
}
