package brevo

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// SMSCampaignsService provides operations for Brevo SMS marketing campaigns.
type SMSCampaignsService struct {
	// client is the parent Brevo API client.
	client *Client
}

// SMSCampaignListOptions holds optional query parameters for [SMSCampaignsService.List].
type SMSCampaignListOptions struct {
	// Status sets the "status" query parameter.
	Status string
	// StartDate sets the "startDate" query parameter.
	StartDate string
	// EndDate sets the "endDate" query parameter.
	EndDate string
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// Sort sets the "sort" query parameter.
	Sort string
}

// toQuery encodes o into URL query values.
func (o *SMSCampaignListOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.Status) != "" {
		q.Set("status", o.Status)
	}
	if strings.TrimSpace(o.StartDate) != "" {
		q.Set("startDate", o.StartDate)
	}
	if strings.TrimSpace(o.EndDate) != "" {
		q.Set("endDate", o.EndDate)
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
	return q
}

// List executes GET /smsCampaigns: Returns the information for all your created SMS campaigns.
func (s *SMSCampaignsService) List(ctx context.Context, opts *SMSCampaignListOptions) (SMSCampaignListResult, *Response, error) {
	var zero SMSCampaignListResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"smsCampaigns"},
		query:        q,
	}
	var out SMSCampaignListResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Create executes POST /smsCampaigns: Creates an SMS campaign.
func (s *SMSCampaignsService) Create(ctx context.Context, req SMSCampaignCreateParams) (IDResult, *Response, error) {
	var zero IDResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"smsCampaigns"},
		body:         req,
	}
	var out IDResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Get executes GET /smsCampaigns/{campaignId}: Get an SMS campaign.
func (s *SMSCampaignsService) Get(ctx context.Context, campaignID int64) (SMSCampaignGetResult, *Response, error) {
	var zero SMSCampaignGetResult
	if campaignID <= 0 {
		return zero, nil, errors.New("brevo: campaignId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"smsCampaigns", strconv.FormatInt(campaignID, 10)},
	}
	var out SMSCampaignGetResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Update executes PUT /smsCampaigns/{campaignId}: Update an SMS campaign.
func (s *SMSCampaignsService) Update(ctx context.Context, campaignID int64, req SMSCampaignUpdateParams) (*Response, error) {
	if campaignID <= 0 {
		return nil, errors.New("brevo: campaignId must be positive")
	}
	if req.Recipients != nil && req.Recipients.ListIDs == nil {
		return nil, errors.New("brevo: recipients.listIds must not be nil; pass an empty slice if intentional")
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"smsCampaigns", strconv.FormatInt(campaignID, 10)},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// Delete executes DELETE /smsCampaigns/{campaignId}: Delete an SMS campaign.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *SMSCampaignsService) Delete(ctx context.Context, campaignID int64) (*Response, error) {
	if campaignID <= 0 {
		return nil, errors.New("brevo: campaignId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"smsCampaigns", strconv.FormatInt(campaignID, 10)},
	}
	return s.client.do(ctx, ro, nil)
}

// ExportRecipients executes POST /smsCampaigns/{campaignId}/exportRecipients: Export an SMS campaign's recipients.
func (s *SMSCampaignsService) ExportRecipients(ctx context.Context, campaignID int64, req SMSCampaignExportRecipientsParams) (ProcessIDResult, *Response, error) {
	var zero ProcessIDResult
	if campaignID <= 0 {
		return zero, nil, errors.New("brevo: campaignId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"smsCampaigns", strconv.FormatInt(campaignID, 10), "exportRecipients"},
		body:         req,
	}
	var out ProcessIDResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// SendNow executes POST /smsCampaigns/{campaignId}/sendNow: Send your SMS campaign immediately.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *SMSCampaignsService) SendNow(ctx context.Context, campaignID int64) (*Response, error) {
	if campaignID <= 0 {
		return nil, errors.New("brevo: campaignId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"smsCampaigns", strconv.FormatInt(campaignID, 10), "sendNow"},
	}
	return s.client.do(ctx, ro, nil)
}

// SendReport executes POST /smsCampaigns/{campaignId}/sendReport: Send an SMS campaign's report.
func (s *SMSCampaignsService) SendReport(ctx context.Context, campaignID int64, req SendReportParams) (*Response, error) {
	if campaignID <= 0 {
		return nil, errors.New("brevo: campaignId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"smsCampaigns", strconv.FormatInt(campaignID, 10), "sendReport"},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// SendTest executes POST /smsCampaigns/{campaignId}/sendTest: Send a test SMS campaign.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *SMSCampaignsService) SendTest(ctx context.Context, campaignID int64, req SMSCampaignSendTestParams) (*Response, error) {
	if campaignID <= 0 {
		return nil, errors.New("brevo: campaignId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"smsCampaigns", strconv.FormatInt(campaignID, 10), "sendTest"},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// UpdateStatus executes PUT /smsCampaigns/{campaignId}/status: Update a campaign's status.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *SMSCampaignsService) UpdateStatus(ctx context.Context, campaignID int64, req UpdateCampaignStatusParams) (*Response, error) {
	if campaignID <= 0 {
		return nil, errors.New("brevo: campaignId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"smsCampaigns", strconv.FormatInt(campaignID, 10), "status"},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}
