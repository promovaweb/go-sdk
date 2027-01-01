package eduzz

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// FiscalDocumentStatus identifies the processing status of a fiscal document.
type FiscalDocumentStatus string

// Documented [FiscalDocumentStatus] values.
const (
	// FiscalDocumentStatusNew indicates a newly generated fiscal document.
	FiscalDocumentStatusNew FiscalDocumentStatus = "new"
	// FiscalDocumentStatusPending indicates a pending fiscal document.
	FiscalDocumentStatusPending FiscalDocumentStatus = "pending"
	// FiscalDocumentStatusWaitingDocument indicates a fiscal document awaiting info.
	FiscalDocumentStatusWaitingDocument FiscalDocumentStatus = "waitingDocument"
	// FiscalDocumentStatusCanceled indicates a canceled fiscal document.
	FiscalDocumentStatusCanceled FiscalDocumentStatus = "canceled"
	// FiscalDocumentStatusProcessed indicates a processed fiscal document.
	FiscalDocumentStatusProcessed FiscalDocumentStatus = "processed"
	// FiscalDocumentStatusApproved indicates an approved fiscal document.
	FiscalDocumentStatusApproved FiscalDocumentStatus = "approved"
	// FiscalDocumentStatusFileGenerated indicates a generated fiscal file.
	FiscalDocumentStatusFileGenerated FiscalDocumentStatus = "fileGenerated"
	// FiscalDocumentStatusProcessing indicates a fiscal document in processing.
	FiscalDocumentStatusProcessing FiscalDocumentStatus = "processing"
	// FiscalDocumentStatusDeleted indicates a deleted fiscal document.
	FiscalDocumentStatusDeleted FiscalDocumentStatus = "deleted"
)

// FinancialStatementEntry represents one entry returned by
// GET /myeduzz/v2/financial/statement.
type FinancialStatementEntry struct {
	// ID is the statement entry identifier.
	ID string `json:"id"`
	// CreditDate is the timestamp when funds are credited.
	CreditDate string `json:"creditDate"`
	// Description describes the financial movement.
	Description string `json:"description"`
	// SaleID is the associated sale identifier, if any.
	SaleID string `json:"saleId"`
	// Type is the movement category (sale, refund, bonus, fee, etc.).
	Type string `json:"type"`
	// Value is the exact monetary amount.
	Value Money `json:"value"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListFinancialStatementOptions filters GET /myeduzz/v2/financial/statement.
type ListFinancialStatementOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// StartDate is the required inclusive start timestamp (formatted in UTC Z).
	StartDate time.Time
	// EndDate is the required inclusive end timestamp (formatted in UTC Z).
	EndDate time.Time
	// SaleID filters entries by a specific sale ID.
	SaleID int64
}

// toQuery encodes opts into URL query parameters.
func (o ListFinancialStatementOptions) toQuery() url.Values {
	q := url.Values{}
	o.applyToQuery(q)
	if !o.StartDate.IsZero() {
		q.Set("startDate", FormatUTC(o.StartDate))
	}
	if !o.EndDate.IsZero() {
		q.Set("endDate", FormatUTC(o.EndDate))
	}
	if o.SaleID > 0 {
		q.Set("saleId", strconv.FormatInt(o.SaleID, 10))
	}
	return q
}

// ListFinancialStatement returns a paginated financial statement
// (GET /myeduzz/v2/financial/statement).
func (s *MyEduzzService) ListFinancialStatement(ctx context.Context, opts ListFinancialStatementOptions) (Page[FinancialStatementEntry], *Response, error) {
	var out Page[FinancialStatementEntry]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"myeduzz", "v2", "financial", "statement"},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return Page[FinancialStatementEntry]{}, resp, err
	}
	return out, resp, nil
}

// FinancialStatementIter returns an iterator over all financial statement entries.
func (s *MyEduzzService) FinancialStatementIter(ctx context.Context, opts ListFinancialStatementOptions) iter.Seq2[FinancialStatementEntry, error] {
	return paginate(ctx, opts.PageOptions, func(ctx context.Context, po PageOptions) (Page[FinancialStatementEntry], error) {
		cur := opts
		cur.PageOptions = po
		page, _, err := s.ListFinancialStatement(ctx, cur)
		return page, err
	})
}

// TransferBankAccount describes the destination bank account of a [Transfer].
type TransferBankAccount struct {
	// Type is the account kind ("checkingAccount" or "savingsAccount").
	Type string `json:"type,omitempty"`
	// BankCode is the bank institution code.
	BankCode string `json:"bankCode"`
	// Agency is the bank branch number.
	Agency string `json:"agency"`
	// Account is the bank account number.
	Account string `json:"account"`
}

// Transfer represents a bank transfer returned by
// GET /myeduzz/v1/financial/transfers.
type Transfer struct {
	// ID is the transfer identifier.
	ID string `json:"id"`
	// Value is the exact transferred amount.
	Value Money `json:"value"`
	// RequestedAt is when the transfer was requested.
	RequestedAt string `json:"requestedAt,omitempty"`
	// CompletedAt is when the transfer completed.
	CompletedAt string `json:"completedAt,omitempty"`
	// CreatedAt is when the transfer record was created.
	CreatedAt string `json:"createdAt"`
	// Status is the current transfer status.
	Status string `json:"status"`
	// Details holds optional status details or bank message.
	Details string `json:"details,omitempty"`
	// BankAccount describes the destination bank account.
	BankAccount TransferBankAccount `json:"bankAccount"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListTransfers returns a paginated page of transfers
// (GET /myeduzz/v1/financial/transfers).
func (s *MyEduzzService) ListTransfers(ctx context.Context, opts PageOptions) (Page[Transfer], *Response, error) {
	q := url.Values{}
	opts.applyToQuery(q)
	var out Page[Transfer]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"myeduzz", "v1", "financial", "transfers"},
		query:        q,
	}, &out)
	if err != nil {
		return Page[Transfer]{}, resp, err
	}
	return out, resp, nil
}

// TransfersIter returns an iterator over all transfers across pages.
func (s *MyEduzzService) TransfersIter(ctx context.Context, opts PageOptions) iter.Seq2[Transfer, error] {
	return paginate(ctx, opts, func(ctx context.Context, po PageOptions) (Page[Transfer], error) {
		page, _, err := s.ListTransfers(ctx, po)
		return page, err
	})
}

// FiscalCodeDescription holds a tax code and its description.
type FiscalCodeDescription struct {
	// Code is the fiscal code.
	Code string `json:"code"`
	// Description is the human-readable description.
	Description string `json:"description"`
}

// FiscalTaxation holds NBS, tax classification, and operation indicator fields
// on buyer fiscal documents.
type FiscalTaxation struct {
	// NBS is the Brazilian Service Nomenclature entry.
	NBS FiscalCodeDescription `json:"nbs"`
	// TaxClassification is the tax classification entry.
	TaxClassification FiscalCodeDescription `json:"taxClassification"`
	// OperationIndicator is the fiscal operation indicator entry.
	OperationIndicator FiscalCodeDescription `json:"operationIndicator"`
}

// FiscalDocumentInfo holds core metadata of a fiscal document.
type FiscalDocumentInfo struct {
	// ID is the fiscal document identifier.
	ID string `json:"id"`
	// Name is the document name.
	Name string `json:"name"`
	// Status is the current fiscal document status.
	Status FiscalDocumentStatus `json:"status"`
	// Type is the fiscal document type.
	Type string `json:"type"`
	// BaseValue is the base monetary value.
	BaseValue Money `json:"baseValue"`
	// EmissionDate is the emission timestamp.
	EmissionDate string `json:"emissionDate"`
	// ReferenceDate is the reference timestamp.
	ReferenceDate string `json:"referenceDate"`
	// ProcessingDate is the processing timestamp.
	ProcessingDate string `json:"processingDate"`
	// FileStatus is the file generation status (present on affiliate documents).
	FileStatus string `json:"fileStatus,omitempty"`
	// TaxBase is the exact tax base amount (present on affiliate documents).
	TaxBase Decimal `json:"taxBase,omitzero"`
	// BasePercent is the exact base percentage (present on affiliate documents).
	BasePercent Decimal `json:"basePercent,omitzero"`
	// TaxValue is the tax monetary amount (present on affiliate documents).
	TaxValue *Money `json:"taxValue,omitzero"`
	// Taxation holds tax classification codes (present on buyer documents).
	Taxation *FiscalTaxation `json:"taxation,omitzero"`
}

// FiscalAddress represents an address on a fiscal source, destination, or client.
type FiscalAddress struct {
	// Street is the street name.
	Street string `json:"street,omitempty"`
	// Number is the street number.
	Number string `json:"number,omitempty"`
	// Complement is the address complement.
	Complement string `json:"complement,omitempty"`
	// District is the district (used by source and destination).
	District string `json:"district,omitempty"`
	// Neighborhood is the neighborhood (used by client).
	Neighborhood string `json:"neighborhood,omitempty"`
	// ZipCode is the postal code.
	ZipCode string `json:"zipCode,omitempty"`
	// CountryForeign is the foreign country name, if applicable.
	CountryForeign string `json:"countryForeign,omitempty"`
	// City is the city name.
	City string `json:"city,omitempty"`
	// UF is the Brazilian state code (used by source and destination).
	UF string `json:"uf,omitempty"`
	// State is the state code or name (used by client).
	State string `json:"state,omitempty"`
	// Country is the country name or code.
	Country string `json:"country,omitempty"`
}

// FiscalSource describes the issuing party of a fiscal document.
type FiscalSource struct {
	// TaxType is the tax regime type.
	TaxType string `json:"taxType,omitempty"`
	// CompanyName is the legal company name.
	CompanyName string `json:"companyName"`
	// Document is the tax identifier (CPF/CNPJ).
	Document string `json:"document"`
	// IE is the state registration number.
	IE string `json:"ie"`
	// IM is the municipal registration number.
	IM string `json:"im,omitempty"`
	// Email is the contact email.
	Email string `json:"email"`
	// Tel is the primary landline phone.
	Tel string `json:"tel,omitempty"`
	// Tel2 is the secondary landline phone.
	Tel2 string `json:"tel2"`
	// Cell is the mobile phone.
	Cell string `json:"cell,omitempty"`
	// Address is the issuer address.
	Address FiscalAddress `json:"address"`
}

// FiscalDestination describes the recipient company of a fiscal document.
type FiscalDestination struct {
	// CompanyName is the recipient company name.
	CompanyName string `json:"companyName"`
	// TaxType is the tax regime type.
	TaxType string `json:"taxType"`
	// TaxID is the recipient tax identifier.
	TaxID string `json:"taxId"`
	// IE is the state registration number.
	IE string `json:"ie"`
	// IM is the municipal registration number.
	IM string `json:"im,omitempty"`
	// Email is the contact email.
	Email string `json:"email"`
	// Tel is the primary landline phone.
	Tel string `json:"tel,omitempty"`
	// Tel2 is the secondary landline phone.
	Tel2 string `json:"tel2,omitempty"`
	// Cell is the mobile phone.
	Cell string `json:"cell"`
	// Address is the recipient address.
	Address FiscalAddress `json:"address"`
}

// FiscalSale describes the sale linked to a fiscal document.
type FiscalSale struct {
	// ID is the sale identifier.
	ID string `json:"id"`
	// PaymentDate is the payment timestamp.
	PaymentDate string `json:"paymentDate"`
	// Total is the sale total amount.
	Total Money `json:"total"`
}

// FiscalClient describes the buyer/client linked to a fiscal document.
type FiscalClient struct {
	// ID is the client identifier.
	ID string `json:"id"`
	// Name is the client name.
	Name string `json:"name"`
	// Document is the client tax document.
	Document string `json:"document"`
	// Email is the client email.
	Email string `json:"email"`
	// Tel is the landline phone (used on affiliate fiscal documents).
	Tel string `json:"tel,omitempty"`
	// Tel2 is the secondary landline phone (used on affiliate fiscal documents).
	Tel2 string `json:"tel2,omitempty"`
	// Cell is the mobile phone (used on affiliate fiscal documents).
	Cell string `json:"cell,omitempty"`
	// Telephone is the landline phone (used on buyer fiscal documents).
	Telephone string `json:"telephone,omitempty"`
	// Telephone2 is the secondary landline phone (used on buyer fiscal documents).
	Telephone2 string `json:"telephone2,omitempty"`
	// Cellphone is the mobile phone (used on buyer fiscal documents).
	Cellphone string `json:"cellphone,omitempty"`
	// Address is the client address.
	Address FiscalAddress `json:"address"`
}

// FiscalDocument is the central fiscal document type returned by both
// ListBuyerFiscalDocuments and ListAffiliateFiscalDocuments.
type FiscalDocument struct {
	// Document holds fiscal document metadata and tax details.
	Document FiscalDocumentInfo `json:"document"`
	// Source describes the issuing party.
	Source FiscalSource `json:"source"`
	// Destination describes the destination party.
	Destination FiscalDestination `json:"destination"`
	// Sale describes the associated sale.
	Sale FiscalSale `json:"sale"`
	// Client describes the associated client.
	Client FiscalClient `json:"client"`
	// Product identifies the associated product.
	Product SubscriptionInvoiceProduct `json:"product"`
	// GeneratedByNewSystem reports whether the buyer document came from the new engine.
	GeneratedByNewSystem bool `json:"generatedByNewSystem,omitempty"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListFiscalDocumentsOptions filters buyer and affiliate fiscal document listings.
type ListFiscalDocumentsOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// StartDate is the required inclusive start timestamp (formatted in UTC Z).
	StartDate time.Time
	// EndDate is the required inclusive end timestamp (formatted in UTC Z).
	EndDate time.Time
	// Status filters by fiscal document status.
	Status FiscalDocumentStatus
	// Name filters by party name.
	Name string
	// Email filters by party email.
	Email string
	// SaleID filters by sale ID.
	SaleID string
	// ProductID filters by product ID.
	ProductID string
	// DocumentID filters by fiscal document ID.
	DocumentID string
}

// toQuery encodes opts into URL query parameters.
func (o ListFiscalDocumentsOptions) toQuery() url.Values {
	q := url.Values{}
	o.applyToQuery(q)
	if !o.StartDate.IsZero() {
		q.Set("startDate", FormatUTC(o.StartDate))
	}
	if !o.EndDate.IsZero() {
		q.Set("endDate", FormatUTC(o.EndDate))
	}
	if o.Status != "" {
		q.Set("status", string(o.Status))
	}
	if o.Name != "" {
		q.Set("name", o.Name)
	}
	if o.Email != "" {
		q.Set("email", o.Email)
	}
	if o.SaleID != "" {
		q.Set("saleId", o.SaleID)
	}
	if o.ProductID != "" {
		q.Set("productId", o.ProductID)
	}
	if o.DocumentID != "" {
		q.Set("documentId", o.DocumentID)
	}
	return q
}

// ChangeFiscalDocumentStatusInput is the request payload for changing a fiscal
// document status.
type ChangeFiscalDocumentStatusInput struct {
	// Status is the new fiscal document status.
	Status FiscalDocumentStatus `json:"status"`
}

// FiscalDocumentStatusResult is the response returned when changing a fiscal
// document status.
type FiscalDocumentStatusResult struct {
	// Updated reports whether the status was updated.
	Updated bool `json:"updated"`
}

// ListBuyerFiscalDocuments returns a paginated page of buyer fiscal documents
// (GET /myeduzz/v1/financial/buyer/fiscal-documents).
func (s *MyEduzzService) ListBuyerFiscalDocuments(ctx context.Context, opts ListFiscalDocumentsOptions) (Page[FiscalDocument], *Response, error) {
	var out Page[FiscalDocument]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"myeduzz", "v1", "financial", "buyer", "fiscal-documents"},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return Page[FiscalDocument]{}, resp, err
	}
	return out, resp, nil
}

// BuyerFiscalDocumentsIter returns an iterator over buyer fiscal documents.
func (s *MyEduzzService) BuyerFiscalDocumentsIter(ctx context.Context, opts ListFiscalDocumentsOptions) iter.Seq2[FiscalDocument, error] {
	return paginate(ctx, opts.PageOptions, func(ctx context.Context, po PageOptions) (Page[FiscalDocument], error) {
		cur := opts
		cur.PageOptions = po
		page, _, err := s.ListBuyerFiscalDocuments(ctx, cur)
		return page, err
	})
}

// ChangeBuyerFiscalDocumentStatus updates the status of a buyer fiscal document
// (PATCH /myeduzz/v1/financial/buyer/fiscal-documents/{id}/change-status).
func (s *MyEduzzService) ChangeBuyerFiscalDocumentStatus(ctx context.Context, id string, in ChangeFiscalDocumentStatusInput) (FiscalDocumentStatusResult, *Response, error) {
	if err := validatePathSegment(id); err != nil {
		return FiscalDocumentStatusResult{}, nil, err
	}
	var out FiscalDocumentStatusResult
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPatch,
		pathSegments:  []string{"myeduzz", "v1", "financial", "buyer", "fiscal-documents", id, "change-status"},
		body:          in,
		sideEffecting: true,
	}, &out)
	if err != nil {
		return FiscalDocumentStatusResult{}, resp, err
	}
	return out, resp, nil
}

// ListAffiliateFiscalDocuments returns a paginated page of affiliate fiscal
// documents (GET /myeduzz/v1/financial/affiliate/fiscal-documents).
func (s *MyEduzzService) ListAffiliateFiscalDocuments(ctx context.Context, opts ListFiscalDocumentsOptions) (Page[FiscalDocument], *Response, error) {
	var out Page[FiscalDocument]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"myeduzz", "v1", "financial", "affiliate", "fiscal-documents"},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return Page[FiscalDocument]{}, resp, err
	}
	return out, resp, nil
}

// AffiliateFiscalDocumentsIter returns an iterator over affiliate fiscal documents.
func (s *MyEduzzService) AffiliateFiscalDocumentsIter(ctx context.Context, opts ListFiscalDocumentsOptions) iter.Seq2[FiscalDocument, error] {
	return paginate(ctx, opts.PageOptions, func(ctx context.Context, po PageOptions) (Page[FiscalDocument], error) {
		cur := opts
		cur.PageOptions = po
		page, _, err := s.ListAffiliateFiscalDocuments(ctx, cur)
		return page, err
	})
}

// ChangeAffiliateFiscalDocumentStatus updates the status of an affiliate fiscal
// document (PATCH /myeduzz/v1/financial/affiliate/fiscal-documents/{id}/change-status).
func (s *MyEduzzService) ChangeAffiliateFiscalDocumentStatus(ctx context.Context, id string, in ChangeFiscalDocumentStatusInput) (FiscalDocumentStatusResult, *Response, error) {
	if err := validatePathSegment(id); err != nil {
		return FiscalDocumentStatusResult{}, nil, err
	}
	var out FiscalDocumentStatusResult
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPatch,
		pathSegments:  []string{"myeduzz", "v1", "financial", "affiliate", "fiscal-documents", id, "change-status"},
		body:          in,
		sideEffecting: true,
	}, &out)
	if err != nil {
		return FiscalDocumentStatusResult{}, resp, err
	}
	return out, resp, nil
}
