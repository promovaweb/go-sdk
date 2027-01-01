package asaas

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
)

// BillStatus identifies the lifecycle state of a bill payment.
type BillStatus string

// Known [BillStatus] values accepted and returned by the Asaas API.
const (
	// BillStatusPending indicates a bill payment awaiting execution.
	BillStatusPending BillStatus = "PENDING"
	// BillStatusBankProcessing indicates a bill sent to the bank.
	BillStatusBankProcessing BillStatus = "BANK_PROCESSING"
	// BillStatusPaid indicates a settled bill payment.
	BillStatusPaid BillStatus = "PAID"
	// BillStatusFailed indicates a failed bill payment.
	BillStatusFailed BillStatus = "FAILED"
	// BillStatusCancelled indicates a canceled bill payment.
	BillStatusCancelled BillStatus = "CANCELLED"
	// BillStatusRefunded indicates a refunded bill payment.
	BillStatusRefunded BillStatus = "REFUNDED"
	// BillStatusAwaitingCheckoutRiskAnalysisRequest indicates risk review pending.
	BillStatusAwaitingCheckoutRiskAnalysisRequest BillStatus = "AWAITING_CHECKOUT_RISK_ANALYSIS_REQUEST"
)

// Bill represents an Asaas bill payment (/v3/bill).
type Bill struct {
	// Object is the Asaas resource type ("bill").
	Object string `json:"object"`
	// ID is the unique bill payment identifier.
	ID string `json:"id"`
	// Status is the current bill payment status.
	Status BillStatus `json:"status"`
	// Value is the paid amount in BRL.
	Value Money `json:"value"`
	// Discount is the discount amount in BRL.
	Discount *Money `json:"discount"`
	// Interest is the interest amount in BRL.
	Interest *Money `json:"interest"`
	// Fine is the fine amount in BRL.
	Fine *Money `json:"fine"`
	// IdentificationField is the boleto digitable line.
	IdentificationField string `json:"identificationField"`
	// DueDate is the bill due date (YYYY-MM-DD).
	DueDate Date `json:"dueDate"`
	// ScheduleDate is the scheduled payment date (YYYY-MM-DD).
	ScheduleDate Date `json:"scheduleDate"`
	// PaymentDate is the actual payment date (YYYY-MM-DD).
	PaymentDate Date `json:"paymentDate"`
	// Fee is the bill payment fee in BRL.
	Fee *Money `json:"fee"`
	// Description is the bill payment description.
	Description string `json:"description"`
	// CompanyName is the beneficiary company name.
	CompanyName string `json:"companyName"`
	// TransactionReceiptURL is the receipt URL.
	TransactionReceiptURL string `json:"transactionReceiptUrl"`
	// CanBeCancelled reports whether the bill payment can be canceled.
	CanBeCancelled bool `json:"canBeCancelled"`
	// ExternalReference is the caller's external identifier.
	ExternalReference string `json:"externalReference"`
	// FailReasons lists failure reasons, if any.
	FailReasons []string `json:"failReasons"`
}

// resourceID implements [hasResourceID].
func (b *Bill) resourceID() string { return b.ID }

// BillCreate holds parameters for creating a bill payment (POST /v3/bill).
type BillCreate struct {
	// IdentificationField is the boleto digitable line (required).
	IdentificationField string `json:"identificationField"`
	// ScheduleDate sets the scheduled payment date (YYYY-MM-DD).
	ScheduleDate *Date `json:"scheduleDate,omitempty"`
	// Description is an optional note.
	Description *string `json:"description,omitempty"`
	// Discount is the discount amount in BRL.
	Discount *Money `json:"discount,omitempty"`
	// Interest is the interest amount in BRL.
	Interest *Money `json:"interest,omitempty"`
	// Fine is the fine amount in BRL.
	Fine *Money `json:"fine,omitempty"`
	// DueDate overrides the due date (YYYY-MM-DD).
	DueDate *Date `json:"dueDate,omitempty"`
	// Value overrides the amount in BRL when allowed.
	Value *Money `json:"value,omitempty"`
	// ExternalReference is the caller's external identifier.
	ExternalReference *string `json:"externalReference,omitempty"`
}

// validate checks required fields on [BillCreate].
func (in BillCreate) validate() error {
	if strings.TrimSpace(in.IdentificationField) == "" {
		return errors.New("asaas: bill create requires identificationField")
	}
	return nil
}

// BillSimulateRequest holds parameters for simulating a bill payment
// (POST /v3/bill/simulate).
type BillSimulateRequest struct {
	// IdentificationField is the boleto digitable line.
	IdentificationField *string `json:"identificationField,omitempty"`
	// BarCode is the numeric barcode.
	BarCode *string `json:"barCode,omitempty"`
}

// BillBankSlipInfo holds beneficiary and value details returned by
// POST /v3/bill/simulate. Formatting, logging, and public JSON marshaling
// redact third-party beneficiary document and name.
type BillBankSlipInfo struct {
	// IdentificationField is the digitable line.
	IdentificationField string `json:"identificationField"`
	// Value is the payable amount in BRL.
	Value *Money `json:"value"`
	// DueDate is the due date (YYYY-MM-DD).
	DueDate Date `json:"dueDate"`
	// CompanyName is the company name.
	CompanyName string `json:"companyName"`
	// Bank is the issuing bank code.
	Bank string `json:"bank"`
	// BeneficiaryCPFCNPJ is the beneficiary CPF or CNPJ.
	BeneficiaryCPFCNPJ string `json:"beneficiaryCpfCnpj"`
	// BeneficiaryName is the beneficiary name.
	BeneficiaryName string `json:"beneficiaryName"`
	// AllowChangeValue reports whether the amount can be modified.
	AllowChangeValue bool `json:"allowChangeValue"`
	// MinValue is the minimum allowed amount in BRL.
	MinValue *Money `json:"minValue"`
	// MaxValue is the maximum allowed amount in BRL.
	MaxValue *Money `json:"maxValue"`
	// DiscountValue is the discount amount in BRL.
	DiscountValue *Money `json:"discountValue"`
	// InterestValue is the interest amount in BRL.
	InterestValue *Money `json:"interestValue"`
	// FineValue is the fine amount in BRL.
	FineValue *Money `json:"fineValue"`
	// OriginalValue is the original face value in BRL.
	OriginalValue *Money `json:"originalValue"`
	// TotalDiscountValue is the total discount in BRL.
	TotalDiscountValue *Money `json:"totalDiscountValue"`
	// TotalAdditionalValue is total interest + fine in BRL.
	TotalAdditionalValue *Money `json:"totalAdditionalValue"`
	// IsOverdue reports whether the bill is past due.
	IsOverdue bool `json:"isOverdue"`
	// TotalPaidValue is the total payable value in BRL.
	TotalPaidValue *Money `json:"totalPaidValue"`
}

// String redacts beneficiary identity.
func (BillBankSlipInfo) String() string { return redactedValue }

// GoString redacts beneficiary identity in %#v formatting.
func (BillBankSlipInfo) GoString() string { return "asaas.BillBankSlipInfo{" + redactedValue + "}" }

// Format redacts beneficiary identity for all fmt verbs.
func (BillBankSlipInfo) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts beneficiary identity in slog output.
func (BillBankSlipInfo) LogValue() slog.Value { return slog.StringValue(redactedValue) }

// BillSimulateResponse holds the simulation result returned by
// POST /v3/bill/simulate.
type BillSimulateResponse struct {
	// MinimumScheduleDate is the earliest date the bill can be scheduled (YYYY-MM-DD).
	MinimumScheduleDate Date `json:"minimumScheduleDate"`
	// Fee is the bill payment fee in BRL.
	Fee *Money `json:"fee"`
	// BankSlipInfo holds decoded boleto details.
	BankSlipInfo *BillBankSlipInfo `json:"bankSlipInfo"`
}

// BillListOptions configures pagination and status filtering for listing bill
// payments (GET /v3/bill).
type BillListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// Status filters by bill payment status.
	Status BillStatus
}

// toQuery validates pagination bounds and encodes o into URL query parameters.
func (o BillListOptions) toQuery() (url.Values, error) {
	q, err := o.ListOptions.toQuery()
	if err != nil {
		return nil, err
	}
	setIfNonEmpty(q, "status", string(o.Status))
	return q, nil
}

// BillsService provides operations for paying and managing bills (/v3/bill).
// It is safe for concurrent use.
type BillsService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}

// Get retrieves a single [Bill] by id (GET /v3/bill/{id}).
func (s *BillsService) Get(ctx context.Context, id string) (Bill, *Response, error) {
	var out Bill
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"bill", id},
	}, &out)
	if err != nil {
		return Bill{}, resp, err
	}
	return out, resp, nil
}

// List retrieves a [Page] of [Bill] resources (GET /v3/bill).
func (s *BillsService) List(ctx context.Context, opts BillListOptions) (Page[Bill], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[Bill]{}, nil, err
	}
	var out Page[Bill]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"bill"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[Bill]{}, resp, err
	}
	return out, resp, nil
}

// All returns a lazy [iter.Seq2] iterator over all [Bill] resources matching
// opts.
func (s *BillsService) All(ctx context.Context, opts BillListOptions) iter.Seq2[Bill, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, pageOpts ListOptions) (Page[Bill], error) {
		cur := opts
		cur.ListOptions = pageOpts
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// Create pays or schedules a bill (POST /v3/bill). Because this operation
// moves money, it is never retried automatically on 5xx or dropped connections.
func (s *BillsService) Create(ctx context.Context, in BillCreate) (Bill, *Response, error) {
	if err := in.validate(); err != nil {
		return Bill{}, nil, err
	}
	var out Bill
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"bill"},
		body:         in,
	}, &out)
	if err != nil {
		return Bill{}, resp, err
	}
	return out, resp, nil
}

// Simulate simulates paying a bill by digitable line or barcode
// (POST /v3/bill/simulate). It is never retried automatically.
func (s *BillsService) Simulate(ctx context.Context, in BillSimulateRequest) (BillSimulateResponse, *Response, error) {
	var out BillSimulateResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"bill", "simulate"},
		body:         in,
	}, &out)
	if err != nil {
		return BillSimulateResponse{}, resp, err
	}
	return out, resp, nil
}

// Cancel cancels a pending or scheduled bill payment
// (POST /v3/bill/{id}/cancel). It is never retried automatically.
func (s *BillsService) Cancel(ctx context.Context, id string) (Bill, *Response, error) {
	var out Bill
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"bill", id, "cancel"},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return Bill{}, resp, err
	}
	return out, resp, nil
}
