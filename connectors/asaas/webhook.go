package asaas

import (
	"bytes"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// Webhook constants documented by the Asaas API.
const (
	// WebhookTokenHeader is the HTTP header carrying the static authentication
	// token configured on an Asaas webhook.
	WebhookTokenHeader = "asaas-access-token" //nolint:gosec // HTTP header name, not a credential
	// DefaultMaxWebhookBodyBytes caps webhook payloads read by
	// [WebhookVerifier.Parse] and [WebhookVerifier.ParseRequest] at 1 MiB when
	// no custom limit is configured.
	DefaultMaxWebhookBodyBytes int64 = 1 << 20
)

var (
	// ErrInvalidWebhookToken is returned identically when the asaas-access-token
	// header is absent, empty, or does not match the current or previous token.
	ErrInvalidWebhookToken = errors.New("asaas: invalid webhook token")
	// ErrWebhookBodyTooLarge is returned when a webhook payload exceeds the
	// configured maximum body size.
	ErrWebhookBodyTooLarge = errors.New("asaas: webhook body too large")
	// ErrWebhookPayloadMissing is returned by typed [WebhookEvent] decoders when
	// the expected resource field is absent or null in the webhook payload.
	ErrWebhookPayloadMissing = errors.New("asaas: webhook resource payload missing")
)

// WebhookEventType identifies an Asaas webhook event name. Callers may compare
// against the documented constants below or handle unknown future event strings
// without decoding errors.
type WebhookEventType string

// Documented Asaas webhook event types across payments, invoices, transfers,
// bills, anticipations, mobile recharges, account status, subscriptions,
// checkouts, balance blocks, internal transfers, access tokens, and Pix
// Automatic.
const (
	// WebhookEventPaymentAuthorized fires when a credit card payment is authorized.
	WebhookEventPaymentAuthorized WebhookEventType = "PAYMENT_AUTHORIZED"
	// WebhookEventPaymentAwaitingRiskAnalysis fires when a payment enters risk analysis.
	WebhookEventPaymentAwaitingRiskAnalysis WebhookEventType = "PAYMENT_AWAITING_RISK_ANALYSIS"
	// WebhookEventPaymentApprovedByRiskAnalysis fires when risk analysis approves a payment.
	WebhookEventPaymentApprovedByRiskAnalysis WebhookEventType = "PAYMENT_APPROVED_BY_RISK_ANALYSIS"
	// WebhookEventPaymentReprovedByRiskAnalysis fires when risk analysis rejects a payment.
	WebhookEventPaymentReprovedByRiskAnalysis WebhookEventType = "PAYMENT_REPROVED_BY_RISK_ANALYSIS"
	// WebhookEventPaymentCreated fires when a payment is created.
	WebhookEventPaymentCreated WebhookEventType = "PAYMENT_CREATED"
	// WebhookEventPaymentUpdated fires when a payment is updated.
	WebhookEventPaymentUpdated WebhookEventType = "PAYMENT_UPDATED"
	// WebhookEventPaymentConfirmed fires when a payment is confirmed (awaiting settlement).
	WebhookEventPaymentConfirmed WebhookEventType = "PAYMENT_CONFIRMED"
	// WebhookEventPaymentReceived fires when a payment is received and settled.
	WebhookEventPaymentReceived WebhookEventType = "PAYMENT_RECEIVED"
	// WebhookEventPaymentAnticipated fires when a payment is anticipated.
	WebhookEventPaymentAnticipated WebhookEventType = "PAYMENT_ANTICIPATED"
	// WebhookEventPaymentOverdue fires when a payment becomes overdue.
	WebhookEventPaymentOverdue WebhookEventType = "PAYMENT_OVERDUE"
	// WebhookEventPaymentDeleted fires when a payment is deleted.
	WebhookEventPaymentDeleted WebhookEventType = "PAYMENT_DELETED"
	// WebhookEventPaymentRestored fires when a deleted payment is restored.
	WebhookEventPaymentRestored WebhookEventType = "PAYMENT_RESTORED"
	// WebhookEventPaymentRefunded fires when a payment is refunded.
	WebhookEventPaymentRefunded WebhookEventType = "PAYMENT_REFUNDED"
	// WebhookEventPaymentRefundInProgress fires when a payment refund is in progress.
	WebhookEventPaymentRefundInProgress WebhookEventType = "PAYMENT_REFUND_IN_PROGRESS"
	// WebhookEventPaymentRefundDenied fires when a payment refund is denied.
	WebhookEventPaymentRefundDenied WebhookEventType = "PAYMENT_REFUND_DENIED"
	// WebhookEventPaymentReceivedInCashUndone fires when a cash receipt confirmation is undone.
	WebhookEventPaymentReceivedInCashUndone WebhookEventType = "PAYMENT_RECEIVED_IN_CASH_UNDONE"
	// WebhookEventPaymentChargebackRequested fires when a chargeback is requested.
	WebhookEventPaymentChargebackRequested WebhookEventType = "PAYMENT_CHARGEBACK_REQUESTED"
	// WebhookEventPaymentChargebackDispute fires when a chargeback enters dispute.
	WebhookEventPaymentChargebackDispute WebhookEventType = "PAYMENT_CHARGEBACK_DISPUTE"
	// WebhookEventPaymentAwaitingChargebackReversal fires when awaiting chargeback reversal.
	WebhookEventPaymentAwaitingChargebackReversal WebhookEventType = "PAYMENT_AWAITING_CHARGEBACK_REVERSAL"
	// WebhookEventPaymentDunningReceived fires when a dunning payment is received.
	WebhookEventPaymentDunningReceived WebhookEventType = "PAYMENT_DUNNING_RECEIVED"
	// WebhookEventPaymentDunningRequested fires when a dunning request is created.
	WebhookEventPaymentDunningRequested WebhookEventType = "PAYMENT_DUNNING_REQUESTED"
	// WebhookEventPaymentBankSlipCancelled fires when a bank slip is cancelled.
	WebhookEventPaymentBankSlipCancelled WebhookEventType = "PAYMENT_BANK_SLIP_CANCELLED"
	// WebhookEventPaymentBankSlipViewed fires when a customer views a bank slip.
	WebhookEventPaymentBankSlipViewed WebhookEventType = "PAYMENT_BANK_SLIP_VIEWED"
	// WebhookEventPaymentCheckoutViewed fires when a customer views the invoice checkout.
	WebhookEventPaymentCheckoutViewed WebhookEventType = "PAYMENT_CHECKOUT_VIEWED"
	// WebhookEventPaymentCreditCardCaptureRefused fires when card capture is refused.
	WebhookEventPaymentCreditCardCaptureRefused WebhookEventType = "PAYMENT_CREDIT_CARD_CAPTURE_REFUSED"
	// WebhookEventPaymentCreditCardInvalid fires when card details are invalid.
	WebhookEventPaymentCreditCardInvalid WebhookEventType = "PAYMENT_CREDIT_CARD_INVALID"
	// WebhookEventPaymentPartiallyRefunded fires when a payment is partially refunded.
	WebhookEventPaymentPartiallyRefunded WebhookEventType = "PAYMENT_PARTIALLY_REFUNDED"
	// WebhookEventPaymentSplitCancelled fires when a payment split is cancelled.
	WebhookEventPaymentSplitCancelled WebhookEventType = "PAYMENT_SPLIT_CANCELLED"
	// WebhookEventPaymentSplitDivergenceBlock fires when a split divergence blocks a payment.
	WebhookEventPaymentSplitDivergenceBlock WebhookEventType = "PAYMENT_SPLIT_DIVERGENCE_BLOCK"
	// WebhookEventPaymentSplitDivergenceBlockFinished fires when a split divergence block ends.
	WebhookEventPaymentSplitDivergenceBlockFinished WebhookEventType = "PAYMENT_SPLIT_DIVERGENCE_BLOCK_FINISHED"
	// WebhookEventPaymentSplitDone fires when a payment split completes.
	WebhookEventPaymentSplitDone WebhookEventType = "PAYMENT_SPLIT_DONE"

	// WebhookEventInvoiceCreated fires when an invoice is created.
	WebhookEventInvoiceCreated WebhookEventType = "INVOICE_CREATED"
	// WebhookEventInvoiceUpdated fires when an invoice is updated.
	WebhookEventInvoiceUpdated WebhookEventType = "INVOICE_UPDATED"
	// WebhookEventInvoiceSynchronized fires when an invoice is synchronized with the municipality.
	WebhookEventInvoiceSynchronized WebhookEventType = "INVOICE_SYNCHRONIZED"
	// WebhookEventInvoiceAuthorized fires when an invoice is authorized.
	WebhookEventInvoiceAuthorized WebhookEventType = "INVOICE_AUTHORIZED"
	// WebhookEventInvoiceProcessingCancellation fires when an invoice cancellation is processing.
	WebhookEventInvoiceProcessingCancellation WebhookEventType = "INVOICE_PROCESSING_CANCELLATION"
	// WebhookEventInvoiceCanceled fires when an invoice is canceled.
	WebhookEventInvoiceCanceled WebhookEventType = "INVOICE_CANCELED"
	// WebhookEventInvoiceCancellationDenied fires when an invoice cancellation is denied.
	WebhookEventInvoiceCancellationDenied WebhookEventType = "INVOICE_CANCELLATION_DENIED"
	// WebhookEventInvoiceError fires when invoice issuance fails.
	WebhookEventInvoiceError WebhookEventType = "INVOICE_ERROR"

	// WebhookEventTransferCreated fires when a transfer is created.
	WebhookEventTransferCreated WebhookEventType = "TRANSFER_CREATED"
	// WebhookEventTransferPending fires when a transfer is pending.
	WebhookEventTransferPending WebhookEventType = "TRANSFER_PENDING"
	// WebhookEventTransferInBankProcessing fires when a transfer is in bank processing.
	WebhookEventTransferInBankProcessing WebhookEventType = "TRANSFER_IN_BANK_PROCESSING"
	// WebhookEventTransferBlocked fires when a transfer is blocked.
	WebhookEventTransferBlocked WebhookEventType = "TRANSFER_BLOCKED"
	// WebhookEventTransferDone fires when a transfer completes.
	WebhookEventTransferDone WebhookEventType = "TRANSFER_DONE"
	// WebhookEventTransferFailed fires when a transfer fails.
	WebhookEventTransferFailed WebhookEventType = "TRANSFER_FAILED"
	// WebhookEventTransferCancelled fires when a transfer is cancelled.
	WebhookEventTransferCancelled WebhookEventType = "TRANSFER_CANCELLED"

	// WebhookEventBillCreated fires when a bill payment is created.
	WebhookEventBillCreated WebhookEventType = "BILL_CREATED"
	// WebhookEventBillPending fires when a bill payment is pending.
	WebhookEventBillPending WebhookEventType = "BILL_PENDING"
	// WebhookEventBillBankProcessing fires when a bill payment is in bank processing.
	WebhookEventBillBankProcessing WebhookEventType = "BILL_BANK_PROCESSING"
	// WebhookEventBillPaid fires when a bill payment is paid.
	WebhookEventBillPaid WebhookEventType = "BILL_PAID"
	// WebhookEventBillCancelled fires when a bill payment is cancelled.
	WebhookEventBillCancelled WebhookEventType = "BILL_CANCELLED"
	// WebhookEventBillFailed fires when a bill payment fails.
	WebhookEventBillFailed WebhookEventType = "BILL_FAILED"
	// WebhookEventBillRefunded fires when a bill payment is refunded.
	WebhookEventBillRefunded WebhookEventType = "BILL_REFUNDED"

	// WebhookEventReceivableAnticipationCancelled fires when an anticipation is cancelled.
	WebhookEventReceivableAnticipationCancelled WebhookEventType = "RECEIVABLE_ANTICIPATION_CANCELLED"
	// WebhookEventReceivableAnticipationScheduled fires when an anticipation is scheduled.
	WebhookEventReceivableAnticipationScheduled WebhookEventType = "RECEIVABLE_ANTICIPATION_SCHEDULED"
	// WebhookEventReceivableAnticipationPending fires when an anticipation is pending.
	WebhookEventReceivableAnticipationPending WebhookEventType = "RECEIVABLE_ANTICIPATION_PENDING"
	// WebhookEventReceivableAnticipationCredited fires when an anticipation is credited.
	WebhookEventReceivableAnticipationCredited WebhookEventType = "RECEIVABLE_ANTICIPATION_CREDITED" //nolint:gosec // event name constant, not a credential
	// WebhookEventReceivableAnticipationDebited fires when an anticipation is debited.
	WebhookEventReceivableAnticipationDebited WebhookEventType = "RECEIVABLE_ANTICIPATION_DEBITED"
	// WebhookEventReceivableAnticipationDenied fires when an anticipation is denied.
	WebhookEventReceivableAnticipationDenied WebhookEventType = "RECEIVABLE_ANTICIPATION_DENIED"
	// WebhookEventReceivableAnticipationOverdue fires when an anticipation becomes overdue.
	WebhookEventReceivableAnticipationOverdue WebhookEventType = "RECEIVABLE_ANTICIPATION_OVERDUE"

	// WebhookEventMobilePhoneRechargePending fires when a mobile recharge is pending.
	WebhookEventMobilePhoneRechargePending WebhookEventType = "MOBILE_PHONE_RECHARGE_PENDING"
	// WebhookEventMobilePhoneRechargeCancelled fires when a mobile recharge is cancelled.
	WebhookEventMobilePhoneRechargeCancelled WebhookEventType = "MOBILE_PHONE_RECHARGE_CANCELLED"
	// WebhookEventMobilePhoneRechargeConfirmed fires when a mobile recharge is confirmed.
	WebhookEventMobilePhoneRechargeConfirmed WebhookEventType = "MOBILE_PHONE_RECHARGE_CONFIRMED"
	// WebhookEventMobilePhoneRechargeRefunded fires when a mobile recharge is refunded.
	WebhookEventMobilePhoneRechargeRefunded WebhookEventType = "MOBILE_PHONE_RECHARGE_REFUNDED"

	// WebhookEventAccountStatusBankAccountInfoApproved fires when bank account info is approved.
	WebhookEventAccountStatusBankAccountInfoApproved WebhookEventType = "ACCOUNT_STATUS_BANK_ACCOUNT_INFO_APPROVED"
	// WebhookEventAccountStatusBankAccountInfoAwaitingApproval fires when bank account info awaits approval.
	WebhookEventAccountStatusBankAccountInfoAwaitingApproval WebhookEventType = "ACCOUNT_STATUS_BANK_ACCOUNT_INFO_AWAITING_APPROVAL"
	// WebhookEventAccountStatusBankAccountInfoPending fires when bank account info is pending.
	WebhookEventAccountStatusBankAccountInfoPending WebhookEventType = "ACCOUNT_STATUS_BANK_ACCOUNT_INFO_PENDING"
	// WebhookEventAccountStatusBankAccountInfoRejected fires when bank account info is rejected.
	WebhookEventAccountStatusBankAccountInfoRejected WebhookEventType = "ACCOUNT_STATUS_BANK_ACCOUNT_INFO_REJECTED"
	// WebhookEventAccountStatusCommercialInfoApproved fires when commercial info is approved.
	WebhookEventAccountStatusCommercialInfoApproved WebhookEventType = "ACCOUNT_STATUS_COMMERCIAL_INFO_APPROVED"
	// WebhookEventAccountStatusCommercialInfoAwaitingApproval fires when commercial info awaits approval.
	WebhookEventAccountStatusCommercialInfoAwaitingApproval WebhookEventType = "ACCOUNT_STATUS_COMMERCIAL_INFO_AWAITING_APPROVAL"
	// WebhookEventAccountStatusCommercialInfoExpired fires when commercial info expires.
	WebhookEventAccountStatusCommercialInfoExpired WebhookEventType = "ACCOUNT_STATUS_COMMERCIAL_INFO_EXPIRED"
	// WebhookEventAccountStatusCommercialInfoExpiringSoon fires when commercial info is expiring soon.
	WebhookEventAccountStatusCommercialInfoExpiringSoon WebhookEventType = "ACCOUNT_STATUS_COMMERCIAL_INFO_EXPIRING_SOON"
	// WebhookEventAccountStatusCommercialInfoPending fires when commercial info is pending.
	WebhookEventAccountStatusCommercialInfoPending WebhookEventType = "ACCOUNT_STATUS_COMMERCIAL_INFO_PENDING"
	// WebhookEventAccountStatusCommercialInfoRejected fires when commercial info is rejected.
	WebhookEventAccountStatusCommercialInfoRejected WebhookEventType = "ACCOUNT_STATUS_COMMERCIAL_INFO_REJECTED"
	// WebhookEventAccountStatusDisableScheduleCancelled fires when scheduled account disable is cancelled.
	WebhookEventAccountStatusDisableScheduleCancelled WebhookEventType = "ACCOUNT_STATUS_DISABLE_SCHEDULE_CANCELLED"
	// WebhookEventAccountStatusDisableScheduled fires when account disable is scheduled.
	WebhookEventAccountStatusDisableScheduled WebhookEventType = "ACCOUNT_STATUS_DISABLE_SCHEDULED"
	// WebhookEventAccountStatusDisabled fires when an account is disabled.
	WebhookEventAccountStatusDisabled WebhookEventType = "ACCOUNT_STATUS_DISABLED"
	// WebhookEventAccountStatusDocumentApproved fires when account documents are approved.
	WebhookEventAccountStatusDocumentApproved WebhookEventType = "ACCOUNT_STATUS_DOCUMENT_APPROVED"
	// WebhookEventAccountStatusDocumentAwaitingApproval fires when account documents await approval.
	WebhookEventAccountStatusDocumentAwaitingApproval WebhookEventType = "ACCOUNT_STATUS_DOCUMENT_AWAITING_APPROVAL"
	// WebhookEventAccountStatusDocumentPending fires when account documents are pending.
	WebhookEventAccountStatusDocumentPending WebhookEventType = "ACCOUNT_STATUS_DOCUMENT_PENDING"
	// WebhookEventAccountStatusDocumentRejected fires when account documents are rejected.
	WebhookEventAccountStatusDocumentRejected WebhookEventType = "ACCOUNT_STATUS_DOCUMENT_REJECTED"
	// WebhookEventAccountStatusGeneralApprovalApproved fires when general account approval succeeds.
	WebhookEventAccountStatusGeneralApprovalApproved WebhookEventType = "ACCOUNT_STATUS_GENERAL_APPROVAL_APPROVED"
	// WebhookEventAccountStatusGeneralApprovalAwaitingApproval fires when general account approval is awaited.
	WebhookEventAccountStatusGeneralApprovalAwaitingApproval WebhookEventType = "ACCOUNT_STATUS_GENERAL_APPROVAL_AWAITING_APPROVAL"
	// WebhookEventAccountStatusGeneralApprovalPending fires when general account approval is pending.
	WebhookEventAccountStatusGeneralApprovalPending WebhookEventType = "ACCOUNT_STATUS_GENERAL_APPROVAL_PENDING"
	// WebhookEventAccountStatusGeneralApprovalRejected fires when general account approval is rejected.
	WebhookEventAccountStatusGeneralApprovalRejected WebhookEventType = "ACCOUNT_STATUS_GENERAL_APPROVAL_REJECTED"

	// WebhookEventSubscriptionCreated fires when a subscription is created.
	WebhookEventSubscriptionCreated WebhookEventType = "SUBSCRIPTION_CREATED"
	// WebhookEventSubscriptionUpdated fires when a subscription is updated.
	WebhookEventSubscriptionUpdated WebhookEventType = "SUBSCRIPTION_UPDATED"
	// WebhookEventSubscriptionInactivated fires when a subscription is inactivated.
	WebhookEventSubscriptionInactivated WebhookEventType = "SUBSCRIPTION_INACTIVATED"
	// WebhookEventSubscriptionDeleted fires when a subscription is deleted.
	WebhookEventSubscriptionDeleted WebhookEventType = "SUBSCRIPTION_DELETED"
	// WebhookEventSubscriptionSplitDisabled fires when a subscription split is disabled.
	WebhookEventSubscriptionSplitDisabled WebhookEventType = "SUBSCRIPTION_SPLIT_DISABLED"
	// WebhookEventSubscriptionSplitDivergenceBlock fires when a subscription split divergence block starts.
	WebhookEventSubscriptionSplitDivergenceBlock WebhookEventType = "SUBSCRIPTION_SPLIT_DIVERGENCE_BLOCK"
	// WebhookEventSubscriptionSplitDivergenceBlockFinished fires when a subscription split divergence block ends.
	WebhookEventSubscriptionSplitDivergenceBlockFinished WebhookEventType = "SUBSCRIPTION_SPLIT_DIVERGENCE_BLOCK_FINISHED"

	// WebhookEventCheckoutCreated fires when a checkout session is created.
	WebhookEventCheckoutCreated WebhookEventType = "CHECKOUT_CREATED"
	// WebhookEventCheckoutCanceled fires when a checkout session is canceled.
	WebhookEventCheckoutCanceled WebhookEventType = "CHECKOUT_CANCELED"
	// WebhookEventCheckoutExpired fires when a checkout session expires.
	WebhookEventCheckoutExpired WebhookEventType = "CHECKOUT_EXPIRED"
	// WebhookEventCheckoutPaid fires when a checkout session is paid.
	WebhookEventCheckoutPaid WebhookEventType = "CHECKOUT_PAID"

	// WebhookEventBalanceValueBlocked fires when account balance value is blocked.
	WebhookEventBalanceValueBlocked WebhookEventType = "BALANCE_VALUE_BLOCKED"
	// WebhookEventBalanceValueUnblocked fires when account balance value is unblocked.
	WebhookEventBalanceValueUnblocked WebhookEventType = "BALANCE_VALUE_UNBLOCKED"

	// WebhookEventInternalTransferCredit fires when an internal transfer credits the account.
	WebhookEventInternalTransferCredit WebhookEventType = "INTERNAL_TRANSFER_CREDIT"
	// WebhookEventInternalTransferDebit fires when an internal transfer debits the account.
	WebhookEventInternalTransferDebit WebhookEventType = "INTERNAL_TRANSFER_DEBIT"

	// WebhookEventAccessTokenCreated fires when an access token is created.
	WebhookEventAccessTokenCreated WebhookEventType = "ACCESS_TOKEN_CREATED"
	// WebhookEventAccessTokenDeleted fires when an access token is deleted.
	WebhookEventAccessTokenDeleted WebhookEventType = "ACCESS_TOKEN_DELETED"
	// WebhookEventAccessTokenDisabled fires when an access token is disabled.
	WebhookEventAccessTokenDisabled WebhookEventType = "ACCESS_TOKEN_DISABLED"
	// WebhookEventAccessTokenEnabled fires when an access token is enabled.
	WebhookEventAccessTokenEnabled WebhookEventType = "ACCESS_TOKEN_ENABLED"
	// WebhookEventAccessTokenExpired fires when an access token expires.
	WebhookEventAccessTokenExpired WebhookEventType = "ACCESS_TOKEN_EXPIRED"
	// WebhookEventAccessTokenExpiringSoon fires when an access token is expiring soon.
	WebhookEventAccessTokenExpiringSoon WebhookEventType = "ACCESS_TOKEN_EXPIRING_SOON"

	// WebhookEventPixAutomaticRecurringAuthorizationCreated fires when a Pix Automatic authorization is created.
	WebhookEventPixAutomaticRecurringAuthorizationCreated WebhookEventType = "PIX_AUTOMATIC_RECURRING_AUTHORIZATION_CREATED"
	// WebhookEventPixAutomaticRecurringAuthorizationActivated fires when a Pix Automatic authorization is activated.
	WebhookEventPixAutomaticRecurringAuthorizationActivated WebhookEventType = "PIX_AUTOMATIC_RECURRING_AUTHORIZATION_ACTIVATED"
	// WebhookEventPixAutomaticRecurringAuthorizationCancelled fires when a Pix Automatic authorization is cancelled.
	WebhookEventPixAutomaticRecurringAuthorizationCancelled WebhookEventType = "PIX_AUTOMATIC_RECURRING_AUTHORIZATION_CANCELLED"
	// WebhookEventPixAutomaticRecurringAuthorizationExpired fires when a Pix Automatic authorization expires.
	WebhookEventPixAutomaticRecurringAuthorizationExpired WebhookEventType = "PIX_AUTOMATIC_RECURRING_AUTHORIZATION_EXPIRED"
	// WebhookEventPixAutomaticRecurringAuthorizationRefused fires when a Pix Automatic authorization is refused.
	WebhookEventPixAutomaticRecurringAuthorizationRefused WebhookEventType = "PIX_AUTOMATIC_RECURRING_AUTHORIZATION_REFUSED"
	// WebhookEventPixAutomaticRecurringPaymentInstructionCreated fires when a Pix Automatic payment instruction is created.
	WebhookEventPixAutomaticRecurringPaymentInstructionCreated WebhookEventType = "PIX_AUTOMATIC_RECURRING_PAYMENT_INSTRUCTION_CREATED"
	// WebhookEventPixAutomaticRecurringPaymentInstructionScheduled fires when a Pix Automatic payment instruction is scheduled.
	WebhookEventPixAutomaticRecurringPaymentInstructionScheduled WebhookEventType = "PIX_AUTOMATIC_RECURRING_PAYMENT_INSTRUCTION_SCHEDULED"
	// WebhookEventPixAutomaticRecurringPaymentInstructionRefused fires when a Pix Automatic payment instruction is refused.
	WebhookEventPixAutomaticRecurringPaymentInstructionRefused WebhookEventType = "PIX_AUTOMATIC_RECURRING_PAYMENT_INSTRUCTION_REFUSED"
	// WebhookEventPixAutomaticRecurringPaymentInstructionCancelled fires when a Pix Automatic payment instruction is cancelled.
	WebhookEventPixAutomaticRecurringPaymentInstructionCancelled WebhookEventType = "PIX_AUTOMATIC_RECURRING_PAYMENT_INSTRUCTION_CANCELLED"
	// WebhookEventPixAutomaticRecurringEligibilityUpdated fires when Pix Automatic eligibility is updated.
	WebhookEventPixAutomaticRecurringEligibilityUpdated WebhookEventType = "PIX_AUTOMATIC_RECURRING_ELIGIBILITY_UPDATED"
)

// WebhookEvent represents a decoded Asaas webhook delivery. Consumers should
// persist [WebhookEvent.ID] with a unique key to discard duplicate deliveries
// (Asaas delivers webhooks at-least-once). Resource-specific fields (such as
// "payment", "transfer", or "subscription") are preserved in [WebhookEvent.Raw]
// and can be decoded via the typed helper methods below or [WebhookEvent.DecodeField].
// Unknown or future event types never fail decoding.
type WebhookEvent struct {
	// ID is the unique event identifier used for consumer deduplication.
	ID string `json:"id"`
	// Event is the Asaas event name (for example [WebhookEventPaymentReceived]).
	Event WebhookEventType `json:"event"`
	// DateCreated is the event creation timestamp reported by Asaas
	// (for example "2024-06-12 16:45:03").
	DateCreated string `json:"dateCreated"`
	// AccountID is the optional account identifier included in multi-account
	// webhook deliveries.
	AccountID string `json:"accountId,omitempty"`
	// Raw holds a copy of the complete raw JSON payload so callers can decode
	// any resource-specific object, including future event types.
	Raw json.RawMessage `json:"-"`
}

// DecodeField decodes the named top-level JSON field from [WebhookEvent.Raw]
// into dst. It returns [ErrWebhookPayloadMissing] when the field is absent or
// null.
func (e WebhookEvent) DecodeField(field string, dst any) error {
	if len(e.Raw) == 0 {
		return ErrWebhookPayloadMissing
	}
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(e.Raw, &envelope); err != nil {
		return fmt.Errorf("asaas: decode webhook envelope: %w", err)
	}
	raw, ok := envelope[field]
	if !ok || len(bytes.TrimSpace(raw)) == 0 || string(bytes.TrimSpace(raw)) == "null" {
		return ErrWebhookPayloadMissing
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return fmt.Errorf("asaas: decode webhook field %q: %w", field, err)
	}
	return nil
}

// decodeWebhookField decodes field from e.Raw into a newly allocated T.
func decodeWebhookField[T any](e WebhookEvent, field string) (*T, error) {
	var out T
	if err := e.DecodeField(field, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Payment decodes the "payment" object from the webhook payload.
func (e WebhookEvent) Payment() (*Payment, error) {
	return decodeWebhookField[Payment](e, "payment")
}

// Subscription decodes the "subscription" object from the webhook payload.
func (e WebhookEvent) Subscription() (*Subscription, error) {
	return decodeWebhookField[Subscription](e, "subscription")
}

// Transfer decodes the "transfer" object from the webhook payload.
func (e WebhookEvent) Transfer() (*Transfer, error) {
	return decodeWebhookField[Transfer](e, "transfer")
}

// Invoice decodes the "invoice" object from the webhook payload.
func (e WebhookEvent) Invoice() (*Invoice, error) {
	return decodeWebhookField[Invoice](e, "invoice")
}

// Bill decodes the "bill" object from the webhook payload.
func (e WebhookEvent) Bill() (*Bill, error) {
	return decodeWebhookField[Bill](e, "bill")
}

// Anticipation decodes the "anticipation" object from the webhook payload.
func (e WebhookEvent) Anticipation() (*Anticipation, error) {
	return decodeWebhookField[Anticipation](e, "anticipation")
}

// MobilePhoneRecharge decodes the "mobilePhoneRecharge" object from the webhook payload.
func (e WebhookEvent) MobilePhoneRecharge() (*MobilePhoneRecharge, error) {
	return decodeWebhookField[MobilePhoneRecharge](e, "mobilePhoneRecharge")
}

// Checkout decodes the "checkout" object from the webhook payload.
func (e WebhookEvent) Checkout() (*CheckoutSession, error) {
	return decodeWebhookField[CheckoutSession](e, "checkout")
}

// AccountStatus decodes the "accountStatus" object from the webhook payload.
func (e WebhookEvent) AccountStatus() (*MyAccountStatus, error) {
	return decodeWebhookField[MyAccountStatus](e, "accountStatus")
}

// PixAutomaticAuthorization decodes the "pixAutomaticRecurringAuthorization"
// object from the webhook payload.
func (e WebhookEvent) PixAutomaticAuthorization() (*PixAutomaticAuthorization, error) {
	return decodeWebhookField[PixAutomaticAuthorization](e, "pixAutomaticRecurringAuthorization")
}

// PixAutomaticPaymentInstruction decodes the "pixAutomaticRecurringPaymentInstruction"
// object from the webhook payload.
func (e WebhookEvent) PixAutomaticPaymentInstruction() (*PixAutomaticPaymentInstruction, error) {
	return decodeWebhookField[PixAutomaticPaymentInstruction](e, "pixAutomaticRecurringPaymentInstruction")
}

// WebhookOption configures a [WebhookVerifier].
type WebhookOption func(*WebhookVerifier) error

// WithPreviousWebhookToken configures a secondary token accepted alongside the
// current token so callers can rotate Asaas webhook authTokens without
// downtime.
func WithPreviousWebhookToken(previous Secret) WebhookOption {
	return func(v *WebhookVerifier) error {
		if previous.IsZero() {
			return errors.New("asaas: previous webhook token must not be empty")
		}
		v.hasPrevious = true
		v.previousDigest = sha256.Sum256([]byte(previous.Reveal()))
		return nil
	}
}

// WithWebhookMaxBodyBytes overrides [DefaultMaxWebhookBodyBytes] for payload
// verification.
func WithWebhookMaxBodyBytes(n int64) WebhookOption {
	return func(v *WebhookVerifier) error {
		if n <= 0 {
			return errors.New("asaas: webhook max body bytes must be positive")
		}
		v.maxBodyBytes = n
		return nil
	}
}

// WebhookVerifier validates the Asaas asaas-access-token webhook header in
// constant time and decodes bounded JSON webhook payloads. Token comparison
// runs over SHA-256 digests so the expected token length is never leaked.
// Missing, empty, and wrong headers return [ErrInvalidWebhookToken]
// identically. It is safe for concurrent use once constructed.
type WebhookVerifier struct {
	// currentDigest is the SHA-256 digest of the active webhook token.
	currentDigest [sha256.Size]byte
	// previousDigest is the SHA-256 digest of the optional rotation token.
	previousDigest [sha256.Size]byte
	// hasPrevious reports whether a previous rotation token was configured.
	hasPrevious bool
	// maxBodyBytes caps the payload size accepted by Parse and ParseRequest.
	maxBodyBytes int64
}

// NewWebhookVerifier constructs a [WebhookVerifier] that validates the
// asaas-access-token header against current (and an optional previous token
// via [WithPreviousWebhookToken]).
func NewWebhookVerifier(current Secret, opts ...WebhookOption) (*WebhookVerifier, error) {
	if current.IsZero() {
		return nil, errors.New("asaas: webhook token must not be empty")
	}
	v := &WebhookVerifier{
		currentDigest: sha256.Sum256([]byte(current.Reveal())),
		maxBodyBytes:  DefaultMaxWebhookBodyBytes,
	}
	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("asaas: webhook option must not be nil")
		}
		if err := opt(v); err != nil {
			return nil, err
		}
	}
	return v, nil
}

// VerifyHeader validates the asaas-access-token header using constant-time
// comparison over SHA-256 digests so token length is never leaked. Missing,
// empty, and wrong headers all return [ErrInvalidWebhookToken] with the same
// message.
func (v *WebhookVerifier) VerifyHeader(header http.Header) error {
	var raw string
	if header != nil {
		raw = header.Get(WebhookTokenHeader)
	}
	gotDigest := sha256.Sum256([]byte(raw))
	matched := subtle.ConstantTimeCompare(gotDigest[:], v.currentDigest[:])
	if v.hasPrevious {
		// Always evaluate both comparisons without short-circuiting.
		matched |= subtle.ConstantTimeCompare(gotDigest[:], v.previousDigest[:])
	}
	if raw == "" || matched != 1 {
		return ErrInvalidWebhookToken
	}
	return nil
}

// Parse verifies header, enforces the body size limit on payload, and decodes
// payload into a [WebhookEvent].
func (v *WebhookVerifier) Parse(payload []byte, header http.Header) (WebhookEvent, error) {
	if err := v.VerifyHeader(header); err != nil {
		return WebhookEvent{}, err
	}
	if int64(len(payload)) > v.maxBodyBytes {
		return WebhookEvent{}, ErrWebhookBodyTooLarge
	}
	return decodeWebhookEvent(payload)
}

// ParseRequest verifies the asaas-access-token header on r before reading its
// body with the configured byte limit, returning the decoded [WebhookEvent]
// and raw payload bytes.
func (v *WebhookVerifier) ParseRequest(r *http.Request) (WebhookEvent, []byte, error) {
	if r == nil {
		return WebhookEvent{}, nil, ErrInvalidWebhookToken
	}
	if err := v.VerifyHeader(r.Header); err != nil {
		return WebhookEvent{}, nil, err
	}
	if r.Body == nil {
		return WebhookEvent{}, nil, errors.New("asaas: empty webhook body")
	}
	payload, err := io.ReadAll(io.LimitReader(r.Body, v.maxBodyBytes+1))
	if err != nil {
		return WebhookEvent{}, nil, fmt.Errorf("asaas: read webhook body: %w", err)
	}
	if int64(len(payload)) > v.maxBodyBytes {
		return WebhookEvent{}, nil, ErrWebhookBodyTooLarge
	}
	ev, err := decodeWebhookEvent(payload)
	if err != nil {
		return WebhookEvent{}, nil, err
	}
	return ev, payload, nil
}

// decodeWebhookEvent decodes a single JSON object into a [WebhookEvent],
// preserving the complete raw payload in [WebhookEvent.Raw] and rejecting
// null, non-object payloads, and trailing non-whitespace data.
func decodeWebhookEvent(payload []byte) (WebhookEvent, error) {
	trimmed := bytes.TrimSpace(payload)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return WebhookEvent{}, errors.New("asaas: webhook payload must be a JSON object")
	}
	var ev WebhookEvent
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	if err := dec.Decode(&ev); err != nil {
		return WebhookEvent{}, fmt.Errorf("asaas: decode webhook event: %w", err)
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		return WebhookEvent{}, errors.New("asaas: trailing data after webhook event")
	}
	rawCopy := make([]byte, len(payload))
	copy(rawCopy, payload)
	ev.Raw = rawCopy
	return ev, nil
}
