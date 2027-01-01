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

// TransferType identifies the rail used for a bank or Pix transfer.
type TransferType string

// Known [TransferType] values accepted and returned by the Asaas API.
const (
	// TransferTypePix transfers via Pix.
	TransferTypePix TransferType = "PIX"
	// TransferTypeTED transfers via TED.
	TransferTypeTED TransferType = "TED"
	// TransferTypeInternal transfers between Asaas accounts.
	TransferTypeInternal TransferType = "INTERNAL"
)

// TransferStatus identifies the lifecycle state of a transfer.
type TransferStatus string

// Known [TransferStatus] values returned by the Asaas API.
const (
	// TransferStatusPending indicates a transfer awaiting processing.
	TransferStatusPending TransferStatus = "PENDING"
	// TransferStatusBankProcessing indicates a transfer sent to the bank.
	TransferStatusBankProcessing TransferStatus = "BANK_PROCESSING"
	// TransferStatusDone indicates a completed transfer.
	TransferStatusDone TransferStatus = "DONE"
	// TransferStatusCancelled indicates a canceled transfer.
	TransferStatusCancelled TransferStatus = "CANCELLED"
	// TransferStatusFailed indicates a failed transfer.
	TransferStatusFailed TransferStatus = "FAILED"
)

// BankAccountType identifies checking vs savings bank accounts.
type BankAccountType string

// Known [BankAccountType] values accepted by the Asaas API.
const (
	// BankAccountTypeChecking represents a checking account (conta corrente).
	BankAccountTypeChecking BankAccountType = "CONTA_CORRENTE"
	// BankAccountTypeSavings represents a savings account (conta poupança).
	BankAccountTypeSavings BankAccountType = "CONTA_POUPANCA"
)

// TransferBank identifies a destination financial institution on responses.
type TransferBank struct {
	// Code is the COMPE bank code (e.g. "001").
	Code string `json:"code"`
	// Name is the bank name, when returned.
	Name string `json:"name,omitempty"`
	// ISPB is the institution ISPB code, when returned.
	ISPB string `json:"ispb,omitempty"`
}

// TransferBankInput identifies a destination bank on transfer creation
// requests (only the COMPE bank code is accepted on write).
type TransferBankInput struct {
	// Code is the COMPE bank code (e.g. "001").
	Code string `json:"code"`
}

// TransferBankAccount holds destination bank account or Pix key details on a
// transfer response. Formatting and logging redact account numbers, documents,
// and Pix keys.
type TransferBankAccount struct {
	// Bank holds bank identification details.
	Bank *TransferBank `json:"bank"`
	// AccountName is the saved account nickname.
	AccountName string `json:"accountName"`
	// OwnerName is the account holder name.
	OwnerName string `json:"ownerName"`
	// CPFCNPJ is the account holder CPF or CNPJ.
	CPFCNPJ string `json:"cpfCnpj"`
	// Agency is the bank branch number.
	Agency string `json:"agency"`
	// AgencyDigit is the optional branch check digit.
	AgencyDigit string `json:"agencyDigit"`
	// Account is the bank account number.
	Account string `json:"account"`
	// AccountDigit is the account check digit.
	AccountDigit string `json:"accountDigit"`
	// PixAddressKey is the destination Pix key, when applicable.
	PixAddressKey string `json:"pixAddressKey"`
}

// String redacts bank account and owner details.
func (TransferBankAccount) String() string { return redactedValue }

// GoString redacts bank account and owner details in %#v formatting.
func (TransferBankAccount) GoString() string {
	return "asaas.TransferBankAccount{" + redactedValue + "}"
}

// Format redacts bank account and owner details for all fmt verbs.
func (TransferBankAccount) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts bank account and owner details in slog output.
func (TransferBankAccount) LogValue() slog.Value { return slog.StringValue(redactedValue) }

// TransferInternalAccount holds destination Asaas account details on an
// internal transfer response. Formatting and logging redact account and
// document fields.
type TransferInternalAccount struct {
	// Name is the recipient name.
	Name string `json:"name"`
	// CPFCNPJ is the recipient CPF or CNPJ.
	CPFCNPJ string `json:"cpfCnpj"`
	// Agency is the Asaas agency number.
	Agency string `json:"agency"`
	// Account is the Asaas account number.
	Account string `json:"account"`
	// AccountDigit is the account check digit.
	AccountDigit string `json:"accountDigit"`
}

// String redacts recipient account details.
func (TransferInternalAccount) String() string { return redactedValue }

// GoString redacts recipient account details in %#v formatting.
func (TransferInternalAccount) GoString() string {
	return "asaas.TransferInternalAccount{" + redactedValue + "}"
}

// Format redacts recipient account details for all fmt verbs.
func (TransferInternalAccount) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts recipient account details in slog output.
func (TransferInternalAccount) LogValue() slog.Value { return slog.StringValue(redactedValue) }

// Transfer represents an Asaas bank, Pix, or internal transfer.
type Transfer struct {
	// Object is the Asaas resource type ("transfer").
	Object string `json:"object"`
	// ID is the unique transfer identifier.
	ID string `json:"id"`
	// Type is the transfer category ("BANK_ACCOUNT", "ASAAS_ACCOUNT").
	Type string `json:"type"`
	// DateCreated is the creation date (YYYY-MM-DD).
	DateCreated Date `json:"dateCreated"`
	// Value is the transfer amount in BRL.
	Value Money `json:"value"`
	// NetValue is the net transferred amount in BRL.
	NetValue *Money `json:"netValue"`
	// Status is the current transfer status.
	Status TransferStatus `json:"status"`
	// TransferFee is the transfer fee in BRL.
	TransferFee *Money `json:"transferFee"`
	// EffectiveDate is the settlement date (YYYY-MM-DD).
	EffectiveDate Date `json:"effectiveDate"`
	// ScheduleDate is the scheduled execution date (YYYY-MM-DD).
	ScheduleDate Date `json:"scheduleDate"`
	// EndToEndIdentifier is the Bacen E2E identifier, when Pix.
	EndToEndIdentifier string `json:"endToEndIdentifier"`
	// Authorized reports whether the transfer was authorized.
	Authorized bool `json:"authorized"`
	// FailReason explains why the transfer failed, if any.
	FailReason string `json:"failReason"`
	// BankAccount holds destination bank account details (external transfers).
	BankAccount *TransferBankAccount `json:"bankAccount"`
	// Account holds destination Asaas account details (internal transfers).
	Account *TransferInternalAccount `json:"account"`
	// WalletID is the destination Asaas wallet ID (internal transfers).
	WalletID string `json:"walletId"`
	// TransactionReceiptURL is the receipt URL.
	TransactionReceiptURL string `json:"transactionReceiptUrl"`
	// OperationType is the transfer rail (PIX, TED, INTERNAL).
	OperationType TransferType `json:"operationType"`
	// Description is the transfer description.
	Description string `json:"description"`
	// Recurring is the recurring transfer identifier, if any.
	Recurring string `json:"recurring"`
	// ExternalReference is the caller's external identifier.
	ExternalReference string `json:"externalReference"`
	// IsAutomaticTransfer reports whether this was an automatic sweep.
	IsAutomaticTransfer bool `json:"isAutomaticTransfer"`
}

// resourceID implements [hasResourceID].
func (t *Transfer) resourceID() string { return t.ID }

// TransferBankAccountRequest specifies destination bank account details when
// creating a TED/Pix transfer. Formatting, logging, and public JSON marshaling
// redact account numbers and holder PII.
type TransferBankAccountRequest struct {
	// Bank specifies the bank code.
	Bank *TransferBankInput `json:"bank,omitempty"`
	// AccountName is an optional nickname for the account.
	AccountName *string `json:"accountName,omitempty"`
	// OwnerName is the account holder full name (required).
	OwnerName string `json:"ownerName"`
	// OwnerBirthDate is the holder birth date (YYYY-MM-DD).
	OwnerBirthDate *Date `json:"ownerBirthDate,omitempty"`
	// CPFCNPJ is the account holder CPF or CNPJ (required).
	CPFCNPJ string `json:"cpfCnpj"`
	// Agency is the branch number without check digit (required).
	Agency string `json:"agency"`
	// Account is the account number without check digit (required).
	Account string `json:"account"`
	// AccountDigit is the account check digit (required).
	AccountDigit string `json:"accountDigit"`
	// BankAccountType selects CONTA_CORRENTE or CONTA_POUPANCA.
	BankAccountType *BankAccountType `json:"bankAccountType,omitempty"`
	// ISPB identifies the institution by ISPB instead of COMPE code.
	ISPB *string `json:"ispb,omitempty"`
}

// String redacts bank account details.
func (TransferBankAccountRequest) String() string { return redactedValue }

// GoString redacts bank account details in %#v formatting.
func (TransferBankAccountRequest) GoString() string {
	return "asaas.TransferBankAccountRequest{" + redactedValue + "}"
}

// Format redacts bank account details for all fmt verbs.
func (TransferBankAccountRequest) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts bank account details in slog output.
func (TransferBankAccountRequest) LogValue() slog.Value { return slog.StringValue(redactedValue) }

// MarshalJSON redacts bank account details outside the SDK.
func (TransferBankAccountRequest) MarshalJSON() ([]byte, error) { return marshalRedactedJSON() }

// wireTransferBankAccountRequest is the unredacted wire representation of
// [TransferBankAccountRequest] sent only to the Asaas API.
type wireTransferBankAccountRequest struct {
	// Bank specifies the bank code.
	Bank *TransferBankInput `json:"bank,omitempty"`
	// AccountName is an optional nickname for the account.
	AccountName *string `json:"accountName,omitempty"`
	// OwnerName is the account holder full name.
	OwnerName string `json:"ownerName"`
	// OwnerBirthDate is the holder birth date.
	OwnerBirthDate *Date `json:"ownerBirthDate,omitempty"`
	// CPFCNPJ is the account holder CPF or CNPJ.
	CPFCNPJ string `json:"cpfCnpj"`
	// Agency is the branch number without check digit.
	Agency string `json:"agency"`
	// Account is the account number without check digit.
	Account string `json:"account"`
	// AccountDigit is the account check digit.
	AccountDigit string `json:"accountDigit"`
	// BankAccountType selects CONTA_CORRENTE or CONTA_POUPANCA.
	BankAccountType *BankAccountType `json:"bankAccountType,omitempty"`
	// ISPB identifies the institution by ISPB.
	ISPB *string `json:"ispb,omitempty"`
}

// toWireTransferBankAccountRequest converts b into its unredacted API wire form.
func toWireTransferBankAccountRequest(b *TransferBankAccountRequest) *wireTransferBankAccountRequest {
	if b == nil {
		return nil
	}
	return &wireTransferBankAccountRequest{
		Bank:            b.Bank,
		AccountName:     b.AccountName,
		OwnerName:       b.OwnerName,
		OwnerBirthDate:  b.OwnerBirthDate,
		CPFCNPJ:         b.CPFCNPJ,
		Agency:          b.Agency,
		Account:         b.Account,
		AccountDigit:    b.AccountDigit,
		BankAccountType: b.BankAccountType,
		ISPB:            b.ISPB,
	}
}

// TransferRecurring configures a recurring schedule on a transfer.
type TransferRecurring struct {
	// Frequency is the recurrence interval (e.g. "MONTHLY", "WEEKLY").
	Frequency string `json:"frequency,omitempty"`
	// Quantity is the number of repetitions.
	Quantity *int `json:"quantity,omitempty"`
}

// TransferCreate holds parameters for transferring funds to an external bank
// account or Pix key (POST /v3/transfers). Formatting, logging, and public
// JSON marshaling redact bank accounts and Pix keys.
type TransferCreate struct {
	// Value is the transfer amount in BRL (required).
	Value Money `json:"value"`
	// BankAccount specifies a destination bank account.
	BankAccount *TransferBankAccountRequest `json:"bankAccount,omitempty"`
	// OperationType selects PIX or TED.
	OperationType *TransferType `json:"operationType,omitempty"`
	// PixAddressKey specifies a destination Pix key.
	PixAddressKey *string `json:"pixAddressKey,omitempty"`
	// PixAddressKeyType specifies the type of PixAddressKey.
	PixAddressKeyType *PixKeyType `json:"pixAddressKeyType,omitempty"`
	// Description is an optional transfer note.
	Description *string `json:"description,omitempty"`
	// ScheduleDate schedules the transfer for a future date (YYYY-MM-DD).
	ScheduleDate *Date `json:"scheduleDate,omitempty"`
	// ExternalReference is the caller's external identifier.
	ExternalReference *string `json:"externalReference,omitempty"`
	// Recurring configures a recurring transfer schedule.
	Recurring *TransferRecurring `json:"recurring,omitempty"`
}

// String redacts bank accounts and Pix keys.
func (TransferCreate) String() string { return redactedValue }

// GoString redacts bank accounts and Pix keys in %#v formatting.
func (TransferCreate) GoString() string { return "asaas.TransferCreate{" + redactedValue + "}" }

// Format redacts bank accounts and Pix keys for all fmt verbs.
func (TransferCreate) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts bank accounts and Pix keys in slog output.
func (TransferCreate) LogValue() slog.Value { return slog.StringValue(redactedValue) }

// MarshalJSON redacts bank accounts and Pix keys outside the SDK.
func (TransferCreate) MarshalJSON() ([]byte, error) { return marshalRedactedJSON() }

// wirePayload returns the unredacted wire struct for API serialization.
func (in TransferCreate) wirePayload() any {
	type wireTransferCreate struct {
		// Value is the transfer amount in BRL.
		Value Money `json:"value"`
		// BankAccount is the unredacted destination bank account.
		BankAccount *wireTransferBankAccountRequest `json:"bankAccount,omitempty"`
		// OperationType selects PIX or TED.
		OperationType *TransferType `json:"operationType,omitempty"`
		// PixAddressKey is the destination Pix key.
		PixAddressKey *string `json:"pixAddressKey,omitempty"`
		// PixAddressKeyType is the Pix key type.
		PixAddressKeyType *PixKeyType `json:"pixAddressKeyType,omitempty"`
		// Description is the optional transfer note.
		Description *string `json:"description,omitempty"`
		// ScheduleDate is the optional schedule date.
		ScheduleDate *Date `json:"scheduleDate,omitempty"`
		// ExternalReference is the caller external identifier.
		ExternalReference *string `json:"externalReference,omitempty"`
		// Recurring configures a recurring transfer schedule.
		Recurring *TransferRecurring `json:"recurring,omitempty"`
	}
	return wireTransferCreate{
		Value:             in.Value,
		BankAccount:       toWireTransferBankAccountRequest(in.BankAccount),
		OperationType:     in.OperationType,
		PixAddressKey:     in.PixAddressKey,
		PixAddressKeyType: in.PixAddressKeyType,
		Description:       in.Description,
		ScheduleDate:      in.ScheduleDate,
		ExternalReference: in.ExternalReference,
		Recurring:         in.Recurring,
	}
}

// validate checks required fields on [TransferCreate].
func (in TransferCreate) validate() error {
	if in.Value.Currency() == "" || in.Value.Minor() <= 0 {
		return errors.New("asaas: transfer create requires positive value")
	}
	return nil
}

// TransferInternalCreate holds parameters for transferring funds to another
// Asaas account by walletId (POST /v3/transfers/).
type TransferInternalCreate struct {
	// Value is the transfer amount in BRL (required).
	Value Money `json:"value"`
	// WalletID is the destination Asaas wallet identifier (required).
	WalletID string `json:"walletId"`
	// ExternalReference is the caller's external identifier.
	ExternalReference *string `json:"externalReference,omitempty"`
}

// validate checks required fields on [TransferInternalCreate].
func (in TransferInternalCreate) validate() error {
	if in.Value.Currency() == "" || in.Value.Minor() <= 0 {
		return errors.New("asaas: internal transfer create requires positive value")
	}
	if strings.TrimSpace(in.WalletID) == "" {
		return errors.New("asaas: internal transfer create requires walletId")
	}
	return nil
}

// TransferListOptions configures pagination and date-range filters for listing
// transfers (GET /v3/transfers).
type TransferListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// DateCreatedFrom filters by dateCreated[ge].
	DateCreatedFrom Date
	// DateCreatedTo filters by dateCreated[le].
	DateCreatedTo Date
	// TransferDateFrom filters by transferDate[ge].
	TransferDateFrom Date
	// TransferDateTo filters by transferDate[le].
	TransferDateTo Date
	// Type filters by transfer type.
	Type string
}

// toQuery validates pagination bounds and encodes o into URL query parameters.
func (o TransferListOptions) toQuery() (url.Values, error) {
	q, err := o.ListOptions.toQuery()
	if err != nil {
		return nil, err
	}
	setDateIfValid(q, "dateCreated[ge]", o.DateCreatedFrom)
	setDateIfValid(q, "dateCreated[le]", o.DateCreatedTo)
	setDateIfValid(q, "transferDate[ge]", o.TransferDateFrom)
	setDateIfValid(q, "transferDate[le]", o.TransferDateTo)
	setIfNonEmpty(q, "type", o.Type)
	return q, nil
}

// TransfersService provides operations on Asaas bank, Pix, and internal
// transfers (/v3/transfers). It is safe for concurrent use.
type TransfersService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}

// Get retrieves a single [Transfer] by id (GET /v3/transfers/{id}).
func (s *TransfersService) Get(ctx context.Context, id string) (Transfer, *Response, error) {
	var out Transfer
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"transfers", id},
	}, &out)
	if err != nil {
		return Transfer{}, resp, err
	}
	return out, resp, nil
}

// List retrieves a [Page] of [Transfer] resources (GET /v3/transfers).
func (s *TransfersService) List(ctx context.Context, opts TransferListOptions) (Page[Transfer], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[Transfer]{}, nil, err
	}
	var out Page[Transfer]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"transfers"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[Transfer]{}, resp, err
	}
	return out, resp, nil
}

// All returns a lazy [iter.Seq2] iterator over all [Transfer] resources
// matching opts.
func (s *TransfersService) All(ctx context.Context, opts TransferListOptions) iter.Seq2[Transfer, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, pageOpts ListOptions) (Page[Transfer], error) {
		cur := opts
		cur.ListOptions = pageOpts
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// Create initiates an external bank or Pix transfer (POST /v3/transfers).
// Because this operation moves money, it is never retried automatically on 5xx
// or dropped connections.
func (s *TransfersService) Create(ctx context.Context, in TransferCreate) (Transfer, *Response, error) {
	if err := in.validate(); err != nil {
		return Transfer{}, nil, err
	}
	var out Transfer
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"transfers"},
		body:         in,
	}, &out)
	if err != nil {
		return Transfer{}, resp, err
	}
	return out, resp, nil
}

// CreateInternal initiates a transfer to another Asaas account
// (POST /v3/transfers/). Because this operation moves money, it is never
// retried automatically on 5xx or dropped connections.
func (s *TransfersService) CreateInternal(ctx context.Context, in TransferInternalCreate) (Transfer, *Response, error) {
	if err := in.validate(); err != nil {
		return Transfer{}, nil, err
	}
	var out Transfer
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"transfers"},
		trailingSlash: true,
		body:          in,
	}, &out)
	if err != nil {
		return Transfer{}, resp, err
	}
	return out, resp, nil
}

// Cancel cancels a pending or scheduled transfer
// (DELETE /v3/transfers/{id}/cancel). It is never retried automatically.
func (s *TransfersService) Cancel(ctx context.Context, id string) (Transfer, *Response, error) {
	var out Transfer
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"transfers", id, "cancel"},
	}, &out)
	if err != nil {
		return Transfer{}, resp, err
	}
	return out, resp, nil
}
