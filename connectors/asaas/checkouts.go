package asaas

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
)

// CheckoutStatus identifies the lifecycle state of a checkout session.
type CheckoutStatus string

// Known [CheckoutStatus] values returned by the Asaas API.
const (
	// CheckoutStatusActive indicates an open checkout session.
	CheckoutStatusActive CheckoutStatus = "ACTIVE"
	// CheckoutStatusExpired indicates an expired checkout session.
	CheckoutStatusExpired CheckoutStatus = "EXPIRED"
	// CheckoutStatusPaid indicates a completed checkout session.
	CheckoutStatusPaid CheckoutStatus = "PAID"
	// CheckoutStatusCanceled indicates a canceled checkout session.
	CheckoutStatusCanceled CheckoutStatus = "CANCELED"
)

// CheckoutCallback configures redirect URLs for a checkout session.
type CheckoutCallback struct {
	// SuccessURL is the redirect URL on payment success (required).
	SuccessURL string `json:"successUrl"`
	// CancelURL is the redirect URL when the buyer cancels (required).
	CancelURL string `json:"cancelUrl"`
	// ExpiredURL is the optional redirect URL when the session expires.
	ExpiredURL *string `json:"expiredUrl,omitempty"`
}

// CheckoutItem describes a line item in a checkout session.
type CheckoutItem struct {
	// Name is the item name (required).
	Name string `json:"name"`
	// Description is the optional item description.
	Description *string `json:"description,omitempty"`
	// ExternalReference is the caller's external identifier for the item.
	ExternalReference *string `json:"externalReference,omitempty"`
	// Quantity is the item quantity (required).
	Quantity int `json:"quantity"`
	// Value is the unit price in BRL (required).
	Value Money `json:"value"`
	// ImageBase64 is the base64-encoded product image (required by API).
	ImageBase64 string `json:"imageBase64"`
}

// CheckoutInstallment configures installment options for a checkout session.
type CheckoutInstallment struct {
	// MaxInstallmentCount caps the number of installments offered.
	MaxInstallmentCount int `json:"maxInstallmentCount"`
}

// CheckoutSubscription configures subscription options for a checkout session.
type CheckoutSubscription struct {
	// Cycle is the recurrence billing cycle.
	Cycle SubscriptionCycle `json:"cycle"`
	// NextDueDate is the first due date (YYYY-MM-DD).
	NextDueDate *Date `json:"nextDueDate,omitempty"`
	// EndDate is the optional end date (YYYY-MM-DD).
	EndDate *Date `json:"endDate,omitempty"`
}

// CheckoutSplit configures or reports a split rule on a checkout session.
type CheckoutSplit struct {
	// WalletID is the destination Asaas wallet identifier (required).
	WalletID string `json:"walletId"`
	// FixedValue is the fixed BRL amount.
	FixedValue *Money `json:"fixedValue,omitempty"`
	// PercentageValue is the percentage rate.
	PercentageValue *Decimal `json:"percentageValue,omitempty"`
	// TotalFixedValue is the total fixed BRL amount across installments.
	TotalFixedValue *Money `json:"totalFixedValue,omitempty"`
}

// CheckoutCustomerData pre-fills buyer information on a checkout session.
// Formatting, logging, and public JSON marshaling redact personal documents.
type CheckoutCustomerData struct {
	// Name is the buyer name.
	Name *string `json:"name,omitempty"`
	// CPFCNPJ is the buyer CPF or CNPJ.
	CPFCNPJ *string `json:"cpfCnpj,omitempty"`
	// Email is the buyer email address.
	Email *string `json:"email,omitempty"`
	// Phone is the buyer phone number.
	Phone *string `json:"phone,omitempty"`
	// Address is the street address.
	Address *string `json:"address,omitempty"`
	// AddressNumber is the street number.
	AddressNumber *int `json:"addressNumber,omitempty"`
	// Complement is the address complement.
	Complement *string `json:"complement,omitempty"`
	// Province is the neighborhood.
	Province *string `json:"province,omitempty"`
	// PostalCode is the postal code (CEP).
	PostalCode *string `json:"postalCode,omitempty"`
	// City is the Asaas city identifier.
	City *int `json:"city,omitempty"`
}

// String redacts buyer personal data.
func (CheckoutCustomerData) String() string { return redactedValue }

// GoString redacts buyer personal data in %#v formatting.
func (CheckoutCustomerData) GoString() string {
	return "asaas.CheckoutCustomerData{" + redactedValue + "}"
}

// Format redacts buyer personal data for all fmt verbs.
func (CheckoutCustomerData) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts buyer personal data in slog output.
func (CheckoutCustomerData) LogValue() slog.Value { return slog.StringValue(redactedValue) }

// CheckoutSession represents an Asaas checkout session returned by the API.
type CheckoutSession struct {
	// ID is the unique checkout session identifier.
	ID string `json:"id"`
	// Link is the hosted checkout URL for the buyer.
	Link string `json:"link"`
	// Status is the current session status.
	Status CheckoutStatus `json:"status"`
	// MinutesToExpire is the session TTL in minutes.
	MinutesToExpire *int `json:"minutesToExpire"`
	// ExternalReference is the caller's external identifier.
	ExternalReference string `json:"externalReference"`
	// BillingTypes lists allowed payment methods.
	BillingTypes []BillingType `json:"billingTypes"`
	// ChargeTypes lists allowed charge types.
	ChargeTypes []ChargeType `json:"chargeTypes"`
	// Callback holds redirect URLs.
	Callback *CheckoutCallback `json:"callback"`
	// Items lists the checkout line items.
	Items []CheckoutItem `json:"items"`
	// Subscription holds subscription settings, if enabled.
	Subscription *CheckoutSubscription `json:"subscription"`
	// Installment holds installment settings, if enabled.
	Installment *CheckoutInstallment `json:"installment"`
	// Split holds split rules (note: Asaas returns "split" singular in responses).
	Split []CheckoutSplit `json:"split"`
	// CustomerData holds pre-filled buyer information.
	CustomerData *CheckoutCustomerData `json:"customerData"`
}

// resourceID implements [hasResourceID].
func (c *CheckoutSession) resourceID() string { return c.ID }

// CheckoutSessionCreate holds parameters for creating a checkout session
// (POST /v3/checkouts).
type CheckoutSessionCreate struct {
	// BillingTypes lists allowed payment methods (required).
	BillingTypes []BillingType `json:"billingTypes"`
	// ChargeTypes lists allowed charge types (required).
	ChargeTypes []ChargeType `json:"chargeTypes"`
	// MinutesToExpire sets the session TTL in minutes.
	MinutesToExpire *int `json:"minutesToExpire,omitempty"`
	// ExternalReference is the caller's external identifier.
	ExternalReference *string `json:"externalReference,omitempty"`
	// Callback configures redirect URLs (required).
	Callback CheckoutCallback `json:"callback"`
	// Items lists line items (required).
	Items []CheckoutItem `json:"items"`
	// CustomerData pre-fills buyer information.
	CustomerData *CheckoutCustomerData `json:"customerData,omitempty"`
	// Subscription configures subscription checkout.
	Subscription *CheckoutSubscription `json:"subscription,omitempty"`
	// Installment configures installment checkout.
	Installment *CheckoutInstallment `json:"installment,omitempty"`
	// Splits configures split rules (note: Asaas expects "splits" plural in requests).
	Splits []CheckoutSplit `json:"splits,omitempty"`
}

// validate checks required fields on [CheckoutSessionCreate].
func (in CheckoutSessionCreate) validate() error {
	if len(in.BillingTypes) == 0 {
		return errors.New("asaas: checkout create requires billingTypes")
	}
	if len(in.ChargeTypes) == 0 {
		return errors.New("asaas: checkout create requires chargeTypes")
	}
	if len(in.Items) == 0 {
		return errors.New("asaas: checkout create requires items")
	}
	if in.Callback.SuccessURL == "" || in.Callback.CancelURL == "" {
		return errors.New("asaas: checkout create requires callback.successUrl and callback.cancelUrl")
	}
	return nil
}

// CheckoutsService provides operations on Asaas checkout sessions
// (/v3/checkouts). It is safe for concurrent use.
type CheckoutsService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}

// Create creates a new checkout session (POST /v3/checkouts). Create is never
// retried automatically.
func (s *CheckoutsService) Create(ctx context.Context, in CheckoutSessionCreate) (CheckoutSession, *Response, error) {
	if err := in.validate(); err != nil {
		return CheckoutSession{}, nil, err
	}
	var out CheckoutSession
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"checkouts"},
		body:         in,
	}, &out)
	if err != nil {
		return CheckoutSession{}, resp, err
	}
	return out, resp, nil
}

// Cancel cancels an active checkout session (POST /v3/checkouts/{id}/cancel).
// It is never retried automatically.
func (s *CheckoutsService) Cancel(ctx context.Context, id string) (CheckoutSession, *Response, error) {
	var out CheckoutSession
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"checkouts", id, "cancel"},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return CheckoutSession{}, resp, err
	}
	return out, resp, nil
}
