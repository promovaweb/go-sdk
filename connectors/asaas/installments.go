package asaas

import (
	"bytes"
	"context"
	"encoding/json"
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

// InstallmentRefund represents a refund record attached to an [Installment].
type InstallmentRefund struct {
	// DateCreated is the refund creation timestamp ("YYYY-MM-DD HH:MM:SS").
	DateCreated string `json:"dateCreated"`
	// Status is the refund processing status.
	Status RefundStatus `json:"status"`
	// Value is the refunded amount in BRL.
	Value *Money `json:"value"`
	// EndToEndIdentifier is the Pix end-to-end identifier, when applicable.
	EndToEndIdentifier string `json:"endToEndIdentifier"`
	// Description is the refund reason or note.
	Description string `json:"description"`
	// EffectiveDate is the timestamp when the refund became effective.
	EffectiveDate string `json:"effectiveDate"`
	// TransactionReceiptURL is the URL to the refund receipt, when available.
	TransactionReceiptURL string `json:"transactionReceiptUrl"`
	// RefundedSplits lists splits reversed by this refund.
	RefundedSplits []PaymentRefundedSplit `json:"refundedSplits"`
	// PaymentID is the identifier of the refunded installment charge.
	PaymentID string `json:"paymentId"`
}

// Installment represents an Asaas installment plan returned by the API.
type Installment struct {
	// Object is the Asaas resource type ("installment").
	Object string `json:"object"`
	// ID is the unique installment identifier.
	ID string `json:"id"`
	// Value is the total installment plan amount in BRL.
	Value Money `json:"value"`
	// NetValue is the net amount credited after Asaas fees, in BRL.
	NetValue *Money `json:"netValue"`
	// PaymentValue is the amount of each individual parcel in BRL.
	PaymentValue *Money `json:"paymentValue"`
	// InstallmentCount is the total number of parcels.
	InstallmentCount int `json:"installmentCount"`
	// BillingType is the payment method for the installment plan.
	BillingType BillingType `json:"billingType"`
	// PaymentDate is the settlement date (YYYY-MM-DD), when paid.
	PaymentDate Date `json:"paymentDate"`
	// Description is the installment description.
	Description string `json:"description"`
	// ExpirationDay is the day of the month parcels fall due.
	ExpirationDay int `json:"expirationDay"`
	// DateCreated is the creation date (YYYY-MM-DD).
	DateCreated Date `json:"dateCreated"`
	// Customer is the unique customer identifier.
	Customer string `json:"customer"`
	// PaymentLink is the originating payment link identifier, if any.
	PaymentLink string `json:"paymentLink"`
	// CheckoutSession is the associated checkout session identifier, if any.
	CheckoutSession string `json:"checkoutSession"`
	// TransactionReceiptURL is the URL to the payment receipt, when available.
	TransactionReceiptURL string `json:"transactionReceiptUrl"`
	// Chargeback holds chargeback details when a dispute exists.
	Chargeback *PaymentChargeback `json:"chargeback"`
	// CreditCard holds masked card details for card installments.
	CreditCard *CreditCardInfo `json:"creditCard"`
	// Deleted reports whether the installment plan was removed.
	Deleted bool `json:"deleted"`
	// Refunds lists refunds performed on this installment plan.
	Refunds []InstallmentRefund `json:"refunds"`
	// ThreeDSecureChallengeURL is the 3DS2 challenge URL when required.
	ThreeDSecureChallengeURL string `json:"threeDSecureChallengeUrl"`
}

// resourceID implements [hasResourceID] so 2xx responses missing an id return
// [*ResponseDecodeError].
func (i *Installment) resourceID() string { return i.ID }

// InstallmentSplitRequest configures a split rule on an installment plan.
type InstallmentSplitRequest struct {
	// WalletID is the destination Asaas wallet identifier (required).
	WalletID string `json:"walletId"`
	// FixedValue sets a fixed BRL amount per parcel.
	FixedValue *Money `json:"fixedValue,omitempty"`
	// PercentualValue sets a percentage of the net parcel value.
	PercentualValue *Decimal `json:"percentualValue,omitempty"`
	// TotalFixedValue sets a total fixed BRL amount across all parcels.
	TotalFixedValue *Money `json:"totalFixedValue,omitempty"`
	// ExternalReference is the caller's external identifier for the split.
	ExternalReference *string `json:"externalReference,omitempty"`
	// Description is a free-form note about the split.
	Description *string `json:"description,omitempty"`
	// InstallmentNumber restricts the split to a specific parcel number.
	InstallmentNumber *int `json:"installmentNumber,omitempty"`
}

// InstallmentSplit represents a split returned by PUT /v3/installments/{id}/splits.
type InstallmentSplit struct {
	// ID is the unique split identifier.
	ID string `json:"id"`
	// WalletID is the destination Asaas wallet identifier.
	WalletID string `json:"walletId"`
	// FixedValue is the fixed split amount in BRL, when configured.
	FixedValue *Money `json:"fixedValue"`
	// PercentualValue is the percentage split rate, when configured.
	PercentualValue *Decimal `json:"percentualValue"`
	// TotalValue is the effective split amount in BRL.
	TotalValue *Money `json:"totalValue"`
	// CancellationReason explains why the split was canceled, if applicable.
	CancellationReason SplitCancellationReason `json:"cancellationReason"`
	// Status is the current split status.
	Status SplitStatus `json:"status"`
	// ExternalReference is the caller's external identifier.
	ExternalReference string `json:"externalReference"`
	// Description is a free-form note about the split.
	Description string `json:"description"`
	// InstallmentNumber is the specific parcel number, when restricted.
	InstallmentNumber *int `json:"installmentNumber"`
}

// InstallmentCreate holds parameters for creating an installment plan
// (POST /v3/installments).
type InstallmentCreate struct {
	// InstallmentCount is the number of parcels (required).
	InstallmentCount int `json:"installmentCount"`
	// Customer is the unique Asaas customer identifier (required).
	Customer string `json:"customer"`
	// Value is the per-parcel amount in BRL (use Value or TotalValue).
	Value *Money `json:"value,omitempty"`
	// TotalValue is the total installment plan amount in BRL (use Value or TotalValue).
	TotalValue *Money `json:"totalValue,omitempty"`
	// BillingType is the payment method (required).
	BillingType BillingType `json:"billingType"`
	// DueDate is the due date of the first parcel in YYYY-MM-DD (required).
	DueDate Date `json:"dueDate"`
	// Description is the installment description.
	Description *string `json:"description,omitempty"`
	// PostalService enables mailing bank slips via Correios when true.
	PostalService *bool `json:"postalService,omitempty"`
	// DaysAfterDueDateToRegistrationCancellation cancels unpaid boletos after N days.
	DaysAfterDueDateToRegistrationCancellation *int `json:"daysAfterDueDateToRegistrationCancellation,omitempty"`
	// PaymentExternalReference sets the external reference on generated payments.
	PaymentExternalReference *string `json:"paymentExternalReference,omitempty"`
	// Discount configures early-payment discount rules.
	Discount *PaymentDiscount `json:"discount,omitempty"`
	// Interest configures monthly late-payment interest.
	Interest *PaymentInterest `json:"interest,omitempty"`
	// Fine configures late-payment fine.
	Fine *PaymentFine `json:"fine,omitempty"`
	// Splits configures split destinations across the installment plan.
	Splits []InstallmentSplitRequest `json:"splits,omitempty"`
}

// validate checks required fields on [InstallmentCreate]. The Asaas API
// accepts either Value (per parcel) or TotalValue (plan total), so at least
// one positive amount is required.
func (in InstallmentCreate) validate() error {
	if in.InstallmentCount <= 0 {
		return errors.New("asaas: installment create requires positive installmentCount")
	}
	if strings.TrimSpace(in.Customer) == "" {
		return errors.New("asaas: installment create requires customer")
	}
	if strings.TrimSpace(string(in.BillingType)) == "" {
		return errors.New("asaas: installment create requires billingType")
	}
	if !in.DueDate.IsValid() {
		return errors.New("asaas: installment create requires valid dueDate")
	}
	hasValue := in.Value != nil && in.Value.Currency() != "" && in.Value.Minor() > 0
	hasTotal := in.TotalValue != nil && in.TotalValue.Currency() != "" && in.TotalValue.Minor() > 0
	if !hasValue && !hasTotal {
		return errors.New("asaas: installment create requires positive value or totalValue")
	}
	return nil
}

// InstallmentCreateWithCreditCard holds parameters for creating a credit card
// installment plan (POST /v3/installments/). Formatting and logging methods
// redact sensitive card, token, and holder data.
type InstallmentCreateWithCreditCard struct {
	// InstallmentCount is the number of parcels (required).
	InstallmentCount int `json:"installmentCount"`
	// Customer is the unique Asaas customer identifier (required).
	Customer string `json:"customer"`
	// Value is the per-parcel amount in BRL.
	Value *Money `json:"value,omitempty"`
	// TotalValue is the total installment plan amount in BRL.
	TotalValue *Money `json:"totalValue,omitempty"`
	// BillingType is the payment method, typically [BillingTypeCreditCard] (required).
	BillingType BillingType `json:"billingType"`
	// DueDate is the due date of the first parcel in YYYY-MM-DD (required).
	DueDate Date `json:"dueDate"`
	// Description is the installment description.
	Description *string `json:"description,omitempty"`
	// PostalService enables mailing via Correios when true.
	PostalService *bool `json:"postalService,omitempty"`
	// DaysAfterDueDateToRegistrationCancellation cancels unpaid charges after N days.
	DaysAfterDueDateToRegistrationCancellation *int `json:"daysAfterDueDateToRegistrationCancellation,omitempty"`
	// PaymentExternalReference sets the external reference on generated payments.
	PaymentExternalReference *string `json:"paymentExternalReference,omitempty"`
	// Discount configures early-payment discount rules.
	Discount *PaymentDiscount `json:"discount,omitempty"`
	// Interest configures monthly late-payment interest.
	Interest *PaymentInterest `json:"interest,omitempty"`
	// Fine configures late-payment fine.
	Fine *PaymentFine `json:"fine,omitempty"`
	// Splits configures split destinations.
	Splits []InstallmentSplitRequest `json:"splits,omitempty"`
	// CreditCard holds raw credit card details when not using CreditCardToken.
	CreditCard *CreditCard `json:"creditCard,omitempty"`
	// CreditCardHolderInfo holds cardholder billing details when not using CreditCardToken.
	CreditCardHolderInfo *CreditCardHolderInfo `json:"creditCardHolderInfo,omitempty"`
	// CreditCardToken charges a previously tokenized card.
	CreditCardToken *string `json:"creditCardToken,omitempty"`
	// AuthorizeOnly pre-authorizes the card without capturing immediately when true.
	AuthorizeOnly *bool `json:"authorizeOnly,omitempty"`
	// RemoteIP is the customer IP address (required).
	RemoteIP string `json:"remoteIp"`
	// ThreeDSecure configures 3DS2 challenge callback settings.
	ThreeDSecure *CreditCardThreeDSecure `json:"threeDSecure,omitempty"`
	// DeviceInfo holds browser telemetry for 3DS2 authentication.
	DeviceInfo *CreditCardDeviceInfo `json:"deviceInfo,omitempty"`
}

// String redacts sensitive card, token, and holder fields.
func (InstallmentCreateWithCreditCard) String() string { return redactedValue }

// GoString redacts sensitive card, token, and holder fields in %#v formatting.
func (InstallmentCreateWithCreditCard) GoString() string {
	return "asaas.InstallmentCreateWithCreditCard{" + redactedValue + "}"
}

// Format redacts sensitive card, token, and holder fields for all fmt verbs.
func (InstallmentCreateWithCreditCard) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts sensitive card, token, and holder fields in slog output.
func (InstallmentCreateWithCreditCard) LogValue() slog.Value {
	return slog.StringValue(redactedValue)
}

// MarshalJSON redacts sensitive card, token, and holder fields outside the SDK.
func (InstallmentCreateWithCreditCard) MarshalJSON() ([]byte, error) { return marshalRedactedJSON() }

// validate checks required fields on [InstallmentCreateWithCreditCard].
func (in InstallmentCreateWithCreditCard) validate() error {
	if in.InstallmentCount <= 0 {
		return errors.New("asaas: installment create with credit card requires positive installmentCount")
	}
	if strings.TrimSpace(in.Customer) == "" {
		return errors.New("asaas: installment create with credit card requires customer")
	}
	if strings.TrimSpace(string(in.BillingType)) == "" {
		return errors.New("asaas: installment create with credit card requires billingType")
	}
	if !in.DueDate.IsValid() {
		return errors.New("asaas: installment create with credit card requires valid dueDate")
	}
	hasValue := in.Value != nil && in.Value.Currency() != "" && in.Value.Minor() > 0
	hasTotal := in.TotalValue != nil && in.TotalValue.Currency() != "" && in.TotalValue.Minor() > 0
	if !hasValue && !hasTotal {
		return errors.New("asaas: installment create with credit card requires positive value or totalValue")
	}
	if strings.TrimSpace(in.RemoteIP) == "" {
		return errors.New("asaas: installment create with credit card requires remoteIp")
	}
	return nil
}

// wirePayload returns the unredacted wire struct for API serialization.
func (in InstallmentCreateWithCreditCard) wirePayload() any {
	type wireInstallmentCC struct {
		// InstallmentCount is the parcel count.
		InstallmentCount int `json:"installmentCount"`
		// Customer is the customer ID.
		Customer string `json:"customer"`
		// Value is the per-parcel amount.
		Value *Money `json:"value,omitempty"`
		// TotalValue is the total amount.
		TotalValue *Money `json:"totalValue,omitempty"`
		// BillingType is the payment method.
		BillingType BillingType `json:"billingType"`
		// DueDate is the first due date.
		DueDate Date `json:"dueDate"`
		// Description is the description.
		Description *string `json:"description,omitempty"`
		// PostalService is the postal service flag.
		PostalService *bool `json:"postalService,omitempty"`
		// DaysAfterDueDateToRegistrationCancellation is cancellation days.
		DaysAfterDueDateToRegistrationCancellation *int `json:"daysAfterDueDateToRegistrationCancellation,omitempty"`
		// PaymentExternalReference is the external reference.
		PaymentExternalReference *string `json:"paymentExternalReference,omitempty"`
		// Discount is the discount config.
		Discount *PaymentDiscount `json:"discount,omitempty"`
		// Interest is the interest config.
		Interest *PaymentInterest `json:"interest,omitempty"`
		// Fine is the fine config.
		Fine *PaymentFine `json:"fine,omitempty"`
		// Splits are the split rules.
		Splits []InstallmentSplitRequest `json:"splits,omitempty"`
		// CreditCard is the unredacted card data.
		CreditCard *wireCreditCard `json:"creditCard,omitempty"`
		// CreditCardHolderInfo is the unredacted holder data.
		CreditCardHolderInfo *wireCreditCardHolderInfo `json:"creditCardHolderInfo,omitempty"`
		// CreditCardToken is the card token.
		CreditCardToken *string `json:"creditCardToken,omitempty"`
		// AuthorizeOnly is the pre-auth flag.
		AuthorizeOnly *bool `json:"authorizeOnly,omitempty"`
		// RemoteIP is the customer IP.
		RemoteIP string `json:"remoteIp"`
		// ThreeDSecure is the 3DS2 config.
		ThreeDSecure *CreditCardThreeDSecure `json:"threeDSecure,omitempty"`
		// DeviceInfo is the 3DS2 telemetry.
		DeviceInfo *CreditCardDeviceInfo `json:"deviceInfo,omitempty"`
	}
	return wireInstallmentCC{
		InstallmentCount: in.InstallmentCount,
		Customer:         in.Customer,
		Value:            in.Value,
		TotalValue:       in.TotalValue,
		BillingType:      in.BillingType,
		DueDate:          in.DueDate,
		Description:      in.Description,
		PostalService:    in.PostalService,
		DaysAfterDueDateToRegistrationCancellation: in.DaysAfterDueDateToRegistrationCancellation,
		PaymentExternalReference:                   in.PaymentExternalReference,
		Discount:                                   in.Discount,
		Interest:                                   in.Interest,
		Fine:                                       in.Fine,
		Splits:                                     in.Splits,
		CreditCard:                                 toWireCreditCard(in.CreditCard),
		CreditCardHolderInfo:                       toWireCreditCardHolderInfo(in.CreditCardHolderInfo),
		CreditCardToken:                            in.CreditCardToken,
		AuthorizeOnly:                              in.AuthorizeOnly,
		RemoteIP:                                   in.RemoteIP,
		ThreeDSecure:                               in.ThreeDSecure,
		DeviceInfo:                                 in.DeviceInfo,
	}
}

// InstallmentDeleteResult holds the confirmation returned when deleting an
// installment plan.
type InstallmentDeleteResult struct {
	// ID is the unique identifier of the deleted installment plan.
	ID string `json:"id"`
	// Deleted reports whether the installment plan was removed.
	Deleted bool `json:"deleted"`
}

// InstallmentPaymentDeleted describes an individual parcel removed by
// DELETE /v3/installments/{id}/payments.
type InstallmentPaymentDeleted struct {
	// ID is the payment identifier.
	ID string `json:"id"`
	// Deleted reports whether this parcel was removed.
	Deleted bool `json:"deleted"`
	// InstallmentNumber is the 1-based parcel index.
	InstallmentNumber int `json:"installmentNumber"`
}

// UnmarshalJSON decodes [InstallmentPaymentDeleted], accepting installmentNumber
// as either a JSON integer or a quoted string (the Asaas OpenAPI schema types
// it as string while its example is an integer).
func (d *InstallmentPaymentDeleted) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var raw struct {
		// ID is the payment identifier.
		ID string `json:"id"`
		// Deleted reports whether this parcel was removed.
		Deleted bool `json:"deleted"`
		// InstallmentNumber is kept raw to accept either integer or string.
		InstallmentNumber json.RawMessage `json:"installmentNumber"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	d.ID = raw.ID
	d.Deleted = raw.Deleted
	if len(raw.InstallmentNumber) == 0 || string(raw.InstallmentNumber) == "null" {
		d.InstallmentNumber = 0
		return nil
	}
	if raw.InstallmentNumber[0] == '"' {
		var s string
		// raw.InstallmentNumber is already validated JSON starting with '"'.
		_ = json.Unmarshal(raw.InstallmentNumber, &s)
		if s == "" {
			d.InstallmentNumber = 0
			return nil
		}
		n, err := strconv.Atoi(s)
		if err != nil {
			return fmt.Errorf("asaas: invalid installmentNumber %q: %w", s, err)
		}
		d.InstallmentNumber = n
		return nil
	}
	return json.Unmarshal(raw.InstallmentNumber, &d.InstallmentNumber)
}

// InstallmentDeletePaymentsResult holds the confirmation returned by
// DELETE /v3/installments/{id}/payments.
type InstallmentDeletePaymentsResult struct {
	// ID is the installment identifier.
	ID string `json:"id"`
	// Deleted reports whether pending payments were canceled.
	Deleted bool `json:"deleted"`
	// DeletedPayments lists the individual canceled payments.
	DeletedPayments []InstallmentPaymentDeleted `json:"deletedPayments"`
}

// InstallmentListPaymentsOptions configures filtering and pagination for
// GET /v3/installments/{id}/payments.
type InstallmentListPaymentsOptions struct {
	// ListOptions holds pagination parameters (Limit, Offset, MaxPages).
	ListOptions
	// Status filters the installment's payments by status.
	Status PaymentStatus
}

// toQuery validates pagination bounds and encodes o into URL query parameters.
func (o InstallmentListPaymentsOptions) toQuery() (url.Values, error) {
	q, err := o.ListOptions.toQuery()
	if err != nil {
		return nil, err
	}
	setIfNonEmpty(q, "status", string(o.Status))
	return q, nil
}

// InstallmentPaymentBookOptions configures sorting and download limits for
// GET /v3/installments/{id}/paymentBook.
type InstallmentPaymentBookOptions struct {
	// Sort sets the field to sort parcels by (for example "dueDate").
	Sort string
	// Order sets the sort direction ("asc" or "desc").
	Order string
	// Download configures maximum download size and overwrite behavior.
	Download DownloadOptions
}

// toQuery encodes o's query parameters.
func (o InstallmentPaymentBookOptions) toQuery() url.Values {
	q := make(url.Values)
	setIfNonEmpty(q, "sort", o.Sort)
	setIfNonEmpty(q, "order", o.Order)
	return q
}

// InstallmentRefundRequest holds parameters for refunding an installment plan
// (POST /v3/installments/{id}/refund).
type InstallmentRefundRequest struct {
	// Value is the optional partial refund amount in BRL. Omit for a full refund.
	Value *Money `json:"value,omitempty"`
}

// InstallmentUpdateSplitsRequest holds the replacement split list for
// PUT /v3/installments/{id}/splits.
type InstallmentUpdateSplitsRequest struct {
	// Splits replaces the split configuration of the installment plan.
	Splits []InstallmentSplitRequest `json:"splits"`
}

// InstallmentUpdateSplitsResult holds the updated splits returned by
// PUT /v3/installments/{id}/splits.
type InstallmentUpdateSplitsResult struct {
	// Splits is the active split list after the update.
	Splits []InstallmentSplit `json:"splits"`
}

// InstallmentsService provides operations on Asaas installment plans
// (/v3/installments). It is safe for concurrent use.
type InstallmentsService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}

// Get retrieves a single [Installment] by id (GET /v3/installments/{id}).
func (s *InstallmentsService) Get(ctx context.Context, id string) (Installment, *Response, error) {
	var out Installment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"installments", id},
	}, &out)
	if err != nil {
		return Installment{}, resp, err
	}
	return out, resp, nil
}

// List retrieves a [Page] of [Installment] resources (GET /v3/installments).
func (s *InstallmentsService) List(ctx context.Context, opts ListOptions) (Page[Installment], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[Installment]{}, nil, err
	}
	var out Page[Installment]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"installments"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[Installment]{}, resp, err
	}
	return out, resp, nil
}

// All returns a lazy [iter.Seq2] iterator over all [Installment] resources.
func (s *InstallmentsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Installment, error] {
	return paginate(ctx, opts, func(ctx context.Context, pageOpts ListOptions) (Page[Installment], error) {
		page, _, err := s.List(ctx, pageOpts)
		return page, err
	})
}

// Create creates a new installment plan (POST /v3/installments). Create is
// never retried automatically.
func (s *InstallmentsService) Create(ctx context.Context, in InstallmentCreate) (Installment, *Response, error) {
	if err := in.validate(); err != nil {
		return Installment{}, nil, err
	}
	var out Installment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"installments"},
		body:         in,
	}, &out)
	if err != nil {
		return Installment{}, resp, err
	}
	return out, resp, nil
}

// CreateWithCreditCard creates a credit card installment plan
// (POST /v3/installments/). It is never retried automatically.
func (s *InstallmentsService) CreateWithCreditCard(ctx context.Context, in InstallmentCreateWithCreditCard) (Installment, *Response, error) {
	if err := in.validate(); err != nil {
		return Installment{}, nil, err
	}
	var out Installment
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"installments"},
		trailingSlash: true,
		body:          in,
	}, &out)
	if err != nil {
		return Installment{}, resp, err
	}
	return out, resp, nil
}

// Delete removes an installment plan (DELETE /v3/installments/{id}). It is
// never retried automatically.
func (s *InstallmentsService) Delete(ctx context.Context, id string) (InstallmentDeleteResult, *Response, error) {
	var out InstallmentDeleteResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"installments", id},
	}, &out)
	if err != nil {
		return InstallmentDeleteResult{}, resp, err
	}
	return out, resp, nil
}

// ListPayments retrieves a [Page] of [Payment] parcels belonging to installment
// id (GET /v3/installments/{id}/payments).
func (s *InstallmentsService) ListPayments(ctx context.Context, id string, opts InstallmentListPaymentsOptions) (Page[Payment], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[Payment]{}, nil, err
	}
	var out Page[Payment]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"installments", id, "payments"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[Payment]{}, resp, err
	}
	return out, resp, nil
}

// AllPayments returns a lazy [iter.Seq2] iterator over all [Payment] parcels
// belonging to installment id.
func (s *InstallmentsService) AllPayments(ctx context.Context, id string, opts InstallmentListPaymentsOptions) iter.Seq2[Payment, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, pageOpts ListOptions) (Page[Payment], error) {
		cur := opts
		cur.ListOptions = pageOpts
		page, _, err := s.ListPayments(ctx, id, cur)
		return page, err
	})
}

// DeletePayments cancels all pending or overdue payments of installment id
// (DELETE /v3/installments/{id}/payments). It is never retried automatically.
func (s *InstallmentsService) DeletePayments(ctx context.Context, id string) (InstallmentDeletePaymentsResult, *Response, error) {
	var out InstallmentDeletePaymentsResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"installments", id, "payments"},
	}, &out)
	if err != nil {
		return InstallmentDeletePaymentsResult{}, resp, err
	}
	return out, resp, nil
}

// PaymentBook streams the installment payment book PDF into dst without
// buffering the entire file in memory (GET /v3/installments/{id}/paymentBook).
func (s *InstallmentsService) PaymentBook(ctx context.Context, id string, opts InstallmentPaymentBookOptions, dst io.Writer) (DownloadMetadata, *Response, error) {
	httpResp, respMeta, err := s.client.doStream(ctx, requestOptions{ //nolint:bodyclose // streamDownload always closes httpResp.Body
		method:       http.MethodGet,
		pathSegments: []string{"installments", id, "paymentBook"},
		query:        opts.toQuery(),
	})
	if err != nil {
		return DownloadMetadata{}, respMeta, err
	}
	meta, err := streamDownload(ctx, httpResp, dst, opts.Download, s.client.now)
	return meta, respMeta, err
}

// SavePaymentBook streams the installment payment book PDF atomically into
// destPath (GET /v3/installments/{id}/paymentBook).
func (s *InstallmentsService) SavePaymentBook(ctx context.Context, id string, opts InstallmentPaymentBookOptions, destPath string) (DownloadMetadata, *Response, error) {
	httpResp, respMeta, err := s.client.doStream(ctx, requestOptions{ //nolint:bodyclose // saveDownloadToFile always closes httpResp.Body
		method:       http.MethodGet,
		pathSegments: []string{"installments", id, "paymentBook"},
		query:        opts.toQuery(),
	})
	if err != nil {
		return DownloadMetadata{}, respMeta, err
	}
	meta, err := saveDownloadToFile(ctx, httpResp, destPath, opts.Download, s.client.now)
	return meta, respMeta, err
}

// Refund refunds an installment plan in full or partially
// (POST /v3/installments/{id}/refund). It is never retried automatically.
func (s *InstallmentsService) Refund(ctx context.Context, id string, in InstallmentRefundRequest) (Installment, *Response, error) {
	var out Installment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"installments", id, "refund"},
		body:         in,
	}, &out)
	if err != nil {
		return Installment{}, resp, err
	}
	return out, resp, nil
}

// UpdateSplits replaces the split configuration of installment id
// (PUT /v3/installments/{id}/splits). It is never retried automatically.
func (s *InstallmentsService) UpdateSplits(ctx context.Context, id string, in InstallmentUpdateSplitsRequest) (InstallmentUpdateSplitsResult, *Response, error) {
	var out InstallmentUpdateSplitsResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"installments", id, "splits"},
		body:         in,
	}, &out)
	if err != nil {
		return InstallmentUpdateSplitsResult{}, resp, err
	}
	return out, resp, nil
}
