package asaas

import (
	"context"
	"errors"
	"iter"
	"net/http"
	"net/url"
	"strings"
)

// AnticipationStatus identifies the lifecycle state of a receivable
// anticipation.
type AnticipationStatus string

// Known [AnticipationStatus] values accepted and returned by the Asaas API.
const (
	// AnticipationStatusPending indicates an anticipation under review.
	AnticipationStatusPending AnticipationStatus = "PENDING"
	// AnticipationStatusDenied indicates a denied anticipation.
	AnticipationStatusDenied AnticipationStatus = "DENIED"
	// AnticipationStatusCredited indicates a credited anticipation.
	AnticipationStatusCredited AnticipationStatus = "CREDITED"
	// AnticipationStatusDebited indicates a settled anticipation.
	AnticipationStatusDebited AnticipationStatus = "DEBITED"
	// AnticipationStatusCancelled indicates a canceled anticipation.
	AnticipationStatusCancelled AnticipationStatus = "CANCELLED"
	// AnticipationStatusOverdue indicates an overdue anticipated charge.
	AnticipationStatusOverdue AnticipationStatus = "OVERDUE"
	// AnticipationStatusScheduled indicates a scheduled anticipation.
	AnticipationStatusScheduled AnticipationStatus = "SCHEDULED"
)

// Anticipation represents an Asaas receivable anticipation (/v3/anticipations).
type Anticipation struct {
	// Object is the Asaas resource type ("anticipation").
	Object string `json:"object"`
	// ID is the unique anticipation identifier.
	ID string `json:"id"`
	// Installment is the anticipated installment identifier, if any.
	Installment string `json:"installment"`
	// Payment is the anticipated payment identifier, if any.
	Payment string `json:"payment"`
	// Status is the current anticipation status.
	Status AnticipationStatus `json:"status"`
	// AnticipationDate is the credit date (YYYY-MM-DD).
	AnticipationDate Date `json:"anticipationDate"`
	// DueDate is the original due date (YYYY-MM-DD).
	DueDate Date `json:"dueDate"`
	// RequestDate is the date the anticipation was requested (YYYY-MM-DD).
	RequestDate Date `json:"requestDate"`
	// Fee is the anticipation fee in BRL.
	Fee *Money `json:"fee"`
	// AnticipationDays is the number of days anticipated.
	AnticipationDays int `json:"anticipationDays"`
	// NetValue is the net credited value in BRL.
	NetValue *Money `json:"netValue"`
	// TotalValue is the gross total value in BRL.
	TotalValue *Money `json:"totalValue"`
	// Value is the anticipated value in BRL.
	Value Money `json:"value"`
	// DenialObservation explains why the anticipation was denied, if any.
	DenialObservation string `json:"denialObservation"`
}

// resourceID implements [hasResourceID].
func (a *Anticipation) resourceID() string { return a.ID }

// AnticipationCreate holds multipart parameters for requesting an anticipation
// (POST /v3/anticipations). Provide either Payment or Installment.
type AnticipationCreate struct {
	// Installment is the installment ID to anticipate (mutually exclusive with Payment).
	Installment string
	// Payment is the payment ID to anticipate (mutually exclusive with Installment).
	Payment string
	// Documents holds optional supporting document files streamed as multipart.
	Documents []UploadFile
}

// validate checks that either Payment or Installment is specified.
func (in AnticipationCreate) validate() error {
	if strings.TrimSpace(in.Payment) == "" && strings.TrimSpace(in.Installment) == "" {
		return errors.New("asaas: anticipation create requires payment or installment")
	}
	return nil
}

// AnticipationSimulateRequest holds parameters for simulating an anticipation
// (POST /v3/anticipations/simulate).
type AnticipationSimulateRequest struct {
	// Installment is the installment ID to simulate.
	Installment *string `json:"installment,omitempty"`
	// Payment is the payment ID to simulate.
	Payment *string `json:"payment,omitempty"`
}

// AnticipationSimulateResponse holds the simulation result returned by
// POST /v3/anticipations/simulate.
type AnticipationSimulateResponse struct {
	// Installment is the simulated installment ID, if any.
	Installment string `json:"installment"`
	// Payment is the simulated payment ID, if any.
	Payment string `json:"payment"`
	// AnticipationDate is the expected credit date (YYYY-MM-DD).
	AnticipationDate Date `json:"anticipationDate"`
	// DueDate is the original due date (YYYY-MM-DD).
	DueDate Date `json:"dueDate"`
	// Fee is the simulated fee in BRL.
	Fee *Money `json:"fee"`
	// AnticipationDays is the number of days anticipated.
	AnticipationDays int `json:"anticipationDays"`
	// NetValue is the net amount to receive in BRL.
	NetValue *Money `json:"netValue"`
	// TotalValue is the total gross amount in BRL.
	TotalValue *Money `json:"totalValue"`
	// Value is the anticipated base amount in BRL.
	Value Money `json:"value"`
	// IsDocumentationRequired reports whether supporting documents are needed.
	IsDocumentationRequired bool `json:"isDocumentationRequired"`
}

// AnticipationLimitInfo holds total and available anticipation limits in BRL.
type AnticipationLimitInfo struct {
	// Total is the total limit in BRL.
	Total *Money `json:"total"`
	// Available is the currently available limit in BRL.
	Available *Money `json:"available"`
}

// AnticipationLimits holds credit card and bank slip anticipation limits
// (GET /v3/anticipations/limits).
type AnticipationLimits struct {
	// CreditCard holds credit card anticipation limits.
	CreditCard *AnticipationLimitInfo `json:"creditCard"`
	// BankSlip holds bank slip anticipation limits.
	BankSlip *AnticipationLimitInfo `json:"bankSlip"`
}

// AnticipationConfiguration holds automatic anticipation settings
// (GET/PUT /v3/anticipations/configurations).
type AnticipationConfiguration struct {
	// CreditCardAutomaticEnabled reports or sets automatic credit card anticipation.
	CreditCardAutomaticEnabled bool `json:"creditCardAutomaticEnabled"`
}

// AnticipationListOptions configures pagination and filters for listing
// anticipations (GET /v3/anticipations).
type AnticipationListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// Payment filters by payment identifier.
	Payment string
	// Installment filters by installment identifier.
	Installment string
	// Status filters by anticipation status.
	Status AnticipationStatus
}

// toQuery validates pagination bounds and encodes o into URL query parameters.
func (o AnticipationListOptions) toQuery() (url.Values, error) {
	q, err := o.ListOptions.toQuery()
	if err != nil {
		return nil, err
	}
	setIfNonEmpty(q, "payment", o.Payment)
	setIfNonEmpty(q, "installment", o.Installment)
	setIfNonEmpty(q, "status", string(o.Status))
	return q, nil
}

// AnticipationsService provides operations on Asaas receivable anticipations
// (/v3/anticipations). It is safe for concurrent use.
type AnticipationsService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}

// Get retrieves a single [Anticipation] by id (GET /v3/anticipations/{id}).
func (s *AnticipationsService) Get(ctx context.Context, id string) (Anticipation, *Response, error) {
	var out Anticipation
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"anticipations", id},
	}, &out)
	if err != nil {
		return Anticipation{}, resp, err
	}
	return out, resp, nil
}

// List retrieves a [Page] of [Anticipation] resources (GET /v3/anticipations).
func (s *AnticipationsService) List(ctx context.Context, opts AnticipationListOptions) (Page[Anticipation], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[Anticipation]{}, nil, err
	}
	var out Page[Anticipation]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"anticipations"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[Anticipation]{}, resp, err
	}
	return out, resp, nil
}

// All returns a lazy [iter.Seq2] iterator over all [Anticipation] resources
// matching opts.
func (s *AnticipationsService) All(ctx context.Context, opts AnticipationListOptions) iter.Seq2[Anticipation, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, pageOpts ListOptions) (Page[Anticipation], error) {
		cur := opts
		cur.ListOptions = pageOpts
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// Create requests a receivable anticipation as multipart/form-data
// (POST /v3/anticipations). Because this operation moves money, it is never
// retried automatically on 5xx or dropped connections.
func (s *AnticipationsService) Create(ctx context.Context, in AnticipationCreate) (Anticipation, *Response, error) {
	if err := in.validate(); err != nil {
		return Anticipation{}, nil, err
	}
	var fields []uploadField
	if in.Payment != "" {
		fields = append(fields, uploadField{name: "payment", value: in.Payment})
	}
	if in.Installment != "" {
		fields = append(fields, uploadField{name: "installment", value: in.Installment})
	}
	files := make([]UploadFile, len(in.Documents))
	for i, f := range in.Documents {
		if f.FieldName == "" {
			f.FieldName = "documents"
		}
		files[i] = f
	}
	var out Anticipation
	resp, err := s.client.doMultipart(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"anticipations"},
	}, uploadForm{fields: fields, files: files}, &out)
	if err != nil {
		return Anticipation{}, resp, err
	}
	return out, resp, nil
}

// Simulate calculates fees and net value for an anticipation
// (POST /v3/anticipations/simulate). It is never retried automatically.
func (s *AnticipationsService) Simulate(ctx context.Context, in AnticipationSimulateRequest) (AnticipationSimulateResponse, *Response, error) {
	var out AnticipationSimulateResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"anticipations", "simulate"},
		body:         in,
	}, &out)
	if err != nil {
		return AnticipationSimulateResponse{}, resp, err
	}
	return out, resp, nil
}

// Cancel cancels a pending anticipation (POST /v3/anticipations/{id}/cancel).
// It is never retried automatically.
func (s *AnticipationsService) Cancel(ctx context.Context, id string) (Anticipation, *Response, error) {
	var out Anticipation
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"anticipations", id, "cancel"},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return Anticipation{}, resp, err
	}
	return out, resp, nil
}

// Limits retrieves account anticipation limits (GET /v3/anticipations/limits).
func (s *AnticipationsService) Limits(ctx context.Context) (AnticipationLimits, *Response, error) {
	var out AnticipationLimits
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"anticipations", "limits"},
	}, &out)
	if err != nil {
		return AnticipationLimits{}, resp, err
	}
	return out, resp, nil
}

// GetConfiguration retrieves automatic anticipation configuration
// (GET /v3/anticipations/configurations).
func (s *AnticipationsService) GetConfiguration(ctx context.Context) (AnticipationConfiguration, *Response, error) {
	var out AnticipationConfiguration
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"anticipations", "configurations"},
	}, &out)
	if err != nil {
		return AnticipationConfiguration{}, resp, err
	}
	return out, resp, nil
}

// UpdateConfiguration updates automatic anticipation configuration
// (PUT /v3/anticipations/configurations). It is never retried automatically.
func (s *AnticipationsService) UpdateConfiguration(ctx context.Context, in AnticipationConfiguration) (AnticipationConfiguration, *Response, error) {
	var out AnticipationConfiguration
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"anticipations", "configurations"},
		body:         in,
	}, &out)
	if err != nil {
		return AnticipationConfiguration{}, resp, err
	}
	return out, resp, nil
}
