package brevo

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// TransactionalSMSService provides operations for Brevo transactional SMS sends and statistics.
type TransactionalSMSService struct {
	// client is the parent Brevo API client.
	client *Client
}

// SMSGetAggregatedReportOptions holds optional query parameters for [TransactionalSMSService.GetAggregatedReport].
type SMSGetAggregatedReportOptions struct {
	// StartDate sets the "startDate" query parameter.
	StartDate string
	// EndDate sets the "endDate" query parameter.
	EndDate string
	// Days sets the "days" query parameter.
	Days *int64
	// Tag sets the "tag" query parameter.
	Tag string
}

// toQuery encodes o into URL query values.
func (o *SMSGetAggregatedReportOptions) toQuery() url.Values {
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
	if o.Days != nil {
		q.Set("days", strconv.FormatInt(*o.Days, 10))
	}
	if strings.TrimSpace(o.Tag) != "" {
		q.Set("tag", o.Tag)
	}
	return q
}

// SMSListEventsOptions holds optional query parameters for [TransactionalSMSService.ListEvents].
type SMSListEventsOptions struct {
	// Limit sets the "limit" query parameter.
	Limit *int64
	// StartDate sets the "startDate" query parameter.
	StartDate string
	// EndDate sets the "endDate" query parameter.
	EndDate string
	// Offset sets the "offset" query parameter.
	Offset *int64
	// Days sets the "days" query parameter.
	Days *int64
	// PhoneNumber sets the "phoneNumber" query parameter.
	PhoneNumber string
	// Event sets the "event" query parameter.
	Event string
	// Tags sets the "tags" query parameter.
	Tags string
	// Sort sets the "sort" query parameter.
	Sort string
}

// toQuery encodes o into URL query values.
func (o *SMSListEventsOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if strings.TrimSpace(o.StartDate) != "" {
		q.Set("startDate", o.StartDate)
	}
	if strings.TrimSpace(o.EndDate) != "" {
		q.Set("endDate", o.EndDate)
	}
	if o.Offset != nil {
		q.Set("offset", strconv.FormatInt(*o.Offset, 10))
	}
	if o.Days != nil {
		q.Set("days", strconv.FormatInt(*o.Days, 10))
	}
	if strings.TrimSpace(o.PhoneNumber) != "" {
		q.Set("phoneNumber", o.PhoneNumber)
	}
	if strings.TrimSpace(o.Event) != "" {
		q.Set("event", o.Event)
	}
	if strings.TrimSpace(o.Tags) != "" {
		q.Set("tags", o.Tags)
	}
	if strings.TrimSpace(o.Sort) != "" {
		q.Set("sort", o.Sort)
	}
	return q
}

// SMSListReportsOptions holds optional query parameters for [TransactionalSMSService.ListReports].
type SMSListReportsOptions struct {
	// StartDate sets the "startDate" query parameter.
	StartDate string
	// EndDate sets the "endDate" query parameter.
	EndDate string
	// Days sets the "days" query parameter.
	Days *int64
	// Tag sets the "tag" query parameter.
	Tag string
	// Sort sets the "sort" query parameter.
	Sort string
}

// toQuery encodes o into URL query values.
func (o *SMSListReportsOptions) toQuery() url.Values {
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
	if o.Days != nil {
		q.Set("days", strconv.FormatInt(*o.Days, 10))
	}
	if strings.TrimSpace(o.Tag) != "" {
		q.Set("tag", o.Tag)
	}
	if strings.TrimSpace(o.Sort) != "" {
		q.Set("sort", o.Sort)
	}
	return q
}

// Send executes POST /transactionalSMS/send: Send SMS message asynchronously to a mobile number.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *TransactionalSMSService) Send(ctx context.Context, req SendSMSParams) (SMSSendResult, *Response, error) {
	var zero SMSSendResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"transactionalSMS", "send"},
		body:         req,
	}
	var out SMSSendResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// SendAsync executes POST /transactionalSMS/sms: Send SMS message to a mobile number.
func (s *TransactionalSMSService) SendAsync(ctx context.Context, req SendSMSParams) (SMSSendAsyncResult, *Response, error) {
	var zero SMSSendAsyncResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"transactionalSMS", "sms"},
		body:         req,
	}
	var out SMSSendAsyncResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// GetAggregatedReport executes GET /transactionalSMS/statistics/aggregatedReport: Get your SMS activity aggregated over a period of time.
func (s *TransactionalSMSService) GetAggregatedReport(ctx context.Context, opts *SMSGetAggregatedReportOptions) (SMSGetAggregatedReportResult, *Response, error) {
	var zero SMSGetAggregatedReportResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"transactionalSMS", "statistics", "aggregatedReport"},
		query:        q,
	}
	var out SMSGetAggregatedReportResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListEvents executes GET /transactionalSMS/statistics/events: Get all your SMS activity (unaggregated events)
func (s *TransactionalSMSService) ListEvents(ctx context.Context, opts *SMSListEventsOptions) (SMSListEventsResult, *Response, error) {
	var zero SMSListEventsResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"transactionalSMS", "statistics", "events"},
		query:        q,
	}
	var out SMSListEventsResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListReports executes GET /transactionalSMS/statistics/reports: Get your SMS activity aggregated per day.
func (s *TransactionalSMSService) ListReports(ctx context.Context, opts *SMSListReportsOptions) (SMSListReportsResult, *Response, error) {
	var zero SMSListReportsResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"transactionalSMS", "statistics", "reports"},
		query:        q,
	}
	var out SMSListReportsResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}
