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

// PixKeyType identifies the type of a Pix address key.
type PixKeyType string

// Known [PixKeyType] values accepted and returned by the Asaas API.
const (
	// PixKeyTypeEVP represents a random UUID Pix key.
	PixKeyTypeEVP PixKeyType = "EVP"
	// PixKeyTypeCPF represents a CPF Pix key.
	PixKeyTypeCPF PixKeyType = "CPF"
	// PixKeyTypeCNPJ represents a CNPJ Pix key.
	PixKeyTypeCNPJ PixKeyType = "CNPJ"
	// PixKeyTypeEmail represents an email Pix key.
	PixKeyTypeEmail PixKeyType = "EMAIL"
	// PixKeyTypePhone represents a phone number Pix key.
	PixKeyTypePhone PixKeyType = "PHONE"
)

// PixKeyStatus identifies the lifecycle state of a Pix address key.
type PixKeyStatus string

// Known [PixKeyStatus] values accepted and returned by the Asaas API.
const (
	// PixKeyStatusAwaitingActivation indicates a key awaiting activation.
	PixKeyStatusAwaitingActivation PixKeyStatus = "AWAITING_ACTIVATION"
	// PixKeyStatusActive indicates an active Pix key.
	PixKeyStatusActive PixKeyStatus = "ACTIVE"
	// PixKeyStatusAwaitingDeletion indicates a key pending deletion.
	PixKeyStatusAwaitingDeletion PixKeyStatus = "AWAITING_DELETION"
	// PixKeyStatusAwaitingAccountDeletion indicates a key awaiting account deletion.
	PixKeyStatusAwaitingAccountDeletion PixKeyStatus = "AWAITING_ACCOUNT_DELETION"
	// PixKeyStatusDeleted indicates a removed Pix key.
	PixKeyStatusDeleted PixKeyStatus = "DELETED"
	// PixKeyStatusError indicates a key registration error.
	PixKeyStatusError PixKeyStatus = "ERROR"
)

// PixTransactionStatus identifies the state of a Pix transaction.
type PixTransactionStatus string

// Known [PixTransactionStatus] values accepted and returned by the Asaas API.
const (
	// PixTransactionStatusAwaitingBalanceValidation indicates balance check pending.
	PixTransactionStatusAwaitingBalanceValidation PixTransactionStatus = "AWAITING_BALANCE_VALIDATION"
	// PixTransactionStatusAwaitingInstantPaymentAccountBalance indicates SPI balance pending.
	PixTransactionStatusAwaitingInstantPaymentAccountBalance PixTransactionStatus = "AWAITING_INSTANT_PAYMENT_ACCOUNT_BALANCE"
	// PixTransactionStatusAwaitingCriticalActionAuthorization indicates pending MFA approval.
	PixTransactionStatusAwaitingCriticalActionAuthorization PixTransactionStatus = "AWAITING_CRITICAL_ACTION_AUTHORIZATION"
	// PixTransactionStatusAwaitingCheckoutRiskAnalysisRequest indicates risk review pending.
	PixTransactionStatusAwaitingCheckoutRiskAnalysisRequest PixTransactionStatus = "AWAITING_CHECKOUT_RISK_ANALYSIS_REQUEST"
	// PixTransactionStatusAwaitingCashInRiskAnalysis indicates incoming risk review.
	PixTransactionStatusAwaitingCashInRiskAnalysis PixTransactionStatus = "AWAITING_CASH_IN_RISK_ANALYSIS"
	// PixTransactionStatusScheduled indicates a future scheduled Pix payment.
	PixTransactionStatusScheduled PixTransactionStatus = "SCHEDULED"
	// PixTransactionStatusAwaitingRequest indicates queued for settlement.
	PixTransactionStatusAwaitingRequest PixTransactionStatus = "AWAITING_REQUEST"
	// PixTransactionStatusRequested indicates sent to SPI.
	PixTransactionStatusRequested PixTransactionStatus = "REQUESTED"
	// PixTransactionStatusDone indicates a completed Pix transaction.
	PixTransactionStatusDone PixTransactionStatus = "DONE"
	// PixTransactionStatusRefused indicates a refused Pix transaction.
	PixTransactionStatusRefused PixTransactionStatus = "REFUSED"
	// PixTransactionStatusCancelled indicates a canceled Pix transaction.
	PixTransactionStatusCancelled PixTransactionStatus = "CANCELLED"
)

// PixTransactionType identifies the direction or kind of a Pix transaction.
type PixTransactionType string

// Known [PixTransactionType] values accepted and returned by the Asaas API.
const (
	// PixTransactionTypeDebit represents an outgoing Pix payment.
	PixTransactionTypeDebit PixTransactionType = "DEBIT"
	// PixTransactionTypeCredit represents an incoming Pix receipt.
	PixTransactionTypeCredit PixTransactionType = "CREDIT"
	// PixTransactionTypeCreditRefund represents a refunded incoming Pix.
	PixTransactionTypeCreditRefund PixTransactionType = "CREDIT_REFUND"
	// PixTransactionTypeDebitRefund represents a refunded outgoing Pix.
	PixTransactionTypeDebitRefund PixTransactionType = "DEBIT_REFUND"
	// PixTransactionTypeDebitRefundCancellation represents a canceled debit refund.
	PixTransactionTypeDebitRefundCancellation PixTransactionType = "DEBIT_REFUND_CANCELLATION"
)

// PixKeyQRCode holds the static QR code image and payload for a Pix key.
type PixKeyQRCode struct {
	// EncodedImage is the base64-encoded PNG image.
	EncodedImage string `json:"encodedImage"`
	// Payload is the Pix copy-and-paste payload.
	Payload string `json:"payload"`
}

// PixAddressKey represents a Pix address key registered in the Asaas account.
// Formatting, logging, and public JSON marshaling redact the Pix key value.
type PixAddressKey struct {
	// ID is the unique Pix key identifier.
	ID string `json:"id"`
	// Key is the actual Pix key string.
	Key string `json:"key"`
	// Type is the Pix key type (EVP, CPF, CNPJ, EMAIL, PHONE).
	Type PixKeyType `json:"type"`
	// Status is the current key lifecycle status.
	Status PixKeyStatus `json:"status"`
	// DateCreated is the creation timestamp ("YYYY-MM-DD HH:MM:SS").
	DateCreated string `json:"dateCreated"`
	// CanBeDeleted reports whether the key can be removed.
	CanBeDeleted bool `json:"canBeDeleted"`
	// CannotBeDeletedReason explains why the key cannot be removed, if any.
	CannotBeDeletedReason string `json:"cannotBeDeletedReason"`
	// QRCode holds the key's QR code image and payload.
	QRCode *PixKeyQRCode `json:"qrCode"`
}

// resourceID implements [hasResourceID].
func (k *PixAddressKey) resourceID() string { return k.ID }

// String redacts the Pix key.
func (PixAddressKey) String() string { return redactedValue }

// GoString redacts the Pix key in %#v formatting.
func (PixAddressKey) GoString() string { return "asaas.PixAddressKey{" + redactedValue + "}" }

// Format redacts the Pix key for all fmt verbs.
func (PixAddressKey) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts the Pix key in slog output.
func (PixAddressKey) LogValue() slog.Value { return slog.StringValue(redactedValue) }

// PixAddressKeyCreate holds parameters for creating a Pix key
// (POST /v3/pix/addressKeys).
type PixAddressKeyCreate struct {
	// Type is the Pix key type to create (required, typically [PixKeyTypeEVP]).
	Type PixKeyType `json:"type"`
}

// PixAddressKeyListOptions configures pagination and filters for listing Pix
// keys (GET /v3/pix/addressKeys).
type PixAddressKeyListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// Status filters by a single key status.
	Status PixKeyStatus
	// StatusList filters by a comma-separated list of statuses.
	StatusList string
}

// toQuery validates pagination bounds and encodes o into URL query parameters.
func (o PixAddressKeyListOptions) toQuery() (url.Values, error) {
	q, err := o.ListOptions.toQuery()
	if err != nil {
		return nil, err
	}
	setIfNonEmpty(q, "status", string(o.Status))
	setIfNonEmpty(q, "statusList", o.StatusList)
	return q, nil
}

// PixExternalKeyBank identifies the bank of an external Pix key.
type PixExternalKeyBank struct {
	// Object is the resource type.
	Object string `json:"object"`
	// ID is the internal bank identifier.
	ID int `json:"id"`
	// Code is the COMPE bank code.
	Code string `json:"code"`
	// Name is the bank name.
	Name string `json:"name"`
}

// PixExternalKeyInstitution identifies the financial institution of an external
// Pix key.
type PixExternalKeyInstitution struct {
	// ID is the institution identifier.
	ID int `json:"id"`
	// Code is the institution code.
	Code string `json:"code"`
	// Name is the institution name.
	Name string `json:"name"`
	// Bank holds associated bank details.
	Bank *PixExternalKeyBank `json:"bank"`
}

// PixExternalKeyOwner holds owner details of a queried external Pix key.
// Formatting, logging, and public JSON marshaling redact owner identity.
type PixExternalKeyOwner struct {
	// Name is the key owner's full name.
	Name string `json:"name"`
	// CPFCNPJ is the key owner's CPF or CNPJ.
	CPFCNPJ string `json:"cpfCnpj"`
}

// String redacts owner data.
func (PixExternalKeyOwner) String() string { return redactedValue }

// GoString redacts owner data in %#v formatting.
func (PixExternalKeyOwner) GoString() string {
	return "asaas.PixExternalKeyOwner{" + redactedValue + "}"
}

// Format redacts owner data for all fmt verbs.
func (PixExternalKeyOwner) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts owner data in slog output.
func (PixExternalKeyOwner) LogValue() slog.Value { return slog.StringValue(redactedValue) }

// PixExternalKey holds DICT lookup results for an external Pix key
// (GET /v3/pix/addressKeys/external). Formatting, logging, and public JSON
// marshaling redact key and owner data.
type PixExternalKey struct {
	// Key is the queried Pix key.
	Key string `json:"key"`
	// Type is the Pix key type.
	Type PixKeyType `json:"type"`
	// ISPB is the institution ISPB code.
	ISPB string `json:"ispb"`
	// ISPBName is the institution name.
	ISPBName string `json:"ispbName"`
	// FinancialInstitution holds detailed institution metadata.
	FinancialInstitution *PixExternalKeyInstitution `json:"financialInstitution"`
	// Owner holds the key owner's name and document.
	Owner *PixExternalKeyOwner `json:"owner"`
}

// String redacts key and owner data.
func (PixExternalKey) String() string { return redactedValue }

// GoString redacts key and owner data in %#v formatting.
func (PixExternalKey) GoString() string { return "asaas.PixExternalKey{" + redactedValue + "}" }

// Format redacts key and owner data for all fmt verbs.
func (PixExternalKey) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts key and owner data in slog output.
func (PixExternalKey) LogValue() slog.Value { return slog.StringValue(redactedValue) }

// PixTokenBucket holds DICT lookup token bucket capacity and remaining tokens
// (GET /v3/pix/tokenBucket/addressKey).
type PixTokenBucket struct {
	// Capacity is the maximum token bucket capacity.
	Capacity int `json:"capacity"`
	// Remaining is the number of remaining tokens.
	Remaining int `json:"remaining"`
}

// PixStaticQRCodeCreate holds parameters for creating a static Pix QR code
// (POST /v3/pix/qrCodes/static). Formatting, logging, and public JSON
// marshaling redact the address key.
type PixStaticQRCodeCreate struct {
	// AddressKey is the Pix key receiving funds.
	AddressKey *string `json:"addressKey,omitempty"`
	// Description is the QR code description.
	Description *string `json:"description,omitempty"`
	// Value is the optional fixed amount in BRL.
	Value *Money `json:"value,omitempty"`
	// OutputFormat selects output format ("ALL", "IMAGE", "PAYLOAD").
	OutputFormat *string `json:"format,omitempty"`
	// ExpirationDate sets expiration timestamp ("YYYY-MM-DD HH:MM:SS").
	ExpirationDate *string `json:"expirationDate,omitempty"`
	// ExpirationSeconds sets expiration in seconds.
	ExpirationSeconds *int `json:"expirationSeconds,omitempty"`
	// AllowsMultiplePayments allows reuse when true.
	AllowsMultiplePayments *bool `json:"allowsMultiplePayments,omitempty"`
	// ExternalReference is the caller's external identifier.
	ExternalReference *string `json:"externalReference,omitempty"`
}

// String redacts the address key.
func (PixStaticQRCodeCreate) String() string { return redactedValue }

// GoString redacts the address key in %#v formatting.
func (PixStaticQRCodeCreate) GoString() string {
	return "asaas.PixStaticQRCodeCreate{" + redactedValue + "}"
}

// Format redacts the address key for all fmt verbs.
func (PixStaticQRCodeCreate) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts the address key in slog output.
func (PixStaticQRCodeCreate) LogValue() slog.Value { return slog.StringValue(redactedValue) }

// PixStaticQRCode represents a static Pix QR code returned by
// POST /v3/pix/qrCodes/static.
type PixStaticQRCode struct {
	// ID is the unique static QR code identifier.
	ID string `json:"id"`
	// EncodedImage is the base64-encoded PNG image.
	EncodedImage string `json:"encodedImage"`
	// Payload is the Pix copy-and-paste EMV payload.
	Payload string `json:"payload"`
	// AllowsMultiplePayments reports whether multiple payments are allowed.
	AllowsMultiplePayments bool `json:"allowsMultiplePayments"`
	// ExpirationDate is the expiration timestamp.
	ExpirationDate string `json:"expirationDate"`
	// ExternalReference is the caller's external identifier.
	ExternalReference string `json:"externalReference"`
	// Description is the QR code description.
	Description string `json:"description"`
}

// resourceID implements [hasResourceID].
func (q *PixStaticQRCode) resourceID() string { return q.ID }

// PixStaticQRCodeDeleteResult holds confirmation returned by
// DELETE /v3/pix/qrCodes/static/{id}.
type PixStaticQRCodeDeleteResult struct {
	// ID is the deleted static QR code identifier.
	ID string `json:"id"`
	// Deleted reports whether the QR code was removed.
	Deleted bool `json:"deleted"`
}

// PixQRCodeDecodeRequest holds parameters for decoding a Pix QR code payload
// (POST /v3/pix/qrCodes/decode).
type PixQRCodeDecodeRequest struct {
	// Payload is the raw Pix copy-and-paste string (required).
	Payload string `json:"payload"`
	// ChangeValue sets the optional Pix Troco change amount in BRL.
	ChangeValue *Money `json:"changeValue,omitempty"`
	// ExpectedPaymentDate sets the intended payment date (YYYY-MM-DD).
	ExpectedPaymentDate *Date `json:"expectedPaymentDate,omitempty"`
}

// PixQRCodeParty holds payer or receiver identity details on a Pix QR code.
// Formatting, logging, and public JSON marshaling redact personal documents.
type PixQRCodeParty struct {
	// Name is the party's full name.
	Name string `json:"name"`
	// CPFCNPJ is the party's CPF or CNPJ.
	CPFCNPJ string `json:"cpfCnpj"`
	// TradingName is the receiver's trading name, if any.
	TradingName string `json:"tradingName,omitempty"`
	// PersonType is FISICA or JURIDICA, if provided.
	PersonType PersonType `json:"personType,omitempty"`
	// ISPB is the receiver's ISPB code, if provided.
	ISPB string `json:"ispb,omitempty"`
	// ISPBName is the receiver's institution name, if provided.
	ISPBName string `json:"ispbName,omitempty"`
	// AccountType is the receiver's account type, if provided.
	AccountType string `json:"accountType,omitempty"`
}

// String redacts party identity.
func (PixQRCodeParty) String() string { return redactedValue }

// GoString redacts party identity in %#v formatting.
func (PixQRCodeParty) GoString() string { return "asaas.PixQRCodeParty{" + redactedValue + "}" }

// Format redacts party identity for all fmt verbs.
func (PixQRCodeParty) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts party identity in slog output.
func (PixQRCodeParty) LogValue() slog.Value { return slog.StringValue(redactedValue) }

// PixQRCodeDecodeResult holds decoded Pix QR code details returned by
// POST /v3/pix/qrCodes/decode. Formatting, logging, and public JSON marshaling
// redact Pix key and party identities.
type PixQRCodeDecodeResult struct {
	// Payload is the decoded EMV payload.
	Payload string `json:"payload"`
	// Type is the QR code type (STATIC, DYNAMIC).
	Type string `json:"type"`
	// TransactionOriginType is the transaction origin.
	TransactionOriginType string `json:"transactionOriginType"`
	// PixKey is the destination Pix key.
	PixKey string `json:"pixKey"`
	// ConciliationIdentifier is the txid.
	ConciliationIdentifier string `json:"conciliationIdentifier"`
	// DueDate is the due date (YYYY-MM-DD), when applicable.
	DueDate Date `json:"dueDate"`
	// ExpirationDate is the expiration timestamp.
	ExpirationDate string `json:"expirationDate"`
	// Finality is the cash value finality.
	Finality string `json:"finality"`
	// Value is the base amount in BRL.
	Value *Money `json:"value"`
	// ChangeValue is the change amount in BRL.
	ChangeValue *Money `json:"changeValue"`
	// Interest is accrued interest in BRL.
	Interest *Money `json:"interest"`
	// Fine is accrued fine in BRL.
	Fine *Money `json:"fine"`
	// Discount is discount amount in BRL.
	Discount *Money `json:"discount"`
	// TotalValue is the total payable amount in BRL.
	TotalValue *Money `json:"totalValue"`
	// CanBePaidWithDifferentValue reports whether value can be overridden.
	CanBePaidWithDifferentValue bool `json:"canBePaidWithDifferentValue"`
	// CanBeModifyChangeValue reports whether change value can be modified.
	CanBeModifyChangeValue bool `json:"canBeModifyChangeValue"`
	// Receiver holds destination party details.
	Receiver *PixQRCodeParty `json:"receiver"`
	// Payer holds payer details, when present.
	Payer *PixQRCodeParty `json:"payer"`
	// Description is the QR code description.
	Description string `json:"description"`
	// CanBePaid reports whether the QR code can be paid.
	CanBePaid bool `json:"canBePaid"`
	// CannotBePaidReason explains why it cannot be paid, if any.
	CannotBePaidReason string `json:"cannotBePaidReason"`
}

// String redacts Pix key and party details.
func (PixQRCodeDecodeResult) String() string { return redactedValue }

// GoString redacts Pix key and party details in %#v formatting.
func (PixQRCodeDecodeResult) GoString() string {
	return "asaas.PixQRCodeDecodeResult{" + redactedValue + "}"
}

// Format redacts Pix key and party details for all fmt verbs.
func (PixQRCodeDecodeResult) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts Pix key and party details in slog output.
func (PixQRCodeDecodeResult) LogValue() slog.Value { return slog.StringValue(redactedValue) }

// PixQRCodePayInput identifies the QR code payload to pay inside
// [PixQRCodePayRequest].
type PixQRCodePayInput struct {
	// Payload is the Pix copy-and-paste string (required).
	Payload string `json:"payload"`
	// ChangeValue sets the optional Pix Troco change amount in BRL.
	ChangeValue *Money `json:"changeValue,omitempty"`
}

// PixQRCodePayRequest holds parameters for paying a Pix QR code
// (POST /v3/pix/qrCodes/pay).
type PixQRCodePayRequest struct {
	// QRCode holds the QR code payload (required).
	QRCode PixQRCodePayInput `json:"qrCode"`
	// Value is the payment amount in BRL (required).
	Value Money `json:"value"`
	// Description is the optional payment note.
	Description *string `json:"description,omitempty"`
	// ScheduleDate schedules the payment for a future date (YYYY-MM-DD).
	ScheduleDate *Date `json:"scheduleDate,omitempty"`
}

// validate checks required fields on [PixQRCodePayRequest].
func (in PixQRCodePayRequest) validate() error {
	if strings.TrimSpace(in.QRCode.Payload) == "" {
		return errors.New("asaas: pix qrCode pay requires qrCode.payload")
	}
	if in.Value.Currency() == "" || in.Value.Minor() <= 0 {
		return errors.New("asaas: pix qrCode pay requires positive value")
	}
	return nil
}

// PixTransactionExternalAccount holds counterparty account details on a Pix
// transaction. Formatting, logging, and public JSON marshaling redact it.
type PixTransactionExternalAccount struct {
	// ISPB is the counterparty institution ISPB.
	ISPB string `json:"ispb"`
	// ISPBName is the counterparty institution name.
	ISPBName string `json:"ispbName"`
	// Name is the counterparty name.
	Name string `json:"name"`
	// CPFCNPJ is the counterparty CPF or CNPJ.
	CPFCNPJ string `json:"cpfCnpj"`
	// AddressKey is the counterparty Pix key.
	AddressKey string `json:"addressKey"`
	// AddressKeyType is the counterparty Pix key type.
	AddressKeyType PixKeyType `json:"addressKeyType"`
}

// String redacts counterparty details.
func (PixTransactionExternalAccount) String() string { return redactedValue }

// GoString redacts counterparty details in %#v formatting.
func (PixTransactionExternalAccount) GoString() string {
	return "asaas.PixTransactionExternalAccount{" + redactedValue + "}"
}

// Format redacts counterparty details for all fmt verbs.
func (PixTransactionExternalAccount) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts counterparty details in slog output.
func (PixTransactionExternalAccount) LogValue() slog.Value {
	return slog.StringValue(redactedValue)
}

// PixOriginalTransaction references the original transaction in a Pix refund.
type PixOriginalTransaction struct {
	// ID is the original transaction identifier.
	ID string `json:"id"`
	// EndToEndIdentifier is the original E2E identifier.
	EndToEndIdentifier string `json:"endToEndIdentifier"`
	// Value is the original amount in BRL.
	Value *Money `json:"value"`
	// EffectiveDate is the original effective date (YYYY-MM-DD).
	EffectiveDate Date `json:"effectiveDate"`
}

// PixTransactionQRCode holds QR code details inside a [PixTransaction].
type PixTransactionQRCode struct {
	// Payer holds payer identity details.
	Payer *PixQRCodeParty `json:"payer"`
	// ConciliationIdentifier is the txid.
	ConciliationIdentifier string `json:"conciliationIdentifier"`
	// OriginalValue is the original QR code amount in BRL.
	OriginalValue *Money `json:"originalValue"`
	// DueDate is the due date (YYYY-MM-DD).
	DueDate Date `json:"dueDate"`
	// Interest is accrued interest in BRL.
	Interest *Money `json:"interest"`
	// Fine is accrued fine in BRL.
	Fine *Money `json:"fine"`
	// Discount is discount amount in BRL.
	Discount *Money `json:"discount"`
	// ExpirationDate is the expiration timestamp.
	ExpirationDate string `json:"expirationDate"`
	// Description is the QR code description.
	Description string `json:"description"`
}

// PixTransaction represents a Pix transaction returned by the Asaas API.
// Formatting, logging, and public JSON marshaling redact addressKey and
// counterparty data.
type PixTransaction struct {
	// ID is the unique Pix transaction identifier.
	ID string `json:"id"`
	// EndToEndIdentifier is the Bacen E2E identifier.
	EndToEndIdentifier string `json:"endToEndIdentifier"`
	// Finality is the cash value finality.
	Finality string `json:"finality"`
	// Value is the transaction amount in BRL.
	Value Money `json:"value"`
	// ChangeValue is the change amount in BRL.
	ChangeValue *Money `json:"changeValue"`
	// RefundedValue is the refunded amount in BRL.
	RefundedValue *Money `json:"refundedValue"`
	// DateCreated is the creation timestamp.
	DateCreated string `json:"dateCreated"`
	// EffectiveDate is the settlement timestamp.
	EffectiveDate string `json:"effectiveDate"`
	// ScheduledDate is the scheduled execution date (YYYY-MM-DD).
	ScheduledDate Date `json:"scheduledDate"`
	// Status is the transaction status.
	Status PixTransactionStatus `json:"status"`
	// Type is the transaction direction/type.
	Type PixTransactionType `json:"type"`
	// OriginType is the origin channel.
	OriginType string `json:"originType"`
	// ConciliationIdentifier is the txid.
	ConciliationIdentifier string `json:"conciliationIdentifier"`
	// Description is the transaction description.
	Description string `json:"description"`
	// TransactionReceiptURL is the receipt URL.
	TransactionReceiptURL string `json:"transactionReceiptUrl"`
	// ChargedFeeValue is the fee charged in BRL.
	ChargedFeeValue *Money `json:"chargedFeeValue"`
	// CanBeRefunded reports whether the transaction can be refunded.
	CanBeRefunded bool `json:"canBeRefunded"`
	// RefundDisabledReason explains why refund is disabled.
	RefundDisabledReason string `json:"refundDisabledReason"`
	// RefusalReason explains why the transaction was refused.
	RefusalReason string `json:"refusalReason"`
	// CanBeCanceled reports whether a scheduled transaction can be canceled.
	CanBeCanceled bool `json:"canBeCanceled"`
	// OriginalTransaction references the original transaction for refunds.
	OriginalTransaction *PixOriginalTransaction `json:"originalTransaction"`
	// ExternalAccount holds counterparty account details.
	ExternalAccount *PixTransactionExternalAccount `json:"externalAccount"`
	// QRCode holds QR code details, if paid via QR code.
	QRCode *PixTransactionQRCode `json:"qrCode"`
	// Payment is the associated Asaas payment ID, if any.
	Payment string `json:"payment"`
	// AddressKey is the Pix key used.
	AddressKey string `json:"addressKey"`
	// AddressKeyType is the Pix key type.
	AddressKeyType PixKeyType `json:"addressKeyType"`
	// TransferID is the associated transfer ID, if any.
	TransferID string `json:"transferId"`
	// ExternalReference is the caller's external identifier.
	ExternalReference string `json:"externalReference"`
	// POSTerminal reports whether originated from a POS terminal.
	POSTerminal bool `json:"posTerminal"`
}

// resourceID implements [hasResourceID].
func (t *PixTransaction) resourceID() string { return t.ID }

// String redacts Pix key and counterparty details.
func (PixTransaction) String() string { return redactedValue }

// GoString redacts Pix key and counterparty details in %#v formatting.
func (PixTransaction) GoString() string { return "asaas.PixTransaction{" + redactedValue + "}" }

// Format redacts Pix key and counterparty details for all fmt verbs.
func (PixTransaction) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts Pix key and counterparty details in slog output.
func (PixTransaction) LogValue() slog.Value { return slog.StringValue(redactedValue) }

// PixTransactionListOptions configures pagination and filters for listing Pix
// transactions (GET /v3/pix/transactions).
type PixTransactionListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// Status filters by transaction status.
	Status PixTransactionStatus
	// Type filters by transaction type.
	Type PixTransactionType
	// EndToEndIdentifier filters by Bacen E2E identifier.
	EndToEndIdentifier string
}

// toQuery validates pagination bounds and encodes o into URL query parameters.
func (o PixTransactionListOptions) toQuery() (url.Values, error) {
	q, err := o.ListOptions.toQuery()
	if err != nil {
		return nil, err
	}
	setIfNonEmpty(q, "status", string(o.Status))
	setIfNonEmpty(q, "type", string(o.Type))
	setIfNonEmpty(q, "endToEndIdentifier", o.EndToEndIdentifier)
	return q, nil
}

// PixAutomaticImmediateQRCodeRequest configures the initial QR code inside
// [PixAutomaticAuthorizationCreate]. Formatting, logging, and public JSON
// marshaling redact the Pix key.
type PixAutomaticImmediateQRCodeRequest struct {
	// ExpirationSeconds sets the QR code TTL in seconds (required).
	ExpirationSeconds int `json:"expirationSeconds"`
	// OriginalValue is the initial charge amount in BRL (required).
	OriginalValue Money `json:"originalValue"`
	// Description is the optional description.
	Description *string `json:"description,omitempty"`
	// PixKey is the receiving Pix key.
	PixKey *string `json:"pixKey,omitempty"`
}

// String redacts the Pix key.
func (PixAutomaticImmediateQRCodeRequest) String() string { return redactedValue }

// GoString redacts the Pix key in %#v formatting.
func (PixAutomaticImmediateQRCodeRequest) GoString() string {
	return "asaas.PixAutomaticImmediateQRCodeRequest{" + redactedValue + "}"
}

// Format redacts the Pix key for all fmt verbs.
func (PixAutomaticImmediateQRCodeRequest) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts the Pix key in slog output.
func (PixAutomaticImmediateQRCodeRequest) LogValue() slog.Value {
	return slog.StringValue(redactedValue)
}

// PixAutomaticImmediateQRCodeResponse holds metadata about the immediate QR
// code returned on a [PixAutomaticAuthorization].
type PixAutomaticImmediateQRCodeResponse struct {
	// ConciliationIdentifier is the txid.
	ConciliationIdentifier string `json:"conciliationIdentifier"`
	// ExpirationDate is the expiration timestamp.
	ExpirationDate string `json:"expirationDate"`
}

// PixAutomaticAuthorization represents a Pix Automático authorization.
type PixAutomaticAuthorization struct {
	// ID is the unique authorization identifier.
	ID string `json:"id"`
	// EndToEndIdentifier is the Bacen E2E identifier.
	EndToEndIdentifier string `json:"endToEndIdentifier"`
	// Status is the authorization status.
	Status string `json:"status"`
	// CustomerID is the customer identifier.
	CustomerID string `json:"customerId"`
	// SubscriptionID is the linked subscription identifier, if any.
	SubscriptionID string `json:"subscriptionId"`
	// ContractID is the contract identifier.
	ContractID string `json:"contractId"`
	// Frequency is the recurrence frequency.
	Frequency string `json:"frequency"`
	// OriginType is the authorization origin.
	OriginType string `json:"originType"`
	// PaymentCreationMode is the payment creation mode.
	PaymentCreationMode string `json:"paymentCreationMode"`
	// RetryPolicy is the retry policy.
	RetryPolicy string `json:"retryPolicy"`
	// StartDate is the start date (YYYY-MM-DD).
	StartDate Date `json:"startDate"`
	// FinishDate is the optional finish date (YYYY-MM-DD).
	FinishDate Date `json:"finishDate"`
	// Value is the recurring amount in BRL.
	Value *Money `json:"value"`
	// MinLimitValue is the minimum limit amount in BRL.
	MinLimitValue *Money `json:"minLimitValue"`
	// Description is the authorization description.
	Description string `json:"description"`
	// CancellationDate is the cancellation date (YYYY-MM-DD).
	CancellationDate Date `json:"cancellationDate"`
	// CancellationReason explains why it was canceled.
	CancellationReason string `json:"cancellationReason"`
	// Payload is the QR code payload.
	Payload string `json:"payload"`
	// EncodedImage is the base64-encoded QR code PNG.
	EncodedImage string `json:"encodedImage"`
	// ImmediateQRCode holds immediate QR code metadata.
	ImmediateQRCode *PixAutomaticImmediateQRCodeResponse `json:"immediateQrCode"`
}

// resourceID implements [hasResourceID].
func (a *PixAutomaticAuthorization) resourceID() string { return a.ID }

// PixAutomaticAuthorizationCreate holds parameters for creating a Pix
// Automático authorization (POST /v3/pix/automatic/authorizations). Formatting,
// logging, and public JSON marshaling redact embedded Pix keys.
type PixAutomaticAuthorizationCreate struct {
	// Frequency is the billing frequency (required).
	Frequency string `json:"frequency"`
	// ContractID is the contract identifier (required).
	ContractID string `json:"contractId"`
	// StartDate is the start date (YYYY-MM-DD) (required).
	StartDate Date `json:"startDate"`
	// FinishDate is the optional finish date (YYYY-MM-DD).
	FinishDate *Date `json:"finishDate,omitempty"`
	// Value is the fixed recurring value in BRL.
	Value *Money `json:"value,omitempty"`
	// Description is the authorization description.
	Description *string `json:"description,omitempty"`
	// CustomerID is the Asaas customer identifier (required).
	CustomerID string `json:"customerId"`
	// ImmediateQRCode configures the initial payment QR code (required).
	ImmediateQRCode PixAutomaticImmediateQRCodeRequest `json:"immediateQrCode"`
	// MinLimitValue sets the minimum limit value in BRL.
	MinLimitValue *Money `json:"minLimitValue,omitempty"`
	// PaymentCreationMode configures payment creation behavior.
	PaymentCreationMode *string `json:"paymentCreationMode,omitempty"`
	// RetryPolicy configures retry behavior.
	RetryPolicy *string `json:"retryPolicy,omitempty"`
}

// String redacts embedded Pix keys.
func (PixAutomaticAuthorizationCreate) String() string { return redactedValue }

// GoString redacts embedded Pix keys in %#v formatting.
func (PixAutomaticAuthorizationCreate) GoString() string {
	return "asaas.PixAutomaticAuthorizationCreate{" + redactedValue + "}"
}

// Format redacts embedded Pix keys for all fmt verbs.
func (PixAutomaticAuthorizationCreate) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts embedded Pix keys in slog output.
func (PixAutomaticAuthorizationCreate) LogValue() slog.Value {
	return slog.StringValue(redactedValue)
}

// PixAutomaticAuthorizationListOptions configures pagination and filters for
// GET /v3/pix/automatic/authorizations.
type PixAutomaticAuthorizationListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// Status filters by authorization status.
	Status string
	// CustomerID filters by customer identifier.
	CustomerID string
	// SubscriptionID filters by subscription identifier.
	SubscriptionID string
}

// toQuery validates pagination bounds and encodes o into URL query parameters.
func (o PixAutomaticAuthorizationListOptions) toQuery() (url.Values, error) {
	q, err := o.ListOptions.toQuery()
	if err != nil {
		return nil, err
	}
	setIfNonEmpty(q, "status", o.Status)
	setIfNonEmpty(q, "customerId", o.CustomerID)
	setIfNonEmpty(q, "subscriptionId", o.SubscriptionID)
	return q, nil
}

// PixAutomaticInstructionAuth summarizes the parent authorization on a payment
// instruction.
type PixAutomaticInstructionAuth struct {
	// ID is the authorization identifier.
	ID string `json:"id"`
	// CustomerID is the customer identifier.
	CustomerID string `json:"customerId"`
	// EndToEndIdentifier is the E2E identifier.
	EndToEndIdentifier string `json:"endToEndIdentifier"`
}

// PixAutomaticPaymentInstruction represents a Pix Automático payment
// instruction.
type PixAutomaticPaymentInstruction struct {
	// ID is the unique instruction identifier.
	ID string `json:"id"`
	// EndToEndIdentifier is the Bacen E2E identifier.
	EndToEndIdentifier string `json:"endToEndIdentifier"`
	// DueDate is the due date (YYYY-MM-DD).
	DueDate Date `json:"dueDate"`
	// Status is the instruction status.
	Status string `json:"status"`
	// Purpose is the instruction purpose.
	Purpose string `json:"purpose"`
	// PaymentID is the linked payment identifier.
	PaymentID string `json:"paymentId"`
	// RefusalReason explains why the instruction was refused.
	RefusalReason string `json:"refusalReason"`
	// RetryAttempt is the retry counter.
	RetryAttempt *int `json:"retryAttempt"`
	// Authorization summarizes the parent authorization.
	Authorization *PixAutomaticInstructionAuth `json:"authorization"`
}

// resourceID implements [hasResourceID].
func (i *PixAutomaticPaymentInstruction) resourceID() string { return i.ID }

// PixAutomaticInstructionListOptions configures filters for
// GET /v3/pix/automatic/paymentInstructions.
type PixAutomaticInstructionListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// AuthorizationID filters by authorization identifier.
	AuthorizationID string
	// CustomerID filters by customer identifier.
	CustomerID string
	// PaymentID filters by payment identifier.
	PaymentID string
	// Status filters by instruction status.
	Status string
}

// toQuery validates pagination bounds and encodes o into URL query parameters.
func (o PixAutomaticInstructionListOptions) toQuery() (url.Values, error) {
	q, err := o.ListOptions.toQuery()
	if err != nil {
		return nil, err
	}
	setIfNonEmpty(q, "authorizationId", o.AuthorizationID)
	setIfNonEmpty(q, "customerId", o.CustomerID)
	setIfNonEmpty(q, "paymentId", o.PaymentID)
	setIfNonEmpty(q, "status", o.Status)
	return q, nil
}

// PixAutomaticInstructionRetryRequest schedules a retry for a Pix Automático
// payment instruction (POST /v3/pix/automatic/paymentInstructions/{id}/retries).
type PixAutomaticInstructionRetryRequest struct {
	// DueDate is the new retry due date (YYYY-MM-DD) (required).
	DueDate Date `json:"dueDate"`
}

// PixRecurringExternalAccount holds counterparty details on a recurring Pix
// transaction. Formatting, logging, and public JSON marshaling redact it.
type PixRecurringExternalAccount struct {
	// Name is the counterparty name.
	Name string `json:"name"`
	// CPFCNPJ is the counterparty CPF or CNPJ.
	CPFCNPJ string `json:"cpfCnpj"`
	// PixKey is the counterparty Pix key.
	PixKey string `json:"pixKey"`
	// FinancialInstitutionName is the institution name.
	FinancialInstitutionName string `json:"financialInstitutionName"`
}

// String redacts counterparty details.
func (PixRecurringExternalAccount) String() string { return redactedValue }

// GoString redacts counterparty details in %#v formatting.
func (PixRecurringExternalAccount) GoString() string {
	return "asaas.PixRecurringExternalAccount{" + redactedValue + "}"
}

// Format redacts counterparty details for all fmt verbs.
func (PixRecurringExternalAccount) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts counterparty details in slog output.
func (PixRecurringExternalAccount) LogValue() slog.Value {
	return slog.StringValue(redactedValue)
}

// PixRecurringTransaction represents a scheduled recurring Pix series.
type PixRecurringTransaction struct {
	// ID is the unique recurrence identifier.
	ID string `json:"id"`
	// Status is the recurrence status.
	Status string `json:"status"`
	// Origin is the recurrence origin.
	Origin string `json:"origin"`
	// Value is the per-occurrence amount in BRL.
	Value Money `json:"value"`
	// Quantity is the total number of occurrences.
	Quantity int `json:"quantity"`
	// StartDate is the first scheduled date (YYYY-MM-DD).
	StartDate Date `json:"startDate"`
	// FinishDate is the last scheduled date (YYYY-MM-DD).
	FinishDate Date `json:"finishDate"`
	// CanBeCancelled reports whether the recurrence can be canceled.
	CanBeCancelled bool `json:"canBeCancelled"`
	// Frequency is the recurrence frequency.
	Frequency string `json:"frequency"`
	// ExternalAccount holds counterparty details.
	ExternalAccount *PixRecurringExternalAccount `json:"externalAccount"`
}

// resourceID implements [hasResourceID].
func (r *PixRecurringTransaction) resourceID() string { return r.ID }

// PixRecurringTransactionItem represents a single occurrence inside a
// [PixRecurringTransaction].
type PixRecurringTransactionItem struct {
	// ID is the unique item identifier.
	ID string `json:"id"`
	// Status is the item status.
	Status string `json:"status"`
	// ScheduledDate is the scheduled execution date (YYYY-MM-DD).
	ScheduledDate Date `json:"scheduledDate"`
	// Value is the occurrence amount in BRL.
	Value Money `json:"value"`
	// RecurrenceNumber is the 1-based occurrence index.
	RecurrenceNumber int `json:"recurrenceNumber"`
	// Quantity is the total number of occurrences in the series.
	Quantity int `json:"quantity"`
	// RefusalReasonDescription explains why the item was refused, if any.
	RefusalReasonDescription string `json:"refusalReasonDescription"`
	// CanBeCancelled reports whether this occurrence can be canceled.
	CanBeCancelled bool `json:"canBeCancelled"`
	// ExternalAccount holds counterparty details.
	ExternalAccount *PixRecurringExternalAccount `json:"externalAccount"`
}

// resourceID implements [hasResourceID].
func (i *PixRecurringTransactionItem) resourceID() string { return i.ID }

// PixRecurringListOptions configures pagination and filters for
// GET /v3/pix/transactions/recurrings.
type PixRecurringListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// Status filters by recurrence status.
	Status string
	// Value filters by exact BRL value.
	Value *Money
	// SearchText filters by free-text search.
	SearchText string
}

// toQuery validates pagination bounds and encodes o into URL query parameters.
func (o PixRecurringListOptions) toQuery() (url.Values, error) {
	q, err := o.ListOptions.toQuery()
	if err != nil {
		return nil, err
	}
	setIfNonEmpty(q, "status", o.Status)
	if o.Value != nil && o.Value.Currency() != "" {
		q.Set("value", o.Value.String())
	}
	setIfNonEmpty(q, "searchText", o.SearchText)
	return q, nil
}

// PixService provides operations for Pix keys, static QR codes, Pix
// transactions, Pix Automático ([PixService.Automatic]), and Pix Recorrente
// ([PixService.Recurring]). It is safe for concurrent use.
type PixService struct {
	// Automatic provides Pix Automático authorization and instruction operations.
	Automatic *PixAutomaticService
	// Recurring provides Pix Recorrente operations.
	Recurring *PixRecurringService

	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}

// ListKeys retrieves Pix address keys (GET /v3/pix/addressKeys).
func (s *PixService) ListKeys(ctx context.Context, opts PixAddressKeyListOptions) (Page[PixAddressKey], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[PixAddressKey]{}, nil, err
	}
	var out Page[PixAddressKey]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"pix", "addressKeys"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[PixAddressKey]{}, resp, err
	}
	return out, resp, nil
}

// CreateKey registers a new Pix address key (POST /v3/pix/addressKeys). It is
// never retried automatically.
func (s *PixService) CreateKey(ctx context.Context, in PixAddressKeyCreate) (PixAddressKey, *Response, error) {
	if strings.TrimSpace(string(in.Type)) == "" {
		return PixAddressKey{}, nil, errors.New("asaas: pix key create requires type")
	}
	var out PixAddressKey
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"pix", "addressKeys"},
		body:         in,
	}, &out)
	if err != nil {
		return PixAddressKey{}, resp, err
	}
	return out, resp, nil
}

// GetKey retrieves a single Pix address key by id
// (GET /v3/pix/addressKeys/{id}).
func (s *PixService) GetKey(ctx context.Context, id string) (PixAddressKey, *Response, error) {
	var out PixAddressKey
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"pix", "addressKeys", id},
	}, &out)
	if err != nil {
		return PixAddressKey{}, resp, err
	}
	return out, resp, nil
}

// DeleteKey removes a Pix address key by id (DELETE /v3/pix/addressKeys/{id}).
// It is never retried automatically.
func (s *PixService) DeleteKey(ctx context.Context, id string) (PixAddressKey, *Response, error) {
	var out PixAddressKey
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"pix", "addressKeys", id},
	}, &out)
	if err != nil {
		return PixAddressKey{}, resp, err
	}
	return out, resp, nil
}

// LookupExternalKey queries an external Pix key in DICT
// (GET /v3/pix/addressKeys/external).
func (s *PixService) LookupExternalKey(ctx context.Context, keyType PixKeyType, key string) (PixExternalKey, *Response, error) {
	if strings.TrimSpace(string(keyType)) == "" || strings.TrimSpace(key) == "" {
		return PixExternalKey{}, nil, errors.New("asaas: lookup external pix key requires type and key")
	}
	q := url.Values{
		"type": []string{string(keyType)},
		"key":  []string{key},
	}
	var out PixExternalKey
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"pix", "addressKeys", "external"},
		query:        q,
	}, &out)
	if err != nil {
		return PixExternalKey{}, resp, err
	}
	return out, resp, nil
}

// TokenBucket retrieves DICT lookup token bucket availability
// (GET /v3/pix/tokenBucket/addressKey).
func (s *PixService) TokenBucket(ctx context.Context) (PixTokenBucket, *Response, error) {
	var out PixTokenBucket
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"pix", "tokenBucket", "addressKey"},
	}, &out)
	if err != nil {
		return PixTokenBucket{}, resp, err
	}
	return out, resp, nil
}

// CreateStaticQRCode creates a static Pix QR code
// (POST /v3/pix/qrCodes/static). It is never retried automatically.
func (s *PixService) CreateStaticQRCode(ctx context.Context, in PixStaticQRCodeCreate) (PixStaticQRCode, *Response, error) {
	var out PixStaticQRCode
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"pix", "qrCodes", "static"},
		body:         in,
	}, &out)
	if err != nil {
		return PixStaticQRCode{}, resp, err
	}
	return out, resp, nil
}

// DeleteStaticQRCode removes a static Pix QR code
// (DELETE /v3/pix/qrCodes/static/{id}). It is never retried automatically.
func (s *PixService) DeleteStaticQRCode(ctx context.Context, id string) (PixStaticQRCodeDeleteResult, *Response, error) {
	var out PixStaticQRCodeDeleteResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"pix", "qrCodes", "static", id},
	}, &out)
	if err != nil {
		return PixStaticQRCodeDeleteResult{}, resp, err
	}
	return out, resp, nil
}

// DecodeQRCode decodes a Pix QR code payload before paying
// (POST /v3/pix/qrCodes/decode). It is never retried automatically.
func (s *PixService) DecodeQRCode(ctx context.Context, in PixQRCodeDecodeRequest) (PixQRCodeDecodeResult, *Response, error) {
	if strings.TrimSpace(in.Payload) == "" {
		return PixQRCodeDecodeResult{}, nil, errors.New("asaas: pix qrCode decode requires payload")
	}
	var out PixQRCodeDecodeResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"pix", "qrCodes", "decode"},
		body:         in,
	}, &out)
	if err != nil {
		return PixQRCodeDecodeResult{}, resp, err
	}
	return out, resp, nil
}

// PayQRCode pays a Pix QR code (POST /v3/pix/qrCodes/pay). Because this
// operation moves money, it is never retried automatically on 5xx or dropped
// connections.
func (s *PixService) PayQRCode(ctx context.Context, in PixQRCodePayRequest) (PixTransaction, *Response, error) {
	if err := in.validate(); err != nil {
		return PixTransaction{}, nil, err
	}
	var out PixTransaction
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"pix", "qrCodes", "pay"},
		body:         in,
	}, &out)
	if err != nil {
		return PixTransaction{}, resp, err
	}
	return out, resp, nil
}

// ListTransactions retrieves a [Page] of [PixTransaction] resources
// (GET /v3/pix/transactions).
func (s *PixService) ListTransactions(ctx context.Context, opts PixTransactionListOptions) (Page[PixTransaction], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[PixTransaction]{}, nil, err
	}
	var out Page[PixTransaction]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"pix", "transactions"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[PixTransaction]{}, resp, err
	}
	return out, resp, nil
}

// AllTransactions returns a lazy [iter.Seq2] iterator over all Pix
// transactions matching opts.
func (s *PixService) AllTransactions(ctx context.Context, opts PixTransactionListOptions) iter.Seq2[PixTransaction, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, pageOpts ListOptions) (Page[PixTransaction], error) {
		cur := opts
		cur.ListOptions = pageOpts
		page, _, err := s.ListTransactions(ctx, cur)
		return page, err
	})
}

// GetTransaction retrieves a single Pix transaction by id
// (GET /v3/pix/transactions/{id}).
func (s *PixService) GetTransaction(ctx context.Context, id string) (PixTransaction, *Response, error) {
	var out PixTransaction
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"pix", "transactions", id},
	}, &out)
	if err != nil {
		return PixTransaction{}, resp, err
	}
	return out, resp, nil
}

// CancelTransaction cancels a scheduled Pix transaction
// (POST /v3/pix/transactions/{id}/cancel). It is never retried automatically.
func (s *PixService) CancelTransaction(ctx context.Context, id string) (PixTransaction, *Response, error) {
	var out PixTransaction
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"pix", "transactions", id, "cancel"},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return PixTransaction{}, resp, err
	}
	return out, resp, nil
}

// PixAutomaticService provides Pix Automático authorization and payment
// instruction operations (/v3/pix/automatic). It is safe for concurrent use.
type PixAutomaticService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}

// ListAuthorizations retrieves a [Page] of Pix Automático authorizations
// (GET /v3/pix/automatic/authorizations).
func (s *PixAutomaticService) ListAuthorizations(ctx context.Context, opts PixAutomaticAuthorizationListOptions) (Page[PixAutomaticAuthorization], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[PixAutomaticAuthorization]{}, nil, err
	}
	var out Page[PixAutomaticAuthorization]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"pix", "automatic", "authorizations"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[PixAutomaticAuthorization]{}, resp, err
	}
	return out, resp, nil
}

// AllAuthorizations returns a lazy [iter.Seq2] iterator over all Pix Automático
// authorizations matching opts.
func (s *PixAutomaticService) AllAuthorizations(ctx context.Context, opts PixAutomaticAuthorizationListOptions) iter.Seq2[PixAutomaticAuthorization, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, pageOpts ListOptions) (Page[PixAutomaticAuthorization], error) {
		cur := opts
		cur.ListOptions = pageOpts
		page, _, err := s.ListAuthorizations(ctx, cur)
		return page, err
	})
}

// CreateAuthorization creates a Pix Automático authorization
// (POST /v3/pix/automatic/authorizations). It is never retried automatically.
func (s *PixAutomaticService) CreateAuthorization(ctx context.Context, in PixAutomaticAuthorizationCreate) (PixAutomaticAuthorization, *Response, error) {
	var out PixAutomaticAuthorization
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"pix", "automatic", "authorizations"},
		body:         in,
	}, &out)
	if err != nil {
		return PixAutomaticAuthorization{}, resp, err
	}
	return out, resp, nil
}

// GetAuthorization retrieves a single Pix Automático authorization
// (GET /v3/pix/automatic/authorizations/{id}).
func (s *PixAutomaticService) GetAuthorization(ctx context.Context, id string) (PixAutomaticAuthorization, *Response, error) {
	var out PixAutomaticAuthorization
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"pix", "automatic", "authorizations", id},
	}, &out)
	if err != nil {
		return PixAutomaticAuthorization{}, resp, err
	}
	return out, resp, nil
}

// CancelAuthorization cancels a Pix Automático authorization
// (DELETE /v3/pix/automatic/authorizations/{id}). It is never retried
// automatically.
func (s *PixAutomaticService) CancelAuthorization(ctx context.Context, id string) (PixAutomaticAuthorization, *Response, error) {
	var out PixAutomaticAuthorization
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"pix", "automatic", "authorizations", id},
	}, &out)
	if err != nil {
		return PixAutomaticAuthorization{}, resp, err
	}
	return out, resp, nil
}

// ListPaymentInstructions retrieves Pix Automático payment instructions
// (GET /v3/pix/automatic/paymentInstructions).
func (s *PixAutomaticService) ListPaymentInstructions(ctx context.Context, opts PixAutomaticInstructionListOptions) (Page[PixAutomaticPaymentInstruction], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[PixAutomaticPaymentInstruction]{}, nil, err
	}
	var out Page[PixAutomaticPaymentInstruction]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"pix", "automatic", "paymentInstructions"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[PixAutomaticPaymentInstruction]{}, resp, err
	}
	return out, resp, nil
}

// AllPaymentInstructions returns a lazy [iter.Seq2] iterator over all Pix
// Automático payment instructions matching opts.
func (s *PixAutomaticService) AllPaymentInstructions(ctx context.Context, opts PixAutomaticInstructionListOptions) iter.Seq2[PixAutomaticPaymentInstruction, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, pageOpts ListOptions) (Page[PixAutomaticPaymentInstruction], error) {
		cur := opts
		cur.ListOptions = pageOpts
		page, _, err := s.ListPaymentInstructions(ctx, cur)
		return page, err
	})
}

// GetPaymentInstruction retrieves a single Pix Automático payment instruction
// (GET /v3/pix/automatic/paymentInstructions/{id}).
func (s *PixAutomaticService) GetPaymentInstruction(ctx context.Context, id string) (PixAutomaticPaymentInstruction, *Response, error) {
	var out PixAutomaticPaymentInstruction
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"pix", "automatic", "paymentInstructions", id},
	}, &out)
	if err != nil {
		return PixAutomaticPaymentInstruction{}, resp, err
	}
	return out, resp, nil
}

// RetryPaymentInstruction schedules a retry for a Pix Automático payment
// instruction (POST /v3/pix/automatic/paymentInstructions/{id}/retries). It is
// never retried automatically.
func (s *PixAutomaticService) RetryPaymentInstruction(ctx context.Context, id string, in PixAutomaticInstructionRetryRequest) (*Response, error) {
	if !in.DueDate.IsValid() {
		return nil, errors.New("asaas: pix automatic retry requires valid dueDate")
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"pix", "automatic", "paymentInstructions", id, "retries"},
		body:         in,
	}, nil)
}

// PixRecurringService provides Pix Recorrente operations
// (/v3/pix/transactions/recurrings). It is safe for concurrent use.
type PixRecurringService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}

// List retrieves a [Page] of recurring Pix transactions
// (GET /v3/pix/transactions/recurrings).
func (s *PixRecurringService) List(ctx context.Context, opts PixRecurringListOptions) (Page[PixRecurringTransaction], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[PixRecurringTransaction]{}, nil, err
	}
	var out Page[PixRecurringTransaction]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"pix", "transactions", "recurrings"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[PixRecurringTransaction]{}, resp, err
	}
	return out, resp, nil
}

// All returns a lazy [iter.Seq2] iterator over all recurring Pix transactions.
func (s *PixRecurringService) All(ctx context.Context, opts PixRecurringListOptions) iter.Seq2[PixRecurringTransaction, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, pageOpts ListOptions) (Page[PixRecurringTransaction], error) {
		cur := opts
		cur.ListOptions = pageOpts
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// Get retrieves a single recurring Pix transaction
// (GET /v3/pix/transactions/recurrings/{id}).
func (s *PixRecurringService) Get(ctx context.Context, id string) (PixRecurringTransaction, *Response, error) {
	var out PixRecurringTransaction
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"pix", "transactions", "recurrings", id},
	}, &out)
	if err != nil {
		return PixRecurringTransaction{}, resp, err
	}
	return out, resp, nil
}

// Cancel cancels a recurring Pix transaction
// (POST /v3/pix/transactions/recurrings/{id}/cancel). It is never retried
// automatically.
func (s *PixRecurringService) Cancel(ctx context.Context, id string) (PixRecurringTransaction, *Response, error) {
	var out PixRecurringTransaction
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"pix", "transactions", "recurrings", id, "cancel"},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return PixRecurringTransaction{}, resp, err
	}
	return out, resp, nil
}

// ListItems retrieves occurrences belonging to recurring Pix transaction id
// (GET /v3/pix/transactions/recurrings/{id}/items).
func (s *PixRecurringService) ListItems(ctx context.Context, id string, opts ListOptions) (Page[PixRecurringTransactionItem], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[PixRecurringTransactionItem]{}, nil, err
	}
	var out Page[PixRecurringTransactionItem]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"pix", "transactions", "recurrings", id, "items"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[PixRecurringTransactionItem]{}, resp, err
	}
	return out, resp, nil
}

// CancelItem cancels a single scheduled occurrence of a recurring Pix
// transaction (POST /v3/pix/transactions/recurrings/items/{id}/cancel). It is
// never retried automatically.
func (s *PixRecurringService) CancelItem(ctx context.Context, itemID string) (PixRecurringTransactionItem, *Response, error) {
	var out PixRecurringTransactionItem
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"pix", "transactions", "recurrings", "items", itemID, "cancel"},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return PixRecurringTransactionItem{}, resp, err
	}
	return out, resp, nil
}
