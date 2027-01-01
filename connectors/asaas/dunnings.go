package asaas

import (
	"context"
	"errors"
	"iter"
	"net/http"
	"net/url"
	"strings"
)

// PaymentDunning represents a debt collection / negativação record
// (/v3/paymentDunnings).
type PaymentDunning struct {
	// ID is the unique dunning identifier.
	ID string `json:"id"`
	// DunningNumber is the sequential dunning number.
	DunningNumber int `json:"dunningNumber"`
	// Status is the current dunning status.
	Status string `json:"status"`
	// Type is the dunning type (e.g. "CREDIT_BUREAU").
	Type string `json:"type"`
	// Payment is the overdue payment identifier.
	Payment string `json:"payment"`
	// RequestDate is the date the dunning was requested (YYYY-MM-DD).
	RequestDate Date `json:"requestDate"`
	// Description is the dunning description.
	Description string `json:"description"`
	// Value is the gross charge amount in BRL.
	Value Money `json:"value"`
	// FeeValue is the dunning fee in BRL.
	FeeValue *Money `json:"feeValue"`
	// NetValue is the net recoverable amount in BRL.
	NetValue *Money `json:"netValue"`
	// ReceivedInCashFeeValue is the fee when paid in cash, in BRL.
	ReceivedInCashFeeValue *Money `json:"receivedInCashFeeValue"`
	// DenialReason explains why the dunning was denied, if any.
	DenialReason string `json:"denialReason"`
	// CancellationFeeValue is the cancellation fee in BRL.
	CancellationFeeValue *Money `json:"cancellationFeeValue"`
	// CanBeCancelled reports whether the dunning can be canceled.
	CanBeCancelled bool `json:"canBeCancelled"`
	// CannotBeCancelledReason explains why it cannot be canceled.
	CannotBeCancelledReason string `json:"cannotBeCancelledReason"`
	// IsNecessaryResendDocumentation reports whether documents must be resent.
	IsNecessaryResendDocumentation bool `json:"isNecessaryResendDocumentation"`
}

// resourceID implements [hasResourceID].
func (d *PaymentDunning) resourceID() string { return d.ID }

// PaymentDunningCreate holds multipart parameters for requesting a payment
// dunning (POST /v3/paymentDunnings).
type PaymentDunningCreate struct {
	// Payment is the overdue payment identifier (required).
	Payment string
	// Type is the dunning type (required, e.g. "CREDIT_BUREAU").
	Type string
	// Description is an optional description.
	Description string
	// CustomerName is the debtor full name (required).
	CustomerName string
	// CustomerCPFCNPJ is the debtor CPF or CNPJ (required).
	CustomerCPFCNPJ string
	// CustomerPrimaryPhone is the debtor primary phone (required).
	CustomerPrimaryPhone string
	// CustomerSecondaryPhone is an optional secondary phone.
	CustomerSecondaryPhone string
	// CustomerPostalCode is the debtor postal code (required).
	CustomerPostalCode string
	// CustomerAddress is the debtor street address (required).
	CustomerAddress string
	// CustomerAddressNumber is the debtor street number (required).
	CustomerAddressNumber string
	// CustomerComplement is an optional address complement.
	CustomerComplement string
	// CustomerProvince is the debtor neighborhood (required).
	CustomerProvince string
	// Documents holds optional supporting files streamed as multipart.
	Documents []UploadFile
}

// validate checks required fields on [PaymentDunningCreate].
func (in PaymentDunningCreate) validate() error {
	if strings.TrimSpace(in.Payment) == "" {
		return errors.New("asaas: payment dunning create requires payment")
	}
	if strings.TrimSpace(in.Type) == "" {
		return errors.New("asaas: payment dunning create requires type")
	}
	if strings.TrimSpace(in.CustomerName) == "" {
		return errors.New("asaas: payment dunning create requires customerName")
	}
	if strings.TrimSpace(in.CustomerCPFCNPJ) == "" {
		return errors.New("asaas: payment dunning create requires customerCpfCnpj")
	}
	return nil
}

// PaymentDunningListOptions configures pagination and filters for
// GET /v3/paymentDunnings.
type PaymentDunningListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// RequestStartDate filters by requestStartDate (YYYY-MM-DD).
	RequestStartDate Date
	// RequestEndDate filters by requestEndDate (YYYY-MM-DD).
	RequestEndDate Date
	// Status filters by dunning status.
	Status string
	// Type filters by dunning type.
	Type string
	// Payment filters by payment identifier.
	Payment string
}

// toQuery validates pagination bounds and encodes o into URL query parameters.
func (o PaymentDunningListOptions) toQuery() (url.Values, error) {
	q, err := o.ListOptions.toQuery()
	if err != nil {
		return nil, err
	}
	setDateIfValid(q, "requestStartDate", o.RequestStartDate)
	setDateIfValid(q, "requestEndDate", o.RequestEndDate)
	setIfNonEmpty(q, "status", o.Status)
	setIfNonEmpty(q, "type", o.Type)
	setIfNonEmpty(q, "payment", o.Payment)
	return q, nil
}

// PaymentDunningTypeSimulation holds fee and eligibility for one dunning type.
type PaymentDunningTypeSimulation struct {
	// Type is the dunning type.
	Type string `json:"type"`
	// IsAllowed reports whether this dunning type is allowed.
	IsAllowed bool `json:"isAllowed"`
	// NotAllowedReason explains why it is not allowed, if any.
	NotAllowedReason string `json:"notAllowedReason"`
	// FeeValue is the fee in BRL.
	FeeValue *Money `json:"feeValue"`
	// NetValue is the net value in BRL.
	NetValue *Money `json:"netValue"`
	// StartDate is the estimated start date.
	StartDate string `json:"startDate"`
}

// PaymentDunningSimulateResponse holds simulation results for a payment
// (POST /v3/paymentDunnings/simulate).
type PaymentDunningSimulateResponse struct {
	// Payment is the simulated payment identifier.
	Payment string `json:"payment"`
	// Value is the payment amount in BRL.
	Value Money `json:"value"`
	// TypeSimulations lists eligibility and fees per dunning type.
	TypeSimulations []PaymentDunningTypeSimulation `json:"typeSimulations"`
}

// PaymentDunningAvailablePayment describes an overdue payment eligible for
// dunning (GET /v3/paymentDunnings/paymentsAvailableForDunning).
type PaymentDunningAvailablePayment struct {
	// Payment is the payment identifier.
	Payment string `json:"payment"`
	// Customer is the customer identifier.
	Customer string `json:"customer"`
	// Value is the payment amount in BRL.
	Value Money `json:"value"`
	// Status is the payment status.
	Status PaymentStatus `json:"status"`
	// BillingType is the payment method.
	BillingType BillingType `json:"billingType"`
	// DueDate is the due date string.
	DueDate string `json:"dueDate"`
	// TypeSimulations lists available dunning types and fees.
	TypeSimulations []PaymentDunningTypeSimulation `json:"typeSimulations"`
}

// PaymentDunningHistoryEvent represents one event in a dunning's history
// (GET /v3/paymentDunnings/{id}/history).
type PaymentDunningHistoryEvent struct {
	// Status is the event status.
	Status string `json:"status"`
	// Description describes the event.
	Description string `json:"description"`
	// EventDate is the event timestamp.
	EventDate string `json:"eventDate"`
}

// PaymentDunningPartialPayment represents a partial payment received during a
// dunning (GET /v3/paymentDunnings/{id}/partialPayments).
type PaymentDunningPartialPayment struct {
	// Value is the received amount in BRL.
	Value Money `json:"value"`
	// Description is the payment description.
	Description string `json:"description"`
	// PaymentDate is the payment date string.
	PaymentDate string `json:"paymentDate"`
}

// DunningsService provides operations on Asaas payment dunnings
// (/v3/paymentDunnings). It is safe for concurrent use.
type DunningsService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}

// Get retrieves a single [PaymentDunning] by id (GET /v3/paymentDunnings/{id}).
func (s *DunningsService) Get(ctx context.Context, id string) (PaymentDunning, *Response, error) {
	var out PaymentDunning
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"paymentDunnings", id},
	}, &out)
	if err != nil {
		return PaymentDunning{}, resp, err
	}
	return out, resp, nil
}

// List retrieves a [Page] of [PaymentDunning] resources
// (GET /v3/paymentDunnings).
func (s *DunningsService) List(ctx context.Context, opts PaymentDunningListOptions) (Page[PaymentDunning], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[PaymentDunning]{}, nil, err
	}
	var out Page[PaymentDunning]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"paymentDunnings"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[PaymentDunning]{}, resp, err
	}
	return out, resp, nil
}

// All returns a lazy [iter.Seq2] iterator over all [PaymentDunning] resources.
func (s *DunningsService) All(ctx context.Context, opts PaymentDunningListOptions) iter.Seq2[PaymentDunning, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, pageOpts ListOptions) (Page[PaymentDunning], error) {
		cur := opts
		cur.ListOptions = pageOpts
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// Create requests a payment dunning as multipart/form-data
// (POST /v3/paymentDunnings). Because this operation incurs fees and registers
// credit bureau dunning, it is never retried automatically on 5xx or dropped
// connections.
func (s *DunningsService) Create(ctx context.Context, in PaymentDunningCreate) (PaymentDunning, *Response, error) {
	if err := in.validate(); err != nil {
		return PaymentDunning{}, nil, err
	}
	fields := []uploadField{
		{name: "payment", value: in.Payment},
		{name: "type", value: in.Type},
		{name: "customerName", value: in.CustomerName},
		{name: "customerCpfCnpj", value: in.CustomerCPFCNPJ},
		{name: "customerPrimaryPhone", value: in.CustomerPrimaryPhone},
		{name: "customerPostalCode", value: in.CustomerPostalCode},
		{name: "customerAddress", value: in.CustomerAddress},
		{name: "customerAddressNumber", value: in.CustomerAddressNumber},
		{name: "customerProvince", value: in.CustomerProvince},
	}
	if in.Description != "" {
		fields = append(fields, uploadField{name: "description", value: in.Description})
	}
	if in.CustomerSecondaryPhone != "" {
		fields = append(fields, uploadField{name: "customerSecondaryPhone", value: in.CustomerSecondaryPhone})
	}
	if in.CustomerComplement != "" {
		fields = append(fields, uploadField{name: "customerComplement", value: in.CustomerComplement})
	}
	files := make([]UploadFile, len(in.Documents))
	for i, f := range in.Documents {
		if f.FieldName == "" {
			f.FieldName = "documents"
		}
		files[i] = f
	}
	var out PaymentDunning
	resp, err := s.client.doMultipart(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"paymentDunnings"},
	}, uploadForm{fields: fields, files: files}, &out)
	if err != nil {
		return PaymentDunning{}, resp, err
	}
	return out, resp, nil
}

// Simulate simulates dunning fees for paymentID
// (POST /v3/paymentDunnings/simulate). It is never retried automatically.
func (s *DunningsService) Simulate(ctx context.Context, paymentID string) (PaymentDunningSimulateResponse, *Response, error) {
	if strings.TrimSpace(paymentID) == "" {
		return PaymentDunningSimulateResponse{}, nil, errors.New("asaas: dunning simulate requires payment")
	}
	var out PaymentDunningSimulateResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"paymentDunnings", "simulate"},
		query:        url.Values{"payment": []string{paymentID}},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return PaymentDunningSimulateResponse{}, resp, err
	}
	return out, resp, nil
}

// Cancel cancels a dunning (POST /v3/paymentDunnings/{id}/cancel). It is never
// retried automatically.
func (s *DunningsService) Cancel(ctx context.Context, id string) (PaymentDunning, *Response, error) {
	var out PaymentDunning
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"paymentDunnings", id, "cancel"},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return PaymentDunning{}, resp, err
	}
	return out, resp, nil
}

// ResendDocuments uploads replacement supporting documents for dunning id
// (POST /v3/paymentDunnings/{id}/documents). It is never retried automatically.
func (s *DunningsService) ResendDocuments(ctx context.Context, id string, documents []UploadFile) (PaymentDunning, *Response, error) {
	if len(documents) == 0 {
		return PaymentDunning{}, nil, errors.New("asaas: dunning resend documents requires at least one file")
	}
	files := make([]UploadFile, len(documents))
	for i, f := range documents {
		if f.FieldName == "" {
			f.FieldName = "documents"
		}
		files[i] = f
	}
	var out PaymentDunning
	resp, err := s.client.doMultipart(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"paymentDunnings", id, "documents"},
	}, uploadForm{files: files}, &out)
	if err != nil {
		return PaymentDunning{}, resp, err
	}
	return out, resp, nil
}

// ListAvailablePayments lists overdue payments eligible for dunning
// (GET /v3/paymentDunnings/paymentsAvailableForDunning).
func (s *DunningsService) ListAvailablePayments(ctx context.Context, opts ListOptions) (Page[PaymentDunningAvailablePayment], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[PaymentDunningAvailablePayment]{}, nil, err
	}
	var out Page[PaymentDunningAvailablePayment]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"paymentDunnings", "paymentsAvailableForDunning"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[PaymentDunningAvailablePayment]{}, resp, err
	}
	return out, resp, nil
}

// ListHistory lists lifecycle events for dunning id
// (GET /v3/paymentDunnings/{id}/history).
func (s *DunningsService) ListHistory(ctx context.Context, id string, opts ListOptions) (Page[PaymentDunningHistoryEvent], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[PaymentDunningHistoryEvent]{}, nil, err
	}
	var out Page[PaymentDunningHistoryEvent]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"paymentDunnings", id, "history"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[PaymentDunningHistoryEvent]{}, resp, err
	}
	return out, resp, nil
}

// ListPartialPayments lists partial payments received for dunning id
// (GET /v3/paymentDunnings/{id}/partialPayments).
func (s *DunningsService) ListPartialPayments(ctx context.Context, id string, opts ListOptions) (Page[PaymentDunningPartialPayment], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[PaymentDunningPartialPayment]{}, nil, err
	}
	var out Page[PaymentDunningPartialPayment]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"paymentDunnings", id, "partialPayments"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[PaymentDunningPartialPayment]{}, resp, err
	}
	return out, resp, nil
}
