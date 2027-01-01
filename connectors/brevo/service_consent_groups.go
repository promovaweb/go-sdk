package brevo

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ConsentGroupsService provides operations for Brevo consent groups.
type ConsentGroupsService struct {
	// client is the parent Brevo API client.
	client *Client
}

// ConsentGroupListOptions holds optional query parameters for [ConsentGroupsService.List].
type ConsentGroupListOptions struct {
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// ID sets the "id" query parameter.
	ID *int64
	// Name sets the "name" query parameter.
	Name string
	// SignupMode sets the "signupMode" query parameter.
	SignupMode string
}

// toQuery encodes o into URL query values.
func (o *ConsentGroupListOptions) toQuery() url.Values {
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
	if o.ID != nil {
		q.Set("id", strconv.FormatInt(*o.ID, 10))
	}
	if strings.TrimSpace(o.Name) != "" {
		q.Set("name", o.Name)
	}
	if strings.TrimSpace(o.SignupMode) != "" {
		q.Set("signupMode", o.SignupMode)
	}
	return q
}

// List executes GET /contacts/consent-groups: List all consent groups.
func (s *ConsentGroupsService) List(ctx context.Context, opts *ConsentGroupListOptions) (ConsentGroupListResult, *Response, error) {
	var zero ConsentGroupListResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"contacts", "consent-groups"},
		query:        q,
	}
	var out ConsentGroupListResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Create executes POST /contacts/consent-groups: Create a consent group.
func (s *ConsentGroupsService) Create(ctx context.Context, req CreateConsentGroupParams) (ConsentGroup, *Response, error) {
	var zero ConsentGroup
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"contacts", "consent-groups"},
		body:         req,
	}
	var out ConsentGroup
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Get executes GET /contacts/consent-groups/{id}: Get a consent group.
func (s *ConsentGroupsService) Get(ctx context.Context, id int64) (ConsentGroup, *Response, error) {
	var zero ConsentGroup
	if id <= 0 {
		return zero, nil, errors.New("brevo: id must be positive")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"contacts", "consent-groups", strconv.FormatInt(id, 10)},
	}
	var out ConsentGroup
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Update executes PUT /contacts/consent-groups/{id}: Update a consent group.
func (s *ConsentGroupsService) Update(ctx context.Context, id int64, req UpdateConsentGroupParams) (ConsentGroup, *Response, error) {
	var zero ConsentGroup
	if id <= 0 {
		return zero, nil, errors.New("brevo: id must be positive")
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"contacts", "consent-groups", strconv.FormatInt(id, 10)},
		body:         req,
	}
	var out ConsentGroup
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Delete executes DELETE /contacts/consent-groups/{id}: Delete a consent group.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *ConsentGroupsService) Delete(ctx context.Context, id int64) (*Response, error) {
	if id <= 0 {
		return nil, errors.New("brevo: id must be positive")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"contacts", "consent-groups", strconv.FormatInt(id, 10)},
	}
	return s.client.do(ctx, ro, nil)
}
