package asaas

import (
	"context"
	"errors"
	"fmt"
	"io"
	"iter"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// SubscriptionCycle identifies the billing recurrence interval for a
// subscription or payment link.
type SubscriptionCycle string

// Known [SubscriptionCycle] values accepted and returned by the Asaas API.
const (
	// SubscriptionCycleWeekly bills once a week.
	SubscriptionCycleWeekly SubscriptionCycle = "WEEKLY"
	// SubscriptionCycleBiweekly bills every two weeks.
	SubscriptionCycleBiweekly SubscriptionCycle = "BIWEEKLY"
	// SubscriptionCycleMonthly bills once a month.
	SubscriptionCycleMonthly SubscriptionCycle = "MONTHLY"
	// SubscriptionCycleBimonthly bills every two months.
	SubscriptionCycleBimonthly SubscriptionCycle = "BIMONTHLY"
	// SubscriptionCycleQuarterly bills every three months.
	SubscriptionCycleQuarterly SubscriptionCycle = "QUARTERLY"
	// SubscriptionCycleSemiannually bills every six months.
	SubscriptionCycleSemiannually SubscriptionCycle = "SEMIANNUALLY"
	// SubscriptionCycleYearly bills once a year.
	SubscriptionCycleYearly SubscriptionCycle = "YEARLY"
)

// SubscriptionStatus identifies the lifecycle state of an Asaas subscription.
type SubscriptionStatus string

// Known [SubscriptionStatus] values accepted and returned by the Asaas API.
const (
	// SubscriptionStatusActive indicates an active recurring subscription.
	SubscriptionStatusActive SubscriptionStatus = "ACTIVE"
	// SubscriptionStatusExpired indicates a subscription that reached its end.
	SubscriptionStatusExpired SubscriptionStatus = "EXPIRED"
	// SubscriptionStatusInactive indicates a paused or canceled subscription.
	SubscriptionStatusInactive SubscriptionStatus = "INACTIVE"
)

// SubscriptionSplit reports a split rule attached to a subscription response.
type SubscriptionSplit struct {
	// WalletID is the destination Asaas wallet identifier.
	WalletID string `json:"walletId"`
	// FixedValue is the fixed BRL split amount per generated payment.
	FixedValue *Money `json:"fixedValue,omitempty"`
	// PercentualValue is the percentage split rate per generated payment.
	PercentualValue *Decimal `json:"percentualValue,omitempty"`
	// ExternalReference is the caller's external identifier for the split.
	ExternalReference *string `json:"externalReference,omitempty"`
	// Description is a free-form note about the split.
	Description *string `json:"description,omitempty"`
	// Status is the split status returned by the API.
	Status string `json:"status,omitempty"`
	// DisabledReason explains why the split was disabled, if applicable.
	DisabledReason string `json:"disabledReason,omitempty"`
}

// SubscriptionSplitInput configures a split rule when creating or updating a
// subscription (without response-only Status and DisabledReason fields).
type SubscriptionSplitInput struct {
	// WalletID is the destination Asaas wallet identifier (required on write).
	WalletID string `json:"walletId"`
	// FixedValue is the fixed BRL split amount per generated payment.
	FixedValue *Money `json:"fixedValue,omitempty"`
	// PercentualValue is the percentage split rate per generated payment.
	PercentualValue *Decimal `json:"percentualValue,omitempty"`
	// ExternalReference is the caller's external identifier for the split.
	ExternalReference *string `json:"externalReference,omitempty"`
	// Description is a free-form note about the split.
	Description *string `json:"description,omitempty"`
}

// Subscription represents an Asaas recurring subscription returned by the API.
type Subscription struct {
	// Object is the Asaas resource type ("subscription").
	Object string `json:"object"`
	// ID is the unique Asaas subscription identifier (e.g. "sub_000000000001").
	ID string `json:"id"`
	// DateCreated is the creation date (YYYY-MM-DD).
	DateCreated Date `json:"dateCreated"`
	// Customer is the unique identifier of the subscribed customer.
	Customer string `json:"customer"`
	// PaymentLink is the originating payment link identifier, if any.
	PaymentLink string `json:"paymentLink"`
	// CheckoutSession is the originating checkout session identifier, if any.
	CheckoutSession string `json:"checkoutSession"`
	// BillingType is the payment method for generated charges.
	BillingType BillingType `json:"billingType"`
	// Value is the recurring charge amount in BRL.
	Value Money `json:"value"`
	// NextDueDate is the due date of the next generated charge (YYYY-MM-DD).
	NextDueDate Date `json:"nextDueDate"`
	// EndDate is the optional termination date of the subscription (YYYY-MM-DD).
	EndDate Date `json:"endDate"`
	// Cycle is the recurrence billing cycle.
	Cycle SubscriptionCycle `json:"cycle"`
	// Description is the subscription description.
	Description string `json:"description"`
	// Status is the current subscription status.
	Status SubscriptionStatus `json:"status"`
	// Deleted reports whether the subscription was soft-deleted.
	Deleted bool `json:"deleted"`
	// MaxPayments is the maximum number of charges to generate, if set.
	MaxPayments *int `json:"maxPayments"`
	// ExternalReference is the caller's external identifier.
	ExternalReference string `json:"externalReference"`
	// Discount holds early-payment discount settings.
	Discount *PaymentDiscount `json:"discount"`
	// Fine holds late-payment fine settings.
	Fine *PaymentFine `json:"fine"`
	// Interest holds late-payment monthly interest settings.
	Interest *PaymentInterest `json:"interest"`
	// Split holds split rules configured for generated charges.
	Split []SubscriptionSplit `json:"split"`
	// CreditCard holds masked card details for credit card subscriptions.
	CreditCard *CreditCardInfo `json:"creditCard"`
	// PixAutomaticAuthorizationMode configures Pix Automático mode, if set.
	PixAutomaticAuthorizationMode string `json:"pixAutomaticAuthorizationMode"`
}

// resourceID implements [hasResourceID].
func (s *Subscription) resourceID() string { return s.ID }

// SubscriptionCreate holds parameters for creating a subscription
// (POST /v3/subscriptions).
type SubscriptionCreate struct {
	// Customer is the unique Asaas customer identifier (required).
	Customer string `json:"customer"`
	// BillingType is the payment method (required).
	BillingType BillingType `json:"billingType"`
	// Value is the recurring amount in BRL (required).
	Value Money `json:"value"`
	// NextDueDate is the first due date in YYYY-MM-DD (required).
	NextDueDate Date `json:"nextDueDate"`
	// Cycle is the billing cycle (required).
	Cycle SubscriptionCycle `json:"cycle"`
	// Description is the subscription description.
	Description *string `json:"description,omitempty"`
	// EndDate limits the subscription to stop after this date.
	EndDate *Date `json:"endDate,omitempty"`
	// MaxPayments limits the total number of generated charges.
	MaxPayments *int `json:"maxPayments,omitempty"`
	// ExternalReference is the caller's external identifier.
	ExternalReference *string `json:"externalReference,omitempty"`
	// Discount configures early-payment discount rules.
	Discount *PaymentDiscount `json:"discount,omitempty"`
	// Interest configures monthly late-payment interest.
	Interest *PaymentInterest `json:"interest,omitempty"`
	// Fine configures late-payment fine.
	Fine *PaymentFine `json:"fine,omitempty"`
	// Split configures split destinations.
	Split []SubscriptionSplitInput `json:"split,omitempty"`
	// Callback configures post-payment redirect behavior.
	Callback *PaymentCallback `json:"callback,omitempty"`
	// PixAutomaticAuthorizationMode configures Pix Automático mode.
	PixAutomaticAuthorizationMode *string `json:"pixAutomaticAuthorizationMode,omitempty"`
}

// validate checks required fields on [SubscriptionCreate].
func (in SubscriptionCreate) validate() error {
	if strings.TrimSpace(in.Customer) == "" {
		return errors.New("asaas: subscription create requires customer")
	}
	if strings.TrimSpace(string(in.BillingType)) == "" {
		return errors.New("asaas: subscription create requires billingType")
	}
	if in.Value.Currency() == "" || in.Value.Minor() <= 0 {
		return errors.New("asaas: subscription create requires positive value")
	}
	if !in.NextDueDate.IsValid() {
		return errors.New("asaas: subscription create requires valid nextDueDate")
	}
	if strings.TrimSpace(string(in.Cycle)) == "" {
		return errors.New("asaas: subscription create requires cycle")
	}
	return nil
}

// SubscriptionCreateWithCreditCard holds parameters for creating a credit card
// subscription (POST /v3/subscriptions/). Formatting, logging, and public JSON
// marshaling redact all sensitive card, holder, and token data.
type SubscriptionCreateWithCreditCard struct {
	// Customer is the unique Asaas customer identifier (required).
	Customer string `json:"customer"`
	// BillingType is the payment method, typically [BillingTypeCreditCard] (required).
	BillingType BillingType `json:"billingType"`
	// Value is the recurring amount in BRL (required).
	Value Money `json:"value"`
	// NextDueDate is the first due date in YYYY-MM-DD (required).
	NextDueDate Date `json:"nextDueDate"`
	// Cycle is the billing cycle (required).
	Cycle SubscriptionCycle `json:"cycle"`
	// Description is the subscription description.
	Description *string `json:"description,omitempty"`
	// EndDate limits the subscription to stop after this date.
	EndDate *Date `json:"endDate,omitempty"`
	// MaxPayments limits the total number of generated charges.
	MaxPayments *int `json:"maxPayments,omitempty"`
	// ExternalReference is the caller's external identifier.
	ExternalReference *string `json:"externalReference,omitempty"`
	// Discount configures early-payment discount rules.
	Discount *PaymentDiscount `json:"discount,omitempty"`
	// Interest configures monthly late-payment interest.
	Interest *PaymentInterest `json:"interest,omitempty"`
	// Fine configures late-payment fine.
	Fine *PaymentFine `json:"fine,omitempty"`
	// Split configures split destinations.
	Split []SubscriptionSplitInput `json:"split,omitempty"`
	// Callback configures post-payment redirect behavior.
	Callback *PaymentCallback `json:"callback,omitempty"`
	// PixAutomaticAuthorizationMode configures Pix Automático mode.
	PixAutomaticAuthorizationMode *string `json:"pixAutomaticAuthorizationMode,omitempty"`
	// CreditCard holds raw credit card details when not using CreditCardToken.
	CreditCard *CreditCard `json:"creditCard,omitempty"`
	// CreditCardHolderInfo holds cardholder details when not using CreditCardToken.
	CreditCardHolderInfo *CreditCardHolderInfo `json:"creditCardHolderInfo,omitempty"`
	// CreditCardToken charges a previously tokenized credit card.
	CreditCardToken *string `json:"creditCardToken,omitempty"`
	// RemoteIP is the customer IP address (required).
	RemoteIP string `json:"remoteIp"`
}

// String redacts sensitive card, token, and holder fields.
func (SubscriptionCreateWithCreditCard) String() string { return redactedValue }

// GoString redacts sensitive card, token, and holder fields in %#v formatting.
func (SubscriptionCreateWithCreditCard) GoString() string {
	return "asaas.SubscriptionCreateWithCreditCard{" + redactedValue + "}"
}

// Format redacts sensitive card, token, and holder fields for all fmt verbs.
func (SubscriptionCreateWithCreditCard) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts sensitive card, token, and holder fields in slog output.
func (SubscriptionCreateWithCreditCard) LogValue() slog.Value {
	return slog.StringValue(redactedValue)
}

// MarshalJSON redacts sensitive card, token, and holder fields outside the SDK.
func (SubscriptionCreateWithCreditCard) MarshalJSON() ([]byte, error) { return marshalRedactedJSON() }

// validate checks required fields on [SubscriptionCreateWithCreditCard].
func (in SubscriptionCreateWithCreditCard) validate() error {
	if strings.TrimSpace(in.Customer) == "" {
		return errors.New("asaas: subscription create with credit card requires customer")
	}
	if strings.TrimSpace(string(in.BillingType)) == "" {
		return errors.New("asaas: subscription create with credit card requires billingType")
	}
	if in.Value.Currency() == "" || in.Value.Minor() <= 0 {
		return errors.New("asaas: subscription create with credit card requires positive value")
	}
	if !in.NextDueDate.IsValid() {
		return errors.New("asaas: subscription create with credit card requires valid nextDueDate")
	}
	if strings.TrimSpace(string(in.Cycle)) == "" {
		return errors.New("asaas: subscription create with credit card requires cycle")
	}
	if strings.TrimSpace(in.RemoteIP) == "" {
		return errors.New("asaas: subscription create with credit card requires remoteIp")
	}
	return nil
}

// wirePayload returns the unredacted wire struct for API serialization.
func (in SubscriptionCreateWithCreditCard) wirePayload() any {
	type wireSubCC struct {
		// Customer is the customer ID.
		Customer string `json:"customer"`
		// BillingType is the payment method.
		BillingType BillingType `json:"billingType"`
		// Value is the recurring amount.
		Value Money `json:"value"`
		// NextDueDate is the first due date.
		NextDueDate Date `json:"nextDueDate"`
		// Cycle is the billing cycle.
		Cycle SubscriptionCycle `json:"cycle"`
		// Description is the description.
		Description *string `json:"description,omitempty"`
		// EndDate is the optional end date.
		EndDate *Date `json:"endDate,omitempty"`
		// MaxPayments is the max charge count.
		MaxPayments *int `json:"maxPayments,omitempty"`
		// ExternalReference is the external reference.
		ExternalReference *string `json:"externalReference,omitempty"`
		// Discount is the discount config.
		Discount *PaymentDiscount `json:"discount,omitempty"`
		// Interest is the interest config.
		Interest *PaymentInterest `json:"interest,omitempty"`
		// Fine is the fine config.
		Fine *PaymentFine `json:"fine,omitempty"`
		// Split is the split rules.
		Split []SubscriptionSplitInput `json:"split,omitempty"`
		// Callback is the callback config.
		Callback *PaymentCallback `json:"callback,omitempty"`
		// PixAutomaticAuthorizationMode is the Pix Automático mode.
		PixAutomaticAuthorizationMode *string `json:"pixAutomaticAuthorizationMode,omitempty"`
		// CreditCard is the unredacted card data.
		CreditCard *wireCreditCard `json:"creditCard,omitempty"`
		// CreditCardHolderInfo is the unredacted holder data.
		CreditCardHolderInfo *wireCreditCardHolderInfo `json:"creditCardHolderInfo,omitempty"`
		// CreditCardToken is the card token.
		CreditCardToken *string `json:"creditCardToken,omitempty"`
		// RemoteIP is the customer IP.
		RemoteIP string `json:"remoteIp"`
	}
	return wireSubCC{
		Customer:                      in.Customer,
		BillingType:                   in.BillingType,
		Value:                         in.Value,
		NextDueDate:                   in.NextDueDate,
		Cycle:                         in.Cycle,
		Description:                   in.Description,
		EndDate:                       in.EndDate,
		MaxPayments:                   in.MaxPayments,
		ExternalReference:             in.ExternalReference,
		Discount:                      in.Discount,
		Interest:                      in.Interest,
		Fine:                          in.Fine,
		Split:                         in.Split,
		Callback:                      in.Callback,
		PixAutomaticAuthorizationMode: in.PixAutomaticAuthorizationMode,
		CreditCard:                    toWireCreditCard(in.CreditCard),
		CreditCardHolderInfo:          toWireCreditCardHolderInfo(in.CreditCardHolderInfo),
		CreditCardToken:               in.CreditCardToken,
		RemoteIP:                      in.RemoteIP,
	}
}

// SubscriptionUpdate holds fields to modify on an existing subscription
// (PUT /v3/subscriptions/{id}).
type SubscriptionUpdate struct {
	// BillingType updates the payment method when non-nil.
	BillingType *BillingType `json:"billingType,omitempty"`
	// Status updates the subscription status when non-nil.
	Status *SubscriptionStatus `json:"status,omitempty"`
	// NextDueDate updates the next due date when non-nil.
	NextDueDate *Date `json:"nextDueDate,omitempty"`
	// Discount updates discount rules when non-nil.
	Discount *PaymentDiscount `json:"discount,omitempty"`
	// Interest updates monthly interest when non-nil.
	Interest *PaymentInterest `json:"interest,omitempty"`
	// Fine updates late-payment fine when non-nil.
	Fine *PaymentFine `json:"fine,omitempty"`
	// Cycle updates the recurrence cycle when non-nil.
	Cycle *SubscriptionCycle `json:"cycle,omitempty"`
	// Description replaces the description when non-nil.
	Description *string `json:"description,omitempty"`
	// EndDate updates the end date when non-nil.
	EndDate *Date `json:"endDate,omitempty"`
	// UpdatePendingPayments also updates pending charges when true.
	UpdatePendingPayments *bool `json:"updatePendingPayments,omitempty"`
	// ExternalReference replaces the external reference when non-nil.
	ExternalReference *string `json:"externalReference,omitempty"`
	// Split replaces split rules when non-nil.
	Split []SubscriptionSplitInput `json:"split,omitempty"`
	// Callback updates callback settings when non-nil.
	Callback *PaymentCallback `json:"callback,omitempty"`
}

// SubscriptionUpdateCreditCard holds parameters for updating the credit card on
// an existing subscription (POST /v3/subscriptions/{id}/updateCreditCard).
// Formatting, logging, and public JSON marshaling redact all sensitive data.
type SubscriptionUpdateCreditCard struct {
	// CreditCard holds raw credit card details when not using CreditCardToken.
	CreditCard *CreditCard `json:"creditCard,omitempty"`
	// CreditCardHolderInfo holds cardholder billing details when not using CreditCardToken.
	CreditCardHolderInfo *CreditCardHolderInfo `json:"creditCardHolderInfo,omitempty"`
	// CreditCardToken uses a previously tokenized credit card.
	CreditCardToken *string `json:"creditCardToken,omitempty"`
	// RemoteIP is the customer IP address (required).
	RemoteIP string `json:"remoteIp"`
}

// String redacts sensitive card, token, and holder fields.
func (SubscriptionUpdateCreditCard) String() string { return redactedValue }

// GoString redacts sensitive card, token, and holder fields in %#v formatting.
func (SubscriptionUpdateCreditCard) GoString() string {
	return "asaas.SubscriptionUpdateCreditCard{" + redactedValue + "}"
}

// Format redacts sensitive card, token, and holder fields for all fmt verbs.
func (SubscriptionUpdateCreditCard) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts sensitive card, token, and holder fields in slog output.
func (SubscriptionUpdateCreditCard) LogValue() slog.Value {
	return slog.StringValue(redactedValue)
}

// MarshalJSON redacts sensitive card, token, and holder fields outside the SDK.
func (SubscriptionUpdateCreditCard) MarshalJSON() ([]byte, error) { return marshalRedactedJSON() }

// wirePayload returns the unredacted wire struct for API serialization.
func (in SubscriptionUpdateCreditCard) wirePayload() any {
	type wireSubUpdateCC struct {
		// CreditCard is the unredacted card data.
		CreditCard *wireCreditCard `json:"creditCard,omitempty"`
		// CreditCardHolderInfo is the unredacted holder data.
		CreditCardHolderInfo *wireCreditCardHolderInfo `json:"creditCardHolderInfo,omitempty"`
		// CreditCardToken is the card token.
		CreditCardToken *string `json:"creditCardToken,omitempty"`
		// RemoteIP is the customer IP.
		RemoteIP string `json:"remoteIp"`
	}
	return wireSubUpdateCC{
		CreditCard:           toWireCreditCard(in.CreditCard),
		CreditCardHolderInfo: toWireCreditCardHolderInfo(in.CreditCardHolderInfo),
		CreditCardToken:      in.CreditCardToken,
		RemoteIP:             in.RemoteIP,
	}
}

// SubscriptionDeleteResult holds the confirmation returned when deleting a
// subscription or its invoice settings.
type SubscriptionDeleteResult struct {
	// ID is the unique identifier of the deleted resource.
	ID string `json:"id"`
	// Deleted reports whether the resource was removed.
	Deleted bool `json:"deleted"`
}

// SubscriptionListOptions configures pagination and filters for listing
// subscriptions (GET /v3/subscriptions).
type SubscriptionListOptions struct {
	// ListOptions holds pagination parameters (Limit, Offset, MaxPages).
	ListOptions
	// Customer filters by customer identifier.
	Customer string
	// CustomerGroupName filters by customer group name.
	CustomerGroupName string
	// BillingType filters by payment method.
	BillingType BillingType
	// Status filters by subscription status.
	Status SubscriptionStatus
	// DeletedOnly returns only deleted subscriptions when true.
	DeletedOnly *bool
	// IncludeDeleted includes deleted subscriptions when true.
	IncludeDeleted *bool
	// ExternalReference filters by caller external reference.
	ExternalReference string
	// Order sets sort direction ("asc" or "desc").
	Order string
	// Sort sets the field to sort by.
	Sort string
}

// toQuery validates pagination bounds and encodes o into URL query parameters.
func (o SubscriptionListOptions) toQuery() (url.Values, error) {
	q, err := o.ListOptions.toQuery()
	if err != nil {
		return nil, err
	}
	setIfNonEmpty(q, "customer", o.Customer)
	setIfNonEmpty(q, "customerGroupName", o.CustomerGroupName)
	setIfNonEmpty(q, "billingType", string(o.BillingType))
	setIfNonEmpty(q, "status", string(o.Status))
	if o.DeletedOnly != nil {
		q.Set("deletedOnly", strconv.FormatBool(*o.DeletedOnly))
	}
	if o.IncludeDeleted != nil {
		q.Set("includeDeleted", strconv.FormatBool(*o.IncludeDeleted))
	}
	setIfNonEmpty(q, "externalReference", o.ExternalReference)
	setIfNonEmpty(q, "order", o.Order)
	setIfNonEmpty(q, "sort", o.Sort)
	return q, nil
}

// SubscriptionListPaymentsOptions configures pagination and status filtering
// for GET /v3/subscriptions/{id}/payments.
type SubscriptionListPaymentsOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// Status filters generated payments by status.
	Status PaymentStatus
}

// toQuery validates pagination bounds and encodes o into URL query parameters.
func (o SubscriptionListPaymentsOptions) toQuery() (url.Values, error) {
	q, err := o.ListOptions.toQuery()
	if err != nil {
		return nil, err
	}
	setIfNonEmpty(q, "status", string(o.Status))
	return q, nil
}

// SubscriptionPaymentBookOptions configures month, year, sorting, and download
// limits for GET /v3/subscriptions/{id}/paymentBook.
type SubscriptionPaymentBookOptions struct {
	// Month filters the payment book start month (1 to 12).
	Month int
	// Year filters the payment book year (e.g. 2026).
	Year int
	// Sort sets the field to sort by.
	Sort string
	// Order sets the sort direction ("asc" or "desc").
	Order string
	// Download configures maximum download size and overwrite behavior.
	Download DownloadOptions
}

// toQuery encodes o into URL query parameters.
func (o SubscriptionPaymentBookOptions) toQuery() url.Values {
	q := make(url.Values)
	if o.Month > 0 {
		q.Set("month", strconv.Itoa(o.Month))
	}
	if o.Year > 0 {
		q.Set("year", strconv.Itoa(o.Year))
	}
	setIfNonEmpty(q, "sort", o.Sort)
	setIfNonEmpty(q, "order", o.Order)
	return q
}

// InvoiceRealEstateInfo holds real-estate fiscal metadata used in invoice
// taxes (shared by subscriptions and fiscal invoices).
type InvoiceRealEstateInfo struct {
	// CIBCode is the real-estate CIB code.
	CIBCode *string `json:"cibCode,omitempty"`
	// FiscalPropertyRegistration is the municipal property registration.
	FiscalPropertyRegistration *string `json:"fiscalPropertyRegistration,omitempty"`
	// Address is the property street address.
	Address *string `json:"address,omitempty"`
	// AddressNumber is the property street number.
	AddressNumber *string `json:"addressNumber,omitempty"`
	// Complement is the property address complement.
	Complement *string `json:"complement,omitempty"`
	// Province is the property neighborhood.
	Province *string `json:"province,omitempty"`
	// PostalCode is the property postal code (CEP).
	PostalCode *string `json:"postalCode,omitempty"`
	// City is the Asaas numeric city identifier.
	City *int64 `json:"city,omitempty"`
}

// InvoiceEstimatedTaxInfo holds IBPT estimated tax percentages returned on
// fiscal invoices (shared by subscriptions and fiscal invoices).
type InvoiceEstimatedTaxInfo struct {
	// ExpirationDate is the IBPT table expiration date (YYYY-MM-DD).
	ExpirationDate Date `json:"expirationDate,omitempty"`
	// FederalPercentage is the estimated federal tax percentage.
	FederalPercentage *Decimal `json:"federalPercentage,omitempty"`
	// StatePercentage is the estimated state tax percentage.
	StatePercentage *Decimal `json:"statePercentage,omitempty"`
	// MunicipalPercentage is the estimated municipal tax percentage.
	MunicipalPercentage *Decimal `json:"municipalPercentage,omitempty"`
	// SinglePercentage is the combined single tax percentage.
	SinglePercentage *Decimal `json:"singlePercentage,omitempty"`
	// IBPTKey is the IBPT table key.
	IBPTKey string `json:"ibptKey,omitempty"`
	// Source is the estimated tax data source.
	Source string `json:"source,omitempty"`
	// Type is the estimated tax classification type.
	Type string `json:"type,omitempty"`
}

// SubscriptionInvoiceTaxes configures or reports tax rates for automatic
// subscription invoice issuance and standalone fiscal invoices. Rate fields
// use [Decimal] to preserve exact percentages with more than two decimal places.
type SubscriptionInvoiceTaxes struct {
	// RetainISS reports whether ISS is retained by the customer.
	RetainISS bool `json:"retainIss"`
	// ISS is the municipal service tax percentage.
	ISS Decimal `json:"iss"`
	// COFINS is the COFINS tax percentage.
	COFINS Decimal `json:"cofins"`
	// CSLL is the CSLL tax percentage.
	CSLL Decimal `json:"csll"`
	// INSS is the INSS tax percentage.
	INSS Decimal `json:"inss"`
	// IR is the income tax retention percentage.
	IR Decimal `json:"ir"`
	// PIS is the PIS tax percentage.
	PIS Decimal `json:"pis"`
	// CBS is the CBS tax percentage, when returned.
	CBS *Decimal `json:"cbs,omitempty"`
	// CBSValue is the CBS amount in BRL, when returned.
	CBSValue *Money `json:"cbsValue,omitempty"`
	// MunicipalIBS is the municipal IBS tax percentage, when returned.
	MunicipalIBS *Decimal `json:"municipalIbs,omitempty"`
	// MunicipalIBSValue is the municipal IBS amount in BRL, when returned.
	MunicipalIBSValue *Money `json:"municipalIbsValue,omitempty"`
	// StateIBS is the state IBS tax percentage, when returned.
	StateIBS *Decimal `json:"stateIbs,omitempty"`
	// StateIBSValue is the state IBS amount in BRL, when returned.
	StateIBSValue *Money `json:"stateIbsValue,omitempty"`
	// NBSCode is the optional NBS service code.
	NBSCode *string `json:"nbsCode,omitempty"`
	// FederalServiceTaxCode is the optional federal service tax code.
	FederalServiceTaxCode *string `json:"federalServiceTaxCode,omitempty"`
	// OperationCofins is the operation-level COFINS percentage.
	OperationCofins *Decimal `json:"operationCofins,omitempty"`
	// OperationIndicatorCode is the fiscal operation indicator code.
	OperationIndicatorCode *string `json:"operationIndicatorCode,omitempty"`
	// OperationPis is the operation-level PIS percentage.
	OperationPis *Decimal `json:"operationPis,omitempty"`
	// OperationTypeCode is the numeric operation type code.
	OperationTypeCode *int `json:"operationTypeCode,omitempty"`
	// PisCofinsRetentionType is the PIS/COFINS retention type code.
	PisCofinsRetentionType *string `json:"pisCofinsRetentionType,omitempty"`
	// PisCofinsTaxStatus is the PIS/COFINS tax status code.
	PisCofinsTaxStatus *string `json:"pisCofinsTaxStatus,omitempty"`
	// RealEstateInfo holds optional real-estate fiscal metadata.
	RealEstateInfo *InvoiceRealEstateInfo `json:"realEstateInfo,omitempty"`
	// TaxClassificationCode is the fiscal tax classification code.
	TaxClassificationCode *string `json:"taxClassificationCode,omitempty"`
	// TaxSituationCode is the fiscal tax situation code.
	TaxSituationCode *string `json:"taxSituationCode,omitempty"`
	// EstimatedTaxInfo holds IBPT estimated tax breakdown on responses.
	EstimatedTaxInfo *InvoiceEstimatedTaxInfo `json:"estimatedTaxInfo,omitempty"`
	// ReferencedInvoiceAccessKeyList lists referenced NF-e access keys on responses.
	ReferencedInvoiceAccessKeyList []string `json:"referencedInvoiceAccessKeyList,omitempty"`
}

// InvoiceTaxes aliases [SubscriptionInvoiceTaxes] so subscriptions and
// standalone fiscal invoices share the exact same response tax structure.
type InvoiceTaxes = SubscriptionInvoiceTaxes

// SubscriptionInvoiceTaxesInput configures tax rates when creating or updating
// subscription invoice settings (excludes response-only IBS/CBS/IBPT fields).
type SubscriptionInvoiceTaxesInput struct {
	// RetainISS reports whether ISS is retained by the customer.
	RetainISS bool `json:"retainIss"`
	// ISS is the municipal service tax percentage.
	ISS Decimal `json:"iss"`
	// COFINS is the COFINS tax percentage.
	COFINS Decimal `json:"cofins"`
	// CSLL is the CSLL tax percentage.
	CSLL Decimal `json:"csll"`
	// INSS is the INSS tax percentage.
	INSS Decimal `json:"inss"`
	// IR is the income tax retention percentage.
	IR Decimal `json:"ir"`
	// PIS is the PIS tax percentage.
	PIS Decimal `json:"pis"`
	// NBSCode is the optional NBS service code.
	NBSCode *string `json:"nbsCode,omitempty"`
	// FederalServiceTaxCode is the optional federal service tax code.
	FederalServiceTaxCode *string `json:"federalServiceTaxCode,omitempty"`
	// OperationCofins is the operation-level COFINS percentage.
	OperationCofins *Decimal `json:"operationCofins,omitempty"`
	// OperationIndicatorCode is the fiscal operation indicator code.
	OperationIndicatorCode *string `json:"operationIndicatorCode,omitempty"`
	// OperationPis is the operation-level PIS percentage.
	OperationPis *Decimal `json:"operationPis,omitempty"`
	// OperationTypeCode is the numeric operation type code.
	OperationTypeCode *int `json:"operationTypeCode,omitempty"`
	// PisCofinsRetentionType is the PIS/COFINS retention type code.
	PisCofinsRetentionType *string `json:"pisCofinsRetentionType,omitempty"`
	// PisCofinsTaxStatus is the PIS/COFINS tax status code.
	PisCofinsTaxStatus *string `json:"pisCofinsTaxStatus,omitempty"`
	// RealEstateInfo holds optional real-estate fiscal metadata.
	RealEstateInfo *InvoiceRealEstateInfo `json:"realEstateInfo,omitempty"`
	// TaxClassificationCode is the fiscal tax classification code.
	TaxClassificationCode *string `json:"taxClassificationCode,omitempty"`
	// TaxSituationCode is the fiscal tax situation code.
	TaxSituationCode *string `json:"taxSituationCode,omitempty"`
}

// InvoiceTaxesInput configures tax rates when creating or updating standalone
// fiscal invoices (extends [SubscriptionInvoiceTaxesInput] with
// ReferencedInvoiceAccessKeyList and excludes response-only IBS/CBS/IBPT fields).
type InvoiceTaxesInput struct {
	// RetainISS reports whether ISS is retained by the customer.
	RetainISS bool `json:"retainIss"`
	// ISS is the municipal service tax percentage.
	ISS Decimal `json:"iss"`
	// COFINS is the COFINS tax percentage.
	COFINS Decimal `json:"cofins"`
	// CSLL is the CSLL tax percentage.
	CSLL Decimal `json:"csll"`
	// INSS is the INSS tax percentage.
	INSS Decimal `json:"inss"`
	// IR is the income tax retention percentage.
	IR Decimal `json:"ir"`
	// PIS is the PIS tax percentage.
	PIS Decimal `json:"pis"`
	// NBSCode is the optional NBS service code.
	NBSCode *string `json:"nbsCode,omitempty"`
	// FederalServiceTaxCode is the optional federal service tax code.
	FederalServiceTaxCode *string `json:"federalServiceTaxCode,omitempty"`
	// OperationCofins is the operation-level COFINS percentage.
	OperationCofins *Decimal `json:"operationCofins,omitempty"`
	// OperationIndicatorCode is the fiscal operation indicator code.
	OperationIndicatorCode *string `json:"operationIndicatorCode,omitempty"`
	// OperationPis is the operation-level PIS percentage.
	OperationPis *Decimal `json:"operationPis,omitempty"`
	// OperationTypeCode is the numeric operation type code.
	OperationTypeCode *int `json:"operationTypeCode,omitempty"`
	// PisCofinsRetentionType is the PIS/COFINS retention type code.
	PisCofinsRetentionType *string `json:"pisCofinsRetentionType,omitempty"`
	// PisCofinsTaxStatus is the PIS/COFINS tax status code.
	PisCofinsTaxStatus *string `json:"pisCofinsTaxStatus,omitempty"`
	// RealEstateInfo holds optional real-estate fiscal metadata.
	RealEstateInfo *InvoiceRealEstateInfo `json:"realEstateInfo,omitempty"`
	// TaxClassificationCode is the fiscal tax classification code.
	TaxClassificationCode *string `json:"taxClassificationCode,omitempty"`
	// TaxSituationCode is the fiscal tax situation code.
	TaxSituationCode *string `json:"taxSituationCode,omitempty"`
	// ReferencedInvoiceAccessKeyList lists referenced NF-e access keys.
	ReferencedInvoiceAccessKeyList []string `json:"referencedInvoiceAccessKeyList,omitempty"`
}

// SubscriptionInvoiceSettingsCreate holds parameters for
// POST /v3/subscriptions/{id}/invoiceSettings.
type SubscriptionInvoiceSettingsCreate struct {
	// MunicipalServiceID is the Asaas municipal service identifier.
	MunicipalServiceID string `json:"municipalServiceId,omitempty"`
	// MunicipalServiceCode is the municipal service code.
	MunicipalServiceCode string `json:"municipalServiceCode,omitempty"`
	// MunicipalServiceName is the municipal service description.
	MunicipalServiceName string `json:"municipalServiceName,omitempty"`
	// Deductions is the deductions amount in BRL.
	Deductions *Money `json:"deductions,omitempty"`
	// EffectiveDatePeriod controls when the invoice is issued.
	EffectiveDatePeriod string `json:"effectiveDatePeriod,omitempty"`
	// DaysBeforeDueDate sets how many days before due date to issue the invoice.
	DaysBeforeDueDate *int `json:"daysBeforeDueDate,omitempty"`
	// ReceivedOnly issues invoices only after payment is received when true.
	ReceivedOnly *bool `json:"receivedOnly,omitempty"`
	// Observations holds notes printed on generated invoices.
	Observations *string `json:"observations,omitempty"`
	// UpdatePayment updates existing pending payments when true.
	UpdatePayment *bool `json:"updatePayment,omitempty"`
	// Taxes configures the invoice tax rates.
	Taxes *SubscriptionInvoiceTaxesInput `json:"taxes,omitempty"`
}

// SubscriptionInvoiceSettingsUpdate holds parameters for
// PUT /v3/subscriptions/{id}/invoiceSettings.
type SubscriptionInvoiceSettingsUpdate struct {
	// Deductions is the deductions amount in BRL.
	Deductions *Money `json:"deductions,omitempty"`
	// EffectiveDatePeriod controls when the invoice is issued. Although the
	// Asaas OpenAPI schema only marks taxes as required, the live API requires
	// effectiveDatePeriod on updates.
	EffectiveDatePeriod string `json:"effectiveDatePeriod,omitempty"`
	// DaysBeforeDueDate sets how many days before due date to issue the invoice.
	DaysBeforeDueDate *int `json:"daysBeforeDueDate,omitempty"`
	// ReceivedOnly issues invoices only after payment is received when true.
	ReceivedOnly *bool `json:"receivedOnly,omitempty"`
	// Observations holds notes printed on generated invoices.
	Observations *string `json:"observations,omitempty"`
	// Taxes configures the invoice tax rates.
	Taxes *SubscriptionInvoiceTaxesInput `json:"taxes,omitempty"`
}

// SubscriptionInvoiceSettings represents automatic fiscal invoice settings
// configured for a subscription.
type SubscriptionInvoiceSettings struct {
	// MunicipalServiceID is the Asaas municipal service identifier.
	MunicipalServiceID string `json:"municipalServiceId,omitempty"`
	// MunicipalServiceCode is the municipal service code.
	MunicipalServiceCode string `json:"municipalServiceCode,omitempty"`
	// MunicipalServiceName is the municipal service description.
	MunicipalServiceName string `json:"municipalServiceName,omitempty"`
	// Deductions is the deductions amount in BRL.
	Deductions *Money `json:"deductions,omitempty"`
	// EffectiveDatePeriod controls when the invoice is issued on create/update.
	EffectiveDatePeriod string `json:"effectiveDatePeriod,omitempty"`
	// InvoiceCreationPeriod reports the configured issuance period on get.
	InvoiceCreationPeriod string `json:"invoiceCreationPeriod,omitempty"`
	// DaysBeforeDueDate sets how many days before due date to issue the invoice.
	DaysBeforeDueDate *int `json:"daysBeforeDueDate,omitempty"`
	// ReceivedOnly issues invoices only after payment is received when true.
	ReceivedOnly *bool `json:"receivedOnly,omitempty"`
	// Observations holds notes printed on generated invoices.
	Observations *string `json:"observations,omitempty"`
	// UpdatePayment updates existing pending payments when true on create.
	UpdatePayment *bool `json:"updatePayment,omitempty"`
	// Taxes configures the invoice tax rates.
	Taxes *SubscriptionInvoiceTaxes `json:"taxes,omitempty"`
}

// SubscriptionInvoice represents a fiscal invoice returned by
// GET /v3/subscriptions/{id}/invoices.
type SubscriptionInvoice struct {
	// Object is the Asaas resource type ("invoice").
	Object string `json:"object"`
	// ID is the unique invoice identifier.
	ID string `json:"id"`
	// Status is the current fiscal invoice status.
	Status InvoiceStatus `json:"status"`
	// Customer is the customer identifier.
	Customer string `json:"customer"`
	// Payment is the associated payment identifier.
	Payment string `json:"payment"`
	// Installment is the associated installment identifier, if any.
	Installment string `json:"installment"`
	// Type is the invoice type.
	Type string `json:"type"`
	// StatusDescription is a human-readable status message.
	StatusDescription string `json:"statusDescription"`
	// ServiceDescription is the description of the billed service.
	ServiceDescription string `json:"serviceDescription"`
	// PDFURL is the URL to download the invoice PDF.
	PDFURL string `json:"pdfUrl"`
	// XMLURL is the URL to download the invoice XML.
	XMLURL string `json:"xmlUrl"`
	// RPSSerie is the RPS series identifier.
	RPSSerie string `json:"rpsSerie"`
	// RPSNumber is the RPS sequential number.
	RPSNumber string `json:"rpsNumber"`
	// Number is the authorized fiscal invoice number.
	Number string `json:"number"`
	// ValidationCode is the municipal verification code.
	ValidationCode string `json:"validationCode"`
	// Value is the invoice gross amount in BRL.
	Value Money `json:"value"`
	// Deductions is the deductions amount in BRL.
	Deductions *Money `json:"deductions"`
	// EffectiveDate is the effective issuance date (YYYY-MM-DD).
	EffectiveDate Date `json:"effectiveDate"`
	// Observations holds notes printed on the invoice.
	Observations string `json:"observations"`
	// EstimatedTaxesDescription describes estimated taxes.
	EstimatedTaxesDescription string `json:"estimatedTaxesDescription"`
	// ExternalReference is the caller's external identifier.
	ExternalReference string `json:"externalReference"`
	// MunicipalServiceID is the municipal service identifier.
	MunicipalServiceID string `json:"municipalServiceId"`
	// MunicipalServiceCode is the municipal service code.
	MunicipalServiceCode string `json:"municipalServiceCode"`
	// MunicipalServiceName is the municipal service name.
	MunicipalServiceName string `json:"municipalServiceName"`
	// Taxes holds the tax breakdown for the invoice.
	Taxes *SubscriptionInvoiceTaxes `json:"taxes"`
}

// SubscriptionListInvoicesOptions configures pagination and filters for
// GET /v3/subscriptions/{id}/invoices.
type SubscriptionListInvoicesOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// EffectiveDateFrom filters by effectiveDate[ge].
	EffectiveDateFrom Date
	// EffectiveDateTo filters by effectiveDate[le].
	EffectiveDateTo Date
	// ExternalReference filters by caller external reference.
	ExternalReference string
	// Status filters by fiscal invoice status.
	Status InvoiceStatus
	// Customer filters by customer identifier.
	Customer string
}

// toQuery validates pagination bounds and encodes o into URL query parameters.
func (o SubscriptionListInvoicesOptions) toQuery() (url.Values, error) {
	q, err := o.ListOptions.toQuery()
	if err != nil {
		return nil, err
	}
	setDateIfValid(q, "effectiveDate[ge]", o.EffectiveDateFrom)
	setDateIfValid(q, "effectiveDate[le]", o.EffectiveDateTo)
	setIfNonEmpty(q, "externalReference", o.ExternalReference)
	setIfNonEmpty(q, "status", string(o.Status))
	setIfNonEmpty(q, "customer", o.Customer)
	return q, nil
}

// SubscriptionsService provides operations on Asaas subscriptions
// (/v3/subscriptions). It is safe for concurrent use.
type SubscriptionsService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}

// Get retrieves a single [Subscription] by id (GET /v3/subscriptions/{id}).
func (s *SubscriptionsService) Get(ctx context.Context, id string) (Subscription, *Response, error) {
	var out Subscription
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"subscriptions", id},
	}, &out)
	if err != nil {
		return Subscription{}, resp, err
	}
	return out, resp, nil
}

// List retrieves a [Page] of [Subscription] resources (GET /v3/subscriptions).
func (s *SubscriptionsService) List(ctx context.Context, opts SubscriptionListOptions) (Page[Subscription], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[Subscription]{}, nil, err
	}
	var out Page[Subscription]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"subscriptions"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[Subscription]{}, resp, err
	}
	return out, resp, nil
}

// All returns a lazy [iter.Seq2] iterator over all [Subscription] resources
// matching opts.
func (s *SubscriptionsService) All(ctx context.Context, opts SubscriptionListOptions) iter.Seq2[Subscription, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, pageOpts ListOptions) (Page[Subscription], error) {
		cur := opts
		cur.ListOptions = pageOpts
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// Create creates a new subscription (POST /v3/subscriptions). Create is never
// retried automatically.
func (s *SubscriptionsService) Create(ctx context.Context, in SubscriptionCreate) (Subscription, *Response, error) {
	if err := in.validate(); err != nil {
		return Subscription{}, nil, err
	}
	var out Subscription
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"subscriptions"},
		body:         in,
	}, &out)
	if err != nil {
		return Subscription{}, resp, err
	}
	return out, resp, nil
}

// CreateWithCreditCard creates a credit card subscription
// (POST /v3/subscriptions/). It is never retried automatically.
func (s *SubscriptionsService) CreateWithCreditCard(ctx context.Context, in SubscriptionCreateWithCreditCard) (Subscription, *Response, error) {
	if err := in.validate(); err != nil {
		return Subscription{}, nil, err
	}
	var out Subscription
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"subscriptions"},
		trailingSlash: true,
		body:          in,
	}, &out)
	if err != nil {
		return Subscription{}, resp, err
	}
	return out, resp, nil
}

// Update modifies an existing subscription (PUT /v3/subscriptions/{id}). It is
// never retried automatically.
func (s *SubscriptionsService) Update(ctx context.Context, id string, in SubscriptionUpdate) (Subscription, *Response, error) {
	var out Subscription
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"subscriptions", id},
		body:         in,
	}, &out)
	if err != nil {
		return Subscription{}, resp, err
	}
	return out, resp, nil
}

// Delete removes an existing subscription (DELETE /v3/subscriptions/{id}). It
// is never retried automatically.
func (s *SubscriptionsService) Delete(ctx context.Context, id string) (SubscriptionDeleteResult, *Response, error) {
	var out SubscriptionDeleteResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"subscriptions", id},
	}, &out)
	if err != nil {
		return SubscriptionDeleteResult{}, resp, err
	}
	return out, resp, nil
}

// UpdateCreditCard replaces the credit card attached to subscription id
// (POST /v3/subscriptions/{id}/updateCreditCard). It is never retried
// automatically.
func (s *SubscriptionsService) UpdateCreditCard(ctx context.Context, id string, in SubscriptionUpdateCreditCard) (Subscription, *Response, error) {
	if strings.TrimSpace(in.RemoteIP) == "" {
		return Subscription{}, nil, errors.New("asaas: subscription update credit card requires remoteIp")
	}
	var out Subscription
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"subscriptions", id, "updateCreditCard"},
		body:         in,
	}, &out)
	if err != nil {
		return Subscription{}, resp, err
	}
	return out, resp, nil
}

// ListPayments retrieves a [Page] of [Payment] charges generated by
// subscription id (GET /v3/subscriptions/{id}/payments).
func (s *SubscriptionsService) ListPayments(ctx context.Context, id string, opts SubscriptionListPaymentsOptions) (Page[Payment], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[Payment]{}, nil, err
	}
	var out Page[Payment]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"subscriptions", id, "payments"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[Payment]{}, resp, err
	}
	return out, resp, nil
}

// AllPayments returns a lazy [iter.Seq2] iterator over all [Payment] charges
// generated by subscription id.
func (s *SubscriptionsService) AllPayments(ctx context.Context, id string, opts SubscriptionListPaymentsOptions) iter.Seq2[Payment, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, pageOpts ListOptions) (Page[Payment], error) {
		cur := opts
		cur.ListOptions = pageOpts
		page, _, err := s.ListPayments(ctx, id, cur)
		return page, err
	})
}

// PaymentBook streams the subscription payment book PDF into dst
// (GET /v3/subscriptions/{id}/paymentBook).
func (s *SubscriptionsService) PaymentBook(ctx context.Context, id string, opts SubscriptionPaymentBookOptions, dst io.Writer) (DownloadMetadata, *Response, error) {
	httpResp, respMeta, err := s.client.doStream(ctx, requestOptions{ //nolint:bodyclose // streamDownload always closes httpResp.Body
		method:       http.MethodGet,
		pathSegments: []string{"subscriptions", id, "paymentBook"},
		query:        opts.toQuery(),
	})
	if err != nil {
		return DownloadMetadata{}, respMeta, err
	}
	meta, err := streamDownload(ctx, httpResp, dst, opts.Download, s.client.now)
	return meta, respMeta, err
}

// SavePaymentBook streams the subscription payment book PDF atomically into
// destPath (GET /v3/subscriptions/{id}/paymentBook).
func (s *SubscriptionsService) SavePaymentBook(ctx context.Context, id string, opts SubscriptionPaymentBookOptions, destPath string) (DownloadMetadata, *Response, error) {
	httpResp, respMeta, err := s.client.doStream(ctx, requestOptions{ //nolint:bodyclose // saveDownloadToFile always closes httpResp.Body
		method:       http.MethodGet,
		pathSegments: []string{"subscriptions", id, "paymentBook"},
		query:        opts.toQuery(),
	})
	if err != nil {
		return DownloadMetadata{}, respMeta, err
	}
	meta, err := saveDownloadToFile(ctx, httpResp, destPath, opts.Download, s.client.now)
	return meta, respMeta, err
}

// ListInvoices retrieves a [Page] of fiscal invoices for subscription id
// (GET /v3/subscriptions/{id}/invoices).
func (s *SubscriptionsService) ListInvoices(ctx context.Context, id string, opts SubscriptionListInvoicesOptions) (Page[SubscriptionInvoice], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[SubscriptionInvoice]{}, nil, err
	}
	var out Page[SubscriptionInvoice]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"subscriptions", id, "invoices"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[SubscriptionInvoice]{}, resp, err
	}
	return out, resp, nil
}

// AllInvoices returns a lazy [iter.Seq2] iterator over all fiscal invoices for
// subscription id.
func (s *SubscriptionsService) AllInvoices(ctx context.Context, id string, opts SubscriptionListInvoicesOptions) iter.Seq2[SubscriptionInvoice, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, pageOpts ListOptions) (Page[SubscriptionInvoice], error) {
		cur := opts
		cur.ListOptions = pageOpts
		page, _, err := s.ListInvoices(ctx, id, cur)
		return page, err
	})
}

// GetInvoiceSettings retrieves automatic invoice configuration for
// subscription id (GET /v3/subscriptions/{id}/invoiceSettings).
func (s *SubscriptionsService) GetInvoiceSettings(ctx context.Context, id string) (SubscriptionInvoiceSettings, *Response, error) {
	var out SubscriptionInvoiceSettings
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"subscriptions", id, "invoiceSettings"},
	}, &out)
	if err != nil {
		return SubscriptionInvoiceSettings{}, resp, err
	}
	return out, resp, nil
}

// CreateInvoiceSettings creates automatic invoice configuration for
// subscription id (POST /v3/subscriptions/{id}/invoiceSettings). It is never
// retried automatically.
func (s *SubscriptionsService) CreateInvoiceSettings(ctx context.Context, id string, in SubscriptionInvoiceSettingsCreate) (SubscriptionInvoiceSettings, *Response, error) {
	if in.Taxes == nil {
		return SubscriptionInvoiceSettings{}, nil, errors.New("asaas: subscription invoice settings create requires taxes")
	}
	var out SubscriptionInvoiceSettings
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"subscriptions", id, "invoiceSettings"},
		body:         in,
	}, &out)
	if err != nil {
		return SubscriptionInvoiceSettings{}, resp, err
	}
	return out, resp, nil
}

// UpdateInvoiceSettings updates automatic invoice configuration for
// subscription id (PUT /v3/subscriptions/{id}/invoiceSettings). It is never
// retried automatically.
func (s *SubscriptionsService) UpdateInvoiceSettings(ctx context.Context, id string, in SubscriptionInvoiceSettingsUpdate) (SubscriptionInvoiceSettings, *Response, error) {
	if in.Taxes == nil {
		return SubscriptionInvoiceSettings{}, nil, errors.New("asaas: subscription invoice settings update requires taxes")
	}
	var out SubscriptionInvoiceSettings
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"subscriptions", id, "invoiceSettings"},
		body:         in,
	}, &out)
	if err != nil {
		return SubscriptionInvoiceSettings{}, resp, err
	}
	return out, resp, nil
}

// DeleteInvoiceSettings removes automatic invoice configuration from
// subscription id (DELETE /v3/subscriptions/{id}/invoiceSettings). It is never
// retried automatically.
func (s *SubscriptionsService) DeleteInvoiceSettings(ctx context.Context, id string) (SubscriptionDeleteResult, *Response, error) {
	var out SubscriptionDeleteResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"subscriptions", id, "invoiceSettings"},
	}, &out)
	if err != nil {
		return SubscriptionDeleteResult{}, resp, err
	}
	return out, resp, nil
}
