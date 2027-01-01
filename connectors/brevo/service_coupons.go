package brevo

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// CouponsService provides operations for Brevo coupon collections and coupon codes.
type CouponsService struct {
	// client is the parent Brevo API client.
	client *Client
}

// CouponsListCollectionsOptions holds optional query parameters for [CouponsService.ListCollections].
type CouponsListCollectionsOptions struct {
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// Sort sets the "sort" query parameter.
	Sort string
	// SortBy sets the "sortBy" query parameter.
	SortBy string
}

// toQuery encodes o into URL query values.
func (o *CouponsListCollectionsOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if o.Offset != nil {
		q.Set("offset", strconv.FormatInt(*o.Offset, 10))
	}
	if strings.TrimSpace(o.Sort) != "" {
		q.Set("sort", o.Sort)
	}
	if strings.TrimSpace(o.SortBy) != "" {
		q.Set("sortBy", o.SortBy)
	}
	return q
}

// ListCollections executes GET /couponCollections: Get all your coupon collections.
func (s *CouponsService) ListCollections(ctx context.Context, opts *CouponsListCollectionsOptions) (CouponCollection, *Response, error) {
	var zero CouponCollection
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"couponCollections"},
		query:        q,
	}
	var out CouponCollection
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// CreateCollection executes POST /couponCollections: Create а coupon collection.
func (s *CouponsService) CreateCollection(ctx context.Context, req CouponsCreateCollectionParams) (StringIDResult, *Response, error) {
	var zero StringIDResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"couponCollections"},
		body:         req,
	}
	var out StringIDResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// GetCollection executes GET /couponCollections/{id}: Get a coupon collection by id.
func (s *CouponsService) GetCollection(ctx context.Context, id string) (CouponCollection, *Response, error) {
	var zero CouponCollection
	if id == "" {
		return zero, nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"couponCollections", id},
	}
	var out CouponCollection
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UpdateCollection executes PATCH /couponCollections/{id}: Update a coupon collection by id.
func (s *CouponsService) UpdateCollection(ctx context.Context, id string, req CouponsUpdateCollectionParams) (CouponsUpdateCollectionResult, *Response, error) {
	var zero CouponsUpdateCollectionResult
	if id == "" {
		return zero, nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"couponCollections", id},
		body:         req,
	}
	var out CouponsUpdateCollectionResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Create executes POST /coupons: Create coupons for a coupon collection.
func (s *CouponsService) Create(ctx context.Context, req CouponsCreateParams) (*Response, error) {
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"coupons"},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}
