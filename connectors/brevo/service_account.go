package brevo

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// AccountService provides operations for Brevo account information and organization activity logs.
type AccountService struct {
	// client is the parent Brevo API client.
	client *Client
}

// AccountListActivitiesOptions holds optional query parameters for [AccountService.ListActivities].
type AccountListActivitiesOptions struct {
	// StartDate sets the "startDate" query parameter.
	StartDate string
	// EndDate sets the "endDate" query parameter.
	EndDate string
	// Email sets the "email" query parameter.
	Email string
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
}

// toQuery encodes o into URL query values.
func (o *AccountListActivitiesOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.StartDate) != "" {
		q.Set("startDate", o.StartDate)
	}
	if strings.TrimSpace(o.EndDate) != "" {
		q.Set("endDate", o.EndDate)
	}
	if strings.TrimSpace(o.Email) != "" {
		q.Set("email", o.Email)
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if o.Offset != nil {
		q.Set("offset", strconv.FormatInt(*o.Offset, 10))
	}
	return q
}

// Get executes GET /account: Get account details.
func (s *AccountService) Get(ctx context.Context) (Account, *Response, error) {
	var zero Account
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"account"},
	}
	var out Account
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListActivities executes GET /organization/activities: Get user activity logs.
func (s *AccountService) ListActivities(ctx context.Context, opts *AccountListActivitiesOptions) (AccountListActivitiesResult, *Response, error) {
	var zero AccountListActivitiesResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"organization", "activities"},
		query:        q,
	}
	var out AccountListActivitiesResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}
