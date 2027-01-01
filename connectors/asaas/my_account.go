package asaas

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
)

// AccountCity holds city metadata returned inside [CommercialInfo].
type AccountCity struct {
	// Object is the Asaas resource type ("city").
	Object string `json:"object"`
	// ID is the Asaas numeric city identifier.
	ID int `json:"id"`
	// IBGECode is the IBGE municipality code.
	IBGECode string `json:"ibgeCode"`
	// Name is the city name.
	Name string `json:"name"`
	// DistrictCode is the district code.
	DistrictCode string `json:"districtCode"`
	// District is the district name.
	District string `json:"district"`
	// State is the two-letter state abbreviation.
	State string `json:"state"`
}

// CommercialInfo holds commercial profile information for the authenticated
// account (GET/POST /v3/myAccount/commercialInfo/).
type CommercialInfo struct {
	// Status is the commercial info approval status.
	Status string `json:"status"`
	// PersonType is FISICA or JURIDICA.
	PersonType PersonType `json:"personType"`
	// CPFCNPJ is the account CPF or CNPJ.
	CPFCNPJ string `json:"cpfCnpj"`
	// Name is the account holder name.
	Name string `json:"name"`
	// BirthDate is the holder birth date (YYYY-MM-DD).
	BirthDate Date `json:"birthDate"`
	// CompanyName is the legal company name.
	CompanyName string `json:"companyName"`
	// TradingName is the business trading name.
	TradingName string `json:"tradingName"`
	// CompanyType is the legal company type.
	CompanyType string `json:"companyType"`
	// IncomeValue is the declared monthly income/revenue in BRL.
	IncomeValue *Money `json:"incomeValue"`
	// Email is the commercial contact email.
	Email string `json:"email"`
	// Phone is the landline phone.
	Phone string `json:"phone"`
	// MobilePhone is the mobile phone.
	MobilePhone string `json:"mobilePhone"`
	// PostalCode is the postal code (CEP).
	PostalCode string `json:"postalCode"`
	// Address is the street address.
	Address string `json:"address"`
	// AddressNumber is the street number.
	AddressNumber string `json:"addressNumber"`
	// Complement is the address complement.
	Complement string `json:"complement"`
	// Province is the neighborhood.
	Province string `json:"province"`
	// City holds structured city metadata.
	City *AccountCity `json:"city"`
	// Site is the business website URL.
	Site string `json:"site"`
	// TaxRegime is the tax regime code.
	TaxRegime string `json:"taxRegime"`
	// DenialReason explains why commercial info was denied, if any.
	DenialReason string `json:"denialReason"`
	// AvailableCompanyNames lists allowed company names for selection.
	AvailableCompanyNames []string `json:"availableCompanyNames"`
	// CommercialInfoExpiration holds commercial info renewal dates.
	CommercialInfoExpiration *CommercialInfoExpiration `json:"commercialInfoExpiration"`
}

// CommercialInfoUpdate holds fields to update commercial info
// (POST /v3/myAccount/commercialInfo/).
type CommercialInfoUpdate struct {
	// PersonType updates FISICA or JURIDICA.
	PersonType *PersonType `json:"personType,omitempty"`
	// CPFCNPJ updates CPF or CNPJ.
	CPFCNPJ *string `json:"cpfCnpj,omitempty"`
	// BirthDate updates birth date.
	BirthDate *Date `json:"birthDate,omitempty"`
	// CompanyType updates legal company type.
	CompanyType *string `json:"companyType,omitempty"`
	// CompanyName updates legal company name.
	CompanyName *string `json:"companyName,omitempty"`
	// IncomeValue updates monthly revenue in BRL.
	IncomeValue *Money `json:"incomeValue,omitempty"`
	// Email updates contact email.
	Email *string `json:"email,omitempty"`
	// Phone updates landline phone.
	Phone *string `json:"phone,omitempty"`
	// MobilePhone updates mobile phone.
	MobilePhone *string `json:"mobilePhone,omitempty"`
	// Site updates website URL.
	Site *string `json:"site,omitempty"`
	// PostalCode updates CEP.
	PostalCode *string `json:"postalCode,omitempty"`
	// Address updates street address.
	Address *string `json:"address,omitempty"`
	// AddressNumber updates street number.
	AddressNumber *string `json:"addressNumber,omitempty"`
	// Complement updates address complement.
	Complement *string `json:"complement,omitempty"`
	// Province updates neighborhood.
	Province *string `json:"province,omitempty"`
	// TaxRegime updates tax regime.
	TaxRegime *string `json:"taxRegime,omitempty"`
}

// PaymentCheckoutConfig holds invoice customization settings
// (GET/POST /v3/myAccount/paymentCheckoutConfig/).
type PaymentCheckoutConfig struct {
	// Object is the Asaas resource type, when returned.
	Object string `json:"object,omitempty"`
	// LogoBackgroundColor is the hex background color behind the logo.
	LogoBackgroundColor string `json:"logoBackgroundColor"`
	// InfoBackgroundColor is the hex background color for info sections.
	InfoBackgroundColor string `json:"infoBackgroundColor"`
	// FontColor is the hex font color.
	FontColor string `json:"fontColor"`
	// Enabled reports whether customization is active.
	Enabled bool `json:"enabled"`
	// LogoURL is the stored logo image URL.
	LogoURL string `json:"logoUrl"`
	// Observations holds approval notes, if any.
	Observations string `json:"observations"`
	// Status is the customization approval status.
	Status string `json:"status"`
}

// PaymentCheckoutConfigSave holds multipart parameters for
// POST /v3/myAccount/paymentCheckoutConfig/.
type PaymentCheckoutConfigSave struct {
	// LogoBackgroundColor sets the hex logo background color (required).
	LogoBackgroundColor string
	// InfoBackgroundColor sets the hex info background color (required).
	InfoBackgroundColor string
	// FontColor sets the hex font color (required).
	FontColor string
	// Enabled activates or deactivates customization.
	Enabled *bool
	// LogoFile is the optional logo image file to upload.
	LogoFile *UploadFile
}

// MyAccountStatus holds onboarding approval status for the account
// (GET /v3/myAccount/status/).
type MyAccountStatus struct {
	// ID is the account identifier.
	ID string `json:"id"`
	// CommercialInfo is the commercial info approval status.
	CommercialInfo string `json:"commercialInfo"`
	// BankAccountInfo is the bank account approval status.
	BankAccountInfo string `json:"bankAccountInfo"`
	// Documentation is the documents approval status.
	Documentation string `json:"documentation"`
	// General is the overall account approval status.
	General string `json:"general"`
	// BacenAccountOpeningPermission is the BC Protege+ status.
	BacenAccountOpeningPermission string `json:"bacenAccountOpeningPermission"`
}

// MyAccountDisableResult holds confirmation returned by DELETE /v3/myAccount/.
type MyAccountDisableResult struct {
	// Observations explains the closure status.
	Observations string `json:"observations"`
}

// Wallet represents an Asaas wallet returned by GET /v3/wallets/.
type Wallet struct {
	// Object is the Asaas resource type ("wallet").
	Object string `json:"object"`
	// ID is the unique wallet identifier.
	ID string `json:"id"`
}

// AccountFeesBankSlip holds bank slip fee details.
type AccountFeesBankSlip struct {
	// DefaultValue is the standard bank slip fee in BRL.
	DefaultValue *Money `json:"defaultValue,omitempty"`
	// DiscountValue is the promotional bank slip fee in BRL, if active.
	DiscountValue *Money `json:"discountValue,omitempty"`
	// ExpirationDate is when the promotional discount expires.
	ExpirationDate string `json:"expirationDate,omitempty"`
	// DaysToReceive is the settlement delay in business days.
	DaysToReceive int `json:"daysToReceive,omitempty"`
}

// AccountFeesCreditCard holds credit card fee details.
type AccountFeesCreditCard struct {
	// OperationValue is the fixed per-transaction fee in BRL.
	OperationValue *Money `json:"operationValue,omitempty"`
	// OneInstallmentPercentage is the percentage fee for 1x payments.
	OneInstallmentPercentage *Decimal `json:"oneInstallmentPercentage,omitempty"`
	// UpToSixInstallmentsPercentage is the percentage fee for 2x to 6x payments.
	UpToSixInstallmentsPercentage *Decimal `json:"upToSixInstallmentsPercentage,omitempty"`
	// UpToTwelveInstallmentsPercentage is the percentage fee for 7x to 12x payments.
	UpToTwelveInstallmentsPercentage *Decimal `json:"upToTwelveInstallmentsPercentage,omitempty"`
	// UpToTwentyOneInstallmentsPercentage is the percentage fee for 13x to 21x payments.
	UpToTwentyOneInstallmentsPercentage *Decimal `json:"upToTwentyOneInstallmentsPercentage,omitempty"`
	// DiscountOneInstallmentPercentage is the promotional 1x percentage fee.
	DiscountOneInstallmentPercentage *Decimal `json:"discountOneInstallmentPercentage,omitempty"`
	// DiscountUpToSixInstallmentsPercentage is the promotional 2x-6x percentage fee.
	DiscountUpToSixInstallmentsPercentage *Decimal `json:"discountUpToSixInstallmentsPercentage,omitempty"`
	// DiscountUpToTwelveInstallmentsPercentage is the promotional 7x-12x percentage fee.
	DiscountUpToTwelveInstallmentsPercentage *Decimal `json:"discountUpToTwelveInstallmentsPercentage,omitempty"`
	// DiscountUpToTwentyOneInstallmentsPercentage is the promotional 13x-21x percentage fee.
	DiscountUpToTwentyOneInstallmentsPercentage *Decimal `json:"discountUpToTwentyOneInstallmentsPercentage,omitempty"`
	// DiscountExpiration is when the promotional discount expires.
	DiscountExpiration string `json:"discountExpiration,omitempty"`
	// DaysToReceive is the settlement delay in days.
	DaysToReceive int `json:"daysToReceive,omitempty"`
}

// AccountFeesDebitCard holds debit card fee details.
type AccountFeesDebitCard struct {
	// OperationValue is the fixed per-transaction fee in BRL.
	OperationValue *Money `json:"operationValue,omitempty"`
	// DefaultPercentage is the standard percentage fee.
	DefaultPercentage *Decimal `json:"defaultPercentage,omitempty"`
	// DaysToReceive is the settlement delay in days.
	DaysToReceive int `json:"daysToReceive,omitempty"`
}

// AccountFeesPixPayment holds Pix receiving fee details.
type AccountFeesPixPayment struct {
	// FixedFeeValue is the fixed Pix fee in BRL.
	FixedFeeValue *Money `json:"fixedFeeValue,omitempty"`
	// FixedFeeValueWithDiscount is the promotional fixed Pix fee in BRL.
	FixedFeeValueWithDiscount *Money `json:"fixedFeeValueWithDiscount,omitempty"`
	// PercentageFee is the percentage Pix fee.
	PercentageFee *Decimal `json:"percentageFee,omitempty"`
	// MinimumFeeValue is the minimum Pix fee in BRL.
	MinimumFeeValue *Money `json:"minimumFeeValue,omitempty"`
	// MaximumFeeValue is the maximum Pix fee in BRL.
	MaximumFeeValue *Money `json:"maximumFeeValue,omitempty"`
	// DiscountExpiration is when the promotional discount expires.
	DiscountExpiration string `json:"discountExpiration,omitempty"`
	// MonthlyCreditsWithoutFee is the number of free monthly Pix credits.
	MonthlyCreditsWithoutFee int `json:"monthlyCreditsWithoutFee,omitempty"`
	// CreditsReceivedOfCurrentMonth is the count of Pix credits received this month.
	CreditsReceivedOfCurrentMonth int `json:"creditsReceivedOfCurrentMonth,omitempty"`
}

// AccountFeesPayment groups payment method fees.
type AccountFeesPayment struct {
	// BankSlip holds bank slip fee details.
	BankSlip *AccountFeesBankSlip `json:"bankSlip,omitempty"`
	// CreditCard holds credit card fee details.
	CreditCard *AccountFeesCreditCard `json:"creditCard,omitempty"`
	// DebitCard holds debit card fee details.
	DebitCard *AccountFeesDebitCard `json:"debitCard,omitempty"`
	// Pix holds Pix receiving fee details.
	Pix *AccountFeesPixPayment `json:"pix,omitempty"`
}

// AccountFeesTransferPix holds Pix transfer fee details.
type AccountFeesTransferPix struct {
	// FeeValue is the standard Pix transfer fee in BRL.
	FeeValue *Money `json:"feeValue,omitempty"`
	// DiscountValue is the promotional Pix transfer fee in BRL.
	DiscountValue *Money `json:"discountValue,omitempty"`
	// ExpirationDate is when the promotional discount expires.
	ExpirationDate string `json:"expirationDate,omitempty"`
	// ConsideredInMonthlyTransfersWithoutFee reports whether Pix counts toward free monthly transfers.
	ConsideredInMonthlyTransfersWithoutFee bool `json:"consideredInMonthlyTransfersWithoutFee,omitempty"`
}

// AccountFeesTransferTed holds TED transfer fee details.
type AccountFeesTransferTed struct {
	// FeeValue is the standard TED transfer fee in BRL.
	FeeValue *Money `json:"feeValue,omitempty"`
	// ConsideredInMonthlyTransfersWithoutFee reports whether TED counts toward free monthly transfers.
	ConsideredInMonthlyTransfersWithoutFee bool `json:"consideredInMonthlyTransfersWithoutFee,omitempty"`
}

// AccountFeesTransfer groups outbound transfer fees.
type AccountFeesTransfer struct {
	// MonthlyTransfersWithoutFee is the number of free monthly transfers.
	MonthlyTransfersWithoutFee int `json:"monthlyTransfersWithoutFee,omitempty"`
	// Pix holds Pix transfer fee details.
	Pix *AccountFeesTransferPix `json:"pix,omitempty"`
	// Ted holds TED transfer fee details.
	Ted *AccountFeesTransferTed `json:"ted,omitempty"`
}

// AccountFeesNotification holds customer notification fees.
type AccountFeesNotification struct {
	// PhoneCallFeeValue is the voice call notification fee in BRL.
	PhoneCallFeeValue *Money `json:"phoneCallFeeValue,omitempty"`
	// WhatsAppFeeValue is the WhatsApp notification fee in BRL.
	WhatsAppFeeValue *Money `json:"whatsAppFeeValue,omitempty"`
	// MessagingFeeValue is the SMS/messaging notification fee in BRL.
	MessagingFeeValue *Money `json:"messagingFeeValue,omitempty"`
}

// AccountFeesCreditBureauReport holds Serasa lookup fees.
type AccountFeesCreditBureauReport struct {
	// NaturalPersonFeeValue is the individual (CPF) lookup fee in BRL.
	NaturalPersonFeeValue *Money `json:"naturalPersonFeeValue,omitempty"`
	// LegalPersonFeeValue is the company (CNPJ) lookup fee in BRL.
	LegalPersonFeeValue *Money `json:"legalPersonFeeValue,omitempty"`
}

// AccountFeesSingleValue holds a single fee value (used by Invoice and PaymentDunning).
type AccountFeesSingleValue struct {
	// FeeValue is the per-operation fee in BRL.
	FeeValue *Money `json:"feeValue,omitempty"`
}

// AccountFeesAnticipationCreditCard holds credit card anticipation fees.
type AccountFeesAnticipationCreditCard struct {
	// DetachedMonthlyFeeValue is the monthly anticipation fee for single charges.
	DetachedMonthlyFeeValue *Decimal `json:"detachedMonthlyFeeValue,omitempty"`
	// InstallmentMonthlyFeeValue is the monthly anticipation fee for installments.
	InstallmentMonthlyFeeValue *Decimal `json:"installmentMonthlyFeeValue,omitempty"`
}

// AccountFeesAnticipationBankSlip holds bank slip anticipation fees.
type AccountFeesAnticipationBankSlip struct {
	// MonthlyFeePercentage is the monthly anticipation fee percentage.
	MonthlyFeePercentage *Decimal `json:"monthlyFeePercentage,omitempty"`
}

// AccountFeesAnticipation groups receivable anticipation fees.
type AccountFeesAnticipation struct {
	// CreditCard holds credit card anticipation fees.
	CreditCard *AccountFeesAnticipationCreditCard `json:"creditCard,omitempty"`
	// BankSlip holds bank slip anticipation fees.
	BankSlip *AccountFeesAnticipationBankSlip `json:"bankSlip,omitempty"`
}

// AccountFees holds the account's full fee schedule (GET /v3/myAccount/fees/).
type AccountFees struct {
	// Payment holds payment method fees (bankSlip, creditCard, debitCard, pix).
	Payment *AccountFeesPayment `json:"payment,omitempty"`
	// Transfer holds transfer fees (monthlyTransfersWithoutFee, pix, ted).
	Transfer *AccountFeesTransfer `json:"transfer,omitempty"`
	// Notification holds notification fees (phoneCall, whatsApp, messaging).
	Notification *AccountFeesNotification `json:"notification,omitempty"`
	// CreditBureauReport holds Serasa lookup fees.
	CreditBureauReport *AccountFeesCreditBureauReport `json:"creditBureauReport,omitempty"`
	// Invoice holds fiscal invoice issuance fee.
	Invoice *AccountFeesSingleValue `json:"invoice,omitempty"`
	// Anticipation holds anticipation fees (creditCard, bankSlip).
	Anticipation *AccountFeesAnticipation `json:"anticipation,omitempty"`
	// PaymentDunning holds dunning fees.
	PaymentDunning *AccountFeesSingleValue `json:"paymentDunning,omitempty"`
}

// AccountOpeningPermissionBlockedPerson describes a person blocked in BC
// Protege+ checks.
type AccountOpeningPermissionBlockedPerson struct {
	// Name is the person name.
	Name string `json:"name"`
	// Document is the person CPF or CNPJ.
	Document string `json:"document"`
	// PersonType is FISICA or JURIDICA.
	PersonType PersonType `json:"personType"`
	// LastQueryDate is the last BC Protege+ query timestamp.
	LastQueryDate string `json:"lastQueryDate"`
}

// AccountOpeningPermission holds BC Protege+ status
// (GET /v3/myAccount/accountOpeningPermission/).
type AccountOpeningPermission struct {
	// Status is the BC Protege+ permission status.
	Status string `json:"status"`
	// BlockedPersons lists blocked individuals or companies, if any.
	BlockedPersons []AccountOpeningPermissionBlockedPerson `json:"blockedPersons"`
}

// AccountDocumentFile represents an uploaded White Label onboarding document.
type AccountDocumentFile struct {
	// ID is the unique document file identifier.
	ID string `json:"id"`
	// Status is the document review status.
	Status string `json:"status"`
}

// resourceID implements [hasResourceID].
func (d *AccountDocumentFile) resourceID() string { return d.ID }

// AccountDocumentResponsible identifies the responsible person for a pending
// onboarding document group.
type AccountDocumentResponsible struct {
	// Name is the responsible person's name.
	Name string `json:"name"`
	// Type lists responsible role types. [AccountDocumentResponsible.UnmarshalJSON]
	// accepts either a single JSON string (as returned by the live API) or an
	// array of strings (as declared in the OpenAPI schema).
	Type []string `json:"type"`
}

// UnmarshalJSON decodes [AccountDocumentResponsible], accepting type as either
// a JSON string or an array of strings (the Asaas OpenAPI schema declares an
// array while its example and the live API return a string).
func (r *AccountDocumentResponsible) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var raw struct {
		// Name is the responsible person's name.
		Name string `json:"name"`
		// Type is kept raw to accept either a string or an array of strings.
		Type json.RawMessage `json:"type"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	r.Name = raw.Name
	trimmed := bytes.TrimSpace(raw.Type)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		r.Type = nil
		return nil
	}
	if trimmed[0] == '"' {
		var s string
		// trimmed is already validated JSON starting with '"'.
		_ = json.Unmarshal(trimmed, &s)
		r.Type = []string{s}
		return nil
	}
	var list []string
	if err := json.Unmarshal(trimmed, &list); err != nil {
		return err
	}
	r.Type = list
	return nil
}

// AccountDocumentGroup represents a pending onboarding document requirement.
type AccountDocumentGroup struct {
	// ID is the document group identifier used to upload files.
	ID string `json:"id"`
	// Status is the group approval status.
	Status string `json:"status"`
	// Type is the document group category.
	Type string `json:"type"`
	// Title is the human-readable title.
	Title string `json:"title"`
	// Description explains what document is needed.
	Description string `json:"description"`
	// Responsible identifies who must provide the document.
	Responsible *AccountDocumentResponsible `json:"responsible"`
	// OnboardingURL is the hosted onboarding link for self-upload.
	OnboardingURL string `json:"onboardingUrl"`
	// OnboardingURLExpirationDate is when OnboardingURL expires.
	OnboardingURLExpirationDate string `json:"onboardingUrlExpirationDate"`
	// Documents lists files already submitted in this group.
	Documents []AccountDocumentFile `json:"documents"`
}

// AccountDocumentList holds pending onboarding documents returned by
// GET /v3/myAccount/documents.
type AccountDocumentList struct {
	// RejectReasons summarizes any document rejection reasons.
	RejectReasons string `json:"rejectReasons"`
	// Data lists pending document groups.
	Data []AccountDocumentGroup `json:"data"`
}

// AccountDocumentUpload holds multipart fields for
// POST /v3/myAccount/documents/{id}.
type AccountDocumentUpload struct {
	// Type is the document category (e.g. "IDENTIFICATION", "SOCIAL_CONTRACT").
	Type string
	// DocumentFile is the streaming file source to upload.
	DocumentFile UploadFile
}

// AccountDocumentDeleteResult holds confirmation returned by
// DELETE /v3/myAccount/documents/files/{id}.
type AccountDocumentDeleteResult struct {
	// ID is the deleted document file identifier.
	ID string `json:"id"`
	// Deleted reports whether the document file was removed.
	Deleted bool `json:"deleted"`
}

// MyAccountService provides authenticated account profile, fees, checkout
// branding, wallets, BC Protege+, and White Label onboarding document
// operations (/v3/myAccount and /v3/wallets). It is safe for concurrent use.
type MyAccountService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}

// GetCommercialInfo retrieves commercial profile data
// (GET /v3/myAccount/commercialInfo/).
func (s *MyAccountService) GetCommercialInfo(ctx context.Context) (CommercialInfo, *Response, error) {
	var out CommercialInfo
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodGet,
		pathSegments:  []string{"myAccount", "commercialInfo"},
		trailingSlash: true,
	}, &out)
	if err != nil {
		return CommercialInfo{}, resp, err
	}
	return out, resp, nil
}

// UpdateCommercialInfo updates commercial profile data
// (POST /v3/myAccount/commercialInfo/). It is never retried automatically.
func (s *MyAccountService) UpdateCommercialInfo(ctx context.Context, in CommercialInfoUpdate) (CommercialInfo, *Response, error) {
	var out CommercialInfo
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"myAccount", "commercialInfo"},
		trailingSlash: true,
		body:          in,
	}, &out)
	if err != nil {
		return CommercialInfo{}, resp, err
	}
	return out, resp, nil
}

// GetPaymentCheckoutConfig retrieves invoice customization settings
// (GET /v3/myAccount/paymentCheckoutConfig/).
func (s *MyAccountService) GetPaymentCheckoutConfig(ctx context.Context) (PaymentCheckoutConfig, *Response, error) {
	var out PaymentCheckoutConfig
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodGet,
		pathSegments:  []string{"myAccount", "paymentCheckoutConfig"},
		trailingSlash: true,
	}, &out)
	if err != nil {
		return PaymentCheckoutConfig{}, resp, err
	}
	return out, resp, nil
}

// SavePaymentCheckoutConfig saves invoice customization settings as
// multipart/form-data (POST /v3/myAccount/paymentCheckoutConfig/). It is never
// retried automatically.
func (s *MyAccountService) SavePaymentCheckoutConfig(ctx context.Context, in PaymentCheckoutConfigSave) (PaymentCheckoutConfig, *Response, error) {
	fields := []uploadField{
		{name: "logoBackgroundColor", value: in.LogoBackgroundColor},
		{name: "infoBackgroundColor", value: in.InfoBackgroundColor},
		{name: "fontColor", value: in.FontColor},
	}
	if in.Enabled != nil {
		fields = append(fields, uploadField{name: "enabled", value: strconv.FormatBool(*in.Enabled)})
	}
	var files []UploadFile
	if in.LogoFile != nil {
		f := *in.LogoFile
		f.FieldName = "logoFile"
		files = append(files, f)
	}
	var out PaymentCheckoutConfig
	resp, err := s.client.doMultipart(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"myAccount", "paymentCheckoutConfig"},
		trailingSlash: true,
	}, uploadForm{fields: fields, files: files}, &out)
	if err != nil {
		return PaymentCheckoutConfig{}, resp, err
	}
	return out, resp, nil
}

// GetAccountNumber retrieves the Asaas agency and account numbers
// (GET /v3/myAccount/accountNumber).
func (s *MyAccountService) GetAccountNumber(ctx context.Context) (AccountNumber, *Response, error) {
	var out AccountNumber
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"myAccount", "accountNumber"},
	}, &out)
	if err != nil {
		return AccountNumber{}, resp, err
	}
	return out, resp, nil
}

// GetFees retrieves the account's fee schedule (GET /v3/myAccount/fees/).
func (s *MyAccountService) GetFees(ctx context.Context) (AccountFees, *Response, error) {
	var out AccountFees
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodGet,
		pathSegments:  []string{"myAccount", "fees"},
		trailingSlash: true,
	}, &out)
	if err != nil {
		return AccountFees{}, resp, err
	}
	return out, resp, nil
}

// GetStatus retrieves the account's onboarding approval status
// (GET /v3/myAccount/status/).
func (s *MyAccountService) GetStatus(ctx context.Context) (MyAccountStatus, *Response, error) {
	var out MyAccountStatus
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodGet,
		pathSegments:  []string{"myAccount", "status"},
		trailingSlash: true,
	}, &out)
	if err != nil {
		return MyAccountStatus{}, resp, err
	}
	return out, resp, nil
}

// Delete closes the authenticated White Label subaccount
// (DELETE /v3/myAccount/). It is never retried automatically.
func (s *MyAccountService) Delete(ctx context.Context, removeReason string) (MyAccountDisableResult, *Response, error) {
	q := make(url.Values)
	setIfNonEmpty(q, "removeReason", removeReason)
	var out MyAccountDisableResult
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodDelete,
		pathSegments:  []string{"myAccount"},
		trailingSlash: true,
		query:         q,
	}, &out)
	if err != nil {
		return MyAccountDisableResult{}, resp, err
	}
	return out, resp, nil
}

// ListWallets retrieves the wallets belonging to the account
// (GET /v3/wallets/).
func (s *MyAccountService) ListWallets(ctx context.Context) (Page[Wallet], *Response, error) {
	var out Page[Wallet]
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodGet,
		pathSegments:  []string{"wallets"},
		trailingSlash: true,
	}, &out)
	if err != nil {
		return Page[Wallet]{}, resp, err
	}
	return out, resp, nil
}

// GetAccountOpeningPermission checks the BC Protege+ status
// (GET /v3/myAccount/accountOpeningPermission/).
func (s *MyAccountService) GetAccountOpeningPermission(ctx context.Context) (AccountOpeningPermission, *Response, error) {
	var out AccountOpeningPermission
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodGet,
		pathSegments:  []string{"myAccount", "accountOpeningPermission"},
		trailingSlash: true,
	}, &out)
	if err != nil {
		return AccountOpeningPermission{}, resp, err
	}
	return out, resp, nil
}

// QueryAccountOpeningPermission requests a new BC Protege+ query
// (POST /v3/myAccount/accountOpeningPermission/query). It is never retried
// automatically.
func (s *MyAccountService) QueryAccountOpeningPermission(ctx context.Context) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"myAccount", "accountOpeningPermission", "query"},
		body:         struct{}{},
	}, nil)
}

// ListDocuments retrieves pending onboarding documents
// (GET /v3/myAccount/documents).
func (s *MyAccountService) ListDocuments(ctx context.Context) (AccountDocumentList, *Response, error) {
	var out AccountDocumentList
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"myAccount", "documents"},
	}, &out)
	if err != nil {
		return AccountDocumentList{}, resp, err
	}
	return out, resp, nil
}

// UploadDocument uploads an onboarding document for document group id
// (POST /v3/myAccount/documents/{id}). It is never retried automatically.
func (s *MyAccountService) UploadDocument(ctx context.Context, id string, in AccountDocumentUpload) (AccountDocumentFile, *Response, error) {
	var fields []uploadField
	if in.Type != "" {
		fields = append(fields, uploadField{name: "type", value: in.Type})
	}
	file := in.DocumentFile
	file.FieldName = "documentFile"
	var out AccountDocumentFile
	resp, err := s.client.doMultipart(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"myAccount", "documents", id},
	}, uploadForm{fields: fields, files: []UploadFile{file}}, &out)
	if err != nil {
		return AccountDocumentFile{}, resp, err
	}
	return out, resp, nil
}

// GetDocumentFile retrieves a submitted onboarding document file
// (GET /v3/myAccount/documents/files/{id}).
func (s *MyAccountService) GetDocumentFile(ctx context.Context, id string) (AccountDocumentFile, *Response, error) {
	var out AccountDocumentFile
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"myAccount", "documents", "files", id},
	}, &out)
	if err != nil {
		return AccountDocumentFile{}, resp, err
	}
	return out, resp, nil
}

// UpdateDocumentFile replaces a submitted onboarding document file
// (POST /v3/myAccount/documents/files/{id}). It is never retried automatically.
func (s *MyAccountService) UpdateDocumentFile(ctx context.Context, id string, file UploadFile) (AccountDocumentFile, *Response, error) {
	file.FieldName = "documentFile"
	var out AccountDocumentFile
	resp, err := s.client.doMultipart(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"myAccount", "documents", "files", id},
	}, uploadForm{files: []UploadFile{file}}, &out)
	if err != nil {
		return AccountDocumentFile{}, resp, err
	}
	return out, resp, nil
}

// DeleteDocumentFile removes a submitted onboarding document file
// (DELETE /v3/myAccount/documents/files/{id}). It is never retried
// automatically.
func (s *MyAccountService) DeleteDocumentFile(ctx context.Context, id string) (AccountDocumentDeleteResult, *Response, error) {
	var out AccountDocumentDeleteResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"myAccount", "documents", "files", id},
	}, &out)
	if err != nil {
		return AccountDocumentDeleteResult{}, resp, err
	}
	return out, resp, nil
}
