package asaas

import (
	"context"
	"errors"
	"iter"
	"net/http"
	"net/url"
	"strings"
)

// CreditBureauReport represents a Serasa credit bureau consultation
// (/v3/creditBureauReport).
type CreditBureauReport struct {
	// ID is the unique report identifier.
	ID string `json:"id"`
	// DateCreated is the consultation date (YYYY-MM-DD).
	DateCreated Date `json:"dateCreated"`
	// CPFCNPJ is the consulted CPF or CNPJ.
	CPFCNPJ string `json:"cpfCnpj"`
	// Customer is the associated customer identifier, if any.
	Customer string `json:"customer"`
	// DownloadReport is the URL to download the PDF report.
	DownloadReport string `json:"downloadReport"`
	// ReportFile is the stored report filename.
	ReportFile string `json:"reportFile"`
}

// resourceID implements [hasResourceID].
func (r *CreditBureauReport) resourceID() string { return r.ID }

// CreditBureauReportCreate holds parameters for requesting a Serasa credit
// bureau report (POST /v3/creditBureauReport).
type CreditBureauReportCreate struct {
	// Customer is an existing customer ID to consult.
	Customer *string `json:"customer,omitempty"`
	// CPFCNPJ is a CPF or CNPJ to consult directly.
	CPFCNPJ *string `json:"cpfCnpj,omitempty"`
}

// CreditBureauListOptions configures pagination and date filters for
// GET /v3/creditBureauReport.
type CreditBureauListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// StartDate filters reports created on or after this date (YYYY-MM-DD).
	StartDate Date
	// EndDate filters reports created on or before this date (YYYY-MM-DD).
	EndDate Date
}

// toQuery validates pagination bounds and encodes o into URL query parameters.
func (o CreditBureauListOptions) toQuery() (url.Values, error) {
	q, err := o.ListOptions.toQuery()
	if err != nil {
		return nil, err
	}
	setDateIfValid(q, "startDate", o.StartDate)
	setDateIfValid(q, "endDate", o.EndDate)
	return q, nil
}

// CreditBureauService provides Serasa credit bureau report operations
// (/v3/creditBureauReport). It is safe for concurrent use.
type CreditBureauService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}

// Get retrieves a single [CreditBureauReport] by id
// (GET /v3/creditBureauReport/{id}).
func (s *CreditBureauService) Get(ctx context.Context, id string) (CreditBureauReport, *Response, error) {
	var out CreditBureauReport
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"creditBureauReport", id},
	}, &out)
	if err != nil {
		return CreditBureauReport{}, resp, err
	}
	return out, resp, nil
}

// List retrieves a [Page] of [CreditBureauReport] resources
// (GET /v3/creditBureauReport).
func (s *CreditBureauService) List(ctx context.Context, opts CreditBureauListOptions) (Page[CreditBureauReport], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[CreditBureauReport]{}, nil, err
	}
	var out Page[CreditBureauReport]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"creditBureauReport"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[CreditBureauReport]{}, resp, err
	}
	return out, resp, nil
}

// All returns a lazy [iter.Seq2] iterator over all [CreditBureauReport]
// resources matching opts.
func (s *CreditBureauService) All(ctx context.Context, opts CreditBureauListOptions) iter.Seq2[CreditBureauReport, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, pageOpts ListOptions) (Page[CreditBureauReport], error) {
		cur := opts
		cur.ListOptions = pageOpts
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// Create requests a Serasa credit bureau consultation
// (POST /v3/creditBureauReport). Because this operation incurs a consultation
// fee, it is never retried automatically on 5xx or dropped connections.
func (s *CreditBureauService) Create(ctx context.Context, in CreditBureauReportCreate) (CreditBureauReport, *Response, error) {
	hasCust := in.Customer != nil && strings.TrimSpace(*in.Customer) != ""
	hasDoc := in.CPFCNPJ != nil && strings.TrimSpace(*in.CPFCNPJ) != ""
	if !hasCust && !hasDoc {
		return CreditBureauReport{}, nil, errors.New("asaas: credit bureau report create requires customer or cpfCnpj")
	}
	var out CreditBureauReport
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"creditBureauReport"},
		body:         in,
	}, &out)
	if err != nil {
		return CreditBureauReport{}, resp, err
	}
	return out, resp, nil
}
