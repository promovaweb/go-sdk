package asaas

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
)

// CreditCardBrand identifies a credit card network returned by the Asaas API.
// It is a typed string so new brands decode without error.
type CreditCardBrand string

// Known [CreditCardBrand] values returned by the Asaas API.
const (
	// CreditCardBrandVisa represents Visa cards.
	CreditCardBrandVisa CreditCardBrand = "VISA"
	// CreditCardBrandMastercard represents Mastercard cards.
	CreditCardBrandMastercard CreditCardBrand = "MASTERCARD"
	// CreditCardBrandElo represents Elo cards.
	CreditCardBrandElo CreditCardBrand = "ELO"
	// CreditCardBrandDiners represents Diners Club cards.
	CreditCardBrandDiners CreditCardBrand = "DINERS"
	// CreditCardBrandDiscover represents Discover cards.
	CreditCardBrandDiscover CreditCardBrand = "DISCOVER"
	// CreditCardBrandAmex represents American Express cards.
	CreditCardBrandAmex CreditCardBrand = "AMEX"
	// CreditCardBrandCabal represents Cabal cards.
	CreditCardBrandCabal CreditCardBrand = "CABAL"
	// CreditCardBrandBanescard represents Banescard cards.
	CreditCardBrandBanescard CreditCardBrand = "BANESCARD"
	// CreditCardBrandCredz represents Credz cards.
	CreditCardBrandCredz CreditCardBrand = "CREDZ"
	// CreditCardBrandSorocred represents Sorocred cards.
	CreditCardBrandSorocred CreditCardBrand = "SOROCRED"
	// CreditCardBrandCredsystem represents Credsystem cards.
	CreditCardBrandCredsystem CreditCardBrand = "CREDSYSTEM"
	// CreditCardBrandJCB represents JCB cards.
	CreditCardBrandJCB CreditCardBrand = "JCB"
	// CreditCardBrandUnknown indicates an unrecognized card brand.
	CreditCardBrandUnknown CreditCardBrand = "UNKNOWN"
)

// CardTransactionType identifies the transaction type when paying a charge via
// POST /v3/payments/{id}/payWithCard.
type CardTransactionType string

// Known [CardTransactionType] values accepted by the Asaas API.
const (
	// CardTransactionTypeCredit pays with a credit card.
	CardTransactionTypeCredit CardTransactionType = "CREDIT"
	// CardTransactionTypeVoucher pays with a voucher card.
	CardTransactionTypeVoucher CardTransactionType = "VOUCHER"
)

// CreditCard holds raw credit card data sent to tokenize or charge a card.
// Its [CreditCard.String], [CreditCard.GoString], and [CreditCard.LogValue]
// methods always redact all fields so card numbers and CVVs never leak into
// logs or formatted output.
type CreditCard struct {
	// HolderName is the cardholder name printed on the card.
	HolderName string `json:"holderName"`
	// Number is the full primary account number (PAN).
	Number string `json:"number"`
	// ExpiryMonth is the two-digit expiration month ("01" to "12").
	ExpiryMonth string `json:"expiryMonth"`
	// ExpiryYear is the four-digit expiration year (e.g. "2028").
	ExpiryYear string `json:"expiryYear"`
	// CCV is the card security code (3 or 4 digits).
	CCV string `json:"ccv"`
}

// String redacts the credit card fields.
func (CreditCard) String() string { return redactedValue }

// GoString redacts the credit card fields in %#v formatting.
func (CreditCard) GoString() string { return "asaas.CreditCard{" + redactedValue + "}" }

// Format redacts the credit card fields for all fmt verbs (%d, %x, %s, %v, etc.).
func (CreditCard) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts the credit card fields in structured slog output.
func (CreditCard) LogValue() slog.Value { return slog.StringValue(redactedValue) }

// MarshalJSON redacts the credit card fields when serialized outside the SDK.
func (CreditCard) MarshalJSON() ([]byte, error) { return marshalRedactedJSON() }

// wireCreditCard is the unredacted wire representation of [CreditCard] sent
// only to the Asaas API.
type wireCreditCard struct {
	// HolderName is the cardholder name.
	HolderName string `json:"holderName"`
	// Number is the card PAN.
	Number string `json:"number"`
	// ExpiryMonth is the expiration month.
	ExpiryMonth string `json:"expiryMonth"`
	// ExpiryYear is the expiration year.
	ExpiryYear string `json:"expiryYear"`
	// CCV is the security code.
	CCV string `json:"ccv"`
}

// toWireCreditCard converts c into its unredacted API wire representation.
func toWireCreditCard(c *CreditCard) *wireCreditCard {
	if c == nil {
		return nil
	}
	return &wireCreditCard{
		HolderName:  c.HolderName,
		Number:      c.Number,
		ExpiryMonth: c.ExpiryMonth,
		ExpiryYear:  c.ExpiryYear,
		CCV:         c.CCV,
	}
}

// CreditCardHolderInfo holds the cardholder billing details required when
// charging or tokenizing a credit card. Its formatting and logging methods
// always redact all fields.
type CreditCardHolderInfo struct {
	// Name is the cardholder full name.
	Name string `json:"name"`
	// Email is the cardholder email address.
	Email string `json:"email"`
	// CPFCNPJ is the cardholder CPF or CNPJ document number.
	CPFCNPJ string `json:"cpfCnpj"`
	// PostalCode is the cardholder postal code (CEP).
	PostalCode string `json:"postalCode"`
	// AddressNumber is the street number of the cardholder address.
	AddressNumber string `json:"addressNumber"`
	// AddressComplement is the optional address complement.
	AddressComplement *string `json:"addressComplement,omitempty"`
	// Phone is the cardholder landline phone number.
	Phone string `json:"phone"`
	// MobilePhone is the optional cardholder mobile phone number.
	MobilePhone *string `json:"mobilePhone,omitempty"`
}

// String redacts the cardholder details.
func (CreditCardHolderInfo) String() string { return redactedValue }

// GoString redacts the cardholder details in %#v formatting.
func (CreditCardHolderInfo) GoString() string {
	return "asaas.CreditCardHolderInfo{" + redactedValue + "}"
}

// Format redacts the cardholder details for all fmt verbs.
func (CreditCardHolderInfo) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts the cardholder details in structured slog output.
func (CreditCardHolderInfo) LogValue() slog.Value { return slog.StringValue(redactedValue) }

// MarshalJSON redacts the cardholder details when serialized outside the SDK.
func (CreditCardHolderInfo) MarshalJSON() ([]byte, error) { return marshalRedactedJSON() }

// wireCreditCardHolderInfo is the unredacted wire representation of
// [CreditCardHolderInfo] sent only to the Asaas API.
type wireCreditCardHolderInfo struct {
	// Name is the cardholder name.
	Name string `json:"name"`
	// Email is the cardholder email.
	Email string `json:"email"`
	// CPFCNPJ is the cardholder CPF/CNPJ.
	CPFCNPJ string `json:"cpfCnpj"`
	// PostalCode is the postal code.
	PostalCode string `json:"postalCode"`
	// AddressNumber is the street number.
	AddressNumber string `json:"addressNumber"`
	// AddressComplement is the optional complement.
	AddressComplement *string `json:"addressComplement,omitempty"`
	// Phone is the landline phone.
	Phone string `json:"phone"`
	// MobilePhone is the optional mobile phone.
	MobilePhone *string `json:"mobilePhone,omitempty"`
}

// toWireCreditCardHolderInfo converts h into its unredacted API wire form.
func toWireCreditCardHolderInfo(h *CreditCardHolderInfo) *wireCreditCardHolderInfo {
	if h == nil {
		return nil
	}
	return &wireCreditCardHolderInfo{
		Name:              h.Name,
		Email:             h.Email,
		CPFCNPJ:           h.CPFCNPJ,
		PostalCode:        h.PostalCode,
		AddressNumber:     h.AddressNumber,
		AddressComplement: h.AddressComplement,
		Phone:             h.Phone,
		MobilePhone:       h.MobilePhone,
	}
}

// CreditCardDeviceInfo holds browser and device telemetry for 3DS2 card
// authentication.
type CreditCardDeviceInfo struct {
	// ColorDepth is the browser screen color depth in bits (e.g. 24).
	ColorDepth int `json:"colorDepth"`
	// ScreenHeight is the browser screen height in pixels.
	ScreenHeight int `json:"screenHeight"`
	// ScreenWidth is the browser screen width in pixels.
	ScreenWidth int `json:"screenWidth"`
	// TimeZoneOffset is the client time zone offset in hours.
	TimeZoneOffset int `json:"timeZoneOffset"`
	// Language is the client browser language tag (e.g. "pt-BR").
	Language string `json:"language"`
	// UserAgent is the client browser User-Agent string.
	UserAgent string `json:"userAgent"`
	// RemoteIP is the client IP address.
	RemoteIP string `json:"remoteIp"`
}

// CreditCardThreeDSecure configures 3DS2 challenge callback settings for card
// payments.
type CreditCardThreeDSecure struct {
	// CallbackURL is the URL to redirect after the 3DS2 challenge completes.
	CallbackURL string `json:"callbackUrl"`
}

// CreditCardInfo holds masked card details and an optional reusable card token
// returned by the Asaas API. Formatting and logging methods redact the token.
type CreditCardInfo struct {
	// CreditCardNumber holds the last four digits of the card.
	CreditCardNumber string `json:"creditCardNumber"`
	// CreditCardBrand is the card network brand.
	CreditCardBrand CreditCardBrand `json:"creditCardBrand"`
	// CreditCardToken is the reusable Asaas token for the card, when issued.
	CreditCardToken string `json:"creditCardToken"`
}

// String redacts the card token and number.
func (CreditCardInfo) String() string { return redactedValue }

// GoString redacts the card token and number in %#v formatting.
func (CreditCardInfo) GoString() string {
	return "asaas.CreditCardInfo{" + redactedValue + "}"
}

// Format redacts the card token and number for all fmt verbs.
func (CreditCardInfo) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts the card token and number in structured slog output.
func (CreditCardInfo) LogValue() slog.Value { return slog.StringValue(redactedValue) }

// PaymentCardHolder holds cardholder details for POST /v3/payments/{id}/payWithCard.
// Formatting and logging methods always redact all fields.
type PaymentCardHolder struct {
	// Name is the cardholder full name (required).
	Name string `json:"name"`
	// Email is the cardholder email address (required).
	Email string `json:"email"`
	// CPFCNPJ is the cardholder CPF or CNPJ (required).
	CPFCNPJ string `json:"cpfCnpj"`
	// PostalCode is the cardholder postal code (required).
	PostalCode string `json:"postalCode"`
	// Address is the street name.
	Address *string `json:"address,omitempty"`
	// AddressNumber is the street number.
	AddressNumber *string `json:"addressNumber,omitempty"`
	// Complement is the address complement.
	Complement *string `json:"complement,omitempty"`
	// Province is the neighborhood or district.
	Province *string `json:"province,omitempty"`
	// City is the city name.
	City *string `json:"city,omitempty"`
	// UF is the two-letter Brazilian state abbreviation.
	UF *string `json:"uf,omitempty"`
	// Country is the country name.
	Country *string `json:"country,omitempty"`
	// Phone is the landline phone number.
	Phone *string `json:"phone,omitempty"`
	// MobilePhone is the mobile phone number.
	MobilePhone *string `json:"mobilePhone,omitempty"`
}

// String redacts cardholder personal data.
func (PaymentCardHolder) String() string { return redactedValue }

// GoString redacts cardholder personal data in %#v formatting.
func (PaymentCardHolder) GoString() string {
	return "asaas.PaymentCardHolder{" + redactedValue + "}"
}

// Format redacts cardholder personal data for all fmt verbs.
func (PaymentCardHolder) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts cardholder personal data in structured slog output.
func (PaymentCardHolder) LogValue() slog.Value { return slog.StringValue(redactedValue) }

// MarshalJSON redacts cardholder personal data when serialized outside the SDK.
func (PaymentCardHolder) MarshalJSON() ([]byte, error) { return marshalRedactedJSON() }

// wirePaymentCardHolder is the unredacted wire representation of [PaymentCardHolder].
type wirePaymentCardHolder struct {
	// Name is the cardholder full name.
	Name string `json:"name"`
	// Email is the cardholder email.
	Email string `json:"email"`
	// CPFCNPJ is the CPF or CNPJ.
	CPFCNPJ string `json:"cpfCnpj"`
	// PostalCode is the postal code.
	PostalCode string `json:"postalCode"`
	// Address is the street address.
	Address *string `json:"address,omitempty"`
	// AddressNumber is the street number.
	AddressNumber *string `json:"addressNumber,omitempty"`
	// Complement is the address complement.
	Complement *string `json:"complement,omitempty"`
	// Province is the neighborhood.
	Province *string `json:"province,omitempty"`
	// City is the city name.
	City *string `json:"city,omitempty"`
	// UF is the state abbreviation.
	UF *string `json:"uf,omitempty"`
	// Country is the country name.
	Country *string `json:"country,omitempty"`
	// Phone is the landline phone.
	Phone *string `json:"phone,omitempty"`
	// MobilePhone is the mobile phone.
	MobilePhone *string `json:"mobilePhone,omitempty"`
}

// toWirePaymentCardHolder converts h into its unredacted API wire form.
func toWirePaymentCardHolder(h *PaymentCardHolder) *wirePaymentCardHolder {
	if h == nil {
		return nil
	}
	return &wirePaymentCardHolder{
		Name:          h.Name,
		Email:         h.Email,
		CPFCNPJ:       h.CPFCNPJ,
		PostalCode:    h.PostalCode,
		Address:       h.Address,
		AddressNumber: h.AddressNumber,
		Complement:    h.Complement,
		Province:      h.Province,
		City:          h.City,
		UF:            h.UF,
		Country:       h.Country,
		Phone:         h.Phone,
		MobilePhone:   h.MobilePhone,
	}
}

// PaymentCard holds card details for POST /v3/payments/{id}/payWithCard.
// Formatting and logging methods always redact all fields.
type PaymentCard struct {
	// HolderName is the cardholder name printed on the card.
	HolderName string `json:"holderName"`
	// Number is the full primary account number (PAN).
	Number string `json:"number"`
	// ExpiryMonth is the two-digit expiration month.
	ExpiryMonth string `json:"expiryMonth"`
	// ExpiryYear is the four-digit expiration year.
	ExpiryYear string `json:"expiryYear"`
	// CCV is the card security code.
	CCV string `json:"ccv"`
	// Holder holds optional detailed cardholder billing information.
	Holder *PaymentCardHolder `json:"holder,omitempty"`
}

// String redacts card details.
func (PaymentCard) String() string { return redactedValue }

// GoString redacts card details in %#v formatting.
func (PaymentCard) GoString() string { return "asaas.PaymentCard{" + redactedValue + "}" }

// Format redacts card details for all fmt verbs.
func (PaymentCard) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts card details in structured slog output.
func (PaymentCard) LogValue() slog.Value { return slog.StringValue(redactedValue) }

// MarshalJSON redacts card details when serialized outside the SDK.
func (PaymentCard) MarshalJSON() ([]byte, error) { return marshalRedactedJSON() }

// wirePaymentCard is the unredacted wire representation of [PaymentCard].
type wirePaymentCard struct {
	// HolderName is the cardholder name.
	HolderName string `json:"holderName"`
	// Number is the card PAN.
	Number string `json:"number"`
	// ExpiryMonth is the expiration month.
	ExpiryMonth string `json:"expiryMonth"`
	// ExpiryYear is the expiration year.
	ExpiryYear string `json:"expiryYear"`
	// CCV is the security code.
	CCV string `json:"ccv"`
	// Holder holds optional detailed cardholder info.
	Holder *wirePaymentCardHolder `json:"holder,omitempty"`
}

// toWirePaymentCard converts c into its unredacted API wire form.
func toWirePaymentCard(c *PaymentCard) *wirePaymentCard {
	if c == nil {
		return nil
	}
	return &wirePaymentCard{
		HolderName:  c.HolderName,
		Number:      c.Number,
		ExpiryMonth: c.ExpiryMonth,
		ExpiryYear:  c.ExpiryYear,
		CCV:         c.CCV,
		Holder:      toWirePaymentCardHolder(c.Holder),
	}
}

// CreditCardTokenizeRequest holds the parameters for tokenizing a credit card
// (POST /v3/creditCard/tokenizeCreditCard). Formatting and logging methods
// always redact sensitive card and holder data.
type CreditCardTokenizeRequest struct {
	// Customer is the unique Asaas customer identifier (required).
	Customer string `json:"customer"`
	// CreditCard holds the card details to tokenize (required).
	CreditCard CreditCard `json:"creditCard"`
	// CreditCardHolderInfo holds the cardholder billing details (required).
	CreditCardHolderInfo CreditCardHolderInfo `json:"creditCardHolderInfo"`
	// RemoteIP is the IP address of the customer submitting the card (required).
	RemoteIP string `json:"remoteIp"`
}

// String redacts sensitive card and holder fields.
func (CreditCardTokenizeRequest) String() string { return redactedValue }

// GoString redacts sensitive card and holder fields in %#v formatting.
func (CreditCardTokenizeRequest) GoString() string {
	return "asaas.CreditCardTokenizeRequest{" + redactedValue + "}"
}

// Format redacts sensitive card and holder fields for all fmt verbs.
func (CreditCardTokenizeRequest) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts sensitive card and holder fields in structured slog output.
func (CreditCardTokenizeRequest) LogValue() slog.Value {
	return slog.StringValue(redactedValue)
}

// MarshalJSON redacts sensitive card and holder fields when serialized outside the SDK.
func (CreditCardTokenizeRequest) MarshalJSON() ([]byte, error) { return marshalRedactedJSON() }

// wirePayload returns the unredacted wire struct for API serialization.
func (r CreditCardTokenizeRequest) wirePayload() any {
	type wireTokenize struct {
		// Customer is the customer ID.
		Customer string `json:"customer"`
		// CreditCard is the unredacted card payload.
		CreditCard wireCreditCard `json:"creditCard"`
		// CreditCardHolderInfo is the unredacted holder payload.
		CreditCardHolderInfo wireCreditCardHolderInfo `json:"creditCardHolderInfo"`
		// RemoteIP is the customer IP.
		RemoteIP string `json:"remoteIp"`
	}
	return wireTokenize{
		Customer:             r.Customer,
		CreditCard:           *toWireCreditCard(&r.CreditCard),
		CreditCardHolderInfo: *toWireCreditCardHolderInfo(&r.CreditCardHolderInfo),
		RemoteIP:             r.RemoteIP,
	}
}

// validate checks required fields before sending a tokenization request.
func (r CreditCardTokenizeRequest) validate() error {
	if strings.TrimSpace(r.Customer) == "" {
		return errors.New("asaas: credit card tokenize requires customer")
	}
	if strings.TrimSpace(r.RemoteIP) == "" {
		return errors.New("asaas: credit card tokenize requires remoteIp")
	}
	if strings.TrimSpace(r.CreditCard.Number) == "" {
		return errors.New("asaas: credit card tokenize requires creditCard.number")
	}
	return nil
}

// CreditCardPreAuthorizationConfig holds the pre-authorization expiration
// settings for credit card charges.
type CreditCardPreAuthorizationConfig struct {
	// DaysToExpire is the number of days before a pre-authorized charge expires.
	DaysToExpire int `json:"daysToExpire"`
}

// CreditCardsService provides operations for credit card tokenization and
// pre-authorization configuration. It is safe for concurrent use.
type CreditCardsService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}

// Tokenize generates a reusable credit card token for future charges
// (POST /v3/creditCard/tokenizeCreditCard). Tokenize is never retried
// automatically.
func (s *CreditCardsService) Tokenize(ctx context.Context, in CreditCardTokenizeRequest) (CreditCardInfo, *Response, error) {
	if err := in.validate(); err != nil {
		return CreditCardInfo{}, nil, err
	}
	var out CreditCardInfo
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"creditCard", "tokenizeCreditCard"},
		body:         in,
	}, &out)
	if err != nil {
		return CreditCardInfo{}, resp, err
	}
	return out, resp, nil
}

// GetPreAuthorizationConfig retrieves the account's credit card
// pre-authorization configuration
// (GET /v3/creditCard/preAuthorization/config).
func (s *CreditCardsService) GetPreAuthorizationConfig(ctx context.Context) (CreditCardPreAuthorizationConfig, *Response, error) {
	var out CreditCardPreAuthorizationConfig
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"creditCard", "preAuthorization", "config"},
	}, &out)
	if err != nil {
		return CreditCardPreAuthorizationConfig{}, resp, err
	}
	return out, resp, nil
}

// UpdatePreAuthorizationConfig saves or updates the account's credit card
// pre-authorization configuration
// (POST /v3/creditCard/preAuthorization/config). It is never retried
// automatically.
func (s *CreditCardsService) UpdatePreAuthorizationConfig(ctx context.Context, in CreditCardPreAuthorizationConfig) (CreditCardPreAuthorizationConfig, *Response, error) {
	var out CreditCardPreAuthorizationConfig
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"creditCard", "preAuthorization", "config"},
		body:         in,
	}, &out)
	if err != nil {
		return CreditCardPreAuthorizationConfig{}, resp, err
	}
	return out, resp, nil
}
