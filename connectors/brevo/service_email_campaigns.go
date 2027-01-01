package brevo

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// EmailCampaignsService provides operations for Brevo email marketing campaigns.
type EmailCampaignsService struct {
	// client is the parent Brevo API client.
	client *Client
}

// EmailCampaignListOptions holds optional query parameters for [EmailCampaignsService.List].
type EmailCampaignListOptions struct {
	// Type sets the "type" query parameter.
	Type string
	// Status sets the "status" query parameter.
	Status string
	// Statistics sets the "statistics" query parameter.
	Statistics string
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
	// ExcludeHTMLContent sets the "excludeHtmlContent" query parameter.
	ExcludeHTMLContent *bool
	// ExcludePDFAttachment sets the "excludePdfAttachment" query parameter.
	ExcludePDFAttachment *bool
}

// toQuery encodes o into URL query values.
func (o *EmailCampaignListOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.Type) != "" {
		q.Set("type", o.Type)
	}
	if strings.TrimSpace(o.Status) != "" {
		q.Set("status", o.Status)
	}
	if strings.TrimSpace(o.Statistics) != "" {
		q.Set("statistics", o.Statistics)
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
	if o.ExcludeHTMLContent != nil {
		q.Set("excludeHtmlContent", strconv.FormatBool(*o.ExcludeHTMLContent))
	}
	if o.ExcludePDFAttachment != nil {
		q.Set("excludePdfAttachment", strconv.FormatBool(*o.ExcludePDFAttachment))
	}
	return q
}

// EmailCampaignGetOptions holds optional query parameters for [EmailCampaignsService.Get].
type EmailCampaignGetOptions struct {
	// Statistics sets the "statistics" query parameter.
	Statistics string
	// ExcludeHTMLContent sets the "excludeHtmlContent" query parameter.
	ExcludeHTMLContent *bool
}

// toQuery encodes o into URL query values.
func (o *EmailCampaignGetOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.Statistics) != "" {
		q.Set("statistics", o.Statistics)
	}
	if o.ExcludeHTMLContent != nil {
		q.Set("excludeHtmlContent", strconv.FormatBool(*o.ExcludeHTMLContent))
	}
	return q
}

// List executes GET /emailCampaigns: Return all your created email campaigns.
func (s *EmailCampaignsService) List(ctx context.Context, opts *EmailCampaignListOptions) (EmailCampaignListResult, *Response, error) {
	var zero EmailCampaignListResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"emailCampaigns"},
		query:        q,
	}
	var out EmailCampaignListResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Create executes POST /emailCampaigns: Create an email campaign.
func (s *EmailCampaignsService) Create(ctx context.Context, req EmailCampaignCreateParams) (IDResult, *Response, error) {
	var zero IDResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"emailCampaigns"},
		body:         req,
	}
	var out IDResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UploadImage executes POST /emailCampaigns/images: Upload an image to your account's image gallery.
func (s *EmailCampaignsService) UploadImage(ctx context.Context, req UploadCampaignImageParams) (UploadCampaignImageResult, *Response, error) {
	var zero UploadCampaignImageResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"emailCampaigns", "images"},
		body:         req,
	}
	var out UploadCampaignImageResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Get executes GET /emailCampaigns/{campaignId}: Get an email campaign report.
func (s *EmailCampaignsService) Get(ctx context.Context, campaignID int64, opts *EmailCampaignGetOptions) (EmailCampaignListResultCampaignItem, *Response, error) {
	var zero EmailCampaignListResultCampaignItem
	if campaignID <= 0 {
		return zero, nil, errors.New("brevo: campaignId must be positive")
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"emailCampaigns", strconv.FormatInt(campaignID, 10)},
		query:        q,
	}
	var out EmailCampaignListResultCampaignItem
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Update executes PUT /emailCampaigns/{campaignId}: Update an email campaign.
func (s *EmailCampaignsService) Update(ctx context.Context, campaignID int64, req EmailCampaignUpdateParams) (*Response, error) {
	if campaignID <= 0 {
		return nil, errors.New("brevo: campaignId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"emailCampaigns", strconv.FormatInt(campaignID, 10)},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// Delete executes DELETE /emailCampaigns/{campaignId}: Delete an email campaign.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *EmailCampaignsService) Delete(ctx context.Context, campaignID int64) (*Response, error) {
	if campaignID <= 0 {
		return nil, errors.New("brevo: campaignId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"emailCampaigns", strconv.FormatInt(campaignID, 10)},
	}
	return s.client.do(ctx, ro, nil)
}

// GetABTestResult executes GET /emailCampaigns/{campaignId}/abTestCampaignResult: Get an A/B test email campaign results.
func (s *EmailCampaignsService) GetABTestResult(ctx context.Context, campaignID int64) (EmailCampaignGetABTestResult, *Response, error) {
	var zero EmailCampaignGetABTestResult
	if campaignID <= 0 {
		return zero, nil, errors.New("brevo: campaignId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"emailCampaigns", strconv.FormatInt(campaignID, 10), "abTestCampaignResult"},
	}
	var out EmailCampaignGetABTestResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ExportRecipients executes POST /emailCampaigns/{campaignId}/exportRecipients: Export the recipients of an email campaign.
func (s *EmailCampaignsService) ExportRecipients(ctx context.Context, campaignID int64, req EmailCampaignExportRecipientsParams) (ProcessIDResult, *Response, error) {
	var zero ProcessIDResult
	if campaignID <= 0 {
		return zero, nil, errors.New("brevo: campaignId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"emailCampaigns", strconv.FormatInt(campaignID, 10), "exportRecipients"},
		body:         req,
	}
	var out ProcessIDResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// SendNow executes POST /emailCampaigns/{campaignId}/sendNow: Send an email campaign immediately, based on campaignId.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *EmailCampaignsService) SendNow(ctx context.Context, campaignID int64) (*Response, error) {
	if campaignID <= 0 {
		return nil, errors.New("brevo: campaignId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"emailCampaigns", strconv.FormatInt(campaignID, 10), "sendNow"},
	}
	return s.client.do(ctx, ro, nil)
}

// SendReport executes POST /emailCampaigns/{campaignId}/sendReport: Send the report of a campaign.
func (s *EmailCampaignsService) SendReport(ctx context.Context, campaignID int64, req SendReportParams) (*Response, error) {
	if campaignID <= 0 {
		return nil, errors.New("brevo: campaignId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"emailCampaigns", strconv.FormatInt(campaignID, 10), "sendReport"},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// SendTest executes POST /emailCampaigns/{campaignId}/sendTest: Send an email campaign to your test list.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *EmailCampaignsService) SendTest(ctx context.Context, campaignID int64, req SendTestEmailParams) (*Response, error) {
	if campaignID <= 0 {
		return nil, errors.New("brevo: campaignId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"emailCampaigns", strconv.FormatInt(campaignID, 10), "sendTest"},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// GetSharedURL executes GET /emailCampaigns/{campaignId}/sharedUrl: Get a shared template url.
func (s *EmailCampaignsService) GetSharedURL(ctx context.Context, campaignID int64) (EmailCampaignGetSharedURLResult, *Response, error) {
	var zero EmailCampaignGetSharedURLResult
	if campaignID <= 0 {
		return zero, nil, errors.New("brevo: campaignId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"emailCampaigns", strconv.FormatInt(campaignID, 10), "sharedUrl"},
	}
	var out EmailCampaignGetSharedURLResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UpdateStatus executes PUT /emailCampaigns/{campaignId}/status: Update an email campaign status.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *EmailCampaignsService) UpdateStatus(ctx context.Context, campaignID int64, req UpdateCampaignStatusParams) (*Response, error) {
	if campaignID <= 0 {
		return nil, errors.New("brevo: campaignId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"emailCampaigns", strconv.FormatInt(campaignID, 10), "status"},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}
