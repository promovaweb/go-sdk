package asaas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// BillingType identifies the payment method of an Asaas charge or installment.
// It is a typed string so new methods returned by the API decode without error.
type BillingType string

// Known [BillingType] values accepted or returned by the Asaas API.
const (
	// BillingTypeUndefined lets the customer choose the payment method on the invoice.
	BillingTypeUndefined BillingType = "UNDEFINED"
	// BillingTypeBoleto charges via Brazilian bank slip (boleto bancário).
	BillingTypeBoleto BillingType = "BOLETO"
	// BillingTypeCreditCard charges via credit card.
	BillingTypeCreditCard BillingType = "CREDIT_CARD"
	// BillingTypeDebitCard charges via debit card.
	BillingTypeDebitCard BillingType = "DEBIT_CARD"
	// BillingTypeTransfer charges via bank transfer.
	BillingTypeTransfer BillingType = "TRANSFER"
	// BillingTypeDeposit charges via bank deposit.
	BillingTypeDeposit BillingType = "DEPOSIT"
	// BillingTypePix charges via Pix instant payment.
	BillingTypePix BillingType = "PIX"
	// BillingTypeVoucherCard charges via voucher card.
	BillingTypeVoucherCard BillingType = "VOUCHER_CARD"
	// BillingTypeAsaasMoney charges via Asaas Money balance.
	BillingTypeAsaasMoney BillingType = "ASAAS_MONEY"
)

// PaymentStatus identifies the lifecycle state of an Asaas payment.
// It is a typed string so new statuses returned by the API decode without error.
type PaymentStatus string

// Known [PaymentStatus] values returned by the Asaas API.
const (
	// PaymentStatusPending indicates a charge awaiting payment.
	PaymentStatusPending PaymentStatus = "PENDING"
	// PaymentStatusReceived indicates a settled payment credited to the account.
	PaymentStatusReceived PaymentStatus = "RECEIVED"
	// PaymentStatusConfirmed indicates a confirmed payment awaiting settlement.
	PaymentStatusConfirmed PaymentStatus = "CONFIRMED"
	// PaymentStatusOverdue indicates an unpaid charge past its due date.
	PaymentStatusOverdue PaymentStatus = "OVERDUE"
	// PaymentStatusRefunded indicates a refunded payment.
	PaymentStatusRefunded PaymentStatus = "REFUNDED"
	// PaymentStatusReceivedInCash indicates a payment marked as received outside Asaas.
	PaymentStatusReceivedInCash PaymentStatus = "RECEIVED_IN_CASH"
	// PaymentStatusRefundRequested indicates a refund was requested.
	PaymentStatusRefundRequested PaymentStatus = "REFUND_REQUESTED"
	// PaymentStatusRefundInProgress indicates a refund is currently processing.
	PaymentStatusRefundInProgress PaymentStatus = "REFUND_IN_PROGRESS"
	// PaymentStatusChargebackRequested indicates a chargeback was opened.
	PaymentStatusChargebackRequested PaymentStatus = "CHARGEBACK_REQUESTED"
	// PaymentStatusChargebackDispute indicates a chargeback is under dispute.
	PaymentStatusChargebackDispute PaymentStatus = "CHARGEBACK_DISPUTE"
	// PaymentStatusAwaitingChargebackReversal indicates a won dispute awaiting reversal.
	PaymentStatusAwaitingChargebackReversal PaymentStatus = "AWAITING_CHARGEBACK_REVERSAL"
	// PaymentStatusDunningRequested indicates dunning (negativação) was requested.
	PaymentStatusDunningRequested PaymentStatus = "DUNNING_REQUESTED"
	// PaymentStatusDunningReceived indicates payment was recovered via dunning.
	PaymentStatusDunningReceived PaymentStatus = "DUNNING_RECEIVED"
	// PaymentStatusAwaitingRiskAnalysis indicates a payment under risk review.
	PaymentStatusAwaitingRiskAnalysis PaymentStatus = "AWAITING_RISK_ANALYSIS"
)

// InvoiceStatus identifies the fiscal invoice status filter for listing
// payments.
type InvoiceStatus string

// Known [InvoiceStatus] values accepted by the Asaas API.
const (
	// InvoiceStatusScheduled indicates an invoice scheduled for issuance.
	InvoiceStatusScheduled InvoiceStatus = "SCHEDULED"
	// InvoiceStatusAuthorized indicates an authorized fiscal invoice.
	InvoiceStatusAuthorized InvoiceStatus = "AUTHORIZED"
	// InvoiceStatusProcessingCancellation indicates an invoice being canceled.
	InvoiceStatusProcessingCancellation InvoiceStatus = "PROCESSING_CANCELLATION"
	// InvoiceStatusCanceled indicates a canceled fiscal invoice.
	InvoiceStatusCanceled InvoiceStatus = "CANCELED"
	// InvoiceStatusCancellationDenied indicates invoice cancellation was denied.
	InvoiceStatusCancellationDenied InvoiceStatus = "CANCELLATION_DENIED"
	// InvoiceStatusError indicates an invoice issuance error.
	InvoiceStatusError InvoiceStatus = "ERROR"
)

// DiscountType identifies whether a payment discount is fixed or percentage.
type DiscountType string

// Known [DiscountType] values accepted and returned by the Asaas API.
const (
	// DiscountTypeFixed subtracts a fixed BRL amount.
	DiscountTypeFixed DiscountType = "FIXED"
	// DiscountTypePercentage subtracts a percentage of the payment value.
	DiscountTypePercentage DiscountType = "PERCENTAGE"
)

// FineType identifies whether a late-payment fine is fixed or percentage.
type FineType string

// Known [FineType] values accepted and returned by the Asaas API.
const (
	// FineTypeFixed charges a fixed BRL fine.
	FineTypeFixed FineType = "FIXED"
	// FineTypePercentage charges a percentage fine.
	FineTypePercentage FineType = "PERCENTAGE"
)

// RefundStatus identifies the processing state of a payment or installment refund.
type RefundStatus string

// Known [RefundStatus] values returned by the Asaas API.
const (
	// RefundStatusPending indicates a refund queued for processing.
	RefundStatusPending RefundStatus = "PENDING"
	// RefundStatusAwaitingCriticalActionAuthorization indicates pending account authorization.
	RefundStatusAwaitingCriticalActionAuthorization RefundStatus = "AWAITING_CRITICAL_ACTION_AUTHORIZATION"
	// RefundStatusAwaitingCustomerExternalAuthorization indicates pending external customer authorization.
	RefundStatusAwaitingCustomerExternalAuthorization RefundStatus = "AWAITING_CUSTOMER_EXTERNAL_AUTHORIZATION"
	// RefundStatusCancelled indicates a canceled refund.
	RefundStatusCancelled RefundStatus = "CANCELLED"
	// RefundStatusDone indicates a completed refund.
	RefundStatusDone RefundStatus = "DONE"
)

// ChargebackStatus identifies the status of a payment chargeback.
type ChargebackStatus string

// Known [ChargebackStatus] values returned by the Asaas API.
const (
	// ChargebackStatusRequested indicates a newly opened chargeback.
	ChargebackStatusRequested ChargebackStatus = "REQUESTED"
	// ChargebackStatusInDispute indicates a chargeback currently in dispute.
	ChargebackStatusInDispute ChargebackStatus = "IN_DISPUTE"
	// ChargebackStatusDisputeLost indicates the dispute was lost.
	ChargebackStatusDisputeLost ChargebackStatus = "DISPUTE_LOST"
	// ChargebackStatusReversed indicates the chargeback was reversed.
	ChargebackStatusReversed ChargebackStatus = "REVERSED"
	// ChargebackStatusDone indicates the chargeback process finished.
	ChargebackStatusDone ChargebackStatus = "DONE"
)

// ChargebackDisputeStatus identifies the dispute decision status on a chargeback.
type ChargebackDisputeStatus string

// Known [ChargebackDisputeStatus] values returned by the Asaas API.
const (
	// ChargebackDisputeStatusRequested indicates dispute documents were submitted.
	ChargebackDisputeStatusRequested ChargebackDisputeStatus = "REQUESTED"
	// ChargebackDisputeStatusAccepted indicates the dispute was accepted.
	ChargebackDisputeStatusAccepted ChargebackDisputeStatus = "ACCEPTED"
	// ChargebackDisputeStatusRejected indicates the dispute was rejected.
	ChargebackDisputeStatusRejected ChargebackDisputeStatus = "REJECTED"
)

// ChargebackReason identifies the reason code reported for a chargeback.
// It is a typed string so new network reason codes decode without error.
type ChargebackReason string

// EscrowStatus identifies the state of a payment escrow hold.
type EscrowStatus string

// Known [EscrowStatus] values returned by the Asaas API.
const (
	// EscrowStatusActive indicates funds are currently held in escrow.
	EscrowStatusActive EscrowStatus = "ACTIVE"
	// EscrowStatusDone indicates the escrow hold has finished.
	EscrowStatusDone EscrowStatus = "DONE"
)

// EscrowFinishReason identifies why a payment escrow hold ended.
type EscrowFinishReason string

// Known [EscrowFinishReason] values returned by the Asaas API.
const (
	// EscrowFinishReasonChargeback indicates escrow ended due to chargeback.
	EscrowFinishReasonChargeback EscrowFinishReason = "CHARGEBACK"
	// EscrowFinishReasonExpired indicates escrow expired naturally.
	EscrowFinishReasonExpired EscrowFinishReason = "EXPIRED"
	// EscrowFinishReasonInsufficientBalance indicates insufficient balance.
	EscrowFinishReasonInsufficientBalance EscrowFinishReason = "INSUFFICIENT_BALANCE"
	// EscrowFinishReasonPaymentRefunded indicates the payment was refunded.
	EscrowFinishReasonPaymentRefunded EscrowFinishReason = "PAYMENT_REFUNDED"
	// EscrowFinishReasonRequestedByCustomer indicates customer requested release.
	EscrowFinishReasonRequestedByCustomer EscrowFinishReason = "REQUESTED_BY_CUSTOMER"
	// EscrowFinishReasonCustomerConfigDisabled indicates escrow config was disabled.
	EscrowFinishReasonCustomerConfigDisabled EscrowFinishReason = "CUSTOMER_CONFIG_DISABLED"
)

// SplitStatus identifies the processing state of a payment split.
type SplitStatus string

// Known [SplitStatus] values accepted and returned by the Asaas API.
const (
	// SplitStatusPending indicates a split awaiting payment confirmation.
	SplitStatusPending SplitStatus = "PENDING"
	// SplitStatusProcessing indicates a split being processed.
	SplitStatusProcessing SplitStatus = "PROCESSING"
	// SplitStatusProcessingRefund indicates a split refund in progress.
	SplitStatusProcessingRefund SplitStatus = "PROCESSING_REFUND"
	// SplitStatusAwaitingCredit indicates a split awaiting credit settlement.
	SplitStatusAwaitingCredit SplitStatus = "AWAITING_CREDIT"
	// SplitStatusCancelled indicates a canceled split.
	SplitStatusCancelled SplitStatus = "CANCELLED"
	// SplitStatusDone indicates a completed split transfer.
	SplitStatusDone SplitStatus = "DONE"
	// SplitStatusRefunded indicates a refunded split.
	SplitStatusRefunded SplitStatus = "REFUNDED"
	// SplitStatusBlockedByValueDivergence indicates a split blocked due to value mismatch.
	SplitStatusBlockedByValueDivergence SplitStatus = "BLOCKED_BY_VALUE_DIVERGENCE"
)

// SplitCancellationReason identifies why a payment split was canceled.
// It is a typed string so new reasons decode without error.
type SplitCancellationReason string

// PaymentDiscount configures or reports an early-payment discount on a charge.
// Value uses [Decimal] because it represents either a fixed amount or a
// percentage depending on Type.
type PaymentDiscount struct {
	// Value is the discount amount or percentage.
	Value *Decimal `json:"value,omitempty"`
	// DueDateLimitDays is the number of days before due date the discount applies.
	DueDateLimitDays *int `json:"dueDateLimitDays,omitempty"`
	// Type selects whether Value is fixed or a percentage.
	Type *DiscountType `json:"type,omitempty"`
}

// PaymentFine configures or reports a late-payment fine on a charge.
// Value uses [Decimal] because it represents either a fixed amount or a
// percentage depending on Type.
type PaymentFine struct {
	// Value is the fine amount or percentage.
	Value *Decimal `json:"value,omitempty"`
	// Type selects whether Value is fixed or a percentage.
	Type *FineType `json:"type,omitempty"`
}

// PaymentInterest configures or reports monthly interest for late payments.
// Value uses [Decimal] because it is a percentage rate.
type PaymentInterest struct {
	// Value is the monthly interest percentage.
	Value *Decimal `json:"value,omitempty"`
}

// PaymentCallback configures the post-payment redirect URL for a charge.
type PaymentCallback struct {
	// SuccessURL is the URL the customer is redirected to after payment (required).
	SuccessURL string `json:"successUrl"`
	// AutoRedirect redirects the customer automatically when true.
	AutoRedirect *bool `json:"autoRedirect,omitempty"`
}

// ChargebackCreditCard holds masked card information on a chargeback.
type ChargebackCreditCard struct {
	// Number holds the last four digits of the card.
	Number string `json:"number"`
	// Brand is the card network brand.
	Brand CreditCardBrand `json:"brand"`
}

// PaymentChargeback represents chargeback details attached to a payment or
// installment.
type PaymentChargeback struct {
	// ID is the unique chargeback identifier.
	ID string `json:"id"`
	// Payment is the associated payment identifier.
	Payment string `json:"payment"`
	// Installment is the associated installment identifier, if any.
	Installment string `json:"installment"`
	// CustomerAccount is the customer account identifier.
	CustomerAccount string `json:"customerAccount"`
	// Status is the current chargeback status.
	Status ChargebackStatus `json:"status"`
	// Reason is the chargeback reason code.
	Reason ChargebackReason `json:"reason"`
	// DisputeStartDate is the date the dispute started (YYYY-MM-DD).
	DisputeStartDate Date `json:"disputeStartDate"`
	// Value is the disputed amount in BRL.
	Value *Money `json:"value"`
	// PaymentDate is the original payment date (YYYY-MM-DD).
	PaymentDate Date `json:"paymentDate"`
	// CreditCard holds masked card details for the chargeback.
	CreditCard *ChargebackCreditCard `json:"creditCard"`
	// DisputeStatus is the status of the dispute, if opened.
	DisputeStatus ChargebackDisputeStatus `json:"disputeStatus"`
	// DeadlineToSendDisputeDocuments is the deadline date to submit evidence (YYYY-MM-DD).
	DeadlineToSendDisputeDocuments Date `json:"deadlineToSendDisputeDocuments"`
}

// PaymentEscrow represents escrow hold details attached to a payment.
type PaymentEscrow struct {
	// ID is the unique escrow identifier.
	ID string `json:"id"`
	// Status is the current escrow status.
	Status EscrowStatus `json:"status"`
	// ExpirationDate is the escrow expiration date (YYYY-MM-DD).
	ExpirationDate Date `json:"expirationDate"`
	// FinishDate is the date the escrow finished (YYYY-MM-DD).
	FinishDate Date `json:"finishDate"`
	// FinishReason explains why the escrow finished.
	FinishReason EscrowFinishReason `json:"finishReason"`
}

// PaymentRefundedSplit represents a split entry reversed as part of a refund.
type PaymentRefundedSplit struct {
	// ID is the split identifier.
	ID string `json:"id"`
	// Value is the refunded split amount in BRL.
	Value *Money `json:"value"`
	// Done reports whether the split refund completed.
	Done bool `json:"done"`
}

// PaymentRefund represents a refund record attached to a payment.
type PaymentRefund struct {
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
	// EffectiveDate is the timestamp when the refund became effective ("YYYY-MM-DD HH:MM:SS").
	EffectiveDate string `json:"effectiveDate"`
	// TransactionReceiptURL is the URL to the refund receipt, when available.
	TransactionReceiptURL string `json:"transactionReceiptUrl"`
	// RefundedSplits lists splits reversed by this refund.
	RefundedSplits []PaymentRefundedSplit `json:"refundedSplits"`
}

// PaymentSplit represents a split configuration returned inside a [Payment].
type PaymentSplit struct {
	// ID is the unique split identifier.
	ID string `json:"id"`
	// WalletID is the destination Asaas wallet identifier.
	WalletID string `json:"walletId"`
	// FixedValue is the fixed split amount in BRL, when configured.
	FixedValue *Money `json:"fixedValue"`
	// PercentualValue is the percentage split rate, when configured.
	PercentualValue *Decimal `json:"percentualValue"`
	// TotalValue is the effective split value in BRL.
	TotalValue *Money `json:"totalValue"`
	// CancellationReason explains why the split was canceled, if applicable.
	CancellationReason SplitCancellationReason `json:"cancellationReason"`
	// Status is the current split status.
	Status SplitStatus `json:"status"`
	// ExternalReference is the caller's external identifier for the split.
	ExternalReference string `json:"externalReference"`
	// Description is a free-form note about the split.
	Description string `json:"description"`
}

// PaymentSplitRequest configures a split rule when creating or updating a
// payment.
type PaymentSplitRequest struct {
	// WalletID is the destination Asaas wallet identifier (required).
	WalletID string `json:"walletId"`
	// FixedValue sets a fixed BRL amount per charge.
	FixedValue *Money `json:"fixedValue,omitempty"`
	// PercentualValue sets a percentage of the net charge value.
	PercentualValue *Decimal `json:"percentualValue,omitempty"`
	// TotalFixedValue sets a total fixed BRL amount across installments.
	TotalFixedValue *Money `json:"totalFixedValue,omitempty"`
	// ExternalReference is the caller's external identifier for the split.
	ExternalReference *string `json:"externalReference,omitempty"`
	// Description is a free-form note about the split.
	Description *string `json:"description,omitempty"`
}

// Payment represents an Asaas charge resource returned by the API.
type Payment struct {
	// Object is the Asaas resource type ("payment").
	Object string `json:"object"`
	// ID is the unique Asaas payment identifier (e.g. "pay_080225913252").
	ID string `json:"id"`
	// DateCreated is the calendar date when the charge was created (YYYY-MM-DD).
	DateCreated Date `json:"dateCreated"`
	// Customer is the unique identifier of the billed customer.
	Customer string `json:"customer"`
	// Subscription is the owning subscription identifier, if any.
	Subscription string `json:"subscription"`
	// Installment is the owning installment identifier, if any.
	Installment string `json:"installment"`
	// CheckoutSession is the associated checkout session identifier, if any.
	CheckoutSession string `json:"checkoutSession"`
	// PaymentLink is the originating payment link identifier, if any.
	PaymentLink string `json:"paymentLink"`
	// Value is the gross charge amount in BRL.
	Value Money `json:"value"`
	// NetValue is the net amount credited after Asaas fees, in BRL.
	NetValue *Money `json:"netValue"`
	// OriginalValue is the original charge amount before adjustments, in BRL.
	OriginalValue *Money `json:"originalValue"`
	// InterestValue is the interest and fine amount accrued, in BRL.
	InterestValue *Money `json:"interestValue"`
	// Description is the charge description shown to the customer.
	Description string `json:"description"`
	// BillingType is the payment method for this charge.
	BillingType BillingType `json:"billingType"`
	// CreditCard holds masked card details and token for card charges.
	CreditCard *CreditCardInfo `json:"creditCard"`
	// CanBePaidAfterDueDate reports whether the boleto can be paid after due date.
	CanBePaidAfterDueDate bool `json:"canBePaidAfterDueDate"`
	// PixTransaction is the associated Pix transaction identifier, if any.
	PixTransaction string `json:"pixTransaction"`
	// PixQrCodeID is the associated static Pix QR code identifier, if any.
	PixQrCodeID string `json:"pixQrCodeId"`
	// Status is the current payment lifecycle status.
	Status PaymentStatus `json:"status"`
	// DueDate is the current due date of the charge (YYYY-MM-DD).
	DueDate Date `json:"dueDate"`
	// OriginalDueDate is the original due date when the charge was created (YYYY-MM-DD).
	OriginalDueDate Date `json:"originalDueDate"`
	// PaymentDate is the date the payment was confirmed by Asaas (YYYY-MM-DD).
	PaymentDate Date `json:"paymentDate"`
	// ClientPaymentDate is the date the customer actually paid (YYYY-MM-DD).
	ClientPaymentDate Date `json:"clientPaymentDate"`
	// InstallmentNumber is the 1-based installment index when part of an installment.
	InstallmentNumber *int `json:"installmentNumber"`
	// InvoiceURL is the hosted Asaas invoice URL.
	InvoiceURL string `json:"invoiceUrl"`
	// InvoiceNumber is the sequential Asaas invoice number.
	InvoiceNumber string `json:"invoiceNumber"`
	// ExternalReference is the caller's external identifier for the charge.
	ExternalReference string `json:"externalReference"`
	// Deleted reports whether the charge was soft-deleted.
	Deleted bool `json:"deleted"`
	// Anticipated reports whether the charge has been anticipated.
	Anticipated bool `json:"anticipated"`
	// Anticipable reports whether the charge is eligible for anticipation.
	Anticipable bool `json:"anticipable"`
	// CreditDate is the date funds were credited to the account (YYYY-MM-DD).
	CreditDate Date `json:"creditDate"`
	// EstimatedCreditDate is the estimated credit settlement date (YYYY-MM-DD).
	EstimatedCreditDate Date `json:"estimatedCreditDate"`
	// TransactionReceiptURL is the URL to the payment receipt, when available.
	TransactionReceiptURL string `json:"transactionReceiptUrl"`
	// NossoNumero is the bank slip identification number.
	NossoNumero string `json:"nossoNumero"`
	// BankSlipURL is the URL to download the bank slip PDF.
	BankSlipURL string `json:"bankSlipUrl"`
	// Discount holds early-payment discount settings.
	Discount *PaymentDiscount `json:"discount"`
	// Fine holds late-payment fine settings.
	Fine *PaymentFine `json:"fine"`
	// Interest holds late-payment monthly interest settings.
	Interest *PaymentInterest `json:"interest"`
	// Split holds the payment split rules attached to this charge.
	Split []PaymentSplit `json:"split"`
	// PostalService reports whether the bank slip is mailed via Correios.
	PostalService bool `json:"postalService"`
	// DaysAfterDueDateToRegistrationCancellation is days after due date before boleto cancellation.
	DaysAfterDueDateToRegistrationCancellation *int `json:"daysAfterDueDateToRegistrationCancellation"`
	// Chargeback holds chargeback details when a dispute exists.
	Chargeback *PaymentChargeback `json:"chargeback"`
	// Escrow holds escrow details when funds are held in escrow.
	Escrow *PaymentEscrow `json:"escrow"`
	// Refunds lists refunds performed on this charge.
	Refunds []PaymentRefund `json:"refunds"`
	// ThreeDSecureChallengeURL is the 3DS2 challenge URL when required.
	ThreeDSecureChallengeURL string `json:"threeDSecureChallengeUrl"`
}

// resourceID implements [hasResourceID] so 2xx responses missing an id return
// [*ResponseDecodeError].
func (p *Payment) resourceID() string { return p.ID }

// PaymentCreate holds the parameters for creating a new [Payment]
// (POST /v3/payments and POST /v3/lean/payments).
type PaymentCreate struct {
	// Customer is the unique Asaas customer identifier (required).
	Customer string `json:"customer"`
	// BillingType is the payment method (required).
	BillingType BillingType `json:"billingType"`
	// Value is the charge amount in BRL (required).
	Value Money `json:"value"`
	// DueDate is the charge due date in YYYY-MM-DD (required).
	DueDate Date `json:"dueDate"`
	// Description is the charge description (up to 500 characters).
	Description *string `json:"description,omitempty"`
	// DaysAfterDueDateToRegistrationCancellation cancels unpaid boletos after N days.
	DaysAfterDueDateToRegistrationCancellation *int `json:"daysAfterDueDateToRegistrationCancellation,omitempty"`
	// ExternalReference is the caller's external identifier for the charge.
	ExternalReference *string `json:"externalReference,omitempty"`
	// InstallmentCount creates an installment plan with this number of parcels.
	InstallmentCount *int `json:"installmentCount,omitempty"`
	// TotalValue sets the total installment plan amount in BRL.
	TotalValue *Money `json:"totalValue,omitempty"`
	// InstallmentValue sets the amount of each parcel in BRL.
	InstallmentValue *Money `json:"installmentValue,omitempty"`
	// Discount configures early-payment discount rules.
	Discount *PaymentDiscount `json:"discount,omitempty"`
	// Interest configures monthly late-payment interest.
	Interest *PaymentInterest `json:"interest,omitempty"`
	// Fine configures late-payment fine.
	Fine *PaymentFine `json:"fine,omitempty"`
	// PostalService enables mailing the bank slip via Correios when true.
	PostalService *bool `json:"postalService,omitempty"`
	// Split configures payment split destinations.
	Split []PaymentSplitRequest `json:"split,omitempty"`
	// Callback configures post-payment redirect behavior.
	Callback *PaymentCallback `json:"callback,omitempty"`
	// PixAutomaticAuthorizationID links the charge to a Pix Automático authorization.
	PixAutomaticAuthorizationID *string `json:"pixAutomaticAuthorizationId,omitempty"`
}

// validate checks required fields on [PaymentCreate] before sending an HTTP
// request, preventing invalid payloads such as `"value": null`.
func (in PaymentCreate) validate() error {
	if strings.TrimSpace(in.Customer) == "" {
		return errors.New("asaas: payment create requires customer")
	}
	if strings.TrimSpace(string(in.BillingType)) == "" {
		return errors.New("asaas: payment create requires billingType")
	}
	if in.Value.Currency() == "" || in.Value.Minor() <= 0 {
		return errors.New("asaas: payment create requires positive value")
	}
	if !in.DueDate.IsValid() {
		return errors.New("asaas: payment create requires valid dueDate")
	}
	return nil
}

// MarshalJSON encodes [PaymentCreate] omitting an uninitialized Value so
// `"value": null` is never emitted.
func (in PaymentCreate) MarshalJSON() ([]byte, error) {
	type alias PaymentCreate
	var val *Money
	if in.Value.Currency() != "" {
		v := in.Value
		val = &v
	}
	return json.Marshal(struct {
		// Value overrides the embedded Money field so zero Value is omitted.
		Value *Money `json:"value,omitempty"`
		alias
	}{
		Value: val,
		alias: alias(in),
	})
}

// PaymentCreateWithCreditCard holds the parameters for creating a credit card
// charge immediately (POST /v3/payments/ and POST /v3/lean/payments/).
// Formatting and logging methods redact all sensitive card, token, and holder data.
type PaymentCreateWithCreditCard struct {
	// Customer is the unique Asaas customer identifier (required).
	Customer string `json:"customer"`
	// BillingType is the payment method, typically [BillingTypeCreditCard] (required).
	BillingType BillingType `json:"billingType"`
	// Value is the charge amount in BRL (required).
	Value Money `json:"value"`
	// DueDate is the charge due date in YYYY-MM-DD (required).
	DueDate Date `json:"dueDate"`
	// Description is the charge description.
	Description *string `json:"description,omitempty"`
	// DaysAfterDueDateToRegistrationCancellation cancels unpaid charges after N days.
	DaysAfterDueDateToRegistrationCancellation *int `json:"daysAfterDueDateToRegistrationCancellation,omitempty"`
	// ExternalReference is the caller's external identifier.
	ExternalReference *string `json:"externalReference,omitempty"`
	// InstallmentCount creates an installment plan with this number of parcels.
	InstallmentCount *int `json:"installmentCount,omitempty"`
	// TotalValue sets the total installment plan amount in BRL.
	TotalValue *Money `json:"totalValue,omitempty"`
	// InstallmentValue sets the amount of each parcel in BRL.
	InstallmentValue *Money `json:"installmentValue,omitempty"`
	// Discount configures early-payment discount rules.
	Discount *PaymentDiscount `json:"discount,omitempty"`
	// Interest configures monthly late-payment interest.
	Interest *PaymentInterest `json:"interest,omitempty"`
	// Fine configures late-payment fine.
	Fine *PaymentFine `json:"fine,omitempty"`
	// PostalService enables mailing via Correios when true.
	PostalService *bool `json:"postalService,omitempty"`
	// Split configures payment split destinations.
	Split []PaymentSplitRequest `json:"split,omitempty"`
	// Callback configures post-payment redirect behavior.
	Callback *PaymentCallback `json:"callback,omitempty"`
	// PixAutomaticAuthorizationID links the charge to a Pix Automático authorization.
	PixAutomaticAuthorizationID *string `json:"pixAutomaticAuthorizationId,omitempty"`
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
func (PaymentCreateWithCreditCard) String() string { return redactedValue }

// GoString redacts sensitive card, token, and holder fields in %#v formatting.
func (PaymentCreateWithCreditCard) GoString() string {
	return "asaas.PaymentCreateWithCreditCard{" + redactedValue + "}"
}

// Format redacts sensitive card, token, and holder fields for all fmt verbs.
func (PaymentCreateWithCreditCard) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts sensitive card, token, and holder fields in slog output.
func (PaymentCreateWithCreditCard) LogValue() slog.Value {
	return slog.StringValue(redactedValue)
}

// MarshalJSON redacts sensitive card, token, and holder fields outside the SDK.
func (PaymentCreateWithCreditCard) MarshalJSON() ([]byte, error) { return marshalRedactedJSON() }

// validate checks required fields on [PaymentCreateWithCreditCard].
func (in PaymentCreateWithCreditCard) validate() error {
	if strings.TrimSpace(in.Customer) == "" {
		return errors.New("asaas: payment create with credit card requires customer")
	}
	if strings.TrimSpace(string(in.BillingType)) == "" {
		return errors.New("asaas: payment create with credit card requires billingType")
	}
	if in.Value.Currency() == "" || in.Value.Minor() <= 0 {
		return errors.New("asaas: payment create with credit card requires positive value")
	}
	if !in.DueDate.IsValid() {
		return errors.New("asaas: payment create with credit card requires valid dueDate")
	}
	if strings.TrimSpace(in.RemoteIP) == "" {
		return errors.New("asaas: payment create with credit card requires remoteIp")
	}
	return nil
}

// wirePayload returns the unredacted wire struct for API serialization.
func (in PaymentCreateWithCreditCard) wirePayload() any {
	type wirePaymentCreateCC struct {
		// Customer is the customer ID.
		Customer string `json:"customer"`
		// BillingType is the payment method.
		BillingType BillingType `json:"billingType"`
		// Value is the charge amount.
		Value Money `json:"value"`
		// DueDate is the due date.
		DueDate Date `json:"dueDate"`
		// Description is the charge description.
		Description *string `json:"description,omitempty"`
		// DaysAfterDueDateToRegistrationCancellation is cancellation days.
		DaysAfterDueDateToRegistrationCancellation *int `json:"daysAfterDueDateToRegistrationCancellation,omitempty"`
		// ExternalReference is the external reference.
		ExternalReference *string `json:"externalReference,omitempty"`
		// InstallmentCount is the parcel count.
		InstallmentCount *int `json:"installmentCount,omitempty"`
		// TotalValue is the total installment value.
		TotalValue *Money `json:"totalValue,omitempty"`
		// InstallmentValue is the per-parcel value.
		InstallmentValue *Money `json:"installmentValue,omitempty"`
		// Discount is the discount config.
		Discount *PaymentDiscount `json:"discount,omitempty"`
		// Interest is the interest config.
		Interest *PaymentInterest `json:"interest,omitempty"`
		// Fine is the fine config.
		Fine *PaymentFine `json:"fine,omitempty"`
		// PostalService is the postal service flag.
		PostalService *bool `json:"postalService,omitempty"`
		// Split is the split rules.
		Split []PaymentSplitRequest `json:"split,omitempty"`
		// Callback is the callback config.
		Callback *PaymentCallback `json:"callback,omitempty"`
		// PixAutomaticAuthorizationID is the Pix Automático authorization ID.
		PixAutomaticAuthorizationID *string `json:"pixAutomaticAuthorizationId,omitempty"`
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
		// DeviceInfo is the 3DS2 device telemetry.
		DeviceInfo *CreditCardDeviceInfo `json:"deviceInfo,omitempty"`
	}
	return wirePaymentCreateCC{
		Customer:    in.Customer,
		BillingType: in.BillingType,
		Value:       in.Value,
		DueDate:     in.DueDate,
		Description: in.Description,
		DaysAfterDueDateToRegistrationCancellation: in.DaysAfterDueDateToRegistrationCancellation,
		ExternalReference:                          in.ExternalReference,
		InstallmentCount:                           in.InstallmentCount,
		TotalValue:                                 in.TotalValue,
		InstallmentValue:                           in.InstallmentValue,
		Discount:                                   in.Discount,
		Interest:                                   in.Interest,
		Fine:                                       in.Fine,
		PostalService:                              in.PostalService,
		Split:                                      in.Split,
		Callback:                                   in.Callback,
		PixAutomaticAuthorizationID:                in.PixAutomaticAuthorizationID,
		CreditCard:                                 toWireCreditCard(in.CreditCard),
		CreditCardHolderInfo:                       toWireCreditCardHolderInfo(in.CreditCardHolderInfo),
		CreditCardToken:                            in.CreditCardToken,
		AuthorizeOnly:                              in.AuthorizeOnly,
		RemoteIP:                                   in.RemoteIP,
		ThreeDSecure:                               in.ThreeDSecure,
		DeviceInfo:                                 in.DeviceInfo,
	}
}

// PaymentUpdate holds the parameters for modifying an existing [Payment]
// (PUT /v3/payments/{id} and PUT /v3/lean/payments/{id}).
type PaymentUpdate struct {
	// BillingType updates the payment method (required by the API).
	BillingType BillingType `json:"billingType"`
	// Value updates the charge amount in BRL (required by the API).
	Value Money `json:"value"`
	// DueDate updates the charge due date in YYYY-MM-DD (required by the API).
	DueDate Date `json:"dueDate"`
	// Description replaces the charge description when non-nil.
	Description *string `json:"description,omitempty"`
	// DaysAfterDueDateToRegistrationCancellation updates boleto cancellation days when non-nil.
	DaysAfterDueDateToRegistrationCancellation *int `json:"daysAfterDueDateToRegistrationCancellation,omitempty"`
	// ExternalReference replaces the external reference when non-nil.
	ExternalReference *string `json:"externalReference,omitempty"`
	// Discount updates discount rules when non-nil.
	Discount *PaymentDiscount `json:"discount,omitempty"`
	// Interest updates monthly interest when non-nil.
	Interest *PaymentInterest `json:"interest,omitempty"`
	// Fine updates late-payment fine when non-nil.
	Fine *PaymentFine `json:"fine,omitempty"`
	// PostalService updates postal service mailing when non-nil.
	PostalService *bool `json:"postalService,omitempty"`
	// Split replaces payment split rules when non-nil.
	Split []PaymentSplitRequest `json:"split,omitempty"`
	// Callback updates post-payment redirect settings when non-nil.
	Callback *PaymentCallback `json:"callback,omitempty"`
}

// validate checks required fields on [PaymentUpdate].
func (in PaymentUpdate) validate() error {
	if strings.TrimSpace(string(in.BillingType)) == "" {
		return errors.New("asaas: payment update requires billingType")
	}
	if in.Value.Currency() == "" || in.Value.Minor() <= 0 {
		return errors.New("asaas: payment update requires positive value")
	}
	if !in.DueDate.IsValid() {
		return errors.New("asaas: payment update requires valid dueDate")
	}
	return nil
}

// PaymentDeleteResult holds the confirmation returned when deleting a payment.
type PaymentDeleteResult struct {
	// ID is the unique identifier of the deleted payment.
	ID string `json:"id"`
	// Deleted reports whether the payment was removed.
	Deleted bool `json:"deleted"`
}

// PaymentListOptions configures pagination and filters for listing payments
// (GET /v3/payments and GET /v3/lean/payments).
type PaymentListOptions struct {
	// ListOptions holds pagination parameters (Limit, Offset, MaxPages).
	ListOptions
	// Customer filters by customer identifier.
	Customer string
	// CustomerGroupName filters by customer group name.
	CustomerGroupName string
	// BillingType filters by payment method.
	BillingType BillingType
	// Status filters by payment status.
	Status PaymentStatus
	// Subscription filters by subscription identifier.
	Subscription string
	// Installment filters by installment identifier.
	Installment string
	// ExternalReference filters by caller external reference.
	ExternalReference string
	// PaymentDate filters by exact payment date.
	PaymentDate Date
	// InvoiceStatus filters by fiscal invoice status.
	InvoiceStatus InvoiceStatus
	// EstimatedCreditDate filters by exact estimated credit date.
	EstimatedCreditDate Date
	// PixQrCodeID filters by static Pix QR code identifier.
	PixQrCodeID string
	// Anticipated filters by whether the payment was anticipated.
	Anticipated *bool
	// Anticipable filters by whether the payment is eligible for anticipation.
	Anticipable *bool
	// DateCreatedFrom filters payments created on or after this date (dateCreated[ge]).
	DateCreatedFrom Date
	// DateCreatedTo filters payments created on or before this date (dateCreated[le]).
	DateCreatedTo Date
	// PaymentDateFrom filters payments paid on or after this date (paymentDate[ge]).
	PaymentDateFrom Date
	// PaymentDateTo filters payments paid on or before this date (paymentDate[le]).
	PaymentDateTo Date
	// EstimatedCreditDateFrom filters by estimated credit date >= (estimatedCreditDate[ge]).
	EstimatedCreditDateFrom Date
	// EstimatedCreditDateTo filters by estimated credit date <= (estimatedCreditDate[le]).
	EstimatedCreditDateTo Date
	// DueDateFrom filters payments due on or after this date (dueDate[ge]).
	DueDateFrom Date
	// DueDateTo filters payments due on or before this date (dueDate[le]).
	DueDateTo Date
	// User filters by the user email that created the charge.
	User string
	// CheckoutSession filters by checkout session identifier.
	CheckoutSession string
}

// toQuery validates pagination bounds and encodes o into URL query parameters.
func (o PaymentListOptions) toQuery() (url.Values, error) {
	q, err := o.ListOptions.toQuery()
	if err != nil {
		return nil, err
	}
	setIfNonEmpty(q, "customer", o.Customer)
	setIfNonEmpty(q, "customerGroupName", o.CustomerGroupName)
	setIfNonEmpty(q, "billingType", string(o.BillingType))
	setIfNonEmpty(q, "status", string(o.Status))
	setIfNonEmpty(q, "subscription", o.Subscription)
	setIfNonEmpty(q, "installment", o.Installment)
	setIfNonEmpty(q, "externalReference", o.ExternalReference)
	setDateIfValid(q, "paymentDate", o.PaymentDate)
	setIfNonEmpty(q, "invoiceStatus", string(o.InvoiceStatus))
	setDateIfValid(q, "estimatedCreditDate", o.EstimatedCreditDate)
	setIfNonEmpty(q, "pixQrCodeId", o.PixQrCodeID)
	if o.Anticipated != nil {
		q.Set("anticipated", strconv.FormatBool(*o.Anticipated))
	}
	if o.Anticipable != nil {
		q.Set("anticipable", strconv.FormatBool(*o.Anticipable))
	}
	setDateIfValid(q, "dateCreated[ge]", o.DateCreatedFrom)
	setDateIfValid(q, "dateCreated[le]", o.DateCreatedTo)
	setDateIfValid(q, "paymentDate[ge]", o.PaymentDateFrom)
	setDateIfValid(q, "paymentDate[le]", o.PaymentDateTo)
	setDateIfValid(q, "estimatedCreditDate[ge]", o.EstimatedCreditDateFrom)
	setDateIfValid(q, "estimatedCreditDate[le]", o.EstimatedCreditDateTo)
	setDateIfValid(q, "dueDate[ge]", o.DueDateFrom)
	setDateIfValid(q, "dueDate[le]", o.DueDateTo)
	setIfNonEmpty(q, "user", o.User)
	setIfNonEmpty(q, "checkoutSession", o.CheckoutSession)
	return q, nil
}

// setIfNonEmpty sets q[key] = val when val is non-empty.
func setIfNonEmpty(q url.Values, key, val string) {
	if val != "" {
		q.Set(key, val)
	}
}

// setDateIfValid sets q[key] = d.String() when d is a valid non-zero [Date].
func setDateIfValid(q url.Values, key string, d Date) {
	if d.IsValid() {
		q.Set(key, d.String())
	}
}

// PaymentStatusResult holds the status returned by GET /v3/payments/{id}/status.
type PaymentStatusResult struct {
	// Status is the current lifecycle state of the payment.
	Status PaymentStatus `json:"status"`
}

// PaymentIdentificationField holds bank slip digitable line and barcode details
// returned by GET /v3/payments/{id}/identificationField.
type PaymentIdentificationField struct {
	// IdentificationField is the bank slip digitable line (linha digitável).
	IdentificationField string `json:"identificationField"`
	// NossoNumero is the unique bank slip identification number.
	NossoNumero string `json:"nossoNumero"`
	// BarCode is the bank slip numeric barcode.
	BarCode string `json:"barCode"`
}

// BankSlipBillingInfo holds bank slip details inside [PaymentBillingInfo].
type BankSlipBillingInfo struct {
	// IdentificationField is the bank slip digitable line.
	IdentificationField string `json:"identificationField"`
	// NossoNumero is the unique bank slip number.
	NossoNumero string `json:"nossoNumero"`
	// BarCode is the bank slip barcode.
	BarCode string `json:"barCode"`
	// BankSlipURL is the URL to download the bank slip PDF.
	BankSlipURL string `json:"bankSlipUrl"`
	// DaysAfterDueDateToRegistrationCancellation is days after due date before cancellation.
	DaysAfterDueDateToRegistrationCancellation *int `json:"daysAfterDueDateToRegistrationCancellation"`
}

// PaymentPixQRCode holds the Pix QR code image and copy-paste payload returned
// by GET /v3/payments/{id}/pixQrCode.
type PaymentPixQRCode struct {
	// EncodedImage is the base64-encoded PNG image of the QR code.
	EncodedImage string `json:"encodedImage"`
	// Payload is the Pix copy-and-paste EMV payload string.
	Payload string `json:"payload"`
	// ExpirationDate is the QR code expiration timestamp ("YYYY-MM-DD HH:MM:SS").
	ExpirationDate string `json:"expirationDate"`
	// Description is the optional Pix description.
	Description string `json:"description"`
}

// PaymentBillingInfo holds payment method details returned by
// GET /v3/payments/{id}/billingInfo.
type PaymentBillingInfo struct {
	// Pix holds Pix QR code details when applicable.
	Pix *PaymentPixQRCode `json:"pix"`
	// CreditCard holds masked credit card details when applicable.
	CreditCard *CreditCardInfo `json:"creditCard"`
	// BankSlip holds bank slip details when applicable.
	BankSlip *BankSlipBillingInfo `json:"bankSlip"`
}

// PaymentViewingInfo holds customer viewing timestamps returned by
// GET /v3/payments/{id}/viewingInfo.
type PaymentViewingInfo struct {
	// InvoiceViewedDate is when the customer viewed the invoice ("YYYY-MM-DD HH:MM:SS").
	InvoiceViewedDate string `json:"invoiceViewedDate"`
	// BoletoViewedDate is when the customer viewed the bank slip ("YYYY-MM-DD HH:MM:SS").
	BoletoViewedDate string `json:"boletoViewedDate"`
}

// PaymentPayWithCreditCard holds parameters for paying an existing charge with
// a credit card (POST /v3/payments/{id}/payWithCreditCard). Formatting and
// logging methods redact all sensitive card, token, and holder data.
type PaymentPayWithCreditCard struct {
	// CreditCard holds raw credit card details when not using CreditCardToken.
	CreditCard *CreditCard `json:"creditCard,omitempty"`
	// CreditCardHolderInfo holds cardholder details when not using CreditCardToken.
	CreditCardHolderInfo *CreditCardHolderInfo `json:"creditCardHolderInfo,omitempty"`
	// CreditCardToken pays using a previously tokenized credit card.
	CreditCardToken *string `json:"creditCardToken,omitempty"`
	// ThreeDSecure configures 3DS2 challenge callback settings.
	ThreeDSecure *CreditCardThreeDSecure `json:"threeDSecure,omitempty"`
	// DeviceInfo holds browser telemetry for 3DS2 authentication.
	DeviceInfo *CreditCardDeviceInfo `json:"deviceInfo,omitempty"`
}

// String redacts sensitive card, token, and holder fields.
func (PaymentPayWithCreditCard) String() string { return redactedValue }

// GoString redacts sensitive card, token, and holder fields in %#v formatting.
func (PaymentPayWithCreditCard) GoString() string {
	return "asaas.PaymentPayWithCreditCard{" + redactedValue + "}"
}

// Format redacts sensitive card, token, and holder fields for all fmt verbs.
func (PaymentPayWithCreditCard) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts sensitive card, token, and holder fields in slog output.
func (PaymentPayWithCreditCard) LogValue() slog.Value {
	return slog.StringValue(redactedValue)
}

// MarshalJSON redacts sensitive card, token, and holder fields outside the SDK.
func (PaymentPayWithCreditCard) MarshalJSON() ([]byte, error) { return marshalRedactedJSON() }

// wirePayload returns the unredacted wire struct for API serialization.
func (in PaymentPayWithCreditCard) wirePayload() any {
	type wirePayCC struct {
		// CreditCard is the unredacted card data.
		CreditCard *wireCreditCard `json:"creditCard,omitempty"`
		// CreditCardHolderInfo is the unredacted holder data.
		CreditCardHolderInfo *wireCreditCardHolderInfo `json:"creditCardHolderInfo,omitempty"`
		// CreditCardToken is the card token.
		CreditCardToken *string `json:"creditCardToken,omitempty"`
		// ThreeDSecure is the 3DS2 config.
		ThreeDSecure *CreditCardThreeDSecure `json:"threeDSecure,omitempty"`
		// DeviceInfo is the 3DS2 telemetry.
		DeviceInfo *CreditCardDeviceInfo `json:"deviceInfo,omitempty"`
	}
	return wirePayCC{
		CreditCard:           toWireCreditCard(in.CreditCard),
		CreditCardHolderInfo: toWireCreditCardHolderInfo(in.CreditCardHolderInfo),
		CreditCardToken:      in.CreditCardToken,
		ThreeDSecure:         in.ThreeDSecure,
		DeviceInfo:           in.DeviceInfo,
	}
}

// PaymentPayWithCard holds parameters for paying an existing charge via
// POST /v3/payments/{id}/payWithCard. Formatting and logging methods redact
// sensitive card, token, and holder data.
type PaymentPayWithCard struct {
	// CardType selects the card transaction type (required).
	CardType CardTransactionType `json:"cardType"`
	// Card holds raw card details when not using CardToken.
	Card *PaymentCard `json:"card,omitempty"`
	// CardToken pays using a previously tokenized card.
	CardToken *string `json:"cardToken,omitempty"`
}

// String redacts sensitive card and token fields.
func (PaymentPayWithCard) String() string { return redactedValue }

// GoString redacts sensitive card and token fields in %#v formatting.
func (PaymentPayWithCard) GoString() string {
	return "asaas.PaymentPayWithCard{" + redactedValue + "}"
}

// Format redacts sensitive card and token fields for all fmt verbs.
func (PaymentPayWithCard) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts sensitive card and token fields in slog output.
func (PaymentPayWithCard) LogValue() slog.Value { return slog.StringValue(redactedValue) }

// MarshalJSON redacts sensitive card and token fields outside the SDK.
func (PaymentPayWithCard) MarshalJSON() ([]byte, error) { return marshalRedactedJSON() }

// wirePayload returns the unredacted wire struct for API serialization.
func (in PaymentPayWithCard) wirePayload() any {
	type wirePayCard struct {
		// CardType is the card transaction type.
		CardType CardTransactionType `json:"cardType"`
		// Card is the unredacted card payload.
		Card *wirePaymentCard `json:"card,omitempty"`
		// CardToken is the card token.
		CardToken *string `json:"cardToken,omitempty"`
	}
	return wirePayCard{
		CardType:  in.CardType,
		Card:      toWirePaymentCard(in.Card),
		CardToken: in.CardToken,
	}
}

// PaymentReceiveInCash holds parameters for marking a charge as received in
// cash outside Asaas (POST /v3/payments/{id}/receiveInCash).
type PaymentReceiveInCash struct {
	// PaymentDate is the date the customer paid (YYYY-MM-DD).
	PaymentDate *Date `json:"paymentDate,omitempty"`
	// Value is the received amount in BRL.
	Value *Money `json:"value,omitempty"`
	// NotifyCustomer sends a payment confirmation notification when true.
	NotifyCustomer *bool `json:"notifyCustomer,omitempty"`
}

// PaymentRefundSplitRequest specifies a split amount to reverse during a
// payment refund.
type PaymentRefundSplitRequest struct {
	// ID is the split identifier (required).
	ID string `json:"id"`
	// Value is the BRL amount to refund from this split (required).
	Value Money `json:"value"`
}

// PaymentRefundRequest holds parameters for refunding a payment
// (POST /v3/payments/{id}/refund).
type PaymentRefundRequest struct {
	// Value is the partial refund amount in BRL. Omit for a full refund.
	Value *Money `json:"value,omitempty"`
	// Description is the reason for the refund.
	Description *string `json:"description,omitempty"`
	// SplitRefunds specifies individual split amounts to reverse.
	SplitRefunds []PaymentRefundSplitRequest `json:"splitRefunds,omitempty"`
}

// PaymentBankSlipRefundResult holds the refund request URL returned by
// POST /v3/payments/{id}/bankSlip/refund.
type PaymentBankSlipRefundResult struct {
	// RequestURL is the URL where the customer can provide bank details for refund.
	RequestURL string `json:"requestUrl"`
}

// PaymentCreationDailyLimit holds daily charge creation quota counters.
type PaymentCreationDailyLimit struct {
	// Limit is the maximum number of charges allowed per day.
	Limit int64 `json:"limit"`
	// Used is the number of charges created today.
	Used int64 `json:"used"`
	// WasReached reports whether the daily limit has been reached.
	WasReached bool `json:"wasReached"`
}

// PaymentCreationLimits groups charge creation limits.
type PaymentCreationLimits struct {
	// Daily holds the daily charge creation limit.
	Daily PaymentCreationDailyLimit `json:"daily"`
}

// PaymentLimits holds the charge limits returned by GET /v3/payments/limits.
type PaymentLimits struct {
	// Creation holds charge creation limits.
	Creation PaymentCreationLimits `json:"creation"`
}

// PaymentSimulateRequest holds parameters for simulating net values and fees
// (POST /v3/payments/simulate).
type PaymentSimulateRequest struct {
	// Value is the total sale amount in BRL (required).
	Value Money `json:"value"`
	// InstallmentCount is the optional number of installments to simulate.
	InstallmentCount *int `json:"installmentCount,omitempty"`
	// BillingTypes lists the payment methods to simulate (required).
	BillingTypes []BillingType `json:"billingTypes"`
}

// PaymentSimulateInstallment holds per-installment amounts in a simulation.
type PaymentSimulateInstallment struct {
	// PaymentNetValue is the net amount per installment in BRL.
	PaymentNetValue Money `json:"paymentNetValue"`
	// PaymentValue is the gross amount per installment in BRL.
	PaymentValue Money `json:"paymentValue"`
}

// PaymentSimulateCreditCard holds credit card fee simulation results.
type PaymentSimulateCreditCard struct {
	// NetValue is the net amount received in BRL.
	NetValue Money `json:"netValue"`
	// FeePercentage is the card percentage fee rate.
	FeePercentage *Decimal `json:"feePercentage"`
	// OperationFee is the fixed per-operation fee in BRL.
	OperationFee *Money `json:"operationFee"`
	// Installment holds per-parcel simulation values.
	Installment *PaymentSimulateInstallment `json:"installment"`
}

// PaymentSimulateBankSlip holds bank slip fee simulation results.
type PaymentSimulateBankSlip struct {
	// NetValue is the net amount received in BRL.
	NetValue Money `json:"netValue"`
	// FeeValue is the fixed boleto fee in BRL.
	FeeValue *Money `json:"feeValue"`
	// Installment holds per-parcel simulation values.
	Installment *PaymentSimulateInstallment `json:"installment"`
}

// PaymentSimulatePix holds Pix fee simulation results.
type PaymentSimulatePix struct {
	// NetValue is the net amount received in BRL.
	NetValue Money `json:"netValue"`
	// FeePercentage is the Pix percentage fee rate, when applicable.
	FeePercentage *Decimal `json:"feePercentage"`
	// FeeValue is the fixed Pix fee in BRL, when applicable.
	FeeValue *Money `json:"feeValue"`
	// Installment holds per-parcel simulation values.
	Installment *PaymentSimulateInstallment `json:"installment"`
}

// PaymentSimulateResponse holds the simulation result returned by
// POST /v3/payments/simulate.
type PaymentSimulateResponse struct {
	// Value is the simulated gross amount in BRL.
	Value Money `json:"value"`
	// CreditCard holds credit card simulation results, when requested.
	CreditCard *PaymentSimulateCreditCard `json:"creditCard"`
	// BankSlip holds bank slip simulation results, when requested.
	BankSlip *PaymentSimulateBankSlip `json:"bankSlip"`
	// Pix holds Pix simulation results, when requested.
	Pix *PaymentSimulatePix `json:"pix"`
}

// PaymentsService provides operations on Asaas payments, lean payments,
// payment documents, refunds, and splits. It is safe for concurrent use.
type PaymentsService struct {
	// Lean provides operations on payments returning summarized payloads
	// (/v3/lean/payments).
	Lean *LeanPaymentsService

	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}

// Get retrieves a single [Payment] by id (GET /v3/payments/{id}).
func (s *PaymentsService) Get(ctx context.Context, id string) (Payment, *Response, error) {
	var out Payment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments", id},
	}, &out)
	if err != nil {
		return Payment{}, resp, err
	}
	return out, resp, nil
}

// List retrieves a single [Page] of [Payment] resources matching opts
// (GET /v3/payments).
func (s *PaymentsService) List(ctx context.Context, opts PaymentListOptions) (Page[Payment], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[Payment]{}, nil, err
	}
	var out Page[Payment]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[Payment]{}, resp, err
	}
	return out, resp, nil
}

// All returns a lazy [iter.Seq2] iterator over all [Payment] resources
// matching opts.
func (s *PaymentsService) All(ctx context.Context, opts PaymentListOptions) iter.Seq2[Payment, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, pageOpts ListOptions) (Page[Payment], error) {
		cur := opts
		cur.ListOptions = pageOpts
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// Create creates a new [Payment] (POST /v3/payments). Create is never retried
// automatically.
func (s *PaymentsService) Create(ctx context.Context, in PaymentCreate) (Payment, *Response, error) {
	if err := in.validate(); err != nil {
		return Payment{}, nil, err
	}
	var out Payment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"payments"},
		body:         in,
	}, &out)
	if err != nil {
		return Payment{}, resp, err
	}
	return out, resp, nil
}

// CreateWithCreditCard creates and immediately processes a credit card
// [Payment] (POST /v3/payments/). CreateWithCreditCard is never retried
// automatically.
func (s *PaymentsService) CreateWithCreditCard(ctx context.Context, in PaymentCreateWithCreditCard) (Payment, *Response, error) {
	if err := in.validate(); err != nil {
		return Payment{}, nil, err
	}
	var out Payment
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"payments"},
		trailingSlash: true,
		body:          in,
	}, &out)
	if err != nil {
		return Payment{}, resp, err
	}
	return out, resp, nil
}

// Update modifies an existing [Payment] by id (PUT /v3/payments/{id}). Update
// is never retried automatically.
func (s *PaymentsService) Update(ctx context.Context, id string, in PaymentUpdate) (Payment, *Response, error) {
	if err := in.validate(); err != nil {
		return Payment{}, nil, err
	}
	var out Payment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"payments", id},
		body:         in,
	}, &out)
	if err != nil {
		return Payment{}, resp, err
	}
	return out, resp, nil
}

// Delete removes an existing [Payment] by id (DELETE /v3/payments/{id}).
// Delete is never retried automatically.
func (s *PaymentsService) Delete(ctx context.Context, id string) (PaymentDeleteResult, *Response, error) {
	var out PaymentDeleteResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"payments", id},
	}, &out)
	if err != nil {
		return PaymentDeleteResult{}, resp, err
	}
	return out, resp, nil
}

// Restore restores a previously removed [Payment] by id
// (POST /v3/payments/{id}/restore). Restore is never retried automatically.
func (s *PaymentsService) Restore(ctx context.Context, id string) (Payment, *Response, error) {
	var out Payment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"payments", id, "restore"},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return Payment{}, resp, err
	}
	return out, resp, nil
}

// Status retrieves the current status of a payment
// (GET /v3/payments/{id}/status).
func (s *PaymentsService) Status(ctx context.Context, id string) (PaymentStatusResult, *Response, error) {
	var out PaymentStatusResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments", id, "status"},
	}, &out)
	if err != nil {
		return PaymentStatusResult{}, resp, err
	}
	return out, resp, nil
}

// IdentificationField retrieves the bank slip digitable line and barcode for a
// payment (GET /v3/payments/{id}/identificationField).
func (s *PaymentsService) IdentificationField(ctx context.Context, id string) (PaymentIdentificationField, *Response, error) {
	var out PaymentIdentificationField
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments", id, "identificationField"},
	}, &out)
	if err != nil {
		return PaymentIdentificationField{}, resp, err
	}
	return out, resp, nil
}

// PixQRCode retrieves the Pix QR code image and copy-paste payload for a
// payment (GET /v3/payments/{id}/pixQrCode).
func (s *PaymentsService) PixQRCode(ctx context.Context, id string) (PaymentPixQRCode, *Response, error) {
	var out PaymentPixQRCode
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments", id, "pixQrCode"},
	}, &out)
	if err != nil {
		return PaymentPixQRCode{}, resp, err
	}
	return out, resp, nil
}

// BillingInfo retrieves payment method billing details for a payment
// (GET /v3/payments/{id}/billingInfo).
func (s *PaymentsService) BillingInfo(ctx context.Context, id string) (PaymentBillingInfo, *Response, error) {
	var out PaymentBillingInfo
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments", id, "billingInfo"},
	}, &out)
	if err != nil {
		return PaymentBillingInfo{}, resp, err
	}
	return out, resp, nil
}

// ViewingInfo retrieves invoice and bank slip viewing timestamps for a payment
// (GET /v3/payments/{id}/viewingInfo).
func (s *PaymentsService) ViewingInfo(ctx context.Context, id string) (PaymentViewingInfo, *Response, error) {
	var out PaymentViewingInfo
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments", id, "viewingInfo"},
	}, &out)
	if err != nil {
		return PaymentViewingInfo{}, resp, err
	}
	return out, resp, nil
}

// PayWithCreditCard pays an existing charge with a credit card
// (POST /v3/payments/{id}/payWithCreditCard). It is never retried
// automatically.
func (s *PaymentsService) PayWithCreditCard(ctx context.Context, id string, in PaymentPayWithCreditCard) (Payment, *Response, error) {
	var out Payment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"payments", id, "payWithCreditCard"},
		body:         in,
	}, &out)
	if err != nil {
		return Payment{}, resp, err
	}
	return out, resp, nil
}

// PayWithCard pays an existing charge using a credit or voucher card
// (POST /v3/payments/{id}/payWithCard). It is never retried automatically.
func (s *PaymentsService) PayWithCard(ctx context.Context, id string, in PaymentPayWithCard) (Payment, *Response, error) {
	var out Payment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"payments", id, "payWithCard"},
		body:         in,
	}, &out)
	if err != nil {
		return Payment{}, resp, err
	}
	return out, resp, nil
}

// CaptureAuthorized captures a previously pre-authorized credit card charge
// (POST /v3/payments/{id}/captureAuthorizedPayment). It is never retried
// automatically.
func (s *PaymentsService) CaptureAuthorized(ctx context.Context, id string) (Payment, *Response, error) {
	var out Payment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"payments", id, "captureAuthorizedPayment"},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return Payment{}, resp, err
	}
	return out, resp, nil
}

// ReceiveInCash marks an unpaid charge as received in cash outside Asaas
// (POST /v3/payments/{id}/receiveInCash). It is never retried automatically.
func (s *PaymentsService) ReceiveInCash(ctx context.Context, id string, in PaymentReceiveInCash) (Payment, *Response, error) {
	if in.Value != nil && (in.Value.Currency() == "" || in.Value.Minor() <= 0) {
		return Payment{}, nil, errors.New("asaas: payment receive in cash requires positive value when set")
	}
	var out Payment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"payments", id, "receiveInCash"},
		body:         in,
	}, &out)
	if err != nil {
		return Payment{}, resp, err
	}
	return out, resp, nil
}

// UndoReceivedInCash reverts a cash-receipt confirmation on a payment
// (POST /v3/payments/{id}/undoReceivedInCash). It is never retried
// automatically.
func (s *PaymentsService) UndoReceivedInCash(ctx context.Context, id string) (Payment, *Response, error) {
	var out Payment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"payments", id, "undoReceivedInCash"},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return Payment{}, resp, err
	}
	return out, resp, nil
}

// Refund refunds a received or confirmed payment, in full or partially
// (POST /v3/payments/{id}/refund). It is never retried automatically.
func (s *PaymentsService) Refund(ctx context.Context, id string, in PaymentRefundRequest) (Payment, *Response, error) {
	if in.Value != nil && (in.Value.Currency() == "" || in.Value.Minor() <= 0) {
		return Payment{}, nil, errors.New("asaas: payment refund requires positive value when set")
	}
	for _, sp := range in.SplitRefunds {
		if sp.Value.Currency() == "" || sp.Value.Minor() <= 0 {
			return Payment{}, nil, errors.New("asaas: payment split refund requires positive value")
		}
	}
	var out Payment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"payments", id, "refund"},
		body:         in,
	}, &out)
	if err != nil {
		return Payment{}, resp, err
	}
	return out, resp, nil
}

// ListRefunds lists all refunds performed on payment id
// (GET /v3/payments/{id}/refunds).
func (s *PaymentsService) ListRefunds(ctx context.Context, id string) (Page[PaymentRefund], *Response, error) {
	var out Page[PaymentRefund]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments", id, "refunds"},
	}, &out)
	if err != nil {
		return Page[PaymentRefund]{}, resp, err
	}
	return out, resp, nil
}

// RefundBankSlip initiates a bank slip refund and returns the URL for the
// customer to provide bank account details
// (POST /v3/payments/{id}/bankSlip/refund). It is never retried automatically.
func (s *PaymentsService) RefundBankSlip(ctx context.Context, id string) (PaymentBankSlipRefundResult, *Response, error) {
	var out PaymentBankSlipRefundResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"payments", id, "bankSlip", "refund"},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return PaymentBankSlipRefundResult{}, resp, err
	}
	return out, resp, nil
}

// Limits retrieves the account's charge creation limits
// (GET /v3/payments/limits).
func (s *PaymentsService) Limits(ctx context.Context) (PaymentLimits, *Response, error) {
	var out PaymentLimits
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments", "limits"},
	}, &out)
	if err != nil {
		return PaymentLimits{}, resp, err
	}
	return out, resp, nil
}

// Simulate calculates fees and net amounts for a sale
// (POST /v3/payments/simulate). Simulate is never retried automatically.
func (s *PaymentsService) Simulate(ctx context.Context, in PaymentSimulateRequest) (PaymentSimulateResponse, *Response, error) {
	var out PaymentSimulateResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"payments", "simulate"},
		body:         in,
	}, &out)
	if err != nil {
		return PaymentSimulateResponse{}, resp, err
	}
	return out, resp, nil
}
