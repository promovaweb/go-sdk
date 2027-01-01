package brevo

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ExternalFeedsService provides operations for Brevo external data feeds.
type ExternalFeedsService struct {
	// client is the parent Brevo API client.
	client *Client
}

// FeedListOptions holds optional query parameters for [ExternalFeedsService.List].
type FeedListOptions struct {
	// Search sets the "search" query parameter.
	Search string
	// StartDate sets the "startDate" query parameter.
	StartDate string
	// EndDate sets the "endDate" query parameter.
	EndDate string
	// Sort sets the "sort" query parameter.
	Sort string
	// AuthType sets the "authType" query parameter.
	AuthType string
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
}

// toQuery encodes o into URL query values.
func (o *FeedListOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.Search) != "" {
		q.Set("search", o.Search)
	}
	if strings.TrimSpace(o.StartDate) != "" {
		q.Set("startDate", o.StartDate)
	}
	if strings.TrimSpace(o.EndDate) != "" {
		q.Set("endDate", o.EndDate)
	}
	if strings.TrimSpace(o.Sort) != "" {
		q.Set("sort", o.Sort)
	}
	if strings.TrimSpace(o.AuthType) != "" {
		q.Set("authType", o.AuthType)
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if o.Offset != nil {
		q.Set("offset", strconv.FormatInt(*o.Offset, 10))
	}
	return q
}

// List executes GET /feeds: Get all external feeds.
func (s *ExternalFeedsService) List(ctx context.Context, opts *FeedListOptions) (FeedListResult, *Response, error) {
	var zero FeedListResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"feeds"},
		query:        q,
	}
	var out FeedListResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Create executes POST /feeds: Create external feed.
func (s *ExternalFeedsService) Create(ctx context.Context, req CreateFeedParams) (StringIDResult, *Response, error) {
	var zero StringIDResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"feeds"},
		body:         req,
	}
	var out StringIDResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Get executes GET /feeds/{uuid}: Get external feed details.
func (s *ExternalFeedsService) Get(ctx context.Context, uuid string) (FeedGetResult, *Response, error) {
	var zero FeedGetResult
	if uuid == "" {
		return zero, nil, errors.New("brevo: uuid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"feeds", uuid},
	}
	var out FeedGetResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Update executes PUT /feeds/{uuid}: Update external feed.
func (s *ExternalFeedsService) Update(ctx context.Context, uuid string, req UpdateFeedParams) (*Response, error) {
	if uuid == "" {
		return nil, errors.New("brevo: uuid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"feeds", uuid},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// Delete executes DELETE /feeds/{uuid}: Delete external feed.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *ExternalFeedsService) Delete(ctx context.Context, uuid string) (*Response, error) {
	if uuid == "" {
		return nil, errors.New("brevo: uuid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"feeds", uuid},
	}
	return s.client.do(ctx, ro, nil)
}
