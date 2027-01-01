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

// AccountNumber holds the Asaas agency and account numbers of an account.
// Formatting and logging redact account digits.
type AccountNumber struct {
	// Agency is the Asaas agency number.
	Agency string `json:"agency"`
	// Account is the Asaas account number.
	Account string `json:"account"`
	// AccountDigit is the check digit.
	AccountDigit string `json:"accountDigit"`
}

// String redacts account numbers.
func (AccountNumber) String() string { return redactedValue }

// GoString redacts account numbers in %#v formatting.
func (AccountNumber) GoString() string { return "asaas.AccountNumber{" + redactedValue + "}" }

// Format redacts account numbers for all fmt verbs.
func (AccountNumber) Format(f fmt.State, _ rune) { formatRedacted(f) }

// LogValue redacts account numbers in slog output.
func (AccountNumber) LogValue() slog.Value { return slog.StringValue(redactedValue) }

// CommercialInfoExpiration holds commercial data renewal dates on an account.
type CommercialInfoExpiration struct {
	// IsExpired reports whether commercial info needs confirmation.
	IsExpired bool `json:"isExpired"`
	// ScheduledDate is the scheduled expiration timestamp.
	ScheduledDate string `json:"scheduledDate"`
}

// AccountAccessTokenPermission specifies a permission scope on a subaccount
// API access token.
type AccountAccessTokenPermission struct {
	// Name is the resource group permission name (required).
	Name string `json:"name"`
	// Scope is the access scope (required).
	Scope string `json:"scope"`
}

// AccountAccessToken represents an API access token belonging to a subaccount.
// When returned from [AccountsService.Create] or
// [AccountsService.CreateAccessToken], [AccountAccessToken.APIKey] contains
// the one-time API key wrapped in [Secret]. Asaas displays the key only once:
// persist it immediately using `token.APIKey.Reveal()` into a secure vault.
type AccountAccessToken struct {
	// ID is the unique access token identifier.
	ID string `json:"id"`
	// Name is the display name of the access token.
	Name string `json:"name"`
	// APIKey holds the one-time API key wrapped in [Secret]. Call Reveal() once
	// to store it in your secret manager; it is never returned again by Asaas.
	APIKey Secret `json:"apiKey,omitempty"`
	// Enabled reports whether the token is active.
	Enabled bool `json:"enabled"`
	// DateCreated is the creation timestamp.
	DateCreated string `json:"dateCreated"`
	// ExpirationDate is the optional expiration timestamp.
	ExpirationDate string `json:"expirationDate"`
	// ProjectedExpirationDateByLackOfUse is the inactivity expiration date (YYYY-MM-DD).
	ProjectedExpirationDateByLackOfUse Date `json:"projectedExpirationDateByLackOfUse"`
	// DisabledReason explains why the token was disabled, if applicable.
	DisabledReason string `json:"disabledReason"`
}

// resourceID implements [hasResourceID].
func (t *AccountAccessToken) resourceID() string { return t.ID }

// AccountAccessTokenList holds the list of access tokens returned by
// GET /v3/accounts/{id}/accessTokens.
type AccountAccessTokenList struct {
	// AccessTokens is the list of subaccount access tokens.
	AccessTokens []AccountAccessToken `json:"accessTokens"`
}

// AccountAccessTokenCreate holds parameters for creating a subaccount API
// access token (POST /v3/accounts/{id}/accessTokens).
type AccountAccessTokenCreate struct {
	// Name is the optional display name for the token.
	Name *string `json:"name,omitempty"`
	// ExpirationDate sets the optional expiration timestamp.
	ExpirationDate *string `json:"expirationDate,omitempty"`
	// Permissions restricts token permissions when provided.
	Permissions []AccountAccessTokenPermission `json:"permissions,omitempty"`
}

// AccountAccessTokenUpdate holds parameters for updating a subaccount API
// access token (PUT /v3/accounts/{id}/accessTokens/{accessTokenId}).
type AccountAccessTokenUpdate struct {
	// Name is the updated display name (required).
	Name string `json:"name"`
	// Enabled activates or disables the token (required).
	Enabled bool `json:"enabled"`
	// ExpirationDate updates the expiration timestamp (required).
	ExpirationDate string `json:"expirationDate"`
	// Permissions updates token permissions when provided.
	Permissions []AccountAccessTokenPermission `json:"permissions,omitempty"`
}

// Account represents an Asaas subaccount returned by /v3/accounts.
// When returned from [AccountsService.Create], [Account.AccessToken] carries
// the one-time API key in `AccessToken.APIKey` ([Secret]); store it with
// `Reveal()` immediately because Asaas never returns it again.
type Account struct {
	// Object is the Asaas resource type ("account").
	Object string `json:"object"`
	// ID is the unique subaccount identifier.
	ID string `json:"id"`
	// Name is the account holder name.
	Name string `json:"name"`
	// Email is the account primary email.
	Email string `json:"email"`
	// LoginEmail is the login email, if different from Email.
	LoginEmail string `json:"loginEmail"`
	// Phone is the landline phone number.
	Phone string `json:"phone"`
	// MobilePhone is the mobile phone number.
	MobilePhone string `json:"mobilePhone"`
	// Address is the street address.
	Address string `json:"address"`
	// AddressNumber is the street number.
	AddressNumber string `json:"addressNumber"`
	// Complement is the address complement.
	Complement string `json:"complement"`
	// Province is the neighborhood.
	Province string `json:"province"`
	// PostalCode is the postal code (CEP).
	PostalCode string `json:"postalCode"`
	// CPFCNPJ is the CPF or CNPJ document number.
	CPFCNPJ string `json:"cpfCnpj"`
	// BirthDate is the holder birth date (YYYY-MM-DD).
	BirthDate Date `json:"birthDate"`
	// PersonType is FISICA or JURIDICA.
	PersonType PersonType `json:"personType"`
	// CompanyType is the legal company type (MEI, LIMITED, INDIVIDUAL, ASSOCIATION).
	CompanyType string `json:"companyType"`
	// City is the Asaas numeric city identifier.
	City int `json:"city"`
	// State is the two-letter state abbreviation.
	State string `json:"state"`
	// Country is the country name.
	Country string `json:"country"`
	// TradingName is the business trading name.
	TradingName string `json:"tradingName"`
	// Site is the business website URL.
	Site string `json:"site"`
	// TaxRegime is the tax regime code.
	TaxRegime string `json:"taxRegime"`
	// WalletID is the subaccount's wallet identifier for splits and transfers.
	WalletID string `json:"walletId"`
	// AccountNumber holds the subaccount's Asaas agency and account numbers.
	AccountNumber *AccountNumber `json:"accountNumber"`
	// CommercialInfoExpiration holds commercial data expiration metadata.
	CommercialInfoExpiration *CommercialInfoExpiration `json:"commercialInfoExpiration"`
	// AccessToken holds the initial one-time API key returned only on Create.
	AccessToken *AccountAccessToken `json:"accessToken,omitempty"`
}

// resourceID implements [hasResourceID].
func (a *Account) resourceID() string { return a.ID }

// AccountCreate holds parameters for creating an Asaas subaccount
// (POST /v3/accounts).
type AccountCreate struct {
	// Name is the subaccount holder full or legal name (required).
	Name string `json:"name"`
	// Email is the subaccount primary email (required).
	Email string `json:"email"`
	// LoginEmail sets a separate login email.
	LoginEmail *string `json:"loginEmail,omitempty"`
	// CPFCNPJ is the holder CPF or CNPJ (required).
	CPFCNPJ string `json:"cpfCnpj"`
	// BirthDate is the holder birth date (YYYY-MM-DD), required for individuals.
	BirthDate *Date `json:"birthDate,omitempty"`
	// CompanyType is the legal company type, required for legal entities.
	CompanyType *string `json:"companyType,omitempty"`
	// Phone is the optional landline phone.
	Phone *string `json:"phone,omitempty"`
	// MobilePhone is the mobile phone number (required).
	MobilePhone string `json:"mobilePhone"`
	// Site is the optional business website URL.
	Site *string `json:"site,omitempty"`
	// IncomeValue is the monthly revenue/income in BRL (required).
	IncomeValue Money `json:"incomeValue"`
	// Address is the street address (required).
	Address string `json:"address"`
	// AddressNumber is the street number (required).
	AddressNumber string `json:"addressNumber"`
	// Complement is the optional address complement.
	Complement *string `json:"complement,omitempty"`
	// Province is the neighborhood (required).
	Province string `json:"province"`
	// PostalCode is the postal code (CEP) (required).
	PostalCode string `json:"postalCode"`
	// TaxRegime sets the tax regime.
	TaxRegime *string `json:"taxRegime,omitempty"`
	// AccessTokenConfig configures the initial API access token.
	AccessTokenConfig *AccountAccessTokenCreate `json:"accessTokenConfig,omitempty"`
	// Webhooks configures initial webhooks for the subaccount.
	Webhooks []WebhookConfigCreate `json:"webhooks,omitempty"`
}

// validate checks required fields on [AccountCreate].
func (in AccountCreate) validate() error {
	if strings.TrimSpace(in.Name) == "" {
		return errors.New("asaas: account create requires name")
	}
	if strings.TrimSpace(in.Email) == "" {
		return errors.New("asaas: account create requires email")
	}
	if strings.TrimSpace(in.CPFCNPJ) == "" {
		return errors.New("asaas: account create requires cpfCnpj")
	}
	if strings.TrimSpace(in.MobilePhone) == "" {
		return errors.New("asaas: account create requires mobilePhone")
	}
	if in.IncomeValue.Currency() == "" || in.IncomeValue.Minor() <= 0 {
		return errors.New("asaas: account create requires positive incomeValue")
	}
	return nil
}

// wirePayload serializes nested webhook AuthToken secrets for the API HTTP body
// while keeping public json.Marshal redacted via [Secret].
func (in AccountCreate) wirePayload() any {
	type wireAccountCreate struct {
		// Name is the subaccount holder name.
		Name string `json:"name"`
		// Email is the primary email.
		Email string `json:"email"`
		// LoginEmail is the optional login email.
		LoginEmail *string `json:"loginEmail,omitempty"`
		// CPFCNPJ is the CPF or CNPJ.
		CPFCNPJ string `json:"cpfCnpj"`
		// BirthDate is the holder birth date.
		BirthDate *Date `json:"birthDate,omitempty"`
		// CompanyType is the legal company type.
		CompanyType *string `json:"companyType,omitempty"`
		// Phone is the optional landline phone.
		Phone *string `json:"phone,omitempty"`
		// MobilePhone is the mobile phone.
		MobilePhone string `json:"mobilePhone"`
		// Site is the optional website URL.
		Site *string `json:"site,omitempty"`
		// IncomeValue is the monthly income in BRL.
		IncomeValue Money `json:"incomeValue"`
		// Address is the street address.
		Address string `json:"address"`
		// AddressNumber is the street number.
		AddressNumber string `json:"addressNumber"`
		// Complement is the optional address complement.
		Complement *string `json:"complement,omitempty"`
		// Province is the neighborhood.
		Province string `json:"province"`
		// PostalCode is the postal code.
		PostalCode string `json:"postalCode"`
		// TaxRegime is the optional tax regime.
		TaxRegime *string `json:"taxRegime,omitempty"`
		// AccessTokenConfig configures the initial API access token.
		AccessTokenConfig *AccountAccessTokenCreate `json:"accessTokenConfig,omitempty"`
		// Webhooks holds wire-serialized initial webhooks with raw auth tokens.
		Webhooks []any `json:"webhooks,omitempty"`
	}
	var webhooks []any
	if len(in.Webhooks) > 0 {
		webhooks = make([]any, len(in.Webhooks))
		for i, w := range in.Webhooks {
			webhooks[i] = w.wirePayload()
		}
	}
	return wireAccountCreate{
		Name:              in.Name,
		Email:             in.Email,
		LoginEmail:        in.LoginEmail,
		CPFCNPJ:           in.CPFCNPJ,
		BirthDate:         in.BirthDate,
		CompanyType:       in.CompanyType,
		Phone:             in.Phone,
		MobilePhone:       in.MobilePhone,
		Site:              in.Site,
		IncomeValue:       in.IncomeValue,
		Address:           in.Address,
		AddressNumber:     in.AddressNumber,
		Complement:        in.Complement,
		Province:          in.Province,
		PostalCode:        in.PostalCode,
		TaxRegime:         in.TaxRegime,
		AccessTokenConfig: in.AccessTokenConfig,
		Webhooks:          webhooks,
	}
}

// AccountDeleteResult holds confirmation returned by DELETE /v3/accounts/{id}.
type AccountDeleteResult struct {
	// ID is the closed subaccount identifier.
	ID string `json:"id"`
	// Deleted reports whether the subaccount was closed.
	Deleted bool `json:"deleted"`
}

// AccountListOptions configures pagination and filters for GET /v3/accounts.
type AccountListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// CPFCNPJ filters by CPF or CNPJ.
	CPFCNPJ string
	// Email filters by email.
	Email string
	// Name filters by account name.
	Name string
	// WalletID filters by wallet identifier.
	WalletID string
}

// toQuery validates pagination bounds and encodes o into URL query parameters.
func (o AccountListOptions) toQuery() (url.Values, error) {
	q, err := o.ListOptions.toQuery()
	if err != nil {
		return nil, err
	}
	setIfNonEmpty(q, "cpfCnpj", o.CPFCNPJ)
	setIfNonEmpty(q, "email", o.Email)
	setIfNonEmpty(q, "name", o.Name)
	setIfNonEmpty(q, "walletId", o.WalletID)
	return q, nil
}

// AccountEscrowConfig holds escrow account configuration
// (/v3/accounts/escrow and /v3/accounts/{id}/escrow).
type AccountEscrowConfig struct {
	// DaysToExpire is the number of days funds remain in escrow (required).
	DaysToExpire int `json:"daysToExpire"`
	// Enabled activates or disables escrow when non-nil.
	Enabled *bool `json:"enabled,omitempty"`
	// IsFeePayer controls whether the account pays the escrow fee when non-nil.
	IsFeePayer *bool `json:"isFeePayer,omitempty"`
}

// AccountsService provides operations on Asaas subaccounts, subaccount access
// tokens, and escrow accounts (/v3/accounts and /v3/escrow). It is safe for
// concurrent use.
type AccountsService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}

// Get retrieves a single subaccount by id (GET /v3/accounts/{id}).
func (s *AccountsService) Get(ctx context.Context, id string) (Account, *Response, error) {
	var out Account
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"accounts", id},
	}, &out)
	if err != nil {
		return Account{}, resp, err
	}
	return out, resp, nil
}

// List retrieves a [Page] of subaccounts (GET /v3/accounts).
func (s *AccountsService) List(ctx context.Context, opts AccountListOptions) (Page[Account], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[Account]{}, nil, err
	}
	var out Page[Account]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"accounts"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[Account]{}, resp, err
	}
	return out, resp, nil
}

// All returns a lazy [iter.Seq2] iterator over all subaccounts matching opts.
func (s *AccountsService) All(ctx context.Context, opts AccountListOptions) iter.Seq2[Account, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, pageOpts ListOptions) (Page[Account], error) {
		cur := opts
		cur.ListOptions = pageOpts
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// Create creates a new Asaas subaccount (POST /v3/accounts). The one-time API
// key is returned in `account.AccessToken.APIKey` ([Secret]); persist it with
// `Reveal()` immediately. Create is never retried automatically on 5xx or
// dropped connections.
func (s *AccountsService) Create(ctx context.Context, in AccountCreate) (Account, *Response, error) {
	if err := in.validate(); err != nil {
		return Account{}, nil, err
	}
	var out Account
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"accounts"},
		body:         in,
	}, &out)
	if err != nil {
		return Account{}, resp, err
	}
	return out, resp, nil
}

// Delete closes a non-BaaS subaccount (DELETE /v3/accounts/{id}). It is never
// retried automatically.
func (s *AccountsService) Delete(ctx context.Context, id string) (AccountDeleteResult, *Response, error) {
	var out AccountDeleteResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"accounts", id},
	}, &out)
	if err != nil {
		return AccountDeleteResult{}, resp, err
	}
	return out, resp, nil
}

// ResendActivationLink resends the activation link for a non-BaaS subaccount
// (POST /v3/accounts/{id}/resendActivationLink). It is never retried
// automatically.
func (s *AccountsService) ResendActivationLink(ctx context.Context, id string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"accounts", id, "resendActivationLink"},
		body:         struct{}{},
	}, nil)
}

// ListAccessTokens lists API access tokens for subaccount id
// (GET /v3/accounts/{id}/accessTokens).
func (s *AccountsService) ListAccessTokens(ctx context.Context, id string) (AccountAccessTokenList, *Response, error) {
	var out AccountAccessTokenList
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"accounts", id, "accessTokens"},
	}, &out)
	if err != nil {
		return AccountAccessTokenList{}, resp, err
	}
	return out, resp, nil
}

// CreateAccessToken creates a new API access token for subaccount id
// (POST /v3/accounts/{id}/accessTokens). The raw API key is returned once in
// `token.APIKey` ([Secret]). It is never retried automatically.
func (s *AccountsService) CreateAccessToken(ctx context.Context, id string, in AccountAccessTokenCreate) (AccountAccessToken, *Response, error) {
	var out AccountAccessToken
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"accounts", id, "accessTokens"},
		body:         in,
	}, &out)
	if err != nil {
		return AccountAccessToken{}, resp, err
	}
	return out, resp, nil
}

// UpdateAccessToken updates an existing subaccount API access token
// (PUT /v3/accounts/{id}/accessTokens/{accessTokenId}). It is never retried
// automatically.
func (s *AccountsService) UpdateAccessToken(ctx context.Context, id, accessTokenID string, in AccountAccessTokenUpdate) (AccountAccessToken, *Response, error) {
	var out AccountAccessToken
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"accounts", id, "accessTokens", accessTokenID},
		body:         in,
	}, &out)
	if err != nil {
		return AccountAccessToken{}, resp, err
	}
	return out, resp, nil
}

// DeleteAccessToken revokes a subaccount API access token
// (DELETE /v3/accounts/{id}/accessTokens/{accessTokenId}). It is never retried
// automatically.
func (s *AccountsService) DeleteAccessToken(ctx context.Context, id, accessTokenID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"accounts", id, "accessTokens", accessTokenID},
	}, nil)
}

// GetDefaultEscrowConfig retrieves the default escrow config for all
// subaccounts (GET /v3/accounts/escrow).
func (s *AccountsService) GetDefaultEscrowConfig(ctx context.Context) (AccountEscrowConfig, *Response, error) {
	var out AccountEscrowConfig
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"accounts", "escrow"},
	}, &out)
	if err != nil {
		return AccountEscrowConfig{}, resp, err
	}
	return out, resp, nil
}

// SaveDefaultEscrowConfig saves the default escrow config for all subaccounts
// (POST /v3/accounts/escrow). It is never retried automatically.
func (s *AccountsService) SaveDefaultEscrowConfig(ctx context.Context, in AccountEscrowConfig) (AccountEscrowConfig, *Response, error) {
	var out AccountEscrowConfig
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"accounts", "escrow"},
		body:         in,
	}, &out)
	if err != nil {
		return AccountEscrowConfig{}, resp, err
	}
	return out, resp, nil
}

// GetEscrowConfig retrieves the escrow config for subaccount id
// (GET /v3/accounts/{id}/escrow).
func (s *AccountsService) GetEscrowConfig(ctx context.Context, id string) (AccountEscrowConfig, *Response, error) {
	var out AccountEscrowConfig
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"accounts", id, "escrow"},
	}, &out)
	if err != nil {
		return AccountEscrowConfig{}, resp, err
	}
	return out, resp, nil
}

// SaveEscrowConfig saves or updates the escrow config for subaccount id
// (POST /v3/accounts/{id}/escrow). It is never retried automatically.
func (s *AccountsService) SaveEscrowConfig(ctx context.Context, id string, in AccountEscrowConfig) (AccountEscrowConfig, *Response, error) {
	var out AccountEscrowConfig
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"accounts", id, "escrow"},
		body:         in,
	}, &out)
	if err != nil {
		return AccountEscrowConfig{}, resp, err
	}
	return out, resp, nil
}

// GetPaymentEscrow retrieves the escrow guarantee details for payment id
// (GET /v3/payments/{id}/escrow).
func (s *AccountsService) GetPaymentEscrow(ctx context.Context, paymentID string) (PaymentEscrow, *Response, error) {
	var out PaymentEscrow
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments", paymentID, "escrow"},
	}, &out)
	if err != nil {
		return PaymentEscrow{}, resp, err
	}
	return out, resp, nil
}

// FinishEscrow releases an active escrow hold early
// (POST /v3/escrow/{id}/finish). It is never retried automatically.
func (s *AccountsService) FinishEscrow(ctx context.Context, escrowID string) (Payment, *Response, error) {
	var out Payment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"escrow", escrowID, "finish"},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return Payment{}, resp, err
	}
	return out, resp, nil
}
