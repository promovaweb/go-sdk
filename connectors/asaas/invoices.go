package asaas

import (
	"context"
	"errors"
	"iter"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// Invoice represents a standalone fiscal invoice (/v3/invoices), sharing the
// exact same structure as [SubscriptionInvoice].
type Invoice = SubscriptionInvoice

// InvoiceCreate holds parameters for scheduling a fiscal invoice
// (POST /v3/invoices).
type InvoiceCreate struct {
	// Payment links the invoice to a payment identifier.
	Payment *string `json:"payment,omitempty"`
	// Installment links the invoice to an installment identifier.
	Installment *string `json:"installment,omitempty"`
	// Customer is the customer identifier (for standalone invoices).
	Customer *string `json:"customer,omitempty"`
	// ServiceDescription describes the billed service (required).
	ServiceDescription string `json:"serviceDescription"`
	// Observations holds notes printed on the invoice (required).
	Observations string `json:"observations"`
	// ExternalReference is the caller's external identifier.
	ExternalReference *string `json:"externalReference,omitempty"`
	// Value is the invoice gross amount in BRL (required).
	Value Money `json:"value"`
	// Deductions is the deductions amount in BRL (required).
	Deductions Money `json:"deductions"`
	// EffectiveDate is the scheduled issuance date in YYYY-MM-DD (required).
	EffectiveDate Date `json:"effectiveDate"`
	// MunicipalServiceID is the Asaas municipal service identifier.
	MunicipalServiceID *string `json:"municipalServiceId,omitempty"`
	// MunicipalServiceCode is the municipal service code.
	MunicipalServiceCode *string `json:"municipalServiceCode,omitempty"`
	// MunicipalServiceName is the municipal service description (required).
	MunicipalServiceName string `json:"municipalServiceName"`
	// UpdatePayment updates the linked payment value when true.
	UpdatePayment *bool `json:"updatePayment,omitempty"`
	// Taxes configures invoice tax rates (required).
	Taxes InvoiceTaxesInput `json:"taxes"`
}

// validate checks required fields on [InvoiceCreate].
func (in InvoiceCreate) validate() error {
	if strings.TrimSpace(in.ServiceDescription) == "" {
		return errors.New("asaas: invoice create requires serviceDescription")
	}
	if in.Value.Currency() == "" || in.Value.Minor() <= 0 {
		return errors.New("asaas: invoice create requires positive value")
	}
	if !in.EffectiveDate.IsValid() {
		return errors.New("asaas: invoice create requires valid effectiveDate")
	}
	return nil
}

// InvoiceUpdate holds fields to modify on a scheduled fiscal invoice
// (PUT /v3/invoices/{id}).
type InvoiceUpdate struct {
	// ServiceDescription replaces the service description when non-nil.
	ServiceDescription *string `json:"serviceDescription,omitempty"`
	// Observations replaces notes when non-nil.
	Observations *string `json:"observations,omitempty"`
	// ExternalReference replaces external reference when non-nil.
	ExternalReference *string `json:"externalReference,omitempty"`
	// Value updates the gross amount in BRL when non-nil.
	Value *Money `json:"value,omitempty"`
	// Deductions updates deductions in BRL when non-nil.
	Deductions *Money `json:"deductions,omitempty"`
	// EffectiveDate updates the effective date when non-nil.
	EffectiveDate *Date `json:"effectiveDate,omitempty"`
	// UpdatePayment updates the linked payment when non-nil.
	UpdatePayment *bool `json:"updatePayment,omitempty"`
	// Taxes updates tax rates when non-nil.
	Taxes *InvoiceTaxesInput `json:"taxes,omitempty"`
}

// InvoiceCancelRequest holds options for canceling an invoice
// (POST /v3/invoices/{id}/cancel).
type InvoiceCancelRequest struct {
	// CancelOnlyOnAsaas cancels only in Asaas without notifying the city hall.
	CancelOnlyOnAsaas *bool `json:"cancelOnlyOnAsaas,omitempty"`
}

// InvoiceListOptions configures pagination and filters for GET /v3/invoices.
type InvoiceListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// EffectiveDateFrom filters by effectiveDate[Ge].
	EffectiveDateFrom Date
	// EffectiveDateTo filters by effectiveDate[Le].
	EffectiveDateTo Date
	// Payment filters by payment identifier.
	Payment string
	// Installment filters by installment identifier.
	Installment string
	// ExternalReference filters by external reference.
	ExternalReference string
	// Status filters by invoice status.
	Status InvoiceStatus
	// Customer filters by customer identifier.
	Customer string
}

// toQuery validates pagination bounds and encodes o into URL query parameters.
func (o InvoiceListOptions) toQuery() (url.Values, error) {
	q, err := o.ListOptions.toQuery()
	if err != nil {
		return nil, err
	}
	setDateIfValid(q, "effectiveDate[Ge]", o.EffectiveDateFrom)
	setDateIfValid(q, "effectiveDate[Le]", o.EffectiveDateTo)
	setIfNonEmpty(q, "payment", o.Payment)
	setIfNonEmpty(q, "installment", o.Installment)
	setIfNonEmpty(q, "externalReference", o.ExternalReference)
	setIfNonEmpty(q, "status", string(o.Status))
	setIfNonEmpty(q, "customer", o.Customer)
	return q, nil
}

// InvoicesService provides operations on Asaas fiscal invoices (/v3/invoices).
// It is safe for concurrent use.
type InvoicesService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}

// Get retrieves a single [Invoice] by id (GET /v3/invoices/{id}).
func (s *InvoicesService) Get(ctx context.Context, id string) (Invoice, *Response, error) {
	var out Invoice
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"invoices", id},
	}, &out)
	if err != nil {
		return Invoice{}, resp, err
	}
	return out, resp, nil
}

// List retrieves a [Page] of [Invoice] resources (GET /v3/invoices).
func (s *InvoicesService) List(ctx context.Context, opts InvoiceListOptions) (Page[Invoice], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[Invoice]{}, nil, err
	}
	var out Page[Invoice]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"invoices"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[Invoice]{}, resp, err
	}
	return out, resp, nil
}

// All returns a lazy [iter.Seq2] iterator over all [Invoice] resources.
func (s *InvoicesService) All(ctx context.Context, opts InvoiceListOptions) iter.Seq2[Invoice, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, pageOpts ListOptions) (Page[Invoice], error) {
		cur := opts
		cur.ListOptions = pageOpts
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// Create schedules a new fiscal invoice (POST /v3/invoices). It is never
// retried automatically.
func (s *InvoicesService) Create(ctx context.Context, in InvoiceCreate) (Invoice, *Response, error) {
	if err := in.validate(); err != nil {
		return Invoice{}, nil, err
	}
	var out Invoice
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"invoices"},
		body:         in,
	}, &out)
	if err != nil {
		return Invoice{}, resp, err
	}
	return out, resp, nil
}

// Update modifies a scheduled fiscal invoice (PUT /v3/invoices/{id}). It is
// never retried automatically.
func (s *InvoicesService) Update(ctx context.Context, id string, in InvoiceUpdate) (Invoice, *Response, error) {
	var out Invoice
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"invoices", id},
		body:         in,
	}, &out)
	if err != nil {
		return Invoice{}, resp, err
	}
	return out, resp, nil
}

// Authorize immediately issues a scheduled fiscal invoice
// (POST /v3/invoices/{id}/authorize). It is never retried automatically.
func (s *InvoicesService) Authorize(ctx context.Context, id string) (Invoice, *Response, error) {
	var out Invoice
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"invoices", id, "authorize"},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return Invoice{}, resp, err
	}
	return out, resp, nil
}

// Cancel cancels a fiscal invoice (POST /v3/invoices/{id}/cancel). It is never
// retried automatically.
func (s *InvoicesService) Cancel(ctx context.Context, id string, in InvoiceCancelRequest) (Invoice, *Response, error) {
	var out Invoice
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"invoices", id, "cancel"},
		body:         in,
	}, &out)
	if err != nil {
		return Invoice{}, resp, err
	}
	return out, resp, nil
}

// FiscalInfo represents the account's fiscal configuration
// (GET /v3/fiscalInfo/).
type FiscalInfo struct {
	// Object is the Asaas resource type ("fiscalInfo").
	Object string `json:"object"`
	// Email is the fiscal contact email.
	Email string `json:"email"`
	// MunicipalInscription is the municipal tax registration.
	MunicipalInscription string `json:"municipalInscription"`
	// SimplesNacional reports whether the company is under Simples Nacional.
	SimplesNacional bool `json:"simplesNacional"`
	// CulturalProjectsPromoter reports cultural project promoter status.
	CulturalProjectsPromoter bool `json:"culturalProjectsPromoter"`
	// CNAE is the primary CNAE code.
	CNAE string `json:"cnae"`
	// SpecialTaxRegime is the special tax regime code.
	SpecialTaxRegime string `json:"specialTaxRegime"`
	// ServiceListItem is the LC 116 service list item.
	ServiceListItem string `json:"serviceListItem"`
	// NBSCode is the default NBS code.
	NBSCode string `json:"nbsCode"`
	// RPSSerie is the RPS series.
	RPSSerie string `json:"rpsSerie"`
	// RPSNumber is the current RPS sequence number.
	RPSNumber int `json:"rpsNumber"`
	// LoteNumber is the current batch number.
	LoteNumber int `json:"loteNumber"`
	// Username is the city hall portal username.
	Username string `json:"username"`
	// PasswordSent reports whether a portal password is stored.
	PasswordSent bool `json:"passwordSent"`
	// AccessTokenSent reports whether an API access token is stored.
	AccessTokenSent bool `json:"accessTokenSent"`
	// CertificateSent reports whether a digital certificate is stored.
	CertificateSent bool `json:"certificateSent"`
	// NationalPortalTaxCalculationRegime is the national portal tax regime.
	NationalPortalTaxCalculationRegime string `json:"nationalPortalTaxCalculationRegime"`
	// ServiceProvisionCityDefaultType is the default city of service provision.
	ServiceProvisionCityDefaultType string `json:"serviceProvisionCityDefaultType"`
	// SimpleNationalIbsCbsTaxRegime is the Simples Nacional IBS/CBS regime.
	SimpleNationalIbsCbsTaxRegime string `json:"simpleNationalIbsCbsTaxRegime"`
	// SimpleNationalType is the Simples Nacional sub-type.
	SimpleNationalType string `json:"simpleNationalType"`
}

// FiscalInfoSave holds multipart parameters for creating or updating fiscal
// configuration (POST /v3/fiscalInfo/). Sensitive credentials (Password,
// AccessToken, CertificatePassword) use [Secret] so they are always redacted.
type FiscalInfoSave struct {
	// Email is the fiscal contact email (required).
	Email string
	// MunicipalInscription is the municipal tax registration.
	MunicipalInscription *string
	// SimplesNacional toggles Simples Nacional status.
	SimplesNacional *bool
	// CulturalProjectsPromoter toggles cultural project promoter status.
	CulturalProjectsPromoter *bool
	// CNAE sets the CNAE code.
	CNAE *string
	// SpecialTaxRegime sets the special tax regime code.
	SpecialTaxRegime *string
	// ServiceListItem sets the LC 116 service list item.
	ServiceListItem *string
	// NBSCode sets the default NBS code.
	NBSCode *string
	// RPSSerie sets the RPS series.
	RPSSerie *string
	// RPSNumber sets the starting RPS number.
	RPSNumber *int
	// LoteNumber sets the starting batch number.
	LoteNumber *int
	// Username sets the city hall portal username.
	Username *string
	// Password is the city hall portal password wrapped in [Secret].
	Password Secret
	// AccessToken is the city hall API token wrapped in [Secret].
	AccessToken Secret
	// CertificateFile is the optional A1 digital certificate file to upload.
	CertificateFile *UploadFile
	// CertificatePassword is the certificate password wrapped in [Secret].
	CertificatePassword Secret
	// NationalPortalTaxCalculationRegime sets the national portal tax regime.
	NationalPortalTaxCalculationRegime *string
	// ServiceProvisionCityDefaultType sets the default service city type.
	ServiceProvisionCityDefaultType *string
	// SimpleNationalIbsCbsTaxRegime sets the Simples Nacional IBS/CBS regime.
	SimpleNationalIbsCbsTaxRegime *string
	// SimpleNationalType sets the Simples Nacional sub-type.
	SimpleNationalType *string
}

// FiscalInfoOptionItem represents a label/value option in municipal fiscal
// settings.
type FiscalInfoOptionItem struct {
	// Label is the human-readable option description.
	Label string `json:"label"`
	// Value is the code sent to the API.
	Value string `json:"value"`
}

// FiscalInfoMunicipalOptions holds city-specific fiscal issuance requirements
// (GET /v3/fiscalInfo/municipalOptions).
type FiscalInfoMunicipalOptions struct {
	// AuthenticationType is the required city hall authentication method.
	AuthenticationType string `json:"authenticationType"`
	// SupportsCancellation reports whether online cancellation is supported.
	SupportsCancellation bool `json:"supportsCancellation"`
	// UsesSpecialTaxRegimes reports whether special tax regimes apply.
	UsesSpecialTaxRegimes bool `json:"usesSpecialTaxRegimes"`
	// UsesServiceListItem reports whether LC 116 service list item is used.
	UsesServiceListItem bool `json:"usesServiceListItem"`
	// SpecialTaxRegimesList lists supported special tax regimes.
	SpecialTaxRegimesList []FiscalInfoOptionItem `json:"specialTaxRegimesList"`
	// NationalPortalTaxCalculationRegimeList lists national portal regimes.
	NationalPortalTaxCalculationRegimeList []FiscalInfoOptionItem `json:"nationalPortalTaxCalculationRegimeList"`
	// MunicipalInscriptionHelp provides guidance text.
	MunicipalInscriptionHelp string `json:"municipalInscriptionHelp"`
	// SpecialTaxRegimeHelp provides guidance text.
	SpecialTaxRegimeHelp string `json:"specialTaxRegimeHelp"`
	// ServiceListItemHelp provides guidance text.
	ServiceListItemHelp string `json:"serviceListItemHelp"`
	// DigitalCertificatedHelp provides guidance text.
	DigitalCertificatedHelp string `json:"digitalCertificatedHelp"`
	// AccessTokenHelp provides guidance text.
	AccessTokenHelp string `json:"accessTokenHelp"`
	// MunicipalServiceCodeHelp provides guidance text.
	MunicipalServiceCodeHelp string `json:"municipalServiceCodeHelp"`
	// NationalPortalTaxCalculationRegimeHelp provides guidance text.
	NationalPortalTaxCalculationRegimeHelp string `json:"nationalPortalTaxCalculationRegimeHelp"`
}

// FiscalInfoNationalPortalRequest enables or disables the national NFSe portal
// (POST /v3/fiscalInfo/nationalPortal).
type FiscalInfoNationalPortalRequest struct {
	// Enabled toggles the national portal integration.
	Enabled bool `json:"enabled"`
}

// FiscalInfoNationalPortalResponse confirms the national portal toggle.
type FiscalInfoNationalPortalResponse struct {
	// Success reports whether the setting was updated.
	Success bool `json:"success"`
}

// FiscalInfoMunicipalService represents a municipal service code item.
type FiscalInfoMunicipalService struct {
	// ID is the Asaas municipal service identifier.
	ID string `json:"id"`
	// Description is the service description.
	Description string `json:"description"`
	// ISSTax is the ISS percentage rate.
	ISSTax *Decimal `json:"issTax"`
}

// FiscalInfoCodeItem represents a code/description catalog entry (federal
// service codes and operation indicator codes).
type FiscalInfoCodeItem struct {
	// Code is the official fiscal code.
	Code string `json:"code"`
	// Description is the official description.
	Description string `json:"description"`
}

// FiscalInfoNBSCode represents an NBS service code entry.
type FiscalInfoNBSCode struct {
	// NBSCode is the NBS code.
	NBSCode string `json:"nbsCode"`
	// CodeDescription is the combined code and description text.
	CodeDescription string `json:"codeDescription"`
}

// FiscalInfoTaxSituationCode represents a fiscal tax situation code entry.
type FiscalInfoTaxSituationCode struct {
	// Code is the tax situation code.
	Code string `json:"code"`
	// Description is the description.
	Description string `json:"description"`
	// IsSubjectToIbsCbsTaxation reports IBS/CBS applicability.
	IsSubjectToIbsCbsTaxation bool `json:"isSubjectToIbsCbsTaxation"`
	// IsBaseReductionPercentApplicable reports base reduction applicability.
	IsBaseReductionPercentApplicable bool `json:"isBaseReductionPercentApplicable"`
	// IsDefermentApplicable reports deferment applicability.
	IsDefermentApplicable bool `json:"isDefermentApplicable"`
}

// FiscalInfoTaxClassificationCode represents a fiscal tax classification code.
type FiscalInfoTaxClassificationCode struct {
	// Code is the classification code.
	Code string `json:"code"`
	// Description is the description.
	Description string `json:"description"`
	// TaxRegimeType is the applicable tax regime.
	TaxRegimeType string `json:"taxRegimeType"`
	// EffectiveStartDate is the start date.
	EffectiveStartDate string `json:"effectiveStartDate"`
	// ExpirationDate is the expiration date.
	ExpirationDate string `json:"expirationDate"`
	// IsSubjectRegularTaxation reports regular taxation applicability.
	IsSubjectRegularTaxation bool `json:"isSubjectRegularTaxation"`
	// CBSPercentage is the CBS percentage.
	CBSPercentage *Decimal `json:"cbsPercentage"`
	// CBSTaxReductionPercentage is the CBS reduction percentage.
	CBSTaxReductionPercentage *Decimal `json:"cbsTaxReductionPercentage"`
	// IBSTaxReductionPercentage is the IBS reduction percentage.
	IBSTaxReductionPercentage *Decimal `json:"ibsTaxReductionPercentage"`
	// MunicipalIBSTaxPercentage is the municipal IBS percentage.
	MunicipalIBSTaxPercentage *Decimal `json:"municipalIbsTaxPercentage"`
	// StateIBSTaxPercentage is the state IBS percentage.
	StateIBSTaxPercentage *Decimal `json:"stateIbsTaxPercentage"`
	// TaxSituation holds the linked tax situation metadata.
	TaxSituation *FiscalInfoTaxSituationCode `json:"taxSituation"`
}

// FiscalInfoPreferences holds default tax preferences returned by
// GET/POST /v3/fiscalInfo/preferences.
type FiscalInfoPreferences struct {
	// Object is the Asaas resource type, when returned.
	Object string `json:"object,omitempty"`
	// DefaultExtraObservations sets default extra observations on invoices.
	DefaultExtraObservations *string `json:"defaultExtraObservations,omitempty"`
	// EstimatedTaxesType selects how estimated taxes are calculated.
	EstimatedTaxesType *string `json:"estimatedTaxesType,omitempty"`
	// EstimatedTaxesPercentage sets a fixed estimated tax percentage.
	EstimatedTaxesPercentage *Decimal `json:"estimatedTaxesPercentage,omitempty"`
	// RetainedCsrfDescription sets the retained CSRF label.
	RetainedCsrfDescription *string `json:"retainedCsrfDescription,omitempty"`
	// RetainedIncomeTaxDescription sets the retained IR label.
	RetainedIncomeTaxDescription *string `json:"retainedIncomeTaxDescription,omitempty"`
	// RetainedInssDescription sets the retained INSS label.
	RetainedInssDescription *string `json:"retainedInssDescription,omitempty"`
}

// FiscalInfoPreferencesUpdate holds writable default tax preferences for
// POST /v3/fiscalInfo/preferences (excludes response-only Object).
type FiscalInfoPreferencesUpdate struct {
	// DefaultExtraObservations sets default extra observations on invoices.
	DefaultExtraObservations *string `json:"defaultExtraObservations,omitempty"`
	// EstimatedTaxesType selects how estimated taxes are calculated.
	EstimatedTaxesType *string `json:"estimatedTaxesType,omitempty"`
	// EstimatedTaxesPercentage sets a fixed estimated tax percentage.
	EstimatedTaxesPercentage *Decimal `json:"estimatedTaxesPercentage,omitempty"`
	// RetainedCsrfDescription sets the retained CSRF label.
	RetainedCsrfDescription *string `json:"retainedCsrfDescription,omitempty"`
	// RetainedIncomeTaxDescription sets the retained IR label.
	RetainedIncomeTaxDescription *string `json:"retainedIncomeTaxDescription,omitempty"`
	// RetainedInssDescription sets the retained INSS label.
	RetainedInssDescription *string `json:"retainedInssDescription,omitempty"`
}

// FiscalInfoServicesListOptions configures pagination and filtering for
// GET /v3/fiscalInfo/services.
type FiscalInfoServicesListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// Description filters municipal services by description text.
	Description string
}

// toQuery validates pagination bounds and encodes o into URL query parameters.
func (o FiscalInfoServicesListOptions) toQuery() (url.Values, error) {
	q, err := o.ListOptions.toQuery()
	if err != nil {
		return nil, err
	}
	setIfNonEmpty(q, "description", o.Description)
	return q, nil
}

// FiscalInfoCodeListOptions configures pagination and code/description filters
// for federal service codes, operation indicator codes, and tax situation codes.
type FiscalInfoCodeListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// Code filters by code prefix or exact code.
	Code string
	// Description filters by description text.
	Description string
}

// toQuery validates pagination bounds and encodes o into URL query parameters.
func (o FiscalInfoCodeListOptions) toQuery() (url.Values, error) {
	q, err := o.ListOptions.toQuery()
	if err != nil {
		return nil, err
	}
	setIfNonEmpty(q, "code", o.Code)
	setIfNonEmpty(q, "description", o.Description)
	return q, nil
}

// FiscalInfoNBSCodeListOptions configures pagination and filtering for
// GET /v3/fiscalInfo/nbsCodes.
type FiscalInfoNBSCodeListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// CodeDescription filters NBS codes by codeDescription.
	CodeDescription string
}

// toQuery validates pagination bounds and encodes o into URL query parameters.
func (o FiscalInfoNBSCodeListOptions) toQuery() (url.Values, error) {
	q, err := o.ListOptions.toQuery()
	if err != nil {
		return nil, err
	}
	setIfNonEmpty(q, "codeDescription", o.CodeDescription)
	return q, nil
}

// FiscalInfoTaxClassificationListOptions configures pagination and filtering
// for GET /v3/fiscalInfo/taxClassificationCodes.
type FiscalInfoTaxClassificationListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// Code filters by code prefix or exact code.
	Code string
	// Description filters by description text.
	Description string
	// TaxSituationCode filters tax classification codes by taxSituationCode.
	TaxSituationCode string
}

// toQuery validates pagination bounds and encodes o into URL query parameters.
func (o FiscalInfoTaxClassificationListOptions) toQuery() (url.Values, error) {
	q, err := o.ListOptions.toQuery()
	if err != nil {
		return nil, err
	}
	setIfNonEmpty(q, "code", o.Code)
	setIfNonEmpty(q, "description", o.Description)
	setIfNonEmpty(q, "taxSituationCode", o.TaxSituationCode)
	return q, nil
}

// FiscalInfoService provides fiscal configuration and tax catalog operations
// (/v3/fiscalInfo). It is safe for concurrent use.
type FiscalInfoService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}

// Get retrieves the account's fiscal configuration (GET /v3/fiscalInfo/).
func (s *FiscalInfoService) Get(ctx context.Context) (FiscalInfo, *Response, error) {
	var out FiscalInfo
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodGet,
		pathSegments:  []string{"fiscalInfo"},
		trailingSlash: true,
	}, &out)
	if err != nil {
		return FiscalInfo{}, resp, err
	}
	return out, resp, nil
}

// Save creates or updates fiscal configuration as multipart/form-data
// (POST /v3/fiscalInfo/). It is never retried automatically.
func (s *FiscalInfoService) Save(ctx context.Context, in FiscalInfoSave) (FiscalInfo, *Response, error) {
	if strings.TrimSpace(in.Email) == "" {
		return FiscalInfo{}, nil, errors.New("asaas: fiscal info save requires email")
	}
	fields := []uploadField{{name: "email", value: in.Email}}
	addOptStr := func(name string, p *string) {
		if p != nil {
			fields = append(fields, uploadField{name: name, value: *p})
		}
	}
	addOptBool := func(name string, p *bool) {
		if p != nil {
			fields = append(fields, uploadField{name: name, value: strconv.FormatBool(*p)})
		}
	}
	addOptInt := func(name string, p *int) {
		if p != nil {
			fields = append(fields, uploadField{name: name, value: strconv.Itoa(*p)})
		}
	}
	addOptStr("municipalInscription", in.MunicipalInscription)
	addOptBool("simplesNacional", in.SimplesNacional)
	addOptBool("culturalProjectsPromoter", in.CulturalProjectsPromoter)
	addOptStr("cnae", in.CNAE)
	addOptStr("specialTaxRegime", in.SpecialTaxRegime)
	addOptStr("serviceListItem", in.ServiceListItem)
	addOptStr("nbsCode", in.NBSCode)
	addOptStr("rpsSerie", in.RPSSerie)
	addOptInt("rpsNumber", in.RPSNumber)
	addOptInt("loteNumber", in.LoteNumber)
	addOptStr("username", in.Username)
	if !in.Password.IsZero() {
		fields = append(fields, uploadField{name: "password", value: in.Password.Reveal()})
	}
	if !in.AccessToken.IsZero() {
		fields = append(fields, uploadField{name: "accessToken", value: in.AccessToken.Reveal()})
	}
	if !in.CertificatePassword.IsZero() {
		fields = append(fields, uploadField{name: "certificatePassword", value: in.CertificatePassword.Reveal()})
	}
	addOptStr("nationalPortalTaxCalculationRegime", in.NationalPortalTaxCalculationRegime)
	addOptStr("serviceProvisionCityDefaultType", in.ServiceProvisionCityDefaultType)
	addOptStr("simpleNationalIbsCbsTaxRegime", in.SimpleNationalIbsCbsTaxRegime)
	addOptStr("simpleNationalType", in.SimpleNationalType)

	var files []UploadFile
	if in.CertificateFile != nil {
		f := *in.CertificateFile
		f.FieldName = "certificateFile"
		files = append(files, f)
	}
	var out FiscalInfo
	resp, err := s.client.doMultipart(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"fiscalInfo"},
		trailingSlash: true,
		secrets:       []string{in.Password.Reveal(), in.AccessToken.Reveal(), in.CertificatePassword.Reveal()},
	}, uploadForm{fields: fields, files: files}, &out)
	if err != nil {
		return FiscalInfo{}, resp, err
	}
	return out, resp, nil
}

// GetMunicipalOptions retrieves city-specific fiscal options
// (GET /v3/fiscalInfo/municipalOptions).
func (s *FiscalInfoService) GetMunicipalOptions(ctx context.Context) (FiscalInfoMunicipalOptions, *Response, error) {
	var out FiscalInfoMunicipalOptions
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"fiscalInfo", "municipalOptions"},
	}, &out)
	if err != nil {
		return FiscalInfoMunicipalOptions{}, resp, err
	}
	return out, resp, nil
}

// UpdateNationalPortal configures whether the national NFSe portal is enabled
// (POST /v3/fiscalInfo/nationalPortal). It is never retried automatically.
func (s *FiscalInfoService) UpdateNationalPortal(ctx context.Context, in FiscalInfoNationalPortalRequest) (FiscalInfoNationalPortalResponse, *Response, error) {
	var out FiscalInfoNationalPortalResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"fiscalInfo", "nationalPortal"},
		body:         in,
	}, &out)
	if err != nil {
		return FiscalInfoNationalPortalResponse{}, resp, err
	}
	return out, resp, nil
}

// ListServices lists municipal services (GET /v3/fiscalInfo/services).
func (s *FiscalInfoService) ListServices(ctx context.Context, opts FiscalInfoServicesListOptions) (Page[FiscalInfoMunicipalService], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[FiscalInfoMunicipalService]{}, nil, err
	}
	var out Page[FiscalInfoMunicipalService]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"fiscalInfo", "services"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[FiscalInfoMunicipalService]{}, resp, err
	}
	return out, resp, nil
}

// ListFederalServiceCodes lists federal service codes
// (GET /v3/fiscalInfo/federalServiceCodes).
func (s *FiscalInfoService) ListFederalServiceCodes(ctx context.Context, opts FiscalInfoCodeListOptions) (Page[FiscalInfoCodeItem], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[FiscalInfoCodeItem]{}, nil, err
	}
	var out Page[FiscalInfoCodeItem]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"fiscalInfo", "federalServiceCodes"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[FiscalInfoCodeItem]{}, resp, err
	}
	return out, resp, nil
}

// ListNBSCodes lists NBS codes (GET /v3/fiscalInfo/nbsCodes).
func (s *FiscalInfoService) ListNBSCodes(ctx context.Context, opts FiscalInfoNBSCodeListOptions) (Page[FiscalInfoNBSCode], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[FiscalInfoNBSCode]{}, nil, err
	}
	var out Page[FiscalInfoNBSCode]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"fiscalInfo", "nbsCodes"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[FiscalInfoNBSCode]{}, resp, err
	}
	return out, resp, nil
}

// ListOperationIndicatorCodes lists operation indicator codes
// (GET /v3/fiscalInfo/operationIndicatorCodes).
func (s *FiscalInfoService) ListOperationIndicatorCodes(ctx context.Context, opts FiscalInfoCodeListOptions) (Page[FiscalInfoCodeItem], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[FiscalInfoCodeItem]{}, nil, err
	}
	var out Page[FiscalInfoCodeItem]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"fiscalInfo", "operationIndicatorCodes"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[FiscalInfoCodeItem]{}, resp, err
	}
	return out, resp, nil
}

// ListTaxClassificationCodes lists tax classification codes
// (GET /v3/fiscalInfo/taxClassificationCodes).
func (s *FiscalInfoService) ListTaxClassificationCodes(ctx context.Context, opts FiscalInfoTaxClassificationListOptions) (Page[FiscalInfoTaxClassificationCode], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[FiscalInfoTaxClassificationCode]{}, nil, err
	}
	var out Page[FiscalInfoTaxClassificationCode]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"fiscalInfo", "taxClassificationCodes"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[FiscalInfoTaxClassificationCode]{}, resp, err
	}
	return out, resp, nil
}

// ListTaxSituationCodes lists tax situation codes
// (GET /v3/fiscalInfo/taxSituationCodes).
func (s *FiscalInfoService) ListTaxSituationCodes(ctx context.Context, opts FiscalInfoCodeListOptions) (Page[FiscalInfoTaxSituationCode], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[FiscalInfoTaxSituationCode]{}, nil, err
	}
	var out Page[FiscalInfoTaxSituationCode]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"fiscalInfo", "taxSituationCodes"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[FiscalInfoTaxSituationCode]{}, resp, err
	}
	return out, resp, nil
}

// GetPreferences retrieves default tax preferences
// (GET /v3/fiscalInfo/preferences).
func (s *FiscalInfoService) GetPreferences(ctx context.Context) (FiscalInfoPreferences, *Response, error) {
	var out FiscalInfoPreferences
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"fiscalInfo", "preferences"},
	}, &out)
	if err != nil {
		return FiscalInfoPreferences{}, resp, err
	}
	return out, resp, nil
}

// UpdatePreferences updates default tax preferences
// (POST /v3/fiscalInfo/preferences). It is never retried automatically.
func (s *FiscalInfoService) UpdatePreferences(ctx context.Context, in FiscalInfoPreferencesUpdate) (FiscalInfoPreferences, *Response, error) {
	var out FiscalInfoPreferences
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"fiscalInfo", "preferences"},
		body:         in,
	}, &out)
	if err != nil {
		return FiscalInfoPreferences{}, resp, err
	}
	return out, resp, nil
}
